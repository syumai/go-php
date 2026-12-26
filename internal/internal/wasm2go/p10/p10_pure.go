//go:build !arm64 && !amd64

package p10

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p4"
	"unsafe"
)

func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ki, e, g, kj, kk, et, eu, ax, kl, km, kn, ko, kp, cb, cc int32
	var af, kq, kr, cd, ay, ev, h, ew, ks, ex, ce, ag, ey, ez, kt, ku int32
	var eA, cf, eB, cg, eC, eD, J, ah, kv, ch, r, eE, kw, kx, ci, cj int32
	var eF, ck, aZ, eG, eH, eI, ky, K, az, cl, eJ, kz, eK, eL, kA, kB int32
	var p, kC, kD, eM, kE, kF, eN, eO, cm, eP, cn, eQ, eR, co, kG, cp int32
	var E, eS, kH, kI, eT, cq, eU, cr, eV, cs, eW, kJ, aA, kK, kL, ai int32
	var kM, kN, ct, kO, kP, kQ, cu, cv, eX, cw, a0, eY, eZ, e0, kR, L int32
	var aB, cx, e1, kS, e2, e3, kT, kU, N, kV, e4, e5, kW, a1, e6, cy int32
	var kX, e7, e8, kY, kZ, k0, e9, cz, cA, a2, cB, k1, cC, v, fa, fb int32
	var k2, k3, k4, a3, F, fc, k5, k6, k7, fd, O, a4, cD, fe, k8, ff int32
	var k9, aj, la, lb, lc, fg, ld, fh, le, fi, fj, a5, lf, lg, a6, lh int32
	var a7, P, li, lj, fk, lk, ll, aC, lm, fl, fm, ln, lo, a8, a9, lp int32
	var fn, lq, fo, fp, f, lr, fq, ls, fr, aD, fs, ft, lt, lu, lv, fu int32
	var lw, lx, ly, lz, fv, lA, fw, fx, fy, ba, fz, aE, fA, fB, lB, G int32
	var lC, fC, fD, fE, bb, fF, lD, lE, lF, lG, lH, i, lI, lJ, fG, lK int32
	var bc, lL, fH, lM, lN, cE, cF, lO, fI, cG, fJ, bd, be, lP, fK, lQ int32
	var lR, fL, cH, fM, cI, fN, lS, lT, fO, lU, fP, aF, fQ, fR, lV, lW int32
	var lX, fS, lY, lZ, l4, l5, l6, fT, l7, bf, l8, l9, fU, fV, fW, ma int32
	var mb, cJ, cK, mc, fX, cL, fY, bg, bh, md, fZ, me, mf, f0, cM, f1 int32
	var cN, cO, bi, mg, mh, mi, f2, mj, f3, aG, f4, f5, mk, ml, mm, f6 int32
	var mn, mo, mp, f7, mq, mr, f8, ms, mt, mu, mv, mw, f9, mx, my, mz int32
	var mA, ga, Q, cP, H, mB, gb, cQ, cR, cS, gc, gd, ge, cT, gf, cU int32
	var mC, gg, aH, mD, gh, mE, gi, gj, gk, mF, mG, mH, gl, gm, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, gn, mQ, mR, mS, mT, cV, mU, mV, mW, mX int32
	var gp, mY, mZ, m0, bj, gq, m1, gr, m2, R, bk, m3, bl, cW, bm, m4 int32
	var bn, cX, bo, m5, gs, bp, cY, bq, m6, gt, S, T, aI, m7, br, cZ int32
	var m8, gu, gv, gw, gx, c0, gy, c1, ak, al, bs, gz, m9, gA, gB, bt int32
	var na, gC, aJ, k, nb, nc, gD, bu, l, nd, gE, gF, aK, gG, gH, ne int32
	var nf, ng, nh, ni, nj, nk, nl, nm, gI, gJ, nn, no, np, nq, nr, ns int32
	var nt, nu, gK, nv, nw, nx, am, ny, nz, nA, nB, nC, nD, nE, gL, nF int32
	var gM, gN, nG, nH, bv, gO, nI, nJ, c2, c3, nK, gP, c4, gQ, bw, bx int32
	var nL, gR, nM, nN, gS, c5, gT, c6, c7, nO, U, nP, nQ, nR, nS, gU int32
	var nT, nU, nV, gV, nW, nX, nY, gW, nZ, n0, n1, gX, n2, n3, n4, n5 int32
	var n6, n7, n8, n9, oa, c8, ob, gY, gZ, oc, B, od, g0, w, by, g1 int32
	var g2, bz, bA, bB, g3, g4, c9, g5, g6, g7, oe, of, og, oh, oi, g8 int32
	var oj, ok, ol, om, da, on, g9, db, ha, dc, hb, oo, bC, hc, hd, op int32
	var oq, or, os, ot, V, dd, de, ou, bD, he, aL, ov, df, dg, hf, hg int32
	var an, bE, ow, ox, hh, ao, oy, bF, ap, oz, oA, oB, oC, hi, oD, hj int32
	var oE, oF, oG, hk, oH, hl, oI, oJ, oK, hm, oL, dh, oM, hn, oN, aM int32
	var oO, oP, oQ, aN, oR, oS, oT, ho, hp, oU, hq, oV, di, hr, oW, hs int32
	var oX, ht, oY, oZ, aq, o0, hu, o1, o2, o3, o4, bG, dj, o5, hv, o6 int32
	var hw, o7, n, t, o8, o9, hx, pa, pb, pc, pd, hy, pe, pf, x, pg int32
	var aO, ph, pi, aP, hz, hA, pj, hB, pk, ar, pl, hC, pm, pn, po, hD int32
	var pp, pq, pr, ps, pt, pu, hE, pv, pw, px, py, pz, pA, pB, pC, pD int32
	var dk, pE, pF, u, pG, pH, hF, pI, pJ, pK, hG, I, pL, hH, pM, pN int32
	var pO, hI, bH, pP, pQ, pR, hJ, pS, pT, pU, hK, pV, dl, pW, hL, pX int32
	var pY, dm, pZ, p0, hM, p1, p2, dn, p3, p4, hN, p5, do, p6, p7, hO int32
	var p8, p9, qa, hP, qb, dp, W, qc, qd, qe, qf, dq, hQ, dr, hR, qg int32
	var bI, hS, hT, qh, qi, qj, qk, ql, X, ds, dt, qm, bJ, hU, aQ, qn int32
	var du, dv, hV, hW, as, bK, qo, qp, hX, at, qq, bL, au, qr, qs, qt int32
	var qu, hY, qv, hZ, qw, qx, qy, h0, qz, h1, qA, qB, qC, h2, qD, dw int32
	var qE, qF, qG, bM, h3, dx, h4, av, qH, dy, qI, qJ, qK, qL, bN, bO int32
	var dz, dA, h5, h6, h7, h8, Y, dB, qM, h9, qN, qO, aR, qP, qQ, qR int32
	var aS, qS, qT, qU, ia, ib, qV, ic, qW, qX, qY, id, ie, qZ, ig, q0 int32
	var aT, ih, ii, q1, ij, q2, Z, ik, q3, q4, dC, dD, q5, il, dE, im int32
	var bP, bQ, q6, in, q7, q8, io, dF, ip, dG, iq, q9, dH, dI, ra, rb int32
	var j, rc, ir, rd, is, it, re, y, q, rf, rg, iu, rh, ri, rj, bR int32
	var iv, iw, rk, rl, rm, ix, iy, rn, ro, rp, dJ, rq, rr, rs, iz, aU int32
	var iA, rt, ru, rv, rw, rx, dK, iB, ry, iC, iD, rz, rA, rB, rC, rD int32
	var bS, z, dL, iE, dM, iF, rE, bT, iG, iH, rF, rG, rH, dN, rI, rJ int32
	var bU, iI, dO, dP, iJ, iK, iL, dQ, iM, iN, dR, dS, iO, iP, iQ, dT int32
	var iR, iS, dU, dV, iT, iU, iV, dW, iW, iX, rK, rL, rM, iY, rN, dX int32
	var rO, dY, rP, rQ, bV, bW, rR, dZ, rS, iZ, rT, aa, i0, rU, rV, d0 int32
	var d1, rW, i1, d2, i2, bX, bY, rX, i3, rY, rZ, i4, d3, i5, d4, ab int32
	var r0, r1, i6, r2, r3, r4, i7, r5, d5, i8, r6, r7, r8, r9, sa, sb int32
	var sc, i9, sd, ja, se, sf, sg, sh, si, sj, sk, sl, sm, sn, jb, so int32
	var jc, sp, sq, sr, ss, st, su, aV, sv, sw, jd, sx, je, A, sy, aw int32
	var d6, jf, sz, sA, jg, jh, sB, aW, sC, sD, sE, ji, jj, sF, bZ, sG int32
	var sH, jk, jl, sI, sJ, b0, d7, sK, jm, sL, jn, jo, d8, aX, sM, sN int32
	var sO, sP, sQ, jp, sR, sS, b1, sT, d9, jq, sU, ea, jr, o, C, sV int32
	var js, sW, jt, sX, sY, sZ, s0, s1, s2, s3, b2, s4, s5, b3, s6, ju int32
	var jv, jw, s7, s8, s9, ta, tb, tc, td, te, b4, tf, tg, b5, th, jx int32
	var jy, jz, ti, tj, tk, tl, tm, tn, to, jA, tp, tq, tr, ts, tt, jB int32
	var tu, tv, tw, jC, tx, ty, tz, jD, jE, tA, jF, tB, tC, tD, jG, jH int32
	var tE, s, tF, tG, b6, eb, ec, ed, jI, jJ, ee, jK, jL, tH, jM, jN int32
	var jO, jP, jQ, ef, b7, eg, eh, jR, jS, ei, jT, jU, jV, jW, jX, jY int32
	var tI, jZ, j0, tJ, tK, b8, tL, tM, ej, tN, j1, tO, tP, tQ, tR, j2 int32
	var j3, ek, b9, el, em, j4, j5, en, j6, j7, j8, j9, ka, kb, tS, eo int32
	var ac, D, kc, aY, ad, kd, ae, ca, tT, ke, kf, ep, eq, er, es, tU int32
	var kg, c, kh int32
	var tV int64
	var tW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lM, ma, mq, mt, mF, mI, mK, mS, mY, ni, nr, nw, nz, nI, n4, n9
	_, _, _, _, _, _, _, _, _, _ = pa, pn, pt, py, q3, rU, r8, si, sR, tx
	d = 0
	ki = m.G0
	e = ki - 336
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(g) {
		c = d
		goto a
	}
	if l3 != 0 {
		goto a4
	}
a5:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch af - 78 {
	case 0:
		goto a6
	case 1:
		goto R
	case 2, 3:
		c = d
		goto a
	case 4:
		goto S
	case 5:
		goto a7
	default:
	}
	switch af - 97 {
	case 0:
		goto a8
	case 1:
		goto a9
	case 2, 4, 5, 6, 7:
		c = d
		goto a
	case 3:
		goto ba
	case 8:
		goto bb
	default:
	}
	switch af - 67 {
	case 0:
		goto R
	case 1:
		c = d
		goto a
	case 2:
		goto bc
	default:
	}
	switch af - 114 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	if af != 125 {
		c = d
		goto a
	}
	fb = 0
	m.StepsLeft = b - 1
	Fn10345(m, fb, 2, 8610099, fb)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto b
	}
	c = d
a:
	m.G0 = e + 336
	m.StepsLeft = b
	return c
T:
	kg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kg
	c = kg
	goto a
d:
	c = 1
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = es
	m.StepsLeft = b - 1
	tW = Fn288(m, g+2, 0)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = tW
	goto d
E:
	es = er + 1
	goto D
u:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if uint32(ca) <= 44 {
		goto bf
	}
	if ca == 45 {
		goto F
	}
	if 10 <= uint32((ca-48)&255) {
		c = d
		goto a
	}
	ke = ae + 1
bg:
	kf = ke
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = kf + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if uint32(eq) < 48 {
		c = d
		goto a
	}
	if uint32(eq) < 58 {
		kf = ep
		goto bh
	}
	if eq != 59 {
		c = d
		goto a
	}
	er = ep
	goto E
U:
	aY = kc + 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if 59 < uint32(ad) {
		goto bj
	}
	if uint32(ad) < 48 {
		c = d
		goto a
	}
	kd = aY + 1
	if uint32(ad) < 58 {
		aY = kd
		goto bi
	}
	if ad != 59 {
		c = d
		goto a
	}
	er = kd - 1
	goto E
G:
	ac = eo + 1
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(D) <= 58 {
		goto bl
	}
	if uint32(D) <= 69 {
		goto bm
	}
	if D == 101 {
		ae = ac
		goto u
	}
	c = d
	goto a
V:
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+1)))
	if tN != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ej + 2
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if j1 != 73 {
		goto bn
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if tQ != 78 {
		goto k
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if tR != 70 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto d
W:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	if tL != 78 {
		c = d
		goto a
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+2)))
	if tM != 70 {
		c = d
		goto a
	}
	ej = b8 + 2
	goto V
X:
	eb = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb+b6+1))))
	if uint32(ec) < 48 {
		c = d
		goto a
	}
	ed = eb + 1
	if uint32(ec) < 58 {
		eb = ed
		goto bo
	}
	if ec != 59 {
		c = d
		goto a
	}
	jI = 1
	jJ = ed + b6
	ee = jJ + jI
	jK = -4
	if O == 43 {
		goto bp
	}
	jL = -3
bq:
	tH = base.B2i32(O == 45)
	if O == 45 {
		goto br
	}
	jM = jL
bs:
	jN = ed + (b6 - g + jM)
	if jN+1 < 10 {
		goto Y
	}
	if jN-9 != 0 {
		es = ee
		goto D
	}
	jO = jJ - 10
	jP = 9387664
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jO))))
	if jQ == 0 {
		goto bt
	}
	ef = jO + 1
	b7 = jP
	eg = 9
	eh = jQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = 0
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if base.B2i32(eg == jR)|(base.B2i32(eh != jS)|base.B2i32(jS == jR)) != 0 {
		jV = b7
		jW = eh
		goto bv
	}
	ei = 1
	jT = b7 + ei
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if jU != 0 {
		ef = ef + ei
		b7 = jT
		eg = eg - ei
		eh = jU
		goto bu
	}
	jV = jT
	jW = 0
bv:
	jX = jV
	jY = jW
bw:
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(jX))))
	jZ = jY - tI
	if jZ < 0 {
		goto Y
	}
	j0 = 0
	if tH&base.B2i32(jZ == j0) == j0 {
		es = ee
		goto D
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ee
	m.StepsLeft = b - 1
	tJ = Fn1898(m, fd)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = tJ
	c = jI
	goto a
Z:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32((tG-58)&255) < 246 {
		c = d
		goto a
	}
	b6 = g + 3
	goto X
e:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto b
	}
	c = s
	goto a
bx:
	aT = 0
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+16))
	q1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if ii != q1 {
		goto by
	}
	dH = ih
	dI = aT
bz:
	ra = *(*int32)(unsafe.Add(a, uint32(dH)+20))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+56))
	m.StepsLeft = b - 1
	j = m.T0[rb].(func(*base.Module, int32) int32)(m, dH)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto b
	}
	ir = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if 33554432-ir <= I {
		c = aT
		goto a
	}
	rd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	is = int32(uint32(rd&4) >> 2)
	it = 0
	re = m.G0
	y = re - 48
	m.G0 = y
	q = ir + I
	if q == it {
		bS = it
		goto H
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if rf&8 != 0 {
		goto bA
	}
	if is != 0 {
		goto bB
	}
	rr = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(q) <= uint32(rr) {
		goto v
	}
	rs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 9 <= uint32(q) {
		goto bC
	}
	aU = 8
bD:
	iA = aU << 5
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if rt&128 != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	rw = Fn4990(m, iA)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto b
	}
	dK = rw
bF:
	if dK == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aU
	iB = dK + aU<<3
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = iB
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0 - aU<<1
	ry = *(*int32)(unsafe.Add(a, uint32(j)+20))
	iC = ry * 24
	if iC != 0 {
		goto bG
	}
bH:
	iD = rs<<2 + iz
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if rz&128 != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn4930(m, iD)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto b
	}
bJ:
	m.StepsLeft = b - 1
	Fn4519(m, j)
	a = m.M
	b = m.StepsLeft
v:
	bS = 0
H:
	m.G0 = y + 48
	if bS == -1 {
		c = aT
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	dL = *(*int32)(unsafe.Add(a, uint32(l3)))
	iE = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+24))
	iF = 0
	if base.B2i32(dM <= iF)|base.B2i32(iE < dM) == iF {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dL)+20)) = iE + 1
	bT = I
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bT {
		goto bM
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l3)))
	rN = *(*int32)(unsafe.Add(a, uint32(iY)+20))
	*(*int32)(unsafe.Add(a, uint32(iY)+20)) = rN - 1
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dX) {
		goto w
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if rO != 125 {
		goto w
	}
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dX + dY
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if rP == 10 {
		goto bN
	}
	bV = l0
bO:
	if dI == 0 {
		c = dY
		goto a
	}
	m.StepsLeft = b - 1
	bW = Fn1893(m, l3)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	rS = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = iZ
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = rS
	*(*int32)(unsafe.Add(a, uint32(bW))) = dZ
	if iZ&65280 != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = 1
	c = dY
	goto a
m:
	c = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	if o8&32 != 0 {
		goto bR
	}
	if af == 67 {
		goto bS
	}
	if uint32(l2-2) <= uint32(a9) {
		goto bT
	}
	m.StepsLeft = b - 1
	I = Fn1900(m, a8+6, l1)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto b
	}
	hH = 0
	pM = base.I32_div_s(ez-ag-ay-4, int32(2))
	if base.B2i32(hH <= I)&base.B2i32(I <= pM) == hH {
		goto bU
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if pP != 58 {
		goto bV
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	if pS != 123 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH + 2
	if t == 0 {
		goto bX
	}
	dl = h
bY:
	pW = *(*int32)(unsafe.Add(a, uint32(n)+264))
	hL = 0
	if base.B2i32(pW == hL)|dl == hL {
		goto bZ
	}
	m.StepsLeft = b - 1
	p1 = Fn718(m, l0, n)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto b
	}
	if p1 == -1 {
		goto b0
	}
	p5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if p5 != 0 {
		goto b1
	}
	if t != 0 {
		goto b2
	}
b3:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p9&64 != 0 {
		goto aa
	}
	qa = *(*int32)(unsafe.Add(a, uint32(f)))
	hP = qa - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hP
	if hP != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto b
	}
aa:
	if dl == 0 {
		goto bx
	}
	dp = 0
	if 33554431 < uint32(I) {
		c = dp
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn4509(m, I)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto b
	}
	if W == 0 {
		c = dp
		goto a
	}
	m.StepsLeft = b - 1
	qd = Fn4513(m, W, 0, 1)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto b
	}
	if qd == -1 {
		goto b4
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)))
	hQ = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+24))
	hR = 0
	if base.B2i32(dr <= hR)|base.B2i32(hQ < dr) == hR {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+20)) = hQ + 1
	bI = I
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bI {
		goto b7
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	qD = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	*(*int32)(unsafe.Add(a, uint32(h2)+20)) = qD - 1
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dw) {
		goto x
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if qE != 125 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dw + 1
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if qF == 10 {
		goto b8
	}
	bM = l0
b9:
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h3 != 0 {
		goto ca
	}
	Y = 0
cb:
	dB = *(*int32)(unsafe.Add(a, uint32(bM)))
	qM = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = h9
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = qM
	*(*int32)(unsafe.Add(a, uint32(Y))) = dB
	if h9&65280 != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 2
	goto d
ab:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto b
	}
	n = hw
	t = d
	goto f
ac:
	m.StepsLeft = b - 1
	Fn4930(m, B)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto b
	}
	goto m
ce:
	di = v + g + a2
	hr = di + 4
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if oW != 34 {
		goto cf
	}
	hs = di + 5
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if oX != 59 {
		goto cg
	}
	ht = cB + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = di + 6
	if l3 == 0 {
		goto ch
	}
	if 2 <= uint32(v) {
		goto ci
	}
	if v == 0 {
		goto cj
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+4))))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3<<2)+uint32(_consts[2])))
	bG = o4
ad:
	if bG == 0 {
		c = d
		goto a
	}
	dj = bG
ck:
	*(*int32)(unsafe.Add(a, uint32(l0))) = dj
	o5 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if o5&64 != 0 {
		goto cl
	}
	hv = 262
cm:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hv
	goto d
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	db = *(*int32)(unsafe.Add(a, uint32(l3)))
	ha = *(*int32)(unsafe.Add(a, uint32(db)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	hb = 0
	if base.B2i32(dc <= hb)|base.B2i32(ha < dc) == hb {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = ha + 1
	bC = aA
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bC {
		goto cq
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l3)))
	oL = *(*int32)(unsafe.Add(a, uint32(hm)+20))
	*(*int32)(unsafe.Add(a, uint32(hm)+20)) = oL - 1
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dh) {
		c = d
		goto a
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if oM != 125 {
		c = d
		goto a
	}
	hn = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dh + hn
	c = hn
	goto a
cr:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10397548
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(da) {
		c = d
		goto a
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if on != 125 {
		c = d
		goto a
	}
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = da + g9
	c = g9
	goto a
cs:
	m.StepsLeft = b - 1
	ok = Fn4513(m, ai, 0, 1)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto b
	}
	if ok != -1 {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn4930(m, ai)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = d
	goto a
ct:
	m.StepsLeft = b - 1
	B = Fn4990(m, E&-8+24)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto b
	}
	if B == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	g0 = B + 16
	w = co
	by = d
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != by {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = E
	oe = 0
	*(*uint8)(unsafe.Add(a, uint32(E+g0))) = uint8(oe)
	of = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if of != 34 {
		goto cw
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if oh != 59 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	g8 = 0
	m.StepsLeft = b - 1
	Fn10345(m, g8, 8192, 8584052, g8)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto b
	}
	goto d
cy:
	bj = g + r + J
	gq = bj + 4
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if m1 != 34 {
		goto cz
	}
	gr = bj + 5
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	if m2 != 59 {
		goto cA
	}
	R = ah + 4
	bk = 0
	if base.B2i32(R&3 == bk)|base.B2i32(r == bk) == bk {
		goto cB
	}
	S = R
	T = r
	aI = base.B2i32(r != bk)
y:
	if aI == 0 {
		goto ae
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(58 == m7)|base.B2i32(uint32(T) < 4) == 0 {
		goto cC
	}
	gy = S
	c1 = T
cD:
	if c1 == 0 {
		goto ae
	}
	ak = gy
	al = c1
n:
	bs = ak
	gz = al
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if 58 == m9 {
		goto cF
	}
	gA = 1
	gB = gz - gA
	if gB != 0 {
		bs = bs + gA
		gz = gB
		goto cE
	}
ae:
	bt = 0
cG:
	if bt == 0 {
		goto cH
	}
	gC = bt - g
	aJ = gC - J - 4
	m.StepsLeft = b - 1
	k = Fn4978(m, aJ&-8+24)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	if aJ != 0 {
		goto cI
	}
cJ:
	nc = 0
	*(*uint8)(unsafe.Add(a, uint32(k+gC+eD))) = uint8(nc)
	gD = r - bt
	bu = g + gD + J + 3
	m.StepsLeft = b - 1
	l = Fn4978(m, bu&-8+24)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	if bu != 0 {
		goto cK
	}
cL:
	gE = 0
	*(*uint8)(unsafe.Add(a, uint32(l+gD+g+J+19))) = uint8(gE)
	gF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = gE
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK != gF {
		goto cN
	}
cO:
	if base.B2i32(uint32(gF) <= uint32(aK)) == 0 {
		goto o
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l3)))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(nf)+28)))
	if ng == 1 {
		goto cP
	}
	nw = 12711956
	nx = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = nx + 1
	m.StepsLeft = b - 1
	am = Fn3210(m, k)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto b
	}
	nz = 12711956
	nA = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = nA - 1
	if am == 0 {
		goto cQ
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	if nC&16 == 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj + 6
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	if nE&1 == 0 {
		goto af
	}
	gL = *(*int32)(unsafe.Add(a, uint32(am)+176))
	if gL == 0 {
		goto af
	}
	nF = *(*int32)(unsafe.Add(a, _consts[4]))
	gM = *(*int32)(unsafe.Add(a, uint32(nF+gL)))
	if gM != 0 {
		goto cS
	}
cT:
	m.StepsLeft = b - 1
	nG = Fn711(m, am)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto b
	}
	bv = nG
ag:
	gO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gO == 0 {
		goto cU
	}
	c2 = gO
cV:
	c3 = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	nK = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(c3+(nK|c2)<<2)))
	if gP == -1 {
		goto ah
	}
	c4 = gP + c3
	gQ = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if gQ == l {
		c6 = c4
		goto ai
	}
	bw = c4
	bx = gQ
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if base.B2i32(bx == 0)|base.B2i32(nL != c2) != 0 {
		goto aj
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	nM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gR != nM {
		goto aj
	}
	m.StepsLeft = b - 1
	nN = Fn10583(m, bx+16, l+16, gR)
	a = m.M
	b = m.StepsLeft
	if nN == 0 {
		c6 = bw
		goto ai
	}
aj:
	gS = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if gS == -1 {
		goto ah
	}
	c5 = gS + c3
	gT = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if gT != l {
		bw = c5
		bx = gT
		goto cW
	}
	c6 = c5
ai:
	c7 = c6
cX:
	if c7 == 0 {
		goto cY
	}
	U = *(*int32)(unsafe.Add(a, uint32(c7)))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+12)))
	if nP&64 != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = k
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8542778, e+208)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto b
	}
o:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if nR&64 != 0 {
		goto ak
	}
	nS = *(*int32)(unsafe.Add(a, uint32(k)))
	gU = nS - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gU
	if gU != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto b
	}
ak:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if nU&64 != 0 {
		c = d
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l)))
	gV = nV - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gV
	if gV != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto b
	}
	c = d
	goto a
c0:
	a8 = g + ag + ay
	a9 = a8 + 4
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if lp != 34 {
		goto c1
	}
	fn = a8 + 5
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if lq != 58 {
		goto c2
	}
	fo = ew + 4
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if base.B2i32(fp == 0)|base.B2i32(fp == 92) != 0 {
		c = h
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4496(m, fo, ag)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto b
	}
	if f == 0 {
		c = h
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l3)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+28)))
	if ls == 1 {
		goto c3
	}
	lx = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	if lx != 0 {
		goto I
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ly&32 == 0 {
		goto I
	}
	lz = *(*int32)(unsafe.Add(a, _consts[5]))
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(lz) <= uint32(int32(uint32(fv-1)>>2)) {
		goto I
	}
	lA = *(*int32)(unsafe.Add(a, _consts[4]))
	fw = *(*int32)(unsafe.Add(a, uint32(lA+fv)))
	if fw != 0 {
		n = fw
		t = d
		goto f
	}
I:
	fx = 16
	fy = f + fx
	ba = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fz = fy + ba
	aE = fx
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = aE + f
	if uint32(fA) < uint32(fz) {
		goto c5
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if lG&64 == 0 {
		goto c6
	}
c7:
	i = f
al:
	if i == 0 {
		goto c8
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l3)))
	bc = *(*int32)(unsafe.Add(a, uint32(lK)+12))
	if bc == 0 {
		goto p
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	if lL != 0 {
		goto c9
	}
da:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if lS&64 != 0 {
		goto am
	}
	lT = *(*int32)(unsafe.Add(a, uint32(i)))
	fO = lT - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fO
	if fO != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto b
	}
am:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = 0
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != fP {
		goto dc
	}
dd:
	if base.B2i32(uint32(fP) <= uint32(aF)) == 0 {
		goto de
	}
	lY = *(*int32)(unsafe.Add(a, _consts[0]))
	n = lY
	t = 1
	goto f
df:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if lo != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
J:
	lm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = lm
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	if fl&65280 == 0 {
		goto d
	}
	fm = 1
	ln = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ln + fm
	c = fm
	goto a
dg:
	k9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = *(*int32)(unsafe.Add(a, uint32(k9)+16))
	if aj == 0 {
		a7 = d
		goto K
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if la&4 != 0 {
		goto dh
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	le = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	fi = fh + (le|p)<<2
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if fj == -1 {
		goto L
	}
	a5 = fj + fh
	lf = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if p == lf {
		goto dj
	}
dk:
	fi = a5 + 12
	goto di
dl:
	ff = g + 3
	if uint32(a4) < 58 {
		goto dm
	}
	if a4 == 73 {
		b8 = ff
		goto W
	}
	c = d
	goto a
M:
	fe = cD + g
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+1)))
	if 9 < uint32((k8-48)&255) {
		c = d
		goto a
	}
	kc = fe + 1
	goto U
dn:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 47 < uint32(a4) {
		goto dl
	}
	if a4 != 46 {
		c = d
		goto a
	}
	cD = 3
	goto M
bb:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if k7 != 58 {
		c = d
		goto a
	}
	fd = g + 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(O) <= 44 {
		goto do
	}
	if O == 45 {
		goto Z
	}
	if 10 <= uint32((O-48)&255) {
		c = d
		goto a
	}
	b6 = fd
	goto X
ba:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if k4 != 58 {
		c = d
		goto a
	}
	a3 = g + 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(F) <= 47 {
		goto dp
	}
	if uint32(F) <= 73 {
		goto dq
	}
	if F != 78 {
		c = d
		goto a
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if k5 != 65 {
		c = d
		goto a
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if k6 != 78 {
		c = d
		goto a
	}
	ej = g + 4
	goto V
a6:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if k3 != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 2
	goto T
be:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kZ != 58 {
		c = d
		goto a
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((k0-48)&255) {
		c = d
		goto a
	}
	e9 = g + 2
	cz = 0
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+g+3))))
	if uint32(cA) < 48 {
		c = d
		goto a
	}
	a2 = cz + 1
	if uint32(cA) < 58 {
		cz = a2
		goto dr
	}
	if cA != 58 {
		c = d
		goto a
	}
	cB = a2 + g
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+3))))
	if k1 != 34 {
		c = d
		goto a
	}
	cC = e9
	v = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if uint32((fa-48)&255) <= 9 {
		goto dt
	}
	if uint32(v) <= uint32(l2-g-a2-4) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e9
	c = d
	goto a
bd:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kP != 58 {
		c = d
		goto a
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((kQ-48)&255) {
		c = d
		goto a
	}
	cu = g + 3
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if uint32(cv) < 48 {
		c = d
		goto a
	}
	eX = cu + 1
	if uint32(cv) < 58 {
		cu = eX
		goto du
	}
	if cv != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eX
	if l3 == 0 {
		c = d
		goto a
	}
	cw = g + 2
	a0 = 0
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if uint32((eY-48)&255) <= 9 {
		goto dw
	}
	if a0 == 0 {
		c = d
		goto a
	}
	eZ = a0 - 1
	e0 = 0
	kR = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = kR + 32
	aB = eZ
	cx = eZ<<2 + 8
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = 0
	if base.B2i32(L == e1)|base.B2i32(aB < 1018) != 0 {
		goto dy
	}
	kS = *(*int32)(unsafe.Add(a, uint32(L)))
	if kS == 1018 {
		goto dz
	}
	e2 = 1
dA:
	e3 = 0
	if base.B2i32(e2 == e3)|base.B2i32(aB < e3) != 0 {
		N = e0
		goto an
	}
	kT = *(*int32)(unsafe.Add(a, uint32(L)))
	if kT <= aB {
		N = e0
		goto an
	}
	kU = *(*int32)(unsafe.Add(a, uint32(L+cx)))
	N = kU
an:
	if base.B2i32(N == 0)|base.B2i32(l0 == N) != 0 {
		c = d
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if e4 == 10 {
		goto dB
	}
	a1 = N
	e6 = e4
dC:
	if e6&255 != 8 {
		c = d
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a1)))
	kX = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kX
	*(*int32)(unsafe.Add(a, uint32(l0))) = cy
	if e7&65280 == 0 {
		goto d
	}
	e8 = 1
	kY = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = kY + e8
	c = e8
	goto a
a9:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kN != 58 {
		c = d
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(ct) < 48 {
		c = d
		goto a
	}
	if ct == 48 {
		goto df
	}
	if 50 <= uint32(ct) {
		c = d
		goto a
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if kO != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto d
a8:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kH != 58 {
		c = d
		goto a
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((kI-48)&255) {
		c = d
		goto a
	}
	eT = 4
	cq = g + eT
	eU = l2 - g - eT
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq-1))))
	if uint32(cr) < 48 {
		c = d
		goto a
	}
	eV = 1
	cs = cq + eV
	eW = eU - eV
	if uint32(cr) < 58 {
		cq = cs
		eU = eW
		goto dD
	}
	if cr != 58 {
		c = d
		goto a
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(cs-1))))
	if kJ != 123 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn1898(m, g+2)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs
	kL = base.I32_div_s(eW, int32(2))
	if base.B2i32(l3 == 0)|base.B2i32(33554431 < uint32(aA))|base.B2i32(kL < aA) != 0 {
		c = d
		goto a
	}
	if aA == 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	ai = Fn4509(m, aA)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto b
	}
	if ai != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = d
	goto a
a7:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kE != 58 {
		c = d
		goto a
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((kF-48)&255) {
		c = d
		goto a
	}
	eN = g + 2
	eO = 4
	cm = g + eO
	eP = l2 - g - eO
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm-1))))
	if uint32(cn) < 48 {
		c = d
		goto a
	}
	eQ = 1
	eR = eP - eQ
	co = cm + eQ
	if uint32(cn) < 58 {
		cm = co
		eP = eR
		goto dE
	}
	if cn != 58 {
		c = d
		goto a
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(co-1))))
	if kG != 34 {
		c = d
		goto a
	}
	cp = eN
	E = 0
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if uint32((eS-48)&255) <= 9 {
		goto dG
	}
	if uint32(E) <= uint32(eR) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eN
	c = d
	goto a
S:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kw != 58 {
		c = d
		goto a
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((kx-48)&255) {
		c = d
		goto a
	}
	ci = g + 3
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if uint32(cj) < 48 {
		c = d
		goto a
	}
	eF = ci + 1
	if uint32(cj) < 58 {
		ci = eF
		goto dH
	}
	if cj != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eF
	if l3 == 0 {
		c = d
		goto a
	}
	ck = g + 2
	aZ = 0
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if uint32((eG-48)&255) <= 9 {
		goto dJ
	}
	if aZ == 0 {
		c = d
		goto a
	}
	eH = aZ - 1
	eI = 0
	ky = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = ky + 32
	az = eH
	cl = eH<<2 + 8
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = 0
	if base.B2i32(K == eJ)|base.B2i32(az < 1018) != 0 {
		goto dL
	}
	kz = *(*int32)(unsafe.Add(a, uint32(K)))
	if kz == 1018 {
		goto dM
	}
	eK = 1
dN:
	eL = 0
	if base.B2i32(eK == eL)|base.B2i32(az < eL) != 0 {
		p = eI
		goto ao
	}
	kA = *(*int32)(unsafe.Add(a, uint32(K)))
	if kA <= az {
		p = eI
		goto ao
	}
	kB = *(*int32)(unsafe.Add(a, uint32(K+cl)))
	p = kB
ao:
	if base.B2i32(p == 0)|base.B2i32(l0 == p) != 0 {
		c = d
		goto a
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if kD != 10 {
		goto dg
	}
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	if eM+8 != l0 {
		aC = eM
		goto J
	}
	c = d
	goto a
a4:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if kj == 82 {
		goto S
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l3)))
	et = *(*int32)(unsafe.Add(a, uint32(kk)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if eu == 1018 {
		goto dO
	}
	cb = et
	cc = eu
dP:
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc + 1
	*(*int32)(unsafe.Add(a, uint32(cb+cc<<2+8))) = l0
	goto a5
dO:
	m.StepsLeft = b - 1
	ax = Fn4970(m, 4080)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl == 0 {
		*(*int64)(unsafe.Add(a, uint32(ax))) = 0
		km = *(*int32)(unsafe.Add(a, uint32(l3)))
		kn = *(*int32)(unsafe.Add(a, uint32(km)))
		*(*int32)(unsafe.Add(a, uint32(kn)+4)) = ax
		ko = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(ko))) = ax
		kp = *(*int32)(unsafe.Add(a, uint32(ax)))
		cb = ax
		cc = kp
		goto dP
	}
b:
	m.StepsLeft = b
	return 0
bc:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kt != 58 {
		c = d
		goto a
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((ku-48)&255) {
		c = d
		goto a
	}
	eA = g + 2
	cf = 0
	eB = 12
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+g+3))))
	if uint32(cg) < 48 {
		c = d
		goto a
	}
	eC = 1
	eD = eB - eC
	J = cf + eC
	if uint32(cg) < 58 {
		cf = J
		eB = eD
		goto dQ
	}
	if cg != 58 {
		c = d
		goto a
	}
	ah = J + g
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ah+3))))
	if base.B2i32(l3 == 0)|base.B2i32(kv != 34) != 0 {
		c = d
		goto a
	}
	ch = eA
	r = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if uint32((eE-48)&255) <= 9 {
		goto dS
	}
	if uint32(r-1) < uint32(l2-g-J-4) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eA
	c = d
	goto a
R:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kq != 58 {
		c = d
		goto a
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((kr-58)&255) < 246 {
		c = d
		goto a
	}
	cd = d
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = cd + 1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(g+cd+3))))
	if 245 < uint32((ev-58)&255) {
		cd = ay
		goto dT
	}
	h = 0
	if 11 <= uint32((ev-48)&255) {
		c = h
		goto a
	}
	ew = g + ay
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(ew+3))))
	if base.B2i32(l3 == 0)|base.B2i32(ks != 34) != 0 {
		c = h
		goto a
	}
	ex = g + 2
	ce = ex
	ag = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if uint32((ey-48)&255) <= 9 {
		goto dV
	}
	ez = l2 - g
	if uint32(ag-1) < uint32(ez-ay-4) {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ex
	c = h
	goto a
dV:
	ce = ce + 1
	ag = ag*10 + ey - 48
	goto dU
dS:
	ch = ch + 1
	r = r*10 + eE - 48
	goto dR
dJ:
	ck = ck + 1
	aZ = aZ*10 + eG - 48
	goto dI
dM:
	kC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	K = kC
	az = az - 1018
	cl = cl - 4072
	goto dK
dL:
	eK = base.B2i32(K != eJ)
	goto dN
dG:
	cp = cp + 1
	E = E*10 + eS - 48
	goto dF
dw:
	cw = cw + 1
	a0 = a0*10 + eY - 48
	goto dv
dz:
	kV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	L = kV
	aB = aB - 1018
	cx = cx - 4072
	goto dx
dy:
	e2 = base.B2i32(L != e1)
	goto dA
dB:
	e5 = *(*int32)(unsafe.Add(a, uint32(N)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+16)))
	a1 = e5 + 8
	e6 = kW
	goto dC
dt:
	cC = cC + 1
	v = v*10 + fa - 48
	goto ds
dp:
	if uint32(F) <= 44 {
		goto dW
	}
	switch F - 45 {
	case 0:
		goto dn
	default:
		cD = 2
		goto M
	case 2:
		c = d
		goto a
	}
dW:
	if F != 43 {
		c = d
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if fc == 46 {
		cD = 3
		goto M
	}
	if 9 < uint32((fc-48)&255) {
		c = d
		goto a
	}
	eo = g + 3
	goto G
dq:
	if uint32(F) < 58 {
		eo = a3
		goto G
	}
	if F != 73 {
		c = d
		goto a
	}
	b8 = a3
	goto W
do:
	if O != 43 {
		c = d
		goto a
	}
	goto Z
dm:
	eo = ff
	goto G
K:
	m.StepsLeft = b - 1
	P = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 111669149697
	tV = *(*int64)(unsafe.Add(a, uint32(p)))
	lj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = fk
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = lj
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = tV
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if a7 == fk {
		aC = P
		goto J
	}
	m.StepsLeft = b - 1
	Fn3271(m, P+24, a7)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = ll
	goto J
dX:
	if a6 == 0 {
		a7 = d
		goto K
	}
	lh = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = lh
	goto K
N:
	goto dX
L:
	a6 = 0
	goto N
dh:
	lb = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if uint32(lb) <= uint32(p) {
		goto L
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	fg = lc + p<<4
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+8)))
	if ld != 0 {
		a6 = fg
		goto N
	}
	goto L
dj:
	lg = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if lg == 0 {
		a6 = a5
		goto N
	}
	goto dk
c1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	c = h
	goto a
c2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = fn
	c = h
	goto a
c3:
	fr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != fr {
		goto dZ
	}
d0:
	if base.B2i32(uint32(fr) <= uint32(aD)) == 0 {
		goto d1
	}
	lw = *(*int32)(unsafe.Add(a, _consts[0]))
	n = lw
	t = 1
	goto f
dZ:
	fs = 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aD+(f+16)))))
	lt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ft)>>3)&28)+uint32(_consts[6])))
	if int32(uint32(lt)>>(uint(ft)%32))&fs != 0 {
		aD = aD + fs
		goto dY
	}
	goto d0
d1:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if lu&64 != 0 {
		c = h
		goto a
	}
	lv = *(*int32)(unsafe.Add(a, uint32(f)))
	fu = lv - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fu
	if fu != 0 {
		c = h
		goto a
	}
	s = h
	goto e
c5:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[7]))))
	if fB == lB {
		aE = aE + 1
		goto c4
	}
	m.StepsLeft = b - 1
	G = Fn4990(m, ba&-8+24)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto b
	}
	if G == 0 {
		i = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 22
	fC = 16
	fD = G + fC
	fE = aE - fC
	if fE != 0 {
		goto d2
	}
d3:
	bb = aE
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = bb + f
	if uint32(fF) < uint32(fz) {
		goto d5
	}
	lF = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+fD))) = uint8(lF)
	i = G
	goto al
d2:
	base.MemoryCopy(m, fD, fy, fE)
	goto d3
d5:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(lD)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(G+bb))) = uint8(lE)
	bb = bb + 1
	goto d4
c6:
	lH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lH + 1
	goto c7
c8:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if lI&64 != 0 {
		c = h
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(f)))
	fG = lJ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fG
	if fG == 0 {
		s = h
		goto e
	}
	c = h
	goto a
p:
	fV = *(*int32)(unsafe.Add(a, _consts[8]))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fW == 0 {
		goto d6
	}
	cJ = fW
d7:
	cK = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	mc = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cK+(mc|cJ)<<2)))
	if fX == -1 {
		goto ap
	}
	cL = fX + cK
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if fY == i {
		cN = cL
		goto aq
	}
	bg = cL
	bh = fY
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if base.B2i32(bh == 0)|base.B2i32(md != cJ) != 0 {
		goto ar
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	me = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fZ != me {
		goto ar
	}
	m.StepsLeft = b - 1
	mf = Fn10583(m, bh+16, i+16, fZ)
	a = m.M
	b = m.StepsLeft
	if mf == 0 {
		cN = bg
		goto aq
	}
ar:
	f0 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if f0 == -1 {
		goto ap
	}
	cM = f0 + cK
	f1 = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	if f1 != i {
		bg = cM
		bh = f1
		goto d8
	}
	cN = cM
aq:
	cO = cN
d9:
	if cO == 0 {
		goto as
	}
	bi = *(*int32)(unsafe.Add(a, uint32(cO)))
	mg = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if mg&12 != 8 {
		goto as
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if mh&64 != 0 {
		n = bi
		t = d
		goto f
	}
	mi = *(*int32)(unsafe.Add(a, uint32(i)))
	f2 = mi - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f2
	if f2 == 0 {
		hw = bi
		goto ab
	}
	n = bi
	t = d
	goto f
ea:
	lZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+12))
	if l4 == 0 {
		goto p
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if l5&32 == 0 {
		goto p
	}
	l6 = *(*int32)(unsafe.Add(a, _consts[5]))
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l6) <= uint32(int32(uint32(fT-1)>>2)) {
		goto p
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[4]))
	bf = *(*int32)(unsafe.Add(a, uint32(l7+fT)))
	if bf == 0 {
		goto p
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if l8&64 != 0 {
		n = bf
		t = d
		goto f
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(i)))
	fU = l9 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fU
	if fU != 0 {
		n = bf
		t = d
		goto f
	}
	hw = bf
	goto ab
c9:
	fH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fH == 0 {
		goto eb
	}
	cE = fH
ec:
	cF = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cF+(lO|cE)<<2)))
	if fI == -1 {
		goto at
	}
	cG = fI + cF
	fJ = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	if fJ == i {
		cI = cG
		goto au
	}
	bd = cG
	be = fJ
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if base.B2i32(be == 0)|base.B2i32(lP != cE) != 0 {
		goto av
	}
	fK = *(*int32)(unsafe.Add(a, uint32(be)+12))
	lQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fK != lQ {
		goto av
	}
	m.StepsLeft = b - 1
	lR = Fn10583(m, be+16, i+16, fK)
	a = m.M
	b = m.StepsLeft
	if lR == 0 {
		cI = bd
		goto au
	}
av:
	fL = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if fL == -1 {
		goto at
	}
	cH = fL + cF
	fM = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if fM != i {
		bd = cH
		be = fM
		goto ed
	}
	cI = cH
au:
	fN = cI
ee:
	if fN != 0 {
		goto ea
	}
	goto da
eb:
	m.StepsLeft = b - 1
	lM = Fn4485(m, i)
	a = m.M
	b = m.StepsLeft
	lN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cE = lN
	goto ec
at:
	fN = 0
	goto ee
dc:
	fQ = 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aF+(f+16)))))
	lV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fR)>>3)&28)+uint32(_consts[6])))
	if int32(uint32(lV)>>(uint(fR)%32))&fQ != 0 {
		aF = aF + fQ
		goto db
	}
	goto dd
de:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if lW&64 != 0 {
		c = h
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(f)))
	fS = lX - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fS
	if fS == 0 {
		s = h
		goto e
	}
	c = h
	goto a
as:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mj&32 != 0 {
		goto aw
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = 0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != f3 {
		goto eg
	}
eh:
	if uint32(f3) <= uint32(aG) {
		goto aw
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ml&64 != 0 {
		goto ax
	}
	mm = *(*int32)(unsafe.Add(a, uint32(i)))
	f6 = mm - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f6
	if f6 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto b
	}
ax:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mo&64 != 0 {
		c = h
		goto a
	}
	mp = *(*int32)(unsafe.Add(a, uint32(f)))
	f7 = mp - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 == 0 {
		s = h
		goto e
	}
	c = h
	goto a
d6:
	m.StepsLeft = b - 1
	ma = Fn4485(m, i)
	a = m.M
	b = m.StepsLeft
	mb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cJ = mb
	goto d7
ap:
	cO = 0
	goto d9
aw:
	mq = 12711956
	mr = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mr + 1
	m.StepsLeft = b - 1
	f8 = Fn3209(m, f, i, 0)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto b
	}
	mt = 12711956
	mu = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mu - 1
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if mv&64 != 0 {
		goto ay
	}
	mw = *(*int32)(unsafe.Add(a, uint32(i)))
	f9 = mw - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f9
	if f9 != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto b
	}
ay:
	my = *(*int32)(unsafe.Add(a, _consts[9]))
	if my != 0 {
		goto ei
	}
	if f8 != 0 {
		n = f8
		t = d
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	if Q == 0 {
		goto az
	}
	cP = *(*int32)(unsafe.Add(a, _consts[11]))
	if Q == cP {
		goto az
	}
	H = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	mB = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if H != mB {
		goto aA
	}
	gb = 16
	cQ = 0
	if H == cQ {
		cU = cQ
		goto aB
	}
	cR = Q + gb
	cS = cP + gb
	gc = H
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if gd == ge {
		goto ek
	}
	cU = gd - ge
aB:
	if cU != 0 {
		goto aA
	}
az:
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	n = mC
	t = 1
	goto f
eg:
	f4 = 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+(f+16)))))
	mk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f5)>>3)&28)+uint32(_consts[6])))
	if int32(uint32(mk)>>(uint(f5)%32))&f4 != 0 {
		aG = aG + f4
		goto ef
	}
	goto eh
ei:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mz&64 != 0 {
		c = h
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(f)))
	ga = mA - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ga
	if ga == 0 {
		s = h
		goto e
	}
	c = h
	goto a
aA:
	gg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if gg&64 != 0 {
		goto el
	}
	m.StepsLeft = b - 1
	aH = Fn4978(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH))) = 94489280513
	gh = aH + 16
	if H != 0 {
		goto em
	}
en:
	mE = 0
	*(*uint8)(unsafe.Add(a, uint32(H+gh))) = uint8(mE)
	gi = aH
	gj = 22
eo:
	if gj&64 != 0 {
		goto ep
	}
	gk = 262
eq:
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = gk
	mF = 12711956
	mG = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = f
	mH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = mG + 1
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = gi
	if mH&64 != 0 {
		goto er
	}
	gl = 262
es:
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = gl
	gm = e + 264
	m.StepsLeft = b - 1
	mI = Fn3202(m, 0, e+280, gm, 1, e+240)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto b
	}
	mK = 12711956
	mL = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mL - 1
	m.StepsLeft = b - 1
	Fn4647(m, gm)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto b
	}
	mN = *(*int32)(unsafe.Add(a, _consts[9]))
	if mN != 0 {
		goto et
	}
	mS = 12711956
	mT = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mT + 1
	m.StepsLeft = b - 1
	cV = Fn3210(m, f)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto b
	}
	if cV == 0 {
		goto eu
	}
	gp = cV
ev:
	mY = 12711956
	mZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mZ - 1
	m.StepsLeft = b - 1
	Fn4647(m, e+280)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto b
	}
	n = gp
	t = base.B2i32(cV == 0)
	goto f
ek:
	cT = 1
	gf = gc - cT
	if gf != 0 {
		cR = cR + cT
		cS = cS + cT
		gc = gf
		goto ej
	}
	cU = cQ
	goto aB
el:
	gi = Q
	gj = gg
	goto eo
em:
	base.MemoryCopy(m, gh, Q+16, H)
	goto en
ep:
	gk = 6
	goto eq
er:
	gl = 6
	goto es
et:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mO&64 != 0 {
		goto aC
	}
	mP = *(*int32)(unsafe.Add(a, uint32(f)))
	gn = mP - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = gn
	if gn != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto b
	}
aC:
	m.StepsLeft = b - 1
	Fn4647(m, e+280)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto b
	}
	goto m
eu:
	mV = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = mV
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8467590, e+128)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto b
	}
	mX = *(*int32)(unsafe.Add(a, _consts[0]))
	gp = mX
	goto ev
cz:
	*(*int32)(unsafe.Add(a, uint32(l1))) = gq
	c = d
	goto a
cA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = gr
	c = d
	goto a
cB:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if m3 == 58 {
		goto ew
	}
	bl = r - 1
	cW = 0
	bm = ah + 5
	if base.B2i32(bm&3 == cW)|base.B2i32(bl == cW) != 0 {
		S = bm
		T = bl
		aI = base.B2i32(bl != cW)
		goto y
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if m4 == 58 {
		ak = bm
		al = bl
		goto n
	}
	bn = r - 2
	cX = 0
	bo = ah + 6
	if base.B2i32(bo&3 == cX)|base.B2i32(bn == cX) != 0 {
		S = bo
		T = bn
		aI = base.B2i32(bn != cX)
		goto y
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if m5 == 58 {
		ak = bo
		al = bn
		goto n
	}
	gs = 3
	bp = r - gs
	cY = 0
	bq = ah + 7
	if base.B2i32(bq&gs == cY)|base.B2i32(bp == cY) != 0 {
		S = bq
		T = bp
		aI = base.B2i32(bp != cY)
		goto y
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if m6 == 58 {
		ak = bq
		al = bp
		goto n
	}
	gt = r - 4
	S = ah + 8
	T = gt
	aI = base.B2i32(gt != 0)
	goto y
ew:
	ak = R
	al = r
	goto n
cC:
	br = S
	cZ = T
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(br)))
	gu = m8 ^ 976894522
	gv = -2139062144
	if (16843008-gu|gu)&gv != gv {
		ak = br
		al = cZ
		goto n
	}
	gw = 4
	gx = br + gw
	c0 = cZ - gw
	if 3 < uint32(c0) {
		br = gx
		cZ = c0
		goto ex
	}
	gy = gx
	c1 = c0
	goto cD
cF:
	bt = bs
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = r
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8690806, e+144)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto b
	}
	c = d
	goto a
cI:
	base.MemoryCopy(m, k+16, R, aJ)
	goto cJ
cK:
	base.MemoryCopy(m, l+16, aJ+R+1, bu)
	goto cL
cZ:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if nX&64 != 0 {
		goto aD
	}
	nY = *(*int32)(unsafe.Add(a, uint32(k)))
	gW = nY - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gW
	if gW != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto b
	}
aD:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if n0&64 != 0 {
		goto aE
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l)))
	gX = n1 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gX
	if gX != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto b
	}
aE:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if n3 == 11 {
		goto ey
	}
ez:
	c8 = *(*int32)(unsafe.Add(a, uint32(U)))
	ob = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ob
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8
	if gY&65280 == 0 {
		goto d
	}
	gZ = 1
	oc = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = oc + gZ
	c = gZ
	goto a
cN:
	gG = 1
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aK+(k+16)))))
	ne = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gH)>>3)&28)+uint32(_consts[6])))
	if int32(uint32(ne)>>(uint(gH)%32))&gG != 0 {
		aK = aK + gG
		goto cM
	}
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj + 6
	nh = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ni = Fn718(m, l0, nh)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto b
	}
	nk = *(*int32)(unsafe.Add(a, _consts[1]))
	if nk != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn835(m, l0, k)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = l
	nm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if nm&64 != 0 {
		goto eA
	}
	gI = 262
eB:
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	nn = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+56))
	m.StepsLeft = b - 1
	np = m.T0[no].(func(*base.Module, int32) int32)(m, gJ)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	nr = Fn4544(m, np, 8543109, 26, e+320)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto b
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if nt&64 != 0 {
		goto d
	}
	nu = *(*int32)(unsafe.Add(a, uint32(k)))
	gK = nu - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gK
	if gK != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto b
	}
	goto d
eA:
	gI = 6
	goto eB
cQ:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = k
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8572001, e+160)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto b
	}
	goto o
cR:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = k
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8503387, e+176)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto b
	}
	goto o
af:
	bv = am + 132
	goto ag
cS:
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	if gN != 0 {
		bv = gN
		goto ag
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	nI = Fn4485(m, l)
	a = m.M
	b = m.StepsLeft
	nJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c2 = nJ
	goto cV
ah:
	c7 = 0
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = k
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8619709, e+192)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto b
	}
	goto o
ey:
	n4 = 12711956
	n5 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = n5 + 1
	n6 = *(*int32)(unsafe.Add(a, uint32(U)+24))
	m.StepsLeft = b - 1
	n7 = Fn3201(m, U, n6)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto b
	}
	n9 = 12711956
	oa = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = oa - 1
	if n7 == -1 {
		goto m
	}
	goto ez
cv:
	if uint32(l2) <= uint32(w) {
		goto ac
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if g1 != 92 {
		g5 = w
		g6 = g1
		goto aF
	}
	g2 = 0
	bz = g2
	bA = g2
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA == 2 {
		g5 = w + 2
		g6 = bz
		goto aF
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+(w+1)))))
	g3 = bB - 48
	if uint32(g3&255) <= 9 {
		goto eD
	}
	g4 = bz<<4 + bB
	if uint32((bB-97)&255) <= 5 {
		c9 = g4 - 87
		goto aG
	}
	if 5 < uint32((bB-65)&255) {
		goto ac
	}
	c9 = g4 - 55
aG:
	bz = c9
	bA = bA + 1
	goto eC
aF:
	*(*uint8)(unsafe.Add(a, uint32(by+g0))) = uint8(g6)
	g7 = 1
	w = g5 + g7
	by = by + g7
	goto cu
eD:
	c9 = g3 | bz<<4
	goto aG
cw:
	m.StepsLeft = b - 1
	Fn4930(m, B)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	c = d
	goto a
cx:
	m.StepsLeft = b - 1
	Fn4930(m, B)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
	c = d
	goto a
co:
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = dc
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8523571, e+224)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto b
	}
	c = d
	goto a
eE:
	hq = *(*int32)(unsafe.Add(a, uint32(l3)))
	oV = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	*(*int32)(unsafe.Add(a, uint32(hq)+20)) = oV - 1
	goto m
q:
	goto eE
r:
	m.StepsLeft = b - 1
	oR = Fn1895(m, aN, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto b
	}
	if oR == 0 {
		goto q
	}
	if bC == 1 {
		goto aH
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l1)))
	ho = oT - 1
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho))))
	if base.B2i32(hp == 59)|base.B2i32(hp == 125) != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ho
	goto q
z:
	oN = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	aM = Fn4555(m, ai, oN)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if oP == 1 {
		aN = aM
		goto r
	}
	m.StepsLeft = b - 1
	Fn1899(m, l3, aM)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 1
	aN = aM
	goto r
cq:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = hc
	hd = e + 320
	m.StepsLeft = b - 1
	op = Fn1895(m, hd, l1, l2, hc)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto b
	}
	if op == 0 {
		goto eF
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(e)+328)))
	switch os - 4 {
	case 0:
		goto eG
	default:
	case 2:
		goto eH
	}
	m.StepsLeft = b - 1
	Fn4647(m, e+320)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto b
	}
	goto q
eF:
	m.StepsLeft = b - 1
	Fn4647(m, hd)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto b
	}
	goto q
eH:
	V = *(*int32)(unsafe.Add(a, uint32(e)+320))
	dd = int32(*(*int8)(unsafe.Add(a, uint32(V)+16)))
	if 57 < dd {
		bF = V
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if dd <= 47 {
		goto eI
	}
eJ:
	bD = V + 16
	he = e + 296
	aL = 0
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	df = base.B2i32(ov == 45)
	dg = int32(*(*int8)(unsafe.Add(a, uint32(bD+df))))
	if base.B2i32(dg == 48)&base.B2i32(2 <= uint32(de)) != 0 {
		ao = aL
		goto h
	}
	hf = de - df
	hg = 10
	if base.B2i32(hg < hf)|base.B2i32(hf == hg)&base.B2i32(51 <= dg) != 0 {
		ao = aL
		goto h
	}
	an = dg - 48
	bE = df + 1
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = an
	if de == bE {
		goto eL
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(bD+bE))))
	hh = (ox - 48) & 255
	if 9 < uint32(hh) {
		ao = aL
		goto h
	}
	an = an*10 + hh
	bE = bE + 1
	goto eK
eG:
	ot = *(*int32)(unsafe.Add(a, uint32(e)+320))
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = ot
	goto z
eM:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+329)))
	if oG == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(e)+320))
	oH = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = oH - 1
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	if hl != 0 {
		goto z
	}
	oI = *(*int32)(unsafe.Add(a, uint32(e)+320))
	m.StepsLeft = b - 1
	Fn4930(m, oI)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	ap = Fn4542(m, ai, bF)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto b
	}
	oA = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if oA != 1 {
		goto eN
	}
eO:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+329)))
	if oC == 0 {
		aN = ap
		goto r
	}
	hi = *(*int32)(unsafe.Add(a, uint32(e)+320))
	oD = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = oD - 1
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	if hj != 0 {
		aN = ap
		goto r
	}
	oE = *(*int32)(unsafe.Add(a, uint32(e)+320))
	m.StepsLeft = b - 1
	Fn4930(m, oE)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto b
	}
	aN = ap
	goto r
eI:
	if dd != 45 {
		bF = V
		goto A
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(V)+17)))
	if uint32((ou-58)&255) < 246 {
		bF = V
		goto A
	}
	goto eJ
eP:
	if ao != 0 {
		goto eM
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e)+320))
	bF = oy
	goto A
h:
	goto eP
eL:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ow == 45 {
		goto eQ
	}
	if an < 0 {
		ao = aL
		goto h
	}
eR:
	ao = 1
	goto h
eQ:
	if an-1 < 0 {
		ao = aL
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = 0 - an
	goto eR
eN:
	m.StepsLeft = b - 1
	Fn1899(m, l3, ap)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 1
	goto eO
aH:
	oU = *(*int32)(unsafe.Add(a, _consts[1]))
	if oU != 0 {
		goto q
	}
	bC = bC - 1
	goto cp
cf:
	*(*int32)(unsafe.Add(a, uint32(l1))) = hr
	c = d
	goto a
cg:
	*(*int32)(unsafe.Add(a, uint32(l1))) = hs
	c = d
	goto a
ch:
	m.StepsLeft = b - 1
	oY = Fn4496(m, ht, v)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto b
	}
	bG = oY
	goto ad
ci:
	m.StepsLeft = b - 1
	aq = Fn4992(m, v, 1, 24)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto b
	}
	if aq == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq))) = 94489280513
	hu = aq + 16
	if v != 0 {
		goto eS
	}
eT:
	o1 = 0
	*(*uint8)(unsafe.Add(a, uint32(hu+v))) = uint8(o1)
	dj = aq
	goto ck
eS:
	base.MemoryCopy(m, hu, ht, v)
	goto eT
cj:
	o2 = *(*int32)(unsafe.Add(a, _consts[11]))
	bG = o2
	goto ad
cl:
	hv = 6
	goto cm
bR:
	o9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = o9
	hx = 0
	m.StepsLeft = b - 1
	pa = Fn527(m, hx, hx, 8577614, e+112)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto b
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pc&64 != 0 {
		c = h
		goto a
	}
	pd = *(*int32)(unsafe.Add(a, uint32(f)))
	hy = pd - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hy
	if hy == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bS:
	pe = *(*int32)(unsafe.Add(a, uint32(l3)))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(pe)+28)))
	m.StepsLeft = b - 1
	x = Fn1900(m, a8+6, l1)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2-aO < 2 {
		u = h
		goto g
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if ph != 58 {
		u = h
		goto g
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if pi != 123 {
		goto eU
	}
	aP = aO + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	hz = l2 - aP
	hA = 0
	if base.B2i32(x < hz)&base.B2i32(hA <= x) == hA {
		goto eV
	}
	hB = x + aP
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if pk != 125 {
		goto eW
	}
	if pf&1 != 0 {
		goto eX
	}
	hE = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if hE != 0 {
		goto eY
	}
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = pv
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8468402, e)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto b
	}
	px = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != px {
		u = h
		goto g
	}
	m.StepsLeft = b - 1
	py = Fn718(m, l0, n)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto b
	}
eZ:
	pA = *(*int32)(unsafe.Add(a, _consts[1]))
	if pA == 0 {
		goto aI
	}
	u = h
g:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pG&64 != 0 {
		c = u
		goto a
	}
	pH = *(*int32)(unsafe.Add(a, uint32(f)))
	hF = pH - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hF
	if hF == 0 {
		s = u
		goto e
	}
	c = u
	goto a
eU:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO + 1
	u = h
	goto g
eV:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hz
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8413336, e+16)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto b
	}
	u = h
	goto g
eW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = hB
	u = h
	goto g
aI:
	dk = 1
	pE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = pE + x + dk
	if t == 0 {
		u = dk
		goto g
	}
	m.StepsLeft = b - 1
	Fn835(m, l0, f)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto b
	}
	u = dk
	goto g
eY:
	m.StepsLeft = b - 1
	pB = m.T0[hE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, n, aP, x, l3)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto b
	}
	pD = *(*int32)(unsafe.Add(a, _consts[1]))
	if pB|pD != 0 {
		u = h
		goto g
	}
	goto aI
eX:
	m.StepsLeft = b - 1
	ar = Fn4992(m, x, 1, 24)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto b
	}
	if ar == 0 {
		u = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 94489280513
	hC = ar + 16
	if x != 0 {
		goto e0
	}
e1:
	pm = 0
	*(*uint8)(unsafe.Add(a, uint32(hC+x))) = uint8(pm)
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 262
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = ar
	m.StepsLeft = b - 1
	pn = Fn718(m, l0, n)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	pp = *(*int32)(unsafe.Add(a, uint32(hD)+20))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+56))
	m.StepsLeft = b - 1
	pr = m.T0[pq].(func(*base.Module, int32) int32)(m, hD)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	pt = Fn4544(m, pr, 8577052, 33, e+320)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto b
	}
	goto eZ
e0:
	base.MemoryCopy(m, hC, aP, x)
	goto e1
bT:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8609946, 0)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto b
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pJ&64 != 0 {
		c = h
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(f)))
	hG = pK - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hG
	if hG == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bU:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pN&64 != 0 {
		c = h
		goto a
	}
	pO = *(*int32)(unsafe.Add(a, uint32(f)))
	hI = pO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hI
	if hI == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bV:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pQ&64 != 0 {
		c = h
		goto a
	}
	pR = *(*int32)(unsafe.Add(a, uint32(f)))
	hJ = pR - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hJ
	if hJ == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH + 1
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pT&64 != 0 {
		c = h
		goto a
	}
	pU = *(*int32)(unsafe.Add(a, uint32(f)))
	hK = pU - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hK
	if hK == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bX:
	pV = *(*int32)(unsafe.Add(a, uint32(n)+236))
	dl = base.B2i32(pV != 0)
	goto bY
bZ:
	pX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = pX
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8707280, e+96)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto b
	}
	dm = 0
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pZ&64 != 0 {
		c = dm
		goto a
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(f)))
	hM = p0 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hM
	if hM == 0 {
		s = dm
		goto e
	}
	c = dm
	goto a
b0:
	dn = 0
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p3&64 != 0 {
		c = dn
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(f)))
	hN = p4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hN
	if hN == 0 {
		s = dn
		goto e
	}
	c = dn
	goto a
b1:
	do = 0
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p6&64 != 0 {
		c = do
		goto a
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(f)))
	hO = p7 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	if hO != 0 {
		c = do
		goto a
	}
	s = do
	goto e
b2:
	m.StepsLeft = b - 1
	Fn835(m, l0, f)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto b
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4930(m, W)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto b
	}
	c = dp
	goto a
x:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if qX == 10 {
		goto e2
	}
	id = l0
e3:
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	qZ = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	*(*int32)(unsafe.Add(a, uint32(ie)+4)) = qZ | 256
	m.StepsLeft = b - 1
	ig = Fn1893(m, l3)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ig)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(ig))) = W
	goto m
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dr
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8523571, e+32)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto b
	}
	goto x
e4:
	ic = *(*int32)(unsafe.Add(a, uint32(l3)))
	qW = *(*int32)(unsafe.Add(a, uint32(ic)+20))
	*(*int32)(unsafe.Add(a, uint32(ic)+20)) = qW - 1
	goto x
s:
	goto e4
t:
	m.StepsLeft = b - 1
	qS = Fn1895(m, aS, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto b
	}
	if qS == 0 {
		goto s
	}
	if bI == 1 {
		goto aJ
	}
	qU = *(*int32)(unsafe.Add(a, uint32(l1)))
	ia = qU - 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ia))))
	if base.B2i32(ib == 59)|base.B2i32(ib == 125) != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ia
	goto s
B:
	qO = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	aR = Fn4555(m, W, qO)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto b
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if qQ == 1 {
		aS = aR
		goto t
	}
	m.StepsLeft = b - 1
	Fn1899(m, l3, aR)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 1
	aS = aR
	goto t
b7:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = hS
	hT = e + 320
	m.StepsLeft = b - 1
	qh = Fn1895(m, hT, l1, l2, hS)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto b
	}
	if qh == 0 {
		goto e5
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+328)))
	switch qk - 4 {
	case 0:
		goto e6
	default:
	case 2:
		goto e7
	}
	m.StepsLeft = b - 1
	Fn4647(m, e+320)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto b
	}
	goto s
e5:
	m.StepsLeft = b - 1
	Fn4647(m, hT)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto b
	}
	goto s
e7:
	X = *(*int32)(unsafe.Add(a, uint32(e)+320))
	ds = int32(*(*int8)(unsafe.Add(a, uint32(X)+16)))
	if 57 < ds {
		bL = X
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if ds <= 47 {
		goto e8
	}
e9:
	bJ = X + 16
	hU = e + 296
	aQ = 0
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	du = base.B2i32(qn == 45)
	dv = int32(*(*int8)(unsafe.Add(a, uint32(bJ+du))))
	if base.B2i32(dv == 48)&base.B2i32(2 <= uint32(dt)) != 0 {
		at = aQ
		goto i
	}
	hV = dt - du
	hW = 10
	if base.B2i32(hW < hV)|base.B2i32(hV == hW)&base.B2i32(51 <= dv) != 0 {
		at = aQ
		goto i
	}
	as = dv - 48
	bK = du + 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = as
	if dt == bK {
		goto fb
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+bK))))
	hX = (qp - 48) & 255
	if 9 < uint32(hX) {
		at = aQ
		goto i
	}
	as = as*10 + hX
	bK = bK + 1
	goto fa
e6:
	ql = *(*int32)(unsafe.Add(a, uint32(e)+320))
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = ql
	goto B
fc:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+329)))
	if qy == 0 {
		goto B
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+320))
	qz = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = qz - 1
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1
	if h1 != 0 {
		goto B
	}
	qA = *(*int32)(unsafe.Add(a, uint32(e)+320))
	m.StepsLeft = b - 1
	Fn4930(m, qA)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	au = Fn4542(m, W, bL)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto b
	}
	qs = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if qs != 1 {
		goto fd
	}
fe:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+329)))
	if qu == 0 {
		aS = au
		goto t
	}
	hY = *(*int32)(unsafe.Add(a, uint32(e)+320))
	qv = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = qv - 1
	*(*int32)(unsafe.Add(a, uint32(hY))) = hZ
	if hZ != 0 {
		aS = au
		goto t
	}
	qw = *(*int32)(unsafe.Add(a, uint32(e)+320))
	m.StepsLeft = b - 1
	Fn4930(m, qw)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto b
	}
	aS = au
	goto t
e8:
	if ds != 45 {
		bL = X
		goto C
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if uint32((qm-58)&255) < 246 {
		bL = X
		goto C
	}
	goto e9
ff:
	if at != 0 {
		goto fc
	}
	qq = *(*int32)(unsafe.Add(a, uint32(e)+320))
	bL = qq
	goto C
i:
	goto ff
fb:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if qo == 45 {
		goto fg
	}
	if as < 0 {
		at = aQ
		goto i
	}
fh:
	at = 1
	goto i
fg:
	if as-1 < 0 {
		at = aQ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0 - as
	goto fh
fd:
	m.StepsLeft = b - 1
	Fn1899(m, l3, au)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 1
	goto fe
b8:
	qG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = qG + 8
	goto b9
ca:
	dx = *(*int32)(unsafe.Add(a, uint32(h3)+8))
	if dx != 0 {
		goto fi
	}
fj:
	m.StepsLeft = b - 1
	av = Fn4970(m, 4088)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(av))) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	qI = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if qI == 0 {
		goto fk
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*int32)(unsafe.Add(a, uint32(qJ)+4)) = av
fl:
	qK = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(qK)+8)) = av
	qL = *(*int32)(unsafe.Add(a, uint32(av)))
	bN = qL
	bO = av
fm:
	dz = bO + 8
	dA = bN
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dA < bN+2 {
		goto fo
	}
	Y = dz + bN<<4
	goto cb
fi:
	h4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if h4 < 254 {
		bN = h4
		bO = dx
		goto fm
	}
	goto fj
fk:
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = av
	goto fl
fo:
	h5 = 4
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(dz+dA<<(uint(h5)%32))+8)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	h8 = h7 + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = h8
	*(*int32)(unsafe.Add(a, uint32(dz+h7<<(uint(h5)%32))+12)) = h6
	dA = h8
	goto fn
cc:
	qN = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = qN + 1
	goto cd
aJ:
	qV = *(*int32)(unsafe.Add(a, _consts[1]))
	if qV != 0 {
		goto s
	}
	bI = bI - 1
	goto b6
e2:
	qY = *(*int32)(unsafe.Add(a, uint32(l0)))
	id = qY + 8
	goto e3
by:
	ij = ii + 44
	q2 = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = *(*int32)(unsafe.Add(a, uint32(q2)+272))
	ik = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ik == 0 {
		goto fp
	}
	dC = ik
fq:
	dD = *(*int32)(unsafe.Add(a, uint32(ij)+16))
	q5 = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	il = *(*int32)(unsafe.Add(a, uint32(dD+(q5|dC)<<2)))
	if il == -1 {
		goto aK
	}
	dE = il + dD
	im = *(*int32)(unsafe.Add(a, uint32(dE)+20))
	if im == Z {
		dG = dE
		goto aL
	}
	bP = dE
	bQ = im
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if base.B2i32(bQ == 0)|base.B2i32(q6 != dC) != 0 {
		goto aM
	}
	in = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	q7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if in != q7 {
		goto aM
	}
	m.StepsLeft = b - 1
	q8 = Fn10583(m, bQ+16, Z+16, in)
	a = m.M
	b = m.StepsLeft
	if q8 == 0 {
		dG = bP
		goto aL
	}
aM:
	io = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if io == -1 {
		goto aK
	}
	dF = io + dD
	ip = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if ip != Z {
		bP = dF
		bQ = ip
		goto fr
	}
	dG = dF
aL:
	iq = dG
fs:
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dH = q9
	dI = base.B2i32(iq != 0)
	goto bz
fp:
	m.StepsLeft = b - 1
	q3 = Fn4485(m, Z)
	a = m.M
	b = m.StepsLeft
	q4 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dC = q4
	goto fq
aK:
	iq = 0
	goto fs
l:
	bS = -1
	goto H
ft:
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	m.StepsLeft = b - 1
	Fn4925(m, 1, 8688086, y+16)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto b
	}
	goto l
fu:
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	m.StepsLeft = b - 1
	Fn4925(m, 1, 8688086, y)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto b
	}
	goto l
fv:
	*(*int64)(unsafe.Add(a, uint32(y)+36)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = q
	m.StepsLeft = b - 1
	Fn4925(m, 1, 8688086, y+32)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto b
	}
	goto l
bA:
	rg = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(rg) < uint32(q) {
		goto fw
	}
fx:
	m.StepsLeft = b - 1
	rh = Fn4513(m, j, is, 1)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto b
	}
	if rh != -1 {
		goto v
	}
	bS = -1
	goto H
fw:
	if 9 <= uint32(q) {
		goto fy
	}
	iu = 8
fz:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = iu
	goto fx
fy:
	if 33554432 < uint32(q) {
		goto fv
	}
	iu = int32(2) << (uint(base.I32_clz(q-1)^31) % 32)
	goto fz
bB:
	rj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(q) <= uint32(rj) {
		goto v
	}
	if 9 <= uint32(q) {
		goto fA
	}
	bR = 8
fB:
	iv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if rk&128 != 0 {
		goto fC
	}
	ix = iv << 2
	iy = 4
	rn = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	ro = Fn4994(m, iw+ix, bR<<(uint(iy)%32)|8, rn<<(uint(iy)%32)-ix)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto b
	}
	dJ = ro
fD:
	if dJ == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bR
	rq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dJ - rq<<2
	goto v
fA:
	if 33554432 < uint32(q) {
		goto fu
	}
	bR = int32(2) << (uint(base.I32_clz(q-1)^31) % 32)
	goto fB
fC:
	m.StepsLeft = b - 1
	rl = Fn4985(m, iw+iv<<2, bR<<4|8)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto b
	}
	dJ = rl
	goto fD
bC:
	if 33554432 < uint32(q) {
		goto ft
	}
	aU = int32(2) << (uint(base.I32_clz(q-1)^31) % 32)
	goto bD
bE:
	m.StepsLeft = b - 1
	ru = Fn4928(m, iA)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto b
	}
	dK = ru
	goto bF
bG:
	base.MemoryCopy(m, iB, iz, iC)
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn10608(m, iD)
	a = m.M
	b = m.StepsLeft
	goto bJ
w:
	if dI == 0 {
		c = aT
		goto a
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if tC == 10 {
		goto fE
	}
	jG = l0
fF:
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	tE = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	*(*int32)(unsafe.Add(a, uint32(jH)+4)) = tE | 256
	c = aT
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = dM
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8523571, e+80)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto b
	}
	goto w
fG:
	jF = *(*int32)(unsafe.Add(a, uint32(l3)))
	tB = *(*int32)(unsafe.Add(a, uint32(jF)+20))
	*(*int32)(unsafe.Add(a, uint32(jF)+20)) = tB - 1
	goto w
c:
	goto fG
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+296))
	i0 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if i0 == 0 {
		goto fH
	}
	d0 = i0
fI:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	rW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(d1+(rW|d0)<<2)))
	if i1 == -1 {
		goto aN
	}
	d2 = i1 + d1
	i2 = *(*int32)(unsafe.Add(a, uint32(d2)+20))
	if i2 == aa {
		d4 = d2
		goto aO
	}
	bX = d2
	bY = i2
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rX = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if base.B2i32(bY == 0)|base.B2i32(rX != d0) != 0 {
		goto aP
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	rY = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if i3 != rY {
		goto aP
	}
	m.StepsLeft = b - 1
	rZ = Fn10583(m, bY+16, aa+16, i3)
	a = m.M
	b = m.StepsLeft
	if rZ == 0 {
		d4 = bX
		goto aO
	}
aP:
	i4 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if i4 == -1 {
		goto aN
	}
	d3 = i4 + d1
	i5 = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	if i5 != aa {
		bX = d3
		bY = i5
		goto fJ
	}
	d4 = d3
aO:
	ab = d4
fK:
	if ab != 0 {
		goto fL
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	i7 = Fn1901(m, r4, e+296)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto b
	}
	if i7 == 0 {
		goto fM
	}
	if i7 < 0 {
		goto c
	}
fN:
	su = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	aV = Fn4542(m, j, su)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto b
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if sw == 12 {
		je = aV
		goto aQ
	}
	jd = 0
	sx = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if sx == 1 {
		o = aV
		C = jd
		goto O
	}
	d9 = aV
	jq = jd
fO:
	m.StepsLeft = b - 1
	Fn1899(m, l3, d9)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto b
	}
	ea = d9
	jr = jq
fP:
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = 1
	o = ea
	C = jr
O:
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+305)))
	if sV == 0 {
		goto aR
	}
	js = *(*int32)(unsafe.Add(a, uint32(e)+296))
	sW = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = sW - 1
	*(*int32)(unsafe.Add(a, uint32(js))) = jt
	if jt != 0 {
		goto aR
	}
	sX = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	Fn4930(m, sX)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto b
	}
aR:
	m.StepsLeft = b - 1
	sZ = Fn1895(m, o, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto b
	}
	if sZ == 0 {
		goto fQ
	}
	if C == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	ta = Fn3276(m, C, o, 1)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto b
	}
	if ta == 0 {
		goto fR
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if tl == 10 {
		goto fS
	}
	to = *(*int32)(unsafe.Add(a, uint32(l3)))
	jA = *(*int32)(unsafe.Add(a, uint32(to)+16))
	if jA == 0 {
		goto fT
	}
	jC = jA
fU:
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = C
	m.StepsLeft = b - 1
	tx = Fn4553(m, jC, o, e+320)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto b
	}
aS:
	if bT == 1 {
		goto aT
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l1)))
	jD = tz - 1
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if base.B2i32(jE == 59)|base.B2i32(jE == 125) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jD
	goto c
bM:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = iG
	iH = e + 296
	m.StepsLeft = b - 1
	rF = Fn1895(m, iH, l1, l2, iG)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto b
	}
	if rF == 0 {
		goto fV
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+304)))
	rI = *(*int32)(unsafe.Add(a, uint32(l3)))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI)+28)))
	if rJ == 1 {
		goto fW
	}
	if dN == 6 {
		goto j
	}
fX:
	if dN == 4 {
		goto fY
	}
	m.StepsLeft = b - 1
	Fn4647(m, e+296)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto b
	}
	goto c
fV:
	m.StepsLeft = b - 1
	Fn4647(m, iH)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto b
	}
	goto c
fW:
	if dN != 6 {
		goto fX
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+296))
	iI = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	switch iI - 26 {
	case 0:
		goto fZ
	case 1:
		goto f0
	default:
	}
	if iI != 33 {
		goto j
	}
	dR = bU + 16
	dS = 8577052
	iO = 33
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if iP == iQ {
		goto f2
	}
	iS = iP - iQ
f3:
	if iS != 0 {
		goto j
	}
aU:
	m.StepsLeft = b - 1
	Fn4647(m, e+296)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto b
	}
	goto c
fZ:
	dU = bU + 16
	dV = 8543109
	iT = 26
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if iU == iV {
		goto f5
	}
	iX = iU - iV
f6:
	if iX != 0 {
		goto j
	}
	goto aU
f0:
	dO = bU + 16
	dP = 8554194
	iJ = 27
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if iK == iL {
		goto f8
	}
	iN = iK - iL
f9:
	if iN == 0 {
		goto aU
	}
	goto j
f8:
	dQ = 1
	iM = iJ - dQ
	if iM != 0 {
		dO = dO + dQ
		dP = dP + dQ
		iJ = iM
		goto f7
	}
	iN = 0
	goto f9
f2:
	dT = 1
	iR = iO - dT
	if iR != 0 {
		dR = dR + dT
		dS = dS + dT
		iO = iR
		goto f1
	}
	iS = 0
	goto f3
f5:
	dW = 1
	iW = iT - dW
	if iW != 0 {
		dU = dU + dW
		dV = dV + dW
		iT = iW
		goto f4
	}
	iX = 0
	goto f6
fY:
	m.StepsLeft = b - 1
	Fn4664(m, e+296)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto b
	}
	goto j
bN:
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = rQ + 8
	goto bO
bP:
	rT = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = rT + 1
	goto bQ
aQ:
	A = *(*int32)(unsafe.Add(a, uint32(je)))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if sy&64 != 0 {
		goto ga
	}
	sG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+184))
	jk = *(*int32)(unsafe.Add(a, uint32(sH+(A-(z+32))>>2)))
	if jk != 0 {
		aX = jk
		goto aV
	}
	jl = *(*int32)(unsafe.Add(a, uint32(z)+16))
	sI = *(*int32)(unsafe.Add(a, uint32(jl)+108))
	sJ = *(*int32)(unsafe.Add(a, uint32(jl)+104))
	b0 = sJ
	d7 = sI * 24
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d7 == 0 {
		goto gc
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(b0+8))))
	if sK != 0 {
		goto gd
	}
ge:
	jn = 24
	b0 = b0 + jn
	d7 = d7 - jn
	goto gb
fH:
	m.StepsLeft = b - 1
	rU = Fn4485(m, aa)
	a = m.M
	b = m.StepsLeft
	rV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	d0 = rV
	goto fI
aN:
	ab = 0
	goto fK
fL:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if r0 == 12 {
		je = ab
		goto aQ
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	i6 = Fn1901(m, r1, e+296)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto b
	}
	if 0 < i6 {
		goto fN
	}
	if i6 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1899(m, l3, ab)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 1
	o = ab
	C = 0
	goto O
fM:
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	if i8&8192 != 0 {
		goto gf
	}
	if i8&32768 != 0 {
		goto aW
	}
	sg = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	si = Fn4767(m, sh, e+320, e+316, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = sg
	sk = *(*int32)(unsafe.Add(a, uint32(e)+316))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = sk
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584372, e+48)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto b
	}
	sm = *(*int32)(unsafe.Add(a, _consts[9]))
	if sm == 0 {
		goto aW
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+305)))
	if sn == 0 {
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e)+296))
	so = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = so - 1
	*(*int32)(unsafe.Add(a, uint32(jb))) = jc
	if jc != 0 {
		goto c
	}
	sp = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	Fn4930(m, sp)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto b
	}
	goto c
gf:
	r6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	r7 = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	r8 = Fn4767(m, r7, e+320, e+316, 0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = r6
	sa = *(*int32)(unsafe.Add(a, uint32(e)+316))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = sa
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8455556, e - -64)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto b
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+305)))
	if sc == 0 {
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+296))
	sd = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = sd - 1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ja
	if ja != 0 {
		goto c
	}
	se = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	Fn4930(m, se)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto b
	}
	goto c
aW:
	sr = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	ss = Fn4539(m, j, sr, 12715888)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto b
	}
	o = ss
	C = 0
	goto O
P:
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if sT == 0 {
		ea = A
		jr = b1
		goto fP
	}
	d9 = A
	jq = b1
	goto fO
aX:
	b1 = 0
	goto P
aV:
	sM = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if sM&33554431 == 0 {
		goto aX
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if sN == 10 {
		goto gg
	}
gh:
	sQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	jp = *(*int32)(unsafe.Add(a, uint32(sQ)+16))
	if jp == 0 {
		b1 = aX
		goto P
	}
	m.StepsLeft = b - 1
	sR = Fn4562(m, jp, A)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto b
	}
	b1 = aX
	goto P
aY:
	if d8 == 0 {
		goto aX
	}
	aX = d8
	goto aV
ga:
	aw = z
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = (A - aw - 32) >> 4
	if d6 < 0 {
		goto aZ
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	sz = *(*int32)(unsafe.Add(a, uint32(jf)+24))
	if sz <= d6 {
		goto aZ
	}
	sA = *(*int32)(unsafe.Add(a, uint32(jf)+184))
	jg = *(*int32)(unsafe.Add(a, uint32(sA+d6<<2)))
	if jg == 0 {
		jj = aw
		goto a0
	}
	bZ = jg
Q:
	d8 = bZ
	goto aY
a0:
	m.StepsLeft = b - 1
	sF = Fn4370(m, jj, A)
	a = m.M
	b = m.StepsLeft
	bZ = sF
	goto Q
gj:
	sD = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+184))
	ji = *(*int32)(unsafe.Add(a, uint32(sE+(A-aW-32)>>2)))
	if ji != 0 {
		bZ = ji
		goto Q
	}
	jj = aW
	goto a0
aZ:
	jh = 0
	sB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if sB < jh {
		bZ = jh
		goto Q
	}
	m.StepsLeft = b - 1
	aW = Fn4373(m, aw)
	a = m.M
	b = m.StepsLeft
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+15)))
	if sC&64 != 0 {
		aw = aW
		goto gi
	}
	goto gj
gk:
	d8 = jo
	goto aY
a1:
	goto gk
gc:
	jo = 0
	goto a1
gd:
	jm = *(*int32)(unsafe.Add(a, uint32(b0)))
	sL = *(*int32)(unsafe.Add(a, uint32(jm)))
	if sL == A-z {
		jo = jm
		goto a1
	}
	goto ge
gg:
	sO = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn3277(m, sO+24, aX)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto b
	}
	goto gh
fQ:
	if C == 0 {
		goto c
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+32))
	s3 = *(*int32)(unsafe.Add(a, uint32(C)))
	b2 = s2 + (s3-32)&-16
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if s4 != 0 {
		goto gl
	}
gm:
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	s6 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ju
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s6
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if ju&65280 == 0 {
		goto a2
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if jv&15 != 8 {
		goto gn
	}
	jw = 0
gp:
	if jw == 0 {
		goto gq
	}
	m.StepsLeft = b - 1
	Fn4651(m, o)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto b
	}
a2:
	s9 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s9
	goto c
gl:
	m.StepsLeft = b - 1
	Fn1899(m, l3, o)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto b
	}
	goto gm
gn:
	jw = jv & 128
	goto gp
gq:
	s7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = s7 + 1
	goto a2
fR:
	tc = *(*int32)(unsafe.Add(a, uint32(z)+16))
	td = *(*int32)(unsafe.Add(a, uint32(tc)+32))
	te = *(*int32)(unsafe.Add(a, uint32(C)))
	b4 = td + (te-32)&-16
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if tf != 0 {
		goto gr
	}
gs:
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	th = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = jx
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = th
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if jx&65280 == 0 {
		goto a3
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if jy&15 != 8 {
		goto gt
	}
	jz = 0
gu:
	if jz == 0 {
		goto gv
	}
	m.StepsLeft = b - 1
	Fn4651(m, o)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto b
	}
a3:
	tk = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = tk
	goto c
gr:
	m.StepsLeft = b - 1
	Fn1899(m, l3, o)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto b
	}
	goto gs
gt:
	jz = jy & 128
	goto gu
gv:
	ti = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ti + 1
	goto a3
fS:
	tm = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn3271(m, tm+24, C)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto b
	}
	goto aS
fT:
	m.StepsLeft = b - 1
	tp = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	tq = m.ExcPending
	if tq != 0 {
		goto b
	}
	tr = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(tr)+16)) = tp
	ts = *(*int32)(unsafe.Add(a, uint32(l3)))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+16))
	jB = 0
	m.StepsLeft = b - 1
	Fn4504(m, tt, 8, jB, jB)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto b
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l3)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+16))
	jC = tw
	goto fU
aT:
	tA = *(*int32)(unsafe.Add(a, _consts[1]))
	if tA != 0 {
		goto c
	}
	bT = bT - 1
	goto bL
fE:
	tD = *(*int32)(unsafe.Add(a, uint32(l0)))
	jG = tD + 8
	goto fF
bp:
	jL = jK
	goto bq
br:
	jM = jK
	goto bs
bt:
	jX = jP
	jY = 0
	goto bw
k:
	j2 = 8640223
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if j3 == 0 {
		goto gw
	}
	kh = 3
	ek = g + kh
	b9 = j2
	el = kh
	em = j3
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = 0
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if base.B2i32(el == j4)|(base.B2i32(em != j5)|base.B2i32(j5 == j4)) != 0 {
		j8 = b9
		j9 = em
		goto gy
	}
	en = 1
	j6 = b9 + en
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if j7 != 0 {
		ek = ek + en
		b9 = j6
		el = el - en
		em = j7
		goto gx
	}
	j8 = j6
	j9 = 0
gy:
	ka = j8
	kb = j9
gz:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	if kb-tS != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto d
bn:
	if j1 != 78 {
		goto k
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if tO != 65 {
		goto k
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if tP != 78 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto d
gw:
	ka = j2
	kb = 0
	goto gz
bl:
	if uint32(D) <= 46 {
		goto gA
	}
	if D == 47 {
		c = d
		goto a
	}
	if D != 58 {
		ac = ac + 1
		goto bk
	}
	c = d
	goto a
gA:
	if D == 46 {
		kc = ac
		goto U
	}
	c = d
	goto a
bm:
	if D == 69 {
		ae = ac
		goto u
	}
	if D != 59 {
		c = d
		goto a
	}
	er = ac
	goto E
bj:
	if uint32(ad) <= 69 {
		goto gB
	}
	if ad != 101 {
		c = d
		goto a
	}
	ae = aY
	goto u
gB:
	if ad == 69 {
		ae = aY
		goto u
	}
	c = d
	goto a
F:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if uint32((tT-58)&255) < 246 {
		c = d
		goto a
	}
	ke = ae + 2
	goto bg
bf:
	if ca != 43 {
		c = d
		goto a
	}
	goto F
	goto F
}
func Fn2060(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, L6, v, du, L8, L9, Ma, c, j, Mb, Mc, Md, t6, kE, u, n int32
	var t7, t8, w, kF, t9, Me, kG, ua, ub, dv, Mf, kH, dw, Mg, uc, kI int32
	var eS, dx, kJ, ud, Mh, kK, ue, uf, dy, Mi, kL, dz, Mj, ug, kM, kN int32
	var uh, Mk, kO, ui, uj, dA, Ml, kP, dB, Mm, uk, kQ, kR, ul, Mn, kS int32
	var um, un, dC, Mo, kT, dD, Mp, uo, kU, kV, up, Mq, kW, uq, ur, dE int32
	var Mr, kX, dF, Ms, us, kY, kZ, ut, Mt, k0, uu, uv, dG, Mu, k1, dH int32
	var Mv, uw, k2, C, dI, ux, uy, k3, Mw, uz, eT, uA, Mx, My, uB, uC int32
	var uD, uE, uF, Mz, MA, MB, MC, eU, MD, ME, MF, MG, MH, MI, MJ, MK int32
	var ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU, dJ, cb, eV, uG, ay, k4 int32
	var uH, MV, k5, uI, uJ, dK, MW, k6, dL, MX, uK, k7, eW, cc, dM, dN int32
	var k8, uL, MY, k9, uM, uN, dO, MZ, la, dP, M0, uO, lb, M1, M2, eX int32
	var cd, dQ, eY, uP, eZ, lc, uQ, e0, uR, uS, e1, ld, uT, e2, uU, e3 int32
	var le, uV, uW, e4, uX, uY, az, bz, dR, bA, M3, e5, e6, lf, lg, uZ int32
	var lh, u0, u1, li, e7, e8, e9, ce, cf, cg, fa, fb, u2, u3, lj, u4 int32
	var u5, u6, fc, fd, M4, u7, M5, M6, M7, D, t, dS, u8, u9, lk, M8 int32
	var va, fe, vb, M9, Na, vc, vd, ve, vf, vg, Nb, Nc, Nd, Ne, ff, Nf int32
	var Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu, Nv int32
	var Nw, dT, vh, ll, vi, Nx, lm, vj, vk, dU, Ny, ln, dV, Nz, vl, lo int32
	var fg, dW, lp, vm, NA, lq, vn, vo, dX, NB, lr, dY, NC, vp, ls, vq int32
	var ND, lt, vr, NE, lu, vs, vt, dZ, NF, lv, d0, NG, vu, lw, NH, lx int32
	var vv, NI, ly, vw, vx, d1, NJ, lz, d2, NK, vy, lA, fh, d3, lB, vz int32
	var NL, lC, vA, vB, d4, NM, lD, d5, NN, vC, lE, lF, vD, NO, lG, vE int32
	var vF, d6, NP, lH, d7, NQ, vG, lI, vH, E, d8, vI, vJ, lJ, NR, vK int32
	var fi, vL, NS, NT, vM, vN, vO, vP, vQ, NU, NV, NW, NX, fj, NY, NZ int32
	var N0, N1, N2, N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of int32
	var Og, Oh, Oi, lK, lL, lM, Oj, vR, Ok, Ol, Om, lN, lO, lP, On, vS int32
	var Oo, Op, Oq, lQ, lR, lS, Or, vT, Os, Ot, Ou, lT, lU, lV, Ov, vU int32
	var Ow, Ox, Oy, lW, lX, lY, Oz, vV, OA, lZ, l2, l3, OB, vW, OC, d9 int32
	var ea, OD, vX, OE, OF, aA, OG, OH, d, vY, vZ, v0, OI, l4, v1, eb int32
	var v2, v3, l5, fk, l6, l7, v4, v5, l8, v6, v7, v8, v9, wa, wb, OJ int32
	var wc, OK, wd, we, wf, wg, l9, at, wh, OL, OM, aB, ma, ON, OO, mb int32
	var mc, wi, OP, wj, wk, wl, md, me, OQ, mf, wm, fl, wn, h, wo, wp int32
	var OR, OS, mg, wq, mh, mi, F, mj, mk, ml, wr, q, ws, fm, fn, OT int32
	var K, mm, mn, mo, x, fo, mp, wt, bB, wu, ch, aC, wv, fp, mq, fq int32
	var ww, wx, mr, wy, fr, ms, wz, mt, wA, fs, mu, ft, mv, wB, bC, wC int32
	var ci, aD, wD, fu, mw, fv, wE, wF, mx, wG, fw, my, wH, mz, wI, fx int32
	var mA, k, fy, mB, wJ, bD, wK, cj, aE, wL, fz, mC, fA, wM, wN, mD int32
	var wO, fB, mE, wP, mF, wQ, fC, mG, fD, mH, wR, bE, wS, ck, aF, wT int32
	var fE, mI, fF, wU, wV, mJ, wW, fG, mK, wX, mL, wY, fH, mM, fI, mN int32
	var wZ, bF, w0, cl, aG, w1, fJ, mO, fK, w2, w3, mP, w4, fL, mQ, w5 int32
	var mR, w6, fM, mS, cm, cn, f, mT, fN, w7, w8, w9, ec, bG, fO, V int32
	var fP, mU, xa, bH, xb, co, aH, xc, fQ, mV, fR, xd, xe, mW, xf, fS int32
	var mX, xg, mY, xh, fT, mZ, W, fU, m0, xi, bI, xj, cp, aI, xk, fV int32
	var m1, fW, xl, xm, m2, xn, fX, m3, xo, m4, xp, fY, m5, fZ, f0, X int32
	var f1, m6, xq, bJ, xr, cq, aJ, xs, f2, m7, f3, xt, xu, m8, xv, f4 int32
	var m9, xw, na, xx, f5, nb, Y, f6, nc, xy, bK, xz, cr, aK, xA, f7 int32
	var nd, f8, xB, xC, ne, xD, f9, nf, xE, ng, xF, ga, nh, bL, ni, gb int32
	var xG, xH, xI, ed, nj, Z, gc, nk, xJ, bM, xK, cs, aL, xL, gd, nl int32
	var ge, xM, xN, nm, xO, gf, nn, xP, no, xQ, gg, np, bN, ct, nq, gh int32
	var xR, xS, xT, ee, OU, OV, nr, xU, H, ef, gi, xV, ns, OW, aa, gj int32
	var nt, xW, bO, xX, cu, aM, xY, gk, nu, gl, xZ, x0, nv, x1, gm, nw int32
	var x2, nx, x3, gn, ny, bP, nz, gp, x4, x5, x6, eg, cv, aN, OX, x7 int32
	var OY, x8, ab, gq, nA, x9, bQ, ya, cw, aO, yb, gr, nB, gs, yc, yd int32
	var nC, ye, gt, nD, yf, nE, yg, gu, nF, gv, ac, gw, nG, yh, bR, yi int32
	var cx, aP, yj, gx, nH, gy, yk, yl, nI, ym, gz, nJ, yn, nK, yo, gA int32
	var nL, ad, gB, nM, yp, bS, yq, cy, aQ, yr, gC, nN, gD, ys, yt, nO int32
	var yu, gE, nP, yv, nQ, yw, gF, nR, ae, gG, nS, yx, bT, yy, cz, aR int32
	var yz, gH, nT, gI, yA, yB, nU, yC, gJ, nV, yD, nW, yE, gK, nX, gL int32
	var af, gM, nY, yF, bU, yG, cA, aS, yH, gN, nZ, gO, yI, yJ, n0, yK int32
	var gP, n1, yL, n2, yM, gQ, n3, ag, gR, n4, yN, bV, yO, cB, aT, yP int32
	var gS, n5, gT, yQ, yR, n6, yS, gU, n7, yT, n8, yU, gV, n9, bW, oa int32
	var gW, yV, yW, yX, eh, yY, ob, yZ, OZ, y0, oc, y1, y2, O0, gX, y3 int32
	var y4, od, ei, y5, O1, y6, oe, of, O2, y7, y8, y9, O3, O4, O5, gY int32
	var og, gZ, oh, oi, oj, O6, O7, O8, O9, g0, g1, ok, za, zb, Pa, zc int32
	var Pb, Pc, Pd, g2, g3, ol, zd, ze, Pe, zf, Pf, Pg, Ph, g4, om, g5 int32
	var on, oo, op, Pi, Pj, Pk, Pl, g6, g7, oq, zg, zh, Pm, zi, Pn, Po int32
	var Pp, g8, g9, or, zj, zk, Pq, zl, Pr, Ps, Pt, ha, os, hb, ot, ou int32
	var ov, Pu, Pv, Pw, Px, hc, hd, ow, zm, zn, Py, zo, Pz, PA, PB, he int32
	var hf, ox, zp, zq, PC, zr, PD, PE, PF, hg, oy, hh, oz, oA, oB, PG int32
	var PH, PI, PJ, hi, hj, oC, zs, zt, PK, zu, PL, PM, PN, hk, hl, oD int32
	var zv, zw, PO, zx, PP, PQ, PR, hm, oE, hn, oF, oG, oH, PS, PT, PU int32
	var PV, ho, hp, oI, zy, zz, PW, zA, PX, PY, PZ, hq, hr, oJ, zB, zC int32
	var P0, zD, P1, P2, P3, hs, oK, ht, oL, oM, oN, P4, P5, P6, P7, hu int32
	var hv, oO, zE, zF, P8, zG, P9, Qa, Qb, hw, hx, oP, zH, zI, Qc, zJ int32
	var Qd, Qe, Qf, hy, oQ, hz, oR, oS, oT, Qg, Qh, Qi, Qj, hA, hB, oU int32
	var zK, zL, Qk, zM, Ql, Qm, Qn, hC, hD, oV, zN, zO, Qo, zP, Qp, hE int32
	var hF, oW, zQ, zR, Qq, zS, zT, Qr, oX, aU, oY, hG, zU, zV, zW, ej int32
	var zX, Qs, zY, Qt, Qu, oZ, Qv, ek, el, Qw, zZ, Qx, Qy, Qz, aV, QA int32
	var QB, e, z0, z1, z2, QC, o0, z3, em, z4, z5, o1, hH, o2, o3, z6 int32
	var z7, o4, z8, z9, Aa, Ab, Ac, Ad, QD, Ae, QE, Af, Ag, Ah, Ai, au int32
	var o5, Aj, QF, QG, aW, o6, QH, QI, o7, o8, Ak, QJ, Al, Am, An, o9 int32
	var pa, QK, pb, Ao, hI, Ap, i, Aq, Ar, QL, QM, pc, As, pd, pe, G int32
	var pf, pg, ph, At, r, Au, hJ, hK, QN, L, pi, pj, pk, y, hL, hM int32
	var Av, cC, pl, Aw, QO, pm, cD, aX, Ax, hN, pn, Ay, Az, AA, AB, po int32
	var AC, hO, pp, AD, pq, hP, pr, hQ, hR, AE, cE, ps, AF, QP, pt, cF int32
	var aY, AG, hS, pu, AH, AI, AJ, AK, pv, AL, hT, pw, AM, px, hU, py int32
	var l, hV, hW, AN, cG, pz, AO, QQ, pA, cH, aZ, AP, hX, pB, AQ, AR int32
	var AS, AT, pC, AU, hY, pD, AV, pE, hZ, pF, h0, h1, AW, cI, pG, AX int32
	var QR, pH, cJ, a0, AY, h2, pI, AZ, A0, A1, A2, pJ, A3, h3, pK, A4 int32
	var pL, h4, pM, h5, h6, A5, cK, pN, A6, QS, pO, cL, a1, A7, h7, pP int32
	var A8, A9, Ba, Bb, pQ, Bc, h8, pR, Bd, pS, h9, pT, g, Be, ia, bX int32
	var Bf, Bg, ib, pU, Bh, ic, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, en, Bq int32
	var Br, bY, id, ah, ie, ig, Bs, cM, pV, Bt, QT, pW, cN, a2, Bu, ih int32
	var pX, Bv, Bw, Bx, By, pY, Bz, ii, pZ, BA, p0, ij, p1, ai, ik, il int32
	var BB, cO, p2, BC, QU, p3, cP, a3, BD, im, p4, BE, BF, BG, BH, p5 int32
	var BI, in, p6, BJ, p7, io, p8, ip, iq, aj, ir, is, BK, cQ, p9, BL int32
	var QV, qa, cR, a4, BM, it, qb, BN, BO, BP, BQ, qc, BR, iu, qd, BS int32
	var qe, iv, qf, ak, iw, ix, BT, cS, qg, BU, QW, qh, cT, a5, BV, iy int32
	var qi, BW, BX, BY, BZ, qj, B0, iz, qk, B1, ql, iA, qm, bZ, B2, iB int32
	var b0, B3, B4, iC, qn, B5, iD, B6, B7, B8, B9, Ca, Cb, Cc, Cd, eo int32
	var Ce, Cf, qo, al, iE, iF, Cg, cU, qp, Ch, QX, qq, cV, a6, Ci, iG int32
	var qr, Cj, Ck, Cl, Cm, qs, Cn, iH, qt, Co, qu, iI, qv, b1, av, Cp int32
	var iJ, b2, Cq, Cr, iK, qw, Cs, iL, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA int32
	var ep, CB, CC, QY, QZ, qx, CD, I, b3, eq, CE, CF, qy, Q0, am, iM int32
	var iN, CG, cW, qz, CH, Q1, qA, cX, a7, CI, iO, qB, CJ, CK, CL, CM int32
	var qC, CN, iP, qD, CO, qE, iQ, qF, b4, CP, iR, b5, CQ, CR, iS, qG int32
	var CS, iT, CT, CU, CV, CW, CX, CY, CZ, C0, er, C1, C2, cY, a8, Q2 int32
	var C3, Q3, C4, an, iU, iV, C5, cZ, qH, C6, Q4, qI, c0, a9, C7, iW int32
	var qJ, C8, C9, Da, Db, qK, Dc, iX, qL, Dd, qM, iY, qN, iZ, ao, i0 int32
	var i1, De, c1, qO, Df, Q5, qP, c2, ba, Dg, i2, qQ, Dh, Di, Dj, Dk int32
	var qR, Dl, i3, qS, Dm, qT, i4, qU, ap, i5, i6, Dn, c3, qV, Do, Q6 int32
	var qW, c4, bb, Dp, i7, qX, Dq, Dr, Ds, Dt, qY, Du, i8, qZ, Dv, q0 int32
	var i9, q1, aq, ja, jb, Dw, c5, q2, Dx, Q7, q3, c6, bc, Dy, jc, q4 int32
	var Dz, DA, DB, DC, q5, DD, jd, q6, DE, q7, je, q8, jf, ar, jg, jh int32
	var DF, c7, q9, DG, Q8, ra, c8, bd, DH, ji, rb, DI, DJ, DK, DL, rc int32
	var DM, jj, rd, DN, re, jk, rf, as, jl, jm, DO, c9, rg, DP, Q9, rh int32
	var da, be, DQ, jn, ri, DR, DS, DT, DU, rj, DV, jo, rk, DW, rl, jp int32
	var rm, b6, DX, jq, b7, DY, DZ, jr, rn, D0, js, D1, D2, D3, D4, D5 int32
	var D6, D7, D8, es, D9, Ea, Eb, ro, Ec, Ra, Ed, rp, Ee, Ef, Rb, jt int32
	var Eg, Eh, rq, et, Ei, Rc, Ej, rr, rs, Rd, Ek, El, Em, Re, Rf, Rg int32
	var ju, rt, jv, En, Eo, Rh, Ep, Ri, Rj, Rk, jw, jx, ru, Eq, Er, Rl int32
	var Es, Rm, Rn, Ro, jy, rv, jz, rw, rx, ry, Rp, Rq, Rr, Rs, jA, jB int32
	var rz, Et, Eu, Rt, Ev, Ru, Rv, Rw, jC, jD, rA, Ew, Ex, Rx, Ey, Ry int32
	var Rz, RA, jE, rB, jF, rC, rD, rE, RB, RC, RD, RE, jG, jH, rF, Ez int32
	var EA, RF, EB, RG, RH, RI, jI, jJ, rG, EC, ED, RJ, EE, RK, RL, RM int32
	var jK, rH, jL, rI, rJ, rK, RN, RO, RP, RQ, jM, jN, rL, EF, EG, RR int32
	var EH, RS, jO, rM, jP, EI, EJ, RT, EK, EL, RU, rN, bf, EM, jQ, b8 int32
	var EN, EO, jR, rO, EP, jS, EQ, ER, ES, ET, EU, EV, EW, EX, eu, EY int32
	var EZ, E0, RV, E1, RW, RX, rP, RY, ev, ew, RZ, E2, R0, R1, R2, R3 int32
	var E3, R4, z, R5, R6, R7, R8, E4, E5, R9, Sa, E6, E7, rQ, Sb, E8 int32
	var rR, rS, rT, E9, Fa, Fb, rU, Fc, Fd, rV, rW, Fe, Ff, Fg, rX, Fh int32
	var Fi, rY, Fj, Fk, jT, rZ, Sc, db, Fl, jU, jV, r0, r1, jW, dc, r2 int32
	var r3, r4, Fm, Fn, Sd, Fo, Fp, Fq, Fr, Se, Fs, Ft, r5, Fu, Sf, Sg int32
	var r6, Fv, Fw, r7, Sh, dd, Fx, jX, jY, r8, r9, jZ, de, sa, sb, sc int32
	var Fy, Fz, Si, FA, FB, FC, FD, Sj, FE, FF, sd, FG, Sk, Sl, FH, FI int32
	var Sm, se, sf, FJ, FK, FL, sg, FM, FN, sh, si, FO, FP, FQ, sj, FR int32
	var FS, Sn, So, Sp, Sq, Sr, FT, ex, ey, Ss, FU, St, FV, FW, FX, s int32
	var FY, Su, Sv, Sw, B, sk, j0, FZ, sl, df, F0, F1, Sx, sm, sn, j1 int32
	var so, j2, Sy, ez, Sz, SA, b9, F2, SB, F3, F4, dg, eA, eB, sp, sq int32
	var sr, ss, j3, eC, j4, aw, j5, F5, F6, F7, F8, j6, j7, dh, j8, j9 int32
	var SC, F9, Ga, SD, Gb, SE, Gc, st, su, Gd, Ge, SF, Gf, SG, Gg, sv int32
	var sw, sx, sy, di, eD, ka, Gh, Gi, sz, sA, eE, eF, SH, sB, Gj, SI int32
	var Gk, SJ, Gl, Gm, Gn, eG, Go, Gp, sC, eH, sD, eI, SK, sE, Gq, SL int32
	var Gr, SM, Gs, Gt, Gu, sF, SN, SO, SP, eJ, SQ, Gv, sG, kb, eK, sH int32
	var Gw, sI, eL, SR, SS, ST, Gx, Gy, SU, o, SV, kc, kd, Gz, GA, SW int32
	var GB, GC, GD, GE, GF, GG, GH, sJ, GI, GJ, GK, GL, sK, SX, SY, bg int32
	var bh, GM, SZ, GN, S0, GO, S1, GP, S2, GQ, S3, GR, S4, GS, S5, GT int32
	var S6, GU, S7, S8, S9, Ta, Tb, Tc, Td, Te, GV, ke, kf, kg, GW, GX int32
	var Tf, kh, GY, ki, GZ, dj, G1, Tg, G2, G3, Th, G4, G5, Ti, G6, G7 int32
	var G8, Tj, kj, G9, Tk, Ha, Tl, Hb, Tm, Hc, Tn, Hd, To, Tp, Tq, Tr int32
	var Ts, Tt, Tu, Tv, He, Hf, sL, bi, sM, sN, kk, sO, kl, sP, sQ, Hg int32
	var Hh, Hi, Hj, Tw, Hk, sR, sS, km, sT, sU, sV, sW, Hl, Hm, Hn, Ho int32
	var Tx, sX, Ty, ca, Tz, sY, sZ, s0, s1, Hp, Hq, Hr, kn, s2, Hs, ko int32
	var Ht, kp, Hu, Hv, Hw, TA, Hx, dk, Hy, TB, Hz, HA, TC, HB, HC, TD int32
	var HD, TE, HE, TF, HF, TG, HG, TH, TI, TJ, TK, TL, TM, TN, TO, TP int32
	var TQ, dl, HH, dm, s3, s4, s5, eM, s6, s7, s8, N, s9, HI, HJ, HK int32
	var HL, TR, HM, HN, HO, HP, TS, kq, TT, HQ, TU, TV, TW, HR, TX, TY int32
	var TZ, T0, HS, HT, bj, HU, T1, HV, HW, T2, HX, HY, T3, HZ, H0, T4 int32
	var H1, T5, H2, T6, H3, T7, H4, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug int32
	var H5, kr, H6, H7, H8, eN, H9, Ia, Ib, Uh, Ic, Ui, Uj, Uk, Id, Ie int32
	var If, Ig, Ih, Ii, Ij, ta, Ik, Il, Im, In, tb, Ul, Um, bk, bl, Io int32
	var Un, Ip, Uo, Iq, Up, Ir, Uq, Is, Ur, It, Us, Iu, Ut, Iv, Uu, Iw int32
	var Uv, Uw, Ux, Uy, Uz, UA, UB, UC, Ix, ks, kt, ku, Iy, Iz, UD, kv int32
	var IA, kw, IB, dn, IC, UE, ID, IE, UF, IF, IG, UG, IH, II, IJ, UH int32
	var kx, IK, UI, IL, UJ, IM, UK, IN, UL, IO, UM, UN, UO, UP, UQ, UR int32
	var US, UT, IP, IQ, do, UU, IR, IS, IT, IU, ky, dp, J, UV, tc, td int32
	var te, tf, IV, IW, tg, IX, UW, UX, UY, UZ, U0, U1, U2, U3, U4, U5 int32
	var U6, U7, U8, U9, Va, Vb, Vc, IY, IZ, Vd, dq, I0, dr, th, ti, tj int32
	var eO, tk, tl, tm, O, tn, I1, I2, I3, I4, Ve, I5, I6, I7, I8, Vf int32
	var kz, Vg, I9, Vh, Vi, Vj, Ja, Vk, Vl, Vm, Vn, Jb, Jc, bm, Jd, Vo int32
	var Je, Jf, Vp, Jg, Jh, Vq, Ji, Jj, Vr, Jk, Vs, Jl, Vt, Jm, Vu, Jn int32
	var Vv, Vw, Vx, Vy, Vz, VA, VB, VC, VD, VE, ds, VF, ax, VG, VH, VI int32
	var eP, Jo, VJ, VK, VL, Jp, Jq, VM, VN, VO, VP, dt, VQ, VR, eQ, eR int32
	var VS, Jr, VT, A int32
	var kA, kB, to, tp, VU, Js, tq, tr, VV, Jt, kC, ts, tt, VW, Ju, tu int64
	var tv, VX, Jv, tw, tx, VY, Jw, Jx, ty, P, Jy, Jz, bn, JA, JB, JC int64
	var JD, JE, JF, JG, JH, JI, JJ, JK, JL, JM, JN, bo, JO, JP, JQ, JR int64
	var JS, JT, JU, tz, tA, VZ, JV, tB, tC, V0, JW, tD, tE, V1, JX, tF int64
	var tG, V2, JY, JZ, tH, Q, J0, J1, bp, J2, J3, J4, J5, J6, J7, J8 int64
	var J9, Ka, Kb, Kc, Kd, Ke, Kf, bq, Kg, Kh, Ki, Kj, Kk, Kl, Km, tI int64
	var tJ, tK, V3, Kn, Ko, tL, R, Kp, Kq, br, Kr, Ks, Kt, Ku, Kv, Kw int64
	var Kx, Ky, Kz, KA, KB, KC, KD, KE, bs, KF, KG, KH, KI, KJ, KK, KL int64
	var tM, tN, tO, V4, KM, KN, tP, S, KO, KP, bt, KQ, KR, KS, KT, KU int64
	var KV, KW, KX, KY, KZ, K0, K1, K2, K3, bu, K4, K5, K6, K7, K8, K9 int64
	var La, tQ, tR, tS, V5, Lb, tT, tU, V6, Lc, tV, tW, V7, Ld, tX, tY int64
	var V8, Le, tZ, t0, V9, Lf, t1, t2, Wa, Lg, Lh, t3, T, Li, Lj, bv int64
	var Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, bw, Ly int64
	var Lz, LA, LB, LC, LD, LE, t4, LF, t5, U, LG, LH, bx, LI, LJ, LK int64
	var LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, by, LW, LX, LY, LZ int64
	var L0, L3, L4, kD, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Mf, Mi, Ml, Mo, Mr, Mu, Mx, MA, MW, MZ, M5, M9, Nc, Ny, NB, NF
	_, _, _, _, _, _, _, _ = NJ, NM, NP, NS, NV, OL, QF, Vc
	p = 0
	L6 = m.G0
	v = L6 - 432
	m.G0 = v
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if du == 42 {
		goto bL
	}
	if du == 95 {
		goto x
	}
	if du == 36 {
		goto bM
	}
	FW = 255
	if base.B2i32(25 < uint32((du&223-65)&FW))&base.B2i32(12 <= uint32((du-46)&FW)) != 0 {
		A = p
		goto b
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((FX-46)&255) < 12 {
		goto x
	}
	if 25 < uint32((FX&-33-65)&255) {
		A = p
		goto b
	}
x:
	s = v + 132
	FY = 0
	base.MemoryFill(m, s, FY, int32(300))
	Su = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if Su == FY {
		goto bN
	}
bO:
	SU = m.G0
	o = SU - 16
	m.G0 = o
	SV = *(*int32)(unsafe.Add(a, uint32(s)))
	if SV == 0 {
		goto bP
	}
bQ:
	kc = l0
	kd = p
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kd) <= 7 {
		goto bS
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	GD = 8
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	GF = 16
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	GH = 24
	sJ = GB | (GC<<(uint(GD)%32) | GE<<(uint(GF)%32) | GG<<(uint(GH)%32))
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	sK = GI | (GJ<<(uint(GD)%32) | GK<<(uint(GF)%32) | GL<<(uint(GH)%32))
	if sJ|sK == 0 {
		goto y
	}
	SX = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if sK != SX {
		goto y
	}
	SY = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if sJ == SY {
		goto z
	}
y:
	*(*int32)(unsafe.Add(a, uint32(s)+272)) = sJ
	*(*int32)(unsafe.Add(a, uint32(s)+268)) = sK
	bg = 1
	bh = 508
	GM = GB << (uint(bg) % 32) & bh
	SZ = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[14])))
	GN = GC << (uint(bg) % 32) & bh
	S0 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[15])))
	GO = GE << (uint(bg) % 32) & bh
	S1 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[16])))
	GP = GG << (uint(bg) % 32) & bh
	S2 = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[17])))
	GQ = GI << (uint(bg) % 32) & bh
	S3 = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[18])))
	GR = GJ << (uint(bg) % 32) & bh
	S4 = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[19])))
	GS = GK << (uint(bg) % 32) & bh
	S5 = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[20])))
	GT = GL << (uint(bg) % 32) & bh
	S6 = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[21])))
	GU = SZ | (S0 | (S1 | (S2 | (S3 | (S4 | (S5 | S6))))))
	S7 = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[22])))
	S8 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[23])))
	S9 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[24])))
	Ta = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[25])))
	Tb = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[26])))
	Tc = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[27])))
	Td = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[28])))
	Te = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[29])))
	GV = S7 | (S8 | (S9 | (Ta | (Tb | (Tc | (Td | Te))))))
	ke = -16
	kf = v + 208
	kg = v + 396
	GW = 0
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ke == 0 {
		goto z
	}
	GX = -64
	Tf = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+uint32(_consts[30]))))
	kh = GW + Tf
	GY = 28 - kh
	ki = int32(int64(int32(uint32(GV)>>(uint(GY)%32))) | int64(GV<<(uint(kh)%32)))
	GZ = 12
	dj = 508
	G1 = int32(uint32(ki)>>(uint(GZ)%32)) & dj
	Tg = *(*int32)(unsafe.Add(a, uint32(G1)+uint32(_consts[31])))
	G2 = 19
	G3 = int32(uint32(ki)>>(uint(G2)%32)) & dj
	Th = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[32])))
	G4 = 5
	G5 = int32(uint32(ki)>>(uint(G4)%32)) & dj
	Ti = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[33])))
	G6 = 127
	G7 = 2
	G8 = ki & G6 << (uint(G7) % 32)
	Tj = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[34])))
	kj = int32(int64(GU<<(uint(kh)%32)) | int64(int32(uint32(GU)>>(uint(GY)%32))))
	G9 = int32(uint32(kj)>>(uint(G2)%32)) & dj
	Tk = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[35])))
	Ha = int32(uint32(kj)>>(uint(GZ)%32)) & dj
	Tl = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[36])))
	Hb = int32(uint32(kj)>>(uint(G4)%32)) & dj
	Tm = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[37])))
	Hc = kj & G6 << (uint(G7) % 32)
	Tn = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[38])))
	Hd = Tg | Th | Ti | Tj | Tk | Tl | Tm | Tn
	*(*int32)(unsafe.Add(a, uint32(kf+GX))) = Hd
	*(*int32)(unsafe.Add(a, uint32(kg+GX))) = Hd
	To = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[39])))
	Tp = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[40])))
	Tq = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[41])))
	Tr = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[42])))
	Ts = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[43])))
	Tt = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[44])))
	Tu = *(*int32)(unsafe.Add(a, uint32(G1)+uint32(_consts[45])))
	Tv = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[46])))
	He = To | (Tp | (Tq | (Tr | (Ts | (Tt | (Tu | Tv))))))
	*(*int32)(unsafe.Add(a, uint32(kf))) = He
	*(*int32)(unsafe.Add(a, uint32(kg))) = He
	Hf = 4
	ke = ke + 1
	kf = kf + Hf
	kg = kg - Hf
	GW = kh
	goto bT
b:
	m.G0 = v + 432
	m.StepsLeft = b
	return A
bL:
	A = p
	goto b
bM:
	L8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch L8 - 49 {
	case 0:
		goto bU
	case 1:
	default:
		A = p
		goto b
	case 4:
		goto bV
	case 5:
		goto bW
	}
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if R2 == 0 {
		A = p
		goto b
	}
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if R3 != 36 {
		A = p
		goto b
	}
	E3 = 0
	base.MemoryFill(m, v, E3, int32(124))
	R4 = m.G0
	z = R4 - 416
	m.G0 = z
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(E3)
	R5 = 12330
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(R5)
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R6 != 42 {
		goto A
	}
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if R7 != 48 {
		goto A
	}
	R8 = 49
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(R8)
A:
	m.StepsLeft = b - 1
	E4 = Fn2057(m, l0, l1, v, 124, 16)
	a = m.M
	b = m.StepsLeft
	Wf = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(z)+320)) = Wf
	Wg = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(z)+328)) = Wg
	Wh = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(z)+336)) = Wh
	Wi = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(z)+342)) = Wi
	if E4 != 0 {
		goto bX
	}
	E6 = 9393416
bY:
	E7 = *(*int32)(unsafe.Add(a, _consts[51]))
	rQ = z + 350
	base.MemoryFill(m, rQ, int32(85), int32(62))
	Sb = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+412)) = uint8(Sb)
	E8 = z + 320
	m.StepsLeft = b - 1
	rR = Fn2057(m, 8388608, E8, rQ, 61, 1)
	a = m.M
	b = m.StepsLeft
	if rQ != rR {
		rY = p
		goto B
	}
	rS = rR
	rT = E8
	E9 = 29
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(rS))))
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(rT))))
	if Fa == Fb {
		goto b0
	}
	Fd = Fa - Fb
b1:
	if Fd != 0 {
		rY = p
		goto B
	}
	rV = rR + 29
	rW = E6
	Fe = 34
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(rV))))
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(rW))))
	if Ff == Fg {
		goto b3
	}
	Fi = Ff - Fg
b4:
	rY = base.B2i32(Fi == 0)
B:
	Fj = 8669093
	Fk = z + 240
	jT = z + 160
	rZ = 0
	Sc = m.G0
	db = Sc - 16
	Fl = Fj
	jU = rZ
	jV = rZ
	r0 = rZ
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jU != 18 {
		goto b6
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(jT)))
	r6 = 65536
	*(*int32)(unsafe.Add(a, uint32(jT))) = Sg ^ (r6-(jV&65535|int32(uint32(jV)>>16)))&(r6&(r0<<9))&r6
	Fv = 8669093
	Fw = z + 80
	r7 = 0
	Sh = m.G0
	dd = Sh - 16
	Fx = Fv
	jX = r7
	jY = r7
	r8 = r7
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jX != 18 {
		goto b8
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(z)))
	FH = 65536
	*(*int32)(unsafe.Add(a, uint32(z))) = Sl ^ (FH-(jY&65535|int32(uint32(jY)>>16)))&(131072&(r8<<9))&FH
	FI = *(*int32)(unsafe.Add(a, uint32(z)+160))
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = FI ^ 65536
	if base.B2i32(rY == 0)|base.B2i32(FI != -610444868) != 0 {
		goto f
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(z)+148))
	if Sm != 859059456 {
		goto f
	}
	se = Fk
	sf = Fw
	FJ = 72
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(se))))
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(sf))))
	if FK == FL {
		goto ca
	}
	FN = FK - FL
cb:
	if FN != 0 {
		goto f
	}
	sh = jT
	si = z
	FO = 72
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(sh))))
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(si))))
	if FP == FQ {
		goto cd
	}
	FS = FP - FQ
ce:
	*(*int32)(unsafe.Add(a, _consts[51])) = E7
	if FS != 0 {
		goto C
	}
	FT = E4
cf:
	m.G0 = z + 416
	if FT != 0 {
		goto cg
	}
	FV = p
ch:
	base.MemoryFill(m, v, int32(0), int32(124))
	A = FV
	goto b
bV:
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Qz != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	aV = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	QA = m.ExcPending
	if QA != 0 {
		goto a
	}
	QB = m.G0
	e = QB - 416
	m.G0 = e
	z0 = 5000
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z1 != 36 {
		goto ci
	}
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z2 != 53 {
		goto cj
	}
	QC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	o0 = 36 - QC
D:
	if o0 != 0 {
		goto ck
	}
	z3 = 3
cl:
	em = l1 + z3
	z4 = 9392165
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if z5 == 0 {
		goto cm
	}
	o1 = em + 1
	hH = z4
	o2 = 6
	o3 = z5
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z6 = 0
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	if base.B2i32(o2 == z6)|(base.B2i32(o3 != z7)|base.B2i32(z7 == z6)) != 0 {
		Aa = hH
		Ab = o3
		goto co
	}
	o4 = 1
	z8 = hH + o4
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(o1))))
	if z9 != 0 {
		o1 = o1 + o4
		hH = z8
		o2 = o2 - o4
		o3 = z9
		goto cn
	}
	Aa = z8
	Ab = 0
co:
	Ac = Aa
	Ad = Ab
cp:
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(Ac))))
	if Ad-QD != 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	Ae = Fn10579(m, em+7, e+180, 10)
	a = m.M
	b = m.StepsLeft
	QE = m.ExcPending
	if QE != 0 {
		goto a
	}
	Af = *(*int32)(unsafe.Add(a, uint32(e)+180))
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(Af))))
	if Ag == 36 {
		goto cr
	}
	Ah = em
	Ai = z0
cs:
	au = Ah
	o5 = Ai
	Aj = base.B2i32(Ag == 36)
ct:
	QF = 8708082
	QG = m.G0
	aW = QG - 32
	m.G0 = aW
	o6 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if o6 != 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	QI = Fn10588(m, au, base.I32_extend8_s(o6))
	a = m.M
	b = m.StepsLeft
	hI = QI
g:
	m.G0 = aW + 32
	Ap = hI - au
	m.StepsLeft = b - 1
	i = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	if l0&3 != 0 {
		goto cw
	}
	G = l0
	pf = e
	pg = p
	ph = p
	At = p
cx:
	if uint32(Ap) < 16 {
		goto cy
	}
	r = 16
cz:
	Au = au & 3
	if Au != 0 {
		goto cA
	}
	L = au
	pi = pf
	pj = p
	pk = p
cB:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	y = e + 180
	hL = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hL != 0 {
		goto cC
	}
	cD = G
	aX = i
cD:
	if 64 <= uint32(aX) {
		goto cE
	}
	AB = cD
	po = aX
cF:
	if po != 0 {
		AC = AB
		hO = po
		goto E
	}
cG:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hQ != 0 {
		goto cH
	}
	cF = L
	aY = r
cI:
	if 64 <= uint32(aY) {
		goto cJ
	}
	AK = cF
	pv = aY
cK:
	if pv != 0 {
		AL = AK
		hT = pv
		goto F
	}
cL:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	l = e + 8
	hV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if hV != 0 {
		goto cM
	}
	cH = G
	aZ = i
cN:
	if 64 <= uint32(aZ) {
		goto cO
	}
	AT = cH
	pC = aZ
cP:
	if pC != 0 {
		AU = AT
		hY = pC
		goto G
	}
cQ:
	h0 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h0 != 0 {
		goto cR
	}
	cJ = L
	a0 = r
cS:
	if 64 <= uint32(a0) {
		goto cT
	}
	A2 = cJ
	pJ = a0
cU:
	if pJ != 0 {
		A3 = A2
		h3 = pJ
		goto H
	}
cV:
	h5 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h5 != 0 {
		goto cW
	}
	cL = G
	a1 = i
cX:
	if 64 <= uint32(a1) {
		goto cY
	}
	Bb = cL
	pQ = a1
cZ:
	if pQ != 0 {
		Bc = Bb
		h8 = pQ
		goto I
	}
c0:
	g = e + 384
	Be = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(l)+40))
	bX = Be + ia
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bX
	Bf = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if uint32(bX) < uint32(Be) {
		goto c1
	}
	ib = Bf
c2:
	pU = e + 52
	Bh = 56
	if uint32(ia) < uint32(Bh) {
		goto c3
	}
	ic = 120
c4:
	Bi = ic - ia
	if Bi != 0 {
		goto c5
	}
c6:
	Bj = pU + ic
	Bk = 5
	Bl = 65280
	Bm = 11
	Bn = 16711680
	*(*int32)(unsafe.Add(a, uint32(Bj)+4)) = int32(uint32(bX)>>21)&255 | (int32(uint32(bX)>>(uint(Bk)%32))&Bl | (bX<<(uint(Bm)%32)&Bn | bX<<27))
	Bo = ib << 3
	Bp = 24
	*(*int32)(unsafe.Add(a, uint32(Bj))) = int32(uint32(ib)>>(uint(Bk)%32))&Bl | (ib<<(uint(Bm)%32)&Bn | (Bo|int32(uint32(bX)>>29))<<(uint(Bp)%32)) | int32(uint32(Bo)>>(uint(Bp)%32))
	m.StepsLeft = b - 1
	Fn2052(m, pU, ic+8, l)
	a = m.M
	b = m.StepsLeft
	en = 0
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if en != 32 {
		goto c8
	}
	bY = i
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 33 <= uint32(bY) {
		goto da
	}
	ai = e + 180
	ik = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if ik != 0 {
		goto db
	}
	cP = g
	a3 = bY
dc:
	if 64 <= uint32(a3) {
		goto dd
	}
	BH = cP
	p5 = a3
de:
	if p5 != 0 {
		BI = BH
		in = p5
		goto J
	}
df:
	ip = i
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ip != 0 {
		goto dh
	}
	bZ = e + 180
	B2 = *(*int32)(unsafe.Add(a, uint32(bZ)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(bZ)+40))
	b0 = B2 + iB
	*(*int32)(unsafe.Add(a, uint32(bZ)+32)) = b0
	B3 = *(*int32)(unsafe.Add(a, uint32(bZ)+36))
	if uint32(b0) < uint32(B2) {
		goto di
	}
	iC = B3
dj:
	qn = e + 224
	B5 = 56
	if uint32(iB) < uint32(B5) {
		goto dk
	}
	iD = 120
dl:
	B6 = iD - iB
	if B6 != 0 {
		goto dm
	}
dn:
	B7 = qn + iD
	B8 = 5
	B9 = 65280
	Ca = 11
	Cb = 16711680
	*(*int32)(unsafe.Add(a, uint32(B7)+4)) = int32(uint32(b0)>>21)&255 | (int32(uint32(b0)>>(uint(B8)%32))&B9 | (b0<<(uint(Ca)%32)&Cb | b0<<27))
	Cc = iC << 3
	Cd = 24
	*(*int32)(unsafe.Add(a, uint32(B7))) = int32(uint32(iC)>>(uint(B8)%32))&B9 | (iC<<(uint(Ca)%32)&Cb | (Cc|int32(uint32(b0)>>29))<<(uint(Cd)%32)) | int32(uint32(Cc)>>(uint(Cd)%32))
	m.StepsLeft = b - 1
	Fn2052(m, qn, iD+8, bZ)
	a = m.M
	b = m.StepsLeft
	eo = 0
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo != 32 {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	qo = i
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qo != 0 {
		goto dr
	}
	b1 = e + 8
	av = e + 352
	Cp = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	iJ = *(*int32)(unsafe.Add(a, uint32(b1)+40))
	b2 = Cp + iJ
	*(*int32)(unsafe.Add(a, uint32(b1)+32)) = b2
	Cq = *(*int32)(unsafe.Add(a, uint32(b1)+36))
	if uint32(b2) < uint32(Cp) {
		goto ds
	}
	iK = Cq
dt:
	qw = e + 52
	Cs = 56
	if uint32(iJ) < uint32(Cs) {
		goto du
	}
	iL = 120
dv:
	Ct = iL - iJ
	if Ct != 0 {
		goto dw
	}
dx:
	Cu = qw + iL
	Cv = 5
	Cw = 65280
	Cx = 11
	Cy = 16711680
	*(*int32)(unsafe.Add(a, uint32(Cu)+4)) = int32(uint32(b2)>>21)&255 | (int32(uint32(b2)>>(uint(Cv)%32))&Cw | (b2<<(uint(Cx)%32)&Cy | b2<<27))
	Cz = iK << 3
	CA = 24
	*(*int32)(unsafe.Add(a, uint32(Cu))) = int32(uint32(iK)>>(uint(Cv)%32))&Cw | (iK<<(uint(Cx)%32)&Cy | (Cz|int32(uint32(b2)>>29))<<(uint(CA)%32)) | int32(uint32(Cz)>>(uint(CA)%32))
	m.StepsLeft = b - 1
	Fn2052(m, qw, iL+8, b1)
	a = m.M
	b = m.StepsLeft
	ep = 0
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep != 32 {
		goto dz
	}
	if 32769 <= uint32(i) {
		goto dA
	}
	qx = pi - (i+15)&-16
	m.G0 = qx
	CD = qx
	I = qx
dB:
	b3 = I
	eq = i
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32 <= uint32(eq) {
		goto dD
	}
	if eq != 0 {
		goto dE
	}
dF:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	CF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = CF
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	qy = CF
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(qy) < uint32(Q0+16) {
		goto dH
	}
	b4 = e + 8
	CP = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	iR = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	b5 = CP + iR
	*(*int32)(unsafe.Add(a, uint32(b4)+32)) = b5
	CQ = *(*int32)(unsafe.Add(a, uint32(b4)+36))
	if uint32(b5) < uint32(CP) {
		goto dI
	}
	iS = CQ
dJ:
	qG = e + 52
	CS = 56
	if uint32(iR) < uint32(CS) {
		goto dK
	}
	iT = 120
dL:
	CT = iT - iR
	if CT != 0 {
		goto dM
	}
dN:
	CU = qG + iT
	CV = 5
	CW = 65280
	CX = 11
	CY = 16711680
	*(*int32)(unsafe.Add(a, uint32(CU)+4)) = int32(uint32(b5)>>21)&255 | (int32(uint32(b5)>>(uint(CV)%32))&CW | (b5<<(uint(CX)%32)&CY | b5<<27))
	CZ = iS << 3
	C0 = 24
	*(*int32)(unsafe.Add(a, uint32(CU))) = int32(uint32(iS)>>(uint(CV)%32))&CW | (iS<<(uint(CX)%32)&CY | (CZ|int32(uint32(b5)>>29))<<(uint(C0)%32)) | int32(uint32(CZ)>>(uint(C0)%32))
	m.StepsLeft = b - 1
	Fn2052(m, qG, iT+8, b4)
	a = m.M
	b = m.StepsLeft
	er = 0
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er != 32 {
		goto dP
	}
	cY = CD - (r+15)&-16
	m.G0 = cY
	if r != 0 {
		goto dQ
	}
dR:
	a8 = 0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 != o5 {
		goto dT
	}
	Eb = 9392161
	ro = 123
	m.StepsLeft = b - 1
	Ec = Fn10596(m, Eb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ra = Fn10599(m, aV, Eb, ro)
	a = m.M
	b = m.StepsLeft
	if uint32(Ec) < uint32(ro) {
		goto dU
	}
	Ed = ro
dV:
	rp = Ra + Ed
	if Aj != 0 {
		goto dW
	}
	jt = 120
	Eg = rp
dX:
	Eh = 0
	if Eh < jt {
		goto dY
	}
	rq = Eh
dZ:
	if uint32(rq) < uint32(r) {
		goto d0
	}
	et = r
d1:
	m.StepsLeft = b - 1
	Ei = Fn10596(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Rc = Fn10599(m, Eg, L, et)
	a = m.M
	b = m.StepsLeft
	if uint32(Ei) < uint32(et) {
		goto d2
	}
	Ej = et
d3:
	rr = Rc + Ej
	rs = jt - et
	if 0 < rs {
		goto d4
	}
	El = rr
	Em = rs
d5:
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	Rg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ju = El
	rt = Re | (Rf<<8 | Rg<<16)
	jv = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	En = jv + Em
	Eo = 0
	if base.B2i32(jv == -4)|base.B2i32(En <= Eo) == Eo {
		goto d7
	}
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	jw = ju
	jx = 0
	ru = Ri | (Rj<<8 | Rk<<16)
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eq = jx + En
	Er = 0
	if base.B2i32(jx == -4)|base.B2i32(Eq <= Er) == Er {
		goto d9
	}
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	jy = jw
	rv = 4
	jz = Eq
	rw = Rm | (Rn<<8 | Ro<<16)
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = 0
	if base.B2i32(rv == rx)|base.B2i32(jz <= rx) == rx {
		goto eb
	}
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jA = jy
	jB = 0
	rz = Rq | (Rr<<8 | Rs<<16)
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Et = jB + jz
	Eu = 0
	if base.B2i32(jB == -4)|base.B2i32(Et <= Eu) == Eu {
		goto ed
	}
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	jC = jA
	jD = 0
	rA = Ru | (Rv<<8 | Rw<<16)
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ew = jD + Et
	Ex = 0
	if base.B2i32(jD == -4)|base.B2i32(Ew <= Ex) == Ex {
		goto ef
	}
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	jE = jC
	rB = 4
	jF = Ew
	rC = Ry | (Rz<<8 | RA<<16)
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = 0
	if base.B2i32(rB == rD)|base.B2i32(jF <= rD) == rD {
		goto eh
	}
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	jG = jE
	jH = 0
	rF = RC | (RD<<8 | RE<<16)
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ez = jH + jF
	EA = 0
	if base.B2i32(jH == -4)|base.B2i32(Ez <= EA) == EA {
		goto ej
	}
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	jI = jG
	jJ = 0
	rG = RG | (RH<<8 | RI<<16)
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EC = jJ + Ez
	ED = 0
	if base.B2i32(jJ == -4)|base.B2i32(EC <= ED) == ED {
		goto el
	}
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	jK = jI
	rH = 4
	jL = EC
	rI = RK | (RL<<8 | RM<<16)
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = 0
	if base.B2i32(rH == rJ)|base.B2i32(jL <= rJ) == rJ {
		goto en
	}
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+29)))
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	jM = jK
	jN = 0
	rL = RO | (RP<<8 | RQ<<16)
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EF = jN + jL
	EG = 0
	if base.B2i32(jN == -4)|base.B2i32(EF <= EG) == EG {
		goto ep
	}
	RS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+30)))
	jO = jM
	rM = RS
	jP = 0
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EI = jP + EF
	EJ = 0
	if base.B2i32(jP == -3)|base.B2i32(EI <= EJ) == EJ {
		goto er
	}
	EL = 0
	if EI <= EL {
		goto es
	}
	RU = 0
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(RU)
	rN = aV
et:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	bf = e + 180
	EM = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(bf)+40))
	b8 = EM + jQ
	*(*int32)(unsafe.Add(a, uint32(bf)+32)) = b8
	EN = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	if uint32(b8) < uint32(EM) {
		goto eu
	}
	jR = EN
ev:
	rO = e + 224
	EP = 56
	if uint32(jQ) < uint32(EP) {
		goto ew
	}
	jS = 120
ex:
	EQ = jS - jQ
	if EQ != 0 {
		goto ey
	}
ez:
	ER = rO + jS
	ES = 5
	ET = 65280
	EU = 11
	EV = 16711680
	*(*int32)(unsafe.Add(a, uint32(ER)+4)) = int32(uint32(b8)>>21)&255 | (int32(uint32(b8)>>(uint(ES)%32))&ET | (b8<<(uint(EU)%32)&EV | b8<<27))
	EW = jR << 3
	EX = 24
	*(*int32)(unsafe.Add(a, uint32(ER))) = int32(uint32(jR)>>(uint(ES)%32))&ET | (jR<<(uint(EU)%32)&EV | (EW|int32(uint32(b8)>>29))<<(uint(EX)%32)) | int32(uint32(EW)>>(uint(EX)%32))
	m.StepsLeft = b - 1
	Fn2052(m, rO, jS+8, bf)
	a = m.M
	b = m.StepsLeft
	eu = 0
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu != 32 {
		goto eB
	}
	base.MemoryFill(m, av, int32(0), int32(32))
	if i != 0 {
		goto eC
	}
eD:
	if r != 0 {
		goto eE
	}
eF:
	base.MemoryFill(m, bf, int32(0), int32(172))
	base.MemoryFill(m, e+8, int32(0), int32(172))
	if pg != 0 {
		goto eG
	}
eH:
	if pj != 0 {
		goto eI
	}
eJ:
	E0 = 0
	if base.B2i32(ph == E0)|At == E0 {
		goto eK
	}
eL:
	E1 = 0
	if Au|base.B2i32(pk == E1) == E1 {
		goto eM
	}
eN:
	if uint32(i) < 32769 {
		rP = rN
		goto K
	}
	m.StepsLeft = b - 1
	Fn4930(m, I)
	a = m.M
	b = m.StepsLeft
	RX = m.ExcPending
	if RX != 0 {
		goto a
	}
	rP = rN
K:
	m.G0 = e + 416
	if rP == 0 {
		goto eO
	}
	m.StepsLeft = b - 1
	ev = Fn10596(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ew = Fn4978(m, ev&-8+24)
	a = m.M
	b = m.StepsLeft
	RZ = m.ExcPending
	if RZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ew))) = 94489280513
	E2 = ew + 16
	if ev != 0 {
		goto eP
	}
eQ:
	R0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ev+E2))) = uint8(R0)
	base.MemoryFill(m, aV, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4930(m, aV)
	a = m.M
	b = m.StepsLeft
	R1 = m.ExcPending
	if R1 != 0 {
		goto a
	}
	A = ew
	goto b
bW:
	OF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if OF != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	aA = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	OG = m.ExcPending
	if OG != 0 {
		goto a
	}
	OH = m.G0
	d = OH - 832
	m.G0 = d
	vY = 5000
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if vZ != 36 {
		goto eR
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if v0 != 54 {
		goto eS
	}
	OI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	l4 = 36 - OI
L:
	if l4 != 0 {
		goto eT
	}
	v1 = 3
eU:
	eb = l1 + v1
	v2 = 9392564
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if v3 == 0 {
		goto eV
	}
	l5 = eb + 1
	fk = v2
	l6 = 6
	l7 = v3
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v4 = 0
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	if base.B2i32(l6 == v4)|(base.B2i32(l7 != v5)|base.B2i32(v5 == v4)) != 0 {
		v8 = fk
		v9 = l7
		goto eX
	}
	l8 = 1
	v6 = fk + l8
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if v7 != 0 {
		l5 = l5 + l8
		fk = v6
		l6 = l6 - l8
		l7 = v7
		goto eW
	}
	v8 = v6
	v9 = 0
eX:
	wa = v8
	wb = v9
eY:
	OJ = int32(*(*uint8)(unsafe.Add(a, uint32(wa))))
	if wb-OJ != 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	wc = Fn10579(m, eb+7, d+360, 10)
	a = m.M
	b = m.StepsLeft
	OK = m.ExcPending
	if OK != 0 {
		goto a
	}
	wd = *(*int32)(unsafe.Add(a, uint32(d)+360))
	we = int32(*(*uint8)(unsafe.Add(a, uint32(wd))))
	if we == 36 {
		goto e0
	}
	wf = vY
	wg = eb
e1:
	l9 = wf
	at = wg
	wh = base.B2i32(we == 36)
e2:
	OL = 8708082
	OM = m.G0
	aB = OM - 32
	m.G0 = aB
	ma = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ma != 0 {
		goto e3
	}
e4:
	m.StepsLeft = b - 1
	OO = Fn10588(m, at, base.I32_extend8_s(ma))
	a = m.M
	b = m.StepsLeft
	fl = OO
h:
	m.G0 = aB + 32
	wn = fl - at
	m.StepsLeft = b - 1
	h = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	if l0&7 != 0 {
		goto e5
	}
	F = l0
	mj = d
	mk = p
	ml = p
	wr = p
e6:
	if uint32(wn) < 16 {
		goto e7
	}
	q = 16
e8:
	ws = at & 7
	if ws == 0 {
		goto e9
	}
	fm = mj - (q+24)&-16
	fn = fm + 8
	m.G0 = fm
	if q != 0 {
		goto fa
	}
fb:
	OT = 0
	*(*uint8)(unsafe.Add(a, uint32(fn+q))) = uint8(OT)
	K = fn
	mm = fm
	mn = fn
	mo = fm
fc:
	kB = 0
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = kB
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = kB
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = kB
	x = d + 360
	to = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(to == kB) == 0 {
		goto fd
	}
	ch = F
	aC = h
fe:
	if 128 <= uint32(aC) {
		goto ff
	}
	wx = ch
	mr = aC
fg:
	if mr != 0 {
		wy = wx
		fr = mr
		goto M
	}
fh:
	tq = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(tq == 0) == 0 {
		goto fi
	}
	ci = K
	aD = q
fj:
	if 128 <= uint32(aD) {
		goto fk
	}
	wF = ci
	mx = aD
fl:
	if mx != 0 {
		wG = wF
		fw = mx
		goto N
	}
fm:
	kC = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = kC
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = kC
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = kC
	k = d + 16
	ts = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(ts == kC) == 0 {
		goto fn
	}
	cj = F
	aE = h
fo:
	if 128 <= uint32(aE) {
		goto fp
	}
	wN = cj
	mD = aE
fq:
	if mD != 0 {
		wO = wN
		fB = mD
		goto O
	}
fr:
	tu = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(tu == 0) == 0 {
		goto fs
	}
	ck = K
	aF = q
ft:
	if 128 <= uint32(aF) {
		goto fu
	}
	wV = ck
	mJ = aF
fv:
	if mJ != 0 {
		wW = wV
		fG = mJ
		goto P
	}
fw:
	tw = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(tw == 0) == 0 {
		goto fx
	}
	cl = F
	aG = h
fy:
	if 128 <= uint32(aG) {
		goto fz
	}
	w3 = cl
	mP = aG
fA:
	if mP != 0 {
		w4 = w3
		fL = mP
		goto Q
	}
fB:
	cm = d + 80
	cn = d + 424
	f = d + 768
	Jx = *(*int64)(unsafe.Add(a, uint32(k)+64))
	ty = *(*int64)(unsafe.Add(a, uint32(k)+80))
	P = Jx + ty
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = P
	Jy = *(*int64)(unsafe.Add(a, uint32(k)+72))
	if uint64(P) < uint64(Jx) {
		goto fC
	}
	bn = Jy
fD:
	mT = d + 104
	if 111 < uint64(ty) {
		goto fE
	}
	fN = 112
fF:
	w7 = base.I32_wrap_i64(ty)
	w8 = fN - w7
	if w8 != 0 {
		goto fG
	}
fH:
	w9 = mT + fN
	JA = 37
	JB = 65280
	JC = 21
	JD = 16711680
	JE = 5
	JF = 4278190080
	JG = 11
	JH = 1095216660480
	JI = 27
	JJ = 280375465082880
	JK = 43
	JL = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(w9+8))) = int64(uint64(P)>>53)&255 | (int64(uint64(P)>>(uint(JA)%64))&JB | (int64(uint64(P)>>(uint(JC)%64))&JD | (int64(uint64(P)>>(uint(JE)%64))&JF | (P<<(uint(JG)%64)&JH | (P<<(uint(JI)%64)&JJ | (P<<(uint(JK)%64)&JL | P<<59))))))
	JM = bn << 3
	JN = 56
	*(*int64)(unsafe.Add(a, uint32(w9))) = int64(uint64(bn)>>(uint(JA)%64))&JB | (int64(uint64(bn)>>(uint(JC)%64))&JD | (int64(uint64(bn)>>(uint(JE)%64))&JF | (bn<<(uint(JG)%64)&JH | (bn<<(uint(JI)%64)&JJ | (bn<<(uint(JK)%64)&JL | (JM|int64(uint64(P)>>61))<<(uint(JN)%64)))))) | int64(uint64(JM)>>(uint(JN)%64))
	m.StepsLeft = b - 1
	Fn2055(m, mT, fN+16, k)
	a = m.M
	b = m.StepsLeft
	ec = 0
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec != 64 {
		goto fJ
	}
	bG = h
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 65 <= uint32(bG) {
		goto fL
	}
	W = d + 360
	tB = *(*int64)(unsafe.Add(a, uint32(W)+80))
	if base.B2i32(tB == 0) == 0 {
		goto fM
	}
	cp = f
	aI = bG
fN:
	if 128 <= uint32(aI) {
		goto fO
	}
	xm = cp
	m2 = aI
fP:
	if m2 != 0 {
		xn = xm
		fX = m2
		goto R
	}
fQ:
	fZ = h
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fZ != 0 {
		goto fS
	}
	bL = d + 360
	JZ = *(*int64)(unsafe.Add(a, uint32(bL)+64))
	tH = *(*int64)(unsafe.Add(a, uint32(bL)+80))
	Q = JZ + tH
	*(*int64)(unsafe.Add(a, uint32(bL)+64)) = Q
	J0 = *(*int64)(unsafe.Add(a, uint32(bL)+72))
	if uint64(Q) < uint64(JZ) {
		goto fT
	}
	bp = J0
fU:
	ni = d + 448
	if 111 < uint64(tH) {
		goto fV
	}
	gb = 112
fW:
	xG = base.I32_wrap_i64(tH)
	xH = gb - xG
	if xH != 0 {
		goto fX
	}
fY:
	xI = ni + gb
	J2 = 37
	J3 = 65280
	J4 = 21
	J5 = 16711680
	J6 = 5
	J7 = 4278190080
	J8 = 11
	J9 = 1095216660480
	Ka = 27
	Kb = 280375465082880
	Kc = 43
	Kd = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(xI+8))) = int64(uint64(Q)>>53)&255 | (int64(uint64(Q)>>(uint(J2)%64))&J3 | (int64(uint64(Q)>>(uint(J4)%64))&J5 | (int64(uint64(Q)>>(uint(J6)%64))&J7 | (Q<<(uint(J8)%64)&J9 | (Q<<(uint(Ka)%64)&Kb | (Q<<(uint(Kc)%64)&Kd | Q<<59))))))
	Ke = bp << 3
	Kf = 56
	*(*int64)(unsafe.Add(a, uint32(xI))) = int64(uint64(bp)>>(uint(J2)%64))&J3 | (int64(uint64(bp)>>(uint(J4)%64))&J5 | (int64(uint64(bp)>>(uint(J6)%64))&J7 | (bp<<(uint(J8)%64)&J9 | (bp<<(uint(Ka)%64)&Kb | (bp<<(uint(Kc)%64)&Kd | (Ke|int64(uint64(Q)>>61))<<(uint(Kf)%64)))))) | int64(uint64(Ke)>>(uint(Kf)%64))
	m.StepsLeft = b - 1
	Fn2055(m, ni, gb+16, bL)
	a = m.M
	b = m.StepsLeft
	ed = 0
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ed != 64 {
		goto f0
	}
	tI = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = tI
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = tI
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = tI
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	nj = h
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nj != 0 {
		goto f2
	}
	bN = d + 16
	ct = d + 704
	Ko = *(*int64)(unsafe.Add(a, uint32(bN)+64))
	tL = *(*int64)(unsafe.Add(a, uint32(bN)+80))
	R = Ko + tL
	*(*int64)(unsafe.Add(a, uint32(bN)+64)) = R
	Kp = *(*int64)(unsafe.Add(a, uint32(bN)+72))
	if uint64(R) < uint64(Ko) {
		goto f3
	}
	br = Kp
f4:
	nq = d + 104
	if 111 < uint64(tL) {
		goto f5
	}
	gh = 112
f6:
	xR = base.I32_wrap_i64(tL)
	xS = gh - xR
	if xS != 0 {
		goto f7
	}
f8:
	xT = nq + gh
	Kr = 37
	Ks = 65280
	Kt = 21
	Ku = 16711680
	Kv = 5
	Kw = 4278190080
	Kx = 11
	Ky = 1095216660480
	Kz = 27
	KA = 280375465082880
	KB = 43
	KC = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(xT+8))) = int64(uint64(R)>>53)&255 | (int64(uint64(R)>>(uint(Kr)%64))&Ks | (int64(uint64(R)>>(uint(Kt)%64))&Ku | (int64(uint64(R)>>(uint(Kv)%64))&Kw | (R<<(uint(Kx)%64)&Ky | (R<<(uint(Kz)%64)&KA | (R<<(uint(KB)%64)&KC | R<<59))))))
	KD = br << 3
	KE = 56
	*(*int64)(unsafe.Add(a, uint32(xT))) = int64(uint64(br)>>(uint(Kr)%64))&Ks | (int64(uint64(br)>>(uint(Kt)%64))&Ku | (int64(uint64(br)>>(uint(Kv)%64))&Kw | (br<<(uint(Kx)%64)&Ky | (br<<(uint(Kz)%64)&KA | (br<<(uint(KB)%64)&KC | (KD|int64(uint64(R)>>61))<<(uint(KE)%64)))))) | int64(uint64(KD)>>(uint(KE)%64))
	m.StepsLeft = b - 1
	Fn2055(m, nq, gh+16, bN)
	a = m.M
	b = m.StepsLeft
	ee = 0
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ee != 64 {
		goto ga
	}
	if 32769 <= uint32(h) {
		goto gb
	}
	nr = mm - (h+15)&-16
	m.G0 = nr
	xU = nr
	H = nr
gc:
	ef = h
	gi = H
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 64 <= uint32(ef) {
		goto ge
	}
	if ef != 0 {
		goto gf
	}
gg:
	tM = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = tM
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = tM
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = tM
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	ns = 0
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(ns) < uint32(OW+16) {
		goto gi
	}
	bP = d + 16
	KN = *(*int64)(unsafe.Add(a, uint32(bP)+64))
	tP = *(*int64)(unsafe.Add(a, uint32(bP)+80))
	S = KN + tP
	*(*int64)(unsafe.Add(a, uint32(bP)+64)) = S
	KO = *(*int64)(unsafe.Add(a, uint32(bP)+72))
	if uint64(S) < uint64(KN) {
		goto gj
	}
	bt = KO
gk:
	nz = d + 104
	if 111 < uint64(tP) {
		goto gl
	}
	gp = 112
gm:
	x4 = base.I32_wrap_i64(tP)
	x5 = gp - x4
	if x5 != 0 {
		goto gn
	}
gp:
	x6 = nz + gp
	KQ = 37
	KR = 65280
	KS = 21
	KT = 16711680
	KU = 5
	KV = 4278190080
	KW = 11
	KX = 1095216660480
	KY = 27
	KZ = 280375465082880
	K0 = 43
	K1 = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(x6+8))) = int64(uint64(S)>>53)&255 | (int64(uint64(S)>>(uint(KQ)%64))&KR | (int64(uint64(S)>>(uint(KS)%64))&KT | (int64(uint64(S)>>(uint(KU)%64))&KV | (S<<(uint(KW)%64)&KX | (S<<(uint(KY)%64)&KZ | (S<<(uint(K0)%64)&K1 | S<<59))))))
	K2 = bt << 3
	K3 = 56
	*(*int64)(unsafe.Add(a, uint32(x6))) = int64(uint64(bt)>>(uint(KQ)%64))&KR | (int64(uint64(bt)>>(uint(KS)%64))&KT | (int64(uint64(bt)>>(uint(KU)%64))&KV | (bt<<(uint(KW)%64)&KX | (bt<<(uint(KY)%64)&KZ | (bt<<(uint(K0)%64)&K1 | (K2|int64(uint64(S)>>61))<<(uint(K3)%64)))))) | int64(uint64(K2)>>(uint(K3)%64))
	m.StepsLeft = b - 1
	Fn2055(m, nz, gp+16, bP)
	a = m.M
	b = m.StepsLeft
	eg = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg != 64 {
		goto gr
	}
	cv = xU - (q+15)&-16
	m.G0 = cv
	if q != 0 {
		goto gs
	}
gt:
	aN = 0
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN != l9 {
		goto gv
	}
	yY = 9392560
	ob = 123
	m.StepsLeft = b - 1
	yZ = Fn10596(m, yY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	OZ = Fn10599(m, aA, yY, ob)
	a = m.M
	b = m.StepsLeft
	if uint32(yZ) < uint32(ob) {
		goto gw
	}
	y0 = ob
gx:
	oc = OZ + y0
	if wh != 0 {
		goto gy
	}
	gX = 120
	y3 = oc
gz:
	y4 = 0
	if y4 < gX {
		goto gA
	}
	od = y4
gB:
	if uint32(od) < uint32(q) {
		goto gC
	}
	ei = q
gD:
	m.StepsLeft = b - 1
	y5 = Fn10596(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O1 = Fn10599(m, y3, K, ei)
	a = m.M
	b = m.StepsLeft
	if uint32(y5) < uint32(ei) {
		goto gE
	}
	y6 = ei
gF:
	oe = O1 + y6
	of = gX - ei
	if 0 < of {
		goto gG
	}
	y8 = oe
	y9 = of
gH:
	O3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	O4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	O5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	gY = y8
	og = 4
	gZ = y9
	oh = O3 | (O4<<8 | O5<<16)
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = 0
	if base.B2i32(og == oi)|base.B2i32(gZ <= oi) == oi {
		goto gJ
	}
	O7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	O9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	g0 = gY
	g1 = 0
	ok = O7 | (O8<<8 | O9<<16)
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	za = g1 + gZ
	zb = 0
	if base.B2i32(g1 == -4)|base.B2i32(za <= zb) == zb {
		goto gL
	}
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	Pc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	Pd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	g2 = g0
	g3 = 0
	ol = Pb | (Pc<<8 | Pd<<16)
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zd = g3 + za
	ze = 0
	if base.B2i32(g3 == -4)|base.B2i32(zd <= ze) == ze {
		goto gN
	}
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	g4 = g2
	om = 4
	g5 = zd
	on = Pf | (Pg<<8 | Ph<<16)
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = 0
	if base.B2i32(om == oo)|base.B2i32(g5 <= oo) == oo {
		goto gP
	}
	Pj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Pk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	Pl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	g6 = g4
	g7 = 0
	oq = Pj | (Pk<<8 | Pl<<16)
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zg = g7 + g5
	zh = 0
	if base.B2i32(g7 == -4)|base.B2i32(zg <= zh) == zh {
		goto gR
	}
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	Pp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	g8 = g6
	g9 = 0
	or = Pn | (Po<<8 | Pp<<16)
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zj = g9 + zg
	zk = 0
	if base.B2i32(g9 == -4)|base.B2i32(zj <= zk) == zk {
		goto gT
	}
	Pr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	Ps = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	ha = g8
	os = 4
	hb = zj
	ot = Pr | (Ps<<8 | Pt<<16)
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ou = 0
	if base.B2i32(os == ou)|base.B2i32(hb <= ou) == ou {
		goto gV
	}
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	hc = ha
	hd = 0
	ow = Pv | (Pw<<8 | Px<<16)
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zm = hd + hb
	zn = 0
	if base.B2i32(hd == -4)|base.B2i32(zm <= zn) == zn {
		goto gX
	}
	Pz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	PB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	he = hc
	hf = 0
	ox = Pz | (PA<<8 | PB<<16)
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zp = hf + zm
	zq = 0
	if base.B2i32(hf == -4)|base.B2i32(zp <= zq) == zq {
		goto gZ
	}
	PD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	PF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	hg = he
	oy = 4
	hh = zp
	oz = PD | (PE<<8 | PF<<16)
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = 0
	if base.B2i32(oy == oA)|base.B2i32(hh <= oA) == oA {
		goto g1
	}
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	PI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	PJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	hi = hg
	hj = 0
	oC = PH | (PI<<8 | PJ<<16)
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zs = hj + hh
	zt = 0
	if base.B2i32(hj == -4)|base.B2i32(zs <= zt) == zt {
		goto g3
	}
	PL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	PM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	PN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	hk = hi
	hl = 0
	oD = PL | (PM<<8 | PN<<16)
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zv = hl + zs
	zw = 0
	if base.B2i32(hl == -4)|base.B2i32(zv <= zw) == zw {
		goto g5
	}
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	PR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hm = hk
	oE = 4
	hn = zv
	oF = PP | (PQ<<8 | PR<<16)
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = 0
	if base.B2i32(oE == oG)|base.B2i32(hn <= oG) == oG {
		goto g7
	}
	PT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	PV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	ho = hm
	hp = 0
	oI = PT | (PU<<8 | PV<<16)
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zy = hp + hn
	zz = 0
	if base.B2i32(hp == -4)|base.B2i32(zy <= zz) == zz {
		goto g9
	}
	PX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	PY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	hq = ho
	hr = 0
	oJ = PX | (PY<<8 | PZ<<16)
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zB = hr + zy
	zC = 0
	if base.B2i32(hr == -4)|base.B2i32(zB <= zC) == zC {
		goto hb
	}
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	P3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	hs = hq
	oK = 4
	ht = zB
	oL = P1 | (P2<<8 | P3<<16)
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = 0
	if base.B2i32(oK == oM)|base.B2i32(ht <= oM) == oM {
		goto hd
	}
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	P6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	P7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	hu = hs
	hv = 0
	oO = P5 | (P6<<8 | P7<<16)
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zE = hv + ht
	zF = 0
	if base.B2i32(hv == -4)|base.B2i32(zE <= zF) == zF {
		goto hf
	}
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	hw = hu
	hx = 0
	oP = P9 | (Qa<<8 | Qb<<16)
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zH = hx + zE
	zI = 0
	if base.B2i32(hx == -4)|base.B2i32(zH <= zI) == zI {
		goto hh
	}
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	hy = hw
	oQ = 4
	hz = zH
	oR = Qd | (Qe<<8 | Qf<<16)
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = 0
	if base.B2i32(oQ == oS)|base.B2i32(hz <= oS) == oS {
		goto hj
	}
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	hA = hy
	hB = 0
	oU = Qh | (Qi<<8 | Qj<<16)
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zK = hB + hz
	zL = 0
	if base.B2i32(hB == -4)|base.B2i32(zK <= zL) == zL {
		goto hl
	}
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	Qm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	hC = hA
	hD = 0
	oV = Ql | (Qm<<8 | Qn<<16)
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zN = hD + zK
	zO = 0
	if base.B2i32(hD == -4)|base.B2i32(zN <= zO) == zO {
		goto hn
	}
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	hE = 0
	hF = zN
	oW = Qp
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zQ = hC + hE
	zR = 0
	if base.B2i32(hE == 2)|base.B2i32(hF <= zR) == zR {
		goto hp
	}
	zT = 0
	if hF <= zT {
		goto hq
	}
	Qr = 0
	*(*uint8)(unsafe.Add(a, uint32(zQ))) = uint8(Qr)
	oX = aA
hr:
	t4 = 0
	*(*int64)(unsafe.Add(a, uint32(cn))) = t4
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = t4
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = t4
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	aU = d + 360
	LF = *(*int64)(unsafe.Add(a, uint32(aU)+64))
	t5 = *(*int64)(unsafe.Add(a, uint32(aU)+80))
	U = LF + t5
	*(*int64)(unsafe.Add(a, uint32(aU)+64)) = U
	LG = *(*int64)(unsafe.Add(a, uint32(aU)+72))
	if uint64(U) < uint64(LF) {
		goto hs
	}
	bx = LG
ht:
	oY = d + 448
	if 111 < uint64(t5) {
		goto hu
	}
	hG = 112
hv:
	zU = base.I32_wrap_i64(t5)
	zV = hG - zU
	if zV != 0 {
		goto hw
	}
hx:
	zW = oY + hG
	LI = 37
	LJ = 65280
	LK = 21
	LL = 16711680
	LM = 5
	LN = 4278190080
	LO = 11
	LP = 1095216660480
	LQ = 27
	LR = 280375465082880
	LS = 43
	LT = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(zW+8))) = int64(uint64(U)>>53)&255 | (int64(uint64(U)>>(uint(LI)%64))&LJ | (int64(uint64(U)>>(uint(LK)%64))&LL | (int64(uint64(U)>>(uint(LM)%64))&LN | (U<<(uint(LO)%64)&LP | (U<<(uint(LQ)%64)&LR | (U<<(uint(LS)%64)&LT | U<<59))))))
	LU = bx << 3
	LV = 56
	*(*int64)(unsafe.Add(a, uint32(zW))) = int64(uint64(bx)>>(uint(LI)%64))&LJ | (int64(uint64(bx)>>(uint(LK)%64))&LL | (int64(uint64(bx)>>(uint(LM)%64))&LN | (bx<<(uint(LO)%64)&LP | (bx<<(uint(LQ)%64)&LR | (bx<<(uint(LS)%64)&LT | (LU|int64(uint64(U)>>61))<<(uint(LV)%64)))))) | int64(uint64(LU)>>(uint(LV)%64))
	m.StepsLeft = b - 1
	Fn2055(m, oY, hG+16, aU)
	a = m.M
	b = m.StepsLeft
	ej = 0
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ej != 64 {
		goto hz
	}
	base.MemoryFill(m, ct, int32(0), int32(64))
	if h != 0 {
		goto hA
	}
hB:
	if q != 0 {
		goto hC
	}
hD:
	base.MemoryFill(m, aU, int32(0), int32(344))
	base.MemoryFill(m, d+16, int32(0), int32(344))
	if mk != 0 {
		goto hE
	}
hF:
	if mn != 0 {
		goto hG
	}
hH:
	zX = 0
	if base.B2i32(ml == zX)|wr == zX {
		goto hI
	}
hJ:
	zY = 0
	if ws|base.B2i32(mo == zY) == zY {
		goto hK
	}
hL:
	if uint32(h) < 32769 {
		oZ = oX
		goto S
	}
	m.StepsLeft = b - 1
	Fn4930(m, H)
	a = m.M
	b = m.StepsLeft
	Qu = m.ExcPending
	if Qu != 0 {
		goto a
	}
	oZ = oX
S:
	m.G0 = d + 832
	if oZ == 0 {
		goto hM
	}
	m.StepsLeft = b - 1
	ek = Fn10596(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	el = Fn4978(m, ek&-8+24)
	a = m.M
	b = m.StepsLeft
	Qw = m.ExcPending
	if Qw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(el))) = 94489280513
	zZ = el + 16
	if ek != 0 {
		goto hN
	}
hO:
	Qx = 0
	*(*uint8)(unsafe.Add(a, uint32(ek+zZ))) = uint8(Qx)
	base.MemoryFill(m, aA, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4930(m, aA)
	a = m.M
	b = m.StepsLeft
	Qy = m.ExcPending
	if Qy != 0 {
		goto a
	}
	A = el
	goto b
bU:
	L9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if L9 != 36 {
		A = p
		goto b
	}
	Ma = m.G0
	c = Ma - 320
	m.G0 = c
	m.StepsLeft = b - 1
	j = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Mb != 36 {
		kE = 0
		goto T
	}
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Mc != 49 {
		kE = 0
		goto T
	}
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Md == 36 {
		goto hP
	}
	t6 = 0
hQ:
	kE = t6
T:
	u = kE + l1
	n = p
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+u))))
	t8 = 0
	if base.B2i32(t7 == t8)|base.B2i32(t7 == 36)|base.B2i32(n == 8) == t8 {
		goto hS
	}
	w = c + 152
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(w)))
	t9 = (kF + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = t9
	Me = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Me + base.B2i32(uint32(t9) < uint32(kF)) + int32(uint32(j)>>29)
	kG = kF & 63
	if kG != 0 {
		goto hT
	}
	kH = l0
	dw = j
hU:
	if uint32(dw) < 64 {
		goto hV
	}
	m.StepsLeft = b - 1
	Mg = Fn3175(m, w, kH, dw&-64)
	a = m.M
	b = m.StepsLeft
	uc = Mg
	kI = dw & 63
hW:
	if kI == 0 {
		goto i
	}
	base.MemoryCopy(m, c+176, uc, kI)
i:
	eS = 8708044
	dx = 3
	kJ = *(*int32)(unsafe.Add(a, uint32(w)))
	ud = (kJ + dx) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = ud
	Mh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Mh + base.B2i32(uint32(ud) < uint32(kJ)) + 0
	kK = kJ & 63
	if kK != 0 {
		goto hX
	}
	kL = eS
	dz = dx
hY:
	if uint32(dz) < 64 {
		goto hZ
	}
	m.StepsLeft = b - 1
	Mj = Fn3175(m, w, kL, dz&-64)
	a = m.M
	b = m.StepsLeft
	ug = Mj
	kM = dz & 63
h0:
	if kM == 0 {
		goto U
	}
	base.MemoryCopy(m, c+176, ug, kM)
U:
	kN = *(*int32)(unsafe.Add(a, uint32(w)))
	uh = (kN + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = uh
	Mk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Mk + base.B2i32(uint32(uh) < uint32(kN)) + int32(uint32(n)>>29)
	kO = kN & 63
	if kO != 0 {
		goto h1
	}
	kP = u
	dB = n
h2:
	if uint32(dB) < 64 {
		goto h3
	}
	m.StepsLeft = b - 1
	Mm = Fn3175(m, w, kP, dB&-64)
	a = m.M
	b = m.StepsLeft
	uk = Mm
	kQ = dB & 63
h4:
	if kQ == 0 {
		goto j
	}
	base.MemoryCopy(m, c+176, uk, kQ)
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(c)))
	ul = (kR + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = ul
	Mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mn + base.B2i32(uint32(ul) < uint32(kR)) + int32(uint32(j)>>29)
	kS = kR & 63
	if kS != 0 {
		goto h5
	}
	kT = l0
	dD = j
h6:
	if uint32(dD) < 64 {
		goto h7
	}
	m.StepsLeft = b - 1
	Mp = Fn3175(m, c, kT, dD&-64)
	a = m.M
	b = m.StepsLeft
	uo = Mp
	kU = dD & 63
h8:
	if kU == 0 {
		goto k
	}
	base.MemoryCopy(m, c+24, uo, kU)
k:
	kV = *(*int32)(unsafe.Add(a, uint32(c)))
	up = (kV + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = up
	Mq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mq + base.B2i32(uint32(up) < uint32(kV)) + int32(uint32(n)>>29)
	kW = kV & 63
	if kW != 0 {
		goto h9
	}
	kX = u
	dF = n
ia:
	if uint32(dF) < 64 {
		goto ib
	}
	m.StepsLeft = b - 1
	Ms = Fn3175(m, c, kX, dF&-64)
	a = m.M
	b = m.StepsLeft
	us = Ms
	kY = dF & 63
ic:
	if kY == 0 {
		goto l
	}
	base.MemoryCopy(m, c+24, us, kY)
l:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)))
	ut = (kZ + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = ut
	Mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mt + base.B2i32(uint32(ut) < uint32(kZ)) + int32(uint32(j)>>29)
	k0 = kZ & 63
	if k0 != 0 {
		goto id
	}
	k1 = l0
	dH = j
ie:
	if uint32(dH) < 64 {
		goto ig
	}
	m.StepsLeft = b - 1
	Mv = Fn3175(m, c, k1, dH&-64)
	a = m.M
	b = m.StepsLeft
	uw = Mv
	k2 = dH & 63
ih:
	if k2 == 0 {
		goto m
	}
	base.MemoryCopy(m, c+24, uw, k2)
m:
	C = c + 304
	dI = c + 24
	ux = *(*int32)(unsafe.Add(a, uint32(c)))
	uy = 63
	k3 = ux & uy
	Mw = 128
	*(*uint8)(unsafe.Add(a, uint32(dI+k3))) = uint8(Mw)
	uz = k3 + 1
	eT = k3 ^ uy
	if 7 < uint32(eT) {
		goto ii
	}
	if eT != 0 {
		goto ij
	}
ik:
	uA = 64
	m.StepsLeft = b - 1
	Mx = Fn3175(m, c, dI, uA)
	a = m.M
	b = m.StepsLeft
	My = *(*int32)(unsafe.Add(a, uint32(c)))
	uB = 0
	uC = uA
	uD = My
il:
	uE = uC - 8
	if uE != 0 {
		goto im
	}
in:
	uF = uD << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = uF
	*(*int32)(unsafe.Add(a, uint32(c))) = uF
	Mz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Mz
	m.StepsLeft = b - 1
	MA = Fn3175(m, c, dI, 64)
	a = m.M
	b = m.StepsLeft
	MB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(MB)
	MC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eU = 8
	MD = int32(uint32(MC) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(MD)
	ME = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(ME)
	MF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(C)+3)) = uint8(MF)
	MG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(MG)
	MH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	MI = int32(uint32(MH) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+5)) = uint8(MI)
	MJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(C)+6)) = uint8(MJ)
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(MK)
	ML = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(ML)
	MM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	MN = int32(uint32(MM) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+9)) = uint8(MN)
	MO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(C)+10)) = uint8(MO)
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(C)+11)) = uint8(MP)
	MQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(MQ)
	MR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	MS = int32(uint32(MR) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+13)) = uint8(MS)
	MT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(C)+14)) = uint8(MT)
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(C)+15)) = uint8(MU)
	m.StepsLeft = b - 1
	Fn10581(m, c, 152)
	a = m.M
	b = m.StepsLeft
	dJ = j
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dJ {
		goto ip
	}
	base.MemoryFill(m, c+304, int32(0), int32(16))
	eW = j
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eW != 0 {
		goto ir
	}
	M1 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(M1)
	M2 = int32(*(*uint16)(unsafe.Add(a, _consts[55])))
	*(*uint16)(unsafe.Add(a, _consts[56])) = uint16(M2)
	eX = 12710195
	cd = n + 1
	if cd == 0 {
		goto is
	}
	dQ = cd - 1
	if (eX^u)&3 != 0 {
		goto it
	}
	eY = 0
	if base.B2i32(u&3 == eY)|base.B2i32(dQ == eY) == eY {
		goto iu
	}
	az = u
	bz = dQ
	dR = base.B2i32(dQ != eY)
	bA = eX
d:
	if dR == 0 {
		fc = az
		fd = bA
		goto n
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if base.B2i32(M3 == 0)|base.B2i32(uint32(bz) < 4) != 0 {
		e7 = az
		e8 = bA
		e9 = bz
		goto V
	}
	e5 = az
	e6 = bA
	lf = bz
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = *(*int32)(unsafe.Add(a, uint32(e5)))
	uZ = -2139062144
	if (16843008-lg|lg)&uZ != uZ {
		ce = e5
		cf = e6
		cg = lf
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = lg
	lh = 4
	u0 = e6 + lh
	u1 = e5 + lh
	li = lf - lh
	if 3 < uint32(li) {
		e5 = u1
		e6 = u0
		lf = li
		goto iv
	}
	e7 = u1
	e8 = u0
	e9 = li
V:
	if e9 == 0 {
		fc = e7
		fd = e8
		goto n
	}
	ce = e7
	cf = e8
	cg = e9
c:
	fa = ce
	fb = cf
	u2 = cg
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(u3)
	if u3 == 0 {
		fc = fa
		fd = fb
		goto n
	}
	lj = 1
	u4 = fb + lj
	u5 = fa + lj
	u6 = u2 - lj
	if u6 != 0 {
		fa = u5
		fb = u4
		u2 = u6
		goto iw
	}
	fc = u5
	fd = u4
n:
	M4 = 0
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(M4)
	u7 = fc
ix:
	m.StepsLeft = b - 1
	M5 = Fn10596(m, u7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	M6 = Fn10596(m, 12710192)
	a = m.M
	b = m.StepsLeft
	M7 = 36
	*(*uint16)(unsafe.Add(a, uint32(M6)+uint32(_consts[56]))) = uint16(M7)
	D = c + 304
	t = c + 152
	dS = c + 176
	u8 = *(*int32)(unsafe.Add(a, uint32(t)))
	u9 = 63
	lk = u8 & u9
	M8 = 128
	*(*uint8)(unsafe.Add(a, uint32(dS+lk))) = uint8(M8)
	va = lk + 1
	fe = lk ^ u9
	if 7 < uint32(fe) {
		goto iy
	}
	if fe != 0 {
		goto iz
	}
iA:
	vb = 64
	m.StepsLeft = b - 1
	M9 = Fn3175(m, t, dS, vb)
	a = m.M
	b = m.StepsLeft
	Na = *(*int32)(unsafe.Add(a, uint32(t)))
	vc = 0
	vd = vb
	ve = Na
iB:
	vf = vd - 8
	if vf != 0 {
		goto iC
	}
iD:
	vg = ve << 3
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = vg
	*(*int32)(unsafe.Add(a, uint32(t))) = vg
	Nb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = Nb
	m.StepsLeft = b - 1
	Nc = Fn3175(m, t, dS, 64)
	a = m.M
	b = m.StepsLeft
	Nd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(Nd)
	Ne = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ff = 8
	Nf = int32(uint32(Ne) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(Nf)
	Ng = int32(*(*uint16)(unsafe.Add(a, uint32(t)+10)))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(Ng)
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+11)))
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(Nh)
	Ni = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(Ni)
	Nj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Nk = int32(uint32(Nj) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+5)) = uint8(Nk)
	Nl = int32(*(*uint16)(unsafe.Add(a, uint32(t)+14)))
	*(*uint8)(unsafe.Add(a, uint32(D)+6)) = uint8(Nl)
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	*(*uint8)(unsafe.Add(a, uint32(D)+7)) = uint8(Nm)
	Nn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(Nn)
	No = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Np = int32(uint32(No) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+9)) = uint8(Np)
	Nq = int32(*(*uint16)(unsafe.Add(a, uint32(t)+18)))
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(Nq)
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+19)))
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(Nr)
	Ns = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(Ns)
	Nt = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Nu = int32(uint32(Nt) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+13)) = uint8(Nu)
	Nv = int32(*(*uint16)(unsafe.Add(a, uint32(t)+22)))
	*(*uint8)(unsafe.Add(a, uint32(D)+14)) = uint8(Nv)
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+23)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(Nw)
	m.StepsLeft = b - 1
	Fn10581(m, t, 152)
	a = m.M
	b = m.StepsLeft
	dT = 0
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dT != 1000 {
		goto iF
	}
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(c)+316)))
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+310)))
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	lK = n + 12710196
	lL = Og | (Oh<<8 | Oi<<16)
	lM = 4
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lM {
		goto iH
	}
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(c)+317)))
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(c)+311)))
	Om = int32(*(*uint8)(unsafe.Add(a, uint32(c)+305)))
	lN = n + 12710200
	lO = Ok | (Ol<<8 | Om<<16)
	lP = 4
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lP {
		goto iJ
	}
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+318)))
	Op = int32(*(*uint8)(unsafe.Add(a, uint32(c)+312)))
	Oq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+306)))
	lQ = n + 12710204
	lR = Oo | (Op<<8 | Oq<<16)
	lS = 4
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lS {
		goto iL
	}
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(c)+319)))
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(c)+313)))
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(c)+307)))
	lT = n + 12710208
	lU = Os | (Ot<<8 | Ou<<16)
	lV = 4
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lV {
		goto iN
	}
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(c)+309)))
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(c)+314)))
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+308)))
	lW = n + 12710212
	lX = Ow | (Ox<<8 | Oy<<16)
	lY = 4
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lY {
		goto iP
	}
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+315)))
	lZ = n + 12710216
	l2 = OA
	l3 = 2
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < l3 {
		goto iR
	}
	OC = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[57]))) = uint8(OC)
	*(*int32)(unsafe.Add(a, _consts[58])) = n + 12710218
	base.MemoryFill(m, c+304, int32(0), int32(16))
	m.G0 = c + 320
	m.StepsLeft = b - 1
	d9 = Fn10596(m, 12710192)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ea = Fn4978(m, d9&-8+24)
	a = m.M
	b = m.StepsLeft
	OD = m.ExcPending
	if OD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ea))) = 94489280513
	vX = ea + 16
	if d9 != 0 {
		goto iS
	}
iT:
	OE = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+vX))) = uint8(OE)
	A = ea
	goto b
hP:
	t6 = 3
	goto hQ
hS:
	n = n + 1
	goto hR
hT:
	ua = c + 176
	ub = ua + kG
	dv = 64 - kG
	if uint32(j) < uint32(dv) {
		goto iU
	}
	if dv != 0 {
		goto iV
	}
iW:
	m.StepsLeft = b - 1
	Mf = Fn3175(m, w, ua, 64)
	a = m.M
	b = m.StepsLeft
	kH = l0 + dv
	dw = j - dv
	goto hU
iU:
	if j == 0 {
		goto i
	}
	base.MemoryCopy(m, ub, l0, j)
	goto i
iV:
	base.MemoryCopy(m, ub, l0, dv)
	goto iW
hV:
	uc = kH
	kI = dw
	goto hW
hX:
	ue = c + 176
	uf = ue + kK
	dy = 64 - kK
	if uint32(dx) < uint32(dy) {
		goto iX
	}
	if dy != 0 {
		goto iY
	}
iZ:
	m.StepsLeft = b - 1
	Mi = Fn3175(m, w, ue, 64)
	a = m.M
	b = m.StepsLeft
	kL = eS + dy
	dz = dx - dy
	goto hY
iX:
	base.MemoryCopy(m, uf, eS, dx)
	goto U
iY:
	base.MemoryCopy(m, uf, eS, dy)
	goto iZ
hZ:
	ug = kL
	kM = dz
	goto h0
h1:
	ui = c + 176
	uj = ui + kO
	dA = 64 - kO
	if uint32(n) < uint32(dA) {
		goto i0
	}
	if dA != 0 {
		goto i1
	}
i2:
	m.StepsLeft = b - 1
	Ml = Fn3175(m, w, ui, 64)
	a = m.M
	b = m.StepsLeft
	kP = u + dA
	dB = n - dA
	goto h2
i0:
	if n == 0 {
		goto j
	}
	base.MemoryCopy(m, uj, u, n)
	goto j
i1:
	base.MemoryCopy(m, uj, u, dA)
	goto i2
h3:
	uk = kP
	kQ = dB
	goto h4
h5:
	um = c + 24
	un = um + kS
	dC = 64 - kS
	if uint32(j) < uint32(dC) {
		goto i3
	}
	if dC != 0 {
		goto i4
	}
i5:
	m.StepsLeft = b - 1
	Mo = Fn3175(m, c, um, 64)
	a = m.M
	b = m.StepsLeft
	kT = l0 + dC
	dD = j - dC
	goto h6
i3:
	if j == 0 {
		goto k
	}
	base.MemoryCopy(m, un, l0, j)
	goto k
i4:
	base.MemoryCopy(m, un, l0, dC)
	goto i5
h7:
	uo = kT
	kU = dD
	goto h8
h9:
	uq = c + 24
	ur = uq + kW
	dE = 64 - kW
	if uint32(n) < uint32(dE) {
		goto i6
	}
	if dE != 0 {
		goto i7
	}
i8:
	m.StepsLeft = b - 1
	Mr = Fn3175(m, c, uq, 64)
	a = m.M
	b = m.StepsLeft
	kX = u + dE
	dF = n - dE
	goto ia
i6:
	if n == 0 {
		goto l
	}
	base.MemoryCopy(m, ur, u, n)
	goto l
i7:
	base.MemoryCopy(m, ur, u, dE)
	goto i8
ib:
	us = kX
	kY = dF
	goto ic
id:
	uu = c + 24
	uv = uu + k0
	dG = 64 - k0
	if uint32(j) < uint32(dG) {
		goto i9
	}
	if dG != 0 {
		goto ja
	}
jb:
	m.StepsLeft = b - 1
	Mu = Fn3175(m, c, uu, 64)
	a = m.M
	b = m.StepsLeft
	k1 = l0 + dG
	dH = j - dG
	goto ie
i9:
	if j == 0 {
		goto m
	}
	base.MemoryCopy(m, uv, l0, j)
	goto m
ja:
	base.MemoryCopy(m, uv, l0, dG)
	goto jb
ig:
	uw = k1
	k2 = dH
	goto ih
ii:
	uB = uz
	uC = eT
	uD = ux
	goto il
ij:
	base.MemoryFill(m, uz+dI, int32(0), eT)
	goto ik
im:
	base.MemoryFill(m, uB+dI, int32(0), uE)
	goto in
ip:
	cb = c + 152
	eV = c + 304
	uG = 16
	if uint32(uG) <= uint32(dJ) {
		goto jc
	}
	ay = dJ
jd:
	k4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	uH = (k4 + ay) & 536870911
	*(*int32)(unsafe.Add(a, uint32(cb))) = uH
	MV = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = MV + base.B2i32(uint32(uH) < uint32(k4)) + int32(uint32(ay)>>29)
	k5 = k4 & 63
	if k5 != 0 {
		goto je
	}
	k6 = eV
	dL = ay
jf:
	if uint32(dL) < 64 {
		goto jg
	}
	m.StepsLeft = b - 1
	MX = Fn3175(m, cb, k6, dL&-64)
	a = m.M
	b = m.StepsLeft
	uK = MX
	k7 = dL & 63
jh:
	if k7 == 0 {
		goto o
	}
	base.MemoryCopy(m, c+176, uK, k7)
o:
	dJ = dJ - 16
	goto io
jc:
	ay = uG
	goto jd
je:
	uI = c + 176
	uJ = uI + k5
	dK = 64 - k5
	if uint32(ay) < uint32(dK) {
		goto ji
	}
	if dK != 0 {
		goto jj
	}
jk:
	m.StepsLeft = b - 1
	MW = Fn3175(m, cb, uI, 64)
	a = m.M
	b = m.StepsLeft
	k6 = eV + dK
	dL = ay - dK
	goto jf
ji:
	if ay == 0 {
		goto o
	}
	base.MemoryCopy(m, uJ, eV, ay)
	goto o
jj:
	base.MemoryCopy(m, uJ, eV, dK)
	goto jk
jg:
	uK = k6
	k7 = dL
	goto jh
ir:
	cc = c + 152
	if eW&1 != 0 {
		goto jl
	}
	dM = l0
jm:
	dN = 1
	k8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	uL = (k8 + dN) & 536870911
	*(*int32)(unsafe.Add(a, uint32(cc))) = uL
	MY = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = MY + base.B2i32(uint32(uL) < uint32(k8)) + 0
	k9 = k8 & 63
	if k9 != 0 {
		goto jn
	}
	la = dM
	dP = dN
jo:
	if uint32(dP) < 64 {
		goto jp
	}
	m.StepsLeft = b - 1
	M0 = Fn3175(m, cc, la, dP&-64)
	a = m.M
	b = m.StepsLeft
	uO = M0
	lb = dP & 63
jq:
	if lb == 0 {
		goto W
	}
	base.MemoryCopy(m, c+176, uO, lb)
W:
	eW = int32(uint32(eW) >> 1)
	goto iq
jl:
	dM = c + 304
	goto jm
jn:
	uM = c + 176
	uN = uM + k9
	dO = 64 - k9
	if uint32(dN) < uint32(dO) {
		goto jr
	}
	if dO != 0 {
		goto js
	}
jt:
	m.StepsLeft = b - 1
	MZ = Fn3175(m, cc, uM, 64)
	a = m.M
	b = m.StepsLeft
	la = dM + dO
	dP = dN - dO
	goto jo
jr:
	base.MemoryCopy(m, uN, dM, dN)
	goto W
js:
	base.MemoryCopy(m, uN, dM, dO)
	goto jt
jp:
	uO = la
	lb = dP
	goto jq
is:
	u7 = u
	goto ix
it:
	e7 = u
	e8 = eX
	e9 = dQ
	goto V
iu:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(uP)
	if uP == 0 {
		goto ju
	}
	eZ = cd - 2
	lc = 0
	uQ = 12710196
	e0 = u + 1
	if base.B2i32(e0&3 == lc)|base.B2i32(eZ == lc) != 0 {
		az = e0
		bz = eZ
		dR = base.B2i32(eZ != lc)
		bA = uQ
		goto d
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(uR)
	if uR == 0 {
		ce = e0
		cf = uQ
		cg = eZ
		goto c
	}
	uS = 3
	e1 = cd - uS
	ld = 0
	uT = 12710197
	e2 = u + 2
	if base.B2i32(e2&uS == ld)|base.B2i32(e1 == ld) != 0 {
		az = e2
		bz = e1
		dR = base.B2i32(e1 != ld)
		bA = uT
		goto d
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(uU)
	if uU == 0 {
		ce = e2
		cf = uT
		cg = e1
		goto c
	}
	e3 = cd - 4
	le = 0
	uV = 3
	uW = 12710198
	e4 = u + uV
	if base.B2i32(e4&uV == le)|base.B2i32(e3 == le) != 0 {
		az = e4
		bz = e3
		dR = base.B2i32(e3 != le)
		bA = uW
		goto d
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(uX)
	if uX == 0 {
		ce = e4
		cf = uW
		cg = e3
		goto c
	}
	uY = cd - 5
	az = u + 4
	bz = uY
	dR = base.B2i32(uY != 0)
	bA = 12710199
	goto d
ju:
	ce = u
	cf = eX
	cg = dQ
	goto c
iy:
	vc = va
	vd = fe
	ve = u8
	goto iB
iz:
	base.MemoryFill(m, va+dS, int32(0), fe)
	goto iA
iC:
	base.MemoryFill(m, vc+dS, int32(0), vf)
	goto iD
iF:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	vh = dT & 1
	if vh != 0 {
		goto jv
	}
	fg = c + 304
	dW = 16
	lp = *(*int32)(unsafe.Add(a, uint32(c)))
	vm = (lp + dW) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vm
	NA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NA + base.B2i32(uint32(vm) < uint32(lp)) + 0
	lq = lp & 63
	if lq != 0 {
		goto jw
	}
	lr = fg
	dY = dW
jx:
	if uint32(dY) < 64 {
		goto jy
	}
	m.StepsLeft = b - 1
	NC = Fn3175(m, c, lr, dY&-64)
	a = m.M
	b = m.StepsLeft
	vp = NC
	ls = dY & 63
jz:
	if ls == 0 {
		goto p
	}
	base.MemoryCopy(m, c+24, vp, ls)
p:
	vq = dT & 65535
	ND = base.I32_rem_u_s(vq, int32(3))
	if ND != 0 {
		goto jA
	}
jB:
	NH = base.I32_rem_u_s(vq, int32(7))
	if NH != 0 {
		goto jC
	}
jD:
	if vh != 0 {
		goto jE
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c)))
	vD = (lF + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vD
	NO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NO + base.B2i32(uint32(vD) < uint32(lF)) + int32(uint32(j)>>29)
	lG = lF & 63
	if lG != 0 {
		goto jF
	}
	lH = l0
	d7 = j
jG:
	if uint32(d7) < 64 {
		goto jH
	}
	m.StepsLeft = b - 1
	NQ = Fn3175(m, c, lH, d7&-64)
	a = m.M
	b = m.StepsLeft
	vG = NQ
	lI = d7 & 63
jI:
	if lI == 0 {
		goto e
	}
	base.MemoryCopy(m, c+24, vG, lI)
e:
	vH = 1
	E = c + 304
	d8 = c + 24
	vI = *(*int32)(unsafe.Add(a, uint32(c)))
	vJ = 63
	lJ = vI & vJ
	NR = 128
	*(*uint8)(unsafe.Add(a, uint32(d8+lJ))) = uint8(NR)
	vK = lJ + vH
	fi = lJ ^ vJ
	if 7 < uint32(fi) {
		goto jJ
	}
	if fi != 0 {
		goto jK
	}
jL:
	vL = 64
	m.StepsLeft = b - 1
	NS = Fn3175(m, c, d8, vL)
	a = m.M
	b = m.StepsLeft
	NT = *(*int32)(unsafe.Add(a, uint32(c)))
	vM = 0
	vN = vL
	vO = NT
jM:
	vP = vN - 8
	if vP != 0 {
		goto jN
	}
jO:
	vQ = vO << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = vQ
	*(*int32)(unsafe.Add(a, uint32(c))) = vQ
	NU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = NU
	m.StepsLeft = b - 1
	NV = Fn3175(m, c, d8, 64)
	a = m.M
	b = m.StepsLeft
	NW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(NW)
	NX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fj = 8
	NY = int32(uint32(NX) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(NY)
	NZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(NZ)
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(E)+3)) = uint8(N0)
	N1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(N1)
	N2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N3 = int32(uint32(N2) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+5)) = uint8(N3)
	N4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(E)+6)) = uint8(N4)
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(E)+7)) = uint8(N5)
	N6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(N6)
	N7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N8 = int32(uint32(N7) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+9)) = uint8(N8)
	N9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(N9)
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(E)+11)) = uint8(Oa)
	Ob = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(Ob)
	Oc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Od = int32(uint32(Oc) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+13)) = uint8(Od)
	Oe = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(E)+14)) = uint8(Oe)
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(Of)
	m.StepsLeft = b - 1
	Fn10581(m, c, 152)
	a = m.M
	b = m.StepsLeft
	dT = dT + vH
	goto iE
jv:
	ll = *(*int32)(unsafe.Add(a, uint32(c)))
	vi = (ll + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vi
	Nx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Nx + base.B2i32(uint32(vi) < uint32(ll)) + int32(uint32(j)>>29)
	lm = ll & 63
	if lm != 0 {
		goto jP
	}
	ln = l0
	dV = j
jQ:
	if uint32(dV) < 64 {
		goto jR
	}
	m.StepsLeft = b - 1
	Nz = Fn3175(m, c, ln, dV&-64)
	a = m.M
	b = m.StepsLeft
	vl = Nz
	lo = dV & 63
jS:
	if lo == 0 {
		goto q
	}
	base.MemoryCopy(m, c+24, vl, lo)
q:
	goto p
jP:
	vj = c + 24
	vk = vj + lm
	dU = 64 - lm
	if uint32(j) < uint32(dU) {
		goto jT
	}
	if dU != 0 {
		goto jU
	}
jV:
	m.StepsLeft = b - 1
	Ny = Fn3175(m, c, vj, 64)
	a = m.M
	b = m.StepsLeft
	ln = l0 + dU
	dV = j - dU
	goto jQ
jT:
	if j == 0 {
		goto q
	}
	base.MemoryCopy(m, vk, l0, j)
	goto q
jU:
	base.MemoryCopy(m, vk, l0, dU)
	goto jV
jR:
	vl = ln
	lo = dV
	goto jS
jw:
	vn = c + 24
	vo = vn + lq
	dX = 64 - lq
	if uint32(dW) < uint32(dX) {
		goto jW
	}
	if dX != 0 {
		goto jX
	}
jY:
	m.StepsLeft = b - 1
	NB = Fn3175(m, c, vn, 64)
	a = m.M
	b = m.StepsLeft
	lr = fg + dX
	dY = dW - dX
	goto jx
jW:
	base.MemoryCopy(m, vo, fg, dW)
	goto p
jX:
	base.MemoryCopy(m, vo, fg, dX)
	goto jY
jy:
	vp = lr
	ls = dY
	goto jz
jA:
	lt = *(*int32)(unsafe.Add(a, uint32(c)))
	vr = (lt + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vr
	NE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NE + base.B2i32(uint32(vr) < uint32(lt)) + int32(uint32(n)>>29)
	lu = lt & 63
	if lu != 0 {
		goto jZ
	}
	lv = u
	d0 = n
j0:
	if uint32(d0) < 64 {
		goto j1
	}
	m.StepsLeft = b - 1
	NG = Fn3175(m, c, lv, d0&-64)
	a = m.M
	b = m.StepsLeft
	vu = NG
	lw = d0 & 63
j2:
	if lw == 0 {
		goto r
	}
	base.MemoryCopy(m, c+24, vu, lw)
r:
	goto jB
jZ:
	vs = c + 24
	vt = vs + lu
	dZ = 64 - lu
	if uint32(n) < uint32(dZ) {
		goto j3
	}
	if dZ != 0 {
		goto j4
	}
j5:
	m.StepsLeft = b - 1
	NF = Fn3175(m, c, vs, 64)
	a = m.M
	b = m.StepsLeft
	lv = u + dZ
	d0 = n - dZ
	goto j0
j3:
	if n == 0 {
		goto r
	}
	base.MemoryCopy(m, vt, u, n)
	goto r
j4:
	base.MemoryCopy(m, vt, u, dZ)
	goto j5
j1:
	vu = lv
	lw = d0
	goto j2
jC:
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	vv = (lx + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vv
	NI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NI + base.B2i32(uint32(vv) < uint32(lx)) + int32(uint32(j)>>29)
	ly = lx & 63
	if ly != 0 {
		goto j6
	}
	lz = l0
	d2 = j
j7:
	if uint32(d2) < 64 {
		goto j8
	}
	m.StepsLeft = b - 1
	NK = Fn3175(m, c, lz, d2&-64)
	a = m.M
	b = m.StepsLeft
	vy = NK
	lA = d2 & 63
j9:
	if lA == 0 {
		goto s
	}
	base.MemoryCopy(m, c+24, vy, lA)
s:
	goto jD
j6:
	vw = c + 24
	vx = vw + ly
	d1 = 64 - ly
	if uint32(j) < uint32(d1) {
		goto ka
	}
	if d1 != 0 {
		goto kb
	}
kc:
	m.StepsLeft = b - 1
	NJ = Fn3175(m, c, vw, 64)
	a = m.M
	b = m.StepsLeft
	lz = l0 + d1
	d2 = j - d1
	goto j7
ka:
	if j == 0 {
		goto s
	}
	base.MemoryCopy(m, vx, l0, j)
	goto s
kb:
	base.MemoryCopy(m, vx, l0, d1)
	goto kc
j8:
	vy = lz
	lA = d2
	goto j9
jE:
	fh = c + 304
	d3 = 16
	lB = *(*int32)(unsafe.Add(a, uint32(c)))
	vz = (lB + d3) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vz
	NL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NL + base.B2i32(uint32(vz) < uint32(lB)) + 0
	lC = lB & 63
	if lC != 0 {
		goto kd
	}
	lD = fh
	d5 = d3
ke:
	if uint32(d5) < 64 {
		goto kf
	}
	m.StepsLeft = b - 1
	NN = Fn3175(m, c, lD, d5&-64)
	a = m.M
	b = m.StepsLeft
	vC = NN
	lE = d5 & 63
kg:
	if lE == 0 {
		goto X
	}
	base.MemoryCopy(m, c+24, vC, lE)
X:
	goto e
kd:
	vA = c + 24
	vB = vA + lC
	d4 = 64 - lC
	if uint32(d3) < uint32(d4) {
		goto kh
	}
	if d4 != 0 {
		goto ki
	}
kj:
	m.StepsLeft = b - 1
	NM = Fn3175(m, c, vA, 64)
	a = m.M
	b = m.StepsLeft
	lD = fh + d4
	d5 = d3 - d4
	goto ke
kh:
	base.MemoryCopy(m, vB, fh, d3)
	goto X
ki:
	base.MemoryCopy(m, vB, fh, d4)
	goto kj
kf:
	vC = lD
	lE = d5
	goto kg
jF:
	vE = c + 24
	vF = vE + lG
	d6 = 64 - lG
	if uint32(j) < uint32(d6) {
		goto kk
	}
	if d6 != 0 {
		goto kl
	}
km:
	m.StepsLeft = b - 1
	NP = Fn3175(m, c, vE, 64)
	a = m.M
	b = m.StepsLeft
	lH = l0 + d6
	d7 = j - d6
	goto jG
kk:
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, vF, l0, j)
	goto e
kl:
	base.MemoryCopy(m, vF, l0, d6)
	goto km
jH:
	vG = lH
	lI = d7
	goto jI
jJ:
	vM = vK
	vN = fi
	vO = vI
	goto jM
jK:
	base.MemoryFill(m, vK+d8, int32(0), fi)
	goto jL
jN:
	base.MemoryFill(m, vM+d8, int32(0), vP)
	goto jO
iH:
	Oj = int32(*(*uint8)(unsafe.Add(a, uint32(lL&63)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(lK))) = uint8(Oj)
	vR = 1
	lK = lK + vR
	lL = int32(uint32(lL) >> 6)
	lM = lM - vR
	goto iG
iJ:
	On = int32(*(*uint8)(unsafe.Add(a, uint32(lO&63)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(On)
	vS = 1
	lN = lN + vS
	lO = int32(uint32(lO) >> 6)
	lP = lP - vS
	goto iI
iL:
	Or = int32(*(*uint8)(unsafe.Add(a, uint32(lR&63)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(lQ))) = uint8(Or)
	vT = 1
	lQ = lQ + vT
	lR = int32(uint32(lR) >> 6)
	lS = lS - vT
	goto iK
iN:
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(lU&63)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(lT))) = uint8(Ov)
	vU = 1
	lT = lT + vU
	lU = int32(uint32(lU) >> 6)
	lV = lV - vU
	goto iM
iP:
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(lX&63)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(lW))) = uint8(Oz)
	vV = 1
	lW = lW + vV
	lX = int32(uint32(lX) >> 6)
	lY = lY - vV
	goto iO
iR:
	OB = int32(*(*uint8)(unsafe.Add(a, uint32(l2&63)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(OB)
	vW = 1
	lZ = lZ + vW
	l2 = int32(uint32(l2) >> 6)
	l3 = l3 - vW
	goto iQ
a:
	m.StepsLeft = b
	return 0
iS:
	base.MemoryCopy(m, vX, int32(12710192), d9)
	goto iT
kn:
	oZ = 0
	goto S
eR:
	l4 = 36 - vZ
	goto L
eS:
	l4 = 54 - v0
	goto L
eT:
	v1 = 0
	goto eU
eV:
	wa = v2
	wb = 0
	goto eY
eZ:
	l9 = vY
	at = eb
	wh = 0
	goto e2
e0:
	if uint32(wc-1000000000) < 3294968296 {
		goto kn
	}
	wf = wc
	wg = wd + 1
	goto e1
ko:
	kA = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = kA
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = kA
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = kA
	*(*int64)(unsafe.Add(a, uint32(aB))) = kA
	mb = 8708083
	mc = ma
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wi = aB + int32(uint32(mc)>>3)&28
	OP = *(*int32)(unsafe.Add(a, uint32(wi)))
	wj = 1
	*(*int32)(unsafe.Add(a, uint32(wi))) = int32(int64(OP) | int64(wj<<(uint(mc)%32)))
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	if wk != 0 {
		mb = mb + wj
		mc = wk
		goto kp
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if wl == 0 {
		fl = at
		goto h
	}
	md = at
	me = wl
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(aB+int32(uint32(me)>>3)&28)))
	if int32(uint32(OQ)>>(uint(me)%32))&1 != 0 {
		fl = md
		goto h
	}
	mf = md + 1
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	if wm != 0 {
		md = mf
		me = wm
		goto kq
	}
	fl = mf
	goto h
e3:
	ON = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if ON != 0 {
		goto ko
	}
	goto e4
e5:
	wo = h + 8
	wp = base.B2i32(uint32(wo) < 32769)
	if wp == 0 {
		goto kr
	}
	mg = d - (h+23)&-16
	m.G0 = mg
	wq = mg
	mh = mg
ks:
	mi = mh&-8 + 8
	if h != 0 {
		goto kt
	}
ku:
	F = mi
	mj = wq
	mk = mi
	ml = mh
	wr = wp
	goto e6
kr:
	m.StepsLeft = b - 1
	OR = Fn4978(m, wo)
	a = m.M
	b = m.StepsLeft
	OS = m.ExcPending
	if OS != 0 {
		goto a
	}
	wq = d
	mh = OR
	goto ks
kt:
	base.MemoryCopy(m, mi, l0, h)
	goto ku
e7:
	q = wn
	goto e8
e9:
	K = at
	mm = mj
	mn = 0
	mo = p
	goto fc
fa:
	base.MemoryCopy(m, fn, at, q)
	goto fb
fd:
	fo = d + 448
	mp = base.I32_wrap_i64(to)
	wt = 256 - mp
	if uint32(wt) < uint32(h) {
		goto kv
	}
	bB = h
kw:
	if bB != 0 {
		goto kx
	}
ky:
	tp = to + base.I64_extend_i32_u(bB)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = tp
	if uint64(tp) < 129 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn2055(m, fo, base.I32_wrap_i64(tp)&-128, x)
	a = m.M
	b = m.StepsLeft
	VU = *(*int64)(unsafe.Add(a, uint32(x)+80))
	Js = VU & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = Js
	wu = base.I32_wrap_i64(Js)
	if wu == 0 {
		goto Y
	}
	base.MemoryCopy(m, fo, fo+(bB+mp)&-128, wu)
Y:
	ch = F + bB
	aC = h - bB
	goto fe
kv:
	bB = wt
	goto kw
kx:
	base.MemoryCopy(m, fo+mp, F, bB)
	goto ky
M:
	ms = d + 448
	wz = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fr != 0 {
		goto kz
	}
kA:
	mt = fr + wz
	if uint32(mt) < 128 {
		mu = mt
		goto Z
	}
	wA = 128
	m.StepsLeft = b - 1
	Fn2055(m, ms, wA, x)
	a = m.M
	b = m.StepsLeft
	fs = mt - wA
	if fs == 0 {
		mu = fs
		goto Z
	}
	base.MemoryCopy(m, ms, d+576, fs)
	mu = fs
Z:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(mu)
	goto fh
kB:
	wy = fp
	fr = aC - (aC-1)&-128
	goto M
ff:
	if ch&7 == 0 {
		ww = aC & -128
		m.StepsLeft = b - 1
		Fn2055(m, ch, ww, x)
		a = m.M
		b = m.StepsLeft
		wx = ch + ww
		mr = aC & 127
		goto fg
	}
	wv = d + 448
	fp = ch
	mq = aC
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mq) < 129 {
		goto kB
	}
	fq = 128
	base.MemoryCopy(m, wv, fp, fq)
	m.StepsLeft = b - 1
	Fn2055(m, wv, fq, x)
	a = m.M
	b = m.StepsLeft
	fp = fp + fq
	mq = mq - fq
	goto kC
kz:
	base.MemoryCopy(m, ms+wz, wy, fr)
	goto kA
fi:
	ft = d + 448
	mv = base.I32_wrap_i64(tq)
	wB = 256 - mv
	if uint32(wB) < uint32(q) {
		goto kD
	}
	bC = q
kE:
	if bC != 0 {
		goto kF
	}
kG:
	tr = tq + base.I64_extend_i32_u(bC)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = tr
	if uint64(tr) < 129 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn2055(m, ft, base.I32_wrap_i64(tr)&-128, x)
	a = m.M
	b = m.StepsLeft
	VV = *(*int64)(unsafe.Add(a, uint32(x)+80))
	Jt = VV & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = Jt
	wC = base.I32_wrap_i64(Jt)
	if wC == 0 {
		goto aa
	}
	base.MemoryCopy(m, ft, ft+(bC+mv)&-128, wC)
aa:
	ci = K + bC
	aD = q - bC
	goto fj
kD:
	bC = wB
	goto kE
kF:
	base.MemoryCopy(m, ft+mv, K, bC)
	goto kG
N:
	my = d + 448
	wH = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fw != 0 {
		goto kH
	}
kI:
	mz = fw + wH
	if uint32(mz) < 128 {
		mA = mz
		goto ab
	}
	wI = 128
	m.StepsLeft = b - 1
	Fn2055(m, my, wI, x)
	a = m.M
	b = m.StepsLeft
	fx = mz - wI
	if fx == 0 {
		mA = fx
		goto ab
	}
	base.MemoryCopy(m, my, d+576, fx)
	mA = fx
ab:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(mA)
	goto fm
kJ:
	wG = fu
	fw = aD - (aD-1)&-128
	goto N
fk:
	if ci&7 == 0 {
		wE = aD & -128
		m.StepsLeft = b - 1
		Fn2055(m, ci, wE, x)
		a = m.M
		b = m.StepsLeft
		wF = ci + wE
		mx = aD & 127
		goto fl
	}
	wD = d + 448
	fu = ci
	mw = aD
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mw) < 129 {
		goto kJ
	}
	fv = 128
	base.MemoryCopy(m, wD, fu, fv)
	m.StepsLeft = b - 1
	Fn2055(m, wD, fv, x)
	a = m.M
	b = m.StepsLeft
	fu = fu + fv
	mw = mw - fv
	goto kK
kH:
	base.MemoryCopy(m, my+wH, wG, fw)
	goto kI
fn:
	fy = d + 104
	mB = base.I32_wrap_i64(ts)
	wJ = 256 - mB
	if uint32(wJ) < uint32(h) {
		goto kL
	}
	bD = h
kM:
	if bD != 0 {
		goto kN
	}
kO:
	tt = ts + base.I64_extend_i32_u(bD)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = tt
	if uint64(tt) < 129 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn2055(m, fy, base.I32_wrap_i64(tt)&-128, k)
	a = m.M
	b = m.StepsLeft
	VW = *(*int64)(unsafe.Add(a, uint32(k)+80))
	Ju = VW & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = Ju
	wK = base.I32_wrap_i64(Ju)
	if wK == 0 {
		goto ac
	}
	base.MemoryCopy(m, fy, fy+(bD+mB)&-128, wK)
ac:
	cj = F + bD
	aE = h - bD
	goto fo
kL:
	bD = wJ
	goto kM
kN:
	base.MemoryCopy(m, fy+mB, F, bD)
	goto kO
O:
	mE = d + 104
	wP = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fB != 0 {
		goto kP
	}
kQ:
	mF = fB + wP
	if uint32(mF) < 128 {
		mG = mF
		goto ad
	}
	wQ = 128
	m.StepsLeft = b - 1
	Fn2055(m, mE, wQ, k)
	a = m.M
	b = m.StepsLeft
	fC = mF - wQ
	if fC == 0 {
		mG = fC
		goto ad
	}
	base.MemoryCopy(m, mE, d+232, fC)
	mG = fC
ad:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(mG)
	goto fr
kR:
	wO = fz
	fB = aE - (aE-1)&-128
	goto O
fp:
	if cj&7 == 0 {
		wM = aE & -128
		m.StepsLeft = b - 1
		Fn2055(m, cj, wM, k)
		a = m.M
		b = m.StepsLeft
		wN = cj + wM
		mD = aE & 127
		goto fq
	}
	wL = d + 104
	fz = cj
	mC = aE
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mC) < 129 {
		goto kR
	}
	fA = 128
	base.MemoryCopy(m, wL, fz, fA)
	m.StepsLeft = b - 1
	Fn2055(m, wL, fA, k)
	a = m.M
	b = m.StepsLeft
	fz = fz + fA
	mC = mC - fA
	goto kS
kP:
	base.MemoryCopy(m, mE+wP, wO, fB)
	goto kQ
fs:
	fD = d + 104
	mH = base.I32_wrap_i64(tu)
	wR = 256 - mH
	if uint32(wR) < uint32(q) {
		goto kT
	}
	bE = q
kU:
	if bE != 0 {
		goto kV
	}
kW:
	tv = tu + base.I64_extend_i32_u(bE)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = tv
	if uint64(tv) < 129 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn2055(m, fD, base.I32_wrap_i64(tv)&-128, k)
	a = m.M
	b = m.StepsLeft
	VX = *(*int64)(unsafe.Add(a, uint32(k)+80))
	Jv = VX & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = Jv
	wS = base.I32_wrap_i64(Jv)
	if wS == 0 {
		goto ae
	}
	base.MemoryCopy(m, fD, fD+(bE+mH)&-128, wS)
ae:
	ck = K + bE
	aF = q - bE
	goto ft
kT:
	bE = wR
	goto kU
kV:
	base.MemoryCopy(m, fD+mH, K, bE)
	goto kW
P:
	mK = d + 104
	wX = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fG != 0 {
		goto kX
	}
kY:
	mL = fG + wX
	if uint32(mL) < 128 {
		mM = mL
		goto af
	}
	wY = 128
	m.StepsLeft = b - 1
	Fn2055(m, mK, wY, k)
	a = m.M
	b = m.StepsLeft
	fH = mL - wY
	if fH == 0 {
		mM = fH
		goto af
	}
	base.MemoryCopy(m, mK, d+232, fH)
	mM = fH
af:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(mM)
	goto fw
kZ:
	wW = fE
	fG = aF - (aF-1)&-128
	goto P
fu:
	if ck&7 == 0 {
		wU = aF & -128
		m.StepsLeft = b - 1
		Fn2055(m, ck, wU, k)
		a = m.M
		b = m.StepsLeft
		wV = ck + wU
		mJ = aF & 127
		goto fv
	}
	wT = d + 104
	fE = ck
	mI = aF
k0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mI) < 129 {
		goto kZ
	}
	fF = 128
	base.MemoryCopy(m, wT, fE, fF)
	m.StepsLeft = b - 1
	Fn2055(m, wT, fF, k)
	a = m.M
	b = m.StepsLeft
	fE = fE + fF
	mI = mI - fF
	goto k0
kX:
	base.MemoryCopy(m, mK+wX, wW, fG)
	goto kY
fx:
	fI = d + 104
	mN = base.I32_wrap_i64(tw)
	wZ = 256 - mN
	if uint32(wZ) < uint32(h) {
		goto k1
	}
	bF = h
k2:
	if bF != 0 {
		goto k3
	}
k4:
	tx = tw + base.I64_extend_i32_u(bF)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = tx
	if uint64(tx) < 129 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn2055(m, fI, base.I32_wrap_i64(tx)&-128, k)
	a = m.M
	b = m.StepsLeft
	VY = *(*int64)(unsafe.Add(a, uint32(k)+80))
	Jw = VY & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = Jw
	w0 = base.I32_wrap_i64(Jw)
	if w0 == 0 {
		goto ag
	}
	base.MemoryCopy(m, fI, fI+(bF+mN)&-128, w0)
ag:
	cl = F + bF
	aG = h - bF
	goto fy
k1:
	bF = wZ
	goto k2
k3:
	base.MemoryCopy(m, fI+mN, F, bF)
	goto k4
Q:
	mQ = d + 104
	w5 = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fL != 0 {
		goto k5
	}
k6:
	mR = fL + w5
	if uint32(mR) < 128 {
		mS = mR
		goto ah
	}
	w6 = 128
	m.StepsLeft = b - 1
	Fn2055(m, mQ, w6, k)
	a = m.M
	b = m.StepsLeft
	fM = mR - w6
	if fM == 0 {
		mS = fM
		goto ah
	}
	base.MemoryCopy(m, mQ, d+232, fM)
	mS = fM
ah:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(mS)
	goto fB
k7:
	w4 = fJ
	fL = aG - (aG-1)&-128
	goto Q
fz:
	if cl&7 == 0 {
		w2 = aG & -128
		m.StepsLeft = b - 1
		Fn2055(m, cl, w2, k)
		a = m.M
		b = m.StepsLeft
		w3 = cl + w2
		mP = aG & 127
		goto fA
	}
	w1 = d + 104
	fJ = cl
	mO = aG
k8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mO) < 129 {
		goto k7
	}
	fK = 128
	base.MemoryCopy(m, w1, fJ, fK)
	m.StepsLeft = b - 1
	Fn2055(m, w1, fK, k)
	a = m.M
	b = m.StepsLeft
	fJ = fJ + fK
	mO = mO - fK
	goto k8
k5:
	base.MemoryCopy(m, mQ+w5, w4, fL)
	goto k6
fC:
	Jz = Jy + 1
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = Jz
	bn = Jz
	goto fD
fE:
	fN = 240
	goto fF
fG:
	base.MemoryCopy(m, mT+w7, int32(9393280), w8)
	goto fH
fJ:
	bo = *(*int64)(unsafe.Add(a, uint32(k+ec)))
	JO = 56
	JP = 65280
	JQ = 40
	JR = 16711680
	JS = 24
	JT = 4278190080
	JU = 8
	*(*int64)(unsafe.Add(a, uint32(f+ec))) = bo<<(uint(JO)%64) | bo&JP<<(uint(JQ)%64) | (bo&JR<<(uint(JS)%64) | bo&JT<<(uint(JU)%64)) | (int64(uint64(bo)>>(uint(JU)%64))&JT | int64(uint64(bo)>>(uint(JS)%64))&JR | (int64(uint64(bo)>>(uint(JQ)%64))&JP | int64(uint64(bo)>>(uint(JO)%64))))
	ec = ec + 8
	goto fI
fL:
	fO = 64
	V = d + 360
	tz = *(*int64)(unsafe.Add(a, uint32(V)+80))
	if base.B2i32(tz == 0) == 0 {
		goto k9
	}
	co = f
	aH = fO
la:
	if 128 <= uint32(aH) {
		goto lb
	}
	xe = co
	mW = aH
lc:
	if mW != 0 {
		xf = xe
		fS = mW
		goto ai
	}
ld:
	bG = bG + -64
	goto fK
k9:
	fP = d + 448
	mU = base.I32_wrap_i64(tz)
	xa = 256 - mU
	if uint32(xa) < uint32(fO) {
		goto le
	}
	bH = fO
lf:
	if bH != 0 {
		goto lg
	}
lh:
	tA = tz + base.I64_extend_i32_u(bH)
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = tA
	if uint64(tA) < 129 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn2055(m, fP, base.I32_wrap_i64(tA)&-128, V)
	a = m.M
	b = m.StepsLeft
	VZ = *(*int64)(unsafe.Add(a, uint32(V)+80))
	JV = VZ & 127
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = JV
	xb = base.I32_wrap_i64(JV)
	if xb == 0 {
		goto aj
	}
	base.MemoryCopy(m, fP, fP+(bH+mU)&-128, xb)
aj:
	co = f + bH
	aH = fO - bH
	goto la
le:
	bH = xa
	goto lf
lg:
	base.MemoryCopy(m, fP+mU, f, bH)
	goto lh
ai:
	mX = d + 448
	xg = *(*int32)(unsafe.Add(a, uint32(V)+80))
	if fS != 0 {
		goto li
	}
lj:
	mY = fS + xg
	if uint32(mY) < 128 {
		mZ = mY
		goto ak
	}
	xh = 128
	m.StepsLeft = b - 1
	Fn2055(m, mX, xh, V)
	a = m.M
	b = m.StepsLeft
	fT = mY - xh
	if fT == 0 {
		mZ = fT
		goto ak
	}
	base.MemoryCopy(m, mX, d+576, fT)
	mZ = fT
ak:
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = base.I64_extend_i32_u(mZ)
	goto ld
lk:
	xf = fQ
	fS = aH - (aH-1)&-128
	goto ai
lb:
	if co&7 == 0 {
		xd = aH & -128
		m.StepsLeft = b - 1
		Fn2055(m, co, xd, V)
		a = m.M
		b = m.StepsLeft
		xe = co + xd
		mW = aH & 127
		goto lc
	}
	xc = d + 448
	fQ = co
	mV = aH
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mV) < 129 {
		goto lk
	}
	fR = 128
	base.MemoryCopy(m, xc, fQ, fR)
	m.StepsLeft = b - 1
	Fn2055(m, xc, fR, V)
	a = m.M
	b = m.StepsLeft
	fQ = fQ + fR
	mV = mV - fR
	goto ll
li:
	base.MemoryCopy(m, mX+xg, xf, fS)
	goto lj
fM:
	fU = d + 448
	m0 = base.I32_wrap_i64(tB)
	xi = 256 - m0
	if uint32(xi) < uint32(bG) {
		goto lm
	}
	bI = bG
ln:
	if bI != 0 {
		goto lo
	}
lp:
	tC = tB + base.I64_extend_i32_u(bI)
	*(*int64)(unsafe.Add(a, uint32(W)+80)) = tC
	if uint64(tC) < 129 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn2055(m, fU, base.I32_wrap_i64(tC)&-128, W)
	a = m.M
	b = m.StepsLeft
	V0 = *(*int64)(unsafe.Add(a, uint32(W)+80))
	JW = V0 & 127
	*(*int64)(unsafe.Add(a, uint32(W)+80)) = JW
	xj = base.I32_wrap_i64(JW)
	if xj == 0 {
		goto al
	}
	base.MemoryCopy(m, fU, fU+(bI+m0)&-128, xj)
al:
	cp = f + bI
	aI = bG - bI
	goto fN
lm:
	bI = xi
	goto ln
lo:
	base.MemoryCopy(m, fU+m0, f, bI)
	goto lp
R:
	m3 = d + 448
	xo = *(*int32)(unsafe.Add(a, uint32(W)+80))
	if fX != 0 {
		goto lq
	}
lr:
	m4 = fX + xo
	if uint32(m4) < 128 {
		m5 = m4
		goto am
	}
	xp = 128
	m.StepsLeft = b - 1
	Fn2055(m, m3, xp, W)
	a = m.M
	b = m.StepsLeft
	fY = m4 - xp
	if fY == 0 {
		m5 = fY
		goto am
	}
	base.MemoryCopy(m, m3, d+576, fY)
	m5 = fY
am:
	*(*int64)(unsafe.Add(a, uint32(W)+80)) = base.I64_extend_i32_u(m5)
	goto fQ
ls:
	xn = fV
	fX = aI - (aI-1)&-128
	goto R
fO:
	if cp&7 == 0 {
		xl = aI & -128
		m.StepsLeft = b - 1
		Fn2055(m, cp, xl, W)
		a = m.M
		b = m.StepsLeft
		xm = cp + xl
		m2 = aI & 127
		goto fP
	}
	xk = d + 448
	fV = cp
	m1 = aI
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(m1) < 129 {
		goto ls
	}
	fW = 128
	base.MemoryCopy(m, xk, fV, fW)
	m.StepsLeft = b - 1
	Fn2055(m, xk, fW, W)
	a = m.M
	b = m.StepsLeft
	fV = fV + fW
	m1 = m1 - fW
	goto lt
lq:
	base.MemoryCopy(m, m3+xo, xn, fX)
	goto lr
fS:
	if fZ&1 != 0 {
		goto lu
	}
	Y = d + 360
	tF = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	if base.B2i32(tF == 0) == 0 {
		goto lv
	}
	cr = F
	aK = h
lw:
	if 128 <= uint32(aK) {
		goto lx
	}
	xC = cr
	ne = aK
ly:
	if ne != 0 {
		xD = xC
		f9 = ne
		goto an
	}
ao:
	fZ = int32(uint32(fZ) >> 1)
	goto fR
lu:
	f0 = 64
	X = d + 360
	tD = *(*int64)(unsafe.Add(a, uint32(X)+80))
	if base.B2i32(tD == 0) == 0 {
		goto lz
	}
	cq = f
	aJ = f0
lA:
	if 128 <= uint32(aJ) {
		goto lB
	}
	xu = cq
	m8 = aJ
lC:
	if m8 != 0 {
		xv = xu
		f4 = m8
		goto ap
	}
lD:
	goto ao
lz:
	f1 = d + 448
	m6 = base.I32_wrap_i64(tD)
	xq = 256 - m6
	if uint32(xq) < uint32(f0) {
		goto lE
	}
	bJ = f0
lF:
	if bJ != 0 {
		goto lG
	}
lH:
	tE = tD + base.I64_extend_i32_u(bJ)
	*(*int64)(unsafe.Add(a, uint32(X)+80)) = tE
	if uint64(tE) < 129 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn2055(m, f1, base.I32_wrap_i64(tE)&-128, X)
	a = m.M
	b = m.StepsLeft
	V1 = *(*int64)(unsafe.Add(a, uint32(X)+80))
	JX = V1 & 127
	*(*int64)(unsafe.Add(a, uint32(X)+80)) = JX
	xr = base.I32_wrap_i64(JX)
	if xr == 0 {
		goto aq
	}
	base.MemoryCopy(m, f1, f1+(bJ+m6)&-128, xr)
aq:
	cq = f + bJ
	aJ = f0 - bJ
	goto lA
lE:
	bJ = xq
	goto lF
lG:
	base.MemoryCopy(m, f1+m6, f, bJ)
	goto lH
ap:
	m9 = d + 448
	xw = *(*int32)(unsafe.Add(a, uint32(X)+80))
	if f4 != 0 {
		goto lI
	}
lJ:
	na = f4 + xw
	if uint32(na) < 128 {
		nb = na
		goto ar
	}
	xx = 128
	m.StepsLeft = b - 1
	Fn2055(m, m9, xx, X)
	a = m.M
	b = m.StepsLeft
	f5 = na - xx
	if f5 == 0 {
		nb = f5
		goto ar
	}
	base.MemoryCopy(m, m9, d+576, f5)
	nb = f5
ar:
	*(*int64)(unsafe.Add(a, uint32(X)+80)) = base.I64_extend_i32_u(nb)
	goto lD
lK:
	xv = f2
	f4 = aJ - (aJ-1)&-128
	goto ap
lB:
	if cq&7 == 0 {
		xt = aJ & -128
		m.StepsLeft = b - 1
		Fn2055(m, cq, xt, X)
		a = m.M
		b = m.StepsLeft
		xu = cq + xt
		m8 = aJ & 127
		goto lC
	}
	xs = d + 448
	f2 = cq
	m7 = aJ
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(m7) < 129 {
		goto lK
	}
	f3 = 128
	base.MemoryCopy(m, xs, f2, f3)
	m.StepsLeft = b - 1
	Fn2055(m, xs, f3, X)
	a = m.M
	b = m.StepsLeft
	f2 = f2 + f3
	m7 = m7 - f3
	goto lL
lI:
	base.MemoryCopy(m, m9+xw, xv, f4)
	goto lJ
lv:
	f6 = d + 448
	nc = base.I32_wrap_i64(tF)
	xy = 256 - nc
	if uint32(xy) < uint32(h) {
		goto lM
	}
	bK = h
lN:
	if bK != 0 {
		goto lO
	}
lP:
	tG = tF + base.I64_extend_i32_u(bK)
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = tG
	if uint64(tG) < 129 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn2055(m, f6, base.I32_wrap_i64(tG)&-128, Y)
	a = m.M
	b = m.StepsLeft
	V2 = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	JY = V2 & 127
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = JY
	xz = base.I32_wrap_i64(JY)
	if xz == 0 {
		goto as
	}
	base.MemoryCopy(m, f6, f6+(bK+nc)&-128, xz)
as:
	cr = F + bK
	aK = h - bK
	goto lw
lM:
	bK = xy
	goto lN
lO:
	base.MemoryCopy(m, f6+nc, F, bK)
	goto lP
an:
	nf = d + 448
	xE = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	if f9 != 0 {
		goto lQ
	}
lR:
	ng = f9 + xE
	if uint32(ng) < 128 {
		nh = ng
		goto at
	}
	xF = 128
	m.StepsLeft = b - 1
	Fn2055(m, nf, xF, Y)
	a = m.M
	b = m.StepsLeft
	ga = ng - xF
	if ga == 0 {
		nh = ga
		goto at
	}
	base.MemoryCopy(m, nf, d+576, ga)
	nh = ga
at:
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = base.I64_extend_i32_u(nh)
	goto ao
lS:
	xD = f7
	f9 = aK - (aK-1)&-128
	goto an
lx:
	if cr&7 == 0 {
		xB = aK & -128
		m.StepsLeft = b - 1
		Fn2055(m, cr, xB, Y)
		a = m.M
		b = m.StepsLeft
		xC = cr + xB
		ne = aK & 127
		goto ly
	}
	xA = d + 448
	f7 = cr
	nd = aK
lT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nd) < 129 {
		goto lS
	}
	f8 = 128
	base.MemoryCopy(m, xA, f7, f8)
	m.StepsLeft = b - 1
	Fn2055(m, xA, f8, Y)
	a = m.M
	b = m.StepsLeft
	f7 = f7 + f8
	nd = nd - f8
	goto lT
lQ:
	base.MemoryCopy(m, nf+xE, xD, f9)
	goto lR
fT:
	J1 = J0 + 1
	*(*int64)(unsafe.Add(a, uint32(bL)+72)) = J1
	bp = J1
	goto fU
fV:
	gb = 240
	goto fW
fX:
	base.MemoryCopy(m, ni+xG, int32(9393280), xH)
	goto fY
f0:
	bq = *(*int64)(unsafe.Add(a, uint32(bL+ed)))
	Kg = 56
	Kh = 65280
	Ki = 40
	Kj = 16711680
	Kk = 24
	Kl = 4278190080
	Km = 8
	*(*int64)(unsafe.Add(a, uint32(f+ed))) = bq<<(uint(Kg)%64) | bq&Kh<<(uint(Ki)%64) | (bq&Kj<<(uint(Kk)%64) | bq&Kl<<(uint(Km)%64)) | (int64(uint64(bq)>>(uint(Km)%64))&Kl | int64(uint64(bq)>>(uint(Kk)%64))&Kj | (int64(uint64(bq)>>(uint(Ki)%64))&Kh | int64(uint64(bq)>>(uint(Kg)%64))))
	ed = ed + 8
	goto fZ
f2:
	Z = d + 16
	tJ = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	if base.B2i32(tJ == 0) == 0 {
		goto lU
	}
	cs = F
	aL = h
lV:
	if 128 <= uint32(aL) {
		goto lW
	}
	xN = cs
	nm = aL
lX:
	if nm != 0 {
		xO = xN
		gf = nm
		goto au
	}
lY:
	nj = nj - 1
	goto f1
lU:
	gc = d + 104
	nk = base.I32_wrap_i64(tJ)
	xJ = 256 - nk
	if uint32(xJ) < uint32(h) {
		goto lZ
	}
	bM = h
l0:
	if bM != 0 {
		goto l1
	}
l2:
	tK = tJ + base.I64_extend_i32_u(bM)
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = tK
	if uint64(tK) < 129 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn2055(m, gc, base.I32_wrap_i64(tK)&-128, Z)
	a = m.M
	b = m.StepsLeft
	V3 = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	Kn = V3 & 127
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = Kn
	xK = base.I32_wrap_i64(Kn)
	if xK == 0 {
		goto av
	}
	base.MemoryCopy(m, gc, gc+(bM+nk)&-128, xK)
av:
	cs = F + bM
	aL = h - bM
	goto lV
lZ:
	bM = xJ
	goto l0
l1:
	base.MemoryCopy(m, gc+nk, F, bM)
	goto l2
au:
	nn = d + 104
	xP = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	if gf != 0 {
		goto l3
	}
l4:
	no = gf + xP
	if uint32(no) < 128 {
		np = no
		goto aw
	}
	xQ = 128
	m.StepsLeft = b - 1
	Fn2055(m, nn, xQ, Z)
	a = m.M
	b = m.StepsLeft
	gg = no - xQ
	if gg == 0 {
		np = gg
		goto aw
	}
	base.MemoryCopy(m, nn, d+232, gg)
	np = gg
aw:
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = base.I64_extend_i32_u(np)
	goto lY
l5:
	xO = gd
	gf = aL - (aL-1)&-128
	goto au
lW:
	if cs&7 == 0 {
		xM = aL & -128
		m.StepsLeft = b - 1
		Fn2055(m, cs, xM, Z)
		a = m.M
		b = m.StepsLeft
		xN = cs + xM
		nm = aL & 127
		goto lX
	}
	xL = d + 104
	gd = cs
	nl = aL
l6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nl) < 129 {
		goto l5
	}
	ge = 128
	base.MemoryCopy(m, xL, gd, ge)
	m.StepsLeft = b - 1
	Fn2055(m, xL, ge, Z)
	a = m.M
	b = m.StepsLeft
	gd = gd + ge
	nl = nl - ge
	goto l6
l3:
	base.MemoryCopy(m, nn+xP, xO, gf)
	goto l4
f3:
	Kq = Kp + 1
	*(*int64)(unsafe.Add(a, uint32(bN)+72)) = Kq
	br = Kq
	goto f4
f5:
	gh = 240
	goto f6
f7:
	base.MemoryCopy(m, nq+xR, int32(9393280), xS)
	goto f8
ga:
	bs = *(*int64)(unsafe.Add(a, uint32(bN+ee)))
	KF = 56
	KG = 65280
	KH = 40
	KI = 16711680
	KJ = 24
	KK = 4278190080
	KL = 8
	*(*int64)(unsafe.Add(a, uint32(ct+ee))) = bs<<(uint(KF)%64) | bs&KG<<(uint(KH)%64) | (bs&KI<<(uint(KJ)%64) | bs&KK<<(uint(KL)%64)) | (int64(uint64(bs)>>(uint(KL)%64))&KK | int64(uint64(bs)>>(uint(KJ)%64))&KI | (int64(uint64(bs)>>(uint(KH)%64))&KG | int64(uint64(bs)>>(uint(KF)%64))))
	ee = ee + 8
	goto f9
gb:
	m.StepsLeft = b - 1
	OU = Fn4978(m, h)
	a = m.M
	b = m.StepsLeft
	OV = m.ExcPending
	if OV != 0 {
		goto a
	}
	xU = mm
	H = OU
	goto gc
ge:
	base.MemoryCopy(m, gi, ct, int32(64))
	xV = -64
	ef = ef + xV
	gi = gi - xV
	goto gd
gf:
	base.MemoryCopy(m, gi, ct, ef)
	goto gg
gi:
	aa = d + 16
	tN = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	if base.B2i32(tN == 0) == 0 {
		goto l7
	}
	cu = K
	aM = q
l8:
	if 128 <= uint32(aM) {
		goto l9
	}
	x0 = cu
	nv = aM
ma:
	if nv != 0 {
		x1 = x0
		gm = nv
		goto ax
	}
mb:
	ns = ns + 1
	goto gh
l7:
	gj = d + 104
	nt = base.I32_wrap_i64(tN)
	xW = 256 - nt
	if uint32(xW) < uint32(q) {
		goto mc
	}
	bO = q
md:
	if bO != 0 {
		goto me
	}
mf:
	tO = tN + base.I64_extend_i32_u(bO)
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = tO
	if uint64(tO) < 129 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn2055(m, gj, base.I32_wrap_i64(tO)&-128, aa)
	a = m.M
	b = m.StepsLeft
	V4 = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	KM = V4 & 127
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = KM
	xX = base.I32_wrap_i64(KM)
	if xX == 0 {
		goto ay
	}
	base.MemoryCopy(m, gj, gj+(bO+nt)&-128, xX)
ay:
	cu = K + bO
	aM = q - bO
	goto l8
mc:
	bO = xW
	goto md
me:
	base.MemoryCopy(m, gj+nt, K, bO)
	goto mf
ax:
	nw = d + 104
	x2 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	if gm != 0 {
		goto mg
	}
mh:
	nx = gm + x2
	if uint32(nx) < 128 {
		ny = nx
		goto az
	}
	x3 = 128
	m.StepsLeft = b - 1
	Fn2055(m, nw, x3, aa)
	a = m.M
	b = m.StepsLeft
	gn = nx - x3
	if gn == 0 {
		ny = gn
		goto az
	}
	base.MemoryCopy(m, nw, d+232, gn)
	ny = gn
az:
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = base.I64_extend_i32_u(ny)
	goto mb
mi:
	x1 = gk
	gm = aM - (aM-1)&-128
	goto ax
l9:
	if cu&7 == 0 {
		xZ = aM & -128
		m.StepsLeft = b - 1
		Fn2055(m, cu, xZ, aa)
		a = m.M
		b = m.StepsLeft
		x0 = cu + xZ
		nv = aM & 127
		goto ma
	}
	xY = d + 104
	gk = cu
	nu = aM
mj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nu) < 129 {
		goto mi
	}
	gl = 128
	base.MemoryCopy(m, xY, gk, gl)
	m.StepsLeft = b - 1
	Fn2055(m, xY, gl, aa)
	a = m.M
	b = m.StepsLeft
	gk = gk + gl
	nu = nu - gl
	goto mj
mg:
	base.MemoryCopy(m, nw+x2, x1, gm)
	goto mh
gj:
	KP = KO + 1
	*(*int64)(unsafe.Add(a, uint32(bP)+72)) = KP
	bt = KP
	goto gk
gl:
	gp = 240
	goto gm
gn:
	base.MemoryCopy(m, nz+x4, int32(9393280), x5)
	goto gp
gr:
	bu = *(*int64)(unsafe.Add(a, uint32(bP+eg)))
	K4 = 56
	K5 = 65280
	K6 = 40
	K7 = 16711680
	K8 = 24
	K9 = 4278190080
	La = 8
	*(*int64)(unsafe.Add(a, uint32(ct+eg))) = bu<<(uint(K4)%64) | bu&K5<<(uint(K6)%64) | (bu&K7<<(uint(K8)%64) | bu&K9<<(uint(La)%64)) | (int64(uint64(bu)>>(uint(La)%64))&K9 | int64(uint64(bu)>>(uint(K8)%64))&K7 | (int64(uint64(bu)>>(uint(K6)%64))&K5 | int64(uint64(bu)>>(uint(K4)%64))))
	eg = eg + 8
	goto gq
gs:
	base.MemoryCopy(m, cv, ct, q)
	goto gt
gv:
	OX = base.I32_div_u_s(aN, int32(7))
	x7 = 3
	OY = base.I32_div_u_s(aN, x7)
	tQ = 0
	*(*int64)(unsafe.Add(a, uint32(cn))) = tQ
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = tQ
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = tQ
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	x8 = aN & 1
	if x8 != 0 {
		goto mk
	}
	gv = 64
	ac = d + 360
	tT = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	if base.B2i32(tT == 0) == 0 {
		goto ml
	}
	cx = f
	aP = gv
mm:
	if 128 <= uint32(aP) {
		goto mn
	}
	yl = cx
	nI = aP
mo:
	if nI != 0 {
		ym = yl
		gz = nI
		goto aA
	}
aB:
	if aN != OY*x7 {
		goto mp
	}
mq:
	if OX*7 != aN {
		goto mr
	}
ms:
	if x8 != 0 {
		goto mt
	}
	ag = d + 360
	t1 = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	if base.B2i32(t1 == 0) == 0 {
		goto mu
	}
	cB = H
	aT = h
mv:
	if 128 <= uint32(aT) {
		goto mw
	}
	yR = cB
	n6 = aT
mx:
	if n6 != 0 {
		yS = yR
		gU = n6
		goto aC
	}
aD:
	bW = d + 360
	Lh = *(*int64)(unsafe.Add(a, uint32(bW)+64))
	t3 = *(*int64)(unsafe.Add(a, uint32(bW)+80))
	T = Lh + t3
	*(*int64)(unsafe.Add(a, uint32(bW)+64)) = T
	Li = *(*int64)(unsafe.Add(a, uint32(bW)+72))
	if uint64(T) < uint64(Lh) {
		goto my
	}
	bv = Li
mz:
	oa = d + 448
	if 111 < uint64(t3) {
		goto mA
	}
	gW = 112
mB:
	yV = base.I32_wrap_i64(t3)
	yW = gW - yV
	if yW != 0 {
		goto mC
	}
mD:
	yX = oa + gW
	Lk = 37
	Ll = 65280
	Lm = 21
	Ln = 16711680
	Lo = 5
	Lp = 4278190080
	Lq = 11
	Lr = 1095216660480
	Ls = 27
	Lt = 280375465082880
	Lu = 43
	Lv = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(yX+8))) = int64(uint64(T)>>53)&255 | (int64(uint64(T)>>(uint(Lk)%64))&Ll | (int64(uint64(T)>>(uint(Lm)%64))&Ln | (int64(uint64(T)>>(uint(Lo)%64))&Lp | (T<<(uint(Lq)%64)&Lr | (T<<(uint(Ls)%64)&Lt | (T<<(uint(Lu)%64)&Lv | T<<59))))))
	Lw = bv << 3
	Lx = 56
	*(*int64)(unsafe.Add(a, uint32(yX))) = int64(uint64(bv)>>(uint(Lk)%64))&Ll | (int64(uint64(bv)>>(uint(Lm)%64))&Ln | (int64(uint64(bv)>>(uint(Lo)%64))&Lp | (bv<<(uint(Lq)%64)&Lr | (bv<<(uint(Ls)%64)&Lt | (bv<<(uint(Lu)%64)&Lv | (Lw|int64(uint64(T)>>61))<<(uint(Lx)%64)))))) | int64(uint64(Lw)>>(uint(Lx)%64))
	m.StepsLeft = b - 1
	Fn2055(m, oa, gW+16, bW)
	a = m.M
	b = m.StepsLeft
	eh = 0
mE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eh != 64 {
		goto mF
	}
	aN = aN + 1
	goto gu
mk:
	ab = d + 360
	tR = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	if base.B2i32(tR == 0) == 0 {
		goto mG
	}
	cw = H
	aO = h
mH:
	if 128 <= uint32(aO) {
		goto mI
	}
	yd = cw
	nC = aO
mJ:
	if nC != 0 {
		ye = yd
		gt = nC
		goto aE
	}
mK:
	goto aB
mG:
	gq = d + 448
	nA = base.I32_wrap_i64(tR)
	x9 = 256 - nA
	if uint32(x9) < uint32(h) {
		goto mL
	}
	bQ = h
mM:
	if bQ != 0 {
		goto mN
	}
mO:
	tS = tR + base.I64_extend_i32_u(bQ)
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = tS
	if uint64(tS) < 129 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn2055(m, gq, base.I32_wrap_i64(tS)&-128, ab)
	a = m.M
	b = m.StepsLeft
	V5 = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	Lb = V5 & 127
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = Lb
	ya = base.I32_wrap_i64(Lb)
	if ya == 0 {
		goto aF
	}
	base.MemoryCopy(m, gq, gq+(bQ+nA)&-128, ya)
aF:
	cw = H + bQ
	aO = h - bQ
	goto mH
mL:
	bQ = x9
	goto mM
mN:
	base.MemoryCopy(m, gq+nA, H, bQ)
	goto mO
aE:
	nD = d + 448
	yf = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	if gt != 0 {
		goto mP
	}
mQ:
	nE = gt + yf
	if uint32(nE) < 128 {
		nF = nE
		goto aG
	}
	yg = 128
	m.StepsLeft = b - 1
	Fn2055(m, nD, yg, ab)
	a = m.M
	b = m.StepsLeft
	gu = nE - yg
	if gu == 0 {
		nF = gu
		goto aG
	}
	base.MemoryCopy(m, nD, d+576, gu)
	nF = gu
aG:
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = base.I64_extend_i32_u(nF)
	goto mK
mR:
	ye = gr
	gt = aO - (aO-1)&-128
	goto aE
mI:
	if cw&7 == 0 {
		yc = aO & -128
		m.StepsLeft = b - 1
		Fn2055(m, cw, yc, ab)
		a = m.M
		b = m.StepsLeft
		yd = cw + yc
		nC = aO & 127
		goto mJ
	}
	yb = d + 448
	gr = cw
	nB = aO
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nB) < 129 {
		goto mR
	}
	gs = 128
	base.MemoryCopy(m, yb, gr, gs)
	m.StepsLeft = b - 1
	Fn2055(m, yb, gs, ab)
	a = m.M
	b = m.StepsLeft
	gr = gr + gs
	nB = nB - gs
	goto mS
mP:
	base.MemoryCopy(m, nD+yf, ye, gt)
	goto mQ
ml:
	gw = d + 448
	nG = base.I32_wrap_i64(tT)
	yh = 256 - nG
	if uint32(yh) < uint32(gv) {
		goto mT
	}
	bR = gv
mU:
	if bR != 0 {
		goto mV
	}
mW:
	tU = tT + base.I64_extend_i32_u(bR)
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = tU
	if uint64(tU) < 129 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn2055(m, gw, base.I32_wrap_i64(tU)&-128, ac)
	a = m.M
	b = m.StepsLeft
	V6 = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	Lc = V6 & 127
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = Lc
	yi = base.I32_wrap_i64(Lc)
	if yi == 0 {
		goto aH
	}
	base.MemoryCopy(m, gw, gw+(bR+nG)&-128, yi)
aH:
	cx = f + bR
	aP = gv - bR
	goto mm
mT:
	bR = yh
	goto mU
mV:
	base.MemoryCopy(m, gw+nG, f, bR)
	goto mW
aA:
	nJ = d + 448
	yn = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	if gz != 0 {
		goto mX
	}
mY:
	nK = gz + yn
	if uint32(nK) < 128 {
		nL = nK
		goto aI
	}
	yo = 128
	m.StepsLeft = b - 1
	Fn2055(m, nJ, yo, ac)
	a = m.M
	b = m.StepsLeft
	gA = nK - yo
	if gA == 0 {
		nL = gA
		goto aI
	}
	base.MemoryCopy(m, nJ, d+576, gA)
	nL = gA
aI:
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = base.I64_extend_i32_u(nL)
	goto aB
mZ:
	ym = gx
	gz = aP - (aP-1)&-128
	goto aA
mn:
	if cx&7 == 0 {
		yk = aP & -128
		m.StepsLeft = b - 1
		Fn2055(m, cx, yk, ac)
		a = m.M
		b = m.StepsLeft
		yl = cx + yk
		nI = aP & 127
		goto mo
	}
	yj = d + 448
	gx = cx
	nH = aP
m0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nH) < 129 {
		goto mZ
	}
	gy = 128
	base.MemoryCopy(m, yj, gx, gy)
	m.StepsLeft = b - 1
	Fn2055(m, yj, gy, ac)
	a = m.M
	b = m.StepsLeft
	gx = gx + gy
	nH = nH - gy
	goto m0
mX:
	base.MemoryCopy(m, nJ+yn, ym, gz)
	goto mY
mp:
	ad = d + 360
	tV = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	if base.B2i32(tV == 0) == 0 {
		goto m1
	}
	cy = cv
	aQ = q
m2:
	if 128 <= uint32(aQ) {
		goto m3
	}
	yt = cy
	nO = aQ
m4:
	if nO != 0 {
		yu = yt
		gE = nO
		goto aJ
	}
m5:
	goto mq
m1:
	gB = d + 448
	nM = base.I32_wrap_i64(tV)
	yp = 256 - nM
	if uint32(yp) < uint32(q) {
		goto m6
	}
	bS = q
m7:
	if bS != 0 {
		goto m8
	}
m9:
	tW = tV + base.I64_extend_i32_u(bS)
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = tW
	if uint64(tW) < 129 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn2055(m, gB, base.I32_wrap_i64(tW)&-128, ad)
	a = m.M
	b = m.StepsLeft
	V7 = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	Ld = V7 & 127
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = Ld
	yq = base.I32_wrap_i64(Ld)
	if yq == 0 {
		goto aK
	}
	base.MemoryCopy(m, gB, gB+(bS+nM)&-128, yq)
aK:
	cy = cv + bS
	aQ = q - bS
	goto m2
m6:
	bS = yp
	goto m7
m8:
	base.MemoryCopy(m, gB+nM, cv, bS)
	goto m9
aJ:
	nP = d + 448
	yv = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	if gE != 0 {
		goto na
	}
nb:
	nQ = gE + yv
	if uint32(nQ) < 128 {
		nR = nQ
		goto aL
	}
	yw = 128
	m.StepsLeft = b - 1
	Fn2055(m, nP, yw, ad)
	a = m.M
	b = m.StepsLeft
	gF = nQ - yw
	if gF == 0 {
		nR = gF
		goto aL
	}
	base.MemoryCopy(m, nP, d+576, gF)
	nR = gF
aL:
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = base.I64_extend_i32_u(nR)
	goto m5
nc:
	yu = gC
	gE = aQ - (aQ-1)&-128
	goto aJ
m3:
	if cy&7 == 0 {
		ys = aQ & -128
		m.StepsLeft = b - 1
		Fn2055(m, cy, ys, ad)
		a = m.M
		b = m.StepsLeft
		yt = cy + ys
		nO = aQ & 127
		goto m4
	}
	yr = d + 448
	gC = cy
	nN = aQ
nd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nN) < 129 {
		goto nc
	}
	gD = 128
	base.MemoryCopy(m, yr, gC, gD)
	m.StepsLeft = b - 1
	Fn2055(m, yr, gD, ad)
	a = m.M
	b = m.StepsLeft
	gC = gC + gD
	nN = nN - gD
	goto nd
na:
	base.MemoryCopy(m, nP+yv, yu, gE)
	goto nb
mr:
	ae = d + 360
	tX = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	if base.B2i32(tX == 0) == 0 {
		goto ne
	}
	cz = H
	aR = h
nf:
	if 128 <= uint32(aR) {
		goto ng
	}
	yB = cz
	nU = aR
nh:
	if nU != 0 {
		yC = yB
		gJ = nU
		goto aM
	}
ni:
	goto ms
ne:
	gG = d + 448
	nS = base.I32_wrap_i64(tX)
	yx = 256 - nS
	if uint32(yx) < uint32(h) {
		goto nj
	}
	bT = h
nk:
	if bT != 0 {
		goto nl
	}
nm:
	tY = tX + base.I64_extend_i32_u(bT)
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = tY
	if uint64(tY) < 129 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn2055(m, gG, base.I32_wrap_i64(tY)&-128, ae)
	a = m.M
	b = m.StepsLeft
	V8 = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	Le = V8 & 127
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = Le
	yy = base.I32_wrap_i64(Le)
	if yy == 0 {
		goto aN
	}
	base.MemoryCopy(m, gG, gG+(bT+nS)&-128, yy)
aN:
	cz = H + bT
	aR = h - bT
	goto nf
nj:
	bT = yx
	goto nk
nl:
	base.MemoryCopy(m, gG+nS, H, bT)
	goto nm
aM:
	nV = d + 448
	yD = *(*int32)(unsafe.Add(a, uint32(ae)+80))
	if gJ != 0 {
		goto nn
	}
no:
	nW = gJ + yD
	if uint32(nW) < 128 {
		nX = nW
		goto aO
	}
	yE = 128
	m.StepsLeft = b - 1
	Fn2055(m, nV, yE, ae)
	a = m.M
	b = m.StepsLeft
	gK = nW - yE
	if gK == 0 {
		nX = gK
		goto aO
	}
	base.MemoryCopy(m, nV, d+576, gK)
	nX = gK
aO:
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = base.I64_extend_i32_u(nX)
	goto ni
np:
	yC = gH
	gJ = aR - (aR-1)&-128
	goto aM
ng:
	if cz&7 == 0 {
		yA = aR & -128
		m.StepsLeft = b - 1
		Fn2055(m, cz, yA, ae)
		a = m.M
		b = m.StepsLeft
		yB = cz + yA
		nU = aR & 127
		goto nh
	}
	yz = d + 448
	gH = cz
	nT = aR
nq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nT) < 129 {
		goto np
	}
	gI = 128
	base.MemoryCopy(m, yz, gH, gI)
	m.StepsLeft = b - 1
	Fn2055(m, yz, gI, ae)
	a = m.M
	b = m.StepsLeft
	gH = gH + gI
	nT = nT - gI
	goto nq
nn:
	base.MemoryCopy(m, nV+yD, yC, gJ)
	goto no
mt:
	gL = 64
	af = d + 360
	tZ = *(*int64)(unsafe.Add(a, uint32(af)+80))
	if base.B2i32(tZ == 0) == 0 {
		goto nr
	}
	cA = f
	aS = gL
ns:
	if 128 <= uint32(aS) {
		goto nt
	}
	yJ = cA
	n0 = aS
nu:
	if n0 != 0 {
		yK = yJ
		gP = n0
		goto aP
	}
nv:
	goto aD
nr:
	gM = d + 448
	nY = base.I32_wrap_i64(tZ)
	yF = 256 - nY
	if uint32(yF) < uint32(gL) {
		goto nw
	}
	bU = gL
nx:
	if bU != 0 {
		goto ny
	}
nz:
	t0 = tZ + base.I64_extend_i32_u(bU)
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = t0
	if uint64(t0) < 129 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn2055(m, gM, base.I32_wrap_i64(t0)&-128, af)
	a = m.M
	b = m.StepsLeft
	V9 = *(*int64)(unsafe.Add(a, uint32(af)+80))
	Lf = V9 & 127
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = Lf
	yG = base.I32_wrap_i64(Lf)
	if yG == 0 {
		goto aQ
	}
	base.MemoryCopy(m, gM, gM+(bU+nY)&-128, yG)
aQ:
	cA = f + bU
	aS = gL - bU
	goto ns
nw:
	bU = yF
	goto nx
ny:
	base.MemoryCopy(m, gM+nY, f, bU)
	goto nz
aP:
	n1 = d + 448
	yL = *(*int32)(unsafe.Add(a, uint32(af)+80))
	if gP != 0 {
		goto nA
	}
nB:
	n2 = gP + yL
	if uint32(n2) < 128 {
		n3 = n2
		goto aR
	}
	yM = 128
	m.StepsLeft = b - 1
	Fn2055(m, n1, yM, af)
	a = m.M
	b = m.StepsLeft
	gQ = n2 - yM
	if gQ == 0 {
		n3 = gQ
		goto aR
	}
	base.MemoryCopy(m, n1, d+576, gQ)
	n3 = gQ
aR:
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = base.I64_extend_i32_u(n3)
	goto nv
nC:
	yK = gN
	gP = aS - (aS-1)&-128
	goto aP
nt:
	if cA&7 == 0 {
		yI = aS & -128
		m.StepsLeft = b - 1
		Fn2055(m, cA, yI, af)
		a = m.M
		b = m.StepsLeft
		yJ = cA + yI
		n0 = aS & 127
		goto nu
	}
	yH = d + 448
	gN = cA
	nZ = aS
nD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nZ) < 129 {
		goto nC
	}
	gO = 128
	base.MemoryCopy(m, yH, gN, gO)
	m.StepsLeft = b - 1
	Fn2055(m, yH, gO, af)
	a = m.M
	b = m.StepsLeft
	gN = gN + gO
	nZ = nZ - gO
	goto nD
nA:
	base.MemoryCopy(m, n1+yL, yK, gP)
	goto nB
mu:
	gR = d + 448
	n4 = base.I32_wrap_i64(t1)
	yN = 256 - n4
	if uint32(yN) < uint32(h) {
		goto nE
	}
	bV = h
nF:
	if bV != 0 {
		goto nG
	}
nH:
	t2 = t1 + base.I64_extend_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = t2
	if uint64(t2) < 129 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn2055(m, gR, base.I32_wrap_i64(t2)&-128, ag)
	a = m.M
	b = m.StepsLeft
	Wa = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	Lg = Wa & 127
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = Lg
	yO = base.I32_wrap_i64(Lg)
	if yO == 0 {
		goto aS
	}
	base.MemoryCopy(m, gR, gR+(bV+n4)&-128, yO)
aS:
	cB = H + bV
	aT = h - bV
	goto mv
nE:
	bV = yN
	goto nF
nG:
	base.MemoryCopy(m, gR+n4, H, bV)
	goto nH
aC:
	n7 = d + 448
	yT = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	if gU != 0 {
		goto nI
	}
nJ:
	n8 = gU + yT
	if uint32(n8) < 128 {
		n9 = n8
		goto aT
	}
	yU = 128
	m.StepsLeft = b - 1
	Fn2055(m, n7, yU, ag)
	a = m.M
	b = m.StepsLeft
	gV = n8 - yU
	if gV == 0 {
		n9 = gV
		goto aT
	}
	base.MemoryCopy(m, n7, d+576, gV)
	n9 = gV
aT:
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = base.I64_extend_i32_u(n9)
	goto aD
nK:
	yS = gS
	gU = aT - (aT-1)&-128
	goto aC
mw:
	if cB&7 == 0 {
		yQ = aT & -128
		m.StepsLeft = b - 1
		Fn2055(m, cB, yQ, ag)
		a = m.M
		b = m.StepsLeft
		yR = cB + yQ
		n6 = aT & 127
		goto mx
	}
	yP = d + 448
	gS = cB
	n5 = aT
nL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n5) < 129 {
		goto nK
	}
	gT = 128
	base.MemoryCopy(m, yP, gS, gT)
	m.StepsLeft = b - 1
	Fn2055(m, yP, gT, ag)
	a = m.M
	b = m.StepsLeft
	gS = gS + gT
	n5 = n5 - gT
	goto nL
nI:
	base.MemoryCopy(m, n7+yT, yS, gU)
	goto nJ
my:
	Lj = Li + 1
	*(*int64)(unsafe.Add(a, uint32(bW)+72)) = Lj
	bv = Lj
	goto mz
mA:
	gW = 240
	goto mB
mC:
	base.MemoryCopy(m, oa+yV, int32(9393280), yW)
	goto mD
mF:
	bw = *(*int64)(unsafe.Add(a, uint32(bW+eh)))
	Ly = 56
	Lz = 65280
	LA = 40
	LB = 16711680
	LC = 24
	LD = 4278190080
	LE = 8
	*(*int64)(unsafe.Add(a, uint32(f+eh))) = bw<<(uint(Ly)%64) | bw&Lz<<(uint(LA)%64) | (bw&LB<<(uint(LC)%64) | bw&LD<<(uint(LE)%64)) | (int64(uint64(bw)>>(uint(LE)%64))&LD | int64(uint64(bw)>>(uint(LC)%64))&LB | (int64(uint64(bw)>>(uint(LA)%64))&Lz | int64(uint64(bw)>>(uint(Ly)%64))))
	eh = eh + 8
	goto mE
gw:
	y0 = yZ
	goto gx
gy:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l9
	*(*int32)(unsafe.Add(a, uint32(d))) = 9392564
	y1 = 120
	m.StepsLeft = b - 1
	y2 = Fn880(m, oc, y1, 8708023, d)
	a = m.M
	b = m.StepsLeft
	O0 = m.ExcPending
	if O0 != 0 {
		goto a
	}
	gX = y1 - y2
	y3 = oc + y2
	goto gz
gA:
	od = gX
	goto gB
gC:
	ei = od
	goto gD
gE:
	y6 = y5
	goto gF
gG:
	O2 = 36
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(O2)
	y7 = 1
	y8 = oe + y7
	y9 = of - y7
	goto gH
gJ:
	oj = 1
	O6 = int32(*(*uint8)(unsafe.Add(a, uint32(oh&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(gY))) = uint8(O6)
	gY = gY + oj
	og = og - oj
	gZ = gZ - oj
	oh = int32(uint32(oh) >> 6)
	goto gI
gL:
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(ok&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(Pa)
	zc = 1
	g0 = g0 + zc
	g1 = g1 - zc
	ok = int32(uint32(ok) >> 6)
	goto gK
gN:
	Pe = int32(*(*uint8)(unsafe.Add(a, uint32(ol&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(Pe)
	zf = 1
	g2 = g2 + zf
	g3 = g3 - zf
	ol = int32(uint32(ol) >> 6)
	goto gM
gP:
	op = 1
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(on&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(Pi)
	g4 = g4 + op
	om = om - op
	g5 = g5 - op
	on = int32(uint32(on) >> 6)
	goto gO
gR:
	Pm = int32(*(*uint8)(unsafe.Add(a, uint32(oq&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(Pm)
	zi = 1
	g6 = g6 + zi
	g7 = g7 - zi
	oq = int32(uint32(oq) >> 6)
	goto gQ
gT:
	Pq = int32(*(*uint8)(unsafe.Add(a, uint32(or&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(Pq)
	zl = 1
	g8 = g8 + zl
	g9 = g9 - zl
	or = int32(uint32(or) >> 6)
	goto gS
gV:
	ov = 1
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(ot&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(ha))) = uint8(Pu)
	ha = ha + ov
	os = os - ov
	hb = hb - ov
	ot = int32(uint32(ot) >> 6)
	goto gU
gX:
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(ow&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hc))) = uint8(Py)
	zo = 1
	hc = hc + zo
	hd = hd - zo
	ow = int32(uint32(ow) >> 6)
	goto gW
gZ:
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(ox&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(he))) = uint8(PC)
	zr = 1
	he = he + zr
	hf = hf - zr
	ox = int32(uint32(ox) >> 6)
	goto gY
g1:
	oB = 1
	PG = int32(*(*uint8)(unsafe.Add(a, uint32(oz&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(PG)
	hg = hg + oB
	oy = oy - oB
	hh = hh - oB
	oz = int32(uint32(oz) >> 6)
	goto g0
g3:
	PK = int32(*(*uint8)(unsafe.Add(a, uint32(oC&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(PK)
	zu = 1
	hi = hi + zu
	hj = hj - zu
	oC = int32(uint32(oC) >> 6)
	goto g2
g5:
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(oD&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(PO)
	zx = 1
	hk = hk + zx
	hl = hl - zx
	oD = int32(uint32(oD) >> 6)
	goto g4
g7:
	oH = 1
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(oF&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(PS)
	hm = hm + oH
	oE = oE - oH
	hn = hn - oH
	oF = int32(uint32(oF) >> 6)
	goto g6
g9:
	PW = int32(*(*uint8)(unsafe.Add(a, uint32(oI&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(PW)
	zA = 1
	ho = ho + zA
	hp = hp - zA
	oI = int32(uint32(oI) >> 6)
	goto g8
hb:
	P0 = int32(*(*uint8)(unsafe.Add(a, uint32(oJ&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hq))) = uint8(P0)
	zD = 1
	hq = hq + zD
	hr = hr - zD
	oJ = int32(uint32(oJ) >> 6)
	goto ha
hd:
	oN = 1
	P4 = int32(*(*uint8)(unsafe.Add(a, uint32(oL&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(P4)
	hs = hs + oN
	oK = oK - oN
	ht = ht - oN
	oL = int32(uint32(oL) >> 6)
	goto hc
hf:
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(oO&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(P8)
	zG = 1
	hu = hu + zG
	hv = hv - zG
	oO = int32(uint32(oO) >> 6)
	goto he
hh:
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(oP&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(Qc)
	zJ = 1
	hw = hw + zJ
	hx = hx - zJ
	oP = int32(uint32(oP) >> 6)
	goto hg
hj:
	oT = 1
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(oR&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(Qg)
	hy = hy + oT
	oQ = oQ - oT
	hz = hz - oT
	oR = int32(uint32(oR) >> 6)
	goto hi
hl:
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(oU&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(Qk)
	zM = 1
	hA = hA + zM
	hB = hB - zM
	oU = int32(uint32(oU) >> 6)
	goto hk
hn:
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(oV&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(Qo)
	zP = 1
	hC = hC + zP
	hD = hD - zP
	oV = int32(uint32(oV) >> 6)
	goto hm
hp:
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(oW&63)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(zQ))) = uint8(Qq)
	zS = 1
	hE = hE + zS
	hF = hF - zS
	oW = int32(uint32(oW) >> 6)
	goto ho
hq:
	*(*int32)(unsafe.Add(a, _consts[51])) = 68
	oX = zT
	goto hr
hs:
	LH = LG + 1
	*(*int64)(unsafe.Add(a, uint32(aU)+72)) = LH
	bx = LH
	goto ht
hu:
	hG = 240
	goto hv
hw:
	base.MemoryCopy(m, oY+zU, int32(9393280), zV)
	goto hx
hz:
	by = *(*int64)(unsafe.Add(a, uint32(aU+ej)))
	LW = 56
	LX = 65280
	LY = 40
	LZ = 16711680
	L0 = 24
	L3 = 4278190080
	L4 = 8
	*(*int64)(unsafe.Add(a, uint32(f+ej))) = by<<(uint(LW)%64) | by&LX<<(uint(LY)%64) | (by&LZ<<(uint(L0)%64) | by&L3<<(uint(L4)%64)) | (int64(uint64(by)>>(uint(L4)%64))&L3 | int64(uint64(by)>>(uint(L0)%64))&LZ | (int64(uint64(by)>>(uint(LY)%64))&LX | int64(uint64(by)>>(uint(LW)%64))))
	ej = ej + 8
	goto hy
hA:
	base.MemoryFill(m, H, int32(0), h)
	goto hB
hC:
	base.MemoryFill(m, cv, int32(0), q)
	goto hD
hE:
	if h != 0 {
		goto nM
	}
nN:
	goto hF
nM:
	base.MemoryFill(m, mk, int32(0), h)
	goto nN
hG:
	if q != 0 {
		goto nO
	}
nP:
	goto hH
nO:
	base.MemoryFill(m, mn, int32(0), q)
	goto nP
hI:
	m.StepsLeft = b - 1
	Fn4930(m, ml)
	a = m.M
	b = m.StepsLeft
	Qs = m.ExcPending
	if Qs != 0 {
		goto a
	}
	goto hJ
hK:
	m.StepsLeft = b - 1
	Fn4930(m, mo)
	a = m.M
	b = m.StepsLeft
	Qt = m.ExcPending
	if Qt != 0 {
		goto a
	}
	goto hL
hM:
	base.MemoryFill(m, aA, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4930(m, aA)
	a = m.M
	b = m.StepsLeft
	Qv = m.ExcPending
	if Qv != 0 {
		goto a
	}
	A = p
	goto b
hN:
	base.MemoryCopy(m, zZ, aA, ek)
	goto hO
nQ:
	rP = 0
	goto K
ci:
	o0 = 36 - z1
	goto D
cj:
	o0 = 53 - z2
	goto D
ck:
	z3 = 0
	goto cl
cm:
	Ac = z4
	Ad = 0
	goto cp
cq:
	au = em
	o5 = z0
	Aj = 0
	goto ct
cr:
	if uint32(Ae-1000000000) < 3294968296 {
		goto nQ
	}
	Ah = Af + 1
	Ai = Ae
	goto cs
nR:
	kD = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = kD
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = kD
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = kD
	*(*int64)(unsafe.Add(a, uint32(aW))) = kD
	o7 = 8708083
	o8 = o6
nS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ak = aW + int32(uint32(o8)>>3)&28
	QJ = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Al = 1
	*(*int32)(unsafe.Add(a, uint32(Ak))) = int32(int64(QJ) | int64(Al<<(uint(o8)%32)))
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(o7))))
	if Am != 0 {
		o7 = o7 + Al
		o8 = Am
		goto nS
	}
	An = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if An == 0 {
		hI = au
		goto g
	}
	o9 = au
	pa = An
nT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QK = *(*int32)(unsafe.Add(a, uint32(aW+int32(uint32(pa)>>3)&28)))
	if int32(uint32(QK)>>(uint(pa)%32))&1 != 0 {
		hI = o9
		goto g
	}
	pb = o9 + 1
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(pb))))
	if Ao != 0 {
		o9 = pb
		pa = Ao
		goto nT
	}
	hI = pb
	goto g
cu:
	QH = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if QH != 0 {
		goto nR
	}
	goto cv
cw:
	Aq = i + 4
	Ar = base.B2i32(uint32(Aq) < 32769)
	if Ar == 0 {
		goto nU
	}
	pc = e - (i+19)&-16
	m.G0 = pc
	As = pc
	pd = pc
nV:
	pe = pd&-4 + 4
	if i != 0 {
		goto nW
	}
nX:
	G = pe
	pf = As
	pg = pe
	ph = pd
	At = Ar
	goto cx
nU:
	m.StepsLeft = b - 1
	QL = Fn4978(m, Aq)
	a = m.M
	b = m.StepsLeft
	QM = m.ExcPending
	if QM != 0 {
		goto a
	}
	As = e
	pd = QL
	goto nV
nW:
	base.MemoryCopy(m, pe, l0, i)
	goto nX
cy:
	r = Ap
	goto cz
cA:
	hJ = pf - (r+20)&-16
	hK = hJ + 4
	m.G0 = hJ
	if r != 0 {
		goto nY
	}
nZ:
	QN = 0
	*(*uint8)(unsafe.Add(a, uint32(hK+r))) = uint8(QN)
	L = hK
	pi = hJ
	pj = hK
	pk = hJ
	goto cB
nY:
	base.MemoryCopy(m, hK, au, r)
	goto nZ
cC:
	hM = e + 224
	Av = 128 - hL
	if uint32(Av) < uint32(i) {
		goto n0
	}
	cC = i
n1:
	if cC != 0 {
		goto n2
	}
n3:
	pl = cC + hL
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pl
	if uint32(pl) < 65 {
		goto aU
	}
	Aw = pl & -64
	m.StepsLeft = b - 1
	Fn2052(m, hM, Aw, y)
	a = m.M
	b = m.StepsLeft
	QO = *(*int32)(unsafe.Add(a, uint32(y)+40))
	pm = QO & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pm
	if pm == 0 {
		goto aU
	}
	base.MemoryCopy(m, hM, hM+Aw, pm)
aU:
	cD = G + cC
	aX = i - cC
	goto cD
n0:
	cC = Av
	goto n1
n2:
	base.MemoryCopy(m, hM+hL, G, cC)
	goto n3
E:
	pp = e + 224
	AD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hO != 0 {
		goto n4
	}
n5:
	pq = hO + AD
	if uint32(pq) < 64 {
		pr = pq
		goto aV
	}
	m.StepsLeft = b - 1
	Fn2052(m, pp, 64, y)
	a = m.M
	b = m.StepsLeft
	hP = pq + -64
	if hP == 0 {
		pr = hP
		goto aV
	}
	base.MemoryCopy(m, pp, e+288, hP)
	pr = hP
aV:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pr
	goto cG
n6:
	AC = hN
	hO = aX - (aX-1)&-64
	goto E
cE:
	if cD&3 == 0 {
		AA = aX & -64
		m.StepsLeft = b - 1
		Fn2052(m, cD, AA, y)
		a = m.M
		b = m.StepsLeft
		AB = cD + AA
		po = aX & 63
		goto cF
	}
	Ax = e + 224
	hN = cD
	pn = aX
n7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pn) < 65 {
		goto n6
	}
	Ay = 64
	base.MemoryCopy(m, Ax, hN, Ay)
	m.StepsLeft = b - 1
	Fn2052(m, Ax, Ay, y)
	a = m.M
	b = m.StepsLeft
	Az = -64
	hN = hN - Az
	pn = pn + Az
	goto n7
n4:
	base.MemoryCopy(m, pp+AD, AC, hO)
	goto n5
cH:
	hR = e + 224
	AE = 128 - hQ
	if uint32(AE) < uint32(r) {
		goto n8
	}
	cE = r
n9:
	if cE != 0 {
		goto oa
	}
ob:
	ps = cE + hQ
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = ps
	if uint32(ps) < 65 {
		goto aW
	}
	AF = ps & -64
	m.StepsLeft = b - 1
	Fn2052(m, hR, AF, y)
	a = m.M
	b = m.StepsLeft
	QP = *(*int32)(unsafe.Add(a, uint32(y)+40))
	pt = QP & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pt
	if pt == 0 {
		goto aW
	}
	base.MemoryCopy(m, hR, hR+AF, pt)
aW:
	cF = L + cE
	aY = r - cE
	goto cI
n8:
	cE = AE
	goto n9
oa:
	base.MemoryCopy(m, hR+hQ, L, cE)
	goto ob
F:
	pw = e + 224
	AM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hT != 0 {
		goto oc
	}
od:
	px = hT + AM
	if uint32(px) < 64 {
		py = px
		goto aX
	}
	m.StepsLeft = b - 1
	Fn2052(m, pw, 64, y)
	a = m.M
	b = m.StepsLeft
	hU = px + -64
	if hU == 0 {
		py = hU
		goto aX
	}
	base.MemoryCopy(m, pw, e+288, hU)
	py = hU
aX:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = py
	goto cL
oe:
	AL = hS
	hT = aY - (aY-1)&-64
	goto F
cJ:
	if cF&3 == 0 {
		AJ = aY & -64
		m.StepsLeft = b - 1
		Fn2052(m, cF, AJ, y)
		a = m.M
		b = m.StepsLeft
		AK = cF + AJ
		pv = aY & 63
		goto cK
	}
	AG = e + 224
	hS = cF
	pu = aY
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pu) < 65 {
		goto oe
	}
	AH = 64
	base.MemoryCopy(m, AG, hS, AH)
	m.StepsLeft = b - 1
	Fn2052(m, AG, AH, y)
	a = m.M
	b = m.StepsLeft
	AI = -64
	hS = hS - AI
	pu = pu + AI
	goto of
oc:
	base.MemoryCopy(m, pw+AM, AL, hT)
	goto od
cM:
	hW = e + 52
	AN = 128 - hV
	if uint32(AN) < uint32(i) {
		goto og
	}
	cG = i
oh:
	if cG != 0 {
		goto oi
	}
oj:
	pz = cG + hV
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pz
	if uint32(pz) < 65 {
		goto aY
	}
	AO = pz & -64
	m.StepsLeft = b - 1
	Fn2052(m, hW, AO, l)
	a = m.M
	b = m.StepsLeft
	QQ = *(*int32)(unsafe.Add(a, uint32(l)+40))
	pA = QQ & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pA
	if pA == 0 {
		goto aY
	}
	base.MemoryCopy(m, hW, hW+AO, pA)
aY:
	cH = G + cG
	aZ = i - cG
	goto cN
og:
	cG = AN
	goto oh
oi:
	base.MemoryCopy(m, hW+hV, G, cG)
	goto oj
G:
	pD = e + 52
	AV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if hY != 0 {
		goto ok
	}
ol:
	pE = hY + AV
	if uint32(pE) < 64 {
		pF = pE
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn2052(m, pD, 64, l)
	a = m.M
	b = m.StepsLeft
	hZ = pE + -64
	if hZ == 0 {
		pF = hZ
		goto aZ
	}
	base.MemoryCopy(m, pD, e+116, hZ)
	pF = hZ
aZ:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pF
	goto cQ
om:
	AU = hX
	hY = aZ - (aZ-1)&-64
	goto G
cO:
	if cH&3 == 0 {
		AS = aZ & -64
		m.StepsLeft = b - 1
		Fn2052(m, cH, AS, l)
		a = m.M
		b = m.StepsLeft
		AT = cH + AS
		pC = aZ & 63
		goto cP
	}
	AP = e + 52
	hX = cH
	pB = aZ
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pB) < 65 {
		goto om
	}
	AQ = 64
	base.MemoryCopy(m, AP, hX, AQ)
	m.StepsLeft = b - 1
	Fn2052(m, AP, AQ, l)
	a = m.M
	b = m.StepsLeft
	AR = -64
	hX = hX - AR
	pB = pB + AR
	goto on
ok:
	base.MemoryCopy(m, pD+AV, AU, hY)
	goto ol
cR:
	h1 = e + 52
	AW = 128 - h0
	if uint32(AW) < uint32(r) {
		goto oo
	}
	cI = r
op:
	if cI != 0 {
		goto oq
	}
or:
	pG = cI + h0
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pG
	if uint32(pG) < 65 {
		goto a0
	}
	AX = pG & -64
	m.StepsLeft = b - 1
	Fn2052(m, h1, AX, l)
	a = m.M
	b = m.StepsLeft
	QR = *(*int32)(unsafe.Add(a, uint32(l)+40))
	pH = QR & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pH
	if pH == 0 {
		goto a0
	}
	base.MemoryCopy(m, h1, h1+AX, pH)
a0:
	cJ = L + cI
	a0 = r - cI
	goto cS
oo:
	cI = AW
	goto op
oq:
	base.MemoryCopy(m, h1+h0, L, cI)
	goto or
H:
	pK = e + 52
	A4 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h3 != 0 {
		goto os
	}
ot:
	pL = h3 + A4
	if uint32(pL) < 64 {
		pM = pL
		goto a1
	}
	m.StepsLeft = b - 1
	Fn2052(m, pK, 64, l)
	a = m.M
	b = m.StepsLeft
	h4 = pL + -64
	if h4 == 0 {
		pM = h4
		goto a1
	}
	base.MemoryCopy(m, pK, e+116, h4)
	pM = h4
a1:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pM
	goto cV
ou:
	A3 = h2
	h3 = a0 - (a0-1)&-64
	goto H
cT:
	if cJ&3 == 0 {
		A1 = a0 & -64
		m.StepsLeft = b - 1
		Fn2052(m, cJ, A1, l)
		a = m.M
		b = m.StepsLeft
		A2 = cJ + A1
		pJ = a0 & 63
		goto cU
	}
	AY = e + 52
	h2 = cJ
	pI = a0
ov:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pI) < 65 {
		goto ou
	}
	AZ = 64
	base.MemoryCopy(m, AY, h2, AZ)
	m.StepsLeft = b - 1
	Fn2052(m, AY, AZ, l)
	a = m.M
	b = m.StepsLeft
	A0 = -64
	h2 = h2 - A0
	pI = pI + A0
	goto ov
os:
	base.MemoryCopy(m, pK+A4, A3, h3)
	goto ot
cW:
	h6 = e + 52
	A5 = 128 - h5
	if uint32(A5) < uint32(i) {
		goto ow
	}
	cK = i
ox:
	if cK != 0 {
		goto oy
	}
oz:
	pN = cK + h5
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pN
	if uint32(pN) < 65 {
		goto a2
	}
	A6 = pN & -64
	m.StepsLeft = b - 1
	Fn2052(m, h6, A6, l)
	a = m.M
	b = m.StepsLeft
	QS = *(*int32)(unsafe.Add(a, uint32(l)+40))
	pO = QS & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pO
	if pO == 0 {
		goto a2
	}
	base.MemoryCopy(m, h6, h6+A6, pO)
a2:
	cL = G + cK
	a1 = i - cK
	goto cX
ow:
	cK = A5
	goto ox
oy:
	base.MemoryCopy(m, h6+h5, G, cK)
	goto oz
I:
	pR = e + 52
	Bd = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h8 != 0 {
		goto oA
	}
oB:
	pS = h8 + Bd
	if uint32(pS) < 64 {
		pT = pS
		goto a3
	}
	m.StepsLeft = b - 1
	Fn2052(m, pR, 64, l)
	a = m.M
	b = m.StepsLeft
	h9 = pS + -64
	if h9 == 0 {
		pT = h9
		goto a3
	}
	base.MemoryCopy(m, pR, e+116, h9)
	pT = h9
a3:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pT
	goto c0
oC:
	Bc = h7
	h8 = a1 - (a1-1)&-64
	goto I
cY:
	if cL&3 == 0 {
		Ba = a1 & -64
		m.StepsLeft = b - 1
		Fn2052(m, cL, Ba, l)
		a = m.M
		b = m.StepsLeft
		Bb = cL + Ba
		pQ = a1 & 63
		goto cZ
	}
	A7 = e + 52
	h7 = cL
	pP = a1
oD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pP) < 65 {
		goto oC
	}
	A8 = 64
	base.MemoryCopy(m, A7, h7, A8)
	m.StepsLeft = b - 1
	Fn2052(m, A7, A8, l)
	a = m.M
	b = m.StepsLeft
	A9 = -64
	h7 = h7 - A9
	pP = pP + A9
	goto oD
oA:
	base.MemoryCopy(m, pR+Bd, Bc, h8)
	goto oB
c1:
	Bg = Bf + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = Bg
	ib = Bg
	goto c2
c3:
	ic = Bh
	goto c4
c5:
	base.MemoryCopy(m, pU+ia, int32(9392496), Bi)
	goto c6
c8:
	Bq = *(*int32)(unsafe.Add(a, uint32(l+en)))
	Br = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+en))) = base.I32_rotr(Bq&Br, int32(8)) | base.I32_rotr(Bq, int32(24))&Br
	en = en + 4
	goto c7
da:
	id = 32
	ah = e + 180
	ie = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if ie != 0 {
		goto oE
	}
	cN = g
	a2 = id
oF:
	if 64 <= uint32(a2) {
		goto oG
	}
	By = cN
	pY = a2
oH:
	if pY != 0 {
		Bz = By
		ii = pY
		goto a4
	}
oI:
	bY = bY - 32
	goto c9
oE:
	ig = e + 224
	Bs = 128 - ie
	if uint32(Bs) < uint32(id) {
		goto oJ
	}
	cM = id
oK:
	if cM != 0 {
		goto oL
	}
oM:
	pV = cM + ie
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = pV
	if uint32(pV) < 65 {
		goto a5
	}
	Bt = pV & -64
	m.StepsLeft = b - 1
	Fn2052(m, ig, Bt, ah)
	a = m.M
	b = m.StepsLeft
	QT = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	pW = QT & 63
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = pW
	if pW == 0 {
		goto a5
	}
	base.MemoryCopy(m, ig, ig+Bt, pW)
a5:
	cN = g + cM
	a2 = id - cM
	goto oF
oJ:
	cM = Bs
	goto oK
oL:
	base.MemoryCopy(m, ig+ie, g, cM)
	goto oM
a4:
	pZ = e + 224
	BA = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if ii != 0 {
		goto oN
	}
oO:
	p0 = ii + BA
	if uint32(p0) < 64 {
		p1 = p0
		goto a6
	}
	m.StepsLeft = b - 1
	Fn2052(m, pZ, 64, ah)
	a = m.M
	b = m.StepsLeft
	ij = p0 + -64
	if ij == 0 {
		p1 = ij
		goto a6
	}
	base.MemoryCopy(m, pZ, e+288, ij)
	p1 = ij
a6:
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = p1
	goto oI
oP:
	Bz = ih
	ii = a2 - (a2-1)&-64
	goto a4
oG:
	if cN&3 == 0 {
		Bx = a2 & -64
		m.StepsLeft = b - 1
		Fn2052(m, cN, Bx, ah)
		a = m.M
		b = m.StepsLeft
		By = cN + Bx
		pY = a2 & 63
		goto oH
	}
	Bu = e + 224
	ih = cN
	pX = a2
oQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pX) < 65 {
		goto oP
	}
	Bv = 64
	base.MemoryCopy(m, Bu, ih, Bv)
	m.StepsLeft = b - 1
	Fn2052(m, Bu, Bv, ah)
	a = m.M
	b = m.StepsLeft
	Bw = -64
	ih = ih - Bw
	pX = pX + Bw
	goto oQ
oN:
	base.MemoryCopy(m, pZ+BA, Bz, ii)
	goto oO
db:
	il = e + 224
	BB = 128 - ik
	if uint32(BB) < uint32(bY) {
		goto oR
	}
	cO = bY
oS:
	if cO != 0 {
		goto oT
	}
oU:
	p2 = cO + ik
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = p2
	if uint32(p2) < 65 {
		goto a7
	}
	BC = p2 & -64
	m.StepsLeft = b - 1
	Fn2052(m, il, BC, ai)
	a = m.M
	b = m.StepsLeft
	QU = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	p3 = QU & 63
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = p3
	if p3 == 0 {
		goto a7
	}
	base.MemoryCopy(m, il, il+BC, p3)
a7:
	cP = g + cO
	a3 = bY - cO
	goto dc
oR:
	cO = BB
	goto oS
oT:
	base.MemoryCopy(m, il+ik, g, cO)
	goto oU
J:
	p6 = e + 224
	BJ = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if in != 0 {
		goto oV
	}
oW:
	p7 = in + BJ
	if uint32(p7) < 64 {
		p8 = p7
		goto a8
	}
	m.StepsLeft = b - 1
	Fn2052(m, p6, 64, ai)
	a = m.M
	b = m.StepsLeft
	io = p7 + -64
	if io == 0 {
		p8 = io
		goto a8
	}
	base.MemoryCopy(m, p6, e+288, io)
	p8 = io
a8:
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = p8
	goto df
oX:
	BI = im
	in = a3 - (a3-1)&-64
	goto J
dd:
	if cP&3 == 0 {
		BG = a3 & -64
		m.StepsLeft = b - 1
		Fn2052(m, cP, BG, ai)
		a = m.M
		b = m.StepsLeft
		BH = cP + BG
		p5 = a3 & 63
		goto de
	}
	BD = e + 224
	im = cP
	p4 = a3
oY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p4) < 65 {
		goto oX
	}
	BE = 64
	base.MemoryCopy(m, BD, im, BE)
	m.StepsLeft = b - 1
	Fn2052(m, BD, BE, ai)
	a = m.M
	b = m.StepsLeft
	BF = -64
	im = im - BF
	p4 = p4 + BF
	goto oY
oV:
	base.MemoryCopy(m, p6+BJ, BI, in)
	goto oW
dh:
	if ip&1 != 0 {
		goto oZ
	}
	ak = e + 180
	iw = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iw != 0 {
		goto o0
	}
	cT = G
	a5 = i
o1:
	if 64 <= uint32(a5) {
		goto o2
	}
	BZ = cT
	qj = a5
o3:
	if qj != 0 {
		B0 = BZ
		iz = qj
		goto a9
	}
ba:
	ip = int32(uint32(ip) >> 1)
	goto dg
oZ:
	iq = 32
	aj = e + 180
	ir = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if ir != 0 {
		goto o4
	}
	cR = g
	a4 = iq
o5:
	if 64 <= uint32(a4) {
		goto o6
	}
	BQ = cR
	qc = a4
o7:
	if qc != 0 {
		BR = BQ
		iu = qc
		goto bb
	}
o8:
	goto ba
o4:
	is = e + 224
	BK = 128 - ir
	if uint32(BK) < uint32(iq) {
		goto o9
	}
	cQ = iq
pa:
	if cQ != 0 {
		goto pb
	}
pc:
	p9 = cQ + ir
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = p9
	if uint32(p9) < 65 {
		goto bc
	}
	BL = p9 & -64
	m.StepsLeft = b - 1
	Fn2052(m, is, BL, aj)
	a = m.M
	b = m.StepsLeft
	QV = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	qa = QV & 63
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = qa
	if qa == 0 {
		goto bc
	}
	base.MemoryCopy(m, is, is+BL, qa)
bc:
	cR = g + cQ
	a4 = iq - cQ
	goto o5
o9:
	cQ = BK
	goto pa
pb:
	base.MemoryCopy(m, is+ir, g, cQ)
	goto pc
bb:
	qd = e + 224
	BS = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if iu != 0 {
		goto pd
	}
pe:
	qe = iu + BS
	if uint32(qe) < 64 {
		qf = qe
		goto bd
	}
	m.StepsLeft = b - 1
	Fn2052(m, qd, 64, aj)
	a = m.M
	b = m.StepsLeft
	iv = qe + -64
	if iv == 0 {
		qf = iv
		goto bd
	}
	base.MemoryCopy(m, qd, e+288, iv)
	qf = iv
bd:
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = qf
	goto o8
pf:
	BR = it
	iu = a4 - (a4-1)&-64
	goto bb
o6:
	if cR&3 == 0 {
		BP = a4 & -64
		m.StepsLeft = b - 1
		Fn2052(m, cR, BP, aj)
		a = m.M
		b = m.StepsLeft
		BQ = cR + BP
		qc = a4 & 63
		goto o7
	}
	BM = e + 224
	it = cR
	qb = a4
pg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qb) < 65 {
		goto pf
	}
	BN = 64
	base.MemoryCopy(m, BM, it, BN)
	m.StepsLeft = b - 1
	Fn2052(m, BM, BN, aj)
	a = m.M
	b = m.StepsLeft
	BO = -64
	it = it - BO
	qb = qb + BO
	goto pg
pd:
	base.MemoryCopy(m, qd+BS, BR, iu)
	goto pe
o0:
	ix = e + 224
	BT = 128 - iw
	if uint32(BT) < uint32(i) {
		goto ph
	}
	cS = i
pi:
	if cS != 0 {
		goto pj
	}
pk:
	qg = cS + iw
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qg
	if uint32(qg) < 65 {
		goto be
	}
	BU = qg & -64
	m.StepsLeft = b - 1
	Fn2052(m, ix, BU, ak)
	a = m.M
	b = m.StepsLeft
	QW = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	qh = QW & 63
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qh
	if qh == 0 {
		goto be
	}
	base.MemoryCopy(m, ix, ix+BU, qh)
be:
	cT = G + cS
	a5 = i - cS
	goto o1
ph:
	cS = BT
	goto pi
pj:
	base.MemoryCopy(m, ix+iw, G, cS)
	goto pk
a9:
	qk = e + 224
	B1 = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iz != 0 {
		goto pl
	}
pm:
	ql = iz + B1
	if uint32(ql) < 64 {
		qm = ql
		goto bf
	}
	m.StepsLeft = b - 1
	Fn2052(m, qk, 64, ak)
	a = m.M
	b = m.StepsLeft
	iA = ql + -64
	if iA == 0 {
		qm = iA
		goto bf
	}
	base.MemoryCopy(m, qk, e+288, iA)
	qm = iA
bf:
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qm
	goto ba
pn:
	B0 = iy
	iz = a5 - (a5-1)&-64
	goto a9
o2:
	if cT&3 == 0 {
		BY = a5 & -64
		m.StepsLeft = b - 1
		Fn2052(m, cT, BY, ak)
		a = m.M
		b = m.StepsLeft
		BZ = cT + BY
		qj = a5 & 63
		goto o3
	}
	BV = e + 224
	iy = cT
	qi = a5
po:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qi) < 65 {
		goto pn
	}
	BW = 64
	base.MemoryCopy(m, BV, iy, BW)
	m.StepsLeft = b - 1
	Fn2052(m, BV, BW, ak)
	a = m.M
	b = m.StepsLeft
	BX = -64
	iy = iy - BX
	qi = qi + BX
	goto po
pl:
	base.MemoryCopy(m, qk+B1, B0, iz)
	goto pm
di:
	B4 = B3 + 1
	*(*int32)(unsafe.Add(a, uint32(bZ)+36)) = B4
	iC = B4
	goto dj
dk:
	iD = B5
	goto dl
dm:
	base.MemoryCopy(m, qn+iB, int32(9392496), B6)
	goto dn
dp:
	Ce = *(*int32)(unsafe.Add(a, uint32(bZ+eo)))
	Cf = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eo))) = base.I32_rotr(Ce&Cf, int32(8)) | base.I32_rotr(Ce, int32(24))&Cf
	eo = eo + 4
	goto do
dr:
	al = e + 8
	iE = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iE != 0 {
		goto pp
	}
	cV = G
	a6 = i
pq:
	if 64 <= uint32(a6) {
		goto pr
	}
	Cm = cV
	qs = a6
ps:
	if qs != 0 {
		Cn = Cm
		iH = qs
		goto bg
	}
pt:
	qo = qo - 1
	goto dq
pp:
	iF = e + 52
	Cg = 128 - iE
	if uint32(Cg) < uint32(i) {
		goto pu
	}
	cU = i
pv:
	if cU != 0 {
		goto pw
	}
px:
	qp = cU + iE
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qp
	if uint32(qp) < 65 {
		goto bh
	}
	Ch = qp & -64
	m.StepsLeft = b - 1
	Fn2052(m, iF, Ch, al)
	a = m.M
	b = m.StepsLeft
	QX = *(*int32)(unsafe.Add(a, uint32(al)+40))
	qq = QX & 63
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qq
	if qq == 0 {
		goto bh
	}
	base.MemoryCopy(m, iF, iF+Ch, qq)
bh:
	cV = G + cU
	a6 = i - cU
	goto pq
pu:
	cU = Cg
	goto pv
pw:
	base.MemoryCopy(m, iF+iE, G, cU)
	goto px
bg:
	qt = e + 52
	Co = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iH != 0 {
		goto py
	}
pz:
	qu = iH + Co
	if uint32(qu) < 64 {
		qv = qu
		goto bi
	}
	m.StepsLeft = b - 1
	Fn2052(m, qt, 64, al)
	a = m.M
	b = m.StepsLeft
	iI = qu + -64
	if iI == 0 {
		qv = iI
		goto bi
	}
	base.MemoryCopy(m, qt, e+116, iI)
	qv = iI
bi:
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qv
	goto pt
pA:
	Cn = iG
	iH = a6 - (a6-1)&-64
	goto bg
pr:
	if cV&3 == 0 {
		Cl = a6 & -64
		m.StepsLeft = b - 1
		Fn2052(m, cV, Cl, al)
		a = m.M
		b = m.StepsLeft
		Cm = cV + Cl
		qs = a6 & 63
		goto ps
	}
	Ci = e + 52
	iG = cV
	qr = a6
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qr) < 65 {
		goto pA
	}
	Cj = 64
	base.MemoryCopy(m, Ci, iG, Cj)
	m.StepsLeft = b - 1
	Fn2052(m, Ci, Cj, al)
	a = m.M
	b = m.StepsLeft
	Ck = -64
	iG = iG - Ck
	qr = qr + Ck
	goto pB
py:
	base.MemoryCopy(m, qt+Co, Cn, iH)
	goto pz
ds:
	Cr = Cq + 1
	*(*int32)(unsafe.Add(a, uint32(b1)+36)) = Cr
	iK = Cr
	goto dt
du:
	iL = Cs
	goto dv
dw:
	base.MemoryCopy(m, qw+iJ, int32(9392496), Ct)
	goto dx
dz:
	CB = *(*int32)(unsafe.Add(a, uint32(b1+ep)))
	CC = 16711935
	*(*int32)(unsafe.Add(a, uint32(av+ep))) = base.I32_rotr(CB&CC, int32(8)) | base.I32_rotr(CB, int32(24))&CC
	ep = ep + 4
	goto dy
dA:
	m.StepsLeft = b - 1
	QY = Fn4978(m, i)
	a = m.M
	b = m.StepsLeft
	QZ = m.ExcPending
	if QZ != 0 {
		goto a
	}
	CD = pi
	I = QY
	goto dB
dD:
	Wb = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(b3)+24)) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(b3)+16)) = Wc
	Wd = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b3))) = We
	CE = 32
	b3 = b3 + CE
	eq = eq - CE
	goto dC
dE:
	base.MemoryCopy(m, b3, av, eq)
	goto dF
dH:
	am = e + 8
	iM = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iM != 0 {
		goto pC
	}
	cX = L
	a7 = r
pD:
	if 64 <= uint32(a7) {
		goto pE
	}
	CM = cX
	qC = a7
pF:
	if qC != 0 {
		CN = CM
		iP = qC
		goto bj
	}
pG:
	qy = qy + 1
	goto dG
pC:
	iN = e + 52
	CG = 128 - iM
	if uint32(CG) < uint32(r) {
		goto pH
	}
	cW = r
pI:
	if cW != 0 {
		goto pJ
	}
pK:
	qz = cW + iM
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qz
	if uint32(qz) < 65 {
		goto bk
	}
	CH = qz & -64
	m.StepsLeft = b - 1
	Fn2052(m, iN, CH, am)
	a = m.M
	b = m.StepsLeft
	Q1 = *(*int32)(unsafe.Add(a, uint32(am)+40))
	qA = Q1 & 63
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qA
	if qA == 0 {
		goto bk
	}
	base.MemoryCopy(m, iN, iN+CH, qA)
bk:
	cX = L + cW
	a7 = r - cW
	goto pD
pH:
	cW = CG
	goto pI
pJ:
	base.MemoryCopy(m, iN+iM, L, cW)
	goto pK
bj:
	qD = e + 52
	CO = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iP != 0 {
		goto pL
	}
pM:
	qE = iP + CO
	if uint32(qE) < 64 {
		qF = qE
		goto bl
	}
	m.StepsLeft = b - 1
	Fn2052(m, qD, 64, am)
	a = m.M
	b = m.StepsLeft
	iQ = qE + -64
	if iQ == 0 {
		qF = iQ
		goto bl
	}
	base.MemoryCopy(m, qD, e+116, iQ)
	qF = iQ
bl:
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qF
	goto pG
pN:
	CN = iO
	iP = a7 - (a7-1)&-64
	goto bj
pE:
	if cX&3 == 0 {
		CL = a7 & -64
		m.StepsLeft = b - 1
		Fn2052(m, cX, CL, am)
		a = m.M
		b = m.StepsLeft
		CM = cX + CL
		qC = a7 & 63
		goto pF
	}
	CI = e + 52
	iO = cX
	qB = a7
pO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qB) < 65 {
		goto pN
	}
	CJ = 64
	base.MemoryCopy(m, CI, iO, CJ)
	m.StepsLeft = b - 1
	Fn2052(m, CI, CJ, am)
	a = m.M
	b = m.StepsLeft
	CK = -64
	iO = iO - CK
	qB = qB + CK
	goto pO
pL:
	base.MemoryCopy(m, qD+CO, CN, iP)
	goto pM
dI:
	CR = CQ + 1
	*(*int32)(unsafe.Add(a, uint32(b4)+36)) = CR
	iS = CR
	goto dJ
dK:
	iT = CS
	goto dL
dM:
	base.MemoryCopy(m, qG+iR, int32(9392496), CT)
	goto dN
dP:
	C1 = *(*int32)(unsafe.Add(a, uint32(b4+er)))
	C2 = 16711935
	*(*int32)(unsafe.Add(a, uint32(av+er))) = base.I32_rotr(C1&C2, int32(8)) | base.I32_rotr(C1, int32(24))&C2
	er = er + 4
	goto dO
dQ:
	base.MemoryCopy(m, cY, av, r)
	goto dR
dT:
	Q2 = base.I32_div_u_s(a8, int32(7))
	C3 = 3
	Q3 = base.I32_div_u_s(a8, C3)
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	C4 = a8 & 1
	if C4 != 0 {
		goto pP
	}
	iZ = 32
	ao = e + 180
	i0 = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i0 != 0 {
		goto pQ
	}
	c2 = g
	ba = iZ
pR:
	if 64 <= uint32(ba) {
		goto pS
	}
	Dk = c2
	qR = ba
pT:
	if qR != 0 {
		Dl = Dk
		i3 = qR
		goto bm
	}
bn:
	if a8 != Q3*C3 {
		goto pU
	}
pV:
	if Q2*7 != a8 {
		goto pW
	}
pX:
	if C4 != 0 {
		goto pY
	}
	as = e + 180
	jl = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jl != 0 {
		goto pZ
	}
	da = I
	be = i
p0:
	if 64 <= uint32(be) {
		goto p1
	}
	DU = da
	rj = be
p2:
	if rj != 0 {
		DV = DU
		jo = rj
		goto bo
	}
bp:
	b6 = e + 180
	DX = *(*int32)(unsafe.Add(a, uint32(b6)+32))
	jq = *(*int32)(unsafe.Add(a, uint32(b6)+40))
	b7 = DX + jq
	*(*int32)(unsafe.Add(a, uint32(b6)+32)) = b7
	DY = *(*int32)(unsafe.Add(a, uint32(b6)+36))
	if uint32(b7) < uint32(DX) {
		goto p3
	}
	jr = DY
p4:
	rn = e + 224
	D0 = 56
	if uint32(jq) < uint32(D0) {
		goto p5
	}
	js = 120
p6:
	D1 = js - jq
	if D1 != 0 {
		goto p7
	}
p8:
	D2 = rn + js
	D3 = 5
	D4 = 65280
	D5 = 11
	D6 = 16711680
	*(*int32)(unsafe.Add(a, uint32(D2)+4)) = int32(uint32(b7)>>21)&255 | (int32(uint32(b7)>>(uint(D3)%32))&D4 | (b7<<(uint(D5)%32)&D6 | b7<<27))
	D7 = jr << 3
	D8 = 24
	*(*int32)(unsafe.Add(a, uint32(D2))) = int32(uint32(jr)>>(uint(D3)%32))&D4 | (jr<<(uint(D5)%32)&D6 | (D7|int32(uint32(b7)>>29))<<(uint(D8)%32)) | int32(uint32(D7)>>(uint(D8)%32))
	m.StepsLeft = b - 1
	Fn2052(m, rn, js+8, b6)
	a = m.M
	b = m.StepsLeft
	es = 0
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if es != 32 {
		goto qa
	}
	a8 = a8 + 1
	goto dS
pP:
	an = e + 180
	iU = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iU != 0 {
		goto qb
	}
	c0 = I
	a9 = i
qc:
	if 64 <= uint32(a9) {
		goto qd
	}
	Db = c0
	qK = a9
qe:
	if qK != 0 {
		Dc = Db
		iX = qK
		goto bq
	}
qf:
	goto bn
qb:
	iV = e + 224
	C5 = 128 - iU
	if uint32(C5) < uint32(i) {
		goto qg
	}
	cZ = i
qh:
	if cZ != 0 {
		goto qi
	}
qj:
	qH = cZ + iU
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = qH
	if uint32(qH) < 65 {
		goto br
	}
	C6 = qH & -64
	m.StepsLeft = b - 1
	Fn2052(m, iV, C6, an)
	a = m.M
	b = m.StepsLeft
	Q4 = *(*int32)(unsafe.Add(a, uint32(an)+40))
	qI = Q4 & 63
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = qI
	if qI == 0 {
		goto br
	}
	base.MemoryCopy(m, iV, iV+C6, qI)
br:
	c0 = I + cZ
	a9 = i - cZ
	goto qc
qg:
	cZ = C5
	goto qh
qi:
	base.MemoryCopy(m, iV+iU, I, cZ)
	goto qj
bq:
	qL = e + 224
	Dd = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iX != 0 {
		goto qk
	}
ql:
	qM = iX + Dd
	if uint32(qM) < 64 {
		qN = qM
		goto bs
	}
	m.StepsLeft = b - 1
	Fn2052(m, qL, 64, an)
	a = m.M
	b = m.StepsLeft
	iY = qM + -64
	if iY == 0 {
		qN = iY
		goto bs
	}
	base.MemoryCopy(m, qL, e+288, iY)
	qN = iY
bs:
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = qN
	goto qf
qm:
	Dc = iW
	iX = a9 - (a9-1)&-64
	goto bq
qd:
	if c0&3 == 0 {
		Da = a9 & -64
		m.StepsLeft = b - 1
		Fn2052(m, c0, Da, an)
		a = m.M
		b = m.StepsLeft
		Db = c0 + Da
		qK = a9 & 63
		goto qe
	}
	C7 = e + 224
	iW = c0
	qJ = a9
qn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qJ) < 65 {
		goto qm
	}
	C8 = 64
	base.MemoryCopy(m, C7, iW, C8)
	m.StepsLeft = b - 1
	Fn2052(m, C7, C8, an)
	a = m.M
	b = m.StepsLeft
	C9 = -64
	iW = iW - C9
	qJ = qJ + C9
	goto qn
qk:
	base.MemoryCopy(m, qL+Dd, Dc, iX)
	goto ql
pQ:
	i1 = e + 224
	De = 128 - i0
	if uint32(De) < uint32(iZ) {
		goto qo
	}
	c1 = iZ
qp:
	if c1 != 0 {
		goto qq
	}
qr:
	qO = c1 + i0
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = qO
	if uint32(qO) < 65 {
		goto bt
	}
	Df = qO & -64
	m.StepsLeft = b - 1
	Fn2052(m, i1, Df, ao)
	a = m.M
	b = m.StepsLeft
	Q5 = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	qP = Q5 & 63
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = qP
	if qP == 0 {
		goto bt
	}
	base.MemoryCopy(m, i1, i1+Df, qP)
bt:
	c2 = g + c1
	ba = iZ - c1
	goto pR
qo:
	c1 = De
	goto qp
qq:
	base.MemoryCopy(m, i1+i0, g, c1)
	goto qr
bm:
	qS = e + 224
	Dm = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i3 != 0 {
		goto qs
	}
qt:
	qT = i3 + Dm
	if uint32(qT) < 64 {
		qU = qT
		goto bu
	}
	m.StepsLeft = b - 1
	Fn2052(m, qS, 64, ao)
	a = m.M
	b = m.StepsLeft
	i4 = qT + -64
	if i4 == 0 {
		qU = i4
		goto bu
	}
	base.MemoryCopy(m, qS, e+288, i4)
	qU = i4
bu:
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = qU
	goto bn
qu:
	Dl = i2
	i3 = ba - (ba-1)&-64
	goto bm
pS:
	if c2&3 == 0 {
		Dj = ba & -64
		m.StepsLeft = b - 1
		Fn2052(m, c2, Dj, ao)
		a = m.M
		b = m.StepsLeft
		Dk = c2 + Dj
		qR = ba & 63
		goto pT
	}
	Dg = e + 224
	i2 = c2
	qQ = ba
qv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qQ) < 65 {
		goto qu
	}
	Dh = 64
	base.MemoryCopy(m, Dg, i2, Dh)
	m.StepsLeft = b - 1
	Fn2052(m, Dg, Dh, ao)
	a = m.M
	b = m.StepsLeft
	Di = -64
	i2 = i2 - Di
	qQ = qQ + Di
	goto qv
qs:
	base.MemoryCopy(m, qS+Dm, Dl, i3)
	goto qt
pU:
	ap = e + 180
	i5 = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if i5 != 0 {
		goto qw
	}
	c4 = cY
	bb = r
qx:
	if 64 <= uint32(bb) {
		goto qy
	}
	Dt = c4
	qY = bb
qz:
	if qY != 0 {
		Du = Dt
		i8 = qY
		goto bv
	}
qA:
	goto pV
qw:
	i6 = e + 224
	Dn = 128 - i5
	if uint32(Dn) < uint32(r) {
		goto qB
	}
	c3 = r
qC:
	if c3 != 0 {
		goto qD
	}
qE:
	qV = c3 + i5
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = qV
	if uint32(qV) < 65 {
		goto bw
	}
	Do = qV & -64
	m.StepsLeft = b - 1
	Fn2052(m, i6, Do, ap)
	a = m.M
	b = m.StepsLeft
	Q6 = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	qW = Q6 & 63
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = qW
	if qW == 0 {
		goto bw
	}
	base.MemoryCopy(m, i6, i6+Do, qW)
bw:
	c4 = cY + c3
	bb = r - c3
	goto qx
qB:
	c3 = Dn
	goto qC
qD:
	base.MemoryCopy(m, i6+i5, cY, c3)
	goto qE
bv:
	qZ = e + 224
	Dv = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if i8 != 0 {
		goto qF
	}
qG:
	q0 = i8 + Dv
	if uint32(q0) < 64 {
		q1 = q0
		goto bx
	}
	m.StepsLeft = b - 1
	Fn2052(m, qZ, 64, ap)
	a = m.M
	b = m.StepsLeft
	i9 = q0 + -64
	if i9 == 0 {
		q1 = i9
		goto bx
	}
	base.MemoryCopy(m, qZ, e+288, i9)
	q1 = i9
bx:
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = q1
	goto qA
qH:
	Du = i7
	i8 = bb - (bb-1)&-64
	goto bv
qy:
	if c4&3 == 0 {
		Ds = bb & -64
		m.StepsLeft = b - 1
		Fn2052(m, c4, Ds, ap)
		a = m.M
		b = m.StepsLeft
		Dt = c4 + Ds
		qY = bb & 63
		goto qz
	}
	Dp = e + 224
	i7 = c4
	qX = bb
qI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qX) < 65 {
		goto qH
	}
	Dq = 64
	base.MemoryCopy(m, Dp, i7, Dq)
	m.StepsLeft = b - 1
	Fn2052(m, Dp, Dq, ap)
	a = m.M
	b = m.StepsLeft
	Dr = -64
	i7 = i7 - Dr
	qX = qX + Dr
	goto qI
qF:
	base.MemoryCopy(m, qZ+Dv, Du, i8)
	goto qG
pW:
	aq = e + 180
	ja = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if ja != 0 {
		goto qJ
	}
	c6 = I
	bc = i
qK:
	if 64 <= uint32(bc) {
		goto qL
	}
	DC = c6
	q5 = bc
qM:
	if q5 != 0 {
		DD = DC
		jd = q5
		goto by
	}
qN:
	goto pX
qJ:
	jb = e + 224
	Dw = 128 - ja
	if uint32(Dw) < uint32(i) {
		goto qO
	}
	c5 = i
qP:
	if c5 != 0 {
		goto qQ
	}
qR:
	q2 = c5 + ja
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = q2
	if uint32(q2) < 65 {
		goto bz
	}
	Dx = q2 & -64
	m.StepsLeft = b - 1
	Fn2052(m, jb, Dx, aq)
	a = m.M
	b = m.StepsLeft
	Q7 = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	q3 = Q7 & 63
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = q3
	if q3 == 0 {
		goto bz
	}
	base.MemoryCopy(m, jb, jb+Dx, q3)
bz:
	c6 = I + c5
	bc = i - c5
	goto qK
qO:
	c5 = Dw
	goto qP
qQ:
	base.MemoryCopy(m, jb+ja, I, c5)
	goto qR
by:
	q6 = e + 224
	DE = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if jd != 0 {
		goto qS
	}
qT:
	q7 = jd + DE
	if uint32(q7) < 64 {
		q8 = q7
		goto bA
	}
	m.StepsLeft = b - 1
	Fn2052(m, q6, 64, aq)
	a = m.M
	b = m.StepsLeft
	je = q7 + -64
	if je == 0 {
		q8 = je
		goto bA
	}
	base.MemoryCopy(m, q6, e+288, je)
	q8 = je
bA:
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = q8
	goto qN
qU:
	DD = jc
	jd = bc - (bc-1)&-64
	goto by
qL:
	if c6&3 == 0 {
		DB = bc & -64
		m.StepsLeft = b - 1
		Fn2052(m, c6, DB, aq)
		a = m.M
		b = m.StepsLeft
		DC = c6 + DB
		q5 = bc & 63
		goto qM
	}
	Dy = e + 224
	jc = c6
	q4 = bc
qV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q4) < 65 {
		goto qU
	}
	Dz = 64
	base.MemoryCopy(m, Dy, jc, Dz)
	m.StepsLeft = b - 1
	Fn2052(m, Dy, Dz, aq)
	a = m.M
	b = m.StepsLeft
	DA = -64
	jc = jc - DA
	q4 = q4 + DA
	goto qV
qS:
	base.MemoryCopy(m, q6+DE, DD, jd)
	goto qT
pY:
	jf = 32
	ar = e + 180
	jg = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jg != 0 {
		goto qW
	}
	c8 = g
	bd = jf
qX:
	if 64 <= uint32(bd) {
		goto qY
	}
	DL = c8
	rc = bd
qZ:
	if rc != 0 {
		DM = DL
		jj = rc
		goto bB
	}
q0:
	goto bp
qW:
	jh = e + 224
	DF = 128 - jg
	if uint32(DF) < uint32(jf) {
		goto q1
	}
	c7 = jf
q2:
	if c7 != 0 {
		goto q3
	}
q4:
	q9 = c7 + jg
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = q9
	if uint32(q9) < 65 {
		goto bC
	}
	DG = q9 & -64
	m.StepsLeft = b - 1
	Fn2052(m, jh, DG, ar)
	a = m.M
	b = m.StepsLeft
	Q8 = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	ra = Q8 & 63
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = ra
	if ra == 0 {
		goto bC
	}
	base.MemoryCopy(m, jh, jh+DG, ra)
bC:
	c8 = g + c7
	bd = jf - c7
	goto qX
q1:
	c7 = DF
	goto q2
q3:
	base.MemoryCopy(m, jh+jg, g, c7)
	goto q4
bB:
	rd = e + 224
	DN = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jj != 0 {
		goto q5
	}
q6:
	re = jj + DN
	if uint32(re) < 64 {
		rf = re
		goto bD
	}
	m.StepsLeft = b - 1
	Fn2052(m, rd, 64, ar)
	a = m.M
	b = m.StepsLeft
	jk = re + -64
	if jk == 0 {
		rf = jk
		goto bD
	}
	base.MemoryCopy(m, rd, e+288, jk)
	rf = jk
bD:
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = rf
	goto q0
q7:
	DM = ji
	jj = bd - (bd-1)&-64
	goto bB
qY:
	if c8&3 == 0 {
		DK = bd & -64
		m.StepsLeft = b - 1
		Fn2052(m, c8, DK, ar)
		a = m.M
		b = m.StepsLeft
		DL = c8 + DK
		rc = bd & 63
		goto qZ
	}
	DH = e + 224
	ji = c8
	rb = bd
q8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rb) < 65 {
		goto q7
	}
	DI = 64
	base.MemoryCopy(m, DH, ji, DI)
	m.StepsLeft = b - 1
	Fn2052(m, DH, DI, ar)
	a = m.M
	b = m.StepsLeft
	DJ = -64
	ji = ji - DJ
	rb = rb + DJ
	goto q8
q5:
	base.MemoryCopy(m, rd+DN, DM, jj)
	goto q6
pZ:
	jm = e + 224
	DO = 128 - jl
	if uint32(DO) < uint32(i) {
		goto q9
	}
	c9 = i
ra:
	if c9 != 0 {
		goto rb
	}
rc:
	rg = c9 + jl
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rg
	if uint32(rg) < 65 {
		goto bE
	}
	DP = rg & -64
	m.StepsLeft = b - 1
	Fn2052(m, jm, DP, as)
	a = m.M
	b = m.StepsLeft
	Q9 = *(*int32)(unsafe.Add(a, uint32(as)+40))
	rh = Q9 & 63
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rh
	if rh == 0 {
		goto bE
	}
	base.MemoryCopy(m, jm, jm+DP, rh)
bE:
	da = I + c9
	be = i - c9
	goto p0
q9:
	c9 = DO
	goto ra
rb:
	base.MemoryCopy(m, jm+jl, I, c9)
	goto rc
bo:
	rk = e + 224
	DW = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jo != 0 {
		goto rd
	}
re:
	rl = jo + DW
	if uint32(rl) < 64 {
		rm = rl
		goto bF
	}
	m.StepsLeft = b - 1
	Fn2052(m, rk, 64, as)
	a = m.M
	b = m.StepsLeft
	jp = rl + -64
	if jp == 0 {
		rm = jp
		goto bF
	}
	base.MemoryCopy(m, rk, e+288, jp)
	rm = jp
bF:
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rm
	goto bp
rf:
	DV = jn
	jo = be - (be-1)&-64
	goto bo
p1:
	if da&3 == 0 {
		DT = be & -64
		m.StepsLeft = b - 1
		Fn2052(m, da, DT, as)
		a = m.M
		b = m.StepsLeft
		DU = da + DT
		rj = be & 63
		goto p2
	}
	DQ = e + 224
	jn = da
	ri = be
rg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ri) < 65 {
		goto rf
	}
	DR = 64
	base.MemoryCopy(m, DQ, jn, DR)
	m.StepsLeft = b - 1
	Fn2052(m, DQ, DR, as)
	a = m.M
	b = m.StepsLeft
	DS = -64
	jn = jn - DS
	ri = ri + DS
	goto rg
rd:
	base.MemoryCopy(m, rk+DW, DV, jo)
	goto re
p3:
	DZ = DY + 1
	*(*int32)(unsafe.Add(a, uint32(b6)+36)) = DZ
	jr = DZ
	goto p4
p5:
	js = D0
	goto p6
p7:
	base.MemoryCopy(m, rn+jq, int32(9392496), D1)
	goto p8
qa:
	D9 = *(*int32)(unsafe.Add(a, uint32(b6+es)))
	Ea = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+es))) = base.I32_rotr(D9&Ea, int32(8)) | base.I32_rotr(D9, int32(24))&Ea
	es = es + 4
	goto p9
dU:
	Ed = Ec
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o5
	*(*int32)(unsafe.Add(a, uint32(e))) = 9392165
	Ee = 120
	m.StepsLeft = b - 1
	Ef = Fn880(m, rp, Ee, 8708023, e)
	a = m.M
	b = m.StepsLeft
	Rb = m.ExcPending
	if Rb != 0 {
		goto a
	}
	jt = Ee - Ef
	Eg = rp + Ef
	goto dX
dY:
	rq = jt
	goto dZ
d0:
	et = rq
	goto d1
d2:
	Ej = Ei
	goto d3
d4:
	Rd = 36
	*(*uint8)(unsafe.Add(a, uint32(rr))) = uint8(Rd)
	Ek = 1
	El = rr + Ek
	Em = rs - Ek
	goto d5
d7:
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(rt&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(ju))) = uint8(Rh)
	Ep = 1
	ju = ju + Ep
	rt = int32(uint32(rt) >> 6)
	jv = jv - Ep
	goto d6
d9:
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(ru&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(Rl)
	Es = 1
	jw = jw + Es
	jx = jx - Es
	ru = int32(uint32(ru) >> 6)
	goto d8
eb:
	ry = 1
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(rw&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(Rp)
	jy = jy + ry
	rv = rv - ry
	jz = jz - ry
	rw = int32(uint32(rw) >> 6)
	goto ea
ed:
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(rz&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jA))) = uint8(Rt)
	Ev = 1
	jA = jA + Ev
	jB = jB - Ev
	rz = int32(uint32(rz) >> 6)
	goto ec
ef:
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(rA&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jC))) = uint8(Rx)
	Ey = 1
	jC = jC + Ey
	jD = jD - Ey
	rA = int32(uint32(rA) >> 6)
	goto ee
eh:
	rE = 1
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(rC&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jE))) = uint8(RB)
	jE = jE + rE
	rB = rB - rE
	jF = jF - rE
	rC = int32(uint32(rC) >> 6)
	goto eg
ej:
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(rF&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jG))) = uint8(RF)
	EB = 1
	jG = jG + EB
	jH = jH - EB
	rF = int32(uint32(rF) >> 6)
	goto ei
el:
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(rG&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jI))) = uint8(RJ)
	EE = 1
	jI = jI + EE
	jJ = jJ - EE
	rG = int32(uint32(rG) >> 6)
	goto ek
en:
	rK = 1
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(rI&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jK))) = uint8(RN)
	jK = jK + rK
	rH = rH - rK
	jL = jL - rK
	rI = int32(uint32(rI) >> 6)
	goto em
ep:
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(rL&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(RR)
	EH = 1
	jM = jM + EH
	jN = jN - EH
	rL = int32(uint32(rL) >> 6)
	goto eo
er:
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(rM&63)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(RT)
	EK = 1
	jO = jO + EK
	rM = int32(uint32(rM) >> 6)
	jP = jP - EK
	goto eq
es:
	*(*int32)(unsafe.Add(a, _consts[51])) = 68
	rN = EL
	goto et
eu:
	EO = EN + 1
	*(*int32)(unsafe.Add(a, uint32(bf)+36)) = EO
	jR = EO
	goto ev
ew:
	jS = EP
	goto ex
ey:
	base.MemoryCopy(m, rO+jQ, int32(9392496), EQ)
	goto ez
eB:
	EY = *(*int32)(unsafe.Add(a, uint32(bf+eu)))
	EZ = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eu))) = base.I32_rotr(EY&EZ, int32(8)) | base.I32_rotr(EY, int32(24))&EZ
	eu = eu + 4
	goto eA
eC:
	base.MemoryFill(m, I, int32(0), i)
	goto eD
eE:
	base.MemoryFill(m, cY, int32(0), r)
	goto eF
eG:
	if i != 0 {
		goto rh
	}
ri:
	goto eH
rh:
	base.MemoryFill(m, pg, int32(0), i)
	goto ri
eI:
	if r != 0 {
		goto rj
	}
rk:
	goto eJ
rj:
	base.MemoryFill(m, pj, int32(0), r)
	goto rk
eK:
	m.StepsLeft = b - 1
	Fn4930(m, ph)
	a = m.M
	b = m.StepsLeft
	RV = m.ExcPending
	if RV != 0 {
		goto a
	}
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn4930(m, pk)
	a = m.M
	b = m.StepsLeft
	RW = m.ExcPending
	if RW != 0 {
		goto a
	}
	goto eN
eO:
	base.MemoryFill(m, aV, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4930(m, aV)
	a = m.M
	b = m.StepsLeft
	RY = m.ExcPending
	if RY != 0 {
		goto a
	}
	A = p
	goto b
eP:
	base.MemoryCopy(m, E2, aV, ev)
	goto eQ
bX:
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(z)+322)) = uint8(E5)
	R9 = int32(*(*uint8)(unsafe.Add(a, uint32(E5)+uint32(_consts[66]))))
	Sa = *(*int32)(unsafe.Add(a, uint32(R9&1<<2)+uint32(_consts[67])))
	E6 = Sa
	goto bY
b0:
	rU = 1
	Fc = E9 - rU
	if Fc != 0 {
		rS = rS + rU
		rT = rT + rU
		E9 = Fc
		goto bZ
	}
	Fd = 0
	goto b1
b3:
	rX = 1
	Fh = Fe - rX
	if Fh != 0 {
		rV = rV + rX
		rW = rW + rX
		Fe = Fh
		goto b2
	}
	Fi = 0
	goto b4
b6:
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = 0
	r1 = 0
	jW = r1
	dc = Fl
	r2 = r1
	r3 = r1
	r4 = r0
rl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jW == 4 {
		r5 = jU << 2
		Fu = *(*int32)(unsafe.Add(a, uint32(db+8)))
		*(*int32)(unsafe.Add(a, uint32(Fk+r5))) = Fu
		Sf = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[68])))
		*(*int32)(unsafe.Add(a, uint32(jT+r5))) = Fu ^ Sf
		Fl = dc
		jU = jU + 1
		jV = r2 ^ r3 | jV
		r0 = r4
		goto b5
	}
	Fm = 8
	Fn = r3 << (uint(Fm) % 32)
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = Fn
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	Fo = Fn | Sd
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = Fo
	Fp = r2 << (uint(Fm) % 32)
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = Fp
	Fq = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	Fr = Fp | Fq
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = Fr
	Se = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if Se != 0 {
		goto rm
	}
	Fs = Fj
rn:
	if jW != 0 {
		goto ro
	}
	Ft = 0
rp:
	jW = jW + 1
	dc = Fs
	r2 = Fr
	r3 = Fo
	r4 = Ft | r4
	goto rl
rm:
	Fs = dc + 1
	goto rn
ro:
	Ft = Fq & 128
	goto rp
b8:
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = 0
	r9 = 0
	jZ = r9
	de = Fx
	sa = r9
	sb = r9
	sc = r8
rq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jZ == 4 {
		sd = jX << 2
		FG = *(*int32)(unsafe.Add(a, uint32(dd+8)))
		*(*int32)(unsafe.Add(a, uint32(Fw+sd))) = FG
		Sk = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[68])))
		*(*int32)(unsafe.Add(a, uint32(z+sd))) = FG ^ Sk
		Fx = de
		jX = jX + 1
		jY = sa ^ sb | jY
		r8 = sc
		goto b7
	}
	Fy = 8
	Fz = sb << (uint(Fy) % 32)
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = Fz
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	FA = Fz | Si
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = FA
	FB = sa << (uint(Fy) % 32)
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = FB
	FC = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	FD = FB | FC
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = FD
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if Sj != 0 {
		goto rr
	}
	FE = Fv
rs:
	if jZ != 0 {
		goto rt
	}
	FF = 0
ru:
	jZ = jZ + 1
	de = FE
	sa = FD
	sb = FA
	sc = FF | sc
	goto rq
rr:
	FE = de + 1
	goto rs
rt:
	FF = FC & 128
	goto ru
C:
	Sn = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(Sn)
	So = 12330
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(So)
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Sp != 42 {
		goto bG
	}
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Sq != 48 {
		goto bG
	}
	Sr = 49
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(Sr)
bG:
	*(*int32)(unsafe.Add(a, _consts[51])) = 28
	FT = 0
	goto cf
f:
	*(*int32)(unsafe.Add(a, _consts[51])) = E7
	goto C
ca:
	sg = 1
	FM = FJ - sg
	if FM != 0 {
		se = se + sg
		sf = sf + sg
		FJ = FM
		goto b9
	}
	FN = 0
	goto cb
cd:
	sj = 1
	FR = FO - sj
	if FR != 0 {
		sh = sh + sj
		si = si + sj
		FO = FR
		goto cc
	}
	FS = 0
	goto ce
cg:
	m.StepsLeft = b - 1
	ex = Fn10596(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ey = Fn4978(m, ex&-8+24)
	a = m.M
	b = m.StepsLeft
	Ss = m.ExcPending
	if Ss != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = ex
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ey))) = 94489280513
	FU = ey + 16
	if ex != 0 {
		goto rv
	}
rw:
	St = 0
	*(*uint8)(unsafe.Add(a, uint32(ex+FU))) = uint8(St)
	FV = ey
	goto ch
rv:
	base.MemoryCopy(m, FU, v, ex)
	goto rw
bN:
	Sv = 1
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(Sv)
	Sw = m.G0
	B = Sw - 800
	m.G0 = B
	sk = B + 32
	j0 = p
rx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j0 == 8 {
		goto ry
	}
	FZ = 0
	sl = FZ
	df = FZ
rz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if df != 64 {
		goto rA
	}
	sk = sk - -64
	j0 = j0 + 1
	goto rx
ry:
	sm = B + 96
	sn = 12640544
	j1 = p
rB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j1 == 4 {
		goto rC
	}
	so = sn
	j2 = 0
rD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j2 == 64 {
		goto rE
	}
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(j2+(B+32+j1<<7)))))
	ez = 0
rF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ez != 64 {
		goto rG
	}
	so = so - -64
	j2 = j2 + 1
	goto rD
rA:
	F0 = 16
	F1 = 1
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(j0<<6+9391264+df&32+sl&F0+int32(uint32(df)>>(uint(F1)%32))&15))))
	*(*uint8)(unsafe.Add(a, uint32(sk+df))) = uint8(Sx)
	sl = sl + F0
	df = df + F1
	goto rz
rE:
	sm = sm + 128
	sn = sn + 4096
	j1 = j1 + 1
	goto rB
rC:
	b9 = 0
rH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 != 64 {
		goto rI
	}
	dg = 0
rJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dg == 56 {
		goto rK
	}
	SO = 255
	*(*uint8)(unsafe.Add(a, uint32(B+672+dg))) = uint8(SO)
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(B+SP+735))) = uint8(dg)
	dg = dg + 1
	goto rJ
rG:
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(sm+ez))))
	SA = Sy<<4 | Sz
	*(*uint8)(unsafe.Add(a, uint32(so+ez))) = uint8(SA)
	ez = ez + 1
	goto rF
rI:
	F2 = 255
	*(*uint8)(unsafe.Add(a, uint32(B+736+b9))) = uint8(F2)
	SB = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[70]))))
	F3 = 1
	F4 = SB - F3
	*(*uint8)(unsafe.Add(a, uint32(B+544+b9))) = uint8(F4)
	*(*uint8)(unsafe.Add(a, uint32(B+608+F4&F2))) = uint8(b9)
	b9 = b9 + F3
	goto rH
rL:
	eJ = 0
rM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ != 32 {
		goto rN
	}
	sG = B
	kb = 0
rO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kb != 4 {
		goto rP
	}
	m.G0 = B + 800
	goto bO
rK:
	eA = 0
rQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eA != 48 {
		SN = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[71]))))
		*(*uint8)(unsafe.Add(a, uint32(B+SN+671))) = uint8(eA)
		eA = eA + 1
		goto rQ
	}
	eB = p
	sp = B + 544
	sq = B + 608
	sr = B + 736
	ss = B + 672
rR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 8 {
		goto rL
	}
	j3 = eB << 10
	eC = 0
rS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eC == 256 {
		goto rT
	}
	aw = 0
	j5 = eC << 2
	F5 = j3 + 12665120 + j5
	*(*int32)(unsafe.Add(a, uint32(F5))) = aw
	F6 = j5 + (j3 + 12656928)
	*(*int32)(unsafe.Add(a, uint32(F6))) = aw
	F7 = j5 + (j3 + 12673312)
	*(*int32)(unsafe.Add(a, uint32(F7))) = aw
	F8 = j5 + (j3 + 12681504)
	*(*int32)(unsafe.Add(a, uint32(F8))) = aw
	j6 = aw
	j7 = aw
	dh = aw
	j8 = aw
	j9 = aw
rU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dh != 8 {
		goto rV
	}
	eC = eC + 1
	goto rS
rW:
	di = 0
rX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di != 128 {
		goto rY
	}
	sF = 8
	eB = eB + 1
	sp = sp + sF
	sq = sq + sF
	sr = sr + sF
	ss = ss + 7
	goto rR
rT:
	j4 = eB << 9
	goto rW
rV:
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[72]))))
	if eC&SC == 0 {
		sv = j6
		sw = j7
		sx = j8
		sy = j9
		goto bH
	}
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+sq))))
	Ga = F9 << 2
	if uint32(F9) <= 31 {
		goto rZ
	}
	SE = *(*int32)(unsafe.Add(a, uint32(Ga+9391136-128)))
	Gc = j6 | SE
	*(*int32)(unsafe.Add(a, uint32(F5))) = Gc
	st = Gc
	su = j8
r0:
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(dh+sp))))
	Ge = Gd << 2
	if uint32(Gd) <= 31 {
		goto r1
	}
	SG = *(*int32)(unsafe.Add(a, uint32(Ge+9391136-128)))
	Gg = j9 | SG
	*(*int32)(unsafe.Add(a, uint32(F8))) = Gg
	sv = st
	sw = j7
	sx = su
	sy = Gg
bH:
	j6 = sv
	j7 = sw
	dh = dh + 1
	j8 = sx
	j9 = sy
	goto rU
rZ:
	SD = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[73])))
	Gb = j8 | SD
	*(*int32)(unsafe.Add(a, uint32(F6))) = Gb
	st = j6
	su = Gb
	goto r0
r1:
	SF = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[73])))
	Gf = j7 | SF
	*(*int32)(unsafe.Add(a, uint32(F7))) = Gf
	sv = st
	sw = Gf
	sx = su
	sy = j9
	goto bH
r2:
	di = di + 1
	goto rX
rY:
	eD = 0
	ka = di << 2
	Gh = j4 + 12693792 + ka
	*(*int32)(unsafe.Add(a, uint32(Gh))) = eD
	Gi = ka + (j4 + 12689696)
	*(*int32)(unsafe.Add(a, uint32(Gi))) = eD
	sz = eD
	sA = eD
	eE = eD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = eE + 1
	if eF != 8 {
		goto r3
	}
	eG = 0
	Go = ka + (j4 + 12701984)
	*(*int32)(unsafe.Add(a, uint32(Go))) = eG
	Gp = ka + (j4 + 12697888)
	*(*int32)(unsafe.Add(a, uint32(Gp))) = eG
	sC = eG
	eH = eG
	sD = eG
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = eH + 1
	if eI == 8 {
		goto r2
	}
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[74]))))
	if di&SK == 0 {
		eH = eI
		goto u
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(eI+ss-1))))
	if sE == 255 {
		eH = eI
		goto u
	}
	Gq = sE << 2
	if uint32(sE) <= 23 {
		goto r4
	}
	SM = *(*int32)(unsafe.Add(a, uint32(Gq+9391168-96)))
	Gs = sC | SM
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gs
	Gt = Gs
	Gu = sD
r5:
	sC = Gt
	eH = eI
	sD = Gu
	goto u
r3:
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[74]))))
	if di&SH == 0 {
		eE = eF
		goto t
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(eF+sr-1))))
	if sB == 255 {
		eE = eF
		goto t
	}
	Gj = sB << 2
	if uint32(sB) <= 27 {
		goto r6
	}
	SJ = *(*int32)(unsafe.Add(a, uint32(Gj+9391152-112)))
	Gl = sA | SJ
	*(*int32)(unsafe.Add(a, uint32(Gh))) = Gl
	Gm = sz
	Gn = Gl
r7:
	sz = Gm
	sA = Gn
	eE = eF
	goto t
r6:
	SI = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[75])))
	Gk = sz | SI
	*(*int32)(unsafe.Add(a, uint32(Gi))) = Gk
	Gm = Gk
	Gn = sA
	goto r7
r4:
	SL = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[76])))
	Gr = sD | SL
	*(*int32)(unsafe.Add(a, uint32(Gp))) = Gr
	Gt = sC
	Gu = Gr
	goto r5
rN:
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[77]))))
	Gv = 1
	*(*uint8)(unsafe.Add(a, uint32(B+SQ-Gv))) = uint8(eJ)
	eJ = eJ + Gv
	goto rM
rP:
	eK = 0
r8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eK == 256 {
		sG = sG + 8
		kb = kb + 1
		goto rO
	}
	sH = 0
	Gw = kb<<10 + 12706080 + eK<<2
	*(*int32)(unsafe.Add(a, uint32(Gw))) = sH
	sI = sH
	eL = sH
r9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL == 8 {
		eK = eK + 1
		goto r8
	}
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[72]))))
	if eK&SR != 0 {
		goto sa
	}
	Gy = sI
sb:
	sI = Gy
	eL = eL + 1
	goto r9
sa:
	SS = int32(*(*uint8)(unsafe.Add(a, uint32(sG+eL))))
	ST = *(*int32)(unsafe.Add(a, uint32(SS<<2)+uint32(_consts[73])))
	Gx = sI | ST
	*(*int32)(unsafe.Add(a, uint32(Gw))) = Gx
	Gy = Gx
	goto sb
bP:
	*(*int64)(unsafe.Add(a, uint32(s)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 1
	goto bQ
bS:
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	GA = 1
	SW = Gz << (uint(GA) % 32)
	*(*uint8)(unsafe.Add(a, uint32(kd+o))) = uint8(SW)
	kc = kc + base.B2i32(Gz != 0)
	kd = kd + GA
	goto bR
sc:
	sL = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(bi == sL)|base.B2i32(bi == 10)|base.B2i32(bi == 58) != 0 {
		dt = sL
		goto v
	}
	if bi == 95 {
		goto sd
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if base.B2i32(do == 0)|base.B2i32(do == 10)|base.B2i32(do == 58) != 0 {
		dt = sL
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+276)) = uint8(bi)
	UU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+277)) = uint8(UU)
	if 96 < uint32(do) {
		goto se
	}
	IR = 11
sf:
	if base.I32_extend8_s(do) <= 64 {
		goto sg
	}
	IS = IR
sh:
	if 96 < uint32(bi) {
		goto si
	}
	IT = 11
sj:
	if base.I32_extend8_s(bi) <= 64 {
		goto sk
	}
	IU = IT
sl:
	ky = (IS+do)<<6&4032 | (IU+bi)&63
	dp = 25
	J = v + 410
sm:
	UV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if UV != ky {
		goto sn
	}
so:
	tg = 0
	IX = dp >> 31
	UW = *(*int32)(unsafe.Add(a, _consts[78]))
	UX = *(*int32)(unsafe.Add(a, _consts[79]))
	UY = *(*int32)(unsafe.Add(a, _consts[80]))
	UZ = *(*int32)(unsafe.Add(a, _consts[81]))
	U0 = *(*int32)(unsafe.Add(a, _consts[82]))
	U1 = *(*int32)(unsafe.Add(a, _consts[83]))
	U2 = *(*int32)(unsafe.Add(a, _consts[84]))
	U3 = *(*int32)(unsafe.Add(a, _consts[85]))
	U4 = *(*int32)(unsafe.Add(a, _consts[86]))
	U5 = *(*int32)(unsafe.Add(a, _consts[87]))
	U6 = *(*int32)(unsafe.Add(a, _consts[88]))
	U7 = *(*int32)(unsafe.Add(a, _consts[89]))
	U8 = *(*int32)(unsafe.Add(a, _consts[90]))
	U9 = *(*int32)(unsafe.Add(a, _consts[91]))
	Va = *(*int32)(unsafe.Add(a, _consts[92]))
	Vb = *(*int32)(unsafe.Add(a, _consts[93]))
	Vc = base.B2i32(tg < dp)
	if tg < dp {
		goto sp
	}
	IY = 204
sq:
	if tg < dp {
		goto sr
	}
	IZ = 140
ss:
	Vd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = U4 | (U5 | (U6 | (U7 | (U8 | (U9 | (Va | Vb))))))
	I0 = s
	dr = UW | (UX | (UY | (UZ | (U0 | (U1 | (U2 | U3))))))
	th = dp ^ IX - IX
st:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if th != 0 {
		goto su
	}
	Jc = 2
	bm = 1020
	Jd = dr << (uint(Jc) % 32) & bm
	Vo = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[94])))
	Je = 6
	Jf = int32(uint32(dr)>>(uint(Je)%32)) & bm
	Vp = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[95])))
	Jg = 14
	Jh = int32(uint32(dr)>>(uint(Jg)%32)) & bm
	Vq = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[96])))
	Ji = 22
	Jj = int32(uint32(dr)>>(uint(Ji)%32)) & bm
	Vr = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[97])))
	Jk = dq << (uint(Jc) % 32) & bm
	Vs = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[98])))
	Jl = int32(uint32(dq)>>(uint(Je)%32)) & bm
	Vt = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[99])))
	Jm = int32(uint32(dq)>>(uint(Jg)%32)) & bm
	Vu = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[100])))
	Jn = int32(uint32(dq)>>(uint(Ji)%32)) & bm
	Vv = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = Vo | (Vp | (Vq | (Vr | (Vs | (Vt | (Vu | Vv))))))
	Vw = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[102])))
	Vx = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[103])))
	Vy = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[104])))
	Vz = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[105])))
	VA = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[106])))
	VB = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[107])))
	VC = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[108])))
	VD = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = Vw | (Vx | (Vy | (Vz | (VA | (VB | (VC | VD))))))
	VE = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+11)) = uint8(VE)
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>26))+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(VF)
	ax = 63
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>8)&ax)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+3)) = uint8(VG)
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>14)&ax)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(VH)
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>20)&ax)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(VI)
	eP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Jo = 2
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(eP<<(uint(Jo)%32)&60)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+10)) = uint8(VJ)
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>4)&ax)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+9)) = uint8(VK)
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>10)&ax)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(VL)
	Jp = 16
	Jq = ds<<(uint(Jp)%32) | int32(uint32(eP)>>(uint(Jp)%32))
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(Jq&ax)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+7)) = uint8(VM)
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>22)&ax)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+6)) = uint8(VN)
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>(uint(Jo)%32))&ax)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(VO)
	VP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Jq)>>12)&ax)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+5)) = uint8(VP)
	dt = v + 408
v:
	m.G0 = o + 16
	if dt == 0 {
		A = p
		goto b
	}
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if VQ == 42 {
		goto sv
	}
sw:
	m.StepsLeft = b - 1
	eQ = Fn10596(m, dt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn4978(m, eQ&-8+24)
	a = m.M
	b = m.StepsLeft
	VS = m.ExcPending
	if VS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eR))) = 94489280513
	Jr = eR + 16
	if eQ != 0 {
		goto sx
	}
sy:
	VT = 0
	*(*uint8)(unsafe.Add(a, uint32(eQ+Jr))) = uint8(VT)
	A = eR
	goto b
z:
	goto sc
w:
	dt = 0
	goto v
sd:
	sN = l1 + 1
	sO = 0
	sP = p
	sM = sN
	kk = sO
	kl = sP
sz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kk != 24 {
		goto sA
	}
	if kl == 0 {
		goto w
	}
	Hk = 0
	sS = l1 + 5
	sT = Hk
	sV = Hk
	sR = sS
	km = sT
	sU = sV
sB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if km != 24 {
		goto sC
	}
	sX = kc
sD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	if Ty != 0 {
		goto sE
	}
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(s)+284)) = uint8(Uj)
	Wj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(s)+276)) = Wj
	Uk = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+285)) = uint8(Uk)
	ky = sU
	dp = kl
	J = v + 417
	goto sm
sA:
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(sM))))
	if 96 < uint32(sQ) {
		goto sF
	}
	Hg = 11
sG:
	Hh = base.I32_extend8_s(sQ)
	if Hh <= 64 {
		goto sH
	}
	Hi = Hg
sI:
	Hj = (Hi + sQ) & 63
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(Hj)+uint32(_consts[110]))))
	if Tw != Hh {
		goto w
	}
	sN = sM + 1
	sO = kk + 6
	sP = int32(int64(Hj<<(uint(kk)%32)) | int64(kl))
	sM = sN
	kk = sO
	kl = sP
	goto sz
sF:
	Hg = 5
	goto sG
sH:
	Hi = 18
	goto sI
sC:
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(sR))))
	if 96 < uint32(sW) {
		goto sJ
	}
	Hl = 11
sK:
	Hm = base.I32_extend8_s(sW)
	if Hm <= 64 {
		goto sL
	}
	Hn = Hl
sM:
	Ho = (Hn + sW) & 63
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(Ho)+uint32(_consts[110]))))
	if Tx != Hm {
		goto w
	}
	sS = sR + 1
	sT = km + 6
	sV = int32(int64(Ho<<(uint(km)%32)) | int64(sU))
	sR = sS
	km = sT
	sU = sV
	goto sB
sJ:
	Hl = 5
	goto sK
sL:
	Hn = 18
	goto sM
bI:
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	If = 8
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	Ih = 16
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	Ij = 24
	ta = Id | (Ie<<(uint(If)%32) | Ig<<(uint(Ih)%32) | Ii<<(uint(Ij)%32))
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	Il = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	In = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	tb = Ik | (Il<<(uint(If)%32) | Im<<(uint(Ih)%32) | In<<(uint(Ij)%32))
	if ta|tb == 0 {
		goto bJ
	}
	Ul = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if tb != Ul {
		goto bJ
	}
	Um = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if ta == Um {
		goto bK
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(s)+272)) = ta
	*(*int32)(unsafe.Add(a, uint32(s)+268)) = tb
	bk = 1
	bl = 508
	Io = Id << (uint(bk) % 32) & bl
	Un = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[14])))
	Ip = Ie << (uint(bk) % 32) & bl
	Uo = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[15])))
	Iq = Ig << (uint(bk) % 32) & bl
	Up = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[16])))
	Ir = Ii << (uint(bk) % 32) & bl
	Uq = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[17])))
	Is = Ik << (uint(bk) % 32) & bl
	Ur = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[18])))
	It = Il << (uint(bk) % 32) & bl
	Us = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[19])))
	Iu = Im << (uint(bk) % 32) & bl
	Ut = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[20])))
	Iv = In << (uint(bk) % 32) & bl
	Uu = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[21])))
	Iw = Un | (Uo | (Up | (Uq | (Ur | (Us | (Ut | Uu))))))
	Uv = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[22])))
	Uw = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[23])))
	Ux = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[24])))
	Uy = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[25])))
	Uz = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[26])))
	UA = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[27])))
	UB = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[28])))
	UC = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[29])))
	Ix = Uv | (Uw | (Ux | (Uy | (Uz | (UA | (UB | UC))))))
	ks = -16
	kt = v + 208
	ku = v + 396
	Iy = 0
sN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ks == 0 {
		goto bK
	}
	Iz = -64
	UD = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+uint32(_consts[30]))))
	kv = Iy + UD
	IA = 28 - kv
	kw = int32(int64(int32(uint32(Ix)>>(uint(IA)%32))) | int64(Ix<<(uint(kv)%32)))
	IB = 12
	dn = 508
	IC = int32(uint32(kw)>>(uint(IB)%32)) & dn
	UE = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[31])))
	ID = 19
	IE = int32(uint32(kw)>>(uint(ID)%32)) & dn
	UF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[32])))
	IF = 5
	IG = int32(uint32(kw)>>(uint(IF)%32)) & dn
	UG = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[33])))
	IH = 127
	II = 2
	IJ = kw & IH << (uint(II) % 32)
	UH = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[34])))
	kx = int32(int64(Iw<<(uint(kv)%32)) | int64(int32(uint32(Iw)>>(uint(IA)%32))))
	IK = int32(uint32(kx)>>(uint(ID)%32)) & dn
	UI = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[35])))
	IL = int32(uint32(kx)>>(uint(IB)%32)) & dn
	UJ = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[36])))
	IM = int32(uint32(kx)>>(uint(IF)%32)) & dn
	UK = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[37])))
	IN = kx & IH << (uint(II) % 32)
	UL = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[38])))
	IO = UE | UF | UG | UH | UI | UJ | UK | UL
	*(*int32)(unsafe.Add(a, uint32(kt+Iz))) = IO
	*(*int32)(unsafe.Add(a, uint32(ku+Iz))) = IO
	UM = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[39])))
	UN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[40])))
	UO = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[41])))
	UP = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[42])))
	UQ = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[43])))
	UR = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[44])))
	US = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[45])))
	UT = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[46])))
	IP = UM | (UN | (UO | (UP | (UQ | (UR | (US | UT))))))
	*(*int32)(unsafe.Add(a, uint32(kt))) = IP
	*(*int32)(unsafe.Add(a, uint32(ku))) = IP
	IQ = 4
	ks = ks + 1
	kt = kt + IQ
	ku = ku - IQ
	Iy = kv
	goto sN
sE:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ca
	Tz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if Tz != ca {
		goto sO
	}
sP:
	Hr = *(*int32)(unsafe.Add(a, uint32(o)))
	kn = 16711935
	s2 = 8
	Hs = 24
	ko = base.I32_rotr(Hr&kn, s2) | base.I32_rotr(Hr, Hs)&kn
	Ht = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kp = base.I32_rotr(Ht&kn, s2) | base.I32_rotr(Ht, Hs)&kn
	Hu = 255
	Hv = 2
	Hw = kp & Hu << (uint(Hv) % 32)
	TA = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[78])))
	Hx = 6
	dk = 1020
	Hy = int32(uint32(kp)>>(uint(Hx)%32)) & dk
	TB = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[79])))
	Hz = 14
	HA = int32(uint32(kp)>>(uint(Hz)%32)) & dk
	TC = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[80])))
	HB = 22
	HC = int32(uint32(kp)>>(uint(HB)%32)) & dk
	TD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[81])))
	HD = ko & Hu << (uint(Hv) % 32)
	TE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[82])))
	HE = int32(uint32(ko)>>(uint(Hx)%32)) & dk
	TF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[83])))
	HF = int32(uint32(ko)>>(uint(Hz)%32)) & dk
	TG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[84])))
	HG = int32(uint32(ko)>>(uint(HB)%32)) & dk
	TH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[85])))
	TI = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[86])))
	TJ = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[87])))
	TK = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[88])))
	TL = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[89])))
	TM = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[90])))
	TN = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[91])))
	TO = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[92])))
	TP = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[93])))
	TQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dl = TI | (TJ | (TK | (TL | (TM | (TN | (TO | TP))))))
	HH = s
	dm = TA | (TB | (TC | (TD | (TE | (TF | (TG | TH))))))
	s3 = 1
sQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s3 != 0 {
		goto sR
	}
	HT = 2
	bj = 1020
	HU = dm << (uint(HT) % 32) & bj
	T1 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[94])))
	HV = 6
	HW = int32(uint32(dm)>>(uint(HV)%32)) & bj
	T2 = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[95])))
	HX = 14
	HY = int32(uint32(dm)>>(uint(HX)%32)) & bj
	T3 = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[96])))
	HZ = 22
	H0 = int32(uint32(dm)>>(uint(HZ)%32)) & bj
	T4 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[97])))
	H1 = dl << (uint(HT) % 32) & bj
	T5 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[98])))
	H2 = int32(uint32(dl)>>(uint(HV)%32)) & bj
	T6 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[99])))
	H3 = int32(uint32(dl)>>(uint(HX)%32)) & bj
	T7 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[100])))
	H4 = int32(uint32(dl)>>(uint(HZ)%32)) & bj
	T8 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = T1 | (T2 | (T3 | (T4 | (T5 | (T6 | (T7 | T8))))))
	T9 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[102])))
	Ua = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[103])))
	Ub = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[104])))
	Uc = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[105])))
	Ud = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[106])))
	Ue = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[107])))
	Uf = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[108])))
	Ug = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(o+s2))) = T9 | (Ua | (Ub | (Uc | (Ud | (Ue | (Uf | Ug))))))
	H5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	kr = 16711935
	H6 = 8
	H7 = 24
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_rotr(H5&kr, H6) | base.I32_rotr(H5, H7)&kr
	H8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = base.I32_rotr(H8&kr, H6) | base.I32_rotr(H8, H7)&kr
	eN = ca
sS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H9 = sX + eN
	if 7 < uint32(eN) {
		goto bI
	}
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(H9))))
	if Ia == 0 {
		goto bI
	}
	Ib = eN + o
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(Ib))))
	Ic = 1
	Ui = Uh ^ Ia<<(uint(Ic)%32)
	*(*uint8)(unsafe.Add(a, uint32(Ib))) = uint8(Ui)
	eN = eN + Ic
	goto sS
sO:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ca
	sY = 8388608
	sZ = 24
	s0 = 1
	s1 = ca
sT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = s1
		goto sP
	}
	if ca&s0 != 0 {
		goto sU
	}
	Hp = 0
sV:
	Hq = 1
	sY = int32(uint32(sY) >> (uint(Hq) % 32))
	sZ = sZ - 1
	s0 = s0 << (uint(Hq) % 32)
	s1 = Hp | s1
	goto sT
sU:
	Hp = sY
	goto sV
sR:
	s5 = dl
	s6 = 0
	s8 = HH
	s9 = dm
	s4 = s5
	eM = s6
	s7 = s8
	N = s9
sW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eM != 64 {
		HI = 4032
		HJ = 16515072
		HK = 258048
		HL = int32(uint32(N)>>15)&63 | (int32(uint32(N)>>13)&HI | (base.I32_rotl(N, int32(23))&HJ | int32(uint32(N)>>11)&HK))
		TR = *(*int32)(unsafe.Add(a, uint32(eM+(v+144))))
		HM = N<<1&62 | (N<<3&HI | (N<<7&HJ | (N<<5&HK | int32(uint32(N)>>31))))
		HN = (HL ^ HM) & TQ
		HO = HL ^ TR ^ HN
		HP = 4095
		TS = int32(*(*uint8)(unsafe.Add(a, uint32(HO&HP)+uint32(_consts[111]))))
		kq = 2
		TT = *(*int32)(unsafe.Add(a, uint32(TS<<(uint(kq)%32))+uint32(_consts[112])))
		HQ = 12
		TU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(HO)>>(uint(HQ)%32)))+uint32(_consts[113]))))
		TV = *(*int32)(unsafe.Add(a, uint32(TU<<(uint(kq)%32))+uint32(_consts[114])))
		TW = *(*int32)(unsafe.Add(a, uint32(eM+(v+208))))
		HR = HM ^ TW ^ HN
		TX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(HR)>>(uint(HQ)%32)))+uint32(_consts[115]))))
		TY = *(*int32)(unsafe.Add(a, uint32(TX<<(uint(kq)%32))+uint32(_consts[116])))
		TZ = int32(*(*uint8)(unsafe.Add(a, uint32(HR&HP)+uint32(_consts[117]))))
		T0 = *(*int32)(unsafe.Add(a, uint32(TZ<<(uint(kq)%32))+uint32(_consts[118])))
		HS = s4 ^ (TT | TV | TY | T0)
		s5 = N
		s6 = eM + 4
		s8 = HS
		s9 = HS
		s4 = s5
		eM = s6
		s7 = s8
		N = s9
		goto sW
	}
	dl = s7
	HH = s7
	dm = s4
	s3 = s3 - 1
	goto sQ
sX:
	sX = H9
	goto sD
bK:
	goto sX
se:
	IR = 5
	goto sf
sg:
	IS = 18
	goto sh
si:
	IT = 5
	goto sj
sk:
	IU = 18
	goto sl
sn:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ky
	tc = 8388608
	td = 24
	te = 1
	tf = 0
sY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if td == 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = tf
		goto so
	}
	if ky&te != 0 {
		goto sZ
	}
	IV = 0
s0:
	IW = 1
	tc = int32(uint32(tc) >> (uint(IW) % 32))
	td = td - 1
	te = te << (uint(IW) % 32)
	tf = IV | tf
	goto sY
sZ:
	IV = tc
	goto s0
sp:
	IY = 76
	goto sq
sr:
	IZ = 12
	goto ss
su:
	tj = dq
	tk = 0
	tm = I0
	tn = dr
	ti = tj
	eO = tk
	tl = tm
	O = tn
s1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eO != 64 {
		I1 = 4032
		I2 = 16515072
		I3 = 258048
		I4 = int32(uint32(O)>>15)&63 | (int32(uint32(O)>>13)&I1 | (base.I32_rotl(O, int32(23))&I2 | int32(uint32(O)>>11)&I3))
		Ve = *(*int32)(unsafe.Add(a, uint32(eO+(s+IZ))))
		I5 = O<<1&62 | (O<<3&I1 | (O<<7&I2 | (O<<5&I3 | int32(uint32(O)>>31))))
		I6 = (I4 ^ I5) & Vd
		I7 = I4 ^ Ve ^ I6
		I8 = 4095
		Vf = int32(*(*uint8)(unsafe.Add(a, uint32(I7&I8)+uint32(_consts[111]))))
		kz = 2
		Vg = *(*int32)(unsafe.Add(a, uint32(Vf<<(uint(kz)%32))+uint32(_consts[112])))
		I9 = 12
		Vh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I7)>>(uint(I9)%32)))+uint32(_consts[113]))))
		Vi = *(*int32)(unsafe.Add(a, uint32(Vh<<(uint(kz)%32))+uint32(_consts[114])))
		Vj = *(*int32)(unsafe.Add(a, uint32(eO+(s+IY))))
		Ja = I5 ^ Vj ^ I6
		Vk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ja)>>(uint(I9)%32)))+uint32(_consts[115]))))
		Vl = *(*int32)(unsafe.Add(a, uint32(Vk<<(uint(kz)%32))+uint32(_consts[116])))
		Vm = int32(*(*uint8)(unsafe.Add(a, uint32(Ja&I8)+uint32(_consts[117]))))
		Vn = *(*int32)(unsafe.Add(a, uint32(Vm<<(uint(kz)%32))+uint32(_consts[118])))
		Jb = ti ^ (Vg | Vi | Vl | Vn)
		tj = O
		tk = eO + 4
		tm = Jb
		tn = Jb
		ti = tj
		eO = tk
		tl = tm
		O = tn
		goto s1
	}
	dq = tl
	I0 = tl
	dr = ti
	th = th - 1
	goto st
sv:
	VR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if VR == 48 {
		A = p
		goto b
	}
	goto sw
sx:
	base.MemoryCopy(m, Jr, dt, eQ)
	goto sy
}
func Fn2594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jn, d, jo, cX, jp, jq, K, af, ex, ey, t, ez, ag, jr, eA, eB int32
	var js, jt, eC, ju, jv, cY, jw, jx, bF, bd, aK, jy, eD, eE, jz, bG int32
	var eF, eG, eH, eI, aL, z, eJ, eK, ah, jA, jB, eL, jC, jD, cZ, jE int32
	var jF, eM, bH, ai, aM, eN, jG, jH, eO, eP, c, V, aN, c0, bI, c1 int32
	var bJ, c2, eQ, eR, c3, eS, be, aO, eT, eU, eV, eW, jI, jJ, bf, jK int32
	var bg, c4, bK, c5, eX, jL, bL, aj, eY, S, c6, bM, bN, bO, c7, eZ int32
	var e0, e1, e2, e3, c8, c9, da, e4, db, e5, bP, L, G, e, e6, e7 int32
	var e8, e9, g, fa, F, bQ, bR, jM, dc, jN, jO, dd, bh, bi, fb, bS int32
	var fc, jP, aP, jQ, jR, aQ, jS, jT, jU, jV, R, jW, fd, fe, bj, jX int32
	var jY, jZ, j0, bk, j1, j2, j3, j4, j5, j6, j7, de, aR, j8, j9, ka int32
	var ff, kb, kc, fg, kd, fh, ke, fi, df, kf, kg, kh, dg, dh, di, fj int32
	var fk, fl, dj, fm, dk, ki, kj, fn, fo, aS, fp, u, fq, ak, kk, fr int32
	var fs, kl, km, ft, kn, ko, dl, kp, kq, bT, bl, k, A, fu, kr, fv int32
	var fw, ks, bm, kt, ku, kv, kw, fx, kx, ky, kz, kA, kB, kC, kD, al int32
	var dm, aT, r, kE, fy, v, fz, am, kF, fA, fB, kG, kH, fC, kI, kJ int32
	var dn, kK, kL, bU, bn, l, B, fD, kM, fE, fF, kN, bo, kO, kP, kQ int32
	var kR, fG, kS, kT, Z, kU, bV, kV, j, fH, fI, kW, kX, kY, bW, fJ int32
	var bX, kZ, k0, fK, fL, fM, k1, fN, k2, fO, fP, w, fQ, an, k3, fR int32
	var fS, k4, k5, fT, k6, k7, do, k8, k9, bY, bp, ao, la, lb, lc, dp int32
	var bq, br, fU, ap, dq, ld, dr, le, lf, ds, dt, du, lg, fV, fW, lh int32
	var li, lj, lk, ll, lm, ln, fX, lo, dv, fY, fZ, lp, f0, dw, lq, lr int32
	var ls, dx, aU, lt, bZ, lu, lv, lw, f1, f2, lx, ly, lz, lA, lB, lC int32
	var dy, lD, T, f3, lE, b0, aa, f4, f5, lF, f6, lG, lH, lI, dz, f7 int32
	var f8, lJ, f9, lK, ga, lL, lM, lN, lO, lP, gb, lQ, lR, gc, gd, x int32
	var ge, aq, lS, gf, gg, lT, lU, gh, lV, lW, dA, lX, lY, b1, bs, n int32
	var C, gi, lZ, gj, gk, l6, bt, l7, l8, l9, ma, gl, mb, mc, b2, md int32
	var U, D, ar, me, gm, gn, mf, gp, mg, mh, gq, mi, mj, mk, ml, gr int32
	var mm, mn, gs, gt, mo, gu, mp, gv, bu, b3, dB, H, b4, aV, mq, mr int32
	var ms, gw, gx, dC, gy, mt, mu, dD, mv, gz, mw, mx, dE, b5, my, b6 int32
	var b7, mz, mA, gA, dF, gB, mB, b8, as, mC, at, mD, gC, gD, mE, mF int32
	var dG, dH, mG, mH, gE, dI, mI, f, dJ, b9, gF, dK, mJ, mK, ca, dL int32
	var gG, mL, mM, gH, gI, dM, mN, gJ, mO, mP, h, I, q, ab, cb, gK int32
	var y, gL, au, mQ, gM, gN, mR, mS, gO, mT, mU, dN, mV, mW, cc, bv int32
	var o, E, gP, mX, gQ, gR, mY, mZ, dO, m0, m1, cd, dP, ce, m2, gS int32
	var m3, m4, m5, gT, m6, cf, gU, cg, dQ, ch, m7, gV, m8, m9, na, nb int32
	var nc, nd, gW, ne, ci, gX, cj, dR, ck, nf, gY, ng, nh, ni, nj, dS int32
	var nk, cl, dT, cm, nl, gZ, nm, nn, no, g0, np, av, nq, nr, ns, dU int32
	var nt, dV, nu, cn, dW, co, nv, g1, g2, nw, nx, ny, g3, nz, g4, nA int32
	var nB, nC, nD, nE, ac, nF, nG, g5, nH, nI, nJ, g6, dX, nK, cp, dY int32
	var cq, nL, g7, nM, nN, nO, dZ, cr, g8, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, aW, g9, nY, d0, nZ, cs, d1, ct, n0, ha, n1, n2, n3, aX int32
	var hb, aY, aw, hc, hd, bw, he, n4, hf, n5, n6, n7, n8, n9, oa, ob int32
	var aZ, hg, hh, hi, bx, cu, hj, hk, oc, od, oe, of, d2, hl, og, oh int32
	var a0, hm, hn, ho, by, cv, hp, hq, oi, oj, ok, ol, W, X, om, ax int32
	var ad, ay, a1, hr, hs, ht, hu, cw, a2, hv, on, oo, hw, hx, hy, op int32
	var oq, or, os, cx, az, hz, hA, aA, hB, ot, a3, ou, d3, hC, ov, ow int32
	var hD, ox, hE, oy, oz, oA, Y, P, s, a4, hF, hG, hH, oB, oC, d4 int32
	var oD, hI, hJ, cy, cz, hK, hL, oE, hM, d5, hN, oF, hO, oG, hP, oH int32
	var oI, hQ, oJ, oK, d6, d7, hR, hS, hT, d8, hU, hV, oL, oM, cA, hW int32
	var hX, oN, oO, hY, ae, oP, oQ, hZ, oR, cB, d9, h0, oS, h1, oT, h2 int32
	var a5, oU, oV, cC, oW, oX, ea, h3, a6, h4, oY, h5, eb, h6, oZ, o0 int32
	var ec, h7, o1, o2, o3, h8, o4, o5, o6, cD, ed, h9, o7, o8, ia, ee int32
	var a7, cE, o9, pa, ib, pb, ic, pc, pd, id, pe, ef, pf, pg, ph, pi int32
	var pj, pk, bz, eg, ie, pl, ig, pm, ih, a8, pn, eh, po, ii, pp, pq int32
	var ei, cF, pr, cG, cH, ps, pt, ij, ik, pu, pv, il, cI, aB, pw, im int32
	var in, cJ, px, a9, cK, py, pz, io, ip, pA, iq, ir, is, pB, it, iu int32
	var iv, iw, pC, cL, aC, J, p, cM, ix, aD, iy, pD, iz, pE, pF, pG int32
	var pH, ej, pI, iA, iB, aE, aF, cN, cO, cP, iC, pJ, pK, pL, pM, iD int32
	var pN, iE, pO, iF, iG, N, O, Q, ba, cQ, iH, pP, ek, cR, el, pQ int32
	var iI, pR, pS, bA, iJ, pT, iK, pU, em, iL, pV, aG, aH, aI, aJ, iM int32
	var iN, iO, pW, iP, en, iQ, iR, pX, pY, bB, pZ, p0, iS, p1, bC, eo int32
	var p2, iT, p3, p4, iU, p5, iV, p6, p7, iW, p8, p9, iX, qa, iY, qb int32
	var qc, qd, qe, iZ, qf, cS, i0, qg, i1, i2, qh, qi, i3, qj, qk, i4 int32
	var ql, qm, i5, qn, qo, qp, qq, i6, qr, qs, i7, qt, cT, i8, qu, qv int32
	var qw, qx, qy, qz, qA, ep, qB, i9, qC, qD, eq, cU, qE, cV, cW, qF int32
	var qG, ja, jb, er, qH, bD, qI, qJ, jc, qK, qL, qM, bE, qN, qO, jd int32
	var qP, je, qQ, qR, jf, qS, qT, qU, jg, es, jh, qV, i, bb int32
	var et, bc, eu, qW, ji, jj, ev, qX, jk, ew, jl, jm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jr, kk, kF, k3, lS, mQ, m4, m9, nh, nn, nx, nN, nV, n2, og, oD
	_ = pI
	jn = m.G0
	d = jn - 32
	m.G0 = d
	if l0 == 0 {
		goto br
	}
	c = l0
	V = l2
	aN = l3
bs:
	*(*int32)(unsafe.Add(a, _consts[119])) = c
	c0 = V + aN
	bI = V
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = bI + 4
	if uint32(c0) < uint32(c1) {
		c3 = bI
		goto bu
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	c2 = 16843009
	eQ = (bJ ^ 151587081 - c2 | (bJ ^ 168430090 - c2 | (bJ ^ 218959117 - c2))) & (bJ ^ -1) & -2139062144
	if eQ == 0 {
		bI = c1
		goto bt
	}
	eR = 16843009
	c3 = c1 + int32(uint32((eQ-1)&eR*eR)>>24) - 5
bu:
	eS = 1
	be = c3 - V
	aO = c3
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c0) <= uint32(aO) {
		goto bw
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if int32(1)<<(uint(eT)%32)&9728 != 0 {
		goto bx
	}
	eU = 0
by:
	if eU == 0 {
		goto bz
	}
	eW = 0
	m.StepsLeft = b - 1
	jI = Fn2596(m, aO, 19)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI != 0 {
		bL = aN
		aj = eW
		goto aw
	}
	m.StepsLeft = b - 1
	bf = Fn2322(m, aN+1)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if bf == 0 {
		bL = aN
		aj = eW
		goto aw
	}
	if be != 0 {
		goto bA
	}
bB:
	bg = be + bf
	c4 = aO
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = c4 + 1
	if uint32(bK) < uint32(c0) {
		goto bC
	}
	jL = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(jL)
	bL = bg - bf
	aj = bf
aw:
	if V == aj {
		S = V
		c6 = bL
		bM = aj
		bN = eS
		goto ay
	}
	eY = 0
	if aj == eY {
		goto az
	}
	S = aj
	c6 = bL
	bM = aj
	bN = eY
ay:
	if uint32(l5) <= 30 {
		goto bD
	}
bE:
	bO = l5
bF:
	if uint32(bO) <= 42 {
		goto bG
	}
	c7 = 0
bH:
	if c7 == 0 {
		goto bI
	}
	if l4 != 0 {
		goto bJ
	}
	eZ = 1
bK:
	e0 = 40
	e1 = l1 + e0
	e2 = 32
	e3 = l1 + e2
	c8 = c + e0
	c9 = c + e2
	da = c + 76
	e4 = 68
	db = l1 + e4
	e5 = 12
	bP = l1 + e5
	L = c + e5
	G = c + e4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	e = S + c6
	e6 = eZ
	e7 = 10333248
	e8 = c7
	e9 = bO
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = e6
	fa = 0
	F = e7
	bQ = e8
	bR = e9
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch g - 1 {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	case 3:
		goto bP
	case 4:
		goto bQ
	case 5:
		goto bR
	case 6:
		goto bS
	case 7:
		goto bT
	case 8:
		goto bU
	case 9:
		goto bV
	case 10, 11:
		goto bW
	case 12:
		goto bX
	case 13:
		goto bY
	case 14:
		goto bZ
	case 15:
		goto b0
	case 16:
		goto b1
	case 17:
		goto b2
	case 18:
		goto b3
	case 19:
		goto b4
	case 20:
		goto b5
	default:
	}
aA:
	i = 1
c:
	if bN != 0 {
		bb = i
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = bM
	bb = i
q:
	m.G0 = d + 32
	m.StepsLeft = b
	return bb
az:
	bb = 2
	goto q
br:
	jo = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	cX = Fn2359(m, jo, 88)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if cX == 0 {
		goto az
	}
	jq = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(cX)+84)) = jq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	K = l2 + l3
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	af = l2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) <= uint32(af) {
		goto K
	}
	ex = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if 32 < ex {
		goto K
	}
	if ex < 0 {
		goto b6
	}
	eD = af + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eD
	af = eD
	goto aB
a:
	m.StepsLeft = b
	return 0
K:
	if l2 != af {
		goto b7
	}
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bG) <= uint32(eF) {
		goto b8
	}
	eG = d + 28
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = 1
	aL = eI
	z = eH - eI
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = z + 1
	if uint32(eJ) <= uint32(eF) {
		goto ca
	}
	eK = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	ah = eK & 255
	if 0 <= eK {
		ai = ah
		aM = z
		goto r
	}
	if ah&224 == 192 {
		goto cb
	}
	if ah&240 == 224 {
		goto cc
	}
	if ah&248 == 240 {
		goto cd
	}
	eM = 1
	if base.B2i32(3 < aL) == 0 {
		aL = aL + eM
		z = z - eM
		goto b9
	}
	ai = 2097151
	aM = eH - 4
r:
	*(*int32)(unsafe.Add(a, uint32(eG))) = aM
	if base.B2i32(ai == 2097151)|base.B2i32(uint32(ai) < 33) != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bG
b8:
	if bG != K {
		goto ce
	}
	eO = K
cf:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = cX
	V = eP
	aN = eO - eP
	goto bs
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	goto K
b6:
	ey = d + 12
	t = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	ag = ez & 255
	if 0 <= ez {
		goto ch
	}
	if ag&224 == 192 {
		goto ci
	}
	if ag&240 == 224 {
		goto cj
	}
	if ag&248 == 240 {
		goto ck
	}
	bF = t + 1
L:
	bd = bF
	aK = 2097151
z:
	*(*int32)(unsafe.Add(a, uint32(ey))) = bd
	if base.B2i32(32 <= uint32(aK))&base.B2i32(aK != 2097151) != 0 {
		goto cg
	}
	jy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = jy
	goto aB
ch:
	jr = base.B2i32(K-t <= 0)
	if K-t <= 0 {
		goto cl
	}
	eA = t + 1
cm:
	if K-t <= 0 {
		goto cn
	}
	eB = ag
co:
	bd = eA
	aK = eB
	goto z
cl:
	eA = K
	goto cm
cn:
	eB = 2097151
	goto co
ci:
	if K-t < 2 {
		bF = K
		goto L
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	bd = t + 2
	aK = ag<<6&1984 | js&127
	goto z
cj:
	if K-t < 3 {
		bF = K
		goto L
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	eC = 127
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	bd = t + 3
	aK = jt&eC | (ag<<12&61440 | ju&eC<<6)
	goto z
ck:
	if K-t < 4 {
		bF = K
		goto L
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	cY = 127
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	bd = t + 4
	aK = jv&cY | (ag<<18&1835008 | jw&cY<<12 | jx&cY<<6)
	goto z
b7:
	m.StepsLeft = b - 1
	eE = Fn2596(m, l2, 19)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if eE != 0 {
		bb = eE
		goto q
	}
	goto aC
A:
	ai = 2097151
	aM = bH
	goto r
ca:
	bH = z + 1
	goto A
cb:
	if aL < 2 {
		bH = z
		goto A
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	ai = ah<<6&1984 | jA&127
	aM = z
	goto r
cc:
	if aL < 3 {
		bH = z
		goto A
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	eL = 127
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	ai = jB&eL | (ah<<12&61440 | jC&eL<<6)
	aM = z
	goto r
cd:
	if aL < 4 {
		bH = z
		goto A
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	cZ = 127
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	ai = jD&cZ | (ah<<18&1835008 | jE&cZ<<12 | jF&cZ<<6)
	aM = z
	goto r
ce:
	m.StepsLeft = b - 1
	eN = Fn2596(m, bG, 19)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if eN != 0 {
		bb = eN
		goto q
	}
	jH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eO = jH
	goto cf
bw:
	S = V
	c6 = aN
	bM = V
	bN = eS
	goto ay
bx:
	eU = base.B2i32(uint32(eT) <= 13)
	goto by
bz:
	eV = 1
	be = be + eV
	aO = aO + eV
	goto bv
bA:
	base.MemoryCopy(m, bf, V, be)
	goto bB
bC:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if int32(1)<<(uint(c5)%32)&9728 != 0 {
		goto cp
	}
	eX = 0
cq:
	if eX != 0 {
		c4 = bK
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(c5)
	bg = bg + 1
	c4 = bK
	goto ax
cp:
	eX = base.B2i32(uint32(c5) <= 13)
	goto cq
bI:
	i = 9
	goto c
bD:
	if int32(1)<<(uint(l5)%32)&1174405127 != 0 {
		bO = 27
		goto bF
	}
	goto bE
bG:
	c7 = bO*24 + 10328272
	goto bH
bJ:
	eZ = l4
	goto bK
cr:
	i = 12
	goto c
i:
	goto cr
aD:
	if l4 == 0 {
		g = 3
		goto b
	}
	goto i
h:
	i = 2
	goto c
d:
	i = 0
	goto c
bO:
	if l1 == 0 {
		goto cs
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if qM == 1 {
		goto ct
	}
	qU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if qU == 7 {
		goto cu
	}
	jg = 6
cv:
	g = jg
	goto b
bP:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e-bD < 2 {
		goto M
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if qI != 47 {
		goto M
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	if qJ != 47 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bD + 2
	g = 9
	goto b
bQ:
	jb = 18
	er = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(er) {
		g = jb
		goto b
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if qH != 47 {
		g = jb
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = er + 1
	g = 10
	goto b
bR:
	qe = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iZ = Fn2611(m, l1, c, qe)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if iZ != 0 {
		i = iZ
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e-cS <= 0 {
		goto N
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if i0 == 47 {
		goto cw
	}
	if i0 != 92 {
		goto N
	}
	qg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qg == 1 {
		goto N
	}
	i1 = cS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i1
	m.StepsLeft = b - 1
	i2 = Fn2596(m, i1, 22)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	if i2 == 0 {
		g = 7
		goto b
	}
	i = i2
	goto c
bS:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e-bC <= 0 {
		goto O
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p2 != 1 {
		goto cx
	}
	if eo != 47 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC + 1
	g = 10
	goto b
bT:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e-bB < 2 {
		goto P
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if pZ != 47 {
		goto P
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+1)))
	if p0 != 47 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB + 2
	g = 9
	goto b
bU:
	iP = 10
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(en) {
		g = iP
		goto b
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if base.B2i32(iQ != 92)&base.B2i32(iQ != 47) != 0 {
		g = iP
		goto b
	}
	m.StepsLeft = b - 1
	iR = Fn2596(m, en, 20)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if iR != 0 {
		i = iR
		goto c
	}
	pY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pY + 1
	g = 9
	goto b
bV:
	iF = 0
	iG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = iG
	O = iF
	Q = iG
	ba = iF
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(Q) {
		goto s
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cQ != 92 {
		goto cz
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pV != 1 {
		goto s
	}
	aG = N
	aH = O
	aI = Q
	aJ = ba
n:
	iM = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iM
	N = aG
	O = aH
	Q = iM
	ba = aJ
	goto cy
Q:
	m.StepsLeft = b - 1
	iE = Fn2596(m, aC, 24)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if iE != 0 {
		i = iE
		goto c
	}
	goto i
bW:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l4 != 0 {
		goto cA
	}
cB:
	J = base.B2i32(cL == 1)
	p = aC
	cM = fa
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(p) {
		goto R
	}
	ix = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aD - 88 {
	case 0:
		goto aE
	case 1, 2:
		goto aF
	case 3:
		cN = J
		cO = p
		cP = ix
		goto S
	case 4:
		goto cD
	case 5:
		goto cE
	default:
	}
	switch aD - 35 {
	case 0:
		goto R
	case 1:
		goto aF
	case 2:
		goto cF
	default:
	}
	if aD == 58 {
		goto cG
	}
	if aD == 120 {
		goto aE
	}
	if base.B2i32(aD == 47)|base.B2i32(aD == 63) != 0 {
		goto R
	}
aF:
	if base.I32_extend8_s(aD) < 0 {
		goto cH
	}
	iy = J
cI:
	aE = iy
	aF = p
o:
	cN = aE
	cO = aF
	cP = cM
S:
	iC = cO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iC
	J = cN
	p = iC
	cM = cP
	goto cC
p:
	if l4 == 0 {
		g = 17
		goto b
	}
	goto d
bX:
	il = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cI = 0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = cI + il
	pw = base.B2i32(uint32(e) <= uint32(aB))
	if uint32(e) <= uint32(aB) {
		goto cK
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if 9 < uint32((im-48)&255) {
		cJ = im
		goto aG
	}
	in = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB + in
	cI = cI + in
	goto cJ
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	h8 = Fn2608(m, 10333360, c, o3)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if h8 != 0 {
		i = h8
		goto c
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn2590(m, L, o5)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(cD) {
		ee = 0
		goto aH
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if ed != 47 {
		goto cL
	}
	ia = cD
cM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ia + 1
	g = 15
	F = 10333360
	goto b
bZ:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(cA) {
		goto aI
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if hW != 47 {
		goto cN
	}
	hY = cA
cO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hY + 1
	g = 16
	goto b
b0:
	oA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = base.B2i32(oA == 1)
	s = Y
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(s) {
		goto B
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch a4 - 35 {
	case 0:
		goto B
	case 1:
		goto aJ
	case 2:
		goto cP
	default:
	}
	switch a4 - 88 {
	case 0:
		goto aK
	case 1, 2, 3:
		goto aJ
	case 4:
		goto B
	default:
	}
	if a4 == 120 {
		goto aK
	}
	if base.B2i32(a4 == 47)|base.B2i32(a4 == 63) != 0 {
		goto B
	}
aJ:
	hF = s + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hF
	if base.I32_extend8_s(a4) < 0 {
		goto cQ
	}
	hG = P
cR:
	P = hG
	s = hF
	goto T
b1:
	hA = 0
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hB = base.B2i32(uint32(e) <= uint32(aA))
	if hB == hA {
		goto cS
	}
	a3 = hA
cT:
	ou = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ou != 1 {
		goto cU
	}
	if l4 != 0 {
		goto aL
	}
	if a3 != 35 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 1
	g = 21
	goto b
b2:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b2
	md = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = md
	D = b2
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(D) {
		goto aM
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[122]))))
	if me == 0 {
		at = U
		goto j
	}
	if ar != 37 {
		goto cX
	}
	if e-D < 3 {
		goto t
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[123]))))
	if mf == 255 {
		goto t
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[123]))))
	if mg == 255 {
		goto t
	}
	if base.B2i32(gn != 50)|base.B2i32(gp|32 != 101) != 0 {
		goto U
	}
	mh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == mh {
		goto V
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if gq == 47 {
		goto V
	}
	if gq != 92 {
		goto U
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mi == 1 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	gv = d + 24
	bu = 0
	b3 = d + 28
	dB = *(*int32)(unsafe.Add(a, uint32(b3)))
	H = dB
	b4 = 3
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(H) {
		goto C
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aV != 92 {
		goto cZ
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mq != 1 {
		goto C
	}
c0:
	if base.B2i32(l4 == bu)&(base.B2i32(aV == 63)|base.B2i32(aV == 35)) != 0 {
		goto C
	}
	if aV != 46 {
		goto c1
	}
	gw = H
c2:
	gx = 1
	H = gw + gx
	b4 = b4 - gx
	goto cY
b3:
	lE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(lE)
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = b0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(aa) {
		goto c3
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if base.B2i32(dz != 63)&base.B2i32(dz != 35) == 0 {
		goto c4
	}
	gd = d + 8
	x = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	aq = ge & 255
	if 0 <= ge {
		goto c5
	}
	if aq&224 == 192 {
		goto c6
	}
	if aq&240 == 224 {
		goto c7
	}
	if aq&248 == 240 {
		goto c8
	}
	b1 = x + 1
X:
	bs = b1
	n = 2097151
D:
	*(*int32)(unsafe.Add(a, uint32(gd))) = bs
	if uint32(n-160) <= 2096991 {
		goto c9
	}
	gi = 255
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(n&gi)+uint32(_consts[124]))))
	gj = base.B2i32(lZ != gi)
da:
	gk = gj
db:
	l6 = base.B2i32(n != 37)
	if l6&base.B2i32(gk == 0) != 0 {
		goto Y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 37 {
		aa = bt
		goto W
	}
	if e-bt < 2 {
		goto Y
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+uint32(_consts[123]))))
	if l8 == 255 {
		goto Y
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+uint32(_consts[123]))))
	if ma != 255 {
		aa = bt
		goto W
	}
Y:
	m.StepsLeft = b - 1
	gl = Fn2596(m, aa, 19)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if gl != 0 {
		i = gl
		goto c
	}
	mc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = mc
	goto W
b4:
	if bR == 27 {
		goto dc
	}
	kC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kC != 1 {
		goto dd
	}
de:
	al = 10328920
	dm = 27
aN:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = aT
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(r) {
		goto aO
	}
	if l4 == 0 {
		goto df
	}
dg:
	fy = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	am = fz & 255
	if 0 <= fz {
		goto dh
	}
	if am&224 == 192 {
		goto di
	}
	if am&240 == 224 {
		goto dj
	}
	if am&248 == 240 {
		goto dk
	}
	bU = v + 1
aa:
	bn = bU
	l = 2097151
E:
	*(*int32)(unsafe.Add(a, uint32(fy))) = bn
	if uint32(l-160) <= 2096991 {
		goto dl
	}
	fD = 255
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l&fD)+uint32(_consts[124]))))
	fE = base.B2i32(kM != fD)
dm:
	fF = fE
dn:
	kN = base.B2i32(l != 37)
	if kN&base.B2i32(fF == 0) != 0 {
		goto ab
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 37 {
		r = bo
		goto Z
	}
	if e-bo < 2 {
		goto ab
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[123]))))
	if kP == 255 {
		goto ab
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+uint32(_consts[123]))))
	if kR != 255 {
		r = bo
		goto Z
	}
ab:
	m.StepsLeft = b - 1
	fG = Fn2596(m, r, 19)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if fG != 0 {
		i = fG
		goto c
	}
	kT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = kT
	goto Z
b5:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = fo
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) < uint32(e) {
		goto do
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	kA = Fn2599(m, fo, aS, da, kz, 10332832, 2, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	i = kA
	goto c
aP:
	bh = dd + 1
	bi = dd + (1 - S)
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	fb = base.B2i32(uint32(e) <= uint32(bh))
	if fb == 0 {
		goto dq
	}
dr:
	if l4 == 0 {
		goto ds
	}
	if base.B2i32(fb == 0)|base.B2i32(l4 != 1) != 0 {
		goto i
	}
dt:
	aP = 0
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 96 {
		goto dv
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[125])))
	if bi == jQ {
		goto dw
	}
dx:
	aP = aP + 16
	goto du
bM:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(dc) {
		goto aD
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	jO = *(*int32)(unsafe.Add(a, uint32(jN<<2)+uint32(_consts[126])))
	if jO == 255 {
		goto aD
	}
	dd = dc
	goto aP
bN:
	jM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dd = jM
	goto aP
dy:
	fn = 1
	bh = bh + fn
	bi = bi + fn
	goto dp
dq:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	fc = 2
	jP = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(fc)%32))+uint32(_consts[127])))
	if base.B2i32(jP != 255)|base.B2i32(uint32(bS-45) < uint32(fc))|base.B2i32(bS == 43) != 0 {
		goto dy
	}
	if bS == 58 {
		goto dt
	}
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	g = 3
	goto b
dz:
	if l4 == 0 {
		goto dA
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fe = 1
	bj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if base.B2i32(fd != fe) != base.B2i32(bj != fe) {
		goto d
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if jX != 0 {
		goto aQ
	}
	jY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if jY != 0 {
		goto aQ
	}
	if bj != 7 {
		goto aR
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if jZ != 0 {
		goto d
	}
aR:
	if fd != 7 {
		bk = bj
		goto aS
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if j0 == 5 {
		goto d
	}
	bk = bj
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	j3 = Fn2597(m, c, j1, j2-S)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if j3 != 0 {
		goto h
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	j6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn2574(m, c, j5, S, j6-S)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = de + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	if l4 != 0 {
		goto dB
	}
	if bk != 1 {
		goto dC
	}
	if uint32(e) <= uint32(aR) {
		goto aT
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ki != 47 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = de + 2
	g = 5
	F = R
	goto b
aU:
	goto dz
dv:
	R = 10333264
	goto aU
dw:
	jR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[128])))
	aQ = 0
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != bi {
		goto dE
	}
dF:
	if uint32(bi) <= uint32(aQ) {
		R = aP + 10333280
		goto aU
	}
	goto dx
dE:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR+aQ))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[129]))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(S+aQ))))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+uint32(_consts[129]))))
	if jT == jV {
		aQ = aQ + 1
		goto dD
	}
	goto dF
dA:
	jW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bk = jW
	goto aS
aQ:
	if bj == 7 {
		goto d
	}
	goto aR
dB:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if j8 != 1 {
		goto d
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	if j9 != ka {
		goto d
	}
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(ff)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(ff)
	goto d
dC:
	if bk == 7 {
		goto dG
	}
	if l1 == 0 {
		goto ad
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fh != ke {
		goto ad
	}
	fi = 4
	if fh != 1 {
		g = fi
		F = R
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if df != kf {
		goto ad
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	kh = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = 0
	if df == dg {
		dk = dg
		goto aV
	}
	dh = kg
	di = kh
	fj = df
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if fk == fl {
		goto dI
	}
	dk = fk - fl
aV:
	if dk == 0 {
		g = fi
		F = R
		goto b
	}
ad:
	g = 8
	F = R
	goto b
dG:
	if e-aR < 2 {
		goto aW
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if kb != 47 {
		goto aW
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(de)+2)))
	if kc == 47 {
		g = 14
		F = R
		goto b
	}
aW:
	m.StepsLeft = b - 1
	fg = Fn2596(m, aR, 20)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if fg == 0 {
		g = 14
		F = R
		goto b
	}
	i = fg
	goto c
dI:
	dj = 1
	fm = fj - dj
	if fm != 0 {
		dh = dh + dj
		di = di + dj
		fj = fm
		goto dH
	}
	dk = dg
	goto aV
aT:
	m.StepsLeft = b - 1
	Fn2589(m, c)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	g = 19
	F = R
	goto b
do:
	fp = d + 8
	u = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	ak = fq & 255
	if 0 <= fq {
		goto dJ
	}
	if ak&224 == 192 {
		goto dK
	}
	if ak&240 == 224 {
		goto dL
	}
	if ak&248 == 240 {
		goto dM
	}
	bT = u + 1
ae:
	bl = bT
	k = 2097151
F:
	*(*int32)(unsafe.Add(a, uint32(fp))) = bl
	if uint32(k-160) <= 2096991 {
		goto dN
	}
	fu = 255
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(k&fu)+uint32(_consts[124]))))
	fv = base.B2i32(kr != fu)
dO:
	fw = fv
dP:
	ks = base.B2i32(k != 37)
	if ks&base.B2i32(fw == 0) != 0 {
		goto af
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != 37 {
		aS = bm
		goto ac
	}
	if e-bm < 2 {
		goto af
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt)+uint32(_consts[123]))))
	if ku == 255 {
		goto af
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[123]))))
	if kw != 255 {
		aS = bm
		goto ac
	}
af:
	m.StepsLeft = b - 1
	fx = Fn2596(m, aS, 19)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if fx != 0 {
		i = fx
		goto c
	}
	ky = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = ky
	goto ac
dJ:
	kk = base.B2i32(e-u <= 0)
	if e-u <= 0 {
		goto dQ
	}
	fr = u + 1
dR:
	if e-u <= 0 {
		goto dS
	}
	fs = ak
dT:
	bl = fr
	k = fs
	goto F
dQ:
	fr = e
	goto dR
dS:
	fs = 2097151
	goto dT
dK:
	if e-u < 2 {
		bT = e
		goto ae
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bl = u + 2
	k = ak<<6&1984 | kl&127
	goto F
dL:
	if e-u < 3 {
		bT = e
		goto ae
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ft = 127
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bl = u + 3
	k = km&ft | (ak<<12&61440 | kn&ft<<6)
	goto F
dM:
	if e-u < 4 {
		bT = e
		goto ae
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	dl = 127
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	bl = u + 4
	k = ko&dl | (ak<<18&1835008 | kp&dl<<12 | kq&dl<<6)
	goto F
dN:
	A = 2
	if base.B2i32(k&2095104 == 55296)|base.B2i32(1114111 < uint32(k))|(base.B2i32(uint32(k-64976) < 32)|base.B2i32(uint32(k-65534) < uint32(A)))|(base.B2i32(uint32(k-131070) < uint32(A))|base.B2i32(uint32(k-196606) < uint32(A))|(base.B2i32(uint32(k-262142) < uint32(A))|base.B2i32(uint32(k-327678) < uint32(A))))|(base.B2i32(uint32(k-393214) < uint32(A))|base.B2i32(uint32(k-458750) < uint32(A))|(base.B2i32(uint32(k-524286) < uint32(A))|base.B2i32(uint32(k-589822) < uint32(A)))|(base.B2i32(uint32(k-655358) < uint32(A))|base.B2i32(uint32(k-720894) < uint32(A))|(base.B2i32(uint32(k-786430) < uint32(A))|base.B2i32(uint32(k-851966) < uint32(A)))))|(base.B2i32(uint32(k-917502) < uint32(A))|base.B2i32(uint32(k-983038) < uint32(A))|(base.B2i32(uint32(k-1048574) < uint32(A))|base.B2i32(uint32(k-1114110) < uint32(A)))) != 0 {
		fv = 0
		goto dO
	}
	fw = 1
	goto dP
dc:
	al = bQ
	dm = 27
	goto aN
dd:
	kD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if kD&-2 != 4 {
		al = bQ
		dm = bR
		goto aN
	}
	goto de
dU:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kU == 1 {
		goto dV
	}
	bV = 8
dW:
	kV = m.G0
	j = kV - 176
	m.G0 = j
	fH = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 16
	fI = 0
	if base.B2i32(int32(1)<<(uint(fH)%32)&1308622855 == fI)|base.B2i32(30 < uint32(fH)) == fI {
		goto dX
	}
	et = 0
	*(*int64)(unsafe.Add(a, uint32(j)+164)) = et
	*(*int64)(unsafe.Add(a, uint32(j)+156)) = et
	*(*int64)(unsafe.Add(a, uint32(j)+148)) = et
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = al
	kY = *(*int32)(unsafe.Add(a, uint32(j)+172))
	bW = aT
	fJ = kY
	bX = r - aT
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bW) < uint32(r) {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = fJ
	m.StepsLeft = b - 1
	fM = Fn2597(m, G, Z, bX+1)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if fM != 0 {
		T = fM
		goto f
	}
	fN = j + 144
	k2 = 37
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(k2)
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = aT
	fO = aT
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fO) < uint32(r) {
		goto d1
	}
	fX = 0
	lo = *(*int32)(unsafe.Add(a, uint32(al)))
	if lo != 8 {
		T = fX
		goto f
	}
	dv = j + 8
	fY = 0
	fZ = j + 144
	lp = *(*int32)(unsafe.Add(a, uint32(fZ)+24))
	if lp == fY {
		dx = fY
		goto aX
	}
	f0 = 3
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if uint32(fN) < uint32(dw+f0) {
		goto d2
	}
	lq = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	*(*uint8)(unsafe.Add(a, uint32(dw)+2)) = uint8(lq)
	lr = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(lr)
	ls = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = ls + 3
	*(*int32)(unsafe.Add(a, uint32(fZ)+24)) = 0
	dx = f0
aX:
	if dx&255 == 0 {
		T = fX
		goto f
	}
d3:
	aU = j + 16
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(aU) < uint32(lt) {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 16
aY:
	lD = *(*int32)(unsafe.Add(a, uint32(j)+172))
	fO = lD
	goto d0
aO:
	goto dU
df:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if kE == 35 {
		goto aO
	}
	goto dg
dh:
	kF = base.B2i32(e-v <= 0)
	if e-v <= 0 {
		goto d6
	}
	fA = v + 1
d7:
	if e-v <= 0 {
		goto d8
	}
	fB = am
d9:
	bn = fA
	l = fB
	goto E
d6:
	fA = e
	goto d7
d8:
	fB = 2097151
	goto d9
di:
	if e-v < 2 {
		bU = e
		goto aa
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bn = v + 2
	l = am<<6&1984 | kG&127
	goto E
dj:
	if e-v < 3 {
		bU = e
		goto aa
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	fC = 127
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bn = v + 3
	l = kH&fC | (am<<12&61440 | kI&fC<<6)
	goto E
dk:
	if e-v < 4 {
		bU = e
		goto aa
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	dn = 127
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bn = v + 4
	l = kJ&dn | (am<<18&1835008 | kK&dn<<12 | kL&dn<<6)
	goto E
dl:
	B = 2
	if base.B2i32(l&2095104 == 55296)|base.B2i32(1114111 < uint32(l))|(base.B2i32(uint32(l-64976) < 32)|base.B2i32(uint32(l-65534) < uint32(B)))|(base.B2i32(uint32(l-131070) < uint32(B))|base.B2i32(uint32(l-196606) < uint32(B))|(base.B2i32(uint32(l-262142) < uint32(B))|base.B2i32(uint32(l-327678) < uint32(B))))|(base.B2i32(uint32(l-393214) < uint32(B))|base.B2i32(uint32(l-458750) < uint32(B))|(base.B2i32(uint32(l-524286) < uint32(B))|base.B2i32(uint32(l-589822) < uint32(B)))|(base.B2i32(uint32(l-655358) < uint32(B))|base.B2i32(uint32(l-720894) < uint32(B))|(base.B2i32(uint32(l-786430) < uint32(B))|base.B2i32(uint32(l-851966) < uint32(B)))))|(base.B2i32(uint32(l-917502) < uint32(B))|base.B2i32(uint32(l-983038) < uint32(B))|(base.B2i32(uint32(l-1048574) < uint32(B))|base.B2i32(uint32(l-1114110) < uint32(B)))) != 0 {
		fE = 0
		goto dm
	}
	fF = 1
	goto dn
dV:
	bV = 4
	goto dW
f:
	m.G0 = j + 176
	if T != 0 {
		i = T
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(f3) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f3 + 1
	g = 21
	bQ = al
	bR = dm
	goto b
dX:
	m.StepsLeft = b - 1
	kW = Fn2599(m, aT, r, G, Z, 10332832, bV, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	T = kW
	goto f
dZ:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+uint32(_consts[132]))))
	if bV&k0 != 0 {
		goto ea
	}
	fK = bX
eb:
	fL = bW + 1
	bW = fL
	fJ = fL
	bX = fK
	goto dY
ea:
	fK = bX + 2
	goto eb
d1:
	fP = j + 172
	w = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	an = fQ & 255
	if 0 <= fQ {
		goto ec
	}
	if an&224 == 192 {
		goto ed
	}
	if an&240 == 224 {
		goto ee
	}
	if an&248 == 240 {
		goto ef
	}
	bY = w + 1
ag:
	bp = bY
	ao = 2097151
G:
	*(*int32)(unsafe.Add(a, uint32(fP))) = bp
	if 1114111 < uint32(ao) {
		goto aY
	}
	la = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.StepsLeft = b - 1
	lb = m.T0[la].(func(*base.Module, int32, int32, int32, int32) int32)(m, j+144, j+8, fN, ao)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if 0 <= lb {
		goto d3
	}
	dp = 2
	bc = base.I64_extend_i32_u(ao)
	bq = j + 16
	br = 128
	if base.B2i32(bc == 0) == 0 {
		goto eg
	}
	ld = 48
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(ld)
	fW = 1
eh:
	m.StepsLeft = b - 1
	lh = Fn2572(m, G, Z, 8672129, 6)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh == 0 {
		T = dp
		goto f
	}
	m.StepsLeft = b - 1
	lj = Fn2572(m, G, Z, bq, fW)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj == 0 {
		T = dp
		goto f
	}
	ll = 16947
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(ll)
	m.StepsLeft = b - 1
	lm = Fn2572(m, G, Z, j+13, 3)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm != 0 {
		goto aY
	}
	T = dp
	goto f
ec:
	k3 = base.B2i32(r-w <= 0)
	if r-w <= 0 {
		goto ei
	}
	fR = w + 1
ej:
	if r-w <= 0 {
		goto ek
	}
	fS = an
el:
	bp = fR
	ao = fS
	goto G
ei:
	fR = r
	goto ej
ek:
	fS = 2097151
	goto el
ed:
	if r-w < 2 {
		bY = r
		goto ag
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bp = w + 2
	ao = an<<6&1984 | k4&127
	goto G
ee:
	if r-w < 3 {
		bY = r
		goto ag
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	fT = 127
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bp = w + 3
	ao = k5&fT | (an<<12&61440 | k6&fT<<6)
	goto G
ef:
	if r-w < 4 {
		bY = r
		goto ag
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	do = 127
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	bp = w + 4
	ao = k7&do | (an<<18&1835008 | k8&do<<12 | k9&do<<6)
	goto G
aZ:
	if bc < 0 {
		goto em
	}
en:
	lf = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+dr))) = uint8(lf)
	if uint32(br) < uint32(ap) {
		goto eo
	}
	ds = ap
ep:
	ew = jk
	dt = fU - ds
	du = bq + ds - 1
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == 0 {
		fW = dr
		goto eh
	}
	jl = 10
	jm = base.I64_div_u_s(ew, jl)
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ew-jm*jl))+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(lg)
	fV = 1
	ew = jm
	dt = dt + fV
	du = du - fV
	goto eq
er:
	ji = bc >> 63
	jj = bc ^ ji - ji
	if uint32(ap) <= uint32(br) {
		goto es
	}
	ev = jj
	dq = br
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == dq {
		goto eu
	}
	qX = base.I64_div_u_s(ev, int64(10))
	ev = qX
	dq = dq + 1
	goto et
eg:
	fU = base.I32_wrap_i64(int64(uint64(bc) >> 63))
	eu = bc
	ap = fU
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu == 0 {
		goto er
	}
	qW = base.I64_div_s(eu, int64(10))
	eu = qW
	ap = ap + 1
	goto ev
es:
	jk = jj
	dr = ap
	goto aZ
eu:
	jk = ev
	dr = br
	goto aZ
em:
	le = 45
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(le)
	goto en
eo:
	ds = br
	goto ep
d2:
	dx = 254
	goto aX
ah:
	aU = dy + 1
	goto d4
d5:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if base.B2i32(bZ != 32)|1 == 0 {
		goto ew
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[132]))))
	if bV&lw != 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	lB = Fn2573(m, G, Z, bZ)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if lB != 0 {
		dy = aU
		goto ah
	}
ey:
	T = 2
	goto f
ew:
	m.StepsLeft = b - 1
	lu = Fn2573(m, G, Z, 43)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu == 0 {
		goto ey
	}
	dy = aU + 1
	goto ah
ex:
	f1 = 2
	f2 = *(*int32)(unsafe.Add(a, uint32(bZ<<(uint(f1)%32))+uint32(_consts[134])))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(lx)
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(ly)
	m.StepsLeft = b - 1
	lz = Fn2572(m, G, Z, j+13, 3)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	if lz == 0 {
		T = f1
		goto f
	}
	dy = aU
	goto ah
c3:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f4
	f5 = d + 12
	lF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	f6 = Fn2599(m, b0, aa, f5, lF, 10332832, 1, f4)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	if f6 != 0 {
		i = f6
		goto c
	}
	m.StepsLeft = b - 1
	lH = Fn2600(m, c, f5)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	i = lH
	goto c
c4:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f7
	f8 = d + 12
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	f9 = Fn2599(m, b0, aa, f8, lJ, 10332832, 1, f7)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if f9 != 0 {
		i = f9
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ga) <= uint32(b0) {
		goto a0
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(ga-1))))
	if lL != 32 {
		goto a0
	}
	lM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = lM - 1
	lN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	lO = Fn2572(m, f8, lN, 8678906, 3)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO == 0 {
		goto h
	}
a0:
	m.StepsLeft = b - 1
	gb = Fn2600(m, c, d+12)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if gb != 0 {
		i = gb
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = lR + 1
	if dz == 35 {
		goto ez
	}
	gc = 20
eA:
	g = gc
	goto b
ez:
	gc = 21
	goto eA
c5:
	lS = base.B2i32(e-x <= 0)
	if e-x <= 0 {
		goto eB
	}
	gf = x + 1
eC:
	if e-x <= 0 {
		goto eD
	}
	gg = aq
eE:
	bs = gf
	n = gg
	goto D
eB:
	gf = e
	goto eC
eD:
	gg = 2097151
	goto eE
c6:
	if e-x < 2 {
		b1 = e
		goto X
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bs = x + 2
	n = aq<<6&1984 | lT&127
	goto D
c7:
	if e-x < 3 {
		b1 = e
		goto X
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	gh = 127
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bs = x + 3
	n = lU&gh | (aq<<12&61440 | lV&gh<<6)
	goto D
c8:
	if e-x < 4 {
		b1 = e
		goto X
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	dA = 127
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	bs = x + 4
	n = lW&dA | (aq<<18&1835008 | lX&dA<<12 | lY&dA<<6)
	goto D
c9:
	C = 2
	if base.B2i32(n&2095104 == 55296)|base.B2i32(1114111 < uint32(n))|(base.B2i32(uint32(n-64976) < 32)|base.B2i32(uint32(n-65534) < uint32(C)))|(base.B2i32(uint32(n-131070) < uint32(C))|base.B2i32(uint32(n-196606) < uint32(C))|(base.B2i32(uint32(n-262142) < uint32(C))|base.B2i32(uint32(n-327678) < uint32(C))))|(base.B2i32(uint32(n-393214) < uint32(C))|base.B2i32(uint32(n-458750) < uint32(C))|(base.B2i32(uint32(n-524286) < uint32(C))|base.B2i32(uint32(n-589822) < uint32(C)))|(base.B2i32(uint32(n-655358) < uint32(C))|base.B2i32(uint32(n-720894) < uint32(C))|(base.B2i32(uint32(n-786430) < uint32(C))|base.B2i32(uint32(n-851966) < uint32(C)))))|(base.B2i32(uint32(n-917502) < uint32(C))|base.B2i32(uint32(n-983038) < uint32(C))|(base.B2i32(uint32(n-1048574) < uint32(C))|base.B2i32(uint32(n-1114110) < uint32(C)))) != 0 {
		gj = 0
		goto da
	}
	gk = 1
	goto db
a1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	if az == 0 {
		goto h
	}
	if uint32(e) <= uint32(az) {
		goto d
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if hz != 35 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az + 1
	g = 21
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	dG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(dH) < uint32(dG) {
		goto eG
	}
eH:
	gE = 0
	dI = base.B2i32(l4 == gE)
	mI = m.G0
	f = mI - 1040
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+1024)) = dG
	dJ = f + 1024
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b9 == gE {
		goto eI
	}
	if uint32(dJ) < uint32(f+b9+2) {
		goto eJ
	}
	ca = f
	dL = b9
	gG = dJ
eK:
	if dL != 0 {
		goto eL
	}
eM:
	mM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	gH = ca
	gI = gG
	dM = ca + mM
eN:
	mN = 47
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(mN)
	gJ = dM + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = gJ
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = gJ
	mO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+1036)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	h = gH
	I = mP
	q = gI
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(I) {
		goto a3
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cb = base.I32_extend8_s(ab)
	if cb < 0 {
		goto eO
	}
	if ab != 92 {
		goto eP
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nb == 1 {
		goto a4
	}
	m.StepsLeft = b - 1
	nc = Fn2596(m, I, 22)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if nc != 0 {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	ne = 47
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(ne)
	ci = gW + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = ci
	gX = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	if uint32(ci) < uint32(q) {
		hi = h
		bx = ci
		cu = gX
		hj = q
		goto a5
	}
	cj = ci - h
	dR = cj << 1
	if h == f {
		goto eQ
	}
	m.StepsLeft = b - 1
	gY = Fn2323(m, h, dR)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	if gY != 0 {
		aZ = gY
		goto ai
	}
	m.StepsLeft = b - 1
	nh = Fn2325(m, h)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
e:
	cx = 0
aj:
	m.G0 = f + 1040
	az = cx
	goto a1
eR:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	mE = Fn2601(m, c, gD, D-gD)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if mE != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U + 1
	az = D
	goto a1
aM:
	goto eR
j:
	mD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gC = mD + 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = gC
	U = at
	D = gC
	goto cW
eS:
	if base.B2i32(l4 == 0)&(base.B2i32(ar == 63)|base.B2i32(ar == 35)) != 0 {
		goto aM
	}
	if ar != 46 {
		goto eT
	}
	mo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == mo {
		goto a6
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if gu == 47 {
		goto a6
	}
	if gu != 92 {
		at = U
		goto j
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mp == 1 {
		at = U
		goto j
	}
a6:
	goto V
cX:
	if ar != 47 {
		goto eS
	}
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D + gm
	at = U + gm
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D + 2
	at = U
	goto j
eT:
	if ar != 92 {
		goto t
	}
	mj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mj == 1 {
		goto t
	}
	m.StepsLeft = b - 1
	mk = Fn2596(m, D, 22)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	if mk != 0 {
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	mm = Fn2601(m, c, gr, D-gr)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	if mm != 0 {
		goto h
	}
	gs = 1
	gt = D + gs
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gt
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gt
	at = U + gs
	goto j
l:
	if as != 0 {
		goto h
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	at = mC
	goto j
eU:
	if uint32(0-b4) < 4294967294 {
		as = bu
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(gv)))
	if uint32(dC) < uint32(dB) {
		goto eV
	}
eW:
	if b4 == 1 {
		goto eX
	}
eY:
	if uint32(e) <= uint32(H) {
		goto eZ
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dF != 35 {
		goto e0
	}
e1:
	*(*int32)(unsafe.Add(a, uint32(b3))) = H - 1
	b8 = H
a7:
	*(*int32)(unsafe.Add(a, uint32(gv))) = b8
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b8
	as = 0
	goto l
C:
	goto eU
cZ:
	if aV != 47 {
		goto c0
	}
	goto C
c1:
	if base.B2i32(aV != 37)|base.B2i32(uint32(e) < uint32(H+3)) != 0 {
		as = bu
		goto l
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if mr != 50 {
		as = bu
		goto l
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if ms|32 != 101 {
		as = bu
		goto l
	}
	gw = H + 2
	goto c2
eV:
	m.StepsLeft = b - 1
	gy = Fn2601(m, c, dC, dC^-1+dB)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if gy != 0 {
		as = gy
		goto l
	}
	goto eW
eX:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if base.B2i32(mu != 7)|base.B2i32(dD != 1) == 0 {
		goto e2
	}
	if dD == 0 {
		goto ak
	}
	dE = dD
a8:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b5 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dE - 1
	my = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b6 = b5 + my
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b6) <= uint32(b5) {
		gA = b6
		goto e4
	}
	b7 = b6 - 1
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if mz != 47 {
		b6 = b7
		goto e3
	}
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(mA)
	gA = b7
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gA - b5
ak:
	goto eY
a9:
	dE = 1
	goto a8
e2:
	mv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(mv) < 3 {
		goto a9
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+1)))
	if 25 < uint32((mw&223-65)&255) {
		goto a9
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+2)))
	if mx != 58 {
		dE = 1
		goto a8
	}
	goto ak
eZ:
	*(*int32)(unsafe.Add(a, uint32(b3))) = e - 1
	b8 = e
	goto a7
ba:
	*(*int32)(unsafe.Add(a, uint32(b3))) = H
	b8 = H + 1
	goto a7
e5:
	m.StepsLeft = b - 1
	gB = Fn2596(m, H, 22)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if gB != 0 {
		as = gB
		goto l
	}
	goto ba
e0:
	if dF == 92 {
		goto e5
	}
	if dF != 63 {
		goto ba
	}
	goto e1
eG:
	m.StepsLeft = b - 1
	mG = Fn2601(m, c, dH, dH^-1+dG)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if mG != 0 {
		goto h
	}
	goto eH
eI:
	gH = f
	gI = dJ
	dM = f
	goto eN
eJ:
	gF = b9 + 1024
	m.StepsLeft = b - 1
	dK = Fn2322(m, gF)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	if dK == 0 {
		goto e
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ca = dK
	dL = mK
	gG = dK + gF
	goto eK
eL:
	mL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, ca, mL, dL)
	goto eM
bb:
	cw = I
	a2 = ht
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	if uint32(cw) < uint32(hv) {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = a2
	h = hs
	I = hv
	q = hu
	goto a2
al:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = a1 + (m1 - h)
	hr = a1 + cd
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = hr
	hs = a1
	ht = hr
	hu = a1 + dP
	goto bb
m:
	*(*int32)(unsafe.Add(a, uint32(f)+1024)) = ad
	h = ax
	I = ad
	q = ay
	goto a2
g:
	om = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	ax = W
	ad = om + 1
	ay = X
	goto m
bc:
	hq = *(*int32)(unsafe.Add(a, uint32(f)+1036))
	if hq != 0 {
		goto u
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oi != 7 {
		goto u
	}
	switch by - cv - 2 {
	case 0:
		goto bd
	case 1:
		goto e8
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = by
	*(*int32)(unsafe.Add(a, uint32(f)+1036)) = hq + 1
	W = ho
	X = hp
	goto g
am:
	hm = a0 + (gU - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = hm
	hn = cg + a0
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = hn
	ho = a0
	by = hn
	cv = hm
	hp = a0 + dQ
	goto bc
be:
	hl = 0
	if d2 == f {
		cx = hl
		goto aj
	}
	m.StepsLeft = b - 1
	og = Fn2325(m, d2)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	cx = hl
	goto aj
k:
	d2 = h
	goto be
a5:
	hk = *(*int32)(unsafe.Add(a, uint32(f)+1036))
	if hk != 0 {
		goto v
	}
	oc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oc != 7 {
		goto v
	}
	switch bx - cu - 2 {
	case 0:
		goto bf
	case 1:
		goto e9
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = bx
	*(*int32)(unsafe.Add(a, uint32(f)+1036)) = hk + 1
	W = hi
	X = hj
	goto g
ai:
	hg = aZ + (gX - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = hg
	hh = cj + aZ
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = hh
	hi = aZ
	bx = hh
	cu = hg
	hj = aZ + dR
	goto a5
bg:
	n4 = 37
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(n4)
	hf = ab << 2
	n5 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[134])))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
	*(*uint8)(unsafe.Add(a, uint32(bw)+1)) = uint8(n6)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = bw + 3
	n7 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[134])))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bw)+2)) = uint8(n8)
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	m.StepsLeft = b - 1
	oa = Fn2596(m, n9, 19)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if oa == 0 {
		W = hc
		X = he
		goto g
	}
	d2 = hd
	goto be
an:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = aw + (nk - h)
	hc = aw
	hd = aw
	bw = aw + cl
	he = aw + dT
	goto bg
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = aY + (nu - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = aY + cn
	W = aY
	X = aY + dW
	goto g
bh:
	ax = h
	ad = hb + 1
	ay = q
	goto m
H:
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	nY = 37
	*(*uint8)(unsafe.Add(a, uint32(g9))) = uint8(nY)
	d0 = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = d0
	if uint32(d0) < uint32(q) {
		W = h
		X = q
		goto g
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cs = d0 - h
	d1 = cs << 1
	if h == f {
		goto fa
	}
	m.StepsLeft = b - 1
	ha = Fn2323(m, h, d1)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	if ha != 0 {
		aX = ha
		goto ap
	}
	m.StepsLeft = b - 1
	n2 = Fn2325(m, h)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = aW + (nK - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = aW + cp
	W = aW
	X = aW + dY
	goto g
a3:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+1036))
	if g8 != 0 {
		goto w
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nP != 7 {
		goto w
	}
	switch cr - dZ - 2 {
	case 0:
		goto bi
	case 1:
		goto fb
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g8 + 1
	m.StepsLeft = b - 1
	nT = Fn2607(m, c, h, cr-h)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	if nT != 0 {
		goto k
	}
	if h != f {
		goto fc
	}
fd:
	nX = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	cx = nX
	goto aj
eO:
	gK = f + 1024
	y = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	au = gL & 255
	if 0 <= gL {
		goto fe
	}
	if au&224 == 192 {
		goto ff
	}
	if au&240 == 224 {
		goto fg
	}
	if au&248 == 240 {
		goto fh
	}
	cc = y + 1
ar:
	bv = cc
	o = 2097151
I:
	*(*int32)(unsafe.Add(a, uint32(gK))) = bv
	if uint32(o-160) <= 2096991 {
		goto fi
	}
	gP = 255
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(o&gP)+uint32(_consts[124]))))
	gQ = base.B2i32(mX != gP)
fj:
	gR = gQ
fk:
	if gR == 0 {
		goto fl
	}
fm:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	m0 = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	if uint32(dO+(m0-I)*3+1) < uint32(q) {
		goto fn
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cd = dO - h
	dP = cd << 1
	if h == f {
		goto fo
	}
	m.StepsLeft = b - 1
	gS = Fn2323(m, h, dP)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if gS != 0 {
		a1 = gS
		goto al
	}
	m.StepsLeft = b - 1
	m4 = Fn2325(m, h)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto e
fe:
	mQ = base.B2i32(e-y <= 0)
	if e-y <= 0 {
		goto fp
	}
	gM = y + 1
fq:
	if e-y <= 0 {
		goto fr
	}
	gN = au
fs:
	bv = gM
	o = gN
	goto I
fp:
	gM = e
	goto fq
fr:
	gN = 2097151
	goto fs
ff:
	if e-y < 2 {
		cc = e
		goto ar
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bv = y + 2
	o = au<<6&1984 | mR&127
	goto I
fg:
	if e-y < 3 {
		cc = e
		goto ar
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	gO = 127
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bv = y + 3
	o = mS&gO | (au<<12&61440 | mT&gO<<6)
	goto I
fh:
	if e-y < 4 {
		cc = e
		goto ar
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	dN = 127
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	bv = y + 4
	o = mU&dN | (au<<18&1835008 | mV&dN<<12 | mW&dN<<6)
	goto I
fi:
	E = 2
	if base.B2i32(o&2095104 == 55296)|base.B2i32(1114111 < uint32(o))|(base.B2i32(uint32(o-64976) < 32)|base.B2i32(uint32(o-65534) < uint32(E)))|(base.B2i32(uint32(o-131070) < uint32(E))|base.B2i32(uint32(o-196606) < uint32(E))|(base.B2i32(uint32(o-262142) < uint32(E))|base.B2i32(uint32(o-327678) < uint32(E))))|(base.B2i32(uint32(o-393214) < uint32(E))|base.B2i32(uint32(o-458750) < uint32(E))|(base.B2i32(uint32(o-524286) < uint32(E))|base.B2i32(uint32(o-589822) < uint32(E)))|(base.B2i32(uint32(o-655358) < uint32(E))|base.B2i32(uint32(o-720894) < uint32(E))|(base.B2i32(uint32(o-786430) < uint32(E))|base.B2i32(uint32(o-851966) < uint32(E)))))|(base.B2i32(uint32(o-917502) < uint32(E))|base.B2i32(uint32(o-983038) < uint32(E))|(base.B2i32(uint32(o-1048574) < uint32(E))|base.B2i32(uint32(o-1114110) < uint32(E)))) != 0 {
		gQ = 0
		goto fj
	}
	gR = 1
	goto fk
fl:
	m.StepsLeft = b - 1
	mY = Fn2596(m, I, 19)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY != 0 {
		goto k
	}
	goto fm
fn:
	hs = h
	ht = dO
	hu = q
	goto bb
fo:
	m.StepsLeft = b - 1
	ce = Fn2322(m, dP)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if ce == 0 {
		goto e
	}
	if cd == 0 {
		a1 = ce
		goto al
	}
	base.MemoryCopy(m, ce, h, cd)
	a1 = ce
	goto al
a4:
	if dI&(base.B2i32(cb == 63)|base.B2i32(cb == 35)) != 0 {
		goto a3
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[132]))))
	if nj&16 != 0 {
		goto ft
	}
	if ab != 37 {
		goto fu
	}
	if e-I < 3 {
		goto bj
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+uint32(_consts[123]))))
	if nz == 255 {
		goto bj
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+uint32(_consts[123]))))
	if nA != 255 {
		goto fv
	}
bj:
	m.StepsLeft = b - 1
	nB = Fn2596(m, I, 19)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if nB != 0 {
		goto k
	}
	goto H
eP:
	if ab != 47 {
		goto a4
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	m6 = 47
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(m6)
	cf = gT + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = cf
	gU = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	if uint32(cf) < uint32(q) {
		ho = h
		by = cf
		cv = gU
		hp = q
		goto bc
	}
	cg = cf - h
	dQ = cg << 1
	if h == f {
		goto fw
	}
	m.StepsLeft = b - 1
	gV = Fn2323(m, h, dQ)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if gV != 0 {
		a0 = gV
		goto am
	}
	m.StepsLeft = b - 1
	m9 = Fn2325(m, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto e
fw:
	m.StepsLeft = b - 1
	ch = Fn2322(m, dQ)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if ch == 0 {
		goto e
	}
	if cg == 0 {
		a0 = ch
		goto am
	}
	base.MemoryCopy(m, ch, h, cg)
	a0 = ch
	goto am
eQ:
	m.StepsLeft = b - 1
	ck = Fn2322(m, dR)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if ck == 0 {
		goto e
	}
	if cj == 0 {
		aZ = ck
		goto ai
	}
	base.MemoryCopy(m, ck, h, cj)
	aZ = ck
	goto ai
ft:
	dS = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	if uint32(dS+4) < uint32(q) {
		goto fx
	}
	nk = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cl = dS - h
	dT = cl << 1
	if h == f {
		goto fy
	}
	m.StepsLeft = b - 1
	gZ = Fn2323(m, h, dT)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if gZ != 0 {
		aw = gZ
		goto an
	}
	m.StepsLeft = b - 1
	nn = Fn2325(m, h)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	goto e
fx:
	hc = h
	hd = h
	bw = dS
	he = q
	goto bg
fy:
	m.StepsLeft = b - 1
	cm = Fn2322(m, dT)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if cm == 0 {
		goto e
	}
	if cl == 0 {
		aw = cm
		goto an
	}
	base.MemoryCopy(m, cm, h, cl)
	aw = cm
	goto an
fz:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[124]))))
	if nH == 255 {
		goto fA
	}
fB:
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(cb)
	dX = g6 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = dX
	if uint32(dX) < uint32(q) {
		W = h
		X = q
		goto g
	}
	nK = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cp = dX - h
	dY = cp << 1
	if h == f {
		goto fC
	}
	m.StepsLeft = b - 1
	g7 = Fn2323(m, h, dY)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if g7 != 0 {
		aW = g7
		goto aq
	}
	m.StepsLeft = b - 1
	nN = Fn2325(m, h)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	goto e
fu:
	if ab != 46 {
		goto fz
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	np = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	if g0 == np {
		goto fD
	}
	dU = g0
fE:
	nt = 46
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(nt)
	dV = dU + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = dV
	if uint32(dV) < uint32(q) {
		W = h
		X = q
		goto g
	}
	nu = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cn = dV - h
	dW = cn << 1
	if h != f {
		goto fF
	}
	m.StepsLeft = b - 1
	co = Fn2322(m, dW)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if co == 0 {
		goto e
	}
	if cn == 0 {
		aY = co
		goto ao
	}
	base.MemoryCopy(m, co, h, cn)
	aY = co
	goto ao
fF:
	m.StepsLeft = b - 1
	g2 = Fn2323(m, h, dW)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	if g2 != 0 {
		aY = g2
		goto ao
	}
	m.StepsLeft = b - 1
	nx = Fn2325(m, h)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto e
fG:
	if uint32(e) <= uint32(av) {
		ax = h
		ad = av
		ay = q
		goto m
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if base.B2i32(g1 == 35)|base.B2i32(g1 == 63) != 0 {
		ax = h
		ad = av
		ay = q
		goto m
	}
	hb = av
	goto bh
fD:
	m.StepsLeft = b - 1
	av = Fn2612(m, c, I, e, h, f+1028, f+1032, f+1036, dI)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if av == 0 {
		goto k
	}
	nr = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	if av != nr {
		goto fG
	}
	ns = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	dU = ns
	goto fE
fv:
	if base.B2i32(g3 != 50)|base.B2i32(g4|32 != 101) != 0 {
		goto H
	}
	nD = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	nE = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	if nD != nE {
		goto H
	}
	m.StepsLeft = b - 1
	ac = Fn2612(m, c, I, e, h, f+1028, f+1032, f+1036, dI)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if ac == 0 {
		goto k
	}
	nG = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	if ac == nG {
		goto H
	}
	if uint32(e) <= uint32(ac) {
		ax = h
		ad = ac
		ay = q
		goto m
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if g5 == 35 {
		ax = h
		ad = ac
		ay = q
		goto m
	}
	if g5 != 63 {
		hb = ac
		goto bh
	}
	ax = h
	ad = ac
	ay = q
	goto m
fA:
	m.StepsLeft = b - 1
	nI = Fn2596(m, I, 19)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if nI != 0 {
		goto k
	}
	goto fB
fC:
	m.StepsLeft = b - 1
	cq = Fn2322(m, dY)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if cq == 0 {
		goto e
	}
	if cp == 0 {
		aW = cq
		goto aq
	}
	base.MemoryCopy(m, cq, h, cp)
	aW = cq
	goto aq
bi:
	m.StepsLeft = b - 1
	nR = Fn2602(m, dZ, cr)
	a = m.M
	b = m.StepsLeft
	if nR == 0 {
		goto w
	}
	nS = 58
	*(*uint8)(unsafe.Add(a, uint32(dZ)+1)) = uint8(nS)
	goto w
fb:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(cr-1))))
	if nQ != 47 {
		goto w
	}
	goto bi
fc:
	m.StepsLeft = b - 1
	nV = Fn2325(m, h)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	goto fd
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = aX + (nZ - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = aX + cs
	W = aX
	X = aX + d1
	goto g
fa:
	m.StepsLeft = b - 1
	ct = Fn2322(m, d1)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if ct == 0 {
		goto e
	}
	if cs == 0 {
		aX = ct
		goto ap
	}
	base.MemoryCopy(m, ct, h, cs)
	aX = ct
	goto ap
bf:
	m.StepsLeft = b - 1
	oe = Fn2602(m, cu, bx)
	a = m.M
	b = m.StepsLeft
	if oe == 0 {
		goto v
	}
	of = 58
	*(*uint8)(unsafe.Add(a, uint32(cu)+1)) = uint8(of)
	goto v
e9:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(bx-1))))
	if od != 47 {
		goto v
	}
	goto bf
bd:
	m.StepsLeft = b - 1
	ok = Fn2602(m, cv, by)
	a = m.M
	b = m.StepsLeft
	if ok == 0 {
		goto u
	}
	ol = 58
	*(*uint8)(unsafe.Add(a, uint32(cv)+1)) = uint8(ol)
	goto u
e8:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(by-1))))
	if oj != 47 {
		goto u
	}
	goto bd
e7:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	oo = 37
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(oo)
	hw = 1
	hx = 2
	hy = on << (uint(hx) % 32)
	op = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[134])))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	*(*uint8)(unsafe.Add(a, uint32(a2+hw))) = uint8(oq)
	or = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[134])))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or)+1)))
	*(*uint8)(unsafe.Add(a, uint32(a2+hx))) = uint8(os)
	cw = cw + hw
	a2 = a2 + 3
	goto e6
eF:
	if hz != 63 {
		g = 18
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az + 1
	g = 20
	goto b
cS:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	a3 = ot
	goto cT
cU:
	d3 = 18
	if a3 == 47 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 1
		g = d3
		goto b
	}
	if a3 != 92 {
		g = d3
		goto b
	}
	m.StepsLeft = b - 1
	hC = Fn2596(m, aA, 22)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if hC != 0 {
		i = hC
		goto c
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ow + 1
	g = d3
	goto b
aL:
	if hB == 0 {
		goto fH
	}
	if l4 == 0 {
		goto d
	}
	ox = *(*int32)(unsafe.Add(a, uint32(L)))
	if ox != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	hE = Fn2601(m, c, 8762000, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	if hE != 0 {
		i = hE
		goto c
	}
	oz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = oz + 1
	if bN == 0 {
		goto fI
	}
fJ:
	bb = 0
	goto q
cV:
	if a3 != 63 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 1
	g = 20
	goto b
fH:
	hD = 18
	if a3 != 47 {
		g = hD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 1
	g = hD
	goto b
fI:
	*(*int32)(unsafe.Add(a, _consts[120])) = bM
	goto fJ
fK:
	if l4|base.B2i32(s-Y != 2) != 0 {
		goto bk
	}
	hL = 0
	if uint32(s-Y) < 2 {
		d5 = hL
		goto bl
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 25 < uint32((oE&223-65)&255) {
		d5 = hL
		goto bl
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	d5 = base.B2i32(hM == 58) | base.B2i32(hM == 124)
bl:
	if d5 == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	hN = Fn2596(m, Y, 28)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	if hN != 0 {
		i = hN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	g = 18
	goto b
B:
	goto fK
aK:
	if uint32(e) < uint32(s+4) {
		cy = P
		cz = s
		goto as
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if oB|32 != 110 {
		cy = P
		cz = s
		goto as
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if oC != 45 {
		cy = P
		cz = s
		goto as
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	oD = base.B2i32(d4 == 45)
	if d4 == 45 {
		goto fL
	}
	hI = P
fM:
	if d4 == 45 {
		goto fN
	}
	hJ = s
fO:
	cy = hI
	cz = hJ
as:
	hK = cz + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hK
	P = cy
	s = hK
	goto T
cP:
	hH = s + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hH
	P = P | 2
	s = hH
	goto T
cQ:
	hG = P | 4
	goto cR
fL:
	hI = P | 4
	goto fM
fN:
	hJ = s + 3
	goto fO
bk:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if Y == s {
		goto fP
	}
	m.StepsLeft = b - 1
	hP = Fn2603(m, Y, s, L, hO, P)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	if hP != 0 {
		i = hP
		goto c
	}
	oI = *(*int32)(unsafe.Add(a, uint32(L)))
	hQ = 1
	if uint32(hQ) < uint32(oI-hQ) {
		goto p
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if oJ != 9 {
		goto p
	}
	oK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d6 = 8404746
	d7 = oK
	hR = 9
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if hS == hT {
		goto fR
	}
	hV = hS - hT
fS:
	if hV != 0 {
		goto p
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn2590(m, L, oL)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto p
fP:
	m.StepsLeft = b - 1
	Fn2590(m, L, hO)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	goto p
fR:
	d8 = 1
	hU = hR - d8
	if hU != 0 {
		d6 = d6 + d8
		d7 = d7 + d8
		hR = hU
		goto fQ
	}
	hV = 0
	goto fS
aI:
	ae = 18
	if l1 == 0 {
		g = ae
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if oP != 7 {
		g = ae
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	hZ = Fn2604(m, bP, L, oQ)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	if hZ != 0 {
		i = hZ
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d9 = 0
	h0 = e - cB
	if uint32(h0) < 2 {
		a5 = d9
		goto x
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if 25 < uint32((oS&223-65)&255) {
		a5 = d9
		goto x
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+1)))
	if base.B2i32(h1 != 124)&base.B2i32(h1 != 58) != 0 {
		a5 = d9
		goto x
	}
	if h0 == 2 {
		a5 = 1
		goto x
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	h2 = oT - 35
	if 57 < uint32(h2&255) {
		a5 = 0
		goto x
	}
	a5 = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(h2)) % 64)))
x:
	if a5&1 != 0 {
		g = ae
		goto b
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if oU != 0 {
		g = ae
		goto b
	}
	oV = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if oV == 0 {
		g = ae
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	oX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ea = 0
	h3 = base.B2i32(oW != 47)
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = ea
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == oX {
		g = ae
		goto b
	}
	h4 = cC + a6
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if oY != 47 {
		goto fV
	}
	if h3 == 0 {
		goto fW
	}
	eb = ea + cC
	h6 = 0
	if uint32(h4-eb) < 2 {
		ec = h6
		goto bm
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if 25 < uint32((oZ&223-65)&255) {
		ec = h6
		goto bm
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+1)))
	ec = base.B2i32(o0 == 58)
bm:
	if ec == 0 {
		g = ae
		goto b
	}
	m.StepsLeft = b - 1
	h7 = Fn2607(m, c, cC, a6)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if h7 != 0 {
		i = h7
		goto c
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o2 + 1
	g = ae
	goto b
cN:
	if hW != 92 {
		goto aI
	}
	m.StepsLeft = b - 1
	hX = Fn2596(m, cA, 22)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if hX != 0 {
		i = hX
		goto c
	}
	oO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hY = oO
	goto cO
fV:
	a6 = a6 + 1
	goto fU
fW:
	h5 = 1
	ea = a6 + h5
	h3 = h5
	goto fT
aH:
	a7 = 10333360
	cE = 18
	if l1 == 0 {
		g = cE
		F = a7
		goto b
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o9 != 7 {
		g = cE
		F = a7
		goto b
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	ib = Fn2604(m, bP, L, pa)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	if ib != 0 {
		i = ib
		goto c
	}
	m.StepsLeft = b - 1
	ic = Fn2609(m, l1, c)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	if ic != 0 {
		i = ic
		goto c
	}
	pd = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	id = Fn2608(m, db, G, pd)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if id != 0 {
		i = id
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ee != 35 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ef + 1
	ph = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn2570(m, da, ph)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	g = 21
	F = a7
	goto b
cL:
	if ed != 92 {
		ee = ed
		goto aH
	}
	m.StepsLeft = b - 1
	h9 = Fn2596(m, cD, 22)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if h9 != 0 {
		i = h9
		goto c
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ia = o8
	goto cM
fY:
	if uint32(e) <= uint32(ef) {
		goto d
	}
	pj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn2570(m, G, pj)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eg = 0
	ie = e - bz
	if uint32(ie) < 2 {
		a8 = eg
		goto y
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if 25 < uint32((pl&223-65)&255) {
		a8 = eg
		goto y
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	if base.B2i32(ig != 124)&base.B2i32(ig != 58) != 0 {
		a8 = eg
		goto y
	}
	if ie == 2 {
		a8 = 1
		goto y
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+2)))
	ih = pm - 35
	if 57 < uint32(ih&255) {
		a8 = 0
		goto y
	}
	a8 = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(ih)) % 64)))
y:
	if a8&1 == 0 {
		goto fZ
	}
	m.StepsLeft = b - 1
	ik = Fn2596(m, bz, 27)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	if ik != 0 {
		i = ik
		goto c
	}
	m.StepsLeft = b - 1
	Fn2589(m, c)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	g = cE
	F = a7
	goto b
fX:
	if ee != 63 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ef + 1
	pf = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn2570(m, G, pf)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	g = 20
	F = a7
	goto b
fZ:
	pn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if base.B2i32(pn != 7)|base.B2i32(eh != 1) == 0 {
		goto f0
	}
	if eh == 0 {
		goto at
	}
	ei = eh
bn:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cF == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ei - 1
	pr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cG = cF + pr
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cG) <= uint32(cF) {
		ij = cG
		goto f2
	}
	cH = cG - 1
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if ps != 47 {
		cG = cH
		goto f1
	}
	pt = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(pt)
	ij = cH
f2:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ij - cF
at:
	g = cE
	F = a7
	goto b
bo:
	ei = 1
	goto bn
f0:
	po = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(po) < 3 {
		goto bo
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+52))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+1)))
	if 25 < uint32((pp&223-65)&255) {
		goto bo
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+2)))
	if pq != 58 {
		ei = 1
		goto bn
	}
	goto at
f3:
	if base.B2i32(cJ == 35)|pw|(base.B2i32(cJ&239 == 47)|l4) == 0 {
		goto f4
	}
f5:
	if cI != 0 {
		goto f6
	}
	if l4 == 0 {
		g = 17
		goto b
	}
	goto aA
aG:
	goto f3
cK:
	cJ = 0
	goto aG
f7:
	m.StepsLeft = b - 1
	iw = Fn2596(m, aB, 26)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if iw != 0 {
		i = iw
		goto c
	}
	goto i
f4:
	px = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(cJ == 92)&base.B2i32(px != 1) == 0 {
		goto f7
	}
	goto f5
f8:
	iq = 1
	ir = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ir != iq {
		goto f9
	}
	iu = a9
	iv = iq
ga:
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(iv)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(iu)
	goto p
f6:
	a9 = 0
	cK = il
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aB) <= uint32(cK) {
		goto f8
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+uint32(_consts[135]))))
	io = pz + a9*10
	if uint32(io) < 65536 {
		a9 = io
		cK = cK + 1
		goto gb
	}
	m.StepsLeft = b - 1
	ip = Fn2596(m, aB, 25)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if ip != 0 {
		i = ip
		goto c
	}
	goto i
f9:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ir<<4)+uint32(_consts[136]))))
	pB = base.B2i32(is != a9&65535)
	if is != a9&65535 {
		goto gc
	}
	it = 0
gd:
	iu = it
	iv = pB
	goto ga
gc:
	it = a9
	goto gd
cA:
	if cL == 7 {
		g = 16
		goto b
	}
	goto cB
J:
	pM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iD = Fn2603(m, aC, p, L, pM, J)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if iD != 0 {
		i = iD
		goto c
	}
	if l4 == 0 {
		g = 17
		fa = cM
		goto b
	}
	goto d
ge:
	if p != aC {
		goto J
	}
	if cL != 1 {
		goto Q
	}
	if l4 == 0 {
		goto J
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if pJ != 0 {
		goto d
	}
	pK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if pK != 0 {
		goto d
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if pL == 1 {
		goto d
	}
	goto J
R:
	goto ge
aE:
	if uint32(e) < uint32(p+4) {
		aE = J
		aF = p
		goto o
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if pG|32 != 110 {
		aE = J
		aF = p
		goto o
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if pH != 45 {
		aE = J
		aF = p
		goto o
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	pI = base.B2i32(ej == 45)
	if ej == 45 {
		goto gf
	}
	iA = J
gg:
	if ej == 45 {
		goto gh
	}
	iB = p
gi:
	aE = iA
	aF = iB
	goto o
cF:
	aE = J | 2
	aF = p
	goto o
cE:
	cN = J
	cO = p
	cP = 0
	goto S
cG:
	if cM&1 != 0 {
		cN = J
		cO = p
		cP = ix
		goto S
	}
	if p == aC {
		goto Q
	}
	if l4 == 12 {
		goto aA
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iz = Fn2603(m, aC, p, L, pD, J)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	if iz != 0 {
		i = iz
		goto c
	}
	pF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pF + 1
	e6 = 13
	e7 = F
	e8 = bQ
	e9 = bR
	goto bL
cD:
	if cL == 1 {
		aE = J
		aF = p
		goto o
	}
	if p != aC {
		goto J
	}
	goto Q
cH:
	iy = J | 4
	goto cI
gf:
	iA = J | 4
	goto gg
gh:
	iB = p + 3
	goto gi
gj:
	if ba != 0 {
		goto gk
	}
	iN = N
gl:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iN
	g = 11
	goto b
s:
	goto gj
cz:
	switch cQ - 58 {
	case 0:
		goto gm
	case 1, 2, 3, 4:
		aG = N
		aH = O
		aI = Q
		aJ = ba
		goto n
	case 5:
		goto s
	case 6:
		goto gn
	default:
	}
	if cQ == 35 {
		goto s
	}
	if cQ != 47 {
		aG = N
		aH = O
		aI = Q
		aJ = ba
		goto n
	}
	goto s
gm:
	if O != 0 {
		goto gp
	}
	iL = Q + 1
gq:
	aG = N
	aH = iL
	aI = Q
	aJ = ba
	goto n
gn:
	m.StepsLeft = b - 1
	iH = Fn2596(m, Q, 23)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if iH != 0 {
		i = iH
		goto c
	}
	ek = 1
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cR == N {
		aG = N
		aH = O
		aI = cR
		aJ = ek
		goto n
	}
	if O != 0 {
		goto gr
	}
	el = cR
gs:
	if uint32(N) < uint32(el) {
		goto gt
	}
	bA = cR
gu:
	if O == 0 {
		goto gv
	}
	if uint32(O) < uint32(bA) {
		goto gw
	}
	iJ = O
gx:
	aG = bA
	aH = iJ
	aI = bA
	aJ = ek
	goto n
gr:
	el = O - 1
	goto gs
gt:
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iI = Fn2599(m, N, el, c9, pQ, 10332832, 32, 0)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	if iI != 0 {
		i = iI
		goto c
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bA = pS
	goto gu
gw:
	pT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iK = Fn2599(m, O, bA, c8, pT, 10332832, 32, 0)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if iK != 0 {
		i = iK
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = em
	aH = em
	aI = em
	aJ = ek
	goto n
gv:
	iJ = 0
	goto gx
gp:
	iL = O
	goto gq
gy:
	m.StepsLeft = b - 1
	iO = Fn2596(m, Q, 24)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	if iO != 0 {
		i = iO
		goto c
	}
	goto i
gk:
	if base.B2i32(N == Q)|base.B2i32(Q-1 == N) != 0 {
		goto gy
	}
	iN = N + 1
	goto gl
P:
	m.StepsLeft = b - 1
	iS = Fn2596(m, bB, 20)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	if iS == 0 {
		g = 9
		goto b
	}
	i = iS
	goto c
O:
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iV = Fn2608(m, e3, c9, p5)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	if iV != 0 {
		i = iV
		goto c
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iW = Fn2608(m, e1, c8, p7)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	if iW != 0 {
		i = iW
		goto c
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iX = Fn2604(m, bP, L, p9)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	if iX != 0 {
		i = iX
		goto c
	}
	iY = 18
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if qb != 1 {
		g = iY
		goto b
	}
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	qd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(qd)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qc)
	g = iY
	goto b
cx:
	if eo != 47 {
		goto gz
	}
	iU = bC
gA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iU + 1
	g = 9
	goto b
gz:
	if eo != 92 {
		goto O
	}
	m.StepsLeft = b - 1
	iT = Fn2596(m, bC, 22)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	if iT != 0 {
		i = iT
		goto c
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iU = p4
	goto gA
N:
	qi = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	i3 = Fn2608(m, e3, c9, qi)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	if i3 != 0 {
		i = i3
		goto c
	}
	qk = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	i4 = Fn2608(m, e1, c8, qk)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if i4 != 0 {
		i = i4
		goto c
	}
	qm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	i5 = Fn2604(m, bP, L, qm)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	if i5 != 0 {
		i = i5
		goto c
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if qo == 1 {
		goto gB
	}
gC:
	m.StepsLeft = b - 1
	i6 = Fn2609(m, l1, c)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	if i6 != 0 {
		i = i6
		goto c
	}
	qs = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	i7 = Fn2608(m, db, G, qs)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	if i7 != 0 {
		i = i7
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == cT {
		goto d
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if i8 != 35 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cT + 1
	qw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn2570(m, da, qw)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	g = 21
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cS + 1
	g = 7
	goto b
gB:
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	qq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(qq)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qp)
	goto gC
gE:
	qy = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn2570(m, G, qy)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	qA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if base.B2i32(qA != 7)|base.B2i32(ep != 1) == 0 {
		goto gF
	}
	if ep == 0 {
		goto au
	}
	eq = ep
bp:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cU == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eq - 1
	qE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cV = cU + qE
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cV) <= uint32(cU) {
		ja = cV
		goto gH
	}
	cW = cV - 1
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if qF != 47 {
		cV = cW
		goto gG
	}
	qG = 0
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(qG)
	ja = cW
gH:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ja - cU
au:
	g = 18
	goto b
gD:
	if i8 != 63 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cT + 1
	qu = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn2570(m, G, qu)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	g = 20
	goto b
bq:
	eq = 1
	goto bp
gF:
	qB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(qB) < 3 {
		goto bq
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+1)))
	if 25 < uint32((qC&223-65)&255) {
		goto bq
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+2)))
	if qD != 58 {
		eq = 1
		goto bp
	}
	goto au
M:
	m.StepsLeft = b - 1
	jc = Fn2596(m, bD, 20)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	if jc == 0 {
		g = 6
		goto b
	}
	i = jc
	goto c
av:
	m.StepsLeft = b - 1
	jh = Fn2596(m, es, 21)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	if jh != 0 {
		i = jh
		goto c
	}
	goto i
cs:
	qL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	es = qL
	goto av
ct:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(bE) {
		es = bE
		goto av
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if qN != 35 {
		es = bE
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bE + 1
	qO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jd = Fn2611(m, l1, c, qO)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	if jd != 0 {
		i = jd
		goto c
	}
	m.StepsLeft = b - 1
	je = Fn2609(m, l1, c)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	if je != 0 {
		i = je
		goto c
	}
	qR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jf = Fn2608(m, db, G, qR)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	if jf != 0 {
		i = jf
		goto c
	}
	m.StepsLeft = b - 1
	Fn2592(m, c)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	g = 21
	goto b
cu:
	jg = 14
	goto cv
}
func Fn4963(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[137]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 160
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 160)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+156))
	i = q ^ (r ^ (d + 156))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn8239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	C := m.StepsLeft
	a := m.M
	var bf, dA, eZ, dB, cv, bg, l, f, d, b, bh, n, o, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, e0, dC, bE, D, p, j, h, bF, E, F, bG, bH, bI int32
	var bJ, bK, bL, dD, ac, cw, bM, dE, bN, q, g, e, c, bO, r, s int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, e1, dF, cb, G, t, k, i, cc, H, I int32
	var cd, ce, cf, cg, ch, ci, dG, cx int32
	var cy, dH, dI, dJ, dK, dL, dM, ad, e2, e3, u, e4, v, e5, ae, e6 int64
	var e7, w, e8, x, e9, J, dN, dO, fa, fb, fc, fd, fe, ff, fg, fh int64
	var af, fi, fj, fk, fl, ag, fm, fn, fo, fp, dP, fq, fr, fs, ft, fu int64
	var fv, fw, fx, ah, fy, fz, fA, fB, ai, fC, fD, fE, fF, dQ, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, aj, fO, fP, fQ, fR, ak, fS, fT, fU, fV int64
	var dR, dS, cz, dT, K, cj, dU, cA, dV, ck, dW, cB, cC, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, al, f4, f5, f6, f7, cD, am, f8, f9, ga, gb int64
	var L, cl, gc, gd, ge, gf, gg, gh, gi, gj, an, gk, gl, gm, gn, cE int64
	var ao, gp, gq, gr, gs, cF, gt, gu, gv, gw, gx, gy, gz, gA, ap, gB int64
	var gC, gD, gE, cG, aq, gF, gG, gH, gI, cH, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, ar, gR, gS, gT, gU, dX, cI, as, gV, gW, gX, gY, dY, cJ int64
	var dZ, d0, cK, d1, d2, cL, cM, gZ, g0, g1, g2, g3, g4, g5, g6, at int64
	var g7, g8, g9, ha, cN, au, hb, hc, hd, he, Y, cm, hf, hg, hh, hi int64
	var hj, hk, hl, hm, av, hn, ho, hp, hq, cO, aw, hr, hs, ht, hu, cP int64
	var hv, hw, hx, hy, hz, hA, hB, hC, ax, hD, hE, hF, hG, cQ, ay, hH int64
	var hI, hJ, hK, cR, hL, hM, hN, hO, hP, hQ, hR, hS, az, hT, hU, hV int64
	var hW, d3, aA, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cS int64
	var d4, d5, d6, cT, cU, d7, d8, d9, ea, eb, ec, ed, cV, ee, cn, ef int64
	var eg, cW, eh, ei, ej, cX, cY, aB, h9, ia, N, ib, O, ic, cZ, aC int64
	var id, ie, P, ig, Q, ih, Z, co, ii, ij, ik, il, im, in, io, ip int64
	var aD, iq, ir, is, it, c0, aE, iu, iv, iw, ix, c1, iy, iz, iA, iB int64
	var iC, iD, iE, iF, aF, iG, iH, iI, iJ, c2, aG, iK, iL, iM, iN, c3 int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, aH, iW, iX, iY, iZ, ek, aI, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, c4, el, em, en int64
	var eo, ep, eq, aJ, jd, je, y, jf, z, jg, aK, jh, ji, A, jj, B int64
	var jk, R, er, es, jl, jm, jn, jo, jp, jq, jr, js, aL, jt, ju, jv int64
	var jw, aM, jx, jy, jz, jA, et, jB, jC, jD, jE, jF, jG, jH, jI, aN int64
	var jJ, jK, jL, jM, aO, jN, jO, jP, jQ, eu, jR, jS, jT, jU, jV, jW int64
	var jX, jY, aP, jZ, j0, j1, j2, aQ, j3, j4, j5, j6, ev, ew, c5, ex int64
	var S, cp, ey, c6, ez, cq, eA, c7, c8, j7, j8, j9, ka, kb, kc, kd int64
	var ke, aR, kf, kg, kh, ki, c9, aS, kj, kk, kl, km, T, cr, kn, ko int64
	var kp, kq, kr, ks, kt, ku, aT, kv, kw, kx, ky, da, aU, kz, kA, kB int64
	var kC, db, kD, kE, kF, kG, kH, kI, kJ, kK, aV, kL, kM, kN, kO, dc int64
	var aW, kP, kQ, kR, kS, dd, kT, kU, kV, kW, kX, kY, kZ, k0, aX, k1 int64
	var k2, k3, k4, eB, de, aY, k5, k6, k7, k8, eC, df, eD, eE, dg, eF int64
	var eG, dh, di, k9, la, lb, lc, ld, le, lf, lg, aZ, lh, li, lj, lk int64
	var dj, a0, ll, lm, ln, lo, aa, cs, lp, lq, lr, ls, lt, lu, lv, lw int64
	var a1, lx, ly, lz, lA, dk, a2, lB, lC, lD, lE, dl, lF, lG, lH, lI int64
	var lJ, lK, lL, lM, a3, lN, lO, lP, lQ, dm, a4, lR, lS, lT, lU, dn int64
	var lV, lW, lX, lY, lZ, l3, l4, l5, a5, l6, l7, l8, l9, eH, a6, ma int64
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, do, eI, eJ, eK, dp int64
	var dq, eL, eM, eN, eO, eP, eQ, eR, dr, eS, ct, eT, eU, ds, eV, eW int64
	var eX, dt, du, a7, mm, mn, U, mo, V, mp, dv, a8, mq, mr, W, ms int64
	var X, mt, ab, cu, mu, mv, mw, mx, my, mz, mA, mB, a9, mC, mD, mE int64
	var mF, dw, ba, mG, mH, mI, mJ, dx, mK, mL, mM, mN, mO, mP, mQ, mR int64
	var bb, mS, mT, mU, mV, dy, bc, mW, mX, mY, mZ, dz, m0, m1, m2, m3 int64
	var m4, m5, m6, m7, bd, m8, m9, na, nb, eY, be, nc, nd, ne, nf, ng int64
	var nh, ni, nj, nk, nl, nm, nn, no int64
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dA = bf + l2
	if uint32(dA) <= 63 {
		if l2 != 0 {
			base.MemoryCopy(m, l0+bf+32, l1, l2)
		} else {
		}
		eZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		cx = eZ + l2
	} else {
		if bf != 0 {
			dB = l0 + 32
			cv = 64 - bf
			if cv != 0 {
				base.MemoryCopy(m, bf+dB, l1, cv)
			} else {
			}
			cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
			dH = *(*int64)(unsafe.Add(a, uint32(l0)+72))
			dI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			dJ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			dK = *(*int64)(unsafe.Add(a, uint32(l0)))
			dL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			dM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			ad = dL ^ dM
			bg = base.I32_wrap_i64(ad)
			l = 13
			f = 2040
			e2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(l)%32))&f)+uint32(_consts[138])))
			d = 255
			b = 3
			e3 = *(*int64)(unsafe.Add(a, uint32(bg&d<<(uint(b)%32))+uint32(_consts[139])))
			u = 32
			e4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			v = 48
			e5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			ae = dJ ^ (dK - (e2 ^ e3 ^ e4 ^ e5))
			bh = base.I32_wrap_i64(ae)
			n = 21
			e6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(n)%32))&f)+uint32(_consts[140])))
			o = 5
			e7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(o)%32))&f)+uint32(_consts[141])))
			w = 40
			e8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			x = 56
			e9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			J = 5
			dN = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			dO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(n)%32))&f)+uint32(_consts[140])))
			fd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(o)%32))&f)+uint32(_consts[141])))
			fe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			ff = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			fg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(l)%32))&f)+uint32(_consts[138])))
			fh = *(*int64)(unsafe.Add(a, uint32(bh&d<<(uint(b)%32))+uint32(_consts[139])))
			af = dN ^ ((dO+(fa^(fb^(fc^fd))))*J - (fe ^ (ff ^ (fg ^ fh))))
			bi = base.I32_wrap_i64(af)
			fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[138])))
			fj = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[139])))
			fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			ag = dI ^ ((e6^e7^e8^e9+ad)*J - (fi ^ fj ^ fk ^ fl))
			bj = base.I32_wrap_i64(ag)
			fm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[140])))
			fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[141])))
			fo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			fp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			dP = *(*int64)(unsafe.Add(a, uint32(l0)+64))
			fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[140])))
			ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[141])))
			fu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			fv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			fw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[138])))
			fx = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[139])))
			ah = dP ^ ((fq^(fr^(fs^ft))+ae)*J - (fu ^ (fv ^ (fw ^ fx))))
			bk = base.I32_wrap_i64(ah)
			fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[138])))
			fz = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[139])))
			fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			ai = dH ^ ((fm^fn^fo^fp+af)*J - (fy ^ fz ^ fA ^ fB))
			bl = base.I32_wrap_i64(ai)
			fC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[140])))
			fD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[141])))
			fE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			fF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			dQ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			fI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[140])))
			fJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[141])))
			fK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			fL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			fM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[138])))
			fN = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[139])))
			aj = dQ ^ ((fG^(fH^(fI^fJ))+ag)*J - (fK ^ (fL ^ (fM ^ fN))))
			bm = base.I32_wrap_i64(aj)
			fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[138])))
			fP = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[139])))
			fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			ak = cy ^ ((fC^fD^fE^fF+ah)*J - (fO ^ fP ^ fQ ^ fR))
			bn = base.I32_wrap_i64(ak)
			fS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[140])))
			fT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[141])))
			fU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			fV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			dR = -6510615555426900571
			dS = dL - (cy ^ dR)
			cz = dJ ^ dS
			dT = cz + dN
			K = -1
			cj = 19
			dU = dI - (dT ^ (cz^K)<<(uint(cj)%64))
			cA = dP ^ dU
			dV = dH + cA
			ck = 23
			dW = dQ - (dV ^ int64(uint64(cA^K)>>(uint(ck)%64)))
			cB = cy ^ dW
			cC = cB + dS
			fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			fY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[140])))
			fZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[141])))
			f0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			f1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			f2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[138])))
			f3 = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[139])))
			al = cC ^ ((fW^(fX^(fY^fZ))+ai)*J - (f0 ^ (f1 ^ (f2 ^ f3))))
			bo = base.I32_wrap_i64(al)
			f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[138])))
			f5 = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[139])))
			f6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			f7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			cD = cz - (cC ^ (cB^K)<<(uint(cj)%64))
			am = (fS^fT^fU^fV+aj)*J - (f4 ^ f5 ^ f6 ^ f7) ^ cD
			bp = base.I32_wrap_i64(am)
			f8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[140])))
			f9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[141])))
			ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			L = 7
			cl = dT ^ cD
			gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			ge = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[140])))
			gf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[141])))
			gg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			gh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			gi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[138])))
			gj = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[139])))
			an = cl ^ ((gc^(gd^(ge^gf))+ak)*L - (gg ^ (gh ^ (gi ^ gj))))
			bq = base.I32_wrap_i64(an)
			gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[138])))
			gl = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[139])))
			gm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			gn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			cE = cl + dU
			ao = (f8^f9^ga^gb+al)*L - (gk ^ gl ^ gm ^ gn) ^ cE
			br = base.I32_wrap_i64(ao)
			gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[140])))
			gq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[141])))
			gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			cF = cA - (cE ^ int64(uint64(cl^K)>>(uint(ck)%64)))
			gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			gv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[140])))
			gw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[141])))
			gx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			gy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			gz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[138])))
			gA = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[139])))
			ap = cF ^ ((gt^(gu^(gv^gw))+am)*L - (gx ^ (gy ^ (gz ^ gA))))
			bs = base.I32_wrap_i64(ap)
			gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[138])))
			gC = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[139])))
			gD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			gE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			cG = cF ^ dV
			aq = (gp^gq^gr^gs+an)*L - (gB ^ gC ^ gD ^ gE) ^ cG
			bt = base.I32_wrap_i64(aq)
			gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[140])))
			gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[141])))
			gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			cH = cG + dW
			gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			gL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[140])))
			gM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[141])))
			gN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			gO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			gP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[138])))
			gQ = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[139])))
			ar = cH ^ ((gJ^(gK^(gL^gM))+ao)*L - (gN ^ (gO ^ (gP ^ gQ))))
			bu = base.I32_wrap_i64(ar)
			gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[138])))
			gS = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[139])))
			gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			gU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			dX = 81985529216486895
			cI = cB - (cH ^ dX)
			as = (gF^gG^gH^gI+ap)*L - (gR ^ gS ^ gT ^ gU) ^ cI
			bv = base.I32_wrap_i64(as)
			gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[140])))
			gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[141])))
			gX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			dY = cC - (cI ^ dR)
			cJ = dY ^ cD
			dZ = cl + cJ
			d0 = cE - (dZ ^ (cJ^K)<<(uint(cj)%64))
			cK = cF ^ d0
			d1 = cK + cG
			d2 = cH - (d1 ^ int64(uint64(cK^K)>>(uint(ck)%64)))
			cL = cI ^ d2
			cM = cL + dY
			gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			g1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[140])))
			g2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[141])))
			g3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			g4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			g5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[138])))
			g6 = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[139])))
			at = cM ^ ((gZ^(g0^(g1^g2))+aq)*L - (g3 ^ (g4 ^ (g5 ^ g6))))
			bw = base.I32_wrap_i64(at)
			g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[138])))
			g8 = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[139])))
			g9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			cN = cJ - (cM ^ (cL^K)<<(uint(cj)%64))
			au = (gV^gW^gX^gY+ar)*L - (g7 ^ g8 ^ g9 ^ ha) ^ cN
			bx = base.I32_wrap_i64(au)
			hb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[140])))
			hc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[141])))
			hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			he = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			Y = 9
			cm = dZ ^ cN
			hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			hh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[140])))
			hi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[141])))
			hj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			hk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			hl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[138])))
			hm = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[139])))
			av = cm ^ ((hf^(hg^(hh^hi))+as)*Y - (hj ^ (hk ^ (hl ^ hm))))
			by = base.I32_wrap_i64(av)
			hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[138])))
			ho = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[139])))
			hp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			hq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			cO = cm + d0
			aw = (hb^hc^hd^he+at)*Y - (hn ^ ho ^ hp ^ hq) ^ cO
			bz = base.I32_wrap_i64(aw)
			hr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[140])))
			hs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[141])))
			ht = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			hu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			cP = cK - (cO ^ int64(uint64(cm^K)>>(uint(ck)%64)))
			hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			hx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[140])))
			hy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[141])))
			hz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			hA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			hB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[138])))
			hC = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[139])))
			ax = cP ^ ((hv^(hw^(hx^hy))+au)*Y - (hz ^ (hA ^ (hB ^ hC))))
			bA = base.I32_wrap_i64(ax)
			hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[138])))
			hE = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[139])))
			hF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			hG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			cQ = d1 ^ cP
			ay = (hr^hs^ht^hu+av)*Y - (hD ^ hE ^ hF ^ hG) ^ cQ
			bB = base.I32_wrap_i64(ay)
			hH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[140])))
			hI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[141])))
			hJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			hK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			cR = cQ + d2
			hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			hN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[140])))
			hO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[141])))
			hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			hR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[138])))
			hS = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[139])))
			az = cR ^ ((hL^(hM^(hN^hO))+aw)*Y - (hP ^ (hQ ^ (hR ^ hS))))
			bC = base.I32_wrap_i64(az)
			hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[138])))
			hU = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[139])))
			hV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			hW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			d3 = cL - (cR ^ dX)
			aA = (hH^hI^hJ^hK+ax)*Y - (hT ^ hU ^ hV ^ hW) ^ d3
			bD = base.I32_wrap_i64(aA)
			hX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[140])))
			hY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[141])))
			hZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			h0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
			h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
			h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[140])))
			h4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[141])))
			h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
			h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
			h7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[138])))
			h8 = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[139])))
			e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
			cS = aA
			d4 = cm
			d5 = cM
			d6 = cQ
			cT = d3
			cU = (h1^(h2^(h3^h4))+ay)*Y - (h5 ^ (h6 ^ (h7 ^ h8)))
			d7 = cO
			d8 = cP
			d9 = cR
			ea = cN
			eb = hX ^ hY ^ hZ ^ h0 + az
			dC = e0 & 1
			for {
				C--
				if C < 0 {
					C = base.StepsOut(m, C)
				}
				ec = eb * 9
				if dC != 0 {
					ed = d5 - (cT ^ -6510615555426900571)
					cV = ed ^ ea
					ee = d4 + cV
					cn = -1
					ef = 19
					eg = d7 - (ee ^ (cV^cn)<<(uint(ef)%64))
					cW = eg ^ d8
					eh = cW + d6
					ei = 23
					ej = d9 - (eh ^ int64(uint64(cW^cn)>>(uint(ei)%64)))
					cX = cT ^ ej
					cY = cX + ed
					aB = cU ^ cY
					bE = base.I32_wrap_i64(aB)
					D = 13
					p = 2040
					h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(D)%32))&p)+uint32(_consts[138])))
					j = 255
					h = 3
					ia = *(*int64)(unsafe.Add(a, uint32(bE&j<<(uint(h)%32))+uint32(_consts[139])))
					N = 32
					ib = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
					O = 48
					ic = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
					cZ = cV - (cY ^ (cX^cn)<<(uint(ef)%64))
					aC = ec - (h9 ^ ia ^ ib ^ ic) ^ cZ
					bF = base.I32_wrap_i64(aC)
					E = 21
					id = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&p)+uint32(_consts[140])))
					F = 5
					ie = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(F)%32))&p)+uint32(_consts[141])))
					P = 40
					ig = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
					Q = 56
					ih = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
					Z = 9
					co = ee ^ cZ
					ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
					ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
					ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(E)%32))&p)+uint32(_consts[140])))
					il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(F)%32))&p)+uint32(_consts[141])))
					im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
					in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
					io = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(D)%32))&p)+uint32(_consts[138])))
					ip = *(*int64)(unsafe.Add(a, uint32(bF&j<<(uint(h)%32))+uint32(_consts[139])))
					aD = co ^ ((ii^(ij^(ik^il))+cS)*Z - (im ^ (in ^ (io ^ ip))))
					bG = base.I32_wrap_i64(aD)
					iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[138])))
					ir = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[139])))
					is = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
					it = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
					c0 = co + eg
					aE = (id^ie^ig^ih+aB)*Z - (iq ^ ir ^ is ^ it) ^ c0
					bH = base.I32_wrap_i64(aE)
					iu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[140])))
					iv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[141])))
					iw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
					ix = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
					c1 = cW - (c0 ^ int64(uint64(co^cn)>>(uint(ei)%64)))
					iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
					iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
					iA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[140])))
					iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[141])))
					iC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
					iD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
					iE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[138])))
					iF = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[139])))
					aF = c1 ^ ((iy^(iz^(iA^iB))+aC)*Z - (iC ^ (iD ^ (iE ^ iF))))
					bI = base.I32_wrap_i64(aF)
					iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[138])))
					iH = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[139])))
					iI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
					iJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
					c2 = eh ^ c1
					aG = (iu^iv^iw^ix+aD)*Z - (iG ^ iH ^ iI ^ iJ) ^ c2
					bJ = base.I32_wrap_i64(aG)
					iK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[140])))
					iL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[141])))
					iM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
					iN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
					c3 = c2 + ej
					iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
					iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
					iQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[140])))
					iR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[141])))
					iS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
					iT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
					iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[138])))
					iV = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[139])))
					aH = c3 ^ ((iO^(iP^(iQ^iR))+aE)*Z - (iS ^ (iT ^ (iU ^ iV))))
					bK = base.I32_wrap_i64(aH)
					iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[138])))
					iX = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[139])))
					iY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
					iZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
					ek = cX - (c3 ^ 81985529216486895)
					aI = (iK^iL^iM^iN+aF)*Z - (iW ^ iX ^ iY ^ iZ) ^ ek
					bL = base.I32_wrap_i64(aI)
					i0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[140])))
					i1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[141])))
					i2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
					i3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
					i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
					i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
					i6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[140])))
					i7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[141])))
					i8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
					i9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
					ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[138])))
					jb = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[139])))
					cS = aI
					d4 = co
					d5 = cY
					d6 = c2
					cT = ek
					cU = (i4^(i5^(i6^i7))+aG)*Z - (i8 ^ (i9 ^ (ja ^ jb)))
					d7 = c0
					d8 = c1
					d9 = c3
					ea = cZ
					eb = i0 ^ i1 ^ i2 ^ i3 + aH
					dC = 0
					continue
				}
				break
				break
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cU + dM
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS - dO
			*(*int64)(unsafe.Add(a, uint32(l0))) = ec ^ dK
			base.MemoryFill(m, dB, int32(0), int32(64))
			jc = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jc + 512
			dD = cv
		} else {
			dD = 0
		}
		ac = dA & 63
		cw = l0 + 32
		bM = dD
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			dE = bM - -64
			if uint32(dE) <= uint32(l2) {
				base.MemoryCopy(m, cw, l1+bM, int32(64))
				c4 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
				el = *(*int64)(unsafe.Add(a, uint32(l0)+72))
				em = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				en = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				eo = *(*int64)(unsafe.Add(a, uint32(l0)))
				ep = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				eq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				aJ = ep ^ eq
				bN = base.I32_wrap_i64(aJ)
				q = 13
				g = 2040
				jd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(q)%32))&g)+uint32(_consts[138])))
				e = 255
				c = 3
				je = *(*int64)(unsafe.Add(a, uint32(bN&e<<(uint(c)%32))+uint32(_consts[139])))
				y = 32
				jf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				z = 48
				jg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				aK = en ^ (eo - (jd ^ je ^ jf ^ jg))
				bO = base.I32_wrap_i64(aK)
				r = 21
				jh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[140])))
				s = 5
				ji = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[141])))
				A = 40
				jj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				B = 56
				jk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				R = 5
				er = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				es = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				jl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				jm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				jn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(r)%32))&g)+uint32(_consts[140])))
				jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(s)%32))&g)+uint32(_consts[141])))
				jp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				jr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[138])))
				js = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[139])))
				aL = er ^ ((es+(jl^(jm^(jn^jo))))*R - (jp ^ (jq ^ (jr ^ js))))
				bP = base.I32_wrap_i64(aL)
				jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[138])))
				ju = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[139])))
				jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				aM = em ^ ((jh^ji^jj^jk+aJ)*R - (jt ^ ju ^ jv ^ jw))
				bQ = base.I32_wrap_i64(aM)
				jx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[140])))
				jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[141])))
				jz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				et = *(*int64)(unsafe.Add(a, uint32(l0)+64))
				jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				jC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[140])))
				jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[141])))
				jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				jH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[138])))
				jI = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[139])))
				aN = et ^ ((jB^(jC^(jD^jE))+aK)*R - (jF ^ (jG ^ (jH ^ jI))))
				bR = base.I32_wrap_i64(aN)
				jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[138])))
				jK = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[139])))
				jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				aO = el ^ ((jx^jy^jz^jA+aL)*R - (jJ ^ jK ^ jL ^ jM))
				bS = base.I32_wrap_i64(aO)
				jN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[140])))
				jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[141])))
				jP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				eu = *(*int64)(unsafe.Add(a, uint32(l0)+80))
				jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				jS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				jT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[140])))
				jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[141])))
				jV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				jX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[138])))
				jY = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[139])))
				aP = eu ^ ((jR^(jS^(jT^jU))+aM)*R - (jV ^ (jW ^ (jX ^ jY))))
				bT = base.I32_wrap_i64(aP)
				jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[138])))
				j0 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[139])))
				j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				aQ = c4 ^ ((jN^jO^jP^jQ+aN)*R - (jZ ^ j0 ^ j1 ^ j2))
				bU = base.I32_wrap_i64(aQ)
				j3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[140])))
				j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[141])))
				j5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				ev = -6510615555426900571
				ew = ep - (c4 ^ ev)
				c5 = en ^ ew
				ex = c5 + er
				S = -1
				cp = 19
				ey = em - (ex ^ (c5^S)<<(uint(cp)%64))
				c6 = et ^ ey
				ez = el + c6
				cq = 23
				eA = eu - (ez ^ int64(uint64(c6^S)>>(uint(cq)%64)))
				c7 = c4 ^ eA
				c8 = c7 + ew
				j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				j8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				j9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[140])))
				ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[141])))
				kb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				kd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[138])))
				ke = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[139])))
				aR = c8 ^ ((j7^(j8^(j9^ka))+aO)*R - (kb ^ (kc ^ (kd ^ ke))))
				bV = base.I32_wrap_i64(aR)
				kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[138])))
				kg = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[139])))
				kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				c9 = c5 - (c8 ^ (c7^S)<<(uint(cp)%64))
				aS = (j3^j4^j5^j6+aP)*R - (kf ^ kg ^ kh ^ ki) ^ c9
				bW = base.I32_wrap_i64(aS)
				kj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[140])))
				kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[141])))
				kl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				T = 7
				cr = ex ^ c9
				kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				ko = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				kp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[140])))
				kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[141])))
				kr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				kt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[138])))
				ku = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[139])))
				aT = cr ^ ((kn^(ko^(kp^kq))+aQ)*T - (kr ^ (ks ^ (kt ^ ku))))
				bX = base.I32_wrap_i64(aT)
				kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[138])))
				kw = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[139])))
				kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				da = cr + ey
				aU = (kj^kk^kl^km+aR)*T - (kv ^ kw ^ kx ^ ky) ^ da
				bY = base.I32_wrap_i64(aU)
				kz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[140])))
				kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[141])))
				kB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				db = c6 - (da ^ int64(uint64(cr^S)>>(uint(cq)%64)))
				kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				kE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				kF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[140])))
				kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[141])))
				kH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				kJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[138])))
				kK = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[139])))
				aV = db ^ ((kD^(kE^(kF^kG))+aS)*T - (kH ^ (kI ^ (kJ ^ kK))))
				bZ = base.I32_wrap_i64(aV)
				kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[138])))
				kM = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[139])))
				kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				dc = db ^ ez
				aW = (kz^kA^kB^kC+aT)*T - (kL ^ kM ^ kN ^ kO) ^ dc
				b0 = base.I32_wrap_i64(aW)
				kP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[140])))
				kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[141])))
				kR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				dd = dc + eA
				kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				kU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				kV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[140])))
				kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[141])))
				kX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				kZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[138])))
				k0 = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[139])))
				aX = dd ^ ((kT^(kU^(kV^kW))+aU)*T - (kX ^ (kY ^ (kZ ^ k0))))
				b1 = base.I32_wrap_i64(aX)
				k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[138])))
				k2 = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[139])))
				k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				eB = 81985529216486895
				de = c7 - (dd ^ eB)
				aY = (kP^kQ^kR^kS+aV)*T - (k1 ^ k2 ^ k3 ^ k4) ^ de
				b2 = base.I32_wrap_i64(aY)
				k5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[140])))
				k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[141])))
				k7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				eC = c8 - (de ^ ev)
				df = eC ^ c9
				eD = cr + df
				eE = da - (eD ^ (df^S)<<(uint(cp)%64))
				dg = db ^ eE
				eF = dg + dc
				eG = dd - (eF ^ int64(uint64(dg^S)>>(uint(cq)%64)))
				dh = de ^ eG
				di = dh + eC
				k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				la = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				lb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[140])))
				lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[141])))
				ld = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				lf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[138])))
				lg = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[139])))
				aZ = di ^ ((k9^(la^(lb^lc))+aW)*T - (ld ^ (le ^ (lf ^ lg))))
				b3 = base.I32_wrap_i64(aZ)
				lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[138])))
				li = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[139])))
				lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				dj = df - (di ^ (dh^S)<<(uint(cp)%64))
				a0 = (k5^k6^k7^k8+aX)*T - (lh ^ li ^ lj ^ lk) ^ dj
				b4 = base.I32_wrap_i64(a0)
				ll = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[140])))
				lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[141])))
				ln = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				aa = 9
				cs = eD ^ dj
				lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				lq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				lr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[140])))
				ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[141])))
				lt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				lv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[138])))
				lw = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[139])))
				a1 = cs ^ ((lp^(lq^(lr^ls))+aY)*aa - (lt ^ (lu ^ (lv ^ lw))))
				b5 = base.I32_wrap_i64(a1)
				lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[138])))
				ly = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[139])))
				lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				dk = cs + eE
				a2 = (ll^lm^ln^lo+aZ)*aa - (lx ^ ly ^ lz ^ lA) ^ dk
				b6 = base.I32_wrap_i64(a2)
				lB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[140])))
				lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[141])))
				lD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				dl = dg - (dk ^ int64(uint64(cs^S)>>(uint(cq)%64)))
				lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				lG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				lH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[140])))
				lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[141])))
				lJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				lL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[138])))
				lM = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[139])))
				a3 = dl ^ ((lF^(lG^(lH^lI))+a0)*aa - (lJ ^ (lK ^ (lL ^ lM))))
				b7 = base.I32_wrap_i64(a3)
				lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[138])))
				lO = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[139])))
				lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				dm = eF ^ dl
				a4 = (lB^lC^lD^lE+a1)*aa - (lN ^ lO ^ lP ^ lQ) ^ dm
				b8 = base.I32_wrap_i64(a4)
				lR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[140])))
				lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[141])))
				lT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				dn = dm + eG
				lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				lW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				lX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[140])))
				lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[141])))
				lZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				l3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[138])))
				l5 = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[139])))
				a5 = dn ^ ((lV^(lW^(lX^lY))+a2)*aa - (lZ ^ (l3 ^ (l4 ^ l5))))
				b9 = base.I32_wrap_i64(a5)
				l6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[138])))
				l7 = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[139])))
				l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				l9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				eH = dh - (dn ^ eB)
				a6 = (lR^lS^lT^lU+a3)*aa - (l6 ^ l7 ^ l8 ^ l9) ^ eH
				ca = base.I32_wrap_i64(a6)
				ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[140])))
				mb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[141])))
				mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				md = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				me = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
				mf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
				mg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[140])))
				mh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[141])))
				mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
				mj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
				mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[138])))
				ml = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[139])))
				e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
				do = a6
				eI = cs
				eJ = di
				eK = dm
				dp = eH
				dq = (me^(mf^(mg^mh))+a4)*aa - (mi ^ (mj ^ (mk ^ ml)))
				eL = dk
				eM = dl
				eN = dn
				eO = dj
				eP = ma ^ mb ^ mc ^ md + a5
				dF = e1 & 1
				for {
					C--
					if C < 0 {
						C = base.StepsOut(m, C)
					}
					eQ = eP * 9
					if dF&1 != 0 {
						eR = eJ - (dp ^ -6510615555426900571)
						dr = eR ^ eO
						eS = eI + dr
						ct = -1
						eT = 19
						eU = eL - (eS ^ (dr^ct)<<(uint(eT)%64))
						ds = eU ^ eM
						eV = ds + eK
						eW = 23
						eX = eN - (eV ^ int64(uint64(ds^ct)>>(uint(eW)%64)))
						dt = dp ^ eX
						du = dt + eR
						a7 = dq ^ du
						cb = base.I32_wrap_i64(a7)
						G = 13
						t = 2040
						mm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(G)%32))&t)+uint32(_consts[138])))
						k = 255
						i = 3
						mn = *(*int64)(unsafe.Add(a, uint32(cb&k<<(uint(i)%32))+uint32(_consts[139])))
						U = 32
						mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
						V = 48
						mp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
						dv = dr - (du ^ (dt^ct)<<(uint(eT)%64))
						a8 = eQ - (mm ^ mn ^ mo ^ mp) ^ dv
						cc = base.I32_wrap_i64(a8)
						H = 21
						mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[140])))
						I = 5
						mr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[141])))
						W = 40
						ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
						X = 56
						mt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
						ab = 9
						cu = eS ^ dv
						mu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
						mv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
						mw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(H)%32))&t)+uint32(_consts[140])))
						mx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(I)%32))&t)+uint32(_consts[141])))
						my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
						mz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
						mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[138])))
						mB = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[139])))
						a9 = cu ^ ((mu^(mv^(mw^mx))+do)*ab - (my ^ (mz ^ (mA ^ mB))))
						cd = base.I32_wrap_i64(a9)
						mC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[138])))
						mD = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[139])))
						mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
						mF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
						dw = cu + eU
						ba = (mq^mr^ms^mt+a7)*ab - (mC ^ mD ^ mE ^ mF) ^ dw
						ce = base.I32_wrap_i64(ba)
						mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[140])))
						mH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[141])))
						mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
						mJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
						dx = ds - (dw ^ int64(uint64(cu^ct)>>(uint(eW)%64)))
						mK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
						mL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
						mM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[140])))
						mN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[141])))
						mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
						mP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
						mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[138])))
						mR = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[139])))
						bb = dx ^ ((mK^(mL^(mM^mN))+a8)*ab - (mO ^ (mP ^ (mQ ^ mR))))
						cf = base.I32_wrap_i64(bb)
						mS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[138])))
						mT = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[139])))
						mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
						mV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
						dy = eV ^ dx
						bc = (mG^mH^mI^mJ+a9)*ab - (mS ^ mT ^ mU ^ mV) ^ dy
						cg = base.I32_wrap_i64(bc)
						mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[140])))
						mX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[141])))
						mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
						mZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
						dz = dy + eX
						m0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
						m1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
						m2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[140])))
						m3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[141])))
						m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
						m5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
						m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[138])))
						m7 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[139])))
						bd = dz ^ ((m0^(m1^(m2^m3))+ba)*ab - (m4 ^ (m5 ^ (m6 ^ m7))))
						ch = base.I32_wrap_i64(bd)
						m8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[138])))
						m9 = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[139])))
						na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
						nb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
						eY = dt - (dz ^ 81985529216486895)
						be = (mW^mX^mY^mZ+bb)*ab - (m8 ^ m9 ^ na ^ nb) ^ eY
						ci = base.I32_wrap_i64(be)
						nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[140])))
						nd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[141])))
						ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
						nf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
						ng = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
						nh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
						ni = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[140])))
						nj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[141])))
						nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
						nl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
						nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[138])))
						nn = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[139])))
						do = be
						eI = cu
						eJ = du
						eK = dy
						dp = eY
						dq = (ng^(nh^(ni^nj))+bc)*ab - (nk ^ (nl ^ (nm ^ nn)))
						eL = dw
						eM = dx
						eN = dz
						eO = dv
						eP = nc ^ nd ^ ne ^ nf + bd
						dF = 0
						continue
					}
					break
					break
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dq + eq
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do - es
				*(*int64)(unsafe.Add(a, uint32(l0))) = eQ ^ eo
				no = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = no + 512
				bM = dE
				continue
			}
			break
			break
		}
		dG = 64 - ac
		if dG != 0 {
			base.MemoryFill(m, ac+cw, int32(0), dG)
		} else {
		}
		if ac == 0 {
			cx = ac
		} else {
			base.MemoryCopy(m, cw, l1+bM, ac)
			cx = ac
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cx
	m.StepsLeft = C
	return
}
func Fn8241(m *base.Module, l0 int32) {
	C := m.StepsLeft
	a := m.M
	var cw, dJ, bh, cx, dK, dL, e0, dM, bf, dN, dO, bi, l, f, d, b int32
	var bj, n, o, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, e1, dP, bG, D, p, j, h int32
	var bH, E, F, bI, bJ, bK, bL, bM, bN, dQ, bO, q, g, e, c, bP int32
	var r, s, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, e2, dR, cc, G, t, k, i, cd int32
	var H, I, ce, cf, cg, ch, ci, cj int32
	var e3, bg, cy, dS, dT, dU, dV, dW, dX, ad, e4, e5, u, e6, v, e7 int64
	var ae, e8, e9, w, fa, x, fb, J, dY, dZ, fc, fd, fe, ff, fg, fh int64
	var fi, fj, af, fk, fl, fm, fn, ag, fo, fp, fq, fr, d0, fs, ft, fu int64
	var fv, fw, fx, fy, fz, ah, fA, fB, fC, fD, ai, fE, fF, fG, fH, d1 int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, aj, fQ, fR, fS, fT, ak, fU, fV int64
	var fW, fX, d2, d3, cz, d4, K, ck, d5, cA, d6, cl, d7, cB, cC, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, al, f6, f7, f8, f9, cD, am, ga, gb int64
	var gc, gd, L, cm, ge, gf, gg, gh, gi, gj, gk, gl, an, gm, gn, gp int64
	var gq, cE, ao, gr, gs, gt, gu, cF, gv, gw, gx, gy, gz, gA, gB, gC int64
	var ap, gD, gE, gF, gG, cG, aq, gH, gI, gJ, gK, cH, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, ar, gT, gU, gV, gW, d8, cI, as, gX, gY, gZ, g0 int64
	var d9, cJ, ea, eb, cK, ec, ed, cL, cM, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, at, g9, ha, hb, hc, cN, au, hd, he, hf, hg, Y, cn, hh, hi int64
	var hj, hk, hl, hm, hn, ho, av, hp, hq, hr, hs, cO, aw, ht, hu, hv int64
	var hw, cP, hx, hy, hz, hA, hB, hC, hD, hE, ax, hF, hG, hH, hI, cQ int64
	var ay, hJ, hK, hL, hM, cR, hN, hO, hP, hQ, hR, hS, hT, hU, az, hV int64
	var hW, hX, hY, ee, aA, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, cS, cT, ef, eg, cU, eh, ei, ej, ek, el, em, en, eo, cV, ep int64
	var co, eq, er, cW, es, et, eu, cX, cY, aB, ib, ic, N, id, O, ie int64
	var cZ, aC, ig, ih, P, ii, Q, ij, Z, cp, ik, il, im, in, io, ip int64
	var iq, ir, aD, is, it, iu, iv, c0, aE, iw, ix, iy, iz, c1, iA, iB int64
	var iC, iD, iE, iF, iG, iH, aF, iI, iJ, iK, iL, c2, aG, iM, iN, iO int64
	var iP, c3, iQ, iR, iS, iT, iU, iV, iW, iX, aH, iY, iZ, i0, i1, ev int64
	var aI, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, aa, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, aJ, jo, jp, y, jq, z, jr, aK, js, jt, A, ju, B, jv int64
	var R, jw, jx, jy, jz, jA, jB, jC, jD, aL, jE, jF, jG, jH, aM, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, aN, jU, jV, jW, jX int64
	var aO, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, aP, ka, kb int64
	var kc, kd, aQ, ke, kf, kg, kh, ew, ex, de, ey, S, cq, ez, df, eA int64
	var cr, eB, dg, dh, ki, kj, kk, kl, km, kn, ko, kp, aR, kq, kr, ks int64
	var kt, di, aS, ku, kv, kw, kx, T, cs, ky, kz, kA, kB, kC, kD, kE int64
	var kF, aT, kG, kH, kI, kJ, dj, aU, kK, kL, kM, kN, dk, kO, kP, kQ int64
	var kR, kS, kT, kU, kV, aV, kW, kX, kY, kZ, dl, aW, k0, k1, k2, k3 int64
	var dm, k4, k5, k6, k7, k8, k9, la, lb, aX, lc, ld, le, lf, eC, dn int64
	var aY, lg, lh, li, lj, eD, do, eE, eF, dp, eG, eH, dq, dr, lk, ll int64
	var lm, ln, lo, lp, lq, lr, aZ, ls, lt, lu, lv, ds, a0, lw, lx, ly int64
	var lz, ab, ct, lA, lB, lC, lD, lE, lF, lG, lH, a1, lI, lJ, lK, lL int64
	var dt, a2, lM, lN, lO, lP, du, lQ, lR, lS, lT, lU, lV, lW, lX, a3 int64
	var lY, lZ, l1, l2, dv, a4, l3, l4, l5, l6, dw, l7, l8, l9, ma, mb int64
	var mc, md, me, a5, mf, mg, mh, mi, eI, a6, mj, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ms, mt, mu, dx, dy, eJ, eK, dz, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, dA, eT, cu, eU, eV, dB, eW, eX, eY, dC, dD, a7, mv int64
	var mw, U, mx, V, my, dE, a8, mz, mA, W, mB, X, mC, ac, cv, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, a9, mL, mM, mN, mO, dF, ba, mP, mQ int64
	var mR, mS, dG, mT, mU, mV, mW, mX, mY, mZ, m0, bb, m1, m2, m3, m4 int64
	var dH, bc, m5, m6, m7, m8, dI, m9, na, nb, nc, nd, ne, nf, ng, bd int64
	var nh, ni, nj, nk, eZ, be, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw int64
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cw + dJ
	bh = l0 + 32
	*(*uint8)(unsafe.Add(a, uint32(cw+bh))) = uint8(dJ)
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bg = e3 + base.I64_extend_i32_u(cw)<<3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dK = cx & 7
	if dK != 0 {
		dL = 8 - dK
		if dL != 0 {
			base.MemoryFill(m, cx+bh, int32(0), dL)
		} else {
		}
		e0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		dM = e0&-8 + 8
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dM
		bf = dM
	} else {
		bf = cx
	}
	dN = bf + bh
	if 57 <= uint32(bf) {
		dO = 64 - bf
		if dO != 0 {
			base.MemoryFill(m, dN, int32(0), dO)
		} else {
		}
		cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
		dS = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		dT = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		dU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		dV = *(*int64)(unsafe.Add(a, uint32(l0)))
		dW = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		dX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		ad = dW ^ dX
		bi = base.I32_wrap_i64(ad)
		l = 13
		f = 2040
		e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[138])))
		d = 255
		b = 3
		e5 = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[139])))
		u = 32
		e6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		v = 48
		e7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		ae = dU ^ (dV - (e4 ^ e5 ^ e6 ^ e7))
		bj = base.I32_wrap_i64(ae)
		n = 21
		e8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[140])))
		o = 5
		e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[141])))
		w = 40
		fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		x = 56
		fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		J = 5
		dY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		dZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		fc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		fd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		fe = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[140])))
		ff = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[141])))
		fg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		fh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[138])))
		fj = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[139])))
		af = dY ^ ((dZ+(fc^(fd^(fe^ff))))*J - (fg ^ (fh ^ (fi ^ fj))))
		bk = base.I32_wrap_i64(af)
		fk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[138])))
		fl = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[139])))
		fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		fn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		ag = dT ^ ((e8^e9^fa^fb+ad)*J - (fk ^ fl ^ fm ^ fn))
		bl = base.I32_wrap_i64(ag)
		fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[140])))
		fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[141])))
		fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		d0 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		fs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		ft = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[140])))
		fv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[141])))
		fw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		fx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[138])))
		fz = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[139])))
		ah = d0 ^ ((fs^(ft^(fu^fv))+ae)*J - (fw ^ (fx ^ (fy ^ fz))))
		bm = base.I32_wrap_i64(ah)
		fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[138])))
		fB = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[139])))
		fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		fD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		ai = dS ^ ((fo^fp^fq^fr+af)*J - (fA ^ fB ^ fC ^ fD))
		bn = base.I32_wrap_i64(ai)
		fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[140])))
		fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[141])))
		fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		d1 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		fI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		fJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		fK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[140])))
		fL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[141])))
		fM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		fN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[138])))
		fP = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[139])))
		aj = d1 ^ ((fI^(fJ^(fK^fL))+ag)*J - (fM ^ (fN ^ (fO ^ fP))))
		bo = base.I32_wrap_i64(aj)
		fQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[138])))
		fR = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[139])))
		fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		ak = cy ^ ((fE^fF^fG^fH+ah)*J - (fQ ^ fR ^ fS ^ fT))
		bp = base.I32_wrap_i64(ak)
		fU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[140])))
		fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[141])))
		fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		d2 = -6510615555426900571
		d3 = dW - (cy ^ d2)
		cz = dU ^ d3
		d4 = dY + cz
		K = -1
		ck = 19
		d5 = dT - (d4 ^ (cz^K)<<(uint(ck)%64))
		cA = d0 ^ d5
		d6 = dS + cA
		cl = 23
		d7 = d1 - (d6 ^ int64(uint64(cA^K)>>(uint(cl)%64)))
		cB = cy ^ d7
		cC = cB + d3
		fY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		fZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		f0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[140])))
		f1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[141])))
		f2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		f3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[138])))
		f5 = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[139])))
		al = cC ^ ((fY^(fZ^(f0^f1))+ai)*J - (f2 ^ (f3 ^ (f4 ^ f5))))
		bq = base.I32_wrap_i64(al)
		f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[138])))
		f7 = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[139])))
		f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		cD = cz - (cC ^ (cB^K)<<(uint(ck)%64))
		am = (fU^fV^fW^fX+aj)*J - (f6 ^ f7 ^ f8 ^ f9) ^ cD
		br = base.I32_wrap_i64(am)
		ga = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[140])))
		gb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[141])))
		gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		L = 7
		cm = cD ^ d4
		ge = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		gf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		gg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[140])))
		gh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[141])))
		gi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		gj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[138])))
		gl = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[139])))
		an = cm ^ ((ge^(gf^(gg^gh))+ak)*L - (gi ^ (gj ^ (gk ^ gl))))
		bs = base.I32_wrap_i64(an)
		gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[138])))
		gn = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[139])))
		gp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		cE = cm + d5
		ao = (ga^gb^gc^gd+al)*L - (gm ^ gn ^ gp ^ gq) ^ cE
		bt = base.I32_wrap_i64(ao)
		gr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[140])))
		gs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[141])))
		gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		cF = cA - (cE ^ int64(uint64(cm^K)>>(uint(cl)%64)))
		gv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		gw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		gx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[140])))
		gy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[141])))
		gz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		gA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[138])))
		gC = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[139])))
		ap = cF ^ ((gv^(gw^(gx^gy))+am)*L - (gz ^ (gA ^ (gB ^ gC))))
		bu = base.I32_wrap_i64(ap)
		gD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[138])))
		gE = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[139])))
		gF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		gG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		cG = cF ^ d6
		aq = (gr^gs^gt^gu+an)*L - (gD ^ gE ^ gF ^ gG) ^ cG
		bv = base.I32_wrap_i64(aq)
		gH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[140])))
		gI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[141])))
		gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		cH = cG + d7
		gL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		gM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		gN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[140])))
		gO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[141])))
		gP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		gQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[138])))
		gS = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[139])))
		ar = cH ^ ((gL^(gM^(gN^gO))+ao)*L - (gP ^ (gQ ^ (gR ^ gS))))
		bw = base.I32_wrap_i64(ar)
		gT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[138])))
		gU = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[139])))
		gV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		gW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		d8 = 81985529216486895
		cI = cB - (cH ^ d8)
		as = (gH^gI^gJ^gK+ap)*L - (gT ^ gU ^ gV ^ gW) ^ cI
		bx = base.I32_wrap_i64(as)
		gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[140])))
		gY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[141])))
		gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		d9 = cC - (cI ^ d2)
		cJ = d9 ^ cD
		ea = cm + cJ
		eb = cE - (ea ^ (cJ^K)<<(uint(ck)%64))
		cK = cF ^ eb
		ec = cG + cK
		ed = cH - (ec ^ int64(uint64(cK^K)>>(uint(cl)%64)))
		cL = cI ^ ed
		cM = cL + d9
		g1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		g2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		g3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[140])))
		g4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[141])))
		g5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		g6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[138])))
		g8 = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[139])))
		at = cM ^ ((g1^(g2^(g3^g4))+aq)*L - (g5 ^ (g6 ^ (g7 ^ g8))))
		by = base.I32_wrap_i64(at)
		g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[138])))
		ha = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[139])))
		hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		cN = cJ - (cM ^ (cL^K)<<(uint(ck)%64))
		au = (gX^gY^gZ^g0+ar)*L - (g9 ^ ha ^ hb ^ hc) ^ cN
		bz = base.I32_wrap_i64(au)
		hd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[140])))
		he = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[141])))
		hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		Y = 9
		cn = cN ^ ea
		hh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		hi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		hj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[140])))
		hk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[141])))
		hl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		hm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[138])))
		ho = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[139])))
		av = cn ^ ((hh^(hi^(hj^hk))+as)*Y - (hl ^ (hm ^ (hn ^ ho))))
		bA = base.I32_wrap_i64(av)
		hp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[138])))
		hq = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[139])))
		hr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		hs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		cO = eb + cn
		aw = (hd^he^hf^hg+at)*Y - (hp ^ hq ^ hr ^ hs) ^ cO
		bB = base.I32_wrap_i64(aw)
		ht = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[140])))
		hu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[141])))
		hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		cP = cK - (cO ^ int64(uint64(cn^K)>>(uint(cl)%64)))
		hx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		hy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		hz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[140])))
		hA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[141])))
		hB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		hC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[138])))
		hE = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[139])))
		ax = cP ^ ((hx^(hy^(hz^hA))+au)*Y - (hB ^ (hC ^ (hD ^ hE))))
		bC = base.I32_wrap_i64(ax)
		hF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[138])))
		hG = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[139])))
		hH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		hI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		cQ = cP ^ ec
		ay = (ht^hu^hv^hw+av)*Y - (hF ^ hG ^ hH ^ hI) ^ cQ
		bD = base.I32_wrap_i64(ay)
		hJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[140])))
		hK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[141])))
		hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		cR = cQ + ed
		hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		hP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[140])))
		hQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[141])))
		hR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		hS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[138])))
		hU = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[139])))
		az = cR ^ ((hN^(hO^(hP^hQ))+aw)*Y - (hR ^ (hS ^ (hT ^ hU))))
		bE = base.I32_wrap_i64(az)
		hV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(l)%32))&f)+uint32(_consts[138])))
		hW = *(*int64)(unsafe.Add(a, uint32(bE&d<<(uint(b)%32))+uint32(_consts[139])))
		hX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		hY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		ee = cL - (cR ^ d8)
		aA = (hJ^hK^hL^hM+ax)*Y - (hV ^ hW ^ hX ^ hY) ^ ee
		bF = base.I32_wrap_i64(aA)
		hZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(n)%32))&f)+uint32(_consts[140])))
		h0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(o)%32))&f)+uint32(_consts[141])))
		h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		h3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[139])))
		h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[138])))
		h5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(n)%32))&f)+uint32(_consts[140])))
		h6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(o)%32))&f)+uint32(_consts[141])))
		h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[141])))
		h8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[140])))
		h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(l)%32))&f)+uint32(_consts[138])))
		ia = *(*int64)(unsafe.Add(a, uint32(bF&d<<(uint(b)%32))+uint32(_consts[139])))
		e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		cS = aA
		cT = ee
		ef = cQ
		eg = cN
		cU = (h3^(h4^(h5^h6))+ay)*Y - (h7 ^ (h8 ^ (h9 ^ ia)))
		eh = cM
		ei = cO
		ej = cn
		ek = cP
		el = cR
		em = hZ ^ h0 ^ h1 ^ h2 + az
		dP = e1 & 1
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			en = em * 9
			if dP&1 != 0 {
				eo = eh - (cT ^ -6510615555426900571)
				cV = eo ^ eg
				ep = ej + cV
				co = -1
				eq = 19
				er = ei - (ep ^ (cV^co)<<(uint(eq)%64))
				cW = er ^ ek
				es = cW + ef
				et = 23
				eu = el - (es ^ int64(uint64(cW^co)>>(uint(et)%64)))
				cX = cT ^ eu
				cY = cX + eo
				aB = cU ^ cY
				bG = base.I32_wrap_i64(aB)
				D = 13
				p = 2040
				ib = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[138])))
				j = 255
				h = 3
				ic = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[139])))
				N = 32
				id = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
				O = 48
				ie = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
				cZ = cV - (cY ^ (cX^co)<<(uint(eq)%64))
				aC = en - (ib ^ ic ^ id ^ ie) ^ cZ
				bH = base.I32_wrap_i64(aC)
				E = 21
				ig = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[140])))
				F = 5
				ih = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[141])))
				P = 40
				ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
				Q = 56
				ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
				Z = 9
				cp = cZ ^ ep
				ik = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
				il = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
				im = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[140])))
				in = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[141])))
				io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
				ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
				iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[138])))
				ir = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[139])))
				aD = cp ^ ((ik^(il^(im^in))+cS)*Z - (io ^ (ip ^ (iq ^ ir))))
				bI = base.I32_wrap_i64(aD)
				is = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[138])))
				it = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[139])))
				iu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
				iv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
				c0 = cp + er
				aE = (ig^ih^ii^ij+aB)*Z - (is ^ it ^ iu ^ iv) ^ c0
				bJ = base.I32_wrap_i64(aE)
				iw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[140])))
				ix = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[141])))
				iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
				iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
				c1 = cW - (c0 ^ int64(uint64(cp^co)>>(uint(et)%64)))
				iA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
				iB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
				iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[140])))
				iD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[141])))
				iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
				iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
				iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[138])))
				iH = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[139])))
				aF = c1 ^ ((iA^(iB^(iC^iD))+aC)*Z - (iE ^ (iF ^ (iG ^ iH))))
				bK = base.I32_wrap_i64(aF)
				iI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[138])))
				iJ = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[139])))
				iK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
				iL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
				c2 = es ^ c1
				aG = (iw^ix^iy^iz+aD)*Z - (iI ^ iJ ^ iK ^ iL) ^ c2
				bL = base.I32_wrap_i64(aG)
				iM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[140])))
				iN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[141])))
				iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
				iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
				c3 = c2 + eu
				iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
				iR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
				iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[140])))
				iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[141])))
				iU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
				iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
				iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[138])))
				iX = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[139])))
				aH = c3 ^ ((iQ^(iR^(iS^iT))+aE)*Z - (iU ^ (iV ^ (iW ^ iX))))
				bM = base.I32_wrap_i64(aH)
				iY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(D)%32))&p)+uint32(_consts[138])))
				iZ = *(*int64)(unsafe.Add(a, uint32(bM&j<<(uint(h)%32))+uint32(_consts[139])))
				i0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
				i1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
				ev = cX - (c3 ^ 81985529216486895)
				aI = (iM^iN^iO^iP+aF)*Z - (iY ^ iZ ^ i0 ^ i1) ^ ev
				bN = base.I32_wrap_i64(aI)
				i2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(E)%32))&p)+uint32(_consts[140])))
				i3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(F)%32))&p)+uint32(_consts[141])))
				i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
				i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
				i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[139])))
				i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[138])))
				i8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(E)%32))&p)+uint32(_consts[140])))
				i9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(F)%32))&p)+uint32(_consts[141])))
				ja = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[141])))
				jb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[140])))
				jc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(D)%32))&p)+uint32(_consts[138])))
				jd = *(*int64)(unsafe.Add(a, uint32(bN&j<<(uint(h)%32))+uint32(_consts[139])))
				cS = aI
				cT = ev
				ef = c2
				eg = cZ
				cU = (i6^(i7^(i8^i9))+aG)*Z - (ja ^ (jb ^ (jc ^ jd)))
				eh = cY
				ei = c0
				ej = cp
				ek = c1
				el = c3
				em = i2 ^ i3 ^ i4 ^ i5 + aH
				dP = 0
				continue
			}
			break
			break
		}
		base.MemoryFill(m, bh, int32(0), int32(56))
		aa = 0
		c4 = aa
		c5 = aa
		c6 = aa
		c7 = aa
		c8 = aa
		c9 = aa
		da = en ^ dV
		db = cU + dX
		dc = cS - dZ
		dd = aa
	} else {
		dQ = 56 - bf
		if dQ != 0 {
			base.MemoryFill(m, dN, int32(0), dQ)
		} else {
		}
		je = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		jf = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		jg = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		jh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		ji = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		jj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		jk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		jl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		jm = *(*int64)(unsafe.Add(a, uint32(l0)))
		jn = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		c4 = ji
		c5 = jf
		c6 = je
		c7 = jg
		c8 = jh
		c9 = jj
		da = jm
		db = jk
		dc = jl
		dd = jn
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = bg
	aJ = c9 ^ db
	bO = base.I32_wrap_i64(aJ)
	q = 13
	g = 2040
	jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[138])))
	e = 255
	c = 3
	jp = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[139])))
	y = 32
	jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	z = 48
	jr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	aK = da - (jo ^ jp ^ jq ^ jr) ^ c4
	bP = base.I32_wrap_i64(aK)
	r = 21
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[140])))
	s = 5
	jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[141])))
	A = 40
	ju = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	B = 56
	jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	R = 5
	jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	jx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[140])))
	jz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[141])))
	jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[138])))
	jD = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[139])))
	aL = (jw^(jx^(jy^jz))+dc)*R - (jA ^ (jB ^ (jC ^ jD))) ^ c8
	bQ = base.I32_wrap_i64(aL)
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[138])))
	jF = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[139])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	aM = (js^jt^ju^jv+aJ)*R - (jE ^ jF ^ jG ^ jH) ^ c7
	bR = base.I32_wrap_i64(aM)
	jI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[140])))
	jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[141])))
	jK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	jN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[140])))
	jP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[141])))
	jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	jS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[138])))
	jT = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[139])))
	aN = (jM^(jN^(jO^jP))+aK)*R - (jQ ^ (jR ^ (jS ^ jT))) ^ c5
	bS = base.I32_wrap_i64(aN)
	jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[138])))
	jV = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[139])))
	jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	jX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	aO = (jI^jJ^jK^jL+aL)*R - (jU ^ jV ^ jW ^ jX) ^ c6
	bT = base.I32_wrap_i64(aO)
	jY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[140])))
	jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[141])))
	j0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	j3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[140])))
	j5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[141])))
	j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	j8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[138])))
	j9 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[139])))
	aP = (j2^(j3^(j4^j5))+aM)*R - (j6 ^ (j7 ^ (j8 ^ j9))) ^ dd
	bU = base.I32_wrap_i64(aP)
	ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[138])))
	kb = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[139])))
	kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	kd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	aQ = (jY^jZ^j0^j1+aN)*R - (ka ^ kb ^ kc ^ kd) ^ bg
	bV = base.I32_wrap_i64(aQ)
	ke = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[140])))
	kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[141])))
	kg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	ew = -6510615555426900571
	ex = c9 - (bg ^ ew)
	de = c4 ^ ex
	ey = c8 + de
	S = -1
	cq = 19
	ez = c7 - (ey ^ (de^S)<<(uint(cq)%64))
	df = c5 ^ ez
	eA = c6 + df
	cr = 23
	eB = dd - (eA ^ int64(uint64(df^S)>>(uint(cr)%64)))
	dg = bg ^ eB
	dh = dg + ex
	ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	kj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[140])))
	kl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[141])))
	km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	ko = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[138])))
	kp = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[139])))
	aR = dh ^ ((ki^(kj^(kk^kl))+aO)*R - (km ^ (kn ^ (ko ^ kp))))
	bW = base.I32_wrap_i64(aR)
	kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[138])))
	kr = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[139])))
	ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	kt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	di = de - (dh ^ (dg^S)<<(uint(cq)%64))
	aS = (ke^kf^kg^kh+aP)*R - (kq ^ kr ^ ks ^ kt) ^ di
	bX = base.I32_wrap_i64(aS)
	ku = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[140])))
	kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[141])))
	kw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	T = 7
	cs = di ^ ey
	ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	kz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[140])))
	kB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[141])))
	kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	kE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[138])))
	kF = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[139])))
	aT = cs ^ ((ky^(kz^(kA^kB))+aQ)*T - (kC ^ (kD ^ (kE ^ kF))))
	bY = base.I32_wrap_i64(aT)
	kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[138])))
	kH = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[139])))
	kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	kJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	dj = cs + ez
	aU = (ku^kv^kw^kx+aR)*T - (kG ^ kH ^ kI ^ kJ) ^ dj
	bZ = base.I32_wrap_i64(aU)
	kK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[140])))
	kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[141])))
	kM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	dk = df - (dj ^ int64(uint64(cs^S)>>(uint(cr)%64)))
	kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	kP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[140])))
	kR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[141])))
	kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	kU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[138])))
	kV = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[139])))
	aV = dk ^ ((kO^(kP^(kQ^kR))+aS)*T - (kS ^ (kT ^ (kU ^ kV))))
	b0 = base.I32_wrap_i64(aV)
	kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[138])))
	kX = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[139])))
	kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	kZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	dl = dk ^ eA
	aW = (kK^kL^kM^kN+aT)*T - (kW ^ kX ^ kY ^ kZ) ^ dl
	b1 = base.I32_wrap_i64(aW)
	k0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[140])))
	k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[141])))
	k2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	dm = dl + eB
	k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	k5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[140])))
	k7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[141])))
	k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	la = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[138])))
	lb = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[139])))
	aX = dm ^ ((k4^(k5^(k6^k7))+aU)*T - (k8 ^ (k9 ^ (la ^ lb))))
	b2 = base.I32_wrap_i64(aX)
	lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[138])))
	ld = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[139])))
	le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	lf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	eC = 81985529216486895
	dn = dg - (dm ^ eC)
	aY = (k0^k1^k2^k3+aV)*T - (lc ^ ld ^ le ^ lf) ^ dn
	b3 = base.I32_wrap_i64(aY)
	lg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[140])))
	lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[141])))
	li = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	eD = dh - (dn ^ ew)
	do = eD ^ di
	eE = cs + do
	eF = dj - (eE ^ (do^S)<<(uint(cq)%64))
	dp = dk ^ eF
	eG = dl + dp
	eH = dm - (eG ^ int64(uint64(dp^S)>>(uint(cr)%64)))
	dq = dn ^ eH
	dr = dq + eD
	lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	ll = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[140])))
	ln = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[141])))
	lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	lq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[138])))
	lr = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[139])))
	aZ = dr ^ ((lk^(ll^(lm^ln))+aW)*T - (lo ^ (lp ^ (lq ^ lr))))
	b4 = base.I32_wrap_i64(aZ)
	ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[138])))
	lt = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[139])))
	lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	lv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	ds = do - (dr ^ (dq^S)<<(uint(cq)%64))
	a0 = (lg^lh^li^lj+aX)*T - (ls ^ lt ^ lu ^ lv) ^ ds
	b5 = base.I32_wrap_i64(a0)
	lw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[140])))
	lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[141])))
	ly = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	ab = 9
	ct = ds ^ eE
	lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	lB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[140])))
	lD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[141])))
	lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	lG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[138])))
	lH = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[139])))
	a1 = ct ^ ((lA^(lB^(lC^lD))+aY)*ab - (lE ^ (lF ^ (lG ^ lH))))
	b6 = base.I32_wrap_i64(a1)
	lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[138])))
	lJ = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[139])))
	lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	lL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	dt = eF + ct
	a2 = (lw^lx^ly^lz+aZ)*ab - (lI ^ lJ ^ lK ^ lL) ^ dt
	b7 = base.I32_wrap_i64(a2)
	lM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[140])))
	lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[141])))
	lO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	du = dp - (dt ^ int64(uint64(ct^S)>>(uint(cr)%64)))
	lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	lR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[140])))
	lT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[141])))
	lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	lW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[138])))
	lX = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[139])))
	a3 = du ^ ((lQ^(lR^(lS^lT))+a0)*ab - (lU ^ (lV ^ (lW ^ lX))))
	b8 = base.I32_wrap_i64(a3)
	lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[138])))
	lZ = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[139])))
	l1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	l2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	dv = du ^ eG
	a4 = (lM^lN^lO^lP+a1)*ab - (lY ^ lZ ^ l1 ^ l2) ^ dv
	b9 = base.I32_wrap_i64(a4)
	l3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[140])))
	l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[141])))
	l5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	l6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	dw = dv + eH
	l7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	l9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[140])))
	ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[141])))
	mb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	md = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[138])))
	me = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[139])))
	a5 = dw ^ ((l7^(l8^(l9^ma))+a2)*ab - (mb ^ (mc ^ (md ^ me))))
	ca = base.I32_wrap_i64(a5)
	mf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[138])))
	mg = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[139])))
	mh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	eI = dq - (dw ^ eC)
	a6 = (l3^l4^l5^l6+a3)*ab - (mf ^ mg ^ mh ^ mi) ^ eI
	cb = base.I32_wrap_i64(a6)
	mj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(r)%32))&g)+uint32(_consts[140])))
	mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(s)%32))&g)+uint32(_consts[141])))
	ml = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	mm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	mn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[139])))
	mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[138])))
	mp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[140])))
	mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[141])))
	mr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[141])))
	ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[140])))
	mt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(q)%32))&g)+uint32(_consts[138])))
	mu = *(*int64)(unsafe.Add(a, uint32(cb&e<<(uint(c)%32))+uint32(_consts[139])))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dx = a6
	dy = eI
	eJ = dv
	eK = ds
	dz = (mn^(mo^(mp^mq))+a4)*ab - (mr ^ (ms ^ (mt ^ mu)))
	eL = dr
	eM = dt
	eN = ct
	eO = du
	eP = dw
	eQ = mj ^ mk ^ ml ^ mm + a5
	dR = e2 & 1
	for {
		C--
		if C < 0 {
			C = base.StepsOut(m, C)
		}
		eR = eQ * 9
		if dR&1 != 0 {
			eS = eL - (dy ^ -6510615555426900571)
			dA = eS ^ eK
			eT = eN + dA
			cu = -1
			eU = 19
			eV = eM - (eT ^ (dA^cu)<<(uint(eU)%64))
			dB = eV ^ eO
			eW = dB + eJ
			eX = 23
			eY = eP - (eW ^ int64(uint64(dB^cu)>>(uint(eX)%64)))
			dC = dy ^ eY
			dD = dC + eS
			a7 = dz ^ dD
			cc = base.I32_wrap_i64(a7)
			G = 13
			t = 2040
			mv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[138])))
			k = 255
			i = 3
			mw = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[139])))
			U = 32
			mx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
			V = 48
			my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
			dE = dA - (dD ^ (dC^cu)<<(uint(eU)%64))
			a8 = eR - (mv ^ mw ^ mx ^ my) ^ dE
			cd = base.I32_wrap_i64(a8)
			H = 21
			mz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[140])))
			I = 5
			mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[141])))
			W = 40
			mB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
			X = 56
			mC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
			ac = 9
			cv = dE ^ eT
			mD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
			mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
			mF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[140])))
			mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[141])))
			mH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
			mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
			mJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[138])))
			mK = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[139])))
			a9 = cv ^ ((mD^(mE^(mF^mG))+dx)*ac - (mH ^ (mI ^ (mJ ^ mK))))
			ce = base.I32_wrap_i64(a9)
			mL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[138])))
			mM = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[139])))
			mN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
			mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
			dF = cv + eV
			ba = (mz^mA^mB^mC+a7)*ac - (mL ^ mM ^ mN ^ mO) ^ dF
			cf = base.I32_wrap_i64(ba)
			mP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[140])))
			mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[141])))
			mR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
			mS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
			dG = dB - (dF ^ int64(uint64(cv^cu)>>(uint(eX)%64)))
			mT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
			mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
			mV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[140])))
			mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[141])))
			mX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
			mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
			mZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[138])))
			m0 = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[139])))
			bb = dG ^ ((mT^(mU^(mV^mW))+a8)*ac - (mX ^ (mY ^ (mZ ^ m0))))
			cg = base.I32_wrap_i64(bb)
			m1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[138])))
			m2 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[139])))
			m3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
			m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
			dH = eW ^ dG
			bc = (mP^mQ^mR^mS+a9)*ac - (m1 ^ m2 ^ m3 ^ m4) ^ dH
			ch = base.I32_wrap_i64(bc)
			m5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[140])))
			m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[141])))
			m7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
			m8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
			dI = dH + eY
			m9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
			na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
			nb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[140])))
			nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[141])))
			nd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
			ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
			nf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[138])))
			ng = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[139])))
			bd = dI ^ ((m9^(na^(nb^nc))+ba)*ac - (nd ^ (ne ^ (nf ^ ng))))
			ci = base.I32_wrap_i64(bd)
			nh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[138])))
			ni = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[139])))
			nj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
			nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
			eZ = dC - (dI ^ 81985529216486895)
			be = (m5^m6^m7^m8+bb)*ac - (nh ^ ni ^ nj ^ nk) ^ eZ
			cj = base.I32_wrap_i64(be)
			nl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(H)%32))&t)+uint32(_consts[140])))
			nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(I)%32))&t)+uint32(_consts[141])))
			nn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
			no = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
			np = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[139])))
			nq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[138])))
			nr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[140])))
			ns = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[141])))
			nt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[141])))
			nu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[140])))
			nv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(G)%32))&t)+uint32(_consts[138])))
			nw = *(*int64)(unsafe.Add(a, uint32(cj&k<<(uint(i)%32))+uint32(_consts[139])))
			dx = be
			dy = eZ
			eJ = dH
			eK = dE
			dz = (np^(nq^(nr^ns))+bc)*ac - (nt ^ (nu ^ (nv ^ nw)))
			eL = dD
			eM = dF
			eN = cv
			eO = dG
			eP = dI
			eQ = nl ^ nm ^ nn ^ no + bd
			dR = 0
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dz + db
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx - dc
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR ^ da
	m.StepsLeft = C
	return
}
func Fn9548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, gv, c, gw, gx, gy, gz, cy, D, gA, gB, by, gC, d, a1, gD int32
	var au, gE, bz, gF, gG, gH, a2, gI, a3, gJ, gK, gL, gM, cz, gN, gO int32
	var gP, gQ, gR, gS, gT, bA, S, gU, gV, gW, gX, gY, gZ, g0, j, a4 int32
	var g1, g2, g3, g4, g5, cA, cB, cC, g6, g7, cD, g8, x, cE, av, g9 int32
	var a5, cF, cG, cH, cI, cJ, cK, aw, ha, ah, cL, cM, cN, bB, hb, cO int32
	var hc, hd, ax, ay, I, cP, cQ, az, he, hf, hg, hh, hi, ai, hj, aj int32
	var cR, cS, cT, cU, bC, hk, hl, hm, hn, ho, aA, hp, hq, hr, cV, cW int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, T, hB, hC, hD, hE, hF, hG int32
	var hH, k, a6, hI, hJ, hK, U, hL, hM, hN, hO, hP, hQ, hR, hS, cX int32
	var cY, hT, hU, r, hV, cZ, a7, c0, hW, hX, bD, bE, hY, c1, bF, c2 int32
	var a8, a9, hZ, c3, h0, h1, c4, bG, c5, bH, c6, bI, h2, h3, h4, h5 int32
	var h6, h7, l, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, n, ba, is, it, iu, g, bJ, iv, bK, iw int32
	var ix, iy, bL, c7, iz, ak, aB, c8, c9, iA, da, iB, iC, iD, iE, db int32
	var iF, iG, C, iH, dc, iI, dd, iJ, i, iK, iL, de, V, iM, iN, df int32
	var iO, iP, dg, iQ, dh, iR, iS, iT, iU, iV, di, iW, dj, iX, iY, iZ int32
	var i0, i1, bM, i2, i3, i4, s, i5, i6, i7, i8, i9, ja, jb, bb, jc int32
	var dk, jd, je, dl, jf, jg, dm, jh, ji, jj, jk, jl, jm, dn, jn, jo int32
	var jp, jq, do, jr, dp, js, dq, jt, ju, jv, jw, J, jx, jy, jz, dr int32
	var jA, jB, jC, jD, jE, jF, ds, jG, dt, jH, du, jI, dv, jJ, dw, jK int32
	var jL, jM, jN, bN, dx, dy, dz, jO, jP, dA, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, dB, j4, j5, j6, j7, j8, j9, ka int32
	var dC, dD, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, dE, dF int32
	var kn, dG, ko, kp, kq, dH, dI, kr, dJ, ks, kt, ku, dK, kv, kw, kx int32
	var dL, dM, ky, kz, kA, kB, kC, kD, kE, kF, dN, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, bO, kP, kQ, kR, kS, kT, kU, kV, kW, dO, kX, kY int32
	var kZ, k0, k1, k2, k3, aC, k4, e, dP, k5, aD, k6, k7, k8, dQ, bP int32
	var k9, la, lb, lc, bc, ld, le, lf, lg, dR, lh, li, lj, lk, ll, lm int32
	var ln, lo, W, lp, lq, lr, ls, lt, lu, lv, bQ, lw, lx, ly, lz, dS int32
	var aE, lA, bd, dT, dU, dV, dW, dX, dY, aF, lB, al, dZ, d0, d1, bR int32
	var lC, d2, lD, lE, aG, aH, K, d3, d4, aI, lF, lG, lH, lI, lJ, am int32
	var lK, an, d5, d6, d7, d8, bS, lL, lM, lN, lO, lP, aJ, lQ, lR, lS int32
	var d9, ea, lT, lU, lV, lW, lX, lY, lZ, l4, l5, X, l6, l7, l8, l9 int32
	var ma, mb, mc, bT, md, me, ao, mf, mg, mh, mi, mj, mk, ml, mm, eb int32
	var ec, mn, mo, ed, t, mp, ee, be, ef, mq, mr, bU, bV, ms, eg, bW int32
	var eh, bf, bg, mt, ei, mu, mv, ej, bX, ek, bY, el, bZ, mw, mx, my int32
	var mz, mA, mB, b0, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, mQ, b1, mR, mS, b2, mT, b3, mU, mV, mW, b4, em, mX, G int32
	var E, u, mY, mZ, m0, en, m1, m2, bh, m3, m4, eo, b5, ep, m5, m6 int32
	var m7, eq, m8, m9, F, na, er, nb, b6, nc, nd, ne, nf, ng, nh, A int32
	var aK, es, ni, et, nj, nk, nl, nm, nn, no, np, nq, nr, ns, eu, nt int32
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, v, nH, nI int32
	var nJ, nK, nL, nM, bi, nN, nO, nP, nQ, nR, ev, nS, nT, nU, nV, nW int32
	var ew, nX, nY, nZ, n0, ex, n1, n2, n3, n4, L, n5, n6, n7, ey, n8 int32
	var n9, oa, ob, ez, oc, od, oe, of, og, oh, eA, oi, oj, ok, ol, om int32
	var on, eB, eC, oo, eD, op, oq, or, eE, eF, os, eG, ot, ou, ov, ow int32
	var ox, bj, oy, oz, oA, oB, eH, bk, oC, oD, oE, oF, eI, oG, oH, eJ int32
	var oI, oJ, oK, bl, oL, oM, oN, eK, eL, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, b7, o6, o7, o8, o9 int32
	var pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var N, pq, b8, eM, pr, ps, pt, b9, eN, pu, o, q, f, pv, pw, px int32
	var py, pz, aL, pA, bm, eO, eP, eQ, eR, eS, eT, aM, pB, ap, eU, eV int32
	var eW, ca, pC, eX, pD, pE, aN, aO, O, eY, eZ, aP, pF, pG, pH, pI int32
	var pJ, aq, pK, ar, e0, e1, e2, e3, cb, pL, pM, pN, pO, pP, pQ, pR int32
	var pS, pT, e4, e5, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, e6 int32
	var cc, p5, cd, as, p6, e7, e8, p7, p8, e9, p9, qa, qb, qc, aQ, qd int32
	var qe, qf, qg, qh, fa, qi, qj, qk, ql, fb, qm, qn, qo, qp, ce, bn int32
	var qq, qr, fc, qs, fd, qt, qu, qv, qw, qx, qy, qz, qA, qB, bo, cf int32
	var y, aR, H, aS, aT, qC, w, fe, qD, qE, qF, ff, qG, qH, qI, cg int32
	var qJ, qK, qL, qM, qN, qO, qP, qQ, fg, ch, qR, fh, bp, qS, fi, ci int32
	var fj, fk, qT, fl, fm, fn, fo, qU, fp, qV, qW, qX, fq, qY, qZ, q0 int32
	var q1, q2, q3, q4, q5, q6, fr, q7, fs, q8, q9, bq, cj, ra, rb, aU int32
	var rc, rd, ft, re, rf, rg, rh, ri, rj, rk, rl, fu, aV, rm, rn, fv int32
	var ro, rp, rq, ck, br, rr, B, fw, rs, rt, ru, rv, fx, fy, rw, rx int32
	var ry, rz, rA, rB, rC, rD, rE, rF, fz, fA, rG, fB, rH, rI, rJ, rK int32
	var aW, rL, rM, rN, rO, rP, aX, rQ, fC, rR, rS, fD, rT, rU, rV, rW int32
	var rX, rY, rZ, r0, fE, r1, r2, fF, r3, r4, r5, r6, r7, r8, r9, sa int32
	var sb, sc, sd, bs, cl, at, se, p, sf, cm, sg, sh, si, fG, sj, fH int32
	var sk, sl, sm, sn, so, sp, sq, sr, fI, ss, st, su, sv, sw, sx, sy int32
	var sz, fJ, sA, sB, sC, sD, fK, sE, sF, fL, sG, P, sH, sI, sJ, sK int32
	var sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, fM int32
	var s0, s1, s2, s3, s4, s5, fN, fO, s6, fP, s7, s8, s9, fQ, fR, ta int32
	var fS, tb, tc, td, te, tf, tg, th, fT, ti, tj, tk, tl, fU, bt, tm int32
	var tn, to, tp, fV, tq, tr, fW, ts, tt, tu, bu, tv, tw, tx, ty, tz int32
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, cn, tN, tO int32
	var tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, fX int32
	var fY, t4, t5, t6, t7, t8, t9, fZ, f0, ua, ub, uc, ud, ue, uf, ug int32
	var uh, f1, ui, uj, uk, ul, um, f2, f3, un, uo, co, up, uq, ur, us int32
	var bv, f4, ut, uu, f5, f6, uv, f7, f8, cp, aY, aZ, cq, a0, cr, uw int32
	var ux, uy, f9, uz, uA, uB, h, cs, uC, uD, uE, uF, uG, uH, uI, uJ int32
	var uK, ga, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, gb, gc, gd int32
	var ge, Y, uW, uX, uY, uZ, u0, u1, u2, u3, gf, gg, u4, u5, ct, u6 int32
	var u7, u8, u9, va, vb, bw, vc, vd, ve, gh, vf, vg, vh, gi, vi, vj int32
	var vk, vl, vm, vn, vo, gj, gk, vp, vq, vr, vs, vt, vu, vv, vw, vx int32
	var vy, vz, vA, vB, gl, vC, vD, vE, Z, aa, ab, ac, ad, gm, cu, vF int32
	var vG, vH, vI, gn, vJ, vK, cv, vL, vM, vN, vO, bx, cw, vP, cx, vQ int32
	var gp, gq, z int32
	var Q, gr, vR, vS, vT, vU, ae, vV, vW, af, vX, vY, vZ, v0, v1, v2 int64
	var v3, v4, v5, ag, gs, v6, v7, gt, v8, v9, wa, wb, wc, wd, we, wf int64
	var wg, wh, wi, wj, gu, wk, wl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gE, gG, gP, gS, g2, g4, hl, hx, hz, hJ, hQ, hT, hW, id, ii
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ik, it, iw, iD, iO, iR, iU, iX, i0, i3, i8, jh, jt, jv, jA, jC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jK, jQ, jY, j1, j9, kf, kl, kp, kt, kz, kD, kG, kK, kN, kP, kS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kV, kX, kZ, k2, k6, la, lk, lm, lw, ly, lM, lY, l4, md, mk, mn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mq, mD, mH, mJ, mR, mU, m1, m8, nl, np, nr, nv, nx, nB, nD, nJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n3, n8, oe, og, oj, om, oq, ou, oy, oE, oO, oQ, oT, oX, oZ, o3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pa, pc, pg, pi, pk, pm, po, pr, py, pL, pN, pQ, pY, p0, p3, p9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qd, qf, qi, qk, qq, qD, q0, q2, q5, rf, rh, rk, rB, rD, rI, rL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rV, rX, r1, r5, r7, sh, sm, so, ss, su, sw, sA, sC, sE, sJ, sN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sP, sS, sW, s2, s4, s8, tc, te, ti, to, tz, tE, tG, tK, tR, tT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tX, tZ, t1, t8, uc, ue, ui, ur, ut, uF, uH, uL, uO, uX, uZ, u4
	_, _, _, _, _, _, _, _, _ = va, vd, vp, vr, vu, vy, vF, vJ, vL
	R = 0
	gv = m.G0
	c = gv - 432
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = 0
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if gw&1 != 0 {
		goto at
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = cy
	D = -1
	if l1 == cy {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn4566(m, l0+80)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if by&32 != 0 {
		goto aw
	}
	if by&64 != 0 {
		goto ax
	}
	pq = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if pq != 0 {
		z = D
		goto c
	}
	if by&8 != 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if b8 == 0 {
		goto y
	}
	eM = 0
	m.StepsLeft = b - 1
	pr = Fn3139(m, b8, eM, eM)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	o = b8
	q = R
ay:
	m.StepsLeft = b - 1
	f = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	if f == 0 {
		goto az
	}
	if l1 != 0 {
		goto aA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cc = 0
	if base.B2i32(e6 == cc)|base.B2i32(o == cc) == cc {
		goto aB
	}
aC:
	cd = 0
	m.StepsLeft = b - 1
	as = Fn9567(m, cd, cd, cd)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e7
	m.StepsLeft = b - 1
	e8 = Fn3130(m, f, as+16, e7)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e8
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e8 != p8 {
		aQ = as
		goto z
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if e9&64 != 0 {
		goto i
	}
	if e9&128 == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn10608(m, as)
	a = m.M
	b = m.StepsLeft
i:
	qo = *(*int32)(unsafe.Add(a, uint32(f)+104))
	m.StepsLeft = b - 1
	Fn4568(m, l0+36, 5377)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if ce != 0 {
		goto aE
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if qu == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	qv = Fn1917(m)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = qv
	m.StepsLeft = b - 1
	Fn1909(m, c+344, l0+208, c+356)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn1918(m, qy)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
A:
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bo = qB
	cf = qA * 24
	y = R
	aR = R
	H = R
	aS = R
	aT = R
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf != 0 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if qS&1 != 0 {
		goto aH
	}
	ci = bp
aI:
	fj = 0
	fk = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fk != 0 {
		goto aJ
	}
	fl = fj
aK:
	fm = ci + aS + fl
	fn = fm + 18
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = fn
	switch fn&255 - 10 {
	case 0, 3:
		goto aL
	default:
		fo = fj
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+414)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+410)) = H | 65536
	qU = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(qU)
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = aR
	if aT&1 != 0 {
		goto aN
	}
	fp = 0
aO:
	*(*uint8)(unsafe.Add(a, uint32(c)+409)) = uint8(fp)
	m.StepsLeft = b - 1
	qV = Fn3130(m, f, c+400, 18)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	if qV == 18 {
		goto aP
	}
aQ:
	if q != 0 {
		goto aR
	}
aS:
	m.StepsLeft = b - 1
	q2 = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = q4 + 16
	m.StepsLeft = b - 1
	q5 = Fn4445(m, l3, 0, 8709695, c+192)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
e:
	if y == 0 {
		goto aT
	}
	cv = y
B:
	m.StepsLeft = b - 1
	vL = Fn3120(m, cv, 3)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
aT:
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bx = vO
	cw = vN * 24
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cw == 0 {
		goto f
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(bx+8))))
	if vP == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bx)))
	vQ = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	if vQ == 0 {
		goto C
	}
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(cx)+60)) = gp
	*(*int32)(unsafe.Add(a, uint32(cx)+68)) = gp
C:
	gq = 24
	bx = bx + gq
	cw = cw - gq
	goto aU
c:
	m.G0 = c + 432
	m.StepsLeft = b
	return z
f:
	z = -1
	goto c
at:
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = gx + 16
	m.StepsLeft = b - 1
	gy = Fn4445(m, l3, 0, 8712685, c+304)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
au:
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if gA == 0 {
		z = D
		goto c
	}
	goto av
aw:
	gC = m.G0
	d = gC - 336
	m.G0 = d
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = Q
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+262)) = Q
	gD = m.G0
	au = gD - 16
	m.G0 = au
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = Q
	gr = 1000000000
	m.StepsLeft = b - 1
	gE = Fn10427(m, a1, gr, au+8)
	a = m.M
	b = m.StepsLeft
	vR = *(*int64)(unsafe.Add(a, uint32(au)+8))
	vS = base.I64_div_u_s(vR, gr)
	m.G0 = au + 16
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if bz&256 != 0 {
		goto aV
	}
	if bz&128 != 0 {
		goto aW
	}
	a2 = base.I32_wrap_i64(vS)
	if bz&1 != 0 {
		goto D
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gI == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a3 = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if a3 == 0 {
		goto aX
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	gN = Fn3130(m, a3, gM, cz)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN != cz {
		goto aY
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	S = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(S))) = 94489280513
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+31)) = uint8(gV)
	vT = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = vT
	vU = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(S)+23)) = vU
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if gW&128 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	gZ = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	j = gZ
a0:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 1881195675648
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = ae
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = a4
	*(*int64)(unsafe.Add(a, uint32(j)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = a4
	*(*int64)(unsafe.Add(a, uint32(j)+76)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(j)+98)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = a4
	g1 = 130
	*(*uint16)(unsafe.Add(a, uint32(j)+106)) = uint16(g1)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = j
	m.StepsLeft = b - 1
	g2 = Fn4537(m, l0+36, S, d+232)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cA = bA
a1:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cB != 0 {
		goto a2
	}
	x = l0
a3:
	cE = 0
	if base.B2i32(l1 == cE)|l2 == cE {
		goto a4
	}
	m.StepsLeft = b - 1
	U = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if U == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	hO = Fn3130(m, U, 11692672, 60)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO != 60 {
		goto a6
	}
	m.StepsLeft = b - 1
	r = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+30)) = uint8(cZ)
	vX = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = vX
	vY = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(r)+22)) = vY
	a7 = x + 36
	if l2 == cZ {
		goto a7
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if in&128 != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	iq = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	n = iq
a9:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 60
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = ag
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = ag
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = ba
	*(*int64)(unsafe.Add(a, uint32(n)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = ba
	*(*int64)(unsafe.Add(a, uint32(n)+76)) = ag
	*(*int64)(unsafe.Add(a, uint32(n)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(n)+98)) = ag
	*(*int64)(unsafe.Add(a, uint32(n)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = ba
	is = 130
	*(*uint16)(unsafe.Add(a, uint32(n)+106)) = uint16(is)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = n
	m.StepsLeft = b - 1
	it = Fn4537(m, a7, r, d+232)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	g = x
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if bJ == 0 {
		goto E
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+236)))
	if iv&8 != 0 {
		goto E
	}
	bK = 0
	m.StepsLeft = b - 1
	iw = Fn3139(m, bJ, bK, bK)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	ak = bJ
	aB = bK
ba:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = c8
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = d + 220
	m.StepsLeft = b - 1
	c9 = Fn3022(m, c8)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = c9
	if c9 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	da = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = da
	if da == 0 {
		goto bb
	}
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+236)) = gs
	db = 0
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = db
	*(*int64)(unsafe.Add(a, uint32(d)+244)) = gs
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 101010256
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+236)))
	if iF&128 != 0 {
		goto G
	}
	iG = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if iG != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 3
G:
	C = d + 200
	m.StepsLeft = b - 1
	Fn4569(m, g+36, 5252, C)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	dc = g + 208
	m.StepsLeft = b - 1
	Fn9549(m, dc)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if dd == 0 {
		goto bc
	}
	dv = dd
bd:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dv
	dw = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jJ + dw
	m.StepsLeft = b - 1
	jK = Fn4445(m, l3, 4096, 8459411, d+dw)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	m.StepsLeft = b - 1
	Fn4930(m, jM)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
be:
	kR = *(*int32)(unsafe.Add(a, uint32(d)+204))
	m.StepsLeft = b - 1
	kS = Fn3120(m, kR, 3)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
p:
	kU = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	kV = Fn3120(m, kU, 3)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dO = -1
	if aB == 0 {
		aC = dO
		goto k
	}
	m.StepsLeft = b - 1
	kX = Fn3120(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	aC = dO
k:
	m.G0 = d + 336
	z = aC
	goto c
d:
	aC = -1
	goto k
aV:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = gF + 16
	m.StepsLeft = b - 1
	gG = Fn4445(m, l3, 0, 8712685, d+192)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto d
aW:
	g = l0
	goto j
D:
	m.StepsLeft = b - 1
	g4 = Fn4561(m, l0+36, 8402490, 15)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cA = R
	goto a1
aX:
	m.StepsLeft = b - 1
	gK = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gK
	goto d
aY:
	m.StepsLeft = b - 1
	gP = Fn3120(m, a3, 3)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = gR + 16
	m.StepsLeft = b - 1
	gS = Fn4445(m, l3, 0, 8711133, d+176)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto d
aZ:
	m.StepsLeft = b - 1
	gX = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	j = gX
	goto a0
a2:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cD = Fn9375(m, cC+16, g6, g7, cB, l3)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if cD == 0 {
		goto d
	}
	x = cD
	goto a3
a4:
	av = l1 + 16
	g9 = 11692736
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cF = 18
	if uint32(a5) < uint32(cF) {
		goto bf
	}
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[148]))))
	cI = base.I32_extend8_s(cH)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[7]))))
	cK = base.I32_extend8_s(cJ)
	m.StepsLeft = b - 1
	aw = Fn10582(m, av, cK, a5)
	a = m.M
	b = m.StepsLeft
	if cH != cJ {
		goto bg
	}
	ah = 0
bh:
	if uint32(aw) < uint32(ah) {
		goto bi
	}
	cL = ah
bj:
	if aw != 0 {
		goto bk
	}
	cM = ah
bl:
	if ah != 0 {
		goto bm
	}
	cN = aw
bn:
	bB = av + a5 - cF
	hb = 11692753
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[7]))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[148]))))
	ax = aw
	ay = ah
	I = cN
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = 0
	if base.B2i32(I == cP)|base.B2i32(uint32(bB) < uint32(I)) != 0 {
		cU = cP
		goto H
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(I+17))))
	if base.B2i32(cQ != hc)&base.B2i32(cQ != hd) == 0 {
		goto bp
	}
bq:
	if ax == I {
		goto br
	}
	ai = ax
bs:
	if ay == I {
		goto bt
	}
	aj = ay
bu:
	if uint32(ai) < uint32(aj) {
		goto bv
	}
	cR = aj
bw:
	if ai != 0 {
		goto bx
	}
	cS = aj
by:
	if aj != 0 {
		goto bz
	}
	cT = ai
bA:
	ax = ai
	ay = aj
	I = cT
	goto bo
I:
	if bC == 0 {
		goto bB
	}
	hn = int32(*(*uint16)(unsafe.Add(a, _consts[150])))
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(hn)
	ho = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = ho
	m.StepsLeft = b - 1
	aA = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if aA == 0 {
		goto bC
	}
	cV = bC - av
	cW = cV + 18
	m.StepsLeft = b - 1
	hs = Fn3130(m, aA, av, cW)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == cW {
		goto bD
	}
bE:
	hw = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = hw + 16
	m.StepsLeft = b - 1
	hx = Fn4445(m, l3, 0, 8710494, d+160)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hz = Fn3120(m, aA, 3)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto d
H:
	bC = cU
	goto I
bf:
	cU = 0
	goto H
bg:
	m.StepsLeft = b - 1
	ha = Fn10582(m, av, cI, a5)
	a = m.M
	b = m.StepsLeft
	ah = ha
	goto bh
bi:
	cL = aw
	goto bj
bk:
	cM = cL
	goto bl
bm:
	cN = cM
	goto bn
bF:
	bC = I
	goto I
bp:
	az = 1
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hb) <= uint32(g9+az) {
		goto bF
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[147]))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[7]))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(az+I))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[7]))))
	if hf == hh {
		az = az + 1
		goto bG
	}
	goto bq
br:
	m.StepsLeft = b - 1
	hi = Fn10582(m, ax+1, cK, bB-ax)
	a = m.M
	b = m.StepsLeft
	ai = hi
	goto bs
bt:
	m.StepsLeft = b - 1
	hj = Fn10582(m, ay+1, cI, bB-ay)
	a = m.M
	b = m.StepsLeft
	aj = hj
	goto bu
bv:
	cR = ai
	goto bw
bx:
	cS = cR
	goto by
bz:
	cT = cS
	goto bA
bB:
	hk = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = hk + 16
	m.StepsLeft = b - 1
	hl = Fn4445(m, l3, 0, 8710555, d+144)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto d
bC:
	m.StepsLeft = b - 1
	hq = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hq
	goto d
bH:
	m.StepsLeft = b - 1
	T = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(T))) = 94489280513
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+30)) = uint8(hC)
	vV = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(T)+22)) = vV
	vW = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = vW
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if hD&128 != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	hG = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	k = hG
bJ:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 1881195675648
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(k))) = cV + 23
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = af
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = a6
	*(*int64)(unsafe.Add(a, uint32(k)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = a6
	*(*int64)(unsafe.Add(a, uint32(k)+76)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(k)+98)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = a6
	hI = 130
	*(*uint16)(unsafe.Add(a, uint32(k)+106)) = uint16(hI)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = k
	m.StepsLeft = b - 1
	hJ = Fn4537(m, x+36, T, d+232)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	g = x
	goto j
bD:
	m.StepsLeft = b - 1
	hu = Fn3130(m, aA, d+224, 5)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu == 5 {
		goto bH
	}
	goto bE
bI:
	m.StepsLeft = b - 1
	hE = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	k = hE
	goto bJ
a5:
	m.StepsLeft = b - 1
	hM = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hM
	goto d
a6:
	m.StepsLeft = b - 1
	hQ = Fn3120(m, U, 3)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(x)))
	if l1 != 0 {
		goto bK
	}
	cX = 8719843
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = cX
	if l1 != 0 {
		goto bM
	}
	cY = 8540745
bN:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = cY
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = hS + 16
	m.StepsLeft = b - 1
	hT = Fn4445(m, l3, 0, 8592900, d+128)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto d
bK:
	cX = 8724185
	goto bL
bM:
	cY = 8539484
	goto bN
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if c0 == 0 {
		goto bO
	}
	bD = c0
bP:
	bE = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bE+(hY|bD)<<2)))
	if c1 == -1 {
		goto J
	}
	bF = c1 + bE
	c2 = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if c2 == r {
		bH = bF
		goto K
	}
	a8 = bF
	a9 = c2
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if base.B2i32(a9 == 0)|base.B2i32(hZ != bD) != 0 {
		goto L
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c3 != h0 {
		goto L
	}
	m.StepsLeft = b - 1
	h1 = Fn10583(m, a9+16, r+16, c3)
	a = m.M
	b = m.StepsLeft
	if h1 == 0 {
		bH = a8
		goto K
	}
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if c4 == -1 {
		goto J
	}
	bG = c4 + bE
	c5 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if c5 != r {
		a8 = bG
		a9 = c5
		goto bQ
	}
	bH = bG
K:
	c6 = bH
bR:
	if c6 == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	ik = Fn3120(m, U, 3)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	g = x
	goto j
bO:
	m.StepsLeft = b - 1
	hW = Fn4485(m, r)
	a = m.M
	b = m.StepsLeft
	hX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bD = hX
	goto bP
J:
	c6 = 0
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 0
	m.StepsLeft = b - 1
	bI = Fn4536(m, a7, r, d+232)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if bI != 0 {
		goto bT
	}
bU:
	m.StepsLeft = b - 1
	id = Fn3120(m, U, 3)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ih + 16
	m.StepsLeft = b - 1
	ii = Fn4445(m, l3, 0, 8711574, d+112)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto d
bT:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if h3&128 != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	h6 = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	l = h6
bW:
	*(*int32)(unsafe.Add(a, uint32(bI))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 60
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	vZ = *(*int64)(unsafe.Add(a, uint32(d)+304))
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(d)+312))
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(d)+320))
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = v1
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = h8
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = r
	v2 = *(*int64)(unsafe.Add(a, uint32(d)+288))
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = v2
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = h9
	*(*int64)(unsafe.Add(a, uint32(l)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = 0
	ia = 130
	*(*uint16)(unsafe.Add(a, uint32(l)+106)) = uint16(ia)
	v3 = *(*int64)(unsafe.Add(a, uint32(d)+272))
	*(*int64)(unsafe.Add(a, uint32(l)+76)) = v3
	ib = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = ib
	v4 = *(*int64)(unsafe.Add(a, uint32(d)+256))
	*(*int64)(unsafe.Add(a, uint32(l)+92)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(d)+262))
	*(*int64)(unsafe.Add(a, uint32(l)+98)) = v5
	ic = *(*int32)(unsafe.Add(a, uint32(bI)))
	if ic != 0 {
		g = x
		goto j
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	h4 = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	l = h4
	goto bW
a8:
	m.StepsLeft = b - 1
	io = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	n = io
	goto a9
E:
	iy = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = 0
	m.StepsLeft = b - 1
	c7 = Fn3160(m, iy+16, 8608286, bL, bL, bL)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	ak = c7
	aB = base.B2i32(c7 != 0)
	goto ba
F:
	if aB != 0 {
		goto bX
	}
bY:
	k1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k1 + 16
	m.StepsLeft = b - 1
	k2 = Fn4445(m, l3, 4096, 8555396, d)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto d
bb:
	iC = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	iD = Fn3120(m, iC, 3)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto F
bZ:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(bN)
	dx = int32(uint32(bN) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+241)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(d)+243)) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(d)+204))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+104))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+200))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = jP
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = dz
	dA = 0
	m.StepsLeft = b - 1
	jQ = Fn3139(m, dy, dA, dA)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)+204))
	jT = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	jU = Fn3146(m, jS, jT, -1, d+224)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU == 0 {
		goto b0
	}
b1:
	jX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = jX + 16
	m.StepsLeft = b - 1
	jY = Fn4445(m, l3, 4096, 8392168, d+96)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto be
bc:
	iJ = m.G0
	i = iJ - 144
	m.G0 = i
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+236)))
	if iK&128 != 0 {
		goto b2
	}
b3:
	de = 0
	base.MemoryFill(m, i+24, de, int32(112))
	m.StepsLeft = b - 1
	V = Fn3022(m, de)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if V == 0 {
		goto b4
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)+104))
	dh = 0
	m.StepsLeft = b - 1
	iR = Fn3139(m, dg, dh, dh)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	iU = Fn3146(m, iT, V, iQ, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(di)+104))
	dj = 0
	m.StepsLeft = b - 1
	iX = Fn3139(m, di, dj, dj)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	i0 = Fn3146(m, iZ, V, iW, 0)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if bM != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	m.StepsLeft = b - 1
	s = Fn9393(m, g, V, i+20)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if s == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	bb = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	dk = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+130)) = uint16(dk)
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = dk
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = bb
	if bb == 0 {
		goto b8
	}
	jj = *(*int32)(unsafe.Add(a, uint32(g)+192))
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = jk
	m.StepsLeft = b - 1
	jl = Fn3130(m, bb, i+136, 8)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl == 8 {
		goto b9
	}
ca:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jp&64 != 0 {
		goto M
	}
	jq = *(*int32)(unsafe.Add(a, uint32(s)))
	do = jq - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
M:
	dp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dp == 0 {
		goto q
	}
	js = *(*int32)(unsafe.Add(a, uint32(g)))
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = js + dq
	m.StepsLeft = b - 1
	jt = Fn4445(m, dp, 0, 8456535, i+dq)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	jv = Fn3120(m, V, 3)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
N:
	du = -1
cb:
	m.G0 = i + 144
	if du != -1 {
		goto bZ
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+220))
	dv = jI
	goto bd
r:
	du = 0
	goto cb
b2:
	iL = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if iL == 0 {
		goto r
	}
	goto b3
b4:
	iN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	df = 0
	m.StepsLeft = b - 1
	iO = Fn4445(m, iN, df, 8555770, df)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto N
b5:
	i2 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	m.StepsLeft = b - 1
	i3 = Fn3130(m, V, bM+16, i2)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto b6
cc:
	J = i - 48
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 81604378624
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+35)) = uint8(jx)
	v6 = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = v6
	v7 = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = v7
	jy = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(J)+31)) = jy
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = J
	jz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = g
	dr = jz + 8
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dr
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dr
	m.StepsLeft = b - 1
	jA = Fn9395(m, i+24, C)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jC = Fn3120(m, V, 3)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jE&64 != 0 {
		goto O
	}
	jF = *(*int32)(unsafe.Add(a, uint32(s)))
	ds = jF - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
O:
	dt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dt == 0 {
		goto r
	}
	jH = *(*int32)(unsafe.Add(a, uint32(dt)))
	if jH == 0 {
		goto r
	}
	goto N
b7:
	i6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i))) = i7
	m.StepsLeft = b - 1
	i8 = Fn4445(m, i6, 0, 8458391, i)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	Fn4930(m, ja)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto q
b8:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jd&64 != 0 {
		goto P
	}
	je = *(*int32)(unsafe.Add(a, uint32(s)))
	dl = je - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dl
	if dl != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
P:
	jg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dm = 0
	m.StepsLeft = b - 1
	jh = Fn4445(m, jg, dm, 8543521, dm)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto q
b9:
	dn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	jn = Fn3130(m, bb, s+16, dn)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn == dn {
		goto cc
	}
	goto ca
cd:
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+204))
	m.StepsLeft = b - 1
	j1 = Fn3120(m, j0, 3)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9549(m, dc)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if dB != 0 {
		goto ce
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	ki = Fn3130(m, kh, d+232, 22)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if ki == 22 {
		goto Q
	}
	kk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kk + 16
	m.StepsLeft = b - 1
	kl = Fn4445(m, l3, 4096, 8392096, d+48)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto p
b0:
	jW = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if jW == dz {
		goto cd
	}
	goto b1
Q:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if dE == 0 {
		goto R
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if dF == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	kn = Fn4575(m, dF, dE)
	a = m.M
	b = m.StepsLeft
	dG = base.B2i32(kn != 0)
cg:
	if dG != 0 {
		goto R
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)+180))
	m.StepsLeft = b - 1
	kp = Fn3120(m, ko, 3)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
R:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if dH != 0 {
		goto ch
	}
ci:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+236)))
	kv = dK & 65527
	*(*uint16)(unsafe.Add(a, uint32(g)+236)) = uint16(kv)
	if dK&16 != 0 {
		goto cj
	}
	kx = *(*int32)(unsafe.Add(a, uint32(g)))
	dL = 0
	m.StepsLeft = b - 1
	dM = Fn3160(m, kx+16, 8608572, 26, dL, dL)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = dM
	if dM == 0 {
		goto ck
	}
	kF = *(*int32)(unsafe.Add(a, uint32(d)+200))
	dN = 0
	m.StepsLeft = b - 1
	kG = Fn3139(m, kF, dN, dN)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(d)+200))
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+180))
	m.StepsLeft = b - 1
	kK = Fn3146(m, kI, kJ, -1, 0)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	kN = Fn3120(m, kM, 3)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
cl:
	bO = 0
	if aB == bO {
		aC = bO
		goto k
	}
	m.StepsLeft = b - 1
	kP = Fn3120(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	aC = bO
	goto k
ce:
	j4 = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	j6 = Fn3130(m, j5, d+232, 22)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 != 22 {
		goto cm
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+224))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	kc = Fn3130(m, kb, dC+16, dD)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc == dD {
		goto Q
	}
	ke = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ke + 16
	m.StepsLeft = b - 1
	kf = Fn4445(m, l3, 4096, 8416366, d - -64)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto p
cm:
	j8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = j8 + 16
	m.StepsLeft = b - 1
	j9 = Fn4445(m, l3, 4096, 8392096, d+80)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto p
cf:
	dG = 0
	goto cg
ch:
	dI = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if dI == 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	kr = Fn4575(m, dI, dH)
	a = m.M
	b = m.StepsLeft
	dJ = base.B2i32(kr != 0)
co:
	if dJ == 0 {
		goto cp
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = 0
	goto ci
cn:
	dJ = 0
	goto co
cp:
	ks = *(*int32)(unsafe.Add(a, uint32(g)+184))
	m.StepsLeft = b - 1
	kt = Fn3120(m, ks, 3)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto cq
cj:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = kw
	goto cl
ck:
	if aB != 0 {
		goto cr
	}
cs:
	kB = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kC + 16
	m.StepsLeft = b - 1
	kD = Fn4445(m, l3, 4096, 8523917, d+32)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto d
cr:
	m.StepsLeft = b - 1
	kz = Fn3120(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto cs
bX:
	m.StepsLeft = b - 1
	kZ = Fn3120(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto bY
ax:
	k4 = m.G0
	e = k4 - 320
	m.G0 = e
	dP = 0
	base.MemoryFill(m, e+192, dP, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 438
	k5 = m.G0
	aD = k5 - 16
	m.G0 = aD
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	gt = 1000000000
	m.StepsLeft = b - 1
	k6 = Fn10427(m, dP, gt, aD+8)
	a = m.M
	b = m.StepsLeft
	v8 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	v9 = base.I64_div_u_s(v8, gt)
	m.G0 = aD + 16
	k7 = 67
	*(*uint16)(unsafe.Add(a, uint32(e)+298)) = uint16(k7)
	*(*uint32)(unsafe.Add(a, uint32(e)+196)) = uint32(v9)
	k8 = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+288)) = uint8(k8)
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = 2
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = dQ
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if bP&256 != 0 {
		goto ct
	}
	if bP&128 != 0 {
		goto l
	}
	if bP&1 != 0 {
		goto S
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lc == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bc = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = bc
	if bc == 0 {
		goto cu
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	lh = Fn3130(m, bc, lg, dR)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh != dR {
		goto cv
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = lo
	m.StepsLeft = b - 1
	W = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	lq = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+31)) = uint8(lq)
	wa = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = wa
	wb = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(W)+23)) = wb
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = W
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if lr&128 != 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	lu = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	bQ = lu
cx:
	base.MemoryCopy(m, bQ, e+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = bQ
	m.StepsLeft = b - 1
	lw = Fn4537(m, l0+36, W, e+304)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
cy:
	dS = 0
	if base.B2i32(l1 == dS)|l2 == dS {
		goto cz
	}
	m.StepsLeft = b - 1
	ao = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = ao
	if ao == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	mi = Fn3130(m, ao, 11693792, 60)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if mi != 60 {
		goto cB
	}
	ed = 60
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ed
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ed
	m.StepsLeft = b - 1
	t = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+30)) = uint8(ee)
	we = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = we
	wf = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(t)+22)) = wf
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = t
	be = l0 + 36
	if l2 == ee {
		goto cC
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mM&128 != 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	mP = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	b1 = mP
cE:
	base.MemoryCopy(m, b1, e+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = b1
	m.StepsLeft = b - 1
	mR = Fn4537(m, be, t, e+304)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
l:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if b2 == 0 {
		goto T
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if mT&8 != 0 {
		goto T
	}
	b3 = 0
	m.StepsLeft = b - 1
	mU = Fn3139(m, b2, b3, b3)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	G = b3
	E = b2
cF:
	m.StepsLeft = b - 1
	u = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if u == 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = E
	bh = l0 + 208
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if m3 != 0 {
		goto cH
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	eo = base.B2i32(m4 != 0)
cI:
	if eo == 0 {
		goto s
	}
	b5 = l0 + 36
	m.StepsLeft = b - 1
	ep = Fn4501(m, b5, 8496357, 19)
	a = m.M
	b = m.StepsLeft
	if ep != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	F = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+35)) = uint8(er)
	wg = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = wg
	wh = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = wh
	nb = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(F)+31)) = nb
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = er
	m.StepsLeft = b - 1
	b6 = Fn4536(m, b5, F, e+304)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if b6 != 0 {
		goto cK
	}
cL:
	m.StepsLeft = b - 1
	Fn4930(m, F)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nk + 16
	m.StepsLeft = b - 1
	nl = Fn4445(m, l3, 0, 8713372, e)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
cM:
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	nr = Fn3120(m, E, 3)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
b:
	N = -1
g:
	m.G0 = e + 320
	z = N
	goto c
ct:
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = k9 + 16
	m.StepsLeft = b - 1
	la = Fn4445(m, l3, 0, 8710434, e+160)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	ly = Fn4561(m, l0+36, 8402490, 15)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto cy
cu:
	m.StepsLeft = b - 1
	le = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = le
	goto b
cv:
	lj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = lj + 16
	m.StepsLeft = b - 1
	lk = Fn4445(m, l3, 0, 8710234, e+144)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lm = Fn3120(m, bc, 3)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	goto b
cw:
	m.StepsLeft = b - 1
	ls = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	bQ = ls
	goto cx
cz:
	aE = l1 + 16
	lA = 11693856
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dT = 18
	if uint32(bd) < uint32(dT) {
		goto cN
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[148]))))
	dW = base.I32_extend8_s(dV)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[7]))))
	dY = base.I32_extend8_s(dX)
	m.StepsLeft = b - 1
	aF = Fn10582(m, aE, dY, bd)
	a = m.M
	b = m.StepsLeft
	if dV != dX {
		goto cO
	}
	al = 0
cP:
	if uint32(aF) < uint32(al) {
		goto cQ
	}
	dZ = al
cR:
	if aF != 0 {
		goto cS
	}
	d0 = al
cT:
	if al != 0 {
		goto cU
	}
	d1 = aF
cV:
	bR = aE + bd - dT
	lC = 11693873
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[7]))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[148]))))
	aG = aF
	aH = al
	K = d1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = 0
	if base.B2i32(K == d3)|base.B2i32(uint32(bR) < uint32(K)) != 0 {
		d8 = d3
		goto U
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(K+17))))
	if base.B2i32(d4 != lD)&base.B2i32(d4 != lE) == 0 {
		goto cX
	}
cY:
	if aG == K {
		goto cZ
	}
	am = aG
c0:
	if aH == K {
		goto c1
	}
	an = aH
c2:
	if uint32(am) < uint32(an) {
		goto c3
	}
	d5 = an
c4:
	if am != 0 {
		goto c5
	}
	d6 = an
c6:
	if an != 0 {
		goto c7
	}
	d7 = am
c8:
	aG = am
	aH = an
	K = d7
	goto cW
V:
	if bS == 0 {
		goto c9
	}
	lO = int32(*(*uint16)(unsafe.Add(a, _consts[150])))
	*(*uint16)(unsafe.Add(a, uint32(e)+184)) = uint16(lO)
	lP = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = lP
	m.StepsLeft = b - 1
	aJ = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = aJ
	if aJ == 0 {
		goto da
	}
	d9 = bS - aE
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = d9 + 23
	ea = d9 + 18
	m.StepsLeft = b - 1
	lT = Fn3130(m, aJ, aE, ea)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT == ea {
		goto db
	}
dc:
	lX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = lX + 16
	m.StepsLeft = b - 1
	lY = Fn4445(m, l3, 0, 8710136, e+128)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l4 = Fn3120(m, aJ, 3)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	goto b
U:
	bS = d8
	goto V
cN:
	d8 = 0
	goto U
cO:
	m.StepsLeft = b - 1
	lB = Fn10582(m, aE, dW, bd)
	a = m.M
	b = m.StepsLeft
	al = lB
	goto cP
cQ:
	dZ = aF
	goto cR
cS:
	d0 = dZ
	goto cT
cU:
	d1 = d0
	goto cV
dd:
	bS = K
	goto V
cX:
	aI = 1
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(lC) <= uint32(lA+aI) {
		goto dd
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[158]))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(lF)+uint32(_consts[7]))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aI+K))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH)+uint32(_consts[7]))))
	if lG == lI {
		aI = aI + 1
		goto de
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	lJ = Fn10582(m, aG+1, dY, bR-aG)
	a = m.M
	b = m.StepsLeft
	am = lJ
	goto c0
c1:
	m.StepsLeft = b - 1
	lK = Fn10582(m, aH+1, dW, bR-aH)
	a = m.M
	b = m.StepsLeft
	an = lK
	goto c2
c3:
	d5 = am
	goto c4
c5:
	d6 = d5
	goto c6
c7:
	d7 = d6
	goto c8
c9:
	lL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = lL + 16
	m.StepsLeft = b - 1
	lM = Fn4445(m, l3, 0, 8710197, e+112)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto b
da:
	m.StepsLeft = b - 1
	lR = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = lR
	goto b
df:
	m.StepsLeft = b - 1
	X = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(X))) = 94489280513
	l7 = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+30)) = uint8(l7)
	wc = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = wc
	wd = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(X)+22)) = wd
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = X
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if l8&128 != 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	mb = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	bT = mb
dh:
	base.MemoryCopy(m, bT, e+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = bT
	m.StepsLeft = b - 1
	md = Fn4537(m, l0+36, X, e+304)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto l
db:
	m.StepsLeft = b - 1
	lV = Fn3130(m, aJ, e+180, 5)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV == 5 {
		goto df
	}
	goto dc
dg:
	m.StepsLeft = b - 1
	l9 = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	bT = l9
	goto dh
cA:
	m.StepsLeft = b - 1
	mg = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mg
	goto b
cB:
	m.StepsLeft = b - 1
	mk = Fn3120(m, ao, 3)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto di
	}
	eb = 8719843
dj:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = eb
	if l1 != 0 {
		goto dk
	}
	ec = 8540745
dl:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = ec
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = mm + 16
	m.StepsLeft = b - 1
	mn = Fn4445(m, l3, 0, 8592850, e+96)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto b
di:
	eb = 8724185
	goto dj
dk:
	ec = 8539484
	goto dl
cC:
	ef = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ef == 0 {
		goto dm
	}
	bU = ef
dn:
	bV = *(*int32)(unsafe.Add(a, uint32(be)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(be)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bV+(ms|bU)<<2)))
	if eg == -1 {
		goto W
	}
	bW = eg + bV
	eh = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	if eh == t {
		bY = bW
		goto X
	}
	bf = bW
	bg = eh
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if base.B2i32(bg == 0)|base.B2i32(mt != bU) != 0 {
		goto Y
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	mu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ei != mu {
		goto Y
	}
	m.StepsLeft = b - 1
	mv = Fn10583(m, bg+16, t+16, ei)
	a = m.M
	b = m.StepsLeft
	if mv == 0 {
		bY = bf
		goto X
	}
Y:
	ej = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if ej == -1 {
		goto W
	}
	bX = ej + bV
	ek = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if ek != t {
		bf = bX
		bg = ek
		goto do
	}
	bY = bX
X:
	el = bY
dp:
	if el == 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	mJ = Fn3120(m, ao, 3)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto l
dm:
	m.StepsLeft = b - 1
	mq = Fn4485(m, t)
	a = m.M
	b = m.StepsLeft
	mr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bU = mr
	goto dn
W:
	el = 0
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = 0
	m.StepsLeft = b - 1
	bZ = Fn4536(m, be, t, e+304)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if bZ != 0 {
		goto dr
	}
ds:
	m.StepsLeft = b - 1
	mD = Fn3120(m, ao, 3)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = mG + 16
	m.StepsLeft = b - 1
	mH = Fn4445(m, l3, 0, 8710277, e+80)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto b
dr:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mx&128 != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	mA = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	b0 = mA
du:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	base.MemoryCopy(m, b0, e+192, int32(112))
	mC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if mC != 0 {
		goto l
	}
	goto ds
dt:
	m.StepsLeft = b - 1
	my = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	b0 = my
	goto du
cD:
	m.StepsLeft = b - 1
	mN = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	b1 = mN
	goto cE
T:
	mW = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = 0
	m.StepsLeft = b - 1
	em = Fn3160(m, mW+16, 8608286, b4, b4, b4)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	G = base.B2i32(em != 0)
	E = em
	goto cF
cG:
	m.StepsLeft = b - 1
	mZ = Fn4987(m, 8555586)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mZ
	en = -1
	if G == 0 {
		N = en
		goto g
	}
	m.StepsLeft = b - 1
	m1 = Fn3120(m, E, 3)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	N = en
	goto g
s:
	eu = l0 + 36
	m.StepsLeft = b - 1
	Fn4569(m, eu, 5253, e+180)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nu != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	Fn4569(m, eu, 5254, e+180)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nA != 0 {
		goto dw
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if nF&128 != 0 {
		goto dx
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = 0
	m.StepsLeft = b - 1
	v = Fn9393(m, l0, u, e+304)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if v == 0 {
		goto dz
	}
	m.StepsLeft = b - 1
	bi = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = bi
	if bi == 0 {
		goto dA
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = nU
	m.StepsLeft = b - 1
	nV = Fn3130(m, bi, e+172, 8)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if nV == 8 {
		goto dB
	}
dC:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if nZ&64 != 0 {
		goto Z
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(v)))
	ex = n0 - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ex
	if ex != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
Z:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = n2 + 16
	m.StepsLeft = b - 1
	n3 = Fn4445(m, l3, 0, 8456476, e - -64)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
m:
	if G != 0 {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	po = Fn3120(m, u, 3)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto b
cH:
	eo = 1
	goto cI
cJ:
	m5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.StepsLeft = b - 1
	m6 = Fn9398(m, bh, m5, l3)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 == 0 {
		goto s
	}
	eq = -1
	if G == 0 {
		N = eq
		goto g
	}
	m.StepsLeft = b - 1
	m8 = Fn3120(m, E, 3)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	N = eq
	goto g
dF:
	m.StepsLeft = b - 1
	nn = Fn9398(m, bh, et, l3)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if nn == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	np = Fn4559(m, b5, F)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto cM
cK:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nd&128 != 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	ng = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	A = ng
dH:
	*(*int32)(unsafe.Add(a, uint32(b6))) = A
	aK = 0
	es = 48
	base.MemoryFill(m, A, aK, es)
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = F
	base.MemoryFill(m, A+52, aK, int32(36))
	*(*int64)(unsafe.Add(a, uint32(A)+97)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+96)) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(A)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = l0
	*(*uint8)(unsafe.Add(a, uint32(A)+105)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(A)+108)) = aK
	ni = 64
	*(*uint16)(unsafe.Add(a, uint32(A)+106)) = uint16(ni)
	et = *(*int32)(unsafe.Add(a, uint32(b6)))
	if et != 0 {
		goto dF
	}
	goto cL
dG:
	m.StepsLeft = b - 1
	ne = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	A = ne
	goto dH
dv:
	if G != 0 {
		goto dI
	}
dJ:
	m.StepsLeft = b - 1
	nx = Fn3120(m, u, 3)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto b
dI:
	m.StepsLeft = b - 1
	nv = Fn3120(m, E, 3)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto dJ
dw:
	if G != 0 {
		goto dK
	}
dL:
	m.StepsLeft = b - 1
	nD = Fn3120(m, u, 3)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	goto b
dK:
	m.StepsLeft = b - 1
	nB = Fn3120(m, E, 3)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto dL
aa:
	m.StepsLeft = b - 1
	eA = Fn4986(m, 1024, 1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oj = Fn3130(m, u, eA, 1024)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, eA)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if G != 0 {
		goto dM
	}
dN:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if eB == 0 {
		goto ab
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eC == 0 {
		goto dO
	}
	m.StepsLeft = b - 1
	oo = Fn4575(m, eC, eB)
	a = m.M
	b = m.StepsLeft
	eD = base.B2i32(oo != 0)
dP:
	if eD != 0 {
		goto ab
	}
	op = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	oq = Fn3120(m, op, 3)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if eE != 0 {
		goto dQ
	}
dR:
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	ox = ow & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(ox)
	bj = 0
	m.StepsLeft = b - 1
	oy = Fn3139(m, u, bj, bj)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if oA&16 != 0 {
		goto t
	}
	oB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = 0
	m.StepsLeft = b - 1
	bk = Fn3160(m, oB+16, 8608572, 26, eH, eH)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bk
	if bk == 0 {
		goto dS
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if eI&1048576 != 0 {
		goto dT
	}
	if eI&2097152 != 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	pi = Fn3146(m, u, bk, -1, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pk = Fn3120(m, u, 3)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	N = bj
	goto g
dx:
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if nG == 0 {
		goto aa
	}
	goto dy
dz:
	nI = *(*int32)(unsafe.Add(a, uint32(e)+304))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = nI
	m.StepsLeft = b - 1
	nJ = Fn4445(m, l3, 0, 8458331, e+16)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	nL = *(*int32)(unsafe.Add(a, uint32(e)+304))
	m.StepsLeft = b - 1
	Fn4930(m, nL)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto m
dA:
	m.StepsLeft = b - 1
	nO = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = nO
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if nQ&64 != 0 {
		goto m
	}
	nR = *(*int32)(unsafe.Add(a, uint32(v)))
	ev = nR - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ev
	if ev != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	goto m
dV:
	L = e - 48
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 81604378624
	n5 = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+35)) = uint8(n5)
	wi = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = wi
	wj = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = wj
	n6 = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(L)+31)) = n6
	*(*int64)(unsafe.Add(a, uint32(L))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = L
	n7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ey = n7 + 8
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ey
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ey
	m.StepsLeft = b - 1
	n8 = Fn9401(m, e+192, e+180)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if oa&64 != 0 {
		goto ac
	}
	ob = *(*int32)(unsafe.Add(a, uint32(v)))
	ez = ob - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
ac:
	od = *(*int32)(unsafe.Add(a, uint32(l3)))
	if od == 0 {
		goto aa
	}
	if G != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	og = Fn3120(m, u, 3)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto b
dB:
	ew = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	nX = Fn3130(m, bi, v+16, ew)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX == ew {
		goto dV
	}
	goto dC
dW:
	m.StepsLeft = b - 1
	oe = Fn3120(m, E, 3)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	goto dX
dM:
	m.StepsLeft = b - 1
	om = Fn3120(m, E, 3)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto dN
dO:
	eD = 0
	goto dP
dQ:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eF == 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	os = Fn4575(m, eF, eE)
	a = m.M
	b = m.StepsLeft
	eG = base.B2i32(os != 0)
dZ:
	if eG == 0 {
		goto d0
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto dR
dY:
	eG = 0
	goto dZ
d0:
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	ou = Fn3120(m, ot, 3)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	goto d1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	N = bj
	goto g
dS:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	oD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = oD + 16
	m.StepsLeft = b - 1
	oE = Fn4445(m, l3, 0, 8523917, e+32)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	goto b
dT:
	m.StepsLeft = b - 1
	oG = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = oG
	eJ = e + 304
	m.StepsLeft = b - 1
	Fn721(m, eJ, 8400776, 6, 31)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(oJ)+64)))
	m.StepsLeft = b - 1
	bl = Fn1381(m, 8540562, eJ, oK&1)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(e)+304))
	m.StepsLeft = b - 1
	Fn4565(m, oM)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if bl == 0 {
		goto d2
	}
	m.StepsLeft = b - 1
	Fn1387(m, eK+24, bl)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	oX = Fn3146(m, u, oW, -1, 0)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oZ = Fn1388(m, bl)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1389(m, bl)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	o3 = Fn3120(m, o2, 3)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto t
d2:
	eL = -1
	m.StepsLeft = b - 1
	oO = Fn3146(m, u, eK, eL, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oQ = Fn3120(m, u, 3)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = oS + 16
	m.StepsLeft = b - 1
	oT = Fn4445(m, l3, 4096, 8608328, e+48)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	N = eL
	goto g
dU:
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+64)))
	m.StepsLeft = b - 1
	b7 = Fn1381(m, 8435277, 0, o5&1)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1387(m, o7+24, b7)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	pa = Fn3146(m, u, o9, -1, 0)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pc = Fn1388(m, b7)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1389(m, b7)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	pg = Fn3120(m, pf, 3)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto t
dD:
	m.StepsLeft = b - 1
	pm = Fn3120(m, E, 3)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto dE
y:
	pt = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = 0
	m.StepsLeft = b - 1
	eN = Fn3160(m, pt+16, 8608286, b9, b9, b9)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	o = eN
	q = base.B2i32(eN != 0)
	goto ay
az:
	m.StepsLeft = b - 1
	pw = Fn4987(m, 8555586)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = pw
	if q == 0 {
		z = D
		goto c
	}
	m.StepsLeft = b - 1
	py = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	z = D
	goto c
d3:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e4 + 23
	goto i
aA:
	aL = l1 + 16
	pA = 11700432
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eO = 18
	if uint32(bm) < uint32(eO) {
		goto d4
	}
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[148]))))
	eR = base.I32_extend8_s(eQ)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[7]))))
	eT = base.I32_extend8_s(eS)
	m.StepsLeft = b - 1
	aM = Fn10582(m, aL, eT, bm)
	a = m.M
	b = m.StepsLeft
	if eQ != eS {
		goto d5
	}
	ap = 0
d6:
	if uint32(aM) < uint32(ap) {
		goto d7
	}
	eU = ap
d8:
	if aM != 0 {
		goto d9
	}
	eV = ap
ea:
	if ap != 0 {
		goto eb
	}
	eW = aM
ec:
	ca = aL + bm - eO
	pC = 11700449
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[7]))))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[148]))))
	aN = aM
	aO = ap
	O = eW
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 0
	if base.B2i32(O == eY)|base.B2i32(uint32(ca) < uint32(O)) != 0 {
		e3 = eY
		goto ad
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+17))))
	if base.B2i32(eZ != pD)&base.B2i32(eZ != pE) == 0 {
		goto ee
	}
ef:
	if aN == O {
		goto eg
	}
	aq = aN
eh:
	if aO == O {
		goto ei
	}
	ar = aO
ej:
	if uint32(aq) < uint32(ar) {
		goto ek
	}
	e0 = ar
el:
	if aq != 0 {
		goto em
	}
	e1 = ar
en:
	if ar != 0 {
		goto eo
	}
	e2 = aq
ep:
	aN = aq
	aO = ar
	O = e2
	goto ed
ae:
	if cb == 0 {
		goto eq
	}
	pS = int32(*(*uint16)(unsafe.Add(a, _consts[150])))
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(pS)
	pT = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = pT
	e4 = cb - aL
	e5 = e4 + 18
	m.StepsLeft = b - 1
	pU = Fn3130(m, f, aL, e5)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if pU == e5 {
		goto er
	}
es:
	if q != 0 {
		goto et
	}
eu:
	m.StepsLeft = b - 1
	p0 = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = p2 + 16
	m.StepsLeft = b - 1
	p3 = Fn4445(m, l3, 0, 8709187, c+256)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	z = D
	goto c
ad:
	cb = e3
	goto ae
d4:
	e3 = 0
	goto ad
d5:
	m.StepsLeft = b - 1
	pB = Fn10582(m, aL, eR, bm)
	a = m.M
	b = m.StepsLeft
	ap = pB
	goto d6
d7:
	eU = aM
	goto d8
d9:
	eV = eU
	goto ea
eb:
	eW = eV
	goto ec
ev:
	cb = O
	goto ae
ee:
	aP = 1
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pC) <= uint32(pA+aP) {
		goto ev
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[160]))))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(pF)+uint32(_consts[7]))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(aP+O))))
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(pH)+uint32(_consts[7]))))
	if pG == pI {
		aP = aP + 1
		goto ew
	}
	goto ef
eg:
	m.StepsLeft = b - 1
	pJ = Fn10582(m, aN+1, eT, ca-aN)
	a = m.M
	b = m.StepsLeft
	aq = pJ
	goto eh
ei:
	m.StepsLeft = b - 1
	pK = Fn10582(m, aO+1, eR, ca-aO)
	a = m.M
	b = m.StepsLeft
	ar = pK
	goto ej
ek:
	e0 = aq
	goto el
em:
	e1 = e0
	goto en
eo:
	e2 = e1
	goto ep
eq:
	if q != 0 {
		goto ex
	}
ey:
	m.StepsLeft = b - 1
	pN = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = pP + 16
	m.StepsLeft = b - 1
	pQ = Fn4445(m, l3, 0, 8691508, c)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	z = D
	goto c
ex:
	m.StepsLeft = b - 1
	pL = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto ey
er:
	m.StepsLeft = b - 1
	pW = Fn3130(m, f, c+368, 5)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if pW == 5 {
		goto d3
	}
	goto es
et:
	m.StepsLeft = b - 1
	pY = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto eu
ez:
	m.StepsLeft = b - 1
	Fn4930(m, aQ)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	z = D
	goto c
aD:
	m.StepsLeft = b - 1
	Fn4930(m, as)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	goto i
z:
	if q != 0 {
		goto eA
	}
eB:
	m.StepsLeft = b - 1
	qf = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	qh = *(*int32)(unsafe.Add(a, uint32(l0)))
	fa = qh + 16
	if aQ == 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = fa
	m.StepsLeft = b - 1
	qk = Fn4445(m, l3, 0, 8709238, c+288)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if fb&64 != 0 {
		z = D
		goto c
	}
	if fb&128 == 0 {
		goto ez
	}
	m.StepsLeft = b - 1
	Fn10608(m, aQ)
	a = m.M
	b = m.StepsLeft
	z = D
	goto c
eD:
	m.StepsLeft = b - 1
	p9 = Fn3146(m, o, f, e6, c+368)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	qc = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if qb == qc {
		goto i
	}
	aQ = 0
	goto z
aB:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if p5&8 == 0 {
		goto eD
	}
	goto aC
eA:
	m.StepsLeft = b - 1
	qd = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = fa
	m.StepsLeft = b - 1
	qi = Fn4445(m, l3, 0, 8709034, c+272)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	z = D
	goto c
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	m.StepsLeft = b - 1
	qq = Fn5011(m, c+344, bn, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	if bn != 0 {
		goto eE
	}
eF:
	qt = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(qt)+12)) = bn
	goto A
eE:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+344))
	qs = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	fd = 16
	base.MemoryCopy(m, fc+qs+fd, ce+fd, bn)
	goto eF
eG:
	m.StepsLeft = b - 1
	vF = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	vH = *(*int32)(unsafe.Add(a, uint32(h)+48))
	vI = *(*int32)(unsafe.Add(a, uint32(l0)))
	gn = 16
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = vI + gn
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = vH + gn
	m.StepsLeft = b - 1
	vJ = Fn4445(m, l3, 0, cu, c+240)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	cv = bw
	goto B
u:
	goto eG
h:
	gm = 24
	bo = bo + gm
	cf = cf - gm
	y = Z
	aR = aa
	H = ab
	aS = ac
	aT = ad
	goto aF
af:
	cp = 1
	aY = aR + cp
	aZ = aT | int32(uint32(qI&8)>>3)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(w)+106)))
	a0 = f7 + aS + f8 + int32(uint32(cq)>>3)&cp + 28
	cr = 0
	if base.B2i32(cq&8 == cr)&(base.B2i32(o == cr)|int32(uint32(cq&2)>>(uint(cp)%32))) == cr {
		goto eH
	}
	m.StepsLeft = b - 1
	ux = Fn9365(m, w, 0)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	if ux != 0 {
		h = w
		goto ag
	}
	m.StepsLeft = b - 1
	f9 = Fn9389(m, l0, w, l3)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	if f9 != 0 {
		h = f9
		goto ag
	}
	uA = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4930(m, uA)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	Z = y
	aa = aY
	ab = H
	ac = a0
	ad = aZ
	goto h
ah:
	uv = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	f7 = f6
	f8 = uv
	goto af
aG:
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(bo+8))))
	if qC == 0 {
		Z = y
		aa = aR
		ab = H
		ac = aS
		ad = aT
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(bo)))
	fe = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if fe != 0 {
		goto eI
	}
eJ:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+106)))
	if qF&20 != 0 {
		Z = y
		aa = aR
		ab = H
		ac = aS
		ad = aT
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(w)+48))
	qG = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	m.StepsLeft = b - 1
	Fn9387(m, l0, ff+16, qG)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+106)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+40))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+32)))
	if qJ != 0 {
		goto eK
	}
	ch = cg
eL:
	qR = *(*int32)(unsafe.Add(a, uint32(w)+48))
	fh = *(*int32)(unsafe.Add(a, uint32(qR)+12))
	if ch != 0 {
		f5 = ch
		f6 = fh
		goto ah
	}
	f7 = fh
	f8 = 0
	goto af
eI:
	m.StepsLeft = b - 1
	qD = Fn3120(m, fe, 3)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = 0
	goto eJ
eK:
	if cg != 0 {
		goto eM
	}
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 0
	m.StepsLeft = b - 1
	qM = Fn1917(m)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = qM
	m.StepsLeft = b - 1
	Fn1909(m, c+368, w+24, c+356)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn1918(m, qP)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = fg
	ch = fg
	goto eL
eM:
	qK = *(*int32)(unsafe.Add(a, uint32(w)+48))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+12))
	f5 = cg
	f6 = qL
	goto ah
aH:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fi
	ci = fi
	goto aI
aJ:
	qT = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = qT
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = fm + 19
	fo = 1
	goto aM
aN:
	fp = 16
	goto aO
eN:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp
	fr = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fr != 0 {
		goto eO
	}
	fs = 0
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = fs
	m.StepsLeft = b - 1
	q8 = Fn3130(m, f, c+400, 4)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	if q8 == 4 {
		goto eQ
	}
eR:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if aU != 0 {
		goto eS
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 0
	if q != 0 {
		goto eU
	}
eV:
	m.StepsLeft = b - 1
	rh = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp
	rj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = rj + 16
	m.StepsLeft = b - 1
	rk = Fn4445(m, l3, 0, 8709744, c+176)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	goto e
aP:
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	qY = Fn3130(m, f, qX, fq)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if qY == fq {
		goto eN
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	q0 = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	goto aS
eO:
	q7 = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	fs = q7
	goto eP
v:
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 0
	rp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ck = rp * 24
	br = rq
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck != 0 {
		goto eX
	}
	if fo == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	r3 = Fn3130(m, f, c+400, 1)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	if r3 == 1 {
		goto ai
	}
	if q != 0 {
		goto eY
	}
eZ:
	m.StepsLeft = b - 1
	r7 = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r9 = Fn4987(m, 8537981)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r9
	goto e
aj:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	if rm&64 != 0 {
		goto ak
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aV)))
	fv = rn - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fv
	if fv != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4930(m, aV)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	goto v
e0:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fu == 0 {
		goto v
	}
	aV = fu
	goto aj
eQ:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if bq == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if cj == 0 {
		aV = bq
		goto aj
	}
	m.StepsLeft = b - 1
	ra = Fn3130(m, f, bq+16, cj)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if ra == cj {
		goto e0
	}
	goto eR
eS:
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if rc&64 != 0 {
		goto al
	}
	rd = *(*int32)(unsafe.Add(a, uint32(aU)))
	ft = rd - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ft
	if ft != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4930(m, aU)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	goto eT
eU:
	m.StepsLeft = b - 1
	rf = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	goto eV
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = fB
	m.StepsLeft = b - 1
	ut = Fn4445(m, l3, 0, 8709628, c+144)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	goto e
eX:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(br+8))))
	if rr == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(br)))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(B)+106)))
	if fw&20 != 0 {
		goto n
	}
	rs = *(*int32)(unsafe.Add(a, uint32(B)+48))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = rt + int32(uint32(fw)>>3)&1
	m.StepsLeft = b - 1
	ru = Fn3130(m, f, c+368, 4)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	if ru != 4 {
		goto am
	}
	fx = *(*int32)(unsafe.Add(a, uint32(B)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	m.StepsLeft = b - 1
	rw = Fn3130(m, f, fx+16, fy)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	if rw != fy {
		goto am
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(B)+106)))
	if ry&8 == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	rz = Fn3130(m, f, 8683458, 1)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	if rz == 1 {
		goto an
	}
am:
	if q != 0 {
		goto e2
	}
e3:
	m.StepsLeft = b - 1
	rD = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = 16
	fA = rF + fz
	rG = *(*int32)(unsafe.Add(a, uint32(B)+48))
	fB = rG + fz
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+106)))
	if rH&8 == 0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fB
	m.StepsLeft = b - 1
	rI = Fn4445(m, l3, 0, 8709479, c+160)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto e
n:
	fF = 24
	ck = ck - fF
	br = br + fF
	goto eW
an:
	rK = m.G0
	aW = rK - 16
	m.G0 = aW
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 0
	gu = 1000000000
	m.StepsLeft = b - 1
	rL = Fn10427(m, 0, gu, aW+8)
	a = m.M
	b = m.StepsLeft
	wk = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	wl = base.I64_div_u_s(wk, gu)
	m.G0 = aW + 16
	rM = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*uint32)(unsafe.Add(a, uint32(c)+372)) = uint32(wl)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	rP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = rP
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = rO
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = rN
	aX = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if aX != 0 {
		goto e4
	}
	fC = 0
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = fC
	m.StepsLeft = b - 1
	rR = Fn3130(m, f, c+368, 24)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	if rR == 24 {
		goto e6
	}
e7:
	if q != 0 {
		goto e8
	}
e9:
	m.StepsLeft = b - 1
	rX = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(B)+48))
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fE = 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = r0 + fE
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = rZ + fE
	m.StepsLeft = b - 1
	r1 = Fn4445(m, l3, 0, 8709551, c+128)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto e
e2:
	m.StepsLeft = b - 1
	rB = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	goto e3
e4:
	rQ = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	fC = rQ
	goto e5
e6:
	if aX == 0 {
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m.StepsLeft = b - 1
	rT = Fn3130(m, f, aX+16, fD)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if rT == fD {
		goto n
	}
	goto e7
e8:
	m.StepsLeft = b - 1
	rV = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	goto e9
ai:
	sb = *(*int32)(unsafe.Add(a, uint32(f)+104))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bs = sd
	cl = sc * 24
	at = sb
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl != 0 {
		goto fb
	}
	if y != 0 {
		goto fc
	}
fd:
	fK = 0
	m.StepsLeft = b - 1
	sE = Fn3139(m, f, fK, fK)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if fL != 0 {
		goto fe
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 0
	m.StepsLeft = b - 1
	P = Fn9393(m, l0, f, c+340)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if P == 0 {
		goto fg
	}
	sR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	sS = Fn3130(m, f, P+16, sR)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if uint32(sU-16) <= 2 {
		goto fh
	}
fi:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if sY&64 != 0 {
		goto ao
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(P)))
	fM = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = fM
	if fM != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn4930(m, P)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
ao:
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = s1
	m.StepsLeft = b - 1
	s2 = Fn3130(m, f, c+320, 4)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s4 = Fn3130(m, f, 8647600, 4)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if fN == 0 {
		goto ap
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if fO == 0 {
		goto fj
	}
	m.StepsLeft = b - 1
	s6 = Fn4575(m, fO, fN)
	a = m.M
	b = m.StepsLeft
	fP = base.B2i32(s6 != 0)
fk:
	if fP != 0 {
		goto ap
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	s8 = Fn3120(m, s7, 3)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
ap:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if fQ != 0 {
		goto fl
	}
fm:
	if q != 0 {
		goto fn
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = qo
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	th = tg & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(th)
	fT = 0
	m.StepsLeft = b - 1
	ti = Fn3139(m, f, fT, fT)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if tk&16 != 0 {
		goto w
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l0)))
	fU = 0
	m.StepsLeft = b - 1
	bt = Fn3160(m, tl+16, 8608572, 26, fU, fU)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bt
	if bt == 0 {
		goto fp
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fV&1048576 != 0 {
		goto fq
	}
	if fV&2097152 != 0 {
		goto fr
	}
	m.StepsLeft = b - 1
	tZ = Fn3146(m, f, bt, -1, 0)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t1 = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	fX = t3
fs:
	fY = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	t5 = Fn3139(m, fX, t4, fY)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	if t5 != -1 {
		z = fY
		goto c
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t7 + 16
	m.StepsLeft = b - 1
	t8 = Fn4445(m, l3, 0, 8709277, c+48)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	goto f
eY:
	m.StepsLeft = b - 1
	r5 = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	goto eZ
o:
	f4 = 24
	bs = bs + f4
	cl = cl - f4
	at = bv
	goto fa
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = at
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	ua = Fn3146(m, fZ, f, f0, c+364)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	if ua == -1 {
		goto ft
	}
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(p)+106)))
	ul = uk & 65533
	*(*uint16)(unsafe.Add(a, uint32(p)+106)) = uint16(ul)
	um = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if um != 0 {
		goto fu
	}
fv:
	f3 = at + f0
	un = *(*int32)(unsafe.Add(a, uint32(p)+72))
	switch un - 1 {
	case 0:
		goto ar
	case 1:
		goto fw
	default:
		bv = f3
		goto o
	}
fb:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(bs+8))))
	if se == 0 {
		bv = at
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+106)))
	if sf&28 != 0 {
		bv = at
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if cm != 0 {
		goto fx
	}
	m.StepsLeft = b - 1
	fG = Fn9365(m, p, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	fH = 0
	m.StepsLeft = b - 1
	sk = Fn9370(m, p, fH, fH)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if sk == -1 {
		goto fy
	}
	if fG != 0 {
		fZ = fG
		goto aq
	}
	if q != 0 {
		goto fz
	}
fA:
	m.StepsLeft = b - 1
	sw = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	sy = *(*int32)(unsafe.Add(a, uint32(p)+48))
	sz = *(*int32)(unsafe.Add(a, uint32(l0)))
	fJ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = sz + fJ
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = sy + fJ
	m.StepsLeft = b - 1
	sA = Fn4445(m, l3, 0, 8709331, c+96)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	goto e
fx:
	sg = *(*int32)(unsafe.Add(a, uint32(p)+60))
	m.StepsLeft = b - 1
	sh = Fn3139(m, cm, sg, 0)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	fZ = cm
	goto aq
fy:
	if q != 0 {
		goto fB
	}
fC:
	m.StepsLeft = b - 1
	so = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	sq = *(*int32)(unsafe.Add(a, uint32(p)+48))
	sr = *(*int32)(unsafe.Add(a, uint32(l0)))
	fI = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = sr + fI
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = sq + fI
	m.StepsLeft = b - 1
	ss = Fn4445(m, l3, 0, 8709331, c+80)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	goto e
fB:
	m.StepsLeft = b - 1
	sm = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	goto fC
fz:
	m.StepsLeft = b - 1
	su = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	goto fA
fc:
	m.StepsLeft = b - 1
	sC = Fn3120(m, y, 3)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn4930(m, fL)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 0
	goto ff
fg:
	sI = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = sI
	m.StepsLeft = b - 1
	sJ = Fn4445(m, l3, 0, 8458941, c+16)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	sL = *(*int32)(unsafe.Add(a, uint32(c)+340))
	m.StepsLeft = b - 1
	Fn4930(m, sL)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	if q != 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	sP = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	goto f
fD:
	m.StepsLeft = b - 1
	sN = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	goto fE
fh:
	sV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = sV
	m.StepsLeft = b - 1
	sW = Fn3130(m, f, c+320, 4)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	goto fi
fj:
	fP = 0
	goto fk
fl:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if fR == 0 {
		goto fF
	}
	m.StepsLeft = b - 1
	ta = Fn4575(m, fR, fQ)
	a = m.M
	b = m.StepsLeft
	fS = base.B2i32(ta != 0)
fG:
	if fS == 0 {
		goto fH
	}
fI:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto fm
fF:
	fS = 0
	goto fG
fH:
	tb = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	tc = Fn3120(m, tb, 3)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	goto fI
fn:
	m.StepsLeft = b - 1
	te = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	goto fo
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f
	fX = f
	goto fs
fp:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f
	tn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = tn + 16
	m.StepsLeft = b - 1
	to = Fn4445(m, l3, 4096, 8523917, c+32)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	goto f
fq:
	m.StepsLeft = b - 1
	tq = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = tq
	fW = c + 320
	m.StepsLeft = b - 1
	Fn721(m, fW, 8400776, 6, 31)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(tt)+64)))
	m.StepsLeft = b - 1
	bu = Fn1381(m, 8540562, fW, tu&1)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	tw = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4565(m, tw)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if bu == 0 {
		goto fJ
	}
	tB = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1387(m, tB+24, bu)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tE = Fn3146(m, f, tD, -1, 0)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tG = Fn1388(m, bu)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1389(m, bu)
	a = m.M
	b = m.StepsLeft
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tK = Fn3120(m, tJ, 3)
	a = m.M
	b = m.StepsLeft
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	goto w
fJ:
	ty = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ty + 16
	m.StepsLeft = b - 1
	tz = Fn4445(m, l3, 4096, 8608328, c - -64)
	a = m.M
	b = m.StepsLeft
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	goto f
fr:
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+64)))
	m.StepsLeft = b - 1
	cn = Fn1381(m, 8435277, 0, tM&1)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1387(m, tO+24, cn)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tR = Fn3146(m, f, tQ, -1, 0)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tT = Fn1388(m, cn)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1389(m, cn)
	a = m.M
	b = m.StepsLeft
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tX = Fn3120(m, tW, 3)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	goto w
ft:
	if q != 0 {
		goto fK
	}
fL:
	m.StepsLeft = b - 1
	ue = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	ug = *(*int32)(unsafe.Add(a, uint32(p)+48))
	uh = *(*int32)(unsafe.Add(a, uint32(l0)))
	f1 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = uh + f1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ug + f1
	m.StepsLeft = b - 1
	ui = Fn4445(m, l3, 0, 8709132, c+112)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	goto e
fK:
	m.StepsLeft = b - 1
	uc = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	goto fL
fu:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = f2
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = f2
	goto fv
ar:
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 0
	bv = f3
	goto o
fw:
	uo = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if uo != 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)+64))
	up = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if co == up {
		goto x
	}
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if co == uq {
		goto x
	}
	m.StepsLeft = b - 1
	ur = Fn3120(m, co, 3)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = 0
	goto ar
eH:
	uw = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if uw != 1 {
		Z = y
		aa = aY
		ab = H
		ac = a0
		ad = aZ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = 0
	Z = y
	aa = aY
	ab = H
	ac = a0
	ad = aZ
	goto h
ag:
	m.StepsLeft = b - 1
	cs = Fn9365(m, h, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uD = Fn9370(m, h, 0, 1)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if uD == -1 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = -1
	uN = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	uO = Fn2827(m, c+360, cs, uN)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = uQ ^ -1
	uR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+106)))
	uS = uR | 1
	*(*uint16)(unsafe.Add(a, uint32(h)+106)) = uint16(uS)
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uT&240 == 0 {
		goto fN
	}
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	gb = uV & 61440
	if gb == 8192 {
		goto fO
	}
	gc = 0
fP:
	if gb == 4096 {
		goto fQ
	}
	gd = gc
fR:
	ge = 0
	m.StepsLeft = b - 1
	Y = Fn1381(m, gd, ge, ge)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	if Y == 0 {
		goto fS
	}
	if y != 0 {
		goto fT
	}
	m.StepsLeft = b - 1
	ct = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ct
	if ct != 0 {
		bw = ct
		goto as
	}
	m.StepsLeft = b - 1
	Fn1384(m, Y)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u8 = Fn4987(m, 8555586)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u8
	if q != 0 {
		goto fU
	}
fV:
	cv = f
	goto B
fM:
	if q != 0 {
		goto fW
	}
fX:
	m.StepsLeft = b - 1
	uH = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(h)+48))
	uK = *(*int32)(unsafe.Add(a, uint32(l0)))
	ga = 16
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = uK + ga
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = uJ + ga
	m.StepsLeft = b - 1
	uL = Fn4445(m, l3, 0, 8709331, c+208)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	goto f
fW:
	m.StepsLeft = b - 1
	uF = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto fX
fN:
	uU = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = uU
	Z = y
	aa = aY
	ab = H
	ac = a0
	ad = aZ
	goto h
fO:
	gc = 8435277
	goto fP
fQ:
	gd = 8540562
	goto fR
fS:
	if q != 0 {
		goto fY
	}
fZ:
	m.StepsLeft = b - 1
	uZ = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u2 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	u3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gf = 16
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = u3 + gf
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = u2 + gf
	if u1&4096 != 0 {
		goto f0
	}
	gg = 8672755
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = gg
	m.StepsLeft = b - 1
	u4 = Fn4445(m, l3, 0, 8709083, c+224)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	goto f
fY:
	m.StepsLeft = b - 1
	uX = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	goto fZ
f0:
	gg = 8479315
	goto f1
as:
	vc = *(*int32)(unsafe.Add(a, uint32(bw)+104))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = vc
	m.StepsLeft = b - 1
	vd = Fn3137(m, cs)
	a = m.M
	b = m.StepsLeft
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	gh = 0
	m.StepsLeft = b - 1
	vf = Fn9370(m, h, gh, gh)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	if vf == -1 {
		goto f2
	}
	vi = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	Fn1387(m, vi+24, Y)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	vk = *(*int32)(unsafe.Add(a, uint32(h)+68))
	vl = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	vm = Fn3146(m, cs, vk, vl, 0)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	if vm == 0 {
		goto f3
	}
	m.StepsLeft = b - 1
	Fn1389(m, Y)
	a = m.M
	b = m.StepsLeft
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	gj = 8709397
	if q == 0 {
		cu = gj
		goto u
	}
	gk = gj
f4:
	m.StepsLeft = b - 1
	vp = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	cu = gk
	goto u
fT:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = y
	bw = y
	goto as
fU:
	m.StepsLeft = b - 1
	va = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	goto fV
f3:
	m.StepsLeft = b - 1
	vr = Fn1388(m, Y)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	vt = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	vu = Fn3137(m, vt)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1389(m, Y)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	vx = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	vy = Fn3139(m, vx, 0, 2)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	vA = *(*int32)(unsafe.Add(a, uint32(h)+68))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+104))
	gl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = gl
	vC = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = vB - vC
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(h)+106)))
	vE = vD | 2
	*(*uint16)(unsafe.Add(a, uint32(h)+106)) = uint16(vE)
	Z = bw
	aa = aY
	ab = gl&61440 | H
	ac = a0
	ad = aZ
	goto h
f2:
	m.StepsLeft = b - 1
	Fn1384(m, Y)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	gi = 8709331
	if q != 0 {
		gk = gi
		goto f4
	}
	cu = gi
	goto u
}
