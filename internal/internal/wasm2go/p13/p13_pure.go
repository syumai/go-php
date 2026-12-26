package p13

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p7"
	"math"
	"unsafe"
)

func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, nG, c, fX, fY, fZ, B, O, du, nH, nI, nJ, nK, aO, dv, dw int32
	var nL, nM, nN, nO, ax, e, f0, dx, nP, nQ, nR, nS, f1, dy, nT, nU int32
	var nV, nW, f2, dz, nX, nY, nZ, n0, f3, f4, dA, n1, n2, n3, n4, f5 int32
	var dB, n5, n6, n7, n8, f6, dC, n9, oa, ob, oc, f7, dD, od, oe, of int32
	var og, f8, cb, cc, oh, oi, oj, ok, ol, om, ay, dE, aP, f9, ga, gb int32
	var dF, cd, ce, dG, on, oo, op, oq, gc, dH, or, os, ot, ou, gd, dI int32
	var ov, ow, ox, oy, ge, gf, oz, dJ, ab, dK, oA, oB, oC, oD, az, gg int32
	var gh, gi, oE, gj, oF, dL, gk, gl, gm, oG, oH, gn, oI, dM, oJ, oK int32
	var oL, oM, gp, gq, gr, oN, d, dN, oO, oP, oQ, oR, dO, dP, oS, oT int32
	var oU, oV, gs, aQ, dQ, oW, oX, oY, oZ, gt, dR, o0, o1, o2, o3, dS int32
	var dT, o4, o5, o6, o7, dU, gu, cf, cg, ch, F, ci, C, aA, ac, gv int32
	var o8, gw, gx, ad, gy, o9, aR, gz, gA, gB, cj, ck, dV, dW, dX, dY int32
	var dZ, pa, pb, pc, pd, d0, pe, d1, gC, gD, gE, pf, aS, gF, gG, gH int32
	var gI, aB, pg, ph, d2, gJ, gK, pi, gL, pj, aT, gM, gN, pk, aU, gO int32
	var gP, gQ, gR, d3, gS, gT, cl, aV, pl, gU, gV, d4, gW, gX, gY, cm int32
	var gZ, pm, aW, g0, g1, g2, g3, w, g4, g5, g6, g7, aX, pn, aY, g8 int32
	var g9, po, aZ, ha, hb, hc, hd, he, hf, hg, hh, hi, a0, d5, d6, pp int32
	var a1, hj, hk, pq, hl, a2, hm, hn, ho, hp, a3, hq, x, pr, j, hr int32
	var hs, ht, hu, a4, hv, ps, a5, hw, hx, hy, hz, hA, cn, d7, pt, pu int32
	var d8, hB, pv, pw, hC, hD, a6, d9, px, py, pz, pA, hE, ea, eb, ec int32
	var pB, pC, pD, pE, ed, ee, pF, pG, pH, pI, ef, hF, ae, a7, a8, co int32
	var a9, hG, hH, cp, af, hI, hJ, ba, P, bb, bc, hK, hL, pJ, hM, hN int32
	var eg, pK, hO, pL, bd, be, bf, bg, bh, eh, pM, pN, pO, pP, bi, hP int32
	var hQ, ei, cq, cr, cs, hR, ej, hS, pQ, pR, hT, hU, ek, el, em, en int32
	var pS, eo, ep, eq, er, ag, es, ct, bj, hV, pT, bk, hW, hX, hY, pU int32
	var bl, hZ, h0, h1, h2, pV, bm, h3, h4, pW, bn, h5, h6, h7, h8, pX int32
	var bo, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, et, in int32
	var io, ip, iq, ir, is, eu, Q, it, pY, bp, iu, iv, iw, ix, ev, pZ int32
	var bq, iy, iz, p0, br, iA, iB, iC, iD, ew, p1, bs, iE, iF, cu, p2 int32
	var bt, iG, iH, iI, iJ, cv, iK, iL, p3, bu, iM, iN, iO, iP, p4, bv int32
	var iQ, iR, cw, p5, bw, iS, iT, iU, ex, iV, aC, iW, p6, iX, ey, ez int32
	var iY, cx, eA, p7, cy, eB, cz, eC, iZ, i0, i1, i2, i3, cA, cB, eD int32
	var i4, eE, eF, eG, i5, i6, i7, i8, aD, bx, i9, cC, eH, p8, G, ja int32
	var jb, aE, jc, cD, jd, je, eI, jf, jg, eJ, jh, ji, jj, p9, qa, jk int32
	var g, jl, jm, jn, by, bz, aF, jo, jp, eK, t, H, ah, jq, cE, eL int32
	var jr, js, jt, ju, jv, qb, ai, eM, jw, cF, jx, cG, eN, jy, jz, jA int32
	var jB, aG, bA, eO, jC, jD, qc, cH, eP, jE, jF, qd, jG, jH, jI, jJ int32
	var jK, qe, aH, bB, u, aI, jL, qf, bC, jM, jN, jO, jP, eQ, jQ, eR int32
	var qg, bD, jR, jS, jT, eS, jU, eT, qh, bE, jV, jW, jX, cI, jY, eU int32
	var qi, bF, jZ, j0, qj, bG, j1, j2, j3, j4, bH, j5, j6, qk, R, j7 int32
	var y, j8, j9, ka, kb, bI, ql, bJ, kc, kd, z, ke, kf, kg, kh, bK int32
	var qm, bL, ki, kj, qn, kk, bM, kl, eV, km, qo, bN, kn, ko, qp, bO int32
	var kp, kq, qq, bP, kr, ks, qr, bQ, kt, ku, kv, kw, kx, aJ, qs, ky int32
	var qt, kz, bR, kA, kB, kC, kD, bS, eW, kE, kF, cJ, aK, qu, eX, eY int32
	var p, kG, qv, k, kH, kI, kJ, kK, bT, qw, eZ, kL, kM int32
	var f, bU, cK, kN, kO, e0, e1, qx, qy, cL, bV, kP, kQ, qz, cM, e2 int64
	var qA, kR, kS, cN, q, S, cO, I, J, T, kT, qB, kU, qC, kV, kW int64
	var qD, qE, kX, kY, qF, qG, qH, qI, qJ, qK, qL, qM, cP, cQ, cR, cS int64
	var e3, e4, e5, e6, e7, e8, qN, e9, kZ, fa, aj, fb, k0, qO, qP, cT int64
	var cU, cV, qQ, qR, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, qS int64
	var cW, lc, qT, fc, ld, fd, ak, fe, le, qU, qV, cX, cY, cZ, qW, qX int64
	var lf, c0, lg, qY, lh, qZ, li, lj, q0, q1, lk, ll, q2, q3, q4, q5 int64
	var lm, K, v, ln, al, ff, lo, q6, lp, q7, lq, lr, ls, lt, fg, U int64
	var D, lu, lv, q8, lw, q9, lx, ly, ra, rb, lz, fh, am, fi, lA, rc int64
	var rd, c1, c2, c3, lB, re, lC, rf, lD, lE, rg, lF, rh, ri, fj, fk int64
	var fl, fm, r, fn, lG, rj, rk, lH, lI, rl, rm, rn, ro, lJ, lK, rp int64
	var rq, rr, rs, rt, ru, rv, rw, L, A, s, fo, lL, lM, lN, rx, ry int64
	var lO, lP, rz, rA, bW, bX, rB, rC, rD, rE, lQ, rF, lR, rG, lS, lT int64
	var rH, rI, lU, lV, rJ, rK, rL, rM, aL, aM, rN, rO, rP, lW, lX, bY int64
	var bZ, b0, c4, b1, b2, lY, b3, c5, lZ, fp, rQ, fq, fr, fs, rR, ft int64
	var fu, N, fv, l4, fw, an, fx, l5, rS, rT, c6, c7, c8, rU, rV, l6 int64
	var rW, l7, rX, l8, l9, rY, rZ, ma, mb, r0, r1, r2, r3, r4, r5, mc int64
	var r6, md, r7, me, mf, r8, r9, mg, mh, sa, sb, sc, sd, mi, se, mj int64
	var sf, mk, ml, sg, sh, mm, mn, si, sj, sk, sl, mo, sm, mp, sn, mq int64
	var mr, so, sp, ms, mt, sq, sr, ss, st, su, sv, mu, sw, mv, sx, mw int64
	var mx, sy, sz, my, mz, sA, sB, sC, sD, mA, sE, mB, sF, mC, mD, sG int64
	var sH, sI, sJ, sK, sL, mE, sM, mF, sN, mG, mH, sO, sP, mI, mJ, sQ int64
	var sR, sS, sT, mK, sU, mL, sV, mM, mN, sW, sX, sY, sZ, s0, s1, s2 int64
	var c9, mO, mP, fy, s3, s4, mQ, mR, s5, s6, s7, s8, mS, mT, s9, ta int64
	var tb, tc, td, te, tf, tg, mU, mV, th, ti, tj, tk, tl, tm, tn, to int64
	var mW, mX, fz, tp, tq, tr, ts, mY, tt, mZ, tu, m0, m1, tv, tw, tx int64
	var ty, da, fA, m2, fB, ao, fC, m3, tz, tA, db, dc, dd, m4, fD, ap int64
	var fE, m5, tB, tC, de, df, dg, tD, tE, m6, m7, tF, tG, m8, tH, m9 int64
	var tI, tJ, tK, tL, aq, ar, na, nb, nc, nd, ne, fF, as, fG, nf, tM int64
	var tN, dh, di, dj, tO, tP, tQ, tR, ng, fH, at, fI, nh, tS, tT, dk int64
	var dl, dm, tU, tV, tW, tX, ni, fJ, au, fK, nj, tY, tZ, dn, do, dp int64
	var t0, t1, t2, t3, nk, fL, av, fM, nl, t4, t5, dq, dr, ds, t6, t7 int64
	var t8, t9, V, W, l, nm, ua, aN, X, fN, nn, no, np, ub, nq, nr int64
	var Y, E, uc, ud, ue, uf, dt, Z, o, fO, ns, nt, aa, aw, fP, nu int64
	var ug, fQ, uh, fR, b4, b5, nv, nw, ui, uj, nx, ny, uk, ul, b6, b7 int64
	var um, un, uo, up, fS, fT, h, i int64
	var fU, nz, nA, b8, fV, nB, nC, b9, fW, nD, nE, ca, nF float64
	_ = qs
	n = 0
	f = 0
	nG = m.G0
	c = nG - 9088
	m.G0 = c
	switch l2 {
	case 0:
		fZ = n
		B = 24
		O = -149
		goto i
	case 1:
		goto an
	case 2:
		goto ao
	default:
		h = f
		i = f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	m.G0 = c + 9088
	m.StepsLeft = b
	return
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if du != nH {
		goto ap
	}
	m.StepsLeft = b - 1
	nJ = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	aO = nJ
aq:
	if uint32(aO-9) < 5 {
		goto i
	}
	switch aO - 32 {
	case 0:
		goto i
	default:
	case 11, 13:
		goto ar
	}
	ax = aO
	e = 1
P:
	f0 = ax & -33
	if f0 == 73 {
		goto as
	}
	if f0 != 78 {
		goto at
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	on = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dG != on {
		goto au
	}
	m.StepsLeft = b - 1
	op = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	gc = op
av:
	if gc&-33 != 65 {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	or = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dH != or {
		goto aw
	}
	m.StepsLeft = b - 1
	ot = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	gd = ot
ax:
	if gd&-33 != 78 {
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dI != ov {
		goto ay
	}
	m.StepsLeft = b - 1
	ox = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	ge = ox
az:
	if ge == 40 {
		goto aA
	}
	kQ = 9223231299366420480
	qz = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if qz < 0 {
		h = f
		i = kQ
		goto b
	}
	oz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oz - 1
	h = f
	i = kQ
	goto b
Q:
	fZ = 1
	B = fX
	O = fY
	goto i
ao:
	fX = 113
	fY = -16494
	goto Q
an:
	fX = 53
	fY = -1074
	goto Q
ar:
	if aO == 45 {
		goto aB
	}
	dv = 1
aC:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dw != nL {
		goto aD
	}
	m.StepsLeft = b - 1
	nN = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	ax = nN
	e = dv
	goto P
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = du + 1
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	aO = nI
	goto aq
a:
	m.StepsLeft = b
	return
aB:
	dv = -1
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dw + 1
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	ax = nM
	e = dv
	goto P
v:
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = fT
	qw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(qw - eZ)
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(kL-eZ) <= fT) != 0 {
		goto aE
	}
	kM = eZ + base.I32_wrap_i64(fT)
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = kM
	h = fS
	i = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = 0
	hG = base.B2i32(ae == 46)
	hH = ae - 48
	if hG|base.B2i32(uint32(hH) <= 9) != 0 {
		goto aG
	}
	ei = ae
	cq = n
	cr = n
	cs = n
	hR = a7
	ej = a8
	lY = bY
	b3 = f
aH:
	if hR != 0 {
		goto aI
	}
	c5 = b3
aJ:
	hS = 0
	if base.B2i32(ej == hS)|base.B2i32(ei&-33 != 69) == hS {
		goto aK
	}
	hT = 0
	hU = base.B2i32(ej == hT)
	if ei < hT {
		eo = cq
		ep = hU
		eq = cr
		er = cs
		ft = c5
		fu = b3
		goto R
	}
	ek = cq
	el = hU
	em = cr
	en = cs
	fr = c5
	fs = b3
aL:
	rR = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if rR < 0 {
		eo = ek
		ep = el
		eq = em
		er = en
		ft = fr
		fu = fs
		goto R
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pS - 1
	eo = ek
	ep = el
	eq = em
	er = en
	ft = fr
	fu = fs
R:
	if ep == 0 {
		ag = eo
		es = eq
		ct = er
		N = ft
		fv = fu
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
aM:
	fS = 0
	goto v
T:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ec != pB {
		goto aN
	}
	m.StepsLeft = b - 1
	pD = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	ed = pD
aO:
	if ed != 48 {
		goto aP
	}
	lW = f
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ee != pF {
		goto aR
	}
	m.StepsLeft = b - 1
	pH = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	ef = pH
aS:
	lX = lW - 1
	if ef == 48 {
		lW = lX
		goto aQ
	}
	hF = 1
	ae = ef
	a7 = hF
	a8 = hF
	co = ea
	a9 = eb
	bY = lX
	goto j
aT:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	fS = f
	goto v
at:
	if ax == 48 {
		goto aU
	}
	d8 = 0 - O
	hB = d8 - B
	if ax == 46 {
		hE = n
		ea = d8
		eb = hB
		goto T
	}
	ae = ax
	a7 = n
	a8 = n
	co = d8
	a9 = hB
	bY = f
	goto j
d:
	qA = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= qA {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	fS = f
	goto v
as:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dx != nP {
		goto aX
	}
	m.StepsLeft = b - 1
	nR = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	f1 = nR
aY:
	if f1&-33 != 78 {
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dy != nT {
		goto aZ
	}
	m.StepsLeft = b - 1
	nV = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	f2 = nV
a0:
	if f2&-33 != 70 {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dz != nX {
		goto a1
	}
	m.StepsLeft = b - 1
	nZ = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	f3 = nZ
a2:
	f4 = f3 & -33
	if f4 == 73 {
		goto a3
	}
	cc = 3
a4:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= bU {
		goto a5
	}
a6:
	if base.B2i32(l3 == 0)|base.B2i32(f4 != 73) != 0 {
		goto e
	}
	if 0 <= bU {
		goto a7
	}
a8:
	if 4294967291 < uint32(cc-5) {
		goto e
	}
	if 0 <= bU {
		goto a9
	}
ba:
	if 4294967291 < uint32(cc-6) {
		goto e
	}
	if 0 <= bU {
		goto bb
	}
bc:
	if base.B2i32(4294967291 < uint32(cc-7))|base.B2i32(bU < 0) != 0 {
		goto e
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ol - 1
e:
	om = m.G0
	ay = om - 16
	m.G0 = ay
	dE = base.I32_reinterpret_f32(base.F32_mul(base.F32_convert_i32_s(e), math.Float32frombits(uint32(0x7f800000))))
	aP = dE & 8388607
	f9 = int32(uint32(dE) >> 23)
	ga = f9 & 255
	if ga != 0 {
		goto bd
	}
	gb = 0
	if aP == gb {
		cL = 0
		bV = f
		ce = gb
		goto w
	}
	cK = base.I64_extend_i32_u(aP)
	kN = 0
	dF = base.I32_clz(aP)
	cd = dF + 81
	if cd&64 != 0 {
		goto be
	}
	if cd == 0 {
		e0 = cK
		e1 = kN
		goto U
	}
	kO = base.I64_extend_i32_u(cd)
	e0 = cK << (uint(kO) % 64)
	e1 = kN<<(uint(kO)%64) | int64(uint64(cK)>>(uint(base.I64_extend_i32_u(64-cd))%64))
U:
	*(*int64)(unsafe.Add(a, uint32(ay))) = e0
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = e1
	qx = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	qy = *(*int64)(unsafe.Add(a, uint32(ay)))
	cL = qx ^ 281474976710656
	bV = qy
	ce = 16265 - dF
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	kP = base.I64_extend_i32_u(ce)<<48 | base.I64_extend_i32_u(int32(uint32(dE)>>31))<<63 | cL
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = kP
	m.G0 = ay + 16
	h = bV
	i = kP
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dx + 1
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	f1 = nQ
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dy + 1
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	f2 = nU
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dz + 1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	f3 = nY
	goto a2
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dA != n1 {
		goto bf
	}
	m.StepsLeft = b - 1
	n3 = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	f5 = n3
bg:
	if f5&-33 != 78 {
		cb = 4
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dB != n5 {
		goto bh
	}
	m.StepsLeft = b - 1
	n7 = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	f6 = n7
bi:
	if f6&-33 != 73 {
		cb = 5
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dC != n9 {
		goto bj
	}
	m.StepsLeft = b - 1
	ob = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	f7 = ob
bk:
	if f7&-33 != 84 {
		cb = 6
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	od = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dD != od {
		goto bl
	}
	m.StepsLeft = b - 1
	of = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	f8 = of
bm:
	if f8&-33 == 89 {
		goto e
	}
	cb = 7
x:
	if l3 == 0 {
		goto d
	}
	cc = cb
	goto a4
bf:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dA + 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	f5 = n2
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dB + 1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	f6 = n6
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dC + 1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	f7 = oa
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dD + 1
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	f8 = oe
	goto bm
a5:
	oh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oh - 1
	goto a6
a7:
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oi - 1
	goto a8
a9:
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oj - 1
	goto ba
bb:
	ok = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ok - 1
	goto bc
bd:
	if ga == 255 {
		cL = base.I64_extend_i32_u(aP) << 25
		bV = f
		ce = 32767
		goto w
	}
	cL = base.I64_extend_i32_u(aP) << 25
	bV = f
	ce = f9&255 + 16256
	goto w
be:
	e0 = 0
	e1 = cK << (uint(base.I64_extend_i32_u(dF+17)) % 64)
	goto U
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dG + 1
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	gc = oo
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dH + 1
	os = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	gd = os
	goto ax
bn:
	dJ = gf
	ab = gf
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dK != oA {
		goto bp
	}
	m.StepsLeft = b - 1
	oC = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	az = oC
bq:
	gg = 26
	gh = 0
	if base.B2i32(base.B2i32(uint32(az-48) < 10)|base.B2i32(uint32(az-65) < uint32(gg))|base.B2i32(az == 95) == gh)&base.B2i32(uint32(gg) <= uint32(az-97)) == gh {
		goto br
	}
	cM = 9223231299366420480
	if az == 41 {
		h = f
		i = cM
		goto b
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= e2 {
		goto bs
	}
bt:
	if l3 == 0 {
		goto aT
	}
	if ab == 0 {
		h = f
		i = cM
		goto b
	}
	if ab&3 != 0 {
		goto bu
	}
	gk = ab
bv:
	if uint32(ab) < 4 {
		h = f
		i = cM
		goto b
	}
	gl = gk
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = base.B2i32(e2 < 0)
	if gm == 0 {
		goto bx
	}
by:
	if gm == 0 {
		goto bz
	}
bA:
	gn = gl - 4
	if gn != 0 {
		gl = gn
		goto bw
	}
	h = f
	i = cM
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dI + 1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	ge = ow
	goto az
aA:
	gf = 1
	goto bn
bp:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dK + 1
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	az = oB
	goto bq
br:
	gi = 1
	dJ = dJ + gi
	ab = ab + gi
	goto bo
bs:
	oE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oE - 1
	goto bt
bu:
	gj = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= e2 {
		goto bC
	}
bD:
	dL = gj + 1
	if dJ&3 != dL {
		gj = dL
		goto bB
	}
	gk = ab - dL
	goto bv
bC:
	oF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oF - 1
	goto bD
bx:
	oG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oG - 3
	goto by
bz:
	oH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oH - 1
	goto bA
aV:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oI - 1
	goto aW
V:
	hD = d7 - B
	a6 = hC
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 != 48 {
		goto bE
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	px = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if d9 != px {
		goto bF
	}
	m.StepsLeft = b - 1
	pz = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	a6 = pz
	goto W
bG:
	m.StepsLeft = b - 1
	pv = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	hC = pv
	goto V
aU:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dM != oJ {
		goto bH
	}
	m.StepsLeft = b - 1
	oL = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	gp = oL
bI:
	if gp&-33 == 88 {
		goto bJ
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rP = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= rP {
		goto bK
	}
	cn = hz
bL:
	d7 = 0 - O
	pt = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cn == pt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cn + 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	hC = pu
	goto V
bH:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dM + 1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	gp = oK
	goto bI
bJ:
	gq = c + 16
	gr = 0
	oN = m.G0
	d = oN - 416
	m.G0 = d
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dN != oO {
		goto bM
	}
	m.StepsLeft = b - 1
	oQ = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	dO = oQ
bN:
	switch dO - 46 {
	case 0:
		gt = 0
		goto X
	default:
		cf = dO
		cg = gr
		ch = n
		cN = f
	case 2:
		goto bO
	}
y:
	F = cf
	ci = cg
	C = gr
	aA = ch
	ac = n
	q = f
	S = 4611404543450677248
	cO = cN
	I = f
	J = f
	T = f
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = F - 48
	if uint32(gv) < 10 {
		gx = F
		goto Z
	}
	o8 = base.B2i32(F != 46)
	gw = F | 32
	if o8&base.B2i32(5 < uint32(gw-97)) != 0 {
		goto aa
	}
	if F != 46 {
		gx = gw
		goto Z
	}
	if aA != 0 {
		goto aa
	}
	dV = ci
	dW = C
	dX = 1
	dY = ac
	e3 = q
	e4 = S
	e5 = q
	e6 = I
	e7 = J
	e8 = T
bP:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dZ != pa {
		goto bQ
	}
	m.StepsLeft = b - 1
	pc = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	F = pc
	ci = dV
	C = dW
	aA = dX
	ac = dY
	q = e3
	S = e4
	cO = e5
	I = e6
	J = e7
	T = e8
	goto Y
bM:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dN + 1
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dO = oP
	goto bN
X:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dR != o0 {
		goto bR
	}
	m.StepsLeft = b - 1
	o2 = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	dS = o2
bS:
	if dS != 48 {
		goto bT
	}
	kR = f
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dT != o4 {
		goto bV
	}
	m.StepsLeft = b - 1
	o6 = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	dU = o6
bW:
	kS = kR - 1
	if dU == 48 {
		kR = kS
		goto bU
	}
	gu = 1
	cf = dU
	cg = gu
	ch = gu
	cN = kS
	goto y
bO:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dP != oS {
		goto bX
	}
	m.StepsLeft = b - 1
	oU = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	gs = oU
bY:
	aQ = gs
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != 48 {
		goto bZ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dQ != oW {
		goto b0
	}
	m.StepsLeft = b - 1
	oY = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	aQ = oY
	goto ab
bX:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dP + 1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	gs = oT
	goto bY
b1:
	cf = aQ
	cg = 1
	ch = n
	cN = f
	goto y
bZ:
	if aQ != 46 {
		goto b1
	}
	gt = 1
	goto X
b0:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dQ + 1
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	aQ = oX
	goto ab
bR:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dR + 1
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	dS = o1
	goto bS
bT:
	cf = dS
	cg = gt
	ch = 1
	cN = f
	goto y
bV:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dT + 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	dU = o5
	goto bW
b2:
	if ci == 0 {
		goto b3
	}
	if 7 < q {
		aB = C
		goto ac
	}
	k1 = 0
	k2 = (k1 - q) & 7
	if k2 == k1 {
		goto b4
	}
	gG = C
	k3 = q
	k4 = k2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = 1
	k6 = k3 + k5
	gH = gG << 4
	k7 = k4 - k5
	if k7 != 0 {
		gG = gH
		k3 = k6
		k4 = k7
		goto b5
	}
	gI = gH
	k8 = k6
b6:
	if uint64(q-1) < 7 {
		aB = gI
		goto ac
	}
	k9 = k8 - 8
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = k9 + 8
	if la != 0 {
		k9 = la
		goto b7
	}
	aB = 0
ac:
	if F&-33 == 80 {
		goto b8
	}
	lc = 0
	qT = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if qT < lc {
		fc = lc
		goto ad
	}
b9:
	pi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pi - 1
ca:
	fc = 0
ad:
	if aB == 0 {
		goto cb
	}
	if aA != 0 {
		goto cc
	}
	lf = q
cd:
	c0 = lf<<2 + fc - 32
	if base.I64_extend_i32_u(0-O) < c0 {
		goto ce
	}
	if base.I64_extend_i32_s(O-226) <= c0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	hv = d + 208
	ps = m.G0
	a5 = ps - 16
	m.G0 = a5
	if e != 0 {
		goto cg
	}
	lS = 0
	lT = 0
ch:
	*(*int64)(unsafe.Add(a, uint32(hv))) = lT
	*(*int64)(unsafe.Add(a, uint32(hv)+8)) = lS
	m.G0 = a5 + 16
	rH = *(*int64)(unsafe.Add(a, uint32(d)+208))
	rI = *(*int64)(unsafe.Add(a, uint32(d)+216))
	lU = 0
	lV = 281474976710656
	m.StepsLeft = b - 1
	Fn10620(m, d+192, rH, rI, lU, lV)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int64)(unsafe.Add(a, uint32(d)+192))
	rK = *(*int64)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	Fn10620(m, d+176, rJ, rK, lU, lV)
	a = m.M
	b = m.StepsLeft
	rL = *(*int64)(unsafe.Add(a, uint32(d)+176))
	rM = *(*int64)(unsafe.Add(a, uint32(d)+184))
	aL = rL
	aM = rM
f:
	*(*int64)(unsafe.Add(a, uint32(gq))) = aL
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = aM
	m.G0 = d + 416
	rN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	rO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = rO
	i = rN
	goto b
aa:
	goto b2
Z:
	if 57 < F {
		goto ci
	}
	ad = gv
cj:
	if q <= 7 {
		goto ck
	}
	if uint64(q) <= 28 {
		goto cl
	}
	if base.B2i32(ad == 0)|ac != 0 {
		cj = C
		ck = ac
		cP = S
		cQ = I
		cR = J
		cS = T
		goto z
	}
	m.StepsLeft = b - 1
	Fn10620(m, d+80, T, S, 0, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	qJ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	qK = *(*int64)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	Fn10612(m, d - -64, qJ, qK, I, J)
	a = m.M
	b = m.StepsLeft
	qL = *(*int64)(unsafe.Add(a, uint32(d)+72))
	qM = *(*int64)(unsafe.Add(a, uint32(d)+64))
	cj = C
	ck = 1
	cP = S
	cQ = qM
	cR = qL
	cS = T
z:
	dV = 1
	dW = cj
	dX = aA
	dY = ck
	e3 = q + 1
	e4 = cP
	e5 = cO
	e6 = cQ
	e7 = cR
	e8 = cS
	goto bP
ci:
	ad = gx - 87
	goto cj
ck:
	cj = ad + C<<4
	ck = ac
	cP = S
	cQ = I
	cR = J
	cS = T
	goto z
cl:
	gy = d + 48
	o9 = m.G0
	aR = o9 - 16
	m.G0 = aR
	if ad != 0 {
		goto cm
	}
	kV = 0
	kW = 0
cn:
	*(*int64)(unsafe.Add(a, uint32(gy))) = kW
	*(*int64)(unsafe.Add(a, uint32(gy)+8)) = kV
	m.G0 = aR + 16
	m.StepsLeft = b - 1
	Fn10620(m, d+32, T, S, 0, 4610278643543834624)
	a = m.M
	b = m.StepsLeft
	qD = *(*int64)(unsafe.Add(a, uint32(d)+48))
	qE = *(*int64)(unsafe.Add(a, uint32(d)+56))
	kX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	kY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	Fn10620(m, d+16, qD, qE, kX, kY)
	a = m.M
	b = m.StepsLeft
	qF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	qG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn10612(m, d, qF, qG, I, J)
	a = m.M
	b = m.StepsLeft
	qH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	qI = *(*int64)(unsafe.Add(a, uint32(d)))
	cj = C
	ck = ac
	cP = kY
	cQ = qI
	cR = qH
	cS = kX
	goto z
cm:
	gz = ad >> 31
	gA = ad ^ gz - gz
	kT = 0
	gB = base.I32_clz(gA)
	m.StepsLeft = b - 1
	Fn10623(m, aR, base.I64_extend_i32_u(gA), kT, gB+81)
	a = m.M
	b = m.StepsLeft
	qB = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if ad < 0 {
		goto co
	}
	kU = kT
cp:
	qC = *(*int64)(unsafe.Add(a, uint32(aR)))
	kV = qB ^ 281474976710656 + base.I64_extend_i32_u(16414-gB)<<48 | kU
	kW = qC
	goto cn
co:
	kU = int64(-9223372036854775807 - 1)
	goto cp
bQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dZ + 1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	F = pb
	ci = dV
	C = dW
	aA = dX
	ac = dY
	q = e3
	S = e4
	cO = e5
	I = e6
	J = e7
	T = e8
	goto Y
b3:
	qN = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= qN {
		goto cq
	}
	if l3 != 0 {
		goto A
	}
cr:
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = e9
	pe = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(pe - d1)
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(gC-d1) <= e9) != 0 {
		goto cs
	}
	gD = d1 + base.I32_wrap_i64(e9)
ct:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = gD
A:
	gE = d + 96
	kZ = 0
	pf = m.G0
	aS = pf - 16
	m.G0 = aS
	fa = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(e)))
	aj = fa & 4503599627370495
	fb = int64(uint64(fa)>>52) & 2047
	if base.B2i32(fb == kZ) == 0 {
		goto cu
	}
	if aj == 0 {
		goto cv
	}
	gF = base.I32_wrap_i64(base.I64_clz(aj))
	m.StepsLeft = b - 1
	Fn10623(m, aS, aj, 0, gF+49)
	a = m.M
	b = m.StepsLeft
	qO = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	qP = *(*int64)(unsafe.Add(a, uint32(aS)))
	cT = base.I64_extend_i32_u(15372 - gF)
	cU = qO ^ 281474976710656
	cV = qP
B:
	*(*int64)(unsafe.Add(a, uint32(gE))) = cV
	*(*int64)(unsafe.Add(a, uint32(gE)+8)) = fa&int64(-9223372036854775807-1) | cT<<48 | cU
	m.G0 = aS + 16
	qQ = *(*int64)(unsafe.Add(a, uint32(d)+96))
	qR = *(*int64)(unsafe.Add(a, uint32(d)+104))
	aL = qQ
	aM = qR
	goto f
cq:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 - 1
	if l3 == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 - 2
	if aA == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 - 3
	goto A
cs:
	gD = gC
	goto ct
cu:
	if fb == 2047 {
		cT = 32767
		cU = int64(uint64(aj) >> 4)
		cV = aj << 60
		goto B
	}
	cT = fb + 15360
	cU = int64(uint64(aj) >> 4)
	cV = aj << 60
	goto B
cv:
	k0 = 0
	cT = k0
	cU = kZ
	cV = k0
	goto B
b4:
	gI = C
	k8 = q
	goto b6
b8:
	m.StepsLeft = b - 1
	lb = Fn1029(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	if lb != int64(-9223372036854775807-1) {
		fc = lb
		goto ad
	}
	if l3 != 0 {
		goto cw
	}
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = cW
	ph = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(ph - d2)
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(gJ-d2) <= cW) != 0 {
		goto cx
	}
	gK = d2 + base.I32_wrap_i64(cW)
cy:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = gK
	aL = cW
	aM = 0
	goto f
cw:
	qS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= qS {
		goto b9
	}
	goto ca
cx:
	gK = gJ
	goto cy
cb:
	gL = d + 112
	ld = 0
	pj = m.G0
	aT = pj - 16
	m.G0 = aT
	fd = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(e)))
	ak = fd & 4503599627370495
	fe = int64(uint64(fd)>>52) & 2047
	if base.B2i32(fe == ld) == 0 {
		goto cz
	}
	if ak == 0 {
		goto cA
	}
	gM = base.I32_wrap_i64(base.I64_clz(ak))
	m.StepsLeft = b - 1
	Fn10623(m, aT, ak, 0, gM+49)
	a = m.M
	b = m.StepsLeft
	qU = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(aT)))
	cX = base.I64_extend_i32_u(15372 - gM)
	cY = qU ^ 281474976710656
	cZ = qV
C:
	*(*int64)(unsafe.Add(a, uint32(gL))) = cZ
	*(*int64)(unsafe.Add(a, uint32(gL)+8)) = fd&int64(-9223372036854775807-1) | cX<<48 | cY
	m.G0 = aT + 16
	qW = *(*int64)(unsafe.Add(a, uint32(d)+112))
	qX = *(*int64)(unsafe.Add(a, uint32(d)+120))
	aL = qW
	aM = qX
	goto f
cz:
	if fe == 2047 {
		cX = 32767
		cY = int64(uint64(ak) >> 4)
		cZ = ak << 60
		goto C
	}
	cX = fe + 15360
	cY = int64(uint64(ak) >> 4)
	cZ = ak << 60
	goto C
cA:
	le = 0
	cX = le
	cY = ld
	cZ = le
	goto C
cc:
	lf = cO
	goto cd
ce:
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	gN = d + 160
	pk = m.G0
	aU = pk - 16
	m.G0 = aU
	if e != 0 {
		goto cB
	}
	li = 0
	lj = 0
cC:
	*(*int64)(unsafe.Add(a, uint32(gN))) = lj
	*(*int64)(unsafe.Add(a, uint32(gN)+8)) = li
	m.G0 = aU + 16
	q0 = *(*int64)(unsafe.Add(a, uint32(d)+160))
	q1 = *(*int64)(unsafe.Add(a, uint32(d)+168))
	lk = -1
	ll = 9223090561878065151
	m.StepsLeft = b - 1
	Fn10620(m, d+144, q0, q1, lk, ll)
	a = m.M
	b = m.StepsLeft
	q2 = *(*int64)(unsafe.Add(a, uint32(d)+144))
	q3 = *(*int64)(unsafe.Add(a, uint32(d)+152))
	m.StepsLeft = b - 1
	Fn10620(m, d+128, q2, q3, lk, ll)
	a = m.M
	b = m.StepsLeft
	q4 = *(*int64)(unsafe.Add(a, uint32(d)+128))
	q5 = *(*int64)(unsafe.Add(a, uint32(d)+136))
	aL = q4
	aM = q5
	goto f
cB:
	gO = e >> 31
	gP = e ^ gO - gO
	lg = 0
	gQ = base.I32_clz(gP)
	m.StepsLeft = b - 1
	Fn10623(m, aU, base.I64_extend_i32_u(gP), lg, gQ+81)
	a = m.M
	b = m.StepsLeft
	qY = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if e < 0 {
		goto cD
	}
	lh = lg
cE:
	qZ = *(*int64)(unsafe.Add(a, uint32(aU)))
	li = qY ^ 281474976710656 + base.I64_extend_i32_u(16414-gQ)<<48 | lh
	lj = qZ
	goto cC
cD:
	lh = int64(-9223372036854775807 - 1)
	goto cE
cf:
	if 0 <= aB {
		goto cF
	}
	d4 = aB
	fg = c0
	U = I
	D = J
cG:
	lu = fg + base.I64_extend_i32_u(32-O)
	gW = base.I32_wrap_i64(lu)
	gX = 0
	if gX < gW {
		goto cH
	}
	gY = gX
cI:
	if lu < base.I64_extend_i32_u(B) {
		goto cJ
	}
	cm = B
cK:
	if 113 <= uint32(cm) {
		goto cL
	}
	g3 = d + 352
	fU = float64(1)
	w = 144 - cm
	if 1024 <= w {
		goto cM
	}
	if -1023 < w {
		b8 = fU
		aX = w
		goto k
	}
	nA = base.F64_mul(fU, float64(2.004168360008973e-292))
	if 4294965304 < uint32(w) {
		goto cN
	}
	g6 = -2960
	if uint32(w) <= uint32(g6) {
		goto cO
	}
	g7 = w
cP:
	b8 = base.F64_mul(nA, float64(2.004168360008973e-292))
	aX = g7 + 1938
k:
	lz = 0
	pn = m.G0
	aY = pn - 16
	m.G0 = aY
	fh = base.I64_reinterpret_f64(base.F64_mul(b8, base.F64_reinterpret_i64(base.I64_extend_i32_u(aX+1023)<<52)))
	am = fh & 4503599627370495
	fi = int64(uint64(fh)>>52) & 2047
	if base.B2i32(fi == lz) == 0 {
		goto cQ
	}
	if am == 0 {
		goto cR
	}
	g8 = base.I32_wrap_i64(base.I64_clz(am))
	m.StepsLeft = b - 1
	Fn10623(m, aY, am, 0, g8+49)
	a = m.M
	b = m.StepsLeft
	rc = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	rd = *(*int64)(unsafe.Add(a, uint32(aY)))
	c1 = base.I64_extend_i32_u(15372 - g8)
	c2 = rc ^ 281474976710656
	c3 = rd
D:
	*(*int64)(unsafe.Add(a, uint32(g3))) = c3
	*(*int64)(unsafe.Add(a, uint32(g3)+8)) = fh&int64(-9223372036854775807-1) | c1<<48 | c2
	m.G0 = aY + 16
	g9 = d + 336
	po = m.G0
	aZ = po - 16
	m.G0 = aZ
	if e != 0 {
		goto cS
	}
	lD = 0
	lE = 0
cT:
	*(*int64)(unsafe.Add(a, uint32(g9))) = lE
	*(*int64)(unsafe.Add(a, uint32(g9)+8)) = lD
	m.G0 = aZ + 16
	rg = *(*int64)(unsafe.Add(a, uint32(d)+360))
	lF = *(*int64)(unsafe.Add(a, uint32(d)+344))
	rh = *(*int64)(unsafe.Add(a, uint32(d)+336))
	ri = *(*int64)(unsafe.Add(a, uint32(d)+352))
	fj = lF
	fk = rh
	fl = rg&9223372036854775807 | lF&int64(-9223372036854775807-1)
	fm = ri
cU:
	hd = d + 320
	he = 1
	r = 0
	fn = D & 9223372036854775807
	lG = 9223090561878065152
	if fn == lG {
		goto cV
	}
	hf = base.B2i32(uint64(lG) < uint64(fn))
cW:
	if hf != 0 {
		hi = he
		goto cX
	}
	if U|r|(fn|0) == 0 {
		goto cY
	}
	if 0 <= D&r {
		goto cZ
	}
	if D == r {
		goto c0
	}
	hh = base.B2i32(r < D)
c1:
	if hh != 0 {
		goto c2
	}
	hi = base.B2i32(U^r|(D^r) != 0)
cX:
	a0 = hi
l:
	d5 = base.B2i32(d4&he == 0) & (base.B2i32(a0 != 0) & base.B2i32(uint32(cm) < 32))
	d6 = d4 | d5
	pp = m.G0
	a1 = pp - 16
	m.G0 = a1
	if d6 != 0 {
		goto c3
	}
	lH = 0
	lI = 0
c4:
	*(*int64)(unsafe.Add(a, uint32(hd))) = lI
	*(*int64)(unsafe.Add(a, uint32(hd)+8)) = lH
	m.G0 = a1 + 16
	rl = *(*int64)(unsafe.Add(a, uint32(d)+320))
	rm = *(*int64)(unsafe.Add(a, uint32(d)+328))
	m.StepsLeft = b - 1
	Fn10620(m, d+304, fk, fj, rl, rm)
	a = m.M
	b = m.StepsLeft
	rn = *(*int64)(unsafe.Add(a, uint32(d)+304))
	ro = *(*int64)(unsafe.Add(a, uint32(d)+312))
	m.StepsLeft = b - 1
	Fn10612(m, d+272, rn, ro, fm, fl)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		goto c5
	}
	lJ = U
c6:
	if d5 != 0 {
		goto c7
	}
	lK = D
c8:
	m.StepsLeft = b - 1
	Fn10620(m, d+288, fk, fj, lJ, lK)
	a = m.M
	b = m.StepsLeft
	rp = *(*int64)(unsafe.Add(a, uint32(d)+288))
	rq = *(*int64)(unsafe.Add(a, uint32(d)+296))
	rr = *(*int64)(unsafe.Add(a, uint32(d)+272))
	rs = *(*int64)(unsafe.Add(a, uint32(d)+280))
	m.StepsLeft = b - 1
	Fn10612(m, d+256, rp, rq, rr, rs)
	a = m.M
	b = m.StepsLeft
	hk = d + 240
	rt = *(*int64)(unsafe.Add(a, uint32(d)+256))
	ru = *(*int64)(unsafe.Add(a, uint32(d)+264))
	pq = m.G0
	hl = 16
	a2 = pq - hl
	m.G0 = a2
	m.StepsLeft = b - 1
	Fn10612(m, a2, rt, ru, fm, fl^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	rv = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	rw = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = rw
	*(*int64)(unsafe.Add(a, uint32(hk)+8)) = rv
	m.G0 = a2 + hl
	L = *(*int64)(unsafe.Add(a, uint32(d)+240))
	A = *(*int64)(unsafe.Add(a, uint32(d)+248))
	s = 0
	fo = A & 9223372036854775807
	lL = 9223090561878065152
	if fo == lL {
		goto c9
	}
	hm = base.B2i32(uint64(lL) < uint64(fo))
da:
	if hm != 0 {
		hp = 1
		goto db
	}
	if L|s|(fo|0) == 0 {
		goto dc
	}
	if 0 <= A&s {
		goto dd
	}
	if A == s {
		goto de
	}
	ho = base.B2i32(s < A)
df:
	if ho != 0 {
		goto dg
	}
	hp = base.B2i32(L^s|(A^s) != 0)
db:
	a3 = hp
m:
	if a3 == 0 {
		goto dh
	}
di:
	hq = d + 224
	x = base.I32_wrap_i64(fg)
	pr = m.G0
	j = pr - 80
	m.G0 = j
	if 16384 <= x {
		goto dj
	}
	if -16383 < x {
		bW = L
		bX = A
		a4 = x
		goto n
	}
	m.StepsLeft = b - 1
	Fn10620(m, j - -64, L, A, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	lO = *(*int64)(unsafe.Add(a, uint32(j)+72))
	lP = *(*int64)(unsafe.Add(a, uint32(j)+64))
	if 4294934644 < uint32(x) {
		goto dk
	}
	m.StepsLeft = b - 1
	Fn10620(m, j+48, lP, lO, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	ht = -48920
	if uint32(x) <= uint32(ht) {
		goto dl
	}
	hu = x
dm:
	rz = *(*int64)(unsafe.Add(a, uint32(j)+56))
	rA = *(*int64)(unsafe.Add(a, uint32(j)+48))
	bW = rA
	bX = rz
	a4 = hu + 32538
n:
	m.StepsLeft = b - 1
	Fn10620(m, j, bW, bX, 0, base.I64_extend_i32_u(a4+16383)<<48)
	a = m.M
	b = m.StepsLeft
	rB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(hq)+8)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(hq))) = rC
	m.G0 = j + 80
	rD = *(*int64)(unsafe.Add(a, uint32(d)+224))
	rE = *(*int64)(unsafe.Add(a, uint32(d)+232))
	aL = rD
	aM = rE
	goto f
cF:
	gR = aB
	lm = c0
	K = I
	v = J
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = 0
	m.StepsLeft = b - 1
	Fn10612(m, d+400, K, v, ln, -4611967493404098560)
	a = m.M
	b = m.StepsLeft
	al = 4611123068473966592
	d3 = -1
	ff = v & 9223372036854775807
	lo = 9223090561878065152
	if ff == lo {
		goto do
	}
	gS = base.B2i32(uint64(lo) < uint64(ff))
dp:
	if gS != 0 {
		cl = d3
		goto E
	}
	if K|(ff|4611123068473966592) == 0 {
		goto dq
	}
	if 0 <= v&al {
		goto dr
	}
	if v == al {
		goto ds
	}
	gT = base.B2i32(al < v)
dt:
	if gT != 0 {
		cl = d3
		goto E
	}
	cl = base.B2i32(K|(v^al) != 0)
E:
	aV = cl
ae:
	q6 = *(*int64)(unsafe.Add(a, uint32(d)+400))
	pl = base.B2i32(0 <= aV)
	if 0 <= aV {
		goto du
	}
	lp = K
dv:
	q7 = *(*int64)(unsafe.Add(a, uint32(d)+408))
	if 0 <= aV {
		goto dw
	}
	lq = v
dx:
	m.StepsLeft = b - 1
	Fn10612(m, d+384, K, v, lp, lq)
	a = m.M
	b = m.StepsLeft
	gU = gR << 1
	gV = pl | gU
	lr = lm - 1
	ls = *(*int64)(unsafe.Add(a, uint32(d)+392))
	lt = *(*int64)(unsafe.Add(a, uint32(d)+384))
	if 0 <= gU {
		gR = gV
		lm = lr
		K = lt
		v = ls
		goto dn
	}
	d4 = gV
	fg = lr
	U = lt
	D = ls
	goto cG
do:
	gS = base.B2i32(K != ln)
	goto dp
dq:
	aV = 0
	goto ae
dr:
	if base.B2i32(v != al)&base.B2i32(v < al) != 0 {
		cl = d3
		goto E
	}
	aV = base.B2i32(K|(v^al) != 0)
	goto ae
ds:
	gT = base.B2i32(K != 0)
	goto dt
du:
	lp = q6
	goto dv
dw:
	lq = q7
	goto dx
cH:
	gY = gW
	goto cI
cJ:
	cm = gY
	goto cK
cL:
	gZ = d + 368
	pm = m.G0
	aW = pm - 16
	m.G0 = aW
	if e != 0 {
		goto dy
	}
	lx = 0
	ly = 0
dz:
	*(*int64)(unsafe.Add(a, uint32(gZ))) = ly
	*(*int64)(unsafe.Add(a, uint32(gZ)+8)) = lx
	m.G0 = aW + 16
	ra = *(*int64)(unsafe.Add(a, uint32(d)+376))
	rb = *(*int64)(unsafe.Add(a, uint32(d)+368))
	fj = ra
	fk = rb
	fl = f
	fm = 0
	goto cU
dy:
	g0 = e >> 31
	g1 = e ^ g0 - g0
	lv = 0
	g2 = base.I32_clz(g1)
	m.StepsLeft = b - 1
	Fn10623(m, aW, base.I64_extend_i32_u(g1), lv, g2+81)
	a = m.M
	b = m.StepsLeft
	q8 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if e < 0 {
		goto dA
	}
	lw = lv
dB:
	q9 = *(*int64)(unsafe.Add(a, uint32(aW)))
	lx = q8 ^ 281474976710656 + base.I64_extend_i32_u(16414-g2)<<48 | lw
	ly = q9
	goto dz
dA:
	lw = int64(-9223372036854775807 - 1)
	goto dB
cM:
	nz = base.F64_mul(fU, float64(8.98846567431158e+307))
	if uint32(w) < 2047 {
		goto dC
	}
	g4 = 3069
	if uint32(g4) <= uint32(w) {
		goto dD
	}
	g5 = w
dE:
	b8 = base.F64_mul(nz, float64(8.98846567431158e+307))
	aX = g5 - 2046
	goto k
dC:
	b8 = nz
	aX = w - 1023
	goto k
dD:
	g5 = g4
	goto dE
cN:
	b8 = nA
	aX = w + 969
	goto k
cO:
	g7 = g6
	goto cP
cQ:
	if fi == 2047 {
		c1 = 32767
		c2 = int64(uint64(am) >> 4)
		c3 = am << 60
		goto D
	}
	c1 = fi + 15360
	c2 = int64(uint64(am) >> 4)
	c3 = am << 60
	goto D
cR:
	lA = 0
	c1 = lA
	c2 = lz
	c3 = lA
	goto D
cS:
	ha = e >> 31
	hb = e ^ ha - ha
	lB = 0
	hc = base.I32_clz(hb)
	m.StepsLeft = b - 1
	Fn10623(m, aZ, base.I64_extend_i32_u(hb), lB, hc+81)
	a = m.M
	b = m.StepsLeft
	re = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	if e < 0 {
		goto dF
	}
	lC = lB
dG:
	rf = *(*int64)(unsafe.Add(a, uint32(aZ)))
	lD = re ^ 281474976710656 + base.I64_extend_i32_u(16414-hc)<<48 | lC
	lE = rf
	goto cT
dF:
	lC = int64(-9223372036854775807 - 1)
	goto dG
cV:
	hf = base.B2i32(U != r)
	goto cW
cY:
	a0 = 0
	goto l
cZ:
	if D == r {
		goto dH
	}
	hg = base.B2i32(D < r)
dI:
	if hg != 0 {
		goto dJ
	}
	a0 = base.B2i32(U^r|(D^r) != 0)
	goto l
dH:
	hg = base.B2i32(uint64(U) < uint64(r))
	goto dI
dJ:
	a0 = -1
	goto l
c0:
	hh = base.B2i32(uint64(r) < uint64(U))
	goto c1
c2:
	a0 = -1
	goto l
c3:
	hj = base.I32_clz(d6)
	m.StepsLeft = b - 1
	Fn10623(m, a1, base.I64_extend_i32_u(d6), 0, 112-(hj^31))
	a = m.M
	b = m.StepsLeft
	rj = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	rk = *(*int64)(unsafe.Add(a, uint32(a1)))
	lH = rj ^ 281474976710656 + base.I64_extend_i32_u(16414-hj)<<48
	lI = rk
	goto c4
c5:
	lJ = 0
	goto c6
c7:
	lK = 0
	goto c8
c9:
	hm = base.B2i32(L != s)
	goto da
dc:
	a3 = 0
	goto m
dd:
	if A == s {
		goto dK
	}
	hn = base.B2i32(A < s)
dL:
	if hn != 0 {
		goto dM
	}
	a3 = base.B2i32(L^s|(A^s) != 0)
	goto m
dK:
	hn = base.B2i32(uint64(L) < uint64(s))
	goto dL
dM:
	a3 = -1
	goto m
de:
	ho = base.B2i32(uint64(s) < uint64(L))
	goto df
dg:
	a3 = -1
	goto m
dh:
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	goto di
dj:
	m.StepsLeft = b - 1
	Fn10620(m, j+32, L, A, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	lM = *(*int64)(unsafe.Add(a, uint32(j)+40))
	lN = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if uint32(x) < 32767 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn10620(m, j+16, lN, lM, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	hr = 49149
	if uint32(hr) <= uint32(x) {
		goto dO
	}
	hs = x
dP:
	rx = *(*int64)(unsafe.Add(a, uint32(j)+24))
	ry = *(*int64)(unsafe.Add(a, uint32(j)+16))
	bW = ry
	bX = rx
	a4 = hs - 32766
	goto n
dN:
	bW = lN
	bX = lM
	a4 = x - 16383
	goto n
dO:
	hs = hr
	goto dP
dk:
	bW = lP
	bX = lO
	a4 = x + 16269
	goto n
dl:
	hu = ht
	goto dm
cg:
	hw = e >> 31
	hx = e ^ hw - hw
	lQ = 0
	hy = base.I32_clz(hx)
	m.StepsLeft = b - 1
	Fn10623(m, a5, base.I64_extend_i32_u(hx), lQ, hy+81)
	a = m.M
	b = m.StepsLeft
	rF = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if e < 0 {
		goto dQ
	}
	lR = lQ
dR:
	rG = *(*int64)(unsafe.Add(a, uint32(a5)))
	lS = rF ^ 281474976710656 + base.I64_extend_i32_u(16414-hy)<<48 | lR
	lT = rG
	goto ch
dQ:
	lR = int64(-9223372036854775807 - 1)
	goto dR
bK:
	hA = hz - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hA
	cn = hA
	goto bL
dS:
	ae = a6
	a7 = n
	a8 = 1
	co = d7
	a9 = hD
	bY = f
	goto j
bE:
	if a6 != 46 {
		goto dS
	}
	hE = 1
	ea = d7
	eb = hD
	goto T
bF:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d9 + 1
	py = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	a6 = py
	goto W
aN:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ec + 1
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	ed = pC
	goto aO
aP:
	ae = ed
	a7 = 1
	a8 = hE
	co = ea
	a9 = eb
	bY = f
	goto j
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ee + 1
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	ef = pG
	goto aS
S:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+896))
	if bj == 0 {
		goto dT
	}
	hX = 0
	if base.B2i32(N != fv)|base.B2i32(9 < fv)|base.B2i32(fZ|base.B2i32(int32(uint32(bj)>>(uint(B)%32)) == hX) != 1) == hX {
		goto dU
	}
	if base.I64_extend_i32_u(int32(uint32(co)>>1)) < N {
		goto dV
	}
	if N < base.I64_extend_i32_s(O-226) {
		goto dW
	}
	if ag != 0 {
		goto dX
	}
	eu = ct
dY:
	Q = base.I32_wrap_i64(N)
	if base.B2i32(9 <= es)|base.B2i32(17 < N)|base.B2i32(Q < es) != 0 {
		goto af
	}
	if N == 9 {
		goto dZ
	}
	if N <= 8 {
		goto d0
	}
	iJ = B + Q*-3 + 27
	cv = *(*int32)(unsafe.Add(a, uint32(c)+896))
	if int32(uint32(cv)>>(uint(iJ)%32)) != 0 {
		goto d1
	}
	iK = 0
d2:
	if iK != 0 {
		goto af
	}
	iL = c + 384
	p3 = m.G0
	bu = p3 - 16
	m.G0 = bu
	if e != 0 {
		goto d3
	}
	mG = 0
	mH = 0
d4:
	*(*int64)(unsafe.Add(a, uint32(iL))) = mH
	*(*int64)(unsafe.Add(a, uint32(iL)+8)) = mG
	m.G0 = bu + 16
	iP = c + 368
	p4 = m.G0
	bv = p4 - 16
	m.G0 = bv
	if cv != 0 {
		goto d5
	}
	mI = 0
	mJ = 0
d6:
	*(*int64)(unsafe.Add(a, uint32(iP))) = mJ
	*(*int64)(unsafe.Add(a, uint32(iP)+8)) = mI
	m.G0 = bv + 16
	sQ = *(*int64)(unsafe.Add(a, uint32(c)+384))
	sR = *(*int64)(unsafe.Add(a, uint32(c)+392))
	sS = *(*int64)(unsafe.Add(a, uint32(c)+368))
	sT = *(*int64)(unsafe.Add(a, uint32(c)+376))
	m.StepsLeft = b - 1
	Fn10620(m, c+352, sQ, sR, sS, sT)
	a = m.M
	b = m.StepsLeft
	iR = c + 336
	cw = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[1])))
	p5 = m.G0
	bw = p5 - 16
	m.G0 = bw
	if cw != 0 {
		goto d7
	}
	mM = 0
	mN = 0
d8:
	*(*int64)(unsafe.Add(a, uint32(iR))) = mN
	*(*int64)(unsafe.Add(a, uint32(iR)+8)) = mM
	m.G0 = bw + 16
	sW = *(*int64)(unsafe.Add(a, uint32(c)+352))
	sX = *(*int64)(unsafe.Add(a, uint32(c)+360))
	sY = *(*int64)(unsafe.Add(a, uint32(c)+336))
	sZ = *(*int64)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn10620(m, c+320, sW, sX, sY, sZ)
	a = m.M
	b = m.StepsLeft
	s0 = *(*int64)(unsafe.Add(a, uint32(c)+328))
	s1 = *(*int64)(unsafe.Add(a, uint32(c)+320))
	h = s1
	i = s0
	goto b
aG:
	cp = ae
	af = n
	hI = hH
	hJ = hG
	ba = n
	P = n
	bb = a7
	bc = a8
	bZ = bY
	b0 = f
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hJ&1 != 0 {
		goto ea
	}
	c4 = b0 + 1
	if P <= 2044 {
		goto eb
	}
	if cp == 48 {
		bd = af
		be = ba
		bf = P
		bg = bb
		bh = bc
		b1 = bZ
		b2 = c4
		goto F
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = pL | 1
	bd = af
	be = 18396
	bf = P
	bg = bb
	bh = bc
	b1 = bZ
	b2 = c4
F:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eh != pM {
		goto ec
	}
	m.StepsLeft = b - 1
	pO = Fn10468(m, l1)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	bi = pO
ed:
	hP = base.B2i32(bi == 46)
	hQ = bi - 48
	if hP|base.B2i32(uint32(hQ) < 10) != 0 {
		cp = bi
		af = bd
		hI = hQ
		hJ = hP
		ba = be
		P = bf
		bb = bg
		bc = bh
		bZ = b1
		b0 = b2
		goto d9
	}
	ei = bi
	cq = bd
	cr = be
	cs = bf
	hR = bg
	ej = bh
	lY = b1
	b3 = b2
	goto aH
ea:
	if bb != 0 {
		ek = af
		el = base.B2i32(bc == 0)
		em = ba
		en = P
		fr = bZ
		fs = b0
		goto aL
	}
	bd = af
	be = ba
	bf = P
	bg = 1
	bh = bc
	b1 = b0
	b2 = b0
	goto F
eb:
	if cp == 48 {
		goto ee
	}
	hK = base.I32_wrap_i64(c4)
ef:
	hL = c + 896 + P<<2
	if af != 0 {
		goto eg
	}
	hM = hI
eh:
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	hN = 1
	eg = af + hN
	pK = base.B2i32(eg == 9)
	if eg == 9 {
		goto ei
	}
	hO = eg
ej:
	bd = hO
	be = hK
	bf = pK + P
	bg = bb
	bh = hN
	b1 = bZ
	b2 = c4
	goto F
ee:
	hK = ba
	goto ef
eg:
	pJ = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = cp + pJ*10 - 48
	goto eh
ei:
	hO = 0
	goto ej
ec:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eh + 1
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	bi = pN
	goto ed
aI:
	c5 = lY
	goto aJ
aK:
	m.StepsLeft = b - 1
	lZ = Fn1029(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	if lZ != int64(-9223372036854775807-1) {
		fq = lZ
		goto ag
	}
	if l3 == 0 {
		goto aM
	}
	fp = 0
	rQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if rQ < fp {
		fq = fp
		goto ag
	}
	pR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pR - 1
	fq = fp
ag:
	ag = cq
	es = cr
	ct = cs
	N = c5 + fq
	fv = b3
	goto S
dT:
	hV = c + 32
	l4 = 0
	pT = m.G0
	bk = pT - 16
	m.G0 = bk
	fw = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(e)))
	an = fw & 4503599627370495
	fx = int64(uint64(fw)>>52) & 2047
	if base.B2i32(fx == l4) == 0 {
		goto ek
	}
	if an == 0 {
		goto el
	}
	hW = base.I32_wrap_i64(base.I64_clz(an))
	m.StepsLeft = b - 1
	Fn10623(m, bk, an, 0, hW+49)
	a = m.M
	b = m.StepsLeft
	rS = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	rT = *(*int64)(unsafe.Add(a, uint32(bk)))
	c6 = base.I64_extend_i32_u(15372 - hW)
	c7 = rS ^ 281474976710656
	c8 = rT
G:
	*(*int64)(unsafe.Add(a, uint32(hV))) = c8
	*(*int64)(unsafe.Add(a, uint32(hV)+8)) = fw&int64(-9223372036854775807-1) | c6<<48 | c7
	m.G0 = bk + 16
	rU = *(*int64)(unsafe.Add(a, uint32(c)+40))
	rV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	h = rV
	i = rU
	goto b
ek:
	if fx == 2047 {
		c6 = 32767
		c7 = int64(uint64(an) >> 4)
		c8 = an << 60
		goto G
	}
	c6 = fx + 15360
	c7 = int64(uint64(an) >> 4)
	c8 = an << 60
	goto G
el:
	l5 = 0
	c6 = l5
	c7 = l4
	c8 = l5
	goto G
dU:
	hY = c + 80
	pU = m.G0
	bl = pU - 16
	m.G0 = bl
	if e != 0 {
		goto em
	}
	l8 = 0
	l9 = 0
en:
	*(*int64)(unsafe.Add(a, uint32(hY))) = l9
	*(*int64)(unsafe.Add(a, uint32(hY)+8)) = l8
	m.G0 = bl + 16
	h2 = c - -64
	pV = m.G0
	bm = pV - 16
	m.G0 = bm
	if bj != 0 {
		goto eo
	}
	ma = 0
	mb = 0
ep:
	*(*int64)(unsafe.Add(a, uint32(h2))) = mb
	*(*int64)(unsafe.Add(a, uint32(h2)+8)) = ma
	m.G0 = bm + 16
	r0 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	r1 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	r2 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	r3 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn10620(m, c+48, r0, r1, r2, r3)
	a = m.M
	b = m.StepsLeft
	r4 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	r5 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	h = r5
	i = r4
	goto b
em:
	hZ = e >> 31
	h0 = e ^ hZ - hZ
	l6 = 0
	h1 = base.I32_clz(h0)
	m.StepsLeft = b - 1
	Fn10623(m, bl, base.I64_extend_i32_u(h0), l6, h1+81)
	a = m.M
	b = m.StepsLeft
	rW = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if e < 0 {
		goto eq
	}
	l7 = l6
er:
	rX = *(*int64)(unsafe.Add(a, uint32(bl)))
	l8 = rW ^ 281474976710656 + base.I64_extend_i32_u(16414-h1)<<48 | l7
	l9 = rX
	goto en
eq:
	l7 = int64(-9223372036854775807 - 1)
	goto er
eo:
	h3 = base.I32_clz(bj)
	m.StepsLeft = b - 1
	Fn10623(m, bm, base.I64_extend_i32_u(bj), 0, 112-(h3^31))
	a = m.M
	b = m.StepsLeft
	rY = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	rZ = *(*int64)(unsafe.Add(a, uint32(bm)))
	ma = rY ^ 281474976710656 + base.I64_extend_i32_u(16414-h3)<<48
	mb = rZ
	goto ep
dV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	h4 = c + 128
	pW = m.G0
	bn = pW - 16
	m.G0 = bn
	if e != 0 {
		goto es
	}
	me = 0
	mf = 0
et:
	*(*int64)(unsafe.Add(a, uint32(h4))) = mf
	*(*int64)(unsafe.Add(a, uint32(h4)+8)) = me
	m.G0 = bn + 16
	r8 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	r9 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	mg = -1
	mh = 9223090561878065151
	m.StepsLeft = b - 1
	Fn10620(m, c+112, r8, r9, mg, mh)
	a = m.M
	b = m.StepsLeft
	sa = *(*int64)(unsafe.Add(a, uint32(c)+112))
	sb = *(*int64)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn10620(m, c+96, sa, sb, mg, mh)
	a = m.M
	b = m.StepsLeft
	sc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	sd = *(*int64)(unsafe.Add(a, uint32(c)+96))
	h = sd
	i = sc
	goto b
es:
	h5 = e >> 31
	h6 = e ^ h5 - h5
	mc = 0
	h7 = base.I32_clz(h6)
	m.StepsLeft = b - 1
	Fn10623(m, bn, base.I64_extend_i32_u(h6), mc, h7+81)
	a = m.M
	b = m.StepsLeft
	r6 = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	if e < 0 {
		goto eu
	}
	md = mc
ev:
	r7 = *(*int64)(unsafe.Add(a, uint32(bn)))
	me = r6 ^ 281474976710656 + base.I64_extend_i32_u(16414-h7)<<48 | md
	mf = r7
	goto et
eu:
	md = int64(-9223372036854775807 - 1)
	goto ev
dW:
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	h8 = c + 176
	pX = m.G0
	bo = pX - 16
	m.G0 = bo
	if e != 0 {
		goto ew
	}
	mk = 0
	ml = 0
ex:
	*(*int64)(unsafe.Add(a, uint32(h8))) = ml
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = mk
	m.G0 = bo + 16
	sg = *(*int64)(unsafe.Add(a, uint32(c)+176))
	sh = *(*int64)(unsafe.Add(a, uint32(c)+184))
	mm = 0
	mn = 281474976710656
	m.StepsLeft = b - 1
	Fn10620(m, c+160, sg, sh, mm, mn)
	a = m.M
	b = m.StepsLeft
	si = *(*int64)(unsafe.Add(a, uint32(c)+160))
	sj = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn10620(m, c+144, si, sj, mm, mn)
	a = m.M
	b = m.StepsLeft
	sk = *(*int64)(unsafe.Add(a, uint32(c)+152))
	sl = *(*int64)(unsafe.Add(a, uint32(c)+144))
	h = sl
	i = sk
	goto b
ew:
	h9 = e >> 31
	ia = e ^ h9 - h9
	mi = 0
	ib = base.I32_clz(ia)
	m.StepsLeft = b - 1
	Fn10623(m, bo, base.I64_extend_i32_u(ia), mi, ib+81)
	a = m.M
	b = m.StepsLeft
	se = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if e < 0 {
		goto ey
	}
	mj = mi
ez:
	sf = *(*int64)(unsafe.Add(a, uint32(bo)))
	mk = se ^ 281474976710656 + base.I64_extend_i32_u(16414-ib)<<48 | mj
	ml = sf
	goto ex
ey:
	mj = int64(-9223372036854775807 - 1)
	goto ez
dX:
	if ag <= 8 {
		goto eA
	}
eB:
	eu = ct + 1
	goto dY
eA:
	ic = c + 896 + ct<<2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = (1 - ag) & 7
	if ie == 0 {
		goto eC
	}
	ig = id
	ih = ag
	ii = ie
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = 1
	ik = ih + ij
	il = ig * 10
	im = ii - ij
	if im != 0 {
		ig = il
		ih = ik
		ii = im
		goto eD
	}
	et = il
	in = ik
eE:
	if 7 <= uint32(ag-2) {
		goto eF
	}
	is = et
eG:
	*(*int32)(unsafe.Add(a, uint32(ic))) = is
	goto eB
eC:
	et = id
	in = ag
	goto eE
eF:
	io = et
	ip = in - 9
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = io * 100000000
	ir = ip + 8
	if ir != 0 {
		io = iq
		ip = ir
		goto eH
	}
	is = iq
	goto eG
af:
	ex = eu<<2 + c + 900
	iV = eu + 1
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = iV - 1
	iW = ex - 4
	p6 = *(*int32)(unsafe.Add(a, uint32(ex-8)))
	if p6 == 0 {
		ex = iW
		iV = aC
		goto eI
	}
	iX = 0
	ey = base.I32_rem_s(Q, int32(9))
	if ey == iX {
		goto eJ
	}
	if N < 0 {
		goto eK
	}
	ez = ey
eL:
	if aC == 0 {
		goto eM
	}
	cx = 0
	eA = *(*int32)(unsafe.Add(a, uint32((cx-ez)<<2)+uint32(_consts[3])))
	p7 = base.I32_div_s(int32(1000000000), eA)
	cy = c + 896
	eB = cx
	cz = cx
	eC = Q
	iZ = cx
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	i1 = base.I32_div_u_s(i0, eA)
	i2 = iZ + i1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i2
	i3 = base.B2i32(i2 == 0) & base.B2i32(eB == cz)
	if i3 != 0 {
		goto eO
	}
	cA = cz
eP:
	if i3 != 0 {
		goto eQ
	}
	cB = eC
eR:
	eD = (i0 - eA*i1) * p7
	i4 = eB + 1
	if aC != i4 {
		cy = cy + 4
		eB = i4
		cz = cA
		eC = cB
		iZ = eD
		goto eN
	}
	if eD == 0 {
		eE = aC
		eF = cA
		eG = cB
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = eD
	eE = aC + 1
	eF = cA
	eG = cB
ah:
	i5 = eE
	i6 = eF
	i7 = eG - ez + 9
eS:
	i8 = i5
	aD = i6
	bx = i7
	i9 = iX
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = i8
	eH = i9
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(bx < 36) == 0 {
		goto eV
	}
eW:
	G = cC
	ja = 0
	jb = cC + 2047
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = jb & 2047
	jc = c + 896 + aE<<2
	s2 = int64(*(*uint32)(unsafe.Add(a, uint32(jc))))
	c9 = base.I64_extend_i32_u(ja) + s2<<29
	if uint64(c9) < 1000000001 {
		goto eY
	}
	mO = 1000000000
	mP = base.I64_div_u_s(c9, mO)
	fy = c9 - mP*mO
	cD = base.I32_wrap_i64(mP)
eZ:
	*(*uint32)(unsafe.Add(a, uint32(jc))) = uint32(fy)
	if fy == 0 {
		goto e0
	}
	jd = G
e1:
	if aE == aD {
		goto e2
	}
	je = jd
e3:
	eI = (G - 1) & 2047
	if aE != eI {
		goto e4
	}
	jf = je
e5:
	if aE != aD {
		G = jf
		ja = cD
		jb = aE - 1
		goto eX
	}
	jg = eH - 29
	if cD == 0 {
		cC = G
		eH = jg
		goto eU
	}
	eJ = (aD - 1) & 2047
	if eJ == G {
		goto e6
	}
	jk = G
e7:
	*(*int32)(unsafe.Add(a, uint32(c+896+eJ<<2))) = cD
	i8 = jk
	aD = eJ
	bx = bx + 9
	i9 = jg
	goto eT
dZ:
	it = c + 224
	pY = m.G0
	bp = pY - 16
	m.G0 = bp
	if e != 0 {
		goto e8
	}
	mq = 0
	mr = 0
e9:
	*(*int64)(unsafe.Add(a, uint32(it))) = mr
	*(*int64)(unsafe.Add(a, uint32(it)+8)) = mq
	m.G0 = bp + 16
	ix = c + 208
	ev = *(*int32)(unsafe.Add(a, uint32(c)+896))
	pZ = m.G0
	bq = pZ - 16
	m.G0 = bq
	if ev != 0 {
		goto fa
	}
	ms = 0
	mt = 0
fb:
	*(*int64)(unsafe.Add(a, uint32(ix))) = mt
	*(*int64)(unsafe.Add(a, uint32(ix)+8)) = ms
	m.G0 = bq + 16
	sq = *(*int64)(unsafe.Add(a, uint32(c)+224))
	sr = *(*int64)(unsafe.Add(a, uint32(c)+232))
	ss = *(*int64)(unsafe.Add(a, uint32(c)+208))
	st = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn10620(m, c+192, sq, sr, ss, st)
	a = m.M
	b = m.StepsLeft
	su = *(*int64)(unsafe.Add(a, uint32(c)+200))
	sv = *(*int64)(unsafe.Add(a, uint32(c)+192))
	h = sv
	i = su
	goto b
e8:
	iu = e >> 31
	iv = e ^ iu - iu
	mo = 0
	iw = base.I32_clz(iv)
	m.StepsLeft = b - 1
	Fn10623(m, bp, base.I64_extend_i32_u(iv), mo, iw+81)
	a = m.M
	b = m.StepsLeft
	sm = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if e < 0 {
		goto fc
	}
	mp = mo
fd:
	sn = *(*int64)(unsafe.Add(a, uint32(bp)))
	mq = sm ^ 281474976710656 + base.I64_extend_i32_u(16414-iw)<<48 | mp
	mr = sn
	goto e9
fc:
	mp = int64(-9223372036854775807 - 1)
	goto fd
fa:
	iy = base.I32_clz(ev)
	m.StepsLeft = b - 1
	Fn10623(m, bq, base.I64_extend_i32_u(ev), 0, 112-(iy^31))
	a = m.M
	b = m.StepsLeft
	so = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	sp = *(*int64)(unsafe.Add(a, uint32(bq)))
	ms = so ^ 281474976710656 + base.I64_extend_i32_u(16414-iy)<<48
	mt = sp
	goto fb
d0:
	iz = c + 304
	p0 = m.G0
	br = p0 - 16
	m.G0 = br
	if e != 0 {
		goto fe
	}
	mw = 0
	mx = 0
ff:
	*(*int64)(unsafe.Add(a, uint32(iz))) = mx
	*(*int64)(unsafe.Add(a, uint32(iz)+8)) = mw
	m.G0 = br + 16
	iD = c + 288
	ew = *(*int32)(unsafe.Add(a, uint32(c)+896))
	p1 = m.G0
	bs = p1 - 16
	m.G0 = bs
	if ew != 0 {
		goto fg
	}
	my = 0
	mz = 0
fh:
	*(*int64)(unsafe.Add(a, uint32(iD))) = mz
	*(*int64)(unsafe.Add(a, uint32(iD)+8)) = my
	m.G0 = bs + 16
	sA = *(*int64)(unsafe.Add(a, uint32(c)+304))
	sB = *(*int64)(unsafe.Add(a, uint32(c)+312))
	sC = *(*int64)(unsafe.Add(a, uint32(c)+288))
	sD = *(*int64)(unsafe.Add(a, uint32(c)+296))
	m.StepsLeft = b - 1
	Fn10620(m, c+272, sA, sB, sC, sD)
	a = m.M
	b = m.StepsLeft
	iF = c + 256
	cu = *(*int32)(unsafe.Add(a, uint32((8-Q)<<2)+uint32(_consts[4])))
	p2 = m.G0
	bt = p2 - 16
	m.G0 = bt
	if cu != 0 {
		goto fi
	}
	mC = 0
	mD = 0
fj:
	*(*int64)(unsafe.Add(a, uint32(iF))) = mD
	*(*int64)(unsafe.Add(a, uint32(iF)+8)) = mC
	m.G0 = bt + 16
	sG = *(*int64)(unsafe.Add(a, uint32(c)+272))
	sH = *(*int64)(unsafe.Add(a, uint32(c)+280))
	sI = *(*int64)(unsafe.Add(a, uint32(c)+256))
	sJ = *(*int64)(unsafe.Add(a, uint32(c)+264))
	m.StepsLeft = b - 1
	Fn10616(m, c+240, sG, sH, sI, sJ)
	a = m.M
	b = m.StepsLeft
	sK = *(*int64)(unsafe.Add(a, uint32(c)+248))
	sL = *(*int64)(unsafe.Add(a, uint32(c)+240))
	h = sL
	i = sK
	goto b
fe:
	iA = e >> 31
	iB = e ^ iA - iA
	mu = 0
	iC = base.I32_clz(iB)
	m.StepsLeft = b - 1
	Fn10623(m, br, base.I64_extend_i32_u(iB), mu, iC+81)
	a = m.M
	b = m.StepsLeft
	sw = *(*int64)(unsafe.Add(a, uint32(br)+8))
	if e < 0 {
		goto fk
	}
	mv = mu
fl:
	sx = *(*int64)(unsafe.Add(a, uint32(br)))
	mw = sw ^ 281474976710656 + base.I64_extend_i32_u(16414-iC)<<48 | mv
	mx = sx
	goto ff
fk:
	mv = int64(-9223372036854775807 - 1)
	goto fl
fg:
	iE = base.I32_clz(ew)
	m.StepsLeft = b - 1
	Fn10623(m, bs, base.I64_extend_i32_u(ew), 0, 112-(iE^31))
	a = m.M
	b = m.StepsLeft
	sy = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	sz = *(*int64)(unsafe.Add(a, uint32(bs)))
	my = sy ^ 281474976710656 + base.I64_extend_i32_u(16414-iE)<<48
	mz = sz
	goto fh
fi:
	iG = cu >> 31
	iH = cu ^ iG - iG
	mA = 0
	iI = base.I32_clz(iH)
	m.StepsLeft = b - 1
	Fn10623(m, bt, base.I64_extend_i32_u(iH), mA, iI+81)
	a = m.M
	b = m.StepsLeft
	sE = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	if cu < 0 {
		goto fm
	}
	mB = mA
fn:
	sF = *(*int64)(unsafe.Add(a, uint32(bt)))
	mC = sE ^ 281474976710656 + base.I64_extend_i32_u(16414-iI)<<48 | mB
	mD = sF
	goto fj
fm:
	mB = int64(-9223372036854775807 - 1)
	goto fn
d1:
	iK = base.B2i32(iJ <= 30)
	goto d2
d3:
	iM = e >> 31
	iN = e ^ iM - iM
	mE = 0
	iO = base.I32_clz(iN)
	m.StepsLeft = b - 1
	Fn10623(m, bu, base.I64_extend_i32_u(iN), mE, iO+81)
	a = m.M
	b = m.StepsLeft
	sM = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	if e < 0 {
		goto fo
	}
	mF = mE
fp:
	sN = *(*int64)(unsafe.Add(a, uint32(bu)))
	mG = sM ^ 281474976710656 + base.I64_extend_i32_u(16414-iO)<<48 | mF
	mH = sN
	goto d4
fo:
	mF = int64(-9223372036854775807 - 1)
	goto fp
d5:
	iQ = base.I32_clz(cv)
	m.StepsLeft = b - 1
	Fn10623(m, bv, base.I64_extend_i32_u(cv), 0, 112-(iQ^31))
	a = m.M
	b = m.StepsLeft
	sO = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	sP = *(*int64)(unsafe.Add(a, uint32(bv)))
	mI = sO ^ 281474976710656 + base.I64_extend_i32_u(16414-iQ)<<48
	mJ = sP
	goto d6
d7:
	iS = cw >> 31
	iT = cw ^ iS - iS
	mK = 0
	iU = base.I32_clz(iT)
	m.StepsLeft = b - 1
	Fn10623(m, bw, base.I64_extend_i32_u(iT), mK, iU+81)
	a = m.M
	b = m.StepsLeft
	sU = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	if cw < 0 {
		goto fq
	}
	mL = mK
fr:
	sV = *(*int64)(unsafe.Add(a, uint32(bw)))
	mM = sU ^ 281474976710656 + base.I64_extend_i32_u(16414-iU)<<48 | mL
	mN = sV
	goto d8
fq:
	mL = int64(-9223372036854775807 - 1)
	goto fr
eJ:
	i5 = aC
	i6 = 0
	i7 = Q
	goto eS
eK:
	ez = ey + 9
	goto eL
eM:
	iY = 0
	eE = iY
	eF = iY
	eG = Q
	goto ah
eO:
	cA = (cz + 1) & 2047
	goto eP
eQ:
	cB = eC - 9
	goto eR
fs:
	g = cC
	jl = aD
	jm = bx
	jn = eH
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = c + 896
	bz = 2047
	aF = 2
	jo = 1
	jp = (g-jo)&bz<<(uint(aF)%32) + by
	eK = (g + jo) & bz
	t = jl
	H = jm
	ah = jn
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = t & 2047
	if g != jq {
		goto fu
	}
	if H == 36 {
		jH = t
		jI = ah
		goto aj
	}
g:
	if 45 < H {
		goto fv
	}
	ai = 1
fw:
	if g != t {
		goto fx
	}
	jD = base.B2i32(H == 36)
	cH = ai + ah
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(g) < 2048) == 0 {
		goto fz
	}
	if H == 36 {
		goto fA
	}
h:
	cH = ai + cH
	goto fy
ak:
	goto fs
eV:
	if bx != 36 {
		goto ak
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c+896+aD<<2)))
	if 10384592 < uint32(p8) {
		goto ak
	}
	goto eW
eY:
	fy = c9
	cD = 0
	goto eZ
e0:
	jd = aE
	goto e1
e2:
	je = G
	goto e3
e4:
	jf = G
	goto e5
e6:
	jh = c + 896
	ji = 2
	jj = jh + (G+2046)&2047<<(uint(ji)%32)
	p9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	qa = *(*int32)(unsafe.Add(a, uint32(eI<<(uint(ji)%32)+jh)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = p9 | qa
	jk = eI
	goto e7
o:
	jL = c + 880
	qf = m.G0
	bC = qf - 16
	m.G0 = bC
	if aH != 0 {
		goto fB
	}
	mQ = 0
	mR = 0
fC:
	*(*int64)(unsafe.Add(a, uint32(jL))) = mR
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = mQ
	m.G0 = bC + 16
	s5 = *(*int64)(unsafe.Add(a, uint32(c)+888))
	s6 = *(*int64)(unsafe.Add(a, uint32(c)+880))
	jN = (u + 1) & 2047
	if bB == jN {
		goto fD
	}
	eQ = bB
fE:
	jQ = c + 864
	eR = *(*int32)(unsafe.Add(a, uint32(c+896+jN<<2)))
	qg = m.G0
	bD = qg - 16
	m.G0 = bD
	if eR != 0 {
		goto fF
	}
	mS = 0
	mT = 0
fG:
	*(*int64)(unsafe.Add(a, uint32(jQ))) = mT
	*(*int64)(unsafe.Add(a, uint32(jQ)+8)) = mS
	m.G0 = bD + 16
	m.StepsLeft = b - 1
	Fn10620(m, c+848, s6, s5, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	s9 = *(*int64)(unsafe.Add(a, uint32(c)+848))
	ta = *(*int64)(unsafe.Add(a, uint32(c)+856))
	tb = *(*int64)(unsafe.Add(a, uint32(c)+864))
	tc = *(*int64)(unsafe.Add(a, uint32(c)+872))
	m.StepsLeft = b - 1
	Fn10612(m, c+832, s9, ta, tb, tc)
	a = m.M
	b = m.StepsLeft
	td = *(*int64)(unsafe.Add(a, uint32(c)+840))
	te = *(*int64)(unsafe.Add(a, uint32(c)+832))
	jS = (u + 2) & 2047
	if eQ == jS {
		goto fH
	}
	eS = eQ
fI:
	jU = c + 816
	eT = *(*int32)(unsafe.Add(a, uint32(c+896+jS<<2)))
	qh = m.G0
	bE = qh - 16
	m.G0 = bE
	if eT != 0 {
		goto fJ
	}
	mU = 0
	mV = 0
fK:
	*(*int64)(unsafe.Add(a, uint32(jU))) = mV
	*(*int64)(unsafe.Add(a, uint32(jU)+8)) = mU
	m.G0 = bE + 16
	m.StepsLeft = b - 1
	Fn10620(m, c+800, te, td, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	th = *(*int64)(unsafe.Add(a, uint32(c)+800))
	ti = *(*int64)(unsafe.Add(a, uint32(c)+808))
	tj = *(*int64)(unsafe.Add(a, uint32(c)+816))
	tk = *(*int64)(unsafe.Add(a, uint32(c)+824))
	m.StepsLeft = b - 1
	Fn10612(m, c+784, th, ti, tj, tk)
	a = m.M
	b = m.StepsLeft
	tl = *(*int64)(unsafe.Add(a, uint32(c)+792))
	tm = *(*int64)(unsafe.Add(a, uint32(c)+784))
	jW = (u + 3) & 2047
	if eS == jW {
		goto fL
	}
	cI = eS
fM:
	jY = c + 768
	eU = *(*int32)(unsafe.Add(a, uint32(c+896+jW<<2)))
	qi = m.G0
	bF = qi - 16
	m.G0 = bF
	if eU != 0 {
		goto fN
	}
	mW = 0
	mX = 0
fO:
	*(*int64)(unsafe.Add(a, uint32(jY))) = mX
	*(*int64)(unsafe.Add(a, uint32(jY)+8)) = mW
	m.G0 = bF + 16
	fz = 0
	m.StepsLeft = b - 1
	Fn10620(m, c+752, tm, tl, fz, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	tp = *(*int64)(unsafe.Add(a, uint32(c)+752))
	tq = *(*int64)(unsafe.Add(a, uint32(c)+760))
	tr = *(*int64)(unsafe.Add(a, uint32(c)+768))
	ts = *(*int64)(unsafe.Add(a, uint32(c)+776))
	m.StepsLeft = b - 1
	Fn10612(m, c+736, tp, tq, tr, ts)
	a = m.M
	b = m.StepsLeft
	j0 = c + 720
	qj = m.G0
	bG = qj - 16
	m.G0 = bG
	if e != 0 {
		goto fP
	}
	m0 = fz
	m1 = 0
fQ:
	*(*int64)(unsafe.Add(a, uint32(j0))) = m1
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = m0
	m.G0 = bG + 16
	tv = *(*int64)(unsafe.Add(a, uint32(c)+736))
	tw = *(*int64)(unsafe.Add(a, uint32(c)+744))
	tx = *(*int64)(unsafe.Add(a, uint32(c)+720))
	ty = *(*int64)(unsafe.Add(a, uint32(c)+728))
	m.StepsLeft = b - 1
	Fn10620(m, c+704, tv, tw, tx, ty)
	a = m.M
	b = m.StepsLeft
	da = *(*int64)(unsafe.Add(a, uint32(c)+712))
	fA = *(*int64)(unsafe.Add(a, uint32(c)+704))
	j4 = aI + 113
	bH = j4 - O
	j5 = 0
	if j5 < bH {
		goto fR
	}
	j6 = j5
fS:
	qk = base.B2i32(bH < B)
	if bH < B {
		goto fT
	}
	R = B
fU:
	if 112 < uint32(R) {
		goto fV
	}
	j7 = c + 688
	fV = float64(1)
	y = 225 - R
	if 1024 <= y {
		goto fW
	}
	if -1023 < y {
		b9 = fV
		bI = y
		goto p
	}
	nC = base.F64_mul(fV, float64(2.004168360008973e-292))
	if 4294965304 < uint32(y) {
		goto fX
	}
	ka = -2960
	if uint32(y) <= uint32(ka) {
		goto fY
	}
	kb = y
fZ:
	b9 = base.F64_mul(nC, float64(2.004168360008973e-292))
	bI = kb + 1938
p:
	m2 = 0
	ql = m.G0
	bJ = ql - 16
	m.G0 = bJ
	fB = base.I64_reinterpret_f64(base.F64_mul(b9, base.F64_reinterpret_i64(base.I64_extend_i32_u(bI+1023)<<52)))
	ao = fB & 4503599627370495
	fC = int64(uint64(fB)>>52) & 2047
	if base.B2i32(fC == m2) == 0 {
		goto f0
	}
	if ao == 0 {
		goto f1
	}
	kc = base.I32_wrap_i64(base.I64_clz(ao))
	m.StepsLeft = b - 1
	Fn10623(m, bJ, ao, 0, kc+49)
	a = m.M
	b = m.StepsLeft
	tz = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	tA = *(*int64)(unsafe.Add(a, uint32(bJ)))
	db = base.I64_extend_i32_u(15372 - kc)
	dc = tz ^ 281474976710656
	dd = tA
H:
	*(*int64)(unsafe.Add(a, uint32(j7))) = dd
	*(*int64)(unsafe.Add(a, uint32(j7)+8)) = fB&int64(-9223372036854775807-1) | db<<48 | dc
	m.G0 = bJ + 16
	kd = c + 672
	fW = float64(1)
	z = 113 - R
	if 1024 <= z {
		goto f2
	}
	if -1023 < z {
		ca = fW
		bK = z
		goto q
	}
	nE = base.F64_mul(fW, float64(2.004168360008973e-292))
	if 4294965304 < uint32(z) {
		goto f3
	}
	kg = -2960
	if uint32(z) <= uint32(kg) {
		goto f4
	}
	kh = z
f5:
	ca = base.F64_mul(nE, float64(2.004168360008973e-292))
	bK = kh + 1938
q:
	m4 = 0
	qm = m.G0
	bL = qm - 16
	m.G0 = bL
	fD = base.I64_reinterpret_f64(base.F64_mul(ca, base.F64_reinterpret_i64(base.I64_extend_i32_u(bK+1023)<<52)))
	ap = fD & 4503599627370495
	fE = int64(uint64(fD)>>52) & 2047
	if base.B2i32(fE == m4) == 0 {
		goto f6
	}
	if ap == 0 {
		goto f7
	}
	ki = base.I32_wrap_i64(base.I64_clz(ap))
	m.StepsLeft = b - 1
	Fn10623(m, bL, ap, 0, ki+49)
	a = m.M
	b = m.StepsLeft
	tB = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	tC = *(*int64)(unsafe.Add(a, uint32(bL)))
	de = base.I64_extend_i32_u(15372 - ki)
	df = tB ^ 281474976710656
	dg = tC
I:
	*(*int64)(unsafe.Add(a, uint32(kd))) = dg
	*(*int64)(unsafe.Add(a, uint32(kd)+8)) = fD&int64(-9223372036854775807-1) | de<<48 | df
	m.G0 = bL + 16
	tD = *(*int64)(unsafe.Add(a, uint32(c)+672))
	tE = *(*int64)(unsafe.Add(a, uint32(c)+680))
	m.StepsLeft = b - 1
	Fn10519(m, c+656, fA, da, tD, tE)
	a = m.M
	b = m.StepsLeft
	kj = c + 640
	m6 = *(*int64)(unsafe.Add(a, uint32(c)+656))
	m7 = *(*int64)(unsafe.Add(a, uint32(c)+664))
	qn = m.G0
	kk = 16
	bM = qn - kk
	m.G0 = bM
	m.StepsLeft = b - 1
	Fn10612(m, bM, fA, da, m6, m7^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	tF = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	tG = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(kj))) = tG
	*(*int64)(unsafe.Add(a, uint32(kj)+8)) = tF
	m.G0 = bM + kk
	m8 = *(*int64)(unsafe.Add(a, uint32(c)+688))
	tH = *(*int64)(unsafe.Add(a, uint32(c)+696))
	m9 = tH&9223372036854775807 | da&int64(-9223372036854775807-1)
	tI = *(*int64)(unsafe.Add(a, uint32(c)+640))
	tJ = *(*int64)(unsafe.Add(a, uint32(c)+648))
	m.StepsLeft = b - 1
	Fn10612(m, c+624, m8, m9, tI, tJ)
	a = m.M
	b = m.StepsLeft
	tK = *(*int64)(unsafe.Add(a, uint32(c)+632))
	tL = *(*int64)(unsafe.Add(a, uint32(c)+624))
	aq = m6
	ar = m7
	na = tK
	nb = tL
	nc = m9
	nd = m8
f8:
	kl = (u + 4) & 2047
	if cI != kl {
		goto f9
	}
	Y = aq
	E = ar
ga:
	m.StepsLeft = b - 1
	Fn10612(m, c+448, nb, na, Y, E)
	a = m.M
	b = m.StepsLeft
	ky = c + 432
	uc = *(*int64)(unsafe.Add(a, uint32(c)+448))
	ud = *(*int64)(unsafe.Add(a, uint32(c)+456))
	qt = m.G0
	kz = 16
	bR = qt - kz
	m.G0 = bR
	m.StepsLeft = b - 1
	Fn10612(m, bR, uc, ud, nd, nc^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	ue = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	uf = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(ky))) = uf
	*(*int64)(unsafe.Add(a, uint32(ky)+8)) = ue
	m.G0 = bR + kz
	dt = *(*int64)(unsafe.Add(a, uint32(c)+440))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+432))
	if j4&2147483647 <= a9-2 {
		p = aI
		b4 = dt
		b5 = Z
		goto al
	}
	o = 0
	m.StepsLeft = b - 1
	Fn10620(m, c+416, Z, dt, o, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	fO = E & 9223372036854775807
	ns = 9223090561878065152
	if fO == ns {
		goto gb
	}
	kA = base.B2i32(uint64(ns) < uint64(fO))
gc:
	if kA != 0 {
		kD = 1
		goto gd
	}
	if Y|o|(fO|0) == 0 {
		goto ge
	}
	if 0 <= E&o {
		goto gf
	}
	if E == o {
		goto gg
	}
	kC = base.B2i32(o < E)
gh:
	if kC != 0 {
		goto gi
	}
	kD = base.B2i32(Y^o|(E^o) != 0)
gd:
	bS = kD
r:
	nt = 9223372036854775807
	aa = dt & nt
	aw = 4643211215818981376
	eW = -1
	fP = aa & nt
	nu = 9223090561878065152
	if fP == nu {
		goto gj
	}
	kE = base.B2i32(uint64(nu) < uint64(fP))
gk:
	if kE != 0 {
		cJ = eW
		goto J
	}
	if Z|(fP|4643211215818981376) == 0 {
		goto gl
	}
	if 0 <= aa&aw {
		goto gm
	}
	if aa == aw {
		goto gn
	}
	kF = base.B2i32(aw < aa)
gp:
	if kF != 0 {
		cJ = eW
		goto J
	}
	cJ = base.B2i32(Z|(aa^aw) != 0)
J:
	aK = cJ
am:
	ug = *(*int64)(unsafe.Add(a, uint32(c)+424))
	qu = base.B2i32(0 <= aK)
	if 0 <= aK {
		goto gq
	}
	fQ = dt
gr:
	uh = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if 0 <= aK {
		goto gs
	}
	fR = Z
gt:
	eX = 0
	eY = qu + aI
	if base.B2i32(qk&(base.B2i32(R != bH)|base.B2i32(aK < eX))&base.B2i32(bS != eX) == eX)&base.B2i32(eY+110 <= a9) != 0 {
		p = eY
		b4 = fQ
		b5 = fR
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	p = eY
	b4 = fQ
	b5 = fR
al:
	kG = c + 400
	qv = m.G0
	k = qv - 80
	m.G0 = k
	if 16384 <= p {
		goto gu
	}
	if -16383 < p {
		b6 = b5
		b7 = b4
		bT = p
		goto s
	}
	m.StepsLeft = b - 1
	Fn10620(m, k - -64, b5, b4, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	nx = *(*int64)(unsafe.Add(a, uint32(k)+72))
	ny = *(*int64)(unsafe.Add(a, uint32(k)+64))
	if 4294934644 < uint32(p) {
		goto gv
	}
	m.StepsLeft = b - 1
	Fn10620(m, k+48, ny, nx, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	kJ = -48920
	if uint32(p) <= uint32(kJ) {
		goto gw
	}
	kK = p
gx:
	uk = *(*int64)(unsafe.Add(a, uint32(k)+56))
	ul = *(*int64)(unsafe.Add(a, uint32(k)+48))
	b6 = ul
	b7 = uk
	bT = kK + 32538
s:
	m.StepsLeft = b - 1
	Fn10620(m, k, b6, b7, 0, base.I64_extend_i32_u(bT+16383)<<48)
	a = m.M
	b = m.StepsLeft
	um = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(kG)+8)) = um
	un = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(kG))) = un
	m.G0 = k + 80
	uo = *(*int64)(unsafe.Add(a, uint32(c)+408))
	up = *(*int64)(unsafe.Add(a, uint32(c)+400))
	h = up
	i = uo
	goto b
aj:
	jJ = (g + 1) & 2047
	jK = 2
	*(*int32)(unsafe.Add(a, uint32(jJ<<(uint(jK)%32)+c+892))) = 0
	qe = *(*int32)(unsafe.Add(a, uint32(c+896+g<<(uint(jK)%32))))
	aH = qe
	bB = jJ
	u = jH
	aI = jI
	goto o
fu:
	cE = c + 896
	eL = *(*int32)(unsafe.Add(a, uint32(cE+jq<<2)))
	if uint32(eL) < 10384593 {
		goto c
	}
	if eL != 10384593 {
		goto g
	}
	jr = (t + 1) & 2047
	if jr == g {
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(jr<<2+cE)))
	if uint32(js) < 717069655 {
		goto c
	}
	if js != 717069655 {
		goto g
	}
	jt = (t + 2) & 2047
	if jt == g {
		goto c
	}
	ju = *(*int32)(unsafe.Add(a, uint32(jt<<2+cE)))
	if uint32(ju) < 257060992 {
		goto c
	}
	if ju != 257060992 {
		goto g
	}
	jv = (t + 3) & 2047
	if jv == g {
		goto c
	}
	qb = *(*int32)(unsafe.Add(a, uint32(jv<<2+cE)))
	if base.B2i32(H != 36)|base.B2i32(658440191 < uint32(qb)) != 0 {
		goto g
	}
	aH = 10384593
	bB = g
	u = t
	aI = ah
	goto o
c:
	if H != 36 {
		goto g
	}
	aH = eL
	bB = g
	u = t
	aI = ah
	goto o
fv:
	ai = 9
	goto fw
gy:
	if eK != aG {
		goto gz
	}
	qc = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = qc | 1
	t = aG
	H = bA
	ah = eM
	goto ai
fx:
	eM = ai + ah
	jw = -1
	cF = t
	jx = 0
	cG = t
	eN = H
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = c + 896 + cF<<2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = jx + int32(uint32(jz)>>(uint(ai)%32))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA
	jB = base.B2i32(jA == 0) & base.B2i32(cF == cG)
	if jB != 0 {
		goto gB
	}
	aG = cG
gC:
	if jB != 0 {
		goto gD
	}
	bA = eN
gE:
	eO = jz & int32(int64(jw<<(uint(ai)%32))^int64(jw)) * int32(base.Ui32(int32(1000000000))>>(uint(ai)%32))
	jC = (cF + 1) & 2047
	if jC != g {
		cF = jC
		jx = eO
		cG = aG
		eN = bA
		goto gA
	}
	if eO != 0 {
		goto gy
	}
	t = aG
	H = bA
	ah = eM
	goto ai
gB:
	aG = (cG + 1) & 2047
	goto gC
gD:
	bA = eN - 9
	goto gE
gz:
	*(*int32)(unsafe.Add(a, uint32(c+896+g<<2))) = eO
	g = eK
	jl = aG
	jm = bA
	jn = eM
	goto ft
fA:
	jH = g
	jI = cH
	goto aj
fz:
	eP = *(*int32)(unsafe.Add(a, uint32(by+g&bz<<(uint(aF)%32))))
	if uint32(eP) < 10384593 {
		goto K
	}
	if eP != 10384593 {
		goto h
	}
	jE = *(*int32)(unsafe.Add(a, uint32(eK<<(uint(aF)%32)+by)))
	if uint32(jE) < 717069655 {
		goto K
	}
	if jE != 717069655 {
		goto h
	}
	jF = *(*int32)(unsafe.Add(a, uint32((g+aF)&bz<<(uint(aF)%32)+by)))
	if uint32(jF) < 257060992 {
		goto K
	}
	if jF != 257060992 {
		goto h
	}
	qd = *(*int32)(unsafe.Add(a, uint32((g+3)&bz<<(uint(aF)%32)+by)))
	if base.B2i32(jD == 0)|base.B2i32(658440191 < uint32(qd)) != 0 {
		goto h
	}
	jG = 10384593
gF:
	aH = jG
	bB = g
	u = g
	aI = cH
	goto o
K:
	if jD == 0 {
		goto h
	}
	jG = eP
	goto gF
fB:
	jM = base.I32_clz(aH)
	m.StepsLeft = b - 1
	Fn10623(m, bC, base.I64_extend_i32_u(aH), 0, 112-(jM^31))
	a = m.M
	b = m.StepsLeft
	s3 = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	s4 = *(*int64)(unsafe.Add(a, uint32(bC)))
	mQ = s3 ^ 281474976710656 + base.I64_extend_i32_u(16414-jM)<<48
	mR = s4
	goto fC
fD:
	jO = 2
	jP = (u + jO) & 2047
	*(*int32)(unsafe.Add(a, uint32(jP<<(uint(jO)%32)+c+892))) = 0
	eQ = jP
	goto fE
fF:
	jR = base.I32_clz(eR)
	m.StepsLeft = b - 1
	Fn10623(m, bD, base.I64_extend_i32_u(eR), 0, 112-(jR^31))
	a = m.M
	b = m.StepsLeft
	s7 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	s8 = *(*int64)(unsafe.Add(a, uint32(bD)))
	mS = s7 ^ 281474976710656 + base.I64_extend_i32_u(16414-jR)<<48
	mT = s8
	goto fG
fH:
	jT = (u + 3) & 2047
	*(*int32)(unsafe.Add(a, uint32(jT<<2+c+892))) = 0
	eS = jT
	goto fI
fJ:
	jV = base.I32_clz(eT)
	m.StepsLeft = b - 1
	Fn10623(m, bE, base.I64_extend_i32_u(eT), 0, 112-(jV^31))
	a = m.M
	b = m.StepsLeft
	tf = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	tg = *(*int64)(unsafe.Add(a, uint32(bE)))
	mU = tf ^ 281474976710656 + base.I64_extend_i32_u(16414-jV)<<48
	mV = tg
	goto fK
fL:
	jX = (u + 4) & 2047
	*(*int32)(unsafe.Add(a, uint32(jX<<2+c+892))) = 0
	cI = jX
	goto fM
fN:
	jZ = base.I32_clz(eU)
	m.StepsLeft = b - 1
	Fn10623(m, bF, base.I64_extend_i32_u(eU), 0, 112-(jZ^31))
	a = m.M
	b = m.StepsLeft
	tn = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	to = *(*int64)(unsafe.Add(a, uint32(bF)))
	mW = tn ^ 281474976710656 + base.I64_extend_i32_u(16414-jZ)<<48
	mX = to
	goto fO
fP:
	j1 = e >> 31
	j2 = e ^ j1 - j1
	mY = 0
	j3 = base.I32_clz(j2)
	m.StepsLeft = b - 1
	Fn10623(m, bG, base.I64_extend_i32_u(j2), mY, j3+81)
	a = m.M
	b = m.StepsLeft
	tt = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	if e < 0 {
		goto gG
	}
	mZ = mY
gH:
	tu = *(*int64)(unsafe.Add(a, uint32(bG)))
	m0 = tt ^ 281474976710656 + base.I64_extend_i32_u(16414-j3)<<48 | mZ
	m1 = tu
	goto fQ
gG:
	mZ = int64(-9223372036854775807 - 1)
	goto gH
fR:
	j6 = bH
	goto fS
fT:
	R = j6
	goto fU
fV:
	aq = fz
	ar = 0
	na = da
	nb = fA
	nc = f
	nd = f
	goto f8
fW:
	nB = base.F64_mul(fV, float64(8.98846567431158e+307))
	if uint32(y) < 2047 {
		goto gI
	}
	j8 = 3069
	if uint32(j8) <= uint32(y) {
		goto gJ
	}
	j9 = y
gK:
	b9 = base.F64_mul(nB, float64(8.98846567431158e+307))
	bI = j9 - 2046
	goto p
gI:
	b9 = nB
	bI = y - 1023
	goto p
gJ:
	j9 = j8
	goto gK
fX:
	b9 = nC
	bI = y + 969
	goto p
fY:
	kb = ka
	goto fZ
f0:
	if fC == 2047 {
		db = 32767
		dc = int64(uint64(ao) >> 4)
		dd = ao << 60
		goto H
	}
	db = fC + 15360
	dc = int64(uint64(ao) >> 4)
	dd = ao << 60
	goto H
f1:
	m3 = 0
	db = m3
	dc = m2
	dd = m3
	goto H
f2:
	nD = base.F64_mul(fW, float64(8.98846567431158e+307))
	if uint32(z) < 2047 {
		goto gL
	}
	ke = 3069
	if uint32(ke) <= uint32(z) {
		goto gM
	}
	kf = z
gN:
	ca = base.F64_mul(nD, float64(8.98846567431158e+307))
	bK = kf - 2046
	goto q
gL:
	ca = nD
	bK = z - 1023
	goto q
gM:
	kf = ke
	goto gN
f3:
	ca = nE
	bK = z + 969
	goto q
f4:
	kh = kg
	goto f5
f6:
	if fE == 2047 {
		de = 32767
		df = int64(uint64(ap) >> 4)
		dg = ap << 60
		goto I
	}
	de = fE + 15360
	df = int64(uint64(ap) >> 4)
	dg = ap << 60
	goto I
f7:
	m5 = 0
	de = m5
	df = m4
	dg = m5
	goto I
f9:
	eV = *(*int32)(unsafe.Add(a, uint32(c+896+kl<<2)))
	if uint32(eV) <= 499999999 {
		goto gO
	}
	if eV != 500000000 {
		goto gP
	}
	nF = base.F64_convert_i32_s(e)
	if cI == (u+5)&2047 {
		goto gQ
	}
	ks = c + 576
	nk = 0
	qr = m.G0
	bQ = qr - 16
	m.G0 = bQ
	fL = base.I64_reinterpret_f64(base.F64_mul(nF, float64(0.75)))
	av = fL & 4503599627370495
	fM = int64(uint64(fL)>>52) & 2047
	if base.B2i32(fM == nk) == 0 {
		goto gR
	}
	if av == 0 {
		goto gS
	}
	kt = base.I32_wrap_i64(base.I64_clz(av))
	m.StepsLeft = b - 1
	Fn10623(m, bQ, av, 0, kt+49)
	a = m.M
	b = m.StepsLeft
	t4 = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	t5 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	dq = base.I64_extend_i32_u(15372 - kt)
	dr = t4 ^ 281474976710656
	ds = t5
L:
	*(*int64)(unsafe.Add(a, uint32(ks))) = ds
	*(*int64)(unsafe.Add(a, uint32(ks)+8)) = fL&int64(-9223372036854775807-1) | dq<<48 | dr
	m.G0 = bQ + 16
	t6 = *(*int64)(unsafe.Add(a, uint32(c)+576))
	t7 = *(*int64)(unsafe.Add(a, uint32(c)+584))
	m.StepsLeft = b - 1
	Fn10612(m, c+560, aq, ar, t6, t7)
	a = m.M
	b = m.StepsLeft
	t8 = *(*int64)(unsafe.Add(a, uint32(c)+568))
	t9 = *(*int64)(unsafe.Add(a, uint32(c)+560))
	V = t9
	W = t8
t:
	l = 0
	nm = 4611404543450677248
	m.StepsLeft = b - 1
	Fn10519(m, c+480, V, W, l, nm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10612(m, c+464, V, W, l, nm)
	a = m.M
	b = m.StepsLeft
	ua = *(*int64)(unsafe.Add(a, uint32(c)+472))
	aN = *(*int64)(unsafe.Add(a, uint32(c)+480))
	X = *(*int64)(unsafe.Add(a, uint32(c)+488))
	fN = X & 9223372036854775807
	nn = 9223090561878065152
	if fN == nn {
		goto gT
	}
	ku = base.B2i32(uint64(nn) < uint64(fN))
gU:
	if ku != 0 {
		kx = 1
		goto gV
	}
	if aN|l|(fN|0) == 0 {
		goto gW
	}
	if 0 <= X&l {
		goto gX
	}
	if X == l {
		goto gY
	}
	kw = base.B2i32(l < X)
gZ:
	if kw != 0 {
		goto g0
	}
	kx = base.B2i32(aN^l|(X^l) != 0)
gV:
	aJ = kx
u:
	if aJ != 0 {
		goto g1
	}
	no = ua
g2:
	qs = base.B2i32(111 < uint32(R))
	if 111 < uint32(R) {
		goto g3
	}
	np = no
g4:
	ub = *(*int64)(unsafe.Add(a, uint32(c)+464))
	if aJ != 0 {
		goto g5
	}
	nq = ub
g6:
	if 111 < uint32(R) {
		goto g7
	}
	nr = nq
g8:
	Y = nr
	E = np
	goto ga
gO:
	if base.B2i32(eV == 0)&base.B2i32((u+5)&2047 == cI) != 0 {
		V = aq
		W = ar
		goto t
	}
	km = c + 512
	ne = 0
	qo = m.G0
	bN = qo - 16
	m.G0 = bN
	fF = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(e), float64(0.25)))
	as = fF & 4503599627370495
	fG = int64(uint64(fF)>>52) & 2047
	if base.B2i32(fG == ne) == 0 {
		goto g9
	}
	if as == 0 {
		goto ha
	}
	kn = base.I32_wrap_i64(base.I64_clz(as))
	m.StepsLeft = b - 1
	Fn10623(m, bN, as, 0, kn+49)
	a = m.M
	b = m.StepsLeft
	tM = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	tN = *(*int64)(unsafe.Add(a, uint32(bN)))
	dh = base.I64_extend_i32_u(15372 - kn)
	di = tM ^ 281474976710656
	dj = tN
M:
	*(*int64)(unsafe.Add(a, uint32(km))) = dj
	*(*int64)(unsafe.Add(a, uint32(km)+8)) = fF&int64(-9223372036854775807-1) | dh<<48 | di
	m.G0 = bN + 16
	tO = *(*int64)(unsafe.Add(a, uint32(c)+512))
	tP = *(*int64)(unsafe.Add(a, uint32(c)+520))
	m.StepsLeft = b - 1
	Fn10612(m, c+496, aq, ar, tO, tP)
	a = m.M
	b = m.StepsLeft
	tQ = *(*int64)(unsafe.Add(a, uint32(c)+504))
	tR = *(*int64)(unsafe.Add(a, uint32(c)+496))
	V = tR
	W = tQ
	goto t
g9:
	if fG == 2047 {
		dh = 32767
		di = int64(uint64(as) >> 4)
		dj = as << 60
		goto M
	}
	dh = fG + 15360
	di = int64(uint64(as) >> 4)
	dj = as << 60
	goto M
ha:
	nf = 0
	dh = nf
	di = ne
	dj = nf
	goto M
gP:
	ko = c + 608
	ng = 0
	qp = m.G0
	bO = qp - 16
	m.G0 = bO
	fH = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(e), float64(0.75)))
	at = fH & 4503599627370495
	fI = int64(uint64(fH)>>52) & 2047
	if base.B2i32(fI == ng) == 0 {
		goto hb
	}
	if at == 0 {
		goto hc
	}
	kp = base.I32_wrap_i64(base.I64_clz(at))
	m.StepsLeft = b - 1
	Fn10623(m, bO, at, 0, kp+49)
	a = m.M
	b = m.StepsLeft
	tS = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	tT = *(*int64)(unsafe.Add(a, uint32(bO)))
	dk = base.I64_extend_i32_u(15372 - kp)
	dl = tS ^ 281474976710656
	dm = tT
N:
	*(*int64)(unsafe.Add(a, uint32(ko))) = dm
	*(*int64)(unsafe.Add(a, uint32(ko)+8)) = fH&int64(-9223372036854775807-1) | dk<<48 | dl
	m.G0 = bO + 16
	tU = *(*int64)(unsafe.Add(a, uint32(c)+608))
	tV = *(*int64)(unsafe.Add(a, uint32(c)+616))
	m.StepsLeft = b - 1
	Fn10612(m, c+592, aq, ar, tU, tV)
	a = m.M
	b = m.StepsLeft
	tW = *(*int64)(unsafe.Add(a, uint32(c)+600))
	tX = *(*int64)(unsafe.Add(a, uint32(c)+592))
	V = tX
	W = tW
	goto t
hb:
	if fI == 2047 {
		dk = 32767
		dl = int64(uint64(at) >> 4)
		dm = at << 60
		goto N
	}
	dk = fI + 15360
	dl = int64(uint64(at) >> 4)
	dm = at << 60
	goto N
hc:
	nh = 0
	dk = nh
	dl = ng
	dm = nh
	goto N
gQ:
	kq = c + 544
	ni = 0
	qq = m.G0
	bP = qq - 16
	m.G0 = bP
	fJ = base.I64_reinterpret_f64(base.F64_mul(nF, float64(0.5)))
	au = fJ & 4503599627370495
	fK = int64(uint64(fJ)>>52) & 2047
	if base.B2i32(fK == ni) == 0 {
		goto hd
	}
	if au == 0 {
		goto he
	}
	kr = base.I32_wrap_i64(base.I64_clz(au))
	m.StepsLeft = b - 1
	Fn10623(m, bP, au, 0, kr+49)
	a = m.M
	b = m.StepsLeft
	tY = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	tZ = *(*int64)(unsafe.Add(a, uint32(bP)))
	dn = base.I64_extend_i32_u(15372 - kr)
	do = tY ^ 281474976710656
	dp = tZ
O:
	*(*int64)(unsafe.Add(a, uint32(kq))) = dp
	*(*int64)(unsafe.Add(a, uint32(kq)+8)) = fJ&int64(-9223372036854775807-1) | dn<<48 | do
	m.G0 = bP + 16
	t0 = *(*int64)(unsafe.Add(a, uint32(c)+544))
	t1 = *(*int64)(unsafe.Add(a, uint32(c)+552))
	m.StepsLeft = b - 1
	Fn10612(m, c+528, aq, ar, t0, t1)
	a = m.M
	b = m.StepsLeft
	t2 = *(*int64)(unsafe.Add(a, uint32(c)+536))
	t3 = *(*int64)(unsafe.Add(a, uint32(c)+528))
	V = t3
	W = t2
	goto t
hd:
	if fK == 2047 {
		dn = 32767
		do = int64(uint64(au) >> 4)
		dp = au << 60
		goto O
	}
	dn = fK + 15360
	do = int64(uint64(au) >> 4)
	dp = au << 60
	goto O
he:
	nj = 0
	dn = nj
	do = ni
	dp = nj
	goto O
gR:
	if fM == 2047 {
		dq = 32767
		dr = int64(uint64(av) >> 4)
		ds = av << 60
		goto L
	}
	dq = fM + 15360
	dr = int64(uint64(av) >> 4)
	ds = av << 60
	goto L
gS:
	nl = 0
	dq = nl
	dr = nk
	ds = nl
	goto L
gT:
	ku = base.B2i32(aN != l)
	goto gU
gW:
	aJ = 0
	goto u
gX:
	if X == l {
		goto hf
	}
	kv = base.B2i32(X < l)
hg:
	if kv != 0 {
		goto hh
	}
	aJ = base.B2i32(aN^l|(X^l) != 0)
	goto u
hf:
	kv = base.B2i32(uint64(aN) < uint64(l))
	goto hg
hh:
	aJ = -1
	goto u
gY:
	kw = base.B2i32(uint64(l) < uint64(aN))
	goto gZ
g0:
	aJ = -1
	goto u
g1:
	no = W
	goto g2
g3:
	np = W
	goto g4
g5:
	nq = V
	goto g6
g7:
	nr = V
	goto g8
gb:
	kA = base.B2i32(Y != o)
	goto gc
ge:
	bS = 0
	goto r
gf:
	if E == o {
		goto hi
	}
	kB = base.B2i32(E < o)
hj:
	if kB != 0 {
		goto hk
	}
	bS = base.B2i32(Y^o|(E^o) != 0)
	goto r
hi:
	kB = base.B2i32(uint64(Y) < uint64(o))
	goto hj
hk:
	bS = -1
	goto r
gg:
	kC = base.B2i32(uint64(o) < uint64(Y))
	goto gh
gi:
	bS = -1
	goto r
gj:
	kE = base.B2i32(Z != 0)
	goto gk
gl:
	aK = 0
	goto am
gm:
	if base.B2i32(aa != aw)&base.B2i32(aa < aw) != 0 {
		cJ = eW
		goto J
	}
	aK = base.B2i32(Z|(aa^aw) != 0)
	goto am
gn:
	kF = base.B2i32(Z != 0)
	goto gp
gq:
	fQ = ug
	goto gr
gs:
	fR = uh
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn10620(m, k+32, b5, b4, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	nv = *(*int64)(unsafe.Add(a, uint32(k)+40))
	nw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if uint32(p) < 32767 {
		goto hl
	}
	m.StepsLeft = b - 1
	Fn10620(m, k+16, nw, nv, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	kH = 49149
	if uint32(kH) <= uint32(p) {
		goto hm
	}
	kI = p
hn:
	ui = *(*int64)(unsafe.Add(a, uint32(k)+24))
	uj = *(*int64)(unsafe.Add(a, uint32(k)+16))
	b6 = uj
	b7 = ui
	bT = kI - 32766
	goto s
hl:
	b6 = nw
	b7 = nv
	bT = p - 16383
	goto s
hm:
	kI = kH
	goto hn
gv:
	b6 = ny
	b7 = nx
	bT = p + 16269
	goto s
gw:
	kK = kJ
	goto gx
aE:
	kM = kL
	goto aF
}
func Fn2835(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bx, f0, D, cZ, c0, f1, b2, f2, f3, c1, c2, f4, by, b3, f5, c3 int32
	var c4, f6, f7, c5, c6, c7, c8, c9, da, db, f8, f9, J, ga, dc, dd int32
	var de, df, gb, gc, dg, dh, gd, ge, di, n, b4, dj, j, dk, t, bz int32
	var ax, dl, bA, gf, gg, b5, dm, b6, b7, dn, do, bB, gh, gi, bC, dp int32
	var dq, gj, dr, bD, gk, gl, bE, ds, b8, gm, b9, dt, du, bF, gn, gp int32
	var bG, dv, dw, gq, ca, bH, dx, dy, bI, gr, gs, bJ, dz, dA, gt, dB int32
	var gu, dC, bK, gv, gw, bL, dD, dE, gx, dF, bM, gy, gz, bN, dG, dH int32
	var gA, dI, bO, gB, gC, bP, dJ, dK, dL, dM, dN, z, A, B, C, E int32
	var b, d, e, o, ay, dO, K, cb, dP, F, dQ, k, cc, L, gD, gE int32
	var dR, az, gF, gG, aA, gH, dS, gI, dT, dU, gJ, gK, bQ, bR, dV, gL int32
	var cd, dW, ce, N, gM, gN, dX, aB, gO, gP, aC, gQ, dY, gR, dZ, d0 int32
	var gS, gT, cf, O, gU, gV, d1, aD, gW, gX, aE, gY, d2, gZ, d3, d4 int32
	var g0, g1, cg, P, g2, g3, d5, aF, g4, g5, aG, g6, d6, g7, d7, d8 int32
	var g8, g9, ch, Q, ha, hb, d9, aH, hc, hd, aI, he, ea, hf, eb, ec int32
	var hg, hh, bS, ed, ci, cj, hi, ck, R, hj, hk, ee, aJ, hl, hm, aK int32
	var hn, ef, ho, eg, eh, hp, hq, cl, S, hr, hs, ei, aL, ht, hu, aM int32
	var hv, ej, hw, ek, el, hx, hy, bT, bU, em, cm, cn, hz, co, en, cp int32
	var T, hA, hB, eo, aN, hC, hD, aO, hE, ep, hF, eq, er, hG, hH, cq int32
	var cr, bV, bW, es, cs, U, hI, hJ, et, aP, hK, hL, aQ, hM, eu, hN int32
	var ev, ew, hO, hP, ex, hQ, ct, V, hR, hS, ey, aR, hT, hU, aS, hV int32
	var ez, hW, eA, eB, hX, hY, cu, W, hZ, h0, eC, aT, h1, h2, aU, h3 int32
	var eD, h4, eE, eF, h5, h6, cv, cw, h7, h8, cx, X, h9, ia, eG, aV int32
	var ib, ic, aW, id, eH, ie, eI, eJ, ig, ih, cy, Y, ii, ij, eK, aX int32
	var ik, il, aY, im, eL, in, eM, eN, io, ip, cz, eO, cA, Z, iq, ir int32
	var eP, aZ, is, it, a0, iu, eQ, iv, eR, eS, iw, ix, cB, aa, iy, iz int32
	var eT, a1, iA, iB, a2, iC, eU, iD, eV, eW, iE, iF, cC, ab, iG, iH int32
	var eX, a3, iI, iJ, a4, iK, eY, iL, eZ, e0, iM, iN, bX, e1, cD, e2 int32
	var e3, cE, ac, iO, iP, e4, a5, iQ, iR, a6, iS, e5, iT, e6, e7, iU int32
	var iV, cF, ad, iW, iX, e8, a7, iY, iZ, a8, i0, e9, i1, fa, fb, i2 int32
	var i3, cG, ae, i4, i5, fc, a9, i6, i7, ba, i8, fd, i9, fe, ff, ja int32
	var jb, bb, fg, cH, fh, fi, cI, af, jc, jd, fj, bc, je, jf, bd, jg int32
	var fk, jh, fl, fm, ji, jj, cJ, ag, jk, jl, fn, be, jm, jn, bf, jo int32
	var fo, jp, fp, fq, jq, jr, cK, fr, cL, ah, js, jt, fs, bg, ju, jv int32
	var bh, jw, ft, jx, fu, fv, jy, jz, cM, ai, jA, jB, fw, bi, jC, jD int32
	var bj, jE, fx, jF, fy, fz, jG, jH, cN, cO, jI, cP, aj, jJ, jK, fA int32
	var bk, jL, jM, bl, jN, fB, jO, fC, fD, jP, jQ, H, jR, jS, bm, jT int32
	var jU, ak, jV, jW, fE, fF, jX, jY, al, u, am, fG, jZ, bY, bZ, I int32
	var j0, j1, bn, j2, j3, an, j4, j5, fH, j6, j7, cQ, cR, j8, cS, ao int32
	var j9, ka, fI, bo, kb, kc, bp, kd, fJ, ke, fK, fL, kf, kg, cT, ap int32
	var kh, ki, fM, bq, kj, kk, br, kl, fN, km, fO, fP, kn, ko, aq, kp int32
	var kq, fQ, bs, kr, ks, bt, kt, fR, ku, fS, fT, kv, kw, b0, kx, ky int32
	var bu, kz, kA, ar, kB, kC, fU, fV, kD, kE, bv, kF, bw, v, w, x int32
	var y, l, f, g, h, i, G, as, at, au, av, aw, fW, p, q, r int32
	var s, cU, cV, cW, cX, b1, fX, fY, kG, fZ, cY int32
	bx = 0
	f0 = m.G0
	D = f0 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bx
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(cZ-3) <= 4294967293 {
		goto aC
	}
	b2 = l0 + 48
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f2 == 6 {
		goto aD
	}
	c1 = 1
	m.StepsLeft = c - 1
	c2 = Fn689(m, b2, c1)
	a = m.M
	c = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if c2 != 0 {
		by = c2
		goto n
	}
	c5 = c1
	c6 = b2
	c7 = 4
aE:
	c8 = 9
	c9 = c5
	da = c6
	db = c7
aF:
	m.StepsLeft = c - 1
	Fn672(m, c8, c9, 0, db, da)
	a = m.M
	c = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cY = D
o:
	m.G0 = cY + 16
	m.StepsLeft = c
	return
p:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = di
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	t = dk
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = t + b4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if uint32(ax|32-123) <= 4294967269 {
		goto aH
	}
	if uint32(ax-97) < 26 {
		goto aI
	}
	b6 = ax
aJ:
	switch base.I32_extend8_s(b6) - 65 {
	case 0:
		goto aK
	default:
	case 4, 8, 14, 20:
		goto aL
	case 6, 10, 15:
		goto aM
	case 22:
		goto aN
	case 23:
		goto aO
	}
	z = t
	A = j
	B = n
	C = 0
f:
	E = z
	b = A
	d = B
	e = C
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = E + b4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dO = 0
	if base.B2i32(ay == dO)|base.B2i32(uint32(dj) < uint32(e)) == dO {
		goto aQ
	}
	if d != e {
		goto aR
	}
	b0 = d + 1
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kx&64 != 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)))
	if ky != 1 {
		goto q
	}
	m.StepsLeft = c - 1
	bu = Fn4983(m, b, 1, b0, 24)
	a = m.M
	c = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = b0
	kA = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = kA & -513
	bv = bu
j:
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(bv+e)+16)) = uint8(kF)
	b1 = bv
	fX = e
	fY = D
aS:
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = fX
	*(*int32)(unsafe.Add(a, uint32(l1))) = b1
	kG = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if kG&64 != 0 {
		goto aT
	}
	fZ = 262
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fZ
	cY = fY
	goto o
aV:
	dg = 1
	dh = J + dg
	m.StepsLeft = c - 1
	gd = Fn4978(m, dh&-8+24)
	a = m.M
	c = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	di = dh
	n = J
	b4 = dc
	dj = J - dg
	j = gd
	goto p
r:
	de = *(*int32)(unsafe.Add(a, uint32(by)+12))
	df = de + 1
	m.StepsLeft = c - 1
	gb = Fn4978(m, df&-8+24)
	a = m.M
	c = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	di = df
	n = de
	b4 = dd
	dj = -1
	j = gb
	goto p
s:
	if J < 0 {
		goto aW
	}
	dc = by + 16
	if J != 0 {
		goto aV
	}
	dd = dc
	goto r
aX:
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	J = f9
	goto s
aC:
	c0 = 1
	m.StepsLeft = c - 1
	Fn671(m, c0, 2)
	a = m.M
	c = m.StepsLeft
	f1 = m.ExcPending
	if f1 == 0 {
		c8 = c0
		c9 = bx
		da = bx
		db = bx
		goto aF
	}
a:
	m.StepsLeft = c
	return
n:
	if cZ == 1 {
		goto aY
	}
	b3 = l0 - -64
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if f5 == 4 {
		goto aZ
	}
	c4 = 2
	m.StepsLeft = c - 1
	f6 = Fn696(m, b3, D+12, c4)
	a = m.M
	c = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 != 0 {
		goto aX
	}
	c5 = c4
	c6 = b3
	c7 = 0
	goto aE
aD:
	f3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	by = f3
	goto n
aY:
	dd = by + 16
	goto r
aZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c3
	J = c3
	goto s
aW:
	m.StepsLeft = c - 1
	Fn679(m, 2, 8680064, 0)
	a = m.M
	c = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cY = D
	goto o
aH:
	if ax != 0 {
		goto a0
	}
	if n != 0 {
		goto a1
	}
	dl = 1
	m.StepsLeft = c - 1
	bA = Fn4983(m, j, dl, dl, 24)
	a = m.M
	c = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 4294967296
	gg = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = gg & -513
	b5 = bA
a2:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(b5)+16)) = uint8(dm)
	b1 = b5
	fX = dm
	fY = D
	goto aS
a0:
	t = t + 1
	goto aG
a1:
	b5 = j
	goto a2
t:
	z = t + 1
	A = dL
	B = dM
	C = dN
	goto f
aL:
	if n == 0 {
		goto a3
	}
	bP = j
	dJ = n
a4:
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = dK
	*(*uint8)(unsafe.Add(a, uint32(bP)+16)) = uint8(b6)
	dL = bP
	dM = dJ
	dN = dK
	goto t
aO:
	if n == 0 {
		goto a5
	}
	bN = j
	dG = n
a6:
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dH
	gA = 83
	*(*uint8)(unsafe.Add(a, uint32(bN)+16)) = uint8(gA)
	dL = bN
	dM = dG
	dN = dH
	goto t
aN:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if uint32(ca-97) < 26 {
		goto a7
	}
	bH = ca
a8:
	dx = bH & 255
	if dx != 72 {
		goto a9
	}
ba:
	if n == 0 {
		goto bb
	}
	bL = j
	dD = n
bc:
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dE
	gx = 87
	*(*uint8)(unsafe.Add(a, uint32(bL)+16)) = uint8(gx)
	z = t + 2
	A = bL
	B = dD
	C = dE
	goto f
aM:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if uint32(b9-97) < 26 {
		goto bd
	}
	dt = b9
be:
	if dt != 78 {
		z = t
		A = j
		B = n
		C = 0
		goto f
	}
	if n == 0 {
		goto bf
	}
	bG = j
	dv = n
bg:
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dw
	gq = 78
	*(*uint8)(unsafe.Add(a, uint32(bG)+16)) = uint8(gq)
	z = t + 2
	A = bG
	B = dv
	C = dw
	goto f
aK:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if uint32(b7-97) < 26 {
		goto bh
	}
	dn = b7
bi:
	if dn == 69 {
		goto bj
	}
	if n == 0 {
		goto bk
	}
	bE = j
	ds = n
bl:
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = b8
	gm = 65
	*(*uint8)(unsafe.Add(a, uint32(bE)+16)) = uint8(gm)
	z = t + b8
	A = bE
	B = ds
	C = b8
	goto f
aI:
	b6 = ax & 95
	goto aJ
bh:
	dn = b7 & 95
	goto bi
bj:
	if n == 0 {
		goto bm
	}
	bC = j
	dp = n
bn:
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = dq
	gj = 69
	*(*uint8)(unsafe.Add(a, uint32(bC)+16)) = uint8(gj)
	z = t + 2
	A = bC
	B = dp
	C = dq
	goto f
bm:
	do = 2
	m.StepsLeft = c - 1
	bB = Fn4983(m, j, 1, do, 24)
	a = m.M
	c = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 8589934592
	gi = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = gi & -513
	bC = bB
	dp = do
	goto bn
bk:
	dr = 2
	m.StepsLeft = c - 1
	bD = Fn4983(m, j, 1, dr, 24)
	a = m.M
	c = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = 8589934592
	gl = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = gl & -513
	bE = bD
	ds = dr
	goto bl
bd:
	dt = b9 & 95
	goto be
bf:
	du = 2
	m.StepsLeft = c - 1
	bF = Fn4983(m, j, 1, du, 24)
	a = m.M
	c = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 8589934592
	gp = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = gp & -513
	bG = bF
	dv = du
	goto bg
a7:
	bH = ca & 95
	goto a8
a9:
	if dx == 82 {
		goto bo
	}
	dB = 0
	if 25 < uint32((bH|32-97)&255) {
		z = t
		A = j
		B = n
		C = dB
		goto f
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bH&127)+uint32(_consts[5]))))
	if gu&1 == 0 {
		z = t
		A = j
		B = n
		C = dB
		goto f
	}
	goto ba
bo:
	if n == 0 {
		goto bp
	}
	bJ = j
	dz = n
bq:
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = dA
	gt = 82
	*(*uint8)(unsafe.Add(a, uint32(bJ)+16)) = uint8(gt)
	z = t + 2
	A = bJ
	B = dz
	C = dA
	goto f
bp:
	dy = 2
	m.StepsLeft = c - 1
	bI = Fn4983(m, j, 1, dy, 24)
	a = m.M
	c = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 8589934592
	gs = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = gs & -513
	bJ = bI
	dz = dy
	goto bq
bb:
	dC = 2
	m.StepsLeft = c - 1
	bK = Fn4983(m, j, 1, dC, 24)
	a = m.M
	c = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 8589934592
	gw = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = gw & -513
	bL = bK
	dD = dC
	goto bc
a5:
	dF = 2
	m.StepsLeft = c - 1
	bM = Fn4983(m, j, 1, dF, 24)
	a = m.M
	c = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 8589934592
	gz = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = gz & -513
	bN = bM
	dG = dF
	goto a6
a3:
	dI = 2
	m.StepsLeft = c - 1
	bO = Fn4983(m, j, 1, dI, 24)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 8589934592
	gC = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = gC & -513
	bP = bO
	dJ = dI
	goto a4
k:
	E = cU + 1
	b = cV
	d = cW
	e = cX
	goto aP
d:
	cU = E + s
	cV = p
	cW = q
	cX = r
	goto k
g:
	fW = au + e
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = fW
	*(*uint8)(unsafe.Add(a, uint32(G+at)+16)) = uint8(av)
	p = G
	q = as
	r = fW
	s = aw
	goto d
b:
	G = f
	as = g
	at = e
	au = h
	av = i
	aw = k
	goto g
c:
	f = b
	g = d
	h = 1
	i = l
	goto b
u:
	f = aA
	g = L
	h = dS
	i = cc
	goto b
v:
	f = aC
	g = N
	h = dY
	i = ce
	goto b
w:
	f = aE
	g = O
	h = d2
	i = cf
	goto b
e:
	G = v
	as = w
	at = e
	au = x
	av = y
	aw = 1
	goto g
h:
	v = b
	w = d
	x = 1
	y = bw
	goto e
x:
	v = aG
	w = P
	x = d6
	y = cg
	goto e
y:
	f = aI
	g = Q
	h = ea
	i = ch
	goto b
z:
	v = aK
	w = R
	x = ef
	y = ck
	goto e
A:
	f = aM
	g = S
	h = ej
	i = cl
	goto b
B:
	v = aO
	w = T
	x = ep
	y = cp
	goto e
C:
	f = aQ
	g = U
	h = eu
	i = cs
	goto b
D:
	f = aS
	g = V
	h = ez
	i = ct
	goto b
E:
	f = aU
	g = W
	h = eD
	i = cu
	goto b
F:
	f = aW
	g = X
	h = eH
	i = cx
	goto b
G:
	f = aY
	g = Y
	h = eL
	i = cy
	goto b
H:
	f = a0
	g = Z
	h = eQ
	i = cA
	goto b
I:
	f = a2
	g = aa
	h = eU
	i = cB
	goto b
J:
	f = a4
	g = ab
	h = eY
	i = cC
	goto b
K:
	f = a6
	g = ac
	h = e5
	i = cE
	goto b
L:
	v = a8
	w = ad
	x = e9
	y = cF
	goto e
M:
	f = ba
	g = ae
	h = fd
	i = cG
	goto b
N:
	f = bd
	g = af
	h = fk
	i = cI
	goto b
O:
	v = bf
	w = ag
	x = fo
	y = cJ
	goto e
P:
	f = bh
	g = ah
	h = ft
	i = cL
	goto b
Q:
	f = bj
	g = ai
	h = fx
	i = cM
	goto b
R:
	f = bl
	g = aj
	h = fB
	i = cP
	goto b
S:
	f = bp
	g = ao
	h = fJ
	i = cS
	goto b
T:
	f = br
	g = ap
	h = fN
	i = cT
	goto b
aQ:
	if 25 < uint32(ay|32-97) {
		cU = E
		cV = b
		cW = d
		cX = e
		goto k
	}
	if uint32(ay-97) < 26 {
		goto br
	}
	K = ay
bs:
	if E != 0 {
		goto bt
	}
	F = 0
bu:
	dQ = base.I32_extend8_s(K)
	if base.B2i32(K<<24 != 1124073472)&base.B2i32(base.I32_extend8_s(F) == dQ) != 0 {
		cU = E
		cV = b
		cW = d
		cX = e
		goto k
	}
	k = 0
	switch dQ - 66 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	default:
		p = b
		q = d
		r = e
		s = k
		goto d
	case 4, 8, 10, 11, 12, 16:
		goto by
	case 5:
		goto bz
	case 6:
		goto bA
	case 9:
		goto bB
	case 14:
		goto bC
	case 15:
		goto bD
	case 17:
		goto bE
	case 18:
		goto bF
	case 20:
		goto bG
	case 21:
		goto bH
	case 22:
		goto bI
	case 23:
		goto bJ
	case 24:
		goto bK
	}
br:
	K = ay & 95
	goto bs
bt:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if uint32(cb-97) < 26 {
		goto bL
	}
	dP = cb
bM:
	F = dP
	goto bu
bL:
	dP = cb & 95
	goto bM
by:
	if uint32(e) < uint32(d) {
		l = K
		goto c
	}
	aq = d + 2
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kp&64 != 0 {
		goto U
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)))
	if kq != 1 {
		goto U
	}
	fQ = 1
	m.StepsLeft = c - 1
	bs = Fn4983(m, b, fQ, aq, 24)
	a = m.M
	c = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = aq
	ks = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ks & -513
	f = bs
	g = aq
	h = fQ
	i = K
	goto b
bK:
	cT = 83
	if uint32(e) < uint32(d) {
		l = cT
		goto c
	}
	ap = d + 2
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kh&64 != 0 {
		goto V
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b)))
	if ki != 1 {
		goto V
	}
	fM = 1
	m.StepsLeft = c - 1
	bq = Fn4983(m, b, fM, ap, 24)
	a = m.M
	c = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ap
	kk = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = kk & -513
	f = bq
	g = ap
	h = fM
	i = cT
	goto b
bJ:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cQ-97) < 26 {
		goto bN
	}
	cR = cQ
bO:
	if 25 < uint32((cR|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cR&127)+uint32(_consts[5]))))
	if j8&1 == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cS = 89
	if uint32(e) < uint32(d) {
		l = cS
		goto c
	}
	ao = d + 2
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j9&64 != 0 {
		goto W
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)))
	if ka != 1 {
		goto W
	}
	fI = 1
	m.StepsLeft = c - 1
	bo = Fn4983(m, b, fI, ao, 24)
	a = m.M
	c = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ao
	kc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = kc & -513
	f = bo
	g = ao
	h = fI
	i = cS
	goto b
bI:
	if uint32(e) < uint32(d) {
		goto bP
	}
	H = d + 2
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jR&64 != 0 {
		goto X
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)))
	if jS != 1 {
		goto X
	}
	m.StepsLeft = c - 1
	bm = Fn4983(m, b, 1, H, 24)
	a = m.M
	c = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = H
	jU = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = jU & -513
	al = H
	u = bm
l:
	am = e + 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = am
	fG = u + 16
	jZ = 75
	*(*uint8)(unsafe.Add(a, uint32(fG+e))) = uint8(jZ)
	bY = 83
	bZ = 2
	if uint32(am) < uint32(al) {
		goto bQ
	}
	I = al + 2
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if j0&64 != 0 {
		goto Y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if j1 != 1 {
		goto Y
	}
	m.StepsLeft = c - 1
	bn = Fn4983(m, u, 1, I, 24)
	a = m.M
	c = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = I
	j3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = j3 & -513
	G = bn
	as = I
	at = am
	au = bZ
	av = bY
	aw = k
	goto g
bH:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cN-97) < 26 {
		goto bR
	}
	cO = cN
bS:
	if 25 < uint32((cO|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cO&127)+uint32(_consts[5]))))
	if jI&1 == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cP = 87
	if uint32(e) < uint32(d) {
		l = cP
		goto c
	}
	aj = d + 2
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jJ&64 != 0 {
		goto Z
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)))
	if jK != 1 {
		goto Z
	}
	fA = 1
	m.StepsLeft = c - 1
	bk = Fn4983(m, b, fA, aj, 24)
	a = m.M
	c = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = aj
	jM = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = jM & -513
	f = bk
	g = aj
	h = fA
	i = cP
	goto b
bG:
	cM = 70
	if uint32(e) < uint32(d) {
		l = cM
		goto c
	}
	ai = d + 2
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jA&64 != 0 {
		goto aa
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)))
	if jB != 1 {
		goto aa
	}
	fw = 1
	m.StepsLeft = c - 1
	bi = Fn4983(m, b, fw, ai, 24)
	a = m.M
	c = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ai
	jD = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = jD & -513
	f = bi
	g = ai
	h = fw
	i = cM
	goto b
bF:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bb-97) < 26 {
		goto bT
	}
	fg = bb
bU:
	switch fg&255 - 67 {
	case 0:
		goto bV
	default:
	case 5:
		goto bW
	case 6:
		goto bX
	}
i:
	cL = 84
	if uint32(e) < uint32(d) {
		l = cL
		goto c
	}
	ah = d + 2
	js = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if js&64 != 0 {
		goto ab
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)))
	if jt != 1 {
		goto ab
	}
	fs = 1
	m.StepsLeft = c - 1
	bg = Fn4983(m, b, fs, ah, 24)
	a = m.M
	c = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ah
	jv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = jv & -513
	f = bg
	g = ah
	h = fs
	i = cL
	goto b
bE:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bX-97) < 26 {
		goto bY
	}
	e1 = bX
bZ:
	switch e1&255 - 72 {
	case 0:
		goto b0
	case 1:
		goto b1
	default:
	}
ac:
	cG = 83
	if uint32(e) < uint32(d) {
		l = cG
		goto c
	}
	ae = d + 2
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i4&64 != 0 {
		goto ad
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if i5 != 1 {
		goto ad
	}
	fc = 1
	m.StepsLeft = c - 1
	a9 = Fn4983(m, b, fc, ae, 24)
	a = m.M
	c = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ae
	i7 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = i7 & -513
	f = a9
	g = ae
	h = fc
	i = cG
	goto b
bD:
	cC = 75
	if uint32(e) < uint32(d) {
		l = cC
		goto c
	}
	ab = d + 2
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iG&64 != 0 {
		goto ae
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)))
	if iH != 1 {
		goto ae
	}
	eX = 1
	m.StepsLeft = c - 1
	a3 = Fn4983(m, b, eX, ab, 24)
	a = m.M
	c = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ab
	iJ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = iJ & -513
	f = a3
	g = ab
	h = eX
	i = cC
	goto b
bC:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cz-97) < 26 {
		goto b2
	}
	eO = cz
b3:
	if eO == 72 {
		goto b4
	}
	cB = 80
	if uint32(e) < uint32(d) {
		l = cB
		goto c
	}
	aa = d + 2
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iy&64 != 0 {
		goto af
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)))
	if iz != 1 {
		goto af
	}
	eT = 1
	m.StepsLeft = c - 1
	a1 = Fn4983(m, b, eT, aa, 24)
	a = m.M
	c = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = aa
	iB = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = iB & -513
	f = a1
	g = aa
	h = eT
	i = cB
	goto b
bB:
	if F&255 == 67 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cy = 75
	if uint32(e) < uint32(d) {
		l = cy
		goto c
	}
	Y = d + 2
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ii&64 != 0 {
		goto ag
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)))
	if ij != 1 {
		goto ag
	}
	eK = 1
	m.StepsLeft = c - 1
	aX = Fn4983(m, b, eK, Y, 24)
	a = m.M
	c = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = Y
	il = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = il & -513
	f = aX
	g = Y
	h = eK
	i = cy
	goto b
bA:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cv-97) < 26 {
		goto b5
	}
	cw = cv
b6:
	if 25 < uint32((cw|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw&127)+uint32(_consts[5]))))
	if h7&1 == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	if uint32((F|32-97)&255) <= 25 {
		goto b7
	}
b8:
	cx = 72
	if uint32(e) < uint32(d) {
		l = cx
		goto c
	}
	X = d + 2
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h9&64 != 0 {
		goto ah
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	if ia != 1 {
		goto ah
	}
	eG = 1
	m.StepsLeft = c - 1
	aV = Fn4983(m, b, eG, X, 24)
	a = m.M
	c = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = X
	ic = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ic & -513
	f = aV
	g = X
	h = eG
	i = cx
	goto b
bz:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bT-97) < 26 {
		goto b9
	}
	bU = bT
ca:
	em = bU & 255
	if em != 78 {
		goto cb
	}
	if bT == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cq-97) < 26 {
		goto cc
	}
	cr = cq
cd:
	if 25 < uint32((cr|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	if cr&255 == 69 {
		goto ce
	}
cf:
	cs = 75
	if uint32(e) < uint32(d) {
		l = cs
		goto c
	}
	U = d + 2
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hI&64 != 0 {
		goto ai
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if hJ != 1 {
		goto ai
	}
	et = 1
	m.StepsLeft = c - 1
	aP = Fn4983(m, b, et, U, 24)
	a = m.M
	c = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = U
	hL = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = hL & -513
	f = aP
	g = U
	h = et
	i = cs
	goto b
bx:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bS-97) < 26 {
		goto cg
	}
	ed = bS
ch:
	if base.B2i32(bS == 0)|base.B2i32(ed != 71) != 0 {
		goto m
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(ci-97) < 26 {
		goto ci
	}
	cj = ci
cj:
	if 25 < uint32((cj|32-97)&255) {
		goto m
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(cj&127)+uint32(_consts[5]))))
	if hi&8 == 0 {
		goto m
	}
	ck = 74
	if uint32(e) < uint32(d) {
		bw = ck
		goto h
	}
	R = d + 2
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hj&64 != 0 {
		goto aj
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)))
	if hk != 1 {
		goto aj
	}
	ee = 1
	m.StepsLeft = c - 1
	aJ = Fn4983(m, b, ee, R, 24)
	a = m.M
	c = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = R
	hm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = hm & -513
	v = aJ
	w = R
	x = ee
	y = ck
	goto e
bw:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bQ-97) < 26 {
		goto ck
	}
	bR = bQ
cl:
	if 25 < uint32((bR|32-97)&255) {
		goto ak
	}
	dV = bR & 127
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[5]))))
	if gL&8 == 0 {
		goto ak
	}
	if base.B2i32(bQ == 0)|base.B2i32(dV != 73) != 0 {
		goto al
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cd-97) < 26 {
		goto cm
	}
	dW = cd
cn:
	if dW != 65 {
		goto al
	}
	ce = 88
	if uint32(e) < uint32(d) {
		l = ce
		goto c
	}
	N = d + 2
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gM&64 != 0 {
		goto am
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)))
	if gN != 1 {
		goto am
	}
	dX = 1
	m.StepsLeft = c - 1
	aB = Fn4983(m, b, dX, N, 24)
	a = m.M
	c = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = N
	gP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = gP & -513
	f = aB
	g = N
	h = dX
	i = ce
	goto b
bv:
	if F&255 == 77 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cc = 66
	if uint32(e) < uint32(d) {
		l = cc
		goto c
	}
	L = d + 2
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gD&64 != 0 {
		goto an
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)))
	if gE != 1 {
		goto an
	}
	dR = 1
	m.StepsLeft = c - 1
	az = Fn4983(m, b, dR, L, 24)
	a = m.M
	c = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = L
	gG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = gG & -513
	f = az
	g = L
	h = dR
	i = cc
	goto b
an:
	m.StepsLeft = c - 1
	aA = Fn4978(m, L&-8+24)
	a = m.M
	c = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 94489280513
	dS = 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = gI + dS
	if dT != 0 {
		goto co
	}
cp:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gJ&64 != 0 {
		goto u
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gK - 1
	goto u
co:
	dU = 16
	base.MemoryCopy(m, aA+dU, b+dU, dT)
	goto cp
ak:
	if bR&255 == 72 {
		goto cq
	}
	ch = 75
	if uint32(e) < uint32(d) {
		l = ch
		goto c
	}
	Q = d + 2
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ha&64 != 0 {
		goto ao
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	if hb != 1 {
		goto ao
	}
	d9 = 1
	m.StepsLeft = c - 1
	aH = Fn4983(m, b, d9, Q, 24)
	a = m.M
	c = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Q
	hd = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = hd & -513
	f = aH
	g = Q
	h = d9
	i = ch
	goto b
ck:
	bR = bQ & 95
	goto cl
al:
	if F&255 == 83 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cf = 83
	if uint32(e) < uint32(d) {
		l = cf
		goto c
	}
	O = d + 2
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gU&64 != 0 {
		goto ap
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)))
	if gV != 1 {
		goto ap
	}
	d1 = 1
	m.StepsLeft = c - 1
	aD = Fn4983(m, b, d1, O, 24)
	a = m.M
	c = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = O
	gX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = gX & -513
	f = aD
	g = O
	h = d1
	i = cf
	goto b
cm:
	dW = cd & 95
	goto cn
am:
	m.StepsLeft = c - 1
	aC = Fn4978(m, N&-8+24)
	a = m.M
	c = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aC))) = 94489280513
	dY = 1
	gR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dZ = gR + dY
	if dZ != 0 {
		goto cr
	}
cs:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gS&64 != 0 {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gT - 1
	goto v
cr:
	d0 = 16
	base.MemoryCopy(m, aC+d0, b+d0, dZ)
	goto cs
ap:
	m.StepsLeft = c - 1
	aE = Fn4978(m, O&-8+24)
	a = m.M
	c = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aE))) = 94489280513
	d2 = 1
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d3 = gZ + d2
	if d3 != 0 {
		goto ct
	}
cu:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g0&64 != 0 {
		goto w
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g1 - 1
	goto w
ct:
	d4 = 16
	base.MemoryCopy(m, aE+d4, b+d4, d3)
	goto cu
cq:
	cg = 88
	if uint32(e) < uint32(d) {
		bw = cg
		goto h
	}
	P = d + 2
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g2&64 != 0 {
		goto aq
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g3 != 1 {
		goto aq
	}
	d5 = 1
	m.StepsLeft = c - 1
	aF = Fn4983(m, b, d5, P, 24)
	a = m.M
	c = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = P
	g5 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = g5 & -513
	v = aF
	w = P
	x = d5
	y = cg
	goto e
aq:
	m.StepsLeft = c - 1
	aG = Fn4978(m, P&-8+24)
	a = m.M
	c = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG))) = 94489280513
	d6 = 1
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d7 = g7 + d6
	if d7 != 0 {
		goto cv
	}
cw:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g8&64 != 0 {
		goto x
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g9 - 1
	goto x
cv:
	d8 = 16
	base.MemoryCopy(m, aG+d8, b+d8, d7)
	goto cw
ao:
	m.StepsLeft = c - 1
	aI = Fn4978(m, Q&-8+24)
	a = m.M
	c = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aI))) = 94489280513
	ea = 1
	hf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eb = hf + ea
	if eb != 0 {
		goto cx
	}
cy:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hg&64 != 0 {
		goto y
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hh - 1
	goto y
cx:
	ec = 16
	base.MemoryCopy(m, aI+ec, b+ec, eb)
	goto cy
cg:
	ed = bS & 95
	goto ch
m:
	cl = 84
	if uint32(e) < uint32(d) {
		l = cl
		goto c
	}
	S = d + 2
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hr&64 != 0 {
		goto ar
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)))
	if hs != 1 {
		goto ar
	}
	ei = 1
	m.StepsLeft = c - 1
	aL = Fn4983(m, b, ei, S, 24)
	a = m.M
	c = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = S
	hu = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = hu & -513
	f = aL
	g = S
	h = ei
	i = cl
	goto b
ci:
	cj = ci & 95
	goto cj
aj:
	m.StepsLeft = c - 1
	aK = Fn4978(m, R&-8+24)
	a = m.M
	c = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = 94489280513
	ef = 1
	ho = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eg = ho + ef
	if eg != 0 {
		goto cz
	}
cA:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hp&64 != 0 {
		goto z
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hq - 1
	goto z
cz:
	eh = 16
	base.MemoryCopy(m, aK+eh, b+eh, eg)
	goto cA
ar:
	m.StepsLeft = c - 1
	aM = Fn4978(m, S&-8+24)
	a = m.M
	c = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aM))) = 94489280513
	ej = 1
	hw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ek = hw + ej
	if ek != 0 {
		goto cB
	}
cC:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hx&64 != 0 {
		goto A
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy - 1
	goto A
cB:
	el = 16
	base.MemoryCopy(m, aM+el, b+el, ek)
	goto cC
cD:
	ex = 255
	if base.B2i32(F&ex == 71)|base.B2i32(25 < uint32((bU|32-97)&ex)) != 0 {
		goto as
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bU&127)+uint32(_consts[5]))))
	if hQ&8 == 0 {
		goto as
	}
	ct = 74
	if uint32(e) < uint32(d) {
		l = ct
		goto c
	}
	V = d + 2
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hR&64 != 0 {
		goto at
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	if hS != 1 {
		goto at
	}
	ey = 1
	m.StepsLeft = c - 1
	aR = Fn4983(m, b, ey, V, 24)
	a = m.M
	c = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = V
	hU = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = hU & -513
	f = aR
	g = V
	h = ey
	i = ct
	goto b
b9:
	bU = bT & 95
	goto ca
cb:
	if em != 72 {
		goto cD
	}
	if uint32(E) < 3 {
		goto au
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o-3))))
	if uint32(cm-97) < 26 {
		goto cE
	}
	cn = cm
cF:
	if uint32((cn|32-97)&255) <= 25 {
		goto cG
	}
cH:
	if E == 3 {
		goto au
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if uint32(co-97) < 26 {
		goto cI
	}
	en = co
cJ:
	if en == 72 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
au:
	cp = 70
	if uint32(e) < uint32(d) {
		bw = cp
		goto h
	}
	T = d + 2
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hA&64 != 0 {
		goto av
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)))
	if hB != 1 {
		goto av
	}
	eo = 1
	m.StepsLeft = c - 1
	aN = Fn4983(m, b, eo, T, 24)
	a = m.M
	c = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = T
	hD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = hD & -513
	v = aN
	w = T
	x = eo
	y = cp
	goto e
cE:
	cn = cm & 95
	goto cF
cG:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(cn&127)+uint32(_consts[5]))))
	if hz&16 != 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto cH
cI:
	en = co & 95
	goto cJ
av:
	m.StepsLeft = c - 1
	aO = Fn4978(m, T&-8+24)
	a = m.M
	c = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aO))) = 94489280513
	ep = 1
	hF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eq = hF + ep
	if eq != 0 {
		goto cK
	}
cL:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hG&64 != 0 {
		goto B
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hH - 1
	goto B
cK:
	er = 16
	base.MemoryCopy(m, aO+er, b+er, eq)
	goto cL
cc:
	cr = cq & 95
	goto cd
ce:
	bV = 0
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o+bV))))
	if bW != 0 {
		goto cN
	}
cO:
	if uint32(bW-97) < 26 {
		goto cP
	}
	es = bW
cQ:
	if es == 68 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto cf
cN:
	if uint32(bV) < 3 {
		bV = bV + 1
		goto cM
	}
	goto cO
cP:
	es = bW & 95
	goto cQ
ai:
	m.StepsLeft = c - 1
	aQ = Fn4978(m, U&-8+24)
	a = m.M
	c = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	eu = 1
	hN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ev = hN + eu
	if ev != 0 {
		goto cR
	}
cS:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hO&64 != 0 {
		goto C
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hP - 1
	goto C
cR:
	ew = 16
	base.MemoryCopy(m, aQ+ew, b+ew, ev)
	goto cS
as:
	cu = 75
	if uint32(e) < uint32(d) {
		l = cu
		goto c
	}
	W = d + 2
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hZ&64 != 0 {
		goto aw
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if h0 != 1 {
		goto aw
	}
	eC = 1
	m.StepsLeft = c - 1
	aT = Fn4983(m, b, eC, W, 24)
	a = m.M
	c = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = W
	h2 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = h2 & -513
	f = aT
	g = W
	h = eC
	i = cu
	goto b
at:
	m.StepsLeft = c - 1
	aS = Fn4978(m, V&-8+24)
	a = m.M
	c = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aS))) = 94489280513
	ez = 1
	hW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eA = hW + ez
	if eA != 0 {
		goto cT
	}
cU:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hX&64 != 0 {
		goto D
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hY - 1
	goto D
cT:
	eB = 16
	base.MemoryCopy(m, aS+eB, b+eB, eA)
	goto cU
aw:
	m.StepsLeft = c - 1
	aU = Fn4978(m, W&-8+24)
	a = m.M
	c = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = 94489280513
	eD = 1
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eE = h4 + eD
	if eE != 0 {
		goto cV
	}
cW:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h5&64 != 0 {
		goto E
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h6 - 1
	goto E
cV:
	eF = 16
	base.MemoryCopy(m, aU+eF, b+eF, eE)
	goto cW
b5:
	cw = cv & 95
	goto b6
b7:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(F&255)+uint32(_consts[5]))))
	if h8&4 != 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto b8
ah:
	m.StepsLeft = c - 1
	aW = Fn4978(m, X&-8+24)
	a = m.M
	c = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 94489280513
	eH = 1
	ie = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eI = ie + eH
	if eI != 0 {
		goto cX
	}
cY:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ig&64 != 0 {
		goto F
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ih - 1
	goto F
cX:
	eJ = 16
	base.MemoryCopy(m, aW+eJ, b+eJ, eI)
	goto cY
ag:
	m.StepsLeft = c - 1
	aY = Fn4978(m, Y&-8+24)
	a = m.M
	c = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aY))) = 94489280513
	eL = 1
	in = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eM = in + eL
	if eM != 0 {
		goto cZ
	}
c0:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if io&64 != 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ip - 1
	goto G
cZ:
	eN = 16
	base.MemoryCopy(m, aY+eN, b+eN, eM)
	goto c0
b2:
	eO = cz & 95
	goto b3
b4:
	cA = 70
	if uint32(e) < uint32(d) {
		l = cA
		goto c
	}
	Z = d + 2
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iq&64 != 0 {
		goto ax
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	if ir != 1 {
		goto ax
	}
	eP = 1
	m.StepsLeft = c - 1
	aZ = Fn4983(m, b, eP, Z, 24)
	a = m.M
	c = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = Z
	it = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = it & -513
	f = aZ
	g = Z
	h = eP
	i = cA
	goto b
ax:
	m.StepsLeft = c - 1
	a0 = Fn4978(m, Z&-8+24)
	a = m.M
	c = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a0))) = 94489280513
	eQ = 1
	iv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eR = iv + eQ
	if eR != 0 {
		goto c1
	}
c2:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iw&64 != 0 {
		goto H
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix - 1
	goto H
c1:
	eS = 16
	base.MemoryCopy(m, a0+eS, b+eS, eR)
	goto c2
af:
	m.StepsLeft = c - 1
	a2 = Fn4978(m, aa&-8+24)
	a = m.M
	c = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a2))) = 94489280513
	eU = 1
	iD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eV = iD + eU
	if eV != 0 {
		goto c3
	}
c4:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iE&64 != 0 {
		goto I
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iF - 1
	goto I
c3:
	eW = 16
	base.MemoryCopy(m, a2+eW, b+eW, eV)
	goto c4
ae:
	m.StepsLeft = c - 1
	a4 = Fn4978(m, ab&-8+24)
	a = m.M
	c = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = 94489280513
	eY = 1
	iL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = iL + eY
	if eZ != 0 {
		goto c5
	}
c6:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iM&64 != 0 {
		goto J
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iN - 1
	goto J
c5:
	e0 = 16
	base.MemoryCopy(m, a4+e0, b+e0, eZ)
	goto c6
b0:
	cF = 88
	if uint32(e) < uint32(d) {
		bw = cF
		goto h
	}
	ad = d + 2
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iW&64 != 0 {
		goto ay
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)))
	if iX != 1 {
		goto ay
	}
	e8 = 1
	m.StepsLeft = c - 1
	a7 = Fn4983(m, b, e8, ad, 24)
	a = m.M
	c = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ad
	iZ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = iZ & -513
	v = a7
	w = ad
	x = e8
	y = cF
	goto e
b1:
	if bX == 0 {
		goto ac
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cD-97) < 26 {
		goto c7
	}
	e2 = cD
c8:
	e3 = e2 & 255
	if base.B2i32(e3 != 79)&base.B2i32(e3 != 65) != 0 {
		goto ac
	}
	cE = 88
	if uint32(e) < uint32(d) {
		l = cE
		goto c
	}
	ac = d + 2
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iO&64 != 0 {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)))
	if iP != 1 {
		goto az
	}
	e4 = 1
	m.StepsLeft = c - 1
	a5 = Fn4983(m, b, e4, ac, 24)
	a = m.M
	c = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ac
	iR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = iR & -513
	f = a5
	g = ac
	h = e4
	i = cE
	goto b
bY:
	e1 = bX & 95
	goto bZ
c7:
	e2 = cD & 95
	goto c8
az:
	m.StepsLeft = c - 1
	a6 = Fn4978(m, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a6))) = 94489280513
	e5 = 1
	iT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e6 = iT + e5
	if e6 != 0 {
		goto c9
	}
da:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iU&64 != 0 {
		goto K
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iV - 1
	goto K
c9:
	e7 = 16
	base.MemoryCopy(m, a6+e7, b+e7, e6)
	goto da
ay:
	m.StepsLeft = c - 1
	a8 = Fn4978(m, ad&-8+24)
	a = m.M
	c = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a8))) = 94489280513
	e9 = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fa = i1 + e9
	if fa != 0 {
		goto db
	}
dc:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i2&64 != 0 {
		goto L
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i3 - 1
	goto L
db:
	fb = 16
	base.MemoryCopy(m, a8+fb, b+fb, fa)
	goto dc
ad:
	m.StepsLeft = c - 1
	ba = Fn4978(m, ae&-8+24)
	a = m.M
	c = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba))) = 94489280513
	fd = 1
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fe = i9 + fd
	if fe != 0 {
		goto dd
	}
de:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ja&64 != 0 {
		goto M
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jb - 1
	goto M
dd:
	ff = 16
	base.MemoryCopy(m, ba+ff, b+ff, fe)
	goto de
bV:
	if bb == 0 {
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cK-97) < 26 {
		goto df
	}
	fr = cK
dg:
	if fr == 72 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto i
bW:
	cJ = 48
	if uint32(e) < uint32(d) {
		bw = cJ
		goto h
	}
	ag = d + 2
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jk&64 != 0 {
		goto aA
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	if jl != 1 {
		goto aA
	}
	fn = 1
	m.StepsLeft = c - 1
	be = Fn4983(m, b, fn, ag, 24)
	a = m.M
	c = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ag
	jn = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = jn & -513
	v = be
	w = ag
	x = fn
	y = cJ
	goto e
bX:
	if bb == 0 {
		goto i
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cH-97) < 26 {
		goto dh
	}
	fh = cH
di:
	fi = fh & 255
	if base.B2i32(fi != 79)&base.B2i32(fi != 65) != 0 {
		goto i
	}
	cI = 88
	if uint32(e) < uint32(d) {
		l = cI
		goto c
	}
	af = d + 2
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jc&64 != 0 {
		goto aB
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)))
	if jd != 1 {
		goto aB
	}
	fj = 1
	m.StepsLeft = c - 1
	bc = Fn4983(m, b, fj, af, 24)
	a = m.M
	c = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = af
	jf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = jf & -513
	f = bc
	g = af
	h = fj
	i = cI
	goto b
bT:
	fg = bb & 95
	goto bU
dh:
	fh = cH & 95
	goto di
aB:
	m.StepsLeft = c - 1
	bd = Fn4978(m, af&-8+24)
	a = m.M
	c = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bd))) = 94489280513
	fk = 1
	jh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fl = jh + fk
	if fl != 0 {
		goto dj
	}
dk:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ji&64 != 0 {
		goto N
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj - 1
	goto N
dj:
	fm = 16
	base.MemoryCopy(m, bd+fm, b+fm, fl)
	goto dk
aA:
	m.StepsLeft = c - 1
	bf = Fn4978(m, ag&-8+24)
	a = m.M
	c = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = 94489280513
	fo = 1
	jp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fp = jp + fo
	if fp != 0 {
		goto dl
	}
dm:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jq&64 != 0 {
		goto O
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jr - 1
	goto O
dl:
	fq = 16
	base.MemoryCopy(m, bf+fq, b+fq, fp)
	goto dm
df:
	fr = cK & 95
	goto dg
ab:
	m.StepsLeft = c - 1
	bh = Fn4978(m, ah&-8+24)
	a = m.M
	c = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = 94489280513
	ft = 1
	jx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fu = jx + ft
	if fu != 0 {
		goto dn
	}
do:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jy&64 != 0 {
		goto P
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jz - 1
	goto P
dn:
	fv = 16
	base.MemoryCopy(m, bh+fv, b+fv, fu)
	goto do
aa:
	m.StepsLeft = c - 1
	bj = Fn4978(m, ai&-8+24)
	a = m.M
	c = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bj))) = 94489280513
	fx = 1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fy = jF + fx
	if fy != 0 {
		goto dp
	}
dq:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jG&64 != 0 {
		goto Q
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jH - 1
	goto Q
dp:
	fz = 16
	base.MemoryCopy(m, bj+fz, b+fz, fy)
	goto dq
bR:
	cO = cN & 95
	goto bS
Z:
	m.StepsLeft = c - 1
	bl = Fn4978(m, aj&-8+24)
	a = m.M
	c = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bl))) = 94489280513
	fB = 1
	jO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fC = jO + fB
	if fC != 0 {
		goto dr
	}
ds:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jP&64 != 0 {
		goto R
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jQ - 1
	goto R
dr:
	fD = 16
	base.MemoryCopy(m, bl+fD, b+fD, fC)
	goto ds
bP:
	al = d
	u = b
	goto l
X:
	m.StepsLeft = c - 1
	ak = Fn4978(m, H&-8+24)
	a = m.M
	c = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = 94489280513
	jW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fE = jW + 1
	if fE != 0 {
		goto dt
	}
du:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jX&64 != 0 {
		al = H
		u = ak
		goto l
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jY - 1
	al = H
	u = ak
	goto l
dt:
	fF = 16
	base.MemoryCopy(m, ak+fF, b+fF, fE)
	goto du
bQ:
	G = u
	as = al
	at = am
	au = bZ
	av = bY
	aw = k
	goto g
Y:
	m.StepsLeft = c - 1
	an = Fn4978(m, I&-8+24)
	a = m.M
	c = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 94489280513
	j5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fH = j5 + 1
	if fH != 0 {
		goto dv
	}
dw:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if j6&64 != 0 {
		G = an
		as = I
		at = am
		au = bZ
		av = bY
		aw = k
		goto g
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j7 - 1
	G = an
	as = I
	at = am
	au = bZ
	av = bY
	aw = k
	goto g
dv:
	base.MemoryCopy(m, an+16, fG, fH)
	goto dw
bN:
	cR = cQ & 95
	goto bO
W:
	m.StepsLeft = c - 1
	bp = Fn4978(m, ao&-8+24)
	a = m.M
	c = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bp))) = 94489280513
	fJ = 1
	ke = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fK = ke + fJ
	if fK != 0 {
		goto dx
	}
dy:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kf&64 != 0 {
		goto S
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kg - 1
	goto S
dx:
	fL = 16
	base.MemoryCopy(m, bp+fL, b+fL, fK)
	goto dy
V:
	m.StepsLeft = c - 1
	br = Fn4978(m, ap&-8+24)
	a = m.M
	c = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = 94489280513
	fN = 1
	km = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fO = km + fN
	if fO != 0 {
		goto dz
	}
dA:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kn&64 != 0 {
		goto T
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ko - 1
	goto T
dz:
	fP = 16
	base.MemoryCopy(m, br+fP, b+fP, fO)
	goto dA
U:
	m.StepsLeft = c - 1
	bt = Fn4978(m, aq&-8+24)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bt))) = 94489280513
	fR = 1
	ku = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fS = ku + fR
	if fS != 0 {
		goto dB
	}
dC:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kv&64 == 0 {
		goto dD
	}
dE:
	f = bt
	g = aq
	h = fR
	i = K
	goto b
dB:
	fT = 16
	base.MemoryCopy(m, bt+fT, b+fT, fS)
	goto dC
dD:
	kw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kw - 1
	goto dE
aR:
	bv = b
	goto j
q:
	m.StepsLeft = c - 1
	ar = Fn4978(m, b0&-8+24)
	a = m.M
	c = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 94489280513
	kC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fU = kC + 1
	if fU != 0 {
		goto dF
	}
dG:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kD&64 != 0 {
		bv = ar
		goto j
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kE - 1
	bv = ar
	goto j
dF:
	fV = 16
	base.MemoryCopy(m, ar+fV, b+fV, fU)
	goto dG
aT:
	fZ = 6
	goto aU
}
func Fn4814(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, hc, hd, c, he, cj, hf, hg, hh, v, aS, hi, ck, hj, hk, cl int32
	var hl, hm, cm, hn, ho, hp, aT, hq, hr, hs, cn, w, ht, hu, co, cp int32
	var cq, hv, cr, cs, hw, hx, hy, j, ct, hz, hA, aU, aV, hB, cu, aW int32
	var cv, ag, ah, hC, cw, hD, hE, cx, aX, cy, aY, aZ, a0, hF, hG, cz int32
	var hH, hI, cA, cB, cC, x, cD, hJ, cE, cF, cG, a1, a2, a3, a4, hK int32
	var hL, cH, cI, a5, hM, a6, a7, hN, cJ, hO, hP, a8, cK, cL, ai, hQ int32
	var hR, H, aj, cM, cN, ak, hS, hT, cO, cP, hU, hV, al, hW, g, cQ int32
	var hX, hY, hZ, h0, am, an, k, h1, h2, h3, h4, cR, h5, h6, cS, h7 int32
	var h8, cT, h9, ia, ib, ic, id, ie, ig, ih, cU, ii, ao, ij, ik, cV int32
	var il, im, in, io, ip, iq, cW, ir, a9, is, cX, it, iu, iv, iw, ix int32
	var iy, cY, iz, ap, iA, iB, cZ, iC, iD, iE, l, iF, iG, iH, iI, iJ int32
	var iK, c0, c1, iL, iM, iN, iO, iP, iQ, iR, iS, iT, c2, c3, iU, iV int32
	var iW, iX, c4, c5, iY, iZ, c6, i0, i1, i2, i3, i4, c7, i5, i6, i7 int32
	var c8, i8, c9, i9, da, I, ja, jb, jc, jd, je, jf, jg, jh, ji, db int32
	var ba, bb, jj, jk, jl, jm, jn, jo, jp, jq, dc, jr, js, dd, jt, ju int32
	var jv, de, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, df, jG, jH, jI int32
	var jJ, jK, dg, dh, jL, jM, di, jN, jO, jP, dj, jQ, jR, jS, dk, jT int32
	var jU, jV, jW, jX, dl, jY, jZ, j0, dm, j1, j2, dn, j3, j4, j5, j6 int32
	var j7, j8, j9, do, aq, ka, kb, dp, kc, kd, dq, ke, dr, ds, kf, dt int32
	var du, kg, kh, ki, dv, dw, kj, dx, kk, dy, kl, J, km, kn, dz, dA int32
	var ko, kp, dB, bc, dC, kq, kr, dD, bd, ks, kt, ku, dE, kv, kw, K int32
	var kx, ky, dF, kz, kA, kB, dG, kC, dH, dI, kD, kE, kF, dJ, kG, be int32
	var kH, kI, kJ, dK, kK, kL, kM, kN, dL, kO, kP, kQ, kR, kS, ar, as int32
	var kT, kU, kV, kW, dM, kX, kY, dN, kZ, k0, k1, k2, k3, k4, dO, k5 int32
	var dP, dQ, k6, dR, dS, k7, k8, k9, dT, dU, la, dV, lb, dW, lc, ld int32
	var dX, le, lf, lg, lh, li, lj, lk, dY, ll, dZ, d0, lm, d1, d2, ln int32
	var lo, lp, d3, d4, lq, lr, d5, ls, i, lt, at, lu, bf, lv, lw, bg int32
	var lx, bh, d6, ly, d7, lz, L, d8, d9, lA, ea, lB, eb, lC, lD, lE int32
	var ec, lF, lG, lH, lI, lJ, lK, lL, ed, lM, lN, lO, lP, lQ, ee, y int32
	var lR, lS, lT, ef, lU, lV, lW, eg, lX, lY, lZ, eh, l2, l3, l4, ei int32
	var ej, l5, ek, el, l6, l7, l8, em, bi, l9, ma, mb, bj, au, mc, md int32
	var me, mf, mg, en, mh, eo, mi, ep, mj, bk, mk, ml, mm, bl, av, mn int32
	var eq, mo, er, mp, mq, es, mr, ms, et, mt, mu, bm, eu, r, mv, mw int32
	var mx, ev, my, bn, ew, mz, mA, ex, mB, ey, mC, mD, mE, mF, mG, bo int32
	var mH, mI, mJ, mK, mL, mM, ez, mN, mO, mP, mQ, eA, mR, mS, mT, mU int32
	var mV, mW, N, mX, eB, mY, mZ, m0, m1, eC, eD, m2, m3, m4, eE, m5 int32
	var m6, m7, m8, m9, f, eF, eG, na, nb, nc, nd, aw, ne, bp, nf, ng int32
	var eH, nh, ni, O, nj, nk, eI, nl, nm, nn, eJ, eK, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, nx, ny, nz, ax, nA, bq, nB, nC, br, nD, bs int32
	var eL, nE, eM, nF, P, eN, eO, nG, nH, eP, nI, eQ, nJ, nK, nL, nM int32
	var eR, nN, nO, eS, nP, nQ, eT, nR, nS, eU, eV, nT, nU, o, eW, nV int32
	var nW, bt, eX, nX, nY, nZ, eY, n0, n1, n2, eZ, n3, n4, n5, n6, z int32
	var n7, n8, n9, e0, oa, ob, oc, od, oe, of, og, oh, Q, oi, oj, ok int32
	var ol, R, bu, e1, S, s, T, om, ay, on, oo, op, oq, e2, or, os int32
	var bv, e3, bw, ot, e4, ou, ov, ow, e5, bx, p, ox, oy, oz, az, by int32
	var bz, oA, aA, e6, U, oB, bA, bB, e7, e8, A, aB, oC, oD, e9, B int32
	var oE, oF, n, oG, fa, oH, oI, oJ, oK, oL, fb, oM, oN, V, oO, fc int32
	var oP, oQ, oR, aC, W, oS, fd, oT, oU, X, Y, oV, oW, oX, fe, oY int32
	var oZ, aD, o0, o1, o2, o3, o4, aE, o5, o6, o7, o8, ff, o9, pa, C int32
	var fg, fh, fi, bC, fj, pb, pc, pd, Z, bD, fk, pe, fl, pf, pg, ph int32
	var aF, fm, fn, pi, fo, pj, fp, aG, fq, pk, pl, pm, pn, po, fr, bE int32
	var pp, fs, bF, h, ft, D, bG, t, bH, bI, bJ, bK, fu, pq, pr, ps int32
	var pt, pu, fv, pv, pw, px, py, pz, pA, pB, fw, pC, pD, fx, fy, pE int32
	var pF, fz, fA, pG, pH, pI, pJ, bL, aH, pK, pL, fB, pM, pN, pO, pP int32
	var pQ, fC, fD, pR, pS, pT, pU, pV, pW, aI, d, pX, pY, u, fE, pZ int32
	var p0, p1, p2, p3, fF, fG, p4, p5, p6, p7, fH, fI, p8, p9, qa, qb int32
	var qc, fJ, aa, fK, bM, E, fL, qd, fM, qe, fN, qf, qg, fO, qh, qi int32
	var qj, qk, bN, bO, bP, bQ, ql, bR, fP, fQ, qm, fR, bS, qn, qo, qp int32
	var qq, fS, aJ, qr, qs, qt, qu, qv, qw, q, qx, qy, fT, fU, qz, fV int32
	var ab, bT, F, bU, qA, fW, qB, fX, ac, ad, qC, qD, bV, bW, aK, qE int32
	var qF, fY, qG, qH, qI, fZ, qJ, f0, bX, bY, bZ, aL, b0, qK, f1, qL int32
	var qM, b1, qN, b2, qO, qP, qQ, f2, qR, f3, qS, qT, b3, qU, qV, f4 int32
	var qW, f5, f6, qX, f7, aM, aN, qY, qZ, b4, aO, b5, b6, q0, f8, q1 int32
	var q2, q3, f9, aP, q4, ga, q5, q6, q7, gb, q8, q9, ra, rb, gc, rc int32
	var gd, rd, re, rf, ge, gf, gg, rg, rh, b7, G, ae, b8, ri, b9, rj int32
	var gh, rk, gi, rl, gj, rm, gk, rn, ro, gl, ca, rp, rq, rr, rs, rt int32
	var gm, ru, gn, rv, gp, gq, aQ, gr, af, gs, gt, gu, gv, rw, cb, cc int32
	var aR, cd, rx, ce, ry, gw, rz, gx, rA, gy, rB, rC, rD, gz, rE, rF int32
	var rG, rH, rI, rJ, rK, gA, gB, rL, gC, rM, gD, rN, gE, rO, rP, cf int32
	var gF, rQ, rR, rS, gG, cg, rT, gH, rU, rV, rW, gI, rX, rY, ch, ci int32
	var rZ, r0, gJ, r1, gK, r2, gL, r3, gM, gN, r4, r5, r6, gO, r7, gP int32
	var r8, r9, sa, sb, sc, sd, gQ, se, sf, gR, sg, sh, gS, si, sj, sk int32
	var sl, sm, gT, sn, so, gU, gV, sp, gW, sq, gX, sr, ss, st, su, sv int32
	var gY, sw, sx, sy, gZ, sz, sA, sB, sC, sD, g0, sE, g1, sF, g2, sG int32
	var g3, sH, g4, g5, sI, g6, g7, sJ, sK, sL, g8, g9, sM, ha, sN, hb int32
	var sO, sP int32
	var sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hl, hz, hY, h7, ia, ig, ip, iu, ix, ja, jk, jm, jr, jA, jL, j4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kv, kK, k3, lf, lj, lC, lF, lK, lS, lV, lY, l3, mp, mC, mH, mO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nX, n0, n3, or, oH, pm, px, pH, p0, qc, qv, rG, rJ, rR, si, sA
	e = 0
	hc = *(*int32)(unsafe.Add(a, _consts[6]))
	hd = m.G0
	c = hd - 128
	m.G0 = c
	he = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if he&65534 == 64 {
		goto aj
	}
	cj = 4
ak:
	hf = *(*int32)(unsafe.Add(a, uint32(l1+cj)))
	*(*int32)(unsafe.Add(a, _consts[7])) = hf
	hg = *(*int32)(unsafe.Add(a, _consts[8]))
	if hg != 0 {
		goto al
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch v - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto n
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		goto aq
	case 10, 11:
		goto ar
	case 12, 13:
		goto as
	case 14, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37:
		goto o
	case 15:
		goto at
	case 16:
		goto au
	case 17:
		goto av
	case 18:
		goto aw
	case 19:
		goto ax
	case 35:
		goto ay
	default:
	}
	switch v - 256 {
	case 0:
		goto n
	case 1:
		goto az
	case 2, 6, 20, 21, 22, 23, 24, 25, 26:
		goto o
	case 3, 4:
		goto aA
	case 5:
		goto aB
	case 7, 8:
		goto aC
	case 9:
		goto aD
	case 10:
		goto aE
	case 11:
		goto aF
	case 12:
		goto aG
	case 13:
		goto aH
	case 14, 15:
		goto aI
	case 16, 17:
		goto aJ
	case 18:
		goto aK
	case 19:
		goto aL
	case 27:
		goto aM
	default:
	}
	switch v + -64 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2, 4, 6, 7:
		goto o
	case 3:
		goto aP
	case 5, 8:
		goto aQ
	default:
	}
	switch v - 768 {
	case 0, 1, 2:
		goto n
	case 3:
		goto aR
	default:
	}
	switch v - 129 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
	m.StepsLeft = b - 1
	sk = Fn4791(m, l0+8, l1)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if sk != 0 {
		goto aU
	}
	gT = 0
	m.StepsLeft = b - 1
	sn = Fn4831(m, l0, 157, gT, gT)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(sn)+4)) = 1
b:
	m.G0 = c + 128
	m.StepsLeft = b - 1
	Fn4882(m, hc, l0, l1)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	m.StepsLeft = b
	return
aj:
	cj = 20
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4902(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
B:
	gY = c + 56
	m.StepsLeft = b - 1
	Fn4814(m, gY, as)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sx = Fn4840(m, 43, gY, 0)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	gZ = c + 32
	m.StepsLeft = b - 1
	Fn4814(m, gZ, ar)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sA = Fn4831(m, l0, 31, gZ, 0)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sC = Fn4838(m, 0)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[9]))
	sE = *(*int32)(unsafe.Add(a, uint32(g0)+68))
	g1 = sE + sx*28
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+24)))
	if sF == 42 {
		goto aV
	}
	g2 = 8
aW:
	sG = *(*int32)(unsafe.Add(a, uint32(g0)+64))
	*(*int32)(unsafe.Add(a, uint32(g1+g2))) = sG
	g3 = c + 8
	m.StepsLeft = b - 1
	Fn4814(m, g3, kS)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	g4 = 0
	m.StepsLeft = b - 1
	g5 = Fn4831(m, g4, 31, g3, g4)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(g5)+27)) = uint8(g6)
	g7 = l0 + 8
	if g6 == 1 {
		goto aX
	}
	sL = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = sL
aY:
	*(*int32)(unsafe.Add(a, uint32(g5)+12)) = g8
	g9 = *(*int32)(unsafe.Add(a, _consts[9]))
	sM = *(*int32)(unsafe.Add(a, uint32(g9)+68))
	ha = sM + sC*28
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+24)))
	if sN == 42 {
		goto aZ
	}
	hb = 8
a0:
	sO = *(*int32)(unsafe.Add(a, uint32(g9)+64))
	*(*int32)(unsafe.Add(a, uint32(ha+hb))) = sO
	goto b
C:
	gV = *(*int32)(unsafe.Add(a, _consts[9]))
	sp = *(*int32)(unsafe.Add(a, uint32(gV)+68))
	gW = sp + gU*28
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+24)))
	if sq == 42 {
		goto a1
	}
	gX = 8
a2:
	sr = *(*int32)(unsafe.Add(a, uint32(gV)+64))
	*(*int32)(unsafe.Add(a, uint32(gW+gX))) = sr
	ss = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn4563(m, ss)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	su = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn4975(m, su)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ls
	goto b
aQ:
	m.StepsLeft = b - 1
	si = Fn4800(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	goto b
aM:
	gQ = c + 104
	se = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, gQ, se)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	gR = 0
	m.StepsLeft = b - 1
	sg = Fn4776(m, gR, 108, gQ, gR)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(sg)+16)) = gS
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gS)
	goto b
ay:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	qx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, c+104, qx)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, _consts[9]))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	*(*int32)(unsafe.Add(a, uint32(fT)+44)) = fU + 1
	qz = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(qz)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = q + 12
	bT = fV
	F = e
	bU = ab
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT != 0 {
		goto a4
	}
	ac = fV
	ad = e
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qC = base.B2i32(uint32(ac) <= uint32(ad))
	if uint32(ac) <= uint32(ad) {
		f0 = ac
		goto D
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ab+ad<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(qD)+8))
	if bV != 0 {
		goto a6
	}
	fZ = ac
a7:
	ac = fZ
	ad = ad + 1
	goto a5
o:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	s2 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s4
	goto b
a8:
	m.StepsLeft = b - 1
	qv = Fn4831(m, l0, 52, c+104, 0)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	goto b
a9:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8444941, 0)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8464901, 0)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8529462, 0)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	bR = c + 112
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+8)))
	if fP == 10 {
		goto bd
	}
	fR = bR
	bS = fP
be:
	switch bS {
	case 0:
		fS = 8510066
		goto E
	default:
	case 2:
		goto bf
	case 3:
		goto bg
	case 8:
		goto bh
	}
	m.StepsLeft = b - 1
	qq = Fn667(m, bS)
	a = m.M
	b = m.StepsLeft
	aJ = qq
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8457024, c)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	po = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(po)
	fr = c + 88
	bE = c + 112
	pp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fs = -1
	bF = e
	h = e
	ft = pp
	D = fs
	bG = l1 + 12
	t = fs
	bH = e
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bF) < uint32(ft) {
		goto bj
	}
	if h == 0 {
		goto bk
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pS != 1 {
		goto bl
	}
	pT = *(*int32)(unsafe.Add(a, _consts[9]))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+68))
	m.StepsLeft = b - 1
	pV = Fn4924(m, pU+t*28, l0, h, c+80)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	aI = h + 1
	d = pV
bm:
	pX = *(*int32)(unsafe.Add(a, _consts[9]))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+68))
	u = pY + D*28
	switch aI - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aI
	qb = 56
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(qb)
	m.StepsLeft = b - 1
	Fn4849(m, l0, d)
	a = m.M
	b = m.StepsLeft
	qc = 12715476
	fJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(fJ)+44))
	*(*int32)(unsafe.Add(a, uint32(fJ)+44)) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	fK = *(*int32)(unsafe.Add(a, _consts[9]))
	bM = int32(uint32(aI<<2+15) >> 4)
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bM) <= 1 {
		goto bq
	}
	qg = *(*int32)(unsafe.Add(a, uint32(fK)+44))
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(fK)+44)) = qg + fO
	bM = bM - fO
	goto bp
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	o5 = Fn4796(m, l0+8, aE)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	if o5 != 0 {
		goto br
	}
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if o8 == 64 {
		goto bs
	}
	fq = c + 104
	m.StepsLeft = b - 1
	Fn4814(m, fq, aE)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if pl == 1 {
		goto bc
	}
	m.StepsLeft = b - 1
	pm = Fn4831(m, l0, 157, fq, 0)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto b
am:
	m.StepsLeft = b - 1
	Fn4897(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto b
aO:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if o0&64 == 0 {
		goto bt
	}
bu:
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	Fn4900(m, l0, aD, int32(uint32(o2&2048)>>11), 0)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	goto b
az:
	m.StepsLeft = b - 1
	Fn4896(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto b
aS:
	Q = l0 + 8
	m.StepsLeft = b - 1
	oi = Fn4790(m, Q, l1)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if oi != 0 {
		goto bv
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = e
	bu = l1 + 12
	e1 = ol
	S = -1
	s = 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) < uint32(e1) {
		goto bx
	}
	if s&1 != 0 {
		goto b
	}
	oW = *(*int32)(unsafe.Add(a, _consts[9]))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+68))
	fe = oX + S*28
	oY = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	*(*int32)(unsafe.Add(a, uint32(fe)+16)) = oY | 2
	goto b
aE:
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8602233, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	n8 = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+26)) = uint8(n8)
	sZ = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = sZ
	n9 = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(n9)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = z
	e0 = c + 104
	m.StepsLeft = b - 1
	oa = Fn578(m, e0)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oc = Fn591(m, 128, n5)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oe = Fn583(m, 516, oa, oc)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4814(m, l0, oe)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, e0)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto b
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eX = 0
	m.StepsLeft = b - 1
	nX = Fn4831(m, c+104, 57, eX, eX)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	nZ = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if nZ == 256 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn4814(m, l0, bt)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
bz:
	eZ = 0
	m.StepsLeft = b - 1
	n3 = Fn4776(m, eZ, 58, c+104, eZ)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto b
aC:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32(eF-512) < 4)|base.B2i32(eF == 256) == 0 {
		goto bA
	}
	aw = 0
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if ne != 256 {
		O = aw
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if nf != 64 {
		O = aw
		goto h
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	if ng != 6 {
		O = aw
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	if nh != 7 {
		O = aw
		goto h
	}
	m.StepsLeft = b - 1
	ni = Fn10583(m, eH+16, 8626981, 7)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(ni == 0)
h:
	if O != 0 {
		goto bB
	}
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if nl == 512 {
		goto bC
	}
	eJ = 0
bD:
	if eJ != 0 {
		goto bE
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	nw = Fn4894(m, nv)
	a = m.M
	b = m.StepsLeft
	if nw != 0 {
		goto bF
	}
bG:
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch nz - 512 {
	case 0:
		goto bH
	case 1, 2:
		goto bI
	case 3:
		goto bJ
	default:
	}
	ax = 0
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if nA != 256 {
		P = ax
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if nB != 64 {
		P = ax
		goto i
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if nC != 6 {
		P = ax
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	nD = *(*int32)(unsafe.Add(a, _consts[13]))
	bs = *(*int32)(unsafe.Add(a, uint32(nD)+88))
	if br == bs {
		goto bK
	}
	eL = *(*int32)(unsafe.Add(a, uint32(br)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if eL != nE {
		P = ax
		goto i
	}
	eM = 16
	m.StepsLeft = b - 1
	nF = Fn10583(m, br+eM, bs+eM, eL)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(nF == 0)
i:
	eN = P
bL:
	if eN != 0 {
		goto bM
	}
	eQ = c + 104
	m.StepsLeft = b - 1
	nJ = Fn4816(m, eQ, f, 3)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	if nJ == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	eR = Fn4823(m, l0, f, 3, 0)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = 114
	*(*uint8)(unsafe.Add(a, uint32(eR)+24)) = uint8(nO)
	o = eR
f:
	eW = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+27)) = uint8(eW)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(eW)
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nV == 264 {
		goto b
	}
	nW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = nW | 1
	goto b
aG:
	m3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4918(m)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	eE = c + 104
	m.StepsLeft = b - 1
	Fn4814(m, eE, m3)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m6 = Fn4831(m, l0, 73, eE, 0)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(m6)+16)) = m8
	m.StepsLeft = b - 1
	Fn4919(m)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto b
au:
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eA = c + 104
	mR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, eA, mR)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if mT == 1 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn4892(m, c+80, mQ, 896)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4831(m, l0, 138, c+104, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if eB == 1 {
		goto bP
	}
	*(*uint8)(unsafe.Add(a, uint32(N)+26)) = uint8(eB)
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = m2
	goto b
aK:
	mJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4869(m)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, _consts[9]))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL)+5)))
	if mM&16 != 0 {
		goto ba
	}
	ez = c + 104
	m.StepsLeft = b - 1
	Fn4814(m, ez, mJ)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mO = Fn4831(m, l0, 166, ez, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto b
av:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mv = *(*int32)(unsafe.Add(a, _consts[9]))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	m.StepsLeft = b - 1
	Fn4869(m)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if eu != 0 {
		goto bQ
	}
	bn = 0
bR:
	if r != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	mH = Fn4831(m, l0, 160, 0, bn)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto b
aF:
	es = c + 104
	mr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, es, mr)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	et = 0
	m.StepsLeft = b - 1
	mt = Fn4776(m, et, 136, es, et)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(mt)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bm)
	goto b
ax:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ls = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4821(m, i)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	at = 0
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lu != 256 {
		L = at
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if lv != 64 {
		L = at
		goto j
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	if lw != 6 {
		L = at
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	lx = *(*int32)(unsafe.Add(a, _consts[13]))
	bh = *(*int32)(unsafe.Add(a, uint32(lx)+88))
	if bg == bh {
		goto bT
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if d6 != ly {
		L = at
		goto j
	}
	d7 = 16
	m.StepsLeft = b - 1
	lz = Fn10583(m, bg+d7, bh+d7, d6)
	a = m.M
	b = m.StepsLeft
	L = base.B2i32(lz == 0)
j:
	d8 = L
bU:
	if d8 != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	d9 = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = d9
	ea = 0
	m.StepsLeft = b - 1
	Fn4504(m, d9, ea, 2813, ea)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	eb = c + 104
	m.StepsLeft = b - 1
	lC = Fn4829(m, eb, i, 3, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, _consts[9]))
	ec = *(*int32)(unsafe.Add(a, uint32(lE)+64))
	m.StepsLeft = b - 1
	lF = Fn4831(m, l0, 169, eb, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lH == 512 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn4814(m, c+56, d5)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
bW:
	*(*int32)(unsafe.Add(a, _consts[8])) = 2
	m.StepsLeft = b - 1
	lK = Fn4829(m, c+80, i, 1, 0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[9]))
	lM = *(*int32)(unsafe.Add(a, uint32(ed)+64))
	lN = *(*int32)(unsafe.Add(a, uint32(ed)+68))
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lO == 512 {
		goto bX
	}
	ee = 0
bY:
	if ee != 0 {
		goto bZ
	}
	y = lN + lM*28
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch lR - 512 {
	case 0:
		goto b0
	case 1, 2:
		goto b1
	case 3:
		goto b2
	default:
	}
bZ:
	m.StepsLeft = b - 1
	lS = Fn4831(m, c+32, 22, c+80, c+56)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
q:
	ei = 0
	m.StepsLeft = b - 1
	ej = Fn4831(m, ei, 31, c+32, ei)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(ej)+27)) = uint8(ek)
	el = l0 + 8
	if ek == 1 {
		goto b3
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = l8
b4:
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = em
	bi = *(*int32)(unsafe.Add(a, _consts[10]))
	l9 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	mb = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	bj = mb
	au = ma
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		gU = ec
		goto C
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	if mc == 0 {
		goto b6
	}
	md = *(*int32)(unsafe.Add(a, uint32(au)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	switch me - 2 {
	case 0, 2:
		goto b7
	default:
	}
b6:
	bj = bj - 1
	au = au + (l9<<1&8 ^ 24)
	goto b5
aw:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dX = c + 104
	le = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	lf = Fn4829(m, dX, le, 3, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, _consts[9]))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+64))
	m.StepsLeft = b - 1
	lj = Fn4831(m, l0, 169, dX, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	dY = c + 80
	m.StepsLeft = b - 1
	Fn4814(m, dY, ld)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	dZ = 0
	m.StepsLeft = b - 1
	d0 = Fn4831(m, dZ, 31, dY, dZ)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(d0)+27)) = uint8(d1)
	d2 = l0 + 8
	if d1 == 1 {
		goto b8
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = lp
b9:
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[9]))
	lq = *(*int32)(unsafe.Add(a, uint32(d4)+68))
	lr = *(*int32)(unsafe.Add(a, uint32(d4)+64))
	*(*int32)(unsafe.Add(a, uint32(lq+li*28)+8)) = lr
	goto b
aR:
	kS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if kT != 771 {
		goto F
	}
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(as)+2)))
	if kU == 1 {
		goto F
	}
	kV = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if kV != 0 {
		goto ca
	}
	if ar == 0 {
		goto r
	}
	dM = 8613656
cb:
	m.StepsLeft = b - 1
	Fn4464(m, 64, dM, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	goto B
aB:
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, c+104, kM)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if dL == 18 {
		goto a8
	}
	if dL == 1 {
		goto cc
	}
	m.StepsLeft = b - 1
	kP = Fn4831(m, l0, 51, c+104, 0)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(kP)+16)) = kR
	goto b
aI:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4821(m, K)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	switch ky - 513 {
	case 0, 1:
		goto cd
	case 2:
		goto ce
	default:
	}
	m.StepsLeft = b - 1
	be = Fn4829(m, c+104, K, 2, 0)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if be == 0 {
		goto G
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(be)+24)))
	if kI != 87 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = 4
G:
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kJ == 270 {
		goto cf
	}
	dK = 35
cg:
	m.StepsLeft = b - 1
	kK = Fn4831(m, l0, dK, c+104, 0)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto b
aJ:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4821(m, J)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	switch kn - 513 {
	case 0, 1:
		goto ch
	case 2:
		goto ci
	default:
	}
	m.StepsLeft = b - 1
	bd = Fn4829(m, c+104, J, 2, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if bd == 0 {
		goto H
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+24)))
	if kt != 87 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = 4
H:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ku == 272 {
		goto cj
	}
	dE = 37
ck:
	m.StepsLeft = b - 1
	kv = Fn4831(m, l0, dE, c+104, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto b
as:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, c+104, jN)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jP == 1 {
		goto cl
	}
	j7 = *(*int32)(unsafe.Add(a, _consts[9]))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+64))
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if j9 == 524 {
		goto cm
	}
	do = 47
cn:
	m.StepsLeft = b - 1
	aq = Fn4776(m, 0, do, c+104, 0)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if kb == 2 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn10726(m, l0, aq, 2)
	a = m.M
	b = m.StepsLeft
cp:
	dq = c + 80
	m.StepsLeft = b - 1
	Fn4814(m, dq, di)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	dr = 0
	m.StepsLeft = b - 1
	ds = Fn4776(m, dr, 52, dq, dr)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(ds)+27)) = uint8(dt)
	du = l0 + 8
	if dt == 1 {
		goto cq
	}
	ki = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = ki
cr:
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = dv
	dw = *(*int32)(unsafe.Add(a, _consts[9]))
	kj = *(*int32)(unsafe.Add(a, uint32(dw)+68))
	dx = kj + j8*28
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+24)))
	if kk == 42 {
		goto cs
	}
	dy = 8
ct:
	kl = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	*(*int32)(unsafe.Add(a, uint32(dx+dy))) = kl
	goto b
aA:
	jC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, c+104, jC)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jE != 1 {
		goto I
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	df = c + 112
	m.StepsLeft = b - 1
	jG = Fn4789(m, l0+8, jF, df)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG == 0 {
		goto I
	}
	jI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jI)
	m.StepsLeft = b - 1
	Fn4647(m, df)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto b
aH:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, c+104, jt)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jv != 1 {
		goto J
	}
	de = c + 112
	m.StepsLeft = b - 1
	jw = Fn4788(m, l0+8, dd, de)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if jw == 0 {
		goto J
	}
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jy)
	m.StepsLeft = b - 1
	Fn4647(m, de)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto b
ar:
	jc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, c+104, jd)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4814(m, c+80, jc)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jg != 1 {
		goto K
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if jh != 1 {
		goto K
	}
	ji = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ji)
	db = l0 + 8
	ba = c + 88
	bb = c + 112
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if jj == 522 {
		goto cu
	}
	m.StepsLeft = b - 1
	jm = Fn4715(m, db, ba, bb)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
cv:
	m.StepsLeft = b - 1
	Fn4647(m, bb)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, ba)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto b
aq:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, c+104, iG)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4814(m, c+80, iF)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if iJ != 1 {
		goto s
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if iK != 1 {
		goto s
	}
	c0 = c + 112
	c1 = c + 88
	m.StepsLeft = b - 1
	iL = Fn4787(m, l0+8, l, c0, c1)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		goto s
	}
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iN)
	m.StepsLeft = b - 1
	Fn4647(m, c0)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c1)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto b
ap:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4821(m, k)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if h2 == 512 {
		goto cw
	}
	cR = 0
cx:
	if cR != 0 {
		goto cy
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	switch h5 - 512 {
	case 0:
		goto cz
	case 1, 2:
		goto cA
	case 3:
		goto cB
	default:
	}
cy:
	h6 = *(*int32)(unsafe.Add(a, _consts[14]))
	cS = c + 104
	m.StepsLeft = b - 1
	h7 = Fn4883(m, cS, k, 2, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	cT = c + 80
	m.StepsLeft = b - 1
	Fn4814(m, cT, an)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ia = Fn4884(m, h6)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ic = Fn4831(m, l0, 26, cS, cT)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ic)+16)) = am
	goto b
at:
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if hq == 71 {
		goto cC
	}
	m.StepsLeft = b - 1
	Fn4892(m, c+104, aT, 512)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
cD:
	cn = 0
	m.StepsLeft = b - 1
	w = Fn4831(m, l0, 68, cn, cn)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4901(m, w, c+104)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(w)+25)))
	if co == 1 {
		goto cE
	}
	cr = co
cF:
	switch cr & 255 {
	case 0:
		goto cG
	case 1:
		goto cH
	default:
		g = e
	}
c:
	cQ = c + 80
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	hY = Fn4908(m, cQ, hp, g, hX, 0)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4843(m, cQ)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto b
ao:
	m.StepsLeft = b - 1
	Fn4850(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto b
an:
	cm = 0
	m.StepsLeft = b - 1
	Fn4851(m, l0, l1, cm, cm)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto b
n:
	cl = 0
	m.StepsLeft = b - 1
	hl = Fn4829(m, l0, l1, cl, cl)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto b
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hi
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	if ck&65280 != 0 {
		goto cI
	}
cJ:
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hk)
	goto b
cI:
	hj = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = hj + 1
	goto cJ
cC:
	m.StepsLeft = b - 1
	Fn4802(m, c+104, aT, 0)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto cD
L:
	hQ = *(*int32)(unsafe.Add(a, uint32(ai)+240))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+64))
	if hR != 2739 {
		g = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(ai)+188))
	if H == 0 {
		g = e
		goto c
	}
	aj = 1
	cM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cM&aj != 0 {
		al = aj
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	if cN == ak {
		al = aj
		goto t
	}
	if cM&4 != 0 {
		goto u
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+16)))
	if hS&8 == 0 {
		goto u
	}
	if ak != 0 {
		goto cK
	}
cL:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cO != 0 {
		goto cM
	}
	cP = H
cN:
	hU = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	m.StepsLeft = b - 1
	hV = Fn4420(m, hU, ak)
	a = m.M
	b = m.StepsLeft
	if hV != 0 {
		al = aj
		goto t
	}
u:
	al = 0
t:
	if al == 0 {
		g = e
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ai)+188))
	g = hW
	goto c
M:
	cL = *(*int32)(unsafe.Add(a, _consts[15]))
	if cL == 0 {
		g = e
		goto c
	}
	ai = cL
	goto L
cG:
	hM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if hM&15 != 1 {
		g = e
		goto c
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a7 == a6 {
		a8 = a6
		goto N
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+6)))
	if hN&64 != 0 {
		a8 = a6
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	if cJ == 0 {
		goto cO
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+16)))
	a8 = base.B2i32(hP&2 == 0)
N:
	cK = a8
cP:
	if cK == 0 {
		g = e
		goto c
	}
	goto M
cH:
	cs = *(*int32)(unsafe.Add(a, _consts[16]))
	hw = *(*int32)(unsafe.Add(a, _consts[9]))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+124))
	hy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int32)(unsafe.Add(a, uint32(hx+hy<<4)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ct == 0 {
		goto cQ
	}
	aU = ct
cR:
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aV+(hB|aU)<<2)))
	if cu == -1 {
		goto O
	}
	aW = cu + aV
	cv = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if cv == j {
		aY = aW
		goto P
	}
	ag = aW
	ah = cv
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if base.B2i32(ah == 0)|base.B2i32(hC != aU) != 0 {
		goto Q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cw != hD {
		goto Q
	}
	m.StepsLeft = b - 1
	hE = Fn10583(m, ah+16, j+16, cw)
	a = m.M
	b = m.StepsLeft
	if hE == 0 {
		aY = ag
		goto P
	}
Q:
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cx == -1 {
		goto O
	}
	aX = cx + aV
	cy = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if cy != j {
		ag = aX
		ah = cy
		goto cS
	}
	aY = aX
P:
	aZ = aY
cT:
	if aZ != 0 {
		goto cU
	}
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	if cC == 0 {
		g = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if x != hJ {
		g = e
		goto c
	}
	cE = 16
	cF = cD + cE
	cG = j + cE
	if cF == cG {
		goto cV
	}
	a1 = cF
	a2 = cG
	a3 = x
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 0 {
		goto cX
	}
	a4 = 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[17]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[17]))))
	if cH == cI {
		a1 = a1 + a4
		a2 = a2 + a4
		a3 = a3 - a4
		goto cW
	}
	a5 = cH - cI
R:
	if a5 == 0 {
		goto M
	}
	g = e
	goto c
cE:
	cp = *(*int32)(unsafe.Add(a, _consts[9]))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	*(*int32)(unsafe.Add(a, uint32(cp)+56)) = cq + 4
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cq
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+25)))
	cr = hv
	goto cF
cQ:
	m.StepsLeft = b - 1
	hz = Fn4485(m, j)
	a = m.M
	b = m.StepsLeft
	hA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = hA
	goto cR
O:
	aZ = 0
	goto cT
cU:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hF = *(*int32)(unsafe.Add(a, _consts[9]))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+104))
	cz = *(*int32)(unsafe.Add(a, _consts[18]))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if hH == 1 {
		goto cY
	}
	if cz&8192 != 0 {
		goto cZ
	}
	cA = 0
c0:
	cB = cA
c1:
	if cB == 0 {
		ai = a0
		goto L
	}
	g = e
	goto c
cY:
	cB = int32(uint32(cz&16) >> 4)
	goto c1
cZ:
	hI = *(*int32)(unsafe.Add(a, uint32(a0)+320))
	cA = base.B2i32(hI != hG)
	goto c0
cV:
	a5 = 0
	goto R
cX:
	a5 = base.B2i32(uint32(x) < uint32(x)) - base.B2i32(uint32(x) < uint32(x))
	goto R
cO:
	hO = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	cK = base.B2i32(hO != 0)
	goto cP
cK:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if hT&8 == 0 {
		goto u
	}
	goto cL
cM:
	cP = cO
	goto cN
cA:
	iw = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	ix = Fn4887(m, l0, k, 2)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	cY = c + 80
	m.StepsLeft = b - 1
	Fn4814(m, cY, an)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn4884(m, iw)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	iB = 28
	*(*uint8)(unsafe.Add(a, uint32(ap)+24)) = uint8(iB)
	cZ = 2
	*(*uint8)(unsafe.Add(a, uint32(ap)+27)) = uint8(cZ)
	iC = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = am
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cZ)
	m.StepsLeft = b - 1
	iD = Fn4854(m, cY)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+16)) = iC
	goto b
cz:
	io = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	ip = Fn4885(m, l0, k, 2, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	cW = c + 80
	m.StepsLeft = b - 1
	Fn4886(m, cW, an, k)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn4884(m, io)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	cX = 2
	*(*uint8)(unsafe.Add(a, uint32(a9)+27)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = am
	it = 27
	*(*uint8)(unsafe.Add(a, uint32(a9)+24)) = uint8(it)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cX)
	m.StepsLeft = b - 1
	iu = Fn4854(m, cW)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto b
cB:
	ie = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	ig = Fn4883(m, l0, k, 2, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	cU = c + 80
	m.StepsLeft = b - 1
	Fn4814(m, cU, an)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn4884(m, ie)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = 29
	*(*uint8)(unsafe.Add(a, uint32(ao)+24)) = uint8(ik)
	cV = 2
	*(*uint8)(unsafe.Add(a, uint32(ao)+27)) = uint8(cV)
	il = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = am
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cV)
	m.StepsLeft = b - 1
	im = Fn4854(m, cU)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(im)+16)) = il
	goto b
cw:
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	h4 = Fn4888(m, h3)
	a = m.M
	b = m.StepsLeft
	cR = h4
	goto cx
s:
	if l&65534 == 16 {
		goto c2
	}
	if l != 8 {
		I = l
		goto k
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if iY != 1 {
		goto v
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch iZ - 6 {
	case 0:
		goto v
	case 1:
		goto c3
	default:
	}
	m.StepsLeft = b - 1
	Fn4664(m, c+112)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
v:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if i3 != 1 {
		goto w
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch i4 - 6 {
	case 0:
		goto w
	case 1:
		goto c4
	default:
	}
	m.StepsLeft = b - 1
	Fn4664(m, c+88)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
w:
	c8 = 8
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if i8 == 1 {
		goto c5
	}
	c9 = c8
c6:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if i9 != 1 {
		goto c7
	}
	da = c9
c8:
	I = da
k:
	m.StepsLeft = b - 1
	ja = Fn4831(m, l0, I&255, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto b
c2:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if iQ == 1 {
		goto c9
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if iU != 1 {
		I = l
		goto k
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if uint32((iV-4)&255) < 253 {
		I = l
		goto k
	}
	m.StepsLeft = b - 1
	iW = Fn4831(m, l0, 123, c+104, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if l == 16 {
		goto da
	}
	c5 = int32(int64(int32(-1)<<(uint(c4)%32)) + int64(int32(1022)))
db:
	*(*int32)(unsafe.Add(a, uint32(iW)+16)) = c5
	goto b
c9:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if uint32((iR-4)&255) < 253 {
		I = l
		goto k
	}
	m.StepsLeft = b - 1
	iS = Fn4831(m, l0, 123, c+80, 0)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if l == 16 {
		goto dc
	}
	c3 = int32(int64(int32(-1)<<(uint(c2)%32)) + int64(int32(1022)))
dd:
	*(*int32)(unsafe.Add(a, uint32(iS)+16)) = c3
	goto b
dc:
	c3 = int32(1) << (uint(c2) % 32)
	goto dd
da:
	c5 = int32(1) << (uint(c4) % 32)
	goto db
c3:
	c6 = c + 104
	m.StepsLeft = b - 1
	i0 = Fn4831(m, c6, 51, c6, 0)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i0)+16)) = 6
	goto v
c4:
	c7 = c + 80
	m.StepsLeft = b - 1
	i5 = Fn4831(m, c7, 51, c7, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i5)+16)) = 6
	goto w
c5:
	c9 = 53
	goto c6
c7:
	da = c8
	goto c8
K:
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if jq == 522 {
		goto de
	}
	dc = 21
df:
	m.StepsLeft = b - 1
	jr = Fn4831(m, l0, dc, c+80, c+104)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto b
cu:
	m.StepsLeft = b - 1
	jk = Fn4714(m, db, ba, bb)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto cv
de:
	dc = 20
	goto df
J:
	m.StepsLeft = b - 1
	jA = Fn4831(m, l0, dd&255, c+104, 0)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(dg)
	if jK == 259 {
		goto dg
	}
	dh = -1
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dh
	m.StepsLeft = b - 1
	jL = Fn4831(m, l0, 3, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto b
dg:
	dh = dg
	goto dh
cl:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dj == 524 {
		goto di
	}
	dk = dj
dj:
	if dk&65535 != 525 {
		goto S
	}
	m.StepsLeft = b - 1
	jT = Fn4685(m, c+112)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if jT == 0 {
		goto S
	}
dk:
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jV)
	m.StepsLeft = b - 1
	jW = Fn4685(m, c+112)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW != 0 {
		goto dl
	}
	dl = 2
dm:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dl
T:
	m.StepsLeft = b - 1
	Fn4647(m, c+112)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	Fn4814(m, c+80, di)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if jZ == 1 {
		goto dn
	}
	m.StepsLeft = b - 1
	j4 = Fn4831(m, l0, 52, c+80, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto T
di:
	m.StepsLeft = b - 1
	jQ = Fn4685(m, c+112)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ == 0 {
		goto dk
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dk = jS
	goto dj
dl:
	dl = 3
	goto dm
dn:
	j0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j0)
	dm = c + 88
	m.StepsLeft = b - 1
	j1 = Fn4685(m, dm)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if j1 != 0 {
		goto do
	}
	dn = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dn
	m.StepsLeft = b - 1
	Fn4647(m, dm)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto T
do:
	dn = 3
	goto dp
cm:
	do = 46
	goto cn
co:
	dp = 2
	*(*uint8)(unsafe.Add(a, uint32(aq)+27)) = uint8(dp)
	kc = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = kc
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dp)
	kd = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kd
	goto cp
cq:
	m.StepsLeft = b - 1
	kg = Fn4778(m, du)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	dv = kg
	goto cr
cs:
	dy = 4
	goto ct
ci:
	bc = 0
	m.StepsLeft = b - 1
	dC = Fn4826(m, bc, J, 2, bc, bc)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kr == 272 {
		goto dq
	}
	dD = 41
dr:
	*(*uint8)(unsafe.Add(a, uint32(dC)+24)) = uint8(dD)
	m.StepsLeft = b - 1
	Fn10726(m, l0, dC, 2)
	a = m.M
	b = m.StepsLeft
	goto b
ch:
	dz = 0
	m.StepsLeft = b - 1
	dA = Fn4825(m, dz, J, 2, dz)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kp == 272 {
		goto ds
	}
	dB = -121
dt:
	*(*uint8)(unsafe.Add(a, uint32(dA)+24)) = uint8(dB)
	m.StepsLeft = b - 1
	Fn10726(m, l0, dA, 2)
	a = m.M
	b = m.StepsLeft
	goto b
ds:
	dB = -122
	goto dt
dq:
	dD = 40
	goto dr
cj:
	dE = 36
	goto ck
ce:
	dH = 0
	m.StepsLeft = b - 1
	dI = Fn4826(m, l0, K, 2, dH, dH)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	kF = 2
	*(*uint8)(unsafe.Add(a, uint32(dI)+27)) = uint8(kF)
	if kE == 270 {
		goto du
	}
	dJ = 39
dv:
	*(*uint8)(unsafe.Add(a, uint32(dI)+24)) = uint8(dJ)
	kG = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kG)
	goto b
cd:
	m.StepsLeft = b - 1
	dF = Fn4825(m, l0, K, 2, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	kB = 2
	*(*uint8)(unsafe.Add(a, uint32(dF)+27)) = uint8(kB)
	if kA == 270 {
		goto dw
	}
	dG = -123
dx:
	*(*uint8)(unsafe.Add(a, uint32(dF)+24)) = uint8(dG)
	kC = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kC)
	goto b
dw:
	dG = -124
	goto dx
du:
	dJ = 38
	goto dv
cf:
	dK = 34
	goto cg
cc:
	m.StepsLeft = b - 1
	Fn4464(m, 64, 8580070, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto b
r:
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dN = c + 104
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, dN, kZ)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[9]))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+64))
	m.StepsLeft = b - 1
	k3 = Fn4831(m, l0, 152, dN, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	dO = c + 80
	m.StepsLeft = b - 1
	Fn4814(m, dO, kY)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dP = 0
	m.StepsLeft = b - 1
	dQ = Fn4831(m, dP, 31, dO, dP)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(dQ)+27)) = uint8(dR)
	dS = l0 + 8
	if dR == 1 {
		goto dy
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = k9
dz:
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = dT
	dU = *(*int32)(unsafe.Add(a, _consts[9]))
	la = *(*int32)(unsafe.Add(a, uint32(dU)+68))
	dV = la + k2*28
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+24)))
	if lb == 42 {
		goto dA
	}
	dW = 8
dB:
	lc = *(*int32)(unsafe.Add(a, uint32(dU)+64))
	*(*int32)(unsafe.Add(a, uint32(dV+dW))) = lc
	goto b
F:
	if ar != 0 {
		goto B
	}
	goto r
ca:
	if ar != 0 {
		dM = 8613441
		goto cb
	}
	m.StepsLeft = b - 1
	Fn4464(m, 64, 8613553, 0)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto r
dy:
	m.StepsLeft = b - 1
	k7 = Fn4778(m, dS)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	dT = k7
	goto dz
dA:
	dW = 4
	goto dB
b8:
	m.StepsLeft = b - 1
	ln = Fn4778(m, d2)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d3 = ln
	goto b9
bT:
	d8 = 1
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4886(m, c+56, d5, i)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto bW
b1:
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(eh)
	l2 = 24
	*(*uint8)(unsafe.Add(a, uint32(y-4))) = uint8(l2)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eh)
	m.StepsLeft = b - 1
	l3 = Fn4854(m, c+56)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	sW = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = sY
	goto q
b0:
	eg = 2
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(eg)
	lX = 23
	*(*uint8)(unsafe.Add(a, uint32(y-4))) = uint8(lX)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eg)
	m.StepsLeft = b - 1
	lY = Fn4854(m, c+56)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = sV
	goto q
b2:
	ef = 2
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(ef)
	lU = 25
	*(*uint8)(unsafe.Add(a, uint32(y-4))) = uint8(lU)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ef)
	m.StepsLeft = b - 1
	lV = Fn4854(m, c+56)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = sS
	goto q
bX:
	lP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	lQ = Fn4888(m, lP)
	a = m.M
	b = m.StepsLeft
	ee = lQ
	goto bY
b3:
	m.StepsLeft = b - 1
	l6 = Fn4778(m, el)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	em = l6
	goto b4
b7:
	m.StepsLeft = b - 1
	mf = Fn4838(m, 0)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	mh = *(*int32)(unsafe.Add(a, uint32(en)+68))
	eo = mh + ec*28
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+24)))
	if mi == 42 {
		goto dC
	}
	ep = 8
dD:
	mj = *(*int32)(unsafe.Add(a, uint32(en)+64))
	*(*int32)(unsafe.Add(a, uint32(eo+ep))) = mj
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	mk = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	bl = mm
	av = ml
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl == 0 {
		goto dF
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(av+8))))
	if mn == 0 {
		goto U
	}
	eq = *(*int32)(unsafe.Add(a, uint32(av)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	switch mo - 2 {
	case 0, 2:
		goto dG
	default:
	}
U:
	bl = bl - 1
	av = av + (mk<<1&8 ^ 24)
	goto dE
dC:
	ep = 4
	goto dD
dF:
	gU = mf
	goto C
dG:
	er = 0
	m.StepsLeft = b - 1
	mp = Fn4776(m, er, 70, eq, er)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	goto U
bQ:
	ev = c + 80
	m.StepsLeft = b - 1
	Fn4814(m, ev, eu)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	bn = ev
	goto bR
bS:
	ew = mw & 4096
	if ew == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	mz = Fn4834(m, r)
	a = m.M
	b = m.StepsLeft
	if mz != 0 {
		goto dH
	}
	m.StepsLeft = b - 1
	mA = Fn4833(m, r)
	a = m.M
	b = m.StepsLeft
	ex = mA
dI:
	if ex == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn4828(m, r)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	ey = 1
	m.StepsLeft = b - 1
	mC = Fn4829(m, c+104, r, ey, ey)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
dJ:
	m.StepsLeft = b - 1
	mF = Fn4831(m, l0, 160, c+104, bn)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if ew == 0 {
		goto b
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if base.B2i32(uint32(bo-768) < 3)|base.B2i32(bo == 516)|base.B2i32(bo == 550) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(mF)+16)) = 1
	goto b
V:
	m.StepsLeft = b - 1
	Fn4814(m, c+104, r)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto dJ
dH:
	ex = 1
	goto dI
bO:
	m.StepsLeft = b - 1
	Fn4843(m, eA)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	mV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(mV)
	goto b
bP:
	mY = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+26)) = uint8(mY)
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	m0 = Fn4862(m, mZ)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = m0
	eC = *(*int32)(unsafe.Add(a, _consts[9]))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+56))
	*(*int32)(unsafe.Add(a, uint32(eC)+56)) = eD + 4
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = eD
	goto b
bA:
	if v == 263 {
		goto dK
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8692739, 0)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	m.StepsLeft = b - 1
	eG = Fn582(m, 269, f)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	nb = 14
	*(*uint16)(unsafe.Add(a, uint32(eG)+2)) = uint16(nb)
	m.StepsLeft = b - 1
	Fn4814(m, l0, eG)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto b
bB:
	nj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(nj)
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nk == 264 {
		goto dL
	}
	eI = 2
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eI
	goto b
dL:
	eI = 3
	goto dM
bC:
	nm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	nn = Fn4888(m, nm)
	a = m.M
	b = m.StepsLeft
	eJ = nn
	goto bD
bE:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eK == 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn4814(m, c+104, eK)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if np != 1 {
		goto W
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if nq == 6 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4664(m, c+112)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
W:
	m.StepsLeft = b - 1
	ns = Fn4831(m, l0, 114, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(ns)+16)) = base.B2i32(nu == 263) | 2
	goto b
bF:
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	ny = nx | 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ny)
	goto bG
bJ:
	eU = 0
	m.StepsLeft = b - 1
	eV = Fn4826(m, l0, f, 3, eU, eU)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = 180
	*(*uint8)(unsafe.Add(a, uint32(eV)+24)) = uint8(nU)
	o = eV
	goto f
bI:
	m.StepsLeft = b - 1
	eT = Fn4825(m, l0, f, 3, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = 148
	*(*uint8)(unsafe.Add(a, uint32(eT)+24)) = uint8(nS)
	o = eT
	goto f
bH:
	m.StepsLeft = b - 1
	eS = Fn4824(m, l0, f, 3, 0)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	nQ = 115
	*(*uint8)(unsafe.Add(a, uint32(eS)+24)) = uint8(nQ)
	o = eS
	goto f
bK:
	eN = 1
	goto bL
bM:
	eO = 0
	m.StepsLeft = b - 1
	nG = Fn4776(m, l0, 186, eO, eO)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, _consts[9]))
	nI = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = nI | 131072
	o = nG
	goto f
bN:
	m.StepsLeft = b - 1
	nL = Fn4776(m, l0, 154, eQ, 0)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	o = nL
	goto f
by:
	eY = 0
	m.StepsLeft = b - 1
	n0 = Fn4823(m, l0, bt, eY, eY)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto bz
bv:
	ok = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ok)
	goto b
bx:
	T = *(*int32)(unsafe.Add(a, uint32(bu)))
	if T == 0 {
		goto dN
	}
dO:
	ay = *(*int32)(unsafe.Add(a, uint32(T)+8))
	on = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if on == 258 {
		goto dP
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bx == 0 {
		goto dQ
	}
	p = c + 80
	m.StepsLeft = b - 1
	Fn4814(m, p, bx)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if oy != 1 {
		n = p
		goto d
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if oz != 6 {
		n = p
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+88))
	by = int32(*(*int8)(unsafe.Add(a, uint32(az)+16)))
	if 57 < by {
		n = p
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if by <= 47 {
		goto dR
	}
dS:
	aA = az + 16
	e6 = c + 104
	U = 0
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bA = base.B2i32(oB == 45)
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aA+bA))))
	if base.B2i32(bB == 48)&base.B2i32(2 <= uint32(bz)) != 0 {
		B = U
		goto e
	}
	e7 = bz - bA
	e8 = 10
	if base.B2i32(e8 < e7)|base.B2i32(e7 == e8)&base.B2i32(51 <= bB) != 0 {
		B = U
		goto e
	}
	A = bB - 48
	aB = bA + 1
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = A
	if bz == aB {
		goto dU
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aB))))
	e9 = (oD - 48) & 255
	if 9 < uint32(e9) {
		B = U
		goto e
	}
	A = A*10 + e9
	aB = aB + 1
	goto dT
dN:
	m.StepsLeft = b - 1
	Fn4464(m, 64, 8428812, 0)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto dO
g:
	oV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = R + 1
	bu = bu + 4
	e1 = oV
	S = X
	s = Y
	goto bw
dP:
	m.StepsLeft = b - 1
	Fn4814(m, c+104, ay)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if R == 0 {
		goto dV
	}
	bv = S
dW:
	e3 = 0
	m.StepsLeft = b - 1
	bw = Fn4776(m, e3, 147, c+104, e3)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(bw)+27)) = uint8(e4)
	if e4 == 1 {
		goto dX
	}
	ow = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ow
	X = bv
	Y = s
	goto g
dV:
	op = *(*int32)(unsafe.Add(a, _consts[9]))
	oq = *(*int32)(unsafe.Add(a, uint32(op)+64))
	e2 = 0
	m.StepsLeft = b - 1
	or = Fn4831(m, l0, 71, e2, e2)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	bv = oq
	goto dW
dX:
	m.StepsLeft = b - 1
	ou = Fn4778(m, Q)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ou
	X = bv
	Y = s
	goto g
d:
	if e5 != 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	Fn4814(m, c+104, ay)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
dZ:
	if R == 0 {
		goto d0
	}
	m.StepsLeft = b - 1
	V = Fn4776(m, 0, 72, c+104, n)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(V)+27)) = uint8(fc)
	if fc == 1 {
		goto d1
	}
	oR = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = oR
	aC = V
	W = S
X:
	oS = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = oS | base.B2i32(e5 != fd)
	if bx == fd {
		X = W
		Y = s
		goto g
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if oT != 1 {
		X = W
		Y = s
		goto g
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	X = W
	Y = base.B2i32(oU != 6) & s
	goto g
dQ:
	n = 0
	goto d
dR:
	if by != 45 {
		n = p
		goto d
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	if uint32((oA-58)&255) < 246 {
		n = p
		goto d
	}
	goto dS
d2:
	if B == 0 {
		n = p
		goto d
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+88)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	oF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = oF
	n = p
	goto d
e:
	goto d2
dU:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if oC == 45 {
		goto d3
	}
	if A < 0 {
		B = U
		goto e
	}
d4:
	B = 1
	goto e
d3:
	if A-1 < 0 {
		B = U
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0 - A
	goto d4
dY:
	m.StepsLeft = b - 1
	Fn4821(m, ay)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	fa = 1
	m.StepsLeft = b - 1
	oH = Fn4829(m, c+104, ay, fa, fa)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	goto dZ
d0:
	oK = *(*int32)(unsafe.Add(a, _consts[9]))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+64))
	m.StepsLeft = b - 1
	fb = Fn4831(m, l0, 71, c+104, n)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(fb)+16)) = oN << 2
	aC = fb
	W = oL
	goto X
d1:
	m.StepsLeft = b - 1
	oP = Fn4778(m, Q)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = oP
	aC = V
	W = S
	goto X
bt:
	o1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = o1 + 1
	goto bu
br:
	o7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o7)
	goto b
bs:
	ff = 0
	m.StepsLeft = b - 1
	o9 = Fn4831(m, l0, 157, ff, ff)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fh = *(*int32)(unsafe.Add(a, _consts[13]))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+260))
	bC = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	if fg == bC {
		goto d5
	}
	Z = fg
	bD = fh
d6:
	fk = *(*int32)(unsafe.Add(a, uint32(bD)+264))
	pe = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if pe == Z {
		goto d7
	}
	aF = Z
	fm = bD
d8:
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+84))
	pi = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if pi != aF {
		goto d9
	}
	fo = 16
	m.StepsLeft = b - 1
	pj = Fn4695(m, C+fo, aF, fn+fo, aF)
	a = m.M
	b = m.StepsLeft
	if pj != 0 {
		goto ea
	}
	fp = 3
eb:
	aG = fp
x:
	*(*int32)(unsafe.Add(a, uint32(o9)+4)) = aG
	goto b
d5:
	fj = 16
	m.StepsLeft = b - 1
	pb = Fn4695(m, C+fj, bC, fi+fj, bC)
	a = m.M
	b = m.StepsLeft
	if pb != 0 {
		pc = *(*int32)(unsafe.Add(a, _consts[13]))
		pd = *(*int32)(unsafe.Add(a, uint32(C)+12))
		Z = pd
		bD = pc
		goto d6
	}
	aG = 1
	goto x
d7:
	fl = 16
	m.StepsLeft = b - 1
	pf = Fn4695(m, C+fl, Z, fk+fl, Z)
	a = m.M
	b = m.StepsLeft
	if pf != 0 {
		pg = *(*int32)(unsafe.Add(a, _consts[13]))
		ph = *(*int32)(unsafe.Add(a, uint32(C)+12))
		aF = ph
		fm = pg
		goto d8
	}
	aG = 2
	goto x
d9:
	aG = 0
	goto x
ea:
	fp = 0
	goto eb
y:
	ql = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = bF + 1
	h = bN
	ft = ql
	D = bO
	bG = bG + 4
	t = bP
	bH = bQ
	goto bi
Y:
	m.StepsLeft = b - 1
	Fn4647(m, bE)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	bN = h
	bO = D
	bP = t
	bQ = bH
	goto y
bj:
	bI = *(*int32)(unsafe.Add(a, uint32(bG)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+2)))
	if bJ&3 == 0 {
		goto z
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if base.B2i32(bK != 512)&base.B2i32(bK != 256) != 0 {
		goto z
	}
	if bJ&1 != 0 {
		goto ec
	}
	if base.B2i32(bJ&2 == 0)|base.B2i32(bK != 256) != 0 {
		goto z
	}
	fu = 8597363
ed:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, fu, 0)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn4814(m, c+104, bI)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if ps == 1 {
		goto ee
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if h == 0 {
		goto ef
	}
	if fx != 1 {
		bL = D
		aH = h
		goto Z
	}
	pF = *(*int32)(unsafe.Add(a, _consts[9]))
	fz = D
	fA = pF
eg:
	pG = *(*int32)(unsafe.Add(a, uint32(fA)+68))
	m.StepsLeft = b - 1
	pH = Fn4924(m, pG+t*28, l0, h, c+80)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	pJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(pJ)
	bL = fz
	aH = h + 1
Z:
	m.StepsLeft = b - 1
	pK = Fn4921(m, l0, aH, c+104)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	bN = aH + 1
	bO = bL
	bP = t
	bQ = pK
	goto y
ec:
	fu = 8597446
	goto ed
ee:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if pt != 6 {
		goto eh
	}
ei:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+112))
	pv = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	if pv == 0 {
		goto Y
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pw == 1 {
		goto ej
	}
	pz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(pz)
	s0 = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = s0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fv
	pA = *(*int32)(unsafe.Add(a, _consts[9]))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+64))
	m.StepsLeft = b - 1
	fw = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	pD = 0
	*(*uint8)(unsafe.Add(a, uint32(fw)+24)) = uint8(pD)
	bN = h
	bO = D
	bP = pB
	bQ = fw
	goto y
eh:
	m.StepsLeft = b - 1
	Fn4664(m, bE)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto ei
ej:
	m.StepsLeft = b - 1
	px = Fn4694(m, fr, fr, bE)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto Y
ef:
	fy = *(*int32)(unsafe.Add(a, _consts[9]))
	if fx != 1 {
		pE = *(*int32)(unsafe.Add(a, uint32(fy)+64))
		bL = pE
		aH = 0
		goto Z
	}
	fz = t
	fA = fy
	goto eg
bk:
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fB)
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pM == fB {
		goto ek
	}
	pQ = *(*int32)(unsafe.Add(a, _consts[19]))
	fC = pQ
	fD = 6
el:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fC
	pR = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(pR)+64)) = t - 1
	goto b
ek:
	pN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	pP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fC = pO
	fD = pP
	goto el
bl:
	aI = h
	d = bH
	goto bm
A:
	goto b
aa:
	goto A
em:
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	qh = 51
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(qh)
	qi = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(qi)
	qj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qj
	m.StepsLeft = b - 1
	Fn4849(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto aa
bo:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fI
	p8 = 53
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(p8)
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+26)))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(p9)
	qa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qa
	m.StepsLeft = b - 1
	Fn4849(m, l0, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = fI
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -1
	goto A
bn:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if fE != 1 {
		goto em
	}
	pZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pZ)
	p0 = 12715476
	p1 = *(*int32)(unsafe.Add(a, _consts[9]))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+124))
	p3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fF = 4
	fG = p2 + p3<<(uint(fF)%32)
	s1 = *(*int64)(unsafe.Add(a, uint32(fG)))
	p4 = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s1
	p5 = *(*int32)(unsafe.Add(a, _consts[9]))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+124))
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(p6+p7<<(uint(fF)%32))+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fH
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -1
	goto A
bq:
	E = d - 24
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = E + 24
	if fL == u {
		goto aa
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(fL-4))))
	switch qd - 54 {
	case 0:
		goto eo
	case 1:
		goto ep
	default:
	}
l:
	E = E - 28
	goto en
eo:
	fN = E + 8
	qf = *(*int32)(unsafe.Add(a, uint32(fN)))
	if qf != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = aa
	goto l
ep:
	fM = E + 8
	qe = *(*int32)(unsafe.Add(a, uint32(fM)))
	if qe != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	*(*int32)(unsafe.Add(a, uint32(fM))) = aa
	goto l
bd:
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	fR = fQ + 8
	bS = qm
	goto be
E:
	aJ = fS
	goto p
bg:
	fS = 8535465
	goto E
bf:
	aJ = 8542427
	goto p
bh:
	qn = *(*int32)(unsafe.Add(a, uint32(fR)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	aJ = qp + 16
	goto p
a4:
	qA = *(*int32)(unsafe.Add(a, uint32(bU)))
	fW = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	if fW != 0 {
		goto eq
	}
	fX = F
er:
	bT = bT - 1
	F = fX
	bU = bU + 4
	goto a3
eq:
	qB = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	fX = qB + F
	goto er
D:
	bX = qC & base.B2i32(1 < uint32(F))
	bY = ab
	bZ = f0
	aL = e
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 0 {
		goto et
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	qW = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	f5 = base.B2i32(qW == 0)
	if aL&f5 != 0 {
		goto eu
	}
	bY = bY + 4
	bZ = bZ - 1
	aL = f5 | aL
	goto es
ev:
	qJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f0 = qJ
	goto D
ab:
	goto ev
a6:
	bW = 0
	aK = bV + 12
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if !(uint32(bW) < uint32(qE)) {
		qI = *(*int32)(unsafe.Add(a, uint32(q)+8))
		fZ = qI
		goto a7
	}
	m.StepsLeft = b - 1
	Fn4785(m, aK)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	if qG != 64 {
		goto ab
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+16)))
	switch qH - 4 {
	case 0, 2:
	default:
		goto ab
	}
	bW = bW + 1
	aK = aK + 4
	goto ew
eu:
	sc = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = sc
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8505741, 0)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ri = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	b9 = Fn4981(m, 4, ri, 0)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	if aL&1 == 0 {
		goto ex
	}
ey:
	gp = l0 + 8
	gq = 0
	aQ = gq
	gr = 1
	af = gq
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(gs) <= uint32(aQ) {
		goto eA
	}
	gu = aQ << 2
	gv = *(*int32)(unsafe.Add(a, uint32(ab+gu)))
	rw = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	if cb != 0 {
		goto eB
	}
	if bX == 0 {
		goto eC
	}
eD:
	if G == 0 {
		cf = af
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, _consts[9]))
	rO = *(*int32)(unsafe.Add(a, uint32(gE)+68))
	rP = *(*int32)(unsafe.Add(a, uint32(gE)+64))
	*(*int32)(unsafe.Add(a, uint32(rO+b7*28)+16)) = rP
	cf = af
ad:
	gF = c + 56
	m.StepsLeft = b - 1
	Fn4814(m, gF, rw)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if gr&1 != 0 {
		goto eE
	}
	gG = 0
	m.StepsLeft = b - 1
	cg = Fn4776(m, gG, 31, c+56, gG)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(cg)+27)) = uint8(gH)
	if gH == 1 {
		goto eF
	}
	rW = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = rW
ae:
	gI = 0
	m.StepsLeft = b - 1
	rX = Fn4838(m, gI)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b9+gu))) = rX
	aQ = aQ + 1
	gr = gI
	af = cf
	goto ez
eG:
	m.StepsLeft = b - 1
	f6 = Fn4981(m, 4, F, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	f7 = 0
	aM = f7
	aN = f7
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aM) < uint32(qY) {
		goto eI
	}
	gg = 0
	m.StepsLeft = b - 1
	rg = Fn4838(m, gg)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	b7 = -1
	G = gg
	ae = f6
	b8 = rg
	goto ac
et:
	if bX == 0 {
		goto eG
	}
	m.StepsLeft = b - 1
	b0 = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	f1 = 0
	m.StepsLeft = b - 1
	Fn4504(m, b0, F, f1, f1)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b0
	qM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(qM)
	m.StepsLeft = b - 1
	b1 = Fn4776(m, 0, 195, c+104, c+56)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+25)))
	if qO != 1 {
		b3 = b2
		goto af
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b2)+124))
	qQ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	f2 = qP + qQ<<4
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+9)))
	if qR == 0 {
		b3 = b2
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	qS = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = qS + 1
	qT = *(*int32)(unsafe.Add(a, _consts[9]))
	b3 = qT
af:
	qU = *(*int32)(unsafe.Add(a, uint32(b3)+68))
	qV = base.I32_div_s(b1-qU, int32(28))
	b7 = qV
	G = b0
	ae = e
	b8 = 0
	goto ac
eI:
	qZ = *(*int32)(unsafe.Add(a, uint32(ab+aM<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(qZ)+8))
	if b4 != 0 {
		goto eJ
	}
	gf = aN
eK:
	aM = aM + 1
	aN = gf
	goto eH
eJ:
	aO = 0
	b5 = f6 + aN<<2
	b6 = b4 + 12
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if !(uint32(aO) < uint32(q0)) {
		gf = aO + aN
		goto eK
	}
	f8 = c + 56
	q1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.StepsLeft = b - 1
	Fn4814(m, f8, q1)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if q3&6 != 0 {
		goto eM
	}
	f9 = 16
eN:
	m.StepsLeft = b - 1
	aP = Fn4776(m, 0, f9, c+104, f8)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*uint8)(unsafe.Add(a, uint32(aP)+27)) = uint8(ga)
	if ga == 1 {
		goto eO
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gb = q7
eP:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gb
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+25)))
	if q8 != 1 {
		goto ag
	}
	q9 = *(*int32)(unsafe.Add(a, _consts[9]))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+124))
	rb = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gc = ra + rb<<4
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+9)))
	if rc == 0 {
		goto ag
	}
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	rd = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = rd + 1
ag:
	m.StepsLeft = b - 1
	re = Fn4840(m, 44, c+80, 0)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = re
	ge = 4
	aO = aO + 1
	b5 = b5 + ge
	b6 = b6 + ge
	goto eL
eM:
	f9 = 196
	goto eN
eO:
	m.StepsLeft = b - 1
	q5 = Fn4778(m, c+88)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	gb = q5
	goto eP
ex:
	if bX == 0 {
		goto eQ
	}
eR:
	if G != 0 {
		goto eS
	}
eT:
	gl = 0
	m.StepsLeft = b - 1
	ca = Fn4776(m, gl, 197, c+104, gl)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+25)))
	if rq != 1 {
		goto ah
	}
	rr = *(*int32)(unsafe.Add(a, _consts[9]))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+124))
	rt = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	gm = rs + rt<<4
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+9)))
	if ru == 0 {
		goto ah
	}
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	rv = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = rv + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = 1
	goto ey
eQ:
	gh = *(*int32)(unsafe.Add(a, _consts[9]))
	rk = *(*int32)(unsafe.Add(a, uint32(gh)+68))
	gi = rk + b8*28
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+24)))
	if rl == 42 {
		goto eU
	}
	gj = 8
eV:
	rm = *(*int32)(unsafe.Add(a, uint32(gh)+64))
	*(*int32)(unsafe.Add(a, uint32(gi+gj))) = rm
	goto eR
eU:
	gj = 4
	goto eV
eS:
	gk = *(*int32)(unsafe.Add(a, _consts[9]))
	rn = *(*int32)(unsafe.Add(a, uint32(gk)+68))
	ro = *(*int32)(unsafe.Add(a, uint32(gk)+64))
	*(*int32)(unsafe.Add(a, uint32(rn+b7*28)+16)) = ro
	goto eT
eW:
	ch = b9
	ci = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ci) < uint32(rZ) {
		goto eY
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if gM&6 != 0 {
		goto eZ
	}
	if gM != 1 {
		goto m
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+121)))
	if r6 == 0 {
		goto m
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	r7 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = r7 - 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	if gP != 0 {
		goto m
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	Fn4646(m, r8)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
m:
	if ae != 0 {
		goto e0
	}
e1:
	m.StepsLeft = b - 1
	Fn4930(m, b9)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	goto b
eA:
	if gs == 0 {
		goto e2
	}
e3:
	goto eW
e2:
	gt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gt
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gt)
	goto e3
e4:
	cf = aR + af
	goto ad
eB:
	cc = cb + 12
	aR = 0
	cd = ae + af<<2
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if uint32(rx) <= uint32(aR) {
		goto e4
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ae != 0 {
		goto e6
	}
e7:
	if G == 0 {
		goto ai
	}
	rC = *(*int32)(unsafe.Add(a, _consts[9]))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = rD
	gz = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gz
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	if rE == gz {
		goto e8
	}
	rI = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	m.StepsLeft = b - 1
	rJ = Fn4536(m, G, rI, c+56)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
ai:
	gA = 4
	cc = cc + gA
	aR = aR + 1
	cd = cd + gA
	goto e5
e6:
	ry = *(*int32)(unsafe.Add(a, uint32(cd)))
	gw = *(*int32)(unsafe.Add(a, _consts[9]))
	rz = *(*int32)(unsafe.Add(a, uint32(gw)+68))
	gx = rz + ry*28
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+24)))
	if rA == 42 {
		goto e9
	}
	gy = 8
fa:
	rB = *(*int32)(unsafe.Add(a, uint32(gw)+64))
	*(*int32)(unsafe.Add(a, uint32(gx+gy))) = rB
	goto e7
e9:
	gy = 4
	goto fa
e8:
	rF = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	m.StepsLeft = b - 1
	rG = Fn4548(m, G, rF, c+56)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	goto ai
eC:
	gB = *(*int32)(unsafe.Add(a, _consts[9]))
	rL = *(*int32)(unsafe.Add(a, uint32(gB)+68))
	gC = rL + b8*28
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+24)))
	if rM == 42 {
		goto fb
	}
	gD = 8
fc:
	rN = *(*int32)(unsafe.Add(a, uint32(gB)+64))
	*(*int32)(unsafe.Add(a, uint32(gC+gD))) = rN
	goto eD
fb:
	gD = 4
	goto fc
eE:
	m.StepsLeft = b - 1
	rR = Fn4831(m, l0, 31, gF, 0)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto ae
eF:
	m.StepsLeft = b - 1
	rU = Fn4778(m, gp)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = rU
	goto ae
eY:
	r0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	gJ = *(*int32)(unsafe.Add(a, _consts[9]))
	r1 = *(*int32)(unsafe.Add(a, uint32(gJ)+68))
	gK = r1 + r0*28
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+24)))
	if r2 == 42 {
		goto fd
	}
	gL = 8
fe:
	r3 = *(*int32)(unsafe.Add(a, uint32(gJ)+64))
	*(*int32)(unsafe.Add(a, uint32(gK+gL))) = r3
	ch = ch + 4
	ci = ci + 1
	goto eX
fd:
	gL = 4
	goto fe
eZ:
	gN = 0
	m.StepsLeft = b - 1
	r4 = Fn4776(m, gN, 70, c+104, gN)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r4)+16)) = 2
	goto m
e0:
	m.StepsLeft = b - 1
	Fn4930(m, ae)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto e1
aU:
	sm = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(sm)
	goto b
a1:
	gX = 4
	goto a2
aV:
	g2 = 4
	goto aW
aX:
	m.StepsLeft = b - 1
	sJ = Fn4778(m, g7)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	g8 = sJ
	goto aY
aZ:
	hb = 4
	goto a0
}
func Fn5698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, j, u, v, w, k, x, i, g, h, c, f, y, aF, z, aG int32
	var aH, A, aI, B, aJ, C, D, aK, l, aL, aM, aN, E, aO, aP, aQ int32
	var aR, F, aS, aT, G, aU, aV, H, aW, aX, I, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, J, be, bf, K, bg int32
	var bh, L, bi, bj, N, bk, bl, O, bm, bn, P, bo, bp, bq, Q, br int32
	var R, bs, S, bt, bu, bv, bw, bx, by, T, bz, bA, U, bB, bC, bD int32
	var V, bE, W, X, bF, Y, bG, bH, Z, bI, bJ, aa, bK, bL, bM, bN int32
	var bO, bP, ab, bQ, bR, ac, bS, bT, bU, bV, bW, bX, bY, ad, bZ, b0 int32
	var ae, b1, b2, af, b3, b4, b5, b6, b7, b8, ag, b9, ah, ai, ca, cb int32
	var cc, aj, cd, ce, ak, cf, cg, ch, ci, al, cj, ck, am, cl, cm, cn int32
	var co, an, cp, cq, ao, cr, ap, cs, aq, ct, cu, ar, cv, n, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, d, as, o, at, au, av, aw, p int32
	var q, r, ax, ay, az, aA, s, aB, aC, aD, aE, e int32
	_, _, _ = bw, cg, cm
	if l1 == 0 {
		goto f
	}
	t = 1
	j = 2
	u = 64
	v = 32
	w = l2 & t
	k = 4
	x = 8
	i = l2 & k
	g = l2 & 16
	h = l2 & x
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 11, 13:
		goto p
	case 15, 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cE = Fn5698(m, l0, cD, l2, y)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	d = cE
b:
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l3 - j {
	case 0:
		goto u
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	}
	s = -1
	if base.B2i32(f == s)|base.B2i32(d == s) != 0 {
		e = s
		goto c
	}
	if f == 0 {
		goto y
	}
	if d == 0 {
		goto z
	}
	aB = -1
	aC = 2
	if d == aC {
		goto A
	}
	aD = aB
B:
	if f != 2 {
		goto C
	}
	aE = aD
D:
	e = aE
c:
	if as != 0 {
		c = as
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn5701(m, l0, c)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	cB = Fn5698(m, l0, cz, l2, cA)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	d = cB
	goto b
h:
	if h != 0 {
		goto E
	}
F:
	if g == 0 {
		goto G
	}
	n = 0
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5687(m, l0, cw, 1090, 8726173, n, n)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d = n
	goto b
j:
	if i != 0 {
		goto H
	}
I:
	if h != 0 {
		goto J
	}
K:
	ap = 2
	if g == 0 {
		d = ap
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, cs, 1095, 8728066, aq, aq)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d = ap
	goto b
m:
	if g != 0 {
		goto L
	}
	am = 7
M:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cm = Fn5698(m, l0, cl, l2, am)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d = 1
	goto b
l:
	if g != 0 {
		goto N
	}
	ak = 5
O:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cg = Fn5698(m, l0, cf, l2, ak)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d = 1
	goto b
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ag != 0 {
		goto P
	}
	ai = l2
Q:
	m.StepsLeft = b - 1
	ca = Fn5698(m, l0, b8, ai, 2)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = ca
	goto b
t:
	if i != 0 {
		goto R
	}
S:
	if h != 0 {
		goto T
	}
U:
	if g != 0 {
		goto V
	}
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b6 = Fn5698(m, l0, b4, l2<<5&u|l2, b5)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = b6
	goto b
s:
	if h != 0 {
		goto X
	}
Y:
	if g != 0 {
		goto Z
	}
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bV = Fn5698(m, l0, bT, l2<<(uint(k)%32)&v|l2, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = bV
	goto b
n:
	if i != 0 {
		goto ab
	}
ac:
	if h != 0 {
		goto ad
	}
ae:
	if g != 0 {
		goto af
	}
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bN = Fn5698(m, l0, bL, l2|k, bM)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = bN
	goto b
q:
	if h != 0 {
		goto ah
	}
ai:
	if g != 0 {
		goto aj
	}
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	V = Fn5698(m, l0, bC, l2|j, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if V != 0 {
		goto al
	}
	W = 0
am:
	if V == 2 {
		goto an
	}
	X = W
ao:
	d = X
	goto b
o:
	if w != 0 {
		goto ap
	}
aq:
	if i != 0 {
		goto ar
	}
as:
	if l2&v != 0 {
		goto at
	}
au:
	if l2&u != 0 {
		goto av
	}
aw:
	if h != 0 {
		goto ax
	}
ay:
	if g != 0 {
		goto az
	}
aA:
	if l2&j != 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bq != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto aB
	}
	S = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, Q, 1056, 8736443, S, S)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bw = Fn5698(m, l0, bu, l2|t, bv)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = 0
	goto b
k:
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if h != 0 {
		goto aC
	}
aD:
	if i != 0 {
		goto aE
	}
aF:
	if w != 0 {
		goto aG
	}
aH:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a1 = Fn5700(m, l0, aZ, a0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto aI
	}
aJ:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a8 = Fn5700(m, l0, a6, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != -1 {
		goto aK
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ba, 1016, 8736655, bb, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = -1
	goto b
p:
	if h != 0 {
		goto aL
	}
aM:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aH != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 13 {
		goto aN
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		goto aO
	}
	D = 8510066
aP:
	m.StepsLeft = b - 1
	Fn5687(m, l0, A, 1101, 8734306, D, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= l {
		goto aQ
	}
	if l == -4 {
		goto aR
	}
	d = base.I32_extend16_s(l + 15)
	goto b
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aF, 1076, 8739488, z, z)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		goto aM
	}
a:
	m.StepsLeft = b
	return 0
aN:
	B = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, A, 1101, 8731300, B, B)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
aO:
	D = C
	goto aP
aQ:
	aL = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn5698(m, l0, aM, l2, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = E - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aP)
	d = E
	goto b
aR:
	d = 2
	goto b
aC:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aR, 1070, 8756951, F, F)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto aD
aE:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aT, 1079, 8756907, G, G)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto aF
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aV, 1068, 8757002, H, H)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aX, 1068, 8757002, I, I)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto aH
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, a3, 1015, 8736692, a4, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto aJ
aK:
	d = 2
	goto b
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bd, 1067, 8740455, J, J)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto aq
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bf, 1078, 8740213, K, K)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto as
at:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bh, 1086, 8740344, L, L)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto au
av:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bj, 1087, 8740397, N, N)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aw
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bl, 1069, 8740296, O, O)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ay
az:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bn, 1088, 8740254, P, P)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto aA
aB:
	R = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, Q, 1000, 8736391, R, R)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
ah:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, by, 1075, 8741062, T, T)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bA, 1094, 8741020, U, U)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto ak
al:
	W = -1
	goto am
an:
	X = 2
	goto ao
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bF, 1081, 8728322, Y, Y)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ac
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bH, 1074, 8728395, Z, Z)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ae
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bJ, 1093, 8728358, aa, aa)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ag
X:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bP, 1072, 8737122, ab, ab)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto Y
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bR, 1091, 8737084, ac, ac)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
R:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bY, 1080, 8739609, ad, ad)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto S
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, b0, 1073, 8739694, ae, ae)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto U
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, b2, 1073, 8739651, af, af)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto W
P:
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b9 == 5 {
		goto aS
	}
	ah = l2
aT:
	ai = ah
	goto Q
aS:
	ah = l2 | x
	goto aT
N:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, cc, 1089, 8745361, aj, aj)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = ce
	goto O
L:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, ci, 1096, 8739884, al, al)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	am = ck
	goto M
H:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, co, 1083, 8728030, an, an)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto I
J:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, cq, 1077, 8728103, ao, ao)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto K
E:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, cu, 1071, 8726211, ar, ar)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto F
G:
	d = 0
	goto b
u:
	az = -1
	if d == az {
		goto aU
	}
	aA = 1
aV:
	e = aA
	goto c
v:
	p = -1
	if base.B2i32(f == p)|base.B2i32(d == p) != 0 {
		e = p
		goto c
	}
	q = 1
	if base.B2i32(f == q)|base.B2i32(d == q) != 0 {
		e = q
		goto c
	}
	r = 2
	if d == r {
		goto aW
	}
	ax = 0
aX:
	if f == 2 {
		goto aY
	}
	ay = ax
aZ:
	e = ay
	goto c
x:
	e = f
	goto c
w:
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto a0
	}
	if d == 0 {
		goto a1
	}
	at = -1
	au = 2
	if d == au {
		goto a2
	}
	av = at
a3:
	if f != 2 {
		goto a4
	}
	aw = av
a5:
	e = aw
	goto c
a0:
	e = d
	goto c
a1:
	e = f
	goto c
a2:
	av = au
	goto a3
a4:
	aw = at
	goto a5
aW:
	ax = r
	goto aX
aY:
	ay = r
	goto aZ
aU:
	aA = az
	goto aV
y:
	e = d
	goto c
z:
	e = f
	goto c
A:
	aD = aC
	goto B
C:
	aE = aB
	goto D
}
func Fn5700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, g, Q, p, q, R, r, s, S, h, T, U, V, t int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, u, ap, v, aq, w, ar, as, at, au, av, aw, x, ax int32
	var y, z, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, A, aJ, B int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var d, C, i, D, E, F, G, j, k, l, H, I, J, K, n, L int32
	var N, O, P, e int32
	_, _, _ = au, aN, aQ
	if l1 == 0 {
		goto f
	}
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		d = o
		goto b
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aY = Fn5700(m, l0, aX, g)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	L = -1
	N = 2
	if d == N {
		goto z
	}
	O = L
A:
	if f != 2 {
		goto B
	}
	P = O
C:
	e = P
c:
	if C != 0 {
		c = C
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5701(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aV = Fn5700(m, l0, aT, aU)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = aV
	goto b
h:
	d = 0
	goto b
l:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aQ = Fn5700(m, l0, aP, 7)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = 1
	goto b
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aN = Fn5700(m, l0, aM, 5)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = 1
	goto b
i:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A != 0 {
		goto D
	}
E:
	B = 0
F:
	m.StepsLeft = b - 1
	aK = Fn5698(m, l0, aI, B, 2)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
	goto b
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aG = Fn5700(m, l0, aF, 19)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto b
r:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aC = Fn5700(m, l0, aB, 18)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aC
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	az = Fn5750(m, l0, ay, 8)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
	goto b
p:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	x = Fn5749(m, l0, aw, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if x != 0 {
		goto G
	}
	y = 0
H:
	if x == 2 {
		goto I
	}
	z = y
J:
	d = z
	goto b
n:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ao != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == 0 {
		goto K
	}
	w = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, u, 1056, 8736443, w, w)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	au = Fn5748(m, l0, as, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 0
	goto b
j:
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ab = Fn5700(m, l0, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto L
	}
M:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ai = Fn5700(m, l0, ag, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		d = o
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ak, 1016, 8736655, al, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = -1
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto O
	}
	s = 8510066
P:
	m.StepsLeft = b - 1
	Fn5687(m, l0, p, 1101, 8734306, s, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto Q
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
N:
	q = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, p, 1101, 8731300, q, q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
O:
	s = r
	goto P
Q:
	T = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn5700(m, l0, U, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = t - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(X)
	d = t
	goto b
L:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ad, 1015, 8736692, ae, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto M
K:
	v = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, u, 1000, 8736391, v, v)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
G:
	y = -1
	goto H
I:
	z = 2
	goto J
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ == 5 {
		B = 8
		goto F
	}
	goto E
t:
	J = -1
	if d == J {
		goto R
	}
	K = 1
S:
	e = K
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto T
	}
	H = 0
U:
	if f == 2 {
		goto V
	}
	I = H
W:
	e = I
	goto c
w:
	e = f
	goto c
v:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto X
	}
	if d == 0 {
		goto Y
	}
	D = -1
	E = 2
	if d == E {
		goto Z
	}
	F = D
aa:
	if f != 2 {
		goto ab
	}
	G = F
ac:
	e = G
	goto c
X:
	e = d
	goto c
Y:
	e = f
	goto c
Z:
	F = E
	goto aa
ab:
	G = D
	goto ac
T:
	H = l
	goto U
V:
	I = l
	goto W
R:
	K = J
	goto S
x:
	e = d
	goto c
y:
	e = f
	goto c
z:
	O = N
	goto A
B:
	P = L
	goto C
}
func Fn5713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, l, s, t, u, d, n, o, p, e, g, v, w, x, q int32
	var y, h, i, r, j, k, z int32
	c = l1
	f = 0
	l = 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	if s == 9 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if o != 0 {
		c = o
		l = 0
		goto b
	}
	p = f
e:
	e = l1
	g = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	if v != 9 {
		goto g
	}
	i = g
h:
	r = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if r != 0 {
		e = r
		g = i
		goto f
	}
	j = i
c:
	m.StepsLeft = a
	return j
i:
	k = 0
	m.StepsLeft = a - 1
	Fn5706(m, l0, 6, k, k, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	t = Fn5742(m, l0, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto j
	}
	d = f
k:
	n = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if n != 0 {
		c = n
		f = d
		goto b
	}
	if l != 0 {
		j = d
		goto c
	}
	p = d
	goto e
a:
	m.StepsLeft = a
	return 0
j:
	d = -1
	goto k
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if w == 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	q = Fn5719(m, l0, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if q < 0 {
		goto n
	}
	h = g
o:
	if q == -1 {
		j = h
		goto c
	}
	i = h
	goto h
l:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if x == 0 {
		goto i
	}
	goto m
n:
	h = -1
	goto o
}
func Fn5719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, X, Y, c, A, Z, aa, ab, n, ac, B, ad, ae, o, af int32
	var ag, ah, ai, C, q, f, d, r, s, aj, ak, al, am, t, an, ao int32
	var i, h, ap, aq, ar, D, as, E, u, F, G, at, au, av, aw, H int32
	var v, ax, I, J, w, K, ay, az, aA, aB, L, aC, p, aD, N, x int32
	var O, P, aE, aF, aG, Q, y, aH, R, S, aI, g, e, T, aJ, aK int32
	var aL, aM, aN, aO, U, V, aP, k, W, aQ, aR, j int32
	_, _, _ = ap, av, aA
	l = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if z == l {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if X == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5715(m, l0, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	n = Fn5720(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		j = n
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if af != 1 {
		j = n
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ah
	m.StepsLeft = b - 1
	Fn5717(m, l0, o)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return j
m:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q | 1
	if A <= C {
		goto n
	}
	f = l
	d = l
	r = l
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+r<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ak
	m.StepsLeft = b - 1
	al = Fn5720(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t == 0 {
		i = s
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if an == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5715(m, l0, t)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	i = s
e:
	if al == 0 {
		goto q
	}
	if i != 0 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		g = f
		e = d
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < aD {
		goto s
	}
	R = p
t:
	S = R
u:
	m.StepsLeft = b - 1
	Fn5717(m, l0, S)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	g = f
	e = d
c:
	T = r + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if T < aJ {
		f = g
		d = e
		r = T
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	if g != 0 {
		goto v
	}
	if 2 <= e {
		goto w
	}
	if e != 1 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aM
	m.StepsLeft = b - 1
	Fn5717(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	k = 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if W == 0 {
		j = k
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aQ == 0 {
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn5715(m, l0, W)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	j = k
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != 1 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aa
	m.StepsLeft = b - 1
	Fn5717(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ad == 0 {
		j = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn5715(m, l0, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto l
f:
	m.StepsLeft = b - 1
	Fn5717(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = -1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if V == 0 {
		k = U
		goto h
	}
	m.StepsLeft = b - 1
	Fn5717(m, l0, V)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	k = U
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	goto f
p:
	i = t
	goto e
q:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		goto x
	}
	if f != 0 {
		goto y
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = J
	if d <= J {
		goto z
	}
	w = 0
	K = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay+w)))
	m.StepsLeft = b - 1
	aA = Fn5721(m, l0, h, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = K - 1
	if L != 0 {
		w = w + 4
		K = L
		goto A
	}
	g = h
	e = d
	goto c
x:
	if f == 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(ar+d<<2))) = i
		D = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = D
		g = D
		e = d + 1
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn5721(m, l0, f, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	g = f
	e = d
	goto c
y:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < as {
		goto B
	}
	I = h
C:
	S = I
	goto u
B:
	E = 0
	u = E
	F = h
	G = E
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(F)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at+u)))
	m.StepsLeft = b - 1
	av = Fn5721(m, l0, f, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = G + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if H < ax {
		u = u + 4
		F = v
		G = H
		goto D
	}
	I = v
	goto C
z:
	g = h
	e = d
	goto c
r:
	m.StepsLeft = b - 1
	Fn5715(m, l0, i)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	g = f
	e = d
	goto c
s:
	N = 0
	x = N
	O = p
	P = N
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+x)))
	m.StepsLeft = b - 1
	Fn5715(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Q = P + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if Q < aH {
		x = x + 4
		O = y
		P = Q
		goto E
	}
	R = y
	goto t
v:
	m.StepsLeft = b - 1
	Fn5717(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto g
}
func Fn5720(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bU, mN, k, mO, g, mP, fg, mQ, az, X, mR, mS, mT, mU, aA int32
	var fh, fi, mV, H, fj, fk, fl, fm, bV, bW, mW, fn, bX, mX, mY, mZ int32
	var fo, m0, fp, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, l, fq, bY int32
	var p, nb, fr, t, fs, ft, nc, fu, bZ, nd, fv, aB, fw, ne, fx, nf int32
	var ng, nh, fy, fz, ni, b0, fA, u, fB, fC, nj, fD, b1, nk, fE, aC int32
	var Y, nl, Z, nm, fF, fG, nn, aa, no, fH, fI, v, fJ, fK, np, fL int32
	var b2, nq, fM, w, e, ab, nr, j, ns, nt, nu, aD, nv, aE, nw, fN int32
	var fO, fP, fQ, fR, fS, fT, b3, b4, fU, fV, fW, fX, fY, b5, fZ, f0 int32
	var b6, b7, b8, f1, nx, ny, nz, aF, q, f2, aG, aH, nA, aI, nB, f3 int32
	var f4, f5, f6, f7, f8, f9, b9, ca, ga, gb, gc, gd, aJ, cb, ge, gf int32
	var gg, gh, cc, cd, gi, gj, ce, cf, cg, gk, gl, ch, ci, cj, gm, nC int32
	var nD, nE, ac, aK, nF, nG, aL, ck, nH, aM, nI, gn, gp, gq, gr, gs int32
	var gt, gu, cl, cm, gv, gw, gx, gy, aN, cn, gz, gA, gB, gC, co, cp int32
	var gD, gE, cq, cr, cs, gF, gG, ct, cu, cv, gH, nJ, nK, nL, aO, ad int32
	var nM, aP, nN, gI, gJ, gK, gL, gM, gN, gO, cw, cx, gP, gQ, gR, gS int32
	var gT, cy, gU, gV, cz, cA, cB, gW, nO, nP, nQ, aQ, cC, aR, nR, aS int32
	var nS, aT, nT, gX, gY, gZ, g0, g1, g2, g3, cD, cE, g4, g5, g6, g7 int32
	var g8, cF, g9, ha, cG, cH, cI, hb, nU, nV, nW, aU, cJ, cK, cL, nX int32
	var cM, nY, nZ, cN, hc, cO, aV, hd, n0, n1, n2, n3, he, hf, aW, hg int32
	var hh, hi, ae, n4, hj, cP, hk, aX, cQ, hl, n5, n6, n7, hm, hn, ho int32
	var I, hp, hq, hr, aY, cR, x, hs, ht, n8, hu, cS, n9, hv, af, ag int32
	var ah, oa, aZ, a0, a1, r, hw, cT, hx, cU, ob, cV, oc, od, hy, cW int32
	var oe, cX, of, og, oh, oi, cY, hz, y, hA, hB, oj, hC, cZ, ok, hD int32
	var J, ol, c0, c1, hE, om, c2, hF, c3, c4, hG, on, hH, a2, c5, oo int32
	var op, a3, hI, oq, or, hJ, hK, c6, K, a4, z, a5, c7, hL, A, hM int32
	var hN, os, hO, c8, ot, hP, L, hQ, a6, a7, c9, hR, da, a8, hS, hT int32
	var hU, ai, a9, aj, hV, hW, db, ou, N, hX, hY, ov, ow, hZ, h0, h1 int32
	var ox, dc, h2, h3, dd, h4, h5, oy, oz, oA, h6, de, oB, h7, oC, h8 int32
	var df, oD, h9, ia, oE, ba, dg, ib, ic, oF, bb, bc, dh, oG, bd, oH int32
	var di, id, ie, dj, be, oI, oJ, oK, oL, oM, oN, dk, oO, ig, ih, dl int32
	var oP, oQ, ii, oR, bf, ij, ik, oS, dm, oT, B, il, im, oU, in, dn int32
	var oV, io, o, ip, oW, h, iq, oX, s, ir, bg, bh, oY, bi, oZ, is int32
	var it, iu, iv, iw, ix, iy, do, dp, iz, iA, iB, iC, bj, dq, iD, iE int32
	var iF, iG, dr, ds, iH, iI, dt, du, dv, iJ, iK, dw, dx, dy, iL, o0 int32
	var o1, o2, ak, o3, o4, bk, dz, o5, bl, o6, iM, iN, iO, iP, iQ, iR int32
	var iS, dA, dB, iT, iU, iV, iW, bm, dC, iX, iY, iZ, i0, dD, dE, i1 int32
	var i2, dF, dG, dH, i3, i4, dI, dJ, dK, i5, o7, o8, o9, bn, al, pa int32
	var bo, pb, i6, i7, i8, i9, ja, jb, jc, dL, dM, jd, je, jf, jg, jh int32
	var dN, ji, jj, dO, dP, dQ, jk, pc, pd, pe, bp, dR, am, an, pf, bq int32
	var pg, jl, jm, jn, jo, jp, jq, jr, dS, dT, js, jt, ju, jv, jw, dU int32
	var jx, jy, dV, dW, dX, jz, ph, pi, pj, ao, pk, jA, pl, dY, pm, pn int32
	var br, jB, jC, bs, dZ, d0, po, bt, pp, pq, pr, O, jD, ps, pt, bu int32
	var pu, jE, d1, jF, jG, pv, pw, px, py, jH, d2, pz, jI, pA, pB, pC int32
	var P, jJ, pD, jK, pE, pF, pG, jL, jM, d3, jN, pH, pI, jO, pJ, d4 int32
	var jP, pK, pL, i, pM, jQ, jR, pN, jS, d5, jT, jU, pO, pP, pQ, pR int32
	var pS, pT, jV, jW, pU, jX, pV, d6, pW, pX, pY, pZ, p0, jY, C, Q int32
	var p1, p2, jZ, d7, D, p3, j0, j1, d8, j2, j3, p4, j4, p5, d9, j5 int32
	var p6, j6, p7, p8, j7, j8, bv, p9, j9, ea, ka, kb, kc, qa, qb, qc int32
	var qd, eb, kd, ec, qe, ke, kf, qf, kg, qg, ed, qh, kh, qi, R, ki int32
	var qj, kj, ee, kk, qk, ql, kl, qm, ef, km, kn, ko, qn, qo, bw, eg int32
	var qp, kp, eh, kq, kr, ks, qq, qr, qs, qt, ei, kt, ej, qu, ek, ku int32
	var qv, kv, el, kw, kx, bx, S, qw, ky, qx, qy, qz, qA, qB, qC, kz int32
	var ap, qD, em, kA, qE, qF, qG, qH, qI, qJ, kB, qK, kC, qL, en, qM int32
	var qN, qO, eo, qP, by, T, bz, qQ, kD, ep, kE, qR, qS, kF, qT, eq int32
	var kG, kH, qU, qV, er, qW, qX, kI, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, kJ, q8, es, q9, kK, ra, rb, rc, et, E, kL, kM, rd, kN int32
	var eu, re, kO, f, rf, kP, rg, kQ, rh, ri, rj, ev, rk, kR, rl, rm int32
	var rn, kS, F, kT, kU, ro, kV, ew, rp, kW, bA, kX, bB, kY, ex, ey int32
	var ez, eA, kZ, rq, k0, aq, k1, rr, eB, k2, eC, eD, eE, eF, k3, rs int32
	var k4, ar, rt, ru, k5, bC, k6, k7, rv, k8, eG, U, rw, k9, rx, ry int32
	var la, rz, rA, lb, rB, eH, rC, rD, lc, rE, rF, ld, rG, le, bD, lf int32
	var eI, eJ, eK, eL, lg, rH, lh, as, li, rI, lj, eM, eN, eO, eP, eQ int32
	var lk, rJ, ll, at, rK, rL, lm, bE, ln, rM, lo, eR, V, rN, lp, rO int32
	var rP, lq, rQ, rR, lr, rS, eS, bF, ls, lt, rT, lu, rU, rV, bG, eT int32
	var lv, rW, rX, rY, lw, rZ, au, r0, eU, r1, lx, ly, lz, lA, W, r2 int32
	var lB, n, r3, r4, lC, r5, lD, eV, r6, lE, lF, r7, r8, r9, lG, lH int32
	var sa, sb, sc, sd, se, lI, lJ, lK, sf, lL, sg, lM, lN, sh, si, lO int32
	var sj, sk, sl, sm, sn, so, sp, eW, sq, lP, sr, bH, eX, ss, eY, lQ int32
	var lR, st, lS, su, sv, lT, lU, sw, sx, sy, lV, eZ, sz, lW, e0, lX int32
	var lY, sA, sB, sC, lZ, e1, sD, l2, sE, bI, bJ, e2, e3, l3, sF, sG int32
	var l4, sH, e4, l5, l6, sI, e5, sJ, e6, sK, sL, l7, sM, sN, l8, sO int32
	var av, e7, sP, e8, l9, ma, sQ, sR, sS, sT, mb, mc, sU, sV, sW, md int32
	var e9, sX, sY, bK, me, mf, sZ, s0, fa, mg, mh, s1, mi, s2, bL, mj int32
	var mk, s3, s4, fb, fc, s5, bM, bN, bO, ml, G, mm, mn, s6, mo, fd int32
	var s7, mp, bP, s8, mq, s9, ta, aw, mr, ms, bQ, ax, tb, tc, td, te int32
	var bR, mt, mu, tf, fe, tg, th, mv, ti, tj, tk, mw, tl, mx, tm, tn int32
	var to, my, tp, tq, tr, ts, bS, ay, tt, tu, tv, tw, bT, mz, mA, tx int32
	var ff, mB, ty, mC, tz, mD, tA, tB, mE, tC, mF, tD, tE, tF, mG, tG int32
	var tH, tI, mH, mI, tJ, mJ, tK, tL, mK, mL, mM, tM, c, tN int32
	var tO, tP int64
	_, _, _, _, _, _, _, _, _ = ps, px, pS, pZ, qB, qI, qU, q0, q4
	d = 0
	if l1 == d {
		goto aR
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k != 0 {
		goto aS
	}
	g = d
aT:
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = mP + fg
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch mQ + fg {
	case 0, 12, 13, 14, 21:
		goto aU
	default:
		c = d
	case 2, 3, 7:
		goto aV
	case 4:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	case 8:
		goto aZ
	case 9:
		goto a0
	case 10:
		goto a1
	case 11, 19:
		goto a2
	case 15:
		goto a3
	case 16:
		goto x
	case 17:
		goto a4
	case 18:
		goto a5
	case 20:
		goto a6
	}
b:
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = tN - 1
	m.StepsLeft = b
	return c
aR:
	bU = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 7, bU, bU, bU)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
aS:
	mO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = mO
	goto aT
c:
	mH = 0
	if l0 != 0 {
		goto a7
	}
	mK = mH
	mL = mH
	mM = d
a8:
	m.StepsLeft = b - 1
	Fn5484(m, mK, mM, mL, 19, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	c = -1
	goto b
aZ:
	if g != 0 {
		goto a9
	}
ba:
	m.StepsLeft = b - 1
	mA = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if mA == 0 {
		goto c
	}
	ff = mA
bb:
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ty = *(*int32)(unsafe.Add(a, uint32(mB)+20))
	*(*int32)(unsafe.Add(a, uint32(mB)+20)) = ff
	m.StepsLeft = b - 1
	mC = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(mD)+20)) = ty
	switch mC + 1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
ai:
	tH = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[tH].(func(*base.Module, int32))(m, ff)
	a = m.M
	b = m.StepsLeft
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	c = mC
	goto b
aY:
	if g != 0 {
		goto be
	}
bf:
	m.StepsLeft = b - 1
	mu = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	if mu == 0 {
		goto c
	}
	fe = mu
bg:
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	th = *(*int32)(unsafe.Add(a, uint32(tg)+4))
	m.StepsLeft = b - 1
	mv = Fn5745(m, l0, fe, l1, th)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	switch mv + 1 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
aj:
	tr = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[tr].(func(*base.Module, int32))(m, fe)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	c = mv
	goto b
aW:
	if g != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	c = d
	goto b
aX:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto bl
	}
bm:
	f = 0
y:
	if f == 0 {
		goto bn
	}
	rj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if rj != 1 {
		goto bo
	}
	rn = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if l1 == rn {
		goto bp
	}
	m.StepsLeft = b - 1
	rC = Fn5741(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if rC <= 0 {
		goto bq
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ld == 0 {
		goto e
	}
	if et < ld {
		goto br
	}
bs:
	le = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if le == 0 {
		goto e
	}
	bD = le
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if lf == 13 {
		goto bu
	}
	lj = bD
	eM = lf
bv:
	if eM == 19 {
		goto bw
	}
	lm = eM
bx:
	if lm&-2 != 22 {
		goto e
	}
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bE <= 0 {
		goto by
	}
	ln = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bE - ln
	rM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	lo = rM + bE*24
	if bE != ln {
		goto bz
	}
	eR = 0
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = eR
	V = lo - 24
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if rN&1 != 0 {
		goto bB
	}
	eS = eR
bC:
	if eS != 0 {
		bD = eS
		goto bt
	}
e:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bF&4 != 0 {
		goto bD
	}
bE:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	lt = Fn5712(m, l0, f)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	if lt == 0 {
		goto bF
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lt
	eT = 0
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if lv == eT {
		au = eT
		goto al
	}
	m.StepsLeft = b - 1
	rW = Fn5713(m, l0, lv)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	if rW == 0 {
		au = eT
		goto al
	}
	rY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lw = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 24, rY, lw, lw)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	au = -1
al:
	r0 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if r0 != 0 {
		goto bG
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e2 == 0 {
		av = au
		goto am
	}
	if e2 != 0 {
		goto bH
	}
	l6 = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 37, 8407613, l6, l6)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	e6 = -1
an:
	if e6 == 0 {
		av = au
		goto am
	}
	sK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if sK == 0 {
		goto bI
	}
	sN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l8 = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 25, sN, l8, l8)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
bJ:
	av = -1
am:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e7 != 0 {
		goto bK
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if av == 0 {
		mk = mj
		goto ao
	}
	fb = mj
	fc = -1
ap:
	m.StepsLeft = b - 1
	Fn5715(m, l0, fb)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	bM = fc
aq:
	if bM != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = l1
	bN = 0
	bO = 1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bF
	if bG != 0 {
		goto bM
	}
bN:
	if bO == 0 {
		goto bO
	}
	mq = 0
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if s9 <= ls {
		c = mq
		goto b
	}
	m.StepsLeft = b - 1
	Fn5723(m, l0, ls)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	c = mq
	goto b
a3:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by | 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	bz = Fn5746(m, l0, k)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if kD != 0 {
		goto bP
	}
	kJ = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 37, 8407613, kJ, kJ)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
ar:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if kK != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bz
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if rb <= T {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn5723(m, l0, T)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	c = d
	goto b
A:
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = jY | 1
	C = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if Q != 0 {
		goto bS
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if kj == 0 {
		goto bT
	}
	ee = kj
	kk = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if qk == 0 {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	kl = Fn5719(m, l0, ee)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if kl < 0 {
		goto bX
	}
	ef = kk
bY:
	if kl != -1 {
		goto bZ
	}
b0:
	if ef != 0 {
		goto B
	}
	kn = *(*int32)(unsafe.Add(a, uint32(i)))
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ko != 0 {
		goto b1
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bw == 0 {
		goto C
	}
	eg = 0
	qp = *(*int32)(unsafe.Add(a, uint32(bw)))
	if eg < qp {
		goto b2
	}
	ek = bw
	ku = eg
b3:
	if C == 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn5717(m, l0, ek)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	kv = C
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	el = kv
	kw = ku
	kx = kn
b6:
	if kw == 0 {
		eo = el
		goto D
	}
	bx = el
	S = kx
b7:
	qw = *(*int32)(unsafe.Add(a, uint32(i)))
	ky = qw - S
	if ky == 1 {
		goto b8
	}
	if bx == 0 {
		goto b9
	}
	ap = bx
ca:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	qD = *(*int32)(unsafe.Add(a, uint32(i)))
	if S < qD {
		goto cb
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ap
	C = ap
	goto as
cd:
	m.StepsLeft = b - 1
	pX = Fn5746(m, l0, jQ)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pZ = Fn5721(m, l0, i, pX)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto A
ce:
	d6 = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 6, d6, d6, d6)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	c = -1
	goto b
cf:
	jX = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 37, 8407613, jX, jX)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	c = -1
	goto b
x:
	m.StepsLeft = b - 1
	i = Fn5722(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if i == 0 {
		goto cg
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if jQ != 0 {
		goto cd
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	pN = *(*int32)(unsafe.Add(a, uint32(jR)))
	if pN <= 0 {
		goto A
	}
	jS = 0
	d5 = jS
	jT = jR
	jU = jS
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = *(*int32)(unsafe.Add(a, uint32(jT)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(pO+d5)))
	m.StepsLeft = b - 1
	pQ = Fn5746(m, l0, pP)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pS = Fn5721(m, l0, i, pQ)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	jV = jU + 1
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	pU = *(*int32)(unsafe.Add(a, uint32(jW)))
	if jV < pU {
		d5 = d5 + 4
		jT = jW
		jU = jV
		goto ch
	}
	goto A
a4:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if jL == 0 {
		goto cf
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d3 = jL
	jN = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if pH == 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	jO = Fn5719(m, l0, d3)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if jO < 0 {
		goto cl
	}
	d4 = jN
cm:
	if jO != -1 {
		goto cn
	}
co:
	if d4 != 0 {
		goto cp
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if pK <= jM {
		goto x
	}
	m.StepsLeft = b - 1
	Fn5723(m, l0, jM)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	goto x
a5:
	if g != 0 {
		goto cq
	}
cr:
	o = 0
E:
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if oW&16 == 0 {
		goto at
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	iq = 0
	if base.B2i32(h == iq)|base.B2i32(o == iq) != 0 {
		goto at
	}
	oX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch oX - 1 {
	case 0:
		goto cs
	default:
	case 2, 3:
		am = 8403940
		goto au
	}
ct:
	pk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jA = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 38, pk, jA, jA)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	c = -1
	goto b
a2:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ig != 0 {
		goto cu
	}
	ik = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 37, 8407613, ik, ik)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	c = -1
	goto b
a6:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l != 0 {
		goto cv
	}
	dk = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 10, dk, dk, dk)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	c = -1
	goto b
a1:
	m.StepsLeft = b - 1
	m9 = Fn5742(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	c = m9
	goto b
aU:
	m6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	m7 = Fn5719(m, l0, m6)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	c = m7
	goto b
aV:
	c = -1
	goto b
a0:
	if g != 0 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	fi = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if fi == 0 {
		goto c
	}
	H = fi
cy:
	if H == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	fj = Fn10596(m, H)
	a = m.M
	b = m.StepsLeft
	fk = 0
	if fk < fj {
		goto cA
	}
	fl = fk
cB:
	fm = fl
cC:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	tO = *(*int64)(unsafe.Add(a, uint32(bV)+20))
	*(*int32)(unsafe.Add(a, uint32(bV)+24)) = fm + H
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = H
	m.StepsLeft = b - 1
	bW = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(fn)+20)) = tO
	if bW != -1 {
		goto cD
	}
	bX = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 33, bX, bX, bX)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
av:
	m4 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[m4].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	c = bW
	goto b
cD:
	if bW|base.B2i32(g == 0) != 0 {
		goto av
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = m3
	goto av
cE:
	mY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+8))
	fo = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 30, mZ, fo, fo)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	fp = -1
	if X == 0 {
		c = fp
		goto b
	}
	m1 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[m1].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	c = fp
	goto b
cw:
	az = g
	X = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	switch mR - 1 {
	case 0:
		goto cE
	default:
		aA = X
	case 2, 3:
		goto cG
	}
cH:
	fh = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if fh != 0 {
		az = fh
		X = aA
		goto cF
	}
	if aA != 0 {
		H = aA
		goto cy
	}
	goto cx
cG:
	mS = *(*int32)(unsafe.Add(a, uint32(az)+40))
	m.StepsLeft = b - 1
	mT = Fn5036(m, X, mS)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	aA = mT
	goto cH
cz:
	fm = 0
	goto cC
cA:
	fl = fj
	goto cB
cv:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if nb&8 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bY | 4
	if p != 2 {
		goto aw
	}
	if k != 0 {
		goto cI
	}
cJ:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ne = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(fx)))
	if nf == 3 {
		goto cK
	}
	fy = fx
cL:
	m.StepsLeft = b - 1
	fz = Fn5719(m, l0, fy)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if fz != 0 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b0 == 0 {
		goto ax
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if fA != 0 {
		goto cM
	}
cN:
	aC = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aC
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bY
	c = fz
	goto b
aw:
	Y = p << 2
	nl = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	Z = m.T0[nl].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if Z == 0 {
		goto c
	}
	fF = 0
	fG = base.B2i32(Y == fF)
	if fG == fF {
		goto cO
	}
cP:
	nn = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	aa = m.T0[nn].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if aa == 0 {
		goto c
	}
	if fG == 0 {
		goto cQ
	}
cR:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	if fI != 0 {
		goto cS
	}
cT:
	w = 0
G:
	if w != 0 {
		goto cU
	}
	aZ = fH
	a0 = d
	a1 = d
cV:
	if p <= 0 {
		goto cW
	}
	r = aZ
	hw = a0
	cT = d
	hx = d
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cU = Fn5746(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cU
	if cU == 0 {
		goto ay
	}
	cV = cT << 2
	oc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	od = *(*int32)(unsafe.Add(a, uint32(cV+oc)))
	hy = cV + aa
	cW = *(*int32)(unsafe.Add(a, uint32(hy)))
	if cW != 0 {
		goto cY
	}
	cX = hx
cZ:
	of = *(*int32)(unsafe.Add(a, uint32(cV+Z)))
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = of
	og = *(*int32)(unsafe.Add(a, uint32(od)))
	m.StepsLeft = b - 1
	oh = Fn5719(m, l0, og)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if oh != 0 {
		bb = cY
		bc = r
		dh = 1
		goto H
	}
	if cY != 0 {
		goto c0
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if a3 == 0 {
		goto ay
	}
	hI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if hI <= 0 {
		goto c1
	}
	or = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	hJ = 0
	hK = -1
	c6 = or
	K = hJ
	a4 = hJ
	z = hK
	a5 = hK
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	hL = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if hL != 0 {
		goto c3
	}
c4:
	L = 0
I:
	if L == 0 {
		goto c5
	}
	if a4 != 0 {
		goto c6
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	hS = 0
	if z == -1 {
		goto c7
	}
	if z < a8 {
		goto c8
	}
	hT = K
c9:
	if a8 < z {
		goto da
	}
	hU = z
db:
	ai = hS
	a9 = hU
	aj = hT
J:
	hV = K + 1
	if hI != hV {
		c6 = c6 + 4
		K = hV
		a4 = ai
		z = a9
		a5 = aj
		goto c2
	}
	hW = ai
	db = aj
dc:
	m.StepsLeft = b - 1
	Fn5715(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if db != -1 {
		goto dd
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(N)))
	h0 = hZ - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = h0
	h1 = hX + hZ<<2 - 4
	ox = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = 0
	dc = ox
	h2 = h0
de:
	if 0 < h2 {
		goto df
	}
	h7 = N
dg:
	m.StepsLeft = b - 1
	Fn5717(m, l0, h7)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	if hW != 0 {
		ba = dc
		dg = L
		goto K
	}
	h8 = dc
	df = L
dh:
	if df != 0 {
		goto di
	}
	h9 = 8552114
dj:
	ia = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 12, h9, ia, ia)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h8
	di = 0
az:
	id = di
	ie = -1
dk:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bY
	if base.B2i32(a1 == 0)|base.B2i32(a1 == w) != 0 {
		goto aA
	}
	dj = a1
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(dj)+28))
	if be == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = dj
	if be != w {
		dj = be
		goto dl
	}
aA:
	if id == 0 {
		goto aB
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if oI <= fq {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn5723(m, l0, fq)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
aB:
	oK = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[oK].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[oM].(func(*base.Module, int32))(m, aa)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	c = ie
	goto b
cI:
	fr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fr != 0 {
		goto dm
	}
dn:
	aB = 0
L:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aB
	goto cJ
dm:
	t = fr
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if 20 < uint32(fs) {
		aB = t
		goto L
	}
	ft = int32(1) << (uint(fs) % 32)
	if ft&1573248 != 0 {
		goto f
	}
	if ft&24 == 0 {
		aB = t
		goto L
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if nc&4 != 0 {
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if fu == 0 {
		goto f
	}
	bZ = fu
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	switch nd {
	case 0:
		goto f
	default:
		aB = t
		goto L
	case 9, 10, 13, 32:
		goto dq
	}
dr:
	goto dn
f:
	fv = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if fv != 0 {
		t = fv
		goto do
	}
	goto dr
dq:
	bZ = bZ + 1
	goto dp
cK:
	ng = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	fy = nh
	goto cL
cM:
	u = fA
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 20 < uint32(fB) {
		aC = u
		goto F
	}
	fC = int32(1) << (uint(fB) % 32)
	if fC&1573248 != 0 {
		goto g
	}
	if fC&24 == 0 {
		aC = u
		goto F
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if nj&4 != 0 {
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if fD == 0 {
		goto g
	}
	b1 = fD
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	switch nk {
	case 0:
		goto g
	default:
		aC = u
		goto F
	case 9, 10, 13, 32:
		goto du
	}
dv:
	goto cN
g:
	fE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if fE != 0 {
		u = fE
		goto ds
	}
	goto dv
du:
	b1 = b1 + 1
	goto dt
cO:
	base.MemoryFill(m, Z, int32(0), Y)
	goto cP
cQ:
	base.MemoryFill(m, aa, int32(0), Y)
	goto cR
cS:
	v = fI
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 20 < uint32(fJ) {
		w = v
		goto G
	}
	fK = int32(1) << (uint(fJ) % 32)
	if fK&1573248 != 0 {
		goto h
	}
	if fK&24 == 0 {
		w = v
		goto G
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if np&4 != 0 {
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if fL == 0 {
		goto h
	}
	b2 = fL
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	switch nq {
	case 0:
		goto h
	default:
		w = v
		goto G
	case 9, 10, 13, 32:
		goto dy
	}
dz:
	goto cT
h:
	fM = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if fM != 0 {
		v = fM
		goto dw
	}
	goto dz
dy:
	b2 = b2 + 1
	goto dx
cU:
	e = w
	ab = d
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(nr)+4)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j == 0 {
		goto aC
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ns&1 == 0 {
		goto aC
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch nt - 1 {
	case 0:
		goto dB
	default:
		ag = e
		ah = ab
	case 2, 3:
		goto dC
	}
i:
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aZ = oa
	a0 = ag
	a1 = ah
	goto cV
dD:
	ag = 0
	ah = cR
	goto i
d:
	if p <= I {
		ag = e
		ah = ab
		goto i
	}
	hp = I << 2
	hq = aa + hp
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	if hr != 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(hp+Z))) = e
dF:
	*(*int32)(unsafe.Add(a, uint32(hq))) = e
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aY != 0 {
		goto dG
	}
	cR = e
dH:
	if aY != 0 {
		goto dI
	}
dJ:
	af = 0
M:
	if af != 0 {
		e = af
		ab = cR
		goto dA
	}
	goto dD
aC:
	hi = 0
	if p <= 0 {
		I = hi
		goto d
	}
	ae = hi
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(n4+ae<<2)))
	if hj == 0 {
		goto N
	}
	cP = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	if cP == 0 {
		goto N
	}
	hk = *(*int32)(unsafe.Add(a, uint32(cP)))
	if hk == 0 {
		goto N
	}
	aX = hk
	cQ = cP + 4
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hl == 1 {
		goto dM
	}
	if 1 < uint32(hl-3) {
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 8 < uint32(hm) {
		goto j
	}
	if int32(1)<<(uint(hm)%32)&424 != 0 {
		I = ae
		goto d
	}
j:
	hn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if hn != 0 {
		aX = hn
		cQ = cQ + 4
		goto dL
	}
N:
	ho = ae + 1
	if ho != p {
		ae = ho
		goto dK
	}
	ag = e
	ah = ab
	goto i
O:
	cL = cK - 1
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if nX&2 == 0 {
		I = cL
		goto d
	}
	cM = 0
	nY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY+cL<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(nZ)+4))
	if cN == cM {
		aW = cM
		goto P
	}
	hc = *(*int32)(unsafe.Add(a, uint32(cN)))
	if hc == 0 {
		aW = cM
		goto P
	}
	cO = cN + 4
	aV = hc
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hd == 1 {
		goto dO
	}
	if 1 < uint32(hd-3) {
		goto k
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	he = n3 - 3
	if base.B2i32(5 < uint32(he))|base.B2i32(int32(base.Ui32(int32(53))>>(uint(he)%32))&1 == 0) != 0 {
		goto k
	}
	aW = 1
P:
	hg = aW
dP:
	if hg != 0 {
		goto dQ
	}
	hh = p
dR:
	I = hh
	goto d
aD:
	if cJ == 0 {
		ag = e
		ah = ab
		goto i
	}
	cK = cJ
	goto O
dB:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if f2 != 0 {
		goto dS
	}
	ad = 0
	nM = m.G0
	aP = nM - 16
	m.G0 = aP
	if base.B2i32(j == ad)|base.B2i32(q == ad) != 0 {
		aQ = ad
		goto Q
	}
	nN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if nN == 0 {
		aQ = ad
		goto Q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gJ = base.I32_rotl(gI, int32(15))
	gK = gI ^ 15104
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if gL != 0 {
		goto dT
	}
	gR = gJ
	gS = gK
dU:
	gT = gS * 9
	cy = 0
	gU = gT * 9
	gV = 5
	cz = base.I32_rotl(base.I32_rotl(gR+gT, int32(7))*5+gU, int32(7)) * gV
	cA = cz ^ gU + base.I32_rotl(cz, int32(14))
	cB = cA ^ cz + base.I32_rotl(cA, int32(26))
	gW = cB ^ cA + base.I32_rotl(cB, gV)
	m.StepsLeft = b - 1
	nO = Fn5107(m, j, q, ad, cy, gW^cB+base.I32_rotl(gW, int32(24)), aP+12)
	a = m.M
	b = m.StepsLeft
	nP = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if nP == cy {
		aQ = cy
		goto Q
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(nO)+16))
	aQ = nQ
Q:
	m.G0 = aP + 16
	cC = aQ
dV:
	if cC != 0 {
		cK = cC
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nR = 8394162
	aS = 0
	nS = m.G0
	aT = nS - 16
	m.G0 = aT
	if base.B2i32(aR == aS)|0 != 0 {
		aU = aS
		goto R
	}
	nT = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if nT == 0 {
		aU = aS
		goto R
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	gY = base.I32_rotl(gX, int32(15))
	gZ = gX ^ 15104
	g0 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if g0 != 0 {
		goto dW
	}
	g6 = gY
	g7 = gZ
dX:
	g8 = g7 * 9
	cF = 0
	g9 = g8 * 9
	ha = 5
	cG = base.I32_rotl(base.I32_rotl(g6+g8, int32(7))*5+g9, int32(7)) * ha
	cH = cG ^ g9 + base.I32_rotl(cG, int32(14))
	cI = cH ^ cG + base.I32_rotl(cH, int32(26))
	hb = cI ^ cH + base.I32_rotl(cI, ha)
	m.StepsLeft = b - 1
	nU = Fn5107(m, aR, nR, aS, cF, hb^cI+base.I32_rotl(hb, int32(24)), aT+12)
	a = m.M
	b = m.StepsLeft
	nV = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if nV == cF {
		aU = cF
		goto R
	}
	nW = *(*int32)(unsafe.Add(a, uint32(nU)+16))
	aU = nW
R:
	m.G0 = aT + 16
	cJ = aU
	goto aD
dC:
	nu = 8403940
	aD = 0
	nv = m.G0
	aE = nv - 16
	m.G0 = aE
	if base.B2i32(j == aD)|0 != 0 {
		aF = aD
		goto S
	}
	nw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if nw == 0 {
		aF = aD
		goto S
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fO = base.I32_rotl(fN, int32(15))
	fP = fN ^ 15104
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if fQ != 0 {
		goto dY
	}
	fW = fO
	fX = fP
dZ:
	fY = fX * 9
	b5 = 0
	fZ = fY * 9
	f0 = 5
	b6 = base.I32_rotl(base.I32_rotl(fW+fY, int32(7))*5+fZ, int32(7)) * f0
	b7 = b6 ^ fZ + base.I32_rotl(b6, int32(14))
	b8 = b7 ^ b6 + base.I32_rotl(b7, int32(26))
	f1 = b8 ^ b7 + base.I32_rotl(b8, f0)
	m.StepsLeft = b - 1
	nx = Fn5107(m, j, nu, aD, b5, f1^b8+base.I32_rotl(f1, int32(24)), aE+12)
	a = m.M
	b = m.StepsLeft
	ny = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if ny == b5 {
		aF = b5
		goto S
	}
	nz = *(*int32)(unsafe.Add(a, uint32(nx)+16))
	aF = nz
S:
	m.G0 = aE + 16
	cJ = aF
	goto aD
dY:
	fR = fQ
	fS = fO
	fT = fP
	b3 = 8403941
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = (fT + fR&255) * 9
	fU = base.I32_rotl(b4+fS, int32(7)) * 5
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if fV != 0 {
		fR = fV
		fS = fU
		fT = b4
		b3 = b3 + 1
		goto d0
	}
	fW = fU
	fX = b4
	goto dZ
dS:
	aG = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	aH = 0
	nA = m.G0
	aI = nA - 16
	m.G0 = aI
	if base.B2i32(j == aH)|base.B2i32(q == aH) != 0 {
		ac = aH
		goto T
	}
	nB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if nB == 0 {
		ac = aH
		goto T
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f4 = base.I32_rotl(f3, int32(15))
	f5 = f3 ^ 15104
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if f6 != 0 {
		goto d1
	}
	gc = f4
	gd = f5
d2:
	aJ = gd * 9
	cb = base.I32_rotl(gc+aJ, int32(7)) * 5
	if aG == 0 {
		ce = cb
		cf = aJ
		goto aE
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if ge == 0 {
		ce = cb
		cf = aJ
		goto aE
	}
	gf = ge
	gg = cb
	gh = aJ
	cc = aG + 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = (gh + gf&255) * 9
	gi = base.I32_rotl(cd+gg, int32(7)) * 5
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if gj != 0 {
		gf = gj
		gg = gi
		gh = cd
		cc = cc + 1
		goto d3
	}
	ce = gi
	cf = cd
aE:
	cg = 0
	gk = cf * 9
	gl = 5
	ch = base.I32_rotl(ce+gk, int32(7)) * gl
	ci = ch ^ gk + base.I32_rotl(ch, int32(14))
	cj = ci ^ ch + base.I32_rotl(ci, int32(26))
	gm = cj ^ ci + base.I32_rotl(cj, gl)
	m.StepsLeft = b - 1
	nC = Fn5107(m, j, q, aG, cg, gm^cj+base.I32_rotl(gm, int32(24)), aI+12)
	a = m.M
	b = m.StepsLeft
	nD = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if nD == cg {
		ac = cg
		goto T
	}
	nE = *(*int32)(unsafe.Add(a, uint32(nC)+16))
	ac = nE
T:
	m.G0 = aI + 16
	if ac != 0 {
		cK = ac
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nF = 8394162
	nG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(nG)+8))
	ck = 0
	nH = m.G0
	aM = nH - 16
	m.G0 = aM
	if base.B2i32(aK == ck)|0 != 0 {
		aO = ck
		goto U
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if nI == 0 {
		aO = ck
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	gp = base.I32_rotl(gn, int32(15))
	gq = gn ^ 15104
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if gr != 0 {
		goto d4
	}
	gx = gp
	gy = gq
d5:
	aN = gy * 9
	cn = base.I32_rotl(gx+aN, int32(7)) * 5
	if aL == 0 {
		cq = cn
		cr = aN
		goto aF
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gz == 0 {
		cq = cn
		cr = aN
		goto aF
	}
	gA = gz
	gB = cn
	gC = aN
	co = aL + 1
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = (gC + gA&255) * 9
	gD = base.I32_rotl(cp+gB, int32(7)) * 5
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if gE != 0 {
		gA = gE
		gB = gD
		gC = cp
		co = co + 1
		goto d6
	}
	cq = gD
	cr = cp
aF:
	cs = 0
	gF = cr * 9
	gG = 5
	ct = base.I32_rotl(cq+gF, int32(7)) * gG
	cu = ct ^ gF + base.I32_rotl(ct, int32(14))
	cv = cu ^ ct + base.I32_rotl(cu, int32(26))
	gH = cv ^ cu + base.I32_rotl(cv, gG)
	m.StepsLeft = b - 1
	nJ = Fn5107(m, aK, nF, aL, cs, gH^cv+base.I32_rotl(gH, int32(24)), aM+12)
	a = m.M
	b = m.StepsLeft
	nK = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if nK == cs {
		aO = cs
		goto U
	}
	nL = *(*int32)(unsafe.Add(a, uint32(nJ)+16))
	aO = nL
U:
	m.G0 = aM + 16
	cC = aO
	goto dV
d1:
	f7 = f6
	f8 = f4
	f9 = f5
	b9 = q + 1
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = (f9 + f7&255) * 9
	ga = base.I32_rotl(ca+f8, int32(7)) * 5
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if gb != 0 {
		f7 = gb
		f8 = ga
		f9 = ca
		b9 = b9 + 1
		goto d7
	}
	gc = ga
	gd = ca
	goto d2
d4:
	gs = gr
	gt = gp
	gu = gq
	cl = 8394163
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = (gu + gs&255) * 9
	gv = base.I32_rotl(cm+gt, int32(7)) * 5
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if gw != 0 {
		gs = gw
		gt = gv
		gu = cm
		cl = cl + 1
		goto d8
	}
	gx = gv
	gy = cm
	goto d5
dT:
	gM = gL
	gN = gJ
	gO = gK
	cw = q + 1
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = (gO + gM&255) * 9
	gP = base.I32_rotl(cx+gN, int32(7)) * 5
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if gQ != 0 {
		gM = gQ
		gN = gP
		gO = cx
		cw = cw + 1
		goto d9
	}
	gR = gP
	gS = cx
	goto dU
dW:
	g1 = g0
	g2 = gY
	g3 = gZ
	cD = 8394163
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = (g3 + g1&255) * 9
	g4 = base.I32_rotl(cE+g2, int32(7)) * 5
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if g5 != 0 {
		g1 = g5
		g2 = g4
		g3 = cE
		cD = cD + 1
		goto ea
	}
	g6 = g4
	g7 = cE
	goto dX
eb:
	hg = 0
	goto dP
k:
	hf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if hf != 0 {
		cO = cO + 4
		aV = hf
		goto dN
	}
	goto eb
dO:
	n0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if n0 != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	n1 = Fn5741(m, 0, aV, e)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	if n1 == 1 {
		aW = 1
		goto P
	}
	goto k
dQ:
	hh = cL
	goto dR
dM:
	n5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if n5 != 4 {
		goto j
	}
	m.StepsLeft = b - 1
	n6 = Fn5741(m, 0, aX, e)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if n6 == 1 {
		I = ae
		goto d
	}
	goto j
dE:
	*(*int32)(unsafe.Add(a, uint32(hr)+24)) = e
	goto dF
dG:
	cR = aY
	goto dH
dI:
	x = aY
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 20 < uint32(hs) {
		af = x
		goto M
	}
	ht = int32(1) << (uint(hs) % 32)
	if ht&1573248 != 0 {
		goto l
	}
	if ht&24 == 0 {
		af = x
		goto M
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if n8&4 != 0 {
		goto l
	}
	hu = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if hu == 0 {
		goto l
	}
	cS = hu
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	switch n9 {
	case 0:
		goto l
	default:
		af = x
		goto M
	case 9, 10, 13, 32:
		goto ee
	}
ef:
	goto dJ
l:
	hv = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if hv != 0 {
		x = hv
		goto ec
	}
	goto ef
ee:
	cS = cS + 1
	goto ed
aG:
	bd = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 11, bd, bd, bd)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	di = bd
	goto az
H:
	if bb != 0 {
		goto eg
	}
eh:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bc
	if dh != 0 {
		goto aG
	}
	id = 1
	ie = 0
	goto dk
cW:
	bb = aZ
	bc = aZ
	dh = 0
	goto H
ei:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bb = oF
	bc = ba
	dh = 0
	goto H
K:
	ib = *(*int32)(unsafe.Add(a, uint32(hy)))
	if ib != 0 {
		goto ej
	}
ek:
	ic = cT + 1
	if ic != p {
		r = ba
		hw = dg
		cT = ic
		hx = cX
		goto cX
	}
	goto ei
ay:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r
	goto aG
cY:
	oe = *(*int32)(unsafe.Add(a, uint32(cW)+24))
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = 0
	cX = oe
	goto cZ
c0:
	hz = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if hz != 0 {
		goto el
	}
em:
	J = 0
V:
	m.StepsLeft = b - 1
	Fn5715(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c1
	if J == c1 {
		ba = c0
		dg = c1
		goto K
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	om = *(*int32)(unsafe.Add(a, uint32(hE)))
	if om != 10 {
		goto aH
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(hE)+8))
	hF = 8436476
	if c2 == hF {
		goto en
	}
	if c2 == 0 {
		goto eo
	}
	c3 = c2
	c4 = hF
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if hG != on {
		goto eq
	}
	hH = 1
	if hG != 0 {
		c3 = c3 + hH
		c4 = c4 + hH
		goto ep
	}
	a2 = 1
W:
	if a2 == 0 {
		goto aH
	}
	ba = c0
	dg = J
	goto K
el:
	y = hz
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 20 < uint32(hA) {
		J = y
		goto V
	}
	hB = int32(1) << (uint(hA) % 32)
	if hB&1573248 != 0 {
		goto m
	}
	if hB&24 == 0 {
		J = y
		goto V
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if oj&4 != 0 {
		goto m
	}
	hC = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hC == 0 {
		goto m
	}
	cZ = hC
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	switch ok {
	case 0:
		goto m
	default:
		J = y
		goto V
	case 9, 10, 13, 32:
		goto et
	}
eu:
	goto em
m:
	hD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if hD != 0 {
		y = hD
		goto er
	}
	goto eu
et:
	cZ = cZ + 1
	goto es
aH:
	c5 = 0
	oo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	Fn5706(m, l0, 12, oo, c5, c5)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c0
	di = c5
	goto az
en:
	a2 = 1
	goto W
eo:
	a2 = 0
	goto W
eq:
	a2 = 0
	goto W
c1:
	m.StepsLeft = b - 1
	Fn5717(m, l0, a3)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	h8 = r
	df = hw
	goto dh
c3:
	A = hL
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if 20 < uint32(hM) {
		L = A
		goto I
	}
	hN = int32(1) << (uint(hM) % 32)
	if hN&1573248 != 0 {
		goto n
	}
	if hN&24 == 0 {
		L = A
		goto I
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if os&4 != 0 {
		goto n
	}
	hO = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if hO == 0 {
		goto n
	}
	c8 = hO
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	switch ot {
	case 0:
		goto n
	default:
		L = A
		goto I
	case 9, 10, 13, 32:
		goto ex
	}
ey:
	goto c4
n:
	hP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if hP != 0 {
		A = hP
		goto ev
	}
	goto ey
ex:
	c8 = c8 + 1
	goto ew
c5:
	if a4 != 0 {
		goto ez
	}
	hQ = K
eA:
	a6 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	if a4 != 0 {
		goto eB
	}
	a7 = a6
eC:
	if a7 < a6 {
		goto eD
	}
	c9 = K
eE:
	hR = 1
	if a6 < a7 {
		goto eF
	}
	da = a7
eG:
	if da != 0 {
		ai = hR
		a9 = da
		aj = c9
		goto J
	}
	hW = hR
	db = c9
	goto dc
ez:
	hQ = a5
	goto eA
eB:
	a7 = z
	goto eC
eD:
	c9 = hQ
	goto eE
eF:
	da = a6
	goto eG
c6:
	ai = 1
	a9 = z
	aj = a5
	goto J
c7:
	ai = hS
	a9 = a8
	aj = K
	goto J
c8:
	hT = a5
	goto c9
da:
	hU = a8
	goto db
dd:
	hY = hX + db<<2
	ov = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	ow = *(*int32)(unsafe.Add(a, uint32(N)))
	dc = ov
	h2 = ow
	goto de
df:
	h3 = 0
	dd = h3
	h4 = N
	h5 = h3
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(oy+dd)))
	m.StepsLeft = b - 1
	Fn5715(m, l0, oz)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	h6 = h5 + 1
	de = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	oB = *(*int32)(unsafe.Add(a, uint32(de)))
	if h6 < oB {
		dd = dd + 4
		h4 = de
		h5 = h6
		goto eH
	}
	h7 = de
	goto dg
di:
	oD = *(*int32)(unsafe.Add(a, uint32(df)+8))
	h9 = oD
	goto dj
ej:
	*(*int32)(unsafe.Add(a, uint32(ib)+24)) = cX
	goto ek
eg:
	m.StepsLeft = b - 1
	Fn5715(m, l0, bb)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	goto eh
eI:
	dm = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 6, dm, dm, dm)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	c = -1
	goto b
cu:
	ih = d
	dl = ig
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if oP == 0 {
		goto eK
	}
eL:
	m.StepsLeft = b - 1
	ii = Fn5719(m, l0, dl)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	if ii < 0 {
		goto eM
	}
	bf = ih
eN:
	if ii == -1 {
		c = bf
		goto b
	}
	ij = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	if ij != 0 {
		ih = bf
		dl = ij
		goto eJ
	}
	c = bf
	goto b
eK:
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if oQ == 0 {
		goto eI
	}
	goto eL
eM:
	bf = -1
	goto eN
cq:
	B = g
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if 20 < uint32(il) {
		o = B
		goto E
	}
	im = int32(1) << (uint(il) % 32)
	if im&1573248 != 0 {
		goto o
	}
	if im&24 == 0 {
		o = B
		goto E
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if oU&4 != 0 {
		goto o
	}
	in = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if in == 0 {
		goto o
	}
	dn = in
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	switch oV {
	case 0:
		goto o
	default:
		o = B
		goto E
	case 9, 10, 13, 32:
		goto eQ
	}
eR:
	goto cr
o:
	io = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if io != 0 {
		B = io
		goto eO
	}
	goto eR
eQ:
	dn = dn + 1
	goto eP
at:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = br | 1
	jB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if jB != 0 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
eT:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = br
eU:
	pF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if pF <= ip {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn5723(m, l0, ip)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	c = d
	goto b
X:
	m.StepsLeft = b - 1
	pm = Fn5719(m, l0, dY)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	c = pm
	goto b
au:
	an = 0
	pf = m.G0
	bq = pf - 16
	m.G0 = bq
	if base.B2i32(h == an)|base.B2i32(am == an) != 0 {
		ao = an
		goto Y
	}
	pg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if pg == 0 {
		ao = an
		goto Y
	}
	jl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	jm = base.I32_rotl(jl, int32(15))
	jn = jl ^ 15104
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if jo != 0 {
		goto eV
	}
	ju = jm
	jv = jn
eW:
	jw = jv * 9
	dU = 0
	jx = jw * 9
	jy = 5
	dV = base.I32_rotl(base.I32_rotl(ju+jw, int32(7))*5+jx, int32(7)) * jy
	dW = dV ^ jx + base.I32_rotl(dV, int32(14))
	dX = dW ^ dV + base.I32_rotl(dW, int32(26))
	jz = dX ^ dW + base.I32_rotl(dX, jy)
	m.StepsLeft = b - 1
	ph = Fn5107(m, h, am, an, dU, jz^dX+base.I32_rotl(jz, int32(24)), bq+12)
	a = m.M
	b = m.StepsLeft
	pi = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if pi == dU {
		ao = dU
		goto Y
	}
	pj = *(*int32)(unsafe.Add(a, uint32(ph)+16))
	ao = pj
Y:
	m.G0 = bq + 16
	if ao != 0 {
		dY = ao
		goto X
	}
	goto ct
cs:
	s = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if ir != 0 {
		goto eX
	}
	al = 0
	pa = m.G0
	bo = pa - 16
	m.G0 = bo
	if base.B2i32(h == al)|base.B2i32(s == al) != 0 {
		bp = al
		goto Z
	}
	pb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if pb == 0 {
		bp = al
		goto Z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i7 = base.I32_rotl(i6, int32(15))
	i8 = i6 ^ 15104
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if i9 != 0 {
		goto eY
	}
	jf = i7
	jg = i8
eZ:
	jh = jg * 9
	dN = 0
	ji = jh * 9
	jj = 5
	dO = base.I32_rotl(base.I32_rotl(jf+jh, int32(7))*5+ji, int32(7)) * jj
	dP = dO ^ ji + base.I32_rotl(dO, int32(14))
	dQ = dP ^ dO + base.I32_rotl(dP, int32(26))
	jk = dQ ^ dP + base.I32_rotl(dQ, jj)
	m.StepsLeft = b - 1
	pc = Fn5107(m, h, s, al, dN, jk^dQ+base.I32_rotl(jk, int32(24)), bo+12)
	a = m.M
	b = m.StepsLeft
	pd = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if pd == dN {
		bp = dN
		goto Z
	}
	pe = *(*int32)(unsafe.Add(a, uint32(pc)+16))
	bp = pe
Z:
	m.G0 = bo + 16
	dR = bp
e0:
	if dR != 0 {
		dY = dR
		goto X
	}
	am = 8394162
	goto au
eX:
	bg = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	bh = 0
	oY = m.G0
	bi = oY - 16
	m.G0 = bi
	if base.B2i32(h == bh)|base.B2i32(s == bh) != 0 {
		ak = bh
		goto aa
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if oZ == 0 {
		ak = bh
		goto aa
	}
	is = *(*int32)(unsafe.Add(a, uint32(h)+16))
	it = base.I32_rotl(is, int32(15))
	iu = is ^ 15104
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iv != 0 {
		goto e1
	}
	iB = it
	iC = iu
e2:
	bj = iC * 9
	dq = base.I32_rotl(iB+bj, int32(7)) * 5
	if bg == 0 {
		dt = dq
		du = bj
		goto aI
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if iD == 0 {
		dt = dq
		du = bj
		goto aI
	}
	iE = iD
	iF = dq
	iG = bj
	dr = bg + 1
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = (iG + iE&255) * 9
	iH = base.I32_rotl(ds+iF, int32(7)) * 5
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if iI != 0 {
		iE = iI
		iF = iH
		iG = ds
		dr = dr + 1
		goto e3
	}
	dt = iH
	du = ds
aI:
	dv = 0
	iJ = du * 9
	iK = 5
	dw = base.I32_rotl(dt+iJ, int32(7)) * iK
	dx = dw ^ iJ + base.I32_rotl(dw, int32(14))
	dy = dx ^ dw + base.I32_rotl(dx, int32(26))
	iL = dy ^ dx + base.I32_rotl(dy, iK)
	m.StepsLeft = b - 1
	o0 = Fn5107(m, h, s, bg, dv, iL^dy+base.I32_rotl(iL, int32(24)), bi+12)
	a = m.M
	b = m.StepsLeft
	o1 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if o1 == dv {
		ak = dv
		goto aa
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(o0)+16))
	ak = o2
aa:
	m.G0 = bi + 16
	if ak != 0 {
		dY = ak
		goto X
	}
	o3 = 8394162
	o4 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(o4)+8))
	dz = 0
	o5 = m.G0
	bl = o5 - 16
	m.G0 = bl
	if base.B2i32(h == dz)|0 != 0 {
		bn = dz
		goto ab
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o6 == 0 {
		bn = dz
		goto ab
	}
	iM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	iN = base.I32_rotl(iM, int32(15))
	iO = iM ^ 15104
	iP = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if iP != 0 {
		goto e4
	}
	iV = iN
	iW = iO
e5:
	bm = iW * 9
	dC = base.I32_rotl(iV+bm, int32(7)) * 5
	if bk == 0 {
		dF = dC
		dG = bm
		goto aJ
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if iX == 0 {
		dF = dC
		dG = bm
		goto aJ
	}
	iY = iX
	iZ = dC
	i0 = bm
	dD = bk + 1
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = (i0 + iY&255) * 9
	i1 = base.I32_rotl(dE+iZ, int32(7)) * 5
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if i2 != 0 {
		iY = i2
		iZ = i1
		i0 = dE
		dD = dD + 1
		goto e6
	}
	dF = i1
	dG = dE
aJ:
	dH = 0
	i3 = dG * 9
	i4 = 5
	dI = base.I32_rotl(dF+i3, int32(7)) * i4
	dJ = dI ^ i3 + base.I32_rotl(dI, int32(14))
	dK = dJ ^ dI + base.I32_rotl(dJ, int32(26))
	i5 = dK ^ dJ + base.I32_rotl(dK, i4)
	m.StepsLeft = b - 1
	o7 = Fn5107(m, h, o3, bk, dH, i5^dK+base.I32_rotl(i5, int32(24)), bl+12)
	a = m.M
	b = m.StepsLeft
	o8 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if o8 == dH {
		bn = dH
		goto ab
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(o7)+16))
	bn = o9
ab:
	m.G0 = bl + 16
	dR = bn
	goto e0
e1:
	iw = iv
	ix = it
	iy = iu
	do = s + 1
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = (iy + iw&255) * 9
	iz = base.I32_rotl(dp+ix, int32(7)) * 5
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if iA != 0 {
		iw = iA
		ix = iz
		iy = dp
		do = do + 1
		goto e7
	}
	iB = iz
	iC = dp
	goto e2
e4:
	iQ = iP
	iR = iN
	iS = iO
	dA = 8394163
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = (iS + iQ&255) * 9
	iT = base.I32_rotl(dB+iR, int32(7)) * 5
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if iU != 0 {
		iQ = iU
		iR = iT
		iS = dB
		dA = dA + 1
		goto e8
	}
	iV = iT
	iW = dB
	goto e5
eY:
	ja = i9
	jb = i7
	jc = i8
	dL = s + 1
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = (jc + ja&255) * 9
	jd = base.I32_rotl(dM+jb, int32(7)) * 5
	je = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if je != 0 {
		ja = je
		jb = jd
		jc = dM
		dL = dL + 1
		goto e9
	}
	jf = jd
	jg = dM
	goto eZ
eV:
	jp = jo
	jq = jm
	jr = jn
	dS = am + 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = (jr + jp&255) * 9
	js = base.I32_rotl(dT+jq, int32(7)) * 5
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if jt != 0 {
		jp = jt
		jq = js
		jr = dT
		dS = dS + 1
		goto fa
	}
	ju = js
	jv = dT
	goto eW
eS:
	jC = k
	bs = d
	dZ = jB
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d0 = Fn5746(m, l0, jC)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn5719(m, l0, dZ)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if bt == 0 {
		goto fc
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn5715(m, l0, pB)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	P = bs
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d0
	jJ = *(*int32)(unsafe.Add(a, uint32(dZ)+32))
	if jJ != 0 {
		jC = d0
		bs = P
		dZ = jJ
		goto fb
	}
	if P != 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = br
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = jK
	if bt == jK {
		goto eU
	}
	if br&1 != 0 {
		goto fe
	}
	m.StepsLeft = b - 1
	Fn5709(m, l0)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	c = bt
	goto b
fc:
	if bs == 0 {
		goto ff
	}
	O = bs
fg:
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if jD != 0 {
		goto fh
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bu == 0 {
		P = O
		goto ac
	}
	pu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 0 < pu {
		goto fi
	}
	jI = bu
fj:
	m.StepsLeft = b - 1
	Fn5717(m, l0, jI)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	P = O
	goto ac
ff:
	m.StepsLeft = b - 1
	pq = Fn5722(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	O = pq
	goto fg
fh:
	m.StepsLeft = b - 1
	ps = Fn5721(m, l0, O, jD)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	P = O
	goto ac
fi:
	jE = 0
	d1 = jE
	jF = bu
	jG = jE
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = *(*int32)(unsafe.Add(a, uint32(jF)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(pv+d1)))
	m.StepsLeft = b - 1
	px = Fn5721(m, l0, O, pw)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	jH = jG + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	pz = *(*int32)(unsafe.Add(a, uint32(d2)))
	if jH < pz {
		d1 = d1 + 4
		jF = d2
		jG = jH
		goto fk
	}
	jI = d2
	goto fj
fd:
	m.StepsLeft = b - 1
	Fn5715(m, l0, d0)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = P
	goto eT
fe:
	c = bt
	goto b
cj:
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if pI == 0 {
		goto ce
	}
	goto ck
cl:
	d4 = -1
	goto cm
cn:
	jP = *(*int32)(unsafe.Add(a, uint32(d3)+32))
	if jP != 0 {
		d3 = jP
		jN = d4
		goto ci
	}
	goto co
cp:
	c = -1
	goto b
cg:
	c = -1
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = jY
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	c = 0
	goto b
D:
	m.StepsLeft = b - 1
	Fn5717(m, l0, eo)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	goto ad
C:
	if C == 0 {
		goto ad
	}
	eo = C
	goto D
B:
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn5715(m, l0, qN)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto C
fl:
	en = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 6, en, en, en)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	goto B
bT:
	kC = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 37, 8407613, kC, kC)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto B
bS:
	p1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if p1 <= 0 {
		goto fm
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(i)))
	jZ = 0
	d7 = jZ
	D = jZ
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(p3+d7<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j1 != 0 {
		goto fo
	}
	kg = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 37, 8407613, kg, kg)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
aK:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if kh == 0 {
		R = D
		goto p
	}
	m.StepsLeft = b - 1
	Fn5715(m, l0, kh)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	R = D
p:
	ki = d7 + 1
	qj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ki < qj {
		d7 = ki
		D = R
		goto fn
	}
	el = Q
	kw = R
	kx = p2
	goto b6
fm:
	eo = Q
	goto D
fp:
	ed = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 6, ed, ed, ed)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	goto aK
fo:
	d8 = j1
	j2 = 0
	j3 = j0
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j3 == 0 {
		goto fr
	}
fs:
	m.StepsLeft = b - 1
	j4 = Fn5719(m, l0, d8)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	if j4 < 0 {
		goto ft
	}
	d9 = j2
fu:
	if j4 == -1 {
		goto aL
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d8)+32))
	if j5 == 0 {
		goto aL
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	d8 = j5
	j2 = d9
	j3 = p6
	goto fq
fv:
	if d9 != 0 {
		goto aK
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j6 != 0 {
		goto fw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bv == 0 {
		R = D
		goto p
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 0 < p9 {
		goto fx
	}
	ke = bv
	kf = D
fy:
	m.StepsLeft = b - 1
	Fn5717(m, l0, ke)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	R = kf
	goto p
fr:
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p4 == 0 {
		goto fp
	}
	goto fs
ft:
	d9 = -1
	goto fu
aL:
	goto fv
fw:
	m.StepsLeft = b - 1
	p7 = Fn5721(m, l0, i, j6)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	j7 = 1
	if p7 == j7 {
		goto fz
	}
	j8 = D
fA:
	R = j8
	goto p
fz:
	j8 = j7
	goto fA
fx:
	j9 = 0
	ea = j9
	ka = bv
	kb = j9
	kc = D
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qa = *(*int32)(unsafe.Add(a, uint32(ka)+8))
	qb = *(*int32)(unsafe.Add(a, uint32(qa+ea)))
	m.StepsLeft = b - 1
	qc = Fn5721(m, l0, i, qb)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	if qc == 1 {
		goto fC
	}
	eb = kc
fD:
	kd = kb + 1
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	qe = *(*int32)(unsafe.Add(a, uint32(ec)))
	if kd < qe {
		ea = ea + 4
		ka = ec
		kb = kd
		kc = eb
		goto fB
	}
	ke = ec
	kf = eb
	goto fy
fC:
	eb = 1
	goto fD
bV:
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ql == 0 {
		goto fl
	}
	goto bW
bX:
	ef = -1
	goto bY
bZ:
	km = *(*int32)(unsafe.Add(a, uint32(ee)+32))
	if km != 0 {
		ee = km
		kk = ef
		goto bU
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	qn = Fn5721(m, l0, i, ko)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	if qn == 1 {
		bx = C
		S = kn
		goto b7
	}
	goto C
b2:
	kp = 0
	eh = kp
	kq = bw
	kr = kp
	ks = eg
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qq = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	qr = *(*int32)(unsafe.Add(a, uint32(qq+eh)))
	m.StepsLeft = b - 1
	qs = Fn5721(m, l0, i, qr)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	if qs == 1 {
		goto fF
	}
	ei = ks
fG:
	kt = kr + 1
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	qu = *(*int32)(unsafe.Add(a, uint32(ej)))
	if kt < qu {
		eh = eh + 4
		kq = ej
		kr = kt
		ks = ei
		goto fE
	}
	ek = ej
	ku = ei
	goto b3
fF:
	ei = 1
	goto fG
b4:
	kv = ek
	goto b5
b8:
	qx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(qx+S<<2)))
	m.StepsLeft = b - 1
	qz = Fn5746(m, l0, qy)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = qz
	C = bx
	goto as
b9:
	m.StepsLeft = b - 1
	qB = Fn5722(m, l0, ky)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if kz == 0 {
		goto ad
	}
	ap = kz
	goto ca
cb:
	em = S << 2
	kA = S
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(qE+em)))
	m.StepsLeft = b - 1
	qG = Fn5746(m, l0, qF)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qI = Fn5721(m, l0, ap, qG)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	kB = kA + 1
	qK = *(*int32)(unsafe.Add(a, uint32(i)))
	if kB < qK {
		em = em + 4
		kA = kB
		goto fH
	}
	goto cc
fI:
	es = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 6, es, es, es)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	goto ar
bP:
	ep = kD
	kE = 0
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if qR == 0 {
		goto fK
	}
fL:
	m.StepsLeft = b - 1
	kF = Fn5719(m, l0, ep)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	if kF < 0 {
		goto fM
	}
	eq = kE
fN:
	if kF != -1 {
		goto fO
	}
fP:
	if eq != 0 {
		goto ar
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if kH != 0 {
		goto fQ
	}
	m.StepsLeft = b - 1
	er = Fn5722(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = er
	if er == 0 {
		goto fR
	}
	m.StepsLeft = b - 1
	q0 = Fn5721(m, l0, er, bz)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	q4 = Fn5721(m, l0, q2, q3)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
fS:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q6 <= T {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn5723(m, l0, T)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	c = d
	goto b
fK:
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if qS == 0 {
		goto fI
	}
	goto fL
fM:
	eq = -1
	goto fN
fO:
	kG = *(*int32)(unsafe.Add(a, uint32(ep)+32))
	if kG != 0 {
		ep = kG
		kE = eq
		goto fJ
	}
	goto fP
fQ:
	m.StepsLeft = b - 1
	qU = Fn5721(m, l0, kH, bz)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	goto fS
fR:
	m.StepsLeft = b - 1
	Fn5715(m, l0, bz)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by
	kI = -1
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if qY <= T {
		c = kI
		goto b
	}
	m.StepsLeft = b - 1
	Fn5723(m, l0, T)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	c = kI
	goto b
bQ:
	m.StepsLeft = b - 1
	Fn5715(m, l0, kK)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	goto bR
bl:
	E = g
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if 20 < uint32(kL) {
		f = E
		goto y
	}
	kM = int32(1) << (uint(kL) % 32)
	if kM&1573248 != 0 {
		goto q
	}
	if kM&24 == 0 {
		f = E
		goto y
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rd&4 != 0 {
		goto q
	}
	kN = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if kN == 0 {
		goto q
	}
	eu = kN
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	switch re {
	case 0:
		goto q
	default:
		f = E
		goto y
	case 9, 10, 13, 32:
		goto fV
	}
fW:
	goto bm
q:
	kO = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if kO != 0 {
		E = kO
		goto fT
	}
	goto fW
fV:
	eu = eu + 1
	goto fU
bn:
	rf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kP = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 22, rf, kP, kP)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	kQ = -1
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rh&1 != 0 {
		c = kQ
		goto b
	}
	m.StepsLeft = b - 1
	Fn5709(m, l0)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	c = kQ
	goto b
bo:
	ev = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 23, ev, ev, ev)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	kR = -1
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rl&1 != 0 {
		c = kR
		goto b
	}
	m.StepsLeft = b - 1
	Fn5709(m, l0)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	c = kR
	goto b
bp:
	kS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if kS != 0 {
		goto fX
	}
fY:
	bA = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bA
	if et == 0 {
		c = d
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if kX == 0 {
		c = d
		goto b
	}
	bB = kX
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if kY == 13 {
		goto f0
	}
	eB = kY
	k2 = bB
f1:
	if eB == 19 {
		goto f2
	}
	k5 = eB
f3:
	if k5&-2 == 22 {
		goto af
	}
	c = 0
	goto b
fX:
	F = kS
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if 20 < uint32(kT) {
		bA = F
		goto ae
	}
	kU = int32(1) << (uint(kT) % 32)
	if kU&1573248 != 0 {
		goto r
	}
	if kU&24 == 0 {
		bA = F
		goto ae
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if ro&4 != 0 {
		goto r
	}
	kV = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if kV == 0 {
		goto r
	}
	ew = kV
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	switch rp {
	case 0:
		goto r
	default:
		bA = F
		goto ae
	case 9, 10, 13, 32:
		goto f6
	}
f7:
	goto fY
r:
	kW = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if kW != 0 {
		F = kW
		goto f4
	}
	goto f7
f6:
	ew = ew + 1
	goto f5
f8:
	c = 0
	goto b
af:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bC <= 0 {
		goto f9
	}
	k7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bC - k7
	rv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k8 = rv + bC*24
	if bC != k7 {
		goto ga
	}
	eG = 0
gb:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = eG
	U = k8 - 24
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if rw&1 != 0 {
		goto gc
	}
	eH = eG
gd:
	if eH != 0 {
		bB = eH
		goto fZ
	}
	goto f8
f0:
	ex = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ex == ey {
		goto ge
	}
	if ex == 0 {
		goto gf
	}
	if ey == 0 {
		goto gg
	}
	ez = ex
	eA = ey
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if kZ != rq {
		goto gi
	}
	k0 = 1
	if kZ != 0 {
		ez = ez + k0
		eA = eA + k0
		goto gh
	}
	aq = 1
s:
	if aq != 0 {
		goto af
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	rr = *(*int32)(unsafe.Add(a, uint32(k1)))
	eB = rr
	k2 = k1
	goto f1
ge:
	aq = 1
	goto s
gf:
	aq = 0
	goto s
gg:
	aq = 0
	goto s
gi:
	aq = 0
	goto s
f2:
	eC = *(*int32)(unsafe.Add(a, uint32(k2)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eC == eD {
		goto gj
	}
	if eC == 0 {
		goto gk
	}
	if eD == 0 {
		goto gl
	}
	eE = eC
	eF = eD
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if k3 != rs {
		goto gn
	}
	k4 = 1
	if k3 != 0 {
		eE = eE + k4
		eF = eF + k4
		goto gm
	}
	ar = 1
t:
	if ar != 0 {
		goto af
	}
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	k5 = ru
	goto f3
gj:
	ar = 1
	goto t
gk:
	ar = 0
	goto t
gl:
	ar = 0
	goto t
gn:
	ar = 0
	goto t
f9:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k6
	c = k6
	goto b
ga:
	eG = k8 - 48
	goto gb
gc:
	k9 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if k9 != 0 {
		goto gp
	}
gq:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 0
	la = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if la != 0 {
		goto gr
	}
gs:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = lb
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = lb
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eH = rB
	goto gd
gp:
	rx = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[rx].(func(*base.Module, int32))(m, k9)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	goto gq
gr:
	rz = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[rz].(func(*base.Module, int32))(m, la)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	goto gs
bq:
	lc = -1
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rE&1 != 0 {
		c = lc
		goto b
	}
	m.StepsLeft = b - 1
	Fn5709(m, l0)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	c = lc
	goto b
br:
	m.StepsLeft = b - 1
	Fn5723(m, l0, et)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	goto bs
bu:
	eI = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eI == eJ {
		goto gt
	}
	if eI == 0 {
		goto gu
	}
	if eJ == 0 {
		goto gv
	}
	eK = eI
	eL = eJ
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if lg != rH {
		goto gx
	}
	lh = 1
	if lg != 0 {
		eK = eK + lh
		eL = eL + lh
		goto gw
	}
	as = 1
u:
	if as != 0 {
		goto ak
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	rI = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = li
	eM = rI
	goto bv
gt:
	as = 1
	goto u
gu:
	as = 0
	goto u
gv:
	as = 0
	goto u
gx:
	as = 0
	goto u
bw:
	eN = *(*int32)(unsafe.Add(a, uint32(lj)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eN == eO {
		goto gy
	}
	if eN == 0 {
		goto gz
	}
	if eO == 0 {
		goto gA
	}
	eP = eN
	eQ = eO
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if lk != rJ {
		goto gC
	}
	ll = 1
	if lk != 0 {
		eP = eP + ll
		eQ = eQ + ll
		goto gB
	}
	at = 1
v:
	if at != 0 {
		goto ak
	}
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	lm = rL
	goto bx
gy:
	at = 1
	goto v
gz:
	at = 0
	goto v
gA:
	at = 0
	goto v
gC:
	at = 0
	goto v
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto e
bz:
	eR = lo - 48
	goto bA
bB:
	lp = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if lp != 0 {
		goto gD
	}
gE:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 0
	lq = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if lq != 0 {
		goto gF
	}
gG:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = lr
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = lr
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eS = rS
	goto bC
gD:
	rO = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[rO].(func(*base.Module, int32))(m, lp)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	goto gE
gF:
	rQ = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[rQ].(func(*base.Module, int32))(m, lq)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto gG
bD:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bF - 4
	goto bE
bF:
	lu = -1
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rU&1 != 0 {
		c = lu
		goto b
	}
	m.StepsLeft = b - 1
	Fn5709(m, l0)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	c = lu
	goto b
ao:
	m.StepsLeft = b - 1
	s3 = Fn5714(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	fb = mk
	fc = s3
	goto ap
bG:
	tP = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	eU = Fn5712(m, l0, f)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = lx
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eU
	ly = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if lz == lx {
		eW = -1
		goto aM
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	W = Fn5048(m, lz, 2970, l0)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = lB
	if ly == lB {
		goto aN
	}
	n = ly
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(r3)+4)) = n
	r4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	switch r4 - 1 {
	case 0:
		goto gI
	default:
	case 2, 3:
		goto gJ
	}
ag:
	lM = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if lM != 0 {
		n = lM
		goto gH
	}
aN:
	lN = 0
	m.StepsLeft = b - 1
	sh = Fn5050(m, W, lN, lN)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	switch sh {
	case 0:
		goto gK
	case 1:
		goto gL
	default:
	}
aO:
	m.StepsLeft = b - 1
	Fn5049(m, W)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = lA
	eW = -1
aM:
	sq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = tP
	lP = *(*int32)(unsafe.Add(a, uint32(sq)+4))
	m.StepsLeft = b - 1
	Fn5715(m, l0, eU)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	if eW != 0 {
		goto gM
	}
	bH = au
gN:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if eX != 0 {
		goto gO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bJ != 0 {
		goto gP
	}
gQ:
	if bH == 0 {
		mk = bJ
		goto ao
	}
	fb = bJ
	fc = -1
	goto ap
aP:
	sf = *(*int32)(unsafe.Add(a, uint32(lJ)+8))
	lL = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, lK, sf, lL, lL)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	goto aN
gI:
	lG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if lH != 0 {
		goto gR
	}
	m.StepsLeft = b - 1
	sd = Fn5050(m, W, lG, l0)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	lI = sd
gS:
	if 0 <= lI {
		goto ag
	}
	lJ = n
	lK = 38
	goto aP
gJ:
	if n == 0 {
		goto aQ
	}
	lC = 1
	r5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(lC) < uint32(r5-3) {
		goto aQ
	}
	lD = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if lD == 0 {
		lE = lC
		goto gT
	}
	eV = lD
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	switch r6 {
	case 0:
		goto gV
	default:
	case 9, 10, 13, 32:
		goto gW
	}
aQ:
	lE = 0
gT:
	lF = lE
gX:
	if lF != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	r7 = Fn5050(m, W, 8403940, l0)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	if 0 <= r7 {
		goto ag
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	lJ = r9
	lK = 39
	goto aP
gV:
	lF = 1
	goto gX
gW:
	eV = eV + 1
	goto gU
gR:
	sa = *(*int32)(unsafe.Add(a, uint32(lH)+8))
	m.StepsLeft = b - 1
	sb = Fn5054(m, W, lG, sa, l0)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	lI = sb
	goto gS
gL:
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(sn)+4)) = 0
	m.StepsLeft = b - 1
	Fn5049(m, W)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = lA
	eW = sp
	goto aM
gK:
	lO = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 22, 8762000, lO, lO)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if sk&1 != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn5709(m, l0)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	goto aO
gM:
	bH = -1
	goto gN
gO:
	ss = *(*int32)(unsafe.Add(a, uint32(eX)))
	if ss <= 0 {
		goto gY
	}
	eY = 0
	lQ = eX
	lR = d
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	st = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	lS = *(*int32)(unsafe.Add(a, uint32(st+eY)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lS
	*(*int32)(unsafe.Add(a, uint32(lS)+4)) = lP
	m.StepsLeft = b - 1
	su = Fn5714(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	if su == 0 {
		goto g0
	}
	lT = lR + 1
	lU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sw = *(*int32)(unsafe.Add(a, uint32(lU)))
	if lT < sw {
		eY = eY + 4
		lQ = lU
		lR = lT
		goto gZ
	}
gY:
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = sx | 1
	m.StepsLeft = b - 1
	Fn5716(m, l0)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	lV = 1
g1:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sz = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 0 < sz {
		goto g2
	}
	l2 = eZ
g3:
	m.StepsLeft = b - 1
	Fn5717(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bI
	if base.B2i32(bH == bI)&lV == bI {
		bM = bH
		goto aq
	}
	bN = -1
	bO = bI
	goto z
g0:
	lV = 0
	goto g1
g2:
	lW = 0
	e0 = lW
	lX = eZ
	lY = lW
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = *(*int32)(unsafe.Add(a, uint32(lX)+8))
	sB = *(*int32)(unsafe.Add(a, uint32(sA+e0)))
	m.StepsLeft = b - 1
	Fn5715(m, l0, sB)
	a = m.M
	b = m.StepsLeft
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	lZ = lY + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sD = *(*int32)(unsafe.Add(a, uint32(e1)))
	if lZ < sD {
		e0 = e0 + 4
		lX = e1
		lY = lZ
		goto g4
	}
	l2 = e1
	goto g3
gP:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = lP
	goto gQ
g5:
	e5 = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 6, e5, e5, e5)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	e6 = -1
	goto an
bH:
	e3 = e2
	l3 = d
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if sF == 0 {
		goto g7
	}
g8:
	m.StepsLeft = b - 1
	l4 = Fn5719(m, l0, e3)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if l4 < 0 {
		goto g9
	}
	e4 = l3
ha:
	if l4 != -1 {
		goto hb
	}
hc:
	e6 = e4
	goto an
g7:
	sG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if sG == 0 {
		goto g5
	}
	goto g8
g9:
	e4 = -1
	goto ha
hb:
	l5 = *(*int32)(unsafe.Add(a, uint32(e3)+32))
	if l5 != 0 {
		e3 = l5
		l3 = e4
		goto g6
	}
	goto hc
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bG
	sL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l7 = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 25, sL, l7, l7)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto bJ
bK:
	sP = *(*int32)(unsafe.Add(a, uint32(e7)))
	if sP <= 0 {
		goto hd
	}
	e8 = 0
	l9 = e7
	ma = d
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ+e8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = sR
	m.StepsLeft = b - 1
	sS = Fn5714(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	if sS == 0 {
		goto hf
	}
	mb = ma + 1
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sU = *(*int32)(unsafe.Add(a, uint32(mc)))
	if mb < sU {
		e8 = e8 + 4
		l9 = mc
		ma = mb
		goto he
	}
hd:
	sV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = sV | 1
	m.StepsLeft = b - 1
	Fn5716(m, l0)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	md = 1
hg:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sX = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 0 < sX {
		goto hh
	}
	mi = e9
hi:
	m.StepsLeft = b - 1
	Fn5717(m, l0, mi)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bL
	if base.B2i32(av == bL)&md == bL {
		bM = av
		goto aq
	}
	bN = -1
	bO = bL
	goto z
hf:
	md = 0
	goto hg
hh:
	sY = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	bK = 0
	me = sY
	mf = d
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(bK+me)))
	m.StepsLeft = b - 1
	Fn5715(m, l0, sZ)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	mg = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	*(*int32)(unsafe.Add(a, uint32(mg+bK))) = 0
	mh = mf + 1
	s1 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if mh < s1 {
		bK = bK + 4
		me = mg
		mf = mh
		goto hj
	}
	mi = fa
	goto hi
bL:
	bN = bM
	bO = 0
	goto z
bM:
	ml = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ml != 0 {
		goto hk
	}
hl:
	bP = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bP
	goto bN
hk:
	G = ml
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 20 < uint32(mm) {
		bP = G
		goto ah
	}
	mn = int32(1) << (uint(mm) % 32)
	if mn&1573248 != 0 {
		goto w
	}
	if mn&24 == 0 {
		bP = G
		goto ah
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s6&4 != 0 {
		goto w
	}
	mo = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if mo == 0 {
		goto w
	}
	fd = mo
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	switch s7 {
	case 0:
		goto w
	default:
		bP = G
		goto ah
	case 9, 10, 13, 32:
		goto ho
	}
hp:
	goto hl
w:
	mp = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if mp != 0 {
		G = mp
		goto hm
	}
	goto hp
ho:
	fd = fd + 1
	goto hn
bO:
	if bF&1 != 0 {
		c = bN
		goto b
	}
	m.StepsLeft = b - 1
	Fn5709(m, l0)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	c = 0
	goto b
bj:
	aw = g
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if 8 < uint32(mr) {
		goto hr
	}
	if int32(1)<<(uint(mr)%32)&408 == 0 {
		goto hs
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if ms != 0 {
		aw = ms
		goto hq
	}
	goto bk
hr:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aw
	c = d
	goto b
hs:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aw
	c = d
	goto b
bi:
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(tq)+4)) = 0
	goto aj
bh:
	to = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	my = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 31, to, my, my)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	goto aj
ht:
	tj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+8))
	mw = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 28, tk, mw, mw)
	a = m.M
	b = m.StepsLeft
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	mx = -1
	if ax == 0 {
		c = mx
		goto b
	}
	tm = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[tm].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	c = mx
	goto b
be:
	bQ = g
	ax = 0
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	switch tb - 1 {
	case 0:
		goto ht
	default:
		bR = ax
	case 2, 3:
		goto hv
	}
hw:
	mt = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	if mt != 0 {
		bQ = mt
		ax = bR
		goto hu
	}
	if bR != 0 {
		fe = bR
		goto bg
	}
	goto bf
hv:
	tc = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	m.StepsLeft = b - 1
	td = Fn5036(m, ax, tc)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	bR = td
	goto hw
bd:
	*(*int32)(unsafe.Add(a, uint32(mD)+4)) = 0
	goto ai
bc:
	tF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mG = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 32, tF, mG, mG)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	goto ai
hx:
	tA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+8))
	mE = 0
	m.StepsLeft = b - 1
	Fn5706(m, l0, 29, tB, mE, mE)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	mF = -1
	if ay == 0 {
		c = mF
		goto b
	}
	tD = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[tD].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	c = mF
	goto b
a9:
	bS = g
	ay = 0
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tt = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	switch tt - 1 {
	case 0:
		goto hx
	default:
		bT = ay
	case 2, 3:
		goto hz
	}
hA:
	mz = *(*int32)(unsafe.Add(a, uint32(bS)+24))
	if mz != 0 {
		bS = mz
		ay = bT
		goto hy
	}
	if bT != 0 {
		ff = bT
		goto bb
	}
	goto ba
hz:
	tu = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	m.StepsLeft = b - 1
	tv = Fn5036(m, ay, tu)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	bT = tv
	goto hA
a7:
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if mI == 0 {
		goto hB
	}
	mJ = d
hC:
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = tK + 1
	tL = *(*int32)(unsafe.Add(a, uint32(l0)))
	mK = mI
	mL = tL
	mM = mJ
	goto a8
hB:
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mJ = tJ
	goto hC
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, g, T, p, q, U, r, s, V, h, W, X, Y, t int32
	var Z, aa, ab, ac, u, ad, ae, v, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, w, av, aw, ax, x, ay, y, az int32
	var z, aA, aB, aC, aD, aE, aF, A, aG, B, C, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, D, aS, E, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, d, F, i, G, H, I, J int32
	var j, k, l, K, L, N, O, n, P, Q, R, S, e int32
	_, _, _ = aD, aW, aZ
	if l1 == 0 {
		goto f
	}
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		d = o
		goto b
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a7 = Fn5748(m, l0, a6, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = a7
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	P = -1
	Q = 2
	if d == Q {
		goto z
	}
	R = P
A:
	if f != 2 {
		goto B
	}
	S = R
C:
	e = S
c:
	if F != 0 {
		c = F
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5701(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a4 = Fn5748(m, l0, a2, a3)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = a4
	goto b
h:
	d = 0
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aZ = Fn5748(m, l0, aY, 7)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = 1
	goto b
k:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aW = Fn5748(m, l0, aV, 5)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = 1
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D != 0 {
		goto D
	}
E:
	E = 1
F:
	m.StepsLeft = b - 1
	aT = Fn5698(m, l0, aR, E, 2)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
	goto b
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aP = Fn5748(m, l0, aO, 19)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
	goto b
r:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn5748(m, l0, aK, 18)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aL
	goto b
m:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aI = Fn5698(m, l0, aH, 5, 8)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto b
p:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	A = Fn5751(m, l0, aF, g)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if A != 0 {
		goto G
	}
	B = 0
H:
	if A == 2 {
		goto I
	}
	C = B
J:
	d = C
	goto b
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, au, 1067, 8740455, w, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ax != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay == 0 {
		goto K
	}
	z = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, x, 1056, 8736443, z, z)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aD = Fn5748(m, l0, aB, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = 0
	goto b
j:
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, ac, 1068, 8757002, u, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, ae, 1068, 8757002, v, v)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ai = Fn5700(m, l0, ag, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto L
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ap = Fn5700(m, l0, an, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		d = o
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ar, 1016, 8736655, as, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = -1
	goto b
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if T != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto O
	}
	s = 8510066
P:
	m.StepsLeft = b - 1
	Fn5687(m, l0, p, 1101, 8734306, s, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto Q
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
N:
	q = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, p, 1101, 8731300, q, q)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
O:
	s = r
	goto P
Q:
	W = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn5748(m, l0, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = t - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aa)
	d = t
	goto b
L:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ak, 1015, 8736692, al, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto M
K:
	y = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, x, 1000, 8736391, y, y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
G:
	B = -1
	goto H
I:
	C = 2
	goto J
D:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if aS == 5 {
		E = 9
		goto F
	}
	goto E
t:
	N = -1
	if d == N {
		goto R
	}
	O = 1
S:
	e = O
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto T
	}
	K = 0
U:
	if f == 2 {
		goto V
	}
	L = K
W:
	e = L
	goto c
w:
	e = f
	goto c
v:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto X
	}
	if d == 0 {
		goto Y
	}
	G = -1
	H = 2
	if d == H {
		goto Z
	}
	I = G
aa:
	if f != 2 {
		goto ab
	}
	J = I
ac:
	e = J
	goto c
X:
	e = d
	goto c
Y:
	e = f
	goto c
Z:
	I = H
	goto aa
ab:
	J = G
	goto ac
T:
	K = l
	goto U
V:
	L = l
	goto W
R:
	O = N
	goto S
x:
	e = d
	goto c
y:
	e = f
	goto c
z:
	R = Q
	goto A
B:
	S = P
	goto C
}
func Fn5749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, g, N, p, q, O, r, s, P, h, Q, R, S, t int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, u, ao, v, w, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, x, aA, y, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, d, z, i, A, B, C, D, j, k int32
	var l, E, F, G, H, n, I, J, K, L, e int32
	_, _, _ = al, aE, aH
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = o
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aP = Fn5749(m, l0, aO, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	I = -1
	J = 2
	if d == J {
		goto y
	}
	K = I
z:
	if f != 2 {
		goto A
	}
	L = K
B:
	e = L
c:
	if z != 0 {
		c = z
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5701(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aM = Fn5749(m, l0, aK, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
	goto b
g:
	d = 0
	goto b
k:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aH = Fn5749(m, l0, aG, 7)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aE = Fn5749(m, l0, aD, 5)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = 1
	goto b
h:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x != 0 {
		goto C
	}
D:
	y = 2
E:
	m.StepsLeft = b - 1
	aB = Fn5698(m, l0, az, y, 2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto b
r:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ax = Fn5753(m, l0, aw, 19)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = ax
	goto b
q:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	at = Fn5752(m, l0, as, 18)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = at
	goto b
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aq = Fn5698(m, l0, ap, 6, 8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
	goto b
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	u = Fn5749(m, l0, an, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if u != 0 {
		goto F
	}
	v = 0
G:
	if u == 2 {
		goto H
	}
	w = v
I:
	d = w
	goto b
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	al = Fn5751(m, l0, ak, 9)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = 0
	goto b
i:
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Y = Fn5700(m, l0, W, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto J
	}
K:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	af = Fn5700(m, l0, ad, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		d = o
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ah, 1016, 8736655, ai, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = -1
	goto b
n:
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if N != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto M
	}
	s = 8510066
N:
	m.StepsLeft = b - 1
	Fn5687(m, l0, p, 1101, 8734306, s, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	q = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, p, 1101, 8731300, q, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	s = r
	goto N
O:
	Q = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn5749(m, l0, R, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = t - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(U)
	d = t
	goto b
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, aa, 1015, 8736692, ab, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto K
F:
	v = -1
	goto G
H:
	w = 2
	goto I
C:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if aA == 5 {
		y = 10
		goto E
	}
	goto D
s:
	G = -1
	if d == G {
		goto P
	}
	H = 1
Q:
	e = H
	goto c
t:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto R
	}
	E = 0
S:
	if f == 2 {
		goto T
	}
	F = E
U:
	e = F
	goto c
v:
	e = f
	goto c
u:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	A = -1
	B = 2
	if d == B {
		goto X
	}
	C = A
Y:
	if f != 2 {
		goto Z
	}
	D = C
aa:
	e = D
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	C = B
	goto Y
Z:
	D = A
	goto aa
R:
	E = l
	goto S
T:
	F = l
	goto U
P:
	H = G
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	K = J
	goto z
A:
	L = I
	goto B
}
func Fn5750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, U, o, p, V, q, r, W, h, X, Y, Z, s, aa int32
	var ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, u, au, av, aw, v, ax, w, ay, x, az, aA, aB int32
	var aC, aD, aE, y, aF, z, A, aG, B, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, C, aR, aS, aT, aU, aV, aW, D, aX, E, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, F, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var d, G, i, H, I, J, K, j, k, l, L, N, O, P, n, Q int32
	var R, S, T, e int32
	_, _, _ = aC, a1, a4
	if l1 == 0 {
		goto f
	}
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		d = g
		goto b
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	be = Fn5750(m, l0, bd, g)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	d = be
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	Q = -1
	R = 2
	if d == R {
		goto z
	}
	S = Q
A:
	if f != 2 {
		goto B
	}
	T = S
C:
	e = T
c:
	if G != 0 {
		c = G
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5701(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bb = Fn5750(m, l0, a9, ba)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = bb
	goto b
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, a6, 1083, 8728030, F, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = 2
	goto b
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a4 = Fn5750(m, l0, a3, 7)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = 1
	goto b
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a1 = Fn5750(m, l0, a0, 5)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D != 0 {
		goto D
	}
E:
	E = 4
F:
	m.StepsLeft = b - 1
	aY = Fn5698(m, l0, aW, E, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
	goto b
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aQ, 1080, 8739609, C, C)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aU = Fn5750(m, l0, aS, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = aU
	goto b
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aN = Fn5750(m, l0, aM, 18)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = aN
	goto b
m:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aG, 1081, 8728322, B, B)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aK = Fn5750(m, l0, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	y = Fn5698(m, l0, aE, 6, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if y != 0 {
		goto G
	}
	z = 0
H:
	if y == 2 {
		goto I
	}
	A = z
J:
	d = A
	goto b
n:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, at, 1078, 8740213, u, u)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aw != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax == 0 {
		goto K
	}
	x = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, v, 1056, 8736443, x, x)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aC = Fn5698(m, l0, aA, 5, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = 0
	goto b
j:
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, ad, 1079, 8756907, t, t)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ah = Fn5700(m, l0, af, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto L
	}
M:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ao = Fn5700(m, l0, am, an)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != -1 {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, aq, 1016, 8736655, ar, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = -1
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if U != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto O
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		goto P
	}
	r = 8510066
Q:
	m.StepsLeft = b - 1
	Fn5687(m, l0, o, 1101, 8734306, r, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto R
	}
	if h == -4 {
		goto S
	}
	d = base.I32_extend16_s(h + 15)
	goto b
O:
	p = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, o, 1101, 8731300, p, p)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
P:
	r = q
	goto Q
R:
	X = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	s = Fn5750(m, l0, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = s - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(ab)
	d = s
	goto b
S:
	d = 2
	goto b
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, aj, 1015, 8736692, ak, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto M
N:
	d = 2
	goto b
K:
	w = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, v, 1000, 8736391, w, w)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
G:
	z = -1
	goto H
I:
	A = 2
	goto J
D:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX == 5 {
		E = 12
		goto F
	}
	goto E
t:
	O = -1
	if d == O {
		goto T
	}
	P = 1
U:
	e = P
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto V
	}
	L = 0
W:
	if f == 2 {
		goto X
	}
	N = L
Y:
	e = N
	goto c
w:
	e = f
	goto c
v:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto Z
	}
	if d == 0 {
		goto aa
	}
	H = -1
	I = 2
	if d == I {
		goto ab
	}
	J = H
ac:
	if f != 2 {
		goto ad
	}
	K = J
ae:
	e = K
	goto c
Z:
	e = d
	goto c
aa:
	e = f
	goto c
ab:
	J = I
	goto ac
ad:
	K = H
	goto ae
V:
	L = l
	goto W
X:
	N = l
	goto Y
T:
	P = O
	goto U
x:
	e = d
	goto c
y:
	e = f
	goto c
z:
	S = R
	goto A
B:
	T = Q
	goto C
}
func Fn5751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, p, g, Q, q, r, R, s, t, S, h, T, U, V, u int32
	var W, X, Y, Z, v, aa, ab, w, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, i, ar, as, at, au, av, aw, ax, x int32
	var ay, y, z, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, A, aK int32
	var B, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, d, C, j, D, E, F, G, k, l, n, H, I, J, K, o int32
	var L, N, O, P, e int32
	_, _, _ = av, aO, aR
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = p
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aZ = Fn5751(m, l0, aY, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = aZ
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	L = -1
	N = 2
	if d == N {
		goto y
	}
	O = L
z:
	if f != 2 {
		goto A
	}
	P = O
B:
	e = P
c:
	if C != 0 {
		c = C
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5701(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aW = Fn5751(m, l0, aU, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = aW
	goto b
g:
	d = 0
	goto b
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aR = Fn5751(m, l0, aQ, 7)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aO = Fn5751(m, l0, aN, 5)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A != 0 {
		goto C
	}
D:
	B = 3
E:
	m.StepsLeft = b - 1
	aL = Fn5698(m, l0, aJ, B, 2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = aL
	goto b
r:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aH = Fn5698(m, l0, aG, 67, 19)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = aH
	goto b
q:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aD = Fn5698(m, l0, aC, 35, 18)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aD
	goto b
l:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aA = Fn5698(m, l0, az, 7, 8)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto b
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	x = Fn5751(m, l0, ax, g)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if x != 0 {
		goto F
	}
	y = 0
G:
	if x == 2 {
		goto H
	}
	z = y
I:
	d = z
	goto b
m:
	i = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ar, 1067, 8740455, i, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	av = Fn5751(m, l0, at, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = i
	goto b
i:
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, Z, 1068, 8757002, v, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, ab, 1068, 8757002, w, w)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	af = Fn5700(m, l0, ad, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto J
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	am = Fn5700(m, l0, ak, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != -1 {
		d = p
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ao, 1016, 8736655, ap, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = -1
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto M
	}
	t = 8510066
N:
	m.StepsLeft = b - 1
	Fn5687(m, l0, q, 1101, 8734306, t, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	r = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, q, 1101, 8731300, r, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	t = s
	goto N
O:
	T = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5751(m, l0, U, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = u - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(X)
	d = u
	goto b
J:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ah, 1015, 8736692, ai, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto K
F:
	y = -1
	goto G
H:
	z = 2
	goto I
C:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == 5 {
		B = 11
		goto E
	}
	goto D
s:
	J = -1
	if d == J {
		goto P
	}
	K = 1
Q:
	e = K
	goto c
t:
	k = -1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 1
	if base.B2i32(f == l)|base.B2i32(d == l) != 0 {
		e = l
		goto c
	}
	n = 2
	if d == n {
		goto R
	}
	H = 0
S:
	if f == 2 {
		goto T
	}
	I = H
U:
	e = I
	goto c
v:
	e = f
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	D = -1
	E = 2
	if d == E {
		goto X
	}
	F = D
Y:
	if f != 2 {
		goto Z
	}
	G = F
aa:
	e = G
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	F = E
	goto Y
Z:
	G = D
	goto aa
R:
	H = n
	goto S
T:
	I = n
	goto U
P:
	K = J
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	O = N
	goto z
A:
	P = L
	goto B
}
func Fn5752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, p, g, O, q, r, P, s, t, Q, h, R, S, T, u int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, aq, ar, v, as, w, x, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, y, aE, z, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, d, A, j, B, C int32
	var D, E, k, l, n, F, G, H, I, o, J, K, L, N, e int32
	_, _, _ = ap, aI, aL
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = p
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aT = Fn5752(m, l0, aS, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	J = -1
	K = 2
	if d == K {
		goto y
	}
	L = J
z:
	if f != 2 {
		goto A
	}
	N = L
B:
	e = N
c:
	if A != 0 {
		c = A
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5701(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aQ = Fn5752(m, l0, aO, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
	goto b
g:
	d = 0
	goto b
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn5752(m, l0, aK, 7)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aI = Fn5752(m, l0, aH, 5)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y != 0 {
		goto C
	}
D:
	z = 34
E:
	m.StepsLeft = b - 1
	aF = Fn5698(m, l0, aD, z, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto b
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aB = Fn5698(m, l0, aA, 98, 19)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto b
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ax = Fn5752(m, l0, aw, 18)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ax
	goto b
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	au = Fn5698(m, l0, at, 38, 8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	v = Fn5752(m, l0, ar, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if v != 0 {
		goto F
	}
	w = 0
G:
	if v == 2 {
		goto H
	}
	x = w
I:
	d = x
	goto b
m:
	i = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5687(m, l0, al, 1086, 8740344, i, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ap = Fn5698(m, l0, an, 35, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = i
	goto b
i:
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Z = Fn5700(m, l0, X, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto J
	}
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5700(m, l0, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		d = p
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ai, 1016, 8736655, aj, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = -1
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto M
	}
	t = 8510066
N:
	m.StepsLeft = b - 1
	Fn5687(m, l0, q, 1101, 8734306, t, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	r = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, q, 1101, 8731300, r, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	t = s
	goto N
O:
	R = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5752(m, l0, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = u - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(V)
	d = u
	goto b
J:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ab, 1015, 8736692, ac, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto K
F:
	w = -1
	goto G
H:
	x = 2
	goto I
C:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if aE == 5 {
		z = 42
		goto E
	}
	goto D
s:
	H = -1
	if d == H {
		goto P
	}
	I = 1
Q:
	e = I
	goto c
t:
	k = -1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 1
	if base.B2i32(f == l)|base.B2i32(d == l) != 0 {
		e = l
		goto c
	}
	n = 2
	if d == n {
		goto R
	}
	F = 0
S:
	if f == 2 {
		goto T
	}
	G = F
U:
	e = G
	goto c
v:
	e = f
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	B = -1
	C = 2
	if d == C {
		goto X
	}
	D = B
Y:
	if f != 2 {
		goto Z
	}
	E = D
aa:
	e = E
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	D = C
	goto Y
Z:
	E = B
	goto aa
R:
	F = n
	goto S
T:
	G = n
	goto U
P:
	I = H
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	L = K
	goto z
A:
	N = J
	goto B
}
func Fn5753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, p, g, O, q, r, P, s, t, Q, h, R, S, T, u int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, aq, ar, v, as, w, x, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, y, aE, z, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, d, A, j, B, C int32
	var D, E, k, l, n, F, G, H, I, o, J, K, L, N, e int32
	_, _, _ = ap, aI, aL
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = p
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aT = Fn5753(m, l0, aS, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	J = -1
	K = 2
	if d == K {
		goto y
	}
	L = J
z:
	if f != 2 {
		goto A
	}
	N = L
B:
	e = N
c:
	if A != 0 {
		c = A
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5701(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aQ = Fn5753(m, l0, aO, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
	goto b
g:
	d = 0
	goto b
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn5753(m, l0, aK, 7)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aI = Fn5753(m, l0, aH, 5)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y != 0 {
		goto C
	}
D:
	z = 66
E:
	m.StepsLeft = b - 1
	aF = Fn5698(m, l0, aD, z, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto b
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aB = Fn5753(m, l0, aA, 19)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto b
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ax = Fn5698(m, l0, aw, 98, 18)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ax
	goto b
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	au = Fn5698(m, l0, at, 70, 8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	v = Fn5753(m, l0, ar, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if v != 0 {
		goto F
	}
	w = 0
G:
	if v == 2 {
		goto H
	}
	x = w
I:
	d = x
	goto b
m:
	i = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5687(m, l0, al, 1087, 8740397, i, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ap = Fn5698(m, l0, an, 67, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = i
	goto b
i:
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Z = Fn5700(m, l0, X, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto J
	}
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5700(m, l0, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		d = p
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ai, 1016, 8736655, aj, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = -1
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto M
	}
	t = 8510066
N:
	m.StepsLeft = b - 1
	Fn5687(m, l0, q, 1101, 8734306, t, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	r = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, q, 1101, 8731300, r, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	t = s
	goto N
O:
	R = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5753(m, l0, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = u - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(V)
	d = u
	goto b
J:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, ab, 1015, 8736692, ac, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto K
F:
	w = -1
	goto G
H:
	x = 2
	goto I
C:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if aE == 5 {
		z = 74
		goto E
	}
	goto D
s:
	H = -1
	if d == H {
		goto P
	}
	I = 1
Q:
	e = I
	goto c
t:
	k = -1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 1
	if base.B2i32(f == l)|base.B2i32(d == l) != 0 {
		e = l
		goto c
	}
	n = 2
	if d == n {
		goto R
	}
	F = 0
S:
	if f == 2 {
		goto T
	}
	G = F
U:
	e = G
	goto c
v:
	e = f
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	B = -1
	C = 2
	if d == C {
		goto X
	}
	D = B
Y:
	if f != 2 {
		goto Z
	}
	E = D
aa:
	e = E
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	D = C
	goto Y
Z:
	E = B
	goto aa
R:
	F = n
	goto S
T:
	G = n
	goto U
P:
	I = H
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	L = K
	goto z
A:
	N = J
	goto B
}
func Fn6107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, k8, c, bl, cV, k9, la, lb, fr, lc, ld, le, lf, fs, ft, lg int32
	var lh, d, aG, li, i, fu, s, fv, bm, bn, cW, bo, fw, lj, lk, ll int32
	var lm, ln, lo, al, lp, lq, lr, ls, lt, q, aH, f, t, g, h, z int32
	var cX, cY, bp, fx, lu, lv, lw, lx, ly, lz, lA, bq, lB, e, fy, J int32
	var am, fz, fA, fB, cZ, c0, fC, fD, fE, fF, c1, c2, fG, fH, fI, fJ int32
	var fK, c3, c4, fL, fM, fN, fO, c5, c6, fP, fQ, fR, fS, br, c7, fT int32
	var fU, fV, fW, c8, c9, fX, fY, fZ, f0, f1, bs, bt, f2, f3, f4, f5 int32
	var da, db, f6, f7, dc, dd, f8, f9, de, lC, df, dg, ga, gb, dh, gc int32
	var gd, ge, gf, an, di, aI, bu, dj, dk, gg, lD, dl, gh, lE, gi, aJ int32
	var dm, gj, lF, gk, gl, lG, bv, gm, lH, gn, aK, ao, aL, bw, dn, do int32
	var gp, lI, dp, gq, lJ, gr, aM, dq, gs, lK, gt, gu, lL, bx, gv, lM int32
	var gw, aN, ap, lN, gx, lO, gy, lP, dr, ds, gz, gA, dt, gB, u, gC int32
	var by, bz, du, bA, gD, lQ, lR, lS, lT, lU, lV, bB, lW, lX, bC, lY int32
	var lZ, gE, F, gF, bD, bE, dv, bF, gG, l4, l5, l6, l7, l8, aO, gH int32
	var aP, l9, gI, ma, gJ, mb, dw, mc, gK, md, me, gL, dx, dy, gM, mf int32
	var gN, bG, mg, o, mh, gO, gP, gQ, mi, mj, mk, ml, dz, gR, dA, aQ int32
	var bH, dB, aR, bI, dC, gS, dD, gT, U, aq, gU, gV, mm, dE, gW, aS int32
	var bJ, gX, aT, dF, mn, dG, gY, bK, dH, ar, mo, mp, mq, bL, aU, dI int32
	var gZ, g0, aV, as, bM, bN, g1, mr, aW, g2, dJ, dK, g3, ms, g4, bO int32
	var mt, A, mu, g5, dL, dM, g6, mv, g7, bP, mw, g8, dN, dO, g9, mx int32
	var ha, bQ, my, bR, hb, mz, bS, mA, mB, mC, bT, mD, mE, mF, hc, dP int32
	var hd, dQ, mG, mH, mI, r, G, dR, he, hf, hg, hh, dS, aX, hi, mJ int32
	var mK, mL, H, mM, mN, mO, mP, dT, bU, mQ, mR, dU, mS, mT, hj, mU int32
	var mV, mW, at, mX, hk, dV, dW, hl, mY, hm, bV, au, mZ, hn, m0, m1 int32
	var m2, m3, m4, C, ho, m5, av, m6, aw, m7, m8, ax, m9, hp, dX, dY int32
	var hq, na, hr, bW, ay, nb, nc, bX, nd, ne, nf, ng, bY, bZ, nh, ni int32
	var nj, dZ, nk, nl, d0, nm, nn, no, hs, ht, np, hu, hv, b0, hw, hx int32
	var hy, hz, b1, nq, nr, hA, ns, nt, nu, d1, nv, nw, hB, nx, hC, aY int32
	var hD, hE, aZ, ny, hF, nz, hG, nA, nB, nC, hH, nD, nE, nF, k, l int32
	var n, nG, nH, K, L, N, O, P, Q, a0, nI, nJ, nK, nL, nM, nN int32
	var b2, d2, hI, hJ, nO, v, hK, hL, d3, d4, a1, d5, d6, d7, hM, nP int32
	var nQ, nR, nS, nT, nU, b3, nV, az, nW, nX, nY, nZ, n0, n1, hN, d8 int32
	var hO, d9, hP, n2, n3, hQ, hR, n4, n5, hS, ea, hT, eb, n6, n7, n8 int32
	var w, p, j, D, V, W, a2, a3, b4, n9, b5, oa, hU, hV, hW, hX int32
	var hY, hZ, h0, ec, ed, h1, h2, h3, h4, b6, ee, h5, h6, h7, h8, ef int32
	var eg, h9, ia, eh, ei, ej, ib, ic, ek, el, em, id, ob, oc, od, ab int32
	var oe, ie, ig, R, aA, a4, ih, ii, of, og, b7, b8, oh, oi, ij, en int32
	var ik, il, im, eo, in, a5, io, oj, ip, ok, ol, iq, ep, ir, is, b9 int32
	var om, on, oo, op, ca, cb, oq, or, it, eq, iu, iv, iw, er, ix, a6 int32
	var iy, os, iz, ot, ou, iA, es, iB, iC, cc, ov, ow, ox, cd, ce, iD int32
	var oy, oz, a7, X, iE, et, eu, cf, aB, oA, iF, cg, ev, a8, iG, iH int32
	var iI, ch, iJ, ci, oB, oC, cj, oD, iK, iL, oE, iM, oF, iN, ew, ck int32
	var iO, iP, iQ, ex, x, iR, oG, oH, oI, iS, oJ, ey, oK, iT, ez, iU int32
	var eA, ac, cl, ad, eB, oL, iV, oM, eC, a9, ae, eD, oN, oO, oP, oQ int32
	var oR, oS, ba, af, iW, iX, iY, eE, iZ, oT, eF, i0, i1, i2, i3, oU int32
	var i4, oV, oW, oX, oY, eG, oZ, i5, o0, cm, o1, cn, o2, i6, co, i7 int32
	var i8, ag, ah, i9, E, eH, bb, cp, o3, cq, o4, ja, jb, jc, jd, je int32
	var jf, jg, eI, eJ, jh, ji, jj, jk, cr, eK, jl, jm, jn, jo, eL, eM int32
	var jp, jq, eN, eO, eP, jr, js, eQ, eR, eS, jt, o5, o6, o7, ai, o8 int32
	var aC, eT, aD, bc, cs, Y, S, ju, T, jv, jw, o9, pa, ct, bd, jx int32
	var jy, jz, jA, cu, jB, be, pb, jC, pc, cv, pd, jD, jE, pe, eU, pf int32
	var pg, ph, pi, cw, aE, Z, pj, jF, jG, eV, jH, pk, eW, jI, jJ, jK int32
	var jL, pl, jM, pm, pn, po, pp, cx, pq, cy, pr, jN, cz, jO, jP, ps int32
	var cA, cB, pt, pu, jQ, eX, jR, jS, jT, eY, jU, bf, jV, pv, jW, pw int32
	var px, jX, eZ, jY, jZ, cC, py, j0, j1, j2, j3, cD, j4, j5, j6, j7 int32
	var cE, pz, pA, j8, pB, pC, pD, j9, pE, pF, ka, pG, e0, kb, bg, pH int32
	var pI, pJ, pK, pL, e1, pM, cF, cG, e2, cH, kc, pN, aj, B, bh, kd int32
	var pO, ke, cI, e3, kf, bi, e4, pP, pQ, pR, kg, e5, e6, cJ, kh, ki int32
	var cK, e7, kj, kk, bj, e8, e9, fa, kl, fb, km, kn, fc, ko, pS, fd int32
	var kp, kq, kr, pT, pU, cL, pV, ks, cM, kt, ku, kv, pW, kw, kx, pX int32
	var ky, aF, fe, ff, kz, kA, pY, pZ, p0, fg, p1, p2, kB, kC, p3, p4 int32
	var p5, p6, kD, fh, p7, p8, cN, cO, bk, kE, kF, kG, kH, kI, kJ, fi int32
	var kK, fj, p9, qa, cP, qb, kL, fk, kM, kN, fl, qc, qd, kO, qe, kP int32
	var I, kQ, cQ, qf, kR, fm, qg, kS, qh, qi, qj, qk, kT, ql, qm, qn int32
	var qo, qp, ak, aa, kU, fn, kV, kW, kX, kY, cR, cS, qq, qr, qs, qt int32
	var qu, qv, qw, qx, qy, qz, fo, kZ, k0, qA, qB, qC, qD, qE, qF, k1 int32
	var fp, k2, fq, qG, qH, qI, cT int32
	var cU, k3, k4, k5, k6, k7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = le, lm, ls, ly, lT, l7, mH, nL, nS, nZ, n2, n7, oD, o2, pd, pr
	_, _, _ = pV, qb, qH
	y = 0
	k8 = m.G0
	c = k8 - 528
	m.G0 = c
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if k9 != 60 {
		cT = y
		goto n
	}
	la = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = cV + fr
	lc = *(*int32)(unsafe.Add(a, uint32(bl)+32))
	*(*int32)(unsafe.Add(a, uint32(bl)+32)) = lc + fr
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+1)))
	if ld == 0 {
		goto aG
	}
aH:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	if ft == -1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(fs)+16)) = ft + 1
	m.StepsLeft = b - 1
	Fn6131(m, c+520, l0, c+512)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if d == 0 {
		goto aJ
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+516))
	fu = y
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bm = fv
	bn = fu
	cW = fv
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if bo == 32 {
		goto x
	}
	if 2 <= uint32((bo-9)&255) {
		goto aM
	}
	if bo != 10 {
		goto x
	}
	fw = 1
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = fw
	lj = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = lj + fw
aN:
	k1 = bn + 1
	if k1 < bn {
		goto aO
	}
	fp = k1
aP:
	k2 = 1
	fq = bm + k2
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if qG != 0 {
		bm = fq
		bn = fp
		cW = cW + k2
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = fq
	m.StepsLeft = b - 1
	qH = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	fu = fp
	goto aK
n:
	m.G0 = c + 528
	m.StepsLeft = b
	return cT
aG:
	m.StepsLeft = b - 1
	le = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf == 0 {
		goto aH
	}
a:
	m.StepsLeft = b
	return 0
aI:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	cT = y
	goto n
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8741599
	aG = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 68, 3, aG, aG, aG, aG, 8461360, c)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	cT = aG
	goto n
x:
	qF = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = qF + 1
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bm
	if bn < 5 {
		al = s
		goto y
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+52)))
	if lk&64 != 0 {
		al = s
		goto y
	}
	ll = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if 249 < ll-cW {
		al = s
		goto y
	}
	m.StepsLeft = b - 1
	lm = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	al = lo
y:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(al)+52)))
	if lp&64 != 0 {
		goto al
	}
	lq = *(*int32)(unsafe.Add(a, uint32(al)+20))
	lr = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if 249 < lq-lr {
		goto al
	}
	m.StepsLeft = b - 1
	ls = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
al:
	q = 0
	aH = y
	f = lb
	t = y
	g = y
	h = la
	z = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	fx = bp - 47
	if fx != 0 {
		goto aR
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+1)))
	if lu != 62 {
		goto A
	}
	w = q
	p = f
	j = t
	D = g
	V = h
	W = z
d:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if a3 == a2 {
		a7 = a2
		X = D
		goto o
	}
	b4 = 0
	n9 = m.G0
	b5 = n9 - 16
	m.G0 = b5
	if base.B2i32(a3 == b4)|base.B2i32(d == b4) != 0 {
		ab = b4
		goto B
	}
	oa = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if oa == 0 {
		ab = b4
		goto B
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	hV = base.I32_rotl(hU, int32(15))
	hW = hU ^ 15104
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hX != 0 {
		goto aS
	}
	h3 = hV
	h4 = hW
aT:
	b6 = h4 * 9
	ee = base.I32_rotl(h3+b6, int32(7)) * 5
	if i == 0 {
		eh = ee
		ei = b6
		goto am
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if h5 == 0 {
		eh = ee
		ei = b6
		goto am
	}
	h6 = h5
	h7 = ee
	h8 = b6
	ef = i + 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = (h8 + h6&255) * 9
	h9 = base.I32_rotl(eg+h7, int32(7)) * 5
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if ia != 0 {
		h6 = ia
		h7 = h9
		h8 = eg
		ef = ef + 1
		goto aU
	}
	eh = h9
	ei = eg
am:
	ej = 0
	ib = ei * 9
	ic = 5
	ek = base.I32_rotl(eh+ib, int32(7)) * ic
	el = ek ^ ib + base.I32_rotl(ek, int32(14))
	em = el ^ ek + base.I32_rotl(el, int32(26))
	id = em ^ el + base.I32_rotl(em, ic)
	m.StepsLeft = b - 1
	ob = Fn5107(m, a3, d, i, ej, id^em+base.I32_rotl(id, int32(24)), b5+12)
	a = m.M
	b = m.StepsLeft
	oc = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if oc == ej {
		ab = ej
		goto B
	}
	od = *(*int32)(unsafe.Add(a, uint32(ob)+16))
	ab = od
B:
	m.G0 = b5 + 16
	if ab == 0 {
		a7 = a2
		X = D
		goto o
	}
	oe = *(*int32)(unsafe.Add(a, uint32(ab)))
	if oe <= 0 {
		a7 = a2
		X = D
		goto o
	}
	ie = l0 + 468
	ig = 0
	R = ab + 40
	aA = a2
	a4 = D
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(R-28)))
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	of = *(*int32)(unsafe.Add(a, uint32(R-20)))
	if ih|base.B2i32(ii != of) == 0 {
		goto aW
	}
	if ii == ih {
		goto aX
	}
	if 99999999 < aA+j {
		goto aY
	}
	cd = aA + 1
	ce = a4
an:
	iD = ig + 1
	oy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if iD < oy {
		ig = iD
		R = R + 36
		aA = cd
		a4 = ce
		goto aV
	}
	a7 = cd
	X = ce
o:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+496))
	if 0 < w {
		goto aZ
	}
	iP = iE
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = iP
	iQ = 0
	ex = a7 + j
	if ex < 2 {
		E = iQ
		eH = iQ
		goto ao
	}
	x = 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = 1
	if uint32(int32(uint32(x)>>(uint(iR)%32))) < uint32(ex) {
		x = x << (uint(iR) % 32)
		goto a1
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if uint32(x) <= uint32(oG) {
		goto a2
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	iS = x << 2
	oJ = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	ey = m.T0[oJ].(func(*base.Module, int32, int32) int32)(m, oI, iS)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if ey == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = ey
	iT = ey
	ez = iS
a4:
	if ez != 0 {
		goto a5
	}
a6:
	iU = 0
	if j <= iU {
		E = x
		eH = iU
		goto ao
	}
	eA = 0
	ac = eA
	cl = eA
	ad = eA
	eB = y
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	iV = 2
	oM = *(*int32)(unsafe.Add(a, uint32(oL+eB<<(uint(iV)%32))))
	eC = p + cl<<(uint(iV)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	switch eD - 2147483646 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP+eD*20)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	oS = *(*int32)(unsafe.Add(a, uint32(oR+eD<<3+4)))
	ba = oQ
	af = oS
ap:
	iW = -2147483648
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	iY = (oM | iW ^ ba + ba<<5 + int32(uint32(ba)>>26)&31 | iW) & (x - 1)
	eE = iX + iY<<2
	iZ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 0 <= iZ {
		goto ba
	}
	i8 = eE
bb:
	*(*int32)(unsafe.Add(a, uint32(i8))) = cl
	ag = ac
	ah = ad
h:
	i9 = eB + 1
	if i9 != j {
		ac = ag
		cl = cl + 5
		ad = ah
		eB = i9
		goto a7
	}
	E = x
	eH = base.B2i32(ag == 0) & base.B2i32(1 < ah)
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if bb == 0 {
		aj = w
		B = p
		bh = y
		goto p
	}
	cp = 0
	o3 = m.G0
	cq = o3 - 16
	m.G0 = cq
	if base.B2i32(bb == cp)|base.B2i32(d == cp) != 0 {
		ai = cp
		goto C
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if o4 == 0 {
		ai = cp
		goto C
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	jb = base.I32_rotl(ja, int32(15))
	jc = ja ^ 15104
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jd != 0 {
		goto bc
	}
	jj = jb
	jk = jc
bd:
	cr = jk * 9
	eK = base.I32_rotl(jj+cr, int32(7)) * 5
	if i == 0 {
		eN = eK
		eO = cr
		goto aq
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if jl == 0 {
		eN = eK
		eO = cr
		goto aq
	}
	jm = jl
	jn = eK
	jo = cr
	eL = i + 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = (jo + jm&255) * 9
	jp = base.I32_rotl(eM+jn, int32(7)) * 5
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if jq != 0 {
		jm = jq
		jn = jp
		jo = eM
		eL = eL + 1
		goto be
	}
	eN = jp
	eO = eM
aq:
	eP = 0
	jr = eO * 9
	js = 5
	eQ = base.I32_rotl(eN+jr, int32(7)) * js
	eR = eQ ^ jr + base.I32_rotl(eQ, int32(14))
	eS = eR ^ eQ + base.I32_rotl(eR, int32(26))
	jt = eS ^ eR + base.I32_rotl(eS, js)
	m.StepsLeft = b - 1
	o5 = Fn5107(m, bb, d, i, eP, jt^eS+base.I32_rotl(jt, int32(24)), cq+12)
	a = m.M
	b = m.StepsLeft
	o6 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if o6 == eP {
		ai = eP
		goto C
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(o5)+16))
	ai = o7
C:
	m.G0 = cq + 16
	if ai == 0 {
		aj = w
		B = p
		bh = y
		goto p
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if o8 <= 0 {
		aj = w
		B = p
		bh = y
		goto p
	}
	aC = w
	eT = 0
	aD = p
	bc = V
	cs = y
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = ai + 8 + eT*36
	S = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	T = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if base.B2i32(S == ju)&base.B2i32(T == 0)|base.B2i32(ju == T) != 0 {
		cF = aC
		cG = aD
		e2 = bc
		cH = cs
		goto D
	}
	jv = -649879474
	jw = 2147483647
	if T == 0 {
		goto bg
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if o9 == T {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if bd == 0 {
		goto E
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(Y)))
	jz = jy & (bd - 1)
	jA = jz
	cu = jx + jz<<3
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cu)))
	if jB == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if base.B2i32(be == 2147483647)|base.B2i32(jB != jy) == 0 {
		goto bj
	}
bk:
	cv = jA + 1
	pd = base.B2i32(cv == bd)
	if cv == bd {
		goto bl
	}
	jD = cv
bm:
	if cv == bd {
		goto bn
	}
	jE = cu + 8
bo:
	jA = jD
	cu = jE
	goto bi
aM:
	if bo != 13 {
		goto aQ
	}
	goto x
A:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < lv {
		w = q
		p = f
		j = t
		D = g
		V = h
		W = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = -1
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+52)))
	if lw&64 != 0 {
		goto ar
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	if 249 < lx-cY {
		goto ar
	}
	m.StepsLeft = b - 1
	ly = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
ar:
	m.StepsLeft = b - 1
	Fn6131(m, c+520, l0, c+496)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(c)+520))
	k3 = int64(uint64(cU) >> 32)
	if k3 == 0 {
		goto bp
	}
	e = base.I32_wrap_i64(k3)
	fy = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+500))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if am != 0 {
		goto bq
	}
	dt = fy
br:
	gB = fy
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = gC
	bz = gB
	du = gC
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bA == 32 {
		goto F
	}
	if 2 <= uint32((bA-9)&255) {
		goto bu
	}
	if bA != 10 {
		goto F
	}
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = gD
	lQ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = lQ + gD
bv:
	hS = bz + 1
	if hS < bz {
		goto bw
	}
	ea = hS
bx:
	hT = 1
	eb = by + hT
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if n6 != 0 {
		by = eb
		bz = ea
		du = du + hT
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = eb
	m.StepsLeft = b - 1
	n7 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	gB = ea
	goto bs
by:
	if base.B2i32(bp == 13)|base.B2i32(uint32((bp-9)&255) < 2) != 0 {
		goto A
	}
	if uint32(bp) < 32 {
		w = q
		p = f
		j = t
		D = g
		V = h
		W = z
		goto d
	}
	goto A
aR:
	if fx != 15 {
		goto by
	}
	w = q
	p = f
	j = t
	D = g
	V = h
	W = z
	goto d
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8741859
	bq = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 68, 3, bq, bq, bq, bq, 8461360, c+208)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = cU
	w = q
	p = f
	j = t
	D = g
	V = h
	W = z
	goto d
bq:
	fz = 0
	if base.B2i32(am == fz)|base.B2i32(d == fz) != 0 {
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if fA == 0 {
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(am)+16))
	cZ = base.I32_rotl(fB, int32(15))
	c0 = fB ^ 15104
	if i != 0 {
		goto bz
	}
	c3 = c0
	c4 = cZ
bA:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fL != 0 {
		goto bB
	}
	fR = c3
	fS = c4
bC:
	br = fR * 9
	c7 = base.I32_rotl(fS+br, int32(7)) * 5
	if J != 0 {
		goto bD
	}
	bs = br
	bt = c7
bE:
	if e == 0 {
		dc = bs
		dd = bt
		goto as
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f2 == 0 {
		dc = bs
		dd = bt
		goto as
	}
	f3 = bs
	f4 = bt
	f5 = f2
	da = e + 1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = (f3 + f5&255) * 9
	f6 = base.I32_rotl(db+f4, int32(7)) * 5
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if f7 != 0 {
		f3 = db
		f4 = f6
		f5 = f7
		da = da + 1
		goto bF
	}
	dc = db
	dd = f6
as:
	f8 = dc * 9
	f9 = 5
	de = base.I32_rotl(dd+f8, int32(7)) * f9
	lC = *(*int32)(unsafe.Add(a, uint32(am)))
	df = f8 ^ de + base.I32_rotl(de, int32(14))
	dg = de ^ df + base.I32_rotl(df, int32(26))
	ga = dg ^ df + base.I32_rotl(dg, f9)
	gb = ga ^ dg + base.I32_rotl(ga, int32(24))
	dh = fA - 1
	gc = gb & dh
	gd = lC + gc*20
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ge == 0 {
		goto i
	}
	gf = ge
	an = gd
	di = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gf != gb|-2147483648 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bu = 0
	if i == bu {
		goto bH
	}
	gh = 0
	if base.B2i32(d == gh)|base.B2i32(aI == gh) != 0 {
		aK = bu
		goto r
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	gi = lE
	aJ = aI
	dm = i + 1
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = gi & 255
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if gj != lF {
		aK = bu
		goto r
	}
	if gj != 0 {
		goto bJ
	}
bK:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+1))))
	if lG != 58 {
		aK = bu
		goto r
	}
	bv = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(d+bv))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aJ+2))))
	if gm != lH {
		goto bM
	}
	gn = 1
	if gm != 0 {
		bv = bv + gn
		goto bL
	}
	aK = gn
r:
	ao = aK
j:
	if ao == 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bw = 0
	if J == bw {
		goto bN
	}
	gq = 0
	if base.B2i32(e == gq)|base.B2i32(aL == gq) != 0 {
		aN = bw
		goto s
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	gr = lJ
	aM = aL
	dq = J + 1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = gr & 255
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gs != lK {
		aN = bw
		goto s
	}
	if gs != 0 {
		goto bP
	}
bQ:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	if lL != 58 {
		aN = bw
		goto s
	}
	bx = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(e+bx))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(bx+aM+2))))
	if gv != lM {
		goto bS
	}
	gw = 1
	if gv != 0 {
		bx = bx + gw
		goto bR
	}
	aN = gw
s:
	ap = aN
k:
	if ap == 0 {
		goto q
	}
	lN = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if 0 == lN {
		goto bT
	}
	gx = 0
bU:
	if gx == 0 {
		goto q
	}
	lO = *(*int32)(unsafe.Add(a, uint32(an)+16))
	gA = lO
bV:
	dt = gA
	goto br
i:
	gA = 0
	goto bV
bz:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fC != 0 {
		goto bW
	}
	fI = c0
	fJ = cZ
bX:
	fK = fI*9 + 522
	c3 = fK
	c4 = base.I32_rotl(fK+fJ, int32(7)) * 5
	goto bA
bW:
	fD = c0
	fE = cZ
	fF = fC
	c1 = i + 1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = (fD + fF&255) * 9
	fG = base.I32_rotl(c2+fE, int32(7)) * 5
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if fH != 0 {
		fD = c2
		fE = fG
		fF = fH
		c1 = c1 + 1
		goto bY
	}
	fI = c2
	fJ = fG
	goto bX
bB:
	fM = c3
	fN = c4
	fO = fL
	c5 = d + 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = (fM + fO&255) * 9
	fP = base.I32_rotl(c6+fN, int32(7)) * 5
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if fQ != 0 {
		fM = c6
		fN = fP
		fO = fQ
		c5 = c5 + 1
		goto bZ
	}
	fR = c6
	fS = fP
	goto bC
bD:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if fT != 0 {
		goto b0
	}
	fZ = br
	f0 = c7
b1:
	f1 = fZ*9 + 522
	bs = f1
	bt = base.I32_rotl(f1+f0, int32(7)) * 5
	goto bE
b0:
	fU = br
	fV = c7
	fW = fT
	c8 = J + 1
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = (fU + fW&255) * 9
	fX = base.I32_rotl(c9+fV, int32(7)) * 5
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if fY != 0 {
		fU = c9
		fV = fX
		fW = fY
		c8 = c8 + 1
		goto b2
	}
	fZ = c9
	f0 = fX
	goto b1
q:
	gy = gc + 1 + di
	if gy&dh != 0 {
		goto b3
	}
	lP = *(*int32)(unsafe.Add(a, uint32(am)))
	dr = lP
b4:
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	if ds == 0 {
		goto i
	}
	gz = di + 1
	if uint32(gz) <= uint32((gy-ds)&dh) {
		gf = ds
		an = dr
		di = gz
		goto bG
	}
	goto i
bH:
	if d == aI {
		goto b5
	}
	if d == 0 {
		goto b6
	}
	if aI == 0 {
		goto b7
	}
	dj = d
	dk = aI
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if gg == lD {
		goto b9
	}
	ao = 0
	goto j
b5:
	ao = 1
	goto j
b6:
	ao = 0
	goto j
b7:
	ao = 0
	goto j
b9:
	dl = 1
	if gg != 0 {
		dj = dj + dl
		dk = dk + dl
		goto b8
	}
	aK = dl
	goto r
bJ:
	gk = 1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if gl != 0 {
		gi = gl
		aJ = aJ + gk
		dm = dm + gk
		goto bI
	}
	goto bK
bM:
	ao = 0
	goto j
bN:
	if e == aL {
		goto ca
	}
	if e == 0 {
		goto cb
	}
	if aL == 0 {
		goto cc
	}
	dn = e
	do = aL
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if gp == lI {
		goto ce
	}
	ap = 0
	goto k
ca:
	ap = 1
	goto k
cb:
	ap = 0
	goto k
cc:
	ap = 0
	goto k
ce:
	dp = 1
	if gp != 0 {
		dn = dn + dp
		do = do + dp
		goto cd
	}
	aN = dp
	goto s
bP:
	gt = 1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if gu != 0 {
		gr = gu
		aM = aM + gt
		dq = dq + gt
		goto bO
	}
	goto bQ
bS:
	ap = 0
	goto k
bT:
	gx = 1
	goto bU
b3:
	dr = an + 20
	goto b4
F:
	n5 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = n5 + 1
	goto bv
cf:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = by
	if bz < 5 {
		bB = u
		goto G
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+52)))
	if lR&64 != 0 {
		bB = u
		goto G
	}
	lS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if 249 < lS-du {
		bB = u
		goto G
	}
	m.StepsLeft = b - 1
	lT = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bB = lV
G:
	lW = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	if lX != 61 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gE = 0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bD = gF
	bE = gE
	dv = gF
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if bF == 32 {
		goto H
	}
	if 2 <= uint32((bF-9)&255) {
		goto cj
	}
	if bF != 10 {
		goto H
	}
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = gG
	l4 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l4 + gG
ck:
	hc = bE + 1
	if hc < bE {
		goto cl
	}
	dP = hc
cm:
	hd = 1
	dQ = bD + hd
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if mG != 0 {
		bD = dQ
		bE = dP
		dv = dv + hd
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = dQ
	m.StepsLeft = b - 1
	mH = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	gE = dP
	goto ch
bu:
	if bA != 13 {
		goto cf
	}
	goto F
l:
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = cU
	if r == 0 {
		K = q
		L = f
		N = t
		O = g
		P = h
		Q = z
		goto I
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+500))
	he = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if he < 0 {
		goto cn
	}
	aX = he
co:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if base.B2i32(hi != e)|dR == 0 {
		goto cp
	}
	if hi == dR {
		goto cq
	}
	hs = 0
	ht = q + 5
	if base.B2i32(f == hs)|base.B2i32(h < ht) == hs {
		goto cr
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	hv = 5
	b0 = base.I32_div_s(hu, hv)
	if hv <= hu {
		goto cs
	}
	b1 = 10
ct:
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	nr = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	hA = m.T0[nr].(func(*base.Module, int32, int32) int32)(m, nq, b1*20)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if hA != 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
cw:
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	k = nE
	l = g
	n = nF
b:
	if G == 0 {
		K = q
		L = k
		N = t
		O = l
		P = n
		Q = z
		goto I
	}
	nG = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[nG].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	K = q
	L = k
	N = t
	O = l
	P = n
	Q = z
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+52)))
	if nI&64 != 0 {
		b2 = a0
		goto at
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if 249 < nJ-nK {
		b2 = a0
		goto at
	}
	m.StepsLeft = b - 1
	nL = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b2 = nN
at:
	d2 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	hJ = hI - 47
	if hJ != 0 {
		goto cx
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+1)))
	if nO == 62 {
		w = K
		p = L
		j = N
		D = O
		V = P
		W = Q
		goto d
	}
cy:
	v = b2
	hK = 0
	hL = hI
	d3 = d2
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = d3
	a1 = hK
	d5 = hL
	d6 = d3
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = d5 & 255
	if d7 == 32 {
		goto J
	}
	if 2 <= uint32((d5-9)&255) {
		goto cB
	}
	if d7 != 10 {
		goto J
	}
	hM = 1
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = hM
	nP = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = nP + hM
cC:
	hN = a1 + 1
	if hN < a1 {
		goto cD
	}
	d8 = hN
cE:
	hO = 1
	d9 = d6 + hO
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if hP != 0 {
		d4 = d4 + hO
		a1 = d8
		d5 = hP
		d6 = d9
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d9
	m.StepsLeft = b - 1
	n2 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+16))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	v = hQ
	hK = d8
	hL = n4
	d3 = hR
	goto cz
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = e
	bC = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 41, 3, e, bC, bC, bC, 8734563, c+464)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	r = bC
	G = aH
	goto l
H:
	mF = *(*int32)(unsafe.Add(a, uint32(F)+32))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = mF + 1
	goto ck
cF:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bD
	if bE < 5 {
		goto K
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+52)))
	if l5&64 != 0 {
		goto K
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if 249 < l6-dv {
		goto K
	}
	m.StepsLeft = b - 1
	l7 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
K:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = aO
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	aP = Fn6077(m, l0, c+492, c+480, dt, base.B2i32(J == aO)&base.B2i32(gH == e)|base.B2i32(gH == J))
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if aP == 0 {
		r = aO
		G = aH
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+480))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ma == 0 {
		goto au
	}
	gJ = 0
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if base.B2i32(gI&2 == gJ)|(base.B2i32(dt&1048576 == gJ)|base.B2i32(mb != 1)) != 0 {
		goto au
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = e
	m.StepsLeft = b - 1
	Fn6015(m, l0, 4, 530, 2, e, d, dw, dw, 8737754, c+448)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
au:
	gK = gI & 1
	md = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if J != md {
		goto av
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if me == 0 {
		aW = aO
		goto L
	}
	gL = 8529696
	if e == gL {
		goto cG
	}
	if e == 0 {
		goto cH
	}
	dx = e
	dy = gL
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if gM != mf {
		goto cJ
	}
	gN = 1
	if gM != 0 {
		dx = dx + gN
		dy = dy + gN
		goto cI
	}
	bG = 1
M:
	if bG == 0 {
		aW = aO
		goto L
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+492))
	m.StepsLeft = b - 1
	o = Fn5021(m, aP, mg)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if o == 0 {
		goto aw
	}
	gO = 0
	if o == gO {
		goto c
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch gP - 73 {
	case 0:
		goto cK
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto m
	case 15:
		goto cL
	default:
	}
	gQ = gP - 105
	if gQ == 0 {
		goto cM
	}
	if gQ == 15 {
		goto cN
	}
m:
	dA = gO
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = dA + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o+dA))))
	if uint32((bH&223-65)&255) < 26 {
		dA = aQ
		goto cO
	}
	dB = aQ - 1
	if 4 <= dB {
		goto cP
	}
	if dB < 2 {
		goto c
	}
	aR = 1
	if bH == 0 {
		as = aR
		goto f
	}
	if bH != 45 {
		goto c
	}
	bI = o + aQ
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if uint32((dC-48)&255) < 10 {
		goto cQ
	}
	if uint32((dC&223-65)&255) <= 25 {
		goto cR
	}
	U = bI
	aq = dC
cS:
	gU = U - o
	gV = gU - aQ
	switch gV - 2 {
	case 0:
		bL = U
		aU = aq
		goto N
	default:
	case 2:
		aT = U
		dF = aq
		goto cT
	}
	if uint32(gV-5) < 4 {
		aV = aq
		goto O
	}
	if gU-3 != aQ {
		goto c
	}
	if aq == 0 {
		as = aR
		goto f
	}
	if aq != 45 {
		goto c
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if uint32((mm-48)&255) < 10 {
		goto cU
	}
	dE = 0
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = 1
	aS = dE + gW
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(dE+U+gW))))
	if uint32((bJ&223-65)&255) < 26 {
		dE = aS
		goto cV
	}
	gX = aS + U
	if aS == 3 {
		bL = gX
		aU = bJ
		goto N
	}
	if uint32(aS-6) < 4 {
		aV = bJ
		goto O
	}
	if aS != 5 {
		goto c
	}
	aT = gX
	dF = bJ
cT:
	if dF == 0 {
		as = aR
		goto f
	}
	if dF != 45 {
		goto c
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if uint32((mn-48)&255) < 10 {
		goto cW
	}
	dG = 0
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = 1
	bK = dG + gY
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG+aT+gY))))
	if uint32((dH&223-65)&255) < 26 {
		dG = bK
		goto cX
	}
	if uint32(bK-6) < 4 {
		aV = dH
		goto O
	}
	if bK != 3 {
		goto c
	}
	bL = bK + aT
	aU = dH
N:
	if aU == 0 {
		as = aR
		goto f
	}
	if aU != 45 {
		goto c
	}
	dI = aR
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = dI + 1
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bL+dI))))
	if uint32((g0&223-65)&255) < 26 {
		dI = gZ
		goto cY
	}
	if uint32(gZ-11) < 4294967292 {
		as = 0
		goto f
	}
	aV = g0
O:
	bM = base.B2i32(aV == 0) | base.B2i32(aV == 45)
P:
	if bM != 0 {
		aW = o
		goto L
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = o
	g1 = 1
	m.StepsLeft = b - 1
	Fn6015(m, l0, g1, 98, g1, o, bN, bN, bN, 8736183, c+432)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	aW = o
L:
	g2 = 8569230
	if e == g2 {
		goto cZ
	}
	if e == 0 {
		goto c0
	}
	dJ = e
	dK = g2
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if g3 != ms {
		goto c2
	}
	g4 = 1
	if g3 != 0 {
		dJ = dJ + g4
		dK = dK + g4
		goto c1
	}
	bO = 1
Q:
	if bO != 0 {
		goto c3
	}
	if aW == 0 {
		goto av
	}
	bS = aW
R:
	mA = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[mA].(func(*base.Module, int32))(m, bS)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
av:
	r = aP
	G = gK
	goto l
cj:
	if bF != 13 {
		goto cF
	}
	goto H
aw:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	bT = 0
	if gK == bT {
		r = bT
		G = bT
		goto l
	}
	mD = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[mD].(func(*base.Module, int32))(m, aP)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	r = bT
	G = 1
	goto l
cG:
	bG = 1
	goto M
cH:
	bG = 0
	goto M
cJ:
	bG = 0
	goto M
f:
	bM = as
	goto P
c:
	as = 0
	goto f
t:
	dz = o + 2
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if uint32((gR&223-65)&255) < 26 {
		dz = dz + 1
		goto c4
	}
	bM = base.B2i32(gR == 0)
	goto P
cM:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if ml != 45 {
		goto m
	}
	goto t
cL:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mk == 45 {
		goto t
	}
	goto m
cN:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mj != 45 {
		goto m
	}
	goto t
cK:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mi != 45 {
		goto m
	}
	goto t
cP:
	bM = base.B2i32(bH == 0) & base.B2i32(uint32(dB) < 9)
	goto P
S:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if 9 < uint32((mo-48)&255) {
		goto c
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	if 9 < uint32((mp-48)&255) {
		goto c
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+3)))
	bL = ar + 3
	aU = mq
	goto N
cQ:
	ar = bI
	goto S
cR:
	gS = bI
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = gS + 1
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if uint32((gT&223-65)&255) < 26 {
		gS = dD
		goto c5
	}
	U = dD
	aq = gT
	goto cS
cU:
	ar = U + 1
	goto S
cW:
	ar = aT + 1
	goto S
c6:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = A
	hb = 1
	m.StepsLeft = b - 1
	Fn6015(m, l0, hb, 102, hb, A, bR, bR, bR, 8743849, c+416)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	bS = A
	goto R
cZ:
	bO = 1
	goto Q
c0:
	bO = 0
	goto Q
c2:
	bO = 0
	goto Q
c3:
	mt = *(*int32)(unsafe.Add(a, uint32(c)+492))
	m.StepsLeft = b - 1
	A = Fn5021(m, aP, mt)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if A == 0 {
		goto aw
	}
	g5 = 8419624
	if A == g5 {
		goto c7
	}
	if A == 0 {
		goto c8
	}
	dL = A
	dM = g5
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if g6 != mv {
		goto da
	}
	g7 = 1
	if g6 != 0 {
		dL = dL + g7
		dM = dM + g7
		goto c9
	}
	bP = 1
T:
	if bP != 0 {
		goto db
	}
	g8 = 8532755
	if A == g8 {
		goto dc
	}
	if A == 0 {
		goto dd
	}
	dN = A
	dO = g8
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if g9 != mx {
		goto df
	}
	ha = 1
	if g9 != 0 {
		dN = dN + ha
		dO = dO + ha
		goto de
	}
	bQ = 1
U:
	if bQ == 0 {
		goto c6
	}
	my = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(my))) = 1
	bS = A
	goto R
c7:
	bP = 1
	goto T
c8:
	bP = 0
	goto T
da:
	bP = 0
	goto T
db:
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(mw))) = 0
	bS = A
	goto R
dc:
	bQ = 1
	goto U
dd:
	bQ = 0
	goto U
df:
	bQ = 0
	goto U
cl:
	dP = 2147483647
	goto cm
cn:
	if r == 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	hf = Fn10596(m, r)
	a = m.M
	b = m.StepsLeft
	hg = 0
	if hg < hf {
		goto dh
	}
	hh = hg
di:
	dS = hh
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = dS
	aX = dS
	goto co
dg:
	dS = 0
	goto dj
dh:
	hh = hf
	goto di
cp:
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	Fn5508(m, c+480, mJ, r, aX)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = k4
	k5 = int64(uint64(k4) >> 32)
	if k5 == 0 {
		goto dk
	}
	H = base.I32_wrap_i64(k5)
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if mM == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	mN = Fn5150(m, H, c+480)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if mN < 0 {
		goto dl
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if dT == 0 {
		goto dm
	}
	mR = *(*int32)(unsafe.Add(a, uint32(dT)))
	if mR != 0 {
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = H
	dU = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 100, 1, H, dU, dU, dU, 8740148, c+288)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+480))
	hj = mT
do:
	m.StepsLeft = b - 1
	Fn5152(m, hj)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
dp:
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if H == mV {
		goto dq
	}
	if aX != 29 {
		goto V
	}
	hk = 8680781
	if H == hk {
		goto dr
	}
	if H == 0 {
		goto ds
	}
	dV = H
	dW = hk
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if hl != mY {
		goto du
	}
	hm = 1
	if hl != 0 {
		dV = dV + hm
		dW = dW + hm
		goto dt
	}
	bV = 1
W:
	if bV == 0 {
		goto V
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 200, 2, au, au, au, au, 8738525, c+256)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dk:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
V:
	hn = 0
	m.StepsLeft = b - 1
	m0 = Fn6124(m, l0, hn, c+520, hn)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	k = f
	l = g + base.B2i32(0 < m0)
	n = h
	goto b
dl:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dm:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = bU
	*(*int64)(unsafe.Add(a, uint32(c)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = H
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 99, 2, H, bU, bU, bU, 8746243, c+272)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto dp
dn:
	hj = dT
	goto do
dq:
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if mW == e {
		k = f
		l = g
		n = h
		goto b
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 200, 2, at, at, at, at, 8742746, c+240)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dr:
	bV = 1
	goto W
ds:
	bV = 0
	goto W
du:
	bV = 0
	goto W
cq:
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	Fn5508(m, c+480, m2, r, aX)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = k6
	k7 = int64(uint64(k6) >> 32)
	if k7 == 0 {
		goto dv
	}
	C = base.I32_wrap_i64(k7)
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if e == m5 {
		goto dw
	}
	if ho == C {
		goto dx
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if e == m8 {
		goto dy
	}
	if aX != 29 {
		goto ax
	}
	hp = 8680781
	if C == hp {
		goto dz
	}
	if C == 0 {
		goto dA
	}
	dX = C
	dY = hp
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if hq != na {
		goto dC
	}
	hr = 1
	if hq != 0 {
		dX = dX + hr
		dY = dY + hr
		goto dB
	}
	bW = 1
X:
	if bW == 0 {
		goto ax
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 200, 2, ay, ay, ay, ay, 8738525, c+400)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dv:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dw:
	if ho == C {
		k = f
		l = g
		n = h
		goto b
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 200, 2, av, av, av, av, 8746201, c+304)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dx:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 200, 2, aw, aw, aw, aw, 8727533, c+320)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dy:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 200, 2, ax, ax, ax, ax, 8738478, c+336)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
ax:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if nc == 0 {
		goto dD
	}
	m.StepsLeft = b - 1
	ne = Fn5150(m, C, c+480)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if ne < 0 {
		goto dE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if bY == 0 {
		goto dF
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if ni == 0 {
		d0 = bY
		goto ay
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bY)))
	if nj != 0 {
		d0 = bY
		goto ay
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = dZ
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = e
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 100, 1, e, C, dZ, dZ, 8740179, c+384)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c)+480))
	d0 = nl
ay:
	m.StepsLeft = b - 1
	Fn5152(m, d0)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
dG:
	m.StepsLeft = b - 1
	nn = Fn6124(m, l0, c+504, c+520, 0)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	k = f
	l = g + base.B2i32(0 < nn)
	n = h
	goto b
dz:
	bW = 1
	goto X
dA:
	bW = 0
	goto X
dC:
	bW = 0
	goto X
dD:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = bX
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 200, 2, e, bX, bX, bX, 8743373, c+352)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dE:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dF:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 99, 2, e, C, bZ, bZ, 8746275, c+368)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 114, 8596479)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto cw
az:
	hE = 2
	aZ = aY + q<<(uint(hE)%32)
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e
	*(*int32)(unsafe.Add(a, uint32(hC+t<<(uint(hE)%32)))) = base.I32_wrap_i64(cU)&2147483647 | G<<31
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = dR
	ny = *(*int32)(unsafe.Add(a, uint32(c)+496))
	*(*int32)(unsafe.Add(a, uint32(aZ+8))) = ny
	hF = q + 3
	if G != 0 {
		goto dI
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	nA = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	*(*int32)(unsafe.Add(a, uint32(aY+hF<<2))) = r - nA
	nB = *(*int32)(unsafe.Add(a, uint32(c)+492))
	nC = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+16))) = r + nB - nC
	hH = z
dJ:
	K = ht
	L = aY
	N = t + 1
	O = g
	P = hD
	Q = hH
	goto I
cr:
	np = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	hC = np
	aY = f
	hD = h
	goto az
cs:
	if 89478485 < uint32(b0) {
		goto dH
	}
	hw = 100000000
	hx = 1
	hy = int32(uint32(b0+hx) >> (uint(hx) % 32))
	if uint32(hw-hy) < uint32(b0) {
		goto dK
	}
	hz = hy + b0
dL:
	b1 = hz
	goto ct
dK:
	hz = hw
	goto dL
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = d1
	hB = b1 * 5
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = hB
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	hC = d1
	aY = nx
	hD = hB
	goto az
cu:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = hA
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	nu = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	d1 = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, nt, b1<<2)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if d1 != 0 {
		goto dM
	}
	goto cv
dI:
	nz = *(*int32)(unsafe.Add(a, uint32(c)+492))
	*(*int32)(unsafe.Add(a, uint32(aZ+16))) = r + nz
	*(*int32)(unsafe.Add(a, uint32(aY+hF<<2))) = r
	hH = 1
	goto dJ
cx:
	if hJ != 15 {
		goto cy
	}
	w = K
	p = L
	j = N
	D = O
	V = P
	W = Q
	goto d
J:
	n1 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = n1 + 1
	goto cC
dN:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d6
	if 5 <= a1 {
		goto dO
	}
	if a1 != 0 {
		az = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8736494
	b3 = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, b3, b3, b3, b3, 8461360, c+224)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	w = K
	p = L
	j = N
	D = O
	V = P
	W = Q
	goto d
cB:
	if d7 != 13 {
		goto dN
	}
	goto J
u:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(az)+52)))
	if nW&64 != 0 {
		q = K
		aH = G
		f = L
		t = N
		g = O
		h = P
		z = Q
		goto z
	}
	nX = *(*int32)(unsafe.Add(a, uint32(az)+20))
	nY = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if 249 < nX-nY {
		q = K
		aH = G
		f = L
		t = N
		g = O
		h = P
		z = Q
		goto z
	}
	m.StepsLeft = b - 1
	nZ = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	q = K
	aH = G
	f = L
	t = N
	g = O
	h = P
	z = Q
	goto z
dO:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+52)))
	if nQ&64 != 0 {
		az = v
		goto u
	}
	nR = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if 249 < nR-d4 {
		az = v
		goto u
	}
	m.StepsLeft = b - 1
	nS = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	az = nU
	goto u
cD:
	d8 = 2147483647
	goto cE
bw:
	ea = 2147483647
	goto bx
aS:
	hY = hX
	hZ = hV
	h0 = hW
	ec = d + 1
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = (h0 + hY&255) * 9
	h1 = base.I32_rotl(ed+hZ, int32(7)) * 5
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if h2 != 0 {
		hY = h2
		hZ = h1
		h0 = ed
		ec = ec + 1
		goto dP
	}
	h3 = h1
	h4 = ed
	goto aT
aY:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 114, 8596479)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	a7 = aA
	X = a4
	goto o
aW:
	og = *(*int32)(unsafe.Add(a, uint32(R)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+64))
	if b8 != 0 {
		goto dQ
	}
dR:
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ij = *(*int32)(unsafe.Add(a, uint32(b7)+36))
	if b8 != 0 {
		goto dS
	}
	en = ie
dT:
	ik = -1
	il = *(*int32)(unsafe.Add(a, uint32(en)))
	im = og + il
	if uint32(im) < uint32(il) {
		goto dU
	}
	eo = im
dV:
	in = eo + 20
	if uint32(in) < uint32(eo) {
		goto dW
	}
	a5 = in
dX:
	*(*int32)(unsafe.Add(a, uint32(en))) = a5
	io = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(io == 0)|base.B2i32(uint32(a5) < 1000001) != 0 {
		goto Y
	}
	if a5 != -1 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8755024
	b9 = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, b9, b9, b9, b9, 8461360, c+176)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
Y:
	m.StepsLeft = b - 1
	on = Fn6124(m, l0, 0, R-16, 1)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	cd = aA
	ce = a4 + base.B2i32(0 < on)
	goto an
dQ:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+72)))
	if oh&2 != 0 {
		goto Y
	}
	goto dR
dS:
	en = b8 + 76
	goto dT
dU:
	eo = ik
	goto dV
dW:
	a5 = ik
	goto dX
dY:
	oj = base.I32_div_u_s(a5, io)
	ip = -1
	ok = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	ol = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	iq = ij + (ok - ol)
	if uint32(iq) < uint32(ij) {
		goto d0
	}
	ep = iq
d1:
	ir = ep + oi
	if uint32(ir) < uint32(ep) {
		goto d2
	}
	is = ir
d3:
	if uint32(oj) <= uint32(is) {
		goto Y
	}
	goto dZ
d0:
	ep = ip
	goto d1
d2:
	is = ip
	goto d3
aX:
	op = *(*int32)(unsafe.Add(a, uint32(R)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+64))
	if cb != 0 {
		goto d4
	}
d5:
	or = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	it = *(*int32)(unsafe.Add(a, uint32(ca)+36))
	if cb != 0 {
		goto d6
	}
	eq = ie
d7:
	iu = -1
	iv = *(*int32)(unsafe.Add(a, uint32(eq)))
	iw = op + iv
	if uint32(iw) < uint32(iv) {
		goto d8
	}
	er = iw
d9:
	ix = er + 20
	if uint32(ix) < uint32(er) {
		goto ea
	}
	a6 = ix
eb:
	*(*int32)(unsafe.Add(a, uint32(eq))) = a6
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(iy == 0)|base.B2i32(uint32(a6) < 1000001) != 0 {
		goto Z
	}
	if a6 != -1 {
		goto ec
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8755024
	cc = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, cc, cc, cc, cc, 8461360, c+192)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
Z:
	m.StepsLeft = b - 1
	ow = Fn6124(m, l0, R-24, R-16, 1)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	cd = aA
	ce = a4 + base.B2i32(0 < ow)
	goto an
d4:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+72)))
	if oq&2 != 0 {
		goto Z
	}
	goto d5
d6:
	eq = cb + 76
	goto d7
d8:
	er = iu
	goto d9
ea:
	a6 = iu
	goto eb
ec:
	os = base.I32_div_u_s(a6, iy)
	iz = -1
	ot = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	ou = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	iA = it + (ot - ou)
	if uint32(iA) < uint32(it) {
		goto ee
	}
	es = iA
ef:
	iB = es + or
	if uint32(iB) < uint32(es) {
		goto eg
	}
	iC = iB
eh:
	if uint32(os) <= uint32(iC) {
		goto Z
	}
	goto ed
ee:
	es = iz
	goto ef
eg:
	iC = iz
	goto eh
aZ:
	et = 0
	eu = iE
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = p + et<<2
	aB = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if aB != 0 {
		goto ej
	}
	iN = eu
ek:
	ew = 2147483647
	ck = iN
aA:
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = ew
	iO = et + 5
	if iO < w {
		et = iO
		eu = ck
		goto ei
	}
	iP = ck
	goto a0
ej:
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if oA == aB {
		goto el
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = aB
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	a8 = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if a8 == 0 {
		goto aa
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	iH = (a8 - 1) & cg
	iI = iH
	ch = iG + iH<<3
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if iJ == 0 {
		goto aa
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if base.B2i32(ci == 2147483647)|base.B2i32(iJ != cg) == 0 {
		goto en
	}
eo:
	cj = iI + 1
	oD = base.B2i32(cj == a8)
	if cj == a8 {
		goto ep
	}
	iK = cj
eq:
	if cj == a8 {
		goto er
	}
	iL = ch + 8
es:
	iI = iK
	ch = iL
	goto em
el:
	ew = 2147483646
	ck = eu
	goto aA
aa:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = iM
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = iF
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aB
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 201, 2, aB, iF, d, iM, 8744475, c+160)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	iN = cg
	goto ek
et:
	oE = *(*int32)(unsafe.Add(a, uint32(ev)+24))
	if oE <= ci {
		ew = ci
		ck = cg
		goto aA
	}
	goto aa
en:
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	oC = *(*int32)(unsafe.Add(a, uint32(oB+ci<<3)))
	if oC == aB {
		goto et
	}
	goto eo
ep:
	iK = 0
	goto eq
er:
	iL = iG
	goto es
e:
	kU = 0
	if base.B2i32(W == kU)|base.B2i32(j <= kU) != 0 {
		goto ab
	}
	fn = 0
	if j != 1 {
		goto eu
	}
	kZ = fn
	k0 = fn
ev:
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	qB = *(*int32)(unsafe.Add(a, uint32(qA+kZ<<2)))
	if 0 <= qB {
		goto ab
	}
	qC = *(*int32)(unsafe.Add(a, uint32(aa+k0<<2)+12))
	qD = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[qD].(func(*base.Module, int32))(m, qC)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	cT = ak
	goto n
aB:
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	ak = 0
	aa = qp
	goto e
ew:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 114, 8596479)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	goto aB
a3:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	ak = d
	aa = p
	goto e
a2:
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	iT = oH
	ez = x << 2
	goto a4
a5:
	base.MemoryFill(m, iT, int32(255), ez)
	goto a6
a8:
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	ba = -263905534
	af = oN
	goto ap
a9:
	if a9 != 0 {
		ag = ac
		ah = ad
		goto h
	}
	ba = -649879474
	af = 0
	goto ap
ba:
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	eF = iZ
	i0 = eE
	i1 = iY
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = eF << 2
	i3 = oT + i2
	oU = *(*int32)(unsafe.Add(a, uint32(i3)))
	if ae != oU {
		goto ac
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	switch i4 - 2147483646 {
	case 0:
		goto ey
	case 1:
		goto ez
	default:
	}
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	oX = *(*int32)(unsafe.Add(a, uint32(oW+i4<<3+4)))
	if af == oX {
		goto ad
	}
ac:
	cn = i1 + 1
	o2 = base.B2i32(uint32(cn) < uint32(x))
	if uint32(cn) < uint32(x) {
		goto eA
	}
	i6 = 0
eB:
	if uint32(cn) < uint32(x) {
		goto eC
	}
	co = iX
eD:
	i7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 0 <= i7 {
		eF = i7
		i0 = co
		i1 = i6
		goto ex
	}
	i8 = co
	goto bb
ad:
	if eF == 2147483647 {
		ag = ac
		ah = ad
		goto h
	}
	oY = *(*int32)(unsafe.Add(a, uint32(i2+p)+4))
	if oY == a9 {
		goto eE
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ae
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 203, 2, ae, af, cm, cm, 8744246, c+144)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	ag = ac
	ah = ad + 1
	goto h
ez:
	if af != 0 {
		goto ac
	}
	goto ad
ey:
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if af != oV {
		goto ac
	}
	goto ad
eE:
	if a9 == 0 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a9
	i5 = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 42, 3, a9, ae, i5, i5, 8744148, c+128)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	ag = ac + 1
	ah = ad
	goto h
eF:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ae
	eG = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 42, 3, ae, eG, eG, eG, 8744205, c+112)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	ag = ac + 1
	ah = ad
	goto h
eA:
	i6 = cn
	goto eB
eC:
	co = i0 + 4
	goto eD
p:
	if eH == 0 {
		goto ae
	}
	kd = E << 2
	if kd != 0 {
		goto eG
	}
eH:
	if j <= 0 {
		goto ae
	}
	ke = 0
	cI = ke
	e3 = ke
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = B + cI<<2
	bi = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	if bi == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(kf)))
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP+e3<<2)))
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	kg = *(*int32)(unsafe.Add(a, uint32(pR)+24))
	e5 = base.I32_rotl(kg, int32(15))
	e6 = kg ^ 15104
	cJ = 0
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = bi + cJ
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh))))
	if ki == 0 {
		bj = e5
		e8 = e6
		goto af
	}
	cK = (e6 + ki) * 9
	e7 = base.I32_rotl(cK+e5, int32(7)) * 5
	if cJ == -2 {
		bj = e7
		e8 = cK
		goto af
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(kh+1))))
	if kj == 0 {
		bj = e7
		e8 = cK
		goto af
	}
	kk = (cK + kj) * 9
	e5 = base.I32_rotl(kk+e7, int32(7)) * 5
	e6 = kk
	cJ = cJ + 2
	goto eJ
bc:
	je = jd
	jf = jb
	jg = jc
	eI = d + 1
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = (jg + je&255) * 9
	jh = base.I32_rotl(eJ+jf, int32(7)) * 5
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if ji != 0 {
		je = ji
		jf = jh
		jg = eJ
		eI = eI + 1
		goto eK
	}
	jj = jh
	jk = eJ
	goto bd
eL:
	aj = cF
	B = cG
	bh = cH
	goto p
D:
	kc = eT + 1
	pN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if kc < pN {
		aC = cF
		eT = kc
		aD = cG
		bc = e2
		cs = cH
		goto bf
	}
	goto eL
w:
	if ex < 2 {
		goto ag
	}
	pj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	jG = (pj ^ aE + aE<<5 + int32(uint32(aE)>>26)&31 | -2147483648) & (E - 1)
	eV = jF + jG<<2
	jH = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 0 <= jH {
		goto eM
	}
	jP = eV
eN:
	*(*int32)(unsafe.Add(a, uint32(jP))) = aC
ag:
	ps = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+64))
	if cB != 0 {
		goto eO
	}
eP:
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	jQ = *(*int32)(unsafe.Add(a, uint32(cA)+36))
	if cB != 0 {
		goto eQ
	}
	eX = l0 + 468
eR:
	jR = -1
	jS = *(*int32)(unsafe.Add(a, uint32(eX)))
	jT = ps + jS
	if uint32(jT) < uint32(jS) {
		goto eS
	}
	eY = jT
eT:
	jU = eY + 20
	if uint32(jU) < uint32(eY) {
		goto eU
	}
	bf = jU
eV:
	*(*int32)(unsafe.Add(a, uint32(eX))) = bf
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(jV == 0)|base.B2i32(uint32(bf) < 1000001) != 0 {
		goto ah
	}
	if bf != -1 {
		goto eW
	}
eX:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8755024
	cC = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, cC, cC, cC, cC, 8461360, c - -64)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
ah:
	j0 = aC + 5
	if j0 <= bc {
		goto eY
	}
	j1 = 0
eZ:
	if j1 == 0 {
		goto e0
	}
	e0 = aD
	kb = bc
e1:
	bg = e0 + aC<<2
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	*(*int32)(unsafe.Add(a, uint32(bg+8))) = cw
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = T
	pH = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(bg+12))) = pH
	pI = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	*(*int32)(unsafe.Add(a, uint32(bg+16))) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if pJ == 0 {
		goto ai
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if pK != 1 {
		goto ai
	}
	pL = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if pL == 0 {
		goto ai
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	m.StepsLeft = b - 1
	Fn6015(m, l0, 4, 538, 2, S, d, e1, e1, 8729653, c+48)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
ai:
	cF = j0
	cG = e0
	e2 = kb
	cH = cs + 1
	goto D
bg:
	cw = jw
	aE = jv
	Z = 0
	goto w
bh:
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cw = 2147483646
	aE = -263905534
	Z = pa
	goto w
e2:
	pg = *(*int32)(unsafe.Add(a, uint32(jC+4)))
	ph = *(*int32)(unsafe.Add(a, uint32(ct)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph+be*20)+8))
	cw = be
	aE = pi
	Z = pg
	goto w
E:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = T
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 201, 2, T, S, d, eU, 8744475, c+96)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	cw = jw
	aE = jv
	Z = eU
	goto w
e3:
	pe = *(*int32)(unsafe.Add(a, uint32(ct)+24))
	if pe <= be {
		goto e2
	}
	goto E
bj:
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	jC = pb + be<<3
	pc = *(*int32)(unsafe.Add(a, uint32(jC)))
	if pc == T {
		goto e3
	}
	goto bk
bl:
	jD = 0
	goto bm
bn:
	jE = jx
	goto bo
eM:
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	eW = jH
	jI = eV
	jJ = jG
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = eW << 2
	jL = pk + jK
	pl = *(*int32)(unsafe.Add(a, uint32(jL)))
	if S != pl {
		goto aj
	}
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+8))
	switch jM - 2147483646 {
	case 0:
		goto e5
	case 1:
		goto e6
	default:
	}
	pn = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	po = *(*int32)(unsafe.Add(a, uint32(pn+jM<<3+4)))
	if Z == po {
		goto ak
	}
aj:
	cy = jJ + 1
	pr = base.B2i32(uint32(cy) < uint32(E))
	if uint32(cy) < uint32(E) {
		goto e7
	}
	jN = 0
e8:
	if uint32(cy) < uint32(E) {
		goto e9
	}
	cz = jF
fa:
	jO = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 0 <= jO {
		eW = jO
		jI = cz
		jJ = jN
		goto e4
	}
	jP = cz
	goto eN
ak:
	if eW == 2147483647 {
		goto ag
	}
	pp = *(*int32)(unsafe.Add(a, uint32(jK+aD)+4))
	if pp == T {
		goto fb
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = S
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 203, 2, S, Z, cx, cx, 8744246, c+80)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	goto ag
e6:
	if Z != 0 {
		goto aj
	}
	goto ak
e5:
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if Z != pm {
		goto aj
	}
	goto ak
fb:
	cF = aC
	cG = aD
	e2 = bc
	cH = cs
	goto D
e7:
	jN = cy
	goto e8
e9:
	cz = jI + 4
	goto fa
eO:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+72)))
	if pt&2 != 0 {
		goto ah
	}
	goto eP
eQ:
	eX = cB + 76
	goto eR
eS:
	eY = jR
	goto eT
eU:
	bf = jR
	goto eV
eW:
	pv = base.I32_div_u_s(bf, jV)
	jW = -1
	pw = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	px = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	jX = jQ + (pw - px)
	if uint32(jX) < uint32(jQ) {
		goto fc
	}
	eZ = jX
fd:
	jY = eZ + pu
	if uint32(jY) < uint32(eZ) {
		goto fe
	}
	jZ = jY
ff:
	if uint32(pv) <= uint32(jZ) {
		goto ah
	}
	goto eX
fc:
	eZ = jW
	goto fd
fe:
	jZ = jW
	goto ff
eY:
	j1 = aD
	goto eZ
e0:
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	j3 = 5
	cD = base.I32_div_s(j2, j3)
	if j3 <= j2 {
		goto fg
	}
	cE = 10
fh:
	pz = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	pA = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	j8 = m.T0[pA].(func(*base.Module, int32, int32) int32)(m, pz, cE*20)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	if j8 != 0 {
		goto fi
	}
fj:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	goto aB
fg:
	if 89478485 < uint32(cD) {
		goto ew
	}
	j4 = 100000000
	j5 = 1
	j6 = int32(uint32(cD+j5) >> (uint(j5) % 32))
	if uint32(j4-j6) < uint32(cD) {
		goto fk
	}
	j7 = j6 + cD
fl:
	cE = j7
	goto fh
fk:
	j7 = j4
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = j9
	ka = cE * 5
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = ka
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	e0 = pG
	kb = ka
	goto e1
fi:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = j8
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	pD = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	j9 = m.T0[pD].(func(*base.Module, int32, int32) int32)(m, pC, cE<<2)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	if j9 != 0 {
		goto fm
	}
	goto fj
ae:
	if 0 < aj {
		goto fn
	}
fo:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+516))
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if fh == p7 {
		goto fp
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if fh != 0 {
		goto fq
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if kN != 2147483647 {
		fl = kN
		goto aC
	}
	I = 0
g:
	kQ = 0
	if base.B2i32(i == kQ)|I == kQ {
		goto fr
	}
fs:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	kR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kR == 0 {
		ak = d
		aa = B
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, uint32(kR)+116))
	if fm == 0 {
		ak = d
		aa = B
		goto e
	}
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if qg != 0 {
		ak = d
		aa = B
		goto e
	}
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < X {
		goto ft
	}
	kT = 0
	ql = base.I32_div_s(aj, int32(5))
	m.StepsLeft = b - 1
	m.T0[fm].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, kS, d, i, I, kT, kT, ql, bh, B)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	ak = d
	aa = B
	goto e
eG:
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	base.MemoryFill(m, pO, int32(255), kd)
	goto eH
v:
	kw = e3 + 1
	if kw != j {
		cI = cI + 5
		e3 = kw
		goto eI
	}
	goto ae
fu:
	km = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	kn = (pQ | -2147483648 ^ fb + fb<<5 + int32(uint32(fb)>>26)&31 | -2147483648) & (E - 1)
	fc = km + kn<<2
	ko = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 0 <= ko {
		goto fv
	}
	ku = fc
fw:
	*(*int32)(unsafe.Add(a, uint32(ku))) = cI
	goto v
fx:
	e9 = bj ^ e8 + base.I32_rotl(bj, int32(14))
	fa = bj ^ e9 + base.I32_rotl(e9, int32(26))
	kl = fa ^ e9 + base.I32_rotl(fa, int32(5))
	fb = kl ^ fa + base.I32_rotl(kl, int32(24)) | -2147483648
	goto fu
af:
	goto fx
fy:
	if fd == 2147483647 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bi
	kv = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 42, 3, bi, e4, kv, kv, 8744148, c+32)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	goto v
fv:
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	fd = ko
	kp = fc
	kq = kn
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kr = pS + fd<<2
	pT = *(*int32)(unsafe.Add(a, uint32(kr)))
	if pT == e4 {
		goto fA
	}
fB:
	cL = kq + 1
	pV = base.B2i32(uint32(cL) < uint32(E))
	if uint32(cL) < uint32(E) {
		goto fC
	}
	ks = 0
fD:
	if uint32(cL) < uint32(E) {
		goto fE
	}
	cM = km
fF:
	kt = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 0 <= kt {
		fd = kt
		kp = cM
		kq = ks
		goto fz
	}
	ku = cM
	goto fw
fA:
	pU = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	if bi == pU {
		goto fy
	}
	goto fB
fC:
	ks = cL
	goto fD
fE:
	cM = kp + 4
	goto fF
fn:
	kx = 1
	pX = base.I32_div_u_s(aj-kx, int32(5))
	ky = 0
	aF = B + 16
	fe = ky
	ff = ky
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = aF - 8
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	switch kA - 2147483646 {
	case 0:
		goto fH
	case 1:
		fg = 0
		goto aD
	default:
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ+kA<<3+4)))
	fg = p0
aD:
	*(*int32)(unsafe.Add(a, uint32(kz))) = fg
	if j <= fe {
		goto aE
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1+ff)))
	if p2 < 0 {
		goto aE
	}
	kB = aF - 4
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p3 = *(*int32)(unsafe.Add(a, uint32(kC)+12))
	p4 = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = p3 + p4
	p5 = *(*int32)(unsafe.Add(a, uint32(kC)+12))
	p6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = p5 + p6
aE:
	kD = fe + 1
	if pX+kx != kD {
		aF = aF + 20
		fe = kD
		ff = ff + 4
		goto fG
	}
	goto fo
fH:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	fg = pY
	goto aD
fp:
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	I = p8
	goto g
aC:
	qc = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	if fl < qc {
		goto fI
	}
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	kO = *(*int32)(unsafe.Add(a, uint32(qd+fl<<3+4)))
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	if qe != 0 {
		goto fJ
	}
	kP = 0
fK:
	I = kP
	goto g
fq:
	cO = 0
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if bk == cO {
		I = cO
		goto g
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+512))
	kG = kF & (bk - 1)
	kH = kE + kG<<3
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	if kI == 0 {
		I = cO
		goto g
	}
	kJ = kG
	fi = kH
	kK = kI
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kF != kK {
		goto aF
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if fj == 2147483647 {
		goto aF
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	qa = *(*int32)(unsafe.Add(a, uint32(p9+fj<<3)))
	if qa == fh {
		fl = fj
		goto aC
	}
aF:
	cP = kJ + 1
	qb = base.B2i32(cP == bk)
	if cP == bk {
		goto fM
	}
	kL = cP
fN:
	if cP == bk {
		goto fO
	}
	fk = fi + 8
fP:
	kM = *(*int32)(unsafe.Add(a, uint32(fk)))
	if kM != 0 {
		kJ = kL
		fi = fk
		kK = kM
		goto fL
	}
	I = cO
	goto g
fM:
	kL = 0
	goto fN
fO:
	fk = kE
	goto fP
fI:
	I = 0
	goto g
fJ:
	kP = kO
	goto fK
fr:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 201, 2, i, d, cQ, cQ, 8744433, c+16)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	goto fs
ft:
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	qj = base.I32_div_s(aj, int32(5))
	m.StepsLeft = b - 1
	m.T0[fm].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, kS, d, i, I, X, qh+(qi-X)<<3, qj, bh, B)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ak = d
	aa = B
	goto e
eu:
	kV = 1
	kW = j & -2
	kX = 10
	kY = fn
	cR = 4
	cS = aa + 32
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	qr = *(*int32)(unsafe.Add(a, uint32(qq+cR-4)))
	if qr < 0 {
		goto fR
	}
fS:
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	qw = *(*int32)(unsafe.Add(a, uint32(qv+cR)))
	if qw < 0 {
		goto fT
	}
fU:
	fo = kY + 2
	if kW != fo {
		kY = fo
		cR = cR + 8
		cS = cS + 40
		goto fQ
	}
	if j&kV == 0 {
		goto ab
	}
	kZ = fo
	k0 = int32(uint32(kW-2)>>(uint(kV)%32))*kX + kX
	goto ev
fR:
	qs = *(*int32)(unsafe.Add(a, uint32(cS-20)))
	qt = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[qt].(func(*base.Module, int32))(m, qs)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	goto fS
fT:
	qx = *(*int32)(unsafe.Add(a, uint32(cS)))
	qy = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[qy].(func(*base.Module, int32))(m, qx)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	goto fU
aO:
	fp = 2147483647
	goto aP
}
func Fn7930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var J, nr, ns, a5, nt, nu, nv, c, dF, U, dG, j, nw, ia, nx, bR int32
	var ib, ic, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, f, nI, dH, am int32
	var nJ, dI, id, ie, nK, nL, nM, V, nN, dJ, ig, bS, dK, dL, dM, ih int32
	var bT, dN, bU, dO, dP, dQ, dR, dS, bV, dT, ii, ij, ik, il, im, bW int32
	var nO, nP, nQ, nR, dU, dV, nS, in, bX, nT, io, ip, iq, nU, bY, nV int32
	var nW, dW, dX, ir, is, bZ, nX, it, iu, dY, iv, nY, nZ, g, n0, w int32
	var k, W, a6, X, a7, dZ, an, b0, n1, d0, d1, n2, x, ao, b1, n3 int32
	var d2, d3, n4, Y, ap, b2, n5, d4, d5, n6, y, aq, b3, n7, d6, d7 int32
	var n8, a8, ar, b4, n9, d8, d9, oa, as, at, b5, ob, ea, eb, oc, ec int32
	var iw, ix, iy, ed, b6, ee, b7, od, ef, eg, eh, oe, iz, ei, K, iA int32
	var a9, b8, ej, b9, iB, ek, of, iC, iD, iE, iF, iG, ca, el, em, ba int32
	var cb, og, iH, iI, d, cc, iJ, iK, iL, iM, bb, au, en, oh, oi, oj int32
	var ok, ol, om, cd, Z, eo, ep, eq, bc, er, es, et, bd, eu, on, iN int32
	var ev, ew, ce, cf, ex, cg, ch, be, iO, iP, iQ, iR, ey, ez, oo, op int32
	var oq, iS, iT, iU, ci, iV, bf, or, os, ot, ou, h, ov, ow, ox, oy int32
	var oz, eA, iW, iX, eB, iY, iZ, eC, i0, i1, i2, i3, i4, i5, z, l int32
	var aa, bg, ab, bh, eD, av, cj, oA, eE, eF, oB, A, aw, ck, oC, eG int32
	var eH, oD, ac, ax, cl, oE, eI, eJ, oF, B, ay, cm, oG, eK, eL, oH int32
	var bi, az, cn, oI, eM, eN, oJ, aA, aB, co, oK, eO, eP, oL, eQ, i6 int32
	var i7, i8, eR, cp, eS, cq, oM, eT, eU, eV, oN, C, n, ad, bj, ae int32
	var bk, eW, aC, cr, oO, eX, eY, oP, D, aD, cs, oQ, eZ, e0, oR, af int32
	var aE, ct, oS, e1, e2, oT, E, aF, cu, oU, e3, e4, oV, bl, aG, cv int32
	var oW, e5, e6, oX, aH, aI, cw, oY, e7, e8, oZ, e9, i9, ja, jb, fa int32
	var cx, fb, cy, o0, fc, fd, fe, o1, bm, cz, o2, cA, jc, jd, je, ff int32
	var jf, cB, jg, o3, jh, o4, ji, o5, o6, o7, jj, jk, fg, fh, jl, F int32
	var p, cC, fi, fj, fk, fl, fm, cD, fn, cE, fo, fp, cF, jm, jn, cG int32
	var o8, jo, cH, o9, pa, jp, jq, fq, fr, fs, ft, pb, jr, pc, js, pd int32
	var jt, ju, fu, fv, jv, fw, jw, jx, pe, pf, jy, jz, fx, fy, fz, jA int32
	var jB, jC, pg, q, jD, jE, fA, jF, aJ, jG, bn, fB, jH, jI, aK, bo int32
	var jJ, aL, bp, ph, jK, fC, jL, bq, fD, cI, fE, aM, jM, jN, jO, fF int32
	var br, jP, aN, jQ, jR, jS, bs, fG, jT, aO, jU, jV, jW, fH, fI, jX int32
	var jY, jZ, j0, j1, cJ, fJ, aP, pi, j2, fK, fL, j3, j4, cK, j5, j6 int32
	var fM, pj, j7, j8, pk, j9, ka, pl, fN, kb, fO, kc, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, cL, f6, bt int32
	var f7, f8, f9, cM, ga, gb, gc, pm, kd, ke, cN, gd, ge, gf, pn, cO int32
	var cP, po, kf, pp, pq, kg, kh, gg, pr, ps, pt, cQ, gh, pu, cR, pv int32
	var cS, pw, gi, gj, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt int32
	var ku, px, cT, kv, py, pz, pA, pB, gk, gl, gm, kw, kx, cU, pC, ky int32
	var gn, pD, gp, gq, kz, kA, kB, pE, r, kC, kD, gr, kE, aQ, kF, bu int32
	var gs, kG, kH, aR, bv, kI, aS, bw, pF, kJ, gt, kK, bx, gu, cV, gv int32
	var aT, kL, kM, kN, gw, by, kO, aU, kP, kQ, kR, bz, gx, kS, aV, kT int32
	var kU, kV, gy, gz, kW, kX, kY, kZ, k0, cW, gA, aW, pG, k1, gB, gC int32
	var k2, k3, cX, k4, k5, gD, pH, k6, k7, pI, k8, k9, pJ, gE, la, gF int32
	var lb, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, cY, gX, bA, gY, gZ, g0, cZ, g1, g2, g3, pK, lc, ld, c0 int32
	var g4, g5, g6, pL, c1, c2, pM, le, pN, pO, lf, lg, lh, li, lj, pP int32
	var lk, g7, pQ, o, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, bB int32
	var p2, c3, ll, c4, p3, p4, p5, g8, g9, ag, p6, L, p7, p8, lm, p9 int32
	var qa, ln, qb, qc, lo, qd, qe, lp, lq, e, qf, qg, qh, G, c5, ha int32
	var lr, qi, hb, hc, hd, he, c6, c7, ls, qj, lt, lu, hf, hg, c8, hh int32
	var hi, qk, c9, ql, hj, qm, qn, qo, lv, hk, lw, lx, ly, ah, N, da int32
	var hl, db, qp, dc, dd, qq, de, qr, df, qs, dg, hm, ai, bC, aX, hn int32
	var bD, ho, qt, qu, qv, qw, lz, hp, lA, lB, dh, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, qx, lQ, qy, O, lR, di, qz int32
	var lS, qA, lT, qB, lU, qC, lV, hq, lW, hr, lX, lY, lZ, dj, l4, aY int32
	var hs, P, Q, l5, dk, qD, l6, qE, l7, qF, l8, qG, ht, R, l9, dl int32
	var qH, ma, qI, mb, qJ, mc, qK, bE, qL, hu, qM, md, qN, me, mf, aZ int32
	var mg, mh, mi, qO, qP, mj, bF, hv, qQ, qR, hw, hx, mk, hy, bG, dm int32
	var ml, mm, qS, mn, mo, mp, hz, mq, hA, hB, dn, hC, hD, qT, mr, hE int32
	var hF, H, I, hG, do, hH, ms, s, mt, hI, dp, dq, S, dr, qU, mu int32
	var mv, t, qV, qW, qX, qY, qZ, q0, q1, q2, q3, mw, hJ, mx, my, mz int32
	var mA, q4, mB, hK, mC, hL, hM, q5, q6, a0, q7, q8, hN, ds, hO, bH int32
	var dt, q9, hP, ra, rb, rc, bI, rd, mD, re, rf, mE, bJ, hQ, du, hR int32
	var mF, mG, mH, mI, mJ, hS, aj, dv, dw, dx, T, a1, bK, rg, bL, rh int32
	var hT, mK, ri, mL, mM, mN, mO, hU, rj, mP, mQ, dy, rk, mR, mS, hV int32
	var rl, u, ak, a2, bM, rm, hW, rn, mT, mU, mV, mW, hX, ro, mX, mY int32
	var dz, rp, mZ, m0, hY, m1, rq, rr, rs, hZ, rt, ru, i, dA, m2, a3 int32
	var bN, h0, m3, m4, rv, rw, m5, dB, rx, m6, m7, dC, h1, ry, rz, rA int32
	var rB, rC, rD, rE, m8, h2, dD, rF, m9, rG, rH, rI, rJ, rK, rL, bO int32
	var bP, na, bQ, rM, nb, rN, nc, rO, rP, rQ, rR, al, rS, rT, nd, h3 int32
	var h4, ne, rU, nf, rV, rW, h5, ng, rX, nh, a4, v, rY, dE, h6, ni int32
	var rZ, r0, nj, r1, nk, r2, r3, h7 int32
	var nl int64
	var nm, h8, h9, nn, no, np, nq float64
	_, _, _ = of, og, qU
	J = 0
	if l3 != 0 {
		goto as
	}
	nu = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[25])))
	if nu == 0 {
		goto d
	}
	c = l0
	dF = l0 + 7224
at:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	if 0 <= U {
		goto au
	}
	dG = 256
av:
	if l2 < dG {
		goto aw
	}
	j = dG
ax:
	if l3 == 0 {
		goto ay
	}
	nF = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[27])))
	if nF != 2 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn7713(m, c)
	b = m.M
	a = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
az:
	lk = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[28])))
	if lk != 0 {
		goto aA
	}
	g7 = 2
aB:
	pQ = m.G0
	o = pQ - 1072
	m.G0 = o
	base.MemoryFill(m, o+48, int32(0), int32(1024))
	if uint32(j-257) <= 4294967039 {
		goto aC
	}
	pS = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	pT = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	pU = Fn7704(m, pS, pT)
	b = m.M
	a = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if pU != 0 {
		i = J
		goto b
	}
	pW = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	pX = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	pY = Fn7704(m, pW*pX, 4)
	b = m.M
	a = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	if pY != 0 {
		i = J
		goto b
	}
	p0 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p1 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	bB = Fn4990(m, p0*p1<<2)
	b = m.M
	a = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	if bB == 0 {
		i = J
		goto b
	}
	if g7 <= 0 {
		goto aD
	}
	c3 = g7
aE:
	ll = bB
	c4 = J
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p3 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c4 < p3 {
		goto aG
	}
	m.StepsLeft = a - 1
	e = Fn4990(m, 8340)
	b = m.M
	a = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	qg = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	qh = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	G = e + 1040
	c5 = 0
	base.MemoryFill(m, G, c5, int32(5120))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = c3
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[29]))) = bB
	ha = qg * qh << 2
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = ha
	lr = e + 6160
	qi = base.I32_div_u_s(int32(65536), j)
	hb = c5
	hc = j
	hd = c5
	he = c5
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hc != 0 {
		goto aI
	}
	qj = base.I32_div_s(c3-1, int32(3))
	*(*int32)(unsafe.Add(b, uint32(e))) = qj + 30
	lt = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[29])))
	lu = 0
	hf = e + 8208
	hg = hf
	c8 = lu
	hh = lu
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c8 != 32 {
		goto aK
	}
	hi = 32
	*(*int32)(unsafe.Add(b, uint32(o)+32)) = hi
	m.StepsLeft = a - 1
	Fn7709(m, 5, 8744706, o+hi)
	b = m.M
	a = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	c9 = base.I32_div_s(ha, c3<<2)
	ql = base.I32_div_s(c9, int32(100))
	hj = *(*int32)(unsafe.Add(b, uint32(e)+4))
	qm = base.I32_rem_s(hj, int32(499))
	if qm != 0 {
		hk = 1996
		goto o
	}
	qn = base.I32_rem_s(hj, int32(491))
	if qn != 0 {
		hk = 1964
		goto o
	}
	qo = base.I32_rem_s(hj, int32(487))
	if qo != 0 {
		goto aL
	}
	lv = 2012
aM:
	hk = lv
o:
	if uint32(c9+99) < 199 {
		goto aN
	}
	lw = ql
aO:
	lx = 0
	if lx < c9 {
		goto aP
	}
	ly = lx
aQ:
	ah = lt
	N = 1024
	da = hi
	hl = 2048
	db = J
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if db != ly {
		goto aR
	}
	*(*float64)(unsafe.Add(b, uint32(o)+16)) = base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(N), float32(0.0009765625)))
	m.StepsLeft = a - 1
	Fn7709(m, 5, 8761426, o+16)
	b = m.M
	a = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	hw = 0
	hx = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if hw < hx {
		goto aS
	}
	mk = hw
aT:
	hy = G
	bG = hw
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if mk == bG {
		goto aV
	}
	dm = 0
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dm != 16 {
		goto aX
	}
	mp = 20
	*(*int32)(unsafe.Add(b, uint32(e+bG*mp)+1056)) = bG
	hy = hy + mp
	bG = bG + 1
	goto aU
f:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return h7
c:
	if v == 0 {
		h7 = a4
		goto g
	}
	rY = *(*int32)(unsafe.Add(b, uint32(v)))
	if rY == 0 {
		goto h
	}
	dE = 0
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h6 = *(*int32)(unsafe.Add(b, uint32(v)))
	if dE == 128 {
		goto aZ
	}
	ni = *(*int32)(unsafe.Add(b, uint32(h6+dE)))
	if ni != 0 {
		goto a0
	}
a1:
	dE = dE + 4
	goto aY
a2:
	m.StepsLeft = a - 1
	Fn7713(m, c)
	b = m.M
	a = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	nh = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = nh
	a4 = nh
	v = al
	goto c
i:
	ng = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = ng
	a4 = ng
	v = h5
	goto c
e:
	rS = *(*int32)(unsafe.Add(b, uint32(dF)))
	if rS == 0 {
		goto a3
	}
	if l3 != 0 {
		goto a2
	}
	rT = *(*int32)(unsafe.Add(b, uint32(c)))
	if rT == 0 {
		h5 = al
		goto i
	}
	nd = 0
	h3 = nd
	h4 = nd
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ne = *(*int32)(unsafe.Add(b, uint32(c)))
	rU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if rU <= h3 {
		goto a5
	}
	nf = *(*int32)(unsafe.Add(b, uint32(ne+h4)))
	if nf != 0 {
		goto a6
	}
a7:
	h3 = h3 + 1
	h4 = h4 + 4
	goto a4
q:
	al = 0
	goto e
d:
	m.StepsLeft = a
	return 1
r:
	nR = *(*int32)(unsafe.Add(b, uint32(c)+4))
	dU = nR*6 + 12
	m.StepsLeft = a - 1
	dV = Fn7707(m, nL, dU)
	b = m.M
	a = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = dV
	if dV == 0 {
		al = f
		goto e
	}
	if dU != 0 {
		goto a8
	}
a9:
	in = 0
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = in
	bX = in
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bX != 128 {
		goto bb
	}
	io = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ip = 0
	if ip < io {
		goto bc
	}
	iq = ip
bd:
	nU = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bY = 0
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bY != iq {
		goto bf
	}
	m.StepsLeft = a - 1
	nY = Fn7704(m, j, 32)
	b = m.M
	a = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	if nY != 0 {
		bm = am
		goto j
	}
	m.StepsLeft = a - 1
	g = Fn4990(m, j<<5)
	b = m.M
	a = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if g == 0 {
		bm = am
		goto j
	}
	nl = 133143986176
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = nl
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 270582939648
	*(*int64)(unsafe.Add(b, uint32(g))) = nl
	w = *(*int32)(unsafe.Add(b, uint32(g)+20))
	k = *(*int32)(unsafe.Add(b, uint32(g)+16))
	W = *(*int32)(unsafe.Add(b, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(b, uint32(g)+8))
	X = *(*int32)(unsafe.Add(b, uint32(f)))
	a7 = *(*int32)(unsafe.Add(b, uint32(g)+4))
	dZ = *(*int32)(unsafe.Add(b, uint32(g)))
	if a7 <= dZ {
		goto s
	}
	an = dZ
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a7 < an {
		goto s
	}
	b0 = a6
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b0 <= W {
		goto bi
	}
	an = an + 1
	goto bg
bj:
	nQ = *(*int32)(unsafe.Add(b, uint32(dF)))
	if nQ == 0 {
		h7 = J
		goto g
	}
	h5 = J
	goto i
bk:
	bW = 0
	nO = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	nP = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7746(m, a5, l0, bW, bW, bW, bW, nO, nP)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l3))) = a5
	goto d
bl:
	nv = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[25])))
	if nv == 0 {
		goto bk
	}
	c = a5
	dF = l0 + 7224
	goto at
as:
	nr = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ns = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	a5 = Fn7711(m, nr, ns)
	b = m.M
	a = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = a5
	if a5 != 0 {
		goto bl
	}
	goto f
a:
	m.StepsLeft = a
	return 0
au:
	dG = 255
	goto av
aw:
	j = l2
	goto ax
m:
	m.StepsLeft = a - 1
	f = Fn4991(m, 20, 1)
	b = m.M
	a = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	dH = 0
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = dH
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = dH
	m.StepsLeft = a - 1
	am = Fn4990(m, 128)
	b = m.M
	a = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = am
	dI = dH
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	id = dI + 4
	if id != 132 {
		goto bn
	}
	m.StepsLeft = a - 1
	nL = Fn4990(m, 6)
	b = m.M
	a = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn4990(m, 2044)
	b = m.M
	a = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = V
	if V == 0 {
		goto r
	}
	dJ = V + 1020
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = dJ
	ig = 0
	bS = ig
	dK = dJ
	dL = ig
	dM = dJ
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bS == 16 {
		goto bp
	}
	*(*int32)(unsafe.Add(b, uint32(dM))) = bS
	*(*int32)(unsafe.Add(b, uint32(dK))) = dL
	il = 4
	im = 1
	bS = bS + im
	dK = dK - il
	dL = dL - im
	dM = dM + il
	goto bo
bq:
	nH = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[27])))
	if nH == 2 {
		goto az
	}
	goto m
ay:
	nw = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	ia = Fn4991(m, 4, nw)
	b = m.M
	a = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = ia
	if ia == 0 {
		goto bj
	}
	bR = 0
	ib = -1
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ic = ib + 1
	ny = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if ny <= ic {
		goto bq
	}
	nz = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	nA = Fn4991(m, 1, nz)
	b = m.M
	a = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(nC+bR))) = nA
	nD = *(*int32)(unsafe.Add(b, uint32(c)))
	nE = *(*int32)(unsafe.Add(b, uint32(nD+bR)))
	if nE != 0 {
		bR = bR + 4
		ib = ic
		goto br
	}
	goto q
bn:
	m.StepsLeft = a - 1
	ie = Fn4990(m, 4096)
	b = m.M
	a = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(dI+am))) = ie
	if ie != 0 {
		dI = id
		goto bm
	}
	al = f
	goto e
bp:
	ih = 16
	dN = ih
	dO = ih
	dQ = V + 956
	dS = V + 1084
	bT = dN
	bU = dO
	dP = dQ
	dR = dS
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bT != 48 {
		*(*int32)(unsafe.Add(b, uint32(dR))) = bU
		*(*int32)(unsafe.Add(b, uint32(dP))) = 0 - bU
		ij = 4
		ik = 1
		dN = bT + ik
		dO = bU + bT&ik
		dQ = dP - ij
		dS = dR + ij
		bT = dN
		bU = dO
		dP = dQ
		dR = dS
		goto bs
	}
	bV = 828
	dT = V + 1212
bt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bV == -4 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(dT))) = 32
	*(*int32)(unsafe.Add(b, uint32(bV+V))) = -32
	ii = 4
	bV = bV - ii
	dT = dT + ii
	goto bt
a8:
	base.MemoryFill(m, dV, int32(0), dU)
	goto a9
bb:
	nT = *(*int32)(unsafe.Add(b, uint32(am+bX)))
	base.MemoryFill(m, nT, int32(0), int32(4096))
	bX = bX + 4
	goto ba
bc:
	iq = io
	goto bd
bf:
	nV = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	nW = *(*int32)(unsafe.Add(b, uint32(nV+bY<<2)))
	dW = nU
	dX = nW
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 < dW) {
		bY = bY + 1
		goto be
	}
	ir = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	is = 0
	bZ = *(*int32)(unsafe.Add(b, uint32(dX)))
	if base.B2i32(is <= ir)&base.B2i32(ir == bZ) == is {
		goto bv
	}
bw:
	dW = dW - 1
	dX = dX + 4
	goto bu
bv:
	nX = *(*int32)(unsafe.Add(b, uint32(am+int32(uint32(bZ)>>17)&124)))
	it = nX + int32(uint32(bZ)>>4)&4032 + int32(uint32(bZ)>>2)&62
	iu = int32(*(*uint16)(unsafe.Add(b, uint32(it))))
	dY = iu + 1
	if dY != dY&65535 {
		goto bx
	}
	iv = dY
by:
	*(*uint16)(unsafe.Add(b, uint32(it))) = uint16(iv)
	goto bw
bx:
	iv = iu
	goto by
j:
	cz = 0
bz:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cz != 128 {
		goto bA
	}
	if l1 != 0 {
		goto bB
	}
	ks = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	kt = 0
	if kt < ks {
		goto bC
	}
	ku = kt
bD:
	px = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cT = 0
bE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cT == ku {
		goto t
	}
	kv = cT << 2
	py = *(*int32)(unsafe.Add(b, uint32(c)))
	pz = *(*int32)(unsafe.Add(b, uint32(kv+py)))
	pA = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	pB = *(*int32)(unsafe.Add(b, uint32(pA+kv)))
	gk = px
	gl = pz
	gm = pB
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < gk {
		goto bG
	}
	cT = cT + 1
	goto bE
bH:
	iz = 1
	if j <= iz {
		goto bI
	}
	ei = j
bJ:
	K = 1
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K != ei {
		goto bL
	}
	cc = ei
bM:
	iJ = c + 1040
	iK = c + 16
	iL = c + 3088
	iM = c + 2064
	bb = 0
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cc != bb {
		goto bO
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = cc
	iV = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	if 0 <= iV {
		goto bP
	}
bQ:
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(b, uint32(f)))
	bm = ou
	goto j
u:
	if a7 <= x {
		goto v
	}
	ao = a7
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ao < x {
		goto v
	}
	b1 = a6
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b1 <= W {
		goto bT
	}
	ao = ao - 1
	goto bR
s:
	x = dZ
	goto u
bi:
	n1 = *(*int32)(unsafe.Add(b, uint32(X+an<<2)))
	d0 = k
	d1 = n1 + b0<<6 + k<<1
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d0 <= w) {
		b0 = b0 + 1
		goto bh
	}
	n2 = int32(*(*uint16)(unsafe.Add(b, uint32(d1))))
	if n2 == 0 {
		d0 = d0 + 1
		d1 = d1 + 2
		goto bU
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = an
	x = an
	goto u
w:
	if W <= a6 {
		goto x
	}
	ap = a6
bV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W < ap {
		goto x
	}
	b2 = x
bW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b2 <= Y {
		goto bX
	}
	ap = ap + 1
	goto bV
v:
	Y = a7
	goto w
bT:
	n3 = *(*int32)(unsafe.Add(b, uint32(X+ao<<2)))
	d2 = k
	d3 = n3 + b1<<6 + k<<1
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d2 <= w) {
		b1 = b1 + 1
		goto bS
	}
	n4 = int32(*(*uint16)(unsafe.Add(b, uint32(d3))))
	if n4 == 0 {
		d2 = d2 + 1
		d3 = d3 + 2
		goto bY
	}
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = ao
	Y = ao
	goto w
y:
	if W <= y {
		goto z
	}
	aq = W
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq < y {
		goto z
	}
	b3 = x
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b3 <= Y {
		goto b1
	}
	aq = aq - 1
	goto bZ
x:
	y = a6
	goto y
bX:
	n5 = *(*int32)(unsafe.Add(b, uint32(X+b2<<2)))
	d4 = k
	d5 = n5 + ap<<6 + k<<1
b2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d4 <= w) {
		b2 = b2 + 1
		goto bW
	}
	n6 = int32(*(*uint16)(unsafe.Add(b, uint32(d5))))
	if n6 == 0 {
		d4 = d4 + 1
		d5 = d5 + 2
		goto b2
	}
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = ap
	y = ap
	goto y
A:
	if w <= k {
		goto B
	}
	ar = k
b3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w < ar {
		goto B
	}
	b4 = x
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b4 <= Y {
		goto b5
	}
	ar = ar + 1
	goto b3
z:
	a8 = W
	goto A
b1:
	n7 = *(*int32)(unsafe.Add(b, uint32(X+b3<<2)))
	d6 = k
	d7 = n7 + aq<<6 + k<<1
b6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d6 <= w) {
		b3 = b3 + 1
		goto b0
	}
	n8 = int32(*(*uint16)(unsafe.Add(b, uint32(d7))))
	if n8 == 0 {
		d6 = d6 + 1
		d7 = d7 + 2
		goto b6
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = aq
	a8 = aq
	goto A
C:
	if w <= as {
		goto D
	}
	at = w
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if at < as {
		goto D
	}
	b5 = x
b8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b5 <= Y {
		goto b9
	}
	at = at - 1
	goto b7
B:
	as = k
	goto C
b5:
	n9 = *(*int32)(unsafe.Add(b, uint32(X+b4<<2)))
	d8 = y
	d9 = n9 + y<<6 + ar<<1
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d8 <= a8) {
		b4 = b4 + 1
		goto b4
	}
	oa = int32(*(*uint16)(unsafe.Add(b, uint32(d9))))
	if oa == 0 {
		d8 = d8 + 1
		d9 = d9 - -64
		goto ca
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = ar
	as = ar
	goto C
E:
	iw = (a8 - y) * 12
	ix = (Y - x) << 4
	iy = (ec - as) << 3
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = iw*iw + ix*ix + iy*iy
	ed = 0
	b6 = x
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b6 <= Y {
		goto cc
	}
	*(*int32)(unsafe.Add(b, uint32(g)+28)) = ed
	goto bH
D:
	ec = w
	goto E
b9:
	ob = *(*int32)(unsafe.Add(b, uint32(X+b5<<2)))
	ea = y
	eb = ob + y<<6 + at<<1
cd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(ea <= a8) {
		b5 = b5 + 1
		goto b8
	}
	oc = int32(*(*uint16)(unsafe.Add(b, uint32(eb))))
	if oc == 0 {
		ea = ea + 1
		eb = eb - -64
		goto cd
	}
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = at
	ec = at
	goto E
ce:
	ed = ee
	b6 = b6 + 1
	goto cb
cc:
	ee = ed
	b7 = y
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a8 < b7 {
		goto ce
	}
	od = *(*int32)(unsafe.Add(b, uint32(X+b6<<2)))
	ef = od + b7<<6 + as<<1
	eg = ee
	eh = as
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eh <= ec) {
		ee = eg
		b7 = b7 + 1
		goto cf
	}
	oe = int32(*(*uint16)(unsafe.Add(b, uint32(ef))))
	ef = ef + 2
	eg = eg + base.B2i32(oe != 0)
	eh = eh + 1
	goto cg
bI:
	ei = iz
	goto bJ
ch:
	h = g + K<<5
	ov = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = ov
	ow = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = ow
	ox = *(*int32)(unsafe.Add(b, uint32(d)+20))
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = ox
	oy = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(h))) = oy
	oz = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = oz
	eA = *(*int32)(unsafe.Add(b, uint32(d)+16))
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = eA
	iW = *(*int32)(unsafe.Add(b, uint32(d)+4))
	iX = *(*int32)(unsafe.Add(b, uint32(d)))
	eB = (iW - iX) << 4
	iY = *(*int32)(unsafe.Add(b, uint32(d)+12))
	iZ = *(*int32)(unsafe.Add(b, uint32(d)+8))
	eC = (iY - iZ) * 12
	i0 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if eC < eB {
		goto ci
	}
	i1 = eC
cj:
	if i1 < (i0-eA)<<3 {
		goto ck
	}
	i2 = base.B2i32(eB <= eC)
cl:
	switch i2 - 1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	i3 = base.I32_div_s(iW+iX, int32(2))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i3
	*(*int32)(unsafe.Add(b, uint32(h))) = i3 + 1
F:
	z = *(*int32)(unsafe.Add(b, uint32(d)+20))
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(b, uint32(f)))
	bh = *(*int32)(unsafe.Add(b, uint32(d)+4))
	eD = *(*int32)(unsafe.Add(b, uint32(d)))
	if bh <= eD {
		goto G
	}
	av = eD
co:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bh < av {
		goto G
	}
	cj = bg
cp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cj <= aa {
		goto cq
	}
	av = av + 1
	goto co
bL:
	if K<<1 <= j {
		goto cr
	}
	iG = 0
	ca = g
	el = iG
	em = K
	ba = iG
cs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if em == 0 {
		d = el
		goto H
	}
	cb = *(*int32)(unsafe.Add(b, uint32(ca+24)))
	og = base.B2i32(ba < cb)
	if ba < cb {
		goto ct
	}
	iH = ba
cu:
	if ba < cb {
		goto cv
	}
	iI = el
cw:
	ca = ca + 32
	el = iI
	em = em - 1
	ba = iH
	goto cs
H:
	if d != 0 {
		goto ch
	}
	cc = K
	goto bM
cr:
	iA = 0
	a9 = g
	b8 = iA
	ej = K
	b9 = iA
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ej == 0 {
		d = b8
		goto H
	}
	iB = *(*int32)(unsafe.Add(b, uint32(a9+28)))
	if b9 < iB {
		goto cy
	}
	iE = b8
	iF = b9
cz:
	a9 = a9 + 32
	b8 = iE
	ej = ej - 1
	b9 = iF
	goto cx
cy:
	ek = *(*int32)(unsafe.Add(b, uint32(a9+24)))
	of = base.B2i32(0 < ek)
	if 0 < ek {
		goto cA
	}
	iC = b8
cB:
	if 0 < ek {
		goto cC
	}
	iD = b9
cD:
	iE = iC
	iF = iD
	goto cz
cA:
	iC = a9
	goto cB
cC:
	iD = iB
	goto cD
ct:
	iH = cb
	goto cu
cv:
	iI = ca
	goto cw
bO:
	au = g + bb<<5
	en = *(*int32)(unsafe.Add(b, uint32(au)+16))
	oh = *(*int32)(unsafe.Add(b, uint32(au)+20))
	oi = *(*int32)(unsafe.Add(b, uint32(au)+12))
	oj = *(*int32)(unsafe.Add(b, uint32(au)+8))
	ok = *(*int32)(unsafe.Add(b, uint32(au)+4))
	ol = *(*int32)(unsafe.Add(b, uint32(au)))
	om = *(*int32)(unsafe.Add(b, uint32(f)))
	cd = 0
	Z = cd
	eo = cd
	ep = cd
	eq = cd
	bc = ol
cE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bc <= ok {
		goto cF
	}
	if Z == 0 {
		goto cG
	}
	ez = Z >> 1
	oo = base.I32_div_s(eq+ez, Z)
	op = base.I32_div_s(ez+eo, Z)
	oq = base.I32_div_s(ez+ep, Z)
	iS = op
	iT = oo
	iU = oq
cH:
	ci = bb << 2
	*(*int32)(unsafe.Add(b, uint32(iJ+ci))) = iS
	*(*int32)(unsafe.Add(b, uint32(ci+iK))) = iU
	*(*int32)(unsafe.Add(b, uint32(ci+iM))) = iT
	*(*int32)(unsafe.Add(b, uint32(ci+iL))) = 0
	bb = bb + 1
	goto bN
cF:
	er = Z
	es = eo
	et = ep
	bd = oj
	eu = eq
cI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(bd <= oi) {
		Z = er
		eo = es
		ep = et
		eq = eu
		bc = bc + 1
		goto cE
	}
	on = *(*int32)(unsafe.Add(b, uint32(om+bc<<2)))
	iN = 2
	ev = en
	ew = on + bd<<6 + en<<1
	ce = er
	cf = es
	ex = en<<3 | 4
	cg = et
	ch = eu
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(ev <= oh) {
		er = ce
		es = cf
		et = cg
		bd = bd + 1
		eu = ch
		goto cI
	}
	be = int32(*(*uint16)(unsafe.Add(b, uint32(ew))))
	if be != 0 {
		goto cK
	}
	iO = ce
	iP = cf
	iQ = cg
	iR = ch
cL:
	ev = ev + 1
	ew = ew + 2
	ce = iO
	cf = iP
	ex = ex + 8
	cg = iQ
	ch = iR
	goto cJ
cK:
	iO = ce + be
	iP = be*(bd<<(uint(iN)%32)|iN) + cf
	iQ = be*(bc<<3|4) + cg
	iR = ex*be + ch
	goto cL
cG:
	ey = 255
	iS = ey
	iT = ey
	iU = ey
	goto cH
bP:
	bf = cc << 2
	*(*int32)(unsafe.Add(b, uint32(iK+bf))) = int32(uint32(iV)>>16) & 255
	or = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[31]))))
	*(*int32)(unsafe.Add(b, uint32(bf+iJ))) = or
	os = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[26]))))
	*(*int32)(unsafe.Add(b, uint32(bf+c)+uint32(_consts[32]))) = 127
	*(*int32)(unsafe.Add(b, uint32(bf+iM))) = os
	*(*int32)(unsafe.Add(b, uint32(bf+iL))) = 0
	goto bQ
cn:
	i5 = base.I32_div_s(eA+i0, int32(2))
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = i5
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = i5 + 1
	goto F
cm:
	i4 = base.I32_div_s(iZ+iY, int32(2))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i4
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = i4 + 1
	goto F
ci:
	i1 = eB
	goto cj
ck:
	i2 = 2
	goto cl
cM:
	C = *(*int32)(unsafe.Add(b, uint32(h)+20))
	n = *(*int32)(unsafe.Add(b, uint32(h)+16))
	ad = *(*int32)(unsafe.Add(b, uint32(h)+12))
	bj = *(*int32)(unsafe.Add(b, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	bk = *(*int32)(unsafe.Add(b, uint32(h)+4))
	eW = *(*int32)(unsafe.Add(b, uint32(h)))
	if bk <= eW {
		goto I
	}
	aC = eW
cN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bk < aC {
		goto I
	}
	cr = bj
cO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cr <= ad {
		goto cP
	}
	aC = aC + 1
	goto cN
J:
	if bh <= A {
		goto K
	}
	aw = bh
cQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aw < A {
		goto K
	}
	ck = bg
cR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ck <= aa {
		goto cS
	}
	aw = aw - 1
	goto cQ
G:
	A = eD
	goto J
cq:
	oA = *(*int32)(unsafe.Add(b, uint32(ab+av<<2)))
	eE = l
	eF = oA + cj<<6 + l<<1
cT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eE <= z) {
		cj = cj + 1
		goto cp
	}
	oB = int32(*(*uint16)(unsafe.Add(b, uint32(eF))))
	if oB == 0 {
		eE = eE + 1
		eF = eF + 2
		goto cT
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = av
	A = av
	goto J
L:
	if aa <= bg {
		goto M
	}
	ax = bg
cU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa < ax {
		goto M
	}
	cl = A
cV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cl <= ac {
		goto cW
	}
	ax = ax + 1
	goto cU
K:
	ac = bh
	goto L
cS:
	oC = *(*int32)(unsafe.Add(b, uint32(ab+aw<<2)))
	eG = l
	eH = oC + ck<<6 + l<<1
cX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eG <= z) {
		ck = ck + 1
		goto cR
	}
	oD = int32(*(*uint16)(unsafe.Add(b, uint32(eH))))
	if oD == 0 {
		eG = eG + 1
		eH = eH + 2
		goto cX
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = aw
	ac = aw
	goto L
N:
	if aa <= B {
		goto O
	}
	ay = aa
cY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ay < B {
		goto O
	}
	cm = A
cZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cm <= ac {
		goto c0
	}
	ay = ay - 1
	goto cY
M:
	B = bg
	goto N
cW:
	oE = *(*int32)(unsafe.Add(b, uint32(ab+cl<<2)))
	eI = l
	eJ = oE + ax<<6 + l<<1
c1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eI <= z) {
		cl = cl + 1
		goto cV
	}
	oF = int32(*(*uint16)(unsafe.Add(b, uint32(eJ))))
	if oF == 0 {
		eI = eI + 1
		eJ = eJ + 2
		goto c1
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = ax
	B = ax
	goto N
P:
	if z <= l {
		goto Q
	}
	az = l
c2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z < az {
		goto Q
	}
	cn = A
c3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cn <= ac {
		goto c4
	}
	az = az + 1
	goto c2
O:
	bi = aa
	goto P
c0:
	oG = *(*int32)(unsafe.Add(b, uint32(ab+cm<<2)))
	eK = l
	eL = oG + ay<<6 + l<<1
c5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eK <= z) {
		cm = cm + 1
		goto cZ
	}
	oH = int32(*(*uint16)(unsafe.Add(b, uint32(eL))))
	if oH == 0 {
		eK = eK + 1
		eL = eL + 2
		goto c5
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ay
	bi = ay
	goto P
R:
	if z <= aA {
		goto S
	}
	aB = z
c6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB < aA {
		goto S
	}
	co = A
c7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if co <= ac {
		goto c8
	}
	aB = aB - 1
	goto c6
Q:
	aA = l
	goto R
c4:
	oI = *(*int32)(unsafe.Add(b, uint32(ab+cn<<2)))
	eM = B
	eN = oI + B<<6 + az<<1
c9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eM <= bi) {
		cn = cn + 1
		goto c3
	}
	oJ = int32(*(*uint16)(unsafe.Add(b, uint32(eN))))
	if oJ == 0 {
		eM = eM + 1
		eN = eN - -64
		goto c9
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = az
	aA = az
	goto R
T:
	i6 = (bi - B) * 12
	i7 = (ac - A) << 4
	i8 = (eQ - aA) << 3
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = i6*i6 + i7*i7 + i8*i8
	eR = 0
	cp = A
da:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cp <= ac {
		goto db
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = eR
	goto cM
S:
	eQ = z
	goto T
c8:
	oK = *(*int32)(unsafe.Add(b, uint32(ab+co<<2)))
	eO = B
	eP = oK + B<<6 + aB<<1
dc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eO <= bi) {
		co = co + 1
		goto c7
	}
	oL = int32(*(*uint16)(unsafe.Add(b, uint32(eP))))
	if oL == 0 {
		eO = eO + 1
		eP = eP - -64
		goto dc
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = aB
	eQ = aB
	goto T
dd:
	eR = eS
	cp = cp + 1
	goto da
db:
	eS = eR
	cq = B
de:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bi < cq {
		goto dd
	}
	oM = *(*int32)(unsafe.Add(b, uint32(ab+cp<<2)))
	eT = oM + cq<<6 + aA<<1
	eU = eS
	eV = aA
df:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eV <= eQ) {
		eS = eU
		cq = cq + 1
		goto de
	}
	oN = int32(*(*uint16)(unsafe.Add(b, uint32(eT))))
	eT = eT + 2
	eU = eU + base.B2i32(oN != 0)
	eV = eV + 1
	goto df
dg:
	K = K + 1
	goto bK
U:
	if bk <= D {
		goto V
	}
	aD = bk
dh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aD < D {
		goto V
	}
	cs = bj
di:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cs <= ad {
		goto dj
	}
	aD = aD - 1
	goto dh
I:
	D = eW
	goto U
cP:
	oO = *(*int32)(unsafe.Add(b, uint32(ae+aC<<2)))
	eX = n
	eY = oO + cr<<6 + n<<1
dk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eX <= C) {
		cr = cr + 1
		goto cO
	}
	oP = int32(*(*uint16)(unsafe.Add(b, uint32(eY))))
	if oP == 0 {
		eX = eX + 1
		eY = eY + 2
		goto dk
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = aC
	D = aC
	goto U
W:
	if ad <= bj {
		goto X
	}
	aE = bj
dl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad < aE {
		goto X
	}
	ct = D
dm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ct <= af {
		goto dn
	}
	aE = aE + 1
	goto dl
V:
	af = bk
	goto W
dj:
	oQ = *(*int32)(unsafe.Add(b, uint32(ae+aD<<2)))
	eZ = n
	e0 = oQ + cs<<6 + n<<1
do:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eZ <= C) {
		cs = cs + 1
		goto di
	}
	oR = int32(*(*uint16)(unsafe.Add(b, uint32(e0))))
	if oR == 0 {
		eZ = eZ + 1
		e0 = e0 + 2
		goto do
	}
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = aD
	af = aD
	goto W
Y:
	if ad <= E {
		goto Z
	}
	aF = ad
dp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aF < E {
		goto Z
	}
	cu = D
dq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cu <= af {
		goto dr
	}
	aF = aF - 1
	goto dp
X:
	E = bj
	goto Y
dn:
	oS = *(*int32)(unsafe.Add(b, uint32(ae+ct<<2)))
	e1 = n
	e2 = oS + aE<<6 + n<<1
ds:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e1 <= C) {
		ct = ct + 1
		goto dm
	}
	oT = int32(*(*uint16)(unsafe.Add(b, uint32(e2))))
	if oT == 0 {
		e1 = e1 + 1
		e2 = e2 + 2
		goto ds
	}
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = aE
	E = aE
	goto Y
aa:
	if C <= n {
		goto ab
	}
	aG = n
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C < aG {
		goto ab
	}
	cv = D
du:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cv <= af {
		goto dv
	}
	aG = aG + 1
	goto dt
Z:
	bl = ad
	goto aa
dr:
	oU = *(*int32)(unsafe.Add(b, uint32(ae+cu<<2)))
	e3 = n
	e4 = oU + aF<<6 + n<<1
dw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e3 <= C) {
		cu = cu + 1
		goto dq
	}
	oV = int32(*(*uint16)(unsafe.Add(b, uint32(e4))))
	if oV == 0 {
		e3 = e3 + 1
		e4 = e4 + 2
		goto dw
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = aF
	bl = aF
	goto aa
ac:
	if C <= aH {
		goto ad
	}
	aI = C
dx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aI < aH {
		goto ad
	}
	cw = D
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cw <= af {
		goto dz
	}
	aI = aI - 1
	goto dx
ab:
	aH = n
	goto ac
dv:
	oW = *(*int32)(unsafe.Add(b, uint32(ae+cv<<2)))
	e5 = E
	e6 = oW + E<<6 + aG<<1
dA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e5 <= bl) {
		cv = cv + 1
		goto du
	}
	oX = int32(*(*uint16)(unsafe.Add(b, uint32(e6))))
	if oX == 0 {
		e5 = e5 + 1
		e6 = e6 - -64
		goto dA
	}
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = aG
	aH = aG
	goto ac
ae:
	i9 = (bl - E) * 12
	ja = (af - D) << 4
	jb = (e9 - aH) << 3
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = i9*i9 + ja*ja + jb*jb
	fa = 0
	cx = D
dB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cx <= af {
		goto dC
	}
	*(*int32)(unsafe.Add(b, uint32(h)+28)) = fa
	goto dg
ad:
	e9 = C
	goto ae
dz:
	oY = *(*int32)(unsafe.Add(b, uint32(ae+cw<<2)))
	e7 = E
	e8 = oY + E<<6 + aI<<1
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e7 <= bl) {
		cw = cw + 1
		goto dy
	}
	oZ = int32(*(*uint16)(unsafe.Add(b, uint32(e8))))
	if oZ == 0 {
		e7 = e7 + 1
		e8 = e8 - -64
		goto dD
	}
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = aI
	e9 = aI
	goto ae
dE:
	fa = fb
	cx = cx + 1
	goto dB
dC:
	fb = fa
	cy = E
dF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bl < cy {
		goto dE
	}
	o0 = *(*int32)(unsafe.Add(b, uint32(ae+cx<<2)))
	fc = o0 + cy<<6 + aH<<1
	fd = fb
	fe = aH
dG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(fe <= e9) {
		fb = fd
		cy = cy + 1
		goto dF
	}
	o1 = int32(*(*uint16)(unsafe.Add(b, uint32(fc))))
	fc = fc + 2
	fd = fd + base.B2i32(o1 != 0)
	fe = fe + 1
	goto dG
bA:
	o2 = *(*int32)(unsafe.Add(b, uint32(bm+cz)))
	base.MemoryFill(m, o2, int32(0), int32(4096))
	cz = cz + 4
	goto bz
t:
	if 0 <= U {
		goto dH
	}
dI:
	lj = 1
	if l3 != 0 {
		a4 = lj
		v = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn7934(m, l0)
	b = m.M
	a = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	a4 = lj
	v = f
	goto c
bB:
	cA = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if cA == 0 {
		al = f
		goto e
	}
	jc = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	jd = 0
	if jd < jc {
		goto dJ
	}
	je = jd
dK:
	ff = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	jf = ff - 1
	cB = 0
dL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cB == je {
		goto t
	}
	jg = cB << 2
	o3 = *(*int32)(unsafe.Add(b, uint32(c)))
	jh = *(*int32)(unsafe.Add(b, uint32(jg+o3)))
	o4 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	ji = *(*int32)(unsafe.Add(b, uint32(o4+jg)))
	o5 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if o5 != 0 {
		goto dM
	}
	o7 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	jj = jh
	jk = ji
	fg = 1
	fh = 3
	jl = o7
dN:
	F = 0
	p = jl
	cC = jj
	fi = ff
	fj = jk
	fk = F
	fl = F
	fm = F
	cD = F
	fn = F
	cE = F
	fo = F
	fp = F
	cF = F
dO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < fi {
		goto dP
	}
	*(*uint16)(unsafe.Add(b, uint32(p)+4)) = uint16(cD)
	*(*uint16)(unsafe.Add(b, uint32(p)+2)) = uint16(cF)
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(cE)
	cB = cB + 1
	goto dL
dJ:
	je = jc
	goto dK
dM:
	o6 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	jj = jh + jf
	jk = ji + jf*12
	fg = -1
	fh = -3
	jl = o6 + ff*6 + 6
	goto dN
dP:
	jm = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	jn = 0
	cG = *(*int32)(unsafe.Add(b, uint32(fj)))
	if base.B2i32(jm < jn)|base.B2i32(jm != cG) == jn {
		goto dQ
	}
	jo = 255
	cH = p + fh<<1
	o9 = int32(*(*int16)(unsafe.Add(b, uint32(cH))))
	pa = *(*int32)(unsafe.Add(b, uint32(cA+(fn+o9+8)>>4<<2)))
	jp = pa + int32(uint32(cG)>>16)&jo
	jq = 0
	if jq < jp {
		goto dR
	}
	fq = jq
dS:
	if 255 <= fq {
		goto dT
	}
	fr = fq
dU:
	fs = int32(uint32(fr) >> 3)
	ft = 2
	pb = *(*int32)(unsafe.Add(b, uint32(bm+fs<<(uint(ft)%32))))
	jr = 255
	pc = int32(*(*int16)(unsafe.Add(b, uint32(cH+ft))))
	js = 8
	pd = *(*int32)(unsafe.Add(b, uint32(cA+(fo+pc+js)>>4<<(uint(ft)%32))))
	jt = pd + int32(uint32(cG)>>(uint(js)%32))&jr
	ju = 0
	if ju < jt {
		goto dV
	}
	fu = ju
dW:
	if 255 <= fu {
		goto dX
	}
	fv = fu
dY:
	jv = 2
	fw = int32(uint32(fv) >> (uint(jv) % 32))
	jw = 255
	jx = 4
	pe = int32(*(*int16)(unsafe.Add(b, uint32(cH+jx))))
	pf = *(*int32)(unsafe.Add(b, uint32(cA+(fl+pe+8)>>(uint(jx)%32)<<(uint(jv)%32))))
	jy = pf + cG&jw
	jz = 0
	if jz < jy {
		goto dZ
	}
	fx = jz
d0:
	if 255 <= fx {
		goto d1
	}
	fy = fx
d2:
	fz = int32(uint32(fy) >> 3)
	jA = pb + fw<<6 + fz<<1
	jB = int32(*(*uint16)(unsafe.Add(b, uint32(jA))))
	if jB != 0 {
		goto d3
	}
	jC = 0
	pg = m.G0
	q = pg - 1408
	m.G0 = q
	jD = 3
	jE = fz << (uint(jD) % 32)
	fA = -32
	jF = 4
	aJ = jE&fA | jF
	jG = 28
	bn = jE | jG
	fB = 1
	jH = 2
	jI = fw << (uint(jH) % 32)
	aK = jI&fA | jH
	bo = jI | 30
	jJ = fs << (uint(jD) % 32)
	aL = jJ&fA | jF
	bp = jJ | jG
	ph = *(*int32)(unsafe.Add(b, uint32(f)))
	jK = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if jC < jK {
		goto d4
	}
	fC = jC
d5:
	jL = c + 2064
	bq = jL
	fD = fC
	cI = 2147483647
	fE = q + 384
d6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if fD != 0 {
		goto d7
	}
	j1 = 0
	cJ = j1
	fJ = q + 384
	aP = j1
d8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cJ == fC {
		goto d9
	}
	pi = *(*int32)(unsafe.Add(b, uint32(fJ)))
	if pi <= cI {
		goto ea
	}
	j2 = aP
eb:
	cJ = cJ + 1
	fJ = fJ + 4
	aP = j2
	goto d8
af:
	p = kj
	cC = cC + fg
	fi = fi - 1
	fj = fj + fg<<2
	fk = ki
	fl = kk
	fm = kl
	cD = km
	fn = kn
	cE = ko
	fo = kp
	fp = kq
	cF = kr
	goto dO
dQ:
	o8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*uint8)(unsafe.Add(b, uint32(cC))) = uint8(o8)
	*(*int64)(unsafe.Add(b, uint32(p))) = 0
	ki = fk
	kj = p + fh<<1
	kk = fl
	kl = fm
	km = cD
	kn = fn
	ko = cE
	kp = fo
	kq = fp
	kr = cF
	goto af
dR:
	fq = jp
	goto dS
dT:
	fr = jo
	goto dU
dV:
	fu = jt
	goto dW
dX:
	fv = jr
	goto dY
dZ:
	fx = jy
	goto d0
d1:
	fy = jw
	goto d2
d3:
	kg = jB
ec:
	kh = kg&65535 - 1
	*(*uint8)(unsafe.Add(b, uint32(cC))) = uint8(kh)
	gg = kh << 2
	pr = *(*int32)(unsafe.Add(b, uint32(c+16+gg)))
	ps = *(*int32)(unsafe.Add(b, uint32(gg+(c+1040))))
	pt = *(*int32)(unsafe.Add(b, uint32(gg+(c+2064))))
	cQ = fy - pt
	gh = 3
	pu = cQ*gh + cD
	*(*uint16)(unsafe.Add(b, uint32(p)+4)) = uint16(pu)
	cR = fv - ps
	pv = cR*gh + cF
	*(*uint16)(unsafe.Add(b, uint32(p)+2)) = uint16(pv)
	cS = fr - pr
	pw = cS*gh + cE
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(pw)
	gi = 7
	gj = 5
	ki = cQ
	kj = cH
	kk = cQ * gi
	kl = cS
	km = cQ*gj + fk
	kn = cS * gi
	ko = cS*gj + fm
	kp = cR * gi
	kq = cR
	kr = cR*gj + fp
	goto af
ed:
	pq = int32(*(*uint16)(unsafe.Add(b, uint32(jA))))
	kg = pq
	goto ec
d4:
	fC = jK
	goto d5
d9:
	fK = 127
	fL = q + 384
ee:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if fK < 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(b, uint32(fL))) = 2147483647
	fK = fK - 1
	fL = fL + 4
	goto ee
d7:
	aM = *(*int32)(unsafe.Add(b, uint32(bq-2048)))
	if aM < aL {
		goto eg
	}
	if bp < aM {
		goto eh
	}
	if (aL+bp)>>(uint(fB)%32) < aM {
		goto ei
	}
	jO = bp
ej:
	fF = jO
	br = 0
ag:
	jP = (aM - fF) << 1
	aN = *(*int32)(unsafe.Add(b, uint32(bq-1024)))
	if aN < aK {
		goto ek
	}
	if bo < aN {
		goto el
	}
	if (aK+bo)>>(uint(fB)%32) < aN {
		goto em
	}
	jS = bo
en:
	bs = br
	fG = jS
ah:
	jT = (aN - fG) * 3
	aO = *(*int32)(unsafe.Add(b, uint32(bq)))
	if aO < aJ {
		goto eo
	}
	if bn < aO {
		goto ep
	}
	if (aJ+bn)>>(uint(fB)%32) < aO {
		goto eq
	}
	jW = bn
er:
	fH = bs
	fI = jW
ai:
	*(*int32)(unsafe.Add(b, uint32(fE))) = fH
	jX = aO - fI
	jY = jT*jT + jP*jP + jX*jX
	if jY < cI {
		goto es
	}
	jZ = cI
et:
	j0 = 4
	bq = bq + j0
	fD = fD - 1
	cI = jZ
	fE = fE + j0
	goto d6
eg:
	jM = (aM - aL) << 1
	fF = bp
	br = jM * jM
	goto ag
eh:
	jN = (aM - bp) << 1
	fF = aL
	br = jN * jN
	goto ag
ei:
	jO = aL
	goto ej
ek:
	jQ = (aN - aK) * 3
	bs = br + jQ*jQ
	fG = bo
	goto ah
el:
	jR = (aN - bo) * 3
	bs = br + jR*jR
	fG = aK
	goto ah
em:
	jS = aK
	goto en
eo:
	jU = aO - aJ
	fH = bs + jU*jU
	fI = bn
	goto ai
ep:
	jV = aO - bn
	fH = bs + jV*jV
	fI = aJ
	goto ai
eq:
	jW = aJ
	goto er
es:
	jZ = jY
	goto et
ea:
	*(*uint8)(unsafe.Add(b, uint32(q+128+aP))) = uint8(cJ)
	j2 = aP + 1
	goto eb
ef:
	j3 = 0
	if j3 < aP {
		goto eu
	}
	j4 = j3
ev:
	cK = 0
ew:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j4 != cK {
		goto ex
	}
	ke = q
	cN = 0
ey:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cN != 4 {
		goto ez
	}
	m.G0 = q + 1408
	goto ed
eu:
	j4 = aP
	goto ev
ex:
	j5 = 3
	j6 = int32(*(*uint8)(unsafe.Add(b, uint32(q+128+cK))))
	fM = j6 << 2
	pj = *(*int32)(unsafe.Add(b, uint32(c+1040+fM)))
	j7 = aK - pj
	j8 = j7 * j5
	pk = *(*int32)(unsafe.Add(b, uint32(fM+(c+16))))
	j9 = aL - pk
	ka = j9 << 1
	pl = *(*int32)(unsafe.Add(b, uint32(fM+jL)))
	fN = aJ - pl
	fO = q + 384
	fP = q
	fR = j8*j8 + ka*ka + fN*fN
	fT = j5
	fV = j9<<6 + 256
	kb = fO
	kc = fP
	fQ = fR
	fS = fT
	fU = fV
eA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= fS) {
		cK = cK + 1
		goto ew
	}
	fX = kb
	fZ = 7
	f1 = kc
	f3 = fQ
	f5 = j7*72 + 144
	fW = fX
	fY = fZ
	f0 = f1
	f2 = f3
	f4 = f5
eB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= fY) {
		fO = fW
		fP = f0
		fR = fQ + fU
		fT = fS - 1
		fV = fU + 512
		kb = fO
		kc = fP
		fQ = fR
		fS = fT
		fU = fV
		goto eA
	}
	f6 = f2
	f7 = fW
	f9 = fN<<4 - -64
	ga = f0
	gc = 3
	cL = f6
	bt = f7
	f8 = f9
	cM = ga
	gb = gc
eC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= gb) {
		fX = bt
		fZ = fY - 1
		f1 = cM
		f3 = f2 + f4
		f5 = f4 + 288
		fW = fX
		fY = fZ
		f0 = f1
		f2 = f3
		f4 = f5
		goto eB
	}
	pm = *(*int32)(unsafe.Add(b, uint32(bt)))
	if cL < pm {
		goto eD
	}
eE:
	kd = 1
	f6 = cL + f8
	f7 = bt + 4
	f9 = f8 + 128
	ga = cM + kd
	gc = gb - kd
	cL = f6
	bt = f7
	f8 = f9
	cM = ga
	gb = gc
	goto eC
eD:
	*(*uint8)(unsafe.Add(b, uint32(cM))) = uint8(j6)
	*(*int32)(unsafe.Add(b, uint32(bt))) = cL
	goto eE
ez:
	gd = ke
	ge = 0
	gf = fw<<6&-512 + fz<<1&-8
eF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ge == 8 {
		ke = gd
		cN = cN + 1
		goto ey
	}
	pn = *(*int32)(unsafe.Add(b, uint32(ph+fs&1073741820<<2+cN<<2)))
	cO = 0
	cP = gd
eG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cO == 8 {
		gd = cP
		ge = ge + 1
		gf = gf - -64
		goto eF
	}
	po = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	kf = 1
	pp = po + kf
	*(*uint16)(unsafe.Add(b, uint32(cO+(pn+gf)))) = uint16(pp)
	cO = cO + 2
	cP = cP + kf
	goto eG
bC:
	ku = ks
	goto bD
bG:
	kw = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26])))
	kx = 0
	cU = *(*int32)(unsafe.Add(b, uint32(gm)))
	if base.B2i32(kw < kx)|base.B2i32(kw != cU) == kx {
		goto eH
	}
	ky = 31
	gn = int32(uint32(cU)>>19) & ky
	pD = *(*int32)(unsafe.Add(b, uint32(bm+gn<<2)))
	gp = int32(uint32(cU)>>10) & 63
	gq = int32(uint32(cU)>>3) & ky
	kz = pD + gp<<6 + gq<<1
	kA = int32(*(*uint16)(unsafe.Add(b, uint32(kz))))
	if kA != 0 {
		goto eI
	}
	kB = 0
	pE = m.G0
	r = pE - 1408
	m.G0 = r
	kC = 3
	kD = gq << (uint(kC) % 32)
	gr = -32
	kE = 4
	aQ = kD&gr | kE
	kF = 28
	bu = kD | kF
	gs = 1
	kG = 2
	kH = gp << (uint(kG) % 32)
	aR = kH&gr | kG
	bv = kH | 30
	kI = gn << (uint(kC) % 32)
	aS = kI&gr | kE
	bw = kI | kF
	pF = *(*int32)(unsafe.Add(b, uint32(f)))
	kJ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if kB < kJ {
		goto eJ
	}
	gt = kB
eK:
	kK = c + 2064
	bx = kK
	gu = gt
	cV = 2147483647
	gv = r + 384
eL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if gu != 0 {
		goto eM
	}
	k0 = 0
	cW = k0
	gA = r + 384
	aW = k0
eN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cW == gt {
		goto eO
	}
	pG = *(*int32)(unsafe.Add(b, uint32(gA)))
	if pG <= cV {
		goto eP
	}
	k1 = aW
eQ:
	cW = cW + 1
	gA = gA + 4
	aW = k1
	goto eN
aj:
	*(*uint8)(unsafe.Add(b, uint32(gl))) = uint8(lg)
	lh = 1
	gk = gk - lh
	gl = gl + lh
	gm = gm + 4
	goto bF
eH:
	pC = *(*int32)(unsafe.Add(b, uint32(c)+12))
	lg = pC
	goto aj
eI:
	lf = kA
eR:
	lg = lf - 1
	goto aj
eS:
	pO = int32(*(*uint8)(unsafe.Add(b, uint32(kz))))
	lf = pO
	goto eR
eJ:
	gt = kJ
	goto eK
eO:
	gB = 127
	gC = r + 384
eT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if gB < 0 {
		goto eU
	}
	*(*int32)(unsafe.Add(b, uint32(gC))) = 2147483647
	gB = gB - 1
	gC = gC + 4
	goto eT
eM:
	aT = *(*int32)(unsafe.Add(b, uint32(bx-2048)))
	if aT < aS {
		goto eV
	}
	if bw < aT {
		goto eW
	}
	if (aS+bw)>>(uint(gs)%32) < aT {
		goto eX
	}
	kN = bw
eY:
	gw = kN
	by = 0
ak:
	kO = (aT - gw) << 1
	aU = *(*int32)(unsafe.Add(b, uint32(bx-1024)))
	if aU < aR {
		goto eZ
	}
	if bv < aU {
		goto e0
	}
	if (aR+bv)>>(uint(gs)%32) < aU {
		goto e1
	}
	kR = bv
e2:
	bz = by
	gx = kR
al:
	kS = (aU - gx) * 3
	aV = *(*int32)(unsafe.Add(b, uint32(bx)))
	if aV < aQ {
		goto e3
	}
	if bu < aV {
		goto e4
	}
	if (aQ+bu)>>(uint(gs)%32) < aV {
		goto e5
	}
	kV = bu
e6:
	gy = bz
	gz = kV
am:
	*(*int32)(unsafe.Add(b, uint32(gv))) = gy
	kW = aV - gz
	kX = kS*kS + kO*kO + kW*kW
	if kX < cV {
		goto e7
	}
	kY = cV
e8:
	kZ = 4
	bx = bx + kZ
	gu = gu - 1
	cV = kY
	gv = gv + kZ
	goto eL
eV:
	kL = (aT - aS) << 1
	gw = bw
	by = kL * kL
	goto ak
eW:
	kM = (aT - bw) << 1
	gw = aS
	by = kM * kM
	goto ak
eX:
	kN = aS
	goto eY
eZ:
	kP = (aU - aR) * 3
	bz = by + kP*kP
	gx = bv
	goto al
e0:
	kQ = (aU - bv) * 3
	bz = by + kQ*kQ
	gx = aR
	goto al
e1:
	kR = aR
	goto e2
e3:
	kT = aV - aQ
	gy = bz + kT*kT
	gz = bu
	goto am
e4:
	kU = aV - bu
	gy = bz + kU*kU
	gz = aQ
	goto am
e5:
	kV = aQ
	goto e6
e7:
	kY = kX
	goto e8
eP:
	*(*uint8)(unsafe.Add(b, uint32(r+128+aW))) = uint8(cW)
	k1 = aW + 1
	goto eQ
eU:
	k2 = 0
	if k2 < aW {
		goto e9
	}
	k3 = k2
fa:
	cX = 0
fb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k3 != cX {
		goto fc
	}
	ld = r
	c0 = 0
fd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c0 != 4 {
		goto fe
	}
	m.G0 = r + 1408
	goto eS
e9:
	k3 = aW
	goto fa
fc:
	k4 = 3
	k5 = int32(*(*uint8)(unsafe.Add(b, uint32(r+128+cX))))
	gD = k5 << 2
	pH = *(*int32)(unsafe.Add(b, uint32(c+1040+gD)))
	k6 = aR - pH
	k7 = k6 * k4
	pI = *(*int32)(unsafe.Add(b, uint32(gD+(c+16))))
	k8 = aS - pI
	k9 = k8 << 1
	pJ = *(*int32)(unsafe.Add(b, uint32(gD+kK)))
	gE = aQ - pJ
	gF = r + 384
	gG = r
	gI = k7*k7 + k9*k9 + gE*gE
	gK = k4
	gM = k8<<6 + 256
	la = gF
	lb = gG
	gH = gI
	gJ = gK
	gL = gM
ff:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= gJ) {
		cX = cX + 1
		goto fb
	}
	gO = la
	gQ = 7
	gS = lb
	gU = gH
	gW = k6*72 + 144
	gN = gO
	gP = gQ
	gR = gS
	gT = gU
	gV = gW
fg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= gP) {
		gF = gN
		gG = gR
		gI = gH + gL
		gK = gJ - 1
		gM = gL + 512
		la = gF
		lb = gG
		gH = gI
		gJ = gK
		gL = gM
		goto ff
	}
	gX = gT
	gY = gN
	g0 = gE<<4 - -64
	g1 = gR
	g3 = 3
	cY = gX
	bA = gY
	gZ = g0
	cZ = g1
	g2 = g3
fh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= g2) {
		gO = bA
		gQ = gP - 1
		gS = cZ
		gU = gT + gV
		gW = gV + 288
		gN = gO
		gP = gQ
		gR = gS
		gT = gU
		gV = gW
		goto fg
	}
	pK = *(*int32)(unsafe.Add(b, uint32(bA)))
	if cY < pK {
		goto fi
	}
fj:
	lc = 1
	gX = cY + gZ
	gY = bA + 4
	g0 = gZ + 128
	g1 = cZ + lc
	g3 = g2 - lc
	cY = gX
	bA = gY
	gZ = g0
	cZ = g1
	g2 = g3
	goto fh
fi:
	*(*uint8)(unsafe.Add(b, uint32(cZ))) = uint8(k5)
	*(*int32)(unsafe.Add(b, uint32(bA))) = cY
	goto fj
fe:
	g4 = ld
	g5 = 0
	g6 = gp<<6&-512 + gq<<1&-8
fk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g5 == 8 {
		ld = g4
		c0 = c0 + 1
		goto fd
	}
	pL = *(*int32)(unsafe.Add(b, uint32(pF+gn&1073741820<<2+c0<<2)))
	c1 = 0
	c2 = g4
fl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c1 == 8 {
		g4 = c2
		g5 = g5 + 1
		g6 = g6 - -64
		goto fk
	}
	pM = int32(*(*uint8)(unsafe.Add(b, uint32(c2))))
	le = 1
	pN = pM + le
	*(*uint16)(unsafe.Add(b, uint32(c1+(pL+g6)))) = uint16(pN)
	c1 = c1 + 2
	c2 = c2 + le
	goto fl
dH:
	li = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[26]))) = li
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = li + 1
	goto dI
aA:
	g7 = lk
	goto aB
b:
	m.G0 = o + 1072
	if i == 0 {
		goto f
	}
	if U < 0 {
		goto an
	}
	dA = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[26])))
	m2 = 0
	a3 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if base.B2i32(dA < m2)|base.B2i32(a3 <= dA) == m2 {
		goto fm
	}
	if a3 <= 255 {
		goto fn
	}
fo:
	m.StepsLeft = a - 1
	Fn7713(m, i)
	b = m.M
	a = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	goto f
aC:
	*(*int32)(unsafe.Add(b, uint32(o))) = 256
	m.StepsLeft = a - 1
	Fn7708(m, 8745201, o)
	b = m.M
	a = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	i = J
	goto b
aD:
	c3 = 3
	goto aE
aG:
	p4 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	p5 = *(*int32)(unsafe.Add(b, uint32(p4+c4<<2)))
	g8 = 0
	g9 = p5
	ag = ll
fp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p6 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(g8 < p6) {
		ll = ag
		c4 = c4 + 1
		goto aF
	}
	L = *(*int32)(unsafe.Add(b, uint32(g9)))
	p7 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[25])))
	if p7 != 0 {
		goto fq
	}
	p8 = *(*int32)(unsafe.Add(b, uint32(l0+6200+L<<2)))
	lm = p8
fr:
	*(*uint8)(unsafe.Add(b, uint32(ag))) = uint8(lm)
	p9 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[25])))
	if p9 != 0 {
		goto fs
	}
	qa = *(*int32)(unsafe.Add(b, uint32(l0+16+L<<2)))
	ln = qa
ft:
	*(*uint8)(unsafe.Add(b, uint32(ag+1))) = uint8(ln)
	qb = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[25])))
	if qb != 0 {
		goto fu
	}
	qc = *(*int32)(unsafe.Add(b, uint32(l0+2064+L<<2)))
	lo = qc
fv:
	*(*uint8)(unsafe.Add(b, uint32(ag+2))) = uint8(lo)
	qd = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[25])))
	if qd != 0 {
		goto fw
	}
	qe = *(*int32)(unsafe.Add(b, uint32(l0+1040+L<<2)))
	lp = qe
fx:
	*(*uint8)(unsafe.Add(b, uint32(ag+3))) = uint8(lp)
	lq = 4
	g8 = g8 + 1
	g9 = g9 + lq
	ag = ag + lq
	goto fp
fq:
	lm = int32(uint32(L)>>24) & 127
	goto fr
fs:
	ln = int32(uint32(L) >> 16)
	goto ft
fu:
	lo = L
	goto fv
fw:
	lp = int32(uint32(L) >> 8)
	goto fx
ao:
	m.StepsLeft = a - 1
	Fn4930(m, bB)
	b = m.M
	a = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	if e == 0 {
		i = hZ
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	i = hZ
	goto b
n:
	hZ = 0
	goto ao
aI:
	c6 = he + e
	c7 = base.I32_div_u_s(hb, j)
	*(*int32)(unsafe.Add(b, uint32(c6+1048))) = c7
	*(*int32)(unsafe.Add(b, uint32(c6+1052))) = c7
	*(*int32)(unsafe.Add(b, uint32(c6+1044))) = c7
	*(*int32)(unsafe.Add(b, uint32(c6+1040))) = c7
	ls = hd + e
	*(*int32)(unsafe.Add(b, uint32(ls)+uint32(_consts[33]))) = 0
	*(*int32)(unsafe.Add(b, uint32(ls)+uint32(_consts[34]))) = qi
	hb = hb + 4096
	hc = hc - 1
	hd = hd + 4
	he = he + 20
	goto aH
aK:
	*(*int32)(unsafe.Add(b, uint32(hg))) = (262144 - c8*hh) & 523264
	hg = hg + 4
	c8 = c8 + 1
	hh = hh + 256
	goto aJ
aL:
	lv = 1948
	goto aM
aN:
	lw = 1
	goto aO
aP:
	ly = c9
	goto aQ
aR:
	qp = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+1)))
	dc = 4
	dd = qp << (uint(dc) % 32)
	qq = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+3)))
	de = qq << (uint(dc) % 32)
	qr = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+2)))
	df = qr << (uint(dc) % 32)
	qs = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	dg = qs << (uint(dc) % 32)
	nm = float64(2.147483647e+09)
	hm = 0
	ai = hm
	bC = lr
	aX = e + 1052
	hn = hm
	bD = hm
	h8 = nm
	h9 = nm
fy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ho = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if bD < ho {
		goto fz
	}
	lO = hn << 2
	lP = e + 7184 + lO
	qx = *(*int32)(unsafe.Add(b, uint32(lP)))
	*(*int32)(unsafe.Add(b, uint32(lP))) = qx - -64
	lQ = lO + lr
	qy = *(*int32)(unsafe.Add(b, uint32(lQ)))
	*(*int32)(unsafe.Add(b, uint32(lQ))) = qy - 65536
	O = G + ai*20
	lR = *(*int32)(unsafe.Add(b, uint32(O)))
	di = -1024
	qz = base.I32_div_s((lR-dg)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O))) = qz + lR
	lS = *(*int32)(unsafe.Add(b, uint32(O)+4))
	qA = base.I32_div_s((lS-df)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O)+4)) = qA + lS
	lT = *(*int32)(unsafe.Add(b, uint32(O)+8))
	qB = base.I32_div_s((lT-de)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O)+8)) = qB + lT
	lU = *(*int32)(unsafe.Add(b, uint32(O)+12))
	qC = base.I32_div_s((lU-dd)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O)+12)) = qC + lU
	if da == 0 {
		goto ap
	}
	lV = ai + da
	if lV < ho {
		goto fA
	}
	hq = ho
fB:
	lW = ai - da
	if lW < 0 {
		goto fC
	}
	hr = lW
fD:
	lX = ai
	lY = hf
	lZ = ai + 1
fE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dj = lX - 1
	l4 = lY
	aY = lZ
fF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(dj <= hr)&base.B2i32(hq <= aY) != 0 {
		goto ap
	}
	hs = l4 + 4
	P = *(*int32)(unsafe.Add(b, uint32(hs)))
	if aY < hq {
		goto fG
	}
	ht = aY
fH:
	if dj <= hr {
		l4 = hs
		aY = ht
		goto fF
	}
	R = G + dj*20
	l9 = *(*int32)(unsafe.Add(b, uint32(R)))
	dl = -262144
	qH = base.I32_div_s((l9-dg)*P, dl)
	*(*int32)(unsafe.Add(b, uint32(R))) = qH + l9
	ma = *(*int32)(unsafe.Add(b, uint32(R)+4))
	qI = base.I32_div_s((ma-df)*P, dl)
	*(*int32)(unsafe.Add(b, uint32(R)+4)) = qI + ma
	mb = *(*int32)(unsafe.Add(b, uint32(R)+8))
	qJ = base.I32_div_s((mb-de)*P, dl)
	*(*int32)(unsafe.Add(b, uint32(R)+8)) = qJ + mb
	mc = *(*int32)(unsafe.Add(b, uint32(R)+12))
	qK = base.I32_div_s(P*(mc-dd), dl)
	*(*int32)(unsafe.Add(b, uint32(R)+12)) = qK + mc
	lX = dj
	lY = hs
	lZ = ht
	goto fE
fz:
	qt = *(*int32)(unsafe.Add(b, uint32(aX-4)))
	qu = *(*int32)(unsafe.Add(b, uint32(aX-8)))
	qv = *(*int32)(unsafe.Add(b, uint32(aX-12)))
	qw = *(*int32)(unsafe.Add(b, uint32(aX)))
	lz = bC + 1024
	hp = *(*int32)(unsafe.Add(b, uint32(lz)))
	*(*int32)(unsafe.Add(b, uint32(lz))) = hp - hp>>10
	lA = *(*int32)(unsafe.Add(b, uint32(bC)))
	*(*int32)(unsafe.Add(b, uint32(bC))) = lA + hp&-1024
	lB = qu - df
	dh = 31
	lC = lB >> (uint(dh) % 32)
	lD = qv - dg
	lE = lD >> (uint(dh) % 32)
	lF = qt - de
	lG = lF >> (uint(dh) % 32)
	lH = qw - dd
	lI = lH >> (uint(dh) % 32)
	lJ = lB ^ lC - lC + (lD ^ lE - lE) + (lF ^ lG - lG) + (lH ^ lI - lI)
	nn = base.F64_convert_i32_u(lJ)
	lK = base.F64_gt(h8, nn)
	if lK != 0 {
		goto fI
	}
	no = h8
fJ:
	np = base.F64_convert_i32_s(lJ - lA>>12)
	lL = base.F64_gt(h9, np)
	if lL != 0 {
		goto fK
	}
	nq = h9
fL:
	if lK != 0 {
		goto fM
	}
	lM = hn
fN:
	if lL != 0 {
		goto fO
	}
	lN = ai
fP:
	ai = lN
	bC = bC + 4
	aX = aX + 20
	hn = lM
	bD = bD + 1
	h8 = no
	h9 = nq
	goto fy
fI:
	no = nn
	goto fJ
fK:
	nq = np
	goto fL
fM:
	lM = bD
	goto fN
fO:
	lN = bD
	goto fP
ap:
	bE = ah + hk
fQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(lt+ha) <= uint32(bE) {
		goto fR
	}
	hu = db + 1
	qM = base.I32_rem_s(hu, lw)
	if qM != 0 {
		ah = bE
		db = hu
		goto p
	}
	md = 0
	qN = base.I32_div_s(hl, int32(-30))
	me = qN + hl
	mf = me >> 6
	if 2 <= mf {
		goto fS
	}
	aZ = md
fT:
	mg = 0
	if mg < aZ {
		goto fU
	}
	mh = mg
fV:
	mi = aZ * aZ
	qO = *(*int32)(unsafe.Add(b, uint32(e)))
	qP = base.I32_div_s(N, qO)
	mj = N - qP
	bF = md
	hv = hf
fW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if mh == bF {
		ah = bE
		N = mj
		da = aZ
		hl = me
		db = hu
		goto p
	}
	qQ = base.I32_div_s((mi-bF*bF)<<8, mi)
	*(*int32)(unsafe.Add(b, uint32(hv))) = qQ * mj
	bF = bF + 1
	hv = hv + 4
	goto fW
fA:
	hq = lV
	goto fB
fC:
	hr = -1
	goto fD
fG:
	Q = G + aY*20
	l5 = *(*int32)(unsafe.Add(b, uint32(Q)))
	dk = -262144
	qD = base.I32_div_s((l5-dg)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q))) = qD + l5
	l6 = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	qE = base.I32_div_s((l6-df)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q)+4)) = qE + l6
	l7 = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	qF = base.I32_div_s((l7-de)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q)+8)) = qF + l7
	l8 = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	qG = base.I32_div_s((l8-dd)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q)+12)) = qG + l8
	ht = aY + 1
	goto fH
fR:
	qL = *(*int32)(unsafe.Add(b, uint32(e)+4))
	bE = bE - qL
	goto fQ
fS:
	aZ = mf
	goto fT
fU:
	mh = aZ
	goto fV
aS:
	mk = hx
	goto aT
aV:
	hz = e + 1052
	mq = o + 48
	hA = 0
	hB = hx
fX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hA < hB {
		goto fY
	}
	hE = e + 16
	hF = 0
	H = hF
	I = hF
	hG = hB
	do = hF
	hH = e + 1068
fZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H < hG {
		goto f0
	}
	mB = I << 2
	hK = 255
	*(*int32)(unsafe.Add(b, uint32(hE+mB))) = int32(uint32(do+hK) >> 1)
	if I <= hK {
		goto f1
	}
	mC = I
f2:
	hL = mC - I
	hM = mB + e + 20
f3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hL != 0 {
		goto f4
	}
	q5 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q6 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	a0 = Fn7711(m, q5, q6)
	b = m.M
	a = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	if a0 == 0 {
		goto n
	}
	q8 = *(*int32)(unsafe.Add(b, uint32(a0)+12))
	hN = q8
	ds = 0
	hO = j
f5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hO != 0 {
		goto f6
	}
	*(*int32)(unsafe.Add(b, uint32(a0)+12)) = hN
	bI = 0
f7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rd = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if rd <= bI {
		hZ = a0
		goto ao
	}
	mD = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	re = *(*int32)(unsafe.Add(b, uint32(a0)))
	rf = *(*int32)(unsafe.Add(b, uint32(re+bI<<2)))
	mE = mD
	bJ = 0
f8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bJ < mE {
		goto f9
	}
	bI = bI + 1
	goto f7
aX:
	ml = hy + dm
	mm = 255
	qS = *(*int32)(unsafe.Add(b, uint32(ml)))
	mn = (qS + 8) >> 4
	if mm <= mn {
		goto ga
	}
	mo = mn
gb:
	*(*int32)(unsafe.Add(b, uint32(ml))) = mo
	dm = dm + 4
	goto aW
ga:
	mo = mm
	goto gb
gc:
	rs = *(*int32)(unsafe.Add(b, uint32(e)+12))
	hz = hz + 20
	mq = dn
	hA = hA + 1
	hB = rs
	goto fX
fY:
	dn = mq
	hC = 3
	hD = hz
gd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hC < 0 {
		goto gc
	}
	qT = *(*int32)(unsafe.Add(b, uint32(hD)))
	*(*uint8)(unsafe.Add(b, uint32(dn))) = uint8(qT)
	mr = 1
	dn = dn + mr
	hC = hC - mr
	hD = hD - 4
	goto gd
f0:
	ms = H + 1
	s = G + H*20
	mt = *(*int32)(unsafe.Add(b, uint32(s)+8))
	hI = hH
	dp = H
	dq = ms
	S = mt
ge:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dq != hG {
		goto gf
	}
	if H != dp {
		goto gg
	}
gh:
	if I != S {
		goto gi
	}
	mz = I
	mA = do
gj:
	q4 = *(*int32)(unsafe.Add(b, uint32(e)+12))
	H = ms
	I = mz
	hG = q4
	do = mA
	hH = hH + 20
	goto fZ
gf:
	dr = *(*int32)(unsafe.Add(b, uint32(hI)))
	qU = base.B2i32(dr < S)
	if dr < S {
		goto gk
	}
	mu = S
gl:
	if dr < S {
		goto gm
	}
	mv = dp
gn:
	hI = hI + 20
	dp = mv
	dq = dq + 1
	S = mu
	goto ge
gk:
	mu = dr
	goto gl
gm:
	mv = dq
	goto gn
gg:
	t = G + dp*20
	qV = *(*int32)(unsafe.Add(b, uint32(t)))
	qW = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(t))) = qW
	qX = *(*int32)(unsafe.Add(b, uint32(t)+4))
	qY = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = qY
	qZ = *(*int32)(unsafe.Add(b, uint32(t)+8))
	*(*int32)(unsafe.Add(b, uint32(t)+8)) = mt
	q0 = *(*int32)(unsafe.Add(b, uint32(t)+12))
	q1 = *(*int32)(unsafe.Add(b, uint32(s)+12))
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = q1
	*(*int32)(unsafe.Add(b, uint32(s))) = qV
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = qX
	*(*int32)(unsafe.Add(b, uint32(s)+8)) = qZ
	*(*int32)(unsafe.Add(b, uint32(s)+12)) = q0
	q2 = *(*int32)(unsafe.Add(b, uint32(t)+16))
	q3 = *(*int32)(unsafe.Add(b, uint32(s)+16))
	*(*int32)(unsafe.Add(b, uint32(t)+16)) = q3
	*(*int32)(unsafe.Add(b, uint32(s)+16)) = q2
	goto gh
gi:
	mw = int32(uint32(H+do) >> 1)
	hJ = hE + I<<2
	mx = I
gp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(hJ))) = mw
	my = mx + 1
	if my < S {
		mw = H
		hJ = hJ + 4
		mx = my
		goto gp
	}
	mz = S
	mA = H
	goto gj
f1:
	mC = hK
	goto f2
f4:
	*(*int32)(unsafe.Add(b, uint32(hM))) = 255
	hL = hL - 1
	hM = hM + 4
	goto f3
f6:
	bH = ds + a0
	dt = o + 48 + ds
	q9 = int32(*(*uint8)(unsafe.Add(b, uint32(dt))))
	*(*int32)(unsafe.Add(b, uint32(bH+16))) = q9
	*(*int32)(unsafe.Add(b, uint32(bH+3088))) = 0
	hP = 1
	ra = int32(*(*uint8)(unsafe.Add(b, uint32(dt+hP))))
	*(*int32)(unsafe.Add(b, uint32(bH+1040))) = ra
	rb = int32(*(*uint8)(unsafe.Add(b, uint32(dt+2))))
	*(*int32)(unsafe.Add(b, uint32(bH+2064))) = rb
	rc = int32(*(*uint8)(unsafe.Add(b, uint32(dt+3))))
	*(*int32)(unsafe.Add(b, uint32(bH)+uint32(_consts[32]))) = rc
	hN = hN + hP
	ds = ds + 4
	hO = hO - hP
	goto f5
f9:
	hQ = 2
	du = bB + (bJ+mD*bI)<<(uint(hQ)%32)
	hR = int32(*(*uint8)(unsafe.Add(b, uint32(du+3))))
	mF = *(*int32)(unsafe.Add(b, uint32(hE+hR<<(uint(hQ)%32))))
	mG = 1
	mH = int32(*(*uint8)(unsafe.Add(b, uint32(du))))
	mI = int32(*(*uint8)(unsafe.Add(b, uint32(du+mG))))
	mJ = int32(*(*uint8)(unsafe.Add(b, uint32(du+hQ))))
	hS = *(*int32)(unsafe.Add(b, uint32(e)+12))
	aj = mF - mG
	dv = 1000
	dw = mF
	dx = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = dv
	a1 = dw
	bK = dx
gq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rg = base.B2i32(hS <= a1)
	if rg&base.B2i32(aj < 0) != 0 {
		goto gr
	}
	if hS <= a1 {
		u = T
		ak = a1
		a2 = bK
		goto l
	}
	bL = G + a1*20
	rh = *(*int32)(unsafe.Add(b, uint32(bL)+8))
	hT = rh - hR
	if T <= hT {
		goto gs
	}
	mK = a1 + 1
	ri = *(*int32)(unsafe.Add(b, uint32(bL)+4))
	mL = ri - mJ
	mM = 31
	mN = mL >> (uint(mM) % 32)
	mO = hT >> (uint(mM) % 32)
	hU = mL ^ mN - mN + (hT ^ mO - mO)
	if hU < T {
		goto gt
	}
	dy = hU
gu:
	if dy < T {
		goto gv
	}
	hV = dy
gw:
	if T <= hV {
		u = T
		ak = mK
		a2 = bK
		goto l
	}
	rl = *(*int32)(unsafe.Add(b, uint32(bL)+16))
	u = hV
	ak = mK
	a2 = rl
l:
	if aj < 0 {
		T = u
		a1 = ak
		bK = a2
		goto gq
	}
	bM = G + aj*20
	rm = *(*int32)(unsafe.Add(b, uint32(bM)+8))
	hW = hR - rm
	if u <= hW {
		aj = -1
		dv = u
		dw = ak
		dx = a2
		goto k
	}
	rn = *(*int32)(unsafe.Add(b, uint32(bM)+4))
	mT = rn - mJ
	mU = 31
	mV = mT >> (uint(mU) % 32)
	mW = hW >> (uint(mU) % 32)
	hX = mT ^ mV - mV + (hW ^ mW - mW)
	if hX < u {
		goto gx
	}
	dz = hX
gy:
	if dz < u {
		goto gz
	}
	hY = dz
gA:
	m1 = aj - 1
	if u <= hY {
		aj = m1
		dv = u
		dw = ak
		dx = a2
		goto k
	}
	rq = *(*int32)(unsafe.Add(b, uint32(bM)+16))
	aj = m1
	dv = hY
	dw = ak
	dx = rq
	goto k
gr:
	*(*uint8)(unsafe.Add(b, uint32(bJ+rf))) = uint8(bK)
	rr = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	mE = rr
	bJ = bJ + 1
	goto f8
gs:
	u = T
	ak = hS
	a2 = bK
	goto l
gt:
	rj = *(*int32)(unsafe.Add(b, uint32(bL)+12))
	mP = rj - mI
	mQ = mP >> 31
	dy = hU + (mP ^ mQ - mQ)
	goto gu
gv:
	rk = *(*int32)(unsafe.Add(b, uint32(bL)))
	mR = rk - mH
	mS = mR >> 31
	hV = dy + (mR ^ mS - mS)
	goto gw
gx:
	ro = *(*int32)(unsafe.Add(b, uint32(bM)+12))
	mX = ro - mI
	mY = mX >> 31
	dz = mX ^ mY - mY + hX
	goto gy
gz:
	rp = *(*int32)(unsafe.Add(b, uint32(bM)))
	mZ = rp - mH
	m0 = mZ >> 31
	hY = mZ ^ m0 - m0 + dz
	goto gA
an:
	if l3 != 0 {
		goto gB
	}
	m.StepsLeft = a - 1
	Fn7934(m, l0)
	b = m.M
	a = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	m8 = 0
	h2 = m8
	dD = m8
gC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rF = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if h2 < rF {
		goto gD
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[25]))) = 0
	rK = *(*int32)(unsafe.Add(b, uint32(i)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = rK
	rL = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[26]))) = rL
	bO = -1024
gE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO != 0 {
		goto gF
	}
	m.StepsLeft = a - 1
	Fn7713(m, i)
	b = m.M
	a = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto d
aq:
	dB = 0
gG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rx = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if rx <= dB {
		goto an
	}
	m6 = 0
	m7 = dB << 2
	dC = m6
	h1 = m6
gH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ry = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if dC < ry {
		goto gI
	}
	dB = dB + 1
	goto gG
fm:
	*(*int32)(unsafe.Add(b, uint32(i+dA<<2)+uint32(_consts[32]))) = 127
	m5 = dA
	goto aq
fn:
	bN = i + a3<<2
	h0 = 255
	*(*int32)(unsafe.Add(b, uint32(bN+1040))) = int32(uint32(U)>>8) & h0
	m3 = 16
	*(*int32)(unsafe.Add(b, uint32(bN+m3))) = int32(uint32(U)>>(uint(m3)%32)) & h0
	*(*int32)(unsafe.Add(b, uint32(bN+2064))) = U & h0
	*(*int32)(unsafe.Add(b, uint32(bN)+uint32(_consts[32]))) = 127
	m4 = 0
	*(*int32)(unsafe.Add(b, uint32(bN+3088))) = m4
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[26]))) = a3
	rv = *(*int32)(unsafe.Add(b, uint32(i)+12))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = rv + 1
	if m4 <= a3 {
		m5 = a3
		goto aq
	}
	goto fo
gI:
	rz = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	rA = *(*int32)(unsafe.Add(b, uint32(rz+m7)))
	rB = *(*int32)(unsafe.Add(b, uint32(rA+h1)))
	if U == rB {
		goto gJ
	}
gK:
	dC = dC + 1
	h1 = h1 + 4
	goto gH
gJ:
	rC = *(*int32)(unsafe.Add(b, uint32(i)))
	rD = *(*int32)(unsafe.Add(b, uint32(rC+m7)))
	*(*uint8)(unsafe.Add(b, uint32(rD+dC))) = uint8(m5)
	goto gK
gB:
	*(*int32)(unsafe.Add(b, uint32(l3))) = i
	goto d
gD:
	m9 = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if m9 != 0 {
		goto gL
	}
gM:
	h2 = h2 + 1
	dD = dD + 4
	goto gC
gL:
	rG = *(*int32)(unsafe.Add(b, uint32(l0)))
	rH = *(*int32)(unsafe.Add(b, uint32(rG+dD)))
	rI = *(*int32)(unsafe.Add(b, uint32(i)))
	rJ = *(*int32)(unsafe.Add(b, uint32(rI+dD)))
	base.MemoryCopy(m, rH, rJ, m9)
	goto gM
gF:
	bP = bO + l0
	na = 1040
	bQ = bO + i
	rM = *(*int32)(unsafe.Add(b, uint32(bQ+na)))
	*(*int32)(unsafe.Add(b, uint32(bP+na))) = rM
	nb = 2064
	rN = *(*int32)(unsafe.Add(b, uint32(bQ+nb)))
	*(*int32)(unsafe.Add(b, uint32(bP+nb))) = rN
	nc = 3088
	rO = *(*int32)(unsafe.Add(b, uint32(bQ+nc)))
	*(*int32)(unsafe.Add(b, uint32(bP+nc))) = rO
	rP = *(*int32)(unsafe.Add(b, uint32(bQ)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(b, uint32(bP)+uint32(_consts[25]))) = rP
	rQ = *(*int32)(unsafe.Add(b, uint32(bQ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(b, uint32(bP)+uint32(_consts[26]))) = rQ
	bO = bO + 4
	goto gE
a3:
	a4 = 0
	v = al
	goto c
a5:
	m.StepsLeft = a - 1
	Fn4930(m, ne)
	b = m.M
	a = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	h5 = al
	goto i
a6:
	m.StepsLeft = a - 1
	Fn4930(m, nf)
	b = m.M
	a = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	goto a7
h:
	nj = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if nj != 0 {
		goto gN
	}
gO:
	nk = *(*int32)(unsafe.Add(b, uint32(v)+16))
	if nk != 0 {
		goto gP
	}
ar:
	m.StepsLeft = a - 1
	Fn4930(m, v)
	b = m.M
	a = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	h7 = a4
	goto g
aZ:
	if h6 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4930(m, h6)
	b = m.M
	a = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	goto h
a0:
	m.StepsLeft = a - 1
	Fn4930(m, ni)
	b = m.M
	a = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	goto a1
gN:
	m.StepsLeft = a - 1
	Fn4930(m, nj)
	b = m.M
	a = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	goto gO
gP:
	m.StepsLeft = a - 1
	Fn4930(m, nk)
	b = m.M
	a = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto ar
	goto ar
}
func Fn9895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, cK, c, cL, cM, i, cN, cO, cP, aD, cQ, cR, cS, cT, cU, aE int32
	var cV, cW, cX, cY, cZ, c0, am, c1, c2, c3, c4, c5, n, c6, c7, aF int32
	var c8, c9, aG, da, db, dc, dd, de, y, df, dg, z, dh, di, dj, dk int32
	var dl, aH, dm, aI, dn, do, aJ, dp, aK, o, dq, aL, aM, dr, aN, ds int32
	var A, dt, aO, du, dv, aj, dw, dx, dy, an, dz, dA, dB, dC, dD, p int32
	var dE, dF, aP, dG, dH, dI, dJ, ao, dK, aQ, dL, dM, aR, dN, aS, q int32
	var dO, aT, aU, dP, aV, dQ, e, dR, ap, dS, dT, dU, dV, aW, dW, dX int32
	var aX, dY, r, dZ, aq, aY, d0, aZ, d1, d2, d3, a0, d4, d5, a1, d6 int32
	var d7, a2, d8, a3, s, d9, ar, a4, ea, a5, eb, ec, ed, a6, ee, ef int32
	var j, eg, eh, ei, B, ej, ek, el, em, en, as, eo, ep, eq, er, es int32
	var at, et, eu, ev, ew, ex, au, ey, ez, eA, eB, eC, g, eD, eE, C int32
	var eF, eG, eH, eI, eJ, a7, a8, eK, D, eL, eM, eN, eO, eP, a9, eQ int32
	var E, eR, eS, eT, eU, eV, ba, bb, eW, F, eX, eY, eZ, e0, e1, bc int32
	var e2, G, e3, e4, e5, e6, e7, bd, e8, H, e9, fa, fb, fc, fd, be int32
	var bf, fe, ff, fg, fh, fi, bg, fj, fk, bh, fl, bi, t, fm, bj, bk int32
	var fn, bl, fo, I, fp, bm, fq, fr, fs, bn, ft, fu, fv, f, fw, fx int32
	var fy, J, fz, fA, fB, fC, fD, bo, fE, K, fF, fG, fH, fI, fJ, bp int32
	var fK, L, fL, fM, fN, fO, fP, bq, fQ, N, fR, fS, fT, fU, fV, br int32
	var fW, O, fX, fY, fZ, f0, f1, bs, f2, P, f3, f4, f5, f6, f7, bt int32
	var bu, f8, f9, ga, gb, ak, gc, gd, ge, av, gf, gg, gh, gi, gj, d int32
	var gk, gl, gm, Q, gn, gp, gq, gr, gs, bv, gt, R, gu, gv, gw, gx int32
	var gy, bw, bx, gz, S, gA, gB, gC, gD, gE, by, gF, T, gG, gH, gI int32
	var gJ, gK, bz, bA, gL, U, gM, gN, gO, gP, gQ, bB, gR, V, gS, gT int32
	var gU, gV, gW, bC, gX, W, gY, gZ, g0, g1, g2, bD, g3, X, g4, g5 int32
	var g6, g7, g8, bE, g9, Y, ha, hb, hc, hd, he, bF, hf, Z, hg, hh int32
	var hi, hj, hk, bG, bH, hl, hm, hn, ho, bI, hp, hq, hr, hs, ht, bJ int32
	var hu, hv, bK, hw, bL, u, hx, bM, bN, hy, bO, hz, aa, hA, bP, hB int32
	var hC, hD, bQ, hE, hF, hG, k, hH, hI, bR, hJ, ab, hK, hL, hM, hN int32
	var hO, bS, hP, ac, hQ, hR, hS, hT, hU, bT, bU, hV, ad, hW, hX, hY int32
	var hZ, h0, bV, h1, ae, h2, h3, h4, h5, h6, bW, bX, h7, h8, h9, ia int32
	var bY, ib, ic, id, ie, ig, l, ih, ii, ij, af, ik, il, bZ, im, in int32
	var aw, io, ip, iq, ir, is, it, ag, iu, iv, b0, iw, ix, iy, iz, iA int32
	var iB, iC, ax, iD, iE, iF, iG, iH, v, iI, iJ, iK, ah, iL, iM, iN int32
	var iO, iP, b1, b2, iQ, iR, iS, iT, iU, h, iV, iW, iX, ay, iY, iZ int32
	var i0, i1, i2, al, i3, i4, i5, i6, az, i7, i8, i9, ja, aA, jb, jc int32
	var jd, je, jf, ai, jg, jh, b3, ji, jj, b4, jk, jl, aB, jm, w, jn int32
	var jo, jp, jq, jr, x, js, jt, ju, jv, jw, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = da, di, dI, dS, eG, eM, eS, eY, e4, fa, fg, fA, fG, fM, fS, fY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f4, ga, gp, gv, gB, gH, gN, gT, gZ, g5, hb, hh, hn, hr, hL, hR
	_, _, _, _, _, _, _, _, _ = hX, h3, h9, id, io, iy, iM, iS, jk
	aC = 0
	cK = m.G0
	c = cK - 1088
	m.G0 = c
	cL = 12724516
	base.MemoryCopy(m, cL, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[35])) = 5391
	*(*int32)(unsafe.Add(a, _consts[36])) = 5392
	*(*int32)(unsafe.Add(a, _consts[37])) = 5393
	*(*int32)(unsafe.Add(a, _consts[38])) = 32
	*(*int32)(unsafe.Add(a, _consts[39])) = aC
	cM = *(*int32)(unsafe.Add(a, _consts[40]))
	i = c + 736
	base.MemoryFill(m, i, aC, int32(332))
	cN = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	cO = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, 8485841, 19, 1)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = cO
	m.StepsLeft = b - 1
	cQ = Fn760(m, i, cM, aD)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = cQ
	base.MemoryFill(m, i, int32(0), int32(332))
	cS = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, 8489363, 10, 1)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11707456
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = cT
	aE = 0
	m.StepsLeft = b - 1
	cV = Fn760(m, i, aE, aE)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = cV
	cX = *(*int32)(unsafe.Add(a, _consts[44]))
	base.MemoryFill(m, i, int32(0), int32(332))
	cY = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, 8463294, 9, 1)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = cZ
	m.StepsLeft = b - 1
	am = Fn763(m, i)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = cX
	m.StepsLeft = b - 1
	Fn762(m, am, 1, c+448)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = am
	base.MemoryFill(m, i, int32(0), int32(332))
	c3 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, 8426997, 26, 1)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11707552
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = c4
	m.StepsLeft = b - 1
	n = Fn760(m, i, 0, 536870976)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = am
	m.StepsLeft = b - 1
	Fn762(m, n, 1, c+432)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	b6 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = b6
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = aF
	c8 = *(*int32)(unsafe.Add(a, _consts[13]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = b6
	aG = c + 1072
	m.StepsLeft = b - 1
	da = Fn771(m, n, c9, aG, 1, aF, c+424)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = n
	*(*int32)(unsafe.Add(a, uint32(n)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(n)+240)) = 12724516
	base.MemoryFill(m, i, int32(0), int32(332))
	dc = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, 8489134, 18, 1)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11708880
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = dd
	m.StepsLeft = b - 1
	y = Fn760(m, i, n, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 2048
	dg = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	z = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, 8645911, 13, 1)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	b7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = b7
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = b7
	m.StepsLeft = b - 1
	di = Fn782(m, y, z, aG, 1, 0, c+416)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dk&64 != 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	aH = dl - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10608(m, z)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	dm = Fn4501(m, y+44, 8593621, 10)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, _consts[13]))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+336))
	aJ = 2
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aK = 0
	m.StepsLeft = b - 1
	o = Fn249(m, aI+32, do, aJ, base.B2i32(dp != aJ), aK, aK)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+356))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = aM
	dr = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if dr&64 != 0 {
		goto D
	}
	aN = 262
E:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = aN
	ds = *(*int32)(unsafe.Add(a, uint32(aL)+340))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ds
	m.StepsLeft = b - 1
	A = Fn4928(m, 96)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 313532612608
	*(*int64)(unsafe.Add(a, uint32(A))) = 644245094401
	base.MemoryCopy(m, A+16, int32(8441980), int32(73))
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+89)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = A
	du = *(*int32)(unsafe.Add(a, _consts[13]))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = dv
	*(*int32)(unsafe.Add(a, _consts[47])) = y
	*(*int32)(unsafe.Add(a, uint32(y)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(y)+240)) = 12724516
	aj = c + 736
	base.MemoryFill(m, aj, aO, int32(332))
	dw = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	dx = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, 8465119, 19, 1)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11709264
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = dx
	m.StepsLeft = b - 1
	an = Fn760(m, aj, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = an
	*(*int32)(unsafe.Add(a, uint32(an)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(an)+240)) = 12724516
	dA = *(*int32)(unsafe.Add(a, _consts[45]))
	base.MemoryFill(m, aj, int32(0), int32(332))
	dB = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	dC = m.T0[dB].(func(*base.Module, int32, int32, int32) int32)(m, 8470052, 19, 1)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11709680
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = dC
	m.StepsLeft = b - 1
	p = Fn760(m, aj, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = dA
	m.StepsLeft = b - 1
	Fn762(m, p, 1, c+400)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b8 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = b8
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = aP
	dG = *(*int32)(unsafe.Add(a, _consts[13]))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = b8
	m.StepsLeft = b - 1
	dI = Fn771(m, p, dH, c+1072, 1, aP, c+392)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ao = p + 44
	m.StepsLeft = b - 1
	dK = Fn4501(m, ao, 8436079, 8)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, _consts[13]))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+336))
	aR = 2
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aS = 0
	m.StepsLeft = b - 1
	q = Fn249(m, aQ+32, dM, aR, base.B2i32(dN != aR), aS, aS)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+356))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aU
	dP = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if dP&64 != 0 {
		goto F
	}
	aV = 262
G:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = aV
	dQ = *(*int32)(unsafe.Add(a, uint32(aT)+340))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = dQ
	m.StepsLeft = b - 1
	e = Fn4928(m, 64)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 180388626432
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	base.MemoryCopy(m, e+16, int32(8602027), int32(42))
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+58)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = e
	dS = 12714052
	dT = *(*int32)(unsafe.Add(a, _consts[13]))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+112))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dU
	m.StepsLeft = b - 1
	dV = Fn4501(m, ao, 8397173, 7)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, _consts[13]))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+336))
	aX = 2
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	m.StepsLeft = b - 1
	r = Fn249(m, aW+32, dX, aX, base.B2i32(dY != aX), ap, ap)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)+356))
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = aY
	d0 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if d0&64 != 0 {
		goto H
	}
	aZ = 262
I:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aZ
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+340))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = d1
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = e
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d2&64 != 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d3 + 1
	a0 = 262
K:
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = a0
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = d4
	m.StepsLeft = b - 1
	d5 = Fn4501(m, ao, 8557691, 10)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, _consts[13]))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+336))
	a2 = 2
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a3 = 0
	m.StepsLeft = b - 1
	s = Fn249(m, a1+32, d7, a2, base.B2i32(d8 != a2), a3, a3)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)+356))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = a4
	ea = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if ea&64 != 0 {
		goto L
	}
	a5 = 262
M:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = a5
	eb = *(*int32)(unsafe.Add(a, uint32(ar)+340))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = eb
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = e
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ec&64 != 0 {
		goto N
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ed + 1
	a6 = 262
O:
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = a6
	ee = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = ee
	*(*int32)(unsafe.Add(a, _consts[49])) = p
	*(*int32)(unsafe.Add(a, uint32(p)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(p)+240)) = 12724516
	ef = *(*int32)(unsafe.Add(a, _consts[44]))
	j = c + 736
	base.MemoryFill(m, j, int32(0), int32(332))
	eg = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, 8548901, 14, 1)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11710592
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = eh
	m.StepsLeft = b - 1
	B = Fn760(m, j, 0, 536870976)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = ef
	m.StepsLeft = b - 1
	Fn762(m, B, 1, c+384)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = B
	*(*int32)(unsafe.Add(a, uint32(B)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(B)+240)) = 12724516
	base.MemoryFill(m, j, int32(0), int32(332))
	el = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, 8549151, 19, 1)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11710720
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = em
	m.StepsLeft = b - 1
	as = Fn760(m, j, B, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = as
	*(*int32)(unsafe.Add(a, uint32(as)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(as)+240)) = 12724516
	ep = *(*int32)(unsafe.Add(a, _consts[50]))
	base.MemoryFill(m, j, int32(0), int32(332))
	eq = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	er = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, 8548916, 19, 1)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11710816
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = er
	m.StepsLeft = b - 1
	at = Fn760(m, j, ep, 0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = at
	*(*int32)(unsafe.Add(a, uint32(at)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(at)+240)) = 12724516
	eu = *(*int32)(unsafe.Add(a, _consts[50]))
	base.MemoryFill(m, j, int32(0), int32(332))
	ev = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	ew = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, 8548874, 26, 1)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11710880
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = ew
	m.StepsLeft = b - 1
	au = Fn760(m, j, eu, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = au
	*(*int32)(unsafe.Add(a, uint32(au)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(au)+240)) = 12724516
	ez = *(*int32)(unsafe.Add(a, _consts[46]))
	base.MemoryFill(m, j, int32(0), int32(332))
	eA = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	eB = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, 8571866, 16, 1)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11710944
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = eB
	m.StepsLeft = b - 1
	g = Fn760(m, j, ez, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 16
	eE = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	C = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, 8647141, 9, 1)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	b9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = b9
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = b9
	m.StepsLeft = b - 1
	eG = Fn782(m, g, C, c+1072, 1, 0, c+376)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if eI&64 != 0 {
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10608(m, C)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = 4
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = a8
	eK = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	D = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, 8647266, 9, a8)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	ca = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = ca
	m.StepsLeft = b - 1
	eM = Fn782(m, g, D, c+720, 1, 0, c+368)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if eO&64 != 0 {
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	a9 = eP - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10608(m, D)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 2
	eQ = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	E = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, 8645821, 12, 1)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = cb
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = cb
	m.StepsLeft = b - 1
	eS = Fn782(m, g, E, c+704, 1, 0, c+360)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if eU&64 != 0 {
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = eV - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10608(m, E)
	a = m.M
	b = m.StepsLeft
e:
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = bb
	eW = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	F = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, 8641465, 10, 1)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = cc
	m.StepsLeft = b - 1
	eY = Fn782(m, g, F, c+688, 1, 0, c+352)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if e0&64 != 0 {
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	bc = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10608(m, F)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 64
	e2 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	G = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, 8618930, 11, 1)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = cd
	m.StepsLeft = b - 1
	e4 = Fn782(m, g, G, c+672, 1, 0, c+344)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if e6&64 != 0 {
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	bd = e7 - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10608(m, G)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 32
	e8 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	H = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, 8636541, 8, 1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ce = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = ce
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = ce
	m.StepsLeft = b - 1
	fa = Fn782(m, g, H, c+656, 1, 0, c+336)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if fc&64 != 0 {
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	be = fd - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10608(m, H)
	a = m.M
	b = m.StepsLeft
h:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = bf
	cf = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = cf
	fe = *(*int32)(unsafe.Add(a, _consts[13]))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = cf
	m.StepsLeft = b - 1
	fg = Fn771(m, g, ff, c+592, 1, bf, c+328)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fi = Fn4501(m, g+44, 8556942, 13)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, _consts[13]))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+336))
	bh = 2
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bi = 0
	m.StepsLeft = b - 1
	t = Fn249(m, bg+32, fk, bh, base.B2i32(fl != bh), bi, bi)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[13]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+376))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = bk
	fn = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if fn&64 != 0 {
		goto P
	}
	bl = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = bl
	fo = *(*int32)(unsafe.Add(a, uint32(bj)+340))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = fo
	m.StepsLeft = b - 1
	I = Fn4928(m, 56)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 141733920768
	*(*int64)(unsafe.Add(a, uint32(I))) = 644245094401
	base.MemoryCopy(m, I+16, int32(8677721), int32(33))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+49)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = I
	fq = *(*int32)(unsafe.Add(a, _consts[13]))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+112))
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = fr
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = 5394
	*(*int32)(unsafe.Add(a, _consts[54])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+240)) = 12724516
	fs = *(*int32)(unsafe.Add(a, _consts[45]))
	bn = c + 736
	base.MemoryFill(m, bn, bm, int32(332))
	ft = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	fu = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, 8437385, 15, 1)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11711824
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = fu
	m.StepsLeft = b - 1
	f = Fn760(m, bn, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = fs
	m.StepsLeft = b - 1
	Fn762(m, f, 1, c+320)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 16
	fy = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	J = m.T0[fy].(func(*base.Module, int32, int32, int32) int32)(m, 8618909, 20, 1)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = cg
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = cg
	m.StepsLeft = b - 1
	fA = Fn782(m, f, J, c+1072, 1, 0, c+312)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if fC&64 != 0 {
		goto i
	}
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	bo = fD - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10608(m, J)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 64
	fE = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	K = m.T0[fE].(func(*base.Module, int32, int32, int32) int32)(m, 8618888, 20, 1)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ch = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = ch
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = ch
	m.StepsLeft = b - 1
	fG = Fn782(m, f, K, c+720, 1, 0, c+304)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if fI&64 != 0 {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = fJ - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10608(m, K)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 32
	fK = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	L = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, 8636541, 8, 1)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ci = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = ci
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = ci
	m.StepsLeft = b - 1
	fM = Fn782(m, f, L, c+704, 1, 0, c+296)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if fO&64 != 0 {
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(L)))
	bq = fP - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10608(m, L)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 65536
	fQ = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	N = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, 8615013, 11, 1)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = cj
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = cj
	m.StepsLeft = b - 1
	fS = Fn782(m, f, N, c+688, 1, 0, c+288)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if fU&64 != 0 {
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(N)))
	br = fV - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10608(m, N)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 8
	fW = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	O = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, 8640899, 32, 1)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ck = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = ck
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = ck
	m.StepsLeft = b - 1
	fY = Fn782(m, f, O, c+672, 1, 0, c+280)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if f0&64 != 0 {
		goto m
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	bs = f1 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10608(m, O)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 16
	f2 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	P = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, 8629027, 15, 1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = cl
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = cl
	m.StepsLeft = b - 1
	f4 = Fn782(m, f, P, c+656, 1, 0, c+272)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if f6&64 != 0 {
		goto n
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(P)))
	bt = f7 - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10608(m, P)
	a = m.M
	b = m.StepsLeft
n:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = bu
	cm = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = cm
	f8 = *(*int32)(unsafe.Add(a, _consts[13]))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = cm
	m.StepsLeft = b - 1
	ga = Fn771(m, f, f9, c+592, 1, bu, c+264)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = 12724516
	ak = c + 736
	base.MemoryFill(m, ak, int32(0), int32(332))
	gc = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	gd = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, 8426054, 16, 1)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11714752
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = gd
	m.StepsLeft = b - 1
	av = Fn760(m, ak, f, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = av
	*(*int32)(unsafe.Add(a, uint32(av)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(av)+240)) = 12724516
	gg = *(*int32)(unsafe.Add(a, _consts[45]))
	base.MemoryFill(m, ak, int32(0), int32(332))
	gh = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	gi = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, 8389715, 18, 1)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11714848
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = gi
	m.StepsLeft = b - 1
	d = Fn760(m, ak, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = gg
	m.StepsLeft = b - 1
	Fn762(m, d, 1, c+256)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 16
	gm = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Q = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, 8647141, 9, 1)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = cn
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = cn
	m.StepsLeft = b - 1
	gp = Fn782(m, d, Q, c+1072, 1, 0, c+248)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if gr&64 != 0 {
		goto o
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	bv = gs - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10608(m, Q)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 128
	gt = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	R = m.T0[gt].(func(*base.Module, int32, int32, int32) int32)(m, 8615013, 11, 1)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	co = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = co
	m.StepsLeft = b - 1
	gv = Fn782(m, d, R, c+720, 1, 0, c+240)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if gx&64 != 0 {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(R)))
	bw = gy - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = bw
	if bw != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10608(m, R)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 4
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = bx
	gz = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	S = m.T0[gz].(func(*base.Module, int32, int32, int32) int32)(m, 8647266, 9, bx)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = cp
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = cp
	m.StepsLeft = b - 1
	gB = Fn782(m, d, S, c+704, 1, 0, c+232)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if gD&64 != 0 {
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(S)))
	by = gE - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10608(m, S)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 2
	gF = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	T = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, 8645821, 12, 1)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	cq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = cq
	m.StepsLeft = b - 1
	gH = Fn782(m, d, T, c+688, 1, 0, c+224)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if gJ&64 != 0 {
		goto r
	}
	gK = *(*int32)(unsafe.Add(a, uint32(T)))
	bz = gK - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10608(m, T)
	a = m.M
	b = m.StepsLeft
r:
	bA = 4
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = bA
	gL = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	U = m.T0[gL].(func(*base.Module, int32, int32, int32) int32)(m, 8641465, 10, 1)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	cr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = cr
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = cr
	m.StepsLeft = b - 1
	gN = Fn782(m, d, U, c+672, 1, 0, c+216)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if gP&64 != 0 {
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(U)))
	bB = gQ - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	if bB != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10608(m, U)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 64
	gR = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	V = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, 8618930, 11, 1)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	cs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = cs
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = cs
	m.StepsLeft = b - 1
	gT = Fn782(m, d, V, c+656, 1, 0, c+208)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if gV&64 != 0 {
		goto t
	}
	gW = *(*int32)(unsafe.Add(a, uint32(V)))
	bC = gW - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn10608(m, V)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 2048
	gX = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	W = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, 8618522, 16, 1)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	ct = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = ct
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = ct
	m.StepsLeft = b - 1
	gZ = Fn782(m, d, W, c+592, 1, 0, c+200)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if g1&64 != 0 {
		goto u
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(W)))
	bD = g2 - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn10608(m, W)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 4096
	g3 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	X = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, 8618491, 14, 1)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	cu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = cu
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = cu
	m.StepsLeft = b - 1
	g5 = Fn782(m, d, X, c+568, 1, 0, c+192)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if g7&64 != 0 {
		goto v
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bE
	if bE != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10608(m, X)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 512
	g9 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Y = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, 8636115, 10, 1)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	cv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = cv
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = cv
	m.StepsLeft = b - 1
	hb = Fn782(m, d, Y, c+544, 1, 0, c+184)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if hd&64 != 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(Y)))
	bF = he - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn10608(m, Y)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 32
	hf = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Z = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, 8636541, 8, 1)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	cw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = cw
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = cw
	m.StepsLeft = b - 1
	hh = Fn782(m, d, Z, c+520, 1, 0, c+176)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if hj&64 != 0 {
		goto x
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	bG = hk - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG
	if bG != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn10608(m, Z)
	a = m.M
	b = m.StepsLeft
x:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = bH
	cx = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = cx
	hl = *(*int32)(unsafe.Add(a, _consts[13]))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = cx
	m.StepsLeft = b - 1
	hn = Fn771(m, d, hm, c+496, 1, bH, c+168)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	cy = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = cy
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = bI
	hp = *(*int32)(unsafe.Add(a, _consts[13]))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = cy
	m.StepsLeft = b - 1
	hr = Fn771(m, d, hq, c+472, 1, bI, c+160)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ht = Fn4501(m, d+44, 8556942, 13)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, _consts[13]))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+336))
	bK = 2
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bL = 0
	m.StepsLeft = b - 1
	u = Fn249(m, bJ+32, hv, bK, base.B2i32(hw != bK), bL, bL)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[13]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+376))
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = bN
	hy = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if hy&64 != 0 {
		goto R
	}
	bO = 262
S:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bO
	hz = *(*int32)(unsafe.Add(a, uint32(bM)+340))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = hz
	m.StepsLeft = b - 1
	aa = Fn4928(m, 56)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 141733920768
	*(*int64)(unsafe.Add(a, uint32(aa))) = 644245094401
	base.MemoryCopy(m, aa+16, int32(8677721), int32(33))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+49)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = aa
	hB = *(*int32)(unsafe.Add(a, _consts[13]))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+112))
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = hC
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 5394
	*(*int32)(unsafe.Add(a, _consts[57])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 12724516
	hD = *(*int32)(unsafe.Add(a, _consts[45]))
	bQ = c + 736
	base.MemoryFill(m, bQ, bP, int32(332))
	hE = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	hF = m.T0[hE].(func(*base.Module, int32, int32, int32) int32)(m, 8418994, 23, 1)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11716608
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = hF
	m.StepsLeft = b - 1
	k = Fn760(m, bQ, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = hD
	m.StepsLeft = b - 1
	Fn762(m, k, 1, c+144)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = bR
	hJ = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	ab = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, 8647266, 9, bR)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	cz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = cz
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = cz
	m.StepsLeft = b - 1
	hL = Fn782(m, k, ab, c+1072, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if hN&64 != 0 {
		goto y
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ab)))
	bS = hO - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bS
	if bS != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn10608(m, ab)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 2
	hP = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	ac = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, 8645821, 12, 1)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	cA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = cA
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = cA
	m.StepsLeft = b - 1
	hR = Fn782(m, k, ac, c+720, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if hT&64 != 0 {
		goto z
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ac)))
	bT = hU - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT
	if bT != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn10608(m, ac)
	a = m.M
	b = m.StepsLeft
z:
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = bU
	hV = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	ad = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, 8641465, 10, 1)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	cB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cB
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = cB
	m.StepsLeft = b - 1
	hX = Fn782(m, k, ad, c+704, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if hZ&64 != 0 {
		goto A
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	bV = h0 - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn10608(m, ad)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 32
	h1 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	ae = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, 8636541, 8, 1)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	cC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = cC
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = cC
	m.StepsLeft = b - 1
	h3 = Fn782(m, k, ae, c+688, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if h5&64 != 0 {
		goto B
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	bW = h6 - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bW
	if bW != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn10608(m, ae)
	a = m.M
	b = m.StepsLeft
B:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = bX
	cD = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = cD
	h7 = *(*int32)(unsafe.Add(a, _consts[13]))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = cD
	m.StepsLeft = b - 1
	h9 = Fn771(m, k, h8, c+672, 1, bX, c+104)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	cE = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = cE
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = bY
	ib = *(*int32)(unsafe.Add(a, _consts[13]))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = cE
	m.StepsLeft = b - 1
	id = Fn771(m, k, ic, c+656, 1, bY, c+96)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(k)+240)) = 12724516
	ig = *(*int32)(unsafe.Add(a, _consts[45]))
	l = c + 736
	base.MemoryFill(m, l, int32(0), int32(332))
	ih = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	ii = m.T0[ih].(func(*base.Module, int32, int32, int32) int32)(m, 8495224, 19, 1)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11717232
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = ii
	m.StepsLeft = b - 1
	af = Fn760(m, l, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ig
	m.StepsLeft = b - 1
	Fn762(m, af, 1, c+80)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cF = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = cF
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = bZ
	im = *(*int32)(unsafe.Add(a, _consts[13]))
	in = *(*int32)(unsafe.Add(a, uint32(im)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cF
	aw = c + 1072
	m.StepsLeft = b - 1
	io = Fn771(m, af, in, aw, 1, bZ, c+72)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = af
	*(*int32)(unsafe.Add(a, uint32(af)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(af)+240)) = 12724516
	iq = *(*int32)(unsafe.Add(a, _consts[45]))
	base.MemoryFill(m, l, int32(0), int32(332))
	ir = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	is = m.T0[ir].(func(*base.Module, int32, int32, int32) int32)(m, 8495244, 23, 1)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11717760
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = is
	m.StepsLeft = b - 1
	ag = Fn760(m, l, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iq
	m.StepsLeft = b - 1
	Fn762(m, ag, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	cG = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = cG
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = b0
	iw = *(*int32)(unsafe.Add(a, _consts[13]))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cG
	m.StepsLeft = b - 1
	iy = Fn771(m, ag, ix, aw, 1, b0, c+56)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(ag)+240)) = 12724516
	base.MemoryFill(m, l, int32(0), int32(332))
	iA = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	iB = m.T0[iA].(func(*base.Module, int32, int32, int32) int32)(m, 8567604, 19, 1)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11718048
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = iB
	m.StepsLeft = b - 1
	ax = Fn760(m, l, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(ax)+240)) = 12724516
	iE = *(*int32)(unsafe.Add(a, _consts[45]))
	base.MemoryFill(m, l, int32(0), int32(332))
	iF = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	iG = m.T0[iF].(func(*base.Module, int32, int32, int32) int32)(m, 8538919, 19, 1)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11718272
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = iG
	m.StepsLeft = b - 1
	v = Fn760(m, l, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iE
	m.StepsLeft = b - 1
	Fn762(m, v, 1, c+48)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 2
	iK = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	ah = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, 8640136, 13, 1)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	cH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cH
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = cH
	m.StepsLeft = b - 1
	iM = Fn782(m, v, ah, aw, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if iO&64 != 0 {
		goto C
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah)))
	b1 = iP - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	if b1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn10608(m, ah)
	a = m.M
	b = m.StepsLeft
C:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = b2
	cI = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = cI
	iQ = *(*int32)(unsafe.Add(a, _consts[13]))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cI
	m.StepsLeft = b - 1
	iS = Fn771(m, v, iR, c+720, 1, b2, c+32)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(v)+240)) = 12724516
	iU = *(*int32)(unsafe.Add(a, _consts[55]))
	h = c + 736
	base.MemoryFill(m, h, int32(0), int32(332))
	iV = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	iW = m.T0[iV].(func(*base.Module, int32, int32, int32) int32)(m, 8505338, 14, 1)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11718672
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = iW
	m.StepsLeft = b - 1
	ay = Fn760(m, h, iU, 0)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(ay)+240)) = 12724516
	iZ = *(*int32)(unsafe.Add(a, _consts[58]))
	base.MemoryFill(m, h, int32(0), int32(332))
	i0 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	i1 = m.T0[i0].(func(*base.Module, int32, int32, int32) int32)(m, 8543034, 22, 1)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11718976
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = i1
	m.StepsLeft = b - 1
	al = Fn760(m, h, iZ, 0)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = al
	*(*int32)(unsafe.Add(a, uint32(al)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(al)+240)) = 12724516
	base.MemoryFill(m, h, int32(0), int32(332))
	i4 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	i5 = m.T0[i4].(func(*base.Module, int32, int32, int32) int32)(m, 8543084, 24, 1)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11719136
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = i5
	m.StepsLeft = b - 1
	az = Fn760(m, h, al, 0)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = az
	*(*int32)(unsafe.Add(a, uint32(az)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(az)+240)) = 12724516
	base.MemoryFill(m, h, int32(0), int32(332))
	i8 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	i9 = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, 8475308, 15, 1)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11719248
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = i9
	m.StepsLeft = b - 1
	aA = Fn760(m, h, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(aA)+240)) = 12724516
	jc = *(*int32)(unsafe.Add(a, _consts[45]))
	base.MemoryFill(m, h, int32(0), int32(332))
	jd = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	je = m.T0[jd].(func(*base.Module, int32, int32, int32) int32)(m, 8419050, 18, 1)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 11719568
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = je
	m.StepsLeft = b - 1
	ai = Fn760(m, h, 0, 536879104)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jc
	m.StepsLeft = b - 1
	Fn762(m, ai, 1, c+16)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	cJ = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = cJ
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = b3
	ji = *(*int32)(unsafe.Add(a, _consts[13]))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cJ
	b4 = c + 1072
	m.StepsLeft = b - 1
	jk = Fn771(m, ai, jj, b4, 1, b3, c+8)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+252)) = 5394
	*(*int32)(unsafe.Add(a, uint32(ai)+240)) = 12724516
	m.StepsLeft = b - 1
	aB = Fn265(m, 8548945, 6, 0)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(w))) = 644245094401
	jo = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+19)) = uint8(jo)
	jp = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(jp)
	jq = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(jq)
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = w
	m.StepsLeft = b - 1
	Fn267(m, aB, 8423900, h)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(x))) = 644245094401
	jt = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+19)) = uint8(jt)
	ju = int32(*(*uint16)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(ju)
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(x)+18)) = uint8(jv)
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = x
	m.StepsLeft = b - 1
	Fn267(m, aB, 8423877, b4)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw == 0 {
		*(*int32)(unsafe.Add(a, _consts[72])) = aB
		b5 = 0
		*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(b5)
		m.G0 = c + 1088
		m.StepsLeft = b
		return b5
	}
a:
	m.StepsLeft = b
	return 0
D:
	aN = 6
	goto E
F:
	aV = 6
	goto G
H:
	aZ = 6
	goto I
J:
	a0 = 6
	goto K
L:
	a5 = 6
	goto M
N:
	a6 = 6
	goto O
P:
	bl = 6
	goto Q
R:
	bO = 6
	goto S
}
func Fn10413(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
