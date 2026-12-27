package p16

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p10"
	"unsafe"
)

func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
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
	z = Fn3245(m, hs)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(z)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	p = Fn5014(m, (hw-int32(uint32(hx^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	a7 = p + 8
	m.StepsLeft = b - 1
	Fn4391(m, a7, z)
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
	hB = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4681(m, hO)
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
	he = 13690548
	hf = *(*int32)(unsafe.Add(a, _consts[2]))
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = hg
	hh = 13690552
	hi = *(*int32)(unsafe.Add(a, _consts[3]))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if hj&65534 == 64 {
		goto bk
	}
	b9 = 4
bl:
	hk = *(*int32)(unsafe.Add(a, uint32(l1+b9)))
	*(*int32)(unsafe.Add(a, _consts[3])) = hk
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
	Fn4681(m, s8)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
M:
	ta = *(*int32)(unsafe.Add(a, _consts[4]))
	if ta != 0 {
		d = dd
		goto b
	}
	goto d
k:
	m.StepsLeft = b - 1
	g5 = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g5
	m.StepsLeft = b - 1
	g6 = Fn4585(m, g5, 0, c+56)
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
	Fn4505(m, gZ, gY, gZ)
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
	Fn4681(m, sW)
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
	Fn4681(m, s0)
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
	Fn4681(m, sJ)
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
	Fn4681(m, sN)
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
	Fn4681(m, sR)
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
	Fn4501(m, 64, 8631275, 0)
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
	p8 = Fn598(m, c+40, p7, l2, c+76, l4)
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
	aT = Fn413(m, p6, qf, l2, qn)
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
	Fn4686(m, l0)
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
	Fn4681(m, qy)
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
	fs = Fn600(m, pj, l2)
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
	pl = Fn719(m, l0, fs)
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
	Fn4682(m, bM)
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
	nl = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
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
	r = Fn600(m, nx, l2)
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
	y = Fn4537(m, r+44, aG)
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
	Fn3292(m, r, aG)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	d = v
	goto b
a0:
	ni = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if ni != 0 {
		goto c
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn194(m, l0, nj, l2, l2, 0)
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
	mf = Fn598(m, c+56, me, l2, c+76, l4)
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
	Fn4505(m, ed, 8572898, ed)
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
	le = Fn4540(m)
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
	lK = Fn598(m, c+40, lJ, l2, c+76, l4)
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
	lY = Fn740(m, d6, c+56, c+40)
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
	Fn4681(m, l7)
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
	Fn4681(m, mb)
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
	k6 = Fn598(m, dL, k5, l2, c+76, l4)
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
	bk = Fn4713(m, l0, c+56, dL)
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
	Fn4681(m, lb)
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
	kY = Fn598(m, dI, kX, l2, c+76, l4)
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
	bj = Fn4708(m, l0, c+56, dI)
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
	Fn4681(m, k3)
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
	kN = Fn598(m, c+56, kM, l2, c+76, l4)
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
	kR = Fn598(m, l0, kQ, l2, c+76, l4)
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
	Fn4681(m, kV)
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
	kv = Fn598(m, dx, ku, l2, c+76, l4)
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
	kx = Fn4721(m, dx)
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
	kG = Fn598(m, l0, kF, l2, c+76, l4)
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
	Fn4681(m, kK)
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
	j9 = Fn598(m, dp, j8, l2, c+76, l4)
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
	kb = Fn4721(m, dp)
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
	ke = Fn598(m, c+40, kd, l2, c+76, l4)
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
	kk = Fn4721(m, c+40)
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
	Fn4681(m, ko)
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
	Fn4681(m, ks)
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
	jn = Fn598(m, c+56, jm, l2, c+76, l4)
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
	jq = Fn4695(m, c+56, 0)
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
	i1 = Fn598(m, c4, i0, l2, c5, l4)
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
	i3 = Fn4721(m, c4)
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
	Fn4681(m, jk)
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
	iS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = iS
	d = o
	goto b
aZ:
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	ao = Fn414(m, iK, l2, iL)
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
	iB = Fn598(m, cR, iA, l2, c+76, l4)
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
	Fn4681(m, iG)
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
	ic = Fn598(m, c+56, ib, l2, cH, l4)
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
	ig = Fn598(m, c+40, ie, l2, cH, l4)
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
	ip = Fn4751(m, l0, cK, cL)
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
	Fn4681(m, it)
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
	Fn4681(m, ix)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
Y:
	iz = *(*int32)(unsafe.Add(a, _consts[4]))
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
	hR = Fn598(m, c+56, hQ, l2, cy, l4)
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
	hU = Fn598(m, c+40, hT, l2, cy, l4)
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
	Fn4681(m, h4)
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
	Fn4681(m, h8)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
ac:
	ia = *(*int32)(unsafe.Add(a, _consts[4]))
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
	ht = Fn598(m, cf, cd, l2, c+76, l4)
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
	Fn4681(m, hY)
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
	Fn4681(m, ik)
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
	in = Fn4750(m, l0, cK, cL)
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
	Fn4686(m, l0)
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
	Fn4505(m, c1, 8639139, c1)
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
	Fn4505(m, c3, 8438013, c3)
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
	i6 = Fn598(m, c+40, i5, l2, c5, l4)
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
	jc = Fn4721(m, c+40)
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
	Fn4681(m, jg)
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
	Fn4681(m, ja)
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
	j6 = Fn4721(m, c+56)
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
	jO = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	jP = Fn4397(m, jO)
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
	dl = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j0)+24)) = dl
	j1 = *(*int32)(unsafe.Add(a, _consts[7]))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+76))
	m.StepsLeft = b - 1
	dm = Fn4574(m, dl, j2, c+56)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10629580
	goto f
b8:
	m.StepsLeft = b - 1
	df = Fn4707(m, c+56)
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
	tl = Fn4706(m, c+56)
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
	jx = *(*int32)(unsafe.Add(a, _consts[8]))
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
	jC = Fn4419(m, aa)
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
	Fn4698(m, 7)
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
	I = Fn4475(m, c+56, bg)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l0))) = 10629580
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
	if jH != 10620308 {
		bh = bg
		goto ae
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	bh = int32(uint32(jI&32) >> 5)
ae:
	m.StepsLeft = b - 1
	jJ = Fn4629(m, I, bh)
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
	Fn4600(m, I)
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
	Fn4698(m, 8)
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
	bi = Fn4628(m, jS)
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
	jV = Fn4568(m, bi)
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
	Fn4681(m, ki)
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
	kz = Fn598(m, l0, dy, l2, c+76, l4)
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
	Fn4681(m, kD)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10629580
	goto d
bQ:
	li = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	lj = Fn598(m, c+56, li, l2, c+76, l4)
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
	Fn4681(m, ln)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d = dO
	goto b
de:
	gY = 8572847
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
	lx = Fn4586(m, dT, x)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto ag
	}
	gY = 8744577
	goto N
dh:
	az = dR
	dS = x + 16
	goto di
dj:
	m.StepsLeft = b - 1
	lv = Fn4572(m, dT, az, x)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto ag
bR:
	m.StepsLeft = b - 1
	lD = Fn598(m, c+56, dX, l2, c+76, l4)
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
	Fn4681(m, lH)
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
	Fn4681(m, lO)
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
	Fn4681(m, lS)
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
	lV = Fn4586(m, d6, c+40)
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
	Fn4505(m, d7, 8744577, d7)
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
	ml = Fn598(m, c+40, mk, l2, c+76, l4)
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
	ms = Fn4703(m, c+40)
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
	Fn4681(m, mw)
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
	Fn4681(m, mA)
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
	Fn4681(m, mp)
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
	aA = Fn798(m, l2, eq, mX, 0, l0)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4681(m, nc)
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
	Fn4681(m, ng)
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
	Fn666(m, c+56, c+40)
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
	Fn4681(m, mG)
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
	Fn4681(m, mK)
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
	Fn4505(m, er, 8720973, er)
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
	Fn4681(m, mR)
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
	Fn4681(m, mV)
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
	Fn4681(m, m2)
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
	Fn4681(m, m6)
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
	Fn181(m, l0, g, n1, A, e0)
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
	eG = Fn3315(m, aD)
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
	nv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(nv+eM))) = aF
	g = aF
	A = bo
	goto i
do:
	nn = *(*int32)(unsafe.Add(a, _consts[1]))
	no = *(*int32)(unsafe.Add(a, uint32(nn+bp)))
	bq = no
	goto dp
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8923116, c+16)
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
	eL = Fn3316(m, aE+1, eH+eI+(aE^-1))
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
	nz = *(*int32)(unsafe.Add(a, _consts[1]))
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
	nY = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4461(m, y, aG, l2)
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
	Fn4505(m, eU, 8481566, eU)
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
	Fn4505(m, eV, 8481566, eV)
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
	Fn3293(m, l)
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
	Fn4462(m, l)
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
	Fn4499(m, 8192, 8447225, c+32)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, _consts[4]))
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
	n6 = *(*int32)(unsafe.Add(a, _consts[9]))
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(n6-bw) < uint32(bv) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = bw + bv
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
	Fn560(m, l0, l2, C+16, g, oQ, C+48, J, j, oR, w+4, fn, c+56, oS, oT&2|V, fn)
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
	Fn4600(m, j)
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
	Fn4600(m, J)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = C
y:
	pi = *(*int32)(unsafe.Add(a, _consts[4]))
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
	n7 = Fn3260(m, bv)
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
	ok = Fn598(m, aM, by, l2, l3, l4)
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
	Fn3261(m, g, fe)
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
	Fn4682(m, bz+aO)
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
	e8 = Fn3324(m, c+40, e7, c+76, c+56)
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
	oi = Fn4571(m, aN, aL, c+56)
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
	of = Fn4540(m)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = fk
z:
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4600(m, j)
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
	Fn4600(m, ot)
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
	ow = 13689592
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ox = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, _consts[10])) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, _consts[9])) = oy
	*(*int32)(unsafe.Add(a, _consts[11])) = bB
	oz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fm = oz - B
	if fm == 16384 {
		goto ec
	}
	oF = *(*int32)(unsafe.Add(a, _consts[12]))
	if 31 < uint32(oF) {
		goto at
	}
	oG = *(*int32)(unsafe.Add(a, _consts[13]))
	if fm == oG {
		oH = 13690700
		oI = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = oI
		*(*int32)(unsafe.Add(a, _consts[14])) = B
		oJ = 13690704
		oK = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = oK + 1
		goto z
	}
at:
	m.StepsLeft = b - 1
	Fn4966(m, B)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	goto z
ec:
	oA = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(oA) {
		goto at
	}
	oB = 13690708
	oC = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = oC
	*(*int32)(unsafe.Add(a, _consts[16])) = B
	oD = 13690712
	oE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = oE + 1
	goto z
dP:
	oP = *(*int32)(unsafe.Add(a, uint32(C)+44))
	J = oP
	goto dQ
dR:
	o2 = 13689592
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	bC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, _consts[10])) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, _consts[9])) = o4
	*(*int32)(unsafe.Add(a, _consts[11])) = bC
	o5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fq = o5 - D
	if fq == 16384 {
		goto ed
	}
	pb = *(*int32)(unsafe.Add(a, _consts[12]))
	if 31 < uint32(pb) {
		goto au
	}
	pc = *(*int32)(unsafe.Add(a, _consts[13]))
	if fq == pc {
		pd = 13690700
		pe = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = pe
		*(*int32)(unsafe.Add(a, _consts[14])) = D
		pf = 13690704
		pg = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = pg + 1
		goto y
	}
au:
	m.StepsLeft = b - 1
	Fn4966(m, D)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto y
ed:
	o6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(o6) {
		goto au
	}
	o7 = 13690708
	o8 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o8
	*(*int32)(unsafe.Add(a, _consts[16])) = D
	o9 = 13690712
	pa = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = pa + 1
	goto y
dS:
	fr = -1
	goto dT
A:
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto c
B:
	p1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if p1 == 0 {
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = p2 | 256
	m.StepsLeft = b - 1
	Fn4682(m, l0)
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
	ae = Fn4543(m, ft)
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
	Fn4600(m, ae)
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
	pv = Fn598(m, bG, fu, l2, c+76, l4)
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
	Fn4600(m, ae)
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
	pC = Fn4586(m, ae, c+56)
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
	px = Fn4571(m, ae, aQ, bG)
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
	Fn4505(m, 0, 8438428, c)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, bG)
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
	Fn3240(m, fw, fx, pH, aR, aR, aR, ae, aR)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto eh
bx:
	m.StepsLeft = b - 1
	pK = Fn5014(m, af)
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
	pO = Fn598(m, bI, pN, l2, c+76, l4)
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
	Fn4682(m, bJ)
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
	Fn4966(m, K)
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
	Fn3240(m, fA, fB, pV, bL, pW, K, bL, bL)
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
	Fn4966(m, K)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto B
bn:
	m.StepsLeft = b - 1
	Fn3270(m, fD)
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
	Fn4681(m, qd)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	d = L
	goto b
bo:
	qg = 13690548
	qh = *(*int32)(unsafe.Add(a, _consts[2]))
	qi = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = qi
	qj = 13690552
	qk = *(*int32)(unsafe.Add(a, _consts[3]))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ql&65534 == 64 {
		goto eq
	}
	fG = 4
er:
	qm = *(*int32)(unsafe.Add(a, uint32(l1+fG)))
	*(*int32)(unsafe.Add(a, _consts[3])) = qm
	fH = qk
	fI = qh
	goto bp
eq:
	fG = 20
	goto er
bq:
	*(*int32)(unsafe.Add(a, _consts[3])) = fH
	*(*int32)(unsafe.Add(a, _consts[2])) = fI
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
	Fn4681(m, qr)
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
	qC = Fn598(m, c+56, qB, l2, c+76, l4)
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
	qM = Fn598(m, c+40, qL, l2, c+76, l4)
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
	Fn4681(m, sz)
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
	Fn4681(m, sD)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
ay:
	sF = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4681(m, qI)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
az:
	fU = 0
	m.StepsLeft = b - 1
	Fn4505(m, fU, 8572537, fU)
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
	Fn4681(m, qQ)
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
	rY = Fn3301(m, k, P, F+-16, 0)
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
	Fn3297(m, u, 0)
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
	Fn4404(m, N)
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
	ga = rr<<2 + 13687504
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
	rn = Fn4695(m, u, 0)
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
	Fn4499(m, 2, 8735227, 0)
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
	Fn4966(m, e)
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
	Fn3298(m, 0)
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
	Fn4966(m, e)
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
	qX = Fn4688(m, bQ+16, qW, F+-16, f1, 1, f1, F+-4)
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
	Fn4499(m, 2, 8940463, F+-32)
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
	Fn4966(m, e)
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
	Fn3297(m, u, 0)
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
	Fn4499(m, 2, 8757955, F+-48)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	ga = 13687440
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
	Fn5010(m, ah)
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
	Fn3299(m, 0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	aZ = 13689280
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
		gm = 8599186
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
	rM = Fn668(m, bU)
	a = m.M
	b = m.StepsLeft
	a0 = rM
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8508868, h)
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
	gm = 8641412
	goto aE
fl:
	a0 = 8654103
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
	sp = Fn4590(m, k, Q)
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
	sb = Fn4577(m, k, n)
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
	rW = Fn3300(m, k, P, F+-16, 0)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	gt = rW
	goto eI
eL:
	gu = 13689280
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
	r7 = Fn18572(m, a4+16, n+16, gy)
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
	gB = 13689280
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
	Fn3291(m, n)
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
	r2 = Fn4520(m, n)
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
	r9 = Fn3290(m, k, n)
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
	ss = Fn3288(m, k, sr)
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
	i = 13689280
	goto g
fJ:
	sk = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	Fn3289(m, sk)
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
	*(*int32)(unsafe.Add(a, _consts[3])) = cb
	*(*int32)(unsafe.Add(a, _consts[2])) = ca
	goto bj
}
func Fn4671(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cz, c, G, d, e, cA, f, s, cB, bO, cC, cD, cE, bP, bQ, cF int32
	var H, g, h, cG, j, af, cH, cI, cJ, ag, aQ, k, l, aR, aS, bR int32
	var bS, cK, I, cL, bT, cM, cN, aT, aU, t, u, J, K, cO, bU, bV int32
	var cP, cQ, cR, L, aV, cS, cT, bW, cU, cV, cW, aW, cX, aX, cY, cZ int32
	var c0, bX, c1, c2, bY, bZ, c3, c4, c5, ah, aY, n, o, aZ, a0, b0 int32
	var b1, c6, N, c7, b2, c8, c9, a1, a2, v, w, x, da, a3, a4, db int32
	var b3, ai, a5, y, z, dc, O, dd, b4, de, df, a6, a7, a8, a9, aj int32
	var ak, al, b5, b6, dg, A, am, dh, di, ba, dj, P, dk, b7, Q, an int32
	var ao, ap, R, aq, dl, dm, bb, dn, S, do, b8, dp, dq, bc, bd, dr int32
	var T, ds, b9, ca, be, bf, ar, as, U, at, dt, V, du, cb, W, au int32
	var av, aw, ax, ay, dv, X, dw, cc, dx, dy, bg, bh, r, p, bi, cd int32
	var ce, cf, cg, ch, dz, dA, dB, dC, B, bj, bk, C, ci, dD, bl, cj int32
	var dE, dF, bm, bn, bo, bp, Y, Z, dG, dH, aa, dI, bq, br, ck, dJ int32
	var dK, bs, bt, D, az, bu, E, dL, bv, cl, dM, dN, bw, bx, by, bz int32
	var aA, aB, aC, cm, cn, dO, F, aD, dP, dQ, bA, dR, bB, co, aE, ab int32
	var aF, aG, ac, aH, dS, dT, bC, dU, bD, cp, dV, dW, bE, bF, dX, bG int32
	var cq, cr, aI, bH, bI, aJ, ad, aK, dY, bJ, cs, aL, ae, aM, aN, aO int32
	var aP, dZ, bK, ct, d0, d1, bL, bM, i, q, bN, cu, cv, cw, cx, cy int32
	_ = cC
	cz = m.G0
	c = cz - 16
	m.G0 = c
	G = l0
	d = l1
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = G
	s = cA
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s&-1073741824 != 1073741824 {
		i = d
		q = e
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if cB != 0 {
		goto x
	}
	switch s&15 - 7 {
	case 0:
		aA = f
		aB = d
		aC = e
		goto n
	case 1:
		goto y
	default:
		i = d
		q = e
	case 3:
		goto z
	}
b:
	if q == 0 {
		goto A
	}
	cu = q - 1
	cv = i
	cw = cu
	cx = i + cu<<2 + 8
B:
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy != 0 {
		G = cy
		d = cv
		e = cw
		goto f
	}
C:
	m.G0 = c + 16
	m.StepsLeft = b
	return
D:
	ad = bH
	aK = bI
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		i = aI
		q = aJ
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ad+9))))
	if dY&2 != 0 {
		goto F
	}
G:
	ad = ad + 16
	aK = aK - 1
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s & 1073741823
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO == 0 {
		goto H
	}
	bP = bO
I:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = f
	g = bQ
	h = cF
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = H
	af = cG
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch af&15 - 7 {
	case 0:
		aj = j
		ak = g
		al = h
		goto o
	case 1:
		goto K
	default:
		r = g
		p = h
	case 3:
		goto L
	}
c:
	if r == 0 {
		goto M
	}
	cd = r - 1
	ce = cd
	cf = p
	cg = p + cd<<2 + 8
N:
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ch != 0 {
		H = ch
		g = ce
		h = cf
		goto g
	}
O:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dz))) = d
	i = d
	q = e
	goto b
H:
	m.StepsLeft = b - 1
	cC = Fn4670(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD == 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
		bP = cE
		goto I
	}
a:
	m.StepsLeft = b
	return
P:
	U = be
	at = bf
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		r = ar
		p = as
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(U+9))))
	if dt&2 != 0 {
		goto R
	}
S:
	U = U + 16
	at = at - 1
	goto Q
h:
	goto P
L:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if dr&2 == 0 {
		r = g
		p = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ds + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(b9) < 1073741824 {
		r = g
		p = h
		goto c
	}
	ca = b9 & 1073741823
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ca
	j = T
	af = ca
	goto J
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dg&4 != 0 {
		be = b5
		bf = b6
		ar = ak
		as = al
		goto h
	}
	A = b5
	am = b6
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		r = ak
		p = al
		goto c
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if dh == 12 {
		goto U
	}
	ba = A
V:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+9)))
	if dj&2 == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	dk = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dk + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(b7) < 1073741824 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b7 & 1073741823
	Q = A
	an = am
	ao = ak
	ap = al
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + 24
	aq = an - 1
	if aq == 0 {
		H = P
		g = ao
		h = ap
		goto g
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Q+32))))
	if dl == 12 {
		goto W
	}
	bb = R
X:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+9)))
	if dn&2 == 0 {
		Q = R
		an = aq
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(bb)))
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = do + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(b8) <= 1073741823 {
		Q = R
		an = aq
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = b8 & 1073741823
	if ao == 1022 {
		goto Y
	}
	bc = ao
	bd = ap
Z:
	*(*int32)(unsafe.Add(a, uint32(bd+bc<<2)+8)) = S
	Q = R
	an = aq
	ao = bc + 1
	ap = bd
	goto i
K:
	if af&512 != 0 {
		r = g
		p = h
		goto c
	}
	if af&128 == 0 {
		J = g
		K = h
		goto q
	}
	m.StepsLeft = b - 1
	Fn4638(m, j, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = cI
	aQ = cJ
	k = g
	l = h
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		J = k
		K = l
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS&512 == 0 {
		t = k
		u = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aS & -65537
	bR = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS <= -1073741825 {
		goto ab
	}
	if aS&131072 != 0 {
		t = k
		u = l
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cL + 1
	bT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(bT) < 1073741824 {
		t = k
		u = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bT & 1073741823
	if k == 1022 {
		goto ac
	}
	aT = k
	aU = l
ad:
	*(*int32)(unsafe.Add(a, uint32(aU+aT<<2)+8)) = I
	t = aT + 1
	u = aU
d:
	ag = ag + 32
	aQ = aQ - 2
	k = t
	l = u
	goto aa
q:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(cO)+88))
	if bU == 2789 {
		goto ae
	}
	m.StepsLeft = b - 1
	x = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, j, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		be = a3
		bf = a4
		ar = J
		as = K
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = db + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(b3) < 1073741824 {
		be = a3
		bf = a4
		ar = J
		as = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b3 & 1073741823
	ai = a3
	a5 = a4
	y = J
	z = K
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == 0 {
		aj = x
		ak = y
		al = z
		goto o
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ai+9))))
	if dc&2 == 0 {
		a8 = y
		a9 = z
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(ai)))
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dd + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(b4) < 1073741824 {
		a8 = y
		a9 = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b4 & 1073741823
	if y == 1022 {
		goto ag
	}
	a6 = y
	a7 = z
ah:
	*(*int32)(unsafe.Add(a, uint32(a7+a6<<2)+8)) = O
	a8 = a6 + 1
	a9 = a7
r:
	ai = ai + 16
	a5 = a5 - 1
	y = a8
	z = a9
	goto af
ab:
	if bS&1073740800 != 0 {
		t = k
		u = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn4679(m, bR)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	t = k
	u = l
	goto d
ac:
	m.StepsLeft = b - 1
	cM = Fn4670(m, l)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aT = 0
	aU = cM
	goto ad
ae:
	bV = 13690504
	cP = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j-28)))
	cR = *(*int32)(unsafe.Add(a, uint32(j-32)))
	L = cR
	aV = cQ * 24
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bZ
	c3 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = (c3 - bZ) >> 4
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = c4
	aY = c5
	n = J
	o = K
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		r = n
		p = o
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if a0&512 == 0 {
		v = n
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = a0 & -131073
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 <= -1073741825 {
		goto al
	}
	if a0&65536 != 0 {
		v = n
		w = o
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c7 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(b2) < 1073741824 {
		v = n
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b2 & 1073741823
	if n == 1022 {
		goto am
	}
	a1 = n
	a2 = o
an:
	*(*int32)(unsafe.Add(a, uint32(a2+a1<<2)+8)) = N
	v = a1 + 1
	w = a2
e:
	ah = ah + 32
	aY = aY - 2
	n = v
	o = w
	goto ak
aj:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if cS != 0 {
		goto ao
	}
ap:
	bY = 24
	L = L + bY
	aV = aV - bY
	goto ai
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(L+16)))
	bW = *(*int32)(unsafe.Add(a, _consts[18]))
	cU = *(*int32)(unsafe.Add(a, _consts[19]))
	if bW == cU {
		goto aq
	}
	aW = bW
ar:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(aW))) = cT << 3
	cX = *(*int32)(unsafe.Add(a, _consts[18]))
	aX = cX + 16
	*(*int32)(unsafe.Add(a, _consts[18])) = aX
	cY = *(*int32)(unsafe.Add(a, _consts[19]))
	if cY == aX {
		goto as
	}
	bX = aX
at:
	*(*int32)(unsafe.Add(a, uint32(bX))) = L
	c1 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = 13
	c2 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = c2 + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4678(m, bV)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[18]))
	aW = cW
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4678(m, bV)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[18]))
	bX = c0
	goto at
al:
	if b1&1073740800 != 0 {
		v = n
		w = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn4679(m, b0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	v = n
	w = o
	goto e
am:
	m.StepsLeft = b - 1
	c8 = Fn4670(m, o)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a1 = 0
	a2 = c8
	goto an
ag:
	m.StepsLeft = b - 1
	de = Fn4670(m, z)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a6 = 0
	a7 = de
	goto ah
U:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = di
	goto V
p:
	A = A + 24
	am = am - 1
	goto T
W:
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	bb = dm
	goto X
Y:
	m.StepsLeft = b - 1
	dp = Fn4670(m, ap)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bc = 0
	bd = dp
	goto Z
au:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cb & 1073741823
	W = U
	au = at
	av = ar
	aw = as
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = W + 16
	ay = au - 1
	if ay == 0 {
		H = V
		g = av
		h = aw
		goto g
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(W+25))))
	if dv&2 == 0 {
		W = ax
		au = ay
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(ax)))
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	cc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(cc) <= 1073741823 {
		W = ax
		au = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cc & 1073741823
	if av == 1022 {
		goto av
	}
	bg = av
	bh = aw
aw:
	*(*int32)(unsafe.Add(a, uint32(bh+bg<<2)+8)) = X
	W = ax
	au = ay
	av = bg + 1
	aw = bh
	goto j
R:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = du + 1
	cb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if 1073741824 <= uint32(cb) {
		goto au
	}
	goto S
av:
	m.StepsLeft = b - 1
	dx = Fn4670(m, aw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bg = 0
	bh = dx
	goto aw
M:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if bi == 0 {
		goto O
	}
	ce = 1021
	cf = bi
	cg = bi + 4092
	goto N
k:
	goto D
z:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if dX&2 == 0 {
		i = d
		q = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if -1073741825 < cq {
		i = d
		q = e
		goto b
	}
	cr = cq&1073741823 | 1073741824
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cr
	f = bG
	s = cr
	goto w
n:
	cm = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if dO&4 != 0 {
		aI = aB
		bH = cm
		bI = cn
		aJ = aC
		goto k
	}
	F = cm
	aD = cn
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 0 {
		i = aB
		q = aC
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if dP == 12 {
		goto ay
	}
	bA = F
az:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+9)))
	if dR&2 == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	co = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if -1073741825 < co {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = co&1073741823 | 1073741824
	aE = aB
	ab = F
	aF = aD
	aG = aC
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + 24
	aH = aF - 1
	if aH == 0 {
		G = bB
		d = aE
		e = aG
		goto f
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+32))))
	if dS == 12 {
		goto aA
	}
	bC = ac
aB:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+9)))
	if dU&2 == 0 {
		ab = ac
		aF = aH
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if -1073741824 <= cp {
		ab = ac
		aF = aH
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = cp&1073741823 | 1073741824
	if aG == 1022 {
		goto aC
	}
	bE = aE
	bF = aG
aD:
	*(*int32)(unsafe.Add(a, uint32(bE+bF<<2)+8)) = bD
	aE = bE
	ab = ac
	aF = aH
	aG = bF + 1
	goto l
y:
	if s&512 != 0 {
		i = d
		q = e
		goto b
	}
	if s&128 == 0 {
		Y = d
		Z = e
		goto t
	}
	m.StepsLeft = b - 1
	Fn4639(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	B = d
	bj = dC
	bk = dB
	C = e
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		Y = B
		Z = C
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+9)))
	if dD&2 == 0 {
		bo = B
		bp = C
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if -1073741825 < cj {
		bo = B
		bp = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cj&1073741823 | 1073741824
	if C == 1022 {
		goto aF
	}
	bm = B
	bn = C
aG:
	*(*int32)(unsafe.Add(a, uint32(bm+bn<<2)+8)) = bl
	bo = bm
	bp = bn + 1
u:
	B = bo
	bj = bj - 1
	bk = bk + 16
	C = bp
	goto aE
t:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+88))
	m.StepsLeft = b - 1
	aa = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == 0 {
		aI = Y
		bH = bq
		bI = br
		aJ = Z
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if -1073741825 < ck {
		aI = Y
		bH = bq
		bI = br
		aJ = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ck&1073741823 | 1073741824
	if Z == 1022 {
		goto aH
	}
	bs = Y
	bt = Z
aI:
	*(*int32)(unsafe.Add(a, uint32(bs+bt<<2)+8)) = aa
	D = bs
	az = bq
	bu = br
	E = bt + 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == 0 {
		aA = aa
		aB = D
		aC = E
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(az+9))))
	if dL&2 == 0 {
		by = D
		bz = E
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if -1073741825 < cl {
		by = D
		bz = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cl&1073741823 | 1073741824
	if E == 1022 {
		goto aK
	}
	bw = D
	bx = E
aL:
	*(*int32)(unsafe.Add(a, uint32(bw+bx<<2)+8)) = bv
	by = bw
	bz = bx + 1
v:
	D = by
	az = az + 16
	bu = bu - 1
	E = bz
	goto aJ
aF:
	m.StepsLeft = b - 1
	dE = Fn4670(m, B)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bm = dE
	bn = 0
	goto aG
aH:
	m.StepsLeft = b - 1
	dJ = Fn4670(m, Y)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bs = dJ
	bt = 0
	goto aI
aK:
	m.StepsLeft = b - 1
	dM = Fn4670(m, D)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bw = dM
	bx = 0
	goto aL
ay:
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bA = dQ
	goto az
s:
	F = F + 24
	aD = aD - 1
	goto ax
aA:
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	bC = dT
	goto aB
aC:
	m.StepsLeft = b - 1
	dV = Fn4670(m, aE)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bE = dV
	bF = 0
	goto aD
aM:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cs&1073741823 | 1073741824
	aL = aI
	ae = ad
	aM = aK
	aN = aJ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = ae + 16
	aP = aM - 1
	if aP == 0 {
		G = bJ
		d = aL
		e = aN
		goto f
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+25))))
	if dZ&2 == 0 {
		ae = aO
		aM = aP
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aO)))
	ct = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if -1073741824 <= ct {
		ae = aO
		aM = aP
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ct&1073741823 | 1073741824
	if aN == 1022 {
		goto aN
	}
	bL = aL
	bM = aN
aO:
	*(*int32)(unsafe.Add(a, uint32(bL+bM<<2)+8)) = bK
	aL = bL
	ae = aO
	aM = aP
	aN = bM + 1
	goto m
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	cs = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if cs <= -1073741825 {
		goto aM
	}
	goto G
aN:
	m.StepsLeft = b - 1
	d0 = Fn4670(m, aL)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bL = d0
	bM = 0
	goto aO
A:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN == 0 {
		goto C
	}
	cv = bN
	cw = 1021
	cx = bN + 4092
	goto B
}
func Fn8378(m *base.Module, l0 int32) int32 {
	return 64
}
func Fn14619(m *base.Module, l0 int32) {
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
	Fn14552(m, l0, 8394952)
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
	Fn14552(m, l0, 8466335)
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
	Fn14554(m, l0, 8444587)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14671(m, l0)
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
	Fn14672(m, l0, l0+548, E, ah)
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
	Fn14672(m, l0, l0+564, E, bn)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14672(m, l0, l0+560, E, aM)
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
	b1 = Fn14548(m, l0, 256)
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
	b2 = Fn14548(m, l0, 256)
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
	b3 = Fn14548(m, l0, 256)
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
	nY = Fn18512(m, base.F64_div(do, iK), base.F64_mul(base.F64_convert_i32_s(ah), float64(1e-05)))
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
	nZ = Fn18512(m, base.F64_div(dp, iL), base.F64_mul(base.F64_convert_i32_s(bn), float64(1e-05)))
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
	n0 = Fn18512(m, base.F64_div(dq, iM), base.F64_mul(base.F64_convert_i32_s(aM), float64(1e-05)))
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
	g = Fn14547(m, l0, int32(4)<<(uint(e)%32))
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
	k3 = Fn14548(m, l0, 512)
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
	n1 = Fn18512(m, base.F64_div(base.F64_convert_i32_u(am&ca+128), iP), iO)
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
	Fn14552(m, l0, 8665561)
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
	Fn14554(m, l0, 8408138)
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
	n2 = Fn18512(m, base.F64_div(base.F64_convert_i32_u(bs), iQ), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gB = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n2, iQ), float64(0.5))))
	goto dY
dZ:
	iR = float64(255)
	m.StepsLeft = b - 1
	n3 = Fn18512(m, base.F64_div(base.F64_convert_i32_u(ci), iR), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gC = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n3, iR), float64(0.5))))
	goto d0
d1:
	iS = float64(255)
	m.StepsLeft = b - 1
	n4 = Fn18512(m, base.F64_div(base.F64_convert_i32_u(cj), iS), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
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
	n5 = Fn18512(m, base.F64_div(base.F64_convert_i32_u(bt), iT), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gE = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n5, iT), float64(0.5))))
	goto d4
d5:
	iU = float64(255)
	m.StepsLeft = b - 1
	n6 = Fn18512(m, base.F64_div(base.F64_convert_i32_u(cn), iU), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gF = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n6, iU), float64(0.5))))
	goto d6
d7:
	iV = float64(255)
	m.StepsLeft = b - 1
	n7 = Fn18512(m, base.F64_div(base.F64_convert_i32_u(co), iV), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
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
	oj = Fn18512(m, base.F64_div(base.F64_convert_i32_u(a0), i7), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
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
	ol = Fn18512(m, base.F64_div(base.F64_convert_i32_u(a1), i9), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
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
	on = Fn18512(m, base.F64_div(base.F64_convert_i32_u(a2), jb), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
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
	n9 = Fn18512(m, base.F64_div(base.F64_convert_i32_u(aW), iX), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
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
	n8 = Fn18512(m, base.F64_div(base.F64_convert_i32_u(aW), iW), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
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
	ob = Fn18512(m, base.F64_div(base.F64_convert_i32_u(aX), iZ), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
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
	oa = Fn18512(m, base.F64_div(base.F64_convert_i32_u(aX), iY), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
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
	od = Fn18512(m, base.F64_div(base.F64_convert_i32_u(k), i1), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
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
	of = Fn18512(m, base.F64_div(base.F64_convert_i32_u(aY), i3), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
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
	oh = Fn18512(m, base.F64_div(base.F64_convert_i32_u(aZ), i5), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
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
	oc = Fn18512(m, base.F64_div(base.F64_convert_i32_u(k), i0), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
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
	oe = Fn18512(m, base.F64_div(base.F64_convert_i32_u(aY), i2), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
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
	og = Fn18512(m, base.F64_div(base.F64_convert_i32_u(aZ), i4), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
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
	oi = Fn18512(m, base.F64_div(base.F64_convert_i32_u(a0), i6), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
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
	ok = Fn18512(m, base.F64_div(base.F64_convert_i32_u(a1), i8), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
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
	om = Fn18512(m, base.F64_div(base.F64_convert_i32_u(a2), ja), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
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
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[20]))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[21]))))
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
	Fn14546(m, l0, nF)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto b
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	m.StepsLeft = b - 1
	Fn14546(m, l0, nH)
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
	nM = Fn14548(m, l0, a4)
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
	iB = Fn14548(m, l0, a4)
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
	nK = Fn14547(m, l0, a4)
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
	Fn14552(m, l0, nW)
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
	nS = Fn14620(m, l0, 1229209940)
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
	Fn14546(m, l0, iH)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto b
	}
	goto aj
	goto aj
}
func Fn15170(m *base.Module, l0 int32) int32 {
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
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[22]))))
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
	kp = int32(*(*int8)(unsafe.Add(a, uint32(gN)+uint32(_consts[23]))))
	m.StepsLeft = c - 1
	Fn15173(m, kp, ce)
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
	gy = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[24]))))
	kl = int32(*(*int8)(unsafe.Add(a, uint32(gy)+uint32(_consts[25]))))
	dH = gx + kl
	if 26 < uint32(dH) {
		goto ax
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[26]))))
	if km != gx&255 {
		goto ax
	}
	gz = dH + 11414752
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 10629580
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
	W = Fn18597(m, an*17+15)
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
	Fn18598(m, z)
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
	al = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[27]))))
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
	jz = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[28]))))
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
	jx = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[29]))))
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
	jy = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[26]))))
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
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[30]))))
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
	if jp != 9846 {
		goto I
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jq != 9847 {
		goto I
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jr != 9848 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if js != 9849 {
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
	Fn4966(m, jv)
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
	kK = Fn289(m, d, 0)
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
	ee = 8857056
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
	hw = Fn18569(m, d, 0, 10)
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
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cQ&255)+uint32(_consts[31]))))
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
	au = Fn5014(m, at&-8+24)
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
	ad = Fn5026(m, ac&-8+24)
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
	hE = *(*int32)(unsafe.Add(a, _consts[5]))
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
	e8 = Fn15169(m, b, 4, 1)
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
	c7 = Fn15169(m, b, 4, 1)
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
	eV = Fn15169(m, b, 3, 1)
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
	h4 = Fn15169(m, b, 2, 1)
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
	fJ = Fn15169(m, b, 4, 1)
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
	dn = Fn15169(m, b, 4, 1)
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
	fu = Fn15169(m, b, 3, 1)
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
	iJ = Fn15169(m, b, 2, 1)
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
	if gs == 9851 {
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
	if jI&1&base.B2i32(gk == 9850) != 0 {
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
	gz = gy + 11414890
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
	Fn15173(m, gY, cp+3424)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto d
	}
	goto bu
fQ:
	ks = int32(*(*int8)(unsafe.Add(a, uint32(co)+uint32(_consts[29]))))
	gY = ks
	goto fR
bw:
	ku = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	kv = int32(*(*int8)(unsafe.Add(a, uint32(ku)+uint32(_consts[23]))))
	m.StepsLeft = c - 1
	Fn15173(m, kv, dJ)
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
	Fn18598(m, cn)
	a = m.M
	c = m.StepsLeft
	goto by
}
func Fn16623(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ks, al, kt, f, c, d, h, n, s, o, p, q, t, ku, kv, kw int32
	var kx, fb, ky, kz, kA, fc, fd, kB, fe, aJ, kC, kD, kE, ff, cP, cQ int32
	var am, aK, kF, kG, kH, kI, kJ, kK, fg, kL, kM, kN, kO, kP, kQ, bm int32
	var kR, kS, kT, X, fh, kU, kV, kW, kX, kY, bn, fi, aL, kZ, bo, k0 int32
	var k1, k2, k3, fj, fk, k4, fl, fm, k5, k6, k7, fn, bp, aM, an, k8 int32
	var k9, fo, cR, aN, la, lb, lc, ld, cS, le, lf, cT, cU, fp, lg, lh int32
	var li, lj, fq, fr, fs, ft, lk, cV, ll, lm, fu, ln, fv, fw, ao, e int32
	var ap, aO, lo, lp, lq, lr, ls, lt, fx, lu, lv, lw, lx, ly, lz, bq int32
	var lA, fy, lB, lC, lD, fz, lE, lF, lG, fA, lH, br, fB, fC, lI, fD int32
	var lJ, lK, lL, g, bs, aP, aq, lM, lN, fE, aQ, ar, lO, lP, fF, lQ int32
	var lR, aR, lS, cW, fG, lT, lU, fH, lV, lW, lX, bt, lY, aS, lZ, bu int32
	var l1, l2, l3, l4, l5, l6, l7, l8, fI, l9, ma, mb, mc, md, me, mf int32
	var mg, mh, fJ, fK, mi, mj, fL, bv, fM, fN, fO, mk, fP, bw, fQ, fR int32
	var fS, fT, fU, ml, mm, mn, mo, cX, mp, mq, fV, fW, aT, mr, bx, ms int32
	var mt, mu, mv, mw, as, mx, by, my, mz, fX, mA, mB, mC, mD, cY, mE int32
	var bz, mF, mG, mH, mI, mJ, mK, mL, cZ, mM, C, mN, c0, bA, fY, fZ int32
	var f0, c1, f1, c2, v, aU, f2, mO, mP, mQ, f3, mR, mS, c3, z, c4 int32
	var bB, f4, f5, f6, H, c5, c6, bC, f7, f8, f9, c7, mT, c8, mU, bD int32
	var mV, c9, mW, ga, gb, gc, mX, da, gd, mY, mZ, m0, m1, ge, gf, m2 int32
	var m3, m4, gg, gh, m5, m6, at, gi, m7, aV, m8, gj, m9, na, nb, gk int32
	var nc, nd, ne, nf, db, gl, gm, ng, gn, dc, I, nh, aW, gp, ae, gq int32
	var dd, bE, J, de, aX, aY, bF, bG, A, af, ni, nj, nk, gr, nl, nm int32
	var bH, gs, nn, gt, bI, bJ, au, gu, gv, av, bK, gw, no, np, df, gx int32
	var nq, gy, nr, dg, dh, bL, gz, gA, ns, nt, di, dj, dk, gB, gC, bM int32
	var gD, bN, bO, nu, gE, nv, nw, nx, dl, gF, gG, gH, dm, gI, dn, do int32
	var gJ, ny, gK, gL, dp, dq, gM, gN, nz, nA, gO, bP, dr, nB, nC, gP int32
	var gQ, gR, gS, aZ, a0, gT, gU, ds, nD, gV, nE, gW, dt, nF, du, nG int32
	var nH, gX, gY, gZ, g0, nI, nJ, nK, dv, g1, g2, g3, nL, a1, g4, bQ int32
	var bR, g5, g6, g7, bS, bT, ag, nM, nN, dw, g8, g9, ha, nO, hb, hc int32
	var nP, hd, nQ, dx, he, hf, nR, nS, nT, nU, hg, hh, nV, hi, hj, Y int32
	var aa, dy, bU, aw, dz, nW, hk, hl, hm, hn, ho, dA, dB, dC, hp, nX int32
	var dD, bV, hq, bW, hr, nY, nZ, hs, ht, dE, hu, n0, n1, hv, dF, n2 int32
	var bX, dG, bY, hw, bZ, hx, b0, hy, n3, n4, hz, hA, dH, a2, hB, n5 int32
	var n6, hC, dI, n7, n8, hD, hE, n9, hF, x, hG, a3, ax, hH, hI, hJ int32
	var hK, oa, hL, hM, hN, hO, ob, hP, dJ, hQ, oc, od, oe, hR, dK, b1 int32
	var dL, b2, a4, hS, hT, of, og, dM, hU, hV, dN, hW, hX, oh, b3, hY int32
	var hZ, dO, h0, ah, b4, b5, dP, b6, h1, ay, a5, oi, oj, ok, ol, om int32
	var on, h2, oo, op, oq, or, os, ot, ab, ou, ov, h3, h4, ow, ox, h5 int32
	var dQ, oy, u, b7, a6, az, oz, oA, h6, a7, h7, oB, oC, oD, oE, dR int32
	var oF, oG, dS, h8, h9, oH, oI, oJ, oK, oL, oM, ia, dT, ib, ic, id int32
	var b8, ie, b9, ca, oN, oO, dU, oP, oQ, ig, oR, oS, ih, oT, oU, dV int32
	var ii, ij, dW, dX, ik, oV, oW, il, im, in, K, io, a8, ip, iq, oX int32
	var oY, oZ, o0, ir, dY, dZ, cb, cc, d0, o1, o2, is, o3, o4, d1, o5 int32
	var o6, o7, o8, d2, it, d3, iu, iv, cd, d4, o9, ce, pa, iw, ix, iy int32
	var pb, pc, pd, pe, iz, pf, iA, pg, j, d5, d6, cf, iB, iC, iD, iE int32
	var ph, iF, pi, pj, pk, pl, d7, cg, pm, pn, ch, iG, Z, ci, iH, cj int32
	var d8, d9, po, ea, iI, eb, iJ, ec, pp, pq, iK, ck, a9, iL, cl, pr int32
	var ed, iM, ai, ee, ps, pt, pu, pv, iN, iO, pw, px, py, iP, pz, pA int32
	var iQ, pB, pC, iR, pD, ef, eg, ba, iS, iT, iU, pE, iV, eh, cm, aj int32
	var iW, iX, aA, iY, iZ, ei, bb, pF, pG, pH, i0, pI, pJ, pK, D, i1 int32
	var pL, pM, pN, bc, bd, ej, cn, pO, ek, el, pP, pQ, i2, i3, aB, em int32
	var co, i4, pR, i5, i6, pS, pT, pU, i7, cp, i8, i9, en, eo, ja, pV int32
	var ep, jb, eq, ac, pW, pX, pY, pZ, p0, p1, p2, p3, jc, jd, er, p4 int32
	var p5, p6, es, cq, aC, cr, aD, et, p7, je, jf, p8, jg, p9, jh, ji int32
	var qa, jj, jk, jl, aE, eu, qb, aF, jm, be, jn, qc, jo, qd, qe, jp int32
	var jq, jr, qf, qg, js, qh, jt, w, y, ad, ju, i, qi, qj, ev, qk int32
	var cs, ew, ql, ex, jv, jw, ct, jx, ey, qm, qn, cu, bf, qo, qp, ez int32
	var eA, cv, qq, jy, cw, eB, jz, qr, qs, eC, jA, bg, eD, jB, jC, qt int32
	var cx, bh, jD, qu, eE, jE, qv, qw, qx, qy, qz, qA, eF, eG, jF, cy int32
	var qB, qC, qD, qE, eH, qF, qG, qH, jG, qI, jH, qJ, qK, qL, qM, qN int32
	var jI, jJ, eI, jK, bi, cz, jL, qO, qP, qQ, qR, qS, jM, qT, qU, qV int32
	var qW, qX, jN, jO, jP, qY, qZ, q0, jQ, q1, aG, q2, q3, q4, q5, q6 int32
	var jR, q7, q8, q9, ra, eJ, rb, eK, jS, jT, rc, jU, jV, rd, re, jW int32
	var rf, aH, jX, eL, eM, jY, eN, rg, rh, ri, rj, eO, jZ, j0, j1, rk int32
	var j2, j3, j4, j5, rl, j6, j7, rm, eP, j8, eQ, j9, k, l, eR, rn int32
	var ro, rp, rq, rr, rs, rt, ru, rv, rw, cA, aI, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, eS, ka, kb, bj, rx, cM, ry, rz, rA, kc int32
	var eT, kd, ke, bk, rB, cN, rC, rD, rE, kf, eU, eV, eW, eX, L, eY int32
	var eZ, e0, e1, e2, e3, e4, rF, rG, rH, rI, rJ, rK, kg, rL, rM, kh int32
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int32
	var E, N, O, F, P, Q, G, R, S, T, U, r3, bl, r4, cO, r5 int32
	var r6, r7, r8, ki, r9, e5, e6, e7, e8, e9, kj, kk, kl, km, kn, ko int32
	var V, W, r, sa, sb, sc, sd, se, sf, kp, sg, sh, kq, si, sj, sk int32
	var sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx int32
	var ak, B, fa, kr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = le, mz, mC, mK, od, oF, qw, rr, rt, rH, rJ, rL, rR, rX, rZ, sc
	_, _, _, _, _ = se, sg, sm, ss, su
	ks = m.G0
	al = ks - 464
	m.G0 = al
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = l0
	c = al
	d = kt
	h = 0
	n = al + 264
	s = l0 + 120
	o = al + 404
	p = al + 316
	q = al + 240
	t = l0 + 72
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 0 <= ku {
		goto p
	}
	m.StepsLeft = b - 1
	kv = Fn16618(m, d)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if kv == 0 {
		goto p
	}
	V = c
	W = 0
	r = h
c:
	if r == 0 {
		goto q
	}
	sa = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(r) < uint32(sa) {
		goto r
	}
	sb = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(sb) <= uint32(r) {
		goto r
	}
	sc = 13710616
	sd = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(r))) = sd
	*(*int32)(unsafe.Add(a, _consts[34])) = r
	se = 13710256
	sf = *(*int32)(unsafe.Add(a, _consts[35]))
	kp = 1
	*(*int32)(unsafe.Add(a, _consts[35])) = sf - kp
	sg = 13710620
	sh = *(*int32)(unsafe.Add(a, _consts[36]))
	kq = sh + kp
	*(*int32)(unsafe.Add(a, _consts[36])) = kq
	si = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[38])) = base.B2i32(kq < si)
q:
	m.G0 = V + 464
	m.StepsLeft = b
	return W
p:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if kx == 0 {
		goto ae
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if fd != 0 {
		cV = fd
		goto s
	}
	kB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(kB)+8))
	if fe != 0 {
		goto af
	}
ag:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	am = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(am)+20))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(am)+28)))
	if kF&4 == cP {
		goto t
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	kH = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(kG) < uint32(kH) {
		goto t
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aK)+104))
	if kI == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	kJ = Fn16321(m, am)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	bm = kJ
u:
	if bm != 0 {
		fs = bm
		goto v
	}
ah:
	kR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	kS = Fn16530(m, cQ, c+200, c+416, kR, 0)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = kS
	X = *(*int32)(unsafe.Add(a, uint32(c)+200))
	fh = c + 224
	m.StepsLeft = b - 1
	Fn16657(m, d, X, fh)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+17)))
	if kV != 0 {
		goto ai
	}
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bn != 0 {
		goto ak
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	fj = k3 << 1
	if fj != 0 {
		goto al
	}
am:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	fl = k4 << 2
	if fl != 0 {
		goto an
	}
ao:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(k5)
	k6 = *(*int32)(unsafe.Add(a, uint32(X)+56))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	fn = k7 & 247
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+56))
	an = *(*int32)(unsafe.Add(a, uint32(d)+52))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+24)))
	if k8&12 == 0 {
		goto w
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(an)+40))
	fo = k9 - bp
	if fo == 0 {
		goto w
	}
	base.MemoryFill(m, bp+aM, int32(0), fo)
w:
	cR = 0
	aN = bp + aM
	*(*uint8)(unsafe.Add(a, uint32(aN)+7)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(aN)+1)) = cR
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(fn)
	la = *(*int32)(unsafe.Add(a, uint32(an)+40))
	lb = int32(uint32(la) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aN)+5)) = uint8(lb)
	lc = *(*int32)(unsafe.Add(a, uint32(an)+40))
	*(*uint8)(unsafe.Add(a, uint32(aN)+6)) = uint8(lc)
	ld = *(*int32)(unsafe.Add(a, uint32(an)+40))
	cS = bp + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = (ld - cS) & 65535
	m.StepsLeft = b - 1
	le = Fn16521(m, d, fn)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cS + aM
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cT)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(cT)
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cU)
	fp = *(*int32)(unsafe.Add(a, uint32(an)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aM + fp
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aM + lg
	lh = fp - cU
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(lh)
	li = *(*int32)(unsafe.Add(a, uint32(d)+56))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+416))
	fr = 16711935
	*(*int32)(unsafe.Add(a, uint32(li+lj)+8)) = base.I32_rotr(fq&fr, int32(8)) | base.I32_rotr(fq, int32(24))&fr
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+70)) = cT
	*(*uint8)(unsafe.Add(a, uint32(f)+68)) = uint8(cU)
	e5 = f
	e6 = X
	e7 = c
	e8 = cR
	e9 = h
	kj = n
	kk = s
	kl = o
	km = p
	kn = q
	ko = t
ap:
	*(*int32)(unsafe.Add(a, uint32(e5)+116)) = e6
	if e8 == 0 {
		f = e5
		c = e7
		d = e6
		h = e9
		n = kj
		s = kk
		o = kl
		p = km
		q = kn
		t = ko
		goto ad
	}
	V = e7
	W = e8
	r = e9
	goto c
a:
	m.StepsLeft = b
	return 0
s:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+72))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+32))
	if 2 <= lm {
		goto aq
	}
	fv = 1
	fw = base.I32_extend8_s(cV) - fv
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(t+fw<<(uint(fv)%32)))))
	e = *(*int32)(unsafe.Add(a, uint32(s+fw<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+28)))
	if lo&4 == 0 {
		goto x
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	lq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if uint32(lp) < uint32(lq) {
		goto x
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aO)+104))
	if lr == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	ls = Fn16321(m, ap)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	bq = ls
y:
	if bq != 0 {
		E = f
		N = c
		O = bq
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
ar:
	lA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if lA < 0 {
		goto as
	}
at:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if lC == 0 {
		goto e
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if lD != 1 {
		goto e
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if fz != lE {
		goto e
	}
	lF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if lF == 1 {
		goto e
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if lG != ao {
		goto e
	}
	if fz == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fB = 0
	m.StepsLeft = b - 1
	fC = Fn16530(m, br, c+200, c+384, fB, fB)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if fC != 0 {
		E = f
		N = c
		O = fC
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fD
	lJ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	m.StepsLeft = b - 1
	lK = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, d, fD)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(lK)
	g = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+52))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+24)))
	if lM&12 == 0 {
		goto z
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	fE = lN - bs
	if fE == 0 {
		goto z
	}
	base.MemoryFill(m, bs+aP, int32(0), fE)
z:
	aQ = bs + aP
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+7)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(aQ)+1)) = ar
	lO = 13
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(lO)
	lP = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	fF = 8
	lQ = int32(uint32(lP) >> (uint(fF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+5)) = uint8(lQ)
	lR = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+6)) = uint8(lR)
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(ar)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 10721
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 10722
	lS = 257
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(lS)
	cW = bs + fF
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cW + aP
	fG = *(*int32)(unsafe.Add(a, uint32(g)+52))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+21)))
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(lT)
	lU = *(*int32)(unsafe.Add(a, uint32(fG)+30))
	*(*int32)(unsafe.Add(a, uint32(g)+14)) = lU
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aP + fH
	lV = fH - aR
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(lV)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ar)
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(ar)
	lW = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = (lW - cW) & 65535
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = d
	lX = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = lX
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = c + 352
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 320
	m.StepsLeft = b - 1
	bt = Fn16658(m, c+224, ar, aR, g)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = bt
	if bt != 0 {
		goto av
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(br)+40))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+18)))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+320)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l3 - (l4 + l5) - 2
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	if l6 == 0 {
		goto A
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	l8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = c + 416
	m.StepsLeft = b - 1
	Fn16539(m, br, l7, 5, l8, fI)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(c)+320)))
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if uint32(ma) <= uint32(mb) {
		goto A
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+352))
	m.StepsLeft = b - 1
	Fn16541(m, g, g, mc, fI)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
A:
	me = *(*int32)(unsafe.Add(a, uint32(d)+56))
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	mg = *(*int32)(unsafe.Add(a, uint32(d)+64))
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	fJ = 1
	fK = mg + mh<<(uint(fJ)%32)
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fK-2))))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(fK-fJ))))
	fL = me + mf&(mi<<8|mj)
	bv = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = bv + fL
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fM + fN
	fO = bv + fN
	mk = int32(*(*int8)(unsafe.Add(a, uint32(fM))))
	if 0 <= mk {
		goto ax
	}
	if uint32(bv) < 8 {
		bv = fO
		goto aw
	}
ax:
	fP = fL + fO
	bw = 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = bw + fP
	fR = fQ - 3
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fR
	fS = int32(*(*int8)(unsafe.Add(a, uint32(fQ-4))))
	*(*uint8)(unsafe.Add(a, uint32(c+187+bw))) = uint8(fS)
	fT = bw + 1
	if 0 <= fS {
		goto az
	}
	if uint32(fR) < uint32(fP+9) {
		bw = fT
		goto ay
	}
az:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if fU == 0 {
		goto aA
	}
	cX = fU
aB:
	mp = *(*int32)(unsafe.Add(a, uint32(e)+56))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+384))
	fW = 16711935
	*(*int32)(unsafe.Add(a, uint32(mp+mq)+8)) = base.I32_rotr(fV&fW, int32(8)) | base.I32_rotr(fV, int32(24))&fW
	aT = *(*int32)(unsafe.Add(a, uint32(g)+72))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+28)))
	if mr&32 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn16289(m, aT)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	E = f
	N = c
	O = cX
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
d:
	r3 = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(r3)
	bl = *(*int32)(unsafe.Add(a, uint32(F)+72))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+28)))
	if r4&32 != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn16289(m, bl)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
aE:
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+68)))
	ki = r8 - 1
	*(*uint8)(unsafe.Add(a, uint32(E)+68)) = uint8(ki)
	r9 = *(*int32)(unsafe.Add(a, uint32(G+base.I32_extend8_s(ki)<<2)))
	e5 = E
	e6 = r9
	e7 = N
	e8 = O
	e9 = P
	kj = Q
	kk = G
	kl = R
	km = S
	kn = T
	ko = U
	goto ap
ae:
	fb = 0
	ky = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+40))
	if ky*3 <= kA<<1 {
		V = c
		W = fb
		r = h
		goto c
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if fc == 0 {
		V = c
		W = fb
		r = h
		goto c
	}
	cV = fc
	goto s
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 83295
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8557890
	ft = 11
	m.StepsLeft = b - 1
	Fn16233(m, ft, 8777808, c+160)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	V = c
	W = ft
	r = h
	goto c
af:
	aJ = fe
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == aJ {
		goto B
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if kC != 0 {
		goto B
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)+116))
	kE = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if kD == kE {
		goto aF
	}
B:
	ff = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if ff != 0 {
		aJ = ff
		goto aG
	}
	goto ag
v:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	V = c
	W = fs
	r = h
	goto c
t:
	fg = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if fg != 0 {
		fs = fg
		goto v
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aK)+156))
	kM = *(*int32)(unsafe.Add(a, uint32(aK)+168))
	if uint32(kM) < uint32(kL) {
		goto aH
	}
	m.StepsLeft = b - 1
	kP = Fn16323(m, am)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	bm = kP
	goto u
aH:
	m.StepsLeft = b - 1
	kN = Fn16322(m, am)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bm = kN
	goto u
ai:
	kW = *(*int32)(unsafe.Add(a, uint32(c)+416))
	kX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn16539(m, cQ, kW, 5, kX, fh)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto aj
ak:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = fi
	if X == fi {
		V = c
		W = bn
		r = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X)+72))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+28)))
	if kZ&32 != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn16289(m, aL)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	V = c
	W = bn
	r = h
	goto c
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	k0 = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	*(*int32)(unsafe.Add(a, uint32(bo)+144)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	*(*int32)(unsafe.Add(a, uint32(bo)+128)) = k1 - 1
	V = c
	W = bn
	r = h
	goto c
al:
	fk = 28
	base.MemoryCopy(m, X+fk, d+fk, fj)
	goto am
an:
	fm = 36
	base.MemoryCopy(m, X+fm, d+fm, fl)
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 83355
	*(*int32)(unsafe.Add(a, uint32(c))) = 8557890
	fu = 11
	m.StepsLeft = b - 1
	Fn16233(m, fu, 8777808, c)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	V = c
	W = fu
	r = h
	goto c
x:
	fx = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	if fx != 0 {
		E = f
		N = c
		O = fx
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aO)+156))
	lv = *(*int32)(unsafe.Add(a, uint32(aO)+168))
	if uint32(lv) < uint32(lu) {
		goto aJ
	}
	m.StepsLeft = b - 1
	ly = Fn16323(m, ap)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	bq = ly
	goto y
aJ:
	m.StepsLeft = b - 1
	lw = Fn16322(m, ap)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	bq = lw
	goto y
as:
	m.StepsLeft = b - 1
	fy = Fn16618(m, e)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if fy != 0 {
		E = f
		N = c
		O = fy
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
	goto at
e:
	mw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(mw)+36))
	mx = *(*int32)(unsafe.Add(a, _consts[39]))
	if mx < as {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, _consts[34]))
	if by == 0 {
		goto C
	}
	my = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, _consts[34])) = my
	mz = 13710620
	fX = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = fX - 1
	mA = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[38])) = base.B2i32(fX <= mA)
	mB = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(mB) < uint32(as) {
		goto aK
	}
aL:
	mC = 13710256
	mD = *(*int32)(unsafe.Add(a, _consts[35]))
	cY = mD + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = cY
	mE = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(cY) <= uint32(mE) {
		C = by
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = cY
	C = by
g:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = c0
	*(*uint8)(unsafe.Add(a, uint32(c)+312)) = uint8(c0)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 9223372032559808512
	if C == c0 {
		goto aM
	}
	bA = mN & 1
	fY = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	c1 = fZ + f0
	if 2 <= uint32(c1) {
		goto aN
	}
	v = c1
	aU = 0
aO:
	f2 = aU - f0 + v
	if fZ == f2 {
		goto aP
	}
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	mQ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f3 = mQ + f2<<1
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+1)))
	c3 = fY + mP&(mR<<8|mS)
aQ:
	z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	c4 = 1
	bB = v + c4
	f4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f5 = 16711935
	f6 = aU - c4
	H = v << 2
	c5 = (f6 + v) << (uint(c4) % 32)
	c6 = base.I32_rotr(f4&f5, int32(8)) | base.I32_rotr(f4, int32(24))&f5
	bC = v
	f7 = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = c + 448
	f9 = f8 + H
	m.StepsLeft = b - 1
	c7 = Fn16615(m, z, c6, f9, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = c7
	if c7 != 0 {
		eP = c7
		j8 = bC
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f9)))
	mU = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	if 0 <= mU {
		goto E
	}
	m.StepsLeft = b - 1
	bD = Fn16618(m, c8)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = bD
	if bD == 0 {
		goto E
	}
	c9 = 0
	if H == c9 {
		k = bD
		l = c9
		goto b
	}
	base.MemoryFill(m, f8, int32(0), H)
	k = bD
	l = c9
b:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if eR == 0 {
		cA = f
		aI = c
		cB = k
		cC = l
		cD = d
		cE = h
		cF = C
		cG = n
		cH = s
		cI = o
		cJ = p
		cK = q
		cL = t
		goto F
	}
	rn = *(*int32)(unsafe.Add(a, _consts[42]))
	if rn != 0 {
		goto aS
	}
aT:
	rv = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[rv].(func(*base.Module, int32))(m, eR)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	cA = f
	aI = c
	cB = k
	cC = l
	cD = d
	cE = h
	cF = C
	cG = n
	cH = s
	cI = o
	cJ = p
	cK = q
	cL = t
F:
	eS = aI + 448
	ka = bB
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eS)))
	if kb == 0 {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	if rx&32 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn16289(m, bj)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
G:
	kc = ka - 1
	if kc != 0 {
		eS = eS + 4
		ka = kc
		goto aU
	}
	if cC <= 0 {
		eU = cA
		eV = aI
		eW = cB
		eX = cD
		L = cE
		eY = cF
		eZ = cG
		e0 = cH
		e1 = cI
		e2 = cJ
		e3 = cK
		e4 = cL
		goto H
	}
	eT = aI + 416
	kd = cC
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eT)))
	if ke == 0 {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+28)))
	if rB&32 != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn16289(m, bk)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
I:
	kf = kd - 1
	if kf != 0 {
		eT = eT + 4
		kd = kf
		goto aW
	}
	eU = cA
	eV = aI
	eW = cB
	eX = cD
	L = cE
	eY = cF
	eZ = cG
	e0 = cH
	e1 = cI
	e2 = cJ
	e3 = cK
	e4 = cL
H:
	if L == 0 {
		goto J
	}
	rF = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(L) < uint32(rF) {
		goto K
	}
	rG = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(rG) <= uint32(L) {
		goto K
	}
	rH = 13710616
	rI = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(L))) = rI
	*(*int32)(unsafe.Add(a, _consts[34])) = L
	rJ = 13710256
	rK = *(*int32)(unsafe.Add(a, _consts[35]))
	kg = 1
	*(*int32)(unsafe.Add(a, _consts[35])) = rK - kg
	rL = 13710620
	rM = *(*int32)(unsafe.Add(a, _consts[36]))
	kh = rM + kg
	*(*int32)(unsafe.Add(a, _consts[36])) = kh
	rN = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[38])) = base.B2i32(kh < rN)
J:
	E = eU
	N = eV
	O = eW
	F = eX
	P = eY
	Q = eZ
	G = e0
	R = e1
	S = e2
	T = e3
	U = e4
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 82195
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8557890
	fA = 11
	m.StepsLeft = b - 1
	Fn16233(m, fA, 8777808, c+144)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	E = f
	N = c
	O = fA
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
aY:
	m.StepsLeft = b - 1
	Fn16289(m, aS)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	E = f
	N = c
	O = bt
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
av:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+72))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+28)))
	if lZ&32 == 0 {
		goto aY
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	l1 = *(*int32)(unsafe.Add(a, uint32(bu)+144))
	*(*int32)(unsafe.Add(a, uint32(bu)+144)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	*(*int32)(unsafe.Add(a, uint32(bu)+128)) = l2 - 1
	E = f
	N = c
	O = bt
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
aA:
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	mm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	mn = Fn16624(m, e, ml, c+187, fT, 0, mm)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	cX = mn
	goto aB
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(bx)+144))
	*(*int32)(unsafe.Add(a, uint32(bx)+144)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(bx)+128))
	*(*int32)(unsafe.Add(a, uint32(bx)+128)) = mt - 1
	E = f
	N = c
	O = cX
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
C:
	m.StepsLeft = b - 1
	bz = Fn16244(m, base.I64_extend_i32_s(as))
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if bz == 0 {
		goto aZ
	}
	mG = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	mH = m.T0[mG].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(mJ) < uint32(as) {
		goto a0
	}
a1:
	mK = 13710260
	mL = *(*int32)(unsafe.Add(a, _consts[45]))
	cZ = mL + mH
	*(*int32)(unsafe.Add(a, _consts[45])) = cZ
	mM = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(cZ) <= uint32(mM) {
		C = bz
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = cZ
	C = bz
	goto g
aK:
	*(*int32)(unsafe.Add(a, _consts[40])) = as
	goto aL
aZ:
	C = 0
	goto g
a0:
	*(*int32)(unsafe.Add(a, _consts[40])) = as
	goto a1
aM:
	eU = f
	eV = c
	eW = 7
	eX = d
	L = h
	eY = C
	eZ = n
	e0 = s
	e1 = o
	e2 = p
	e3 = q
	e4 = t
	goto H
aN:
	f1 = 0
	if ao == f1 {
		c2 = f1
		goto L
	}
	if c1 == ao {
		c2 = bA + ao - 2
		goto L
	}
	c2 = ao - 1
L:
	v = 2 - bA
	aU = c2
	goto aO
aP:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	c3 = fY + mO + 8
	goto aQ
D:
	eQ = 0
	j9 = j8<<2 + 4
	if j9 == eQ {
		k = eP
		l = eQ
		goto b
	}
	base.MemoryFill(m, c+448, int32(0), j9)
	k = eP
	l = eQ
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = c6
	ng = *(*int32)(unsafe.Add(a, uint32(z)+36))
	gn = ga + 7
	dc = gn & 2147483644
	m.StepsLeft = b - 1
	I = Fn16244(m, base.I64_extend_i32_u(ng+dc*6))
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = I
	if I == 0 {
		goto a3
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = aW
	gp = 2
	ae = I + dc<<(uint(gp)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ae
	gq = ae + dc<<1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	bE = dd << (uint(gp) % 32)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	de = 0
	aX = de
	aY = de
	bF = de
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = aX << 2
	A = *(*int32)(unsafe.Add(a, uint32(bG+(c+448))))
	af = *(*int32)(unsafe.Add(a, uint32(A)+56))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	nj = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	if ni != nk {
		goto a5
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(A)+18)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(A)+26)))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	gt = (gs + nn) << 1
	if gt != 0 {
		goto a6
	}
a7:
	bI = nm + af
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if bJ != 0 {
		goto a8
	}
	dq = bI
	gM = aY
a9:
	gN = I + gM<<2
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(A)+18)))
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	gO = af + nz + nA<<1
	if uint32(dq) < uint32(gO) {
		goto ba
	}
	gR = gN
bb:
	gS = gR - I
	aZ = gS >> 2
	*(*int32)(unsafe.Add(a, uint32(c+352+bG))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aZ
	if base.B2i32(uint32(v) <= uint32(aX))|J != 0 {
		g2 = aZ
		g3 = bF
		goto bc
	}
	a0 = ae + aZ<<1
	gT = *(*int32)(unsafe.Add(a, uint32(c+320+bG)))
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(gT)
	gU = bF + gq
	ds = gT & 65535
	if ds != 0 {
		goto bd
	}
be:
	gV = gU + bE
	*(*int32)(unsafe.Add(a, uint32(gS+I))) = gV
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	gW = nE - bE
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(gW)
	dt = ds + bF
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if nF == 0 {
		goto bf
	}
	if 3 < uint32(gW&65535) {
		dv = dt
		goto M
	}
	du = dt
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nG = 0
	*(*uint8)(unsafe.Add(a, uint32(du+gq))) = uint8(nG)
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	gX = 1
	gY = nH + gX
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(gY)
	gZ = du + gX
	if uint32(gY&65535) < 4 {
		du = gZ
		goto bg
	}
	dv = gZ
M:
	g1 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = g1
	g2 = g1
	g3 = dv
bc:
	if aX != v {
		aX = aX + 1
		aY = g2
		bF = g3
		goto a4
	}
	nL = *(*int32)(unsafe.Add(a, uint32(z)+40))
	a1 = bE + nL - 12
	g4 = 0
	bQ = g4
	bR = g4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = 2
	g6 = bQ << (uint(g5) % 32)
	g7 = n + g6
	bS = bR << (uint(g5) % 32)
	bT = *(*int32)(unsafe.Add(a, uint32(bS+(c+352))))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bT
	ag = *(*int32)(unsafe.Add(a, uint32(c+448+bS)))
	nM = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	*(*int32)(unsafe.Add(a, uint32(g6+q))) = nM
	if bQ != 0 {
		goto bi
	}
	dw = 0
bj:
	if J == 0 {
		goto bk
	}
	hb = dw
bl:
	hc = c + 320 + bS
	nP = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	hd = a1 - nP
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+12)))
	if nQ != 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(c+384+bS))) = bT
	hi = 1
	if base.B2i32(bR == v) == 0 {
		bQ = hb + hi
		bR = bR + hi
		goto bh
	}
	hj = I + gn<<2&-16
	Y = *(*int32)(unsafe.Add(a, uint32(c)+224))
	aa = 0
	dy = bB
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = aa << 2
	aw = bU + (c + 320)
	dz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dz <= a1 {
		goto bp
	}
	hk = 2
	hl = c + 384
	hm = hl + bU
	hn = aa + 1
	ho = hn << (uint(hk) % 32)
	dA = c + 320 + ho
	dB = dz
	dC = dy
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC <= hn {
		goto br
	}
	dD = dC
bs:
	bV = *(*int32)(unsafe.Add(a, uint32(hm)))
	hq = 1
	bW = bV - hq
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(ae+bW<<(uint(hq)%32)))))
	if hr != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	nY = Fn16659(m, c+224, bW)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	hs = nY
bu:
	ht = hs + 2
	dE = dB - ht
	if J != 0 {
		dF = ht
		goto N
	}
	if Y <= bV {
		dF = 0
		goto N
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(ae+bV<<1))))
	if hu != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	n0 = Fn16659(m, c+224, bV)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	hv = n0
bw:
	dF = hv + 2
N:
	*(*int32)(unsafe.Add(a, uint32(hm))) = bW
	n2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = n2 + dF
	if a1 < dE {
		dB = dE
		dC = dD
		goto bq
	}
	bX = bW
	dG = dE
	bY = dD
bx:
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if bX < Y {
		goto by
	}
bz:
	x = aa + 1
bA:
	hG = 1
	a3 = x - hG
	ax = a3
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < ax {
		goto bC
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(oh))))
	if x <= 0 {
		goto bD
	}
	hZ = 8
	dO = b3 & hZ
	if dO != 0 {
		goto bE
	}
	h0 = 12
bF:
	ah = 0
	b4 = c + 448
	b5 = c + 416
	dP = c + 352
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ah) <= uint32(v) {
		goto bH
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if bA != 0 {
		goto bI
	}
	h5 = ox
bJ:
	m.StepsLeft = b - 1
	dQ = Fn16530(m, z, c+200, c+316, h5, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = dQ
	if dQ != 0 {
		k = dQ
		l = ah
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+200))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	az = *(*int32)(unsafe.Add(a, uint32(u)+52))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(az)+24)))
	if oz&12 == 0 {
		goto O
	}
	oA = *(*int32)(unsafe.Add(a, uint32(az)+40))
	h6 = oA - b7
	if h6 == 0 {
		goto O
	}
	base.MemoryFill(m, b7+a6, int32(0), h6)
O:
	a7 = b7 + a6
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a7)+7)) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(a7)+1)) = h7
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(b3)
	oB = *(*int32)(unsafe.Add(a, uint32(az)+40))
	oC = int32(uint32(oB) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a7)+5)) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(az)+40))
	*(*uint8)(unsafe.Add(a, uint32(a7)+6)) = uint8(oD)
	oE = *(*int32)(unsafe.Add(a, uint32(az)+40))
	dR = b7 + h0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = (oE - dR) & 65535
	m.StepsLeft = b - 1
	oF = Fn16521(m, u, b3)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(u)+18)) = uint16(dR)
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = dR + a6
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(dS)
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(dS)
	h8 = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(h8)
	*(*int32)(unsafe.Add(a, uint32(b5))) = u
	*(*int32)(unsafe.Add(a, uint32(dP))) = Y
	h9 = *(*int32)(unsafe.Add(a, uint32(az)+36))
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = a6 + h9
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = a6 + oH
	oI = h9 - h8
	*(*uint16)(unsafe.Add(a, uint32(u)+26)) = uint16(oI)
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if oJ == dS {
		goto j
	}
	oK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn16539(m, z, oK, 5, oL, c+460)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if ia == 0 {
		goto j
	}
	j2 = ia
bK:
	k = j2
	l = ah + 1
	goto b
E:
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(c8)+24)))
	ga = f7 + mW
	if H == 0 {
		goto a2
	}
	gb = bC + f6
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if gc == 0 {
		goto P
	}
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	if gb != mX {
		goto P
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(H+o))) = da
	gd = *(*int32)(unsafe.Add(a, uint32(da)))
	mY = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	mZ = m.T0[mY].(func(*base.Module, int32, int32) int32)(m, e, da)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	m1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(m1)
	*(*int32)(unsafe.Add(a, uint32(H+p))) = mZ
	ge = 16711935
	db = 0
	gl = base.I32_rotr(gd, int32(24))&ge | base.I32_rotr(gd&ge, int32(8))
bL:
	gm = bC - 1
	if db == 0 {
		H = H - 4
		c5 = c5 - 2
		c6 = gl
		bC = gm
		f7 = ga + 4
		goto aR
	}
	eP = db
	j8 = gm
	goto D
P:
	gf = H + o
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	gg = 1
	gh = m4 - gc<<(uint(gg)%32) + c5
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(gh+gg))))
	at = m2 + m3&(m5<<8|m6)
	*(*int32)(unsafe.Add(a, uint32(gf))) = at
	gi = *(*int32)(unsafe.Add(a, uint32(at)))
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	aV = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H+p))) = aV
	gj = 16711935
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if m9&12 == 0 {
		goto Q
	}
	na = *(*int32)(unsafe.Add(a, uint32(z)+40))
	nb = *(*int32)(unsafe.Add(a, uint32(e)+56))
	gk = at - nb
	if na < gk+aV {
		goto Q
	}
	if aV != 0 {
		goto bM
	}
bN:
	nc = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(gf))) = C + (at - nc)
Q:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn16620(m, e, gb-nd, aV, c+460)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+460))
	db = nf
	gl = base.I32_rotr(gi&gj, int32(8)) | base.I32_rotr(gi, int32(24))&gj
	goto bL
bM:
	base.MemoryCopy(m, gk+C, at, aV)
	goto bN
a3:
	cA = f
	aI = c
	cB = 7
	cC = 0
	cD = d
	cE = h
	cF = C
	cG = n
	cH = s
	cI = o
	cJ = p
	cK = q
	cL = t
	goto F
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 82620
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8557890
	gr = 11
	m.StepsLeft = b - 1
	Fn16233(m, gr, 8777808, c+128)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	k = gr
	l = 0
	goto b
a6:
	base.MemoryFill(m, ae+aY<<1, int32(0), gt)
	goto a7
bf:
	nJ = *(*int32)(unsafe.Add(a, uint32(A)+56))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+8))
	*(*int32)(unsafe.Add(a, uint32(gV))) = nK
	dv = dt
	goto M
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 82644
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8557890
	g0 = 11
	m.StepsLeft = b - 1
	Fn16233(m, g0, 8777808, c+112)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	k = g0
	l = 0
	goto b
a8:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(A)+28)))
	if uint32(gs) < uint32(au) {
		goto bO
	}
	if au == 0 {
		di = bI
		goto R
	}
	gu = I + aY<<2
	gv = 0
	if au != 1 {
		goto bP
	}
	bL = bI
	gz = gv
bQ:
	gA = 2
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*int32)(unsafe.Add(a, uint32(gu+gz<<(uint(gA)%32)))) = af + (ns|nt<<8)&bH
	di = bL + gA
R:
	dj = bJ & 3
	dk = aY + au
	if 4 <= uint32(bJ) {
		goto bR
	}
	gH = 0
	dm = dk
bS:
	gI = 2
	dn = I + dm<<(uint(gI)%32)
	do = A + gH<<(uint(gI)%32) + 36
	gJ = dj
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ny
	gK = 4
	gL = gJ - 1
	if gL != 0 {
		dn = dn + gK
		do = do + gK
		gJ = gL
		goto bT
	}
	dp = dm + dj
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dp
	dq = di
	gM = dp
	goto a9
bP:
	av = bI
	bK = gu
	gw = gv
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(av+1))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	df = 8
	*(*int32)(unsafe.Add(a, uint32(bK))) = af + (no|np<<(uint(df)%32))&bH
	gx = 4
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(av+3))))
	gy = 2
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(av+gy))))
	*(*int32)(unsafe.Add(a, uint32(bK+gx))) = af + (nq|nr<<(uint(df)%32))&bH
	dg = av + gx
	dh = gw + gy
	if au&65534 != dh {
		av = dg
		bK = bK + df
		gw = dh
		goto bV
	}
	if au&1 == 0 {
		di = dg
		goto R
	}
	bL = dg
	gz = dh
	goto bQ
bR:
	gB = 2
	gC = 0
	bM = gC
	gD = gC
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = bM + (I + dk<<(uint(gB)%32))
	bO = bM + A
	nu = *(*int32)(unsafe.Add(a, uint32(bO+36)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = nu
	gE = 4
	nv = *(*int32)(unsafe.Add(a, uint32(bO+40)))
	*(*int32)(unsafe.Add(a, uint32(bN+gE))) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(bO+44)))
	*(*int32)(unsafe.Add(a, uint32(bN+8))) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(bO+48)))
	*(*int32)(unsafe.Add(a, uint32(bN+12))) = nx
	dl = gD - gE
	gF = bM + 16
	if bJ<<(uint(gB)%32)&1008 != gF {
		bM = gF
		gD = dl
		goto bW
	}
	gG = dk - dl
	if dj == 0 {
		dp = gG
		goto bU
	}
	gH = 0 - dl
	dm = gG
	goto bS
ba:
	bP = dq
	dr = gN
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(bP+1))))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*int32)(unsafe.Add(a, uint32(dr))) = af + (nB|nC<<8)&bH
	gP = dr + 4
	gQ = bP + 2
	if uint32(gQ) < uint32(gO) {
		bP = gQ
		dr = gP
		goto bX
	}
	gR = gP
	goto bb
bd:
	nD = *(*int32)(unsafe.Add(a, uint32(c+408+bG)))
	base.MemoryCopy(m, gU, nD, ds)
	goto be
bi:
	nN = *(*int32)(unsafe.Add(a, uint32(g7-4)))
	dw = bQ - base.B2i32(bT == nN)
	goto bj
bk:
	g8 = 1
	g9 = dw + g8
	ha = g9 << 2
	nO = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(q+ha))) = nO
	*(*int32)(unsafe.Add(a, uint32(ha+n))) = bT + g8
	hb = g9
	goto bl
bm:
	dx = ag + 36
	he = 0
	hf = hd
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dx)))
	nS = *(*int32)(unsafe.Add(a, uint32(ag)+76))
	m.StepsLeft = b - 1
	nT = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, ag, nR)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	hg = nT + hf + 2
	*(*int32)(unsafe.Add(a, uint32(hc))) = hg
	hh = he + 1
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+12)))
	if uint32(hh) < uint32(nV) {
		dx = dx + 4
		he = hh
		hf = hg
		goto bY
	}
	goto bn
bp:
	nW = *(*int32)(unsafe.Add(a, uint32(c+384+bU)))
	bX = nW
	dG = dz
	bY = dy
	goto bx
br:
	if !(4 <= uint32(aa)) {
		*(*int32)(unsafe.Add(a, uint32(hl+ho))) = Y
		*(*int32)(unsafe.Add(a, uint32(dA))) = 0
		dD = aa + hk
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 82747
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8557890
	hp = 11
	m.StepsLeft = b - 1
	Fn16233(m, hp, 8777808, c+96)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	k = hp
	l = 0
	goto b
bt:
	hs = hr
	goto bu
bv:
	hv = hu
	goto bw
bZ:
	if aa != 0 {
		goto b0
	}
	hD = 0
b1:
	if bZ <= hD {
		goto b2
	}
	hF = aa + 1
	if hF < bY {
		aa = hF
		dy = bY
		goto bo
	}
	x = bY
	goto bA
by:
	hw = c + 384 + bU
	bZ = bX
	hx = dG
	b0 = hj + bX<<1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if hy != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	n3 = Fn16659(m, c+224, bZ)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	hz = n3
b5:
	hA = hz + 2
	dH = hA + hx
	if a1 < dH {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	a2 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(hw))) = a2
	if J != 0 {
		dI = hA
		goto S
	}
	if Y <= a2 {
		dI = 0
		goto S
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(b0+2))))
	if hB != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	n5 = Fn16659(m, c+224, a2)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	hC = n5
b7:
	dI = hC + 2
S:
	n7 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = n7 - dI
	if a2 != Y {
		bZ = a2
		hx = dH
		b0 = b0 + 2
		goto b3
	}
	goto bz
b4:
	hz = hy
	goto b5
b6:
	hC = hB
	goto b7
b0:
	n8 = *(*int32)(unsafe.Add(a, uint32(hw-4)))
	hD = n8
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 82780
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8557890
	hE = 11
	m.StepsLeft = b - 1
	Fn16233(m, hE, 8777808, c+80)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	k = hE
	l = 0
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 82824
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8557890
	j7 = 11
	m.StepsLeft = b - 1
	Fn16233(m, j7, 8777808, c+16)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	k = j7
	l = 0
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(hO))) = j4
	*(*int32)(unsafe.Add(a, uint32(hK))) = j5
	if ax != 1 {
		goto b9
	}
	j6 = 0
ca:
	if j6 < j3 {
		ax = hM
		goto bB
	}
	goto b8
U:
	j3 = dL
	j4 = b2
	j5 = b1
	goto T
bC:
	hH = 2
	hI = ax << (uint(hH) % 32)
	hJ = c + 320
	hK = hI + hJ
	oa = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = 1
	hM = ax - hL
	hN = hM << (uint(hH) % 32)
	hO = hJ + hN
	ob = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = c + 384 + hN
	dJ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = dJ - J
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(ae+hQ<<(uint(hL)%32)))))
	if oc == 0 {
		goto cb
	}
cc:
	if ax != a3 {
		goto cd
	}
	hR = 0
ce:
	dK = hj + dJ<<1
	b1 = oa
	dL = dJ
	b2 = ob
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = dL - 1
	hS = dK - 2
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(hS))))
	if hT == 0 {
		goto cg
	}
	dM = hT
ch:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(dK+(0-J<<(uint(hG)%32))))))
	if b1 == 0 {
		goto ci
	}
	if bA != 0 {
		goto U
	}
	hV = hU + b1 + 2
	if b2+hR-dM < hV {
		goto U
	}
	dN = hV
cj:
	*(*int32)(unsafe.Add(a, uint32(hP))) = a4
	hW = b2 - dM - 2
	hX = 1
	if hX < a4+hX {
		dK = hS
		b1 = dN
		dL = a4
		b2 = hW
		goto cf
	}
	j3 = a4
	j4 = hW
	j5 = dN
	goto T
cb:
	m.StepsLeft = b - 1
	od = Fn16659(m, c+224, hQ)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	goto cc
cd:
	hR = -2
	goto ce
cg:
	m.StepsLeft = b - 1
	of = Fn16659(m, c+224, a4)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	dM = of
	goto ch
ci:
	dN = hU + 2
	goto cj
k:
	iB = c + 416
	iC = *(*int32)(unsafe.Add(a, uint32(iB+cf<<2)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	iE = 16711935
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.I32_rotr(iD&iE, int32(8)) | base.I32_rotr(iD, int32(24))&iE
	if d6|base.B2i32(j == bB) == 0 {
		goto ck
	}
cl:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	d7 = 0
	if base.B2i32(pl == d7)|base.B2i32(Y <= d7) == d7 {
		goto cm
	}
	iT = Y
cn:
	if d5 == 0 {
		goto V
	}
	iU = 0
	pE = *(*int32)(unsafe.Add(a, uint32(c)+236))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+232))
	eh = iU
	cm = iU
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = eh + C
	iW = 2
	iX = cm << (uint(iW) % 32)
	aA = *(*int32)(unsafe.Add(a, uint32(iX+(c+384))))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(pE+aA<<1))))
	iZ = iY + bE
	ei = *(*int32)(unsafe.Add(a, uint32(iV+aA<<(uint(iW)%32))))
	bb = *(*int32)(unsafe.Add(a, uint32(c+416+iX)))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if pF == 0 {
		goto cp
	}
	if J != 0 {
		goto cq
	}
	jd = 4
	er = ei - jd
	if iY != jd {
		cq = aj
		aC = er
		cr = aA
		aD = iZ
		goto l
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	p5 = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, e, er)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	cq = aj
	aC = er
	cr = aA
	aD = p5
l:
	et = n
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(et)))
	je = et + 4
	if p7 <= cr {
		et = je
		goto cr
	}
	jf = *(*int32)(unsafe.Add(a, uint32(je-28)))
	if base.B2i32(uint32(aC) < uint32(jf))&base.B2i32(uint32(jf) < uint32(aC+aD)) == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 83063
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8557890
	ji = 11
	m.StepsLeft = b - 1
	Fn16233(m, ji, 8777808, c+32)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	k = ji
	l = j
	goto b
bD:
	hY = 0
	j = hY
	d5 = hY
	d6 = b3 & 8
	cf = -1
	goto k
bE:
	h0 = hZ
	goto bF
ct:
	ic = x & 3
	id = 0
	if 4 <= uint32(x) {
		goto cu
	}
	ii = id
cv:
	ij = ii << 2
	dW = ij + (c + 416)
	dX = c + 288 + ij
	ik = ic
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dW)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+4))
	*(*int32)(unsafe.Add(a, uint32(dX))) = oW
	il = 4
	im = ik - 1
	if im != 0 {
		dW = dW + il
		dX = dX + il
		ik = im
		goto cw
	}
cx:
	in = 1
	if x == in {
		goto cy
	}
	K = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 1
	a8 = K + io
	if (a3-K)&io != 0 {
		goto cA
	}
	dY = a8
	dZ = K
cB:
	if K != x-2 {
		goto cC
	}
	d3 = dZ
cD:
	if K != d3 {
		goto cE
	}
cF:
	if a8 != a3 {
		K = a8
		goto cz
	}
	j = x
	d5 = 1
	d6 = dO
	cf = a3
	goto k
j:
	dT = 4
	ib = ah + 1
	if x != ib {
		ah = ib
		b4 = b4 + dT
		b5 = b5 + dT
		dP = dP + dT
		goto bG
	}
	goto ct
cG:
	if ab != 0 {
		j2 = ab
		goto bK
	}
	goto j
bH:
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = h1
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = b6
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+28)))
	if oi&4 == h1 {
		goto W
	}
	oj = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	ok = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if uint32(oj) < uint32(ok) {
		goto W
	}
	ol = *(*int32)(unsafe.Add(a, uint32(a5)+104))
	if ol == 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	om = Fn16321(m, ay)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	ab = om
h:
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = ab
	ou = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+32))
	if ah == ao-aU {
		goto cI
	}
	h3 = 1
cJ:
	if base.B2i32(ov == h3)|ab != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 82857
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8557890
	h4 = 11
	m.StepsLeft = b - 1
	Fn16233(m, h4, 8777808, c - -64)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	k = h4
	l = ah + 1
	goto b
W:
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	if h2 != 0 {
		ab = h2
		goto h
	}
	oo = *(*int32)(unsafe.Add(a, uint32(a5)+156))
	op = *(*int32)(unsafe.Add(a, uint32(a5)+168))
	if uint32(op) < uint32(oo) {
		goto cK
	}
	m.StepsLeft = b - 1
	os = Fn16323(m, ay)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ab = os
	goto h
cH:
	ab = 0
	goto h
cK:
	m.StepsLeft = b - 1
	oq = Fn16322(m, ay)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	ab = oq
	goto h
cI:
	h3 = 2
	goto cJ
bI:
	h5 = 1
	goto bJ
cu:
	b8 = 0
	ie = id
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = c + 288 + b8
	ca = c + 416 + b8
	oN = *(*int32)(unsafe.Add(a, uint32(ca)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+4))
	*(*int32)(unsafe.Add(a, uint32(b9))) = oO
	dU = 4
	oP = *(*int32)(unsafe.Add(a, uint32(ca+dU)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+dU))) = oQ
	ig = 8
	oR = *(*int32)(unsafe.Add(a, uint32(ca+ig)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+ig))) = oS
	ih = 12
	oT = *(*int32)(unsafe.Add(a, uint32(ca+ih)))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+ih))) = oU
	dV = ie + dU
	if x&2147483644 != dV {
		b8 = b8 + 16
		ie = dV
		goto cL
	}
	if ic == 0 {
		goto cx
	}
	ii = dV
	goto cv
cy:
	j = in
	d5 = 0
	d6 = dO
	cf = 0
	goto k
cA:
	ip = c + 416
	iq = 2
	oX = *(*int32)(unsafe.Add(a, uint32(ip+a8<<(uint(iq)%32))))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(K<<(uint(iq)%32)+ip)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	if uint32(oY) < uint32(o0) {
		goto cM
	}
	ir = K
cN:
	dY = K + 2
	dZ = ir
	goto cB
cM:
	ir = a8
	goto cN
cC:
	cb = dY
	cc = c + 416 + dY<<2
	d0 = dZ
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+4))
	is = c + 416
	o3 = *(*int32)(unsafe.Add(a, uint32(is+d0<<2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+4))
	if uint32(o2) < uint32(o4) {
		goto cP
	}
	d1 = d0
cQ:
	o5 = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(d1<<2+is)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+4))
	if uint32(o6) < uint32(o8) {
		goto cR
	}
	d2 = d1
cS:
	it = cb + 2
	if it != x {
		cb = it
		cc = cc + 8
		d0 = d2
		goto cO
	}
	d3 = d2
	goto cD
cP:
	d1 = cb
	goto cQ
cR:
	d2 = cb + 1
	goto cS
cE:
	iu = c + 416
	iv = 2
	cd = *(*int32)(unsafe.Add(a, uint32(iu+K<<(uint(iv)%32))))
	d4 = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(d4)+28)))
	ce = *(*int32)(unsafe.Add(a, uint32(d3<<(uint(iv)%32)+iu)))
	pa = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(pa)+28)))
	*(*uint16)(unsafe.Add(a, uint32(d4)+28)) = uint16(iw)
	ix = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	pb = *(*int32)(unsafe.Add(a, _consts[47]))
	pc = *(*int32)(unsafe.Add(a, uint32(z)+36))
	pd = base.I32_div_u_s(pb, pc)
	m.StepsLeft = b - 1
	Fn16537(m, d4, pd+1)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	*(*uint16)(unsafe.Add(a, uint32(iz)+28)) = uint16(o9)
	m.StepsLeft = b - 1
	Fn16537(m, iz, iy)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	*(*uint16)(unsafe.Add(a, uint32(iA)+28)) = uint16(iw)
	m.StepsLeft = b - 1
	Fn16537(m, iA, ix)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ix
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = iy
	goto cF
ck:
	ph = *(*int32)(unsafe.Add(a, uint32(iC)+56))
	if bB < j {
		goto cT
	}
	iF = c + 448
cU:
	pi = *(*int32)(unsafe.Add(a, uint32(v<<2+iF)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+56))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+8))
	*(*int32)(unsafe.Add(a, uint32(ph)+8)) = pk
	goto cl
cT:
	iF = iB
	goto cU
cm:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+416))
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+24)))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+12)))
	ch = 0
	iG = cg
	Z = ch
	ci = ch
	iH = cg
	cj = ch
	d8 = pm + pn
	d9 = Y
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	po = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if Z == d8 {
		goto cW
	}
	ck = ci
	a9 = iH
	iL = d8
cX:
	cl = *(*int32)(unsafe.Add(a, uint32(po+Z<<2)))
	pr = *(*int32)(unsafe.Add(a, uint32(c+384+cj<<2)))
	if pr == Z {
		goto cY
	}
	ai = iG
	ee = cj
cZ:
	if j <= ck {
		goto m
	}
	ps = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(c+288+ck<<2)))
	if ps != pt {
		goto m
	}
	pu = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	if uint32(cl) < uint32(pu) {
		goto m
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a9)+60))
	if uint32(cl) < uint32(pv) {
		ef = ai
		eg = ee
		ba = d9
		goto X
	}
m:
	if dd == 0 {
		goto c0
	}
c1:
	py = *(*int32)(unsafe.Add(a, uint32(c)+236))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(py+Z<<1))))
	if iP != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	pz = Fn16659(m, c+224, Z)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	iQ = pz
c3:
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+16)))
	if uint32(pB) < uint32(iQ) {
		goto c4
	}
c5:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if iR != 0 {
		k = iR
		l = j
		goto b
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+224))
	ef = ai
	eg = ee
	ba = pD
X:
	iS = Z + 1
	if iS < ba {
		iG = ef
		Z = iS
		ci = ck
		iH = a9
		cj = eg
		d8 = iL
		d9 = ba
		goto cV
	}
	iT = ba
	goto cn
cW:
	ea = ci<<2 + 4
	iI = ci
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = iI + 1
	if eb < j {
		goto c7
	}
	iJ = c + 448
c8:
	ec = *(*int32)(unsafe.Add(a, uint32(iJ+ea)))
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(ec)+24)))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+12)))
	iK = Z + base.B2i32(J == ch) + pp + pq
	if Z == iK {
		ea = ea + 4
		iI = eb
		goto c6
	}
	ck = eb
	a9 = ec
	iL = iK
	goto cX
c7:
	iJ = c + 416
	goto c8
cY:
	ed = cj + 1
	iM = *(*int32)(unsafe.Add(a, uint32(c+416+ed<<2)))
	if J == 0 {
		ef = iM
		eg = ed
		ba = d9
		goto X
	}
	ai = iM
	ee = ed
	goto cZ
c0:
	iN = *(*int32)(unsafe.Add(a, uint32(cl)))
	iO = 16711935
	pw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	Fn16539(m, z, base.I32_rotr(iN&iO, int32(8))|base.I32_rotr(iN, int32(24))&iO, 5, pw, c+460)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	goto c1
c2:
	iQ = iP
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn16541(m, ai, a9, cl, c+460)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	goto c5
V:
	jj = 1 - j
	if jj < j {
		goto c9
	}
da:
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = 0
	if cV != 1 {
		goto n
	}
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if q1 != 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+416))
	q2 = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if q2 < q3 {
		goto n
	}
	m.StepsLeft = b - 1
	q4 = Fn16622(m, aG, -1)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = q4
	m.StepsLeft = b - 1
	Fn16657(m, aG, e, c+460)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if jR != 0 {
		aH = jR
		goto i
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	q8 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = b - 1
	q9 = Fn16626(m, q7, aG, q8)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	aH = q9
i:
	if v < j {
		k = aH
		l = j
		goto b
	}
	if v < x {
		goto db
	}
	jX = v
dc:
	eL = c + 448 + j<<2
	eM = aH
	jY = jX + 1
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eM == 0 {
		goto de
	}
	eO = eM
df:
	jZ = jY - 1
	if j != jZ {
		eL = eL + 4
		eM = eO
		jY = jZ
		goto dd
	}
	k = eO
	l = j
	goto b
cp:
	pG = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	pH = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(pG)+8)) = pH
	cq = aj
	aC = ei
	cr = aA
	aD = iZ
	goto l
o:
	cq = 0
	aC = aj
	cr = i0
	aD = es
	goto l
cq:
	i0 = aA - 1
	pI = *(*int32)(unsafe.Add(a, uint32(iV+i0<<2)))
	pJ = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	m.StepsLeft = b - 1
	m.T0[pJ].(func(*base.Module, int32, int32, int32))(m, bb, pI, c+200)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	D = aj + 4
	B = *(*int64)(unsafe.Add(a, uint32(c)+200))
	if uint64(B) <= 127 {
		goto dg
	}
	if uint64(B) <= 16383 {
		goto dh
	}
	if uint64(B) <= 72057594037927935 {
		goto di
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(B)
	eq = base.I32_wrap_i64(B)
	ac = 128
	pW = int32(uint32(eq)>>8) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+7)) = uint8(pW)
	pX = int32(uint32(eq)>>15) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+6)) = uint8(pX)
	pY = int32(uint32(eq)>>22) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+5)) = uint8(pY)
	pZ = base.I32_wrap_i64(int64(uint64(B)>>29)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(pZ)
	p0 = base.I32_wrap_i64(int64(uint64(B)>>36)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(p0)
	p1 = base.I32_wrap_i64(int64(uint64(B)>>43)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(p1)
	p2 = base.I32_wrap_i64(int64(uint64(B)>>50)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(p2)
	p3 = base.I32_wrap_i64(int64(uint64(B)>>57)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(p3)
	jc = 9
dj:
	es = jc + 4
	goto o
dg:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(B)
	es = 5
	goto o
dh:
	i1 = base.I32_wrap_i64(B)
	pL = i1 & 127
	*(*uint8)(unsafe.Add(a, uint32(aj)+5)) = uint8(pL)
	pM = int32(uint32(i1)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aj)+4)) = uint8(pM)
	es = 6
	goto o
di:
	pN = m.G0
	bc = pN - 16
	fa = B
	bd = 1
	ej = bc + 3
	cn = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = base.I32_wrap_i64(fa) | 128
	*(*uint8)(unsafe.Add(a, uint32(cn+(bc+6)))) = uint8(pO)
	ek = 1
	el = cn + ek
	kr = int64(uint64(fa) >> 7)
	if kr != 0 {
		fa = kr
		bd = bd + ek
		ej = ej + ek
		cn = el
		goto dk
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+6)))
	pQ = pP & 127
	*(*uint8)(unsafe.Add(a, uint32(bc)+6)) = uint8(pQ)
	i2 = bd & 3
	i3 = 0
	if 4 <= uint32(bd) {
		goto dl
	}
	i8 = cn
	i9 = i3
dm:
	en = D + i9
	eo = bc + 6 + i8
	ja = i2
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(pV)
	ep = 1
	jb = ja - ep
	if jb != 0 {
		en = en + ep
		eo = eo - ep
		ja = jb
		goto dn
	}
do:
	jc = el
	goto dj
dl:
	aB = ej
	em = i3
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = D + em
	i4 = 3
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(aB+i4))))
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(pR)
	i5 = 1
	i6 = 2
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(aB+i6))))
	*(*uint8)(unsafe.Add(a, uint32(co+i5))) = uint8(pS)
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(aB+i5))))
	*(*uint8)(unsafe.Add(a, uint32(co+i6))) = uint8(pT)
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(co+i4))) = uint8(pU)
	i7 = 4
	cp = em + i7
	if bd&-4 != cp {
		aB = aB - i7
		em = cp
		goto dp
	}
	if i2 == 0 {
		goto do
	}
	i8 = cp ^ -1 + el
	i9 = cp
	goto dm
cs:
	p8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	jg = Fn16624(m, e, cm+aU, aC, aD, cq, p8)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if jg != 0 {
		k = jg
		l = j
		goto b
	}
	jh = cm + 1
	if jh == cf {
		goto V
	}
	eh = eh + aD
	cm = jh
	goto co
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8557890
	j1 = 11
	m.StepsLeft = b - 1
	Fn16233(m, j1, 8777808, c+48)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	k = j1
	l = j
	goto b
c9:
	jk = base.B2i32(J == 0)
	jl = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+228))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+236))
	qb = *(*int32)(unsafe.Add(a, uint32(c)+384))
	aF = jj
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = aF >> 31
	be = aF ^ jm - jm
	jn = be + (c + 308)
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	if qc != 0 {
		goto Z
	}
	if aF < 0 {
		goto dr
	}
	if aF != 0 {
		goto aa
	}
	jp = 0
	w = qb
	y = jp
	ad = jp
ds:
	ju = be << 2
	i = *(*int32)(unsafe.Add(a, uint32(ju+(c+416))))
	qi = *(*int32)(unsafe.Add(a, uint32(i)+64))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	ev = *(*int32)(unsafe.Add(a, uint32(i)+56))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	if y <= ad {
		ct = cs
		goto ab
	}
	m.StepsLeft = b - 1
	ew = Fn16660(m, i, ad, y-ad, c+224)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if cs < ew {
		goto dt
	}
	ex = cs - ew
	jv = ex << 1
	if jv == 0 {
		ct = ex
		goto ab
	}
	jw = *(*int32)(unsafe.Add(a, uint32(i)+64))
	base.MemoryCopy(m, jw, jw+ew<<1, jv)
	ct = ex
ab:
	jx = cs + ad + qk
	ey = w + y
	if ey < jx {
		goto du
	}
	cu = ct
dv:
	bf = qj + ev
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+5)))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+6)))
	ez = 1
	eA = ev + (qo<<8|qp-ez)&65535 + ez
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = eA
	cv = qi + w<<(uint(ez)%32)
	if uint32(eA) < uint32(cv) {
		goto f
	}
	qq = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(qq) < uint32(eA) {
		goto f
	}
	if y < ad {
		goto dw
	}
	eC = cu
dx:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if jA != 0 {
		goto dy
	}
	cy = eC
dz:
	qB = *(*int32)(unsafe.Add(a, uint32(i)+64))
	m.StepsLeft = b - 1
	qC = Fn16661(m, i, cv, c+200, qB+cy<<1, cy+y, w-cy, c+224)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	if qC != 0 {
		goto f
	}
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(qE)
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(w)
	eH = 8
	qF = int32(uint32(w) >> (uint(eH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bf)+3)) = uint8(qF)
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	*(*uint8)(unsafe.Add(a, uint32(bf)+4)) = uint8(qG)
	qH = *(*int32)(unsafe.Add(a, uint32(c)+200))
	jG = qH - ev
	qI = jG<<(uint(eH)%32) | int32(uint32(jG&65280)>>(uint(eH)%32))
	*(*uint16)(unsafe.Add(a, uint32(bf)+5)) = uint16(qI)
dA:
	qZ = 1
	*(*uint8)(unsafe.Add(a, uint32(jn))) = uint8(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(c+320+ju)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a1 - q0
Z:
	jQ = aF + 1
	if jQ != j {
		aF = jQ
		goto dq
	}
	goto da
aa:
	jq = be << 2
	jr = jq + (c + 384)
	qf = *(*int32)(unsafe.Add(a, uint32(jr)))
	qg = *(*int32)(unsafe.Add(a, uint32(jr-4)))
	js = qg + jk
	if uint32(be) <= uint32(v) {
		goto dB
	}
	jt = iT
dC:
	w = qf - js
	y = js
	ad = jt
	goto ds
dr:
	jo = be<<2 - 4
	qd = *(*int32)(unsafe.Add(a, uint32(jo+(c+352))))
	qe = *(*int32)(unsafe.Add(a, uint32(c+384+jo)))
	if qd < qe {
		goto Z
	}
	goto aa
dB:
	qh = *(*int32)(unsafe.Add(a, uint32(c+jq+348)))
	jt = qh + jk
	goto dC
dt:
	j0 = 82077
	goto Y
du:
	m.StepsLeft = b - 1
	qm = Fn16660(m, i, ey, jx-ey, c+224)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	cu = ct - qm
	goto dv
f:
	if w <= 0 {
		goto dD
	}
	if w&1 != 0 {
		goto dE
	}
	jJ = w
	eI = y
dF:
	if w != 1 {
		goto dG
	}
dH:
	m.StepsLeft = b - 1
	jP = Fn16658(m, c+224, y, w, i)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if jP != 0 {
		k = jP
		l = j
		goto b
	}
	goto dA
dw:
	jy = ad - y
	if w < jy {
		goto dI
	}
	cw = jy
dJ:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+64))
	jz = cu << 1
	if jz != 0 {
		goto dK
	}
dL:
	m.StepsLeft = b - 1
	qr = Fn16661(m, i, cv, c+200, eB, y, cw, c+224)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if qr != 0 {
		goto f
	}
	eC = cu + cw
	goto dx
dI:
	cw = w
	goto dJ
dK:
	base.MemoryCopy(m, eB+cw<<1, eB, jz)
	goto dL
dy:
	bg = eC
	eD = i + 28
	jB = 0
	jC = jA
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	cx = ad + qt
	bh = cx - y
	jD = 0
	if base.B2i32(bh < jD)|base.B2i32(w <= bh) == jD {
		goto dN
	}
	eF = bg
	eG = jC
dO:
	jF = jB + 1
	if uint32(jF) < uint32(eG) {
		bg = eF
		eD = eD + 2
		jB = jF
		jC = eG
		goto dM
	}
	cy = eF
	goto dz
dN:
	qu = *(*int32)(unsafe.Add(a, uint32(i)+64))
	eE = qu + bh<<1
	if bg <= bh {
		goto ac
	}
	jE = (bg - bh) << 1
	if jE == 0 {
		goto ac
	}
	base.MemoryCopy(m, eE+2, eE, jE)
ac:
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(eu+cx<<1))))
	if qv == 0 {
		goto dP
	}
dQ:
	m.StepsLeft = b - 1
	qy = Fn16661(m, i, cv, c+200, eE, cx, 1, c+224)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	if qy != 0 {
		goto f
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	eF = bg + 1
	eG = qA
	goto dO
dP:
	m.StepsLeft = b - 1
	qw = Fn16659(m, c+224, cx)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	goto dQ
dD:
	j0 = 82155
	goto Y
dE:
	jH = eu + y<<1
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(jH))))
	if qJ == 0 {
		goto dR
	}
dS:
	jI = 1
	jJ = w - jI
	eI = y + jI
	goto dF
dR:
	qK = *(*int32)(unsafe.Add(a, uint32(jl+y<<2)))
	qL = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	m.StepsLeft = b - 1
	qM = m.T0[qL].(func(*base.Module, int32, int32) int32)(m, aE, qK)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(jH))) = uint16(qM)
	goto dS
dG:
	jK = 2
	bi = eu + eI<<1
	cz = jl + eI<<(uint(jK)%32)
	jL = jJ + jK
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if qO == 0 {
		goto dU
	}
dV:
	jM = bi + 2
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(jM))))
	if qT == 0 {
		goto dW
	}
dX:
	jN = 2
	jO = jL - jN
	if jN < jO {
		bi = bi + 4
		cz = cz + 8
		jL = jO
		goto dT
	}
	goto dH
dU:
	qP = *(*int32)(unsafe.Add(a, uint32(cz)))
	qQ = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	m.StepsLeft = b - 1
	qR = m.T0[qQ].(func(*base.Module, int32, int32) int32)(m, aE, qP)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(qR)
	goto dV
dW:
	qU = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	qV = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	m.StepsLeft = b - 1
	qW = m.T0[qV].(func(*base.Module, int32, int32) int32)(m, aE, qU)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(jM))) = uint16(qW)
	goto dX
n:
	eJ = 0
	if x <= eJ {
		aH = eJ
		goto i
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if base.B2i32(rb == 0)|dd != 0 {
		aH = eJ
		goto i
	}
	eK = c + 416
	jS = j
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = *(*int32)(unsafe.Add(a, uint32(eK)))
	rc = *(*int32)(unsafe.Add(a, uint32(jT)+56))
	jU = *(*int32)(unsafe.Add(a, uint32(rc)+8))
	jV = 16711935
	rd = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	m.StepsLeft = b - 1
	Fn16539(m, z, base.I32_rotr(jU&jV, int32(8))|base.I32_rotr(jU, int32(24))&jV, 5, rd, c+460)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	jW = jS - 1
	if jW != 0 {
		eK = eK + 4
		jS = jW
		goto dY
	}
	rf = *(*int32)(unsafe.Add(a, uint32(c)+460))
	aH = rf
	goto i
db:
	jX = x
	goto dc
de:
	eN = *(*int32)(unsafe.Add(a, uint32(eL)))
	rg = *(*int32)(unsafe.Add(a, uint32(eN)+52))
	rh = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	m.StepsLeft = b - 1
	ri = Fn16626(m, rg, eN, rh)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	eO = ri
	goto df
b9:
	rl = *(*int32)(unsafe.Add(a, uint32(c+hI+376)))
	j6 = rl
	goto ca
aS:
	ro = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	rp = m.T0[ro].(func(*base.Module, int32) int32)(m, eR)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	rr = 13710252
	rs = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = rs - rp
	rt = 13710288
	ru = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = ru - 1
	goto aT
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	ry = *(*int32)(unsafe.Add(a, uint32(cM)+144))
	*(*int32)(unsafe.Add(a, uint32(cM)+144)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	*(*int32)(unsafe.Add(a, uint32(cM)+128)) = rz - 1
	goto G
aX:
	cN = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	rC = *(*int32)(unsafe.Add(a, uint32(cN)+144))
	*(*int32)(unsafe.Add(a, uint32(cN)+144)) = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = rC
	rD = *(*int32)(unsafe.Add(a, uint32(cN)+128))
	*(*int32)(unsafe.Add(a, uint32(cN)+128)) = rD - 1
	goto I
K:
	rO = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	rP = m.T0[rO].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	rR = 13710260
	rS = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = rS - rP
	rT = *(*int32)(unsafe.Add(a, _consts[42]))
	if rT != 0 {
		goto dZ
	}
d0:
	r1 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[r1].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto J
dZ:
	rU = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	rV = m.T0[rU].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	rX = 13710252
	rY = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = rY - rV
	rZ = 13710288
	r0 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = r0 - 1
	goto d0
aD:
	cO = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	r5 = *(*int32)(unsafe.Add(a, uint32(cO)+144))
	*(*int32)(unsafe.Add(a, uint32(cO)+144)) = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(cO)+128))
	*(*int32)(unsafe.Add(a, uint32(cO)+128)) = r6 - 1
	goto aE
r:
	sj = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	sk = m.T0[sj].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	sm = 13710260
	sn = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = sn - sk
	so = *(*int32)(unsafe.Add(a, _consts[42]))
	if so != 0 {
		goto d1
	}
d2:
	sw = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[sw].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	goto q
d1:
	sp = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	sq = m.T0[sp].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	ss = 13710252
	st = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = st - sq
	su = 13710288
	sv = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = sv - 1
	goto d2
}
func Fn16774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ma, e, i, mb, gA, mc, md, gB, gC, dz, gD, gE, me, gF, gG int32
	var mf, c, mg, ca, gH, mh, mi, gI, mj, mk, ml, mm, mn, gJ, gK, cb int32
	var mo, dA, dB, dC, gL, mp, mq, gM, gN, mr, ms, mt, gO, gP, mu, dD int32
	var gQ, gR, mv, dE, mw, mx, gS, my, mz, gT, mA, mB, p, J, mC, mD int32
	var K, mE, mF, mG, mH, mI, L, cc, cd, mJ, ce, mK, gU, bo, dF, gV int32
	var dG, dH, dI, gW, dJ, l, au, mL, mM, ah, aU, mN, g, mO, mP, gX int32
	var av, W, cf, gY, gZ, g0, g1, g2, g3, mQ, mR, mS, g4, mT, f, mU int32
	var g5, aw, dK, dL, dM, cg, mV, mW, mX, dN, X, ch, g6, dO, g7, g8 int32
	var mY, g9, ha, ci, mZ, hb, hc, hd, he, m0, m1, dP, dQ, dR, hf, m2 int32
	var m3, hg, hh, hi, hj, cj, hk, m4, m5, dS, dT, dU, hl, m6, m7, hm int32
	var hn, N, m8, m9, na, dV, ck, ho, nb, nc, cl, dW, hp, nd, ne, cm int32
	var dX, hq, nf, ng, cn, dY, hr, nh, ni, nj, nk, nl, nm, dZ, d0, d1 int32
	var d2, d3, nn, d4, hs, d5, d6, d7, d8, ht, no, np, nq, nr, ns, nt int32
	var nu, d9, nv, bp, hu, nw, ax, hv, aV, co, bq, nx, ny, hw, hx, cp int32
	var ea, hy, cq, nz, nA, hz, nB, eb, nC, ec, nD, hA, hB, nE, nF, nG int32
	var cr, hC, br, hD, hE, nH, hF, aW, cs, nI, nJ, ct, ed, hG, hH, hI int32
	var ee, hJ, hK, ef, hL, nK, nL, hM, hN, hO, hP, hQ, hR, hS, cu, nM int32
	var nN, eg, eh, ei, hT, nO, nP, hU, hV, ej, nQ, nR, hW, bs, aX, ek int32
	var hX, el, hY, hZ, nS, nT, h0, em, h1, h2, en, eo, ep, eq, h3, nU int32
	var nV, h4, h5, ay, az, h6, er, es, cv, et, h7, h8, eu, h9, ia, ib int32
	var ev, ic, nW, nX, id, ie, ig, ih, ii, ij, ik, cw, nY, nZ, ew, ex int32
	var ey, il, n0, n1, im, in, ez, io, aY, cx, eA, ip, iq, eB, ir, bt int32
	var n2, n3, n4, is, n5, eC, eD, eE, it, n6, n7, iu, n8, iv, iw, n9 int32
	var oa, ix, cy, cz, iy, eF, eG, iz, z, iA, iB, F, aZ, cA, iC, ob int32
	var oc, iD, iE, od, iF, oe, of, iG, eH, eI, iH, og, iI, oh, oi, iJ int32
	var oj, ok, ol, eJ, iK, iL, om, on, eK, oo, op, iM, cB, cC, eL, iN int32
	var iO, eM, iP, iQ, eN, bu, oq, iR, eO, iS, or, os, ot, iT, ou, iU int32
	var eP, iV, cD, ov, ow, iW, eQ, iX, iY, eR, ox, iZ, cE, k, i0, a0 int32
	var Y, bv, i1, oy, oz, eS, eT, oA, oB, oC, i2, i3, i4, i5, i6, bw int32
	var Z, aa, eU, oD, ai, bx, d, i7, cF, oE, i8, A, q, i9, O, P int32
	var cG, oF, oG, oH, oI, by, ja, jb, a1, eV, G, oJ, oK, eW, oL, oM int32
	var oN, x, oO, jc, cH, oP, oQ, oR, jd, oS, je, aA, oT, jf, oU, jg int32
	var jh, ji, jj, oV, oW, oX, y, oY, jk, oZ, o0, o1, jl, o2, o3, aj int32
	var ak, o4, jm, o5, o6, eX, t, eY, jn, jo, jp, o7, o8, cI, o9, pa int32
	var pb, eZ, pc, pd, pe, pf, e0, pg, r, ph, jq, pi, pj, pk, jr, pl int32
	var js, pm, pn, po, pp, e1, pq, pr, ps, pt, e2, aB, jt, pu, cJ, pv int32
	var e3, pw, bz, cK, bA, px, py, ju, e4, a2, jv, pz, pA, jw, e5, pB int32
	var pC, pD, pE, bB, jx, pF, pG, jy, pH, pI, e6, pJ, pK, pL, pM, bC int32
	var jz, e7, pN, e8, pO, pP, pQ, pR, bD, jA, jB, e9, pS, pT, fa, fb int32
	var pU, pV, pW, pX, bE, jC, jD, fc, pY, pZ, p0, p1, bF, jE, p2, jF int32
	var p3, p4, cL, p5, p6, p7, p8, fd, p9, jG, qa, qb, cM, jH, jI, qc int32
	var fe, qd, qe, qf, qg, bG, ff, qh, qi, qj, qk, bH, jJ, fg, ql, qm int32
	var qn, qo, bI, cN, qp, qq, cO, qr, jK, qs, qt, qu, cP, fh, bJ, jL int32
	var fi, qv, qw, qx, qy, bK, jM, qz, cQ, qA, qB, qC, qD, cR, fj, qE int32
	var qF, qG, qH, jN, cS, qI, qJ, qK, qL, jO, qM, jP, jQ, fk, qN, qO int32
	var jR, fl, qP, qQ, qR, qS, bL, jS, cT, qT, qU, qV, jT, qW, jU, qX int32
	var qY, qZ, cU, q0, cV, q1, cW, q2, q3, q4, q5, cX, fm, q6, q7, q8 int32
	var q9, jV, cY, ra, rb, rc, rd, jW, re, jX, jY, fn, rf, rg, rh, ri int32
	var jZ, u, rj, rk, rl, rm, rn, fo, ro, rp, Q, rq, j0, rr, rs, fp int32
	var rt, ru, j1, rv, a3, fq, j2, j3, cZ, bM, fr, rw, j4, aC, fs, rx int32
	var ry, rz, rA, j5, rB, ft, rC, rD, c0, rE, j6, al, aD, ab, c1, am int32
	var aE, ac, fu, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, rF, c2, rG, rH, rI, bN, fv, an, rJ, fw, rK, c3, a4, c4 int32
	var fx, km, kn, rL, ko, rM, kp, B, aF, ad, R, aG, ae, aH, ao, aI int32
	var ap, aJ, rN, aK, fy, kq, fz, rO, rP, rQ, kr, ks, rR, rS, rT, kt int32
	var rU, rV, ku, rW, rX, kv, rY, rZ, kw, r0, r1, r2, r3, kx, fA, fB int32
	var bO, af, j, a5, s, aL, o, a6, S, bP, a7, a8, ky, r4, fC, r5 int32
	var r6, r7, r8, c5, r9, sa, sb, kz, sc, sd, se, kA, sf, sg, sh, kB int32
	var kC, kD, si, sj, sk, aq, sl, sm, c6, fD, c7, sn, so, kE, sp, sq int32
	var sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, fE, sC, sD, sE, sF int32
	var n, C, sG, sH, kF, sI, sJ, sK, sL, kG, fF, sM, sN, sO, sP, kH int32
	var sQ, sR, sS, kI, kJ, D, fG, c8, c9, sT, da, a9, kK, kL, sU, db int32
	var dc, dd, sV, sW, sX, fH, fI, kM, kN, fJ, kO, kP, sY, kQ, kR, kS int32
	var de, sZ, s0, df, kT, kU, kV, s1, s2, s3, kW, kX, s4, s5, s6, kY int32
	var dg, s7, s8, bQ, s9, ta, dh, fK, tb, kZ, k0, k1, k2, di, bR, tc int32
	var v, fL, ba, fM, k3, aM, td, fN, te, k4, tf, tg, th, dj, k5, ti int32
	var k6, fO, k7, tj, tk, tl, tm, tn, to, tp, aN, ar, k8, k9, la, fP int32
	var tq, tr, ts, tt, tu, tv, tw, tx, ty, lb, bb, fQ, fR, dk, dl, tz int32
	var lc, tA, tB, tC, tD, dm, bS, ld, le, tE, tF, lf, lg, tG, tH, tI int32
	var tJ, tK, tL, tM, tN, tO, tP, lh, tQ, tR, tS, li, lj, tT, fS, tU int32
	var tV, dn, fT, lk, fU, ll, lm, ln, lo, fV, lp, tW, tX, lq, lr, ls int32
	var lt, lu, lv, lw, do, tY, tZ, fW, fX, fY, lx, t0, t1, ly, lz, fZ int32
	var lA, bT, lB, lC, f0, lD, bU, t2, t3, t4, lE, t5, f1, f2, f3, lF int32
	var t6, t7, lG, t8, lH, lI, bV, t9, lJ, ua, ub, uc, ud, ue, dp, lK int32
	var lL, lM, bW, uf, ug, f4, uh, lN, f5, ui, uj, lO, lP, uk, ul, um int32
	var f6, un, uo, up, lQ, lR, uq, lS, ur, us, ut, lT, uu, lU, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, lV, lW, uv, as, bX, bc, bY, dq, dr, ds, ag, bZ int32
	var bd, b0, dt, du, b1, dv, dw, b2, b3, dx, aO, dy, b4, uw, ux, uy int32
	var uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, be, bf, bg, bh, bi int32
	var bj, b5, bk, aP, aQ, aR, aS, aT, at, b6, b7, b8, b9, T, w, uK int32
	var uL, uM, uN, uO, uP, uQ, lX, lY, lZ, l6, gu, l7, uR, uS, uT, uU int32
	var uV, uW, uX, uY, uZ, u0, U, H, I, V, E, u1, u2, u3 int32
	var gv, gw, l8, l9, gx, gy, bl, bm, bn, gz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nE, ob, oj, pC, pK, pP, pV, pZ, qa, qe, qi, qm, qw, qQ, qX, ro
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rr, rz, rR, rU, r0, r2, r7, sa, sf, si, sl, sn, sp, sr, st, sv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sx, sz, sE, sI, sK, s2, s5, tf, tj, to, tv, tx, tI, tK, tO, tQ
	_, _, _, _, _ = us, uw, uC, uV, uX
	h = 0
	ma = m.G0
	e = ma - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if mb != 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
	gA = l1 + 52
	mc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if md&1 != 0 {
		goto aQ
	}
	gG = gA
aR:
	mf = *(*int32)(unsafe.Add(a, uint32(gG)))
	m.StepsLeft = b - 1
	c = Fn16392(m, l0, 0, mc, mf)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ca == 0 {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)))
	mh = *(*int32)(unsafe.Add(a, uint32(gH)+536))
	if mh == 0 {
		goto aS
	}
aT:
	m.StepsLeft = b - 1
	Fn16235(m, gH, ca)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	ml = mk | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(ml)
	if c == 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = mm + 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if mn&2 == 0 {
		goto Q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gK != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = gJ
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8511078, e+32)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	mt = ms | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(mt)
	U = l1
	H = l2
	I = l3
	V = e
	E = i
b:
	m.StepsLeft = b - 1
	Fn16639(m, E, U)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	if H != 0 {
		goto aW
	}
aX:
	if I != 0 {
		goto aY
	}
R:
	m.G0 = V + 128
	m.StepsLeft = b
	return
aQ:
	gB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(gA)))
	if gC == 0 {
		goto aZ
	}
	dz = gB + 12
	gD = -1
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = gD + 1
	me = *(*int32)(unsafe.Add(a, uint32(dz)))
	if me != gC {
		dz = dz + 16
		gD = gE
		goto a0
	}
	gF = gE
a1:
	gG = gB + gF<<4
	goto aR
aZ:
	gF = -32768
	goto a1
a:
	m.StepsLeft = b
	return
aS:
	mi = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	gI = mi - 1
	*(*int32)(unsafe.Add(a, uint32(ca)+24)) = gI
	if gI != 0 {
		goto P
	}
	goto aT
Q:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if gP == 0 {
		goto a2
	}
	mu = *(*int32)(unsafe.Add(a, uint32(gO)+16))
	dD = mu + 12
	gQ = -1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = gQ + 1
	mv = *(*int32)(unsafe.Add(a, uint32(dD)))
	if mv != gP {
		dD = dD + 16
		gQ = gR
		goto a3
	}
	dE = gR
a4:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if mw == 0 {
		goto a5
	}
a6:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if mz&1 == 0 {
		goto a7
	}
S:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = gT
	p = gT
a8:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	mC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= mC {
		goto a9
	}
	K = h
ba:
	if J != 1 {
		goto bb
	}
bc:
	m.StepsLeft = b - 1
	mF = Fn16841(m, l0, c)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if mF != 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
bd:
	m.StepsLeft = b - 1
	mH = Fn16913(m, l0, c, p)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	if mH != 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cc = L + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if mJ&128 == 0 {
		bo = h
		goto T
	}
	if cd == 0 {
		goto be
	}
	ce = cd
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+55)))
	if mK&3 == 2 {
		bo = ce
		goto T
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	if gU != 0 {
		ce = gU
		goto bf
	}
	bo = 0
T:
	if cd == 0 {
		goto bg
	}
	dF = cd
	gV = L
	dG = h
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF == bo {
		goto bi
	}
	dH = gV
bj:
	dI = dG + 1
	gW = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if gW != 0 {
		dF = gW
		gV = dH
		dG = dI
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dI + cc
	dJ = dH
	l = bo
	au = dI
U:
	if l5 != 0 {
		goto bk
	}
	ah = dJ
	aU = cc
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ah
	mN = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	m.StepsLeft = b - 1
	g = Fn16258(m, i, base.I64_extend_i32_u(au+(au+mN)<<2+6))
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if g == 0 {
		U = l1
		H = l2
		I = l3
		V = e
		E = i
		goto b
	}
	mP = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	gX = 2
	av = g + mP<<(uint(gX)%32)
	W = av + au<<(uint(gX)%32) + 4
	cf = au + 1
	gY = 0
	gZ = base.B2i32(cf == gY)
	if gZ == gY {
		goto bm
	}
bn:
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cf+W))) = uint8(g0)
	g1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if g1 <= g0 {
		goto V
	}
	g2 = g1 << 2
	if g2 == 0 {
		goto V
	}
	base.MemoryFill(m, g, int32(255), g2)
V:
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = gv
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = gv
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = gv
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 512
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g3 == 0 {
		goto bo
	}
	f = g3
bp:
	mU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if mU <= 0 {
		goto bq
	}
	g5 = l2 + 8
	aw = 0
	dK = h
	dL = -1
	dM = h
	cg = h
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		goto bs
	}
bt:
	dN = g5 + aw<<4
	X = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	ch = 0
	if X == ch {
		ci = ch
		goto W
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if g6 == 0 {
		ci = ch
		goto W
	}
	dO = X + 1
	g7 = g6
	g8 = ch
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(g7&255)+uint32(_consts[50]))))
	g9 = mY + g8
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if ha != 0 {
		dO = dO + 1
		g7 = ha
		g8 = g9
		goto bu
	}
	ci = g9
W:
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	hb = ci & 255
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c+ci&15)+64)))
	he = hc + hd*12
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(he)+7)))
	if hb != m0 {
		goto X
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(he)))
	dP = X
	dQ = m1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dR == hf {
		goto bw
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[50]))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[50]))))
	if m2 != m3 {
		goto X
	}
bx:
	hg = 1
	dP = dP + hg
	dQ = dQ + hg
	goto bv
aU:
	cb = gK
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cb)))
	dA = mo
	dB = gJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if dC == gL {
		goto bA
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[50]))))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[50]))))
	if mp != mq {
		goto bB
	}
bC:
	gM = 1
	dA = dA + gM
	dB = dB + gM
	goto bz
bB:
	gN = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	if gN != 0 {
		cb = gN
		goto by
	}
	goto aV
bA:
	if dC != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cb
	goto Q
a2:
	dE = -32768
	goto a4
a7:
	m.StepsLeft = b - 1
	mA = Fn16911(m, l0, c, 130, l2, e+56)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	p = mA
	goto a8
a5:
	mx = *(*int32)(unsafe.Add(a, uint32(gO)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(mx)+28))
	if gS == 0 {
		goto S
	}
	my = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	if my == 0 {
		goto S
	}
	goto a6
a9:
	mD = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = mD
	goto ba
bb:
	mE = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < mE {
		goto bd
	}
	goto bc
be:
	dJ = L
	l = h
	au = h
	goto U
bg:
	dJ = L
	l = bo
	au = h
	goto U
bi:
	dH = dG + cc
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	mL = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	mM = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	ah = mM
	aU = mL
	goto bl
bm:
	base.MemoryFill(m, W, int32(1), cf)
	goto bn
Y:
	uR = *(*int32)(unsafe.Add(a, _consts[42]))
	if uR != 0 {
		goto bD
	}
bE:
	uZ = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[uZ].(func(*base.Module, int32))(m, gu)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	U = lX
	H = lY
	I = lZ
	V = l6
	E = l7
	goto b
Z:
	uK = *(*int32)(unsafe.Add(a, uint32(w)+364))
	if uint32(uK) <= uint32(T) {
		goto aa
	}
	uL = *(*int32)(unsafe.Add(a, uint32(w)+356))
	if uint32(uL) <= uint32(T) {
		goto bF
	}
	uN = *(*int32)(unsafe.Add(a, uint32(w)+360))
	if uint32(T) < uint32(uN) {
		goto aa
	}
	uO = *(*int32)(unsafe.Add(a, uint32(w)+344))
	*(*int32)(unsafe.Add(a, uint32(T))) = uO
	*(*int32)(unsafe.Add(a, uint32(w)+344)) = T
	U = b6
	H = b7
	I = b8
	V = b9
	E = w
	goto b
d:
	if at == 0 {
		lX = aP
		lY = aQ
		lZ = aR
		l6 = aS
		gu = aT
		l7 = at
		goto Y
	}
	b6 = aP
	b7 = aQ
	b8 = aR
	b9 = aS
	T = aT
	w = at
	goto Z
bo:
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if mQ == 0 {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	g4 = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if g4 == 0 {
		aP = l1
		aQ = l2
		aR = l3
		aS = e
		aT = g
		at = i
		goto d
	}
	f = g4
	goto bp
bG:
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	mS = mR | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(mS)
	goto bH
ab:
	bq = ax + co
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if nx&96 == 0 {
		goto ac
	}
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	hw = ny
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend16_s(hw) <= 0 {
		goto ac
	}
	hx = 0
	cp = g
	ea = 8
	hy = hx
	cq = hx
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 0 <= nz {
		br = cq
		goto p
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = nA + ea
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(hz+2))))
	if nB&96 == 0 {
		br = cq
		goto p
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(hz))))
	if eb == 0 {
		goto q
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if nC != 0 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ec == 0 {
		goto q
	}
	nD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if eb <= nD {
		goto bK
	}
q:
	cr = 0
ad:
	if ax&255 != 0 {
		goto bL
	}
	hC = cr & 65533
bM:
	if hC&65535 == 0 {
		br = cq
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = 99999
	br = 1
p:
	hD = hy + 1
	hE = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if hD < hE {
		cp = cp + 4
		ea = ea + 12
		hy = hD
		cq = br
		goto bJ
	}
	if br != 0 {
		hw = hE
		goto bI
	}
ac:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if nH == 1 {
		goto bN
	}
	l8 = 0
bO:
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = l8
	hF = base.B2i32(l4 == 5)
	aW = bq & 255
	cs = 0
	nI = *(*int32)(unsafe.Add(a, uint32(l0)))
	l9 = *(*int64)(unsafe.Add(a, uint32(nI)+32))
	if l9&16384 == 0 {
		goto r
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if nJ != 0 {
		goto r
	}
	if g == 0 {
		goto bP
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if hW == 0 {
		goto bQ
	}
	bs = hW
	aX = 1
	ek = cs
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	if hX <= 0 {
		ay = aX
		az = ek
		goto g
	}
	el = bs + 36
	hY = hX
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(el)))
	nS = *(*int32)(unsafe.Add(a, uint32(g+hZ<<2)))
	if 0 <= nS {
		goto ae
	}
	if aW != 0 {
		goto bT
	}
bU:
	h0 = hY - 1
	if h0 != 0 {
		el = el + 8
		hY = h0
		goto bS
	}
	ay = aX
	az = ek
g:
	h6 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if h6 != 0 {
		bs = h6
		aX = ay
		ek = az
		goto bR
	}
	er = ay
	es = az
bV:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if h7 != 0 {
		goto bW
	}
	ev = cs
bX:
	ic = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	if ic != 0 {
		goto bY
	}
	ie = cv + 60
	ig = cv - -64
bZ:
	ih = 13710644
	ii = *(*int32)(unsafe.Add(a, uint32(ie)))
	if ii == 0 {
		ez = ih
		goto s
	}
	ij = ig
	ik = ii
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ij)))
	nY = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	if ev != nY {
		goto af
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	ew = nZ
	ex = et
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if ey == il {
		goto b2
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[50]))))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[50]))))
	if n0 != n1 {
		goto af
	}
b3:
	im = 1
	ew = ew + im
	ex = ex + im
	goto b1
bq:
	ax = h
	hv = -1
	aV = h
	co = h
	goto ab
b4:
	ax = bp
	hv = d5
	aV = d6
	co = d7
	goto ab
bs:
	mV = *(*int32)(unsafe.Add(a, uint32(g5+aw<<4)))
	m.StepsLeft = b - 1
	mW = Fn16819(m, e+60, mV)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if mW != 0 {
		aP = l1
		aQ = l2
		aR = l3
		aS = e
		aT = g
		at = i
		goto d
	}
	goto bt
ag:
	ht = *(*int32)(unsafe.Add(a, uint32(l0)))
	no = *(*int32)(unsafe.Add(a, uint32(ht)+372))
	if no == 0 {
		goto ah
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+201)))
	if np != 0 {
		goto ah
	}
	nq = *(*int32)(unsafe.Add(a, uint32(c)))
	nr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ns = *(*int32)(unsafe.Add(a, uint32(nr+dE<<4)))
	m.StepsLeft = b - 1
	nt = Fn16809(m, l0, 23, nq, hs, ns)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	switch nt {
	case 0:
		bp = d4
		goto t
	case 1:
		b6 = l1
		b7 = l2
		b8 = l3
		b9 = e
		T = g
		w = i
		goto Z
	default:
	}
	d9 = 0
	if N < d9 {
		bp = d9
		goto t
	}
	nv = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if d8 == nv {
		bp = d9
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g+d8<<2))) = -1
ah:
	bp = d4
t:
	hu = aw + 1
	nw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hu < nw {
		aw = hu
		dK = bp
		dL = d5
		dM = d6
		cg = d7
		goto br
	}
	goto b4
u:
	*(*int32)(unsafe.Add(a, uint32(g+N<<2))) = aw
	nn = *(*int32)(unsafe.Add(a, uint32(d0+N*12)))
	d4 = dZ
	hs = nn
	d5 = d1
	d6 = d2
	d7 = d3
	d8 = N
	goto ag
b5:
	if 0 <= N {
		goto b6
	}
	if l != 0 {
		goto ai
	}
	cl = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(cl+X))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[51]))))
	if dW == hp {
		goto b8
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[50]))))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+uint32(_consts[50]))))
	if nd == ne {
		goto aj
	}
	cm = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(cm+X))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[52]))))
	if dX == hq {
		goto ca
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[50]))))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+uint32(_consts[50]))))
	if nf == ng {
		goto ak
	}
	cn = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cn+X))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[53]))))
	if dY == hr {
		goto cc
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[50]))))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[50]))))
	if nh != ni {
		goto ai
	}
cd:
	cn = cn + 1
	goto cb
v:
	goto b5
X:
	hh = 1
	hi = base.I32_extend16_s(mZ)
	if hi <= hh {
		goto ce
	}
	hj = hi
cf:
	cj = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = hc + cj*12
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+7)))
	if m4 != hb {
		goto al
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(hk)))
	dS = X
	dT = m5
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if dU == hl {
		goto ci
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[50]))))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[50]))))
	if m6 != m7 {
		goto al
	}
cj:
	hm = 1
	dS = dS + hm
	dT = dT + hm
	goto ch
bw:
	if dR != 0 {
		goto bx
	}
	N = hd
	goto v
ce:
	hj = hh
	goto cf
ck:
	N = -1
	goto v
al:
	hn = cj + 1
	if hn != hj {
		cj = hn
		goto cg
	}
	goto ck
ci:
	if dU != 0 {
		goto cj
	}
	N = cj
	goto v
b6:
	m8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if m8 == N {
		goto cl
	}
	dV = 0
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(ck+N*12)+10)))
	if base.B2i32(l == dV)|base.B2i32(ho&1 == dV) == dV {
		goto cm
	}
	if ho&96 == 0 {
		goto cn
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ck+N*12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = nb
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8937444, e+16)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	aP = l1
	aQ = l2
	aR = l3
	aS = e
	aT = g
	at = i
	goto d
cl:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = *(*int32)(unsafe.Add(a, uint32(dN)))
	dZ = 1
	d0 = m9
	d1 = aw
	d2 = na
	d3 = cg
	goto u
cm:
	dZ = dK
	d0 = ck
	d1 = dL
	d2 = dM
	d3 = 1
	goto u
cn:
	dZ = dK
	d0 = ck
	d1 = dL
	d2 = dM
	d3 = cg
	goto u
ai:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8512167, e)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	nm = nl | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(nm)
	aP = l1
	aQ = l2
	aR = l3
	aS = e
	aT = g
	at = i
	goto d
aj:
	cl = cl + 1
	goto b7
w:
	nj = *(*int32)(unsafe.Add(a, uint32(dN)))
	d4 = 1
	hs = 8826444
	d5 = aw
	d6 = nj
	d7 = cg
	d8 = -1
	goto ag
b8:
	if dW == 0 {
		goto w
	}
	goto aj
ak:
	cm = cm + 1
	goto b9
ca:
	if dX == 0 {
		goto w
	}
	goto ak
cc:
	if dY != 0 {
		goto cd
	}
	goto w
bK:
	hA = *(*int32)(unsafe.Add(a, uint32(ec+eb<<4-8)))
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = gw
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = gw
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = gw
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 10779
	hB = 0
	if hA == hB {
		cr = hB
		goto ad
	}
	m.StepsLeft = b - 1
	nE = Fn16396(m, e+96, hA)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	cr = nG
	goto ad
bL:
	hC = cr
	goto bM
bN:
	l8 = -1
	goto bO
x:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iA == 0 {
		goto co
	}
	iB = 0
	F = iA
	aZ = hF
	cA = iB
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(aW != iB)|base.B2i32(1 < uint32(z))|base.B2i32(F == l) == 0 {
		goto cq
	}
cr:
	od = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	iF = od + 1
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(F)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iF + oe
	cB = iF
	cC = aZ
am:
	if cB != 0 {
		iO = cB
		eM = cC
		goto cs
	}
	eL = cC
an:
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(cA+W)+1)) = uint8(iN)
	iO = iN
	eM = eL
cs:
	*(*int32)(unsafe.Add(a, uint32(av+cA<<2))) = iO
	iP = cA + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if iQ != 0 {
		F = iQ
		aZ = eM
		cA = iP
		goto cp
	}
	eN = eM
	bu = iP
ct:
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	iR = oq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iR
	eO = av + bu<<2
	*(*int32)(unsafe.Add(a, uint32(eO))) = iR
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eN
	iS = 0
	if base.B2i32(eN == iS)|gZ == iS {
		goto cu
	}
cv:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if or == 0 {
		goto cw
	}
cx:
	iT = 0
	m.StepsLeft = b - 1
	Fn16812(m, l0, base.B2i32(p|z != iT), dE)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	iU = 0
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if eP != 1 {
		goto cy
	}
	cE = iU
	k = iT
	i0 = h
	a0 = iU
	Y = h
cz:
	if J != 2 {
		goto cA
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	oy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = oy
	if K != 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	Fn16914(m, l0, c, l3, ah)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	eS = i1
	eT = l0
cC:
	m.StepsLeft = b - 1
	oA = Fn16819(m, e+60, l3)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if oA != 0 {
		goto cD
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	i2 = oC
	i3 = eS
	i4 = 1
	i5 = eT
cE:
	i6 = i2
	bw = i4
	Z = i3
	aa = i5
cF:
	if i6&255 == 1 {
		goto cG
	}
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	jZ = 1
	u = ri - jZ
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if rj&jZ == 0 {
		Q = h
		goto k
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if rk != 0 {
		Q = h
		goto k
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if rl|l5 != 0 {
		Q = h
		goto k
	}
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	if rm&8 != 0 {
		Q = h
		goto k
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fo = rn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fo
	m.StepsLeft = b - 1
	ro = Fn16675(m, f, 72, 0, fo)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	Q = fo
k:
	if bw == 0 {
		goto ao
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if rq&128 != 0 {
		goto ao
	}
	j0 = 0
	m.StepsLeft = b - 1
	rr = Fn16676(m, f, 76, j0, cE, k)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fp + 1
	m.StepsLeft = b - 1
	rt = Fn16676(m, f, 119, fp, 0, cE)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	al = j0
	aD = 0
	ab = ah
	c1 = bu
	am = fp
	aE = rt
	ac = h
ap:
	if K == 0 {
		goto cH
	}
	fu = al
	j7 = ab
	j8 = base.I32_extend16_s(ac)
	j9 = c1
	ka = am
	kb = ac
cI:
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if kc != 0 {
		goto cJ
	}
	kd = l0
cK:
	ke = 1
	*(*uint8)(unsafe.Add(a, uint32(kd)+20)) = uint8(ke)
	bO = fu
	af = fu
	j = j7
	a5 = j8
	s = h
	aL = j9
	o = ka
	a6 = K
	S = h
	bP = kb
	a7 = 1
	a8 = ke
y:
	ky = 0
	if l5 != 0 {
		goto cL
	}
	if base.B2i32(s != 2)&bw != 0 {
		goto cM
	}
cN:
	if J == 2 {
		goto l
	}
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = fC
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fC
	if s == fC {
		goto aq
	}
	if 0 <= a6 {
		goto cO
	}
cP:
	if 0 <= aL {
		goto cQ
	}
cR:
	if s != 2 {
		goto aq
	}
	if 0 < au+(aL^-1)>>31 {
		goto cS
	}
aq:
	m.StepsLeft = b - 1
	r7 = Fn16917(m, l0, c, 114, 0, L, W, e+96, e+48)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
l:
	if s != 0 {
		goto cT
	}
	if l|a7 != 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	sz = Fn16675(m, f, 35, o, u)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fE = sB - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fE
	m.StepsLeft = b - 1
	sC = Fn16675(m, f, 136, o, k)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sE = Fn16676(m, f, 30, j, fE, k)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	n = fE
	C = sC
e:
	if ax&255 != 0 {
		goto cV
	}
cW:
	if p|co|z == 0 {
		goto ar
	}
	if z != 0 {
		goto cX
	}
	kH = 0
cY:
	m.StepsLeft = b - 1
	sQ = Fn16928(m, l0, p, l2, 0, 3, c, l4)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	sS = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < sS {
		goto cZ
	}
c0:
	if l|ax&255 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	s5 = Fn16675(m, f, 81, k, Y)
	a = m.M
	b = m.StepsLeft
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
ar:
	kY = 1
	m.StepsLeft = b - 1
	dg = Fn16928(m, l0, p, l2, kY, kY, c, l4)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	if dg == 0 {
		goto c1
	}
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if s9&96 == 0 {
		di = dg
		bR = bQ
		goto z
	}
	if bQ <= 0 {
		fP = a8
		goto as
	}
	ta = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = 0
	fK = ta + 10
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	kZ = 31
	if uint32(kZ) <= uint32(dh) {
		goto c3
	}
	k0 = dh
c4:
	k1 = 0
	if base.B2i32(tb&96 == 0)|base.B2i32(int32(uint32(dg)>>(uint(k0)%32))&1 == k1) == k1 {
		goto c5
	}
	k2 = dh + 1
	if bQ != k2 {
		dh = k2
		fK = fK + 12
		goto c2
	}
	di = dg
	bR = bQ
z:
	if base.I32_extend16_s(bR) <= 0 {
		fP = a8
		goto as
	}
	tc = *(*int32)(unsafe.Add(a, uint32(e)+56))
	v = a0
	fL = 10
	ba = 0
	fM = g
	k3 = bR & 65535
	aM = a8
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if td == ba {
		goto c7
	}
	ti = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(ti+fL))))
	if k6&96 != 0 {
		goto c8
	}
	fO = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 0 <= fO {
		goto c9
	}
	if int32(uint32(di)>>(uint(ba)%32))&1|(base.B2i32(tc&1 == 0)|base.B2i32(31 < uint32(ba))) != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	to = Fn16675(m, f, 76, 0, v)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	aN = v
	ar = aM
f:
	k8 = 1
	k9 = ba + k8
	la = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if k9 < la {
		v = aN + k8
		fL = fL + 12
		ba = k9
		fM = fM + 4
		k3 = la
		aM = ar
		goto c6
	}
	fP = ar
as:
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if tq&96 != 0 {
		goto db
	}
dc:
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if ts&1 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn16823(m, f, c, a0)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16930(m, l0, p, 130, l2, 1, c, k, l4, n)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	if J == 2 {
		as = l0
		bX = l1
		bc = l2
		bY = l3
		dq = l4
		dr = l5
		ds = c
		ag = f
		bZ = e
		bd = n
		b0 = g
		dt = k
		du = s
		b1 = i
		dv = o
		dw = u
		b2 = p
		b3 = Z
		dx = C
		aO = Q
		dy = S
		b4 = aa
		goto A
	}
	if l != 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	tx = Fn16676(m, f, 30, j, n, k)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
de:
	lb = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < lb {
		goto df
	}
dg:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if tE&96 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn16929(m, l0, a0, c)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
at:
	if J == 2 {
		as = l0
		bX = l1
		bc = l2
		bY = l3
		dq = l4
		dr = l5
		ds = c
		ag = f
		bZ = e
		bd = n
		b0 = g
		dt = k
		du = s
		b1 = i
		dv = o
		dw = u
		b2 = p
		b3 = Z
		dx = C
		aO = Q
		dy = S
		b4 = aa
		goto A
	}
	lf = 255
	lg = bq & lf
	m.StepsLeft = b - 1
	Fn16931(m, l0, c, av, j, aU, Y, k, lg, l4&lf, n, e+52, g, 0)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	tH = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if tH|lg == 0 {
		goto au
	}
	if l != 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	tK = Fn16676(m, f, 30, j, n, k)
	a = m.M
	b = m.StepsLeft
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
au:
	if z != 0 {
		goto di
	}
dj:
	m.StepsLeft = b - 1
	Fn16933(m, l0, c, j, aU, av, -1)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	if fP != 0 {
		goto dk
	}
dl:
	lh = 0
	if base.B2i32(bq&255 == lh)&base.B2i32(uint32(z) <= 1) == lh {
		goto dm
	}
dn:
	if z != 0 {
		goto do
	}
	if s == 2 {
		goto dp
	}
	lV = 4
dq:
	lW = 0
	m.StepsLeft = b - 1
	Fn16934(m, l0, c, j, aU, Y, av, lV, lW, lW)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	as = l0
	bX = l1
	bc = l2
	bY = l3
	dq = l4
	dr = l5
	ds = c
	ag = f
	bZ = e
	bd = n
	b0 = g
	dt = k
	du = s
	b1 = i
	dv = o
	dw = u
	b2 = p
	b3 = Z
	dx = C
	aO = Q
	dy = S
	b4 = aa
A:
	if aO != 0 {
		goto dr
	}
ds:
	if b2 != 0 {
		goto dt
	}
du:
	switch du - 1 {
	case 0:
		goto av
	case 1:
		goto dv
	default:
	}
	m.StepsLeft = b - 1
	Fn16877(m, ag, bd)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uC = Fn16675(m, ag, 39, dv, dx)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
av:
	m.StepsLeft = b - 1
	Fn16877(m, ag, dw)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(as)+18)))
	if uF != 0 {
		goto B
	}
	uG = *(*int32)(unsafe.Add(a, uint32(as)+116))
	if dr|uG != 0 {
		goto B
	}
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(as)+28)))
	if uH&2 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn16921(m, as)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
B:
	if aO == 0 {
		be = bX
		bf = bc
		bg = bY
		bh = bZ
		bi = b0
		bj = b1
		b5 = b3
		bk = b4
		goto m
	}
	m.StepsLeft = b - 1
	Fn16922(m, ag, aO, 8729361)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	be = bX
	bf = bc
	bg = bY
	bh = bZ
	bi = b0
	bj = b1
	b5 = b3
	bk = b4
m:
	if bk == 0 {
		aP = be
		aQ = bf
		aR = bg
		aS = bh
		aT = bi
		at = bj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+280)) = b5
	aP = be
	aQ = bf
	aR = bg
	aS = bh
	aT = bi
	at = bj
	goto d
aw:
	z = iz
	goto x
r:
	iz = 0
	goto aw
C:
	if eG != 0 {
		iz = eF
		goto aw
	}
	goto r
bP:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if hG == 0 {
		goto dw
	}
	hH = hG
	hI = 0
	ee = ed + 1
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = (hI + hH&223) * -1640531535
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if hK != 0 {
		hH = hK
		hI = hJ
		ee = ee + 1
		goto dx
	}
	ef = hJ
dy:
	hL = *(*int32)(unsafe.Add(a, uint32(ct)+68))
	if hL != 0 {
		goto dz
	}
	hN = ct + 60
	hO = ct - -64
dA:
	hP = 13710644
	hQ = *(*int32)(unsafe.Add(a, uint32(hN)))
	if hQ == 0 {
		ej = hP
		goto D
	}
	hR = hO
	hS = hQ
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(hR)))
	nM = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if ef != nM {
		goto ax
	}
	nN = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	eg = nN
	eh = ed
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if ei == hT {
		goto dD
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[50]))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(hT)+uint32(_consts[50]))))
	if nO != nP {
		goto ax
	}
dE:
	hU = 1
	eg = eg + hU
	eh = eh + hU
	goto dC
dw:
	ef = 0
	goto dy
dz:
	nK = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	nL = base.I32_rem_u_s(ef, nK)
	hM = hL + nL<<3
	hN = hM
	hO = hM + 4
	goto dA
D:
	nQ = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	if nQ != 0 {
		goto dF
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eF = 1
	eG = base.B2i32(nR != 0)
	goto C
dG:
	ej = hP
	goto D
ax:
	hV = hS - 1
	if hV != 0 {
		hR = cu
		hS = hV
		goto dB
	}
	goto dG
dD:
	if ei != 0 {
		goto dE
	}
	ej = cu
	goto D
dF:
	z = 1
	goto x
bQ:
	er = 1
	es = cs
	goto bV
dH:
	em = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h1 == 0 {
		goto dI
	}
	en = 1
	if em == 0 {
		ay = aX
		az = en
		goto g
	}
	eo = em
	ep = h1
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if eq == h3 {
		goto dK
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[50]))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(h3)+uint32(_consts[50]))))
	if nU != nV {
		ay = aX
		az = en
		goto g
	}
dL:
	h4 = 1
	eo = eo + h4
	ep = ep + h4
	goto dJ
ae:
	goto dH
bT:
	nT = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if hZ == nT {
		goto ae
	}
	goto bU
ay:
	ay = 2
	az = h5
	goto g
dI:
	h2 = 1
	if em == 0 {
		h5 = h2
		goto ay
	}
	ay = aX
	az = h2
	goto g
dK:
	if eq != 0 {
		goto dL
	}
	h5 = en
	goto ay
bW:
	h8 = h7
	eu = et + 1
	h9 = cs
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = (h9 + h8&223) * -1640531535
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if ib != 0 {
		h8 = ib
		eu = eu + 1
		h9 = ia
		goto dM
	}
	ev = ia
	goto bX
bY:
	nW = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	nX = base.I32_rem_u_s(ev, nW)
	id = ic + nX<<3
	ie = id
	ig = id + 4
	goto bZ
s:
	io = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	if io == 0 {
		eF = er
		eG = es
		goto C
	}
	aY = io
	cx = er
	eA = es
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if ip <= 0 {
		cy = cx
		cz = eA
		goto az
	}
	iq = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	eB = 0
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < iq {
		goto dP
	}
dQ:
	iw = eB + 1
	if iw != ip {
		eB = iw
		goto dO
	}
	cy = cx
	cz = eA
az:
	iy = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if iy != 0 {
		aY = iy
		cx = cy
		eA = cz
		goto dN
	}
	eF = cy
	eG = cz
	goto C
dR:
	ez = ih
	goto s
af:
	in = ik - 1
	if in != 0 {
		ij = cw
		ik = in
		goto b0
	}
	goto dR
b2:
	if ey != 0 {
		goto b3
	}
	ez = cw
	goto s
dS:
	if l9&34359738368 != 0 {
		goto aA
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+26)))
	if n9 == 0 {
		goto aA
	}
	z = 2
	goto x
aB:
	goto dS
dP:
	ir = *(*int32)(unsafe.Add(a, uint32(aY+eB<<3)+40))
	bt = 0
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(g+bt<<2)))
	if n2 < 0 {
		goto dU
	}
dV:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = n4 + bt*12
	if ir != 0 {
		goto dW
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(is)+10)))
	if n8&1 != 0 {
		goto aB
	}
E:
	iv = bt + 1
	if iv != iq {
		bt = iv
		goto dT
	}
	goto dQ
dU:
	if aW == 0 {
		goto E
	}
	n3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if bt != n3 {
		goto E
	}
	goto dV
dW:
	n5 = *(*int32)(unsafe.Add(a, uint32(is)))
	eC = n5
	eD = ir
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if eE == it {
		goto dY
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[50]))))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(it)+uint32(_consts[50]))))
	if n6 != n7 {
		goto E
	}
dZ:
	iu = 1
	eC = eC + iu
	eD = eD + iu
	goto dX
dY:
	if eE != 0 {
		goto dZ
	}
	goto aB
aA:
	oa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if oa == c {
		goto d0
	}
	ix = cx
d1:
	cy = ix
	cz = 1
	goto az
d0:
	ix = 2
	goto d1
co:
	eN = hF
	bu = 0
	goto ct
aC:
	of = int32(*(*uint16)(unsafe.Add(a, uint32(F)+50)))
	if of == 0 {
		eL = aZ
		goto an
	}
	iG = 0
	eH = iG
	eI = 8
	iH = iG
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iI = int32(*(*int16)(unsafe.Add(a, uint32(og+eH))))
	if 0 <= iI {
		goto d3
	}
	oi = *(*int32)(unsafe.Add(a, uint32(F)+40))
	iJ = *(*int32)(unsafe.Add(a, uint32(oi+eI)))
	gy = 0
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = gy
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = gy
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = gy
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 10779
	if iJ != 0 {
		goto d4
	}
	eJ = 0
d5:
	if ax&255 != 0 {
		goto d6
	}
	iK = eJ & 65533
d7:
	if iK&65535 != 0 {
		goto aD
	}
d8:
	iL = iH + 1
	om = int32(*(*uint16)(unsafe.Add(a, uint32(F)+50)))
	if uint32(iL) < uint32(om) {
		eH = eH + 2
		eI = eI + 16
		iH = iL
		goto d2
	}
	eL = aZ
	goto an
cq:
	iC = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if iC == 0 {
		goto aC
	}
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = gx
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = gx
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = gx
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 10779
	m.StepsLeft = b - 1
	ob = Fn16396(m, e+96, iC)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	if ax&255 != 0 {
		goto d9
	}
	iE = iD & 65533
ea:
	if iE == 0 {
		goto aC
	}
	goto cr
d9:
	iE = iD
	goto ea
eb:
	on = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eK = on + 1
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(F)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eK + oo
	if l4 != 11 {
		cB = eK
		cC = aZ
		goto am
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(F)+54)))
	if op == 5 {
		goto ec
	}
	iM = aZ
ed:
	cB = eK
	cC = iM
	goto am
aD:
	goto eb
d3:
	oh = *(*int32)(unsafe.Add(a, uint32(g+iI<<2)))
	if oh < 0 {
		goto d8
	}
	goto aD
d4:
	m.StepsLeft = b - 1
	oj = Fn16396(m, e+96, iJ)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	eJ = ol
	goto d5
d6:
	iK = eJ
	goto d7
ec:
	iM = 1
	goto ed
cu:
	base.MemoryFill(m, W, int32(1), cf)
	goto cv
cw:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(f)+153)))
	ot = os | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+153)) = uint8(ot)
	goto cx
cy:
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cD = iV + 1
	ov = *(*int32)(unsafe.Add(a, uint32(eO)))
	if p|co == 0 {
		goto ee
	}
ef:
	ow = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	iW = iV + 2
	eQ = cD + ow
eg:
	iX = eQ + 1
	iY = p | bq&255 | z
	if iY != 0 {
		goto eh
	}
	eR = eQ
ei:
	ox = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eR + ox
	if iY != 0 {
		goto ej
	}
	iZ = cD
ek:
	cE = ov
	k = cD
	i0 = iW
	a0 = eR + 1
	Y = iZ
	goto cz
ee:
	if z == 0 {
		iW = h
		eQ = cD
		goto eg
	}
	goto ef
eh:
	eR = iX
	goto ei
ej:
	iZ = iX
	goto ek
cA:
	bv = 0
	if K == bv {
		eS = bv
		eT = bv
		goto cC
	}
	i6 = eP
	bw = bv
	Z = bv
	aa = h
	goto cF
cB:
	i2 = eP
	i3 = i1
	i4 = 0
	i5 = l0
	goto cE
cD:
	be = l1
	bf = l2
	bg = l3
	bh = e
	bi = g
	bj = i
	b5 = eS
	bk = eT
	goto m
cG:
	eU = 0
	oD = m.G0
	ai = oD - 48
	m.G0 = ai
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i7 == eU {
		A = eU
		goto aE
	}
	cF = i7
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if bx == oE {
		goto em
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	if i8 != 0 {
		cF = i8
		goto el
	}
	A = eU
aE:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q + 1
	i9 = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	O = i9 + 2
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+108))
	oF = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if oF <= cG {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cG + 1
	oI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	by = oI + cG*20
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = ja
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ja
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(by))) = 119
	jb = cG
eo:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eV = a1 + O
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eV
	G = a1 + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= oJ {
		goto ep
	}
	bz = eV + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bz
	cK = 0
	m.StepsLeft = b - 1
	bA = Fn16875(m, l0, l1, l3, cK, cK, cK, 4, cK)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	if bA == 0 {
		goto F
	}
	py = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < py {
		goto eq
	}
er:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if pI&128 == 0 {
		goto es
	}
	jB = c + 8
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(jB)))
	pS = int32(*(*uint16)(unsafe.Add(a, uint32(e9)+55)))
	if pS&3 != 2 {
		jB = e9 + 20
		goto et
	}
	pT = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	fa = int32(*(*int16)(unsafe.Add(a, uint32(pT))))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pU = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pU <= fb {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fb + 1
	pX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bE = pX + fb*20
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bE))) = 180
ev:
	jC = a1 + 2
	jD = fa + a1 + 3
	fc = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pY = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pY <= fc {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fc + 1
	p1 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bF = p1 + fc*20
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = jE
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = jE
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = jC
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(bF))) = 82
n:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+46)))
	if p2 != 0 {
		goto ex
	}
	cM = eV + 1
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if jH != 0 {
		goto ey
	}
	jI = l0
ez:
	qc = 1
	*(*uint8)(unsafe.Add(a, uint32(jI)+20)) = uint8(qc)
	fe = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qd = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qd <= fe {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fe + 1
	qg = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bG = qg + fe*20
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(bG))) = 98
eB:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qh = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qh <= ff {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ff + 1
	qk = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bH = qk + ff*20
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = jJ
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = jJ
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bH))) = 128
eD:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ql = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ql <= fg {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fg + 1
	qo = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bI = qo + fg*20
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bI))) = 129
	cN = bA
G:
	qp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if qp == 1 {
		goto eF
	}
eG:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qr = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qr <= cO {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cO + 1
	qu = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cP = qu + cO*20
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(cP))) = 35
	fh = cO
eI:
	if -1 <= i9 {
		goto eJ
	}
eK:
	m.StepsLeft = b - 1
	Fn16919(m, l0, c)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qA = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qA <= cQ {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cQ + 1
	qD = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cR = qD + cQ*20
	*(*int32)(unsafe.Add(a, uint32(cR)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(cR))) = 7
	fj = cQ
eM:
	qE = *(*int32)(unsafe.Add(a, uint32(d)))
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(qE)+83)))
	if qF != 0 {
		goto H
	}
	qG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if fj < 0 {
		goto eN
	}
	jN = fj
eO:
	cS = qG + jN*20
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+1)))
	if qI != 0 {
		goto eP
	}
	if A == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = A
	qK = 244
	*(*uint8)(unsafe.Add(a, uint32(cS)+1)) = uint8(qK)
	qL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = qL + 1
H:
	jO = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < jO {
		goto eQ
	}
eR:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if jQ != 0 {
		goto eS
	}
	fk = l0
eT:
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(fk)+27)))
	qO = qN | 2
	*(*uint16)(unsafe.Add(a, uint32(fk)+27)) = uint16(qO)
	jR = fh + 1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qP = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qP <= fl {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fl + 1
	qS = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bL = qS + fl*20
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = jS
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = jS
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = jR
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bL))) = 39
eV:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qT = *(*int32)(unsafe.Add(a, uint32(d)))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(qT)+83)))
	if qU != 0 {
		goto eW
	}
	qV = *(*int32)(unsafe.Add(a, uint32(d)+104))
	jT = qV + fh*20
eX:
	*(*int32)(unsafe.Add(a, uint32(jT)+8)) = cT
	qW = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qW <= cT {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cT + 1
	qZ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cU = qZ + cT*20
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(cU))) = 123
F:
	m.G0 = ai + 48
	be = l1
	bf = l2
	bg = l3
	bh = e
	bi = g
	bj = i
	b5 = Z
	bk = aa
	goto m
em:
	A = cF
	goto aE
en:
	m.StepsLeft = b - 1
	oG = Fn16410(m, d, 119, q, O, 0)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	jb = oG
	goto eo
aF:
	m.StepsLeft = b - 1
	Fn16919(m, l0, c)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if q2 <= cW {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cW + 1
	q5 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cX = q5 + cW*20
	*(*int32)(unsafe.Add(a, uint32(cX)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(cX))) = 7
	fm = cW
e0:
	q6 = *(*int32)(unsafe.Add(a, uint32(d)))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(q6)+83)))
	if q7 != 0 {
		goto I
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if fm < 0 {
		goto e1
	}
	jV = fm
e2:
	cY = q8 + jV*20
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+1)))
	if ra != 0 {
		goto e3
	}
	if A == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = A
	rc = 244
	*(*uint8)(unsafe.Add(a, uint32(cY)+1)) = uint8(rc)
	rd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = rd + 1
I:
	jW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < jW {
		goto e4
	}
e5:
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if jY != 0 {
		goto e6
	}
	fn = l0
e7:
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(fn)+27)))
	rg = rf | 2
	*(*uint16)(unsafe.Add(a, uint32(fn)+27)) = uint16(rg)
	m.StepsLeft = b - 1
	Fn16886(m, bA)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	goto F
e8:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fd + 1
	q0 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cV = q0 + fd*20
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(cV))) = 123
	goto aF
ep:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if oK&128 == 0 {
		goto e9
	}
	je = c + 8
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(je)))
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+55)))
	if oT&3 != 2 {
		je = aA + 20
		goto fa
	}
	jf = 0
	oU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jg = int32(*(*int16)(unsafe.Add(a, uint32(oU))))
	jh = *(*int32)(unsafe.Add(a, uint32(g+jg<<2)))
	if jf <= jh {
		goto fb
	}
	oX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	y = Fn16258(m, oX, 52)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if y == 0 {
		goto fc
	}
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(y))) = bm
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = jk
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 1
	oZ = 65535
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(oZ)
	o0 = 76
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(o0)
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	jl = *(*int32)(unsafe.Add(a, uint32(o1)+140))
	if jl <= jk {
		goto fd
	}
fe:
	o3 = jg + 1
	*(*uint16)(unsafe.Add(a, uint32(y)+32)) = uint16(o3)
	aj = y
	ak = aA
c:
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	jm = Fn16770(m, o4, aj)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < o6 {
		goto ff
	}
	cJ = jm
fg:
	m.StepsLeft = b - 1
	Fn16926(m, l0, q, ak, cJ, l1, l3)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	e3 = 0
	if cJ == e3 {
		cN = e3
		goto G
	}
	m.StepsLeft = b - 1
	Fn16416(m, bx, cJ)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	cN = e3
	goto G
e9:
	if aV != 0 {
		goto fh
	}
	oN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = Fn16258(m, oN, 52)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if x == 0 {
		goto fi
	}
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bl
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(x))) = bl
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = cH
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = bl
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bl
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 1
	oP = 65535
	*(*uint16)(unsafe.Add(a, uint32(x)+34)) = uint16(oP)
	oQ = 76
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(oQ)
	oR = *(*int32)(unsafe.Add(a, uint32(l0)))
	jd = *(*int32)(unsafe.Add(a, uint32(oR)+140))
	if cH < jd {
		aj = x
		ak = cH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = jd
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8912795, ai+16)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	aj = x
	ak = cH
	goto c
fh:
	eW = 0
	m.StepsLeft = b - 1
	oL = Fn16828(m, bx, aV, eW, eW)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	aj = oL
	ak = eW
	goto c
fi:
	jc = 0
	aj = jc
	ak = jc
	goto c
fb:
	ji = *(*int32)(unsafe.Add(a, uint32(l2+jh<<4)+8))
	if ji == 0 {
		aj = jf
		ak = aA
		goto c
	}
	jj = 0
	m.StepsLeft = b - 1
	oV = Fn16828(m, bx, ji, jj, jj)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	aj = oV
	ak = aA
	goto c
fc:
	aj = 0
	ak = aA
	goto c
fd:
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = jl
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8912795, ai+32)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto fe
ff:
	eX = g
	t = jm
	eY = 0
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 0 <= jn {
		goto fk
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	r = Fn16258(m, pg, 52)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	if r != 0 {
		goto fl
	}
fm:
	if t == 0 {
		goto fn
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	pq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if pq <= e1 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e1 + 1
	e2 = t + e1<<4
	*(*int32)(unsafe.Add(a, uint32(e2+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(e2+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e2+8))) = r
	aB = t
h:
	jt = eY + 1
	pu = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if jt < pu {
		eX = eX + 4
		t = aB
		eY = jt
		goto fj
	}
	cJ = aB
	goto fg
fk:
	jo = *(*int32)(unsafe.Add(a, uint32(l2+8+jn<<4)))
	if jo != 0 {
		goto fp
	}
	cI = 0
fq:
	if t == 0 {
		goto fr
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(t)))
	pc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if pc <= eZ {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eZ + 1
	e0 = t + eZ<<4
	*(*int32)(unsafe.Add(a, uint32(e0+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(e0+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e0+8))) = cI
	aB = t
	goto h
fp:
	jp = 0
	m.StepsLeft = b - 1
	o7 = Fn16828(m, bx, jo, jp, jp)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	cI = o7
	goto fq
fr:
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	pa = Fn16770(m, o9, cI)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	aB = pa
	goto h
fs:
	pd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	pe = Fn16839(m, pd, t, cI)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	aB = pe
	goto h
fl:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bn
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(r))) = bn
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = jq
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = bn
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	pi = 65535
	*(*uint16)(unsafe.Add(a, uint32(r)+34)) = uint16(pi)
	pj = 76
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(pj)
	pk = *(*int32)(unsafe.Add(a, uint32(l0)))
	jr = *(*int32)(unsafe.Add(a, uint32(pk)+140))
	if jr <= jq {
		goto ft
	}
fu:
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(js)
	pm = eY + js
	*(*uint16)(unsafe.Add(a, uint32(r)+32)) = uint16(pm)
	goto fm
ft:
	*(*int32)(unsafe.Add(a, uint32(ai))) = jr
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8912795, ai)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto fu
fn:
	pn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	po = Fn16770(m, pn, r)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	aB = po
	goto h
fo:
	pr = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ps = Fn16839(m, pr, t, r)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	aB = ps
	goto h
eq:
	ju = a1 + 3
	e4 = g
	a2 = 0
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 0 <= jv {
		goto fw
	}
	jw = a2 + ju
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pB <= e5 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = e5 + 1
	pE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bB = pE + e5*20
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = jw
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bB))) = 180
fy:
	jx = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if jx <= 0 {
		goto aG
	}
	pF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	pG = 1
	*(*uint16)(unsafe.Add(a, uint32(pF+jx*20-18))) = uint16(pG)
aG:
	jy = a2 + 1
	pH = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if jy < pH {
		e4 = e4 + 4
		a2 = jy
		goto fv
	}
	goto er
fw:
	pz = *(*int32)(unsafe.Add(a, uint32(l2+8+jv<<4)))
	m.StepsLeft = b - 1
	Fn16808(m, l0, pz, a2+ju)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	goto aG
fx:
	m.StepsLeft = b - 1
	pC = Fn16410(m, d, 180, P, a2, jw)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	goto fy
es:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pJ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pJ <= e6 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = e6 + 1
	pM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bC = pM + e6*20
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = jz
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = jz
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bC))) = 136
fA:
	e7 = a1 + 2
	if aV != 0 {
		goto fB
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pO = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if pO <= e8 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = e8 + 1
	pR = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bD = pR + e8*20
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = jA
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = jA
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bD))) = 136
	goto n
fz:
	m.StepsLeft = b - 1
	pK = Fn16410(m, d, 136, P, G, 0)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn16808(m, l0, aV, e7)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	goto n
fC:
	m.StepsLeft = b - 1
	pP = Fn16410(m, d, 136, P, e7, 0)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	goto n
eu:
	m.StepsLeft = b - 1
	pV = Fn16410(m, d, 180, P, fa, G)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	goto ev
ew:
	m.StepsLeft = b - 1
	pZ = Fn16410(m, d, 82, jD, jC, 0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto n
ex:
	jF = *(*int32)(unsafe.Add(a, uint32(d)))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+83)))
	if p3 == 0 {
		goto fD
	}
fE:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if fd < p9 {
		goto e8
	}
	jG = 0
	m.StepsLeft = b - 1
	qa = Fn16410(m, d, 123, P, jG, jG)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	goto aF
fD:
	p4 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cL = p4 + jb*20
	p5 = int32(*(*int8)(unsafe.Add(a, uint32(cL)+1)))
	p6 = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	m.StepsLeft = b - 1
	Fn16414(m, jF, p5, p6)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = 0
	p8 = 191
	*(*uint16)(unsafe.Add(a, uint32(cL))) = uint16(p8)
	goto fE
ey:
	jI = jH
	goto ez
eA:
	m.StepsLeft = b - 1
	qe = Fn16410(m, d, 98, G, O, cM)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	goto eB
eC:
	m.StepsLeft = b - 1
	qi = Fn16410(m, d, 128, q, bz, 0)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	goto eD
eE:
	m.StepsLeft = b - 1
	qm = Fn16410(m, d, 129, q, cM, bz)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	cN = bA
	goto G
eF:
	m.StepsLeft = b - 1
	Fn16886(m, cN)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	goto eG
eH:
	jK = 0
	m.StepsLeft = b - 1
	qs = Fn16410(m, d, 35, q, jK, jK)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	fh = qs
	goto eI
eJ:
	bJ = 0
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = bJ + G
	fi = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qv = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if qv <= fi {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fi + 1
	qy = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bK = qy + fi*20
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = jL
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bK))) = 95
fH:
	jM = bJ + 1
	if O != jM {
		bJ = jM
		goto fF
	}
	goto eK
fG:
	m.StepsLeft = b - 1
	qw = Fn16410(m, d, 95, q, bJ, jL)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	goto fH
eL:
	m.StepsLeft = b - 1
	qB = Fn16410(m, d, 7, 0, O, G)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	fj = qB
	goto eM
eN:
	qH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jN = qH - 1
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn16400(m, d, cS, A, -12)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	goto H
eQ:
	qM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if l4 == 11 {
		goto fI
	}
	jP = l4
fJ:
	*(*uint16)(unsafe.Add(a, uint32(qM+jO*20-18))) = uint16(jP)
	goto eR
fI:
	jP = 2
	goto fJ
eS:
	fk = jQ
	goto eT
eU:
	m.StepsLeft = b - 1
	qQ = Fn16410(m, d, 39, q, jR, 0)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	goto eV
eW:
	jT = 13710664
	goto eX
eY:
	jU = 0
	m.StepsLeft = b - 1
	qX = Fn16410(m, d, 123, q, jU, jU)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	goto F
eZ:
	m.StepsLeft = b - 1
	q3 = Fn16410(m, d, 7, 0, O, G)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	fm = q3
	goto e0
e1:
	q9 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jV = q9 - 1
	goto e2
e3:
	m.StepsLeft = b - 1
	Fn16400(m, d, cY, A, -12)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	goto I
e4:
	re = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if l4 == 11 {
		goto fK
	}
	jX = l4
fL:
	*(*uint16)(unsafe.Add(a, uint32(re+jW*20-18))) = uint16(jX)
	goto e5
fK:
	jX = 2
	goto fL
e6:
	fn = jY
	goto e7
i:
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if rN&128 != 0 {
		goto fM
	}
	m.StepsLeft = b - 1
	rR = Fn16675(m, f, 136, ad, k)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	if R == 0 {
		goto fN
	}
	ku = 0
	if ao == ku {
		fA = R
		fB = ku
		goto aH
	}
	m.StepsLeft = b - 1
	Fn16876(m, f, ao)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	fA = R
	fB = 0
aH:
	bO = B
	af = aF
	j = ad
	a5 = 0
	s = fA
	aL = aG
	o = ae
	a6 = aH
	S = aI
	bP = ap
	a7 = fB
	a8 = aJ
	goto y
fO:
	c2 = 4
	if p != 0 {
		bN = c2
		goto o
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if bq&255|(rG|z) != 0 {
		bN = c2
		goto o
	}
	rH = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if rH != 0 {
		bN = c2
		goto o
	}
	if l3 != 0 {
		goto fP
	}
fQ:
	bN = 12
o:
	fv = 0
	m.StepsLeft = b - 1
	an = Fn16875(m, l0, l1, l3, fv, fv, fv, bN, aU)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	if an == 0 {
		be = l1
		bf = l2
		bg = l3
		bh = e
		bi = g
		bj = i
		b5 = Z
		bk = aa
		goto m
	}
	fw = 1
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(an)+48)))
	c3 = rK & fw
	gz = *(*int64)(unsafe.Add(a, uint32(an)+20))
	a4 = base.I32_wrap_i64(int64(uint64(gz) >> 32))
	c4 = base.I32_wrap_i64(gz)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(an)+46)))
	if fx == fw {
		B = al
		aF = aD
		ad = ab
		R = fw
		aG = a4
		ae = am
		aH = c4
		ao = aE
		aI = an
		ap = ac
		aJ = c3
		goto i
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if km != 0 {
		goto fR
	}
	kn = l0
fS:
	rL = 1
	*(*uint8)(unsafe.Add(a, uint32(kn)+20)) = uint8(rL)
	ko = 2
	if fx != ko {
		goto fT
	}
	if base.B2i32(ab == a4)|base.B2i32(gz < 0) != 0 {
		B = al
		aF = aD
		ad = ab
		R = ko
		aG = a4
		ae = am
		aH = c4
		ao = aE
		aI = an
		ap = ac
		aJ = c3
		goto i
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(W+(a4-L)))))
	if rM != 0 {
		goto fU
	}
	kp = 2
fV:
	B = al
	aF = aD
	ad = ab
	R = kp
	aG = a4
	ae = am
	aH = c4
	ao = aE
	aI = an
	ap = ac
	aJ = c3
	goto i
aI:
	m.StepsLeft = b - 1
	Fn16890(m, l0, l3, u, 16)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	B = kf
	aF = kg
	ad = kh
	R = 1
	aG = ki
	ae = kj
	aH = K
	ao = kk
	aI = h
	ap = kl
	aJ = h
	goto i
cH:
	if l5 == 0 {
		goto fO
	}
	kf = al
	kg = aD
	kh = ab
	ki = c1
	kj = am
	kk = aE
	kl = ac
	goto aI
fW:
	if K == 0 {
		kf = bM
		kg = cZ
		kh = ah
		ki = bu
		kj = h
		kk = h
		kl = a3
		goto aI
	}
	fu = bM
	j7 = ah
	j8 = fq
	j9 = bu
	ka = h
	kb = a3
	goto cI
ao:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l != 0 {
		goto fX
	}
	a3 = 0
fY:
	fq = base.I32_extend16_s(a3)
	j2 = j1 + fq
	j3 = 1
	cZ = K + j2 + j3
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cZ
	bM = j1 + j3
	if l5 != 0 {
		goto fW
	}
	fr = fq + K
	if J == 2 {
		goto fZ
	}
	j4 = 0
f0:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aC + 1
	fs = j4 + fr
	if l == 0 {
		goto f1
	}
	m.StepsLeft = b - 1
	rz = Fn16676(m, f, 76, 0, bM, j2)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j5 = Fn16675(m, f, 119, aC, fs)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ft = Fn16894(m, l0, l)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	if ft == 0 {
		c0 = j5
		goto aJ
	}
	*(*uint16)(unsafe.Add(a, uint32(ft)+8)) = uint16(fs)
	m.StepsLeft = b - 1
	Fn16925(m, f, ft, -9)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	c0 = j5
aJ:
	if bw != 0 {
		al = bM
		aD = cZ
		ab = ah
		c1 = fr
		am = aC
		aE = c0
		ac = a3
		goto ap
	}
	m.StepsLeft = b - 1
	Fn16926(m, l0, aC, l, l2, l1, l3)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	if J == 2 {
		goto f2
	}
	j6 = ah
f3:
	al = bM
	aD = cZ
	ab = j6
	c1 = fr
	am = aC
	aE = c0
	ac = a3
	goto ap
fX:
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	a3 = rv
	goto fY
fZ:
	rw = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	j4 = rw
	goto f0
f1:
	m.StepsLeft = b - 1
	rx = Fn16675(m, f, 119, aC, fs)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	c0 = rx
	goto aJ
f2:
	j6 = aC
	goto f3
cJ:
	kd = kc
	goto cK
fP:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if rI&64 != 0 {
		bN = c2
		goto o
	}
	goto fQ
fR:
	kn = km
	goto fS
fT:
	B = al
	aF = aD
	ad = ab
	R = fx
	aG = a4
	ae = am
	aH = c4
	ao = aE
	aI = an
	ap = ac
	aJ = c3
	goto i
fU:
	kp = 0
	goto fV
aK:
	kx = 0
	fA = kx
	fB = kx
	goto aH
f4:
	kv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if kv != 0 {
		goto f5
	}
	m.StepsLeft = b - 1
	rY = Fn16918(m, i, l)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	kw = rY
f6:
	m.StepsLeft = b - 1
	r0 = Fn16806(m, f, 98, B, aK, aF, kw, aK)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r2 = Fn16411(m, f, 140, ae, aF, B, aK)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	goto aK
f7:
	m.StepsLeft = b - 1
	Fn16876(m, f, ao)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	bO = B
	af = B
	j = ad
	a5 = aK
	s = R
	aL = aG
	o = ae
	a6 = aH
	S = aI
	bP = ap
	a7 = h
	a8 = aJ
	goto y
fM:
	aK = base.I32_extend16_s(ap)
	if 0 < aK {
		goto f8
	}
f9:
	if R == 0 {
		goto f4
	}
	if ao != 0 {
		goto f7
	}
	bO = B
	af = B
	j = ad
	a5 = aK
	s = R
	aL = aG
	o = ae
	a6 = aH
	S = aI
	bP = ap
	a7 = h
	a8 = aJ
	goto y
f8:
	fy = 0
	kq = aK
	fz = B
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rP = int32(*(*int16)(unsafe.Add(a, uint32(rO+fy))))
	m.StepsLeft = b - 1
	Fn16916(m, f, c, ad, rP, fz)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	kr = 1
	ks = kq - kr
	if ks != 0 {
		fy = fy + 2
		kq = ks
		fz = fz + kr
		goto ga
	}
	goto f9
fN:
	rT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	kt = rT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kt
	*(*int32)(unsafe.Add(a, uint32(eO))) = kt
	m.StepsLeft = b - 1
	rU = Fn16676(m, f, 129, ae, cE, k)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	goto aK
f5:
	kw = kv
	goto f6
cL:
	n = u
	C = ky
	goto e
cM:
	m.StepsLeft = b - 1
	Fn16886(m, S)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	goto cN
cS:
	m.StepsLeft = b - 1
	c5 = Fn16813(m, f, 15)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sa = Fn16917(m, l0, c, 114, 0, L, W, e+96, e+48)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if c5 == 0 {
		goto l
	}
	kz = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if kz-1 == c5 {
		goto gb
	}
	sc = *(*int32)(unsafe.Add(a, uint32(f)))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(sc)+83)))
	if sd != 0 {
		goto gc
	}
	se = *(*int32)(unsafe.Add(a, uint32(f)+104))
	kA = se + c5*20
gd:
	*(*int32)(unsafe.Add(a, uint32(kA)+8)) = kz
	goto l
cO:
	r5 = 0
	*(*uint8)(unsafe.Add(a, uint32(W+(a6-L)))) = uint8(r5)
	goto cP
cQ:
	r6 = 0
	*(*uint8)(unsafe.Add(a, uint32(W+(aL-L)))) = uint8(r6)
	goto cR
gb:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = c5
	goto l
gc:
	kA = 13710664
	goto gd
cT:
	if base.B2i32(j == a6)|base.B2i32(j == aL) == 0 {
		goto ge
	}
gf:
	if s != 1 {
		goto gg
	}
	kC = u
gh:
	if l != 0 {
		goto gi
	}
	kD = k
gj:
	m.StepsLeft = b - 1
	si = Fn16675(m, f, 51, kD, u)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	n = kC
	C = ky
	goto e
ge:
	m.StepsLeft = b - 1
	sf = Fn16411(m, f, 27, j, u, af, a5)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	goto gf
gg:
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	kB = sh - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = kB
	kC = kB
	goto gh
gi:
	kD = af
	goto gj
cU:
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = sk - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aq
	m.StepsLeft = b - 1
	sl = Fn16675(m, f, 35, o, u)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if a7 != 0 {
		goto gk
	}
	m.StepsLeft = b - 1
	sv = Fn16675(m, f, 135, o, af)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sx = Fn16411(m, f, 27, j, aq, af, 0)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	n = aq
	C = c6
	goto e
gk:
	if J == 2 {
		n = aq
		C = c6
		goto e
	}
	if l != 0 {
		goto gl
	}
	m.StepsLeft = b - 1
	sr = Fn16675(m, f, 136, o, k)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	st = Fn16676(m, f, 30, j, aq, k)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	n = aq
	C = c6
	goto e
gl:
	fD = base.I32_extend16_s(bP)
	if 0 < fD {
		goto gm
	}
gn:
	m.StepsLeft = b - 1
	sp = Fn16411(m, f, 27, j, aq, bO, fD)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	n = aq
	C = c6
	goto e
gm:
	c7 = 0
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sn = Fn16676(m, f, 95, o, c7, c7+bO)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	kE = c7 + 1
	if fD != kE {
		c7 = kE
		goto gp
	}
	goto gn
cV:
	if bw != 0 {
		goto gq
	}
	if J == 2 {
		goto gr
	}
	kF = 0
gs:
	m.StepsLeft = b - 1
	sI = Fn16676(m, f, 95, o, kF+hv, Y)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
gt:
	m.StepsLeft = b - 1
	sK = Fn16814(m, f, 13, Y)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if kG != 0 {
		goto gu
	}
	fF = l0
gv:
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(fF)+27)))
	sN = sM | 2
	*(*uint16)(unsafe.Add(a, uint32(fF)+27)) = uint16(sN)
	goto cW
gq:
	m.StepsLeft = b - 1
	Fn16808(m, l0, aV, Y)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto gt
gr:
	sH = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	kF = sH
	goto gs
gu:
	fF = kG
	goto gv
cX:
	m.StepsLeft = b - 1
	sO = Fn16927(m, l0, c)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	kH = sO
	goto cY
cZ:
	kI = kH | sQ
	kJ = 0
	D = kJ
	fG = kJ
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = base.I32_extend16_s(D)
	if c9 < 0 {
		df = c9
		goto J
	}
	sT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if sT&32 == 0 {
		df = c9
		goto J
	}
	if D&65535 == 0 {
		goto gx
	}
	da = 0
	if 3 <= uint32(D-1) {
		goto gy
	}
	kM = da
	kN = da
gz:
	fJ = c8 + kN*12 + 10
	kO = fG & 3
	kP = kM
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sY = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	kQ = 1
	kR = int32(uint32(sY^-1)>>5)&kQ + kP
	kS = kO - kQ
	if kS != 0 {
		fJ = fJ + 12
		kO = kS
		kP = kR
		goto gA
	}
	de = kR
aL:
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(c8+c9*12)+10)))
	if sZ&32 == 0 {
		goto gB
	}
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	df = s0 + (D - de)
J:
	kT = i0 + base.I32_extend16_s(df)
	if kI == -1 {
		goto aM
	}
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(c8+D*12)+10)))
	if uint32(D) <= 31 {
		goto gC
	}
	if kU&1 == 0 {
		goto aN
	}
aM:
	m.StepsLeft = b - 1
	Fn16916(m, f, c, j, D, kT)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
gD:
	kW = 1
	kX = D + kW
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if kX < s4 {
		D = kX
		fG = fG + kW
		goto gw
	}
	goto c0
gx:
	de = 0
	goto aL
gy:
	a9 = c8 + 46
	kK = da
	kL = da
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(a9-36))))
	db = -1
	dc = 5
	dd = 1
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(a9-24))))
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(a9-12))))
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	fH = int32(uint32(sU^db)>>(uint(dc)%32))&dd + kK + int32(uint32(sV^db)>>(uint(dc)%32))&dd + int32(uint32(sW^db)>>(uint(dc)%32))&dd + int32(uint32(sX^db)>>(uint(dc)%32))&dd
	fI = kL + 4
	if D&2147450876 != fI {
		a9 = a9 + 48
		kK = fH
		kL = fI
		goto gE
	}
	if D&3 == 0 {
		de = fH
		goto aL
	}
	kM = fH
	kN = fI
	goto gz
gB:
	df = de
	goto J
aN:
	m.StepsLeft = b - 1
	s2 = Fn16675(m, f, 76, 0, kT)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	goto gD
gC:
	kV = 1
	if int32(uint32(kI)>>(uint(D)%32))&kV|kU&kV != 0 {
		goto aM
	}
	goto aN
c1:
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	di = 0
	bR = s8
	goto z
c3:
	k0 = kZ
	goto c4
c5:
	di = -1
	bR = bQ
	goto z
c7:
	fN = *(*int32)(unsafe.Add(a, uint32(f)+108))
	te = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if !(te <= fN) {
		*(*int32)(unsafe.Add(a, uint32(f)+108)) = fN + 1
		th = *(*int32)(unsafe.Add(a, uint32(f)+104))
		dj = th + fN*20
		k5 = 0
		*(*int32)(unsafe.Add(a, uint32(dj)+16)) = k5
		*(*int32)(unsafe.Add(a, uint32(dj)+12)) = k5
		*(*int32)(unsafe.Add(a, uint32(dj)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(dj))) = 76
		aN = v
		ar = aM
		goto f
	}
	k4 = 0
	m.StepsLeft = b - 1
	tf = Fn16410(m, f, 76, k4, v, k4)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	aN = v
	ar = aM
	goto f
c8:
	aN = k6<<26>>31 + v
	ar = aM
	goto f
c9:
	if a7 != 0 {
		goto gF
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l2+8+fO<<4)))
	m.StepsLeft = b - 1
	Fn16808(m, l0, tl, v)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	aN = v
	ar = aM
	goto f
gF:
	if J == 2 {
		goto gG
	}
	k7 = base.I32_extend16_s(bP)
gH:
	m.StepsLeft = b - 1
	tj = Fn16676(m, f, 95, o, fO+k7, v)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	aN = v
	ar = aM
	goto f
gG:
	k7 = k3
	goto gH
da:
	m.StepsLeft = b - 1
	Fn16916(m, f, c, j, ba, v)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	aN = v
	ar = 0
	goto f
db:
	m.StepsLeft = b - 1
	Fn16929(m, l0, a0, c)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	goto dc
dd:
	m.StepsLeft = b - 1
	tv = Fn16411(m, f, 27, j, n, af, a5)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto de
df:
	bb = a0
	fQ = g
	fR = 10
	dk = 0
	dl = lb
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(tz+fR))))
	if lc&96 != 0 {
		goto gJ
	}
	tA = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 0 <= tA {
		dm = bb
		bS = dl
		goto K
	}
	tB = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if dk == tB {
		dm = bb
		bS = dl
		goto K
	}
	m.StepsLeft = b - 1
	Fn16916(m, f, c, j, dk, bb)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	dm = bb
	bS = tD
K:
	ld = 1
	le = dk + ld
	if le < base.I32_extend16_s(bS) {
		bb = dm + ld
		fQ = fQ + 4
		fR = fR + 12
		dk = le
		dl = bS
		goto gI
	}
	goto dg
gJ:
	dm = lc<<26>>31 + bb
	bS = dl
	goto K
dh:
	m.StepsLeft = b - 1
	tI = Fn16411(m, f, 27, j, n, af, a5)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	goto au
di:
	m.StepsLeft = b - 1
	Fn16932(m, l0, c, k, 0, g, aW)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	tO = Fn16814(m, f, 145, j)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	tQ = Fn16675(m, f, 131, j, 0)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	goto dn
do:
	m.StepsLeft = b - 1
	Fn16932(m, l0, c, 0, Y, g, aW)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	if s == 2 {
		goto gK
	}
	li = 4
gL:
	lj = 0
	m.StepsLeft = b - 1
	Fn16934(m, l0, c, j, aU, Y, av, li, lj, lj)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	fS = 0
	tU = *(*int32)(unsafe.Add(a, uint32(l0)))
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(tU)+33)))
	if tV&64 == fS {
		f7 = l0
		f8 = l1
		f9 = l2
		ga = l3
		gb = l4
		gc = l5
		gd = c
		ge = f
		gf = e
		gg = n
		gh = g
		gi = k
		gj = s
		gk = i
		gl = o
		gm = u
		gn = p
		gp = Z
		gq = C
		gr = Q
		gs = S
		gt = aa
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if lk != 0 {
		goto gM
	}
	fV = fS
gN:
	lp = *(*int32)(unsafe.Add(a, uint32(dn)+68))
	if lp != 0 {
		goto gO
	}
	lr = dn + 60
	ls = dn - -64
gP:
	lt = 13710644
	lu = *(*int32)(unsafe.Add(a, uint32(lr)))
	if lu == 0 {
		fZ = lt
		goto M
	}
	lv = ls
	lw = lu
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(lv)))
	tY = *(*int32)(unsafe.Add(a, uint32(do)+16))
	if fV != tY {
		goto aO
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(do)+12))
	fW = fT
	fX = tZ
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if fY == lx {
		goto gS
	}
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[50]))))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+uint32(_consts[50]))))
	if t0 != t1 {
		goto aO
	}
gT:
	ly = 1
	fW = fW + ly
	fX = fX + ly
	goto gR
gK:
	li = 6
	goto gL
L:
	as = f7
	bX = f8
	bc = f9
	bY = ga
	dq = gb
	dr = gc
	ds = gd
	ag = ge
	bZ = gf
	bd = gg
	b0 = gh
	dt = gi
	du = gj
	b1 = gk
	dv = gl
	dw = gm
	b2 = gn
	b3 = gp
	dx = gq
	aO = gr
	dy = gs
	b4 = gt
	goto A
gM:
	fU = fT + 1
	ll = lk
	lm = fS
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = (lm + ll&223) * -1640531535
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	if lo != 0 {
		fU = fU + 1
		ll = lo
		lm = ln
		goto gU
	}
	fV = ln
	goto gN
gO:
	tW = *(*int32)(unsafe.Add(a, uint32(dn)+56))
	tX = base.I32_rem_u_s(fV, tW)
	lq = lp + tX<<3
	lr = lq
	ls = lq + 4
	goto gP
M:
	lA = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	if lA == 0 {
		f7 = l0
		f8 = l1
		f9 = l2
		ga = l3
		gb = l4
		gc = l5
		gd = c
		ge = f
		gf = e
		gg = n
		gh = g
		gi = k
		gj = s
		gk = i
		gl = o
		gm = u
		gn = p
		gp = Z
		gq = C
		gr = Q
		gs = S
		gt = aa
		goto L
	}
	bT = lA
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto N
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	if lB <= 0 {
		goto j
	}
	lC = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	f0 = 0
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lC {
		goto gX
	}
gY:
	lI = f0 + 1
	if lI != lB {
		f0 = lI
		goto gW
	}
j:
	lU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if lU != 0 {
		bT = lU
		goto gV
	}
	f7 = l0
	f8 = l1
	f9 = l2
	ga = l3
	gb = l4
	gc = l5
	gd = c
	ge = f
	gf = e
	gg = n
	gh = g
	gi = k
	gj = s
	gk = i
	gl = o
	gm = u
	gn = p
	gp = Z
	gq = C
	gr = Q
	gs = S
	gt = aa
	goto L
gZ:
	fZ = lt
	goto M
aO:
	lz = lw - 1
	if lz != 0 {
		lv = do
		lw = lz
		goto gQ
	}
	goto gZ
gS:
	if fY != 0 {
		goto gT
	}
	fZ = do
	goto M
N:
	m.StepsLeft = b - 1
	bV = Fn17108(m, l0, c, bT, l2)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	if bV == 0 {
		goto j
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lJ == 0 {
		goto g0
	}
	dp = lJ
g1:
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if lK != 0 {
		goto g2
	}
	lL = l0
g3:
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+120))
	if lM != 0 {
		goto g4
	}
g5:
	m.StepsLeft = b - 1
	uk = Fn17105(m, l0, bV, c, 2)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	um = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(um)+68)) = -1
	f6 = uk
g6:
	if f6 == 0 {
		goto j
	}
	un = *(*int32)(unsafe.Add(a, uint32(bV)))
	if un != 0 {
		goto g7
	}
	lQ = 1
g8:
	lR = 0
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	lS = uq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = lS
	ur = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	m.StepsLeft = b - 1
	us = Fn16806(m, dp, 49, k, lR, lS, ur, -4)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dp)+108))
	if lT <= 0 {
		goto j
	}
	uu = *(*int32)(unsafe.Add(a, uint32(dp)+104))
	*(*uint16)(unsafe.Add(a, uint32(uu+lT*20-18))) = uint16(base.B2i32(lQ == lR))
	goto j
gX:
	lD = *(*int32)(unsafe.Add(a, uint32(bT+f0<<3)+40))
	bU = 0
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(g+bU<<2)))
	if t2 < 0 {
		goto ha
	}
hb:
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lE = t4 + bU*12
	if lD != 0 {
		goto hc
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+10)))
	if t8&1 != 0 {
		goto N
	}
O:
	lH = bU + 1
	if lH != lC {
		bU = lH
		goto g9
	}
	goto gY
ha:
	if aW == 0 {
		goto O
	}
	t3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if bU != t3 {
		goto O
	}
	goto hb
hc:
	t5 = *(*int32)(unsafe.Add(a, uint32(lE)))
	f1 = lD
	f2 = t5
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if f3 == lF {
		goto he
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+uint32(_consts[50]))))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(lF)+uint32(_consts[50]))))
	if t6 != t7 {
		goto O
	}
hf:
	lG = 1
	f1 = f1 + lG
	f2 = f2 + lG
	goto hd
he:
	if f3 != 0 {
		goto hf
	}
	goto N
g0:
	ua = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ua == 0 {
		goto hg
	}
hh:
	m.StepsLeft = b - 1
	ud = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	dp = ud
	goto g1
hg:
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	uc = ub | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(uc)
	goto hh
g2:
	lL = lK
	goto g3
g4:
	bW = lM
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uf = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uf != bV {
		goto aP
	}
	ug = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if ug != 2 {
		goto aP
	}
	f4 = l0
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uh = *(*int32)(unsafe.Add(a, uint32(f4)+128))
	if uh == bV {
		goto hk
	}
hl:
	lO = *(*int32)(unsafe.Add(a, uint32(f4)+164))
	if lO != 0 {
		f4 = lO
		goto hj
	}
	f6 = bW
	goto g6
aP:
	lP = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if lP != 0 {
		bW = lP
		goto hi
	}
	goto g5
hk:
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if lN != 0 {
		goto hm
	}
	f5 = l0
hn:
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(f5)+27)))
	uj = ui | 2
	*(*uint16)(unsafe.Add(a, uint32(f5)+27)) = uint16(uj)
	goto hl
hm:
	f5 = lN
	goto hn
g7:
	uo = *(*int32)(unsafe.Add(a, uint32(l0)))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(uo)+33)))
	lQ = up & 32
	goto g8
dp:
	lV = 6
	goto dq
dr:
	m.StepsLeft = b - 1
	uw = Fn16675(m, ag, 87, aO, 1)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn16930(m, as, b2, 130, bc, 2, ds, dt, dq, bd)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn16877(m, ag, bd)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16886(m, dy)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	goto av
aa:
	uP = *(*int32)(unsafe.Add(a, uint32(w)+536))
	if uP == 0 {
		lX = b6
		lY = b7
		lZ = b8
		l6 = b9
		gu = T
		l7 = w
		goto Y
	}
	m.StepsLeft = b - 1
	Fn16238(m, w, T)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	U = b6
	H = b7
	I = b8
	V = b9
	E = w
	goto b
bF:
	uM = *(*int32)(unsafe.Add(a, uint32(w)+352))
	*(*int32)(unsafe.Add(a, uint32(T))) = uM
	*(*int32)(unsafe.Add(a, uint32(w)+352)) = T
	U = b6
	H = b7
	I = b8
	V = b9
	E = w
	goto b
bD:
	uS = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	uT = m.T0[uS].(func(*base.Module, int32) int32)(m, gu)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	uV = 13710252
	uW = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = uW - uT
	uX = 13710288
	uY = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = uY - 1
	goto bE
aW:
	m.StepsLeft = b - 1
	Fn16416(m, E, H)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn16239(m, E, I)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	goto R
	goto R
}
func Fn16776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, mq, s, J, mr, ms, mt, mu, mv, mw, mx, my, gz, o, Q, mz int32
	var mA, mB, gA, gB, gC, dY, gD, mC, gE, gF, mD, d, mE, cb, gG, mF int32
	var mG, gH, mH, mI, mJ, mK, mL, gI, gJ, cc, mM, dZ, d0, d1, gK, mN int32
	var mO, gL, gM, gN, mP, mQ, mR, gO, gP, gQ, d2, gR, mS, U, gS, mT int32
	var mU, gT, mV, mW, mX, mY, mZ, m0, m1, m2, gU, m3, m4, gV, m5, m6 int32
	var aj, bp, m7, m8, m9, na, nb, gW, nc, nd, ne, gX, nf, ao, ng, nh int32
	var ni, gY, ak, gZ, d3, nj, nk, nl, nm, nn, g0, d4, no, np, nq, nr int32
	var g1, cd, ce, ns, nt, nu, nv, nw, nx, ny, nz, g2, nA, nB, nC, Y int32
	var d5, nD, nE, nF, g3, g4, g5, d6, g6, nG, g7, g8, nH, l, nI, nJ int32
	var nK, nL, nM, g9, ha, nN, hb, nO, nP, nQ, d7, nR, hc, nS, hd, d8 int32
	var d9, nT, cf, nU, he, ea, hf, hg, hh, hi, bq, nV, ap, hj, hk, nW int32
	var hl, hm, nX, aq, nY, aJ, eb, nZ, hn, ec, n0, n1, br, ed, n2, ee int32
	var n3, n4, bs, n5, n6, ho, n7, n8, hp, ef, hq, hr, n9, hs, eg, ht int32
	var eh, hu, hv, oa, hw, cg, hx, ei, ej, ek, hy, ob, oc, hz, hA, hB int32
	var el, od, oe, of, bt, em, og, en, oh, oi, al, eo, oj, ep, ok, hC int32
	var hD, hE, hF, eq, hG, hH, er, es, et, ch, hI, eu, ev, hJ, ol, hK int32
	var bu, hL, hM, om, ew, ci, on, oo, hN, op, oq, or, os, hO, ot, ou int32
	var hP, hQ, ov, ow, hR, ox, ae, bv, cj, aK, hS, oy, ck, hT, hU, hV int32
	var oz, hW, oA, hX, oB, oC, oD, oE, hY, oF, oG, hZ, ex, h0, cl, ey int32
	var h1, oH, oI, oJ, aL, oK, oL, cm, ez, h2, h3, h4, eA, h5, h6, eB int32
	var h7, oM, oN, h8, h9, ia, ib, ic, id, ie, cn, oO, oP, eC, eD, eE int32
	var ig, oQ, oR, ih, ii, eF, oS, oT, ij, ik, oU, oV, il, oW, eG, im int32
	var in, oX, io, ip, oY, oZ, eH, o0, o1, o2, iq, ir, eI, o3, o4, o5 int32
	var o6, o7, is, o8, it, o9, eJ, iu, iv, pa, bw, g, pb, pc, I, pd int32
	var pe, iw, pf, ix, iy, pg, ar, K, ph, pi, iz, pj, iA, iB, pk, aa int32
	var pl, iC, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, iD, co, px int32
	var py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, iE, pM int32
	var pN, pO, pP, pQ, pR, pS, eK, pT, pU, pV, iF, pW, pX, pY, pZ, p0 int32
	var p1, iG, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, iH, qc, qd, qe int32
	var eL, iI, aM, iJ, iK, cp, qf, qg, iL, aN, qh, qi, qj, qk, ql, qm int32
	var qn, qo, iM, qp, qq, iN, qr, qs, eM, qt, bx, iO, cq, eN, iP, iQ int32
	var qu, qv, qw, qx, iR, eO, qy, qz, qA, qB, eP, qC, qD, iS, qE, qF int32
	var iT, qG, qH, qI, qJ, qK, qL, qM, iU, qN, qO, qP, qQ, iV, qR, qS int32
	var qT, qU, iW, eQ, qV, eR, qW, qX, qY, iX, qZ, q0, q1, q2, q3, q4 int32
	var iY, q5, q6, cr, cs, ct, cu, eS, cv, eT, eU, eV, cw, cx, cy, cz int32
	var eW, eX, cA, eY, eZ, e0, e1, c, G, t, r, e2, x, e3, k, u int32
	var e, v, iZ, i0, y, cB, cC, cD, i1, q7, i2, i3, aO, i4, i5, q8 int32
	var aP, i6, e4, q9, i7, e5, e6, as, ra, cE, cF, cG, cH, cI, cJ, cK int32
	var i8, i9, ja, at, jb, jc, jd, af, cL, je, e7, jf, jg, rb, jh, ji int32
	var cM, rc, jj, jk, jl, jm, rd, re, e8, e9, fa, jn, rf, rg, jo, jp int32
	var jq, jr, cN, js, rh, ri, fb, fc, fd, jt, rj, rk, ju, jv, au, cO int32
	var fe, jw, rl, rm, cP, ff, jx, rn, ro, cQ, fg, jy, rp, rq, jz, rr int32
	var rs, rt, jA, ru, rv, jB, rw, jC, rx, ry, jD, fh, fi, fj, jE, rz int32
	var rA, cR, cS, R, by, cT, rB, rC, rD, fk, rE, bz, rF, rG, cU, rH int32
	var rI, jF, jG, rJ, rK, jH, cV, fl, jI, rL, rM, rN, jJ, rO, rP, rQ int32
	var rR, rS, rT, rU, rV, rW, rX, jK, rY, rZ, am, av, aw, ax, ag, jL int32
	var r0, r1, r2, r3, r4, cW, jM, r5, jN, jO, r6, cX, r7, jP, cY, r8 int32
	var r9, fm, sa, bA, jQ, sb, jR, sc, sd, jS, fn, se, jT, jU, cZ, ay int32
	var fo, sf, jV, jW, jX, jY, jZ, sg, j0, j1, j2, j3, j4, sh, bB, bC int32
	var si, sj, sk, j5, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw int32
	var j6, fp, sx, fq, sy, sz, sA, sB, j7, j8, j9, ka, kb, kc, kd, bD int32
	var bE, bF, bG, bH, ab, bI, ke, sC, kf, c0, az, sD, kg, fr, kh, sE int32
	var ki, kj, kk, sF, kl, c1, c2, aQ, km, c3, kn, aR, ko, sG, c4, c5 int32
	var sH, sI, sJ, fs, ft, kp, kq, kr, fu, ks, sK, kt, ku, kv, sL, sM int32
	var c6, c7, c8, kw, sN, c9, aS, sO, sP, sQ, sR, sS, fv, sT, sU, aT int32
	var kx, aA, sV, bJ, sW, fw, ky, kz, kA, da, kB, kC, kD, kE, sX, kF int32
	var sY, kG, sZ, kH, s0, db, kI, fx, kJ, kK, kL, kM, s1, s2, s3, kN int32
	var fy, fz, kO, aU, s4, s5, s6, s7, fA, dc, s8, dd, kP, kQ, de, s9 int32
	var kR, kS, kT, kU, ta, df, kV, tb, ah, ac, aV, aW, aX, aB, V, aY int32
	var aZ, a0, a1, a2, aC, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, aD, aE, tc, kW, td, i, fB, Z, dg, kX, fC, kY, te int32
	var tf, tg, th, ti, dh, di, kZ, tj, tk, k0, tl, tm, k1, tn, to, k2 int32
	var k3, L, tp, k4, tq, k5, k6, tr, ts, tt, ai, bK, tu, tv, tw, k7 int32
	var tx, fD, ty, fE, fF, k8, tz, tA, tB, k9, dj, la, fG, tC, lb, fH int32
	var fI, fJ, fK, tD, tE, tF, lc, tG, fL, tH, fM, tI, tJ, ld, le, bL int32
	var tK, tL, lf, tM, lg, tN, tO, tP, lh, tQ, tR, tS, li, dk, bM, bN int32
	var bO, dl, bP, dm, dn, do, bQ, dp, bR, dq, dr, ds, bS, dt, du, bT int32
	var dv, dw, bU, dx, dy, dz, dA, dB, dC, dD, dE, fN, fO, fP, fQ, fR int32
	var fS, lj, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, lk, ll, lm, h, dF, an, bh, bi, bV, j int32
	var dG, bj, f, N, dH, bk, ad, bl, O, aF, bW, ln, bm, aG, dI, bX int32
	var bn, gd, lo, tT, tU, tV, lp, tW, lq, tX, tY, tZ, dJ, dK, lr, ls int32
	var lt, lu, lv, ge, q, dL, aH, gf, t0, t1, t2, t3, dM, gg, bY, t4 int32
	var t5, t6, t7, t8, gh, lw, t9, ua, ub, uc, ud, ue, bo, dN, uf, ug int32
	var uh, ui, lx, ly, uj, uk, lz, ul, um, W, X, lA, lB, lC, lD, lE int32
	var un, bZ, lF, b0, lG, uo, lH, lI, up, lJ, lK, lL, P, uq, ur, us int32
	var ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, lM, uE, uF, lN, gi int32
	var uG, uH, gj, gk, uI, uJ, uK, uL, uM, uN, uO, uP, gl, gm, uQ, uR int32
	var uS, uT, uU, uV, uW, lO, uX, lP, uY, uZ, u0, u1, u2, u3, u4, u5 int32
	var u6, u7, u8, u9, va, vb, vc, lQ, vd, ve, vf, vg, vh, lR, gn, vi int32
	var vj, lS, vk, lT, vl, vm, vn, vo, vp, dO, vq, vr, vs, vt, gp, lU int32
	var dP, vu, lV, gq, vv, vw, vx, vy, lW, vz, lX, lY, gr, vA, vB, gs int32
	var lZ, l6, vC, vD, gt, vE, vF, vG, l7, vH, vI, vJ, l8, vK, vL, vM int32
	var vN, vO, vP, vQ, vR, vS, l9, vT, vU, vV, vW, vX, vY, vZ, ma, aI int32
	var b1, b2, b3, b4, b5, dQ, b6, b7, b8, b9, ca, v0, v1, v2, v3, v4 int32
	var H, z, A, B, C, D, w, E, F, v5, mb, mc, md, me, mf, gu int32
	var mg, mh, v6, dR, dS, dT, S, gv, p, T, v7, v8, v9, wa, wb, wc int32
	var wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws int32
	var wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH int32
	var gw, wI, mi, mj, dU, gx, mk, ml, dV, dW, dX, mm, mn, mo, gy, mp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nj, ph, pU, pW, pY, p3, p5, p7, qi, qm, qy, qA, qC, qE, qH, qN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qP, qZ, q5, rL, si, sm, so, sq, sT, tQ, tY, t1, t4, uf, uh, ul
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uq, us, uy, uE, uJ, uT, uV, u0, u7, ve, vg, vl, vo, vx, vI, vN
	_, _, _, _, _ = vT, wl, wn, wC, wE
	n = 0
	mq = m.G0
	s = mq - 192
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+184)) = n
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if mr != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = 0
	if l2 != 0 {
		goto aV
	}
	gz = n
aW:
	o = 0
	Q = gz
u:
	mz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if mA&1 != 0 {
		goto aX
	}
	gF = l1 + 52
aY:
	mD = *(*int32)(unsafe.Add(a, uint32(gF)))
	m.StepsLeft = b - 1
	d = Fn16392(m, l0, 0, mz, mD)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cb == 0 {
		goto W
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	mF = *(*int32)(unsafe.Add(a, uint32(gG)+536))
	if mF == 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	Fn16235(m, gG, cb)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	mJ = mI | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(mJ)
	if d == 0 {
		cE = l1
		cF = o
		cG = l3
		cH = l5
		cI = s
		cJ = J
		cK = Q
		goto k
	}
	mK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = mK + 1
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if mL&2 == 0 {
		goto X
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gJ != 0 {
		goto a1
	}
a2:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(s)+100)) = gN
	*(*int32)(unsafe.Add(a, uint32(s)+96)) = gI
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8511078, s+96)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	mR = mQ | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(mR)
	H = l1
	z = o
	A = l3
	B = l5
	C = gN
	D = s
	w = J
	E = n
	F = Q
c:
	m.StepsLeft = b - 1
	Fn16639(m, w, H)
	a = m.M
	b = m.StepsLeft
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	if F == 0 {
		dR = z
		dS = A
		dT = B
		S = C
		gv = D
		p = w
		T = E
		goto Y
	}
	mb = z
	mc = A
	md = B
	me = C
	mf = D
	gu = w
	mg = E
	mh = F
a3:
	m.StepsLeft = b - 1
	Fn16416(m, gu, mh)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	dR = mb
	dS = mc
	dT = md
	S = me
	gv = mf
	p = gu
	T = mg
Y:
	if dT != 0 {
		goto a4
	}
a5:
	if dR != 0 {
		goto a6
	}
a7:
	if dS == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn16240(m, p, dS)
	a = m.M
	b = m.StepsLeft
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	if T == 0 {
		goto g
	}
	if p == 0 {
		goto Z
	}
	wa = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(wa) <= uint32(T) {
		goto aa
	}
	wb = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(wb) <= uint32(T) {
		goto a8
	}
	wd = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if uint32(T) < uint32(wd) {
		goto aa
	}
	we = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(T))) = we
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = T
g:
	if S == 0 {
		goto l
	}
	wr = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(wr) <= uint32(S) {
		goto ab
	}
	ws = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(ws) <= uint32(S) {
		goto a9
	}
	wu = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if uint32(S) < uint32(wu) {
		goto ab
	}
	wv = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(S))) = wv
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = S
l:
	m.G0 = gv + 192
	m.StepsLeft = b
	return
aU:
	m.StepsLeft = b - 1
	Fn16639(m, J, l1)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms == 0 {
		dR = l2
		dS = l3
		dT = l5
		S = n
		gv = s
		p = J
		T = n
		goto Y
	}
a:
	m.StepsLeft = b
	return
aV:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if mt&2 == 0 {
		o = l2
		Q = n
		goto u
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if mu != 0 {
		o = l2
		Q = n
		goto u
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	if mw != 0 {
		o = l2
		Q = n
		goto u
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	m.StepsLeft = b - 1
	Fn16640(m, J, l2, 1)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	gz = mx
	goto aW
aX:
	mB = *(*int32)(unsafe.Add(a, uint32(l0)))
	gA = *(*int32)(unsafe.Add(a, uint32(mB)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if gB == 0 {
		goto ba
	}
	gC = -1
	dY = gA + 12
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = gC + 1
	mC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if mC != gB {
		gC = gD
		dY = dY + 16
		goto bb
	}
	gE = gD
bc:
	gF = gA + gE<<4
	goto aY
ba:
	gE = -32768
	goto bc
aZ:
	mG = *(*int32)(unsafe.Add(a, uint32(cb)+24))
	gH = mG - 1
	*(*int32)(unsafe.Add(a, uint32(cb)+24)) = gH
	if gH != 0 {
		goto W
	}
	goto a0
m:
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+18)))
	if v0 != 0 {
		goto v
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(aI)+116))
	if v1 != 0 {
		goto v
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+28)))
	if v2&2 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn16921(m, aI)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
v:
	if b9 == 0 {
		H = b1
		z = b2
		A = b3
		B = b4
		C = b5
		D = b6
		w = b7
		E = b8
		F = ca
		goto c
	}
	m.StepsLeft = b - 1
	Fn16922(m, dQ, b9, 8725920)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	H = b1
	z = b2
	A = b3
	B = b4
	C = b5
	D = b6
	w = b7
	E = b8
	F = ca
	goto c
w:
	by = aP + 1
	if t != 0 {
		goto bd
	}
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = dU
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = dU
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = dU
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = dU
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = c
	if y != 0 {
		goto be
	}
	j7 = i0
bf:
	j8 = 0
	j9 = by
	ka = aO
	kb = aP
	kc = j7
	kd = -1
bg:
	bD = j8
	bE = j9
	bF = ka
	bG = kb
	bH = kd
	ab = kc
	bI = 1
x:
	ke = 0
	if r|base.B2i32(ab <= ke) == ke {
		goto bh
	}
	if r == 0 {
		c9 = cR
		goto y
	}
	kv = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab == kv {
		c9 = cR
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = kv
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ab
	m.StepsLeft = b - 1
	Fn16295(m, c, 8482358, e+32)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = R
	F = y
	goto c
bi:
	i9 = base.I32_wrap_i64(mi)
	if i9 != 0 {
		goto bj
	}
bk:
	ja = *(*int32)(unsafe.Add(a, uint32(r)))
	if ja <= 0 {
		cR = e6
		cS = e5
		R = as
		goto w
	}
	at = 0
	jb = e6
	jc = e5
	jd = ja
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(r+4+at<<2)))
	cL = 0
	if af == cL {
		cM = cL
		goto ac
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if je == 0 {
		cM = cL
		goto ac
	}
	e7 = af + 1
	jf = je
	jg = cL
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jf&255)+uint32(_consts[50]))))
	jh = rb + jg
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if ji != 0 {
		e7 = e7 + 1
		jf = ji
		jg = jh
		goto bm
	}
	cM = jh
ac:
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	jj = cM & 255
	jk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(k+cM&15)+64)))
	jm = jk + jl*12
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+7)))
	if jj != rd {
		goto ad
	}
	re = *(*int32)(unsafe.Add(a, uint32(jm)))
	e8 = af
	e9 = re
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if fa == jn {
		goto bo
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[50]))))
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+uint32(_consts[50]))))
	if rf != rg {
		goto ad
	}
bp:
	jo = 1
	e8 = e8 + jo
	e9 = e9 + jo
	goto bn
k:
	i8 = 0
	H = cE
	z = cF
	A = cG
	B = cH
	C = i8
	D = cI
	w = cJ
	E = i8
	F = cK
	goto c
X:
	gO = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if gP == 0 {
		goto bq
	}
	gQ = -1
	d2 = gO + 12
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = gQ + 1
	mS = *(*int32)(unsafe.Add(a, uint32(d2)))
	if mS != gP {
		gQ = gR
		d2 = d2 + 16
		goto br
	}
	U = gR
bs:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	mT = *(*int32)(unsafe.Add(a, uint32(gS)+372))
	if mT == 0 {
		goto ae
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+201)))
	if mU != 0 {
		goto ae
	}
	gT = 0
	mV = *(*int32)(unsafe.Add(a, uint32(d)))
	mW = *(*int32)(unsafe.Add(a, uint32(gO+U<<4)))
	m.StepsLeft = b - 1
	mX = Fn16809(m, l0, 18, mV, gT, mW)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if mX != 0 {
		H = l1
		z = o
		A = l3
		B = l5
		C = gT
		D = s
		w = J
		E = n
		F = Q
		goto c
	}
ae:
	mZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if m0 == 0 {
		goto bt
	}
bu:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if m4&1 == 0 {
		goto bv
	}
af:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(s)+152)) = gV
	aj = gV
bw:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if bp != 1 {
		goto bx
	}
by:
	m.StepsLeft = b - 1
	m8 = Fn16841(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	if m8 != 0 {
		cE = l1
		cF = o
		cG = l3
		cH = l5
		cI = s
		cJ = J
		cK = Q
		goto k
	}
bz:
	m.StepsLeft = b - 1
	na = Fn16913(m, l0, d, aj)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if na != 0 {
		cE = l1
		cF = o
		cG = l3
		cH = l5
		cI = s
		cJ = J
		cK = Q
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gW == 0 {
		goto bA
	}
	ao = gW
bB:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ng == 0 {
		goto bC
	}
bD:
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if gY != 0 {
		goto bE
	}
	ak = l0
bF:
	gZ = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	d3 = int32(1) << (uint(U) % 32)
	if gZ&d3 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+92)) = int32(int64(gZ) | int64(d3))
	if U != 1 {
		goto ag
	}
	m.StepsLeft = b - 1
	nj = Fn16312(m, ak)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
ag:
	nl = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = int32(int64(nl) | int64(d3))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+20)))
	nn = nm | base.B2i32(o|aj != 0)
	*(*uint8)(unsafe.Add(a, uint32(ak)+20)) = uint8(nn)
	g0 = 0
	if aj|(l3|base.B2i32(o == g0)) == g0 {
		goto bG
	}
	c = l0
	G = l1
	t = o
	r = l3
	e2 = l4
	x = l5
	e3 = U
	k = d
	u = ao
	e = s
	v = J
	iZ = n
	i0 = n
	y = Q
	cB = aj
	cC = n
	cD = bp
bH:
	m.StepsLeft = b - 1
	i1 = Fn16936(m, c, e3, k)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i3 = 1
	aO = i2 + i3
	i4 = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	i5 = aO + i4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i5
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	if q8 == i3 {
		goto bI
	}
	aP = aO
bJ:
	i6 = G + 8
	e4 = mZ & 128
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+28)))
	i7 = 0
	e5 = base.B2i32(q9&1088 == i7)
	e6 = -1
	if r == i7 {
		cR = e6
		cS = e5
		R = iZ
		goto w
	}
	mi = base.I64_extend_i32_s(i4) << 2
	m.StepsLeft = b - 1
	as = Fn16258(m, v, mi&4294967292)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	if as != 0 {
		goto bi
	}
	cE = G
	cF = t
	cG = r
	cH = x
	cI = e
	cJ = v
	cK = y
	goto k
a1:
	cc = gJ
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = *(*int32)(unsafe.Add(a, uint32(cc)))
	dZ = gI
	d0 = mM
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if d1 == gK {
		goto bM
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[50]))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+uint32(_consts[50]))))
	if mN != mO {
		goto bN
	}
bO:
	gL = 1
	dZ = dZ + gL
	d0 = d0 + gL
	goto bL
bN:
	gM = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if gM != 0 {
		cc = gM
		goto bK
	}
	goto a2
bM:
	if d1 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cc
	goto X
bq:
	U = -32768
	goto bs
bv:
	m.StepsLeft = b - 1
	m5 = Fn16911(m, l0, d, 128, 0, s+152)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	aj = m5
	goto bw
bt:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(m2)+28))
	if gU == 0 {
		goto af
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(gU)+48))
	if m3 == 0 {
		goto af
	}
	goto bu
bx:
	m7 = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if 0 < m7 {
		goto bz
	}
	goto by
bA:
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if nc == 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b - 1
	gX = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if gX == 0 {
		H = l1
		z = o
		A = l3
		B = l5
		C = 0
		D = s
		w = J
		E = n
		F = Q
		goto c
	}
	ao = gX
	goto bB
bP:
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ne = nd | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ne)
	goto bQ
bC:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+153)))
	ni = nh | 4
	*(*uint8)(unsafe.Add(a, uint32(ao)+153)) = uint8(ni)
	goto bD
bE:
	ak = gY
	goto bF
bG:
	d4 = 0
	no = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if no != 0 {
		goto b
	}
	np = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if np != 0 {
		goto b
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if nq == 1 {
		goto b
	}
	if l4 != 11 {
		cd = l4
		goto ah
	}
	nr = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if 0 <= nr {
		goto bR
	}
bS:
	cd = 2
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ns = *(*int32)(unsafe.Add(a, uint32(ce)))
	if ns != 1 {
		goto b
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+21)))
	if nt&6 != 0 {
		goto b
	}
	nu = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if nu != 0 {
		goto b
	}
	nv = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if nv != 0 {
		goto b
	}
	nw = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if nw != 0 {
		goto b
	}
	nx = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if nx != 0 {
		goto b
	}
	ny = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if ny != 0 {
		goto b
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if nz&1 != 0 {
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	nA = *(*int32)(unsafe.Add(a, uint32(g2)))
	if nA != 1 {
		goto b
	}
	nB = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	if nC != 180 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = ce + 8
	nD = *(*int32)(unsafe.Add(a, uint32(d5)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+15)))
	if nE&1 != 0 {
		goto bT
	}
	g8 = ce + 52
bU:
	nH = *(*int32)(unsafe.Add(a, uint32(g8)))
	m.StepsLeft = b - 1
	l = Fn16392(m, l0, 0, nD, nH)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if nJ == nK {
		goto bV
	}
bW:
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ha = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if (g9^ha)&128 != 0 {
		goto b
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	if nN != 0 {
		goto b
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(l)+34)))
	if hb != nO {
		goto b
	}
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(l)+32)))
	if nP != nQ {
		goto b
	}
	d7 = base.I32_extend16_s(hb)
	if ha&65536 != 0 {
		goto bX
	}
bY:
	if d7 <= 0 {
		goto z
	}
	hh = 0
	hi = hh
	bq = hh
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = nV + bq
	hj = 10
	hk = ap + hj
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(hk))))
	hl = 96
	hm = nW & hl
	nX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = nX + bq
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(aq+hj))))
	if hm != nY&hl {
		goto e
	}
	if hm != 0 {
		goto b0
	}
b1:
	ho = 5
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+ho))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+ho))))
	if n7 != n8 {
		goto e
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+10)))
	if hp&512 != 0 {
		goto b2
	}
	eg = 0
b3:
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+10)))
	if ht&512 != 0 {
		goto b4
	}
	cg = 0
b5:
	if eg == 0 {
		goto b6
	}
	if cg == 0 {
		goto b7
	}
	ei = eg
	ej = cg
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if ek == hy {
		goto b9
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[50]))))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[50]))))
	hz = ob - oc
	if hz != 0 {
		hB = hz
		goto ai
	}
ca:
	hA = 1
	ei = ei + hA
	ej = ej + hA
	goto b8
A:
	if e1 != 0 {
		aI = cr
		b1 = cs
		b2 = ct
		b3 = cu
		b4 = cv
		b5 = eV
		dQ = cw
		b6 = cx
		b7 = cy
		b8 = cz
		b9 = eX
		ca = cA
		goto m
	}
	c = cr
	G = cs
	t = ct
	r = cu
	e2 = eS
	x = cv
	e3 = eT
	k = eU
	u = cw
	e = cx
	v = cy
	iZ = cz
	i0 = eW
	y = cA
	cB = eY
	cC = eZ
	cD = e0
	goto bH
e:
	cr = l0
	cs = l1
	ct = o
	cu = l3
	eS = l4
	cv = l5
	eT = U
	eU = d
	eV = d4
	cw = ao
	cx = s
	cy = J
	cz = n
	eW = n
	eX = n
	cA = Q
	eY = aj
	eZ = n
	e0 = bp
	e1 = 0
	goto A
b:
	cr = l0
	cs = l1
	ct = o
	cu = l3
	eS = l4
	cv = l5
	eT = U
	eU = d
	eV = d4
	cw = ao
	cx = s
	cy = J
	cz = n
	eW = n
	eX = n
	cA = Q
	eY = aj
	eZ = n
	e0 = bp
	e1 = 0
	goto A
bR:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	if g1 != 11 {
		cd = g1
		goto ah
	}
	goto bS
bT:
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = *(*int32)(unsafe.Add(a, uint32(nF)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
	if g4 == 0 {
		goto cb
	}
	g5 = -1
	d6 = g3 + 12
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = g5 + 1
	nG = *(*int32)(unsafe.Add(a, uint32(d6)))
	if g4 != nG {
		g5 = g6
		d6 = d6 + 16
		goto cc
	}
	g7 = g6
cd:
	g8 = g3 + g7<<4
	goto bU
cb:
	g7 = -32768
	goto cd
bV:
	nL = *(*int32)(unsafe.Add(a, uint32(l)+60))
	nM = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if nL == nM {
		goto b
	}
	goto bW
z:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hK == 0 {
		goto ce
	}
	bu = hK
	hL = 0
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hM == 0 {
		goto e
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+54)))
	if om != 0 {
		goto cg
	}
	ew = hL
ch:
	ci = hM
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	on = Fn17120(m, bu, ci)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if on != 0 {
		goto cj
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if hN != 0 {
		ci = hN
		goto ci
	}
	goto e
bX:
	if g9&65536 == 0 {
		goto b
	}
	if d7 <= 0 {
		goto z
	}
	nR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = 4
	nS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hd = d7
	d8 = nR + hc
	d9 = nS + hc
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	cf = int32(uint32(nT) >> 4)
	if cf == 1 {
		goto aj
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	he = 4
	ea = int32(uint32(nU) >> (uint(he) % 32))
	if base.B2i32(cf == ea)|base.B2i32(cf == 3)&base.B2i32(ea == he) != 0 {
		goto aj
	}
	if base.B2i32(cf != 4)|base.B2i32(ea != 3) != 0 {
		goto b
	}
aj:
	hf = 12
	hg = hd - 1
	if hg != 0 {
		hd = hg
		d8 = d8 + hf
		d9 = d9 + hf
		goto ck
	}
	goto bY
b0:
	aJ = 0
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(aq+8))))
	if eb == aJ {
		br = aJ
		goto n
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	if nZ != 0 {
		br = 0
		goto n
	}
	hn = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if ec == hn {
		br = hn
		goto n
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if n0 < eb {
		br = 0
		goto n
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ec+eb<<4-8)))
	br = n1
n:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(ap+8))))
	if ed == 0 {
		bs = aJ
		goto o
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if n2 != 0 {
		bs = aJ
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ee == 0 {
		bs = aJ
		goto o
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if n3 < ed {
		bs = aJ
		goto o
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ee+ed<<4-8)))
	bs = n4
o:
	m.StepsLeft = b - 1
	n5 = Fn16989(m, 0, br, bs, -1)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	if n5 != 0 {
		goto b
	}
	goto b1
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	hq = Fn18585(m, ef)
	a = m.M
	b = m.StepsLeft
	if hp&4 != 0 {
		goto cl
	}
	hs = ef + hq
cm:
	eg = hs + 1
	goto b3
cl:
	hr = ef + hq + 1
	m.StepsLeft = b - 1
	n9 = Fn18585(m, hr)
	a = m.M
	b = m.StepsLeft
	hs = n9 + hr
	goto cm
b4:
	eh = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	hu = Fn18585(m, eh)
	a = m.M
	b = m.StepsLeft
	if ht&4 != 0 {
		goto cn
	}
	hw = eh + hu
co:
	cg = hw + 1
	goto b5
cn:
	hv = eh + hu + 1
	m.StepsLeft = b - 1
	oa = Fn18585(m, hv)
	a = m.M
	b = m.StepsLeft
	hw = oa + hv
	goto co
B:
	if el != 0 {
		goto e
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(ap+4))))
	if od&15 == 0 {
		goto ak
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	if oe&15 != 0 {
		goto ak
	}
	goto e
ai:
	el = hB
	goto B
b6:
	if cg != 0 {
		goto cp
	}
	hx = 0
cq:
	hB = hx
	goto ai
cp:
	hx = -1
	goto cq
b7:
	el = 1
	goto B
b9:
	if ek != 0 {
		goto ca
	}
	el = 0
	goto B
ak:
	if bq == 0 {
		goto p
	}
	of = int32(*(*uint16)(unsafe.Add(a, uint32(hk))))
	if of&96 != 0 {
		goto p
	}
	bt = 0
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ap+8))))
	if em == bt {
		al = bt
		goto q
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if og != 0 {
		al = bt
		goto q
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if en == 0 {
		al = bt
		goto q
	}
	oh = *(*int32)(unsafe.Add(a, uint32(en)))
	if oh < em {
		al = bt
		goto q
	}
	oi = *(*int32)(unsafe.Add(a, uint32(en+em<<4-8)))
	al = oi
q:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(aq+8))))
	if eo == 0 {
		goto C
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	if oj != 0 {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if ep == 0 {
		goto C
	}
	ok = *(*int32)(unsafe.Add(a, uint32(ep)))
	if eo <= ok {
		goto cr
	}
C:
	if al != 0 {
		goto e
	}
p:
	hJ = hi + 1
	ol = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if hJ < ol {
		hi = hJ
		bq = bq + 12
		goto bZ
	}
	goto z
cr:
	hC = 0
	hD = *(*int32)(unsafe.Add(a, uint32(ep+eo<<4-8)))
	if base.B2i32(al == hC) == base.B2i32(hD != hC) {
		goto b
	}
	if al == 0 {
		goto p
	}
	hE = *(*int32)(unsafe.Add(a, uint32(al)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if base.B2i32(eq == 0)|base.B2i32(eq != hG) != 0 {
		eu = eq
		ev = hG
		goto al
	}
	hH = 1
	er = hE + hH
	es = hF + hH
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if ch == 0 {
		eu = ch
		ev = et
		goto al
	}
	hI = 1
	if ch == et {
		er = er + hI
		es = es + hI
		goto cs
	}
	eu = ch
	ev = et
al:
	if eu-ev != 0 {
		goto b
	}
	goto p
am:
	ov = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ov == 0 {
		goto D
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if ow&4 != 0 {
		goto D
	}
	hR = 0
	ox = m.G0
	ae = ox - 32
	m.G0 = ae
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bv|cj == hR {
		goto E
	}
	aK = 0
	if base.B2i32(bv == aK)|base.B2i32(cj == aK) != 0 {
		aL = aK
		goto h
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bv)))
	oy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if hS != oy {
		aL = aK
		goto h
	}
	if hS <= 0 {
		goto E
	}
	ck = 0
	hT = hR
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = ck + bv
	hV = 16
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(hU+hV))))
	hW = ck + cj
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(hW+hV))))
	if oz == oA {
		goto cu
	}
	aL = aK
h:
	m.G0 = ae + 32
	if aL != 0 {
		goto D
	}
	goto e
ce:
	hQ = 0
	goto am
cv:
	hQ = ew
	goto am
cg:
	ew = 1
	goto ch
cj:
	op = *(*int32)(unsafe.Add(a, uint32(ci)+44))
	oq = *(*int32)(unsafe.Add(a, uint32(bu)+44))
	if op != oq {
		goto an
	}
	or = *(*int32)(unsafe.Add(a, uint32(l)+60))
	os = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if or != os {
		goto an
	}
	hO = *(*int32)(unsafe.Add(a, _consts[54]))
	if hO == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ot = m.T0[hO].(func(*base.Module, int32) int32)(m, 411)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	if ot == 0 {
		goto b
	}
an:
	hP = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if hP != 0 {
		bu = hP
		hL = ew
		goto cf
	}
	goto cv
D:
	oK = *(*int32)(unsafe.Add(a, uint32(l0)))
	wI = *(*int64)(unsafe.Add(a, uint32(oK)+32))
	if wI&16384 == 0 {
		goto F
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if oL != 0 {
		goto F
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if h2 == 0 {
		goto cw
	}
	h3 = h2
	h4 = 0
	eA = ez + 1
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = (h4 + h3&223) * -1640531535
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if h6 != 0 {
		h3 = h6
		h4 = h5
		eA = eA + 1
		goto cx
	}
	eB = h5
cy:
	h7 = *(*int32)(unsafe.Add(a, uint32(cm)+68))
	if h7 != 0 {
		goto cz
	}
	h9 = cm + 60
	ia = cm - -64
cA:
	ib = 13710644
	ic = *(*int32)(unsafe.Add(a, uint32(h9)))
	if ic == 0 {
		eF = ib
		goto G
	}
	id = ia
	ie = ic
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(id)))
	oO = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if eB != oO {
		goto ao
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	eC = oP
	eD = ez
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if eE == ig {
		goto cD
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[50]))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+uint32(_consts[50]))))
	if oQ != oR {
		goto ao
	}
cE:
	ih = 1
	eC = eC + ih
	eD = eD + ih
	goto cC
E:
	oG = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if 0 <= oG {
		goto r
	}
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = gw
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = hZ
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = gw
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 10817
	ex = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ex == hZ {
		goto r
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if h0 <= 0 {
		goto r
	}
	cl = h0
	ey = ex + 8
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if h1 != 0 {
		goto cG
	}
	if cl < 2 {
		goto H
	}
cH:
	cl = cl - 1
	ey = ey + 16
	goto cF
cu:
	hX = 8
	oB = *(*int32)(unsafe.Add(a, uint32(hU+hX)))
	oC = *(*int32)(unsafe.Add(a, uint32(hW+hX)))
	m.StepsLeft = b - 1
	oD = Fn16989(m, 0, oB, oC, -1)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	if oD != 0 {
		aL = aK
		goto h
	}
	hY = hT + 1
	oF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if hY < oF {
		ck = ck + 16
		hT = hY
		goto ct
	}
	goto E
r:
	aL = 1
	goto h
cI:
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+20)))
	if oJ != 0 {
		aL = 0
		goto h
	}
	goto r
H:
	goto cI
cG:
	m.StepsLeft = b - 1
	oH = Fn16396(m, ae, h1)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if oH != 0 {
		goto H
	}
	if 1 < cl {
		goto cH
	}
	goto H
ap:
	if ik != 0 {
		goto b
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+36)))
	if oU&1 != 0 {
		goto b
	}
	oV = *(*int32)(unsafe.Add(a, uint32(Y)+372))
	if oV == 0 {
		goto aq
	}
	il = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if il == 0 {
		goto cJ
	}
	oW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eG = oW + 12
	im = -1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = im + 1
	oX = *(*int32)(unsafe.Add(a, uint32(eG)))
	if il != oX {
		eG = eG + 16
		im = in
		goto cK
	}
	io = in
cL:
	ip = *(*int32)(unsafe.Add(a, uint32(l0)))
	oY = *(*int32)(unsafe.Add(a, uint32(ip)+372))
	if oY == 0 {
		goto ar
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+201)))
	if oZ != 0 {
		goto ar
	}
	eH = 0
	m.StepsLeft = b - 1
	o0 = Fn16809(m, l0, 21, eH, eH, eH)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if o0 != 0 {
		goto b
	}
ar:
	o2 = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	if o2 <= 0 {
		goto aq
	}
	iq = 0
	ir = iq
	eI = iq
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(l)))
	o4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4+eI)))
	m.StepsLeft = b - 1
	o6 = Fn17020(m, l0, o3, o5, io)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if o6 != 0 {
		goto b
	}
	is = ir + 1
	o8 = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	if is < o8 {
		ir = is
		eI = eI + 12
		goto cM
	}
aq:
	it = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if it == 0 {
		goto cN
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eJ = o9 + 12
	iu = -1
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = iu + 1
	pa = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if it != pa {
		eJ = eJ + 16
		iu = iv
		goto cO
	}
	bw = iv
cP:
	m.StepsLeft = b - 1
	g = Fn16805(m, l0)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16815(m, l0, bw)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I + 2
	m.StepsLeft = b - 1
	pd = Fn16936(m, l0, U, d)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if iw == 0 {
		goto cQ
	}
	iy = iw - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(iy)
	pg = *(*int32)(unsafe.Add(a, uint32(l0+iy&255<<2)+132))
	ar = pg
cR:
	K = I + 1
	m.StepsLeft = b - 1
	ph = Fn16675(m, g, 76, 0, ar)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if iz == 0 {
		goto cS
	}
	iB = iz - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(iB)
	pk = *(*int32)(unsafe.Add(a, uint32(l0+iB&255<<2)+132))
	aa = pk
cT:
	m.StepsLeft = b - 1
	Fn16807(m, l0, K, U, d, 114)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	iC = 0
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if pm&4 != 0 {
		co = iC
		goto as
	}
	pn = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if pn < 0 {
		goto cU
	}
cV:
	if hQ != 0 {
		goto at
	}
	if 4294967293 < uint32(cd-3) {
		co = iC
		goto as
	}
at:
	m.StepsLeft = b - 1
	pp = Fn16675(m, g, 35, K, 0)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pr = Fn16813(m, g, 9)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(g)+108))
	pu = *(*int32)(unsafe.Add(a, uint32(g)))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(pu)+83)))
	if pv != 0 {
		goto cW
	}
	pw = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iD = pw + pp*20
cX:
	*(*int32)(unsafe.Add(a, uint32(iD)+8)) = pt
	co = pr
as:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if px&128 == 0 {
		goto cY
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qa = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn16893(m, l0, U, p9, 1, qa)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	iH = 0
	qc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	qd = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn16893(m, l0, bw, qc, iH, qd)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	eL = iH
cZ:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iI != 0 {
		goto c0
	}
c1:
	if eL != 0 {
		goto c2
	}
c3:
	if aa == 0 {
		goto au
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(eQ) {
		goto au
	}
	qV = eQ + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(qV)
	*(*int32)(unsafe.Add(a, uint32(l0+eQ<<2)+132)) = aa
au:
	if ar == 0 {
		goto av
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(eR) {
		goto av
	}
	qW = eR + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(qW)
	*(*int32)(unsafe.Add(a, uint32(l0+eR<<2)+132)) = ar
av:
	if co == 0 {
		cr = l0
		cs = l1
		ct = o
		cu = l3
		eS = l4
		cv = l5
		eT = U
		eU = d
		eV = d4
		cw = ao
		cx = s
		cy = J
		cz = n
		eW = n
		eX = n
		cA = Q
		eY = aj
		eZ = n
		e0 = bp
		e1 = 1
		goto A
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if qX&2 != 0 {
		goto c4
	}
c5:
	iX = 0
	m.StepsLeft = b - 1
	qZ = Fn16675(m, g, 71, iX, iX)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	q2 = *(*int32)(unsafe.Add(a, uint32(g)))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(q2)+83)))
	if q3 != 0 {
		goto c6
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iY = q4 + co*20
c7:
	*(*int32)(unsafe.Add(a, uint32(iY)+8)) = q1
	m.StepsLeft = b - 1
	q5 = Fn16675(m, g, 123, K, 0)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	goto b
aw:
	ik = ij
	goto ap
F:
	ij = 0
	goto aw
c8:
	if oT != 0 {
		ij = 1
		goto aw
	}
	goto F
cw:
	eB = 0
	goto cy
cz:
	oM = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	oN = base.I32_rem_u_s(eB, oM)
	h8 = h7 + oN<<3
	h9 = h8
	ia = h8 + 4
	goto cA
G:
	oS = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	if oS != 0 {
		goto c9
	}
	oT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	goto c8
da:
	eF = ib
	goto G
ao:
	ii = ie - 1
	if ii != 0 {
		id = cn
		ie = ii
		goto cB
	}
	goto da
cD:
	if eE != 0 {
		goto cE
	}
	eF = cn
	goto G
c9:
	ik = 1
	goto ap
cJ:
	io = -32768
	goto cL
cN:
	bw = -32768
	goto cP
cQ:
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ix = pf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ix
	ar = ix
	goto cR
cS:
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	iA = pj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iA
	aa = iA
	goto cT
cU:
	po = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if po != 0 {
		goto at
	}
	goto cV
cW:
	iD = 13710664
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn16807(m, l0, I, bw, l, 113)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pz = Fn16675(m, g, 35, I, 0)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	pB = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if 0 <= pB {
		goto db
	}
	pN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pN != 0 {
		goto ax
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if pO&8 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	pP = Fn16675(m, g, 128, K, aa)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	eK = pP
ay:
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if pT&4 != 0 {
		goto dc
	}
	iF = 169
dd:
	m.StepsLeft = b - 1
	pW = Fn16676(m, g, 130, K, I, aa)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pY = Fn16676(m, g, 129, K, ar, aa)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if p0&4 == 0 {
		goto de
	}
df:
	iG = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 0 < iG {
		goto dg
	}
dh:
	m.StepsLeft = b - 1
	p3 = Fn16675(m, g, 39, I, eK)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p5 = Fn16675(m, g, 123, I, 0)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p7 = Fn16675(m, g, 123, K, 0)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	eL = pz
	goto cZ
db:
	m.StepsLeft = b - 1
	pC = Fn16675(m, g, 136, I, aa)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if pE&4 == 0 {
		goto di
	}
dj:
	m.StepsLeft = b - 1
	Fn16940(m, l0, pd, aa)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	eK = pC
	goto ay
di:
	m.StepsLeft = b - 1
	pF = Fn16676(m, g, 30, K, 0, aa)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17118(m, l0, cd, d)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	pI = *(*int32)(unsafe.Add(a, uint32(g)+108))
	pJ = *(*int32)(unsafe.Add(a, uint32(g)))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ)+83)))
	if pK != 0 {
		goto dk
	}
	pL = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iE = pL + pF*20
dl:
	*(*int32)(unsafe.Add(a, uint32(iE)+8)) = pI
	goto dj
dk:
	iE = 13710664
	goto dl
ax:
	m.StepsLeft = b - 1
	pR = Fn16675(m, g, 136, I, aa)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	eK = pR
	goto ay
dc:
	m.StepsLeft = b - 1
	pU = Fn16814(m, g, 139, K)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	iF = 152
	goto dd
de:
	m.StepsLeft = b - 1
	Fn16413(m, g, d, -5)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto df
dg:
	p2 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*uint16)(unsafe.Add(a, uint32(p2+iG*20-18))) = uint16(iF)
	goto dh
c0:
	aM = iI
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iK == iJ {
		aN = iJ
		goto az
	}
	cp = iK
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qf = Fn17120(m, aM, cp)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	if qf != 0 {
		aN = cp
		goto az
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	if iL != 0 {
		cp = iL
		goto dn
	}
	aN = 0
az:
	qh = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	m.StepsLeft = b - 1
	qi = Fn16676(m, g, 113, I, qh, bw)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16915(m, l0, aN)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ql = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	m.StepsLeft = b - 1
	qm = Fn16676(m, g, 114, K, ql, U)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16915(m, l0, aM)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 0 < iM {
		goto do
	}
dp:
	m.StepsLeft = b - 1
	iN = Fn16675(m, g, 35, I, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if qs&4 != 0 {
		goto dq
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if qw&128 == 0 {
		goto dr
	}
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+55)))
	if qx&3 == 2 {
		goto ds
	}
	iR = 8
dt:
	eP = iR
aA:
	m.StepsLeft = b - 1
	qC = Fn16676(m, g, 135, I, ar, 1)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	iS = eP
du:
	m.StepsLeft = b - 1
	qE = Fn16675(m, g, 140, K, ar)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 0 < iT {
		goto dv
	}
dw:
	m.StepsLeft = b - 1
	qH = Fn16675(m, g, 39, I, iN+1)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(g)+108))
	qK = *(*int32)(unsafe.Add(a, uint32(g)))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+83)))
	if qL != 0 {
		goto dx
	}
	qM = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iU = qM + iN*20
dy:
	*(*int32)(unsafe.Add(a, uint32(iU)+8)) = qJ
	m.StepsLeft = b - 1
	qN = Fn16675(m, g, 123, I, 0)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qP = Fn16675(m, g, 123, K, 0)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if iV != 0 {
		aM = iV
		goto dm
	}
	goto c1
do:
	qp = *(*int32)(unsafe.Add(a, uint32(g)+104))
	qq = 1
	*(*uint16)(unsafe.Add(a, uint32(qp+iM*20-18))) = uint16(qq)
	goto dp
aB:
	m.StepsLeft = b - 1
	qy = Fn16814(m, g, 139, K)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qA = Fn16675(m, g, 130, K, I)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	iS = 152
	goto du
I:
	if eO == eM {
		goto aB
	}
	eP = 8
	goto aA
dq:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+52)))
	if eM == 0 {
		goto dz
	}
	qt = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	bx = 0
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(qt+bx<<2)))
	if iO == 0 {
		eO = bx
		goto I
	}
	cq = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[55]))))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(cq+iO))))
	if eN == iP {
		goto dC
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[50]))))
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[50]))))
	if qu != qv {
		eO = bx
		goto I
	}
dD:
	cq = cq + 1
	goto dB
dz:
	eO = 0
	goto I
dC:
	if eN != 0 {
		goto dD
	}
	iQ = bx + 1
	if iQ != eM {
		bx = iQ
		goto dA
	}
	goto aB
dr:
	eP = 8
	goto aA
ds:
	iR = 9
	goto dt
dv:
	qG = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*uint16)(unsafe.Add(a, uint32(qG+iT*20-18))) = uint16(iS)
	goto dw
dx:
	iU = 13710664
	goto dy
c2:
	qR = *(*int32)(unsafe.Add(a, uint32(g)+108))
	qS = *(*int32)(unsafe.Add(a, uint32(g)))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(qS)+83)))
	if qT != 0 {
		goto dE
	}
	qU = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iW = qU + eL*20
dF:
	*(*int32)(unsafe.Add(a, uint32(iW)+8)) = qR
	goto c3
dE:
	iW = 13710664
	goto dF
c4:
	m.StepsLeft = b - 1
	Fn16921(m, l0)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	goto c5
c6:
	iY = 13710664
	goto c7
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i5 + 1
	aP = i2 + 2
	goto bJ
bj:
	base.MemoryFill(m, as, int32(0), i9)
	goto bk
dG:
	rz = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = rz
	m.StepsLeft = b - 1
	Fn16295(m, c, 8937372, e - -64)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = as
	F = y
	goto c
aC:
	jE = at + 1
	if jE < fi {
		at = jE
		jb = fj
		jc = fh
		jd = fi
		goto bl
	}
	cR = fj
	cS = fh
	R = as
	goto w
dH:
	if au < 0 {
		goto dI
	}
	jA = as + au<<2
	ru = *(*int32)(unsafe.Add(a, uint32(jA)))
	if ru == 0 {
		goto dJ
	}
dK:
	rv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jB = rv + au*12
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+10)))
	if rw&96 != 0 {
		goto dG
	}
	if at == au {
		goto dL
	}
	jC = 0
dM:
	rx = *(*int32)(unsafe.Add(a, uint32(r)))
	ry = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	if au == ry {
		goto dN
	}
	jD = jb
dO:
	fh = jC
	fi = rx
	fj = jD
	goto aC
J:
	goto dH
ad:
	jp = 1
	jq = base.I32_extend16_s(rc)
	if jq <= jp {
		goto dP
	}
	jr = jq
dQ:
	cN = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = jk + cN*12
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(js)+7)))
	if rh != jj {
		goto aD
	}
	ri = *(*int32)(unsafe.Add(a, uint32(js)))
	fb = af
	fc = ri
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if fd == jt {
		goto dT
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[50]))))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+uint32(_consts[50]))))
	if rj != rk {
		goto aD
	}
dU:
	ju = 1
	fb = fb + ju
	fc = fc + ju
	goto dS
bo:
	if fa != 0 {
		goto bp
	}
	au = jl
	goto J
dP:
	jr = jp
	goto dQ
dV:
	au = -1
	goto J
aD:
	jv = cN + 1
	if jv != jr {
		cN = jv
		goto dR
	}
	goto dV
dT:
	if fd != 0 {
		goto dU
	}
	au = cN
	goto J
dI:
	cO = 0
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cO+af))))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[51]))))
	if fe == jw {
		goto dX
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[50]))))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+uint32(_consts[50]))))
	if rl == rm {
		goto aE
	}
	cP = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cP+af))))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[52]))))
	if ff == jx {
		goto dZ
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[50]))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+uint32(_consts[50]))))
	if rn == ro {
		goto aF
	}
	cQ = 0
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+af))))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[53]))))
	if fg == jy {
		goto d1
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[50]))))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+uint32(_consts[50]))))
	if rp != rq {
		goto aG
	}
d2:
	cQ = cQ + 1
	goto d0
aE:
	cO = cO + 1
	goto dW
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = i6
	m.StepsLeft = b - 1
	Fn16295(m, c, 8510454, e+80)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	rt = rs | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(rt)
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = as
	F = y
	goto c
K:
	jz = 0
	if e4 == jz {
		fh = jz
		fi = jd
		fj = at
		goto aC
	}
	goto aG
dX:
	if fe == 0 {
		goto K
	}
	goto aE
aF:
	cP = cP + 1
	goto dY
dZ:
	if ff == 0 {
		goto K
	}
	goto aF
d1:
	if fg != 0 {
		goto d2
	}
	goto K
dJ:
	*(*int32)(unsafe.Add(a, uint32(jA))) = at + 1
	goto dK
dL:
	jC = jc
	goto dM
dN:
	jD = at
	goto dO
y:
	aS = 0
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	if sO&1 == aS {
		aT = aS
		goto s
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if sP != 0 {
		aT = aS
		goto s
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if sQ != 0 {
		aT = aS
		goto s
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if sR&8 != 0 {
		aT = aS
		goto s
	}
	sS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fv = sS + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fv
	m.StepsLeft = b - 1
	sT = Fn16675(m, u, 72, 0, fv)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	aT = fv
s:
	if cD != 2 {
		goto d3
	}
	aU = aS
d4:
	if x != 0 {
		goto d5
	}
	h = c
	dF = G
	an = t
	bh = r
	bi = e2
	bV = x
	j = k
	dG = bD
	bj = aU
	f = u
	N = e
	dH = bE
	bk = bF
	ad = c9
	bl = v
	O = bG
	aF = bH
	bW = R
	ln = ab
	bm = aT
	aG = y
	dI = cB
	bX = i1
	bn = bI
	gd = cD
	lo = e4
d6:
	if bn == 0 {
		goto d7
	}
	if an == 0 {
		goto d8
	}
	tW = *(*int32)(unsafe.Add(a, uint32(N)+160))
	m.StepsLeft = b - 1
	lq = Fn16814(m, f, 12, tW)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if 0 <= ad {
		goto d9
	}
ea:
	dJ = lq
	dK = lq
aH:
	lr = 0
	ls = *(*int32)(unsafe.Add(a, uint32(N)+152))
	lt = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if lt <= lr {
		goto eb
	}
	lu = ls & 1
	lv = 0
	ge = bW
	q = dH
	dL = lv
	aH = lv
	gf = lr
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t0 = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	if t0 == dL {
		goto ed
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dM = t3 + gf
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(dM+10))))
	if gg&98 != 0 {
		goto ee
	}
	if bh == 0 {
		goto ef
	}
	gh = aH
eg:
	lw = *(*int32)(unsafe.Add(a, uint32(ge)))
	if lw == 0 {
		goto eh
	}
	bo = gh
	dN = lw - 1
ei:
	if bn == 0 {
		goto ej
	}
	if an != 0 {
		goto ek
	}
	lx = *(*int32)(unsafe.Add(a, uint32(aG+8+dN<<4)))
	m.StepsLeft = b - 1
	ly = Fn16939(m, h, lx, q)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	if ly == q {
		W = q
		X = bo
		goto d
	}
	uk = *(*int32)(unsafe.Add(a, uint32(lx)+4))
	if uk&4194304 != 0 {
		goto el
	}
	lz = 82
em:
	m.StepsLeft = b - 1
	ul = Fn16675(m, f, lz, ly, q)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	W = q
	X = bo
d:
	lA = 1
	lB = dL + lA
	lC = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if lB < lC {
		ge = ge + 4
		q = W + lA
		dL = lB
		aH = X
		gf = gf + 12
		goto ec
	}
	lD = lu
	lE = lC
en:
	un = *(*int32)(unsafe.Add(a, uint32(h)+64))
	bZ = un - 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bZ
	if lD == 0 {
		goto i
	}
	lF = 1
	b0 = lE + lF
	if b0 == lF {
		goto eo
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if b0 <= lJ {
		goto ep
	}
	lL = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = lL + b0
	P = lL + 1
L:
	if ad < 0 {
		goto eq
	}
	if bn == 0 {
		goto er
	}
	uu = *(*int32)(unsafe.Add(a, uint32(aG+ad<<4)+8))
	m.StepsLeft = b - 1
	Fn16808(m, h, uu, P)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
es:
	m.StepsLeft = b - 1
	uw = Fn16814(m, f, 52, P)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uy = Fn16675(m, f, 72, -1, P)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	uA = *(*int32)(unsafe.Add(a, uint32(f)+108))
	uB = *(*int32)(unsafe.Add(a, uint32(f)))
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(uB)+83)))
	if uC != 0 {
		goto et
	}
	uD = *(*int32)(unsafe.Add(a, uint32(f)+104))
	lM = uD + uw*20
eu:
	*(*int32)(unsafe.Add(a, uint32(lM)+8)) = uA
	m.StepsLeft = b - 1
	uE = Fn16814(m, f, 13, P)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if lN != 0 {
		goto ev
	}
	gi = h
ew:
	uG = int32(*(*uint16)(unsafe.Add(a, uint32(gi)+27)))
	uH = uG | 2
	*(*uint16)(unsafe.Add(a, uint32(gi)+27)) = uint16(uH)
ex:
	gj = 1
	gk = P + gj
	uI = int32(*(*int16)(unsafe.Add(a, uint32(j)+36)))
	m.StepsLeft = b - 1
	uJ = Fn16676(m, f, 81, O+gj, gk, uI-gj)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if uL&96 != 0 {
		goto ey
	}
ez:
	if gd != 2 {
		goto eA
	}
eB:
	uO = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	m.StepsLeft = b - 1
	Fn16930(m, h, dI, 128, 0, 1, j, P+(uO^-1), bi, bZ)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	gl = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if gl == 0 {
		goto eC
	}
	uR = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if gl < uR {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = gl + 1
i:
	if gd == 2 {
		goto aI
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if uS == 1 {
		goto eD
	}
eE:
	if 0 <= ad {
		goto eF
	}
	lS = 0
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if base.B2i32(lo == lS)&base.B2i32(vk != 1) == lS {
		goto eG
	}
	vn = *(*int32)(unsafe.Add(a, uint32(N)+188))
	m.StepsLeft = b - 1
	vo = Fn16676(m, f, 128, vn, O, bX)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	dO = 1
M:
	m.StepsLeft = b - 1
	Fn16940(m, h, bX, O)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if vr&96 != 0 {
		goto eH
	}
eI:
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if vt == 1 {
		goto eJ
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(N)+116)) = gs
	lZ = *(*int32)(unsafe.Add(a, uint32(N)+188))
	l6 = *(*int32)(unsafe.Add(a, uint32(N)+184))
	m.StepsLeft = b - 1
	Fn16931(m, h, j, bj, lZ, l6, bk, gs, int32(uint32(ad^-1)>>31), bi&255, bZ, N+116, gs, bV)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+33)))
	if vD&64 != 0 {
		goto eK
	}
eL:
	vF = *(*int32)(unsafe.Add(a, uint32(N)+116))
	if vF != 0 {
		goto eM
	}
	l7 = 0
eN:
	m.StepsLeft = b - 1
	Fn16934(m, h, j, lZ, l6, bk, bj, 0, dO, base.B2i32(l7 == 0))
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
aI:
	if bm != 0 {
		goto eO
	}
eP:
	if dI != 0 {
		goto eQ
	}
eR:
	m.StepsLeft = b - 1
	Fn16877(m, f, bZ)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	if bn == 0 {
		goto eS
	}
	if an == 0 {
		aI = h
		b1 = dF
		b2 = an
		b3 = bh
		b4 = bV
		b5 = bj
		dQ = f
		b6 = N
		b7 = bl
		b8 = bW
		b9 = bm
		ca = aG
		goto m
	}
	m.StepsLeft = b - 1
	Fn16824(m, f, dK)
	a = m.M
	b = m.StepsLeft
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	vW = *(*int32)(unsafe.Add(a, uint32(f)+108))
	vX = *(*int32)(unsafe.Add(a, uint32(f)))
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(vX)+83)))
	if vY != 0 {
		goto eT
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ma = vZ + dJ*20
eU:
	*(*int32)(unsafe.Add(a, uint32(ma)+8)) = vW
	aI = h
	b1 = dF
	b2 = an
	b3 = bh
	b4 = bV
	b5 = bj
	dQ = f
	b6 = N
	b7 = bl
	b8 = bW
	b9 = bm
	ca = aG
	goto m
t:
	kw = c6 - c7
	if ab == kw {
		c9 = c8
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = kw
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i6
	m.StepsLeft = b - 1
	Fn16295(m, c, 8744828, e+16)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = R
	F = y
	goto c
eV:
	c6 = kl
	c7 = 0
	c8 = az
	goto t
eW:
	m.StepsLeft = b - 1
	Fn16639(m, v, G)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	mb = t
	mc = r
	md = x
	me = 0
	mf = e
	gu = v
	mg = R
	mh = y
	goto a3
bd:
	cT = *(*int32)(unsafe.Add(a, uint32(t)+24))
	rB = *(*int32)(unsafe.Add(a, uint32(cT)))
	if rB != 1 {
		goto N
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+21)))
	if rC&64 == 0 {
		goto N
	}
	rD = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if rD != 0 {
		goto N
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cT)+52))
	rE = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = rE
	bz = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	rF = *(*int32)(unsafe.Add(a, uint32(fk)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cT + 8
	m.StepsLeft = b - 1
	Fn16872(m, c, 0, 8799295, e+48)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	if cS&255 == 0 {
		am = bz
		av = by
		aw = aO
		ax = aP
		ag = cU
		goto O
	}
	rI = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if cU != rI {
		am = bz
		av = by
		aw = aO
		ax = aP
		ag = cU
		goto O
	}
	jF = 1
	jG = bz - jF
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	am = bz
	av = bz
	aw = jG - base.B2i32(rJ == jF)
	ax = jG
	ag = cU
O:
	if cB != 0 {
		goto aJ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jL == 0 {
		goto eX
	}
	cW = jL
eY:
	jM = *(*int32)(unsafe.Add(a, uint32(cW)+108))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	if r5 != 1 {
		cY = 0
		goto P
	}
	jN = 0
	jO = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if jO == jN {
		cY = jN
		goto P
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = jO
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if r6 == r7 {
		cY = cX
		goto P
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cX)+24))
	if jP != 0 {
		cX = jP
		goto eZ
	}
	cY = 0
P:
	if 2 <= jM {
		goto e0
	}
e1:
	cZ = 0
Q:
	if cZ != 0 {
		goto aJ
	}
	j8 = am
	j9 = av
	ka = aw
	kb = ax
	kc = ag
	kd = 0
	goto bg
N:
	rK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jH = 1
	cV = rK + jH
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cV
	fl = 0
	jI = *(*int32)(unsafe.Add(a, uint32(u)+108))
	m.StepsLeft = b - 1
	rL = Fn16676(m, u, 11, cV, fl, jI+jH)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	mj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+164)) = mj
	*(*int64)(unsafe.Add(a, uint32(e)+172)) = mj
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = cV
	rN = 11
	*(*uint8)(unsafe.Add(a, uint32(e)+156)) = uint8(rN)
	if cS&255 != 0 {
		goto e2
	}
	jJ = 0
e3:
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = jJ
	rO = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = rO
	m.StepsLeft = b - 1
	rP = Fn16757(m, c, t, e+156)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if rP != 0 {
		H = G
		z = t
		A = r
		B = x
		C = fl
		D = e
		w = v
		E = R
		F = y
		goto c
	}
	rR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if rR != 0 {
		H = G
		z = t
		A = r
		B = x
		C = fl
		D = e
		w = v
		E = R
		F = y
		goto c
	}
	rS = *(*int32)(unsafe.Add(a, uint32(e)+168))
	m.StepsLeft = b - 1
	Fn16822(m, u, cV)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	rU = *(*int32)(unsafe.Add(a, uint32(u)+108))
	rV = *(*int32)(unsafe.Add(a, uint32(u)))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(rV)+83)))
	if rW != 0 {
		goto e4
	}
	rX = *(*int32)(unsafe.Add(a, uint32(u)+104))
	jK = rX + jI*20
e5:
	*(*int32)(unsafe.Add(a, uint32(jK)+8)) = rU
	rY = *(*int32)(unsafe.Add(a, uint32(t)+20))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	am = rS
	av = by
	aw = aO
	ax = aP
	ag = rZ
	goto O
e2:
	jJ = by
	goto e3
e4:
	jK = 13710664
	goto e5
aJ:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay + 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if fo == 0 {
		goto e6
	}
	jW = fo - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(jW)
	jX = c + 132
	jY = jW & 255
	jZ = *(*int32)(unsafe.Add(a, uint32(jX+jY<<2)))
	if jY != 0 {
		goto e7
	}
	sg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j0 = sg
	j1 = jZ
e8:
	j2 = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j2
	bB = j2
	bC = j1
e9:
	m.StepsLeft = b - 1
	si = Fn16675(m, u, 119, ay, ag)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	sk = *(*int32)(unsafe.Add(a, uint32(e)+160))
	m.StepsLeft = b - 1
	j5 = Fn16814(m, u, 12, sk)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sm = Fn16676(m, u, 98, am, ag, bC)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	so = Fn16675(m, u, 128, ay, bB)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sq = Fn16676(m, u, 129, ay, bC, bB)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16824(m, u, j5)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	st = *(*int32)(unsafe.Add(a, uint32(u)+108))
	su = *(*int32)(unsafe.Add(a, uint32(u)))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(su)+83)))
	if sv != 0 {
		goto fa
	}
	sw = *(*int32)(unsafe.Add(a, uint32(u)+104))
	j6 = sw + j5*20
fb:
	*(*int32)(unsafe.Add(a, uint32(j6)+8)) = st
	if bC == 0 {
		goto aK
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(fp) {
		goto aK
	}
	sx = fp + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(sx)
	*(*int32)(unsafe.Add(a, uint32(c+fp<<2)+132)) = bC
aK:
	if bB == 0 {
		bD = am
		bE = av
		bF = aw
		bG = ax
		bH = ay
		ab = ag
		bI = cC
		goto x
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(fq) {
		bD = am
		bE = av
		bF = aw
		bG = ax
		bH = ay
		ab = ag
		bI = cC
		goto x
	}
	sy = fq + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(sy)
	*(*int32)(unsafe.Add(a, uint32(c+fq<<2)+132)) = bB
	bD = am
	bE = av
	bF = aw
	bG = ax
	bH = ay
	ab = ag
	bI = cC
	goto x
eX:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if r0 == 0 {
		goto fc
	}
fd:
	m.StepsLeft = b - 1
	r3 = Fn16397(m, c)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	cW = r3
	goto eY
fc:
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	r2 = r1 | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(r2)
	goto fd
e0:
	r8 = *(*int32)(unsafe.Add(a, uint32(cW)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r8)+83)))
	fm = 1
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r9 == 0 {
		goto ff
	}
	bA = 13710664
fg:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if jQ != 177 {
		goto fh
	}
	sd = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if sd != cY {
		goto j
	}
	cZ = 1
	goto Q
ff:
	sa = *(*int32)(unsafe.Add(a, uint32(cW)+104))
	bA = sa + fm*20
	goto fg
j:
	jU = fm + 1
	if jU != jM {
		fm = jU
		goto fe
	}
	goto e1
fi:
	jS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jS == 0 {
		goto j
	}
	fn = jS
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	se = *(*int32)(unsafe.Add(a, uint32(fn)+44))
	if se != jR {
		goto fk
	}
	cZ = 1
	goto Q
fh:
	if jQ != 113 {
		goto j
	}
	sb = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if sb != e3 {
		goto j
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	sc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if jR != sc {
		goto fi
	}
	cZ = 1
	goto Q
fk:
	jT = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	if jT != 0 {
		fn = jT
		goto fj
	}
	goto j
e7:
	j3 = 2
	j4 = fo - j3
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(j4)
	sh = *(*int32)(unsafe.Add(a, uint32(jX+j4&255<<(uint(j3)%32))))
	bB = sh
	bC = jZ
	goto e9
e6:
	sf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jV = sf + 1
	j0 = jV
	j1 = jV
	goto e8
fa:
	j6 = 13710664
	goto fb
be:
	sz = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	sA = Fn16818(m, e+116, y)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if sA != 0 {
		goto eW
	}
	j7 = sz
	goto bf
bh:
	sC = *(*int32)(unsafe.Add(a, uint32(k)+28))
	kf = sC & 98
	c0 = 0
	az = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	if base.B2i32(kf == c0)|(base.B2i32(az < c0)|base.B2i32(az == c0)) == c0 {
		goto fl
	}
	kl = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if kf == 0 {
		goto eV
	}
	c1 = az
	c2 = kl
fm:
	aQ = base.I32_extend16_s(c2)
	if aQ <= 0 {
		goto fn
	}
	km = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c3 = 0
	if 4 <= uint32(c2&65535) {
		goto fo
	}
	kp = c3
	kq = c3
fp:
	kr = kp
	fu = kq*12 + km + 10
	ks = aQ & 3
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	kt = kr + base.B2i32(sK&98 != 0)
	ku = ks - 1
	if ku != 0 {
		kr = kt
		fu = fu + 12
		ks = ku
		goto fq
	}
	c6 = aQ
	c7 = kt
	c8 = c1
	goto t
fl:
	sD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kg = az + 1
	fr = sD + az*12 - 2
	kh = az
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	ki = kh - base.B2i32(sE&98 != 0)
	kj = 1
	kk = kg - kj
	if uint32(kj) < uint32(kk) {
		kg = kk
		fr = fr - 12
		kh = ki
		goto fr
	}
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	c1 = ki
	c2 = sF
	goto fm
fn:
	c6 = aQ
	c7 = 0
	c8 = c1
	goto t
fo:
	kn = c3
	aR = km + 46
	ko = c3
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(aR-36))))
	c4 = 98
	c5 = 0
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(aR-24))))
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(aR-12))))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	fs = kn + base.B2i32(sG&c4 != c5) + base.B2i32(sH&c4 != c5) + base.B2i32(sI&c4 != c5) + base.B2i32(sJ&c4 != c5)
	ft = ko + 4
	if aQ&32764 != ft {
		kn = fs
		aR = aR + 48
		ko = ft
		goto fs
	}
	if c2&3 == 0 {
		c6 = aQ
		c7 = fs
		c8 = c1
		goto t
	}
	kp = fs
	kq = ft
	goto fp
d3:
	kx = 0
	m.StepsLeft = b - 1
	aA = Fn16917(m, c, k, 114, kx, -1, kx, e+188, e+184)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bJ = Fn16258(m, v, base.I64_extend_i32_u(aA<<2+8))
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	if bJ == 0 {
		goto ft
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aA <= 0 {
		goto fu
	}
	ky = k + 8
	kz = 0
	if aA != 1 {
		goto fv
	}
	kJ = ky
	kK = fw
	kL = kz
fw:
	kM = kK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kM
	*(*int32)(unsafe.Add(a, uint32(bJ+kL<<2))) = kM
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s2 = *(*int32)(unsafe.Add(a, uint32(kJ)))
	s3 = int32(*(*uint16)(unsafe.Add(a, uint32(s2)+52)))
	kN = s1 + s3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kN
	fy = kN
	fz = aA
aL:
	kO = fy + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kO
	*(*int32)(unsafe.Add(a, uint32(bJ+fz<<2))) = kO
	aU = bJ
	goto d4
ft:
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = R
	F = y
	goto c
fu:
	fy = fw
	fz = 0
	goto aL
fv:
	kA = ky
	da = bJ
	kB = fw
	kC = kz
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = 1
	kE = kB + kD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kE
	*(*int32)(unsafe.Add(a, uint32(da))) = kE
	sX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kF = *(*int32)(unsafe.Add(a, uint32(kA)))
	sY = int32(*(*uint16)(unsafe.Add(a, uint32(kF)+52)))
	kG = sX + sY + kD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kG
	*(*int32)(unsafe.Add(a, uint32(da+4))) = kG
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kH = *(*int32)(unsafe.Add(a, uint32(kF)+20))
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(kH)+52)))
	db = sZ + s0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = db
	kI = kH + 20
	fx = kC + 2
	if aA&2147483646 != fx {
		kA = kI
		da = da + 8
		kB = db
		kC = fx
		goto fx
	}
	if aA&1 == 0 {
		fy = db
		fz = aA
		goto aL
	}
	kJ = kI
	kK = db
	kL = fx
	goto fw
d5:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	switch s4 - 1 {
	case 0:
		goto fy
	case 1:
		goto fz
	default:
	}
	fA = *(*int32)(unsafe.Add(a, uint32(x)))
	dc = 0
	s8 = m.G0
	dd = s8 - 16
	m.G0 = dd
	if fA == dc {
		df = dc
		goto R
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fA)))
	if kP <= 0 {
		df = dc
		goto R
	}
	kQ = kP
	de = fA + 16
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(de+1))))
	if s9&32 == 0 {
		goto fB
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if kS == 3 {
		goto fC
	}
	kT = 8784727
fD:
	if kS != 0 {
		goto fE
	}
	kU = 8784315
fF:
	*(*int32)(unsafe.Add(a, uint32(dd))) = kU
	m.StepsLeft = b - 1
	Fn16295(m, c, 8510856, dd)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	df = 1
R:
	m.G0 = dd + 16
	if df != 0 {
		H = G
		z = t
		A = r
		B = x
		C = aU
		D = e
		w = v
		E = R
		F = y
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = kV
	tb = *(*int32)(unsafe.Add(a, uint32(e)+184))
	ah = c
	ac = G
	aV = t
	aW = r
	aX = e2
	aB = x
	V = x
	aY = k
	aZ = bD
	a0 = aU
	a1 = u
	a2 = e
	aC = bE
	a3 = bF
	a4 = c9
	a5 = v
	a6 = bG
	a7 = bH
	a8 = R
	a9 = ab
	ba = aT
	bb = y
	bc = cB
	bd = i1
	be = bI
	bf = cD
	bg = e4
	aD = kV
	aE = tb
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = ac
	tc = *(*int32)(unsafe.Add(a, uint32(V)))
	if tc != 0 {
		goto fH
	}
	fN = ah
	fO = ac
	fP = aV
	fQ = aW
	fR = aX
	fS = aB
	lj = V
	fT = aY
	fU = aZ
	fV = a0
	fW = a1
	fX = a2
	fY = aC
	fZ = a3
	f0 = a4
	f1 = a5
	f2 = a6
	f3 = a7
	f4 = a8
	f5 = a9
	f6 = ba
	f7 = bb
	f8 = bc
	f9 = bd
	ga = be
	gb = bf
	gc = bg
	lk = aD
	ll = aE
fI:
	lm = *(*int32)(unsafe.Add(a, uint32(lj)+16))
	if lm != 0 {
		ah = fN
		ac = fO
		aV = fP
		aW = fQ
		aX = fR
		aB = fS
		V = lm
		aY = fT
		aZ = fU
		a0 = fV
		a1 = fW
		a2 = fX
		aC = fY
		a3 = fZ
		a4 = f0
		a5 = f1
		a6 = f2
		a7 = f3
		a8 = f4
		a9 = f5
		ba = f6
		bb = f7
		bc = f8
		bd = f9
		be = ga
		bf = gb
		bg = gc
		aD = lk
		aE = ll
		goto fG
	}
	h = fN
	dF = fO
	an = fP
	bh = fQ
	bi = fR
	bV = fS
	j = fT
	dG = fU
	bj = fV
	f = fW
	N = fX
	dH = fY
	bk = fZ
	ad = f0
	bl = f1
	O = f2
	aF = f3
	bW = f4
	ln = f5
	bm = f6
	aG = f7
	dI = f8
	bX = f9
	bn = ga
	gd = gb
	lo = gc
	goto d6
fz:
	m.StepsLeft = b - 1
	Fn16295(m, c, 8414864, 0)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = aU
	D = e
	w = v
	E = R
	F = y
	goto c
fy:
	s5 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s5
	m.StepsLeft = b - 1
	Fn16295(m, c, 8939058, e)
	a = m.M
	b = m.StepsLeft
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = aU
	D = e
	w = v
	E = R
	F = y
	goto c
fB:
	kR = kQ - 1
	if kR != 0 {
		kQ = kR
		de = de + 16
		goto fA
	}
	df = dc
	goto R
fC:
	kT = 8784315
	goto fD
fE:
	kU = kT
	goto fF
fH:
	kW = 0
	td = m.G0
	i = td - 192
	m.G0 = i
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(i)+164)) = gx
	*(*int64)(unsafe.Add(a, uint32(i)+172)) = gx
	*(*int64)(unsafe.Add(a, uint32(i)+180)) = gx
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = kW
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = ah
	fB = i + 100
	Z = V
	dg = kW
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if kX != 0 {
		goto fK
	}
fL:
	dk = ah
	bM = ac
	bN = aV
	bO = aW
	dl = aX
	bP = aB
	dm = V
	dn = aY
	do = aZ
	bQ = a0
	dp = a1
	bR = a2
	dq = aC
	dr = a3
	ds = a4
	bS = a5
	dt = a6
	du = a7
	bT = a8
	dv = a9
	dw = ba
	bU = bb
	dx = bc
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = 0
	dD = aD
	dE = aE
S:
	m.G0 = i + 192
	if dC != 0 {
		H = bM
		z = bN
		A = bO
		B = bP
		C = bQ
		D = bR
		w = bS
		E = bT
		F = bU
		goto c
	}
	fN = dk
	fO = bM
	fP = bN
	fQ = bO
	fR = dl
	fS = bP
	lj = dm
	fT = dn
	fU = do
	fV = bQ
	fW = dp
	fX = bR
	fY = dq
	fZ = dr
	f0 = ds
	f1 = bS
	f2 = dt
	f3 = du
	f4 = bT
	f5 = dv
	f6 = dw
	f7 = bU
	f8 = dx
	f9 = dy
	ga = dz
	gb = dA
	gc = dB
	lk = dD
	ll = dE
	goto fI
fK:
	fC = 1
	kY = i + 156
	m.StepsLeft = b - 1
	te = Fn16818(m, kY, kX)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	if te != 0 {
		dk = ah
		bM = ac
		bN = aV
		bO = aW
		dl = aX
		bP = aB
		dm = V
		dn = aY
		do = aZ
		bQ = a0
		dp = a1
		bR = a2
		dq = aC
		dr = a3
		ds = a4
		bS = a5
		dt = a6
		du = a7
		bT = a8
		dv = a9
		dw = ba
		bU = bb
		dx = bc
		dy = bd
		dz = be
		dA = bf
		dB = bg
		dC = fC
		dD = aD
		dE = aE
		goto S
	}
	tg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.StepsLeft = b - 1
	th = Fn16819(m, kY, tg)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	if th != 0 {
		dk = ah
		bM = ac
		bN = aV
		bO = aW
		dl = aX
		bP = aB
		dm = V
		dn = aY
		do = aZ
		bQ = a0
		dp = a1
		bR = a2
		dq = aC
		dr = a3
		ds = a4
		bS = a5
		dt = a6
		du = a7
		bT = a8
		dv = a9
		dw = ba
		bU = bb
		dx = bc
		dy = bd
		dz = be
		dA = bf
		dB = bg
		dC = fC
		dD = aD
		dE = aE
		goto S
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+28)))
	if tj&128 != 0 {
		goto T
	}
	tk = *(*int32)(unsafe.Add(a, uint32(di)))
	if tk != 1 {
		goto T
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	if tl != 168 {
		goto T
	}
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(k0)+32)))
	if tm == 65535 {
		goto aM
	}
T:
	k1 = 0
	base.MemoryFill(m, i+48, k1, int32(104))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = dh
	tn = 168
	*(*uint8)(unsafe.Add(a, uint32(i)+100)) = uint8(tn)
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fB
	to = 114
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(to)
	k2 = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	if k2 == k1 {
		goto U
	}
	k3 = di + 8
	L = k2
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+54)))
	if tp == 0 {
		goto f
	}
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+50)))
	tq = *(*int32)(unsafe.Add(a, uint32(di)))
	if k4 != tq {
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if k5 != 0 {
		goto fN
	}
	ai = k4
fO:
	if ai == 0 {
		goto fP
	}
	bK = 0
	mk = 0
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tu = *(*int32)(unsafe.Add(a, uint32(L)+32))
	tv = *(*int32)(unsafe.Add(a, uint32(tu+bK<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = tv
	tw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(tw+bK<<1))))
	if k7 == 65534 {
		goto fR
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+132)) = uint16(k7)
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fB
	fE = i + 48
aN:
	ml = 0
	fF = k3
	k8 = 0
	dV = ml
	dW = ml
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = *(*int32)(unsafe.Add(a, uint32(fF)))
	m.StepsLeft = b - 1
	tA = Fn16989(m, 0, tz, fE, dh)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	if 1 < uint32(tA) {
		dj = k8
		dX = dW
		goto aO
	}
	k9 = 1
	if 63 < uint64(dV) {
		dj = k9
		dX = dW
		goto aO
	}
	dj = k9
	dX = int64(1)<<(uint(dV)%64) | dW
aO:
	mm = dV + 1
	if base.I64_extend_i32_u(ai) != mm {
		fF = fF + 16
		k8 = dj
		dV = mm
		dW = dX
		goto fS
	}
	if dj == 0 {
		goto f
	}
	mn = mk | dX
	la = bK + 1
	if la != ai {
		bK = la
		mk = mn
		goto fQ
	}
	mo = mn
fT:
	gy = -1
	if 64 <= uint32(ai) {
		goto fU
	}
	mp = gy<<(uint(base.I64_extend_i32_u(ai))%64) ^ gy
fV:
	if mo != mp {
		goto f
	}
	if 65 <= uint32(ai) {
		goto fW
	}
fX:
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = L
	bL = aB
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if tK == 0 {
		goto aP
	}
	tL = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	if tL == L {
		goto aP
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if lf != 0 {
		bL = lf
		goto fY
	}
fZ:
	tM = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+21)) = uint8(tM)
U:
	tN = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if tN != 0 {
		goto aM
	}
	if dg != 0 {
		goto aQ
	}
	tO = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if tO != 0 {
		goto aQ
	}
	tP = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(tP)
f0:
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 32
	m.StepsLeft = b - 1
	Fn16295(m, ah, 8434961, i)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	dk = ah
	bM = ac
	bN = aV
	bO = aW
	dl = aX
	bP = aB
	dm = V
	dn = aY
	do = aZ
	bQ = a0
	dp = a1
	bR = a2
	dq = aC
	dr = a3
	ds = a4
	bS = a5
	dt = a6
	du = a7
	bT = a8
	dv = a9
	dw = ba
	bU = bb
	dx = bc
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = fC
	dD = aD
	dE = aE
	goto S
aM:
	li = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if li != 0 {
		Z = li
		dg = dg + 1
		goto fJ
	}
	goto fL
f:
	lg = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if lg != 0 {
		L = lg
		goto fM
	}
	goto U
fN:
	k6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if k6 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	tr = Fn16989(m, ah, k6, k5, dh)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	if tr != 0 {
		goto f
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(L)+50)))
	ai = tt
	goto fO
fP:
	mo = 0
	goto fT
fR:
	tx = *(*int32)(unsafe.Add(a, uint32(L)+40))
	fD = *(*int32)(unsafe.Add(a, uint32(tx+bK<<4)+8))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if ty == 114 {
		fE = fD
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fD
	fE = i + 48
	goto aN
fU:
	mp = gy
	goto fV
fW:
	fG = 64
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(k3+fG<<4)))
	lb = 0
	fH = lb
	fI = ai
	fJ = 8
	fK = lb
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tD = *(*int32)(unsafe.Add(a, uint32(L)+32))
	tE = *(*int32)(unsafe.Add(a, uint32(tD+fK)))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(tF+fH))))
	if lc == 65534 {
		goto f3
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+132)) = uint16(lc)
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fB
	fM = i + 48
aR:
	m.StepsLeft = b - 1
	tI = Fn16989(m, 0, tC, fM, dh)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if 2 <= uint32(tI) {
		goto f4
	}
	if fI == 0 {
		goto f
	}
	le = fG + 1
	if le != ai {
		fG = le
		goto f1
	}
	goto fX
f3:
	tG = *(*int32)(unsafe.Add(a, uint32(L)+40))
	fL = *(*int32)(unsafe.Add(a, uint32(tG+fJ)))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if tH == 114 {
		fM = fL
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fL
	fM = i + 48
	goto aR
f4:
	ld = fI - 1
	if ld != 0 {
		fH = fH + 2
		fI = ld
		fJ = fJ + 16
		fK = fK + 4
		goto f2
	}
	goto f
f5:
	if bL == Z {
		goto U
	}
	goto fZ
aP:
	goto f5
aQ:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dg + 1
	lh = 16
	m.StepsLeft = b - 1
	tQ = Fn16264(m, lh, i+32, 8946518, i+lh)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	goto f0
d7:
	m.StepsLeft = b - 1
	tT = Fn16814(m, f, 35, aF)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	tV = *(*int32)(unsafe.Add(a, uint32(f)+108))
	dJ = tT
	dK = tV
	goto aH
d8:
	lp = 0
	dJ = lp
	dK = lp
	goto aH
d9:
	m.StepsLeft = b - 1
	tY = Fn16675(m, f, 81, dG+ad, O)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	goto ea
eb:
	lD = ls & 1
	lE = lt
	goto en
ed:
	m.StepsLeft = b - 1
	t1 = Fn16814(m, f, 77, q)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	W = q
	X = aH
	goto d
ef:
	if ln == 0 {
		goto f6
	}
	bo = aH
	dN = dL - aH
	goto ei
ee:
	bY = aH + 1
	if gg&32 != 0 {
		goto f7
	}
	if gg&64 != 0 {
		goto f8
	}
	if bh != 0 {
		gh = bY
		goto eg
	}
	m.StepsLeft = b - 1
	t6 = Fn16937(m, j, dM, h)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16938(m, h, t6, q)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	W = q
	X = bY
	goto d
f7:
	W = q - 1
	X = bY
	goto d
f8:
	if lu == 0 {
		W = q
		X = bY
		goto d
	}
	m.StepsLeft = b - 1
	t4 = Fn16814(m, f, 77, q)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	W = q
	X = bY
	goto d
eh:
	m.StepsLeft = b - 1
	t9 = Fn16937(m, j, dM, h)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16938(m, h, t9, q)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	W = q
	X = gh
	goto d
f6:
	m.StepsLeft = b - 1
	uc = Fn16937(m, j, dM, h)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16938(m, h, uc, q)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	W = q
	X = aH
	goto d
ej:
	m.StepsLeft = b - 1
	uf = Fn16676(m, f, 95, aF, dN, q)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	W = q
	X = bo
	goto d
ek:
	if dG == dH {
		W = q
		X = bo
		goto d
	}
	m.StepsLeft = b - 1
	uh = Fn16675(m, f, 82, dG+dN, q)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	W = q
	X = bo
	goto d
el:
	lz = 81
	goto em
eo:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if lG != 0 {
		lI = lG - 1
		*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(lI)
		up = *(*int32)(unsafe.Add(a, uint32(h+lI&255<<2)+132))
		P = up
		goto L
	}
	uo = *(*int32)(unsafe.Add(a, uint32(h)+48))
	lH = uo + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = lH
	P = lH
	goto L
ep:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = lJ - b0
	lK = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = lK + b0
	P = lK
	goto L
eq:
	m.StepsLeft = b - 1
	uq = Fn16675(m, f, 72, -1, P)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	goto ex
er:
	m.StepsLeft = b - 1
	us = Fn16676(m, f, 95, aF, ad, P)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	goto es
et:
	lM = 13710664
	goto eu
ev:
	gi = lN
	goto ew
ey:
	m.StepsLeft = b - 1
	Fn16929(m, h, gk, j)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn16823(m, f, j, gk)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	goto eB
eC:
	if P == 0 {
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if 7 < uint32(gm) {
		goto i
	}
	uQ = gm + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(uQ)
	*(*int32)(unsafe.Add(a, uint32(h+gm<<2)+132)) = P
	goto i
eD:
	m.StepsLeft = b - 1
	uT = Fn16675(m, f, 76, 0, bk)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	goto eE
eF:
	if bn == 0 {
		goto f9
	}
	if an != 0 {
		goto V
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aG+ad<<4)+8))
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	if uX != 122 {
		goto aS
	}
	lP = 1
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if uY == lP {
		goto aS
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(N)+188))
	m.StepsLeft = b - 1
	u0 = Fn16676(m, f, 128, uZ, O, bX)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	dO = lP
	goto M
V:
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if u3 != 1 {
		goto ga
	}
	vd = *(*int32)(unsafe.Add(a, uint32(f)+108))
	m.StepsLeft = b - 1
	ve = Fn16675(m, f, 51, O, vd+2)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
gb:
	m.StepsLeft = b - 1
	vg = Fn16814(m, f, 13, O)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if lR != 0 {
		goto gc
	}
	gn = h
gd:
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(gn)+27)))
	vj = vi | 2
	*(*uint16)(unsafe.Add(a, uint32(gn)+27)) = uint16(vj)
	dO = 0
	goto M
f9:
	m.StepsLeft = b - 1
	uV = Fn16676(m, f, 95, aF, ad, O)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	goto V
aS:
	m.StepsLeft = b - 1
	Fn16808(m, h, lO, O)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	goto V
ga:
	m.StepsLeft = b - 1
	u4 = Fn16814(m, f, 52, O)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(N)+188))
	m.StepsLeft = b - 1
	u7 = Fn16676(m, f, 128, u6, O, bX)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	va = *(*int32)(unsafe.Add(a, uint32(f)))
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(va)+83)))
	if vb != 0 {
		goto ge
	}
	vc = *(*int32)(unsafe.Add(a, uint32(f)+104))
	lQ = vc + u4*20
gf:
	*(*int32)(unsafe.Add(a, uint32(lQ)+8)) = u9
	goto gb
ge:
	lQ = 13710664
	goto gf
gc:
	gn = lR
	goto gd
eG:
	lT = 0
	m.StepsLeft = b - 1
	vl = Fn16675(m, f, 76, lT, O)
	a = m.M
	b = m.StepsLeft
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	dO = lT
	goto M
eH:
	m.StepsLeft = b - 1
	Fn16929(m, h, O+1, j)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	goto eI
eJ:
	gp = 0
	lU = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if lU == gp {
		gq = gp
		goto aT
	}
	dP = lU
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vu = *(*int32)(unsafe.Add(a, uint32(dP)))
	if bl == vu {
		goto gh
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dP)+24))
	if lV != 0 {
		dP = lV
		goto gg
	}
	gq = gp
aT:
	m.StepsLeft = b - 1
	Fn16919(m, h, j)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	vw = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	m.StepsLeft = b - 1
	vx = Fn16806(m, f, 7, 1, vw+2, bk, gq, -12)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < lW {
		goto gi
	}
gj:
	lY = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if lY != 0 {
		goto gk
	}
	gr = h
gl:
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(gr)+27)))
	vB = vA | 2
	*(*uint16)(unsafe.Add(a, uint32(gr)+27)) = uint16(vB)
	goto aI
gh:
	gq = dP
	goto aT
gi:
	vz = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if bi == 11 {
		goto gm
	}
	lX = bi
gn:
	*(*uint16)(unsafe.Add(a, uint32(vz+lW*20-18))) = uint16(lX)
	goto gj
gm:
	lX = 2
	goto gn
gk:
	gr = lY
	goto gl
eK:
	gt = 0
	m.StepsLeft = b - 1
	Fn16932(m, h, j, gt, bk, gt, gt)
	a = m.M
	b = m.StepsLeft
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	goto eL
eM:
	vG = *(*int32)(unsafe.Add(a, uint32(f)+228))
	l7 = vG
	goto eN
eO:
	m.StepsLeft = b - 1
	vI = Fn16675(m, f, 87, bm, 1)
	a = m.M
	b = m.StepsLeft
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	goto eP
eQ:
	l8 = 2
	vK = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	m.StepsLeft = b - 1
	Fn16930(m, h, dI, 128, 0, l8, j, dH-vK-l8, bi, bZ)
	a = m.M
	b = m.StepsLeft
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	goto eR
eS:
	m.StepsLeft = b - 1
	vN = Fn16675(m, f, 39, aF, dK)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	vP = *(*int32)(unsafe.Add(a, uint32(f)+108))
	vQ = *(*int32)(unsafe.Add(a, uint32(f)))
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(vQ)+83)))
	if vR != 0 {
		goto gp
	}
	vS = *(*int32)(unsafe.Add(a, uint32(f)+104))
	l9 = vS + dJ*20
gq:
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = vP
	m.StepsLeft = b - 1
	vT = Fn16814(m, f, 123, aF)
	a = m.M
	b = m.StepsLeft
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	aI = h
	b1 = dF
	b2 = an
	b3 = bh
	b4 = bV
	b5 = bj
	dQ = f
	b6 = N
	b7 = bl
	b8 = bW
	b9 = bm
	ca = aG
	goto m
gp:
	l9 = 13710664
	goto gq
eT:
	ma = 13710664
	goto eU
a4:
	m.StepsLeft = b - 1
	Fn16740(m, p, dT)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn16640(m, p, dR, 1)
	a = m.M
	b = m.StepsLeft
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	goto a7
Z:
	wh = *(*int32)(unsafe.Add(a, _consts[42]))
	if wh != 0 {
		goto gr
	}
gs:
	wp = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[wp].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	goto g
aa:
	wf = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if wf == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn16238(m, p, T)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	goto g
a8:
	wc = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(T))) = wc
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = T
	goto g
gr:
	wi = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	wj = m.T0[wi].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	wl = 13710252
	wm = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = wm - wj
	wn = 13710288
	wo = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = wo - 1
	goto gs
ab:
	ww = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if ww != 0 {
		goto gt
	}
	wy = *(*int32)(unsafe.Add(a, _consts[42]))
	if wy != 0 {
		goto gu
	}
gv:
	wG = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[wG].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	goto l
a9:
	wt = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(S))) = wt
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = S
	goto l
gt:
	m.StepsLeft = b - 1
	Fn16238(m, p, S)
	a = m.M
	b = m.StepsLeft
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	goto l
gu:
	wz = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	wA = m.T0[wz].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	b = m.StepsLeft
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	wC = 13710252
	wD = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = wD - wA
	wE = 13710288
	wF = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = wF - 1
	goto gv
}
