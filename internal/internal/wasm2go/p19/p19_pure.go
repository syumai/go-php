//go:build !arm64 && !amd64

package p19

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p13"
	"math"
	"unsafe"
)

func Fn1033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	nJ = Fn17542(m, l1)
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
	op = Fn17542(m, l1)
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
	ot = Fn17542(m, l1)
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
	ox = Fn17542(m, l1)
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
	nN = Fn17542(m, l1)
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
	pD = Fn17542(m, l1)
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
	pH = Fn17542(m, l1)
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
	nR = Fn17542(m, l1)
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
	nV = Fn17542(m, l1)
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
	nZ = Fn17542(m, l1)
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
	n3 = Fn17542(m, l1)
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
	n7 = Fn17542(m, l1)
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
	ob = Fn17542(m, l1)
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
	of = Fn17542(m, l1)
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
	oC = Fn17542(m, l1)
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
	pz = Fn17542(m, l1)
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
	pv = Fn17542(m, l1)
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
	oL = Fn17542(m, l1)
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
	oQ = Fn17542(m, l1)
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
	pc = Fn17542(m, l1)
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
	o2 = Fn17542(m, l1)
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
	o6 = Fn17542(m, l1)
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
	oU = Fn17542(m, l1)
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
	oY = Fn17542(m, l1)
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
	Fn17695(m, d+192, rH, rI, lU, lV)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int64)(unsafe.Add(a, uint32(d)+192))
	rK = *(*int64)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	Fn17695(m, d+176, rJ, rK, lU, lV)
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
	Fn17695(m, d+80, T, S, 0, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	qJ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	qK = *(*int64)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	Fn17687(m, d - -64, qJ, qK, I, J)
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
	Fn17695(m, d+32, T, S, 0, 4610278643543834624)
	a = m.M
	b = m.StepsLeft
	qD = *(*int64)(unsafe.Add(a, uint32(d)+48))
	qE = *(*int64)(unsafe.Add(a, uint32(d)+56))
	kX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	kY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	Fn17695(m, d+16, qD, qE, kX, kY)
	a = m.M
	b = m.StepsLeft
	qF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	qG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn17687(m, d, qF, qG, I, J)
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
	Fn17698(m, aR, base.I64_extend_i32_u(gA), kT, gB+81)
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
	Fn17698(m, aS, aj, 0, gF+49)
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
	lb = Fn1034(m, l1, l3)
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
	Fn17698(m, aT, ak, 0, gM+49)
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
	Fn17695(m, d+144, q0, q1, lk, ll)
	a = m.M
	b = m.StepsLeft
	q2 = *(*int64)(unsafe.Add(a, uint32(d)+144))
	q3 = *(*int64)(unsafe.Add(a, uint32(d)+152))
	m.StepsLeft = b - 1
	Fn17695(m, d+128, q2, q3, lk, ll)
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
	Fn17698(m, aU, base.I64_extend_i32_u(gP), lg, gQ+81)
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
	Fn17698(m, aY, am, 0, g8+49)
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
	Fn17695(m, d+304, fk, fj, rl, rm)
	a = m.M
	b = m.StepsLeft
	rn = *(*int64)(unsafe.Add(a, uint32(d)+304))
	ro = *(*int64)(unsafe.Add(a, uint32(d)+312))
	m.StepsLeft = b - 1
	Fn17687(m, d+272, rn, ro, fm, fl)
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
	Fn17695(m, d+288, fk, fj, lJ, lK)
	a = m.M
	b = m.StepsLeft
	rp = *(*int64)(unsafe.Add(a, uint32(d)+288))
	rq = *(*int64)(unsafe.Add(a, uint32(d)+296))
	rr = *(*int64)(unsafe.Add(a, uint32(d)+272))
	rs = *(*int64)(unsafe.Add(a, uint32(d)+280))
	m.StepsLeft = b - 1
	Fn17687(m, d+256, rp, rq, rr, rs)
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
	Fn17687(m, a2, rt, ru, fm, fl^int64(-9223372036854775807-1))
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
	Fn17695(m, j - -64, L, A, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	lO = *(*int64)(unsafe.Add(a, uint32(j)+72))
	lP = *(*int64)(unsafe.Add(a, uint32(j)+64))
	if 4294934644 < uint32(x) {
		goto dk
	}
	m.StepsLeft = b - 1
	Fn17695(m, j+48, lP, lO, 0, 32088147345014784)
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
	Fn17695(m, j, bW, bX, 0, base.I64_extend_i32_u(a4+16383)<<48)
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
	Fn17687(m, d+400, K, v, ln, -4611967493404098560)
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
	Fn17687(m, d+384, K, v, lp, lq)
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
	Fn17698(m, aW, base.I64_extend_i32_u(g1), lv, g2+81)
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
	Fn17698(m, aZ, base.I64_extend_i32_u(hb), lB, hc+81)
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
	Fn17698(m, a1, base.I64_extend_i32_u(d6), 0, 112-(hj^31))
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
	Fn17695(m, j+32, L, A, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	lM = *(*int64)(unsafe.Add(a, uint32(j)+40))
	lN = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if uint32(x) < 32767 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn17695(m, j+16, lN, lM, 0, 9222809086901354496)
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
	Fn17698(m, a5, base.I64_extend_i32_u(hx), lQ, hy+81)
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
	Fn17695(m, c+352, sQ, sR, sS, sT)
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
	Fn17695(m, c+320, sW, sX, sY, sZ)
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
	pO = Fn17542(m, l1)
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
	lZ = Fn1034(m, l1, l3)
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
	Fn17698(m, bk, an, 0, hW+49)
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
	Fn17695(m, c+48, r0, r1, r2, r3)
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
	Fn17698(m, bl, base.I64_extend_i32_u(h0), l6, h1+81)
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
	Fn17698(m, bm, base.I64_extend_i32_u(bj), 0, 112-(h3^31))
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
	Fn17695(m, c+112, r8, r9, mg, mh)
	a = m.M
	b = m.StepsLeft
	sa = *(*int64)(unsafe.Add(a, uint32(c)+112))
	sb = *(*int64)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn17695(m, c+96, sa, sb, mg, mh)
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
	Fn17698(m, bn, base.I64_extend_i32_u(h6), mc, h7+81)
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
	Fn17695(m, c+160, sg, sh, mm, mn)
	a = m.M
	b = m.StepsLeft
	si = *(*int64)(unsafe.Add(a, uint32(c)+160))
	sj = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn17695(m, c+144, si, sj, mm, mn)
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
	Fn17698(m, bo, base.I64_extend_i32_u(ia), mi, ib+81)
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
	Fn17695(m, c+192, sq, sr, ss, st)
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
	Fn17698(m, bp, base.I64_extend_i32_u(iv), mo, iw+81)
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
	Fn17698(m, bq, base.I64_extend_i32_u(ev), 0, 112-(iy^31))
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
	Fn17695(m, c+272, sA, sB, sC, sD)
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
	Fn17691(m, c+240, sG, sH, sI, sJ)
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
	Fn17698(m, br, base.I64_extend_i32_u(iB), mu, iC+81)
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
	Fn17698(m, bs, base.I64_extend_i32_u(ew), 0, 112-(iE^31))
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
	Fn17698(m, bt, base.I64_extend_i32_u(iH), mA, iI+81)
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
	Fn17698(m, bu, base.I64_extend_i32_u(iN), mE, iO+81)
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
	Fn17698(m, bv, base.I64_extend_i32_u(cv), 0, 112-(iQ^31))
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
	Fn17698(m, bw, base.I64_extend_i32_u(iT), mK, iU+81)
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
	Fn17695(m, c+848, s6, s5, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	s9 = *(*int64)(unsafe.Add(a, uint32(c)+848))
	ta = *(*int64)(unsafe.Add(a, uint32(c)+856))
	tb = *(*int64)(unsafe.Add(a, uint32(c)+864))
	tc = *(*int64)(unsafe.Add(a, uint32(c)+872))
	m.StepsLeft = b - 1
	Fn17687(m, c+832, s9, ta, tb, tc)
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
	Fn17695(m, c+800, te, td, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	th = *(*int64)(unsafe.Add(a, uint32(c)+800))
	ti = *(*int64)(unsafe.Add(a, uint32(c)+808))
	tj = *(*int64)(unsafe.Add(a, uint32(c)+816))
	tk = *(*int64)(unsafe.Add(a, uint32(c)+824))
	m.StepsLeft = b - 1
	Fn17687(m, c+784, th, ti, tj, tk)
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
	Fn17695(m, c+752, tm, tl, fz, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	tp = *(*int64)(unsafe.Add(a, uint32(c)+752))
	tq = *(*int64)(unsafe.Add(a, uint32(c)+760))
	tr = *(*int64)(unsafe.Add(a, uint32(c)+768))
	ts = *(*int64)(unsafe.Add(a, uint32(c)+776))
	m.StepsLeft = b - 1
	Fn17687(m, c+736, tp, tq, tr, ts)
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
	Fn17695(m, c+704, tv, tw, tx, ty)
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
	Fn17698(m, bJ, ao, 0, kc+49)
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
	Fn17698(m, bL, ap, 0, ki+49)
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
	Fn17591(m, c+656, fA, da, tD, tE)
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
	Fn17687(m, bM, fA, da, m6, m7^int64(-9223372036854775807-1))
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
	Fn17687(m, c+624, m8, m9, tI, tJ)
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
	Fn17687(m, c+448, nb, na, Y, E)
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
	Fn17687(m, bR, uc, ud, nd, nc^int64(-9223372036854775807-1))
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
	Fn17695(m, c+416, Z, dt, o, 4611123068473966592)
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
	Fn17695(m, k - -64, b5, b4, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	nx = *(*int64)(unsafe.Add(a, uint32(k)+72))
	ny = *(*int64)(unsafe.Add(a, uint32(k)+64))
	if 4294934644 < uint32(p) {
		goto gv
	}
	m.StepsLeft = b - 1
	Fn17695(m, k+48, ny, nx, 0, 32088147345014784)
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
	Fn17695(m, k, b6, b7, 0, base.I64_extend_i32_u(bT+16383)<<48)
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
	Fn17698(m, bC, base.I64_extend_i32_u(aH), 0, 112-(jM^31))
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
	Fn17698(m, bD, base.I64_extend_i32_u(eR), 0, 112-(jR^31))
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
	Fn17698(m, bE, base.I64_extend_i32_u(eT), 0, 112-(jV^31))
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
	Fn17698(m, bF, base.I64_extend_i32_u(eU), 0, 112-(jZ^31))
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
	Fn17698(m, bG, base.I64_extend_i32_u(j2), mY, j3+81)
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
	Fn17698(m, bQ, av, 0, kt+49)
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
	Fn17687(m, c+560, aq, ar, t6, t7)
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
	Fn17591(m, c+480, V, W, l, nm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn17687(m, c+464, V, W, l, nm)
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
	Fn17698(m, bN, as, 0, kn+49)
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
	Fn17687(m, c+496, aq, ar, tO, tP)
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
	Fn17698(m, bO, at, 0, kp+49)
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
	Fn17687(m, c+592, aq, ar, tU, tV)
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
	Fn17698(m, bP, au, 0, kr+49)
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
	Fn17687(m, c+528, aq, ar, t0, t1)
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
	Fn17695(m, k+32, b5, b4, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	nv = *(*int64)(unsafe.Add(a, uint32(k)+40))
	nw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if uint32(p) < 32767 {
		goto hl
	}
	m.StepsLeft = b - 1
	Fn17695(m, k+16, nw, nv, 0, 9222809086901354496)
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
func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fg, jZ, d, bK, fh, j0, bL, j1, j2, fi, fj, j3, fk, fl, fm, fn int32
	var j4, R, j5, j6, j7, fo, bM, fp, j8, j9, aR, ka, al, kb, kc, kd int32
	var aS, fq, ke, kf, kg, kh, e, i, am, ki, s, q, kj, kk, kl, bN int32
	var bO, fr, fs, ft, bP, fu, fv, bQ, bR, fw, fx, fy, bS, fz, fA, bT int32
	var bU, fB, fC, fD, bV, fE, fF, km, kn, fG, ko, bW, kp, bX, bY, fH int32
	var fI, fJ, bZ, fK, fL, b0, b1, fM, fN, fO, b2, fP, fQ, b3, b4, fR int32
	var fS, fT, b5, fU, fV, kq, b6, b7, fW, fX, fY, b8, fZ, f0, f1, b9 int32
	var ca, f2, f3, f4, cb, f5, f6, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, f7, cc, kB, cd, ce, f8, f9, ga, cf, gb, gc, gd, kC, kD, kE int32
	var kF, kG, cg, kH, ge, kI, kJ, kK, kL, gf, kM, kN, kO, kP, kQ, aT int32
	var S, ch, kR, kS, gg, gh, gi, kT, kU, kV, kW, kX, kY, gj, f, gk int32
	var kZ, k0, k1, k2, an, k3, k4, k5, gl, gm, k6, k7, k8, k9, gn, la int32
	var lb, lc, ld, aU, le, lf, gp, aV, gq, gr, gs, gt, lg, lh, T, li int32
	var lj, aW, lk, ao, ci, cj, ck, v, cl, ll, cm, aX, gu, gv, ap, cn int32
	var co, cp, cq, cr, lm, cs, aY, gw, gx, aq, ct, cu, cv, cw, cx, ln int32
	var cy, lo, aZ, gy, gz, ar, cz, cA, cB, cC, cD, lp, cE, a0, gA, gB int32
	var as, cF, cG, cH, cI, cJ, lq, cK, lr, a1, ls, lt, gC, lu, lv, z int32
	var lw, lx, ly, lz, lA, A, lB, a2, gD, gE, a3, gF, at, lC, lD, lE int32
	var lF, gG, lG, lH, cL, lI, au, a4, lJ, lK, gH, lL, gI, lM, cM, lN int32
	var av, cN, cO, cP, w, cQ, lO, cR, a5, gJ, gK, aw, cS, cT, cU, cV int32
	var cW, lP, cX, a6, gL, gM, ax, cY, cZ, c0, c1, c2, lQ, c3, lR, a7 int32
	var gN, gO, ay, c4, c5, c6, c7, c8, lS, c9, a8, gP, gQ, az, da, db int32
	var dc, dd, de, lT, df, lU, gR, lV, lW, lX, lY, dg, lZ, gS, a9, gT int32
	var gU, gV, dh, l3, l4, gW, l5, l6, ba, di, l7, l8, l9, ma, dj, mb int32
	var mc, gX, gY, md, dk, gZ, me, mf, mg, mh, mi, mj, dl, mk, ml, mm int32
	var mn, mo, mp, mq, mr, g0, ms, dm, mt, K, mu, mv, mw, mx, my, mz int32
	var mA, g1, g2, g3, mB, mC, dn, do, g4, mD, mE, g5, g6, g7, g8, g9 int32
	var ha, hb, aA, mF, mG, mH, dp, mI, mJ, mK, mL, mM, mN, mO, dq, mP int32
	var mQ, hc, mR, hd, F, mS, dr, he, mT, mU, hf, mV, mW, mX, hg, hh int32
	var hi, hj, ds, hk, mY, mZ, dt, du, hl, hm, hn, dv, ho, hp, U, m0 int32
	var V, m1, m2, m3, hq, hr, m4, m5, m6, hs, ht, m7, m8, m9, na, hu int32
	var hv, nb, nc, dw, hw, nd, ne, nf, L, ng, c, bb, hx, hy, nh, hz int32
	var ni, hA, bc, hB, nj, bd, hC, nk, N, nl, nm, hD, nn, dx, dy, be int32
	var hE, no, np, dz, hF, nq, W, hG, nr, ns, nt, nu, E, u, B, t int32
	var dA, x, hH, nv, C, bf, nw, nx, dB, ny, hI, dC, dD, bg, hJ, nz int32
	var hK, hL, dE, dF, bh, hM, nA, hN, hO, dG, dH, dI, hP, nB, aB, dJ int32
	var dK, hQ, nC, dL, dM, H, hR, nD, hS, hT, nE, dN, dO, X, hU, nF int32
	var hV, dP, hW, nG, dQ, dR, dS, hX, nH, hY, dT, dU, nI, dV, hZ, nJ int32
	var h0, nK, nL, h1, nM, bi, dW, h2, dX, h3, h4, h5, nN, dY, h6, nO int32
	var h7, h8, h9, bj, nP, dZ, ia, d0, d1, d2, bk, ib, d3, d4, nQ, ic int32
	var id, ie, d5, d6, ig, ih, ii, d7, ij, ik, d8, nR, d9, il, ea, eb int32
	var ec, bl, im, ed, ee, in, bm, bn, ef, io, eg, eh, ip, nS, iq, nT int32
	var Y, Z, aa, ab, nU, ir, is, ei, ej, ek, it, nV, iu, el, em, en int32
	var iv, nW, nX, aC, nY, iw, bo, eo, ix, aD, nZ, n0, aE, ep, aF, bp int32
	var eq, er, n1, es, et, bq, iy, n2, eu, ev, br, iz, n3, bs, ew, bt int32
	var ac, iA, iB, n4, ex, ey, ez, iC, n5, iD, iE, iF, iG, n6, iH, iI int32
	var iJ, n7, bu, bv, o, ad, n8, n9, oa, eA, ob, aG, eB, oc, od, oe int32
	var of, og, iK, oh, eC, iL, iM, iN, oi, oj, ok, ol, om, on, oo, op int32
	var oq, O, iO, or, bw, ae, P, af, ag, ah, os, iP, ot, ou, iQ, ov int32
	var ow, iR, ox, oy, iS, iT, oz, ai, oA, oB, iU, oC, eD, eE, eF, iV int32
	var oD, oE, oF, eG, I, J, iW, iX, eH, iY, oG, oH, iZ, i0, i1, oI int32
	var aH, i2, i3, oJ, oK, i4, oL, eI, eJ, aj, i5, oM, i6, oN, oO, oP int32
	var i7, oQ, oR, i8, eK, oS, eL, i9, eM, ja, oT, oU, jb, oV, eN, eO int32
	var oW, jc, jd, je, eP, aI, bx, by, oX, oY, bz, jf, oZ, o0, eQ, eR int32
	var bA, G, eS, jg, jh, eT, o1, ji, eU, eV, bB, jj, o2, eW, eX, aJ int32
	var jk, o3, jl, jm, o4, o5, aK, eY, aL, eZ, jn, jo, p, ak, o6, o7 int32
	var o8, e0, o9, aM, e1, pa, pb, pc, pd, pe, jp, pf, e2, jq, jr, js int32
	var pg, ph, pi, pj, pk, pl, pm, pn, po, Q, jt, pp, ju, pq, e3, e4 int32
	var bC, jv, pr, jw, e5, jx, jy, ps, jz, pt, pu, bD, pv, jA, pw, jB int32
	var jC, px, D, jD, y, r, jE, jF, e6, e7, e8, e9, fa, fb, fc, py int32
	var jG, pz, pA, pB, pC, jH, pD, jI, pE, jJ, jK, bE, pF, pG, bF, jL int32
	var pH, pI, pJ, pK, aN, aO, pL, g, l, h, j, n, k, pM, pN, pO int32
	var pP, pQ, pR, pS, fd, pT, pU, fe, pV, pW, jM, pX, pY, pZ, jN, p0 int32
	var jO, p1, jP, p2, p3, p4, ff, jQ, p5, jR, p6, p7, jS, p8, p9, qa int32
	var bG, bH, bI, jT, jU, qb, qc, aP int32
	var qd, jV, qe, qf, qg, jW, qh, bJ, aQ, qi, qj, qk, jX, ql, jY, qm int64
	var qn, qo int64
	_, _, _, _, _, _, _, _ = mq, mM, nQ, oR, oS, pz, pX, qb
	fg = 0
	jZ = m.G0
	d = jZ - 80
	m.G0 = d
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bK-3) <= 4294967293 {
		goto ak
	}
	bL = l0 + 48
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j1 == 6 {
		goto al
	}
	fi = 1
	m.StepsLeft = b - 1
	fj = Fn690(m, bL, fi)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if fj != 0 {
		R = fj
		goto F
	}
	fk = 9
	fl = fi
	fm = bL
	fn = 4
am:
	m.StepsLeft = b - 1
	Fn673(m, fk, fl, 0, fn, fm)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	aP = d
n:
	m.G0 = aP + 80
	m.StepsLeft = b
	return
F:
	if l2 == 0 {
		goto G
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = b - 1
	j6 = Fn17670(m, R+16)
	a = m.M
	b = m.StepsLeft
	if j5 == j6 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn680(m, 1, 8489665, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	aP = d
	goto n
ak:
	fh = 1
	m.StepsLeft = b - 1
	Fn672(m, fh, 2)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 == 0 {
		fk = fh
		fl = fg
		fm = fg
		fn = 0
		goto am
	}
a:
	m.StepsLeft = b
	return
al:
	j2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	R = j2
	goto F
G:
	fo = l0 - -64
	if bK != 1 {
		goto an
	}
	bM = 0
ao:
	if bK != 2 {
		aS = bM
		goto H
	}
	m.StepsLeft = b - 1
	fp = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if j9 == 10 {
		goto ap
	}
	al = bM
aq:
	m.StepsLeft = b - 1
	Fn4653(m, al)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(al))) = fp
	aS = al
H:
	if l2 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	kg = Fn926(m, R)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	e = kg
as:
	if e == 0 {
		goto at
	}
	i = 0
	am = R + 16
	ki = m.G0
	s = ki - 80
	m.G0 = s
	q = s + 68
	m.StepsLeft = b - 1
	kj = Fn3131(m, e, q, 3)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj != 3 {
		goto au
	}
	bN = q
	bO = 9629862
	fr = 3
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fs == ft {
		goto aw
	}
	fv = fs - ft
ax:
	if fv == 0 {
		goto ay
	}
	bQ = q
	bR = 9629877
	fw = 3
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fx == fy {
		goto aA
	}
	fA = fx - fy
aB:
	if fA == 0 {
		goto aC
	}
	bT = q
	bU = 9629880
	fB = 3
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fC == fD {
		goto aE
	}
	fF = fC - fD
aF:
	if fF == 0 {
		goto aG
	}
	bX = q
	bY = 9629871
	fH = 3
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if fI == fJ {
		goto aI
	}
	fL = fI - fJ
aJ:
	if fL == 0 {
		goto aK
	}
	b0 = q
	b1 = 9629874
	fM = 3
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if fN == fO {
		goto aM
	}
	fQ = fN - fO
aN:
	if fQ == 0 {
		goto aO
	}
	b3 = q
	b4 = 9629865
	fR = 3
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fS == fT {
		goto aQ
	}
	fV = fS - fT
aR:
	if fV == 0 {
		goto aS
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if kq == 19778 {
		goto aT
	}
	b6 = q
	b7 = 9629888
	fW = 3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fX == fY {
		goto aV
	}
	f0 = fX - fY
aW:
	if f0 == 0 {
		goto aX
	}
	f1 = s + 71
	b9 = q
	ca = 9629903
	f2 = 3
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if f3 == f4 {
		goto aZ
	}
	f6 = f3 - f4
a0:
	if f6 == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	ku = Fn3131(m, e, f1, 1)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if ku != 1 {
		goto a2
	}
	kx = *(*int32)(unsafe.Add(a, uint32(q)))
	if kx == 2771273 {
		goto a3
	}
	ky = *(*int32)(unsafe.Add(a, uint32(q)))
	if ky == 704662861 {
		goto a4
	}
	kz = *(*int32)(unsafe.Add(a, uint32(q)))
	if kz == 1297239878 {
		goto a5
	}
	kA = *(*int32)(unsafe.Add(a, uint32(q)))
	if kA == 65536 {
		goto a6
	}
	f7 = s + 72
	m.StepsLeft = b - 1
	cc = Fn3131(m, e, f7, 8)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if cc != 8 {
		goto I
	}
	cd = q
	ce = 9629891
	f8 = 12
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if f9 == ga {
		goto a8
	}
	gc = f9 - ga
a9:
	if gc != 0 {
		goto I
	}
	f = 10
c:
	m.G0 = s + 80
	switch f {
	case 0:
		bG = l1
		bH = d
		bI = e
		goto o
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	case 8:
		goto bh
	case 9:
		goto bi
	case 10:
		goto J
	default:
	case 13:
		goto bj
	case 14:
		goto bk
	case 15:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	case 18:
		goto bo
	case 19:
		goto K
	case 20:
		goto bp
	}
	pz = 13428600
	pA = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if pA&4 != 0 {
		goto bq
	}
	jI = *(*int32)(unsafe.Add(a, _consts[6]))
	pE = *(*int32)(unsafe.Add(a, _consts[7]))
	jJ = jI + (pE|f)<<2
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if jK == -1 {
		goto u
	}
	bE = jK + jI
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if f == pF {
		goto bs
	}
bt:
	jJ = bE + 12
	goto br
an:
	bM = fo
	goto ao
bu:
	m.StepsLeft = b - 1
	kc = Fn785(m, aR, fp)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc == -1 {
		aP = d
		goto n
	}
	aS = aR + 8
	goto H
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(fo)))
	ka = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	if ka != 0 {
		goto bu
	}
	al = aR + 8
	goto aq
ar:
	fq = 0
	m.StepsLeft = b - 1
	ke = Fn3165(m, R+16, 8763226, 24, fq, fq)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	e = ke
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aP = d
	goto n
au:
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = am
	m.StepsLeft = b - 1
	Fn17415(m, 0, 8, 8936919, s - -64)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	f = i
	goto c
aw:
	bP = 1
	fu = fr - bP
	if fu != 0 {
		bN = bN + bP
		bO = bO + bP
		fr = fu
		goto av
	}
	fv = 0
	goto ax
ay:
	f = 1
	goto c
aA:
	bS = 1
	fz = fw - bS
	if fz != 0 {
		bQ = bQ + bS
		bR = bR + bS
		fw = fz
		goto az
	}
	fA = 0
	goto aB
aC:
	f = 2
	goto c
aE:
	bV = 1
	fE = fB - bV
	if fE != 0 {
		bT = bT + bV
		bU = bU + bV
		fB = fE
		goto aD
	}
	fF = 0
	goto aF
aG:
	m.StepsLeft = b - 1
	km = Fn3131(m, e, s+71, 5)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if km != 5 {
		goto bv
	}
	qd = *(*int64)(unsafe.Add(a, uint32(q)))
	if qd == 727905341920923785 {
		f = 3
		goto c
	}
	bW = 0
	m.StepsLeft = b - 1
	Fn17415(m, bW, 2, 8572336, bW)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	f = bW
	goto c
bv:
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	fG = 0
	m.StepsLeft = b - 1
	Fn17415(m, fG, 8, 8936919, s)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	f = fG
	goto c
aI:
	bZ = 1
	fK = fH - bZ
	if fK != 0 {
		bX = bX + bZ
		bY = bY + bZ
		fH = fK
		goto aH
	}
	fL = 0
	goto aJ
aK:
	f = 4
	goto c
aM:
	b2 = 1
	fP = fM - b2
	if fP != 0 {
		b0 = b0 + b2
		b1 = b1 + b2
		fM = fP
		goto aL
	}
	fQ = 0
	goto aN
aO:
	f = 13
	goto c
aQ:
	b5 = 1
	fU = fR - b5
	if fU != 0 {
		b3 = b3 + b5
		b4 = b4 + b5
		fR = fU
		goto aP
	}
	fV = 0
	goto aR
aS:
	f = 5
	goto c
aT:
	f = 6
	goto c
aV:
	b8 = 1
	fZ = fW - b8
	if fZ != 0 {
		b6 = b6 + b8
		b7 = b7 + b8
		fW = fZ
		goto aU
	}
	f0 = 0
	goto aW
aX:
	f = 9
	goto c
bw:
	kY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kY == 1346520407 {
		goto bx
	}
	gj = 0
by:
	f = gj
	goto c
aZ:
	cb = 1
	f5 = f2 - cb
	if f5 != 0 {
		b9 = b9 + cb
		ca = ca + cb
		f2 = f5
		goto aY
	}
	f6 = 0
	goto a0
a1:
	m.StepsLeft = b - 1
	kr = Fn3131(m, e, f1, 9)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if kr == 9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = am
	m.StepsLeft = b - 1
	Fn17415(m, 0, 8, 8936919, s+16)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	f = i
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = am
	m.StepsLeft = b - 1
	Fn17415(m, 0, 8, 8936919, s+48)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	f = i
	goto c
a3:
	f = 7
	goto c
a4:
	f = 8
	goto c
a5:
	f = 14
	goto c
a6:
	f = 17
	goto c
I:
	gd = 0
	m.StepsLeft = b - 1
	kC = Fn3144(m, e, gd, gd)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	kE = Fn2103(m, e)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if kE == 0 {
		goto L
	}
	f = 19
	goto c
a8:
	cf = 1
	gb = f8 - cf
	if gb != 0 {
		cd = cd + cf
		ce = ce + cf
		f8 = gb
		goto a7
	}
	gc = 0
	goto a9
L:
	if cc != 8 {
		goto M
	}
	kG = *(*int32)(unsafe.Add(a, uint32(f7)))
	if kG != 1887007846 {
		goto M
	}
	cg = 20
	kH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kH == 828795245 {
		f = cg
		goto c
	}
	ge = s + 76
	kI = *(*int32)(unsafe.Add(a, uint32(ge)))
	if kI == 1667851624 {
		f = cg
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	if kJ == 2020173160 {
		f = cg
		goto c
	}
M:
	m.StepsLeft = b - 1
	kK = Fn2109(m, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if kK != 0 {
		goto bz
	}
	if cc != 8 {
		goto bA
	}
	m.StepsLeft = b - 1
	kN = Fn2110(m, e, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN != 0 {
		goto bB
	}
	kP = *(*int32)(unsafe.Add(a, _consts[8]))
	kQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = 0
	S = kQ
	ch = kP
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch == 0 {
		goto bD
	}
	kR = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if kR&4 != 0 {
		goto bE
	}
	kS = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gg = aT
	gh = kS
	gi = S + 24
bF:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if kT != 0 {
		goto bG
	}
bH:
	aT = gg
	S = gi
	ch = ch - 1
	goto bC
bz:
	f = 15
	goto c
bA:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = am
	gf = 0
	m.StepsLeft = b - 1
	Fn17415(m, gf, 8, 8936919, s+32)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	f = gf
	goto c
bB:
	f = 16
	goto c
bD:
	f = 0
	goto c
bE:
	gg = aT + 1
	gh = aT
	gi = S + 16
	goto bF
bG:
	kU = *(*int32)(unsafe.Add(a, uint32(S)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	m.StepsLeft = b - 1
	kW = m.T0[kV].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW == 0 {
		f = gh
		goto c
	}
	goto bH
bx:
	gj = 18
	goto by
N:
	m.StepsLeft = b - 1
	qb = Fn3125(m, jU, 3)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	aP = jT
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 2
	jT = bH
	jU = bI
	goto N
b:
	if h == 0 {
		bG = g
		bH = j
		bI = n
		goto o
	}
	m.StepsLeft = b - 1
	pM = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = pM
	pO = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn730(m, g, 0, pO)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn730(m, g, 1, pQ)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn730(m, g, 2, k)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fd != 0 {
		goto bI
	}
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fe != 0 {
		goto bK
	}
bL:
	qo = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = qo
	jM = j + 16
	m.StepsLeft = b - 1
	pX = Fn885(m, jM, 41, 8933377, j)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn733(m, g, 3, jM)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
p:
	jN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if jN != 0 {
		goto bM
	}
bN:
	jO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if jO != 0 {
		goto bO
	}
bP:
	if l != 0 {
		goto bQ
	}
	if int32(base.Ui32(int32(2091007))>>(uint(k)%32))&1&base.B2i32(uint32(k) <= 20) == 0 {
		goto bR
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[9])))
	ff = p4
O:
	jQ = ff
bS:
	m.StepsLeft = b - 1
	Fn727(m, g, 8667137, 4, jQ)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jR != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn727(m, g, 8443740, 10, 8408365)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
bU:
	jS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jS != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn727(m, g, 8443728, 11, 8408365)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
P:
	m.StepsLeft = b - 1
	Fn4936(m, h)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	jT = j
	jU = n
	goto N
k:
	m.StepsLeft = b - 1
	Fn4936(m, aN)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	g = l1
	l = i
	h = aO
	j = d
	n = e
	k = f
	goto b
v:
	aN = a2
	aO = 0
	goto k
w:
	g = l1
	l = i
	h = 0
	j = d
	n = e
	k = f
	goto b
K:
	nf = m.G0
	L = nf - 112
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	ng = m.G0
	c = ng - 416
	m.G0 = c
	bb = L + 72
	if bb != 0 {
		goto bW
	}
bX:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 731
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = 730
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = L + 4
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = hx
	base.MemoryFill(m, c+8, hx, int32(296))
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hy = Fn2083(m, 0, c+312, -1, c+308, c+336)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if hy != 0 {
		r = hy
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+352))
	ni = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if ni == 1635018093 {
		goto bZ
	}
	m.StepsLeft = b - 1
	jC = Fn2084(m, c+312, hz)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	if jC == 0 {
		goto bY
	}
	r = jC
d:
	jE = 3
	if r == jE {
		goto b0
	}
	jF = jE
b1:
	if 3 <= uint32(r) {
		e6 = l1
		e7 = i
		e8 = d
		e9 = e
		fa = f
		fb = jF
		goto Q
	}
	e6 = l1
	e7 = i
	e8 = d
	e9 = e
	fa = f
	fb = 1
Q:
	m.G0 = c + 416
	if fb == 0 {
		goto b2
	}
	jG = 0
b3:
	m.G0 = L + 112
	g = e6
	l = e7
	h = jG
	j = e8
	n = e9
	k = fa
	goto b
bp:
	hw = 0
	m.StepsLeft = b - 1
	nd = Fn3144(m, e, hw, hw)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	if nd != 0 {
		bG = l1
		bH = d
		bI = e
		goto o
	}
	goto K
bo:
	ds = 0
	hk = d + 16
	m.StepsLeft = b - 1
	mY = Fn3131(m, e, hk, 18)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY != 18 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	dt = hk
	du = 9629911
	hl = 3
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if hm == hn {
		goto b5
	}
	hp = hm - hn
b6:
	if hp != 0 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	m0 = base.B2i32(U != 76)
	if base.B2i32(base.B2i32(U == 32)|base.B2i32(U == 88) == 0)&m0 != 0 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if U != 88 {
		goto b7
	}
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	hu = 16
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = m9 | na<<(uint(hu)%32) + hv
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+31)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	dw = nb | nc<<(uint(hu)%32) + hv
R:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dw
b8:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 8
	g = l1
	l = i
	h = V
	j = d
	n = e
	k = f
	goto b
bn:
	dq = 0
	m.StepsLeft = b - 1
	mP = Fn3131(m, e, d+16, 2)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if mP != 2 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if hc != 0 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hd = mR | hc<<8
	if hd == 0 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	dr = hd
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr <= 0 {
		goto S
	}
	he = 16
	m.StepsLeft = b - 1
	mT = Fn3131(m, e, d+he, he)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if mT != 16 {
		goto S
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	mV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if uint32(mV) <= uint32(hf) {
		goto ca
	}
cb:
	dr = dr - 1
	goto b9
bm:
	m.StepsLeft = b - 1
	mM = Fn2110(m, e, d+16)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = l1
	l = i
	h = mO
	j = d
	n = e
	k = f
	goto b
bl:
	m.StepsLeft = b - 1
	dp = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dp
	m.StepsLeft = b - 1
	mJ = Fn2109(m, e, d+16, 0)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if mJ != 0 {
		g = l1
		l = i
		h = dp
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, dp)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto w
bk:
	K = 0
	m.StepsLeft = b - 1
	mu = Fn3131(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if mu != 8 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	mw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mw != 1296190537 {
		goto cc
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	my = Fn3131(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my != 8 {
		goto w
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	g1 = mA << 24
	if g1 < 0 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	dn = g3 | (mB<<16 | mC<<8 | g1)
	if g3&1 != 0 {
		goto cd
	}
	do = dn
ce:
	g4 = 16711935
	if base.I32_rotr(g2, int32(24))&g4|base.I32_rotr(g2&g4, int32(8)) == 1112361028 {
		goto cf
	}
	m.StepsLeft = b - 1
	mG = Fn3144(m, e, do, 1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if mG == 0 {
		goto l
	}
	g = l1
	l = i
	h = K
	j = d
	n = e
	k = f
	goto b
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dl = Fn2117(m, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ml = Fn3131(m, e, d+16, 4)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if ml != 4 {
		goto x
	}
	if dl == 1 {
		goto w
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if mn != 1664249962 {
		goto cg
	}
	m.StepsLeft = b - 1
	mq = Fn3144(m, e, 3, 1)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g0 = Fn2116(m, e)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if g0 != 0 {
		g = l1
		l = i
		h = g0
		j = d
		n = e
		k = f
		goto b
	}
x:
	dm = 0
	m.StepsLeft = b - 1
	Fn17415(m, dm, 2, 8599059, dm)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	g = l1
	l = i
	h = dm
	j = d
	n = e
	k = f
	goto b
bi:
	m.StepsLeft = b - 1
	mi = Fn2116(m, e)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	g = l1
	l = i
	h = mi
	j = d
	n = e
	k = f
	goto b
bh:
	m.StepsLeft = b - 1
	mg = Fn2115(m, e, 1)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	g = l1
	l = i
	h = mg
	j = d
	n = e
	k = f
	goto b
bg:
	m.StepsLeft = b - 1
	me = Fn2115(m, e, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	g = l1
	l = i
	h = me
	j = d
	n = e
	k = f
	goto b
bf:
	dh = 0
	m.StepsLeft = b - 1
	l3 = Fn3144(m, e, 11, 1)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if l3 != 0 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	gW = 16
	m.StepsLeft = b - 1
	l5 = Fn3131(m, e, d+gW, gW)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 != 16 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ba == 12 {
		goto ch
	}
	if base.B2i32(ba&2147483631 != 108)&base.B2i32(65 <= uint32(ba))|base.B2i32(ba < 13) != 0 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	dj = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dj))) = mc
	gX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gY = gX >> 31
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = gX ^ gY - gY
	md = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	dk = dj
	gZ = md
ci:
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = gZ
	g = l1
	l = i
	h = dk
	j = d
	n = e
	k = f
	goto b
be:
	gR = 0
	m.StepsLeft = b - 1
	lV = Fn3144(m, e, 11, 1)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV != 0 {
		g = l1
		l = i
		h = gR
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	lX = Fn3131(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX != 8 {
		g = l1
		l = i
		h = gR
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	dg = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = 16711935
	gT = 8
	gU = 24
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = base.I32_rotr(gS&a9, gT) | base.I32_rotr(gS, gU)&a9
	gV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dg))) = base.I32_rotr(gV&a9, gT) | base.I32_rotr(gV, gU)&a9
	g = l1
	l = i
	h = dg
	j = d
	n = e
	k = f
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 64
	a1 = 0
	m.StepsLeft = b - 1
	ls = Fn3144(m, e, 5, 1)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls != 0 {
		g = l1
		l = i
		h = a1
		j = d
		n = e
		k = f
		goto b
	}
	gC = d + 16
	m.StepsLeft = b - 1
	lu = Fn3131(m, e, gC, 64)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu != 64 {
		g = l1
		l = i
		h = a1
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn4992(m, 1, 65)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lx = Fn2102(m, z, d+12, gC, 64)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	cM = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	cN = 0
	cP = 4
	cQ = 0
	av = cN
	cO = cP
	w = cQ
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 5 {
		goto cm
	}
	a5 = w + 5
	gJ = a5 + w
	if uint32(gJ) < uint32(a5) {
		goto cn
	}
	gK = gJ
co:
	cS = a5
	cU = w - 1
	cW = 0
	aw = cS
	cT = cU
	cV = cW
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw != gK {
		goto cq
	}
	a6 = 5
	gL = a6 + w
	if uint32(gL) < uint32(a6) {
		goto cr
	}
	gM = gL
cs:
	cY = a6
	c0 = w - 1
	c2 = 0
	ax = cY
	cZ = c0
	c1 = c2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != gM {
		goto cu
	}
	lR = base.I32_div_u_s(cV-c1, int32(20))
	*(*int32)(unsafe.Add(a, uint32(cM))) = lR
	a7 = w*3 + 5
	gN = a7 + w
	if uint32(gN) < uint32(a7) {
		goto cv
	}
	gO = gN
cw:
	c4 = a7
	c6 = w - 1
	c8 = 0
	ay = c4
	c5 = c6
	c7 = c8
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != gO {
		goto cy
	}
	a8 = w<<1 + 5
	gP = a8 + w
	if uint32(gP) < uint32(a8) {
		goto cz
	}
	gQ = gP
cA:
	da = a8
	dc = w - 1
	de = 0
	az = da
	db = dc
	dd = de
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != gQ {
		goto cC
	}
	lU = base.I32_div_u_s(c7-dd, int32(20))
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = lU
	aN = z
	aO = cM
	goto k
bd:
	gt = 0
	m.StepsLeft = b - 1
	lg = Fn3144(m, e, 5, 1)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg != 0 {
		g = l1
		l = i
		h = gt
		j = d
		n = e
		k = f
		goto b
	}
	T = d + 16
	m.StepsLeft = b - 1
	li = Fn3131(m, e, T, 32)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if li != 32 {
		g = l1
		l = i
		h = gt
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ci = 0
	ck = 4
	cl = 0
	ao = ci
	cj = ck
	v = cl
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 5 {
		goto cE
	}
	aX = v + 5
	gu = aX + v
	if uint32(gu) < uint32(aX) {
		goto cF
	}
	gv = gu
cG:
	cn = aX
	cp = v - 1
	cr = 0
	ap = cn
	co = cp
	cq = cr
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != gv {
		goto cI
	}
	aY = 5
	gw = aY + v
	if uint32(gw) < uint32(aY) {
		goto cJ
	}
	gx = gw
cK:
	ct = aY
	cv = v - 1
	cx = 0
	aq = ct
	cu = cv
	cw = cx
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq != gx {
		goto cM
	}
	lo = base.I32_div_u_s(cq-cw, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aW))) = lo
	aZ = v*3 + 5
	gy = aZ + v
	if uint32(gy) < uint32(aZ) {
		goto cN
	}
	gz = gy
cO:
	cz = aZ
	cB = v - 1
	cD = 0
	ar = cz
	cA = cB
	cC = cD
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != gz {
		goto cQ
	}
	a0 = v<<1 + 5
	gA = a0 + v
	if uint32(gA) < uint32(a0) {
		goto cR
	}
	gB = gA
cS:
	cF = a0
	cH = v - 1
	cJ = 0
	as = cF
	cG = cH
	cI = cJ
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != gB {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = 0
	lr = base.I32_div_u_s(cC-cI, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = lr
	g = l1
	l = i
	h = aW
	j = d
	n = e
	k = f
	goto b
bc:
	gn = 0
	m.StepsLeft = b - 1
	la = Fn3144(m, e, 8, 1)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	if la != 0 {
		g = l1
		l = i
		h = gn
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	lc = Fn3131(m, e, d+16, 9)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if uint32(lc) < 9 {
		g = l1
		l = i
		h = gn
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = lf
	gp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = 16711935
	gq = 8
	gr = 24
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.I32_rotr(gp&aV, gq) | base.I32_rotr(gp, gr)&aV
	gs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = base.I32_rotr(gs&aV, gq) | base.I32_rotr(gs, gr)&aV
	g = l1
	l = i
	h = aU
	j = d
	n = e
	k = f
	goto b
bb:
	if aS != 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	k8 = Fn2113(m, e, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	g = l1
	l = i
	h = k8
	j = d
	n = e
	k = f
	goto b
ba:
	gk = 0
	m.StepsLeft = b - 1
	kZ = Fn3144(m, e, 3, 1)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ != 0 {
		g = l1
		l = i
		h = gk
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	k1 = Fn3131(m, e, d+16, 5)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 != 5 {
		g = l1
		l = i
		h = gk
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = 3
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k4
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = k5
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	gm = 7
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = int32(uint32(base.I32_extend8_s(gl))>>(uint(gm)%32)) & (gl&gm + 1)
	g = l1
	l = i
	h = an
	j = d
	n = e
	k = f
	goto b
cV:
	m.StepsLeft = b - 1
	k6 = Fn2113(m, e, aS)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	g = l1
	l = i
	h = k6
	j = d
	n = e
	k = f
	goto b
cE:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ao)>>3)))))
	cm = 1
	ci = ao + cm
	ck = cj - cm
	cl = int32(int64(int32(uint32(ll)>>(uint((ao^-1)&7)%32))&cm<<(uint(cj)%32)) + int64(v))
	ao = ci
	cj = ck
	v = cl
	goto cD
cF:
	gv = aX
	goto cG
cI:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ap)>>3)))))
	cs = 1
	cn = ap + cs
	cp = co - cs
	cr = int32(int64(int32(uint32(lm)>>(uint((ap^-1)&7)%32))&cs<<(uint(co)%32)) + int64(cq))
	ap = cn
	co = cp
	cq = cr
	goto cH
cJ:
	gx = aY
	goto cK
cM:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(aq)>>3)))))
	cy = 1
	ct = aq + cy
	cv = cu - cy
	cx = int32(int64(int32(uint32(ln)>>(uint((aq^-1)&7)%32))&cy<<(uint(cu)%32)) + int64(cw))
	aq = ct
	cu = cv
	cw = cx
	goto cL
cN:
	gz = aZ
	goto cO
cQ:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ar)>>3)))))
	cE = 1
	cz = ar + cE
	cB = cA - cE
	cD = int32(int64(int32(uint32(lp)>>(uint((ar^-1)&7)%32))&cE<<(uint(cA)%32)) + int64(cC))
	ar = cz
	cA = cB
	cC = cD
	goto cP
cR:
	gB = a0
	goto cS
cU:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(as)>>3)))))
	cK = 1
	cF = as + cK
	cH = cG - cK
	cJ = int32(int64(int32(uint32(lq)>>(uint((as^-1)&7)%32))&cK<<(uint(cG)%32)) + int64(cI))
	as = cF
	cG = cH
	cI = cJ
	goto cT
cj:
	m.StepsLeft = b - 1
	lz = Fn3144(m, e, 8, 0)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	if lz != 0 {
		aN = z
		aO = a1
		goto k
	}
	m.StepsLeft = b - 1
	A = Fn3150(m, e, -1)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if A == 0 {
		aN = z
		aO = a1
		goto k
	}
	a2 = 0
	gD = 1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a3 = gD << 1
	if uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(a3))%32))) < uint32(gE) {
		goto cX
	}
	gF = a3 * gE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gF
	m.StepsLeft = b - 1
	at = Fn5001(m, a2, 1, gF, 0)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if at == 0 {
		goto cY
	}
	lH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	cL = Fn2102(m, at, d+8, A+16, lH)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if 32767 < a3 {
		au = at
		a4 = cL
		goto T
	}
	if cL == -5 {
		a2 = at
		gD = a3
		goto cW
	}
	au = at
	a4 = cL
T:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if lJ&64 != 0 {
		goto U
	}
	lK = *(*int32)(unsafe.Add(a, uint32(A)))
	gH = lK - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gH
	if gH != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4936(m, A)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
U:
	if a4 != 0 {
		goto V
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gI == 0 {
		goto V
	}
	base.MemoryCopy(m, z, au, gI)
V:
	if au != 0 {
		goto cZ
	}
c0:
	if a4 != 0 {
		aN = z
		aO = 0
		goto k
	}
	goto ck
cX:
	au = a2
	a4 = -4
	goto T
cY:
	m.StepsLeft = b - 1
	Fn4936(m, z)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if lE&64 != 0 {
		goto v
	}
	lF = *(*int32)(unsafe.Add(a, uint32(A)))
	gG = lF - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gG
	if gG != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4936(m, A)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto v
cZ:
	m.StepsLeft = b - 1
	Fn4936(m, au)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto c0
cm:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(av)>>3)))))
	cR = 1
	cN = av + cR
	cP = cO - cR
	cQ = int32(int64(int32(uint32(lO)>>(uint((av^-1)&7)%32))&cR<<(uint(cO)%32)) + int64(w))
	av = cN
	cO = cP
	w = cQ
	goto cl
cn:
	gK = a5
	goto co
cq:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(aw)>>3)))))
	cX = 1
	cS = aw + cX
	cU = cT - cX
	cW = int32(int64(int32(uint32(lP)>>(uint((aw^-1)&7)%32))&cX<<(uint(cT)%32)) + int64(cV))
	aw = cS
	cT = cU
	cV = cW
	goto cp
cr:
	gM = a6
	goto cs
cu:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(ax)>>3)))))
	c3 = 1
	cY = ax + c3
	c0 = cZ - c3
	c2 = int32(int64(int32(uint32(lQ)>>(uint((ax^-1)&7)%32))&c3<<(uint(cZ)%32)) + int64(c1))
	ax = cY
	cZ = c0
	c1 = c2
	goto ct
cv:
	gO = a7
	goto cw
cy:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(ay)>>3)))))
	c9 = 1
	c4 = ay + c9
	c6 = c5 - c9
	c8 = int32(int64(int32(uint32(lS)>>(uint((ay^-1)&7)%32))&c9<<(uint(c5)%32)) + int64(c7))
	ay = c4
	c5 = c6
	c7 = c8
	goto cx
cz:
	gQ = a8
	goto cA
cC:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(az)>>3)))))
	df = 1
	da = az + df
	dc = db - df
	de = int32(int64(int32(uint32(lT)>>(uint((az^-1)&7)%32))&df<<(uint(db)%32)) + int64(dd))
	az = da
	db = dc
	dd = de
	goto cB
ch:
	m.StepsLeft = b - 1
	di = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l8
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = l9
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	dk = di
	gZ = ma
	goto ci
cg:
	if dl <= 0 {
		goto x
	}
	m.StepsLeft = b - 1
	mo = Fn3144(m, e, dl-8, 1)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if mo == 0 {
		goto J
	}
	goto x
cc:
	mx = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if mx != 541934160 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	goto l
cd:
	if dn == 2147483647 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	do = dn + 1
	goto ce
cf:
	if uint32(do) < 9 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	mD = Fn3131(m, e, d+16, 9)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	if mD != 9 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	g6 = 8
	g7 = base.I32_extend16_s(g5<<(uint(g6)%32) | int32(uint32(g5)>>(uint(g6)%32)))
	if g7 <= 0 {
		goto l
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	g9 = 8
	ha = base.I32_extend16_s(g8<<(uint(g9)%32) | int32(uint32(g8)>>(uint(g9)%32)))
	if ha <= 0 {
		goto l
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if 31 < uint32((hb-1)&255) {
		goto l
	}
	m.StepsLeft = b - 1
	aA = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = hb
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(aA))) = g7
	g = l1
	l = i
	h = aA
	j = d
	n = e
	k = f
	goto b
c1:
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if hg != 0 {
		goto c2
	}
	hh = 256
c3:
	*(*int32)(unsafe.Add(a, uint32(F))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if hi != 0 {
		goto c4
	}
	hj = 256
c5:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = hj
	g = l1
	l = i
	h = F
	j = d
	n = e
	k = f
	goto b
S:
	goto c1
ca:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(F))) = mW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = hf
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = mX
	goto cb
c2:
	hh = hg
	goto c3
c4:
	hj = hi
	goto c5
b5:
	dv = 1
	ho = hl - dv
	if ho != 0 {
		dt = dt + dv
		du = du + dv
		hl = ho
		goto b4
	}
	hp = 0
	goto b6
b7:
	if U == 76 {
		m6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
		hs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
		ht = 1
		*(*int32)(unsafe.Add(a, uint32(V))) = m6 | hs&63<<8 + ht
		m7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
		m8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
		dw = m7<<2 | int32(uint32(hs)>>6) | m8&15<<10 + ht
		goto R
	}
	if U != 32 {
		goto b8
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	hq = 63
	hr = 8
	*(*int32)(unsafe.Add(a, uint32(V))) = m2 | m3&hq<<(uint(hr)%32)
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	dw = m4 | m5&hq<<(uint(hr)%32)
	goto R
bW:
	base.MemoryFill(m, bb, int32(0), int32(40))
	goto bX
W:
	r = 2
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(x)
	r = y
	goto d
m:
	y = 2
	goto e
f:
	jD = 0
	if base.B2i32(bb == jD)|D == jD {
		goto c6
	}
	if D != 0 {
		r = D
		goto d
	}
c7:
	e6 = l1
	e7 = i
	e8 = d
	e9 = e
	fa = f
	fb = 0
	goto Q
X:
	D = 0
	goto f
c8:
	D = 2
	goto f
Y:
	goto c8
bZ:
	hA = c + 273
	bc = hz
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hB = Fn2083(m, 1, c+312, bc, c+308, c+356)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if hB != 0 {
		r = hB
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if bd != 1717924457 {
		goto da
	}
	oX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(oX)
	oY = *(*int32)(unsafe.Add(a, uint32(c)+372))
	bz = oY
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	jf = Fn2083(m, 2, c+312, bz, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	if jf != 0 {
		bD = jf
		goto y
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if o0 == 1735223652 {
		goto dc
	}
	ps = *(*int32)(unsafe.Add(a, uint32(c)+412))
	m.StepsLeft = b - 1
	jz = Fn2084(m, c+312, ps)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	if jz != 0 {
		bD = jz
		goto y
	}
dd:
	pu = *(*int32)(unsafe.Add(a, uint32(c)+396))
	bz = bz - pu
	goto db
de:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if pw != 0 {
		goto df
	}
	jB = 4
dg:
	r = jB
	goto d
g:
	pv = *(*int32)(unsafe.Add(a, uint32(c)+356))
	jA = bc - pv
	if jA != 0 {
		bc = jA
		goto c9
	}
	goto de
da:
	if bd != 1718511977 {
		goto dh
	}
	oy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(oy)
	iS = 4
	iT = *(*int32)(unsafe.Add(a, uint32(c)+372))
	oz = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if oz != 0 {
		goto di
	}
	ai = 2
dj:
	if uint32(iT) < uint32(ai) {
		r = iS
		goto d
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	iU = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, oA, ai)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if iU == 0 {
		goto W
	}
	qi = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qi + base.I64_extend_i32_u(ai)
	eD = iU
	eE = ai
	eF = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eE != 0 {
		goto dl
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	eG = iT - ai
	I = oF
	J = oE
	iW = eF + 1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = iW - 1
	if iX != 0 {
		goto dn
	}
	jd = I
	je = J
do:
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(je)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jd)
	goto g
dh:
	if bd != 1886548073 {
		goto dp
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+372))
	dz = np
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hF = Fn2083(m, 2, c+312, dz, c+308, c+376)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if hF != 0 {
		bw = hF
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+392))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if hG != 1634562153 {
		goto dr
	}
	is = 4
	if uint32(W) < uint32(is) {
		D = is
		goto f
	}
	ei = 2
	ej = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	it = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, 4)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if it == 0 {
		D = ei
		goto f
	}
	iu = 4
	el = it
	em = iu
	en = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if em != 0 {
		goto dt
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if nX != 0 {
		goto du
	}
	aC = 2
dv:
	nY = *(*int32)(unsafe.Add(a, uint32(c)+388))
	iw = 1
	bo = nY & iw
	eo = aC | iw
	if bo != 0 {
		goto dw
	}
	ix = -129
dx:
	qh = *(*int64)(unsafe.Add(a, uint32(c)+328))
	aD = bo + 1
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+109)))
	aE = iu
	ep = nZ
	aF = n0
	bp = 0
	bJ = qh + 4
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == en {
		goto dz
	}
	if base.B2i32(bp == 32)|base.B2i32(31 < uint32(aF&255)) != 0 {
		goto dA
	}
	eq = aE + eo
	if uint32(W) < uint32(eq) {
		goto Z
	}
	m.StepsLeft = b - 1
	er = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, eo)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	if er == 0 {
		D = ei
		goto f
	}
	es = er
	et = aC
	bq = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et != 0 {
		goto dC
	}
	eu = er + aC
	ev = 1
	br = 0
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ev != 0 {
		goto dE
	}
	bs = 0
	ew = ep
	bt = eq
	ac = aF
	aQ = bJ + base.I64_extend_i32_u(eo)
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs != br {
		goto dG
	}
	aE = br*aD + eq
	ep = ew
	aF = ac
	bp = bp + 1
	bJ = aQ
	goto dy
dH:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+372))
	m.StepsLeft = b - 1
	iR = Fn2084(m, c+312, ow)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if iR != 0 {
		r = iR
		goto d
	}
	goto g
dI:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jV
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(be)
	ot = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ot)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(N)
	ou = *(*int32)(unsafe.Add(a, uint32(c)+372))
	m.StepsLeft = b - 1
	iQ = Fn2084(m, c+312, ou-N)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if iQ != 0 {
		r = iQ
		goto d
	}
	goto g
dp:
	if bd != 1836345712 {
		goto dH
	}
	hC = 4
	nk = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if nk != 0 {
		goto dJ
	}
	N = 2
dK:
	if uint32(bc) < uint32(N) {
		r = hC
		goto d
	}
	jV = *(*int64)(unsafe.Add(a, uint32(c)+328))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nm = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	hD = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, nl, N)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	if hD == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jV + base.I64_extend_i32_u(N)
	dx = hD
	dy = N
	be = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy != 0 {
		goto dM
	}
	if uint32(be) <= 255 {
		goto dI
	}
	r = 3
	goto d
dJ:
	N = hC
	goto dK
dM:
	hE = 1
	no = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	dx = dx + hE
	dy = dy - hE
	be = no | be<<8
	goto dL
q:
	os = *(*int32)(unsafe.Add(a, uint32(c)+376))
	iP = dz - os
	if iP != 0 {
		dz = iP
		goto dq
	}
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ah)
	if P != 1 {
		r = P
		goto d
	}
	goto q
Z:
	D = 4
	goto f
z:
	if bw != 1 {
		r = bw
		goto d
	}
	goto g
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bv)
	o = c + 8
	ad = 1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if n8 == 0 {
		O = ad
		goto i
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+166)))
	if n9 == 0 {
		O = ad
		goto i
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+264)))
	if oa == 0 {
		O = ad
		goto i
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+49)))
	if eA == 0 {
		goto aa
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(o)+52)))
	aG = c + 61
	eB = ob
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 0 {
		goto aa
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	if oc != eA {
		goto ab
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(aG+2))))
	if od != 1 {
		goto ab
	}
	oe = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(oe)
	of = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(of)
aa:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if og != 0 {
		goto A
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if iK == 0 {
		goto ac
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+101)))
	eC = c + 109
	iL = oh + 1
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = iL - 1
	if iM == 0 {
		goto ac
	}
	iN = eC + 2
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(eC+1))))
	if oi != iK {
		eC = iN
		iL = iM
		goto dO
	}
	oj = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(oj)
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(ok)
A:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	m.StepsLeft = b - 1
	oo = Fn2088(m, o, on, 0)
	a = m.M
	b = m.StepsLeft
	if oo != 0 {
		O = ad
		goto i
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if op != 0 {
		goto dP
	}
dQ:
	O = 0
i:
	if O == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	iO = Fn2084(m, c+312, W-bu)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if iO == 0 {
		goto q
	}
	bw = iO
	goto z
dA:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(aF)
	bu = aE
	bv = 1
	goto r
dz:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(aF)
	bu = aE
	bv = ep
	goto r
dR:
	m.StepsLeft = b - 1
	iJ = Fn2084(m, c+312, W)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if iJ != 0 {
		bw = iJ
		goto z
	}
	goto q
dr:
	if hG != 1868787817 {
		goto dR
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+174)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = nt
	u = nr
	B = 1
	t = nu
	dA = W
	x = ns
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hH = Fn2083(m, 3, c+312, dA, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if hH != 0 {
		ae = E
		P = hH
		af = u
		ag = t
		ah = x
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+412))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bf != 1127315041 {
		goto dT
	}
	h0 = 4
	if uint32(C) < 3 {
		y = h0
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	h1 = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, nK, 3)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if h1 == 0 {
		goto m
	}
	qg = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qg + 3
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+2)))
	if bi&96 == 32 {
		y = h0
		goto e
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if base.B2i32(7 < uint32(dW))|base.B2i32(255 < uint32(B)) == 0 {
		goto dU
	}
	dY = 1
dV:
	m.StepsLeft = b - 1
	h6 = Fn2084(m, c+312, C-3)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if h6 != 0 {
		ae = dY
		P = h6
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = dY
	Z = u
	aa = t
	ab = x
s:
	nU = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ir = dA - nU
	if ir != 0 {
		E = Y
		u = Z
		B = B + 1
		t = aa
		dA = ir
		x = ab
		goto dS
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ab)
	goto q
dW:
	m.StepsLeft = b - 1
	iq = Fn2084(m, c+312, C)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if iq != 0 {
		ae = E
		P = iq
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = E
	Z = u
	aa = t
	ab = x
	goto s
dX:
	if uint32(C) < 29 {
		bm = 0
		bn = t
		goto B
	}
	h7 = 2
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	bj = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, h8, 29)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if bj == 0 {
		y = h7
		goto e
	}
	jW = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jW + 29
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if base.B2i32(dZ == 0)|base.B2i32(dZ != ia) != 0 {
		d3 = dZ
		d4 = ia
		goto ad
	}
	d0 = bj + 1
	d1 = 8545869
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if bk == 0 {
		d3 = bk
		d4 = d2
		goto ad
	}
	ib = 1
	if bk == d2 {
		d0 = d0 + ib
		d1 = d1 + ib
		goto dY
	}
	d3 = bk
	d4 = d2
ad:
	if d3-d4 == 0 {
		goto dZ
	}
	ie = -29
	if uint32(C) < 44 {
		bm = ie
		bn = t
		goto B
	}
	d5 = bj
	d6 = 8772713
	ig = 29
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if ih == ii {
		goto d1
	}
	ik = ih - ii
d2:
	if ik != 0 {
		bm = ie
		bn = t
		goto B
	}
	m.StepsLeft = b - 1
	d8 = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, h8, 15)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if d8 == 0 {
		y = h7
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jW + 44
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	il = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if base.B2i32(d9 == 0)|base.B2i32(d9 != il) != 0 {
		ed = d9
		ee = il
		goto ae
	}
	ea = d8 + 1
	eb = 8772743
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if bl == 0 {
		ed = bl
		ee = ec
		goto ae
	}
	im = 1
	if bl == ec {
		ea = ea + im
		eb = eb + im
		goto d3
	}
	ed = bl
	ee = ec
ae:
	if ed-ee != 0 {
		goto d4
	}
	in = 1
d5:
	bm = -44
	bn = in
B:
	ef = E
	io = bm
	eg = bn
	eh = x
d6:
	m.StepsLeft = b - 1
	ip = Fn2084(m, c+312, io+C)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	if ip == 0 {
		Y = ef
		Z = u
		aa = eg
		ab = eh
		goto s
	}
	ae = ef
	P = ip
	af = u
	ag = eg
	ah = eh
	goto h
dT:
	if bf == 1131967841 {
		goto dX
	}
	if bf != 1769498992 {
		goto d7
	}
	aB = 4
	if C == 0 {
		y = aB
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	hQ = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if hQ == 0 {
		goto m
	}
	qf = *(*int64)(unsafe.Add(a, uint32(c)+328))
	dL = hQ
	dM = 1
	H = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM != 0 {
		goto d9
	}
	if H == 0 {
		y = aB
		goto e
	}
	hS = H + 1
	if uint32(C) < uint32(hS) {
		y = aB
		goto e
	}
	m.StepsLeft = b - 1
	hT = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if hT == 0 {
		goto m
	}
	dN = hT
	dO = 1
	X = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO != 0 {
		goto eb
	}
	if X == 0 {
		y = aB
		goto e
	}
	hV = 1
	dP = hV
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP == H {
		goto ed
	}
	m.StepsLeft = b - 1
	hW = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if hW == 0 {
		goto m
	}
	dQ = hW
	dR = 1
	dS = 0
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dR != 0 {
		goto ef
	}
	if dS != X {
		y = aB
		goto e
	}
	hY = dP + 1
	if hY != 34 {
		dP = hY
		goto ec
	}
	y = 3
	goto e
d7:
	if bf != 1701868393 {
		goto dW
	}
	if uint32(C) < 8 {
		goto eg
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	dB = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, nw, 8)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if dB == 0 {
		goto m
	}
	qe = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qe + 8
	hI = 4
	dC = dB
	dD = hI
	bg = 0
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dD != 0 {
		goto ei
	}
	hK = 0
	hL = 4
	dE = dB + hL
	dF = hL
	bh = hK
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF != 0 {
		goto ek
	}
	if base.B2i32(bg == hK)|base.B2i32(bh == 0) != 0 {
		y = hI
		goto e
	}
	hN = 255
	hO = u & hN
	if base.B2i32(7 < uint32(hO))|base.B2i32(uint32(hN) < uint32(B)) == 0 {
		goto el
	}
	dH = 1
	dI = u
em:
	m.StepsLeft = b - 1
	hP = Fn2084(m, c+312, C-8)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if hP != 0 {
		ae = dH
		P = hP
		af = dI
		ag = t
		ah = x
		goto h
	}
	Y = dH
	Z = dI
	aa = t
	ab = x
	goto s
eg:
	y = 4
	goto e
ei:
	hJ = 1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dC = dC + hJ
	dD = dD - hJ
	bg = nz | bg<<8
	goto eh
ek:
	hM = 1
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dE = dE + hM
	dF = dF - hM
	bh = nA | bh<<8
	goto ej
el:
	dG = c + 176 + hO*12
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bg
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(B)
	dH = E
	dI = u + 1
	goto em
d9:
	hR = 1
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	dL = dL + hR
	dM = dM - hR
	H = nD | H<<8
	goto d8
eb:
	hU = 1
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dN = dN + hU
	dO = dO - hU
	X = nF | X<<8
	goto ea
ed:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qf + base.I64_extend_i32_u(H-hV) + 2
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if base.B2i32(7 < uint32(dT))|base.B2i32(255 < uint32(B|H|X)) == 0 {
		goto en
	}
	dV = 1
eo:
	m.StepsLeft = b - 1
	hZ = Fn2084(m, c+312, C-hS)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if hZ != 0 {
		ae = dV
		P = hZ
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = dV
	Z = u
	aa = t
	ab = x
	goto s
ef:
	hX = 1
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	dQ = dQ + hX
	dR = dR - hX
	dS = nH | dS<<8
	goto ee
en:
	dU = hA + dT*3
	*(*uint8)(unsafe.Add(a, uint32(dU)+2)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(dU)+1)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(B)
	nI = dT + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(nI)
	dV = E
	goto eo
dU:
	h2 = 3
	dX = hA + dW*h2
	if bi&16 != 0 {
		goto ep
	}
	h3 = h2
eq:
	*(*uint8)(unsafe.Add(a, uint32(dX)+2)) = uint8(h3)
	if bi&32 != 0 {
		goto er
	}
	h4 = 10
es:
	if bi&64 != 0 {
		goto et
	}
	h5 = 8
eu:
	*(*uint8)(unsafe.Add(a, uint32(dX)+1)) = uint8(h5)
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(B)
	nN = dW + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(nN)
	dY = E
	goto dV
ep:
	h3 = 1
	goto eq
er:
	h4 = 12
	goto es
et:
	h5 = h4
	goto eu
dZ:
	nQ = base.B2i32(uint32(B) < 256)
	if uint32(B) < 256 {
		goto ev
	}
	ic = 1
ew:
	if uint32(B) < 256 {
		goto ex
	}
	id = x
ey:
	ef = ic
	io = -29
	eg = t
	eh = id
	goto d6
ev:
	ic = E
	goto ew
ex:
	id = B
	goto ey
d1:
	d7 = 1
	ij = ig - d7
	if ij != 0 {
		d5 = d5 + d7
		d6 = d6 + d7
		ig = ij
		goto d0
	}
	ik = 0
	goto d2
d4:
	in = t
	goto d5
dt:
	iv = 1
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	el = el + iv
	em = em - iv
	en = nW | en<<8
	goto ds
du:
	aC = 4
	goto dv
dw:
	ix = -32769
	goto dx
dC:
	iy = 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	es = es + iy
	et = et - iy
	bq = n2 | bq<<8
	goto dB
dE:
	iz = 1
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	eu = eu + iz
	ev = ev - iz
	br = n3 | br<<8
	goto dD
af:
	bs = bs + 1
	ew = iH
	bt = bt + aD
	ac = iI
	aQ = base.I64_extend_i32_u(aD) + aQ
	goto dF
ez:
	iH = 1
	iI = ac
	goto af
eA:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aQ
	n6 = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(n6)
	bu = bt
	bv = 1
	goto r
eB:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(ac)
	bu = aE + (aC | bo<<5 + 33)
	bv = 1
	goto r
dG:
	if bs == 32 {
		goto eB
	}
	iA = ac & 255
	if 31 < uint32(iA) {
		goto eA
	}
	if uint32(W) < uint32(bt+bo+1) {
		goto Z
	}
	m.StepsLeft = b - 1
	iB = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, aD)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	if iB == 0 {
		D = ei
		goto f
	}
	ex = iB
	ey = aD
	ez = 0
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ey != 0 {
		goto eD
	}
	iD = ez & ix
	iE = 255
	if base.B2i32(uint32(iE) < uint32(iD))|base.B2i32(uint32(iE) < uint32(bq)) != 0 {
		goto ez
	}
	iF = 1
	iG = c + 110 + iA<<(uint(iF)%32)
	*(*uint8)(unsafe.Add(a, uint32(iG)+1)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(iD)
	iH = ew
	iI = ac + iF
	goto af
eD:
	iC = 1
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	ex = ex + iC
	ey = ey - iC
	ez = n5 | ez<<8
	goto eC
ab:
	aG = aG + 3
	eB = eB - 1
	goto dN
ac:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(o)+50)))
	if ol == 0 {
		O = ad
		goto i
	}
	if eA == 0 {
		goto A
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(o)+51)))
	if om == 0 {
		O = ad
		goto i
	}
	goto A
dP:
	oq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = oq + 1
	goto dQ
di:
	ai = iS
	goto dj
dl:
	iV = 1
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eD = eD + iV
	eE = eE - iV
	eF = oD | eF<<8
	goto dk
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bx)
	if aI != 1 {
		r = aI
		goto d
	}
	goto g
C:
	r = eP
	goto d
dn:
	eH = c + 312
	m.StepsLeft = b - 1
	iY = Fn2083(m, 2, eH, eG, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	if iY != 0 {
		aI = iY
		bx = I
		by = J
		goto t
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if oH == 1701211753 {
		goto eE
	}
	oU = *(*int32)(unsafe.Add(a, uint32(c)+412))
	m.StepsLeft = b - 1
	jb = Fn2084(m, c+312, oU)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if jb != 0 {
		aI = jb
		bx = I
		by = J
		goto t
	}
	eN = I
	eO = J
eF:
	oW = *(*int32)(unsafe.Add(a, uint32(c)+396))
	jc = eG - oW
	if jc != 0 {
		eG = jc
		I = eN
		J = eO
		iW = iX
		goto dm
	}
	jd = eN
	je = eO
	goto do
eE:
	iZ = 4
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	i1 = 2
	oI = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oI == i1 {
		goto eG
	}
	aH = iZ
eH:
	i2 = aH + 6
	if uint32(i0) < uint32(i2) {
		eP = iZ
		goto C
	}
	i3 = 2
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oK = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	i4 = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, oJ, aH)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	if i4 == 0 {
		eP = i3
		goto C
	}
	qj = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qj + base.I64_extend_i32_u(aH)
	eI = i4
	eJ = aH
	aj = 0
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ != 0 {
		goto eJ
	}
	m.StepsLeft = b - 1
	i6 = Fn2084(m, eH, 2)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if i6 != 0 {
		aI = i6
		bx = I
		by = J
		goto t
	}
	oO = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oP = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	i7 = m.T0[oP].(func(*base.Module, int32, int32) int32)(m, oO, 4)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	if i7 == 0 {
		eP = i3
		goto C
	}
	qk = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qk + 4
	oR = base.B2i32(uint32(aj) < 256)
	if uint32(aj) < 256 {
		goto eK
	}
	i8 = 1
eL:
	eK = *(*int32)(unsafe.Add(a, uint32(i7)))
	oS = base.B2i32(eK == 1885433204)
	if eK == 1885433204 {
		goto eM
	}
	eL = I
eN:
	if uint32(aj) < 256 {
		goto eO
	}
	i9 = J
eP:
	if eK == 1885433204 {
		goto eQ
	}
	eM = J
eR:
	m.StepsLeft = b - 1
	ja = Fn2084(m, eH, i0-i2)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if ja == 0 {
		eN = eL
		eO = eM
		goto eF
	}
	aI = ja
	bx = eL
	by = eM
	goto t
eG:
	aH = i1
	goto eH
eJ:
	i5 = 1
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	eI = eI + i5
	eJ = eJ - i5
	aj = oM | aj<<8
	goto eI
eK:
	i8 = I
	goto eL
eM:
	eL = i8
	goto eN
eO:
	i9 = aj
	goto eP
eQ:
	eM = i9
	goto eR
eS:
	if bD != 1 {
		r = bD
		goto d
	}
	goto g
y:
	goto eS
dc:
	eQ = 4
	eR = *(*int32)(unsafe.Add(a, uint32(c)+412))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if bA != 0 {
		goto eT
	}
	G = 2
eU:
	eS = G + 2
	if uint32(eR) < uint32(eS) {
		D = eQ
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+312))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	eT = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, jg, eS)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if eT == 0 {
		goto Y
	}
	if bA != 0 {
		goto eV
	}
	ji = -36
eW:
	eU = eT
	eV = G
	bB = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eV != 0 {
		goto eY
	}
	eW = eT + G
	eX = 2
	aJ = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eX != 0 {
		goto e0
	}
	if bA != 0 {
		goto e1
	}
	jX = 1
e2:
	if bA != 0 {
		goto e3
	}
	jl = 1
e4:
	jm = 2
	ql = *(*int64)(unsafe.Add(a, uint32(c)+328))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aK = 0
	eY = G<<1 + jm
	aL = o5
	eZ = o4
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == aJ {
		goto e6
	}
	if aK != 16 {
		goto e7
	}
	jn = ji
	jo = 1
	jY = base.I64_extend_i32_u(G << 4)
e8:
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jo)
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jY + (ql + base.I64_extend_i32_u(eS))
	p = c + 8
	ak = 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if o6 == 0 {
		Q = ak
		goto j
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+166)))
	if o7 == 0 {
		Q = ak
		goto j
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+264)))
	if o8 == 0 {
		Q = ak
		goto j
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+49)))
	if e0 == 0 {
		goto ag
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+52)))
	aM = c + 61
	e1 = o9
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e1 == 0 {
		goto ag
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	if pa != e0 {
		goto ah
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2))))
	if pb != 1 {
		goto ah
	}
	pc = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(pc)
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(p)+25)) = uint8(pd)
ag:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if pe != 0 {
		goto D
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if jp == 0 {
		goto ai
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+101)))
	e2 = c + 109
	jq = pf + 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = jq - 1
	if jr == 0 {
		goto ai
	}
	js = e2 + 2
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(e2+1))))
	if pg != jp {
		e2 = js
		jq = jr
		goto fa
	}
	ph = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(ph)
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	*(*uint8)(unsafe.Add(a, uint32(p)+25)) = uint8(pi)
D:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	m.StepsLeft = b - 1
	pm = Fn2088(m, p, pl, 0)
	a = m.M
	b = m.StepsLeft
	if pm != 0 {
		Q = ak
		goto j
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if pn != 0 {
		goto fb
	}
fc:
	Q = 0
j:
	if Q == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	jt = Fn2084(m, c+312, jn+eR)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if jt == 0 {
		goto dd
	}
	bD = jt
	goto y
eT:
	G = eQ
	goto eU
eV:
	ji = -70
	goto eW
eY:
	jj = 1
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	eU = eU + jj
	eV = eV - jj
	bB = o2 | bB<<8
	goto eX
e0:
	jk = 1
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	eW = eW + jk
	eX = eX - jk
	aJ = o3 | aJ<<8
	goto eZ
e1:
	jX = 2
	goto e2
e3:
	jl = 2
	goto e4
e7:
	if uint32(eR) < uint32(eY) {
		D = eQ
		goto f
	}
	m.StepsLeft = b - 1
	ju = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, jg, G)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	if ju == 0 {
		goto Y
	}
	e3 = ju
	e4 = G
	bC = 0
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e4 != 0 {
		goto fe
	}
	if base.B2i32(255 < uint32(bB))|base.B2i32(255 < uint32(bC)) != 0 {
		goto aj
	}
	jw = aL & 255
	if 15 < uint32(jw) {
		goto aj
	}
	e5 = c + 61 + jw*3
	*(*uint8)(unsafe.Add(a, uint32(e5)+2)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e5)+1)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(bC)
	jx = aL + 1
	jy = eZ
ff:
	aK = aK + 1
	eY = eY + G
	aL = jx
	eZ = jy
	goto e5
e6:
	jn = (aJ^-1)<<(uint(jl)%32) - jm
	jo = eZ
	jY = base.I64_extend_i32_u(aJ) << (uint(jX) % 64)
	goto e8
ah:
	aM = aM + 3
	e1 = e1 - 1
	goto e9
ai:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+50)))
	if pj == 0 {
		Q = ak
		goto j
	}
	if e0 == 0 {
		goto D
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+51)))
	if pk == 0 {
		Q = ak
		goto j
	}
	goto D
fb:
	po = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = po + 1
	goto fc
aj:
	jx = aL
	jy = 1
	goto ff
fe:
	jv = 1
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	e3 = e3 + jv
	e4 = e4 - jv
	bC = pr | bC<<8
	goto fd
df:
	jB = 3
	goto dg
c6:
	base.MemoryCopy(m, bb, c+16, int32(40))
	goto c7
b0:
	jF = 2
	goto b1
b2:
	m.StepsLeft = b - 1
	fc = Fn4992(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	qm = *(*int64)(unsafe.Add(a, uint32(L)+72))
	*(*int64)(unsafe.Add(a, uint32(fc))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(L)+80))
	*(*int64)(unsafe.Add(a, uint32(fc)+16)) = qn
	jG = fc
	goto b3
fg:
	if bF == 0 {
		bG = l1
		bH = d
		bI = e
		goto o
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bF)))
	pH = *(*int32)(unsafe.Add(a, uint32(jL)+16))
	m.StepsLeft = b - 1
	pI = m.T0[pH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(jL)))
	g = l1
	l = pK
	h = pI
	j = d
	n = e
	k = f
	goto b
E:
	goto fg
u:
	bF = 0
	goto E
bq:
	pB = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(pB) <= uint32(f) {
		goto u
	}
	pC = *(*int32)(unsafe.Add(a, _consts[6]))
	jH = pC + f<<4
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+8)))
	if pD != 0 {
		bF = jH
		goto E
	}
	goto u
bs:
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if pG == 0 {
		bF = bE
		goto E
	}
	goto bt
bI:
	pT = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if pT != 2 {
		goto p
	}
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+16)))
	if pU != 30832 {
		goto p
	}
	goto bJ
bK:
	pV = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if pV != 2 {
		goto p
	}
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(fe)+16)))
	if pW != 30832 {
		goto p
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn722(m, g, 8466905, 4, jN)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn722(m, g, 8484837, 8, jO)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto bP
bQ:
	jQ = l
	goto bS
bR:
	m.StepsLeft = b - 1
	jP = Fn4580(m, 13428600, k)
	a = m.M
	b = m.StepsLeft
	if jP != 0 {
		p2 = *(*int32)(unsafe.Add(a, uint32(jP)))
		p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
		ff = p3
		goto O
	}
	ff = 8593036
	goto O
bT:
	m.StepsLeft = b - 1
	Fn726(m, g, 8443740, 10, jR)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn726(m, g, 8443728, 11, jS)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto P
	goto P
}
func Fn2840(m *base.Module, l0 int32, l1 int32) {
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
	c2 = Fn690(m, b2, c1)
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
	Fn673(m, c8, c9, 0, db, da)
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
	bu = Fn4989(m, b, 1, b0, 24)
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
	gd = Fn4984(m, dh&-8+24)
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
	gb = Fn4984(m, df&-8+24)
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
	Fn672(m, c0, 2)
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
	f6 = Fn697(m, b3, D+12, c4)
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
	Fn680(m, 2, 8890548, 0)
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
	bA = Fn4989(m, j, dl, dl, 24)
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
	bB = Fn4989(m, j, 1, do, 24)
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
	bD = Fn4989(m, j, 1, dr, 24)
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
	bF = Fn4989(m, j, 1, du, 24)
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
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bH&127)+uint32(_consts[12]))))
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
	bI = Fn4989(m, j, 1, dy, 24)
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
	bK = Fn4989(m, j, 1, dC, 24)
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
	bM = Fn4989(m, j, 1, dF, 24)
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
	bO = Fn4989(m, j, 1, dI, 24)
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
	bs = Fn4989(m, b, fQ, aq, 24)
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
	bq = Fn4989(m, b, fM, ap, 24)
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
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cR&127)+uint32(_consts[12]))))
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
	bo = Fn4989(m, b, fI, ao, 24)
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
	bm = Fn4989(m, b, 1, H, 24)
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
	bn = Fn4989(m, u, 1, I, 24)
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
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cO&127)+uint32(_consts[12]))))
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
	bk = Fn4989(m, b, fA, aj, 24)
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
	bi = Fn4989(m, b, fw, ai, 24)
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
	bg = Fn4989(m, b, fs, ah, 24)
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
	a9 = Fn4989(m, b, fc, ae, 24)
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
	a3 = Fn4989(m, b, eX, ab, 24)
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
	a1 = Fn4989(m, b, eT, aa, 24)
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
	aX = Fn4989(m, b, eK, Y, 24)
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
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw&127)+uint32(_consts[12]))))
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
	aV = Fn4989(m, b, eG, X, 24)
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
	aP = Fn4989(m, b, et, U, 24)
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
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(cj&127)+uint32(_consts[12]))))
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
	aJ = Fn4989(m, b, ee, R, 24)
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
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[12]))))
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
	aB = Fn4989(m, b, dX, N, 24)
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
	az = Fn4989(m, b, dR, L, 24)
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
	aA = Fn4984(m, L&-8+24)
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
	aH = Fn4989(m, b, d9, Q, 24)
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
	aD = Fn4989(m, b, d1, O, 24)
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
	aC = Fn4984(m, N&-8+24)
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
	aE = Fn4984(m, O&-8+24)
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
	aF = Fn4989(m, b, d5, P, 24)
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
	aG = Fn4984(m, P&-8+24)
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
	aI = Fn4984(m, Q&-8+24)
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
	aL = Fn4989(m, b, ei, S, 24)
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
	aK = Fn4984(m, R&-8+24)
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
	aM = Fn4984(m, S&-8+24)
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
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bU&127)+uint32(_consts[12]))))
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
	aR = Fn4989(m, b, ey, V, 24)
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
	aN = Fn4989(m, b, eo, T, 24)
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
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(cn&127)+uint32(_consts[12]))))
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
	aO = Fn4984(m, T&-8+24)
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
	aQ = Fn4984(m, U&-8+24)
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
	aT = Fn4989(m, b, eC, W, 24)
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
	aS = Fn4984(m, V&-8+24)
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
	aU = Fn4984(m, W&-8+24)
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
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(F&255)+uint32(_consts[12]))))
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
	aW = Fn4984(m, X&-8+24)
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
	aY = Fn4984(m, Y&-8+24)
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
	aZ = Fn4989(m, b, eP, Z, 24)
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
	a0 = Fn4984(m, Z&-8+24)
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
	a2 = Fn4984(m, aa&-8+24)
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
	a4 = Fn4984(m, ab&-8+24)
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
	a7 = Fn4989(m, b, e8, ad, 24)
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
	a5 = Fn4989(m, b, e4, ac, 24)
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
	a6 = Fn4984(m, ac&-8+24)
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
	a8 = Fn4984(m, ad&-8+24)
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
	ba = Fn4984(m, ae&-8+24)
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
	be = Fn4989(m, b, fn, ag, 24)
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
	bc = Fn4989(m, b, fj, af, 24)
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
	bd = Fn4984(m, af&-8+24)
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
	bf = Fn4984(m, ag&-8+24)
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
	bh = Fn4984(m, ah&-8+24)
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
	bj = Fn4984(m, ai&-8+24)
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
	bl = Fn4984(m, aj&-8+24)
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
	ak = Fn4984(m, H&-8+24)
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
	an = Fn4984(m, I&-8+24)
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
	bp = Fn4984(m, ao&-8+24)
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
	br = Fn4984(m, ap&-8+24)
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
	bt = Fn4984(m, aq&-8+24)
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
	ar = Fn4984(m, b0&-8+24)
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
func Fn5493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, cj, s, ck, aW, aX, aY, d, aw, cl, B, cm, C, cn, D, co int32
	var E, cp, F, cq, G, cr, H, cs, I, ct, J, cu, aZ, a0, e, a1 int32
	var cv, K, cw, a2, cx, aa, ab, ac, ax, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, a3, a4, cM, cN, cO, cP, cQ, cR, cS int32
	var ad, a5, f, g, l, cT, c, ay, az, j, a6, cU, p, cV, cW, ae int32
	var a7, L, a8, t, u, a9, ba, cX, aA, bb, aB, bc, bd, cY, cZ, c0 int32
	var af, c1, aC, ag, aD, c2, c3, h, i, c4, be, aE, bf, c5, c6, c7 int32
	var c8, bg, bh, bi, aF, c9, da, db, dc, bj, dd, de, df, dg, bk, dh int32
	var di, dj, dk, bl, dl, dm, dn, do, bm, dp, dq, dr, ds, bn, dt, du int32
	var dv, dw, dx, bo, dy, N, ah, q, O, ai, dz, bp, n, bq, P, aj int32
	var dA, br, aG, aH, bs, bt, ak, dB, aI, v, al, dC, bu, w, Q, x int32
	var bv, bw, dD, dE, bx, by, bz, bA, bB, bC, aJ, dF, am, bD, dG, R int32
	var bE, aK, S, dH, dI, bF, dJ, dK, bG, dL, dM, bH, dN, dO, aL, bI int32
	var an, bJ, dP, dQ, bK, bL, aM, bM, dR, dS, bN, dT, dU, dV, dW, dX int32
	var bO, dY, T, ao, r, U, ap, dZ, bP, o, bQ, V, aq, d0, bR, aN int32
	var aO, bS, bT, ar, d1, aP, y, as, d2, bU, z, W, A, bV, bW, d3 int32
	var d4, bX, bY, bZ, b0, b1, b2, aQ, d5, at, b3, d6, X, b4, aR, Y int32
	var d7, d8, b5, d9, ea, b6, eb, ec, b7, ed, ee, aS, b8, au, b9, ef int32
	var eg, ca, cb, aT, cc, eh, ei, aU, cd, ce, cf, cg, ch, ej, ek, Z int32
	var aV, ci, el, em, en, eo, k int32
	av = 0
	cj = m.G0
	s = cj - 32
	m.G0 = s
	if l6 == av {
		k = av
		goto c
	}
	if l7 == 1 {
		goto F
	}
G:
	aW = 13436064
	if 23 < uint32(l5) {
		d = aW
		aw = 0
		goto q
	}
	aX = 0
	if int32(1)<<(uint(l5)%32)&8388922 == aX {
		d = aW
		aw = aX
		goto q
	}
	if l3 != 0 {
		goto H
	}
	aY = 13436064
I:
	d = aY
	aw = l3
q:
	if l4 == 0 {
		goto J
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cl == 1 {
		e = l4
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if B == 0 {
		e = l4
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cm == 1 {
		goto K
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C == 0 {
		e = B
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cn == 1 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if D == 0 {
		e = C
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if co == 1 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if E == 0 {
		e = D
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cp == 1 {
		goto N
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if F == 0 {
		e = E
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cq == 1 {
		goto O
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G == 0 {
		e = F
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cr == 1 {
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H == 0 {
		e = G
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cs == 1 {
		goto Q
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if I == 0 {
		e = H
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ct == 1 {
		goto R
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if J == 0 {
		e = I
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if cu == 1 {
		goto S
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aZ != 0 {
		goto T
	}
	a0 = J
U:
	e = a0
b:
	if l8 != 0 {
		K = l8
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if a1 == 0 {
		goto V
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	K = cv
r:
	if l9 != 0 {
		aa = e
		ab = K
		ac = l9
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cw == 1 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	cx = Fn5456(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aa = e
	ab = K
	ac = cx
i:
	ax = -1
	m.StepsLeft = b - 1
	cy = Fn5494(m, d, aw, aa, l5, l6, l7, ab, ac, l10, l11, l12, l13, l14, l15, l16)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		k = ax
		goto c
	}
	if d != 13436064 {
		goto Y
	}
Z:
	if l0 != 0 {
		goto aa
	}
	cP = *(*int32)(unsafe.Add(a, _consts[13]))
	if cP != 0 {
		goto ab
	}
	ad = 0
	if l1 == ad {
		k = ad
		goto c
	}
	a5 = 0
	if base.B2i32(base.B2i32(l1 == 2859)|base.B2i32(l1 == 2860)|(base.B2i32(l1 == 2852)|base.B2i32(l1 == 2901)) == a5)&base.B2i32(l1 != 2851) == a5 {
		goto ac
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, l2, 8514042, s)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	k = ad
c:
	m.G0 = s + 32
	m.StepsLeft = b
	return k
F:
	ck = *(*int32)(unsafe.Add(a, _consts[14]))
	if ck == 0 {
		k = av
		goto c
	}
	goto G
H:
	aY = l3 + 384
	goto I
J:
	aa = 0
	ab = l8
	ac = l9
	goto i
K:
	e = B
	goto b
L:
	e = C
	goto b
M:
	e = D
	goto b
N:
	e = E
	goto b
O:
	e = F
	goto b
P:
	e = G
	goto b
Q:
	e = H
	goto b
R:
	e = I
	goto b
S:
	e = J
	goto b
T:
	a0 = aZ
	goto U
V:
	K = 0
	goto r
W:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	if uint32((a2-1)&65535) < 65534 {
		aa = e
		ab = K
		ac = a2
		goto i
	}
	goto X
a:
	m.StepsLeft = b
	return 0
Y:
	if d == 0 {
		k = ax
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a3
	if a3 != 0 {
		goto ad
	}
	a4 = 0
ae:
	m.StepsLeft = b - 1
	cM = Fn5495(m, 13436064, cL, cK, cJ, cI, cH, cG, cF, cE, cD, cC, cB, cA, a4, s+16)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM < 0 {
		k = ax
		goto c
	}
	goto Z
ad:
	a4 = 8514042
	goto ae
aa:
	m.StepsLeft = b - 1
	m.T0[l0].(func(*base.Module, int32, int32))(m, l2, d)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	k = 0
	goto c
ab:
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	cR = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[cR].(func(*base.Module, int32, int32))(m, cQ, d)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	k = 0
	goto c
ac:
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	l = 0
	cT = m.G0
	c = cT - 496
	m.G0 = c
	if base.B2i32(d == l)|base.B2i32(f == l) != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+48))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 23 < uint32(j) {
		p = 0
		goto s
	}
	a6 = 0
	if int32(1)<<(uint(j)%32)&8388922 == a6 {
		p = a6
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	p = cU
s:
	if az == 0 {
		ae = l
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if base.B2i32(j == 17)|base.B2i32(cV != 1) != 0 {
		ae = l
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ae = cW
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if u == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a9 == 0 {
		goto af
	}
	aB = u
	bc = l
	bd = a9
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = bd
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8944668, c+304)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	h = aB
	i = bc
e:
	if ae != 0 {
		goto ah
	}
ai:
	be = 1
	aE = j - be
	bf = 0
	if base.B2i32(29 < uint32(aE))|base.B2i32(int32(base.Ui32(int32(1048558845))>>(uint(aE)%32))&be == bf) == bf {
		goto aj
	}
ak:
	if uint32(a7) <= 3 {
		goto al
	}
am:
	if t != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8744377
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8958794, c+192)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
v:
	if p == 0 {
		goto f
	}
	if h == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if bj != 0 {
		goto ao
	}
	if ay != 81 {
		goto g
	}
ap:
	de = *(*int32)(unsafe.Add(a, uint32(h)+16))
	df = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(df) <= uint32(de) {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8847716, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dh) <= uint32(bk) {
		goto h
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = di
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8778798, c+176)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bl = dk + 1
	dl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dl) <= uint32(bl) {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = dm
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8778798, c+160)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = do + 2
	dp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dp) <= uint32(bm) {
		goto h
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dq
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8778798, c+144)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = ds + 3
	dt = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dt) <= uint32(bn) {
		goto h
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = du
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8778798, c+128)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8986308, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
g:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dx == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 80
	bo = c + 488
	dy = m.G0
	N = dy - 16
	m.G0 = N
	ah = *(*int32)(unsafe.Add(a, uint32(bo)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(q) <= uint32(O) {
		n = q
		goto w
	}
	ai = q
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	switch dz - 10 {
	case 0, 3:
		goto ar
	default:
		n = ai
	}
w:
	bq = 0
	if base.B2i32(ah <= bq)|base.B2i32(uint32(n) <= uint32(O)) == bq {
		goto as
	}
	aI = n
	v = n
x:
	if uint32(q) <= uint32(v) {
		w = v
		goto k
	}
	al = v
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if -65 < dC {
		w = al
		goto k
	}
	bu = al + 1
	if bu != q {
		al = bu
		goto at
	}
	w = v + (q - aI)
k:
	Q = w
	x = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if int32(1)<<(uint(bv)%32)&9217 != 0 {
		goto av
	}
	bw = 0
aw:
	if bw != 0 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dD - Q
	m.StepsLeft = b - 1
	dE = Fn5045(m, Q, N+12)
	a = m.M
	b = m.StepsLeft
	if dE < 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	by = bx + x
	if ah < by {
		goto l
	}
	Q = Q + bx
	x = by
	goto au
d:
	m.G0 = c + 496
	k = ad
	goto c
y:
	if base.B2i32(L == 0)|base.B2i32(j != 1) != 0 {
		h = ag
		i = aD
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = c2
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8944708, c+288)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	h = ag
	i = aD
	goto e
u:
	if a8 != 0 {
		goto ax
	}
	af = 0
	if L == af {
		aC = af
		goto m
	}
	if j&-4 == 16 {
		goto z
	}
	switch j - 1 {
	case 0, 3:
		goto z
	default:
		h = af
		i = l
		goto e
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if ba < 2 {
		ag = u
		aD = l
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)+48))
	aA = *(*int32)(unsafe.Add(a, uint32(cX+ba<<2-8)))
	bb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bb == 0 {
		ag = aA
		aD = u
		goto y
	}
	aB = aA
	bc = u
	bd = bb
	goto ag
m:
	h = aC
	i = l
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = a8
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8944668, c+272)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aC = 0
	goto m
z:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = L
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8944708, c+256)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aC = af
	goto m
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ae
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8943702, c+240)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ai
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, c5, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ak
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, c7, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto am
an:
	if t == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	bg = Fn17670(m, t)
	a = m.M
	b = m.StepsLeft
	bh = 0
	if bh < bg {
		goto az
	}
	bi = bh
aA:
	aF = bi
aB:
	if aF <= 0 {
		goto A
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+t-1))))
	if c9 == 10 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = t
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8958794, c+224)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto v
A:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = t
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8514042, c+208)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto v
ay:
	aF = 0
	goto aB
az:
	bi = bg
	goto aA
f:
	if j != 12 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aU == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if 99 < cd {
		goto d
	}
	if aU == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	ce = Fn17670(m, aU)
	a = m.M
	b = m.StepsLeft
	cf = 0
	if cf < ce {
		goto aD
	}
	cg = cf
aE:
	ch = cg
aF:
	if ch <= cd {
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ej
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8958794, c+16)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Z <= 0 {
		goto aG
	}
	if Z == 0 {
		aV = Z
		goto B
	}
	base.MemoryFill(m, c+320, int32(32), Z)
	aV = Z
B:
	ci = c + 320
	el = 94
	*(*uint16)(unsafe.Add(a, uint32(aV+ci))) = uint16(el)
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8958794, c)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto d
j:
	if i == 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bN != 0 {
		goto aH
	}
	if L == 0 {
		goto n
	}
	if j&-4 == 16 {
		goto C
	}
	switch j - 1 {
	case 0, 3:
		goto C
	default:
	}
n:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dX == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 80
	bO = c + 488
	dY = m.G0
	T = dY - 16
	m.G0 = T
	ao = *(*int32)(unsafe.Add(a, uint32(bO)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(r) <= uint32(U) {
		o = r
		goto D
	}
	ap = r
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	switch dZ - 10 {
	case 0, 3:
		goto aJ
	default:
		o = ap
	}
D:
	bQ = 0
	if base.B2i32(ao <= bQ)|base.B2i32(uint32(o) <= uint32(U)) == bQ {
		goto aK
	}
	aP = o
	y = o
E:
	if uint32(r) <= uint32(y) {
		z = y
		goto o
	}
	as = y
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if -65 < d2 {
		z = as
		goto o
	}
	bU = as + 1
	if bU != r {
		as = bU
		goto aL
	}
	z = y + (r - aP)
o:
	W = z
	A = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if int32(1)<<(uint(bV)%32)&9217 != 0 {
		goto aN
	}
	bW = 0
aO:
	if bW != 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = d3 - W
	m.StepsLeft = b - 1
	d4 = Fn5045(m, W, T+12)
	a = m.M
	b = m.StepsLeft
	if d4 < 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bY = bX + A
	if ao < bY {
		goto p
	}
	W = W + bX
	A = bY
	goto aM
ao:
	if ay != 81 {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if dd == 0 {
		goto ap
	}
	goto g
aP:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if aJ != 0 {
		goto aQ
	}
aR:
	am = 0
	bD = c + 320
	*(*uint8)(unsafe.Add(a, uint32(aJ+bD))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bD
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8958794, c+112)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if 0 < R {
		goto aS
	}
	aM = am
aT:
	bM = c + 320
	dR = 94
	*(*uint16)(unsafe.Add(a, uint32(bM+aM))) = uint16(dR)
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bM
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8958794, c+96)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto j
aU:
	n = O
	goto w
ar:
	bp = ai - 1
	if uint32(O) < uint32(bp) {
		ai = bp
		goto aq
	}
	goto aU
as:
	P = n
	aj = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch dA - 10 {
	case 0, 3:
		goto aW
	default:
	}
	br = 1
	aG = P - br
	aH = aj + br
	if base.B2i32(uint32(O) < uint32(aG))&base.B2i32(aH < ah) != 0 {
		P = aG
		aj = aH
		goto aV
	}
	bt = n - aH
	ak = aG
aX:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	switch dB - 10 {
	case 0, 3:
		goto aY
	default:
		aI = bt
		v = ak
		goto x
	}
aW:
	bs = n - aj
	if aj == 0 {
		aI = bs
		v = P
		goto x
	}
	bt = bs
	ak = P
	goto aX
aY:
	w = ak + 1
	goto k
aZ:
	*(*int32)(unsafe.Add(a, uint32(bo))) = x
	*(*int32)(unsafe.Add(a, uint32(c+492))) = w
	bz = q - w
	bA = ah - 1
	if x < bA {
		goto a0
	}
	bB = bA
a1:
	if bz < x {
		goto a2
	}
	bC = bB
a3:
	*(*int32)(unsafe.Add(a, uint32(c+484))) = bC
	m.G0 = N + 16
	goto aP
l:
	goto aZ
av:
	bw = base.B2i32(uint32(bv) <= 13)
	goto aw
a0:
	bB = x
	goto a1
a2:
	bC = bz
	goto a3
aQ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+492))
	base.MemoryCopy(m, c+320, dF, aJ)
	goto aR
aS:
	bE = R & 3
	if 4 <= uint32(R) {
		goto a4
	}
	bI = am
a5:
	an = c + 320 + bI
	bJ = bE
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if dP != 9 {
		goto a7
	}
a8:
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		an = an + bK
		bJ = bL
		goto a6
	}
a9:
	aM = R
	goto aT
a4:
	aK = am
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = c + 320 + aK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dH != 9 {
		goto bb
	}
bc:
	bF = S + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dJ != 9 {
		goto bd
	}
be:
	bG = S + 2
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dL != 9 {
		goto bf
	}
bg:
	bH = S + 3
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dN != 9 {
		goto bh
	}
bi:
	aL = aK + 4
	if R&2147483644 != aL {
		aK = aL
		goto ba
	}
	if bE == 0 {
		goto a9
	}
	bI = aL
	goto a5
bb:
	dI = 32
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dI)
	goto bc
bd:
	dK = 32
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dK)
	goto be
bf:
	dM = 32
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dM)
	goto bg
bh:
	dO = 32
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(dO)
	goto bi
a7:
	dQ = 32
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dQ)
	goto a8
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bN
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8985806, c+80)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto n
C:
	dV = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dV
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8985815, c - -64)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto n
bj:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if aQ != 0 {
		goto bk
	}
bl:
	at = 0
	b3 = c + 320
	*(*uint8)(unsafe.Add(a, uint32(aQ+b3))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8958794, c+48)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if 0 < X {
		goto bm
	}
	aT = at
bn:
	cc = c + 320
	eh = 94
	*(*uint16)(unsafe.Add(a, uint32(cc+aT))) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cc
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8958794, c+32)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto f
bo:
	o = U
	goto D
aJ:
	bP = ap - 1
	if uint32(U) < uint32(bP) {
		ap = bP
		goto aI
	}
	goto bo
aK:
	V = o
	aq = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch d0 - 10 {
	case 0, 3:
		goto bq
	default:
	}
	bR = 1
	aN = V - bR
	aO = aq + bR
	if base.B2i32(uint32(U) < uint32(aN))&base.B2i32(aO < ao) != 0 {
		V = aN
		aq = aO
		goto bp
	}
	bT = o - aO
	ar = aN
br:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch d1 - 10 {
	case 0, 3:
		goto bs
	default:
		aP = bT
		y = ar
		goto E
	}
bq:
	bS = o - aq
	if aq == 0 {
		aP = bS
		y = V
		goto E
	}
	bT = bS
	ar = V
	goto br
bs:
	z = ar + 1
	goto o
bt:
	*(*int32)(unsafe.Add(a, uint32(bO))) = A
	*(*int32)(unsafe.Add(a, uint32(c+492))) = z
	bZ = r - z
	b0 = ao - 1
	if A < b0 {
		goto bu
	}
	b1 = b0
bv:
	if bZ < A {
		goto bw
	}
	b2 = b1
bx:
	*(*int32)(unsafe.Add(a, uint32(c+484))) = b2
	m.G0 = T + 16
	goto bj
p:
	goto bt
aN:
	bW = base.B2i32(uint32(bV) <= 13)
	goto aO
bu:
	b1 = A
	goto bv
bw:
	b2 = bZ
	goto bx
bk:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	base.MemoryCopy(m, c+320, d5, aQ)
	goto bl
bm:
	b4 = X & 3
	if 4 <= uint32(X) {
		goto by
	}
	b8 = at
bz:
	au = c + 320 + b8
	b9 = b4
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ef != 9 {
		goto bB
	}
bC:
	ca = 1
	cb = b9 - ca
	if cb != 0 {
		au = au + ca
		b9 = cb
		goto bA
	}
bD:
	aT = X
	goto bn
by:
	aR = at
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = c + 320 + aR
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if d7 != 9 {
		goto bF
	}
bG:
	b5 = Y + 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if d9 != 9 {
		goto bH
	}
bI:
	b6 = Y + 2
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if eb != 9 {
		goto bJ
	}
bK:
	b7 = Y + 3
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if ed != 9 {
		goto bL
	}
bM:
	aS = aR + 4
	if X&2147483644 != aS {
		aR = aS
		goto bE
	}
	if b4 == 0 {
		goto bD
	}
	b8 = aS
	goto bz
bF:
	d8 = 32
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(d8)
	goto bG
bH:
	ea = 32
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(ea)
	goto bI
bJ:
	ec = 32
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(ec)
	goto bK
bL:
	ee = 32
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(ee)
	goto bM
bB:
	eg = 32
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(eg)
	goto bC
aC:
	ch = 0
	goto aF
aD:
	cg = ce
	goto aE
aG:
	aV = 0
	goto B
}
func Fn5719(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5712(m, l0, 6, k, k, k)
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
	t = Fn5748(m, l0, c)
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
	q = Fn5725(m, l0, e)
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
func Fn5725(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5721(m, l0, z)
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
	n = Fn5726(m, l0, l1)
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
	Fn5723(m, l0, o)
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
	al = Fn5726(m, l0, l1)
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
	Fn5721(m, l0, t)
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
	Fn5723(m, l0, S)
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
	Fn5723(m, l0, c)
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
	Fn5721(m, l0, W)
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
	Fn5723(m, l0, c)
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
	Fn5721(m, l0, B)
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
	Fn5723(m, l0, c)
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
	Fn5723(m, l0, V)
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
	aA = Fn5727(m, l0, h, az)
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
	ap = Fn5727(m, l0, f, i)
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
	av = Fn5727(m, l0, f, au)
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
	Fn5721(m, l0, i)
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
	Fn5721(m, l0, aF)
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
	Fn5723(m, l0, c)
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
func Fn5726(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5712(m, l0, 7, bU, bU, bU)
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
	Fn5490(m, mK, mM, mL, 19, 0)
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
	mA = Fn5028(m, 8986334)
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
	mC = Fn5750(m, l0, l1)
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
	mu = Fn5028(m, 8986334)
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
	mv = Fn5751(m, l0, fe, l1, th)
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
	rC = Fn5747(m, l0, l1, f)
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
	lt = Fn5718(m, l0, f)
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
	rW = Fn5719(m, l0, lv)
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
	Fn5712(m, l0, 24, rY, lw, lw)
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
	Fn5712(m, l0, 37, 8424180, l6, l6)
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
	Fn5712(m, l0, 25, sN, l8, l8)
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
	Fn5721(m, l0, fb)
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
	Fn5729(m, l0, ls)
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
	bz = Fn5752(m, l0, k)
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
	Fn5712(m, l0, 37, 8424180, kJ, kJ)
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
	Fn5729(m, l0, T)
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
	kl = Fn5725(m, l0, ee)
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
	Fn5723(m, l0, ek)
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
	pX = Fn5752(m, l0, jQ)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pZ = Fn5727(m, l0, i, pX)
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
	Fn5712(m, l0, 6, d6, d6, d6)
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
	Fn5712(m, l0, 37, 8424180, jX, jX)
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
	i = Fn5728(m, l0, 1)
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
	pQ = Fn5752(m, l0, pP)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pS = Fn5727(m, l0, i, pQ)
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
	jO = Fn5725(m, l0, d3)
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
	Fn5729(m, l0, jM)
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
		am = 8419448
		goto au
	}
ct:
	pk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jA = 0
	m.StepsLeft = b - 1
	Fn5712(m, l0, 38, pk, jA, jA)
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
	Fn5712(m, l0, 37, 8424180, ik, ik)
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
	Fn5712(m, l0, 10, dk, dk, dk)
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
	m9 = Fn5748(m, l0, l1)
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
	m7 = Fn5725(m, l0, m6)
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
	fi = Fn5028(m, 8986334)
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
	fj = Fn17670(m, H)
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
	bW = Fn5750(m, l0, l1)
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
	Fn5712(m, l0, 33, bX, bX, bX)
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
	Fn5712(m, l0, 30, mZ, fo, fo)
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
	mT = Fn5042(m, X, mS)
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
	fz = Fn5725(m, l0, fy)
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
	cU = Fn5752(m, l0, r)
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
	oh = Fn5725(m, l0, og)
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
	Fn5721(m, l0, r)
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
	Fn5723(m, l0, h7)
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
	h9 = 8668264
dj:
	ia = 0
	m.StepsLeft = b - 1
	Fn5712(m, l0, 12, h9, ia, ia)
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
	Fn5729(m, l0, fq)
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
	nO = Fn5113(m, j, q, ad, cy, gW^cB+base.I32_rotl(gW, int32(24)), aP+12)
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
	nR = 8397331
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
	nU = Fn5113(m, aR, nR, aS, cF, hb^cI+base.I32_rotl(hb, int32(24)), aT+12)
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
	nu = 8419448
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
	nx = Fn5113(m, j, nu, aD, b5, f1^b8+base.I32_rotl(f1, int32(24)), aE+12)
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
	b3 = 8419449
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
	nC = Fn5113(m, j, q, aG, cg, gm^cj+base.I32_rotl(gm, int32(24)), aI+12)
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
	nF = 8397331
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
	nJ = Fn5113(m, aK, nF, aL, cs, gH^cv+base.I32_rotl(gH, int32(24)), aM+12)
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
	cl = 8397332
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
	cD = 8397332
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
	n1 = Fn5747(m, 0, aV, e)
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
	n6 = Fn5747(m, 0, aX, e)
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
	Fn5712(m, l0, 11, bd, bd, bd)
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
	Fn5721(m, l0, r)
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
	hF = 8470429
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
	Fn5712(m, l0, 12, oo, c5, c5)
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
	Fn5723(m, l0, a3)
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
	Fn5721(m, l0, oz)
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
	Fn5721(m, l0, bb)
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
	Fn5712(m, l0, 6, dm, dm, dm)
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
	ii = Fn5725(m, l0, dl)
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
	Fn5729(m, l0, ip)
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
	pm = Fn5725(m, l0, dY)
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
	ph = Fn5113(m, h, am, an, dU, jz^dX+base.I32_rotl(jz, int32(24)), bq+12)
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
	pc = Fn5113(m, h, s, al, dN, jk^dQ+base.I32_rotl(jk, int32(24)), bo+12)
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
	am = 8397331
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
	o0 = Fn5113(m, h, s, bg, dv, iL^dy+base.I32_rotl(iL, int32(24)), bi+12)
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
	o3 = 8397331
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
	o7 = Fn5113(m, h, o3, bk, dH, i5^dK+base.I32_rotl(i5, int32(24)), bl+12)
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
	dA = 8397332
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
	d0 = Fn5752(m, l0, jC)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn5725(m, l0, dZ)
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
	Fn5721(m, l0, pB)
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
	Fn5715(m, l0)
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
	Fn5723(m, l0, jI)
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
	pq = Fn5728(m, l0, 1)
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
	ps = Fn5727(m, l0, O, jD)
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
	px = Fn5727(m, l0, O, pw)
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
	Fn5721(m, l0, d0)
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
	Fn5723(m, l0, eo)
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
	Fn5721(m, l0, qN)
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
	Fn5712(m, l0, 6, en, en, en)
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
	Fn5712(m, l0, 37, 8424180, kC, kC)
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
	Fn5712(m, l0, 37, 8424180, kg, kg)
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
	Fn5721(m, l0, kh)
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
	Fn5712(m, l0, 6, ed, ed, ed)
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
	j4 = Fn5725(m, l0, d8)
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
	Fn5723(m, l0, ke)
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
	p7 = Fn5727(m, l0, i, j6)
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
	qc = Fn5727(m, l0, i, qb)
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
	qn = Fn5727(m, l0, i, ko)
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
	qs = Fn5727(m, l0, i, qr)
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
	qz = Fn5752(m, l0, qy)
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
	qB = Fn5728(m, l0, ky)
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
	qG = Fn5752(m, l0, qF)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qI = Fn5727(m, l0, ap, qG)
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
	Fn5712(m, l0, 6, es, es, es)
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
	kF = Fn5725(m, l0, ep)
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
	er = Fn5728(m, l0, 1)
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
	q0 = Fn5727(m, l0, er, bz)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	q4 = Fn5727(m, l0, q2, q3)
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
	Fn5729(m, l0, T)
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
	qU = Fn5727(m, l0, kH, bz)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	goto fS
fR:
	m.StepsLeft = b - 1
	Fn5721(m, l0, bz)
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
	Fn5729(m, l0, T)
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
	Fn5721(m, l0, kK)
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
	Fn5712(m, l0, 22, rf, kP, kP)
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
	Fn5715(m, l0)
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
	Fn5712(m, l0, 23, ev, ev, ev)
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
	Fn5715(m, l0)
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
	Fn5715(m, l0)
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
	Fn5729(m, l0, et)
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
	Fn5715(m, l0)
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
	s3 = Fn5720(m, l0, 1)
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
	eU = Fn5718(m, l0, f)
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
	W = Fn5054(m, lz, 2970, l0)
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
	sh = Fn5056(m, W, lN, lN)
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
	Fn5055(m, W)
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
	Fn5721(m, l0, eU)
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
	Fn5712(m, l0, lK, sf, lL, lL)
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
	sd = Fn5056(m, W, lG, l0)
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
	r7 = Fn5056(m, W, 8419448, l0)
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
	sb = Fn5060(m, W, lG, sa, l0)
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
	Fn5055(m, W)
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
	Fn5712(m, l0, 22, 8986334, lO, lO)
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
	Fn5715(m, l0)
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
	su = Fn5720(m, l0, 0)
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
	Fn5722(m, l0)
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
	Fn5723(m, l0, l2)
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
	Fn5721(m, l0, sB)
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
	Fn5712(m, l0, 6, e5, e5, e5)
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
	l4 = Fn5725(m, l0, e3)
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
	Fn5712(m, l0, 25, sL, l7, l7)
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
	sS = Fn5720(m, l0, 0)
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
	Fn5722(m, l0)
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
	Fn5723(m, l0, mi)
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
	Fn5721(m, l0, sZ)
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
	Fn5715(m, l0)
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
	Fn5712(m, l0, 31, to, my, my)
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
	Fn5712(m, l0, 28, tk, mw, mw)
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
	td = Fn5042(m, ax, tc)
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
	Fn5712(m, l0, 32, tF, mG, mG)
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
	Fn5712(m, l0, 29, tB, mE, mE)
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
	tv = Fn5042(m, ay, tu)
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
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j2, c, w, e7, j3, bs, j4, j5, I, e8, bt, bu, e9, j6, fa, T int32
	var j7, fb, fc, U, j8, fd, n, j9, bv, fe, J, ka, bw, ff, bx, by int32
	var fg, kb, fh, V, fi, fj, kc, bz, fk, K, kd, bA, fl, bB, bC, fm int32
	var ke, fn, W, fo, kf, kg, X, kh, bD, fp, A, ki, bE, fq, bF, bG int32
	var fr, kj, fs, Y, ft, fu, kk, kl, km, bH, kn, r, ko, kp, kq, kr int32
	var ks, kt, ku, kv, fv, bI, bJ, fw, kw, fx, Z, fy, fz, fA, bK, bL int32
	var fB, kx, fC, aa, fD, ky, B, fE, C, kz, bM, fF, bN, bO, fG, kA int32
	var fH, ab, fI, fJ, kB, kC, kD, bP, kE, s, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, fK, bQ, bR, fL, kN, fM, ac, fN, fO, fP, bS, bT, fQ, kO int32
	var fR, ad, fS, kP, D, fT, E, kQ, bU, fU, bV, bW, fV, kR, fW, ae int32
	var fX, fY, kS, kT, kU, bX, kV, bY, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var bZ, k4, fZ, k5, af, f0, F, k6, b0, f1, b1, b2, f2, k7, f3, ag int32
	var f4, f5, k8, k9, la, b3, lb, b4, lc, ld, le, lf, lg, lh, li, lj int32
	var f6, b5, lk, f7, ll, l, f8, lm, b6, f9, e, h, ln, b7, ga, b8 int32
	var b9, gb, lo, gc, ah, lp, ca, gd, cb, cc, ge, lq, gf, ai, lr, cd int32
	var gg, ce, cf, gh, ls, gi, aj, lt, cg, gj, ch, ci, gk, lu, gl, ak int32
	var lv, cj, gm, ck, cl, gn, lw, gp, al, lx, cm, gq, cn, co, gr, ly int32
	var gs, am, lz, cp, gt, cq, cr, gu, lA, gv, an, lB, cs, gw, ct, cu int32
	var gx, lC, gy, ao, lD, cv, gz, cw, cx, gA, lE, gB, ap, lF, cy, gC int32
	var cz, cA, gD, lG, gE, aq, ar, lH, lI, gF, lJ, lK, cB, gG, lL, lM int32
	var lN, cC, gH, cD, cE, gI, lO, gJ, as, lP, cF, gK, cG, cH, gL, lQ int32
	var gM, at, lR, cI, gN, x, gO, cJ, gP, cK, cL, gQ, lS, gR, au, cM int32
	var gS, cN, cO, gT, lT, gU, av, cP, gV, cQ, cR, gW, lU, gX, aw, cS int32
	var gY, cT, cU, gZ, lV, g0, ax, lW, g1, lX, lY, lZ, l3, g2, l4, g3 int32
	var l5, l6, l7, l8, l9, ma, mb, g4, mc, md, me, t, mf, cV, g5, cW int32
	var cX, g6, mg, g7, ay, mh, cY, g8, cZ, c0, g9, mi, ha, az, hb, aA int32
	var hc, mj, mk, hd, he, ml, hf, mm, mn, mo, mp, G, L, c1, c2, hg int32
	var mq, hh, N, c3, mr, ms, aB, mt, mu, c4, mv, mw, c5, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, aC, mG, mH, mI, mJ, c6, aD, c7, hi, mK int32
	var O, hj, hk, mL, mM, mN, mO, mP, y, hl, mQ, c8, hm, c9, da, hn int32
	var mR, ho, aE, mS, db, hp, dc, dd, hq, mT, hr, aF, mU, aG, mV, mW int32
	var mX, mY, de, hs, df, dg, ht, mZ, hu, aH, m0, dh, hv, di, dj, hw int32
	var m1, hx, aI, m2, aJ, m3, m4, m5, d, m6, dk, hy, dl, dm, hz, m7 int32
	var hA, aK, m8, dn, hB, do, dp, hC, m9, hD, aL, na, nb, nc, dq, hE int32
	var dr, ds, hF, nd, hG, aM, ne, dt, hH, du, dv, hI, nf, hJ, aN, ng int32
	var nh, ni, dw, hK, dx, dy, hL, nj, hM, aO, nk, dz, hN, dA, dB, hO int32
	var nl, hP, aP, nm, nn, no, dC, hQ, dD, dE, hR, np, hS, aQ, nq, dF int32
	var hT, dG, dH, hU, nr, hV, aR, hW, z, ns, dI, hX, dJ, dK, hY, nt int32
	var hZ, aS, h0, h1, nu, nv, h2, h3, nw, h4, nx, ny, nz, nA, nB, nC int32
	var aT, h5, dL, dM, h6, nD, h7, aU, nE, nF, nG, nH, h8, nI, h9, nJ int32
	var aV, nK, ia, nL, nM, dN, ib, dO, dP, ic, nN, id, aW, nO, nP, ie int32
	var nQ, ig, nR, aX, nS, ih, nT, nU, nV, f, nW, nX, ii, o, ij, dQ int32
	var ik, dR, dS, il, nY, im, aY, dT, in, dU, dV, io, nZ, ip, aZ, dW int32
	var iq, dX, dY, ir, n0, is, a0, dZ, it, d0, d1, iu, n1, iv, a1, d2 int32
	var iw, d3, d4, ix, n2, iy, a2, d5, iz, d6, d7, iA, n3, iB, a3, n4 int32
	var iC, a4, d8, iD, P, n5, d9, iE, ea, eb, iF, n6, iG, a5, iH, a6 int32
	var ec, iI, n7, n8, iJ, iK, Q, n9, ed, iL, ee, ef, iM, oa, iN, a7 int32
	var iO, ob, oc, eg, od, oe, iP, of, og, oh, iQ, oi, eh, iR, H, oj int32
	var ei, iS, ej, ek, iT, ok, iU, a8, iV, ol, om, on, oo, p, op, el int32
	var iW, em, en, iX, oq, iY, a9, or, eo, iZ, ep, eq, i0, os, i1, ba int32
	var ot, ou, i2, i, ov, er, i3, es, et, i4, ow, i5, bb, ox, eu, i6 int32
	var ev, ew, i7, oy, i8, bc, oz, oA, oB, oC, i9, bd, ja, oD, oE, jb int32
	var jc, oF, jd, oG, oH, oI, ex, je, ey, ez, jf, oJ, jg, be, oK, eA int32
	var jh, eB, eC, ji, oL, jj, bf, oM, oN, eD, jk, eE, eF, jl, oO, jm int32
	var bg, oP, eG, jn, eH, eI, jo, oQ, jp, bh, oR, oS, eJ, jq, eK, eL int32
	var jr, oT, js, bi, oU, eM, jt, eN, eO, ju, oV, jv, bj, eP, oW, oX int32
	var jw, oY, oZ, o0, eQ, o1, o2, o3, u, o4, o5, o6, o7, o8, o9, pa int32
	var pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, jx, R, pl, eR, jy, eS int32
	var eT, jz, pm, jA, bk, jB, pn, po, q, pp, eU, jC, eV, eW, jD, pq int32
	var jE, bl, pr, eX, jF, eY, eZ, jG, ps, jH, bm, pt, pu, jI, bn, jJ int32
	var pv, pw, jK, jL, px, jM, py, pz, pA, jN, pB, pC, jO, jP, pD, jQ int32
	var pE, pF, S, j, pG, e0, jR, e1, e2, jS, pH, jT, bo, pI, e3, jU int32
	var e4, e5, jV, pJ, jW, bp, bq, pK, pL, jX, pM, pN, e6, jY, pO, pP int32
	var br, pQ, pR, g, jZ, v, pS, j0, pT, k, pU int32
	var j1 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = mj, na, ng, nm, nu, nE, n7, ob, oD, pn, pv, pB
	j2 = m.G0
	c = j2 - 144
	m.G0 = c
	w = l1 + 24
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bs&511 != 0 {
		goto a7
	}
a8:
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(e7)+16)) = l2
	j5 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j5
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = I
	if I == 0 {
		goto aO
	}
	e8 = 8771741
	if I == e8 {
		goto a9
	}
	if I == 0 {
		goto ba
	}
	bt = I
	bu = e8
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if e9 != j6 {
		goto bc
	}
	fa = 1
	if e9 != 0 {
		bt = bt + fa
		bu = bu + fa
		goto bb
	}
	T = 1
q:
	if T == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 1
aO:
	j7 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = j7 + 1
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if fb == 0 {
		goto aP
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	if fc == 0 {
		goto aP
	}
	U = fc
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if j8 == 1 {
		goto be
	}
	fd = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if fd != 0 {
		U = fd
		goto bd
	}
aP:
	n = 0
bf:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bv = 0
	if n == bv {
		l = bv
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fe == 0 {
		l = bv
		goto e
	}
	J = fe
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if ka == 0 {
		goto bh
	}
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if fi != 0 {
		J = fi
		goto bg
	}
	bz = 0
bj:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fk == 0 {
		goto bk
	}
	K = fk
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if kd == 0 {
		goto bm
	}
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if fo != 0 {
		K = fo
		goto bl
	}
	bD = bz
bo:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fp == 0 {
		l = bD
		goto e
	}
	A = fp
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if ki == 0 {
		goto bq
	}
br:
	ft = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if ft != 0 {
		A = ft
		goto bp
	}
	B = bD
k:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fE == 0 {
		l = B
		goto e
	}
	C = fE
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if kz == 0 {
		goto bt
	}
bu:
	fI = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if fI != 0 {
		C = fI
		goto bs
	}
	D = B
l:
	fT = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fT == 0 {
		l = D
		goto e
	}
	E = fT
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if kQ == 0 {
		goto bw
	}
bx:
	fX = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if fX != 0 {
		E = fX
		goto bv
	}
	af = D
aQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if f0 == 0 {
		l = af
		goto e
	}
	F = f0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if k6 == 0 {
		goto bz
	}
bA:
	f4 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if f4 != 0 {
		F = f4
		goto by
	}
	l = af
e:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f8 != j9 {
		goto bB
	}
	b6 = l
bC:
	if b6 != 0 {
		k = b6
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if f9 == 0 {
		goto bD
	}
	e = f9
	h = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ln == 0 {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = 8683793
	if b7 == ga {
		goto bF
	}
	if b7 == 0 {
		goto bG
	}
	b8 = b7
	b9 = ga
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if gb != lo {
		goto bI
	}
	gc = 1
	if gb != 0 {
		b8 = b8 + gc
		b9 = b9 + gc
		goto bH
	}
	ah = 1
r:
	if ah != 0 {
		goto bJ
	}
bK:
	lr = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lr == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gg = 8427799
	if cd == gg {
		goto bL
	}
	if cd == 0 {
		goto bM
	}
	ce = cd
	cf = gg
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if gh != ls {
		goto bO
	}
	gi = 1
	if gh != 0 {
		ce = ce + gi
		cf = cf + gi
		goto bN
	}
	aj = 1
s:
	if aj != 0 {
		goto bP
	}
bQ:
	lv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lv == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gm = 8665743
	if cj == gm {
		goto bR
	}
	if cj == 0 {
		goto bS
	}
	ck = cj
	cl = gm
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if gn != lw {
		goto bU
	}
	gp = 1
	if gn != 0 {
		ck = ck + gp
		cl = cl + gp
		goto bT
	}
	al = 1
t:
	if al != 0 {
		goto bV
	}
bW:
	lz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lz == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gt = 8563962
	if cp == gt {
		goto bX
	}
	if cp == 0 {
		goto bY
	}
	cq = cp
	cr = gt
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if gu != lA {
		goto b0
	}
	gv = 1
	if gu != 0 {
		cq = cq + gv
		cr = cr + gv
		goto bZ
	}
	an = 1
u:
	if an == 0 {
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	gw = 8771741
	if cs == gw {
		goto b1
	}
	if cs == 0 {
		goto b2
	}
	ct = cs
	cu = gw
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if gx != lC {
		goto b4
	}
	gy = 1
	if gx != 0 {
		ct = ct + gy
		cu = cu + gy
		goto b3
	}
	ao = 1
v:
	if ao == 0 {
		goto h
	}
w:
	lD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lD == 0 {
		g = h
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gz = 8563962
	if cv == gz {
		goto b5
	}
	if cv == 0 {
		goto b6
	}
	cw = cv
	cx = gz
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if gA != lE {
		goto b8
	}
	gB = 1
	if gA != 0 {
		cw = cw + gB
		cx = cx + gB
		goto b7
	}
	ap = 1
x:
	if ap == 0 {
		goto aR
	}
	lF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(lF)+8))
	gC = 8771741
	if cy == gC {
		goto b9
	}
	if cy == 0 {
		goto ca
	}
	cz = cy
	cA = gC
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if gD != lG {
		goto cc
	}
	gE = 1
	if gD != 0 {
		cz = cz + gE
		cA = cA + gE
		goto cb
	}
	aq = 1
y:
	if aq == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	ar = Fn5851(m, l0, e, 1)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lI == 0 {
		goto cd
	}
	if ar == 0 {
		g = h
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ar)))
	lJ = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[lJ].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if gF == 0 {
		g = h
		goto c
	}
	cB = gF
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cB)))
	lL = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[lL].(func(*base.Module, int32))(m, cB)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	if gG != 0 {
		cB = gG
		goto ce
	}
	g = h
c:
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if jZ != 0 {
		e = jZ
		h = g
		goto bE
	}
	v = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f8 == pS {
		k = v
		goto d
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j0 != 0 {
		k = j0
		goto d
	}
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = pT
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j4
	pU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(pU)+16)) = j3
	m.G0 = c + 144
	m.StepsLeft = b
	return k
a7:
	*(*int32)(unsafe.Add(a, uint32(w))) = bs & -512
	goto a8
a9:
	T = 1
	goto q
ba:
	T = 0
	goto q
bc:
	T = 0
	goto q
be:
	n = U
	goto bf
cf:
	m.StepsLeft = b - 1
	fj = Fn5847(m, l0, J)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if fj == -1 {
		k = -1
		goto d
	}
	bz = fj
	goto bj
bh:
	bw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ff = 8716104
	if bw == ff {
		goto cg
	}
	if bw == 0 {
		goto ch
	}
	bx = bw
	by = ff
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if fg != kb {
		goto cj
	}
	fh = 1
	if fg != 0 {
		bx = bx + fh
		by = by + fh
		goto ci
	}
	V = 1
z:
	if V != 0 {
		goto cf
	}
	goto bi
cg:
	V = 1
	goto z
ch:
	V = 0
	goto z
cj:
	V = 0
	goto z
a:
	m.StepsLeft = b
	return 0
bk:
	l = bz
	goto e
ck:
	m.StepsLeft = b - 1
	kf = Fn5989(m, 29)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn5848(m, l0, K, kf, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	switch X + 1 {
	case 0:
		k = X
		goto d
	case 1:
		bD = X
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 3037
	l = X
	goto e
bm:
	bA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fl = 8702868
	if bA == fl {
		goto cl
	}
	if bA == 0 {
		goto cm
	}
	bB = bA
	bC = fl
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if fm != ke {
		goto co
	}
	fn = 1
	if fm != 0 {
		bB = bB + fn
		bC = bC + fn
		goto cn
	}
	W = 1
A:
	if W != 0 {
		goto ck
	}
	goto bn
cl:
	W = 1
	goto A
cm:
	W = 0
	goto A
co:
	W = 0
	goto A
cp:
	m.StepsLeft = b - 1
	fu = Fn5447(m, A)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if fu == 0 {
		goto cq
	}
	bH = fu
cr:
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	r = Fn5512(m, kn, bH, -1)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[kp].(func(*base.Module, int32))(m, bH)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if r == 0 {
		goto cs
	}
ct:
	fv = 8741585
	if r == fv {
		goto cu
	}
	if r == 0 {
		goto cv
	}
	bI = r
	bJ = fv
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if fw != kw {
		goto cx
	}
	fx = 1
	if fw != 0 {
		bI = bI + fx
		bJ = bJ + fx
		goto cw
	}
	Z = 1
B:
	if Z != 0 {
		goto cy
	}
	fA = 8741583
	if r == fA {
		goto cz
	}
	if r == 0 {
		goto cA
	}
	bK = r
	bL = fA
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if fB != kx {
		goto cC
	}
	fC = 1
	if fB != 0 {
		bK = bK + fC
		bL = bL + fC
		goto cB
	}
	aa = 1
C:
	if aa != 0 {
		B = 0
		goto k
	}
	fD = 0
	m.StepsLeft = b - 1
	Fn5849(m, l0, 1705, A, fD, 8905618, r, fD)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	B = 1
	goto k
bq:
	bE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fq = 8443236
	if bE == fq {
		goto cD
	}
	if bE == 0 {
		goto cE
	}
	bF = bE
	bG = fq
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fr != kj {
		goto cG
	}
	fs = 1
	if fr != 0 {
		bF = bF + fs
		bG = bG + fs
		goto cF
	}
	Y = 1
D:
	if Y != 0 {
		goto cp
	}
	goto br
cD:
	Y = 1
	goto D
cE:
	Y = 0
	goto D
cG:
	Y = 0
	goto D
cq:
	m.StepsLeft = b - 1
	kl = Fn5028(m, 8986334)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	bH = kl
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kr + 1
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, ks, kt, ku, 16, 0)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto ct
cu:
	Z = 1
	goto B
cv:
	Z = 0
	goto B
cx:
	Z = 0
	goto B
cy:
	fy = 0
	fz = *(*int32)(unsafe.Add(a, uint32(w)))
	if fz&1 != 0 {
		B = fy
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fz | 1
	B = fy
	goto k
cz:
	aa = 1
	goto C
cA:
	aa = 0
	goto C
cC:
	aa = 0
	goto C
cH:
	m.StepsLeft = b - 1
	fJ = Fn5447(m, C)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if fJ == 0 {
		goto cI
	}
	bP = fJ
cJ:
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	s = Fn5512(m, kE, bP, -1)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[kG].(func(*base.Module, int32))(m, bP)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if s == 0 {
		goto cK
	}
cL:
	fK = 8741585
	if s == fK {
		goto cM
	}
	if s == 0 {
		goto cN
	}
	bQ = s
	bR = fK
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fL != kN {
		goto cP
	}
	fM = 1
	if fL != 0 {
		bQ = bQ + fM
		bR = bR + fM
		goto cO
	}
	ac = 1
E:
	if ac != 0 {
		goto cQ
	}
	fP = 8741583
	if s == fP {
		goto cR
	}
	if s == 0 {
		goto cS
	}
	bS = s
	bT = fP
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if fQ != kO {
		goto cU
	}
	fR = 1
	if fQ != 0 {
		bS = bS + fR
		bT = bT + fR
		goto cT
	}
	ad = 1
F:
	if ad != 0 {
		D = 0
		goto l
	}
	fS = 0
	m.StepsLeft = b - 1
	Fn5849(m, l0, 1701, C, fS, 8905618, s, fS)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	D = 1
	goto l
bt:
	bM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fF = 8443255
	if bM == fF {
		goto cV
	}
	if bM == 0 {
		goto cW
	}
	bN = bM
	bO = fF
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fG != kA {
		goto cY
	}
	fH = 1
	if fG != 0 {
		bN = bN + fH
		bO = bO + fH
		goto cX
	}
	ab = 1
G:
	if ab != 0 {
		goto cH
	}
	goto bu
cV:
	ab = 1
	goto G
cW:
	ab = 0
	goto G
cY:
	ab = 0
	goto G
cI:
	m.StepsLeft = b - 1
	kC = Fn5028(m, 8986334)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	bP = kC
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kI + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, kJ, kK, kL, 16, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto cL
cM:
	ac = 1
	goto E
cN:
	ac = 0
	goto E
cP:
	ac = 0
	goto E
cQ:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(w)))
	if fO&2 != 0 {
		D = fN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fO | 2
	D = fN
	goto l
cR:
	ad = 1
	goto F
cS:
	ad = 0
	goto F
cU:
	ad = 0
	goto F
cZ:
	m.StepsLeft = b - 1
	fY = Fn5447(m, E)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if fY == 0 {
		goto c0
	}
	bX = fY
c1:
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bY = Fn5512(m, kV, bX, -1)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[kX].(func(*base.Module, int32))(m, bX)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if bY == 0 {
		goto c2
	}
c3:
	m.StepsLeft = b - 1
	bZ = Fn5850(m, bY, w, 4, 8, -1, 16, 32)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	switch bZ + 1 {
	case 0:
		k = bZ
		goto d
	case 1:
		af = bZ
		goto aQ
	default:
	}
	fZ = 0
	m.StepsLeft = b - 1
	Fn5849(m, l0, 3037, E, fZ, 8910755, bY, fZ)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	af = 1
	goto aQ
bw:
	bU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fU = 8443276
	if bU == fU {
		goto c4
	}
	if bU == 0 {
		goto c5
	}
	bV = bU
	bW = fU
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fV != kR {
		goto c7
	}
	fW = 1
	if fV != 0 {
		bV = bV + fW
		bW = bW + fW
		goto c6
	}
	ae = 1
H:
	if ae != 0 {
		goto cZ
	}
	goto bx
c4:
	ae = 1
	goto H
c5:
	ae = 0
	goto H
c7:
	ae = 0
	goto H
c0:
	m.StepsLeft = b - 1
	kT = Fn5028(m, 8986334)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	bX = kT
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kZ + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, k0, k1, k2, 16, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto c3
c8:
	m.StepsLeft = b - 1
	f5 = Fn5447(m, F)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if f5 == 0 {
		goto c9
	}
	b3 = f5
da:
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	b4 = Fn5512(m, lb, b3, -1)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[ld].(func(*base.Module, int32))(m, b3)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if b4 == 0 {
		goto db
	}
dc:
	f6 = -1
	m.StepsLeft = b - 1
	b5 = Fn5850(m, b4, w, 64, 128, 256, f6, f6)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	switch b5 + 1 {
	case 0:
		k = b5
		goto d
	case 1:
		l = b5
		goto e
	default:
	}
	f7 = 0
	m.StepsLeft = b - 1
	Fn5849(m, l0, 3037, F, f7, 8910569, b4, f7)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	l = 1
	goto e
bz:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f1 = 8443289
	if b0 == f1 {
		goto dd
	}
	if b0 == 0 {
		goto de
	}
	b1 = b0
	b2 = f1
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if f2 != k7 {
		goto dg
	}
	f3 = 1
	if f2 != 0 {
		b1 = b1 + f3
		b2 = b2 + f3
		goto df
	}
	ag = 1
I:
	if ag != 0 {
		goto c8
	}
	goto bA
dd:
	ag = 1
	goto I
de:
	ag = 0
	goto I
dg:
	ag = 0
	goto I
c9:
	m.StepsLeft = b - 1
	k9 = Fn5028(m, 8986334)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	b3 = k9
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lf + 1
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	li = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, lg, lh, li, 16, 0)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto dc
bB:
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b6 = lm
	goto bC
bD:
	k = 0
	goto d
aS:
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if pQ != 0 {
		v = br
		goto g
	}
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if lR != pR {
		v = br
		goto g
	}
	g = br
	goto c
m:
	br = 0
	goto aS
h:
	d = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if m6 == 0 {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hy = 8662822
	if dk == hy {
		goto dh
	}
	if dk == 0 {
		goto di
	}
	dl = dk
	dm = hy
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if hz != m7 {
		goto dk
	}
	hA = 1
	if hz != 0 {
		dl = dl + hA
		dm = dm + hA
		goto dj
	}
	aK = 1
K:
	if aK == 0 {
		goto aT
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(m8)+8))
	hB = 8771741
	if dn == hB {
		goto dl
	}
	if dn == 0 {
		goto dm
	}
	do = dn
	dp = hB
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if hC != m9 {
		goto do
	}
	hD = 1
	if hC != 0 {
		do = do + hD
		dp = dp + hD
		goto dn
	}
	aL = 1
L:
	if aL == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	na = Fn5857(m, l0, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
b:
	S = d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if j == 0 {
		v = h
		goto g
	}
	pG = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if pG == 0 {
		d = j
		goto J
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jR = 8563962
	if e0 == jR {
		goto dp
	}
	if e0 == 0 {
		goto dq
	}
	e1 = e0
	e2 = jR
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if jS != pH {
		goto ds
	}
	jT = 1
	if jS != 0 {
		e1 = e1 + jT
		e2 = e2 + jT
		goto dr
	}
	bo = 1
M:
	if bo == 0 {
		d = j
		goto J
	}
	pI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	e3 = *(*int32)(unsafe.Add(a, uint32(pI)+8))
	jU = 8771741
	if e3 == jU {
		goto dt
	}
	if e3 == 0 {
		goto du
	}
	e4 = e3
	e5 = jU
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if jV != pJ {
		goto dw
	}
	jW = 1
	if jV != 0 {
		e4 = e4 + jW
		e5 = e5 + jW
		goto dv
	}
	bp = 1
N:
	if bp == 0 {
		d = j
		goto J
	}
	m.StepsLeft = b - 1
	bq = Fn5851(m, l0, j, 1)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if pL == 0 {
		goto dx
	}
	if bq == 0 {
		S = j
		goto n
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bq)))
	pM = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[pM].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if jX == 0 {
		S = j
		goto n
	}
	e6 = jX
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e6)))
	pO = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[pO].(func(*base.Module, int32))(m, e6)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if jY != 0 {
		e6 = jY
		goto dy
	}
	S = j
	goto n
bF:
	ah = 1
	goto r
bG:
	ah = 0
	goto r
bI:
	ah = 0
	goto r
bJ:
	lp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(lp)+8))
	gd = 8771741
	if ca == gd {
		goto dz
	}
	if ca == 0 {
		goto dA
	}
	cb = ca
	cc = gd
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if ge != lq {
		goto dC
	}
	gf = 1
	if ge != 0 {
		cb = cb + gf
		cc = cc + gf
		goto dB
	}
	ai = 1
O:
	if ai != 0 {
		goto w
	}
	goto bK
dz:
	ai = 1
	goto O
dA:
	ai = 0
	goto O
dC:
	ai = 0
	goto O
bL:
	aj = 1
	goto s
bM:
	aj = 0
	goto s
bO:
	aj = 0
	goto s
bP:
	lt = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	gj = 8771741
	if cg == gj {
		goto dD
	}
	if cg == 0 {
		goto dE
	}
	ch = cg
	ci = gj
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if gk != lu {
		goto dG
	}
	gl = 1
	if gk != 0 {
		ch = ch + gl
		ci = ci + gl
		goto dF
	}
	ak = 1
P:
	if ak != 0 {
		goto w
	}
	goto bQ
dD:
	ak = 1
	goto P
dE:
	ak = 0
	goto P
dG:
	ak = 0
	goto P
bR:
	al = 1
	goto t
bS:
	al = 0
	goto t
bU:
	al = 0
	goto t
bV:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(lx)+8))
	gq = 8771741
	if cm == gq {
		goto dH
	}
	if cm == 0 {
		goto dI
	}
	cn = cm
	co = gq
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if gr != ly {
		goto dK
	}
	gs = 1
	if gr != 0 {
		cn = cn + gs
		co = co + gs
		goto dJ
	}
	am = 1
Q:
	if am != 0 {
		goto w
	}
	goto bW
dH:
	am = 1
	goto Q
dI:
	am = 0
	goto Q
dK:
	am = 0
	goto Q
bX:
	an = 1
	goto u
bY:
	an = 0
	goto u
b0:
	an = 0
	goto u
b1:
	ao = 1
	goto v
b2:
	ao = 0
	goto v
b4:
	ao = 0
	goto v
aR:
	lN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lN == 0 {
		g = h
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gH = 8427799
	if cC == gH {
		goto dL
	}
	if cC == 0 {
		goto dM
	}
	cD = cC
	cE = gH
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if gI != lO {
		goto dO
	}
	gJ = 1
	if gI != 0 {
		cD = cD + gJ
		cE = cE + gJ
		goto dN
	}
	as = 1
R:
	if as == 0 {
		goto aU
	}
	lP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(lP)+8))
	gK = 8771741
	if cF == gK {
		goto dP
	}
	if cF == 0 {
		goto dQ
	}
	cG = cF
	cH = gK
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gL != lQ {
		goto dS
	}
	gM = 1
	if gL != 0 {
		cG = cG + gM
		cH = cH + gM
		goto dR
	}
	at = 1
S:
	if at == 0 {
		goto aU
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cI
	gN = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if gN != 0 {
		goto dT
	}
dU:
	m.StepsLeft = b - 1
	lX = Fn5989(m, 29)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lZ = Fn5853(m, l0, e, 8702837, lX, c+136)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g2 = Fn5989(m, 29)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if lZ != 0 {
		goto dV
	}
	m.StepsLeft = b - 1
	l8 = Fn5853(m, l0, e, 8568643, g2, c+132)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if l8 != 0 {
		goto dW
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == 0 {
		goto T
	}
	mf = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if mf == 0 {
		aA = t
		goto U
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	g5 = 8563962
	if cV == g5 {
		goto dX
	}
	if cV == 0 {
		goto dY
	}
	cW = cV
	cX = g5
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if g6 != mg {
		goto d0
	}
	g7 = 1
	if g6 != 0 {
		cW = cW + g7
		cX = cX + g7
		goto dZ
	}
	ay = 1
V:
	if ay == 0 {
		aA = t
		goto U
	}
	mh = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	g8 = 8771741
	if cY == g8 {
		goto d1
	}
	if cY == 0 {
		goto d2
	}
	cZ = cY
	c0 = g8
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if g9 != mi {
		goto d4
	}
	ha = 1
	if g9 != 0 {
		cZ = cZ + ha
		c0 = c0 + ha
		goto d3
	}
	az = 1
W:
	if az == 0 {
		aA = t
		goto U
	}
	hb = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if hb == 0 {
		goto T
	}
	aA = hb
U:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hc
	m.StepsLeft = b - 1
	mj = Fn5837(m, c+140, hc, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	hd = 8909350
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = he
	m.StepsLeft = b - 1
	Fn5845(m, l0, aA, 3033, 2, he, hd, 0, 8978541, c+112)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if hf == 0 {
		goto T
	}
	mm = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[mm].(func(*base.Module, int32))(m, hf)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
T:
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+16))
	G = *(*int32)(unsafe.Add(a, uint32(mp)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if L != 0 {
		goto d5
	}
	if G != 0 {
		goto aV
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3065, aB, e, 8702577, aB, aB, aB)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = mu
j:
	hl = -1
	if y == hl {
		k = hl
		goto d
	}
	br = y
	goto aS
b5:
	ap = 1
	goto x
b6:
	ap = 0
	goto x
b8:
	ap = 0
	goto x
b9:
	aq = 1
	goto y
ca:
	aq = 0
	goto y
cc:
	aq = 0
	goto y
cd:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ar
	g = h
	goto c
aU:
	mQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if mQ == 0 {
		g = h
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hm = 8683793
	if c8 == hm {
		goto d6
	}
	if c8 == 0 {
		goto d7
	}
	c9 = c8
	da = hm
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if hn != mR {
		goto d9
	}
	ho = 1
	if hn != 0 {
		c9 = c9 + ho
		da = da + ho
		goto d8
	}
	aE = 1
X:
	if aE == 0 {
		goto aW
	}
	mS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	db = *(*int32)(unsafe.Add(a, uint32(mS)+8))
	hp = 8771741
	if db == hp {
		goto ea
	}
	if db == 0 {
		goto eb
	}
	dc = db
	dd = hp
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if hq != mT {
		goto ed
	}
	hr = 1
	if hq != 0 {
		dc = dc + hr
		dd = dd + hr
		goto ec
	}
	aF = 1
Y:
	if aF == 0 {
		goto aW
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aG = Fn5856(m, l0, l1, e, 2)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if aG == -1 {
		k = -1
		goto d
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if mW != 0 {
		v = aG
		goto g
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if mU != mX {
		v = aG
		goto g
	}
	g = aG
	goto c
dL:
	as = 1
	goto R
dM:
	as = 0
	goto R
dO:
	as = 0
	goto R
dP:
	at = 1
	goto S
dQ:
	at = 0
	goto S
dS:
	at = 0
	goto S
dT:
	x = gN
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if gO == 0 {
		goto ef
	}
	cS = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	gY = 8771741
	if cS == gY {
		goto eg
	}
	if cS == 0 {
		goto eh
	}
	cT = cS
	cU = gY
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if gZ != lV {
		goto ej
	}
	g0 = 1
	if gZ != 0 {
		cT = cT + g0
		cU = cU + g0
		goto ei
	}
	ax = 1
Z:
	if ax == 0 {
		goto o
	}
ek:
	m.StepsLeft = b - 1
	Fn5852(m, l0, x)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
o:
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if g1 != 0 {
		x = g1
		goto ee
	}
	goto dU
ef:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gP = 8716104
	if cJ == gP {
		goto el
	}
	if cJ == 0 {
		goto em
	}
	cK = cJ
	cL = gP
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if gQ != lS {
		goto eo
	}
	gR = 1
	if gQ != 0 {
		cK = cK + gR
		cL = cL + gR
		goto en
	}
	au = 1
aa:
	if au != 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gS = 8702837
	if cM == gS {
		goto ep
	}
	if cM == 0 {
		goto eq
	}
	cN = cM
	cO = gS
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if gT != lT {
		goto es
	}
	gU = 1
	if gT != 0 {
		cN = cN + gU
		cO = cO + gU
		goto er
	}
	av = 1
ab:
	if av != 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gV = 8568643
	if cP == gV {
		goto et
	}
	if cP == 0 {
		goto eu
	}
	cQ = cP
	cR = gV
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if gW != lU {
		goto ew
	}
	gX = 1
	if gW != 0 {
		cQ = cQ + gX
		cR = cR + gX
		goto ev
	}
	aw = 1
ac:
	if aw == 0 {
		goto ek
	}
	goto o
el:
	au = 1
	goto aa
em:
	au = 0
	goto aa
eo:
	au = 0
	goto aa
ep:
	av = 1
	goto ab
eq:
	av = 0
	goto ab
es:
	av = 0
	goto ab
et:
	aw = 1
	goto ac
eu:
	aw = 0
	goto ac
ew:
	aw = 0
	goto ac
eg:
	ax = 1
	goto Z
eh:
	ax = 0
	goto Z
ej:
	ax = 0
	goto Z
dV:
	g3 = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn5849(m, l0, 3037, e, g2, g3, l5, g3)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = l7
	goto j
dW:
	m.StepsLeft = b - 1
	ma = Fn5989(m, 29)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	g4 = 0
	mc = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	Fn5849(m, l0, 3037, e, ma, g4, mc, g4)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = me
	goto j
dX:
	ay = 1
	goto V
dY:
	ay = 0
	goto V
d0:
	ay = 0
	goto V
d1:
	az = 1
	goto W
d2:
	az = 0
	goto W
d4:
	az = 0
	goto W
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if c4 == 0 {
		goto ex
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	mw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	c5 = Fn5463(m, mw, e)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if c5 == 0 {
		goto ey
	}
	m.StepsLeft = b - 1
	mC = Fn5176(m, c4, c5)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[mE].(func(*base.Module, int32))(m, c5)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	aC = mC
ez:
	if aC == 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	mG = Fn5512(m, mv, aC, -1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[mI].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	c6 = mG
eB:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c6
	aD = c6
eC:
	c7 = 0
	m.StepsLeft = b - 1
	hi = Fn5841(m, l0, 1, aD, c7, c7, c7, e, G, L, c+128)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if hi != 0 {
		y = hi
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hj = 0
	if O|base.B2i32(aD == hj) == hj {
		goto eD
	}
	if O == 0 {
		goto m
	}
	mM = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if mM == 0 {
		goto m
	}
	mN = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if mN != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	mO = Fn5855(m, l0, l1, O)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	y = mO
	goto j
d5:
	if G == L {
		goto eE
	}
	if G == 0 {
		goto eF
	}
	if L == 0 {
		goto eG
	}
	c1 = G
	c2 = L
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if hg != mq {
		goto eI
	}
	hh = 1
	if hg != 0 {
		c1 = c1 + hh
		c2 = c2 + hh
		goto eH
	}
	N = 1
p:
	if N == 0 {
		goto aV
	}
	c3 = 0
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3064, c3, e, 8771338, G, c3, c3)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = ms
	goto j
eE:
	N = 1
	goto p
eF:
	N = 0
	goto p
eG:
	N = 0
	goto p
eI:
	N = 0
	goto p
ex:
	aD = 0
	goto eC
ey:
	my = *(*int32)(unsafe.Add(a, uint32(e)+32))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+72))
	m.StepsLeft = b - 1
	mA = Fn5176(m, c4, mz)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	aC = mA
	goto ez
eA:
	c6 = 0
	goto eB
eD:
	hk = 0
	m.StepsLeft = b - 1
	Fn5844(m, l0, 3084, e, 8427742, aD, hk, hk)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto m
aW:
	mY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if mY == 0 {
		g = h
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hs = 8665743
	if de == hs {
		goto eJ
	}
	if de == 0 {
		goto eK
	}
	df = de
	dg = hs
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if ht != mZ {
		goto eM
	}
	hu = 1
	if ht != 0 {
		df = df + hu
		dg = dg + hu
		goto eL
	}
	aH = 1
ad:
	if aH == 0 {
		g = h
		goto c
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(m0)+8))
	hv = 8771741
	if dh == hv {
		goto eN
	}
	if dh == 0 {
		goto eO
	}
	di = dh
	dj = hv
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if hw != m1 {
		goto eQ
	}
	hx = 1
	if hw != 0 {
		di = di + hx
		dj = dj + hx
		goto eP
	}
	aI = 1
ae:
	if aI == 0 {
		g = h
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aJ = Fn5856(m, l0, l1, e, 3)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if aJ == -1 {
		k = -1
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if m4 != 0 {
		v = aJ
		goto g
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if m2 != m5 {
		v = aJ
		goto g
	}
	g = aJ
	goto c
d6:
	aE = 1
	goto X
d7:
	aE = 0
	goto X
d9:
	aE = 0
	goto X
ea:
	aF = 1
	goto Y
eb:
	aF = 0
	goto Y
ed:
	aF = 0
	goto Y
eJ:
	aH = 1
	goto ad
eK:
	aH = 0
	goto ad
eM:
	aH = 0
	goto ad
eN:
	aI = 1
	goto ae
eO:
	aI = 0
	goto ae
eQ:
	aI = 0
	goto ae
f:
	pA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = jN
	m.StepsLeft = b - 1
	pB = Fn5837(m, c+140, jN, pA)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	jO = 8910419
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c))) = jP
	m.StepsLeft = b - 1
	Fn5845(m, l0, d, 3033, 2, jP, jO, 0, 8978541, c)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if jQ == 0 {
		goto b
	}
	pE = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[pE].(func(*base.Module, int32))(m, jQ)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	goto b
aT:
	nc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if nc == 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hE = 8663572
	if dq == hE {
		goto eR
	}
	if dq == 0 {
		goto eS
	}
	dr = dq
	ds = hE
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if hF != nd {
		goto eU
	}
	hG = 1
	if hF != 0 {
		dr = dr + hG
		ds = ds + hG
		goto eT
	}
	aM = 1
af:
	if aM == 0 {
		goto aX
	}
	ne = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(ne)+8))
	hH = 8771741
	if dt == hH {
		goto eV
	}
	if dt == 0 {
		goto eW
	}
	du = dt
	dv = hH
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if hI != nf {
		goto eY
	}
	hJ = 1
	if hI != 0 {
		du = du + hJ
		dv = dv + hJ
		goto eX
	}
	aN = 1
ag:
	if aN == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	ng = Fn5858(m, l0, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto b
dh:
	aK = 1
	goto K
di:
	aK = 0
	goto K
dk:
	aK = 0
	goto K
dl:
	aL = 1
	goto L
dm:
	aL = 0
	goto L
do:
	aL = 0
	goto L
aX:
	ni = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ni == 0 {
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hK = 8440903
	if dw == hK {
		goto eZ
	}
	if dw == 0 {
		goto e0
	}
	dx = dw
	dy = hK
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if hL != nj {
		goto e2
	}
	hM = 1
	if hL != 0 {
		dx = dx + hM
		dy = dy + hM
		goto e1
	}
	aO = 1
ah:
	if aO == 0 {
		goto aY
	}
	nk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(nk)+8))
	hN = 8771741
	if dz == hN {
		goto e3
	}
	if dz == 0 {
		goto e4
	}
	dA = dz
	dB = hN
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if hO != nl {
		goto e6
	}
	hP = 1
	if hO != 0 {
		dA = dA + hP
		dB = dB + hP
		goto e5
	}
	aP = 1
ai:
	if aP == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	nm = Fn5859(m, l0, l1, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto b
eR:
	aM = 1
	goto af
eS:
	aM = 0
	goto af
eU:
	aM = 0
	goto af
eV:
	aN = 1
	goto ag
eW:
	aN = 0
	goto ag
eY:
	aN = 0
	goto ag
aY:
	no = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if no == 0 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hQ = 8643060
	if dC == hQ {
		goto e7
	}
	if dC == 0 {
		goto e8
	}
	dD = dC
	dE = hQ
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if hR != np {
		goto fa
	}
	hS = 1
	if hR != 0 {
		dD = dD + hS
		dE = dE + hS
		goto e9
	}
	aQ = 1
aj:
	if aQ == 0 {
		goto aZ
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(nq)+8))
	hT = 8771741
	if dF == hT {
		goto fb
	}
	if dF == 0 {
		goto fc
	}
	dG = dF
	dH = hT
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if hU != nr {
		goto fe
	}
	hV = 1
	if hU != 0 {
		dG = dG + hV
		dH = dH + hV
		goto fd
	}
	aR = 1
ak:
	if aR == 0 {
		goto aZ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if hW != 0 {
		goto ff
	}
fg:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h1
	m.StepsLeft = b - 1
	nu = Fn5837(m, c+140, h1, d)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	h2 = 8671177
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h3
	m.StepsLeft = b - 1
	Fn5845(m, l0, d, 3036, 2, h3, h2, 0, 8979185, c+48)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if h4 == 0 {
		goto b
	}
	nx = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[nx].(func(*base.Module, int32))(m, h4)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto b
eZ:
	aO = 1
	goto ah
e0:
	aO = 0
	goto ah
e2:
	aO = 0
	goto ah
e3:
	aP = 1
	goto ai
e4:
	aP = 0
	goto ai
e6:
	aP = 0
	goto ai
aZ:
	oI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if oI == 0 {
		goto f
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+8))
	je = 8542122
	if ex == je {
		goto fh
	}
	if ex == 0 {
		goto fi
	}
	ey = ex
	ez = je
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if jf != oJ {
		goto fk
	}
	jg = 1
	if jf != 0 {
		ey = ey + jg
		ez = ez + jg
		goto fj
	}
	be = 1
al:
	if be == 0 {
		goto a0
	}
	oK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eA = *(*int32)(unsafe.Add(a, uint32(oK)+8))
	jh = 8771741
	if eA == jh {
		goto fl
	}
	if eA == 0 {
		goto fm
	}
	eB = eA
	eC = jh
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if ji != oL {
		goto fo
	}
	jj = 1
	if ji != 0 {
		eB = eB + jj
		eC = eC + jj
		goto fn
	}
	bf = 1
am:
	if bf == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn5865(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto b
e7:
	aQ = 1
	goto aj
e8:
	aQ = 0
	goto aj
fa:
	aQ = 0
	goto aj
fb:
	aR = 1
	goto ak
fc:
	aR = 0
	goto ak
fe:
	aR = 0
	goto ak
fp:
	m.StepsLeft = b - 1
	nz = Fn5989(m, 22)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nB = Fn5848(m, l0, z, nz, c+136)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if nB != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	h5 = 8480841
	if aT == h5 {
		goto fq
	}
	if aT == 0 {
		goto fr
	}
	dL = aT
	dM = h5
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if h6 != nD {
		goto ft
	}
	h7 = 1
	if h6 != 0 {
		dL = dL + h7
		dM = dM + h7
		goto fs
	}
	aU = 1
an:
	if aU != 0 {
		goto fu
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ib = 8700969
	if dN == ib {
		goto fv
	}
	if dN == 0 {
		goto fw
	}
	dO = dN
	dP = ib
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if ic != nN {
		goto fy
	}
	id = 1
	if ic != 0 {
		dO = dO + id
		dP = dP + id
		goto fx
	}
	aW = 1
ao:
	if aW == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, c+140, l0, d)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	ie = Fn5042(m, nP, 8920497)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ie
	m.StepsLeft = b - 1
	ig = Fn5042(m, ie, 8980603)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ig
	aX = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, 3057, d, aX, ig, 8700969, aX, aX, aX)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if ih == 0 {
		goto a1
	}
	nT = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[nT].(func(*base.Module, int32))(m, ih)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
a1:
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	f = Fn5860(m, l0, aT, nV, d, 1)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	nX = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = nX | 1
	ii = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ii == 0 {
		goto fz
	}
	o = ii
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if ij == 0 {
		goto fB
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	iz = 8771741
	if d5 == iz {
		goto fC
	}
	if d5 == 0 {
		goto fD
	}
	d6 = d5
	d7 = iz
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if iA != n3 {
		goto fF
	}
	iB = 1
	if iA != 0 {
		d6 = d6 + iB
		d7 = d7 + iB
		goto fE
	}
	a3 = 1
ap:
	if a3 == 0 {
		goto i
	}
fG:
	m.StepsLeft = b - 1
	Fn5852(m, l0, o)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
i:
	iC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if iC != 0 {
		o = iC
		goto fA
	}
	a4 = f + 24
	d8 = f + 28
	iD = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iD == 0 {
		a6 = a4
		ec = d8
		goto a2
	}
	P = iD
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if n5 == 0 {
		goto fI
	}
fJ:
	iH = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if iH != 0 {
		P = iH
		goto fH
	}
	a6 = a4
	ec = d8
a2:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = iI
	*(*int32)(unsafe.Add(a, uint32(a6))) = iI
	iJ = a6
fK:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iK == 0 {
		goto a3
	}
	Q = iK
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	if n9 == 0 {
		goto fM
	}
fN:
	iO = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if iO != 0 {
		Q = iO
		goto fL
	}
a3:
	m.StepsLeft = b - 1
	eg = Fn5477(m, d, 8717133)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if eg == 0 {
		goto fO
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	iP = Fn5512(m, oe, eg, -1)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[og].(func(*base.Module, int32))(m, eg)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = iP
	iQ = f + 44
	if iP == 0 {
		eh = iQ
		goto a4
	}
	oi = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = oi | 512
	eh = iQ
a4:
	iR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iR == 0 {
		goto aq
	}
	H = iR
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if oj == 0 {
		goto fQ
	}
fR:
	iV = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if iV != 0 {
		H = iV
		goto fP
	}
aq:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto b
	}
	op = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if op == 0 {
		i = p
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iW = 8563962
	if el == iW {
		goto fS
	}
	if el == 0 {
		goto fT
	}
	em = el
	en = iW
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if iX != oq {
		goto fV
	}
	iY = 1
	if iX != 0 {
		em = em + iY
		en = en + iY
		goto fU
	}
	a9 = 1
as:
	if a9 == 0 {
		i = p
		goto ar
	}
	or = *(*int32)(unsafe.Add(a, uint32(p)+36))
	eo = *(*int32)(unsafe.Add(a, uint32(or)+8))
	iZ = 8771741
	if eo == iZ {
		goto fW
	}
	if eo == 0 {
		goto fX
	}
	ep = eo
	eq = iZ
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if i0 != os {
		goto fZ
	}
	i1 = 1
	if i0 != 0 {
		ep = ep + i1
		eq = eq + i1
		goto fY
	}
	ba = 1
at:
	if ba == 0 {
		i = p
		goto ar
	}
	m.StepsLeft = b - 1
	ot = Fn5851(m, l0, p, 1)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ot
	i2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if i2 == 0 {
		goto b
	}
	i = i2
ar:
	ov = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ov == 0 {
		bd = i
		goto au
	}
	er = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i3 = 8663572
	if er == i3 {
		goto f0
	}
	if er == 0 {
		goto f1
	}
	es = er
	et = i3
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if i4 != ow {
		goto f3
	}
	i5 = 1
	if i4 != 0 {
		es = es + i5
		et = et + i5
		goto f2
	}
	bb = 1
av:
	if bb == 0 {
		bd = i
		goto au
	}
	ox = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(ox)+8))
	i6 = 8771741
	if eu == i6 {
		goto f4
	}
	if eu == 0 {
		goto f5
	}
	ev = eu
	ew = i6
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if i7 != oy {
		goto f7
	}
	i8 = 1
	if i7 != 0 {
		ev = ev + i8
		ew = ew + i8
		goto f6
	}
	bc = 1
aw:
	if bc == 0 {
		bd = i
		goto au
	}
	oz = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if oz != 0 {
		goto f8
	}
	m.StepsLeft = b - 1
	oB = Fn5858(m, l0, l1, i, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = oB
f9:
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if i9 == 0 {
		goto b
	}
	bd = i9
au:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ja
	m.StepsLeft = b - 1
	oD = Fn5837(m, c+140, ja, d)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	jb = 8909364
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jc
	m.StepsLeft = b - 1
	Fn5845(m, l0, bd, 3033, 2, jc, jb, 0, 8978541, c - -64)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if jd == 0 {
		goto b
	}
	oG = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[oG].(func(*base.Module, int32))(m, jd)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto b
ff:
	z = hW
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if ns == 0 {
		goto gb
	}
gc:
	h0 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if h0 != 0 {
		z = h0
		goto ga
	}
	goto fg
gb:
	dI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hX = 8671177
	if dI == hX {
		goto gd
	}
	if dI == 0 {
		goto ge
	}
	dJ = dI
	dK = hX
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if hY != nt {
		goto gg
	}
	hZ = 1
	if hY != 0 {
		dJ = dJ + hZ
		dK = dK + hZ
		goto gf
	}
	aS = 1
ax:
	if aS != 0 {
		goto fp
	}
	goto gc
gd:
	aS = 1
	goto ax
ge:
	aS = 0
	goto ax
gg:
	aS = 0
	goto ax
fq:
	aU = 1
	goto an
fr:
	aU = 0
	goto an
ft:
	aU = 0
	goto an
fu:
	m.StepsLeft = b - 1
	nE = Fn5989(m, 22)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, c+140, l0, z)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	h8 = Fn5042(m, nH, 8919046)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h8
	m.StepsLeft = b - 1
	h9 = Fn5042(m, h8, 8980603)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h9
	j1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = j1
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = j1
	m.StepsLeft = b - 1
	Fn5845(m, l0, z, 3056, 2, aV, aV, aV, h9, c+80)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if ia == 0 {
		goto b
	}
	nL = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[nL].(func(*base.Module, int32))(m, ia)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto b
fv:
	aW = 1
	goto ao
fw:
	aW = 0
	goto ao
fy:
	aW = 0
	goto ao
gh:
	m.StepsLeft = b - 1
	n7 = Fn5861(m, l0, l1, P, d8, a4)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	iJ = a4
	goto fK
fz:
	a6 = f + 24
	ec = f + 28
	goto a2
fB:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ik = 8716104
	if dQ == ik {
		goto gi
	}
	if dQ == 0 {
		goto gj
	}
	dR = dQ
	dS = ik
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if il != nY {
		goto gl
	}
	im = 1
	if il != 0 {
		dR = dR + im
		dS = dS + im
		goto gk
	}
	aY = 1
ay:
	if aY != 0 {
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	in = 8443218
	if dT == in {
		goto gm
	}
	if dT == 0 {
		goto gn
	}
	dU = dT
	dV = in
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if io != nZ {
		goto gq
	}
	ip = 1
	if io != 0 {
		dU = dU + ip
		dV = dV + ip
		goto gp
	}
	aZ = 1
az:
	if aZ != 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iq = 8717133
	if dW == iq {
		goto gr
	}
	if dW == 0 {
		goto gs
	}
	dX = dW
	dY = iq
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if ir != n0 {
		goto gu
	}
	is = 1
	if ir != 0 {
		dX = dX + is
		dY = dY + is
		goto gt
	}
	a0 = 1
aA:
	if a0 != 0 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	it = 8671177
	if dZ == it {
		goto gv
	}
	if dZ == 0 {
		goto gw
	}
	d0 = dZ
	d1 = it
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if iu != n1 {
		goto gy
	}
	iv = 1
	if iu != 0 {
		d0 = d0 + iv
		d1 = d1 + iv
		goto gx
	}
	a1 = 1
aB:
	if a1 != 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iw = 8662809
	if d2 == iw {
		goto gz
	}
	if d2 == 0 {
		goto gA
	}
	d3 = d2
	d4 = iw
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if ix != n2 {
		goto gC
	}
	iy = 1
	if ix != 0 {
		d3 = d3 + iy
		d4 = d4 + iy
		goto gB
	}
	a2 = 1
aC:
	if a2 == 0 {
		goto fG
	}
	goto i
gi:
	aY = 1
	goto ay
gj:
	aY = 0
	goto ay
gl:
	aY = 0
	goto ay
gm:
	aZ = 1
	goto az
gn:
	aZ = 0
	goto az
gq:
	aZ = 0
	goto az
gr:
	a0 = 1
	goto aA
gs:
	a0 = 0
	goto aA
gu:
	a0 = 0
	goto aA
gv:
	a1 = 1
	goto aB
gw:
	a1 = 0
	goto aB
gy:
	a1 = 0
	goto aB
gz:
	a2 = 1
	goto aC
gA:
	a2 = 0
	goto aC
gC:
	a2 = 0
	goto aC
fC:
	a3 = 1
	goto ap
fD:
	a3 = 0
	goto ap
fF:
	a3 = 0
	goto ap
fI:
	d9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	iE = 8662809
	if d9 == iE {
		goto gD
	}
	if d9 == 0 {
		goto gE
	}
	ea = d9
	eb = iE
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if iF != n6 {
		goto gG
	}
	iG = 1
	if iF != 0 {
		ea = ea + iG
		eb = eb + iG
		goto gF
	}
	a5 = 1
aD:
	if a5 != 0 {
		goto gh
	}
	goto fJ
gD:
	a5 = 1
	goto aD
gE:
	a5 = 0
	goto aD
gG:
	a5 = 0
	goto aD
gH:
	m.StepsLeft = b - 1
	ob = Fn5847(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	goto a3
fM:
	ed = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	iL = 8716104
	if ed == iL {
		goto gI
	}
	if ed == 0 {
		goto gJ
	}
	ee = ed
	ef = iL
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if iM != oa {
		goto gL
	}
	iN = 1
	if iM != 0 {
		ee = ee + iN
		ef = ef + iN
		goto gK
	}
	a7 = 1
aE:
	if a7 != 0 {
		goto gH
	}
	goto fN
gI:
	a7 = 1
	goto aE
gJ:
	a7 = 0
	goto aE
gL:
	a7 = 0
	goto aE
fO:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	eh = f + 44
	goto a4
gM:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	if ol&2 != 0 {
		goto gN
	}
	m.StepsLeft = b - 1
	on = Fn5863(m, l0, H)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = on
	goto aq
fQ:
	ei = *(*int32)(unsafe.Add(a, uint32(H)+8))
	iS = 8443218
	if ei == iS {
		goto gO
	}
	if ei == 0 {
		goto gP
	}
	ej = ei
	ek = iS
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if iT != ok {
		goto gR
	}
	iU = 1
	if iT != 0 {
		ej = ej + iU
		ek = ek + iU
		goto gQ
	}
	a8 = 1
aF:
	if a8 != 0 {
		goto gM
	}
	goto fR
gO:
	a8 = 1
	goto aF
gP:
	a8 = 0
	goto aF
gR:
	a8 = 0
	goto aF
gN:
	m.StepsLeft = b - 1
	Fn5862(m, l0, f, H)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto aq
fS:
	a9 = 1
	goto as
fT:
	a9 = 0
	goto as
fV:
	a9 = 0
	goto as
fW:
	ba = 1
	goto at
fX:
	ba = 0
	goto at
fZ:
	ba = 0
	goto at
f0:
	bb = 1
	goto av
f1:
	bb = 0
	goto av
f3:
	bb = 0
	goto av
f4:
	bc = 1
	goto aw
f5:
	bc = 0
	goto aw
f7:
	bc = 0
	goto aw
f8:
	m.StepsLeft = b - 1
	Fn5864(m, l0, 3055, d, i, 8636876, 0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto f9
a0:
	oN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if oN == 0 {
		goto f
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jk = 8542079
	if eD == jk {
		goto gS
	}
	if eD == 0 {
		goto gT
	}
	eE = eD
	eF = jk
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if jl != oO {
		goto gV
	}
	jm = 1
	if jl != 0 {
		eE = eE + jm
		eF = eF + jm
		goto gU
	}
	bg = 1
aG:
	if bg == 0 {
		goto a5
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eG = *(*int32)(unsafe.Add(a, uint32(oP)+8))
	jn = 8771741
	if eG == jn {
		goto gW
	}
	if eG == 0 {
		goto gX
	}
	eH = eG
	eI = jn
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if jo != oQ {
		goto gZ
	}
	jp = 1
	if jo != 0 {
		eH = eH + jp
		eI = eI + jp
		goto gY
	}
	bh = 1
aH:
	if bh == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn5866(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	goto b
fh:
	be = 1
	goto al
fi:
	be = 0
	goto al
fk:
	be = 0
	goto al
fl:
	bf = 1
	goto am
fm:
	bf = 0
	goto am
fo:
	bf = 0
	goto am
a5:
	oS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if oS == 0 {
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jq = 8563964
	if eJ == jq {
		goto g0
	}
	if eJ == 0 {
		goto g1
	}
	eK = eJ
	eL = jq
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if jr != oT {
		goto g3
	}
	js = 1
	if jr != 0 {
		eK = eK + js
		eL = eL + js
		goto g2
	}
	bi = 1
aI:
	if bi == 0 {
		goto f
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eM = *(*int32)(unsafe.Add(a, uint32(oU)+8))
	jt = 8771741
	if eM == jt {
		goto g4
	}
	if eM == 0 {
		goto g5
	}
	eN = eM
	eO = jt
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if ju != oV {
		goto g7
	}
	jv = 1
	if ju != 0 {
		eN = eN + jv
		eO = eO + jv
		goto g6
	}
	bj = 1
aJ:
	if bj == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	eP = Fn5477(m, d, 8671177)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if eP != 0 {
		goto g8
	}
g9:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	eQ = 0
	m.StepsLeft = b - 1
	Fn5845(m, l0, d, 1723, 2, eQ, eQ, eQ, 8964147, c+16)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto b
gS:
	bg = 1
	goto aG
gT:
	bg = 0
	goto aG
gV:
	bg = 0
	goto aG
gW:
	bh = 1
	goto aH
gX:
	bh = 0
	goto aH
gZ:
	bh = 0
	goto aH
g0:
	bi = 1
	goto aI
g1:
	bi = 0
	goto aI
g3:
	bi = 0
	goto aI
g4:
	bj = 1
	goto aJ
g5:
	bj = 0
	goto aJ
g7:
	bj = 0
	goto aJ
ha:
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o3 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	u = m.T0[o3].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if u == 0 {
		goto hb
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = jw
	*(*int32)(unsafe.Add(a, uint32(u))) = 18
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+16))
	m.StepsLeft = b - 1
	pc = Fn5867(m, pb+44, 5, u)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	if pc < 0 {
		goto hc
	}
	jx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if jx == 0 {
		goto a6
	}
	R = jx
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if pl == 0 {
		goto he
	}
hf:
	jB = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if jB != 0 {
		R = jB
		goto hd
	}
a6:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 0 {
		goto b
	}
	pp = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if pp == 0 {
		bn = q
		goto aK
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jC = 8563962
	if eU == jC {
		goto hg
	}
	if eU == 0 {
		goto hh
	}
	eV = eU
	eW = jC
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if jD != pq {
		goto hj
	}
	jE = 1
	if jD != 0 {
		eV = eV + jE
		eW = eW + jE
		goto hi
	}
	bl = 1
aL:
	if bl == 0 {
		bn = q
		goto aK
	}
	pr = *(*int32)(unsafe.Add(a, uint32(q)+36))
	eX = *(*int32)(unsafe.Add(a, uint32(pr)+8))
	jF = 8771741
	if eX == jF {
		goto hk
	}
	if eX == 0 {
		goto hl
	}
	eY = eX
	eZ = jF
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if jG != ps {
		goto hn
	}
	jH = 1
	if jG != 0 {
		eY = eY + jH
		eZ = eZ + jH
		goto hm
	}
	bm = 1
aM:
	if bm == 0 {
		bn = q
		goto aK
	}
	m.StepsLeft = b - 1
	pt = Fn5851(m, l0, q, 1)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = pt
	jI = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if jI == 0 {
		goto b
	}
	bn = jI
aK:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = jJ
	m.StepsLeft = b - 1
	pv = Fn5837(m, c+140, jJ, d)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	jK = 8909350
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jL
	m.StepsLeft = b - 1
	Fn5845(m, l0, bn, 3033, 2, jL, jK, 0, 8978541, c+32)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if jM == 0 {
		goto b
	}
	py = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[py].(func(*base.Module, int32))(m, jM)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto b
g8:
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	jw = Fn5512(m, oX, eP, -1)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[oZ].(func(*base.Module, int32))(m, eP)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	if jw != 0 {
		goto ha
	}
	goto g9
hb:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o5 + 1
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, o6, o7, o8, 16, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto b
hc:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	pe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pe + 1
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, pf, pg, ph, 16, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[pj].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	goto b
ho:
	m.StepsLeft = b - 1
	pn = Fn5847(m, l0, R)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto a6
he:
	eR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jy = 8716104
	if eR == jy {
		goto hp
	}
	if eR == 0 {
		goto hq
	}
	eS = eR
	eT = jy
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if jz != pm {
		goto hs
	}
	jA = 1
	if jz != 0 {
		eS = eS + jA
		eT = eT + jA
		goto hr
	}
	bk = 1
aN:
	if bk != 0 {
		goto ho
	}
	goto hf
hp:
	bk = 1
	goto aN
hq:
	bk = 0
	goto aN
hs:
	bk = 0
	goto aN
hg:
	bl = 1
	goto aL
hh:
	bl = 0
	goto aL
hj:
	bl = 0
	goto aL
hk:
	bm = 1
	goto aM
hl:
	bm = 0
	goto aM
hn:
	bm = 0
	goto aM
dp:
	bo = 1
	goto M
dq:
	bo = 0
	goto M
ds:
	bo = 0
	goto M
dt:
	bp = 1
	goto N
du:
	bp = 0
	goto N
dw:
	bp = 0
	goto N
dx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bq
	S = j
	goto n
}
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, r, O, P, w, e, Q, R, S, T, U, V int32
	var s, W, X, x, f, Y, Z, aa, ab, ac, ad, t, ae, af, y, g int32
	var ag, z, h, ah, d, ai, l, aj, ak, n, al, o, am, an, ao, A int32
	var ap, aq, ar, c, as, B, C, D, i, j, E, F, G, p, k, H int32
	var at, u, au, av, aw, ax, ay, q, v, az, aA int32
	if l2 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if I != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if R == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ah = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	d = m.T0[ah].(func(*base.Module, int32) int32)(m, 140)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	base.MemoryFill(m, d+4, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	ak = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	n = m.T0[ak].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = n
	if h == A {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
n:
	if z != 0 {
		goto o
	}
p:
	c = d
d:
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = c
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	j = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if j == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	E = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if E != 0 {
		i = E
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = G
	k = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if k == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	H = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if H != 0 {
		p = H
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	m.StepsLeft = b - 1
	u = Fn5842(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if u != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
	m.StepsLeft = b - 1
	Fn5820(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = u
b:
	m.StepsLeft = b
	return q
h:
	m.StepsLeft = b
	return 0
c:
	az = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
i:
	m.StepsLeft = b - 1
	J = Fn5028(m, 8945089)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn5042(m, J, 8757672)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn5042(m, L, 8980603)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch P - 1 {
	case 0:
		goto x
	case 1:
		w = 1818
		goto e
	default:
	}
y:
	if r == 0 {
		q = -1
		goto b
	}
	v = r
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, w, e, e, r, 8757695, e, e, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto y
x:
	w = 3069
	goto e
j:
	m.StepsLeft = b - 1
	S = Fn5028(m, 8945089)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn5042(m, S, 8757631)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn5042(m, U, 8980603)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch X - 1 {
	case 0:
		goto z
	case 1:
		x = 1818
		goto f
	default:
	}
A:
	if s == 0 {
		q = -1
		goto b
	}
	v = s
	goto c
f:
	f = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, x, f, f, s, 8757695, f, f, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto A
z:
	x = 3069
	goto f
k:
	m.StepsLeft = b - 1
	aa = Fn5028(m, 8945089)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn5042(m, aa, 8516645)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5042(m, ac, 8980603)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch af - 1 {
	case 0:
		goto B
	case 1:
		y = 1818
		goto g
	default:
	}
C:
	if t == 0 {
		q = -1
		goto b
	}
	v = t
	goto c
g:
	g = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, y, g, g, t, 8757695, g, g, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto C
B:
	y = 3069
	goto g
l:
	l = 0
	m.StepsLeft = b - 1
	Fn5490(m, l, l, l, 16, l)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = 0
	goto d
m:
	o = 0
	m.StepsLeft = b - 1
	Fn5490(m, o, o, o, 16, o)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 0
	an = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = 0
	goto d
o:
	m.StepsLeft = b - 1
	aq = Fn5512(m, h, z, -1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aq
	goto p
q:
	m.StepsLeft = b
	return -1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	goto w
}
func Fn5856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, g, d, bN, k, bO, ag, bP, ah, ai, bQ, dI, bR, v, aj, bS int32
	var ak, al, bT, dJ, bU, w, am, bV, an, ao, bW, dK, bX, x, dL, bY int32
	var bZ, p, dM, ap, b0, aq, ar, b1, dN, b2, y, b3, dO, dP, b4, q int32
	var dQ, as, b5, at, au, b6, dR, b7, z, b8, b9, dS, dT, ca, cb, dU int32
	var cc, dV, dW, dX, dY, dZ, d0, d1, av, d2, cd, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, A, eb, ec, ed, ee, aw, ef, ce, eg, cf, r, eh, ei int32
	var ej, ek, i, el, em, en, ax, ay, az, cg, eo, ch, s, aA, ep, aB int32
	var eq, ci, er, l, B, es, cj, et, f, eu, ev, ew, ck, ex, cl, ey int32
	var aC, C, ez, cm, eA, eB, eC, eD, cn, eE, co, eF, aD, D, eG, cp int32
	var eH, eI, n, E, F, eJ, aE, aF, cq, eK, cr, t, cs, eL, eM, eN int32
	var eO, u, o, aG, eP, eQ, ct, eR, eS, eT, eU, eV, j, h, c, eW int32
	var aH, cu, aI, aJ, cv, eX, cw, G, eY, aK, cx, aL, aM, cy, eZ, cz int32
	var H, e0, aN, cA, aO, aP, cB, e1, cC, I, e2, aQ, cD, aR, aS, cE int32
	var e3, cF, J, e4, aT, cG, aU, aV, cH, e5, cI, K, e6, aW, cJ, aX int32
	var aY, cK, e7, cL, L, e8, aZ, cM, a0, a1, cN, e9, cO, N, fa, a2 int32
	var cP, a3, a4, cQ, fb, cR, O, fc, a5, cS, a6, a7, cT, fd, cU, P int32
	var fe, a8, cV, a9, ba, cW, ff, cX, Q, fg, bb, cY, bc, bd, cZ, fh int32
	var c0, R, fi, be, c1, bf, bg, c2, fj, c3, S, fk, bh, c4, bi, bj int32
	var c5, fl, c6, T, fm, bk, c7, bl, bm, c8, fn, c9, U, fo, fp, fq int32
	var bn, da, bo, bp, db, fr, dc, V, fs, bq, dd, br, bs, de, ft, df int32
	var W, fu, fv, fw, bt, dg, bu, bv, dh, fx, di, X, fy, bw, dj, bx int32
	var by, dk, fz, dl, Y, fA, fB, bz, dm, bA, bB, dn, fC, do, Z, fD int32
	var bC, dp, bD, bE, dq, fE, dr, aa, fF, ds, dt, fG, bF, du, bG, bH int32
	var dv, fH, dw, ab, fI, bI, dx, bJ, bK, dy, fJ, dz, ac, dA, ad, dB int32
	var fK, fL, dC, dD, bL, fM, dE, fN, fO, ae, fP, fQ, dF, dG, bM, fR int32
	var dH, fS, fT, e int32
	_, _, _, _, _, _, _, _ = dO, dS, eR, eT, fo, fu, fK, fP
	af = 0
	g = m.G0
	d = g + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = af
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if bN == af {
		goto j
	}
	k = bN
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if bO == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bV = 8771741
	if am == bV {
		goto X
	}
	if am == 0 {
		goto Y
	}
	an = am
	ao = bV
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bW != dK {
		goto aa
	}
	bX = 1
	if bW != 0 {
		an = an + bX
		ao = ao + bX
		goto Z
	}
	x = 1
k:
	if x == 0 {
		goto l
	}
ab:
	m.StepsLeft = b - 1
	Fn5852(m, l0, k)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
l:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bY != 0 {
		k = bY
		goto V
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if bZ == 0 {
		goto j
	}
	p = bZ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if dM == 0 {
		goto ad
	}
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if b3 != 0 {
		p = b3
		goto ac
	}
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if b4 == 0 {
		goto j
	}
	q = b4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if dQ == 0 {
		goto ah
	}
ai:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if b8 != 0 {
		q = b8
		goto ag
	}
j:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = b9
	m.StepsLeft = b - 1
	dS = Fn5837(m, g+-4, b9, l2)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ca = 8568643
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cb
	m.StepsLeft = b - 1
	Fn5845(m, l0, l2, 3036, 2, cb, ca, 0, 8979185, g+-32)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cc == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[dV].(func(*base.Module, int32))(m, cc)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
e:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ci != 0 {
		e = ci
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)+56))
	l = er
aj:
	B = 0
	es = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	cj = Fn5841(m, l0, l3, l, B, B, B, l2, es, B, g+-12)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if cj != 0 {
		e = cj
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if f != 0 {
		goto ak
	}
al:
	if l3 == 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, g+-4, l0, l2)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	cn = Fn5042(m, eD, 8558010)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cn
	m.StepsLeft = b - 1
	co = Fn5042(m, cn, 8980603)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = co
	aD = 3081
	D = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, aD, l2, D, co, l, D, D, D)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cp == 0 {
		u = aD
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[eH].(func(*base.Module, int32))(m, cp)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	u = aD
m:
	if f == 0 {
		j = u
		goto f
	}
	o = u
	aG = 1
O:
	eP = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if eP != 0 {
		j = o
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eQ == 0 {
		j = o
		goto f
	}
	if aG == 0 {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	eR = Fn5855(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	j = o
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3 == 3 {
		goto ap
	}
	if h == 0 {
		e = j
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if fG == 0 {
		ad = h
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	du = 8563962
	if bF == du {
		goto aq
	}
	if bF == 0 {
		goto ar
	}
	bG = bF
	bH = du
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dv != fH {
		goto at
	}
	dw = 1
	if dv != 0 {
		bG = bG + dw
		bH = bH + dw
		goto as
	}
	ab = 1
o:
	if ab == 0 {
		ad = h
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	dx = 8771741
	if bI == dx {
		goto au
	}
	if bI == 0 {
		goto av
	}
	bJ = bI
	bK = dx
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if dy != fJ {
		goto ax
	}
	dz = 1
	if dy != 0 {
		bJ = bJ + dz
		bK = bK + dz
		goto aw
	}
	ac = 1
p:
	if ac == 0 {
		ad = h
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if dA == 0 {
		e = j
		goto b
	}
	ad = dA
n:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = dB
	m.StepsLeft = b - 1
	fK = Fn5837(m, g+-4, dB, l2)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dC = 8909350
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dD
	bL = 3033
	m.StepsLeft = b - 1
	Fn5845(m, l0, ad, bL, 2, dD, dC, 0, 8978541, g+-48)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if dE == 0 {
		e = bL
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[fN].(func(*base.Module, int32))(m, dE)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	e = bL
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
ay:
	m.StepsLeft = b - 1
	dX = Fn5989(m, 29)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dZ = Fn5848(m, l0, q, dX, g+-8)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	av = Fn5463(m, d1, l2)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if av == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	d7 = Fn5176(m, cd, av)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[d9].(func(*base.Module, int32))(m, av)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	A = d7
aA:
	if A == 0 {
		goto aB
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	i = Fn5512(m, ek, A, -1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	em = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[em].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == ax {
		goto aC
	}
	if i == 0 {
		goto aD
	}
	if ax == 0 {
		goto aE
	}
	ay = i
	az = ax
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cg != eo {
		goto aG
	}
	ch = 1
	if cg != 0 {
		ay = ay + ch
		az = az + ch
		goto aF
	}
	s = 1
g:
	if s == 0 {
		l = i
		goto aj
	}
	if l3 == 3 {
		goto aH
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3050, aB, l2, 8895599, i, aB, aB)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto e
W:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bP = 8716104
	if ag == bP {
		goto aI
	}
	if ag == 0 {
		goto aJ
	}
	ah = ag
	ai = bP
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bQ != dI {
		goto aL
	}
	bR = 1
	if bQ != 0 {
		ah = ah + bR
		ai = ai + bR
		goto aK
	}
	v = 1
q:
	if v != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bS = 8568643
	if aj == bS {
		goto aM
	}
	if aj == 0 {
		goto aN
	}
	ak = aj
	al = bS
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bT != dJ {
		goto aP
	}
	bU = 1
	if bT != 0 {
		ak = ak + bU
		al = al + bU
		goto aO
	}
	w = 1
r:
	if w == 0 {
		goto ab
	}
	goto l
aI:
	v = 1
	goto q
aJ:
	v = 0
	goto q
aL:
	v = 0
	goto q
aM:
	w = 1
	goto r
aN:
	w = 0
	goto r
aP:
	w = 0
	goto r
X:
	x = 1
	goto k
Y:
	x = 0
	goto k
aa:
	x = 0
	goto k
a:
	m.StepsLeft = b
	return 0
aQ:
	m.StepsLeft = b - 1
	dO = Fn5847(m, l0, p)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto af
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b0 = 8716104
	if ap == b0 {
		goto aR
	}
	if ap == 0 {
		goto aS
	}
	aq = ap
	ar = b0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if b1 != dN {
		goto aU
	}
	b2 = 1
	if b1 != 0 {
		aq = aq + b2
		ar = ar + b2
		goto aT
	}
	y = 1
s:
	if y != 0 {
		goto aQ
	}
	goto ae
aR:
	y = 1
	goto s
aS:
	y = 0
	goto s
aU:
	y = 0
	goto s
ah:
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b5 = 8568643
	if as == b5 {
		goto aV
	}
	if as == 0 {
		goto aW
	}
	at = as
	au = b5
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if b6 != dR {
		goto aY
	}
	b7 = 1
	if b6 != 0 {
		at = at + b7
		au = au + b7
		goto aX
	}
	z = 1
t:
	if z != 0 {
		goto ay
	}
	goto ai
aV:
	z = 1
	goto t
aW:
	z = 0
	goto t
aY:
	z = 0
	goto t
az:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	m.StepsLeft = b - 1
	d5 = Fn5176(m, cd, d4)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	A = d5
	goto aA
aB:
	m.StepsLeft = b - 1
	eb = Fn5028(m, 8945089)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ed = Fn5042(m, eb, 8568611)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn5042(m, ed, 8980603)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ce = -1
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch eg - 1 {
	case 0:
		goto aZ
	case 1:
		cf = 1818
		goto P
	default:
	}
a0:
	if aw == 0 {
		e = ce
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	e = ce
	goto b
P:
	r = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, cf, r, r, aw, 8665752, r, r, r)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto a0
aZ:
	cf = 3069
	goto P
aC:
	s = 1
	goto g
aD:
	s = 0
	goto g
aE:
	s = 0
	goto g
aG:
	s = 0
	goto g
aH:
	aA = 0
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3081, aA, l2, 8895550, i, aA, aA)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto e
a1:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E != 0 {
		goto a2
	}
	if n == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	cs = 0
	o = cs
	aG = cs
	goto O
ak:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eu != 0 {
		goto a1
	}
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, g+-4, l0, l2)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	ck = Fn5042(m, ew, 8569595)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ck
	m.StepsLeft = b - 1
	cl = Fn5042(m, ck, 8980603)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cl
	aC = 3050
	C = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, aC, l2, C, cl, l, C, C, C)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cm == 0 {
		u = aC
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[eA].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	u = aC
	goto m
Q:
	o = 0
	aG = 1
	goto O
R:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = eO
	goto b
a3:
	eL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3050, 0, l2, 8771442, eL, l, eM)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto R
a2:
	if n == 0 {
		goto a4
	}
	if E == n {
		goto a5
	}
	if E == 0 {
		goto a6
	}
	if n == 0 {
		goto a7
	}
	aE = E
	aF = n
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cq != eK {
		goto a9
	}
	cr = 1
	if cq != 0 {
		aE = aE + cr
		aF = aF + cr
		goto a8
	}
	t = 1
h:
	if t == 0 {
		goto a3
	}
	goto Q
a4:
	F = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3050, l2, F, 8702668, l, F, F, F)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto R
a5:
	t = 1
	goto h
a6:
	t = 0
	goto h
a7:
	t = 0
	goto h
a9:
	t = 0
	goto h
ba:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ct | 512
	m.StepsLeft = b - 1
	eT = Fn5855(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = eV ^ 512
	j = o
	goto f
an:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ct&512 == 0 {
		goto ba
	}
	goto ao
d:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ae
	m.StepsLeft = b - 1
	fP = Fn5837(m, g+-4, ae, l2)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dF = 8897400
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	bM = 3033
	m.StepsLeft = b - 1
	Fn5845(m, l0, c, bM, 2, dG, dF, 0, 8978541, d)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if dH == 0 {
		e = bM
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[fS].(func(*base.Module, int32))(m, dH)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	e = bM
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	if h != 0 {
		goto bb
	}
bc:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dt
	e = j
	goto b
bb:
	c = h
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eW == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = 8563962
	if aH == cu {
		goto be
	}
	if aH == 0 {
		goto bf
	}
	aI = aH
	aJ = cu
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cv != eX {
		goto bh
	}
	cw = 1
	if cv != 0 {
		aI = aI + cw
		aJ = aJ + cw
		goto bg
	}
	G = 1
u:
	if G != 0 {
		goto bi
	}
bj:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e0 == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = 8663572
	if aN == cA {
		goto bk
	}
	if aN == 0 {
		goto bl
	}
	aO = aN
	aP = cA
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cB != e1 {
		goto bn
	}
	cC = 1
	if cB != 0 {
		aO = aO + cC
		aP = aP + cC
		goto bm
	}
	I = 1
v:
	if I != 0 {
		goto bo
	}
bp:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e4 == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = 8662822
	if aT == cG {
		goto bq
	}
	if aT == 0 {
		goto br
	}
	aU = aT
	aV = cG
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cH != e5 {
		goto bt
	}
	cI = 1
	if cH != 0 {
		aU = aU + cI
		aV = aV + cI
		goto bs
	}
	K = 1
w:
	if K != 0 {
		goto bu
	}
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e8 == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cM = 8542079
	if aZ == cM {
		goto bw
	}
	if aZ == 0 {
		goto bx
	}
	a0 = aZ
	a1 = cM
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cN != e9 {
		goto bz
	}
	cO = 1
	if cN != 0 {
		a0 = a0 + cO
		a1 = a1 + cO
		goto by
	}
	N = 1
x:
	if N != 0 {
		goto bA
	}
bB:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fc == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cS = 8542122
	if a5 == cS {
		goto bC
	}
	if a5 == 0 {
		goto bD
	}
	a6 = a5
	a7 = cS
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cT != fd {
		goto bF
	}
	cU = 1
	if cT != 0 {
		a6 = a6 + cU
		a7 = a7 + cU
		goto bE
	}
	P = 1
y:
	if P == 0 {
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	cV = 8771741
	if a8 == cV {
		goto bG
	}
	if a8 == 0 {
		goto bH
	}
	a9 = a8
	ba = cV
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cW != ff {
		goto bJ
	}
	cX = 1
	if cW != 0 {
		a9 = a9 + cX
		ba = ba + cX
		goto bI
	}
	Q = 1
z:
	if Q == 0 {
		goto d
	}
i:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fg == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = 8563962
	if bb == cY {
		goto bK
	}
	if bb == 0 {
		goto bL
	}
	bc = bb
	bd = cY
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cZ != fh {
		goto bN
	}
	c0 = 1
	if cZ != 0 {
		bc = bc + c0
		bd = bd + c0
		goto bM
	}
	R = 1
A:
	if R != 0 {
		goto bO
	}
bP:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fk == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = 8663572
	if bh == c4 {
		goto bQ
	}
	if bh == 0 {
		goto bR
	}
	bi = bh
	bj = c4
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c5 != fl {
		goto bT
	}
	c6 = 1
	if c5 != 0 {
		bi = bi + c6
		bj = bj + c6
		goto bS
	}
	T = 1
B:
	if T == 0 {
		goto S
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	c7 = 8771741
	if bk == c7 {
		goto bU
	}
	if bk == 0 {
		goto bV
	}
	bl = bk
	bm = c7
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if c8 != fn {
		goto bX
	}
	c9 = 1
	if c8 != 0 {
		bl = bl + c9
		bm = bm + c9
		goto bW
	}
	U = 1
C:
	if U == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	fo = Fn5858(m, l0, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
c:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ds != 0 {
		c = ds
		goto bd
	}
	goto bc
be:
	G = 1
	goto u
bf:
	G = 0
	goto u
bh:
	G = 0
	goto u
bi:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	cx = 8771741
	if aK == cx {
		goto bY
	}
	if aK == 0 {
		goto bZ
	}
	aL = aK
	aM = cx
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cy != eZ {
		goto b1
	}
	cz = 1
	if cy != 0 {
		aL = aL + cz
		aM = aM + cz
		goto b0
	}
	H = 1
D:
	if H != 0 {
		goto i
	}
	goto bj
bY:
	H = 1
	goto D
bZ:
	H = 0
	goto D
b1:
	H = 0
	goto D
bk:
	I = 1
	goto v
bl:
	I = 0
	goto v
bn:
	I = 0
	goto v
bo:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	cD = 8771741
	if aQ == cD {
		goto b2
	}
	if aQ == 0 {
		goto b3
	}
	aR = aQ
	aS = cD
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cE != e3 {
		goto b5
	}
	cF = 1
	if cE != 0 {
		aR = aR + cF
		aS = aS + cF
		goto b4
	}
	J = 1
E:
	if J != 0 {
		goto i
	}
	goto bp
b2:
	J = 1
	goto E
b3:
	J = 0
	goto E
b5:
	J = 0
	goto E
bq:
	K = 1
	goto w
br:
	K = 0
	goto w
bt:
	K = 0
	goto w
bu:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	cJ = 8771741
	if aW == cJ {
		goto b6
	}
	if aW == 0 {
		goto b7
	}
	aX = aW
	aY = cJ
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cK != e7 {
		goto b9
	}
	cL = 1
	if cK != 0 {
		aX = aX + cL
		aY = aY + cL
		goto b8
	}
	L = 1
F:
	if L != 0 {
		goto i
	}
	goto bv
b6:
	L = 1
	goto F
b7:
	L = 0
	goto F
b9:
	L = 0
	goto F
bw:
	N = 1
	goto x
bx:
	N = 0
	goto x
bz:
	N = 0
	goto x
bA:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	cP = 8771741
	if a2 == cP {
		goto ca
	}
	if a2 == 0 {
		goto cb
	}
	a3 = a2
	a4 = cP
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cQ != fb {
		goto cd
	}
	cR = 1
	if cQ != 0 {
		a3 = a3 + cR
		a4 = a4 + cR
		goto cc
	}
	O = 1
G:
	if O != 0 {
		goto i
	}
	goto bB
ca:
	O = 1
	goto G
cb:
	O = 0
	goto G
cd:
	O = 0
	goto G
bC:
	P = 1
	goto y
bD:
	P = 0
	goto y
bF:
	P = 0
	goto y
bG:
	Q = 1
	goto z
bH:
	Q = 0
	goto z
bJ:
	Q = 0
	goto z
bK:
	R = 1
	goto A
bL:
	R = 0
	goto A
bN:
	R = 0
	goto A
bO:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	c1 = 8771741
	if be == c1 {
		goto ce
	}
	if be == 0 {
		goto cf
	}
	bf = be
	bg = c1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if c2 != fj {
		goto ch
	}
	c3 = 1
	if c2 != 0 {
		bf = bf + c3
		bg = bg + c3
		goto cg
	}
	S = 1
H:
	if S != 0 {
		goto c
	}
	goto bP
ce:
	S = 1
	goto H
cf:
	S = 0
	goto H
ch:
	S = 0
	goto H
S:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fq == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	da = 8662822
	if bn == da {
		goto ci
	}
	if bn == 0 {
		goto cj
	}
	bo = bn
	bp = da
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if db != fr {
		goto cl
	}
	dc = 1
	if db != 0 {
		bo = bo + dc
		bp = bp + dc
		goto ck
	}
	V = 1
I:
	if V == 0 {
		goto T
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	dd = 8771741
	if bq == dd {
		goto cm
	}
	if bq == 0 {
		goto cn
	}
	br = bq
	bs = dd
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if de != ft {
		goto cp
	}
	df = 1
	if de != 0 {
		br = br + df
		bs = bs + df
		goto co
	}
	W = 1
J:
	if W == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	fu = Fn5857(m, l0, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto c
bQ:
	T = 1
	goto B
bR:
	T = 0
	goto B
bT:
	T = 0
	goto B
bU:
	U = 1
	goto C
bV:
	U = 0
	goto C
bX:
	U = 0
	goto C
T:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fw == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = 8542079
	if bt == dg {
		goto cq
	}
	if bt == 0 {
		goto cr
	}
	bu = bt
	bv = dg
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dh != fx {
		goto ct
	}
	di = 1
	if dh != 0 {
		bu = bu + di
		bv = bv + di
		goto cs
	}
	X = 1
K:
	if X == 0 {
		goto U
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	dj = 8771741
	if bw == dj {
		goto cu
	}
	if bw == 0 {
		goto cv
	}
	bx = bw
	by = dj
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dk != fz {
		goto cx
	}
	dl = 1
	if dk != 0 {
		bx = bx + dl
		by = by + dl
		goto cw
	}
	Y = 1
L:
	if Y == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5866(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto c
ci:
	V = 1
	goto I
cj:
	V = 0
	goto I
cl:
	V = 0
	goto I
cm:
	W = 1
	goto J
cn:
	W = 0
	goto J
cp:
	W = 0
	goto J
U:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fB == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = 8542122
	if bz == dm {
		goto cy
	}
	if bz == 0 {
		goto cz
	}
	bA = bz
	bB = dm
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dn != fC {
		goto cB
	}
	do = 1
	if dn != 0 {
		bA = bA + do
		bB = bB + do
		goto cA
	}
	Z = 1
M:
	if Z == 0 {
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	dp = 8771741
	if bC == dp {
		goto cC
	}
	if bC == 0 {
		goto cD
	}
	bD = bC
	bE = dp
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dq != fE {
		goto cF
	}
	dr = 1
	if dq != 0 {
		bD = bD + dr
		bE = bE + dr
		goto cE
	}
	aa = 1
N:
	if aa == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5865(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto c
cq:
	X = 1
	goto K
cr:
	X = 0
	goto K
ct:
	X = 0
	goto K
cu:
	Y = 1
	goto L
cv:
	Y = 0
	goto L
cx:
	Y = 0
	goto L
cy:
	Z = 1
	goto M
cz:
	Z = 0
	goto M
cB:
	Z = 0
	goto M
cC:
	aa = 1
	goto N
cD:
	aa = 0
	goto N
cF:
	aa = 0
	goto N
aq:
	ab = 1
	goto o
ar:
	ab = 0
	goto o
at:
	ab = 0
	goto o
au:
	ac = 1
	goto p
av:
	ac = 0
	goto p
ax:
	ac = 0
	goto p
}
func Fn9469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	bi := m.StepsLeft
	i := m.M
	var js, jt, ju, jv, jw, jx, jy, jz, j, fp, ah, ai, bj, bk, bl, bm int32
	var cF, cG, fq, h, k, l, ab, fr, aj, fs, bb, d, ft, b, fu, fv int32
	var cH, bn, a, fw, fx, fy, bc, fz, cI, fA, bd, fB, cJ, cK, e, bo int32
	var fC, fD, bp, fE, fF, f, fG, cL, bq, fH, br, fI, fJ, ak, fK, bs int32
	var fL, fM, cM, bt, fN, bu, fO, fP, cN, bv, fQ, bw, fR, fS, fT, ac int32
	var fU, al, fV, fW, cO, bx, fX, by, fY, fZ, f0, cP, bz, f1, bA, f2 int32
	var f3, ad, f4, f5, cQ, bB, f6, bC, f7, f8, cR, bD, f9, bE, ga, gb int32
	var n, c, cS, g, o, gc, gd, p, ge, gf, cT, bF, gg, bG, gh, gi int32
	var gj, cU, bH, gk, bI, gl, gm, q, gn, gp, cV, bJ, gq, bK, gr, gs int32
	var cW, bL, gt, bM, gu, cX, r, cY, s, gv, cZ, t, gw, gx, gy, c0 int32
	var bN, gz, bO, c1, u, gA, gB, c2, bP, gC, be, gD, gE, c3, bQ, gF int32
	var am, gG, gH, gI, c4, bR, gJ, gK, an, gL, c5, v, c6, w, gM, c7 int32
	var x, gN, c8, y, gO, c9, da, bS, gP, gQ, ao, gR, db, dc, bT, gS int32
	var gT, ap, gU, dd, de, bU, gV, gW, aq, gX, gY, df, dg, bV, gZ, g0 int32
	var ar, g1, dh, z, di, A, g2, dj, B, g3, dk, C, g4, dl, dm, bW int32
	var g5, g6, as, g7, dn, do, bX, g8, g9, at, ha, dp, dq, bY, hb, hc int32
	var au, hd, he, dr, ds, bZ, hf, hg, av, hh, dt, D, du, E, hi, dv int32
	var F, hj, dw, G, hk, dx, dy, b0, hl, hm, aw, hn, dz, dA, b1, ho int32
	var hp, ax, hq, dB, dC, b2, hr, hs, ay, ht, hu, dD, dE, b3, hv, hw int32
	var az, hx, dF, H, dG, I, hy, dH, J, hz, dI, K, hA, dJ, dK, b4 int32
	var hB, hC, aA, hD, dL, dM, b5, hE, hF, aB, hG, dN, dO, b6, hH, hI int32
	var aC, hJ, hK, dP, dQ, b7, hL, aD, hM, dR, L, dS, N, hN, dT, O int32
	var hO, dU, P, hP, dV, dW, b8, hQ, aE, hR, dX, dY, b9, hS, aF, hT int32
	var dZ, d0, ca, hU, aG, hV, hW, d1, d2, cb, hX, aH, hY, d3, Q, d4 int32
	var R, hZ, d5, S, h0, d6, T, h1, d7, d8, cc, h2, aI, h3, d9, ea int32
	var cd, h4, aJ, h5, eb, ec, ce, h6, aK, h7, h8, ed, ee, cf, h9, aL int32
	var ia, ef, U, eg, V, ib, eh, W, ic, ei, X, id, ej, ek, cg, ie int32
	var aM, ig, el, em, ch, ih, aN, ii, en, eo, ci, ij, aO, ik, il, ep int32
	var eq, cj, im, aP, in, er, Y, es, ae, io, et, Z, ip, eu, aa, iq int32
	var ev, ew, ck, ir, aQ, is, ex, ey, cl, it, aR, iu, ez, eA, cm, iv int32
	var aS, iw, ix, eB, eC, cn, iy, aT, iz, eD, af, eE, aU, iA, eF, aV int32
	var iB, eG, ag, iC, eH, eI, co, iD, aW, iE, eJ, eK, cp, iF, aX, iG int32
	var eL, eM, cq, iH, aY, iI, iJ, eN, eO, cr, iK, aZ, iL, eP, a0, eQ int32
	var bf, iM, eR, bg, iN, eS, a1, iO, eT, eU, cs, iP, a2, iQ, eV, eW int32
	var ct, iR, a3, iS, eX, eY, cu, iT, a4, iU, iV, eZ, e0, cv, iW, a5 int32
	var iX, e1, bh, e2, iY, iZ, e3, cw, i0, e4, cx, i1, e5, e6, cy, i2 int32
	var a6, i3, e7, e8, cz, i4, a7, i5, e9, fa, cA, i6, a8, i7, i8, fb int32
	var fc, cB, i9, a9, ja, jb, fd, fe, cC, ff, jc, fg, jd, je, jf, ba int32
	var jg, fh, fi, cD, jh, fj, ji, jj, jk, cE, jl, fk, fl, fm, jm, fn int32
	var jn, jo, jp, fo, jq, jr int32
	if l2 != 0 {
		js = *(*int32)(unsafe.Add(i, uint32(l0)+28))
		jt = *(*int32)(unsafe.Add(i, uint32(l0)+24))
		ju = *(*int32)(unsafe.Add(i, uint32(l0)+20))
		jv = *(*int32)(unsafe.Add(i, uint32(l0)+16))
		jw = *(*int32)(unsafe.Add(i, uint32(l0)+12))
		jx = *(*int32)(unsafe.Add(i, uint32(l0)+8))
		jy = *(*int32)(unsafe.Add(i, uint32(l0)+4))
		jz = *(*int32)(unsafe.Add(i, uint32(l0)))
		j = l1
		fp = l2
		ah = jv
		ai = jz
		bj = jt
		bk = ju
		bl = jx
		bm = jy
		cF = js
		cG = jw
		for {
			bi--
			if bi < 0 {
				bi = base.StepsOut(m, bi)
			}
			fq = *(*int32)(unsafe.Add(i, uint32(j+48)))
			h = 16711935
			k = 8
			l = 24
			ab = base.I32_rotr(fq&h, k) | base.I32_rotr(fq, l)&h
			fr = *(*int32)(unsafe.Add(i, uint32(j+32)))
			aj = base.I32_rotr(fr&h, k) | base.I32_rotr(fr, l)&h
			fs = *(*int32)(unsafe.Add(i, uint32(j+16)))
			bb = base.I32_rotr(fs&h, k) | base.I32_rotr(fs, l)&h
			d = 12
			ft = base.I32_rotl(ai, d)
			b = 7
			fu = base.I32_rotl(ft+ah+2043430169, b)
			fv = *(*int32)(unsafe.Add(i, uint32(j)))
			cH = base.I32_rotr(fv&h, k) | base.I32_rotr(fv, l)&h
			bn = ai ^ bm ^ bl + cG + (fu ^ ft) + (bb ^ cH)
			a = 9
			fw = base.I32_rotl(bn, a)
			fx = base.I32_rotl(bm, a)
			fy = *(*int32)(unsafe.Add(i, uint32(j+l)))
			bc = base.I32_rotr(fy&h, k) | base.I32_rotr(fy, l)&h
			fz = *(*int32)(unsafe.Add(i, uint32(j+k)))
			cI = base.I32_rotr(fz&h, k) | base.I32_rotr(fz, l)&h
			fA = *(*int32)(unsafe.Add(i, uint32(j+20)))
			bd = base.I32_rotr(fA&h, k) | base.I32_rotr(fA, l)&h
			fB = *(*int32)(unsafe.Add(i, uint32(j+4)))
			cJ = base.I32_rotr(fB&h, k) | base.I32_rotr(fB, l)&h
			cK = fu + cF + (ah ^ bk ^ bj) + cH
			e = 17
			bo = base.I32_rotl(cK, e) ^ base.I32_rotl(cK, a) ^ cK
			fC = base.I32_rotl(bn, d)
			fD = base.I32_rotl(bo+fC-208106958, b)
			bp = fx ^ ai ^ bn + bl + (bd ^ cJ) + (fD ^ fC)
			fE = base.I32_rotl(ai, a)
			fF = base.I32_rotl(bp, d)
			f = 19
			fG = base.I32_rotl(bk, f)
			cL = cJ + bj + (fG ^ ah ^ bo) + fD
			bq = base.I32_rotl(cL, e) ^ base.I32_rotl(cL, a) ^ cL
			fH = base.I32_rotl(fF+bq-416213915, b)
			br = fx + (bc ^ cI) + (bp ^ (bn ^ fE)) + (fH ^ fF)
			fI = base.I32_rotl(bp, a)
			fJ = *(*int32)(unsafe.Add(i, uint32(j+28)))
			ak = base.I32_rotr(fJ&h, k) | base.I32_rotr(fJ, l)&h
			fK = *(*int32)(unsafe.Add(i, uint32(j+d)))
			bs = base.I32_rotr(fK&h, k) | base.I32_rotr(fK, l)&h
			fL = base.I32_rotl(br, d)
			fM = base.I32_rotl(ah, f)
			cM = cI + fG + (bo ^ fM ^ bq) + fH
			bt = base.I32_rotl(cM, e) ^ base.I32_rotl(cM, a) ^ cM
			fN = base.I32_rotl(fL+bt-832427829, b)
			bu = fE + (ak ^ bs) + (bp ^ fw ^ br) + (fN ^ fL)
			fO = base.I32_rotl(bu, d)
			fP = base.I32_rotl(bo, f)
			cN = fM + bs + (bq ^ fP ^ bt) + fN
			bv = base.I32_rotl(cN, e) ^ base.I32_rotl(cN, a) ^ cN
			fQ = base.I32_rotl(fO+bv-1664855657, b)
			bw = aj ^ bb + fw + (br ^ fI ^ bu) + (fQ ^ fO)
			fR = base.I32_rotl(bw, a)
			fS = base.I32_rotl(br, a)
			fT = *(*int32)(unsafe.Add(i, uint32(j+40)))
			ac = base.I32_rotr(fT&h, k) | base.I32_rotr(fT, l)&h
			fU = *(*int32)(unsafe.Add(i, uint32(j+36)))
			al = base.I32_rotr(fU&h, k) | base.I32_rotr(fU, l)&h
			fV = base.I32_rotl(bw, d)
			fW = base.I32_rotl(bq, f)
			cO = fP + bb + (bt ^ fW ^ bv) + fQ
			bx = base.I32_rotl(cO, e) ^ base.I32_rotl(cO, a) ^ cO
			fX = base.I32_rotl(fV+bx+965255983, b)
			by = al ^ bd + fI + (bu ^ fS ^ bw) + (fX ^ fV)
			fY = base.I32_rotl(bu, a)
			fZ = base.I32_rotl(by, d)
			f0 = base.I32_rotl(bt, f)
			cP = fX + (fW + bd + (bv ^ f0 ^ bx))
			bz = base.I32_rotl(cP, e) ^ base.I32_rotl(cP, a) ^ cP
			f1 = base.I32_rotl(fZ+bz+1930511966, b)
			bA = fS + (ac ^ bc) + (by ^ (bw ^ fY)) + (f1 ^ fZ)
			f2 = base.I32_rotl(by, a)
			f3 = *(*int32)(unsafe.Add(i, uint32(j+44)))
			ad = base.I32_rotr(f3&h, k) | base.I32_rotr(f3, l)&h
			f4 = base.I32_rotl(bA, d)
			f5 = base.I32_rotl(bv, f)
			cQ = f1 + (f0 + bc + (bx ^ f5 ^ bz))
			bB = base.I32_rotl(cQ, e) ^ base.I32_rotl(cQ, a) ^ cQ
			f6 = base.I32_rotl(f4+bB-433943364, b)
			bC = ad ^ ak + fY + (fR ^ by ^ bA) + (f6 ^ f4)
			f7 = base.I32_rotl(bC, d)
			f8 = base.I32_rotl(bx, f)
			cR = f5 + ak + (bz ^ f8 ^ bB) + f6
			bD = base.I32_rotl(cR, e) ^ base.I32_rotl(cR, a) ^ cR
			f9 = base.I32_rotl(f7+bD-867886727, b)
			bE = ab ^ aj + fR + (bA ^ f2 ^ bC) + (f9 ^ f7)
			ga = base.I32_rotl(bE, a)
			gb = *(*int32)(unsafe.Add(i, uint32(j+52)))
			n = base.I32_rotr(gb&h, k) | base.I32_rotr(gb, l)&h
			c = 15
			cS = cH ^ base.I32_rotl(n, c) ^ ak
			g = 23
			o = base.I32_rotl(bs, b) ^ base.I32_rotl(cS, g) ^ base.I32_rotl(cS, c) ^ ac ^ cS
			gc = base.I32_rotl(bA, a)
			gd = *(*int32)(unsafe.Add(i, uint32(j+56)))
			p = base.I32_rotr(gd&h, k) | base.I32_rotr(gd, l)&h
			ge = base.I32_rotl(bE, d)
			gf = base.I32_rotl(bz, f)
			cT = f8 + aj + (bB ^ gf ^ bD) + f9
			bF = base.I32_rotl(cT, e) ^ base.I32_rotl(cT, a) ^ cT
			gg = base.I32_rotl(ge+bF-1735773453, b)
			bG = f2 + (n ^ al) + (gc ^ bC ^ bE) + (gg ^ ge)
			gh = base.I32_rotl(bC, a)
			gi = base.I32_rotl(bG, d)
			gj = base.I32_rotl(bB, f)
			cU = gf + al + (bD ^ gj ^ bF) + gg
			bH = base.I32_rotl(cU, e) ^ base.I32_rotl(cU, a) ^ cU
			gk = base.I32_rotl(gi+bH+823420391, b)
			bI = gc + (p ^ ac) + (bG ^ (bE ^ gh)) + (gk ^ gi)
			gl = base.I32_rotl(bG, a)
			gm = *(*int32)(unsafe.Add(i, uint32(j+60)))
			q = base.I32_rotr(gm&h, k) | base.I32_rotr(gm, l)&h
			gn = base.I32_rotl(bI, d)
			gp = base.I32_rotl(bD, f)
			cV = gj + ac + (bF ^ gp ^ bH) + gk
			bJ = base.I32_rotl(cV, e) ^ base.I32_rotl(cV, a) ^ cV
			gq = base.I32_rotl(gn+bJ+1646840782, b)
			bK = gh + (q ^ ad) + (bG ^ ga ^ bI) + (gq ^ gn)
			gr = base.I32_rotl(bK, d)
			gs = base.I32_rotl(bF, f)
			cW = gp + ad + (bH ^ gs ^ bJ) + gq
			bL = base.I32_rotl(cW, e) ^ base.I32_rotl(cW, a) ^ cW
			gt = base.I32_rotl(gr+bL-1001285732, b)
			bM = ga + (o ^ ab) + (bI ^ gl ^ bK) + (gt ^ gr)
			gu = base.I32_rotl(bM, a)
			cX = cJ ^ base.I32_rotl(p, c) ^ aj
			r = base.I32_rotl(bb, b) ^ base.I32_rotl(cX, g) ^ base.I32_rotl(cX, c) ^ ad ^ cX
			cY = bb ^ base.I32_rotl(r, c) ^ ad
			s = base.I32_rotl(ak, b) ^ base.I32_rotl(cY, g) ^ base.I32_rotl(cY, c) ^ p ^ cY
			gv = base.I32_rotl(bK, a)
			cZ = bs ^ base.I32_rotl(o, c) ^ ac
			t = base.I32_rotl(bc, b) ^ base.I32_rotl(cZ, g) ^ base.I32_rotl(cZ, c) ^ n ^ cZ
			gw = base.I32_rotl(bI, a)
			gx = base.I32_rotl(bM, d)
			gy = base.I32_rotl(bH, f)
			c0 = gs + ab + (bJ ^ gy ^ bL) + gt
			bN = base.I32_rotl(c0, e) ^ base.I32_rotl(c0, a) ^ c0
			gz = base.I32_rotl(gx+bN-2002571463, b)
			bO = gl + (n ^ r) + (bK ^ gw ^ bM) + (gz ^ gx)
			c1 = cI ^ base.I32_rotl(q, c) ^ al
			u = base.I32_rotl(bd, b) ^ base.I32_rotl(c1, g) ^ base.I32_rotl(c1, c) ^ ab ^ c1
			gA = base.I32_rotl(bO, d)
			gB = base.I32_rotl(bJ, f)
			c2 = n + gy + (bL ^ gB ^ bN) + gz
			bP = base.I32_rotl(c2, e) ^ base.I32_rotl(c2, a) ^ c2
			gC = base.I32_rotl(gA+bP+289824371, b)
			be = gw + (u ^ p) + (bM ^ gv ^ bO) + (gC ^ gA)
			gD = base.I32_rotl(be, d)
			gE = base.I32_rotl(bL, f)
			c3 = gB + p + (bN ^ gE ^ bP) + gC
			bQ = base.I32_rotl(c3, e) ^ base.I32_rotl(c3, a) ^ c3
			gF = base.I32_rotl(gD+bQ+579648742, b)
			am = gv + (t ^ q) + (gu ^ bO ^ be) + (gF ^ gD)
			gG = base.I32_rotl(bO, a)
			gH = base.I32_rotl(am, d)
			gI = base.I32_rotl(bN, f)
			c4 = gE + q + (bP ^ gI ^ bQ) + gF
			bR = base.I32_rotl(c4, e) ^ base.I32_rotl(c4, a) ^ c4
			gJ = 1651869049
			gK = base.I32_rotl(gH+bR-gJ, b)
			an = gu + (s ^ o) + ((am|be)&gG | be&am) + (gK ^ gH)
			gL = base.I32_rotl(an, a)
			c5 = bd ^ base.I32_rotl(u, c) ^ ab
			v = base.I32_rotl(aj, b) ^ base.I32_rotl(c5, g) ^ base.I32_rotl(c5, c) ^ q ^ c5
			c6 = aj ^ base.I32_rotl(v, c) ^ q
			w = base.I32_rotl(ad, b) ^ base.I32_rotl(c6, g) ^ base.I32_rotl(c6, c) ^ u ^ c6
			gM = base.I32_rotl(am, a)
			c7 = ak ^ base.I32_rotl(s, c) ^ p
			x = base.I32_rotl(ac, b) ^ base.I32_rotl(c7, g) ^ base.I32_rotl(c7, c) ^ r ^ c7
			gN = base.I32_rotl(be, a)
			c8 = bc ^ base.I32_rotl(t, c) ^ n
			y = base.I32_rotl(al, b) ^ base.I32_rotl(c8, g) ^ base.I32_rotl(c8, c) ^ o ^ c8
			gO = base.I32_rotl(an, d)
			c9 = base.I32_rotl(bP, f)
			da = gI + o + (bR&(bQ^c9) ^ c9) + gK
			bS = base.I32_rotl(da, e) ^ base.I32_rotl(da, a) ^ da
			gP = 991229199
			gQ = base.I32_rotl(gO+bS+gP, b)
			ao = gG + (r ^ v) + ((an|am)&gN | an&am) + (gQ ^ gO)
			gR = base.I32_rotl(ao, d)
			db = base.I32_rotl(bQ, f)
			dc = c9 + r + (bS&(bR^db) ^ db) + gQ
			bT = base.I32_rotl(dc, e) ^ base.I32_rotl(dc, a) ^ dc
			gS = 1982458398
			gT = base.I32_rotl(gR+bT+gS, b)
			ap = gN + (y ^ u) + ((ao|an)&gM | an&ao) + (gT ^ gR)
			gU = base.I32_rotl(ap, d)
			dd = base.I32_rotl(bR, f)
			de = gT + (db + u + (bT&(bS^dd) ^ dd))
			bU = base.I32_rotl(de, e) ^ base.I32_rotl(de, a) ^ de
			gV = 330050500
			gW = base.I32_rotl(gU+bU-gV, b)
			aq = gM + (x ^ t) + ((ap|ao)&gL | ap&ao) + (gW ^ gU)
			gX = base.I32_rotl(ao, a)
			gY = base.I32_rotl(aq, d)
			df = base.I32_rotl(bS, f)
			dg = dd + t + (bU&(bT^df) ^ df) + gW
			bV = base.I32_rotl(dg, e) ^ base.I32_rotl(dg, a) ^ dg
			gZ = 660100999
			g0 = base.I32_rotl(gY+bV-gZ, b)
			ar = gL + (w ^ s) + ((aq|ap)&gX | aq&ap) + (g0 ^ gY)
			g1 = base.I32_rotl(ar, a)
			dh = al ^ base.I32_rotl(y, c) ^ o
			z = base.I32_rotl(ab, b) ^ base.I32_rotl(dh, g) ^ base.I32_rotl(dh, c) ^ t ^ dh
			di = ab ^ base.I32_rotl(z, c) ^ t
			A = base.I32_rotl(q, b) ^ base.I32_rotl(di, g) ^ base.I32_rotl(di, c) ^ y ^ di
			g2 = base.I32_rotl(aq, a)
			dj = ad ^ base.I32_rotl(w, c) ^ u
			B = base.I32_rotl(p, b) ^ base.I32_rotl(dj, g) ^ base.I32_rotl(dj, c) ^ v ^ dj
			g3 = base.I32_rotl(ap, a)
			dk = ac ^ base.I32_rotl(x, c) ^ r
			C = base.I32_rotl(n, b) ^ base.I32_rotl(dk, g) ^ base.I32_rotl(dk, c) ^ s ^ dk
			g4 = base.I32_rotl(ar, d)
			dl = base.I32_rotl(bT, f)
			dm = df + s + (bV&(bU^dl) ^ dl) + g0
			bW = base.I32_rotl(dm, e) ^ base.I32_rotl(dm, a) ^ dm
			g5 = 1320201997
			g6 = base.I32_rotl(g4+bW-g5, b)
			as = gX + (z ^ v) + ((aq|ar)&g3 | aq&ar) + (g6 ^ g4)
			g7 = base.I32_rotl(as, d)
			dn = base.I32_rotl(bU, f)
			do = dl + v + (bW&(bV^dn) ^ dn) + g6
			bX = base.I32_rotl(do, e) ^ base.I32_rotl(do, a) ^ do
			g8 = 1654563303
			g9 = base.I32_rotl(g7+bX+g8, b)
			at = g3 + (C ^ y) + ((as|ar)&g2 | as&ar) + (g9 ^ g7)
			ha = base.I32_rotl(at, d)
			dp = base.I32_rotl(bV, f)
			dq = g9 + (dn + y + (bX&(bW^dp) ^ dp))
			bY = base.I32_rotl(dq, e) ^ base.I32_rotl(dq, a) ^ dq
			hb = 985840690
			hc = base.I32_rotl(ha+bY-hb, b)
			au = g2 + (B ^ x) + ((at|as)&g1 | as&at) + (hc ^ ha)
			hd = base.I32_rotl(as, a)
			he = base.I32_rotl(au, d)
			dr = base.I32_rotl(bW, f)
			ds = dp + x + (bY&(bX^dr) ^ dr) + hc
			bZ = base.I32_rotl(ds, e) ^ base.I32_rotl(ds, a) ^ ds
			hf = 1971681379
			hg = base.I32_rotl(he+bZ-hf, b)
			av = g1 + (A ^ w) + ((au|at)&hd | au&at) + (hg ^ he)
			hh = base.I32_rotl(av, a)
			dt = n ^ base.I32_rotl(C, c) ^ s
			D = base.I32_rotl(o, b) ^ base.I32_rotl(dt, g) ^ base.I32_rotl(dt, c) ^ x ^ dt
			du = o ^ base.I32_rotl(D, c) ^ x
			E = base.I32_rotl(t, b) ^ base.I32_rotl(du, g) ^ base.I32_rotl(du, c) ^ C ^ du
			hi = base.I32_rotl(au, a)
			dv = q ^ base.I32_rotl(A, c) ^ y
			F = base.I32_rotl(u, b) ^ base.I32_rotl(dv, g) ^ base.I32_rotl(dv, c) ^ z ^ dv
			hj = base.I32_rotl(at, a)
			dw = p ^ base.I32_rotl(B, c) ^ v
			G = base.I32_rotl(r, b) ^ base.I32_rotl(dw, g) ^ base.I32_rotl(dw, c) ^ w ^ dw
			hk = base.I32_rotl(av, d)
			dx = base.I32_rotl(bX, f)
			dy = dr + w + (bZ&(bY^dx) ^ dx) + hg
			b0 = base.I32_rotl(dy, e) ^ base.I32_rotl(dy, a) ^ dy
			hl = 351604539
			hm = base.I32_rotl(hk+b0+hl, b)
			aw = hd + (D ^ z) + ((au|av)&hj | au&av) + (hm ^ hk)
			hn = base.I32_rotl(aw, d)
			dz = base.I32_rotl(bY, f)
			dA = dx + z + (b0&(bZ^dz) ^ dz) + hm
			b1 = base.I32_rotl(dA, e) ^ base.I32_rotl(dA, a) ^ dA
			ho = 703209078
			hp = base.I32_rotl(hn+b1+ho, b)
			ax = hj + (G ^ C) + ((aw|av)&hi | av&aw) + (hp ^ hn)
			hq = base.I32_rotl(ax, d)
			dB = base.I32_rotl(bZ, f)
			dC = hp + (dz + C + (b1&(b0^dB) ^ dB))
			b2 = base.I32_rotl(dC, e) ^ base.I32_rotl(dC, a) ^ dC
			hr = 1406418156
			hs = base.I32_rotl(hq+b2+hr, b)
			ay = hi + (F ^ B) + ((ax|aw)&hh | ax&aw) + (hs ^ hq)
			ht = base.I32_rotl(aw, a)
			hu = base.I32_rotl(ay, d)
			dD = base.I32_rotl(b0, f)
			dE = dB + B + (b2&(b1^dD) ^ dD) + hs
			b3 = base.I32_rotl(dE, e) ^ base.I32_rotl(dE, a) ^ dE
			hv = 1482130984
			hw = base.I32_rotl(hu+b3-hv, b)
			az = hh + (E ^ A) + ((ay|ax)&ht | ay&ax) + (hw ^ hu)
			hx = base.I32_rotl(az, a)
			dF = r ^ base.I32_rotl(G, c) ^ w
			H = base.I32_rotl(s, b) ^ base.I32_rotl(dF, g) ^ base.I32_rotl(dF, c) ^ B ^ dF
			dG = s ^ base.I32_rotl(H, c) ^ B
			I = base.I32_rotl(x, b) ^ base.I32_rotl(dG, g) ^ base.I32_rotl(dG, c) ^ G ^ dG
			hy = base.I32_rotl(ay, a)
			dH = t ^ base.I32_rotl(E, c) ^ C
			J = base.I32_rotl(y, b) ^ base.I32_rotl(dH, g) ^ base.I32_rotl(dH, c) ^ D ^ dH
			hz = base.I32_rotl(ax, a)
			dI = u ^ base.I32_rotl(F, c) ^ z
			K = base.I32_rotl(v, b) ^ base.I32_rotl(dI, g) ^ base.I32_rotl(dI, c) ^ A ^ dI
			hA = base.I32_rotl(az, d)
			dJ = base.I32_rotl(b1, f)
			dK = dD + A + (b3&(b2^dJ) ^ dJ) + hw
			b4 = base.I32_rotl(dK, e) ^ base.I32_rotl(dK, a) ^ dK
			hB = 1330705329
			hC = base.I32_rotl(hA+b4+hB, b)
			aA = ht + (D ^ H) + ((ay|az)&hz | ay&az) + (hC ^ hA)
			hD = base.I32_rotl(aA, d)
			dL = base.I32_rotl(b2, f)
			dM = dJ + D + (b4&(b3^dL) ^ dL) + hC
			b5 = base.I32_rotl(dM, e) ^ base.I32_rotl(dM, a) ^ dM
			hE = 1633556638
			hF = base.I32_rotl(hD+b5-hE, b)
			aB = hz + (K ^ G) + ((aA|az)&hy | aA&az) + (hF ^ hD)
			hG = base.I32_rotl(aB, d)
			dN = base.I32_rotl(b3, f)
			dO = hF + (dL + G + (b5&(b4^dN) ^ dN))
			b6 = base.I32_rotl(dO, e) ^ base.I32_rotl(dO, a) ^ dO
			hH = 1027854021
			hI = base.I32_rotl(hG+b6+hH, b)
			aC = hy + (J ^ F) + ((aB|aA)&hx | aA&aB) + (hI ^ hG)
			hJ = base.I32_rotl(aA, a)
			hK = base.I32_rotl(aC, d)
			dP = base.I32_rotl(b4, f)
			dQ = dN + F + (b6&(b5^dP) ^ dP) + hI
			b7 = base.I32_rotl(dQ, e) ^ base.I32_rotl(dQ, a) ^ dQ
			hL = base.I32_rotl(hK+b7+2055708042, b)
			aD = hx + (I ^ E) + ((aC|aB)&hJ | aC&aB) + (hL ^ hK)
			hM = base.I32_rotl(aD, a)
			dR = v ^ base.I32_rotl(K, c) ^ A
			L = base.I32_rotl(w, b) ^ base.I32_rotl(dR, g) ^ base.I32_rotl(dR, c) ^ F ^ dR
			dS = w ^ base.I32_rotl(L, c) ^ F
			N = base.I32_rotl(B, b) ^ base.I32_rotl(dS, g) ^ base.I32_rotl(dS, c) ^ K ^ dS
			hN = base.I32_rotl(aC, a)
			dT = x ^ base.I32_rotl(I, c) ^ G
			O = base.I32_rotl(C, b) ^ base.I32_rotl(dT, g) ^ base.I32_rotl(dT, c) ^ H ^ dT
			hO = base.I32_rotl(aB, a)
			dU = y ^ base.I32_rotl(J, c) ^ D
			P = base.I32_rotl(z, b) ^ base.I32_rotl(dU, g) ^ base.I32_rotl(dU, c) ^ E ^ dU
			hP = base.I32_rotl(aD, d)
			dV = base.I32_rotl(b5, f)
			dW = dP + E + (b7&(b6^dV) ^ dV) + hL
			b8 = base.I32_rotl(dW, e) ^ base.I32_rotl(dW, a) ^ dW
			hQ = base.I32_rotl(hP+b8-183551212, b)
			aE = hJ + (H ^ L) + ((aC|aD)&hO | aC&aD) + (hQ ^ hP)
			hR = base.I32_rotl(aE, d)
			dX = base.I32_rotl(b6, f)
			dY = dV + H + (b8&(b7^dX) ^ dX) + hQ
			b9 = base.I32_rotl(dY, e) ^ base.I32_rotl(dY, a) ^ dY
			hS = base.I32_rotl(hR+b9-367102423, b)
			aF = hO + (P ^ K) + ((aE|aD)&hN | aD&aE) + (hS ^ hR)
			hT = base.I32_rotl(aF, d)
			dZ = base.I32_rotl(b7, f)
			d0 = hS + (dX + K + (b9&(b8^dZ) ^ dZ))
			ca = base.I32_rotl(d0, e) ^ base.I32_rotl(d0, a) ^ d0
			hU = base.I32_rotl(hT+ca-734204845, b)
			aG = hN + (O ^ J) + ((aF|aE)&hM | aF&aE) + (hU ^ hT)
			hV = base.I32_rotl(aE, a)
			hW = base.I32_rotl(aG, d)
			d1 = base.I32_rotl(b8, f)
			d2 = dZ + J + (ca&(b9^d1) ^ d1) + hU
			cb = base.I32_rotl(d2, e) ^ base.I32_rotl(d2, a) ^ d2
			hX = base.I32_rotl(hW+cb-1468409689, b)
			aH = hM + (N ^ I) + ((aG|aF)&hV | aG&aF) + (hX ^ hW)
			hY = base.I32_rotl(aH, a)
			d3 = z ^ base.I32_rotl(P, c) ^ E
			Q = base.I32_rotl(A, b) ^ base.I32_rotl(d3, g) ^ base.I32_rotl(d3, c) ^ J ^ d3
			d4 = A ^ base.I32_rotl(Q, c) ^ J
			R = base.I32_rotl(F, b) ^ base.I32_rotl(d4, g) ^ base.I32_rotl(d4, c) ^ P ^ d4
			hZ = base.I32_rotl(aG, a)
			d5 = B ^ base.I32_rotl(N, c) ^ K
			S = base.I32_rotl(G, b) ^ base.I32_rotl(d5, g) ^ base.I32_rotl(d5, c) ^ L ^ d5
			h0 = base.I32_rotl(aF, a)
			d6 = C ^ base.I32_rotl(O, c) ^ H
			T = base.I32_rotl(D, b) ^ base.I32_rotl(d6, g) ^ base.I32_rotl(d6, c) ^ I ^ d6
			h1 = base.I32_rotl(aH, d)
			d7 = base.I32_rotl(b9, f)
			d8 = d1 + I + (cb&(ca^d7) ^ d7) + hX
			cc = base.I32_rotl(d8, e) ^ base.I32_rotl(d8, a) ^ d8
			h2 = base.I32_rotl(h1+cc+1358147919, b)
			aI = hV + (Q ^ L) + ((aG|aH)&h0 | aG&aH) + (h2 ^ h1)
			h3 = base.I32_rotl(aI, d)
			d9 = base.I32_rotl(ca, f)
			ea = d7 + L + (cc&(cb^d9) ^ d9) + h2
			cd = base.I32_rotl(ea, e) ^ base.I32_rotl(ea, a) ^ ea
			h4 = base.I32_rotl(h3+cd-1578671458, b)
			aJ = h0 + (T ^ P) + ((aI|aH)&hZ | aI&aH) + (h4 ^ h3)
			h5 = base.I32_rotl(aJ, d)
			eb = base.I32_rotl(cb, f)
			ec = h4 + (d9 + P + (cd&(cc^eb) ^ eb))
			ce = base.I32_rotl(ec, e) ^ base.I32_rotl(ec, a) ^ ec
			h6 = base.I32_rotl(h5+ce+1137624381, b)
			aK = hZ + (S ^ O) + ((aJ|aI)&hY | aI&aJ) + (h6 ^ h5)
			h7 = base.I32_rotl(aI, a)
			h8 = base.I32_rotl(aK, d)
			ed = base.I32_rotl(cc, f)
			ee = eb + O + (ce&(cd^ed) ^ ed) + h6
			cf = base.I32_rotl(ee, e) ^ base.I32_rotl(ee, a) ^ ee
			h9 = base.I32_rotl(h8+cf-2019718534, b)
			aL = hY + (R ^ N) + ((aK|aJ)&h7 | aK&aJ) + (h9 ^ h8)
			ia = base.I32_rotl(aL, a)
			ef = D ^ base.I32_rotl(T, c) ^ I
			U = base.I32_rotl(E, b) ^ base.I32_rotl(ef, g) ^ base.I32_rotl(ef, c) ^ O ^ ef
			eg = E ^ base.I32_rotl(U, c) ^ O
			V = base.I32_rotl(J, b) ^ base.I32_rotl(eg, g) ^ base.I32_rotl(eg, c) ^ T ^ eg
			ib = base.I32_rotl(aK, a)
			eh = F ^ base.I32_rotl(R, c) ^ P
			W = base.I32_rotl(K, b) ^ base.I32_rotl(eh, g) ^ base.I32_rotl(eh, c) ^ Q ^ eh
			ic = base.I32_rotl(aJ, a)
			ei = G ^ base.I32_rotl(S, c) ^ L
			X = base.I32_rotl(H, b) ^ base.I32_rotl(ei, g) ^ base.I32_rotl(ei, c) ^ N ^ ei
			id = base.I32_rotl(aL, d)
			ej = base.I32_rotl(cd, f)
			ek = ed + N + (cf&(ce^ej) ^ ej) + h9
			cg = base.I32_rotl(ek, e) ^ base.I32_rotl(ek, a) ^ ek
			ie = base.I32_rotl(id+cg+255530229, b)
			aM = h7 + (U ^ Q) + ((aK|aL)&ic | aK&aL) + (ie ^ id)
			ig = base.I32_rotl(aM, d)
			el = base.I32_rotl(ce, f)
			em = ej + Q + (cg&(cf^el) ^ el) + ie
			ch = base.I32_rotl(em, e) ^ base.I32_rotl(em, a) ^ em
			ih = base.I32_rotl(ig+ch+511060458, b)
			aN = ic + (X ^ T) + ((aM|aL)&ib | aL&aM) + (ih ^ ig)
			ii = base.I32_rotl(aN, d)
			en = base.I32_rotl(cf, f)
			eo = ih + (el + T + (ch&(cg^en) ^ en))
			ci = base.I32_rotl(eo, e) ^ base.I32_rotl(eo, a) ^ eo
			ij = base.I32_rotl(ii+ci+1022120916, b)
			aO = ib + (W ^ S) + ((aN|aM)&ia | aN&aM) + (ij ^ ii)
			ik = base.I32_rotl(aM, a)
			il = base.I32_rotl(aO, d)
			ep = base.I32_rotl(cg, f)
			eq = en + S + (ci&(ch^ep) ^ ep) + ij
			cj = base.I32_rotl(eq, e) ^ base.I32_rotl(eq, a) ^ eq
			im = base.I32_rotl(il+cj+2044241832, b)
			aP = ia + (V ^ R) + ((aO|aN)&ik | aO&aN) + (im ^ il)
			in = base.I32_rotl(aP, a)
			er = H ^ base.I32_rotl(X, c) ^ N
			Y = base.I32_rotl(I, b) ^ base.I32_rotl(er, g) ^ base.I32_rotl(er, c) ^ S ^ er
			es = I ^ base.I32_rotl(Y, c) ^ S
			ae = base.I32_rotl(O, b) ^ base.I32_rotl(es, g) ^ base.I32_rotl(es, c) ^ X ^ es
			io = base.I32_rotl(aO, a)
			et = J ^ base.I32_rotl(V, c) ^ T
			Z = base.I32_rotl(P, b) ^ base.I32_rotl(et, g) ^ base.I32_rotl(et, c) ^ U ^ et
			ip = base.I32_rotl(aN, a)
			eu = K ^ base.I32_rotl(W, c) ^ Q
			aa = base.I32_rotl(L, b) ^ base.I32_rotl(eu, g) ^ base.I32_rotl(eu, c) ^ R ^ eu
			iq = base.I32_rotl(aP, d)
			ev = base.I32_rotl(ch, f)
			ew = ep + R + (cj&(ci^ev) ^ ev) + im
			ck = base.I32_rotl(ew, e) ^ base.I32_rotl(ew, a) ^ ew
			ir = base.I32_rotl(iq+ck-206483632, b)
			aQ = ik + (U ^ Y) + ((aO|aP)&ip | aO&aP) + (ir ^ iq)
			is = base.I32_rotl(aQ, d)
			ex = base.I32_rotl(ci, f)
			ey = ev + U + (ck&(cj^ex) ^ ex) + ir
			cl = base.I32_rotl(ey, e) ^ base.I32_rotl(ey, a) ^ ey
			it = base.I32_rotl(is+cl-412967263, b)
			aR = ip + (aa ^ X) + ((aQ|aP)&io | aP&aQ) + (it ^ is)
			iu = base.I32_rotl(aR, d)
			ez = base.I32_rotl(cj, f)
			eA = ex + X + (cl&(ck^ez) ^ ez) + it
			cm = base.I32_rotl(eA, e) ^ base.I32_rotl(eA, a) ^ eA
			iv = base.I32_rotl(iu+cm-825934525, b)
			aS = io + (Z ^ W) + ((aR|aQ)&in | aR&aQ) + (iv ^ iu)
			iw = base.I32_rotl(aQ, a)
			ix = base.I32_rotl(aS, d)
			eB = base.I32_rotl(ck, f)
			eC = iv + (ez + W + (cm&(cl^eB) ^ eB))
			cn = base.I32_rotl(eC, e) ^ base.I32_rotl(eC, a) ^ eC
			iy = base.I32_rotl(ix+cn-gJ, b)
			aT = in + (ae ^ V) + ((aS|aR)&iw | aS&aR) + (iy ^ ix)
			iz = base.I32_rotl(aT, a)
			eD = L ^ base.I32_rotl(aa, c) ^ R
			af = base.I32_rotl(N, b) ^ base.I32_rotl(eD, g) ^ base.I32_rotl(eD, c) ^ W ^ eD
			eE = N ^ base.I32_rotl(af, c) ^ W
			aU = base.I32_rotl(S, b) ^ base.I32_rotl(eE, g) ^ base.I32_rotl(eE, c) ^ aa ^ eE
			iA = base.I32_rotl(aS, a)
			eF = O ^ base.I32_rotl(ae, c) ^ X
			aV = base.I32_rotl(T, b) ^ base.I32_rotl(eF, g) ^ base.I32_rotl(eF, c) ^ Y ^ eF
			iB = base.I32_rotl(aR, a)
			eG = P ^ base.I32_rotl(Z, c) ^ U
			ag = base.I32_rotl(Q, b) ^ base.I32_rotl(eG, g) ^ base.I32_rotl(eG, c) ^ V ^ eG
			iC = base.I32_rotl(aT, d)
			eH = base.I32_rotl(cl, f)
			eI = eB + V + (cn&(cm^eH) ^ eH) + iy
			co = base.I32_rotl(eI, e) ^ base.I32_rotl(eI, a) ^ eI
			iD = base.I32_rotl(iC+co+gP, b)
			aW = iw + (af ^ Y) + ((aS|aT)&iB | aS&aT) + (iD ^ iC)
			iE = base.I32_rotl(aW, d)
			eJ = base.I32_rotl(cm, f)
			eK = eH + Y + (co&(cn^eJ) ^ eJ) + iD
			cp = base.I32_rotl(eK, e) ^ base.I32_rotl(eK, a) ^ eK
			iF = base.I32_rotl(iE+cp+gS, b)
			aX = iB + (ag ^ aa) + ((aW|aT)&iA | aT&aW) + (iF ^ iE)
			iG = base.I32_rotl(aX, d)
			eL = base.I32_rotl(cn, f)
			eM = eJ + aa + (cp&(co^eL) ^ eL) + iF
			cq = base.I32_rotl(eM, e) ^ base.I32_rotl(eM, a) ^ eM
			iH = base.I32_rotl(iG+cq-gV, b)
			aY = iA + (aV ^ Z) + ((aX|aW)&iz | aX&aW) + (iH ^ iG)
			iI = base.I32_rotl(aW, a)
			iJ = base.I32_rotl(aY, d)
			eN = base.I32_rotl(co, f)
			eO = eL + Z + (cq&(cp^eN) ^ eN) + iH
			cr = base.I32_rotl(eO, e) ^ base.I32_rotl(eO, a) ^ eO
			iK = base.I32_rotl(iJ+cr-gZ, b)
			aZ = iz + (aU ^ ae) + ((aY|aX)&iI | aY&aX) + (iK ^ iJ)
			iL = base.I32_rotl(aZ, a)
			eP = Q ^ base.I32_rotl(ag, c) ^ V
			a0 = base.I32_rotl(R, b) ^ base.I32_rotl(eP, g) ^ base.I32_rotl(eP, c) ^ Z ^ eP
			eQ = R ^ base.I32_rotl(a0, c) ^ Z
			bf = base.I32_rotl(W, b) ^ base.I32_rotl(eQ, g) ^ base.I32_rotl(eQ, c) ^ ag ^ eQ
			iM = base.I32_rotl(aY, a)
			eR = S ^ base.I32_rotl(aU, c) ^ aa
			bg = base.I32_rotl(X, b) ^ base.I32_rotl(eR, g) ^ base.I32_rotl(eR, c) ^ af ^ eR
			iN = base.I32_rotl(aX, a)
			eS = T ^ base.I32_rotl(aV, c) ^ Y
			a1 = base.I32_rotl(U, b) ^ base.I32_rotl(eS, g) ^ base.I32_rotl(eS, c) ^ ae ^ eS
			iO = base.I32_rotl(aZ, d)
			eT = base.I32_rotl(cp, f)
			eU = ae + eN + (cr&(cq^eT) ^ eT) + iK
			cs = base.I32_rotl(eU, e) ^ base.I32_rotl(eU, a) ^ eU
			iP = base.I32_rotl(iO+cs-g5, b)
			a2 = iI + (af ^ a0) + ((aY|aZ)&iN | aY&aZ) + (iP ^ iO)
			iQ = base.I32_rotl(a2, d)
			eV = base.I32_rotl(cq, f)
			eW = af + eT + (cs&(cr^eV) ^ eV) + iP
			ct = base.I32_rotl(eW, e) ^ base.I32_rotl(eW, a) ^ eW
			iR = base.I32_rotl(iQ+ct+g8, b)
			a3 = iN + (a1 ^ ag) + ((a2|aZ)&iM | a2&aZ) + (iR ^ iQ)
			iS = base.I32_rotl(a3, d)
			eX = base.I32_rotl(cr, f)
			eY = iR + (eV + ag + (ct&(cs^eX) ^ eX))
			cu = base.I32_rotl(eY, e) ^ base.I32_rotl(eY, a) ^ eY
			iT = base.I32_rotl(iS+cu-hb, b)
			a4 = iM + (bg ^ aV) + ((a3|a2)&iL | a2&a3) + (iT ^ iS)
			iU = base.I32_rotl(a2, a)
			iV = base.I32_rotl(a4, d)
			eZ = base.I32_rotl(cs, f)
			e0 = iT + (eX + aV + (cu&(ct^eZ) ^ eZ))
			cv = base.I32_rotl(e0, e) ^ base.I32_rotl(e0, a) ^ e0
			iW = base.I32_rotl(iV+cv-hf, b)
			a5 = iL + (bf ^ aU) + ((a4|a3)&iU | a3&a4) + (iW ^ iV)
			iX = base.I32_rotl(a5, a)
			e1 = U ^ base.I32_rotl(a1, c) ^ ae
			bh = base.I32_rotl(V, b) ^ base.I32_rotl(e1, g) ^ base.I32_rotl(e1, c) ^ aV ^ e1
			e2 = aV ^ (V ^ base.I32_rotl(bh, c))
			iY = base.I32_rotl(Z, b) ^ base.I32_rotl(e2, g) ^ base.I32_rotl(e2, c) ^ a1 ^ e2
			iZ = base.I32_rotl(a4, a)
			e3 = W ^ base.I32_rotl(bf, c) ^ ag
			cw = base.I32_rotl(aa, b) ^ base.I32_rotl(e3, g) ^ base.I32_rotl(e3, c) ^ a0 ^ e3
			i0 = base.I32_rotl(a3, a)
			e4 = X ^ base.I32_rotl(bg, c) ^ af
			cx = base.I32_rotl(Y, b) ^ base.I32_rotl(e4, g) ^ base.I32_rotl(e4, c) ^ aU ^ e4
			i1 = base.I32_rotl(a5, d)
			e5 = base.I32_rotl(ct, f)
			e6 = eZ + aU + (cv&(cu^e5) ^ e5) + iW
			cy = base.I32_rotl(e6, e) ^ base.I32_rotl(e6, a) ^ e6
			i2 = base.I32_rotl(i1+cy+hl, b)
			a6 = iU + (bh ^ a0) + ((a5|a4)&i0 | a5&a4) + (i2 ^ i1)
			i3 = base.I32_rotl(a6, d)
			e7 = base.I32_rotl(cu, f)
			e8 = e5 + a0 + (cy&(cv^e7) ^ e7) + i2
			cz = base.I32_rotl(e8, e) ^ base.I32_rotl(e8, a) ^ e8
			i4 = base.I32_rotl(i3+cz+ho, b)
			a7 = i0 + (cx ^ a1) + (iZ&(a6|a5) | a6&a5) + (i4 ^ i3)
			i5 = base.I32_rotl(a7, d)
			e9 = base.I32_rotl(cv, f)
			fa = e7 + a1 + (cz&(cy^e9) ^ e9) + i4
			cA = base.I32_rotl(fa, e) ^ base.I32_rotl(fa, a) ^ fa
			i6 = base.I32_rotl(i5+cA+hr, b)
			a8 = iZ + (cw ^ bg) + ((a7|a6)&iX | a6&a7) + (i6 ^ i5)
			i7 = base.I32_rotl(a6, a)
			i8 = base.I32_rotl(a8, d)
			fb = base.I32_rotl(cy, f)
			fc = e9 + bg + (cA&(cz^fb) ^ fb) + i6
			cB = base.I32_rotl(fc, e) ^ base.I32_rotl(fc, a) ^ fc
			i9 = base.I32_rotl(i8+cB-hv, b)
			a9 = iX + (iY ^ bf) + ((a8|a7)&i7 | a7&a8) + (i9 ^ i8)
			ja = base.I32_rotl(a9, a)
			jb = cG ^ ja
			*(*int32)(unsafe.Add(i, uint32(l0)+12)) = jb
			fd = base.I32_rotl(cz, f)
			fe = fb + bf + (cB&(cA^fd) ^ fd) + i9
			cC = base.I32_rotl(fe, e) ^ base.I32_rotl(fe, a) ^ fe
			ff = base.I32_rotl(cC, f)
			jc = ff ^ cF
			*(*int32)(unsafe.Add(i, uint32(l0)+28)) = jc
			fg = Y ^ base.I32_rotl(cx, c) ^ aU
			jd = base.I32_rotl(a7, a)
			je = base.I32_rotl(a9, d)
			jf = base.I32_rotl(je+cC+hB, b)
			ba = i7 + (base.I32_rotl(ae, b) ^ base.I32_rotl(fg, g) ^ base.I32_rotl(fg, c) ^ bg ^ bh ^ fg) + (jd&(a9|a8) | a9&a8) + (jf ^ je)
			jg = base.I32_rotl(ba, a) ^ bl
			*(*int32)(unsafe.Add(i, uint32(l0)+8)) = jg
			fh = base.I32_rotl(cA, f)
			fi = fd + bh + (cC&(cB^fh) ^ fh) + jf
			cD = base.I32_rotl(fi, e) ^ base.I32_rotl(fi, a) ^ fi
			jh = base.I32_rotl(cD, f) ^ bj
			*(*int32)(unsafe.Add(i, uint32(l0)+24)) = jh
			fj = aa ^ base.I32_rotl(cw, c) ^ a0
			ji = base.I32_rotl(a8, a)
			jj = base.I32_rotl(ba, d)
			jk = base.I32_rotl(jj+cD-hE, b)
			cE = jd + (base.I32_rotl(af, b) ^ base.I32_rotl(fj, g) ^ base.I32_rotl(fj, c) ^ bf ^ cx ^ fj) + (ji&(a9|ba) | a9&ba) + (jk ^ jj)
			jl = cE ^ bm
			*(*int32)(unsafe.Add(i, uint32(l0)+4)) = jl
			fk = base.I32_rotl(cB, f)
			fl = jk + (cx + fh + (cD&(cC^fk) ^ fk))
			fm = base.I32_rotl(fl, e) ^ base.I32_rotl(fl, a) ^ fl
			jm = fm ^ bk
			*(*int32)(unsafe.Add(i, uint32(l0)+20)) = jm
			fn = Z ^ base.I32_rotl(iY, c) ^ a1
			jn = base.I32_rotl(cE, d)
			jo = base.I32_rotl(jn+fm+hH, b)
			jp = ji + (base.I32_rotl(ag, b) ^ base.I32_rotl(fn, g) ^ base.I32_rotl(fn, c) ^ bh ^ cw ^ fn) + ((cE|ba)&ja | cE&ba) + (jo ^ jn) ^ ai
			*(*int32)(unsafe.Add(i, uint32(l0))) = jp
			fo = fk + cw + (fm&(ff^cD) ^ ff) + jo
			jq = base.I32_rotl(fo, e) ^ base.I32_rotl(fo, a) ^ ah ^ fo
			*(*int32)(unsafe.Add(i, uint32(l0)+16)) = jq
			jr = fp - 1
			if jr != 0 {
				j = j - -64
				fp = jr
				ah = jq
				ai = jp
				bj = jh
				bk = jm
				bl = jg
				bm = jl
				cF = jc
				cG = jb
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = bi
	return
}
func Fn12738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, N, O, u, P, Q, R, S, v, T, U, V, w, W, X, Y int32
	var x, Z, aa, ab, y, ac, z, ad, ae, g, h, i, af, ag, A, ah int32
	var ai, j, aj, ak, k, f, l, n, B, al, am, o, an, ao, C, p int32
	var D, E, ap, aq, ar, F, G, as, d, q, r, at, H, s, au, av int32
	var I, e, t, J, aw, ax, ay, K, az, aA, aB, aC, L, aD, aE, aF int32
	var aG, aH, aI int32
	_, _, _, _, _, _ = S, V, Y, ab, ar, aC
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if N&1 != 0 {
		goto l
	}
	switch c - 173 {
	case 0, 8, 15:
		goto d
	case 1, 2, 3, 4, 5, 9, 10, 14:
		goto g
	case 6, 11, 13:
		goto i
	case 7, 12:
		goto m
	case 16:
		goto n
	default:
	}
	switch c - 1 {
	case 0:
		goto o
	case 1, 3, 4:
		goto p
	case 2:
		goto g
	default:
	}
	switch c - 35 {
	case 0, 6:
		goto i
	case 1, 2, 3, 4:
		goto g
	case 5:
		goto q
	default:
	}
	u = c - 115
	if uint32(u) <= 23 {
		goto r
	}
s:
	if base.B2i32(c == 27)|base.B2i32(uint32(c-23) < 2)|base.B2i32(c == 161) != 0 {
		goto d
	}
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	aC = Fn2370(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn12740(m, l0, 8232)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = L
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8232
e:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	aH = Fn12741(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	m.StepsLeft = b
	return aH
l:
	if c == 181 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.StepsLeft = b
		return 1
	}
b:
	m.StepsLeft = b
	return 0
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aE == 0 {
		goto t
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+144)) = 3
	m.StepsLeft = b
	return 1
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	g = 0
	h = ae
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != ad {
		goto w
	}
	A = 0
x:
	if A == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 28)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	k = j
	f = aj
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto z
	}
A:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	C = o
	p = an
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto C
	}
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	ar = Fn2370(m, aq)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	q = G<<2 + as - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto F
	}
a:
	m.StepsLeft = b
	return 0
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	ab = Fn2370(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn12740(m, l0, 8237)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8237
	goto e
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Y = Fn2370(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn12740(m, l0, 8238)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	goto e
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	V = Fn2370(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	w = Fn12740(m, l0, 8242)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8242
	goto e
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	S = Fn2370(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn12740(m, l0, 8236)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8236
	goto e
r:
	if int32(1)<<(uint(u)%32)&8389121 != 0 {
		goto d
	}
	goto s
p:
	m.StepsLeft = b - 1
	P = Fn12749(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b
	return P
w:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if af == 181 {
		goto G
	}
H:
	g = g + 1
	h = h + 4
	goto v
G:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 2 {
		A = i
		goto x
	}
	goto H
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	m.StepsLeft = b
	return 1
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f - 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	B = *(*int32)(unsafe.Add(a, uint32(ak+n<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if al != 181 {
		k = l
		f = n
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if am != 2 {
		k = l
		f = n
		goto j
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p - 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+E<<2)))
	if ap != 13447660 {
		C = D
		p = E
		goto B
	}
	goto D
k:
	d = d - 1
	q = q - 4
	goto E
F:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	at = base.B2i32(d != 1)
	if at == 0 {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if av != 2 {
		goto k
	}
	I = r
J:
	e = *(*int32)(unsafe.Add(a, uint32(I)+4))
	switch e - 178 {
	case 0:
		goto K
	case 1, 6, 8:
		goto L
	case 2, 7:
		goto M
	case 3:
		goto N
	case 4, 5, 9, 10:
		goto f
	case 11:
		goto O
	default:
	}
	switch e - 31 {
	case 0:
		goto P
	case 1, 2, 3:
		goto f
	case 4:
		goto Q
	default:
	}
	switch e - 97 {
	case 0:
		goto R
	case 1, 2, 3:
		goto f
	case 4:
		goto S
	default:
	}
	if e == 41 {
		goto T
	}
	if e != 89 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8234
	goto a
I:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != 0 {
		goto U
	}
	s = r
V:
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if au == 2 {
		I = s
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8232
	goto a
U:
	s = H
	goto V
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8232
	goto a
f:
	if d != 1 {
		goto k
	}
	goto h
S:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if aA == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8243
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8232
	goto a
R:
	if d == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8235
	goto a
N:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if J != 0 {
		goto X
	}
	K = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8236
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8242
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8241
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8237
	goto a
M:
	if d == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8239
	goto a
X:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+ax*(J-1))))
	K = ay
	goto Y
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8254
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
}
func Fn12741(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, e, f, az, aA, aB, aC, aD, aE, aF, G, aG, H, aH, aI, aJ int32
	var aK, aL, aM, I, aN, aO, aP, J, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, K, ba, bb, bc int32
	var g, L, N, O, bd, be, k, bf, bg, bh, P, Q, p, bi, bj, bk int32
	var R, bl, bm, bn, bo, bp, S, T, bq, br, bs, l, h, bt, bu, bv int32
	var c, d, bw, bx, U, by, bz, bA, bB, V, W, bC, bD, X, bE, bF int32
	var bG, bH, bI, r, bJ, bK, Y, bL, bM, bN, bO, bP, Z, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, aa, ab, bZ, s, t, u, b0, b1, ac, b2 int32
	var ad, ae, b3, af, i, ag, ah, ai, aj, b4, b5, b6, ak, al, b7, b8 int32
	var v, b9, ca, cb, w, cc, cd, x, q, y, z, am, ce, cf, A, cg int32
	var ch, an, B, ao, ap, ci, aq, ar, as, at, cj, j, C, D, ck, au int32
	var E, cl, cm, av, n, F, aw, cn, co, cp, ax, cq, cr, o int32
	_, _, _, _, _, _, _, _ = aB, aG, a2, bz, bM, bR, bY, b6
	ay = m.G0
	e = ay - 48
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if az&1 != 0 {
		goto x
	}
	switch f - 2 {
	case 0:
		goto y
	case 1:
		goto e
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	if uint32(f) <= 27 {
		goto B
	}
C:
	switch f - 97 {
	case 0:
		goto D
	case 1, 2, 3:
		goto e
	case 4:
		goto E
	default:
	}
	switch f - 138 {
	case 0:
		goto n
	case 1:
		goto F
	default:
	}
	if f == 115 {
		goto o
	}
	if f == 124 {
		goto G
	}
	if f == 161 {
		goto H
	}
	if f == 173 {
		goto n
	}
	if f == 181 {
		goto I
	}
	if f != 188 {
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if J != 0 {
		goto J
	}
K:
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bU == 0 {
		goto L
	}
M:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+144)) = 3
	o = 1
f:
	m.G0 = e + 48
	m.StepsLeft = b
	return o
c:
	o = 1
	goto f
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = 1 - ab
	t = bZ + ab<<2 - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 1 {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 181 == b0 {
		goto Q
	}
R:
	s = s + 1
	t = t - 4
	goto O
e:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bY = Fn2344(m, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8243
	o = 0
	goto f
x:
	if uint32(f-31) < 2 {
		goto e
	}
	switch f - 97 {
	case 0:
		goto S
	case 1, 2, 3:
		goto T
	case 4:
		goto e
	default:
	}
	if f == 181 {
		goto N
	}
T:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 13)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
S:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aB = Fn2344(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8243
	goto c
a:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 12)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
I:
	m.StepsLeft = b - 1
	r = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if r == 0 {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Y = Fn2343(m, bK, 13447660)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = Y
	if Y != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8246
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Z = Fn2369(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if Z != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	m.StepsLeft = b - 1
	bR = Fn12570(m, r)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
H:
	bc = m.G0
	g = bc - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O == L {
		k = L
		goto X
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+O<<2-4)))
	k = be
X:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bf != 1 {
		l = k
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bg != 2 {
		h = k
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = bh - 178
	if base.B2i32(11 < uint32(P))|base.B2i32(int32(1)<<(uint(P)%32)&2371 == 0) != 0 {
		h = k
		goto l
	}
	m.StepsLeft = b - 1
	Q = Fn12713(m, l0, 181, g+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn12713(m, l0, 178, g+8)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto Y
	}
	if p != 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bl == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	l = bn
g:
	if l != 0 {
		h = l
		goto l
	}
	c = 0
h:
	m.G0 = g + 16
	if c == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	d = Fn12768(m, l0, l1, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if d == 0 {
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	U = Fn2343(m, bx, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = U
	if U != 0 {
		goto ab
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB == 1 {
		goto ac
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if X != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	bE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(bF)+60)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 8231
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8245
	goto c
n:
	m.StepsLeft = b - 1
	ba = Fn12776(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+122)))
	if a5 == 1 {
		goto ag
	}
	m.StepsLeft = b - 1
	a8 = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8244
	K = a8
ah:
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a2 = Fn2344(m, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12742(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = b - 1
	aZ = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
o:
	m.StepsLeft = b - 1
	aX = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
y:
	G = 48
	base.MemoryFill(m, e, int32(0), G)
	base.MemoryCopy(m, e, l1, G)
	m.StepsLeft = b - 1
	aG = Fn12597(m, l1)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if H == aH {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aI == H {
		goto ai
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aK
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aL != aM {
		goto aj
	}
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aO == aP {
		goto c
	}
	goto e
B:
	if int32(1)<<(uint(f)%32)&159383552 == 0 {
		goto C
	}
	goto o
A:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 10)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
z:
	m.StepsLeft = b - 1
	aD = Fn12775(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
ai:
	base.MemoryFill(m, e, int32(0), int32(48))
	goto s
aj:
	m.StepsLeft = b - 1
	I = Fn12773(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I
	if I != 0 {
		goto d
	}
	goto ak
E:
	m.StepsLeft = b - 1
	aV = Fn12749(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto f
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(aR)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 8229
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8245
	goto K
ag:
	m.StepsLeft = b - 1
	a6 = Fn12776(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	K = a6
	goto ah
l:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt != 181 {
		c = h
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bu != 2 {
		c = h
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+92))
	c = bv
	goto h
q:
	l = 0
	goto g
p:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if bo != 0 {
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = bp - 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(bq) <= uint32(S) {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+S<<2)))
	l = bs
	goto g
Y:
	if p != 0 {
		goto am
	}
an:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	c = bk
	goto h
am:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bi) <= uint32(bj) {
		goto p
	}
	goto an
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	l = p
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
ab:
	m.StepsLeft = b - 1
	bz = Fn12549(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
ac:
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if V != 0 {
		goto ao
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if W == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = d
t:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	goto af
ao:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = d
	goto t
ad:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = d
	goto ae
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
V:
	m.StepsLeft = b - 1
	bM = Fn12570(m, r)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 8246
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto M
ap:
	if ac == 0 {
		goto aq
	}
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ae == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(b3+ae<<2-4)))
	i = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = i - 142
	if int32(1)<<(uint(ag)%32)&61451 != 0 {
		goto as
	}
	ah = 0
at:
	if ah != 0 {
		goto j
	}
	ai = i - 179
	if int32(1)<<(uint(ai)%32)&1251 != 0 {
		goto au
	}
	aj = 0
av:
	if aj != 0 {
		goto j
	}
	switch i - 41 {
	case 0, 3:
		goto j
	case 1, 2:
		goto i
	default:
	}
	if base.B2i32(i == 35)|base.B2i32(i == 113) != 0 {
		goto j
	}
	if i != 53 {
		goto i
	}
j:
	if i == 0 {
		goto aw
	}
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	b6 = Fn2344(m, b5)
	a = m.M
	b = m.StepsLeft
	goto ar
u:
	goto ap
ay:
	ac = u
	goto u
P:
	ac = 0
	goto u
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if b1 == 2 {
		goto ay
	}
	goto R
aq:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 14)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
az:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al != 0 {
		goto aA
	}
	v = 0
aB:
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if b9 == 181 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 15)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
aE:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	x = w
	q = cc
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto aF
	}
aG:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	an = A
	B = cg
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto aI
	}
aJ:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ar - 1
aK:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	C = at<<2 + cj - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto aM
	}
b:
	o = 1
	goto f
i:
	goto az
as:
	ah = base.B2i32(uint32(ag) <= 15)
	goto at
au:
	aj = base.B2i32(uint32(ai) <= 10)
	goto av
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if b4 == 0 {
		goto i
	}
	goto ax
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+al<<2-4)))
	v = b8
	goto aB
aC:
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ca == 2 {
		goto aE
	}
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q - 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	am = *(*int32)(unsafe.Add(a, uint32(cd+z<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if ce != 181 {
		x = y
		q = z
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if cf != 2 {
		x = y
		q = z
		goto v
	}
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = B - 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+ap<<2)))
	if ci != 13447660 {
		an = ao
		B = ap
		goto aH
	}
	goto aJ
w:
	j = j - 1
	C = C - 4
	goto aL
aM:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ck = base.B2i32(j != 1)
	if ck == 0 {
		goto aN
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cm != 2 {
		goto w
	}
	av = D
aO:
	n = *(*int32)(unsafe.Add(a, uint32(av)+4))
	switch n - 178 {
	case 0:
		goto aP
	case 1, 6, 8:
		goto aQ
	case 2, 7:
		goto aR
	case 3:
		goto aS
	case 4, 5, 9, 10:
		goto k
	case 11:
		goto aT
	default:
	}
	switch n - 31 {
	case 0:
		goto aU
	case 1, 2, 3:
		goto k
	case 4:
		goto aV
	default:
	}
	switch n - 97 {
	case 0:
		goto aW
	case 1, 2, 3:
		goto k
	case 4:
		goto aX
	default:
	}
	if n == 41 {
		goto aY
	}
	if n != 89 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8234
	goto b
aN:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au != 0 {
		goto aZ
	}
	E = D
a0:
	cl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cl == 2 {
		av = E
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8232
	goto b
aZ:
	E = au
	goto a0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8232
	goto b
k:
	if j != 1 {
		goto w
	}
	goto m
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if cr == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8243
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8232
	goto b
aW:
	if j == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8235
	goto b
aS:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aw != 0 {
		goto a2
	}
	ax = 0
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ax
	goto b
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8236
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8242
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8241
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8237
	goto b
aR:
	if j == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8239
	goto b
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(cn+co*(aw-1))))
	ax = cp
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8254
	goto b
}
func Fn12749(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, mN, d, h, d5, aH, d6, d7, d8, mO, aI, d9, ea, eb, aJ, ec int32
	var ed, ee, mP, aK, mQ, ef, eg, eh, Y, aL, mR, mS, v, ei, ej, ek int32
	var el, em, en, mT, eo, ep, mU, aM, eq, er, es, aN, et, eu, ev, mV int32
	var aO, mW, ew, ex, ey, Z, aP, mX, mY, w, ez, eA, eB, eC, eD, eE int32
	var mZ, eF, eG, m0, aQ, aR, aS, m1, m2, eH, eI, eJ, eK, eL, m3, aT int32
	var eM, eN, aa, m4, m5, m6, ab, eO, eP, eQ, m7, eR, x, eS, eT, m8 int32
	var eU, eV, m9, na, nb, eW, aU, eX, aV, eY, eZ, e0, aW, nc, e1, e2 int32
	var e3, nd, e4, e5, ne, aX, e6, e7, e8, aY, e9, fa, fb, nf, aZ, fc int32
	var fd, fe, ng, ff, y, fg, fh, nh, fi, fj, ni, nj, a0, nk, nl, nm int32
	var a1, nn, no, a2, ac, a3, a4, fk, np, nq, fl, fm, nr, a5, fn, fo int32
	var fp, a6, fq, fr, fs, ns, a7, nt, nu, nv, nw, ft, fu, nx, a8, fv int32
	var fw, fx, a9, fy, fz, fA, ny, ba, fB, fC, nz, fD, z, fE, fF, nA int32
	var fG, fH, nB, nC, bb, nD, nE, nF, bc, nG, nH, bd, ad, be, bf, fI int32
	var nI, nJ, fJ, fK, nK, bg, fL, fM, fN, bh, fO, fP, fQ, nL, bi, nM int32
	var fR, fS, nN, fT, A, fU, fV, nO, fW, fX, fY, nP, nQ, bj, nR, nS int32
	var nT, nU, fZ, bk, nV, nW, bl, ae, bm, bn, f0, nX, nY, f1, f2, nZ int32
	var bo, f3, f4, f5, bp, bq, n0, br, n1, f6, bs, bt, f7, f8, n2, f9 int32
	var B, ga, gb, n3, gc, gd, n4, n5, bu, n6, n7, n8, n9, bv, oa, ob int32
	var bw, af, bx, by, ge, oc, od, gf, gg, oe, bz, gh, gi, gj, bA, gk int32
	var gl, gm, of, bB, gn, gp, gq, og, gr, C, gs, gt, oh, gu, gv, oi int32
	var oj, bC, gw, ok, ol, om, on, gx, bD, oo, op, bE, ag, bF, bG, gy int32
	var oq, or, bH, os, ot, gz, bI, gA, gB, ou, gC, gD, ov, ah, bJ, ai int32
	var ow, ox, aj, gE, gF, gG, n, oy, bK, gH, gI, oz, D, bL, oA, gJ int32
	var gK, bM, gL, ak, oB, bN, i, oC, oD, oE, E, gM, al, oF, oG, j int32
	var gN, oH, oI, am, gO, an, gP, oJ, oK, e, ao, ap, oL, gQ, o, aq int32
	var oM, bO, oN, oO, ar, r, oP, bP, oQ, oR, gR, bQ, F, gS, oS, oT int32
	var k, G, gT, oU, f, oV, as, oW, oX, l, p, s, gU, oY, gV, oZ int32
	var gW, at, gX, bR, gY, gZ, bS, H, g0, g1, g2, g3, bT, o0, g, au int32
	var o1, bU, o2, g4, av, o3, o4, o5, g5, aw, o6, o7, o8, o9, pa, pb int32
	var pc, pd, pe, pf, bV, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, g6 int32
	var pq, g7, g8, pr, ps, bW, bX, bY, pt, pu, g9, ha, pv, pw, px, bZ int32
	var py, hb, pz, pA, I, hc, pB, pC, ax, pD, hd, he, pE, b0, b1, b2 int32
	var pF, pG, hf, pH, pI, hg, pJ, pK, J, hh, pL, pM, b3, pN, pO, pP int32
	var hi, pQ, pR, pS, hj, b4, pT, pU, hk, b5, b6, b7, pV, pW, pX, pY int32
	var pZ, p0, p1, hl, hm, hn, ay, b8, p2, p3, K, ho, hp, hq, hr, hs int32
	var ht, p4, p5, hu, hv, p6, b9, hw, hx, hy, ca, hz, hA, hB, p7, cb int32
	var p8, p9, qa, hC, hD, qb, cc, hE, hF, hG, cd, hH, hI, hJ, qc, ce int32
	var qd, hK, qe, qf, qg, qh, qi, qj, qk, ql, qm, hL, hM, qn, cf, hN int32
	var hO, hP, cg, hQ, hR, hS, qo, ch, qp, qq, qr, qs, qt, hT, hU, qu int32
	var ci, cj, ck, qv, qw, cl, qx, hV, qy, hW, hX, qz, cm, hY, hZ, h0 int32
	var cn, h1, h2, h3, qA, co, qB, h4, qC, h5, h6, qD, h7, qE, cp, cq int32
	var t, cr, cs, h8, h9, qF, ia, L, ib, ic, qG, id, ie, qH, qI, ct int32
	var qJ, qK, qL, cu, qM, qN, cv, az, cw, cx, ig, qO, qP, qQ, ih, cy int32
	var qR, qS, qT, ii, ij, qU, cz, ik, il, im, cA, in, io, ip, qV, cB int32
	var qW, qX, qY, qZ, iq, q0, q1, q2, ir, is, q3, it, q4, q5, q6, iu int32
	var iv, q7, iw, q8, q9, ra, ix, iy, rb, cC, iz, iA, iB, cD, iC, iD int32
	var iE, rc, cE, iF, iG, rd, iH, N, iI, iJ, re, rf, rg, rh, iK, iL int32
	var ri, cF, iM, iN, iO, cG, iP, iQ, iR, rj, cH, iS, iT, iU, rk, iV int32
	var O, iW, iX, rl, iY, iZ, rm, rn, cI, ro, rp, rq, rr, rs, i0, i1 int32
	var rt, cJ, i2, i3, i4, cK, i5, i6, i7, ru, cL, i8, i9, ja, rv, jb int32
	var P, jc, jd, rw, je, jf, rx, cM, jg, jh, ji, cN, jj, ry, jk, rz int32
	var cO, rA, jl, jm, rB, rC, cP, rD, rE, rF, rG, jn, rH, rI, rJ, jo int32
	var jp, rK, cQ, jq, jr, js, cR, jt, ju, jv, rL, cS, jw, jx, rM, jy int32
	var Q, jz, jA, rN, jB, jC, rO, cT, jD, jE, jF, cU, jG, jH, jI, rP int32
	var cV, rQ, jJ, jK, rR, rS, cW, rT, rU, rV, rW, jL, rX, rY, rZ, cX int32
	var r0, r1, r2, jM, jN, r3, cY, jO, jP, jQ, cZ, jR, jS, jT, r4, aA int32
	var r5, c0, r6, r7, jU, c1, jV, jW, r8, jX, r9, sa, sb, sc, sd, se int32
	var sf, sg, jY, sh, si, sj, sk, sl, sm, jZ, sn, so, sp, sq, sr, j0 int32
	var j1, ss, c2, j2, j3, j4, c3, j5, j6, j7, st, c4, su, j8, sv, sw int32
	var sx, sy, sz, sA, sB, sC, sD, sE, sF, j9, ka, sG, c5, kb, kc, kd int32
	var c6, ke, kf, kg, sH, c7, sI, kh, ki, sJ, c8, kj, kk, kl, c9, km int32
	var kn, ko, sK, da, kp, kq, kr, sL, ks, R, kt, ku, sM, kv, kw, sN int32
	var db, kx, ky, kz, dc, kA, sO, kB, sP, dd, sQ, sR, sS, sT, sU, sV int32
	var sW, sX, sY, sZ, s0, s1, de, s2, s3, s4, kC, kD, s5, df, kE, kF int32
	var kG, dg, kH, kI, kJ, s6, aB, s7, dh, s8, s9, kK, di, kL, kM, ta int32
	var kN, tb, kO, tc, td, te, tf, kP, tg, dj, th, ti, dk, dl, dm, kQ int32
	var kR, kS, tj, tk, kT, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, kU int32
	var tv, tw, kV, kW, tx, dn, kX, kY, kZ, do, k0, k1, k2, ty, dp, tz int32
	var tA, tB, tC, k3, tD, tE, tF, tG, k4, tH, tI, k5, tJ, k6, k7, tK int32
	var dq, k8, k9, la, dr, lb, lc, ld, tL, ds, tM, tN, tO, le, tP, lf int32
	var tQ, tR, lg, tS, lh, tT, tU, li, lj, tV, dt, du, lk, aC, tW, tX int32
	var S, tY, tZ, t0, ll, dv, lm, dw, ln, lo, lp, dx, t1, lq, lr, ls int32
	var t2, lt, dy, lu, dz, lv, lw, lx, dA, t3, ly, lz, lA, t4, lB, t5 int32
	var lC, t6, t7, lD, lE, t8, dB, lF, lG, lH, dC, lI, lJ, lK, t9, dD int32
	var ua, lL, lM, lN, ub, lO, T, lP, lQ, uc, dE, ud, ue, dF, aD, dG int32
	var dH, lR, uf, ug, lS, uh, ui, uj, uk, lT, lU, ul, dI, lV, lW, lX int32
	var dJ, lY, lZ, l2, um, dK, un, uo, up, uq, l3, ur, l4, us, dL, dM int32
	var u, aE, U, l5, l6, ut, l7, V, l8, l9, uu, ma, mb, uv, uw, dN int32
	var ux, uy, mc, md, uz, me, W, mf, mg, uA, mh, mi, uB, uC, dO, uD int32
	var uE, uF, uG, mj, dP, uH, uI, uJ, dQ, uK, uL, dR, aF, dS, dT, mk int32
	var uM, uN, ml, mm, uO, dU, mn, mo, mp, dV, mq, mr, ms, uP, dW, uQ int32
	var uR, uS, uT, uU, mt, mu, uV, dX, mv, mw, mx, dY, my, mz, mA, uW int32
	var dZ, mB, uX, mC, mD, mE, uY, mF, X, mG, mH, uZ, mI, mJ, u0, u1 int32
	var d0, mK, u2, u3, u4, u5, mL, d1, u6, u7, d2, aG, d3, d4, mM, u8 int32
	var u9, va, vb, vc, vd, ve, vf, c int32
	_, _, _, _, _, _, _, _, _ = pk, qk, q9, rG, rW, sU, s0, te, tp
	q = 0
	mN = m.G0
	d = mN - 48
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d5&1 != 0 {
		goto bb
	}
	switch h - 1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	case 3:
		goto be
	case 4:
		goto bf
	case 5:
		goto bg
	case 8, 18, 19, 29, 35, 46, 48, 49, 50, 51, 80, 81, 82, 84, 97, 98, 116, 122, 133, 140, 144, 161, 162, 174, 192:
		goto bh
	case 16, 120, 139:
		goto bi
	case 17, 31, 54, 104, 109, 195:
		goto S
	case 21, 27, 38, 53, 83, 101, 158, 166, 170, 171, 190, 191:
		goto bj
	case 22, 23, 26, 114, 123, 137, 160, 172, 180, 187:
		goto T
	case 30:
		goto bk
	case 32:
		goto bl
	case 34, 39, 40, 87, 96, 178, 179, 183, 184, 185, 188:
		goto bm
	case 43, 52:
		goto bn
	case 86:
		goto bo
	case 88:
		goto bp
	case 90, 91, 92, 93, 94, 95:
		goto bq
	case 99:
		goto br
	case 100:
		goto bs
	case 102:
		goto bt
	case 103:
		goto bu
	case 105:
		goto bv
	case 112:
		goto bw
	case 115, 149:
		goto bx
	case 121:
		goto by
	case 135:
		goto bz
	case 136:
		goto bA
	case 138:
		goto bB
	case 141:
		goto bC
	case 142:
		goto bD
	case 145, 167, 189:
		goto bE
	case 148:
		goto bF
	case 153, 156:
		goto bG
	case 154, 155:
		goto bH
	case 163:
		goto bI
	case 176:
		goto bJ
	case 177:
		goto bK
	case 181:
		goto bL
	case 196:
		goto bM
	}
bN:
	m.StepsLeft = b - 1
	jY = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jY
	if jY == 0 {
		goto bO
	}
bP:
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if sk == 0 {
		goto bQ
	}
bR:
	sl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(sl)+8)) = 0
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(sm)+144)) = 3
	jZ = 1
bS:
	c = jZ
d:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
c:
	c = 1
	goto d
b:
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vd == 0 {
		goto bT
	}
bU:
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ve)+8)) = 0
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(vf)+144)) = 3
	c = 1
	goto d
q:
	m.StepsLeft = b - 1
	Fn12750(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	Fn12784(m, l0, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vb != 0 {
		goto b
	}
	goto c
bV:
	mC = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+8))
	if mE == 0 {
		goto r
	}
	uY = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(uY+mE<<2-4)))
	X = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	mG = X - 142
	if int32(1)<<(uint(mG)%32)&61451 != 0 {
		goto bX
	}
	mH = 0
bY:
	if base.B2i32(mH|(base.B2i32(X == 44)|base.B2i32(X == 113)) == 0)&base.B2i32(X != 53) != 0 {
		goto r
	}
	if mC == X {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bW
e:
	mB = 1
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, mB)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	c = mB
	goto d
k:
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+8))
	uV = *(*int32)(unsafe.Add(a, uint32(mt)))
	dX = uV + mu<<2 - 4
	mv = mu + 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = 0
	mx = mv - 1
	if mx == mw {
		dZ = mw
		goto U
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	my = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if base.B2i32(h == mz)&base.B2i32(my == 2) != 0 {
		dZ = dY
		goto U
	}
	mA = 0
	m.StepsLeft = b - 1
	uW = Fn12746(m, mz, my, 8)
	a = m.M
	b = m.StepsLeft
	if uW == mA {
		dX = dX - 4
		mv = mx
		goto b1
	}
	dZ = mA
U:
	if dZ != 0 {
		goto bV
	}
	goto e
V:
	switch h - 191 {
	case 0, 1:
		goto j
	case 2:
		goto k
	default:
		goto q
	}
T:
	m.StepsLeft = b - 1
	uT = Fn12741(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	c = uT
	goto d
bn:
	l3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ur = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(us)
	dL = ur + l4<<2 - 4
	dM = l4
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(dL)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if U != 53 {
		goto b3
	}
	if aE != 2 {
		goto W
	}
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+8))
	if md == 0 {
		goto s
	}
	uz = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(uz+md<<2-4)))
	W = *(*int32)(unsafe.Add(a, uint32(me)+4))
	mf = W - 142
	if int32(1)<<(uint(mf)%32)&61451 != 0 {
		goto b5
	}
	mg = 0
b6:
	if base.B2i32(mg|(base.B2i32(W == 44)|base.B2i32(W == 113)) == 0)&base.B2i32(W != 53) != 0 {
		goto s
	}
	if 53 == W {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b4
bF:
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(lT)))
	dI = ul + lU<<2 - 4
	lV = lU + 1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = 0
	lX = lV - 1
	if lX == lW {
		dK = lW
		goto X
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	lY = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if base.B2i32(145 == lZ)&base.B2i32(lY == 2) != 0 {
		dK = dJ
		goto X
	}
	l2 = 0
	m.StepsLeft = b - 1
	um = Fn12746(m, lZ, lY, 32)
	a = m.M
	b = m.StepsLeft
	if um == l2 {
		dI = dI - 4
		lV = lX
		goto b9
	}
	dK = l2
X:
	if dK != 0 {
		goto ca
	}
cb:
	m.StepsLeft = b - 1
	uo = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	if uo == 0 {
		goto cc
	}
	uq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = 8228
	goto c
bl:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(lD)))
	dB = t8 + lE<<2 - 4
	lF = lE + 1
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lG = 0
	lH = lF - 1
	if lH == lG {
		dD = lG
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	lI = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if base.B2i32(33 == lJ)&base.B2i32(lI == 2) != 0 {
		dD = dC
		goto Y
	}
	lK = 0
	m.StepsLeft = b - 1
	t9 = Fn12746(m, lJ, lI, 8)
	a = m.M
	b = m.StepsLeft
	if t9 == lK {
		dB = dB - 4
		lF = lH
		goto cd
	}
	dD = lK
Y:
	if dD != 0 {
		goto ce
	}
cf:
	m.StepsLeft = b - 1
	lS = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lS
	if lS != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ui = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	if ui == 0 {
		goto cg
	}
	uk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(uk)
	goto c
bg:
	li = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+8))
	tV = *(*int32)(unsafe.Add(a, uint32(li)))
	dt = 1 - lj
	du = tV + lj<<2 - 4
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = 0
	if dt == 1 {
		S = lk
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(du)))
	if aC == 13447660 {
		S = lk
		goto t
	}
	tW = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if tW == 6 {
		goto ci
	}
cj:
	dt = dt + 1
	du = du - 4
	goto ch
bj:
	m.StepsLeft = b - 1
	lg = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lg
	if lg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	lh = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	if lh == 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn12718(m, l0, lh)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	goto c
bz:
	m.StepsLeft = b - 1
	k5 = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k5
	if k5 != 0 {
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	tK = *(*int32)(unsafe.Add(a, uint32(k6)))
	dq = tK + k7<<2 - 4
	k8 = k7 + 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = 0
	la = k8 - 1
	if la == k9 {
		ds = k9
		goto Z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	lb = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if base.B2i32(136 == lc)&base.B2i32(lb == 2) != 0 {
		ds = dr
		goto Z
	}
	ld = 0
	m.StepsLeft = b - 1
	tL = Fn12746(m, lc, lb, 8)
	a = m.M
	b = m.StepsLeft
	if tL == ld {
		dq = dq - 4
		k8 = la
		goto cl
	}
	ds = ld
Z:
	if ds != 0 {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	lf = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	if lf == 0 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn12718(m, l0, lf)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	goto c
bi:
	m.StepsLeft = b - 1
	k3 = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k3
	if k3 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	tE = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	if tE == 0 {
		goto cp
	}
	tG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	k4 = Fn2343(m, tG, 13447660)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k4
	if k4 != 0 {
		goto b
	}
	tI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tI)
	goto c
bK:
	tv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+52))
	if tw == 1 {
		goto aa
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+8))
	tx = *(*int32)(unsafe.Add(a, uint32(kV)))
	dn = tx + kW<<2 - 4
	kX = kW + 1
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = 0
	kZ = kX - 1
	if kZ == kY {
		dp = kY
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	k0 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if base.B2i32(145 == k1)&base.B2i32(k0 == 2) != 0 {
		dp = do
		goto ab
	}
	k2 = 0
	m.StepsLeft = b - 1
	ty = Fn12746(m, k1, k0, 32)
	a = m.M
	b = m.StepsLeft
	if ty == k2 {
		dn = dn - 4
		kX = kZ
		goto cq
	}
	dp = k2
ab:
	if dp == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
aa:
	m.StepsLeft = b - 1
	tA = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	if tA == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8236
	tC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tC)
	goto c
S:
	m.StepsLeft = b - 1
	kT = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = kT
	if kT != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	tm = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	if tm == 0 {
		goto cs
	}
	to = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	tp = Fn2344(m, to)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12742(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tr)
	kU = 1
ct:
	c = kU
	goto d
cu:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d5 & -2
	goto S
bb:
	switch h - 81 {
	case 0, 1, 2, 4, 17, 18, 35, 36, 42, 53, 60, 69:
		goto k
	case 3, 21, 55:
		goto j
	case 5, 7, 8, 9, 16, 19, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 37, 38, 39, 41, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 56, 57, 58, 61, 63, 65, 66, 67, 68:
		goto q
	case 6:
		goto cv
	case 10, 11, 12, 13, 14, 15:
		goto cw
	case 20:
		goto cx
	case 32:
		goto cy
	case 40, 59:
		goto ad
	case 62:
		goto cz
	case 64:
		goto cA
	default:
	}
	switch h - 6 {
	case 0, 16, 22, 33, 48:
		goto j
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 12, 15, 17, 18, 19, 20, 21, 23, 28, 29, 31, 32, 34, 35, 36, 37, 39, 40, 42:
		goto q
	case 3, 13, 14, 24, 27, 30, 41, 43, 44, 45, 46:
		goto k
	case 11:
		goto ad
	case 25:
		goto cB
	case 26:
		goto cu
	case 38, 47:
		goto cC
	default:
	}
	aH = h - 159
	if 22 < uint32(aH) {
		goto V
	}
	d6 = int32(1) << (uint(aH) % 32)
	if d6&12545 != 0 {
		goto j
	}
	if d6&65592 != 0 {
		goto k
	}
	if aH != 22 {
		goto V
	}
	goto T
cz:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(gC)))
	ah = 1 - gD
	bJ = ov + gD<<2 - 4
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 1 {
		goto cE
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ow = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if 143 == ow {
		goto cF
	}
cG:
	ah = ah + 1
	bJ = bJ - 4
	goto cD
ad:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(gf)))
	bz = oe + gg<<2 - 4
	gh = gg + 1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = 0
	gj = gh - 1
	if gj == gi {
		bB = gi
		goto ae
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	gk = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if base.B2i32(h == gl)&base.B2i32(gk == 2) != 0 {
		bB = bA
		goto ae
	}
	gm = 0
	m.StepsLeft = b - 1
	of = Fn12746(m, gl, gk, 8)
	a = m.M
	b = m.StepsLeft
	if of == gm {
		bz = bz - 4
		gh = gj
		goto cH
	}
	bB = gm
ae:
	if bB == 0 {
		goto e
	}
	gn = 0
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	if gq == 0 {
		goto u
	}
	og = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(og+gq<<2-4)))
	C = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	gs = C - 142
	if int32(1)<<(uint(gs)%32)&61451 != 0 {
		goto cJ
	}
	gt = 0
cK:
	if base.B2i32(gt|(base.B2i32(C == 44)|base.B2i32(C == 113)) == 0)&base.B2i32(C != 53) != 0 {
		goto u
	}
	if gn == C {
		goto cL
	}
cM:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cI
cw:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(f1)))
	bo = nZ + f2<<2 - 4
	f3 = q
	f4 = f2 + 1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = f4 - 1
	if f5 == 0 {
		bs = f3
		goto af
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if uint32(bq-91) <= 5 {
		goto cO
	}
cP:
	br = 0
	if base.B2i32(197 < uint32(bq))|0 == br {
		goto cQ
	}
	f6 = 0
cR:
	if base.B2i32(f6 != 0) == 0 {
		bo = bo - 4
		f3 = br
		f4 = f5
		goto cN
	}
	bs = br
af:
	if bs == 0 {
		goto e
	}
	bt = 0
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	if f8 == 0 {
		goto v
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(n2+f8<<2-4)))
	B = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	ga = B - 142
	if int32(1)<<(uint(ga)%32)&61451 != 0 {
		goto cT
	}
	gb = 0
cU:
	if base.B2i32(gb|(base.B2i32(B == 44)|base.B2i32(B == 113)) == 0)&base.B2i32(B != 53) != 0 {
		goto v
	}
	if bt == B {
		goto cV
	}
cW:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cS
cC:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bg = nK + fK<<2 - 4
	fL = fK + 1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 0
	fN = fL - 1
	if fN == fM {
		bi = fM
		goto ag
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	fO = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if base.B2i32(h == fP)&base.B2i32(fO == 2) != 0 {
		bi = bh
		goto ag
	}
	fQ = 0
	m.StepsLeft = b - 1
	nL = Fn12746(m, fP, fO, 8)
	a = m.M
	b = m.StepsLeft
	if nL == fQ {
		bg = bg - 4
		fL = fN
		goto cX
	}
	bi = fQ
ag:
	if bi == 0 {
		goto e
	}
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	if fS == 0 {
		goto w
	}
	nN = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(nN+fS<<2-4)))
	A = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fU = A - 142
	if int32(1)<<(uint(fU)%32)&61451 != 0 {
		goto cZ
	}
	fV = 0
c0:
	if base.B2i32(fV|(base.B2i32(A == 44)|base.B2i32(A == 113)) == 0)&base.B2i32(A != 53) != 0 {
		goto w
	}
	if nM == A {
		goto c1
	}
c2:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cY
cy:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(ft)))
	a8 = nx + fu<<2 - 4
	fv = fu + 1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = 0
	fx = fv - 1
	if fx == fw {
		ba = fw
		goto ah
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	fy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if base.B2i32(113 == fz)&base.B2i32(fy == 2) != 0 {
		ba = a9
		goto ah
	}
	fA = 0
	m.StepsLeft = b - 1
	ny = Fn12746(m, fz, fy, 16)
	a = m.M
	b = m.StepsLeft
	if ny == fA {
		a8 = a8 - 4
		fv = fx
		goto c3
	}
	ba = fA
ah:
	if ba == 0 {
		goto e
	}
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if fC == 0 {
		goto x
	}
	nz = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(nz+fC<<2-4)))
	z = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	fE = z - 142
	if int32(1)<<(uint(fE)%32)&61451 != 0 {
		goto c5
	}
	fF = 0
c6:
	if base.B2i32(fF|(base.B2i32(z == 44)|base.B2i32(z == 113)) == 0)&base.B2i32(z != 53) != 0 {
		goto x
	}
	if 113 == z {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto c4
cA:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(fl)))
	a5 = nr + fm<<2 - 4
	fn = fm + 1
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 0
	fp = fn - 1
	if fp == fo {
		a7 = fo
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	fq = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if base.B2i32(145 == fr)&base.B2i32(fq == 2) != 0 {
		a7 = a6
		goto ai
	}
	fs = 0
	m.StepsLeft = b - 1
	ns = Fn12746(m, fr, fq, 32)
	a = m.M
	b = m.StepsLeft
	if ns == fs {
		a5 = a5 - 4
		fn = fp
		goto c9
	}
	a7 = fs
ai:
	if a7 != 0 {
		goto aj
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 145
	m.StepsLeft = b - 1
	nu = Fn12723(m, l0, d)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
cv:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(eF)))
	aQ = 1 - eG
	aR = m0 + eG<<2 - 4
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 1 {
		goto db
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m1 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if 181 == m1 {
		goto dc
	}
dd:
	aQ = aQ + 1
	aR = aR - 4
	goto da
cx:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(eo)))
	aM = mU + ep<<2 - 4
	eq = ep + 1
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 0
	es = eq - 1
	if es == er {
		aO = er
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	et = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if base.B2i32(31 == eu)&base.B2i32(et == 2) != 0 {
		aO = aN
		goto ak
	}
	ev = 0
	m.StepsLeft = b - 1
	mV = Fn12746(m, eu, et, 8)
	a = m.M
	b = m.StepsLeft
	if mV == ev {
		aM = aM - 4
		eq = es
		goto de
	}
	aO = ev
ak:
	if aO == 0 {
		goto df
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	Z = ew
	aP = ew
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == ey {
		goto l
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ex)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+aP)))
	w = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	ez = w - 142
	if int32(1)<<(uint(ez)%32)&61451 != 0 {
		goto dh
	}
	eA = 0
di:
	if eA != 0 {
		goto l
	}
	eB = w - 179
	if int32(1)<<(uint(eB)%32)&1251 != 0 {
		goto dj
	}
	eC = 0
dk:
	if eC != 0 {
		goto l
	}
	eD = w - 31
	if int32(1)<<(uint(eD)%32)&4202497 != 0 {
		goto dl
	}
	eE = 0
dm:
	if base.B2i32(w == 101)|base.B2i32(w == 113)|eE != 0 {
		goto l
	}
	Z = Z + 1
	aP = aP + 4
	goto dg
cB:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(d7)))
	aI = mO + d8<<2 - 4
	d9 = d8 + 1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = 0
	eb = d9 - 1
	if eb == ea {
		aK = ea
		goto al
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if base.B2i32(31 == ed)&base.B2i32(ec == 2) != 0 {
		aK = aJ
		goto al
	}
	ee = 0
	m.StepsLeft = b - 1
	mP = Fn12746(m, ed, ec, 8)
	a = m.M
	b = m.StepsLeft
	if mP == ee {
		aI = aI - 4
		d9 = eb
		goto dn
	}
	aK = ee
al:
	if aK == 0 {
		goto do
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	Y = ef
	aL = ef
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == eh {
		goto m
	}
	mR = *(*int32)(unsafe.Add(a, uint32(eg)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR+aL)))
	v = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	ei = v - 142
	if int32(1)<<(uint(ei)%32)&61451 != 0 {
		goto dq
	}
	ej = 0
dr:
	if ej != 0 {
		goto m
	}
	ek = v - 179
	if int32(1)<<(uint(ek)%32)&1251 != 0 {
		goto ds
	}
	el = 0
dt:
	if el != 0 {
		goto m
	}
	em = v - 31
	if int32(1)<<(uint(em)%32)&4202497 != 0 {
		goto du
	}
	en = 0
dv:
	if base.B2i32(v == 101)|base.B2i32(v == 113)|en != 0 {
		goto m
	}
	Y = Y + 1
	aL = aL + 4
	goto dp
do:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 24)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
dw:
	if base.B2i32(uint32(Y) < uint32(eh)) == 0 {
		goto dx
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8249
	goto c
m:
	goto dw
dq:
	ej = base.B2i32(uint32(ei) <= 15)
	goto dr
ds:
	el = base.B2i32(uint32(ek) <= 10)
	goto dt
du:
	en = base.B2i32(uint32(em) <= 22)
	goto dv
dx:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 21)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto dy
df:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 24)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	goto c
dz:
	if base.B2i32(uint32(Z) < uint32(ey)) == 0 {
		goto dA
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8249
	c = q
	goto d
l:
	goto dz
dh:
	eA = base.B2i32(uint32(ez) <= 15)
	goto di
dj:
	eC = base.B2i32(uint32(eB) <= 10)
	goto dk
dl:
	eE = base.B2i32(uint32(eD) <= 22)
	goto dm
dA:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 21)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto dB
dC:
	if eH == 0 {
		goto dD
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(e4)))
	aX = ne + e5<<2 - 4
	e6 = e5 + 1
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 0
	e8 = e6 - 1
	if e8 == e7 {
		aZ = e7
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if base.B2i32(87 == fa)&base.B2i32(e9 == 2) != 0 {
		aZ = aY
		goto am
	}
	fb = 0
	m.StepsLeft = b - 1
	nf = Fn12746(m, fa, e9, 8)
	a = m.M
	b = m.StepsLeft
	if nf == fb {
		aX = aX - 4
		e6 = e8
		goto dE
	}
	aZ = fb
am:
	if aZ == 0 {
		goto e
	}
	fc = 0
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if fe == 0 {
		goto y
	}
	ng = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(ng+fe<<2-4)))
	y = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	fg = y - 142
	if int32(1)<<(uint(fg)%32)&61451 != 0 {
		goto dG
	}
	fh = 0
dH:
	if base.B2i32(fh|(base.B2i32(y == 44)|base.B2i32(y == 113)) == 0)&base.B2i32(y != 53) != 0 {
		goto y
	}
	if fc == y {
		goto dI
	}
dJ:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto dF
an:
	goto dC
dK:
	eH = aS
	goto an
db:
	eH = 0
	goto an
dc:
	m2 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if m2 == 2 {
		goto dK
	}
	goto dd
dD:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eJ
	if eI == eJ {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(eK)))
	aT = m3 + eL<<2 - 4
	eM = eL + 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = eM - 1
	if eN != 0 {
		goto dM
	}
dN:
	ab = 0
dO:
	if ab == 0 {
		goto e
	}
	eO = 0
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	if eQ == 0 {
		goto z
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(m7+eQ<<2-4)))
	x = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = x - 142
	if int32(1)<<(uint(eS)%32)&61451 != 0 {
		goto dQ
	}
	eT = 0
dR:
	if base.B2i32(eT|(base.B2i32(x == 44)|base.B2i32(x == 113)) == 0)&base.B2i32(x != 53) != 0 {
		goto z
	}
	if eO == x {
		goto dS
	}
dT:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto dP
dM:
	aa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if eI == aa {
		goto dU
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	m.StepsLeft = b - 1
	m6 = Fn12746(m, m4, m5, 8)
	a = m.M
	b = m.StepsLeft
	if m6 == 0 {
		aT = aT - 4
		eM = eN
		goto dL
	}
	goto dN
dU:
	ab = aa
	goto dO
dV:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if eV != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
dY:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aV = 0
	eY = aU + 1
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = eY - 1
	if eZ == 0 {
		goto d0
	}
	e0 = 4
	aW = aV - e0
	nc = *(*int32)(unsafe.Add(a, uint32(aV+(eX+aU<<2)-e0)))
	if nc != ab {
		aV = aW
		eY = eZ
		goto dZ
	}
	e1 = -4 - aW
	if e1 != 0 {
		goto d1
	}
d2:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nd = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = nd - 1
d0:
	goto c
z:
	goto dV
dQ:
	eT = base.B2i32(uint32(eS) <= 15)
	goto dR
dS:
	m8 = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if m8 == eO {
		goto z
	}
	goto dT
dW:
	m9 = *(*int32)(unsafe.Add(a, uint32(eU)))
	na = *(*int32)(unsafe.Add(a, uint32(m9+eV<<2-4)))
	if na == ab {
		goto dY
	}
	goto dX
d1:
	e2 = eX + aU<<2 + aW
	base.MemoryCopy(m, e2, e2+4, e1)
	goto d2
d3:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if fj != 0 {
		goto d4
	}
	a0 = q
d5:
	nk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if nk == 87 {
		goto d6
	}
d7:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
d8:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nn = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	no = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = a1
	ac = nn
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac != 0 {
		goto d9
	}
ea:
	c = 1
	goto d
y:
	goto d3
dG:
	fh = base.B2i32(uint32(fg) <= 15)
	goto dH
dI:
	nh = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	if nh == fc {
		goto y
	}
	goto dJ
d4:
	ni = *(*int32)(unsafe.Add(a, uint32(fi)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni+fj<<2-4)))
	a0 = nj
	goto d5
d6:
	nl = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if nl == 2 {
		goto d8
	}
	goto d7
d9:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ac - 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(no+a4<<2)))
	np = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if np != 87 {
		a2 = a3
		ac = a4
		goto ao
	}
	nq = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if nq != 2 {
		a2 = a3
		ac = a4
		goto ao
	}
	goto ea
aj:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto c
eb:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	if fH != 0 {
		goto ec
	}
	bb = 0
ed:
	nD = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if nD == 113 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
eg:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nG = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = bc
	ad = nG
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto eh
	}
ei:
	c = 1
	goto d
x:
	goto eb
c5:
	fF = base.B2i32(uint32(fE) <= 15)
	goto c6
c7:
	nA = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if nA == 2 {
		goto x
	}
	goto c8
ec:
	nB = *(*int32)(unsafe.Add(a, uint32(fG)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB+fH<<2-4)))
	bb = nC
	goto ed
ee:
	nE = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if nE == 2 {
		goto eg
	}
	goto ef
eh:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ad - 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(nH+bf<<2)))
	nI = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if nI != 113 {
		bd = be
		ad = bf
		goto ap
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	if nJ != 2 {
		bd = be
		ad = bf
		goto ap
	}
	goto ei
ej:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	if fY != 0 {
		goto ek
	}
	bj = 0
el:
	nR = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if fW == nR {
		goto em
	}
en:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fZ = nU
eo:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = bk
	ae = nV
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 0 {
		goto ep
	}
eq:
	c = 1
	goto d
w:
	goto ej
cZ:
	fV = base.B2i32(uint32(fU) <= 15)
	goto c0
c1:
	nO = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	if nO == 2 {
		goto w
	}
	goto c2
ek:
	nP = *(*int32)(unsafe.Add(a, uint32(fX)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+fY<<2-4)))
	bj = nQ
	goto el
em:
	nS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if nS == 2 {
		fZ = fW
		goto eo
	}
	goto en
ep:
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = ae - 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(nW+bn<<2)))
	nX = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	if nX != fZ {
		bl = bm
		ae = bn
		goto aq
	}
	nY = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	if nY != 2 {
		bl = bm
		ae = bn
		goto aq
	}
	goto eq
cO:
	n0 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if n0 == 2 {
		bs = bp
		goto af
	}
	goto cP
cQ:
	n1 = *(*int32)(unsafe.Add(a, uint32(bq<<5)+uint32(_consts[24])))
	f6 = n1 & 8
	goto cR
er:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if gd != 0 {
		goto es
	}
	bu = bt
et:
	n6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if n6 == n7 {
		goto eu
	}
ev:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
ew:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oa = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	ob = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	af = oa
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto ex
	}
ey:
	goto c
v:
	goto er
cT:
	gb = base.B2i32(uint32(ga) <= 15)
	goto cU
cV:
	n3 = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	if n3 == bt {
		goto v
	}
	goto cW
es:
	n4 = *(*int32)(unsafe.Add(a, uint32(gc)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4+gd<<2-4)))
	bu = n5
	goto et
eu:
	n8 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if n8 == 2 {
		goto ew
	}
	goto ev
ex:
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = af - 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(ob+by<<2)))
	oc = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	if 5 < uint32(oc-91) {
		bw = bx
		af = by
		goto ar
	}
	od = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	if od != 2 {
		bw = bx
		af = by
		goto ar
	}
	goto ey
ez:
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	if gv != 0 {
		goto eA
	}
	bC = q
eB:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ok = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if gw == ok {
		goto eC
	}
eD:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	on = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	gx = on
eE:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oo = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	op = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = bD
	ag = oo
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto eF
	}
eG:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	os = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	ot = *(*int32)(unsafe.Add(a, uint32(bH)))
	gz = bH
	bI = os
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI != 0 {
		goto eI
	}
eJ:
	c = 1
	goto d
u:
	goto ez
cJ:
	gt = base.B2i32(uint32(gs) <= 15)
	goto cK
cL:
	oh = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	if oh == gn {
		goto u
	}
	goto cM
eA:
	oi = *(*int32)(unsafe.Add(a, uint32(gu)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi+gv<<2-4)))
	bC = oj
	goto eB
eC:
	ol = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if ol == 2 {
		gx = gw
		goto eE
	}
	goto eD
eF:
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = ag - 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(op+bG<<2)))
	oq = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	if oq != gx {
		bE = bF
		ag = bG
		goto as
	}
	or = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	if or != 2 {
		bE = bF
		ag = bG
		goto as
	}
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = bI - 1
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(ot+gB<<2)))
	if ou != 13447660 {
		gz = gA
		bI = gB
		goto eH
	}
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn12750(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	bK = 1
	if n == 0 {
		c = bK
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(gH)))
	D = 0
	bL = oz
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != gI {
		goto eM
	}
	gJ = 0
	if d == gJ {
		goto at
	}
	gK = gJ
eN:
	*(*int32)(unsafe.Add(a, uint32(d))) = gK
at:
	if uint32(D) < uint32(gI) {
		c = bK
		goto d
	}
	bM = -1
	gL = n - -64
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(gL)))
	if ak == 0 {
		goto au
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if oB == 28 {
		goto au
	}
	gL = ak + 68
	goto eO
av:
	goto eK
aw:
	n = gG
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(d))) = gE
	gG = gF
	goto aw
cE:
	aj = 0
	if d == aj {
		n = aj
		goto av
	}
	gE = aj
	gF = aj
	goto ax
eP:
	if d == 0 {
		gG = ai
		goto aw
	}
	gE = 0 - ah
	gF = ai
	goto ax
cF:
	ox = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if ox == 2 {
		goto eP
	}
	goto cG
eM:
	oA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if n != oA {
		D = D + 1
		bL = bL + 4
		goto eL
	}
	if d != 0 {
		gK = D
		goto eN
	}
	goto at
n:
	if aw == -1 {
		c = bK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	goto b
eQ:
	if ak == 0 {
		aw = bM
		goto n
	}
	bN = n
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	if i == 0 {
		aw = bM
		goto n
	}
	oC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if oC != 164 {
		bN = i
		goto ay
	}
	oD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if oD != 2 {
		bN = i
		goto ay
	}
	oE = m.G0
	E = oE - 16
	m.G0 = E
	gM = i - -64
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(gM)))
	if al == 0 {
		goto az
	}
	oF = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if oF == 21 {
		goto az
	}
	gM = al + 68
	goto eR
au:
	goto eQ
eS:
	if al == 0 {
		goto eT
	}
	e = 0
eU:
	m.G0 = E + 16
	if e == 0 {
		aw = bM
		goto n
	}
	ao = m.G0
	ap = ao + -64
	m.G0 = ap
	base.MemoryFill(m, ao+-56, int32(0), int32(56))
	*(*int32)(unsafe.Add(a, uint32(ap)+52)) = 11
	oL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = oL
	gQ = n + 32
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if o != 0 {
		goto eW
	}
	f = ao + -56
	oV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	as = oV
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != 0 {
		goto eY
	}
	l = 3
	if e == 0 {
		g = l
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	switch p - 9 {
	case 0, 2:
		goto eZ
	case 1:
		g = l
		goto f
	default:
	}
	if p != 1 {
		g = l
		goto f
	}
eZ:
	s = e
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = 0
	if base.B2i32(s == gU)|base.B2i32(s == f) == gU {
		goto e1
	}
	gW = 0
	if base.B2i32(int32(1)<<(uint(p)%32)&3594 == gW)|(base.B2i32(f == gW)|base.B2i32(11 < uint32(p)))|s != 0 {
		g = l
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if at != 10 {
		goto e2
	}
	if p != 9 {
		g = l
		goto f
	}
	gX = e + 32
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(gX)))
	if bR == 0 {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	if gY == 10 {
		g = l
		goto f
	}
	if gY != 1 {
		gX = bR + 20
		goto e3
	}
	g = l
f:
	au = g
aA:
	if au == -1 {
		goto e4
	}
e5:
	g5 = au
e6:
	m.G0 = ap - -64
	aw = g5
	goto n
az:
	goto eS
eT:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	j = oG
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto A
	}
	gN = 0
	oH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if oH != 165 {
		am = gN
		goto aC
	}
	oI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if oI != 2 {
		am = gN
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(E+12))) = j
	am = 1
aC:
	if am == 1 {
		goto A
	}
	if am != 2 {
		goto e7
	}
e8:
	an = j
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == an {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if gP != 0 {
		j = gP
		goto aB
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(an)+28))
	an = oJ
	goto e9
fa:
	oK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e = oK
	goto eU
A:
	goto fa
e7:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if gO != 0 {
		j = gO
		goto aB
	}
	goto e8
eW:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	m.StepsLeft = b - 1
	bO = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, aq, o)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if bO == 0 {
		goto aD
	}
	oO = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ar = bO
	r = oO
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto aD
	}
	oP = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	m.StepsLeft = b - 1
	bP = m.T0[oP].(func(*base.Module, int32, int32) int32)(m, aq, r)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	if bP == 0 {
		k = 0
		goto fb
	}
	m.StepsLeft = b - 1
	Fn12564(m, ar, bP)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if gR != 0 {
		ar = bP
		r = gR
		goto aE
	}
	bQ = ar
	F = r
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if gS|base.B2i32(F == o) == 0 {
		goto fd
	}
	if F != o {
		ar = bQ
		r = gS
		goto aE
	}
aD:
	k = bO
fb:
	if k == 0 {
		g5 = 0
		goto e6
	}
	G = ao + -56
	gT = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if gT != 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = k
ff:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = G
	oU = *(*int32)(unsafe.Add(a, uint32(G)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = oU
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = k
	gQ = o + 20
	goto eV
fd:
	oS = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	oT = *(*int32)(unsafe.Add(a, uint32(F)+28))
	bQ = oS
	F = oT
	goto fc
fe:
	*(*int32)(unsafe.Add(a, uint32(gT)+20)) = k
	goto ff
eY:
	oW = *(*int32)(unsafe.Add(a, uint32(as)+20))
	m.StepsLeft = b - 1
	Fn12567(m, as)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	as = oW
	goto eX
aF:
	au = 3
	goto aA
g:
	au = -1
	goto aA
e1:
	oY = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if oY == 14 {
		goto fg
	}
	gV = 28
fh:
	oZ = *(*int32)(unsafe.Add(a, uint32(s+gV)))
	s = oZ
	goto e0
fg:
	gV = 60
	goto fh
fi:
	if p != 9 {
		goto g
	}
	if at == 1 {
		goto B
	}
	if at != 11 {
		goto g
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if gZ == 0 {
		goto g
	}
	bS = 1
	H = gZ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(H)+44))
	switch g0 - 1 {
	case 0:
		goto fj
	default:
	case 2:
		g = g0
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if g1 != 0 {
		H = g1
		goto aG
	}
	if bS == 0 {
		goto B
	}
	goto g
e2:
	if at != 3 {
		goto fi
	}
	if p != 9 {
		goto g
	}
	g = l
	goto f
B:
	g3 = e + 32
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g3)))
	if bT != 0 {
		goto fl
	}
	goto g
fm:
	g2 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if g2 != 0 {
		bS = 0
		H = g2
		goto aG
	}
	goto B
fj:
	if bS != 0 {
		goto fm
	}
	goto aF
fl:
	o0 = *(*int32)(unsafe.Add(a, uint32(bT)+44))
	if o0 != 1 {
		g3 = bT + 20
		goto fk
	}
	goto aF
e4:
	if f != 0 {
		goto fn
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bU = o1
fo:
	o2 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if o2 == 11 {
		goto fp
	}
	m.StepsLeft = b - 1
	Fn12566(m, e, f, bU)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
aH:
	goto e5
fn:
	bU = 0
	goto fo
fp:
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if g4 == 0 {
		goto aH
	}
	av = g4
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto aH
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	m.StepsLeft = b - 1
	Fn12566(m, e, av, bU)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	av = o3
	goto fq
bv:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if de == 0 {
		goto C
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if s2 != 164 {
		goto C
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if s3 != 2 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 37)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto c
bE:
	m.StepsLeft = b - 1
	sX = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	if sX == 0 {
		goto fr
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s0 = Fn2344(m, sZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12742(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	goto c
br:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	sG = *(*int32)(unsafe.Add(a, uint32(j9)))
	c5 = sG + ka<<2 - 4
	kb = ka + 1
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = 0
	kd = kb - 1
	if kd == kc {
		c7 = kc
		goto aI
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ke = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if base.B2i32(145 == kf)&base.B2i32(ke == 2) != 0 {
		c7 = c6
		goto aI
	}
	kg = 0
	m.StepsLeft = b - 1
	sH = Fn12746(m, kf, ke, 32)
	a = m.M
	b = m.StepsLeft
	if sH == kg {
		c5 = c5 - 4
		kb = kd
		goto fs
	}
	c7 = kg
aI:
	if c7 != 0 {
		goto ft
	}
fu:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+8))
	sJ = *(*int32)(unsafe.Add(a, uint32(kh)))
	c8 = sJ + ki<<2 - 4
	kj = ki + 1
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = 0
	kl = kj - 1
	if kl == kk {
		da = kk
		goto aJ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	km = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if base.B2i32(164 == kn)&base.B2i32(km == 2) != 0 {
		da = c9
		goto aJ
	}
	ko = 0
	m.StepsLeft = b - 1
	sK = Fn12746(m, kn, km, 8)
	a = m.M
	b = m.StepsLeft
	if sK == ko {
		c8 = c8 - 4
		kj = kl
		goto fv
	}
	da = ko
aJ:
	if da == 0 {
		goto D
	}
	kp = 0
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	if kr == 0 {
		goto E
	}
	sL = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(sL+kr<<2-4)))
	R = *(*int32)(unsafe.Add(a, uint32(ks)+4))
	kt = R - 142
	if int32(1)<<(uint(kt)%32)&61451 != 0 {
		goto fx
	}
	ku = 0
fy:
	if base.B2i32(ku|(base.B2i32(R == 44)|base.B2i32(R == 113)) == 0)&base.B2i32(R != 53) != 0 {
		goto E
	}
	if kp == R {
		goto fz
	}
fA:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto fw
bu:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 105
	c = q
	goto d
bL:
	m.StepsLeft = b - 1
	sz = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	if sz == 0 {
		goto fB
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sB)+60)) = 182
	sC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = 8229
	sD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sD)
	sE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8253
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = sE
	goto c
bM:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+8))
	ss = *(*int32)(unsafe.Add(a, uint32(j0)))
	c2 = ss + j1<<2 - 4
	j2 = j1 + 1
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = 0
	j4 = j2 - 1
	if j4 == j3 {
		c4 = j3
		goto aK
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	j5 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if base.B2i32(145 == j6)&base.B2i32(j5 == 2) != 0 {
		c4 = c3
		goto aK
	}
	j7 = 0
	m.StepsLeft = b - 1
	st = Fn12746(m, j6, j5, 32)
	a = m.M
	b = m.StepsLeft
	if st == j7 {
		c2 = c2 - 4
		j2 = j4
		goto fC
	}
	c4 = j7
aK:
	if c4 != 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	j8 = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j8
	if j8 != 0 {
		goto b
	}
	sw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sw)
	m.StepsLeft = b - 1
	sx = Fn12776(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	if sx != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bt:
	sp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sp)
	m.StepsLeft = b - 1
	sq = Fn12776(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	if sq != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bA:
	m.StepsLeft = b - 1
	sn = Fn12776(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if sn != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bB:
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	se = int32(*(*uint8)(unsafe.Add(a, uint32(sd)+122)))
	if se == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	sf = Fn12776(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	if sf != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bI:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cX == 0 {
		goto F
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if r0 != 164 {
		goto F
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if r1 != 2 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 38)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto c
bD:
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	rK = *(*int32)(unsafe.Add(a, uint32(jo)))
	cQ = rK + jp<<2 - 4
	jq = jp + 1
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = 0
	js = jq - 1
	if js == jr {
		cS = jr
		goto aL
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	jt = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if base.B2i32(164 == ju)&base.B2i32(jt == 2) != 0 {
		cS = cR
		goto aL
	}
	jv = 0
	m.StepsLeft = b - 1
	rL = Fn12746(m, ju, jt, 8)
	a = m.M
	b = m.StepsLeft
	if rL == jv {
		cQ = cQ - 4
		jq = js
		goto fF
	}
	cS = jv
aL:
	if cS != 0 {
		goto aM
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+8))
	if jK != 0 {
		goto fG
	}
	cW = 0
fH:
	rT = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if rT != 143 {
		goto G
	}
	rU = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	if rU == 2 {
		rV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.StepsLeft = b - 1
		rW = Fn2344(m, rV)
		a = m.M
		b = m.StepsLeft
	}
G:
	m.StepsLeft = b - 1
	jL = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jL
	if jL != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	rY = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	if rY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bC:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(i0)))
	cJ = rt + i1<<2 - 4
	i2 = i1 + 1
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = 0
	i4 = i2 - 1
	if i4 == i3 {
		cL = i3
		goto aN
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	i5 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if base.B2i32(164 == i6)&base.B2i32(i5 == 2) != 0 {
		cL = cK
		goto aN
	}
	i7 = 0
	m.StepsLeft = b - 1
	ru = Fn12746(m, i6, i5, 8)
	a = m.M
	b = m.StepsLeft
	if ru == i7 {
		cJ = cJ - 4
		i2 = i4
		goto fI
	}
	cL = i7
aN:
	if cL != 0 {
		goto fJ
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	if jm != 0 {
		goto fK
	}
	cP = 0
fL:
	rD = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if rD != 143 {
		goto H
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if rE == 2 {
		rF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.StepsLeft = b - 1
		rG = Fn2344(m, rF)
		a = m.M
		b = m.StepsLeft
	}
H:
	m.StepsLeft = b - 1
	jn = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jn
	if jn != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	rI = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	if rI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bG:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(iK)))
	cF = ri + iL<<2 - 4
	iM = iL + 1
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = 0
	iO = iM - 1
	if iO == iN {
		cH = iN
		goto aO
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	iP = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if base.B2i32(158 == iQ)&base.B2i32(iP == 2) != 0 {
		cH = cG
		goto aO
	}
	iR = 0
	m.StepsLeft = b - 1
	rj = Fn12746(m, iQ, iP, 8)
	a = m.M
	b = m.StepsLeft
	if rj == iR {
		cF = cF - 4
		iM = iO
		goto fM
	}
	cH = iR
aO:
	if cH != 0 {
		goto fN
	}
fO:
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	if iZ != 0 {
		goto fP
	}
	cI = 0
fQ:
	ro = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if ro == 158 {
		goto fR
	}
fS:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
fT:
	m.StepsLeft = b - 1
	rr = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	if rr != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bH:
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	rb = *(*int32)(unsafe.Add(a, uint32(ix)))
	cC = rb + iy<<2 - 4
	iz = iy + 1
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = 0
	iB = iz - 1
	if iB == iA {
		cE = iA
		goto aP
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	iC = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if base.B2i32(158 == iD)&base.B2i32(iC == 2) != 0 {
		cE = cD
		goto aP
	}
	iE = 0
	m.StepsLeft = b - 1
	rc = Fn12746(m, iD, iC, 8)
	a = m.M
	b = m.StepsLeft
	if rc == iE {
		cC = cC - 4
		iz = iB
		goto fU
	}
	cE = iE
aP:
	if cE != 0 {
		goto aQ
	}
fV:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rg = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if rg != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
aR:
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	q9 = Fn2344(m, q8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12742(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	c = iw
	goto d
by:
	m.StepsLeft = b - 1
	it = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = it
	if it != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8252
	m.StepsLeft = b - 1
	q5 = Fn12767(m, l0, l1, 3)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = iu
	if q5 == iu {
		goto fW
	}
	iv = 1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if q7&2 == 0 {
		c = iv
		goto d
	}
	iw = iv
	goto aR
bJ:
	m.StepsLeft = b - 1
	iq = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = iq
	if iq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8251
	m.StepsLeft = b - 1
	q1 = Fn12767(m, l0, l1, 4)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ir
	if q1 == ir {
		goto fX
	}
	is = 1
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if q3&2 != 0 {
		iw = is
		goto aR
	}
	c = is
	goto d
bm:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	goto c
bw:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qD = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+8))
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(qE)
	cp = qD + h7<<2 - 4
	cq = h7
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.B2i32(cs != 113)|base.B2i32(cr != 2) == 0 {
		goto aS
	}
	if base.B2i32(197 < uint32(cs))|base.B2i32(7 < uint32(cr)) == 0 {
		goto fZ
	}
	ih = 0
f0:
	if base.B2i32(ih != 0) == 0 {
		goto I
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cy != 145 {
		goto f1
	}
	qS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qS != 2 {
		goto i
	}
I:
	cp = cp - 4
	cq = cq - 1
	goto fY
bo:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(hT)))
	ci = 1 - hU
	cj = qu + hU<<2 - 4
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci == 1 {
		goto f3
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	qv = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if 181 == qv {
		goto f4
	}
f5:
	ci = ci + 1
	cj = cj - 4
	goto f2
bx:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	qn = *(*int32)(unsafe.Add(a, uint32(hL)))
	cf = qn + hM<<2 - 4
	hN = hM + 1
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = 0
	hP = hN - 1
	if hP == hO {
		ch = hO
		goto aT
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if base.B2i32(145 == hR)&base.B2i32(hQ == 2) != 0 {
		ch = cg
		goto aT
	}
	hS = 0
	m.StepsLeft = b - 1
	qo = Fn12746(m, hR, hQ, 32)
	a = m.M
	b = m.StepsLeft
	if qo == hS {
		cf = cf - 4
		hN = hP
		goto f6
	}
	ch = hS
aT:
	if ch != 0 {
		goto f7
	}
f8:
	m.StepsLeft = b - 1
	qq = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	if qq == 0 {
		goto f9
	}
	qs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = qt
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8250
	goto c
bq:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	qb = *(*int32)(unsafe.Add(a, uint32(hC)))
	cc = qb + hD<<2 - 4
	hE = hD + 1
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = 0
	hG = hE - 1
	if hG == hF {
		ce = hF
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	hH = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if base.B2i32(145 == hI)&base.B2i32(hH == 2) != 0 {
		ce = cd
		goto aU
	}
	hJ = 0
	m.StepsLeft = b - 1
	qc = Fn12746(m, hI, hH, 32)
	a = m.M
	b = m.StepsLeft
	if qc == hJ {
		cc = cc - 4
		hE = hG
		goto ga
	}
	ce = hJ
aU:
	if ce != 0 {
		goto gb
	}
gc:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qe = *(*int32)(unsafe.Add(a, uint32(hK)))
	qf = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(qe+qf<<2-4)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+4))
	if uint32(qh-91) <= 5 {
		goto gd
	}
ge:
	m.StepsLeft = b - 1
	ql = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bh:
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(hu)))
	b9 = p6 + hv<<2 - 4
	hw = hv + 1
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = 0
	hy = hw - 1
	if hy == hx {
		cb = hx
		goto aV
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	hz = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if base.B2i32(145 == hA)&base.B2i32(hz == 2) != 0 {
		cb = ca
		goto aV
	}
	hB = 0
	m.StepsLeft = b - 1
	p7 = Fn12746(m, hA, hz, 32)
	a = m.M
	b = m.StepsLeft
	if p7 == hB {
		b9 = b9 - 4
		hw = hy
		goto gf
	}
	cb = hB
aV:
	if cb != 0 {
		goto gg
	}
gh:
	m.StepsLeft = b - 1
	p9 = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	if p9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bc:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+8))
	if pZ != 0 {
		goto gi
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	ay = hl
	b8 = hl
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == hn {
		goto o
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(hm)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2+b8)))
	K = *(*int32)(unsafe.Add(a, uint32(p3)+4))
	ho = K - 142
	if int32(1)<<(uint(ho)%32)&61451 != 0 {
		goto gk
	}
	hp = 0
gl:
	if hp != 0 {
		goto o
	}
	hq = K - 179
	if int32(1)<<(uint(hq)%32)&1251 != 0 {
		goto gm
	}
	hr = 0
gn:
	if hr != 0 {
		goto o
	}
	hs = K - 31
	if int32(1)<<(uint(hs)%32)&4202497 != 0 {
		goto gp
	}
	ht = 0
gq:
	if base.B2i32(K == 101)|base.B2i32(K == 113)|ht != 0 {
		goto o
	}
	ay = ay + 1
	b8 = b8 + 4
	goto gj
bp:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	J = 1
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pL = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	if uint32(pL) < 2 {
		c = J
		goto d
	}
	pM = *(*int32)(unsafe.Add(a, uint32(hh)))
	b3 = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	if b3 == 0 {
		c = J
		goto d
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if pN != 31 {
		c = J
		goto d
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if pO == 0 {
		c = J
		goto d
	}
	m.StepsLeft = b - 1
	Fn12561(m, b3)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pQ = *(*int32)(unsafe.Add(a, uint32(hi)+8))
	if pQ != 0 {
		goto gr
	}
	hj = 0
gs:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pT = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	pU = *(*int32)(unsafe.Add(a, uint32(b4)))
	hk = b4
	b5 = pT
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 == 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(hk)+8)) = b5 - 1
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(pU+b7<<2)))
	if pV != hj {
		hk = b6
		b5 = b7
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b7 + 1
gu:
	m.StepsLeft = b - 1
	pW = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if pW == 0 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8234
	c = J
	goto d
bk:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	I = 1
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pB = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	if uint32(pB) < 2 {
		c = I
		goto d
	}
	pC = *(*int32)(unsafe.Add(a, uint32(hc)))
	ax = *(*int32)(unsafe.Add(a, uint32(pC)+4))
	if ax == 0 {
		c = I
		goto d
	}
	pD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if pD != 31 {
		c = I
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(hd)))
	b0 = 1 - he
	b1 = pE + he<<2 - 4
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 1 {
		goto gx
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	pF = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if 181 == pF {
		goto gy
	}
gz:
	b0 = b0 + 1
	b1 = b1 - 4
	goto gw
bs:
	g6 = 0
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, g6)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	g7 = 1
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pr = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(g8)))
	bW = 0
	bX = ps
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW != pr {
		goto gB
	}
	g9 = 0
gC:
	if g9 != 0 {
		c = g7
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pv = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	if pv != 0 {
		goto gD
	}
	bZ = g6
gE:
	py = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	m.StepsLeft = b - 1
	hb = Fn12771(m, l0, bZ, l1, py)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = hb
	if hb != 0 {
		goto b
	}
	c = g7
	goto d
bf:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 19)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto c
be:
	m.StepsLeft = b - 1
	pn = Fn12775(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	if pn != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bd:
	o6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o6 != 0 {
		goto gF
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+88))
	m.StepsLeft = b - 1
	pe = Fn12595(m, l1, d, pd)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	bV = pe
gG:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bV
	if bV != 0 {
		goto b
	}
	pg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if pg == 0 {
		goto gH
	}
	m.StepsLeft = b - 1
	pk = Fn12748(m, l0, d)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if pm == 0 {
		goto c
	}
	goto b
gF:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 2)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+88))
	m.StepsLeft = b - 1
	pa = Fn12596(m, l1, d, o9)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	bV = pa
	goto gG
gH:
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+88))
	m.StepsLeft = b - 1
	Fn2575(m, d, pi)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	goto c
gB:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	pt = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if pt == 181 {
		goto gI
	}
gJ:
	bW = bW + 1
	bX = bX + 4
	goto gA
gI:
	pu = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if pu == 2 {
		g9 = bY
		goto gC
	}
	goto gJ
gD:
	pw = *(*int32)(unsafe.Add(a, uint32(ha)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	bZ = px
	goto gE
gK:
	if hf != 0 {
		c = I
		goto d
	}
	pH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(pH)
	pI = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.StepsLeft = b - 1
	hg = Fn12771(m, l0, ax, l1, pI)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = hg
	if hg != 0 {
		goto b
	}
	c = I
	goto d
aW:
	goto gK
gL:
	hf = b2
	goto aW
gx:
	hf = 0
	goto aW
gy:
	pG = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if pG == 2 {
		goto gL
	}
	goto gz
gr:
	pR = *(*int32)(unsafe.Add(a, uint32(hi)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	hj = pS
	goto gs
gv:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
gi:
	m.StepsLeft = b - 1
	p0 = Fn12738(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	c = p0
	goto d
gM:
	if base.B2i32(uint32(ay) < uint32(hn)) == 0 {
		goto gN
	}
gO:
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(p5)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
o:
	goto gM
gk:
	hp = base.B2i32(uint32(ho) <= 15)
	goto gl
gm:
	hr = base.B2i32(uint32(hq) <= 10)
	goto gn
gp:
	ht = base.B2i32(uint32(hs) <= 22)
	goto gq
gN:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 20)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto gO
gg:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto gh
gb:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	qk = Fn2344(m, qj)
	a = m.M
	b = m.StepsLeft
	goto ge
f7:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	goto f8
f9:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
gP:
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hV = 0
	if cl|base.B2i32(qx == hV) == hV {
		goto gQ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	qz = *(*int32)(unsafe.Add(a, uint32(hW)))
	cm = qz + hX<<2 - 4
	hY = hX + 1
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = 0
	h0 = hY - 1
	if h0 == hZ {
		co = hZ
		goto aX
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	h1 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if base.B2i32(145 == h2)&base.B2i32(h1 == 2) != 0 {
		co = cn
		goto aX
	}
	h3 = 0
	m.StepsLeft = b - 1
	qA = Fn12746(m, h2, h1, 32)
	a = m.M
	b = m.StepsLeft
	if qA == h3 {
		cm = cm - 4
		hY = h0
		goto gR
	}
	co = h3
aX:
	if co != 0 {
		goto gS
	}
gT:
	m.StepsLeft = b - 1
	h4 = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if h4 == 0 {
		goto gU
	}
	h5 = 1
	if cl != 0 {
		c = h5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h4
	c = h5
	goto d
aY:
	goto gP
gV:
	cl = ck
	goto aY
f3:
	cl = 0
	goto aY
f4:
	qw = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if qw == 2 {
		goto gV
	}
	goto f5
gQ:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto c
gS:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	goto gT
gU:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
i:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(ii)))
	cz = qU + ij<<2 - 4
	ik = ij + 1
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = 0
	im = ik - 1
	if im == il {
		cB = il
		goto aZ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	in = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	io = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if base.B2i32(145 == io)&base.B2i32(in == 2) != 0 {
		cB = cA
		goto aZ
	}
	ip = 0
	m.StepsLeft = b - 1
	qV = Fn12746(m, io, in, 32)
	a = m.M
	b = m.StepsLeft
	if qV == ip {
		cz = cz - 4
		ik = im
		goto gW
	}
	cB = ip
aZ:
	if cB != 0 {
		goto gX
	}
gY:
	m.StepsLeft = b - 1
	qX = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if qX != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+8))
	if h9 == 0 {
		goto J
	}
	qF = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(qF+h9<<2-4)))
	L = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	ib = L - 142
	if int32(1)<<(uint(ib)%32)&61451 != 0 {
		goto gZ
	}
	ic = 0
g0:
	if base.B2i32(ic|(base.B2i32(L == 44)|base.B2i32(L == 113)) == 0)&base.B2i32(L != 53) != 0 {
		goto J
	}
	if 113 == L {
		goto g1
	}
g2:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aS
g3:
	id = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+8))
	if ie != 0 {
		goto g4
	}
	ct = 0
g5:
	qJ = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if qJ == 113 {
		goto g6
	}
g7:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
g8:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qM = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	qN = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = cu
	az = qM
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != 0 {
		goto g9
	}
ha:
	goto i
J:
	goto g3
gZ:
	ic = base.B2i32(uint32(ib) <= 15)
	goto g0
g1:
	qG = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if qG == 2 {
		goto J
	}
	goto g2
g4:
	qH = *(*int32)(unsafe.Add(a, uint32(id)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH+ie<<2-4)))
	ct = qI
	goto g5
g6:
	qK = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	if qK == 2 {
		goto g8
	}
	goto g7
g9:
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = az - 1
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(qN+cx<<2)))
	qO = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	if qO != 113 {
		cv = cw
		az = cx
		goto a0
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	if qP != 2 {
		cv = cw
		az = cx
		goto a0
	}
	goto ha
fZ:
	qQ = *(*int32)(unsafe.Add(a, uint32(cs<<5+13198640+cr<<2)))
	ih = qQ & 2
	goto f0
hb:
	qT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qT == 2 {
		goto I
	}
	goto i
f1:
	if cy == 51 {
		goto hb
	}
	if cy != 9 {
		goto i
	}
	qR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qR == 2 {
		goto I
	}
	goto i
gX:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	goto gY
fX:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
fW:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+8))
	if iG == 0 {
		goto K
	}
	rd = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(rd+iG<<2-4)))
	N = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	iI = N - 142
	if int32(1)<<(uint(iI)%32)&61451 != 0 {
		goto hc
	}
	iJ = 0
hd:
	if base.B2i32(iJ|(base.B2i32(N == 44)|base.B2i32(N == 113)) == 0)&base.B2i32(N != 53) != 0 {
		goto K
	}
	if 157 == N {
		goto he
	}
hf:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aQ
K:
	goto fV
hc:
	iJ = base.B2i32(uint32(iI) <= 15)
	goto hd
he:
	re = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	if re == 2 {
		goto K
	}
	goto hf
fN:
	iS = 0
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+8))
	if iU == 0 {
		goto L
	}
	rk = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(rk+iU<<2-4)))
	O = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	iW = O - 142
	if int32(1)<<(uint(iW)%32)&61451 != 0 {
		goto hh
	}
	iX = 0
hi:
	if base.B2i32(iX|(base.B2i32(O == 44)|base.B2i32(O == 113)) == 0)&base.B2i32(O != 53) != 0 {
		goto L
	}
	if iS == O {
		goto hj
	}
hk:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto hg
L:
	goto fO
hh:
	iX = base.B2i32(uint32(iW) <= 15)
	goto hi
hj:
	rl = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	if rl == iS {
		goto L
	}
	goto hk
fP:
	rm = *(*int32)(unsafe.Add(a, uint32(iY)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm+iZ<<2-4)))
	cI = rn
	goto fQ
fR:
	rp = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if rp == 2 {
		goto fT
	}
	goto fS
fJ:
	i8 = 0
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+8))
	if ja == 0 {
		goto M
	}
	rv = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(rv+ja<<2-4)))
	P = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	jc = P - 142
	if int32(1)<<(uint(jc)%32)&61451 != 0 {
		goto hm
	}
	jd = 0
hn:
	if base.B2i32(jd|(base.B2i32(P == 44)|base.B2i32(P == 113)) == 0)&base.B2i32(P != 53) != 0 {
		goto M
	}
	if i8 == P {
		goto ho
	}
hp:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto hl
hq:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+8))
	rx = *(*int32)(unsafe.Add(a, uint32(je)))
	cM = rx + jf<<2 - 4
	jg = jf + 1
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = 0
	ji = jg - 1
	if ji == jh {
		cO = jh
		goto a1
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	jj = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if jj&-2 == 142 {
		goto hs
	}
ht:
	jk = 0
	m.StepsLeft = b - 1
	rz = Fn12746(m, jj, 2, 8)
	a = m.M
	b = m.StepsLeft
	if rz == jk {
		cM = cM - 4
		jg = ji
		goto hr
	}
	cO = jk
a1:
	if cO == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 41)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	goto H
M:
	goto hq
hm:
	jd = base.B2i32(uint32(jc) <= 15)
	goto hn
ho:
	rw = *(*int32)(unsafe.Add(a, uint32(jb)+12))
	if rw == i8 {
		goto M
	}
	goto hp
hs:
	ry = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if ry == 2 {
		cO = cN
		goto a1
	}
	goto ht
fK:
	rB = *(*int32)(unsafe.Add(a, uint32(jl)))
	rC = *(*int32)(unsafe.Add(a, uint32(rB+jm<<2-4)))
	cP = rC
	goto fL
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+8))
	if jx == 0 {
		goto N
	}
	rM = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(rM+jx<<2-4)))
	Q = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	jz = Q - 142
	if int32(1)<<(uint(jz)%32)&61451 != 0 {
		goto hu
	}
	jA = 0
hv:
	if base.B2i32(jA|(base.B2i32(Q == 44)|base.B2i32(Q == 113)) == 0)&base.B2i32(Q != 53) != 0 {
		goto N
	}
	if 142 == Q {
		goto hw
	}
hx:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aM
hy:
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(jB)))
	cT = rO + jC<<2 - 4
	jD = jC + 1
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = 0
	jF = jD - 1
	if jF == jE {
		cV = jE
		goto a2
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	jG = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if base.B2i32(143 == jH)&base.B2i32(jG == 2) != 0 {
		cV = cU
		goto a2
	}
	jI = 0
	m.StepsLeft = b - 1
	rP = Fn12746(m, jH, jG, 8)
	a = m.M
	b = m.StepsLeft
	if rP == jI {
		cT = cT - 4
		jD = jF
		goto hz
	}
	cV = jI
a2:
	if cV == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 40)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	goto G
N:
	goto hy
hu:
	jA = base.B2i32(uint32(jz) <= 15)
	goto hv
hw:
	rN = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	if rN == 2 {
		goto N
	}
	goto hx
fG:
	rR = *(*int32)(unsafe.Add(a, uint32(jJ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR+jK<<2-4)))
	cW = rS
	goto fH
F:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	r3 = *(*int32)(unsafe.Add(a, uint32(jM)))
	cY = r3 + jN<<2 - 4
	jO = jN + 1
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = 0
	jQ = jO - 1
	if jQ == jP {
		aA = jP
		goto a3
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	jR = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if base.B2i32(164 == jS)&base.B2i32(jR == 2) != 0 {
		aA = cZ
		goto a3
	}
	jT = 0
	m.StepsLeft = b - 1
	r4 = Fn12746(m, jS, jR, 8)
	a = m.M
	b = m.StepsLeft
	if r4 == jT {
		cY = cY - 4
		jO = jQ
		goto hA
	}
	aA = jT
a3:
	if aA != 0 {
		goto hB
	}
	m.StepsLeft = b - 1
	jX = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jX
	if jX != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	sa = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if sa == 0 {
		goto hC
	}
	sc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sc)
	goto c
hB:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 36)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r6 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	r7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	jU = c0
	c1 = r6
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c1 == 0 {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(jU)+8)) = c1 - 1
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7+jW<<2)))
	if r8 != aA {
		jU = jV
		c1 = jW
		goto hD
	}
hE:
	c = 1
	goto d
hC:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bO:
	m.StepsLeft = b - 1
	si = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	if si != 0 {
		jZ = 1
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bR
fD:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto fE
fB:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ft:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	goto fu
D:
	m.StepsLeft = b - 1
	sR = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if sR == 0 {
		goto hF
	}
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	sU = Fn2344(m, sT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12742(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	sW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sW)
	goto c
hG:
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	sN = *(*int32)(unsafe.Add(a, uint32(kv)))
	db = sN + kw<<2 - 4
	kx = kw + 1
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = 0
	kz = kx - 1
	if kz == ky {
		dd = ky
		goto a4
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	kA = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if kA&-2 == 142 {
		goto hI
	}
hJ:
	kB = 0
	m.StepsLeft = b - 1
	sP = Fn12746(m, kA, 2, 8)
	a = m.M
	b = m.StepsLeft
	if sP == kB {
		db = db - 4
		kx = kz
		goto hH
	}
	dd = kB
a4:
	if dd == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 39)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	goto D
E:
	goto hG
fx:
	ku = base.B2i32(uint32(kt) <= 15)
	goto fy
fz:
	sM = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	if sM == kp {
		goto E
	}
	goto fA
hI:
	sO = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if sO == 2 {
		dd = dc
		goto a4
	}
	goto hJ
hF:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
fr:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
C:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	s5 = *(*int32)(unsafe.Add(a, uint32(kC)))
	df = s5 + kD<<2 - 4
	kE = kD + 1
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = 0
	kG = kE - 1
	if kG == kF {
		aB = kF
		goto a5
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	kH = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if base.B2i32(164 == kI)&base.B2i32(kH == 2) != 0 {
		aB = dg
		goto a5
	}
	kJ = 0
	m.StepsLeft = b - 1
	s6 = Fn12746(m, kI, kH, 8)
	a = m.M
	b = m.StepsLeft
	if s6 == kJ {
		df = df - 4
		kE = kG
		goto hK
	}
	aB = kJ
a5:
	if aB != 0 {
		goto hL
	}
hM:
	m.StepsLeft = b - 1
	kN = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = kN
	if kN != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kO = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	if kO == 0 {
		goto hN
	}
	td = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	te = Fn2344(m, td)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12742(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kP = Fn12534(m, kO, 8662809, 4)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	if kP != 0 {
		goto hO
	}
	tk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tk)
	goto c
hL:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 36)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s8 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	kK = dh
	di = s8
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di == 0 {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(kK)+8)) = di - 1
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+8))
	ta = *(*int32)(unsafe.Add(a, uint32(s9+kM<<2)))
	if ta != aB {
		kK = kL
		di = kM
		goto hP
	}
hQ:
	goto hM
hN:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
hO:
	dj = *(*int32)(unsafe.Add(a, uint32(kP)+60))
	if dj == 0 {
		goto a6
	}
	th = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if th != 6 {
		goto a6
	}
	ti = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = ti
	dl = 8584583
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	kQ = 0
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if base.B2i32(dm == kQ)|base.B2i32(dm != kR) == kQ {
		goto hS
	}
	if dm == kR {
		goto c
	}
a6:
	tj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tj)
	goto c
hS:
	kS = 1
	dk = dk + kS
	dl = dl + kS
	goto hR
ac:
	ts = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ts == 0 {
		goto hT
	}
hU:
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(tt)+8)) = 0
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(tu)+144)) = 3
	kU = 1
	goto ct
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto ac
hT:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto hU
cr:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
cp:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
cm:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 26)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12784(m, l0, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if tO != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	le = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = le
	if le != 0 {
		goto b
	}
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ck:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
t:
	if S != 0 {
		goto hV
	}
hW:
	m.StepsLeft = b - 1
	lB = Fn12717(m, l0)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lB
	if lB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	lC = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	if lC == 0 {
		goto hX
	}
	m.StepsLeft = b - 1
	Fn12718(m, l0, lC)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	goto c
hY:
	S = aC
	goto t
ci:
	tX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if tX == 2 {
		goto hY
	}
	goto cj
hV:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 27)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12784(m, l0, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t0 != 0 {
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(ll)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	dw = 0
	ln = dv + 1
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = ln - 1
	if lo == 0 {
		goto h0
	}
	lp = 4
	dx = dw - lp
	t1 = *(*int32)(unsafe.Add(a, uint32(dw+(lm+dv<<2)-lp)))
	if t1 != S {
		dw = dx
		ln = lo
		goto hZ
	}
	lq = -4 - dx
	if lq != 0 {
		goto h1
	}
h2:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(ls)+8))
	*(*int32)(unsafe.Add(a, uint32(ls)+8)) = t2 - 1
h0:
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	dz = 0
	lv = dy + 1
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = lv - 1
	if lw == 0 {
		goto h4
	}
	lx = 4
	dA = dz - lx
	t3 = *(*int32)(unsafe.Add(a, uint32(dz+(lu+dy<<2)-lx)))
	if t3 != S {
		dz = dA
		lv = lw
		goto h3
	}
	ly = -4 - dA
	if ly != 0 {
		goto h5
	}
h6:
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t4 = *(*int32)(unsafe.Add(a, uint32(lA)+8))
	*(*int32)(unsafe.Add(a, uint32(lA)+8)) = t4 - 1
h4:
	goto hW
h1:
	lr = lm + dv<<2 + dx
	base.MemoryCopy(m, lr, lr+4, lq)
	goto h2
h5:
	lz = lu + dy<<2 + dA
	base.MemoryCopy(m, lz, lz+4, ly)
	goto h6
hX:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ce:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	lL = 0
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	if lN == 0 {
		goto O
	}
	ub = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(ub+lN<<2-4)))
	T = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	lP = T - 142
	if int32(1)<<(uint(lP)%32)&61451 != 0 {
		goto h8
	}
	lQ = 0
h9:
	if base.B2i32(lQ|(base.B2i32(T == 44)|base.B2i32(T == 113)) == 0)&base.B2i32(T != 53) != 0 {
		goto O
	}
	if lL == T {
		goto ia
	}
ib:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto h7
ic:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ud = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	ue = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = dE
	aD = ud
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != 0 {
		goto id
	}
ie:
	goto cf
O:
	goto ic
h8:
	lQ = base.B2i32(uint32(lP) <= 15)
	goto h9
ia:
	uc = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	if uc == lL {
		goto O
	}
	goto ib
id:
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = aD - 1
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(ue+dH<<2)))
	uf = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	if uf != 33 {
		dF = dG
		aD = dH
		goto a7
	}
	ug = *(*int32)(unsafe.Add(a, uint32(lR)+12))
	if ug != 2 {
		dF = dG
		aD = dH
		goto a7
	}
	goto ie
cg:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ca:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
h:
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+8))
	uO = *(*int32)(unsafe.Add(a, uint32(ml)))
	dU = uO + mm<<2 - 4
	mn = mm + 1
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = 0
	mp = mn - 1
	if mp == mo {
		dW = mo
		goto a8
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	mq = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if base.B2i32(145 == mr)&base.B2i32(mq == 2) != 0 {
		dW = dV
		goto a8
	}
	ms = 0
	m.StepsLeft = b - 1
	uP = Fn12746(m, mr, mq, 32)
	a = m.M
	b = m.StepsLeft
	if uP == ms {
		dU = dU - 4
		mn = mp
		goto ig
	}
	dW = ms
a8:
	if dW != 0 {
		goto ih
	}
ii:
	m.StepsLeft = b - 1
	uR = Fn12723(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	if uR != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ij:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uK = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	uL = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = dQ
	aF = uK
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != 0 {
		goto ik
	}
il:
	goto h
P:
	goto ij
W:
	if base.B2i32(197 < uint32(U))|base.B2i32(7 < uint32(aE)) == 0 {
		goto im
	}
	mj = 0
in:
	if base.B2i32(mj != 0) == 0 {
		goto Q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dP != 145 {
		goto io
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uJ != 2 {
		goto h
	}
Q:
	dL = dL - 4
	dM = dM - 1
	goto b2
p:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	goto P
b3:
	if base.B2i32(U != 44)|base.B2i32(aE != 2) != 0 {
		goto W
	}
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if l6 == 0 {
		goto R
	}
	ut = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(ut+l6<<2-4)))
	V = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	l8 = V - 142
	if int32(1)<<(uint(l8)%32)&61451 != 0 {
		goto iq
	}
	l9 = 0
ir:
	if base.B2i32(l9|(base.B2i32(V == 44)|base.B2i32(V == 113)) == 0)&base.B2i32(V != 53) != 0 {
		goto R
	}
	if 44 == V {
		goto is
	}
it:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ip
iu:
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+8))
	if mb != 0 {
		goto iv
	}
	dN = 0
iw:
	ux = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if ux != 44 {
		goto p
	}
	uy = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	if uy != 2 {
		goto p
	}
	goto P
R:
	goto iu
iq:
	l9 = base.B2i32(uint32(l8) <= 15)
	goto ir
is:
	uu = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if uu == 2 {
		goto R
	}
	goto it
iv:
	uv = *(*int32)(unsafe.Add(a, uint32(ma)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv+mb<<2-4)))
	dN = uw
	goto iw
ix:
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	if mi != 0 {
		goto iy
	}
	dO = 0
iz:
	uD = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	if uD != 53 {
		goto p
	}
	uE = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	if uE == 2 {
		goto P
	}
	goto p
s:
	goto ix
b5:
	mg = base.B2i32(uint32(mf) <= 15)
	goto b6
b7:
	uA = *(*int32)(unsafe.Add(a, uint32(me)+12))
	if uA == 2 {
		goto s
	}
	goto b8
iy:
	uB = *(*int32)(unsafe.Add(a, uint32(mh)))
	uC = *(*int32)(unsafe.Add(a, uint32(uB+mi<<2-4)))
	dO = uC
	goto iz
im:
	uG = *(*int32)(unsafe.Add(a, uint32(U<<5+13198640+aE<<2)))
	mj = uG & 2
	goto in
io:
	if dP != 51 {
		goto iA
	}
	uI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uI != 2 {
		goto h
	}
	goto Q
iA:
	if dP != 9 {
		goto h
	}
	uH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uH != 2 {
		goto h
	}
	goto Q
ik:
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = aF - 1
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(uL+dT<<2)))
	uM = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	if uM != U {
		dR = dS
		aF = dT
		goto a9
	}
	uN = *(*int32)(unsafe.Add(a, uint32(mk)+12))
	if uN != 2 {
		dR = dS
		aF = dT
		goto a9
	}
	goto il
ih:
	m.StepsLeft = b - 1
	Fn12783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto ii
iB:
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+8))
	if mJ != 0 {
		goto iC
	}
	d0 = q
iD:
	mK = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	u2 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if mK == u2 {
		goto iE
	}
iF:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	mL = u5
iG:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u6 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	u7 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = d1
	aG = u6
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != 0 {
		goto iH
	}
iI:
	c = 1
	goto d
r:
	goto iB
bX:
	mH = base.B2i32(uint32(mG) <= 15)
	goto bY
bZ:
	uZ = *(*int32)(unsafe.Add(a, uint32(mF)+12))
	if uZ == mC {
		goto r
	}
	goto b0
iC:
	u0 = *(*int32)(unsafe.Add(a, uint32(mI)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0+mJ<<2-4)))
	d0 = u1
	goto iD
iE:
	u3 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	if u3 == 2 {
		mL = mK
		goto iG
	}
	goto iF
iH:
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = aG - 1
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(u7+d4<<2)))
	u8 = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	if u8 != mL {
		d2 = d3
		aG = d4
		goto ba
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(mM)+12))
	if u9 != 2 {
		d2 = d3
		aG = d4
		goto ba
	}
	goto iI
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bU
}
func Fn13790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn13573(m, c)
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
	pU = Fn13564(m, pS, pT)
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
	pY = Fn13564(m, pW*pX, 4)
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
	bB = Fn4996(m, p0*p1<<2)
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
	e = Fn4996(m, 8340)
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
	Fn13569(m, 5, 8967316, o+hi)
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
	Fn13569(m, 5, 8985725, o+16)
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
	Fn13573(m, c)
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
	dV = Fn13567(m, nL, dU)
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
	nY = Fn13564(m, j, 32)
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
	g = Fn4996(m, j<<5)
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
	Fn13606(m, a5, l0, bW, bW, bW, bW, nO, nP)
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
	a5 = Fn13571(m, nr, ns)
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
	f = Fn4997(m, 20, 1)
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
	am = Fn4996(m, 128)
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
	nL = Fn4996(m, 6)
	b = m.M
	a = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn4996(m, 2044)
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
	ia = Fn4997(m, 4, nw)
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
	nA = Fn4997(m, 1, nz)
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
	ie = Fn4996(m, 4096)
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
	Fn4936(m, g)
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
	Fn13794(m, l0)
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
	Fn13573(m, i)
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
	Fn13568(m, 8967893, o)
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
	Fn4936(m, bB)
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
	Fn4936(m, e)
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
	a0 = Fn13571(m, q5, q6)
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
	Fn13794(m, l0)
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
	Fn13573(m, i)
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
	Fn4936(m, ne)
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
	Fn4936(m, nf)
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
	Fn4936(m, v)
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
	Fn4936(m, h6)
	b = m.M
	a = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	goto h
a0:
	m.StepsLeft = a - 1
	Fn4936(m, ni)
	b = m.M
	a = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	goto a1
gN:
	m.StepsLeft = a - 1
	Fn4936(m, nj)
	b = m.M
	a = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	goto gO
gP:
	m.StepsLeft = a - 1
	Fn4936(m, nk)
	b = m.M
	a = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto ar
	goto ar
}
func Fn17654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn17852(m, l0, l1, l2, 2147483648)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
