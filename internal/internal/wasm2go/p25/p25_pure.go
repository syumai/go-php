package p25

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p19"
	"math"
	"unsafe"
)

func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c8 = 13689600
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
	iF = Fn5023(m, 8582615)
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
	Fn709(m, d)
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
	l = Fn4765(m, t, 0)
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
	cE = 8453646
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
	lh = Fn18572(m, ba+16, l+16, ge)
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
	lr = Fn18572(m, bf+16, l+16, gv)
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
	lO = Fn4464(m, as, t, 0)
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
	ap = Fn5014(m, ao&-8+24)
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
	Fn4499(m, 8192, 8733371, c+80)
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
	k3 = Fn4480(m, l5, f1, 8509564, c+96)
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
	Fn4966(m, v)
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
	j = Fn4765(m, s, 0)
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
	bU = 8453646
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
	i6 = Fn18572(m, aJ+16, j+16, ek)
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
	jg = Fn18572(m, aO+16, j+16, eA)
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
	jD = Fn4464(m, ah, s, 0)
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
	Fn4966(m, u)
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
	iS = Fn4480(m, l5, d7, 8509564, c+224)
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
	iC = Fn5023(m, 8582615)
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
	da = Fn3315(m, hr)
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
	hw = Fn5023(m, 8477824)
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
	hP = Fn5023(m, 8455055)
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
	hM = Fn5023(m, 8892329)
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
	hS = Fn5023(m, 8709802)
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
	hW = Fn771(m, hU, bx, f, d, c+247, l5, int32(uint32(dv)>>1))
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
	ix = Fn4480(m, l5, dU, 8673469, c+240)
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
	h4 = Fn5023(m, 8673496)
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
	iq = Fn771(m, u, q, f, d, c+271, l5, base.B2i32(i|bz != 0))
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
	Fn4966(m, u)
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
	ae = Fn5014(m, ad&-8+24)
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
	Fn4499(m, 8192, 8733371, c+208)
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
	Fn4966(m, j)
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
	Fn4966(m, s)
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
	ke = Fn4480(m, l5, fn, 8423023, c+128)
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
	Fn709(m, d)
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
	jW = Fn4480(m, l5, e7, 8399530, c+160)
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
	i1 = Fn4520(m, j)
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
	jb = Fn4520(m, j)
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
	jq = Fn4456(m, eN, s)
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
	jR = Fn4480(m, l5, e5, 8919528, c+192)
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
	fg = 8727657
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
	j8 = Fn4480(m, l5, fj, 8919565, c+176)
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
	Fn4966(m, fe)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto dz
dA:
	fg = 8647839
	goto dB
dC:
	fh = 8762428
	goto dD
db:
	kb = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	fl = 16
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = s + fl
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = kb + fl
	fm = 0
	m.StepsLeft = b - 1
	kc = Fn4480(m, l5, fm, 8939253, c+144)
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
	kS = Fn4480(m, l5, fR, 8673469, c+112)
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
	kq = Fn5023(m, 8673496)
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
	kL = Fn771(m, v, r, f, d, c+271, l5, base.B2i32(k|fx != 0))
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
	Fn4966(m, v)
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
	Fn4966(m, l)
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
	Fn4966(m, t)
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
	mv = Fn4480(m, l5, hh, 8423023, c)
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
	Fn709(m, d)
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
	md = Fn4480(m, l5, g2, 8399530, c+32)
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
	lc = Fn4520(m, l)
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
	lm = Fn4520(m, l)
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
	lB = Fn4456(m, gI, t)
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
	l8 = Fn4480(m, l5, g0, 8919528, c - -64)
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
	hb = 8727657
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
	mp = Fn4480(m, l5, he, 8919565, c+48)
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
	Fn4966(m, g9)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto ex
ey:
	hb = 8647839
	goto ez
eA:
	hc = 8762428
	goto eB
d9:
	ms = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	c7 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t + c7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ms + c7
	hg = 0
	m.StepsLeft = b - 1
	mt = Fn4480(m, l5, hg, 8939253, c+c7)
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
	mG = Fn769(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mG
	goto aY
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cC, d, c, be, U, bf, g4, cD, g5, g6, g7, g8, g9, ha, E, V int32
	var bg, bh, bi, e, f, g, y, q, bj, bk, n, v, bl, hb, hc, cE int32
	var o, h, F, cF, cG, hd, bm, cH, he, hf, W, bn, hg, hh, hi, hj int32
	var hk, cI, cJ, cK, hl, X, bo, hm, cL, cM, cN, cO, bp, cP, bq, Y int32
	var Z, aa, cQ, hn, cR, cS, cT, ho, hp, hq, hr, hs, z, cU, ht, cV int32
	var cW, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, cX, cY, cZ int32
	var hG, ab, br, hH, c0, c1, c2, c3, bs, c4, bt, ac, ad, ae, c5, hI int32
	var c6, c7, c8, hJ, hK, hL, hM, hN, bu, hO, hP, hQ, hR, hS, hT, c9 int32
	var da, db, hU, af, bv, hV, dc, dd, de, df, bw, dg, bx, ag, ah, ai int32
	var dh, hW, di, dj, dk, hX, hY, hZ, h0, h1, dl, h2, h3, dm, h4, h5 int32
	var h6, h7, dn, do, dp, h8, aj, by, h9, dq, dr, ds, dt, bz, du, bA int32
	var ak, al, am, dv, ia, dw, dx, dy, ib, ic, id, ie, an, ig, ih, ii int32
	var ij, ik, dz, dA, dB, il, ao, bB, im, dC, dD, dE, dF, bC, dG, bD int32
	var ap, aq, ar, dH, in, dI, dJ, dK, io, ip, iq, ir, is, dL, dM, dN int32
	var it, as, bE, iu, dO, dP, dQ, dR, bF, dS, bG, dT, dU, at, dV, iv int32
	var dW, dX, dY, iw, dZ, ix, iy, iz, iA, iB, iC, iD, iE, d0, d1, d2 int32
	var iF, au, bH, iG, d3, d4, d5, d6, bI, d7, bJ, av, aw, ax, d8, iH int32
	var d9, ea, eb, iI, iJ, iK, iL, ec, iM, iN, iO, iP, iQ, ed, ee, ef int32
	var iR, ay, bK, iS, eg, eh, ei, ej, bL, ek, bM, az, aA, aB, el, iT int32
	var em, en, eo, iU, iV, iW, iX, iY, ep, iZ, eq, bN, bO, G, aC, er int32
	var i0, i1, es, et, eu, i2, aD, bP, i3, ev, ew, ex, ey, bQ, ez, bR int32
	var bS, bT, aE, eA, i4, eB, eC, eD, eE, aF, bU, eF, i5, bV, i6, i7 int32
	var i8, i9, ja, jb, eG, eH, eI, jc, aG, bW, jd, eJ, eK, eL, eM, bX int32
	var eN, bY, aH, aI, aJ, eO, je, eP, eQ, eR, jf, jg, jh, ji, eS, jj int32
	var jk, jl, jm, eT, eU, eV, jn, aK, bZ, jo, eW, eX, eY, eZ, b0, e0 int32
	var b1, aL, aM, aN, e1, jp, e2, e3, e4, jq, jr, js, jt, e5, ju, jv int32
	var jw, jx, e6, e7, e8, jy, aO, b2, jz, e9, fa, fb, fc, b3, fd, b4 int32
	var aP, aQ, aR, fe, jA, ff, fg, fh, jB, jC, jD, fi, jE, jF, jG, jH int32
	var jI, jJ, fj, fk, fl, jK, aS, b5, jL, fm, fn, fo, fp, b6, fq, b7 int32
	var aT, aU, aV, fr, jM, fs, ft, fu, jN, jO, jP, fv, jQ, jR, fw, jS int32
	var A, aW, jT, jU, jV, b8, fx, fy, fz, fA, jW, aX, b9, jX, fB, fC int32
	var fD, fE, ca, fF, cb, fG, fH, aY, fI, jY, fJ, fK, fL, jZ, j0, p int32
	var fM, H, j1, I, j2, cc, j3, j4, fN, J, fO, fP, j5, cd, j6, j7 int32
	var t, r, fQ, j8, fR, j9, aZ, K, ka, kb, kc, kd, ke, kf, fS, fT int32
	var fU, kg, a0, ce, kh, fV, fW, fX, fY, cf, fZ, cg, L, N, a1, f0 int32
	var ki, f1, f2, f3, kj, f4, kk, kl, km, ch, kn, ko, kp, kq, ci, kr int32
	var ks, kt, f5, ku, kv, kw, f6, kx, ky, cj, a2, kz, kA, f7, f8, kB int32
	var kC, f9, kD, kE, kF, ga, gb, gc, ck, cl, O, gd, ge, kG, P, gf int32
	var u, s, kH, a3, kI, w, kJ, a4, kK, a5, kL, Q, cm, cn, kM, a6 int32
	var kN, kO, B, gg, gh, gi, co, gj, cp, gk, cq, cr, kP, cs, gl, kQ int32
	var ct, kR, cu, gm, kS, gn, kT, kU, cv, gp, i, j, k, l, gq, gr int32
	var gs, gt, gu, kV, gv, gw int32
	var gx, x, gy, kW, gz, kX, gA, gB, gC, R, gD, gE, gF, kY, gG, gH int64
	var kZ, S, gI, gJ, gK, gL, gM, gN, gO, gP, T, k0, k1, gQ, a7, k2 int64
	var k3, k4, k5, k6, k7, k8, k9, la, lb, gR, a8, lc, ld, le, lf, lg int64
	var lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, C, gS, gT int64
	var cw, gU, lu, lv, gV, a9, ba, D, bb, cx, lw, lx, cy, bc, gW, bd int64
	var ly, gX, gY, cz, gZ, g0, g1, g2, g3, cA, cB, lz int64
	var lA, lB float64
	_ = j4
	cC = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	base.MemoryFill(m, d+-52, cC, int32(48))
	m.StepsLeft = b - 1
	bf = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = gx
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bf
	m.StepsLeft = b - 1
	cD = Fn977(m)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cD
	x = -9999999
	*(*int64)(unsafe.Add(a, uint32(cD))) = x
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
	V = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(V)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(V)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	bg = cC
	bh = l1
	bi = l0
	e = E
	f = E
	g = E
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = bi
	q = bh
	bj = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	n = base.I32_extend8_s(bk)
	v = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if v != 0 {
		goto R
	}
	if n == 0 {
		goto g
	}
	if bg&1 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 538, 8771259, l1, q)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
T:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ga == 0 {
		goto g
	}
	gb = ga
U:
	gc = 0
	ck = gb
	cl = y + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gc|base.B2i32(ck&255 == 0) != 0 {
		goto g
	}
	O = be
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = 15
	if O == 0 {
		P = gd
		goto y
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ge == 0 {
		P = gd
		goto y
	}
	if base.I32_extend8_s(ck)&255 != ge {
		goto X
	}
	kG = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = kG
y:
	switch P - 23 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	if P == 0 {
		a3 = P
		goto h
	}
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 539, 8457999, l1, q)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	a3 = 1
h:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	gc = a3
	ck = kI
	cl = cl + 1
	goto V
aa:
	m.StepsLeft = b
	return kU
a:
	m.StepsLeft = b
	return 0
z:
	y = y + 1
	q = gv
	bj = gw
	goto Q
A:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bg = gq
	bh = kV
	bi = gr + 1
	e = gs
	f = gt
	g = gu
	goto P
b:
	gq = bg
	gr = i
	gs = j
	gt = k
	gu = l
	goto A
i:
	gp = 1
	*(*int32)(unsafe.Add(a, uint32(bN)+184)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cv + gp
	if S == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(bN)+24)) = S + gL
	i = h
	j = e
	k = f
	l = g
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lj = *(*int64)(unsafe.Add(a, uint32(w)+24))
	if lj == -9999999 {
		goto ab
	}
	a4 = w
ac:
	ln = *(*int64)(unsafe.Add(a, uint32(a4)+32))
	if ln == -9999999 {
		goto ad
	}
	a5 = a4
ae:
	lo = *(*int64)(unsafe.Add(a, uint32(a5)+40))
	if lo == -9999999 {
		goto af
	}
	Q = a5
ag:
	lp = *(*int64)(unsafe.Add(a, uint32(Q)+48))
	if lp != -9999999 {
		cm = Q
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = 0
	cm = Q
B:
	lq = *(*int64)(unsafe.Add(a, uint32(cm)))
	if lq != -9999999 {
		goto ah
	}
ai:
	if g == -9999999 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lr = *(*int64)(unsafe.Add(a, uint32(a6)))
	if lr != -9999999 {
		goto D
	}
	ls = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if ls != -9999999 {
		goto D
	}
	lt = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	if lt == -9999999 {
		B = a6
		goto aj
	}
D:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 549, 8721045, l1, q)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	B = kO
aj:
	C = base.I64_extend_i32_s(g)
	if f == -9999999 {
		goto ak
	}
	gg = f
al:
	if e == -9999999 {
		goto am
	}
	gh = e
an:
	gS = 7
	gT = 1
	m.StepsLeft = b - 1
	cw = Fn962(m, C, gT, gT)
	a = m.M
	b = m.StepsLeft
	if 4 < cw {
		goto ao
	}
	gU = cw
ap:
	*(*int64)(unsafe.Add(a, uint32(B))) = C
	gi = 0
	if base.B2i32(C&3 == 0) == gi {
		co = gi
		goto E
	}
	lu = base.I64_rem_s(C, int64(100))
	if base.B2i32(lu == 0) == 0 {
		co = 1
		goto E
	}
	lv = base.I64_rem_s(C, int64(400))
	co = base.B2i32(lv == 0)
E:
	gV = 1
	gj = co
	a9 = C + gV
	ba = base.I64_extend_i32_s(gg)*gS + base.I64_extend_i32_s(gh) - gU - 7 + gV
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < ba {
		goto ar
	}
	bd = a9 - 2
	*(*int64)(unsafe.Add(a, uint32(B))) = bd
	if base.B2i32(bd&3 == 0) == 0 {
		goto as
	}
	ly = base.I64_rem_s(bd, int64(100))
	if base.B2i32(ly == 0) == 0 {
		goto at
	}
	gX = base.I64_rem_s(bd, int64(400))
	kP = base.B2i32(gX == 0)
	if gX == 0 {
		goto au
	}
	gY = 365
av:
	cs = kP
	cz = gY
F:
	gj = cs
	a9 = a9 - 1
	ba = cz + ba
	goto aq
R:
	if n == 0 {
		gb = v
		goto U
	}
	if U != 0 {
		goto aw
	}
	o = bh
	h = bi
ax:
	F = be
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 15
	if F == 0 {
		bm = cF
		goto G
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cG == 0 {
		bm = cF
		goto G
	}
	if v&255 != cG {
		goto az
	}
	hd = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bm = hd
G:
	switch bm {
	case 0:
		gq = 1
		gr = h
		gs = e
		gt = f
		gu = g
		goto A
	case 1:
		goto aA
	case 2, 3:
		goto aB
	case 4:
		goto aC
	default:
	case 6:
		goto aD
	case 7:
		goto aE
	case 9:
		goto aF
	case 10:
		goto aG
	case 11, 12:
		goto aH
	case 13, 14:
		goto aI
	case 16:
		goto aJ
	case 17:
		goto aK
	case 18:
		goto aL
	case 19:
		goto aM
	case 20, 21:
		goto aN
	case 22:
		goto aO
	case 23:
		goto aP
	case 24:
		goto aQ
	case 25:
		goto aR
	case 26:
		goto aS
	case 27:
		goto aT
	case 28, 29:
		goto aU
	case 30, 31:
		goto aV
	case 32:
		goto aW
	case 33:
		goto aX
	case 34:
		goto aY
	case 36:
		goto aZ
	case 37:
		goto a0
	case 38:
		goto a1
	case 39:
		goto a2
	case 40:
		goto a3
	}
	if v != n {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aw:
	bl = v & 255
	hb = base.B2i32(bl == U)
	if (bj|hb)&1 != 0 {
		goto a6
	}
a7:
	if v != n {
		goto a8
	}
a9:
	cE = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cE
	gv = cE
	gw = 0
	goto z
H:
	o = q
	h = y
	goto ax
ba:
	if bl == U {
		gv = q
		gw = 1
		goto z
	}
	goto H
a6:
	if bj&1 == 0 {
		goto ba
	}
	if U != bl {
		goto H
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 548, 8710534, l1, q)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto a9
aX:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch bk - 43 {
	case 0, 2:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(cj)+56)) = -9999999
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 547, 8492152, l1, o)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aW:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ku = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	kv = Fn1035(m, d+-4, f5+68, f5, d+-56, ku)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f6)+56)) = kv
	kx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kx != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(f6)+192)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aC:
	m.StepsLeft = b - 1
	lb = Fn1042(m, d+-4, 1)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	ci = base.I32_wrap_i64(lb)
	if ci == -9999999 {
		goto be
	}
	if uint32(ci-8) <= 4294967288 {
		goto bf
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kt)+188)) = 1
bg:
	i = h
	j = ci
	k = f
	l = g
	goto b
aY:
	m.StepsLeft = b - 1
	la = Fn1042(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	ch = base.I32_wrap_i64(la)
	if ch == -9999999 {
		goto bh
	}
	if uint32(ch-54) <= 4294967242 {
		goto bi
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kp)+188)) = 1
bj:
	i = h
	j = e
	k = ch
	l = g
	goto b
a3:
	m.StepsLeft = b - 1
	k9 = Fn1042(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	f4 = base.I32_wrap_i64(k9)
	if f4 == -9999999 {
		goto bk
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kl)+188)) = 1
	i = h
	j = e
	k = f
	l = f4
	goto b
aT:
	aZ = o + 1
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aZ
	K = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ka = 8853865
	kb = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if kb == K&255 {
		goto bm
	}
	kc = 8853866
	kd = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if kd == K&255 {
		L = kc
		N = 18
		goto c
	}
	ke = 8853867
	kf = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if kf == K&255 {
		L = ke
		N = 17
		goto c
	}
	fS = 16
	fT = 8853868
	fU = K & 255
	kg = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if base.B2i32(fU == kg)|0 == 0 {
		goto bn
	}
	fZ = fT
	cg = fS
bo:
	if cg == 0 {
		goto bp
	}
	L = fZ
	N = cg
c:
	a1 = L
	f0 = N
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if K&255 == ki {
		goto br
	}
	f1 = 1
	f2 = f0 - f1
	if f2 != 0 {
		a1 = a1 + f1
		f0 = f2
		goto bq
	}
bp:
	f3 = 0
bs:
	if f3 == 0 {
		aZ = aZ + 1
		goto bl
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aG:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fQ == 0 {
		goto bt
	}
	fR = h + 1
	if fQ != n&255 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	i = fR
	j = e
	k = f
	l = g
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aQ:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	k2 = *(*int64)(unsafe.Add(a, uint32(r)))
	if k2 == -9999999 {
		goto bv
	}
bw:
	k3 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if k3 == -9999999 {
		goto bx
	}
by:
	k4 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if k4 == -9999999 {
		goto bz
	}
bA:
	k5 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	if k5 == -9999999 {
		goto bB
	}
bC:
	k6 = *(*int64)(unsafe.Add(a, uint32(r)+32))
	if k6 == -9999999 {
		goto bD
	}
bE:
	k7 = *(*int64)(unsafe.Add(a, uint32(r)+40))
	if k7 == -9999999 {
		goto bF
	}
bG:
	k8 = *(*int64)(unsafe.Add(a, uint32(r)+48))
	if k8 == -9999999 {
		goto bH
	}
bI:
	i = h
	j = e
	k = f
	l = g
	goto b
aP:
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 0
	gQ = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t))) = 1970
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = a7
	i = h
	j = e
	k = f
	l = g
	goto b
aS:
	if v != n {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aA:
	J = be
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 15
	if J == 0 {
		cd = fO
		goto I
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if fP == 0 {
		cd = fO
		goto I
	}
	if n&255 != fP {
		goto bL
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	cd = j5
I:
	if cd != 26 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aF:
	fy = 8853884
	fz = 13
	fA = n & 255
	jW = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(fA == jW)|0 == 0 {
		goto bN
	}
	fF = fy
	cb = fz
bO:
	if cb == 0 {
		goto bP
	}
	fG = fF
	fH = cb
bQ:
	aY = fG
	fI = fH
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if n&255 == jY {
		goto bS
	}
	fJ = 1
	fK = fI - fJ
	if fK != 0 {
		aY = aY + fJ
		fI = fK
		goto bR
	}
bP:
	fL = 0
bT:
	if fL == 0 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	T = Fn1044(m, d+-52, d+-4, 24)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fM
	*(*int64)(unsafe.Add(a, uint32(p)+212)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = T
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = H
	j1 = m.G0
	I = j1 - 16
	m.G0 = I
	j2 = *(*int32)(unsafe.Add(a, uint32(p)+216))
	switch j2 - fM {
	case 0, 1:
		goto bW
	case 2:
		goto bX
	default:
	}
	m.StepsLeft = b - 1
	Fn957(m, p, T)
	a = m.M
	b = m.StepsLeft
J:
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(p)+212)) = fN
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fN
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = H
	m.G0 = I + 16
	i = h
	j = e
	k = f
	l = g
	goto b
aZ:
	fw = d + -4
	jS = *(*int32)(unsafe.Add(a, uint32(fw)))
	A = jS
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(aW == 9)|base.B2i32(aW == 32) != 0 {
		b8 = 1
		goto K
	}
	if aW != 194 {
		goto bZ
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if jV != 160 {
		goto d
	}
	b8 = 2
K:
	fx = b8 + A
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	A = fx
	goto bY
aL:
	jG = 8853902
	jH = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jH == n&255 {
		goto b0
	}
	jI = 8853903
	jJ = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if jJ == n&255 {
		aT = jI
		aU = 10
		goto j
	}
	fj = 9
	fk = 8853904
	fl = n & 255
	jK = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(fl == jK)|0 == 0 {
		goto b1
	}
	fq = fk
	b7 = fj
b2:
	if b7 == 0 {
		goto b3
	}
	aT = fq
	aU = b7
j:
	aV = aT
	fr = aU
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if n&255 == jM {
		goto b5
	}
	fs = 1
	ft = fr - fs
	if ft != 0 {
		aV = aV + fs
		fr = ft
		goto b4
	}
b3:
	fu = 0
b6:
	if fu == 0 {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	gP = Fn1042(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if gP != -9999999 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 540, 8712402, l1, o)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aK:
	ju = 8853902
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jv == n&255 {
		goto cb
	}
	jw = 8853903
	jx = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if jx == n&255 {
		aP = jw
		aQ = 10
		goto k
	}
	e6 = 9
	e7 = 8853904
	e8 = n & 255
	jy = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(e8 == jy)|0 == 0 {
		goto cc
	}
	fd = e7
	b4 = e6
cd:
	if b4 == 0 {
		goto ce
	}
	aP = fd
	aQ = b4
k:
	aR = aP
	fe = aQ
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if n&255 == jA {
		goto cg
	}
	ff = 1
	fg = fe - ff
	if fg != 0 {
		aR = aR + ff
		fe = fg
		goto cf
	}
ce:
	fh = 0
ch:
	if fh == 0 {
		goto ci
	}
cj:
	m.StepsLeft = b - 1
	gO = Fn1042(m, d+-4, 6)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if gO != -9999999 {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 533, 8712359, l1, o)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aR:
	jj = 8853902
	jk = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jk == n&255 {
		goto cm
	}
	jl = 8853903
	jm = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if jm == n&255 {
		aL = jl
		aM = 10
		goto l
	}
	eT = 9
	eU = 8853904
	eV = n & 255
	jn = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(eV == jn)|0 == 0 {
		goto cn
	}
	e0 = eU
	b1 = eT
co:
	if b1 == 0 {
		goto cp
	}
	aL = e0
	aM = b1
l:
	aN = aL
	e1 = aM
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if n&255 == jp {
		goto cr
	}
	e2 = 1
	e3 = e1 - e2
	if e3 != 0 {
		aN = aN + e2
		e1 = e3
		goto cq
	}
cp:
	e4 = 0
cs:
	if e4 == 0 {
		goto ct
	}
cu:
	m.StepsLeft = b - 1
	gN = Fn1043(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if gN != -9999999 {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 532, 8712447, l1, o)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aM:
	i8 = 8853902
	i9 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if i9 == n&255 {
		goto cx
	}
	ja = 8853903
	jb = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if jb == n&255 {
		aH = ja
		aI = 10
		goto m
	}
	eG = 9
	eH = 8853904
	eI = n & 255
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(eI == jc)|0 == 0 {
		goto cy
	}
	eN = eH
	bY = eG
cz:
	if bY == 0 {
		goto cA
	}
	aH = eN
	aI = bY
m:
	aJ = aH
	eO = aI
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if n&255 == je {
		goto cC
	}
	eP = 1
	eQ = eO - eP
	if eQ != 0 {
		aJ = aJ + eP
		eO = eQ
		goto cB
	}
cA:
	eR = 0
cD:
	if eR == 0 {
		goto cE
	}
cF:
	m.StepsLeft = b - 1
	gM = Fn1043(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if gM != -9999999 {
		goto cG
	}
cH:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 531, 8712266, l1, o)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aJ:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gH = *(*int64)(unsafe.Add(a, uint32(ep)+24))
	if gH == -9999999 {
		goto cI
	}
	bN = ep
	S = gH
cJ:
	bO = 0
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = o + bO
	aC = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	er = aC & 255
	if er == 0 {
		goto n
	}
	i0 = 8548479
	i1 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if i1 == aC&255 {
		goto cL
	}
	es = 4
	et = 8548480
	eu = aC & 255
	i2 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if base.B2i32(eu == i2)|0 == 0 {
		goto cM
	}
	ez = et
	bR = es
cN:
	if bR == 0 {
		goto cO
	}
	bS = ez
	bT = bR
L:
	aE = bS
	eA = bT
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aC&255 == i4 {
		goto cQ
	}
	eB = 1
	eC = eA - eB
	if eC != 0 {
		aE = aE + eB
		eA = eC
		goto cP
	}
cO:
	eD = 0
cR:
	if eD == 0 {
		goto cS
	}
	if S == 12 {
		goto cT
	}
	gI = 0
cU:
	gJ = 12
	if S != gJ {
		goto cV
	}
	gK = 0
cW:
	if er|32 == 97 {
		goto cX
	}
	gL = gK
cY:
	aF = G + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aF
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bU != 46 {
		goto cZ
	}
	eF = G + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eF
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if i5|32 != 109 {
		goto n
	}
	bV = G + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bV
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if i6 == 46 {
		cv = bV
		goto i
	}
n:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 530, 8712037, l1, o)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aI:
	iN = 8853902
	iO = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if iO == n&255 {
		goto c0
	}
	iP = 8853903
	iQ = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if iQ == n&255 {
		az = iP
		aA = 10
		goto o
	}
	ed = 9
	ee = 8853904
	ef = n & 255
	iR = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(ef == iR)|0 == 0 {
		goto c1
	}
	ek = ee
	bM = ed
c2:
	if bM == 0 {
		goto c3
	}
	az = ek
	aA = bM
o:
	aB = az
	el = aA
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if n&255 == iT {
		goto c5
	}
	em = 1
	en = el - em
	if en != 0 {
		aB = aB + em
		el = en
		goto c4
	}
c3:
	eo = 0
c6:
	if eo == 0 {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	gG = Fn1042(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iW)+24)) = gG
	if gG == -9999999 {
		goto c9
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iY)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aH:
	iB = 8853902
	iC = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if iC == n&255 {
		goto da
	}
	iD = 8853903
	iE = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if iE == n&255 {
		av = iD
		aw = 10
		goto p
	}
	d0 = 9
	d1 = 8853904
	d2 = n & 255
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(d2 == iF)|0 == 0 {
		goto db
	}
	d7 = d1
	bJ = d0
dc:
	if bJ == 0 {
		goto dd
	}
	av = d7
	aw = bJ
p:
	ax = av
	d8 = aw
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if n&255 == iH {
		goto df
	}
	d9 = 1
	ea = d8 - d9
	if ea != 0 {
		ax = ax + d9
		d8 = ea
		goto de
	}
dd:
	eb = 0
dg:
	if eb == 0 {
		goto dh
	}
di:
	m.StepsLeft = b - 1
	gF = Fn1042(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iK)+24)) = gF
	if gF == -9999999 {
		goto dj
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kY = *(*int64)(unsafe.Add(a, uint32(ec)+24))
	if 13 <= kY {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ec)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
a2:
	dL = 8853884
	dM = 13
	dN = n & 255
	it = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(dN == it)|0 == 0 {
		goto dl
	}
	dS = dL
	bG = dM
dm:
	if bG == 0 {
		goto dn
	}
	dT = dS
	dU = bG
do:
	at = dT
	dV = dU
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if n&255 == iv {
		goto dq
	}
	dW = 1
	dX = dV - dW
	if dX != 0 {
		at = at + dW
		dV = dX
		goto dp
	}
dn:
	dY = 0
dr:
	if dY == 0 {
		goto ds
	}
dt:
	dZ = d + -52
	m.StepsLeft = b - 1
	gE = Fn1044(m, dZ, d+-4, 19)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iy))) = gE
	if gE == -9999999 {
		goto du
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iA)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
a1:
	ih = 8853902
	ii = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if ii == n&255 {
		goto dv
	}
	ij = 8853903
	ik = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if ik == n&255 {
		ap = ij
		aq = 10
		goto q
	}
	dz = 9
	dA = 8853904
	dB = n & 255
	il = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(dB == il)|0 == 0 {
		goto dw
	}
	dG = dA
	bD = dz
dx:
	if bD == 0 {
		goto dy
	}
	ap = dG
	aq = bD
q:
	ar = ap
	dH = aq
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if n&255 == in {
		goto dA
	}
	dI = 1
	dJ = dH - dI
	if dJ != 0 {
		ar = ar + dI
		dH = dJ
		goto dz
	}
dy:
	dK = 0
dB:
	if dK == 0 {
		goto dC
	}
dD:
	m.StepsLeft = b - 1
	gD = Fn1042(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iq))) = gD
	if gD == -9999999 {
		goto dE
	}
	is = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(is)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h4 = 8853902
	h5 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if h5 == n&255 {
		goto dF
	}
	h6 = 8853903
	h7 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if h7 == n&255 {
		ak = h6
		al = 10
		goto r
	}
	dn = 9
	do = 8853904
	dp = n & 255
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(dp == h8)|0 == 0 {
		goto dG
	}
	du = do
	bA = dn
dH:
	if bA == 0 {
		goto dI
	}
	ak = du
	al = bA
r:
	am = ak
	dv = al
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if n&255 == ia {
		goto dK
	}
	dw = 1
	dx = dv - dw
	if dx != 0 {
		am = am + dw
		dv = dx
		goto dJ
	}
dI:
	dy = 0
dL:
	if dy == 0 {
		goto dM
	}
dN:
	m.StepsLeft = b - 1
	gC = Fn1043(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(id))) = gC
	if gC == -9999999 {
		goto dO
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(an)+188)) = 1
	R = *(*int64)(unsafe.Add(a, uint32(an)))
	if base.B2i32(99 < R)|base.B2i32(R == -9999999) != 0 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < ig {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	if R <= 69 {
		goto dP
	}
	*(*int64)(unsafe.Add(a, uint32(an))) = R + 1900
	i = h
	j = e
	k = f
	l = g
	goto b
aV:
	m.StepsLeft = b - 1
	dl = Fn1051(m, d+-4)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if dl == 0 {
		goto dQ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dm)+188)) = 1
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = base.I64_extend_i32_s(dl)
	i = h
	j = e
	k = f
	l = g
	goto b
aN:
	hQ = 8853902
	hR = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if hR == n&255 {
		goto dR
	}
	hS = 8853903
	hT = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if hT == n&255 {
		ag = hS
		ah = 10
		goto s
	}
	c9 = 9
	da = 8853904
	db = n & 255
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(db == hU)|0 == 0 {
		goto dS
	}
	dg = da
	bx = c9
dT:
	if bx == 0 {
		goto dU
	}
	ag = dg
	ah = bx
s:
	ai = ag
	dh = ah
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if n&255 == hW {
		goto dW
	}
	di = 1
	dj = dh - di
	if dj != 0 {
		ai = ai + di
		dh = dj
		goto dV
	}
dU:
	dk = 0
dX:
	if dk == 0 {
		goto dY
	}
dZ:
	m.StepsLeft = b - 1
	gB = Fn1042(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hZ)+8)) = gB
	if gB == -9999999 {
		goto d0
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(h1)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aD:
	hC = 8853902
	hD = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if hD == n&255 {
		goto d1
	}
	hE = 8853903
	hF = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if hF == n&255 {
		ac = hE
		ad = 10
		goto t
	}
	cX = 9
	cY = 8853904
	cZ = n & 255
	hG = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(cZ == hG)|0 == 0 {
		goto d2
	}
	c4 = cY
	bt = cX
d3:
	if bt == 0 {
		goto d4
	}
	ac = c4
	ad = bt
t:
	ae = ac
	c5 = ad
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if n&255 == hI {
		goto d6
	}
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		ae = ae + c6
		c5 = c7
		goto d5
	}
d4:
	c8 = 0
d7:
	if c8 == 0 {
		goto d8
	}
d9:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kW = *(*int64)(unsafe.Add(a, uint32(hK)))
	if kW == -9999999 {
		goto ea
	}
eb:
	m.StepsLeft = b - 1
	gz = Fn1042(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	if gz == -9999999 {
		goto ec
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kX = *(*int64)(unsafe.Add(a, uint32(bu)))
	if kX == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(bu)+188)) = 1
	hO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hO)+16)) = gz + gA
	hP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn973(m, hP)
	a = m.M
	b = m.StepsLeft
	i = h
	j = e
	k = f
	l = g
	goto b
aE:
	z = d + -4
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	cV = ht - 9
	if int32(1)<<(uint(cV)%32)&8388639 != 0 {
		goto ed
	}
	cW = 0
ee:
	if cW != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	hu = Fn992(m, cU, 8713897)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto u
	}
	hv = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hw = Fn992(m, hv, 8709084)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		goto u
	}
	hx = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hy = Fn992(m, hx, 8427375)
	a = m.M
	b = m.StepsLeft
	if hy == 0 {
		goto u
	}
	hz = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hA = Fn992(m, hz, 8615662)
	a = m.M
	b = m.StepsLeft
	if hA != 0 {
		goto M
	}
u:
	hB = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = hB + 2
M:
	i = h
	j = e
	k = f
	l = g
	goto b
aB:
	hh = 8853902
	hi = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if hi == n&255 {
		goto ef
	}
	hj = 8853903
	hk = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if hk == n&255 {
		Y = hj
		Z = 10
		goto v
	}
	cI = 9
	cJ = 8853904
	cK = n & 255
	hl = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(cK == hl)|0 == 0 {
		goto eg
	}
	cP = cJ
	bq = cI
eh:
	if bq == 0 {
		goto ei
	}
	Y = cP
	Z = bq
v:
	aa = Y
	cQ = Z
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if n&255 == hn {
		goto ek
	}
	cR = 1
	cS = cQ - cR
	if cS != 0 {
		aa = aa + cR
		cQ = cS
		goto ej
	}
ei:
	cT = 0
el:
	if cT == 0 {
		goto em
	}
en:
	m.StepsLeft = b - 1
	gy = Fn1042(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hq)+16)) = gy
	if gy == -9999999 {
		goto eo
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hs)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aU:
	m.StepsLeft = b - 1
	cH = Fn1052(m, d+-4)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if cH == 0 {
		goto ep
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(W)+196)) = bn
	*(*int32)(unsafe.Add(a, uint32(W)+168)) = bn
	hg = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+128)) = hg
	*(*int32)(unsafe.Add(a, uint32(W)+132)) = bn
	i = h
	j = e
	k = f
	l = g
	goto b
az:
	F = F + 8
	goto ay
ep:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 520, 8711669, l1, o)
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
ef:
	Y = hh
	Z = 11
	goto v
eg:
	X = cJ
	bo = cI
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = *(*int32)(unsafe.Add(a, uint32(X)))
	cL = hm ^ cK*16843009
	cM = -2139062144
	if (16843008-cL|cL)&cM != cM {
		Y = X
		Z = bo
		goto v
	}
	cN = 4
	cO = X + cN
	bp = bo - cN
	if 3 < uint32(bp) {
		X = cO
		bo = bp
		goto eq
	}
	cP = cO
	bq = bp
	goto eh
ek:
	cT = aa
	goto el
em:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 521, 8711634, l1, o)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
ed:
	cW = base.B2i32(uint32(cV) <= 23)
	goto ee
d1:
	ac = hC
	ad = 11
	goto t
d2:
	ab = cY
	br = cX
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ab)))
	c0 = hH ^ cZ*16843009
	c1 = -2139062144
	if (16843008-c0|c0)&c1 != c1 {
		ac = ab
		ad = br
		goto t
	}
	c2 = 4
	c3 = ab + c2
	bs = br - c2
	if 3 < uint32(bs) {
		ab = c3
		br = bs
		goto er
	}
	c4 = c3
	bt = bs
	goto d3
d6:
	c8 = ae
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 529, 8711174, l1, o)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 522, 8711836, l1, o)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dR:
	ag = hQ
	ah = 11
	goto s
dS:
	af = da
	bv = c9
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = *(*int32)(unsafe.Add(a, uint32(af)))
	dc = hV ^ db*16843009
	dd = -2139062144
	if (16843008-dc|dc)&dd != dd {
		ag = af
		ah = bv
		goto s
	}
	de = 4
	df = af + de
	bw = bv - de
	if 3 < uint32(bw) {
		af = df
		bv = bw
		goto es
	}
	dg = df
	bx = bw
	goto dT
dW:
	dk = ai
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 523, 8712194, l1, o)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dQ:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 524, 8712231, l1, o)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dF:
	ak = h4
	al = 11
	goto r
dG:
	aj = do
	by = dn
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	dq = h9 ^ dp*16843009
	dr = -2139062144
	if (16843008-dq|dq)&dr != dr {
		ak = aj
		al = by
		goto r
	}
	ds = 4
	dt = aj + ds
	bz = by - ds
	if 3 < uint32(bz) {
		aj = dt
		by = bz
		goto et
	}
	du = dt
	bA = bz
	goto dH
dK:
	dy = am
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 525, 8711918, l1, o)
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
dP:
	*(*int64)(unsafe.Add(a, uint32(an))) = R + 2000
	i = h
	j = e
	k = f
	l = g
	goto b
dv:
	ap = ih
	aq = 11
	goto q
dw:
	ao = dA
	bB = dz
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = *(*int32)(unsafe.Add(a, uint32(ao)))
	dC = im ^ dB*16843009
	dD = -2139062144
	if (16843008-dC|dC)&dD != dD {
		ap = ao
		aq = bB
		goto q
	}
	dE = 4
	dF = ao + dE
	bC = bB - dE
	if 3 < uint32(bC) {
		ao = dF
		bB = bC
		goto eu
	}
	dG = dF
	bD = bC
	goto dx
dA:
	dK = ar
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 526, 8711881, l1, o)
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
dl:
	as = dL
	bE = dM
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(as)))
	dO = iu ^ dN*16843009
	dP = -2139062144
	if (16843008-dO|dO)&dP != dP {
		dT = as
		dU = bE
		goto do
	}
	dQ = 4
	dR = as + dQ
	bF = bE - dQ
	if 3 < uint32(bF) {
		as = dR
		bE = bF
		goto ev
	}
	dS = dR
	bG = bF
	goto dm
dq:
	dY = at
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto dt
du:
	m.StepsLeft = b - 1
	Fn1054(m, dZ, 526, 8711954, l1, o)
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
da:
	av = iB
	aw = 11
	goto p
db:
	au = d1
	bH = d0
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(au)))
	d3 = iG ^ d2*16843009
	d4 = -2139062144
	if (16843008-d3|d3)&d4 != d4 {
		av = au
		aw = bH
		goto p
	}
	d5 = 4
	d6 = au + d5
	bI = bH - d5
	if 3 < uint32(bI) {
		au = d6
		bH = bI
		goto ew
	}
	d7 = d6
	bJ = bI
	goto dc
df:
	eb = ax
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto di
dj:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 527, 8711759, l1, o)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dk:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 528, 8882694, l1, o)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
c0:
	az = iN
	aA = 11
	goto o
c1:
	ay = ee
	bK = ed
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ay)))
	eg = iS ^ ef*16843009
	eh = -2139062144
	if (16843008-eg|eg)&eh != eh {
		az = ay
		aA = bK
		goto o
	}
	ei = 4
	ej = ay + ei
	bL = bK - ei
	if 3 < uint32(bL) {
		ay = ej
		bK = bL
		goto ex
	}
	ek = ej
	bM = bL
	goto c2
c5:
	eo = aB
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 527, 8711759, l1, o)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
cI:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 529, 8711122, l1, o)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kZ = *(*int64)(unsafe.Add(a, uint32(eq)+24))
	bN = eq
	S = kZ
	goto cJ
cL:
	bS = i0
	bT = 5
	goto L
cM:
	aD = et
	bP = es
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	ev = i3 ^ eu*16843009
	ew = -2139062144
	if (16843008-ev|ev)&ew != ew {
		bS = aD
		bT = bP
		goto L
	}
	ex = 4
	ey = aD + ex
	bQ = bP - ex
	if 3 < uint32(bQ) {
		aD = ey
		bP = bQ
		goto ey
	}
	ez = ey
	bR = bQ
	goto cN
cQ:
	eD = aE
	goto cR
cS:
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G + eE
	bO = bO + eE
	goto cK
cT:
	gI = -12
	goto cU
cV:
	gK = gJ
	goto cW
cX:
	gL = gI
	goto cY
cZ:
	if bU == 109 {
		cv = aF
		goto i
	}
	if bU != 77 {
		goto n
	}
	cv = aF
	goto i
cx:
	aH = i8
	aI = 11
	goto m
cy:
	aG = eH
	bW = eG
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aG)))
	eJ = jd ^ eI*16843009
	eK = -2139062144
	if (16843008-eJ|eJ)&eK != eK {
		aH = aG
		aI = bW
		goto m
	}
	eL = 4
	eM = aG + eL
	bX = bW - eL
	if 3 < uint32(bX) {
		aG = eM
		bW = bX
		goto ez
	}
	eN = eM
	bY = bX
	goto cz
cC:
	eR = aJ
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	goto cF
eA:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eS)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(eS)+32)) = gM
	i = h
	j = e
	k = f
	l = g
	goto b
cG:
	jh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jh == 2 {
		goto eA
	}
	goto cH
cm:
	aL = jj
	aM = 11
	goto l
cn:
	aK = eU
	bZ = eT
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aK)))
	eW = jo ^ eV*16843009
	eX = -2139062144
	if (16843008-eW|eW)&eX != eX {
		aL = aK
		aM = bZ
		goto l
	}
	eY = 4
	eZ = aK + eY
	b0 = bZ - eY
	if 3 < uint32(b0) {
		aK = eZ
		bZ = b0
		goto eB
	}
	e0 = eZ
	b1 = b0
	goto co
cr:
	e4 = aN
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto cu
eC:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(e5)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(e5)+40)) = gN
	i = h
	j = e
	k = f
	l = g
	goto b
cv:
	js = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if js == 2 {
		goto eC
	}
	goto cw
cb:
	aP = ju
	aQ = 11
	goto k
cc:
	aO = e7
	b2 = e6
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aO)))
	e9 = jz ^ e8*16843009
	fa = -2139062144
	if (16843008-e9|e9)&fa != fa {
		aP = aO
		aQ = b2
		goto k
	}
	fb = 4
	fc = aO + fb
	b3 = b2 - fb
	if 3 < uint32(b3) {
		aO = fc
		b2 = b3
		goto eD
	}
	fd = fc
	b4 = b3
	goto cd
cg:
	fh = aR
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto cj
eE:
	m.StepsLeft = b - 1
	lA = Fn18512(m, float64(10), base.F64_convert_i32_s(6-fi))
	a = m.M
	b = m.StepsLeft
	jF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jF)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(lA, base.F64_convert_i64_s(gO)))
	i = h
	j = e
	k = f
	l = g
	goto b
ck:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fi = jD - o
	if 0 < fi {
		goto eE
	}
	goto cl
b0:
	aT = jG
	aU = 11
	goto j
b1:
	aS = fk
	b5 = fj
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aS)))
	fm = jL ^ fl*16843009
	fn = -2139062144
	if (16843008-fm|fm)&fn != fn {
		aT = aS
		aU = b5
		goto j
	}
	fo = 4
	fp = aS + fo
	b6 = b5 - fo
	if 3 < uint32(b6) {
		aS = fp
		b5 = b6
		goto eF
	}
	fq = fp
	b7 = b6
	goto b2
b5:
	fu = aV
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto b8
eG:
	m.StepsLeft = b - 1
	lB = Fn18512(m, float64(10), base.F64_convert_i32_s(3-fv))
	a = m.M
	b = m.StepsLeft
	jR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jR)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(lB, base.F64_convert_i64_s(gP)), float64(1000)))
	i = h
	j = e
	k = f
	l = g
	goto b
b9:
	jP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fv = jP - o
	if 0 < fv {
		goto eG
	}
	goto ca
eH:
	i = h
	j = e
	k = f
	l = g
	goto b
d:
	goto eH
bZ:
	if aW != 226 {
		goto d
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if jT != 128 {
		goto d
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if jU != 175 {
		goto d
	}
	b8 = 3
	goto K
bN:
	aX = fy
	b9 = fz
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aX)))
	fB = jX ^ fA*16843009
	fC = -2139062144
	if (16843008-fB|fB)&fC != fC {
		fG = aX
		fH = b9
		goto bQ
	}
	fD = 4
	fE = aX + fD
	ca = b9 - fD
	if 3 < uint32(ca) {
		aX = fE
		b9 = ca
		goto eI
	}
	fF = fE
	cb = ca
	goto bO
bS:
	fL = aY
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 519, 8901954, l1, o)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto bV
bX:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cc
	j3 = *(*int32)(unsafe.Add(a, uint32(p)+64))
	m.StepsLeft = b - 1
	j4 = Fn954(m, T, j3, I+12, cc, cc)
	a = m.M
	b = m.StepsLeft
	k0 = *(*int64)(unsafe.Add(a, uint32(p)+176))
	k1 = int64(*(*int32)(unsafe.Add(a, uint32(I)+12)))
	m.StepsLeft = b - 1
	Fn957(m, p, k0+k1)
	a = m.M
	b = m.StepsLeft
	goto J
bW:
	m.StepsLeft = b - 1
	Fn957(m, p, base.I64_extend_i32_s(int32(0))+(T+base.I64_extend_i32_s(H)))
	a = m.M
	b = m.StepsLeft
	goto J
bL:
	J = J + 8
	goto bK
bM:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 534, 8712485, l1, o)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bJ:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 534, 8712067, l1, o)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bv:
	*(*int64)(unsafe.Add(a, uint32(r))) = 1970
	goto bw
bx:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
	goto by
bz:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 1
	goto bA
bB:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	goto bE
bF:
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
	goto bG
bH:
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 0
	goto bI
bt:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 535, 8727898, l1, o)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bu:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 536, 8711795, l1, o)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	i = fR
	j = e
	k = f
	l = g
	goto b
bm:
	L = ka
	N = 19
	goto c
bn:
	a0 = fT
	ce = fS
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = *(*int32)(unsafe.Add(a, uint32(a0)))
	fV = kh ^ fU*16843009
	fW = -2139062144
	if (16843008-fV|fV)&fW != fW {
		L = a0
		N = ce
		goto c
	}
	fX = 4
	fY = a0 + fX
	cf = ce - fX
	if 3 < uint32(cf) {
		a0 = fY
		ce = cf
		goto eJ
	}
	fZ = fY
	cg = cf
	goto bo
br:
	f3 = a1
	goto bs
bk:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 541, 8711996, l1, o)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = -9999999
	goto b
bh:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 542, 8712154, l1, o)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	i = h
	j = e
	k = -9999999
	l = g
	goto b
bi:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 543, 8876749, l1, o)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto bj
be:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 544, 8712108, l1, o)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	i = h
	j = -9999999
	k = f
	l = g
	goto b
bf:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 545, 8860010, l1, o)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	goto bg
bd:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 514, 8655373, l1, o)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
N:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(cj)+68)) = f8
	*(*int64)(unsafe.Add(a, uint32(cj)+212)) = 4294967297
	m.StepsLeft = b - 1
	kB = Fn18569(m, o+1, f8, 10)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f9)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(f9)+56)) = kB * f7
	i = h
	j = e
	k = f
	l = g
	goto b
eK:
	f7 = -60
	goto N
bb:
	a2 = o + 1
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a2
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if uint32((kz-48)&255) < 10 {
		a2 = a2 + 1
		goto eL
	}
	switch bk - 43 {
	case 0:
		f7 = 60
		goto N
	default:
		goto bc
	case 2:
		goto eK
	}
a4:
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 537, 8618291, l1, o)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	goto a5
S:
	m.StepsLeft = b - 1
	Fn1057(m, d+-52, 282, 8771259, l1, q)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto T
Z:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lc = *(*int64)(unsafe.Add(a, uint32(s)))
	if lc == -9999999 {
		goto eM
	}
eN:
	ld = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if ld == -9999999 {
		goto eO
	}
eP:
	le = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if le == -9999999 {
		goto eQ
	}
eR:
	lf = *(*int64)(unsafe.Add(a, uint32(s)+24))
	if lf == -9999999 {
		goto eS
	}
eT:
	lg = *(*int64)(unsafe.Add(a, uint32(s)+32))
	if lg == -9999999 {
		goto eU
	}
eV:
	lh = *(*int64)(unsafe.Add(a, uint32(s)+40))
	if lh == -9999999 {
		goto eW
	}
eX:
	li = *(*int64)(unsafe.Add(a, uint32(s)+48))
	if li == -9999999 {
		goto eY
	}
eZ:
	a3 = 0
	goto h
Y:
	gf = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = gf
	gR = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gR
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gR
	*(*int64)(unsafe.Add(a, uint32(u))) = 1970
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = a8
	a3 = gf
	goto h
X:
	O = O + 8
	goto W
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
ab:
	lk = *(*int64)(unsafe.Add(a, uint32(w)+32))
	if lk != -9999999 {
		goto O
	}
	ll = *(*int64)(unsafe.Add(a, uint32(w)+40))
	if ll != -9999999 {
		goto O
	}
	lm = *(*int64)(unsafe.Add(a, uint32(w)+48))
	if lm == -9999999 {
		cm = w
		goto B
	}
O:
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = kJ
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(a4)+32)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a5 = kK
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(a5)+40)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Q = kL
	goto ag
w:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gZ = *(*int64)(unsafe.Add(a, uint32(ct)+24))
	if gZ == -9999999 {
		goto e
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(ct)+32))
	if g0 == -9999999 {
		goto e
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(ct)+40))
	if g1 == -9999999 {
		goto e
	}
	g2 = 60
	if base.B2i32(uint64(gZ) < 24)&base.B2i32(uint64(g0) < uint64(g2))&base.B2i32(uint64(g1) < uint64(g2)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1057(m, d+-52, 258, 8718458, l1, q)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
e:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g3 = *(*int64)(unsafe.Add(a, uint32(cu)))
	if g3 == -9999999 {
		goto f
	}
	cA = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	if cA == -9999999 {
		goto f
	}
	cB = *(*int64)(unsafe.Add(a, uint32(cu)+16))
	if cB == -9999999 {
		goto f
	}
	if base.B2i32(uint64(cA-13) < 18446744073709551604)|base.B2i32(cB <= 0) != 0 {
		goto e0
	}
	m.StepsLeft = b - 1
	lz = Fn966(m, g3, cA)
	a = m.M
	b = m.StepsLeft
	gm = base.B2i32(cB <= lz)
e1:
	if gm != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1057(m, d+-52, 259, 8718430, l1, q)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
f:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l2 != 0 {
		goto e2
	}
	m.StepsLeft = b - 1
	Fn987(m, gn)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
e3:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.G0 = c - -64
	goto aa
C:
	gl = -9999999
	if base.B2i32(f == gl)&base.B2i32(e == gl) != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1057(m, d+-52, 259, 8718430, l1, q)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto w
ah:
	cn = -9999999
	if base.B2i32(base.B2i32(f != cn)|base.B2i32(g != cn) == 0)&base.B2i32(e == cn) != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1054(m, d+-52, 549, 8721045, l1, q)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto ai
ak:
	gg = 1
	goto al
am:
	gh = 1
	goto an
ao:
	gU = cw - gS
	goto ap
ar:
	cp = gj
	D = a9
	bb = ba
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp&1 != 0 {
		goto e5
	}
	cx = 365
e6:
	if cx < bb {
		goto e7
	}
	if cp&1 != 0 {
		goto e8
	}
	gk = 9423716
e9:
	cq = gk
	cy = 1
	bc = bb
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(B+8))) = cy
	gW = int64(*(*int32)(unsafe.Add(a, uint32(cq))))
	if gW < bc {
		goto fb
	}
	*(*int64)(unsafe.Add(a, uint32(B+16))) = bc
	goto w
x:
	cp = cr
	D = D + 1
	bb = bb - cx
	goto e4
e5:
	cx = 366
	goto e6
e7:
	*(*int64)(unsafe.Add(a, uint32(B))) = D
	if base.B2i32(D&3 == 0) == 0 {
		goto fc
	}
	lw = base.I64_rem_s(D, int64(100))
	if base.B2i32(lw == 0) == 0 {
		goto fd
	}
	lx = base.I64_rem_s(D, int64(400))
	cr = base.B2i32(lx == 0)
	goto x
fc:
	cr = 0
	goto x
fd:
	cr = 1
	goto x
e8:
	gk = 9423652
	goto e9
fb:
	cq = cq + 4
	cy = cy + 1
	bc = bc - gW
	goto fa
as:
	cs = 0
	cz = 365
	goto F
at:
	cs = 1
	cz = 366
	goto F
au:
	gY = 366
	goto av
e0:
	gm = 0
	goto e1
e2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = gn
	goto e3
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ez = Fn5017(m, 4, u, 0)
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
	Fn4509(m, 8476825, 0)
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
	Fn4966(m, L)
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
	eS = Fn5015(m, L, ae<<2)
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
	Fn4509(m, 8940069, e+32)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn4509(m, 8625674, 0)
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
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 8476940
	m.StepsLeft = b - 1
	Fn4509(m, 8515931, e+48)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto e
aM:
	m.StepsLeft = b - 1
	Fn4509(m, 8476987, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8684131
	m.StepsLeft = b - 1
	Fn4509(m, 8515931, e+16)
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
	ab = Fn18568(m, bm, e+136, 10)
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
	eD = Fn18568(m, aU-1, e+140, 10)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8476879
	m.StepsLeft = b - 1
	Fn4509(m, 8515931, e)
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
	cX = Fn5017(m, ae, 4, cW)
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
	Fn1562(m, u, l4)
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
	eZ = Fn4540(m)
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
	e2 = Fn4586(m, e1, c+16)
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
	Fn4697(m, l4)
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
	Fn4682(m, l4)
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
	Fn1562(m, u, l4)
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
	e6 = Fn18568(m, bz, c+84, 10)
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
	e9 = Fn18568(m, a2-1, c+92, 10)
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
	Fn730(m, l4, d, y-l0)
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
	Fn4683(m, au+8)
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
	Fn779(m, au, y-l0)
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
	Fn734(m, l4, d, f, av-f)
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
	Fn730(m, l4, d, aD)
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
	cm = Fn289(m, c+16, dL)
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
	Fn732(m, l4, d, cm)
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
	Fn4683(m, aw+8)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ax = av - f
	m.StepsLeft = b - 1
	ay = Fn5014(m, ax&-8+24)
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
	Fn784(m, aw, f, av-f)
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
	Fn4683(m, aC+8)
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
	Fn780(m, aC, cm)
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
	fy = Fn885(m, bU, 64, 8417858, c)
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
	Fn733(m, l4, d, c+16)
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
	Fn4683(m, aE+8)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dX = c + 16
	m.StepsLeft = b - 1
	aF = Fn18585(m, dX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn5014(m, aF&-8+24)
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
	Fn783(m, aE, bU)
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
	Fn4683(m, aH+8)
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
	Fn779(m, aH, aD)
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
	Fn4966(m, aJ)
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
	Fn734(m, l4, d, f, aa-f)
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
	aJ = Fn5017(m, 1, b4, d6)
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
	fO = Fn5017(m, 2, aI, 0)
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
	Fn4966(m, aK)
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
	Fn4683(m, aM+8)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aN = aa - f
	m.StepsLeft = b - 1
	aO = Fn5014(m, aN&-8+24)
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
	Fn784(m, aM, f, aa-f)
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
func Fn1803(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bh, c, ar, bi, U, bj, as, bk, bl, V, at, bm, bn, bo, C int32
	var bp, au, bq, br, av, D, bs, bt, bu, aw, W, w, bv, X, ax, ay int32
	var az, bw, d, Y, E, bx, e, by, bz, f, bA, aA, aB, aC, aD, aE int32
	var bB, aF, aG, bC, bD, p, bE, bF, q, aH, bG, aI, bH, bI, i, bJ int32
	var aJ, F, x, G, bK, bL, bM, aK, bN, aL, bO, bP, j, bQ, aM, H int32
	var y, I, bR, bS, bT, aN, bU, bV, bW, bX, aO, bY, bZ, aP, Z, aa int32
	var b0, J, K, aQ, b1, aR, b2, aS, aT, b3, b4, b5, k, b6, aU, L int32
	var N, aV, ab, b7, b8, b9, aW, ca, aX, aY, cb, cc, cd, l, ce, aZ int32
	var O, P, a0, ac, cf, cg, a1, ch, ci, cj, r, s, a2, z, ck, a3 int32
	var cl, cm, cn, n, co, a4, a5, Q, ad, R, cp, ae, cq, cr, a6, A int32
	var cs, a7, ct, cu, cv, o, cw, a8, a9, S, af, T, cx, ag, cy, cz int32
	var ba, cA, cB, cC, cD, cE, cF, bb, bc, ah, ai, aj, ak, cG int32
	var t, g, bd, al, be, am, h, u, v, bf, an, cH, cI, ao, cJ, cK float64
	var bg, ap, cL, cM, aq, cN, cO, cP float64
	_, _, _ = bW, ci, cC
	B = 0
	bh = m.G0
	c = bh - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = B
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar&-2 != 2 {
		goto o
	}
	U = l0 + 48
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((bj-4)&255) <= 2 {
		goto p
	}
	as = 1
	m.StepsLeft = b - 1
	bk = Fn702(m, U, c+252, as)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		bb = U
		bc = as
		goto g
	}
q:
	V = l0 - -64
	at = 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if uint32((bm-4)&255) <= uint32(at) {
		goto r
	}
	m.StepsLeft = b - 1
	bn = Fn702(m, V, c+248, 2)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		bb = V
		bc = at
		goto g
	}
s:
	if ar == 2 {
		goto h
	}
	C = l0 + 80
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bp&254 == 4 {
		goto t
	}
	au = 3
	m.StepsLeft = b - 1
	bq = Fn701(m, C, c+244, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto h
	}
	ah = 22
	ai = C
	aj = au
	ak = 9
i:
	m.StepsLeft = b - 1
	Fn673(m, ak, aj, 0, ah, ai)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi == 0 {
		ah = 0
		ai = B
		aj = B
		ak = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	ah = 24
	ai = bb
	aj = bc
	ak = 9
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = U
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = V
	goto s
j:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	e = Fn1804(m, bx, 1, c+212, c+216)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+248))
	m.StepsLeft = b - 1
	f = Fn1804(m, bz, 2, c+196, c+200)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if base.B2i32(5 < uint32(e))|base.B2i32(6 <= uint32(f)) == 0 {
		goto u
	}
	if base.B2i32(5 < uint32(f))&base.B2i32(6 <= uint32(e)) == 0 {
		goto v
	}
	if Y != 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+248))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+16)))
	if uint32(q) < uint32(p) {
		goto x
	}
	if uint32(p) < uint32(q) {
		goto y
	}
	m.StepsLeft = b - 1
	aN = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 6
	bV = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bV
	m.StepsLeft = b - 1
	bW = Fn4587(m, aN, c+224)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bs == 5 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	if w < 0 {
		goto A
	}
	X = w
B:
	ax = X
	ay = int32(uint32(w) >> 31)
	am = base.F64_convert_i32_u(X)
	az = 0
C:
	if base.F64_ne(am, float64(0)) != 0 {
		d = ax
		Y = az
		E = ay
		h = am
		goto j
	}
	m.StepsLeft = b - 1
	Fn680(m, 3, 8896878, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
h:
	av = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if av != 0 {
		D = av
		goto k
	}
	d = 1
	Y = 0
	E = B
	h = float64(1)
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = C
	D = C
	goto k
z:
	t = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto D
	}
	if base.F64_ne(t, t) != 0 {
		goto E
	}
	aw = base.F64_lt(t, float64(0))
	if aw != 0 {
		goto F
	}
	g = t
G:
	if base.F64_gt(g, float64(2.147483647e+09))|base.F64_lt(g, float64(-2.147483648e+09)) != 0 {
		goto H
	}
	W = base.I32_trunc_sat_f64_s(g)
I:
	ax = W
	ay = aw
	am = g
	az = base.F64_ne(base.F64_convert_i32_s(W), g)
	goto C
D:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8748052, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8748014, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
F:
	g = base.F64_neg(t)
	goto G
H:
	bd = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bd)), g)
	if base.F64_lt(al, float64(0)) != 0 {
		goto J
	}
	be = al
K:
	W = base.I32_trunc_sat_f64_u(be)
	goto I
J:
	be = base.F64_add(base.F64_ceil(al), bd)
	goto K
A:
	if w != -2147483648 {
		X = 0 - w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = -2147483648
	m.StepsLeft = b - 1
	Fn680(m, 3, 8758827, c+192)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8910830, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8499342, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
d:
	aQ = 5
	if Y|(base.B2i32(K == aQ)|base.B2i32(J == aQ)) == 1 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+212))
	s = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if s < r {
		goto M
	}
	if r < s {
		goto N
	}
	m.StepsLeft = b - 1
	ba = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 4
	cB = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cB
	m.StepsLeft = b - 1
	cC = Fn4587(m, ba, c+224)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
u:
	J = e
	K = f
	goto d
f:
	b0 = *(*int32)(unsafe.Add(a, _consts[16]))
	if b0 != 0 {
		goto b
	}
	J = Z
	K = aa
	goto d
l:
	Z = aP
	aa = f
	goto f
v:
	if uint32(e) <= 5 {
		goto O
	}
	if 5 < uint32(f) {
		aP = e
		goto l
	}
	aB = 4
	if e == 7 {
		aP = aB
		goto l
	}
	aC = aB
	aD = f
	aE = 8896417
P:
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, aE, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Z = aC
	aa = aD
	goto f
O:
	aA = 4
	if f == 7 {
		Z = e
		aa = aA
		goto f
	}
	aC = e
	aD = aA
	aE = 8896550
	goto P
Q:
	aO = 0
	m.StepsLeft = b - 1
	Fn18325(m, aO, 2, 8896315, aO)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if bZ != 0 {
		goto b
	}
	J = 4
	K = aF
	goto d
w:
	aF = 4
	aG = 6
	if base.B2i32(e == aG)|base.B2i32(f == aG) != 0 {
		goto Q
	}
	J = 4
	K = aF
	goto d
x:
	aH = p - q
	if aH < d {
		goto c
	}
	bG = base.I32_div_s(aH, d)
	m.StepsLeft = b - 1
	aI = Fn4543(m, bG+1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	m.StepsLeft = b - 1
	Fn4549(m, aI)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = p
	x = aJ
	G = bJ + aJ<<4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(q <= F) {
		*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
		*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
		bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
		bM = *(*int32)(unsafe.Add(a, uint32(i)+24))
		*(*int32)(unsafe.Add(a, uint32(i)+24)) = bM - bL + x
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F&255<<2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	F = F - d
	x = x + 1
	G = G + 16
	goto R
y:
	if E != 0 {
		goto e
	}
	aK = q - p
	if aK < d {
		goto c
	}
	bN = base.I32_div_s(aK, d)
	m.StepsLeft = b - 1
	aL = Fn4543(m, bN+1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
	m.StepsLeft = b - 1
	Fn4549(m, aL)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	H = p
	y = aM
	I = bQ + aM<<4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(H <= q) {
		*(*int32)(unsafe.Add(a, uint32(j)+36)) = y
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
		bS = *(*int32)(unsafe.Add(a, uint32(j)+20))
		*(*int32)(unsafe.Add(a, uint32(j)+20)) = y
		bT = *(*int32)(unsafe.Add(a, uint32(j)+24))
		*(*int32)(unsafe.Add(a, uint32(j)+24)) = bT - bS + y
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H&255<<2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	H = H + d
	y = y + 1
	I = I + 16
	goto S
L:
	u = *(*float64)(unsafe.Add(a, uint32(c)+216))
	v = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_gt(u, v) != 0 {
		goto T
	}
	if base.F64_lt(u, v) != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	a1 = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 5
	cP = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(c)+224)) = cP
	m.StepsLeft = b - 1
	ci = Fn4587(m, a1, c+224)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
T:
	bf = base.F64_sub(u, v)
	if base.F64_lt(bf, h) != 0 {
		goto c
	}
	an = base.F64_add(base.F64_div(bf, h), float64(1))
	if base.F64_ge(an, float64(3.3554432e+07)) != 0 {
		goto V
	}
	aR = 0
	m.StepsLeft = b - 1
	cH = Fn1467(m, an, aR, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aS = base.I32_trunc_sat_f64_u(cH)
	m.StepsLeft = b - 1
	aT = Fn4543(m, aS)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	m.StepsLeft = b - 1
	b4 = Fn4550(m, aT)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cI = *(*float64)(unsafe.Add(a, uint32(c)+216))
	L = b6 + aU<<4
	N = aR
	ao = cI
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) <= uint32(N) {
		goto m
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_ge(ao, cJ) == 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(L))) = ao
	*(*int32)(unsafe.Add(a, uint32(L+8))) = 5
	cK = *(*float64)(unsafe.Add(a, uint32(c)+216))
	aV = N + 1
	L = L + 16
	N = aV
	ao = base.F64_sub(cK, base.F64_mul(h, base.F64_convert_i32_u(aV)))
	goto W
V:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+24))) = h
	*(*float64)(unsafe.Add(a, uint32(c+16))) = u
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(an, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn4509(m, 8636104, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	ab = N + aU
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ab
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab + (b8 - b7)
	goto b
m:
	goto X
U:
	if E != 0 {
		goto e
	}
	bg = base.F64_sub(v, u)
	if base.F64_lt(bg, h) != 0 {
		goto c
	}
	ap = base.F64_add(base.F64_div(bg, h), float64(1))
	if base.F64_ge(ap, float64(3.3554432e+07)) != 0 {
		goto Y
	}
	aW = 0
	m.StepsLeft = b - 1
	cL = Fn1467(m, ap, aW, 1)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aX = base.I32_trunc_sat_f64_u(cL)
	m.StepsLeft = b - 1
	aY = Fn4543(m, aX)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	m.StepsLeft = b - 1
	cc = Fn4550(m, aY)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+216))
	O = ce + aZ<<4
	P = aW
	aq = cM
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) <= uint32(P) {
		goto n
	}
	cN = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_le(aq, cN) == 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(O))) = aq
	*(*int32)(unsafe.Add(a, uint32(O+8))) = 5
	a0 = P + 1
	cO = *(*float64)(unsafe.Add(a, uint32(c)+216))
	O = O + 16
	P = a0
	aq = base.F64_add(base.F64_mul(h, base.F64_convert_i32_u(a0)), cO)
	goto Z
Y:
	*(*int64)(unsafe.Add(a, uint32(c+80))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+72))) = h
	*(*float64)(unsafe.Add(a, uint32(c - -64))) = v
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(ap, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn4509(m, 8636104, c+48)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	ac = P + aZ
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ac
	cf = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ac
	cg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ac + (cg - cf)
	goto b
n:
	goto aa
M:
	a2 = r - s
	if uint32(a2) < uint32(d) {
		goto c
	}
	z = base.I32_div_u_s(a2, d)
	if 33554431 <= uint32(z) {
		goto ab
	}
	m.StepsLeft = b - 1
	a3 = Fn4543(m, z+1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	m.StepsLeft = b - 1
	cm = Fn4550(m, a3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a5 = 0
	Q = co + a4<<4
	ad = a5
	R = a5
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(z) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	ae = R + a4
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ae
	cq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ae
	cr = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ae + (cr - cq)
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(c+128))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+120))) = base.I64_extend_i32_u(z)
	*(*int32)(unsafe.Add(a, uint32(c+112))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_u(z - 33554431)
	m.StepsLeft = b - 1
	Fn4509(m, 8899794, c+96)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
ad:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + cp
	Q = Q + 16
	ad = ad - d
	R = R + 1
	goto ac
N:
	if E != 0 {
		goto e
	}
	a6 = s - r
	if uint32(a6) < uint32(d) {
		goto c
	}
	A = base.I32_div_u_s(a6, d)
	if 33554431 <= uint32(A) {
		goto ae
	}
	m.StepsLeft = b - 1
	a7 = Fn4543(m, A+1)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	m.StepsLeft = b - 1
	cu = Fn4550(m, a7)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a9 = 0
	S = cw + a8<<4
	af = a9
	T = a9
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(A) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	ag = T + a8
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = ag
	cy = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ag
	cz = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ag + (cz - cy)
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(c+176))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+168))) = base.I64_extend_i32_u(A)
	*(*int32)(unsafe.Add(a, uint32(c+160))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = base.I64_extend_i32_u(A - 33554431)
	m.StepsLeft = b - 1
	Fn4509(m, 8899794, c+144)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(S))) = af + cx
	S = S + 16
	af = af + d
	T = T + 1
	goto af
}
func Fn5725(m *base.Module, l0 int32, l1 int32) {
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
	Fn5470(m, x)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5431(m, x)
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
	Fn5723(m, d, c, 1032, 8963340, n, 0)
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
	nK = *(*int32)(unsafe.Add(b, _consts[17]))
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
	hV = 8415791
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
	aW = Fn5506(m, c, 8482776)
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
	hN = 8674312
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
	dO = Fn5477(m, c)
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
	dP = Fn5419(m, dO, y+12)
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
	nr = *(*int32)(unsafe.Add(b, _consts[17]))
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
	hR = 8674654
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
	Fn5723(m, d, c, 1085, 8958542, hU, hU)
	b = m.M
	a = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto d
at:
	m.StepsLeft = a - 1
	Fn5725(m, d, c)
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
	m8 = Fn5510(m, c, 8482776, 8993003)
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
	d8 = 8674312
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
	eb = 8644400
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
	ee = 8594861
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
	Fn5723(m, d, c, 1035, 8958884, im, 0)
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
	ff = 8635569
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
	fO = 8687181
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
	g2 = 8442084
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
	F = Fn5506(m, c, 8674312)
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
	g8 = Fn5462(m, c, mv, 8674312, F)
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
	Fn5723(m, d, c, 1008, 8957361, F, g9)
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
	Fn5509(m, c, 8674312)
	b = m.M
	a = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	m.T0[mz].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dd = Fn5506(m, c, 8482776)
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
	ha = 8645937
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
	mH = Fn5510(m, aH, 8482776, 8993003)
	b = m.M
	a = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto d
bi:
	aY = *(*int32)(unsafe.Add(b, uint32(d4)+8))
	d5 = 8895560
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
	en = 8674312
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
	eI = 8665746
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
	eR = 8635450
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
	e0 = 8668817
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
	e9 = 8397308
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
	fc = 8482776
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
	Fn5723(m, d, c, 1113, 8962570, i9, ja)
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
	ek = 8895560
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
	eq = 8442084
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
	et = 8645937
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
	ew = 8635511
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
	ez = 8635559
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
	eC = 8594861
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
	eF = 8668804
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
	Fn5723(m, d, c, 1034, 8962598, iw, ix)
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
	eL = 8644400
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
	eO = 8772219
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
	Fn5723(m, d, c, 1034, 8962598, iC, iD)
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
	eU = 8635569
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
	eX = 8687181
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
	Fn5723(m, d, c, 1034, 8962598, iI, iJ)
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
	e3 = 8430246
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
	e6 = 8668804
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
	Fn5723(m, d, c, 1034, 8962598, iO, iP)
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
	t = Fn5443(m, iS, iT, 1)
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
	ae = Fn5199(m, t)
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
	Fn5188(m, ae)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
ay:
	i6 = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, c, 1050, 8964286, iX, t)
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
	Fn5723(m, d, c, 1118, 8969229, i0, t)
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
	Fn5723(m, d, c, 1117, 8976232, i3, t)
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
	fi = Fn5506(m, c, 8482776)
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
	fk = Fn5506(m, ah, 8482776)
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
	o = Fn5506(m, c, 8635450)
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
	ai = Fn5199(m, o)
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
	Fn5188(m, ai)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	z = Fn5493(m, jy, c)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5206(m, o, z)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if n == 0 {
		goto dv
	}
	jI = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, fr, 1033, 8962344, n, fr)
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
	Fn5723(m, d, c, 1052, 8969785, fl, fl)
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
	ji = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, c, 1041, 8963260, o, 0)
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
	jo = *(*int32)(unsafe.Add(b, _consts[17]))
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
	jm = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, c, 1041, 8963294, o, 0)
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
	Fn5188(m, ai)
	b = m.M
	a = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = *(*int32)(unsafe.Add(b, _consts[17]))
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
	js = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, c, 1041, 8963218, o, 0)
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
	jE = *(*int32)(unsafe.Add(b, _consts[17]))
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
	jG = *(*int32)(unsafe.Add(b, _consts[17]))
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
	jC = *(*int32)(unsafe.Add(b, _consts[17]))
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
	jK = *(*int32)(unsafe.Add(b, _consts[17]))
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
	q = Fn5724(m, d, n)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if q == 0 {
		goto dL
	}
	jU = *(*int32)(unsafe.Add(b, _consts[18]))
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
	j1 = Fn5058(m, n)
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
	j5 = Fn5504(m, ak, 8482776)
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
	j7 = Fn5510(m, ak, 8482776, g)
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
	j9 = *(*int32)(unsafe.Add(b, _consts[18]))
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
	Fn5520(m, fA, fB, kd, 18, 0)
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
	Fn5725(m, d, ci)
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
	kt = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, fs, 1065, 8964134, n, fs)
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
	Fn5520(m, fu, fv, jY, 18, 0)
	b = m.M
	a = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5438(m, q)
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
	cg = Fn5549(m, cf, fD, h9, fD)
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
	Fn5520(m, fF, fG, kj, 18, 0)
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
	Fn5723(m, d, q, 1022, 8954636, kn, 0)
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
	kr = *(*int32)(unsafe.Add(b, _consts[17]))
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
	B = Fn5506(m, c, 8635450)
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
	C = Fn5493(m, ky, c)
	b = m.M
	a = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5206(m, B, C)
	b = m.M
	a = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if i == 0 {
		goto d9
	}
	kG = *(*int32)(unsafe.Add(b, _consts[17]))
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
	fS = Fn5506(m, c, 8482776)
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
	fU = Fn5506(m, ao, 8482776)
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
	Fn5723(m, d, cr, 1044, 8962386, i, cr)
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
	me = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, c, 1052, 8969837, fR, fR)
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
	Fn5723(m, d, c, 1041, 8963737, B, 0)
	b = m.M
	a = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(b, _consts[17]))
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
	kE = *(*int32)(unsafe.Add(b, _consts[17]))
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
	kI = *(*int32)(unsafe.Add(b, _consts[17]))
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
	p = Fn5724(m, d, i)
	b = m.M
	a = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if p == 0 {
		goto en
	}
	kV = *(*int32)(unsafe.Add(b, _consts[18]))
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
	k2 = Fn5058(m, i)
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
	k6 = Fn5504(m, aq, 8482776)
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
	k8 = Fn5510(m, aq, 8482776, u)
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
	la = *(*int32)(unsafe.Add(b, _consts[18]))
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
	Fn5520(m, f6, f7, le, 18, 0)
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
	Fn5723(m, d, c, 1065, 8964134, i, f0)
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
	Fn5520(m, f1, f2, kZ, 18, 0)
	b = m.M
	a = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5438(m, p)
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
	Fn5725(m, d, cB)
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
	gl = 8541375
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
	gp = 8895560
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
	Fn5723(m, d, c, 1038, 8966101, i, gs)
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
	Fn5723(m, d, lh, 1065, 8973904, cx, cx)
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
	cy = Fn5549(m, cv, f8, d3, f8)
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
	Fn5520(m, f9, ga, ln, 18, 0)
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
	Fn5723(m, d, p, 1022, 8954636, lr, 0)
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
	Fn5723(m, d, c, 1022, 8961305, i, gk)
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
	gu = 8430246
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
	gC = 8668804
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
	gF = 8895560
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
	s = Fn5506(m, h, 8674312)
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
	Fn5723(m, d, c, 1053, 8970689, i, 0)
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
	gT = 8415791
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
	gW = 8895560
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
	lP = Fn5763(m, lO, 0)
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
	Fn5723(m, d, c, 1107, 8965927, i, 0)
	b = m.M
	a = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto f
e2:
	cL = *(*int32)(unsafe.Add(b, uint32(gx)+8))
	gy = 8895560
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
	lX = Fn5763(m, lW, s)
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
	l2 = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, c, 1013, 8965992, i, s)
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
	l9 = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, c, 1043, 8963775, i, 0)
	b = m.M
	a = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(b, _consts[17]))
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
	hd = 8674312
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
	hg = 8674654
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
	hj = 8644400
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
	mM = Fn5504(m, c, 8482776)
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
	dq = Fn5506(m, aM, 8482776)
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
	mQ = Fn5510(m, c, 8482776, dq)
	b = m.M
	a = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	mS = *(*int32)(unsafe.Add(b, _consts[17]))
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
	g5 = 8645937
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
	G = Fn5450(m, mk, ml, 8674312, 0)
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
	mo = Fn5466(m, mn, G)
	b = m.M
	a = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(b, uint32(G)+32))
	m.StepsLeft = a - 1
	mr = Fn5440(m, mq, F)
	b = m.M
	a = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	mt = Fn5468(m, G, mr)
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
	mE = *(*int32)(unsafe.Add(b, _consts[17]))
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
	mC = Fn5510(m, aH, 8482776, dd)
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
	hn = 8432072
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
	hz = 8674465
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
	Fn5723(m, d, c, 1084, 8958492, hE, hE)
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
	hs = 8674465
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
	hw = 8674654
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
	Fn5723(m, d, c, 1066, 8958441, hD, hD)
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
	hG = 8644400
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
	hJ = 8594861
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
	hQ = Fn5501(m, c, ne)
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
	nj = Fn5510(m, c, 8482776, ni)
	b = m.M
	a = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5494(m, c, dP)
	b = m.M
	a = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
gu:
	nm = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	m.T0[nm].(func(*base.Module, int32))(m, dP)
	b = m.M
	a = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(b, uint32(y)+12))
	np = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5723(m, d, c, 1097, 8961541, ng, 0)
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
	ny = Fn5504(m, w, 8482776)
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
	nA = Fn5510(m, w, 8482776, aW)
	b = m.M
	a = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
aM:
	h0 = *(*int32)(unsafe.Add(b, uint32(w)+24))
	m.StepsLeft = a - 1
	Fn5470(m, w)
	b = m.M
	a = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	nD = Fn5463(m, hZ, w)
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
	nF = *(*int32)(unsafe.Add(b, _consts[17]))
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
	nI = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn5470(m, e)
	b = m.M
	a = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5431(m, e)
	b = m.M
	a = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	goto aq
	goto aq
}
func Fn6038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	hJ = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if base.B2i32(cv == 0)|base.B2i32(cv != hJ) != 0 {
		cz = cv
		cA = hJ
		goto x
	}
	cw = aW + 2
	cx = 8895710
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
	hL = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if base.B2i32(cB == 0)|base.B2i32(cB != hL) != 0 {
		cF = cB
		cG = hL
		goto z
	}
	cC = ae + 2
	cD = 8895710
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
	Fn6023(m, aU)
	b = m.M
	a = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6023(m, aV)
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
	Fn6023(m, hH)
	b = m.M
	a = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto b
	}
	goto c
B:
	m.StepsLeft = a - 1
	Fn6023(m, hF)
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
	g = Fn6039(m, l5, float64(0))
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
	d3 = 10698560
aJ:
	d4 = d3
aK:
	i3 = *(*int32)(unsafe.Add(b, uint32(d4+be<<2-4)))
	d5 = int32(uint32(an)>>2) - iZ + i0 + an*365 + i3
aL:
	m.StepsLeft = a - 1
	j = Fn6039(m, l1, float64(-50400))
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
	ed = 10698560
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
	A = Fn6039(m, l1, float64(50400))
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
	ex = 10698560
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
	Fn6023(m, j)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6023(m, g)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6023(m, A)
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
	h3 = *(*int32)(unsafe.Add(b, uint32(cW)+uint32(_consts[20])))
	a6 = h3 + cV
	h4 = *(*int32)(unsafe.Add(b, uint32(cW)+uint32(_consts[21])))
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
	Fn6023(m, eO)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6023(m, eP)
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
	f = Fn6039(m, l1, float64(0))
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
	da = 10698560
bw:
	db = da
bx:
	il = *(*int32)(unsafe.Add(b, uint32(db+a8<<2-4)))
	dc = int32(uint32(ah)>>2) - ih + ii + ah*365 + il
by:
	m.StepsLeft = a - 1
	i = Fn6039(m, l5, float64(50400))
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
	dk = 10698560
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
	z = Fn6039(m, l5, float64(-50400))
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
	dE = 10698560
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
	Fn6023(m, f)
	b = m.M
	a = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6023(m, i)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6023(m, z)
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
	c7 = 10698560
b1:
	c8 = c7
b2:
	ig = *(*int32)(unsafe.Add(b, uint32(c8+a8<<2-4)))
	dc = ig + (id + k*365 + ic + ib)
	goto by
bY:
	if ia != 0 {
		c8 = 10698560
		goto b2
	}
	goto bZ
b0:
	c7 = 10698608
	goto b1
bt:
	if ij != 0 {
		db = 10698560
		goto bx
	}
	goto bu
bv:
	da = 10698608
	goto bw
bz:
	m.StepsLeft = a - 1
	Fn6023(m, f)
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
	dh = 10698560
b6:
	di = dh
b7:
	it = *(*int32)(unsafe.Add(b, uint32(di+ba<<2-4)))
	dm = it + (ir + l*365 + iq + ip)
	goto bI
b3:
	if io != 0 {
		di = 10698560
		goto b7
	}
	goto b4
b5:
	dh = 10698608
	goto b6
bD:
	if iw != 0 {
		dl = 10698560
		goto bH
	}
	goto bE
bF:
	dk = 10698608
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
	dB = 10698560
cb:
	dC = dB
cc:
	iH = *(*int32)(unsafe.Add(b, uint32(dC+bc<<2-4)))
	dG = iH + (iF + n*365 + iE + iD)
	goto bR
b8:
	if iC != 0 {
		dC = 10698560
		goto cc
	}
	goto b9
ca:
	dB = 10698608
	goto cb
bM:
	if iK != 0 {
		dF = 10698560
		goto bQ
	}
	goto bN
bO:
	dE = 10698608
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
	d0 = 10698560
cg:
	d1 = d0
ch:
	iY = *(*int32)(unsafe.Add(b, uint32(d1+be<<2-4)))
	d5 = iY + (iW + o*365 + iV + iU)
	goto aL
cd:
	if iT != 0 {
		d1 = 10698560
		goto ch
	}
	goto ce
cf:
	d0 = 10698608
	goto cg
aG:
	if i1 != 0 {
		d4 = 10698560
		goto aK
	}
	goto aH
aI:
	d3 = 10698608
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
	ea = 10698560
cl:
	eb = ea
cm:
	ja = *(*int32)(unsafe.Add(b, uint32(eb+bg<<2-4)))
	ef = ja + (i8 + p*365 + i7 + i6)
	goto aU
ci:
	if i5 != 0 {
		eb = 10698560
		goto cm
	}
	goto cj
ck:
	ea = 10698608
	goto cl
aP:
	if jd != 0 {
		ee = 10698560
		goto aT
	}
	goto aQ
aR:
	ed = 10698608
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
	eu = 10698560
cq:
	ev = eu
cr:
	jo = *(*int32)(unsafe.Add(b, uint32(ev+bi<<2-4)))
	ez = jo + (jm + q*365 + jl + jk)
	goto a3
cn:
	if jj != 0 {
		ev = 10698560
		goto cr
	}
	goto co
cp:
	eu = 10698608
	goto cq
aY:
	if jr != 0 {
		ey = 10698560
		goto a2
	}
	goto aZ
a0:
	ex = 10698608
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
	t = Fn6039(m, l5, float64(0))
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
	e0 = 10698560
cy:
	e1 = e0
cz:
	jM = *(*int32)(unsafe.Add(b, uint32(e1+bk<<2-4)))
	e2 = int32(uint32(at)>>2) - jI + jJ + at*365 + jM
cA:
	m.StepsLeft = a - 1
	B = Fn6039(m, l1, float64(0))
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
	fc = 10698560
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
	Fn6023(m, B)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6023(m, t)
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
	eX = 10698560
cQ:
	eY = eX
cR:
	jH = *(*int32)(unsafe.Add(b, uint32(eY+bk<<2-4)))
	e2 = jH + (jF + r*365 + jE + jD)
	goto cA
cN:
	if jC != 0 {
		eY = 10698560
		goto cR
	}
	goto cO
cP:
	eX = 10698608
	goto cQ
cv:
	if jK != 0 {
		e1 = 10698560
		goto cz
	}
	goto cw
cx:
	e0 = 10698608
	goto cy
cB:
	m.StepsLeft = a - 1
	Fn6023(m, t)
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
	e9 = 10698560
cV:
	fa = e9
cW:
	jU = *(*int32)(unsafe.Add(b, uint32(fa+bm<<2-4)))
	fe = jU + (jS + s*365 + jR + jQ)
	goto cK
cS:
	if jP != 0 {
		fa = 10698560
		goto cW
	}
	goto cT
cU:
	e9 = 10698608
	goto cV
cF:
	if jX != 0 {
		fd = 10698560
		goto cJ
	}
	goto cG
cH:
	fc = 10698608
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
	j4 = *(*int32)(unsafe.Add(b, uint32(fr<<2)+uint32(_consts[22])))
	ax = j4
	goto bl
bm:
	j5 = *(*int32)(unsafe.Add(b, uint32(fs<<2)+uint32(_consts[22])))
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
func Fn8384(m *base.Module, l0 int32) int32 {
	return 114
}
func Fn12046(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, dr, d, ds, dt, du, bf, dv, dw, Y, dx, dy, aE, aZ, dz, T int32
	var dA, dB, bg, dC, b5, dD, dE, dF, aF, dG, bh, dH, b6, dI, dJ, dK int32
	var aG, dL, bi, dM, b7, dN, dO, dP, aH, dQ, bj, dR, b8, dS, dT, dU int32
	var aI, dV, bk, dW, b9, dX, dY, dZ, aJ, d0, bl, d1, ca, d2, d3, d4 int32
	var aK, d5, bm, d6, cb, d7, d8, d9, aL, ea, bn, eb, cc, ec, ed, ee int32
	var aM, as, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, bo, ev, ew, ex, ey, ez, bp, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, cd, eM, eN, eO, ak, eP, bq, eQ, I, ce, af int32
	var eR, ag, eS, eT, br, eU, cf, eV, eW, eX, aN, eY, bs, eZ, cg, e0 int32
	var e1, e2, aO, e3, bt, e4, ch, e5, e6, e7, aP, e8, bu, e9, ci, fa int32
	var fb, fc, at, bv, fd, bw, fe, cj, ff, fg, fh, au, av, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, al, fs, ft, fu, fv, fw, ck, fx, fy int32
	var fz, fA, fB, a0, fC, fD, fE, fF, fG, aw, ax, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, cl, fS, fT, fU, fV, am, fW, bx, fX, J int32
	var cm, ac, fY, ah, fZ, f0, by, f1, cn, f2, f3, f4, ay, f5, bz, f6 int32
	var co, f7, f8, f9, aQ, ga, bA, gb, cp, gc, gd, ge, az, gf, bB, gg int32
	var cq, gh, gi, gj, ad, bC, gk, bD, gl, cr, gm, gn, gp, an, aR, gq int32
	var gr, gs, gt, gu, gv, gw, gx, aA, gy, ai, gz, gA, bE, gB, gC, gD int32
	var gE, gF, cs, gG, gH, gI, gJ, ct, gK, gL, gM, bF, cu, cv, a1, gN int32
	var gO, aS, cw, ao, gP, gQ, gR, gS, gT, cx, gU, gV, gW, gX, cy, gY int32
	var a2, gZ, g0, g1, g2, g3, cz, ap, aq, ar, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, cA, hf, hg, hh, hi, x, hj, bG, hk, e, a3 int32
	var f, hl, Z, hm, y, hn, a4, ho, aT, hp, cB, hq, bH, hr, hs, cC int32
	var ht, hu, bI, hv, cD, hw, hx, hy, cE, hz, bJ, hA, cF, hB, hC, hD int32
	var K, hE, bK, hF, cG, hG, hH, hI, L, hJ, bL, hK, cH, hL, hM, hN int32
	var N, hO, bM, hP, cI, hQ, hR, hS, O, bN, cJ, cK, hT, cL, hU, hV int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, z, h5, U, h6, h7, a5, h8 int32
	var cM, cN, h9, ia, cO, ib, ic, id, cP, ie, bO, ig, cQ, ih, ii, ij int32
	var ae, ik, bP, il, cR, im, aj, in, a6, cS, io, bQ, ip, iq, cT, ir int32
	var is, it, iu, aB, aC, iv, a7, iw, cU, cV, ix, iy, cW, iz, iA, iB int32
	var a8, iC, bR, iD, cX, iE, a9, iF, iG, iH, aD, iI, iJ, iK, iL, A int32
	var g, cY, B, C, D, E, F, G, H, cZ, iM, bS, iN, c0, iO, iP int32
	var iQ, V, iR, bT, iS, c1, iT, iU, iV, P, iW, bU, iX, c2, iY, iZ int32
	var i0, Q, aU, i1, c3, aV, i2, i3, i4, i5, c4, c5, ba, i6, i7, i8 int32
	var c6, aW, bV, c7, i9, ja, jb, jc, aa, R, W, X, ab, jd, bW, je int32
	var jf, jg, jh, ji, jj, c8, jk, S, aX, jl, jm, c9, jn, da, jo, jp int32
	var jq, db, jr, js, dc, dd, jt, ju, jv, jw, de, jx, df, bb, jy, jz int32
	var dg, jA, jB, jC, jD, jE, jF, jG, jH, jI, bX, bY, bc, bd, be, dh int32
	var di, dj, dk, dl, bZ, dm, dn, do, dp, aY, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, jJ, jK, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, dq, j7, j8, j9, ka, b0, kb, kc, kd, ke, b1, kf, kg, kh, ki int32
	var b2, kj, kk, kl, km, b3, kn, ko, b4, kp, kq, kr, ks, kt, ku, kv int32
	var kw int32
	var kx, ky int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ef, eh, ej, el, en, ep, er, et, ey, fi, fk, fm, fo, fq, fF, gq
	_, _, _, _, _, _ = gs, gu, gw, gN, g2, jH
	c = 0
	dr = m.G0
	d = dr - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = c
	ds = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 16
	m.StepsLeft = a - 1
	dt = Fn710(m, ds, 8944768, d)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	bf = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if bf == 0 {
		goto g
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(bf)+8)))
	if dv != 7 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(b, uint32(bf)))
	m.StepsLeft = a - 1
	Y = Fn4536(m, dw, 8773689, 3)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto u
	}
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+8)))
	if dx != 7 {
		goto u
	}
	dy = m.G0
	aE = dy - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(b, uint32(aE)+12)) = 0
	m.StepsLeft = a - 1
	aZ = Fn11960(m, 8832266)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn7054(m)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bg = Fn4536(m, dB, 8587823, 1)
	b = m.M
	a = m.StepsLeft
	if bg == 0 {
		aF = c
		goto v
	}
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(bg)+8)))
	if dC != 6 {
		aF = c
		goto v
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(bg)))
	dD = *(*int32)(unsafe.Add(b, uint32(b5)+12))
	m.StepsLeft = a - 1
	dE = Fn6506(m, b5+16, dD, 0)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aF = dE
v:
	dG = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bh = Fn4536(m, dG, 8707646, 1)
	b = m.M
	a = m.StepsLeft
	if bh == 0 {
		aG = c
		goto w
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(bh)+8)))
	if dH != 6 {
		aG = c
		goto w
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(bh)))
	dI = *(*int32)(unsafe.Add(b, uint32(b6)+12))
	m.StepsLeft = a - 1
	dJ = Fn6506(m, b6+16, dI, 0)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	aG = dJ
w:
	dL = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bi = Fn4536(m, dL, 8760368, 1)
	b = m.M
	a = m.StepsLeft
	if bi == 0 {
		aH = c
		goto x
	}
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(bi)+8)))
	if dM != 6 {
		aH = c
		goto x
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(bi)))
	dN = *(*int32)(unsafe.Add(b, uint32(b7)+12))
	m.StepsLeft = a - 1
	dO = Fn6506(m, b7+16, dN, 0)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aH = dO
x:
	dQ = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bj = Fn4536(m, dQ, 8548576, 1)
	b = m.M
	a = m.StepsLeft
	if bj == 0 {
		aI = c
		goto y
	}
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(bj)+8)))
	if dR != 6 {
		aI = c
		goto y
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(bj)))
	dS = *(*int32)(unsafe.Add(b, uint32(b8)+12))
	m.StepsLeft = a - 1
	dT = Fn6506(m, b8+16, dS, 0)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aI = dT
y:
	dV = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bk = Fn4536(m, dV, 8543712, 1)
	b = m.M
	a = m.StepsLeft
	if bk == 0 {
		aJ = c
		goto z
	}
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(bk)+8)))
	if dW != 6 {
		aJ = c
		goto z
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(bk)))
	dX = *(*int32)(unsafe.Add(b, uint32(b9)+12))
	m.StepsLeft = a - 1
	dY = Fn6506(m, b9+16, dX, 0)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aJ = dY
z:
	d0 = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bl = Fn4536(m, d0, 8887986, 4)
	b = m.M
	a = m.StepsLeft
	if bl == 0 {
		aK = c
		goto A
	}
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+8)))
	if d1 != 6 {
		aK = c
		goto A
	}
	ca = *(*int32)(unsafe.Add(b, uint32(bl)))
	d2 = *(*int32)(unsafe.Add(b, uint32(ca)+12))
	m.StepsLeft = a - 1
	d3 = Fn6506(m, ca+16, d2, 0)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aK = d3
A:
	d5 = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bm = Fn4536(m, d5, 8887976, 4)
	b = m.M
	a = m.StepsLeft
	if bm == 0 {
		aL = c
		goto B
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(bm)+8)))
	if d6 != 6 {
		aL = c
		goto B
	}
	cb = *(*int32)(unsafe.Add(b, uint32(bm)))
	d7 = *(*int32)(unsafe.Add(b, uint32(cb)+12))
	m.StepsLeft = a - 1
	d8 = Fn6506(m, cb+16, d7, 0)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aL = d8
B:
	ea = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bn = Fn4536(m, ea, 8545399, 4)
	b = m.M
	a = m.StepsLeft
	if bn == 0 {
		aM = c
		goto C
	}
	eb = int32(*(*uint8)(unsafe.Add(b, uint32(bn)+8)))
	if eb != 6 {
		aM = c
		goto C
	}
	cc = *(*int32)(unsafe.Add(b, uint32(bn)))
	ec = *(*int32)(unsafe.Add(b, uint32(cc)+12))
	m.StepsLeft = a - 1
	ed = Fn6506(m, cc+16, ec, 0)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aM = ed
C:
	as = 0
	if base.B2i32(aZ == as)|base.B2i32(T == as)|(base.B2i32(aF == as)|base.B2i32(aH == as)) != 0 {
		bp = as
		goto D
	}
	m.StepsLeft = a - 1
	ef = Fn7059(m, T, 8587823, aF)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eh = Fn7059(m, T, 8760368, aH)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if aG != 0 {
		goto an
	}
ao:
	if aI != 0 {
		goto ap
	}
aq:
	if aJ != 0 {
		goto ar
	}
as:
	if aK != 0 {
		goto at
	}
au:
	if aL != 0 {
		goto av
	}
aw:
	if aM != 0 {
		goto ax
	}
ay:
	m.StepsLeft = a - 1
	bo = Fn7064(m, T)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if bo == 0 {
		bp = as
		goto D
	}
	m.StepsLeft = a - 1
	ew = Fn6895(m, aZ)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if 0 < ew {
		goto az
	}
aA:
	bp = bo
D:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8405(m, aZ)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6885(m, bp)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7055(m, T)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aF)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aG)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aH)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aI)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aJ)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aK)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aL)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aM)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(b, uint32(aE)+12))
	m.G0 = aE + 16
	if cd == 0 {
		goto aB
	}
	m.StepsLeft = a - 1
	Fn11994(m, l1, cd, 1)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
c:
	m.G0 = d + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	b4 = d + 20
	base.MemoryFill(m, b4, int32(0), int32(60))
	kp = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	kq = Fn11800(m, b4, kp)
	b = m.M
	a = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if kq != 0 {
		goto E
	}
	m.StepsLeft = a - 1
	ks = Fn11818(m, b4)
	b = m.M
	a = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ks == 0 {
		goto E
	}
	ku = *(*int32)(unsafe.Add(b, uint32(d)+72))
	m.StepsLeft = a - 1
	Fn11994(m, l1, ku, 1)
	b = m.M
	a = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 0
E:
	m.StepsLeft = a - 1
	Fn11802(m, d+20)
	b = m.M
	a = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto c
u:
	eN = *(*int32)(unsafe.Add(b, uint32(d)+16))
	eO = *(*int32)(unsafe.Add(b, uint32(eN)))
	m.StepsLeft = a - 1
	ak = Fn4536(m, eO, 8774215, 3)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto F
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+8)))
	if eP != 7 {
		goto F
	}
	bq = d + 20
	eQ = m.G0
	I = eQ - 16
	m.G0 = I
	ce = 0
	*(*int32)(unsafe.Add(b, uint32(I)+12)) = ce
	*(*int32)(unsafe.Add(b, uint32(I)+8)) = ce
	m.StepsLeft = a - 1
	af = Fn11960(m, 8832310)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ag = Fn7054(m)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	br = Fn4536(m, eT, 8548576, 1)
	b = m.M
	a = m.StepsLeft
	if br == 0 {
		aN = c
		goto G
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(br)+8)))
	if eU != 6 {
		aN = c
		goto G
	}
	cf = *(*int32)(unsafe.Add(b, uint32(br)))
	eV = *(*int32)(unsafe.Add(b, uint32(cf)+12))
	m.StepsLeft = a - 1
	eW = Fn6506(m, cf+16, eV, 0)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aN = eW
G:
	eY = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bs = Fn4536(m, eY, 8543712, 1)
	b = m.M
	a = m.StepsLeft
	if bs == 0 {
		aO = c
		goto H
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(bs)+8)))
	if eZ != 6 {
		aO = c
		goto H
	}
	cg = *(*int32)(unsafe.Add(b, uint32(bs)))
	e0 = *(*int32)(unsafe.Add(b, uint32(cg)+12))
	m.StepsLeft = a - 1
	e1 = Fn6506(m, cg+16, e0, 0)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	aO = e1
H:
	e3 = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bt = Fn4536(m, e3, 8633230, 1)
	b = m.M
	a = m.StepsLeft
	if bt == 0 {
		aP = c
		goto I
	}
	e4 = int32(*(*uint8)(unsafe.Add(b, uint32(bt)+8)))
	if e4 != 6 {
		aP = c
		goto I
	}
	ch = *(*int32)(unsafe.Add(b, uint32(bt)))
	e5 = *(*int32)(unsafe.Add(b, uint32(ch)+12))
	m.StepsLeft = a - 1
	e6 = Fn6506(m, ch+16, e5, 0)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aP = e6
I:
	e8 = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bu = Fn4536(m, e8, 8401984, 8)
	b = m.M
	a = m.StepsLeft
	if bu == 0 {
		at = c
		goto J
	}
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(bu)+8)))
	if e9 != 6 {
		at = c
		goto J
	}
	ci = *(*int32)(unsafe.Add(b, uint32(bu)))
	fa = *(*int32)(unsafe.Add(b, uint32(ci)+12))
	m.StepsLeft = a - 1
	fb = Fn6506(m, ci+16, fa, 0)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	at = fb
J:
	bv = 0
	fd = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bw = Fn4536(m, fd, 8402698, 7)
	b = m.M
	a = m.StepsLeft
	if bw == bv {
		au = bv
		goto K
	}
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(bw)+8)))
	if fe != 6 {
		au = bv
		goto K
	}
	cj = *(*int32)(unsafe.Add(b, uint32(bw)))
	ff = *(*int32)(unsafe.Add(b, uint32(cj)+12))
	m.StepsLeft = a - 1
	fg = Fn6506(m, cj+16, ff, 0)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	au = fg
K:
	av = 0
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(av)
	if base.B2i32(aP == av)|(base.B2i32(af == av)|base.B2i32(ag == av)|(base.B2i32(aN == av)|base.B2i32(aO == av))) != 0 {
		goto L
	}
	m.StepsLeft = a - 1
	fi = Fn7059(m, ag, 8548576, aN)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fk = Fn7059(m, ag, 8543712, aO)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fm = Fn7059(m, ag, 8633230, aP)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if au == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	fo = Fn7059(m, ag, 8766569, au)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if at == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	fq = Fn7059(m, ag, 8415747, at)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
M:
	m.StepsLeft = a - 1
	al = Fn7064(m, ag)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if al == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	ft = Fn6895(m, af)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft <= 0 {
		aw = al
		ax = af
		goto f
	}
	m.StepsLeft = a - 1
	fv = Fn6896(m, af, I+12, 135, al)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv <= 0 {
		aw = al
		ax = af
		goto f
	}
	if au != 0 {
		goto aC
	}
	fz = 1
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(fz)
	m.StepsLeft = a - 1
	Fn8405(m, af)
	b = m.M
	a = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	a0 = Fn11961(m, fB)
	b = m.M
	a = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fD = Fn6888(m, a0)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD <= 0 {
		aw = al
		ax = a0
		goto f
	}
	m.StepsLeft = a - 1
	fF = Fn6892(m, a0, I+8)
	b = m.M
	a = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	aw = al
	ax = a0
f:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	Fn8226(m, fI)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8405(m, ax)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6885(m, aw)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7055(m, ag)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aN)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aO)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aP)
	b = m.M
	a = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, at)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, au)
	b = m.M
	a = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(b, uint32(I)+8))
	m.G0 = I + 16
	if cl == 0 {
		goto aD
	}
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
	m.StepsLeft = a - 1
	Fn11994(m, l1, cl, fS)
	b = m.M
	a = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto c
an:
	m.StepsLeft = a - 1
	ej = Fn7059(m, T, 8707646, aG)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto ao
ap:
	m.StepsLeft = a - 1
	el = Fn7059(m, T, 8887673, aI)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aq
ar:
	m.StepsLeft = a - 1
	en = Fn7059(m, T, 8878921, aJ)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto as
at:
	m.StepsLeft = a - 1
	ep = Fn7059(m, T, 8883896, aK)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto au
av:
	m.StepsLeft = a - 1
	er = Fn7059(m, T, 8878651, aL)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto aw
ax:
	m.StepsLeft = a - 1
	et = Fn7059(m, T, 8883910, aM)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto ay
az:
	m.StepsLeft = a - 1
	ey = Fn6896(m, aZ, aE+12, 135, bo)
	b = m.M
	a = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto aA
aB:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
F:
	fU = *(*int32)(unsafe.Add(b, uint32(d)+16))
	fV = *(*int32)(unsafe.Add(b, uint32(fU)))
	m.StepsLeft = a - 1
	am = Fn4536(m, fV, 8617082, 2)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto N
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(am)+8)))
	if fW != 7 {
		goto N
	}
	bx = d + 20
	fX = m.G0
	J = fX - 16
	m.G0 = J
	cm = 0
	*(*int32)(unsafe.Add(b, uint32(J)+12)) = cm
	*(*int32)(unsafe.Add(b, uint32(J)+8)) = cm
	m.StepsLeft = a - 1
	ac = Fn11960(m, 8816111)
	b = m.M
	a = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn7054(m)
	b = m.M
	a = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	by = Fn4536(m, f0, 8548576, 1)
	b = m.M
	a = m.StepsLeft
	if by == 0 {
		ay = c
		goto O
	}
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(by)+8)))
	if f1 != 6 {
		ay = c
		goto O
	}
	cn = *(*int32)(unsafe.Add(b, uint32(by)))
	f2 = *(*int32)(unsafe.Add(b, uint32(cn)+12))
	m.StepsLeft = a - 1
	f3 = Fn6506(m, cn+16, f2, 0)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ay = f3
O:
	f5 = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bz = Fn4536(m, f5, 8543712, 1)
	b = m.M
	a = m.StepsLeft
	if bz == 0 {
		aQ = c
		goto P
	}
	f6 = int32(*(*uint8)(unsafe.Add(b, uint32(bz)+8)))
	if f6 != 6 {
		aQ = c
		goto P
	}
	co = *(*int32)(unsafe.Add(b, uint32(bz)))
	f7 = *(*int32)(unsafe.Add(b, uint32(co)+12))
	m.StepsLeft = a - 1
	f8 = Fn6506(m, co+16, f7, 0)
	b = m.M
	a = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aQ = f8
P:
	ga = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bA = Fn4536(m, ga, 8633230, 1)
	b = m.M
	a = m.StepsLeft
	if bA == 0 {
		az = c
		goto Q
	}
	gb = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+8)))
	if gb != 6 {
		az = c
		goto Q
	}
	cp = *(*int32)(unsafe.Add(b, uint32(bA)))
	gc = *(*int32)(unsafe.Add(b, uint32(cp)+12))
	m.StepsLeft = a - 1
	gd = Fn6506(m, cp+16, gc, 0)
	b = m.M
	a = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	az = gd
Q:
	gf = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bB = Fn4536(m, gf, 8401984, 8)
	b = m.M
	a = m.StepsLeft
	if bB == 0 {
		ad = c
		goto R
	}
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(bB)+8)))
	if gg != 6 {
		ad = c
		goto R
	}
	cq = *(*int32)(unsafe.Add(b, uint32(bB)))
	gh = *(*int32)(unsafe.Add(b, uint32(cq)+12))
	m.StepsLeft = a - 1
	gi = Fn6506(m, cq+16, gh, 0)
	b = m.M
	a = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ad = gi
R:
	bC = 0
	gk = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bD = Fn4536(m, gk, 8402698, 7)
	b = m.M
	a = m.StepsLeft
	if bD == bC {
		an = bC
		goto S
	}
	gl = int32(*(*uint8)(unsafe.Add(b, uint32(bD)+8)))
	if gl != 6 {
		an = bC
		goto S
	}
	cr = *(*int32)(unsafe.Add(b, uint32(bD)))
	gm = *(*int32)(unsafe.Add(b, uint32(cr)+12))
	m.StepsLeft = a - 1
	gn = Fn6506(m, cr+16, gm, 0)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	an = gn
S:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(bx))) = uint8(aR)
	if base.B2i32(ac == aR)|base.B2i32(ah == aR)|(base.B2i32(ay == aR)|base.B2i32(az == aR)) != 0 {
		cz = an
		goto T
	}
	m.StepsLeft = a - 1
	gq = Fn7059(m, ah, 8548576, ay)
	b = m.M
	a = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gs = Fn7059(m, ah, 8633230, az)
	b = m.M
	a = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if aQ != 0 {
		goto aE
	}
aF:
	if ad != 0 {
		goto aG
	}
	if an != 0 {
		a1 = an
		goto i
	}
	cv = 0
	aS = cv
	cw = cv
aH:
	m.StepsLeft = a - 1
	ao = Fn7064(m, ah)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if ao == 0 {
		cz = aS
		goto T
	}
	m.StepsLeft = a - 1
	gQ = Fn6895(m, ac)
	b = m.M
	a = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ <= 0 {
		ap = aS
		aq = ao
		ar = ac
		goto e
	}
	m.StepsLeft = a - 1
	gS = Fn6896(m, ac, J+12, 135, ao)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS <= 0 {
		ap = aS
		aq = ao
		ar = ac
		goto e
	}
	if cw != 0 {
		goto aI
	}
	gW = 1
	*(*uint8)(unsafe.Add(b, uint32(bx))) = uint8(gW)
	m.StepsLeft = a - 1
	Fn8405(m, ac)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	cy = 0
	gY = *(*int32)(unsafe.Add(b, uint32(J)+12))
	m.StepsLeft = a - 1
	a2 = Fn11961(m, gY)
	b = m.M
	a = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g0 = Fn6888(m, a2)
	b = m.M
	a = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if g0 <= 0 {
		ap = cy
		aq = ao
		ar = a2
		goto e
	}
	m.StepsLeft = a - 1
	g2 = Fn6892(m, a2, J+8)
	b = m.M
	a = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	ap = cy
	aq = ao
	ar = a2
e:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(b, uint32(J)+12))
	m.StepsLeft = a - 1
	Fn8226(m, g5)
	b = m.M
	a = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8405(m, ar)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6885(m, aq)
	b = m.M
	a = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7055(m, ah)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, ay)
	b = m.M
	a = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, aQ)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, az)
	b = m.M
	a = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, ad)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, ap)
	b = m.M
	a = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(b, uint32(J)+8))
	m.G0 = J + 16
	if cA == 0 {
		goto aJ
	}
	hf = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
	m.StepsLeft = a - 1
	Fn11994(m, l1, cA, hf)
	b = m.M
	a = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto c
L:
	aw = 0
	ax = af
	goto f
aC:
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(base.B2i32(at != 0))
	ck = *(*int32)(unsafe.Add(b, uint32(I)+12))
	fx = *(*int32)(unsafe.Add(b, uint32(ck)+28))
	*(*int32)(unsafe.Add(b, uint32(ck)+28)) = fx + 1
	fy = *(*int32)(unsafe.Add(b, uint32(I)+12))
	*(*int32)(unsafe.Add(b, uint32(I)+8)) = fy
	aw = al
	ax = af
	goto f
aD:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
N:
	hh = *(*int32)(unsafe.Add(b, uint32(d)+16))
	hi = *(*int32)(unsafe.Add(b, uint32(hh)))
	m.StepsLeft = a - 1
	x = Fn4536(m, hi, 8763954, 2)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto U
	}
	hj = int32(*(*uint8)(unsafe.Add(b, uint32(x)+8)))
	if hj != 7 {
		goto U
	}
	bG = d + 20
	hk = m.G0
	e = hk - 32
	m.G0 = e
	a3 = 0
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = a3
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = a3
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = a3
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = a3
	m.StepsLeft = a - 1
	f = Fn11960(m, 8829400)
	b = m.M
	a = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn6428(m)
	b = m.M
	a = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn7054(m)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	a4 = 0
	*(*uint8)(unsafe.Add(b, uint32(bG))) = uint8(a4)
	if base.B2i32(Z == a4)|(base.B2i32(f == a4)|base.B2i32(y == a4)) != 0 {
		goto V
	}
	ho = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	aT = Fn4536(m, ho, 8672210, 10)
	b = m.M
	a = m.StepsLeft
	if aT == 0 {
		goto j
	}
	hp = int32(*(*uint8)(unsafe.Add(b, uint32(aT)+8)))
	if hp != 6 {
		goto j
	}
	cB = *(*int32)(unsafe.Add(b, uint32(aT)))
	hq = *(*int32)(unsafe.Add(b, uint32(cB)+12))
	if hq == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	bH = Fn6563(m, cB+16)
	b = m.M
	a = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if bH == 0 {
		goto aK
	}
	hu = *(*int32)(unsafe.Add(b, _consts[23]))
	m.StepsLeft = a - 1
	bI = Fn6985(m, hu, bH)
	b = m.M
	a = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if bI == 0 {
		goto V
	}
	cD = *(*int32)(unsafe.Add(b, uint32(aT)))
	hw = *(*int32)(unsafe.Add(b, uint32(cD)+12))
	m.StepsLeft = a - 1
	hx = Fn7062(m, y, 8544112, cD+16, hw)
	b = m.M
	a = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx != 0 {
		A = 0
		g = bI
		cY = bH
		B = c
		C = c
		D = c
		E = c
		F = c
		G = c
		H = c
		goto W
	}
	cE = 0
	dn = bI
	do = cE
	dp = cE
aL:
	aY = 0
	h = aY
	i = dp
	j = dn
	k = do
	l = f
	n = aY
	o = aY
	p = c
	q = aY
	r = aY
	s = c
	t = c
	u = c
	v = c
	w = c
b:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	Fn8226(m, jK)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8405(m, l)
	b = m.M
	a = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6431(m, Z)
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6885(m, k)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7055(m, y)
	b = m.M
	a = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8046(m, j)
	b = m.M
	a = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8047(m, s)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8047(m, i)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = a - 1
	Fn11740(m, jT, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	Fn11740(m, jV, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, n)
	b = m.M
	a = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, o)
	b = m.M
	a = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, q)
	b = m.M
	a = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, r)
	b = m.M
	a = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, v)
	b = m.M
	a = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, w)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, h)
	b = m.M
	a = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, p)
	b = m.M
	a = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, t)
	b = m.M
	a = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, u)
	b = m.M
	a = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.G0 = e + 32
	if dq == 0 {
		goto aM
	}
	j7 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
	m.StepsLeft = a - 1
	Fn11994(m, l1, dq, j7)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto c
T:
	ap = cz
	aq = 0
	ar = ac
	goto e
aE:
	m.StepsLeft = a - 1
	gu = Fn7059(m, ah, 8543712, aQ)
	b = m.M
	a = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto aF
i:
	m.StepsLeft = a - 1
	gN = Fn7059(m, ah, 8766569, a1)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	aS = a1
	cw = 1
	goto aH
aG:
	m.StepsLeft = a - 1
	gw = Fn7059(m, ah, 8415747, ad)
	b = m.M
	a = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if an != 0 {
		a1 = an
		goto i
	}
	m.StepsLeft = a - 1
	aA = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if aA == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	ai = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if ai == 0 {
		goto aN
	}
	m.StepsLeft = a - 1
	bE = Fn6428(m)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if bE == 0 {
		goto aO
	}
	kx = *(*int64)(unsafe.Add(b, uint32(ad)))
	*(*int64)(unsafe.Add(b, uint32(ai))) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(ad)+8))
	*(*int64)(unsafe.Add(b, uint32(ai)+8)) = ky
	gE = *(*int32)(unsafe.Add(b, uint32(ad)+16))
	gF = *(*int32)(unsafe.Add(b, uint32(ai)+16))
	*(*int32)(unsafe.Add(b, uint32(ai)+16)) = gE&-4 | (gF&1 | 4) | 2
	cs = 0
	m.StepsLeft = a - 1
	gG = Fn6914(m, aA, az, ai, ay, bE, cs)
	b = m.M
	a = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		goto aP
	}
	m.StepsLeft = a - 1
	Fn6498(m, aA)
	b = m.M
	a = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	ct = cs
aQ:
	m.StepsLeft = a - 1
	Fn6498(m, ai)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6431(m, bE)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	bF = ct
aR:
	if bF != 0 {
		a1 = bF
		goto i
	}
	cu = 0
	ap = cu
	aq = cu
	ar = ac
	goto e
k:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bF = 0
	goto aR
aN:
	m.StepsLeft = a - 1
	Fn6498(m, aA)
	b = m.M
	a = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto k
aO:
	m.StepsLeft = a - 1
	Fn6498(m, aA)
	b = m.M
	a = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, ai)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto k
aP:
	ct = aA
	goto aQ
aI:
	*(*uint8)(unsafe.Add(b, uint32(bx))) = uint8(base.B2i32(ad != 0))
	cx = *(*int32)(unsafe.Add(b, uint32(J)+12))
	gU = *(*int32)(unsafe.Add(b, uint32(cx)+28))
	*(*int32)(unsafe.Add(b, uint32(cx)+28)) = gU + 1
	gV = *(*int32)(unsafe.Add(b, uint32(J)+12))
	*(*int32)(unsafe.Add(b, uint32(J)+8)) = gV
	ap = aS
	aq = ao
	ar = ac
	goto e
aJ:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
U:
	j9 = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ka = *(*int32)(unsafe.Add(b, uint32(j9)))
	m.StepsLeft = a - 1
	b0 = Fn4536(m, ka, 8854224, 6)
	b = m.M
	a = m.StepsLeft
	if b0 == 0 {
		goto X
	}
	kb = int32(*(*uint8)(unsafe.Add(b, uint32(b0)+8)))
	if kb != 7 {
		goto X
	}
	m.StepsLeft = a - 1
	Fn11962(m, l1, 8854288, b0)
	b = m.M
	a = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto c
l:
	dm = 0
	dn = dm
	do = bZ
	dp = dm
	goto aL
V:
	bZ = 0
	goto l
Y:
	h = 0
	i = dl
	j = dj
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = dk
	t = c
	u = c
	v = c
	w = c
	goto b
Z:
	di = 0
	dj = dh
	dk = di
	dl = di
	goto Y
d:
	dh = 0
	goto Z
h:
	h = 0
	i = bc
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = bd
	w = be
	goto b
m:
	bc = 0
	bd = bX
	be = bY
	goto h
n:
	m.StepsLeft = a - 1
	ab = Fn7064(m, y)
	b = m.M
	a = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if ab == 0 {
		goto aS
	}
	bW = 0
	if base.B2i32(R == bW)&(base.B2i32(W == bW)|base.B2i32(X == bW)) != 0 {
		S = f
		goto aa
	}
	m.StepsLeft = a - 1
	je = Fn6895(m, f)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je <= 0 {
		h = A
		i = aa
		j = g
		k = ab
		l = f
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	jg = Fn6896(m, f, e+20, 135, ab)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg <= 0 {
		h = A
		i = aa
		j = g
		k = ab
		l = f
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	Fn8405(m, f)
	b = m.M
	a = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	c8 = Fn8409(m, jj, 0)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if c8 != 0 {
		S = c8
		goto aa
	}
	h = A
	i = aa
	j = g
	k = ab
	l = 0
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
ab:
	m.StepsLeft = a - 1
	c7 = Fn6929(m, g, aW, 2, e+24, Z)
	b = m.M
	a = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if c7 == 0 {
		h = A
		i = aW
		j = g
		k = bV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	ja = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	jb = Fn7063(m, y, 8766569, ja, c7)
	b = m.M
	a = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb == 0 {
		h = A
		i = aW
		j = g
		k = bV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	aa = aW
	R = V
	W = P
	X = Q
	goto n
aT:
	aa = cZ
	R = 0
	W = P
	X = Q
	goto n
aU:
	h = a9
	i = 0
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = aB
	w = aC
	goto b
W:
	cZ = 0
	if cY == 1172 {
		aa = cZ
		R = c
		W = c
		X = c
		goto n
	}
	iM = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bS = Fn4536(m, iM, 8760368, 1)
	b = m.M
	a = m.StepsLeft
	if bS == 0 {
		V = c
		goto ac
	}
	iN = int32(*(*uint8)(unsafe.Add(b, uint32(bS)+8)))
	if iN != 6 {
		V = c
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(bS)))
	iO = *(*int32)(unsafe.Add(b, uint32(c0)+12))
	m.StepsLeft = a - 1
	iP = Fn6506(m, c0+16, iO, 0)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	V = iP
ac:
	iR = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bT = Fn4536(m, iR, 8412689, 1)
	b = m.M
	a = m.StepsLeft
	if bT == 0 {
		P = c
		goto ad
	}
	iS = int32(*(*uint8)(unsafe.Add(b, uint32(bT)+8)))
	if iS != 6 {
		P = c
		goto ad
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(bT)))
	iT = *(*int32)(unsafe.Add(b, uint32(c1)+12))
	m.StepsLeft = a - 1
	iU = Fn6506(m, c1+16, iT, 0)
	b = m.M
	a = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	P = iU
ad:
	iW = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bU = Fn4536(m, iW, 8408679, 1)
	b = m.M
	a = m.StepsLeft
	if bU == 0 {
		Q = c
		goto ae
	}
	iX = int32(*(*uint8)(unsafe.Add(b, uint32(bU)+8)))
	if iX != 6 {
		Q = c
		goto ae
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(bU)))
	iY = *(*int32)(unsafe.Add(b, uint32(c2)+12))
	m.StepsLeft = a - 1
	iZ = Fn6506(m, c2+16, iY, 0)
	b = m.M
	a = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	Q = iZ
ae:
	if V != 0 {
		goto aV
	}
	c4 = 0
	if base.B2i32(P == c4)|base.B2i32(Q == c4) != 0 {
		goto aT
	}
	c5 = 0
	m.StepsLeft = a - 1
	ba = Fn8050(m, g)
	b = m.M
	a = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if ba == 0 {
		goto aW
	}
	m.StepsLeft = a - 1
	i7 = Fn8064(m, g, ba, P, Q, Z)
	b = m.M
	a = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 != 0 {
		aW = ba
		bV = c5
		goto ab
	}
	c6 = ba
aX:
	h = A
	i = c6
	j = g
	k = c5
	l = f
	n = B
	o = C
	p = 0
	q = D
	r = E
	s = F
	t = P
	u = Q
	v = G
	w = H
	goto b
j:
	hz = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bJ = Fn4536(m, hz, 8548576, 1)
	b = m.M
	a = m.StepsLeft
	if bJ == 0 {
		K = c
		goto af
	}
	hA = int32(*(*uint8)(unsafe.Add(b, uint32(bJ)+8)))
	if hA != 6 {
		K = c
		goto af
	}
	cF = *(*int32)(unsafe.Add(b, uint32(bJ)))
	hB = *(*int32)(unsafe.Add(b, uint32(cF)+12))
	m.StepsLeft = a - 1
	hC = Fn6506(m, cF+16, hB, 0)
	b = m.M
	a = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	K = hC
af:
	hE = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bK = Fn4536(m, hE, 8777243, 1)
	b = m.M
	a = m.StepsLeft
	if bK == 0 {
		L = c
		goto ag
	}
	hF = int32(*(*uint8)(unsafe.Add(b, uint32(bK)+8)))
	if hF != 6 {
		L = c
		goto ag
	}
	cG = *(*int32)(unsafe.Add(b, uint32(bK)))
	hG = *(*int32)(unsafe.Add(b, uint32(cG)+12))
	m.StepsLeft = a - 1
	hH = Fn6506(m, cG+16, hG, 0)
	b = m.M
	a = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	L = hH
ag:
	hJ = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bL = Fn4536(m, hJ, 8768831, 1)
	b = m.M
	a = m.StepsLeft
	if bL == 0 {
		N = c
		goto ah
	}
	hK = int32(*(*uint8)(unsafe.Add(b, uint32(bL)+8)))
	if hK != 6 {
		N = c
		goto ah
	}
	cH = *(*int32)(unsafe.Add(b, uint32(bL)))
	hL = *(*int32)(unsafe.Add(b, uint32(cH)+12))
	m.StepsLeft = a - 1
	hM = Fn6506(m, cH+16, hL, 0)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	N = hM
ah:
	hO = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bM = Fn4536(m, hO, 8537379, 5)
	b = m.M
	a = m.StepsLeft
	if bM == 0 {
		O = c
		goto ai
	}
	hP = int32(*(*uint8)(unsafe.Add(b, uint32(bM)+8)))
	if hP != 6 {
		O = c
		goto ai
	}
	cI = *(*int32)(unsafe.Add(b, uint32(bM)))
	hQ = *(*int32)(unsafe.Add(b, uint32(cI)+12))
	m.StepsLeft = a - 1
	hR = Fn6506(m, cI+16, hQ, 0)
	b = m.M
	a = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	O = hR
ai:
	bN = 0
	if O != 0 {
		goto aY
	}
	cJ = 1
aZ:
	if cJ != 0 {
		goto a0
	}
	m.StepsLeft = a - 1
	hV = Fn7059(m, y, 8548576, K)
	b = m.M
	a = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	hX = Fn7059(m, y, 8777243, L)
	b = m.M
	a = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if hX == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	hZ = Fn7059(m, y, 8768831, N)
	b = m.M
	a = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h1 = Fn7059(m, y, 8537379, O)
	b = m.M
	a = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if h1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h3 = Fn7062(m, y, 8660744, 8715090, 0)
	b = m.M
	a = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if h3 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	z = Fn6981(m, K, L, N, Z)
	b = m.M
	a = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	U = Fn8050(m, z)
	b = m.M
	a = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if U == 0 {
		dh = z
		goto Z
	}
	h7 = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	a5 = Fn4536(m, h7, 8521263, 9)
	b = m.M
	a = m.StepsLeft
	if a5 == 0 {
		goto o
	}
	h8 = int32(*(*uint8)(unsafe.Add(b, uint32(a5)+8)))
	if h8 != 6 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(b, uint32(a5)))
	cN = *(*int32)(unsafe.Add(b, uint32(cM)+12))
	if cN == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	h9 = Fn6928(m, z, U, cM+16, cN, Z)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 == 0 {
		dj = z
		dk = U
		dl = 0
		goto Y
	}
	cO = *(*int32)(unsafe.Add(b, uint32(a5)))
	ib = *(*int32)(unsafe.Add(b, uint32(cO)+12))
	m.StepsLeft = a - 1
	ic = Fn7063(m, y, 8521263, cO+16, ib)
	b = m.M
	a = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic != 0 {
		aB = c
		aC = c
		goto aj
	}
	cP = 0
	h = cP
	i = cP
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = c
	w = c
	goto b
aK:
	hs = *(*int32)(unsafe.Add(b, uint32(aT)))
	*(*int32)(unsafe.Add(b, uint32(e))) = hs
	cC = 0
	m.StepsLeft = a - 1
	Fn18325(m, cC, 2, 8794401, e)
	b = m.M
	a = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	bZ = cC
	goto l
aY:
	cJ = base.B2i32(N == bN) | (base.B2i32(K == bN) | base.B2i32(L == bN))
	goto aZ
a0:
	if K|L|(N|O) == 0 {
		goto a1
	}
	cL = 0
	m.StepsLeft = a - 1
	Fn18325(m, cL, 2, 8537340, cL)
	b = m.M
	a = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto d
a1:
	cK = 0
	m.StepsLeft = a - 1
	Fn18325(m, cK, 2, 8672194, cK)
	b = m.M
	a = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	bZ = c
	goto l
aj:
	iv = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	a7 = Fn4536(m, iv, 8747262, 4)
	b = m.M
	a = m.StepsLeft
	if a7 == 0 {
		goto p
	}
	iw = int32(*(*uint8)(unsafe.Add(b, uint32(a7)+8)))
	if iw != 6 {
		goto p
	}
	cU = *(*int32)(unsafe.Add(b, uint32(a7)))
	cV = *(*int32)(unsafe.Add(b, uint32(cU)+12))
	if cV == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	ix = Fn8057(m, z, cU+16, cV)
	b = m.M
	a = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		bX = aB
		bY = aC
		goto m
	}
	cW = *(*int32)(unsafe.Add(b, uint32(a7)))
	iz = *(*int32)(unsafe.Add(b, uint32(cW)+12))
	m.StepsLeft = a - 1
	iA = Fn7063(m, y, 8747262, cW+16, iz)
	b = m.M
	a = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if iA == 0 {
		bX = aB
		bY = aC
		goto m
	}
p:
	a8 = 0
	iC = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bR = Fn4536(m, iC, 8519628, 8)
	b = m.M
	a = m.StepsLeft
	if bR == a8 {
		aD = a8
		goto q
	}
	iD = int32(*(*uint8)(unsafe.Add(b, uint32(bR)+8)))
	if iD != 6 {
		aD = a8
		goto q
	}
	cX = *(*int32)(unsafe.Add(b, uint32(bR)))
	iE = *(*int32)(unsafe.Add(b, uint32(cX)+12))
	m.StepsLeft = a - 1
	a9 = Fn6506(m, cX+16, iE, 0)
	b = m.M
	a = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if a9 == 0 {
		aD = a8
		goto q
	}
	m.StepsLeft = a - 1
	iG = Fn7059(m, y, 8519628, a9)
	b = m.M
	a = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if iG == 0 {
		goto aU
	}
	aD = a9
q:
	m.StepsLeft = a - 1
	iI = Fn8053(m, z, U, O, aD)
	b = m.M
	a = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if iI == 0 {
		goto a2
	}
	m.StepsLeft = a - 1
	iK = Fn8796(m, z, 0, Z)
	b = m.M
	a = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	A = aD
	g = z
	cY = iK
	B = K
	C = L
	D = N
	E = O
	F = U
	G = aB
	H = aC
	goto W
o:
	ie = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bO = Fn4536(m, ie, 8412471, 3)
	b = m.M
	a = m.StepsLeft
	if bO == 0 {
		ae = c
		goto ak
	}
	ig = int32(*(*uint8)(unsafe.Add(b, uint32(bO)+8)))
	if ig != 6 {
		ae = c
		goto ak
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(bO)))
	ih = *(*int32)(unsafe.Add(b, uint32(cQ)+12))
	m.StepsLeft = a - 1
	ii = Fn6506(m, cQ+16, ih, 0)
	b = m.M
	a = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ae = ii
ak:
	ik = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bP = Fn4536(m, ik, 8408620, 3)
	b = m.M
	a = m.StepsLeft
	if bP == 0 {
		a6 = c
		goto r
	}
	il = int32(*(*uint8)(unsafe.Add(b, uint32(bP)+8)))
	if il != 6 {
		a6 = c
		goto r
	}
	cR = *(*int32)(unsafe.Add(b, uint32(bP)))
	im = *(*int32)(unsafe.Add(b, uint32(cR)+12))
	m.StepsLeft = a - 1
	aj = Fn6506(m, cR+16, im, 0)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if ae == 0 {
		a6 = aj
		goto r
	}
	if aj != 0 {
		goto a3
	}
	a6 = aj
r:
	cS = 0
	m.StepsLeft = a - 1
	Fn18325(m, cS, 2, 8408583, cS)
	b = m.M
	a = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	bX = ae
	bY = a6
	goto m
a3:
	bQ = 0
	m.StepsLeft = a - 1
	ip = Fn8064(m, z, U, ae, aj, Z)
	b = m.M
	a = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip == 0 {
		bc = bQ
		bd = ae
		be = aj
		goto h
	}
	m.StepsLeft = a - 1
	cT = Fn6929(m, z, U, 2, e+28, Z)
	b = m.M
	a = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if cT == 0 {
		bc = bQ
		bd = ae
		be = aj
		goto h
	}
	is = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = a - 1
	it = Fn7063(m, y, 8521263, is, cT)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it == 0 {
		bc = bQ
		bd = ae
		be = aj
		goto h
	}
	aB = ae
	aC = aj
	goto aj
a2:
	h = aD
	i = 0
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = aB
	w = aC
	goto b
aV:
	m.StepsLeft = a - 1
	aU = Fn8050(m, g)
	b = m.M
	a = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if aU == 0 {
		goto a4
	}
	aV = 0
	m.StepsLeft = a - 1
	i2 = Fn8071(m, g, aU, V, aV, aV, Z)
	b = m.M
	a = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if i2 == 0 {
		h = A
		i = aU
		j = g
		k = aV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	i4 = Fn7059(m, y, 8415747, V)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if i4 == 0 {
		h = A
		i = aU
		j = g
		k = aV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	aW = aU
	bV = aV
	goto ab
a4:
	c3 = 0
	h = A
	i = c3
	j = g
	k = c3
	l = f
	n = B
	o = C
	p = V
	q = D
	r = E
	s = F
	t = P
	u = Q
	v = G
	w = H
	goto b
aW:
	c6 = 0
	goto aX
aS:
	h = A
	i = aa
	j = g
	k = 0
	l = f
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
aa:
	aX = *(*int32)(unsafe.Add(b, uint32(S)+72))
	if aX == 0 {
		goto a5
	}
	m.StepsLeft = a - 1
	da = Fn8268(m, S, 3, 0)
	b = m.M
	a = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if da == -1 {
		goto a6
	}
	df = da
a7:
	bb = df
s:
	if bb == 0 {
		goto a8
	}
a9:
	*(*uint8)(unsafe.Add(b, uint32(bG))) = uint8(base.B2i32(R != 0))
	dg = *(*int32)(unsafe.Add(b, uint32(e)+20))
	jA = *(*int32)(unsafe.Add(b, uint32(dg)+28))
	*(*int32)(unsafe.Add(b, uint32(dg)+28)) = jA + 1
	jB = *(*int32)(unsafe.Add(b, uint32(e)+20))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = jB
	h = A
	i = aa
	j = g
	k = ab
	l = S
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
ba:
	jC = 1
	*(*uint8)(unsafe.Add(b, uint32(bG))) = uint8(jC)
	m.StepsLeft = a - 1
	jD = Fn6888(m, S)
	b = m.M
	a = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if jD != 1 {
		h = A
		i = aa
		j = g
		k = ab
		l = S
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	jF = Fn8412(m, S, ab)
	b = m.M
	a = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if jF != 1 {
		h = A
		i = aa
		j = g
		k = ab
		l = S
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	jH = Fn6889(m, S, e+16)
	b = m.M
	a = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	h = A
	i = aa
	j = g
	k = ab
	l = S
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
a5:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8607914)
	b = m.M
	a = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	c9 = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 154, c9, c9)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	bb = 0
	goto s
a6:
	jp = *(*int32)(unsafe.Add(b, uint32(aX)))
	if jp == 0 {
		goto t
	}
	jq = *(*int32)(unsafe.Add(b, uint32(S)+64))
	db = *(*int32)(unsafe.Add(b, uint32(jq)+116))
	if db != 0 {
		goto bb
	}
	dc = *(*int32)(unsafe.Add(b, uint32(aX)+8))
	if dc == 0 {
		goto t
	}
	dd = *(*int32)(unsafe.Add(b, uint32(dc)+116))
	if dd == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	jt = m.T0[dd].(func(*base.Module, int32) int32)(m, aX)
	b = m.M
	a = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	bb = jt
	goto s
t:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8607914)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	de = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 150, de, de)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	df = -2
	goto a7
bb:
	m.StepsLeft = a - 1
	jr = m.T0[db].(func(*base.Module, int32) int32)(m, aX)
	b = m.M
	a = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	bb = jr
	goto s
a8:
	m.StepsLeft = a - 1
	jy = Fn8267(m, S, 1)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy == 0 {
		goto ba
	}
	goto a9
aM:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
X:
	kd = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ke = *(*int32)(unsafe.Add(b, uint32(kd)))
	m.StepsLeft = a - 1
	b1 = Fn4536(m, ke, 8854256, 7)
	b = m.M
	a = m.StepsLeft
	if b1 == 0 {
		goto al
	}
	kf = int32(*(*uint8)(unsafe.Add(b, uint32(b1)+8)))
	if kf != 7 {
		goto al
	}
	m.StepsLeft = a - 1
	Fn11962(m, l1, 8854311, b1)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto c
al:
	kh = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ki = *(*int32)(unsafe.Add(b, uint32(kh)))
	m.StepsLeft = a - 1
	b2 = Fn4536(m, ki, 8857092, 4)
	b = m.M
	a = m.StepsLeft
	if b2 == 0 {
		goto am
	}
	kj = int32(*(*uint8)(unsafe.Add(b, uint32(b2)+8)))
	if kj != 7 {
		goto am
	}
	m.StepsLeft = a - 1
	Fn11962(m, l1, 8857151, b2)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto c
am:
	kl = *(*int32)(unsafe.Add(b, uint32(d)+16))
	km = *(*int32)(unsafe.Add(b, uint32(kl)))
	m.StepsLeft = a - 1
	b3 = Fn4536(m, km, 8857120, 5)
	b = m.M
	a = m.StepsLeft
	if b3 == 0 {
		goto g
	}
	kn = int32(*(*uint8)(unsafe.Add(b, uint32(b3)+8)))
	if kn != 7 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11962(m, l1, 8857172, b3)
	b = m.M
	a = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12061(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f6, c, f7, f8, f9, ga, gb, k, gc, dB, gd, ge, dC, gf, gg int32
	var dD, gh, l, gi, gj, gk, gl, gm, dE, gn, gp, gq, dF, f, gr, gs int32
	var gt, dG, gu, dH, gv, g, gw, r, gx, dI, gy, dJ, gz, bZ, b0, b1 int32
	var z, dK, gA, dL, gB, b2, b3, b4, b5, F, ah, aO, bq, gC, h, a6 int32
	var dM, gD, gE, gF, gG, dN, gH, gI, gJ, gK, gL, dO, p, gM, gN, gO int32
	var gP, gQ, dP, gR, dQ, dR, gS, e, gT, dS, gU, dT, gV, gW, dU, gX int32
	var a7, dV, b6, gY, gZ, g0, b7, dW, g1, g2, dX, dY, dZ, g3, d0, br int32
	var g4, d1, g5, g6, g7, g8, g9, d2, ha, a8, ax, d3, d4, hb, d5, a9 int32
	var ba, b8, b9, hc, hd, he, u, hf, hg, d6, bb, ca, hh, hi, hj, am int32
	var cb, hk, hl, hm, hn, ho, hp, hq, d7, d8, hr, hs, ht, hu, hv, hw int32
	var d9, hx, ea, ay, hy, hz, eb, bc, cc, hA, hB, hC, bs, hD, az, cd int32
	var hE, hF, hG, hH, hI, hJ, hK, ec, ed, hL, hM, hN, hO, hP, hQ, ee int32
	var hR, ef, aA, eg, eh, hS, ei, bt, j, hT, ej, hU, hV, ek, hW, bu int32
	var ce, el, hX, cf, bv, an, em, hY, hZ, h0, en, h1, h2, h3, h4, cg int32
	var bd, ch, h5, h6, h7, ci, eo, h8, h9, ep, ia, eq, ao, ib, ic, id int32
	var er, ie, es, ig, ih, ii, ij, ik, il, et, im, in, io, ip, iq, eu int32
	var ir, is, it, ev, iu, iv, ew, A, iw, ix, ex, aB, cj, iy, iz, iA int32
	var bw, ey, ck, cl, cm, iB, iC, iD, cn, iE, ez, eA, iF, eB, iG, eC int32
	var eD, eE, iH, eF, aC, eG, be, co, cp, iI, iJ, iK, i, iL, iM, iN int32
	var ak, eH, bx, iO, by, iP, bz, iQ, iR, iS, eI, iT, aD, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, cq, i5, i6, i7, eJ, i8, eK, i9 int32
	var ja, jb, jc, jd, je, cr, jf, jg, jh, ji, jj, jk, jl, eL, jm, jn int32
	var jo, jp, jq, eM, jr, eN, js, jt, eO, cs, ju, jv, eP, jw, eQ, jx int32
	var G, ct, eR, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, eS, jI, eT int32
	var eU, jJ, jK, jL, jM, eV, jN, jO, cu, jP, jQ, jR, eW, jS, aE, aF int32
	var jT, jU, aP, jV, cv, cw, jW, jX, eX, jY, eY, jZ, eZ, aG, j0, j1 int32
	var e0, j2, e1, j3, e2, bf, e3, j4, e4, bA, e5, j5, e6, bB, e7, aQ int32
	var cx, cy, j6, j7, j8, cz, e8, j9, e9, aR, bC, cA, ka, kb, kc, cB int32
	var fa, kd, fb, fc, fd, ke, kf, fe, kg, bg, cC, cD, cE, kh, ki, ff int32
	var H, I, J, K, v, w, L, n, o, N, q, O, P, Q, R, S int32
	var at, kj, kk, fg, kl, km, fh, kn, ko, kp, fi, kq, ap, kr, ks, fj int32
	var kt, fk, ku, kv, cF, kw, kx, fl, ky, au, aS, kz, kA, kB, kC, kD int32
	var kE, kF, fm, kG, bh, bD, kH, fn, fo, kI, kJ, aH, aT, aU, cG, kK int32
	var fp, bi, cH, kL, kM, kN, ai, av, kO, aw, aV, kP, kQ, kR, fq, kS int32
	var kT, kU, kV, kW, fr, kX, kY, kZ, fs, k0, bE, aI, k1, k2, k3, k4 int32
	var k5, k6, k7, ft, k8, cI, k9, la, lb, fu, lc, ld, cJ, cK, cL, fv int32
	var fw, fx, cM, fy, cN, le, lf, fz, lg, lh, fA, bF, li, fB, lj, lk int32
	var fC, al, ll, lm, ln, lo, lp, lq, lr, fD, fE, ls, lt, lu, fF, lv int32
	var lw, fG, lx, fH, ly, B, C, lz, lA, fI, lB, fJ, lC, fK, lD, fL int32
	var lE, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, fM, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, fN, T, U, s, V, x, y, W, X, Y, Z, aj int32
	var aa, t, ab, D, ac, ad, ae, af, ag, fO, c4, c5, lF, lG, lH, lI int32
	var lJ, lK, fP, c6, c7, lL, lM, lN, lO, lP, lQ, lR, c8, c9, da, bj int32
	var db, bk, bY, dc, dd, de, df, dg, dh, di, dj, dk, fQ, lS, lT, fR int32
	var lU, lV, lW, lX, lY, aW, aJ, E, aq, fS, fT, aX, aY, aZ, aK, a0 int32
	var dl, dm, fU, lZ, bl, l2, l3, a1, l4, l5, l6, l7, l8, fV, l9, fW int32
	var ma, ar, fX, mb, fY, bm, dn, mc, md, me, do, fZ, mf, mg, mh, mi int32
	var f0, mj, f1, mk, as, aL, ml, f2, dp, mm, mn, mo, dq, mp, mq, mr int32
	var f3, ms, mt, mu, mv, mw, mx, my, f4, mz, mA, mB, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, a2, aM, a3, a4, bn, aN, bo, a5, bp, mC, mD int32
	var mE, f5, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, dA int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = in, jb, jd, jn, js, ku, lG, lJ, lM, lP, mC, mF, mH, mJ, mL, mN
	d = 0
	f6 = m.G0
	c = f6 - 160
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+152)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+148)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+136)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+132)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+124)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+120)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+116)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = 1
	f7 = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c+88))) = c + 96
	*(*int32)(unsafe.Add(b, uint32(c+84))) = c + 100
	*(*int32)(unsafe.Add(b, uint32(c+80))) = c + 104
	*(*int32)(unsafe.Add(b, uint32(c+76))) = c + 108
	*(*int32)(unsafe.Add(b, uint32(c+72))) = c + 112
	*(*int32)(unsafe.Add(b, uint32(c+68))) = c + 116
	*(*int32)(unsafe.Add(b, uint32(c - -64))) = c + 120
	*(*int32)(unsafe.Add(b, uint32(c+60))) = c + 132
	*(*int32)(unsafe.Add(b, uint32(c+56))) = c + 136
	*(*int32)(unsafe.Add(b, uint32(c+52))) = c + 156
	*(*int32)(unsafe.Add(b, uint32(c+48))) = c + 124
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = c + 128
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c + 148
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = c + 140
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = c + 144
	m.StepsLeft = a - 1
	f8 = Fn710(m, f7, 8605073, c+32)
	b = m.M
	a = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == -1 {
		dA = c
		goto r
	}
	ga = *(*int32)(unsafe.Add(b, uint32(c)+144))
	gb = *(*int32)(unsafe.Add(b, uint32(c)+140))
	m.StepsLeft = a - 1
	k = Fn11819(m, ga, gb, 1, 8542940)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	dB = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if dB == 0 {
		l = k
		goto s
	}
	gd = int32(*(*uint8)(unsafe.Add(b, uint32(c)+148)))
	if gd&64 == 0 {
		l = k
		goto s
	}
	ge = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if ge == 1 {
		goto au
	}
	gg = *(*int32)(unsafe.Add(b, uint32(c)+100))
	m.StepsLeft = a - 1
	dD = Fn11819(m, dB, gg, 1, 8542940)
	b = m.M
	a = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if dD == 0 {
		goto k
	}
	l = dD
s:
	gi = *(*int32)(unsafe.Add(b, uint32(c)+96))
	switch gi {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	}
	dE = 0
	m.StepsLeft = a - 1
	Fn18325(m, dE, 2, 8630233, dE)
	b = m.M
	a = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
ay:
	bZ = 0
	b0 = d
	b1 = d
t:
	b2 = bZ
	b3 = b0
	b4 = 0
	b5 = b1
u:
	dr = l
	ds = c
	dt = b2
	du = b3
	dv = b4
	dw = k
	dx = 0
	dy = b5
	dz = d
v:
	a2 = dr
	aM = ds
	a3 = dt
	a4 = du
	bn = dv
	aN = dw
	bo = dx
	a5 = dy
	bp = dz
h:
	m.StepsLeft = a - 1
	mC = Fn6315(m, bo)
	b = m.M
	a = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if a5 != 0 {
		goto az
	}
aA:
	f5 = *(*int32)(unsafe.Add(b, uint32(aM)+152))
	if aN != f5 {
		goto aB
	}
aC:
	if a2 != aN {
		goto aD
	}
aE:
	m.StepsLeft = a - 1
	mJ = Fn6315(m, aN)
	b = m.M
	a = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	mL = Fn6315(m, bn)
	b = m.M
	a = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	mN = Fn6315(m, bp)
	b = m.M
	a = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if a3 != 0 {
		goto aF
	}
w:
	if a4 == 0 {
		dA = aM
		goto r
	}
	m.StepsLeft = a - 1
	Fn6264(m, a4, 3584)
	b = m.M
	a = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	dA = aM
r:
	m.G0 = dA + 160
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
k:
	a2 = 0
	aM = c
	a3 = d
	a4 = d
	bn = d
	aN = k
	bo = d
	a5 = d
	bp = d
	goto h
au:
	dC = 0
	m.StepsLeft = a - 1
	Fn18325(m, dC, 2, 8630527, dC)
	b = m.M
	a = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto k
x:
	ah = *(*int32)(unsafe.Add(b, uint32(c)+152))
	aO = *(*int32)(unsafe.Add(b, uint32(c)+148))
	bq = 0
	gC = m.G0
	h = gC - 32
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = bq
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = bq
	if f != 0 {
		goto aG
	}
	a6 = bq
aH:
	if ah == 0 {
		goto aI
	}
	if aO&128 != 0 {
		p = aO
		goto y
	}
	m.StepsLeft = a - 1
	gI = Fn11949(m, f)
	b = m.M
	a = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gK = Fn6568(m, gI)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 787 {
		goto aJ
	}
	dO = aO
aK:
	p = dO
y:
	gM = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	gN = Fn6568(m, gM)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN != 22 {
		goto aL
	}
	dQ = 0
	dR = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if dR == dQ {
		e = dQ
		goto z
	}
	gS = *(*int32)(unsafe.Add(b, uint32(dR)+20))
	e = gS
z:
	if e == 0 {
		goto aM
	}
	gT = *(*int32)(unsafe.Add(b, uint32(e)))
	dS = gT
aN:
	if 0 < dS {
		goto aO
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400728)
	b = m.M
	a = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dU = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 135, dU, dU)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	cf = d
A:
	bv = 0
	T = l
	U = l1
	s = bv
	V = c
	x = bv
	y = bv
	W = bv
	X = f
	Y = h
	Z = cf
	aj = p
	aa = d
	t = ah
	ab = g
	D = z
	ac = k
	ad = F
	ae = r
	af = d
	ag = d
c:
	fO = 0
	if base.B2i32(t == fO)|aj&128 == fO {
		goto aP
	}
	fP = 0
	if base.B2i32(t == fP)|base.B2i32(x != t) == fP {
		goto aQ
	}
	if s != 0 {
		goto aR
	}
	m.StepsLeft = a - 1
	lP = Fn6315(m, x)
	b = m.M
	a = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
e:
	if y == D {
		c8 = T
		c9 = U
		da = V
		bj = W
		db = X
		bk = Y
		bY = Z
		dc = aa
		dd = ab
		de = D
		df = ac
		dg = ad
		dh = ae
		di = af
		dj = ag
		goto B
	}
	m.StepsLeft = a - 1
	Fn6340(m, y)
	b = m.M
	a = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	c8 = T
	c9 = U
	da = V
	bj = W
	db = X
	bk = Y
	bY = Z
	dc = aa
	dd = ab
	de = D
	df = ac
	dg = ad
	dh = ae
	di = af
	dj = ag
B:
	if bj != 0 {
		goto aS
	}
aT:
	lV = *(*int32)(unsafe.Add(b, uint32(bk)+24))
	m.StepsLeft = a - 1
	Fn6264(m, lV, 3584)
	b = m.M
	a = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = *(*int32)(unsafe.Add(b, uint32(bk)+20))
	m.StepsLeft = a - 1
	Fn6264(m, lX, 3557)
	b = m.M
	a = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	aW = c8
	aJ = c9
	E = da
	aq = db
	fS = bk
	fT = dc
	aX = dd
	aY = de
	aZ = df
	aK = dg
	a0 = dh
	dl = di
	dm = dj
aU:
	m.G0 = fS + 32
	if fT != 0 {
		goto aV
	}
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aJ)+8)) = 2
	dr = aW
	ds = E
	dt = aq
	du = aX
	dv = aY
	dw = aZ
	dx = aK
	dy = a0
	dz = dm
	goto v
C:
	dK = *(*int32)(unsafe.Add(b, uint32(c)+112))
	if dK == 0 {
		F = d
		goto x
	}
	gA = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	dL = Fn11819(m, dK, gA, 7, 8414968)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if dL != 0 {
		F = dL
		goto x
	}
	b2 = f
	b3 = g
	b4 = z
	b5 = r
	goto u
aW:
	gs = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if gs == 1 {
		goto D
	}
	gt = int32(*(*uint8)(unsafe.Add(b, uint32(c)+148)))
	if gt&64 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(c)+152)) = 0
D:
	dG = *(*int32)(unsafe.Add(b, uint32(c)+136))
	if dG == 0 {
		g = d
		goto E
	}
	gu = *(*int32)(unsafe.Add(b, uint32(c)+132))
	m.StepsLeft = a - 1
	dH = Fn11807(m, dG, gu, 5)
	b = m.M
	a = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if dH != 0 {
		g = dH
		goto E
	}
	bZ = f
	b0 = 0
	b1 = d
	goto t
F:
	if f != 0 {
		goto aW
	}
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto ay
G:
	*(*int32)(unsafe.Add(b, uint32(c)+152)) = k
	f = dF
	goto F
ax:
	m.StepsLeft = a - 1
	gp = Fn11978(m, l)
	b = m.M
	a = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dF = gp
	goto G
aw:
	m.StepsLeft = a - 1
	gl = Fn11980(m, l, c+152)
	b = m.M
	a = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	f = gl
	goto F
av:
	m.StepsLeft = a - 1
	gj = Fn11979(m, l)
	b = m.M
	a = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	dF = gj
	goto G
E:
	gw = *(*int32)(unsafe.Add(b, uint32(c)+156))
	m.StepsLeft = a - 1
	r = Fn11809(m, gw, 4)
	b = m.M
	a = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if r == 0 {
		goto aX
	}
	dI = *(*int32)(unsafe.Add(b, uint32(c)+120))
	if dI == 0 {
		z = d
		goto C
	}
	gy = *(*int32)(unsafe.Add(b, uint32(c)+116))
	m.StepsLeft = a - 1
	dJ = Fn11819(m, dI, gy, 6, 8414968)
	b = m.M
	a = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if dJ != 0 {
		z = dJ
		goto C
	}
	bZ = f
	b0 = g
	b1 = r
	goto t
aX:
	b2 = f
	b3 = g
	b4 = d
	b5 = 0
	goto u
aG:
	a6 = f + 8
	goto aH
aI:
	m.StepsLeft = a - 1
	dM = Fn11945(m, f)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if dM != 0 {
		goto aY
	}
aZ:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435975)
	b = m.M
	a = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dN = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 127, dN, dN)
	b = m.M
	a = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	aW = l
	aJ = l1
	E = c
	aq = f
	fS = h
	fT = d
	aX = g
	aY = z
	aZ = k
	aK = F
	a0 = r
	dl = d
	dm = d
	goto aU
aY:
	gE = *(*int32)(unsafe.Add(b, uint32(dM)))
	if gE != 0 {
		p = aO
		goto y
	}
	goto aZ
aJ:
	dO = aO | 524288
	goto aK
i:
	fN = 0
	T = bG
	U = bH
	s = bI
	V = bJ
	x = fN
	y = fN
	W = bK
	X = bL
	Y = bM
	Z = bN
	aj = bO
	aa = bP
	t = bQ
	ab = bR
	D = bS
	ac = bT
	ad = bU
	ae = bV
	af = bW
	ag = bX
	goto c
l:
	fM = 0
	bG = cO
	bH = cP
	bI = fM
	bJ = cQ
	bK = cR
	bL = cS
	bM = cT
	bN = cU
	bO = cV
	bP = fM
	bQ = cW
	bR = cX
	bS = cY
	bT = cZ
	bU = c0
	bV = c1
	bW = c2
	bX = c3
	goto i
m:
	at = 0
	if o == at {
		bh = at
		goto H
	}
	kj = *(*int32)(unsafe.Add(b, uint32(o)+4))
	kk = *(*int32)(unsafe.Add(b, uint32(kj)))
	if kk != 1025 {
		ap = o
		goto n
	}
	m.StepsLeft = a - 1
	fg = Fn6329(m, o, 3, 0, w+28)
	b = m.M
	a = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if fg == 0 {
		ap = o
		goto n
	}
	km = *(*int32)(unsafe.Add(b, uint32(w)+28))
	m.StepsLeft = a - 1
	fh = Fn7101(m, km, fg)
	b = m.M
	a = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if fh != 0 {
		ap = fh
		goto n
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400728)
	b = m.M
	a = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	fi = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524320, fi, fi)
	b = m.M
	a = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	c8 = H
	c9 = I
	da = J
	bj = K
	db = v
	bk = w
	bY = L
	dc = at
	dd = N
	de = q
	df = O
	dg = P
	dh = Q
	di = R
	dj = S
	goto B
I:
	eG = 0
	if base.B2i32(bu == eG)&int32(uint32(p&8)>>3)|base.B2i32(j <= eG) != 0 {
		H = l
		I = l1
		J = c
		K = aC
		v = f
		w = h
		L = j
		n = p
		o = ah
		N = g
		q = z
		O = k
		P = F
		Q = r
		R = d
		S = d
		goto m
	}
	be = 0
	co = aC
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cp = 0
	if base.B2i32(e == cp)|base.B2i32(be < cp) != 0 {
		i = cp
		goto J
	}
	iI = *(*int32)(unsafe.Add(b, uint32(e)))
	if iI <= be {
		i = 0
		goto J
	}
	iJ = *(*int32)(unsafe.Add(b, uint32(e)+4))
	iK = *(*int32)(unsafe.Add(b, uint32(iJ+be<<2)))
	i = iK
J:
	iL = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	iM = Fn6265(m, iL)
	b = m.M
	a = m.StepsLeft
	if iM < 0 {
		goto o
	}
	iN = m.G0
	ak = iN - 96
	m.G0 = ak
	eH = 0
	*(*int32)(unsafe.Add(b, uint32(ak)+12)) = eH
	bx = *(*int32)(unsafe.Add(b, uint32(i)+44))
	if bx == eH {
		goto a1
	}
	iO = *(*int32)(unsafe.Add(b, uint32(bx)))
	by = iO
a2:
	if bx == 0 {
		goto a3
	}
	iP = *(*int32)(unsafe.Add(b, uint32(bx)+4))
	bz = iP
a4:
	iQ = *(*int32)(unsafe.Add(b, uint32(i)+32))
	if iQ == 0 {
		goto a5
	}
	aD = -1
	m.StepsLeft = a - 1
	iU = Fn11913(m, i)
	b = m.M
	a = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if iU == 0 {
		aP = aD
		goto f
	}
	iW = *(*int32)(unsafe.Add(b, uint32(i)+32))
	m.StepsLeft = a - 1
	iX = Fn8241(m, iW, ak+16)
	b = m.M
	a = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if iX != 2 {
		goto K
	}
	iZ = *(*int32)(unsafe.Add(b, uint32(ak)+16))
	i0 = int32(*(*uint16)(unsafe.Add(b, uint32(ak)+20)))
	if iZ^1162104405|(i0^70) != 0 {
		goto K
	}
	i1 = *(*int32)(unsafe.Add(b, uint32(i)+16))
	i2 = *(*int32)(unsafe.Add(b, uint32(i)+20))
	i3 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	i4 = *(*int32)(unsafe.Add(b, uint32(i)+32))
	m.StepsLeft = a - 1
	cq = Fn7601(m, 13449172, i1, i2, i3, 0, i4, by, bz)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if 0 < cq {
		aP = cq
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400490)
	b = m.M
	a = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	eJ = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 158, eJ, eJ)
	b = m.M
	a = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	aP = cq
f:
	m.G0 = ak + 96
	if aP <= 0 {
		cO = l
		cP = l1
		cQ = c
		cR = aC
		cS = f
		cT = h
		cU = j
		cV = p
		cW = ah
		cX = g
		cY = z
		cZ = k
		c0 = F
		c1 = r
		c2 = d
		c3 = d
		goto l
	}
	if bu == 0 {
		goto o
	}
	if aC != 0 {
		goto a6
	}
	cv = 0
a7:
	cw = 0
	m.StepsLeft = a - 1
	jW = Fn6558(m, 223)
	b = m.M
	a = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eX = Fn11912(m, i, jW, 16)
	b = m.M
	a = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if eX == 0 {
		aG = cw
		goto L
	}
	m.StepsLeft = a - 1
	eY = Fn6650(m, eX, 13450556)
	b = m.M
	a = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if eY != 0 {
		aG = eY
		goto L
	}
	eZ = 0
	cC = eZ
	cD = cw
	cE = eZ
M:
	m.StepsLeft = a - 1
	Fn11902(m, cC)
	b = m.M
	a = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11906(m, cD)
	b = m.M
	a = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if 0 < cE {
		goto o
	}
	bG = l
	bH = l1
	bI = 0
	bJ = c
	bK = aC
	bL = f
	bM = h
	bN = j
	bO = p
	bP = 0
	bQ = ah
	bR = g
	bS = z
	bT = k
	bU = F
	bV = r
	bW = d
	bX = d
	goto i
N:
	em = h + 24
	m.StepsLeft = a - 1
	hY = Fn11954(m, f, em)
	b = m.M
	a = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if hY == 0 {
		bG = l
		bH = l1
		bI = ce
		bJ = c
		bK = an
		bL = f
		bM = h
		bN = j
		bO = p
		bP = d
		bQ = ah
		bR = g
		bS = z
		bT = k
		bU = F
		bV = r
		bW = d
		bX = d
		goto i
	}
	if g == 0 {
		goto a8
	}
	h0 = *(*int32)(unsafe.Add(b, uint32(g)))
	en = h0
a9:
	if 0 < en {
		goto ba
	}
bb:
	if p&8192 == 0 {
		goto bc
	}
bd:
	if j <= 0 {
		H = l
		I = l1
		J = c
		K = an
		v = f
		w = h
		L = j
		n = p
		o = ah
		N = g
		q = z
		O = k
		P = F
		Q = r
		R = d
		S = d
		goto m
	}
	cg = an
	bd = 0
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ch = 0
	if base.B2i32(e == ch)|base.B2i32(bd < ch) != 0 {
		ci = ch
		goto O
	}
	h5 = *(*int32)(unsafe.Add(b, uint32(e)))
	if h5 <= bd {
		ci = 0
		goto O
	}
	h6 = *(*int32)(unsafe.Add(b, uint32(e)+4))
	h7 = *(*int32)(unsafe.Add(b, uint32(h6+bd<<2)))
	ci = h7
O:
	eo = *(*int32)(unsafe.Add(b, uint32(h)+20))
	h8 = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if a6 == 0 {
		goto bf
	}
	h9 = *(*int32)(unsafe.Add(b, uint32(a6)))
	ep = h9
bg:
	if a6 == 0 {
		goto bh
	}
	ia = *(*int32)(unsafe.Add(b, uint32(a6)+4))
	eq = ia
bi:
	m.StepsLeft = a - 1
	ao = Fn7663(m, ep, eq)
	b = m.M
	a = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ao == 0 {
		goto bj
	}
	es = h + 28
	if es != 0 {
		goto bk
	}
bl:
	ih = *(*int32)(unsafe.Add(b, uint32(h)+28))
	m.StepsLeft = a - 1
	ii = Fn7665(m, ao, r, ih, h8)
	b = m.M
	a = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if ii == 0 {
		goto bm
	}
	m.StepsLeft = a - 1
	in = Fn7676(m, ao)
	b = m.M
	a = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if eo != 0 {
		goto bn
	}
bo:
	m.StepsLeft = a - 1
	ip = Fn7655(m, ao)
	b = m.M
	a = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if 0 < ip {
		goto bp
	}
	eu = *(*int32)(unsafe.Add(b, uint32(ao)+96))
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8429408)
	b = m.M
	a = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if 95 < uint32(eu) {
		goto bq
	}
	it = *(*int32)(unsafe.Add(b, uint32(eu<<2)+uint32(_consts[24])))
	ev = it
br:
	*(*int32)(unsafe.Add(b, uint32(h))) = ev
	m.StepsLeft = a - 1
	Fn11734(m, 46, 100, 8511561, h)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
P:
	m.StepsLeft = a - 1
	Fn7664(m, ao)
	b = m.M
	a = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	bG = l
	bH = l1
	bI = 0
	bJ = c
	bK = an
	bL = f
	bM = h
	bN = j
	bO = p
	bP = d
	bQ = ah
	bR = g
	bS = z
	bT = k
	bU = F
	bV = r
	bW = d
	bX = d
	goto i
Q:
	if e == 0 {
		goto bs
	}
	g4 = *(*int32)(unsafe.Add(b, uint32(e)))
	d1 = g4
bt:
	if d1 != br {
		goto bu
	}
	j = br
bv:
	if e == 0 {
		goto bw
	}
	hT = *(*int32)(unsafe.Add(b, uint32(e)))
	ej = hT
bx:
	if ej != j {
		goto by
	}
	bu = aO & 1048576
	if bu == 0 {
		goto bz
	}
bA:
	ce = 0
	if bu == ce {
		an = ce
		goto N
	}
	m.StepsLeft = a - 1
	el = Fn11737(m, j<<2, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if el != 0 {
		an = el
		goto N
	}
	cf = j
	goto A
bB:
	a7 = bq
	dV = d
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = 0
	if base.B2i32(e == b6)|base.B2i32(a7 < b6) != 0 {
		b7 = b6
		goto R
	}
	gY = *(*int32)(unsafe.Add(b, uint32(e)))
	if gY <= a7 {
		b7 = 0
		goto R
	}
	gZ = *(*int32)(unsafe.Add(b, uint32(e)+4))
	g0 = *(*int32)(unsafe.Add(b, uint32(gZ+a7<<2)))
	b7 = g0
R:
	dW = h + 16
	if dW != 0 {
		goto bD
	}
bE:
	g2 = *(*int32)(unsafe.Add(b, uint32(h)+16))
	dX = 0
	dY = dV + base.B2i32(g2 != dX)
	dZ = a7 + 1
	if e == dX {
		goto bF
	}
	g3 = *(*int32)(unsafe.Add(b, uint32(e)))
	d0 = g3
bG:
	if dZ < d0 {
		a7 = dZ
		dV = dY
		goto bC
	}
	br = dY
	goto Q
aL:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8739165)
	b = m.M
	a = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	dP = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 108, dP, dP)
	b = m.M
	a = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	e = 0
	goto z
aM:
	dS = -1
	goto aN
aO:
	if e == 0 {
		goto bH
	}
	gU = *(*int32)(unsafe.Add(b, uint32(e)))
	dT = gU
bI:
	if 0 < dT {
		goto bB
	}
	br = d
	goto Q
bH:
	dT = -1
	goto bI
bD:
	g1 = *(*int32)(unsafe.Add(b, uint32(b7)+28))
	*(*int32)(unsafe.Add(b, uint32(dW))) = g1
	goto bE
bF:
	d0 = -1
	goto bG
bs:
	d1 = -1
	goto bt
bu:
	g5 = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	g6 = Fn6568(m, g5)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 != 22 {
		goto bJ
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if a8 == 0 {
		bt = -1
		goto p
	}
	ax = *(*int32)(unsafe.Add(b, uint32(a8)+12))
	d3 = 0
	d4 = *(*int32)(unsafe.Add(b, uint32(a8)+20))
	if d4 == d3 {
		goto bK
	}
	hb = *(*int32)(unsafe.Add(b, uint32(d4)))
	d5 = hb
bL:
	if d5 <= 0 {
		bt = d3
		goto p
	}
	a9 = d
	ba = d
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(a8)+20))
	b9 = 0
	if base.B2i32(b8 == b9)|base.B2i32(a9 < b9) != 0 {
		u = b9
		goto S
	}
	hc = *(*int32)(unsafe.Add(b, uint32(b8)))
	if hc <= a9 {
		u = 0
		goto S
	}
	hd = *(*int32)(unsafe.Add(b, uint32(b8)+4))
	he = *(*int32)(unsafe.Add(b, uint32(hd+a9<<2)))
	u = he
S:
	hf = *(*int32)(unsafe.Add(b, uint32(u)+28))
	if hf != 0 {
		aA = ba
		goto g
	}
	if g == 0 {
		goto bN
	}
	hg = *(*int32)(unsafe.Add(b, uint32(g)))
	d6 = hg
bO:
	if d6 <= 0 {
		ay = ba
		goto T
	}
	bb = 0
bP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = 0
	if base.B2i32(g == ca)|base.B2i32(bb < ca) != 0 {
		am = ca
		goto U
	}
	hh = *(*int32)(unsafe.Add(b, uint32(g)))
	if hh <= bb {
		am = 0
		goto U
	}
	hi = *(*int32)(unsafe.Add(b, uint32(g)+4))
	hj = *(*int32)(unsafe.Add(b, uint32(hi+bb<<2)))
	am = hj
U:
	cb = *(*int32)(unsafe.Add(b, uint32(u)+4))
	hk = *(*int32)(unsafe.Add(b, uint32(cb)))
	switch hk {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
	}
bS:
	d9 = bb + 1
	if g == 0 {
		goto bT
	}
	hx = *(*int32)(unsafe.Add(b, uint32(g)))
	ea = hx
bU:
	if d9 < ea {
		bb = d9
		goto bP
	}
	ay = ba
T:
	if p&16 != 0 {
		aA = ay
		goto g
	}
	hy = *(*int32)(unsafe.Add(b, uint32(u)+28))
	if hy != 0 {
		aA = ay
		goto g
	}
	if ax == 0 {
		goto bV
	}
	hz = *(*int32)(unsafe.Add(b, uint32(ax)))
	eb = hz
bW:
	if eb <= 0 {
		aA = ay
		goto g
	}
	bc = 0
bX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = 0
	if base.B2i32(ax == cc)|base.B2i32(bc < cc) != 0 {
		bs = cc
		goto V
	}
	hA = *(*int32)(unsafe.Add(b, uint32(ax)))
	if hA <= bc {
		bs = 0
		goto V
	}
	hB = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	hC = *(*int32)(unsafe.Add(b, uint32(hB+bc<<2)))
	bs = hC
V:
	hD = *(*int32)(unsafe.Add(b, uint32(bs)))
	if hD != 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(b, uint32(bs)+4))
	cd = *(*int32)(unsafe.Add(b, uint32(u)+4))
	hE = *(*int32)(unsafe.Add(b, uint32(cd)))
	switch hE {
	case 0:
		goto bY
	case 1:
		goto bZ
	default:
	}
W:
	ee = bc + 1
	if ax == 0 {
		goto b0
	}
	hR = *(*int32)(unsafe.Add(b, uint32(ax)))
	ef = hR
b1:
	if ee < ef {
		bc = ee
		goto bX
	}
	aA = ay
g:
	eg = a9 + 1
	eh = *(*int32)(unsafe.Add(b, uint32(a8)+20))
	if eh == 0 {
		goto b2
	}
	hS = *(*int32)(unsafe.Add(b, uint32(eh)))
	ei = hS
b3:
	if eg < ei {
		a9 = eg
		ba = aA
		goto bM
	}
	bt = aA
p:
	j = bt + br
	goto bv
bJ:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8739165)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	d2 = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 108, d2, d2)
	b = m.M
	a = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	bt = -1
	goto p
bK:
	d5 = -1
	goto bL
bN:
	d6 = -1
	goto bO
X:
	if d7 != 0 {
		goto bS
	}
	if am != 0 {
		goto b4
	}
b5:
	hv = *(*int32)(unsafe.Add(b, uint32(u)+28))
	m.StepsLeft = a - 1
	Fn7802(m, hv)
	b = m.M
	a = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(u)+28)) = am
b6:
	ay = ba + 1
	goto T
bR:
	ho = *(*int32)(unsafe.Add(b, uint32(cb)+4))
	m.StepsLeft = a - 1
	hp = Fn11957(m, ho, am)
	b = m.M
	a = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	d7 = hp
	goto X
bQ:
	hl = *(*int32)(unsafe.Add(b, uint32(cb)+4))
	m.StepsLeft = a - 1
	hm = Fn11956(m, hl, am)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	d7 = hm
	goto X
b4:
	d8 = *(*int32)(unsafe.Add(b, uint32(am)+112))
	*(*int32)(unsafe.Add(b, uint32(am)+112)) = d8 + 1
	if base.B2i32(0 < d8) == 0 {
		goto b6
	}
	hr = *(*int32)(unsafe.Add(b, uint32(u)+32))
	m.StepsLeft = a - 1
	Fn8226(m, hr)
	b = m.M
	a = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ht = Fn8465(m, am)
	b = m.M
	a = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(u)+32)) = ht
	goto b5
bT:
	ea = -1
	goto bU
bV:
	eb = -1
	goto bW
Y:
	if ec != 0 {
		goto W
	}
	if az != 0 {
		goto b7
	}
b8:
	hP = *(*int32)(unsafe.Add(b, uint32(u)+28))
	m.StepsLeft = a - 1
	Fn7802(m, hP)
	b = m.M
	a = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(u)+28)) = az
b9:
	aA = ay + 1
	goto g
bZ:
	hI = *(*int32)(unsafe.Add(b, uint32(cd)+4))
	m.StepsLeft = a - 1
	hJ = Fn11957(m, hI, az)
	b = m.M
	a = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	ec = hJ
	goto Y
bY:
	hF = *(*int32)(unsafe.Add(b, uint32(cd)+4))
	m.StepsLeft = a - 1
	hG = Fn11956(m, hF, az)
	b = m.M
	a = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ec = hG
	goto Y
b7:
	ed = *(*int32)(unsafe.Add(b, uint32(az)+112))
	*(*int32)(unsafe.Add(b, uint32(az)+112)) = ed + 1
	if base.B2i32(0 < ed) == 0 {
		goto b9
	}
	hL = *(*int32)(unsafe.Add(b, uint32(u)+32))
	m.StepsLeft = a - 1
	Fn8226(m, hL)
	b = m.M
	a = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	hN = Fn8465(m, az)
	b = m.M
	a = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(u)+32)) = hN
	goto b8
b0:
	ef = -1
	goto b1
b2:
	ei = -1
	goto b3
bw:
	ej = -1
	goto bx
by:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400728)
	b = m.M
	a = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	ek = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 138, ek, ek)
	b = m.M
	a = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	cf = j
	goto A
bz:
	if p&32 != 0 {
		aC = 0
		goto I
	}
	goto bA
a8:
	en = -1
	goto a9
ba:
	m.StepsLeft = a - 1
	h1 = Fn8462(m, em, g, 5)
	b = m.M
	a = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if h1 == 0 {
		cO = l
		cP = l1
		cQ = c
		cR = an
		cS = f
		cT = h
		cU = j
		cV = p
		cW = ah
		cX = g
		cY = z
		cZ = k
		c0 = F
		c1 = r
		c2 = d
		c3 = d
		goto l
	}
	goto bb
bc:
	m.StepsLeft = a - 1
	h3 = Fn11955(m, f, h+20)
	b = m.M
	a = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if h3 == 0 {
		cO = l
		cP = l1
		cQ = c
		cR = an
		cS = f
		cT = h
		cU = j
		cV = p
		cW = ah
		cX = g
		cY = z
		cZ = k
		c0 = F
		c1 = r
		c2 = d
		c3 = d
		goto l
	}
	goto bd
ca:
	aC = an
	goto I
bp:
	if an != 0 {
		goto cb
	}
cc:
	m.StepsLeft = a - 1
	Fn7664(m, ao)
	b = m.M
	a = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	eF = bd + 1
	if j != eF {
		cg = cg + 4
		bd = eF
		goto be
	}
	goto ca
bf:
	ep = 0
	goto bg
bh:
	eq = 0
	goto bi
bj:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8429408)
	b = m.M
	a = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	er = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524299, er, er)
	b = m.M
	a = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto P
bk:
	ig = *(*int32)(unsafe.Add(b, uint32(ci)+28))
	*(*int32)(unsafe.Add(b, uint32(es))) = ig
	goto bl
bm:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8429408)
	b = m.M
	a = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	et = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 141, et, et)
	b = m.M
	a = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto P
bn:
	*(*int32)(unsafe.Add(b, uint32(ao)+12)) = eo
	goto bo
bq:
	ev = 8523489
	goto br
cb:
	ew = *(*int32)(unsafe.Add(b, uint32(ao)+80))
	if ew != 0 {
		goto cd
	}
	eE = 0
ce:
	*(*int32)(unsafe.Add(b, uint32(cg))) = eE
	goto cc
cd:
	m.StepsLeft = a - 1
	A = Fn6248(m, ew)
	b = m.M
	a = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if A == 0 {
		goto Z
	}
	if A == 0 {
		goto cf
	}
	ix = *(*int32)(unsafe.Add(b, uint32(A)))
	ex = ix
cg:
	if 0 < ex {
		goto ch
	}
ci:
	eD = A
cj:
	eE = eD
	goto ce
Z:
	eD = 0
	goto cj
cf:
	ex = -1
	goto cg
ch:
	aB = 0
ck:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = 0
	if base.B2i32(A == cj)|base.B2i32(aB < cj) != 0 {
		bw = cj
		goto aa
	}
	iy = *(*int32)(unsafe.Add(b, uint32(A)))
	if iy <= aB {
		bw = 0
		goto aa
	}
	iz = *(*int32)(unsafe.Add(b, uint32(A)+4))
	iA = *(*int32)(unsafe.Add(b, uint32(iz+aB<<2)))
	bw = iA
aa:
	ey = *(*int32)(unsafe.Add(b, uint32(bw)+112))
	*(*int32)(unsafe.Add(b, uint32(bw)+112)) = ey + 1
	if base.B2i32(0 < ey) == 0 {
		goto cl
	}
	eB = aB + 1
	if A == 0 {
		goto cm
	}
	iG = *(*int32)(unsafe.Add(b, uint32(A)))
	eC = iG
cn:
	if eB < eC {
		aB = eB
		goto ck
	}
	goto ci
cl:
	if aB != 0 {
		goto co
	}
cp:
	m.StepsLeft = a - 1
	Fn6249(m, A)
	b = m.M
	a = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto Z
co:
	ck = aB + 1
cq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = ck - 2
	cm = 0
	if base.B2i32(A == cm)|base.B2i32(cl < cm) != 0 {
		cn = cm
		goto ab
	}
	iB = *(*int32)(unsafe.Add(b, uint32(A)))
	if iB <= cl {
		cn = 0
		goto ab
	}
	iC = *(*int32)(unsafe.Add(b, uint32(A)+4))
	iD = *(*int32)(unsafe.Add(b, uint32(iC+cl<<2)))
	cn = iD
ab:
	m.StepsLeft = a - 1
	Fn7802(m, cn)
	b = m.M
	a = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	ez = 1
	eA = ck - ez
	if ez < eA {
		ck = eA
		goto cq
	}
	goto cp
cm:
	eC = -1
	goto cn
cr:
	H = l
	I = l1
	J = c
	K = aC
	v = f
	w = h
	L = j
	n = p
	o = ah
	N = g
	q = z
	O = k
	P = F
	Q = r
	R = d
	S = d
	goto m
o:
	ff = be + 1
	if j != ff {
		be = ff
		co = co + 4
		goto a0
	}
	goto cr
a1:
	by = 0
	goto a2
a3:
	bz = 0
	goto a4
a5:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400490)
	b = m.M
	a = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	eI = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 134, eI, eI)
	b = m.M
	a = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	aP = -1
	goto f
K:
	eK = ak + 16
	i9 = *(*int32)(unsafe.Add(b, uint32(i)+8))
	ja = *(*int32)(unsafe.Add(b, uint32(i9)))
	m.StepsLeft = a - 1
	jb = Fn6567(m, eK, 50, ja, 0)
	b = m.M
	a = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	jd = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cr = Fn8447(m, by, eK, bz)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if cr != 0 {
		eN = cr
		goto ac
	}
	jg = *(*int32)(unsafe.Add(b, uint32(i)+8))
	jh = *(*int32)(unsafe.Add(b, uint32(jg)))
	m.StepsLeft = a - 1
	ji = Fn6568(m, jh)
	b = m.M
	a = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	jk = Fn6560(m, ji)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eL = Fn8018(m, jk)
	b = m.M
	a = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if eL != 0 {
		eN = eL
		goto ac
	}
	m.StepsLeft = a - 1
	jn = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400490)
	b = m.M
	a = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	eM = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 149, eM, eM)
	b = m.M
	a = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	aP = aD
	goto f
ac:
	m.StepsLeft = a - 1
	js = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if eO != 0 {
		G = eO
		goto ad
	}
	m.StepsLeft = a - 1
	cs = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+36)) = cs
	if cs != 0 {
		G = cs
		goto ad
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	eP = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, eP, 8400490)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	eQ = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524294, eQ, eQ)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	aE = aD
	aF = eP
d:
	m.StepsLeft = a - 1
	Fn8425(m, cr)
	b = m.M
	a = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8426(m, aF)
	b = m.M
	a = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	aP = aE
	goto f
ad:
	ct = i + 40
	eR = *(*int32)(unsafe.Add(b, uint32(i)+40))
	if eR != 0 {
		goto cs
	}
ct:
	m.StepsLeft = a - 1
	jz = Fn8574(m, eN)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	jB = *(*int32)(unsafe.Add(b, uint32(i)+32))
	m.StepsLeft = a - 1
	jC = Fn7590(m, G, ct, 0, jz, by, bz, 0, jB, 1)
	b = m.M
	a = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if jC <= 0 {
		goto cu
	}
	jE = *(*int32)(unsafe.Add(b, uint32(G)+12))
	*(*int32)(unsafe.Add(b, uint32(G)+12)) = jE | 1024
	m.StepsLeft = a - 1
	jF = Fn11934(m, i, 1)
	b = m.M
	a = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if jF == 0 {
		aE = aD
		aF = G
		goto d
	}
	jH = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	eS = Fn6582(m, jH, ak+12, 13449220)
	b = m.M
	a = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(b, uint32(ak)+12))
	eU = 0
	if base.B2i32(eT == eU)|base.B2i32(eS < eU) != 0 {
		aE = aD
		aF = G
		goto d
	}
	m.StepsLeft = a - 1
	jJ = Fn7595(m, G, eT, eS)
	b = m.M
	a = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	jL = *(*int32)(unsafe.Add(b, uint32(ak)+12))
	m.StepsLeft = a - 1
	Fn11740(m, jL, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	if jJ <= 0 {
		aE = aD
		aF = G
		goto d
	}
	eV = *(*int32)(unsafe.Add(b, uint32(i)+20))
	jN = *(*int32)(unsafe.Add(b, uint32(eV)+8))
	jO = *(*int32)(unsafe.Add(b, uint32(eV)))
	m.StepsLeft = a - 1
	cu = Fn7598(m, G, jN, jO)
	b = m.M
	a = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if 0 < cu {
		aE = cu
		aF = G
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400490)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	eW = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 158, eW, eW)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	aE = cu
	aF = G
	goto d
cs:
	m.StepsLeft = a - 1
	Fn8405(m, eR)
	b = m.M
	a = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(ct))) = 0
	goto ct
cu:
	*(*int32)(unsafe.Add(b, uint32(ct))) = 0
	aE = aD
	aF = G
	goto d
a6:
	jV = *(*int32)(unsafe.Add(b, uint32(co)))
	cv = jV
	goto a7
L:
	m.StepsLeft = a - 1
	j0 = Fn6558(m, 1086)
	b = m.M
	a = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e0 = Fn11912(m, i, j0, 16)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if e0 == 0 {
		bf = cw
		goto ae
	}
	m.StepsLeft = a - 1
	e1 = Fn6650(m, e0, 13450632)
	b = m.M
	a = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if e1 != 0 {
		bf = e1
		goto ae
	}
	e2 = 0
	cC = aG
	cD = e2
	cE = e2
	goto M
ae:
	if aG != 0 {
		goto cv
	}
	bA = -1
cw:
	if bf != 0 {
		goto cx
	}
	if aG != 0 {
		bB = -1
		goto af
	}
	fd = 108
cy:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8463297)
	b = m.M
	a = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	fe = 0
	m.StepsLeft = a - 1
	Fn11734(m, 54, fd, fe, fe)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	bg = -1
j:
	cC = aG
	cD = bf
	cE = base.B2i32(0 < bg)
	goto M
cv:
	e3 = *(*int32)(unsafe.Add(b, uint32(aG)))
	if e3 == 0 {
		goto cz
	}
	j4 = *(*int32)(unsafe.Add(b, uint32(e3)))
	e4 = j4
cA:
	bA = e4
	goto cw
cz:
	e4 = -1
	goto cA
af:
	e7 = 0
	if base.B2i32(bA == e7)|base.B2i32(bB == e7) != 0 {
		fd = 107
		goto cy
	}
	if 0 < bA {
		goto cB
	}
cC:
	if bB <= 0 {
		bg = 1
		goto j
	}
	aR = 0
cD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 0
	cA = *(*int32)(unsafe.Add(b, uint32(bf)))
	if base.B2i32(cA == bC)|base.B2i32(aR < bC) != 0 {
		cB = bC
		goto ag
	}
	ka = *(*int32)(unsafe.Add(b, uint32(cA)))
	if ka <= aR {
		cB = 0
		goto ag
	}
	kb = *(*int32)(unsafe.Add(b, uint32(cA)+4))
	kc = *(*int32)(unsafe.Add(b, uint32(kb+aR<<2)))
	cB = kc
ag:
	m.StepsLeft = a - 1
	fa = Fn11909(m, bC, cB, aR, cv)
	b = m.M
	a = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if fa <= 0 {
		bg = fa
		goto j
	}
	fb = 1
	fc = aR + fb
	if fc != bB {
		aR = fc
		goto cD
	}
	bg = fb
	goto j
cx:
	e5 = *(*int32)(unsafe.Add(b, uint32(bf)))
	if e5 == 0 {
		goto cE
	}
	j5 = *(*int32)(unsafe.Add(b, uint32(e5)))
	e6 = j5
cF:
	bB = e6
	goto af
cE:
	e6 = -1
	goto cF
cB:
	aQ = 0
cG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = *(*int32)(unsafe.Add(b, uint32(aG)))
	cy = 0
	if base.B2i32(cx == cy)|base.B2i32(aQ < cy) != 0 {
		cz = cy
		goto ah
	}
	j6 = *(*int32)(unsafe.Add(b, uint32(cx)))
	if j6 <= aQ {
		cz = 0
		goto ah
	}
	j7 = *(*int32)(unsafe.Add(b, uint32(cx)+4))
	j8 = *(*int32)(unsafe.Add(b, uint32(j7+aQ<<2)))
	cz = j8
ah:
	m.StepsLeft = a - 1
	e8 = Fn11909(m, cz, 0, aQ, cv)
	b = m.M
	a = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	if e8 <= 0 {
		bg = e8
		goto j
	}
	e9 = aQ + 1
	if bA != e9 {
		aQ = e9
		goto cG
	}
	goto cC
cH:
	T = H
	U = I
	s = bD
	V = J
	x = bh
	y = 0
	W = K
	X = v
	Y = w
	Z = L
	aj = n
	aa = at
	t = o
	ab = N
	D = q
	ac = O
	ad = P
	ae = Q
	af = R
	ag = S
	goto c
q:
	cG = 1
	if n&4 != 0 {
		T = H
		U = I
		s = aH
		V = J
		x = aT
		y = aU
		W = K
		X = v
		Y = w
		Z = L
		aj = n
		aa = cG
		t = o
		ab = N
		D = q
		ac = O
		ad = P
		ae = Q
		af = R
		ag = S
		goto c
	}
	if e == 0 {
		goto cI
	}
	kK = *(*int32)(unsafe.Add(b, uint32(e)))
	fp = kK
cJ:
	if fp <= 0 {
		T = H
		U = I
		s = aH
		V = J
		x = aT
		y = aU
		W = K
		X = v
		Y = w
		Z = L
		aj = n
		aa = cG
		t = o
		ab = N
		D = q
		ac = O
		ad = P
		ae = Q
		af = R
		ag = S
		goto c
	}
	bi = 0
cK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cH = 0
	if base.B2i32(e == cH)|base.B2i32(bi < cH) != 0 {
		ai = cH
		goto ai
	}
	kL = *(*int32)(unsafe.Add(b, uint32(e)))
	if kL <= bi {
		ai = 0
		goto ai
	}
	kM = *(*int32)(unsafe.Add(b, uint32(e)+4))
	kN = *(*int32)(unsafe.Add(b, uint32(kM+bi<<2)))
	ai = kN
ai:
	av = 0
	kO = m.G0
	aw = kO - 80
	m.G0 = aw
	m.StepsLeft = a - 1
	aV = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if aV == 0 {
		goto cL
	}
	kT = *(*int32)(unsafe.Add(b, uint32(ai)+12))
	m.StepsLeft = a - 1
	kU = Fn6265(m, kT)
	b = m.M
	a = m.StepsLeft
	if kU < 0 {
		bE = av
		goto aj
	}
	m.StepsLeft = a - 1
	kV = Fn6558(m, 51)
	b = m.M
	a = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fr = Fn11912(m, ai, kV, 4)
	b = m.M
	a = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if fr != 0 {
		bE = fr
		goto aj
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435927)
	b = m.M
	a = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	fs = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 114, fs, fs)
	b = m.M
	a = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	B = -1
	C = av
b:
	m.StepsLeft = a - 1
	Fn8405(m, C)
	b = m.M
	a = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8430(m, aV)
	b = m.M
	a = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	m.G0 = aw + 80
	if 0 < B {
		goto cM
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	fK = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, fK, 8400728)
	b = m.M
	a = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	fL = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 109, fL, fL)
	b = m.M
	a = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	T = H
	U = I
	s = aH
	V = J
	x = aT
	y = aU
	W = K
	X = v
	Y = w
	Z = L
	aj = n
	aa = fK
	t = o
	ab = N
	D = q
	ac = O
	ad = P
	ae = Q
	af = R
	ag = S
	goto c
cN:
	m.StepsLeft = a - 1
	kI = Fn11923(m, q, bD, n)
	b = m.M
	a = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	if kI == 0 {
		goto cH
	}
	aH = bD
	aT = bh
	aU = 0
	goto q
ak:
	fo = 0
	T = H
	U = I
	s = fo
	V = J
	x = fn
	y = fo
	W = K
	X = v
	Y = w
	Z = L
	aj = n
	aa = at
	t = o
	ab = N
	D = q
	ac = O
	ad = P
	ae = Q
	af = R
	ag = S
	goto c
H:
	m.StepsLeft = a - 1
	bD = Fn11947(m, v, bh)
	b = m.M
	a = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if bD != 0 {
		goto cN
	}
	fn = bh
	goto ak
n:
	if n&128 != 0 {
		bh = ap
		goto H
	}
	if q == 0 {
		goto cO
	}
	if n&1 == 0 {
		au = q
		goto al
	}
	m.StepsLeft = a - 1
	fj = Fn6314(m, 13230068)
	b = m.M
	a = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	fk = 0
	m.StepsLeft = a - 1
	ku = Fn6329(m, fj, 130, fk, fk)
	b = m.M
	a = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	cF = fj
cP:
	if cF != 0 {
		au = cF
		goto al
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400728)
	b = m.M
	a = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	fl = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524334, fl, fl)
	b = m.M
	a = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	fn = ap
	goto ak
al:
	m.StepsLeft = a - 1
	aS = Fn11947(m, v, au)
	b = m.M
	a = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if aS == 0 {
		goto cQ
	}
	m.StepsLeft = a - 1
	kA = Fn11844(m, o, aS, n&-130)
	b = m.M
	a = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if kA == 0 {
		T = H
		U = I
		s = aS
		V = J
		x = ap
		y = au
		W = K
		X = v
		Y = w
		Z = L
		aj = n
		aa = at
		t = o
		ab = N
		D = q
		ac = O
		ad = P
		ae = Q
		af = R
		ag = S
		goto c
	}
	if n&1 == 0 {
		aH = aS
		aT = ap
		aU = au
		goto q
	}
	m.StepsLeft = a - 1
	kC = Fn11855(m, au, q)
	b = m.M
	a = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC != 0 {
		aH = aS
		aT = ap
		aU = au
		goto q
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400728)
	b = m.M
	a = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	fm = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 140, fm, fm)
	b = m.M
	a = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	T = H
	U = I
	s = aS
	V = J
	x = ap
	y = au
	W = K
	X = v
	Y = w
	Z = L
	aj = n
	aa = at
	t = o
	ab = N
	D = q
	ac = O
	ad = P
	ae = Q
	af = R
	ag = S
	goto c
cO:
	m.StepsLeft = a - 1
	kr = Fn6314(m, 13248416)
	b = m.M
	a = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	cF = kr
	goto cP
cQ:
	T = H
	U = I
	s = 0
	V = J
	x = ap
	y = au
	W = K
	X = v
	Y = w
	Z = L
	aj = n
	aa = at
	t = o
	ab = N
	D = q
	ac = O
	ad = P
	ae = Q
	af = R
	ag = S
	goto c
cI:
	fp = -1
	goto cJ
cL:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435927)
	b = m.M
	a = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	fq = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524294, fq, fq)
	b = m.M
	a = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	B = -1
	C = av
	goto b
aj:
	aI = -1
	k1 = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	m.StepsLeft = a - 1
	k2 = Fn11952(m, aV, aH, k1)
	b = m.M
	a = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if k2 == 0 {
		B = aI
		C = av
		goto b
	}
	m.StepsLeft = a - 1
	k4 = Fn8439(m, aV, aw+16, aw+12)
	b = m.M
	a = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if k4 <= 0 {
		goto cR
	}
	if bE != 0 {
		goto cS
	}
	if aV == 0 {
		goto cT
	}
	lh = *(*int32)(unsafe.Add(b, uint32(aV)))
	fA = lh
cU:
	bF = *(*int32)(unsafe.Add(b, uint32(ai)+44))
	if bF == 0 {
		goto cV
	}
	li = *(*int32)(unsafe.Add(b, uint32(bF)))
	fB = li
cW:
	lj = *(*int32)(unsafe.Add(b, uint32(ai)+32))
	if bF == 0 {
		goto cX
	}
	lk = *(*int32)(unsafe.Add(b, uint32(bF)+4))
	fC = lk
cY:
	m.StepsLeft = a - 1
	al = Fn8406(m, fB, lj, fC)
	b = m.M
	a = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if al == 0 {
		goto cZ
	}
	m.StepsLeft = a - 1
	lm = Fn7585(m, al)
	b = m.M
	a = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm <= 0 {
		B = aI
		C = al
		goto b
	}
	m.StepsLeft = a - 1
	lo = Fn8421(m, al, fA)
	b = m.M
	a = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if lo <= 0 {
		B = aI
		C = al
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(ai)+40)) = al
	m.StepsLeft = a - 1
	lq = Fn11934(m, ai, 1)
	b = m.M
	a = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	fD = 0
	*(*int32)(unsafe.Add(b, uint32(ai)+40)) = fD
	if lq == fD {
		B = aI
		C = al
		goto b
	}
	fE = *(*int32)(unsafe.Add(b, uint32(ai)+20))
	ls = *(*int32)(unsafe.Add(b, uint32(fE)+8))
	lt = *(*int32)(unsafe.Add(b, uint32(fE)))
	lu = *(*int32)(unsafe.Add(b, uint32(aw)+12))
	m.StepsLeft = a - 1
	fF = Fn7586(m, al, ls, lt, aw+16, lu)
	b = m.M
	a = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if 0 < fF {
		B = fF
		C = al
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	fG = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, fG, 8435927)
	b = m.M
	a = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	fH = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 158, fH, fH)
	b = m.M
	a = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	B = fG
	C = al
	goto b
cR:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435927)
	b = m.M
	a = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	ft = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 147, ft, ft)
	b = m.M
	a = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	B = aI
	C = av
	goto b
cS:
	cI = *(*int32)(unsafe.Add(b, uint32(aw)+12))
	k9 = *(*int32)(unsafe.Add(b, uint32(bE)))
	if cI != k9 {
		goto c0
	}
	ld = *(*int32)(unsafe.Add(b, uint32(bE)+8))
	cJ = 0
	if cI == cJ {
		cN = cJ
		goto am
	}
	cK = aw + 16
	cL = ld
	fv = cI
c1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fw = int32(*(*uint8)(unsafe.Add(b, uint32(cK))))
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(cL))))
	if fw == fx {
		goto c2
	}
	cN = fw - fx
am:
	if cN == 0 {
		goto c3
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435927)
	b = m.M
	a = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	fz = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 158, fz, fz)
	b = m.M
	a = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	B = 0
	C = av
	goto b
c0:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435927)
	b = m.M
	a = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	fu = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 120, fu, fu)
	b = m.M
	a = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	B = aI
	C = av
	goto b
c2:
	cM = 1
	fy = fv - cM
	if fy != 0 {
		cK = cK + cM
		cL = cL + cM
		fv = fy
		goto c1
	}
	cN = cJ
	goto am
c3:
	B = 1
	C = av
	goto b
cT:
	fA = 0
	goto cU
cV:
	fB = 0
	goto cW
cX:
	fC = 0
	goto cY
cZ:
	B = aI
	C = 0
	goto b
cM:
	fI = bi + 1
	if e == 0 {
		goto c4
	}
	lB = *(*int32)(unsafe.Add(b, uint32(e)))
	fJ = lB
c5:
	if fI < fJ {
		bi = fI
		goto cK
	}
	T = H
	U = I
	s = aH
	V = J
	x = aT
	y = aU
	W = K
	X = v
	Y = w
	Z = L
	aj = n
	aa = cG
	t = o
	ab = N
	D = q
	ac = O
	ad = P
	ae = Q
	af = R
	ag = S
	goto c
c4:
	fJ = -1
	goto c5
aP:
	if y != 0 {
		goto c6
	}
	m.StepsLeft = a - 1
	Fn6340(m, s)
	b = m.M
	a = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
an:
	if x == t {
		goto e
	}
	m.StepsLeft = a - 1
	lJ = Fn6315(m, x)
	b = m.M
	a = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto e
c6:
	c4 = s
c7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c5 = Fn6337(m, c4)
	b = m.M
	a = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	lG = Fn6315(m, c4)
	b = m.M
	a = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if c5 == 0 {
		goto an
	}
	if c5 != y {
		c4 = c5
		goto c7
	}
	goto an
aQ:
	c6 = s
c8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c7 = Fn6337(m, c6)
	b = m.M
	a = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	lM = Fn6315(m, c6)
	b = m.M
	a = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if c7 == 0 {
		goto e
	}
	if c7 != t {
		c6 = c7
		goto c8
	}
	goto e
aR:
	m.StepsLeft = a - 1
	Fn6340(m, s)
	b = m.M
	a = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	goto e
aS:
	if 0 < bY {
		goto c9
	}
da:
	m.StepsLeft = a - 1
	Fn11740(m, bj, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	goto aT
c9:
	dk = bj
	fQ = bY
db:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lS = *(*int32)(unsafe.Add(b, uint32(dk)))
	m.StepsLeft = a - 1
	Fn7679(m, lS)
	b = m.M
	a = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	fR = fQ - 1
	if fR != 0 {
		dk = dk + 4
		fQ = fR
		goto db
	}
	goto da
aV:
	*(*int32)(unsafe.Add(b, uint32(aJ)+8)) = 3
	fU = *(*int32)(unsafe.Add(b, uint32(E)+128))
	if fU == 0 {
		dr = aW
		ds = E
		dt = aq
		du = aX
		dv = aY
		dw = aZ
		dx = aK
		dy = a0
		dz = dm
		goto v
	}
	lZ = *(*int32)(unsafe.Add(b, uint32(E)+124))
	m.StepsLeft = a - 1
	bl = Fn11819(m, fU, lZ, 3, 8414968)
	b = m.M
	a = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	if bl != 0 {
		goto dc
	}
	mv = *(*int32)(unsafe.Add(b, uint32(E)+128))
	*(*int32)(unsafe.Add(b, uint32(E))) = mv
	m.StepsLeft = a - 1
	Fn18325(m, 0, 2, 8623289, E)
	b = m.M
	a = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aJ)+8)) = 2
ao:
	if aK == 0 {
		goto dd
	}
	m.StepsLeft = a - 1
	mx = Fn11857(m, aK, aq)
	b = m.M
	a = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	if mx != 0 {
		a2 = aW
		aM = E
		a3 = aq
		a4 = aX
		bn = aY
		aN = aZ
		bo = aK
		a5 = a0
		bp = bl
		goto h
	}
	f4 = 0
	m.StepsLeft = a - 1
	Fn18325(m, f4, 2, 8677480, f4)
	b = m.M
	a = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aJ)+8)) = 2
	a2 = aW
	aM = E
	a3 = aq
	a4 = aX
	bn = aY
	aN = aZ
	bo = aK
	a5 = a0
	bp = bl
	goto h
dc:
	l3 = m.G0
	a1 = l3 - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(b, uint32(a1)+12)) = 0
	l4 = *(*int32)(unsafe.Add(b, uint32(aq)))
	m.StepsLeft = a - 1
	l5 = Fn6568(m, l4)
	b = m.M
	a = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 != 22 {
		goto de
	}
	fW = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	if fW == 0 {
		ar = dl
		goto ap
	}
	ma = *(*int32)(unsafe.Add(b, uint32(fW)+20))
	ar = ma
ap:
	fX = 0
	if ar == fX {
		goto df
	}
	mb = *(*int32)(unsafe.Add(b, uint32(ar)))
	fY = mb
dg:
	if fY <= 0 {
		as = fX
		goto aq
	}
	bm = 0
dh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dn = 0
	if base.B2i32(ar == dn)|base.B2i32(bm < dn) != 0 {
		do = dn
		goto ar
	}
	mc = *(*int32)(unsafe.Add(b, uint32(ar)))
	if mc <= bm {
		do = 0
		goto ar
	}
	md = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	me = *(*int32)(unsafe.Add(b, uint32(md+bm<<2)))
	do = me
ar:
	fZ = *(*int32)(unsafe.Add(b, uint32(do)+28))
	if fZ == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	mf = Fn8459(m, a1+12, fZ, 0)
	b = m.M
	a = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if mf != 0 {
		goto as
	}
	mh = *(*int32)(unsafe.Add(b, uint32(a1)+12))
	m.StepsLeft = a - 1
	Fn6249(m, mh)
	b = m.M
	a = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	as = 0
aq:
	m.G0 = a1 + 16
	if as != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(b, uint32(aJ)+8)) = 2
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto ao
de:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8739165)
	b = m.M
	a = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	fV = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 108, fV, fV)
	b = m.M
	a = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	ar = dl
	goto ap
df:
	fY = -1
	goto dg
dj:
	mk = *(*int32)(unsafe.Add(b, uint32(a1)+12))
	as = mk
	goto aq
as:
	f0 = bm + 1
	if ar == 0 {
		goto dk
	}
	mj = *(*int32)(unsafe.Add(b, uint32(ar)))
	f1 = mj
dl:
	if f0 < f1 {
		bm = f0
		goto dh
	}
	goto dj
dk:
	f1 = -1
	goto dl
di:
	aL = 0
dm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if as == 0 {
		goto dn
	}
	ml = *(*int32)(unsafe.Add(b, uint32(as)))
	f2 = ml
do:
	if aL < f2 {
		goto dp
	}
	m.StepsLeft = a - 1
	Fn6249(m, as)
	b = m.M
	a = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	goto ao
dn:
	f2 = -1
	goto do
dp:
	dp = 0
	if base.B2i32(as == dp)|base.B2i32(aL < dp) != 0 {
		dq = dp
		goto at
	}
	mm = *(*int32)(unsafe.Add(b, uint32(as)))
	if mm <= aL {
		dq = 0
		goto at
	}
	mn = *(*int32)(unsafe.Add(b, uint32(as)+4))
	mo = *(*int32)(unsafe.Add(b, uint32(mn+aL<<2)))
	dq = mo
at:
	m.StepsLeft = a - 1
	mp = Fn11758(m, bl, dq)
	b = m.M
	a = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if mp == 0 {
		goto dq
	}
dr:
	aL = aL + 1
	goto dm
dq:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	f3 = 2
	*(*int32)(unsafe.Add(b, uint32(aJ)+8)) = f3
	*(*int32)(unsafe.Add(b, uint32(E)+16)) = aL
	m.StepsLeft = a - 1
	Fn18325(m, 0, f3, 8758250, E+16)
	b = m.M
	a = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	goto dr
dd:
	a2 = aW
	aM = E
	a3 = aq
	a4 = aX
	bn = aY
	aN = aZ
	bo = 0
	a5 = a0
	bp = bl
	goto h
az:
	m.StepsLeft = a - 1
	Fn7616(m, a5)
	b = m.M
	a = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto aA
aB:
	m.StepsLeft = a - 1
	mF = Fn6315(m, f5)
	b = m.M
	a = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	goto aC
aD:
	m.StepsLeft = a - 1
	mH = Fn6315(m, a2)
	b = m.M
	a = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto aE
aF:
	m.StepsLeft = a - 1
	Fn11940(m, a3)
	b = m.M
	a = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn13742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cl, ko, c, kp, cm, kq, kr, ks, bl, kt, ku, kv, ey, kw, ez, eA int32
	var cn, kx, eB, ky, kz, eC, kA, kB, eD, kC, eE, kD, co, kE, kF, kG int32
	var kH, eF, ah, kI, aJ, kJ, cp, kK, kL, eG, eH, q, kM, eI, w, kN int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, kO, bm, kP, eR, kQ, eS, eT, aK int32
	var eU, cq, kR, kS, eV, cr, eW, ai, aj, bn, kT, kU, kV, eX, eY, bo int32
	var eZ, cs, I, kW, e0, kX, e1, e2, kY, ct, cu, e3, J, e4, aL, kZ int32
	var k0, k1, e5, e6, e7, e8, aM, e9, fa, k2, ak, r, bp, fb, k3, fc int32
	var cv, fd, W, cw, fe, ff, X, fg, fh, fi, k4, bq, fj, k5, fk, k6 int32
	var fl, k7, cx, fm, fn, fo, fp, fq, fr, br, fs, ft, k8, fu, fv, fw int32
	var cy, cz, k9, fx, la, cA, cB, cC, fy, fz, aN, bs, fA, fB, lb, fC int32
	var lc, ld, cD, cE, fD, cF, le, fE, lf, lg, bt, fF, al, lh, aO, li int32
	var cG, lj, lk, fG, fH, s, ll, fI, x, lm, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, ln, bu, lo, fR, lp, fS, fT, aP, fU, cH, lq, lr, fV, cI int32
	var fW, am, an, bv, ls, lt, lu, fX, fY, bw, fZ, cJ, K, lv, f0, lw int32
	var f1, f2, lx, cK, cL, f3, L, f4, aQ, ly, lz, lA, f5, f6, f7, f8 int32
	var aR, f9, ga, lB, ao, t, bx, gb, lC, gc, cM, gd, Y, cN, ge, gf int32
	var Z, gg, gh, gi, lD, by, gj, lE, gk, lF, gl, lG, cO, gm, gn, gp int32
	var gq, gr, gs, bz, gt, gu, lH, gv, gw, gx, cP, cQ, lI, gy, lJ, cR int32
	var cS, cT, gz, gA, aS, bA, gB, gC, lK, gD, lL, lM, cU, cV, gE, cW int32
	var lN, lO, lP, lQ, lR, lS, cX, lT, lU, lV, lW, lX, lY, cY, lZ, l2 int32
	var gF, l3, l4, l5, cZ, l6, gG, gH, gI, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, l7, bB, y, aT, e, dd, de, ap, aq, ar int32
	var gJ, aU, df, bC, dg, bD, bE, bF, bG, gK, dh, l8, gL, l9, gM, bH int32
	var gN, gO, gP, gQ, gR, as, at, f, z, gS, ma, mb, aV, mc, gT, gU int32
	var md, N, h, gV, gW, bI, i, O, P, di, u, v, au, dj, gX, Q int32
	var A, gY, aa, gZ, g0, g1, g2, g3, g4, g5, g6, g7, dk, dl, dm, dn int32
	var do, dp, bJ, bK, bL, bM, av, g8, g9, ha, dq, dr, bN, bO, hb, aw int32
	var hc, hd, ds, dt, du, dv, he, hf, ab, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, dw, dx, dy, dz, dA, dB, bP, bQ, bR, bS, ax, hp, hq, hr int32
	var dC, dD, bT, bU, hs, ay, ht, hu, dE, dF, dG, dH, hv, bV, ac, bW int32
	var bX, me, hw, hx, ad, g, B, C, D, E, hy, dI, bY, mf, dJ, dK int32
	var bZ, aW, ae, hz, mg, hA, hB, hC, mh, hD, hE, hF, mi, hG, dL, dM int32
	var hH, R, hI, b0, aX, dN, af, dO, mj, hJ, hK, hL, mk, hM, hN, hO int32
	var ml, hP, dP, dQ, az, hQ, hR, hS, hT, hU, mm, mn, hV, hW, dR, aY int32
	var hX, dS, aA, hY, hZ, h0, h1, mo, dT, aB, aZ, b1, S, h2, h3, a0 int32
	var h4, h5, h6, h7, dU, h8, h9, ia, ib, mp, ic, id, ie, ig, ih, mq int32
	var ii, dV, dW, dX, a1, ij, F, mr, ik, il, ms, im, in, io, ip, mt int32
	var dY, dZ, d0, d1, d2, a2, b2, d3, b3, iq, mu, mv, ir, is, mw, mx int32
	var it, iu, j, aC, aD, aE, my, iv, iw, mz, ix, iy, l, n, o, G int32
	var iz, a3, a4, k, p, mA, iA, iB, iC, iD, d4, d5, d6, iE, d7, iF int32
	var a5, iG, iH, iI, iJ, iK, b4, iL, iM, d8, iN, iO, iP, b5, iQ, iR int32
	var d9, a6, iS, iT, iU, iV, iW, iX, iY, iZ, i0, ea, eb, ec, i1, ed int32
	var i2, a7, i3, i4, i5, i6, i7, b6, i8, i9, ee, ja, jb, jc, b7, jd int32
	var je, ef, a8, jf, jg, jh, ji, jj, jk, jl, jm, a9, jn, b8, jo, T int32
	var jp, jq, b9, ca, eg, jr, eh, mB, aF, ba, js, bb, bc, bd, be, cb int32
	var bf, cc, bg, cd, ce, cf, cg, jt, H, ei, d, ej, ju, ag, jv, jw int32
	var aG, aH, jx, jy, ek, el, em, jz, en, jA, eo, jB, ep, bh, jC, jD int32
	var eq, mC, jE, mD, er, mE, jF, mF, jG, jH, jI, jJ, mG, es, jK, jL int32
	var jM, jN, jO, mH, et, jP, jQ, jR, jS, eu, mI, jT, ch, bi, jU, mJ int32
	var mK, mL, mM, jV, mN, jW, jX, ci, cj, mO, jY, U, jZ, V, j0, mP int32
	var aI, j1, bj, j2, mQ, j3, mR, mS, j4, mT, ev, j5, j6, mU, mV, j7 int32
	var mW, j8, mX, j9, mY, mZ, ka, m0, kb, ck, kc, ew, kd, bk, ke, m1 int32
	var m2, kf, m3, m4, ex, kg, kh, m5, m6, ki, kj, kk, kl int32
	var m7, km, m8, m9, kn, na, nb, nc int64
	_, _, _ = me, my, mz
	cl = 0
	ko = m.G0
	c = ko - 7840
	m.G0 = c
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = kp
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	m.StepsLeft = b - 1
	kq = Fn13659(m, l1)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if kq == 0 {
		goto I
	}
	U = l0
	jZ = l1
	V = c
	j0 = cm
J:
	mP = *(*int32)(unsafe.Add(a, uint32(U)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(mP)))
	j1 = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)+100))
	m.StepsLeft = b - 1
	j2 = Fn13640(m, aI)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+1088)) = j2
	if j2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = 0
	m.StepsLeft = b - 1
	j3 = Fn13649(m, bj, 24, V+1088)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = j3
	mS = *(*int32)(unsafe.Add(a, uint32(V)+1088))
	if mS != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j4 = Fn13614(m, j3, bj)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+1088)) = j4
	if j4 != 0 {
		goto d
	}
	ev = -7480
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	j6 = Fn13639(m, aI, j5)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if j6 != 0 {
		goto L
	}
M:
	j8 = ev + 8
	if j8 != 0 {
		ev = j8
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+92)) = j1
	mX = *(*int32)(unsafe.Add(a, uint32(V)+1088))
	if mX == 0 {
		goto N
	}
O:
	j9 = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if j9 != 0 {
		goto P
	}
	ka = 0
Q:
	m.StepsLeft = b - 1
	Fn13604(m, bj, ka)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = 0
N:
	ki = jZ
	kj = V
	kk = j0
	kl = 0
R:
	*(*int32)(unsafe.Add(a, uint32(ki)+92)) = kk
	m.G0 = kj + 7840
	m.StepsLeft = b
	return kl
S:
	kb = *(*int32)(unsafe.Add(a, uint32(H)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	if ck == 0 {
		goto i
	}
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(ju)))
	kd = 0
	if ck != 1 {
		goto T
	}
	kg = kd
U:
	kh = kc + kg<<1
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(kh))))
	if ew != m5&8191 {
		goto i
	}
	m6 = 66
	*(*uint16)(unsafe.Add(a, uint32(kh))) = uint16(m6)
i:
	ki = ei
	kj = d
	kk = ej
	kl = -1
	goto R
a:
	m.StepsLeft = b
	return 0
I:
	ks = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	bl = 0
	base.MemoryFill(m, c+1088|4, bl, int32(2756))
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+1088)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(l0)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(ku<<2)+uint32(_consts[26])))
	ey = *(*int32)(unsafe.Add(a, uint32(kv)+16))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if kw == bl {
		goto b
	}
	ez = ey
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = ez - 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = eA + 1
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if kx == 32 {
		eA = cn
		goto W
	}
	m.StepsLeft = b - 1
	eB = Fn13725(m, cn, l0, c+7792, c)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(kz) {
		goto p
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if eC == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	kA = Fn13601(m, l1, eC, 1)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if kA != 0 {
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(eD)+110)))
	if kC == 0 {
		goto b
	}
	eE = 0
	base.MemoryFill(m, c, eE, int32(1080))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 281474976776192
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+3836)) = eE
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = kD
	*(*int32)(unsafe.Add(a, uint32(c)+3844)) = c
	co = c + 1088
	m.StepsLeft = b - 1
	kE = Fn13731(m, co, eD+108)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if kE != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kG = Fn13743(m, co, 0)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if kG != 0 {
		goto b
	}
	eF = c + 1140
	ah = *(*int32)(unsafe.Add(a, uint32(c+1088)+60))
	if ah != 0 {
		goto X
	}
	aJ = 0
Y:
	kJ = *(*int32)(unsafe.Add(a, uint32(co)+2756))
	cp = *(*int32)(unsafe.Add(a, uint32(kJ)+44))
	kK = base.I32_div_s(cp, int32(256))
	if uint32(ah) < uint32(aJ) {
		goto Z
	}
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+1148))
	if cr == 0 {
		cs = cl
		goto q
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+1140))
	if eW == 0 {
		cs = cl
		goto q
	}
	ai = cr
	aj = cl
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	if base.B2i32(bn == 0)|base.B2i32(uint32(bn) <= uint32(ai)) != 0 {
		bo = aj
		goto r
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if base.B2i32(ai != kT)|base.B2i32(15 < uint32(aj)) != 0 {
		bo = aj
		goto r
	}
	kU = int32(*(*int16)(unsafe.Add(a, uint32(ai+2))))
	kV = int32(*(*int16)(unsafe.Add(a, uint32(bn)+2)))
	eX = kU - kV
	eY = eX >> 31
	*(*int32)(unsafe.Add(a, uint32(l0+60+aj*12))) = eX ^ eY - eY
	bo = aj + 1
r:
	eZ = ai + 44
	if uint32(eZ) < uint32(cr+eW*44) {
		ai = eZ
		aj = bo
		goto ab
	}
	cs = bo
q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = cs
	I = l0 + 60
	kW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e0 = base.I32_div_u_s(kW, int32(100))
	kX = m.G0
	e1 = kX - 16
	e2 = 1
	kY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	switch kY {
	case 0:
		cF = e2
		goto s
	case 1:
		goto ac
	default:
	}
	ct = -1
	cu = I
	e3 = 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = cu
	e4 = ct
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = J + 12
	kZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	k0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if kZ < k0 {
		goto af
	}
ag:
	e7 = 1
	e8 = e3 + e7
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if uint32(e8) < uint32(aM) {
		ct = ct - e7
		cu = cu + 12
		e3 = e8
		goto ad
	}
	if uint32(aM) < 2 {
		cF = e2
		goto s
	}
	e9 = 1
	fa = aM - e9
	k2 = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = e9
	r = 0
	bp = k2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = base.B2i32(ak == fa)
	k3 = *(*int32)(unsafe.Add(a, uint32(I+ak*12)))
	fc = k3 - bp
	if fb|base.B2i32(e0 < fc) == 0 {
		goto ai
	}
	cv = 0
	fd = fb & base.B2i32(fc <= e0)
	W = ak + fd
	if uint32(W) <= uint32(r) {
		cy = cv
		cz = r
		goto t
	}
	cw = ak + fd - r
	fe = 3
	ff = cw & fe
	if uint32(fe) <= uint32(cw-1) {
		goto aj
	}
	fp = cv
	fq = r
ak:
	fr = 12
	br = I + fq*fr
	fs = fp
	ft = ff * fr
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	fu = 12
	fv = fs + k8
	fw = ft - fu
	if fw != 0 {
		br = br + fu
		fs = fv
		ft = fw
		goto al
	}
	cy = fv
	cz = W
t:
	k9 = base.I32_div_s(cy, cz)
	*(*int32)(unsafe.Add(a, uint32(I+r*12))) = k9
	if uint32(fa) <= uint32(W) {
		cA = W
		cB = r
		cC = bp
		goto u
	}
	fx = W + 1
	la = *(*int32)(unsafe.Add(a, uint32(I+fx*12)))
	cA = W
	cB = fx
	cC = la
u:
	fy = cA + 1
	if uint32(fy) < uint32(aM) {
		ak = fy
		r = cB
		bp = cC
		goto ah
	}
	fz = 1
	aN = l0 + 72
	bs = fz
	fA = fz
	fB = aM
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if lb != 0 {
		goto an
	}
	cD = bs
	cE = fB
ao:
	fD = fA + 1
	if uint32(fD) < uint32(cE) {
		aN = aN + 12
		bs = cD
		fA = fD
		fB = cE
		goto am
	}
	cF = cD
s:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = cF
ac:
	le = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = le
	fE = c + 1088
	m.StepsLeft = b - 1
	lf = Fn13743(m, fE, 1)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if lf != 0 {
		goto b
	}
	bt = 0
	fF = c + 2488
	al = *(*int32)(unsafe.Add(a, uint32(c+2436)+60))
	if al != 0 {
		goto ap
	}
	aO = bt
aq:
	li = *(*int32)(unsafe.Add(a, uint32(fE)+2756))
	cG = *(*int32)(unsafe.Add(a, uint32(li)+44))
	lj = base.I32_div_s(cG, int32(256))
	if uint32(al) < uint32(aO) {
		goto ar
	}
as:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+2496))
	if cI == 0 {
		cJ = bt
		goto v
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+2488))
	if fW == 0 {
		cJ = bt
		goto v
	}
	am = cI
	an = bt
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(am+20)))
	if base.B2i32(bv == 0)|base.B2i32(uint32(bv) <= uint32(am)) != 0 {
		bw = an
		goto w
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	if base.B2i32(am != ls)|base.B2i32(15 < uint32(an)) != 0 {
		bw = an
		goto w
	}
	lt = int32(*(*int16)(unsafe.Add(a, uint32(am+2))))
	lu = int32(*(*int16)(unsafe.Add(a, uint32(bv)+2)))
	fX = lt - lu
	fY = fX >> 31
	*(*int32)(unsafe.Add(a, uint32(l0+576+an*12))) = fX ^ fY - fY
	bw = an + 1
w:
	fZ = am + 44
	if uint32(fZ) < uint32(cI+fW*44) {
		am = fZ
		an = bw
		goto at
	}
	cJ = bw
v:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = cJ
	K = l0 + 576
	lv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f0 = base.I32_div_u_s(lv, int32(100))
	lw = m.G0
	f1 = lw - 16
	f2 = 1
	lx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	switch lx {
	case 0:
		cW = f2
		goto x
	case 1:
		goto au
	default:
	}
	cK = -1
	cL = K
	f3 = 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = cL
	f4 = cK
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = L + 12
	ly = *(*int32)(unsafe.Add(a, uint32(aQ)))
	lz = *(*int32)(unsafe.Add(a, uint32(L)))
	if ly < lz {
		goto ax
	}
ay:
	f7 = 1
	f8 = f3 + f7
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if uint32(f8) < uint32(aR) {
		cK = cK - f7
		cL = cL + 12
		f3 = f8
		goto av
	}
	if uint32(aR) < 2 {
		cW = f2
		goto x
	}
	f9 = 1
	ga = aR - f9
	lB = *(*int32)(unsafe.Add(a, uint32(K)))
	ao = f9
	t = 0
	bx = lB
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = base.B2i32(ao == ga)
	lC = *(*int32)(unsafe.Add(a, uint32(K+ao*12)))
	gc = lC - bx
	if gb|base.B2i32(f0 < gc) == 0 {
		goto aA
	}
	cM = 0
	gd = gb & base.B2i32(gc <= f0)
	Y = ao + gd
	if uint32(Y) <= uint32(t) {
		cP = cM
		cQ = t
		goto y
	}
	cN = ao + gd - t
	ge = 3
	gf = cN & ge
	if uint32(ge) <= uint32(cN-1) {
		goto aB
	}
	gq = cM
	gr = t
aC:
	gs = 12
	bz = K + gr*gs
	gt = gq
	gu = gf * gs
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	gv = 12
	gw = gt + lH
	gx = gu - gv
	if gx != 0 {
		bz = bz + gv
		gt = gw
		gu = gx
		goto aD
	}
	cP = gw
	cQ = Y
y:
	lI = base.I32_div_s(cP, cQ)
	*(*int32)(unsafe.Add(a, uint32(K+t*12))) = lI
	if uint32(ga) <= uint32(Y) {
		cR = Y
		cS = t
		cT = bx
		goto z
	}
	gy = Y + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(K+gy*12)))
	cR = Y
	cS = gy
	cT = lJ
z:
	gz = cR + 1
	if uint32(gz) < uint32(aR) {
		ao = gz
		t = cS
		bx = cT
		goto az
	}
	gA = 1
	aS = l0 + 588
	bA = gA
	gB = gA
	gC = aR
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if lK != 0 {
		goto aF
	}
	cU = bA
	cV = gC
aG:
	gE = gB + 1
	if uint32(gE) < uint32(cV) {
		aS = aS + 12
		bA = cU
		gB = gE
		gC = cV
		goto aE
	}
	cW = cU
x:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = cW
au:
	lN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = lN
b:
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if lP != 0 {
		goto aH
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	lS = base.I32_div_s(lR*50, int32(2048))
	cX = lS
aI:
	lT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(lT)
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = cX
	lU = base.I32_div_s(cX, int32(5))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if lV != 0 {
		goto aJ
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	lY = base.I32_div_s(lX*50, int32(2048))
	cY = lY
aK:
	lZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(lZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = cY
	l2 = base.I32_div_s(cY, int32(5))
	*(*int32)(unsafe.Add(a, uint32(l0)+768)) = l2
	gF = c + 1088
	m.StepsLeft = b - 1
	Fn13746(m, gF)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l5 = base.I32_div_u_s(l4, int32(14))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	l6 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	gG = l6 << 3
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[29])))
	if gH != 5531 {
		goto aL
	}
	H = l0
	ei = l1
	d = c
	ej = cm
	ju = cZ
aM:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+780))
	if ag == 0 {
		goto S
	}
	jv = ag & 3
	jw = 0
	if 4 <= uint32(ag) {
		goto aN
	}
	el = jw
aO:
	em = el*36 + H + 784
	jz = jv
	en = d + 7792 + el<<2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = em
	jA = jz - 1
	if jA != 0 {
		em = em + 36
		jz = jA
		en = en + 4
		goto aP
	}
aQ:
	if ag != 1 {
		goto aR
	}
aS:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
	mI = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = mI
	nb = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = nb
	nc = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = nc
	jT = d + 1088
	ch = eu
	bi = eu
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	jU = Fn13725(m, jT, H, d+7792, d+7836)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	mK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if 1 < uint32(mK) {
		ci = ch
		cj = bi
		goto e
	}
	mL = *(*int32)(unsafe.Add(a, uint32(H)+36))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	jV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn13600(m, mM, jV, d)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if jV == 0 {
		ci = ch
		cj = bi
		goto e
	}
	jW = 1
	jX = *(*int32)(unsafe.Add(a, uint32(d)))
	if ch&255 == 0 {
		goto aU
	}
	if jX == bi {
		ci = jW
		cj = bi
		goto e
	}
	jY = 0
aV:
	*(*uint8)(unsafe.Add(a, uint32(H)+32)) = uint8(jY)
	U = H
	jZ = ei
	V = d
	j0 = ej
	goto J
p:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if lO != 0 {
		ez = eB
		goto V
	}
	goto b
X:
	kI = *(*int32)(unsafe.Add(a, uint32(eF)))
	aJ = ah + kI*44
	goto Y
Z:
	kL = base.I32_div_s(cp*6000, int32(2048))
	if uint32(cp+255) < 511 {
		goto aW
	}
	eG = kK
aX:
	eH = *(*int32)(unsafe.Add(a, uint32(eF)+24))
	q = ah
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = int32(*(*int8)(unsafe.Add(a, uint32(q)+1)))
	if kM == eH {
		goto aZ
	}
a0:
	eT = q + 44
	if uint32(eT) < uint32(aJ) {
		q = eT
		goto aY
	}
	aK = ah
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = aK + 20
	cq = *(*int32)(unsafe.Add(a, uint32(eU)))
	if cq == 0 {
		goto A
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	if aK == kR {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	*(*int32)(unsafe.Add(a, uint32(aK+24))) = kS
A:
	eV = aK + 44
	if uint32(eV) < uint32(aJ) {
		aK = eV
		goto a1
	}
	goto aa
aW:
	eG = 1
	goto aX
aZ:
	eI = int32(*(*int16)(unsafe.Add(a, uint32(q)+2)))
	w = ah
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = int32(*(*int8)(unsafe.Add(a, uint32(w+1))))
	if eH != 0-kN {
		goto f
	}
	eJ = int32(*(*int16)(unsafe.Add(a, uint32(w+2))))
	if eJ <= eI {
		goto f
	}
	eK = int32(*(*int16)(unsafe.Add(a, uint32(q)+8)))
	eL = int32(*(*int16)(unsafe.Add(a, uint32(w+8))))
	if eK < eL {
		goto a3
	}
	eM = eL
a4:
	eN = int32(*(*int16)(unsafe.Add(a, uint32(q)+6)))
	eO = int32(*(*int16)(unsafe.Add(a, uint32(w+6))))
	if eO < eN {
		goto a5
	}
	eP = eO
a6:
	eQ = eM - eP
	if eQ < eG {
		goto f
	}
	kO = base.I32_div_s(kL, eQ)
	bm = eJ - eI + kO
	kP = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if bm < kP {
		goto a7
	}
a8:
	eR = w + 28
	kQ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if kQ <= bm {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w+20))) = q
	*(*int32)(unsafe.Add(a, uint32(eR))) = bm
f:
	eS = w + 44
	if uint32(eS) < uint32(aJ) {
		w = eS
		goto a2
	}
	goto a0
a3:
	eM = eK
	goto a4
a5:
	eP = eN
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bm
	goto a8
af:
	m7 = *(*int64)(unsafe.Add(a, uint32(J)))
	km = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(J))) = km
	*(*int64)(unsafe.Add(a, uint32(aL))) = m7
	k1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = k1
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = e5
	*(*int64)(unsafe.Add(a, uint32(e1))) = km
	e6 = e4 + 1
	if e6 != 0 {
		J = J - 12
		e4 = e6
		goto ae
	}
	goto ag
ai:
	cA = ak
	cB = r
	cC = bp
	goto u
aj:
	X = I + r*12
	fg = cv
	fh = cw & -4
	fi = r
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(X)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = bq
	fj = X + 12
	k5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = bq
	fk = X + 24
	k6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bq
	fl = X + 36
	k7 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = bq
	cx = k7 + (k6 + (k5 + (fg + k4)))
	fm = 4
	fn = fi + fm
	fo = fh - fm
	if fo != 0 {
		X = X + 48
		fg = cx
		fh = fo
		fi = fn
		goto a9
	}
	if ff == 0 {
		cy = cx
		cz = W
		goto t
	}
	fp = cx
	fq = fn
	goto ak
an:
	fC = I + bs*12
	lc = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = lc
	m8 = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(fC))) = m8
	ld = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	cD = bs + 1
	cE = ld
	goto ao
ap:
	lh = *(*int32)(unsafe.Add(a, uint32(fF)))
	aO = al + lh*44
	goto aq
ar:
	lk = base.I32_div_s(cG*6000, int32(2048))
	if uint32(cG+255) < 511 {
		goto ba
	}
	fG = lj
bb:
	fH = *(*int32)(unsafe.Add(a, uint32(fF)+24))
	s = al
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if ll == fH {
		goto bd
	}
be:
	fT = s + 44
	if uint32(fT) < uint32(aO) {
		s = fT
		goto bc
	}
	aP = al
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = aP + 20
	cH = *(*int32)(unsafe.Add(a, uint32(fU)))
	if cH == 0 {
		goto B
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if aP == lq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	lr = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	*(*int32)(unsafe.Add(a, uint32(aP+24))) = lr
B:
	fV = aP + 44
	if uint32(fV) < uint32(aO) {
		aP = fV
		goto bf
	}
	goto as
ba:
	fG = 1
	goto bb
bd:
	fI = int32(*(*int16)(unsafe.Add(a, uint32(s)+2)))
	x = al
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = int32(*(*int8)(unsafe.Add(a, uint32(x+1))))
	if fH != 0-lm {
		goto g
	}
	fJ = int32(*(*int16)(unsafe.Add(a, uint32(x+2))))
	if fJ <= fI {
		goto g
	}
	fK = int32(*(*int16)(unsafe.Add(a, uint32(s)+8)))
	fL = int32(*(*int16)(unsafe.Add(a, uint32(x+8))))
	if fK < fL {
		goto bh
	}
	fM = fL
bi:
	fN = int32(*(*int16)(unsafe.Add(a, uint32(s)+6)))
	fO = int32(*(*int16)(unsafe.Add(a, uint32(x+6))))
	if fO < fN {
		goto bj
	}
	fP = fO
bk:
	fQ = fM - fP
	if fQ < fG {
		goto g
	}
	ln = base.I32_div_s(lk, fQ)
	bu = fJ - fI + ln
	lo = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if bu < lo {
		goto bl
	}
bm:
	fR = x + 28
	lp = *(*int32)(unsafe.Add(a, uint32(fR)))
	if lp <= bu {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x+20))) = s
	*(*int32)(unsafe.Add(a, uint32(fR))) = bu
g:
	fS = x + 44
	if uint32(fS) < uint32(aO) {
		x = fS
		goto bg
	}
	goto be
bh:
	fM = fK
	goto bi
bj:
	fP = fN
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = bu
	goto bm
ax:
	m9 = *(*int64)(unsafe.Add(a, uint32(L)))
	kn = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(L))) = kn
	*(*int64)(unsafe.Add(a, uint32(aQ))) = m9
	lA = *(*int32)(unsafe.Add(a, uint32(L)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = lA
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = f5
	*(*int64)(unsafe.Add(a, uint32(f1))) = kn
	f6 = f4 + 1
	if f6 != 0 {
		L = L - 12
		f4 = f6
		goto aw
	}
	goto ay
aA:
	cR = ao
	cS = t
	cT = bx
	goto z
aB:
	Z = K + t*12
	gg = cM
	gh = cN & -4
	gi = t
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = *(*int32)(unsafe.Add(a, uint32(Z)))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = by
	gj = Z + 12
	lE = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = by
	gk = Z + 24
	lF = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = by
	gl = Z + 36
	lG = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = by
	cO = lG + (lF + (lE + (gg + lD)))
	gm = 4
	gn = gi + gm
	gp = gh - gm
	if gp != 0 {
		Z = Z + 48
		gg = cO
		gh = gp
		gi = gn
		goto bn
	}
	if gf == 0 {
		cP = cO
		cQ = Y
		goto y
	}
	gq = cO
	gr = gn
	goto aC
aF:
	gD = K + bA*12
	lL = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(gD)+8)) = lL
	na = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(gD))) = na
	lM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	cU = bA + 1
	cV = lM
	goto aG
aH:
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cX = lQ
	goto aI
aJ:
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	cY = lW
	goto aK
aL:
	gI = 8
	c0 = l0
	c1 = l1
	c2 = gH
	c3 = gG + 11239136
	c4 = c
	c5 = l0 + 784
	c6 = cm
	c7 = l5
	c8 = cZ
	c9 = c + 1084
	da = gF | gI
	db = c - 4
	dc = c | gI
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[33]))))
	if l7 == 0 {
		bb = c0
		bc = c1
		bd = c4
		be = c3
		cb = c5
		bf = c6
		cc = c7
		bg = c8
		cd = c9
		ce = da
		cf = db
		cg = dc
		goto j
	}
	bB = 0
	y = c0
	aT = c1
	e = c4
	dd = bB
	de = bB
	ap = bB
	aq = bB
	ar = c3
	gJ = c2 + 11233600
	aU = c5
	df = c6
	bC = c7
	dg = c8
	bD = c9
	bE = da
	bF = db
	bG = dc
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = gJ - 1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = gK + 1
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if l8 == 32 {
		gK = dh
		goto bq
	}
	m.StepsLeft = b - 1
	gL = Fn13725(m, dh, y, e+7836, e+7792)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if gM == 0 {
		a3 = dd
		a4 = de
		k = ap
		p = aq
		goto k
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+4)))
	gN = bH & 1
	if gN != 0 {
		goto br
	}
	gO = 2147483647
bs:
	gP = bH & 4
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	as = dd
	at = de
	f = gO
	z = gQ
	gS = gQ
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gR == 0 {
		l = as
		n = at
		o = f
		G = z
		goto c
	}
	m.StepsLeft = b - 1
	ma = Fn13601(m, aT, gR, 1)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ma != 0 {
		l = as
		n = at
		o = f
		G = z
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+84))
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+110)))
	if uint32(mc) < 3 {
		l = as
		n = at
		o = f
		G = z
		goto c
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+108)))
	if gT == 0 {
		goto bu
	}
	md = *(*int32)(unsafe.Add(a, uint32(aV)+120))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+116))
	h = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	gV = h + 12
	gW = 0
	bI = -1
	i = gW
	O = bI
	P = bI
	di = gW
	u = as
	v = at
	au = bI
	dj = bI
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = 1
	Q = P + gX
	A = int32(*(*uint16)(unsafe.Add(a, uint32(md+di<<(uint(gX)%32)))))
	if Q < A {
		goto bw
	}
	ad = i
	g = O
	B = u
	C = v
	D = au
	E = dj
bx:
	hy = di + 1
	if hy != gT {
		i = ad
		O = g
		P = A
		di = hy
		u = B
		v = C
		au = D
		dj = E
		goto bv
	}
	dI = 0
	if g < dI {
		goto by
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h+g<<3)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(g+N))))
	if mf&1 != 0 {
		goto bz
	}
	dJ = -1
bA:
	dK = dJ
	bZ = g
	aW = dJ
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E < bZ {
		goto bC
	}
	ae = D
bD:
	hz = h + ae<<3
	mg = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	hA = mg - ad
	hB = hA >> 31
	hC = hA ^ hB - hB
	if 6 <= uint32(hC) {
		goto bE
	}
bF:
	if aW < 0 {
		goto bG
	}
	hF = aW
bH:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(ae+N))))
	hG = mi & 1
	if hG != 0 {
		goto bI
	}
	dL = aW
bJ:
	if hG != 0 {
		goto bK
	}
	dM = dK
bL:
	if ae != g {
		dK = dM
		bZ = ae
		aW = dL
		goto bB
	}
	hH = dM
	R = g
	hI = dL
bM:
	b0 = g
	aX = hH
	dN = hI
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 < D {
		goto bO
	}
	af = E
bP:
	dO = h + af<<3
	mj = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	hJ = mj - ad
	hK = hJ >> 31
	hL = hJ ^ hK - hK
	if 6 <= uint32(hL) {
		goto bQ
	}
bR:
	if aX < 0 {
		goto bS
	}
	hO = aX
bT:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(af+N))))
	hP = ml & 1
	if hP != 0 {
		goto bU
	}
	dP = aX
bV:
	if hP != 0 {
		goto bW
	}
	dQ = dN
bX:
	if af != g {
		b0 = af
		aX = dP
		dN = dQ
		goto bN
	}
	az = g
	hQ = dP
	hR = dQ
bY:
	if bH&16 == 0 {
		goto l
	}
	hS = *(*int32)(unsafe.Add(a, uint32(y)+44))
	hT = base.I32_div_u_s(hS, int32(25))
	hU = 3
	mm = *(*int32)(unsafe.Add(a, uint32(h+az<<(uint(hU)%32))))
	mn = *(*int32)(unsafe.Add(a, uint32(h+R<<(uint(hU)%32))))
	hV = mm - mn
	hW = hV >> 31
	if base.B2i32(uint32(hT) <= uint32(hV^hW-hW))|base.B2i32(D-E < az-R+2) != 0 {
		goto l
	}
	dR = g
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E < dR {
		goto b0
	}
	aY = D
b1:
	hX = *(*int32)(unsafe.Add(a, uint32(h+aY<<3)))
	if base.B2i32(bY == hX)&base.B2i32(g != aY) != 0 {
		dR = aY
		goto bZ
	}
	if g == aY {
		l = B
		n = C
		o = f
		G = z
		goto c
	}
	dS = 0
	aA = az
	hY = dS
	hZ = az
	h0 = dS
	h1 = dS
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h1 == 0 {
		goto b3
	}
	aB = hY
	aZ = hZ
	b1 = h0
b4:
	if aA < D {
		goto b5
	}
	S = E
b6:
	h2 = 0
	h3 = h + aZ<<3
	a0 = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	h4 = ad - a0
	h5 = h4 >> 31
	if uint32(int32(uint32(hS)>>2)) < uint32(h4^h5-h5) {
		dZ = aB
		d0 = b1
		d1 = h2
		goto m
	}
	h6 = h + S<<3
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	dU = *(*int32)(unsafe.Add(a, uint32(h3)))
	h8 = h7 - dU
	h9 = 31
	ia = h8 >> (uint(h9) % 32)
	ib = h8 ^ ia - ia
	mp = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	ic = mp - a0
	id = ic >> (uint(h9) % 32)
	ie = ic ^ id - id
	ig = ie * 20
	if base.B2i32(uint32(ib) <= uint32(ig))&base.B2i32(6 <= uint32(ie)) != 0 {
		dZ = aB
		d0 = b1
		d1 = h2
		goto m
	}
	if aB < 0 {
		goto b7
	}
	ih = aB
b8:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(S+N))))
	ii = mq & 1
	if ii != 0 {
		goto b9
	}
	dV = aB
ca:
	if ii != 0 {
		goto cb
	}
	dW = b1
cc:
	if base.B2i32(dU < h7)^base.B2i32(hX < bY)|base.B2i32(uint32(ib) < uint32(hT)) != 0 {
		dZ = dV
		d0 = dW
		d1 = 1
		goto m
	}
	dX = S
	a1 = dV
	ij = dW
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dX < D {
		goto ce
	}
	F = E
cf:
	mr = *(*int32)(unsafe.Add(a, uint32(h+F<<3)+4))
	ik = mr - a0
	il = ik >> 31
	if uint32(ik^il-il) < 6 {
		goto C
	}
	ms = *(*int32)(unsafe.Add(a, uint32(dO)))
	im = ms - dU
	in = im >> 31
	if uint32(ig) < uint32(im^in-in) {
		goto C
	}
	if E < F {
		goto cg
	}
	io = D
ch:
	d2 = io
	a2 = a0
	b2 = a1
	d3 = aZ
	b3 = ij
D:
	if 0 <= b2|b3 {
		goto ci
	}
cj:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(d3+N))))
	if mw&1 != 0 {
		goto ck
	}
	if gP != 0 {
		l = B
		n = C
		o = f
		G = z
		goto c
	}
	j = a2
	aC = B
	aD = C
	aE = 1
h:
	if gN != 0 {
		goto cl
	}
	mz = base.B2i32(j < f)
	if j < f {
		goto cm
	}
	ix = z
cn:
	if j < f {
		goto co
	}
	iy = f
cp:
	l = aC
	n = aD
	o = iy
	G = ix
c:
	iz = gS + 1
	if iz != gM {
		as = l
		at = n
		f = o
		z = G
		gS = iz
		goto bt
	}
	if uint32(o-2147483647) < 2 {
		a3 = l
		a4 = n
		k = ap
		p = aq
		goto k
	}
	if G&255 != 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(e+1088+aq<<2))) = o
	a3 = l
	a4 = n
	k = ap
	p = aq + 1
k:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if mA != 0 {
		dd = a3
		de = a4
		ap = k
		aq = p
		gJ = gL
		goto bp
	}
	if k|p == 0 {
		bb = y
		bc = aT
		bd = e
		be = ar
		cb = aU
		bf = df
		cc = bC
		bg = dg
		cd = bD
		ce = bE
		cf = bF
		cg = bG
		goto j
	}
	if uint32(k) < 2 {
		goto n
	}
	iA = 1
	if k != 2 {
		goto cr
	}
	d9 = iA
cs:
	a6 = bF + d9<<2
	iS = d9
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = a6 + 4
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if iV <= iU {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iU
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV
	iW = iS - 1
	if iW != 0 {
		a6 = a6 - 4
		iS = iW
		goto ct
	}
n:
	if 2 <= uint32(p) {
		goto cu
	}
	jm = *(*int32)(unsafe.Add(a, uint32(y)+780))
	*(*int32)(unsafe.Add(a, uint32(y)+780)) = jm + 1
	a9 = aU + jm*36
	if p == 0 {
		goto cv
	}
	if k != 0 {
		T = a9
		goto E
	}
	b8 = a9
cw:
	jo = *(*int32)(unsafe.Add(a, uint32(e+1088+p<<1&-4)))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = jo
	*(*int32)(unsafe.Add(a, uint32(b8))) = jo
	eh = b8
F:
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+4)))
	aF = eh
	ba = mB
G:
	*(*int32)(unsafe.Add(a, uint32(aF)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = a3
	js = ba<<1&14 | ba&96
	*(*int32)(unsafe.Add(a, uint32(aF)+32)) = js
	if ba&8 == 0 {
		bb = y
		bc = aT
		bd = e
		be = ar
		cb = aU
		bf = df
		cc = bC
		bg = dg
		cd = bD
		ce = bE
		cf = bF
		cg = bG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+32)) = js | 16
	bb = y
	bc = aT
	bd = e
	be = ar
	cb = aU
	bf = df
	cc = bC
	bg = dg
	cd = bD
	ce = bE
	cf = bF
	cg = bG
j:
	jt = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if jt != 5531 {
		c0 = bb
		c1 = bc
		c2 = jt
		c3 = be + 8
		c4 = bd
		c5 = cb
		c6 = bf
		c7 = cc
		c8 = bg
		c9 = cd
		da = ce
		db = cf
		dc = cg
		goto bo
	}
	H = bb
	ei = bc
	d = bd
	ej = bf
	ju = bg
	goto aM
br:
	gO = -2147483648
	goto bs
bu:
	gU = 0
	j = gU
	aC = as
	aD = at
	aE = gU
	goto h
bw:
	if bH&3 != 0 {
		goto cx
	}
	if (A-P)&1 == 0 {
		goto cy
	}
	hf = 0
	ab = *(*int32)(unsafe.Add(a, uint32(h+Q<<3)+4))
	if base.B2i32(O < hf)|base.B2i32(ab < i) == hf {
		goto cz
	}
	if v < ab {
		goto cA
	}
	hh = ab
cB:
	hi = ab
	hj = ab
	hk = Q
	hl = u
	hm = hh
cC:
	hn = hi
	ho = hj
	dw = hk
	dx = hl
	dy = hm
	dz = P + 2
cD:
	if P == A-1 {
		bV = hn
		ac = dw
		bW = dx
		bX = dy
		goto o
	}
	dA = ho
	dB = dw
	bP = dz
	bQ = dx
	bR = gV + dz<<3
	bS = dy
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bR-8)))
	hp = 0
	if base.B2i32(dA <= ax)&base.B2i32(hp <= dB) == hp {
		goto cF
	}
	if ax < bQ {
		goto cG
	}
	hr = ax
cH:
	dC = dB
	dD = dA
	bT = hr
	bU = bS
cI:
	hs = 0
	ay = *(*int32)(unsafe.Add(a, uint32(bR)))
	if base.B2i32(dC < hs)|base.B2i32(ay < dD) == hs {
		goto cJ
	}
	if bU < ay {
		goto cK
	}
	hu = ay
cL:
	dE = ay
	dF = bP + 1
	dG = bT
	dH = hu
cM:
	hv = bP + 2
	if A+1 != hv {
		dA = dE
		dB = dF
		bP = hv
		bQ = dG
		bR = bR + 16
		bS = dH
		goto cE
	}
	bV = dE
	ac = dF
	bW = dG
	bX = dH
o:
	me = base.B2i32(au < ac)
	if au < ac {
		goto cN
	}
	hw = dj
cO:
	if au < ac {
		goto cP
	}
	hx = au
cQ:
	ad = bV
	g = ac
	B = bW
	C = bX
	D = hx
	E = hw
	goto bx
cx:
	if (A-P)&1 == 0 {
		goto cR
	}
	gY = 0
	aa = *(*int32)(unsafe.Add(a, uint32(h+Q<<3)+4))
	if base.B2i32(O < gY)|base.B2i32(i < aa) == gY {
		goto cS
	}
	if aa < u {
		goto cT
	}
	g0 = aa
cU:
	g1 = aa
	g2 = aa
	g3 = Q
	g4 = g0
	g5 = v
cV:
	g6 = g1
	g7 = g2
	dk = g3
	dl = g4
	dm = g5
	dn = P + 2
cW:
	if P == A-1 {
		bV = g6
		ac = dk
		bW = dl
		bX = dm
		goto o
	}
	do = g7
	dp = dk
	bJ = dn
	bK = dl
	bL = gV + dn<<3
	bM = dm
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(bL-8)))
	g8 = 0
	if base.B2i32(av <= do)&base.B2i32(g8 <= dp) == g8 {
		goto cY
	}
	if bM < av {
		goto cZ
	}
	ha = av
c0:
	dq = dp
	dr = do
	bN = bK
	bO = ha
c1:
	hb = 0
	aw = *(*int32)(unsafe.Add(a, uint32(bL)))
	if base.B2i32(dq < hb)|base.B2i32(dr < aw) == hb {
		goto c2
	}
	if aw < bN {
		goto c3
	}
	hd = aw
c4:
	ds = aw
	dt = bJ + 1
	du = hd
	dv = bO
c5:
	he = bJ + 2
	if A+1 != he {
		do = ds
		dp = dt
		bJ = he
		bK = du
		bL = bL + 16
		bM = dv
		goto cX
	}
	bV = ds
	ac = dt
	bW = du
	bX = dv
	goto o
cR:
	g6 = i
	g7 = i
	dk = O
	dl = u
	dm = v
	dn = Q
	goto cW
cS:
	if v < aa {
		goto c6
	}
	gZ = aa
c7:
	g1 = i
	g2 = i
	g3 = O
	g4 = u
	g5 = gZ
	goto cV
c6:
	gZ = v
	goto c7
cT:
	g0 = u
	goto cU
cY:
	if av < bK {
		goto c8
	}
	g9 = av
c9:
	dq = bJ
	dr = av
	bN = g9
	bO = bM
	goto c1
c8:
	g9 = bK
	goto c9
cZ:
	ha = bM
	goto c0
c2:
	if bO < aw {
		goto da
	}
	hc = aw
db:
	ds = dr
	dt = dq
	du = bN
	dv = hc
	goto c5
da:
	hc = bO
	goto db
c3:
	hd = bN
	goto c4
cy:
	hn = i
	ho = i
	dw = O
	dx = u
	dy = v
	dz = Q
	goto cD
cz:
	if ab < u {
		goto dc
	}
	hg = ab
dd:
	hi = i
	hj = i
	hk = O
	hl = hg
	hm = v
	goto cC
dc:
	hg = u
	goto dd
cA:
	hh = v
	goto cB
cF:
	if bS < ax {
		goto de
	}
	hq = ax
df:
	dC = bP
	dD = ax
	bT = bQ
	bU = hq
	goto cI
de:
	hq = bS
	goto df
cG:
	hr = bQ
	goto cH
cJ:
	if ay < bT {
		goto dg
	}
	ht = ay
dh:
	dE = dD
	dF = dC
	dG = ht
	dH = bU
	goto cM
dg:
	ht = bT
	goto dh
cK:
	hu = bU
	goto cL
cN:
	hw = Q
	goto cO
cP:
	hx = A
	goto cQ
by:
	j = ad
	aC = B
	aD = C
	aE = dI
	goto h
bz:
	dJ = g
	goto bA
bC:
	ae = bZ - 1
	goto bD
bE:
	mh = *(*int32)(unsafe.Add(a, uint32(hz)))
	hD = mh - bY
	hE = hD >> 31
	if uint32(hD^hE-hE) <= uint32(hC*20) {
		hH = dK
		R = bZ
		hI = aW
		goto bM
	}
	goto bF
bG:
	hF = ae
	goto bH
bI:
	dL = hF
	goto bJ
bK:
	dM = ae
	goto bL
bO:
	af = b0 + 1
	goto bP
bQ:
	mk = *(*int32)(unsafe.Add(a, uint32(dO)))
	hM = mk - bY
	hN = hM >> 31
	if uint32(hM^hN-hN) <= uint32(hL*20) {
		az = b0
		hQ = aX
		hR = dN
		goto bY
	}
	goto bR
bS:
	hO = af
	goto bT
bU:
	dP = hO
	goto bV
bW:
	dQ = af
	goto bX
l:
	d2 = az
	a2 = ad
	b2 = hQ
	d3 = R
	b3 = hR
	goto D
b0:
	aY = dR - 1
	goto b1
b3:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(aA+N))))
	if mo&1 != 0 {
		goto di
	}
	dT = -1
dj:
	aB = dT
	aZ = aA
	b1 = dT
	goto b4
di:
	dT = aA
	goto dj
b5:
	S = aA + 1
	goto b6
m:
	if S != R {
		aA = S
		hY = dZ
		hZ = aZ
		h0 = d0
		h1 = d1
		goto b2
	}
	goto l
b7:
	ih = S
	goto b8
b9:
	dV = ih
	goto ca
cb:
	dW = S
	goto cc
dk:
	d2 = R
	a2 = a0
	b2 = dY
	d3 = aZ
	b3 = R
	goto D
C:
	if a1 < 0 {
		goto dl
	}
	ip = a1
dm:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(F+N))))
	if mt&1 != 0 {
		goto dn
	}
	dY = a1
do:
	if F != R {
		dX = F
		a1 = dY
		ij = F
		goto cd
	}
	goto dk
ce:
	F = dX + 1
	goto cf
cg:
	io = F - 1
	goto ch
dl:
	ip = F
	goto dm
dn:
	dY = ip
	goto do
ci:
	iq = 3
	mu = *(*int32)(unsafe.Add(a, uint32(h+b3<<(uint(iq)%32))))
	mv = *(*int32)(unsafe.Add(a, uint32(h+b2<<(uint(iq)%32))))
	ir = mu - mv
	is = ir >> 31
	if uint32(bC) < uint32(ir^is-is) {
		j = a2
		aC = B
		aD = C
		aE = dI
		goto h
	}
	goto cj
ck:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(d2+N))))
	it = mx & 1
	iu = 0
	if it|base.B2i32(gP == iu) != 0 {
		j = a2
		aC = B
		aD = C
		aE = base.B2i32(it == iu)
		goto h
	}
	l = B
	n = C
	o = f
	G = z
	goto c
cl:
	my = base.B2i32(f < j)
	if f < j {
		goto dp
	}
	iv = z
dq:
	if f < j {
		goto dr
	}
	iw = f
ds:
	l = aC
	n = aD
	o = iw
	G = iv
	goto c
dp:
	iv = aE
	goto dq
dr:
	iw = j
	goto ds
cm:
	ix = aE
	goto cn
co:
	iy = j
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(e+ap<<2))) = o
	a3 = l
	a4 = n
	k = ap + 1
	p = aq
	goto k
cr:
	iB = 1
	iC = k - iB
	iD = -2
	d4 = iD
	d5 = bG
	d6 = -1
	iE = iA
	d7 = e
	iF = 0
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = d7
	iG = d6
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = a5 + 4
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if iI < iJ {
		goto dv
	}
dw:
	b4 = d5
	iL = d4
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b4)))
	d8 = b4 - 4
	iN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if iM < iN {
		goto dy
	}
dz:
	iP = 8
	b5 = 2
	iQ = iE + b5
	iR = iF + b5
	if iR != iC&iD {
		d4 = d4 - b5
		d5 = d5 + iP
		d6 = d6 - b5
		iE = iQ
		d7 = d7 + iP
		iF = iR
		goto dt
	}
	if iC&iB == 0 {
		goto n
	}
	d9 = iQ
	goto cs
dv:
	*(*int32)(unsafe.Add(a, uint32(a5))) = iI
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ
	iK = iG + 1
	if iK != 0 {
		a5 = a5 - 4
		iG = iK
		goto du
	}
	goto dw
dy:
	*(*int32)(unsafe.Add(a, uint32(d8))) = iM
	*(*int32)(unsafe.Add(a, uint32(b4))) = iN
	iO = iL + 1
	if iO != 0 {
		b4 = d8
		iL = iO
		goto dx
	}
	goto dz
E:
	jp = 1
	jq = -4
	b9 = *(*int32)(unsafe.Add(a, uint32(e+1088+p<<(uint(jp)%32)&jq)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e+k<<(uint(jp)%32)&jq)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ca
	if b9 == ca {
		eh = T
		goto F
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+4)))
	if base.B2i32(eg&3 != 0)^base.B2i32(ca <= b9) != 0 {
		aF = T
		ba = eg
		goto G
	}
	jr = base.I32_div_s(b9+ca, int32(2))
	*(*int32)(unsafe.Add(a, uint32(T))) = jr
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = jr
	aF = T
	ba = eg
	goto G
cu:
	iX = 1
	if p != 2 {
		goto dA
	}
	ef = iX
dB:
	a8 = bD + ef<<2
	jf = ef
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = a8 + 4
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ji <= jh {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = jh
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji
	jj = jf - 1
	if jj != 0 {
		a8 = a8 - 4
		jf = jj
		goto dC
	}
H:
	jk = *(*int32)(unsafe.Add(a, uint32(y)+780))
	*(*int32)(unsafe.Add(a, uint32(y)+780)) = jk + 1
	jl = aU + jk*36
	if k == 0 {
		b8 = jl
		goto cw
	}
	T = jl
	goto E
dA:
	iY = 1
	iZ = p - iY
	i0 = -2
	ea = i0
	eb = bE
	ec = -1
	i1 = iX
	ed = e + 1088
	i2 = 0
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = ed
	i3 = ec
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = a7 + 4
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if i5 < i6 {
		goto dF
	}
dG:
	b6 = eb
	i8 = ea
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ee = b6 - 4
	ja = *(*int32)(unsafe.Add(a, uint32(ee)))
	if i9 < ja {
		goto dI
	}
dJ:
	jc = 8
	b7 = 2
	jd = i1 + b7
	je = i2 + b7
	if je != iZ&i0 {
		ea = ea - b7
		eb = eb + jc
		ec = ec - b7
		i1 = jd
		ed = ed + jc
		i2 = je
		goto dD
	}
	if iZ&iY == 0 {
		goto H
	}
	ef = jd
	goto dB
dF:
	*(*int32)(unsafe.Add(a, uint32(a7))) = i5
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6
	i7 = i3 + 1
	if i7 != 0 {
		a7 = a7 - 4
		i3 = i7
		goto dE
	}
	goto dG
dI:
	*(*int32)(unsafe.Add(a, uint32(ee))) = i9
	*(*int32)(unsafe.Add(a, uint32(b6))) = ja
	jb = i8 + 1
	if jb != 0 {
		b6 = ee
		i8 = jb
		goto dH
	}
	goto dJ
cv:
	jn = *(*int32)(unsafe.Add(a, uint32(e+k<<1&-4)))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = jn
	*(*int32)(unsafe.Add(a, uint32(a9))) = jn
	eh = a9
	goto F
aN:
	aG = H + 892
	aH = d + 7792
	jx = jw
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aH+12))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = aG - 36
	jy = 4
	*(*int32)(unsafe.Add(a, uint32(aH+jy))) = aG - 72
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG - 108
	ek = jx + jy
	if ag&-4 != ek {
		aG = aG + 144
		aH = aH + 16
		jx = ek
		goto dK
	}
	if jv == 0 {
		goto aQ
	}
	el = ek
	goto aO
aR:
	eo = -1
	jB = 1
	ep = d + 7792
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = ep
	jC = eo
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = bh + 4
	eq = *(*int32)(unsafe.Add(a, uint32(jD)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+32)))
	if mC&6 != 0 {
		goto dN
	}
	jE = 12
dO:
	mD = *(*int32)(unsafe.Add(a, uint32(eq+jE)))
	er = *(*int32)(unsafe.Add(a, uint32(bh)))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(er)+32)))
	if mE&6 != 0 {
		goto dP
	}
	jF = 12
dQ:
	mF = *(*int32)(unsafe.Add(a, uint32(er+jF)))
	if mD < mF {
		goto dR
	}
dS:
	jH = 1
	jI = jB + jH
	if jI != ag {
		eo = eo - jH
		jB = jI
		ep = ep + 4
		goto dL
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	mG = *(*int32)(unsafe.Add(a, uint32(jJ)+32))
	es = d + 7792 | 4
	jK = ag - 1
	jL = jJ
	jM = mG
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jM&6 != 0 {
		goto dU
	}
	jN = 0
dV:
	jO = jL + jN
	mH = *(*int32)(unsafe.Add(a, uint32(jO)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	jP = *(*int32)(unsafe.Add(a, uint32(et)+32))
	if jP&6 != 0 {
		goto dW
	}
	jQ = 0
dX:
	jR = *(*int32)(unsafe.Add(a, uint32(et+jQ)))
	if jR < mH {
		goto dY
	}
dZ:
	jS = jK - 1
	if jS != 0 {
		es = es + 4
		jK = jS
		jL = et
		jM = jP
		goto dT
	}
	goto aS
dN:
	jE = 0
	goto dO
dP:
	jF = 0
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(bh))) = eq
	*(*int32)(unsafe.Add(a, uint32(jD))) = er
	jG = jC + 1
	if jG != 0 {
		bh = bh - 4
		jC = jG
		goto dM
	}
	goto dS
dU:
	jN = 12
	goto dV
dW:
	jQ = 12
	goto dX
dY:
	*(*int32)(unsafe.Add(a, uint32(jO))) = jR
	goto dZ
d0:
	jY = 1
	goto aV
e:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(jU))))
	if mO != 0 {
		jT = jU
		ch = ci
		bi = cj
		goto aT
	}
	goto d0
aU:
	ci = jW
	cj = jX
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(aI)+92)) = j1
	goto O
L:
	mV = *(*int32)(unsafe.Add(a, uint32(U)+40))
	m.StepsLeft = b - 1
	j7 = Fn13618(m, j6, j5, mV, bj)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+1088)) = j7
	if j7 != 0 {
		goto d
	}
	goto M
P:
	m.StepsLeft = b - 1
	Fn13617(m, j9, bj)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(U)+40))
	ka = mZ
	goto Q
T:
	bk = kc
	ke = kd
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if m1&8191 == ew {
		goto d2
	}
d3:
	kf = bk + 2
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(kf))))
	if m3&8191 == ew {
		goto d4
	}
d5:
	ex = ke + 2
	if ck&-2 != ex {
		bk = bk + 4
		ke = ex
		goto d1
	}
	if ck&1 == 0 {
		goto i
	}
	kg = ex
	goto U
d2:
	m2 = 66
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(m2)
	goto d3
d4:
	m4 = 66
	*(*uint16)(unsafe.Add(a, uint32(kf))) = uint16(m4)
	goto d5
}
func Fn16407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, eb, f, am, bp, an, bq, ao, ap, aq, P, br, ar, as, bs, at int32
	var bt, bu, bv, E, Q, s, ec, ed, bw, ee, ef, eg, R, eh, ei, ej int32
	var ek, el, au, em, en, eo, av, ep, eq, bx, er, d, es, by, bz, i int32
	var aw, et, F, eu, ax, bA, h, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, bB, eJ, bC, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, bD, bE, l, bF int32
	var bG, ay, bH, bI, az, aA, aB, S, bJ, aC, aD, e4, aE, e5, aF, bK int32
	var bL, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, bM, bN, fr, bO, G, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, bP, fE, fF, fG, T, fH, fI, fJ, fK int32
	var fL, aG, fM, fN, fO, aH, fP, fQ, bQ, fR, fS, e, U, bR, aI, V int32
	var bS, fT, fU, aJ, W, fV, fW, bT, fX, fY, bU, t, fZ, f0, f1, bV int32
	var f2, aK, f3, f4, aL, aM, f5, aN, f6, bW, bX, f7, bY, bZ, f8, b0 int32
	var f9, b1, b2, ga, b3, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, b4 int32
	var b5, aO, aP, aQ, b6, b7, b8, b9, ca, cb, j, cc, n, cd, aR, ce int32
	var H, aS, gl, cf, cg, aT, ch, c, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, ci, cj, gy, ck, cl, cm, aU, cn, co, cp, cq, X, gz int32
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, aV, aW, o, gK, gL, gM int32
	var gN, gO, cr, gP, Y, gQ, gR, aX, gS, cs, gT, y, ct, cu, cv, gU int32
	var I, gV, cw, gW, gX, gY, aY, z, gZ, g0, Z, aZ, cx, cy, cz, g1 int32
	var cA, aa, cB, g2, g3, cC, cD, g4, cE, a0, cF, cG, cH, cI, cJ, g5 int32
	var g6, ab, g7, cK, cL, a1, cM, cN, cO, g8, g9, ha, cP, cQ, hb, cR int32
	var hc, hd, he, hf, cS, hg, cT, a2, hh, cU, cV, u, cW, cX, cY, p int32
	var hi, hj, hk, hl, hm, cZ, hn, ac, ho, hp, a3, hq, c0, hr, A, c1 int32
	var hs, J, ht, c2, hu, hv, hw, a4, B, hx, hy, ad, a5, c3, c4, c5 int32
	var hz, c6, ae, c7, hA, hB, c8, c9, hC, da, a6, db, dc, a7, a8, a9 int32
	var ba, hD, bb, bc, dd, de, af, df, hE, g, dg, hF, dh, di, hG, bd int32
	var hH, be, bf, dj, hI, hJ, hK, q, hL, hM, hN, hO, hP, hQ, dk, hR int32
	var hS, dl, hT, hU, dm, bg, hV, hW, dn, hX, do, hY, hZ, dp, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, bh, dq, dr, ds, dt, du, iq, ir, is int32
	var dv, dw, it, iu, iv, iw, dx, ix, dy, bi, iy, dz, dA, ag, dB, iz int32
	var dC, dD, dE, dF, dG, iA, bj, iB, K, dH, dI, iC, iD, iE, iF, bk int32
	var iG, iH, iI, iJ, iK, ah, dJ, dK, ai, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, dL, iT, iU, iV, iW, aj, dM, iX, iY, iZ, i0, i1, L, dN, i2 int32
	var dO, bl, bm, i3, C, dP, dQ, i4, N, O, i5, dR, dS, dT, dU, dV int32
	var v, bn, i6, i7, i8, ak, i9, ja, jb, jc, jd, je, bo, jf, dW, dX int32
	var jg, jh, ji, r, dY, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt int32
	var al, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, k int32
	var dZ, d0, d1, d2, D, d3, d4, d5, d6, d7, w, d8, d9, ea, jE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = en, eB, eD, eO, eQ, eY, e0, fb, fd, fl, fn, fw, fy, fN, gf, gh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gs, gu, gD, gF, gW, hu, hJ, hN, hP, hR, h3, h9, ib, ik, im, iD
	_, _, _, _, _, _ = i0, jh, jo, jq, jy, jA
	x = 0
	eb = m.G0
	f = eb - 128
	m.G0 = f
	am = 2
	if l1 == x {
		goto W
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if base.B2i32(an == 0)|base.B2i32(an != bq) != 0 {
		ar = an
		as = bq
		goto t
	}
	ao = l1 + 1
	ap = 8852540
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if P == 0 {
		ar = P
		as = aq
		goto t
	}
	br = 1
	if P == aq {
		ao = ao + br
		ap = ap + br
		goto X
	}
	ar = P
	as = aq
t:
	bs = ar - as
	at = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bu = base.B2i32(bs != at) | base.B2i32(bt == at)
	if bs == at {
		goto Y
	}
	if bt == 0 {
		E = bu
		Q = am
		s = 1
		goto e
	}
	bv = l5 & 128
	E = 0
	Q = int32(uint32(bv) >> 6)
	s = int32(uint32(bv) >> 7)
e:
	ec = *(*int32)(unsafe.Add(a, _consts[35]))
	if ec != 0 {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	bx = m.T0[eq].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if bx != 0 {
		d = bx
		goto f
	}
	k = 7
b:
	m.G0 = f + 128
	m.StepsLeft = b
	return k
W:
	bp = 1
	E = bp
	Q = am
	s = bp
	goto e
Y:
	E = bu
	Q = am
	s = 1
	goto e
f:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(es)
	by = 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = by
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d
	if (E|s)&by != 0 {
		goto aa
	}
	bz = l5
ab:
	if int32(uint32(l5&256)>>8) != 0 {
		goto ac
	}
	i = l5
ad:
	aw = 0
	if E|s&base.B2i32(i&64 == aw)|base.B2i32(i&131072 == aw) == aw {
		goto ae
	}
af:
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	fC = *(*int32)(unsafe.Add(a, _consts[35]))
	if fC != 0 {
		goto ag
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	bQ = m.T0[fQ].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if bQ != 0 {
		e = bQ
		goto g
	}
	al = 7
h:
	ju = *(*int32)(unsafe.Add(a, _consts[35]))
	if ju != 0 {
		goto ah
	}
ai:
	jC = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[jC].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	k = al
	goto b
Z:
	ed = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	bw = m.T0[ed].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(ef) <= 47 {
		goto aj
	}
ak:
	dZ = *(*int64)(unsafe.Add(a, _consts[40]))
	if dZ <= 0 {
		goto u
	}
	d0 = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	d1 = base.I64_extend_i32_s(bw)
	if dZ-d1 <= d0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
u:
	eg = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	R = m.T0[eg].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if R == 0 {
		goto am
	}
	ei = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	ej = m.T0[ei].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, _consts[41]))
	au = ej + el
	*(*int32)(unsafe.Add(a, _consts[41])) = au
	em = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(em) < uint32(au) {
		goto an
	}
ao:
	en = 13710288
	eo = *(*int32)(unsafe.Add(a, _consts[45]))
	av = eo + 1
	*(*int32)(unsafe.Add(a, _consts[45])) = av
	ep = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(av) <= uint32(ep) {
		d = R
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = av
	d = R
	goto f
a:
	m.StepsLeft = b
	return 0
aj:
	*(*int32)(unsafe.Add(a, _consts[39])) = 48
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	d2 = *(*int64)(unsafe.Add(a, _consts[47]))
	if base.B2i32(d2 == 0)|base.B2i32(d0 < d2-d1) != 0 {
		goto u
	}
	k = 7
	goto b
am:
	k = 7
	goto b
an:
	*(*int32)(unsafe.Add(a, _consts[44])) = au
	goto ao
c:
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if dY != 0 {
		goto ap
	}
aq:
	jk = *(*int32)(unsafe.Add(a, _consts[35]))
	if jk != 0 {
		goto ar
	}
as:
	js = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[js].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	al = r
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	if i7 == 0 {
		goto at
	}
au:
	bo = 0
	jf = *(*int32)(unsafe.Add(a, uint32(v)))
	dW = *(*int32)(unsafe.Add(a, uint32(jf)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if dX == bo {
		k = bo
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dX)+40))
	m.StepsLeft = b - 1
	jh = m.T0[jg].(func(*base.Module, int32, int32, int32) int32)(m, dW, 30, v+4)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	k = bo
	goto b
v:
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if dN <= 0 {
		v = L
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dO = dN
	bl = i2 + 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm == 0 {
		goto w
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+9)))
	if i3 == 0 {
		goto w
	}
	C = bm
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if dP != 0 {
		C = dP
		goto aw
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(dQ) < uint32(i4) {
		goto ax
	}
	N = C
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if O == 0 {
		goto az
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(i5) < uint32(dQ) {
		N = O
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	dR = O
	dS = 28
	dT = d
	dU = N
aA:
	*(*int32)(unsafe.Add(a, uint32(d+dS))) = dU
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(dR)+28)) = dT
	v = L
	goto d
g:
	U = 0
	base.MemoryFill(m, e, U, int32(92))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 4096
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = l4 | Q
	V = aI & 2
	if V != 0 {
		goto aB
	}
	if l1 == 0 {
		goto aC
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fX == 0 {
		goto aD
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = fY + 1
	m.StepsLeft = b - 1
	t = Fn16244(m, base.I64_extend_i32_s(bU)<<1)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if t == 0 {
		goto aE
	}
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(f0)
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	bV = m.T0[f1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, bU, t)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if bV == 512 {
		goto aF
	}
	aK = bV
aG:
	m.StepsLeft = b - 1
	f3 = Fn18585(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f4 = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	aL = l1 + f4&1073741823
	aM = aL + 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if f5 != 0 {
		goto aH
	}
	b0 = aL
aI:
	if aK == 0 {
		goto aJ
	}
	b3 = aK
aK:
	gb = *(*int32)(unsafe.Add(a, _consts[35]))
	if gb != 0 {
		goto aL
	}
aM:
	gj = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[gj].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	r = b3
	goto c
aN:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if fS == 0 {
		v = G
		goto d
	}
	L = G
	goto v
aa:
	bz = l5&-769 | 512
	goto ab
ac:
	i = bz
	goto ad
ae:
	if l1 != 0 {
		goto aO
	}
	F = 1
aP:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = eu + 1
	if F < ax {
		goto aQ
	}
	bA = F
aR:
	m.StepsLeft = b - 1
	h = Fn16244(m, base.I64_extend_i32_u(bA))
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ew)
	if h == 0 {
		goto aS
	}
	if s != 0 {
		goto aT
	}
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(eH)
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	bB = m.T0[eI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, ax, h)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bC = 512
	if bB|bC == bC {
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, _consts[35]))
	if eK != 0 {
		goto aU
	}
aV:
	eS = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[eS].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, _consts[35]))
	if eU != 0 {
		goto aW
	}
aX:
	e2 = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[e2].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	k = bB
	goto b
aO:
	m.StepsLeft = b - 1
	et = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	F = et&1073741823 + 1
	goto aP
aQ:
	bA = ax
	goto aR
aS:
	ex = *(*int32)(unsafe.Add(a, _consts[35]))
	if ex != 0 {
		goto aY
	}
aZ:
	eF = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[eF].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	k = 7
	goto b
aY:
	ey = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	ez = m.T0[ey].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = 13710252
	eC = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = eC - ez
	eD = 13710288
	eE = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = eE - 1
	goto aZ
i:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[48]))
	if bE == bD {
		G = bD
		goto x
	}
	l = bE
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+184))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if base.B2i32(ay == 0)|base.B2i32(ay != bH) != 0 {
		aC = ay
		aD = bH
		goto y
	}
	bI = 1
	az = h + bI
	aA = bG + bI
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if S == 0 {
		aC = S
		aD = aB
		goto y
	}
	bJ = 1
	if S == aB {
		az = az + bJ
		aA = aA + bJ
		goto a1
	}
	aC = S
	aD = aB
y:
	if aC-aD != 0 {
		goto z
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if e4 != l0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 < aE {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	fr = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = fr + 1
	G = l
x:
	fs = *(*int32)(unsafe.Add(a, _consts[35]))
	if fs != 0 {
		goto a4
	}
a5:
	fA = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[fA].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if G != 0 {
		goto aN
	}
	goto af
aT:
	if F == 0 {
		goto i
	}
	base.MemoryCopy(m, h, l1, F)
	goto i
aU:
	eL = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	eM = m.T0[eL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = 13710252
	eP = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = eP - eM
	eQ = 13710288
	eR = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = eR - 1
	goto aV
aW:
	eV = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	eW = m.T0[eV].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = 13710252
	eZ = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = eZ - eW
	e0 = 13710288
	e1 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = e1 - 1
	goto aX
a6:
	G = 0
	goto x
z:
	bO = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bO != 0 {
		l = bO
		goto a0
	}
	goto a6
a2:
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aF = e5 + aE<<4 - 12
	bK = aE + 1
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bL == 0 {
		goto A
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if e6 != l {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e7 != 0 {
		goto a8
	}
a9:
	ff = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[ff].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, _consts[35]))
	if fh != 0 {
		goto ba
	}
bb:
	fp = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[fp].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	k = 19
	goto b
A:
	bM = 1
	bN = bK - bM
	if uint32(bM) < uint32(bN) {
		aF = aF - 16
		bK = bN
		goto a7
	}
	goto a3
a8:
	e8 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = 13710252
	fc = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = fc - e9
	fd = 13710288
	fe = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = fe - 1
	goto a9
ba:
	fi = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	fj = m.T0[fi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = 13710252
	fm = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = fm - fj
	fn = 13710288
	fo = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = fo - 1
	goto bb
a4:
	ft = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	fu = m.T0[ft].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	fw = 13710252
	fx = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = fx - fu
	fy = 13710288
	fz = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = fz - 1
	goto a5
ag:
	fD = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	bP = m.T0[fD].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(fF) <= 91 {
		goto bc
	}
bd:
	d3 = *(*int64)(unsafe.Add(a, _consts[40]))
	if d3 <= 0 {
		goto B
	}
	d4 = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	d5 = base.I64_extend_i32_s(bP)
	if d3-d5 <= d4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
B:
	fG = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	T = m.T0[fG].(func(*base.Module, int32) int32)(m, bP)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if T == 0 {
		goto bf
	}
	fI = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	fJ = m.T0[fI].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, _consts[41]))
	aG = fJ + fL
	*(*int32)(unsafe.Add(a, _consts[41])) = aG
	fM = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(fM) < uint32(aG) {
		goto bg
	}
bh:
	fN = 13710288
	fO = *(*int32)(unsafe.Add(a, _consts[45]))
	aH = fO + 1
	*(*int32)(unsafe.Add(a, _consts[45])) = aH
	fP = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(aH) <= uint32(fP) {
		e = T
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = aH
	e = T
	goto g
bc:
	*(*int32)(unsafe.Add(a, _consts[39])) = 92
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	d6 = *(*int64)(unsafe.Add(a, _consts[47]))
	if base.B2i32(d6 == 0)|base.B2i32(d4 < d6-d5) != 0 {
		goto B
	}
	al = 7
	goto h
bf:
	al = 7
	goto h
bg:
	*(*int32)(unsafe.Add(a, _consts[44])) = aG
	goto bh
C:
	aS = 7
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cf = 64
	if bR <= cf {
		goto bi
	}
	cg = bR
bj:
	aT = (cg + 7) & 2147483640
	ch = 1
	d7 = base.I64_extend_i32_u((gl+aS)&-8+288) + (base.I64_extend_i32_s(H) + (base.I64_extend_i32_u(aT<<(uint(ch)%32)) + base.I64_extend_i32_u(n<<(uint(ch)%32)))) + 21
	m.StepsLeft = b - 1
	c = Fn16244(m, d7)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if c == 0 {
		goto bk
	}
	ci = base.I32_wrap_i64(d7)
	if ci != 0 {
		goto bl
	}
bm:
	cj = c + 288
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = c + 232
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = cj + (gy+7)&-8
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ck
	cl = ck + aT
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cl
	cm = cl + aT
	*(*int32)(unsafe.Add(a, uint32(cm))) = c
	aU = cm + 8
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aU
	if n != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 0
D:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	if cd != 0 {
		goto E
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if gJ == 0 {
		goto E
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if base.B2i32(aW == aV)|0 != 0 {
		goto j
	}
	o = aW + 1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(o-2))))
	if gK != 0 {
		goto k
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(o-3))))
	if gL != 0 {
		goto k
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if gM != 0 {
		goto k
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(o-5))))
	if gN == 0 {
		goto bp
	}
k:
	o = o - 1
	goto bo
F:
	j = b7
	cc = b8
	n = b9
	cd = ca
	aR = x
	ce = cb
	H = 1
	goto C
l:
	b6 = 0
	b7 = b6
	b8 = aO
	b9 = b6
	ca = aP
	cb = aQ
	goto F
aB:
	if l1 == 0 {
		goto bq
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fT == 0 {
		goto br
	}
	m.StepsLeft = b - 1
	fU = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	aJ = fU + 1
	m.StepsLeft = b - 1
	W = Fn16244(m, base.I64_extend_i32_u(aJ))
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if W == 0 {
		goto bs
	}
	if aJ != 0 {
		goto bt
	}
bu:
	m.StepsLeft = b - 1
	fW = Fn18585(m, W)
	a = m.M
	b = m.StepsLeft
	bT = 1
	b7 = W
	b8 = 0
	b9 = fW & 1073741823
	ca = bT
	cb = bT
	goto F
bq:
	bS = 1
	aO = U
	aP = bS
	aQ = bS
	goto l
br:
	aO = l1
	aP = x
	aQ = 1
	goto l
bs:
	r = 7
	goto c
bt:
	base.MemoryCopy(m, W, l1, aJ)
	goto bu
G:
	aO = b4
	aP = b5
	aQ = 0
	goto l
aC:
	b4 = U
	b5 = 1
	goto G
aD:
	b4 = l1
	b5 = x
	goto G
aE:
	r = 7
	goto c
aF:
	aK = i << 7 >> 31 & 1550
	goto aG
aH:
	aN = aM
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	f6 = Fn18585(m, aN)
	a = m.M
	b = m.StepsLeft
	bW = 1
	bX = f6 + aN + bW
	m.StepsLeft = b - 1
	f7 = Fn18585(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = f7 + bX
	bZ = bY + bW
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if f8 != 0 {
		aN = bZ
		goto bv
	}
	b0 = bY
	goto aI
aJ:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = f3 & 1073741823
	if b1+8 <= f9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 65182
	*(*int32)(unsafe.Add(a, uint32(f))) = 8677538
	b2 = 14
	m.StepsLeft = b - 1
	Fn16233(m, b2, 8777808, f)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	b3 = b2
	goto aK
bw:
	j = t
	cc = l1
	n = b1
	cd = x
	aR = aM
	ce = x
	H = b0 - aM + 2
	goto C
aL:
	gc = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	gd = m.T0[gc].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = 13710252
	gg = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = gg - gd
	gh = 13710288
	gi = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = gi - 1
	goto aM
bi:
	cg = cf
	goto bj
bk:
	if j == 0 {
		r = aS
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, _consts[35]))
	if gn != 0 {
		goto bx
	}
by:
	gw = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[gw].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	r = aS
	goto c
bx:
	gp = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	gq = m.T0[gp].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = 13710252
	gt = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = gt - gq
	gu = 13710288
	gv = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = gv - 1
	goto by
bl:
	base.MemoryFill(m, c, int32(0), ci)
	goto bm
bn:
	cn = 0
	co = base.B2i32(n == cn)
	if co == cn {
		goto bz
	}
bA:
	cp = n + aU
	if aR != 0 {
		goto bB
	}
	X = cp + 2
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = X
	if co == 0 {
		goto bD
	}
bE:
	*(*int64)(unsafe.Add(a, uint32(n+X))) = 7809644666712713773
	if j == 0 {
		goto D
	}
	gz = *(*int32)(unsafe.Add(a, _consts[35]))
	if gz != 0 {
		goto bF
	}
bG:
	gH = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[gH].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto D
bz:
	base.MemoryCopy(m, aU, j, n)
	goto bA
bB:
	cq = cp + 1
	if H != 0 {
		goto bH
	}
bI:
	X = H + cq
	goto bC
bH:
	base.MemoryCopy(m, cq, aR, H)
	goto bI
bD:
	base.MemoryCopy(m, X, j, n)
	goto bE
bF:
	gA = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	gB = m.T0[gA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = 13710252
	gE = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = gE - gB
	gF = 13710288
	gG = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = gG - 1
	goto bG
H:
	if bc != 0 {
		be = bc
		goto I
	}
	m.StepsLeft = b - 1
	df = Fn16457(m, c, f+124, -1)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if df != 0 {
		be = df
		goto I
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+228))
	w = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(g))) = w
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c
	if V != 0 {
		goto bJ
	}
	dg = 10726
bK:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = dg
	hF = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+41)) = uint8(hF)
	dh = base.B2i32(int32(uint32(V)>>1) == 0)
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 377957122049
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4294967396
	di = *(*int32)(unsafe.Add(a, uint32(f)+124))
	hG = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	bd = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, di, 136, dh)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	if bd != 0 {
		goto bL
	}
	be = 7
I:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dj != 0 {
		goto bM
	}
bN:
	q = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if q == 0 {
		goto J
	}
	hL = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(q) < uint32(hL) {
		goto K
	}
	hM = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(hM) <= uint32(q) {
		goto K
	}
	hN = 13710616
	hO = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(q))) = hO
	*(*int32)(unsafe.Add(a, _consts[52])) = q
	hP = 13710256
	hQ = *(*int32)(unsafe.Add(a, _consts[53]))
	dk = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = hQ - dk
	hR = 13710620
	hS = *(*int32)(unsafe.Add(a, _consts[54]))
	dl = hS + dk
	*(*int32)(unsafe.Add(a, _consts[54])) = dl
	hT = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[56])) = base.B2i32(dl < hT)
J:
	ig = *(*int32)(unsafe.Add(a, _consts[35]))
	if ig != 0 {
		goto bO
	}
bP:
	io = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[io].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	r = be
	goto c
m:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ba)
	hD = 1025
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(hD)
	bb = 0
	bc = a7
	dd = a8 & ba
	de = a9
	af = ba
	goto H
E:
	dc = 0
	a7 = dc
	a8 = i
	a9 = dc
	goto m
L:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	ab = m.T0[g6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aW, g5, cI&17334143, f+120)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if cJ == 0 {
		a7 = ab
		a8 = cH
		a9 = aV
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+120))
	cL = 1
	a1 = int32(uint32(cK)>>7) & cL
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a1)
	cM = cK & cL
	if ab == 0 {
		goto bQ
	}
bR:
	bb = 1
	bc = ab
	dd = cM
	de = a1
	af = 0
	goto H
M:
	if y == 0 {
		goto bS
	}
	cu = i&-8 | 1
	cv = 0
	gU = m.G0
	I = gU - 16
	m.G0 = I
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 246 <= uint32((gV-58)&255) {
		goto bT
	}
	m.StepsLeft = b - 1
	gY = Fn18585(m, y)
	a = m.M
	b = m.StepsLeft
	aY = gY & 1073741823
	z = cv
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[57]))))
	if aY != gZ {
		goto n
	}
	if aY == 0 {
		goto N
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[58]))))
	Z = y
	aZ = g0 + 12251792
	cx = aY + 1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cy != 0 {
		goto bW
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+uint32(_consts[59]))))
	cC = 0
	cD = g3
bX:
	if cC != cD {
		goto n
	}
N:
	if 4294967293 < uint32(z|-8) {
		goto n
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[60]))))
	a0 = g4
O:
	m.G0 = I + 16
	cF = a0 & 255 & 255
	if cF != 0 {
		goto bY
	}
	cG = i
bZ:
	cH = cu
	cI = cG
	cJ = base.B2i32(cF == 0)
	goto L
j:
	y = 0
	goto M
bp:
	m.StepsLeft = b - 1
	gO = Fn18585(m, o-1)
	a = m.M
	b = m.StepsLeft
	cr = o + gO&1073741823
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if gP == 0 {
		goto j
	}
	Y = cr
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gQ = Fn18578(m, Y, 8679290)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gR = Fn18585(m, Y)
	a = m.M
	b = m.StepsLeft
	aX = Y + gR&1073741823 + 1
	if gQ == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	gS = Fn18585(m, aX)
	a = m.M
	b = m.StepsLeft
	cs = aX + gS&1073741823
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+1)))
	if gT != 0 {
		Y = cs + 1
		goto b0
	}
	goto j
b1:
	y = aX
	goto M
bS:
	ct = 1
	cH = ct
	cI = i
	cJ = ct
	goto L
bT:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cw
	m.StepsLeft = b - 1
	gW = Fn16388(m, y, I+12)
	a = m.M
	b = m.StepsLeft
	gX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	a0 = base.B2i32(gX != cw)
	goto O
b2:
	a0 = cv
	goto O
n:
	cE = z + 1
	if cE != 8 {
		z = cE
		goto bU
	}
	goto b2
bW:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[59]))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[59]))))
	if cz != cA {
		cC = cz
		cD = cA
		goto bX
	}
	aa = 1
	cB = cx - aa
	if uint32(aa) < uint32(cB) {
		Z = Z + aa
		aZ = aZ + aa
		cx = cB
		goto bV
	}
	goto N
bY:
	cG = cu
	goto bZ
bQ:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO != 0 {
		goto b3
	}
	cP = 0
b4:
	if cM != 0 {
		goto P
	}
	cQ = 512
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if hb != 0 {
		u = cQ
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hc = *(*int32)(unsafe.Add(a, uint32(cR)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+48))
	m.StepsLeft = b - 1
	he = m.T0[hd].(func(*base.Module, int32) int32)(m, cR)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if he&4096 != 0 {
		u = cQ
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(hg)+44))
	if cT == 0 {
		u = 4096
		goto o
	}
	m.StepsLeft = b - 1
	a2 = m.T0[cT].(func(*base.Module, int32) int32)(m, cS)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if 65536 <= uint32(a2) {
		goto b5
	}
	cU = a2
b6:
	if a2 < 32 {
		goto b7
	}
	cV = cU
b8:
	u = cV
o:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = u
	if uint32(u) < 4097 {
		goto P
	}
	cW = 8192
	if uint32(cW) <= uint32(u) {
		goto b9
	}
	cX = u
ca:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = cX
P:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if base.B2i32(cY == 0)|0 != 0 {
		goto p
	}
	p = cY + 1
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(p-2))))
	if hi != 0 {
		goto q
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(p-3))))
	if hj != 0 {
		goto q
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(p-4))))
	if hk != 0 {
		goto q
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(p-5))))
	if hl == 0 {
		goto cc
	}
q:
	p = p - 1
	goto cb
b3:
	g8 = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	m.StepsLeft = b - 1
	g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, cN)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	cP = g9 & 8192
	goto b4
b5:
	cU = 65536
	goto b6
b7:
	cV = 512
	goto b8
b9:
	cX = cW
	goto ca
Q:
	if A != 0 {
		goto cd
	}
	db = 0
ce:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(db)
	if base.B2i32(cP == 0) == 0 {
		a7 = ab
		a8 = 1
		a9 = a1
		goto m
	}
	goto bR
p:
	A = 0
	goto Q
cc:
	m.StepsLeft = b - 1
	hm = Fn18585(m, p-1)
	a = m.M
	b = m.StepsLeft
	cZ = p + hm&1073741823
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if hn == 0 {
		goto p
	}
	ac = cZ
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ho = Fn18578(m, ac, 8607189)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hp = Fn18585(m, ac)
	a = m.M
	b = m.StepsLeft
	a3 = ac + hp&1073741823 + 1
	if ho == 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	hq = Fn18585(m, a3)
	a = m.M
	b = m.StepsLeft
	c0 = a3 + hq&1073741823
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+1)))
	if hr != 0 {
		ac = c0 + 1
		goto cf
	}
	goto p
cg:
	A = a3
	goto Q
cd:
	c1 = 0
	hs = m.G0
	J = hs - 16
	m.G0 = J
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 246 <= uint32((ht-58)&255) {
		goto ch
	}
	m.StepsLeft = b - 1
	hw = Fn18585(m, A)
	a = m.M
	b = m.StepsLeft
	a4 = hw & 1073741823
	B = c1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[57]))))
	if a4 != hx {
		goto r
	}
	if a4 == 0 {
		goto R
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[58]))))
	ad = A
	a5 = hy + 12251792
	c3 = a4 + 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if c4 != 0 {
		goto ck
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[59]))))
	c8 = 0
	c9 = hB
cl:
	if c8 != c9 {
		goto r
	}
R:
	if 4294967293 < uint32(B|-8) {
		goto r
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[60]))))
	a6 = hC
S:
	m.G0 = J + 16
	db = base.B2i32(a6&255 != 0)
	goto ce
ch:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c2
	m.StepsLeft = b - 1
	hu = Fn16388(m, A, J+12)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	a6 = base.B2i32(hv != c2)
	goto S
cm:
	a6 = c1
	goto S
r:
	da = B + 1
	if da != 8 {
		B = da
		goto ci
	}
	goto cm
ck:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[59]))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[59]))))
	if c5 != c6 {
		c8 = c5
		c9 = c6
		goto cl
	}
	ae = 1
	c7 = c3 - ae
	if uint32(ae) < uint32(c7) {
		ad = ad + ae
		a5 = a5 + ae
		c3 = c7
		goto cj
	}
	goto R
T:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(dt)
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(du)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ds)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = -1
	iq = 88
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(iq)
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	is = ir & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(is)
	dv = 512
	if bb == du {
		ag = dv
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	it = *(*int32)(unsafe.Add(a, uint32(dw)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+48))
	m.StepsLeft = b - 1
	iv = m.T0[iu].(func(*base.Module, int32) int32)(m, dw)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if iv&4096 != 0 {
		ag = dv
		goto s
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ix = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(ix)+44))
	if dy == 0 {
		ag = 4096
		goto s
	}
	m.StepsLeft = b - 1
	bi = m.T0[dy].(func(*base.Module, int32) int32)(m, dx)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if 65536 <= uint32(bi) {
		goto cn
	}
	dz = bi
co:
	if bi < 32 {
		goto cp
	}
	dA = dz
cq:
	ag = dA
s:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ag
	if dm != 0 {
		goto cr
	}
	if de|V == 0 {
		goto cs
	}
	dB = 4
ct:
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(dB)
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 10727
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	iz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if iz != 0 {
		goto cu
	}
	dC = 10724
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = dC
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = jE
	dD = f + 16
	dE = 0
	base.MemoryFill(m, dD, dE, int32(100))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if dG == dE {
		goto U
	}
	iA = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	m.StepsLeft = b - 1
	bj = m.T0[iA].(func(*base.Module, int32, int32, int32, int64) int32)(m, dF, dD, 100, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if bj == 522 {
		goto U
	}
	if bj != 0 {
		r = bj
		goto c
	}
U:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aI)
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(K)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+192)) = 10728
	dH = *(*int32)(unsafe.Add(a, uint32(K)+64))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI != 0 {
		goto cw
	}
	bk = K
cx:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+14)))
	if iG != 0 {
		goto cy
	}
cz:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	ah = iJ<<16 | iK<<8
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ah
	dJ = e + 36
	dK = 0
	if base.B2i32((ah+131071)&ah == dK)&base.B2i32(4294902271 <= uint32(ah-65537)) == dK {
		goto cA
	}
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	iN = iM | 2
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(iN)
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+71)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+70)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(base.B2i32(iP|(iQ|(iR|iS)) != dL))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+82)))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+81)))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(base.B2i32(iT|(iU|(iV|iW)) != dL))
	aj = iO
V:
	m.StepsLeft = b - 1
	dM = Fn16457(m, bk, dJ, aj)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if dM != 0 {
		r = dM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 1
	iY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = iY - aj
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if iZ == 0 {
		v = e
		goto d
	}
	i0 = 13710636
	i1 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = i1
	*(*int32)(unsafe.Add(a, _consts[48])) = e
	L = e
	goto v
cB:
	bh = 0
	dq = bh
	dr = bh
	ds = 1
	dt = bh
	goto T
K:
	h0 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = 13710260
	h4 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = h4 - h1
	h5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if h5 != 0 {
		goto cC
	}
cD:
	id = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[id].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto J
bL:
	hU = *(*int32)(unsafe.Add(a, _consts[62]))
	dm = aI & 1
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bg < 0 {
		goto cE
	}
	dn = bg
cF:
	m.StepsLeft = b - 1
	m.T0[hU].(func(*base.Module, int32, int32))(m, bd, dn)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if do != 0 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = di
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = -2
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(dd)
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(base.B2i32(dm == dp))
	if bb == dp {
		goto cB
	}
	dq = 1
	dr = 10
	ds = 0
	dt = 2
	goto T
bJ:
	dg = 0
	goto bK
bM:
	hI = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	m.StepsLeft = b - 1
	hJ = m.T0[hI].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	goto bN
cE:
	d8 = 1000000000
	hV = *(*int32)(unsafe.Add(a, uint32(g)+36))
	hW = *(*int32)(unsafe.Add(a, uint32(g)+32))
	d9 = base.I64_div_s(0-base.I64_extend_i32_s(bg)<<10, base.I64_extend_i32_s(hV+hW))
	if d8 <= d9 {
		goto cI
	}
	ea = d9
cJ:
	dn = base.I32_wrap_i64(ea)
	goto cF
cI:
	ea = d8
	goto cJ
cG:
	hY = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[hY].(func(*base.Module, int32))(m, do)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto cH
cC:
	h6 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	h7 = m.T0[h6].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = 13710252
	ia = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = ia - h7
	ib = 13710288
	ic = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = ic - 1
	goto cD
bO:
	ih = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	ii = m.T0[ih].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = 13710252
	il = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = il - ii
	im = 13710288
	in = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = in - 1
	goto bP
cn:
	dz = 65536
	goto co
cp:
	dA = 512
	goto cq
cr:
	dB = 2
	goto ct
cu:
	dC = 10723
	goto cv
cw:
	iC = *(*int32)(unsafe.Add(a, uint32(dI)+40))
	m.StepsLeft = b - 1
	iD = m.T0[iC].(func(*base.Module, int32, int32, int32) int32)(m, dH, 15, K+192)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = iF
	goto cx
cy:
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	iI = iH | 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(iI)
	goto cz
cA:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ai
	if base.B2i32(l1 == ai)|s != 0 {
		aj = ai
		goto V
	}
	iL = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(iL)
	aj = ai
	goto V
cK:
	v = L
	goto d
w:
	dV = dO - 1
	if dV != 0 {
		dO = dV
		bl = bl + 16
		goto av
	}
	goto cK
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = d
	v = L
	goto d
az:
	dR = d
	dS = 24
	dT = N
	dU = 0
	goto aA
at:
	i8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ak = *(*int32)(unsafe.Add(a, uint32(i8)+228))
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = -2000
	i9 = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	ja = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	jb = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	jc = base.I32_div_s(int32(2048000), ja+jb)
	jd = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[jd].(func(*base.Module, int32, int32))(m, i9, jc)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto au
ap:
	m.StepsLeft = b - 1
	Fn16554(m, dY)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	goto aq
ar:
	jl = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	jm = m.T0[jl].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	jo = 13710252
	jp = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = jp - jm
	jq = 13710288
	jr = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = jr - 1
	goto as
ah:
	jv = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	jw = m.T0[jv].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = 13710252
	jz = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = jz - jw
	jA = 13710288
	jB = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = jB - 1
	goto ai
}
func Fn16986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cK, i, f, cL, cM, cN, g, cO, L, a0, cP, a1, a2, cQ, a3 int32
	var cR, cS, d, an, a4, cT, cU, cV, cW, e, ao, a5, cX, c, a6, a7 int32
	var ap, cY, cZ, c0, aq, c1, a8, a9, c2, ba, c3, N, c4, c5, c6, c7 int32
	var bb, ar, as, at, bc, c8, c9, da, bd, be, h, db, dc, bf, bg, O int32
	var dd, bh, de, bi, df, bj, bk, dg, x, au, dh, di, dj, dk, y, k int32
	var dl, P, bl, dm, u, dn, bm, v, av, do, bn, bo, dp, aw, ax, bp int32
	var dq, dr, ay, ds, dt, du, dv, z, bq, az, dw, dx, br, dy, dz, bs int32
	var dA, bt, dB, dC, bu, dD, bv, bw, dE, dF, bx, dG, aA, dH, dI, dJ int32
	var dK, A, by, aB, dL, bz, dM, dN, dO, Q, bA, bB, bC, R, dP, dQ int32
	var dR, dS, dT, aC, dU, bD, dV, bE, dW, bF, bG, dX, S, dY, dZ, bH int32
	var d0, d1, d2, d3, T, U, aD, d4, bI, bJ, d5, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, d6, B, V, aE, bS, d7, bT, aF, d8, d9, ea, eb, C int32
	var bU, bV, bW, j, ec, aG, aH, aI, W, p, aJ, ed, bX, bY, ee, bZ int32
	var ef, eg, eh, ei, b0, ej, ek, aK, el, r, aL, em, b1, b2, en, aM int32
	var aN, b3, eo, ep, eq, b4, aO, er, es, et, eu, D, b5, b6, ev, X int32
	var aP, ew, ex, ey, ez, E, Y, eA, aQ, eB, eC, eD, Z, eE, eF, eG int32
	var eH, eI, eJ, b7, b8, eK, eL, eM, eN, eO, b9, eP, eQ, n, aR, aS int32
	var aT, eR, eS, eT, eU, F, ca, aU, eV, cb, eW, eX, eY, aa, cc, cd int32
	var ab, eZ, e0, e1, e2, e3, ce, q, e4, e5, e6, G, cf, e7, e8, e9 int32
	var H, cg, ac, fa, ch, ci, I, ad, ae, cj, af, ck, ag, cl, fb, cm int32
	var cn, fc, w, aV, fd, co, cp, fe, cq, ff, fg, fh, fi, cr, fj, fk int32
	var s, fl, fm, fn, fo, ah, fp, cs, fq, ai, fr, fs, ct, cu, aW, ft int32
	var fu, fv, fw, J, fx, fy, fz, aX, fA, cv, cw, cx, cy, aY, fB, cz int32
	var fC, fD, fE, aj, cA, cB, ak, fF, fG, fH, fI, fJ, cC, al, cD, fK int32
	var fL, fM, fN, K, cE, aZ, fO, cF, fP, fQ, fR, am, cG, fS, fT, fU int32
	var fV, cH, fW, l, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, o, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv int32
	var cI, cJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = di, dt, dy, dB, dI, dM, dY, d0, d2, d9, es, ex, eK, eN, eS, eW
	_, _, _, _, _, _, _, _, _ = fu, fy, fC, fL, fP, f8, ga, gq, gs
	t = 0
	cK = m.G0
	i = cK - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	m.StepsLeft = b - 1
	cM = Fn16993(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	g = Fn16994(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a0 == 176 {
		goto F
	}
	a1 = a0
G:
	a2 = a1 & 255
	if a2 != 177 {
		goto H
	}
	a3 = L
I:
	cR = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	d = cS
J:
	an = d << 2
	cI = base.I64_extend_i32_u(an)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a4 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cV = Fn16244(m, cI)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	e = cV
L:
	ao = 0
	if base.B2i32(e == ao)|base.B2i32(an == ao) == ao {
		goto M
	}
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+83)))
	if cX == 0 {
		goto O
	}
	l = a5
P:
	if e == 0 {
		goto h
	}
	if l == 0 {
		goto p
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l)+364))
	if uint32(fX) <= uint32(e) {
		goto q
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l)+356))
	if uint32(fY) <= uint32(e) {
		goto Q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+360))
	if uint32(e) < uint32(f0) {
		goto q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = f1
	*(*int32)(unsafe.Add(a, uint32(l)+344)) = e
h:
	if g == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto r
	}
	ge = *(*int32)(unsafe.Add(a, uint32(o)+364))
	if uint32(ge) <= uint32(g) {
		goto s
	}
	gf = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(gf) <= uint32(g) {
		goto R
	}
	gh = *(*int32)(unsafe.Add(a, uint32(o)+360))
	if uint32(g) < uint32(gh) {
		goto s
	}
	gi = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = gi
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = g
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
F:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	a1 = cP
	goto G
H:
	if a2 != 139 {
		d = 1
		goto J
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+20))
	a3 = cQ
	goto I
K:
	m.StepsLeft = b - 1
	cT = Fn16258(m, a4, cI)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e = cT
	goto L
M:
	base.MemoryFill(m, e, int32(0), an)
	goto N
O:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = base.B2i32(l2 != l3)
	if l2 != l3 {
		goto S
	}
	a7 = 0
T:
	m.StepsLeft = b - 1
	ap = Fn16995(m, l0, l1, 3, a7, e, i+4)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	c0 = cZ & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(c0)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aq == 176 {
		goto U
	}
	a8 = aq
V:
	a9 = a8 & 255
	if a9 != 177 {
		goto W
	}
	ba = f
X:
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c3)))
	if N != 1 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	c4 = Fn16981(m, l0, f, i+8)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	h = c4
k:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	dc = db&65407 | cL&128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(dc)
	switch ap - 1 {
	case 0:
		j = h
		goto d
	default:
	case 4:
		goto aa
	}
	if d == 1 {
		goto ab
	}
	m.StepsLeft = b - 1
	d2 = Fn16806(m, c, 97, h, d, 0, g, d)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d <= 0 {
		goto ac
	}
t:
	T = h
ad:
	U = 0
	aD = e
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if U != d4 {
		goto af
	}
	bI = U + 1
	if d != bI {
		U = bI
		aD = aD + 4
		goto ae
	}
	j = T
d:
	if l2 != l3 {
		goto ag
	}
	aH = 0
	aI = l2
ah:
	if 0 < d {
		goto ai
	}
aj:
	if ap == 1 {
		goto ak
	}
	if a6 == 0 {
		goto al
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	eP = Fn16411(m, c, 28, b9, 0, j, d)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	n = b9
	aR = eP
u:
	if d != 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aS == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eR <= aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aT + 1
	eU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	F = eU + aT*20
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(F))) = 52
l:
	if l2 != l3 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eV <= aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aU + 1
	eY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aa = eY + aU*20
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(aa))) = 9
v:
	if aH == 0 {
		goto w
	}
	cd = aH ^ -1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	if eZ+e0 < 0 {
		goto ao
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(e2+cd<<2))) = e3
w:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+112))
	q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if base.B2i32(d != 1)|base.B2i32(ap != 4) == 0 {
		goto ap
	}
	if ce <= q {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = q + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	H = e9 + q*20
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H))) = 35
	ac = q
ar:
	if 2 <= d {
		goto as
	}
	if d <= 0 {
		cw = l2
		cx = ac
		cy = t
		goto at
	}
	I = l2
	ad = ac
	ae = t
m:
	cj = l0 + 132
	af = e
	ck = d
	ag = 8
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if cl == 0 {
		goto av
	}
	cn = cl - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cn)
	fc = *(*int32)(unsafe.Add(a, uint32(cj+cn&255<<2)))
	w = fc
aw:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aV == 139 {
		s = f
		goto n
	}
	if aV == 176 {
		goto ax
	}
	co = aV
ay:
	cp = co & 255
	if cp != 177 {
		goto az
	}
	cq = f
aA:
	ff = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg < 2 {
		s = f
		goto n
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if fh == 139 {
		goto aB
	}
	cr = f
aC:
	fj = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+ag)))
	s = fk
n:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if fl&16 == 0 {
		goto aD
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if fm&2 != 0 {
		goto aE
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(fo+ag)))
	if ah != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	cs = Fn16431(m, l0, s)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if cs != 0 {
		ct = cs
		goto aH
	}
	ai = ah
o:
	m.StepsLeft = b - 1
	fr = Fn16431(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ct = fr
aH:
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ft <= aW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aW + 1
	fw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	J = fw + aW*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J))) = 95
aJ:
	fx = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	fy = Fn16806(m, c, 53, fx+j, I, w, ct, -2)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if w == 0 {
		goto x
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aX) {
		goto x
	}
	fA = aX + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(cj+aX<<2))) = w
x:
	cv = ck - 1
	if cv != 0 {
		af = af + 4
		ck = cv
		ag = ag + 16
		goto au
	}
	cw = I
	cx = ad
	cy = ae
at:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fB <= aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aY + 1
	fE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aj = fE + aY*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(aj))) = 9
aL:
	if cy == 0 {
		goto y
	}
	cB = cw ^ -1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(ak)+64))
	fG = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	if fF+fG < 0 {
		goto aM
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(fJ+cB<<2))) = cC
	al = cC
aN:
	cD = cx + 1
	fK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fK <= al {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = al + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	K = fN + al*20
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K))) = 39
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fO <= aZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aZ + 1
	fR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	am = fR + aZ*20
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(am))) = 9
y:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+83)))
	if fU != 0 {
		goto aR
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cH = fV + aR*20
aS:
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = fS
f:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = fW
	goto P
S:
	a7 = i + 12
	goto T
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	if aq == 139 {
		goto aT
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bb + N
	ar = bb + 1
	if N <= 0 {
		h = ar
		goto k
	}
	as = 8
	at = ar
	bc = N
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+as)))
	m.StepsLeft = b - 1
	Fn16938(m, l0, c9, at)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bd = 1
	be = bc - bd
	if be != 0 {
		as = as + 16
		at = at + bd
		bc = be
		goto aU
	}
	h = ar
	goto k
U:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a8 = c1
	goto V
W:
	if a9 != 139 {
		goto Z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = c2
	goto X
aT:
	m.StepsLeft = b - 1
	c6 = Fn16980(m, l0, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	h = c6
	goto k
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bg = bf - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bg
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bh = Fn16431(m, l0, dd)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if l2 == l3 {
		k = 0
		goto z
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bi == 0 {
		goto aV
	}
	bk = bi - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bk)
	dg = *(*int32)(unsafe.Add(a, uint32(l0+bk&255<<2)+132))
	x = dg
aW:
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dh <= au {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = au + 1
	dk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	y = dk + au*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y))) = 103
	k = x
z:
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 < dl {
		goto aY
	}
aZ:
	if k == 0 {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dH <= aA {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aA + 1
	dK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	A = dK + aA*20
	by = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A))) = 51
a1:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dL <= aB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aB + 1
	dO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Q = dO + aB*20
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(Q))) = 9
A:
	bB = 0
	bC = bB - bf
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(R)+64))
	dQ = *(*int32)(unsafe.Add(a, uint32(R)+68))
	if dP+dQ < bB {
		goto a3
	}
	dS = *(*int32)(unsafe.Add(a, uint32(R)+72))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(dS+bC<<2))) = dT
a4:
	if k == 0 {
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aC) {
		goto f
	}
	dU = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dU)
	*(*int32)(unsafe.Add(a, uint32(l0+aC<<2)+132)) = k
	goto f
aV:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bj = df + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bj
	x = bj
	goto aW
aX:
	m.StepsLeft = b - 1
	di = Fn16410(m, c, 103, h, h, x)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	k = x
	goto z
aY:
	P = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = O + 8 + P<<4
	dm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	u = Fn16981(m, l0, dm, i)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	bm = bl
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(bm)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 2 <= uint32(av-173) {
		goto a7
	}
	bm = v + 12
	goto a6
b:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if bq == 0 {
		goto B
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(az) {
		goto B
	}
	dw = az + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(l0+132+az<<2))) = bq
B:
	if a6 == 0 {
		goto a8
	}
a9:
	if h == u {
		goto ba
	}
	br = 54
bb:
	m.StepsLeft = b - 1
	dy = Fn16806(m, c, br, h, bg, u, bh, -2)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bs <= 0 {
		goto C
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bv = bs
	bw = dA
bc:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dF = base.I32_extend8_s(bw)
	*(*uint16)(unsafe.Add(a, uint32(dE+bv*20-18))) = uint16(dF)
C:
	bx = P + 1
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if bx < dG {
		P = bx
		goto a5
	}
	goto aZ
a7:
	if av == 176 {
		goto bd
	}
	bn = av
be:
	bo = bn & 255
	switch bo - 154 {
	case 0, 1, 2:
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto i
	case 14:
		goto bf
	default:
	}
	if bo == 118 {
		goto b
	}
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ds <= ay {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ay + 1
	dv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	z = dv + ay*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z))) = 103
	goto b
bf:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if dp&32 != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if aw == 0 {
		goto i
	}
	ax = int32(*(*int16)(unsafe.Add(a, uint32(v)+32)))
	if ax < 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bp == 0 {
		goto b
	}
	dq = int32(*(*int16)(unsafe.Add(a, uint32(aw)+34)))
	if dq <= ax {
		goto b
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bp+ax*12)+4)))
	if dr&15 != 0 {
		goto b
	}
	goto i
bd:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bn = do
	goto be
bg:
	m.StepsLeft = b - 1
	dt = Fn16410(m, c, 103, k, u, k)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
bh:
	if h == u {
		goto bi
	}
	bt = 53
bj:
	m.StepsLeft = b - 1
	dB = Fn16806(m, c, bt, h, l2, u, bh, -2)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bu <= 0 {
		goto C
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bv = bu
	bw = dD | 16
	goto bc
a8:
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	if dx-1 <= P {
		goto bh
	}
	goto a9
ba:
	br = 52
	goto bb
bi:
	bt = 51
	goto bj
a0:
	m.StepsLeft = b - 1
	dI = Fn16410(m, c, 51, k, l3, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto a1
a2:
	bz = 0
	m.StepsLeft = b - 1
	dM = Fn16410(m, c, 9, bz, l2, bz)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto A
a3:
	m.StepsLeft = b - 1
	Fn16954(m, R, c, bC)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto a4
j:
	V = T
	aE = e
	bS = d
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	bT = d7 + B
	aF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if d8 <= aF {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aF + 1
	eb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	C = eb + aF*20
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C))) = 81
bm:
	bV = 1
	bW = bS - bV
	if bW != 0 {
		V = V + bV
		aE = aE + 4
		bS = bW
		goto bk
	}
	j = B
	goto d
bn:
	bR = bJ - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bR)
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+bR&255<<2)+132))
	B = d6
	goto j
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bN - d
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bQ + d
	j = bQ
	goto d
bp:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bP + d
	B = bP + 1
	goto j
ac:
	if d == 0 {
		j = h
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d <= bN {
		goto bo
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bO + d
	j = bO + 1
	goto d
ab:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if bD < 66 {
		goto t
	}
	m.StepsLeft = b - 1
	dV = Fn16909(m, f)
	a = m.M
	b = m.StepsLeft
	if dV == bD {
		goto t
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bE == 0 {
		goto bq
	}
	bG = bE - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bG)
	dX = *(*int32)(unsafe.Add(a, uint32(l0+bG&255<<2)+132))
	S = dX
br:
	m.StepsLeft = b - 1
	dY = Fn16676(m, c, 81, h, S, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bH = 1
	m.StepsLeft = b - 1
	d0 = Fn16806(m, c, 97, S, bH, 0, g, bH)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	T = S
	goto ad
bq:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bF = dW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bF
	S = bF
	goto br
af:
	if U == d {
		goto bs
	}
	if d == 1 {
		goto bt
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bL < d {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bL - d
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bM + d
	B = bM
	goto j
bs:
	j = T
	goto d
bt:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bJ != 0 {
		goto bn
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bK = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bK
	B = bK
	goto j
bl:
	m.StepsLeft = b - 1
	d9 = Fn16410(m, c, 81, V, bT, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto bm
ag:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = ec - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aG
	aH = aG
	aI = aG
	goto ah
ai:
	W = 0
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aJ == 176 {
		goto bv
	}
	bX = aJ
bw:
	bY = bX & 255
	if bY != 177 {
		goto bx
	}
	bZ = p
by:
	ef = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	if eg < 2 {
		aK = p
		goto D
	}
	if aJ != 139 {
		goto bz
	}
bA:
	ei = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b0 = ei
bB:
	ej = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+W<<4)+8))
	aK = ek
D:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if el != 0 {
		goto f
	}
	r = aK
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 2 <= uint32(aL-173) {
		goto bD
	}
	ev = *(*int32)(unsafe.Add(a, uint32(r)+12))
	r = ev
	goto bC
bv:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	bX = ed
	goto bw
bx:
	if bY != 139 {
		aK = p
		goto D
	}
	ee = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bZ = ee
	goto by
bz:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if eh != 139 {
		b0 = p
		goto bB
	}
	goto bA
bD:
	if aL == 176 {
		goto bE
	}
	b1 = aL
bF:
	b2 = b1 & 255
	switch b2 - 154 {
	case 0, 1, 2:
		goto c
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	case 14:
		goto bG
	default:
	}
	if b2 != 118 {
		goto g
	}
c:
	b6 = W + 1
	if b6 != d {
		W = b6
		goto bu
	}
	goto aj
g:
	eq = *(*int32)(unsafe.Add(a, uint32(e+W<<2)))
	b4 = eq + j
	aO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	er = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if er <= aO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aO + 1
	eu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = eu + aO*20
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(D))) = 51
	goto c
bG:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if en&32 != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if aM == 0 {
		goto g
	}
	aN = int32(*(*int16)(unsafe.Add(a, uint32(r)+32)))
	if aN < 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if b3 == 0 {
		goto c
	}
	eo = int32(*(*int16)(unsafe.Add(a, uint32(aM)+34)))
	if eo <= aN {
		goto c
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b3+aN*12)+4)))
	if ep&15 != 0 {
		goto c
	}
	goto g
bE:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	b1 = em
	goto bF
bH:
	m.StepsLeft = b - 1
	es = Fn16410(m, c, 51, b4, aI, 0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto c
ak:
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ew <= aP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aP + 1
	ez = *(*int32)(unsafe.Add(a, uint32(c)+104))
	E = ez + aP*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E))) = 29
bJ:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eA <= Y {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Y + 1
	eD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = eD + Y*20
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+1)) = cJ
	eE = 9
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eE)
	*(*int64)(unsafe.Add(a, uint32(Z)+9)) = cJ
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	n = X
	aR = Y
	goto u
bI:
	m.StepsLeft = b - 1
	ex = Fn16410(m, c, 29, X, l2, j)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto bJ
bK:
	aQ = 0
	m.StepsLeft = b - 1
	eB = Fn16410(m, c, 9, aQ, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	n = X
	aR = eB
	goto u
al:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if eF&2 == 0 {
		goto E
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+83)))
	if eH != 0 {
		goto bL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b7 = eI + eJ*20
bM:
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if b8 <= 0 {
		goto E
	}
	m.StepsLeft = b - 1
	eK = Fn16411(m, c, 65, b8, l2, j, d)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
E:
	eM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	eN = Fn16411(m, c, 27, eM, l2, j, d)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto f
bL:
	b7 = 13710664
	goto bM
am:
	m.StepsLeft = b - 1
	eS = Fn16410(m, c, 52, aS, l2, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto l
an:
	cb = 0
	m.StepsLeft = b - 1
	eW = Fn16410(m, c, 9, cb, l2, cb)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto v
ao:
	m.StepsLeft = b - 1
	Fn16954(m, ab, c, cd)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto w
ap:
	if !(ce <= q) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = q + 1
		e6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
		G = e6 + q*20
		cf = 0
		*(*int32)(unsafe.Add(a, uint32(G)+16)) = cf
		*(*int32)(unsafe.Add(a, uint32(G)+12)) = cf
		*(*int32)(unsafe.Add(a, uint32(G)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(G))) = 31
		I = l2
		ad = q
		ae = t
		goto m
	}
	m.StepsLeft = b - 1
	e4 = Fn16410(m, c, 31, n, l2, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	I = l2
	ad = e4
	ae = t
	goto m
aq:
	m.StepsLeft = b - 1
	e7 = Fn16410(m, c, 35, n, l2, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ac = e7
	goto ar
as:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ch = 1
	ci = fa - ch
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ci
	I = ci
	ad = ac
	ae = ch
	goto m
av:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cm = fb + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cm
	w = cm
	goto aw
ax:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	co = fd
	goto ay
az:
	if cp != 139 {
		s = f
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cq = fe
	goto aA
aB:
	fi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cr = fi
	goto aC
aD:
	ai = s
	goto o
aE:
	ai = s
	goto o
aF:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if fp&2 != 0 {
		ai = ah
		goto o
	}
	goto aG
aI:
	m.StepsLeft = b - 1
	fu = Fn16410(m, c, 95, n, cu, w)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto aJ
aK:
	cz = 0
	m.StepsLeft = b - 1
	fC = Fn16410(m, c, 9, cz, l3, cz)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn16954(m, ak, c, cB)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	al = fI
	goto aN
aO:
	m.StepsLeft = b - 1
	fL = Fn16410(m, c, 39, n, cD, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto aP
aQ:
	cF = 0
	m.StepsLeft = b - 1
	fP = Fn16410(m, c, 9, cF, l2, cF)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto y
aR:
	cH = 13710664
	goto aS
p:
	f4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if f4 != 0 {
		goto bN
	}
bO:
	gc = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[gc].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto h
q:
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+536))
	if f2 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn16238(m, l, e)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto h
Q:
	fZ = *(*int32)(unsafe.Add(a, uint32(l)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = fZ
	*(*int32)(unsafe.Add(a, uint32(l)+352)) = e
	goto h
bN:
	f5 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	f6 = m.T0[f5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = 13710252
	f9 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = f9 - f6
	ga = 13710288
	gb = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = gb - 1
	goto bO
r:
	gl = *(*int32)(unsafe.Add(a, _consts[35]))
	if gl != 0 {
		goto bP
	}
bQ:
	gu = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[gu].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto e
s:
	gj = *(*int32)(unsafe.Add(a, uint32(o)+536))
	if gj == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn16238(m, o, g)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto e
R:
	gg = *(*int32)(unsafe.Add(a, uint32(o)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = gg
	*(*int32)(unsafe.Add(a, uint32(o)+352)) = g
	goto e
bP:
	gm = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	gn = m.T0[gm].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = 13710252
	gr = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = gr - gn
	gs = 13710288
	gt = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = gt - 1
	goto bQ
}
func Fn17055(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, d, b, i, cH, ba, cI, f, q, an, w, ao, cJ, bb, bc, bd int32
	var be, bf, cK, bg, bh, ap, cL, V, n, k, cM, bi, aq, bj, bk, bl int32
	var bm, bn, bo, cN, bp, bq, br, cO, bs, ar, as, bt, bu, l, o, bv int32
	var at, cP, cQ, cR, cS, x, bw, t, cT, cU, au, bx, av, cV, by, cW int32
	var cX, cY, W, bz, bA, bB, aw, cZ, c0, c1, c2, y, u, c3, c4, c5 int32
	var c6, z, bC, bD, ax, c7, c8, c9, da, A, bE, bF, ay, db, dc, dd int32
	var de, B, az, df, aA, X, dg, aB, Y, aC, aD, dh, bG, di, dj, dk int32
	var bH, dl, dm, bI, dn, h, bJ, Z, do, dp, dq, dr, C, bK, aa, ds int32
	var aE, dt, du, dv, dw, D, bL, dx, dy, dz, bM, p, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, bN int32
	var dT, aF, E, dU, dV, dW, dX, F, aG, dY, bO, dZ, d0, d1, ab, bP int32
	var d2, d3, d4, d5, bQ, d6, d7, bR, bS, ac, d8, d9, ea, eb, ec, bT int32
	var ad, ed, ee, ef, eg, G, bU, aH, eh, ei, ej, bV, bW, bX, aI, ek int32
	var aJ, el, aK, em, aL, en, eo, ep, H, e, aM, ae, bY, aN, af, bZ int32
	var eq, b0, b1, er, g, b2, aO, es, b3, et, eu, ev, ag, b4, ew, ex int32
	var b5, b6, aP, ey, ez, eA, eB, eC, I, eD, aQ, eE, eF, eG, eH, ah int32
	var b7, b8, aR, eI, eJ, eK, eL, J, eM, b9, aS, eN, eO, eP, eQ, K int32
	var aT, eR, eS, eT, eU, L, ca, cb, cc, aU, eV, eW, eX, eY, N, cd int32
	var ce, ai, eZ, e0, e1, e2, e3, cf, e4, e5, cg, ch, aV, aj, ci, e6 int32
	var cj, ck, e7, j, v, cl, aW, e8, cm, e9, fa, fb, ak, cn, fc, co int32
	var cp, aX, fd, fe, ff, fg, O, aY, fh, fi, fj, fk, P, cq, cr, aZ int32
	var a0, fl, fm, fn, fo, Q, cs, ct, fp, cu, cv, fq, r, fr, cw, a1 int32
	var fs, ft, fu, fv, R, a2, a3, fw, fx, fy, fz, s, a4, a5, fA, a6 int32
	var fB, fC, fD, fE, S, cx, cy, a7, fF, fG, fH, fI, T, cz, cA, al int32
	var fJ, fK, fL, fM, fN, cB, a8, cC, fO, cD, cE, cF, a9, fP, fQ, fR int32
	var fS, U, cG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cQ, cW, c0, c4, c8, dc, du, dL, dN, dV, dZ, ee, et, ez, eF, eJ
	_, _, _, _, _, _, _, _, _, _, _, _ = eO, eS, eW, e9, fe, fi, fm, ft, fx, fC, fG, fQ
	am = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if cH != 0 {
		goto p
	}
	H = d + 132
	e = i
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if base.B2i32(ae != 12251376)&base.B2i32(ae != 12251386) == 0 {
		goto r
	}
	if base.B2i32(ae != 12251158)&base.B2i32(ae != 12251163) != 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(e5)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aV = ch - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	aj = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ci == 0 {
		goto s
	}
	ck = ci - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ck)
	e7 = *(*int32)(unsafe.Add(a, uint32(H+ck&255<<2)))
	j = e7
t:
	v = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if cg <= 2 {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)+80))
	co = fc + 2
	cp = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fd <= aX {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX + 1
	fg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = fg + aX*20
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(O))) = 95
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fh <= aY {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = fk + aY*20
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(P))) = 136
x:
	cr = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if cg <= 1 {
		goto y
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ct == 0 {
		goto z
	}
	cv = ct - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cv)
	fq = *(*int32)(unsafe.Add(a, uint32(H+cv&255<<2)))
	r = fq
A:
	fr = *(*int32)(unsafe.Add(a, uint32(e)+80))
	cw = fr + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fs <= a1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	fv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = fv + a1*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(R))) = 95
C:
	if cr == 12251158 {
		goto D
	}
	a2 = 108
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fw <= a3 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3 + 1
	fz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = fz + a3*20
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a4)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(a4)
G:
	if r == 0 {
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(a5) {
		goto e
	}
	fA = a5 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(H+a5<<2))) = r
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fB <= a6 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6 + 1
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = fE + a6*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(S))) = 29
I:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fF <= a7 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7 + 1
	fI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = fI + a7*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(T))) = 95
K:
	cz = 0
	cA = cz - ch
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+64))
	fK = *(*int32)(unsafe.Add(a, uint32(al)+68))
	if fJ+fK < cz {
		goto L
	}
	fM = *(*int32)(unsafe.Add(a, uint32(al)+72))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(fM+cA<<2))) = fN
M:
	if j == 0 {
		goto c
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(cB) {
		goto c
	}
	a8 = cB
	cC = j
N:
	fO = a8 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(fO)
	*(*int32)(unsafe.Add(a, uint32(H+a8<<2))) = cC
c:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cD != 0 {
		e = cD
		goto q
	}
O:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fP <= a9 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 1
	fS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = fS + a9*20
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(U))) = 10
	m.StepsLeft = c
	return
p:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ba != 0 {
		goto Q
	}
	f = 0
R:
	q = *(*int32)(unsafe.Add(a, uint32(i)+60))
	an = *(*int32)(unsafe.Add(a, uint32(d)+64))
	w = an - 2
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = w
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ao == 0 {
		goto S
	}
	bc = ao - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bc)
	bd = bc & 255
	be = *(*int32)(unsafe.Add(a, uint32(d+bd<<2)+132))
	if bd != 0 {
		goto T
	}
	bf = be
U:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bg = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bg
	V = 0
	n = bf
	k = bg
V:
	if f == 0 {
		l = am
		o = am
		goto f
	}
	if f == 1 {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aq < f {
		goto X
	}
	bj = aq - f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bk + f
	ar = bj
	as = bk
Y:
	if f <= ar {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bu + f
	l = bu + 1
	o = as
f:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+48))
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cP <= at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = cS + at*20
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(x))) = 136
ab:
	t = an - 1
	cT = *(*int32)(unsafe.Add(a, uint32(i)+48))
	m.StepsLeft = c - 1
	Fn17102(m, l0, cT, o)
	a = m.M
	c = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	au = i
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(au)+52))
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cV <= av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av + 1
	cY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = cY + av*20
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(W))) = 76
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if bA != 0 {
		au = bA
		goto ac
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cZ <= aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = c2 + aw*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y))) = 23
ag:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 <= u {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = c6 + u*20
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z))) = 136
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c7 <= ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax + 1
	da = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = da + ax*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(A))) = 55
ak:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	bF = bE - 67
	if bF == 0 {
		goto g
	}
	if bF == 19 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if az != 0 {
		goto am
	}
	h = 0
	bJ = bE
an:
	if bJ&255 != 95 {
		aa = am
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	do = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if do <= Z {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = dr + Z*20
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C))) = 54
	aa = Z
k:
	if h != 0 {
		goto ap
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dY <= aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab = d1 + aG*20
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(ab))) = 9
i:
	if aa == 0 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+83)))
	if d4 != 0 {
		goto ar
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bQ = d5 + aa*20
as:
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = d2
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn17103(m, l0, i, q, 0, d6)
	a = m.M
	c = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bR = 0
	bS = bR - an
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	if d8+d9 < bR {
		goto at
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ec+bS<<2))) = bT
	ad = bT
au:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ed <= ad {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = eg + ad*20
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G))) = 39
aw:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+83)))
	if ei != 0 {
		goto ax
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bV = 20
	bW = ej + u*bV
	*(*int32)(unsafe.Add(a, uint32(bW-12))) = aH
	bX = bW + bV
ay:
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = aH
	if k == 0 {
		goto l
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aI) {
		goto l
	}
	ek = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(d+aI<<2)+132)) = k
l:
	if n == 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aJ) {
		goto m
	}
	el = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(d+aJ<<2)+132)) = n
m:
	if f == 0 {
		goto d
	}
	if f == 1 {
		goto az
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if f <= eo {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
d:
	m.StepsLeft = c - 1
	Fn17054(m, l0, 1)
	a = m.M
	c = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto O
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = cI
	goto R
T:
	bh = 2
	ap = ao - bh
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ap)
	cL = *(*int32)(unsafe.Add(a, uint32(d+ap&255<<(uint(bh)%32))+132))
	V = ap
	n = be
	k = cL
	goto V
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bb = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bb
	bf = bb
	goto U
X:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bs + f
	ar = aq
	as = bs + 1
	goto Y
aA:
	bq = 2
	br = V - bq
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(br)
	cO = *(*int32)(unsafe.Add(a, uint32(d+br&255<<(uint(bq)%32))+132))
	l = cO
	o = bn
	goto f
n:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bp = cN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bp
	l = bp
	o = bo
	goto f
aB:
	bl = V - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bl)
	bm = bl & 255
	bn = *(*int32)(unsafe.Add(a, uint32(d+bm<<2)+132))
	if bm != 0 {
		goto aA
	}
	bo = bn
	goto n
W:
	if V&255 != 0 {
		goto aB
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = cM + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	bo = bi
	goto n
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ar - f
	bt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bt + f
	l = bt
	o = as
	goto f
aa:
	m.StepsLeft = c - 1
	cQ = Fn16410(m, b, 136, bv, n, 0)
	a = m.M
	c = m.StepsLeft
	cR = m.ExcPending
	if cR == 0 {
		goto ab
	}
a:
	m.StepsLeft = c
	return
ad:
	by = 0
	m.StepsLeft = c - 1
	cW = Fn16410(m, b, 76, by, bx, by)
	a = m.M
	c = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = c - 1
	c0 = Fn16410(m, b, 23, q, w, bB)
	a = m.M
	c = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ag
ah:
	m.StepsLeft = c - 1
	c4 = Fn16410(m, b, 136, q, k, 0)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto ai
aj:
	m.StepsLeft = c - 1
	c8 = Fn16410(m, b, 55, bD, w, k)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ak
al:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	db = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(db <= ay) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay + 1
		de = *(*int32)(unsafe.Add(a, uint32(b)+104))
		B = de + ay*20
		*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = t
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(B))) = 54
		goto g
	}
	m.StepsLeft = c - 1
	dc = Fn16410(m, b, 54, n, t, k)
	a = m.M
	c = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto g
am:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = c - 1
	X = Fn16905(m, df, aA, 1)
	a = m.M
	c = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aB = 0
	if base.B2i32(X == aB)|base.B2i32(aA <= aB) == aB {
		goto aC
	}
aD:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	h = X
	bJ = dn
	goto an
aC:
	Y = az + 8
	aC = 0
	aD = X + 20
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = c - 1
	bG = Fn16431(m, d, dh)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if bG != 0 {
		goto aF
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	bH = dk
aG:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH
	dl = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	*(*uint8)(unsafe.Add(a, uint32(dl+aC))) = uint8(dm)
	bI = aC + 1
	if aA != bI {
		Y = Y + 16
		aC = bI
		aD = aD + 4
		goto aE
	}
	goto aD
aF:
	bH = bG
	goto aG
ao:
	m.StepsLeft = c - 1
	dp = Fn16410(m, b, 54, n, 0, k)
	a = m.M
	c = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aa = dp
	goto k
ap:
	m.StepsLeft = c - 1
	Fn17102(m, l0, q, l)
	a = m.M
	c = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dt <= aE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = dw + aE*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D))) = 91
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+83)))
	if dx != 0 {
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bN = dR + dS*20
	*(*int32)(unsafe.Add(a, uint32(bN-4))) = h
	dT = 247
	*(*uint8)(unsafe.Add(a, uint32(bN-19))) = uint8(dT)
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = aF + 1
	dU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dU <= aF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	dX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = dX + aF*20
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = 14
	goto i
aH:
	m.StepsLeft = c - 1
	du = Fn16410(m, b, 91, l, o, f)
	a = m.M
	c = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aI
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(bL)+536))
	if dy != 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	bM = dz - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(dA) <= uint32(h) {
		goto aL
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(dB) <= uint32(h) {
		goto aM
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if !(uint32(h) < uint32(dD)) {
		dE = *(*int32)(unsafe.Add(a, uint32(p)+344))
		*(*int32)(unsafe.Add(a, uint32(h))) = dE
		*(*int32)(unsafe.Add(a, uint32(p)+344)) = h
		goto b
	}
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if dF != 0 {
		goto aN
	}
	dH = *(*int32)(unsafe.Add(a, _consts[35]))
	if dH != 0 {
		goto aO
	}
aP:
	dP = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = c - 1
	m.T0[dP].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
aM:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = dC
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = h
	goto b
aN:
	m.StepsLeft = c - 1
	Fn16238(m, p, h)
	a = m.M
	c = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
aO:
	dI = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = c - 1
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = 13710252
	dM = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = dM - dJ
	dN = 13710288
	dO = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = dO - 1
	goto aP
aK:
	m.StepsLeft = c - 1
	dV = Fn16410(m, b, 14, E, t, E)
	a = m.M
	c = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto i
aq:
	bO = 0
	m.StepsLeft = c - 1
	dZ = Fn16410(m, b, 9, bO, t, bO)
	a = m.M
	c = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto i
ar:
	bQ = 13710664
	goto as
at:
	m.StepsLeft = c - 1
	Fn16954(m, ac, b, bS)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = eb
	goto au
av:
	m.StepsLeft = c - 1
	ee = Fn16410(m, b, 39, q, u, 0)
	a = m.M
	c = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[64])) = aH
	bX = 13710664
	goto ay
az:
	if l == 0 {
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aK) {
		goto o
	}
	em = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(d+aK<<2)+132)) = l
o:
	if o == 0 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aL) {
		goto d
	}
	en = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(d+aL<<2)+132)) = o
	goto d
r:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aN = bY - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aN
	af = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bZ == 0 {
		goto aQ
	}
	b1 = bZ - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(b1)
	er = *(*int32)(unsafe.Add(a, uint32(H+b1&255<<2)))
	g = er
aR:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	es = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if es <= aO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO + 1
	ev = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = ev + aO*20
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(ag))) = 76
aT:
	ew = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if ew == 12251376 {
		goto aU
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eE <= aQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = eH + aQ*20
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967368
j:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eI <= aR {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	eL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = eL + aR*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J))) = 107
aX:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+64))
	b9 = eM + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eN <= aS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = eQ + aS*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(K))) = 55
aZ:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eR <= aT {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT + 1
	eU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = eU + aT*20
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(L))) = 29
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eV <= aU {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU + 1
	eY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = eY + aU*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(N))) = 95
a3:
	cd = 0
	ce = cd - bY
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	if eZ+e0 < cd {
		goto a4
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(e2+ce<<2))) = e3
a5:
	if g == 0 {
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if uint32(cf) < 8 {
		a8 = cf
		cC = g
		goto N
	}
	goto c
aQ:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b0 = eq + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b0
	g = b0
	goto aR
aS:
	b3 = 0
	m.StepsLeft = c - 1
	et = Fn16410(m, b, 76, b3, b2, b3)
	a = m.M
	c = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto aT
aU:
	ex = *(*int32)(unsafe.Add(a, uint32(e)+80))
	b5 = ex + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ey <= aP {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP + 1
	eC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = eC + aP*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(I))) = 95
	m.StepsLeft = c - 1
	Fn17053(m, d, g, 2)
	a = m.M
	c = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto j
a6:
	m.StepsLeft = c - 1
	ez = Fn16410(m, b, 95, b6, b5, g)
	a = m.M
	c = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17053(m, d, g, 2)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto j
aV:
	m.StepsLeft = c - 1
	eF = Fn16410(m, b, 72, 1, g, 0)
	a = m.M
	c = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto j
aW:
	m.StepsLeft = c - 1
	eJ = Fn16410(m, b, 107, g, b8, g)
	a = m.M
	c = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto aX
aY:
	m.StepsLeft = c - 1
	eO = Fn16410(m, b, 55, b9, aN, g)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aZ
a0:
	m.StepsLeft = c - 1
	eS = Fn16410(m, b, 29, af, 0, g)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto a1
a2:
	m.StepsLeft = c - 1
	eW = Fn16410(m, b, 95, af, cc, cb)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto a3
a4:
	m.StepsLeft = c - 1
	Fn16954(m, ai, b, ce)
	a = m.M
	c = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto a5
s:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cj = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cj
	j = cj
	goto t
u:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(e8 <= aW) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 1
		fb = *(*int32)(unsafe.Add(a, uint32(b)+104))
		ak = fb + aW*20
		cn = 0
		*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cn
		*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cn
		*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cl
		*(*int64)(unsafe.Add(a, uint32(ak))) = 76
		goto h
	}
	cm = 0
	m.StepsLeft = c - 1
	e9 = Fn16410(m, b, 76, cm, cl, cm)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto h
v:
	m.StepsLeft = c - 1
	fe = Fn16410(m, b, 95, v, co, cp)
	a = m.M
	c = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto h
w:
	m.StepsLeft = c - 1
	fi = Fn16410(m, b, 136, v, j, 0)
	a = m.M
	c = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto x
y:
	if cr == 12251158 {
		goto a7
	}
	aZ = -1
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fl <= a0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0 + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = fo + a0*20
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(Q))) = 87
	goto e
a7:
	aZ = 1
	goto a8
a9:
	m.StepsLeft = c - 1
	fm = Fn16410(m, b, 87, j, aZ, 0)
	a = m.M
	c = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto e
z:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cu = fp + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cu
	r = cu
	goto A
B:
	m.StepsLeft = c - 1
	ft = Fn16410(m, b, 95, v, cw, r)
	a = m.M
	c = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto C
D:
	a2 = 107
	goto E
F:
	m.StepsLeft = c - 1
	fx = Fn16410(m, b, a2, r, j, j)
	a = m.M
	c = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = c - 1
	fC = Fn16410(m, b, 29, aj, aV, j)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = c - 1
	fG = Fn16410(m, b, 95, aj, cy, cx)
	a = m.M
	c = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto K
L:
	m.StepsLeft = c - 1
	Fn16954(m, al, b, cA)
	a = m.M
	c = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto M
P:
	m.StepsLeft = c - 1
	fQ = Fn16410(m, b, 10, cF, cE, 0)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = c
	return
}
func Fn17813(m *base.Module, l0 int32, l1 int32) {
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
	e8 = Fn5047(m, b1, b0, 0)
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
	fb = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = fb
	iV = *(*int64)(unsafe.Add(a, _consts[66]))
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
	ce = 8836206
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	m.StepsLeft = c - 1
	Fn5050(m, b+144, 8954214, b+128)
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
	cR = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn4966(m, B)
	a = m.M
	c = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dY = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn4966(m, D)
	a = m.M
	c = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
d:
	ec = *(*int32)(unsafe.Add(a, _consts[69]))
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
	eo = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn4966(m, I)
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
	iH = Fn5047(m, b+144, bU, 0)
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
	J = Fn5019(m, h, 1, i, 24)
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
	Fn671(m)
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
	bY = *(*int32)(unsafe.Add(a, _consts[16]))
	if bY != 0 {
		goto Z
	}
aa:
	bZ = 0
	m.StepsLeft = c - 1
	Fn4505(m, bZ, 8455441, bZ)
	a = m.M
	c = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto f
Z:
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	e6 = *(*int32)(unsafe.Add(a, _consts[71]))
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
	fg = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = fg
	iW = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = iW
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	b8 = K
	ab = b4
	b9 = fh
	goto v
ab:
	m.StepsLeft = c - 1
	fd = Fn5047(m, b1, 24, 0)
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
	fm = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(cc)+23)) = fm
	iX = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(cc)+16)) = iX
	goto x
ad:
	m.StepsLeft = c - 1
	fj = Fn5047(m, b+144, ac, 0)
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
	fr = Fn5047(m, b+144, ag, 0)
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
	fu = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = fu
	iY = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, _consts[78]))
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
	Fn5050(m, b+144, 8924516, b+112)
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
	fL = Fn5047(m, b+144, ar, 0)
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
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint8)(unsafe.Add(a, uint32(cG)+20)) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, _consts[80]))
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
	fU = Fn5047(m, b+144, au, 0)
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
	fH = Fn5047(m, b+144, ap, 0)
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
	fC = Fn5047(m, b+144, an, 0)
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
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	*(*uint8)(unsafe.Add(a, uint32(cv)+24)) = uint8(fF)
	i0 = *(*int64)(unsafe.Add(a, _consts[82]))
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
	fy = Fn5047(m, b+144, al, 0)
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
	Fn5050(m, b+144, 8515758, b+96)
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
	Fn5050(m, b+144, 8515758, b+80)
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
	fY = Fn5047(m, b+144, aw, 0)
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
	Fn5050(m, b+152, 8852199, b - -64)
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
	aH = 8993003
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
	gr = Fn5047(m, b+152, aL, 0)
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
	gM = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(aT)+31)) = gM
	i3 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[85]))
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
	g6 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+31)) = g6
	i7 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = i7
	i8 = *(*int64)(unsafe.Add(a, _consts[88]))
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
	hb = int32(*(*uint16)(unsafe.Add(a, _consts[89])))
	*(*uint16)(unsafe.Add(a, uint32(dG)+20)) = uint16(hb)
	hc = *(*int32)(unsafe.Add(a, _consts[90]))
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
	ga = Fn5047(m, b+152, aB, 0)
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
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint8)(unsafe.Add(a, uint32(cW)+18)) = uint8(gd)
	ge = int32(*(*uint16)(unsafe.Add(a, _consts[92])))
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
	gg = Fn5047(m, b+152, aF, 0)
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
	aH = 8903282
	goto aK
a8:
	aF = 4
	goto ba
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	m.StepsLeft = c - 1
	Fn5050(m, b+152, 8801818, b+48)
	a = m.M
	c = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	c3 = 8903282
	c4 = gm
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	m.StepsLeft = c - 1
	Fn5050(m, b+152, 8809264, b+32)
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
	gz = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	*(*uint8)(unsafe.Add(a, uint32(aO)+32)) = uint8(gz)
	i1 = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, _consts[95]))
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
	gv = Fn5047(m, b+152, u, 0)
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
	gA = Fn5047(m, b+152, v, 0)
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
	gE = Fn5047(m, b+152, aQ, 0)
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
	gJ = Fn5047(m, b+152, aR, 0)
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
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint8)(unsafe.Add(a, uint32(aU)+32)) = uint8(gT)
	i5 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, _consts[98]))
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
	gP = Fn5047(m, b+152, x, 0)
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
	gU = Fn5047(m, b+152, y, 0)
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
	gY = Fn5047(m, b+152, aW, 0)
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
	g3 = Fn5047(m, b+152, aX, 0)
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
	g8 = Fn5047(m, b+152, a3, 0)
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
	hf = Fn5047(m, b+144, a7, 0)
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
	hj = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(dM)+23)) = hj
	i9 = *(*int64)(unsafe.Add(a, _consts[100]))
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
	hl = Fn5047(m, b+144, U, 0)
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
	hp = Fn5047(m, b+144, a9, 0)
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
	Fn17814(m, b+152, hB, bb, 8952311)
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
	Fn5050(m, b+144, 8954000, b+16)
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
	hF = Fn5047(m, b+144, bg, 0)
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
	hK = Fn5047(m, b+144, bl, 0)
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
	Fn17566(m, b+144, bn, eh, 8952311)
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
	hX = Fn5047(m, b+144, bq, 0)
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
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	*(*uint8)(unsafe.Add(a, uint32(bs)+32)) = uint8(h0)
	ja = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[103]))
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
	h3 = Fn5047(m, b+144, bv, 0)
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
	ib = Fn18479(m, G)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ic = Fn18479(m, bz)
	a = m.M
	c = m.StepsLeft
	if ib == ic {
		goto p
	}
	Z = F
	aa = G
i:
	m.StepsLeft = c - 1
	id = Fn18479(m, aa)
	a = m.M
	c = m.StepsLeft
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	m.StepsLeft = c - 1
	ig = Fn18479(m, ie)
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
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[104]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+uint32(_consts[104]))))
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
	im = Fn5047(m, b+152, bH, 0)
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
	Fn17703(m, b+152, Y, 0, 8952311)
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
	Fn5050(m, b+144, 8389335, b)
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
	iu = Fn5047(m, b+144, bM, 0)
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
	iz = Fn5047(m, b+144, bR, 0)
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
	s = Fn5014(m, i&-8+24)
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
func Fn18483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, fd, n, fe, u, aw, bY, bZ, b0, b1, b2, b3, b4, ax, X, b5 int32
	var ay, b6, b7, b8, P, g, i, q, t, h, f, j, C, H, b9, Q int32
	var az, aA, aB, ca, cb, cc, ff, cd, ce, cf, aC, aD, cg, ch, ci, cj int32
	var Y, ck, cl, aE, Z, cm, cn, aF, co, D, fg, cp, aa, fh, fi, fj int32
	var fk, ab, cq, aG, fl, cr, cs, fm, ct, cu, cv, fn, fo, cw, cx, fp int32
	var R, fq, cy, cz, aH, cA, cB, cC, cD, fr, fs, ft, ac, fu, aI, cE int32
	var cF, cG, cH, I, cI, cJ, cK, aJ, fv, cL, cM, cN, cO, aK, aL, cP int32
	var cQ, cR, w, cS, fw, cT, cU, cV, ad, fx, aM, cW, cX, fy, cY, cZ int32
	var c0, S, ae, c1, af, aN, c2, c3, aO, fz, c4, aP, aQ, fA, c5, fB int32
	var aR, c6, x, c7, ag, c8, ah, c9, da, db, aS, dc, aT, dd, ai, aU int32
	var de, df, dg, dh, fC, fD, aV, fE, aW, fF, di, fG, aX, aY, dj, dk int32
	var aZ, fH, dl, a0, dm, dn, fI, do, fJ, T, dp, fK, dq, a1, dr, E int32
	var a2, ds, dt, a3, du, dv, a4, dw, aj, ak, dx, dy, dz, dA, a5, a6 int32
	var dB, dC, fL, fM, a7, dD, dE, dF, a8, dG, a9, ba, dH, fN, dI, dJ int32
	var fO, dK, fP, bb, fQ, bc, dL, F, dM, fR, dN, fS, dO, dP, al, am int32
	var dQ, dR, dS, dT, bd, be, dU, dV, fT, fU, bf, dW, dX, dY, bg, dZ int32
	var fV, b, e, d0, d1, d2, bh, r, d3, d4, d5, fW, fX, fY, d6, d7 int32
	var fZ, f0, f1, bi, bj, f2, f3, f4, f5, J, d8, K, bk, s, d9, ea int32
	var eb, f6, f7, f8, ec, ed, f9, ga, gb, bl, bm, gc, gd, ge, gf, L int32
	var ee, bn, an, bo, ef, eg, ao, bp, bq, eh, ei, gg, br, bs, bt, ej int32
	var ek, bu, el, v, em, bv, en, eo, gh, gi, ep, eq, er, bw, bx, es int32
	var ap, et, gj, by, eu, bz, ev, ew, bA, ex, aq, ey, bB, ez, gk, eA int32
	var gl, gm, eB, eC, y, gn, gp, gq, gr, bC, gs, gt, eD, eE, eF, ar int32
	var bD, bE, eG, eH, gu, bF, bG, bH, eI, eJ, bI, eK, U, eL, G, gv int32
	var bJ, gw, eM, gx, N, gy, gz, bK, bL, bM, eN, bN, gA, eO, eP, as int32
	var bO, eQ, gB, eR, gC, eS, gD, bP, eT, V, eU, at, gE, eV, gF, gG int32
	var eW, z, bQ, au, eX, gH, bR, eY, gI, eZ, e0, gJ, e1, gK, bS, bT int32
	var O, bU, bV, e2, gL, e3, e4, gM, e5, gN, bW, e6, e7, A, B, e8 int32
	var e9, fa, d, k, o, p, l, bX, fb, fc, av int32
	_, _, _, _, _ = fq, fu, gg, gj, gu
	W = 0
	fd = m.G0
	n = fd - 48
	m.G0 = n
	if l0&1 != 0 {
		goto G
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = l0
	aw = fe
H:
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 0
	bY = *(*int32)(unsafe.Add(a, _consts[105]))
	if bY == 0 {
		goto I
	}
	b0 = bY
J:
	if l1 == 0 {
		av = W
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b1 == 0 {
		av = W
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b2 == 0 {
		av = W
		goto l
	}
	b3 = int32(uint32(aw) >> 16)
	b4 = 12305537
	ax = 1
	X = int32(uint32(aw)>>(uint(ax)%32)) & 32767
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[106]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[106]))))
	*(*int32)(unsafe.Add(a, _consts[105])) = 12305504
	b6 = 2
	b7 = b5 << (uint(b6) % 32)
	b8 = 0
	P = ay << (uint(b6) % 32)
	g = b1
	i = b2
	q = ay
	t = b5
	h = W
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = base.I32_extend8_s(f)
	C = t & 255
	switch C - 192 {
	case 0, 3:
		goto L
	case 1, 2, 4, 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	case 8:
		goto P
	default:
	case 10, 12:
		goto Q
	case 11:
		goto R
	case 16:
		goto S
	case 17:
		goto T
	case 18:
		goto U
	case 24, 25:
		goto V
	case 26:
		goto W
	case 32:
		goto X
	case 40:
		goto Y
	}
	a9 = 1
	if j == 0 {
		goto Z
	}
	if uint32(f) < uint32(b7) {
		b = f
		e = a9
		goto b
	}
	ba = f - b7
	dH = b3 + b4 + ba + int32(uint32(ba)>>2)
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+1)))
	dI = ba << 1 & 6
	dJ = fN << (uint(8-dI) % 32) & 1020
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	dK = dJ | int32(uint32(fO)>>(uint(dI)%32))
	if 256 <= uint32(dJ) {
		goto aa
	}
	bb = dK
ab:
	if bb != 0 {
		b = bb
		e = a9
		goto b
	}
d:
	d = 25
a:
	*(*int32)(unsafe.Add(a, _consts[107])) = d
	fc = -1
ac:
	*(*int32)(unsafe.Add(a, _consts[105])) = b0
	av = fc
l:
	m.G0 = n + 48
	m.StepsLeft = c
	return av
G:
	u = 0
	aw = l0
	goto H
I:
	bZ = 30490640
	*(*int32)(unsafe.Add(a, _consts[105])) = bZ
	b0 = bZ
	goto J
c:
	bX = i - k
	*(*int32)(unsafe.Add(a, uint32(l2))) = bX
	fb = k + g
	*(*int32)(unsafe.Add(a, uint32(l1))) = fb
	if bX != 0 {
		g = fb
		i = bX
		q = o
		t = p
		h = l
		goto K
	}
	fc = l
	goto ac
j:
	k = 3
	o = q
	p = 210
	l = h
	goto c
e:
	d = 1
	goto a
b:
	switch q - 192 {
	case 0, 3:
		bP = q
		goto n
	case 1, 2, 4, 5, 10:
		N = q
		goto o
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	default:
	case 11:
		goto ag
	case 12:
		goto ah
	case 16:
		goto ai
	case 17:
		goto aj
	case 18:
		goto ak
	}
al:
	eW = 1
am:
	z = b
	bQ = eW
	au = h
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bQ == 0 {
		goto an
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if gH == 0 {
		goto e
	}
	if uint32(z) <= 255 {
		goto ao
	}
ap:
	if uint32(q) <= 63 {
		goto aq
	}
ar:
	bQ = 0
	goto p
q:
	bc = f - 129
	if 125 < uint32(bc) {
		goto d
	}
	dL = 28
	if i == 1 {
		d = dL
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if base.B2i32(C == 218)&base.B2i32(uint32(F) <= 160) != 0 {
		goto d
	}
	if F != 127 {
		goto as
	}
at:
	if base.B2i32(C != 216)|base.B2i32(uint32((F-58)&255) < 246) != 0 {
		goto d
	}
	if uint32(i) < 4 {
		d = dL
		goto a
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dN = fR - 129
	if 126 < uint32(dN) {
		goto d
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	dO = fS - 48
	if 9 < uint32(dO) {
		d = 25
		goto a
	}
	dP = 10
	al = 0
	am = (bc*dP+F)*1260 + dN*dP + dO - 60352
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dQ = am - al
	dR = 0
	dS = dR
	dT = dR
	bd = 12310432
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be = 0
	dU = dS
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dV = be + bd
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(dV))))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(dV+2))))
	bf = dU + base.B2i32(uint32(fT-al) <= uint32(dQ)) + base.B2i32(uint32(fU-al) <= uint32(dQ))
	dW = be + 4
	if dW != 380 {
		be = dW
		dU = bf
		goto aw
	}
	dX = dT + 1
	if dX != 126 {
		dS = bf
		dT = dX
		bd = bd + 380
		goto av
	}
	dY = am + 1
	bg = bf + am
	if uint32(dY) <= uint32(bg) {
		al = dY
		am = bg
		goto au
	}
	b = bg
	e = 4
	goto b
ax:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+36))
	b = fQ
	e = D
	goto b
Y:
	if 0 <= j {
		goto ay
	}
	if i == 1 {
		goto az
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	a2 = f - 161
	if uint32(a2) <= 92 {
		goto aA
	}
aB:
	dt = 25
	a3 = f - 129
	du = 69
	if base.B2i32(uint32(du) < uint32(a3))|base.B2i32(a3 == du)&base.B2i32(82 < uint32(E)) != 0 {
		d = dt
		goto a
	}
	dv = E - 65
	if uint32(dv) < 26 {
		a4 = dv
		goto r
	}
	if uint32((E-97)&255) <= 25 {
		goto aC
	}
	if 125 < uint32((E+127)&255) {
		d = dt
		goto a
	}
	a4 = E - 77
r:
	if uint32(j) < 4294967201 {
		goto aD
	}
	dw = a2*84 + 5696
aE:
	aj = 44032
	ak = dw + a4 + 44032
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dx = ak - aj
	dy = 0
	dz = dy
	dA = dy
	a5 = 12412416
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = 0
	dB = dz
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dC = a6 + a5
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(dC))))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(dC+2))))
	a7 = dB + base.B2i32(uint32(fL-aj) <= uint32(dx)) + base.B2i32(uint32(fM-aj) <= uint32(dx))
	dD = a6 + 4
	if dD != 188 {
		a6 = dD
		dB = a7
		goto aH
	}
	dE = dA + 1
	if dE != 93 {
		dz = a7
		dA = dE
		a5 = a5 + 188
		goto aG
	}
	dF = ak + 1
	a8 = a7 + ak
	if uint32(dF) <= uint32(a8) {
		aj = dF
		ak = a8
		goto aF
	}
	b = a8
	e = 2
	goto b
X:
	if 0 <= j {
		goto aI
	}
	if i == 1 {
		goto aJ
	}
	S = 25
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((ae-127)&255) < 34 {
		d = S
		goto a
	}
	c1 = ae + -64
	if 190 < uint32(c1) {
		d = S
		goto a
	}
	if 126 < uint32(ae) {
		goto aK
	}
	af = c1
aL:
	aN = f - 161
	if 89 <= uint32(aN) {
		goto aM
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(aN*314+af<<1)+uint32(_consts[108]))))
	if aN != 39 {
		a1 = 0
		goto s
	}
	dq = af - 58
	if uint32(dq) <= 8 {
		goto aN
	}
aO:
	a1 = 0
s:
	dr = a1 | fK
	if dr == 0 {
		d = S
		goto a
	}
	b = dr
	e = 2
	goto b
V:
	if j < 0 {
		goto q
	}
	b = f
	e = 1
	goto b
W:
	if 0 <= j {
		goto aP
	}
	if uint32(j) < 4294967201 {
		goto d
	}
	goto q
U:
	w = 25
	if j < 0 {
		d = w
		goto a
	}
	if j == 27 {
		goto aQ
	}
	ad = 1
	fx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	switch fx - ad {
	case 0:
		goto aR
	case 1, 2:
		goto aS
	case 3:
		goto aT
	default:
		b = f
		e = ad
		goto b
	}
S:
	if 0 <= j {
		goto aU
	}
	if i == 1 {
		goto aV
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if j == -114 {
		goto aW
	}
	aL = 25
	cP = f - 161
	if 83 < uint32(cP) {
		d = aL
		goto a
	}
	cQ = aK - 161
	if 93 < uint32(cQ) {
		d = aL
		goto a
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cP*188+cQ<<1)+uint32(_consts[109]))))
	if cR == 0 {
		d = aL
		goto a
	}
	b = cR
	e = 2
	goto b
T:
	cH = 1
	if 0 <= j {
		b = f
		e = cH
		goto b
	}
	if uint32((j+95)&255) <= 62 {
		goto aX
	}
	if i == 1 {
		goto aY
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cI = f - 129
	if 31 <= uint32(cI) {
		goto aZ
	}
	cJ = cI
a0:
	cK = cJ << 1
	if uint32((I+-64)&255) <= 94 {
		goto a1
	}
	aJ = I - 159
	fv = base.B2i32(uint32(aJ) < 94)
	if uint32(aJ) < 94 {
		goto a2
	}
	cL = I
a3:
	cM = cK | fv
	cN = cL
a4:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(cM*188+cN<<1)+uint32(_consts[109]))))
	if cO == 0 {
		goto d
	}
	b = cO
	e = 2
	goto b
R:
	cD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cD != 0 {
		k = 0
		o = q
		p = cD
		l = h
		goto c
	}
	if uint32(i) < 4 {
		goto a5
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ac = fr | (fs<<16 | f<<24 | ft<<8)
	fu = base.B2i32(ac == -131072)
	if ac == -131072 {
		goto a6
	}
	aI = 192
a7:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aI
	cE = 4
	if ac == 65279 {
		goto a8
	}
	cF = 0
a9:
	if ac == -131072 {
		goto ba
	}
	cG = cF
bb:
	k = cG
	o = q
	p = aI
	l = h
	goto c
Q:
	cx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cx != 0 {
		k = 0
		o = q
		p = cx
		l = h
		goto c
	}
	if i == 1 {
		goto bc
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	R = fp | f<<8
	fq = base.B2i32(R == 65534)
	if R == 65534 {
		goto bd
	}
	cy = 196
be:
	if R == 65534 {
		goto bf
	}
	cz = 194
bg:
	if C == 204 {
		goto bh
	}
	aH = cz
bi:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aH
	cA = 2
	if R == 65279 {
		goto bj
	}
	cB = 0
bk:
	if R == 65534 {
		goto bl
	}
	cC = cB
bm:
	k = cC
	o = q
	p = aH
	l = h
	goto c
M:
	cq = 28
	if i == 1 {
		d = cq
		goto a
	}
	aG = C & 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(g+aG))))
	cr = fl << 8
	cs = base.B2i32(aG == 0)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(g+cs))))
	ct = cr | fm
	cu = cr & 64512
	if cu != 55296 {
		goto bn
	}
	if C&254 == 196 {
		goto d
	}
	if uint32(i) < 4 {
		d = cq
		goto a
	}
	cv = g + 2
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cv+aG))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cv+cs))))
	cw = fn<<8 | fo - 56320
	if 1023 < uint32(cw) {
		d = 25
		goto a
	}
	b = ct<<10 + cw - 56557568
	e = 4
	goto b
t:
	if base.B2i32(ab&-2048 == 55296)|base.B2i32(1114111 < uint32(ab)) != 0 {
		d = 25
		goto a
	}
	b = ab
	e = 4
	goto b
L:
	if uint32(i) < 4 {
		goto bo
	}
	cp = 3
	aa = C & cp
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g+(aa^1)))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aa+g))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(g+(aa^2)))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(g+(aa^cp)))))
	ab = fh<<16 | fi<<24 | fj<<8 | fk
	goto t
N:
	if uint32(i) < 4 {
		goto bp
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = fg
	goto t
O:
	if j < 0 {
		goto d
	}
	b = f
	e = 1
	goto b
P:
	if 0 <= j {
		goto bq
	}
	H = n + 36
	b9 = n + 40
	if b9 != 0 {
		goto br
	}
	Q = 30491024
bs:
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if g == 0 {
		goto bt
	}
	if i == 0 {
		aF = -2
		goto u
	}
	if az != 0 {
		goto bu
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aB = base.I32_extend8_s(aA)
	if 0 <= aB {
		goto bv
	}
	ca = *(*int32)(unsafe.Add(a, _consts[105]))
	if ca != 0 {
		goto bw
	}
	cb = 30490640
	*(*int32)(unsafe.Add(a, _consts[105])) = cb
	cc = cb
bx:
	ff = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ff == 0 {
		goto by
	}
	cd = aA - 194
	if 50 < uint32(cd) {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd<<2)+uint32(_consts[110])))
	cf = i - 1
	if cf == 0 {
		co = ce
		goto v
	}
	aC = g + 1
	aD = ce
	cg = cf
bz:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	ci = int32(uint32(ch) >> 3)
	if 7 < uint32(ci-16|(aD>>26+ci)) {
		goto m
	}
	cj = 1
	Y = cg - cj
	ck = aD
	cl = ch
	aE = aC + cj
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = cl&255 - 128 | ck<<6
	if 0 <= Z {
		goto bB
	}
	if Y == 0 {
		co = Z
		goto v
	}
	cm = 1
	cn = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if cn < -64 {
		Y = Y - cm
		ck = Z
		cl = cn
		aE = aE + cm
		goto bA
	}
m:
	*(*int32)(unsafe.Add(a, _consts[107])) = 25
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	aF = -1
u:
	D = aF
g:
	switch D + 2 {
	case 0:
		d = 28
		goto a
	case 1:
		goto d
	default:
		goto ax
	}
bq:
	b = f
	e = 1
	goto b
br:
	Q = b9
	goto bs
v:
	*(*int32)(unsafe.Add(a, uint32(Q))) = co
	D = -2
	goto g
bt:
	if az != 0 {
		goto m
	}
	D = 0
	goto g
bu:
	aC = g
	aD = az
	cg = i
	goto bz
bv:
	if H != 0 {
		goto bC
	}
bD:
	D = base.B2i32(aB != 0)
	goto g
bC:
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	goto bD
bw:
	cc = ca
	goto bx
by:
	if H == 0 {
		aF = 1
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB & 57343
	D = 1
	goto g
bB:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if H != 0 {
		goto bE
	}
bF:
	D = i - Y
	goto g
bE:
	*(*int32)(unsafe.Add(a, uint32(H))) = Z
	goto bF
bp:
	d = 28
	goto a
bo:
	d = 28
	goto a
bn:
	if cu == 56320 {
		d = 25
		goto a
	}
	b = ct
	e = 2
	goto b
bc:
	d = 28
	goto a
bd:
	cy = 197
	goto be
bf:
	cz = 193
	goto bg
bh:
	aH = cy
	goto bi
bj:
	cB = cA
	goto bk
bl:
	cC = cA
	goto bm
a5:
	d = 28
	goto a
a6:
	aI = 195
	goto a7
a8:
	cF = cE
	goto a9
ba:
	cG = cE
	goto bb
aX:
	b = f + 65216
	e = cH
	goto b
aY:
	d = 28
	goto a
aZ:
	if f&240 != 224 {
		goto d
	}
	cJ = f - 193
	goto a0
a1:
	if I == 127 {
		goto d
	}
	cM = cK
	cN = I + base.I32_extend8_s(I)>>7 + -64
	goto a4
a2:
	cL = aJ
	goto a3
aU:
	b = f
	e = 1
	goto b
aV:
	d = 28
	goto a
aW:
	if uint32((aK+32)&255) < 193 {
		goto d
	}
	b = aK + 65216
	e = 2
	goto b
aQ:
	if uint32(i) < 3 {
		goto bG
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch cS - 36 {
	case 0, 4:
		goto bH
	default:
		d = w
		goto a
	}
bG:
	d = 28
	goto a
bH:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cS == 36 {
		goto bI
	}
	cT = 0
bJ:
	cU = fw + cT
	switch cU - 66 {
	case 0:
		goto bK
	case 1, 2, 3, 4, 5, 6:
		d = w
		goto a
	case 7:
		goto bL
	case 8:
		goto bM
	default:
	}
	switch cU - 192 {
	case 0:
		goto bN
	default:
		d = w
		goto a
	case 2:
	}
	cV = 3
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cV
	k = cV
	o = q
	p = 210
	l = h
	goto c
bN:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 2
	goto j
bL:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 4
	goto j
bM:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	goto j
bK:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	goto j
bI:
	cT = 128
	goto bJ
aT:
	if uint32((j-96)&255) < 31 {
		d = w
		goto a
	}
	if uint32((j-33)&255) < 94 {
		goto bO
	}
	c0 = f
bP:
	b = c0
	e = ad
	goto b
aS:
	if i == 1 {
		goto bQ
	}
	cX = f - 33
	if 83 < uint32(cX) {
		d = w
		goto a
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cY = fy - 33
	if 93 < uint32(cY) {
		d = w
		goto a
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cX*188+cY<<1)+uint32(_consts[109]))))
	if cZ == 0 {
		d = w
		goto a
	}
	b = cZ
	e = 2
	goto b
aR:
	if j == 92 {
		goto bR
	}
	aM = f
bS:
	if aM == 126 {
		goto bT
	}
	cW = aM
bU:
	b = cW
	e = ad
	goto b
bR:
	aM = 165
	goto bS
bT:
	cW = 8254
	goto bU
bQ:
	d = 28
	goto a
bO:
	c0 = f + 65344
	goto bP
aP:
	b = f
	e = 1
	goto b
aI:
	b = f
	e = 1
	goto b
aJ:
	d = 28
	goto a
aK:
	af = ae - 98
	goto aL
aM:
	c2 = f - 135
	if 119 < uint32(c2) {
		d = S
		goto a
	}
	if uint32(j) < 4294967201 {
		goto bV
	}
	c3 = f - 224
bW:
	aO = af + c3*157
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aO)>>3)&536870910)+uint32(_consts[111]))))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[112]))))
	aP = int32(uint32(fz)>>(uint(aO&15)%32))<<17&131072 | c4
	if aP&196352 == 56320 {
		goto bX
	}
	if aP == 0 {
		d = S
		goto a
	}
	b = aP
	e = 2
	goto b
bV:
	c3 = c2
	goto bW
bX:
	aQ = n + 28
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aQ
	fA = 8855764
	c5 = 12305536
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if fB != 0 {
		goto bY
	}
	aR = c5
bZ:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	x = c5
	c7 = 117
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if c6 == 0 {
		df = x
		goto w
	}
	ag = c6
	c8 = c7
	ah = aR
	c9 = x
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	da = 255
	db = ag | 32
	if base.B2i32(244 < uint32((ag-59)&da))|base.B2i32(228 < uint32((db-124)&da)) != 0 {
		goto b1
	}
	aS = ah + 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dc != 0 {
		ag = dc
		ah = aS
		goto x
	}
	aT = aS
	dd = 32
b2:
	if dd&255 != c8 {
		goto y
	}
	ai = c9 + 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if aU == 0 {
		df = ai
		goto w
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if de != 0 {
		ag = aU
		c8 = de
		ah = aT + 1
		c9 = ai
		goto x
	}
	dg = aU
	dh = ai
b3:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if dg != fC {
		goto y
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if fD != 0 {
		goto b4
	}
	di = x
b5:
	dm = di - 12305535
b6:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = c4&255 + 8388995
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 8
	dn = 16
	m.StepsLeft = c - 1
	fI = Fn18483(m, dm<<(uint(dn)%32)|(X<<(uint(ax)%32)|ax), n+20, n+dn, n+24, n+12)
	a = m.M
	c = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(l4)))
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	T = fJ - aQ
	if uint32(do) < uint32(T) {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T != 0 {
		goto b7
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(l4))) = do - T
	*(*int32)(unsafe.Add(a, uint32(l3))) = dp + T
	k = 2
	o = q
	p = 224
	l = h + base.B2i32(fI != 0)
	goto c
bY:
	aR = fA
	goto bZ
b9:
	dm = -1
	goto b6
y:
	m.StepsLeft = c - 1
	fG = Fn18585(m, x)
	a = m.M
	c = m.StepsLeft
	aX = fG + x
	aY = aX + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dj == 0 {
		goto ca
	}
	dl = aY
	a0 = dj
cb:
	if a0 != 0 {
		x = dl
		c7 = a0
		goto b0
	}
	goto b9
w:
	dg = 0
	dh = df
	goto b3
b1:
	aT = ah
	dd = db
	goto b2
b4:
	aV = x
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	fE = Fn18585(m, aV)
	a = m.M
	c = m.StepsLeft
	aW = fE + aV + 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if fF != 0 {
		aV = aW
		goto cc
	}
	di = aW
	goto b5
ca:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aX+2))))
	if 128 < uint32(dk) {
		goto cd
	}
	aZ = aY + dk*-5 + 322
ce:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	dl = aZ
	a0 = fH
	goto cb
cd:
	aZ = aX + 3
	goto ce
b7:
	base.MemoryCopy(m, dp, aQ, T)
	goto b8
aN:
	if int32(1)<<(uint(dq)%32)&261 != 0 {
		a1 = 131072
		goto s
	}
	goto aO
ay:
	b = f
	e = 1
	goto b
az:
	d = 28
	goto a
cf:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(a2*188+ds<<1)+uint32(_consts[114]))))
	if dG == 0 {
		goto d
	}
	b = dG
	e = 2
	goto b
aA:
	ds = E - 161
	if uint32(ds) < 94 {
		goto cf
	}
	goto aB
aC:
	a4 = E - 71
	goto r
aD:
	dw = a3 * 178
	goto aE
Z:
	b = 0
	e = a9
	goto b
aa:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(dK<<1)+uint32(_consts[115]))))
	bb = fP
	goto ab
cg:
	if base.I32_extend8_s(F) < 0 {
		goto ch
	}
	dZ = dM
ci:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(bc*380+dZ<<1)+uint32(_consts[116]))))
	b = fV
	e = 2
	goto b
as:
	dM = F + -64
	if uint32(dM) < 191 {
		goto cg
	}
	goto at
ch:
	dZ = F - 65
	goto ci
f:
	e8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e8 == 0 {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(e9))) = uint8(A)
	fa = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = e8 - fa
	*(*int32)(unsafe.Add(a, uint32(l3))) = e9 + fa
	k = e
	o = q
	p = t
	l = B
	goto c
k:
	eW = 0
	goto am
n:
	eT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(eT) < 4 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	eU = 3
	at = bP & eU
	gE = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(V+at))) = uint8(gE)
	eV = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = eT - eV
	*(*int32)(unsafe.Add(a, uint32(l3))) = V + eV
	*(*uint8)(unsafe.Add(a, uint32(V+(at^eU)))) = uint8(b)
	gF = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(V+(at^2)))) = uint8(gF)
	gG = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(V+(at^1)))) = uint8(gG)
	k = e
	o = bP
	p = t
	l = h
	goto c
ag:
	bP = 192
	goto n
o:
	gy = base.B2i32(65535 < uint32(b))
	if gy == 0 {
		goto cj
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if N&254 != 196 {
		goto ck
	}
	bL = bK
cl:
	if uint32(bL) < 2 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	eN = N & 1
	if 65535 < uint32(b) {
		goto cm
	}
	bN = b
cn:
	gA = int32(uint32(bN) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bM+eN))) = uint8(gA)
	eO = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = bL - eO
	*(*int32)(unsafe.Add(a, uint32(l3))) = bM + eO
	*(*uint8)(unsafe.Add(a, uint32(bM+base.B2i32(eN == 0)))) = uint8(bN)
	k = e
	o = N
	p = t
	l = h
	goto c
ah:
	N = 196
	goto o
ak:
	if uint32(b) < 128 {
		A = b
		B = h
		goto f
	}
	gm = base.B2i32(b != 165)
	eB = 0
	if gm&base.B2i32(base.B2i32(b == 8254)|base.B2i32(uint32(b-65377) < 63) == eB) == eB {
		goto co
	}
	eE = 28711
	if b == eE {
		U = 17005
		goto z
	}
	eF = 3439
	ar = eE
	bD = 6879
	bE = eF
	eG = eF
	eH = 0
cp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bD == 1 {
		U = 0
		goto z
	}
	gu = base.B2i32(uint32(b) < uint32(ar))
	if uint32(b) < uint32(ar) {
		goto cq
	}
	bF = eG
cr:
	if uint32(b) < uint32(ar) {
		goto cs
	}
	bG = bD - bE
ct:
	bH = 1
	eI = int32(uint32(bG) >> (uint(bH) % 32))
	eJ = bF + eI
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(eJ<<(uint(bH)%32))+uint32(_consts[117]))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bI)>>8)*188+bI&255<<(uint(bH)%32))+uint32(_consts[109]))))
	if b != eK {
		ar = eK
		bD = bG
		bE = eI
		eG = eJ
		eH = bF
		goto cp
	}
	U = bI + 8481
z:
	if U == 0 {
		goto k
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(eL) < 8 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	gv = 10267
	*(*uint16)(unsafe.Add(a, uint32(G)+5)) = uint16(gv)
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(U)
	bJ = 8
	gw = int32(uint32(U) >> (uint(bJ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G)+3)) = uint8(gw)
	eM = 66
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(eM)
	gx = 9243
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(gx)
	*(*uint8)(unsafe.Add(a, uint32(G)+7)) = uint8(eM)
	*(*int32)(unsafe.Add(a, uint32(l4))) = eL - bJ
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + bJ
	k = e
	o = 210
	p = t
	l = h
	goto c
ai:
	if uint32(b) < 128 {
		A = b
		B = h
		goto f
	}
	if uint32(b-65377) <= 62 {
		aq = b - 61760
		goto A
	}
	if b == 28711 {
		aq = 17005
		goto A
	}
	er = 3439
	bw = 6879
	bx = er
	es = 0
	ap = 28711
	et = er
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bw == 1 {
		goto k
	}
	gj = base.B2i32(uint32(b) < uint32(ap))
	if uint32(b) < uint32(ap) {
		goto cv
	}
	by = bw - bx
cw:
	eu = int32(uint32(by) >> 1)
	if uint32(b) < uint32(ap) {
		goto cx
	}
	bz = et
cy:
	ev = eu + bz
	ew = 1
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(ev<<(uint(ew)%32))+uint32(_consts[117]))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bA)>>8)*188+bA&255<<(uint(ew)%32))+uint32(_consts[109]))))
	if b != ex {
		bw = by
		bx = eu
		es = bz
		ap = ex
		et = ev
		goto cu
	}
	aq = bA + 8481
A:
	ey = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(ey) < 2 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	ez = 128
	gk = aq ^ ez
	*(*uint8)(unsafe.Add(a, uint32(bB)+1)) = uint8(gk)
	eA = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = ey - eA
	gl = int32(uint32(aq)>>8) ^ ez
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(l3))) = bB + eA
	k = e
	o = 208
	p = t
	l = h
	goto c
aj:
	if uint32(b) < 128 {
		A = b
		B = h
		goto f
	}
	if b != 8254 {
		goto cz
	}
	A = 126
	B = h + 1
	goto f
ae:
	if uint32(b) < 128 {
		goto al
	}
	goto k
af:
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(bh) <= 3 {
		goto cA
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		goto cB
	}
	if s != 0 {
		goto cC
	}
	ee = 1
cD:
	bn = ee
cE:
	if 4 < uint32(bn) {
		goto d
	}
	an = bn
	bo = s
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bh - an
	*(*int32)(unsafe.Add(a, uint32(l3))) = an + bo
	k = e
	o = 200
	p = t
	l = h
	goto c
ad:
	d0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(d0) < 4 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = b
	d2 = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = d0 - d2
	*(*int32)(unsafe.Add(a, uint32(l3))) = d1 + d2
	k = e
	o = 198
	p = t
	l = h
	goto c
cA:
	r = n + 28
	if r == 0 {
		goto cF
	}
	if r != 0 {
		goto cG
	}
	d8 = 1
cH:
	K = d8
cI:
	if uint32(bh) < uint32(K) {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K == 0 {
		an = K
		bo = bk
		goto B
	}
	base.MemoryCopy(m, bk, r, K)
	an = K
	bo = bk
	goto B
cF:
	K = 0
	goto cI
cG:
	if uint32(b) <= 127 {
		goto cJ
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[105]))
	if d3 != 0 {
		goto cK
	}
	d4 = 30490640
	*(*int32)(unsafe.Add(a, _consts[105])) = d4
	d5 = d4
cL:
	fW = *(*int32)(unsafe.Add(a, uint32(d5)))
	if fW == 0 {
		goto cM
	}
	if uint32(b) <= 2047 {
		goto cN
	}
	if base.B2i32(b&-8192 != 57344)&base.B2i32(55296 <= uint32(b)) == 0 {
		goto cO
	}
	if uint32(b-65536) <= 1048575 {
		goto cP
	}
cQ:
	*(*int32)(unsafe.Add(a, _consts[107])) = 25
	J = -1
h:
	d8 = J
	goto cH
cJ:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(b)
	J = 1
	goto h
cK:
	d5 = d3
	goto cL
cM:
	if b&-128 != 57216 {
		goto cQ
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(b)
	J = 1
	goto h
cN:
	fX = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(fX)
	fY = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(fY)
	J = 2
	goto h
cO:
	d6 = 63
	d7 = 128
	fZ = b&d6 | d7
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(fZ)
	f0 = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(f0)
	f1 = int32(uint32(b)>>6)&d6 | d7
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(f1)
	J = 3
	goto h
cP:
	bi = 63
	bj = 128
	f2 = b&bi | bj
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(f2)
	f3 = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(f3)
	f4 = int32(uint32(b)>>6)&bi | bj
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(f4)
	f5 = int32(uint32(b)>>12)&bi | bj
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(f5)
	J = 4
	goto h
cB:
	bn = 0
	goto cE
cC:
	if uint32(b) <= 127 {
		goto cR
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[105]))
	if d9 != 0 {
		goto cS
	}
	ea = 30490640
	*(*int32)(unsafe.Add(a, _consts[105])) = ea
	eb = ea
cT:
	f6 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if f6 == 0 {
		goto cU
	}
	if uint32(b) <= 2047 {
		goto cV
	}
	if base.B2i32(b&-8192 != 57344)&base.B2i32(55296 <= uint32(b)) == 0 {
		goto cW
	}
	if uint32(b-65536) <= 1048575 {
		goto cX
	}
cY:
	*(*int32)(unsafe.Add(a, _consts[107])) = 25
	L = -1
i:
	ee = L
	goto cD
cR:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b)
	L = 1
	goto i
cS:
	eb = d9
	goto cT
cU:
	if b&-128 != 57216 {
		goto cY
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b)
	L = 1
	goto i
cV:
	f7 = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(f7)
	f8 = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(f8)
	L = 2
	goto i
cW:
	ec = 63
	ed = 128
	f9 = b&ec | ed
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(f9)
	ga = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ga)
	gb = int32(uint32(b)>>6)&ec | ed
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(gb)
	L = 3
	goto i
cX:
	bl = 63
	bm = 128
	gc = b&bl | bm
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(gc)
	gd = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(gd)
	ge = int32(uint32(b)>>6)&bl | bm
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(ge)
	gf = int32(uint32(b)>>12)&bl | bm
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(gf)
	L = 4
	goto i
cZ:
	if uint32(b-65377) <= 62 {
		goto c0
	}
	ef = 28711
	if b == ef {
		v = 17005
		goto C
	}
	eg = 3439
	ao = ef
	bp = 6879
	bq = eg
	eh = eg
	ei = 0
c1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bp == 1 {
		v = 0
		goto C
	}
	gg = base.B2i32(uint32(b) < uint32(ao))
	if uint32(b) < uint32(ao) {
		goto c2
	}
	br = eh
c3:
	if uint32(b) < uint32(ao) {
		goto c4
	}
	bs = bp - bq
c5:
	bt = 1
	ej = int32(uint32(bs) >> (uint(bt) % 32))
	ek = br + ej
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ek<<(uint(bt)%32))+uint32(_consts[117]))))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bu)>>8)*188+bu&255<<(uint(bt)%32))+uint32(_consts[109]))))
	if b != el {
		ao = el
		bp = bs
		bq = ej
		eh = ek
		ei = br
		goto c1
	}
	v = bu + 8481
C:
	if v == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(em) < 2 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	en = 1
	if uint32(v) < 24320 {
		goto c6
	}
	eo = 176
c7:
	gh = int32(uint32(int32(uint32(v)>>8)+en)>>(uint(en)%32)) + eo
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(gh)
	gi = base.I32_div_u_s(v&255, int32(96))
	if v&256 != 0 {
		goto c8
	}
	ep = v + 126
c9:
	*(*uint8)(unsafe.Add(a, uint32(bv)+1)) = uint8(ep)
	eq = 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = bv + eq
	*(*int32)(unsafe.Add(a, uint32(l4))) = em - eq
	k = e
	o = 209
	p = t
	l = h
	goto c
cz:
	if b != 165 {
		goto cZ
	}
	A = 92
	B = h + 1
	goto f
c0:
	A = b - 65216
	B = h
	goto f
c2:
	br = ei
	goto c3
c4:
	bs = bq
	goto c5
c6:
	eo = 112
	goto c7
c8:
	ep = v + gi + 31
	goto c9
cv:
	by = bx
	goto cw
cx:
	bz = es
	goto cy
co:
	eC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(eC) < 7 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	gn = 10267
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(gn)
	if b != 8254 {
		goto da
	}
	gq = 74
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(gq)
	bC = 126
D:
	gs = 10267
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(gs)
	*(*uint8)(unsafe.Add(a, uint32(y)+3)) = uint8(bC)
	gt = 66
	*(*uint8)(unsafe.Add(a, uint32(y)+6)) = uint8(gt)
	eD = 7
	*(*int32)(unsafe.Add(a, uint32(l3))) = y + eD
	*(*int32)(unsafe.Add(a, uint32(l4))) = eC - eD
	k = e
	o = 210
	p = t
	l = h
	goto c
db:
	gr = 73
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(gr)
	bC = b + -64
	goto D
da:
	if b != 165 {
		goto db
	}
	gp = 74
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(gp)
	bC = 92
	goto D
cq:
	bF = eH
	goto cr
cs:
	bG = bE
	goto ct
ck:
	if uint32(bK) < 4 {
		goto e
	}
	eP = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = bK - eP
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = as + eP
	bO = N & 1
	eQ = b - 65536
	gB = int32(uint32(eQ)>>18) | 216
	*(*uint8)(unsafe.Add(a, uint32(as+bO))) = uint8(gB)
	eR = base.B2i32(bO == 0)
	gC = int32(uint32(eQ) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(as+eR))) = uint8(gC)
	eS = as + 2
	gD = int32(uint32(b)>>8)&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(eS+bO))) = uint8(gD)
	*(*uint8)(unsafe.Add(a, uint32(eS+eR))) = uint8(b)
	k = e
	o = N
	p = t
	l = h
	goto c
cj:
	gz = *(*int32)(unsafe.Add(a, uint32(l4)))
	bL = gz
	goto cl
cm:
	bN = 65533
	goto cn
an:
	eX = 1
	z = 42
	bQ = eX
	au = au + eX
	goto p
ao:
	if uint32(z) < uint32(P) {
		bS = z
		goto E
	}
	bR = z - P
	eY = X + b4 + bR + int32(uint32(bR)>>2)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+1)))
	eZ = bR << 1 & 6
	e0 = gI << (uint(8-eZ) % 32) & 1020
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	e1 = e0 | int32(uint32(gJ)>>(uint(eZ)%32))
	if uint32(e0) < 256 {
		bS = e1
		goto E
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(e1<<1)+uint32(_consts[115]))))
	bS = gK
E:
	if z == bS {
		A = z
		B = au
		goto f
	}
	goto ap
aq:
	bT = q << 2 & 252
	O = bT
	bU = b8 - P + bT
	bV = b8 - ay<<3 + bT<<1
dc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(O) < uint32(P) {
		bW = O
		goto F
	}
	e2 = O + (X - P) + int32(uint32(bU)>>2)
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[118]))))
	e3 = bV & 6
	e4 = gL << (uint(8-e3) % 32) & 1020
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[119]))))
	e5 = e4 | int32(uint32(gM)>>(uint(e3)%32))
	if uint32(e4) < 256 {
		bW = e5
		goto F
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(e5<<1)+uint32(_consts[115]))))
	bW = gN
F:
	if z == bW {
		goto dd
	}
	e6 = 1
	e7 = O + e6
	if e7 != 256 {
		O = e7
		bU = bU + e6
		bV = bV + 2
		goto dc
	}
	goto ar
dd:
	A = O
	B = au
	goto f
}
