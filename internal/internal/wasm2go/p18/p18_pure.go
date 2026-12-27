//go:build !arm64 && !amd64

package p18

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p12"
	"unsafe"
)

func Fn5080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fy, lU, c, F, fz, fA, aq, D, fB, fC, fD, h, j, k, l, f int32
	var fE, aC, fF, fG, bX, cO, lV, fH, cP, lW, X, cQ, bY, fI, lX, lY int32
	var fJ, fK, cR, fL, lZ, l5, a3, a4, aD, a5, cS, fM, fN, fO, a6, fP int32
	var cT, cU, fQ, fR, fS, fT, Q, a7, Y, l6, cV, l7, l8, fU, fV, fW int32
	var fX, l9, cW, bZ, cX, fY, fZ, aE, aF, b0, b1, ma, cY, mb, f0, f1 int32
	var mc, f2, f3, md, f4, f5, f6, f7, f8, f9, ga, gb, gc, R, cZ, me int32
	var gd, w, ar, d, i, mf, ge, mg, c0, mh, gf, gg, gh, gi, gj, gk int32
	var gl, gm, c1, c2, gn, gp, c3, c4, mi, gq, as, S, e, c5, b2, gr int32
	var gs, n, aG, gt, gu, c6, b3, g, gv, c7, gw, G, Z, mj, mk, ml int32
	var mm, mn, mo, mp, gx, gy, b4, a8, c8, gz, gA, gB, b5, mq, mr, gC int32
	var c9, ms, b6, da, gD, gE, gF, gG, gH, a9, ba, gI, db, mt, dc, b7 int32
	var gJ, dd, gK, gL, mu, aa, K, ab, ac, ad, de, gM, gN, mv, gO, gP int32
	var gQ, gR, gS, mw, mx, my, gT, gU, aH, gV, df, gW, b8, dg, dh, gX int32
	var mz, mA, gY, mB, gZ, di, dj, bb, dk, p, x, g0, g1, g2, mC, mD int32
	var mE, g3, g4, mF, mG, mH, dl, dm, mI, mJ, mK, mL, aI, g5, b9, dn int32
	var L, mM, g6, do, q, s, g7, g8, g9, mN, mO, mP, ha, hb, mQ, mR int32
	var mS, dp, dq, mT, mU, mV, mW, aJ, hc, dr, ds, mX, mY, at, mZ, hd int32
	var m0, dt, he, ae, aK, ca, hf, hg, hh, hi, bc, hj, du, hk, hl, aL int32
	var bd, dv, m1, dw, hm, m2, m3, dx, m4, hn, dy, m5, m6, cb, m7, m8 int32
	var ho, hp, hq, hr, hs, m9, be, dz, na, dA, ht, nb, nc, dB, hu, nd int32
	var ne, hv, hw, bf, nf, af, hx, hy, dC, ng, nh, hz, hA, hB, hC, hD int32
	var bg, hE, hF, hG, ni, hH, hI, hJ, au, cc, av, cd, nj, hK, H, dD int32
	var hL, nk, bh, dE, bi, nl, aw, hM, hN, nm, bj, hO, hP, nn, hQ, bk int32
	var dF, hR, hS, hT, hU, bl, dG, dH, aM, hV, dI, hW, ce, hX, hY, bm int32
	var bn, hZ, no, np, cf, dJ, dK, dL, nq, h0, ax, h1, aN, h2, h3, bo int32
	var nr, h4, h5, cg, h6, h7, dM, h8, ns, dN, ch, dO, nt, dP, dQ, dR int32
	var h9, dS, ag, N, ia, ib, ic, id, ie, ig, aO, ih, ii, ij, ik, il int32
	var im, in, dT, T, dU, dV, io, ip, iq, ir, is, dW, it, iu, iv, iw int32
	var ix, iy, ay, dX, iz, ci, iA, nu, iB, nv, iC, iD, iE, iF, iG, iH int32
	var dY, bp, iI, aP, cj, iJ, dZ, nw, iK, iL, bq, d0, iM, iN, iO, iP int32
	var iQ, iR, ck, cl, cm, iS, iT, d1, O, E, P, d2, nx, iU, iV, ny int32
	var iW, d3, iX, iY, br, iZ, cn, i0, i1, d4, i2, nz, i3, i4, i5, i6 int32
	var nA, bs, i7, d5, i8, d6, i9, d7, ja, d8, jb, y, aQ, bt, d9, jc int32
	var jd, ea, nB, je, jf, jg, co, jh, ji, jj, eb, jk, jl, nC, jm, ec int32
	var cp, ed, jn, cq, ee, jo, jp, jq, ef, jr, eg, ah, bu, eh, nD, ei int32
	var js, nE, nF, ej, jt, nG, nH, nI, nJ, bv, ek, nK, el, ju, nL, nM int32
	var em, jv, nN, nO, cr, bw, jw, cs, en, jx, jy, jz, nP, ct, jA, jB int32
	var jC, nQ, eo, ep, jD, bx, jE, aR, nR, nS, cu, nT, nU, eq, by, jF int32
	var cv, jG, jH, jI, bz, jJ, jK, nV, jL, jM, er, jN, es, jO, et, nW int32
	var jP, jQ, nX, eu, jR, cw, jS, nY, jT, cx, bA, jU, cy, jV, ev, ew int32
	var jW, nZ, n0, aS, ex, jX, n1, n2, ey, n3, n4, aT, ez, n5, jY, n6 int32
	var cz, jZ, eA, j0, n7, n8, n9, bB, eB, oa, eC, j1, ob, oc, eD, j2 int32
	var od, oe, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, of int32
	var kg, og, kh, bC, ki, oh, kj, bD, cA, kk, cB, kl, eE, eF, km, oi int32
	var oj, eG, kn, ko, eH, ok, kp, kq, bE, ol, bF, eI, bG, kr, ks, az int32
	var kt, om, on, ku, oo, bH, kv, kw, kx, eJ, ky, op, bI, kz, kA, kB int32
	var kC, bJ, kD, kE, kF, oq, eK, kG, kH, kI, kJ, bK, kK, kL, eL, kM int32
	var bL, kN, eM, ai, bM, eN, or, eO, kO, os, ot, eP, kP, ou, ov, ow int32
	var ox, bN, eQ, oy, eR, kQ, oz, oA, eS, kR, oB, oC, oD, oE, aU, eT int32
	var oF, eU, kS, oG, oH, eV, kT, oI, oJ, oK, oL, bO, eW, oM, eX, kU int32
	var oN, oO, eY, kV, oP, oQ, kW, kX, aV, aA, aj, ak, aW, aX, bP, cC int32
	var al, am, eZ, bQ, e0, oR, e1, kY, oS, oT, e2, kZ, oU, oV, oW, oX int32
	var bR, e3, oY, e4, k0, oZ, o0, e5, k1, o1, o2, bS, e6, o3, e7, k2 int32
	var o4, o5, e8, k3, o6, o7, o8, o9, bT, e9, pa, fa, k4, pb, pc, fb int32
	var k5, pd, pe, aY int32
	var pf, pg, ph, k6, fc, k7, k8, fd, k9, cD, la, aZ, cE, lb, fe, ff int64
	var lc, ld, t, cF, o, a0, U, fg, le, lf, lg, lh, li, lj, lk, pi int64
	var pj, pk, pl, cG, cH, ll, lm, I, z, A, fh, ln, pm, pn, lo, lp int64
	var bU, cI, cJ, lq, fi, fj, po, pp, lr, ls, pq, pr, ps, pt, pu, pv int64
	var u, aB, V, fk, lt, lu, pw, fl, lv, fm, px, lw, lx, W, cK, ly int64
	var lz, lA, cL, J, fn, lB, a1, an, fo, lC, fp, lD, lE, lF, lG, lH int64
	var fq, fr, lI, lJ, ao, ap, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int64
	var pI, pJ, pK, pL, lK, lL, bV, bW, lM, pM, pN, pO, pP, pQ, pR, pS int64
	var pT, pU, pV, pW, pX, fs, ft, a2, cM, cN, lN, fu, fv, lO, pY, lP int64
	var pZ, lQ, lR, p0, p1, p2, p3, p4, p5, v, B, r, fw, lS, C, fx int64
	var lT int64
	_, _, _ = ma, nj, nx
	fy = 0
	lU = m.G0
	c = lU - 8128
	m.G0 = c
	F = c + 448
	fz = c + 447
	fA = F | 8
	aq = F | 9
	D = c + 408
	fB = l1
	fC = fy
	fD = fy
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = fB
	j = 0
	k = fC
	l = fD
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k^2147483647 < j {
		goto c
	}
	f = j + k
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fE != 0 {
		goto ay
	}
	if l0 != 0 {
		aY = f
		goto i
	}
	if l == 0 {
		goto az
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if f4 == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn5081(m, l3+16, f4, l2)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f5 == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn5081(m, l3+32, f5, l2)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if f6 == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn5081(m, l3+48, f6, l2)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if f7 == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn5081(m, l3 - -64, f7, l2)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if f8 == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn5081(m, l3+80, f8, l2)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if f9 == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn5081(m, l3+96, f9, l2)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if ga == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn5081(m, l3+112, ga, l2)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gb == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn5081(m, l3+128, gb, l2)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gc == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn5081(m, l3+144, gc, l2)
	a = m.M
	b = m.StepsLeft
	aY = 1
i:
	m.G0 = c + 8128
	m.StepsLeft = b
	return aY
n:
	aY = -1
	goto i
aJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 61
	goto n
c:
	goto aJ
f:
	bP = aV - aA
	if bP < ak {
		goto aK
	}
	cC = bP
aL:
	if aj^2147483647 < cC {
		goto c
	}
	al = aj + cC
	if al < d {
		goto aM
	}
	am = al
aN:
	if uint32(fI) < uint32(am) {
		goto c
	}
	eZ = aW & 73728
	if eZ|base.B2i32(d <= al) != 0 {
		goto F
	}
	bQ = am - al
	e0 = 256
	oR = base.B2i32(uint32(bQ) < uint32(e0))
	if uint32(bQ) < uint32(e0) {
		goto aO
	}
	e1 = e0
aP:
	if e1 != 0 {
		goto aQ
	}
aR:
	if oR == 0 {
		goto aS
	}
	kZ = bQ
aT:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oU&32 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+496, kZ, l0)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
F:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oW&32 == 0 {
		goto aU
	}
aV:
	if base.B2i32(eZ != 65536)|base.B2i32(d <= al) != 0 {
		goto G
	}
	bR = am - al
	e3 = 256
	oY = base.B2i32(uint32(bR) < uint32(e3))
	if uint32(bR) < uint32(e3) {
		goto aW
	}
	e4 = e3
aX:
	if e4 != 0 {
		goto aY
	}
aZ:
	if oY == 0 {
		goto a0
	}
	k1 = bR
a1:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o1&32 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+496, k1, l0)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
G:
	if ak <= bP {
		goto H
	}
	bS = cC - bP
	e6 = 256
	o3 = base.B2i32(uint32(bS) < uint32(e6))
	if uint32(bS) < uint32(e6) {
		goto a2
	}
	e7 = e6
a3:
	if e7 != 0 {
		goto a4
	}
a5:
	if o3 == 0 {
		goto a6
	}
	k3 = bS
a7:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o6&32 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+496, k3, l0)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
H:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o8&32 == 0 {
		goto a8
	}
a9:
	if base.B2i32(eZ != 8192)|base.B2i32(d <= al) != 0 {
		h = n
		j = am
		k = f
		l = i
		goto b
	}
	bT = am - al
	e9 = 256
	pa = base.B2i32(uint32(bT) < uint32(e9))
	if uint32(bT) < uint32(e9) {
		goto ba
	}
	fa = e9
bb:
	if fa != 0 {
		goto bc
	}
bd:
	if pa == 0 {
		goto be
	}
	k5 = bT
bf:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pd&32 != 0 {
		h = n
		j = am
		k = f
		l = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+496, k5, l0)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	h = n
	j = am
	k = f
	l = i
	goto b
I:
	*(*uint8)(unsafe.Add(a, uint32(c)+407)) = uint8(kX)
	aV = D
	aA = c + 407
	aj = 0
	ak = 1
	aW = b3
	aX = 8412503
	goto f
J:
	j4 = 26
	j5 = aK + G<<(uint(j4)%32)>>31&9
	if uint32(j4) < uint32(e) {
		fs = z
		ft = I
		goto K
	}
	j6 = 27 - e
	j7 = j6 & 7
	if j7 == 0 {
		goto bg
	}
	j8 = e - 27
	j9 = j7
	lE = 4612530443357519872
	lF = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn18611(m, c+240, lF, lE, 0, 4612530443357519872)
	a = m.M
	b = m.StepsLeft
	ka = 1
	kb = j8 + ka
	lG = *(*int64)(unsafe.Add(a, uint32(c)+248))
	lH = *(*int64)(unsafe.Add(a, uint32(c)+240))
	kc = j9 - ka
	if kc != 0 {
		j8 = kb
		j9 = kc
		lE = lG
		lF = lH
		goto bh
	}
	kd = 0 - kb
	fq = lG
	fr = lH
bi:
	if uint32(e) <= 19 {
		goto bj
	}
	bV = fq
	bW = fr
bk:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	if of == 45 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn18603(m, c+96, I, z, bW, bV)
	a = m.M
	b = m.StepsLeft
	ki = c + 80
	pS = *(*int64)(unsafe.Add(a, uint32(c)+96))
	pT = *(*int64)(unsafe.Add(a, uint32(c)+104))
	oh = m.G0
	kj = 16
	bD = oh - kj
	m.G0 = bD
	m.StepsLeft = b - 1
	Fn18603(m, bD, pS, pT, bW, bV^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	pU = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	pV = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(ki))) = pV
	*(*int64)(unsafe.Add(a, uint32(ki)+8)) = pU
	m.G0 = bD + kj
	pW = *(*int64)(unsafe.Add(a, uint32(c)+88))
	pX = *(*int64)(unsafe.Add(a, uint32(c)+80))
	fs = pW
	ft = pX
K:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if cA != 0 {
		goto bm
	}
	oj = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(oj)
	eG = fz
bn:
	kn = 2
	ko = ae | kn
	eH = eG - kn
	ok = G + 15
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(ok)
	if cA < 0 {
		goto bo
	}
	kp = 43
bp:
	*(*uint8)(unsafe.Add(a, uint32(eG-1))) = uint8(kp)
	kq = 0
	bE = c + 448
	a2 = fs
	cM = ft
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = m.G0
	bF = ol - 16
	m.G0 = bF
	eI = base.I32_wrap_i64(int64(uint64(a2)>>48)) & 32767
	if uint32(eI) < 16383 {
		az = 0
		goto L
	}
	if uint32(eI-16415) <= 4294967263 {
		az = base.I32_wrap_i64(a2>>63) ^ 2147483647
		goto L
	}
	cN = a2&281474976710655 | 281474976710656
	bG = 16495 - eI
	if bG&64 != 0 {
		goto br
	}
	if bG == 0 {
		fu = cM
		fv = cN
		goto M
	}
	lN = base.I64_extend_i32_u(bG)
	fu = cN<<(uint(base.I64_extend_i32_u(64-bG))%64) | int64(uint64(cM)>>(uint(lN)%64))
	fv = int64(uint64(cN) >> (uint(lN) % 64))
M:
	*(*int64)(unsafe.Add(a, uint32(bF))) = fu
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = fv
	kr = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 0 <= a2 {
		goto bs
	}
	ks = 0 - kr
bt:
	az = ks
L:
	kt = 16
	m.G0 = bF + kt
	om = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[1]))))
	on = om | G&32
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(on)
	ku = c + 32
	oo = m.G0
	bH = oo - kt
	m.G0 = bH
	if az != 0 {
		goto bu
	}
	lQ = 0
	lR = 0
bv:
	*(*int64)(unsafe.Add(a, uint32(ku))) = lR
	*(*int64)(unsafe.Add(a, uint32(ku)+8)) = lQ
	m.G0 = bH + 16
	eJ = 16
	ky = c + eJ
	p0 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	p1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	op = m.G0
	bI = op - eJ
	m.G0 = bI
	m.StepsLeft = b - 1
	Fn18603(m, bI, cM, a2, p0, p1^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	p2 = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	p3 = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(ky))) = p3
	*(*int64)(unsafe.Add(a, uint32(ky)+8)) = p2
	m.G0 = bI + eJ
	p4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	p5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	v = 0
	m.StepsLeft = b - 1
	Fn18611(m, c, p4, p5, v, 4612530443357519872)
	a = m.M
	b = m.StepsLeft
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fw = r & 9223372036854775807
	lS = 9223090561878065152
	if fw == lS {
		goto bw
	}
	kz = base.B2i32(uint64(lS) < uint64(fw))
bx:
	if kz != 0 {
		kC = 1
		goto by
	}
	if B|v|(fw|0) == 0 {
		goto bz
	}
	if 0 <= r&v {
		goto bA
	}
	if r == v {
		goto bB
	}
	kB = base.B2i32(v < r)
bC:
	if kB != 0 {
		goto bD
	}
	kC = base.B2i32(B^v|(r^v) != 0)
by:
	bJ = kC
o:
	kD = 0
	kE = 1
	kF = bE + kE
	if base.B2i32(g&8 == kq)&base.B2i32(e <= kq)&base.B2i32(bJ == kD)|base.B2i32(kF-(c+448) != kE) == kD {
		goto bE
	}
	eK = kF
bF:
	C = 0
	fx = r & 9223372036854775807
	lT = 9223090561878065152
	if fx == lT {
		goto bG
	}
	kG = base.B2i32(uint64(lT) < uint64(fx))
bH:
	if kG != 0 {
		kJ = 1
		goto bI
	}
	if B|C|(fx|0) == 0 {
		goto bJ
	}
	if 0 <= r&C {
		goto bK
	}
	if r == C {
		goto bL
	}
	kI = base.B2i32(C < r)
bM:
	if kI != 0 {
		goto bN
	}
	kJ = base.B2i32(B^C|(r^C) != 0)
bI:
	bK = kJ
p:
	if bK != 0 {
		bE = eK
		a2 = r
		cM = B
		goto bq
	}
	kK = F - eH
	kL = kK + ko
	if 2147483645-kL < e {
		goto c
	}
	eL = g & 73728
	kM = 2
	bL = eK - (c + 448)
	if bL-kM < e {
		goto bO
	}
	kN = bL
bP:
	if e != 0 {
		goto bQ
	}
	eM = bL
bR:
	ai = eM + kL
	if eL|base.B2i32(d <= ai) != 0 {
		goto N
	}
	bM = d - ai
	eN = 256
	or = base.B2i32(uint32(bM) < uint32(eN))
	if uint32(bM) < uint32(eN) {
		goto bS
	}
	eO = eN
bT:
	if eO != 0 {
		goto bU
	}
bV:
	if or == 0 {
		goto bW
	}
	kP = bM
bX:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ou&32 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, kP, l0)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
N:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ow&32 == 0 {
		goto bY
	}
bZ:
	if base.B2i32(eL != 65536)|base.B2i32(d <= ai) != 0 {
		goto O
	}
	bN = d - ai
	eQ = 256
	oy = base.B2i32(uint32(bN) < uint32(eQ))
	if uint32(bN) < uint32(eQ) {
		goto b0
	}
	eR = eQ
b1:
	if eR != 0 {
		goto b2
	}
b3:
	if oy == 0 {
		goto b4
	}
	kR = bN
b5:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oB&32 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, kR, l0)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
O:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oD&32 == 0 {
		goto b6
	}
b7:
	aU = eM - bL
	if aU <= 0 {
		goto P
	}
	eT = 256
	oF = base.B2i32(uint32(aU) < uint32(eT))
	if uint32(aU) < uint32(eT) {
		goto b8
	}
	eU = eT
b9:
	if eU != 0 {
		goto ca
	}
cb:
	if oF == 0 {
		goto cc
	}
	kT = aU
cd:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oI&32 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, kT, l0)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
P:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oK&32 == 0 {
		goto ce
	}
cf:
	if base.B2i32(eL != 8192)|base.B2i32(d <= ai) != 0 {
		goto Q
	}
	bO = d - ai
	eW = 256
	oM = base.B2i32(uint32(bO) < uint32(eW))
	if uint32(bO) < uint32(eW) {
		goto cg
	}
	eX = eW
ch:
	if eX != 0 {
		goto ci
	}
cj:
	if oM == 0 {
		goto ck
	}
	kV = bO
cl:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oP&32 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, kV, l0)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
Q:
	if ai < d {
		goto cm
	}
	kW = ai
cn:
	h = n
	j = kW
	k = f
	l = i
	goto b
x:
	if base.B2i32(eg != 8192)|base.B2i32(d <= ah) != 0 {
		goto R
	}
	bB = d - ah
	eB = 256
	oa = base.B2i32(uint32(bB) < uint32(eB))
	if uint32(bB) < uint32(eB) {
		goto co
	}
	eC = eB
cp:
	if eC != 0 {
		goto cq
	}
cr:
	if oa == 0 {
		goto cs
	}
	j2 = bB
ct:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if od&32 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, j2, l0)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
R:
	if ah < d {
		goto cu
	}
	j3 = ah
cv:
	h = n
	j = j3
	k = f
	l = i
	goto b
cw:
	if y < 0 {
		eA = y
		goto S
	}
	if uint32(O) < uint32(P) {
		goto cx
	}
	jT = O + 4
cy:
	cx = O
	bA = y
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cx)))
	if jU != 0 {
		goto cA
	}
	n0 = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+456)) = uint8(n0)
	aS = fA
cB:
	if O != cx {
		goto cC
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n1&32 == 0 {
		goto cD
	}
cE:
	ey = aS + 1
	if bA|bt == 0 {
		aT = ey
		goto q
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n3&32 != 0 {
		aT = ey
		goto q
	}
	m.StepsLeft = b - 1
	Fn18550(m, 8903129, 1, l0)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	aT = ey
q:
	ez = aq - aT
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n5&32 == 0 {
		goto cF
	}
cG:
	cz = bA - ez
	jZ = cx + 4
	if uint32(jT) <= uint32(jZ) {
		eA = cz
		goto S
	}
	if 0 <= cz {
		cx = jZ
		bA = cz
		goto cz
	}
	eA = cz
S:
	j0 = 18
	m.StepsLeft = b - 1
	Fn5082(m, l0, 48, eA+j0, j0, 0)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n8&32 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn18550(m, ef, F-ef, l0)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	goto x
cH:
	aV = D
	aA = h
	aj = 0
	ak = e
	aW = g
	aX = 8412503
	goto f
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	goto n
j:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if mf != 46 {
		goto cI
	}
	ge = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	if ge == 42 {
		goto cJ
	}
	gk = w + 1
	gl = ge - 48
	if 9 < uint32(gl) {
		goto cK
	}
	gm = gk
	c1 = 0
	c2 = gl
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c1) <= 214748364 {
		goto cM
	}
	c3 = -1
cN:
	c4 = gm + 1
	mi = int32(*(*int8)(unsafe.Add(a, uint32(c4))))
	gq = mi - 48
	if uint32(gq) < 10 {
		gm = c4
		c1 = c3
		c2 = gq
		goto cL
	}
	as = c4
	S = 1
	e = c3
h:
	c5 = as
	b2 = 0
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*int8)(unsafe.Add(a, uint32(c5))))
	if uint32(gr-123) < 4294967238 {
		goto g
	}
	gs = 1
	n = c5 + gs
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b2*58+gr)+uint32(_consts[2]))))
	if uint32((aG-gs)&255) < 8 {
		c5 = n
		b2 = aG
		goto cO
	}
	if aG != 27 {
		goto cP
	}
	if 0 <= aD {
		goto g
	}
	gu = 0
	if l0 == gu {
		h = n
		j = gu
		k = f
		l = i
		goto b
	}
T:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c6&32 != 0 {
		goto n
	}
	b3 = ar & -65537
	if ar&8192 != 0 {
		goto cQ
	}
	g = ar
cR:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	c7 = base.I32_extend8_s(gv)
	if gv&15 == 3 {
		goto cS
	}
	gw = c7
cT:
	if b2 != 0 {
		goto cU
	}
	G = c7
cV:
	switch G - 65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto cW
	default:
		goto cH
	case 2:
		goto cX
	case 18:
		goto cY
	case 23, 55:
		b4 = e
		a8 = g
		c8 = G
		goto U
	case 34:
		goto cZ
	case 35, 40:
		goto c0
	case 44:
		goto c1
	case 45:
		goto c2
	case 46:
		goto c3
	case 47:
		goto c4
	case 50:
		goto c5
	case 52:
		goto c6
	}
ay:
	aC = h
	fF = fE
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = fF & 255
	if fG != 0 {
		goto c8
	}
	X = aC
	cQ = aC
V:
	bY = cQ - h
	fI = f ^ 2147483647
	if fI < bY {
		goto c
	}
	if l0 == 0 {
		goto W
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lX&32 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn18550(m, h, bY, l0)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
W:
	if bY != 0 {
		h = X
		j = bY
		k = f
		goto b
	}
	fJ = X + 1
	fK = -1
	cR = int32(*(*int8)(unsafe.Add(a, uint32(X)+1)))
	fL = cR - 48
	if 9 < uint32(fL) {
		a3 = fJ
		a4 = cR
		aD = fK
		a5 = l
		goto X
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if lZ != 36 {
		a3 = fJ
		a4 = cR
		aD = fK
		a5 = l
		goto X
	}
	l5 = int32(*(*int8)(unsafe.Add(a, uint32(X)+3)))
	a3 = X + 3
	a4 = l5
	aD = fL
	a5 = 1
X:
	cS = 0
	fM = a4 - 32
	if 31 < uint32(fM) {
		goto c9
	}
	fN = int32(1) << (uint(fM) % 32)
	if fN&75913 == 0 {
		goto da
	}
	fO = fN
	a6 = a3 + 1
	fP = cS
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = fO | fP
	cU = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	fQ = 32
	fR = cU - fQ
	if uint32(fQ) <= uint32(fR) {
		Q = a6
		a7 = cU
		Y = cT
		goto y
	}
	fS = 1
	fT = fS << (uint(fR) % 32)
	if fT&75913 != 0 {
		fO = fT
		a6 = a6 + fS
		fP = cT
		goto db
	}
	Q = a6
	a7 = cU
	Y = cT
y:
	if a7 == 42 {
		goto dc
	}
	fY = 0
	fZ = a7 - 48
	if 9 < uint32(fZ) {
		w = Q
		ar = Y
		d = fY
		i = a5
		goto j
	}
	aE = Q
	aF = fZ
	b0 = fY
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b0) <= 214748364 {
		goto dd
	}
	mc = int32(*(*int8)(unsafe.Add(a, uint32(aE)+1)))
	f2 = mc - 48
	if uint32(f2) < 10 {
		aE = aE + 1
		aF = f2
		b0 = -1
		goto Y
	}
	goto c
de:
	f3 = aC + 1
	md = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	aC = f3
	fF = md
	goto c7
c8:
	if fG != 37 {
		goto de
	}
	bX = aC
	cO = aC
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if lV != 37 {
		X = bX
		cQ = cO
		goto V
	}
	fH = cO + 1
	cP = bX + 2
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if lW == 37 {
		bX = cP
		cO = fH
		goto df
	}
	X = cP
	cQ = fH
	goto V
a:
	m.StepsLeft = b
	return 0
c9:
	Q = a3
	a7 = a4
	Y = cS
	goto y
da:
	Q = a3
	a7 = a4
	Y = cS
	goto y
dc:
	l6 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+1)))
	cV = l6 - 48
	if 9 < uint32(cV) {
		goto Z
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if l7 != 36 {
		goto Z
	}
	if l0 == 0 {
		goto dg
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(l3+cV<<4)))
	fU = l8
dh:
	cW = Q + 3
	bZ = fU
	cX = 1
di:
	if 0 <= bZ {
		w = cW
		ar = Y
		d = bZ
		i = cX
		goto j
	}
	w = cW
	ar = Y | 8192
	d = 0 - bZ
	i = cX
	goto j
Z:
	if a5 != 0 {
		goto g
	}
	fV = Q + 1
	if l0 == 0 {
		goto dj
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fX + 4
	l9 = *(*int32)(unsafe.Add(a, uint32(fX)))
	cW = fV
	bZ = l9
	cX = 0
	goto di
dg:
	*(*int32)(unsafe.Add(a, uint32(l4+cV<<2))) = 10
	fU = 0
	goto dh
dj:
	fW = 0
	w = fV
	ar = Y
	d = fW
	i = fW
	goto j
dd:
	b1 = b0 * 10
	ma = base.B2i32(uint32(b1^2147483647) < uint32(aF))
	if uint32(b1^2147483647) < uint32(aF) {
		goto dk
	}
	cY = b1 + aF
dl:
	mb = int32(*(*int8)(unsafe.Add(a, uint32(aE)+1)))
	f0 = aE + 1
	f1 = mb - 48
	if uint32(f1) < 10 {
		aE = f0
		aF = f1
		b0 = cY
		goto Y
	}
	if uint32(b1^2147483647) < uint32(aF) {
		goto c
	}
	w = f0
	ar = Y
	d = cY
	i = a5
	goto j
dk:
	cY = -1
	goto dl
az:
	aY = 0
	goto i
d:
	cZ = R << 2
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = *(*int32)(unsafe.Add(a, uint32(cZ+l4)))
	if me != 0 {
		goto g
	}
	gd = cZ + 4
	if gd != 40 {
		cZ = gd
		goto dm
	}
	aY = 1
	goto i
aA:
	R = 1
	goto d
aB:
	R = 2
	goto d
aC:
	R = 3
	goto d
aD:
	R = 4
	goto d
aE:
	R = 5
	goto d
aF:
	R = 6
	goto d
aG:
	R = 7
	goto d
aH:
	R = 8
	goto d
aI:
	R = 9
	goto d
cI:
	as = w
	S = 0
	e = -1
	goto h
cJ:
	mg = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	c0 = mg - 48
	if 9 < uint32(c0) {
		goto aa
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if mh != 36 {
		goto aa
	}
	if l0 == 0 {
		goto dn
	}
	gf = 4
	gg = *(*int32)(unsafe.Add(a, uint32(l3+c0<<(uint(gf)%32))))
	as = w + gf
	S = base.B2i32(0 <= gg)
	e = gg
	goto h
aa:
	if i != 0 {
		goto g
	}
	gh = w + 2
	if l0 == 0 {
		goto do
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gi + 4
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	as = gh
	S = base.B2i32(0 <= gj)
	e = gj
	goto h
dn:
	*(*int32)(unsafe.Add(a, uint32(l4+c0<<2))) = 10
	as = w + 4
	S = 1
	e = 0
	goto h
do:
	as = gh
	S = 1
	e = 0
	goto h
cK:
	as = gk
	S = 1
	e = 0
	goto h
cM:
	gn = c1 * 10
	if uint32(gn^2147483647) < uint32(c2) {
		goto dp
	}
	gp = gn + c2
dq:
	c3 = gp
	goto cN
dp:
	gp = -1
	goto dq
cP:
	if aG == 0 {
		goto g
	}
	if 0 <= aD {
		goto dr
	}
	if l0 == 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	Fn5081(m, c+416, aG, l2)
	a = m.M
	b = m.StepsLeft
	goto T
dr:
	if l0 != 0 {
		gt = l3 + aD<<4
		pf = *(*int64)(unsafe.Add(a, uint32(gt)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+424)) = pf
		pg = *(*int64)(unsafe.Add(a, uint32(gt)))
		*(*int64)(unsafe.Add(a, uint32(c)+416)) = pg
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aD<<2))) = aG
	fB = n
	fC = f
	fD = i
	goto ax
ds:
	aY = 0
	goto i
cQ:
	g = b3
	goto cR
cW:
	m0 = base.B2i32(e < 0)
	if S&m0 != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+416))
	cF = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = 0
	if cF < 0 {
		goto dt
	}
	if g&2048 != 0 {
		goto du
	}
	dt = g & 1
	if dt != 0 {
		goto dv
	}
	he = 8412518
dw:
	ae = dt
	aK = he
	o = cF
	ca = base.B2i32(dt == 0)
ab:
	a0 = 0
	U = 9223090561878065152
	fg = o & 9223372036854775807
	if fg == U {
		goto dx
	}
	hf = base.B2i32(uint64(U) < uint64(fg))
dy:
	if hf != 0 {
		hi = 1
		goto dz
	}
	if t|a0|(fg|9223090561878065152) == 0 {
		goto dA
	}
	if 0 <= o&U {
		goto dB
	}
	if o == U {
		goto dC
	}
	hh = base.B2i32(U < o)
dD:
	if hh != 0 {
		goto dE
	}
	hi = base.B2i32(t^a0|(o^U) != 0)
dz:
	bc = hi
r:
	le = 9223090561878065152
	lf = o & 9223372036854775807
	if lf == le {
		goto dF
	}
	hj = base.B2i32(uint64(le) < uint64(lf))
dG:
	du = 0
	if base.B2i32(hj|0 == du)&base.B2i32(bc != du) == du {
		goto dH
	}
	hw = c + 352
	bf = c + 492
	nf = m.G0
	af = nf - 32
	m.G0 = af
	hx = base.I32_wrap_i64(int64(uint64(o) >> 48))
	hy = 32767
	dC = hx & hy
	if dC == hy {
		cG = t
		cH = o
		goto z
	}
	if dC == 0 {
		goto dI
	}
	hz = 16382
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC - hz
	cG = t
	cH = o&281474976710655 | base.I64_extend_i32_u(hx&32768|hz)<<48
z:
	*(*int64)(unsafe.Add(a, uint32(hw))) = cG
	*(*int64)(unsafe.Add(a, uint32(hw)+8)) = cH
	m.G0 = af + 32
	ll = *(*int64)(unsafe.Add(a, uint32(c)+352))
	lm = *(*int64)(unsafe.Add(a, uint32(c)+360))
	m.StepsLeft = b - 1
	Fn18603(m, c+336, ll, lm, ll, lm)
	a = m.M
	b = m.StepsLeft
	I = *(*int64)(unsafe.Add(a, uint32(c)+336))
	z = *(*int64)(unsafe.Add(a, uint32(c)+344))
	A = 0
	fh = z & 9223372036854775807
	ln = 9223090561878065152
	if fh == ln {
		goto dJ
	}
	hA = base.B2i32(uint64(ln) < uint64(fh))
dK:
	if hA != 0 {
		hD = 1
		goto dL
	}
	if I|A|(fh|0) == 0 {
		goto dM
	}
	if 0 <= z&A {
		goto dN
	}
	if z == A {
		goto dO
	}
	hC = base.B2i32(A < z)
dP:
	if hC != 0 {
		goto dQ
	}
	hD = base.B2i32(I^A|(z^A) != 0)
dL:
	bg = hD
s:
	if bg != 0 {
		goto dR
	}
	hG = G | 32
	if hG == 97 {
		goto J
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if e < 0 {
		goto dS
	}
	hH = e
dT:
	au = ni
	cc = hG
	lo = z
	lp = I
	av = hH
dU:
	cd = 0
	nj = base.B2i32(au < cd)
	if au < cd {
		goto dV
	}
	hK = 6912
dW:
	H = c + 496 + hK
	dD = H
	bU = lo
	cI = lp
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = 0
	nk = m.G0
	bh = nk - 16
	m.G0 = bh
	if bU < 0 {
		aw = hL
		goto A
	}
	dE = base.I32_wrap_i64(int64(uint64(bU)>>48)) & 32767
	if uint32(dE) < 16383 {
		aw = hL
		goto A
	}
	if uint32(dE-16415) < 4294967264 {
		aw = -1
		goto A
	}
	cJ = bU&281474976710655 | 281474976710656
	bi = 16495 - dE
	if bi&64 != 0 {
		goto dY
	}
	if bi == 0 {
		fi = cI
		fj = cJ
		goto ac
	}
	lq = base.I64_extend_i32_u(bi)
	fi = cJ<<(uint(base.I64_extend_i32_u(64-bi))%64) | int64(uint64(cI)>>(uint(lq)%64))
	fj = int64(uint64(cJ) >> (uint(lq) % 64))
ac:
	*(*int64)(unsafe.Add(a, uint32(bh))) = fi
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = fj
	nl = *(*int32)(unsafe.Add(a, uint32(bh)))
	aw = nl
A:
	hM = 16
	m.G0 = bh + hM
	*(*int32)(unsafe.Add(a, uint32(dD))) = aw
	hN = c + 304
	nm = m.G0
	bj = nm - hM
	m.G0 = bj
	if aw != 0 {
		goto dZ
	}
	lr = 0
	ls = 0
d0:
	*(*int64)(unsafe.Add(a, uint32(hN))) = ls
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = lr
	m.G0 = bj + 16
	hP = c + 288
	pq = *(*int64)(unsafe.Add(a, uint32(c)+304))
	pr = *(*int64)(unsafe.Add(a, uint32(c)+312))
	nn = m.G0
	hQ = 16
	bk = nn - hQ
	m.G0 = bk
	m.StepsLeft = b - 1
	Fn18603(m, bk, cI, bU, pq, pr^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	ps = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	pt = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(hP))) = pt
	*(*int64)(unsafe.Add(a, uint32(hP)+8)) = ps
	m.G0 = bk + hQ
	pu = *(*int64)(unsafe.Add(a, uint32(c)+288))
	pv = *(*int64)(unsafe.Add(a, uint32(c)+296))
	u = 0
	m.StepsLeft = b - 1
	Fn18611(m, c+272, pu, pv, u, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	dF = dD + 4
	aB = *(*int64)(unsafe.Add(a, uint32(c)+272))
	V = *(*int64)(unsafe.Add(a, uint32(c)+280))
	fk = V & 9223372036854775807
	lt = 9223090561878065152
	if fk == lt {
		goto d1
	}
	hR = base.B2i32(uint64(lt) < uint64(fk))
d2:
	if hR != 0 {
		hU = 1
		goto d3
	}
	if aB|u|(fk|0) == 0 {
		goto d4
	}
	if 0 <= V&u {
		goto d5
	}
	if V == u {
		goto d6
	}
	hT = base.B2i32(u < V)
d7:
	if hT != 0 {
		goto d8
	}
	hU = base.B2i32(aB^u|(V^u) != 0)
d3:
	bl = hU
t:
	if bl != 0 {
		dD = dF
		bU = V
		cI = aB
		goto dX
	}
	if au <= 0 {
		goto d9
	}
	dG = dF
	dH = au
	aM = H
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = 29
	if uint32(hV) <= uint32(dH) {
		goto eb
	}
	dI = dH
ec:
	hW = dG - 4
	if uint32(hW) < uint32(aM) {
		bm = aM
		goto ad
	}
	ce = hW
	lu = 0
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pw = int64(*(*uint32)(unsafe.Add(a, uint32(ce))))
	fl = pw<<(uint(base.I64_extend_i32_u(dI))%64) + lu
	lv = 1000000000
	fm = base.I64_div_u_s(fl, lv)
	px = fl - fm*lv
	*(*uint32)(unsafe.Add(a, uint32(ce))) = uint32(px)
	hX = ce - 4
	if uint32(aM) <= uint32(hX) {
		ce = hX
		lu = fm
		goto ed
	}
	if uint64(fl) < 1000000000 {
		bm = aM
		goto ad
	}
	hY = aM - 4
	*(*uint32)(unsafe.Add(a, uint32(hY))) = uint32(fm)
	bm = hY
ad:
	bn = dG
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bm) < uint32(bn) {
		goto ef
	}
eg:
	np = *(*int32)(unsafe.Add(a, uint32(c)+492))
	cf = np - dI
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = cf
	if 0 < cf {
		dG = bn
		dH = cf
		aM = bm
		goto ea
	}
	dJ = bn
	dK = cf
	dL = bm
eh:
	if dK < 0 {
		goto ei
	}
	ag = dJ
	N = dL
ej:
	if uint32(ag) <= uint32(N) {
		aO = 0
		goto ae
	}
	ia = (H - N) >> 2 * 9
	ib = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(ib) < 10 {
		aO = ia
		goto ae
	}
	ic = 10
	id = ia
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = id + 1
	ig = ic * 10
	if uint32(ig) <= uint32(ib) {
		ic = ig
		id = ie
		goto ek
	}
	aO = ie
ae:
	if cc != 102 {
		goto el
	}
	ih = 0
em:
	ii = base.B2i32(cc == 103)
	ij = av - ih - ii&base.B2i32(av != 0)
	ik = 9
	if ij < (ag-H)>>2*ik-ik {
		goto en
	}
	d1 = ag
	O = N
	E = aO
eo:
	P = d1
	d2 = d1 - H
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = base.B2i32(uint32(P) <= uint32(O))
	if uint32(P) <= uint32(O) {
		goto eq
	}
	iU = 4
	iV = P - iU
	ny = *(*int32)(unsafe.Add(a, uint32(iV)))
	if ny == 0 {
		P = iV
		d2 = d2 - iU
		goto ep
	}
eq:
	if ii == 0 {
		goto er
	}
	iW = -1
	if av != 0 {
		goto es
	}
	d3 = 1
et:
	iX = base.B2i32(E < d3) & base.B2i32(-5 < E)
	if iX != 0 {
		goto eu
	}
	iY = iW
ev:
	br = iY + d3
	if iX != 0 {
		goto ew
	}
	iZ = -2
ex:
	cn = iZ + G
	i0 = g & 8
	if i0 != 0 {
		y = br
		aQ = cn
		bt = i0
		goto B
	}
	i1 = -9
	if uint32(P) <= uint32(O) {
		bs = i1
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if d4 == 0 {
		bs = i1
		goto C
	}
	i2 = 0
	nz = base.I32_rem_u_s(d4, int32(10))
	if nz != 0 {
		bs = i2
		goto C
	}
	i3 = i2
	i4 = 10
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = i3 - 1
	i6 = i4 * 10
	nA = base.I32_rem_u_s(d4, i6)
	if nA == 0 {
		i3 = i5
		i4 = i6
		goto ey
	}
	bs = i5
C:
	i7 = d2 >> 2 * 9
	if cn&-33 == 70 {
		goto ez
	}
	d7 = 0
	ja = i7 + E + bs - 9
	if d7 < ja {
		goto eA
	}
	d8 = d7
eB:
	if br < d8 {
		goto eC
	}
	jb = d8
eD:
	y = jb
	aQ = cn
	bt = d7
B:
	d9 = y | bt
	if d9 != 0 {
		goto eE
	}
	jc = 2147483646
eF:
	if jc < y {
		goto c
	}
	jd = 0
	ea = y + base.B2i32(d9 != jd) + 1
	nB = base.B2i32(aQ&-33 != 70)
	if nB == jd {
		goto eG
	}
	if E == 0 {
		goto eH
	}
	jg = E >> 31
	co = E ^ jg - jg
	jh = F
	ji = F
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = 1
	eb = jh - jj
	jk = 10
	jl = base.I32_div_u_s(co, jk)
	nC = co - jl*jk | 48
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(nC)
	jm = ji - jj
	if 9 < uint32(co) {
		co = jl
		jh = eb
		ji = jm
		goto eI
	}
	ec = eb
	cp = jm
eJ:
	if 1 < F-cp {
		cq = ec
		goto af
	}
	ed = ec + (c + 446 - cp)
	jn = cp - c - 446
	if jn == 0 {
		cq = ed
		goto af
	}
	base.MemoryFill(m, ed, int32(48), jn)
	cq = ed
af:
	ee = cq - 2
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(aQ)
	if E < 0 {
		goto eK
	}
	jo = 43
eL:
	*(*uint8)(unsafe.Add(a, uint32(cq-1))) = uint8(jo)
	jp = F - ee
	if ea^2147483647 < jp {
		goto c
	}
	jq = jp
	ef = ee
eM:
	jr = jq + ea
	if ae^2147483647 < jr {
		goto c
	}
	eg = g & 73728
	ah = jr + ae
	if eg|base.B2i32(d <= ah) != 0 {
		goto ag
	}
	bu = d - ah
	eh = 256
	nD = base.B2i32(uint32(bu) < uint32(eh))
	if uint32(bu) < uint32(eh) {
		goto eN
	}
	ei = eh
eO:
	if ei != 0 {
		goto eP
	}
eQ:
	if nD == 0 {
		goto eR
	}
	jt = bu
eS:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nG&32 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, jt, l0)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
ag:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nI&32 == 0 {
		goto eT
	}
eU:
	if base.B2i32(eg != 65536)|base.B2i32(d <= ah) != 0 {
		goto ah
	}
	bv = d - ah
	ek = 256
	nK = base.B2i32(uint32(bv) < uint32(ek))
	if uint32(bv) < uint32(ek) {
		goto eV
	}
	el = ek
eW:
	if el != 0 {
		goto eX
	}
eY:
	if nK == 0 {
		goto eZ
	}
	jv = bv
e0:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nN&32 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, jv, l0)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
ah:
	if aQ&-33 != 70 {
		goto cw
	}
	if uint32(H) < uint32(O) {
		goto e1
	}
	cr = O
e2:
	bw = cr
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if jw != 0 {
		goto e4
	}
	if bw != cr {
		eo = 9
		goto ai
	}
e5:
	nQ = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+456)) = uint8(nQ)
	aR = fA
u:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nR&32 == 0 {
		goto e6
	}
e7:
	cu = bw + 4
	if uint32(cu) <= uint32(H) {
		bw = cu
		goto e3
	}
	if d9 == 0 {
		goto aj
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nT&32 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn18550(m, 8903129, 1, l0)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
aj:
	if y <= 0 {
		goto e8
	}
	if uint32(P) <= uint32(cu) {
		goto e9
	}
	eq = cu
	by = y
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(eq)))
	if jF == 0 {
		goto fb
	}
	cv = jF
	jG = aq
	jH = aq
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = 1
	bz = jG - jI
	jJ = 10
	jK = base.I32_div_u_s(cv, jJ)
	nV = cv - jK*jJ | 48
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(nV)
	jL = jH - jI
	if 9 < uint32(cv) {
		cv = jK
		jG = bz
		jH = jL
		goto fc
	}
	if uint32(bz) <= uint32(c+448) {
		et = bz
		goto ak
	}
	jM = bz
	er = jL
fd:
	jN = c + 448
	es = jM + jN - er
	jO = er - jN
	if jO == 0 {
		et = es
		goto ak
	}
	base.MemoryFill(m, es, int32(48), jO)
	et = es
ak:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nW&32 == 0 {
		goto fe
	}
ff:
	eu = by - 9
	jR = eq + 4
	if uint32(P) <= uint32(jR) {
		cw = eu
		goto D
	}
	if 9 < by {
		eq = jR
		by = eu
		goto fa
	}
	cw = eu
D:
	jS = 9
	m.StepsLeft = b - 1
	Fn5082(m, l0, 48, cw+jS, jS, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = b - 1
	Fn5082(m, l0, 32, d, at, g^8192)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if at < d {
		goto fg
	}
	hd = at
fh:
	h = n
	j = hd
	k = f
	l = i
	goto b
al:
	bb = 0
	dk = dj
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(dk)))
	if p == 0 {
		L = bb
		goto am
	}
	x = c + 372
	if x == 0 {
		goto fj
	}
	if x != 0 {
		goto fk
	}
	g5 = 1
fl:
	b9 = g5
fm:
	if b9 < 0 {
		goto n
	}
	if uint32(di-bb) < uint32(b9) {
		L = bb
		goto am
	}
	dn = bb + b9
	if uint32(dn) < uint32(di) {
		bb = dn
		dk = dk + 4
		goto fi
	}
	L = dn
am:
	if L < 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5082(m, l0, 32, d, L, g)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if L == 0 {
		goto fn
	}
	g6 = 0
	do = dj
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(do)))
	if q == 0 {
		at = L
		goto k
	}
	s = c + 372
	if s == 0 {
		goto fp
	}
	if s != 0 {
		goto fq
	}
	hc = 1
fr:
	dr = hc
fs:
	ds = dr + g6
	if uint32(L) < uint32(ds) {
		at = L
		goto k
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mX&32 == 0 {
		goto ft
	}
fu:
	if uint32(ds) < uint32(L) {
		g6 = ds
		do = do + 4
		goto fo
	}
	at = L
	goto k
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 0
	*(*uint32)(unsafe.Add(a, uint32(c)+376)) = uint32(ld)
	gZ = c + 376
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = gZ
	di = -1
	dj = gZ
	goto al
cY:
	if e != 0 {
		goto fw
	}
	gY = 0
	m.StepsLeft = b - 1
	Fn5082(m, l0, 32, d, gY, g)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	at = gY
	goto k
cX:
	ld = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if base.B2i32(ld == 0) == 0 {
		goto fv
	}
	kX = 0
	goto I
an:
	gV = 2147483647
	if uint32(gV) <= uint32(e) {
		goto fx
	}
	df = e
fy:
	m.StepsLeft = b - 1
	gW = Fn18571(m, aH, 0, df)
	a = m.M
	b = m.StepsLeft
	if gW != 0 {
		goto fz
	}
	b8 = df
fA:
	dg = b8 + aH
	dh = 0
	gX = 8412503
	if dh <= e {
		aV = dg
		aA = aH
		aj = dh
		ak = b8
		aW = b3
		aX = gX
		goto f
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if mz == 0 {
		aV = dg
		aA = aH
		aj = dh
		ak = b8
		aW = b3
		aX = gX
		goto f
	}
	goto c
c5:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if gT != 0 {
		goto fB
	}
	gU = 8909223
fC:
	aH = gU
	goto an
c1:
	gO = *(*int32)(unsafe.Add(a, _consts[0]))
	gP = *(*int32)(unsafe.Add(a, _consts[3]))
	if gP == 0 {
		goto fD
	}
	gR = gP
fE:
	if uint32(gO) <= 76 {
		goto fF
	}
	gS = 0
fG:
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(gS<<1)+uint32(_consts[4]))))
	mx = *(*int32)(unsafe.Add(a, uint32(gR)+20))
	m.StepsLeft = b - 1
	my = Fn18481(m, mw+12303128, mx)
	a = m.M
	b = m.StepsLeft
	aH = my
	goto an
cZ:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	kX = mv
	goto I
e:
	if S&base.B2i32(K < 0) != 0 {
		goto c
	}
	if S != 0 {
		goto fH
	}
	de = ad
fI:
	lc = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if lc != 0 {
		goto ao
	}
	if K != 0 {
		goto ao
	}
	aV = D
	aA = D
	aj = ab
	ak = 0
	aW = de
	aX = ac
	goto f
v:
	if uint64(aZ) < 4294967296 {
		goto fJ
	}
	gI = D
	cE = aZ
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = gI - 1
	lb = 10
	fe = base.I64_div_u_s(cE, lb)
	mt = base.I32_wrap_i64(cE-fe*lb) | 48
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(mt)
	if 42949672959 < uint64(cE) {
		gI = db
		cE = fe
		goto fK
	}
	dc = db
	ff = fe
fL:
	if ff == 0 {
		aa = dc
		K = e
		ab = a9
		ac = ba
		ad = g
		goto e
	}
	b7 = base.I32_wrap_i64(ff)
	gJ = dc
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = gJ - 1
	gK = 10
	gL = base.I32_div_u_s(b7, gK)
	mu = b7 - gL*gK | 48
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(mu)
	if 9 < uint32(b7) {
		b7 = gL
		gJ = dd
		goto fM
	}
	aa = dd
	K = e
	ab = a9
	ac = ba
	ad = g
	goto e
c0:
	cD = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if cD < 0 {
		goto fN
	}
	if g&2048 != 0 {
		goto fO
	}
	gG = g & 1
	if gG != 0 {
		goto fP
	}
	gH = 8412503
fQ:
	a9 = gG
	aZ = cD
	ba = gH
	goto v
c3:
	k8 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if base.B2i32(k8 == 0) == 0 {
		goto fR
	}
	b6 = D
fS:
	da = 0
	gD = 8412503
	if g&8 == da {
		aa = b6
		K = e
		ab = da
		ac = gD
		ad = g
		goto e
	}
	gE = c + 409 - b6
	if gE < e {
		goto fT
	}
	gF = gE
fU:
	aa = b6
	K = gF
	ab = da
	ac = gD
	ad = g
	goto e
U:
	gz = 0
	gA = 8412503
	k6 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if k6 == 0 {
		goto fV
	}
	gB = D
	fc = k6
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = gB - 1
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fc)&15)+uint32(_consts[1]))))
	mr = mq | c8&32
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(mr)
	k7 = int64(uint64(fc) >> 4)
	if k7 != 0 {
		gB = b5
		fc = k7
		goto fW
	}
	if a8&8 == 0 {
		aa = b5
		K = b4
		ab = gz
		ac = gA
		ad = a8
		goto e
	}
	aa = b5
	K = b4
	ab = 2
	ac = int32(uint32(c8)>>4) + 8412503
	ad = a8
	goto e
c4:
	gx = 8
	if uint32(e) <= uint32(gx) {
		goto fX
	}
	gy = e
fY:
	b4 = gy
	a8 = g | 8
	c8 = 120
	goto U
c2:
	Z = 0
	switch b2 {
	case 0:
		goto fZ
	case 1:
		goto f0
	case 2:
		goto f1
	case 3:
		goto f2
	case 4:
		goto f3
	default:
		h = n
		j = Z
		k = f
		l = i
		goto b
	case 6:
		goto f4
	case 7:
		goto f5
	}
c6:
	ph = *(*int64)(unsafe.Add(a, uint32(c)+416))
	a9 = 0
	aZ = ph
	ba = 8412503
	goto v
cS:
	gw = c7 & -45
	goto cT
cU:
	G = gw
	goto cV
f5:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(mp))) = base.I64_extend_i32_s(f)
	h = n
	j = Z
	k = f
	l = i
	goto b
f4:
	mo = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(mo))) = f
	h = n
	j = Z
	k = f
	l = i
	goto b
f3:
	mn = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*uint8)(unsafe.Add(a, uint32(mn))) = uint8(f)
	h = n
	j = Z
	k = f
	l = i
	goto b
f2:
	mm = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*uint16)(unsafe.Add(a, uint32(mm))) = uint16(f)
	h = n
	j = Z
	k = f
	l = i
	goto b
f1:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(ml))) = base.I64_extend_i32_s(f)
	h = n
	j = Z
	k = f
	l = i
	goto b
f0:
	mk = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(mk))) = f
	h = n
	j = Z
	k = f
	l = i
	goto b
fZ:
	mj = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(mj))) = f
	h = n
	j = Z
	k = f
	l = i
	goto b
fX:
	gy = gx
	goto fY
fV:
	aa = D
	K = b4
	ab = gz
	ac = gA
	ad = a8
	goto e
fR:
	gC = D
	fd = k8
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = gC - 1
	ms = base.I32_wrap_i64(fd)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(ms)
	k9 = int64(uint64(fd) >> 3)
	if k9 != 0 {
		gC = c9
		fd = k9
		goto f6
	}
	b6 = c9
	goto fS
fT:
	gF = e
	goto fU
fN:
	la = 0 - cD
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = la
	a9 = 1
	aZ = la
	ba = 8412503
	goto v
fO:
	a9 = 1
	aZ = cD
	ba = 8412504
	goto v
fP:
	gH = 8412505
	goto fQ
fJ:
	dc = D
	ff = aZ
	goto fL
fH:
	de = ad & -65537
	goto fI
ao:
	gM = base.B2i32(lc == 0) + (D - aa)
	if gM < K {
		goto f7
	}
	gN = gM
f8:
	aV = D
	aA = aa
	aj = ab
	ak = gN
	aW = de
	aX = ac
	goto f
f7:
	gN = K
	goto f8
fD:
	gQ = 30490640
	*(*int32)(unsafe.Add(a, _consts[3])) = gQ
	gR = gQ
	goto fE
fF:
	gS = gO
	goto fG
fB:
	gU = gT
	goto fC
fx:
	df = gV
	goto fy
fz:
	b8 = gW - aH
	goto fA
fw:
	mA = *(*int32)(unsafe.Add(a, uint32(c)+416))
	di = e
	dj = mA
	goto al
fj:
	b9 = 0
	goto fm
fk:
	if uint32(p) <= 127 {
		goto f9
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if g0 != 0 {
		goto ga
	}
	g1 = 30490640
	*(*int32)(unsafe.Add(a, _consts[3])) = g1
	g2 = g1
gb:
	mC = *(*int32)(unsafe.Add(a, uint32(g2)))
	if mC == 0 {
		goto gc
	}
	if uint32(p) <= 2047 {
		goto gd
	}
	if base.B2i32(p&-8192 != 57344)&base.B2i32(55296 <= uint32(p)) == 0 {
		goto ge
	}
	if uint32(p-65536) <= 1048575 {
		goto gf
	}
gg:
	*(*int32)(unsafe.Add(a, _consts[0])) = 25
	aI = -1
l:
	g5 = aI
	goto fl
f9:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(p)
	aI = 1
	goto l
ga:
	g2 = g0
	goto gb
gc:
	if p&-128 != 57216 {
		goto gg
	}
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(p)
	aI = 1
	goto l
gd:
	mD = p&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(mD)
	mE = int32(uint32(p)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(mE)
	aI = 2
	goto l
ge:
	g3 = 63
	g4 = 128
	mF = p&g3 | g4
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(mF)
	mG = int32(uint32(p)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(mG)
	mH = int32(uint32(p)>>6)&g3 | g4
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(mH)
	aI = 3
	goto l
gf:
	dl = 63
	dm = 128
	mI = p&dl | dm
	*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(mI)
	mJ = int32(uint32(p)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(mJ)
	mK = int32(uint32(p)>>6)&dl | dm
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(mK)
	mL = int32(uint32(p)>>12)&dl | dm
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(mL)
	aI = 4
	goto l
fn:
	at = 0
	goto k
fp:
	dr = 0
	goto fs
fq:
	if uint32(q) <= 127 {
		goto gh
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[3]))
	if g7 != 0 {
		goto gi
	}
	g8 = 30490640
	*(*int32)(unsafe.Add(a, _consts[3])) = g8
	g9 = g8
gj:
	mN = *(*int32)(unsafe.Add(a, uint32(g9)))
	if mN == 0 {
		goto gk
	}
	if uint32(q) <= 2047 {
		goto gl
	}
	if base.B2i32(q&-8192 != 57344)&base.B2i32(55296 <= uint32(q)) == 0 {
		goto gm
	}
	if uint32(q-65536) <= 1048575 {
		goto gn
	}
gp:
	*(*int32)(unsafe.Add(a, _consts[0])) = 25
	aJ = -1
m:
	hc = aJ
	goto fr
gh:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(q)
	aJ = 1
	goto m
gi:
	g9 = g7
	goto gj
gk:
	if q&-128 != 57216 {
		goto gp
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(q)
	aJ = 1
	goto m
gl:
	mO = q&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(mO)
	mP = int32(uint32(q)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(mP)
	aJ = 2
	goto m
gm:
	ha = 63
	hb = 128
	mQ = q&ha | hb
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(mQ)
	mR = int32(uint32(q)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(mR)
	mS = int32(uint32(q)>>6)&ha | hb
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(mS)
	aJ = 3
	goto m
gn:
	dp = 63
	dq = 128
	mT = q&dp | dq
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(mT)
	mU = int32(uint32(q)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(mU)
	mV = int32(uint32(q)>>6)&dp | dq
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(mV)
	mW = int32(uint32(q)>>12)&dp | dq
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(mW)
	aJ = 4
	goto m
ft:
	m.StepsLeft = b - 1
	Fn18550(m, s, dr, l0)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	goto fu
fg:
	hd = d
	goto fh
dt:
	ae = 1
	aK = 8412517
	o = cF ^ int64(-9223372036854775807-1)
	ca = 0
	goto ab
du:
	ae = 1
	aK = 8412520
	o = cF
	ca = 0
	goto ab
dv:
	he = 8412523
	goto dw
dx:
	hf = base.B2i32(t != a0)
	goto dy
dA:
	bc = 0
	goto r
dB:
	if o == U {
		goto gq
	}
	hg = base.B2i32(o < U)
gr:
	if hg != 0 {
		goto gs
	}
	bc = base.B2i32(t^a0|(o^U) != 0)
	goto r
gq:
	hg = base.B2i32(uint64(t) < uint64(a0))
	goto gr
gs:
	bc = -1
	goto r
dC:
	hh = base.B2i32(uint64(a0) < uint64(t))
	goto dD
dE:
	bc = -1
	goto r
dF:
	hj = base.B2i32(t != 0)
	goto dG
dH:
	lg = o & 9223372036854775807
	lh = 9223090561878065152
	if lg == lh {
		goto gt
	}
	hk = base.B2i32(uint64(lh) < uint64(lg))
gu:
	li = o & 9223372036854775807
	lj = 9223090561878065152
	if li == lj {
		goto gv
	}
	hl = base.B2i32(uint64(lj) < uint64(li))
gw:
	aL = ae + 3
	if g&8192|base.B2i32(uint32(d) <= uint32(aL)) != 0 {
		cb = c6
		goto ap
	}
	bd = d - aL
	dv = 256
	m1 = base.B2i32(uint32(bd) < uint32(dv))
	if uint32(bd) < uint32(dv) {
		goto gx
	}
	dw = dv
gy:
	if dw != 0 {
		goto gz
	}
gA:
	if m1 == 0 {
		goto gB
	}
	hn = bd
	dy = c6
gC:
	if dy&32 != 0 {
		cb = dy
		goto ap
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, hn, l0)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = m6
ap:
	if cb&32 != 0 {
		goto gD
	}
	m.StepsLeft = b - 1
	Fn18550(m, aK, ae, l0)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ho = m8
gE:
	if ho&32 == 0 {
		goto gF
	}
gG:
	if base.B2i32(g&73728 != 8192)|base.B2i32(uint32(d) <= uint32(aL)) != 0 {
		goto aq
	}
	be = d - aL
	dz = 256
	na = base.B2i32(uint32(be) < uint32(dz))
	if uint32(be) < uint32(dz) {
		goto gH
	}
	dA = dz
gI:
	if dA != 0 {
		goto gJ
	}
gK:
	if na == 0 {
		goto gL
	}
	hu = be
gM:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nd&32 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, hu, l0)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
aq:
	if uint32(aL) < uint32(d) {
		goto gN
	}
	hv = aL
gO:
	h = n
	j = hv
	k = f
	l = i
	goto b
gt:
	hk = base.B2i32(t != 0)
	goto gu
gv:
	hl = base.B2i32(t != 0)
	goto gw
gx:
	dw = bd
	goto gy
gz:
	base.MemoryFill(m, c+7872, int32(32), dw)
	goto gA
gB:
	hm = bd
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m2&32 == 0 {
		goto gQ
	}
gR:
	dx = hm - 256
	if 255 < uint32(dx) {
		hm = dx
		goto gP
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hn = dx
	dy = m4
	goto gC
gQ:
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto gR
gD:
	ho = cb
	goto gE
gF:
	hp = G & 32
	if hp != 0 {
		goto gS
	}
	hq = 8808827
gT:
	if hp != 0 {
		goto gU
	}
	hr = 8818618
gV:
	if hk|hl != 0 {
		goto gW
	}
	hs = hr
gX:
	m.StepsLeft = b - 1
	Fn18550(m, hs, 3, l0)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto gG
gS:
	hq = 8587124
	goto gT
gU:
	hr = 8634082
	goto gV
gW:
	hs = hq
	goto gX
gH:
	dA = be
	goto gI
gJ:
	base.MemoryFill(m, c+7872, int32(32), dA)
	goto gK
gL:
	ht = be
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nb&32 == 0 {
		goto gZ
	}
g0:
	dB = ht - 256
	if 255 < uint32(dB) {
		ht = dB
		goto gY
	}
	hu = dB
	goto gM
gZ:
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto g0
gN:
	hv = d
	goto gO
dI:
	lk = 0
	m.StepsLeft = b - 1
	ng = Fn18604(m, t, o, lk, lk)
	a = m.M
	b = m.StepsLeft
	if ng != 0 {
		m.StepsLeft = b - 1
		Fn18611(m, af, t, o, 0, 4645181540655955968)
		a = m.M
		b = m.StepsLeft
		pi = *(*int64)(unsafe.Add(a, uint32(af)))
		pj = *(*int64)(unsafe.Add(a, uint32(af)+8))
		m.StepsLeft = b - 1
		Fn18506(m, af+16, pi, pj, bf)
		a = m.M
		b = m.StepsLeft
		pk = *(*int64)(unsafe.Add(a, uint32(af)+24))
		pl = *(*int64)(unsafe.Add(a, uint32(af)+16))
		nh = *(*int32)(unsafe.Add(a, uint32(bf)))
		*(*int32)(unsafe.Add(a, uint32(bf))) = nh - 120
		cG = pl
		cH = pk
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	cG = t
	cH = o
	goto z
g1:
	m.StepsLeft = b - 1
	Fn18611(m, c+320, I, z, 0, 4619285842798575616)
	a = m.M
	b = m.StepsLeft
	hI = hE - 29
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = hI
	pm = *(*int64)(unsafe.Add(a, uint32(c)+328))
	pn = *(*int64)(unsafe.Add(a, uint32(c)+320))
	if e < 0 {
		goto g2
	}
	hJ = e
g3:
	au = hI
	cc = hF
	lo = pm
	lp = pn
	av = hJ
	goto dU
dJ:
	hA = base.B2i32(I != A)
	goto dK
dM:
	bg = 0
	goto s
dN:
	if z == A {
		goto g4
	}
	hB = base.B2i32(z < A)
g5:
	if hB != 0 {
		goto g6
	}
	bg = base.B2i32(I^A|(z^A) != 0)
	goto s
g4:
	hB = base.B2i32(uint64(I) < uint64(A))
	goto g5
g6:
	bg = -1
	goto s
dO:
	hC = base.B2i32(uint64(A) < uint64(I))
	goto dP
dQ:
	bg = -1
	goto s
dR:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+492))
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = hE - 1
	hF = G | 32
	if hF != 97 {
		goto g1
	}
	goto J
dS:
	hH = 6
	goto dT
g2:
	hJ = 6
	goto g3
dV:
	hK = cd
	goto dW
dY:
	fi = int64(uint64(cJ) >> (uint(base.I64_extend_i32_u(bi+-64)) % 64))
	fj = 0
	goto ac
dZ:
	hO = base.I32_clz(aw)
	m.StepsLeft = b - 1
	Fn18614(m, bj, base.I64_extend_i32_u(aw), 0, 112-(hO^31))
	a = m.M
	b = m.StepsLeft
	po = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	pp = *(*int64)(unsafe.Add(a, uint32(bj)))
	lr = po ^ 281474976710656 + base.I64_extend_i32_u(16414-hO)<<48
	ls = pp
	goto d0
d1:
	hR = base.B2i32(aB != u)
	goto d2
d4:
	bl = 0
	goto t
d5:
	if V == u {
		goto g7
	}
	hS = base.B2i32(V < u)
g8:
	if hS != 0 {
		goto g9
	}
	bl = base.B2i32(aB^u|(V^u) != 0)
	goto t
g7:
	hS = base.B2i32(uint64(aB) < uint64(u))
	goto g8
g9:
	bl = -1
	goto t
d6:
	hT = base.B2i32(uint64(u) < uint64(aB))
	goto d7
d8:
	bl = -1
	goto t
d9:
	dJ = dF
	dK = au
	dL = H
	goto eh
eb:
	dI = hV
	goto ec
ef:
	hZ = bn - 4
	no = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if no == 0 {
		bn = hZ
		goto ee
	}
	goto eg
ei:
	nq = base.I32_div_u_s(av+45, int32(9))
	h0 = nq + 1
	ax = dJ
	h1 = dK
	aN = dL
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = 9
	h3 = 0 - h1
	if uint32(h2) <= uint32(h3) {
		goto hb
	}
	bo = h3
hc:
	if uint32(ax) <= uint32(aN) {
		goto hd
	}
	h5 = -1
	cg = aN
	h6 = 0
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = h6 + int32(uint32(h7)>>(uint(bo)%32))
	dM = int32(int64(h5<<(uint(bo)%32))^int64(h5)) & h7 * int32(base.Ui32(int32(1000000000))>>(uint(bo)%32))
	h8 = cg + 4
	if uint32(h8) < uint32(ax) {
		cg = h8
		h6 = dM
		goto he
	}
	ns = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ns != 0 {
		goto hf
	}
	dN = 4
hg:
	if dM == 0 {
		ch = ax
		dO = dN
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dM
	ch = ax + 4
	dO = dN
ar:
	nt = *(*int32)(unsafe.Add(a, uint32(c)+492))
	dP = nt + bo
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = dP
	dQ = dO + aN
	if cc == 102 {
		goto hh
	}
	dR = dQ
hi:
	h9 = 2
	if h0 < (ch-dR)>>(uint(h9)%32) {
		goto hj
	}
	dS = ch
hk:
	if dP < 0 {
		ax = dS
		h1 = dP
		aN = dQ
		goto ha
	}
	ag = dS
	N = dQ
	goto ej
hb:
	bo = h2
	goto hc
hd:
	nr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if nr != 0 {
		goto hl
	}
	h4 = 4
hm:
	ch = ax
	dO = h4
	goto ar
hl:
	h4 = 0
	goto hm
hf:
	dN = 0
	goto hg
hh:
	dR = H
	goto hi
hj:
	dS = dR + h0<<(uint(h9)%32)
	goto hk
el:
	ih = aO
	goto em
en:
	il = ij + 147456
	im = base.I32_div_s(il, int32(9))
	in = im << 2
	if au < cd {
		goto hn
	}
	dT = -58620
ho:
	T = in + (dT + (c + 496))
	dU = 10
	dV = il - im*9
	if 7 < dV {
		ay = dU
		goto as
	}
	io = 8 - dV
	ip = 7
	iq = io & ip
	if uint32(ip) <= uint32(dV-1) {
		goto hp
	}
	iu = dU
hq:
	iv = iu
	iw = iq
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = iv * 10
	iy = iw - 1
	if iy != 0 {
		iv = ix
		iw = iy
		goto hr
	}
	ay = ix
as:
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	iz = base.I32_div_u_s(dX, ay)
	ci = dX - iz*ay
	iA = T + 4
	if base.B2i32(ci == 0)&base.B2i32(iA == ag) != 0 {
		ck = N
		cl = aO
		cm = T
		goto E
	}
	if iz&1 == 0 {
		goto hs
	}
ht:
	W = 1
	cK = 4643211215818981376
at:
	ly = 4611545280939032576
	if ag == iA {
		goto hu
	}
	lz = ly
hv:
	iB = int32(uint32(ay) >> 1)
	if ci != iB {
		goto hw
	}
	lA = lz
hx:
	if uint32(ci) < uint32(iB) {
		goto hy
	}
	cL = lA
hz:
	if ca != 0 {
		J = cK
		fn = cL
		goto au
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if nv != 45 {
		J = cK
		fn = cL
		goto au
	}
	J = -4580160821035794432
	fn = cL | int64(-9223372036854775807-1)
au:
	iC = dX - ci
	*(*int32)(unsafe.Add(a, uint32(T))) = iC
	lB = 0
	m.StepsLeft = b - 1
	Fn18603(m, c+256, W, J, lB, fn)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+256))
	an = *(*int64)(unsafe.Add(a, uint32(c)+264))
	iD = 1
	fo = an & 9223372036854775807
	lC = 9223090561878065152
	if fo == lC {
		goto hA
	}
	iE = base.B2i32(uint64(lC) < uint64(fo))
hB:
	if iE != 0 {
		dY = iD
		goto av
	}
	fp = J & 9223372036854775807
	lD = 9223090561878065152
	if fp == lD {
		goto hC
	}
	iF = base.B2i32(uint64(lD) < uint64(fp))
hD:
	if iF != 0 {
		dY = iD
		goto av
	}
	if a1|W|(fo|fp) == 0 {
		goto hE
	}
	if 0 <= an&J {
		goto hF
	}
	if an == J {
		goto hG
	}
	iH = base.B2i32(J < an)
hH:
	if iH != 0 {
		goto hI
	}
	dY = base.B2i32(a1^W|(an^J) != 0)
av:
	bp = dY
w:
	if bp == 0 {
		ck = N
		cl = aO
		cm = T
		goto E
	}
	iI = ay + iC
	*(*int32)(unsafe.Add(a, uint32(T))) = iI
	if 1000000000 <= uint32(iI) {
		goto hJ
	}
	bq = N
	d0 = T
hK:
	iM = (H - bq) >> 2 * 9
	iN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(iN) < 10 {
		ck = bq
		cl = iM
		cm = d0
		goto E
	}
	iO = 10
	iP = iM
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = iP + 1
	iR = iO * 10
	if uint32(iR) <= uint32(iN) {
		iO = iR
		iP = iQ
		goto hL
	}
	ck = bq
	cl = iQ
	cm = d0
E:
	iS = cm + 4
	if uint32(iS) < uint32(ag) {
		goto hM
	}
	iT = ag
hN:
	d1 = iT
	O = ck
	E = cl
	goto eo
hn:
	dT = -65532
	goto ho
hp:
	ir = dU
	is = io & -8
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = ir * 100000000
	it = is - 8
	if it != 0 {
		ir = dW
		is = it
		goto hO
	}
	if iq == 0 {
		ay = dW
		goto as
	}
	iu = dW
	goto hq
hs:
	lw = 4643211215818981376
	lx = 0
	if base.B2i32(ay != 1000000000)|base.B2i32(uint32(T) <= uint32(N)) != 0 {
		W = lx
		cK = lw
		goto at
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(T-4))))
	if nu&1 == 0 {
		W = lx
		cK = lw
		goto at
	}
	goto ht
hu:
	lz = 4611404543450677248
	goto hv
hw:
	lA = ly
	goto hx
hy:
	cL = 4611123068473966592
	goto hz
hA:
	iE = base.B2i32(a1 != lB)
	goto hB
hC:
	iF = base.B2i32(W != 0)
	goto hD
hE:
	bp = 0
	goto w
hF:
	if an == J {
		goto hP
	}
	iG = base.B2i32(an < J)
hQ:
	if iG != 0 {
		goto hR
	}
	bp = base.B2i32(a1^W|(an^J) != 0)
	goto w
hP:
	iG = base.B2i32(uint64(a1) < uint64(W))
	goto hQ
hR:
	bp = -1
	goto w
hG:
	iH = base.B2i32(uint64(W) < uint64(a1))
	goto hH
hI:
	bp = -1
	goto w
hJ:
	aP = c + 492 + (dT + in)
	cj = N
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = 0
	if uint32(aP) < uint32(cj) {
		goto hT
	}
	dZ = cj
hU:
	nw = *(*int32)(unsafe.Add(a, uint32(aP)))
	iK = nw + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iK
	iL = aP - 4
	if 999999999 < uint32(iK) {
		aP = iL
		cj = dZ
		goto hS
	}
	bq = dZ
	d0 = iL + 4
	goto hK
hT:
	iJ = cj - 4
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	dZ = iJ
	goto hU
hM:
	iT = iS
	goto hN
er:
	y = av
	aQ = G
	bt = g & 8
	goto B
es:
	d3 = av
	goto et
eu:
	iY = E ^ iW
	goto ev
ew:
	iZ = -1
	goto ex
ez:
	d5 = 0
	i8 = bs + i7 - 9
	if d5 < i8 {
		goto hV
	}
	d6 = d5
hW:
	if br < d6 {
		goto hX
	}
	i9 = d6
hY:
	y = i9
	aQ = cn
	bt = d5
	goto B
hV:
	d6 = i8
	goto hW
hX:
	i9 = br
	goto hY
eA:
	d8 = ja
	goto eB
eC:
	jb = br
	goto eD
eE:
	jc = 2147483645
	goto eF
eG:
	if ea^2147483647 < E {
		goto c
	}
	je = 0
	if je < E {
		goto hZ
	}
	jf = je
h0:
	jq = jf
	ef = ca
	goto eM
hZ:
	jf = E
	goto h0
eH:
	ec = F
	cp = F
	goto eJ
eK:
	jo = 45
	goto eL
eN:
	ei = bu
	goto eO
eP:
	base.MemoryFill(m, c+7872, int32(32), ei)
	goto eQ
eR:
	js = bu
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nE&32 == 0 {
		goto h2
	}
h3:
	ej = js - 256
	if 255 < uint32(ej) {
		js = ej
		goto h1
	}
	jt = ej
	goto eS
h2:
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto h3
eT:
	m.StepsLeft = b - 1
	Fn18550(m, aK, ae, l0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	goto eU
eV:
	el = bv
	goto eW
eX:
	base.MemoryFill(m, c+7872, int32(48), el)
	goto eY
eZ:
	ju = bv
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nL&32 == 0 {
		goto h5
	}
h6:
	em = ju - 256
	if 255 < uint32(em) {
		ju = em
		goto h4
	}
	jv = em
	goto e0
h5:
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto h6
e1:
	cr = H
	goto e2
ai:
	ep = c + 448
	jD = eo + fz
	if uint32(ep) < uint32(jD) {
		goto h7
	}
	bx = jD
h8:
	jE = eo + ep - bx
	if jE == 0 {
		aR = bx
		goto u
	}
	base.MemoryFill(m, bx, int32(48), jE)
	aR = bx
	goto u
e4:
	cs = jw
	en = 8
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = c + 448
	jy = 10
	jz = base.I32_div_u_s(cs, jy)
	nP = cs - jz*jy | 48
	*(*uint8)(unsafe.Add(a, uint32(jx+en))) = uint8(nP)
	ct = en - 1
	if 9 < uint32(cs) {
		cs = jz
		en = ct
		goto h9
	}
	jA = ct + 1
	jB = jx + jA
	if bw != cr {
		goto ia
	}
	if ct != 8 {
		aR = jB
		goto u
	}
	goto e5
ia:
	jC = 2
	if ct+jC < jC {
		aR = jB
		goto u
	}
	eo = jA
	goto ai
h7:
	bx = ep
	goto h8
e6:
	m.StepsLeft = b - 1
	Fn18550(m, aR, aq-aR, l0)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	goto e7
e8:
	cw = y
	goto D
e9:
	cw = y
	goto D
fb:
	jM = aq
	er = aq
	goto fd
fe:
	jP = 9
	if uint32(jP) <= uint32(by) {
		goto ib
	}
	jQ = by
ic:
	m.StepsLeft = b - 1
	Fn18550(m, et, jQ, l0)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto ff
ib:
	jQ = jP
	goto ic
cx:
	jT = P
	goto cy
cA:
	cy = jU
	jV = aq
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = jV - 1
	ew = 10
	jW = base.I32_div_u_s(cy, ew)
	nZ = cy - jW*ew | 48
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(nZ)
	if base.B2i32(uint32(cy) < uint32(ew)) == 0 {
		cy = jW
		jV = ev
		goto id
	}
	aS = ev
	goto cB
cC:
	ex = c + 448
	if uint32(aS) <= uint32(ex) {
		aT = aS
		goto q
	}
	jX = aS - ex
	if jX != 0 {
		goto ie
	}
ig:
	aT = c + 448
	goto q
ie:
	base.MemoryFill(m, ex, int32(48), jX)
	goto ig
cD:
	m.StepsLeft = b - 1
	Fn18550(m, aS, 1, l0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	goto cE
cF:
	if ez < bA {
		goto ih
	}
	jY = bA
ii:
	m.StepsLeft = b - 1
	Fn18550(m, aT, jY, l0)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto cG
ih:
	jY = ez
	goto ii
co:
	eC = bB
	goto cp
cq:
	base.MemoryFill(m, c+7872, int32(32), eC)
	goto cr
cs:
	j1 = bB
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ob&32 == 0 {
		goto ik
	}
il:
	eD = j1 - 256
	if 255 < uint32(eD) {
		j1 = eD
		goto ij
	}
	j2 = eD
	goto ct
ik:
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	goto il
cu:
	j3 = d
	goto cv
bg:
	kd = j6
	fq = 4612530443357519872
	fr = 0
	goto bi
bj:
	ke = kd
	lI = fq
	lJ = fr
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 0
	ap = 4612530443357519872
	m.StepsLeft = b - 1
	Fn18611(m, c+224, lJ, lI, ao, ap)
	a = m.M
	b = m.StepsLeft
	py = *(*int64)(unsafe.Add(a, uint32(c)+224))
	pz = *(*int64)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	Fn18611(m, c+208, py, pz, ao, ap)
	a = m.M
	b = m.StepsLeft
	pA = *(*int64)(unsafe.Add(a, uint32(c)+208))
	pB = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn18611(m, c+192, pA, pB, ao, ap)
	a = m.M
	b = m.StepsLeft
	pC = *(*int64)(unsafe.Add(a, uint32(c)+192))
	pD = *(*int64)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	Fn18611(m, c+176, pC, pD, ao, ap)
	a = m.M
	b = m.StepsLeft
	pE = *(*int64)(unsafe.Add(a, uint32(c)+176))
	pF = *(*int64)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn18611(m, c+160, pE, pF, ao, ap)
	a = m.M
	b = m.StepsLeft
	pG = *(*int64)(unsafe.Add(a, uint32(c)+160))
	pH = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn18611(m, c+144, pG, pH, ao, ap)
	a = m.M
	b = m.StepsLeft
	pI = *(*int64)(unsafe.Add(a, uint32(c)+144))
	pJ = *(*int64)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn18611(m, c+128, pI, pJ, ao, ap)
	a = m.M
	b = m.StepsLeft
	pK = *(*int64)(unsafe.Add(a, uint32(c)+128))
	pL = *(*int64)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn18611(m, c+112, pK, pL, ao, ap)
	a = m.M
	b = m.StepsLeft
	lK = *(*int64)(unsafe.Add(a, uint32(c)+120))
	lL = *(*int64)(unsafe.Add(a, uint32(c)+112))
	kf = ke - 8
	if kf != 0 {
		ke = kf
		lI = lK
		lJ = lL
		goto im
	}
	bV = lK
	bW = lL
	goto bk
bl:
	kg = c - -64
	lM = int64(-9223372036854775807 - 1)
	og = m.G0
	kh = 16
	bC = og - kh
	m.G0 = bC
	m.StepsLeft = b - 1
	Fn18603(m, bC, I, z^lM, bW, bV^lM)
	a = m.M
	b = m.StepsLeft
	pM = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	pN = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(kg))) = pN
	*(*int64)(unsafe.Add(a, uint32(kg)+8)) = pM
	m.G0 = bC + kh
	pO = *(*int64)(unsafe.Add(a, uint32(c)+64))
	pP = *(*int64)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn18603(m, c+48, bW, bV, pO, pP)
	a = m.M
	b = m.StepsLeft
	pQ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	pR = *(*int64)(unsafe.Add(a, uint32(c)+48))
	fs = pQ ^ int64(-9223372036854775807-1)
	ft = pR
	goto K
bm:
	kk = cA >> 31
	cB = cA ^ kk - kk
	kl = F
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = kl - 1
	eF = 10
	km = base.I32_div_u_s(cB, eF)
	oi = cB - km*eF | 48
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(oi)
	if base.B2i32(uint32(cB) < uint32(eF)) == 0 {
		cB = km
		kl = eE
		goto in
	}
	eG = eE
	goto bn
bo:
	kp = 45
	goto bp
br:
	fu = int64(uint64(cN) >> (uint(base.I64_extend_i32_u(bG+-64)) % 64))
	fv = 0
	goto M
bs:
	ks = kr
	goto bt
bu:
	kv = az >> 31
	kw = az ^ kv - kv
	lO = 0
	kx = base.I32_clz(kw)
	m.StepsLeft = b - 1
	Fn18614(m, bH, base.I64_extend_i32_u(kw), lO, kx+81)
	a = m.M
	b = m.StepsLeft
	pY = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	if az < 0 {
		goto io
	}
	lP = lO
ip:
	pZ = *(*int64)(unsafe.Add(a, uint32(bH)))
	lQ = pY ^ 281474976710656 + base.I64_extend_i32_u(16414-kx)<<48 | lP
	lR = pZ
	goto bv
io:
	lP = int64(-9223372036854775807 - 1)
	goto ip
bw:
	kz = base.B2i32(B != v)
	goto bx
bz:
	bJ = 0
	goto o
bA:
	if r == v {
		goto iq
	}
	kA = base.B2i32(r < v)
ir:
	if kA != 0 {
		goto is
	}
	bJ = base.B2i32(B^v|(r^v) != 0)
	goto o
iq:
	kA = base.B2i32(uint64(B) < uint64(v))
	goto ir
is:
	bJ = -1
	goto o
bB:
	kB = base.B2i32(uint64(v) < uint64(B))
	goto bC
bD:
	bJ = -1
	goto o
bE:
	oq = 46
	*(*uint8)(unsafe.Add(a, uint32(bE)+1)) = uint8(oq)
	eK = bE + 2
	goto bF
bG:
	kG = base.B2i32(B != C)
	goto bH
bJ:
	bK = 0
	goto p
bK:
	if r == C {
		goto it
	}
	kH = base.B2i32(r < C)
iu:
	if kH != 0 {
		goto iv
	}
	bK = base.B2i32(B^C|(r^C) != 0)
	goto p
it:
	kH = base.B2i32(uint64(B) < uint64(C))
	goto iu
iv:
	bK = -1
	goto p
bL:
	kI = base.B2i32(uint64(C) < uint64(B))
	goto bM
bN:
	bK = -1
	goto p
bO:
	kN = e + kM
	goto bP
bQ:
	eM = kN
	goto bR
bS:
	eO = bM
	goto bT
bU:
	base.MemoryFill(m, c+7872, int32(32), eO)
	goto bV
bW:
	kO = bM
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if os&32 == 0 {
		goto ix
	}
iy:
	eP = kO - 256
	if 255 < uint32(eP) {
		kO = eP
		goto iw
	}
	kP = eP
	goto bX
ix:
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	goto iy
bY:
	m.StepsLeft = b - 1
	Fn18550(m, j5, ko, l0)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	goto bZ
b0:
	eR = bN
	goto b1
b2:
	base.MemoryFill(m, c+7872, int32(48), eR)
	goto b3
b4:
	kQ = bN
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oz&32 == 0 {
		goto iA
	}
iB:
	eS = kQ - 256
	if 255 < uint32(eS) {
		kQ = eS
		goto iz
	}
	kR = eS
	goto b5
iA:
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto iB
b6:
	m.StepsLeft = b - 1
	Fn18550(m, c+448, bL, l0)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	goto b7
b8:
	eU = aU
	goto b9
ca:
	base.MemoryFill(m, c+7872, int32(48), eU)
	goto cb
cc:
	kS = aU
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oG&32 == 0 {
		goto iD
	}
iE:
	eV = kS - 256
	if 255 < uint32(eV) {
		kS = eV
		goto iC
	}
	kT = eV
	goto cd
iD:
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto iE
ce:
	m.StepsLeft = b - 1
	Fn18550(m, eH, kK, l0)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	goto cf
cg:
	eX = bO
	goto ch
ci:
	base.MemoryFill(m, c+7872, int32(32), eX)
	goto cj
ck:
	kU = bO
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oN&32 == 0 {
		goto iG
	}
iH:
	eY = kU - 256
	if 255 < uint32(eY) {
		kU = eY
		goto iF
	}
	kV = eY
	goto cl
iG:
	m.StepsLeft = b - 1
	Fn18550(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	goto iH
cm:
	kW = d
	goto cn
aK:
	cC = ak
	goto aL
aM:
	am = d
	goto aN
aO:
	e1 = bQ
	goto aP
aQ:
	base.MemoryFill(m, c+496, int32(32), e1)
	goto aR
aS:
	kY = bQ
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oS&32 == 0 {
		goto iJ
	}
iK:
	e2 = kY - 256
	if 255 < uint32(e2) {
		kY = e2
		goto iI
	}
	kZ = e2
	goto aT
iJ:
	m.StepsLeft = b - 1
	Fn18550(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	goto iK
aU:
	m.StepsLeft = b - 1
	Fn18550(m, aX, aj, l0)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	goto aV
aW:
	e4 = bR
	goto aX
aY:
	base.MemoryFill(m, c+496, int32(48), e4)
	goto aZ
a0:
	k0 = bR
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oZ&32 == 0 {
		goto iM
	}
iN:
	e5 = k0 - 256
	if 255 < uint32(e5) {
		k0 = e5
		goto iL
	}
	k1 = e5
	goto a1
iM:
	m.StepsLeft = b - 1
	Fn18550(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto iN
a2:
	e7 = bS
	goto a3
a4:
	base.MemoryFill(m, c+496, int32(48), e7)
	goto a5
a6:
	k2 = bS
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o4&32 == 0 {
		goto iP
	}
iQ:
	e8 = k2 - 256
	if 255 < uint32(e8) {
		k2 = e8
		goto iO
	}
	k3 = e8
	goto a7
iP:
	m.StepsLeft = b - 1
	Fn18550(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto iQ
a8:
	m.StepsLeft = b - 1
	Fn18550(m, aA, bP, l0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto a9
ba:
	fa = bT
	goto bb
bc:
	base.MemoryFill(m, c+496, int32(32), fa)
	goto bd
be:
	k4 = bT
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pb&32 == 0 {
		goto iS
	}
aw:
	fb = k4 - 256
	if 255 < uint32(fb) {
		k4 = fb
		goto iR
	}
	k5 = fb
	goto bf
iS:
	m.StepsLeft = b - 1
	Fn18550(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto aw
	goto aw
}
func Fn5639(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, f, c, k, z, A, B, C, g, l, n, o, p, j, D, E int32
	var F, h, G, q, r, H, I, J, K, d, L, N, O, i, s, t int32
	var u, v, w, P, x, Q, e, R, S, T int32
	_, _ = L, R
	y = m.G0
	f = y - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn5641(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = C
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	n = l - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto h
	}
	if l != 111 {
		goto c
	}
	j = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j)+1)))
	if D != 114 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(E)+12))
	h = j + 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = G - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5641(m, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+12))
	d = 0
	m.StepsLeft = a - 1
	L = Fn5642(m, l0, F, K, 2, d, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = O
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	t = s - 9
	u = 0
	if base.B2i32(23 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&8388627 == u) == u {
		goto m
	}
	if s == 111 {
		j = i
		goto i
	}
c:
	if l1 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(b, uint32(w)+8))
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(P+x*40)))
	if Q == 11 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	R = Fn5642(m, l0, x, -1, 17, e, e, e, e, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	if c == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+212))
	*(*int32)(unsafe.Add(b, uint32(c)+212)) = T - 10
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)+212))
	if !(5000 <= k) {
		*(*int32)(unsafe.Add(b, uint32(c)+212)) = k + 10
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 8748307
	m.StepsLeft = a - 1
	Fn5557(m, l0, 26, 8965463, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	p = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	g = p
	goto g
k:
	h = h + 1
	goto j
m:
	v = i + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = v
	i = v
	goto l
}
func Fn5641(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, d, h, i, j, k, e, v, w, x, y, f, z, l int32
	var n, A, B, C, D, c, E, F, G, g, o, p, q, r int32
	_ = E
	m.StepsLeft = a - 1
	Fn5648(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = h - 9
	j = 0
	if base.B2i32(23 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&8388627 == j) == j {
		goto d
	}
	if h != 97 {
		goto a
	}
	e = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if v != 110 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if w != 100 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(b, uint32(x)+12))
	f = e + 3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	l = z - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5648(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	c = 0
	m.StepsLeft = a - 1
	E = Fn5642(m, l0, y, D, 1, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = G
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	p = o - 9
	q = 0
	if base.B2i32(23 < uint32(p))|base.B2i32(int32(1)<<(uint(p)%32)&8388627 == q) == q {
		goto i
	}
	if o == 97 {
		e = g
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	k = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	d = k
	goto c
g:
	f = f + 1
	goto f
i:
	r = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	g = r
	goto h
}
func Fn5648(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, G, H, c, k, l, n, o, d, p, q, I, J, r, K, h int32
	var L, s, i, N, t, u, v, w, x, y, z, j, e, O, A, B int32
	var P, Q, R, S, f, T, U, V, g, C, D, E int32
	_ = T
	m.StepsLeft = a - 1
	Fn5649(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = H
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = k - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto f
	}
	d = c
	p = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = p & 255
	if q != 33 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if K != 61 {
		goto a
	}
	h = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	L = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(b, uint32(L)+12))
	i = 0
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if N == i {
		goto i
	}
	t = s
	u = 2
	v = i
j:
	w = d + u
	x = t
	y = v
	z = 0
k:
	j = z
	e = w
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	A = O - 9
	B = 0
	if base.B2i32(23 < uint32(A))|base.B2i32(int32(1)<<(uint(A)%32)&8388627 == B) == B {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5649(m, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(b, uint32(R)+12))
	f = 0
	m.StepsLeft = a - 1
	T = Fn5642(m, l0, x, S, 3, y, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = V
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	D = C - 9
	if base.B2i32(23 < uint32(D))|base.B2i32(int32(1)<<(uint(D)%32)&8388627 == 0) != 0 {
		d = g
		p = C
		goto g
	}
	E = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	g = E
	goto m
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	o = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	c = o
	goto e
i:
	w = h
	x = s
	y = i
	z = 1
	goto k
h:
	if q != 61 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(b, uint32(I)+12))
	r = 1
	t = J
	u = r
	v = r
	goto j
l:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	j = 1
	goto c
d:
	j = 0
	e = e + 1
	goto c
	goto d
}
func Fn5649(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, z, c, k, l, n, o, d, g, p, h, A, B, C, D int32
	var q, r, i, e, E, s, t, F, G, H, I, j, J, K, L, f int32
	var u, v, w int32
	_ = J
	m.StepsLeft = a - 1
	Fn5650(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = k - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto g
	}
	d = c
	g = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 60 {
	case 0, 2:
		goto i
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	o = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	c = o
	goto f
i:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	h = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	C = base.B2i32(p != 61)
	if p != 61 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		goto c
	}
	q = d + 2
	r = 0
j:
	i = r
	e = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = E - 9
	t = 0
	if base.B2i32(23 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&8388627 == t) == t {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5650(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(H)+12))
	j = 0
	m.StepsLeft = a - 1
	J = Fn5642(m, l0, B, I, 4, base.B2i32(g == 60), C, j, j, j)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = L
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = u - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		d = f
		g = u
		goto h
	}
	w = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	f = w
	goto l
c:
	q = h
	r = 1
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	i = 1
	goto d
e:
	i = 0
	e = e + 1
	goto d
	goto e
}
func Fn5650(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, c, h, i, j, k, l, g, v, w, d, x, n, o int32
	var y, z, A, B, e, C, D, E, f, p, q, r int32
	_ = C
	m.StepsLeft = a - 1
	Fn5651(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = h - 9
	j = 0
	if base.B2i32(23 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&8388627 == j) == j {
		goto d
	}
	l = c
	g = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 43 {
	case 0, 2:
		goto f
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	k = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	c = k
	goto c
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	d = l + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = x - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5651(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	e = 0
	m.StepsLeft = a - 1
	C = Fn5642(m, l0, w, B, 5, base.B2i32(g == 43), e, e, e, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = E
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	q = p - 9
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == 0) != 0 {
		l = f
		g = p
		goto e
	}
	r = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	f = r
	goto i
h:
	d = d + 1
	goto g
}
func Fn5651(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, d, i, j, k, l, c, h, y, z, A, B, n, o int32
	var p, C, D, e, E, q, r, F, G, H, I, f, J, K, L, g int32
	var s, t, u int32
	_ = J
	m.StepsLeft = a - 1
	Fn5652(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = x
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = i - 9
	k = 0
	if base.B2i32(23 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&8388627 == k) == k {
		goto e
	}
	c = d
	h = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch h - 100 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a
	case 9:
		goto h
	default:
	}
	if h != 42 {
		goto a
	}
	o = 0
	p = 1
i:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	e = p + c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = E - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5652(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(H)+12))
	f = 0
	m.StepsLeft = a - 1
	J = Fn5642(m, l0, D, I, 6, o, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = L
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = s - 9
	if base.B2i32(23 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&8388627 == 0) != 0 {
		c = g
		h = s
		goto f
	}
	u = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	g = u
	goto l
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	l = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	d = l
	goto d
c:
	o = n
	p = 3
	goto i
h:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if A != 111 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if B != 100 {
		goto a
	}
	n = 2
	goto c
g:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if y != 105 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if z != 118 {
		goto a
	}
	n = 1
	goto c
k:
	e = e + 1
	goto j
}
func Fn5652(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, h, o, p, q, r, i, s, f, t, u, v, w, N, O int32
	var P, j, x, y, z, A, Q, R, B, c, S, T, C, U, k, l int32
	var D, E, V, F, G, W, X, Y, d, Z, aa, ab, n, H, I, J int32
	var ac, K, ad, ae, g, af, ag int32
	_, _, _ = S, Z, af
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = L
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = h - 9
	if int32(1)<<(uint(o)%32)&8388627 != 0 {
		goto f
	}
	p = 0
g:
	if p != 0 {
		goto h
	}
	if h != 45 {
		w = 3
		goto i
	}
	r = e
	i = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = s + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	u = t - 9
	if 23 < uint32(u) {
		goto l
	}
	if int32(1)<<(uint(u)%32)&8388627 != 0 {
		s = f
		goto k
	}
l:
	if t == 45 {
		r = f
		i = i ^ 1
		goto j
	}
	if i == 1 {
		goto m
	}
	v = 2
n:
	w = v
i:
	m.StepsLeft = a - 1
	Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = P
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	y = x - 9
	z = 0
	if base.B2i32(23 < uint32(y))|base.B2i32(int32(1)<<(uint(y)%32)&8388627 == z) == z {
		goto p
	}
	if x == 124 {
		goto c
	}
	K = 0
q:
	if K|base.B2i32(h != 45) != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	g = 0
	m.StepsLeft = a - 1
	af = Fn5642(m, l0, ae, -1, 5, w, g, g, g, g)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
f:
	p = base.B2i32(uint32(o) <= 23)
	goto g
h:
	q = e + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	e = q
	goto e
m:
	v = 3
	goto n
a:
	m.StepsLeft = a
	return
p:
	A = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	j = A
	goto o
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	B = -1
	c = 0
	m.StepsLeft = a - 1
	S = Fn5642(m, l0, B, B, 9, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	k = base.B2i32(U == 0)
	l = C
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto r
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	F = V - 9
	if int32(1)<<(uint(F)%32)&8388627 != 0 {
		goto s
	}
	G = 0
t:
	if G == 0 {
		goto u
	}
	k = 0
	goto d
v:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	K = base.B2i32(ac != 0)
	goto q
w:
	if H == 124 {
		goto c
	}
	goto v
r:
	D = 1
	E = l + D
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	k = D
	l = E
	goto d
s:
	G = base.B2i32(uint32(F) <= 23)
	goto t
u:
	m.StepsLeft = a - 1
	Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+12))
	d = 0
	m.StepsLeft = a - 1
	Z = Fn5642(m, l0, R, Y, 7, d, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = ab
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	I = H - 9
	if base.B2i32(23 < uint32(I))|base.B2i32(int32(1)<<(uint(I)%32)&8388627 == 0) != 0 {
		goto w
	}
	J = n + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	n = J
	goto x
}
func Fn5653(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var au, bo, bp, I, bq, br, dq, bs, dr, v, ds, bt float64
	var dt, c, du, g, w, bu, bv, bw, av, bx, dv, x, by, bz, bA, dw int32
	var r, bB, aw, dx, e, bC, bD, bE, bF, bG, dy, ax, n, ay, bH, bI int32
	var bJ, bK, dz, az, h, dA, aA, d, dB, J, dC, dD, dE, dF, bL, aB int32
	var bM, bN, bO, dG, i, bP, y, bQ, dH, bR, z, dI, dJ, dK, bS, bT int32
	var bU, bV, dL, K, aC, j, aD, bW, aE, aF, bX, dM, bY, L, bZ, aG int32
	var aH, b0, dN, b1, N, b2, aI, aJ, b3, dO, b4, O, b5, aK, aL, b6 int32
	var dP, b7, P, Q, b8, dQ, dR, R, S, dS, dT, aM, b9, T, dU, ca int32
	var cb, cc, A, dV, dW, dX, aN, dY, cd, U, dZ, d0, V, d1, ce, cf int32
	var d2, d3, aO, d4, d5, W, X, cg, ch, ci, d6, d7, B, k, o, Y int32
	var Z, d8, cj, ck, aa, d9, cl, ea, cm, eb, ec, ed, ee, ef, eg, cn int32
	var eh, ab, ei, co, ac, ej, ek, ad, cp, cq, cr, aP, cs, s, aQ, aR int32
	var C, aS, ct, aT, cu, ae, D, E, af, cv, cw, cx, cy, cz, aU, aV int32
	var aW, cA, ag, cB, cC, aX, el, aY, em, en, eo, aZ, ep, eq, er, es int32
	var et, eu, ah, ev, a0, ew, cD, ex, ey, cE, p, f, ai, ez, a1, cF int32
	var t, eA, cG, eB, eC, eD, eE, eF, cH, eG, cI, a2, a3, cJ, eH, cK int32
	var aj, eI, a4, ak, eJ, cL, a5, cM, eK, eL, cN, cO, eM, eN, F, eO int32
	var eP, cP, cQ, cR, eQ, eR, eS, eT, eU, al, eV, eW, eX, cS, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, cT, cU, cV, fa, fb, fc int32
	var fd, fe, ff, cW, fg, a6, a7, cX, cY, fh, cZ, q, am, c0, a8, c1 int32
	var fi, a9, c2, c3, an, ao, c4, ba, c5, bb, c6, c7, G, ap, fj, fk int32
	var fl, l, fm, aq, fn, fo, fp, H, c8, fq, fr, bc, fs, ft, fu, fv int32
	var fw, bd, be, fx, bf, bg, fy, fz, fA, fB, fC, fD, fE, bh, fF, c9 int32
	var da, db, dc, fG, fH, fI, bi, fJ, dd, de, fK, fL, ar, bj, df, dg int32
	var dh, fM, fN, as, bk, di, dj, dk, fO, bl, dl, fP, at, fQ, dm, dn int32
	var fR, fS, bm, fT, fU, fV, fW, bn, fX, do, dp int32
	var u int64
	_, _, _, _ = dV, d4, eO, fT
	au = float64(0)
	dt = m.G0
	c = dt - 160
	m.G0 = c
	du = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = du
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	bu = w - 9
	if uint32(bu) <= 31 {
		goto R
	}
S:
	if uint32((w-48)&255) < 10 {
		B = g
		goto d
	}
	bw = g + 1
	av = w - 34
	if 30 < uint32(av) {
		goto v
	}
	bx = int32(1) << (uint(av) % 32)
	if bx&1073750272 != 0 {
		ca = w
		goto T
	}
	if bx&33 != 0 {
		B = g
		goto d
	}
	if av != 12 {
		goto v
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if uint32((dv-48)&255) < 10 {
		B = g
		goto d
	}
	T = g
h:
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	ca = dU
T:
	cb = -1
	if ca&255 == 47 {
		goto U
	}
	cc = 9
V:
	A = 0
	m.StepsLeft = a - 1
	dV = Fn5642(m, l0, cb, cb, cc, A, A, A, A, A)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(b, uint32(l0)))
	aN = dX
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	switch dY - 9 {
	case 0, 1, 4, 23:
		goto X
	default:
	case 38:
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn5654(m, l0)
	b = m.M
	a = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
i:
	fW = *(*int32)(unsafe.Add(b, uint32(l0)))
	bn = fW
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	do = fX - 9
	if base.B2i32(23 < uint32(do))|base.B2i32(int32(1)<<(uint(do)%32)&8388627 == 0) == 0 {
		dp = bn + 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = dp
		bn = dp
		goto Y
	}
j:
	m.G0 = c + 160
	m.StepsLeft = a
	return
d:
	k = B
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	Y = o - 9
	if 31 < uint32(Y) {
		goto y
	}
	if int32(1)<<(uint(Y)%32)&8388627 == 0 {
		goto aa
	}
	ck = k + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = ck
	k = ck
	goto Z
ab:
	b9 = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b9
	g = b9
	goto Q
R:
	bv = int32(1) << (uint(bu) % 32)
	if bv&8388627 != 0 {
		goto ab
	}
	if bv&-2013265920 != 0 {
		B = g
		goto d
	}
	goto S
v:
	x = bw
	by = w
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = by&255 - 9
	bA = 0
	if base.B2i32(23 < uint32(bz))|base.B2i32(int32(1)<<(uint(bz)%32)&8388627 == bA) == bA {
		goto ad
	}
	r = x - 1
	bB = 50000
	aw = 0
	dx = m.G0
	e = dx - 16
	m.G0 = e
	bC = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	if bC < aw {
		goto ae
	}
	bE = bC & 255
	if aw == bE {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	bF = bE
af:
	bG = 0
	m.StepsLeft = a - 1
	dy = Fn6105(m, bF, bG)
	b = m.M
	a = m.StepsLeft
	if dy == 0 {
		h = r
		goto c
	}
	ax = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(bB) < uint32(ax) {
		goto z
	}
	n = r + ax
	ay = bB - ax
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	if 0 <= bH {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	bJ = Fn5075(m, n, e+12)
	b = m.M
	a = m.StepsLeft
	if bJ < 0 {
		h = n
		goto c
	}
	bK = bJ
ai:
	m.StepsLeft = a - 1
	dz = Fn6104(m, bK, bG)
	b = m.M
	a = m.StepsLeft
	if dz == 0 {
		h = n
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(ay) < uint32(az) {
		goto z
	}
	n = n + az
	ay = ay - az
	goto ag
ad:
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	x = x + 1
	by = dw
	goto ac
aj:
	bL = 8853499
	if base.B2i32(d == 0)|0 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aB = Fn18585(m, bL)
	b = m.M
	a = m.StepsLeft
	if aB <= 0 {
		goto ak
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bM == 0 {
		goto k
	}
	bN = 0
	if bN < aB {
		goto al
	}
	bO = bN
am:
	dG = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	i = d
	bP = bM
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bP&255 != dG {
		goto A
	}
	if i == bL {
		goto ao
	}
	y = 0
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(i+y))))
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[5]))))
	if bQ != dH {
		goto A
	}
	if y == bO-1 {
		goto aq
	}
	if bQ != 0 {
		y = y + 1
		goto ap
	}
	z = i
e:
	if z != 0 {
		goto ar
	}
	if d == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	bS = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	bT = 0
	if bT < bS {
		goto at
	}
	bU = bT
au:
	bV = bU
av:
	dL = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = bV
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(K+dL))))
	switch j - 32 {
	case 0:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto C
	case 15:
		R = j
		S = aC
		goto l
	default:
	}
	if j != 0 {
		goto C
	}
	R = j
	S = aC
l:
	dS = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dS].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)))
	if R&255 == 0 {
		T = aM
		goto h
	}
	if S != 0 {
		B = aM
		goto d
	}
	T = aM
	goto h
f:
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, c+128)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto j
ax:
	if h == 0 {
		goto ay
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == aA {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn5057(m, aA, h-aA)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if d != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	J = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if J == 0 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(b, uint32(J)+132))
	dD = *(*int32)(unsafe.Add(b, uint32(J)+128))
	m.StepsLeft = a - 1
	Fn5520(m, dC, 0, dD, 12, J+136)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto f
c:
	m.G0 = e + 16
	goto ax
ae:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	bD = Fn5075(m, r, e+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= bD {
		bF = bD
		goto af
	}
	h = r
	goto c
z:
	h = 0
	goto c
ah:
	bI = bH & 255
	if aw == bI {
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	bK = bI
	goto ai
ay:
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, c+144)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
k:
	z = 0
	goto e
ak:
	z = d
	goto e
al:
	bO = aB
	goto am
A:
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if bR != 0 {
		i = i + 1
		bP = bR
		goto an
	}
	goto k
ao:
	z = i
	goto e
aq:
	z = i
	goto e
ar:
	dI = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dI].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(b, uint32(l0)))
	T = dK
	goto h
as:
	bV = 0
	goto av
at:
	bU = bS
	goto au
B:
	K = K + 1
	goto aw
C:
	if base.B2i32(j == 13)|base.B2i32(uint32((j-9)&255) < 2) != 0 {
		goto B
	}
	if j != 40 {
		R = j
		S = aC
		goto l
	}
	if d != 0 {
		goto az
	}
	b8 = 0
aA:
	dQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(dQ+K))))
	R = dR
	S = base.B2i32(b8 == 0)
	goto l
az:
	aD = 1
	bW = 8687496
	if d == bW {
		goto aB
	}
	if d == 0 {
		goto aC
	}
	aE = d
	aF = bW
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if bX != dM {
		goto aE
	}
	bY = 1
	if bX != 0 {
		aE = aE + bY
		aF = aF + bY
		goto aD
	}
	L = 1
m:
	if L != 0 {
		Q = aD
		goto n
	}
	bZ = 8420240
	if d == bZ {
		goto aF
	}
	if d == 0 {
		goto aG
	}
	aG = d
	aH = bZ
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if b0 != dN {
		goto aI
	}
	b1 = 1
	if b0 != 0 {
		aG = aG + b1
		aH = aH + b1
		goto aH
	}
	N = 1
o:
	if N != 0 {
		Q = aD
		goto n
	}
	b2 = 8440204
	if d == b2 {
		goto aJ
	}
	if d == 0 {
		goto aK
	}
	aI = d
	aJ = b2
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if b3 != dO {
		goto aM
	}
	b4 = 1
	if b3 != 0 {
		aI = aI + b4
		aJ = aJ + b4
		goto aL
	}
	O = 1
p:
	if O != 0 {
		Q = aD
		goto n
	}
	b5 = 8562079
	if d == b5 {
		goto aN
	}
	if d == 0 {
		goto aO
	}
	aK = d
	aL = b5
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if b6 != dP {
		goto aQ
	}
	b7 = 1
	if b6 != 0 {
		aK = aK + b7
		aL = aL + b7
		goto aP
	}
	P = 1
q:
	Q = base.B2i32(P != 0)
n:
	b8 = Q
	goto aA
aB:
	L = 1
	goto m
aC:
	L = 0
	goto m
aE:
	L = 0
	goto m
aF:
	N = 1
	goto o
aG:
	N = 0
	goto o
aI:
	N = 0
	goto o
aJ:
	O = 1
	goto p
aK:
	O = 0
	goto p
aM:
	O = 0
	goto p
aN:
	P = 1
	goto q
aO:
	P = 0
	goto q
aQ:
	P = 0
	goto q
U:
	cc = 8
	goto V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)))
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if dZ != 47 {
		goto i
	}
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(U)+1)))
	if d0 != 47 {
		goto aR
	}
	V = U + 2
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = V
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	ce = d1 - 9
	cf = 0
	if base.B2i32(23 < uint32(ce))|base.B2i32(int32(1)<<(uint(ce)%32)&8388627 == cf) == cf {
		goto aT
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	d3 = *(*int32)(unsafe.Add(b, uint32(d2)+12))
	aO = 0
	m.StepsLeft = a - 1
	d4 = Fn5642(m, l0, d3, -1, 10, 6, 1, aO, aO, aO)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
r:
	m.StepsLeft = a - 1
	Fn5654(m, l0)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
D:
	d7 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d7 == 0 {
		goto w
	}
	goto i
X:
	cd = aN + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cd
	aN = cd
	goto W
aR:
	W = U + 1
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = W
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	switch X {
	case 0:
		goto D
	default:
	case 9, 10, 13, 32:
		goto aV
	}
	cg = base.I32_extend8_s(X)
	if base.B2i32(cg < 0)|base.B2i32(uint32((cg|32-97)&255) < 26) != 0 {
		goto r
	}
	ch = X - 42
	if int32(1)<<(uint(ch)%32)&4194321 != 0 {
		goto aW
	}
	ci = 0
aX:
	if ci != 0 {
		goto r
	}
	if X != 95 {
		goto D
	}
	goto r
aT:
	V = V + 1
	goto aS
aV:
	W = W + 1
	goto aU
aW:
	ci = base.B2i32(uint32(ch) <= 22)
	goto aX
s:
	fK = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if fK != 0 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(b, uint32(l0)))
	ar = fL
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	df = bj - 9
	dg = 0
	if base.B2i32(23 < uint32(df))|base.B2i32(int32(1)<<(uint(df)%32)&8388627 == dg) == dg {
		goto aZ
	}
	if bj == 91 {
		goto E
	}
	bl = ar
	dl = bj
a0:
	if dl != 47 {
		goto i
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+1)))
	if fP != 47 {
		goto x
	}
	at = bl + 2
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = at
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	dm = fQ - 9
	dn = 0
	if base.B2i32(23 < uint32(dm))|base.B2i32(int32(1)<<(uint(dm)%32)&8388627 == dn) == dn {
		goto a2
	}
	fR = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	fS = *(*int32)(unsafe.Add(b, uint32(fR)+12))
	bm = 0
	m.StepsLeft = a - 1
	fT = Fn5642(m, l0, fS, -1, 10, 6, 1, bm, bm, bm)
	b = m.M
	a = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto x
b:
	fI = *(*int32)(unsafe.Add(b, uint32(l0)))
	bi = fI
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	dd = fJ - 9
	if base.B2i32(23 < uint32(dd))|base.B2i32(int32(1)<<(uint(dd)%32)&8388627 == 0) != 0 {
		goto s
	}
	de = bi + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = de
	bi = de
	goto a3
F:
	fx = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	bf = -1
	*(*int32)(unsafe.Add(b, uint32(fx)+12)) = bf
	bg = 0
	m.StepsLeft = a - 1
	fy = Fn5642(m, l0, bf, bf, 12, bg, bg, bg, be, bd)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == -1 {
		goto a4
	}
a5:
	fE = *(*int32)(unsafe.Add(b, uint32(l0)))
	bh = fE
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fF = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	c9 = fF - 9
	da = 0
	if base.B2i32(23 < uint32(c9))|base.B2i32(int32(1)<<(uint(c9)%32)&8388627 == da) == da {
		goto a7
	}
	dc = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if dc == 0 {
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(dc)+196)))
	if fG&2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = 8681579
	m.StepsLeft = a - 1
	Fn5557(m, l0, 24, 8965463, c+96)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8630217
	m.StepsLeft = a - 1
	Fn5557(m, l0, 1, 8965463, c+16)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto b
g:
	if (am|32)&255 == 101 {
		goto a8
	}
	bt = v
a9:
	c7 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c7 == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(b, uint32(c7)+200))
	if G == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(b, uint32(G)+4))
	if ap == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(b, uint32(ap)+24))
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = fj
	*(*int32)(unsafe.Add(b, uint32(ap)+24)) = 0
	fk = *(*int32)(unsafe.Add(b, uint32(G)+16))
	*(*int32)(unsafe.Add(b, uint32(G)+16)) = fk - 1
	H = ap
ba:
	*(*float64)(unsafe.Add(b, uint32(H)+16)) = bt
	c8 = 3
	*(*int32)(unsafe.Add(b, uint32(H))) = c8
	fq = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	fr = *(*int32)(unsafe.Add(b, uint32(fq)+12))
	bc = 0
	m.StepsLeft = a - 1
	fs = Fn5642(m, l0, fr, -1, 11, c8, bc, bc, H, bc)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if fs != -1 {
		goto b
	}
	fu = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5562(m, fu, H)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto b
H:
	cV = 0
	m.StepsLeft = a - 1
	fa = Fn5642(m, l0, cU, -1, 13, cT, cV, cV, f, p)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == -1 {
		goto bb
	}
bc:
	cW = *(*int32)(unsafe.Add(b, uint32(l0)))
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(cW))))
	a6 = base.B2i32(fg == 0)
	a7 = cW
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a6 == 0 {
		goto bd
	}
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	cZ = fh - 9
	if base.B2i32(23 < uint32(cZ))|base.B2i32(int32(1)<<(uint(cZ)%32)&8388627 == 0) != 0 {
		goto b
	}
	a6 = 0
	goto I
be:
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, c+112)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto s
y:
	ac = o - 48
	if 10 <= uint32(ac&255) {
		goto bf
	}
bg:
	ek = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ek != 0 {
		goto b
	}
	if base.B2i32(o != 46)&base.B2i32(uint32(o) < 48) != 0 {
		goto bh
	}
	if uint32(ac&255) <= 9 {
		goto bi
	}
	s = k
	aQ = o
	I = au
bj:
	if aQ&255 != 46 {
		goto bk
	}
	aR = s + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = aR
	C = int32(*(*uint8)(unsafe.Add(b, uint32(s)+1)))
	if 48 <= uint32(C) {
		goto bl
	}
	if 10 <= uint32(ac&255) {
		goto G
	}
	ae = aR
	D = C
	E = 0
J:
	if 9 < uint32((D-48)&255) {
		goto bm
	}
	af = ae + 1
	cv = D
	cw = E
	bq = au
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = af
	cx = 255
	cy = 48
	br = base.F64_add(base.F64_mul(bq, float64(10)), base.F64_convert_i32_u(cv&cx-cy))
	cz = 1
	aU = af + cz
	aV = cw + cz
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	cA = aW - cy
	if 9 < uint32(cA&cx) {
		goto bo
	}
	if uint32(aV) < uint32(E+20) {
		af = aU
		cv = aW
		cw = aV
		bq = br
		goto bn
	}
bo:
	m.StepsLeft = a - 1
	dq = Fn18512(m, float64(10), base.F64_convert_i32_u(aV))
	b = m.M
	a = m.StepsLeft
	bs = base.F64_add(I, base.F64_div(br, dq))
	if 9 < uint32(cA&255) {
		goto bp
	}
	ag = aU
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ag
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cC = ag + 1
	if uint32((cB-48)&255) < 10 {
		ag = cC
		goto bq
	}
	q = cC - 1
	am = cB
	v = bs
	goto g
br:
	m.StepsLeft = a - 1
	Fn5639(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if eg != 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(b, uint32(l0)))
	eh = int32(*(*uint8)(unsafe.Add(b, uint32(cn))))
	if eh != 41 {
		goto be
	}
	ab = cn + 1
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ab
	ei = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	co = ei - 9
	if base.B2i32(23 < uint32(co))|base.B2i32(int32(1)<<(uint(co)%32)&8388627 == 0) != 0 {
		goto b
	}
	ab = ab + 1
	goto bs
bt:
	*(*int32)(unsafe.Add(b, uint32(l0))) = k + 1
	m.StepsLeft = a - 1
	aa = Fn5637(m, l0)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if aa != 0 {
		goto bu
	}
bv:
	ec = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[ec].(func(*base.Module, int32))(m, aa)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 8703992
	m.StepsLeft = a - 1
	Fn5557(m, l0, 4, 8965463, c+80)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
aa:
	if Y == 27 {
		goto bt
	}
	if Y != 31 {
		goto y
	}
	Z = k + 1
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = Z
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	cj = d8 - 9
	if base.B2i32(23 < uint32(cj))|base.B2i32(int32(1)<<(uint(cj)%32)&8388627 == 0) != 0 {
		goto br
	}
	Z = Z + 1
	goto bw
bu:
	cl = *(*int32)(unsafe.Add(b, uint32(l0)))
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	if ea != 58 {
		goto bx
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = cl + 1
	m.StepsLeft = a - 1
	cm = Fn5637(m, l0)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if cm != 0 {
		bd = aa
		be = cm
		goto F
	}
	goto bv
bx:
	bd = 0
	be = aa
	goto F
bh:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8630217
	m.StepsLeft = a - 1
	Fn5557(m, l0, 1, 8965463, c)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
bm:
	m.StepsLeft = a - 1
	dr = Fn18512(m, float64(10), base.F64_convert_i32_u(E))
	b = m.M
	a = m.StepsLeft
	q = ae
	am = D
	v = base.F64_add(I, base.F64_div(float64(0), dr))
	goto g
K:
	m.StepsLeft = a - 1
	ah = Fn5637(m, l0)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if ah == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)))
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if ew != 58 {
		goto by
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = a0 + 1
	m.StepsLeft = a - 1
	cD = Fn5637(m, l0)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if cD == 0 {
		goto L
	}
	ey = *(*int32)(unsafe.Add(b, uint32(l0)))
	cE = ey
	p = ah
	f = cD
bz:
	ai = cE
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	a1 = ez - 9
	if 31 < uint32(a1) {
		goto M
	}
	if int32(1)<<(uint(a1)%32)&8388627 != 0 {
		goto bB
	}
	if a1 != 31 {
		goto M
	}
	t = ai + 1
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	cG = eA - 9
	if base.B2i32(23 < uint32(cG))|base.B2i32(int32(1)<<(uint(cG)%32)&8388627 == 0) != 0 {
		goto bD
	}
	t = t + 1
	goto bC
bE:
	m.StepsLeft = a - 1
	aX = Fn5655(m, l0)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aY = Fn5588(m, l0, aX)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if aY == 0 {
		goto bF
	}
	en = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eo = *(*int32)(unsafe.Add(b, uint32(en)+12))
	aZ = 0
	m.StepsLeft = a - 1
	ep = Fn5642(m, l0, eo, -1, 11, 4, aZ, aZ, aY, aZ)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != -1 {
		goto N
	}
	er = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5562(m, er, aY)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
N:
	et = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[et].(func(*base.Module, int32))(m, aX)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto b
bf:
	switch o - 34 {
	case 0, 5:
		goto bE
	default:
		goto K
	case 12:
	}
	ej = int32(*(*uint8)(unsafe.Add(b, uint32(k+1))))
	if 9 < uint32((ej-48)&255) {
		goto K
	}
	goto bg
bi:
	ad = k + 1
	cp = o
	bo = au
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ad
	cq = 255
	cr = 48
	bp = base.F64_add(base.F64_mul(bo, float64(10)), base.F64_convert_i32_u(cp&cq-cr))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	cs = ad + 1
	if uint32((aP-cr)&cq) < 10 {
		ad = cs
		cp = aP
		bo = bp
		goto bG
	}
	s = cs - 1
	aQ = aP
	I = bp
	goto bj
bk:
	q = s
	am = aQ
	v = I
	goto g
bH:
	if C != 48 {
		goto bI
	}
	aS = 2
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = s + aS
	*(*int32)(unsafe.Add(b, uint32(l0))) = ct
	aT = aS + 1
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ct))))
	if cu == 48 {
		aS = aT
		goto bJ
	}
	ae = s + aT - 1
	D = cu
	E = aT - 2
	goto J
bl:
	if base.B2i32(uint32(ac&255) < 10)|base.B2i32(uint32(C) < 58) != 0 {
		goto bH
	}
	goto G
bI:
	ae = aR
	D = C
	E = 0
	goto J
bp:
	q = aU - 1
	am = aW
	v = bs
	goto g
bF:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	goto N
L:
	e5 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[e5].(func(*base.Module, int32))(m, ah)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, c+32)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto b
by:
	cE = a0
	p = 0
	f = ah
	goto bz
bD:
	cH = 1
	if p != 0 {
		a4 = t
		ak = cH
		goto O
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eG != 99 {
		a4 = t
		ak = cH
		goto O
	}
	cI = 8433222
	if f == cI {
		goto bK
	}
	if f == 0 {
		goto bL
	}
	a2 = f
	a3 = cI
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if cJ != eH {
		goto bN
	}
	cK = 1
	if cJ != 0 {
		a2 = a2 + cK
		a3 = a3 + cK
		goto bM
	}
	aj = 1
u:
	eI = *(*int32)(unsafe.Add(b, uint32(l0)))
	a4 = eI
	ak = base.B2i32(aj == 0)
O:
	eJ = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	cL = -1
	*(*int32)(unsafe.Add(b, uint32(eJ)+12)) = cL
	a5 = 0
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if base.B2i32(cM == a5)|base.B2i32(cM == 41) != 0 {
		cT = a5
		cU = cL
		goto H
	}
	m.StepsLeft = a - 1
	Fn5639(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if eL == 0 {
		goto bO
	}
bP:
	e1 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[e1].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[e3].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto b
bQ:
	eB = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eB].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eD].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, c+48)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto b
M:
	goto bQ
bB:
	cF = ai + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cF
	ai = cF
	goto bA
bK:
	aj = 1
	goto u
bL:
	aj = 0
	goto u
bN:
	aj = 0
	goto u
bO:
	cN = -1
	cO = a5
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eM = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eN = *(*int32)(unsafe.Add(b, uint32(eM)+12))
	F = 0
	m.StepsLeft = a - 1
	eO = Fn5642(m, l0, cN, eN, 14, F, F, F, F, F)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cP = cO + 1
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	if cR != 44 {
		goto bS
	}
	al = cQ + 1
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = al
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	switch eV {
	case 0:
		goto P
	default:
	case 9, 10, 13, 32:
		goto bU
	}
	cS = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eY = *(*int32)(unsafe.Add(b, uint32(cS)+12))
	*(*int32)(unsafe.Add(b, uint32(cS)+12)) = -1
	m.StepsLeft = a - 1
	Fn5639(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e0 == 0 {
		cN = eY
		cO = cP
		goto bR
	}
	goto bP
P:
	eW = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eX = *(*int32)(unsafe.Add(b, uint32(eW)+12))
	cT = cP
	cU = eX
	goto H
bS:
	if cR == 41 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eQ].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eS].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, c - -64)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto b
bU:
	al = al + 1
	goto bT
bb:
	fc = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fc].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fe].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto bc
bd:
	cX = 1
	cY = a7 + cX
	*(*int32)(unsafe.Add(b, uint32(l0))) = cY
	a6 = cX
	a7 = cY
	goto I
a8:
	c0 = q + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c0
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(q)+1)))
	switch a8 - 43 {
	case 0, 2:
		goto bV
	default:
		a9 = a8
		c2 = c0
	}
bW:
	c3 = 0
	if uint32((a9-48)&255) <= 9 {
		goto bX
	}
	bb = c3
bY:
	if a8 == 45 {
		goto bZ
	}
	c6 = bb
b0:
	m.StepsLeft = a - 1
	ds = Fn18512(m, float64(10), base.F64_convert_i32_s(c6))
	b = m.M
	a = m.StepsLeft
	bt = base.F64_mul(v, ds)
	goto a9
bV:
	c1 = q + 2
	*(*int32)(unsafe.Add(b, uint32(l0))) = c1
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(q)+2)))
	a9 = fi
	c2 = c1
	goto bW
bX:
	an = c3
	ao = c2 + 1
	c4 = a9
b1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ao
	if an < 1000000 {
		goto b2
	}
	ba = an
b3:
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if uint32((c5-48)&255) < 10 {
		an = ba
		ao = ao + 1
		c4 = c5
		goto b1
	}
	bb = ba
	goto bY
b2:
	ba = an*10 + c4&255 - 48
	goto b3
bZ:
	c6 = 0 - bb
	goto b0
t:
	fl = *(*int32)(unsafe.Add(b, _consts[7]))
	m.StepsLeft = a - 1
	l = m.T0[fl].(func(*base.Module, int32) int32)(m, 48)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if l != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aq != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	goto b
b4:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(l))) = u
	H = l
	goto ba
b5:
	fn = *(*int32)(unsafe.Add(b, uint32(aq)+132))
	fo = *(*int32)(unsafe.Add(b, uint32(aq)+128))
	m.StepsLeft = a - 1
	Fn5520(m, fn, 0, fo, 12, aq+136)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b6
a4:
	fA = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fA].(func(*base.Module, int32))(m, bd)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fC].(func(*base.Module, int32))(m, be)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto a5
a7:
	db = bh + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = db
	bh = db
	goto a6
aZ:
	dh = ar + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = dh
	ar = dh
	goto aY
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5656(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(b, uint32(l0)))
	as = fN
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	di = bk - 9
	dj = 0
	if base.B2i32(23 < uint32(di))|base.B2i32(int32(1)<<(uint(di)%32)&8388627 == dj) == dj {
		goto b8
	}
	if bk == 91 {
		goto E
	}
	fO = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if fO != 0 {
		goto j
	}
	bl = as
	dl = bk
	goto a0
b8:
	dk = as + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = dk
	as = dk
	goto b7
a2:
	at = at + 1
	goto a1
}
func Fn5654(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, d, y, n, e, z, o, p, A, B, k, C, D int32
	var E, F, G, f, H, g, I, h, J, q, i, K, r, s, L, N int32
	var l, O, P, Q, R, j, S, t, u int32
	_, _ = C, O
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = v + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	switch w - 9 {
	case 0, 1, 4, 23:
		goto e
	default:
	case 38:
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn5657(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = G
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch H - 9 {
	case 0, 1, 4, 23:
		goto h
	default:
	case 38:
		goto i
	}
c:
	m.StepsLeft = a
	return
f:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if x != 47 {
		goto j
	}
	e = c + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = z - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == p) == p {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	k = 0
	m.StepsLeft = a - 1
	C = Fn5642(m, l0, B, -1, 10, 6, 1, k, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	c = c + 1
	goto d
j:
	d = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = y - 9
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == 0) != 0 {
		goto b
	}
	d = d + 1
	goto m
l:
	e = e + 1
	goto k
a:
	m.StepsLeft = a
	return
h:
	u = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	f = u
	goto g
i:
	g = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if I != 47 {
		goto o
	}
	i = g + 2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = K - 9
	s = 0
	if base.B2i32(23 < uint32(r))|base.B2i32(int32(1)<<(uint(r)%32)&8388627 == s) == s {
		goto q
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(b, uint32(L)+12))
	l = 0
	m.StepsLeft = a - 1
	O = Fn5642(m, l0, N, -1, 10, 6, 1, l, l, l)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
r:
	m.StepsLeft = a - 1
	Fn5657(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = R
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch S - 9 {
	case 0, 1, 4, 23:
		goto t
	default:
		goto c
	case 38:
		g = j
		goto n
	}
o:
	h = g + 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = J - 9
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == 0) != 0 {
		goto r
	}
	h = h + 1
	goto u
q:
	i = i + 1
	goto p
t:
	t = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	j = t
	goto s
}
func Fn5656(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, x, i, y, e, j, k, l, n, f, z, o, p, A, B int32
	var C, D, E, F, q, c, G, H, r, I, J, s, g, h, t, u int32
	var K, v int32
	_ = G
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	e = x
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	k = j - 9
	l = 0
	if base.B2i32(23 < uint32(k))|base.B2i32(int32(1)<<(uint(k)%32)&8388627 == l) == l {
		goto f
	}
	if j != 91 {
		goto c
	}
	f = e + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	o = z - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == p) == p {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = -1
	m.StepsLeft = a - 1
	Fn5639(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if D != 93 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(E)+12))
	if l1 != 0 {
		goto i
	}
	q = 15
j:
	c = 0
	m.StepsLeft = a - 1
	G = Fn5642(m, l0, y, F, q, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if I == 0 {
		goto k
	}
	s = 0
l:
	g = r
	h = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	v = K - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		goto b
	}
	h = 0
	goto d
f:
	n = e + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	e = n
	goto e
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
k:
	s = 1
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8652058
	m.StepsLeft = a - 1
	Fn5557(m, l0, 6, 8965463, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	f = f + 1
	goto g
a:
	m.StepsLeft = a
	return
i:
	q = 16
	goto j
m:
	t = 1
	u = g + t
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	g = u
	h = t
	goto d
}
func Fn5657(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, cr, g, cs, r, ct, cu, z, cv, aQ, A, cw, aR, aS, cx, cy int32
	var aT, X, cz, cA, c, cB, i, cC, aU, Y, Z, aV, cD, aW, B, aX int32
	var aa, ab, aY, cE, aZ, C, a0, ac, ad, a1, cF, a2, D, a3, ae, af int32
	var a4, cG, a5, E, a6, ag, ah, a7, cH, a8, v, a9, ai, aj, ba, cI int32
	var bb, F, bc, bd, ak, al, be, cJ, bf, w, bg, am, an, bh, cK, bi int32
	var G, bj, bk, ao, ap, bl, cL, bm, H, bn, aq, ar, bo, cM, bp, I int32
	var bq, as, at, br, cN, bs, J, bt, au, av, bu, cO, bv, K, bw, aw int32
	var bx, ax, ay, by, cP, bz, L, az, h, cQ, s, cR, cS, cT, cU, bA int32
	var bB, cV, bC, e, f, cW, cX, cY, cZ, x, aA, bD, bE, bF, bG, bH int32
	var c0, bI, c1, bJ, d, y, o, aB, aC, bK, aD, aE, bL, c2, bM, N int32
	var bN, aF, aG, bO, c3, bP, O, bQ, aH, aI, bR, c4, bS, P, bT, aJ int32
	var aK, bU, c5, bV, Q, bW, aL, R, c6, S, bX, bY, bZ, b0, b1, c7 int32
	var c8, b2, c9, da, db, dc, T, b3, b4, b5, b6, b7, U, b8, aM, b9 int32
	var ca, cb, dd, de, df, cc, dg, cd, ce, dh, di, t, u, j, dj, V int32
	var dk, dl, cf, W, cg, ch, dm, ci, dn, do, dp, aN, cj, dq, dr, aO int32
	var ds, dt, du, ck, dv, dw, dx, dy, dz, dA, k, l, p, q, cl, dB int32
	var dC, aP, cm, cn, co, cp, dD, dE, dF, dG, dH, cq, dI, dJ, dK, dL int32
	var dM, dN int32
	_ = cz
	n = 0
	cr = m.G0
	g = cr - 80
	m.G0 = g
	cs = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = cs + 1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(r-1))))
	switch ct - 9 {
	case 0, 1, 4, 23:
		goto E
	default:
	case 33:
		bC = n
		goto w
	case 37:
		goto F
	}
	m.StepsLeft = a - 1
	c = Fn5637(m, l0)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if c != 0 {
		goto G
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(b, uint32(l0)))
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if cV != 64 {
		e = bA
		f = 4
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = bB + 1
	e = bA
	f = 3
b:
	cW = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if cW != 0 {
		goto H
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = cZ
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bD = aA - 9
	bE = 0
	if base.B2i32(23 < uint32(bD))|base.B2i32(int32(1)<<(uint(bD)%32)&8388627 == bE) == bE {
		goto J
	}
	if e|base.B2i32(aA != 42) == 0 {
		goto K
	}
	if e == 0 {
		goto L
	}
	bJ = x
	d = e
	y = aA
M:
	o = bJ + 1
	aB = y
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = aB - 9
	if 31 < uint32(aC) {
		goto x
	}
	if int32(1)<<(uint(aC)%32)&8388627 != 0 {
		goto O
	}
	if aC != 31 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	bK = 8440204
	if d == bK {
		goto P
	}
	if d == 0 {
		goto Q
	}
	aD = d
	aE = bK
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if bL != c2 {
		goto S
	}
	bM = 1
	if bL != 0 {
		aD = aD + bM
		aE = aE + bM
		goto R
	}
	N = 1
f:
	if N != 0 {
		goto T
	}
	bN = 8687496
	if d == bN {
		goto U
	}
	if d == 0 {
		goto V
	}
	aF = d
	aG = bN
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if bO != c3 {
		goto X
	}
	bP = 1
	if bO != 0 {
		aF = aF + bP
		aG = aG + bP
		goto W
	}
	O = 1
g:
	if O != 0 {
		aL = 0
		R = n
		goto y
	}
	bQ = 8562079
	if d == bQ {
		goto Y
	}
	if d == 0 {
		goto Z
	}
	aH = d
	aI = bQ
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bR != c4 {
		goto ab
	}
	bS = 1
	if bR != 0 {
		aH = aH + bS
		aI = aI + bS
		goto aa
	}
	P = 1
h:
	if P != 0 {
		goto ac
	}
	bT = 8420240
	if d == bT {
		goto ad
	}
	if d == 0 {
		goto ae
	}
	aJ = d
	aK = bT
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bU != c5 {
		goto ag
	}
	bV = 1
	if bU != 0 {
		aJ = aJ + bV
		aK = aK + bV
		goto af
	}
	Q = 1
i:
	if Q == 0 {
		goto ah
	}
	bW = 3
ai:
	aL = 0
	R = bW
y:
	c6 = *(*int32)(unsafe.Add(b, uint32(l0)))
	S = c6
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bY = bX - 9
	bZ = 0
	if base.B2i32(23 < uint32(bY))|base.B2i32(int32(1)<<(uint(bY)%32)&8388627 == bZ) == bZ {
		goto ak
	}
	b1 = 1
	if aL != 0 {
		goto al
	}
	b7 = S
	U = d
	b8 = bX
	aM = b1
am:
	if b8 != 41 {
		goto an
	}
	b9 = b7
	ca = U
	cb = aM
ao:
	*(*int32)(unsafe.Add(b, uint32(l0))) = b9 + 1
	k = ca
	l = 0
	p = cb
	q = R
d:
	cl = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	dB = *(*int32)(unsafe.Add(b, uint32(cl)+12))
	*(*int32)(unsafe.Add(b, uint32(cl)+12)) = -1
	dC = *(*int32)(unsafe.Add(b, uint32(l0)))
	aP = dC
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	cn = cm - 9
	co = 0
	if base.B2i32(23 < uint32(cn))|base.B2i32(int32(1)<<(uint(cn)%32)&8388627 == co) == co {
		goto aq
	}
	if cm == 91 {
		goto z
	}
	cq = -1
ar:
	m.StepsLeft = a - 1
	dI = Fn5642(m, l0, dB, cq, 10, f, p, q, l, k)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != -1 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dK].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dM].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
e:
	m.G0 = g + 80
	m.StepsLeft = a
	return
w:
	e = bC
	f = 4
	goto b
F:
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if cu != 46 {
		goto as
	}
	A = r + 1
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aR = cw - 9
	aS = 0
	if base.B2i32(23 < uint32(aR))|base.B2i32(int32(1)<<(uint(aR)%32)&8388627 == aS) == aS {
		goto au
	}
	cx = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	cy = *(*int32)(unsafe.Add(b, uint32(cx)+12))
	aT = 10
	X = 0
	m.StepsLeft = a - 1
	cz = Fn5642(m, l0, cy, -1, aT, aT, 1, X, X, X)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto e
E:
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	r = r + 1
	goto D
as:
	z = r
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = z
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aQ = cv - 9
	if base.B2i32(23 < uint32(aQ))|base.B2i32(int32(1)<<(uint(aQ)%32)&8388627 == 0) != 0 {
		goto e
	}
	z = z + 1
	goto av
au:
	A = A + 1
	goto at
a:
	m.StepsLeft = a
	return
G:
	i = 4
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch cC - 97 {
	case 0:
		goto aw
	default:
		e = c
		f = i
		goto b
	case 2:
		goto ax
	case 3:
		goto ay
	case 5:
		goto az
	case 13:
		goto aA
	case 15:
		goto aB
	case 18:
		goto aC
	}
c:
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = cQ + 1
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(s-1))))
	switch cR - 9 {
	case 0, 1, 4, 23:
		goto aE
	default:
		e = c
		f = i
		goto b
	case 49:
		goto aF
	}
aG:
	h = 6
	goto c
aH:
	if C != 0 {
		goto aI
	}
	az = base.B2i32(B != 0)
aJ:
	if az != 0 {
		h = az
		goto c
	}
	e = c
	f = i
	goto b
aC:
	bx = 8634943
	if c == bx {
		goto aK
	}
	if c == 0 {
		goto aL
	}
	ax = c
	ay = bx
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if by != cP {
		goto aN
	}
	bz = 1
	if by != 0 {
		ax = ax + bz
		ay = ay + bz
		goto aM
	}
	L = 1
j:
	if L == 0 {
		e = c
		f = i
		goto b
	}
	h = 13
	goto c
aB:
	bn = 8438193
	if c == bn {
		goto aO
	}
	if c == 0 {
		goto aP
	}
	aq = c
	ar = bn
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bo != cM {
		goto aR
	}
	bp = 1
	if bo != 0 {
		aq = aq + bp
		ar = ar + bp
		goto aQ
	}
	I = 1
k:
	bq = 8631164
	if c == bq {
		goto aS
	}
	if c == 0 {
		goto aT
	}
	as = c
	at = bq
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if br != cN {
		goto aV
	}
	bs = 1
	if br != 0 {
		as = as + bs
		at = at + bs
		goto aU
	}
	J = 1
l:
	bt = 8628621
	if c == bt {
		goto aW
	}
	if c == 0 {
		goto aX
	}
	au = c
	av = bt
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bu != cO {
		goto aZ
	}
	bv = 1
	if bu != 0 {
		au = au + bv
		av = av + bv
		goto aY
	}
	K = 1
m:
	if K == 0 {
		goto a0
	}
	h = 12
	goto c
aA:
	bk = 8706238
	if c == bk {
		goto a1
	}
	if c == 0 {
		goto a2
	}
	ao = c
	ap = bk
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bl != cL {
		goto a4
	}
	bm = 1
	if bl != 0 {
		ao = ao + bm
		ap = ap + bm
		goto a3
	}
	H = 1
n:
	if H == 0 {
		e = c
		f = i
		goto b
	}
	h = 9
	goto c
az:
	bd = 8622450
	if c == bd {
		goto a5
	}
	if c == 0 {
		goto a6
	}
	ak = c
	al = bd
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if be != cJ {
		goto a8
	}
	bf = 1
	if be != 0 {
		ak = ak + bf
		al = al + bf
		goto a7
	}
	w = 1
o:
	bg = 8628603
	if c == bg {
		goto a9
	}
	if c == 0 {
		goto ba
	}
	am = c
	an = bg
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bh != cK {
		goto bc
	}
	bi = 1
	if bh != 0 {
		am = am + bi
		an = an + bi
		goto bb
	}
	G = 1
p:
	if G == 0 {
		goto bd
	}
	h = 8
	goto c
ay:
	a6 = 8443847
	if c == a6 {
		goto be
	}
	if c == 0 {
		goto bf
	}
	ag = c
	ah = a6
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if a7 != cH {
		goto bh
	}
	a8 = 1
	if a7 != 0 {
		ag = ag + a8
		ah = ah + a8
		goto bg
	}
	v = 1
q:
	a9 = 8634912
	if c == a9 {
		goto bi
	}
	if c == 0 {
		goto bj
	}
	ai = c
	aj = a9
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if ba != cI {
		goto bl
	}
	bb = 1
	if ba != 0 {
		ai = ai + bb
		aj = aj + bb
		goto bk
	}
	F = 1
r:
	if F != 0 {
		goto aG
	}
	if v != 0 {
		goto bm
	}
	bc = 0
bn:
	if v != 0 {
		h = bc
		goto c
	}
	e = c
	f = i
	goto b
ax:
	a3 = 8714916
	if c == a3 {
		goto bo
	}
	if c == 0 {
		goto bp
	}
	ae = c
	af = a3
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if a4 != cG {
		goto br
	}
	a5 = 1
	if a4 != 0 {
		ae = ae + a5
		af = af + a5
		goto bq
	}
	E = 1
s:
	if E != 0 {
		h = 4
		goto c
	}
	bC = c
	goto w
aw:
	aU = 8517685
	if c == aU {
		goto bs
	}
	if c == 0 {
		goto bt
	}
	Y = c
	Z = aU
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if aV != cD {
		goto bv
	}
	aW = 1
	if aV != 0 {
		Y = Y + aW
		Z = Z + aW
		goto bu
	}
	B = 1
t:
	aX = 8634931
	if c == aX {
		goto bw
	}
	if c == 0 {
		goto bx
	}
	aa = c
	ab = aX
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if aY != cE {
		goto bz
	}
	aZ = 1
	if aY != 0 {
		aa = aa + aZ
		ab = ab + aZ
		goto by
	}
	C = 1
u:
	a0 = 8645937
	if c == a0 {
		goto bA
	}
	if c == 0 {
		goto bB
	}
	ac = c
	ad = a0
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if a1 != cF {
		goto bD
	}
	a2 = 1
	if a1 != 0 {
		ac = ac + a2
		ad = ad + a2
		goto bC
	}
	D = 1
v:
	if D == 0 {
		goto aH
	}
	h = 3
	goto c
bs:
	B = 1
	goto t
bt:
	B = 0
	goto t
bv:
	B = 0
	goto t
bw:
	C = 1
	goto u
bx:
	C = 0
	goto u
bz:
	C = 0
	goto u
bA:
	D = 1
	goto v
bB:
	D = 0
	goto v
bD:
	D = 0
	goto v
bo:
	E = 1
	goto s
bp:
	E = 0
	goto s
br:
	E = 0
	goto s
be:
	v = 1
	goto q
bf:
	v = 0
	goto q
bh:
	v = 0
	goto q
bi:
	F = 1
	goto r
bj:
	F = 0
	goto r
bl:
	F = 0
	goto r
bm:
	bc = 5
	goto bn
a5:
	w = 1
	goto o
a6:
	w = 0
	goto o
a8:
	w = 0
	goto o
a9:
	G = 1
	goto p
ba:
	G = 0
	goto p
bc:
	G = 0
	goto p
bd:
	if w != 0 {
		goto bE
	}
	bj = 0
bF:
	if w != 0 {
		h = bj
		goto c
	}
	e = c
	f = i
	goto b
bE:
	bj = 7
	goto bF
a1:
	H = 1
	goto n
a2:
	H = 0
	goto n
a4:
	H = 0
	goto n
aO:
	I = 1
	goto k
aP:
	I = 0
	goto k
aR:
	I = 0
	goto k
aS:
	J = 1
	goto l
aT:
	J = 0
	goto l
aV:
	J = 0
	goto l
aW:
	K = 1
	goto m
aX:
	K = 0
	goto m
aZ:
	K = 0
	goto m
a0:
	if I != 0 {
		goto bG
	}
	bw = 0
bH:
	if J != 0 {
		goto bI
	}
	aw = bw
bJ:
	if aw != 0 {
		h = aw
		goto c
	}
	e = c
	f = i
	goto b
bG:
	bw = 10
	goto bH
bI:
	aw = 11
	goto bJ
aK:
	L = 1
	goto j
aL:
	L = 0
	goto j
aN:
	L = 0
	goto j
aI:
	az = 2
	goto aJ
aF:
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if cS != 58 {
		e = c
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = s + 1
	cT = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[cT].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e = 0
	f = h
	goto b
aE:
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	s = s + 1
	goto aD
H:
	cX = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[cX].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
J:
	bF = x + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = bF
	x = bF
	goto I
K:
	*(*int32)(unsafe.Add(b, uint32(l0))) = x + 1
	bG = 0
	k = bG
	l = bG
	p = 3
	q = n
	goto d
bK:
	*(*int32)(unsafe.Add(b, uint32(g))) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, g)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto e
L:
	m.StepsLeft = a - 1
	bH = Fn5637(m, l0)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bH == 0 {
		goto bK
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l0)))
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	bJ = bI
	d = bH
	y = c1
	goto M
ah:
	dx = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dx].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+48)) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, g+48)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto e
O:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	o = o + 1
	aB = dw
	goto N
x:
	if base.B2i32(base.B2i32(y != 13)&base.B2i32(uint32((y-11)&255) < 254)&base.B2i32(y != 32) == 0)|base.B2i32(aB != 58) != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if dg == 42 {
		goto bM
	}
	cd = 5
	m.StepsLeft = a - 1
	ce = Fn5637(m, l0)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if ce != 0 {
		t = ce
		u = cd
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, g+32)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	t = 0
	u = cd
A:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(j)+196)))
	if dj&1 == 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	V = 0
	if base.B2i32(j == V)|base.B2i32(d == V) != 0 {
		aO = V
		goto B
	}
	m.StepsLeft = a - 1
	dk = Fn5061(m, d, 8598245)
	b = m.M
	a = m.StepsLeft
	if dk != 0 {
		aO = 8705941
		goto B
	}
	dl = *(*int32)(unsafe.Add(b, uint32(j)+56))
	if dl == 0 {
		goto C
	}
	cf = *(*int32)(unsafe.Add(b, uint32(j)+60))
	if cf <= 0 {
		goto C
	}
	W = 0
	cg = cf
	ch = V
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dm = *(*int32)(unsafe.Add(b, uint32(j)+56))
	ci = *(*int32)(unsafe.Add(b, uint32(dm+W)))
	if ci != 0 {
		goto bO
	}
	aN = cg
bP:
	cj = ch + 1
	if cj < aN {
		W = W + 4
		cg = aN
		ch = cj
		goto bN
	}
C:
	dq = *(*int32)(unsafe.Add(b, uint32(j)+88))
	m.StepsLeft = a - 1
	dr = Fn5148(m, dq, d)
	b = m.M
	a = m.StepsLeft
	aO = dr
B:
	ck = aO
bQ:
	if ck != 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = d
	m.StepsLeft = a - 1
	Fn5557(m, l0, 19, 8964427, g+16)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	k = t
	l = d
	p = u
	q = n
	goto d
P:
	N = 1
	goto f
Q:
	N = 0
	goto f
S:
	N = 0
	goto f
T:
	bW = 8
	goto ai
U:
	O = 1
	goto g
V:
	O = 0
	goto g
X:
	O = 0
	goto g
Y:
	P = 1
	goto h
Z:
	P = 0
	goto h
ab:
	P = 0
	goto h
ac:
	aL = 1
	R = 7
	goto y
ad:
	Q = 1
	goto i
ae:
	Q = 0
	goto i
ag:
	Q = 0
	goto i
ak:
	b0 = S + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b0
	S = b0
	goto aj
an:
	if U != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(b, uint32(g)+64)) = 8705735
	m.StepsLeft = a - 1
	Fn5557(m, l0, 8, 8965463, g - -64)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cc = 0
	k = cc
	l = cc
	p = aM
	q = R
	goto d
al:
	c7 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[c7].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(l0)))
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if c9 == 41 {
		b9 = b2
		ca = 0
		cb = b1
		goto ao
	}
	m.StepsLeft = a - 1
	da = Fn5655(m, l0)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(b, uint32(l0)))
	T = dc
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	b4 = b3 - 9
	b5 = 0
	if base.B2i32(23 < uint32(b4))|base.B2i32(int32(1)<<(uint(b4)%32)&8388627 == b5) != b5 {
		b7 = T
		U = da
		b8 = b3
		aM = 2
		goto am
	}
	b6 = T + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b6
	T = b6
	goto bT
bR:
	dd = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dd].(func(*base.Module, int32))(m, U)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto bS
bL:
	k = d
	l = 0
	p = 5
	q = n
	goto d
bM:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o + 1
	t = 0
	u = 3
	goto A
bU:
	ds = *(*int32)(unsafe.Add(b, uint32(j)+56))
	dt = *(*int32)(unsafe.Add(b, uint32(ds+W)))
	du = *(*int32)(unsafe.Add(b, uint32(dt)+8))
	ck = du
	goto bQ
bO:
	dn = *(*int32)(unsafe.Add(b, uint32(ci)+12))
	m.StepsLeft = a - 1
	do = Fn5061(m, dn, d)
	b = m.M
	a = m.StepsLeft
	if do != 0 {
		goto bU
	}
	dp = *(*int32)(unsafe.Add(b, uint32(j)+60))
	aN = dp
	goto bP
aq:
	cp = aP + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cp
	aP = cp
	goto ap
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5656(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(b, uint32(l0)))
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(dE))))
	if dF == 91 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	dH = *(*int32)(unsafe.Add(b, uint32(dG)+12))
	cq = dH
	goto ar
}
func Fn5726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, at, e, au, D, av, E, aw, ax, ay, az, F, aA, aB, r, G int32
	var s, t, H, aC, I, o, aD, u, J, v, w, K, aE, L, p, aF int32
	var N, aG, aH, aI, f, aJ, O, aK, P, aL, aM, aN, aO, i, Q, x int32
	var R, aP, aQ, aR, aS, aT, S, aU, aV, aW, aX, aY, T, U, V, j int32
	var aZ, a0, c, k, y, a1, W, X, a2, Y, Z, a3, z, a4, a5, a6 int32
	var aa, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var ab, bm, bn, bo, ac, bp, ad, bq, ae, br, bs, bt, bu, bv, bw, af int32
	var bx, by, bz, ag, bA, bB, ah, bC, bD, bE, bF, bG, bH, ai, bI, bJ int32
	var bK, bL, bM, bN, bO, aj, bP, bQ, bR, bS, bT, bU, ak, bV, al, bW int32
	var bX, bY, am, bZ, b0, b1, b2, b3, b4, an, b5, b6, b7, b8, b9, ca int32
	var ao, cb, A, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, d, l, ap, aq, ar, as, g, h, B int32
	var n, q int64
	_, _, _, _, _, _ = aP, aR, aU, bu, b2, b8
	C = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	e = m.T0[at].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aA == F {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aB != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 8541375
	if r == G {
		goto m
	}
	if r == 0 {
		goto n
	}
	s = r
	t = G
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if H != aC {
		goto p
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto o
	}
	o = 1
f:
	if o == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	J = 8895560
	if u == J {
		goto q
	}
	if u == 0 {
		goto r
	}
	v = u
	w = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if K != aE {
		goto t
	}
	L = 1
	if K != 0 {
		v = v + L
		w = w + L
		goto s
	}
	p = 1
g:
	if p == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	N = Fn5730(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	if N != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5704(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D == 0 {
		goto u
	}
	E = C
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aw + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5520(m, D, E, ax, 18, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = av
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = az
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if S == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aU = Fn5732(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aW&128 != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	T = 0
	m.StepsLeft = b - 1
	Fn5733(m, l0, aY, T)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V == T {
		goto e
	}
	j = V
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ == -1 {
		goto x
	}
y:
	c = j
	k = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto H
	case 11, 13:
		goto I
	case 15, 16:
		goto J
	case 17:
		goto K
	case 18:
		goto L
	case 19:
		goto M
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ck = Fn5734(m, l0, cj, 16, y)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = ck
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == -1 {
		goto N
	}
	if d == -1 {
		goto O
	}
	if k == 0 {
		goto P
	}
	if d == 0 {
		g = l
		h = k
		goto c
	}
	ap = -1
	aq = 2
	if d == aq {
		goto Q
	}
	ar = ap
R:
	if k != 2 {
		goto S
	}
	as = ar
T:
	g = l
	h = as
c:
	if g != 0 {
		c = g
		k = h
		goto z
	}
e:
	m.StepsLeft = b
	return e
d:
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	f = m.T0[aI].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if f == 0 {
		goto U
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b - 1
	aR = Fn5731(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto h
m:
	o = 1
	goto f
n:
	o = 0
	goto f
p:
	o = 0
	goto f
q:
	p = 1
	goto g
r:
	p = 0
	goto g
t:
	p = 0
	goto g
U:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto W
	}
	P = C
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5520(m, O, P, aM, 18, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn5704(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
W:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = aK
	goto X
V:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q == 0 {
		goto Y
	}
	x = Q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if R != 0 {
		x = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b - 1
	aP = Fn5731(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	goto aa
ab:
	B = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = B
	if B != 0 {
		j = B
		goto w
	}
	goto e
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if a0 != 0 {
		goto ab
	}
	goto y
ac:
	d = base.I32_extend16_s(z + 15)
	goto b
j:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = cp
	h = -1
	goto c
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, cm, 1016, 8965731, cn, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto j
K:
	m.StepsLeft = b - 1
	Fn5737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ch = Fn5734(m, l0, cf, 16, cg)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = ch
	goto b
A:
	A = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5723(m, l0, cc, 1090, 8954353, A, A)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = A
	goto b
C:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, ca, 1095, 8956328, ao, ao)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = 2
	goto b
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, b4, 1096, 8969002, an, an)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b8 = Fn5734(m, l0, b6, 16, b7)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d = 1
	goto b
E:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bY, 1089, 8974768, am, am)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b2 = Fn5734(m, l0, b0, 16, b1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = 1
	goto b
B:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak != 0 {
		goto ae
	}
af:
	al = 16
ag:
	m.StepsLeft = b - 1
	bW = Fn5734(m, l0, bU, al, 2)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = bW
	goto b
M:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bO, 1073, 8968769, aj, aj)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bS = Fn5734(m, l0, bQ, 16, bR)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d = bS
	goto b
L:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bH, 1091, 8966183, ai, ai)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bL = Fn5734(m, l0, bJ, 16, bK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = bL
	goto b
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bB, 1093, 8956620, ah, ah)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bF = Fn5734(m, l0, bD, 20, bE)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = bF
	goto b
J:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bw, 1094, 8970205, af, af)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5734(m, l0, by, 18, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	switch ag {
	case 0, 2:
		d = ag
		goto b
	default:
		goto j
	}
H:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bl, 1088, 8969372, ab, ab)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn != 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bo != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bp == 0 {
		goto ah
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, ac, 1056, 8965519, ae, ae)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
i:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bu = Fn5734(m, l0, bs, 17, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = 0
	goto b
D:
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bc = Fn5736(m, l0, ba, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto ai
	}
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bj = Fn5736(m, l0, bh, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == -1 {
		goto ad
	}
	d = 2
	goto b
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a1 != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == 13 {
		goto ak
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto al
	}
	Z = 8599186
am:
	m.StepsLeft = b - 1
	Fn5723(m, l0, W, 1101, 8963181, Z, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	z = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= z {
		goto an
	}
	if z != -4 {
		goto ac
	}
	d = 2
	goto b
ak:
	X = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, W, 1101, 8959816, X, X)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
al:
	Z = Y
	goto am
an:
	a4 = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aa = Fn5734(m, l0, a5, 16, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = aa - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(a8)
	d = aa
	goto b
ai:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, be, 1015, 8965768, bf, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto aj
ah:
	ad = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, ac, 1000, 8965467, ad, ad)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bV == 5 {
		al = 24
		goto ag
	}
	goto af
N:
	g = l
	h = -1
	goto c
O:
	g = l
	h = -1
	goto c
P:
	g = l
	h = d
	goto c
Q:
	ar = aq
	goto R
S:
	as = ap
	goto T
}
func Fn5730(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ak, g, al, c, am, F, an, G, ao, ap, aq, h, H, r, I int32
	var ar, as, J, K, at, L, l, au, e, i, s, N, t, O, u, P int32
	var v, w, Q, av, R, n, S, x, T, aw, ax, d, ay, U, y, z int32
	var V, az, W, o, A, aA, aB, X, B, C, Y, aC, Z, p, aD, aa int32
	var aE, aF, aG, j, aH, aI, aJ, ab, aK, k, ac, ad, aL, f, aM, aN int32
	var aO, ae, aP, af, aQ, aR, ag, aS, ah, D, aT, aU, aV, aW, aX, aY int32
	var aZ, ai, a0, aj, a1 int32
	var q int64
	_, _, _ = ar, aO, aT
	E = 0
	ak = m.G0
	g = ak - 48
	m.G0 = g
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	c = m.T0[al].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H == 0 {
		goto l
	}
	r = H
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I != 0 {
		r = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b - 1
	ar = Fn5765(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		goto n
	}
	l = J
o:
	au = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if au == 0 {
		goto b
	}
	e = l
	i = -1
	s = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == N {
		x = N
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O == 0 {
		x = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = 8430246
	if u == P {
		goto q
	}
	if u == 0 {
		goto r
	}
	v = u
	w = P
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Q != av {
		goto t
	}
	R = 1
	if Q != 0 {
		v = v + R
		w = w + R
		goto s
	}
	n = 1
d:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		goto u
	}
	x = S
h:
	T = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, x, 1107, 8971982, T, T)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
v:
	if s != 0 {
		goto w
	}
x:
	k = i
	ac = 1
y:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ad != 0 {
		e = ad
		i = k
		s = ac
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	f = Fn5728(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aN
	aO = base.B2i32(k == 1)
	if k == 1 {
		goto z
	}
	ae = 19
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if k == 1 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aP != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn5136(m, 10)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = af
	if af != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aR, 1046, 8971393, ag, ag)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai != 0 {
		goto B
	}
C:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aj != 0 {
		goto D
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
E:
	m.G0 = g + 48
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto F
	}
	G = E
G:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5520(m, F, G, ap, 18, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto E
F:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = an
	goto G
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	goto g
n:
	K = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1039, 8976393, K, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		goto b
	}
	l = L
	goto o
u:
	ax = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	d = Fn5506(m, ax, 8668817)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	U = 8705575
	if d == U {
		goto H
	}
	if d == 0 {
		goto I
	}
	y = d
	z = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if V != az {
		goto K
	}
	W = 1
	if V != 0 {
		y = y + W
		z = z + W
		goto J
	}
	o = 1
e:
	if o != 0 {
		goto L
	}
	X = 8641397
	if d == X {
		goto M
	}
	if d == 0 {
		goto N
	}
	B = d
	C = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y != aC {
		goto P
	}
	Z = 1
	if Y != 0 {
		B = B + Z
		C = C + Z
		goto O
	}
	p = 1
f:
	if p != 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn5723(m, l0, aF, 1114, 8989854, d, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = i
c:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = j
	ac = s
	goto y
q:
	n = 1
	goto d
r:
	n = 0
	goto d
t:
	n = 0
	goto d
H:
	o = 1
	goto e
I:
	o = 0
	goto e
K:
	o = 0
	goto e
L:
	if i != 0 {
		goto R
	}
	A = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn5723(m, l0, aA, 1104, 8989205, A, A)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = A
	goto c
R:
	j = 1
	goto c
M:
	p = 1
	goto f
N:
	p = 0
	goto f
P:
	p = 0
	goto f
Q:
	if i != 1 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aD, 1104, 8989205, aa, aa)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = 1
	goto c
S:
	j = 0
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aJ, 1054, 8969885, ab, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto x
z:
	ae = 17
	goto A
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	D = g + 16
	m.StepsLeft = b - 1
	aT = Fn18554(m, D, 32, 8756876, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	aW = Fn5145(m, aV, D, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 <= aW {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn5723(m, l0, aY, 1046, 8971434, D, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn5151(m, ai, 2973, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn5151(m, aj, 2974, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, j, x, k, l, y, W, z, d, A, n, B, o, p, C int32
	var X, D, e, Y, E, Z, q, F, r, s, G, aa, H, f, ab, t int32
	var I, u, v, J, ac, K, g, h, ad, ae, L, af, i, ag, N, ah int32
	var O, ai, aj, ak, c, P, Q, w, R, S, T, al int32
	U = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if U == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if V != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	x = 8391088
	if j == x {
		goto i
	}
	if j == 0 {
		goto j
	}
	k = j
	l = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if y != W {
		goto l
	}
	z = 1
	if y != 0 {
		k = k + z
		l = l + z
		goto k
	}
	d = 1
d:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if d != 0 {
		goto m
	}
	E = A
n:
	if E == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if Z != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	F = 8722343
	if q == F {
		goto o
	}
	if q == 0 {
		goto p
	}
	r = q
	s = F
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if G != aa {
		goto r
	}
	H = 1
	if G != 0 {
		r = r + H
		s = s + H
		goto q
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	I = 8895560
	if t == I {
		goto s
	}
	if t == 0 {
		goto t
	}
	u = t
	v = I
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if J != ac {
		goto v
	}
	K = 1
	if J != 0 {
		u = u + K
		v = v + K
		goto u
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5728(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ae == 0 {
		c = h
		goto c
	}
	L = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1055, 8954555, L, L)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	c = h
c:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+12))
	if Q != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(P)+12)) = c
x:
	S = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if S == 0 {
		goto y
	}
	T = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, S, 1105, 8967394, T, T)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
h:
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a - 1
	aj = Fn5768(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	c = aj
	goto c
i:
	d = 1
	goto d
j:
	d = 0
	goto d
l:
	d = 0
	goto d
z:
	m.StepsLeft = a - 1
	i = Fn5728(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	N = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = N
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ah == N {
		c = i
		goto c
	}
	O = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1024, 8954435, O, O)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	c = i
	goto c
m:
	n = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = 8895560
	if n == B {
		goto A
	}
	if n == 0 {
		goto B
	}
	o = n
	p = B
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if C != X {
		goto D
	}
	D = 1
	if C != 0 {
		o = o + D
		p = p + D
		goto C
	}
	e = 1
g:
	if e != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	E = Y
	goto n
A:
	e = 1
	goto g
B:
	e = 0
	goto g
D:
	e = 0
	goto g
o:
	f = 1
	goto e
p:
	f = 0
	goto e
r:
	f = 0
	goto e
s:
	g = 1
	goto f
t:
	g = 0
	goto f
v:
	g = 0
	goto f
b:
	m.StepsLeft = a
	return 0
w:
	w = Q
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(w)+32))
	if R != 0 {
		w = R
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(w)+32)) = c
	goto x
y:
	m.StepsLeft = a
	return 0
}
func Fn5765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, bH, bI, z, ao, A, B, ap, bJ, aq, o, ar, C, as, D int32
	var E, at, bK, au, p, bL, av, bM, F, aw, G, H, ax, bN, ay, q int32
	var az, I, aA, J, K, aB, bO, aC, r, bP, aD, bQ, L, aE, N, O int32
	var aF, bR, aG, s, bS, P, aH, Q, R, aI, bT, aJ, t, bU, bV, aK int32
	var aL, bW, bX, bY, aM, d, bZ, aN, b0, aO, u, aP, b1, aQ, aR, j int32
	var aS, aT, S, aU, b2, l, v, T, U, V, aV, b3, aW, aX, aY, W int32
	var b4, b5, b6, k, b7, b8, b9, aZ, a0, ca, cb, cc, cd, ce, a1, X int32
	var cf, cg, a2, ch, a3, ci, cj, ck, n, h, a4, a5, a6, a7, a8, a9 int32
	var ba, Y, bb, Z, bc, bd, aa, be, bf, bg, bh, ab, ac, ad, ae, bi int32
	var bj, af, bk, bl, bm, g, ag, bn, cl, bo, cm, cn, co, cp, cq, bp int32
	var ah, ai, bq, cr, i, cs, aj, br, bs, bt, ct, bu, bv, w, cu, bw int32
	var x, bx, cv, ak, by, al, am, bz, cw, bA, y, bB, cx, bC, cy, cz int32
	var bD, bE, bF, cA, cB, e, bG, an, cC int32
	if l1 != 0 {
		goto u
	}
	an = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, an, 1037, 8967188, an, an)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
u:
	c = l1
	f = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if bH == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bI != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ao = 8430246
	if z == ao {
		goto w
	}
	if z == 0 {
		goto x
	}
	A = z
	B = ao
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ap != bJ {
		goto z
	}
	aq = 1
	if ap != 0 {
		A = A + aq
		B = B + aq
		goto y
	}
	o = 1
e:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if o != 0 {
		goto A
	}
	av = ar
B:
	if av == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bM != 1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aw = 8668804
	if F == aw {
		goto C
	}
	if F == 0 {
		goto D
	}
	G = F
	H = aw
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ax != bN {
		goto F
	}
	ay = 1
	if ax != 0 {
		G = G + ay
		H = H + ay
		goto E
	}
	q = 1
f:
	az = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if q != 0 {
		goto G
	}
	aD = az
H:
	if aD == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bQ != 1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aE = 8687181
	if L == aE {
		goto I
	}
	if L == 0 {
		goto J
	}
	N = L
	O = aE
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aF != bR {
		goto L
	}
	aG = 1
	if aF != 0 {
		N = N + aG
		O = O + aG
		goto K
	}
	s = 1
g:
	if s == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(b, uint32(c)+36))
	P = *(*int32)(unsafe.Add(b, uint32(bS)+8))
	aH = 8895560
	if P == aH {
		goto M
	}
	if P == 0 {
		goto N
	}
	Q = P
	R = aH
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aI != bT {
		goto P
	}
	aJ = 1
	if aI != 0 {
		Q = Q + aJ
		R = R + aJ
		goto O
	}
	t = 1
h:
	if t != 0 {
		goto Q
	}
c:
	bU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1036, 8964007, bU, 0)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = -1
b:
	bG = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bG != 0 {
		c = bG
		f = e
		goto v
	}
	m.StepsLeft = a
	return e
Q:
	bs = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if bs == 0 {
		goto R
	}
	bu = *(*int32)(unsafe.Add(b, uint32(bs)+8))
	if bu == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(b, uint32(bu)+12))
	if bv == 0 {
		goto o
	}
	w = bv
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if cu == 1 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(b, uint32(w)+24))
	if bw != 0 {
		w = bw
		goto S
	}
o:
	x = 0
U:
	if x == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(b, uint32(x)+8))
	by = 8541375
	if ak == by {
		goto W
	}
	if ak == 0 {
		goto X
	}
	al = ak
	am = by
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bz != cw {
		goto Z
	}
	bA = 1
	if bz != 0 {
		al = al + bA
		am = am + bA
		goto Y
	}
	y = 1
i:
	if y == 0 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if bC != 0 {
		goto ab
	}
	bE = f
ac:
	bF = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bF != 0 {
		goto ad
	}
p:
	e = bE
	goto b
ae:
	m.StepsLeft = a - 1
	d = Fn5506(m, c, 8674312)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if d == 0 {
		goto af
	}
	aO = 0
	if d == aO {
		goto j
	}
	u = aO
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = d + u
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	aQ = b1 - 9
	aR = 0
	if base.B2i32(23 < uint32(aQ))|base.B2i32(int32(1)<<(uint(aQ)%32)&8388627 == aR) == aR {
		goto ah
	}
	if u == 0 {
		goto ai
	}
	l = d
	v = aP
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	switch T {
	case 0:
		W = l
		goto k
	default:
		aW = T
		aX = v
	case 9, 10, 13, 32:
		goto ak
	}
al:
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(aW)
	aY = 1
	l = l + aY
	v = aX + aY
	goto aj
am:
	aK = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aK == 0 {
		goto an
	}
	m.StepsLeft = a - 1
	bX = Fn5731(m, l0, aK)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto ao
	}
	aM = f
ap:
	e = aM
	goto b
w:
	o = 1
	goto e
x:
	o = 0
	goto e
z:
	o = 0
	goto e
A:
	C = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	as = 8895560
	if C == as {
		goto aq
	}
	if C == 0 {
		goto ar
	}
	D = C
	E = as
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if at != bK {
		goto at
	}
	au = 1
	if at != 0 {
		D = D + au
		E = E + au
		goto as
	}
	p = 1
l:
	if p != 0 {
		goto am
	}
	bL = *(*int32)(unsafe.Add(b, uint32(c)+36))
	av = bL
	goto B
aq:
	p = 1
	goto l
ar:
	p = 0
	goto l
at:
	p = 0
	goto l
C:
	q = 1
	goto f
D:
	q = 0
	goto f
F:
	q = 0
	goto f
G:
	I = *(*int32)(unsafe.Add(b, uint32(az)+8))
	aA = 8895560
	if I == aA {
		goto au
	}
	if I == 0 {
		goto av
	}
	J = I
	K = aA
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aB != bO {
		goto ax
	}
	aC = 1
	if aB != 0 {
		J = J + aC
		K = K + aC
		goto aw
	}
	r = 1
m:
	if r != 0 {
		goto ae
	}
	bP = *(*int32)(unsafe.Add(b, uint32(c)+36))
	aD = bP
	goto H
au:
	r = 1
	goto m
av:
	r = 0
	goto m
ax:
	r = 0
	goto m
I:
	s = 1
	goto g
J:
	s = 0
	goto g
L:
	s = 0
	goto g
M:
	t = 1
	goto h
N:
	t = 0
	goto h
P:
	t = 0
	goto h
a:
	m.StepsLeft = a
	return 0
an:
	aL = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1106, 8967116, aL, aL)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = f
	goto b
ao:
	aM = -1
	goto ap
af:
	aN = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1014, 8970897, aN, aN)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e = f
	goto b
ay:
	m.StepsLeft = a - 1
	b5 = Fn18814(m, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	if b5 != 0 {
		goto az
	}
aA:
	m.StepsLeft = a - 1
	k = Fn5728(m, l0, c)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if k == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(k))) = 10
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aZ == 0 {
		goto aC
	}
	cb = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = d
	m.StepsLeft = a - 1
	cc = Fn5768(m, l0, aZ, 0)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = cb
	*(*int32)(unsafe.Add(b, uint32(k)+24)) = cc
aD:
	ce = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(b, uint32(ce)+24))
	if a1 != 0 {
		a3 = a1
		goto q
	}
	m.StepsLeft = a - 1
	X = Fn5136(m, 10)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(cg)+24)) = X
	if X != 0 {
		a3 = X
		goto q
	}
	a2 = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1011, 8968024, a2, a2)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e = -1
	goto b
j:
	goto ay
ah:
	u = u + 1
	goto ag
k:
	b4 = 0
	*(*uint8)(unsafe.Add(b, uint32(W))) = uint8(b4)
	goto j
ai:
	j = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch aS {
	case 0:
		goto j
	default:
	case 9, 10, 13, 32:
		goto aE
	}
	j = j + 1
	goto r
aE:
	aT = aS
	S = j
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aT & 255 {
	case 0:
		W = j
		goto k
	default:
	case 9, 10, 13, 32:
		goto aG
	}
	j = S
	goto r
aG:
	aU = S + 1
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	aT = b2
	S = aU
	goto aF
ak:
	U = T
	V = v
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch U & 255 {
	case 0:
		W = l
		goto k
	default:
		aW = U
		aX = V
		goto al
	case 9, 10, 13, 32:
	}
	aV = V + 1
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	U = b3
	V = aV
	goto aH
az:
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1049, 8971337, d, 0)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aA
aB:
	b8 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[b8].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	e = -1
	goto b
aC:
	a0 = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1012, 8967266, a0, a0)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aD
q:
	m.StepsLeft = a - 1
	ci = Fn5145(m, a3, d, k)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if 0 <= ci {
		e = f
		goto b
	}
	ck = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(b, uint32(ck)+24))
	h = 0
	if base.B2i32(n == h)|base.B2i32(d == h) != 0 {
		i = h
		goto d
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if a4 == 0 {
		i = h
		goto d
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(n)+16))
	a6 = base.I32_rotl(a5, int32(15))
	a7 = a5 ^ 15104
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if a8 != 0 {
		goto aI
	}
	aa = a7
	be = a6
aJ:
	bf = *(*int32)(unsafe.Add(b, uint32(n)))
	bg = aa * 81
	bh = 7
	ab = 5
	ac = base.I32_rotl(bg+base.I32_rotl(be+aa*9, bh)*ab, bh) * ab
	ad = ac ^ bg + base.I32_rotl(ac, int32(14))
	ae = ad ^ ac + base.I32_rotl(ad, int32(26))
	bi = ae ^ ad + base.I32_rotl(ae, ab)
	bj = bi ^ ae + base.I32_rotl(bi, int32(24))
	af = a4 - 1
	bk = bj & af
	bl = bf + bk*20
	bm = *(*int32)(unsafe.Add(b, uint32(bl)))
	if bm == 0 {
		i = h
		goto d
	}
	g = bl
	ag = 0
	bn = bm
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bn != bj|-2147483648 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(b, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if base.B2i32(cl == 0)|base.B2i32(bo != d) != 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if cm != 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cn == 0 {
		goto t
	}
s:
	m.StepsLeft = a - 1
	co = Fn18578(m, bo, d)
	b = m.M
	a = m.StepsLeft
	if co != 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if cp != 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cq == 0 {
		goto t
	}
n:
	bp = ag + (bk + 1)
	if bp&af != 0 {
		goto aL
	}
	ah = bf
aM:
	ai = *(*int32)(unsafe.Add(b, uint32(ah)))
	if ai == 0 {
		i = h
		goto d
	}
	bq = ag + 1
	if uint32(bq) <= uint32((bp-ai)&af) {
		g = ah
		ag = bq
		bn = ai
		goto aK
	}
	i = h
d:
	if i == 0 {
		goto aN
	}
	aj = i
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = *(*int32)(unsafe.Add(b, uint32(aj)+44))
	if br != 0 {
		aj = br
		goto aO
	}
	*(*int32)(unsafe.Add(b, uint32(aj)+44)) = k
	e = f
	goto b
aI:
	a9 = a8
	ba = a7
	Y = d + 1
	bb = a6
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = (ba + a9&255) * 9
	bc = base.I32_rotl(Z+bb, int32(7)) * 5
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if bd != 0 {
		a9 = bd
		ba = Z
		Y = Y + 1
		bb = bc
		goto aP
	}
	aa = Z
	be = bc
	goto aJ
aQ:
	cr = *(*int32)(unsafe.Add(b, uint32(g)+16))
	i = cr
	goto d
t:
	goto aQ
aL:
	ah = g + 20
	goto aM
aN:
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1011, 8963034, d, 0)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e = -1
	goto b
R:
	bt = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1042, 8974924, bt, bt)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e = -1
	goto b
T:
	x = w
	goto U
V:
	bx = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1022, 8954588, bx, bx)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = -1
	goto b
W:
	y = 1
	goto i
X:
	y = 0
	goto i
Z:
	y = 0
	goto i
aa:
	bB = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, c, 1038, 8966061, bB, bB)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	e = -1
	goto b
ab:
	m.StepsLeft = a - 1
	cy = Fn5765(m, l0, bC)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto aR
	}
	bD = f
aS:
	bE = bD
	goto ac
aR:
	bD = -1
	goto aS
ad:
	m.StepsLeft = a - 1
	cA = Fn5765(m, l0, bF)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		e = -1
		goto b
	}
	goto p
	goto p
}
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, I, d, c, f, J, K, q, x, r, s, y, L, z, h, N int32
	var t, A, u, v, B, O, C, i, D, e, P, Q, j, R, k, S int32
	var l, g, n, o, E, F, G, H, w int32
	p = 0
	if l1 == p {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = l1
	c = p
	f = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if K != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	x = 8442084
	if q == x {
		goto j
	}
	if q == 0 {
		goto k
	}
	r = q
	s = x
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if y != L {
		goto m
	}
	z = 1
	if y != 0 {
		r = r + z
		s = s + z
		goto l
	}
	h = 1
b:
	if h == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+36))
	t = *(*int32)(unsafe.Add(b, uint32(N)+8))
	A = 8895560
	if t == A {
		goto n
	}
	if t == 0 {
		goto o
	}
	u = t
	v = A
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if B != O {
		goto q
	}
	C = 1
	if B != 0 {
		u = u + C
		v = v + C
		goto p
	}
	i = 1
c:
	if i == 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	e = Fn5769(m, l0, d)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if e == 0 {
		w = D
		goto f
	}
	if c == 0 {
		n = e
		o = e
		goto g
	}
	if l2 == 0 {
		l = c
		g = e
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(Q != 4)|base.B2i32(c != f) != 0 {
		l = c
		g = e
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn5728(m, l0, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if j == 0 {
		w = D
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(j)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(j))) = 18
	l = j
	g = e
e:
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = g
	n = g
	o = l
g:
	*(*int32)(unsafe.Add(b, uint32(n)+28)) = I
	E = o
	F = o
	G = n
r:
	H = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if H != 0 {
		d = H
		c = E
		f = G
		goto i
	}
	w = F
f:
	m.StepsLeft = a
	return w
h:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	k = Fn5770(m, l0, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	if k == 0 {
		goto s
	}
	if c == 0 {
		n = k
		o = k
		goto g
	}
	l = c
	g = k
	goto e
j:
	h = 1
	goto b
k:
	h = 0
	goto b
m:
	h = 0
	goto b
n:
	i = 1
	goto c
o:
	i = 0
	goto c
q:
	i = 0
	goto c
d:
	m.StepsLeft = a
	return 0
s:
	E = c
	F = c
	G = f
	goto r
}
func Fn5769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, g, j, v, w, x, k, l, y, n, z, d, i, e int32
	var A, B, C, D, h, E, F, o, G, p, H, q, I, r, J, f int32
	var s int32
	m.StepsLeft = b - 1
	c = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn5771(m, l0, g, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		n = g
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if k != 0 {
		n = k
		goto d
	}
	l = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1020, 8956948, l, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
g:
	j = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1017, 8967139, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	d = 0
	i = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e = Fn5770(m, l0, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	switch B + 1 {
	case 0:
		goto i
	case 1, 2, 4, 5, 6, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto j
	case 3:
		goto k
	case 7:
		goto l
	case 10:
		goto m
	case 21:
		goto n
	default:
		f = d
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if s != 0 {
		d = f
		i = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	goto f
i:
	r = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1018, 8957486, r, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = d
	goto b
k:
	q = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1018, 8957441, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = d
	goto b
l:
	p = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1018, 8957529, p, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
	goto b
n:
	o = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1018, 8957397, o, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = d
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	f = d
	goto b
j:
	if d == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 4 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D != d {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
c:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	f = e
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	f = e
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	goto c
}
func Fn5770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, kT, N, kU, kV, bm, eR, bn, bo, eS, kW, eT, ag, eU, bp, eV int32
	var bq, br, eW, kX, eX, ah, kY, eY, kZ, bs, eZ, bt, bu, e0, k0, e1 int32
	var ai, e2, bv, e3, bw, bx, e4, k1, e5, aj, k2, e6, k3, by, e7, bz int32
	var bA, e8, k4, e9, ak, fa, bB, fb, bC, bD, fc, k5, fd, al, k6, fe int32
	var k7, bE, ff, bF, bG, fg, k8, fh, am, fi, bH, fj, bI, bJ, fk, k9 int32
	var fl, an, la, fm, lb, bK, fn, bL, bM, fo, lc, fp, ao, fq, bN, fr int32
	var bO, bP, fs, ld, ft, ap, le, fu, lf, bQ, fv, bR, bS, fw, lg, fx int32
	var aq, fy, bT, fz, bU, bV, fA, lh, fB, ar, li, fC, lj, bW, fD, bX int32
	var bY, fE, lk, fF, as, fG, bZ, fH, b0, b1, fI, ll, fJ, at, lm, fK int32
	var ln, b2, fL, b3, b4, fM, lo, fN, au, fO, b5, fP, b6, b7, fQ, lp int32
	var fR, av, lq, fS, lr, b8, fT, b9, ca, fU, ls, fV, aw, fW, cb, fX int32
	var cc, cd, fY, lt, fZ, ax, lu, f0, lv, ce, f1, cf, cg, f2, lw, f3 int32
	var ay, f4, ch, f5, ci, cj, f6, lx, f7, az, ly, f8, lz, ck, f9, cl int32
	var cm, ga, lA, gb, aA, gc, cn, gd, co, cp, ge, lB, gf, aB, lC, gg int32
	var lD, cq, gh, cr, cs, gi, lE, gj, aC, gk, ct, gl, cu, cv, gm, lF int32
	var gn, aD, lG, gp, lH, cw, gq, cx, cy, gr, lI, gs, aE, gt, cz, gu int32
	var cA, cB, gv, lJ, gw, aF, lK, gx, lL, cC, gy, cD, cE, gz, lM, gA int32
	var aG, gB, cF, gC, cG, cH, gD, lN, gE, aH, lO, gF, lP, cI, gG, cJ int32
	var cK, gH, lQ, gI, aI, gJ, cL, gK, cM, cN, gL, lR, gM, aJ, lS, gN int32
	var lT, cO, gO, cP, cQ, gP, lU, gQ, aK, gR, cR, gS, cS, cT, gT, lV int32
	var gU, aL, lW, gV, lX, cU, gW, cV, cW, gX, lY, gY, aM, gZ, cX, g0 int32
	var cY, cZ, g1, lZ, g2, aN, l2, g3, l3, c0, g4, c1, c2, g5, l4, g6 int32
	var aO, g7, c3, g8, c4, c5, g9, l5, ha, aP, l6, hb, l7, c6, hc, c7 int32
	var c8, hd, l8, he, aQ, l9, c9, hf, da, db, hg, ma, hh, aR, mb, mc int32
	var p, md, me, aS, hi, mf, hj, mg, mh, hk, dc, aT, mi, mj, hl, hm int32
	var hn, mk, ho, ml, aU, mm, hp, mn, hq, mo, aV, mp, mq, hr, mr, O int32
	var ms, hs, mt, mu, mv, mw, P, mx, ht, my, mz, mA, mB, Q, mC, hu int32
	var mD, mE, mF, mG, D, mH, hv, mI, mJ, mK, mL, R, mM, hw, mN, mO int32
	var mP, mQ, h, mR, E, mS, hx, mT, hy, aW, hz, mU, hA, hB, F, hC int32
	var hD, dd, hE, mV, S, aX, de, df, dg, hF, mW, hG, hH, hI, dh, mX int32
	var mY, mZ, m0, m1, m2, hJ, m3, m4, hK, di, m5, m6, dj, m7, hL, m8 int32
	var m9, na, nb, T, U, z, hM, hN, hO, hP, hQ, hR, hS, dk, hT, dl int32
	var hU, hV, dm, hW, hX, hY, hZ, dn, do, dp, dq, h0, h1, dr, h2, h3 int32
	var h4, q, ds, h5, nc, h6, nd, ne, nf, ng, nh, h7, dt, du, h8, ni int32
	var r, h9, ia, nj, dv, nk, nl, n, nm, ib, nn, ic, aY, id, no, ie int32
	var ig, G, ih, ii, dw, ij, np, V, aZ, dx, dy, dz, ik, nq, il, im int32
	var in, dA, nr, ns, nt, io, nu, nv, nw, e, f, nx, ny, nz, nA, nB int32
	var W, A, ip, iq, ir, is, it, iu, iv, dB, iw, dC, ix, iy, dD, iz int32
	var iA, iB, iC, dE, dF, dG, dH, iD, iE, dI, iF, iG, iH, s, dJ, iI int32
	var nC, iJ, nD, nE, nF, nG, nH, iK, dK, dL, iL, nI, o, nJ, iM, nK int32
	var nL, nM, nN, nO, nP, nQ, iN, dM, dN, iO, nR, iP, a0, dO, iQ, dP int32
	var dQ, iR, nS, iS, a1, dR, iT, dS, dT, iU, nT, iV, a2, iW, i, X int32
	var dU, iX, dV, dW, iY, nU, iZ, a3, i0, dX, dY, i1, nV, i2, a4, nW int32
	var i3, a5, dZ, i4, d0, d1, i5, nX, i6, a6, B, nY, i7, nZ, i8, n0 int32
	var n1, n2, i9, n3, d2, ja, d3, jb, d4, d5, jc, n4, jd, a7, a8, n5 int32
	var je, jf, n6, d6, a9, ba, n7, jg, jh, ji, d7, n8, n9, d, oa, t int32
	var ob, jj, bb, jk, oc, jl, jm, H, jn, jo, d8, jp, od, Y, bc, d9 int32
	var ea, eb, jq, oe, jr, js, jt, ec, of, og, oh, ju, oi, oj, ok, j int32
	var u, Z, jv, jw, jx, jy, jz, jA, jB, ed, jC, ee, jD, jE, ef, jF int32
	var jG, jH, jI, eg, eh, ei, ej, jJ, jK, ek, jL, jM, jN, v, el, jO int32
	var ol, jP, om, on, oo, op, oq, jQ, em, en, jR, or, k, os, jS, ot int32
	var ou, ov, ow, ox, oy, oz, eo, aa, ep, eq, oA, oB, oC, oD, jT, oE int32
	var er, oF, jU, oG, jV, oH, oI, oJ, oK, oL, oM, oN, jW, ab, oO, jX int32
	var oP, oQ, oR, oS, bd, oT, oU, jY, oV, oW, es, oX, jZ, oY, oZ, o0 int32
	var j0, o1, g, o2, I, o3, j1, o4, j2, be, j3, o5, j4, j5, J, j6 int32
	var j7, et, j8, o6, ac, bf, eu, ev, ew, j9, o7, ka, kb, kc, ex, o8 int32
	var o9, pa, pb, pc, pd, kd, pe, pf, ke, ey, pg, ph, ez, pi, kf, kg int32
	var pj, pk, pl, ad, ae, C, kh, ki, kj, kk, kl, km, kn, eA, ko, eB int32
	var kp, kq, eC, kr, ks, kt, ku, eD, eE, eF, eG, kv, kw, eH, kx, ky int32
	var kz, w, eI, kA, pm, kB, pn, po, pp, pq, pr, kC, eJ, eK, kD, ps int32
	var x, pt, kE, pu, pv, pw, kF, px, y, py, kG, pz, bg, pA, pB, bh int32
	var pC, pD, pE, pF, pG, pH, af, K, bi, pI, pJ, kH, kI, bj, pK, kJ int32
	var L, pL, pM, eL, pN, bk, pO, eM, pP, kK, pQ, pR, kL, pS, pT, eN int32
	var kM, eO, pU, bl, pV, kN, kO, pW, kP, pX, pY, pZ, kQ, p0, eP, p1 int32
	var p2, p3, eQ, kR, p4, kS, p5, c int32
	_ = pQ
	l = 0
	kT = m.G0
	N = kT - 16
	m.G0 = N
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if kU == l {
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if kV != 1 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eR = 8442084
	if bm == eR {
		goto aN
	}
	if bm == 0 {
		goto aO
	}
	bn = bm
	bo = eR
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if eS != kW {
		goto aQ
	}
	eT = 1
	if eS != 0 {
		bn = bn + eT
		bo = bo + eT
		goto aP
	}
	ag = 1
k:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ag != 0 {
		goto aR
	}
	eY = eU
aS:
	if eY == 0 {
		goto c
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if kZ != 1 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eZ = 8645937
	if bs == eZ {
		goto aT
	}
	if bs == 0 {
		goto aU
	}
	bt = bs
	bu = eZ
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if e0 != k0 {
		goto aW
	}
	e1 = 1
	if e0 != 0 {
		bt = bt + e1
		bu = bu + e1
		goto aV
	}
	ai = 1
l:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ai != 0 {
		goto aX
	}
	e6 = e2
aY:
	if e6 == 0 {
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k3 != 1 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e7 = 8391088
	if by == e7 {
		goto aZ
	}
	if by == 0 {
		goto a0
	}
	bz = by
	bA = e7
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if e8 != k4 {
		goto a2
	}
	e9 = 1
	if e8 != 0 {
		bz = bz + e9
		bA = bA + e9
		goto a1
	}
	ak = 1
m:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ak != 0 {
		goto a3
	}
	fe = fa
a4:
	if fe == 0 {
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k7 != 1 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ff = 8420240
	if bE == ff {
		goto a5
	}
	if bE == 0 {
		goto a6
	}
	bF = bE
	bG = ff
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fg != k8 {
		goto a8
	}
	fh = 1
	if fg != 0 {
		bF = bF + fh
		bG = bG + fh
		goto a7
	}
	am = 1
n:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if am != 0 {
		goto a9
	}
	fm = fi
ba:
	if fm == 0 {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lb != 1 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = 8659127
	if bK == fn {
		goto bb
	}
	if bK == 0 {
		goto bc
	}
	bL = bK
	bM = fn
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if fo != lc {
		goto be
	}
	fp = 1
	if fo != 0 {
		bL = bL + fp
		bM = bM + fp
		goto bd
	}
	ao = 1
o:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ao != 0 {
		goto bf
	}
	fu = fq
bg:
	if fu == 0 {
		goto c
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lf != 1 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fv = 8659138
	if bQ == fv {
		goto bh
	}
	if bQ == 0 {
		goto bi
	}
	bR = bQ
	bS = fv
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fw != lg {
		goto bk
	}
	fx = 1
	if fw != 0 {
		bR = bR + fx
		bS = bS + fx
		goto bj
	}
	aq = 1
p:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aq != 0 {
		goto bl
	}
	fC = fy
bm:
	if fC == 0 {
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lj != 1 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fD = 8603819
	if bW == fD {
		goto bn
	}
	if bW == 0 {
		goto bo
	}
	bX = bW
	bY = fD
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if fE != lk {
		goto bq
	}
	fF = 1
	if fE != 0 {
		bX = bX + fF
		bY = bY + fF
		goto bp
	}
	as = 1
q:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if as != 0 {
		goto br
	}
	fK = fG
bs:
	if fK == 0 {
		goto c
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ln != 1 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fL = 8705575
	if b2 == fL {
		goto bt
	}
	if b2 == 0 {
		goto bu
	}
	b3 = b2
	b4 = fL
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fM != lo {
		goto bw
	}
	fN = 1
	if fM != 0 {
		b3 = b3 + fN
		b4 = b4 + fN
		goto bv
	}
	au = 1
r:
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if au != 0 {
		goto bx
	}
	fS = fO
by:
	if fS == 0 {
		goto c
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lr != 1 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fT = 8544112
	if b8 == fT {
		goto bz
	}
	if b8 == 0 {
		goto bA
	}
	b9 = b8
	ca = fT
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if fU != ls {
		goto bC
	}
	fV = 1
	if fU != 0 {
		b9 = b9 + fV
		ca = ca + fV
		goto bB
	}
	aw = 1
s:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aw != 0 {
		goto bD
	}
	f0 = fW
bE:
	if f0 == 0 {
		goto c
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lv != 1 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f1 = 8635511
	if ce == f1 {
		goto bF
	}
	if ce == 0 {
		goto bG
	}
	cf = ce
	cg = f1
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if f2 != lw {
		goto bI
	}
	f3 = 1
	if f2 != 0 {
		cf = cf + f3
		cg = cg + f3
		goto bH
	}
	ay = 1
t:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ay != 0 {
		goto bJ
	}
	f8 = f4
bK:
	if f8 == 0 {
		goto c
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lz != 1 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f9 = 8772219
	if ck == f9 {
		goto bL
	}
	if ck == 0 {
		goto bM
	}
	cl = ck
	cm = f9
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ga != lA {
		goto bO
	}
	gb = 1
	if ga != 0 {
		cl = cl + gb
		cm = cm + gb
		goto bN
	}
	aA = 1
u:
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aA != 0 {
		goto bP
	}
	gg = gc
bQ:
	if gg == 0 {
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lD != 1 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gh = 8644400
	if cq == gh {
		goto bR
	}
	if cq == 0 {
		goto bS
	}
	cr = cq
	cs = gh
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if gi != lE {
		goto bU
	}
	gj = 1
	if gi != 0 {
		cr = cr + gj
		cs = cs + gj
		goto bT
	}
	aC = 1
v:
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aC != 0 {
		goto bV
	}
	gp = gk
bW:
	if gp == 0 {
		goto c
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lH != 1 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gq = 8425393
	if cw == gq {
		goto bX
	}
	if cw == 0 {
		goto bY
	}
	cx = cw
	cy = gq
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if gr != lI {
		goto b0
	}
	gs = 1
	if gr != 0 {
		cx = cx + gs
		cy = cy + gs
		goto bZ
	}
	aE = 1
w:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aE != 0 {
		goto b1
	}
	gx = gt
b2:
	if gx == 0 {
		goto c
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lL != 1 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gy = 8641397
	if cC == gy {
		goto b3
	}
	if cC == 0 {
		goto b4
	}
	cD = cC
	cE = gy
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if gz != lM {
		goto b6
	}
	gA = 1
	if gz != 0 {
		cD = cD + gA
		cE = cE + gA
		goto b5
	}
	aG = 1
x:
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aG != 0 {
		goto b7
	}
	gF = gB
b8:
	if gF == 0 {
		goto c
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lP != 1 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gG = 8635569
	if cI == gG {
		goto b9
	}
	if cI == 0 {
		goto ca
	}
	cJ = cI
	cK = gG
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if gH != lQ {
		goto cc
	}
	gI = 1
	if gH != 0 {
		cJ = cJ + gI
		cK = cK + gI
		goto cb
	}
	aI = 1
y:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aI != 0 {
		goto cd
	}
	gN = gJ
ce:
	if gN == 0 {
		goto c
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lT != 1 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gO = 8722343
	if cO == gO {
		goto cf
	}
	if cO == 0 {
		goto cg
	}
	cP = cO
	cQ = gO
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if gP != lU {
		goto ci
	}
	gQ = 1
	if gP != 0 {
		cP = cP + gQ
		cQ = cQ + gQ
		goto ch
	}
	aK = 1
z:
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aK != 0 {
		goto cj
	}
	gV = gR
ck:
	if gV == 0 {
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lX != 1 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gW = 8541375
	if cU == gW {
		goto cl
	}
	if cU == 0 {
		goto cm
	}
	cV = cU
	cW = gW
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if gX != lY {
		goto co
	}
	gY = 1
	if gX != 0 {
		cV = cV + gY
		cW = cW + gY
		goto cn
	}
	aM = 1
A:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aM != 0 {
		goto cp
	}
	g3 = gZ
cq:
	if g3 == 0 {
		goto c
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != 1 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g4 = 8635559
	if c0 == g4 {
		goto cr
	}
	if c0 == 0 {
		goto cs
	}
	c1 = c0
	c2 = g4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if g5 != l4 {
		goto cu
	}
	g6 = 1
	if g5 != 0 {
		c1 = c1 + g6
		c2 = c2 + g6
		goto ct
	}
	aO = 1
B:
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aO != 0 {
		goto cv
	}
	hb = g7
cw:
	if hb == 0 {
		goto c
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l7 != 1 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hc = 8720584
	if c6 == hc {
		goto cx
	}
	if c6 == 0 {
		goto cy
	}
	c7 = c6
	c8 = hc
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if hd != l8 {
		goto cA
	}
	he = 1
	if hd != 0 {
		c7 = c7 + he
		c8 = c8 + he
		goto cz
	}
	aQ = 1
C:
	if aQ == 0 {
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	hf = 8895560
	if c9 == hf {
		goto cB
	}
	if c9 == 0 {
		goto cC
	}
	da = c9
	db = hf
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if hg != ma {
		goto cE
	}
	hh = 1
	if hg != 0 {
		da = da + hh
		db = db + hh
		goto cD
	}
	aR = 1
D:
	if aR != 0 {
		goto cF
	}
c:
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1115, 8966337, mb, 0)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	c = l
b:
	m.G0 = N + 16
	m.StepsLeft = b
	return c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = hj
	c = p
	goto b
d:
	p4 = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	if p4 == 0 {
		goto E
	}
	kS = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1002, 8967424, kS, kS)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto E
cG:
	af = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if K == af {
		eQ = af
		goto au
	}
	m.StepsLeft = b - 1
	bi = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	if bi == 0 {
		eQ = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = 12
	pJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if pJ != 0 {
		goto av
	}
	kH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if kH == 0 {
		goto aw
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	if kI == 0 {
		goto aw
	}
	bj = kI
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if pK == 1 {
		goto cI
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if kJ != 0 {
		bj = kJ
		goto cH
	}
aw:
	L = 0
cJ:
	if L == 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	eL = Fn5506(m, L, 8482776)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if eL == 0 {
		goto cL
	}
	kL = eL
cM:
	pS = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[pS].(func(*base.Module, int32))(m, kL)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	eN = base.B2i32(eL == 0)
ax:
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = kM | 128
	m.StepsLeft = b - 1
	eO = Fn5726(m, l0, L)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = kM
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = eO
	if eO == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if bl == 0 {
		goto e
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = pV
	kN = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	if kN == 0 {
		goto e
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kO == 0 {
		goto e
	}
	pW = *(*int32)(unsafe.Add(a, uint32(kO)+28))
	if pW != 0 {
		goto cN
	}
	m.StepsLeft = b - 1
	kP = Fn5136(m, 10)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(pY)+28)) = kP
	if kP == 0 {
		goto cO
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	kQ = pZ
cP:
	m.StepsLeft = b - 1
	Fn5151(m, kQ, 2976, l0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
e:
	if eN == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn5509(m, L, 8482776)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
av:
	p3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = p3
	eQ = bi
au:
	kR = eQ
cQ:
	c = kR
	goto b
cR:
	m.StepsLeft = b - 1
	pG = Fn5773(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	c = pG
	goto b
cS:
	*(*int32)(unsafe.Add(a, uint32(aT)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aT
	goto d
cT:
	m.StepsLeft = b - 1
	pE = Fn5769(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	c = pE
	goto b
cF:
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pw == 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	y = Fn5773(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	if y == 0 {
		goto cV
	}
	kG = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if kG == 0 {
		goto F
	}
	pz = *(*int32)(unsafe.Add(a, uint32(kG)+32))
	if pz == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	bg = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if bg == 0 {
		goto F
	}
	pB = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = pB
	*(*int32)(unsafe.Add(a, uint32(bg))) = 18
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bg
F:
	m.StepsLeft = b - 1
	bh = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if bh == 0 {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 3
	pD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = pD
	c = y
	goto b
cW:
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o0 == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	g = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if g == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 13
	m.StepsLeft = b - 1
	I = Fn5506(m, l1, 8674312)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	if I == 0 {
		goto cZ
	}
	j2 = 0
	if I == j2 {
		goto G
	}
	be = j2
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = I + be
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(j3))))
	j4 = o5 - 9
	j5 = 0
	if base.B2i32(23 < uint32(j4))|base.B2i32(int32(1)<<(uint(j4)%32)&8388627 == j5) == j5 {
		goto c1
	}
	if be == 0 {
		goto c2
	}
	ac = I
	bf = j3
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	switch eu {
	case 0:
		ex = ac
		goto H
	default:
		ka = eu
		kb = bf
	case 9, 10, 13, 32:
		goto c4
	}
c5:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ka)
	kc = 1
	ac = ac + kc
	bf = kb + kc
	goto c3
c6:
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = es
	oX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	jZ = Fn5730(m, l0, oX)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if es != 0 {
		goto c7
	}
c8:
	if jZ == 0 {
		c = l
		goto b
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(jZ)+12))
	c = oZ
	goto b
c9:
	m.StepsLeft = b - 1
	bd = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if bd == 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	oU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if oU == 0 {
		c = bd
		goto b
	}
	jY = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1055, 8954463, jY, jY)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	c = bd
	goto b
db:
	m.StepsLeft = b - 1
	ab = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if ab == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 8
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if jX == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	oR = Fn5768(m, l0, jX, 0)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = oR
	c = ab
	goto b
de:
	m.StepsLeft = b - 1
	d = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	if d == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	m.StepsLeft = b - 1
	t = Fn5506(m, l1, 8665746)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if t == 0 {
		goto dg
	}
	jj = 0
	if t == jj {
		goto I
	}
	bb = jj
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = t + bb
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	jl = oc - 9
	jm = 0
	if base.B2i32(23 < uint32(jl))|base.B2i32(int32(1)<<(uint(jl)%32)&8388627 == jm) == jm {
		goto di
	}
	if bb == 0 {
		goto dj
	}
	Y = t
	bc = jk
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch d9 {
	case 0:
		ec = Y
		goto J
	default:
		jr = d9
		js = bc
	case 9, 10, 13, 32:
		goto dl
	}
dm:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(jr)
	jt = 1
	Y = Y + jt
	bc = js + jt
	goto dk
dn:
	m.StepsLeft = b - 1
	n = Fn5506(m, l1, 8665746)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if n == 0 {
		goto do
	}
	ic = 0
	if n == ic {
		goto K
	}
	aY = ic
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = n + aY
	no = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	ie = no - 9
	ig = 0
	if base.B2i32(23 < uint32(ie))|base.B2i32(int32(1)<<(uint(ie)%32)&8388627 == ig) == ig {
		goto dq
	}
	if aY == 0 {
		goto dr
	}
	V = n
	aZ = id
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	switch dx {
	case 0:
		dA = V
		goto L
	default:
		il = dx
		im = aZ
	case 9, 10, 13, 32:
		goto dt
	}
du:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(il)
	in = 1
	V = V + in
	aZ = im + in
	goto ds
dv:
	m.StepsLeft = b - 1
	h = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if h == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 11
	m.StepsLeft = b - 1
	E = Fn5506(m, l1, 8674312)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	if E == 0 {
		goto dx
	}
	hy = 0
	if E == hy {
		goto M
	}
	aW = hy
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = E + aW
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	hA = mU - 9
	hB = 0
	if base.B2i32(23 < uint32(hA))|base.B2i32(int32(1)<<(uint(hA)%32)&8388627 == hB) == hB {
		goto dz
	}
	if aW == 0 {
		goto dA
	}
	S = E
	aX = hz
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch de {
	case 0:
		dh = S
		goto N
	default:
		hG = de
		hH = aX
	case 9, 10, 13, 32:
		goto dC
	}
dD:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(hG)
	hI = 1
	S = S + hI
	aX = hH + hI
	goto dB
dE:
	m.StepsLeft = b - 1
	R = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if R == 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 18
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hw == 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	mP = Fn5768(m, l0, hw, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = mP
	c = R
	goto b
dH:
	m.StepsLeft = b - 1
	D = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if D == 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 17
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hv == 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	m.StepsLeft = b - 1
	mK = Fn5768(m, l0, hv, 0)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = mK
	c = D
	goto b
dK:
	m.StepsLeft = b - 1
	Q = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if Q == 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 14
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hu == 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	mF = Fn5768(m, l0, hu, 1)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = mF
	c = Q
	goto b
dN:
	m.StepsLeft = b - 1
	P = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if P == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 16
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ht == 0 {
		goto dP
	}
	m.StepsLeft = b - 1
	mA = Fn5768(m, l0, ht, 1)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = mA
	c = P
	goto b
dQ:
	m.StepsLeft = b - 1
	O = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if O == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 15
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hs == 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	mv = Fn5768(m, l0, hs, 1)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = mv
	c = O
	goto b
dT:
	m.StepsLeft = b - 1
	aV = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if aV == 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 3
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if mq == 0 {
		c = aV
		goto b
	}
	hr = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1109, 8971804, hr, hr)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	c = aV
	goto b
dV:
	m.StepsLeft = b - 1
	aU = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if aU == 0 {
		goto dW
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = hp
	mn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if mn == hp {
		c = aU
		goto b
	}
	hq = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1025, 8971779, hq, hq)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	c = aU
	goto b
dX:
	m.StepsLeft = b - 1
	p = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	if p == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 9
	me = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = me
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aS == 0 {
		goto dZ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = hj | 1
	m.StepsLeft = b - 1
	mg = Fn5771(m, l0, aS, p)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if mg != 0 {
		goto d0
	}
	dc = aS
d1:
	m.StepsLeft = b - 1
	aT = Fn5770(m, l0, dc)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if aT == 0 {
		goto d
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aT)))
	hl = mj + 1
	if 21 < uint32(hl) {
		goto d
	}
	hm = int32(1) << (uint(hl) % 32)
	if hm&2097014 != 0 {
		goto cS
	}
	if hm&2097288 != 0 {
		goto d2
	}
	ho = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1005, 8969740, ho, ho)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto d
aN:
	ag = 1
	goto k
aO:
	ag = 0
	goto k
aQ:
	ag = 0
	goto k
aR:
	bp = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	eV = 8895560
	if bp == eV {
		goto d3
	}
	if bp == 0 {
		goto d4
	}
	bq = bp
	br = eV
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if eW != kX {
		goto d6
	}
	eX = 1
	if eW != 0 {
		bq = bq + eX
		br = br + eX
		goto d5
	}
	ah = 1
O:
	if ah != 0 {
		goto cT
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	eY = kY
	goto aS
d3:
	ah = 1
	goto O
d4:
	ah = 0
	goto O
d6:
	ah = 0
	goto O
aT:
	ai = 1
	goto l
aU:
	ai = 0
	goto l
aW:
	ai = 0
	goto l
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	e3 = 8895560
	if bv == e3 {
		goto d7
	}
	if bv == 0 {
		goto d8
	}
	bw = bv
	bx = e3
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if e4 != k1 {
		goto ea
	}
	e5 = 1
	if e4 != 0 {
		bw = bw + e5
		bx = bx + e5
		goto d9
	}
	aj = 1
P:
	if aj != 0 {
		goto dX
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e6 = k2
	goto aY
d7:
	aj = 1
	goto P
d8:
	aj = 0
	goto P
ea:
	aj = 0
	goto P
aZ:
	ak = 1
	goto m
a0:
	ak = 0
	goto m
a2:
	ak = 0
	goto m
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	fb = 8895560
	if bB == fb {
		goto eb
	}
	if bB == 0 {
		goto ec
	}
	bC = bB
	bD = fb
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if fc != k5 {
		goto ee
	}
	fd = 1
	if fc != 0 {
		bC = bC + fd
		bD = bD + fd
		goto ed
	}
	al = 1
Q:
	if al != 0 {
		goto dV
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fe = k6
	goto a4
eb:
	al = 1
	goto Q
ec:
	al = 0
	goto Q
ee:
	al = 0
	goto Q
a5:
	am = 1
	goto n
a6:
	am = 0
	goto n
a8:
	am = 0
	goto n
a9:
	bH = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	fj = 8895560
	if bH == fj {
		goto ef
	}
	if bH == 0 {
		goto eg
	}
	bI = bH
	bJ = fj
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if fk != k9 {
		goto ei
	}
	fl = 1
	if fk != 0 {
		bI = bI + fl
		bJ = bJ + fl
		goto eh
	}
	an = 1
R:
	if an != 0 {
		goto dT
	}
	la = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fm = la
	goto ba
ef:
	an = 1
	goto R
eg:
	an = 0
	goto R
ei:
	an = 0
	goto R
bb:
	ao = 1
	goto o
bc:
	ao = 0
	goto o
be:
	ao = 0
	goto o
bf:
	bN = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	fr = 8895560
	if bN == fr {
		goto ej
	}
	if bN == 0 {
		goto ek
	}
	bO = bN
	bP = fr
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if fs != ld {
		goto em
	}
	ft = 1
	if fs != 0 {
		bO = bO + ft
		bP = bP + ft
		goto el
	}
	ap = 1
S:
	if ap != 0 {
		goto dQ
	}
	le = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fu = le
	goto bg
ej:
	ap = 1
	goto S
ek:
	ap = 0
	goto S
em:
	ap = 0
	goto S
bh:
	aq = 1
	goto p
bi:
	aq = 0
	goto p
bk:
	aq = 0
	goto p
bl:
	bT = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	fz = 8895560
	if bT == fz {
		goto en
	}
	if bT == 0 {
		goto eo
	}
	bU = bT
	bV = fz
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if fA != lh {
		goto eq
	}
	fB = 1
	if fA != 0 {
		bU = bU + fB
		bV = bV + fB
		goto ep
	}
	ar = 1
T:
	if ar != 0 {
		goto dN
	}
	li = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fC = li
	goto bm
en:
	ar = 1
	goto T
eo:
	ar = 0
	goto T
eq:
	ar = 0
	goto T
bn:
	as = 1
	goto q
bo:
	as = 0
	goto q
bq:
	as = 0
	goto q
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	fH = 8895560
	if bZ == fH {
		goto er
	}
	if bZ == 0 {
		goto es
	}
	b0 = bZ
	b1 = fH
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if fI != ll {
		goto eu
	}
	fJ = 1
	if fI != 0 {
		b0 = b0 + fJ
		b1 = b1 + fJ
		goto et
	}
	at = 1
U:
	if at != 0 {
		goto dK
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fK = lm
	goto bs
er:
	at = 1
	goto U
es:
	at = 0
	goto U
eu:
	at = 0
	goto U
bt:
	au = 1
	goto r
bu:
	au = 0
	goto r
bw:
	au = 0
	goto r
bx:
	b5 = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	fP = 8895560
	if b5 == fP {
		goto ev
	}
	if b5 == 0 {
		goto ew
	}
	b6 = b5
	b7 = fP
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fQ != lp {
		goto ey
	}
	fR = 1
	if fQ != 0 {
		b6 = b6 + fR
		b7 = b7 + fR
		goto ex
	}
	av = 1
V:
	if av != 0 {
		goto dH
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fS = lq
	goto by
ev:
	av = 1
	goto V
ew:
	av = 0
	goto V
ey:
	av = 0
	goto V
bz:
	aw = 1
	goto s
bA:
	aw = 0
	goto s
bC:
	aw = 0
	goto s
bD:
	cb = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	fX = 8895560
	if cb == fX {
		goto ez
	}
	if cb == 0 {
		goto eA
	}
	cc = cb
	cd = fX
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if fY != lt {
		goto eC
	}
	fZ = 1
	if fY != 0 {
		cc = cc + fZ
		cd = cd + fZ
		goto eB
	}
	ax = 1
W:
	if ax != 0 {
		goto dE
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f0 = lu
	goto bE
ez:
	ax = 1
	goto W
eA:
	ax = 0
	goto W
eC:
	ax = 0
	goto W
bF:
	ay = 1
	goto t
bG:
	ay = 0
	goto t
bI:
	ay = 0
	goto t
bJ:
	ch = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	f5 = 8895560
	if ch == f5 {
		goto eD
	}
	if ch == 0 {
		goto eE
	}
	ci = ch
	cj = f5
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if f6 != lx {
		goto eG
	}
	f7 = 1
	if f6 != 0 {
		ci = ci + f7
		cj = cj + f7
		goto eF
	}
	az = 1
X:
	if az != 0 {
		goto dv
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f8 = ly
	goto bK
eD:
	az = 1
	goto X
eE:
	az = 0
	goto X
eG:
	az = 0
	goto X
bL:
	aA = 1
	goto u
bM:
	aA = 0
	goto u
bO:
	aA = 0
	goto u
bP:
	cn = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	gd = 8895560
	if cn == gd {
		goto eH
	}
	if cn == 0 {
		goto eI
	}
	co = cn
	cp = gd
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if ge != lB {
		goto eK
	}
	gf = 1
	if ge != 0 {
		co = co + gf
		cp = cp + gf
		goto eJ
	}
	aB = 1
Y:
	if aB != 0 {
		goto dn
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gg = lC
	goto bQ
eH:
	aB = 1
	goto Y
eI:
	aB = 0
	goto Y
eK:
	aB = 0
	goto Y
bR:
	aC = 1
	goto v
bS:
	aC = 0
	goto v
bU:
	aC = 0
	goto v
bV:
	ct = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	gl = 8895560
	if ct == gl {
		goto eL
	}
	if ct == 0 {
		goto eM
	}
	cu = ct
	cv = gl
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if gm != lF {
		goto eO
	}
	gn = 1
	if gm != 0 {
		cu = cu + gn
		cv = cv + gn
		goto eN
	}
	aD = 1
Z:
	if aD != 0 {
		goto de
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gp = lG
	goto bW
eL:
	aD = 1
	goto Z
eM:
	aD = 0
	goto Z
eO:
	aD = 0
	goto Z
bX:
	aE = 1
	goto w
bY:
	aE = 0
	goto w
b0:
	aE = 0
	goto w
b1:
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	gu = 8895560
	if cz == gu {
		goto eP
	}
	if cz == 0 {
		goto eQ
	}
	cA = cz
	cB = gu
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gv != lJ {
		goto eS
	}
	gw = 1
	if gv != 0 {
		cA = cA + gw
		cB = cB + gw
		goto eR
	}
	aF = 1
aa:
	if aF != 0 {
		goto db
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gx = lK
	goto b2
eP:
	aF = 1
	goto aa
eQ:
	aF = 0
	goto aa
eS:
	aF = 0
	goto aa
b3:
	aG = 1
	goto x
b4:
	aG = 0
	goto x
b6:
	aG = 0
	goto x
b7:
	cF = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	gC = 8895560
	if cF == gC {
		goto eT
	}
	if cF == 0 {
		goto eU
	}
	cG = cF
	cH = gC
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gD != lN {
		goto eW
	}
	gE = 1
	if gD != 0 {
		cG = cG + gE
		cH = cH + gE
		goto eV
	}
	aH = 1
ab:
	if aH != 0 {
		goto cR
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gF = lO
	goto b8
eT:
	aH = 1
	goto ab
eU:
	aH = 0
	goto ab
eW:
	aH = 0
	goto ab
b9:
	aI = 1
	goto y
ca:
	aI = 0
	goto y
cc:
	aI = 0
	goto y
cd:
	cL = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gK = 8895560
	if cL == gK {
		goto eX
	}
	if cL == 0 {
		goto eY
	}
	cM = cL
	cN = gK
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if gL != lR {
		goto e0
	}
	gM = 1
	if gL != 0 {
		cM = cM + gM
		cN = cN + gM
		goto eZ
	}
	aJ = 1
ac:
	if aJ != 0 {
		goto cG
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gN = lS
	goto ce
eX:
	aJ = 1
	goto ac
eY:
	aJ = 0
	goto ac
e0:
	aJ = 0
	goto ac
cf:
	aK = 1
	goto z
cg:
	aK = 0
	goto z
ci:
	aK = 0
	goto z
cj:
	cR = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	gS = 8895560
	if cR == gS {
		goto e1
	}
	if cR == 0 {
		goto e2
	}
	cS = cR
	cT = gS
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if gT != lV {
		goto e4
	}
	gU = 1
	if gT != 0 {
		cS = cS + gU
		cT = cT + gU
		goto e3
	}
	aL = 1
ad:
	if aL != 0 {
		goto c9
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gV = lW
	goto ck
e1:
	aL = 1
	goto ad
e2:
	aL = 0
	goto ad
e4:
	aL = 0
	goto ad
cl:
	aM = 1
	goto A
cm:
	aM = 0
	goto A
co:
	aM = 0
	goto A
cp:
	cX = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	g0 = 8895560
	if cX == g0 {
		goto e5
	}
	if cX == 0 {
		goto e6
	}
	cY = cX
	cZ = g0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if g1 != lZ {
		goto e8
	}
	g2 = 1
	if g1 != 0 {
		cY = cY + g2
		cZ = cZ + g2
		goto e7
	}
	aN = 1
ae:
	if aN != 0 {
		goto c6
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g3 = l2
	goto cq
e5:
	aN = 1
	goto ae
e6:
	aN = 0
	goto ae
e8:
	aN = 0
	goto ae
cr:
	aO = 1
	goto B
cs:
	aO = 0
	goto B
cu:
	aO = 0
	goto B
cv:
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	g8 = 8895560
	if c3 == g8 {
		goto e9
	}
	if c3 == 0 {
		goto fa
	}
	c4 = c3
	c5 = g8
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if g9 != l5 {
		goto fc
	}
	ha = 1
	if g9 != 0 {
		c4 = c4 + ha
		c5 = c5 + ha
		goto fb
	}
	aP = 1
af:
	if aP != 0 {
		goto cW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hb = l6
	goto cw
e9:
	aP = 1
	goto af
fa:
	aP = 0
	goto af
fc:
	aP = 0
	goto af
cx:
	aQ = 1
	goto C
cy:
	aQ = 0
	goto C
cA:
	aQ = 0
	goto C
cB:
	aR = 1
	goto D
cC:
	aR = 0
	goto D
cE:
	aR = 0
	goto D
a:
	m.StepsLeft = b
	return 0
dY:
	c = 0
	goto b
dZ:
	hi = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1004, 8967213, hi, hi)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	c = p
	goto b
d0:
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if hk == 0 {
		goto E
	}
	dc = hk
	goto d1
d2:
	hn = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1003, 8957106, hn, hn)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto d
dW:
	c = 0
	goto b
dU:
	c = 0
	goto b
dR:
	c = 0
	goto b
dS:
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1023, 8954615, mt, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	c = O
	goto b
dO:
	c = 0
	goto b
dP:
	my = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1023, 8954615, my, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	c = P
	goto b
dL:
	c = 0
	goto b
dM:
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1023, 8954615, mD, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	c = Q
	goto b
dI:
	c = 0
	goto b
dJ:
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1023, 8954615, mI, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	c = D
	goto b
dF:
	c = 0
	goto b
dG:
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1023, 8954615, mN, 0)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	c = R
	goto b
dw:
	c = 0
	goto b
ag:
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if m2 != 0 {
		goto fd
	}
fe:
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hK = *(*int32)(unsafe.Add(a, uint32(m4)+28))
	if hK != 0 {
		hL = hK
		goto ay
	}
	m.StepsLeft = b - 1
	di = Fn5136(m, 10)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(m6)+28)) = di
	if di != 0 {
		hL = di
		goto ay
	}
	dj = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1098, 8967990, dj, dj)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	c = dj
	goto b
dx:
	hx = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1102, 8970857, hx, hx)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto ag
ff:
	mY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	mZ = Fn18814(m, mY, 0, 1)
	a = m.M
	b = m.StepsLeft
	if mZ == 0 {
		goto ag
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1100, 8971267, m0, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto ag
M:
	goto ff
dz:
	aW = aW + 1
	goto dy
N:
	mX = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(mX)
	goto M
dA:
	F = E
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch hC {
	case 0:
		goto M
	default:
	case 9, 10, 13, 32:
		goto fg
	}
	F = F + 1
	goto az
fg:
	hD = hC
	dd = F
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hD & 255 {
	case 0:
		dh = F
		goto N
	default:
	case 9, 10, 13, 32:
		goto fi
	}
	F = dd
	goto az
fi:
	hE = dd + 1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	hD = mV
	dd = hE
	goto fh
dC:
	df = de
	dg = aX
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch df & 255 {
	case 0:
		dh = S
		goto N
	default:
		hG = df
		hH = dg
		goto dD
	case 9, 10, 13, 32:
	}
	hF = dg + 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	df = mW
	dg = hF
	goto fj
fd:
	hJ = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1103, 8954513, hJ, hJ)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto fe
ay:
	m8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	m9 = Fn5145(m, hL, m8, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	if 0 <= m9 {
		c = h
		goto b
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(nb)+28))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = 0
	if base.B2i32(T == z)|base.B2i32(U == z) != 0 {
		r = z
		goto f
	}
	hM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hM == 0 {
		r = z
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(T)+16))
	hO = base.I32_rotl(hN, int32(15))
	hP = hN ^ 15104
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if hQ != 0 {
		goto fk
	}
	dm = hP
	hW = hO
fl:
	hX = *(*int32)(unsafe.Add(a, uint32(T)))
	hY = dm * 81
	hZ = 7
	dn = 5
	do = base.I32_rotl(hY+base.I32_rotl(hW+dm*9, hZ)*dn, hZ) * dn
	dp = do ^ hY + base.I32_rotl(do, int32(14))
	dq = dp ^ do + base.I32_rotl(dp, int32(26))
	h0 = dq ^ dp + base.I32_rotl(dq, dn)
	h1 = h0 ^ dq + base.I32_rotl(h0, int32(24))
	dr = hM - 1
	h2 = h1 & dr
	h3 = hX + h2*20
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if h4 == 0 {
		r = z
		goto f
	}
	q = h3
	ds = 0
	h5 = h4
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h5 != h1|-2147483648 {
		goto ah
	}
	nc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(nc == 0)|base.B2i32(h6 != U) != 0 {
		goto aA
	}
	nd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if nd != 0 {
		goto aA
	}
	ne = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ne == 0 {
		goto aB
	}
aA:
	m.StepsLeft = b - 1
	nf = Fn18578(m, h6, U)
	a = m.M
	b = m.StepsLeft
	if nf != 0 {
		goto ah
	}
	ng = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ng != 0 {
		goto ah
	}
	nh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if nh == 0 {
		goto aB
	}
ah:
	h7 = ds + (h2 + 1)
	if h7&dr != 0 {
		goto fn
	}
	dt = hX
fo:
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du == 0 {
		r = z
		goto f
	}
	h8 = ds + 1
	if uint32(h8) <= uint32((h7-du)&dr) {
		q = dt
		ds = h8
		h5 = du
		goto fm
	}
	r = z
f:
	if r == 0 {
		goto fp
	}
	nl = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = nl
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = h
	c = h
	goto b
fk:
	hR = hQ
	hS = hP
	dk = U + 1
	hT = hO
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = (hS + hR&255) * 9
	hU = base.I32_rotl(dl+hT, int32(7)) * 5
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if hV != 0 {
		hR = hV
		hS = dl
		dk = dk + 1
		hT = hU
		goto fq
	}
	dm = dl
	hW = hU
	goto fl
fr:
	ni = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = ni
	goto f
aB:
	goto fr
fn:
	dt = q + 20
	goto fo
fp:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h9 != 0 {
		goto fs
	}
	dv = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1098, 8959335, dv, dv)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	c = dv
	goto b
fs:
	ia = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1098, 8988411, h9, ia)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	c = ia
	goto b
do:
	ib = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1110, 8970391, ib, ib)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	c = l
	goto b
ft:
	m.StepsLeft = b - 1
	ns = Fn18814(m, n, 0, 1)
	a = m.M
	b = m.StepsLeft
	if ns != 0 {
		goto fu
	}
fv:
	m.StepsLeft = b - 1
	io = Fn5772(m, l1)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if io == 0 {
		goto fw
	}
	e = io
fx:
	m.StepsLeft = b - 1
	f = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if f == 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	A = 0
	if base.B2i32(W == A)|base.B2i32(e == A) != 0 {
		o = A
		goto g
	}
	ip = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ip == 0 {
		o = A
		goto g
	}
	iq = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ir = base.I32_rotl(iq, int32(15))
	is = iq ^ 15104
	it = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if it != 0 {
		goto fz
	}
	dD = is
	iz = ir
fA:
	iA = *(*int32)(unsafe.Add(a, uint32(W)))
	iB = dD * 81
	iC = 7
	dE = 5
	dF = base.I32_rotl(iB+base.I32_rotl(iz+dD*9, iC)*dE, iC) * dE
	dG = dF ^ iB + base.I32_rotl(dF, int32(14))
	dH = dG ^ dF + base.I32_rotl(dG, int32(26))
	iD = dH ^ dG + base.I32_rotl(dH, dE)
	iE = iD ^ dH + base.I32_rotl(iD, int32(24))
	dI = ip - 1
	iF = iE & dI
	iG = iA + iF*20
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if iH == 0 {
		o = A
		goto g
	}
	s = iG
	dJ = 0
	iI = iH
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iI != iE|-2147483648 {
		goto ai
	}
	nC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if base.B2i32(nC == 0)|base.B2i32(iJ != e) != 0 {
		goto aC
	}
	nD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nD != 0 {
		goto aC
	}
	nE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if nE == 0 {
		goto aD
	}
aC:
	m.StepsLeft = b - 1
	nF = Fn18578(m, iJ, e)
	a = m.M
	b = m.StepsLeft
	if nF != 0 {
		goto ai
	}
	nG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nG != 0 {
		goto ai
	}
	nH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if nH == 0 {
		goto aD
	}
ai:
	iK = dJ + (iF + 1)
	if iK&dI != 0 {
		goto fC
	}
	dK = iA
fD:
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL == 0 {
		o = A
		goto g
	}
	iL = dJ + 1
	if uint32(iL) <= uint32((iK-dL)&dI) {
		s = dK
		dJ = iL
		iI = dL
		goto fB
	}
	o = A
g:
	if o == 0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	iM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iM == 0 {
		goto fF
	}
	nL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	nN = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, nL, nM)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if nN != 1 {
		goto fG
	}
	iN = 8494311
	if e == iN {
		goto fH
	}
	if e == 0 {
		goto fI
	}
	dM = e
	dN = iN
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if iO != nR {
		goto fK
	}
	iP = 1
	if iO != 0 {
		dM = dM + iP
		dN = dN + iP
		goto fJ
	}
	a0 = 1
aj:
	if a0 == 0 {
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iQ = 8819000
	if dO == iQ {
		goto fL
	}
	if dO == 0 {
		goto fM
	}
	dP = dO
	dQ = iQ
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if iR != nS {
		goto fO
	}
	iS = 1
	if iR != 0 {
		dP = dP + iS
		dQ = dQ + iS
		goto fN
	}
	a1 = 1
ak:
	if a1 == 0 {
		goto fP
	}
fQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 1
h:
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if iW == 0 {
		c = f
		goto b
	}
	i = iW
	X = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	iX = 8594861
	if dU == iX {
		goto fS
	}
	if dU == 0 {
		goto fT
	}
	dV = dU
	dW = iX
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if iY != nU {
		goto fV
	}
	iZ = 1
	if iY != 0 {
		dV = dV + iZ
		dW = dW + iZ
		goto fU
	}
	a3 = 1
al:
	if a3 != 0 {
		goto fW
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	jb = 8432072
	if d3 == jb {
		goto fX
	}
	if d3 == 0 {
		goto fY
	}
	d4 = d3
	d5 = jb
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if jc != n4 {
		goto f0
	}
	jd = 1
	if jc != 0 {
		d4 = d4 + jd
		d5 = d5 + jd
		goto fZ
	}
	a7 = 1
am:
	if a7 != 0 {
		goto f1
	}
	d7 = i
f2:
	n8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, d7, 1009, 8961797, n8, 0)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	c = f
	goto b
K:
	goto ft
dq:
	aY = aY + 1
	goto dp
L:
	nr = 0
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(nr)
	goto K
dr:
	G = n
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch ih {
	case 0:
		goto K
	default:
	case 9, 10, 13, 32:
		goto f3
	}
	G = G + 1
	goto aE
f3:
	ii = ih
	dw = G
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ii & 255 {
	case 0:
		dA = G
		goto L
	default:
	case 9, 10, 13, 32:
		goto f5
	}
	G = dw
	goto aE
f5:
	ij = dw + 1
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	ii = np
	dw = ij
	goto f4
dt:
	dy = dx
	dz = aZ
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch dy & 255 {
	case 0:
		dA = V
		goto L
	default:
		il = dy
		im = dz
		goto du
	case 9, 10, 13, 32:
	}
	ik = dz + 1
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	dy = nq
	dz = ik
	goto f6
fu:
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1112, 8971195, n, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto fv
fw:
	m.StepsLeft = b - 1
	nv = Fn5058(m, 8895560)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	e = nv
	goto fx
fy:
	ny = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ny].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[nA].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	c = 0
	goto b
fz:
	iu = it
	iv = is
	dB = e + 1
	iw = ir
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = (iv + iu&255) * 9
	ix = base.I32_rotl(dC+iw, int32(7)) * 5
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if iy != 0 {
		iu = iy
		iv = dC
		dB = dB + 1
		iw = ix
		goto f7
	}
	dD = dC
	iz = ix
	goto fA
f8:
	nI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	o = nI
	goto g
aD:
	goto f8
fC:
	dK = s + 20
	goto fD
fE:
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1116, 8988372, e, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto h
fF:
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1026, 8989104, e, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	goto h
fG:
	nP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1111, 8988318, nP, e)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto h
fH:
	a0 = 1
	goto aj
fI:
	a0 = 0
	goto aj
fK:
	a0 = 0
	goto aj
fL:
	a1 = 1
	goto ak
fM:
	a1 = 0
	goto ak
fO:
	a1 = 0
	goto ak
fP:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iT = 8797842
	if dR == iT {
		goto f9
	}
	if dR == 0 {
		goto ga
	}
	dS = dR
	dT = iT
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if iU != nT {
		goto gc
	}
	iV = 1
	if iU != 0 {
		dS = dS + iV
		dT = dT + iV
		goto gb
	}
	a2 = 1
an:
	if a2 == 0 {
		goto h
	}
	goto fQ
f9:
	a2 = 1
	goto an
ga:
	a2 = 0
	goto an
gc:
	a2 = 0
	goto an
fS:
	a3 = 1
	goto al
fT:
	a3 = 0
	goto al
fV:
	a3 = 0
	goto al
fW:
	i0 = 8895560
	if e == i0 {
		goto gd
	}
	if e == 0 {
		goto ge
	}
	dX = e
	dY = i0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if i1 != nV {
		goto gg
	}
	i2 = 1
	if i1 != 0 {
		dX = dX + i2
		dY = dY + i2
		goto gf
	}
	a4 = 1
ao:
	if a4 != 0 {
		goto gh
	}
	m.StepsLeft = b - 1
	B = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if B != 0 {
		goto gi
	}
	i9 = X
gj:
	n3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	d2 = n3
	ja = i9
gk:
	if d2 != 0 {
		i = d2
		X = ja
		goto fR
	}
	c = f
	goto b
gd:
	a4 = 1
	goto ao
ge:
	a4 = 0
	goto ao
gg:
	a4 = 0
	goto ao
gh:
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1058, 8959285, e, 0)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	i3 = i
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i3)+24))
	if a5 == 0 {
		c = f
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	i4 = 8594861
	if dZ == i4 {
		goto gm
	}
	if dZ == 0 {
		goto gn
	}
	d0 = dZ
	d1 = i4
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if i5 != nX {
		goto gq
	}
	i6 = 1
	if i5 != 0 {
		d0 = d0 + i6
		d1 = d1 + i6
		goto gp
	}
	a6 = 1
ap:
	if a6 != 0 {
		i3 = a5
		goto gl
	}
	d2 = a5
	ja = X
	goto gk
gm:
	a6 = 1
	goto ap
gn:
	a6 = 0
	goto ap
gq:
	a6 = 0
	goto ap
gi:
	*(*int32)(unsafe.Add(a, uint32(B))) = 6
	m.StepsLeft = b - 1
	i7 = Fn5506(m, i, 8674312)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i7
	if i7 == 0 {
		goto gr
	}
gs:
	m.StepsLeft = b - 1
	n1 = Fn5477(m, i)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n1
	if X == 0 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = B
gu:
	i9 = B
	goto gj
gr:
	i8 = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1059, 8970838, i8, i8)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	goto gs
gt:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	goto gu
fX:
	a7 = 1
	goto am
fY:
	a7 = 0
	goto am
f0:
	a7 = 0
	goto am
f1:
	m.StepsLeft = b - 1
	a8 = Fn5728(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if a8 == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a8
	je = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if je == 0 {
		goto gv
	}
	d6 = je
	a9 = 0
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ba = Fn5770(m, l0, d6)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if ba != 0 {
		goto gx
	}
	jg = a9
gy:
	jh = *(*int32)(unsafe.Add(a, uint32(d6)+24))
	if jh != 0 {
		d6 = jh
		a9 = jg
		goto gw
	}
gz:
	ji = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ji == 0 {
		c = f
		goto b
	}
	d7 = ji
	goto f2
gv:
	jf = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, i, 1030, 8956925, jf, jf)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto gz
gx:
	if a9 == 0 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = ba
gB:
	jg = ba
	goto gy
gA:
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = ba
	goto gB
df:
	c = 0
	goto b
aq:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if eq == 0 {
		goto gC
	}
	oC = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if uint32(oC-3) <= 1 {
		goto gD
	}
gE:
	jT = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1108, 8956746, jT, jT)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	c = d
	goto b
dg:
	aa = 0
	ep = l
	goto aq
gF:
	m.StepsLeft = b - 1
	og = Fn18814(m, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	if og != 0 {
		goto gG
	}
gH:
	m.StepsLeft = b - 1
	ju = Fn5772(m, l1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if ju == 0 {
		goto gI
	}
	j = ju
gJ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	if base.B2i32(Z == u)|base.B2i32(j == u) != 0 {
		k = u
		goto i
	}
	jv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if jv == 0 {
		k = u
		goto i
	}
	jw = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	jx = base.I32_rotl(jw, int32(15))
	jy = jw ^ 15104
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if jz != 0 {
		goto gK
	}
	ef = jy
	jF = jx
gL:
	jG = *(*int32)(unsafe.Add(a, uint32(Z)))
	jH = ef * 81
	jI = 7
	eg = 5
	eh = base.I32_rotl(jH+base.I32_rotl(jF+ef*9, jI)*eg, jI) * eg
	ei = eh ^ jH + base.I32_rotl(eh, int32(14))
	ej = ei ^ eh + base.I32_rotl(ei, int32(26))
	jJ = ej ^ ei + base.I32_rotl(ej, eg)
	jK = jJ ^ ej + base.I32_rotl(jJ, int32(24))
	ek = jv - 1
	jL = jK & ek
	jM = jG + jL*20
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if jN == 0 {
		k = u
		goto i
	}
	v = jM
	el = 0
	jO = jN
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jO != jK|-2147483648 {
		goto ar
	}
	ol = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if base.B2i32(ol == 0)|base.B2i32(jP != j) != 0 {
		goto aF
	}
	om = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if om != 0 {
		goto aF
	}
	on = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if on == 0 {
		goto aG
	}
aF:
	m.StepsLeft = b - 1
	oo = Fn18578(m, jP, j)
	a = m.M
	b = m.StepsLeft
	if oo != 0 {
		goto ar
	}
	op = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if op != 0 {
		goto ar
	}
	oq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if oq == 0 {
		goto aG
	}
ar:
	jQ = el + (jL + 1)
	if jQ&ek != 0 {
		goto gN
	}
	em = jG
gO:
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if en == 0 {
		k = u
		goto i
	}
	jR = el + 1
	if uint32(jR) <= uint32((jQ-en)&ek) {
		v = em
		el = jR
		jO = en
		goto gM
	}
	k = u
i:
	if k == 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	jS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jS == 0 {
		goto gQ
	}
	ou = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ow = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, ou, ov)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow == 1 {
		eo = 1
		goto aH
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1111, 8988318, oy, j)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	eo = 0
aH:
	aa = k
	ep = eo
	goto aq
I:
	goto gF
di:
	bb = bb + 1
	goto dh
J:
	of = 0
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(of)
	goto I
dj:
	H = t
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch jn {
	case 0:
		goto I
	default:
	case 9, 10, 13, 32:
		goto gR
	}
	H = H + 1
	goto aI
gR:
	jo = jn
	d8 = H
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch jo & 255 {
	case 0:
		ec = H
		goto J
	default:
	case 9, 10, 13, 32:
		goto gT
	}
	H = d8
	goto aI
gT:
	jp = d8 + 1
	od = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	jo = od
	d8 = jp
	goto gS
dl:
	ea = d9
	eb = bc
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ea & 255 {
	case 0:
		ec = Y
		goto J
	default:
		jr = ea
		js = eb
		goto dm
	case 9, 10, 13, 32:
	}
	jq = eb + 1
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	ea = oe
	eb = jq
	goto gU
gG:
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1112, 8971161, t, 0)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto gH
gI:
	m.StepsLeft = b - 1
	oj = Fn5058(m, 8895560)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	j = oj
	goto gJ
gK:
	jA = jz
	jB = jy
	ed = j + 1
	jC = jx
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = (jB + jA&255) * 9
	jD = base.I32_rotl(ee+jC, int32(7)) * 5
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if jE != 0 {
		jA = jE
		jB = ee
		ed = ed + 1
		jC = jD
		goto gV
	}
	ef = ee
	jF = jD
	goto gL
gW:
	or = *(*int32)(unsafe.Add(a, uint32(v)+16))
	k = or
	goto i
aG:
	goto gW
gN:
	em = v + 20
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1116, 8988372, j, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aa = u
	ep = l
	goto aq
gQ:
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1026, 8989104, j, 0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	eo = l
	goto aH
gC:
	m.StepsLeft = b - 1
	oA = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = oA
	c = d
	goto b
gX:
	m.StepsLeft = b - 1
	er = Fn5477(m, l1)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = er
	if er == 0 {
		goto gY
	}
	if aa == 0 {
		c = d
		goto b
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if base.B2i32(jV == 0)|(ep^1) != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	oH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	oJ = m.T0[jV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, oH, oI, er, N+12, l1)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if oJ != 1 {
		goto gZ
	}
	jW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if jW == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = jW
	c = d
	goto b
gD:
	oD = *(*int32)(unsafe.Add(a, uint32(eq)+24))
	if oD == 0 {
		goto gX
	}
	goto gE
gY:
	jU = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1120, 8956996, jU, jU)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	c = d
	goto b
gZ:
	oL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1051, 8988699, oL, oM)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	c = d
	goto b
dc:
	c = 0
	goto b
dd:
	oP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1023, 8954615, oP, 0)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	c = ab
	goto b
da:
	c = 0
	goto b
c7:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = oW
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = es
	goto c8
cX:
	j0 = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1063, 8965884, j0, j0)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	c = l
	goto b
cY:
	c = 0
	goto b
as:
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pd != 0 {
		goto g0
	}
g1:
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ke = *(*int32)(unsafe.Add(a, uint32(pf)+28))
	if ke != 0 {
		kf = ke
		goto aJ
	}
	m.StepsLeft = b - 1
	ey = Fn5136(m, 10)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ph)+28)) = ey
	if ey != 0 {
		kf = ey
		goto aJ
	}
	ez = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1060, 8967990, ez, ez)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	c = ez
	goto b
cZ:
	j1 = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1062, 8970874, j1, j1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto as
g2:
	o9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	pa = Fn18814(m, o9, 0, 1)
	a = m.M
	b = m.StepsLeft
	if pa == 0 {
		goto as
	}
	pb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1061, 8971299, pb, 0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto as
G:
	goto g2
c1:
	be = be + 1
	goto c0
H:
	o8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(o8)
	goto G
c2:
	J = I
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch j6 {
	case 0:
		goto G
	default:
	case 9, 10, 13, 32:
		goto g3
	}
	J = J + 1
	goto aK
g3:
	j7 = j6
	et = J
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch j7 & 255 {
	case 0:
		ex = J
		goto H
	default:
	case 9, 10, 13, 32:
		goto g5
	}
	J = et
	goto aK
g5:
	j8 = et + 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(j8))))
	j7 = o6
	et = j8
	goto g4
c4:
	ev = eu
	ew = bf
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ev & 255 {
	case 0:
		ex = ac
		goto H
	default:
		ka = ev
		kb = ew
		goto c5
	case 9, 10, 13, 32:
	}
	j9 = ew + 1
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(j9))))
	ev = o7
	ew = j9
	goto g6
g0:
	kd = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1064, 8954531, kd, kd)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	goto g1
aJ:
	kg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kg == 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	pj = Fn5145(m, kf, kg, g)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if 0 <= pj {
		c = g
		goto b
	}
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(pl)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = 0
	if base.B2i32(ad == C)|base.B2i32(ae == C) != 0 {
		x = C
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if kh == 0 {
		x = C
		goto j
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	kj = base.I32_rotl(ki, int32(15))
	kk = ki ^ 15104
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if kl != 0 {
		goto g7
	}
	eC = kk
	kr = kj
g8:
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	kt = eC * 81
	ku = 7
	eD = 5
	eE = base.I32_rotl(kt+base.I32_rotl(kr+eC*9, ku)*eD, ku) * eD
	eF = eE ^ kt + base.I32_rotl(eE, int32(14))
	eG = eF ^ eE + base.I32_rotl(eF, int32(26))
	kv = eG ^ eF + base.I32_rotl(eG, eD)
	kw = kv ^ eG + base.I32_rotl(kv, int32(24))
	eH = kh - 1
	kx = kw & eH
	ky = ks + kx*20
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if kz == 0 {
		x = C
		goto j
	}
	w = ky
	eI = 0
	kA = kz
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kA != kw|-2147483648 {
		goto at
	}
	pm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(pm == 0)|base.B2i32(kB != ae) != 0 {
		goto aL
	}
	pn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pn != 0 {
		goto aL
	}
	po = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if po == 0 {
		goto aM
	}
aL:
	m.StepsLeft = b - 1
	pp = Fn18578(m, kB, ae)
	a = m.M
	b = m.StepsLeft
	if pp != 0 {
		goto at
	}
	pq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pq != 0 {
		goto at
	}
	pr = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if pr == 0 {
		goto aM
	}
at:
	kC = eI + (kx + 1)
	if kC&eH != 0 {
		goto ha
	}
	eJ = ks
hb:
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK == 0 {
		x = C
		goto j
	}
	kD = eI + 1
	if uint32(kD) <= uint32((kC-eK)&eH) {
		w = eJ
		eI = kD
		kA = eK
		goto g9
	}
	x = C
j:
	if x == 0 {
		goto hc
	}
	pv = *(*int32)(unsafe.Add(a, uint32(x)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = pv
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = g
	c = g
	goto b
g7:
	km = kl
	kn = kk
	eA = ae + 1
	ko = kj
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = (kn + km&255) * 9
	kp = base.I32_rotl(eB+ko, int32(7)) * 5
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if kq != 0 {
		km = kq
		kn = eB
		eA = eA + 1
		ko = kp
		goto hd
	}
	eC = eB
	kr = kp
	goto g8
he:
	ps = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = ps
	goto j
aM:
	goto he
ha:
	eJ = w + 20
	goto hb
hc:
	pt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kE = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1060, 8988440, pt, kE)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	c = kE
	goto b
cU:
	kF = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1023, 8954720, kF, kF)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	c = l
	goto b
cV:
	c = 0
	goto b
cI:
	L = bj
	goto cJ
cK:
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn5723(m, l0, l1, 1031, 8954636, pL, 0)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	kR = 0
	goto cQ
cL:
	bk = l1
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if pO != 1 {
		eN = af
		goto ax
	}
	m.StepsLeft = b - 1
	eM = Fn5506(m, bk, 8482776)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if eM == 0 {
		goto hg
	}
	m.StepsLeft = b - 1
	pQ = Fn5510(m, L, 8482776, eM)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	kL = eM
	goto cM
hg:
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if kK != 0 {
		bk = kK
		goto hf
	}
	eN = af
	goto ax
cO:
	eP = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, eP, 1098, 8967990, eP, eP)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto e
cN:
	kQ = kN
	goto cP
}
func Fn5773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, f, d, G, H, r, I, s, J, t, K, L, N, u, j, O int32
	var P, Q, R, S, T, v, w, U, g, c, V, W, k, x, l, n int32
	var y, X, z, h, Y, o, A, p, q, B, Z, C, i, aa, ab, ac int32
	var ad, e, D, E int32
	_ = O
	F = m.G0
	f = F - 48
	m.G0 = f
	m.StepsLeft = a - 1
	d = Fn5728(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 19
	H = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if H != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	r = Fn5136(m, 10)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = r
	if r != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if s == 0 {
		goto h
	}
	t = 0
i:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = K + 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5520(m, s, t, L, 18, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if v == 0 {
		goto j
	}
	g = 0
	c = v
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if W != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = 8442084
	if k == x {
		goto l
	}
	if k == 0 {
		goto m
	}
	l = k
	n = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y != X {
		goto o
	}
	z = 1
	if y != 0 {
		l = l + z
		n = n + z
		goto n
	}
	h = 1
c:
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+36))
	o = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	A = 8895560
	if o == A {
		goto p
	}
	if o == 0 {
		goto q
	}
	p = o
	q = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if B != Z {
		goto s
	}
	C = 1
	if B != 0 {
		p = p + C
		q = q + C
		goto r
	}
	i = 1
d:
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aa = Fn5769(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = aa
t:
	if e != 0 {
		goto u
	}
	D = g
v:
	E = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if E != 0 {
		g = D
		c = E
		goto k
	}
e:
	m.G0 = f + 48
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = u + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = u
	j = f + 16
	m.StepsLeft = a - 1
	O = Fn18554(m, j, 32, 8756876, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	R = Fn5145(m, Q, j, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 <= R {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1045, 8971434, j, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
h:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = J
	goto i
j:
	w = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1048, 8954666, w, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = a - 1
	ac = Fn5770(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = ac
	goto t
l:
	h = 1
	goto c
m:
	h = 0
	goto c
o:
	h = 0
	goto c
p:
	i = 1
	goto d
q:
	i = 0
	goto d
s:
	i = 0
	goto d
u:
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = d
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = e
x:
	D = e
	goto v
w:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = e
	goto x
}
func Fn5923(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b1, h, c, dP, ik, il, im, b2, dQ, b3, dR, dS, in, dT, dU, b4 int32
	var dV, io, dW, aa, ip, b5, aN, dX, iq, ab, dY, dZ, d0, ac, d1, d2 int32
	var ir, is, it, iu, iv, d3, b6, ad, d4, d5, d6, ae, d7, d8, iw, ix int32
	var d9, iy, iz, ea, iA, eb, iB, aO, iC, ec, iD, iE, iF, iG, af, iH int32
	var ed, g, iI, iJ, iK, iL, b7, iM, iN, ee, aP, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, b8, iW, iX, ef, aQ, iY, iZ, i0, Q, b9, eg, eh, ei int32
	var i1, bl, ej, i2, ca, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, cb, aR, jf, jg, jh, ji, ag, bm, ek, jj, ah, jk, jl, el, jm int32
	var em, jn, bn, jo, en, jp, jq, eo, jr, ep, js, eq, jt, er, ju, es int32
	var jv, jw, cc, jx, jy, cd, ce, jz, cf, jA, jB, jC, jD, cg, jE, et int32
	var jF, eu, aS, jG, jH, jI, ch, ev, jJ, ai, jK, jL, jM, ew, jN, y int32
	var ci, ex, cj, ey, jO, jP, ez, jQ, eA, jR, eB, aj, jS, eC, jT, jU int32
	var jV, eD, eE, bo, jW, aT, eF, ck, cl, jX, jY, jZ, eG, j0, j1, j2 int32
	var eH, eI, j3, j4, j5, cm, aU, eJ, eK, j6, cn, eL, eM, j7, eN, eO int32
	var j8, j9, ka, eP, kb, kc, eQ, kd, eR, ke, eS, ak, kf, eT, kg, kh int32
	var ki, eU, eV, eW, eX, co, kj, B, cp, kk, kl, km, kn, ko, bp, kp int32
	var kq, eY, kr, ks, eZ, kt, e0, ku, al, kv, e1, kw, kx, am, ky, kz int32
	var e2, e3, kA, an, R, ao, bq, aV, S, cq, i, ap, br, kB, e4, kC int32
	var e5, aW, aq, cr, bs, e6, cs, kD, kE, kF, e7, kG, kH, kI, T, U int32
	var kJ, kK, ar, kL, kM, as, w, ct, e8, aX, cu, kN, cv, e9, kO, kP int32
	var kQ, kR, kS, fa, kT, kU, kV, cw, kW, fb, t, cx, kX, at, K, cy int32
	var z, fc, bt, fd, kY, kZ, k0, fe, k1, k2, k3, ff, k4, fg, k5, C int32
	var D, aY, au, cz, bu, fh, cA, k6, k7, k8, fi, k9, la, lb, aZ, a0 int32
	var lc, ld, le, lf, lg, lh, a1, bv, a2, li, lj, cB, lk, ll, lm, ln int32
	var lo, lp, bw, fj, lq, lr, a3, fk, cC, cD, ls, lt, lu, fl, lv, lw int32
	var lx, fm, fn, ly, lz, lA, cE, av, fo, fp, lB, lC, fq, lD, fr, lE int32
	var cF, aw, lF, fs, lG, lH, a4, cG, lI, lJ, a5, cH, cI, lK, lL, lM int32
	var ft, lN, lO, lP, fu, fv, lQ, lR, lS, cJ, a6, lT, fw, lU, lV, fx int32
	var lW, fy, lX, ax, lY, fz, lZ, l1, cK, fA, l2, cL, fB, fC, l3, fD int32
	var l4, l5, l6, l7, l8, l9, ma, mb, fE, fF, mc, cM, fG, md, L, me int32
	var fH, mf, mg, fI, mh, fJ, mi, ay, mj, fK, mk, ml, cN, mm, a7, fL int32
	var mn, mo, fM, mp, fN, mq, cO, az, mr, fO, ms, mt, fP, mu, cP, fQ int32
	var bx, mv, fR, mw, mx, my, fS, fT, fU, mz, mA, mB, mC, mD, mE, aA int32
	var mF, cQ, cR, mG, mH, cS, mI, mJ, aB, mK, fV, mL, fW, mM, cT, fX int32
	var fY, mN, fZ, mO, mP, f0, f1, mQ, a8, f2, f3, mR, f4, aC, cU, mS int32
	var mT, f5, mU, f6, a9, mV, f7, f8, f9, ba, mW, by, mX, mY, V, mZ int32
	var m0, E, m1, m2, m3, m4, m5, m6, m7, ga, m8, cV, m9, na, nb, nc int32
	var nd, ne, nf, cW, ng, nh, gb, bb, ni, nj, nk, nl, N, cX, nm, gc int32
	var nn, no, gd, np, ge, nq, cY, aD, nr, gf, ns, nt, nu, nv, gg, nw int32
	var nx, gh, ny, gi, nz, cZ, aE, nA, gj, nB, nC, nD, nE, nF, gk, gl int32
	var nG, bz, nH, nI, nJ, nK, nL, f, gm, aF, nM, aG, aH, gn, c0, nN int32
	var aI, A, gp, c1, nO, W, nP, bA, nQ, bB, nR, c2, c3, gq, nS, gr int32
	var bc, c4, c5, c6, c7, gs, nT, gt, bd, nU, gu, nV, bC, nW, nX, nY int32
	var nZ, X, n0, n1, n2, n3, n4, gv, n5, bD, n6, gw, gx, c8, j, n7 int32
	var O, n8, bE, n9, Y, gy, c9, da, db, dc, gz, oa, gA, be, gB, gC int32
	var dd, de, df, gD, ob, gE, bf, oc, od, bg, dg, dh, oe, of, og, gF int32
	var oh, oi, oj, gG, gH, ok, ol, om, di, aJ, dj, bF, gI, dk, gJ, gK int32
	var on, dl, oo, op, gL, bG, gM, dm, gN, gO, gP, oq, or, gQ, bH, bI int32
	var k, gR, gS, gT, bJ, os, ot, ou, gU, dn, ov, gV, F, do, ow, gW int32
	var d, gX, ox, oy, gY, oz, oA, gZ, bK, g0, g1, g2, oB, g3, g4, bL int32
	var oC, g5, e, bM, g6, bh, oD, n, oE, g7, g8, oF, oG, oH, l, oI int32
	var g9, oJ, oK, ha, oL, oM, oN, o, oO, hb, hc, oP, oQ, oR, p, oS int32
	var hd, he, oT, oU, oV, q, oW, hf, hg, oX, oY, oZ, u, o0, s, dp int32
	var hh, o1, dq, o2, dr, ds, o3, hi, hj, dt, o4, o5, o6, o7, v, du int32
	var hk, o8, o9, pa, pb, pc, pd, hl, pe, bN, hm, pf, pg, ph, pi, pj int32
	var pk, pl, pm, pn, po, pp, hn, pq, pr, ps, pt, pu, ho, pv, hp, pw int32
	var px, hq, py, dv, dw, pz, pA, pB, pC, hr, pD, pE, pF, pG, pH, dx int32
	var pI, pJ, hs, ht, pK, dy, dz, hu, hv, pL, pM, hw, hx, pN, pO, pP int32
	var pQ, pR, pS, pT, hy, dA, hz, G, dB, pU, hA, hB, dC, pV, bO, dD int32
	var pW, dE, hC, hD, hE, hF, hG, pX, pY, pZ, p0, hH, hI, dF, p1, P int32
	var dG, hJ, p2, p3, p4, hK, bP, hL, hM, p5, p6, p7, p8, hN, p9, qa int32
	var qb, hO, qc, qd, hP, qe, hQ, qf, aK, qg, hR, qh, qi, qj, qk, hS int32
	var ql, qm, hT, qn, hU, qo, bQ, qp, hV, qq, qr, hW, qs, qt, hX, qu int32
	var hY, qv, aL, qw, hZ, qx, qy, qz, qA, qB, qC, h0, qD, qE, dH, dI int32
	var h1, h2, qF, qG, h3, qH, h4, qI, bi, qJ, h5, qK, qL, qM, qN, h6 int32
	var qO, qP, qQ, qR, bR, bS, bT, dJ, qS, h7, dK, h8, dL, h9, qT, dM int32
	var qU, qV, qW, dN, ia, qX, qY, qZ, H, bU, bj, q0, ib, ic, dO, id int32
	var q1, r, q2, ie, q3, q4, ig, q5, q6, q7, ih, q8, q9, ii, ra, ij int32
	var rb, rc, aM, rd, x, re, I, J int32
	var bk, bV, rf, rg, rh, ri, bW, rj, rk, rl, rm, bX, rn, ro, rp, rq int64
	var bY, rr, rs, rt, ru, bZ, rv, rw, rx, ry, b0, rz, rA, rB, rC, Z int64
	_, _, _ = jv, pf, pr
	b1 = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if dP == -1 {
		goto W
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ik < dP {
		goto W
	}
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8594129, 8647952)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	aM = c
o:
	I = -1
	J = aM
j:
	m.G0 = J - -64
	m.StepsLeft = b
	return I
d:
	re = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = re
	I = x
	J = c
	goto j
aQ:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8594129, 8921999)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	I = gl
	J = c
	goto j
W:
	im = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if im != 0 {
		goto aR
	}
aS:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if 0 < ew {
		goto aT
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cC = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(fk)+16))
	if a3 == 0 {
		goto aU
	}
	if cC == 0 {
		goto aV
	}
	ls = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	lt = Fn5061(m, cD, ls)
	a = m.M
	b = m.StepsLeft
	if lt != 0 {
		goto aW
	}
aX:
	lv = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	m.StepsLeft = b - 1
	lw = Fn5155(m, lv)
	a = m.M
	b = m.StepsLeft
	if lw < 2 {
		goto aY
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	if cD != 0 {
		goto aZ
	}
	fm = 8932199
a0:
	m.StepsLeft = b - 1
	fn = Fn5148(m, lx, fm)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		cE = 0
		goto X
	}
	ly = *(*int32)(unsafe.Add(a, uint32(fn)+52))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+40))
	m.StepsLeft = b - 1
	lA = Fn5148(m, lz, cC)
	a = m.M
	b = m.StepsLeft
	cE = lA
X:
	av = cE
F:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(fo)+44)) = av
	if av != 0 {
		a4 = av
		cG = fo
		goto Y
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fp
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, fp)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fq = Fn5072(m, lC, 8432242)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fq
	m.StepsLeft = b - 1
	fr = Fn5072(m, fq, 8987272)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fr
	cF = 1845
	aw = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, cF, aw, aw, fr, aw, aw, aw, aw)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fs == 0 {
		x = cF
		goto d
	}
	lG = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[lG].(func(*base.Module, int32))(m, fs)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH == 0 {
		x = cF
		goto d
	}
a:
	m.StepsLeft = b
	return 0
aR:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if b2 <= 0 {
		goto Z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	b3 = dQ
	dR = b2
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b3)))
	in = *(*int32)(unsafe.Add(a, uint32(dS)+48))
	if in == 3 {
		aa = dS
		goto aa
	}
	dT = dR - 1
	if dT != 0 {
		b3 = b3 + 4
		dR = dT
		goto a1
	}
	dU = b2
	b4 = dQ
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b4)))
	io = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	if io == 4 {
		aa = dV
		goto aa
	}
	dW = dU - 1
	if dW != 0 {
		dU = dW
		b4 = b4 + 4
		goto a2
	}
Z:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+48))
	m.StepsLeft = b - 1
	Fn5151(m, jL, 2989, l0)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto aS
aa:
	ip = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	b5 = ip
	aN = b1
	dX = b1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if iq != 3 {
		goto a4
	}
	ab = b5
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	dZ = dY - 9
	d0 = 0
	if base.B2i32(23 < uint32(dZ))|base.B2i32(int32(1)<<(uint(dZ)%32)&8388627 == d0) == d0 {
		goto a6
	}
	ac = 0
	d1 = dY
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d1 & 255 {
	case 0, 9, 10, 13, 32:
		goto a8
	default:
	}
	d2 = 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ab+d2))))
	ac = ac + d2
	d1 = ir
	goto a7
a9:
	if ai == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	I = ai
	J = c
	goto j
p:
	goto a9
ab:
	ad = d3
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	d5 = d4 - 9
	if int32(1)<<(uint(d5)%32)&8388627 != 0 {
		goto bb
	}
	d6 = 0
bc:
	if d6 != 0 {
		goto bd
	}
	ae = 0
	d7 = d4
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d7 & 255 {
	case 0, 9, 10, 13, 32:
		goto bf
	default:
	}
	d8 = 1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ae+d8))))
	ae = ae + d8
	d7 = iw
	goto be
a4:
	d3 = b5
	b6 = dX
	goto ab
a6:
	ab = ab + 1
	goto a5
a8:
	if ac == 0 {
		ai = aN
		goto p
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	it = *(*int32)(unsafe.Add(a, uint32(is)+60))
	m.StepsLeft = b - 1
	iu = Fn5542(m, it, ab, ac)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	d3 = ac + ab
	b6 = iu
	goto ab
ac:
	ev = ad + ae
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if jJ != 0 {
		b5 = ev
		aN = ch
		dX = b6
		goto a3
	}
	ai = ch
	goto p
bg:
	ch = 0
	goto ac
bb:
	d6 = base.B2i32(uint32(d5) <= 23)
	goto bc
bd:
	ad = ad + 1
	goto ba
t:
	goto bg
bf:
	if ae == 0 {
		goto bh
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+60))
	m.StepsLeft = b - 1
	af = Fn5542(m, iG, ad, ae)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if l0 == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ed == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		goto bi
	}
	iR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if iR == 0 {
		goto bj
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if Q == 0 {
		goto bk
	}
	if af == 0 {
		goto bl
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)+80))
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	m.StepsLeft = b - 1
	ca = Fn5493(m, i2, Q)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if ca == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	i8 = Fn5206(m, af, ca)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ja].(func(*base.Module, int32))(m, ca)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	cb = ej
	aR = i8
ad:
	if aR == 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	jf = Fn5542(m, cb, aR, -1)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[jh].(func(*base.Module, int32))(m, aR)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	ag = jf
u:
	bm = 0
	m.StepsLeft = b - 1
	ek = Fn5871(m, g, 1, ag, bm, bm, bm, Q, bm, b6, h+-52)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ek == 0 {
		goto bo
	}
	cf = ek
bp:
	if cf == -1 {
		goto k
	}
	ch = cf
	goto ac
bh:
	ix = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if ix != 3 {
		ai = aN
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, d9)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ea = Fn5072(m, iz, 8813709)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ea
	m.StepsLeft = b - 1
	eb = Fn5072(m, ea, 8987272)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eb
	aO = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 1, 1879, d9, aO, eb, aO, aO, aO, aO)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ec == 0 {
		ai = aN
		goto p
	}
	iD = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[iD].(func(*base.Module, int32))(m, ec)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	ai = aN
	goto p
k:
	m.StepsLeft = b - 1
	jA = Fn5058(m, 8951758)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jC = Fn5072(m, jA, 8769346)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cg = Fn5072(m, jC, 8987272)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	et = -1
	jF = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch jF - 1 {
	case 0:
		goto bq
	case 1:
		eu = 1818
		goto ae
	default:
	}
br:
	if cg == 0 {
		I = et
		J = c
		goto j
	}
	jH = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[jH].(func(*base.Module, int32))(m, cg)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	I = et
	J = c
	goto j
bi:
	m.StepsLeft = b - 1
	iI = Fn5058(m, 8951758)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iK = Fn5072(m, iI, 8680422)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b7 = Fn5072(m, iK, 8987272)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch iN - 1 {
	case 0:
		goto bs
	case 1:
		ee = 1818
		goto af
	default:
	}
bt:
	if b7 == 0 {
		goto k
	}
	iP = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[iP].(func(*base.Module, int32))(m, b7)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto k
af:
	aP = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, ee, aP, aP, b7, 8570666, aP, aP, aP)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bt
bs:
	ee = 3069
	goto af
bj:
	m.StepsLeft = b - 1
	iS = Fn5058(m, 8951758)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iU = Fn5072(m, iS, 8518534)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b8 = Fn5072(m, iU, 8987272)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(g)))
	switch iX - 1 {
	case 0:
		goto bu
	case 1:
		ef = 1818
		goto ag
	default:
	}
bv:
	if b8 == 0 {
		goto k
	}
	iZ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[iZ].(func(*base.Module, int32))(m, b8)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto k
ag:
	aQ = 0
	m.StepsLeft = b - 1
	Fn5859(m, g, 2, ef, aQ, aQ, b8, 8570666, aQ, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto bv
bu:
	ef = 3069
	goto ag
bw:
	jc = *(*int32)(unsafe.Add(a, uint32(g)+80))
	m.StepsLeft = b - 1
	jd = Fn5206(m, af, bl)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	cb = jc
	aR = jd
	goto ad
bk:
	b9 = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eg == b9 {
		bl = b9
		goto ah
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+36))
	if ei == eh {
		bl = eh
		goto ah
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	bl = i1
ah:
	if af == 0 {
		ag = b9
		goto u
	}
	if bl != 0 {
		goto bw
	}
	ag = af
	goto u
bl:
	ag = 0
	goto u
bm:
	i4 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	m.StepsLeft = b - 1
	i6 = Fn5206(m, af, i5)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	cb = ej
	aR = i6
	goto ad
bn:
	ag = 0
	goto u
bx:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	goto k
bo:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah == 0 {
		goto by
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	jr = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	if jr == 0 {
		goto bz
	}
bA:
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if ep == 0 {
		goto t
	}
	js = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if js != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ep
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	eq = Fn5872(m, g, ed, ah)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	switch eq + 1 {
	case 0:
		goto bx
	case 1:
		goto bB
	default:
	}
	es = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if es != 0 {
		cd = es
		ce = eq
		goto ai
	}
bC:
	m.StepsLeft = b - 1
	jv = Fn5873(m, g, ah)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cc == 0 {
		goto aj
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if jx != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cc
aj:
	jy = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cd = jy
	ce = cc
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = jz + cd
	cf = ce
	goto bp
by:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, Q)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	el = Fn5072(m, jl, 8736064)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = el
	m.StepsLeft = b - 1
	em = Fn5072(m, el, 8987272)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = em
	bn = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 1, 1879, Q, bn, em, ag, bn, bn, bn)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if en == 0 {
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[jp].(func(*base.Module, int32))(m, en)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto t
bz:
	*(*int32)(unsafe.Add(a, uint32(eo)+16)) = ah
	goto bA
bB:
	er = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if er == 0 {
		goto bC
	}
	ju = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cd = er
	ce = ju
	goto ai
ae:
	aS = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, eu, aS, aS, cg, 8813548, aS, aS, aS)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto br
bq:
	eu = 3069
	goto ae
v:
	cX = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if cX == 0 {
		goto bD
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+50)))
	if nu&16 != 0 {
		goto bE
	}
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if nD != 0 {
		goto bF
	}
	bz = cX
bG:
	nH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if nH != 5 {
		goto bH
	}
bI:
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if nJ != 0 {
		goto ak
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bz)+116))
	if nK != 0 {
		goto ak
	}
	H = l0
	bU = 0
	bj = c
G:
	q0 = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if q0 != 0 {
		goto bJ
	}
bK:
	if bU == 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn5856(m, H, 8594129, 8570336)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	aM = bj
	goto o
Y:
	lI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if lI != 2 {
		L = a4
		goto al
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if lJ != 1 {
		goto bM
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = l9
	I = 0
	J = c
	goto j
aT:
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	y = *(*int32)(unsafe.Add(a, uint32(jN+ew<<2-4)))
	ci = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if ci&32 != 0 {
		goto bN
	}
	cj = ci
bO:
	if cj&4 != 0 {
		goto bP
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+28))
	jW = *(*int32)(unsafe.Add(a, uint32(bo)+88))
	if jW == 45 {
		goto bQ
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bo)+52))
	switch ka - 1 {
	case 0:
		goto bR
	case 1, 2:
		goto bS
	case 3, 5:
		goto bT
	default:
	}
q:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if lo == lp {
		goto bU
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fj = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	if fj != 0 {
		a4 = fj
		cG = bw
		goto Y
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	if lq != 0 {
		N = bw
		goto v
	}
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8594129, 8450812)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	aM = c
	goto o
bN:
	ex = ci & -33
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = ex
	cj = ex
	goto bO
am:
	m.StepsLeft = b - 1
	ll = Fn6019(m, 45)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(ln)+28)) = ll
	goto q
H:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8594129, 8918714)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	aM = c
	goto o
an:
	if 0 <= cB {
		x = cB
		goto d
	}
	goto H
w:
	li = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = li | 512
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = bv
	lj = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = lj | 256
	if a2 == 0 {
		goto q
	}
	cB = a2
	goto an
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ey
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, ey)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ez = Fn5072(m, jP, 8928441)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ez
	m.StepsLeft = b - 1
	eA = Fn5072(m, ez, 8987272)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eA
	eB = 1848
	aj = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, eB, aj, aj, eA, aj, aj, aj, aj)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eC != 0 {
		goto bV
	}
bW:
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eE = *(*int32)(unsafe.Add(a, uint32(jV+eD<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eE
	a1 = eE
	bv = eD
	a2 = eB
	goto w
bV:
	jT = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[jT].(func(*base.Module, int32))(m, eC)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto bW
bQ:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	if aT == 0 {
		goto bX
	}
	if ck == 0 {
		goto bY
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	jY = Fn5061(m, cl, jX)
	a = m.M
	b = m.StepsLeft
	if jY != 0 {
		goto bZ
	}
b0:
	j0 = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	m.StepsLeft = b - 1
	j1 = Fn5155(m, j0)
	a = m.M
	b = m.StepsLeft
	if j1 < 2 {
		goto b1
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if cl != 0 {
		goto b2
	}
	eH = 8932199
b3:
	m.StepsLeft = b - 1
	eI = Fn5148(m, j2, eH)
	a = m.M
	b = m.StepsLeft
	if eI == 0 {
		cm = 0
		goto ao
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(eI)+52))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+40))
	m.StepsLeft = b - 1
	j5 = Fn5148(m, j4, ck)
	a = m.M
	b = m.StepsLeft
	cm = j5
ao:
	aU = cm
I:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(eJ)+44)) = aU
	if aU != 0 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if eK <= 0 {
		goto am
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cn = j6
	eL = eK
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cn)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eM)+48))
	if j7 != 1 {
		goto b5
	}
	m.StepsLeft = b - 1
	eO = Fn6003(m, l0, eM, eJ+28, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	switch eO + 1 {
	case 0:
		goto b6
	case 1:
		goto q
	default:
		cB = eO
		goto an
	}
bX:
	aU = 0
	goto I
bY:
	aU = 0
	goto I
bZ:
	jZ = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	m.StepsLeft = b - 1
	eG = Fn5148(m, jZ, ck)
	a = m.M
	b = m.StepsLeft
	if eG != 0 {
		cm = eG
		goto ao
	}
	goto b0
b1:
	aU = 0
	goto I
b2:
	eH = cl
	goto b3
b5:
	eN = eL - 1
	if eN != 0 {
		cn = cn + 4
		eL = eN
		goto b4
	}
	goto am
b6:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8594151, 8927804)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto H
b7:
	if 0 <= km {
		goto q
	}
	an = h + -48
	if B != 0 {
		goto b8
	}
b9:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn6005(m, l0, 8727869, lc, ld, an)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	a1 = lg
	bv = lh
	a2 = lf
	goto w
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	kq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if kq == 5 {
		goto ca
	}
	am = 0
	m.StepsLeft = b - 1
	Fn5858(m, l0, 1828, am, am, 8675789, am, am, am, am)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
ap:
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e3 = *(*int32)(unsafe.Add(a, uint32(kz+e2<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e3
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a1 = e3
	bv = e2
	a2 = kA
	goto w
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	eW = *(*int32)(unsafe.Add(a, uint32(bo)+108))
	if eW == 0 {
		bp = 8601707
		goto J
	}
	if cj&256 != 0 {
		bp = 8718088
		goto J
	}
	eX = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if eX == 0 {
		goto cb
	}
	B = eX
cc:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	kk = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	m.StepsLeft = b - 1
	km = Fn5090(m, B, kk, kl, cp)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ko != 1818 {
		goto b7
	}
	bp = 8923245
J:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8594151, bp)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto H
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eP
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, eP)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	eQ = Fn5072(m, kc, 8390507)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eQ
	m.StepsLeft = b - 1
	eR = Fn5072(m, eQ, 8987272)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eR
	eS = 1841
	ak = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, eS, ak, ak, eR, ak, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eT != 0 {
		goto cd
	}
ce:
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eV = *(*int32)(unsafe.Add(a, uint32(ki+eU<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eV
	a1 = eV
	bv = eU
	a2 = eS
	goto w
cd:
	kg = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[kg].(func(*base.Module, int32))(m, eT)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto ce
cb:
	m.StepsLeft = b - 1
	co = Fn5084(m, eW, 2990, l0)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if co == 0 {
		bp = 8418271
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = co
	B = co
	goto cc
ca:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eY
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, eY)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	eZ = Fn5072(m, ks, 8560960)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eZ
	m.StepsLeft = b - 1
	e0 = Fn5072(m, eZ, 8987272)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e0
	al = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, 1842, al, al, e0, al, al, al, al)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e1 == 0 {
		goto ap
	}
	kw = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[kw].(func(*base.Module, int32))(m, e1)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	goto ap
b8:
	R = h + -56
	ao = h + -60
	bq = h + -52
	aV = 0
	if base.B2i32(B == aV)|base.B2i32(R == aV)|(base.B2i32(ao == aV)|base.B2i32(an == aV)) != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S <= 0 {
		goto e
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	*(*int32)(unsafe.Add(a, uint32(ao))) = cq
	i = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if i == cq {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ap == 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if br != -1 {
		goto cf
	}
e:
	goto b9
ar:
	if base.B2i32(T <= 0)|base.B2i32(S <= U) != 0 {
		goto e
	}
	aY = T
	au = U
	cz = 1
	bu = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = aY + 1
	cA = *(*int32)(unsafe.Add(a, uint32(ap+4+(bu+br<<2*fh))))
	if cA <= 0 {
		aZ = aY
		a0 = au
		goto K
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if k6 < cA {
		aZ = aY
		a0 = au
		goto K
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(ap+(cA-1)*fh<<2)))
	if k7 != 4 {
		aZ = aY
		a0 = au
		goto K
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = k8 + fi
	k9 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	la = *(*int32)(unsafe.Add(a, uint32(k9+bu)))
	*(*int32)(unsafe.Add(a, uint32(an+au<<2))) = la
	lb = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aZ = lb
	a0 = au + fi
K:
	if aZ <= cz {
		goto e
	}
	if a0 < S {
		aY = aZ
		au = a0
		cz = cz + 1
		bu = bu + 4
		goto cg
	}
	goto e
aq:
	if bq != 0 {
		goto ch
	}
ci:
	ar = *(*int32)(unsafe.Add(a, uint32(B)+76))
	if ar == 0 {
		goto e
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if kL <= 0 {
		goto e
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	as = kM
	w = 0
	ct = 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if e8 < 0 {
		t = w
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(as)))
	if aX == 0 {
		t = w
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if cu == 0 {
		t = w
		goto l
	}
	kN = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if kN&-2 == 1193046 {
		t = w
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if 0 <= cv {
		goto ck
	}
	if i == 0 {
		t = w
		goto l
	}
	kS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(kS+e8<<2)))
	if fa == 0 {
		t = w
		goto l
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fa)))
	if kT == 4 {
		t = w
		goto l
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if kU == 0 {
		cw = cu
		goto as
	}
cl:
	kV = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	cw = kV
as:
	*(*int32)(unsafe.Add(a, uint32(an+w<<2))) = cw
	kW = *(*int32)(unsafe.Add(a, uint32(R)))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = kW + fb
	t = w + fb
l:
	cx = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if ct < cx {
		goto cm
	}
cn:
	if base.B2i32(cx <= 0)|base.B2i32(S <= t) != 0 {
		goto e
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	at = kX
	K = cx
	cy = 1
	z = t
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if fc < 0 {
		C = K
		D = z
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	if bt == 0 {
		C = K
		D = z
		goto m
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if fd == 0 {
		C = K
		D = z
		goto m
	}
	kY = *(*int32)(unsafe.Add(a, uint32(at+12)))
	if kY&-2 == 1193046 {
		C = K
		D = z
		goto m
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if 0 <= kZ {
		C = K
		D = z
		goto m
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(k0+fc<<2)))
	if fe == 0 {
		C = K
		D = z
		goto m
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if k1 != 4 {
		C = K
		D = z
		goto m
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	if k2 != 0 {
		goto cp
	}
	ff = fd
cq:
	k4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = k4 + fg
	*(*int32)(unsafe.Add(a, uint32(an+z<<2))) = ff
	k5 = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	C = k5
	D = z + fg
m:
	if C <= cy {
		goto e
	}
	if D < S {
		at = at + 20
		K = C
		cy = cy + 1
		z = D
		goto co
	}
	goto e
cf:
	if bq != 0 {
		goto cr
	}
cs:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if e5 <= 0 {
		goto e
	}
	aW = e5
	aq = 0
	cr = 1
	bs = aV
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = aW + 1
	cs = *(*int32)(unsafe.Add(a, uint32(ap+4+(bs+br<<2*e6))))
	if cs <= 0 {
		T = aW
		U = aq
		goto L
	}
	kD = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if kD < cs {
		T = aW
		U = aq
		goto L
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ap+(cs-1)*e6<<2)))
	if kE == 4 {
		T = aW
		U = aq
		goto L
	}
	kF = *(*int32)(unsafe.Add(a, uint32(R)))
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = kF + e7
	kG = *(*int32)(unsafe.Add(a, uint32(i)+52))
	kH = *(*int32)(unsafe.Add(a, uint32(kG+bs)))
	*(*int32)(unsafe.Add(a, uint32(an+aq<<2))) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(i)+48))
	T = kI
	U = aq + e7
L:
	if T <= cr {
		goto ar
	}
	if U < S {
		aW = T
		aq = U
		cr = cr + 1
		bs = bs + 4
		goto ct
	}
	goto ar
cr:
	kB = *(*int32)(unsafe.Add(a, uint32(i)+48))
	e4 = 2
	kC = *(*int32)(unsafe.Add(a, uint32(ap+(kB+1)*br<<(uint(e4)%32))))
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.B2i32(kC == e4)
	goto cs
ch:
	kJ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.B2i32(kK == 2)
	goto ci
ck:
	if i == 0 {
		goto at
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if e9 == 0 {
		goto at
	}
	kO = *(*int32)(unsafe.Add(a, uint32(B+84)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO+cv<<2)))
	kQ = *(*int32)(unsafe.Add(a, uint32(e9+cv<<3)+4))
	if kQ <= kP {
		t = w
		goto l
	}
at:
	kR = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if kR != 0 {
		goto cl
	}
	cw = cu
	goto as
cm:
	if t < S {
		as = as + 20
		w = t
		ct = ct + 1
		goto cj
	}
	goto cn
cp:
	k3 = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	ff = k3
	goto cq
bU:
	I = 0
	J = c
	goto j
aU:
	av = 0
	goto F
aV:
	av = 0
	goto F
aW:
	lu = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	m.StepsLeft = b - 1
	fl = Fn5148(m, lu, cC)
	a = m.M
	b = m.StepsLeft
	if fl != 0 {
		cE = fl
		goto X
	}
	goto aX
aY:
	av = 0
	goto F
aZ:
	fm = cD
	goto a0
al:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	if me&16 != 0 {
		goto cu
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if a7 == 0 {
		goto cv
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fP <= 0 {
		a8 = a7
		goto x
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cP = mu
	fQ = fP
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(cP)))
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+48))
	if mv != 2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bx
	m.StepsLeft = b - 1
	mw = Fn6019(m, 15)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	fS = bx + 24
	fT = 0
	m.StepsLeft = b - 1
	fU = Fn5857(m, l0, 0, mw, my, fS, 1, fT, fT)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	mC = *(*int32)(unsafe.Add(a, uint32(mA+mB<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = mC
	if fU < 0 {
		goto cy
	}
	if fU != 0 {
		goto r
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	if mE&1 == 0 {
		goto cz
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(fS)))
	if cR == cQ {
		cS = cQ
		goto au
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cR)))
	if mG != 15 {
		cS = cQ
		goto au
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	cS = mH
au:
	if cS == 0 {
		goto r
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	if mI&8 == 0 {
		goto av
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(L)+76))
	if mJ == 0 {
		goto av
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn5858(m, l0, 1849, aB, aB, 8448024, aB, aB, aB, aB)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
r:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fW <= 0 {
		a8 = a7
		goto x
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cT = mM
	fX = fW
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cT)))
	mN = *(*int32)(unsafe.Add(a, uint32(fY)+48))
	if mN != 1 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	mO = Fn6003(m, l0, fY, h+-48, L)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if mO == -1 {
		goto cC
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f0 == 0 {
		a8 = a7
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	mQ = *(*int32)(unsafe.Add(a, uint32(f1)+32))
	*(*int32)(unsafe.Add(a, uint32(f1)+32)) = mQ | 8
	a8 = f0
x:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f3 = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if f3 != 0 {
		goto cD
	}
	cV = f2
cE:
	*(*int32)(unsafe.Add(a, uint32(cV)+28)) = a8
	N = cV
	goto v
M:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fG = *(*int32)(unsafe.Add(a, uint32(cM)+44))
	md = *(*int32)(unsafe.Add(a, uint32(fG)))
	if md == 14 {
		L = fG
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+44)) = 0
	N = cM
	goto v
aw:
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(mc+fF))) = fE
	goto M
ax:
	m.StepsLeft = b - 1
	ma = Fn6019(m, 45)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	fE = ma
	fF = 28
	goto aw
bM:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	if a5 == 0 {
		goto cF
	}
	if cH == 0 {
		goto cG
	}
	lK = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.StepsLeft = b - 1
	lL = Fn5061(m, cI, lK)
	a = m.M
	b = m.StepsLeft
	if lL != 0 {
		goto cH
	}
cI:
	lN = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	m.StepsLeft = b - 1
	lO = Fn5155(m, lN)
	a = m.M
	b = m.StepsLeft
	if lO < 2 {
		goto cJ
	}
	lP = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	if cI != 0 {
		goto cK
	}
	fu = 8932199
cL:
	m.StepsLeft = b - 1
	fv = Fn5148(m, lP, fu)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		cJ = 0
		goto ay
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fv)+52))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+40))
	m.StepsLeft = b - 1
	lS = Fn5148(m, lR, cH)
	a = m.M
	b = m.StepsLeft
	cJ = lS
ay:
	a6 = cJ
N:
	if a6 != 0 {
		fE = a6
		fF = 44
		goto aw
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if lT == 3 {
		goto cM
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fA <= 0 {
		goto ax
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cL = l2
	fB = fA
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cL)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fC)+48))
	if l3 != 1 {
		goto cO
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	l5 = Fn6003(m, l0, fC, l4+28, 0)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 != -1 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8709036, 8927804)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
cP:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8594129, 8922134)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	aM = c
	goto o
cF:
	a6 = 0
	goto N
cG:
	a6 = 0
	goto N
cH:
	lM = *(*int32)(unsafe.Add(a, uint32(a5)+40))
	m.StepsLeft = b - 1
	ft = Fn5148(m, lM, cH)
	a = m.M
	b = m.StepsLeft
	if ft != 0 {
		cJ = ft
		goto ay
	}
	goto cI
cJ:
	a6 = 0
	goto N
cK:
	fu = cI
	goto cL
cM:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fw
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, fw)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fx = Fn5072(m, lV, 8708862)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fx
	m.StepsLeft = b - 1
	fy = Fn5072(m, fx, 8987272)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fy
	ax = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, 1845, ax, ax, fy, ax, ax, ax, ax)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fz != 0 {
		goto cQ
	}
cR:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cK == 0 {
		goto M
	}
	if cK < 0 {
		goto cP
	}
	x = cK
	goto d
cQ:
	lZ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[lZ].(func(*base.Module, int32))(m, fz)
	a = m.M
	b = m.StepsLeft
	l1 = m.ExcPending
	if l1 != 0 {
		goto a
	}
	goto cR
cO:
	fD = fB - 1
	if fD != 0 {
		cL = cL + 4
		fB = fD
		goto cN
	}
	goto ax
h:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8594129, 8921433)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	aM = c
	goto o
cS:
	m.StepsLeft = b - 1
	nc = Fn5058(m, 8951758)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ne = Fn5072(m, nc, 8391044)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cW = Fn5072(m, ne, 8987272)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch nh - 1 {
	case 0:
		goto cT
	case 1:
		gb = 1818
		goto az
	default:
	}
cU:
	if cW == 0 {
		goto h
	}
	nj = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[nj].(func(*base.Module, int32))(m, cW)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto h
cV:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8477123, 8561796)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	goto h
cW:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8477123, 8561796)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto h
cC:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8602322, 8928035)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto h
cX:
	if 0 <= cN {
		x = cN
		goto d
	}
	goto h
cu:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fH
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, fH)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fI = Fn5072(m, mg, 8457222)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fI
	m.StepsLeft = b - 1
	fJ = Fn5072(m, fI, 8987272)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fJ
	ay = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, 1846, ay, ay, fJ, ay, ay, ay, ay)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fK != 0 {
		goto cY
	}
cZ:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cN != 0 {
		goto cX
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	N = mm
	goto v
cY:
	mk = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[mk].(func(*base.Module, int32))(m, fK)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto cZ
cv:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fL
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, fL)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fM = Fn5072(m, mo, 8436785)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fM
	m.StepsLeft = b - 1
	fN = Fn5072(m, fM, 8987272)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fN
	cO = 1875
	az = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, cO, az, az, fN, az, az, az, az)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fO == 0 {
		x = cO
		goto d
	}
	ms = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ms].(func(*base.Module, int32))(m, fO)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	x = cO
	goto d
cx:
	fR = fQ - 1
	if fR != 0 {
		cP = cP + 4
		fQ = fR
		goto cw
	}
	goto r
cy:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8602322, 8927873)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto h
cz:
	aA = 0
	m.StepsLeft = b - 1
	Fn5858(m, l0, 1847, aA, aA, 8928238, aA, aA, aA, aA)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto r
av:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	mL = *(*int32)(unsafe.Add(a, uint32(fV)+32))
	*(*int32)(unsafe.Add(a, uint32(fV)+32)) = mL | 4
	goto r
cB:
	fZ = fX - 1
	if fZ != 0 {
		cT = cT + 4
		fX = fZ
		goto cA
	}
	a8 = a7
	goto x
cD:
	mR = *(*int32)(unsafe.Add(a, uint32(f2)+56))
	if mR != 0 {
		goto cS
	}
	f4 = l0 + 112
	aC = f3
	cU = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if mS != 24 {
		goto O
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	f5 = *(*int32)(unsafe.Add(a, uint32(mT)+4))
	if f5 == 0 {
		goto O
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(mU)+76)) = 1
	f6 = f4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if a9 == 0 {
		goto cW
	}
	mV = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if mV != f5 {
		f6 = a9
		goto c1
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if base.B2i32(f7 != -1)&base.B2i32(f7 <= f8) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = f8
O:
	f9 = f4
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f9)))
	if ba == 0 {
		goto cV
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if mW != aC {
		f9 = ba
		goto c2
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if by != 0 {
		goto c3
	}
	mY = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	V = m.T0[mY].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if V == 0 {
		goto c4
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(V))) = bk
	E = V
c5:
	if cU == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = E
c7:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ba
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	m.StepsLeft = b - 1
	m6 = Fn6006(m, l0, E, m5, 1)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 == -1 {
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if ga != 0 {
		aC = ga
		cU = E
		goto c0
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cV = m8
	goto cE
c3:
	mX = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = mX
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = 0
	E = by
	goto c5
c4:
	m.StepsLeft = b - 1
	Fn5918(m, l0)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto h
c6:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(m1)+56)) = E
	goto c7
az:
	bb = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, gb, bb, bb, cW, 8477123, bb, bb, bb)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	goto cU
cT:
	gb = 3069
	goto az
bD:
	nm = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = nm | 1024
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gc
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, gc)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gd = Fn5072(m, no, 8436785)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gd
	m.StepsLeft = b - 1
	ge = Fn5072(m, gd, 8987272)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ge
	cY = 1875
	aD = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, cY, aD, aD, ge, aD, aD, aD, aD)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gf == 0 {
		x = cY
		goto d
	}
	ns = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ns].(func(*base.Module, int32))(m, gf)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	x = cY
	goto d
bE:
	nv = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = nv | 1024
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gg
	m.StepsLeft = b - 1
	Fn5868(m, h+-48, l0, gg)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gh = Fn5072(m, nx, 8457190)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gh
	m.StepsLeft = b - 1
	gi = Fn5072(m, gh, 8987272)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gi
	cZ = 1876
	aE = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, cZ, aE, aE, gi, aE, aE, aE, aE)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gj == 0 {
		x = cZ
		goto d
	}
	nB = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32))(m, gj)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	x = cZ
	goto d
bF:
	m.StepsLeft = b - 1
	nE = Fn6007(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(gk)+80)) = 1
	gl = -1
	if nE == gl {
		goto aQ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(gk)+28))
	bz = nG
	goto bG
c8:
	dJ = 0
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if qS == dJ {
		H = l0
		bU = dJ
		bj = c
		goto G
	}
	h7 = 0
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if dK != 0 {
		goto c9
	}
da:
	H = l0
	bU = dJ
	bj = c
	goto G
bH:
	nI = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	if nI != 45 {
		goto c8
	}
	goto bI
ak:
	nL = m.G0
	f = nL - 32
	m.G0 = f
	gm = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(nM)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+116))
	if aH == gm {
		bD = aF
		goto aA
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gn <= 0 {
		bD = aF
		goto aA
	}
	c0 = b1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nN = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(nN+c0<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if base.B2i32(aF <= 0) == 0 {
		goto dc
	}
dd:
	nV = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	switch nV - 1 {
	case 0:
		goto de
	case 1:
		goto df
	default:
	}
y:
	gv = c0 + 1
	if gv != gn {
		c0 = gv
		goto db
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bD = n5
aA:
	if bD == 0 {
		bR = l0
		bS = c
		bT = gm
		goto P
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	gw = 0
	if base.B2i32(n6 == gw)|base.B2i32(aF <= gw) != 0 {
		gT = bD
		goto aB
	}
	gx = 0
	c8 = gx
	j = gx
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	O = *(*int32)(unsafe.Add(a, uint32(n7+c8<<2)))
	n8 = *(*int32)(unsafe.Add(a, uint32(O)+44))
	if n8 != 1 {
		k = j
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if bE == 0 {
		k = j
		goto b
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	if n9 != 0 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	if gy != 0 {
		goto dh
	}
	if Y == 0 {
		k = j
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bE)+36))
	if gC == 0 {
		k = j
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	if dd == Y {
		goto di
	}
	if dd == 0 {
		goto dj
	}
	if Y == 0 {
		goto dk
	}
	de = dd
	df = Y
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if gD != ob {
		goto dm
	}
	gE = 1
	if gD != 0 {
		de = de + gE
		df = df + gE
		goto dl
	}
	bf = 1
z:
	if bf != 0 {
		k = j
		goto b
	}
aC:
	oc = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+24))
	if od == 1 {
		bH = j
		bI = 13
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if bg == 0 {
		goto dn
	}
	if dg == 0 {
		goto do
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	of = Fn5061(m, dh, oe)
	a = m.M
	b = m.StepsLeft
	if of != 0 {
		goto dp
	}
dq:
	oh = *(*int32)(unsafe.Add(a, uint32(bg)+48))
	m.StepsLeft = b - 1
	oi = Fn5155(m, oh)
	a = m.M
	b = m.StepsLeft
	if oi < 2 {
		goto dr
	}
	oj = *(*int32)(unsafe.Add(a, uint32(bg)+48))
	if dh != 0 {
		goto ds
	}
	gG = 8932199
dt:
	m.StepsLeft = b - 1
	gH = Fn5148(m, oj, gG)
	a = m.M
	b = m.StepsLeft
	if gH == 0 {
		di = 0
		goto aD
	}
	ok = *(*int32)(unsafe.Add(a, uint32(gH)+52))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+32))
	m.StepsLeft = b - 1
	om = Fn5148(m, ol, dg)
	a = m.M
	b = m.StepsLeft
	di = om
aD:
	aJ = di
R:
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = aJ
	if aJ != 0 {
		goto du
	}
	oq = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+24))
	if or == 2 {
		goto dv
	}
	gQ = 10
dw:
	bH = j
	bI = gQ
Q:
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = bI
	k = bH
b:
	gR = c8 + 1
	if gR != aF {
		c8 = gR
		j = k
		goto dg
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if gS != 0 {
		gT = gS
		goto aB
	}
	bR = l0
	bS = c
	bT = 0
P:
	m.G0 = f + 32
	H = bR
	bU = base.B2i32(bT == -1)
	bj = bS
	goto G
S:
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qR = *(*int32)(unsafe.Add(a, uint32(qP+qQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = qR
	bR = l0
	bS = c
	bT = 0
	goto P
dx:
	if hG <= 0 {
		goto S
	}
	hH = 0
	hI = hH
	dF = hH
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	P = *(*int32)(unsafe.Add(a, uint32(p1+dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if int32(1)<<(uint(dG)%32)&155652 != 0 {
		goto dz
	}
	hJ = 0
dA:
	if hJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = P
	switch dG - 1 {
	case 0:
		goto dB
	default:
	case 3:
		goto dC
	case 5:
		goto dD
	case 6:
		goto dE
	case 9:
		goto dF
	}
c:
	h6 = hI + 1
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if h6 < qO {
		hI = h6
		dF = dF + 4
		goto dy
	}
	goto S
T:
	bR = l0
	bS = c
	bT = -1
	goto P
dc:
	gp = aF
	c1 = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	W = *(*int32)(unsafe.Add(a, uint32(nO+c1)))
	nP = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if nP != 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if nQ != nR {
		goto U
	}
	if bA == bB {
		goto dH
	}
	if bA == 0 {
		goto dI
	}
	if bB == 0 {
		goto dJ
	}
	c2 = bA
	c3 = bB
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if gq != nS {
		goto dL
	}
	gr = 1
	if gq != 0 {
		c2 = c2 + gr
		c3 = c3 + gr
		goto dK
	}
	bc = 1
A:
	if bc == 0 {
		goto U
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if c4 == c5 {
		goto dM
	}
	if c4 == 0 {
		goto dN
	}
	if c5 == 0 {
		goto dO
	}
	c6 = c4
	c7 = c5
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if gs != nT {
		goto dQ
	}
	gt = 1
	if gs != 0 {
		c6 = c6 + gt
		c7 = c7 + gt
		goto dP
	}
	bd = 1
B:
	if bd != 0 {
		*(*int32)(unsafe.Add(a, uint32(W)+40)) = aI
		*(*int32)(unsafe.Add(a, uint32(W)+44)) = 2
		*(*int32)(unsafe.Add(a, uint32(W)+36)) = A
		nU = *(*int32)(unsafe.Add(a, uint32(A)+48))
		*(*int32)(unsafe.Add(a, uint32(W)+28)) = nU
		goto y
	}
U:
	gu = gp - 1
	if gu != 0 {
		gp = gu
		c1 = c1 + 4
		goto dG
	}
	goto dd
dH:
	bc = 1
	goto A
dI:
	bc = 0
	goto A
dJ:
	bc = 0
	goto A
dL:
	bc = 0
	goto A
dM:
	bd = 1
	goto B
dN:
	bd = 0
	goto B
dO:
	bd = 0
	goto B
dQ:
	bd = 0
	goto B
df:
	nY = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	if nY == 0 {
		goto dR
	}
dS:
	m.StepsLeft = b - 1
	X = Fn6002(m, l0)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if X == 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = A
	n2 = *(*int32)(unsafe.Add(a, uint32(A)+48))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(A)+56))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = n4
	goto y
de:
	m.StepsLeft = b - 1
	bC = Fn6002(m, l0)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if bC != 0 {
		*(*int32)(unsafe.Add(a, uint32(bC)+40)) = aI
		*(*int32)(unsafe.Add(a, uint32(bC)+44)) = 4
		*(*int32)(unsafe.Add(a, uint32(bC)+36)) = A
		goto y
	}
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8410079, 8920941)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto T
dR:
	nZ = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if nZ == 0 {
		goto y
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8410079, 8920941)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto T
aB:
	bJ = 0
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if os&1 == bJ {
		F = bJ
		goto V
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gU = *(*int32)(unsafe.Add(a, uint32(ot+ou<<2)))
	if gU == 0 {
		F = bJ
		goto V
	}
	dn = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	if dn == 0 {
		F = bJ
		goto V
	}
	ov = *(*int32)(unsafe.Add(a, uint32(dn)+32))
	if ov != 0 {
		goto dU
	}
	gV = 0
dV:
	F = gV
V:
	if gT <= 0 {
		goto S
	}
	do = 0
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	gW = 2
	d = *(*int32)(unsafe.Add(a, uint32(ow+do<<(uint(gW)%32))))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	switch gX - gW {
	case 0, 6:
		goto dX
	default:
	}
s:
	hF = do + 1
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if hF < hG {
		do = hF
		goto dW
	}
	goto dx
dh:
	c9 = gy
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == Y {
		goto dZ
	}
	if da == 0 {
		goto d0
	}
	if Y == 0 {
		goto d1
	}
	db = da
	dc = Y
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if gz != oa {
		goto d3
	}
	gA = 1
	if gz != 0 {
		db = db + gA
		dc = dc + gA
		goto d2
	}
	be = 1
C:
	if be != 0 {
		goto aC
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if gB != 0 {
		c9 = gB
		goto dY
	}
	k = j
	goto b
dZ:
	be = 1
	goto C
d0:
	be = 0
	goto C
d1:
	be = 0
	goto C
d3:
	be = 0
	goto C
di:
	bf = 1
	goto z
dj:
	bf = 0
	goto z
dk:
	bf = 0
	goto z
dm:
	bf = 0
	goto z
dn:
	aJ = 0
	goto R
do:
	aJ = 0
	goto R
dp:
	og = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	m.StepsLeft = b - 1
	gF = Fn5148(m, og, dg)
	a = m.M
	b = m.StepsLeft
	if gF != 0 {
		di = gF
		goto aD
	}
	goto dq
dr:
	aJ = 0
	goto R
ds:
	gG = dh
	goto dt
d4:
	bH = 1
	bI = 16
	goto Q
du:
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = 2
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = dj
	if dj == 0 {
		k = j
		goto b
	}
	bF = dj
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gI == 5 {
		k = j
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	if dk == 45 {
		k = j
		goto b
	}
	if gI == 1 {
		goto d6
	}
d7:
	gJ = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	if gJ != 0 {
		bF = gJ
		goto d5
	}
	k = j
	goto b
d8:
	if j != 0 {
		goto d9
	}
	if aH == 0 {
		goto ea
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gK <= 0 {
		k = 1
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(aH)))
	dl = 0
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = *(*int32)(unsafe.Add(a, uint32(on+dl<<2)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(op)+48))
	if gL == 0 {
		goto D
	}
	bG = gL
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gM == 5 {
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	if dm == 45 {
		goto D
	}
	if gM == 1 {
		goto ed
	}
ee:
	gN = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	if gN != 0 {
		bG = gN
		goto ec
	}
D:
	gO = 1
	gP = dl + gO
	if gP != gK {
		dl = gP
		goto eb
	}
	k = gO
	goto b
d6:
	if dk == 23 {
		goto d8
	}
	if dk == 46 {
		k = j
		goto b
	}
	goto d7
d9:
	bH = 1
	bI = 15
	goto Q
ea:
	k = 1
	goto b
ed:
	if dm == 23 {
		goto d4
	}
	if dm == 46 {
		goto D
	}
	goto ee
dv:
	gQ = 14
	goto dw
dU:
	gV = dn
	goto dV
i:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p0 = *(*int32)(unsafe.Add(a, uint32(pY+pZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p0
	goto T
ef:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8410079, 8921999)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	goto i
dX:
	ox = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ox == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if oy == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	gY = Fn6007(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	if gY == -1 {
		goto ef
	}
	oA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gZ = oA
	bK = gY
ei:
	if gZ == 8 {
		goto ej
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ho != 0 {
		goto ek
	}
el:
	hp = 1
	pw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(pw)+61)))
	if px&2 != 0 {
		dw = hp
		goto aE
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if hq != 0 {
		goto em
	}
en:
	dv = 0
	if bK == dv {
		goto eo
	}
	dw = dv
aE:
	pz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = pz | 16
	pA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hr = 1
	m.StepsLeft = b - 1
	pD = Fn5857(m, l0, pA, pB, pC, d+24, hr, hr, 0)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	hs = dw
	ht = pD
ep:
	switch ht + 1 {
	case 0:
		goto eq
	case 1:
		goto er
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 5
f:
	if bK == 0 {
		goto aF
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	pR = Fn6009(m, l0, pQ+1)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	if pR != -1 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8410079, 8921999)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	goto i
eg:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 6
	goto s
eh:
	gZ = gX
	bK = 0
	goto ei
aF:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if hy == 0 {
		goto s
	}
	dA = hy
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dA)+32))
	if hz == 0 {
		goto et
	}
	G = hz
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)+16))
	pU = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if dB == pU {
		goto ev
	}
ew:
	if dB == 0 {
		goto ex
	}
	hA = dB - 1
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = hA
	hB = hA
ey:
	dC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dC <= 0 {
		goto aG
	}
	pV = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bO = dC - 1
	dD = pV + dC<<3 - 4
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if pW <= hB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bO
	dE = 1
	if uint32(dE) < uint32(bO+dE) {
		bO = bO - dE
		dD = dD - 8
		goto ez
	}
aG:
	hC = *(*int32)(unsafe.Add(a, uint32(G)))
	if hC != 0 {
		G = hC
		goto eu
	}
	hD = 0
eA:
	if hD == -1 {
		goto s
	}
	hE = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if hE != 0 {
		dA = hE
		goto es
	}
	goto s
ej:
	if bK|F == 0 {
		goto aF
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+28))
	if g1 != 0 {
		goto eB
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oB = *(*int32)(unsafe.Add(a, uint32(g2)+44))
	g3 = oB
	g4 = g2 + 68
eC:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g3
	bL = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bL
	if bL == 0 {
		goto eD
	}
	g5 = 0
	if bL != 0 {
		goto eE
	}
eF:
	dq = 0
eG:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dq
	if dq == 0 {
		goto eH
	}
	if F == 0 {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o3 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if o3 == 1 {
		goto eI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+48))
	if dt&64 != 0 {
		goto aH
	}
	if dt&16777600 != 256 {
		v = 0
		goto E
	}
	if dt&33554432 != 0 {
		goto aI
	}
aH:
	m.StepsLeft = b - 1
	o4 = Fn6026(m, dr)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	v = o4
E:
	if v != 0 {
		goto eJ
	}
	du = dr
eK:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if hk == 0 {
		goto eL
	}
	m.StepsLeft = b - 1
	hl = Fn5502(m, F, hk)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if hl != 0 {
		goto eM
	}
	bN = 0
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	hm = f + 16
	m.StepsLeft = b - 1
	pf = Fn18554(m, hm, 13, 8756856, f)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ph = Fn5501(m, F, hm)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	if bN == 1000 {
		goto eO
	}
	if ph != 0 {
		bN = bN + 1
		goto eN
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	pn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	po = Fn5425(m, pm, pn, f+16)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	hn = po
eP:
	pq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	pr = Fn5446(m, F, hn, pq, du)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
eQ:
	if v == 0 {
		goto f
	}
	pt = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[pt].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto f
eB:
	g3 = g1
	g4 = g0 + 32
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8410079, 8722730)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	goto i
eE:
	e = bL
	bM = g5
	g6 = g5
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bh - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto eS
	case 2, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41:
		goto eT
	default:
	case 18, 24, 26, 44:
		goto n
	case 20, 27:
		goto eU
	case 42:
		goto eV
	case 43:
		goto eW
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	u = m.T0[oZ].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	if u == 0 {
		goto n
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = b0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	rz = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(u))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = rC
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	s = u
g:
	if bM != 0 {
		goto eX
	}
	dp = s
eY:
	hh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hh != 0 {
		e = hh
		bM = dp
		g6 = s
		goto eR
	}
	dq = dp
	goto eG
eZ:
	m.StepsLeft = b - 1
	Fn6023(m, bM)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto eF
n:
	goto eZ
eT:
	oV = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	q = m.T0[oV].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	rv = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(q))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ry
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hg == hf {
		s = q
		goto g
	}
	m.StepsLeft = b - 1
	oX = Fn5058(m, hg)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = oX
	s = q
	goto g
eW:
	oR = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	p = m.T0[oR].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	if p == 0 {
		goto n
	}
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = bY
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bY
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(p))) = 44
	rr = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(p))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ru
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if he == hd {
		s = p
		goto g
	}
	m.StepsLeft = b - 1
	oT = Fn5058(m, he)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = oT
	s = p
	goto g
eV:
	oN = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	o = m.T0[oN].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if o == 0 {
		goto n
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(o))) = 43
	rn = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(o))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = rq
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hc == hb {
		s = o
		goto g
	}
	m.StepsLeft = b - 1
	oP = Fn5058(m, hc)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = oP
	s = o
	goto g
eU:
	oH = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	l = m.T0[oH].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = bW
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bW
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	rj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = rm
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g9 != 0 {
		goto e0
	}
e1:
	ha = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ha == 0 {
		s = l
		goto g
	}
	m.StepsLeft = b - 1
	oL = Fn5058(m, ha)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = oL
	s = l
	goto g
eS:
	oD = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	n = m.T0[oD].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	rf = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ri
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g8 == g7 {
		s = n
		goto g
	}
	m.StepsLeft = b - 1
	oF = Fn5058(m, g8)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = oF
	s = n
	goto g
e0:
	m.StepsLeft = b - 1
	oJ = Fn5058(m, g9)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = oJ
	goto e1
eX:
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = s
	dp = bM
	goto eY
eH:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8410079, 8921879)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto i
aI:
	m.StepsLeft = b - 1
	o6 = Fn6025(m, dr)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	v = o6
	goto E
eI:
	hi = 0
	hj = *(*int32)(unsafe.Add(a, uint32(ds)+88))
	switch hj - 1 {
	case 0:
		v = hi
		goto E
	case 1:
		goto aI
	default:
	}
	if hj != 46 {
		goto aH
	}
	v = hi
	goto E
eJ:
	du = v
	goto eK
eL:
	o8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	o9 = Fn5444(m, F, o8, du)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if o9 != 0 {
		goto eQ
	}
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8410079, 8920887)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	pc = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[pc].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	goto i
eM:
	hn = hl
	goto eP
eO:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8410079, 8645825)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[pk].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto i
ek:
	m.StepsLeft = b - 1
	Fn6023(m, ho)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto el
er:
	if hs == 0 {
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dy == 0 {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dz == 0 {
		goto aJ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(dz)+28))
	if hu == 0 {
		goto aJ
	}
	hv = *(*int32)(unsafe.Add(a, uint32(dz)+32))
	if hv == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hu
	m.StepsLeft = b - 1
	pL = Fn5988(m, dy, hv)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if pL == 0 {
		goto aK
	}
	goto f
eq:
	m.StepsLeft = b - 1
	Fn5856(m, l0, 8410079, 8921908)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	goto i
eo:
	pF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dx = 0
	m.StepsLeft = b - 1
	pI = Fn5857(m, l0, pF, pG, pH, dx, 1, dx, dx)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	hs = dv
	ht = pI
	goto ep
em:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+17)))
	if py&2 != 0 {
		dw = hp
		goto aE
	}
	goto en
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	goto f
aJ:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+68))
	if hx == 0 {
		goto f
	}
	pN = *(*int32)(unsafe.Add(a, uint32(hw)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pN
	m.StepsLeft = b - 1
	pO = Fn5988(m, dy, hx)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if pO != 0 {
		goto f
	}
	goto aK
et:
	hD = -1
	goto eA
ev:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = -1
	goto ew
ex:
	hB = 0
	goto ey
dz:
	hJ = base.B2i32(uint32(dG) <= 17)
	goto dA
aL:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h2
	m.StepsLeft = b - 1
	Fn5868(m, f+16, l0, h2)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	qG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	h3 = Fn5072(m, qG, 8623762)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h3
	m.StepsLeft = b - 1
	h4 = Fn5072(m, h3, 8987272)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h4
	bi = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, 1868, bi, bi, h4, h1, bi, bi, bi)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h5 != 0 {
		goto e2
	}
e3:
	if dI == 0 {
		goto c
	}
	qM = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qM].(func(*base.Module, int32))(m, dI)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	goto c
aM:
	dI = dH
	h1 = dH
	goto aL
aN:
	m.StepsLeft = b - 1
	qD = Fn5072(m, h0, 8915154)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	dH = qD
	goto aM
dB:
	qz = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if qz != 0 {
		goto c
	}
	qA = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if qA == 0 {
		goto e4
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0, 1867, P)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	goto c
dF:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hW
	m.StepsLeft = b - 1
	Fn5868(m, f+16, l0, hW)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	qt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	hX = Fn5072(m, qt, 8708948)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hX
	m.StepsLeft = b - 1
	hY = Fn5072(m, hX, 8987272)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hY
	aL = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, 1878, aL, aL, hY, aL, aL, aL, aL)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hZ == 0 {
		goto c
	}
	qx = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qx].(func(*base.Module, int32))(m, hZ)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto c
dE:
	qj = *(*int32)(unsafe.Add(a, uint32(P)+52))
	qk = *(*int32)(unsafe.Add(a, uint32(P)+20))
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hS
	m.StepsLeft = b - 1
	Fn5868(m, f+16, l0, hS)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	qm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	hT = Fn5072(m, qm, 8925651)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hT
	m.StepsLeft = b - 1
	hU = Fn5072(m, hT, 8987272)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hU
	bQ = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, 1874, bQ, bQ, hU, qk, qj, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hV == 0 {
		goto c
	}
	qq = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qq].(func(*base.Module, int32))(m, hV)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	goto c
dD:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hO
	m.StepsLeft = b - 1
	Fn5868(m, f+16, l0, hO)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	hP = Fn5072(m, qd, 8436785)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hP
	m.StepsLeft = b - 1
	hQ = Fn5072(m, hP, 8987272)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hQ
	aK = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, 1862, aK, aK, hQ, aK, aK, aK, aK)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hR == 0 {
		goto c
	}
	qh = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qh].(func(*base.Module, int32))(m, hR)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	goto c
dC:
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p4 = *(*int32)(unsafe.Add(a, uint32(p2+p3<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p4
	hK = *(*int32)(unsafe.Add(a, uint32(P)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+56))
	if hL == 0 {
		goto e5
	}
	m.StepsLeft = b - 1
	p5 = Fn5058(m, 8389500)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p7 = Fn5072(m, p5, hL)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hN = Fn5072(m, p7, 8389331)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if bP == 0 {
		h0 = hN
		goto aN
	}
	m.StepsLeft = b - 1
	qa = Fn5072(m, hN, bP)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	dH = qa
	goto aM
e5:
	hM = 0
	if bP != 0 {
		dI = hM
		h1 = bP
		goto aL
	}
	h0 = hM
	goto aN
e4:
	m.StepsLeft = b - 1
	Fn6013(m, l0, 1866, P)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	goto c
e2:
	qK = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qK].(func(*base.Module, int32))(m, h5)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto e3
c9:
	if 0 < dK {
		goto e6
	}
e7:
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qZ = *(*int32)(unsafe.Add(a, uint32(qX+qY<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = qZ
	goto da
e6:
	h8 = dK
	dL = h7
	h9 = h7
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	dM = *(*int32)(unsafe.Add(a, uint32(qT+dL)))
	qU = *(*int32)(unsafe.Add(a, uint32(dM)+48))
	if qU == 0 {
		goto e9
	}
	dN = h8
fa:
	ia = h9 + 1
	if ia < dN {
		h8 = dN
		dL = dL + 4
		h9 = ia
		goto e8
	}
	goto e7
e9:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dM
	m.StepsLeft = b - 1
	Fn6013(m, l0, 1827, dM)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	dN = qW
	goto fa
bJ:
	ib = 0
	ic = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if ic != 0 {
		goto fb
	}
fc:
	goto bK
fb:
	if 0 < ic {
		goto fd
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(H)+168)) = 0
	goto fc
fd:
	dO = ib
	id = ib
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(H)+164))
	r = *(*int32)(unsafe.Add(a, uint32(q1+dO)))
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if q2&1 == 0 {
		goto aO
	}
	ie = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ie != 0 {
		goto fg
	}
fh:
	ig = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ig == 0 {
		goto aO
	}
	q5 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[q5].(func(*base.Module, int32))(m, ig)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
aO:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if q7&2 == 0 {
		goto aP
	}
	ih = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ih == 0 {
		goto aP
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[q8].(func(*base.Module, int32))(m, ih)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
aP:
	ii = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ii != 0 {
		goto fi
	}
fj:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(r))) = Z
	ij = id + 1
	rb = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if ij < rb {
		dO = dO + 4
		id = ij
		goto ff
	}
	goto fe
fg:
	q3 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[q3].(func(*base.Module, int32))(m, ie)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn6023(m, ii)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	goto fj
bL:
	I = 0
	J = bj
	goto j
}
func Fn7651(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, gO, nQ, nR, gP, nS, nT, nU, nV, gQ, nW, a4, nX, nY, nZ, gR int32
	var n0, n1, dK, gS, gT, n2, n3, n4, gU, gV, dL, dM, n5, n6, n7, dN int32
	var gW, n8, n9, oa, gX, gY, ob, gZ, W, a5, oc, od, oe, dO, of, og int32
	var oh, oi, oj, ok, g0, ol, om, g1, on, g2, dP, dQ, oo, op, oq, dR int32
	var g3, g4, or, os, ot, ou, ov, ow, ox, oy, oz, g5, oA, oB, g6, oC int32
	var g7, dS, dT, oD, oE, oF, dU, g8, g9, oG, oH, oI, ha, dV, dW, oJ int32
	var oK, oL, dX, hb, oM, oN, oO, A, oP, hc, B, O, oQ, o, q, hd int32
	var oR, he, oS, hf, hg, hh, hi, oT, hj, dY, dZ, d0, oU, hk, hl, oV int32
	var oW, hm, oX, hn, oY, cj, a6, ck, cl, ho, oZ, hp, hq, o0, o1, o2 int32
	var o3, hr, o4, by, p, cm, cn, o5, o6, o7, o8, o9, hs, pa, ht, hu int32
	var hv, hw, bz, pb, aB, C, t, hx, hy, pc, aC, co, d1, hz, hA, d2 int32
	var d3, pd, pe, pf, at, pg, ph, hB, pi, pj, pk, pl, pm, hC, pn, po int32
	var pp, pq, hD, pr, ps, cp, hE, cq, d4, hF, hG, pt, pu, d5, pv, hH int32
	var hI, pw, hJ, px, py, pz, pA, hK, pB, hL, pC, pD, bA, bB, pE, pF int32
	var pG, pH, cr, pI, pJ, pK, hM, pL, pM, pN, pO, pP, hN, pQ, pR, pS int32
	var pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, hO, d6, hP, p4, hQ int32
	var p5, hR, hS, X, ak, hT, cs, P, al, hU, p6, bC, p7, d7, d8, d9 int32
	var p8, p9, qa, a7, qb, qc, qd, qe, hV, qf, qg, qh, qi, ea, qj, hW int32
	var hX, hY, ct, qk, bD, cu, cv, ql, qm, hZ, h0, h1, qn, qo, qp, qq int32
	var aD, cw, h2, h3, qr, eb, ec, qs, qt, qu, cx, h4, qv, h5, h6, au int32
	var av, aE, Q, qw, cy, h7, qx, R, h8, qy, a8, h9, qz, ed, ia, ee int32
	var ib, ic, cz, cA, ef, qA, qB, qC, cB, id, bE, eg, eh, qD, qE, qF int32
	var aF, qG, qH, qI, qJ, qK, qL, qM, qN, ei, ie, ig, qO, ej, ih, cC int32
	var ek, ii, ij, qP, qQ, el, qR, ik, il, cD, em, qS, qT, qU, cE, cF int32
	var en, qV, qW, qX, qY, im, qZ, in, q0, q1, q2, q3, eo, bF, ep, q4 int32
	var q5, q6, eq, q7, q8, io, q9, ra, rb, ip, rc, rd, re, rf, am, rg int32
	var rh, iq, ri, cG, ir, is, it, iu, iv, iw, ix, iy, rj, c, S, Y int32
	var Z, aa, ab, g, ac, iz, rk, a9, rl, iA, rm, rn, cH, iB, an, f int32
	var er, bG, cI, es, et, ro, rp, rq, e, rr, rs, rt, iC, ru, rv, rw int32
	var rx, iD, ry, rz, rA, iE, rB, rC, ba, iF, rD, iG, cJ, rE, iH, rF int32
	var bH, bb, rG, rH, eu, ev, rI, rJ, rK, ew, iI, iJ, rL, rM, rN, ex int32
	var ey, rO, rP, rQ, ez, iK, iL, rR, rS, rT, rU, rV, eA, eB, rW, rX int32
	var rY, eC, iM, iN, rZ, r0, r1, eD, r2, r3, r4, ad, aG, eE, r5, r6 int32
	var r7, r8, iO, iP, eF, eG, r9, sa, sb, eH, iQ, iR, sc, sd, se, sf int32
	var eI, eJ, sg, sh, si, eK, iS, iT, sj, sk, sl, sm, sn, so, sp, iU int32
	var sq, sr, ss, st, iV, su, sv, sw, iW, iX, sx, sy, sz, sA, eL, iY int32
	var sB, sC, sD, sE, iZ, sF, sG, sH, i0, sI, i1, i2, i3, i4, i5, sJ int32
	var sK, sL, sM, sN, sO, i6, sP, i7, i8, i9, ja, jb, sQ, sR, sS, jc int32
	var sT, jd, je, jf, jg, sU, sV, jh, sW, sX, sY, eM, sZ, ji, jj, s0 int32
	var s1, s2, jk, jl, s3, s4, jm, jn, jo, jp, s5, eN, jq, s6, s7, s8 int32
	var s9, ta, jr, tb, tc, td, te, tf, js, tg, th, ti, tj, tk, jt, tl int32
	var ju, tm, tn, to, tp, tq, jv, tr, ts, tt, jw, tu, jx, jy, tv, tw int32
	var tx, ty, jz, tz, tA, tB, tC, tD, tE, tF, tG, eO, eP, tH, tI, tJ int32
	var eQ, jA, jB, tK, tL, tM, jC, jD, tN, tO, tP, tQ, jE, jF, jG, eR int32
	var jH, tR, tS, tT, tU, eS, jI, jJ, jK, jL, tV, cK, tW, tX, eT, w int32
	var eU, eV, tY, tZ, t0, ae, jM, t1, t2, eW, jN, jO, t3, t4, t5, eX int32
	var eY, t6, t7, t8, eZ, jP, jQ, t9, ua, ub, uc, e0, jR, jS, ud, ue int32
	var uf, ug, uh, jT, jU, ui, e1, e2, uj, uk, ul, e3, jV, jW, um, un int32
	var uo, jX, up, uq, ur, us, ut, uu, jY, uv, jZ, uw, ux, uy, j0, uz int32
	var e4, e5, e6, uA, uB, uC, e7, uD, uE, uF, j1, uG, uH, uI, uJ, e8 int32
	var j2, uK, e9, x, bc, bd, fa, aw, fb, uL, uM, uN, aH, j3, j4, fc int32
	var cL, T, uO, j5, j6, j7, cM, uP, j8, j9, ka, kb, uQ, kc, kd, ke int32
	var kf, D, uR, uS, uT, uU, kg, kh, uV, fd, uW, uX, uY, uZ, ki, kj int32
	var u0, aI, u1, u2, u3, kk, u4, kl, u5, u6, bI, cN, fe, km, u7, u8 int32
	var u9, kn, va, vb, ff, ko, vc, kp, kq, cO, cP, vd, kr, ve, vf, vg int32
	var vh, ks, kt, vi, vj, cQ, ku, vk, vl, vm, kv, vn, fg, af, fh, kw int32
	var ax, kx, fi, fj, bJ, fk, vo, vp, vq, fl, aJ, vr, ay, ao, vs, ky int32
	var kz, kA, fm, fn, kB, vt, fo, kC, fp, fq, fr, fs, kD, vu, ft, kE int32
	var vv, fu, kF, fv, fw, fx, kG, vw, vx, kH, kI, kJ, kK, kL, vy, kM int32
	var bK, vz, vA, vB, vC, vD, kN, fy, vE, fz, vF, kO, vG, kP, vH, kQ int32
	var bL, fA, fB, vI, vJ, vK, fC, kR, vL, kS, kT, kU, vM, kV, ag, vN int32
	var kW, ah, vO, vP, kX, bM, fD, vQ, vR, vS, fE, vT, kY, vU, kZ, vV int32
	var vW, vX, E, bN, k0, k1, vY, bO, vZ, v0, v1, v2, k2, fF, v3, k3 int32
	var fG, v4, fH, v, cR, v5, k4, u, cS, v6, k5, cT, fI, cU, v7, k6 int32
	var cV, fJ, cW, v8, fK, cX, fL, cY, v9, k7, k8, aK, aL, bP, k9, wa int32
	var cZ, fM, wb, la, lb, lc, ld, fN, le, fO, be, bf, c0, lf, wc, lg int32
	var lh, li, fP, fQ, lj, lk, bg, ll, bQ, lm, ln, lo, wd, lp, lq, we int32
	var wf, lr, wg, wh, ls, wi, bR, c1, lt, wj, wk, wl, c2, fR, fS, c3 int32
	var d, ai, y, fT, wm, lu, wn, lv, z, wo, lw, wp, fU, wq, wr, ws int32
	var bh, bS, wt, wu, wv, ww, wx, wy, lx, wz, ly, wA, fV, fW, wB, wC int32
	var c4, c5, fX, wD, wE, c6, c7, fY, wF, lz, fZ, aM, bT, bU, U, aN int32
	var f0, wG, wH, wI, s, lA, f1, lB, lC, wJ, lD, wK, wL, wM, wN, wO int32
	var wP, wQ, lE, lF, lG, wR, lH, wS, lI, lJ, lK, wT, lL, wU, lM, wV int32
	var lN, bi, f2, bV, bW, V, wW, bX, f3, lO, wX, f4, f5, c8, wY, lP int32
	var lQ, wZ, w0, lR, lS, w1, c9, da, w2, lT, lU, w3, w4, lV, lW, w5 int32
	var lX, w6, lY, lZ, w7, l1, w8, aO, l2, w9, l3, l4, xa, db, f6, dc int32
	var l5, l6, xb, l7, xc, f7, xd, l8, l9, ma, mb, xe, mc, xf, xg, xh int32
	var md, bj, bY, aj, bk, bZ, bl, xi, b0, f8, me, xj, f9, ga, dd, xk int32
	var mf, mg, xl, xm, mh, mi, xn, de, df, xo, mj, mk, xp, xq, ml, mm int32
	var xr, mn, xs, mo, mp, xt, mq, xu, aP, xv, xw, mr, xx, gb, xy, ms int32
	var xz, aQ, bm, bn, bo, bp, gc, xA, mt, mu, b1, dg, gd, dh, mv, xB int32
	var mw, xC, mx, xD, xE, ge, di, my, mz, mA, xF, xG, xH, F, bq, gf int32
	var gg, xI, mB, xJ, ap, xK, mC, mD, xL, gh, xM, xN, xO, b2, br, xP int32
	var mE, xQ, xR, xS, mF, xT, dj, xU, xV, xW, mG, xX, xY, gi, xZ, mH int32
	var k, b3, n, aq, G, gj, x0, x1, x2, H, x3, x4, mI, x5, x6, x7 int32
	var dk, x8, mJ, dl, b4, gk, x9, ya, yb, dm, yc, yd, ye, yf, mK, yg int32
	var mL, yh, yi, yj, mM, yk, yl, ym, yn, mN, bs, gl, yo, yp, yq, bt int32
	var yr, gm, ys, gn, gp, yt, yu, yv, bu, yw, yx, mO, yy, yz, yA, mP int32
	var mQ, yB, yC, yD, mR, yE, mS, yF, ar, as, gq, yG, yH, mT, mU, mV int32
	var r, gr, b5, aR, mW, yI, mX, b6, gs, gt, yJ, yK, yL, az, bv, aS int32
	var yM, b7, dn, mY, yN, mZ, yO, m0, m1, yP, yQ, yR, do, m2, dp, dq int32
	var m3, yS, yT, yU, b8, dr, m4, yV, m5, yW, m6, m7, yX, yY, yZ, ds int32
	var m8, y0, dt, du, m9, y1, y2, gu, gv, na, nb, y3, y4, y5, b9, nc int32
	var aT, y6, nd, bw, gw, y7, y8, y9, aA, aU, ca, aV, za, cb, dv, ne int32
	var zb, nf, zc, ng, nh, zd, ze, zf, dw, ni, dx, dy, nj, zg, zh, zi int32
	var cc, dz, nk, zj, nl, zk, nm, nn, zl, zm, zn, dA, no, zo, dB, dC int32
	var np, zp, zq, gx, gy, nq, nr, zr, zs, zt, cd, ns, aW, gz, gA, gB int32
	var nt, nu, nv, gC, nw, gD, dD, gE, gF, nx, ny, nz, gG, nA, gH, nB int32
	var nC, zu, nD, nE, zv, nF, ce, zw, zx, nG, zy, zz, zA, nH, zB, nI int32
	var gI, zC, nJ, I, cf, aX, nK, bx, gJ, zD, nL, gK, cg, gL, gM, zE int32
	var zF, zG, ch, zH, zI, zJ, zK, zL, zM, zN, zO, zP, nM, nN, zQ, nO int32
	var J, K, L, N, zR, zS, dE, dF, dG, zT, aY, aZ, a0, a1, dH, dI int32
	var zU, zV, zW, zX, zY, h, i, j, gN, ci, a2, a3, zZ, dJ int32
	var nP, z0, z1 int64
	_, _, _ = p2, ud, zw
	l = 0
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if gO == l {
		goto bT
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if nT != 0 {
		goto bU
	}
	a4 = l0 + 80
	m.StepsLeft = b - 1
	nX = Fn8459(m, a4, gO, 1)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	gR = Fn8464(m, nZ)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(n1)+36))
	if dK <= 0 {
		goto ak
	}
	if gR != 0 {
		goto bW
	}
bX:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if gV == gU {
		goto bY
	}
	gW = gV
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 66
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = gW
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	n9 = m.T0[n8].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	if n9 == 0 {
		dJ = l
		goto O
	}
ak:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if gX == 0 {
		goto z
	}
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	if gY == 0 {
		goto b0
	}
	ob = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = ob
b1:
	if gZ <= 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	oc = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	m.StepsLeft = b - 1
	Fn7802(m, oc)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(a5)+12)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dO = Fn7652(m, l0, oe, 0)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if dO == 0 {
		goto b2
	}
b3:
	oi = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.StepsLeft = b - 1
	oj = Fn7653(m, oi)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	if oj == 0 {
		goto b4
	}
	if 0 < dO {
		goto b5
	}
	if dO < 0 {
		goto b6
	}
	g5 = 0
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+20))
	m.StepsLeft = b - 1
	g6 = Fn8467(m, g5, W, g5, oB)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if g6 != 0 {
		goto b7
	}
b8:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ha
	if W == ha {
		goto b9
	}
	hb = W
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 65
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = hb
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	oN = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	gN = l0
	ci = oN
al:
	if 0 < ci {
		dJ = ci
		goto O
	}
	a2 = gN
	a3 = ci
t:
	zZ = *(*int32)(unsafe.Add(a, uint32(a2)+96))
	if zZ != 0 {
		dJ = a3
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+96)) = 1
	dJ = a3
O:
	m.StepsLeft = b
	return dJ
bT:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8854384)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	gP = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 105, gP, gP)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 69
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
bU:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8854384)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	gQ = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 786689, gQ, gQ)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 69
	m.StepsLeft = b
	return -1
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 17
	m.StepsLeft = b
	return -1
bW:
	gS = 5
	if uint32(gS) <= uint32(dK) {
		goto cb
	}
	gT = dK
cc:
	n2 = *(*int32)(unsafe.Add(a, uint32(gT<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	n3 = Fn8214(m, gR)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	if n2 <= n3 {
		goto ak
	}
	goto bX
cb:
	gT = gS
	goto cc
bY:
	dL = *(*int32)(unsafe.Add(a, uint32(a4)))
	dM = 0
	if base.B2i32(dL == dM)|0 != 0 {
		dN = dM
		goto am
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if n5 <= dM {
		dN = 0
		goto am
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6+0)))
	dN = n7
am:
	gW = dN
	goto bZ
z:
	A = 0
	oP = m.G0
	hc = 16
	B = oP - hc
	m.G0 = B
	O = 1
	oQ = m.G0
	o = oQ - hc
	m.G0 = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if hd == A {
		goto cd
	}
	oR = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = oR
ce:
	if he != 1 {
		am = l
		goto f
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if oS != 1 {
		am = l
		goto f
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hg = 0
	hh = base.B2i32(hf != hg)
	if q == hg {
		goto an
	}
	hi = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if hi&3 != 0 {
		goto an
	}
	if hi&12 != 0 {
		goto cf
	}
an:
	if hf != 0 {
		goto cg
	}
ch:
	dY = 1
	dZ = hh | 2
ci:
	m.StepsLeft = b - 1
	d0 = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if d0 == 0 {
		goto ao
	}
	if q == 0 {
		by = dZ
		p = d0
		cm = l
		cn = dY
		goto A
	}
	cj = dZ
	a6 = d0
	ck = l
	cl = dY
cj:
	ho = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ho == 0 {
		goto ck
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = oZ
cl:
	if hp <= 0 {
		by = cj
		p = a6
		cm = ck
		cn = cl
		goto A
	}
	hq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hq == 0 {
		by = cj
		p = a6
		cm = ck
		cn = cl
		goto A
	}
	m.StepsLeft = b - 1
	o0 = Fn8461(m, a6, hq)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if o0 != 0 {
		by = cj
		p = a6
		cm = ck
		cn = cl
		goto A
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8578483)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	hr = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 524299, hr, hr)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	cG = a6
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 17
	ir = l0
	is = l
	it = cG
	iu = A
	iv = o
	iw = O
	ix = B
	iy = l
cm:
	m.StepsLeft = b - 1
	Fn6249(m, it)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	c = ir
	S = -1
	Y = is
	Z = iu
	aa = iv
	ab = iw
	g = ix
	ac = iy
g:
	m.G0 = aa + 16
	if S <= 0 {
		h = c
		i = S
		j = g
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if iz == 0 {
		goto cn
	}
	rk = *(*int32)(unsafe.Add(a, uint32(iz)))
	a9 = rk
co:
	rl = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if rl == 0 {
		goto cp
	}
	cH = 6
	iB = ab
cq:
	an = c + 92
	if 0 < a9 {
		goto cr
	}
cs:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if jL == 0 {
		goto ct
	}
	tV = *(*int32)(unsafe.Add(a, uint32(jL)))
	cK = tV
cu:
	tW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+36))
	eT = 0
	if base.B2i32(tX <= eT)|base.B2i32(cK <= eT) == eT {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	up = Fn7654(m, c)
	a = m.M
	b = m.StepsLeft
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	if up == 0 {
		goto cx
	}
	ur = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	us = Fn7653(m, ur)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	if us == 0 {
		goto cy
	}
	uu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	jY = m.T0[uu].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	if jY <= 0 {
		h = c
		i = jY
		j = g
		goto b
	}
	jZ = 0
	uw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ux = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+20))
	m.StepsLeft = b - 1
	j0 = Fn8467(m, an, jZ, uw, uy)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	if j0 != 0 {
		goto cz
	}
cA:
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j1 != 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	uI = Fn7672(m, c)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	e8 = uI
cC:
	if e8 <= 0 {
		h = c
		i = e8
		j = g
		goto b
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if j2 == 0 {
		goto cD
	}
	uK = *(*int32)(unsafe.Add(a, uint32(j2)))
	e9 = uK
cE:
	if 0 < e9 {
		goto cF
	}
	d = c
	ai = g
cG:
	y = 0
	fT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if fT == y {
		goto ap
	}
	if fT == 0 {
		goto cH
	}
	wm = *(*int32)(unsafe.Add(a, uint32(fT)))
	lu = wm
cI:
	if lu == 0 {
		goto ap
	}
	wn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if wn != 0 {
		goto cJ
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	gf = 0
cK:
	if gf <= 0 {
		h = d
		i = gf
		j = ai
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if gg == 0 {
		goto aq
	}
	if gg == 0 {
		goto cL
	}
	xI = *(*int32)(unsafe.Add(a, uint32(gg)))
	mB = xI
cM:
	if mB == 0 {
		goto aq
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if xJ != 0 {
		goto cN
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	a1 = d
	dH = ai
	dI = 0
cO:
	if dI <= 0 {
		h = a1
		i = dI
		j = dH
		goto b
	}
	zU = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(zU)+20)))
	if zV&128 == 0 {
		h = a1
		i = dI
		j = dH
		goto b
	}
	zW = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	m.StepsLeft = b - 1
	zX = m.T0[zW].(func(*base.Module, int32) int32)(m, a1)
	a = m.M
	b = m.StepsLeft
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	h = a1
	i = zX
	j = dH
b:
	m.G0 = j + 16
	gN = h
	ci = i
	goto al
b0:
	gZ = -1
	goto b1
b2:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+20)))
	if og&5 != 0 {
		goto z
	}
	oh = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if 0 <= oh {
		goto z
	}
	goto b3
b4:
	a2 = l0
	a3 = -1
	goto t
b5:
	g0 = 0
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+20))
	m.StepsLeft = b - 1
	g1 = Fn8467(m, g0, W, g0, om)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if g1 != 0 {
		goto cP
	}
cQ:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+32)))
	if ou&1 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	ov = Fn7654(m, l0)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	if ov != 0 {
		goto ar
	}
	a2 = l0
	a3 = 0
	goto t
cP:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g2
	if W == g2 {
		goto cR
	}
	g3 = W
cS:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g3
	g4 = 0
	or = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	os = m.T0[or].(func(*base.Module, int32, int32) int32)(m, g4, l0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os == 0 {
		a2 = l0
		a3 = g4
		goto t
	}
	goto cQ
cR:
	dP = *(*int32)(unsafe.Add(a, uint32(a4)))
	dQ = 0
	if base.B2i32(dP == dQ)|0 != 0 {
		dR = dQ
		goto as
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if oo <= dQ {
		dR = 0
		goto as
	}
	op = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	oq = *(*int32)(unsafe.Add(a, uint32(op+0)))
	dR = oq
as:
	g3 = dR
	goto cS
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	oy = m.T0[ox].(func(*base.Module, int32, int32) int32)(m, 1, l0)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	gN = l0
	ci = oy
	goto al
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = 73014444032
	a2 = l0
	a3 = -1
	goto t
b7:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g7
	if W == g7 {
		goto cT
	}
	g8 = W
cU:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g6
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g8
	g9 = 0
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	oH = m.T0[oG].(func(*base.Module, int32, int32) int32)(m, g9, l0)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if oH == 0 {
		a2 = l0
		a3 = g9
		goto t
	}
	goto b8
cT:
	dS = *(*int32)(unsafe.Add(a, uint32(a4)))
	dT = 0
	if base.B2i32(dS == dT)|0 != 0 {
		dU = dT
		goto at
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dS)))
	if oD <= dT {
		dU = 0
		goto at
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(oE+0)))
	dU = oF
at:
	g8 = dU
	goto cU
b9:
	dV = *(*int32)(unsafe.Add(a, uint32(a4)))
	dW = 0
	if base.B2i32(dV == dW)|0 != 0 {
		dX = dW
		goto au
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if oJ <= dW {
		dX = 0
		goto au
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(oK+0)))
	dX = oL
au:
	hb = dX
	goto ca
f:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8578483)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	iq = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 786691, iq, iq)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 1
	ir = l0
	is = l
	it = am
	iu = A
	iv = o
	iw = O
	ix = B
	iy = l
	goto cm
cd:
	he = -1
	goto ce
A:
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	o6 = Fn8461(m, p, o5)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if o6 == 0 {
		goto cV
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+32))
	if 1073741824 <= hu {
		goto cW
	}
	hw = hu
cX:
	bz = hw + 1
	if by == 0 {
		goto cY
	}
	aB = 3
	C = by
	t = l
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if hy == hx {
		goto cZ
	}
	pc = *(*int32)(unsafe.Add(a, uint32(hy)))
	aC = pc
c0:
	co = aC - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = co
	if C&2 == 0 {
		cs = aB
		P = C
		al = t
		goto av
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	hz = C & 4
	if hz != 0 {
		goto c1
	}
	hA = aC
c2:
	d2 = hA - 1
	d3 = 0
	if base.B2i32(d1 == d3)|base.B2i32(d2 < d3) != 0 {
		at = d3
		goto aw
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d1)))
	if pd <= d2 {
		at = 0
		goto aw
	}
	pe = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(pe+d2<<2)))
	at = pf
aw:
	if bz < aC {
		X = aB
		ak = C
		goto R
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	hB = m.T0[ph].(func(*base.Module, int32, int32, int32) int32)(m, o+12, l0, at)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = pg
	if hB < 0 {
		goto c3
	}
	if hB == 0 {
		X = aB
		ak = C
		goto R
	}
	m.StepsLeft = b - 1
	pj = Fn8464(m, at)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if pj == 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	po = Fn7917(m, at)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if po == 0 {
		goto ax
	}
	pq = *(*int32)(unsafe.Add(a, uint32(at)+132))
	hD = int32(uint32(pq)>>13) & 1
	if hz != 0 {
		goto c5
	}
	if hD != 0 {
		goto c6
	}
	bA = C
	bB = aC
B:
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	pF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	pG = Fn6261(m, pE, pF)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if pG == 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	pM = Fn8464(m, cr)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if pM == 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	pR = Fn7917(m, cr)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	if pR == 0 {
		am = p
		goto f
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+133)))
	hO = bA
	d6 = bB
	hP = int32(uint32(pT&32) >> 5)
c9:
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d6 < p4 {
		am = p
		goto f
	}
	m.StepsLeft = b - 1
	hQ = Fn7677(m, l0, d6)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	if hQ != 3 {
		Q = hQ
		goto i
	}
	hR = hO & -2
	hS = 3
	if hP == 0 {
		au = hS
		av = hR
		aE = t
		goto m
	}
	X = hS
	ak = hR
R:
	if ak&1 != 0 {
		cs = X
		P = ak
		al = t
		goto av
	}
	if ak&4 != 0 {
		goto da
	}
	if cn != 0 {
		Q = X
		goto i
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if hT < 2 {
		Q = X
		goto i
	}
	cs = X
	P = ak | 4
	al = hT - 1
av:
	if P&1 == 0 {
		au = cs
		av = P
		aE = al
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if hU == 0 {
		goto db
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(hU)))
	bC = p6
dc:
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bC != p7 {
		am = p
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d8 = bC - 1
	d9 = 0
	if base.B2i32(d7 == d9)|base.B2i32(d8 < d9) != 0 {
		a7 = d9
		goto ay
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if p8 <= d8 {
		a7 = 0
		goto ay
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(p9+d8<<2)))
	a7 = qa
ay:
	m.StepsLeft = b - 1
	qb = Fn8464(m, a7)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	if qb == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	qg = Fn7917(m, a7)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	if qg == 0 {
		goto az
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+133)))
	if qi&32|base.B2i32(bz < bC) != 0 {
		goto aA
	}
de:
	m.StepsLeft = b - 1
	ea = Fn7658(m, l0, 1, p, a7)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ea
	if ea != 0 {
		goto df
	}
aA:
	hW = P & -2
	if cm != 0 {
		goto dg
	}
	hX = hW | 2
dh:
	au = cs
	av = hX
	aE = al
m:
	if av != 0 {
		aB = au
		C = av
		t = aE
		goto Q
	}
	Q = au
i:
	m.StepsLeft = b - 1
	Fn6249(m, p)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	if Q < 0 {
		c = l0
		S = Q
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	}
	cy = Q
di:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h7 == 0 {
		goto dj
	}
	qx = *(*int32)(unsafe.Add(a, uint32(h7)))
	R = qx
dk:
	if bz < R {
		cE = cy
		goto aB
	}
	h8 = 0
	if base.B2i32(q == h8)|base.B2i32(cy != 3) == h8 {
		goto dl
	}
	em = cy
dm:
	if em != 3 {
		cE = em
		goto aB
	}
dn:
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if R != qS {
		goto do
	}
	m.StepsLeft = b - 1
	qT = Fn7677(m, l0, R)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	cE = qT
aB:
	switch cE - 1 {
	case 0:
		c = l0
		S = cE
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	case 1:
		goto dp
	default:
	}
do:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(cF) <= 14 {
		goto dq
	}
dr:
	m.StepsLeft = b - 1
	qV = Fn7660(m, l0, R-1, cF)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	c = l0
	S = qV
	Y = l
	Z = A
	aa = o
	ab = O
	g = B
	ac = l
	goto g
ao:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	hm = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, hm, 8578483)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	hn = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 524303, hn, hn)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	cG = hm
	goto P
cf:
	hk = 1
	m.StepsLeft = b - 1
	hl = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if hl != 0 {
		cj = hh
		a6 = hl
		ck = hk
		cl = hk
		goto cj
	}
	goto ao
ds:
	dY = int32(uint32(hj&1048576) >> 20)
	dZ = 1
	goto ci
cg:
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(oT)+20))
	if hj&32768 == 0 {
		goto ds
	}
	goto ch
ck:
	hp = -1
	goto cl
cV:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8578483)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	hs = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 524299, hs, hs)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	cG = p
	goto P
cW:
	hv = 1073741823
	*(*int32)(unsafe.Add(a, uint32(ht)+32)) = hv
	hw = hv
	goto cX
ax:
	re = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn7802(m, re)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	am = p
	goto f
cY:
	m.StepsLeft = b - 1
	Fn6249(m, p)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	cy = 3
	goto di
cZ:
	aC = -1
	goto c0
c1:
	hA = t
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 70
	Q = -1
	goto i
c4:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8739148)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	hC = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 108, hC, hC)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto ax
c6:
	pU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	pV = Fn8458(m, at, pU)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	if pV != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	Fn7802(m, at)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = co
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	p2 = Fn6267(m, p0, co, p1)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	hO = C
	d6 = co
	hP = 1
	goto c9
c5:
	if base.B2i32(t <= 0)|base.B2i32(aC <= t)|hD != 0 {
		goto du
	}
	cp = C & -5
	hE = aC
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d4 = 0
	if cq == d4 {
		d5 = d4
		goto aC
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if hF == 0 {
		d5 = d4
		goto aC
	}
	hG = hF - 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hG
	pt = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(pt+hG<<2)))
	d5 = pu
aC:
	m.StepsLeft = b - 1
	Fn7802(m, d5)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	hH = hE - 1
	if uint32(t) < uint32(hH) {
		hE = hH
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = t
	if q == 0 {
		bA = cp
		bB = t
		goto B
	}
	hI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if hI == 0 {
		goto dw
	}
	pw = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = pw
dx:
	if hJ <= 0 {
		goto aD
	}
	px = *(*int32)(unsafe.Add(a, uint32(q)+24))
	py = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if px < py {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -1
	pz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn7802(m, pz)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
aD:
	hK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if hK == 0 {
		goto dy
	}
	pB = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = pB
dz:
	if hL <= 0 {
		bA = cp
		bB = t
		goto B
	}
	pC = *(*int32)(unsafe.Add(a, uint32(q)+28))
	pD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if pC < pD {
		bA = cp
		bB = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = -1
	bA = cp
	bB = t
	goto B
du:
	pr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn7802(m, pr)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	am = p
	goto f
dw:
	hJ = -1
	goto dx
dy:
	hL = -1
	goto dz
c7:
	m.StepsLeft = b - 1
	Fn7802(m, cr)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8578483)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	hM = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 524303, hM, hM)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	cG = p
	goto P
c8:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8739148)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	hN = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 108, hN, hN)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	am = p
	goto f
dt:
	pX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn7802(m, pX)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	X = aB
	ak = C
	goto R
da:
	if t <= 1 {
		Q = X
		goto i
	}
	if ak != 0 {
		aB = X
		C = ak
		t = t - 1
		goto Q
	}
	Q = X
	goto i
db:
	bC = -1
	goto dc
df:
	hY = 0
	if p == hY {
		goto S
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if ct <= 0 {
		goto S
	}
	qk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = qk
	cu = ct<<2 - 4
	cv = hY
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ea == ql {
		goto dB
	}
	h0 = 4
	h1 = cv + 1
	if ct != h1 {
		bD = bD + h0
		cu = cu - h0
		cv = h1
		goto dA
	}
S:
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	qo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	qp = Fn8460(m, qn, qo, 1)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if qp == 0 {
		am = p
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aD + 1
	cw = 3
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	h3 = 0
	if base.B2i32(h2 == h3)|base.B2i32(aD == h3) != 0 {
		au = cw
		av = P
		aE = al
		goto m
	}
	qr = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	if qr&5 == 0 {
		au = cw
		av = P
		aE = al
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ec = 0
	if base.B2i32(eb == ec)|base.B2i32(aD < ec) != 0 {
		cx = ec
		goto aE
	}
	qs = *(*int32)(unsafe.Add(a, uint32(eb)))
	if qs <= aD {
		cx = 0
		goto aE
	}
	qt = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	qu = *(*int32)(unsafe.Add(a, uint32(qt+aD<<2)))
	cx = qu
aE:
	if cx == 0 {
		au = cw
		av = P
		aE = al
		goto m
	}
	m.StepsLeft = b - 1
	h4 = Fn7652(m, l0, cx, aD)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	if h4 < 0 {
		goto dC
	}
	if h4 == 0 {
		au = cw
		av = P
		aE = al
		goto m
	}
	h6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aD - h6
	Q = h6
	goto i
az:
	if bz < bC {
		goto aA
	}
	goto de
dd:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8739148)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	hV = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 108, hV, hV)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	goto az
dg:
	hX = hW
	goto dh
dB:
	if cv != ct-1 {
		goto dD
	}
	hZ = cv
dE:
	*(*int32)(unsafe.Add(a, uint32(p))) = hZ
	goto S
dD:
	if cu != 0 {
		goto dF
	}
dG:
	qm = *(*int32)(unsafe.Add(a, uint32(p)))
	hZ = qm - 1
	goto dE
dF:
	base.MemoryCopy(m, bD, bD+4, cu)
	goto dG
dC:
	h5 = -1
	if P != 0 {
		aB = h5
		C = P
		t = al
		goto Q
	}
	Q = h5
	goto i
dj:
	R = -1
	goto dk
dl:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	if qy&4 == 0 {
		goto dn
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	h9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if h9 == 0 {
		goto dH
	}
	qz = *(*int32)(unsafe.Add(a, uint32(h9)))
	ed = qz
dI:
	ia = 3
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ib = 1
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ic <= ib {
		goto dJ
	}
	cz = ic
dK:
	cA = cz - 1
	ef = 0
	if base.B2i32(ee == ef)|base.B2i32(cA < ef) != 0 {
		cB = ef
		goto aF
	}
	qA = *(*int32)(unsafe.Add(a, uint32(ee)))
	if qA <= cA {
		cB = 0
		goto aF
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	qC = *(*int32)(unsafe.Add(a, uint32(qB+cA<<2)))
	cB = qC
aF:
	id = 0
	if base.B2i32(cB == id)|base.B2i32(ed <= id) != 0 {
		cD = ia
		goto T
	}
	bE = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eh = 0
	if base.B2i32(eg == eh)|base.B2i32(bE < eh) != 0 {
		aF = eh
		goto aG
	}
	qD = *(*int32)(unsafe.Add(a, uint32(eg)))
	if qD <= bE {
		aF = 0
		goto aG
	}
	qE = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(qE+bE<<2)))
	aF = qF
aG:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if qG != 2 {
		goto C
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if qH != 1 {
		goto C
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	if qI != 0 {
		goto C
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.StepsLeft = b - 1
	qK = Fn7913(m, cB, qJ)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	if qK <= 0 {
		goto C
	}
	qM = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	m.StepsLeft = b - 1
	Fn7802(m, qM)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ei
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = ie
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = cA
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = aF
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ig == ie {
		goto dM
	}
	qO = *(*int32)(unsafe.Add(a, uint32(ig)))
	ej = qO
dN:
	if ej <= cz {
		cD = ei
		goto T
	}
	ih = ej
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ek = 0
	if cC == ek {
		el = ek
		goto aH
	}
	ii = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ii == 0 {
		el = ek
		goto aH
	}
	ij = ii - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ij
	qP = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP+ij<<2)))
	el = qQ
aH:
	m.StepsLeft = b - 1
	Fn7802(m, el)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	ik = ih - 1
	if cz < ik {
		ih = ik
		goto dO
	}
	cD = ei
T:
	em = cD
	goto dm
dH:
	ed = -1
	goto dI
dJ:
	cz = ib
	goto dK
dP:
	cD = ia
	goto T
C:
	il = bE + 1
	if ed != il {
		bE = il
		goto dL
	}
	goto dP
dM:
	ej = -1
	goto dN
dp:
	c = l0
	S = 0
	Y = l
	Z = A
	aa = o
	ab = O
	g = B
	ac = l
	goto g
dQ:
	if bz < R {
		goto dR
	}
dS:
	if q == 0 {
		goto U
	}
	im = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if im == 0 {
		goto dT
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(im)))
	in = qZ
dU:
	if in <= 0 {
		goto U
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	if q0&3 != 0 {
		goto dV
	}
dW:
	m.StepsLeft = b - 1
	q2 = Fn7660(m, l0, R-1, 65)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	if q2 == 0 {
		c = l0
		S = en
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	}
U:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bF = R - 1
	ep = 0
	if base.B2i32(eo == ep)|base.B2i32(bF < ep) != 0 {
		eq = ep
		goto aI
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if q4 <= bF {
		eq = 0
		goto aI
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5+bF<<2)))
	eq = q6
aI:
	m.StepsLeft = b - 1
	q7 = Fn7649(m, eq)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	if 0 < q7 {
		goto dX
	}
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if rb < R {
		goto dY
	}
	ip = 20
dZ:
	m.StepsLeft = b - 1
	rc = Fn7660(m, l0, bF, ip)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	c = l0
	S = rc
	Y = l
	Z = A
	aa = o
	ab = O
	g = B
	ac = l
	goto g
dq:
	en = 0
	if int32(1)<<(uint(cF)%32)&26112 != 0 {
		c = l0
		S = en
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	}
	if cF == 0 {
		goto dQ
	}
	goto dr
dR:
	m.StepsLeft = b - 1
	qX = Fn7660(m, l0, R-1, 22)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if qX == 0 {
		c = l0
		S = en
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	}
	goto dS
dT:
	in = -1
	goto dU
dV:
	q1 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if q1 < 0 {
		goto U
	}
	goto dW
dX:
	if R == 1 {
		goto d0
	}
	io = 19
d1:
	m.StepsLeft = b - 1
	q9 = Fn7660(m, l0, bF, io)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	c = l0
	S = q9
	Y = l
	Z = A
	aa = o
	ab = O
	g = B
	ac = l
	goto g
d0:
	io = 18
	goto d1
dY:
	ip = 2
	goto dZ
cn:
	a9 = -1
	goto co
cp:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+20)))
	rn = *(*int32)(unsafe.Add(a, uint32(iA)+24))
	cH = rn
	iB = base.B2i32(rm&64 == 0)
	goto cq
cr:
	f = Y
	er = -1
	bG = Z
	cI = ac
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+80))
	et = 0
	if base.B2i32(es == et)|base.B2i32(f < et) != 0 {
		e = et
		goto aJ
	}
	ro = *(*int32)(unsafe.Add(a, uint32(es)))
	if ro <= f {
		e = 0
		goto aJ
	}
	rp = *(*int32)(unsafe.Add(a, uint32(es)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(rp+f<<2)))
	e = rq
aJ:
	rr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(rr)+20)))
	if rs&16 != 0 {
		goto aK
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+133)))
	if rt&2 == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 34
	iC = 0
	ru = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	rv = m.T0[ru].(func(*base.Module, int32, int32) int32)(m, iC, c)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	if rv == 0 {
		h = c
		i = iC
		j = g
		goto b
	}
aK:
	if iB == 0 {
		goto aL
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+133)))
	if rx&4 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 40
	iD = 0
	ry = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	rz = m.T0[ry].(func(*base.Module, int32, int32) int32)(m, iD, c)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	if rz == 0 {
		h = c
		i = iD
		j = g
		goto b
	}
aL:
	iE = 0
	m.StepsLeft = b - 1
	rB = Fn7917(m, e)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	if rB == 0 {
		bH = iE
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+132))
	iF = ba & 2
	if iF != 0 {
		goto d3
	}
d4:
	iG = 1
	if ba&iG != 0 {
		bb = int32(uint32(ba)>>4) & iG
		goto d5
	}
	cJ = 8256
	rE = base.B2i32(ba&cJ == cJ)
	if ba&cJ == cJ {
		goto d6
	}
	iH = 4
d7:
	if iF|rE != 0 {
		bH = iH
		goto D
	}
	if ba&8 != 0 {
		goto d8
	}
d9:
	bH = 0
D:
	bb = bH
d5:
	switch er + 1 {
	case 0:
		goto ea
	case 1:
		goto eb
	default:
	}
	if bb == 0 {
		goto aM
	}
	if a9 <= f+1 {
		goto ec
	}
	if bb == 1 {
		goto k
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto ed
	}
	iM = e
ee:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 79
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iM
	iN = 0
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	r0 = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, iN, c)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	if r0 == 0 {
		h = c
		i = iN
		j = g
		goto b
	}
k:
	if a9 == 1 {
		goto l
	}
	m.StepsLeft = b - 1
	eD = Fn8464(m, e)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	if eD != 0 {
		goto ef
	}
eg:
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto eh
	}
	iQ = e
ei:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iQ
	iR = 0
	sc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sd = m.T0[sc].(func(*base.Module, int32, int32) int32)(m, iR, c)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	if sd != 0 {
		goto E
	}
	h = c
	i = iR
	j = g
	goto b
d3:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+136)))
	if rD&4 == 0 {
		bH = iE
		goto D
	}
	goto d4
d6:
	iH = 3
	goto d7
d8:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	if rF&7 != 0 {
		bH = 5
		goto D
	}
	goto d9
eb:
	if bb == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto ej
	}
	iK = e
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iK
	iL = 0
	rR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	rS = m.T0[rR].(func(*base.Module, int32, int32) int32)(m, iL, c)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	if rS != 0 {
		goto k
	}
	h = c
	i = iL
	j = g
	goto b
ea:
	rG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(rG)+20)))
	if base.B2i32(rH&32 == 0)|base.B2i32(uint32(bb) < 2) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto el
	}
	iI = e
em:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 79
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iI
	iJ = 0
	rL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	rM = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, iJ, c)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	if rM != 0 {
		goto k
	}
	h = c
	i = iJ
	j = g
	goto b
el:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ev = 0
	if base.B2i32(eu == ev)|base.B2i32(f < ev) != 0 {
		ew = ev
		goto aN
	}
	rI = *(*int32)(unsafe.Add(a, uint32(eu)))
	if rI <= f {
		ew = 0
		goto aN
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ+f<<2)))
	ew = rK
aN:
	iI = ew
	goto em
ej:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ey = 0
	if base.B2i32(ex == ey)|base.B2i32(f < ey) != 0 {
		ez = ey
		goto aO
	}
	rO = *(*int32)(unsafe.Add(a, uint32(ex)))
	if rO <= f {
		ez = 0
		goto aO
	}
	rP = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP+f<<2)))
	ez = rQ
aO:
	iK = ez
	goto ek
ec:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(rU)+20)))
	if rV&32 == 0 {
		goto k
	}
	if bb != 1 {
		goto aM
	}
	goto k
ed:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eB = 0
	if base.B2i32(eA == eB)|base.B2i32(f < eB) != 0 {
		eC = eB
		goto aP
	}
	rW = *(*int32)(unsafe.Add(a, uint32(eA)))
	if rW <= f {
		eC = 0
		goto aP
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(rX+f<<2)))
	eC = rY
aP:
	iM = eC
	goto ee
l:
	if cH <= 0 {
		goto F
	}
	ty = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if f < ty {
		goto aQ
	}
	jz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tz = *(*int32)(unsafe.Add(a, uint32(jz)+24))
	if cH != tz {
		goto aQ
	}
	tA = *(*int32)(unsafe.Add(a, uint32(jz)+28))
	m.StepsLeft = b - 1
	tB = Fn7569(m, e, tA, 4)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	switch tB - 1 {
	case 0:
		goto F
	case 1:
		goto aR
	default:
	}
aQ:
	m.StepsLeft = b - 1
	tD = Fn7916(m, e, cH, base.B2i32(0 < er))
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	switch tD {
	case 0:
		goto aR
	case 1:
		goto F
	default:
	}
	tF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(tF)+20)))
	if tG&32 == 0 {
		goto F
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto en
	}
	jA = e
eo:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 26
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = jA
	jB = 0
	tK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tL = m.T0[tK].(func(*base.Module, int32, int32) int32)(m, jB, c)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	if tL == 0 {
		h = c
		i = jB
		j = g
		goto b
	}
F:
	if 2 <= uint32(f) {
		goto ep
	}
	if f != 0 {
		goto V
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(e)+132))
	jF = tQ
	jG = cI
eq:
	if jF&1024 != 0 {
		goto er
	}
	jI = 1
	jJ = bG
es:
	jK = f + 1
	if a9 != jK {
		f = jK
		er = jI
		bG = jJ
		cI = jG
		goto d2
	}
	goto cs
E:
	sm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(sm)+20)))
	if sn&32 == 0 {
		goto l
	}
	so = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if so == -1 {
		goto aS
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if sp&16 == 0 {
		goto et
	}
eu:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(e)+136)))
	if st&4 != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 81
	iV = 0
	su = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sv = m.T0[su].(func(*base.Module, int32, int32) int32)(m, iV, c)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	if sv == 0 {
		h = c
		i = iV
		j = g
		goto b
	}
aS:
	iW = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if iW&65553 == 17 {
		goto ev
	}
	eL = iW
ew:
	if eL&16 != 0 {
		goto ex
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+136)))
	if sE&4 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 82
	iZ = 0
	sF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sG = m.T0[sF].(func(*base.Module, int32, int32) int32)(m, iZ, c)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if sG == 0 {
		h = c
		i = iZ
		j = g
		goto b
	}
W:
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if i0 == 0 {
		goto ey
	}
	sI = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.StepsLeft = b - 1
	i1 = Fn6265(m, sI)
	a = m.M
	b = m.StepsLeft
	i2 = 0
	if i2 < i1 {
		goto ez
	}
	i3 = i2
eA:
	i4 = i3
eB:
	if i4 == 0 {
		goto eC
	}
eD:
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if sM&16 != 0 {
		goto aT
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+136)))
	if sN&2 != 0 {
		goto aT
	}
	sO = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if sO != 0 {
		goto aU
	}
aT:
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if i6 == 0 {
		goto eE
	}
	sP = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.StepsLeft = b - 1
	i7 = Fn6265(m, sP)
	a = m.M
	b = m.StepsLeft
	i8 = 0
	if i8 < i7 {
		goto eF
	}
	i9 = i8
eG:
	ja = i9
eH:
	if ja != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 84
	jb = 0
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sR = m.T0[sQ].(func(*base.Module, int32, int32) int32)(m, jb, c)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if sR == 0 {
		h = c
		i = jb
		j = g
		goto b
	}
aU:
	jc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if jc == 0 {
		goto eI
	}
	sT = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.StepsLeft = b - 1
	jd = Fn6265(m, sT)
	a = m.M
	b = m.StepsLeft
	je = 0
	if je < jd {
		goto eJ
	}
	jf = je
eK:
	jg = jf
eL:
	if jg != 0 {
		goto X
	}
	sU = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if sU == 0 {
		goto X
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+134)))
	if sV&8 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 88
	jh = 0
	sW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sX = m.T0[sW].(func(*base.Module, int32, int32) int32)(m, jh, c)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	if sX == 0 {
		h = c
		i = jh
		j = g
		goto b
	}
X:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if eM == 0 {
		goto aV
	}
	if eM == 0 {
		goto eM
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(eM)))
	ji = sZ
eN:
	if 0 < ji {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 87
	jj = 0
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	s1 = m.T0[s0].(func(*base.Module, int32, int32) int32)(m, jj, c)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	if s1 == 0 {
		h = c
		i = jj
		j = g
		goto b
	}
aV:
	jk = e + 72
	jl = e + 20
	s3 = *(*int32)(unsafe.Add(a, uint32(jk)))
	s4 = *(*int32)(unsafe.Add(a, uint32(jl)))
	m.StepsLeft = b - 1
	jm = Fn6542(m, s3, s4)
	a = m.M
	b = m.StepsLeft
	if jm != 0 {
		eN = jm
		goto aW
	}
	jn = 0
	jo = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if jo|jp == jn {
		eN = jn
		goto aW
	}
	m.StepsLeft = b - 1
	s5 = Fn6654(m, jo, jp)
	a = m.M
	b = m.StepsLeft
	eN = s5
aW:
	if eN != 0 {
		goto eO
	}
eP:
	s9 = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if s9 == 0 {
		goto aX
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(e)+134)))
	if ta&2 == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 90
	jr = 0
	tb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tc = m.T0[tb].(func(*base.Module, int32, int32) int32)(m, jr, c)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	if tc == 0 {
		h = c
		i = jr
		j = g
		goto b
	}
aX:
	te = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if te == 0 {
		goto aY
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+134)))
	if tf&4 == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 91
	js = 0
	tg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	th = m.T0[tg].(func(*base.Module, int32, int32) int32)(m, js, c)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	if th == 0 {
		h = c
		i = js
		j = g
		goto b
	}
aY:
	m.StepsLeft = b - 1
	tj = Fn7935(m, e)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	if 2 <= tj {
		goto eQ
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if jw == 0 {
		goto eR
	}
	tu = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = tu
eS:
	if jx <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 93
	jy = 0
	tv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tw = m.T0[tv].(func(*base.Module, int32, int32) int32)(m, jy, c)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if tw == 0 {
		h = c
		i = jy
		j = g
		goto b
	}
	goto l
eT:
	sf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if sf == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto eU
	}
	iS = e
eV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 94
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iS
	iT = 0
	sj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sk = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, iT, c)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if sk == 0 {
		h = c
		i = iT
		j = g
		goto b
	}
	goto E
ef:
	r3 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if r3 != 408 {
		goto E
	}
	r4 = m.G0
	ad = r4 - 80
	m.G0 = ad
	aG = ad + 32
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = 8446867
	eE = ad + 12
	*(*int32)(unsafe.Add(a, uint32(eE)+16)) = 0
	nP = 0
	*(*int64)(unsafe.Add(a, uint32(eE)+8)) = nP
	*(*int64)(unsafe.Add(a, uint32(eE))) = nP
	r5 = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	*(*int32)(unsafe.Add(a, uint32(ad)+68)) = r5
	z0 = *(*int64)(unsafe.Add(a, uint32(ad)+20))
	*(*int64)(unsafe.Add(a, uint32(ad)+60)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(ad)+12))
	*(*int64)(unsafe.Add(a, uint32(ad)+52)) = z1
	m.StepsLeft = b - 1
	r6 = Fn8243(m, eD, aG)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	if r6 != 0 {
		goto eW
	}
	iP = 0
eX:
	m.G0 = ad + 80
	if iP == 1 {
		goto eT
	}
	goto eg
eW:
	if aG == 0 {
		goto eY
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	iO = base.B2i32(r8 != -1)
eZ:
	iP = base.B2i32(iO != 0)
	goto eX
eY:
	iO = 0
	goto eZ
eh:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eG = 0
	if base.B2i32(eF == eG)|base.B2i32(f < eG) != 0 {
		eH = eG
		goto aZ
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if r9 <= f {
		eH = 0
		goto aZ
	}
	sa = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(sa+f<<2)))
	eH = sb
aZ:
	iQ = eH
	goto ei
eU:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eJ = 0
	if base.B2i32(eI == eJ)|base.B2i32(f < eJ) != 0 {
		eK = eJ
		goto a0
	}
	sg = *(*int32)(unsafe.Add(a, uint32(eI)))
	if sg <= f {
		eK = 0
		goto a0
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	si = *(*int32)(unsafe.Add(a, uint32(sh+f<<2)))
	eK = si
a0:
	iS = eK
	goto eV
et:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 80
	iU = 0
	sq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sr = m.T0[sq].(func(*base.Module, int32, int32) int32)(m, iU, c)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	if sr == 0 {
		h = c
		i = iU
		j = g
		goto b
	}
	goto eu
ev:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 89
	iX = 0
	sx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sy = m.T0[sx].(func(*base.Module, int32, int32) int32)(m, iX, c)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	if sy == 0 {
		h = c
		i = iX
		j = g
		goto b
	}
	sA = *(*int32)(unsafe.Add(a, uint32(e)+132))
	eL = sA
	goto ew
ex:
	if eL&2 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 92
	iY = 0
	sB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sC = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, iY, c)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	if sC != 0 {
		goto W
	}
	h = c
	i = iY
	j = g
	goto b
ey:
	i4 = 0
	goto eB
ez:
	i3 = i1
	goto eA
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 83
	i5 = 0
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sK = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, i5, c)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	if sK == 0 {
		h = c
		i = i5
		j = g
		goto b
	}
	goto eD
eE:
	ja = 0
	goto eH
eF:
	i9 = i7
	goto eG
eI:
	jg = 0
	goto eL
eJ:
	jf = jd
	goto eK
eM:
	ji = -1
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 78
	jq = 0
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	s7 = m.T0[s6].(func(*base.Module, int32, int32) int32)(m, jq, c)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	if s7 == 0 {
		h = c
		i = jq
		j = g
		goto b
	}
	goto eP
eQ:
	if a9 <= f+1 {
		goto a1
	}
	jt = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if jt != 0 {
		goto e0
	}
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 85
	ju = 0
	tm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tn = m.T0[tm].(func(*base.Module, int32, int32) int32)(m, ju, c)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	if tn == 0 {
		h = c
		i = ju
		j = g
		goto b
	}
a1:
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if tp&16 == 0 {
		goto l
	}
	tq = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if tq != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 86
	jv = 0
	tr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ts = m.T0[tr].(func(*base.Module, int32, int32) int32)(m, jv, c)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	if ts != 0 {
		goto l
	}
	h = c
	i = jv
	j = g
	goto b
e0:
	tl = *(*int32)(unsafe.Add(a, uint32(jt)))
	if tl != 0 {
		goto a1
	}
	goto e1
eR:
	jx = -1
	goto eS
en:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eP = 0
	if base.B2i32(eO == eP)|base.B2i32(f < eP) != 0 {
		eQ = eP
		goto a2
	}
	tH = *(*int32)(unsafe.Add(a, uint32(eO)))
	if tH <= f {
		eQ = 0
		goto a2
	}
	tI = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI+f<<2)))
	eQ = tJ
a2:
	jA = eQ
	goto eo
V:
	jE = *(*int32)(unsafe.Add(a, uint32(e)+132))
	jF = jE
	jG = int32(uint32(jE^-1)>>5)&1 + cI
	goto eq
ep:
	jC = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if base.B2i32(jC == -1)|base.B2i32(cI <= jC+bG) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25
	jD = 0
	tN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tO = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, jD, c)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	if tO == 0 {
		h = c
		i = jD
		j = g
		goto b
	}
	goto V
er:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if eR == -1 {
		goto e2
	}
	if bG <= eR {
		eS = eR
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 38
	jH = 0
	tR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tS = m.T0[tR].(func(*base.Module, int32, int32) int32)(m, jH, c)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	if tS == 0 {
		h = c
		i = jH
		j = g
		goto b
	}
	tU = *(*int32)(unsafe.Add(a, uint32(e)+128))
	eS = tU
a3:
	jI = 0
	jJ = eS + 1
	goto es
e2:
	eS = bG
	goto a3
ct:
	cK = -1
	goto cu
cv:
	w = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eV = 0
	if base.B2i32(eU == eV)|base.B2i32(w < eV) != 0 {
		ae = eV
		goto a4
	}
	tY = *(*int32)(unsafe.Add(a, uint32(eU)))
	if tY <= w {
		ae = 0
		goto a4
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ+w<<2)))
	ae = t0
a4:
	if w == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	jM = Fn8464(m, ae)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(t2)+36))
	if eW <= 0 {
		goto Y
	}
	if jM != 0 {
		goto e4
	}
e5:
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	if ae == 0 {
		goto e6
	}
	jP = ae
e7:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 67
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = jP
	jQ = 0
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ua = m.T0[t9].(func(*base.Module, int32, int32) int32)(m, jQ, c)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	if ua == 0 {
		h = c
		i = jQ
		j = g
		goto b
	}
Y:
	if cK-1 <= w {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	uc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(uc)+36))
	if e0 <= 0 {
		goto Z
	}
	jR = g + 12
	jS = -1
	m.StepsLeft = b - 1
	ud = Fn7916(m, ae, jS, jS)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	if jR != 0 {
		goto e8
	}
e9:
	ug = *(*int32)(unsafe.Add(a, uint32(ae)+108))
	if ug&1 != 0 {
		goto fa
	}
fb:
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	if ae == 0 {
		goto fc
	}
	jV = ae
fd:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 68
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = jV
	jW = 0
	um = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	un = m.T0[um].(func(*base.Module, int32, int32) int32)(m, jW, c)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	if un == 0 {
		h = c
		i = jW
		j = g
		goto b
	}
Z:
	jX = w + 1
	if cK != jX {
		w = jX
		goto e3
	}
	goto cw
e4:
	jN = 5
	if uint32(jN) <= uint32(eW) {
		goto fe
	}
	jO = eW
ff:
	t3 = *(*int32)(unsafe.Add(a, uint32(jO<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	t4 = Fn8214(m, jM)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	if t3 <= t4 {
		goto Y
	}
	goto e5
fe:
	jO = jN
	goto ff
e6:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eY = 0
	if base.B2i32(eX == eY)|base.B2i32(w < eY) != 0 {
		eZ = eY
		goto a5
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if t6 <= w {
		eZ = 0
		goto a5
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7+w<<2)))
	eZ = t8
a5:
	jP = eZ
	goto e7
e8:
	uf = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	*(*int32)(unsafe.Add(a, uint32(jR))) = uf
	goto e9
fa:
	uh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jT = 5
	if uint32(jT) <= uint32(e0) {
		goto fg
	}
	jU = e0
fh:
	ui = *(*int32)(unsafe.Add(a, uint32(jU<<2)+uint32(_consts[9])))
	if ui <= uh {
		goto Z
	}
	goto fb
fg:
	jU = jT
	goto fh
fc:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	e2 = 0
	if base.B2i32(e1 == e2)|base.B2i32(w < e2) != 0 {
		e3 = e2
		goto a6
	}
	uj = *(*int32)(unsafe.Add(a, uint32(e1)))
	if uj <= w {
		e3 = 0
		goto a6
	}
	uk = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	ul = *(*int32)(unsafe.Add(a, uint32(uk+w<<2)))
	e3 = ul
a6:
	jV = e3
	goto fd
cx:
	h = c
	i = 0
	j = g
	goto b
cy:
	h = c
	i = -1
	j = g
	goto b
cz:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	e6 = 0
	if base.B2i32(e4 == e6)|base.B2i32(e5 < e6) != 0 {
		e7 = e6
		goto a7
	}
	uA = *(*int32)(unsafe.Add(a, uint32(e4)))
	if uA <= e5 {
		e7 = 0
		goto a7
	}
	uB = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(uB+e5<<2)))
	e7 = uC
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e7
	uD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	uE = m.T0[uD].(func(*base.Module, int32, int32) int32)(m, 0, c)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	if uE == 0 {
		h = c
		i = jZ
		j = g
		goto b
	}
	goto cA
cB:
	m.StepsLeft = b - 1
	uG = m.T0[j1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	e8 = uG
	goto cC
cD:
	e9 = -1
	goto cE
cF:
	x = c
	bc = e9
	bd = g
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(x)+80))
	aw = bc - 1
	fb = 0
	if base.B2i32(fa == fb)|base.B2i32(aw < fb) != 0 {
		aH = fb
		goto a8
	}
	uL = *(*int32)(unsafe.Add(a, uint32(fa)))
	if uL <= aw {
		aH = 0
		goto a8
	}
	uM = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	uN = *(*int32)(unsafe.Add(a, uint32(uM+aw<<2)))
	aH = uN
a8:
	j3 = *(*int32)(unsafe.Add(a, uint32(aH)+132))
	if j3&32 != 0 {
		goto fj
	}
	j4 = 0
fk:
	if j4 != 0 {
		c2 = x
		fR = aw
		fS = bc
		c3 = bd
		goto a9
	}
	if j3&1024 == 0 {
		goto ba
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	cL = 72
	T = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	if T == 0 {
		goto fl
	}
	uO = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	j5 = Fn6265(m, uO)
	a = m.M
	b = m.StepsLeft
	j6 = 0
	if j6 < j5 {
		goto fm
	}
	j7 = j6
fn:
	cM = j7
fo:
	if cM < 2 {
		cQ = cL
		goto aa
	}
	if T == 0 {
		goto fp
	}
	uP = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	j8 = Fn6265(m, uP)
	a = m.M
	b = m.StepsLeft
	j9 = 0
	if j9 < j8 {
		goto fq
	}
	ka = j9
fr:
	kb = ka
fs:
	if fc == 0 {
		goto ft
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.StepsLeft = b - 1
	kc = Fn6265(m, uQ)
	a = m.M
	b = m.StepsLeft
	kd = 0
	if kd < kc {
		goto fu
	}
	ke = kd
fv:
	kf = ke
fw:
	if kb != kf+1 {
		cQ = cL
		goto aa
	}
	D = cM - 1
	if T == 0 {
		goto fx
	}
	uR = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uS = Fn6265(m, uR)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(D < 0)|base.B2i32(uS <= D) != 0 {
		goto fy
	}
	uT = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uU = Fn6266(m, uT, D)
	a = m.M
	b = m.StepsLeft
	kg = uU
fz:
	kh = kg
fA:
	uV = *(*int32)(unsafe.Add(a, uint32(kh)+8))
	fd = cM - 2
	if T == 0 {
		goto fB
	}
	uW = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uX = Fn6265(m, uW)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(fd < 0)|base.B2i32(uX <= fd) != 0 {
		goto fC
	}
	uY = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uZ = Fn6266(m, uY, fd)
	a = m.M
	b = m.StepsLeft
	ki = uZ
fD:
	kj = ki
fE:
	u0 = *(*int32)(unsafe.Add(a, uint32(kj)+8))
	if uV == u0 {
		cQ = cL
		goto aa
	}
	m.StepsLeft = b - 1
	aI = Fn6859(m, T)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	if aI == 0 {
		goto fF
	}
	kl = 0
	if aI == kl {
		goto fG
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	u6 = Fn6265(m, u5)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(D < 0)|base.B2i32(u6 <= D) != 0 {
		cO = kl
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	cN = Fn6257(m, bI, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fe = Fn6265(m, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 1
	if D == fe {
		cO = cN
		goto ab
	}
	if D != 0 {
		goto fH
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	kn = u9
fI:
	m.StepsLeft = b - 1
	va = Fn6266(m, bI, D)
	a = m.M
	b = m.StepsLeft
	vb = *(*int32)(unsafe.Add(a, uint32(va)+8))
	if base.B2i32(vb <= kn)|base.B2i32(fe <= D) != 0 {
		cO = cN
		goto ab
	}
	ff = D
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ko = Fn6266(m, bI, ff)
	a = m.M
	b = m.StepsLeft
	vc = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	kp = 1
	*(*int32)(unsafe.Add(a, uint32(ko)+8)) = vc - kp
	kq = ff + kp
	if fe != kq {
		ff = kq
		goto fJ
	}
	cO = cN
ab:
	cP = cO
fK:
	if cP == 0 {
		goto fL
	}
	vd = *(*int32)(unsafe.Add(a, uint32(cP)))
	kr = vd
fM:
	m.StepsLeft = b - 1
	ve = Fn6568(m, kr)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	if ve != 13 {
		goto bb
	}
	m.StepsLeft = b - 1
	vg = Fn8453(m, aI, fc)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	if vg != 0 {
		goto bb
	}
	ks = 0
	kt = 1
fN:
	m.StepsLeft = b - 1
	Fn6854(m, cP)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6858(m, aI)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	if kt != 0 {
		goto ba
	}
	cQ = ks
aa:
	*(*int32)(unsafe.Add(a, uint32(x)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(x)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+96)) = cQ
	ku = 0
	vk = *(*int32)(unsafe.Add(a, uint32(x)+28))
	m.StepsLeft = b - 1
	vl = m.T0[vk].(func(*base.Module, int32, int32) int32)(m, ku, x)
	a = m.M
	b = m.StepsLeft
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	if vl == 0 {
		h = x
		i = ku
		j = bd
		goto b
	}
ba:
	kv = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if kv == 0 {
		goto fO
	}
	vn = *(*int32)(unsafe.Add(a, uint32(kv)))
	fg = vn
fP:
	if fg <= bc {
		c2 = x
		fR = aw
		fS = bc
		c3 = bd
		goto a9
	}
	af = x
	fh = aw
	kw = fg
	ax = aH
	kx = bc
	fi = bd
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(af)+80))
	bJ = kw - 1
	fk = 0
	if base.B2i32(fj == fk)|base.B2i32(bJ < fk) != 0 {
		fl = fk
		goto bc
	}
	vo = *(*int32)(unsafe.Add(a, uint32(fj)))
	if vo <= bJ {
		fl = 0
		goto bc
	}
	vp = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	vq = *(*int32)(unsafe.Add(a, uint32(vp+bJ<<2)))
	fl = vq
bc:
	aJ = *(*int32)(unsafe.Add(a, uint32(fl)+168))
	if aJ == 0 {
		goto G
	}
	vr = m.G0
	ay = vr - 16
	m.G0 = ay
	ao = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	if ao == 0 {
		goto fR
	}
	vs = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	ky = Fn6265(m, vs)
	a = m.M
	b = m.StepsLeft
	kz = 0
	if kz < ky {
		goto fS
	}
	kA = kz
fT:
	fm = kA
fU:
	fn = 1
	kB = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	if kB == 0 {
		goto fV
	}
	vt = *(*int32)(unsafe.Add(a, uint32(kB)))
	fo = vt
fW:
	kC = 0
	if kC < fo {
		goto fX
	}
	fp = kC
fY:
	fq = 0
	if fq < fm {
		goto fZ
	}
	fr = fq
f0:
	fs = fp + fr
	if base.B2i32(fp < fq)^base.B2i32(fs < fr) != 0 {
		ag = fn
		goto j
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if kD == 0 {
		goto f1
	}
	vu = *(*int32)(unsafe.Add(a, uint32(kD)))
	ft = vu
f2:
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if kE == 0 {
		goto f3
	}
	vv = *(*int32)(unsafe.Add(a, uint32(kE)))
	fu = vv
f4:
	kF = 0
	if kF < fu {
		goto f5
	}
	fv = kF
f6:
	fw = 0
	if fw < ft {
		goto f7
	}
	fx = fw
f8:
	kG = fx + fv
	if base.B2i32(fv < fw)^base.B2i32(kG < fx) != 0 {
		ag = fn
		goto j
	}
	if 0 < fs {
		goto f9
	}
ga:
	if ao == 0 {
		goto gb
	}
	vx = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	kH = Fn6265(m, vx)
	a = m.M
	b = m.StepsLeft
	kI = 0
	if kI < kH {
		goto gc
	}
	kJ = kI
gd:
	kK = kJ
ge:
	if kK <= 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 4
	m.StepsLeft = b - 1
	kL = Fn7646(m, ay+8, aJ)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	if kL != 0 {
		ag = kL
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 1
	kM = -1
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bK = Fn6831(m, ao, 48, kM)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	if bK == -1 {
		goto bd
	}
	if ao == 0 {
		goto gg
	}
	vA = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	vB = Fn6265(m, vA)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bK < 0)|base.B2i32(vB <= bK) != 0 {
		goto gh
	}
	vC = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	vD = Fn6266(m, vC, bK)
	a = m.M
	b = m.StepsLeft
	kN = vD
gi:
	fy = kN
gj:
	if fy == 0 {
		goto gk
	}
	vE = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	fz = vE
gl:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = fz
	vF = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if vF != 22 {
		goto gm
	}
	m.StepsLeft = b - 1
	kO = Fn7646(m, ay+8, aJ)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	if kO == 0 {
		kM = bK
		goto gf
	}
	ag = kO
j:
	m.G0 = ay + 16
	if fh|ag == 0 {
		goto gn
	}
	c1 = ag
gp:
	if c1 == 0 {
		goto G
	}
	if c1 == 17 {
		h = af
		i = -1
		j = fi
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(af)+92)) = fh
	*(*int32)(unsafe.Add(a, uint32(af)+96)) = c1
	lt = 0
	wj = *(*int32)(unsafe.Add(a, uint32(af)+28))
	m.StepsLeft = b - 1
	wk = m.T0[wj].(func(*base.Module, int32, int32) int32)(m, lt, af)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	if wk == 0 {
		h = af
		i = lt
		j = fi
		goto b
	}
G:
	if kx < bJ {
		kw = bJ
		goto fQ
	}
	c2 = af
	fR = fh
	fS = kx
	c3 = fi
a9:
	if 1 < fS {
		x = c2
		bc = fR
		bd = c3
		goto fi
	}
	d = c2
	ai = c3
	goto cG
fj:
	j4 = aw
	goto fk
fl:
	cM = 0
	goto fo
fm:
	j7 = j5
	goto fn
fp:
	kb = 0
	goto fs
fq:
	ka = j8
	goto fr
ft:
	kf = 0
	goto fw
fu:
	ke = kc
	goto fv
fx:
	kh = 0
	goto fA
fy:
	kg = 0
	goto fz
fB:
	kj = 0
	goto fE
fC:
	ki = 0
	goto fD
fF:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8463879)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	kk = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 524301, kk, kk)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+96)) = 17
	h = x
	i = -1
	j = bd
	goto b
bb:
	ks = cL
	kt = 0
	goto fN
fG:
	cP = 0
	goto fK
fH:
	km = 1
	m.StepsLeft = b - 1
	u7 = Fn6266(m, bI, D-km)
	a = m.M
	b = m.StepsLeft
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)+8))
	kn = u8 + km
	goto fI
fL:
	kr = 0
	goto fM
fO:
	fg = -1
	goto fP
fR:
	fm = 0
	goto fU
fS:
	kA = ky
	goto fT
fV:
	fo = -1
	goto fW
fX:
	fp = fo
	goto fY
fZ:
	fr = fm
	goto f0
f1:
	ft = -1
	goto f2
f3:
	fu = -1
	goto f4
f5:
	fv = fu
	goto f6
f7:
	fx = ft
	goto f8
f9:
	vw = base.I32_div_u_s(int32(1048576), fs)
	if vw < kG {
		ag = fn
		goto j
	}
	goto ga
bd:
	kP = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	if kP == 0 {
		goto gq
	}
	vH = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = vH
gr:
	if kQ <= 0 {
		goto gs
	}
	bL = 0
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	fB = 0
	if base.B2i32(fA == fB)|base.B2i32(bL < fB) != 0 {
		fC = fB
		goto be
	}
	vI = *(*int32)(unsafe.Add(a, uint32(fA)))
	if vI <= bL {
		fC = 0
		goto be
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(vJ+bL<<2)))
	fC = vK
be:
	m.StepsLeft = b - 1
	kR = Fn7646(m, fC, aJ)
	a = m.M
	b = m.StepsLeft
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	if kR != 0 {
		ag = kR
		goto j
	}
	kS = 0
	kT = bL + 1
	kU = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	if kU == kS {
		goto gu
	}
	vM = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = vM
gv:
	if kT < kV {
		bL = kT
		goto gt
	}
	ag = kS
	goto j
gb:
	kK = 0
	goto ge
gc:
	kJ = kH
	goto gd
gg:
	fy = 0
	goto gj
gh:
	kN = 0
	goto gi
gk:
	fz = 0
	goto gl
gm:
	ag = 53
	goto j
gq:
	kQ = -1
	goto gr
gs:
	ag = 0
	goto j
gu:
	kV = -1
	goto gv
gn:
	vN = *(*int32)(unsafe.Add(a, uint32(af)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(vN)+48))
	if kW&32 != 0 {
		goto G
	}
	if kW&1 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	ah = Fn7455(m, ax, 85, 0)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	if ah == 0 {
		goto ac
	}
	if ah == 0 {
		goto gw
	}
	vP = *(*int32)(unsafe.Add(a, uint32(ah)))
	kX = vP
gx:
	if kX <= 0 {
		goto bf
	}
	bM = 0
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = 0
	if base.B2i32(ah == fD)|base.B2i32(bM < fD) != 0 {
		fE = fD
		goto bg
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if vQ <= bM {
		fE = 0
		goto bg
	}
	vR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	vS = *(*int32)(unsafe.Add(a, uint32(vR+bM<<2)))
	fE = vS
bg:
	vT = *(*int32)(unsafe.Add(a, uint32(fE)))
	if vT != 2 {
		goto gz
	}
	m.StepsLeft = b - 1
	Fn8474(m, ah)
	a = m.M
	b = m.StepsLeft
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	goto G
ac:
	vX = m.G0
	E = vX - 32
	m.G0 = E
	bN = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = k0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 22
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = E + 12
	m.StepsLeft = b - 1
	k1 = Fn6831(m, bN, 13, -1)
	a = m.M
	b = m.StepsLeft
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	if k1 == -1 {
		bR = k0
		goto H
	}
	bO = k1
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN == 0 {
		goto gB
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.StepsLeft = b - 1
	v0 = Fn6265(m, vZ)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bO < 0)|base.B2i32(v0 <= bO) != 0 {
		goto gC
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.StepsLeft = b - 1
	v2 = Fn6266(m, v1, bO)
	a = m.M
	b = m.StepsLeft
	k2 = v2
gD:
	fF = k2
gE:
	if fF == 0 {
		goto gF
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	k3 = v3
gG:
	m.StepsLeft = b - 1
	fG = Fn6851(m, E+28, k3)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	if fG < 0 {
		goto gH
	}
	fH = 0
	v = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if fG == fH {
		u = fH
		goto bh
	}
	cR = fG
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+(v-1)))))
	if v5 != 0 {
		goto gJ
	}
	k4 = cR - 1
	if k4 != 0 {
		cR = k4
		goto gI
	}
	u = fH
bh:
	cS = 0
	if base.B2i32(v&3 == cS)|base.B2i32(u == cS) == cS {
		goto gK
	}
	aK = v
	aL = u
	bP = base.B2i32(u != cS)
I:
	if bP == 0 {
		goto bi
	}
	k9 = 0
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if base.B2i32(k9 == wa)|base.B2i32(uint32(aL) < 4) == k9 {
		goto gL
	}
	le = aK
	fO = aL
gM:
	if fO == 0 {
		goto bi
	}
	be = le
	bf = fO
u:
	c0 = be
	lf = bf
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if 0 == wc {
		goto gO
	}
	lg = 1
	lh = lf - lg
	if lh != 0 {
		c0 = c0 + lg
		lf = lh
		goto gN
	}
bi:
	li = 0
gP:
	if li == 0 {
		goto gQ
	}
	m.StepsLeft = b - 1
	Fn11740(m, v, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
	bR = 53
H:
	m.G0 = E + 32
	c1 = bR
	goto gp
bf:
	m.StepsLeft = b - 1
	Fn8474(m, ah)
	a = m.M
	b = m.StepsLeft
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	goto ac
gw:
	kX = -1
	goto gx
gz:
	kY = bM + 1
	if ah == 0 {
		goto gR
	}
	vU = *(*int32)(unsafe.Add(a, uint32(ah)))
	kZ = vU
gS:
	if kY < kZ {
		bM = kY
		goto gy
	}
	goto bf
gR:
	kZ = -1
	goto gS
gT:
	bR = 0
	goto H
gB:
	fF = 0
	goto gE
gC:
	k2 = 0
	goto gD
gF:
	k3 = 0
	goto gG
gH:
	bR = 17
	goto H
gJ:
	u = cR
	goto bh
bj:
	m.StepsLeft = b - 1
	ls = Fn6831(m, bN, 13, bO)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	if ls != -1 {
		bO = ls
		goto gA
	}
	goto gT
bk:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u
	m.StepsLeft = b - 1
	lr = Fn7646(m, E+4, aJ)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, v, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
	if lr != 0 {
		bR = lr
		goto H
	}
	goto bj
gK:
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if v6 == 0 {
		goto gU
	}
	k5 = 1
	cT = u - k5
	fI = 0
	cU = v + k5
	if base.B2i32(cU&3 == fI)|base.B2i32(cT == fI) != 0 {
		aK = cU
		aL = cT
		bP = base.B2i32(cT != fI)
		goto I
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if v7 == 0 {
		be = cU
		bf = cT
		goto u
	}
	k6 = 2
	cV = u - k6
	fJ = 0
	cW = v + k6
	if base.B2i32(cW&3 == fJ)|base.B2i32(cV == fJ) != 0 {
		aK = cW
		aL = cV
		bP = base.B2i32(cV != fJ)
		goto I
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if v8 == 0 {
		be = cW
		bf = cV
		goto u
	}
	fK = 3
	cX = u - fK
	fL = 0
	cY = v + fK
	if base.B2i32(cY&fK == fL)|base.B2i32(cX == fL) != 0 {
		aK = cY
		aL = cX
		bP = base.B2i32(cX != fL)
		goto I
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if v9 == 0 {
		be = cY
		bf = cX
		goto u
	}
	k7 = 4
	k8 = u - k7
	aK = v + k7
	aL = k8
	bP = base.B2i32(k8 != 0)
	goto I
gU:
	be = v
	bf = u
	goto u
gL:
	cZ = aK
	fM = aL
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wb = *(*int32)(unsafe.Add(a, uint32(cZ)))
	la = wb ^ 0
	lb = -2139062144
	if (16843008-la|la)&lb != lb {
		be = cZ
		bf = fM
		goto u
	}
	lc = 4
	ld = cZ + lc
	fN = fM - lc
	if 3 < uint32(fN) {
		cZ = ld
		fM = fN
		goto gV
	}
	le = ld
	fO = fN
	goto gM
gO:
	li = c0
	goto gP
gQ:
	if u <= 0 {
		goto h
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 26 <= uint32((fP&223-65)&255) {
		goto gW
	}
	if u == 1 {
		goto h
	}
gX:
	fQ = 1
	lj = fQ
	lk = fQ
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = lj + 1
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = bg - 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ll+v))))
	lm = 255
	if base.B2i32(uint32((bQ&223-65)&lm) < 26)|base.B2i32(bQ == 95)|base.B2i32(uint32((bQ-48)&lm) < 10) != 0 {
		goto bl
	}
	if u-fQ <= ll {
		goto h
	}
	if bQ == 45 {
		goto bl
	}
	if bQ != 46 {
		goto h
	}
	ln = bg + v
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	if base.B2i32(lo == 46)|base.B2i32(lo == 45) != 0 {
		goto h
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(ln-2))))
	if wd == 45 {
		goto h
	}
	if bg != u {
		lj = bg
		lk = 0
		goto gY
	}
	goto bk
h:
	m.StepsLeft = b - 1
	Fn11740(m, v, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	goto bj
gW:
	if u == 1 {
		goto h
	}
	if base.B2i32(fP != 95)&base.B2i32(uint32((fP-58)&255) < 246) == 0 {
		goto gX
	}
	goto h
g0:
	if lk == 0 {
		goto bk
	}
	goto h
bl:
	lp = 1
	lq = bg + lp
	if 0-u+lq != lp {
		bg = lq
		goto gZ
	}
	goto g0
cJ:
	lv = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if z == lv {
		goto bm
	}
	if z == 0 {
		goto g1
	}
	wo = *(*int32)(unsafe.Add(a, uint32(z)))
	lw = wo
g2:
	if lw <= 0 {
		goto bm
	}
	if d == 0 {
		goto c
	}
	if d == 0 {
		goto bn
	}
	wp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if wp != 0 {
		goto bn
	}
g3:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	bq = 0
v:
	gf = bq
	goto cK
cH:
	lu = -1
	goto cI
c:
	bq = 0
	goto v
bn:
	fU = 0
	if base.B2i32(z == fU)|0 != 0 {
		bh = fU
		goto bo
	}
	wq = *(*int32)(unsafe.Add(a, uint32(z)))
	if wq <= fU {
		bh = 0
		goto bo
	}
	wr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(wr+0)))
	bh = ws
bo:
	bS = *(*int32)(unsafe.Add(a, uint32(bh)+176))
	if bS == 0 {
		bq = 1
		goto v
	}
	wt = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.StepsLeft = b - 1
	wu = Fn7540(m, wt)
	a = m.M
	b = m.StepsLeft
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	if wu != 0 {
		goto g4
	}
g5:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bh
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = lx
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 41
	wz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	ly = m.T0[wz].(func(*base.Module, int32, int32) int32)(m, lx, d)
	a = m.M
	b = m.StepsLeft
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	if ly == 0 {
		F = lv
		goto d
	}
	fV = ly
g6:
	fW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if fW == 0 {
		c4 = y
		c5 = y
		goto ad
	}
	wB = *(*int32)(unsafe.Add(a, uint32(fW)))
	switch wB {
	case 0:
		goto g7
	case 1:
		goto g8
	default:
		c4 = y
		c5 = y
	}
ad:
	fX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if fX == 0 {
		c6 = y
		c7 = y
		goto ae
	}
	wD = *(*int32)(unsafe.Add(a, uint32(fX)))
	switch wD {
	case 0:
		goto g9
	case 1:
		goto ha
	default:
		c6 = y
		c7 = y
	}
ae:
	fY = 1
	if z == 0 {
		goto hb
	}
	wF = *(*int32)(unsafe.Add(a, uint32(z)))
	lz = wF
hc:
	if fY < lz {
		goto hd
	}
	if bh != 0 {
		b1 = bh
		dg = fV
		gd = fY
		goto bp
	}
	mu = 0
	if d == mu {
		F = mu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	goto c
bm:
	if d != 0 {
		goto g3
	}
	goto c
g1:
	lw = -1
	goto g2
d:
	bq = F
	goto v
g4:
	ww = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m.StepsLeft = b - 1
	wx = Fn7540(m, ww)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	if wx != 0 {
		fV = 1
		goto g6
	}
	goto g5
g8:
	wC = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	c4 = y
	c5 = wC
	goto ad
g7:
	c4 = 1
	c5 = y
	goto ad
ha:
	wE = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	c6 = wE
	c7 = y
	goto ae
g9:
	c6 = y
	c7 = 1
	goto ae
bp:
	dh = *(*int32)(unsafe.Add(a, uint32(b1)+176))
	if dh == 0 {
		bq = dg
		goto v
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dh)))
	if mv == 0 {
		ge = dh
		di = dg
		goto bq
	}
	xB = *(*int32)(unsafe.Add(a, uint32(mv)))
	if xB != 0 {
		ge = dh
		di = dg
		goto bq
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = gd
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	mw = 0
	xC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	mx = m.T0[xC].(func(*base.Module, int32, int32) int32)(m, mw, d)
	a = m.M
	b = m.StepsLeft
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	if mx == 0 {
		F = mw
		goto d
	}
	xE = *(*int32)(unsafe.Add(a, uint32(b1)+176))
	ge = xE
	di = mx
bq:
	my = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	if my == 0 {
		bq = di
		goto v
	}
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	if mz != 0 {
		goto he
	}
	mA = 0
hf:
	if base.B2i32(d == 0)|mz != 0 {
		F = mA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = gd
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	xF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	xG = m.T0[xF].(func(*base.Module, int32, int32) int32)(m, 0, d)
	a = m.M
	b = m.StepsLeft
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	F = xG
	goto d
hb:
	lz = -1
	goto hc
hd:
	fZ = fV
	aM = c6
	bT = c4
	bU = c7
	U = fY
	aN = c5
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = 0
	if base.B2i32(z == f0)|base.B2i32(U < f0) != 0 {
		s = f0
		goto br
	}
	wG = *(*int32)(unsafe.Add(a, uint32(z)))
	if wG <= U {
		s = 0
		goto br
	}
	wH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	wI = *(*int32)(unsafe.Add(a, uint32(wH+U<<2)))
	s = wI
br:
	if s == 0 {
		goto hh
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(s)+176))
	if f1 == 0 {
		goto hi
	}
	wL = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.StepsLeft = b - 1
	wM = Fn7540(m, wL)
	a = m.M
	b = m.StepsLeft
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	if wM != 0 {
		goto hj
	}
hk:
	if d != 0 {
		goto hl
	}
	goto c
hh:
	lA = 0
	if d == lA {
		F = lA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	goto c
n:
	gc = U + 1
	if z == 0 {
		goto hm
	}
	xA = *(*int32)(unsafe.Add(a, uint32(z)))
	mt = xA
hn:
	if gc < mt {
		fZ = aQ
		aM = bm
		bT = bn
		bU = bo
		U = gc
		aN = bp
		goto hg
	}
	b1 = s
	dg = aQ
	gd = gc
	goto bp
hi:
	if aM|aN == 0 {
		goto ho
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	lC = 0
	wJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	lD = m.T0[wJ].(func(*base.Module, int32, int32) int32)(m, lC, d)
	a = m.M
	b = m.StepsLeft
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	if lD != 0 {
		aQ = lD
		bm = aM
		bn = bT
		bo = bU
		bp = aN
		goto n
	}
	F = lC
	goto d
ho:
	lB = 0
	aQ = fZ
	bm = lB
	bn = bT
	bo = bU
	bp = lB
	goto n
af:
	if bi == 0 {
		db = bV
		f6 = bW
		dc = V
		goto bs
	}
	wW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if wW != 1 {
		db = bV
		f6 = bW
		dc = V
		goto bs
	}
	if bV != 0 {
		goto hp
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	f3 = 0
	lO = 1
	if base.B2i32(V == f3)|base.B2i32(bX == V) != 0 {
		aO = lO
		goto o
	}
	if bX == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	wX = Fn6265(m, V)
	a = m.M
	b = m.StepsLeft
	if wX <= 0 {
		aO = lO
		goto o
	}
	f4 = f3
	f5 = f3
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c8 = Fn6266(m, V, f5)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto w
	}
	wY = *(*int32)(unsafe.Add(a, uint32(c8)))
	switch wY {
	case 0:
		goto hr
	case 1:
		goto hs
	default:
		aO = 0
	}
o:
	if aO == 0 {
		goto ht
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(s)+176))
	w9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	l3 = l2
	l4 = w9
hu:
	xa = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	db = 0
	f6 = l3
	dc = xa
bs:
	l5 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if l5|base.B2i32(aM == 0) != 0 {
		bj = l5
		bY = f2
		aj = aM
		bk = db
		bZ = bU
		bl = dc
		goto ag
	}
	if d != 0 {
		l9 = db
		ma = dc
		goto bt
	}
	goto c
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	lK = 0
	wT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	lL = m.T0[wT].(func(*base.Module, int32, int32) int32)(m, lK, d)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	if lL == 0 {
		F = lK
		goto d
	}
	lM = *(*int32)(unsafe.Add(a, uint32(s)+176))
	wV = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = 0
	bi = wV
	f2 = lL
	bV = lN
	bW = lM
	V = lN
	goto af
hl:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 41
	lG = 0
	wR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	lH = m.T0[wR].(func(*base.Module, int32, int32) int32)(m, lG, d)
	a = m.M
	b = m.StepsLeft
	wS = m.ExcPending
	if wS != 0 {
		goto a
	}
	if lH == 0 {
		F = lG
		goto d
	}
	lI = *(*int32)(unsafe.Add(a, uint32(s)+176))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	if lJ|base.B2i32(aN == 0) != 0 {
		bi = lJ
		f2 = lH
		bV = bT
		bW = lI
		V = aN
		goto af
	}
	goto bu
hv:
	lE = *(*int32)(unsafe.Add(a, uint32(s)+176))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	if lF|base.B2i32(aN == 0) != 0 {
		bi = lF
		f2 = fZ
		bV = bT
		bW = lE
		V = aN
		goto af
	}
	if d != 0 {
		goto bu
	}
	goto c
hj:
	wO = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	m.StepsLeft = b - 1
	wP = Fn7540(m, wO)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	if wP != 0 {
		goto hv
	}
	goto hk
ag:
	if bj == 0 {
		aQ = bY
		bm = aj
		bn = bk
		bo = bZ
		bp = bl
		goto n
	}
	xi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if xi != 1 {
		aQ = bY
		bm = aj
		bn = bk
		bo = bZ
		bp = bl
		goto n
	}
	if bZ != 0 {
		goto hw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	f8 = 0
	me = 1
	if base.B2i32(aj == f8)|base.B2i32(b0 == aj) != 0 {
		aP = me
		goto p
	}
	if b0 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	xj = Fn6265(m, aj)
	a = m.M
	b = m.StepsLeft
	if xj <= 0 {
		aP = me
		goto p
	}
	f9 = f8
	ga = f8
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dd = Fn6266(m, aj, ga)
	a = m.M
	b = m.StepsLeft
	if dd == 0 {
		goto x
	}
	xk = *(*int32)(unsafe.Add(a, uint32(dd)))
	switch xk {
	case 0:
		goto hy
	case 1:
		goto hz
	default:
		aP = 0
	}
p:
	if aP == 0 {
		goto hA
	}
	xv = *(*int32)(unsafe.Add(a, uint32(s)+176))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+4))
	mr = xw
hB:
	xx = *(*int32)(unsafe.Add(a, uint32(mr)+4))
	aQ = bY
	bm = xx
	bn = bk
	bo = 0
	bp = bl
	goto n
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	mb = 0
	xe = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	mc = m.T0[xe].(func(*base.Module, int32, int32) int32)(m, mb, d)
	a = m.M
	b = m.StepsLeft
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	if mc == 0 {
		F = mb
		goto d
	}
	xg = *(*int32)(unsafe.Add(a, uint32(s)+176))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+4))
	md = 0
	bj = xh
	bY = mc
	aj = md
	bk = l9
	bZ = md
	bl = ma
	goto ag
ht:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	l6 = 0
	xb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	l7 = m.T0[xb].(func(*base.Module, int32, int32) int32)(m, l6, d)
	a = m.M
	b = m.StepsLeft
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	if l7 == 0 {
		F = l6
		goto d
	}
	f7 = 0
	xd = *(*int32)(unsafe.Add(a, uint32(s)+176))
	l8 = *(*int32)(unsafe.Add(a, uint32(xd)+4))
	if l8|base.B2i32(aM == f7) != 0 {
		bj = l8
		bY = l7
		aj = aM
		bk = f7
		bZ = bU
		bl = V
		goto ag
	}
	l9 = f7
	ma = V
	goto bt
hp:
	l3 = bW
	l4 = bi
	goto hu
w:
	aO = 0
	goto o
bv:
	m.StepsLeft = b - 1
	w1 = Fn6265(m, bX)
	a = m.M
	b = m.StepsLeft
	if w1 <= f4 {
		goto w
	}
	c9 = f4
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	da = Fn6266(m, bX, c9)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto w
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(da)))
	switch w2 {
	case 0:
		goto hD
	case 1:
		goto hE
	default:
		aO = 0
		goto o
	}
hs:
	lQ = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(lQ)+4))
	w0 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = w0
	lS = wZ
	goto bv
hr:
	lP = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	lR = lP
	lS = lP
	goto bv
bw:
	m.StepsLeft = b - 1
	w5 = Fn6619(m, lW, lS)
	a = m.M
	b = m.StepsLeft
	if 0 <= w5 {
		goto hF
	}
	l1 = c9 + 1
	m.StepsLeft = b - 1
	w8 = Fn6265(m, bX)
	a = m.M
	b = m.StepsLeft
	if l1 < w8 {
		c9 = l1
		goto hC
	}
	goto w
hE:
	lU = *(*int32)(unsafe.Add(a, uint32(da)+4))
	w3 = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	w4 = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = w4
	lW = w3
	goto bw
hD:
	lT = *(*int32)(unsafe.Add(a, uint32(da)+4))
	lV = lT
	lW = lT
	goto bw
hF:
	lX = 0
	m.StepsLeft = b - 1
	w6 = Fn6619(m, lV, lR)
	a = m.M
	b = m.StepsLeft
	if lX < w6 {
		aO = lX
		goto o
	}
	lY = 1
	lZ = f5 + lY
	m.StepsLeft = b - 1
	w7 = Fn6265(m, V)
	a = m.M
	b = m.StepsLeft
	if w7 <= lZ {
		aO = lY
		goto o
	}
	f4 = c9
	f5 = lZ
	goto hq
hA:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	gb = 0
	xy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	ms = m.T0[xy].(func(*base.Module, int32, int32) int32)(m, gb, d)
	a = m.M
	b = m.StepsLeft
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	if ms == 0 {
		F = gb
		goto d
	}
	aQ = ms
	bm = aj
	bn = bk
	bo = gb
	bp = bl
	goto n
hw:
	mr = bj
	goto hB
x:
	aP = 0
	goto p
bx:
	m.StepsLeft = b - 1
	xn = Fn6265(m, b0)
	a = m.M
	b = m.StepsLeft
	if xn <= f9 {
		goto x
	}
	de = f9
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	df = Fn6266(m, b0, de)
	a = m.M
	b = m.StepsLeft
	if df == 0 {
		goto x
	}
	xo = *(*int32)(unsafe.Add(a, uint32(df)))
	switch xo {
	case 0:
		goto hH
	case 1:
		goto hI
	default:
		aP = 0
		goto p
	}
hz:
	mg = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	xl = *(*int32)(unsafe.Add(a, uint32(mg)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = xm
	mi = xl
	goto bx
hy:
	mf = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	mh = mf
	mi = mf
	goto bx
by:
	m.StepsLeft = b - 1
	xr = Fn6619(m, mm, mi)
	a = m.M
	b = m.StepsLeft
	if 0 <= xr {
		goto hJ
	}
	mq = de + 1
	m.StepsLeft = b - 1
	xu = Fn6265(m, b0)
	a = m.M
	b = m.StepsLeft
	if mq < xu {
		de = mq
		goto hG
	}
	goto x
hI:
	mk = *(*int32)(unsafe.Add(a, uint32(df)+4))
	xp = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	xq = *(*int32)(unsafe.Add(a, uint32(mk)))
	ml = xq
	mm = xp
	goto by
hH:
	mj = *(*int32)(unsafe.Add(a, uint32(df)+4))
	ml = mj
	mm = mj
	goto by
hJ:
	mn = 0
	m.StepsLeft = b - 1
	xs = Fn6619(m, ml, mh)
	a = m.M
	b = m.StepsLeft
	if mn < xs {
		aP = mn
		goto p
	}
	mo = 1
	mp = ga + mo
	m.StepsLeft = b - 1
	xt = Fn6265(m, aj)
	a = m.M
	b = m.StepsLeft
	if xt <= mp {
		aP = mo
		goto p
	}
	f9 = de
	ga = mp
	goto hx
hm:
	mt = -1
	goto hn
he:
	mA = di
	goto hf
cN:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ap == 0 {
		goto bz
	}
	if ap == 0 {
		goto hK
	}
	xK = *(*int32)(unsafe.Add(a, uint32(ap)))
	mC = xK
hL:
	if mC <= 0 {
		goto bz
	}
	mD = 0
	if d == mD {
		aY = d
		aZ = ai
		a0 = mD
		goto q
	}
	if d == 0 {
		goto bA
	}
	xL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if xL != 0 {
		goto bA
	}
hM:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	aY = d
	aZ = ai
	a0 = 0
q:
	a1 = aY
	dH = aZ
	dI = a0
	goto cO
cL:
	mB = -1
	goto cM
J:
	m.StepsLeft = b - 1
	Fn6249(m, dF)
	a = m.M
	b = m.StepsLeft
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	aY = dE
	aZ = dG
	a0 = 0
	goto q
ah:
	m.StepsLeft = b - 1
	Fn6249(m, 0)
	a = m.M
	b = m.StepsLeft
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	aY = d
	aZ = ai
	a0 = 0
	goto q
bA:
	gh = 0
	if base.B2i32(ap == gh)|0 != 0 {
		b2 = gh
		goto bB
	}
	xM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if xM <= gh {
		b2 = 0
		goto bB
	}
	xN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	xO = *(*int32)(unsafe.Add(a, uint32(xN+0)))
	b2 = xO
bB:
	br = *(*int32)(unsafe.Add(a, uint32(b2)+172))
	if br == 0 {
		aY = d
		aZ = ai
		a0 = 1
		goto q
	}
	m.StepsLeft = b - 1
	xP = Fn7527(m, br)
	a = m.M
	b = m.StepsLeft
	if xP != 0 {
		goto bC
	}
	if d == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = b2
	mE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = mE
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 41
	xQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	xR = m.T0[xQ].(func(*base.Module, int32, int32) int32)(m, mE, d)
	a = m.M
	b = m.StepsLeft
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	if xR != 0 {
		goto bC
	}
	goto ah
bz:
	if d != 0 {
		goto hM
	}
	aY = d
	aZ = ai
	a0 = 0
	goto q
hK:
	mC = -1
	goto hL
bD:
	goto ah
bC:
	mF = 3498
	xT = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if mF != xT {
		goto hN
	}
hO:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = mF
	m.StepsLeft = b - 1
	dj = Fn6248(m, br)
	a = m.M
	b = m.StepsLeft
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	if dj == 0 {
		goto hP
	}
	m.StepsLeft = b - 1
	Fn6268(m, dj)
	a = m.M
	b = m.StepsLeft
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	gi = 1
	if ap == 0 {
		goto hQ
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	mH = xZ
hR:
	if gi < mH {
		goto hS
	}
	I = d
	cf = b2
	aX = dj
	nK = gi
	bx = ai
hT:
	gJ = *(*int32)(unsafe.Add(a, uint32(cf)+172))
	if gJ != 0 {
		goto hU
	}
hV:
	J = I
	K = 1
	L = aX
	N = bx
e:
	m.StepsLeft = b - 1
	Fn6249(m, L)
	a = m.M
	b = m.StepsLeft
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	aY = J
	aZ = N
	a0 = K
	goto q
hN:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 0
	goto hO
hP:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8603557)
	a = m.M
	b = m.StepsLeft
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	mG = 0
	m.StepsLeft = b - 1
	Fn11734(m, 34, 524303, mG, mG)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	if d == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 17
	goto bD
hQ:
	mH = -1
	goto hR
hS:
	k = d
	b3 = ap
	n = dj
	aq = gi
	G = ai
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = 0
	if base.B2i32(b3 == gj)|base.B2i32(aq < gj) != 0 {
		H = gj
		goto bE
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if x0 <= aq {
		H = 0
		goto bE
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	x2 = *(*int32)(unsafe.Add(a, uint32(x1+aq<<2)))
	H = x2
bE:
	x3 = *(*int32)(unsafe.Add(a, uint32(H)+172))
	m.StepsLeft = b - 1
	x4 = Fn7527(m, x3)
	a = m.M
	b = m.StepsLeft
	if x4 == 0 {
		goto hX
	}
hY:
	dk = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if dk == 0 {
		goto hZ
	}
	mM = 3498
	yk = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if mM != yk {
		goto h0
	}
h1:
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = mM
	yl = *(*int32)(unsafe.Add(a, uint32(H)+172))
	m.StepsLeft = b - 1
	Fn6268(m, yl)
	a = m.M
	b = m.StepsLeft
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	if n == 0 {
		goto h2
	}
	yn = *(*int32)(unsafe.Add(a, uint32(n)))
	mN = yn
h3:
	if mN <= 0 {
		goto y
	}
	bs = 0
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = 0
	if base.B2i32(n == gl)|base.B2i32(bs < gl) != 0 {
		bt = gl
		goto bF
	}
	yo = *(*int32)(unsafe.Add(a, uint32(n)))
	if yo <= bs {
		bt = 0
		goto bF
	}
	yp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yq = *(*int32)(unsafe.Add(a, uint32(yp+bs<<2)))
	bt = yq
bF:
	yr = *(*int32)(unsafe.Add(a, uint32(H)+172))
	m.StepsLeft = b - 1
	gm = Fn6258(m, yr, bt)
	a = m.M
	b = m.StepsLeft
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(H)+172))
	gp = 0
	if base.B2i32(gn == gp)|base.B2i32(gm < gp) != 0 {
		bu = gp
		goto bG
	}
	yt = *(*int32)(unsafe.Add(a, uint32(gn)))
	if yt <= gm {
		bu = 0
		goto bG
	}
	yu = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	yv = *(*int32)(unsafe.Add(a, uint32(yu+gm<<2)))
	bu = yv
bG:
	if bu == 0 {
		goto h5
	}
	mP = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	yB = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if yB&-2 != 2 {
		J = k
		K = mP
		L = n
		N = G
		goto e
	}
	yC = *(*int32)(unsafe.Add(a, uint32(bu)))
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	if yD&-2 != 2 {
		J = k
		K = mP
		L = n
		N = G
		goto e
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	yE = *(*int32)(unsafe.Add(a, uint32(mR)))
	if yE != 1 {
		goto ai
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	yF = *(*int32)(unsafe.Add(a, uint32(mS)))
	if yF != 0 {
		goto h6
	}
h7:
	m.StepsLeft = b - 1
	zw = Fn6267(m, n, bs, bu)
	a = m.M
	b = m.StepsLeft
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
ai:
	nH = bs + 1
	if n == 0 {
		goto h8
	}
	zB = *(*int32)(unsafe.Add(a, uint32(n)))
	nI = zB
h9:
	if nH < nI {
		bs = nH
		goto h4
	}
y:
	gI = aq + 1
	if b3 == 0 {
		goto ia
	}
	zC = *(*int32)(unsafe.Add(a, uint32(b3)))
	nJ = zC
ib:
	if gI < nJ {
		aq = gI
		goto hW
	}
	I = k
	cf = H
	aX = n
	nK = gI
	bx = G
	goto hT
hX:
	if k == 0 {
		dE = k
		dF = n
		dG = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 41
	mI = 0
	x5 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	x6 = m.T0[x5].(func(*base.Module, int32, int32) int32)(m, mI, k)
	a = m.M
	b = m.StepsLeft
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	if x6 == 0 {
		J = k
		K = mI
		L = n
		N = G
		goto e
	}
	goto hY
hZ:
	if n == 0 {
		goto ic
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(n)))
	mJ = x8
id:
	if mJ <= 0 {
		goto y
	}
	dl = 0
	b4 = dl
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = 0
	if base.B2i32(n == gk)|base.B2i32(b4 < gk) != 0 {
		dm = gk
		goto bH
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if x9 <= b4 {
		dm = 0
		goto bH
	}
	ya = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yb = *(*int32)(unsafe.Add(a, uint32(ya+b4<<2)))
	dm = yb
bH:
	yc = *(*int32)(unsafe.Add(a, uint32(dm)))
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	if yd&-2 != 2 {
		J = k
		K = dl
		L = n
		N = G
		goto e
	}
	ye = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	if yf == 0 {
		goto ig
	}
	if k == 0 {
		J = k
		K = dl
		L = n
		N = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 46
	yh = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	yi = m.T0[yh].(func(*base.Module, int32, int32) int32)(m, 0, k)
	a = m.M
	b = m.StepsLeft
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	if yi != 0 {
		goto y
	}
	J = k
	K = dl
	L = n
	N = G
	goto e
ic:
	mJ = -1
	goto id
ig:
	mK = b4 + 1
	if n == 0 {
		goto ih
	}
	yg = *(*int32)(unsafe.Add(a, uint32(n)))
	mL = yg
ii:
	if mL <= mK {
		goto y
	}
	b4 = mK
	goto ie
ih:
	mL = -1
	goto ii
h0:
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = 0
	goto h1
h2:
	mN = -1
	goto h3
h5:
	yw = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	if yx != 1 {
		goto ai
	}
	if k == 0 {
		dE = k
		dF = n
		dG = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 46
	mO = 0
	yy = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	yz = m.T0[yy].(func(*base.Module, int32, int32) int32)(m, mO, k)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	if yz != 0 {
		goto y
	}
	J = k
	K = mO
	L = n
	N = G
	goto e
ij:
	if k == 0 {
		dE = k
		dF = n
		dG = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 46
	nG = 0
	zy = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	zz = m.T0[zy].(func(*base.Module, int32, int32) int32)(m, nG, k)
	a = m.M
	b = m.StepsLeft
	zA = m.ExcPending
	if zA != 0 {
		goto a
	}
	if zz == 0 {
		J = k
		K = nG
		L = n
		N = G
		goto e
	}
	goto ai
h6:
	ar = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	as = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mQ)+8))
	if gq != 0 {
		goto ik
	}
	r = 0
il:
	gr = 0
	b5 = m.G0
	aR = b5 + -64
	m.G0 = aR
	mW = 1
	if base.B2i32(as == gr)|base.B2i32(ar == as) != 0 {
		ce = mW
		goto K
	}
	if ar == 0 {
		goto L
	}
	if as == 0 {
		goto im
	}
	yI = *(*int32)(unsafe.Add(a, uint32(as)))
	mX = yI
in:
	if mX <= 0 {
		ce = mW
		goto K
	}
	b6 = gr
	gs = gr
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = 0
	if base.B2i32(as == gt)|base.B2i32(b6 < gt) != 0 {
		az = gt
		goto bI
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if yJ <= b6 {
		az = 0
		goto bI
	}
	yK = *(*int32)(unsafe.Add(a, uint32(as)+4))
	yL = *(*int32)(unsafe.Add(a, uint32(yK+b6<<2)))
	az = yL
bI:
	bv = b5 + -48
	aS = 0
	if az == aS {
		aT = aS
		goto r
	}
	yM = *(*int32)(unsafe.Add(a, uint32(az)))
	switch yM {
	case 0:
		goto ip
	case 1:
		goto iq
	default:
		aT = aS
	}
r:
	if aT == 0 {
		goto L
	}
	if ar == 0 {
		goto ir
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	nd = y6
is:
	if nd <= gs {
		goto L
	}
	bw = gs
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = 0
	if base.B2i32(ar == gw)|base.B2i32(bw < gw) != 0 {
		aA = gw
		goto bJ
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if y7 <= bw {
		aA = 0
		goto bJ
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	y9 = *(*int32)(unsafe.Add(a, uint32(y8+bw<<2)))
	aA = y9
bJ:
	aU = b5 + -16
	ca = b5 + -32
	aV = 0
	if aA == aV {
		aW = aV
		goto s
	}
	za = *(*int32)(unsafe.Add(a, uint32(aA)))
	switch za {
	case 0:
		goto iu
	case 1:
		goto iv
	default:
		aW = aV
	}
s:
	if aW == 0 {
		goto L
	}
	gz = 0
	if r == gz {
		gD = gz
		goto bK
	}
	gA = ca
	gB = aR
	nt = r
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if nu == nv {
		goto ix
	}
	gD = nu - nv
bK:
	if 0 <= gD {
		goto iy
	}
	nE = bw + 1
	if ar == 0 {
		goto iz
	}
	zv = *(*int32)(unsafe.Add(a, uint32(ar)))
	nF = zv
iA:
	if nE < nF {
		bw = nE
		goto it
	}
L:
	ce = 0
K:
	m.G0 = aR - -64
	if ce == 0 {
		goto ij
	}
	goto h7
ik:
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+1)))
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	mT = yG | yH<<8
	if mT == 2 {
		goto iB
	}
	mU = 0
iC:
	if mT == 1 {
		goto iD
	}
	mV = mU
iE:
	r = mV
	goto il
iB:
	mU = 16
	goto iC
iD:
	mV = 4
	goto iE
im:
	mX = -1
	goto in
M:
	nc = r - b9
	if nc != 0 {
		goto iF
	}
iG:
	aT = 1
	goto r
bL:
	na = *(*int32)(unsafe.Add(a, uint32(gu)))
	if gv == 0 {
		b9 = na
		goto M
	}
	nb = aR + na - 1
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(nb))))
	y4 = y3 | int32(base.Ui32(int32(255))>>(uint(8-gv)%32))
	*(*uint8)(unsafe.Add(a, uint32(nb))) = uint8(y4)
	y5 = *(*int32)(unsafe.Add(a, uint32(gu)))
	b9 = y5
	goto M
iq:
	yU = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(yU)))
	dr = *(*int32)(unsafe.Add(a, uint32(b8)))
	if uint32(r) < uint32(dr) {
		aT = aS
		goto r
	}
	m4 = 0
	if dr == m4 {
		ds = m4
		goto bM
	}
	if dr != 0 {
		goto iH
	}
iI:
	m5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	yW = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	m6 = yW & 7
	if m6 == 0 {
		ds = m5
		goto bM
	}
	m7 = bv + m5 - 1
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	yY = yX & (int32(-256) >> (uint(8-m6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m7))) = uint8(yY)
	yZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	ds = yZ
bM:
	m8 = r - ds
	if m8 != 0 {
		goto iJ
	}
iK:
	y0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(y0)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(r) < uint32(du) {
		aT = aS
		goto r
	}
	m9 = 0
	if du == m9 {
		b9 = m9
		goto M
	}
	if du != 0 {
		goto iL
	}
iM:
	y2 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	gu = dt
	gv = y2 & 7
	goto bL
ip:
	b7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(r) < uint32(dn) {
		aT = aS
		goto r
	}
	mY = 0
	if dn == mY {
		do = mY
		goto bN
	}
	if dn != 0 {
		goto iN
	}
iO:
	mZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	yO = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	m0 = yO & 7
	if m0 == 0 {
		do = mZ
		goto bN
	}
	m1 = bv + mZ - 1
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(m1))))
	yQ = yP & (int32(-256) >> (uint(8-m0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m1))) = uint8(yQ)
	yR = *(*int32)(unsafe.Add(a, uint32(b7)))
	do = yR
bN:
	m2 = r - do
	if m2 != 0 {
		goto iP
	}
iQ:
	dp = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if uint32(r) < uint32(dq) {
		aT = aS
		goto r
	}
	m3 = 0
	if dq == m3 {
		b9 = m3
		goto M
	}
	if dq != 0 {
		goto iR
	}
iS:
	yT = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	gu = dp
	gv = yT & 7
	goto bL
iN:
	yN = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	base.MemoryCopy(m, bv, yN, dn)
	goto iO
iP:
	base.MemoryFill(m, bv+do, int32(0), m2)
	goto iQ
iR:
	yS = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	base.MemoryCopy(m, aR, yS, dq)
	goto iS
iH:
	yV = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	base.MemoryCopy(m, bv, yV, dr)
	goto iI
iJ:
	base.MemoryFill(m, bv+ds, int32(0), m8)
	goto iK
iL:
	y1 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	base.MemoryCopy(m, aR, y1, du)
	goto iM
iF:
	base.MemoryFill(m, b9+aR, int32(255), nc)
	goto iG
ir:
	nd = -1
	goto is
N:
	ns = r - cd
	if ns != 0 {
		goto iT
	}
iU:
	aW = 1
	goto s
bO:
	nq = *(*int32)(unsafe.Add(a, uint32(gx)))
	if gy == 0 {
		cd = nq
		goto N
	}
	nr = ca + nq - 1
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	zs = zr | int32(base.Ui32(int32(255))>>(uint(8-gy)%32))
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(zs)
	zt = *(*int32)(unsafe.Add(a, uint32(gx)))
	cd = zt
	goto N
iv:
	zi = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(zi)))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if uint32(r) < uint32(dz) {
		aW = aV
		goto s
	}
	nk = 0
	if dz == nk {
		dA = nk
		goto bP
	}
	if dz != 0 {
		goto iV
	}
iW:
	nl = *(*int32)(unsafe.Add(a, uint32(cc)))
	zk = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	nm = zk & 7
	if nm == 0 {
		dA = nl
		goto bP
	}
	nn = aU + nl - 1
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(nn))))
	zm = zl & (int32(-256) >> (uint(8-nm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(zm)
	zn = *(*int32)(unsafe.Add(a, uint32(cc)))
	dA = zn
bP:
	no = r - dA
	if no != 0 {
		goto iX
	}
iY:
	zo = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(zo)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if uint32(r) < uint32(dC) {
		aW = aV
		goto s
	}
	np = 0
	if dC == np {
		cd = np
		goto N
	}
	if dC != 0 {
		goto iZ
	}
i0:
	zq = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	gx = dB
	gy = zq & 7
	goto bO
iu:
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if uint32(r) < uint32(dv) {
		aW = aV
		goto s
	}
	ne = 0
	if dv == ne {
		dw = ne
		goto bQ
	}
	if dv != 0 {
		goto i1
	}
i2:
	nf = *(*int32)(unsafe.Add(a, uint32(cb)))
	zc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ng = zc & 7
	if ng == 0 {
		dw = nf
		goto bQ
	}
	nh = aU + nf - 1
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	ze = zd & (int32(-256) >> (uint(8-ng) % 32))
	*(*uint8)(unsafe.Add(a, uint32(nh))) = uint8(ze)
	zf = *(*int32)(unsafe.Add(a, uint32(cb)))
	dw = zf
bQ:
	ni = r - dw
	if ni != 0 {
		goto i3
	}
i4:
	dx = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if uint32(r) < uint32(dy) {
		aW = aV
		goto s
	}
	nj = 0
	if dy == nj {
		cd = nj
		goto N
	}
	if dy != 0 {
		goto i5
	}
i6:
	zh = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	gx = dx
	gy = zh & 7
	goto bO
i1:
	zb = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	base.MemoryCopy(m, aU, zb, dv)
	goto i2
i3:
	base.MemoryFill(m, aU+dw, int32(0), ni)
	goto i4
i5:
	zg = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	base.MemoryCopy(m, ca, zg, dy)
	goto i6
iV:
	zj = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	base.MemoryCopy(m, aU, zj, dz)
	goto iW
iX:
	base.MemoryFill(m, aU+dA, int32(0), no)
	goto iY
iZ:
	zp = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	base.MemoryCopy(m, ca, zp, dC)
	goto i0
iT:
	base.MemoryFill(m, cd+ca, int32(255), ns)
	goto iU
ix:
	gC = 1
	nw = nt - gC
	if nw != 0 {
		gA = gA + gC
		gB = gB + gC
		nt = nw
		goto iw
	}
	gD = gz
	goto bK
iy:
	dD = 0
	if r == dD {
		gH = dD
		goto bR
	}
	gE = aU
	gF = b5 + -48
	nx = r
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if ny == nz {
		goto i8
	}
	gH = ny - nz
bR:
	if 0 < gH {
		ce = dD
		goto K
	}
	nB = 1
	nC = b6 + nB
	if as == 0 {
		goto i9
	}
	zu = *(*int32)(unsafe.Add(a, uint32(as)))
	nD = zu
ja:
	if nD <= nC {
		ce = nB
		goto K
	}
	b6 = nC
	gs = bw
	goto io
i8:
	gG = 1
	nA = nx - gG
	if nA != 0 {
		gE = gE + gG
		gF = gF + gG
		nx = nA
		goto i7
	}
	gH = dD
	goto bR
i9:
	nD = -1
	goto ja
iz:
	nF = -1
	goto iA
h8:
	nI = -1
	goto h9
ia:
	nJ = -1
	goto ib
hU:
	if gJ == 0 {
		goto jb
	}
	zD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	nL = zD
jc:
	if nL <= 0 {
		J = I
		K = 1
		L = aX
		N = bx
		goto e
	}
	gK = 0
	cg = gK
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(cf)+172))
	gM = 0
	if base.B2i32(gL == gM)|base.B2i32(cg < gM) != 0 {
		ch = gM
		goto bS
	}
	zE = *(*int32)(unsafe.Add(a, uint32(gL)))
	if zE <= cg {
		ch = 0
		goto bS
	}
	zF = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(zF+cg<<2)))
	ch = zG
bS:
	zH = *(*int32)(unsafe.Add(a, uint32(ch)))
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	if zI&-2 != 2 {
		J = I
		K = gK
		L = aX
		N = bx
		goto e
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	if zK != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	zL = Fn6258(m, aX, ch)
	a = m.M
	b = m.StepsLeft
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	if zL < 0 {
		goto aj
	}
	if I == 0 {
		J = I
		K = gK
		L = aX
		N = bx
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I)+100)) = cf
	*(*int32)(unsafe.Add(a, uint32(I)+92)) = nK
	*(*int32)(unsafe.Add(a, uint32(I)+96)) = 46
	zN = *(*int32)(unsafe.Add(a, uint32(I)+28))
	m.StepsLeft = b - 1
	zO = m.T0[zN].(func(*base.Module, int32, int32) int32)(m, 0, I)
	a = m.M
	b = m.StepsLeft
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	if zO != 0 {
		goto aj
	}
	dE = I
	dF = aX
	dG = bx
	goto J
jb:
	nL = -1
	goto jc
aj:
	nM = cg + 1
	nN = *(*int32)(unsafe.Add(a, uint32(cf)+172))
	if nN == 0 {
		goto je
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = zQ
jf:
	if nM < nO {
		cg = nM
		goto jd
	}
	goto hV
je:
	nO = -1
	goto jf
}
func Fn14519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, oC, aM, oD, bc, dM, oE, oF, bd, dN, oG, hV, oH, aN, hW, oI int32
	var bT, oJ, oK, oL, w, oM, at, oN, dO, hX, dP, h, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int32
	var dQ, o8, p, bU, bV, hY, dR, o9, dS, hZ, dT, dU, pa, h0, pb, h1 int32
	var be, dV, B, dW, dX, C, h2, bW, bf, dY, h3, dZ, d0, h4, pc, h5 int32
	var h6, h7, bg, R, pd, pe, bh, S, bX, d1, bY, h8, d2, h9, d3, ia int32
	var d4, ib, d5, ic, id, ie, ig, bi, bj, af, pf, pg, T, bk, bZ, d6 int32
	var b0, ih, d7, ii, d8, ij, d9, ik, ea, il, im, in, io, bl, au, bm int32
	var ph, ip, iq, ir, eb, ec, is, it, b1, pi, pj, iu, ed, iv, ee, ef int32
	var eg, b2, iw, eh, ei, ej, bn, ix, pk, iy, iz, pl, iA, pm, pn, po int32
	var pp, ek, iB, iC, pq, iD, el, em, en, eo, ep, eq, er, es, et, eu int32
	var b3, ev, b4, ew, ex, ey, ez, eA, eB, eC, eD, pr, l, x, D, iE int32
	var iF, iG, d, i, iH, c, eE, y, iI, iJ, iK, iL, iM, iN, iO, b5 int32
	var ps, iP, pt, b6, pu, pv, pw, px, f, U, iQ, iR, b7, py, pz, eF int32
	var eG, pA, eH, pB, b8, b9, pC, pD, pE, pF, ca, cb, bo, iS, iT, iU int32
	var E, F, iV, cc, cd, iW, ce, iX, cf, iY, cg, iZ, eI, ch, ci, cj int32
	var ck, cl, i0, i1, i2, i3, i4, pG, pH, eJ, pI, pJ, i5, pK, pL, pM int32
	var eK, eL, pN, i6, i7, pO, pP, pQ, pR, eM, eN, pS, pT, pU, eO, i8 int32
	var i9, cm, eP, ja, cn, G, pV, s, co, jb, jc, pW, pX, bp, jd, je int32
	var jf, pY, cp, aO, eQ, jg, cq, pZ, jh, ji, p0, jj, jk, p1, p2, p3 int32
	var p4, p5, p6, jl, p7, n, p8, p9, o, qa, qb, eR, jm, jn, cr, t int32
	var bq, j, jo, av, z, br, bs, eS, jp, eT, jq, jr, js, jt, ju, bt int32
	var jv, cs, aw, jw, bu, V, jx, W, eU, ct, eV, jy, eW, cu, qc, cv int32
	var aP, eX, eY, eZ, e0, cw, cx, jz, e1, qd, e2, jA, e3, e4, qe, jB int32
	var qf, jC, bv, e5, cy, cz, jD, e6, qg, e7, jE, e8, e9, qh, jF, qi int32
	var jG, bw, fa, cA, cB, jH, fb, qj, fc, jI, fd, fe, qk, jJ, ql, jK int32
	var bx, ff, ag, jL, fg, jM, fh, fi, fj, cC, jN, fk, fl, fm, jO, fn int32
	var fo, fp, cD, jP, fq, fr, fs, jQ, ft, fu, fv, cE, jR, fw, fx, jS int32
	var by, jT, jU, jV, qm, qn, qo, qp, jW, cF, fy, jX, jY, jZ, j0, fz int32
	var j1, j2, j3, j4, fA, j5, j6, j7, j8, j9, fB, ka, ah, ax, ai, bz int32
	var qq, fC, cG, cH, fD, kb, fE, kc, kd, fF, cI, fG, cJ, ke, kf, kg int32
	var fH, fI, cK, kh, fJ, ki, kj, fK, aj, ay, kk, kl, km, cL, kn, ko int32
	var kp, fL, kq, kr, fM, cM, ks, kt, fN, fO, fP, ku, kv, kw, kx, cN int32
	var aQ, qr, qs, ky, qt, fQ, kz, ak, kA, cO, kB, cP, kC, kD, kE, fR int32
	var kF, fS, kG, cQ, fT, kH, kI, kJ, kK, qu, qv, fU, qw, fV, qx, kL int32
	var qy, fW, fX, kM, kN, fY, qz, kO, fZ, cR, kP, qA, f0, kQ, al, kR int32
	var cS, kS, cT, kT, kU, kV, f1, kW, f2, kX, cU, f3, kY, kZ, k0, k1 int32
	var qB, qC, f4, qD, f5, qE, k2, qF, f6, f7, k3, k4, f8, qG, k5, f9 int32
	var cV, qH, k6, ga, qI, k7, cW, H, qJ, qK, qL, gb, qM, k8, qN, gc int32
	var k9, qO, gd, la, lb, qP, ge, lc, az, aR, cX, ld, le, lf, gf, lg int32
	var lh, gg, cY, li, gh, cZ, c0, gi, lj, lk, ll, lm, qQ, qR, ln, c1 int32
	var qS, am, I, qT, lo, lp, lq, gj, lr, ls, lt, gk, lu, gl, lv, gm int32
	var lw, lx, aA, aS, c2, ly, lz, lA, gn, lB, lC, gp, c3, lD, gq, c4 int32
	var c5, gr, lE, lF, lG, lH, lI, an, X, gs, lJ, gt, bA, gu, qU, lK int32
	var gv, qV, lL, lM, c6, lN, lO, lP, gw, lQ, lR, gx, c7, lS, lT, gy int32
	var gz, gA, lU, lV, lW, lX, qW, c8, c9, da, lY, J, lZ, ma, mb, bB int32
	var gB, mc, qX, md, qY, me, qZ, mf, mg, q0, q1, q2, mh, mi, mj, gC int32
	var mk, ml, mm, gD, mn, gE, mo, gF, mp, mq, aB, aT, db, mr, ms, mt int32
	var gG, mu, mv, gH, dc, mw, gI, dd, de, gJ, mx, my, mz, mA, df, q3 int32
	var dg, mB, mC, mD, gK, mE, mF, gL, dh, mG, gM, di, dj, gN, mH, mI int32
	var mJ, mK, mL, mM, aU, aV, aW, mN, aX, aY, aC, gO, K, q4, ao, q5 int32
	var k, aD, u, q6, gP, mO, dk, bC, dl, aZ, mP, mQ, gQ, mR, q7, mS int32
	var q8, q9, ra, mT, mU, mV, mW, mX, rb, mY, mZ, m0, gR, m1, gS, gT int32
	var rc, dm, rd, gU, dn, do, gV, gW, re, bD, rf, rg, m2, gX, gY, Y int32
	var rh, ri, m3, rj, rk, dp, bE, bF, dq, rl, m4, m5, m6, dr, rm, m7 int32
	var m8, m9, na, nb, rn, ro, rp, a0, nc, nd, rq, rr, rs, ne, rt, nf int32
	var ru, rv, rw, aE, ng, nh, rx, a1, ni, aF, a2, bG, ap, aG, a3, Z int32
	var aa, aH, aI, gZ, g0, ry, nj, a4, rz, rA, nk, nl, rB, nm, g1, rC int32
	var nn, no, g2, rD, g3, ds, g4, rE, rF, g5, g6, rG, rH, np, g7, rI int32
	var g8, rJ, dt, rK, g9, nq, nr, ns, nt, ha, hb, hc, hd, rL, he, hf int32
	var rM, rN, rO, rP, du, nu, a5, bH, dv, nv, hg, nw, rQ, nx, hh, ab int32
	var rR, rS, A, rT, rU, rV, ny, nz, nA, rW, rX, rY, rZ, hi, r0, r1 int32
	var nB, r2, r3, nC, r4, r5, g, bI, aJ, bJ, a6, r6, nD, r7, r8, q int32
	var r9, nE, nF, sa, nG, sb, sc, sd, se, hj, sf, sg, sh, si, sj, sk int32
	var sl, nH, sm, sn, ac, nI, so, sp, sq, sr, ss, ad, hk, hl, dw, hm int32
	var nJ, nK, st, su, sv, sw, nL, dx, sx, nM, hn, bK, ho, sy, sz, hp int32
	var aK, sA, sB, nN, dy, sC, sD, dz, nO, sE, sF, sG, sH, nP, nQ, sI int32
	var aL, a7, nR, bL, nS, hq, dA, dB, hr, a8, dC, hs, ht, sJ, sK, hu int32
	var sL, sM, hv, nT, dD, hw, bM, hx, sN, sO, hy, nU, aq, sP, nV, sQ int32
	var hz, nW, nX, sR, sS, sT, sU, hA, sV, nY, sW, sX, sY, sZ, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, s0, s1, s2, nZ, s3, s4, s5, s6, s7 int32
	var s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, n0, bN, L, n1, n2 int32
	var n3, n4, dE, bO, bP, hK, n5, n6, n7, hL, hM, hN, r, v, tj, n8 int32
	var a9, ba, ae, tk, N, O int32
	var tl, dF, dG, tm, tn, to, tp, P, tq, dH, dI, tr, ts, tt, tu, Q float64
	var n9, tv, bb, hO, hP, hQ, hR, hS, oa, ar, as, ob, oc, bQ, bR, dJ float64
	var od, oe, of, og, dK, oh, oi, oj, ok, dL, ol, om, on, oo, op, oq float64
	var or, os float64
	var tw, tx, ty, tz, ot, ou, ov, ow, hT, tA, tB, ox, hU, oy, oz, tC int64
	var oA, oB, tD, bS, tE, tF, tG, tH, tI int64
	_, _, _, _, _, _ = pn, pL, pQ, rl, rm, s3
	e = 0
	oC = m.G0
	aM = oC - 96
	m.G0 = aM
	oD = m.G0
	bc = oD - 16
	m.G0 = bc
	dM = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32)) & 2147483647
	if uint32(dM) <= 1072243195 {
		goto bg
	}
	if 2146435072 <= uint32(dM) {
		P = base.F64_sub(l5, l5)
		goto h
	}
	m.StepsLeft = b - 1
	oE = Fn18495(m, l5, bc)
	a = m.M
	b = m.StepsLeft
	dF = *(*float64)(unsafe.Add(a, uint32(bc)+8))
	dG = *(*float64)(unsafe.Add(a, uint32(bc)))
	switch oE&3 - 1 {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	}
	m.StepsLeft = b - 1
	tm = Fn18494(m, dG, dF)
	a = m.M
	b = m.StepsLeft
	P = tm
h:
	m.G0 = bc + 16
	oF = m.G0
	bd = oF - 16
	m.G0 = bd
	dN = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32)) & 2147483647
	if uint32(dN) <= 1072243195 {
		goto bk
	}
	if 2146435072 <= uint32(dN) {
		goto bl
	}
	m.StepsLeft = b - 1
	oG = Fn18495(m, l5, bd)
	a = m.M
	b = m.StepsLeft
	dH = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	dI = *(*float64)(unsafe.Add(a, uint32(bd)))
	switch oG&3 - 1 {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	default:
	}
	m.StepsLeft = b - 1
	tr = Fn18496(m, dI, dH, 1)
	a = m.M
	b = m.StepsLeft
	Q = tr
i:
	m.G0 = bd + 16
	hV = 0
	if l0 == hV {
		aN = hV
		goto af
	}
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if oH != 0 {
		aN = 1
		goto af
	}
	aN = base.B2i32(uint32(l2+255) < 511)
af:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = hW
	n9 = float64(1.05)
	if l9 == hW {
		bb = n9
		goto ag
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	if oI&1 == 0 {
		bb = n9
		goto ag
	}
	tv = *(*float64)(unsafe.Add(a, uint32(l9)+8))
	bb = tv
ag:
	m.StepsLeft = b - 1
	bT = Fn13594(m, 32, 9429, 9430, 9431)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, _consts[11]))
	if oK != 0 {
		l = l0
		x = l1
		D = l2
		iE = l3
		hS = l4
		oa = bb
		iF = l6
		iG = l7
		d = l8
		i = l9
		iH = e
		c = aM
		eE = e
		y = bT
		iI = e
		iJ = e
		iK = e
		iL = e
		iM = e
		iN = e
		iO = e
		b5 = aN
		ar = P
		as = Q
		goto ah
	}
	oL = *(*int32)(unsafe.Add(a, _consts[11]))
	if oL != 0 {
		el = l0
		em = l1
		en = l2
		eo = l3
		hO = l4
		hP = bb
		ep = l6
		eq = l7
		er = l8
		es = l9
		et = e
		eu = e
		b3 = aM
		ev = e
		b4 = bT
		ew = e
		ex = e
		ey = e
		ez = e
		eA = e
		eB = e
		eC = e
		eD = aN
		hQ = P
		hR = Q
		goto N
	}
	m.StepsLeft = b - 1
	w = Fn18597(m, 16)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto bp
	}
bq:
	if w == 0 {
		iB = 7
		goto ai
	}
	if w != 0 {
		goto br
	}
	dP = 6
bs:
	if dP != 0 {
		goto bt
	}
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	Fn13664(m, h, 11244992)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11256824)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11259032)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11261296)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11265984)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11268296)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11268432)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11268744)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11269728)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11270328)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11270924)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11272980)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11335680)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11335852)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11336080)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11337988)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11338096)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11338180)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11338264)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13664(m, h, 11338388)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
bu:
	dQ = *(*int32)(unsafe.Add(a, _consts[12]))
	o8 = m.G0
	p = o8 - 432
	m.G0 = p
	bU = 8798164
	bV = 0
	m.StepsLeft = b - 1
	Fn18423(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hY = Fn18577(m, bU, 61)
	a = m.M
	b = m.StepsLeft
	if bU == hY {
		goto bv
	}
	dR = hY - bU
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[13]))))
	if o9 != 0 {
		be = bV
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, _consts[14]))
	if dS == 0 {
		be = bV
		goto v
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if hZ == 0 {
		be = bV
		goto v
	}
	dT = hZ
	dU = dS + 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pa = Fn18587(m, bU, dT, dR)
	a = m.M
	b = m.StepsLeft
	if pa == 0 {
		goto bx
	}
by:
	h1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if h1 != 0 {
		dT = h1
		dU = dU + 4
		goto bw
	}
	be = bV
v:
	dV = be
bz:
	if dV == 0 {
		goto e
	}
	B = dV
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch dW {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bB
	case 9:
		ek = B
		goto aj
	default:
	}
	if dW == 32 {
		ek = B
		goto aj
	}
bB:
	dX = dW
	C = 0
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = dX & 255
	if base.B2i32(h2 == 0)|base.B2i32(h2 == 58) != 0 {
		goto bD
	}
	bW = p + 288 + C
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(dX)
	bf = B + C
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bf+1))))
	h3 = 0
	if base.B2i32(dY == h3)|base.B2i32(dY == 58) == h3 {
		goto bE
	}
	h5 = C + 1
	bg = h5
	R = h5 + B
w:
	pd = 0
	*(*uint8)(unsafe.Add(a, uint32(p+288+bg))) = uint8(pd)
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(B == R)|base.B2i32(pe != 58) != 0 {
		goto e
	}
	bh = 1
	S = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = S + R
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if base.B2i32(d1 == 0)|base.B2i32(d1 == 61) != 0 {
		goto bG
	}
	bY = p + 144 + S
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(d1)
	h8 = bX + 2
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if base.B2i32(d2 == 0)|base.B2i32(d2 == 61) != 0 {
		goto bH
	}
	*(*uint8)(unsafe.Add(a, uint32(bY+1))) = uint8(d2)
	h9 = bX + 3
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	if base.B2i32(d3 == 0)|base.B2i32(d3 == 61) != 0 {
		goto bI
	}
	*(*uint8)(unsafe.Add(a, uint32(bY+2))) = uint8(d3)
	ia = bX + 4
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ia))))
	if base.B2i32(d4 == 0)|base.B2i32(d4 == 61) != 0 {
		goto bJ
	}
	*(*uint8)(unsafe.Add(a, uint32(bY+3))) = uint8(d4)
	ib = 4
	d5 = S + ib
	if d5 != 128 {
		bh = bh + ib
		S = d5
		goto bF
	}
	bi = 129
	bj = 128
	af = d5 + R + 1
x:
	pf = 0
	*(*uint8)(unsafe.Add(a, uint32(p+144+bj))) = uint8(pf)
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if base.B2i32(bi == 1)|base.B2i32(pg != 61) != 0 {
		goto e
	}
	T = 0
	bk = 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = T + af
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+1))))
	switch d6 {
	case 0, 9:
		goto ak
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bL
	default:
	}
	if d6 == 32 {
		goto ak
	}
bL:
	b0 = T + p
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(d6)
	ih = bZ + 2
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	switch d7 {
	case 0, 9:
		goto al
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bM
	default:
	}
	if d7 == 32 {
		goto al
	}
bM:
	*(*uint8)(unsafe.Add(a, uint32(b0+1))) = uint8(d7)
	ii = bZ + 3
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	switch d8 {
	case 0, 9:
		goto am
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bN
	default:
	}
	if d8 == 32 {
		goto am
	}
bN:
	*(*uint8)(unsafe.Add(a, uint32(b0+2))) = uint8(d8)
	ij = bZ + 4
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	switch d9 {
	case 0, 9:
		goto an
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bO
	default:
	}
	if d9 == 32 {
		goto an
	}
bO:
	*(*uint8)(unsafe.Add(a, uint32(b0+3))) = uint8(d9)
	ik = 4
	ea = T + ik
	if ea != 128 {
		T = ea
		bk = bk + ik
		goto bK
	}
	bl = 128
	au = ea + af + 1
	bm = 129
y:
	ph = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+p))) = uint8(ph)
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch ip {
	case 0, 9:
		goto bP
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto e
	default:
	}
	if ip != 32 {
		goto e
	}
bP:
	if bm == 1 {
		goto e
	}
	iq = p + 288
	ir = p + 144
	if dQ == 0 {
		goto j
	}
	eb = 0
	if base.B2i32(p == eb)|(base.B2i32(iq == eb)|base.B2i32(ir == eb)) != 0 {
		goto j
	}
	ec = dQ + 20
	is = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	it = ec + is<<2
	if is == 0 {
		bn = ec
		goto ao
	}
	b1 = ec
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b1)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	iu = *(*int32)(unsafe.Add(a, uint32(pj)+8))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if base.B2i32(ed == 0)|base.B2i32(ed != iv) != 0 {
		eh = ed
		ei = iv
		goto ap
	}
	ee = iu + 1
	ef = p + 289
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if b2 == 0 {
		eh = b2
		ei = eg
		goto ap
	}
	iw = 1
	if b2 == eg {
		ee = ee + iw
		ef = ef + iw
		goto bR
	}
	eh = b2
	ei = eg
ap:
	if eh-ei == 0 {
		bn = b1
		goto ao
	}
	ej = b1 + 4
	if uint32(ej) < uint32(it) {
		b1 = ej
		goto bQ
	}
	bn = ej
ao:
	if bn == it {
		goto j
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bn)))
	pk = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(pk)+32))
	if iy == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	iz = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, ix, 8498048)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	if iz == 0 {
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	if iA == 0 {
		goto j
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.StepsLeft = b - 1
	pn = m.T0[iA].(func(*base.Module, int32, int32, int32, int32) int32)(m, pm, ir, p, 1)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
j:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if pp == 0 {
		goto e
	}
	ek = au
aj:
	B = ek + 1
	goto bA
bg:
	if uint32(dM) < 1044816030 {
		P = float64(1)
		goto h
	}
	m.StepsLeft = b - 1
	tl = Fn18494(m, l5, float64(0))
	a = m.M
	b = m.StepsLeft
	P = tl
	goto h
bj:
	m.StepsLeft = b - 1
	tp = Fn18496(m, dG, dF, 1)
	a = m.M
	b = m.StepsLeft
	P = tp
	goto h
bi:
	m.StepsLeft = b - 1
	to = Fn18494(m, dG, dF)
	a = m.M
	b = m.StepsLeft
	P = base.F64_neg(to)
	goto h
bh:
	m.StepsLeft = b - 1
	tn = Fn18496(m, dG, dF, 1)
	a = m.M
	b = m.StepsLeft
	P = base.F64_neg(tn)
	goto h
bk:
	if uint32(dN) < 1045430272 {
		Q = l5
		goto i
	}
	m.StepsLeft = b - 1
	tq = Fn18496(m, l5, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	Q = tq
	goto i
bl:
	Q = base.F64_sub(l5, l5)
	goto i
bo:
	m.StepsLeft = b - 1
	tu = Fn18494(m, dI, dH)
	a = m.M
	b = m.StepsLeft
	Q = base.F64_neg(tu)
	goto i
bn:
	m.StepsLeft = b - 1
	tt = Fn18496(m, dI, dH, 1)
	a = m.M
	b = m.StepsLeft
	Q = base.F64_neg(tt)
	goto i
bm:
	m.StepsLeft = b - 1
	ts = Fn18494(m, dI, dH)
	a = m.M
	b = m.StepsLeft
	Q = ts
	goto i
a:
	m.StepsLeft = b
	return 0
d:
	m.G0 = N + 96
	m.StepsLeft = b
	return O
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iE
	if i != 0 {
		goto bS
	}
	iP = iH
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 13707876
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iP
	pt = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	b6 = Fn13596(m, pt, c+44)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	if b6 == 0 {
		goto bU
	}
	f = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if i == 0 {
		goto bV
	}
	iR = 96
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b7&4 != 0 {
		goto bW
	}
	eF = iR
	eG = iR
bX:
	if b7&16 != 0 {
		goto bY
	}
bZ:
	if b7&2 != 0 {
		goto b0
	}
	eH = eE
b1:
	if b7&128 == 0 {
		ca = eF
		cb = eG
		bo = eH
		goto aq
	}
	pB = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	m.StepsLeft = b - 1
	b8 = Fn18585(m, pB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b9 = Fn5026(m, b8+1)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = b9
	if b9 == 0 {
		goto b2
	}
	if b8 != 0 {
		goto b3
	}
b4:
	pF = 0
	*(*uint8)(unsafe.Add(a, uint32(b9+b8))) = uint8(pF)
	ca = eF
	cb = eG
	bo = eH
aq:
	ob = float64(65536)
	iS = base.I32_trunc_sat_f64_s(base.F64_mul(ar, ob))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = iS
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iS
	iT = base.I32_trunc_sat_f64_s(base.F64_mul(as, ob))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iT
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = iU - iT
	E = c + 56
	if f == iU {
		goto ar
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+128))
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = iV
	if E == iV {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cd = 31
	iW = cc >> (uint(cd) % 32)
	ce = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iX = ce >> (uint(cd) % 32)
	cf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iY = cf >> (uint(cd) % 32)
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	iZ = cg >> (uint(cd) % 32)
	eI = cc ^ iW - iW | (ce ^ iX - iX | (cf ^ iY - iY | (cg ^ iZ - iZ)))
	if eI <= 0 {
		goto as
	}
	if 32768 <= uint32(eI) {
		goto b5
	}
	ci = cg
	cj = cf
	ck = ce
	cl = cc
b6:
	i0 = 0
	i1 = cj * ck
	i2 = ci * cl
	i3 = i2 - i1
	if i3 < i0 {
		goto b7
	}
	i4 = i3
b8:
	if uint32(int32(uint32(ck*ck+cl*cl+cj*cj+ci*ci)>>5)) < uint32(i4) {
		goto b9
	}
as:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(F))) = 65536
	eJ = F
ca:
	pI = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if pI != 65536 {
		goto at
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	if pJ == 65536 {
		i5 = 2
		goto cb
	}
at:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 1
	i5 = 3
cb:
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	pK = *(*int32)(unsafe.Add(a, uint32(F+16)+4))
	if pK == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = i5
ar:
	m.StepsLeft = b - 1
	pL = Fn13645(m, f, c+36)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eK == 0 {
		goto O
	}
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if eL == 0 {
		goto O
	}
	pN = *(*int32)(unsafe.Add(a, uint32(eL)+96))
	if pN == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+88)) = eK
O:
	i6 = base.I32_trunc_sat_f64_s(base.F64_mul(hS, float64(64)))
	i7 = 300
	m.StepsLeft = b - 1
	pO = Fn13658(m, f, i6, i7, i7)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if pO != 0 {
		goto au
	}
	if b5 != 0 {
		goto cc
	}
cd:
	eO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	i8 = 0
	if i8 < eO {
		goto ce
	}
	i9 = i8
cf:
	cm = 0
	eP = cm
	ja = cm
	cn = cm
	G = cm
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == i9 {
		bp = ja
		goto q
	}
	pV = *(*int32)(unsafe.Add(a, uint32(f)+40))
	s = *(*int32)(unsafe.Add(a, uint32(pV+eP)))
	switch bo {
	case 0:
		goto ch
	case 1:
		goto ci
	case 2:
		goto cj
	case 3:
		goto ck
	default:
		ae = G
	}
f:
	eP = eP + 4
	ja = s
	cn = cn + 1
	G = ae
	goto cg
N:
	if eu == 0 {
		l = el
		x = em
		D = en
		iE = eo
		hS = hO
		oa = hP
		iF = ep
		iG = eq
		d = er
		i = es
		iH = et
		c = b3
		eE = ev
		y = b4
		iI = ew
		iJ = ex
		iK = ey
		iL = ez
		iM = eA
		iN = eB
		iO = eC
		b5 = eD
		ar = hQ
		as = hR
		goto ah
	}
	m.StepsLeft = b - 1
	Fn13595(m, b4)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	N = b3
	O = 8397172
	goto d
ai:
	if iB != 0 {
		el = l0
		em = l1
		en = l2
		eo = l3
		hO = l4
		hP = bb
		ep = l6
		eq = l7
		er = l8
		es = l9
		et = e
		eu = -1
		b3 = aM
		ev = e
		b4 = bT
		ew = e
		ex = e
		ey = e
		ez = e
		eA = e
		eB = e
		eC = e
		eD = aN
		hQ = P
		hR = Q
		goto N
	}
	m.StepsLeft = b - 1
	iC = Fn13594(m, 6, 9433, 9434, 9435)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = iC
	if iC != 0 {
		goto cl
	}
	iD = -2
cm:
	el = l0
	em = l1
	en = l2
	eo = l3
	hO = l4
	hP = bb
	ep = l6
	eq = l7
	er = l8
	es = l9
	et = e
	eu = iD
	b3 = aM
	ev = e
	b4 = bT
	ew = e
	ex = e
	ey = e
	ez = e
	eA = e
	eB = e
	eC = e
	eD = aN
	hQ = P
	hR = Q
	goto N
bp:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 8772
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 8773
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 8774
	goto bq
br:
	oM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	at = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, w, 208)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if at != 0 {
		goto cn
	}
	hX = 64
co:
	dP = hX
	goto bs
cn:
	dO = 0
	base.MemoryFill(m, at+16, dO, int32(188))
	*(*int32)(unsafe.Add(a, uint32(at)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dO
	*(*int64)(unsafe.Add(a, uint32(at)+4)) = 64424509442
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	*(*int32)(unsafe.Add(a, _consts[12])) = at
	hX = dO
	goto co
bt:
	m.StepsLeft = b - 1
	Fn18598(m, w)
	a = m.M
	b = m.StepsLeft
	goto bu
e:
	m.G0 = p + 432
	iB = dP
	goto ai
bv:
	dV = 0
	goto bz
cp:
	be = h0 + 1
	goto v
bx:
	h0 = dT + dR
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	if pb == 61 {
		goto cp
	}
	goto by
bD:
	bg = C
	R = B + C
	goto w
cq:
	bg = 128
	R = bf + 4
	goto w
cr:
	h7 = C + 2
	bg = h7
	R = h7 + B
	goto w
cs:
	h6 = C + 3
	bg = h6
	R = h6 + B
	goto w
bE:
	*(*uint8)(unsafe.Add(a, uint32(bW+1))) = uint8(dY)
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bf+2))))
	if base.B2i32(dZ == 0)|base.B2i32(dZ == 58) != 0 {
		goto cr
	}
	*(*uint8)(unsafe.Add(a, uint32(bW+2))) = uint8(dZ)
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+3))))
	if base.B2i32(d0 == 0)|base.B2i32(d0 == 58) != 0 {
		goto cs
	}
	*(*uint8)(unsafe.Add(a, uint32(bW+3))) = uint8(d0)
	if C == 124 {
		goto cq
	}
	h4 = 4
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(bf+h4))))
	dX = pc
	C = C + h4
	goto bC
bG:
	ig = S + 1
	bi = ig
	bj = S
	af = ig + R
	goto x
bJ:
	ie = 3
	bi = bh + ie
	bj = S | ie
	af = ia
	goto x
bI:
	id = 2
	bi = bh + id
	bj = S | id
	af = h9
	goto x
bH:
	ic = 1
	bi = bh + ic
	bj = S | ic
	af = h8
	goto x
ak:
	io = T + 1
	bl = T
	au = af + io
	bm = io
	goto y
an:
	in = 3
	bl = T | in
	au = ij
	bm = bk + in
	goto y
am:
	im = 2
	bl = T | im
	au = ii
	bm = bk + im
	goto y
al:
	il = 1
	bl = T | il
	au = ih
	bm = bk + il
	goto y
cl:
	iD = 0
	goto cm
bS:
	ps = *(*int32)(unsafe.Add(a, uint32(i)))
	iP = ps & 96
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn13595(m, y)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	pw = *(*int32)(unsafe.Add(a, _consts[11]))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+8))
	N = c
	O = px
	goto d
bV:
	iQ = 96
	ca = iQ
	cb = iQ
	bo = eE
	goto aq
bW:
	py = *(*int32)(unsafe.Add(a, uint32(i)+24))
	pz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eF = pz
	eG = py
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto bZ
b0:
	pA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eH = pA
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn13595(m, y)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	N = c
	O = 8463643
	goto d
b3:
	pE = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	base.MemoryCopy(m, b9, pE, b8)
	goto b4
b9:
	tw = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(F))) = tx
	pG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	pH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if pG|pH != 0 {
		goto at
	}
	eJ = E
	goto ca
b5:
	ch = 17 - base.I32_clz(eI)
	ci = cg >> (uint(ch) % 32)
	cj = cf >> (uint(ch) % 32)
	ck = ce >> (uint(ch) % 32)
	cl = cc >> (uint(ch) % 32)
	goto b6
b7:
	i4 = i0 - (i1 + i2)
	goto b8
au:
	m.StepsLeft = b - 1
	Fn13595(m, y)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	N = c
	O = 8636909
	goto d
cc:
	m.StepsLeft = b - 1
	pQ = Fn13645(m, f, c+40)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eM == 0 {
		goto P
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if eN == 0 {
		goto P
	}
	pS = *(*int32)(unsafe.Add(a, uint32(eN)+96))
	if pS == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(eN)+88)) = eM
P:
	m.StepsLeft = b - 1
	pT = Fn13658(m, f, i6, ca, cb)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if pT != 0 {
		goto au
	}
	goto cd
ce:
	i9 = eO
	goto cf
q:
	jd = base.B2i32(eO <= cn)
	je = 0
	jf = jd & base.B2i32(G != je)
	if jd^jf == je {
		goto ct
	}
	m.StepsLeft = b - 1
	Fn13595(m, y)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	N = c
	O = 8710903
	goto d
cj:
	pX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pX != 1651074869 {
		ae = G
		goto f
	}
	bp = s
	goto q
ci:
	pW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pW == 1936353651 {
		bp = s
		goto q
	}
	ae = G
	goto f
ck:
	jb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if jb == 1094992451 {
		bp = s
		goto q
	}
	if G != 0 {
		ae = G
		goto f
	}
	if jb == 1634889070 {
		goto cu
	}
	jc = 0
cv:
	ae = jc
	goto f
ch:
	co = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if co == 1970170211 {
		bp = s
		goto q
	}
	if G != 0 {
		ae = G
		goto f
	}
	if base.B2i32(co == 1094992451)|base.B2i32(co == 1937337698) != 0 {
		ae = s
		goto f
	}
	if co != 1094995778 {
		ae = 0
		goto f
	}
	ae = s
	goto f
cu:
	jc = s
	goto cv
av:
	m.StepsLeft = b - 1
	q4 = Fn18585(m, gO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn5027(m, 4, q4)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	k = gO
	aD = iJ
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != 0 {
		goto cx
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gS == 0 {
		goto Q
	}
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if gT == 0 {
		goto Q
	}
	rc = *(*int32)(unsafe.Add(a, uint32(gT)+96))
	if rc == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(gT)+88)) = gS
Q:
	if aD == 0 {
		goto cy
	}
	m.StepsLeft = b - 1
	dm = Fn5026(m, aD*24)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	if dm == 0 {
		goto aw
	}
	gU = 0
	dn = gU
	do = ao
	gV = gU
	gW = gU
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dn == aD {
		aE = dm
		ng = aD
		goto ax
	}
	re = *(*int32)(unsafe.Add(a, uint32(do)))
	m.StepsLeft = b - 1
	bD = Fn13639(m, f, re)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	if i != 0 {
		goto cA
	}
cB:
	m2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gX = 0
	if m2&4|base.B2i32(m2&64 == gX)|(base.B2i32(gV == gX)|base.B2i32(bD == gX)) != 0 {
		goto ay
	}
	gY = 0
	Y = c + 80
	if base.B2i32(f == gY)|base.B2i32(Y == gY) == gY {
		goto cC
	}
az:
	m.StepsLeft = b - 1
	rn = Fn13601(m, f, bD, 0)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	if rn != 0 {
		goto cD
	}
	a0 = gW + dm
	*(*int32)(unsafe.Add(a, uint32(a0))) = bD
	*(*int64)(unsafe.Add(a, uint32(a0+12))) = 0
	nc = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if nc != 0 {
		goto cE
	}
cF:
	rr = *(*int32)(unsafe.Add(a, uint32(f)+84))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+40))
	*(*int32)(unsafe.Add(a, uint32(a0+20))) = dn
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = ne
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(do)))
	switch rt - 10 {
	case 0, 3:
		nf = ne
		goto cG
	default:
	}
	nf = bD
cG:
	dn = dn + 1
	do = do + 4
	gV = nf
	gW = gW + 24
	goto cz
aA:
	gO = d
	K = 0
	goto av
cH:
	m.StepsLeft = b - 1
	n = Fn5026(m, 1024)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	if n == 0 {
		goto aA
	}
	p9 = m.G0
	o = p9 - 48
	m.G0 = o
	m.StepsLeft = b - 1
	qa = Fn18585(m, d)
	a = m.M
	b = m.StepsLeft
	if 1024 <= uint32(qa) {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 13706848
	eR = *(*int32)(unsafe.Add(a, _consts[15]))
	if 4294967293 < uint32(eR-9) {
		goto cJ
	}
	jm = 8
	*(*int32)(unsafe.Add(a, _consts[15])) = jm
	jn = jm
	cr = eR
cK:
	t = 1
	bq = jn
	j = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = 0
	if base.B2i32(t == jo)|base.B2i32(1 < uint32(bq-7)) == jo {
		goto cL
	}
	if base.B2i32(cr == 8)|base.B2i32(bq != 7) == 0 {
		goto cM
	}
	e0 = bq
cN:
	if e0 == 7 {
		goto cO
	}
	jT = e0
cP:
	jU = 8858709
	switch jT - 2 {
	case 0:
		goto cQ
	case 1:
		goto cR
	case 2:
		goto cS
	case 3:
		goto cT
	case 4:
		goto cU
	case 5:
		goto cV
	case 6:
		goto cW
	default:
		cN = 8902738
		aQ = jU
	}
R:
	m.StepsLeft = b - 1
	Fn14453(m, 7, cN, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	qs = 8804626
	ky = 12305536
	qt = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if qt != 0 {
		goto cX
	}
	fQ = ky
cY:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	ak = ky
	kA = 117
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kz == 0 {
		kI = ak
		goto aB
	}
	cO = kz
	kB = kA
	cP = fQ
	kC = ak
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = 255
	kE = cO | 32
	if base.B2i32(244 < uint32((cO-59)&kD))|base.B2i32(228 < uint32((kE-124)&kD)) != 0 {
		goto c0
	}
	fR = cP + 1
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if kF != 0 {
		cO = kF
		cP = fR
		goto aC
	}
	fS = fR
	kG = 32
c1:
	if kG&255 != kB {
		goto aD
	}
	cQ = kC + 1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+1)))
	if fT == 0 {
		kI = cQ
		goto aB
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if kH != 0 {
		cO = fT
		kB = kH
		cP = fS + 1
		kC = cQ
		goto aC
	}
	kJ = fT
	kK = cQ
c2:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	if kJ != qu {
		goto aD
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if qv != 0 {
		goto c3
	}
	kL = ak
c4:
	cR = kL - 12305535
c5:
	if cR == -1 {
		goto aE
	}
	kP = 12305536
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if qA != 0 {
		goto c6
	}
	f0 = kP
c7:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	al = kP
	kR = 117
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kQ == 0 {
		kZ = al
		goto aF
	}
	cS = kQ
	kS = kR
	cT = f0
	kT = al
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = 255
	kV = cS | 32
	if base.B2i32(244 < uint32((cS-59)&kU))|base.B2i32(228 < uint32((kV-124)&kU)) != 0 {
		goto c9
	}
	f1 = cT + 1
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if kW != 0 {
		cS = kW
		cT = f1
		goto aG
	}
	f2 = f1
	kX = 32
da:
	if kX&255 != kS {
		goto aH
	}
	cU = kT + 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+1)))
	if f3 == 0 {
		kZ = cU
		goto aF
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if kY != 0 {
		cS = f3
		kS = kY
		cT = f2 + 1
		kT = cU
		goto aG
	}
	k0 = f3
	k1 = cU
db:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	if k0 != qB {
		goto aH
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if qC != 0 {
		goto dc
	}
	k2 = al
dd:
	cV = k2 - 12305535
de:
	if cV == -1 {
		goto aE
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[17]))))
	if uint32(qH) < 216 {
		goto df
	}
aE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	H = -1
z:
	if H == -1 {
		goto dg
	}
	m.StepsLeft = b - 1
	qQ = Fn18585(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 1024
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = qQ + 1
	m.StepsLeft = b - 1
	qR = Fn18483(m, H, o+36, o+44, o+32, o+40)
	a = m.M
	b = m.StepsLeft
	if qR == -1 {
		goto dh
	}
	if H&1 == 0 {
		goto di
	}
A:
	lI = 0
	an = lI
	X = lI
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[18]))))
	lJ = 0
	if base.B2i32(gs == lJ)|base.B2i32(1023 < X) == lJ {
		goto dk
	}
	if 1024 <= X {
		goto dl
	}
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[19]))) = uint8(qW)
aI:
	m.StepsLeft = b - 1
	q0 = Fn18585(m, 13705824)
	a = m.M
	b = m.StepsLeft
	if 1024 <= uint32(q0) {
		goto dm
	}
	df = 13705824
	if (df^n)&3 != 0 {
		goto dn
	}
	dg = *(*int32)(unsafe.Add(a, _consts[19]))
	mB = -2139062144
	if (16843008-dg|dg)&mB != mB {
		gM = df
		di = dg
		dj = n
		goto aJ
	}
	mC = df
	mD = dg
	gK = n
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = mD
	mE = 4
	mF = gK + mE
	gL = mC + mE
	dh = *(*int32)(unsafe.Add(a, uint32(gL)))
	mG = -2139062144
	if (16843008-dh|dh)&mG == mG {
		mC = gL
		mD = dh
		gK = mF
		goto do
	}
	gM = gL
	di = dh
	dj = mF
aJ:
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(di)
	if di&255 == 0 {
		goto S
	}
	gN = gM + 1
	mH = dj
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mI = 1
	mJ = mH + mI
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(mK)
	if mK != 0 {
		gN = gN + mI
		mH = mJ
		goto dp
	}
S:
	m.G0 = o + 48
	gO = n
	K = n
	goto av
ct:
	pY = m.G0
	cp = pY - 16
	m.G0 = cp
	if jf != 0 {
		goto dq
	}
	aO = bp
dr:
	if base.B2i32(f == 0)|base.B2i32(aO == 0) != 0 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if eQ == 0 {
		goto B
	}
	jg = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if jg <= 0 {
		goto B
	}
	cq = eQ
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if pZ != aO {
		goto aK
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if jh == 0 {
		goto C
	}
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+96))
	p0 = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(p0)+32))
	if jj == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	jk = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, ji, 8479185)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	if jk == 0 {
		goto C
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(jk)))
	m.StepsLeft = b - 1
	p3 = m.T0[p2].(func(*base.Module, int32, int32) int32)(m, aO, cp+8)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	if p3 != 0 {
		goto C
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if p5&-2 == 14 {
		goto aK
	}
C:
	p6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = p6
B:
	m.G0 = cp + 16
	if bo == 1 {
		goto cH
	}
	goto aA
dq:
	aO = G
	goto dr
aK:
	jl = cq + 4
	if uint32(jl) < uint32(eQ+jg<<2) {
		cq = jl
		goto ds
	}
	goto B
cI:
	m.StepsLeft = b - 1
	Fn14452(m, 8683639, 0)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	goto S
cJ:
	jn = eR
	cr = 8
	goto cK
k:
	*(*int32)(unsafe.Add(a, _consts[15])) = aC
	t = aX
	bq = aC
	j = aY
	goto c
aL:
	aX = z
	aY = av
	aC = mN
	goto k
l:
	aX = aU
	aY = aV
	aC = aW
	goto k
aM:
	aU = mL
	aV = mM
	aW = 5
	goto l
cL:
	av = j + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j+d))))
	if z == 0 {
		t = z
		j = av
		goto c
	}
	if z == 27 {
		goto dt
	}
	bt = 6
	jv = 255
	if base.B2i32(uint32((z+127)&jv) < 13)|base.B2i32(uint32((z+113)&jv) < 17) != 0 {
		mN = bt
		goto aL
	}
	if z == 142 {
		goto du
	}
	if uint32((z+95)&255) <= 62 {
		goto dv
	}
	if uint32((z+16)&255) < 15 {
		goto dw
	}
	if z&240 != 224 {
		t = z
		j = av
		goto c
	}
	cv = j + 2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(av+d))))
	eX = base.I32_extend8_s(aP)
	if base.B2i32(eX < -95)|base.B2i32(uint32((aP+-64)&255) < 63) != 0 {
		aU = aP
		aV = cv
		aW = bt
		goto l
	}
	if uint32((eX+3)&255) < 2 {
		mL = aP
		mM = cv
		goto aM
	}
	if -4 < eX {
		t = aP
		j = cv
		goto c
	}
	eY = aP
	eZ = cv
aN:
	aU = eY
	aV = eZ
	aW = 7
	goto l
dt:
	br = j + 2
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(av+d))))
	switch bs - 36 {
	case 0:
		goto dx
	case 1, 2, 3:
		t = bs
		j = br
		goto c
	case 4:
		goto dy
	default:
	}
	if bs != 75 {
		t = bs
		j = br
		goto c
	}
	aU = bs
	aV = br
	aW = 4
	goto l
dy:
	jr = 3
	js = 73
	jt = j + jr
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(br+d))))
	if ju != js {
		t = ju
		j = jt
		goto c
	}
	aX = js
	aY = jt
	aC = jr
	goto k
dx:
	eS = j + 3
	jp = 66
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(br+d))))
	if eT == jp {
		goto dz
	}
	jq = 64
	if eT != jq {
		t = eT
		j = eS
		goto c
	}
	aX = jq
	aY = eS
	aC = 2
	goto k
dz:
	aX = jp
	aY = eS
	aC = 1
	goto k
du:
	cs = j + 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+d))))
	if uint32((aw+32)&255) < 29 {
		aU = aw
		aV = cs
		aW = bt
		goto l
	}
	jw = base.I32_extend8_s(aw)
	if base.B2i32(jw < -95)|base.B2i32(uint32((aw+-64)&255) < 63) != 0 {
		aU = aw
		aV = cs
		aW = bt
		goto l
	}
	if -32 <= jw {
		t = aw
		j = cs
		goto c
	}
	eY = aw
	eZ = cs
	goto aN
dv:
	bu = j + 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(av+d))))
	if uint32((V+16)&255) < 15 {
		mL = V
		mM = bu
		goto aM
	}
	if uint32((V+95)&255) < 63 {
		eY = V
		eZ = bu
		goto aN
	}
	if V&240 == 224 {
		goto dA
	}
	if 160 <= uint32(V) {
		t = V
		j = bu
		goto c
	}
	aX = V
	aY = bu
	aC = bt
	goto k
dA:
	jx = 7
	*(*int32)(unsafe.Add(a, _consts[15])) = jx
	W = V
	eU = jx
	ct = bu
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(eU != 7)|base.B2i32(uint32(W) < 64) != 0 {
		t = W
		bq = eU
		j = ct
		goto c
	}
	eV = 7
	if uint32(W) < 129 {
		cu = eV
		goto T
	}
	jy = 142
	if base.B2i32(W != jy)&base.B2i32(uint32(W) < 160)|base.B2i32(uint32(W) < uint32(jy)) == 0 {
		goto dC
	}
	eW = 6
dD:
	*(*int32)(unsafe.Add(a, _consts[15])) = eW
	cu = eW
T:
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(ct+d))))
	W = qc
	eU = cu
	ct = ct + 1
	goto dB
dC:
	if uint32(W) < 253 {
		cu = eV
		goto T
	}
	if W == 255 {
		cu = eV
		goto T
	}
	eW = 5
	goto dD
dw:
	mN = 5
	goto aL
cM:
	*(*int32)(unsafe.Add(a, _consts[15])) = cr
	e0 = cr
	goto cN
cO:
	cw = 8811867
	cx = 0
	m.StepsLeft = b - 1
	Fn18423(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jz = Fn18577(m, cw, 61)
	a = m.M
	b = m.StepsLeft
	if cw == jz {
		goto dE
	}
	e1 = jz - cw
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[20]))))
	if qd != 0 {
		bv = cx
		goto D
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if e2 == 0 {
		bv = cx
		goto D
	}
	jA = *(*int32)(unsafe.Add(a, uint32(e2)))
	if jA == 0 {
		bv = cx
		goto D
	}
	e3 = jA
	e4 = e2 + 4
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qe = Fn18587(m, cw, e3, e1)
	a = m.M
	b = m.StepsLeft
	if qe == 0 {
		goto dG
	}
dH:
	jC = *(*int32)(unsafe.Add(a, uint32(e4)))
	if jC != 0 {
		e3 = jC
		e4 = e4 + 4
		goto dF
	}
	bv = cx
D:
	e5 = bv
dI:
	if e5 != 0 {
		ag = e5
		goto U
	}
	cy = 8821624
	cz = 0
	m.StepsLeft = b - 1
	Fn18423(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jD = Fn18577(m, cy, 61)
	a = m.M
	b = m.StepsLeft
	if cy == jD {
		goto dJ
	}
	e6 = jD - cy
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[21]))))
	if qg != 0 {
		bw = cz
		goto E
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if e7 == 0 {
		bw = cz
		goto E
	}
	jE = *(*int32)(unsafe.Add(a, uint32(e7)))
	if jE == 0 {
		bw = cz
		goto E
	}
	e8 = jE
	e9 = e7 + 4
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qh = Fn18587(m, cy, e8, e6)
	a = m.M
	b = m.StepsLeft
	if qh == 0 {
		goto dL
	}
dM:
	jG = *(*int32)(unsafe.Add(a, uint32(e9)))
	if jG != 0 {
		e8 = jG
		e9 = e9 + 4
		goto dK
	}
	bw = cz
E:
	fa = bw
dN:
	if fa != 0 {
		ag = fa
		goto U
	}
	cA = 8818170
	cB = 0
	m.StepsLeft = b - 1
	Fn18423(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jH = Fn18577(m, cA, 61)
	a = m.M
	b = m.StepsLeft
	if cA == jH {
		goto dO
	}
	fb = jH - cA
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[22]))))
	if qj != 0 {
		bx = cB
		goto F
	}
	fc = *(*int32)(unsafe.Add(a, _consts[14]))
	if fc == 0 {
		bx = cB
		goto F
	}
	jI = *(*int32)(unsafe.Add(a, uint32(fc)))
	if jI == 0 {
		bx = cB
		goto F
	}
	fd = jI
	fe = fc + 4
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qk = Fn18587(m, cA, fd, fb)
	a = m.M
	b = m.StepsLeft
	if qk == 0 {
		goto dQ
	}
dR:
	jK = *(*int32)(unsafe.Add(a, uint32(fe)))
	if jK != 0 {
		fd = jK
		fe = fe + 4
		goto dP
	}
	bx = cB
F:
	ff = bx
dS:
	if ff != 0 {
		ag = ff
		goto U
	}
	by = 5
V:
	*(*int32)(unsafe.Add(a, _consts[15])) = by
	jT = by
	goto cP
U:
	jL = 6
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	jM = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if base.B2i32(fg == 0)|base.B2i32(fg != jM) != 0 {
		fk = fg
		fl = jM
		goto aO
	}
	fh = ag + 1
	fi = 8797508
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if cC == 0 {
		fk = cC
		fl = fj
		goto aO
	}
	jN = 1
	if cC == fj {
		fh = fh + jN
		fi = fi + jN
		goto dT
	}
	fk = cC
	fl = fj
aO:
	if fk-fl == 0 {
		by = jL
		goto V
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	jO = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if base.B2i32(fm == 0)|base.B2i32(fm != jO) != 0 {
		fq = fm
		fr = jO
		goto aP
	}
	fn = ag + 1
	fo = 8689375
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if cD == 0 {
		fq = cD
		fr = fp
		goto aP
	}
	jP = 1
	if cD == fp {
		fn = fn + jP
		fo = fo + jP
		goto dU
	}
	fq = cD
	fr = fp
aP:
	if fq-fr == 0 {
		by = jL
		goto V
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	jQ = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if base.B2i32(fs == 0)|base.B2i32(fs != jQ) != 0 {
		fw = fs
		fx = jQ
		goto aQ
	}
	ft = ag + 1
	fu = 8813263
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	if cE == 0 {
		fw = cE
		fx = fv
		goto aQ
	}
	jR = 1
	if cE == fv {
		ft = ft + jR
		fu = fu + jR
		goto dV
	}
	fw = cE
	fx = fv
aQ:
	if fw-fx != 0 {
		goto dW
	}
	jS = 6
dX:
	by = jS
	goto V
dE:
	e5 = 0
	goto dI
dY:
	bv = jB + 1
	goto D
dG:
	jB = e3 + e1
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	if qf == 61 {
		goto dY
	}
	goto dH
dJ:
	fa = 0
	goto dN
dZ:
	bw = jF + 1
	goto E
dL:
	jF = e8 + e6
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	if qi == 61 {
		goto dZ
	}
	goto dM
dO:
	ff = 0
	goto dS
d0:
	bx = jJ + 1
	goto F
dQ:
	jJ = fd + fb
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	if ql == 61 {
		goto d0
	}
	goto dR
dW:
	jS = 5
	goto dX
cQ:
	cN = 8902761
	aQ = 8487743
	goto R
aR:
	cF = 13706848
	fy = 1024
	if (cF^d)&3 != 0 {
		goto d1
	}
	if d&3 == 0 {
		goto d2
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(jX)
	if jX == 0 {
		goto d3
	}
	jY = 13706849
	jZ = 1023
	j0 = 0
	fz = d + 1
	if base.B2i32(fz&3 == j0)|0 == j0 {
		goto d4
	}
	ah = jZ
	ax = fz
	ai = jY
	bz = 1
G:
	if bz == 0 {
		fK = ai
		goto aS
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if qq == 0 {
		goto d5
	}
	if uint32(ah) < 4 {
		cI = ah
		fG = ax
		cJ = ai
		goto aT
	}
	fC = ah
	cG = ax
	cH = ai
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cG)))
	kb = -2139062144
	if (16843008-fD|fD)&kb != kb {
		ke = fC
		kf = cG
		kg = cH
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fD
	fE = 4
	kc = cH + fE
	kd = cG + fE
	fF = fC - fE
	if 3 < uint32(fF) {
		fC = fF
		cG = kd
		cH = kc
		goto d6
	}
	cI = fF
	fG = kd
	cJ = kc
aT:
	if cI == 0 {
		fK = cJ
		goto aS
	}
	ke = cI
	kf = fG
	kg = cJ
d7:
	fH = ke
	fI = kf
	cK = kg
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(kh)
	if kh == 0 {
		goto d9
	}
	fJ = 1
	ki = cK + fJ
	kj = fH - fJ
	if kj != 0 {
		fH = kj
		fI = fI + fJ
		cK = ki
		goto d8
	}
	fK = ki
aS:
	aj = 0
	ay = fK
m:
	if aj != 0 {
		goto ea
	}
eb:
	kk = 0
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(kk)
	if jW == kk {
		goto A
	}
	kl = 13705824
	km = 13706848
	cL = *(*int32)(unsafe.Add(a, _consts[18]))
	kn = -2139062144
	if (16843008-cL|cL)&kn != kn {
		kt = km
		fN = cL
		fO = kl
		goto ec
	}
	ko = km
	kp = cL
	fL = kl
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = kp
	kq = 4
	kr = fL + kq
	fM = ko + kq
	cM = *(*int32)(unsafe.Add(a, uint32(fM)))
	ks = -2139062144
	if (16843008-cM|cM)&ks == ks {
		ko = fM
		kp = cM
		fL = kr
		goto ed
	}
	kt = fM
	fN = cM
	fO = kr
ec:
	*(*uint8)(unsafe.Add(a, uint32(fO))) = uint8(fN)
	if fN&255 == 0 {
		goto ee
	}
	fP = kt + 1
	ku = fO
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = 1
	kw = ku + kv
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	*(*uint8)(unsafe.Add(a, uint32(kw))) = uint8(kx)
	if kx != 0 {
		fP = fP + kv
		ku = kw
		goto ef
	}
ee:
	goto aI
aU:
	jW = 1
	goto aR
cS:
	m.StepsLeft = b - 1
	Fn14453(m, 7, 8901260, 0)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14452(m, 8901234, 0)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	goto aU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	Fn14453(m, 7, 8901328, 0)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	goto aU
cU:
	cN = 8902718
	aQ = 8797513
	goto R
cT:
	jV = 0
	m.StepsLeft = b - 1
	Fn14453(m, 7, 8902867, jV)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	jW = jV
	goto aR
cR:
	cN = 8902791
	aQ = jU
	goto R
d1:
	cI = fy
	fG = d
	cJ = cF
	goto aT
d2:
	ah = fy
	ax = d
	ai = cF
	bz = 1
	goto G
d3:
	aj = fy
	ay = cF
	goto m
d4:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(j1)
	if j1 == 0 {
		aj = jZ
		ay = jY
		goto m
	}
	j2 = 13706850
	j3 = 1022
	j4 = 0
	fA = d + 2
	if base.B2i32(fA&3 == j4)|0 != j4 {
		ah = j3
		ax = fA
		ai = j2
		bz = 1
		goto G
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(j5)
	if j5 == 0 {
		aj = j3
		ay = j2
		goto m
	}
	j6 = 3
	j7 = 13706851
	j8 = 1021
	j9 = 0
	fB = d + j6
	if base.B2i32(fB&j6 == j9)|0 != j9 {
		ah = j8
		ax = fB
		ai = j7
		bz = 1
		goto G
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(ka)
	if ka == 0 {
		aj = j8
		ay = j7
		goto m
	}
	ah = 1020
	ax = d + 4
	ai = 13706852
	bz = 1
	goto G
d5:
	aj = ah
	ay = ai
	goto m
d9:
	aj = fH
	ay = cK
	goto m
ea:
	base.MemoryFill(m, ay, int32(0), aj)
	goto eb
df:
	k6 = 1
	ga = cR<<(uint(k6)%32) | cV<<16 | k6
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[17]))))
	k7 = qI - 202
	if 8 < uint32(k7) {
		H = ga
		goto z
	}
	if int32(1)<<(uint(k7)%32)&263 == 0 {
		H = ga
		goto z
	}
	m.StepsLeft = b - 1
	cW = Fn18597(m, 8)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		H = -1
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cW))) = ga
	H = cW
	goto z
cX:
	fQ = qs
	goto cY
eg:
	cR = -1
	goto c5
aD:
	m.StepsLeft = b - 1
	qy = Fn18585(m, ak)
	a = m.M
	b = m.StepsLeft
	fW = qy + ak
	fX = fW + 1
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if kM == 0 {
		goto eh
	}
	kO = fX
	fZ = kM
ei:
	if fZ != 0 {
		ak = kO
		kA = fZ
		goto cZ
	}
	goto eg
aB:
	kJ = 0
	kK = kI
	goto c2
c0:
	fS = cP
	kG = kE
	goto c1
c3:
	fU = ak
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qw = Fn18585(m, fU)
	a = m.M
	b = m.StepsLeft
	fV = qw + fU + 1
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	if qx != 0 {
		fU = fV
		goto ej
	}
	kL = fV
	goto c4
eh:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(fW+2))))
	if 128 < uint32(kN) {
		goto ek
	}
	fY = fX + kN*-5 + 322
el:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	kO = fY
	fZ = qz
	goto ei
ek:
	fY = fW + 3
	goto el
c6:
	f0 = aQ
	goto c7
em:
	cV = -1
	goto de
aH:
	m.StepsLeft = b - 1
	qF = Fn18585(m, al)
	a = m.M
	b = m.StepsLeft
	f6 = qF + al
	f7 = f6 + 1
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	if k3 == 0 {
		goto en
	}
	k5 = f7
	f9 = k3
eo:
	if f9 != 0 {
		al = k5
		kR = f9
		goto c8
	}
	goto em
aF:
	k0 = 0
	k1 = kZ
	goto db
c9:
	f2 = cT
	kX = kV
	goto da
dc:
	f4 = al
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qD = Fn18585(m, f4)
	a = m.M
	b = m.StepsLeft
	f5 = qD + f4 + 1
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if qE != 0 {
		f4 = f5
		goto ep
	}
	k2 = f5
	goto dd
en:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(f6+2))))
	if 128 < uint32(k4) {
		goto eq
	}
	f8 = f7 + k4*-5 + 322
er:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	k5 = f8
	f9 = qG
	goto eo
eq:
	f8 = f6 + 3
	goto er
dg:
	m.StepsLeft = b - 1
	Fn14452(m, 8525467, 0)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	qK = *(*int32)(unsafe.Add(a, _consts[0]))
	if qK == 28 {
		goto es
	}
et:
	gb = 13706848
	if (d^gb)&3 != 0 {
		goto eu
	}
	if d&3 == 0 {
		az = d
		aR = gb
		goto H
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(k8)
	if k8 == 0 {
		goto r
	}
	qN = 13706849
	gc = d + 1
	if gc&3 == 0 {
		goto ev
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(k9)
	if k9 == 0 {
		goto r
	}
	qO = 13706850
	gd = d + 2
	if gd&3 == 0 {
		goto ew
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(la)
	if la == 0 {
		goto r
	}
	lb = 3
	qP = 13706851
	ge = d + lb
	if ge&lb == 0 {
		goto ex
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(lc)
	if lc == 0 {
		goto r
	}
	az = d + 4
	aR = 13706852
H:
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	ld = -2139062144
	if (16843008-cX|cX)&ld != ld {
		gh = az
		cZ = cX
		c0 = aR
		goto aV
	}
	le = az
	lf = cX
	gf = aR
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = lf
	lg = 4
	lh = gf + lg
	gg = le + lg
	cY = *(*int32)(unsafe.Add(a, uint32(gg)))
	li = -2139062144
	if (16843008-cY|cY)&li == li {
		le = gg
		lf = cY
		gf = lh
		goto ey
	}
	gh = gg
	cZ = cY
	c0 = lh
aV:
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(cZ)
	if cZ&255 == 0 {
		goto r
	}
	gi = gh + 1
	lj = c0
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = 1
	ll = lj + lk
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(lm)
	if lm != 0 {
		gi = gi + lk
		lj = ll
		goto ez
	}
r:
	goto A
es:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8804626
	m.StepsLeft = b - 1
	Fn14452(m, 8933371, o+16)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto et
eu:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gh = d
	cZ = qM
	c0 = gb
	goto aV
ev:
	az = gc
	aR = qN
	goto H
ew:
	az = gd
	aR = qO
	goto H
ex:
	az = ge
	aR = qP
	goto H
I:
	m.StepsLeft = b - 1
	Fn14452(m, c1, 0)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+32))
	I = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if (I^am)&3 != 0 {
		goto eA
	}
	if I&3 == 0 {
		aA = I
		aS = am
		goto J
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(lo)
	if lo == 0 {
		goto s
	}
	lp = 1
	lq = am + lp
	gj = I + lp
	if gj&3 == 0 {
		goto eB
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	*(*uint8)(unsafe.Add(a, uint32(lq))) = uint8(lr)
	if lr == 0 {
		goto s
	}
	ls = 2
	lt = am + ls
	gk = I + ls
	if gk&3 == 0 {
		goto eC
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	*(*uint8)(unsafe.Add(a, uint32(lt))) = uint8(lu)
	if lu == 0 {
		goto s
	}
	gl = 3
	lv = am + gl
	gm = I + gl
	if gm&gl == 0 {
		goto eD
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	*(*uint8)(unsafe.Add(a, uint32(lv))) = uint8(lw)
	if lw == 0 {
		goto s
	}
	lx = 4
	aA = I + lx
	aS = am + lx
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	ly = -2139062144
	if (16843008-c2|c2)&ly != ly {
		gq = aA
		c4 = c2
		c5 = aS
		goto aW
	}
	lz = aA
	lA = c2
	gn = aS
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = lA
	lB = 4
	lC = gn + lB
	gp = lz + lB
	c3 = *(*int32)(unsafe.Add(a, uint32(gp)))
	lD = -2139062144
	if (16843008-c3|c3)&lD == lD {
		lz = gp
		lA = c3
		gn = lC
		goto eE
	}
	gq = gp
	c4 = c3
	c5 = lC
aW:
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(c4)
	if c4&255 == 0 {
		goto s
	}
	gr = gq + 1
	lE = c5
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = 1
	lG = lE + lF
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	*(*uint8)(unsafe.Add(a, uint32(lG))) = uint8(lH)
	if lH != 0 {
		gr = gr + lF
		lE = lG
		goto eF
	}
s:
	if H&1 == 0 {
		goto eG
	}
eH:
	goto A
eI:
	c1 = 8918664
	goto I
dh:
	ln = *(*int32)(unsafe.Add(a, _consts[0]))
	switch ln - 25 {
	case 0:
		goto eJ
	case 1, 2:
		goto eK
	case 3:
		c1 = 8625603
		goto I
	default:
	}
	if ln == 1 {
		goto eI
	}
eK:
	c1 = 8585081
	goto I
eJ:
	c1 = 8625574
	goto I
di:
	m.StepsLeft = b - 1
	Fn18598(m, H)
	a = m.M
	b = m.StepsLeft
	goto A
eA:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	gq = I
	c4 = qT
	c5 = am
	goto aW
eB:
	aA = gj
	aS = lq
	goto J
eC:
	aA = gk
	aS = lt
	goto J
eD:
	aA = gm
	aS = lv
	goto J
eG:
	m.StepsLeft = b - 1
	Fn18598(m, H)
	a = m.M
	b = m.StepsLeft
	goto eH
aX:
	an = mf + 1
	X = mg
	goto dj
K:
	lY = bA << 3
	J = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[30])))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY)+uint32(_consts[31]))))
	if c9 == 0 {
		goto eL
	}
	if uint32(J-110) < 13 {
		goto eM
	}
	ma = J
eN:
	if da != 0 {
		goto eO
	}
	mb = J
eP:
	bB = mb
W:
	gB = bB & 255
	if 127 < uint32(gB) {
		goto eQ
	}
	mc = 225
eR:
	qX = base.B2i32(uint32(gB) < 159)
	if uint32(gB) < 159 {
		goto eS
	}
	md = 130
eT:
	qY = bB + md ^ 128
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[32]))) = uint8(qY)
	if uint32(lZ) < 160 {
		goto eU
	}
	me = -176
eV:
	qZ = (me+lZ)<<1 - qX ^ 128
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[19]))) = uint8(qZ)
	mf = c8
	mg = X + 2
	goto aX
aY:
	c8 = an + gt
	c9 = gt
	da = gu
	goto K
dk:
	if gs != 142 {
		*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[19]))) = uint8(gs)
		mf = an
		mg = X + 1
		goto aX
	}
	gt = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[27]))))
	gu = 0
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[28]))))
	if qU != 142 {
		goto aY
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[29]))))
	if lK&254 != 222 {
		goto aY
	}
	gv = an + 3
	if lK != 222 {
		c8 = gv
		c9 = gt
		da = base.B2i32(uint32((bA+54)&255) < 5)
		goto K
	}
	if !(uint32((bA+74)&255) < 15) {
		c8 = gv
		c9 = base.B2i32(bA != 179) & base.B2i32(uint32((bA+49)&255) < 251)
		da = gu
		goto K
	}
	c8 = gv
	c9 = 0
	da = gu
	goto K
dl:
	m.StepsLeft = b - 1
	Fn14452(m, 8416897, 0)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	lL = 13705824
	lM = 13706848
	c6 = *(*int32)(unsafe.Add(a, _consts[18]))
	lN = -2139062144
	if (16843008-c6|c6)&lN != lN {
		lT = lM
		gy = c6
		gz = lL
		goto eW
	}
	lO = lM
	lP = c6
	gw = lL
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = lP
	lQ = 4
	lR = gw + lQ
	gx = lO + lQ
	c7 = *(*int32)(unsafe.Add(a, uint32(gx)))
	lS = -2139062144
	if (16843008-c7|c7)&lS == lS {
		lO = gx
		lP = c7
		gw = lR
		goto eX
	}
	lT = gx
	gy = c7
	gz = lR
eW:
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(gy)
	if gy&255 == 0 {
		goto eY
	}
	gA = lT + 1
	lU = gz
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = 1
	lW = lU + lV
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	*(*uint8)(unsafe.Add(a, uint32(lW))) = uint8(lX)
	if lX != 0 {
		gA = gA + lV
		lU = lW
		goto eZ
	}
eY:
	goto aI
eL:
	if base.B2i32(12 < uint32(J-110))&base.B2i32(30 <= uint32(J-74)) == 0 {
		goto e0
	}
	if base.B2i32(J != 69)&base.B2i32(J != 131) != 0 {
		bB = J
		goto W
	}
	bB = 148
	goto W
e0:
	bB = J + 1
	goto W
eM:
	ma = J + 2
	goto eN
eO:
	mb = ma
	goto eP
eQ:
	mc = 224
	goto eR
eS:
	md = mc
	goto eT
eU:
	me = -112
	goto eV
dm:
	m.StepsLeft = b - 1
	Fn14452(m, 8413923, 0)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	if (d^n)&3 != 0 {
		goto e1
	}
	if d&3 == 0 {
		aB = d
		aT = n
		goto L
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(mh)
	if mh == 0 {
		goto t
	}
	mi = 1
	mj = n + mi
	gC = d + mi
	if gC&3 == 0 {
		goto e2
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	*(*uint8)(unsafe.Add(a, uint32(mj))) = uint8(mk)
	if mk == 0 {
		goto t
	}
	ml = 2
	mm = n + ml
	gD = d + ml
	if gD&3 == 0 {
		goto e3
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	*(*uint8)(unsafe.Add(a, uint32(mm))) = uint8(mn)
	if mn == 0 {
		goto t
	}
	gE = 3
	mo = n + gE
	gF = d + gE
	if gF&gE == 0 {
		goto e4
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	*(*uint8)(unsafe.Add(a, uint32(mo))) = uint8(mp)
	if mp == 0 {
		goto t
	}
	mq = 4
	aB = d + mq
	aT = n + mq
L:
	db = *(*int32)(unsafe.Add(a, uint32(aB)))
	mr = -2139062144
	if (16843008-db|db)&mr != mr {
		gI = aB
		dd = db
		de = aT
		goto aZ
	}
	ms = aB
	mt = db
	gG = aT
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = mt
	mu = 4
	mv = gG + mu
	gH = ms + mu
	dc = *(*int32)(unsafe.Add(a, uint32(gH)))
	mw = -2139062144
	if (16843008-dc|dc)&mw == mw {
		ms = gH
		mt = dc
		gG = mv
		goto e5
	}
	gI = gH
	dd = dc
	de = mv
aZ:
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(dd)
	if dd&255 == 0 {
		goto t
	}
	gJ = gI + 1
	mx = de
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = 1
	mz = mx + my
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(mA)
	if mA != 0 {
		gJ = gJ + my
		mx = mz
		goto e6
	}
t:
	goto S
e1:
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gI = d
	dd = q2
	de = n
	goto aZ
e2:
	aB = gC
	aT = mj
	goto L
e3:
	aB = gD
	aT = mm
	goto L
e4:
	aB = gF
	aT = mo
	goto L
dn:
	q3 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	gM = df
	di = q3
	dj = n
	goto aJ
n:
	*(*int32)(unsafe.Add(a, uint32(ao+aD<<2))) = ba
	k = a9
	aD = aD + 1
	goto cw
b:
	tj = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if tj == 1937337698 {
		goto e7
	}
	n8 = r
e8:
	a9 = k + v
	ba = n8
	goto n
X:
	if hL != 59 {
		goto e9
	}
	r = hM
	v = hN + 1
	goto b
a0:
	hL = n6
	hM = n7
	hN = 8
	goto X
fa:
	n4 = gP
	dE = 0
	bO = 3
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO == 8 {
		n6 = n4
		n7 = dE
		goto a0
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(k+bO))))
	if uint32((bP-65)&255) < 6 {
		goto fc
	}
	if uint32((bP-97)&255) < 6 {
		goto fd
	}
	if 9 < uint32((bP-48)&255) {
		hL = bP
		hM = dE
		hN = bO
		goto X
	}
	hK = -48
a1:
	n5 = bP + hK
	n4 = n5
	dE = n5 + dE<<4
	bO = bO + 1
	goto fb
a2:
	bN = 1
	L = n0 & 255
	if uint32(L) < 192 {
		r = L
		v = bN
		goto b
	}
	if uint32(L) <= 223 {
		goto fe
	}
	if 239 < uint32(L) {
		r = L
		v = bN
		goto b
	}
	n2 = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if n2&192 != 128 {
		r = L
		v = bN
		goto b
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if n3&192 != 128 {
		r = L
		v = bN
		goto b
	}
	r = n3&63 | (n2<<6&4032 | L<<12&61440)
	v = 3
	goto b
cx:
	switch bo {
	case 0:
		goto ff
	case 1:
		goto fg
	case 2:
		goto fh
	default:
	}
	a9 = k + 1
	ba = u
	goto n
fh:
	gR = k + 1
	if uint32(u) < 161 {
		a9 = gR
		ba = u
		goto n
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	if m1 == 0 {
		a9 = gR
		ba = u
		goto n
	}
	a9 = k + 2
	ba = u<<8 | m1
	goto n
fg:
	if 93 < uint32((u+95)&255) {
		goto fi
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if u&1 != 0 {
		goto fj
	}
	mU = 125
fk:
	mV = mT&127 + mU
	mW = u & 127
	if 94 < uint32(mW) {
		goto fl
	}
	mX = 129
fm:
	rb = base.I32_div_s(base.I32_extend8_s(mW-33), int32(2))
	mY = k + 1
	mZ = mV | (mX+base.I32_extend8_s(rb))<<8 + base.B2i32(126 < uint32(mV))
	m0 = base.B2i32(mT != 0)
fn:
	a9 = mY + m0
	ba = mZ
	goto n
ff:
	if u != 38 {
		n0 = u
		goto a2
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if q6 == 35 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 80
	aZ = 0
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = 38
	if aZ == 9 {
		goto fq
	}
	mQ = 1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+aZ+mQ))))
	if gQ == 0 {
		r = mP
		v = mQ
		goto b
	}
	mR = c + 80 + aZ
	if gQ == 59 {
		goto fr
	}
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(gQ)
	aZ = aZ + 1
	goto fp
fo:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if gP&223 == 88 {
		goto fa
	}
	mO = gP
	dk = 0
	bC = 2
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == 8 {
		n6 = mO
		n7 = dk
		goto a0
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(k+bC))))
	if 9 < uint32((dl-48)&255) {
		hL = dl
		hM = dk
		hN = bC
		goto X
	}
	mO = dl
	dk = dk*10 + dl - 48
	bC = bC + 1
	goto fs
fq:
	r = mP
	v = 1
	goto b
fr:
	q7 = 0
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(q7)
	m.StepsLeft = b - 1
	mS = Fn18563(m, c+72, 13459888, 252, 8, 9432)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	if mS != 0 {
		ra = *(*int32)(unsafe.Add(a, uint32(mS)+4))
		r = ra
		v = aZ + 2
		goto b
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n0 = q9
	goto a2
fi:
	mY = k
	mZ = u
	m0 = 1
	goto fn
fj:
	mU = 31
	goto fk
fl:
	mX = 193
	goto fm
ax:
	nh = D >> 31
	rx = D ^ nh - nh
	a1 = 0
	ni = D & 16777215
	oc = base.F64_convert_i32_s(cb)
	bQ = base.F64_convert_i32_s(iG)
	bR = base.F64_convert_i32_s(iF)
	dJ = base.F64_convert_i32_s(ca)
	aF = a1
	a2 = a1
	bG = a1
	ap = a1
	aG = a1
	a3 = iK
	Z = iL
	aa = iM
	aH = iN
	aI = iO
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 != ng {
		goto fu
	}
	m.StepsLeft = b - 1
	Fn4966(m, ao)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	if aE != 0 {
		goto fv
	}
fw:
	if i == 0 {
		goto Y
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s2&16 == 0 {
		goto Y
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if nZ == 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_div(base.F64_mul(dJ, base.F64_convert_i32_s(ap-bG)), float64(19200))
	m.StepsLeft = b - 1
	s3 = Fn18555(m, nZ+Z, 8633229, c)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
Y:
	if x != 0 {
		goto fx
	}
fy:
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn13650(m, s5)
	a = m.M
	b = m.StepsLeft
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto fz
	}
fA:
	if K != 0 {
		goto fB
	}
fC:
	m.StepsLeft = b - 1
	Fn13595(m, y)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	N = c
	O = 0
	goto d
cy:
	aE = iI
	ng = 0
	goto ax
aw:
	m.StepsLeft = b - 1
	Fn4966(m, ao)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, K)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13595(m, y)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	N = c
	O = 8420874
	goto d
ay:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	goto az
cA:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if rg&8 != 0 {
		goto ay
	}
	goto cB
cC:
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	rh = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(ri)+76))
	if m3 != 0 {
		goto fD
	}
fE:
	goto az
fD:
	m.StepsLeft = b - 1
	rj = m.T0[m3].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, gV, bD, Y)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	if rj == 0 {
		goto fF
	}
fG:
	goto fE
fF:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+88))
	ty = int64(*(*int32)(unsafe.Add(a, uint32(dp)+16)))
	tz = int64(*(*int32)(unsafe.Add(a, uint32(Y))))
	ot = ty * tz
	ou = 63
	ov = 32768
	ow = 16
	hT = int64(uint64(ot+ot>>(uint(ou)%64)+ov) >> (uint(ow) % 64))
	bE = base.I32_wrap_i64(hT)
	*(*int32)(unsafe.Add(a, uint32(Y))) = bE
	tA = int64(*(*int32)(unsafe.Add(a, uint32(dp)+20)))
	tB = int64(*(*int32)(unsafe.Add(a, uint32(Y)+4)))
	ox = tA * tB
	hU = int64(uint64(ox+ox>>(uint(ou)%64)+ov) >> (uint(ow) % 64))
	bF = base.I32_wrap_i64(hU)
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bF
	oy = int64(*(*uint16)(unsafe.Add(a, uint32(dp)+12)))
	if uint64(oy) <= 24 {
		goto fH
	}
	m6 = bE
fI:
	oA = int64(*(*uint16)(unsafe.Add(a, uint32(dp)+14)))
	if uint64(oA) <= 24 {
		goto fJ
	}
	m9 = bF
fK:
	na = 32
	nb = -64
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = (m9 + na) & nb
	*(*int32)(unsafe.Add(a, uint32(Y))) = (m6 + na) & nb
	goto fG
fH:
	dq = 0
	rl = base.B2i32(bE < dq)
	if bE < dq {
		goto fL
	}
	oz = hT & 4294967295
fM:
	tC = base.I64_div_u_s(oz*oy+12, int64(25))
	m4 = base.I32_wrap_i64(tC)
	if bE < dq {
		goto fN
	}
	m5 = m4
fO:
	m6 = m5
	goto fI
fL:
	oz = 0 - base.I64_extend32_s(hT)
	goto fM
fN:
	m5 = dq - m4
	goto fO
fJ:
	dr = 0
	rm = base.B2i32(bF < dr)
	if bF < dr {
		goto fP
	}
	oB = hU & 4294967295
fQ:
	tD = base.I64_div_u_s(oB*oA+12, int64(25))
	m7 = base.I32_wrap_i64(tD)
	if bF < dr {
		goto fR
	}
	m8 = m7
fS:
	m9 = m8
	goto fK
fP:
	oB = 0 - base.I64_extend32_s(hU)
	goto fQ
fR:
	m8 = dr - m7
	goto fS
cD:
	m.StepsLeft = b - 1
	Fn4966(m, dm)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	goto aw
cE:
	nd = a0 - 20
	rq = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = rq + nc
	goto cF
a3:
	if K != 0 {
		goto fT
	}
fU:
	m.StepsLeft = b - 1
	Fn4966(m, ao)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13595(m, y)
	a = m.M
	b = m.StepsLeft
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, aE)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	N = c
	O = 8395033
	goto d
a4:
	if K != 0 {
		goto fV
	}
fW:
	m.StepsLeft = b - 1
	Fn4966(m, ao)
	a = m.M
	b = m.StepsLeft
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13595(m, y)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, aE)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	N = c
	O = 8616574
	goto d
fu:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gZ == 0 {
		goto Z
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 == 0 {
		goto Z
	}
	ry = *(*int32)(unsafe.Add(a, uint32(g0)+96))
	if ry == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g0)+88)) = gZ
Z:
	nj = 0
	a4 = aE + a2*24
	rz = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	rA = *(*int32)(unsafe.Add(a, uint32(ao+rz<<2)))
	switch rA - 10 {
	case 0:
		goto fX
	default:
	case 3:
		hB = aF
		hC = bG
		hD = nj
		hE = aG
		hF = a3
		hG = Z
		hH = aa
		hI = aH
		hJ = aI
		goto a5
	}
	nk = *(*int32)(unsafe.Add(a, uint32(a4)))
	nl = 0
	if base.B2i32(i == nl)|base.B2i32(a2 == nl) != 0 {
		g5 = Z
		g6 = aa
		goto a6
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if rB&16 == 0 {
		g5 = Z
		g6 = aa
		goto a6
	}
	if aa == 0 {
		goto fY
	}
	nn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if Z+20 <= aa {
		g3 = nn
		ds = Z
		g4 = aa
		goto a7
	}
	no = aa + 100
	m.StepsLeft = b - 1
	g2 = Fn14451(m, nn, no)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = g2
	if g2 == 0 {
		goto a3
	}
	g3 = g2
	ds = Z
	g4 = no
a7:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_div(base.F64_mul(dJ, base.F64_convert_i32_s(ap-bG)), float64(19200))
	m.StepsLeft = b - 1
	rE = Fn18555(m, g3+ds, 8947352, c+16)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	g5 = rE + ds
	g6 = g4
a6:
	m.StepsLeft = b - 1
	rG = Fn13601(m, f, nk, 0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	if rG != 0 {
		goto a4
	}
	np = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if x == 0 {
		ha = aF
		hb = aG
		hc = aH
		hd = aI
		goto a8
	}
	g7 = ap + np
	rI = *(*int32)(unsafe.Add(a, uint32(U)+32))
	g8 = rI + ap
	rJ = *(*int32)(unsafe.Add(a, uint32(U)+36))
	dt = a3 - rJ
	rK = *(*int32)(unsafe.Add(a, uint32(U)+28))
	g9 = dt + rK
	if a2 == 0 {
		goto fZ
	}
	if aF < g9 {
		goto f0
	}
	nq = aF
f1:
	if aG < g7 {
		goto f2
	}
	nr = aG
f3:
	if dt < aH {
		goto f4
	}
	ns = aH
f5:
	if g8 < aI {
		goto f6
	}
	nt = aI
f7:
	ha = nq
	hb = nr
	hc = ns
	hd = nt
a8:
	rL = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if b5 != 0 {
		goto f8
	}
f9:
	hB = ha
	hC = ap
	hD = ap + np
	hE = hb
	hF = a3 + rL
	hG = g5
	hH = g6
	hI = hc
	hJ = hd
a5:
	aF = hB
	a2 = a2 + 1
	bG = hC
	ap = hD
	aG = hE
	a3 = hF
	Z = hG
	aa = hH
	aH = hI
	aI = hJ
	goto ft
fX:
	hB = aF
	hC = bG
	hD = nj
	hE = aG
	hF = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_div(base.F64_mul(base.F64_mul(base.F64_mul(hS, oa), float64(64)), float64(300)), float64(72)), base.F64_convert_i32_s(a3))) & -64
	hG = Z
	hH = aa
	hI = aH
	hJ = aI
	goto a5
fY:
	nm = 100
	m.StepsLeft = b - 1
	g1 = Fn5026(m, nm)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = g1
	if g1 != 0 {
		g3 = g1
		ds = 0
		g4 = nm
		goto a7
	}
	goto a3
fZ:
	ha = g9
	hb = g7
	hc = dt
	hd = g8
	goto a8
f0:
	nq = g9
	goto f1
f2:
	nr = g7
	goto f3
f4:
	ns = dt
	goto f5
f6:
	nt = g8
	goto f7
f8:
	he = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if he == 0 {
		goto aa
	}
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	if hf == 0 {
		goto aa
	}
	rM = *(*int32)(unsafe.Add(a, uint32(hf)+96))
	if rM == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(hf)+88)) = he
aa:
	m.StepsLeft = b - 1
	rN = Fn13601(m, f, nk, int32(uint32(D)>>19)&4096)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	if rN != 0 {
		goto a4
	}
	rP = m.G0
	du = rP - 16
	m.G0 = du
	nu = 0
	a5 = c + 72
	if base.B2i32(U == nu)|base.B2i32(a5 == nu) != 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if bH == 0 {
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if dv != 1398163232 {
		goto ga
	}
	ab = 11341960
ab:
	rR = *(*int32)(unsafe.Add(a, uint32(bH)))
	rS = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	A = Fn13602(m, rR, rS, du+12)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	rU = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if rU != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	rV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = rV
	ny = *(*int32)(unsafe.Add(a, uint32(U)+64))
	if uint32(ny-2097152) < 4290772993 {
		hi = ab
		goto a9
	}
	nz = *(*int32)(unsafe.Add(a, uint32(U)+68))
	if uint32(nz-2097152) < 4290772993 {
		hi = ab
		goto a9
	}
	nA = 10
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = nz << (uint(nA) % 32)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ny << (uint(nA) % 32)
	rW = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	m.StepsLeft = b - 1
	rX = m.T0[rW].(func(*base.Module, int32, int32) int32)(m, A, U)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	if rX == 0 {
		goto gb
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hi = rZ
a9:
	r0 = *(*int32)(unsafe.Add(a, uint32(A)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	nB = *(*int32)(unsafe.Add(a, uint32(hi)+12))
	if nB != 0 {
		goto gc
	}
gd:
	m.StepsLeft = b - 1
	Fn13604(m, r1, A)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
u:
	m.G0 = du + 16
	nC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	r4 = *(*int32)(unsafe.Add(a, uint32(nC)+8))
	if r4 == 1651078259 {
		ad = nC
		goto ba
	}
	r5 = m.G0
	g = r5 - 224
	m.G0 = g
	bI = 6
	if a5 == 0 {
		ac = bI
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if aJ == 0 {
		ac = bI
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bJ == 0 {
		ac = bI
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if a6 == 0 {
		ac = bI
		goto g
	}
	if a6 == 11341896 {
		goto ge
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	if r6 == 0 {
		ac = bI
		goto g
	}
	nD = 0
	base.MemoryFill(m, g+68, nD, int32(152))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = nD
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bS
	r7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = r7
	*(*int32)(unsafe.Add(a, uint32(g)+220)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = bJ
	r8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.StepsLeft = b - 1
	q = Fn13602(m, r8, 52, g+8)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nE != 0 {
		ac = nE
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1651078259
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 11341896
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	nF = g - -64
	sa = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	m.StepsLeft = b - 1
	nG = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, aJ, nF)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if nG == 0 {
		goto gf
	}
	hj = nG
gg:
	if a6 == 11341960 {
		goto gh
	}
gi:
	if hj == 0 {
		goto gj
	}
	sj = *(*int32)(unsafe.Add(a, uint32(q)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	sl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(sl)+12))
	if nH != 0 {
		goto gk
	}
gl:
	m.StepsLeft = b - 1
	Fn13604(m, sk, q)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	ac = hj
g:
	m.G0 = g + 224
	nI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ac == 0 {
		ad = nI
		goto ba
	}
	m.StepsLeft = b - 1
	Fn14518(m, nI)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if K != 0 {
		goto gm
	}
gn:
	m.StepsLeft = b - 1
	Fn4966(m, ao)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13595(m, y)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, aE)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	N = c
	O = 8616550
	goto d
ga:
	if dv == 1651078259 {
		ab = 11341896
		goto ab
	}
	if dv == 1869968492 {
		ab = 11341928
		goto ab
	}
	if bH == 0 {
		goto bb
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bH)+148))
	if nv == 0 {
		goto bb
	}
	hg = nv
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	rQ = *(*int32)(unsafe.Add(a, uint32(nw)+16))
	if dv == rQ {
		hh = nw
		goto gq
	}
	nx = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if nx != 0 {
		hg = nx
		goto gp
	}
bb:
	hh = 0
gq:
	if hh != 0 {
		ab = hh + 20
		goto ab
	}
	goto u
gb:
	*(*int32)(unsafe.Add(a, uint32(a5))) = A
	goto u
gc:
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto gd
ba:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+46)))
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+44)))
	dw = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	nJ = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	nK = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	st = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	su = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	sv = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	sw = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = D
	od = base.F64_convert_i32_s(ap + sv)
	oe = base.F64_convert_i32_s(a3 - sw)
	of = float64(19200)
	nL = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_sub(bQ, base.F64_div(base.F64_mul(base.F64_sub(base.F64_mul(as, od), base.F64_mul(ar, oe)), oc), of)), base.F64_convert_i32_s(su)))
	dx = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(ar, od), base.F64_mul(as, oe)), dJ), of), bR), base.F64_convert_i32_s(st)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l
	sx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	if sx != 0 {
		goto gr
	}
	hw = 1
	bM = 0
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM == nK {
		goto M
	}
	hx = bM + nL
	sN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if sN < hx {
		goto ac
	}
	sO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	if hx < sO {
		goto ac
	}
	hy = bM * hm
	if hk == 1 {
		goto gt
	}
	nU = hy
gu:
	aq = 0
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == nJ {
		goto ac
	}
	switch hk - hw {
	case 0:
		goto gw
	case 1:
		goto gx
	default:
	}
M:
	sY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn14518(m, sY)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	goto f9
ge:
	ac = 0
	goto g
gf:
	sc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.StepsLeft = b - 1
	sd = Fn13635(m, sc, nF, 0)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	hj = sd
	goto gg
gh:
	sf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	sg = *(*int32)(unsafe.Add(a, uint32(g)+216))
	m.StepsLeft = b - 1
	Fn13604(m, sf, sg)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+216)) = 0
	goto gi
gj:
	tE = *(*int64)(unsafe.Add(a, uint32(g)+164))
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(g)+156))
	*(*int64)(unsafe.Add(a, uint32(q)+44)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(g)+148))
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(g)+140))
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = tI
	m.StepsLeft = b - 1
	Fn14518(m, aJ)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = q
	ac = 0
	goto g
gk:
	m.StepsLeft = b - 1
	m.T0[nH].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	goto gl
gm:
	m.StepsLeft = b - 1
	Fn4966(m, K)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	goto gn
gr:
	nM = 1
	hn = dw
	bK = 0
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK == nK {
		goto M
	}
	ho = nL + bK
	sy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if sy < ho {
		goto ad
	}
	sz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	if ho < sz {
		goto ad
	}
	hp = dx << 2
	aK = 0
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == nJ {
		goto ad
	}
	switch hk - nM {
	case 0:
		goto gA
	case 1:
		goto gB
	default:
		goto M
	}
ad:
	hn = hn + hm
	bK = bK + 1
	goto gy
o:
	hp = hp + 4
	aK = aK + 1
	goto gz
bc:
	if D < 0 {
		dz = dy
		goto bd
	}
	sC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	if sC == 0 {
		dz = dy
		goto bd
	}
	sD = base.I32_div_s(dy*(127-int32(uint32(D)>>24)), int32(127))
	dz = sD
bd:
	nO = aK + dx
	sE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if sE < nO {
		goto o
	}
	sF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	if nO < sF {
		goto o
	}
	sG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	sH = *(*int32)(unsafe.Add(a, uint32(sG+ho<<2)))
	nP = sH + hp
	if D < 0 {
		goto gC
	}
	nQ = 127 - dz
	sI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	if sI != 0 {
		goto gD
	}
	dD = nQ<<24 | ni
ae:
	*(*int32)(unsafe.Add(a, uint32(nP))) = dD
	goto o
gB:
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(aK+hn))))
	nN = base.I32_div_s(sB*127, hl-nM)
	if nN == 0 {
		goto o
	}
	dy = nN
	goto bc
gA:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(dw+bK*hm+int32(uint32(aK)>>3)))))
	if int32(uint32(sA)>>(uint((aK^-1)&7)%32))&1 != 0 {
		dy = 127
		goto bc
	}
	goto o
gC:
	if 64 < dz {
		dD = a1 - D
		goto ae
	}
	goto o
gD:
	aL = nQ<<24 | ni
	a7 = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = 2130706432
	if a7&nR == nR {
		dD = aL
		goto ae
	}
	bL = int32(uint32(aL)>>24) & 127
	if bL == 0 {
		hv = aL
		goto be
	}
	if bL == 127 {
		goto gE
	}
	nS = 127
	hq = int32(uint32(a7)>>24) & nS
	if hq == nS {
		hv = aL
		goto be
	}
	dA = 127
	dB = base.I32_div_u_s((hq^dA)*bL, dA)
	hr = 16
	a8 = 255
	dC = bL ^ dA
	hs = 65535
	ht = dB + dC
	sJ = base.I32_div_u_s((dB*(int32(uint32(a7)>>(uint(hr)%32))&a8)+dC*(int32(uint32(aL)>>(uint(hr)%32))&a8))&hs, ht)
	sK = base.I32_div_u_s(bL*hq, dA)
	hu = 8
	sL = base.I32_div_u_s((int32(uint32(a7)>>(uint(hu)%32))&a8*dB+dC*(int32(uint32(aL)>>(uint(hu)%32))&a8))&hs, ht)
	sM = base.I32_div_u_s((a7&a8*dB+dC*(aL&a8))&hs, ht)
	hv = sJ<<(uint(hr)%32) + sK<<24 + sL<<(uint(hu)%32) + sM
be:
	nT = hv
gF:
	dD = nT
	goto ae
gE:
	nT = a7
	goto gF
ac:
	bM = bM + 1
	goto gs
gt:
	nU = hy << 3
	goto gu
p:
	aq = aq + 1
	goto gv
bf:
	nX = aq + dx
	sR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if sR < nX {
		goto p
	}
	sS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	if nX < sS {
		goto p
	}
	sT = *(*int32)(unsafe.Add(a, uint32(l)))
	sU = *(*int32)(unsafe.Add(a, uint32(sT+hx<<2)))
	hA = sU + dx + aq
	if nW == 8 {
		goto gG
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = sV
	m.StepsLeft = b - 1
	nY = Fn13596(m, y, c+80)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	if nY == 0 {
		goto M
	}
	sX = *(*int32)(unsafe.Add(a, uint32(nY)+16))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(sX)
	goto p
gx:
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(aq+(dw+nU)))))
	hz = base.I32_div_s(sQ<<3+int32(uint32(hl)>>(uint(hw)%32)), hl-hw)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hz
	if hz == 0 {
		goto p
	}
	nW = hz
	goto bf
gw:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(hy+dw+int32(uint32(aq)>>3)))))
	if int32(uint32(sP)>>(uint((aq^-1)&7)%32))&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
		goto p
	}
	nV = 8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = nV
	nW = nV
	goto bf
gG:
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(rx)
	goto p
fv:
	m.StepsLeft = b - 1
	Fn4966(m, aE)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	goto fw
fx:
	og = float64(19200)
	dK = base.F64_div(oc, og)
	oh = base.F64_convert_i32_s(aI)
	oi = base.F64_mul(as, oh)
	oj = base.F64_convert_i32_s(aH)
	ok = base.F64_mul(ar, oj)
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = base.I32_trunc_sat_f64_s(base.F64_sub(bQ, base.F64_mul(dK, base.F64_sub(oi, ok))))
	dL = base.F64_div(dJ, og)
	ol = base.F64_mul(as, oj)
	om = base.F64_mul(ar, oh)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dL, base.F64_add(ol, om)), bR))
	on = base.F64_convert_i32_s(aG)
	oo = base.F64_mul(as, on)
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = base.I32_trunc_sat_f64_s(base.F64_sub(bQ, base.F64_mul(dK, base.F64_sub(oo, ok))))
	op = base.F64_mul(ar, on)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dL, base.F64_add(op, ol)), bR))
	oq = base.F64_convert_i32_s(aF)
	or = base.F64_mul(ar, oq)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = base.I32_trunc_sat_f64_s(base.F64_sub(bQ, base.F64_mul(dK, base.F64_sub(oo, or))))
	os = base.F64_mul(as, oq)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dL, base.F64_add(os, op)), bR))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = base.I32_trunc_sat_f64_s(base.F64_sub(bQ, base.F64_mul(dK, base.F64_sub(oi, or))))
	*(*int32)(unsafe.Add(a, uint32(x))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dL, base.F64_add(os, om)), bR))
	goto fy
fz:
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn13650(m, s7)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn4966(m, K)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	goto fC
fV:
	m.StepsLeft = b - 1
	Fn4966(m, K)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto fW
fT:
	m.StepsLeft = b - 1
	Fn4966(m, K)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	goto fU
fe:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if n1&192 != 128 {
		r = L
		v = bN
		goto b
	}
	r = n1&63 | L<<6&1984
	v = 2
	goto b
fc:
	hK = -55
	goto a1
fd:
	hK = -87
	goto a1
e9:
	r = 38
	v = 1
	goto b
e7:
	n8 = r | 61440
	goto e8
}
func Fn17027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mr, aA, aZ, cc, E, cd, ms, mt, mu, gE, ce, gF, Z, mv, df, aa int32
	var mw, dg, dh, mx, my, gG, mz, a0, gH, gI, mA, gJ, mB, mC, mD, mE int32
	var gK, mF, di, mG, x, mH, c, e, gL, d, i, cf, mI, gM, mJ, mK int32
	var mL, cg, mM, mN, gN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, gO, mX int32
	var mY, mZ, m0, gP, m1, m2, m3, ch, m4, m5, m6, m7, m8, dj, m9, na int32
	var nb, dk, nc, nd, ne, nf, dl, gQ, gR, ng, nh, ni, gS, am, gT, dm int32
	var y, gU, ci, dn, gV, gW, nj, nk, nl, gX, nm, gY, nn, no, gZ, g0 int32
	var np, aB, z, nq, g1, a1, nr, ns, nt, nu, nv, cj, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, C, nH, g2, nI, nJ, nK, nL, do, g3 int32
	var nM, dp, an, dq, g4, aC, dr, ab, ac, g5, g6, nN, nO, nP, ds, dt int32
	var du, g7, nQ, nR, nS, g8, g9, dv, nT, nU, nV, ha, nW, nX, ao, ap int32
	var hb, hc, nY, dw, nZ, n0, a2, hd, n1, he, n2, n3, hf, n4, n5, n6 int32
	var ck, n7, n8, n9, oa, ob, oc, od, hg, oe, of, og, dx, hh, dy, cl int32
	var hi, hj, oh, oi, dz, hk, hl, oj, hm, hn, ok, n, ol, ho, om, on int32
	var hp, dA, oo, op, oq, or, hq, os, hr, ot, ou, ov, hs, ht, ow, ox int32
	var oy, oz, oA, oB, oC, oD, oE, oF, oG, hu, oH, oI, oJ, oK, oL, oM int32
	var oN, oO, hv, oP, oQ, oR, oS, oT, oU, oV, dB, oW, oX, hw, oY, oZ int32
	var D, dC, dD, o0, dE, o1, o2, o3, o4, a3, o5, o6, cm, dF, hx, o7 int32
	var o8, o9, pa, pb, pc, pd, pe, hy, pf, hz, cn, pg, dG, dH, dI, hA int32
	var ph, pi, hB, hC, pj, pk, pl, hD, pm, co, cp, cq, hE, dJ, dK, dL int32
	var dM, dN, pn, aD, po, hF, hG, pp, R, k, F, cr, j, pq, cs, aE int32
	var pr, dO, a4, ps, pt, pu, pv, pw, px, ad, hH, py, pz, hI, hJ, ct int32
	var a5, a6, pA, hK, pB, ae, dP, hL, cu, cv, hM, dQ, hN, hO, pC, hP int32
	var hQ, cw, pD, hR, hS, hT, hU, pE, pF, dR, dS, dT, hV, pG, pH, hW int32
	var hX, hY, hZ, cx, h0, pI, pJ, dU, dV, dW, h1, pK, pL, h2, h3, cy int32
	var pM, pN, h4, cz, pO, dX, pP, dY, h5, pQ, pR, pS, pT, cA, dZ, pU int32
	var pV, cB, a7, h6, pW, pX, h7, h8, pY, d0, a8, aF, pZ, p0, d1, aG int32
	var d2, l, cC, h9, d3, ia, ib, p1, ic, id, cD, p2, ie, ig, ih, ii int32
	var p3, p4, d4, d5, d6, ij, p5, p6, ik, il, im, in, cE, io, p7, p8 int32
	var d7, d8, d9, ip, p9, qa, iq, ir, S, qb, N, cF, is, cG, cH, it int32
	var ea, iu, iv, qc, iw, ix, cI, qd, iy, iz, iA, iB, qe, qf, eb, ec int32
	var ed, iC, qg, qh, iD, iE, iF, iG, cJ, iH, qi, qj, ee, ef, eg, iI int32
	var qk, ql, iJ, iK, G, qm, qn, iL, qo, qp, qq, qr, iM, qs, qt, h int32
	var qu, a9, qv, qw, qx, qy, qz, iN, qA, qB, qC, qD, iO, iP, qE, qF int32
	var qG, qH, iQ, qI, qJ, qK, qL, qM, eh, aH, O, qN, ei, H, iR, cK int32
	var cL, iS, ej, iT, iU, qO, iV, iW, cM, qP, iX, iY, iZ, i0, qQ, qR int32
	var ek, el, em, i1, qS, qT, i2, i3, i4, i5, cN, i6, qU, qV, en, eo int32
	var ep, i7, qW, qX, i8, i9, I, qY, qZ, ja, jb, q0, q1, q2, jc, q3 int32
	var q4, q5, jd, je, jf, jg, eq, q6, er, es, et, jh, q7, q8, q9, ra int32
	var rb, ji, jj, rc, eu, rd, re, rf, rg, ev, cO, o, rh, ba, ri, rj int32
	var rk, rl, rm, rn, ro, rp, jk, jl, jm, rq, rr, rs, rt, jn, ru, rv int32
	var jo, rw, rx, ry, bb, T, ew, rz, rA, rB, rC, ex, jp, jq, ey, rD int32
	var rE, aq, p, rF, bc, rG, rH, rI, rJ, rK, rL, rM, rN, jr, js, rO int32
	var rP, rQ, rR, jt, rS, rT, bd, rU, rV, rW, rX, rY, rZ, r0, ju, r1 int32
	var ez, af, jv, eA, r2, jw, eB, jx, r3, jy, jz, r4, r5, jA, r6, r7 int32
	var r8, r9, sa, sb, sc, jB, sd, se, be, sf, sg, jC, sh, cP, eC, jD int32
	var jE, si, aI, bf, cQ, cR, jF, jG, cS, jH, jI, sj, jJ, eD, jK, eE int32
	var eF, jL, sk, sl, sm, jM, jN, sn, so, jO, bg, ar, P, bh, aJ, bi int32
	var bj, bk, aK, aL, bl, aM, aN, U, cT, jP, jQ, sp, sq, sr, jR, eG int32
	var jS, ss, jT, bm, bn, as, jU, Q, at, au, cU, ag, bo, V, bp, bq int32
	var ah, br, bs, bt, bu, bv, bw, bx, jV, st, eH, su, sv, sw, sx, sy int32
	var eI, eJ, eK, jW, sz, sA, jX, eL, jY, sB, eM, sC, jZ, sD, eN, eO int32
	var j0, eP, sE, j1, by, sF, eQ, j2, ai, cV, sG, bz, q, sH, sI, sJ int32
	var eR, sK, sL, sM, sN, eS, sO, sP, sQ, sR, eT, eU, cW, sS, j3, j4 int32
	var sT, sU, j5, sV, sW, eV, j6, sX, bA, bB, sY, sZ, eW, j7, eX, eY int32
	var J, aj, r, W, eZ, cX, X, bC, av, A, j8, K, ak, s0, s1, j9 int32
	var bD, ka, s2, s3, cY, kb, e0, e1, kc, kd, ke, kf, s4, e2, kg, kh int32
	var e3, ki, kj, s5, kk, kl, e4, s6, km, kn, ko, kp, s7, s8, e5, e6 int32
	var e7, kq, s9, ta, kr, ks, kt, ku, cZ, kv, tb, tc, e8, e9, fa, kw int32
	var td, te, kx, ky, fb, fc, kz, kA, fd, kB, kC, tf, kD, kE, fe, tg int32
	var kF, kG, kH, kI, th, ti, ff, fg, fh, kJ, tj, tk, kK, kL, kM, kN int32
	var c0, kO, tl, tm, fi, fj, fk, kP, tn, to, kQ, kR, fl, fm, kS, kT int32
	var fn, kU, kV, tp, kW, kX, fo, tq, kY, kZ, k0, k1, tr, ts, fp, fq int32
	var fr, k2, tt, tu, k3, k4, k5, k6, c1, k7, tv, tw, fs, ft, fu, k8 int32
	var tx, ty, k9, la, fv, tz, lb, lc, ld, tA, le, lf, tB, bE, lg, lh int32
	var bF, fw, li, lj, lk, ll, c2, lm, ln, lo, tC, lp, fx, lq, tD, tE int32
	var lr, ls, tF, tG, lt, lu, lv, s, tH, lw, lx, fy, tI, fz, fA, fB int32
	var ly, tJ, tK, lz, lA, tL, bG, t, tM, tN, tO, fC, tP, lB, tQ, lC int32
	var fD, c3, tR, fE, lD, fF, tS, fG, fH, fI, lE, tT, tU, lF, lG, lH int32
	var tV, tW, bH, u, tX, tY, tZ, fJ, t0, lI, t1, t2, lJ, lK, c4, t3 int32
	var lL, t4, c5, B, t5, t6, t7, fK, t8, t9, ua, al, ub, uc, ud, ue int32
	var fL, uf, ug, uh, ui, fM, fN, Y, uj, L, uk, fO, fP, ul, fQ, um int32
	var un, uo, up, bI, uq, ur, bJ, us, ut, lM, lN, uu, lO, lP, fR, uv int32
	var fS, fT, fU, lQ, uw, ux, lR, lS, lT, fV, uy, fW, fX, fY, lU, uz int32
	var uA, lV, lW, lX, uB, uC, uD, uE, uF, uG, uH, uI, fZ, uJ, f0, uK int32
	var uL, uM, uN, c6, f1, lY, uO, lZ, uP, uQ, v, w, l2, bK, bL, c7 int32
	var bM, bN, c8, bO, bP, bQ, bR, bS, bT, aO, c9, bU, bV, bW, bX, bY int32
	var l3, f2, f3, f4, f5, l4, f6, f7, l5, f8, f9, ga, gb, gc, gd, ge int32
	var gf, bZ, gg, b0, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, uR, uS int32
	var uT, uU, uV, gs, uW, uX, uY, uZ, gt, l6, gu, da, u0, l7, l8, u1 int32
	var l9, u2, u3, u4, ma, aw, aP, ax, aQ, b1, ay, b2, b3, b4, b5, az int32
	var b6, b7, mb, mc, u5, u6, db, gv, dc, aR, gw, gx, dd, u7, u8, u9 int32
	var va, vb, f, g int32
	var de, md, me, mf, mg, vc, mh, mi, aS, gy, mj, mk, vd, aT, gz, ml int64
	var mm, ve, aU, gA, mn, mo, vf, vg, b8, b9, aV, gB, aW, aX, aY, mp int64
	var mq, ca, gC, gD, cb int64
	_, _, _, _, _, _ = na, nD, n9, oD, oS, oY
	mr = m.G0
	aA = mr - 288
	m.G0 = aA
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ | 64
	cc = 2
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+83)))
	if ms != 0 {
		f = aA
		g = cc
		goto b
	}
	if aZ&64 != 0 {
		goto aU
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if mt != 0 {
		goto aV
	}
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(E)+296))
	df = 0
	if base.B2i32(mv == df)|base.B2i32(aZ&2097152 == df) == df {
		goto aX
	}
	if ce == 0 {
		goto T
	}
	dh = ce
aY:
	mx = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if mx != 0 {
		goto T
	}
	my = *(*int32)(unsafe.Add(a, uint32(E)+296))
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = my
	*(*int32)(unsafe.Add(a, uint32(E)+296)) = dh
T:
	gG = 0
	if Z == gG {
		goto U
	}
	mz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if mz <= 0 {
		goto U
	}
	a0 = Z + 52
	gH = gG
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = a0 - 28
	mA = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 0 <= mA {
		goto V
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(E)+44))
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(a0-31))))
	if mB&4 == 0 {
		goto V
	}
	mC = *(*int32)(unsafe.Add(a, uint32(a0)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+24))
	m.StepsLeft = b - 1
	Fn16863(m, E, mE)
	a = m.M
	b = m.StepsLeft
V:
	gK = gH + 1
	mF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gK < mF {
		a0 = a0 + 48
		gH = gK
		goto aZ
	}
U:
	di = Z + 8
	mG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 0 < mG {
		goto a0
	}
	co = l1
	cp = E
	cq = aA
	hE = cc
	dJ = cd
	dK = aZ
	dL = Z
	dM = gF
	dN = di
a1:
	pn = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	if pn != 0 {
		f = cq
		g = hE
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(co)+24))
	po = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 2 <= po {
		goto a2
	}
	aI = co
	bf = cp
	cQ = cq
	cR = dJ
	jF = dK
	jG = dL
	cS = dM
	jH = dN
a3:
	jI = *(*int32)(unsafe.Add(a, uint32(cS)))
	if jI <= 0 {
		goto a4
	}
	jJ = cS + 8
	eD = jJ
	jK = jI
	eE = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eD)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if jL != 142 {
		goto a6
	}
	sk = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(sk))))
	if sl == 180 {
		goto W
	}
a7:
	sm = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	jM = sm | eE
	jN = jK - 1
	if jN != 0 {
		eD = eD + 16
		jK = jN
		eE = jM
		goto a5
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	db = aI
	gv = bf
	dc = sn
	aR = cQ
	gw = cR
	gx = jM
X:
	dd = 0
	if dc == dd {
		f = aR
		g = dd
		goto b
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(dc)))
	u8 = *(*int32)(unsafe.Add(a, uint32(gw)+136))
	if u8 < u7 {
		goto a8
	}
	if gx&4194312 == 0 {
		f = aR
		g = dd
		goto b
	}
	va = *(*int32)(unsafe.Add(a, uint32(db)+4))
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = va | 262144
	f = aR
	g = dd
b:
	m.G0 = f + 288
	m.StepsLeft = b
	return g
aU:
	f = aA
	g = 1
	goto b
aV:
	mu = *(*int32)(unsafe.Add(a, uint32(E)+100))
	gE = mu + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = gE
	*(*int32)(unsafe.Add(a, uint32(E)+100)) = gE
	goto aW
aX:
	if ce == 0 {
		goto a9
	}
	dg = ce
ba:
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = 1
	dh = dg
	goto aY
a9:
	m.StepsLeft = b - 1
	aa = Fn16258(m, cd, 36)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if aa == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = 0
	de = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = de
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(aa))) = de
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = aa
	dg = aa
	goto ba
a:
	m.StepsLeft = b
	return 0
bb:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	f = aA
	g = cc
	goto b
a0:
	x = l0
	mH = l1
	c = E
	e = di
	gL = 0
	d = aA
	i = cc
	cf = cd
	mI = aZ
	gM = Z
	mJ = gF
	mK = di
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mL != 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if cg == 0 {
		goto bd
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if gR == gQ {
		goto f
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ng != 0 {
		goto f
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if nh&1 == 0 {
		goto be
	}
bf:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	if gS&1024 != 0 {
		goto f
	}
	am = gR
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 0 < gT {
		goto bh
	}
bi:
	nm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if nm != 0 {
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if gY != 0 {
		am = gY
		goto bg
	}
f:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if nn&1 == 0 {
		goto bj
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)))
	gZ = *(*int32)(unsafe.Add(a, uint32(no)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if g0 != 0 {
		goto bk
	}
	hm = -32768
bl:
	hn = gZ + hm<<4
bm:
	ok = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.StepsLeft = b - 1
	n = Fn16392(m, c, gQ, cg, ok)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	if n == 0 {
		f = d
		g = i
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if 65535 <= uint32(ho) {
		goto bn
	}
	hp = 1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ho + hp
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+43)))
	if dA == hp {
		goto bo
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if op&8 != 0 {
		goto bp
	}
	if dA == 0 {
		goto t
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	os = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	if 0 < os {
		hs = dA
		ht = hq
		goto bq
	}
	hr = hq
br:
	m.StepsLeft = b - 1
	ot = Fn16841(m, c, n)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	if ot != 0 {
		f = d
		g = i
		goto b
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(n)+43)))
	hs = ov
	ht = hr
bq:
	switch hs&255 - 1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
g:
	oL = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(oL)
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	oN = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+34)) = uint16(oN)
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if oO&4 != 0 {
		goto bu
	}
bv:
	*(*uint16)(unsafe.Add(a, uint32(n)+34)) = uint16(oM)
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(ht)
t:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if pe&2 == 0 {
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(e)+32))
	pf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(pf)+8))
	if hz != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = hy
	m.StepsLeft = b - 1
	Fn16295(m, c, 8511078, d+112)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	pl = pk | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(pl)
	f = d
	g = i
	goto b
by:
	co = mH
	cp = c
	cq = d
	hE = i
	dJ = cf
	dK = mI
	dL = gM
	dM = mJ
	dN = mK
	goto a1
s:
	hD = gL + 1
	pm = *(*int32)(unsafe.Add(a, uint32(gM)))
	if hD < pm {
		e = e + 48
		gL = hD
		goto bc
	}
	goto by
u:
	base.MemoryFill(m, D, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dD != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = e
	m.StepsLeft = b - 1
	o5 = Fn16394(m, dC, 8799521, d+128)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	cm = o5
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = cm
	dF = mW
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dF)+44))
	if hx != 0 {
		dF = hx
		goto bA
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	m.StepsLeft = b - 1
	Fn17011(m, c, o7, D+34, D+4)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	o9 = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+43)) = uint8(o9)
	pa = 65535
	*(*uint16)(unsafe.Add(a, uint32(D)+32)) = uint16(pa)
	pb = 200
	*(*uint16)(unsafe.Add(a, uint32(D)+38)) = uint16(pb)
	pc = *(*int32)(unsafe.Add(a, uint32(D)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = pc | 16896
	pd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pd != 0 {
		f = d
		g = i
		goto b
	}
	goto t
bd:
	mM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gN = mN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gN
	mO = *(*int32)(unsafe.Add(a, uint32(c)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+140))
	if mP <= gN {
		goto bB
	}
	mR = *(*int32)(unsafe.Add(a, uint32(mM)))
	m.StepsLeft = b - 1
	mS = Fn16679(m, x, mR)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if mS != 0 {
		f = d
		g = i
		goto b
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mU - 1
	mV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if gO != 0 {
		goto bC
	}
	mZ = *(*int32)(unsafe.Add(a, _consts[39]))
	if mZ != 0 {
		goto bD
	}
	nd = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	ne = m.T0[nd].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	dl = ne
bE:
	if dl != 0 {
		D = dl
		goto u
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	f = d
	g = i
	goto b
bB:
	m.StepsLeft = b - 1
	Fn16295(m, c, 8547357, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bC:
	m.StepsLeft = b - 1
	mX = Fn16258(m, gO, 80)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	dl = mX
	goto bE
bD:
	m0 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	gP = m.T0[m0].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(m2) <= 79 {
		goto bF
	}
bG:
	md = *(*int64)(unsafe.Add(a, _consts[43]))
	if md <= 0 {
		goto Z
	}
	me = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	mf = base.I64_extend_i32_s(gP)
	if md-mf <= me {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
Z:
	m3 = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	ch = m.T0[m3].(func(*base.Module, int32) int32)(m, gP)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	if ch == 0 {
		goto Y
	}
	m5 = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m6 = m.T0[m5].(func(*base.Module, int32) int32)(m, ch)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, _consts[44]))
	dj = m6 + m8
	*(*int32)(unsafe.Add(a, _consts[44])) = dj
	m9 = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(m9) < uint32(dj) {
		goto bI
	}
bJ:
	na = 13710288
	nb = *(*int32)(unsafe.Add(a, _consts[48]))
	dk = nb + 1
	*(*int32)(unsafe.Add(a, _consts[48])) = dk
	nc = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(dk) <= uint32(nc) {
		D = ch
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = dk
	D = ch
	goto u
bF:
	*(*int32)(unsafe.Add(a, _consts[42])) = 80
	goto bG
bH:
	*(*int32)(unsafe.Add(a, _consts[45])) = 1
	mg = *(*int64)(unsafe.Add(a, _consts[50]))
	if base.B2i32(mg == 0)|base.B2i32(me < mg-mf) != 0 {
		goto Z
	}
	goto Y
bI:
	*(*int32)(unsafe.Add(a, _consts[47])) = dj
	goto bJ
w:
	m.StepsLeft = b - 1
	Fn17011(m, c, dB, z+34, z+4)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if nM == 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	goto t
bk:
	dz = gZ + 12
	hk = -1
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = hk + 1
	oj = *(*int32)(unsafe.Add(a, uint32(dz)))
	if oj != g0 {
		dz = dz + 16
		hk = hl
		goto bM
	}
	hm = hl
	goto bl
bj:
	hn = e + 44
	goto bm
bN:
	if gS&8 != 0 {
		goto bO
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	z = Fn16380(m, aB, 80)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if z == 0 {
		f = d
		g = i
		goto b
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if g1 == 0 {
		goto bP
	}
	cj = g1
bQ:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	nw = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	nx = Fn16371(m, aB, nw)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	nz = 200
	*(*uint16)(unsafe.Add(a, uint32(z)+38)) = uint16(nz)
	nA = 65535
	*(*uint16)(unsafe.Add(a, uint32(z)+32)) = uint16(nA)
	*(*int32)(unsafe.Add(a, uint32(z))) = nx
	nB = *(*int32)(unsafe.Add(a, uint32(z)+28))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = nB | 16896
	nC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	nD = Fn16862(m, c, e, nC, 1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+83)))
	if nF != 0 {
		f = d
		g = i
		goto b
	}
	nG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	C = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = nH | 67108864
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	if g2&2 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cj
	nK = g2 | 512
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(nK)
	nL = *(*int32)(unsafe.Add(a, uint32(cj)))
	do = 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = nL + do
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	nM = base.B2i32(uint32(do) < uint32((g3+121)&255))
	if uint32(do) < uint32((g3+121)&255) {
		a2 = C
		goto aa
	}
	dp = -1
	an = C
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)+24))
	g4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 0 < g4 {
		goto bT
	}
	hc = dp
bU:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(an)+5)))
	if nY&32 == 0 {
		a2 = an
		goto aa
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)+44))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if nZ == n0 {
		dp = hc
		an = dw
		goto bS
	}
	a2 = dw
aa:
	hd = *(*int32)(unsafe.Add(a, uint32(aB)+188))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	he = 0
	if base.B2i32(n1 < hd)|base.B2i32(hd <= he) == he {
		goto bV
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hf = n3 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hf
	n4 = *(*int32)(unsafe.Add(a, uint32(c)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+140))
	if n5 <= hf {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 8513122
	ck = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = am
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if n7&32 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	oe = Fn17030(m, x, C)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if oe == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	f = d
	g = i
	goto b
be:
	ni = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ni != 0 {
		goto f
	}
	goto bf
bh:
	dm = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = am + 12 + dm*24
	gU = *(*int32)(unsafe.Add(a, uint32(y)))
	ci = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ci+cg))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ci+gU))))
	if dn == gV {
		goto b0
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[51]))))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[51]))))
	if nk != nl {
		goto b1
	}
b2:
	ci = ci + 1
	goto bZ
b1:
	gX = dm + 1
	if gX != gT {
		dm = gX
		goto bY
	}
	goto bi
b0:
	if dn != 0 {
		goto b2
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if gW == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = gU
	m.StepsLeft = b - 1
	Fn16295(m, c, gW, d+272)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = cg
	m.StepsLeft = b - 1
	Fn16295(m, c, 8563054, d+256)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bP:
	m.StepsLeft = b - 1
	a1 = Fn16380(m, aB, 20)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = a1
	if a1 != 0 {
		goto b3
	}
b4:
	m.StepsLeft = b - 1
	Fn16260(m, aB, z)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	f = d
	g = i
	goto b
b5:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	*(*uint8)(unsafe.Add(a, uint32(a1)+18)) = uint8(nv)
	cj = a1
	goto bQ
b3:
	m.StepsLeft = b - 1
	ns = Fn16850(m, c, 10771, a1)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	if ns != 0 {
		goto b5
	}
	goto b4
bR:
	nI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = nI
	m.StepsLeft = b - 1
	Fn16295(m, c, 8939349, d+240)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bT:
	aC = g4
	dr = 0
	ab = dp
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = dq + 8 + dr*48
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if g5 == 0 {
		ao = aC
		ap = ab
		goto e
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+15)))
	if g6&2 != 0 {
		ao = aC
		ap = ab
		goto e
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+13)))
	if nN&4 != 0 {
		ao = aC
		ap = ab
		goto e
	}
	if g6&1 == 0 {
		goto b7
	}
b8:
	nP = *(*int32)(unsafe.Add(a, uint32(y)))
	ds = g5
	dt = nP
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if du == g7 {
		goto ca
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[51]))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[51]))))
	if nU != nV {
		ao = aC
		ap = ab
		goto e
	}
cb:
	ha = 1
	ds = ds + ha
	dt = dt + ha
	goto b9
cc:
	hc = ap
	goto bU
e:
	hb = dr + 1
	if hb < ao {
		aC = ao
		dr = hb
		ab = ap
		goto b6
	}
	goto cc
b7:
	nO = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if nO != 0 {
		ao = aC
		ap = ab
		goto e
	}
	goto b8
cd:
	nW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = nW
	m.StepsLeft = b - 1
	Fn16295(m, c, 8512970, d+224)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	f = d
	g = i
	goto b
ca:
	if du != 0 {
		goto cb
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = nQ + 1
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+13)))
	nS = nR | 128
	*(*uint16)(unsafe.Add(a, uint32(ac)+13)) = uint16(nS)
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = z
	g8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if g8&8192 != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = g8 | 8192
	if ab < 0 {
		goto ce
	}
	dv = ab
cf:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = dv
	nT = *(*int32)(unsafe.Add(a, uint32(dq)))
	ao = nT
	ap = dv
	goto e
ce:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g9 + 1
	dv = g9
	goto cf
bV:
	m.StepsLeft = b - 1
	Fn16295(m, c, 8502992, 0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bW:
	m.StepsLeft = b - 1
	Fn16295(m, c, 8547357, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	f = d
	g = i
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = am
	og = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = og - 1
	dx = C
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	if hh != 0 {
		dx = hh
		goto cg
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cl == 0 {
		goto ch
	}
	if dy == 0 {
		dB = cl
		goto w
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dy)))
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if hi == hj {
		dB = cl
		goto w
	}
	oh = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = hj
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = hi
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = oh
	m.StepsLeft = b - 1
	Fn16295(m, c, 8482345, d+208)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	f = d
	g = i
	goto b
bX:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if n8&4 != 0 {
		goto ci
	}
cj:
	ob = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = ob
	m.StepsLeft = b - 1
	oc = Fn16679(m, x, a2)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = hg
	if oc == hg {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	f = d
	g = i
	goto b
ci:
	vc = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 10787
	m.StepsLeft = b - 1
	n9 = Fn16679(m, x, C)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = vc
	goto cj
ch:
	dB = dy
	goto w
bn:
	om = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = om
	m.StepsLeft = b - 1
	Fn16295(m, c, 8867595, d+144)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	f = d
	g = i
	goto b
bo:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	hr = oo
	goto br
bp:
	oq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = oq
	m.StepsLeft = b - 1
	Fn16295(m, c, 8563054, d+192)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bs:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if oF&1 == 0 {
		goto ck
	}
cl:
	hu = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if hu == 0 {
		goto g
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+18)))
	oI = *(*int32)(unsafe.Add(a, uint32(cf)+32))
	if uint32(oH) <= uint32(int32(uint32(oI)>>7)&1) {
		goto g
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = oJ
	m.StepsLeft = b - 1
	Fn16295(m, c, 8939104, d+176)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	goto g
bt:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+35)))
	if ow&128 != 0 {
		goto ac
	}
	ox = *(*int32)(unsafe.Add(a, uint32(n)+60))
	oy = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+28))
	if ox == oz {
		goto ac
	}
	oA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = oA
	m.StepsLeft = b - 1
	Fn16295(m, c, 8727287, d+160)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
ac:
	oC = *(*int32)(unsafe.Add(a, uint32(n)+44))
	m.StepsLeft = b - 1
	oD = Fn16862(m, c, e, oC, 1)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	goto g
ck:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if oG&32 == 0 {
		goto g
	}
	goto cl
bu:
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	oP = hv | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(oP)
	oQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	m.StepsLeft = b - 1
	oS = Fn17030(m, x, oR)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	oV = oU&65531 | hv&4
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(oV)
	goto bv
bK:
	oX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if oX&8192 != 0 {
		goto cm
	}
	hw = 8510998
cn:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = hw
	m.StepsLeft = b - 1
	oY = Fn16679(m, x, C)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto bL
cm:
	hw = 8511429
	goto cn
bz:
	m.StepsLeft = b - 1
	o0 = Fn18585(m, dD)
	a = m.M
	b = m.StepsLeft
	dE = o0 + 1
	mh = base.I64_extend_i32_u(dE)
	if dC != 0 {
		goto co
	}
	m.StepsLeft = b - 1
	o3 = Fn16244(m, mh)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	a3 = o3
cp:
	if a3 == 0 {
		goto cq
	}
	if dE == 0 {
		cm = a3
		goto v
	}
	base.MemoryCopy(m, a3, dD, dE)
	cm = a3
	goto v
co:
	m.StepsLeft = b - 1
	o1 = Fn16258(m, dC, mh)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	a3 = o1
	goto cp
cq:
	cm = 0
	goto v
bw:
	cn = hz
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pg = *(*int32)(unsafe.Add(a, uint32(cn)))
	dG = pg
	dH = hy
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if dI == hA {
		goto ct
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[51]))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[51]))))
	if ph != pi {
		goto cu
	}
cv:
	hB = 1
	dG = dG + hB
	dH = dH + hB
	goto cs
cu:
	hC = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if hC != 0 {
		cn = hC
		goto cr
	}
	goto bx
ct:
	if dI != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cn
	goto s
ad:
	*(*int32)(unsafe.Add(a, uint32(F)+96)) = 0
	m.StepsLeft = b - 1
	Fn16295(m, k, 8652411, F+96)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	f = F
	g = 2
	goto b
a2:
	hF = 0
	hG = aD + 8
	pp = aD + 16
	R = co
	k = cp
	F = cq
	cr = hF
	j = aD + 56
	pq = aD + 32
	cs = 1
	aE = hF
	pr = dJ
	dO = aD
	a4 = hG
	ps = hG
	pt = dK
	pu = dL
	pv = dM
	pw = dN
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if px == 0 {
		cP = cr
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ad == 0 {
		cP = cr
		goto h
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if hH&4 == 0 {
		goto ae
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if py&8 != 0 {
		goto ad
	}
	pz = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if pz != 0 {
		goto ad
	}
	hI = int32(*(*int16)(unsafe.Add(a, uint32(ad)+34)))
	if hI <= 0 {
		goto i
	}
	hJ = 0
	ct = hI
	a5 = hJ
	a6 = hJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hK = pA + a6*12
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+10)))
	if pB&2 != 0 {
		cB = ct
		a7 = a5
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(hK)))
	dP = pp
	hL = cs
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(dP)))
	cv = 0
	if ae == cv {
		cw = cv
		goto ag
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if hM == 0 {
		cw = cv
		goto ag
	}
	dQ = ae + 1
	hN = hM
	hO = cv
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(hN&255)+uint32(_consts[51]))))
	hP = pC + hO
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if hQ != 0 {
		dQ = dQ + 1
		hN = hQ
		hO = hP
		goto cy
	}
	cw = hP
ag:
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+34)))
	hR = cw & 255
	hS = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(cu+cw&15)+64)))
	hU = hS + hT*12
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+7)))
	if hR != pE {
		goto ah
	}
	pF = *(*int32)(unsafe.Add(a, uint32(hU)))
	dR = ae
	dS = pF
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if dT == hV {
		goto cA
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[51]))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+uint32(_consts[51]))))
	if pG != pH {
		goto ah
	}
cB:
	hW = 1
	dR = dR + hW
	dS = dS + hW
	goto cz
cC:
	aI = R
	bf = k
	cQ = F
	cR = pr
	jF = pt
	jG = pu
	cS = pv
	jH = pw
	goto a3
h:
	eC = 1
	jD = 48
	jE = aE + eC
	si = *(*int32)(unsafe.Add(a, uint32(dO)))
	if jE < si-eC {
		cr = cP
		j = j + jD
		cs = cs + eC
		aE = jE
		a4 = a4 + jD
		goto cw
	}
	goto cC
ae:
	d0 = hH & 32
	if int32(uint32(d0)>>5) != 0 {
		goto cD
	}
	a8 = 2
cE:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+40))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if pZ&8 != 0 {
		goto cF
	}
	if aF == 0 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aF != 0 {
		goto cG
	}
cH:
	r6 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	r7 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	m.StepsLeft = b - 1
	r8 = Fn16785(m, k, r6, r7)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = r8
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	sb = sa | 4096
	*(*uint16)(unsafe.Add(a, uint32(j)+13)) = uint16(sb)
	sc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = sc | 1073741824
y:
	if cr != 0 {
		be = 1
		goto ai
	}
	jB = 0
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+13)))
	if sd&8 == jB {
		be = jB
		goto ai
	}
	se = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	be = base.B2i32(se != 0)
ai:
	if d0 == 0 {
		goto aj
	}
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	if sf&8 == 0 {
		goto aj
	}
	sg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if sg != 0 {
		goto z
	}
	if be != 0 {
		goto z
	}
	cP = 0
	goto h
i:
	pY = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if pY == 0 {
		goto ae
	}
	f = F
	g = 2
	goto b
cI:
	h7 = a6 + 1
	h8 = int32(*(*int16)(unsafe.Add(a, uint32(ad)+34)))
	if h7 < h8 {
		ct = h8
		a5 = 0
		a6 = h7
		goto af
	}
	goto i
x:
	h6 = a6 + 1
	if h6 < base.I32_extend16_s(cB) {
		ct = cB
		a5 = a7
		a6 = h6
		goto af
	}
	if a7 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = a7
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	pX = pW | 10240
	*(*uint16)(unsafe.Add(a, uint32(j)+13)) = uint16(pX)
	goto i
cJ:
	m.StepsLeft = b - 1
	cz = Fn16778(m, k, a5, 0)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if cz == 0 {
		goto cI
	}
	dX = 0
	if ae == dX {
		dZ = dX
		goto ak
	}
	m.StepsLeft = b - 1
	pP = Fn18585(m, ae)
	a = m.M
	b = m.StepsLeft
	dY = pP + 1
	mi = base.I64_extend_i32_u(dY)
	h5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if h5 != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	pS = Fn16244(m, mi)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	cA = pS
cL:
	if cA == 0 {
		dZ = dX
		goto ak
	}
	if dY != 0 {
		goto cM
	}
cN:
	dZ = cA
ak:
	pU = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz+pU<<2))) = dZ
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+34)))
	cB = pV
	a7 = cz
	goto x
cO:
	if 0 <= cy {
		goto cP
	}
cQ:
	h4 = hL - 1
	if h4 != 0 {
		dP = dP + 48
		hL = h4
		goto cx
	}
	cB = ct
	a7 = a5
	goto x
A:
	goto cO
ah:
	hX = 1
	hY = base.I32_extend16_s(pD)
	if hY <= hX {
		goto cR
	}
	hZ = hY
cS:
	cx = 0
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = hS + cx*12
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+7)))
	if pI != hR {
		goto al
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(h0)))
	dU = ae
	dV = pJ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if dW == h1 {
		goto cV
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[51]))))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+uint32(_consts[51]))))
	if pK != pL {
		goto al
	}
cW:
	h2 = 1
	dU = dU + h2
	dV = dV + h2
	goto cU
cA:
	if dT != 0 {
		goto cB
	}
	cy = hT
	goto A
cR:
	hZ = hX
	goto cS
cX:
	cy = -1
	goto A
al:
	h3 = cx + 1
	if h3 != hZ {
		cx = h3
		goto cT
	}
	goto cX
cV:
	if dW != 0 {
		goto cW
	}
	cy = cx
	goto A
cP:
	pM = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(pM+cy*12)+10)))
	if pN&2 == 0 {
		goto cJ
	}
	goto cQ
cK:
	m.StepsLeft = b - 1
	pQ = Fn16258(m, h5, mi)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	cA = pQ
	goto cL
cM:
	base.MemoryCopy(m, cA, ae, dY)
	goto cN
cD:
	a8 = 1
	goto cE
cF:
	p0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if p0 <= 0 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = ps + aE*48
	d2 = 0
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(aF+4+d2<<2)))
	cC = 0
	if l == cC {
		cD = cC
		goto am
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if h9 == 0 {
		cD = cC
		goto am
	}
	d3 = l + 1
	ia = h9
	ib = cC
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(ia&255)+uint32(_consts[51]))))
	ic = p1 + ib
	id = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if id != 0 {
		d3 = d3 + 1
		ia = id
		ib = ic
		goto cZ
	}
	cD = ic
am:
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+34)))
	ie = cD & 255
	ig = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ad+cD&15)+64)))
	ii = ig + ih*12
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+7)))
	if ie != p3 {
		goto an
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ii)))
	d4 = l
	d5 = p4
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if d6 == ij {
		goto c1
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[51]))))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[51]))))
	if p5 != p6 {
		goto an
	}
c2:
	ik = 1
	d4 = d4 + ik
	d5 = d5 + ik
	goto c0
c3:
	f = F
	g = 2
	goto b
j:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if qE&64 != 0 {
		goto c4
	}
c5:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+20)))
	if qK&64 == 0 {
		goto ao
	}
	qL = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if qL != 0 {
		goto ao
	}
	qM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = qM | 2097152
	if uint32(aE) <= uint32(cF) {
		aq = h
		goto d
	}
	eh = cF
	aH = h
	O = 0
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	ei = eh
	H = dO + eh*48
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = H - -64
	cK = *(*int32)(unsafe.Add(a, uint32(iR)))
	cL = 0
	if l == cL {
		cM = cL
		goto ap
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iS == 0 {
		cM = cL
		goto ap
	}
	ej = l + 1
	iT = iS
	iU = cL
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(iT&255)+uint32(_consts[51]))))
	iV = qO + iU
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if iW != 0 {
		ej = ej + 1
		iT = iW
		iU = iV
		goto c8
	}
	cM = iV
ap:
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+34)))
	iX = cM & 255
	iY = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cK+cM&15)+64)))
	i0 = iY + iZ*12
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+7)))
	if iX != qQ {
		goto aq
	}
	qR = *(*int32)(unsafe.Add(a, uint32(i0)))
	ek = l
	el = qR
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if em == i1 {
		goto da
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[51]))))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+uint32(_consts[51]))))
	if qS != qT {
		goto aq
	}
db:
	i2 = 1
	ek = ek + i2
	el = el + i2
	goto c9
dc:
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(G)
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+28)))
	if qB&96 == 0 {
		goto ar
	}
	qC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(qC+G*12)+10)))
	if qD&96 == 0 {
		goto ar
	}
	gy = -1
	mj = int64(*(*int16)(unsafe.Add(a, uint32(a9)+34)))
	if 63 < mj {
		goto dd
	}
	mk = gy<<(uint(mj)%64) ^ gy
de:
	*(*int64)(unsafe.Add(a, uint32(N))) = mk
	goto j
df:
	if 0 <= S {
		goto dg
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = l
	m.StepsLeft = b - 1
	Fn16295(m, k, 8497079, F - -64)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	f = F
	g = 2
	goto b
B:
	goto df
an:
	il = 1
	im = base.I32_extend16_s(p2)
	if im <= il {
		goto di
	}
	in = im
dj:
	cE = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = ig + cE*12
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(io)+7)))
	if p7 != ie {
		goto as
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(io)))
	d7 = l
	d8 = p8
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if d9 == ip {
		goto dm
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[51]))))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+uint32(_consts[51]))))
	if p9 != qa {
		goto as
	}
dn:
	iq = 1
	d7 = d7 + iq
	d8 = d8 + iq
	goto dl
c1:
	if d6 != 0 {
		goto c2
	}
	S = ih
	goto B
di:
	in = il
	goto dj
do:
	S = -1
	goto B
as:
	ir = cE + 1
	if ir != in {
		cE = ir
		goto dk
	}
	goto do
dm:
	if d9 != 0 {
		goto dn
	}
	S = cE
	goto B
dg:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	N = pq
	cF = 0
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = N - 16
	cG = *(*int32)(unsafe.Add(a, uint32(is)))
	cH = 0
	if l == cH {
		cI = cH
		goto at
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if it == 0 {
		cI = cH
		goto at
	}
	ea = l + 1
	iu = it
	iv = cH
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(iu&255)+uint32(_consts[51]))))
	iw = qc + iv
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if ix != 0 {
		ea = ea + 1
		iu = ix
		iv = iw
		goto dq
	}
	cI = iw
at:
	qd = int32(*(*uint16)(unsafe.Add(a, uint32(cG)+34)))
	iy = cI & 255
	iz = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(cG+cI&15)+64)))
	iB = iz + iA*12
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+7)))
	if iy != qe {
		goto au
	}
	qf = *(*int32)(unsafe.Add(a, uint32(iB)))
	eb = l
	ec = qf
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if ed == iC {
		goto ds
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[51]))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+uint32(_consts[51]))))
	if qg != qh {
		goto au
	}
dt:
	iD = 1
	eb = eb + iD
	ec = ec + iD
	goto dr
av:
	iN = cF + 1
	if cs != iN {
		N = N + 48
		cF = iN
		goto dp
	}
	goto dh
du:
	if G < 0 {
		goto av
	}
	if qb&8192 != 0 {
		goto dv
	}
dw:
	iL = N - 11
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if qo&64 != 0 {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	h = Fn16258(m, d1, 52)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(h))) = aS
	a9 = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = a9
	qv = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(qv)
	qw = 168
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(qw)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	qx = *(*int32)(unsafe.Add(a, uint32(N-8)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = qx
	qy = int32(*(*int16)(unsafe.Add(a, uint32(a9)+32)))
	if G != qy {
		goto dc
	}
	qz = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(qz)
	goto j
C:
	goto du
au:
	iE = 1
	iF = base.I32_extend16_s(qd)
	if iF <= iE {
		goto dz
	}
	iG = iF
dA:
	cJ = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = iz + cJ*12
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+7)))
	if qi != iy {
		goto aw
	}
	qj = *(*int32)(unsafe.Add(a, uint32(iH)))
	ee = l
	ef = qj
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if eg == iI {
		goto dD
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[51]))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+uint32(_consts[51]))))
	if qk != ql {
		goto aw
	}
dE:
	iJ = 1
	ee = ee + iJ
	ef = ef + iJ
	goto dC
ds:
	if ed != 0 {
		goto dt
	}
	G = iA
	goto C
dz:
	iG = iE
	goto dA
dF:
	G = -1
	goto C
aw:
	iK = cJ + 1
	if iK != iG {
		cJ = iK
		goto dB
	}
	goto dF
dD:
	if eg != 0 {
		goto dE
	}
	G = cJ
	goto C
dv:
	qm = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm+G*12)+10)))
	if qn&2 != 0 {
		goto av
	}
	goto dw
dx:
	qp = *(*int32)(unsafe.Add(a, uint32(N+20)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+20))
	iM = qr + G<<4 + 17
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	qt = qs | 64
	*(*uint16)(unsafe.Add(a, uint32(iM))) = uint16(qt)
	goto dy
ar:
	vd = *(*int64)(unsafe.Add(a, uint32(N)))
	iO = 63
	if uint32(iO) <= uint32(G) {
		goto dG
	}
	iP = G
dH:
	*(*int64)(unsafe.Add(a, uint32(N))) = vd | int64(1)<<(uint(base.I64_extend_i32_u(iP))%64)
	goto j
dd:
	mk = gy
	goto de
dG:
	iP = iO
	goto dH
c4:
	qF = *(*int32)(unsafe.Add(a, uint32(N+20)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+20))
	iQ = qH + G<<4 + 17
	qI = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	qJ = qI | 64
	*(*uint16)(unsafe.Add(a, uint32(iQ))) = uint16(qJ)
	goto c5
d:
	m.StepsLeft = b - 1
	p = Fn16258(m, d1, 52)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	if p == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(p))) = aU
	bc = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bc
	rG = 65535
	*(*uint16)(unsafe.Add(a, uint32(p)+34)) = uint16(rG)
	rH = 168
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(rH)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1
	rI = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = rI
	rJ = int32(*(*int16)(unsafe.Add(a, uint32(bc)+32)))
	if rJ == S {
		goto dI
	}
	*(*uint16)(unsafe.Add(a, uint32(p)+32)) = uint16(S)
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+28)))
	if rL&96 == 0 {
		goto ax
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(rM+S*12)+10)))
	if rN&96 == 0 {
		goto ax
	}
	gA = -1
	mn = int64(*(*int16)(unsafe.Add(a, uint32(bc)+34)))
	if 63 < mn {
		goto dJ
	}
	mo = gA<<(uint(mn)%64) ^ gA
dK:
	*(*int64)(unsafe.Add(a, uint32(aG)+72)) = mo
D:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if rO&64 != 0 {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	bd = Fn16748(m, k, 54, aq, p)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if bd != 0 {
		goto dN
	}
dO:
	rX = *(*int32)(unsafe.Add(a, uint32(R)+28))
	m.StepsLeft = b - 1
	rY = Fn16785(m, k, rX, bd)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = rY
	r0 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if r0 == 0 {
		goto dP
	}
	goto c3
E:
	if T == 0 {
		aq = bb
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	rz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if rz <= ew {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ew + 1
	ex = T + ew<<4
	*(*int32)(unsafe.Add(a, uint32(ex+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ex+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ex+8))) = bb
	jp = T
dR:
	jq = 0
	m.StepsLeft = b - 1
	ey = Fn16782(m, k, jp, 12251304, jq)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if ey == 0 {
		aq = jq
		goto d
	}
	rE = 88
	*(*uint8)(unsafe.Add(a, uint32(ey)+1)) = uint8(rE)
	aq = ey
	goto d
ao:
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+60)))
	if rw&8 == 0 {
		aq = h
		goto d
	}
	rx = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if rx != 0 {
		aq = h
		goto d
	}
	ry = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ry | 2097152
	aq = h
	goto d
dS:
	bb = aH
	T = O
	goto E
ay:
	jo = ei + 1
	if aE != jo {
		ei = jo
		H = H + 48
		goto c7
	}
	goto dS
dT:
	if I < 0 {
		goto ay
	}
	if qN&8192 != 0 {
		goto dU
	}
dV:
	ja = H + 69
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	if jb&16384 != 0 {
		goto dW
	}
	jd = jb
dX:
	if jd&2048 == 0 {
		goto F
	}
	je = *(*int32)(unsafe.Add(a, uint32(H+96)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	if jf <= 0 {
		goto F
	}
	jg = ei + 1
	eq = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(je+4+eq<<2)))
	er = q6
	es = l
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if et == jh {
		goto d0
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[51]))))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+uint32(_consts[51]))))
	if ra != rb {
		goto d1
	}
d2:
	ji = 1
	er = er + ji
	es = es + ji
	goto dZ
G:
	goto dT
aq:
	i3 = 1
	i4 = base.I32_extend16_s(qP)
	if i4 <= i3 {
		goto d3
	}
	i5 = i4
d4:
	cN = 0
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = iY + cN*12
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+7)))
	if qU != iX {
		goto az
	}
	qV = *(*int32)(unsafe.Add(a, uint32(i6)))
	en = l
	eo = qV
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if ep == i7 {
		goto d7
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[51]))))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+uint32(_consts[51]))))
	if qW != qX {
		goto az
	}
d8:
	i8 = 1
	en = en + i8
	eo = eo + i8
	goto d6
da:
	if em != 0 {
		goto db
	}
	I = iZ
	goto G
d3:
	i5 = i3
	goto d4
d9:
	I = -1
	goto G
az:
	i9 = cN + 1
	if i9 != i5 {
		cN = i9
		goto d5
	}
	goto d9
d7:
	if ep != 0 {
		goto d8
	}
	I = cN
	goto G
dU:
	qY = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(qY+I*12)+10)))
	if qZ&2 != 0 {
		goto ay
	}
	goto dV
H:
	m.StepsLeft = b - 1
	o = Fn16258(m, d1, 52)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if o == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	ba = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = ba
	ri = 65535
	*(*uint16)(unsafe.Add(a, uint32(o)+34)) = uint16(ri)
	rj = 168
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(rj)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1
	rk = *(*int32)(unsafe.Add(a, uint32(H+72)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = rk
	rl = int32(*(*int16)(unsafe.Add(a, uint32(ba)+32)))
	if rl == I {
		goto ea
	}
	*(*uint16)(unsafe.Add(a, uint32(o)+32)) = uint16(I)
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+28)))
	if rn&96 == 0 {
		goto aA
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro+I*12)+10)))
	if rp&96 == 0 {
		goto aA
	}
	gz = -1
	ml = int64(*(*int16)(unsafe.Add(a, uint32(ba)+34)))
	if 63 < ml {
		goto eb
	}
	mm = gz<<(uint(ml)%64) ^ gz
ec:
	*(*int64)(unsafe.Add(a, uint32(H+80))) = mm
I:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(H+70))))
	if rq&64 != 0 {
		goto ed
	}
ee:
	if jg < aE {
		eh = jg
		aH = o
		O = cO
		goto c6
	}
	bb = o
	T = cO
	goto E
ef:
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	rd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if rd <= eu {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eu + 1
	ev = O + eu<<4
	*(*int32)(unsafe.Add(a, uint32(ev+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ev+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ev+8))) = aH
	cO = O
	goto H
F:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = l
	m.StepsLeft = b - 1
	Fn16295(m, k, 8923208, F+80)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	bb = aH
	T = O
	goto E
dW:
	q0 = *(*int32)(unsafe.Add(a, uint32(H+100)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+20))
	jc = q2 + I<<4 + 17
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
	q4 = q3 | 64
	*(*uint16)(unsafe.Add(a, uint32(jc))) = uint16(q4)
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	jd = q5
	goto dX
d1:
	jj = eq + 1
	if jj != jf {
		eq = jj
		goto dY
	}
	goto F
d0:
	if et != 0 {
		goto d2
	}
	if O != 0 {
		goto ef
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	q8 = Fn16770(m, q7, aH)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	cO = q8
	goto H
eg:
	re = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	rf = Fn16839(m, re, O, aH)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	cO = rf
	goto H
ea:
	rm = 65535
	*(*uint16)(unsafe.Add(a, uint32(o)+32)) = uint16(rm)
	goto I
aA:
	jk = H + 80
	ve = *(*int64)(unsafe.Add(a, uint32(jk)))
	jl = 63
	if jl <= I {
		goto eh
	}
	jm = I
ei:
	*(*int64)(unsafe.Add(a, uint32(jk))) = ve | int64(1)<<(uint(base.I64_extend_i32_u(jm))%64)
	goto I
eb:
	mm = gz
	goto ec
eh:
	jm = jl
	goto ei
ed:
	rr = *(*int32)(unsafe.Add(a, uint32(H+100)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+20))
	jn = rt + I<<4 + 17
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(jn))))
	rv = ru | 64
	*(*uint16)(unsafe.Add(a, uint32(jn))) = uint16(rv)
	goto ee
dQ:
	rA = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	rB = Fn16839(m, rA, T, bb)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	jp = rB
	goto dR
dI:
	rK = 65535
	*(*uint16)(unsafe.Add(a, uint32(p)+32)) = uint16(rK)
	goto D
ax:
	vf = *(*int64)(unsafe.Add(a, uint32(aG)+72))
	jr = 63
	if jr <= S {
		goto ej
	}
	js = S
ek:
	*(*int64)(unsafe.Add(a, uint32(aG)+72)) = vf | int64(1)<<(uint(base.I64_extend_i32_u(js))%64)
	goto D
dJ:
	mo = gA
	goto dK
ej:
	js = jr
	goto ek
dL:
	rP = *(*int32)(unsafe.Add(a, uint32(j)+44))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+20))
	jt = rR + S<<4 + 17
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(jt))))
	rT = rS | 64
	*(*uint16)(unsafe.Add(a, uint32(jt))) = uint16(rT)
	goto dM
dN:
	rV = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(bd)+36)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = rW | a8
	goto dO
dP:
	ju = d2 + 1
	r1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if r1 <= ju {
		goto y
	}
	d2 = ju
	goto cY
cG:
	af = aF
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = ez
	jv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = jv | a8
	if jv&4096 != 0 {
		goto J
	}
	eA = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if eA == 0 {
		goto J
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if r2 <= 0 {
		goto J
	}
	jw = eA
	eB = 8
	jx = 0
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(jw+eB)))
	m.StepsLeft = b - 1
	Fn16900(m, r3, ez, a8)
	a = m.M
	b = m.StepsLeft
	jy = jx + 1
	jz = *(*int32)(unsafe.Add(a, uint32(af)+20))
	r4 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if jy < r4 {
		jw = jz
		eB = eB + 16
		jx = jy
		goto em
	}
J:
	r5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	Fn16900(m, r5, ez, a8)
	a = m.M
	b = m.StepsLeft
	jA = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if jA != 0 {
		af = jA
		goto el
	}
	goto cH
aB:
	cP = be
	goto h
z:
	sh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = sh | 1073741824
	goto aB
aj:
	jC = 0
	if base.B2i32(d0 == jC)|base.B2i32(be == jC) != 0 {
		goto aB
	}
	goto z
a4:
	sj = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	db = aI
	gv = bf
	dc = sj
	aR = cQ
	gw = cR
	gx = 0
	goto X
W:
	so = *(*int32)(unsafe.Add(a, uint32(bf)))
	vg = *(*int64)(unsafe.Add(a, uint32(so)+32))
	jO = 0
	bg = aI
	ar = bf
	P = jO
	bh = cQ
	aJ = jO
	bi = cR
	bj = eE
	bk = jF & 2048
	aK = jG
	aL = jJ
	bl = cS
	aM = jH
	b8 = vg & 68
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aL + aJ<<4
	U = *(*int32)(unsafe.Add(a, uint32(aN)))
	cT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if jP != 180 {
		goto eo
	}
	jR = U
	eG = 0
ep:
	jS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 0 < jS {
		goto eq
	}
	gf = bg
	bZ = ar
	gg = P
	b0 = bh
	gh = eG
	gi = aJ
	gj = bi
	gk = bj
	gl = bk
	gm = aK
	gn = aL
	gp = bl
	gq = cT
	gr = aM
	gD = b8
er:
	if gh != 0 {
		goto es
	}
	m.StepsLeft = b - 1
	Fn16295(m, bZ, 8745480, 0)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	aw = gf
	aP = bZ
	ax = gg
	aQ = b0
	b1 = gi
	ay = gj
	b2 = gk
	b3 = gl
	b4 = gm
	b5 = gn
	az = gp
	b6 = gq
	b7 = gr
	cb = gD
k:
	mb = b2 | b6
	mc = b1 + 1
	u5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if mc < u5 {
		bg = aw
		ar = aP
		P = ax
		bh = aQ
		aJ = mc
		bi = ay
		bj = mb
		bk = b3
		aK = b4
		aL = b5
		bl = az
		aM = b7
		b8 = cb
		goto en
	}
	m.StepsLeft = b - 1
	Fn16416(m, ay, az)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = ax
	db = aw
	gv = aP
	dc = ax
	aR = aQ
	gw = ay
	gx = mb
	goto X
a6:
	if jL != 180 {
		goto a7
	}
	goto W
aC:
	if P == 0 {
		goto et
	}
	gs = *(*int32)(unsafe.Add(a, uint32(P)))
	uW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if gs < uW {
		goto eu
	}
	uX = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	uY = Fn16839(m, uX, P, U)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	gt = uY
ev:
	if gt != 0 {
		da = gt
		goto aD
	}
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = l6
	aw = bg
	aP = ar
	ax = l6
	aQ = bh
	b1 = aJ
	ay = bi
	b2 = bj
	b3 = bk
	b4 = aK
	b5 = aL
	az = bl
	b6 = cT
	b7 = aM
	cb = b8
	goto k
eo:
	if jP != 142 {
		goto aC
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	if sp != 180 {
		goto aC
	}
	sq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+8))
	jR = jQ
	eG = sr
	goto ep
eq:
	ss = *(*int32)(unsafe.Add(a, uint32(jR)+36))
	jT = 0
	bm = jT
	bn = bg
	as = ar
	jU = jS
	Q = aM
	at = P
	au = bh
	cU = U
	ag = eG
	bo = aJ
	V = bi
	bp = jT
	bq = bj
	ah = bk
	br = aK
	bs = ss
	bt = aL
	bu = bl
	bv = cT
	bw = aM
	b9 = b8
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if jV == 0 {
		goto ex
	}
	eH = jV
ey:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(V)+83)))
	if su == 0 {
		goto ez
	}
	f2 = bn
	f3 = as
	f4 = at
	f5 = au
	l4 = ag
	f6 = bo
	f7 = V
	l5 = bp
	f8 = bq
	f9 = ah
	ga = br
	gb = bt
	gc = bu
	gd = bv
	ge = bw
	gC = b9
eA:
	if l5 != 0 {
		aw = f2
		aP = f3
		ax = f4
		aQ = f5
		b1 = f6
		ay = f7
		b2 = f8
		b3 = f9
		b4 = ga
		b5 = gb
		az = gc
		b6 = gd
		b7 = ge
		cb = gC
		goto k
	}
	gf = f2
	bZ = f3
	gg = f4
	b0 = f5
	gh = l4
	gi = f6
	gj = f7
	gk = f8
	gl = f9
	gm = ga
	gn = gb
	gp = gc
	gq = gd
	gr = ge
	gD = gC
	goto er
ex:
	st = *(*int32)(unsafe.Add(a, uint32(bx)))
	eH = st
	goto ey
ez:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+14)))
	if sv&64 != 0 {
		goto eB
	}
	if ag == 0 {
		goto aE
	}
	eI = eH
	eJ = ag
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if eK == jW {
		goto eD
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[51]))))
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+uint32(_consts[51]))))
	if sz != sA {
		goto eE
	}
eF:
	jX = 1
	eI = eI + jX
	eJ = eJ + jX
	goto eC
l:
	l3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bY < l3 {
		bm = bY
		bn = bK
		as = bL
		jU = l3
		Q = c7 + 48
		at = bM
		au = bN
		cU = c8
		ag = bO
		bo = bP
		V = bQ
		bp = bR
		bq = bS
		ah = bT
		br = aO
		bs = c9
		bt = bU
		bu = bV
		bv = bW
		bw = bX
		b9 = ca
		goto ew
	}
	f2 = bK
	f3 = bL
	f4 = bM
	f5 = bN
	l4 = bO
	f6 = bP
	f7 = bQ
	l5 = bR
	f8 = bS
	f9 = bT
	ga = aO
	gb = bU
	gc = bV
	gd = bW
	ge = bX
	gC = ca
	goto eA
K:
	j0 = 0
	eP = bm + 1
	if jU <= eP {
		bA = at
		bB = j0
		goto L
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+62)))
	j1 = 0
	if base.B2i32(sE&8 == j1)|base.B2i32(ah == j1) != 0 {
		bA = at
		bB = j0
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	sF = *(*int32)(unsafe.Add(a, uint32(by)))
	if sF <= 0 {
		bA = at
		bB = by
		goto L
	}
	eQ = by + 4
	j2 = 0
	ai = at
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if cV != 0 {
		goto eH
	}
	bz = 0
eI:
	m.StepsLeft = b - 1
	q = Fn16258(m, V, base.I64_extend_i32_u(bz+53))
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if q != 0 {
		goto eJ
	}
eK:
	if ai == 0 {
		goto eL
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ai)))
	sO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if eS < sO {
		goto eM
	}
	sP = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	sQ = Fn16839(m, sP, ai, q)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	eT = sQ
eN:
	if eT != 0 {
		cW = eT
		goto aF
	}
	eV = 0
eO:
	j6 = j2 + 1
	sX = *(*int32)(unsafe.Add(a, uint32(by)))
	if j6 < sX {
		eQ = eQ + 4
		j2 = j6
		ai = eV
		goto eG
	}
	bA = eV
	bB = by
L:
	sY = int32(*(*int16)(unsafe.Add(a, uint32(bx)+34)))
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+29)))
	eW = 0
	j7 = sY + base.B2i32(sZ&2 == eW)&base.B2i32(ah != eW)
	if j7 <= eW {
		bK = bn
		bL = as
		c7 = Q
		bM = bA
		bN = au
		c8 = cU
		bO = ag
		bP = bo
		bQ = V
		bR = bp
		bS = bq
		bT = ah
		aO = br
		c9 = bs
		bU = bt
		bV = bu
		bW = bv
		bX = bw
		ca = b9
		bY = eP
		goto l
	}
	eX = 0
	eY = bn
	J = as
	aj = Q
	r = bA
	W = au
	eZ = cU
	cX = eN
	X = eX
	bC = eH
	av = ag
	A = bx
	j8 = bo
	K = V
	ak = bp
	s0 = j7
	s1 = base.B2i32(ag|ah == eX) & base.B2i32(bm != eX)
	j9 = bq
	bD = ah
	ka = bB
	s2 = bB + 4
	s3 = bm ^ -1
	cY = eO
	kb = eP
	e0 = br
	e1 = bs
	kc = bt
	kd = bu
	ke = bv
	kf = bw
	gB = b9
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if s4 == X {
		goto eQ
	}
	tz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lb = tz + X*12
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	if cX == 0 {
		goto aG
	}
	ld = cX + X<<4
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(ld)+17)))
	le = 3
	lf = tA & le
	if lf == le {
		v = r
		w = ak
		goto c
	}
	if av == 0 {
		goto aG
	}
	if lf != 2 {
		v = r
		w = ak
		goto c
	}
	tB = *(*int32)(unsafe.Add(a, uint32(ld)+12))
	bE = tB + 1
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bE-1))))
	lh = 0
	if base.B2i32(lg == lh)|base.B2i32(lg == 46) == lh {
		goto eS
	}
	bF = 0
	fw = 1
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bE+bF))))
	lj = 0
	if base.B2i32(li == lj)|base.B2i32(li == 46) == lj {
		goto eU
	}
	if bF == 0 {
		goto aH
	}
	ll = fw
	c2 = 0
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = av + c2
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(bE+c2))))
	if ln == 0 {
		goto eW
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ln)+uint32(_consts[51]))))
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(tC)+uint32(_consts[51]))))
	if lo != lp {
		lr = lp
		ls = lo
		goto aI
	}
	fx = 1
	lq = ll - fx
	if uint32(fx) < uint32(lq) {
		ll = lq
		c2 = c2 + fx
		goto eV
	}
aH:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(bF+av))))
	if tF != 0 {
		v = r
		w = ak
		goto c
	}
aG:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+6)))
	lt = 2
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(lb)+10)))
	if lu&lt != 0 {
		goto eX
	}
	lv = 1
eY:
	if lv == 0 {
		v = r
		w = ak
		goto c
	}
	if base.B2i32(lu&1024 == 0)|av != 0 {
		s = lc
		goto m
	}
	if bD == 0 {
		v = r
		w = ak
		goto c
	}
	s = lc
m:
	if s1 == 0 {
		goto n
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+14)))
	if tH&8 == 0 {
		goto n
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	if lx <= 0 {
		goto n
	}
	fy = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = *(*int32)(unsafe.Add(a, uint32(lw+4+fy<<2)))
	fz = tI
	fA = s
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if fB == ly {
		goto e1
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[51]))))
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(ly)+uint32(_consts[51]))))
	if tJ != tK {
		goto e2
	}
e3:
	lz = 1
	fz = fz + lz
	fA = fA + lz
	goto e0
eB:
	sw = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+20))
	eN = sy
	eO = 0
	goto K
aE:
	eL = 0
	jY = *(*int32)(unsafe.Add(a, uint32(bx)+60))
	if jY == eL {
		eN = eL
		eO = 8903496
		goto K
	}
	sB = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eM = sB + 12
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eM)))
	jZ = eM + 16
	if sC != jY {
		eM = jZ
		goto e4
	}
	sD = *(*int32)(unsafe.Add(a, uint32(jZ-28)))
	eN = eL
	eO = sD
	goto K
eE:
	bK = bn
	bL = as
	c7 = Q
	bM = at
	bN = au
	c8 = cU
	bO = ag
	bP = bo
	bQ = V
	bR = bp
	bS = bq
	bT = ah
	aO = br
	c9 = bs
	bU = bt
	bV = bu
	bW = bv
	bX = bw
	ca = b9
	bY = bm + 1
	goto l
eD:
	if eK != 0 {
		goto eF
	}
	goto aE
eH:
	m.StepsLeft = b - 1
	sG = Fn18585(m, cV)
	a = m.M
	b = m.StepsLeft
	bz = sG & 1073741823
	goto eI
eJ:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(q))) = aV
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = aV
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aV
	sI = 65535
	*(*uint16)(unsafe.Add(a, uint32(q)+34)) = uint16(sI)
	sJ = 60
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(sJ)
	eR = q + 52
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eR
	if bz != 0 {
		goto e5
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1
	sK = 0
	*(*uint8)(unsafe.Add(a, uint32(eR+bz))) = uint8(sK)
	goto eK
e5:
	base.MemoryCopy(m, eR, cV, bz)
	goto e6
aF:
	sS = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(au)+48)) = cV
	j3 = 4
	j4 = cW + sS<<(uint(j3)%32)
	m.StepsLeft = b - 1
	sT = Fn16394(m, V, 8506399, au+48)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j4-j3))) = sT
	j5 = j4 + 1
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(j5))))
	sW = sV&65404 | 130
	*(*uint16)(unsafe.Add(a, uint32(j5))) = uint16(sW)
	eV = cW
	goto eO
eM:
	*(*int32)(unsafe.Add(a, uint32(ai))) = eS + 1
	eU = ai + eS<<4
	*(*int32)(unsafe.Add(a, uint32(eU+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(eU+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(eU+8))) = q
	cW = ai
	goto aF
eL:
	sL = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	sM = Fn16770(m, sL, q)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	eT = sM
	goto eN
e7:
	bK = eY
	bL = J
	c7 = aj
	bM = v
	bN = W
	c8 = eZ
	bO = av
	bP = j8
	bQ = K
	bR = w
	bS = j9
	bT = bD
	aO = e0
	c9 = e1
	bU = kc
	bV = kd
	bW = ke
	bX = kf
	ca = gB
	bY = kb
	goto l
c:
	l2 = X + 1
	if l2 != s0 {
		r = v
		X = l2
		ak = w
		goto eP
	}
	goto e7
eQ:
	e2 = 8777732
	kg = 0
	kh = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if kh == 0 {
		e4 = kg
		goto e8
	}
	e3 = 8777733
	ki = kh
	kj = kg
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(ki&255)+uint32(_consts[51]))))
	kk = s5 + kj
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if kl != 0 {
		e3 = e3 + 1
		ki = kl
		kj = kk
		goto e9
	}
	e4 = kk
e8:
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	km = e4 & 255
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(A+e4&15)+64)))
	kp = kn + ko*12
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(kp)+7)))
	if km != s7 {
		goto aJ
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(kp)))
	e5 = e2
	e6 = s8
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if e7 == kq {
		goto fb
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[51]))))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[51]))))
	if s9 != ta {
		goto aJ
	}
fc:
	kr = 1
	e5 = e5 + kr
	e6 = e6 + kr
	goto fa
fd:
	if fb < 0 {
		s = e2
		goto m
	}
	fc = 8826444
	kz = 0
	kA = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if kA == 0 {
		fe = kz
		goto fe
	}
	fd = 8826445
	kB = kA
	kC = kz
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(kB&255)+uint32(_consts[51]))))
	kD = tf + kC
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if kE != 0 {
		fd = fd + 1
		kB = kE
		kC = kD
		goto ff
	}
	fe = kD
fe:
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	kF = fe & 255
	kG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(A+fe&15)+64)))
	kI = kG + kH*12
	th = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+7)))
	if kF != th {
		goto aK
	}
	ti = *(*int32)(unsafe.Add(a, uint32(kI)))
	ff = fc
	fg = ti
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if fh == kJ {
		goto fh
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+uint32(_consts[51]))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+uint32(_consts[51]))))
	if tj != tk {
		goto aK
	}
fi:
	kK = 1
	ff = ff + kK
	fg = fg + kK
	goto fg
M:
	goto fd
aJ:
	ks = 1
	kt = base.I32_extend16_s(s6)
	if kt <= ks {
		goto fj
	}
	ku = kt
fk:
	cZ = 0
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = kn + cZ*12
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+7)))
	if tb != km {
		goto aL
	}
	tc = *(*int32)(unsafe.Add(a, uint32(kv)))
	e8 = e2
	e9 = tc
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if fa == kw {
		goto fn
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[51]))))
	te = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+uint32(_consts[51]))))
	if td != te {
		goto aL
	}
fo:
	kx = 1
	e8 = e8 + kx
	e9 = e9 + kx
	goto fm
fb:
	if e7 != 0 {
		goto fc
	}
	fb = ko
	goto M
fj:
	ku = ks
	goto fk
fp:
	fb = -1
	goto M
aL:
	ky = cZ + 1
	if ky != ku {
		cZ = ky
		goto fl
	}
	goto fp
fn:
	if fa != 0 {
		goto fo
	}
	fb = cZ
	goto M
fq:
	if fl < 0 {
		s = fc
		goto m
	}
	fm = 8826537
	kS = 0
	kT = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if kT == 0 {
		fo = kS
		goto fr
	}
	fn = 8826538
	kU = kT
	kV = kS
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(kU&255)+uint32(_consts[51]))))
	kW = tp + kV
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if kX != 0 {
		fn = fn + 1
		kU = kX
		kV = kW
		goto fs
	}
	fo = kW
fr:
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	kY = fo & 255
	kZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(A+fo&15)+64)))
	k1 = kZ + k0*12
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+7)))
	if kY != tr {
		goto aM
	}
	ts = *(*int32)(unsafe.Add(a, uint32(k1)))
	fp = fm
	fq = ts
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if fr == k2 {
		goto fu
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[51]))))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(k2)+uint32(_consts[51]))))
	if tt != tu {
		goto aM
	}
fv:
	k3 = 1
	fp = fp + k3
	fq = fq + k3
	goto ft
N:
	goto fq
aK:
	kL = 1
	kM = base.I32_extend16_s(tg)
	if kM <= kL {
		goto fw
	}
	kN = kM
fx:
	c0 = 0
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = kG + c0*12
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+7)))
	if tl != kF {
		goto aN
	}
	tm = *(*int32)(unsafe.Add(a, uint32(kO)))
	fi = fc
	fj = tm
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if fk == kP {
		goto fA
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[51]))))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[51]))))
	if tn != to {
		goto aN
	}
fB:
	kQ = 1
	fi = fi + kQ
	fj = fj + kQ
	goto fz
fh:
	if fh != 0 {
		goto fi
	}
	fl = kH
	goto N
fw:
	kN = kL
	goto fx
fC:
	fl = -1
	goto N
aN:
	kR = c0 + 1
	if kR != kN {
		c0 = kR
		goto fy
	}
	goto fC
fA:
	if fk != 0 {
		goto fB
	}
	fl = c0
	goto N
fD:
	if fv < 0 {
		s = fm
		goto m
	}
	v = r
	w = ak
	goto c
O:
	goto fD
aM:
	k4 = 1
	k5 = base.I32_extend16_s(tq)
	if k5 <= k4 {
		goto fE
	}
	k6 = k5
fF:
	c1 = 0
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = kZ + c1*12
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+7)))
	if tv != kY {
		goto aO
	}
	tw = *(*int32)(unsafe.Add(a, uint32(k7)))
	fs = fm
	ft = tw
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if fu == k8 {
		goto fI
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[51]))))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+uint32(_consts[51]))))
	if tx != ty {
		goto aO
	}
fJ:
	k9 = 1
	fs = fs + k9
	ft = ft + k9
	goto fH
fu:
	if fr != 0 {
		goto fv
	}
	fv = k0
	goto O
fE:
	k6 = k4
	goto fF
fK:
	fv = -1
	goto O
aO:
	la = c1 + 1
	if la != k6 {
		c1 = la
		goto fG
	}
	goto fK
fI:
	if fu != 0 {
		goto fJ
	}
	fv = c1
	goto O
eS:
	bE = bE + 1
	goto eR
eU:
	lk = 1
	bF = bF + lk
	fw = fw + lk
	goto eT
aI:
	if ls != lr&255 {
		v = r
		w = ak
		goto c
	}
	goto aH
eW:
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(tD)+uint32(_consts[51]))))
	lr = tE
	ls = 0
	goto aI
eX:
	lv = tG & lt
	goto eY
n:
	if s != 0 {
		goto fL
	}
	bG = 0
fM:
	m.StepsLeft = b - 1
	t = Fn16258(m, K, base.I64_extend_i32_u(bG+53))
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	if t != 0 {
		goto fN
	}
fO:
	lB = *(*int32)(unsafe.Add(a, uint32(e0)))
	if lB < 2 {
		goto aP
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+12)))
	if bD|(base.B2i32(tQ&64 == 0)|av) != 0 {
		goto o
	}
	lC = lB + s3
	if lC <= 0 {
		goto o
	}
	fD = lC
	c3 = aj
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+62)))
	if tR&8 == 0 {
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	if fE == 0 {
		goto p
	}
	lD = *(*int32)(unsafe.Add(a, uint32(fE)))
	if lD <= 0 {
		goto p
	}
	fF = 0
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = *(*int32)(unsafe.Add(a, uint32(fE+4+fF<<2)))
	fG = tS
	fH = s
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if fI == lE {
		goto fS
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+uint32(_consts[51]))))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+uint32(_consts[51]))))
	if tT != tU {
		goto fT
	}
fU:
	lF = 1
	fG = fG + lF
	fH = fH + lF
	goto fR
e2:
	lA = fy + 1
	if lA != lx {
		fy = lA
		goto eZ
	}
	goto n
e1:
	if fB != 0 {
		goto e3
	}
	v = r
	w = 1
	goto c
fL:
	m.StepsLeft = b - 1
	tL = Fn18585(m, s)
	a = m.M
	b = m.StepsLeft
	bG = tL & 1073741823
	goto fM
fN:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(t))) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aW
	tN = 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+34)) = uint16(tN)
	tO = 60
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(tO)
	fC = t + 52
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fC
	if bG != 0 {
		goto fV
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 1
	tP = 0
	*(*uint8)(unsafe.Add(a, uint32(fC+bG))) = uint8(tP)
	goto fO
fV:
	base.MemoryCopy(m, fC, s, bG)
	goto fW
P:
	if al == 0 {
		goto aQ
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if ub&3 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = e1
aQ:
	if r == 0 {
		goto fX
	}
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	uf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fL < uf {
		goto fY
	}
	ug = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	uh = Fn16839(m, ug, r, al)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	fM = uh
fZ:
	if fM != 0 {
		Y = fM
		goto aR
	}
	bK = eY
	bL = J
	c7 = aj
	bM = 0
	bN = W
	c8 = eZ
	bO = av
	bP = j8
	bQ = K
	bR = 1
	bS = j9
	bT = bD
	aO = e0
	c9 = e1
	bU = kc
	bV = kd
	bW = ke
	bX = kf
	ca = gB
	bY = kb
	goto l
o:
	if bC != 0 {
		goto f0
	}
	bH = 0
f1:
	m.StepsLeft = b - 1
	u = Fn16258(m, K, base.I64_extend_i32_u(bH+53))
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if u != 0 {
		goto f2
	}
f3:
	m.StepsLeft = b - 1
	lI = Fn16748(m, J, 142, u, t)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if uint32(t2) < 2 {
		goto q
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	if lJ == 0 {
		goto q
	}
	lK = *(*int32)(unsafe.Add(a, uint32(J)+300))
	if lK == 0 {
		goto q
	}
	c4 = lK
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if lJ == t3 {
		goto f5
	}
	lL = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if lL != 0 {
		c4 = lL
		goto f4
	}
q:
	if cY == 0 {
		al = lI
		goto P
	}
	m.StepsLeft = b - 1
	t4 = Fn18585(m, cY)
	a = m.M
	b = m.StepsLeft
	c5 = t4 & 1073741823
	m.StepsLeft = b - 1
	B = Fn16258(m, K, base.I64_extend_i32_u(c5+53))
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	if B != 0 {
		goto f6
	}
f7:
	m.StepsLeft = b - 1
	t9 = Fn16748(m, J, 142, B, lI)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	al = t9
	goto P
aP:
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if uint32(tV) < 2 {
		al = t
		goto P
	}
	goto o
p:
	lH = 1
	if lH < fD {
		fD = fD - lH
		c3 = c3 + 48
		goto fP
	}
	goto o
fT:
	lG = fF + 1
	if lG != lD {
		fF = lG
		goto fQ
	}
	goto p
fS:
	if fI != 0 {
		goto fU
	}
	goto aP
f0:
	m.StepsLeft = b - 1
	tW = Fn18585(m, bC)
	a = m.M
	b = m.StepsLeft
	bH = tW & 1073741823
	goto f1
f2:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(u))) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aX
	tY = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+34)) = uint16(tY)
	tZ = 60
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(tZ)
	fJ = u + 52
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fJ
	if bH != 0 {
		goto f8
	}
f9:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1
	t0 = 0
	*(*uint8)(unsafe.Add(a, uint32(fJ+bH))) = uint8(t0)
	goto f3
f8:
	base.MemoryCopy(m, fJ, bC, bH)
	goto f9
f5:
	*(*int32)(unsafe.Add(a, uint32(c4))) = u
	goto q
f6:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(B))) = aY
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aY
	t6 = 65535
	*(*uint16)(unsafe.Add(a, uint32(B)+34)) = uint16(t6)
	t7 = 60
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(t7)
	fK = B + 52
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fK
	if c5 != 0 {
		goto ga
	}
gb:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 1
	t8 = 0
	*(*uint8)(unsafe.Add(a, uint32(fK+c5))) = uint8(t8)
	goto f7
ga:
	base.MemoryCopy(m, fK, cY, c5)
	goto gb
aR:
	uj = *(*int32)(unsafe.Add(a, uint32(Y)))
	L = Y + uj<<4 - 8
	if bD == 0 {
		goto aS
	}
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if 1 < uint32(uk) {
		goto aS
	}
	if cX != 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = bC
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = cY
	m.StepsLeft = b - 1
	uq = Fn16394(m, K, 8506204, W+32)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	bJ = uq
r:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bJ
	us = int32(*(*uint16)(unsafe.Add(a, uint32(L)+9)))
	ut = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if X == ut {
		goto gd
	}
	lM = 2
ge:
	lN = us&-4 | lM
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(lN)
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+14)))
	if uu&8 == 0 {
		goto Q
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	if lP <= 0 {
		goto Q
	}
	fR = 0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uv = *(*int32)(unsafe.Add(a, uint32(lO+4+fR<<2)))
	fS = uv
	fT = s
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if fU == lQ {
		goto gh
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[51]))))
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+uint32(_consts[51]))))
	if uw != ux {
		goto gi
	}
gj:
	lR = 1
	fS = fS + lR
	fT = fT + lR
	goto gg
fY:
	*(*int32)(unsafe.Add(a, uint32(r))) = fL + 1
	fN = r + fL<<4
	*(*int32)(unsafe.Add(a, uint32(fN+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(fN+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(fN+8))) = al
	Y = r
	goto aR
fX:
	uc = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	ud = Fn16770(m, uc, al)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	fM = ud
	goto fZ
aS:
	if gB == 4 {
		goto gk
	}
	fZ = 0
	if s == fZ {
		f1 = fZ
		goto aT
	}
	m.StepsLeft = b - 1
	uJ = Fn18585(m, s)
	a = m.M
	b = m.StepsLeft
	f0 = uJ + 1
	mq = base.I64_extend_i32_u(f0)
	if K != 0 {
		goto gl
	}
	m.StepsLeft = b - 1
	uM = Fn16244(m, mq)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	c6 = uM
gm:
	if c6 == 0 {
		f1 = fZ
		goto aT
	}
	if f0 != 0 {
		goto gn
	}
gp:
	f1 = c6
aT:
	lY = int32(*(*uint16)(unsafe.Add(a, uint32(L)+9)))
	uO = lY & 65532
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uO)
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f1
	lZ = 1
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if uint32(uP) < 2 {
		v = Y
		w = lZ
		goto c
	}
	uQ = lY&65276 | 256
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uQ)
	v = Y
	w = lZ
	goto c
gc:
	fO = 0
	fP = *(*int32)(unsafe.Add(a, uint32(cX+X<<4)+12))
	if fP == fO {
		bJ = fO
		goto r
	}
	m.StepsLeft = b - 1
	ul = Fn18585(m, fP)
	a = m.M
	b = m.StepsLeft
	fQ = ul + 1
	mp = base.I64_extend_i32_u(fQ)
	if K != 0 {
		goto gq
	}
	m.StepsLeft = b - 1
	uo = Fn16244(m, mp)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	bI = uo
gr:
	if bI == 0 {
		bJ = fO
		goto r
	}
	if fQ == 0 {
		goto gs
	}
	base.MemoryCopy(m, bI, fP, fQ)
	bJ = bI
	goto r
gq:
	m.StepsLeft = b - 1
	um = Fn16258(m, K, mp)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	bI = um
	goto gr
gs:
	bJ = bI
	goto r
gd:
	lM = 3
	goto ge
R:
	uE = lN | 512
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uE)
	v = Y
	w = 1
	goto c
Q:
	if ka == 0 {
		goto S
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ka)))
	if lT <= 0 {
		goto S
	}
	fV = 0
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uy = *(*int32)(unsafe.Add(a, uint32(s2+fV<<2)))
	fW = uy
	fX = s
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if fY == lU {
		goto gv
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[51]))))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+uint32(_consts[51]))))
	if uz != uA {
		goto gw
	}
gx:
	lV = 1
	fW = fW + lV
	fX = fX + lV
	goto gu
gi:
	lS = fR + 1
	if lS != lP {
		fR = lS
		goto gf
	}
	goto Q
gh:
	if fU != 0 {
		goto gj
	}
	goto R
S:
	lX = 1
	uB = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if uB <= X {
		v = Y
		w = lX
		goto c
	}
	uC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(uC+X*12)+11)))
	if uD&4 == 0 {
		v = Y
		w = lX
		goto c
	}
	goto R
gw:
	lW = fV + 1
	if lW != lT {
		fV = lW
		goto gt
	}
	goto S
gv:
	if fY != 0 {
		goto gx
	}
	goto R
gk:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bC
	m.StepsLeft = b - 1
	uF = Fn16394(m, K, 8506370, W+16)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = uF
	uH = int32(*(*uint16)(unsafe.Add(a, uint32(L)+9)))
	uI = uH & 65532
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uI)
	v = Y
	w = 1
	goto c
gl:
	m.StepsLeft = b - 1
	uK = Fn16258(m, K, mq)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	c6 = uK
	goto gm
gn:
	base.MemoryCopy(m, c6, s, f0)
	goto gp
es:
	*(*int32)(unsafe.Add(a, uint32(b0))) = gh
	m.StepsLeft = b - 1
	Fn16295(m, bZ, 8512952, b0)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	aw = gf
	aP = bZ
	ax = gg
	aQ = b0
	b1 = gi
	ay = gj
	b2 = gk
	b3 = gl
	b4 = gm
	b5 = gn
	az = gp
	b6 = gq
	b7 = gr
	cb = gD
	goto k
aD:
	u0 = *(*int32)(unsafe.Add(a, uint32(da)))
	l7 = 4
	l8 = da + u0<<(uint(l7)%32)
	u1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(l8-l7))) = u1
	l9 = l8 + 1
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(l9))))
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+9)))
	u4 = u2&65532 | u3&3
	*(*uint16)(unsafe.Add(a, uint32(l9))) = uint16(u4)
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ma
	*(*int32)(unsafe.Add(a, uint32(aN))) = ma
	aw = bg
	aP = ar
	ax = da
	aQ = bh
	b1 = aJ
	ay = bi
	b2 = bj
	b3 = bk
	b4 = aK
	b5 = aL
	az = bl
	b6 = cT
	b7 = aM
	cb = b8
	goto k
eu:
	*(*int32)(unsafe.Add(a, uint32(P))) = gs + 1
	gu = P + gs<<4
	*(*int32)(unsafe.Add(a, uint32(gu+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(gu+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(gu+8))) = U
	da = P
	goto aD
et:
	uT = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	uU = Fn16770(m, uT, U)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	gt = uU
	goto ev
a8:
	m.StepsLeft = b - 1
	Fn16295(m, gv, 8450602, 0)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	f = aR
	g = 2
	goto b
}
func Fn18831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aA, f, aB, h, aC, aD, K, aE, L, y, aF, aG, N, O, j int32
	var z, P, Q, aH, aI, s, aJ, R, aK, i, A, B, aL, aM, S, T int32
	var g, aN, aO, U, aP, aQ, k, c, aR, V, d, W, X, aS, Y, aT int32
	var aU, l, Z, aa, aV, C, aW, aX, aY, ab, aZ, D, o, a0, a1, ac int32
	var a2, a3, ad, ae, af, E, a4, a5, n, a6, t, ag, a7, a8, F, ah int32
	var a9, G, ai, ba, bb, aj, bc, u, bd, ak, be, al, v, bf, bg, am int32
	var bh, p, bi, w, bj, bk, bl, bm, bn, bo, an, bp, bq, br, H, bs int32
	var bt, ao, bu, x, bv, bw, bx, e, by, ap, q, I, bz, bA, bB, r int32
	var aq, bC, ar, bD, as int32
	var bE, at, bF, au, bG, av, bH, aw, bI, ax, bJ, ay, bK, az, bL int64
	J = 0
	aA = m.G0
	f = aA - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	h = f + 8
	m.StepsLeft = b - 1
	aC = Fn6594(m, f+12, h, l2)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto q
	}
	e = J
r:
	m.G0 = f + 16
	if e == 0 {
		goto s
	}
	if e == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = by
u:
	if 0 < ap {
		goto v
	}
w:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
q:
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(L-65536) <= 4294901761 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	N = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = y + N
	O = aF | aG<<8
	if O != L-N {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto j
	}
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 0
	if j == z {
		s = z
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P == 0 {
		s = z
		goto k
	}
	Q = P - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+Q<<2)))
	s = aI
k:
	if s == 0 {
		i = j
		goto l
	}
	m.StepsLeft = b - 1
	Fn7700(m, s)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto x
d:
	if x != 0 {
		goto y
	}
z:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn6418(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = x
	goto r
i:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8784527)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11734(m, 50, 105, ao, ao)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	x = 0
	goto d
e:
	x = H
	goto d
f:
	H = 0
	goto e
l:
	A = O
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch A {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	S = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = B + S
	T = A - S
	g = aL | aM<<8
	if uint32(T) <= uint32(g-1) {
		goto D
	}
	aQ = m.G0
	k = aQ - 16
	m.G0 = k
	if uint32(g-65536) < 4294901761 {
		v = 0
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn11737(m, 64, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if c != 0 {
		goto E
	}
F:
	if c == 0 {
		goto G
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	ak = Fn6298(m, d, g)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	if ak == 0 {
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	al = d + g
I:
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	w = c
J:
	m.G0 = k + 16
	if w == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	bj = Fn6261(m, i, w)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		A = T - g
		goto A
	}
	m.StepsLeft = b - 1
	Fn7700(m, w)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
g:
	if l0 != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn7701(m, i)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto f
j:
	m.StepsLeft = b - 1
	R = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if R == 0 {
		goto f
	}
	i = R
	goto l
C:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8784527)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = b - 1
	Fn11734(m, 50, 105, an, an)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto g
B:
	if l0 == 0 {
		H = i
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bm != 0 {
		H = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	x = i
	goto d
D:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8784527)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = b - 1
	Fn11734(m, 50, 105, U, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto g
b:
	m.StepsLeft = b - 1
	Fn7700(m, p)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	w = 0
	goto J
c:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8787434)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = b - 1
	Fn11734(m, 50, 104, am, am)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	p = v
	goto b
E:
	V = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	goto F
G:
	p = 0
	goto b
H:
	if uint32(g) < 43 {
		v = c
		goto c
	}
	m.StepsLeft = b - 1
	X = Fn6298(m, d+1, 32)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	if X == 0 {
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 32
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	at = bE << 56
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = at
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	au = bF<<48 | at
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	av = bG<<40 | au
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = av
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	aw = bH<<32 | av
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	ax = bI<<24 | aw
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	ay = bJ<<16 | ax
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	az = bK<<8 | ay
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az | bL
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d + 36
	Y = g - 43
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	l = aT | aU<<8
	if uint32(Y) < uint32(l) {
		v = c
		goto c
	}
	Z = d + 43
	if l != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z + l
	C = Y - l
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW != 0 {
		goto O
	}
	D = k + 12
	if uint32(C) <= 4 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(a1)
	ac = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2 != 0 {
		E = ac
		goto m
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if a3 != 4 {
		E = ac
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ad == 1 {
		goto P
	}
	ae = 0
Q:
	if ad == 3 {
		goto R
	}
	af = ae
S:
	E = af
m:
	if E == 0 {
		goto h
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	n = a4 | a5<<8
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	t = o + 4
	ag = a6 - t
	if uint32(C+ag) < uint32(n) {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn11740(m, a7, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	if base.B2i32(t == F)|base.B2i32(n == F) != 0 {
		G = 1
		goto n
	}
	m.StepsLeft = b - 1
	ah = Fn6298(m, t, n)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	if ah == 0 {
		G = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	G = 1
n:
	if G != 0 {
		goto T
	}
	ai = -1
U:
	u = ai
o:
	if u <= 0 {
		v = c
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = bd + (C - u)
	goto I
M:
	m.StepsLeft = b - 1
	aa = Fn6298(m, Z, l)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	if aa == 0 {
		p = c
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8656280)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn11734(m, 50, 103, ab, ab)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	u = -1
	goto o
h:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8656280)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11734(m, 50, 107, aj, aj)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = -1
	goto o
P:
	ae = 668
	goto Q
R:
	af = 794
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(D))) = n + t
	ai = n - ag
	goto U
K:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq != 0 {
		goto f
	}
	goto L
y:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bv + l2
	goto z
s:
	m.StepsLeft = b
	return 0
t:
	ap = -1
	goto u
v:
	q = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 0
	if base.B2i32(e == I)|base.B2i32(q < I) != 0 {
		r = I
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz <= q {
		r = 0
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+q<<2)))
	r = bB
p:
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = l3
	aq = l3 - 1
	if uint32(aq) <= 2 {
		goto W
	}
X:
	ar = q + 1
	if e == 0 {
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	as = bD
Z:
	if ar < as {
		q = ar
		goto V
	}
	goto w
W:
	bC = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = bC
	goto X
Y:
	as = -1
	goto Z
}
