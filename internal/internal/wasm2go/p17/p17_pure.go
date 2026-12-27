package p17

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p11"
	"unsafe"
)

func Fn1797(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, mu, c, cL, ge, mv, gf, cM, mw, mx, W, my, cN, mz, mA, gg int32
	var mB, mC, cO, mD, mE, gh, gi, mF, bz, bA, bB, bC, mG, k, mH, gj int32
	var a5, mI, mJ, mK, mL, mM, bD, mN, gk, mO, mP, cP, gl, mQ, cQ, gm int32
	var gn, mR, gp, gq, mS, mT, aC, mU, mV, mW, gr, mX, gs, mY, d, mZ int32
	var h, m0, m1, gt, m2, I, Q, m3, R, cR, gu, m4, gv, cS, gw, bE int32
	var bF, m5, gx, m6, m7, gy, cT, gz, cU, a6, m8, gA, m9, bG, aD, gB int32
	var na, gC, cV, gD, nb, gE, cW, cX, gF, gG, gH, cY, gI, gJ, nc, cZ int32
	var nd, c0, c1, c2, gK, gL, gM, c3, gN, c4, ne, gO, nf, a7, ng, nh int32
	var ni, nj, ai, nk, gP, nl, l, aj, nm, E, aL, gQ, nn, c5, gR, gS int32
	var no, gT, gU, np, c6, gV, nq, c7, c8, c9, gW, gX, gY, da, gZ, db int32
	var dc, g0, nr, g1, dd, g2, bH, bI, ns, g3, nt, nu, g4, de, g5, df int32
	var a8, nv, nw, aM, nx, dg, dh, g6, g7, g8, di, g9, ha, ny, hb, nz int32
	var a9, nA, nB, nC, nD, nE, nF, nG, nH, hc, nI, ba, nJ, nK, nL, nM int32
	var aE, hd, nN, nO, he, nP, j, X, nQ, aF, dj, hf, nR, hg, dk, hh int32
	var bJ, bK, nS, hi, nT, nU, hj, dl, hk, dm, bL, nV, dn, nW, nX, hl int32
	var nY, nZ, aN, n0, n1, hm, v, n2, do, hn, n3, dp, ho, hp, n4, hq int32
	var hr, n5, hs, n6, bb, n7, n8, ht, n9, oa, dq, dr, ob, hu, ds, hv int32
	var bM, bN, oc, hw, od, oe, hx, dt, hy, du, bc, of, og, bO, oh, oi int32
	var oj, ok, aO, ol, om, hz, on, aG, oo, hA, op, e, F, oq, y, or int32
	var dv, hB, os, hC, dw, hD, bP, bQ, ot, hE, ou, ov, hF, dx, hG, dy int32
	var bR, ow, dz, ox, oy, hH, oz, oA, aP, oB, oC, hI, aQ, hJ, oD, dA int32
	var hK, hL, oE, hM, hN, oF, dB, oG, hO, dC, dD, dE, hP, hQ, hR, dF int32
	var hS, dG, oH, hT, oI, bd, oJ, oK, oL, oM, w, oN, dH, hU, oO, dI int32
	var hV, hW, oP, hX, hY, oQ, hZ, oR, be, oS, oT, h0, oU, oV, dJ, dK int32
	var oW, h1, dL, h2, bS, bT, oX, h3, oY, oZ, h4, dM, h5, dN, bf, o0 int32
	var o1, bU, o2, o3, o4, o5, aR, o6, o7, h6, o8, Y, o9, f, pa, h7 int32
	var pb, pc, pd, h8, pe, ax, S, pf, T, dO, h9, pg, ia, dP, ib, bV int32
	var bW, ph, ic, pi, pj, id, dQ, ie, dR, bg, ig, ih, ii, ij, bX, aH int32
	var ik, pk, il, dS, im, pl, in, dT, dU, io, ip, iq, dV, ir, is, pm int32
	var dW, pn, dX, dY, dZ, it, iu, iv, d0, iw, d1, ix, po, pp, pq, aS int32
	var pr, iy, ps, pt, iz, d2, pu, bY, pv, pw, px, py, ak, pz, iA, pA int32
	var J, K, pB, L, aT, iB, pC, d3, iC, iD, pD, iE, iF, pE, d4, pF int32
	var iG, d5, d6, d7, iH, iI, iJ, d8, iK, d9, ea, iL, pG, iM, eb, iN int32
	var bZ, b0, pH, iO, pI, pJ, iP, ec, iQ, ed, b1, pK, ee, pL, iR, iS int32
	var iT, pM, ef, iU, pN, b2, pO, pP, pQ, b3, pR, iV, pS, pT, pU, Z int32
	var pV, pW, iW, al, aa, b4, iX, eg, pX, pY, pZ, iY, iZ, z, i0, p0 int32
	var aU, i1, p1, eh, i2, i3, p2, i4, i5, p3, ei, p4, i6, ej, ek, el int32
	var i7, i8, i9, em, ja, en, am, p5, eo, jb, p6, ep, jc, p7, jd, p8 int32
	var p9, je, qa, qb, bh, qc, an, qd, qe, qf, jf, qg, eq, jg, qh, er int32
	var jh, qi, ji, qj, qk, jj, i, ql, qm, ao, jk, qn, qo, es, et, qp int32
	var jl, eu, jm, b5, b6, qq, jn, qr, qs, jo, ev, jp, ew, bi, qt, qu int32
	var b7, qv, jq, qw, qx, ex, qy, b8, qz, qA, qB, jr, qC, qD, qE, qF int32
	var qG, qH, js, qI, jt, qJ, ey, qK, qL, ju, ez, eA, qM, ay, qN, qO int32
	var jv, ap, az, b9, eB, jw, qP, qQ, qR, jx, jy, bj, jz, qS, qT, qU int32
	var qV, bk, qW, eC, qX, qY, qZ, jA, q0, g, eD, jB, q1, eE, jC, jD int32
	var q2, jE, jF, q3, q4, aq, jG, q5, q6, eF, eG, q7, jH, eH, jI, ca int32
	var cb, q8, jJ, q9, ra, jK, eI, jL, eJ, bl, rb, rc, cc, rd, jM, re int32
	var rf, eK, rg, cd, rh, ri, rj, jN, rk, rl, rm, rn, ro, rp, jO, rq int32
	var jP, rr, aV, rs, rt, jQ, ru, bm, rv, jR, rw, x, G, rx, A, ry int32
	var eL, jS, rz, jT, eM, jU, ce, cf, rA, jV, rB, rC, jW, eN, jX, eO int32
	var cg, rD, eP, rE, jY, jZ, j0, rF, eQ, j1, rG, ch, rH, aW, j2, rI int32
	var eR, j3, j4, rJ, j5, j6, rK, eS, rL, j7, eT, eU, eV, j8, j9, ka int32
	var eW, kb, eX, rM, rN, ci, rO, kc, rP, rQ, rR, n, rS, eY, kd, rT int32
	var eZ, ke, kf, rU, kg, kh, rV, rW, ar, ki, rX, rY, e0, e1, rZ, kj int32
	var e2, kk, cj, ck, r0, kl, r1, r2, km, e3, kn, e4, bn, r3, r4, cl int32
	var r5, ko, r6, r7, e5, r8, cm, r9, sa, sb, kp, sc, sd, se, sf, sg int32
	var sh, kq, si, kr, sj, aX, sk, sl, ks, sm, ab, sn, kt, so, N, ac int32
	var sp, aI, e6, ku, sq, kv, e7, kw, cn, co, sr, kx, ss, st, ky, e8 int32
	var kz, e9, cp, su, fa, sv, kA, kB, kC, sw, fb, kD, sx, cq, sy, o int32
	var sz, fc, kE, sA, fd, kF, kG, sB, kH, kI, sC, sD, as, kJ, sE, sF int32
	var fe, ff, sG, kK, fg, kL, cr, cs, sH, kM, sI, sJ, kN, fh, kO, fi int32
	var bo, sK, sL, ct, sM, kP, sN, sO, fj, sP, cu, sQ, sR, sS, kQ, sT int32
	var sU, sV, sW, sX, sY, kR, sZ, kS, s0, aY, s1, s2, kT, s3, aJ, s4 int32
	var kU, s5, U, at, s6, H, aZ, kV, s7, fk, kW, kX, s8, kY, kZ, s9 int32
	var fl, k0, ta, fm, fn, fo, k1, k2, k3, fp, k4, fq, k5, tb, fr, k6 int32
	var tc, k7, fs, k8, cv, cw, td, k9, te, tf, la, ft, lb, fu, bp, tg int32
	var th, cx, ti, fv, fw, lc, ld, le, fx, lf, lg, tj, tk, a0, tl, lh int32
	var tm, tn, fy, to, cy, tp, tq, tr, ts, cz, tt, li, tu, tv, tw, tx int32
	var ty, aK, s, t, q, tz, tA, lj, tB, p, O, tC, P, a1, lk, tD int32
	var fz, ll, lm, tE, ln, lo, tF, fA, tG, lp, fB, fC, fD, lq, lr, ls int32
	var fE, lt, fF, fG, lu, tH, lv, fH, lw, cA, cB, tI, lx, tJ, tK, ly int32
	var fI, lz, fJ, cC, tL, fK, tM, tN, lA, tO, tP, a2, tQ, tR, lB, tS int32
	var lC, tT, bq, tU, tV, tW, tX, ad, tY, tZ, lD, B, ae, cD, lE, fL int32
	var t0, t1, t2, lF, lG, C, lH, t3, a3, lI, t4, fM, lJ, lK, t5, lL int32
	var lM, t6, fN, t7, lN, fO, fP, fQ, lO, lP, lQ, fR, lR, fS, au, t8 int32
	var fT, lS, t9, fU, lT, ua, lU, ub, uc, lV, ud, ue, br, uf, av, ug int32
	var uh, ui, lW, uj, fV, lX, uk, fW, lY, ul, lZ, um, un, l2, u, uo int32
	var l3, up, bs, uq, ur, l4, us, ut, fX, fY, uu, l5, fZ, l6, cE, cF int32
	var uv, l7, uw, ux, l8, f0, l9, f1, bt, uy, uz, cG, uA, uB, uC, uD int32
	var f2, uE, uF, ma, f3, f4, uG, aA, uH, uI, mb, D, aB, cH, f5, mc int32
	var uJ, uK, uL, md, me, bu, mf, uM, uN, uO, uP, bv, uQ, f6, uR, uS int32
	var uT, mg, uU, r, f7, mh, uV, f8, mi, mj, uW, mk, ml, uX, mm, uY int32
	var bw, uZ, u0, mn, u1, u2, f9, ga, u3, mo, gb, mp, cI, cJ, u4, mq int32
	var u5, u6, mr, gc, ms, gd, bx, u7, u8, cK, u9, va, vb, vc, a4, vd int32
	var ve, mt, vf, by, V, af, ag, aw int32
	var vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv int64
	var vw, vx, vy, vz, vA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nL, n9, oj, oL, oU, o4, pT, qn, qD, q5, rl, rQ, rX, sd, sE, sU
	_, _, _, _, _, _ = tv, tW, us, uC, u1, vb
	ah = 0
	mu = m.G0
	c = mu - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(cL-4) <= 4294967292 {
		goto bt
	}
	gf = l0 + 48
	cM = 9
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if mw == 10 {
		goto bu
	}
	W = gf
bv:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if my != 7 {
		goto bw
	}
	if cL == 1 {
		k = ah
		goto v
	}
	cN = l0 - -64
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if mz == 4 {
		goto bx
	}
	gg = 2
	m.StepsLeft = b - 1
	mB = Fn697(m, cN, c+12, gg)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if mB != 0 {
		goto R
	}
	bz = cM
	bA = gg
	bB = cN
	bC = 0
C:
	m.StepsLeft = b - 1
	Fn673(m, bz, bA, 0, bC, bB)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	aw = c
i:
	m.G0 = aw + 32
	m.StepsLeft = b
	return
v:
	mH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gj = mH & 256
	if gj == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	mI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(mI) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	mJ = Fn4568(m, a5)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(W))) = mJ
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if mL&64 != 0 {
		goto D
	}
	mM = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = mM - 1
D:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	if 7 <= uint32(bD) {
		goto by
	}
	if int32(1)<<(uint(bD)%32)&67 != 0 {
		goto bz
	}
	gk = 0
bA:
	if gk != 0 {
		goto S
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 < uint32(mO) {
		goto S
	}
	m.StepsLeft = b - 1
	Fn680(m, 3, 8662394, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	aw = c
	goto i
bt:
	ge = 1
	m.StepsLeft = b - 1
	Fn672(m, ge, 3)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv == 0 {
		bz = ge
		bA = ah
		bB = ah
		bC = 0
		goto C
	}
a:
	m.StepsLeft = b
	return
bu:
	mx = *(*int32)(unsafe.Add(a, uint32(gf)))
	W = mx + 8
	goto bv
bw:
	bz = cM
	bA = 1
	bB = W
	bC = 6
	goto C
R:
	if cL != 3 {
		k = ah
		goto v
	}
	cO = l0 + 80
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if mD == 6 {
		goto bB
	}
	gh = 3
	m.StepsLeft = b - 1
	gi = Fn690(m, cO, gh)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if gi != 0 {
		k = gi
		goto v
	}
	bz = cM
	bA = gh
	bB = cO
	bC = 4
	goto C
bx:
	mA = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mA
	goto R
bB:
	mE = *(*int32)(unsafe.Add(a, uint32(cO)))
	k = mE
	goto v
by:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8662435, 0)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	aw = c
	goto i
S:
	if k == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cP == 0 {
		goto E
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	mQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gl)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(mQ)>>(uint(gl)%32))&1 == 0 {
		goto T
	}
	if cP == 1 {
		goto E
	}
	cQ = k + 17
	gm = cP - 1
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	mR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gn)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(mR)>>(uint(gn)%32))&1 == 0 {
		goto T
	}
	gp = 1
	gq = gm - gp
	if gq != 0 {
		cQ = cQ + gp
		gm = gq
		goto bC
	}
E:
	mS = *(*int32)(unsafe.Add(a, _consts[2]))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(mS)+27)))
	if mT&2 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	d = Fn3256(m)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if gj == 0 {
		goto bE
	}
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch m0 {
	case 0:
		goto bF
	default:
	case 2:
		goto bG
	case 3:
		goto bH
	case 4:
		goto bI
	case 5:
		goto bJ
	case 6:
		goto bK
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if tA&4 != 0 {
		goto r
	}
	lj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	tB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	p = lj
	O = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == lj+tB*24 {
		V = l1
		af = O
		ag = c
		goto c
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if tC == 0 {
		ad = O
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if P == 0 {
		ad = O
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if a1 == 0 {
		ad = O
		goto d
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	tD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lk)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(tD)>>(uint(lk)%32))&1 == 0 {
		ad = O
		goto d
	}
	if a1 != 1 {
		goto bM
	}
bN:
	tF = *(*int32)(unsafe.Add(a, _consts[3]))
	fA = *(*int32)(unsafe.Add(a, uint32(tF)+88))
	if P == fA {
		ad = O
		goto d
	}
	tG = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	if tG == a1 {
		goto bO
	}
bP:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	tH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(fG+(lu|tH)<<2)))
	if lv == -1 {
		goto U
	}
	fH = lv + fG
	lw = *(*int32)(unsafe.Add(a, uint32(fH)+20))
	if lw == P {
		fJ = fH
		goto V
	}
	cA = fH
	cB = lw
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if base.B2i32(cB == 0)|base.B2i32(tI != lu) != 0 {
		goto W
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	tJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if lx != tJ {
		goto W
	}
	m.StepsLeft = b - 1
	tK = Fn18572(m, cB+16, P+16, lx)
	a = m.M
	b = m.StepsLeft
	if tK == 0 {
		fJ = cA
		goto V
	}
W:
	ly = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if ly == -1 {
		goto U
	}
	fI = ly + fG
	lz = *(*int32)(unsafe.Add(a, uint32(fI)+20))
	if lz != P {
		cA = fI
		cB = lz
		goto bQ
	}
	fJ = fI
V:
	cC = fJ
bR:
	if cC != 0 {
		goto bS
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if tS == 10 {
		goto bT
	}
	m.StepsLeft = b - 1
	bq = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bq))) = 111669149698
	vy = *(*int64)(unsafe.Add(a, uint32(p)))
	tV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(bq)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = tV
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = vy
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
bU:
	m.StepsLeft = b - 1
	tW = Fn4574(m, d, P, p)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
bV:
	ad = O + 1
d:
	p = p + 24
	O = ad
	goto bL
bz:
	gk = base.B2i32(uint32(bD) <= 6)
	goto bA
c:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(V))) = af
	aw = ag
	goto i
r:
	V = l1
	af = 0
	ag = c
	goto c
bH:
	uH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	uI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	mb = 0
	D = uI
	aB = mb
	cH = mb
	f5 = uH
	mc = ah
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f5 == 0 {
		V = l1
		af = aB
		ag = c
		goto c
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uJ&4 != 0 {
		goto bX
	}
	uK = *(*int32)(unsafe.Add(a, uint32(D)+20))
	uL = *(*int32)(unsafe.Add(a, uint32(D)+16))
	md = uL
	me = cH
	bu = uK
	mf = D + 24
bY:
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if uM == 0 {
		by = aB
		goto w
	}
	if bu != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	bv = Fn4701(m, md)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f6 = Fn1798(m, k, bv)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if uS&64 != 0 {
		r = f6
		goto F
	}
	uT = *(*int32)(unsafe.Add(a, uint32(bv)))
	mg = uT - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mg
	if mg != 0 {
		r = f6
		goto F
	}
	m.StepsLeft = b - 1
	Fn4966(m, bv)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	r = f6
F:
	f7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if f7 == 0 {
		a4 = aB
		goto G
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	uV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mh)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(uV)>>(uint(mh)%32))&1 == 0 {
		a4 = aB
		goto G
	}
	if f7 != 1 {
		goto b0
	}
b1:
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if uX == 10 {
		goto b2
	}
	m.StepsLeft = b - 1
	bw = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bw))) = 111669149698
	vA = *(*int64)(unsafe.Add(a, uint32(D)))
	u0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(bw)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = u0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = vA
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
b3:
	mn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if mn == 0 {
		goto b4
	}
	f9 = mn
b5:
	ga = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(ga+(u3|f9)<<2)))
	if mo == -1 {
		goto X
	}
	gb = mo + ga
	mp = *(*int32)(unsafe.Add(a, uint32(gb)+20))
	if mp == r {
		gd = gb
		goto Y
	}
	cI = gb
	cJ = mp
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	if base.B2i32(cJ == 0)|base.B2i32(u4 != f9) != 0 {
		goto Z
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	u5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if mq != u5 {
		goto Z
	}
	m.StepsLeft = b - 1
	u6 = Fn18572(m, cJ+16, r+16, mq)
	a = m.M
	b = m.StepsLeft
	if u6 == 0 {
		gd = cI
		goto Y
	}
Z:
	mr = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if mr == -1 {
		goto X
	}
	gc = mr + ga
	ms = *(*int32)(unsafe.Add(a, uint32(gc)+20))
	if ms != r {
		cI = gc
		cJ = ms
		goto b6
	}
	gd = gc
Y:
	bx = gd
b7:
	if bx != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	vb = Fn4574(m, d, r, D)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
b9:
	a4 = aB + 1
G:
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if vd&64 != 0 {
		by = a4
		goto w
	}
	ve = *(*int32)(unsafe.Add(a, uint32(r)))
	mt = ve - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = mt
	if mt != 0 {
		by = a4
		goto w
	}
	m.StepsLeft = b - 1
	Fn4966(m, r)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	by = a4
w:
	D = mf
	aB = by
	cH = me
	f5 = f5 - 1
	mc = bu
	goto bW
bI:
	tY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	tZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lD = 0
	B = tZ
	ae = lD
	cD = lD
	lE = ah
	fL = tY
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fL == 0 {
		V = l1
		af = ae
		ag = c
		goto c
	}
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if t0&4 != 0 {
		goto cb
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	lF = t2
	lG = cD
	C = t1
	lH = B + 24
cc:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if t3 == 0 {
		aA = ae
		goto l
	}
	if C != 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	br = Fn4701(m, lF)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn1798(m, k, br)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	if uh&64 != 0 {
		goto aa
	}
	ui = *(*int32)(unsafe.Add(a, uint32(br)))
	lW = ui - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = lW
	if lW != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4966(m, br)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
aa:
	fV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if fV == 0 {
		goto H
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	uk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lX)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(uk)>>(uint(lX)%32))&1 == 0 {
		goto H
	}
	if fV == 1 {
		u = av
		goto s
	}
	fW = 0
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(fW+av+17))))
	ul = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lY)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(ul)>>(uint(lY)%32))&1 == 0 {
		goto H
	}
	lZ = fW + 1
	if lZ != fV-1 {
		fW = lZ
		goto ce
	}
	u = av
s:
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if uo == 10 {
		goto cf
	}
	m.StepsLeft = b - 1
	bs = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bs))) = 111669149698
	vz = *(*int64)(unsafe.Add(a, uint32(B)))
	ur = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = ur
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = vz
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
cg:
	l4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if l4 == 0 {
		goto ch
	}
	fX = l4
ci:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	uu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(fY+(uu|fX)<<2)))
	if l5 == -1 {
		goto ab
	}
	fZ = l5 + fY
	l6 = *(*int32)(unsafe.Add(a, uint32(fZ)+20))
	if l6 == u {
		f1 = fZ
		goto ac
	}
	cE = fZ
	cF = l6
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uv = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	if base.B2i32(cF == 0)|base.B2i32(uv != fX) != 0 {
		goto ad
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	uw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if l7 != uw {
		goto ad
	}
	m.StepsLeft = b - 1
	ux = Fn18572(m, cF+16, u+16, l7)
	a = m.M
	b = m.StepsLeft
	if ux == 0 {
		f1 = cE
		goto ac
	}
ad:
	l8 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if l8 == -1 {
		goto ab
	}
	f0 = l8 + fY
	l9 = *(*int32)(unsafe.Add(a, uint32(f0)+20))
	if l9 != u {
		cE = f0
		cF = l9
		goto cj
	}
	f1 = f0
ac:
	bt = f1
ck:
	if bt != 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	uC = Fn4574(m, d, u, B)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
cm:
	f2 = ae + 1
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if uE&64 != 0 {
		aA = f2
		goto l
	}
	uF = *(*int32)(unsafe.Add(a, uint32(u)))
	ma = uF - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ma
	if ma != 0 {
		aA = f2
		goto l
	}
	f3 = u
	f4 = f2
ae:
	m.StepsLeft = b - 1
	Fn4966(m, f3)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	aA = f4
l:
	B = lH
	ae = aA
	cD = lG
	lE = C
	fL = fL - 1
	goto ca
bE:
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	pa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h7
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = pa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if h7&65280 != 0 {
		goto cn
	}
co:
	pc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch pc {
	case 0:
		goto cp
	default:
	case 2:
		goto cq
	case 3:
		goto cr
	case 4:
		goto cs
	case 5:
		goto ct
	case 6:
		goto cu
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if pz&4 != 0 {
		goto t
	}
	iA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	pA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = iA
	K = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == iA+pA*24 {
		s = l1
		t = K
		q = c
		goto b
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if pB == 0 {
		Z = K
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if L == 0 {
		Z = K
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if aT == 0 {
		Z = K
		goto e
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	pC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iB)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(pC)>>(uint(iB)%32))&1 == 0 {
		Z = K
		goto e
	}
	if aT != 1 {
		goto cw
	}
cx:
	pE = *(*int32)(unsafe.Add(a, _consts[3]))
	d4 = *(*int32)(unsafe.Add(a, uint32(pE)+88))
	if L == d4 {
		Z = K
		goto e
	}
	pF = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if pF == aT {
		goto cy
	}
cz:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(L)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(ea+(iL|pG)<<2)))
	if iM == -1 {
		goto af
	}
	eb = iM + ea
	iN = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	if iN == L {
		ed = eb
		goto ag
	}
	bZ = eb
	b0 = iN
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if base.B2i32(b0 == 0)|base.B2i32(pH != iL) != 0 {
		goto ah
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	pI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if iO != pI {
		goto ah
	}
	m.StepsLeft = b - 1
	pJ = Fn18572(m, b0+16, L+16, iO)
	a = m.M
	b = m.StepsLeft
	if pJ == 0 {
		ed = bZ
		goto ag
	}
ah:
	iP = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if iP == -1 {
		goto af
	}
	ec = iP + ea
	iQ = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	if iQ != L {
		bZ = ec
		b0 = iQ
		goto cA
	}
	ed = ec
ag:
	b1 = ed
cB:
	if b1 != 0 {
		goto cC
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if pP == 10 {
		goto cD
	}
	b3 = J
cE:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+9)))
	if pR != 0 {
		goto cF
	}
cG:
	m.StepsLeft = b - 1
	pT = Fn4574(m, d, L, b3)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
cH:
	Z = K + 1
e:
	J = J + 24
	K = Z
	goto cv
T:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8533690, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	aw = c
	goto i
bD:
	m.StepsLeft = b - 1
	aC = Fn3227(m)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = mV
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8399752, c)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if gr&64 != 0 {
		aw = c
		goto i
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aC)))
	gs = mX - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gs
	if gs != 0 {
		aw = c
		goto i
	}
	if gr&128 != 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	Fn4966(m, aC)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	aw = c
	goto i
cI:
	m.StepsLeft = b - 1
	Fn18598(m, aC)
	a = m.M
	b = m.StepsLeft
	aw = c
	goto i
bG:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if oo&4 != 0 {
		goto r
	}
	hA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	op = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e = hA
	F = 0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == hA+op*24 {
		V = l1
		af = F
		ag = c
		goto c
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oq == 0 {
		Y = F
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y == 0 {
		Y = F
		goto f
	}
	or = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if or == 0 {
		Y = F
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	os = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(dv+(hB|os)<<2)))
	if hC == -1 {
		goto ai
	}
	dw = hC + dv
	hD = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if hD == y {
		dy = dw
		goto aj
	}
	bP = dw
	bQ = hD
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if base.B2i32(bQ == 0)|base.B2i32(ot != hB) != 0 {
		goto ak
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ou = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if hE != ou {
		goto ak
	}
	m.StepsLeft = b - 1
	ov = Fn18572(m, bQ+16, y+16, hE)
	a = m.M
	b = m.StepsLeft
	if ov == 0 {
		dy = bP
		goto aj
	}
ak:
	hF = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if hF == -1 {
		goto ai
	}
	dx = hF + dv
	hG = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	if hG != y {
		bP = dx
		bQ = hG
		goto cK
	}
	dy = dx
aj:
	bR = dy
cL:
	if bR != 0 {
		goto cM
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aQ == 0 {
		Y = F
		goto f
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	oD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hJ)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(oD)>>(uint(hJ)%32))&1 == 0 {
		Y = F
		goto f
	}
	if aQ != 1 {
		goto cN
	}
cO:
	oF = *(*int32)(unsafe.Add(a, _consts[3]))
	dB = *(*int32)(unsafe.Add(a, uint32(oF)+88))
	if y == dB {
		goto x
	}
	oG = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if oG == aQ {
		goto cP
	}
cQ:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oH == 10 {
		goto cR
	}
	m.StepsLeft = b - 1
	bd = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bd))) = 111669149698
	vm = *(*int64)(unsafe.Add(a, uint32(e)))
	oK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = oK
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = vm
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
cS:
	m.StepsLeft = b - 1
	oL = Fn4574(m, d, y, e)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
cT:
	Y = F + 1
f:
	e = e + 24
	F = Y
	goto cJ
bJ:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if nO&4 != 0 {
		goto r
	}
	he = *(*int32)(unsafe.Add(a, uint32(h)+16))
	nP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j = he
	X = 0
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == he+nP*24 {
		V = l1
		af = X
		ag = c
		goto c
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if nQ == 0 {
		aG = X
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aF == 0 {
		aG = X
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hf = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(dj+(hf|nR)<<2)))
	if hg == -1 {
		goto al
	}
	dk = hg + dj
	hh = *(*int32)(unsafe.Add(a, uint32(dk)+20))
	if hh == aF {
		dm = dk
		goto am
	}
	bJ = dk
	bK = hh
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	if base.B2i32(bK == 0)|base.B2i32(nS != hf) != 0 {
		goto an
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	nT = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if hi != nT {
		goto an
	}
	m.StepsLeft = b - 1
	nU = Fn18572(m, bK+16, aF+16, hi)
	a = m.M
	b = m.StepsLeft
	if nU == 0 {
		dm = bJ
		goto am
	}
an:
	hj = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if hj == -1 {
		goto al
	}
	dl = hj + dj
	hk = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	if hk != aF {
		bJ = dl
		bK = hk
		goto cV
	}
	dm = dl
am:
	bL = dm
cW:
	if bL == 0 {
		aG = X
		goto o
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+8)))
	if nV != 12 {
		goto ao
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bL)))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+8)))
	if nW != 0 {
		goto ao
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if nX == 10 {
		goto cX
	}
	m.StepsLeft = b - 1
	aN = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aN))) = 111669149698
	vj = *(*int64)(unsafe.Add(a, uint32(j)))
	n1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = n1
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = vj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	hm = aN
cY:
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dn))) = hm
	aG = X + 1
o:
	j = j + 24
	X = aG
	goto cU
ap:
	hd = 0
	m.StepsLeft = b - 1
	Fn4505(m, hd, 8487766, hd)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	V = l1
	af = -1
	ag = c
	goto c
bF:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if nk&4 != 0 {
		goto r
	}
	gP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	nl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	l = gP
	aj = 0
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == gP+nl*24 {
		V = l1
		af = aj
		ag = c
		goto c
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if nm == 0 {
		aE = aj
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if E == 0 {
		aE = aj
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aL == 0 {
		aE = aj
		goto p
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	nn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gQ)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(nn)>>(uint(gQ)%32))&1 == 0 {
		aE = aj
		goto p
	}
	if aL != 1 {
		goto c0
	}
c1:
	np = *(*int32)(unsafe.Add(a, _consts[3]))
	c6 = *(*int32)(unsafe.Add(a, uint32(np)+88))
	if E == c6 {
		goto aq
	}
	gV = E + 16
	nq = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if nq == aL {
		goto c2
	}
c3:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dc+(g0|nr)<<2)))
	if g1 == -1 {
		goto ar
	}
	dd = g1 + dc
	g2 = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	if g2 == E {
		df = dd
		goto as
	}
	bH = dd
	bI = g2
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	if base.B2i32(bI == 0)|base.B2i32(ns != g0) != 0 {
		goto at
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	nt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if g3 != nt {
		goto at
	}
	m.StepsLeft = b - 1
	nu = Fn18572(m, bI+16, E+16, g3)
	a = m.M
	b = m.StepsLeft
	if nu == 0 {
		df = bH
		goto as
	}
at:
	g4 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if g4 == -1 {
		goto ar
	}
	de = g4 + dc
	g5 = *(*int32)(unsafe.Add(a, uint32(de)+20))
	if g5 != E {
		bH = de
		bI = g5
		goto c4
	}
	df = de
as:
	a8 = df
c5:
	if a8 != 0 {
		goto c6
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if nH == 10 {
		goto c7
	}
	m.StepsLeft = b - 1
	ba = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ba))) = 111669149698
	vi = *(*int64)(unsafe.Add(a, uint32(l)))
	nK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = nK
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = vi
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
c8:
	m.StepsLeft = b - 1
	nL = Fn4574(m, d, E, l)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
c9:
	aE = aj + 1
p:
	l = l + 24
	aj = aE
	goto cZ
bK:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if m1&4 != 0 {
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = gt
	Q = 0
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == gt+m2*24 {
		V = l1
		af = Q
		ag = c
		goto c
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if m3 == 0 {
		ai = Q
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if R == 0 {
		ai = Q
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(cR+(gu|m4)<<2)))
	if gv == -1 {
		goto au
	}
	cS = gv + cR
	gw = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if gw == R {
		cU = cS
		goto av
	}
	bE = cS
	bF = gw
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if base.B2i32(bF == 0)|base.B2i32(m5 != gu) != 0 {
		goto aw
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if gx != m6 {
		goto aw
	}
	m.StepsLeft = b - 1
	m7 = Fn18572(m, bF+16, R+16, gx)
	a = m.M
	b = m.StepsLeft
	if m7 == 0 {
		cU = bE
		goto av
	}
aw:
	gy = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if gy == -1 {
		goto au
	}
	cT = gy + cR
	gz = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if gz != R {
		bE = cT
		bF = gz
		goto db
	}
	cU = cT
av:
	a6 = cU
dc:
	if a6 == 0 {
		ai = Q
		goto j
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if m8 == 12 {
		goto dd
	}
	bG = a6
de:
	aD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aD == 0 {
		ai = Q
		goto j
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	na = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gB)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(na)>>(uint(gB)%32))&1 == 0 {
		ai = Q
		goto j
	}
	gC = R + 16
	if aD == 1 {
		goto ax
	}
	cV = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cV+(R+17)))))
	nb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gD)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(nb)>>(uint(gD)%32))&1 == 0 {
		ai = Q
		goto j
	}
	gE = cV + 1
	if aD-1 != gE {
		cV = gE
		goto df
	}
	if aD != 7 {
		goto ax
	}
	cW = gC
	cX = 8797371
	gF = 7
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if gG == gH {
		goto dh
	}
	gJ = gG - gH
di:
	if gJ == 0 {
		ai = Q
		goto j
	}
ax:
	nc = *(*int32)(unsafe.Add(a, _consts[3]))
	cZ = *(*int32)(unsafe.Add(a, uint32(nc)+88))
	if R == cZ {
		goto ay
	}
	nd = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	if nd == aD {
		goto dj
	}
dk:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ne == 10 {
		goto dl
	}
	m.StepsLeft = b - 1
	a7 = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a7))) = 111669149698
	vg = *(*int64)(unsafe.Add(a, uint32(I)))
	nh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = nh
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = vg
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
dm:
	m.StepsLeft = b - 1
	Fn4682(m, bG)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bG))) = nj
	ai = Q + 1
j:
	I = I + 24
	Q = ai
	goto da
ay:
	goto ap
au:
	a6 = 0
	goto dc
dd:
	gA = *(*int32)(unsafe.Add(a, uint32(a6)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+8)))
	if m9 == 0 {
		ai = Q
		goto j
	}
	bG = gA
	goto de
dh:
	cY = 1
	gI = gF - cY
	if gI != 0 {
		cW = cW + cY
		cX = cX + cY
		gF = gI
		goto dg
	}
	gJ = 0
	goto di
dj:
	c0 = 0
	if aD == c0 {
		c4 = c0
		goto az
	}
	c1 = gC
	c2 = cZ + 16
	gK = aD
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if gL == gM {
		goto do
	}
	c4 = gL - gM
az:
	if c4 == 0 {
		goto ay
	}
	goto dk
do:
	c3 = 1
	gN = gK - c3
	if gN != 0 {
		c1 = c1 + c3
		c2 = c2 + c3
		gK = gN
		goto dn
	}
	c4 = c0
	goto az
dl:
	gO = *(*int32)(unsafe.Add(a, uint32(I)))
	nf = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = nf + 1
	goto dm
aq:
	goto ap
c0:
	c5 = E + 17
	gR = aL - 1
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	no = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gS)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(no)>>(uint(gS)%32))&1 == 0 {
		aE = aj
		goto p
	}
	gT = 1
	gU = gR - gT
	if gU != 0 {
		c5 = c5 + gT
		gR = gU
		goto dp
	}
	goto c1
c2:
	c7 = 0
	if aL == c7 {
		db = c7
		goto aA
	}
	c8 = gV
	c9 = c6 + 16
	gW = aL
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if gX == gY {
		goto dr
	}
	db = gX - gY
aA:
	if db == 0 {
		goto aq
	}
	goto c3
dr:
	da = 1
	gZ = gW - da
	if gZ != 0 {
		c8 = c8 + da
		c9 = c9 + da
		gW = gZ
		goto dq
	}
	db = c7
	goto aA
ar:
	a8 = 0
	goto c5
c6:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	if nv == 12 {
		goto ds
	}
	aM = a8
dt:
	nx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if nx == 7 {
		goto du
	}
dv:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ny == 10 {
		goto dw
	}
	m.StepsLeft = b - 1
	a9 = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a9))) = 111669149698
	vh = *(*int64)(unsafe.Add(a, uint32(l)))
	nB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = nB
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = vh
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
dx:
	nC = *(*int32)(unsafe.Add(a, uint32(aM)))
	nD = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nE
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = nC
	nF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(aM))) = nF
	m.StepsLeft = b - 1
	Fn4682(m, c+16)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto c9
ds:
	nw = *(*int32)(unsafe.Add(a, uint32(a8)))
	aM = nw
	goto dt
du:
	dg = gV
	dh = 8797371
	g6 = 7
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if g7 == g8 {
		goto dz
	}
	ha = g7 - g8
dA:
	if ha == 0 {
		aE = aj
		goto p
	}
	goto dv
dz:
	di = 1
	g9 = g6 - di
	if g9 != 0 {
		dg = dg + di
		dh = dh + di
		g6 = g9
		goto dy
	}
	ha = 0
	goto dA
dw:
	hb = *(*int32)(unsafe.Add(a, uint32(l)))
	nz = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = nz + 1
	goto dx
c7:
	hc = *(*int32)(unsafe.Add(a, uint32(l)))
	nI = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = nI + 1
	goto c8
al:
	bL = 0
	goto cW
ao:
	m.StepsLeft = b - 1
	v = Fn1798(m, k, aF)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if do == 0 {
		aO = X
		goto I
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	n3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hn)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(n3)>>(uint(hn)%32))&1 == 0 {
		aO = X
		goto I
	}
	if do != 1 {
		goto dB
	}
dC:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if n5 == 10 {
		goto dD
	}
	m.StepsLeft = b - 1
	bb = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bb))) = 111669149698
	vk = *(*int64)(unsafe.Add(a, uint32(j)))
	n8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = n8
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = vk
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
dE:
	ht = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ht == 0 {
		goto dF
	}
	dq = ht
dG:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ob = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(dr+(ob|dq)<<2)))
	if hu == -1 {
		goto aB
	}
	ds = hu + dr
	hv = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	if hv == v {
		du = ds
		goto aC
	}
	bM = ds
	bN = hv
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if base.B2i32(bN == 0)|base.B2i32(oc != dq) != 0 {
		goto aD
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	od = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if hw != od {
		goto aD
	}
	m.StepsLeft = b - 1
	oe = Fn18572(m, bN+16, v+16, hw)
	a = m.M
	b = m.StepsLeft
	if oe == 0 {
		du = bM
		goto aC
	}
aD:
	hx = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if hx == -1 {
		goto aB
	}
	dt = hx + dr
	hy = *(*int32)(unsafe.Add(a, uint32(dt)+20))
	if hy != v {
		bM = dt
		bN = hy
		goto dH
	}
	du = dt
aC:
	bc = du
dI:
	if bc != 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	oj = Fn4574(m, d, v, j)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
dK:
	aO = X + 1
I:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ol&64 != 0 {
		aG = aO
		goto o
	}
	om = *(*int32)(unsafe.Add(a, uint32(v)))
	hz = om - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = hz
	if hz != 0 {
		aG = aO
		goto o
	}
	m.StepsLeft = b - 1
	Fn4966(m, v)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	aG = aO
	goto o
cX:
	hl = *(*int32)(unsafe.Add(a, uint32(j)))
	nY = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = nY + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(j)))
	hm = nZ
	goto cY
dB:
	dp = v + 17
	ho = do - 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	n4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hp)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(n4)>>(uint(hp)%32))&1 == 0 {
		aO = X
		goto I
	}
	hq = 1
	hr = ho - hq
	if hr != 0 {
		dp = dp + hq
		ho = hr
		goto dL
	}
	goto dC
dD:
	hs = *(*int32)(unsafe.Add(a, uint32(j)))
	n6 = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = n6 + 1
	goto dE
dF:
	m.StepsLeft = b - 1
	n9 = Fn4520(m, v)
	a = m.M
	b = m.StepsLeft
	oa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dq = oa
	goto dG
aB:
	bc = 0
	goto dI
dJ:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if of == 12 {
		goto dM
	}
	bO = bc
dN:
	m.StepsLeft = b - 1
	Fn4682(m, bO)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bO))) = oi
	goto dK
dM:
	og = *(*int32)(unsafe.Add(a, uint32(bc)))
	bO = og
	goto dN
x:
	m.StepsLeft = b - 1
	w = Fn1798(m, k, y)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if dH == 0 {
		aR = F
		goto J
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	oO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hU)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(oO)>>(uint(hU)%32))&1 == 0 {
		aR = F
		goto J
	}
	if dH != 1 {
		goto dO
	}
dP:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oQ == 10 {
		goto dQ
	}
	m.StepsLeft = b - 1
	be = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(be))) = 111669149698
	vn = *(*int64)(unsafe.Add(a, uint32(e)))
	oT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = oT
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = vn
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = be
dR:
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if h0 == 0 {
		goto dS
	}
	dJ = h0
dT:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(dK+(oW|dJ)<<2)))
	if h1 == -1 {
		goto aE
	}
	dL = h1 + dK
	h2 = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if h2 == w {
		dN = dL
		goto aF
	}
	bS = dL
	bT = h2
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if base.B2i32(bT == 0)|base.B2i32(oX != dJ) != 0 {
		goto aG
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	oY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if h3 != oY {
		goto aG
	}
	m.StepsLeft = b - 1
	oZ = Fn18572(m, bT+16, w+16, h3)
	a = m.M
	b = m.StepsLeft
	if oZ == 0 {
		dN = bS
		goto aF
	}
aG:
	h4 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if h4 == -1 {
		goto aE
	}
	dM = h4 + dK
	h5 = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if h5 != w {
		bS = dM
		bT = h5
		goto dU
	}
	dN = dM
aF:
	bf = dN
dV:
	if bf != 0 {
		goto dW
	}
	m.StepsLeft = b - 1
	o4 = Fn4574(m, d, w, e)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
dX:
	aR = F + 1
J:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if o6&64 != 0 {
		Y = aR
		goto f
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(w)))
	h6 = o7 - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = h6
	if h6 != 0 {
		Y = aR
		goto f
	}
	m.StepsLeft = b - 1
	Fn4966(m, w)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	Y = aR
	goto f
ai:
	bR = 0
	goto cL
cM:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+8)))
	if ow != 12 {
		goto x
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bR)))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+8)))
	if ox != 0 {
		goto x
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oy == 10 {
		goto dY
	}
	m.StepsLeft = b - 1
	aP = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aP))) = 111669149698
	vl = *(*int64)(unsafe.Add(a, uint32(e)))
	oC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = oC
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = vl
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	hI = aP
dZ:
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dz))) = hI
	goto cT
dY:
	hH = *(*int32)(unsafe.Add(a, uint32(e)))
	oz = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = oz + 1
	oA = *(*int32)(unsafe.Add(a, uint32(e)))
	hI = oA
	goto dZ
cN:
	dA = y + 17
	hK = aQ - 1
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	oE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hL)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oE)>>(uint(hL)%32))&1 == 0 {
		Y = F
		goto f
	}
	hM = 1
	hN = hK - hM
	if hN != 0 {
		dA = dA + hM
		hK = hN
		goto d0
	}
	goto cO
cP:
	hO = 16
	dC = 0
	if aQ == dC {
		dG = dC
		goto aH
	}
	dD = y + hO
	dE = dB + hO
	hP = aQ
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if hQ == hR {
		goto d2
	}
	dG = hQ - hR
aH:
	if dG == 0 {
		goto x
	}
	goto cQ
d2:
	dF = 1
	hS = hP - dF
	if hS != 0 {
		dD = dD + dF
		dE = dE + dF
		hP = hS
		goto d1
	}
	dG = dC
	goto aH
cR:
	hT = *(*int32)(unsafe.Add(a, uint32(e)))
	oI = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = oI + 1
	goto cS
dO:
	dI = w + 17
	hV = dH - 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	oP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hW)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oP)>>(uint(hW)%32))&1 == 0 {
		aR = F
		goto J
	}
	hX = 1
	hY = hV - hX
	if hY != 0 {
		dI = dI + hX
		hV = hY
		goto d3
	}
	goto dP
dQ:
	hZ = *(*int32)(unsafe.Add(a, uint32(e)))
	oR = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = oR + 1
	goto dR
dS:
	m.StepsLeft = b - 1
	oU = Fn4520(m, w)
	a = m.M
	b = m.StepsLeft
	oV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dJ = oV
	goto dT
aE:
	bf = 0
	goto dV
dW:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if o0 == 12 {
		goto d4
	}
	bU = bf
d5:
	m.StepsLeft = b - 1
	Fn4682(m, bU)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bU))) = o3
	goto dX
d4:
	o1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	bU = o1
	goto d5
cn:
	pb = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = pb + 1
	goto co
b:
	m.StepsLeft = b - 1
	Fn4682(m, q+16)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	V = s
	af = t
	ag = q
	goto c
t:
	s = l1
	t = 0
	q = c
	goto b
k:
	s = l1
	t = -1
	q = c
	goto b
cp:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if s4&4 != 0 {
		goto t
	}
	kU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = kU
	at = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == kU+s5*24 {
		s = l1
		t = at
		q = c
		goto b
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if s6 == 0 {
		aK = at
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if H == 0 {
		aK = at
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aZ == 0 {
		aK = at
		goto m
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	s7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kV)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(s7)>>(uint(kV)%32))&1 == 0 {
		aK = at
		goto m
	}
	if aZ != 1 {
		goto d7
	}
d8:
	s9 = *(*int32)(unsafe.Add(a, _consts[3]))
	fl = *(*int32)(unsafe.Add(a, uint32(s9)+88))
	if fl != H {
		goto d9
	}
ea:
	k5 = 0
	m.StepsLeft = b - 1
	Fn4505(m, k5, 8487766, k5)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto k
ct:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if sn&4 != 0 {
		goto t
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	so = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = kt
	ac = 0
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == kt+so*24 {
		s = l1
		t = ac
		q = c
		goto b
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if sp == 0 {
		aJ = ac
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aI == 0 {
		aJ = ac
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	sq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(e6+(ku|sq)<<2)))
	if kv == -1 {
		goto aI
	}
	e7 = kv + e6
	kw = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	if kw == aI {
		e9 = e7
		goto aJ
	}
	cn = e7
	co = kw
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sr = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if base.B2i32(co == 0)|base.B2i32(sr != ku) != 0 {
		goto aK
	}
	kx = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if kx != ss {
		goto aK
	}
	m.StepsLeft = b - 1
	st = Fn18572(m, co+16, aI+16, kx)
	a = m.M
	b = m.StepsLeft
	if st == 0 {
		e9 = cn
		goto aJ
	}
aK:
	ky = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if ky == -1 {
		goto aI
	}
	e8 = ky + e6
	kz = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	if kz != aI {
		cn = e8
		co = kz
		goto ec
	}
	e9 = e8
aJ:
	cp = e9
ed:
	if cp == 0 {
		aJ = ac
		goto q
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+8)))
	if su != 12 {
		goto aL
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cp)))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+8)))
	if sv != 0 {
		goto aL
	}
	kA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if kA&65280 == 0 {
		cq = N
		goto aM
	}
	if kA&255 == 10 {
		goto ee
	}
	fb = N
ef:
	kD = *(*int32)(unsafe.Add(a, uint32(fb)))
	sx = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = sx + 1
	cq = fb
aM:
	vu = *(*int64)(unsafe.Add(a, uint32(cq)))
	sy = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = sy
	*(*int64)(unsafe.Add(a, uint32(fa))) = vu
	aJ = ac + 1
q:
	N = N + 24
	ac = aJ
	goto eb
cq:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if rv&4 != 0 {
		goto t
	}
	jR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	rw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = jR
	G = 0
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == jR+rw*24 {
		s = l1
		t = G
		q = c
		goto b
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if rx == 0 {
		ab = G
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if A == 0 {
		ab = G
		goto g
	}
	ry = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ry == 0 {
		ab = G
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(eL+(jS|rz)<<2)))
	if jT == -1 {
		goto aN
	}
	eM = jT + eL
	jU = *(*int32)(unsafe.Add(a, uint32(eM)+20))
	if jU == A {
		eO = eM
		goto aO
	}
	ce = eM
	cf = jU
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if base.B2i32(cf == 0)|base.B2i32(rA != jS) != 0 {
		goto aP
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	rB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if jV != rB {
		goto aP
	}
	m.StepsLeft = b - 1
	rC = Fn18572(m, cf+16, A+16, jV)
	a = m.M
	b = m.StepsLeft
	if rC == 0 {
		eO = ce
		goto aO
	}
aP:
	jW = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if jW == -1 {
		goto aN
	}
	eN = jW + eL
	jX = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	if jX != A {
		ce = eN
		cf = jX
		goto eh
	}
	eO = eN
aO:
	cg = eO
ei:
	if cg != 0 {
		goto ej
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aW == 0 {
		ab = G
		goto g
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	rI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j2)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(rI)>>(uint(j2)%32))&1 == 0 {
		ab = G
		goto g
	}
	if aW != 1 {
		goto ek
	}
el:
	rK = *(*int32)(unsafe.Add(a, _consts[3]))
	eS = *(*int32)(unsafe.Add(a, uint32(rK)+88))
	if A == eS {
		goto y
	}
	rL = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	if rL == aW {
		goto em
	}
en:
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if rM == 10 {
		goto eo
	}
	ci = x
ep:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+9)))
	if rO != 0 {
		goto eq
	}
er:
	m.StepsLeft = b - 1
	rQ = Fn4574(m, d, A, ci)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
es:
	ab = G + 1
g:
	x = x + 24
	G = ab
	goto eg
cr:
	qN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jv = 0
	ap = qO
	az = jv
	b9 = jv
	eB = qN
	jw = ah
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 0 {
		s = l1
		t = az
		q = c
		goto b
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if qP&4 != 0 {
		goto eu
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	qR = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	jx = qR
	jy = b9
	bj = qQ
	jz = ap + 24
ev:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if qS == 0 {
		bm = az
		goto z
	}
	if bj != 0 {
		goto ew
	}
	m.StepsLeft = b - 1
	bk = Fn4701(m, jx)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eC = Fn1798(m, k, bk)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	if qY&64 != 0 {
		g = eC
		goto K
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	jA = qZ - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jA
	if jA != 0 {
		g = eC
		goto K
	}
	m.StepsLeft = b - 1
	Fn4966(m, bk)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	g = eC
K:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eD == 0 {
		aV = az
		goto L
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	q1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jB)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(q1)>>(uint(jB)%32))&1 == 0 {
		aV = az
		goto L
	}
	if eD != 1 {
		goto ex
	}
ey:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if q3 == 10 {
		goto ez
	}
	aq = ap
eA:
	jG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jG == 0 {
		goto eB
	}
	eF = jG
eC:
	eG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(eG+(q7|eF)<<2)))
	if jH == -1 {
		goto aQ
	}
	eH = jH + eG
	jI = *(*int32)(unsafe.Add(a, uint32(eH)+20))
	if jI == g {
		eJ = eH
		goto aR
	}
	ca = eH
	cb = jI
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if base.B2i32(cb == 0)|base.B2i32(q8 != eF) != 0 {
		goto aS
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	q9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if jJ != q9 {
		goto aS
	}
	m.StepsLeft = b - 1
	ra = Fn18572(m, cb+16, g+16, jJ)
	a = m.M
	b = m.StepsLeft
	if ra == 0 {
		eJ = ca
		goto aR
	}
aS:
	jK = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if jK == -1 {
		goto aQ
	}
	eI = jK + eG
	jL = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	if jL != g {
		ca = eI
		cb = jL
		goto eD
	}
	eJ = eI
aR:
	bl = eJ
eE:
	if bl != 0 {
		goto eF
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if rj != 0 {
		goto eG
	}
eH:
	m.StepsLeft = b - 1
	rl = Fn4574(m, d, g, aq)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
eI:
	aV = az + 1
L:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if rs&64 != 0 {
		bm = aV
		goto z
	}
	rt = *(*int32)(unsafe.Add(a, uint32(g)))
	jQ = rt - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = jQ
	if jQ != 0 {
		bm = aV
		goto z
	}
	m.StepsLeft = b - 1
	Fn4966(m, g)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	bm = aV
z:
	ap = jz
	az = bm
	b9 = jy
	eB = eB - 1
	jw = bj
	goto et
cs:
	pV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	pW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iW = 0
	al = pW
	aa = iW
	b4 = iW
	iX = ah
	eg = pV
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg == 0 {
		s = l1
		t = aa
		q = c
		goto b
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if pX&4 != 0 {
		goto eK
	}
	pY = *(*int32)(unsafe.Add(a, uint32(al)+20))
	pZ = *(*int32)(unsafe.Add(a, uint32(al)+16))
	iY = pZ
	iZ = b4
	z = pY
	i0 = al + 24
eL:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if p0 == 0 {
		ay = aa
		goto n
	}
	if z != 0 {
		goto eM
	}
	m.StepsLeft = b - 1
	bh = Fn4701(m, iY)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn1798(m, k, bh)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if qe&64 != 0 {
		goto aT
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bh)))
	jf = qf - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jf
	if jf != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn4966(m, bh)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
aT:
	eq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if eq == 0 {
		goto M
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	qh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jg)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(qh)>>(uint(jg)%32))&1 == 0 {
		goto M
	}
	if eq == 1 {
		i = an
		goto u
	}
	er = 0
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(er+an+17))))
	qi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jh)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qi)>>(uint(jh)%32))&1 == 0 {
		goto M
	}
	ji = er + 1
	if ji != eq-1 {
		er = ji
		goto eN
	}
	i = an
u:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if ql == 10 {
		goto eO
	}
	ao = al
eP:
	jk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jk == 0 {
		goto eQ
	}
	es = jk
eR:
	et = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(et+(qp|es)<<2)))
	if jl == -1 {
		goto aU
	}
	eu = jl + et
	jm = *(*int32)(unsafe.Add(a, uint32(eu)+20))
	if jm == i {
		ew = eu
		goto aV
	}
	b5 = eu
	b6 = jm
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if base.B2i32(b6 == 0)|base.B2i32(qq != es) != 0 {
		goto aW
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	qr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if jn != qr {
		goto aW
	}
	m.StepsLeft = b - 1
	qs = Fn18572(m, b6+16, i+16, jn)
	a = m.M
	b = m.StepsLeft
	if qs == 0 {
		ew = b5
		goto aV
	}
aW:
	jo = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if jo == -1 {
		goto aU
	}
	ev = jo + et
	jp = *(*int32)(unsafe.Add(a, uint32(ev)+20))
	if jp != i {
		b5 = ev
		b6 = jp
		goto eS
	}
	ew = ev
aV:
	bi = ew
eT:
	if bi != 0 {
		goto eU
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if qB != 0 {
		goto eV
	}
eW:
	m.StepsLeft = b - 1
	qD = Fn4574(m, d, i, ao)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
eX:
	ey = aa + 1
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if qK&64 != 0 {
		ay = ey
		goto n
	}
	qL = *(*int32)(unsafe.Add(a, uint32(i)))
	ju = qL - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ju
	if ju != 0 {
		ay = ey
		goto n
	}
	ez = i
	eA = ey
aX:
	m.StepsLeft = b - 1
	Fn4966(m, ez)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	ay = eA
n:
	al = i0
	aa = ay
	b4 = iZ
	iX = z
	eg = eg - 1
	goto eJ
cu:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if pd&4 != 0 {
		goto t
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = h8
	S = 0
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == h8+pe*24 {
		s = l1
		t = S
		q = c
		goto b
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if pf == 0 {
		ak = S
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if T == 0 {
		ak = S
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(dO+(h9|pg)<<2)))
	if ia == -1 {
		goto aY
	}
	dP = ia + dO
	ib = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	if ib == T {
		dR = dP
		goto aZ
	}
	bV = dP
	bW = ib
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if base.B2i32(bW == 0)|base.B2i32(ph != h9) != 0 {
		goto a0
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if ic != pi {
		goto a0
	}
	m.StepsLeft = b - 1
	pj = Fn18572(m, bW+16, T+16, ic)
	a = m.M
	b = m.StepsLeft
	if pj == 0 {
		dR = bV
		goto aZ
	}
a0:
	id = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if id == -1 {
		goto aY
	}
	dQ = id + dO
	ie = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	if ie != T {
		bV = dQ
		bW = ie
		goto eZ
	}
	dR = dQ
aZ:
	bg = dR
e0:
	if bg == 0 {
		ak = S
		goto h
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if ig == 12 {
		goto e1
	}
	ij = ig
	bX = bg
e2:
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if aH == 0 {
		ak = S
		goto h
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	pk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ik)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(pk)>>(uint(ik)%32))&1 == 0 {
		ak = S
		goto h
	}
	il = T + 16
	if aH == 1 {
		goto a1
	}
	dS = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(dS+(T+17)))))
	pl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(im)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pl)>>(uint(im)%32))&1 == 0 {
		ak = S
		goto h
	}
	in = dS + 1
	if aH-1 != in {
		dS = in
		goto e3
	}
	if aH != 7 {
		goto a1
	}
	dT = il
	dU = 8797371
	io = 7
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if ip == iq {
		goto e5
	}
	is = ip - iq
e6:
	if is == 0 {
		ak = S
		goto h
	}
a1:
	pm = *(*int32)(unsafe.Add(a, _consts[3]))
	dW = *(*int32)(unsafe.Add(a, uint32(pm)+88))
	if dW != T {
		goto e7
	}
e8:
	ix = 0
	m.StepsLeft = b - 1
	Fn4505(m, ix, 8487766, ix)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto k
h:
	ax = ax + 24
	S = ak
	goto eY
aY:
	bg = 0
	goto e0
e1:
	ih = *(*int32)(unsafe.Add(a, uint32(bg)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+8)))
	if ii == 0 {
		ak = S
		goto h
	}
	ij = ii
	bX = ih
	goto e2
e5:
	dV = 1
	ir = io - dV
	if ir != 0 {
		dT = dT + dV
		dU = dU + dV
		io = ir
		goto e4
	}
	is = 0
	goto e6
a2:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if pp == 10 {
		goto e9
	}
	aS = ax
fa:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+9)))
	if pr != 0 {
		goto fb
	}
	iz = ij
fc:
	if iz&255 == 10 {
		goto fd
	}
	bY = bX
fe:
	m.StepsLeft = b - 1
	Fn4683(m, bY)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	vo = *(*int64)(unsafe.Add(a, uint32(aS)))
	pw = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = pw
	*(*int64)(unsafe.Add(a, uint32(bY))) = vo
ff:
	py = *(*int32)(unsafe.Add(a, _consts[4]))
	if py != 0 {
		goto k
	}
	ak = S + 1
	goto h
e7:
	pn = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if aH != pn {
		goto a2
	}
	dX = 0
	if aH == dX {
		d1 = dX
		goto a3
	}
	dY = il
	dZ = dW + 16
	it = aH
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if iu == iv {
		goto fh
	}
	d1 = iu - iv
a3:
	if d1 != 0 {
		goto a2
	}
	goto e8
fh:
	d0 = 1
	iw = it - d0
	if iw != 0 {
		dY = dY + d0
		dZ = dZ + d0
		it = iw
		goto fg
	}
	d1 = dX
	goto a3
e9:
	pq = *(*int32)(unsafe.Add(a, uint32(ax)))
	aS = pq + 8
	goto fa
fi:
	m.StepsLeft = b - 1
	Fn786(m, d2, aS)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	goto ff
fb:
	iy = *(*int32)(unsafe.Add(a, uint32(aS)))
	ps = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = ps + 1
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+8)))
	iz = pt
	goto fc
fd:
	d2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	pu = *(*int32)(unsafe.Add(a, uint32(d2)+24))
	if pu != 0 {
		goto fi
	}
	bY = d2 + 8
	goto fe
cw:
	d3 = L + 17
	iC = aT - 1
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	pD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iD)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pD)>>(uint(iD)%32))&1 == 0 {
		Z = K
		goto e
	}
	iE = 1
	iF = iC - iE
	if iF != 0 {
		d3 = d3 + iE
		iC = iF
		goto fj
	}
	goto cx
cy:
	iG = 16
	d5 = 0
	if aT == d5 {
		d9 = d5
		goto a4
	}
	d6 = L + iG
	d7 = d4 + iG
	iH = aT
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if iI == iJ {
		goto fl
	}
	d9 = iI - iJ
a4:
	if d9 == 0 {
		Z = K
		goto e
	}
	goto cz
fl:
	d8 = 1
	iK = iH - d8
	if iK != 0 {
		d6 = d6 + d8
		d7 = d7 + d8
		iH = iK
		goto fk
	}
	d9 = d5
	goto a4
af:
	b1 = 0
	goto cB
cC:
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+8)))
	if pK != 12 {
		Z = K
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b1)))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+8)))
	if pL != 0 {
		Z = K
		goto e
	}
	iR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if iR&65280 == 0 {
		b2 = J
		goto a5
	}
	if iR&255 == 10 {
		goto fm
	}
	ef = J
fn:
	iU = *(*int32)(unsafe.Add(a, uint32(ef)))
	pN = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = pN + 1
	b2 = ef
a5:
	vp = *(*int64)(unsafe.Add(a, uint32(b2)))
	pO = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(ee)+8)) = pO
	*(*int64)(unsafe.Add(a, uint32(ee))) = vp
	goto cH
fm:
	iS = *(*int32)(unsafe.Add(a, uint32(J)))
	iT = iS + 8
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+17)))
	if pM == 0 {
		b2 = iT
		goto a5
	}
	ef = iT
	goto fn
cD:
	pQ = *(*int32)(unsafe.Add(a, uint32(J)))
	b3 = pQ + 8
	goto cE
cF:
	iV = *(*int32)(unsafe.Add(a, uint32(b3)))
	pS = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = pS + 1
	goto cG
eK:
	iY = b4
	iZ = b4 + 1
	z = iX
	i0 = al + 16
	goto eL
eM:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aU == 0 {
		goto A
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	p1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i1)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(p1)>>(uint(i1)%32))&1 == 0 {
		goto A
	}
	if aU != 1 {
		goto fo
	}
fp:
	p3 = *(*int32)(unsafe.Add(a, _consts[3]))
	ei = *(*int32)(unsafe.Add(a, uint32(p3)+88))
	if z == ei {
		goto A
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if aU != p4 {
		goto a6
	}
	i6 = 16
	ej = 0
	if aU == ej {
		en = ej
		goto a7
	}
	ek = z + i6
	el = ei + i6
	i7 = aU
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if i8 == i9 {
		goto fr
	}
	en = i8 - i9
a7:
	if en != 0 {
		goto a6
	}
A:
	m.StepsLeft = b - 1
	am = Fn1798(m, k, z)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if eo == 0 {
		goto N
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	p6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jb)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(p6)>>(uint(jb)%32))&1 == 0 {
		goto N
	}
	if eo == 1 {
		i = am
		goto u
	}
	ep = 0
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ep+am+17))))
	p7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jc)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(p7)>>(uint(jc)%32))&1 == 0 {
		goto N
	}
	jd = ep + 1
	if eo-1 != jd {
		ep = jd
		goto fs
	}
	i = am
	goto u
a6:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if qa&64 != 0 {
		i = z
		goto u
	}
	qb = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = qb + 1
	i = z
	goto u
fo:
	eh = z + 17
	i2 = aU - 1
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	p2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i3)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(p2)>>(uint(i3)%32))&1 == 0 {
		goto A
	}
	i4 = 1
	i5 = i2 - i4
	if i5 != 0 {
		eh = eh + i4
		i2 = i5
		goto ft
	}
	goto fp
fr:
	em = 1
	ja = i7 - em
	if ja != 0 {
		ek = ek + em
		el = el + em
		i7 = ja
		goto fq
	}
	en = ej
	goto a7
N:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if p8&64 != 0 {
		ay = aa
		goto n
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(am)))
	je = p9 - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = je
	if je == 0 {
		ez = am
		eA = aa
		goto aX
	}
	ay = aa
	goto n
M:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if qj&64 != 0 {
		ay = aa
		goto n
	}
	qk = *(*int32)(unsafe.Add(a, uint32(an)))
	jj = qk - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = jj
	if jj == 0 {
		ez = an
		eA = aa
		goto aX
	}
	ay = aa
	goto n
eO:
	qm = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = qm + 8
	goto eP
a8:
	qG = *(*int32)(unsafe.Add(a, _consts[4]))
	if qG == 0 {
		goto eX
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if qH&64 != 0 {
		goto k
	}
	js = -1
	qI = *(*int32)(unsafe.Add(a, uint32(i)))
	jt = qI - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = jt
	if jt != 0 {
		s = l1
		t = js
		q = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	s = l1
	t = js
	q = c
	goto b
fu:
	m.StepsLeft = b - 1
	Fn786(m, ex, ao)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	goto a8
eQ:
	m.StepsLeft = b - 1
	qn = Fn4520(m, i)
	a = m.M
	b = m.StepsLeft
	qo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	es = qo
	goto eR
aU:
	bi = 0
	goto eT
eU:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+8)))
	if qt == 12 {
		goto fv
	}
	b7 = bi
fw:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if qv != 0 {
		goto fx
	}
fy:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+8)))
	if qx == 10 {
		goto fz
	}
	b8 = b7
fA:
	m.StepsLeft = b - 1
	Fn4683(m, b8)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	vq = *(*int64)(unsafe.Add(a, uint32(ao)))
	qA = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = qA
	*(*int64)(unsafe.Add(a, uint32(b8))) = vq
	goto a8
fv:
	qu = *(*int32)(unsafe.Add(a, uint32(bi)))
	b7 = qu
	goto fw
fx:
	jq = *(*int32)(unsafe.Add(a, uint32(ao)))
	qw = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = qw + 1
	goto fy
fz:
	ex = *(*int32)(unsafe.Add(a, uint32(b7)))
	qy = *(*int32)(unsafe.Add(a, uint32(ex)+24))
	if qy != 0 {
		goto fu
	}
	b8 = ex + 8
	goto fA
eV:
	jr = *(*int32)(unsafe.Add(a, uint32(ao)))
	qC = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = qC + 1
	goto eW
eu:
	jx = b9
	jy = b9 + 1
	bj = jw
	jz = ap + 16
	goto ev
ew:
	qT = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if qT == 0 {
		bm = az
		goto z
	}
	m.StepsLeft = b - 1
	qU = Fn1798(m, k, bj)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	g = qU
	goto K
ex:
	eE = g + 17
	jC = eD - 1
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	q2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jD)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(q2)>>(uint(jD)%32))&1 == 0 {
		aV = az
		goto L
	}
	jE = 1
	jF = jC - jE
	if jF != 0 {
		eE = eE + jE
		jC = jF
		goto fB
	}
	goto ey
ez:
	q4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = q4 + 8
	goto eA
a9:
	ro = *(*int32)(unsafe.Add(a, _consts[4]))
	if ro == 0 {
		goto eI
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if rp&64 != 0 {
		goto k
	}
	jO = -1
	rq = *(*int32)(unsafe.Add(a, uint32(g)))
	jP = rq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = jP
	if jP != 0 {
		s = l1
		t = jO
		q = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, g)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	s = l1
	t = jO
	q = c
	goto b
fC:
	m.StepsLeft = b - 1
	Fn786(m, eK, aq)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto a9
eB:
	m.StepsLeft = b - 1
	q5 = Fn4520(m, g)
	a = m.M
	b = m.StepsLeft
	q6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eF = q6
	goto eC
aQ:
	bl = 0
	goto eE
eF:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if rb == 12 {
		goto fD
	}
	cc = bl
fE:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if rd != 0 {
		goto fF
	}
fG:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+8)))
	if rf == 10 {
		goto fH
	}
	cd = cc
fI:
	m.StepsLeft = b - 1
	Fn4683(m, cd)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	vr = *(*int64)(unsafe.Add(a, uint32(aq)))
	ri = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ri
	*(*int64)(unsafe.Add(a, uint32(cd))) = vr
	goto a9
fD:
	rc = *(*int32)(unsafe.Add(a, uint32(bl)))
	cc = rc
	goto fE
fF:
	jM = *(*int32)(unsafe.Add(a, uint32(aq)))
	re = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = re + 1
	goto fG
fH:
	eK = *(*int32)(unsafe.Add(a, uint32(cc)))
	rg = *(*int32)(unsafe.Add(a, uint32(eK)+24))
	if rg != 0 {
		goto fC
	}
	cd = eK + 8
	goto fI
eG:
	jN = *(*int32)(unsafe.Add(a, uint32(aq)))
	rk = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = rk + 1
	goto eH
y:
	m.StepsLeft = b - 1
	n = Fn1798(m, k, A)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if eY == 0 {
		aX = G
		goto O
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	rT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kd)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(rT)>>(uint(kd)%32))&1 == 0 {
		aX = G
		goto O
	}
	if eY != 1 {
		goto fJ
	}
fK:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if rV == 10 {
		goto fL
	}
	ar = x
fM:
	ki = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ki == 0 {
		goto fN
	}
	e0 = ki
fO:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	rZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(e1+(rZ|e0)<<2)))
	if kj == -1 {
		goto ba
	}
	e2 = kj + e1
	kk = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	if kk == n {
		e4 = e2
		goto bb
	}
	cj = e2
	ck = kk
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if base.B2i32(ck == 0)|base.B2i32(r0 != e0) != 0 {
		goto bc
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	r1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if kl != r1 {
		goto bc
	}
	m.StepsLeft = b - 1
	r2 = Fn18572(m, ck+16, n+16, kl)
	a = m.M
	b = m.StepsLeft
	if r2 == 0 {
		e4 = cj
		goto bb
	}
bc:
	km = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if km == -1 {
		goto ba
	}
	e3 = km + e1
	kn = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	if kn != n {
		cj = e3
		ck = kn
		goto fP
	}
	e4 = e3
bb:
	bn = e4
fQ:
	if bn != 0 {
		goto fR
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	if sb != 0 {
		goto fS
	}
fT:
	m.StepsLeft = b - 1
	sd = Fn4574(m, d, n, ar)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
fU:
	aX = G + 1
O:
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if sk&64 != 0 {
		ab = aX
		goto g
	}
	sl = *(*int32)(unsafe.Add(a, uint32(n)))
	ks = sl - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ks
	if ks != 0 {
		ab = aX
		goto g
	}
	m.StepsLeft = b - 1
	Fn4966(m, n)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	ab = aX
	goto g
aN:
	cg = 0
	goto ei
ej:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+8)))
	if rD != 12 {
		goto y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cg)))
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+8)))
	if rE != 0 {
		goto y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jY&65280 == 0 {
		ch = x
		goto bd
	}
	if jY&255 == 10 {
		goto fV
	}
	eQ = x
fW:
	j1 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	rG = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = rG + 1
	ch = eQ
bd:
	vs = *(*int64)(unsafe.Add(a, uint32(ch)))
	rH = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = rH
	*(*int64)(unsafe.Add(a, uint32(eP))) = vs
	goto es
fV:
	jZ = *(*int32)(unsafe.Add(a, uint32(x)))
	j0 = jZ + 8
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+17)))
	if rF == 0 {
		ch = j0
		goto bd
	}
	eQ = j0
	goto fW
ek:
	eR = A + 17
	j3 = aW - 1
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	rJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j4)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rJ)>>(uint(j4)%32))&1 == 0 {
		ab = G
		goto g
	}
	j5 = 1
	j6 = j3 - j5
	if j6 != 0 {
		eR = eR + j5
		j3 = j6
		goto fX
	}
	goto el
em:
	j7 = 16
	eT = 0
	if aW == eT {
		eX = eT
		goto be
	}
	eU = A + j7
	eV = eS + j7
	j8 = aW
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if j9 == ka {
		goto fZ
	}
	eX = j9 - ka
be:
	if eX == 0 {
		goto y
	}
	goto en
fZ:
	eW = 1
	kb = j8 - eW
	if kb != 0 {
		eU = eU + eW
		eV = eV + eW
		j8 = kb
		goto fY
	}
	eX = eT
	goto be
eo:
	rN = *(*int32)(unsafe.Add(a, uint32(x)))
	ci = rN + 8
	goto ep
eq:
	kc = *(*int32)(unsafe.Add(a, uint32(ci)))
	rP = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = rP + 1
	goto er
fJ:
	eZ = n + 17
	ke = eY - 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	rU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kf)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rU)>>(uint(kf)%32))&1 == 0 {
		aX = G
		goto O
	}
	kg = 1
	kh = ke - kg
	if kh != 0 {
		eZ = eZ + kg
		ke = kh
		goto f0
	}
	goto fK
fL:
	rW = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = rW + 8
	goto fM
bf:
	sg = *(*int32)(unsafe.Add(a, _consts[4]))
	if sg == 0 {
		goto fU
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if sh&64 != 0 {
		goto k
	}
	kq = -1
	si = *(*int32)(unsafe.Add(a, uint32(n)))
	kr = si - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = kr
	if kr != 0 {
		s = l1
		t = kq
		q = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, n)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	s = l1
	t = kq
	q = c
	goto b
f1:
	m.StepsLeft = b - 1
	Fn786(m, e5, ar)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	goto bf
fN:
	m.StepsLeft = b - 1
	rX = Fn4520(m, n)
	a = m.M
	b = m.StepsLeft
	rY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	e0 = rY
	goto fO
ba:
	bn = 0
	goto fQ
fR:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if r3 == 12 {
		goto f2
	}
	cl = bn
f3:
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	if r5 != 0 {
		goto f4
	}
f5:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	if r7 == 10 {
		goto f6
	}
	cm = cl
f7:
	m.StepsLeft = b - 1
	Fn4683(m, cm)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	vt = *(*int64)(unsafe.Add(a, uint32(ar)))
	sa = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = sa
	*(*int64)(unsafe.Add(a, uint32(cm))) = vt
	goto bf
f2:
	r4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	cl = r4
	goto f3
f4:
	ko = *(*int32)(unsafe.Add(a, uint32(ar)))
	r6 = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = r6 + 1
	goto f5
f6:
	e5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	r8 = *(*int32)(unsafe.Add(a, uint32(e5)+24))
	if r8 != 0 {
		goto f1
	}
	cm = e5 + 8
	goto f7
fS:
	kp = *(*int32)(unsafe.Add(a, uint32(ar)))
	sc = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = sc + 1
	goto fT
aI:
	cp = 0
	goto ed
aL:
	m.StepsLeft = b - 1
	o = Fn1798(m, k, aI)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fc == 0 {
		aY = ac
		goto P
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	sA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kE)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(sA)>>(uint(kE)%32))&1 == 0 {
		aY = ac
		goto P
	}
	if fc != 1 {
		goto f8
	}
f9:
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if sC == 10 {
		goto ga
	}
	as = N
gb:
	kJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if kJ == 0 {
		goto gc
	}
	fe = kJ
gd:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+16))
	sG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(ff+(sG|fe)<<2)))
	if kK == -1 {
		goto bg
	}
	fg = kK + ff
	kL = *(*int32)(unsafe.Add(a, uint32(fg)+20))
	if kL == o {
		fi = fg
		goto bh
	}
	cr = fg
	cs = kL
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sH = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	if base.B2i32(cs == 0)|base.B2i32(sH != fe) != 0 {
		goto bi
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	sI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kM != sI {
		goto bi
	}
	m.StepsLeft = b - 1
	sJ = Fn18572(m, cs+16, o+16, kM)
	a = m.M
	b = m.StepsLeft
	if sJ == 0 {
		fi = cr
		goto bh
	}
bi:
	kN = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if kN == -1 {
		goto bg
	}
	fh = kN + ff
	kO = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if kO != o {
		cr = fh
		cs = kO
		goto ge
	}
	fi = fh
bh:
	bo = fi
gf:
	if bo != 0 {
		goto gg
	}
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if sS != 0 {
		goto gh
	}
gi:
	m.StepsLeft = b - 1
	sU = Fn4574(m, d, o, as)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
gj:
	aY = ac + 1
P:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if s1&64 != 0 {
		aJ = aY
		goto q
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(o)))
	kT = s2 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = kT
	if kT != 0 {
		aJ = aY
		goto q
	}
	m.StepsLeft = b - 1
	Fn4966(m, o)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	aJ = aY
	goto q
ee:
	kB = *(*int32)(unsafe.Add(a, uint32(N)))
	kC = kB + 8
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(kB)+17)))
	if sw == 0 {
		cq = kC
		goto aM
	}
	fb = kC
	goto ef
f8:
	fd = o + 17
	kF = fc - 1
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	sB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kG)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(sB)>>(uint(kG)%32))&1 == 0 {
		aY = ac
		goto P
	}
	kH = 1
	kI = kF - kH
	if kI != 0 {
		fd = fd + kH
		kF = kI
		goto gk
	}
	goto f9
ga:
	sD = *(*int32)(unsafe.Add(a, uint32(N)))
	as = sD + 8
	goto gb
bj:
	sX = *(*int32)(unsafe.Add(a, _consts[4]))
	if sX == 0 {
		goto gj
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if sY&64 != 0 {
		goto k
	}
	kR = -1
	sZ = *(*int32)(unsafe.Add(a, uint32(o)))
	kS = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = kS
	if kS != 0 {
		s = l1
		t = kR
		q = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, o)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	s = l1
	t = kR
	q = c
	goto b
gl:
	m.StepsLeft = b - 1
	Fn786(m, fj, as)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	goto bj
gc:
	m.StepsLeft = b - 1
	sE = Fn4520(m, o)
	a = m.M
	b = m.StepsLeft
	sF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fe = sF
	goto gd
bg:
	bo = 0
	goto gf
gg:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if sK == 12 {
		goto gm
	}
	ct = bo
gn:
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if sM != 0 {
		goto gp
	}
gq:
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+8)))
	if sO == 10 {
		goto gr
	}
	cu = ct
gs:
	m.StepsLeft = b - 1
	Fn4683(m, cu)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	vv = *(*int64)(unsafe.Add(a, uint32(as)))
	sR = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = sR
	*(*int64)(unsafe.Add(a, uint32(cu))) = vv
	goto bj
gm:
	sL = *(*int32)(unsafe.Add(a, uint32(bo)))
	ct = sL
	goto gn
gp:
	kP = *(*int32)(unsafe.Add(a, uint32(as)))
	sN = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = sN + 1
	goto gq
gr:
	fj = *(*int32)(unsafe.Add(a, uint32(ct)))
	sP = *(*int32)(unsafe.Add(a, uint32(fj)+24))
	if sP != 0 {
		goto gl
	}
	cu = fj + 8
	goto gs
gh:
	kQ = *(*int32)(unsafe.Add(a, uint32(as)))
	sT = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = sT + 1
	goto gi
m:
	U = U + 24
	at = aK
	goto d6
d7:
	fk = H + 17
	kW = aZ - 1
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	s8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kX)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(s8)>>(uint(kX)%32))&1 == 0 {
		aK = at
		goto m
	}
	kY = 1
	kZ = kW - kY
	if kZ != 0 {
		fk = fk + kY
		kW = kZ
		goto gt
	}
	goto d8
bk:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	tc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(fr+(k6|tc)<<2)))
	if k7 == -1 {
		goto bl
	}
	fs = k7 + fr
	k8 = *(*int32)(unsafe.Add(a, uint32(fs)+20))
	if k8 == H {
		fu = fs
		goto bm
	}
	cv = fs
	cw = k8
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	if base.B2i32(cw == 0)|base.B2i32(td != k6) != 0 {
		goto bn
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	te = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if k9 != te {
		goto bn
	}
	m.StepsLeft = b - 1
	tf = Fn18572(m, cw+16, H+16, k9)
	a = m.M
	b = m.StepsLeft
	if tf == 0 {
		fu = cv
		goto bm
	}
bn:
	la = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if la == -1 {
		goto bl
	}
	ft = la + fr
	lb = *(*int32)(unsafe.Add(a, uint32(ft)+20))
	if lb != H {
		cv = ft
		cw = lb
		goto gu
	}
	fu = ft
bm:
	bp = fu
gv:
	if bp != 0 {
		goto gw
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if tr == 10 {
		goto gx
	}
	cz = U
gy:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+9)))
	if tt != 0 {
		goto gz
	}
gA:
	m.StepsLeft = b - 1
	tv = Fn4574(m, d, H, cz)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
gB:
	aK = at + 1
	goto m
d9:
	k0 = H + 16
	ta = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	if aZ != ta {
		goto bk
	}
	fm = 0
	if aZ == fm {
		fq = fm
		goto bo
	}
	fn = k0
	fo = fl + 16
	k1 = aZ
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if k2 == k3 {
		goto gD
	}
	fq = k2 - k3
bo:
	if fq != 0 {
		goto bk
	}
	goto ea
gD:
	fp = 1
	k4 = k1 - fp
	if k4 != 0 {
		fn = fn + fp
		fo = fo + fp
		k1 = k4
		goto gC
	}
	fq = fm
	goto bo
bp:
	ty = *(*int32)(unsafe.Add(a, _consts[4]))
	if ty != 0 {
		goto k
	}
	goto gB
gE:
	m.StepsLeft = b - 1
	Fn786(m, fy, a0)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	goto bp
bl:
	bp = 0
	goto gv
gw:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if tg == 12 {
		goto gF
	}
	cx = bp
gG:
	ti = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ti == 7 {
		goto gH
	}
gI:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if tj == 10 {
		goto gJ
	}
	a0 = U
gK:
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+9)))
	if tl != 0 {
		goto gL
	}
gM:
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+8)))
	if tn == 10 {
		goto gN
	}
	cy = cx
gO:
	m.StepsLeft = b - 1
	Fn4683(m, cy)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	vw = *(*int64)(unsafe.Add(a, uint32(a0)))
	tq = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = tq
	*(*int64)(unsafe.Add(a, uint32(cy))) = vw
	goto bp
gF:
	th = *(*int32)(unsafe.Add(a, uint32(bp)))
	cx = th
	goto gG
gH:
	fv = k0
	fw = 8797371
	lc = 7
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if ld == le {
		goto gQ
	}
	lg = ld - le
gR:
	if lg == 0 {
		aK = at
		goto m
	}
	goto gI
gQ:
	fx = 1
	lf = lc - fx
	if lf != 0 {
		fv = fv + fx
		fw = fw + fx
		lc = lf
		goto gP
	}
	lg = 0
	goto gR
gJ:
	tk = *(*int32)(unsafe.Add(a, uint32(U)))
	a0 = tk + 8
	goto gK
gL:
	lh = *(*int32)(unsafe.Add(a, uint32(a0)))
	tm = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = tm + 1
	goto gM
gN:
	fy = *(*int32)(unsafe.Add(a, uint32(cx)))
	to = *(*int32)(unsafe.Add(a, uint32(fy)+24))
	if to != 0 {
		goto gE
	}
	cy = fy + 8
	goto gO
gx:
	ts = *(*int32)(unsafe.Add(a, uint32(U)))
	cz = ts + 8
	goto gy
gz:
	li = *(*int32)(unsafe.Add(a, uint32(cz)))
	tu = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(li))) = tu + 1
	goto gA
bM:
	fz = P + 17
	ll = a1 - 1
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	tE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lm)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tE)>>(uint(lm)%32))&1 == 0 {
		ad = O
		goto d
	}
	ln = 1
	lo = ll - ln
	if lo != 0 {
		fz = fz + ln
		ll = lo
		goto gS
	}
	goto bN
bO:
	lp = 16
	fB = 0
	if a1 == fB {
		fF = fB
		goto bq
	}
	fC = P + lp
	fD = fA + lp
	lq = a1
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if lr == ls {
		goto gU
	}
	fF = lr - ls
bq:
	if fF == 0 {
		ad = O
		goto d
	}
	goto bP
gU:
	fE = 1
	lt = lq - fE
	if lt != 0 {
		fC = fC + fE
		fD = fD + fE
		lq = lt
		goto gT
	}
	fF = fB
	goto bq
U:
	cC = 0
	goto bR
bS:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+8)))
	if tL != 12 {
		ad = O
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cC)))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+8)))
	if tM != 0 {
		ad = O
		goto d
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if tN == 10 {
		goto gV
	}
	m.StepsLeft = b - 1
	a2 = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a2))) = 111669149698
	vx = *(*int64)(unsafe.Add(a, uint32(p)))
	tR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = tR
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = vx
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	lB = a2
gW:
	*(*int32)(unsafe.Add(a, uint32(fK)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(fK))) = lB
	goto bV
gV:
	lA = *(*int32)(unsafe.Add(a, uint32(p)))
	tO = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = tO + 1
	tP = *(*int32)(unsafe.Add(a, uint32(p)))
	lB = tP
	goto gW
bT:
	lC = *(*int32)(unsafe.Add(a, uint32(p)))
	tT = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = tT + 1
	goto bU
cb:
	lF = cD
	lG = cD + 1
	C = lE
	lH = B + 16
	goto cc
cd:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a3 == 0 {
		goto B
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	t4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lI)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(t4)>>(uint(lI)%32))&1 == 0 {
		goto B
	}
	if a3 != 1 {
		goto gX
	}
gY:
	t6 = *(*int32)(unsafe.Add(a, _consts[3]))
	fN = *(*int32)(unsafe.Add(a, uint32(t6)+88))
	if C == fN {
		goto B
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	if a3 != t7 {
		goto br
	}
	lN = 16
	fO = 0
	if a3 == fO {
		fS = fO
		goto bs
	}
	fP = C + lN
	fQ = fN + lN
	lO = a3
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if lP == lQ {
		goto g0
	}
	fS = lP - lQ
bs:
	if fS != 0 {
		goto br
	}
B:
	m.StepsLeft = b - 1
	au = Fn1798(m, k, C)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fT == 0 {
		goto Q
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	t9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lS)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(t9)>>(uint(lS)%32))&1 == 0 {
		goto Q
	}
	if fT == 1 {
		u = au
		goto s
	}
	fU = 0
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(fU+au+17))))
	ua = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lT)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(ua)>>(uint(lT)%32))&1 == 0 {
		goto Q
	}
	lU = fU + 1
	if fT-1 != lU {
		fU = lU
		goto g1
	}
	u = au
	goto s
br:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ud&64 != 0 {
		u = C
		goto s
	}
	ue = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ue + 1
	u = C
	goto s
gX:
	fM = C + 17
	lJ = a3 - 1
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	t5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lK)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(t5)>>(uint(lK)%32))&1 == 0 {
		goto B
	}
	lL = 1
	lM = lJ - lL
	if lM != 0 {
		fM = fM + lL
		lJ = lM
		goto g2
	}
	goto gY
g0:
	fR = 1
	lR = lO - fR
	if lR != 0 {
		fP = fP + fR
		fQ = fQ + fR
		lO = lR
		goto gZ
	}
	fS = fO
	goto bs
Q:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if ub&64 != 0 {
		aA = ae
		goto l
	}
	uc = *(*int32)(unsafe.Add(a, uint32(au)))
	lV = uc - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = lV
	if lV == 0 {
		f3 = au
		f4 = ae
		goto ae
	}
	aA = ae
	goto l
H:
	um = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if um&64 != 0 {
		aA = ae
		goto l
	}
	un = *(*int32)(unsafe.Add(a, uint32(av)))
	l2 = un - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = l2
	if l2 == 0 {
		f3 = av
		f4 = ae
		goto ae
	}
	aA = ae
	goto l
cf:
	l3 = *(*int32)(unsafe.Add(a, uint32(B)))
	up = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = up + 1
	goto cg
ch:
	m.StepsLeft = b - 1
	us = Fn4520(m, u)
	a = m.M
	b = m.StepsLeft
	ut = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fX = ut
	goto ci
ab:
	bt = 0
	goto ck
cl:
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+8)))
	if uy == 12 {
		goto g3
	}
	cG = bt
g4:
	m.StepsLeft = b - 1
	Fn4682(m, cG)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	uB = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(cG))) = uB
	goto cm
g3:
	uz = *(*int32)(unsafe.Add(a, uint32(bt)))
	cG = uz
	goto g4
bX:
	md = cH
	me = cH + 1
	bu = mc
	mf = D + 16
	goto bY
bZ:
	uN = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if uN == 0 {
		by = aB
		goto w
	}
	m.StepsLeft = b - 1
	uO = Fn1798(m, k, bu)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	r = uO
	goto F
b0:
	f8 = r + 17
	mi = f7 - 1
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	uW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mj)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(uW)>>(uint(mj)%32))&1 == 0 {
		a4 = aB
		goto G
	}
	mk = 1
	ml = mi - mk
	if ml != 0 {
		f8 = f8 + mk
		mi = ml
		goto g5
	}
	goto b1
b2:
	mm = *(*int32)(unsafe.Add(a, uint32(D)))
	uY = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = uY + 1
	goto b3
b4:
	m.StepsLeft = b - 1
	u1 = Fn4520(m, r)
	a = m.M
	b = m.StepsLeft
	u2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f9 = u2
	goto b5
X:
	bx = 0
	goto b7
b8:
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	if u7 == 12 {
		goto g6
	}
	cK = bx
g7:
	m.StepsLeft = b - 1
	Fn4682(m, cK)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	va = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(cK))) = va
	goto b9
g6:
	u8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	cK = u8
	goto g7
}
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	j1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if j1 != 0 {
		goto b
	}
	if l2 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	r = Fn1916(m, l2, l1, l3)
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
	kV = Fn5047(m, l0, bi, 0)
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
	j4 = Fn5047(m, l0, aN, 0)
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
	kx = Fn5047(m, l0, a4, 0)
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
	kH = Fn5047(m, l0, bb, 0)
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
	kN = Fn5047(m, l0, be, 0)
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
	kb = Fn5047(m, l0, aQ, 0)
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
	kl = Fn5047(m, l0, aX, 0)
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
	kr = Fn5047(m, l0, a0, 0)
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
	sH = Fn5047(m, l0, d0, 0)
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
	sC = Fn5047(m, l0, dX, 0)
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
	sw = Fn5047(m, l0, dU, 0)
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
	Fn1919(m, l0, st)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto b
O:
	sO = *(*float64)(unsafe.Add(a, uint32(e)))
	sk = *(*int32)(unsafe.Add(a, _consts[5]))
	jD = c + 144
	m.StepsLeft = b - 1
	sl = Fn311(m, sO, sk, 46, 69, jD)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn18585(m, jD)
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
	so = Fn5047(m, l0, dQ, 0)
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
	Fn1920(m, l0, jC+16, si)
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
	lf = *(*int32)(unsafe.Add(a, _consts[6]))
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
	R = Fn4536(m, bo, 8720430, 33)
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
	bp = Fn4536(m, eW, 8675205, 27)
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
	ln = Fn5047(m, l0, bs, 0)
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
	lv = Fn5047(m, l0, bx, 0)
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
	lA = Fn5047(m, l0, bA, 0)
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
	lG = Fn5047(m, l0, bD, 0)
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
	lL = Fn5047(m, l0, bG, 0)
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
	lU = Fn5047(m, l0, bL, 0)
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
	lZ = Fn5047(m, l0, bO, 0)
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
	ma = Fn5047(m, l0, bR, 0)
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
	mg = Fn5047(m, l0, bU, 0)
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
	k0 = Fn5047(m, l0, bl, 0)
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
	if f == 13689448 {
		goto bA
	}
	la = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eS = la
bB:
	bn = eS
v:
	m.StepsLeft = b - 1
	Fn1917(m, l0, e, f, bn, 0, l2, eQ)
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
	Fn4665(m, f)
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
	bm = Fn4562(m, f)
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
	k9 = Fn4562(m, 13689448)
	a = m.M
	b = m.StepsLeft
	bn = k9
	goto v
bC:
	m.StepsLeft = b - 1
	Fn4681(m, f)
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
	pN = *(*int32)(unsafe.Add(a, _consts[6]))
	if s == pN {
		goto w
	}
	im = s + 44
	pO = *(*int32)(unsafe.Add(a, _consts[3]))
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
	pS = Fn18572(m, aA+16, F+16, iq)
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
	pV = 13685348
	pW = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = pW + it
	pX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aB = 0
	m.StepsLeft = b - 1
	Fn3240(m, pU, w, pX, c+144, aB, aB, aB, aB)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	pZ = 13685348
	p0 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = p0 - 1
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if iu != 0 {
		goto bJ
	}
bK:
	m.StepsLeft = b - 1
	Fn4682(m, c+144)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
bL:
	p7 = *(*int32)(unsafe.Add(a, _consts[4]))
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
	r9 = Fn5047(m, l0, dN, 0)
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
	Fn4665(m, J)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn4966(m, gt)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Z = Fn4536(m, bo, 8655610, 26)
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
	bW = Fn4536(m, fO, 8675205, 27)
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
	mt = Fn5047(m, l0, bZ, 0)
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
	mD = Fn5047(m, l0, b4, 0)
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
	mI = Fn5047(m, l0, b7, 0)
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
	mO = Fn5047(m, l0, ca, 0)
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
	mU = Fn5047(m, l0, cd, 0)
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
	m0 = Fn5047(m, l0, ch, 0)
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
	m5 = Fn5047(m, l0, ck, 0)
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
	ne = Fn528(m, gv, gv, 8721235, c - -64)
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
	ng = *(*int32)(unsafe.Add(a, _consts[6]))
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
	np = Fn5047(m, l0, co, 0)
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
	nz = Fn5047(m, l0, ct, 0)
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
	nE = Fn5047(m, l0, cw, 0)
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
	nK = Fn5047(m, l0, cz, 0)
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
	nQ = Fn5047(m, l0, cC, 0)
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
	nW = Fn5047(m, l0, cG, 0)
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
	n1 = Fn5047(m, l0, cJ, 0)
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
	Fn4966(m, l)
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
	cl = Fn4536(m, gx, 8675205, 27)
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
	t = Fn4991(m)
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
	sL = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = sL
	sM = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = sM
	sN = *(*int64)(unsafe.Add(a, _consts[10]))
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
	ob = 13685348
	oc = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = oc + hb
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = C
	hc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	od = *(*int32)(unsafe.Add(a, uint32(hc)+232))
	hd = c + 80
	al = 0
	m.StepsLeft = b - 1
	Fn3240(m, od, C, hc, hd, al, al, al, al)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	of = 13685348
	og = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = og - 1
	oh = *(*int32)(unsafe.Add(a, _consts[4]))
	if oh != 0 {
		goto cN
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if oj == 7 {
		goto cO
	}
	m.StepsLeft = b - 1
	Fn4682(m, c+80)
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
	Fn4507(m, 8407810, c+48)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
cP:
	he = c + 128
	op = *(*int32)(unsafe.Add(a, _consts[4]))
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
	or = Fn5047(m, l0, cM, 0)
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
	Fn4682(m, c1)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	goto b
cO:
	m.StepsLeft = b - 1
	ow = Fn1918(m, l0, c+128)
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
	oC = Fn5047(m, l0, cR, 0)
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
	oH = Fn5047(m, l0, cU, 0)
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
	o2 = Fn5047(m, l0, cZ, 0)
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
	Fn4682(m, c+128)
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
	Fn4682(m, hd)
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
	Fn1920(m, l0, D+16, oT)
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
	Fn1915(m, l0, hF, l2, base.B2i32(1 < uint32(oY)), 0)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto da
db:
	m.StepsLeft = b - 1
	Fn1919(m, l0, hA)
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
	Fn4966(m, il)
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
	pn = Fn5047(m, l0, dc, 0)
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
	pH = Fn5047(m, l0, dh, 0)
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
	Fn4600(m, q)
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
	Fn4598(m, c+144)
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
	Fn4600(m, o)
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
	Fn4665(m, I)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto d
w:
	m.StepsLeft = b - 1
	iS = Fn1918(m, l0, e)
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
	rE = Fn5047(m, l0, dJ, 0)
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
	q = Fn4475(m, c+80, 2)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	qa = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	Fn4539(m, c+144, qa, 131, 0)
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
	qn = Fn1921(m, c+144, q, p, p, c+80)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	if qn == 0 {
		goto d4
	}
	qr = *(*int32)(unsafe.Add(a, _consts[4]))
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
	j = Fn4802(m, iB+iC, qu, iD, qv, base.B2i32(qw == 1))
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qy = Fn1921(m, c+144, q, j, p, c+80)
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
	Fn4966(m, j)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
o:
	qH = *(*int32)(unsafe.Add(a, _consts[4]))
	if qH != 0 {
		goto d8
	}
	iK = 1
	qK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	k = Fn4802(m, 8903496, iK, iD, qK, base.B2i32(qL == iK))
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qN = Fn1921(m, c+144, q, k, p, c+80)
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
	Fn4966(m, k)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
p:
	qW = *(*int32)(unsafe.Add(a, _consts[4]))
	if qW != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8422353, c)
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
	Fn4966(m, d)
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
	Fn4682(m, c+144)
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
	Fn18325(m, 0, 2, 8637308, c+32)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	goto bL
bJ:
	p1 = *(*int32)(unsafe.Add(a, _consts[4]))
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
	iy = Fn4707(m, aE)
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
	Fn18325(m, 0, 2, 8637308, c+16)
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
	Fn4966(m, d)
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
	Fn4966(m, j)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	goto c
ef:
	m.StepsLeft = b - 1
	Fn18598(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
d7:
	m.StepsLeft = b - 1
	Fn18598(m, j)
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
	Fn4966(m, d)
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
	Fn4966(m, k)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	goto c
eg:
	m.StepsLeft = b - 1
	Fn18598(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
ea:
	m.StepsLeft = b - 1
	Fn18598(m, k)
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
	i = Fn4475(m, e, 2)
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
	if i == 13689448 {
		goto ei
	}
	rL = *(*int32)(unsafe.Add(a, uint32(i)+24))
	jq = rL
ej:
	aJ = jq
E:
	rM = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1917(m, l0, e, i, aJ-iS&base.B2i32(aJ != 0), iS, l2, base.B2i32(1 < uint32(rM)))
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
	Fn4600(m, i)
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
	rd = Fn5047(m, l0, dw, 0)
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
	ri = Fn5047(m, l0, dz, 0)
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
	ry = Fn5047(m, l0, dF, 0)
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
	Fn1920(m, l0, je+16, rr)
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
	Fn1915(m, l0, jh, l2, ji, ji)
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
	dK = Fn4562(m, i)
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
	rK = Fn4562(m, 13689448)
	a = m.M
	b = m.StepsLeft
	aJ = rK
	goto E
dL:
	jt = c + 80
	m.StepsLeft = b - 1
	rV = Fn1918(m, l0, jt)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	rX = *(*int32)(unsafe.Add(a, uint32(c)+168))
	rY = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn1917(m, l0, jt, c+144, rX, 0, l2, base.B2i32(1 < uint32(rY)))
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn4404(m, I)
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
	Fn4404(m, J)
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
func Fn1917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	ay = Fn5047(m, l0, q, 0)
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
	aD = Fn5047(m, l0, t, 0)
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
	Fn1920(m, l0, d+16, B)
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
	aW = Fn1916(m, l5, l1, l6)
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
	aZ = Fn5047(m, l0, G, 0)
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
	a7 = Fn5047(m, l0, J, 0)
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
	Fn1919(m, l0, w)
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
	z = 8675205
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
	Fn1915(m, l0, D, l5, l6, 0)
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
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[11])) = c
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
	jI = Fn2631(m, aO, 19)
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
	bf = Fn2357(m, aN+1)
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
	e7 = 10565248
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
	*(*int32)(unsafe.Add(a, _consts[12])) = bM
	bb = i
q:
	m.G0 = d + 32
	m.StepsLeft = b
	return bb
az:
	bb = 2
	goto q
br:
	jo = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cX = Fn2394(m, jo, 88)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if cX == 0 {
		goto az
	}
	jq = *(*int32)(unsafe.Add(a, _consts[13]))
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
	eE = Fn2631(m, l2, 19)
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
	eN = Fn2631(m, bG, 19)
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
	c7 = bO*24 + 10560272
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
	iZ = Fn2646(m, l1, c, qe)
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
	i2 = Fn2631(m, i1, 22)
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
	iR = Fn2631(m, en, 20)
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
	iE = Fn2631(m, aC, 24)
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
	h8 = Fn2643(m, 10565360, c, o3)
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
	Fn2625(m, L, o5)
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
	F = 10565360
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
	me = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[14]))))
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
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[15]))))
	if mf == 255 {
		goto t
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[15]))))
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
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(n&gi)+uint32(_consts[16]))))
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
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+uint32(_consts[15]))))
	if l8 == 255 {
		goto Y
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+uint32(_consts[15]))))
	if ma != 255 {
		aa = bt
		goto W
	}
Y:
	m.StepsLeft = b - 1
	gl = Fn2631(m, aa, 19)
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
	al = 10560920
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
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l&fD)+uint32(_consts[16]))))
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
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[15]))))
	if kP == 255 {
		goto ab
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+uint32(_consts[15]))))
	if kR != 255 {
		r = bo
		goto Z
	}
ab:
	m.StepsLeft = b - 1
	fG = Fn2631(m, r, 19)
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
	kA = Fn2634(m, fo, aS, da, kz, 10564832, 2, 0)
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
	jQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[17])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN<<2)+uint32(_consts[18])))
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
	jP = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(fc)%32))+uint32(_consts[19])))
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
	j3 = Fn2632(m, c, j1, j2-S)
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
	Fn2609(m, c, j5, S, j6-S)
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
	R = 10565264
	goto aU
dw:
	jR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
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
		R = aP + 10565280
		goto aU
	}
	goto dx
dE:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR+aQ))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[21]))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(S+aQ))))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+uint32(_consts[21]))))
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
	fg = Fn2631(m, aR, 20)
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
	Fn2624(m, c)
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
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(k&fu)+uint32(_consts[16]))))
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
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt)+uint32(_consts[15]))))
	if ku == 255 {
		goto af
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[15]))))
	if kw != 255 {
		aS = bm
		goto ac
	}
af:
	m.StepsLeft = b - 1
	fx = Fn2631(m, aS, 19)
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
	fM = Fn2632(m, G, Z, bX+1)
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
	lq = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(dw)+2)) = uint8(lq)
	lr = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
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
	kW = Fn2634(m, aT, r, G, Z, 10564832, bV, 0)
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
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+uint32(_consts[24]))))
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
	lh = Fn2607(m, G, Z, 8877042, 6)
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
	lj = Fn2607(m, G, Z, bq, fW)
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
	lm = Fn2607(m, G, Z, j+13, 3)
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
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ew-jm*jl))+uint32(_consts[25]))))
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
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[24]))))
	if bV&lw != 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	lB = Fn2608(m, G, Z, bZ)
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
	lu = Fn2608(m, G, Z, 43)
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
	f2 = *(*int32)(unsafe.Add(a, uint32(bZ<<(uint(f1)%32))+uint32(_consts[26])))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(lx)
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(ly)
	m.StepsLeft = b - 1
	lz = Fn2607(m, G, Z, j+13, 3)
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
	f6 = Fn2634(m, b0, aa, f5, lF, 10564832, 1, f4)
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
	lH = Fn2635(m, c, f5)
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
	f9 = Fn2634(m, b0, aa, f8, lJ, 10564832, 1, f7)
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
	lO = Fn2607(m, f8, lN, 8893978, 3)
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
	gb = Fn2635(m, c, d+12)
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
	nc = Fn2631(m, I, 22)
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
	gY = Fn2358(m, h, dR)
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
	nh = Fn2360(m, h)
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
	mE = Fn2636(m, c, gD, D-gD)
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
	mk = Fn2631(m, D, 22)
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
	mm = Fn2636(m, c, gr, D-gr)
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
	gy = Fn2636(m, c, dC, dC^-1+dB)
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
	gB = Fn2631(m, H, 22)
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
	mG = Fn2636(m, c, dH, dH^-1+dG)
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
	dK = Fn2357(m, gF)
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
	og = Fn2360(m, d2)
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
	n5 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[26])))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
	*(*uint8)(unsafe.Add(a, uint32(bw)+1)) = uint8(n6)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = bw + 3
	n7 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[26])))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bw)+2)) = uint8(n8)
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	m.StepsLeft = b - 1
	oa = Fn2631(m, n9, 19)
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
	ha = Fn2358(m, h, d1)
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
	n2 = Fn2360(m, h)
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
	nT = Fn2642(m, c, h, cr-h)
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
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(o&gP)+uint32(_consts[16]))))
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
	gS = Fn2358(m, h, dP)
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
	m4 = Fn2360(m, h)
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
	mY = Fn2631(m, I, 19)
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
	ce = Fn2357(m, dP)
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
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[24]))))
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
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+uint32(_consts[15]))))
	if nz == 255 {
		goto bj
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+uint32(_consts[15]))))
	if nA != 255 {
		goto fv
	}
bj:
	m.StepsLeft = b - 1
	nB = Fn2631(m, I, 19)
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
	gV = Fn2358(m, h, dQ)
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
	m9 = Fn2360(m, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto e
fw:
	m.StepsLeft = b - 1
	ch = Fn2357(m, dQ)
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
	ck = Fn2357(m, dR)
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
	gZ = Fn2358(m, h, dT)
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
	nn = Fn2360(m, h)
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
	cm = Fn2357(m, dT)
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
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[16]))))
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
	g7 = Fn2358(m, h, dY)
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
	nN = Fn2360(m, h)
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
	co = Fn2357(m, dW)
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
	g2 = Fn2358(m, h, dW)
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
	nx = Fn2360(m, h)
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
	av = Fn2647(m, c, I, e, h, f+1028, f+1032, f+1036, dI)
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
	ac = Fn2647(m, c, I, e, h, f+1028, f+1032, f+1036, dI)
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
	nI = Fn2631(m, I, 19)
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
	cq = Fn2357(m, dY)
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
	nR = Fn2637(m, dZ, cr)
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
	nV = Fn2360(m, h)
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
	ct = Fn2357(m, d1)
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
	oe = Fn2637(m, cu, bx)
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
	ok = Fn2637(m, cv, by)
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
	op = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[26])))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	*(*uint8)(unsafe.Add(a, uint32(a2+hw))) = uint8(oq)
	or = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[26])))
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
	hC = Fn2631(m, aA, 22)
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
	hE = Fn2636(m, c, 8993003, 0)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = bM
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
	hN = Fn2631(m, Y, 28)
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
	hP = Fn2638(m, Y, s, L, hO, P)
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
	d6 = 8421532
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
	Fn2625(m, L, oL)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto p
fP:
	m.StepsLeft = b - 1
	Fn2625(m, L, hO)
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
	hZ = Fn2639(m, bP, L, oQ)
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
	h7 = Fn2642(m, c, cC, a6)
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
	hX = Fn2631(m, cA, 22)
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
	a7 = 10565360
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
	ib = Fn2639(m, bP, L, pa)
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
	ic = Fn2644(m, l1, c)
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
	id = Fn2643(m, db, G, pd)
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
	Fn2605(m, da, ph)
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
	h9 = Fn2631(m, cD, 22)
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
	Fn2605(m, G, pj)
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
	ik = Fn2631(m, bz, 27)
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
	Fn2624(m, c)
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
	Fn2605(m, G, pf)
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
	iw = Fn2631(m, aB, 26)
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
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+uint32(_consts[27]))))
	io = pz + a9*10
	if uint32(io) < 65536 {
		a9 = io
		cK = cK + 1
		goto gb
	}
	m.StepsLeft = b - 1
	ip = Fn2631(m, aB, 25)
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
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ir<<4)+uint32(_consts[28]))))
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
	iD = Fn2638(m, aC, p, L, pM, J)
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
	iz = Fn2638(m, aC, p, L, pD, J)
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
	iH = Fn2631(m, Q, 23)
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
	iI = Fn2634(m, N, el, c9, pQ, 10564832, 32, 0)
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
	iK = Fn2634(m, O, bA, c8, pT, 10564832, 32, 0)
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
	iO = Fn2631(m, Q, 24)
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
	iS = Fn2631(m, bB, 20)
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
	iV = Fn2643(m, e3, c9, p5)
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
	iW = Fn2643(m, e1, c8, p7)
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
	iX = Fn2639(m, bP, L, p9)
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
	iT = Fn2631(m, bC, 22)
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
	i3 = Fn2643(m, e3, c9, qi)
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
	i4 = Fn2643(m, e1, c8, qk)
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
	i5 = Fn2639(m, bP, L, qm)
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
	i6 = Fn2644(m, l1, c)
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
	i7 = Fn2643(m, db, G, qs)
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
	Fn2605(m, da, qw)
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
	Fn2605(m, G, qy)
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
	Fn2605(m, G, qu)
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
	jc = Fn2631(m, bD, 20)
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
	jh = Fn2631(m, es, 21)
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
	jd = Fn2646(m, l1, c, qO)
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
	je = Fn2644(m, l1, c)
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
	jf = Fn2643(m, db, G, qR)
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
	Fn2627(m, c)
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
func Fn3230(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, f, d, g, b int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 == a) != 0 {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(c, uint32(l0)+20))
		if uint32(e) < uint32(l1) {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, uint32(l0)+28))
			d = 20
			g = *(*int32)(unsafe.Add(c, uint32(f+l1*d-d)))
			b = g + 16
		}
	}
	return b
}
func Fn9499(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn13304(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	mT = Fn710(m, mS, 8596195, p)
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
	aO = Fn5266(m)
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
	dr = Fn6073(m, aO, f9, aM, 0)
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
	Fn6080(m, aO)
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
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 8368
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8369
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
	m.T0[gg].(func(*base.Module, int32, int32))(m, ne, 10697656)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
ah:
	m.StepsLeft = b - 1
	Fn6066(m, d)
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
	gi = 8587860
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
	Fn6062(m, d, 1)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
ai:
	m.StepsLeft = b - 1
	Fn5259(m, d)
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
	dF = Fn5262(m, d, 10683284, gI, gI, gJ)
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
	nL = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn5259(m, d)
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
	nR = Fn6056(m, d)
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
	nY = Fn6056(m, d)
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
	sE = *(*int32)(unsafe.Add(a, _consts[30]))
	if sE == 0 {
		goto ap
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	kw = 8756102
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
	Fn5258(m, c, 8548576)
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
	m.T0[kA].(func(*base.Module, int32, int32, int32))(m, sJ, 8852215, 1)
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
	f2 = Fn5163(m, tY, dh-80)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		goto bE
	}
	mz = dh
bF:
	tZ = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	m.StepsLeft = b - 1
	Fn5175(m, tZ, aK, mz)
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
	t3 = Fn6056(m, u)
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
	Fn6057(m, n, 1)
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
	Fn6080(m, dn)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13284(m, l0+16, f5, un)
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
	Fn685(m, 1)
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
	mW = Fn18585(m, do)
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
	aN = Fn5266(m)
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
	Fn680(m, 1, 8491310, 0)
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
	dp = Fn6069(m, aN, do)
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
	Fn6080(m, aN)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	m0 = Fn6091(m, aN, dp)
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
	Fn6068(m, dp)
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
	Fn18325(m, f8, 2, 8621436, f8)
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
	m7 = Fn6091(m, aO, dr)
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
	Fn6068(m, dr)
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
	*(*int32)(unsafe.Add(a, uint32(gc)+88)) = 8369
	nb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(nb)+84)) = 8368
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
	Fn5539(m, ge, 0)
	a = m.M
	b = m.StepsLeft
au:
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 0
bN:
	goto bh
bO:
	nc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(nc)+72)) = 2862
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
	Fn5264(m, d)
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
	Fn5263(m, d)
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
	dE = Fn5262(m, d, 10683284, gB, gB, gC)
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
	nB = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn5263(m, c)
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
	eh = Fn5262(m, c, 10683284, ik, ik, il)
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
	qc = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn5256(m, L+40, c, 0)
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
	Fn5259(m, c)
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
	Fn5259(m, c)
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
	hr = 8598368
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
	hu = 8406003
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
	hx = 8756102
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
	n7 = *(*int32)(unsafe.Add(a, _consts[30]))
	if n7 == 0 {
		goto aB
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	gS = 8756102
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
	Fn5258(m, c, 8548576)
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
	m.T0[gW].(func(*base.Module, int32, int32, int32))(m, oc, 8897234, 2)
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
	Fn5257(m, c, 8548576)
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
	dM = Fn5262(m, c, 10683284, gZ, gZ, g0)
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
	ol = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ou = Fn6056(m, c)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
aC:
	m.StepsLeft = b - 1
	Fn5260(m, L+40, c, L+36)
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
	ox = *(*int32)(unsafe.Add(a, _consts[29]))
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
	oP = Fn5061(m, 8415791, e)
	a = m.M
	b = m.StepsLeft
	if oP != 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	oR = Fn5061(m, 8708091, e)
	a = m.M
	b = m.StepsLeft
	if oR != 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	oT = Fn5061(m, 8615662, e)
	a = m.M
	b = m.StepsLeft
	if oT != 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	oV = Fn5061(m, 8516777, e)
	a = m.M
	b = m.StepsLeft
	if oV != 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	oX = Fn5061(m, 8756101, e)
	a = m.M
	b = m.StepsLeft
	if oX != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	oZ = Fn5061(m, 8405651, e)
	a = m.M
	b = m.StepsLeft
	if oZ != 0 {
		goto db
	}
	m.StepsLeft = b - 1
	o1 = Fn5061(m, 8432307, e)
	a = m.M
	b = m.StepsLeft
	if o1 != 0 {
		goto dc
	}
	m.StepsLeft = b - 1
	o3 = Fn5061(m, 8679857, e)
	a = m.M
	b = m.StepsLeft
	if o3 != 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	o5 = Fn5061(m, 8756102, e)
	a = m.M
	b = m.StepsLeft
	if o5 != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	o7 = Fn5061(m, 8406003, e)
	a = m.M
	b = m.StepsLeft
	if o7 != 0 {
		goto df
	}
	m.StepsLeft = b - 1
	o9 = Fn5061(m, 8598368, e)
	a = m.M
	b = m.StepsLeft
	if o9 != 0 {
		goto dg
	}
	hF = 10683032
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
	pu = Fn5061(m, 8415791, S)
	a = m.M
	b = m.StepsLeft
	if pu != 0 {
		goto dp
	}
	m.StepsLeft = b - 1
	pw = Fn5061(m, 8708091, S)
	a = m.M
	b = m.StepsLeft
	if pw != 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	py = Fn5061(m, 8615662, S)
	a = m.M
	b = m.StepsLeft
	if py != 0 {
		goto dr
	}
	m.StepsLeft = b - 1
	pA = Fn5061(m, 8516777, S)
	a = m.M
	b = m.StepsLeft
	if pA != 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	pC = Fn5061(m, 8756101, S)
	a = m.M
	b = m.StepsLeft
	if pC != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	pE = Fn5061(m, 8405651, S)
	a = m.M
	b = m.StepsLeft
	if pE != 0 {
		goto du
	}
	m.StepsLeft = b - 1
	pG = Fn5061(m, 8432307, S)
	a = m.M
	b = m.StepsLeft
	if pG != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	pI = Fn5061(m, 8679857, S)
	a = m.M
	b = m.StepsLeft
	if pI != 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	pK = Fn5061(m, 8756102, S)
	a = m.M
	b = m.StepsLeft
	if pK != 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	pM = Fn5061(m, 8406003, S)
	a = m.M
	b = m.StepsLeft
	if pM != 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	pO = Fn5061(m, 8598368, S)
	a = m.M
	b = m.StepsLeft
	if pO != 0 {
		goto dz
	}
	h2 = 10683032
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
	Fn6084(m, c, bV)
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
	Fn6051(m, c, 5, 76, 2, e, bZ, bZ, bZ, 8965294, L+16)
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
	oQ = *(*int32)(unsafe.Add(a, _consts[31]))
	R = oQ
	goto d
c7:
	oS = *(*int32)(unsafe.Add(a, _consts[32]))
	R = oS
	goto d
c8:
	oU = *(*int32)(unsafe.Add(a, _consts[33]))
	R = oU
	goto d
c9:
	oW = *(*int32)(unsafe.Add(a, _consts[34]))
	R = oW
	goto d
da:
	oY = *(*int32)(unsafe.Add(a, _consts[35]))
	R = oY
	goto d
db:
	o0 = *(*int32)(unsafe.Add(a, _consts[36]))
	R = o0
	goto d
dc:
	o2 = *(*int32)(unsafe.Add(a, _consts[37]))
	R = o2
	goto d
dd:
	o4 = *(*int32)(unsafe.Add(a, _consts[38]))
	R = o4
	goto d
de:
	o6 = *(*int32)(unsafe.Add(a, _consts[39]))
	R = o6
	goto d
df:
	o8 = *(*int32)(unsafe.Add(a, _consts[40]))
	R = o8
	goto d
dg:
	hF = 10683024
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
	hO = Fn18563(m, hN, 10651824, 100, 40, 2863)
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
	Fn6051(m, c, 5, 76, 2, e, hP, hQ, hQ, 8963911, aU)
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
	Fn6084(m, c, bP)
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
	pv = *(*int32)(unsafe.Add(a, _consts[31]))
	T = pv
	goto e
dq:
	px = *(*int32)(unsafe.Add(a, _consts[32]))
	T = px
	goto e
dr:
	pz = *(*int32)(unsafe.Add(a, _consts[33]))
	T = pz
	goto e
ds:
	pB = *(*int32)(unsafe.Add(a, _consts[34]))
	T = pB
	goto e
dt:
	pD = *(*int32)(unsafe.Add(a, _consts[35]))
	T = pD
	goto e
du:
	pF = *(*int32)(unsafe.Add(a, _consts[36]))
	T = pF
	goto e
dv:
	pH = *(*int32)(unsafe.Add(a, _consts[37]))
	T = pH
	goto e
dw:
	pJ = *(*int32)(unsafe.Add(a, _consts[38]))
	T = pJ
	goto e
dx:
	pL = *(*int32)(unsafe.Add(a, _consts[39]))
	T = pL
	goto e
dy:
	pN = *(*int32)(unsafe.Add(a, _consts[40]))
	T = pN
	goto e
dz:
	h2 = 10683024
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
	Fn6051(m, c, 5, 76, 2, e, h5, h6, h6, 8963911, L)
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
	qp = Fn6056(m, c)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
aF:
	m.StepsLeft = b - 1
	Fn5256(m, g+72, c, 0)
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
	Fn5257(m, c, o)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5258(m, c, o)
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
	iB = 8756102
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
	Fn6051(m, c, 5, 800, 2, o, b4, b4, b4, 8968503, g+32)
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
	iF = 8406003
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
	iK = 8406003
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
	Fn5259(m, c)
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
	Fn5259(m, c)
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
	r5 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn6084(m, c, ct)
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
	iw = 8598368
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
	Fn6051(m, c, 5, 800, 2, o, b2, b2, b2, 8968462, g+48)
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
	Fn6051(m, c, 5, 800, 2, o, b7, b7, b7, 8968421, g+16)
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
	ra = *(*int32)(unsafe.Add(a, _consts[41]))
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
	ri = *(*int32)(unsafe.Add(a, _consts[29]))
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
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if base.B2i32(eH == 0)|base.B2i32(eH != jj) != 0 {
		eL = eH
		eM = jj
		goto aI
	}
	eI = o + 1
	eJ = 8769286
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
	jn = 8415608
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
	jt = 8666688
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
	rB = Fn5179(m, cn, g+72)
	a = m.M
	b = m.StepsLeft
	if rB == 0 {
		goto i
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(g)+72))
	rC = *(*int32)(unsafe.Add(a, uint32(g)+76))
	m.StepsLeft = b - 1
	jR = Fn5057(m, cn+jQ, rC-jQ)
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
	Fn6049(m, c)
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
	Fn5261(m, c, o)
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
	qO = Fn6056(m, c)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
aN:
	m.StepsLeft = b - 1
	Fn5260(m, g+72, c, g+68)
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
	qZ = *(*int32)(unsafe.Add(a, _consts[29]))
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
	qT = *(*int32)(unsafe.Add(a, _consts[41]))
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
	qW = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn6049(m, c)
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
	Fn6049(m, c)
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
	rF = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(g)+80)) = uint8(rF)
	uq = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = uq
	rG = *(*int32)(unsafe.Add(a, uint32(c)+512))
	rH = *(*int32)(unsafe.Add(a, uint32(c)+516))
	m.StepsLeft = b - 1
	jS = Fn5275(m, al, 5, rG, rH, g+108)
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
	rK = Fn5278(m, jT, g+99, g+88, g+72, g+92, 1)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	rM = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m.StepsLeft = b - 1
	Fn5281(m, rM)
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
	Fn6051(m, c, 5, 32, 2, al, co, co, co, 8678976, g)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
fu:
	rR = *(*int32)(unsafe.Add(a, _consts[29]))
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
	jz = 8449299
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
	jG = 8436135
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
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(rn)+uint32(_consts[45]))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+uint32(_consts[45]))))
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
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[45]))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+uint32(_consts[45]))))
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
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[45]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[45]))))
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
	jF = Fn5058(m, ar)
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
	Fn6049(m, c)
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
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(ry)+uint32(_consts[45]))))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[45]))))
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
	Fn6067(m, c, al)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto i
ft:
	m.StepsLeft = b - 1
	Fn6054(m, c, jS, al)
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
	r0 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn6049(m, c)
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
	Fn6049(m, c)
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
	eZ = Fn18563(m, cq, 10651824, 100, 40, 2863)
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
	Fn6084(m, c, cw)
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
	Fn5257(m, c, 8548576)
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
	q = 8993003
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
	sU = Fn6056(m, x)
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
	fK = Fn5163(m, tD, dc-80)
	a = m.M
	b = m.StepsLeft
	if fK != 0 {
		goto gk
	}
	lW = dc
gl:
	tE = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	m.StepsLeft = b - 1
	Fn5175(m, tE, aJ, lW)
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
	bv = 8993003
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
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+uint32(_consts[46]))))
	if k9 == 0 {
		cU = bi
		goto ab
	}
	la = 1
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(k8)+uint32(_consts[47]))))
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
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<(uint(lc)%32))+uint32(_consts[48]))))
	fn = cL + 10658032
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[49]))))
	at = ld & 63
	le = fl + bj
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	td = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[50]))))
	lf = tc - td
	if lf != 0 {
		cM = lf
		goto aX
	}
	lg = cL + 10658034
	lh = le + 1
	if uint32(cI) < uint32(at) {
		goto gF
	}
	m.StepsLeft = b - 1
	te = Fn18587(m, lh, lg, at-1)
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
	k3 = Fn5269(m, x, h, i)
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
	aD = 8388638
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
	aD = 8992977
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
	k1 = 8993003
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
	sX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>3)&28)+uint32(_consts[51])))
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
	k1 = 8388638
	goto gZ
gS:
	if uint32(O) < uint32(h) {
		goto ha
	}
	m.StepsLeft = b - 1
	fj = Fn5271(m, x)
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
	Fn6065(m, x, fj)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	s6 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn6062(m, x, 31)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto hc
gF:
	m.StepsLeft = b - 1
	li = Fn18587(m, lh, lg, cI-la)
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
	to = int32(*(*int16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[52]))))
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
	Fn5272(m, ag, by, lO, aG)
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
	Fn5272(m, ag, lM, lR, aG)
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
	Fn5264(m, c)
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
	f0 = Fn5262(m, c, 10683284, mp, mp, mq)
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
	tS = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn6084(m, n, dj)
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
func Fn13925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, mR, h, fc, mS, V, fd, fe, bZ, mT, ff, mU, mV, fg, mW, af int32
	var mX, r, mY, aV, fh, fi, b0, mZ, fj, m0, m1, fk, m2, k, aW, fl int32
	var fm, b1, m3, fn, m4, m5, fo, m6, aB, m7, s, m8, fp, m9, na, o int32
	var nb, nc, fq, nd, ne, nf, ng, fr, nh, fs, ni, ft, nj, fu, aX, nk int32
	var aY, nl, fv, fw, nm, b2, nn, fx, fy, no, i, j, p, c, np, fz int32
	var nq, e, fA, fB, W, fC, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA int32
	var nB, fD, fE, fF, nC, nD, fG, fH, nE, fI, fJ, nF, fK, fL, nG, fM int32
	var nH, fN, fO, fP, nI, fQ, fR, nJ, fS, nK, fT, nL, nM, nN, nO, fU int32
	var fV, nP, b3, fW, fX, nQ, nR, fY, nS, fZ, nT, nU, R, f0, nV, t int32
	var ag, f1, nW, f2, nX, f3, nY, nZ, n0, b4, n1, n2, n3, al, n4, n5 int32
	var f4, I, n6, n7, b5, n8, n9, oa, f5, f6, ob, b6, oc, od, oe, b7 int32
	var of, og, b8, oh, oi, oj, ok, f7, b9, ol, f8, f9, ga, om, on, oo int32
	var op, oq, ca, gb, or, cb, os, ot, ou, ov, ow, ox, oy, oz, oA, cc int32
	var gc, cd, gd, ge, gf, gg, gh, gi, ce, gj, gk, gl, gm, gn, gp, gq int32
	var aZ, oB, oC, oD, a0, oE, oF, gr, oG, gs, oH, aC, gt, gu, oI, oJ int32
	var gv, oK, oL, oM, oN, oO, gw, cf, gx, oP, oQ, oR, oS, gy, oT, gz int32
	var a1, a2, F, oU, oV, oW, oX, cg, oY, gA, oZ, gB, o0, ch, gC, gD int32
	var o1, o2, a3, gE, am, an, gF, gG, ci, cj, ck, gH, cl, gI, gJ, cm int32
	var cn, o3, gK, o4, gL, gM, gN, gO, co, o5, o6, o7, ah, cp, o8, gP int32
	var o9, gQ, gR, pa, gS, cq, pb, pc, ao, aa, cr, pd, pe, pf, pg, ph int32
	var pi, pj, pk, gT, gU, pl, E, l, a4, pm, pn, D, ai, gV, gW, po int32
	var gX, pp, pq, pr, gY, gZ, ps, pt, pu, pv, g0, pw, cs, g1, px, a5 int32
	var g2, g3, g4, g5, py, pz, g6, pA, aD, g7, ct, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, cu, g8, g9, pK, cv, cw, cx, ha, hb, cy, hc, hd int32
	var pL, pM, he, hf, hg, pN, pO, hh, hi, hj, pP, pQ, hk, hl, pR, hm int32
	var hn, a6, ap, ho, hp, hq, hr, hs, ht, hu, cz, cA, cB, a7, cC, hv int32
	var hw, cD, hx, hy, hz, hA, cE, hB, cF, hC, hD, pS, hE, hF, pT, cG int32
	var cH, pU, hG, hH, a8, pV, hI, pW, pX, pY, pZ, p0, cI, p1, S, L int32
	var a9, hJ, p2, J, p3, aq, hK, cJ, p4, hL, p5, p6, hM, ab, p7, hN int32
	var aE, p8, cK, p9, hO, cL, aF, ba, hP, hQ, qa, hR, qb, qc, aG, hS int32
	var qd, hT, qe, qf, bb, hU, qg, hV, hW, qh, qi, qj, hX, ac, hY, hZ int32
	var cM, qk, h0, bc, ql, h1, cN, h2, h3, cO, h4, h5, qm, qn, h6, cP int32
	var cQ, h7, h8, h9, ar, aH, bd, ia, qo, qp, ib, ic, id, qq, qr, ie int32
	var ig, qs, qt, ih, qu, ii, ij, ik, qv, qw, il, im, qx, in, io, qy int32
	var cR, cS, qz, ip, iq, ir, cT, qA, is, be, it, iu, iv, as, iw, ix int32
	var iy, iz, iA, iB, iC, cU, cV, cW, bf, cX, iD, iE, cY, iF, iG, iH int32
	var iI, cZ, iJ, aI, iK, iL, qB, iM, iN, qC, c0, c1, qD, iO, iP, iQ int32
	var aJ, c2, iR, c3, qE, iS, iT, iU, O, bg, at, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, qF, qG, v, d, n, f, g, w, q, x, u int32
	var y, z, A, c4, qH, qI, qJ, qK, qL, c5, qM, iV, qN, qO, qP, qQ int32
	var qR, qS, c6, qT, qU, qV, iW, iX, qW, c7, iY, G, qX, c8, c9, qY int32
	var da, iZ, db, dc, qZ, dd, i0, de, df, q0, dg, i1, dh, di, q1, dj int32
	var i2, dk, dl, q2, dm, i3, dn, do, q3, dp, i4, dq, dr, q4, ds, i5 int32
	var i6, q5, dt, U, du, i7, B, q6, q7, dv, dw, i8, i9, C, dx, Y int32
	var au, aK, ja, q8, av, dy, jb, dz, jc, dA, aw, aL, dB, dC, dD, jd int32
	var dE, ad, je, dF, jf, dG, q9, jg, ax, dH, jh, dI, ra, ji, jj, aM int32
	var jk, dJ, br, bs, dK, dL, jl, jm, ay, jn, jo, jp, jq, jr, js, jt int32
	var ju, dM, az, rb, bt, jv, dN, rc, jw, jx, jy, dO, jz, jA, jB, rd int32
	var jC, dP, jD, jE, jF, dQ, dR, dS, jG, jH, aN, dT, dU, aO, jI, re int32
	var bu, dV, dW, dX, jJ, dY, jK, jL, dZ, aP, jM, d0, bv, d1, jN, d2 int32
	var rf, jO, jP, d3, jQ, d4, d5, d6, jR, jS, d7, d8, d9, ea, jT, jU int32
	var eb, ec, bw, rg, ed, ee, jV, ef, jW, jX, rh, jY, ri, eg, jZ, H int32
	var rj, eh, ei, rk, ej, j0, ek, el, rl, em, j1, en, eo, rm, ep, j2 int32
	var eq, er, rn, es, j3, et, eu, ro, ev, j4, ew, ex, rp, ey, j5, ez int32
	var eA, rq, eB, j6, j7, rr, j8, j9, rs, rt, ru, ka, rv, eC, kb, rw int32
	var rx, eD, kc, ry, eE, kd, ke, kf, kg, kh, rz, rA, rB, rC, aA, rD int32
	var rE, Z, T, rF, rG, rH, rI, rJ, rK, ki, eF, rL, ae, aj, rM, kj int32
	var rN, rO, eG, rP, kk, kl, km, aQ, bx, eH, kn, ko, kp, kq, kr, eI int32
	var ks, aR, rQ, aS, rR, rS, by, eJ, eK, rT, kt, ku, rU, kv, rV, kw int32
	var kx, bz, ky, kz, kA, rW, kB, kC, kD, rX, kE, rY, rZ, r0, r1, r2 int32
	var kF, r3, eL, r4, kG, r5, eM, r6, aT, r7, eN, kH, eO, eP, eQ, bA int32
	var kI, eR, eS, eT, kJ, eU, eV, eW, bB, kK, eX, eY, ak, aU, kL, kM int32
	var eZ, bC, e0, e1, kN, kO, e2, kP, kQ, kR, kS, kT, kU, r8, kV, kW int32
	var e3, bD, e4, e5, kX, kY, e6, kZ, k0, k1, k2, k3, k4, r9, bE, sa int32
	var bF, sb, sc, e7, bG, sd, k5, e8, k6, se, sf, k7, k8, e9, sg, k9 int32
	var sh, si, sj, sk, sl, sm, sn, fa, fb, la, so, sp, sq, P, Q, lb int32
	var bH, bI, bJ, lc, bK, ld, le, sr, lf, bL, lg, lh, ss, li, bM, lj int64
	var lk, st, ll, bN, lm, ln, su, lo, bO, lp, lq, sv, lr, bP, ls, lt int64
	var sw, lu, bQ, lv, lw, sx, lx, K, ly, lz, lA, lB, sy, lC, lD, lE int64
	var lF, sz, lG, lH, lI, lJ, sA, lK, lL, lM, lN, sB, lO, lP, lQ, lR int64
	var sC, lS, lT, lU, lV, sD, lW, lX, lY, lZ, l5, sE, l6, l7, l8, l9 int64
	var sF, ma, X, mb, mc, md, me, sG, mf, mg, mh, mi, sH, mj, mk, ml int64
	var mm, sI, mn, mo, mp, mq, sJ, mr, bR, ms, mt, mu, mv, sK, sL, sM int64
	var sN, mw, bS, mx, my, sO, mz, bT, mA, mB, sP, mC, bU, mD, mE, sQ int64
	var mF, bV, mG, mH, sR, mI, bW, mJ, mK, sS, mL, bX, mM, mN, sT, mO int64
	var bY, mP, mQ, sU int64
	_, _, _, _, _, _, _, _, _ = q8, q9, ra, rb, rc, rd, re, rf, rg
	N = 0
	mR = m.G0
	h = mR - 16
	m.G0 = h
	fc = 11
	mS = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	V = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	if base.B2i32(V == N)|0 != 0 {
		af = N
		goto p
	}
	fd = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if fd == 0 {
		af = N
		goto p
	}
	fe = V + 20
	bZ = fe
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ff = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	m.StepsLeft = b - 1
	mV = Fn18578(m, mU, 8435765)
	a = m.M
	b = m.StepsLeft
	if mV != 0 {
		goto aa
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ff)+20))
	af = mW
p:
	if af == 0 {
		P = fc
		Q = h
		goto d
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	m.StepsLeft = b - 1
	r = Fn13667(m, mX, 8479194, 1)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	aV = 0
	if base.B2i32(V == aV)|0 != 0 {
		k = aV
		goto q
	}
	fh = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if fh == 0 {
		k = aV
		goto q
	}
	fi = V + 20
	b0 = fi
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	fj = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	m.StepsLeft = b - 1
	m1 = Fn18578(m, m0, 8529446)
	a = m.M
	b = m.StepsLeft
	if m1 != 0 {
		goto ac
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(fj)+20))
	k = m2
q:
	aW = 0
	if base.B2i32(V == aW)|0 != 0 {
		aB = aW
		goto r
	}
	fl = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if fl == 0 {
		aB = aW
		goto r
	}
	fm = V + 20
	b1 = fm
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	fn = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	m.StepsLeft = b - 1
	m5 = Fn18578(m, m4, 8408681)
	a = m.M
	b = m.StepsLeft
	if m5 != 0 {
		goto ae
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	aB = m6
r:
	if aB == 0 {
		P = fc
		Q = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = aB
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	m.StepsLeft = b - 1
	s = Fn13667(m, m7, 8749739, 1)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fp = Fn13677(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	if fp != 0 {
		P = fp
		Q = h
		goto d
	}
	na = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	o = m.T0[na].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if o == 0 {
		goto af
	}
	fx = 0
	m.StepsLeft = b - 1
	fy = Fn13677(m, l0, fx)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if fy != 0 {
		P = fy
		Q = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	i = fx
	j = 1
z:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	m.StepsLeft = b - 1
	c = Fn13602(m, p, 3132, h+12)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fz != 0 {
		P = fz
		Q = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+760)) = c
	nq = m.G0
	e = nq - 80
	m.G0 = e
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fB = 0
	base.MemoryFill(m, c, fB, int32(3132))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = fB
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = bH
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bH
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bH
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bH
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	m.StepsLeft = b - 1
	fC = Fn13697(m, l0, 11264464, c)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fC
	if fC != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	if i != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	ny = Fn13693(m, l0, e+76)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if nA != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if nB != 1 {
		goto A
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if uint32(fD) < 4 {
		goto A
	}
	if uint32(ny) < 5 {
		fE = fD
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if c4 != 0 {
		goto ah
	}
ai:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+76))
	m.G0 = n + 80
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c5
	if c5 != 0 {
		P = c5
		Q = g
		goto d
	}
	if v < 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+3084)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+3080)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+3076)) = y
	iV = v & 65535
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = iV
	if w == 0 {
		goto C
	}
	qN = *(*int32)(unsafe.Add(a, uint32(f)+936))
	if qN == 0 {
		goto C
	}
	qO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+272)))
	if uint32(qO) <= uint32(qP) {
		goto ak
	}
C:
	qQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = qQ
ak:
	qR = *(*int32)(unsafe.Add(a, uint32(d)+1500))
	if qR == 65535 {
		goto al
	}
am:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if qS&1 != 0 {
		goto an
	}
ao:
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1432)))
	if qU == 0 {
		goto ap
	}
aq:
	iX = *(*int32)(unsafe.Add(a, uint32(d)+1428))
	if iX == 0 {
		goto ar
	}
	c7 = iX
as:
	iY = c7 >> 31
	G = c7 ^ iY - iY
	if G == 65536 {
		goto at
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	c9 = 0
	lc = base.I64_extend_i32_s(G)
	qY = base.B2i32(G < c9)
	if G < c9 {
		goto au
	}
	bK = lc
av:
	if bK == 0 {
		goto aw
	}
	ld = base.I64_extend_i32_s(c8)
	if c8 < 0 {
		goto ax
	}
	le = ld
ay:
	sr = base.I64_div_u_s(le<<16+int64(uint64(bK)>>1), bK)
	da = base.I32_wrap_i64(sr)
az:
	if base.B2i32(c8 < 0)^qY != 0 {
		goto aA
	}
	iZ = da
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+1436)) = iZ
	db = *(*int32)(unsafe.Add(a, uint32(d)+1416))
	dc = 0
	lf = base.I64_extend_i32_s(G)
	qZ = base.B2i32(G < dc)
	if G < dc {
		goto aC
	}
	bL = lf
aD:
	if bL == 0 {
		goto aE
	}
	lg = base.I64_extend_i32_s(db)
	if db < 0 {
		goto aF
	}
	lh = lg
aG:
	ss = base.I64_div_u_s(lh<<16+int64(uint64(bL)>>1), bL)
	dd = base.I32_wrap_i64(ss)
aH:
	if base.B2i32(db < 0)^qZ != 0 {
		goto aI
	}
	i0 = dd
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+1416)) = i0
	de = *(*int32)(unsafe.Add(a, uint32(d)+1424))
	df = 0
	li = base.I64_extend_i32_s(G)
	q0 = base.B2i32(G < df)
	if G < df {
		goto aK
	}
	bM = li
aL:
	if bM == 0 {
		goto aM
	}
	lj = base.I64_extend_i32_s(de)
	if de < 0 {
		goto aN
	}
	lk = lj
aO:
	st = base.I64_div_u_s(lk<<16+int64(uint64(bM)>>1), bM)
	dg = base.I32_wrap_i64(st)
aP:
	if base.B2i32(de < 0)^q0 != 0 {
		goto aQ
	}
	i1 = dg
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+1424)) = i1
	dh = *(*int32)(unsafe.Add(a, uint32(d)+1420))
	di = 0
	ll = base.I64_extend_i32_s(G)
	q1 = base.B2i32(G < di)
	if G < di {
		goto aS
	}
	bN = ll
aT:
	if bN == 0 {
		goto aU
	}
	lm = base.I64_extend_i32_s(dh)
	if dh < 0 {
		goto aV
	}
	ln = lm
aW:
	su = base.I64_div_u_s(ln<<16+int64(uint64(bN)>>1), bN)
	dj = base.I32_wrap_i64(su)
aX:
	if base.B2i32(dh < 0)^q1 != 0 {
		goto aY
	}
	i2 = dj
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+1420)) = i2
	dk = *(*int32)(unsafe.Add(a, uint32(d)+1428))
	dl = 0
	lo = base.I64_extend_i32_s(G)
	q2 = base.B2i32(G < dl)
	if G < dl {
		goto a0
	}
	bO = lo
a1:
	if bO == 0 {
		goto a2
	}
	lp = base.I64_extend_i32_s(dk)
	if dk < 0 {
		goto a3
	}
	lq = lp
a4:
	sv = base.I64_div_u_s(lq<<16+int64(uint64(bO)>>1), bO)
	dm = base.I32_wrap_i64(sv)
a5:
	if base.B2i32(dk < 0)^q2 != 0 {
		goto a6
	}
	i3 = dm
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+1428)) = i3
	dn = *(*int32)(unsafe.Add(a, uint32(d)+1440))
	do = 0
	lr = base.I64_extend_i32_s(G)
	q3 = base.B2i32(G < do)
	if G < do {
		goto a8
	}
	bP = lr
a9:
	if bP == 0 {
		goto ba
	}
	ls = base.I64_extend_i32_s(dn)
	if dn < 0 {
		goto bb
	}
	lt = ls
bc:
	sw = base.I64_div_u_s(lt<<16+int64(uint64(bP)>>1), bP)
	dp = base.I32_wrap_i64(sw)
bd:
	if base.B2i32(dn < 0)^q3 != 0 {
		goto be
	}
	i4 = dp
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+1440)) = i4
	dq = *(*int32)(unsafe.Add(a, uint32(d)+1444))
	dr = 0
	lu = base.I64_extend_i32_s(G)
	q4 = base.B2i32(G < dr)
	if G < dr {
		goto bg
	}
	bQ = lu
bh:
	if bQ == 0 {
		goto bi
	}
	lv = base.I64_extend_i32_s(dq)
	if dq < 0 {
		goto bj
	}
	lw = lv
bk:
	sx = base.I64_div_u_s(lw<<16+int64(uint64(bQ)>>1), bQ)
	ds = base.I32_wrap_i64(sx)
bl:
	if base.B2i32(dq < 0)^q4 != 0 {
		goto bm
	}
	i5 = ds
bn:
	i6 = i5
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+1444)) = i6 >> 16
	q5 = int32(*(*int16)(unsafe.Add(a, uint32(d)+1442)))
	*(*int32)(unsafe.Add(a, uint32(d)+1440)) = q5
	dt = *(*int32)(unsafe.Add(a, uint32(d)+2020))
	if dt != 0 {
		goto bp
	}
bq:
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+1500))
	if q != 0 {
		goto br
	}
	bF = j9
bs:
	if w|base.B2i32(bF != 65535) == 0 {
		goto bt
	}
	if base.B2i32(q == 0)|base.B2i32(bF == 65535) != 0 {
		e7 = q
		goto D
	}
	sc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = sc | 4096
	e7 = 1
D:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if 0 < bG {
		goto bu
	}
bv:
	if base.B2i32(bF != 65535)&e7 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 281489831782755
	k8 = 0
	m.StepsLeft = b - 1
	e9 = Fn13661(m, 11261256, k8, g, k8)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e9
	if e9 == 0 {
		goto E
	}
	k9 = e9 & 255
	if k9 == 163 {
		goto E
	}
	if k9 != 7 {
		goto s
	}
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	sh = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if sh != 0 {
		goto l
	}
	si = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bG == si {
		goto l
	}
	sj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	sk = *(*int32)(unsafe.Add(a, uint32(sj+bG<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = sk
l:
	sl = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if sl == 0 {
		goto s
	}
	sm = 7
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(sm)
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	sn = *(*int32)(unsafe.Add(a, uint32(d)+148))
	switch sn {
	case 0:
		fa = 1094995778
		fb = 0
		goto F
	case 1:
		goto bw
	default:
	}
	fa = 1094992451
	fb = 2
F:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fa
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(fb)
	la = 0
	m.StepsLeft = b - 1
	so = Fn13661(m, 11261216, la, g, la)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = so
s:
	sq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = sq
	Q = g
d:
	m.G0 = Q + 16
	m.StepsLeft = b
	return P
aa:
	fg = bZ + 4
	if uint32(fg) < uint32(fe+fd<<2) {
		bZ = fg
		goto Z
	}
	af = N
	goto p
a:
	m.StepsLeft = b
	return 0
ac:
	fk = b0 + 4
	if uint32(fk) < uint32(fi+fh<<2) {
		b0 = fk
		goto ab
	}
	k = aV
	goto q
ae:
	fo = b1 + 4
	if uint32(fo) < uint32(fm+fl<<2) {
		b1 = fo
		goto ad
	}
	aB = aW
	goto r
af:
	nc = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if nc != 1330926671 {
		P = 2
		Q = h
		goto d
	}
	fq = 0
	if l2 < fq {
		P = fq
		Q = h
		goto d
	}
	nd = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	ne = m.T0[nd].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1751474532, l0, 0)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if ne == 0 {
		goto bx
	}
	fs = 1
	ni = *(*int32)(unsafe.Add(a, uint32(af)+32))
	m.StepsLeft = b - 1
	ft = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	fu = ft & 255
	if fu == 142 {
		aX = fs
		goto G
	}
	if fu != 0 {
		P = ft
		Q = h
		goto d
	}
	aX = fs
G:
	nk = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	aY = m.T0[nk].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1128678962, l0, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aY
	if aY == 0 {
		goto by
	}
	if aY&255 != 142 {
		P = aY
		Q = h
		goto d
	}
	fw = 0
	nm = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	b2 = m.T0[nm].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1128678944, l0, fw)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b2
	if b2 == 0 {
		i = fw
		j = aX
		goto z
	}
	P = b2
	Q = h
	goto d
bx:
	ng = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.StepsLeft = b - 1
	fr = m.T0[ng].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if fr == 0 {
		aX = N
		goto G
	}
	P = fr
	Q = h
	goto d
by:
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+780)) = uint8(fv)
	i = fv
	j = aX
	goto z
B:
	m.StepsLeft = b - 1
	fF = Fn13677(m, l0, W+fE&255)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fF
	if fF != 0 {
		goto bz
	}
	if i != 0 {
		goto bA
	}
	fK = 0
	m.StepsLeft = b - 1
	fL = Fn13993(m, c+36, l0, fK, fK)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fL
	if fL != 0 {
		goto bB
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(fM) < 2 {
		goto H
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(fM) <= uint32(nH) {
		goto H
	}
	if j != 0 {
		goto bC
	}
	fN = 3
bD:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fN
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
ag:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ns == 2 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
bG:
	m.StepsLeft = b - 1
	nu = Fn13676(m, l0, e+76)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = nu
	nw = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if nw != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	fE = nx
	goto B
bE:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if 4 < uint32(nt) {
		goto bG
	}
	goto bF
bz:
	if j == 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
I:
	nO = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+1356)) = nO
	if j != 0 {
		goto bH
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(nP) < 2 {
		b3 = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 3
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+1272)) = 0
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1264)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+1256)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+1248)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = bI
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = nD
	fG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+1264)) = fG
	m.StepsLeft = b - 1
	fH = Fn13678(m, l0, fG)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fH
	if fH != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	fI = 1
	m.StepsLeft = b - 1
	fJ = Fn13993(m, c+108, l0, fI, fI)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fJ
	if fJ != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	goto I
bB:
	if j == 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
H:
	fO = 0
	m.StepsLeft = b - 1
	fP = Fn13993(m, c+1240, l0, fO, fO)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fP
	if fP != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	fQ = e + 40
	m.StepsLeft = b - 1
	fR = Fn13993(m, fQ, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fR
	if fR != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	m.StepsLeft = b - 1
	fS = Fn13993(m, c+108, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fS
	if fS != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	m.StepsLeft = b - 1
	fT = Fn13994(m, fQ, c+1360, c+1364, c+1368)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fT
	if fT != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nN = *(*int32)(unsafe.Add(a, uint32(c)+1252))
	if uint32(nM) <= uint32(nN) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 3
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
bC:
	fN = 2
	goto bD
J:
	if l2 < 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	if i != 0 {
		goto bI
	}
	fW = 4096
bJ:
	m.StepsLeft = b - 1
	fX = Fn13995(m, c+1372, c+1240, b3, l0, W, fW, c, l1)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fX
	if fX != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+1480))
	m.StepsLeft = b - 1
	fY = Fn13677(m, l0, nR+W)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fY
	if fY != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	m.StepsLeft = b - 1
	fZ = Fn13993(m, c+1204, l0, 0, i)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fZ
	if fZ != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	if i == 0 {
		goto bK
	}
bL:
	R = c + 3108
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	nV = m.G0
	t = nV - 16
	m.G0 = t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f0 == 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	f1 = Fn13677(m, l0, f0+W)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f1
	if f1 != 0 {
		F = N
		goto c
	}
	m.StepsLeft = b - 1
	f2 = Fn13678(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f2
	if f2 != 0 {
		F = N
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	nY = Fn13676(m, l0, t+12)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if n0 != 0 {
		F = N
		goto c
	}
	if nY != 1 {
		goto bN
	}
	b4 = t + 12
	m.StepsLeft = b - 1
	n1 = Fn13680(m, l0, b4)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if n3 != 0 {
		F = N
		goto c
	}
	m.StepsLeft = b - 1
	al = Fn13676(m, l0, b4)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if n5 != 0 {
		F = N
		goto c
	}
	f4 = 0
	m.StepsLeft = b - 1
	I = Fn13660(m, ag, 4, f4, al, f4, b4)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if n7 != 0 {
		F = I
		goto c
	}
	if al != 0 {
		goto bO
	}
bP:
	m.StepsLeft = b - 1
	f6 = Fn13677(m, l0, n1+f3)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f6
	if f6 != 0 {
		F = I
		goto c
	}
	b6 = t + 12
	m.StepsLeft = b - 1
	oc = Fn13676(m, l0, b6)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(R)+8)) = uint16(oc)
	oe = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oe != 0 {
		F = I
		goto c
	}
	m.StepsLeft = b - 1
	b7 = Fn13676(m, l0, b6)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if og != 0 {
		F = I
		goto c
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = b8
	m.StepsLeft = b - 1
	oh = Fn13660(m, ag, 4, b8, b7, b8, b6)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = oh
	oj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oj != 0 {
		F = I
		goto c
	}
	if b7 != 0 {
		goto bQ
	}
bR:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ
	m.StepsLeft = b - 1
	oB = Fn13660(m, ag, 8, aZ, al, aZ, t+12)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = oB
	oD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oD != 0 {
		F = I
		goto c
	}
	if al == 0 {
		a1 = aZ
		a2 = I
		goto t
	}
	a0 = 0
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(I+a0<<2)))
	m.StepsLeft = b - 1
	gr = Fn13677(m, l0, oF+f3)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gr
	if gr != 0 {
		F = I
		goto c
	}
	m.StepsLeft = b - 1
	gs = Fn13678(m, l0, 4)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gs
	if gs != 0 {
		F = I
		goto c
	}
	aC = oE + a0<<3
	gt = t + 12
	m.StepsLeft = b - 1
	gu = Fn13676(m, l0, gt)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gu
	oJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oJ != 0 {
		F = I
		goto c
	}
	gv = 0
	m.StepsLeft = b - 1
	oK = Fn13660(m, ag, 4, gv, gu, gv, gt)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = oK
	oM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oM != 0 {
		F = I
		goto c
	}
	oN = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = oN + 1
	oO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if oO != 0 {
		goto bT
	}
bU:
	gz = a0 + 1
	if gz != al {
		a0 = gz
		goto bS
	}
	a1 = 0
	a2 = I
t:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a1
	F = a2
c:
	m.StepsLeft = b - 1
	Fn13604(m, ag, F)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	oV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oV != 0 {
		goto bV
	}
	cg = 0
bW:
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cg
	if cg != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	oY = *(*int32)(unsafe.Add(a, uint32(c)+1532))
	m.StepsLeft = b - 1
	gA = Fn13677(m, l0, oY+W)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = gA
	if gA != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	m.StepsLeft = b - 1
	gB = Fn13993(m, e+4, l0, 0, i)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = gB
	if gB != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 256 < uint32(ch) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2020)) = ch
	gC = 0
	m.StepsLeft = b - 1
	gD = Fn13607(m, fA, 648, gC, ch, gC, e+76)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if o2 != 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a3 != 0 {
		goto bX
	}
	gN = 0
bY:
	if gN != 0 {
		goto bZ
	}
	gO = i
b0:
	if gO != 0 {
		goto m
	}
	co = c + 3048
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+1216))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	o7 = m.G0
	ah = o7 - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	cp = Fn13677(m, l0, o6+W)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cp
	if cp != 0 {
		ao = cp
		goto j
	}
	m.StepsLeft = b - 1
	gP = Fn13693(m, l0, ah+12)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if gQ != 0 {
		ao = gQ
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = 0
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(gP)
	switch gP {
	case 0:
		cq = o5
		goto K
	default:
		ao = 3
	case 3:
		goto b1
	}
j:
	m.G0 = ah + 16
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ao
m:
	aa = e + 4
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cr != 0 {
		goto b2
	}
b3:
	pi = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if pi == 0 {
		goto L
	}
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fV
	b3 = fU
	goto J
bH:
	fU = l2 & 65535
	fV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(uint32(fU) < uint32(fV))|base.B2i32(l2 <= 0) != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 6
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
bI:
	fW = 12288
	goto bJ
L:
	pj = *(*int32)(unsafe.Add(a, uint32(c)+1480))
	if pj == 0 {
		goto b5
	}
	pk = *(*int32)(unsafe.Add(a, uint32(c)+1216))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = pk
	gT = 0
	m.StepsLeft = b - 1
	gU = Fn13994(m, c+108, c+1352, gT, gT)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = gU
	if gU != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	if i != 0 {
		bg = l2
		at = c
		bh = e
		bi = l1
		bj = h
		bk = i
		bl = j
		bm = r
		bn = p
		bo = k
		bp = s
		bq = o
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		bg = l2
		at = c
		bh = e
		bi = l1
		bj = h
		bk = i
		bl = j
		bm = r
		bn = p
		bo = k
		bp = s
		bq = o
		goto u
	}
	l = c + 1180
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+1472))
	pm = *(*int32)(unsafe.Add(a, uint32(c)+1500))
	pn = m.G0
	D = pn - 16
	m.G0 = D
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	if 3 <= uint32(a4) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a4
	switch a4 - 1 {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
	if 229 < uint32(E) {
		goto v
	}
	hc = 0
	m.StepsLeft = b - 1
	hd = Fn13660(m, ai, 2, hc, E, hc, D+8)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hd
	pM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pM != 0 {
		goto k
	}
	he = E << 1
	if he == 0 {
		goto h
	}
	base.MemoryCopy(m, hd, int32(11264496), he)
h:
	if j&base.B2i32(pm != 65535) == 0 {
		goto f
	}
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = hl
	pR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if pR != 0 {
		a8 = hl
		goto M
	}
	hm = E & 3
	hn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = 0
	if 4 <= uint32(E) {
		goto b9
	}
	hv = a6
	hw = a6
ca:
	cD = hn + hw<<1
	hx = hm
	hy = hv
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	hA = hy & 65535
	if uint32(hA) < uint32(hz) {
		goto cc
	}
	cE = hA
cd:
	hB = hx - 1
	if hB != 0 {
		cD = cD + 2
		hx = hB
		hy = cE
		goto cb
	}
	cF = cE
ce:
	hC = 0
	m.StepsLeft = b - 1
	hD = Fn13607(m, ai, 2, hC, cF+1, hC, D+12)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if hE != 0 {
		a8 = hE
		goto M
	}
	hF = 1
	pT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cG = E - hF
	cH = pT + E<<(uint(hF)%32) - 2
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	hG = 1
	*(*uint16)(unsafe.Add(a, uint32(hD+pU<<(uint(hG)%32)))) = uint16(cG)
	hH = cG - hG
	if uint32(hH) < uint32(E) {
		cG = hH
		cH = cH - 2
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cF
	a8 = 0
M:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a8
	hI = a8
cg:
	if hI != 0 {
		goto k
	}
	cI = 0
ch:
	m.G0 = D + 16
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cI
	if cI != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+1500))
	if p1 != 65535 {
		bg = l2
		at = c
		bh = e
		bi = l1
		bj = h
		bk = i
		bl = j
		bm = r
		bn = p
		bo = k
		bp = s
		bq = o
		goto u
	}
	S = c + 144
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+1476))
	hJ = 0
	p2 = m.G0
	J = p2 - 16
	m.G0 = J
	p3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if p3 == hJ {
		O = 3
		goto e
	}
	if 2 <= uint32(a9) {
		goto ci
	}
	ir = c + 156
	if a9&1 == 0 {
		goto cj
	}
	base.MemoryCopy(m, ir, int32(11265472), int32(512))
ck:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a9
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cT
	is = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if is == cT {
		goto cl
	}
	iQ = is
cm:
	aJ = c + 668
	c2 = 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = aJ - 512
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(iR))))
	if base.B2i32(c3 == 0)|base.B2i32(uint32(iQ) < uint32(c3)) != 0 {
		goto N
	}
	qE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(qE+c3<<1))))
	if iS == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c2
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(iS)
co:
	iU = c2 + 1
	if iU != 257 {
		aJ = aJ + 2
		c2 = iU
		goto cn
	}
	O = 0
e:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = O
	if O != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	bg = l2
	at = c
	bh = e
	bi = l1
	bj = h
	bk = i
	bl = j
	bm = r
	bn = p
	bo = k
	bp = s
	bq = o
u:
	m.StepsLeft = b - 1
	qF = Fn13927(m, at, b3)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at)+1348)) = qF
	v = bg
	d = at
	n = bh
	f = bi
	g = bj
	w = bk
	q = bl
	x = bm
	u = bn
	y = bo
	z = bp
	A = bq
	goto b
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+2020)) = 0
	goto L
bK:
	nU = *(*int32)(unsafe.Add(a, uint32(c)+1500))
	if nU == 65535 {
		goto cp
	}
	goto bL
bM:
	a1 = 0
	a2 = N
	goto t
bN:
	a1 = 3
	a2 = N
	goto t
bO:
	b5 = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	n8 = Fn13680(m, l0, t+12)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b5+I))) = n8
	oa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oa != 0 {
		F = I
		goto c
	}
	f5 = b5 + 4
	if al<<2 != f5 {
		b5 = f5
		goto cq
	}
	goto bP
bQ:
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	f7 = ok
	b9 = N
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f8 = ol + b9<<2
	f9 = 12
	ga = 0
	m.StepsLeft = b - 1
	om = Fn13660(m, ag, f9, ga, f7, ga, t+f9)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = om
	oo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oo != 0 {
		F = I
		goto c
	}
	op = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = op + 1
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	if oq == 0 {
		goto cs
	}
	ca = 8
	gb = 0
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = *(*int32)(unsafe.Add(a, uint32(f8)))
	cb = t + 12
	m.StepsLeft = b - 1
	os = Fn13676(m, l0, cb)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ou != 0 {
		F = I
		goto c
	}
	m.StepsLeft = b - 1
	ov = Fn13676(m, l0, cb)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ox = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ox != 0 {
		F = I
		goto c
	}
	m.StepsLeft = b - 1
	oy = Fn13676(m, l0, cb)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oA != 0 {
		F = I
		goto c
	}
	cc = ca + or
	gc = base.I32_extend16_s(os)
	cd = 2
	*(*int32)(unsafe.Add(a, uint32(cc-8))) = gc << (uint(cd) % 32)
	gd = base.I32_extend16_s(oy)
	*(*int32)(unsafe.Add(a, uint32(cc))) = gd << (uint(cd) % 32)
	ge = base.I32_extend16_s(ov)
	gf = base.I32_extend16_s(ge)
	gg = base.I32_extend16_s(gd)
	if gf <= gg {
		goto cu
	}
	gh = 0
cv:
	gi = base.I32_extend16_s(gc)
	if gi <= gf {
		goto cw
	}
	ce = 0
cx:
	gj = 0
	if gg <= gj {
		goto cy
	}
	gk = gj
cz:
	if gi < 0 {
		goto cA
	}
	gl = ce
cB:
	*(*int32)(unsafe.Add(a, uint32(cc-4))) = gl
	gm = gb + 1
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	if uint32(gm) < uint32(gn) {
		ca = ca + 12
		gb = gm
		goto ct
	}
	gp = gn
cC:
	gq = b9 + 1
	if gq != b7 {
		f7 = gp
		b9 = gq
		goto cr
	}
	goto bR
cs:
	gp = 0
	goto cC
cu:
	gh = ge << (uint(cd) % 32)
	goto cv
cw:
	ce = gh
	goto cx
cy:
	gk = ce
	goto cz
cA:
	gl = gk
	goto cB
bT:
	gw = 0
	cf = gw
	gx = gw
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oP = Fn13676(m, l0, t+12)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	oR = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(oR+cf))) = oP
	oS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oS != 0 {
		F = I
		goto c
	}
	gy = gx + 1
	oT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(gy) < uint32(oT) {
		cf = cf + 4
		gx = gy
		goto cD
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn13930(m, R, ag)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cg = oX
	goto bW
bX:
	gE = a3 & 3
	if 4 <= uint32(a3) {
		goto cE
	}
	cj = N
cF:
	ck = gD + cj*648
	gH = gE
	cl = cj<<2 + c + 2024
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck
	gI = gH - 1
	if gI != 0 {
		ck = ck + 648
		gH = gI
		cl = cl + 4
		goto cG
	}
cH:
	if i != 0 {
		goto cI
	}
	gJ = 4096
cJ:
	cm = c + 2024
	cn = 0
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.StepsLeft = b - 1
	gK = Fn13995(m, o3, e+4, cn, l0, W, gJ, c, l1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = gK
	if gK != 0 {
		goto m
	}
	gL = cn + 1
	gM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(gL) < uint32(gM) {
		cm = cm + 4
		cn = gL
		goto cK
	}
	gN = base.B2i32(1 < uint32(gM))
	goto bY
cE:
	am = c + 2036
	an = gD + 1944
	gF = N
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	gG = 4
	*(*int32)(unsafe.Add(a, uint32(am-gG))) = an - 648
	*(*int32)(unsafe.Add(a, uint32(am-8))) = an - 1296
	*(*int32)(unsafe.Add(a, uint32(am-12))) = an - 1944
	ci = gF + gG
	if a3&-4 != ci {
		am = am + 16
		an = an + 2592
		gF = ci
		goto cL
	}
	if gE == 0 {
		goto cH
	}
	cj = ci
	goto cF
cI:
	gJ = 16384
	goto cJ
bZ:
	gO = 0
	goto b0
K:
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = cq
	m.StepsLeft = b - 1
	pb = Fn13684(m, l0, cq, c+3056)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	ao = pb
	goto j
b1:
	m.StepsLeft = b - 1
	gR = Fn13676(m, l0, ah+12)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if gS != 0 {
		ao = gS
		goto j
	}
	if gR == 0 {
		ao = 3
		goto j
	}
	cq = gR*3 + 2
	goto K
b2:
	pd = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	pe = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if pe != 0 {
		goto cM
	}
cN:
	pg = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	m.StepsLeft = b - 1
	Fn13604(m, pd, pg)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = 0
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(aa))) = bJ
	goto b3
cM:
	m.StepsLeft = b - 1
	Fn13686(m, cr, e+36)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	goto cN
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 3
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
k:
	pW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn13604(m, ai, pW)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	pY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn13604(m, ai, pY)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cI = p0
	goto ch
f:
	pV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hI = pV
	goto cg
b6:
	gV = a4 + W
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = gV
	m.StepsLeft = b - 1
	gW = Fn13677(m, l0, gV)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gW
	if gW != 0 {
		goto f
	}
	gX = D + 8
	m.StepsLeft = b - 1
	pp = Fn13693(m, l0, gX)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = pp
	pr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pr != 0 {
		goto f
	}
	gY = 0
	m.StepsLeft = b - 1
	gZ = Fn13660(m, ai, 2, gY, E, gY, gX)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gZ
	pt = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pt != 0 {
		goto f
	}
	pu = 0
	*(*uint16)(unsafe.Add(a, uint32(gZ))) = uint16(pu)
	pv = *(*int32)(unsafe.Add(a, uint32(l)))
	switch pv {
	case 0:
		goto cO
	case 1, 2:
		goto cP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 3
	goto f
cP:
	if uint32(E) < 2 {
		goto h
	}
	aD = 1
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = D + 8
	m.StepsLeft = b - 1
	ct = Fn13676(m, l0, g7)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pC != 0 {
		goto f
	}
	pD = *(*int32)(unsafe.Add(a, uint32(l)))
	if pD == 2 {
		goto cR
	}
	m.StepsLeft = b - 1
	pH = Fn13693(m, l0, D+8)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pJ != 0 {
		goto f
	}
	cu = pH
cS:
	if uint32(aD) < uint32(E) {
		goto cT
	}
	cy = aD
cU:
	if uint32(cy) < uint32(E) {
		aD = cy
		goto cQ
	}
	goto h
cO:
	m.StepsLeft = b - 1
	g0 = Fn13685(m, l0, E<<1-2)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g0
	if g0 != 0 {
		goto f
	}
	if 2 <= uint32(E) {
		goto cV
	}
cW:
	m.StepsLeft = b - 1
	Fn13687(m, l0)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	goto h
cV:
	cs = 2
	g1 = E - 1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(a5+1) < uint32(px) {
		goto cY
	}
	g4 = 0
	g5 = a5
cZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g5
	py = g4 & 65535
	pz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*uint16)(unsafe.Add(a, uint32(pz+cs))) = uint16(py)
	g6 = g1 - 1
	if g6 != 0 {
		cs = cs + 2
		g1 = g6
		goto cX
	}
	goto cW
cY:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	g3 = 8
	g4 = g2<<(uint(g3)%32) | int32(uint32(g2)>>(uint(g3)%32))
	g5 = a5 + 2
	goto cZ
cR:
	m.StepsLeft = b - 1
	pE = Fn13676(m, l0, g7)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	pG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pG == 0 {
		cu = pE
		goto cS
	}
	goto f
cT:
	g8 = 65535
	if uint32(cu^g8) < uint32(ct) {
		goto c0
	}
	g9 = cu
c1:
	pK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cv = ct
	cw = 0
	cx = pK + aD<<1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(cx))) = uint16(cv)
	ha = cw + 1
	hb = ha + aD
	if uint32(E) <= uint32(hb) {
		goto c3
	}
	if uint32(cw) < uint32(g9) {
		cv = cv + 1
		cw = ha
		cx = cx + 2
		goto c2
	}
c3:
	cy = hb
	goto cU
c0:
	g9 = ct ^ g8
	goto c1
v:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 3
	goto k
b8:
	if 87 < uint32(E) {
		goto v
	}
	hi = 0
	m.StepsLeft = b - 1
	hj = Fn13660(m, ai, 2, hi, E, hi, D+8)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hj
	pQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pQ != 0 {
		goto k
	}
	hk = E << 1
	if hk == 0 {
		goto h
	}
	base.MemoryCopy(m, hj, int32(11265296), hk)
	goto h
b7:
	if 166 < uint32(E) {
		goto v
	}
	hf = 0
	m.StepsLeft = b - 1
	hg = Fn13660(m, ai, 2, hf, E, hf, D+8)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hg
	pO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pO != 0 {
		goto k
	}
	hh = E << 1
	if hh == 0 {
		goto h
	}
	base.MemoryCopy(m, hg, int32(11264960), hh)
	goto h
b9:
	ap = hn
	ho = a6
	hp = a6
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(ap+6))))
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(ap+4))))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(ap+2))))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	hu = ho & 65535
	if uint32(hu) < uint32(ht) {
		goto c5
	}
	cz = hu
c6:
	if uint32(cz) < uint32(hs) {
		goto c7
	}
	cA = cz
c8:
	if uint32(cA) < uint32(hr) {
		goto c9
	}
	cB = cA
da:
	if uint32(cB) < uint32(hq) {
		goto db
	}
	a7 = cB
dc:
	cC = hp + 4
	if E&-4 != cC {
		ap = ap + 8
		ho = a7
		hp = cC
		goto c4
	}
	if hm == 0 {
		cF = a7
		goto ce
	}
	hv = a7
	hw = cC
	goto ca
c5:
	cz = ht
	goto c6
c7:
	cA = hs
	goto c8
c9:
	cB = hr
	goto da
db:
	a7 = hq
	goto dc
cc:
	cE = hz
	goto cd
ci:
	aq = c + 156
	base.MemoryFill(m, aq, int32(0), int32(1024))
	hK = a9 + W
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = hK
	m.StepsLeft = b - 1
	cJ = Fn13677(m, l0, hK)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cJ
	if cJ != 0 {
		O = cJ
		goto e
	}
	hL = J + 8
	m.StepsLeft = b - 1
	p5 = Fn13693(m, l0, hL)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = p5
	hM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hM != 0 {
		O = hM
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn13693(m, l0, hL)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hN != 0 {
		O = hN
		goto e
	}
	aE = c + 668
	p8 = *(*int32)(unsafe.Add(a, uint32(S)))
	switch p8 & 127 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
		O = 3
		goto e
	}
n:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if qs&128 == 0 {
		goto df
	}
	m.StepsLeft = b - 1
	ih = Fn13693(m, l0, J+8)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ii|base.B2i32(ih == 0) != 0 {
		O = ii
		goto e
	}
	ij = 0
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = J + 8
	m.StepsLeft = b - 1
	qv = Fn13693(m, l0, ik)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if il != 0 {
		O = il
		goto e
	}
	m.StepsLeft = b - 1
	im = Fn13676(m, l0, ik)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if in != 0 {
		O = in
		goto e
	}
	io = qv << 1
	*(*uint16)(unsafe.Add(a, uint32(aq+io))) = uint16(im)
	if L == 0 {
		goto O
	}
	qy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cR = qy
	cS = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	if im == qz {
		goto di
	}
	ip = cS + 1
	if L != ip {
		cR = cR + 2
		cS = ip
		goto dh
	}
O:
	iq = ij + 1
	if iq != ih {
		ij = iq
		goto dg
	}
	O = 0
	goto e
de:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = hX
	if ab == hX {
		goto n
	}
	ac = 1
	hY = hJ
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = J + 8
	m.StepsLeft = b - 1
	cM = Fn13693(m, l0, hZ)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if h0 != 0 {
		O = h0
		goto e
	}
	m.StepsLeft = b - 1
	bc = Fn13693(m, l0, hZ)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if h1 != 0 {
		O = h1
		goto e
	}
	cN = bc + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(h2) <= uint32(bc) {
		goto dk
	}
	h3 = h2
dl:
	cO = cN + ac
	if uint32(cO) <= uint32(ac) {
		goto P
	}
	if bc&1 == 0 {
		goto dm
	}
	cP = ac
	cQ = cM
dn:
	if bc == 0 {
		goto P
	}
	h7 = 1
	h8 = cP << (uint(h7) % 32)
	h9 = S + cQ<<(uint(h7)%32)
	ar = 0
	aH = cP
	bd = cQ
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(255 < uint32(bd))|base.B2i32(uint32(L) <= uint32(aH)) == 0 {
		goto dp
	}
dq:
	ib = 1
	ic = aH + ib
	if base.B2i32(255 < uint32(bd+ib))|base.B2i32(uint32(L) <= uint32(ic)) == 0 {
		goto dr
	}
ds:
	lb = 2
	ie = aH + lb
	if ie != cO {
		ar = ar + 4
		aH = ie
		bd = bd + lb
		goto do
	}
P:
	ig = hY + 1
	if ig != ab {
		ac = cO
		hY = ig
		goto dj
	}
	if uint32(h3) < 257 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 256
	goto n
dd:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ab + 1
	m.StepsLeft = b - 1
	cK = Fn13685(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cK
	if cK != 0 {
		O = cK
		goto e
	}
	if ab == 0 {
		goto w
	}
	hO = 1
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ab != hO {
		goto dt
	}
	bb = hO
	hU = cL
du:
	if uint32(L) <= uint32(bb) {
		goto w
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	hV = 1
	hW = qg << (uint(hV) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aE+hW))) = uint16(bb)
	qh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(qh+bb<<(uint(hV)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(hW+aq))) = uint16(qi)
w:
	m.StepsLeft = b - 1
	Fn13687(m, l0)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	goto n
dt:
	aF = 0
	ba = 2
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = aF + cL
	hQ = aF + 1
	if uint32(hQ) < uint32(L) {
		goto dw
	}
dx:
	aG = aF + 2
	if uint32(aG) < uint32(L) {
		goto dy
	}
dz:
	if aG != ab&254 {
		aF = aG
		ba = ba + 4
		goto dv
	}
	if ab&1 == 0 {
		goto w
	}
	bb = aF + 3
	hU = aG + cL
	goto du
dw:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	hR = qa << 1
	*(*uint16)(unsafe.Add(a, uint32(aE+hR))) = uint16(hQ)
	qb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(qb+ba))))
	*(*uint16)(unsafe.Add(a, uint32(aq+hR))) = uint16(qc)
	goto dx
dy:
	hS = 1
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(hP+hS))))
	hT = qd << (uint(hS) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aE+hT))) = uint16(aG)
	qe = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(qe+ba+2))))
	*(*uint16)(unsafe.Add(a, uint32(hT+aq))) = uint16(qf)
	goto dz
dk:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cN
	h3 = cN
	goto dl
dm:
	if uint32(ac) < uint32(L) {
		goto dA
	}
dB:
	h6 = 1
	cP = ac + h6
	cQ = cM + h6
	goto dn
dA:
	h4 = 1
	h5 = cM << (uint(h4) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aE+h5))) = uint16(ac)
	qm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(qm+ac<<(uint(h4)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h5+aq))) = uint16(qn)
	goto dB
dp:
	ia = ar + h9
	*(*uint16)(unsafe.Add(a, uint32(ia+524))) = uint16(aH)
	qo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(qo+h8+ar))))
	*(*uint16)(unsafe.Add(a, uint32(ia+12))) = uint16(qp)
	goto dq
dr:
	id = ar + h9
	*(*uint16)(unsafe.Add(a, uint32(id+526))) = uint16(ic)
	qq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qr = int32(*(*uint16)(unsafe.Add(a, uint32(qq+h8+ar+2))))
	*(*uint16)(unsafe.Add(a, uint32(id+14))) = uint16(qr)
	goto ds
df:
	qt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	O = qt
	goto e
di:
	*(*uint16)(unsafe.Add(a, uint32(io+aE))) = uint16(cS)
	goto O
cj:
	base.MemoryCopy(m, ir, int32(11261696), int32(512))
	goto ck
cl:
	be = 0
	if L == be {
		aI = be
		goto Q
	}
	it = L & 3
	iu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	iv = 0
	if 4 <= uint32(L) {
		goto dC
	}
	iD = be
	iE = iv
dD:
	cY = iu + iE<<1
	iF = it
	iG = iD
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	iI = iG & 65535
	if uint32(iI) < uint32(iH) {
		goto dF
	}
	cZ = iI
dG:
	iJ = iF - 1
	if iJ != 0 {
		cY = cY + 2
		iF = iJ
		iG = cZ
		goto dE
	}
	aI = cZ
Q:
	iK = 0
	m.StepsLeft = b - 1
	iL = Fn13607(m, qA, 2, iK, aI+1, iK, J+12)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if iM != 0 {
		O = iM
		goto e
	}
	if L != 0 {
		goto dH
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aI
	iQ = aI
	goto cm
dC:
	as = iu
	iw = be
	ix = iv
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(as+6))))
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(as+4))))
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(as+2))))
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	iC = iw & 65535
	if uint32(iC) < uint32(iB) {
		goto dK
	}
	cU = iC
dL:
	if uint32(cU) < uint32(iA) {
		goto dM
	}
	cV = cU
dN:
	if uint32(cV) < uint32(iz) {
		goto dO
	}
	cW = cV
dP:
	if uint32(cW) < uint32(iy) {
		goto dQ
	}
	bf = cW
dR:
	cX = ix + 4
	if L&-4 != cX {
		as = as + 8
		iw = bf
		ix = cX
		goto dJ
	}
	if it == 0 {
		aI = bf
		goto Q
	}
	iD = bf
	iE = cX
	goto dD
dK:
	cU = iB
	goto dL
dM:
	cV = iA
	goto dN
dO:
	cW = iz
	goto dP
dQ:
	bf = iy
	goto dR
dF:
	cZ = iH
	goto dG
dH:
	iN = 1
	qC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c0 = L - iN
	c1 = qC + L<<(uint(iN)%32) - 2
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	iO = 1
	*(*uint16)(unsafe.Add(a, uint32(iL+qD<<(uint(iO)%32)))) = uint16(c0)
	iP = c0 - iO
	if uint32(iP) < uint32(L) {
		c0 = iP
		c1 = c1 - 2
		goto dS
	}
	goto dI
N:
	iT = 0
	*(*uint16)(unsafe.Add(a, uint32(iR))) = uint16(iT)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(iT)
	goto co
ah:
	qH = *(*int32)(unsafe.Add(a, uint32(c4)+28))
	qI = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if qI != 0 {
		goto dT
	}
dU:
	qK = *(*int32)(unsafe.Add(a, uint32(n)+68))
	m.StepsLeft = b - 1
	Fn13604(m, qH, qK)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto ai
dT:
	m.StepsLeft = b - 1
	Fn13686(m, c4, n+72)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	goto dU
aj:
	qM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = qM
	P = 0
	Q = g
	goto d
al:
	if x == 0 {
		P = 11
		Q = g
		goto d
	}
	goto am
an:
	m.StepsLeft = b - 1
	c6 = Fn13766(m, f, int32(uint32(v)>>16))
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c6
	if c6 != 0 {
		P = c6
		Q = g
		goto d
	}
	goto ao
ap:
	if q != 0 {
		goto dV
	}
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	iW = qV
dW:
	*(*int32)(unsafe.Add(a, uint32(d)+1436)) = iW
	goto aq
dV:
	iW = 1000
	goto dW
ar:
	qW = *(*int32)(unsafe.Add(a, uint32(d)+1424))
	c7 = qW
	goto as
at:
	qX = *(*int32)(unsafe.Add(a, uint32(d)+1444))
	i6 = qX
	goto bo
au:
	bK = 0 - lc
	goto av
aw:
	da = 2147483647
	goto az
ax:
	le = 0 - ld
	goto ay
aA:
	iZ = c9 - da
	goto aB
aC:
	bL = 0 - lf
	goto aD
aE:
	dd = 2147483647
	goto aH
aF:
	lh = 0 - lg
	goto aG
aI:
	i0 = dc - dd
	goto aJ
aK:
	bM = 0 - li
	goto aL
aM:
	dg = 2147483647
	goto aP
aN:
	lk = 0 - lj
	goto aO
aQ:
	i1 = df - dg
	goto aR
aS:
	bN = 0 - ll
	goto aT
aU:
	dj = 2147483647
	goto aX
aV:
	ln = 0 - lm
	goto aW
aY:
	i2 = di - dj
	goto aZ
a0:
	bO = 0 - lo
	goto a1
a2:
	dm = 2147483647
	goto a5
a3:
	lq = 0 - lp
	goto a4
a6:
	i3 = dl - dm
	goto a7
a8:
	bP = 0 - lr
	goto a9
ba:
	dp = 2147483647
	goto bd
bb:
	lt = 0 - ls
	goto bc
be:
	i4 = do - dp
	goto bf
bg:
	bQ = 0 - lu
	goto bh
bi:
	ds = 2147483647
	goto bl
bj:
	lw = 0 - lv
	goto bk
bm:
	i5 = dr - ds
	goto bn
bp:
	U = d + 1416
	du = dt<<2 + d + 2020
	i7 = dt
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(du)))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+60)))
	if q6 != 0 {
		goto dY
	}
	sL = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+52)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(B)+44)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(d)+1440))
	*(*int64)(unsafe.Add(a, uint32(B)+68)) = sN
	rh = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = rh
R:
	jY = *(*int32)(unsafe.Add(a, uint32(B)+56))
	if jY == 0 {
		goto dZ
	}
	eg = jY
d0:
	jZ = eg >> 31
	H = eg ^ jZ - jZ
	if H == 65536 {
		goto d1
	}
	eh = *(*int32)(unsafe.Add(a, uint32(B)+64))
	ei = 0
	mw = base.I64_extend_i32_s(H)
	rk = base.B2i32(H < ei)
	if H < ei {
		goto d2
	}
	bS = mw
d3:
	if bS == 0 {
		goto d4
	}
	mx = base.I64_extend_i32_s(eh)
	if eh < 0 {
		goto d5
	}
	my = mx
d6:
	sO = base.I64_div_u_s(my<<16+int64(uint64(bS)>>1), bS)
	ej = base.I32_wrap_i64(sO)
d7:
	if base.B2i32(eh < 0)^rk != 0 {
		goto d8
	}
	j0 = ej
d9:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = j0
	ek = *(*int32)(unsafe.Add(a, uint32(B)+44))
	el = 0
	mz = base.I64_extend_i32_s(H)
	rl = base.B2i32(H < el)
	if H < el {
		goto ea
	}
	bT = mz
eb:
	if bT == 0 {
		goto ec
	}
	mA = base.I64_extend_i32_s(ek)
	if ek < 0 {
		goto ed
	}
	mB = mA
ee:
	sP = base.I64_div_u_s(mB<<16+int64(uint64(bT)>>1), bT)
	em = base.I32_wrap_i64(sP)
ef:
	if base.B2i32(ek < 0)^rl != 0 {
		goto eg
	}
	j1 = em
eh:
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = j1
	en = *(*int32)(unsafe.Add(a, uint32(B)+52))
	eo = 0
	mC = base.I64_extend_i32_s(H)
	rm = base.B2i32(H < eo)
	if H < eo {
		goto ei
	}
	bU = mC
ej:
	if bU == 0 {
		goto ek
	}
	mD = base.I64_extend_i32_s(en)
	if en < 0 {
		goto el
	}
	mE = mD
em:
	sQ = base.I64_div_u_s(mE<<16+int64(uint64(bU)>>1), bU)
	ep = base.I32_wrap_i64(sQ)
en:
	if base.B2i32(en < 0)^rm != 0 {
		goto eo
	}
	j2 = ep
ep:
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = j2
	eq = *(*int32)(unsafe.Add(a, uint32(B)+48))
	er = 0
	mF = base.I64_extend_i32_s(H)
	rn = base.B2i32(H < er)
	if H < er {
		goto eq
	}
	bV = mF
er:
	if bV == 0 {
		goto es
	}
	mG = base.I64_extend_i32_s(eq)
	if eq < 0 {
		goto et
	}
	mH = mG
eu:
	sR = base.I64_div_u_s(mH<<16+int64(uint64(bV)>>1), bV)
	es = base.I32_wrap_i64(sR)
ev:
	if base.B2i32(eq < 0)^rn != 0 {
		goto ew
	}
	j3 = es
ex:
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = j3
	et = *(*int32)(unsafe.Add(a, uint32(B)+56))
	eu = 0
	mI = base.I64_extend_i32_s(H)
	ro = base.B2i32(H < eu)
	if H < eu {
		goto ey
	}
	bW = mI
ez:
	if bW == 0 {
		goto eA
	}
	mJ = base.I64_extend_i32_s(et)
	if et < 0 {
		goto eB
	}
	mK = mJ
eC:
	sS = base.I64_div_u_s(mK<<16+int64(uint64(bW)>>1), bW)
	ev = base.I32_wrap_i64(sS)
eD:
	if base.B2i32(et < 0)^ro != 0 {
		goto eE
	}
	j4 = ev
eF:
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = j4
	ew = *(*int32)(unsafe.Add(a, uint32(B)+68))
	ex = 0
	mL = base.I64_extend_i32_s(H)
	rp = base.B2i32(H < ex)
	if H < ex {
		goto eG
	}
	bX = mL
eH:
	if bX == 0 {
		goto eI
	}
	mM = base.I64_extend_i32_s(ew)
	if ew < 0 {
		goto eJ
	}
	mN = mM
eK:
	sT = base.I64_div_u_s(mN<<16+int64(uint64(bX)>>1), bX)
	ey = base.I32_wrap_i64(sT)
eL:
	if base.B2i32(ew < 0)^rp != 0 {
		goto eM
	}
	j5 = ey
eN:
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = j5
	ez = *(*int32)(unsafe.Add(a, uint32(B)+72))
	eA = 0
	mO = base.I64_extend_i32_s(H)
	rq = base.B2i32(H < eA)
	if H < eA {
		goto eO
	}
	bY = mO
eP:
	if bY == 0 {
		goto eQ
	}
	mP = base.I64_extend_i32_s(ez)
	if ez < 0 {
		goto eR
	}
	mQ = mP
eS:
	sU = base.I64_div_u_s(mQ<<16+int64(uint64(bY)>>1), bY)
	eB = base.I32_wrap_i64(sU)
eT:
	if base.B2i32(ez < 0)^rq != 0 {
		goto eU
	}
	j6 = eB
eV:
	j7 = j6
eW:
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = j7 >> 16
	rr = int32(*(*int16)(unsafe.Add(a, uint32(B)+70)))
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = rr
	j8 = i7 - 1
	if j8 != 0 {
		du = du - 4
		i7 = j8
		goto dX
	}
	goto bq
dY:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1432)))
	if q7 == 0 {
		goto R
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	if 2 <= uint32(dv) {
		goto eX
	}
	C = 1
eY:
	dx = 0
	Y = B + 44
	if base.B2i32(U == dx)|base.B2i32(Y == dx) == dx {
		goto eZ
	}
e0:
	aN = B + 68
	dT = 0
	if base.B2i32(aN == dT)|base.B2i32(U == dT) == dT {
		goto e1
	}
e2:
	eb = *(*int32)(unsafe.Add(a, uint32(B)+64))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	bw = 0
	mr = base.I64_extend_i32_s(C)
	rg = base.B2i32(C < bw)
	if C < bw {
		goto e3
	}
	bR = mr
e4:
	if bR == 0 {
		goto e5
	}
	ms = base.I64_extend_i32_s(ec)
	if ec < 0 {
		goto e6
	}
	mt = ms
e7:
	mu = base.I64_extend_i32_s(eb)
	if eb < 0 {
		goto e8
	}
	mv = mu
e9:
	sK = base.I64_div_u_s(mt*mv+int64(uint64(bR)>>1), bR)
	ed = base.I32_wrap_i64(sK)
fa:
	ee = 0
	jV = eb>>31 | 1
	if ec < ee {
		goto fb
	}
	ef = jV
fc:
	if C < bw {
		goto fd
	}
	jW = ef
fe:
	if jW < 0 {
		goto ff
	}
	jX = ed
fg:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = jX
	goto R
eX:
	dw = *(*int32)(unsafe.Add(a, uint32(B)+64))
	if uint32(dv) < uint32(dw) {
		goto fh
	}
	i8 = dw
fi:
	if uint32(dw) <= 1 {
		goto fj
	}
	i9 = i8
fk:
	C = i9
	goto eY
fh:
	i8 = dv
	goto fi
fj:
	i9 = 1
	goto fk
eZ:
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	ja = 2147483647
	lx = base.I64_extend_i32_s(C << 16)
	q8 = base.B2i32(C < 0)
	if C < 0 {
		goto fl
	}
	K = lx
fm:
	av = base.B2i32(K == 0)
	if av == 0 {
		goto fn
	}
	dy = ja
fo:
	jb = 0
	dz = aK>>31 | 1
	jc = jb - dz
	if au < jb {
		goto fp
	}
	dA = dz
fq:
	aw = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if av == 0 {
		goto fr
	}
	dB = ja
fs:
	dC = 0
	dD = aL>>31 | 1
	jd = dC - dD
	if aw < dC {
		goto ft
	}
	dE = dD
fu:
	ad = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	je = 2147483647
	if av == 0 {
		goto fv
	}
	dF = je
fw:
	jf = 0
	if ad < jf {
		goto fx
	}
	dG = dz
fy:
	q9 = base.B2i32(C < 0)
	if C < 0 {
		goto fz
	}
	jg = dG
fA:
	ax = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if av == 0 {
		goto fB
	}
	dH = je
fC:
	jh = 0
	if ax < jh {
		goto fD
	}
	dI = dD
fE:
	ra = base.B2i32(C < 0)
	if C < 0 {
		goto fF
	}
	ji = dI
fG:
	jj = 0
	aM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	jk = 2147483647
	if av == jj {
		goto fH
	}
	dJ = jk
fI:
	br = 0
	bs = aM>>31 | 1
	dK = br - bs
	if au < br {
		goto fJ
	}
	dL = bs
fK:
	if C < 0 {
		goto fL
	}
	jl = dL
fM:
	if jl < 0 {
		goto fN
	}
	jm = dJ
fO:
	ay = *(*int32)(unsafe.Add(a, uint32(U)+12))
	jn = 0
	if C < 0 {
		goto fP
	}
	jo = dA
fQ:
	if jo < 0 {
		goto fR
	}
	jp = dy
fS:
	if C < 0 {
		goto fT
	}
	jq = dE
fU:
	if jq < 0 {
		goto fV
	}
	jr = dB
fW:
	js = 0
	if jg < js {
		goto fX
	}
	jt = dF
fY:
	if ji < jj {
		goto fZ
	}
	ju = dH
f0:
	if av == 0 {
		goto f1
	}
	dM = jk
f2:
	az = 0
	rb = base.B2i32(ay < az)
	if ay < az {
		goto f3
	}
	bt = 1
f4:
	jv = az - bt
	if aw < 0 {
		goto f5
	}
	dN = bt
f6:
	rc = base.B2i32(C < 0)
	if C < 0 {
		goto f7
	}
	jw = dN
f8:
	if jw < 0 {
		goto f9
	}
	jx = dM
ga:
	if K == 0 {
		goto gb
	}
	jB = 0
	lW = int64(uint64(K) >> 1)
	lX = base.I64_extend_i32_s(aM)
	if aM < jB {
		goto gc
	}
	lY = lX
gd:
	lZ = base.I64_extend_i32_s(ad)
	rd = base.B2i32(ad < 0)
	if ad < 0 {
		goto ge
	}
	l5 = lZ
gf:
	sE = base.I64_div_u_s(lW+lY*l5, K)
	jC = base.I32_wrap_i64(sE)
	if ad < 0 {
		goto gg
	}
	dP = bs
gh:
	if C < 0 {
		goto gi
	}
	jD = dP
gj:
	if jD < 0 {
		goto gk
	}
	jE = jC
gl:
	l6 = base.I64_extend_i32_s(ay)
	if ay < az {
		goto gm
	}
	l7 = l6
gn:
	l8 = base.I64_extend_i32_s(ax)
	if ax < 0 {
		goto gp
	}
	l9 = l8
gq:
	sF = base.I64_div_u_s(lW+l7*l9, K)
	jF = jE
	dQ = base.I32_wrap_i64(sF)
gr:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = jm + jx
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = jt + ju
	*(*int32)(unsafe.Add(a, uint32(Y))) = jp + jr
	dR = 0
	if ax < dR {
		goto gs
	}
	dS = bt
gt:
	if C < 0 {
		goto gu
	}
	jG = dS
gv:
	if jG < 0 {
		goto gw
	}
	jH = dQ
gx:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = jH + jF
	goto e0
fl:
	K = 0 - lx
	goto fm
fn:
	ly = base.I64_extend_i32_s(au)
	if au < 0 {
		goto gy
	}
	lz = ly
gz:
	lA = base.I64_extend_i32_s(aK)
	if aK < 0 {
		goto gA
	}
	lB = lA
gB:
	sy = base.I64_div_u_s(lz*lB+int64(uint64(K)>>1), K)
	dy = base.I32_wrap_i64(sy)
	goto fo
gy:
	lz = 0 - ly
	goto gz
gA:
	lB = 0 - lA
	goto gB
fp:
	dA = jc
	goto fq
fr:
	lC = base.I64_extend_i32_s(aw)
	if aw < 0 {
		goto gC
	}
	lD = lC
gD:
	lE = base.I64_extend_i32_s(aL)
	if aL < 0 {
		goto gE
	}
	lF = lE
gF:
	sz = base.I64_div_u_s(lD*lF+int64(uint64(K)>>1), K)
	dB = base.I32_wrap_i64(sz)
	goto fs
gC:
	lD = 0 - lC
	goto gD
gE:
	lF = 0 - lE
	goto gF
ft:
	dE = jd
	goto fu
fv:
	lG = base.I64_extend_i32_s(ad)
	if ad < 0 {
		goto gG
	}
	lH = lG
gH:
	lI = base.I64_extend_i32_s(aK)
	if aK < 0 {
		goto gI
	}
	lJ = lI
gJ:
	sA = base.I64_div_u_s(lH*lJ+int64(uint64(K)>>1), K)
	dF = base.I32_wrap_i64(sA)
	goto fw
gG:
	lH = 0 - lG
	goto gH
gI:
	lJ = 0 - lI
	goto gJ
fx:
	dG = jc
	goto fy
fz:
	jg = jf - dG
	goto fA
fB:
	lK = base.I64_extend_i32_s(ax)
	if ax < 0 {
		goto gK
	}
	lL = lK
gL:
	lM = base.I64_extend_i32_s(aL)
	if aL < 0 {
		goto gM
	}
	lN = lM
gN:
	sB = base.I64_div_u_s(lL*lN+int64(uint64(K)>>1), K)
	dH = base.I32_wrap_i64(sB)
	goto fC
gK:
	lL = 0 - lK
	goto gL
gM:
	lN = 0 - lM
	goto gN
fD:
	dI = jd
	goto fE
fF:
	ji = jh - dI
	goto fG
fH:
	lO = base.I64_extend_i32_s(aM)
	if aM < 0 {
		goto gO
	}
	lP = lO
gP:
	lQ = base.I64_extend_i32_s(au)
	if au < 0 {
		goto gQ
	}
	lR = lQ
gR:
	sC = base.I64_div_u_s(lP*lR+int64(uint64(K)>>1), K)
	dJ = base.I32_wrap_i64(sC)
	goto fI
gO:
	lP = 0 - lO
	goto gP
gQ:
	lR = 0 - lQ
	goto gR
fJ:
	dL = dK
	goto fK
fL:
	jl = br - dL
	goto fM
fN:
	jm = br - dJ
	goto fO
fP:
	jo = jn - dA
	goto fQ
fR:
	jp = jn - dy
	goto fS
fT:
	jq = dC - dE
	goto fU
fV:
	jr = 0 - dB
	goto fW
fX:
	jt = js - dF
	goto fY
fZ:
	ju = 0 - dH
	goto f0
f1:
	lS = base.I64_extend_i32_s(ay)
	if ay < 0 {
		goto gS
	}
	lT = lS
gT:
	lU = base.I64_extend_i32_s(aw)
	if aw < 0 {
		goto gU
	}
	lV = lU
gV:
	sD = base.I64_div_u_s(lT*lV+int64(uint64(K)>>1), K)
	dM = base.I32_wrap_i64(sD)
	goto f2
gS:
	lT = 0 - lS
	goto gT
gU:
	lV = 0 - lU
	goto gV
f3:
	bt = -1
	goto f4
f5:
	dN = jv
	goto f6
f7:
	jw = az - dN
	goto f8
f9:
	jx = az - dM
	goto ga
gb:
	jy = 0
	if ad < jy {
		goto gW
	}
	dO = bs
gX:
	if C < 0 {
		goto gY
	}
	jz = dO
gZ:
	if jz < 0 {
		goto g0
	}
	jA = 2147483647
g1:
	jF = jA
	dQ = 2147483647
	goto gr
gW:
	dO = dK
	goto gX
gY:
	jz = jy - dO
	goto gZ
g0:
	jA = -2147483647
	goto g1
gc:
	lY = 0 - lX
	goto gd
ge:
	l5 = 0 - lZ
	goto gf
gg:
	dP = dK
	goto gh
gi:
	jD = 0 - dP
	goto gj
gk:
	jE = jB - jC
	goto gl
gm:
	l7 = 0 - l6
	goto gn
gp:
	l9 = 0 - l8
	goto gq
gs:
	dS = jv
	goto gt
gu:
	jG = dR - dS
	goto gv
gw:
	jH = dR - dQ
	goto gx
e1:
	dU = *(*int32)(unsafe.Add(a, uint32(U)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	jI = 2147483647
	ma = base.I64_extend_i32_s(C << 16)
	re = base.B2i32(C < 0)
	if C < 0 {
		goto g2
	}
	X = ma
g3:
	bu = base.B2i32(X == 0)
	if bu == 0 {
		goto g4
	}
	dV = jI
g5:
	dW = 0
	dX = aO>>31 | 1
	jJ = dW - dX
	if dU < dW {
		goto g6
	}
	dY = dX
g7:
	if C < 0 {
		goto g8
	}
	jK = dY
g9:
	jL = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if jK < jL {
		goto ha
	}
	jM = dV
hb:
	if bu == 0 {
		goto hc
	}
	d0 = jI
hd:
	bv = 0
	d1 = aP>>31 | 1
	jN = bv - d1
	if dZ < bv {
		goto he
	}
	d2 = d1
hf:
	rf = base.B2i32(C < 0)
	if C < 0 {
		goto hg
	}
	jO = d2
hh:
	if jO < 0 {
		goto hi
	}
	jP = d0
hj:
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	jQ = 2147483647
	if bu == 0 {
		goto hk
	}
	d4 = jQ
hl:
	d5 = 0
	if d3 < d5 {
		goto hm
	}
	d6 = dX
hn:
	if C < 0 {
		goto ho
	}
	jR = d6
hp:
	if jR < 0 {
		goto hq
	}
	jS = d4
hr:
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bu == 0 {
		goto hs
	}
	d8 = jQ
ht:
	*(*int32)(unsafe.Add(a, uint32(aN))) = jM + jP
	d9 = 0
	if d7 < d9 {
		goto hu
	}
	ea = d1
hv:
	if C < 0 {
		goto hw
	}
	jT = ea
hx:
	if jT < 0 {
		goto hy
	}
	jU = d8
hz:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = jU + jS
	goto e2
g2:
	X = 0 - ma
	goto g3
g4:
	mb = base.I64_extend_i32_s(dU)
	if dU < 0 {
		goto hA
	}
	mc = mb
hB:
	md = base.I64_extend_i32_s(aO)
	if aO < 0 {
		goto hC
	}
	me = md
hD:
	sG = base.I64_div_u_s(mc*me+int64(uint64(X)>>1), X)
	dV = base.I32_wrap_i64(sG)
	goto g5
hA:
	mc = 0 - mb
	goto hB
hC:
	me = 0 - md
	goto hD
g6:
	dY = jJ
	goto g7
g8:
	jK = dW - dY
	goto g9
ha:
	jM = jL - dV
	goto hb
hc:
	mf = base.I64_extend_i32_s(dZ)
	if dZ < 0 {
		goto hE
	}
	mg = mf
hF:
	mh = base.I64_extend_i32_s(aP)
	if aP < 0 {
		goto hG
	}
	mi = mh
hH:
	sH = base.I64_div_u_s(mg*mi+int64(uint64(X)>>1), X)
	d0 = base.I32_wrap_i64(sH)
	goto hd
hE:
	mg = 0 - mf
	goto hF
hG:
	mi = 0 - mh
	goto hH
he:
	d2 = jN
	goto hf
hg:
	jO = bv - d2
	goto hh
hi:
	jP = bv - d0
	goto hj
hk:
	mj = base.I64_extend_i32_s(d3)
	if d3 < 0 {
		goto hI
	}
	mk = mj
hJ:
	ml = base.I64_extend_i32_s(aO)
	if aO < 0 {
		goto hK
	}
	mm = ml
hL:
	sI = base.I64_div_u_s(mk*mm+int64(uint64(X)>>1), X)
	d4 = base.I32_wrap_i64(sI)
	goto hl
hI:
	mk = 0 - mj
	goto hJ
hK:
	mm = 0 - ml
	goto hL
hm:
	d6 = jJ
	goto hn
ho:
	jR = d5 - d6
	goto hp
hq:
	jS = d5 - d4
	goto hr
hs:
	mn = base.I64_extend_i32_s(d7)
	if d7 < 0 {
		goto hM
	}
	mo = mn
hN:
	mp = base.I64_extend_i32_s(aP)
	if aP < 0 {
		goto hO
	}
	mq = mp
hP:
	sJ = base.I64_div_u_s(mo*mq+int64(uint64(X)>>1), X)
	d8 = base.I32_wrap_i64(sJ)
	goto ht
hM:
	mo = 0 - mn
	goto hN
hO:
	mq = 0 - mp
	goto hP
hu:
	ea = jN
	goto hv
hw:
	jT = d9 - ea
	goto hx
hy:
	jU = d9 - d8
	goto hz
e3:
	bR = 0 - mr
	goto e4
e5:
	ed = 2147483647
	goto fa
e6:
	mt = 0 - ms
	goto e7
e8:
	mv = 0 - mu
	goto e9
fb:
	ef = ee - jV
	goto fc
fd:
	jW = ee - ef
	goto fe
ff:
	jX = bw - ed
	goto fg
dZ:
	ri = *(*int32)(unsafe.Add(a, uint32(B)+52))
	eg = ri
	goto d0
d1:
	rj = *(*int32)(unsafe.Add(a, uint32(B)+72))
	j7 = rj
	goto eW
d2:
	bS = 0 - mw
	goto d3
d4:
	ej = 2147483647
	goto d7
d5:
	my = 0 - mx
	goto d6
d8:
	j0 = ei - ej
	goto d9
ea:
	bT = 0 - mz
	goto eb
ec:
	em = 2147483647
	goto ef
ed:
	mB = 0 - mA
	goto ee
eg:
	j1 = el - em
	goto eh
ei:
	bU = 0 - mC
	goto ej
ek:
	ep = 2147483647
	goto en
el:
	mE = 0 - mD
	goto em
eo:
	j2 = eo - ep
	goto ep
eq:
	bV = 0 - mF
	goto er
es:
	es = 2147483647
	goto ev
et:
	mH = 0 - mG
	goto eu
ew:
	j3 = er - es
	goto ex
ey:
	bW = 0 - mI
	goto ez
eA:
	ev = 2147483647
	goto eD
eB:
	mK = 0 - mJ
	goto eC
eE:
	j4 = eu - ev
	goto eF
eG:
	bX = 0 - mL
	goto eH
eI:
	ey = 2147483647
	goto eL
eJ:
	mN = 0 - mM
	goto eK
eM:
	j5 = ex - ey
	goto eN
eO:
	bY = 0 - mO
	goto eP
eQ:
	eB = 2147483647
	goto eT
eR:
	mQ = 0 - mP
	goto eS
eU:
	j6 = eA - eB
	goto eV
br:
	rs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = rs
	if j9 != 65535 {
		goto hQ
	}
	ru = *(*int32)(unsafe.Add(a, uint32(d)+1216))
	ka = ru
hR:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ka
	rv = int32(*(*int16)(unsafe.Add(a, uint32(d)+1454)))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = rv
	eC = int32(*(*int16)(unsafe.Add(a, uint32(d)+1458)))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = eC
	*(*uint16)(unsafe.Add(a, uint32(f)+72)) = uint16(eC)
	kb = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(kb)
	rw = *(*int32)(unsafe.Add(a, uint32(d)+1404))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(d)+1460))
	eD = 65535
	kc = 16
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = (rx + eD) >> (uint(kc) % 32)
	ry = *(*int32)(unsafe.Add(a, uint32(d)+1464))
	eE = (ry + eD) >> (uint(kc) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = eE
	*(*uint16)(unsafe.Add(a, uint32(f)+70)) = uint16(eE)
	kd = eE - eC
	ke = base.I32_div_u_s(kb&eD*12, int32(10))
	if base.I32_extend16_s(ke) < kd {
		goto hS
	}
	kf = ke
hT:
	*(*uint16)(unsafe.Add(a, uint32(f)+74)) = uint16(kf)
	kg = *(*int32)(unsafe.Add(a, uint32(d)+1388))
	if kg == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	kh = Fn13926(m, d, kg)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	if kh == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	rA = Fn13706(m, u, kh, g)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = rA
S:
	rC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if rC == 0 {
		goto hU
	}
hV:
	rO = *(*int32)(unsafe.Add(a, uint32(d)+1384))
	m.StepsLeft = b - 1
	eG = Fn13926(m, d, rO)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	if eG == 0 {
		goto g
	}
	kk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if kk == 0 {
		goto g
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if kl == 0 {
		goto g
	}
	km = kl
	aQ = kk
	bx = eG
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = km & 255
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if eH == kn {
		kB = aQ
		goto T
	}
	ko = kn
	kp = aQ
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = eH - 32
	if base.B2i32(kq == 0)|base.B2i32(kq == 13) != 0 {
		kC = aQ
		goto U
	}
	kr = ko & 255
	switch kr - 32 {
	case 0, 13:
		goto hY
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto g
	default:
	}
	if kr != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aR = Fn13706(m, u, bx, g)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if aR == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	rR = Fn18585(m, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rS = Fn18585(m, aR)
	a = m.M
	b = m.StepsLeft
	by = rR
	eJ = rS + aR
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eJ) <= uint32(aR) {
		goto h0
	}
	if by == 0 {
		goto o
	}
	kt = 1
	ku = eJ - kt
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	kv = by - kt
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(kv+aS))))
	if rU == rV {
		by = kv
		eJ = ku
		goto hZ
	}
o:
	kF = aR
h1:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = kF
	r3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A != 0 {
		goto h2
	}
	eL = 2073
h3:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1396)))
	if r4 != 0 {
		goto h4
	}
	kG = eL
h5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r3 | kG
	r5 = *(*int32)(unsafe.Add(a, uint32(d)+1400))
	eM = base.B2i32(r5 != 0)
	r6 = *(*int32)(unsafe.Add(a, uint32(d)+1392))
	m.StepsLeft = b - 1
	aT = Fn13926(m, d, r6)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	if aT == 0 {
		ak = eM
		goto V
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	kH = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if base.B2i32(eN == 0)|base.B2i32(eN != kH) != 0 {
		eR = eN
		eS = kH
		goto W
	}
	eO = aT + 1
	eP = 8714361
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if bA == 0 {
		eR = bA
		eS = eQ
		goto W
	}
	kI = 1
	if bA == eQ {
		eO = eO + kI
		eP = eP + kI
		goto h6
	}
	eR = bA
	eS = eQ
W:
	if eR-eS != 0 {
		goto h7
	}
h8:
	ak = eM | 2
V:
	if ak&2 != 0 {
		bE = ak
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aU == 0 {
		bE = ak
		goto x
	}
	kL = 8714360
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kM == 0 {
		goto h9
	}
	eZ = aU + 1
	bC = kL
	e0 = 3
	e1 = kM
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = 0
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if base.B2i32(e0 == kN)|(base.B2i32(e1 != kO)|base.B2i32(kO == kN)) != 0 {
		kR = bC
		kS = e1
		goto ib
	}
	e2 = 1
	kP = bC + e2
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if kQ != 0 {
		eZ = eZ + e2
		bC = kP
		e0 = e0 - e2
		e1 = kQ
		goto ia
	}
	kR = kP
	kS = 0
ib:
	kT = kR
	kU = kS
ic:
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	if kU-r8 != 0 {
		goto id
	}
ie:
	bE = ak | 2
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bE
	sa = *(*int32)(unsafe.Add(a, uint32(d)+1500))
	bF = sa
	goto bs
hQ:
	rt = *(*int32)(unsafe.Add(a, uint32(d)+1196))
	ka = rt + 1
	goto hR
hS:
	kf = kd
	goto hT
g:
	m.StepsLeft = b - 1
	r1 = Fn13706(m, u, 8541383, g)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	kF = r1
	goto h1
X:
	rX = *(*int32)(unsafe.Add(a, uint32(d)+1540))
	m.StepsLeft = b - 1
	kE = Fn13926(m, d, rX)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	if kE == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	rZ = Fn13706(m, u, kE, g)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = rZ
	goto g
hU:
	m.StepsLeft = b - 1
	aA = Fn13927(m, d, iV)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	if aA == 0 {
		goto X
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if 25 < uint32((rE-65)&255) {
		goto y
	}
	Z = 0
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aA + Z
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	if 25 < uint32((rF-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(T+2))))
	if 25 < uint32((rG-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(T+3))))
	if 25 < uint32((rH-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(T+4))))
	if 25 < uint32((rI-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(T+5))))
	if 25 < uint32((rJ-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(T+6))))
	if rK != 43 {
		ae = T
		aj = Z
		goto i
	}
	ki = 7
	eF = Z + ki
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(T+ki))))
	if uint32((rL-65)&255) < 26 {
		Z = eF
		goto ig
	}
	ae = aA + eF
	aj = eF
i:
	if aj == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	rM = Fn18585(m, ae)
	a = m.M
	b = m.StepsLeft
	kj = rM + 1
	if kj == 0 {
		goto y
	}
	base.MemoryCopy(m, aA, ae, kj)
y:
	rN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if rN == 0 {
		goto X
	}
	goto hV
U:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+1)))
	if kD != 0 {
		km = kD
		aQ = kC
		bx = bx + 1
		goto hW
	}
	goto g
T:
	kC = kB + 1
	goto U
hY:
	eI = kp + 1
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if eH == ks {
		kB = eI
		goto T
	}
	ko = ks
	kp = eI
	goto hX
ih:
	kw = eK
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = 1
	bz = kw - kx
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	kz = ky - 32
	if kx<<(uint(kz)%32)&10241 != 0 {
		goto ij
	}
	kA = 0
ik:
	if base.B2i32(kA == 0)&base.B2i32(ky != 95) != 0 {
		goto o
	}
	rW = 0
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(rW)
	if uint32(aS) < uint32(bz) {
		kw = bz
		goto ii
	}
	goto o
h0:
	eK = by + aS
	rT = 0
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(rT)
	if uint32(eK) <= uint32(aS) {
		goto o
	}
	goto ih
ij:
	kA = base.B2i32(uint32(kz) <= 13)
	goto ik
h2:
	eL = 2065
	goto h3
h4:
	kG = eL | 4
	goto h5
h7:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	kJ = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if base.B2i32(eT == 0)|base.B2i32(eT != kJ) != 0 {
		eX = eT
		eY = kJ
		goto Y
	}
	eU = aT + 1
	eV = 8608475
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if bB == 0 {
		eX = bB
		eY = eW
		goto Y
	}
	kK = 1
	if bB == eW {
		eU = eU + kK
		eV = eV + kK
		goto il
	}
	eX = bB
	eY = eW
Y:
	if eX-eY != 0 {
		ak = eM
		goto V
	}
	goto h8
h9:
	kT = kL
	kU = 0
	goto ic
id:
	kV = 8608474
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kW == 0 {
		goto im
	}
	e3 = aU + 1
	bD = kV
	e4 = 4
	e5 = kW
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = 0
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if base.B2i32(e4 == kX)|(base.B2i32(e5 != kY)|base.B2i32(kY == kX)) != 0 {
		k1 = bD
		k2 = e5
		goto io
	}
	e6 = 1
	kZ = bD + e6
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if k0 != 0 {
		e3 = e3 + e6
		bD = kZ
		e4 = e4 - e6
		e5 = k0
		goto in
	}
	k1 = kZ
	k2 = 0
io:
	k3 = k1
	k4 = k2
ip:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	if k4-r9 != 0 {
		bE = ak
		goto x
	}
	goto ie
im:
	k3 = kV
	k4 = 0
	goto ip
bt:
	sb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = sb | 512
	e7 = q
	goto D
bu:
	sd = *(*int32)(unsafe.Add(a, uint32(f)+40))
	k5 = bG
	e8 = sd
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(e8)))
	se = int32(*(*uint16)(unsafe.Add(a, uint32(k6)+8)))
	switch se {
	case 0:
		goto l
	default:
	case 3:
		goto ir
	}
is:
	k7 = k5 - 1
	if k7 != 0 {
		k5 = k7
		e8 = e8 + 4
		goto iq
	}
	goto bv
ir:
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(k6)+10)))
	if sf == 1 {
		goto l
	}
	goto is
bw:
	fa = 1094992453
	fb = 1
	goto F
}
func Fn16931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, jW, j, fc, fd, bx, jX, jY, aG, fe, d, O, ff, fg, fh, dc int32
	var by, ap, aH, aI, fi, x, dd, y, z, bz, aJ, jZ, de, j0, j1, fj int32
	var fk, fl, fm, j2, fn, df, j3, aK, bA, j4, bB, aq, fo, fp, j5, bC int32
	var bD, bE, j6, j7, j8, dg, dh, fq, fr, di, fs, ft, j9, fu, fv, fw int32
	var bF, ka, kb, bG, ab, bH, kc, fx, kd, ke, kf, bI, fy, aL, dj, kg int32
	var dk, kh, ki, T, dl, kj, fz, kk, kl, km, aM, fA, kn, ko, bJ, kp int32
	var kq, kr, ks, kt, ku, kv, fB, fC, dm, kw, kx, ky, kz, p, kA, dn int32
	var kB, kC, kD, kE, bK, D, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, fD, kZ, fE, k0, k1, do int32
	var k2, k3, k4, k5, aN, fF, A, B, fG, fH, ar, aO, dp, bL, k6, k7 int32
	var aP, bM, k8, k9, fI, bN, aQ, fJ, dq, bO, la, lb, lc, dr, fK, ld int32
	var fL, fM, fN, le, lf, bP, lg, lh, li, ds, lj, fO, lk, ll, lm, bQ int32
	var fP, as, ln, fQ, lo, lp, lq, lr, ls, q, fR, dt, lt, lu, bR, lv int32
	var lw, lx, ly, bS, fS, du, lz, lA, lB, lC, fT, lD, fU, lE, lF, bT int32
	var fV, fW, bU, lG, lH, lI, lJ, lK, fX, dv, fY, lL, fZ, ac, aR, dw int32
	var lM, f0, f1, f2, dx, f3, f4, f5, f6, bV, f7, f8, f9, lN, lO, lP int32
	var lQ, U, ga, at, bW, lR, dy, dz, bX, gb, gc, dA, aS, bY, dB, gd int32
	var lS, ge, gf, bZ, gg, gh, gi, dC, b0, b1, lT, gj, gk, gl, E, aT int32
	var F, au, aU, lU, lV, lW, gm, lX, lY, gn, dD, lZ, ma, mb, b2, dE int32
	var gp, gq, gr, dF, gs, gt, dG, gu, mc, md, gv, gw, gx, gy, gz, gA int32
	var gB, b3, me, mf, dH, dI, dJ, gC, mg, mh, gD, gE, dK, mi, mj, gF int32
	var gG, mk, ml, b4, dL, gH, gI, gJ, dM, gK, gL, dN, gM, mm, mn, gN int32
	var gO, gP, gQ, gR, gS, gT, b5, mo, mp, dO, dP, dQ, gU, mq, mr, gV int32
	var gW, dR, ms, mt, gX, gY, dS, dT, av, gZ, mu, g0, dU, mv, g1, b6 int32
	var mw, b7, dV, mx, g2, my, mz, mA, b8, g3, mB, g4, b9, aw, ad, aV int32
	var g5, g6, aW, g7, g8, dW, V, mC, mD, g9, mE, ha, hb, mF, ax, ae int32
	var ay, ca, mG, dX, mH, mI, mJ, cb, mK, az, af, aA, ag, hc, mL, dY int32
	var mM, cc, mN, mO, hd, mP, cd, mQ, he, ah, ai, ce, mR, mS, mT, mU int32
	var aX, cf, mV, mW, aY, mX, mY, mZ, m0, aZ, hf, m1, hg, hh, hi, dZ int32
	var m2, d0, m3, m4, m5, hj, m6, cg, m7, hk, hl, m8, m9, na, d1, nb int32
	var hm, nc, nd, ne, ch, hn, P, Q, ho, hp, ci, nf, ng, nh, ni, nj int32
	var cj, nk, d2, nl, nm, nn, ck, no, hq, np, nq, nr, ns, hr, hs, ht int32
	var cl, nt, d3, nu, nv, nw, cm, nx, hu, cn, a0, a1, a2, a3, co, a4 int32
	var a5, ny, nz, d4, d5, a6, hv, d6, e, i, d7, W, d8, cp, X, hw int32
	var hx, hy, cq, cr, c, d9, hz, h, G, hA, n, a7, aB, cs, hB, H int32
	var hC, hD, nA, ea, r, hE, s, o, hF, nB, hG, hH, hI, hJ, nC, nD int32
	var nE, ct, nF, aC, nG, nH, hK, a8, nI, nJ, nK, hL, nL, l, a9, aj int32
	var nM, I, hM, nN, hN, hO, nO, eb, hP, ec, nP, hQ, nQ, nR, nS, cu int32
	var hR, ed, hS, hT, nT, nU, cv, nV, nW, nX, ee, cw, J, nY, ak, nZ int32
	var R, ef, n0, hU, hV, n1, n2, cx, n3, n4, n5, n6, hW, eg, n7, n8 int32
	var n9, oa, ba, hX, cy, ob, eh, cz, hY, aD, hZ, oc, cA, cB, cC, od int32
	var oe, of, ei, ej, h0, h1, ek, h2, h3, og, h4, h5, h6, cD, oh, oi int32
	var cE, h7, h8, el, oj, ok, ol, om, bb, h9, ia, ib, on, em, en, eo int32
	var oo, op, oq, or, bc, ic, id, ie, cF, os, ot, ou, ov, ow, ep, ig int32
	var ih, cG, ox, oy, oz, oA, oB, oC, ii, ij, ik, bd, oD, oE, oF, oG int32
	var il, oH, oI, im, oJ, oK, oL, eq, in, er, io, ip, iq, ir, es, cH int32
	var is, oM, oN, it, iu, iv, iw, ix, iy, iz, cI, oO, oP, et, eu, ev int32
	var iA, oQ, oR, iB, iC, ew, oS, iD, iE, cJ, oT, oU, oV, oW, oX, S int32
	var iF, cK, oY, oZ, o0, o1, be, ex, iG, iH, o2, iI, iJ, o3, iK, iL int32
	var iM, k, o4, o5, ey, o6, o7, o8, o9, bf, iN, cL, pa, pb, pc, pd int32
	var bg, cM, pe, pf, pg, cN, iO, iP, ph, pi, pj, ez, eA, pk, iQ, cO int32
	var iR, eB, pl, pm, pn, po, bh, iS, pp, eC, iT, pq, iU, Y, iV, iW int32
	var eD, iX, pr, iY, iZ, bi, ps, pt, pu, pv, eE, eF, pw, eG, eH, px int32
	var K, py, eI, cP, i0, aE, i1, pz, cQ, cR, cS, pA, pB, pC, eJ, eK int32
	var i2, i3, i4, eL, i5, pD, i6, i7, i8, cT, pE, pF, cU, pG, pH, eM int32
	var pI, pJ, i9, pK, C, pL, pM, pN, cV, pO, ja, pP, pQ, pR, cW, jb int32
	var jc, jd, je, eN, pS, jf, pT, pU, pV, cX, pW, eO, pX, jg, pY, pZ int32
	var jh, p0, cY, p1, al, am, eP, p2, p3, p4, p5, cZ, c0, p6, eQ, p7 int32
	var p8, p9, c1, qa, ji, jj, c2, qb, qc, qd, qe, qf, jk, qg, bj, qh int32
	var eR, qi, qj, qk, ql, bk, jl, eS, jm, qm, qn, qo, Z, qp, eT, qq int32
	var qr, qs, jn, qt, qu, qv, qw, qx, jo, qy, jp, jq, qz, qA, qB, qC int32
	var qD, jr, c3, js, jt, c4, qE, qF, qG, qH, qI, eU, qJ, qK, ju, jv int32
	var bl, qL, qM, qN, eV, qO, jw, qP, qQ, qR, c5, jx, qS, qT, qU, qV int32
	var jy, L, t, u, v, N, w, c6, jz, qW, qX, jA, jB, eW, jC, eX int32
	var eY, aF, eZ, c7, an, bm, e0, f, aa, bn, e1, e2, e3, bo, e4, bp int32
	var e5, e6, e7, e8, qY, jD, qZ, q0, q1, c8, jE, q2, q3, q4, q5, jF int32
	var e9, q6, q7, q8, q9, bq, jG, ao, ra, rb, rc, rd, br, c9, re, rf int32
	var bs, rg, rh, ri, rj, bt, rk, rl, jH, rm, rn, ro, da, jI, jJ, db int32
	var rp, rq, rr, rs, rt, ru, jK, jL, jM, fa, rv, rw, rx, ry, bu, rz int32
	var jN int32
	var jO, fb, jP, jQ, rA, rB, jR, jS, jT, jU, bv, rC, bw, jV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kk, kC, kR, kT, k3, la, lk, my, mS, mY, m4, nc, nQ, n8, ok, op
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o7, pb, pm, pw, pG, pP, pT, pY, p3, qj, qw, qP, qZ, q7, rb, rh
	_, _ = rm, rw
	g = 0
	jW = m.G0
	j = jW - 48
	m.G0 = j
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if fc&128 != 0 {
		goto at
	}
	aG = g
	fe = 1
au:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fc&2048 == 0 {
		goto I
	}
	ff = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	fg = 1
	fh = l5 + fg
	dc = j + 24
	by = fg
	ap = g
	aH = g
	aI = g
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < ff {
		goto av
	}
	ar = aH
	aO = aI
aw:
	if base.B2i32(ar|aO == 0)|ap != 0 {
		goto I
	}
	dp = 1
	bL = 0
	if ar <= bL {
		by = bL
		ap = dp
		aH = ar
		aI = aO
		goto q
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if k6&96 == 0 {
		by = bL
		ap = dp
		aH = ar
		aI = aO
		goto q
	}
	m.StepsLeft = b - 1
	Fn16929(m, l0, fh, l1)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	by = bL
	ap = dp
	aH = ar
	aI = aO
	goto q
at:
	fd = l1 + 8
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(fd)))
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+55)))
	if jX&3 != 2 {
		fd = bx + 20
		goto ax
	}
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+50)))
	aG = bx
	fe = jY
	goto au
I:
	aP = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bM == aP {
		ac = aP
		goto J
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+33)))
	if k8&2 != 0 {
		ac = aP
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5 ^ -1
	k9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 0 < k9 {
		goto ay
	}
	fZ = aP
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ac = fZ
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dw = 1
	if l12 == 0 {
		goto aA
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l12)))
	if lM == 0 {
		goto aB
	}
	if aR == 0 {
		E = l8
		aT = aR
		F = l12
		au = g
		aU = dw
		goto r
	}
	dx = 0
	f3 = aR
	f4 = dx
	f5 = dx
	f6 = dx
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = f5 + 10
	f7 = f4 + 8
	f8 = f6 + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(f3)+20))
	if f9 != 0 {
		f3 = f9
		f4 = f7
		f5 = bV
		f6 = f8
		goto aC
	}
	jP = base.I64_extend_i32_u(bV)
	if O != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	lP = Fn16244(m, jP)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	U = lP
aE:
	if U == 0 {
		jN = j
		goto K
	}
	if bV != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(l12)+24)) = U
	ga = f7 + U
	at = 0
	bW = l12
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if lR != 0 {
		goto aI
	}
	gh = at
aJ:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gi != 0 {
		goto aK
	}
aL:
	E = l8
	aT = f8
	F = l12
	au = U
	aU = 0
r:
	jQ = *(*int64)(unsafe.Add(a, uint32(O)+32))
	if jQ&24576 == 0 {
		b9 = g
		goto i
	}
	if base.B2i32(jQ&8192 == 0) == 0 {
		goto aM
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l0)))
	rB = *(*int64)(unsafe.Add(a, uint32(mk)+32))
	if rB&16384 == 0 {
		goto s
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if ml != 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if gH == 0 {
		goto aN
	}
	gI = gH
	gJ = 0
	dM = dL + 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = (gJ + gI&223) * -1640531535
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if gL != 0 {
		gI = gL
		gJ = gK
		dM = dM + 1
		goto aO
	}
	dN = gK
aP:
	gM = *(*int32)(unsafe.Add(a, uint32(b4)+68))
	if gM != 0 {
		goto aQ
	}
	gO = b4 + 60
	gP = b4 - -64
aR:
	gQ = 13710644
	gR = *(*int32)(unsafe.Add(a, uint32(gO)))
	if gR == 0 {
		dR = gQ
		goto t
	}
	gS = gP
	gT = gR
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(gS)))
	mo = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if dN != mo {
		goto L
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	dO = mp
	dP = dL
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ == gU {
		goto aU
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[55]))))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+uint32(_consts[55]))))
	if mq != mr {
		goto L
	}
aV:
	gV = 1
	dO = dO + gV
	dP = dP + gV
	goto aT
av:
	fi = 0
	x = fi
	dd = fi
	y = aH
	z = aI
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = bz + x*12
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	de = jZ & 15
	if de == 0 {
		A = y
		B = z
		goto b
	}
	j0 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if x == j0 {
		A = y
		B = z
		goto b
	}
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+10)))
	fj = j1 & 96
	fk = 0
	fl = base.B2i32(fj == fk)
	if fl|ap == fk {
		goto aX
	}
	fm = 0
	if base.B2i32(l11 == fm)|fj == fm {
		goto aY
	}
aZ:
	if de == 11 {
		goto a0
	}
	fn = de
a1:
	if l8 == 11 {
		goto a2
	}
	df = l8
a3:
	if df == 5 {
		goto a4
	}
	if fl&(by^-1) != 0 {
		A = y
		B = z
		goto b
	}
	aK = df
M:
	bA = base.I32_extend16_s(x)
	if bA < 0 {
		bG = bA
		goto u
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if j4&32 == 0 {
		bG = bA
		goto u
	}
	if x&65535 == 0 {
		goto a5
	}
	bB = 0
	if 3 <= uint32(x-1) {
		goto a6
	}
	fq = bB
	fr = bB
a7:
	di = bz + fr*12 + 10
	fs = fq
	ft = dd & 3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	fu = 1
	fv = int32(uint32(j9^-1)>>5)&fu + fs
	fw = ft - fu
	if fw != 0 {
		di = di + 12
		fs = fv
		ft = fw
		goto a8
	}
	bF = fv
N:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(bz+bA*12)+10)))
	if ka&32 == 0 {
		goto a9
	}
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	bG = kb + (x - bF)
u:
	ab = fh + base.I32_extend16_s(bG)
	switch aK - 1 {
	case 0, 2:
		goto O
	case 1:
		goto ba
	default:
	case 4:
		goto bb
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+108))
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if k2 <= do {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = do + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aN = k5 + do*20
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = l9
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aN))) = 51
	A = y
	B = z
b:
	fG = 1
	fH = x + fG
	if fH != ff {
		x = fH
		dd = dd + fG
		y = A
		z = B
		goto aW
	}
	ar = A
	aO = B
	goto aw
aX:
	A = y
	B = z + 1
	goto b
aY:
	j2 = *(*int32)(unsafe.Add(a, uint32(l11+x<<2)))
	if j2 < 0 {
		A = y
		B = z
		goto b
	}
	goto aZ
a0:
	fn = 2
	goto a1
a2:
	df = fn
	goto a3
a4:
	if ap == 0 {
		goto bd
	}
be:
	aK = 2
	goto M
bd:
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+8)))
	if j3 != 0 {
		aK = 5
		goto M
	}
	goto be
a5:
	bF = 0
	goto N
a6:
	aq = bz + 46
	fo = bB
	fp = bB
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(aq-36))))
	bC = -1
	bD = 5
	bE = 1
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(aq-24))))
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(aq-12))))
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	dg = int32(uint32(j5^bC)>>(uint(bD)%32))&bE + fo + int32(uint32(j6^bC)>>(uint(bD)%32))&bE + int32(uint32(j7^bC)>>(uint(bD)%32))&bE + int32(uint32(j8^bC)>>(uint(bD)%32))&bE
	dh = fp + 4
	if x&2147450876 != dh {
		aq = aq + 48
		fo = dg
		fp = dh
		goto bf
	}
	if x&3 == 0 {
		bF = dg
		goto N
	}
	fq = dg
	fr = dh
	goto a7
a9:
	bG = bF
	goto u
O:
	ky = *(*int32)(unsafe.Add(a, uint32(l1)))
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(j))) = ky
	m.StepsLeft = b - 1
	p = Fn16394(m, O, 8506370, j)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+108))
	kB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if kB <= dn {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = dn + 1
	kE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bK = kE + dn*20
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(bK))) = 5579162517574
bh:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+83)))
	if kF != 0 {
		goto bi
	}
	kX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	fD = kX + kY*20
	*(*int32)(unsafe.Add(a, uint32(fD-4))) = p
	kZ = 249
	*(*uint8)(unsafe.Add(a, uint32(fD-19))) = uint8(kZ)
f:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if fE <= 0 {
		A = y
		B = z
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	k1 = 1
	*(*uint16)(unsafe.Add(a, uint32(k0+fE*20-18))) = uint16(k1)
	A = y
	B = z
	goto b
ba:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if fC != 0 {
		goto bj
	}
	dm = l0
bk:
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(dm)+27)))
	kx = kw | 2
	*(*uint16)(unsafe.Add(a, uint32(dm)+27)) = uint16(kx)
	goto O
bb:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	kc = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if kc <= bH {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bH + 1
	kf = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bI = kf + bH*20
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bI))) = 52
	fy = bH
bm:
	aL = 0
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+8)))
	if dj == aL {
		T = aL
		goto j
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if kg != 0 {
		T = aL
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dk == 0 {
		T = aL
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(dk)))
	if kh < dj {
		T = aL
		goto j
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dk+dj<<4-8)))
	T = ki
j:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	kj = *(*int32)(unsafe.Add(a, uint32(dl)+372))
	if kj == 0 {
		aM = dl
		goto P
	}
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = fz
	jO = 0
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = jO
	*(*int64)(unsafe.Add(a, uint32(dc))) = jO
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 10756
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l0
	if T == fz {
		aM = dl
		goto P
	}
	m.StepsLeft = b - 1
	kk = Fn16396(m, j+16, T)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = km
P:
	if T != 0 {
		goto bn
	}
	bJ = 0
bo:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+83)))
	if kp == 0 {
		goto bp
	}
bq:
	if bJ != 0 {
		goto br
	}
bs:
	ks = *(*int32)(unsafe.Add(a, uint32(d)+108))
	kt = *(*int32)(unsafe.Add(a, uint32(d)))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt)+83)))
	if ku != 0 {
		goto bt
	}
	kv = *(*int32)(unsafe.Add(a, uint32(d)+104))
	fB = kv + fy*20
bu:
	*(*int32)(unsafe.Add(a, uint32(fB)+8)) = ks
	A = y + 1
	B = z
	goto b
bl:
	fx = 0
	m.StepsLeft = b - 1
	kd = Fn16410(m, d, 52, ab, fx, fx)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke == 0 {
		fy = kd
		goto bm
	}
a:
	m.StepsLeft = b
	return
bn:
	fA = 0
	m.StepsLeft = b - 1
	kn = Fn16828(m, aM, T, fA, fA)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	bJ = kn
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn16808(m, l0, bJ, ab)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn16239(m, aM, bJ)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto bs
bt:
	fB = 13710664
	goto bu
bj:
	dm = fC
	goto bk
bg:
	m.StepsLeft = b - 1
	kC = Fn16410(m, d, 70, 1299, aK, ab)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	goto bh
bi:
	if p == 0 {
		goto f
	}
	kG = *(*int32)(unsafe.Add(a, uint32(D)+364))
	if uint32(kG) <= uint32(p) {
		goto bv
	}
	kH = *(*int32)(unsafe.Add(a, uint32(D)+356))
	if uint32(kH) <= uint32(p) {
		goto bw
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(D)+360))
	if !(uint32(p) < uint32(kJ)) {
		kK = *(*int32)(unsafe.Add(a, uint32(D)+344))
		*(*int32)(unsafe.Add(a, uint32(p))) = kK
		*(*int32)(unsafe.Add(a, uint32(D)+344)) = p
		goto f
	}
bv:
	kL = *(*int32)(unsafe.Add(a, uint32(D)+536))
	if kL != 0 {
		goto bx
	}
	kN = *(*int32)(unsafe.Add(a, _consts[56]))
	if kN != 0 {
		goto by
	}
bz:
	kV = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[kV].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto f
bw:
	kI = *(*int32)(unsafe.Add(a, uint32(D)+352))
	*(*int32)(unsafe.Add(a, uint32(p))) = kI
	*(*int32)(unsafe.Add(a, uint32(D)+352)) = p
	goto f
bx:
	m.StepsLeft = b - 1
	Fn16238(m, D, p)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto f
by:
	kO = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	kP = m.T0[kO].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	kR = 13710252
	kS = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = kS - kP
	kT = 13710288
	kU = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = kU - 1
	goto bz
bc:
	m.StepsLeft = b - 1
	k3 = Fn16410(m, d, 51, ab, l9, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	A = y
	B = z
	goto b
ay:
	if l8 == 11 {
		goto bA
	}
	fI = l8
bB:
	bN = bM + 12
	aQ = fI
	fJ = 0
	dq = aP
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN-4)))
	if l11 != 0 {
		goto bD
	}
bE:
	if dq == 0 {
		goto bF
	}
bG:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fM = fL - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fM
	if bO != 0 {
		goto bH
	}
	bP = 0
bI:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+83)))
	if lg == 0 {
		goto bJ
	}
bK:
	if bP != 0 {
		goto bL
	}
bM:
	if aQ == 4 {
		goto bN
	}
	if aQ == 5 {
		goto bO
	}
	as = aQ
bP:
	ln = *(*int32)(unsafe.Add(a, uint32(bN)))
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fQ == 0 {
		goto bQ
	}
	q = fQ
bR:
	if as == 2 {
		goto bS
	}
bT:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+108))
	lv = *(*int32)(unsafe.Add(a, uint32(q)+112))
	if lv <= bR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(q)+108)) = bR + 1
	ly = *(*int32)(unsafe.Add(a, uint32(q)+104))
	bS = ly + bR*20
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = fS
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(bS))) = 1181116006471
	du = bR
bV:
	lz = *(*int32)(unsafe.Add(a, uint32(q)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz)+83)))
	if lA == 0 {
		goto bW
	}
bX:
	fU = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if fU <= 0 {
		bT = as
		goto v
	}
	lE = *(*int32)(unsafe.Add(a, uint32(q)+104))
	lF = 3
	*(*uint16)(unsafe.Add(a, uint32(lE+fU*20-18))) = uint16(lF)
	bT = as
v:
	fV = 0
	fW = fV - fL
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(bU)+64))
	lH = *(*int32)(unsafe.Add(a, uint32(bU)+68))
	if lG+lH < fV {
		goto bY
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	lK = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(lJ+fW<<2))) = lK
bZ:
	fX = bT
	dv = 1
b0:
	fY = fJ + 1
	lL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fY < lL {
		bN = bN + 16
		aQ = fX
		fJ = fY
		dq = dv
		goto bC
	}
	fZ = dv
	goto az
bA:
	fI = 2
	goto bB
bD:
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fb
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fb
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fb
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = l11
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 10779
	if bO != 0 {
		goto b1
	}
	dr = 0
b2:
	if l7 != 0 {
		goto b3
	}
	fK = dr & 65533
b4:
	if fK&65535 == 0 {
		fX = aQ
		dv = dq
		goto b0
	}
	goto bE
b1:
	m.StepsLeft = b - 1
	la = Fn16396(m, j+16, bO)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(j)+36)))
	dr = lc
	goto b2
b3:
	fK = dr
	goto b4
bF:
	m.StepsLeft = b - 1
	Fn16823(m, d, l1, l5+1)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto bG
bH:
	fN = 0
	m.StepsLeft = b - 1
	le = Fn16828(m, O, bO, fN, fN)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	bP = le
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn16955(m, l0, bP, fM, 16)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn16239(m, O, bP)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	goto bM
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+108))
	lj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if !(lj <= ds) {
		*(*int32)(unsafe.Add(a, uint32(d)+108)) = ds + 1
		lm = *(*int32)(unsafe.Add(a, uint32(d)+104))
		bQ = lm + ds*20
		fP = 0
		*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = fP
		*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = fP
		*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = l9
		*(*int64)(unsafe.Add(a, uint32(bQ))) = 9
		bT = 4
		goto v
	}
	fO = 0
	m.StepsLeft = b - 1
	lk = Fn16410(m, d, 9, fO, l9, fO)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	bT = 4
	goto v
bO:
	as = 2
	goto bP
bQ:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if lo == 0 {
		goto b5
	}
b6:
	m.StepsLeft = b - 1
	lr = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	q = lr
	goto bR
b5:
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	lq = lp | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(lq)
	goto b6
bS:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if fR != 0 {
		goto b7
	}
	dt = l0
b8:
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+27)))
	lu = lt | 2
	*(*uint16)(unsafe.Add(a, uint32(dt)+27)) = uint16(lu)
	goto bT
b7:
	dt = fR
	goto b8
bU:
	m.StepsLeft = b - 1
	lw = Fn16410(m, q, 71, 275, as, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	du = lw
	goto bV
bW:
	lB = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if du < 0 {
		goto b9
	}
	fT = du
ca:
	m.StepsLeft = b - 1
	Fn16400(m, q, lB+fT*20, ln, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto bX
b9:
	lC = *(*int32)(unsafe.Add(a, uint32(q)+108))
	fT = lC - 1
	goto ca
bY:
	m.StepsLeft = b - 1
	Fn16954(m, bU, d, fW)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto bZ
K:
	m.G0 = jN + 48
	m.StepsLeft = b
	return
aA:
	E = l8
	aT = aR
	F = 0
	au = g
	aU = dw
	goto r
aB:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l12)+20)))
	if f0 != 0 {
		goto cb
	}
	f1 = 4
cc:
	if f0 != 0 {
		goto cd
	}
	f2 = 0
ce:
	E = f1
	aT = aR
	F = f2
	au = g
	aU = dw
	goto r
cb:
	f1 = 6
	goto cc
cd:
	f2 = l12
	goto ce
aD:
	m.StepsLeft = b - 1
	lN = Fn16258(m, O, jP)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	U = lN
	goto aE
aF:
	base.MemoryFill(m, U, int32(0), bV)
	goto aG
aI:
	dy = *(*int32)(unsafe.Add(a, uint32(bW)+28))
	if dy == 0 {
		bZ = at
		goto Q
	}
	dz = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(bX == dz)|base.B2i32(bX == dy) != 0 {
		bY = dz
		dB = bX
		goto R
	}
	gb = dz
	gc = bX
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = gb + 1
	aS = *(*int32)(unsafe.Add(a, uint32(gc)+20))
	if aS == 0 {
		bY = dA
		dB = aS
		goto R
	}
	if aS != dy {
		gb = dA
		gc = aS
		goto cf
	}
	bY = dA
	dB = aS
R:
	gd = ga + bY
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	if lS != 0 {
		bZ = at
		goto Q
	}
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(gd))) = uint8(ge)
	gf = U + at<<3
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(gf))) = dB
	bZ = at + ge
Q:
	gg = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if gg != 0 {
		at = bZ
		bW = gg
		goto aH
	}
	gh = bZ
	goto aJ
aK:
	dC = gi
	b0 = 0
	b1 = gh
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(ga+b0))))
	if lT == 0 {
		goto ch
	}
	gk = b1
ci:
	gl = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	if gl != 0 {
		dC = gl
		b0 = b0 + 1
		b1 = gk
		goto cg
	}
	goto aL
ch:
	gj = U + b1<<3
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(gj))) = dC
	gk = b1 + 1
	goto ci
w:
	g5 = 0
	if base.B2i32(l7 == g5)|aG == g5 {
		goto cj
	}
	cn = 0
	a0 = ac
	a1 = g
	a2 = g
	a3 = g
	co = g
	a4 = g
	a5 = g
x:
	if aU == 0 {
		goto ck
	}
	d4 = 0
	d5 = aT
cl:
	if d5 == 0 {
		goto cm
	}
	a6 = 0
	hv = base.B2i32(l6 != a6)
	d6 = 1
	e = l0
	i = l1
	d7 = l2
	W = l3
	d8 = l4
	cp = l5
	X = l6
	hw = E
	hx = l9
	hy = l10
	cq = aT
	cr = F
	c = d
	d9 = cn
	hz = aw
	h = d5
	G = aw
	hA = j
	n = aG
	a7 = d4
	aB = ad
	cs = a0
	hB = a1
	H = fe
	hC = O
	hD = a2
	nA = au
	ea = a6
	r = a3
	hE = aV
	s = co
	o = a4
	hF = a5
	nB = aU
	hG = a1 + d6
	hH = l0 + 132
	hI = l5 ^ -1
	hJ = l5 + d6
	nC = hv & base.B2i32(aV != a6)
	nD = l6 + d6
	nE = base.B2i32(base.B2i32(l7 == a6)&hv == a6)
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = d7 + a7<<2
	nF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if nF == 0 {
		L = d9
		t = G
		u = cs
		v = r
		N = s
		w = o
		goto c
	}
	if cr == 0 {
		l = d9
		goto S
	}
	aC = cr
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if nG == 0 {
		a8 = aC
		goto T
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if nH == h {
		a8 = aC
		goto T
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if hK != 0 {
		aC = hK
		goto co
	}
	a8 = 0
T:
	if base.B2i32(hB == 0)|base.B2i32(cr != a8) != 0 {
		l = a8
		goto S
	}
	nI = *(*int32)(unsafe.Add(a, uint32(c)))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI)+83)))
	if nJ != 0 {
		goto cp
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hL = nK + hB*20
cq:
	nL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(hL)+8)) = nL
	l = a8
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aj = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aj
	if cs == 0 {
		goto cr
	}
	I = cs
cs:
	hM = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if r != 0 {
		goto ct
	}
cu:
	eb = h + 36
	if hM == 0 {
		ee = eb
		goto U
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ct)))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+108))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if nP <= ec {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ec + 1
	nS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cu = nS + ec*20
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(cu)+16)) = hR
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = hR
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = hP
	*(*int64)(unsafe.Add(a, uint32(cu))) = 76
cw:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = hI
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	hS = *(*int32)(unsafe.Add(a, uint32(eb)))
	if hS != 0 {
		goto cx
	}
	cv = 0
cy:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+83)))
	if nV == 0 {
		goto cz
	}
cA:
	if cv != 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	ee = eb
U:
	cw = *(*int32)(unsafe.Add(a, uint32(ct)))
	J = cw + 1
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(h)+52)))
	if nY == 0 {
		goto cD
	}
	ak = 0
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(nZ+ak<<1))))
	switch R - 65534 {
	case 0:
		goto cF
	case 1:
		goto cG
	default:
	}
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+32)))
	if R != n6 {
		goto cH
	}
cG:
	hW = ak + J
	eg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if n7 <= eg {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eg + 1
	oa = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ba = oa + eg*20
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = hX
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = hX
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = hW
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ba))) = 83
k:
	ia = ak + 1
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(h)+52)))
	if uint32(ia) < uint32(ib) {
		ak = ia
		goto cE
	}
	on = *(*int32)(unsafe.Add(a, uint32(ct)))
	em = ib
	en = on
cJ:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oo = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oo <= eo {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eo + 1
	or = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bc = or + eo*20
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(bc))) = 98
cL:
	ic = base.B2i32(h != n)
	if ic|nE == 0 {
		goto cM
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	if ep == 0 {
		goto cN
	}
	if l != 0 {
		goto cO
	}
	if ep == 11 {
		goto cP
	}
	ij = ep
cQ:
	if hw == 11 {
		goto cR
	}
	ik = hw
cS:
	bd = ik
cT:
	if a7 != 0 {
		goto g
	}
	oD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if oD|ic|base.B2i32(bd != 5) != 0 {
		goto g
	}
	bv = *(*int64)(unsafe.Add(a, uint32(hC)+32))
	if bv&8192 == 0 {
		bw = bv
		goto l
	}
	oE = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if oE == 0 {
		goto cU
	}
cV:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if oI&1 != 0 {
		bw = bv
		goto l
	}
	im = 0
	m.StepsLeft = b - 1
	oJ = Fn16911(m, e, i, 129, im, im)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if oJ != 0 {
		goto g
	}
	rC = *(*int64)(unsafe.Add(a, uint32(hC)+32))
	bw = rC
l:
	if base.B2i32(bw&16384 == 0) == 0 {
		goto cW
	}
cX:
	iD = 0
	iE = iD - a9
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oT = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	oU = *(*int32)(unsafe.Add(a, uint32(cJ)+68))
	if oT+oU < iD {
		goto cY
	}
	oW = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(oW+iE<<2))) = oX
	L = l
	t = G
	u = I
	v = r
	N = s
	w = o
c:
	if nB == 0 {
		goto cZ
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	jB = jA
	eW = jA
	jC = ea
	eX = a7 + 1
c0:
	if eW != 0 {
		cq = jB
		d9 = L
		h = eW
		G = t
		a7 = eX
		cs = u
		ea = jC
		r = v
		s = N
		o = w
		goto cn
	}
	eY = e
	aF = i
	eZ = d7
	c7 = W
	an = cp
	bm = X
	e0 = hy
	f = c
	aa = hz
	bn = t
	e1 = hA
	e2 = n
	e3 = eX
	bo = aB
	e4 = u
	bp = hD
	e5 = v
	e6 = w
	e7 = hF
V:
	if bp != 0 {
		goto c1
	}
c2:
	if e6 == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	q6 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if q6 <= e9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = e9 + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bq = q9 + e9*20
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = jG
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = jG
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bq))) = 17
c4:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if e2 == 0 {
		goto c5
	}
	rl = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if rl <= ao {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = ao + 1
	ro = *(*int32)(unsafe.Add(a, uint32(f)+104))
	da = ro + ao*20
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = jI
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = jI
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(da))) = 9
y:
	if bo == 0 {
		goto W
	}
	jJ = bn ^ -1
	db = *(*int32)(unsafe.Add(a, uint32(f)+12))
	rp = *(*int32)(unsafe.Add(a, uint32(db)+64))
	rq = *(*int32)(unsafe.Add(a, uint32(db)+68))
	if rp+rq < 0 {
		goto c7
	}
	rs = *(*int32)(unsafe.Add(a, uint32(db)+72))
	rt = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(rs+jJ<<2))) = rt
W:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+28)))
	if ru&128 != 0 {
		goto X
	}
	jK = an + 1
	jL = *(*int32)(unsafe.Add(a, uint32(eZ+e3<<2)))
	jM = int32(*(*int16)(unsafe.Add(a, uint32(aF)+36)))
	fa = *(*int32)(unsafe.Add(a, uint32(f)+108))
	rv = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if rv <= fa {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = fa + 1
	ry = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bu = ry + fa*20
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = jL
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = jM
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = jK
	*(*int32)(unsafe.Add(a, uint32(bu))) = 98
Y:
	if e4 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn16823(m, f, aF, 0)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
X:
	*(*int32)(unsafe.Add(a, uint32(e0))) = e5
	jN = e1
	goto K
i:
	aw = 0
	ad = g
	aV = b9
	goto w
m:
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b7 = mw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b7
	dV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mx = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mx <= dV {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = dV + 1
	mA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b8 = mA + dV*20
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = g3
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = g3
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(b8))) = 72
da:
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g4 = mB - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g4
	aw = g4
	ad = b7
	aV = b6
	goto w
Z:
	if E != 11 {
		b9 = av
		goto i
	}
	gZ = 0
	if base.B2i32(l7 == gZ)|aG == gZ {
		goto db
	}
dc:
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g0 == 0 {
		b9 = av
		goto i
	}
	dU = g0
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+54)))
	if mv == 5 {
		b6 = av
		goto m
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	if g1 != 0 {
		dU = g1
		goto dd
	}
	b9 = av
	goto i
de:
	if E == 5 {
		b6 = dD
		goto m
	}
	av = dD
	goto Z
aa:
	if E != 5 {
		goto df
	}
dg:
	dT = 0
	if dS != 0 {
		b6 = dT
		goto m
	}
	aw = dT
	ad = g
	aV = dT
	goto w
aM:
	lU = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if lU == 0 {
		goto dh
	}
di:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if lY&1 != 0 {
		goto z
	}
	gn = 0
	m.StepsLeft = b - 1
	dD = Fn16911(m, l0, l1, 129, gn, gn)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if dD != 0 {
		goto de
	}
z:
	ma = *(*int32)(unsafe.Add(a, uint32(l0)))
	rA = *(*int64)(unsafe.Add(a, uint32(ma)+32))
	if rA&16384 == 0 {
		goto A
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if mb != 0 {
		goto A
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if gp == 0 {
		goto dj
	}
	gq = gp
	gr = 0
	dF = dE + 1
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = (gr + gq&223) * -1640531535
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if gt != 0 {
		gq = gt
		gr = gs
		dF = dF + 1
		goto dk
	}
	dG = gs
dl:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	if gu != 0 {
		goto dm
	}
	gw = b2 + 60
	gx = b2 - -64
dn:
	gy = 13710644
	gz = *(*int32)(unsafe.Add(a, uint32(gw)))
	if gz == 0 {
		dK = gy
		goto B
	}
	gA = gx
	gB = gz
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(gA)))
	me = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if dG != me {
		goto ab
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	dH = mf
	dI = dE
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if dJ == gC {
		goto dq
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[55]))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[55]))))
	if mg != mh {
		goto ab
	}
dr:
	gD = 1
	dH = dH + gD
	dI = dI + gD
	goto dp
dh:
	lV = *(*int32)(unsafe.Add(a, uint32(l0)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(lW)+28))
	if gm == 0 {
		goto z
	}
	lX = *(*int32)(unsafe.Add(a, uint32(gm)+48))
	if lX == 0 {
		goto z
	}
	goto di
ac:
	dS = base.B2i32(gG != 0)
	goto aa
ad:
	gG = gF
	goto ac
A:
	gF = 0
	goto ad
ds:
	if mj != 0 {
		gF = 1
		goto ad
	}
	goto A
dj:
	dG = 0
	goto dl
dm:
	mc = *(*int32)(unsafe.Add(a, uint32(b2)+56))
	md = base.I32_rem_u_s(dG, mc)
	gv = gu + md<<3
	gw = gv
	gx = gv + 4
	goto dn
B:
	mi = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if mi != 0 {
		goto dt
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	goto ds
du:
	dK = gy
	goto B
ab:
	gE = gB - 1
	if gE != 0 {
		gA = b3
		gB = gE
		goto do
	}
	goto du
dq:
	if dJ != 0 {
		goto dr
	}
	dK = b3
	goto B
dt:
	gG = 1
	goto ac
ae:
	dS = gY
	goto aa
af:
	gY = gX
	goto ae
s:
	gX = 0
	goto af
dv:
	if mt != 0 {
		gX = 1
		goto af
	}
	goto s
aN:
	dN = 0
	goto aP
aQ:
	mm = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	mn = base.I32_rem_u_s(dN, mm)
	gN = gM + mn<<3
	gO = gN
	gP = gN + 4
	goto aR
t:
	ms = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if ms != 0 {
		goto dw
	}
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	goto dv
dx:
	dR = gQ
	goto t
L:
	gW = gT - 1
	if gW != 0 {
		gS = b5
		gT = gW
		goto aS
	}
	goto dx
aU:
	if dQ != 0 {
		goto aV
	}
	dR = b5
	goto t
dw:
	gY = 1
	goto ae
df:
	if dS != 0 {
		av = 0
		goto Z
	}
	goto dg
db:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	if mu == 5 {
		b6 = av
		goto m
	}
	goto dc
c9:
	g2 = 0
	m.StepsLeft = b - 1
	my = Fn16410(m, d, 72, g2, b7, g2)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto da
cj:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aW = g6 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aW
	if E == 11 {
		goto dy
	}
	dW = E
dz:
	if F == 0 {
		goto dA
	}
	V = F
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = *(*int32)(unsafe.Add(a, uint32(V)))
	if mC == 0 {
		goto ag
	}
	mD = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if mD == 0 {
		goto ag
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if g9 != 0 {
		V = g9
		goto dB
	}
	ax = dW
	ae = 0
	ay = ac
C:
	if F == ae {
		az = ax
		af = ae
		aA = ay
		ag = g
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mG = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mG <= ca {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ca + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cb = mJ + ca*20
	jR = 0
	*(*int64)(unsafe.Add(a, uint32(cb)+1)) = jR
	mK = 9
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(mK)
	*(*int64)(unsafe.Add(a, uint32(cb)+9)) = jR
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = 0
	az = ax
	af = ae
	aA = ay
	ag = ca
D:
	hc = 5
	if base.B2i32(E == hc)|base.B2i32(az != hc) != 0 {
		ah = ag
		ai = g
		goto n
	}
	mL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if mL == 0 {
		ah = ag
		ai = g
		goto n
	}
	if ag != 0 {
		goto dD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mM = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mM <= dY {
		goto dE
	}
	hd = dY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = hd
	mP = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cd = mP + dY*20
	jS = 0
	*(*int64)(unsafe.Add(a, uint32(cd)+1)) = jS
	mQ = 9
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(mQ)
	*(*int64)(unsafe.Add(a, uint32(cd)+9)) = jS
	he = 0
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = he
	ah = he
	ai = hd
n:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if l6 == 0 {
		aY = ce
		goto ah
	}
	mR = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mR <= ce {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ce + 1
	mU = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aX = mU + ce*20
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(aX))) = 54
dG:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cf <= 0 {
		aY = cf
		goto ah
	}
	mV = *(*int32)(unsafe.Add(a, uint32(d)+104))
	mW = 144
	*(*uint16)(unsafe.Add(a, uint32(mV+cf*20-18))) = uint16(mW)
	aY = cf
ah:
	mX = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mX <= aY {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aY + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aZ = m0 + aY*20
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 30
dI:
	switch az - 1 {
	case 0, 1, 2:
		hf = az
		goto dJ
	case 3:
		goto ai
	case 4:
		goto dK
	case 5:
		goto dL
	default:
	}
	hf = 2
dJ:
	m.StepsLeft = b - 1
	Fn17118(m, l0, hf, l1)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	P = g
	Q = g
d:
	ho = 0
	hp = ho - g6
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(ci)+64))
	ng = *(*int32)(unsafe.Add(a, uint32(ci)+68))
	if nf+ng < ho {
		goto dM
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	nj = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(ni+hp<<2))) = nj
dN:
	if ai != 0 {
		goto dO
	}
	ht = 0
	if base.B2i32(F == ht)|base.B2i32(F == af) == ht {
		goto dP
	}
	cn = af
	a0 = aA
	a1 = ah
	a2 = 0
	a3 = P
	co = g
	a4 = Q
	a5 = g
	goto x
dy:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	if g7 == 11 {
		goto dQ
	}
	g8 = g7
dR:
	dW = g8
	goto dz
dQ:
	g8 = 2
	goto dR
dA:
	az = dW
	af = 0
	aA = ac
	ag = g
	goto D
ag:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+20)))
	if mE == 0 {
		goto dS
	}
	ha = 6
	hb = 1
	if ac != 0 {
		ax = ha
		ae = V
		ay = hb
		goto C
	}
	m.StepsLeft = b - 1
	Fn16823(m, d, l1, l5+1)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	ax = ha
	ae = V
	ay = hb
	goto C
dS:
	ax = 4
	ae = V
	ay = ac
	goto C
dC:
	dX = 0
	m.StepsLeft = b - 1
	mH = Fn16410(m, d, 9, dX, dX, dX)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	az = ax
	af = ae
	aA = ay
	ag = mH
	goto D
dD:
	ah = 0
	ai = ag + 1
	goto n
dE:
	cc = 0
	m.StepsLeft = b - 1
	mN = Fn16410(m, d, 9, cc, cc, cc)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	ah = cc
	ai = mN + 1
	goto n
dF:
	m.StepsLeft = b - 1
	mS = Fn16410(m, d, 54, l5, aW, l6)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto dG
dH:
	m.StepsLeft = b - 1
	mY = Fn16410(m, d, 30, l3, aW, l5)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto dI
ai:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nb = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if nb <= d1 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = d1 + 1
	ne = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ch = ne + d1*20
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = hn
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = hn
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = l9
	*(*int64)(unsafe.Add(a, uint32(ch))) = 9
	P = g
	Q = g
	goto d
dL:
	m.StepsLeft = b - 1
	Fn17119(m, l0, F, l1, 0, l3)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto ai
dK:
	if ad != 0 {
		goto dU
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if m7 == 0 {
		goto dV
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if hk != 0 {
		goto dW
	}
	hl = l0
dX:
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(hl)+20)) = uint8(m8)
	m.StepsLeft = b - 1
	Fn16933(m, l0, l1, l3, l4, 0, -1)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	P = 1
	Q = g
	goto d
dU:
	hg = 1
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if hh != 0 {
		goto dY
	}
	hi = l0
dZ:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(hi)+20)) = uint8(dZ)
	m.StepsLeft = b - 1
	Fn16920(m, l0, l1, aV, l3, l4, l5, dZ, 0, 5, dZ, -1)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if m3 <= d0 {
		goto d0
	}
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = d0 + hj
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cg = m6 + d0*20
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(cg))) = 87
	P = hj
	Q = hg
	goto d
dY:
	hi = hh
	goto dZ
d0:
	m.StepsLeft = b - 1
	m4 = Fn16410(m, d, 87, ad, 1, 0)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	P = 1
	Q = hg
	goto d
dV:
	P = 1
	Q = g
	goto d
dW:
	hl = hk
	goto dX
dT:
	hm = 0
	m.StepsLeft = b - 1
	nc = Fn16410(m, d, 9, hm, l9, hm)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	P = g
	Q = g
	goto d
dM:
	m.StepsLeft = b - 1
	Fn16954(m, ci, d, hp)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto dN
dO:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nk = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if nk <= cj {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cj + 1
	nn = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ck = nn + cj*20
	jT = 0
	*(*int64)(unsafe.Add(a, uint32(ck)+1)) = jT
	no = 9
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(no)
	*(*int64)(unsafe.Add(a, uint32(ck)+9)) = jT
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = 0
	hq = cj
d2:
	np = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nq = *(*int32)(unsafe.Add(a, uint32(d)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+83)))
	if nr != 0 {
		goto d3
	}
	ns = *(*int32)(unsafe.Add(a, uint32(d)+104))
	hr = 20
	hs = ns + ai*hr - hr
d4:
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = np
	cn = af
	a0 = aA
	a1 = ah
	a2 = ai
	a3 = P
	co = g
	a4 = Q
	a5 = hq
	goto x
d1:
	d2 = 0
	m.StepsLeft = b - 1
	nl = Fn16410(m, d, 9, d2, d2, d2)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	hq = nl
	goto d2
d3:
	hs = 13710664
	goto d4
dP:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nt = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if nt <= cl {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cl + 1
	nw = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cm = nw + cl*20
	jU = 0
	*(*int64)(unsafe.Add(a, uint32(cm)+1)) = jU
	nx = 9
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(nx)
	*(*int64)(unsafe.Add(a, uint32(cm)+9)) = jU
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = 0
	hu = cl
d6:
	cn = af
	a0 = aA
	a1 = ah
	a2 = 0
	a3 = P
	co = hu
	a4 = Q
	a5 = g
	goto x
d5:
	d3 = 0
	m.StepsLeft = b - 1
	nu = Fn16410(m, d, 9, d3, d3, d3)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	hu = nu
	goto d6
ck:
	ny = *(*int32)(unsafe.Add(a, uint32(au)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(au)))
	d4 = ny
	d5 = nz
	goto cl
cm:
	eY = l0
	aF = l1
	eZ = l2
	c7 = l3
	an = l5
	bm = l6
	e0 = l10
	f = d
	aa = aw
	bn = aw
	e1 = j
	e2 = aG
	e3 = d4
	bo = ad
	e4 = a0
	bp = a2
	e5 = a3
	e6 = a4
	e7 = a5
	goto V
cp:
	hL = 13710664
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn16823(m, c, i, hJ)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	I = 1
	goto cs
ct:
	if hM != 0 {
		goto d7
	}
	nN = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if nN == 0 {
		ee = h + 36
		goto U
	}
d7:
	hN = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if hN != 0 {
		goto d8
	}
	hO = e
d9:
	nO = 1
	*(*uint8)(unsafe.Add(a, uint32(hO)+20)) = uint8(nO)
	goto cu
d8:
	hO = hN
	goto d9
cv:
	hQ = 0
	m.StepsLeft = b - 1
	nQ = Fn16410(m, c, 76, hQ, hP, hQ)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	goto cw
cx:
	hT = 0
	m.StepsLeft = b - 1
	nT = Fn16828(m, ed, hS, hT, hT)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	cv = nT
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn16890(m, e, cv, aj, 16)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn16239(m, ed, cv)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto cC
cD:
	em = 0
	en = cw
	goto cJ
cH:
	cy = base.I32_extend16_s(R)
	if cy < 0 {
		cE = R
		goto E
	}
	ob = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if ob&32 == 0 {
		cE = R
		goto E
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R == 0 {
		goto ea
	}
	cz = 0
	if 4 <= uint32(R) {
		goto eb
	}
	h0 = cz
	h1 = cz
ec:
	ek = eh + h0*12 + 10
	h2 = h1
	h3 = cy & 3
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	h4 = 1
	h5 = int32(uint32(og^-1)>>5)&h4 + h2
	h6 = h3 - h4
	if h6 != 0 {
		ek = ek + 12
		h2 = h5
		h3 = h6
		goto ed
	}
	cD = h5
aj:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(eh+cy*12)+10)))
	if oh&32 == 0 {
		goto ee
	}
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(i)+36)))
	cE = oi + (R - cD)
E:
	h7 = ak + J
	h8 = hJ + base.I32_extend16_s(cE)
	el = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oj <= el {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = el + 1
	om = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bb = om + el*20
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = h9
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = h9
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = h7
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = h8
	*(*int32)(unsafe.Add(a, uint32(bb))) = 82
	goto k
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = hI
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	n0 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	hU = *(*int32)(unsafe.Add(a, uint32(n0+ak<<4)+8))
	if hU != 0 {
		goto eg
	}
	cx = 0
eh:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+83)))
	if n3 == 0 {
		goto ei
	}
ej:
	if cx != 0 {
		goto ek
	}
el:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	goto k
eg:
	hV = 0
	m.StepsLeft = b - 1
	n1 = Fn16828(m, ef, hU, hV, hV)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	cx = n1
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn16808(m, e, cx, ak+J)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn16239(m, ef, cx)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	goto el
cI:
	m.StepsLeft = b - 1
	n8 = Fn16410(m, c, 83, cp, hW, 0)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	goto k
ea:
	cD = 0
	goto aj
eb:
	hY = cz
	aD = eh + 46
	hZ = cz
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(aD-36))))
	cA = -1
	cB = 5
	cC = 1
	od = int32(*(*uint16)(unsafe.Add(a, uint32(aD-24))))
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(aD-12))))
	of = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	ei = int32(uint32(oc^cA)>>(uint(cB)%32))&cC + hZ + int32(uint32(od^cA)>>(uint(cB)%32))&cC + int32(uint32(oe^cA)>>(uint(cB)%32))&cC + int32(uint32(of^cA)>>(uint(cB)%32))&cC
	ej = hY + 4
	if cy&32764 != ej {
		hY = ej
		aD = aD + 48
		hZ = ei
		goto em
	}
	if R&3 == 0 {
		cD = ei
		goto aj
	}
	h0 = ej
	h1 = ei
	goto ec
ee:
	cE = cD
	goto E
ef:
	m.StepsLeft = b - 1
	ok = Fn16410(m, c, 82, h8, h7, 0)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	goto k
cK:
	m.StepsLeft = b - 1
	op = Fn16410(m, c, 98, J, em, en)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	goto cL
cM:
	id = 0
	ie = id - a9
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	os = *(*int32)(unsafe.Add(a, uint32(cF)+64))
	ot = *(*int32)(unsafe.Add(a, uint32(cF)+68))
	if !(os+ot < id) {
		ov = *(*int32)(unsafe.Add(a, uint32(cF)+72))
		ow = *(*int32)(unsafe.Add(a, uint32(c)+108))
		*(*int32)(unsafe.Add(a, uint32(ov+ie<<2))) = ow
		L = l
		t = G
		u = I
		v = r
		N = s
		w = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn16954(m, cF, c, ie)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	L = l
	t = G
	u = I
	v = r
	N = s
	w = o
	goto c
cN:
	ig = 0
	ih = ig - a9
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	oy = *(*int32)(unsafe.Add(a, uint32(cG)+68))
	if !(ox+oy < ig) {
		oA = *(*int32)(unsafe.Add(a, uint32(cG)+72))
		oB = *(*int32)(unsafe.Add(a, uint32(c)+108))
		*(*int32)(unsafe.Add(a, uint32(oA+ih<<2))) = oB
		L = l
		t = G
		u = I
		v = r
		N = s
		w = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn16954(m, cG, c, ih)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	L = l
	t = G
	u = I
	v = r
	N = s
	w = o
	goto c
cO:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if oC != 0 {
		goto en
	}
	ii = 4
eo:
	bd = ii
	goto cT
en:
	ii = 6
	goto eo
cP:
	ij = 2
	goto cQ
cR:
	ik = ij
	goto cS
g:
	S = d8 + a7
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oY = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oY <= cK {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cK + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	be = o1 + cK*20
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = iF
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(be))) = 64794
	ex = cK
eq:
	iG = base.B2i32(h == n)
	if h == n {
		k = J
		goto o
	}
	if H == 1 {
		goto er
	}
	iK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if H <= iK {
		goto es
	}
	iM = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iM + H
	k = iM + 1
o:
	if X|base.B2i32(bd == 5) == 0 {
		goto et
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if o5&128 == 0 {
		goto eu
	}
	if h == n {
		goto ak
	}
	pg = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	if pg == 0 {
		goto ak
	}
	cN = 0
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = -1
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(h)+52)))
	if iP == 0 {
		cO = iO
		goto al
	}
	ph = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(pi+cN<<1))))
	ez = 0
	eA = ph
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(eA))))
	if pk == pj {
		goto ex
	}
	iQ = ez + 1
	if iP != iQ {
		ez = iQ
		eA = eA + 2
		goto ew
	}
	cO = iO
al:
	iR = cN + k
	eB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pl <= eB {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eB + 1
	po = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bh = po + eB*20
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = iR
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bh))) = 95
ez:
	iS = cN + 1
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	if uint32(iS) < uint32(pp) {
		cN = iS
		goto ev
	}
ak:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if X == 0 {
		C = eC
		goto e
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	if iT == 0 {
		C = eC
		goto e
	}
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+55)))
	if pq&3 == 2 {
		goto eA
	}
	iU = k
eB:
	Y = 0
	iV = 53
	iW = iT + eC
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+80)))
	pr = *(*int32)(unsafe.Add(a, uint32(n)+32))
	iY = *(*int32)(unsafe.Add(a, uint32(pr+Y<<2)))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+201)))
	m.StepsLeft = b - 1
	bi = Fn16453(m, eD, iX, iY, iZ)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	if iZ != 0 {
		eE = bi
		goto am
	}
	if bi != 0 {
		goto eD
	}
eE:
	m.StepsLeft = b - 1
	pu = Fn16741(m, e, iX, bi, iY)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	eE = pu
am:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	pw = base.B2i32(Y == eF-1)
	if Y == eF-1 {
		goto eF
	}
	eG = iV
eG:
	if Y == eF-1 {
		goto eH
	}
	eH = iW
eI:
	px = *(*int32)(unsafe.Add(a, uint32(n)+4))
	K = int32(*(*int16)(unsafe.Add(a, uint32(px+Y<<1))))
	if K < 0 {
		cU = K
		goto F
	}
	py = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if py&32 == 0 {
		cU = K
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if K == 0 {
		goto eJ
	}
	cP = 0
	if 4 <= uint32(K) {
		goto eK
	}
	i2 = cP
	i3 = cP
eL:
	i4 = i2
	eL = eI + i3*12 + 10
	i5 = K & 3
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(eL))))
	i6 = 1
	i7 = int32(uint32(pD^-1)>>5)&i6 + i4
	i8 = i5 - i6
	if i8 != 0 {
		i4 = i7
		eL = eL + 12
		i5 = i8
		goto eM
	}
	cT = i7
an:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(eI+K*12)+10)))
	if pE&32 == 0 {
		goto eN
	}
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+36)))
	cU = pF + (K - cT)
F:
	m.StepsLeft = b - 1
	pG = Fn16806(m, c, eG, nD+base.I32_extend16_s(cU), eH, Y+iU, eE, -2)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < eM {
		goto eO
	}
eP:
	i9 = Y + 1
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	if uint32(i9) < uint32(pK) {
		Y = i9
		iV = eG
		iW = eH
		goto eC
	}
	C = eM
e:
	switch bd - 1 {
	case 0, 1, 2:
		goto eQ
	case 3:
		cV = C
		goto ao
	default:
	case 5:
		goto eR
	}
	if aB != 0 {
		goto eS
	}
	eN = o
eT:
	if nC != 0 {
		goto eU
	}
	m.StepsLeft = b - 1
	Fn16920(m, e, i, hE, W, d8, k, base.I32_extend16_s(H), 0, 5, iG, S)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
eV:
	al = 1
	am = eN
p:
	if aB != 0 {
		goto eW
	}
	c3 = G
eX:
	js = 0
	jt = js - a9
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	qE = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	qF = *(*int32)(unsafe.Add(a, uint32(c4)+68))
	if qE+qF < js {
		goto eY
	}
	qH = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	qI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(qH+jt<<2))) = qI
eZ:
	if k == J {
		goto h
	}
	if H == 1 {
		goto e0
	}
	qK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if H <= qK {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
h:
	ju = 0
	if base.B2i32(l == ju)|base.B2i32(s == ju) != 0 {
		L = l
		t = c3
		u = I
		v = al
		N = s
		w = am
		goto c
	}
	jv = l
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(jv)+16))
	if bl == 0 {
		goto G
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if qL == 0 {
		goto G
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	if qM == 0 {
		goto G
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+21)))
	if qN != 0 {
		jv = bl
		goto e1
	}
	L = l
	t = c3
	u = I
	v = al
	N = s
	w = am
	goto c
cU:
	oF = *(*int32)(unsafe.Add(a, uint32(e)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+16))
	il = *(*int32)(unsafe.Add(a, uint32(oG)+28))
	if il == 0 {
		bw = bv
		goto l
	}
	oH = *(*int32)(unsafe.Add(a, uint32(il)+48))
	if oH == 0 {
		bw = bv
		goto l
	}
	goto cV
cW:
	oL = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if oL != 0 {
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if in == 0 {
		goto e2
	}
	er = eq + 1
	io = in
	ip = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = (ip + io&223) * -1640531535
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if ir != 0 {
		er = er + 1
		io = ir
		ip = iq
		goto e3
	}
	es = iq
e4:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+60))
	is = *(*int32)(unsafe.Add(a, uint32(cH)+68))
	if is != 0 {
		goto e5
	}
	iu = cH + 60
	iv = cH - -64
e6:
	iw = 13710644
	ix = *(*int32)(unsafe.Add(a, uint32(iu)))
	if ix == 0 {
		ew = iw
		goto H
	}
	iy = iv
	iz = ix
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(iy)))
	oO = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	if es != oO {
		goto ap
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	et = eq
	eu = oP
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if ev == iA {
		goto e9
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[55]))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[55]))))
	if oQ != oR {
		goto ap
	}
fa:
	iB = 1
	et = et + iB
	eu = eu + iB
	goto e8
e2:
	es = 0
	goto e4
e5:
	oM = *(*int32)(unsafe.Add(a, uint32(cH)+56))
	oN = base.I32_rem_u_s(es, oM)
	it = is + oN<<3
	iu = it
	iv = it + 4
	goto e6
H:
	oS = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	if oS != 0 {
		goto g
	}
	goto cX
fb:
	ew = iw
	goto H
ap:
	iC = iz - 1
	if iC != 0 {
		iy = cI
		iz = iC
		goto e7
	}
	goto fb
e9:
	if ev != 0 {
		goto fa
	}
	ew = cI
	goto H
cY:
	m.StepsLeft = b - 1
	Fn16954(m, cJ, c, iE)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	L = l
	t = G
	u = I
	v = r
	N = s
	w = o
	goto c
ep:
	m.StepsLeft = b - 1
	oZ = Fn16398(m, c, 26, S, aj, J, iF)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	ex = oZ
	goto eq
er:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if iH != 0 {
		iJ = iH - 1
		*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(iJ)
		o3 = *(*int32)(unsafe.Add(a, uint32(hH+iJ&255<<2)))
		k = o3
		goto o
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	iI = o2 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iI
	k = iI
	goto o
es:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = iK - H
	iL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = iL + H
	k = iL
	goto o
et:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	C = o4
	goto e
eu:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+108))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if o6 <= ey {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ey + 1
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bf = o9 + ey*20
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = iN
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = iN
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bf))) = 144
fd:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if X == 0 {
		C = cL
		goto e
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pa <= cL {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cL + 1
	pd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bg = pd + cL*20
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(bg))) = 54
ff:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if cM <= 0 {
		C = cM
		goto e
	}
	pe = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pf = 144
	*(*uint16)(unsafe.Add(a, uint32(pe+cM*20-18))) = uint16(pf)
	C = cM
	goto e
fc:
	m.StepsLeft = b - 1
	o7 = Fn16410(m, c, 144, S, k, 0)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	goto fd
fe:
	m.StepsLeft = b - 1
	pb = Fn16410(m, c, 54, k, aj, X)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto ff
ex:
	cO = ez
	goto al
ey:
	m.StepsLeft = b - 1
	pm = Fn16410(m, c, 95, S, cO, iR)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto ez
eA:
	iU = J
	goto eB
eD:
	pt = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if pt != 0 {
		eE = bi
		goto am
	}
	goto eE
eF:
	eG = 54
	goto eG
eH:
	eH = aj
	goto eI
eJ:
	cT = 0
	goto an
eK:
	i0 = cP
	aE = eI + 46
	i1 = cP
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(aE-36))))
	cQ = -1
	cR = 5
	cS = 1
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(aE-24))))
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(aE-12))))
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	eJ = int32(uint32(pz^cQ)>>(uint(cR)%32))&cS + i0 + int32(uint32(pA^cQ)>>(uint(cR)%32))&cS + int32(uint32(pB^cQ)>>(uint(cR)%32))&cS + int32(uint32(pC^cQ)>>(uint(cR)%32))&cS
	eK = i1 + 4
	if K&32764 != eK {
		i0 = eJ
		aE = aE + 48
		i1 = eK
		goto fg
	}
	if K&3 == 0 {
		cT = eJ
		goto an
	}
	i2 = eJ
	i3 = eK
	goto eL
eN:
	cU = cT
	goto F
eO:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pJ = 144
	*(*uint16)(unsafe.Add(a, uint32(pI+eM*20-18))) = uint16(pJ)
	goto eP
ao:
	pO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pO <= cV {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cV + 1
	pR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cW = pR + cV*20
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(cW)+16)) = jb
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = jb
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = hx
	*(*int64)(unsafe.Add(a, uint32(cW))) = 9
	al = r
	am = o
	goto p
eR:
	m.StepsLeft = b - 1
	Fn17119(m, e, cr, i, h, S)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cV = pN
	goto ao
eQ:
	m.StepsLeft = b - 1
	Fn17034(m, e, bd, h)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	al = r
	am = o
	goto p
fh:
	ja = 0
	m.StepsLeft = b - 1
	pP = Fn16410(m, c, 9, ja, hx, ja)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	al = r
	am = o
	goto p
eS:
	jc = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if jc != 0 {
		goto fi
	}
	jd = e
fj:
	je = 1
	*(*uint8)(unsafe.Add(a, uint32(jd)+20)) = uint8(je)
	eN = o + je
	goto eT
fi:
	jd = jc
	goto fj
eU:
	pS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pS <= C {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = C + 1
	pV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cX = pV + C*20
	*(*int32)(unsafe.Add(a, uint32(cX)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(cX))) = 171
fl:
	m.StepsLeft = b - 1
	Fn16920(m, e, i, hE, W, d8, k, base.I32_extend16_s(H), 0, 5, iG, S)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pX <= eO {
		goto fm
	}
	jh = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eO + jh
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cY = p0 + eO*20
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(cY))) = 172
	al = jh
	am = eN
	goto p
fk:
	jf = 0
	m.StepsLeft = b - 1
	pT = Fn16410(m, c, 171, W, jf, jf)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	goto fl
fm:
	jg = 0
	m.StepsLeft = b - 1
	pY = Fn16410(m, c, 172, W, jg, jg)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto eV
eW:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if p2 <= eP {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eP + 1
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cZ = p5 + eP*20
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 87
fo:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if p6 <= c0 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c0 + 1
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c1 = p9 + c0*20
	jV = 0
	*(*int64)(unsafe.Add(a, uint32(c1)+1)) = jV
	qa = 9
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(qa)
	*(*int64)(unsafe.Add(a, uint32(c1)+9)) = jV
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = 0
	ji = c0
fq:
	jj = G ^ -1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	qb = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	qc = *(*int32)(unsafe.Add(a, uint32(c2)+68))
	if qb+qc < 0 {
		goto fr
	}
	qe = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	qf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(qe+jj<<2))) = qf
fs:
	jk = C - ex
	qg = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bj = qg - 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bj
	qh = *(*int32)(unsafe.Add(a, uint32(ee)))
	if qh == 0 {
		goto aq
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if qi <= eR {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eR + 1
	ql = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bk = ql + eR*20
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = jl
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = jl
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(bk))) = 51
aq:
	if 0 < jk {
		goto fu
	}
fv:
	m.StepsLeft = b - 1
	Fn17034(m, e, 2, h)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	qA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qB = *(*int32)(unsafe.Add(a, uint32(c)))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(qB)+83)))
	if qC != 0 {
		goto fw
	}
	qD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	jr = qD + ji*20
fx:
	*(*int32)(unsafe.Add(a, uint32(jr)+8)) = qA
	c3 = bj
	goto eX
fn:
	m.StepsLeft = b - 1
	p3 = Fn16410(m, c, 87, aB, 1, 0)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto fo
fp:
	eQ = 0
	m.StepsLeft = b - 1
	p7 = Fn16410(m, c, 9, eQ, eQ, eQ)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	ji = p7
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn16954(m, c2, c, jj)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	goto fs
ft:
	m.StepsLeft = b - 1
	qj = Fn16410(m, c, 51, cw, bj, 0)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	goto aq
fu:
	eS = ex * 20
	jm = jk + 1
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qm = *(*int32)(unsafe.Add(a, uint32(c)))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+83)))
	if qn == 0 {
		goto fz
	}
	Z = 13710664
fA:
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(X == 0)&base.B2i32(eT == 144) != 0 {
		goto ar
	}
	qq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[61]))))
	if qs&1 != 0 {
		goto fB
	}
	jn = qr
fC:
	qt = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	qu = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	qv = int32(*(*int8)(unsafe.Add(a, uint32(Z)+1)))
	m.StepsLeft = b - 1
	qw = Fn16806(m, c, eT, qq, jn, qt, qu, qv)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if jo <= 0 {
		goto ar
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*uint16)(unsafe.Add(a, uint32(qy+jo*20-18))) = uint16(qp)
ar:
	jp = 1
	jq = jm - jp
	if jp < jq {
		eS = eS + 20
		jm = jq
		goto fy
	}
	goto fv
fz:
	qo = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = qo + eS
	goto fA
fB:
	jn = bj
	goto fC
fw:
	jr = 13710664
	goto fx
eY:
	m.StepsLeft = b - 1
	Fn16954(m, c4, c, jt)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	goto eZ
e0:
	if k == 0 {
		goto h
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if 7 < uint32(eU) {
		goto h
	}
	qJ = eU + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(qJ)
	*(*int32)(unsafe.Add(a, uint32(hH+eU<<2))) = k
	goto h
fD:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if qO <= eV {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eV + 1
	qR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c5 = qR + eV*20
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = jx
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = jx
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = hG
	*(*int64)(unsafe.Add(a, uint32(c5))) = 9
fF:
	qS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qT = *(*int32)(unsafe.Add(a, uint32(c)))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(qT)+83)))
	if qU != 0 {
		goto fG
	}
	qV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	jy = qV + s*20
fH:
	*(*int32)(unsafe.Add(a, uint32(jy)+8)) = qS
	L = l
	t = c3
	u = I
	v = al
	N = 0
	w = am
	goto c
G:
	goto fD
fE:
	jw = 0
	m.StepsLeft = b - 1
	qP = Fn16410(m, c, 9, jw, hG, jw)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	goto fF
fG:
	jy = 13710664
	goto fH
cZ:
	c6 = ea + 1
	if !(cq <= c6) {
		jz = nA + c6<<3
		qW = *(*int32)(unsafe.Add(a, uint32(jz)))
		qX = *(*int32)(unsafe.Add(a, uint32(jz)+4))
		jB = cq
		eW = qW
		jC = c6
		eX = qX
		goto c0
	}
	eY = e
	aF = i
	eZ = d7
	c7 = W
	an = cp
	bm = X
	e0 = hy
	f = c
	aa = hz
	bn = t
	e1 = hA
	e2 = n
	e3 = c6
	bo = aB
	e4 = u
	bp = hD
	e5 = v
	e6 = w
	e7 = hF
	goto V
c1:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	qY = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if qY <= e8 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = e8 + 1
	q1 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	c8 = q1 + e8*20
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = jE
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = jE
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(c8))) = 9
fJ:
	q2 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	q3 = *(*int32)(unsafe.Add(a, uint32(f)))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(q3)+83)))
	if q4 != 0 {
		goto fK
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	jF = q5 + e7*20
fL:
	*(*int32)(unsafe.Add(a, uint32(jF)+8)) = q2
	goto c2
fI:
	jD = 0
	m.StepsLeft = b - 1
	qZ = Fn16410(m, f, 9, jD, bp, jD)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	goto fJ
fK:
	jF = 13710664
	goto fL
c3:
	m.StepsLeft = b - 1
	q7 = Fn16410(m, f, 17, bo, bn, 0)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	goto c4
c5:
	if bm == 0 {
		bs = ao
		goto as
	}
	ra = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if ra <= ao {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = ao + 1
	rd = *(*int32)(unsafe.Add(a, uint32(f)+104))
	br = rd + ao*20
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(br))) = 54
fN:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if c9 <= 0 {
		bs = c9
		goto as
	}
	re = *(*int32)(unsafe.Add(a, uint32(f)+104))
	rf = 144
	*(*uint16)(unsafe.Add(a, uint32(re+c9*20-18))) = uint16(rf)
	bs = c9
as:
	rg = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if rg <= bs {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = bs + 1
	rj = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bt = rj + bs*20
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bt))) = 30
fP:
	m.StepsLeft = b - 1
	Fn17118(m, eY, 2, aF)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	goto y
fM:
	m.StepsLeft = b - 1
	rb = Fn16410(m, f, 54, an, aa, bm)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	goto fN
fO:
	m.StepsLeft = b - 1
	rh = Fn16410(m, f, 30, c7, aa, an)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	goto fP
c6:
	jH = 0
	m.StepsLeft = b - 1
	rm = Fn16410(m, f, 9, jH, aa, jH)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto y
c7:
	m.StepsLeft = b - 1
	Fn16954(m, db, f, jJ)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	goto W
c8:
	m.StepsLeft = b - 1
	rw = Fn16410(m, f, 98, jK, jM, jL)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	goto Y
	goto Y
}
