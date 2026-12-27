//go:build !arm64 && !amd64

package p3

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	"unsafe"
)

func Fn1167(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn711(m, g, e, 8805900, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1168(m, n, o)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn14587(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gL, gM, qH, qI, bK, qJ, dn, bL, gN, do, dp, c, qK, dq, gO, qL int32
	var qM, qN, qO, j, qP, qQ, qR, gP, qS, qT, bM, gQ, qU, bN, gR, qV int32
	var qW, gS, qX, dr, qY, ds, Q, qZ, q0, q1, dt, q2, q3, q4, q5, q6 int32
	var gT, q7, gU, gV, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, du, gW, gX, gY int32
	var dv, bO, rw, rx, q, ry, rz, g, au, h, gZ, r, n, G, H, rA int32
	var g0, g1, bP, rB, g2, g3, g4, rC, g5, g6, g7, rD, g8, g9, ha, hb int32
	var rE, hc, hd, he, rF, hf, hg, hh, rG, hi, hj, hk, rH, hl, rI, hm int32
	var R, hn, N, ho, hp, av, aw, aU, rJ, hq, hr, dw, rK, hs, ht, hu int32
	var rL, hv, hw, rM, rN, hx, ax, hy, bQ, bR, dx, bS, rO, hz, hA, dy int32
	var hB, rP, rQ, hC, aV, aW, hD, bT, hE, bU, hF, hG, s, t, u, O int32
	var hH, rR, dz, dA, hI, rS, rT, rU, d, bV, rV, k, dB, hJ, rW, rX int32
	var rY, bW, aX, hK, S, rZ, T, dC, ay, r0, hL, hM, dD, dE, dF, dG int32
	var r1, hN, hO, hP, dH, dI, bX, bY, r2, hQ, r3, hR, hS, aY, r4, r5 int32
	var r6, r7, hT, hU, hV, dJ, aZ, a0, r8, hW, r9, hX, sa, hY, hZ, h0 int32
	var h1, h2, dK, U, V, sb, h3, sc, h4, sd, h5, se, h6, sf, h7, sg int32
	var h8, h9, a1, bZ, sh, si, sj, b0, sk, dL, sl, ia, ib, ic, dM, b1 int32
	var sm, sn, id, so, a2, sp, sq, sr, ie, az, dN, P, I, dO, W, ss int32
	var dP, X, st, ig, ih, su, ii, ij, sv, ik, il, sw, im, in, sx, io int32
	var ip, sy, iq, ir, sz, sA, is, a3, aA, aB, b2, sB, it, sC, iu, iv int32
	var sD, iw, ix, sE, sF, iy, iz, b3, dQ, b4, sG, iA, iB, sH, sI, iC int32
	var iD, v, w, sJ, iE, iF, dR, iG, sK, a4, sL, iH, sM, sN, sO, b5 int32
	var iI, x, iJ, iK, sP, sQ, iL, sR, iM, sS, iN, iO, sT, iP, sU, iQ int32
	var sV, iR, sW, iS, iT, iU, iV, a5, iW, iX, sX, sY, iY, sZ, b6, dS int32
	var y, iZ, i0, i1, s0, i2, s1, i3, i4, dT, i5, s2, aC, i6, b7, dU int32
	var i7, i8, i9, ja, dV, jb, jc, jd, b8, je, jf, jg, dW, dX, jh, ji int32
	var jj, jk, jl, jm, jn, jo, s3, b9, jp, jq, ca, dY, dZ, jr, d0, d1 int32
	var js, aD, d2, jt, s4, ju, jv, jw, jx, jy, jz, jA, jB, jC, a6, d3 int32
	var d4, jD, d5, d6, s5, s6, jE, aE, d7, jF, s7, jG, jH, d8, jI, s8 int32
	var jJ, jK, jL, s9, d9, ta, aj, tb, aF, tc, z, jM, td, jN, te, jO int32
	var tf, jP, tg, jQ, th, ti, jR, jS, ak, tj, tk, tl, J, jT, tm, tn int32
	var jU, to, tp, jV, jW, tq, jX, Y, tr, jY, A, jZ, j0, ts, tt, j1 int32
	var tu, j2, tv, j3, j4, tw, j5, tx, j6, ty, j7, tz, j8, j9, ka, a7 int32
	var kb, kc, kd, tA, tB, ke, a8, kf, tC, kg, kh, tD, ki, kj, ea, tE int32
	var tF, a9, cb, tG, Z, tH, kk, al, kl, tI, cc, tJ, eb, km, tK, tL int32
	var kn, tM, tN, ko, tO, tP, kp, kq, kr, cd, ks, tQ, tR, kt, ku, B int32
	var kv, tS, aa, tT, kw, tU, tV, kx, tW, tX, ky, tY, tZ, kz, t0, t1 int32
	var kA, t2, t3, kB, t4, t5, kC, t6, t7, kD, kE, kF, ba, kG, t8, kH int32
	var t9, kI, kJ, ua, ub, kK, ab, uc, kL, am, kM, ud, ce, ue, kN, kO int32
	var uf, ug, kP, uh, ui, kQ, kR, uj, uk, kS, kT, kU, cf, kV, ul, um int32
	var kW, kX, C, kY, un, ac, uo, kZ, up, uq, k0, ur, us, k1, ut, uu int32
	var k2, uv, uw, k3, ux, uy, k4, k5, uz, uA, k6, uB, uC, k7, k8, k9 int32
	var bb, la, uD, lb, uE, lc, ld, uF, uG, le, lf, uH, ad, ec, l, uI int32
	var lg, D, lh, li, uJ, uK, lj, lk, uL, ll, uM, lm, uN, ln, uO, lo int32
	var uP, lp, uQ, lq, lr, ls, lt, bc, lu, uR, uS, lv, lw, E, lx, ly int32
	var uT, uU, lz, uV, lA, uW, lB, uX, lC, uY, lD, uZ, lE, u0, lF, lG int32
	var lH, lI, bd, lJ, u1, u2, lK, lL, an, u3, lM, u4, lN, u5, lO, u6 int32
	var lP, lQ, be, u7, u8, lR, ao, u9, lS, va, lT, vb, lU, vc, lV, lW int32
	var bf, vd, ve, vf, lX, vg, aG, vh, cg, lY, ap, lZ, vi, ch, vj, l2 int32
	var vk, vl, l3, vm, vn, l4, vo, vp, l5, l6, l7, l8, l9, ci, vq, vr int32
	var ma, mb, vs, ed, ee, mc, md, aq, me, vt, cj, vu, mf, vv, vw, mg int32
	var mh, vx, vy, mi, vz, vA, mj, mk, ml, mm, ck, vB, vC, mn, ef, mo int32
	var mp, mq, F, mr, vD, ae, vE, ms, vF, vG, mt, mu, vH, vI, mv, vJ int32
	var vK, mw, vL, vM, mx, vN, vO, my, vP, vQ, mz, vR, vS, mA, mB, mC int32
	var mD, bg, vT, mE, vU, mF, mG, vV, vW, mH, mI, vX, vY, vZ, v0, cl int32
	var mJ, aH, v1, eg, mK, mL, mM, aI, eh, mN, v2, mO, mP, v3, v4, v5 int32
	var bh, v6, mQ, v7, mR, v8, v9, mS, mT, aJ, wa, mU, wb, wc, wd, mV int32
	var mW, af, mX, we, mY, mZ, wf, bi, ei, wg, wh, m0, m1, m2, wi, m3 int32
	var wj, m4, wk, wl, m5, wm, m6, wn, cm, m7, m8, ej, bj, ag, ar, wo int32
	var wp, ek, wq, el, em, en, m9, na, wr, nb, eo, ep, eq, ws, cn, er int32
	var nc, co, es, nd, et, eu, cp, ev, ne, wt, cq, ew, ex, ey, ez, eA int32
	var eB, wu, cr, wv, cs, ww, ct, eC, nf, cu, eD, cv, eE, eF, eG, eH int32
	var eI, cw, wx, cx, wy, cy, eJ, ng, nh, wz, eK, wA, ni, eL, wB, i int32
	var ah, f, nj, nk, nl, nm, nn, bk, no, np, nq, nr, ns, nt, nu, nv int32
	var nw, eM, nx, ny, nz, eN, nA, nB, nC, nD, nE, eO, nF, nG, nH, nI int32
	var nJ, nK, ai, p, e, bl, eP, eQ, eR, nL, nM, nN, K, L, wC, nO int32
	var wD, nP, wE, nQ, wF, nR, wG, nS, wH, nT, wI, nU, wJ, eS, eT, eU int32
	var nV, nW, nX, nY, eV, eW, wK, eX, nZ, n0, n1, cz, cA, eY, n2, eZ int32
	var e0, n3, wL, cB, e1, wM, wN, n4, n5, n6, n7, n8, n9, oa, aK, ob int32
	var aL, aM, wO, e2, wP, wQ, e3, wR, e4, wS, wT, wU, wV, wW, wX, wY int32
	var wZ, cC, oc, cD, e5, cE, e6, od, oe, of, aN, aO, og, e7, oh, e8 int32
	var oi, e9, oj, fa, ok, ol, om, on, oo, op, oq, or, fb, fc, fd, fe int32
	var os, ot, ou, ov, ow, ff, fg, ox, fh, oy, oz, oA, fi, oB, oC, oD int32
	var cF, fj, fk, oE, fl, fm, fn, fo, w0, w1, fp, oF, oG, cG, cH, cI int32
	var oH, aP, cJ, as, w2, oI, oJ, fq, bm, cK, fr, cL, w3, cM, w4, w5 int32
	var fs, w6, w7, w8, ft, w9, xa, xb, cN, xc, xd, xe, bn, oK, oL, oM int32
	var fu, fv, oN, fw, fx, xf, xg, xh, cO, oO, cP, xi, cQ, xj, fy, fz int32
	var fA, oP, fB, xk, xl, fC, oQ, oR, cR, cS, cT, oS, aQ, cU, bo, xm int32
	var fD, cV, cW, xn, cX, oT, oU, bp, cY, cZ, xo, c0, xp, at, xq, xr int32
	var xs, xt, fE, xu, xv, xw, fF, xx, xy, xz, bq, oV, oW, oX, oY, oZ int32
	var o0, fG, fH, fI, o1, xA, xB, br, xC, o2, o3, o4, o5, bs, bt, bu int32
	var o6, o7, xD, xE, xF, bv, xG, o8, o9, pa, pb, pc, c1, c2, c3, c4 int32
	var pd, xH, aR, xI, xJ, xK, xL, xM, xN, xO, bw, pe, c5, xP, fJ, bx int32
	var c6, xQ, c7, pf, pg, by, ph, pi, xR, pj, xS, bz, fK, xT, xU, fL int32
	var pk, pl, pm, pn, fM, bA, po, pp, pq, pr, fN, fO, fP, xV, xW, fQ int32
	var ps, pt, fR, c8, fS, fT, fU, fV, pu, fW, fX, fY, fZ, xX, xY, xZ int32
	var f0, pv, pw, c9, bB, da, px, db, dc, dd, x0, f1, bC, x1, bD, de int32
	var py, pz, bE, df, dg, x2, dh, x3, x4, f2, x5, x6, x7, f3, x8, x9 int32
	var ya, f4, yb, yc, yd, bF, di, ye, f5, bG, yf, bH, dj, pA, bI, pB int32
	var pC, pD, yg, pE, yh, f6, f7, yi, yj, f8, pF, pG, pH, pI, f9, bJ int32
	var pJ, pK, pL, ga, gb, gc, pM, yk, yl, gd, pN, pO, ge, gf, gg, dk int32
	var gh, gi, gj, gk, gl, gm, gn, pP, ym, gp, pQ, pR, gq, pS, pT, pU int32
	var gr, pV, pW, pX, gs, pY, pZ, p0, p1, gt, p2, p3, dl, aS, gu, p4 int32
	var p5, p6, p7, p8, p9, qa, gv, gw, qb, gx, yn, yo, yp, dm, qc, qd int32
	var qe, qf, gy, gz, gA, gB, gC, qg, gD, gE, gF, yq, gG, qh, qi, gH int32
	var qj, qk, ql, gI, qm, qn, qo, gJ, qp, qq, qr, qs, yr, aT, qt, o int32
	var ys, yt, qu, yu, yv, yw, qv, qw, yx, yy, yz, qx, yA, qy, yB, qz int32
	var yC, yD, yE, yF, yG, qA, qB, qC, qD, qE, gK, qF, qG int32
	_, _ = s4, s7
	gL = 0
	if l0 == gL {
		goto C
	}
	gM = 1
	if l0 == 0 {
		bK = gM
		goto D
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if qH == 0 {
		bK = gM
		goto D
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = qI | 2
	bK = 7
D:
	if bK <= 0 {
		goto C
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	dn = l0
	bL = l1
	gN = qJ
	do = bK
	dp = gL
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gN != 0 {
		goto Y
	}
	qC = dn
	qD = bL
	qE = 0
	gK = do
	qF = dp
Z:
	qG = qF + 1
	if qG != gK {
		dn = qC
		bL = qD
		gN = qE
		do = gK
		dp = qG
		goto X
	}
C:
	m.StepsLeft = b
	return
Y:
	c = dn
	qK = bL
	dq = bL
	gO = 0
	qL = do
	qM = dp
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qN = *(*int32)(unsafe.Add(a, uint32(dq)))
	qO = m.G0
	j = qO - 16
	m.G0 = j
	if c == 0 {
		goto j
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if qP != 0 {
		goto v
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	if qQ != 0 {
		goto v
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if qR&4 == 0 {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+360))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	bM = qS * qT
	if 8 <= uint32(bM) {
		goto ac
	}
	gQ = int32(uint32(gP*bM+7) >> 3)
ad:
	*(*uint8)(unsafe.Add(a, uint32(c)+446)) = uint8(bM)
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+442)))
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(qU)
	bN = gQ + 1
	m.StepsLeft = b - 1
	gR = Fn14548(m, c, bN)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(qW)
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = gR
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+438)))
	qX = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if qX == 1 {
		goto ae
	}
	dr = gS
af:
	qY = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if qY == 1 {
		goto ag
	}
	ds = dr
ah:
	if ds != 0 {
		goto ai
	}
	Q = 8
aj:
	*(*uint8)(unsafe.Add(a, uint32(c)+438)) = uint8(Q)
	if uint32(Q) < 16 {
		goto E
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if qZ != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	q0 = Fn14548(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = q0
	dt = 1
	if uint32(int32(uint32(Q)>>5)&dt+int32(uint32(Q)>>7)+int32(uint32(Q)>>4)&dt+int32(uint32(Q)>>6)&dt) < 2 {
		goto F
	}
	m.StepsLeft = b - 1
	q2 = Fn14548(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = q2
F:
	if uint32(Q) < 32 {
		goto E
	}
	m.StepsLeft = b - 1
	q4 = Fn14547(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = q4
E:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if q6 != 0 {
		goto ak
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = q9
al:
	ra = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = ra
v:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if rb == 0 {
		goto k
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if rc&2 == 0 {
		goto k
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	switch rd {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	case 5:
		goto ar
	case 6:
		goto as
	default:
	}
k:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+439)))
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(rv)
	du = *(*int32)(unsafe.Add(a, uint32(c)+372))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = du
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(gX)
	gY = gX * gW
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(gY)
	dv = gY & 255
	if 8 <= uint32(dv) {
		goto at
	}
	bO = int32(uint32(dv*du+7) >> 3)
au:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bO
	if bO != 0 {
		goto av
	}
aw:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if rx == 0 {
		goto p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	if 5 < uint32(q) {
		goto p
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if ry&2 == 0 {
		goto p
	}
	rz = *(*int32)(unsafe.Add(a, uint32(c)+396))
	g = rz + 1
	if uint32(q) <= 5 {
		goto ax
	}
ay:
	rS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if rS != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn14599(m, c)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
j:
	m.G0 = j + 16
	qA = gO + 1
	qB = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(qA) < uint32(qB) {
		dq = dq + 4
		gO = qA
		goto aa
	}
	qC = c
	qD = qK
	qE = qB
	gK = qL
	qF = qM
	goto Z
G:
	m.StepsLeft = b - 1
	Fn14552(m, c, 8525261)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn14552(m, c, 8413698)
	a = m.M
	b = m.StepsLeft
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gQ = gP * int32(uint32(bM)>>3)
	goto ad
a:
	m.StepsLeft = b
	return
ae:
	dr = gS & 31
	goto af
ag:
	ds = dr & 47
	goto ah
ai:
	Q = ds
	goto aj
ak:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+364))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if q7&2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+368)) = gT
		goto al
	}
	gU = 7
	gV = 3
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = int32(uint32(gT+gU) >> (uint(gV) % 32))
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = int32(uint32(q8+gU) >> (uint(gV) % 32))
	goto v
as:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rt&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn14599(m, c)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	goto j
ar:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rq&1 == 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn14599(m, c)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	goto j
aq:
	ro = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if ro&3 == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn14599(m, c)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	goto j
ap:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rl&3 == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	Fn14599(m, c)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto j
ao:
	rj = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if rj&7 == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn14599(m, c)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	goto j
an:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rg&7 == 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	Fn14599(m, c)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	goto j
am:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if re&7 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn14599(m, c)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	goto j
aD:
	rh = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 4 < uint32(rh) {
		goto k
	}
	goto aE
aB:
	rm = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 2 < uint32(rm) {
		goto k
	}
	goto aC
az:
	rr = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 1 < uint32(rr) {
		goto k
	}
	goto aA
at:
	bO = int32(uint32(dv)>>3) * du
	goto au
av:
	rw = *(*int32)(unsafe.Add(a, uint32(c)+396))
	base.MemoryCopy(m, rw+1, qN, bO)
	goto aw
p:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if rU != 0 {
		goto aF
	}
aG:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+442)))
	if mI != vX {
		goto G
	}
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+447)))
	if mI != vY {
		goto G
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+744)))
	if vZ&4 == 0 {
		goto l
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+748)))
	if v0 != 64 {
		goto l
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if cl&2 == 0 {
		m6 = cl
		goto aH
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	switch v1 - 8 {
	case 0:
		goto aI
	default:
	case 8:
		goto aJ
	}
l:
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	m6 = wm
aH:
	if m6&255 != 3 {
		goto b
	}
	wn = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if wn < 0 {
		goto b
	}
	cm = j + 4
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+424)))
	if m7 == 0 {
		goto b
	}
	m8 = 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+9)))
	if base.B2i32(m8<<(uint(ej)%32) <= m7)|base.B2i32(base.I32_popcnt(ej) != m8) != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ag = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ar = bj + ag
	wo = *(*int32)(unsafe.Add(a, uint32(cm)))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+11)))
	ek = (0 - wo*wp) & 7
	switch base.I32_ctz(ej) {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	default:
	}
b:
	eL = j + 4
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+11)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+438)))
	f = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if 33554431 <= uint32(f) {
		goto aO
	}
	nj = 8
	if base.B2i32(ah&nj == 0)|base.B2i32(ah == nj) != 0 {
		ai = -257
		p = ah
		goto q
	}
	if f == 0 {
		goto aP
	}
	nk = f & 3
	nl = 0
	if 4 <= uint32(f) {
		goto aQ
	}
	nB = nl
	nC = i
aR:
	nD = nB
	nE = nk
	eO = nC + 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = int32(*(*int8)(unsafe.Add(a, uint32(eO))))
	nG = nF & 255
	if nF < 0 {
		goto aT
	}
	nH = nG
aU:
	nI = nD + nH
	nJ = 1
	nK = nE - nJ
	if nK != 0 {
		nD = nI
		nE = nK
		eO = eO + nJ
		goto aS
	}
	ai = nI
	p = ah
q:
	e = int32(uint32(wB+7) >> 3)
	if p == 16 {
		goto aV
	}
	if p&16 == 0 {
		aP = ai
		cJ = i
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+400))
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(e5)
	cE = i + e5
	e6 = cD + e5
	if e == 0 {
		goto aW
	}
	od = 3
	oe = e & od
	if uint32(e-1) < uint32(od) {
		goto aX
	}
	of = 0
	aN = cE
	aO = e6
	og = e & 60
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(e7)
	oh = 1
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(aN+oh))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oh))) = uint8(e8)
	oi = 2
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(aN+oi))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oi))) = uint8(e9)
	oj = 3
	fa = int32(*(*int8)(unsafe.Add(a, uint32(aN+oj))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oj))) = uint8(fa)
	ok = e7 & 255
	if e7 < 0 {
		goto aZ
	}
	ol = ok
a0:
	om = e8 & 255
	if e8 < 0 {
		goto a1
	}
	on = om
a2:
	oo = e9 & 255
	if e9 < 0 {
		goto a3
	}
	op = oo
a4:
	oq = fa & 255
	if fa < 0 {
		goto a5
	}
	or = oq
a6:
	fb = of + ol + on + op + or
	fc = 4
	fd = aN + fc
	fe = aO + fc
	os = og - fc
	if os != 0 {
		of = fb
		aN = fd
		aO = fe
		og = os
		goto aY
	}
	if oe == 0 {
		cF = fb
		fj = fd
		fk = fe
		goto I
	}
	ot = fb
	ou = fd
	ov = fe
a7:
	ow = ot
	ff = ou
	fg = ov
	ox = oe
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*int8)(unsafe.Add(a, uint32(ff))))
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(fh)
	oy = fh & 255
	if fh < 0 {
		goto a9
	}
	oz = oy
ba:
	oA = ow + oz
	fi = 1
	oB = ff + fi
	oC = fg + fi
	oD = ox - fi
	if oD != 0 {
		ow = oA
		ff = oB
		fg = oC
		ox = oD
		goto a8
	}
	cF = oA
	fj = oB
	fk = oC
I:
	if uint32(f) <= uint32(e) {
		cI = cF
		goto J
	}
	oE = cF
	fl = cE
	fm = fj
	fn = fk
	fo = e + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	fp = w0 - w1
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(fp)
	oF = fp & 255
	if base.I32_extend8_s(fp) < 0 {
		goto bc
	}
	oG = oF
bd:
	cG = oE + oG
	if uint32(ai) < uint32(cG) {
		cI = cG
		goto J
	}
	cH = 1
	if uint32(fo) < uint32(f) {
		oE = cG
		fl = fl + cH
		fm = fm + cH
		fn = fn + cH
		fo = fo + cH
		goto bb
	}
	cI = cG
J:
	if uint32(ai) <= uint32(cI) {
		aP = ai
		cJ = i
		goto H
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oH != 0 {
		goto be
	}
bf:
	aP = cI
	cJ = cD
H:
	if p == 32 {
		goto bg
	}
	if p&32 == 0 {
		aQ = aP
		cU = cJ
		goto K
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xi = 2
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(xi)
	if f == 0 {
		goto bh
	}
	cQ = 1
	xj = *(*int32)(unsafe.Add(a, uint32(c)+392))
	fy = xj + cQ
	fz = f - cQ
	fA = cP + cQ
	oP = 0
	fB = i + cQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	fC = xk - xl
	*(*uint8)(unsafe.Add(a, uint32(fA))) = uint8(fC)
	oQ = fC & 255
	if base.I32_extend8_s(fC) < 0 {
		goto bj
	}
	oR = oQ
bk:
	cR = oP + oR
	if uint32(aP) < uint32(cR) {
		cT = cR
		goto L
	}
	cS = 1
	if fz != 0 {
		fy = fy + cS
		fz = fz - cS
		fA = fA + cS
		oP = cR
		fB = fB + cS
		goto bi
	}
	cT = cR
L:
	if uint32(aP) <= uint32(cT) {
		aQ = aP
		cU = cJ
		goto K
	}
	oS = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oS != 0 {
		goto bl
	}
bm:
	aQ = cT
	cU = cP
K:
	if p == 64 {
		goto bn
	}
	if p&64 == 0 {
		db = aQ
		dc = cU
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xP = 3
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(xP)
	fJ = 1
	bx = i + fJ
	c6 = c5 + fJ
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+392))
	c7 = xQ + fJ
	if e == 0 {
		goto bo
	}
	if e == 1 {
		goto bp
	}
	pf = 0
	pg = pf
	by = pf
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = by + c6
	pi = bx + by
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(pi))))
	pj = c7 + by
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(pj))))
	bz = 1
	fK = xR - int32(uint32(xS)>>(uint(bz)%32))
	*(*uint8)(unsafe.Add(a, uint32(ph))) = uint8(fK)
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(pi+bz))))
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(pj+bz))))
	fL = xT - int32(uint32(xU)>>(uint(bz)%32))
	*(*uint8)(unsafe.Add(a, uint32(ph+bz))) = uint8(fL)
	pk = fK & 255
	if base.I32_extend8_s(fK) < 0 {
		goto br
	}
	pl = pk
bs:
	pm = fL & 255
	if base.I32_extend8_s(fL) < 0 {
		goto bt
	}
	pn = pm
bu:
	fM = pg + pl + pn
	bA = by + 2
	if e&62 != bA {
		pg = fM
		by = bA
		goto bq
	}
	po = c7 + bA
	pp = bA + c6
	pq = bx + bA
	if e&1 == 0 {
		c8 = fM
		fS = po
		fT = pp
		fU = pq
		goto N
	}
	pr = fM
	fN = po
	fO = pq
	fP = pp
bv:
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	fQ = xV - int32(uint32(xW)>>1)
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(fQ)
	ps = fQ & 255
	if base.I32_extend8_s(fQ) < 0 {
		goto bw
	}
	pt = ps
bx:
	fR = 1
	c8 = pr + pt
	fS = fN + fR
	fT = fP + fR
	fU = fO + fR
N:
	if uint32(f) <= uint32(e) {
		da = c8
		goto O
	}
	fV = bx
	pu = c8
	fW = fS
	fX = fU
	fY = fT
	fZ = e + 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	f0 = xX - int32(uint32(xY+xZ)>>1)
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(f0)
	pv = f0 & 255
	if base.I32_extend8_s(f0) < 0 {
		goto bz
	}
	pw = pv
bA:
	c9 = pu + pw
	if uint32(aQ) < uint32(c9) {
		da = c9
		goto O
	}
	bB = 1
	if uint32(fZ) < uint32(f) {
		fV = fV + bB
		pu = c9
		fW = fW + bB
		fX = fX + bB
		fY = fY + bB
		fZ = fZ + bB
		goto by
	}
	da = c9
O:
	if uint32(aQ) <= uint32(da) {
		db = aQ
		dc = cU
		goto M
	}
	px = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if px != 0 {
		goto bB
	}
bC:
	db = da
	dc = c5
M:
	if p == 128 {
		goto bD
	}
	if p&128 == 0 {
		o = dc
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+400))
	ye = 4
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ye)
	f5 = 1
	bG = i + f5
	yf = *(*int32)(unsafe.Add(a, uint32(c)+392))
	bH = yf + f5
	dj = di + f5
	if e == 0 {
		goto bE
	}
	if e == 1 {
		goto bF
	}
	pA = 0
	bI = pA
	pB = pA
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = bI + dj
	pD = bI + bG
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(pD))))
	pE = bH + bI
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	f6 = yg - yh
	*(*uint8)(unsafe.Add(a, uint32(pC))) = uint8(f6)
	f7 = 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(pD+f7))))
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(pE+f7))))
	f8 = yi - yj
	*(*uint8)(unsafe.Add(a, uint32(pC+f7))) = uint8(f8)
	pF = f6 & 255
	if base.I32_extend8_s(f6) < 0 {
		goto bH
	}
	pG = pF
bI:
	pH = f8 & 255
	if base.I32_extend8_s(f8) < 0 {
		goto bJ
	}
	pI = pH
bK:
	f9 = pB + pG + pI
	bJ = bI + 2
	if e&62 != bJ {
		bI = bJ
		pB = f9
		goto bG
	}
	pJ = bJ + bG
	pK = bJ + dj
	pL = bH + bJ
	if e&1 == 0 {
		gf = pJ
		gg = pK
		dk = f9
		gh = pL
		goto P
	}
	ga = pL
	gb = pJ
	gc = pK
	pM = f9
bL:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	gd = yk - yl
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(gd)
	pN = gd & 255
	if base.I32_extend8_s(gd) < 0 {
		goto bM
	}
	pO = pN
bN:
	ge = 1
	gf = gb + ge
	gg = gc + ge
	dk = pM + pO
	gh = ga + ge
P:
	if uint32(f) <= uint32(e) {
		gu = dk
		goto Q
	}
	gi = bH
	gj = gh
	gk = bG
	gl = gf
	gm = gg
	gn = e + 1
	pP = dk
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	gq = pR - gp
	pS = 31
	pT = gq >> (uint(pS) % 32)
	pU = gq ^ pT - pT
	gr = pQ - gp
	pV = gq + gr
	pW = pV >> (uint(pS) % 32)
	pX = pV ^ pW - pW
	if uint32(pX) < uint32(pU) {
		goto bP
	}
	gs = pQ
bQ:
	pY = gr >> 31
	pZ = gr ^ pY - pY
	if uint32(pX) < uint32(pZ) {
		goto bR
	}
	p0 = pR
bS:
	if uint32(pU) < uint32(pZ) {
		goto bT
	}
	p1 = p0
bU:
	gt = ym - p1
	*(*uint8)(unsafe.Add(a, uint32(gm))) = uint8(gt)
	p2 = gt & 255
	if base.I32_extend8_s(gt) < 0 {
		goto bV
	}
	p3 = p2
bW:
	dl = pP + p3
	if uint32(db) < uint32(dl) {
		gu = dl
		goto Q
	}
	aS = 1
	if uint32(gn) < uint32(f) {
		gi = gi + aS
		gj = gj + aS
		gk = gk + aS
		gl = gl + aS
		gm = gm + aS
		gn = gn + aS
		pP = dl
		goto bO
	}
	gu = dl
Q:
	if uint32(db) <= uint32(gu) {
		o = dc
		goto d
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if p4 != 0 {
		goto bX
	}
bY:
	o = di
d:
	ys = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	m.StepsLeft = b - 1
	Fn14590(m, c, o, ys+1, 0)
	a = m.M
	b = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if qu != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn14599(m, c)
	a = m.M
	b = m.StepsLeft
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	yw = *(*int32)(unsafe.Add(a, uint32(c)+488))
	qv = 1
	qw = yw + qv
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = qw
	yx = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if uint32(yx-qv) < uint32(qw) {
		goto b1
	}
b2:
	qz = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if qz == 0 {
		goto j
	}
	yC = *(*int32)(unsafe.Add(a, uint32(c)+384))
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	m.StepsLeft = b - 1
	m.T0[qz].(func(*base.Module, int32, int32, int32))(m, c, yC, yD)
	a = m.M
	b = m.StepsLeft
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	goto j
ax:
	au = j + 4
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+11)))
	switch gZ - 1 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	case 3:
		goto b5
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[2]))))
	if uint32(h) <= uint32(aV) {
		O = aV
		goto m
	}
	aW = int32(uint32(gZ) >> 3)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[3]))))
	bT = g
	hE = aV
	bU = g + aW*aV
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = 0
	if base.B2i32(aW == hF)|base.B2i32(bT == bU) == hF {
		goto b7
	}
b8:
	hG = hE + hD
	if uint32(hG) < uint32(h) {
		bT = bT + aW
		hE = hG
		bU = aW*hD + bU
		goto b6
	}
	O = aV
m:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[3]))))
	rR = *(*int32)(unsafe.Add(a, uint32(au)))
	dz = base.I32_div_u_s(hH+rR+(O^-1), hH)
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+11)))
	if 8 <= uint32(dA) {
		goto b9
	}
	hI = int32(uint32(dA*dz+7) >> 3)
ca:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = hI
	goto ay
h:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(u)
	O = t
	goto m
cb:
	s = bR
	t = ax
	u = hA & 240
	goto h
b5:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[2]))))
	if uint32(h) <= uint32(ax) {
		O = ax
		goto m
	}
	hy = 2
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[3]))))
	bR = g
	dx = ax
	bS = ax << (uint(hy) % 32)
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dx)>>1)))))
	hz = 4
	hA = int32(uint32(rO)>>(uint((bS^-1)&hz)%32)) << (uint(hz) % 32)
	dy = dx + bQ
	if uint32(h) <= uint32(dy) {
		goto cb
	}
	hB = 1
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dy)>>(uint(hB)%32))))))
	rQ = int32(uint32(rP)>>(uint((bS+bQ<<(uint(hy)%32)^-1)&4)%32))&15 | hA
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(rQ)
	hC = dy + bQ
	if uint32(hC) < uint32(h) {
		bR = bR + hB
		dx = hC
		bS = bQ<<3 + bS
		goto cc
	}
	O = ax
	goto m
b4:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[2]))))
	if uint32(h) <= uint32(R) {
		O = R
		goto m
	}
	hn = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[3]))))
	ho = N << (uint(hn) % 32)
	hp = 3
	av = g
	aw = R << (uint(hn) % 32)
	aU = R
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>2)))))
	hq = 6
	hr = int32(uint32(rJ)>>(uint((aw^-1)&hq)%32)) << (uint(hq) % 32) & 192
	dw = aU + N
	if uint32(h) <= uint32(dw) {
		s = av
		t = R
		u = hr
		goto h
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dw)>>2)))))
	hs = int32(uint32(rK)>>(uint((aw+ho^-1)&6)%32))<<4&48 | hr
	ht = aU + ho
	if uint32(h) <= uint32(ht) {
		s = av
		t = R
		u = hs
		goto h
	}
	hu = 2
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ht)>>(uint(hu)%32))))))
	hv = int32(uint32(rL)>>(uint((aw+N<<2^-1)&6)%32))<<(uint(hu)%32)&12 | hs
	hw = aU + N*hp
	if uint32(h) <= uint32(hw) {
		s = av
		t = R
		u = hv
		goto h
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hw)>>2)))))
	rN = int32(uint32(rM)>>(uint((aw+N*6^-1)&6)%32))&3 | hv
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(rN)
	hx = N + dw + N + N
	if uint32(hx) < uint32(h) {
		av = av + 1
		aw = aw + N<<(uint(hp)%32)
		aU = hx
		goto cd
	}
	O = R
	goto m
b3:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[2]))))
	if uint32(h) <= uint32(r) {
		O = r
		goto m
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[3]))))
	G = g
	H = r
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(H)>>3)))))
	g0 = 7
	g1 = int32(uint32(rA)>>(uint((H^-1)&g0)%32)) << (uint(g0) % 32) & 128
	bP = H + n
	if uint32(h) <= uint32(bP) {
		s = G
		t = r
		u = g1
		goto h
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(bP)>>3)))))
	g2 = int32(uint32(rB)>>(uint((bP^-1)&7)%32))<<6&64 | g1
	g3 = bP + n
	if uint32(h) <= uint32(g3) {
		s = G
		t = r
		u = g2
		goto h
	}
	g4 = H + n<<1
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(g4)>>3)))))
	g5 = g2 | int32(uint32(rC)>>(uint((g4^-1)&7)%32))<<5&32
	g6 = g3 + n
	if uint32(h) <= uint32(g6) {
		s = G
		t = r
		u = g5
		goto h
	}
	g7 = H + n*3
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(g7)>>3)))))
	g8 = g5 | int32(uint32(rD)>>(uint((g7^-1)&7)%32))<<4&16
	g9 = g6 + n
	if uint32(h) <= uint32(g9) {
		s = G
		t = r
		u = g8
		goto h
	}
	ha = H + n<<2
	hb = 3
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ha)>>(uint(hb)%32))))))
	hc = g8 | int32(uint32(rE)>>(uint((ha^-1)&7)%32))<<(uint(hb)%32)&8
	hd = g9 + n
	if uint32(h) <= uint32(hd) {
		s = G
		t = r
		u = hc
		goto h
	}
	he = H + n*5
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(he)>>3)))))
	hf = hc | int32(uint32(rF)>>(uint((he^-1)&7)%32))<<2&4
	hg = hd + n
	if uint32(h) <= uint32(hg) {
		s = G
		t = r
		u = hf
		goto h
	}
	hh = H + n*6
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hh)>>3)))))
	hi = hf | int32(uint32(rG)>>(uint((hh^-1)&7)%32))<<1&2
	hj = hg + n
	if uint32(h) <= uint32(hj) {
		s = G
		t = r
		u = hi
		goto h
	}
	hk = H + n*7
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hk)>>3)))))
	hl = 1
	rI = int32(uint32(rH)>>(uint((hk^-1)&7)%32))&hl | hi
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(rI)
	hm = hj + n
	if uint32(hm) < uint32(h) {
		G = G + hl
		H = hm
		goto ce
	}
	O = r
	goto m
b7:
	base.MemoryCopy(m, bT, bU, aW)
	goto b8
b9:
	hI = int32(uint32(dA)>>3) * dz
	goto ca
aF:
	d = j + 4
	bV = 0
	rV = m.G0
	k = rV - 32
	m.G0 = k
	if c == bV {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if dB&1048576 == 0 {
		bW = dB
		goto R
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if hJ == 0 {
		bW = dB
		goto R
	}
	rW = *(*int32)(unsafe.Add(a, uint32(c)+396))
	m.StepsLeft = b - 1
	m.T0[hJ].(func(*base.Module, int32, int32, int32))(m, c, d, rW+1)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	rY = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bW = rY
R:
	if bW&32768 != 0 {
		goto cf
	}
	dL = bW
cg:
	if dL&65536 != 0 {
		goto ch
	}
	a2 = dL
ci:
	if a2&4 == 0 {
		a4 = a2
		goto w
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if sp != 8 {
		a4 = a2
		goto w
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if sq != 1 {
		a4 = a2
		goto w
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ie = 1
	az = sr + ie
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	switch dN - ie {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
	case 3:
		goto cl
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(dN)
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	iE = sJ * dN
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(iE)
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	dR = iE & 255
	if 8 <= uint32(dR) {
		goto cm
	}
	iG = int32(uint32(dR*iF+7) >> 3)
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iG
	sK = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a4 = sK
w:
	if a4&16 != 0 {
		goto co
	}
	b6 = a4
cp:
	if b6&8 == 0 {
		d9 = b6
		goto S
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dS == 3 {
		d9 = b6
		goto S
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dS&2 != 0 {
		goto cq
	}
	i2 = 4
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	i3 = s1
	i4 = k | i2
	dT = 1
	i5 = k + 16 | i2
cr:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aC = i3 & 255
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y - aC
	if dS&4 != 0 {
		goto cs
	}
	b7 = dT
ct:
	dU = s2 + 1
	if uint32(y) <= 7 {
		goto cu
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = s3 * b7
	if y == 8 {
		goto cv
	}
	if b9 == 0 {
		goto o
	}
	jB = 0
	jC = jB
	a6 = dU
	d3 = jB
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 0
	jD = d3 << 2
	d5 = *(*int32)(unsafe.Add(a, uint32(jD+(k+16))))
	d6 = *(*int32)(unsafe.Add(a, uint32(jD+k)))
	if d4-d6 < d5 {
		goto cx
	}
	d8 = d4
cy:
	jI = 8
	s8 = d8<<(uint(jI)%32) | int32(uint32(d8&65280)>>(uint(jI)%32))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(s8)
	jJ = d3 + 1
	if jJ != b7 {
		goto cz
	}
	jK = 0
cA:
	jL = jC + 1
	if jL != b9 {
		jC = jL
		a6 = a6 + 2
		d3 = jK
		goto cw
	}
o:
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	d9 = s9
S:
	if d9&131072 == 0 {
		goto g
	}
	ta = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aj = ta + 1
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch tb - 4 {
	case 0:
		goto cB
	default:
	case 2:
		goto cC
	}
g:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+226)))
	if tF&8 == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	cb = a9 + 1
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch tG - 4 {
	case 0:
		goto cD
	default:
	case 2:
		goto cE
	}
e:
	lf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if lf&1 != 0 {
		goto cF
	}
	lX = lf
cG:
	if lX&32 == 0 {
		goto f
	}
	vg = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aG = vg + 1
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch vh {
	case 0:
		goto cH
	default:
	case 4:
		goto cI
	}
f:
	m.G0 = k + 32
	goto aG
cf:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+396))
	hK = 1
	S = aX + hK
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	T = int32(uint32(rZ^-1)>>7) & hK
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = S + dC
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	switch r0 - 2 {
	case 0:
		goto cJ
	default:
	case 2:
		goto cK
	}
x:
	sk = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dL = sk
	goto cg
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b0 - S
	goto x
cK:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch r7 - 8 {
	case 0:
		goto cL
	default:
		goto x
	case 8:
		goto cM
	}
cJ:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch hL - 8 {
	case 0:
		goto cN
	default:
		goto x
	case 8:
		goto cO
	}
s:
	r4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(r4)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(hL)
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r5 != 4 {
		b0 = aY
		goto r
	}
	r6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(r6)
	b0 = aY
	goto r
cO:
	hP = aX + 3
	if T != 0 {
		goto cP
	}
	dH = hP
cQ:
	if T != 0 {
		goto cR
	}
	dI = aX + 5
cS:
	if uint32(ay) <= uint32(dI) {
		aY = dH
		goto s
	}
	bX = dI
	bY = dH
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(r2)
	hQ = 1
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX+hQ))))
	*(*uint8)(unsafe.Add(a, uint32(bY+hQ))) = uint8(r3)
	hR = bY + 2
	hS = bX + 4
	if uint32(hS) < uint32(ay) {
		bX = hS
		bY = hR
		goto cT
	}
	aY = hR
	goto s
cN:
	hM = aX + 2
	if T != 0 {
		goto cU
	}
	dD = hM
cV:
	if T != 0 {
		goto cW
	}
	dE = aX + 3
cX:
	if uint32(ay) <= uint32(dE) {
		aY = dD
		goto s
	}
	dF = dE
	dG = dD
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(r1)
	hN = dG + 1
	hO = dF + 2
	if uint32(hO) < uint32(ay) {
		dF = hO
		dG = hN
		goto cY
	}
	aY = hN
	goto s
cU:
	dD = S
	goto cV
cW:
	dE = hM
	goto cX
cP:
	dH = S
	goto cQ
cR:
	dI = hP
	goto cS
t:
	sh = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(sh)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bZ)
	si = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if si != 6 {
		b0 = a1
		goto r
	}
	sj = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(sj)
	b0 = a1
	goto r
cM:
	if T != 0 {
		goto cZ
	}
	h0 = 6
c0:
	h1 = S + h0
	h2 = 48
	if T != 0 {
		goto c1
	}
	dK = 8
c2:
	if uint32(dC) <= uint32(dK) {
		a1 = h1
		bZ = h2
		goto t
	}
	U = S + dK
	V = h1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(sb)
	h3 = 1
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(U+h3))))
	*(*uint8)(unsafe.Add(a, uint32(V+h3))) = uint8(sc)
	h4 = 2
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(U+h4))))
	*(*uint8)(unsafe.Add(a, uint32(V+h4))) = uint8(sd)
	h5 = 3
	se = int32(*(*uint8)(unsafe.Add(a, uint32(U+h5))))
	*(*uint8)(unsafe.Add(a, uint32(V+h5))) = uint8(se)
	h6 = 4
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(U+h6))))
	*(*uint8)(unsafe.Add(a, uint32(V+h6))) = uint8(sf)
	h7 = 5
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(U+h7))))
	*(*uint8)(unsafe.Add(a, uint32(V+h7))) = uint8(sg)
	h8 = V + 6
	h9 = U + 8
	if uint32(h9) < uint32(ay) {
		U = h9
		V = h8
		goto c3
	}
	a1 = h8
	bZ = h2
	goto t
cL:
	if T != 0 {
		goto c4
	}
	hT = 3
c5:
	hU = S + hT
	hV = 24
	if T != 0 {
		goto c6
	}
	dJ = 4
c7:
	if uint32(dC) <= uint32(dJ) {
		a1 = hU
		bZ = hV
		goto t
	}
	aZ = S + dJ
	a0 = hU
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(r8)
	hW = 1
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+hW))))
	*(*uint8)(unsafe.Add(a, uint32(a0+hW))) = uint8(r9)
	hX = 2
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+hX))))
	*(*uint8)(unsafe.Add(a, uint32(a0+hX))) = uint8(sa)
	hY = a0 + 3
	hZ = aZ + 4
	if uint32(hZ) < uint32(ay) {
		aZ = hZ
		a0 = hY
		goto c8
	}
	a1 = hY
	bZ = hV
	goto t
c4:
	hT = 0
	goto c5
c6:
	dJ = 1
	goto c7
cZ:
	h0 = 0
	goto c0
c1:
	dK = 2
	goto c2
ch:
	sl = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ia = sl + 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 7 < uint32(ib) {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch ib - 1 {
	case 0:
		dM = 11342048
		goto z
	case 1:
		goto c9
	default:
	case 3:
		goto da
	}
y:
	so = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a2 = so
	goto ci
z:
	if ic == 0 {
		goto y
	}
	b1 = ia
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(dM+sm))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(sn)
	id = b1 + 1
	if uint32(id) < uint32(ia+ic) {
		b1 = id
		goto db
	}
	goto y
da:
	dM = 11342560
	goto z
c9:
	dM = 11342304
	goto z
i:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	goto n
cl:
	iz = *(*int32)(unsafe.Add(a, uint32(d)))
	if iz == 0 {
		goto n
	}
	b3 = az
	dQ = iz
	b4 = az
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	iA = sG << 4
	if dQ == 1 {
		goto dd
	}
	iB = 1
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(b4+iB))))
	sI = sH&15 | iA
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(sI)
	iC = 2
	iD = dQ - iC
	if iD != 0 {
		b3 = b3 + iB
		dQ = iD
		b4 = b4 + iC
		goto dc
	}
	goto n
ck:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 == 0 {
		goto n
	}
	aA = az
	aB = bV
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = az + aB
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	it = sB << 6
	if aB == a3-1 {
		v = it
		w = aA
		goto i
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(b2+1))))
	iu = it | sC<<4&48
	if a3-2 == aB {
		v = iu
		w = aA
		goto i
	}
	iv = 2
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(b2+iv))))
	iw = iu | sD<<(uint(iv)%32)&12
	if aB == a3-3 {
		v = iw
		w = aA
		goto i
	}
	ix = 3
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(b2+ix))))
	sF = sE&ix | iw
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(sF)
	iy = aB + 4
	if a3 != iy {
		aA = aA + 1
		aB = iy
		goto de
	}
	goto n
cj:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == 0 {
		goto n
	}
	I = bV
	dO = bV
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = az + I
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ss != 0 {
		goto dg
	}
	dP = 0
dh:
	X = az + dO
	if I == P-1 {
		v = dP
		w = X
		goto i
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	if st != 0 {
		goto di
	}
	ig = 0
dj:
	ih = ig | dP
	if I == P-2 {
		v = ih
		w = X
		goto i
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(W+2))))
	if su != 0 {
		goto dk
	}
	ii = 0
dl:
	ij = ii | ih
	if I == P-3 {
		v = ij
		w = X
		goto i
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(W+3))))
	if sv != 0 {
		goto dm
	}
	ik = 0
dn:
	il = ik | ij
	if I == P-4 {
		v = il
		w = X
		goto i
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(W+4))))
	if sw != 0 {
		goto do
	}
	im = 0
dp:
	in = im | il
	if I == P-5 {
		v = in
		w = X
		goto i
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(W+5))))
	if sx != 0 {
		goto dq
	}
	io = 0
dr:
	ip = io | in
	if P-6 == I {
		v = ip
		w = X
		goto i
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(W+6))))
	if sy != 0 {
		goto ds
	}
	iq = 0
dt:
	ir = iq | ip
	if I == P-7 {
		v = ir
		w = X
		goto i
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(W+7))))
	sA = ir | base.B2i32(sz != 0)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(sA)
	is = I + 8
	if P != is {
		I = is
		dO = dO + 1
		goto df
	}
	goto n
dg:
	dP = 128
	goto dh
di:
	ig = 64
	goto dj
dk:
	ii = 32
	goto dl
dm:
	ik = 16
	goto dn
do:
	im = 8
	goto dp
dq:
	io = 4
	goto dr
ds:
	iq = 2
	goto dt
dd:
	v = iA
	w = b3
	goto i
cm:
	iG = int32(uint32(dR)>>3) * iF
	goto cn
co:
	sL = *(*int32)(unsafe.Add(a, uint32(c)+396))
	iH = sL + 1
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if sM != 16 {
		goto A
	}
	sN = *(*int32)(unsafe.Add(a, uint32(d)))
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	b5 = sN * sO
	if b5 == 0 {
		goto A
	}
	iI = b5 & 3
	if 4 <= uint32(b5) {
		goto du
	}
	iU = iH
dv:
	iV = iI
	a5 = iU
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = 1
	iX = a5 + iW
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(sY)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(sX)
	iY = iV - iW
	if iY != 0 {
		iV = iY
		a5 = a5 + 2
		goto dw
	}
A:
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	b6 = sZ
	goto cp
du:
	x = iH
	iJ = b5 & -4
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = x + 1
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(sQ)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(sP)
	iL = x + 2
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	iM = x + 3
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(iM))))
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(sS)
	*(*uint8)(unsafe.Add(a, uint32(iM))) = uint8(sR)
	iN = 4
	iO = x + iN
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	iP = x + 5
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	*(*uint8)(unsafe.Add(a, uint32(iO))) = uint8(sU)
	*(*uint8)(unsafe.Add(a, uint32(iP))) = uint8(sT)
	iQ = x + 6
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = x + 7
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(sW)
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(sV)
	iS = x + 8
	iT = iJ - iN
	if iT != 0 {
		x = iS
		iJ = iT
		goto dx
	}
	if iI == 0 {
		goto A
	}
	iU = iS
	goto dv
cq:
	iZ = 12
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+574)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i0
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+575)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y - i0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y - i1
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+573)))
	i3 = s0
	i4 = k | iZ
	dT = 3
	i5 = k + 16 | iZ
	goto cr
cs:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6
	*(*int32)(unsafe.Add(a, uint32(i5))) = y - i6
	b7 = dT + 1
	goto ct
cu:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i7 == 0 {
		goto o
	}
	i8 = 255
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if i9 == 3 {
		goto dy
	}
	ja = i8
dz:
	if y != 4 {
		goto dA
	}
	dV = ja
dB:
	if i9 == 1 {
		goto dC
	}
	jb = dV
dD:
	if y == 2 {
		goto dE
	}
	jc = dV
dF:
	jd = 0
	b8 = dU
	je = jd
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = 0
	if y != 0 {
		goto dH
	}
	jm = jf
dI:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(jm)
	jn = 1
	jo = je + jn
	if jo != i7 {
		b8 = b8 + jn
		je = jo
		goto dG
	}
	goto o
dy:
	ja = 17
	goto dz
dA:
	dV = i8
	goto dB
dC:
	jb = 85
	goto dD
dE:
	jc = jb
	goto dF
dH:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dW = y
	dX = aC - y
	jh = jf
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = dW + (jd - aC)
	if 0 < ji {
		goto dK
	}
	jj = int32(uint32(jg)>>(uint(dX)%32)) & jc
dL:
	jk = jh | jj
	jl = dW - aC
	if 0 < jl {
		dW = jl
		dX = dX + aC
		jh = jk
		goto dJ
	}
	jm = jk
	goto dI
dK:
	jj = jg << (uint(ji) % 32)
	goto dL
cv:
	if b9 == 0 {
		goto o
	}
	jp = 0
	jq = jp
	ca = dU
	dY = jp
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 0
	jr = dY << 2
	d0 = *(*int32)(unsafe.Add(a, uint32(jr+(k+16))))
	d1 = *(*int32)(unsafe.Add(a, uint32(jr+k)))
	if dZ-d1 < d0 {
		goto dN
	}
	jw = dZ
dO:
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(jw)
	jx = dY + 1
	if jx != b7 {
		goto dP
	}
	jy = 0
dQ:
	jz = 1
	jA = jq + jz
	if jA != b9 {
		jq = jA
		ca = ca + jz
		dY = jy
		goto dM
	}
	goto o
dN:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	aD = d0
	d2 = 0 - d0
	jt = dZ
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = base.B2i32(0 < aD)
	if 0 < aD {
		goto dS
	}
	ju = int32(uint32(js) >> (uint(d2) % 32))
dT:
	jv = ju | jt
	if 0 < aD {
		aD = aD - d1
		d2 = d2 + d1
		jt = jv
		goto dR
	}
	jw = jv
	goto dO
dS:
	ju = js << (uint(aD) % 32)
	goto dT
dP:
	jy = jx
	goto dQ
cx:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	jE = s5 | s6<<8
	aE = d5
	d7 = 0 - d5
	jF = d4
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = base.B2i32(0 < aE)
	if 0 < aE {
		goto dV
	}
	jG = int32(uint32(jE) >> (uint(d7) % 32))
dW:
	jH = jG | jF
	if 0 < aE {
		aE = aE - d6
		d7 = d7 + d6
		jF = jH
		goto dU
	}
	d8 = jH
	goto cy
dV:
	jG = jE << (uint(aE) % 32)
	goto dW
cz:
	jK = jJ
	goto cA
cB:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tr == 8 {
		goto dX
	}
	if Y == 0 {
		goto g
	}
	if Y != 1 {
		goto dY
	}
	ea = aj
dZ:
	tE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = base.I32_rotl(tE, int32(16))
	goto g
cC:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tc == 8 {
		goto d0
	}
	if aF == 0 {
		goto g
	}
	J = aj
	jT = aF
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(tn)
	jU = J + 3
	to = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint8)(unsafe.Add(a, uint32(jU))) = uint8(tp)
	jV = 1
	*(*uint16)(unsafe.Add(a, uint32(J+jV))) = uint16(to)
	jW = J + 6
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(jW))))
	*(*uint16)(unsafe.Add(a, uint32(J+4))) = uint16(tq)
	*(*uint16)(unsafe.Add(a, uint32(jW))) = uint16(tm)
	jX = jT - jV
	if jX != 0 {
		J = J + 8
		jT = jX
		goto d1
	}
	goto g
d0:
	if aF == 0 {
		goto g
	}
	if aF != 1 {
		goto d2
	}
	ak = aj
d3:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(tk)
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	*(*uint16)(unsafe.Add(a, uint32(ak)+1)) = uint16(tl)
	*(*uint8)(unsafe.Add(a, uint32(ak)+3)) = uint8(tj)
	goto g
d2:
	z = aj
	jM = aF & -2
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	jN = z + 1
	te = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(te)
	jO = 2
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(z+jO))))
	*(*uint16)(unsafe.Add(a, uint32(jN))) = uint16(tf)
	*(*uint8)(unsafe.Add(a, uint32(z+3))) = uint8(td)
	jP = z + 4
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = z + 5
	th = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(th)
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(z+6))))
	*(*uint16)(unsafe.Add(a, uint32(jQ))) = uint16(ti)
	*(*uint8)(unsafe.Add(a, uint32(z+7))) = uint8(tg)
	jR = z + 8
	jS = jM - jO
	if jS != 0 {
		z = jR
		jM = jS
		goto d4
	}
	if aF&1 == 0 {
		goto g
	}
	ak = jR
	goto d3
dX:
	if Y == 0 {
		goto g
	}
	jY = Y & 3
	if 4 <= uint32(Y) {
		goto d5
	}
	ka = aj
d6:
	a7 = ka
	kb = jY
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = 1
	kd = a7 + kc
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(tB)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(tA)
	ke = kb - kc
	if ke != 0 {
		a7 = a7 + 2
		kb = ke
		goto d7
	}
	goto g
d5:
	A = aj
	jZ = Y & -4
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = A + 1
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(j0))))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(tt)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ts)
	j1 = A + 2
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	j2 = A + 3
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	*(*uint8)(unsafe.Add(a, uint32(j1))) = uint8(tv)
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(tu)
	j3 = 4
	j4 = A + j3
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = A + 5
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(tx)
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(tw)
	j6 = A + 6
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	j7 = A + 7
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(j7))))
	*(*uint8)(unsafe.Add(a, uint32(j6))) = uint8(tz)
	*(*uint8)(unsafe.Add(a, uint32(j7))) = uint8(ty)
	j8 = A + 8
	j9 = jZ - j3
	if j9 != 0 {
		A = j8
		jZ = j9
		goto d8
	}
	if jY == 0 {
		goto g
	}
	ka = j8
	goto d6
dY:
	a8 = aj
	kf = Y & -2
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(a8)))
	kg = 16
	*(*int32)(unsafe.Add(a, uint32(a8))) = base.I32_rotl(tC, kg)
	kh = a8 + 4
	tD = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = base.I32_rotl(tD, kg)
	ki = a8 + 8
	kj = kf - 2
	if kj != 0 {
		a8 = ki
		kf = kj
		goto d9
	}
	if Y&1 == 0 {
		goto g
	}
	ea = ki
	goto dZ
cD:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uc == 8 {
		goto ea
	}
	if ab == 0 {
		goto e
	}
	kX = ab & 3
	if 4 <= uint32(ab) {
		goto eb
	}
	k9 = cb
ec:
	bb = k9 + 3
	la = kX
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	lb = -1
	uE = uD ^ lb
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(uE)
	lc = 1
	ld = bb - lc
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(ld))))
	uG = uF ^ lb
	*(*uint8)(unsafe.Add(a, uint32(ld))) = uint8(uG)
	le = la - lc
	if le != 0 {
		bb = bb + 4
		la = le
		goto ed
	}
	goto e
cE:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tH == 8 {
		goto ee
	}
	if Z == 0 {
		goto e
	}
	ku = Z & 3
	if 4 <= uint32(Z) {
		goto ef
	}
	kF = cb
eg:
	ba = kF + 7
	kG = ku
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	kH = -1
	t9 = t8 ^ kH
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(t9)
	kI = 1
	kJ = ba - kI
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	ub = ua ^ kH
	*(*uint8)(unsafe.Add(a, uint32(kJ))) = uint8(ub)
	kK = kG - kI
	if kK != 0 {
		ba = ba + 8
		kG = kK
		goto eh
	}
	goto e
ee:
	if Z == 0 {
		goto e
	}
	kk = Z & 3
	if 4 <= uint32(Z) {
		goto ei
	}
	kr = cb
ej:
	cd = kr + 3
	ks = kk
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	tR = tQ ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(tR)
	kt = ks - 1
	if kt != 0 {
		cd = cd + 4
		ks = kt
		goto ek
	}
	goto e
ei:
	al = a9 + 8
	kl = Z & -4
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cc = -1
	tJ = tI ^ cc
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(tJ)
	eb = 4
	km = al - eb
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	tL = tK ^ cc
	*(*uint8)(unsafe.Add(a, uint32(km))) = uint8(tL)
	kn = al + eb
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	tN = tM ^ cc
	*(*uint8)(unsafe.Add(a, uint32(kn))) = uint8(tN)
	ko = al + 8
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	tP = tO ^ cc
	*(*uint8)(unsafe.Add(a, uint32(ko))) = uint8(tP)
	kp = al + 16
	kq = kl - eb
	if kq != 0 {
		al = kp
		kl = kq
		goto el
	}
	if kk == 0 {
		goto e
	}
	kr = kp - 7
	goto ej
ef:
	B = a9 + 32
	kv = Z & -4
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aa = -1
	tT = tS ^ aa
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(tT)
	kw = B - 25
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	tV = tU ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kw))) = uint8(tV)
	kx = B - 24
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	tX = tW ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kx))) = uint8(tX)
	ky = B - 17
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	tZ = tY ^ aa
	*(*uint8)(unsafe.Add(a, uint32(ky))) = uint8(tZ)
	kz = B - 16
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	t1 = t0 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kz))) = uint8(t1)
	kA = B - 9
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(kA))))
	t3 = t2 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kA))) = uint8(t3)
	kB = B - 8
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	t5 = t4 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kB))) = uint8(t5)
	kC = B - 1
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	t7 = t6 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kC))) = uint8(t7)
	kD = B + 32
	kE = kv - 4
	if kE != 0 {
		B = kD
		kv = kE
		goto em
	}
	if ku == 0 {
		goto e
	}
	kF = kD - 31
	goto eg
ea:
	if ab == 0 {
		goto e
	}
	kL = ab & 3
	if 4 <= uint32(ab) {
		goto en
	}
	kU = cb
eo:
	cf = kU + 1
	kV = kL
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	um = ul ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(um)
	kW = kV - 1
	if kW != 0 {
		cf = cf + 2
		kV = kW
		goto ep
	}
	goto e
en:
	am = a9 + 4
	kM = ab & -4
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ce = -1
	ue = ud ^ ce
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ue)
	kN = 2
	kO = am - kN
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	ug = uf ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kO))) = uint8(ug)
	kP = am + kN
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	ui = uh ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kP))) = uint8(ui)
	kQ = 4
	kR = am + kQ
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	uk = uj ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(uk)
	kS = am + 8
	kT = kM - kQ
	if kT != 0 {
		am = kS
		kM = kT
		goto eq
	}
	if kL == 0 {
		goto e
	}
	kU = kS - 3
	goto eo
eb:
	C = a9 + 16
	kY = ab & -4
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = -1
	uo = un ^ ac
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(uo)
	kZ = C - 13
	up = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	uq = up ^ ac
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(uq)
	k0 = C - 12
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	us = ur ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(us)
	k1 = C - 9
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	uu = ut ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k1))) = uint8(uu)
	k2 = C - 8
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	uw = uv ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k2))) = uint8(uw)
	k3 = C - 5
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	uy = ux ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(uy)
	k4 = 4
	k5 = C - k4
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	uA = uz ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k5))) = uint8(uA)
	k6 = C - 1
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	uC = uB ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k6))) = uint8(uC)
	k7 = C + 16
	k8 = kY - k4
	if k8 != 0 {
		C = k7
		kY = k8
		goto er
	}
	if kX == 0 {
		goto e
	}
	k9 = k7 - 15
	goto ec
cF:
	uH = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ad = uH + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ec&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch uI - 8 {
	case 0:
		goto es
	default:
	case 8:
		goto et
	}
c:
	vf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	lX = vf
	goto cG
et:
	switch ec - 2 {
	case 0:
		goto eu
	default:
		goto c
	case 4:
		goto ev
	}
es:
	switch ec - 2 {
	case 0:
	default:
		goto c
	case 4:
		goto ew
	}
	if l == 0 {
		goto c
	}
	lw = l & 3
	if 4 <= uint32(l) {
		goto ex
	}
	lH = ad
ey:
	lI = lw
	bd = lH
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = bd + 2
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(lJ))) = uint8(u2)
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(u1)
	lK = lI - 1
	if lK != 0 {
		lI = lK
		bd = bd + 3
		goto ez
	}
	goto c
ew:
	if l == 0 {
		goto c
	}
	lg = l & 3
	if 4 <= uint32(l) {
		goto eA
	}
	ls = ad
eB:
	lt = lg
	bc = ls
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = bc + 2
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(lu))) = uint8(uS)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(uR)
	lv = lt - 1
	if lv != 0 {
		lt = lv
		bc = bc + 4
		goto eC
	}
	goto c
eA:
	D = ad
	lh = l & -4
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = D + 2
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(uK)
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(uJ)
	lj = 4
	lk = D + lj
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	ll = D + 6
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	*(*uint8)(unsafe.Add(a, uint32(lk))) = uint8(uM)
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(uL)
	lm = D + 8
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	ln = D + 10
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	*(*uint8)(unsafe.Add(a, uint32(lm))) = uint8(uO)
	*(*uint8)(unsafe.Add(a, uint32(ln))) = uint8(uN)
	lo = D + 12
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	lp = D + 14
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(lp))))
	*(*uint8)(unsafe.Add(a, uint32(lo))) = uint8(uQ)
	*(*uint8)(unsafe.Add(a, uint32(lp))) = uint8(uP)
	lq = D + 16
	lr = lh - lj
	if lr != 0 {
		D = lq
		lh = lr
		goto eD
	}
	if lg == 0 {
		goto c
	}
	ls = lq
	goto eB
ex:
	E = ad
	lx = l & -4
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = E + 2
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(uU)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(uT)
	lz = E + 3
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	lA = E + 5
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(uW)
	*(*uint8)(unsafe.Add(a, uint32(lA))) = uint8(uV)
	lB = E + 6
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	lC = E + 8
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(uY)
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(uX)
	lD = E + 9
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(lD))))
	lE = E + 11
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	*(*uint8)(unsafe.Add(a, uint32(lD))) = uint8(u0)
	*(*uint8)(unsafe.Add(a, uint32(lE))) = uint8(uZ)
	lF = E + 12
	lG = lx - 4
	if lG != 0 {
		E = lF
		lx = lG
		goto eE
	}
	if lw == 0 {
		goto c
	}
	lH = lF
	goto ey
eu:
	if l == 0 {
		goto c
	}
	if l != 1 {
		goto eF
	}
	bf = ad
eG:
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(ve)
	*(*uint16)(unsafe.Add(a, uint32(bf)+4)) = uint16(vd)
	goto c
ev:
	if l == 0 {
		goto c
	}
	if l != 1 {
		goto eH
	}
	be = ad
eI:
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(be)+4)))
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(u8)
	*(*uint16)(unsafe.Add(a, uint32(be)+4)) = uint16(u7)
	goto c
eH:
	lL = l & -2
	an = ad
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	lM = an + 4
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(u4)
	*(*uint16)(unsafe.Add(a, uint32(lM))) = uint16(u3)
	lN = an + 8
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(lN))))
	lO = an + 12
	u6 = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	*(*uint16)(unsafe.Add(a, uint32(lN))) = uint16(u6)
	*(*uint16)(unsafe.Add(a, uint32(lO))) = uint16(u5)
	lP = an + 16
	lQ = lL - 2
	if lQ != 0 {
		lL = lQ
		an = lP
		goto eJ
	}
	if l&1 == 0 {
		goto c
	}
	be = lP
	goto eI
eF:
	lR = l & -2
	ao = ad
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	lS = ao + 4
	va = int32(*(*uint16)(unsafe.Add(a, uint32(lS))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(va)
	*(*uint16)(unsafe.Add(a, uint32(lS))) = uint16(u9)
	lT = ao + 6
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(lT))))
	lU = ao + 10
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(lU))))
	*(*uint16)(unsafe.Add(a, uint32(lT))) = uint16(vc)
	*(*uint16)(unsafe.Add(a, uint32(lU))) = uint16(vb)
	lV = ao + 12
	lW = lR - 2
	if lW != 0 {
		lR = lW
		ao = lV
		goto eK
	}
	if l&1 == 0 {
		goto c
	}
	bf = lV
	goto eG
cI:
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch vs - 8 {
	case 0:
		goto eL
	default:
		goto f
	case 8:
		goto eM
	}
cH:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cg == 0 {
		goto f
	}
	lY = cg & 3
	if 4 <= uint32(cg) {
		goto eN
	}
	l8 = aG
eO:
	l9 = lY
	ci = l8
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	vr = vq ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(vr)
	ma = 1
	mb = l9 - ma
	if mb != 0 {
		l9 = mb
		ci = ci + ma
		goto eP
	}
	goto f
eN:
	ap = aG
	lZ = cg & -4
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	ch = -1
	vj = vi ^ ch
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(vj)
	l2 = ap + 1
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	vl = vk ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(vl)
	l3 = ap + 2
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	vn = vm ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(vn)
	l4 = ap + 3
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	vp = vo ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(vp)
	l5 = 4
	l6 = ap + l5
	l7 = lZ - l5
	if l7 != 0 {
		ap = l6
		lZ = l7
		goto eQ
	}
	if lY == 0 {
		goto f
	}
	l8 = l6
	goto eO
eM:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ef == 0 {
		goto f
	}
	mo = 1
	mp = int32(uint32(ef-mo)>>2) + mo
	mq = mp & 3
	if 13 <= uint32(ef) {
		goto eR
	}
	mC = aG
eS:
	mD = mq
	bg = mC
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	mE = -1
	vU = vT ^ mE
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(vU)
	mF = 1
	mG = bg + mF
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	vW = vV ^ mE
	*(*uint8)(unsafe.Add(a, uint32(mG))) = uint8(vW)
	mH = mD - mF
	if mH != 0 {
		mD = mH
		bg = bg + 4
		goto eT
	}
	goto f
eL:
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ed == 0 {
		goto f
	}
	ee = 1
	mc = int32(uint32(ed-ee)>>(uint(ee)%32)) + ee
	md = mc & 3
	if 7 <= uint32(ed) {
		goto eU
	}
	ml = aG
eV:
	mm = md
	ck = ml
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	vC = vB ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(vC)
	mn = mm - 1
	if mn != 0 {
		mm = mn
		ck = ck + 2
		goto eW
	}
	goto f
eU:
	aq = aG
	me = mc & -4
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cj = -1
	vu = vt ^ cj
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(vu)
	mf = aq + 2
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	vw = vv ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mf))) = uint8(vw)
	mg = 4
	mh = aq + mg
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	vy = vx ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(vy)
	mi = aq + 6
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	vA = vz ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mi))) = uint8(vA)
	mj = aq + 8
	mk = me - mg
	if mk != 0 {
		aq = mj
		me = mk
		goto eX
	}
	if md == 0 {
		goto f
	}
	ml = mj
	goto eV
eR:
	F = aG
	mr = mp & 2147483644
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ae = -1
	vE = vD ^ ae
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(vE)
	ms = F + 1
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	vG = vF ^ ae
	*(*uint8)(unsafe.Add(a, uint32(ms))) = uint8(vG)
	mt = 4
	mu = F + mt
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(mu))))
	vI = vH ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mu))) = uint8(vI)
	mv = F + 5
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(mv))))
	vK = vJ ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mv))) = uint8(vK)
	mw = F + 8
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	vM = vL ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mw))) = uint8(vM)
	mx = F + 9
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	vO = vN ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mx))) = uint8(vO)
	my = F + 12
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(my))))
	vQ = vP ^ ae
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(vQ)
	mz = F + 13
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	vS = vR ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(vS)
	mA = F + 16
	mB = mr - mt
	if mB != 0 {
		F = mA
		mr = mB
		goto eY
	}
	if mq == 0 {
		goto f
	}
	mC = mA
	goto eS
aJ:
	switch cl - 2 {
	case 0:
		mV = 6
		goto T
	default:
		goto l
	case 4:
		goto eZ
	}
aI:
	switch cl - 2 {
	case 0:
		eg = 3
	default:
		goto l
	case 4:
		goto e0
	}
e1:
	if aH == 0 {
		goto l
	}
	mK = 1
	mL = mJ + mK
	if aH != mK {
		goto e2
	}
	aJ = mL
e3:
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	wb = wa - mU
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(wb)
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	wd = wc - mU
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(wd)
	goto l
e0:
	eg = 4
	goto e1
e2:
	mM = aH & -2
	aI = mL
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 2
	mN = aI + eh
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	mO = 1
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(aI+mO))))
	v3 = v2 - mP
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(v3)
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	v5 = v4 - mP
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(v5)
	bh = eg + aI
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+mO))))
	v7 = v6 - mQ
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(v7)
	mR = bh + eh
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	v9 = v8 - mQ
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(v9)
	mS = eg + bh
	mT = mM - eh
	if mT != 0 {
		mM = mT
		aI = mS
		goto e4
	}
	if aH&1 == 0 {
		goto l
	}
	aJ = mS
	goto e3
T:
	if aH == 0 {
		goto l
	}
	mW = aH
	af = mJ + 3
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = af + 3
	we = int32(*(*uint8)(unsafe.Add(a, uint32(mX))))
	mY = 2
	mZ = af + mY
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	bi = 8
	ei = 1
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(af+ei))))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	m0 = wg | wh<<(uint(bi)%32)
	m1 = we | wf<<(uint(bi)%32) - m0
	*(*uint8)(unsafe.Add(a, uint32(mX))) = uint8(m1)
	m2 = af - ei
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(m2))))
	m3 = af - mY
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	m4 = wi | wj<<(uint(bi)%32) - m0
	*(*uint8)(unsafe.Add(a, uint32(m2))) = uint8(m4)
	wk = int32(uint32(m1) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mZ))) = uint8(wk)
	wl = int32(uint32(m4) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(wl)
	m5 = mW - ei
	if m5 != 0 {
		mW = m5
		af = mV + af
		goto e5
	}
	goto l
eZ:
	mV = 8
	goto T
aK:
	if ag == 0 {
		goto b
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if int32(uint32(wz)>>(uint(ek)%32)) != 0 {
		goto e6
	}
e7:
	if ag < 2 {
		goto b
	}
	eK = ar - 1
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if wA != 0 {
		goto e9
	}
fa:
	ni = eK - 1
	if uint32(bj) < uint32(ni) {
		eK = ni
		goto e8
	}
	goto b
aL:
	if ag == 0 {
		goto b
	}
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cq = int32(uint32(wt) >> (uint(ek) % 32))
	ew = int32(uint32(cq) >> 6)
	ex = 3
	ey = int32(uint32(cq)>>4) & ex
	ez = int32(uint32(cq)>>2) & ex
	eA = cq & ex
	eB = *(*int32)(unsafe.Add(a, uint32(c)+428))
	wu = base.B2i32(eB < eA)
	if eB < eA {
		goto fb
	}
	cr = eB
fc:
	wv = base.B2i32(uint32(cr) < uint32(ez))
	if uint32(cr) < uint32(ez) {
		goto fd
	}
	cs = cr
fe:
	ww = base.B2i32(uint32(cs) < uint32(ey))
	if uint32(cs) < uint32(ey) {
		goto ff
	}
	ct = cs
fg:
	if uint32(ct) < uint32(ew) {
		goto fh
	}
	eC = ct
fi:
	nf = 0
	if base.B2i32(ww|(wv|wu) == nf)&base.B2i32(uint32(ew) <= uint32(ct)) == nf {
		goto fj
	}
fk:
	if ag < 2 {
		goto b
	}
	cu = eC
	eD = ar - 1
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eE = int32(uint32(cv) >> 6)
	eF = 3
	eG = int32(uint32(cv)>>4) & eF
	eH = int32(uint32(cv)>>2) & eF
	eI = cv & eF
	if cu < eI {
		goto fm
	}
	cw = cu
fn:
	wx = base.B2i32(uint32(cw) < uint32(eH))
	if uint32(cw) < uint32(eH) {
		goto fo
	}
	cx = cw
fp:
	wy = base.B2i32(uint32(cx) < uint32(eG))
	if uint32(cx) < uint32(eG) {
		goto fq
	}
	cy = cx
fr:
	if uint32(cy) < uint32(eE) {
		goto fs
	}
	eJ = cy
ft:
	ng = 0
	if base.B2i32(wy|(base.B2i32(uint32(cu) < uint32(eI))|wx) == ng)&base.B2i32(uint32(eE) <= uint32(cy)) == ng {
		goto fu
	}
fv:
	nh = eD - 1
	if uint32(bj) < uint32(nh) {
		cu = eJ
		eD = nh
		goto fl
	}
	goto b
aM:
	if ag == 0 {
		goto b
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	nb = int32(uint32(wr) >> (uint(ek) % 32))
	eo = int32(uint32(nb) >> 4)
	ep = nb & 15
	eq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	ws = base.B2i32(eq < ep)
	if eq < ep {
		goto fw
	}
	cn = eq
fx:
	if uint32(cn) < uint32(eo) {
		goto fy
	}
	er = cn
fz:
	nc = 0
	if base.B2i32(ws == nc)&base.B2i32(uint32(eo) <= uint32(cn)) == nc {
		goto fA
	}
fB:
	if ag < 2 {
		goto b
	}
	co = er
	es = ar - 1
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	et = int32(uint32(nd) >> 4)
	eu = nd & 15
	if co < eu {
		goto fD
	}
	cp = co
fE:
	if uint32(cp) < uint32(et) {
		goto fF
	}
	ev = cp
fG:
	if base.B2i32(uint32(et) <= uint32(cp))&base.B2i32(uint32(eu) <= uint32(co)) == 0 {
		goto fH
	}
fI:
	ne = es - 1
	if uint32(bj) < uint32(ne) {
		co = ev
		es = ne
		goto fC
	}
	goto b
aN:
	if ag == 0 {
		goto b
	}
	wq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	el = ar
	em = wq
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if em < en {
		goto fK
	}
	m9 = em
fL:
	na = el - 1
	if uint32(bj) < uint32(na) {
		el = na
		em = m9
		goto fJ
	}
	goto b
fK:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = en
	m9 = en
	goto fL
fw:
	cn = ep
	goto fx
fy:
	er = eo
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = er
	goto fB
fD:
	cp = eu
	goto fE
fF:
	ev = et
	goto fG
fH:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = ev
	goto fI
fb:
	cr = eA
	goto fc
fd:
	cs = ez
	goto fe
ff:
	ct = ey
	goto fg
fh:
	eC = ew
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eC
	goto fk
fm:
	cw = eI
	goto fn
fo:
	cx = eH
	goto fp
fq:
	cy = eG
	goto fr
fs:
	eJ = eE
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eJ
	goto fv
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = 1
	goto e7
e9:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = 1
	goto fa
aO:
	ai = -257
	p = ah & (0 - ah)
	goto q
aP:
	ai = 0
	p = ah
	goto q
aQ:
	nm = nl
	nn = f & 33554428
	bk = i
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*int8)(unsafe.Add(a, uint32(bk+1))))
	np = no & 255
	if no < 0 {
		goto fN
	}
	nq = np
fO:
	nr = int32(*(*int8)(unsafe.Add(a, uint32(bk+2))))
	ns = nr & 255
	if nr < 0 {
		goto fP
	}
	nt = ns
fQ:
	nu = int32(*(*int8)(unsafe.Add(a, uint32(bk+3))))
	nv = nu & 255
	if nu < 0 {
		goto fR
	}
	nw = nv
fS:
	eM = bk + 4
	nx = int32(*(*int8)(unsafe.Add(a, uint32(eM))))
	ny = nx & 255
	if nx < 0 {
		goto fT
	}
	nz = ny
fU:
	eN = nm + nq + nt + nw + nz
	nA = nn - 4
	if nA != 0 {
		nm = eN
		nn = nA
		bk = eM
		goto fM
	}
	if nk == 0 {
		ai = eN
		p = ah
		goto q
	}
	nB = eN
	nC = eM
	goto aR
fN:
	nq = 256 - np
	goto fO
fP:
	nt = 256 - ns
	goto fQ
fR:
	nw = 256 - nv
	goto fS
fT:
	nz = 256 - ny
	goto fU
aT:
	nH = 256 - nG
	goto aU
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+400))
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(eP)
	eQ = i + eP
	eR = bl + eP
	if e == 0 {
		cz = eR
		cA = eQ
		goto U
	}
	nL = 7
	nM = e & nL
	if uint32(nL) <= uint32(e-1) {
		goto fV
	}
	nW = eR
	nX = eQ
fW:
	nY = nM
	eV = nW
	eW = nX
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(wK)
	eX = 1
	nZ = eW + eX
	n0 = eV + eX
	n1 = nY - eX
	if n1 != 0 {
		nY = n1
		eV = n0
		eW = nZ
		goto fX
	}
	cz = n0
	cA = nZ
U:
	if uint32(f) <= uint32(e) {
		o = bl
		goto d
	}
	eY = (f - e) & 3
	if eY == 0 {
		goto fY
	}
	n2 = eY
	eZ = cz
	e0 = cA
	n3 = i
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	cB = 1
	e1 = n3 + cB
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	wN = wL - wM
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(wN)
	n4 = eZ + cB
	n5 = e0 + cB
	n6 = n2 - cB
	if n6 != 0 {
		n2 = n6
		eZ = n4
		e0 = n5
		n3 = e1
		goto fZ
	}
	n7 = eY + e
	n8 = n4
	n9 = n5
	oa = e1
f0:
	if 4294967292 < uint32(e-f) {
		o = bl
		goto d
	}
	aK = oa + 4
	ob = f - n7
	aL = n8
	aM = n9
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	e2 = 3
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e2))))
	wQ = wO - wP
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(wQ)
	e3 = 1
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e3))))
	e4 = 2
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e4))))
	wT = wR - wS
	*(*uint8)(unsafe.Add(a, uint32(aL+e3))) = uint8(wT)
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e4))))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e3))))
	wW = wU - wV
	*(*uint8)(unsafe.Add(a, uint32(aL+e4))) = uint8(wW)
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e2))))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	wZ = wX - wY
	*(*uint8)(unsafe.Add(a, uint32(aL+e2))) = uint8(wZ)
	cC = 4
	oc = ob - cC
	if oc != 0 {
		aK = aK + cC
		ob = oc
		aL = aL + cC
		aM = aM + cC
		goto f1
	}
	o = bl
	goto d
fV:
	nN = e & 56
	K = eR
	L = eQ
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(wC)
	nO = 1
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(L+nO))))
	*(*uint8)(unsafe.Add(a, uint32(K+nO))) = uint8(wD)
	nP = 2
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(L+nP))))
	*(*uint8)(unsafe.Add(a, uint32(K+nP))) = uint8(wE)
	nQ = 3
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(L+nQ))))
	*(*uint8)(unsafe.Add(a, uint32(K+nQ))) = uint8(wF)
	nR = 4
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(L+nR))))
	*(*uint8)(unsafe.Add(a, uint32(K+nR))) = uint8(wG)
	nS = 5
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(L+nS))))
	*(*uint8)(unsafe.Add(a, uint32(K+nS))) = uint8(wH)
	nT = 6
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(L+nT))))
	*(*uint8)(unsafe.Add(a, uint32(K+nT))) = uint8(wI)
	nU = 7
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+nU))))
	*(*uint8)(unsafe.Add(a, uint32(K+nU))) = uint8(wJ)
	eS = 8
	eT = L + eS
	eU = K + eS
	nV = nN - eS
	if nV != 0 {
		nN = nV
		K = eU
		L = eT
		goto f2
	}
	if nM == 0 {
		cz = eU
		cA = eT
		goto U
	}
	nW = eU
	nX = eT
	goto fW
fY:
	n7 = e
	n8 = cz
	n9 = cA
	oa = i
	goto f0
aW:
	cF = 0
	fj = cE
	fk = e6
	goto I
aX:
	ot = 0
	ou = cE
	ov = e6
	goto a7
aZ:
	ol = 256 - ok
	goto a0
a1:
	on = 256 - om
	goto a2
a3:
	op = 256 - oo
	goto a4
a5:
	or = 256 - oq
	goto a6
a9:
	oz = 256 - oy
	goto ba
bc:
	oG = 256 - oF
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = oH
	goto bf
bg:
	as = *(*int32)(unsafe.Add(a, uint32(c)+400))
	w2 = 2
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(w2)
	if f == 0 {
		o = as
		goto d
	}
	oI = 3
	oJ = f & oI
	fq = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if uint32(f-1) < uint32(oI) {
		goto f3
	}
	bm = 0
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = bm + as
	fr = 1
	cL = bm + i
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+fr))))
	cM = fq + bm
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+fr))))
	w5 = w3 - w4
	*(*uint8)(unsafe.Add(a, uint32(cK+fr))) = uint8(w5)
	fs = 2
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+fs))))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+fs))))
	w8 = w6 - w7
	*(*uint8)(unsafe.Add(a, uint32(cK+fs))) = uint8(w8)
	ft = 3
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+ft))))
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(cM+ft))))
	xb = w9 - xa
	*(*uint8)(unsafe.Add(a, uint32(cK+ft))) = uint8(xb)
	cN = 4
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(cL+cN))))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN))))
	xe = xc - xd
	*(*uint8)(unsafe.Add(a, uint32(cK+cN))) = uint8(xe)
	bn = bm + cN
	if f&-4 != bn {
		bm = bn
		goto f4
	}
	if oJ == 0 {
		o = as
		goto d
	}
	oK = fq + bn
	oL = bn + i
	oM = bn + as
f5:
	fu = 1
	fv = oK + fu
	oN = oJ
	fw = oM + fu
	fx = oL + fu
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	xh = xf - xg
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(xh)
	cO = 1
	oO = oN - cO
	if oO != 0 {
		fv = fv + cO
		oN = oO
		fw = fw + cO
		fx = fx + cO
		goto f6
	}
	o = as
	goto d
f3:
	oK = fq
	oL = i
	oM = as
	goto f5
bh:
	cT = 0
	goto L
bj:
	oR = 256 - oQ
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = oS
	goto bm
bn:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xm = 3
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(xm)
	fD = 1
	cV = i + fD
	cW = bo + fD
	xn = *(*int32)(unsafe.Add(a, uint32(c)+392))
	cX = xn + fD
	if e == 0 {
		bs = cX
		bt = cW
		bu = cV
		goto V
	}
	oT = 3
	oU = e & oT
	if uint32(oT) <= uint32(e-1) {
		goto f7
	}
	oY = cX
	oZ = cW
	o0 = cV
f8:
	fG = oY
	fH = oZ
	fI = o0
	o1 = oU
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	br = 1
	xC = xA - int32(uint32(xB)>>(uint(br)%32))
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(xC)
	o2 = fI + br
	o3 = fH + br
	o4 = fG + br
	o5 = o1 - br
	if o5 != 0 {
		fG = o4
		fH = o3
		fI = o2
		o1 = o5
		goto f9
	}
	bs = o4
	bt = o3
	bu = o2
V:
	if uint32(f) <= uint32(e) {
		o = bo
		goto d
	}
	o6 = 1
	o7 = e + o6
	if (f-e)&o6 != 0 {
		goto ga
	}
	o8 = bs
	o9 = bt
	pa = bu
	pb = e
	pc = i
gb:
	if o7 == f {
		o = bo
		goto d
	}
	c1 = o8
	c2 = pc + 2
	c3 = o9
	c4 = pa
	pd = f - pb
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	aR = 1
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(c2-aR))))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	xK = xH - int32(uint32(xI+xJ)>>(uint(aR)%32))
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(xK)
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(c4+aR))))
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(c1+aR))))
	xO = xL - int32(uint32(xM+xN)>>(uint(aR)%32))
	*(*uint8)(unsafe.Add(a, uint32(c3+aR))) = uint8(xO)
	bw = 2
	pe = pd - bw
	if pe != 0 {
		c1 = c1 + bw
		c2 = c2 + bw
		c3 = c3 + bw
		c4 = c4 + bw
		pd = pe
		goto gc
	}
	o = bo
	goto d
f7:
	bp = 0
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = bp + cW
	cZ = bp + cV
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	c0 = cX + bp
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	at = 1
	xq = xo - int32(uint32(xp)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(xq)
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+at))))
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(c0+at))))
	xt = xr - int32(uint32(xs)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+at))) = uint8(xt)
	fE = 2
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+fE))))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(c0+fE))))
	xw = xu - int32(uint32(xv)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+fE))) = uint8(xw)
	fF = 3
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+fF))))
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(c0+fF))))
	xz = xx - int32(uint32(xy)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+fF))) = uint8(xz)
	bq = bp + 4
	if e&60 != bq {
		bp = bq
		goto gd
	}
	oV = cX + bq
	oW = bq + cW
	oX = bq + cV
	if oU == 0 {
		bs = oV
		bt = oW
		bu = oX
		goto V
	}
	oY = oV
	oZ = oW
	o0 = oX
	goto f8
ga:
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bv = 1
	xG = xD - int32(uint32(xE+xF)>>(uint(bv)%32))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(xG)
	o8 = bs + bv
	o9 = bt + bv
	pa = bu + bv
	pb = o7
	pc = i + bv
	goto gb
bo:
	c8 = 0
	fS = c7
	fT = c6
	fU = bx
	goto N
bp:
	pr = 0
	fN = c7
	fO = bx
	fP = c6
	goto bv
br:
	pl = 256 - pk
	goto bs
bt:
	pn = 256 - pm
	goto bu
bw:
	pt = 256 - ps
	goto bx
bz:
	pw = 256 - pv
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = px
	goto bC
B:
	if uint32(f) <= uint32(e) {
		o = dd
		goto d
	}
	gB = gy
	gC = bC
	qg = f - e
	gD = gz
	gE = gA
	gF = bD
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	gH = qi - gG
	qj = 31
	qk = gH >> (uint(qj) % 32)
	ql = gH ^ qk - qk
	gI = qh - gG
	qm = gH + gI
	qn = qm >> (uint(qj) % 32)
	qo = qm ^ qn - qn
	if uint32(qo) < uint32(ql) {
		goto gf
	}
	gJ = qh
gg:
	qp = gI >> 31
	qq = gI ^ qp - qp
	if uint32(qo) < uint32(qq) {
		goto gh
	}
	qr = qi
gi:
	if uint32(ql) < uint32(qq) {
		goto gj
	}
	qs = qr
gk:
	yr = yq - qs
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(yr)
	aT = 1
	qt = qg - aT
	if qt != 0 {
		gB = gB + aT
		gC = gC + aT
		qg = qt
		gD = gD + aT
		gE = gE + aT
		gF = gF + aT
		goto ge
	}
	o = dd
	goto d
W:
	gv = p8
	gw = p9
	qb = pz
	gx = qa
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	yp = yn - yo
	*(*uint8)(unsafe.Add(a, uint32(gx))) = uint8(yp)
	dm = 1
	qc = gv + dm
	qd = gx + dm
	qe = gw + dm
	qf = qb - dm
	if qf != 0 {
		gv = qc
		gw = qe
		qb = qf
		gx = qd
		goto gl
	}
	gy = qc
	gz = qe
	gA = qd
	goto B
gm:
	p5 = bF + bC
	p6 = bF + de
	p7 = bF + bD
	if pz == 0 {
		gy = p7
		gz = p5
		gA = p6
		goto B
	}
	p8 = p7
	p9 = p5
	qa = p6
	goto W
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+400))
	x0 = 4
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(x0)
	f1 = 1
	bC = i + f1
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	bD = x1 + f1
	de = dd + f1
	if e == 0 {
		goto gn
	}
	py = 3
	pz = e & py
	if uint32(e-1) < uint32(py) {
		goto gp
	}
	bE = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = bE + de
	dg = bE + bC
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	dh = bE + bD
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	x4 = x2 - x3
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(x4)
	f2 = 1
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f2))))
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f2))))
	x7 = x5 - x6
	*(*uint8)(unsafe.Add(a, uint32(df+f2))) = uint8(x7)
	f3 = 2
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f3))))
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f3))))
	ya = x8 - x9
	*(*uint8)(unsafe.Add(a, uint32(df+f3))) = uint8(ya)
	f4 = 3
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f4))))
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f4))))
	yd = yb - yc
	*(*uint8)(unsafe.Add(a, uint32(df+f4))) = uint8(yd)
	bF = bE + 4
	if e&60 != bF {
		bE = bF
		goto gq
	}
	goto gm
gn:
	gy = bD
	gz = bC
	gA = de
	goto B
gp:
	p8 = bD
	p9 = bC
	qa = de
	goto W
bE:
	gf = bG
	gg = dj
	dk = 0
	gh = bH
	goto P
bF:
	ga = bH
	gb = bG
	gc = dj
	pM = 0
	goto bL
bH:
	pG = 256 - pF
	goto bI
bJ:
	pI = 256 - pH
	goto bK
bM:
	pO = 256 - pN
	goto bN
bP:
	gs = gp
	goto bQ
bR:
	p0 = gs
	goto bS
bT:
	p1 = gs
	goto bU
bV:
	p3 = 256 - p2
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = di
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = p4
	goto bY
gf:
	gJ = gG
	goto gg
gh:
	qr = gJ
	goto gi
gj:
	qs = gJ
	goto gk
bZ:
	yu = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = qu
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = yu
	goto b0
b1:
	if c == 0 {
		goto u
	}
	yy = *(*int32)(unsafe.Add(a, uint32(c)+384))
	yz = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if uint32(yz) <= uint32(yy) {
		goto u
	}
	qx = 0
	m.StepsLeft = b - 1
	Fn14590(m, c, qx, qx, 2)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if qy != 0 {
		goto gr
	}
u:
	goto b2
gr:
	m.StepsLeft = b - 1
	m.T0[qy].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn16301(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var kG, aal, dD, fM, aam, cK, aan, kH, hK, pK, pL, aao, aap, zs, kI, kJ int32
	var zt, pM, aaq, aar, pN, aas, aat, zu, zv, pO, pP, aau, aav, aaw, zw, aax int32
	var aay, aaz, kK, aaA, aaB, f, c, d, e, k, l, g, n, u, i, t int32
	var o, p, q, r, s, aT, aaC, aaD, zx, aaE, aaF, aaG, zy, aaH, aaI, aaJ int32
	var zz, aaK, aaL, aaM, aaN, pQ, aaO, aaP, zA, aaQ, aaR, aaS, kL, pR, aaT, aaU int32
	var aaV, zB, aaW, pS, aaX, aaY, zC, aaZ, aa0, zD, aa1, pT, hL, zE, zF, aa2 int32
	var aa3, aa4, aa5, pU, zG, aa6, zH, aa7, aa8, zI, aa9, aba, abb, abc, abd, abe int32
	var abf, zJ, abg, abh, zK, abi, abj, kM, abk, abl, abm, abn, abo, kN, abp, abq int32
	var abr, abs, abt, hM, abu, abv, abw, abx, aby, abz, b0, abA, abB, abC, pV, abD int32
	var pW, zL, abE, pX, abF, abG, abH, abI, pY, abJ, abK, abL, abM, abN, abO, zM int32
	var zN, abP, abQ, abR, abS, dE, abT, abU, abV, abW, abX, abY, zO, abZ, zP, pZ int32
	var hN, ab0, ab1, ab2, ab3, zQ, ab4, p0, ab5, zR, zS, eE, zT, ab6, ab7, ab8 int32
	var zU, zV, ab9, zW, aca, acb, acc, acd, b1, ace, acf, acg, p1, zX, ach, aci int32
	var acj, ack, acl, zY, zZ, acm, acn, z0, aco, acp, acq, acr, z1, kO, kP, z2 int32
	var z3, acs, z4, act, acu, acv, fN, acw, acx, z5, acy, acz, z6, acA, acB, p2 int32
	var p3, z7, cL, acC, acD, acE, eF, z8, acF, acG, acH, acI, z9, Aa, acJ, Ab int32
	var acK, acL, p4, p5, p6, hO, c7, acM, acN, acO, Ac, p7, acP, Ad, kQ, acQ int32
	var acR, acS, p8, acT, acU, Ae, acV, Af, hP, acW, eG, acX, acY, acZ, ac0, ac1 int32
	var ac2, ac3, Ag, ac4, kR, ac5, ac6, ac7, ac8, ac9, ada, adb, adc, Ah, add, ade int32
	var adf, adg, adh, adi, adj, Ai, p9, bQ, Aj, cM, Ak, adk, dF, kS, adl, adm int32
	var adn, ado, adp, adq, adr, ads, adt, kT, Al, adu, adv, adw, adx, ady, Am, An int32
	var adz, adA, adB, adC, Ao, adD, adE, Ap, adF, adG, adH, qa, adI, Aq, adJ, adK int32
	var adL, adM, qb, c8, adN, cd, qc, adO, b2, qd, Ar, adP, adQ, adR, As, At int32
	var Au, adS, adT, Av, adU, Aw, kU, adV, adW, adX, adY, qe, fO, adZ, eH, kV int32
	var ad0, dG, eI, ad1, ad2, ad3, ad4, ad5, Ax, hQ, ad6, ad7, ad8, ad9, aea, dH int32
	var Ay, aeb, aec, Az, hR, aed, aee, aef, aeg, qf, aeh, qg, aei, aej, aek, cs int32
	var c9, ael, aem, AA, hS, aen, aeo, aep, aeq, aer, eJ, aes, aet, eK, fP, AB int32
	var AC, aeu, aev, hT, aew, AD, aex, aey, dI, aez, fQ, aeA, aeB, kW, aeC, aeD int32
	var qh, aeE, AE, aeF, aeG, AF, aeH, AG, AH, cN, bI, AI, dJ, bh, AJ, aeI int32
	var aeJ, aeK, qi, qj, AK, AL, AM, aeL, aeM, kX, aeN, aeO, aeP, aeQ, aeR, AN int32
	var qk, hU, kY, hV, aeS, aeT, aeU, aeV, aeW, da, db, aeX, kZ, aeY, ql, AO int32
	var AP, AQ, AR, hW, hX, hY, fR, hZ, aeZ, ae0, AS, ae1, qm, AT, qn, ae2 int32
	var AU, ae3, h0, qo, qp, ae4, ae5, ae6, AV, AW, AX, AY, ae7, k0, ae8, ae9 int32
	var afa, afb, afc, k1, AZ, A0, A1, afd, A2, afe, A3, aff, A4, afg, k2, k3 int32
	var afh, qq, afi, k4, k5, afj, qr, afk, h1, afl, A5, afm, afn, afo, afp, afq int32
	var A6, k6, afr, k7, k8, afs, aft, qs, afu, afv, afw, afx, afy, A7, eL, afz int32
	var h2, afA, k9, afB, A8, A9, afC, afD, afE, afF, afG, afH, afI, Ba, fS, afJ int32
	var h3, afK, afL, afM, afN, afO, qt, afP, Bb, Bc, Bd, Be, afQ, Bf, Bg, afR int32
	var afS, afT, Bh, afU, afV, la, lb, afW, afX, afY, lc, ld, afZ, af0, af1, af2 int32
	var Bi, Bj, af3, Bk, af4, qu, Bl, af5, Bm, af6, Bn, af7, af8, af9, le, aga int32
	var agb, agc, agd, age, agf, qv, agg, agh, agi, agj, lf, agk, agl, agm, agn, ago int32
	var agp, agq, Bo, agr, Bp, qw, ags, agt, agu, agv, agw, agx, Bq, dc, ap, ct int32
	var agy, agz, agA, agB, Br, Bs, Bt, agC, agD, qx, agE, agF, fT, agG, Bu, Bv int32
	var Bw, agH, agI, Bx, agJ, agK, agL, By, agM, agN, agO, agP, agQ, qy, agR, h4 int32
	var Bz, BA, BB, BC, BD, BE, fU, dd, BF, BG, BH, agS, agT, dK, BI, agU int32
	var BJ, agV, BK, BL, agW, BM, agX, agY, agZ, ag0, ag1, ag2, qz, BN, ag3, ag4 int32
	var ag5, BO, ag6, ag7, lg, ag8, ag9, aha, ahb, BP, BQ, qA, ahc, BR, ahd, ahe int32
	var ahf, ahg, ahh, ahi, ahj, ahk, ahl, ahm, BS, ahn, aho, qB, BT, BU, BV, BW int32
	var de, qC, ahp, ahq, ahr, BX, ahs, BY, BZ, lh, B0, aht, B1, B2, B3, B4 int32
	var ahu, ahv, B5, ahw, fV, qD, cu, B6, h5, h6, B7, B8, B9, ahx, li, Ca int32
	var qE, Cb, ahy, Cc, Cd, ahz, ahA, ahB, ahC, ahD, Ce, ahE, fW, qF, cv, Cf int32
	var h7, h8, Cg, Ch, Ci, ahF, lj, Cj, qG, Ck, ahG, Cl, Cm, ahH, Cn, ahI int32
	var ahJ, ahK, Co, lk, Cp, ahL, Cq, ahM, ahN, ahO, ahP, Cr, eM, ahQ, Cs, ahR int32
	var ahS, ahT, ahU, ahV, ahW, ahX, ahY, Ct, ahZ, ah0, ah1, dL, bJ, ah2, eN, Cu int32
	var qH, qI, qJ, qK, Cv, Cw, ll, Cx, fX, fY, Cy, Cz, CA, CB, ah3, ah4 int32
	var ah5, ah6, ah7, ah8, CC, CD, CE, ah9, aia, aib, aic, qL, aid, aie, aif, aig int32
	var aih, CF, aii, aij, aik, lm, ail, aim, ain, aio, aip, ln, qM, qN, aiq, air int32
	var CG, qO, CH, ais, ait, aiu, CI, aiv, aiw, lo, aix, aiy, aiz, aiA, aiB, aiC int32
	var aiD, aiE, aiF, lp, CJ, CK, qP, aiG, h9, CL, aiH, CM, CN, cO, cP, CO int32
	var CP, CQ, qQ, CR, CS, qR, qS, CT, CU, aiI, aiJ, aiK, aiL, CV, aiM, aiN int32
	var aiO, qT, aiP, aiQ, qU, aiR, ia, aiS, aiT, aiU, CW, aiV, aiW, aiX, aiY, aiZ int32
	var ai0, ai1, CX, ai2, ai3, ai4, qV, ai5, CY, CZ, C0, ai6, ai7, ai8, ai9, aja int32
	var ajb, ajc, ajd, aje, ajf, bK, ajg, ajh, qW, aji, ajj, ajk, ajl, ajm, C1, ajn int32
	var C2, ajo, ajp, ajq, ajr, ajs, ajt, aju, ajv, ajw, ajx, ajy, ajz, ajA, ajB, ajC int32
	var ajD, ajE, ajF, ajG, ajH, ajI, qX, C3, ajJ, ajK, ajL, C4, qY, C5, C6, qZ int32
	var ib, C7, C8, fZ, f0, C9, Da, Db, q0, q1, Dc, q2, q3, Dd, De, ajM int32
	var ajN, ajO, ajP, ajQ, ajR, ajS, ajT, ajU, ajV, ajW, ajX, ajY, ajZ, aj0, aj1, aj2 int32
	var aj3, Df, aj4, aj5, aj6, lq, aj7, aj8, aj9, aka, akb, q4, akc, akd, ake, q5 int32
	var akf, akg, Dg, akh, ic, aki, akj, Dh, akk, akl, cQ, akm, akn, ako, akp, akq int32
	var akr, aks, akt, lr, aku, akv, akw, q6, ls, akx, Di, aky, akz, akA, akB, akC int32
	var akD, akE, akF, akG, akH, akI, q7, akJ, akK, akL, akM, akN, akO, q8, akP, akQ int32
	var akR, akS, akT, akU, eO, q9, akV, akW, akX, akY, akZ, ak0, ak1, Dj, ak2, ak3 int32
	var ak4, ak5, ak6, ak7, ak8, ak9, ra, ala, alb, alc, ald, cw, ale, rb, rc, alf int32
	var alg, Dk, Dl, eP, Dm, Dn, rd, alh, Do, f1, ali, Dp, Dq, alj, Dr, alk int32
	var all, re, alm, Ds, aln, alo, alp, Dt, alq, alr, als, lt, rf, lu, rg, alt int32
	var alu, alv, alw, alx, lv, rh, Du, aly, alz, alA, alB, ri, alC, Dv, alD, lw int32
	var alE, alF, lx, alG, ly, Dw, rj, Dx, Dy, Dz, DA, rk, DB, alH, alI, DC int32
	var DD, DE, DF, DG, DH, DI, lz, alJ, alK, rl, rm, rn, DJ, alL, alM, DK int32
	var DL, ro, lA, DM, DN, alN, alO, alP, alQ, DO, alR, alS, f2, DP, rp, alT int32
	var DQ, lB, alU, eQ, alV, alW, alX, alY, alZ, al0, al1, rq, al2, lC, rr, rs int32
	var DR, eR, al3, DS, DT, al4, al5, al6, al7, rt, DU, al8, DV, al9, ama, amb int32
	var df, amc, amd, ame, amf, cx, eS, amg, lD, DW, ru, DX, amh, rv, DY, ami int32
	var DZ, amj, eT, amk, aml, amm, amn, amo, amp, amq, rw, amr, lE, rx, ry, ams int32
	var amt, D0, D1, D2, amu, D3, D4, amv, amw, amx, amy, rz, D5, amz, amA, amB int32
	var lF, id, amC, amD, amE, D6, D7, amF, amG, amH, eU, amI, rA, dM, amJ, amK int32
	var amL, rB, rC, ie, amM, amN, D8, amO, amP, amQ, D9, f3, amR, amS, Ea, amT int32
	var amU, Eb, amV, amW, amX, lG, amY, amZ, am0, am1, am2, rD, am3, am4, am5, rE int32
	var am6, am7, Ec, am8, dN, am9, ana, Ed, Ee, anb, anc, and, ane, anf, Ef, ang int32
	var anh, ani, anj, ank, Eg, anl, anm, ann, Eh, ano, anp, rF, Ei, anq, anr, ans int32
	var ant, Ej, b3, anu, anv, anw, anx, Ek, El, lH, anz, lI, Em, dO, anA, anB int32
	var En, anC, Eo, Ep, Eq, Er, anD, Es, Et, Eu, rG, Ev, anE, Ew, rH, dP int32
	var Ex, Ey, anF, Ez, EA, EB, anG, EC, ED, EE, anH, EF, lJ, anI, anJ, EG int32
	var EH, anK, anL, f4, ig, anM, anN, anO, anP, anQ, anR, EI, anS, anT, anU, anV int32
	var anW, anX, ih, anY, anZ, EJ, EK, ii, rI, EL, ce, f5, an0, aq, an1, an2 int32
	var an3, an4, rJ, rK, an5, EM, an6, an7, an8, an9, aoa, rL, rM, EN, aU, EO int32
	var aQ, aob, EP, as, aoc, EQ, aod, aoe, ER, lK, aof, lL, aog, ES, ET, aoh int32
	var lM, aoi, aoj, aok, EU, EV, ij, rN, aV, aK, aol, EW, EX, EY, aom, aon int32
	var aoo, aop, aoq, aor, rO, lN, aos, EZ, aot, aou, E0, lO, dQ, aov, aow, aox int32
	var aoy, aoz, E1, aoA, lP, aoB, aoC, rP, aoD, E2, aoE, cy, E3, aoF, aoG, rQ int32
	var E4, ik, rR, aoH, rS, rT, rU, rV, E5, aoI, E6, E7, aoJ, aoK, E8, aoL int32
	var aoM, E9, Fa, Fb, Fc, Fd, rW, lQ, Fe, aoN, aoO, lR, aoP, lS, aoQ, aoR int32
	var aoS, aoT, Ff, aoU, Fg, aoV, aoW, Fh, dg, aoX, lT, rX, aoY, aoZ, rY, Fi int32
	var il, rZ, ao0, ao1, Fj, r0, lU, r1, r2, ao2, lV, Fk, ao3, Fl, r3, r4 int32
	var r5, r6, r7, ao4, ao5, Fm, ao6, ao7, Fn, Fo, Fp, ao8, ao9, lW, apa, Fq int32
	var im, apb, apc, apd, ape, r8, Fr, apf, r9, in, apg, lX, sa, aph, api, apj int32
	var apk, apl, apm, apn, Fs, sb, apo, Ft, app, apq, Fu, io, ip, apr, aps, apt int32
	var Fv, apu, Fw, apv, apw, Fx, apx, apy, Fy, apz, lY, sc, Fz, sd, apA, apB int32
	var apC, apD, apE, apF, FA, FB, apG, apH, FC, apI, FD, apJ, apK, lZ, aW, FE int32
	var apL, se, apM, apN, FF, FG, apO, sf, apP, iq, FH, apQ, apR, eV, a0, l1 int32
	var sg, apS, FI, FJ, l2, apT, apU, apV, FK, apW, apX, sh, ir, FL, aG, l3 int32
	var apY, bb, FM, si, FN, eW, sj, FO, sk, sl, sm, FP, sn, FQ, apZ, ap0 int32
	var ap1, ap2, ap3, ap4, ap5, ap6, cz, ap7, ap8, ap9, aqa, aqb, FR, l4, so, FS int32
	var aqc, aqd, aqe, aqf, aqg, aqh, aqi, aqj, aqk, aql, aqm, aqn, aqo, aqp, aqq, aqr int32
	var aqs, cA, aqt, aqu, aqv, aqw, aqx, aqy, aqz, aqA, aqB, aqC, aqD, aqE, aqF, aqG int32
	var aqH, aqI, aqJ, aqK, aqL, aqM, sp, sq, aqN, sr, cR, aqO, dh, FT, l5, aqP int32
	var aqQ, aqR, aqS, aqT, aqU, FU, FV, FW, aqV, FX, aqW, aqX, aqY, aqZ, FY, aq0 int32
	var aq1, FZ, F0, aq2, F1, ss, aq3, aq4, aq5, aq6, st, F2, F3, is, aq7, aq8 int32
	var eX, aq9, ara, F4, F5, arb, arc, F6, l6, l7, l8, it, cS, iu, dR, iv int32
	var iw, ix, iy, aA, iz, iA, iB, iC, iD, iE, iF, b4, bc, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, ard, are, f6, arf, su, f7, sv int32
	var arg, arh, ari, arj, ark, arl, F7, arm, arn, aro, sw, arp, f8, arq, l9, arr int32
	var ars, art, ma, aru, sx, F8, F9, Ga, mb, Gb, Gc, arv, arw, arx, Gd, ary int32
	var Ge, sy, arz, Gf, sz, arA, iS, arB, Gg, arC, Gh, arD, Gi, arE, di, dS int32
	var arF, arG, arH, arI, Gj, Gk, arJ, sA, sB, arK, arL, arM, arN, arO, arP, arQ int32
	var Gl, arR, sC, arS, arT, arU, arV, sD, arW, sE, f9, iT, arX, arY, arZ, ar0 int32
	var ar1, ar2, Gm, ar3, ar4, ar5, ar6, ar7, ar8, mc, ar9, asa, asb, ga, Gn, Go int32
	var Gp, asc, asd, ase, asf, asg, Gq, Gr, md, ash, asi, asj, ask, asl, asm, Gs int32
	var asn, gb, iU, aso, asp, asq, asr, ass, ast, Gt, asu, asv, asw, asx, asy, asz int32
	var eY, gc, asA, me, asB, asC, asD, eZ, Gu, asE, asF, iV, Gv, Gw, Gx, asG int32
	var Gy, asH, asI, asJ, asK, asL, asM, asN, iW, gd, asO, mf, asP, asQ, asR, Gz int32
	var mg, mh, asS, asT, GA, asU, asV, asW, GB, asX, asY, asZ, as0, GC, as1, as2 int32
	var sF, as3, GD, as4, GE, GF, as5, as6, as7, mi, as8, as9, bR, ata, atb, atc int32
	var atd, ate, atf, GG, mj, mk, ml, mm, mn, bL, mo, iX, mp, mq, mr, ms int32
	var iY, GH, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, GI, atg int32
	var ath, GJ, ati, atj, atk, sG, GK, atl, GL, GM, atm, atn, e0, GN, iZ, ato int32
	var atp, atq, GO, atr, ats, att, atu, atv, atw, atx, aty, atz, atA, atB, atC, atD int32
	var mF, GP, atE, atF, atG, atH, i0, atI, atJ, GQ, sH, GR, atK, atL, ge, i1 int32
	var gf, gg, gh, gi, gj, dj, gk, gl, dT, gm, mG, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, GS, atM, sI, atN, atO, atP, GT, mH, i2, atQ int32
	var atR, atS, mI, atT, GU, atU, GV, GW, GX, atV, atW, atX, bi, bj, bk, bl int32
	var aJ, bm, a1, bd, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, GY, cB, atY, GZ, G1, atZ, at0, G2, G3, sJ, at1, at2, at3, at4 int32
	var at5, at6, at7, at8, G4, at9, i3, i4, gz, i5, i6, mJ, mK, mL, i7, mM int32
	var mN, i8, mO, mP, mQ, mR, mS, mT, aua, aub, dk, auc, aud, aue, auf, aug int32
	var auh, aui, aC, i9, auj, G5, sK, auk, aul, sL, aum, gA, aun, G6, auo, sM int32
	var G7, aup, auq, aur, G8, G9, Ha, aus, aut, auu, mU, auv, auw, aux, auy, sN int32
	var Hb, auz, Hc, auA, auB, auC, auD, auE, Hd, auF, He, Hf, auG, auH, auI, Hg int32
	var Hh, auJ, auK, auL, auM, auN, auO, auP, auQ, sO, Hi, auR, auS, auT, auU, Hj int32
	var Hk, Hl, auV, Hm, Hn, auW, auX, auY, auZ, mV, Ho, Hp, mW, au0, au1, au2 int32
	var au3, au4, au5, au6, Hq, au7, au8, Hr, au9, cT, Hs, sP, Ht, Hu, ava, avb int32
	var avc, avd, mX, ave, avf, avg, avh, avi, Hv, Hw, b5, avj, mY, mZ, avk, avl int32
	var avm, avn, a5, avo, m0, avp, avq, dl, Hx, sQ, sR, sS, sT, Hy, Hz, m1 int32
	var HA, gB, gC, HB, HC, HD, HE, m2, avr, HF, avs, avt, HG, avu, avv, HH int32
	var sU, ja, HI, HJ, avw, avx, avy, avz, m3, avA, avB, avC, HK, m4, avD, avE int32
	var avF, avG, m5, avH, avI, avJ, avK, HL, HM, avL, avM, avN, HN, avO, HO, avP int32
	var HP, avQ, avR, avS, jb, avT, avU, avV, avW, HQ, HR, sV, HS, avX, HT, avY int32
	var cf, dm, avZ, av0, HU, jc, av1, av2, av3, av4, av5, e1, av6, av7, cg, dn int32
	var av8, av9, awa, HV, jd, awb, awc, awd, awe, awf, gD, awg, awh, awi, awj, awk int32
	var awl, cU, awm, awn, awo, awp, HW, sW, awq, awr, HX, aws, awt, awu, je, awv int32
	var aww, awx, awy, awz, awA, cV, awB, HY, awC, sX, awD, HZ, awE, awF, do, awG int32
	var sY, awH, jf, sZ, a6, awI, s0, awJ, awK, awL, awM, e2, awN, awO, awP, awQ int32
	var awR, awS, awT, awU, s1, H0, H1, H2, H3, m6, H4, awV, H5, H6, H7, a7 int32
	var dU, H8, awW, s2, awX, awY, m7, cC, jg, m8, awZ, aw0, s3, aw1, aw2, H9 int32
	var Ia, aw3, Ib, s4, aw4, aw5, aw6, m9, aw7, na, aw8, aw9, axa, Ic, a8, axb int32
	var b6, axc, nb, Id, axd, s5, axe, ch, jh, s6, Ie, If, Ig, Ih, s7, Ii int32
	var gE, Ij, dV, s8, nc, s9, ta, Ik, Il, Im, In, Io, Ip, Iq, Ir, Is int32
	var It, Iu, Iv, nd, tb, tc, Iw, gF, Ix, dW, td, ne, te, tf, Iy, Iz int32
	var IA, IB, axf, nf, IC, tg, ID, gG, gH, IE, IF, IG, th, ng, ti, gI int32
	var tj, axg, gJ, nh, IH, II, ji, axh, axi, axj, ni, IJ, IK, IL, axk, nj int32
	var e3, tk, tl, tm, IM, axl, IN, axm, IO, IP, gK, nk, tn, dX, to, tp int32
	var IQ, IR, IS, IT, IU, IV, jj, nl, IW, bS, axn, axo, axp, tq, axq, tr int32
	var axr, axs, axt, nm, axu, IX, axv, IY, axw, jk, axx, axy, IZ, nn, I0, I1 int32
	var I2, ts, gL, tt, no, tu, axz, gM, np, I3, I4, jl, axA, axB, axC, nq int32
	var I5, I6, axD, axE, tv, I7, tw, I8, tx, I9, Ja, Jb, ty, axF, axG, axH int32
	var jm, Jc, dY, tz, Jd, tA, axI, ci, jn, tB, Je, Jf, Jg, Jh, tC, Ji int32
	var gN, Jj, dZ, tD, nr, tE, tF, Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, Js int32
	var Jt, Ju, Jv, ns, tG, tH, Jw, gO, Jx, d0, tI, nt, tJ, tK, Jy, Jz int32
	var JA, JB, axJ, nu, JC, axK, JD, axL, JE, tL, JF, axM, JG, axN, JH, axO int32
	var axP, axQ, nv, axR, axS, axT, axU, axV, tM, axW, axX, axY, axZ, ax0, ax1, ax2 int32
	var ax3, tN, ax4, ax5, ax6, ax7, ax8, ax9, JI, aya, ayb, ayc, ayd, dp, aye, ayf int32
	var ayg, JJ, aX, ayh, JK, jo, nw, ayi, JL, ayj, gP, ayk, JM, ayl, aym, tO int32
	var tP, tQ, ayn, tR, ayo, ayp, JN, ayq, ayr, ays, ayt, ayu, tS, ayv, ayw, JO int32
	var ayx, ayy, ayz, JP, JQ, nx, JR, JS, JT, ayA, ayB, JU, ny, tT, gQ, JV int32
	var JW, tU, JX, tV, JY, tW, JZ, nz, tX, J0, J1, tY, tZ, J2, J3, t0 int32
	var J4, nA, ayC, ayD, J5, J6, J7, ayE, ayF, nB, ayG, ayH, ayI, ayJ, ayK, t1 int32
	var J8, J9, gR, nC, t2, e4, ayL, ayM, Ka, ayN, ayO, ayP, Kb, Kc, ayQ, ayR int32
	var nD, ayS, ayT, ayU, ayV, ayW, Kd, ayX, Ke, Kf, ayY, Kg, d1, d2, Kh, Ki int32
	var ayZ, ay0, ay1, ay2, Kj, ay3, Kk, ay4, ay5, ay6, Kl, Km, ay7, ay8, ay9, aza int32
	var azb, azc, Kn, azd, Ko, aze, azf, azg, Kp, Kq, azh, azi, azj, azk, t3, azl int32
	var azm, azn, azo, azp, azq, azr, azs, azt, azu, t4, azv, azw, azx, azy, azz, azA int32
	var azB, azC, azD, azE, t5, azF, Kr, azG, Ks, azH, azI, azJ, azK, azL, nE, t6 int32
	var azM, azN, azO, azP, azQ, Kt, azR, azS, azT, azU, azV, azW, azX, azY, azZ, az0 int32
	var az1, az2, e5, az3, jp, az4, t7, Ku, Kv, t8, Kw, Kx, Ky, t9, Kz, az5 int32
	var az6, KA, KB, KC, KD, KE, KF, KG, nF, az7, az8, ua, ub, uc, KH, az9 int32
	var aAa, KI, KJ, ud, ue, nG, uf, nH, KK, KL, aAb, aAc, aAd, aAe, aAf, aAg int32
	var aAh, aAi, e6, aAj, KM, KN, aAk, nI, KO, aAl, aAm, aAn, aAo, KP, KQ, aAp int32
	var aAq, aAr, nJ, aAs, aAt, aAu, KR, aAv, aAw, ug, KS, KT, uh, KU, aAx, aAy int32
	var KV, aAz, KW, aAA, KX, KY, aAB, aAC, aAD, aAE, KZ, aAF, aAG, jq, aAH, K0 int32
	var jr, aAI, aAJ, K1, aAK, aAL, aAM, aAN, aAO, K2, aAP, aAQ, aAR, aAS, K3, aAT int32
	var aAU, aAV, aAW, aAX, ui, aAY, aAZ, uj, K4, aA0, K5, aA1, aA2, aA3, aA4, aA5 int32
	var K6, aA6, K7, uk, aA7, K8, aA8, aA9, K9, aBa, aBb, aBc, La, Lb, aBd, aBe int32
	var aBf, Lc, Ld, aBg, aBh, aBi, ul, aBj, aBk, aBl, aBm, aBn, nK, aBo, aBp, aBq int32
	var aBr, aBs, aBt, aBu, Le, aBv, aBw, aBx, Lf, um, aBy, aBz, aBA, aBB, Lg, aBC int32
	var aBD, aBE, aBF, aBG, Lh, aBH, un, Li, Lj, Lk, Ll, d3, aBI, aBJ, Lm, aBK int32
	var gS, Ln, aBL, aBM, aBN, aBO, Lo, Lp, nL, Lq, aBP, gT, Lr, aBQ, aBR, aBS int32
	var aBT, Ls, Lt, Lu, uo, aBU, aBV, aBW, aBX, aBY, aBZ, gU, aB0, aB1, aB2, Lv int32
	var aB3, aB4, aB5, aB6, up, gV, d4, Lw, aB7, b7, cD, aB8, aB9, Lx, aCa, Ly int32
	var aCb, Lz, aCc, LA, aCd, uq, bM, aCe, aCf, LB, aCg, LC, aCh, aCi, aCj, LD int32
	var LE, d5, aCk, aCl, nM, aCm, js, aCn, nN, aCo, aCp, aCq, jt, aCr, nO, aCs int32
	var aCt, aCu, LF, aCv, LG, aCw, ur, d6, aCx, aCy, LH, LI, LJ, aCz, aCA, LK int32
	var aCB, gW, aCC, LL, aCD, LM, aCE, aCF, aCG, LN, aCH, aCI, aCJ, aCK, LO, gX int32
	var nP, LP, LQ, aCL, aCM, LR, aCN, LS, LT, LU, aCO, aCP, aCQ, aCR, LV, aCS int32
	var ju, aCT, nQ, aCU, aCV, aCW, b8, aCX, nR, LW, aCY, LX, LY, us, LZ, aCZ int32
	var L0, L2, ut, L3, aC0, L5, aC1, L6, aC2, aC3, aC4, L7, aC5, gY, aC6, jv int32
	var aC7, nS, uu, aC8, aC9, uv, L9, Ma, Mb, aDa, Mc, aDb, aDc, aDd, Md, Me int32
	var Mf, aDe, aDf, aDg, Mg, aDh, Mh, aDi, aDj, Mi, aDk, Mj, aDl, aDm, aDn, jw int32
	var aDo, aDp, Mk, aDq, aDr, gZ, aDs, aI, aDt, nT, uw, ux, aDu, aDv, uy, Ml int32
	var Mm, Mn, aDw, Mo, aDx, aDy, b9, Mp, uz, Mq, aDz, uA, aDA, Mr, Ms, Mt int32
	var Mu, Mv, Mw, Mx, uB, aDB, jx, aDC, aDD, cj, My, uC, Mz, aDE, uD, aDF int32
	var MA, MB, MC, MD, ME, MF, MG, uE, aDG, d7, MH, MI, aDH, aD, aL, MJ int32
	var aDI, aDJ, aDK, aDL, aDM, aDN, aDO, aDP, aDQ, aDR, MK, aDS, ML, aDT, aDU, aDV int32
	var aDW, MM, MN, MO, aDX, uF, aDY, uG, aDZ, aD0, aD1, aD2, MP, aD3, jy, aD4 int32
	var aD5, aD6, jz, aD7, aD8, aD9, aEa, nU, aEb, aEc, aEd, aEe, uH, aEf, aEg, aEh int32
	var aEi, aEj, aEk, aEl, aEm, nV, aEn, dq, MQ, MR, MS, aEo, aEp, aEq, aEr, MT int32
	var aEs, aEt, aEu, MU, uI, MV, MW, aEv, bT, aEw, g0, aEx, aEy, uJ, aEz, aEA int32
	var uK, MX, MY, MZ, M0, aEB, M1, aEC, aED, M2, aEE, uL, uM, uN, M3, M4 int32
	var M5, uO, M6, uP, uQ, aEF, aEG, nW, aEH, aEI, uR, aEJ, aEK, aEL, M7, aEM int32
	var aEN, aEO, aEP, aEQ, e7, aER, M8, aES, M9, Na, Nb, aB, cE, uS, Nc, aET int32
	var uT, aEU, Nd, Ne, Nf, Ng, Nh, Ni, Nj, uU, aEV, jA, Nk, aEW, aEX, Nl int32
	var aEY, aEZ, aE0, nX, Nm, nY, Nn, g1, uV, aE1, aE2, aE3, aE4, e8, aE5, nZ int32
	var uW, No, Np, Nq, n0, aE6, uX, aE7, Nr, Ns, aE8, uY, uZ, u0, u1, u2 int32
	var aE9, aFa, jB, Nt, aFb, aFc, aFd, n1, aFe, aFf, u3, Nu, aFg, Nv, aFh, aFi int32
	var u4, aFj, aFk, aFl, aFm, aFn, Nw, Nx, aFo, Ny, aFp, aFq, Nz, aFr, aFs, aFt int32
	var aFu, aFv, u5, d8, aFw, aFx, aFy, aFz, NA, aFA, aFB, aFC, aFD, aFE, aFF, aFG int32
	var g2, g3, aFH, aFI, u6, aFJ, aFK, u7, aFL, NB, aFM, ck, NC, aFN, aFO, aFP int32
	var aFQ, aFR, aFS, aFT, aFU, aFV, aFW, aFX, aFY, aFZ, aF0, aF1, aF2, aF3, aF4, u8 int32
	var ND, g4, g5, NE, aF5, aF6, NF, aF7, NG, aF8, aF9, aGa, aGb, NH, aGc, n2 int32
	var aGd, NI, aGe, aGf, aGg, cW, aGh, NJ, cX, aGi, aGj, NK, NL, aGk, NM, aGl int32
	var NN, aGm, NO, NP, u9, e9, va, jC, NQ, NR, n3, NS, aGn, aGo, aGp, aGq int32
	var NT, aGr, aGs, aGt, n4, aGu, aGv, aGw, aGx, aGy, vb, aGz, aGA, aGB, vc, aGC int32
	var aGD, NU, aGE, bU, vd, NV, NW, NX, NY, n5, ve, NZ, N0, N1, N2, aGF int32
	var aGG, n6, aGH, N3, N4, vf, N5, N6, N7, N8, N9, Oa, vg, Ob, Oc, aGI int32
	var aGJ, aGK, Od, Oe, Of, aGL, aGM, aGN, aGO, Og, aGP, aGQ, aGR, n7, aGS, aGT int32
	var aGU, aGV, aGW, vh, aGX, aGY, aGZ, vi, aG0, aG1, Oh, aG2, d9, Oi, Oj, Ok int32
	var aG3, aG4, Ol, aG5, Om, On, Oo, aG6, aG7, Op, Oq, Or, aG8, Os, n8, Ot int32
	var aG9, vj, aHa, aHb, aHc, aHd, Ou, aHe, jD, n9, aHf, aHg, aHh, aHi, aHj, aHk int32
	var aHl, aHm, aHn, aHo, aHp, aHq, g6, g7, aHr, aHs, Ov, vk, Ow, Ox, Oy, Oz int32
	var OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK, OL, OM, vl, vm, ON int32
	var OO, OP, OQ, OR, OS, OT, OU, OV, OW, OX, OY, OZ, O0, O1, fa, ea int32
	var oa, eb, fb, g8, g9, fc, ob, ha, hb, fd, hc, hd, he, hf, hg, hh int32
	var O2, aHt, aHu, aHv, aHw, hi, O3, aHx, aHy, O4, aHz, O5, aHA, jE, hj, O6 int32
	var aHB, O7, aHC, aHD, aHE, vn, O8, vo, O9, aHF, Pa, Pb, Pc, Pd, vp, Pe int32
	var Pf, Pg, Ph, vq, aHG, Pi, aHH, aHI, jF, oc, aHJ, aHK, Pj, aHL, aHM, aHN int32
	var aHO, Pk, vr, Pl, aHP, aHQ, aHR, Pm, Pn, fe, aHS, aHT, aHU, aHV, ff, aHW int32
	var Po, aHX, aHY, aHZ, Pp, aH0, vs, aH1, aH2, aH3, aH4, aH5, aH6, hk, aH7, aH8 int32
	var aH9, aIa, aIb, ec, aIc, aId, aIe, vt, aIf, Pq, Pr, aIg, aIh, aIi, aIj, aIk int32
	var aIl, aIm, Ps, aIn, aIo, aIp, Pt, aIq, vu, aIr, aIs, dr, aIt, aIu, aIv, aIw int32
	var aIx, aIy, hl, aIz, od, aIA, Pu, aIB, aIC, vv, Pv, Pw, Px, Py, aID, Pz int32
	var aIE, aIF, aIG, aIH, aII, aIJ, ed, aIK, aIL, aIM, vw, aIN, PA, aIO, aIP, aIQ int32
	var PB, aIR, PC, PD, PE, jG, aIS, PF, aIT, aIU, aIV, aIW, PG, PH, aIX, aIY int32
	var aIZ, PI, aI0, vx, aI1, aI2, PJ, hm, PK, vy, PL, aI3, aI4, aI5, aI6, ee int32
	var oe, aI7, PM, aI8, aI9, aJa, PN, aJb, PO, PP, PQ, aJc, aJd, aJe, vz, PR int32
	var aJf, PS, PT, aJg, aJh, aJi, aJj, aJk, aJl, fg, aJm, PU, aJn, PV, aJo, aJp int32
	var aJq, aJr, vA, vB, aJs, aJt, PW, aJu, fh, jH, aJv, aJw, PX, aJx, PY, of int32
	var PZ, P0, aJy, aJz, aJA, P1, aJB, P2, aJC, aJD, aJE, P3, vC, cl, bB, ef int32
	var aJF, hn, aJG, aJH, aJI, jI, jJ, vD, og, aJJ, vE, vF, aJK, aJL, P4, P5 int32
	var ho, vG, oh, P6, aJM, P7, P8, aJN, aJO, aJP, P9, oi, Qa, Qb, vH, vI int32
	var Qc, aJQ, vJ, Qd, vK, eg, aJR, aJS, aJT, aJU, aJV, aJW, aJX, aJY, Qe, Qf int32
	var be, aJZ, Qg, aJ0, aJ1, aJ2, jK, jL, vL, oj, aJ3, vM, vN, aJ4, aJ5, Qh int32
	var Qi, hp, vO, ok, Qj, aJ6, Qk, Ql, aJ7, aJ8, aJ9, Qm, ol, Qn, Qo, vP int32
	var vQ, Qp, aKa, vR, Qq, vS, eh, aKb, aKc, aKd, aKe, aKf, aKg, aKh, aKi, Qr int32
	var vT, fi, vU, ei, vV, aKj, Qs, aKk, ej, vW, vX, aKl, om, aKm, Qt, aKn int32
	var Qu, aKo, aKp, Qv, hq, aKq, Qw, vY, vZ, Qx, aKr, Qy, Qz, QA, QB, v0 int32
	var QC, QD, QE, jM, QF, fj, jN, jO, jP, on, oo, v1, fk, v2, QG, op int32
	var QH, hr, aKs, oq, aKt, aKu, aKv, aKw, v3, aKx, aKy, QI, QJ, QK, QL, aKz int32
	var aKA, or, QM, os, aKB, aKC, QN, QO, aKD, v4, aKE, aKF, aKG, jQ, aKH, ot int32
	var aKI, aKJ, aKK, v5, v6, QP, aKL, QQ, QR, QS, QT, QU, aKM, QV, ou, QW int32
	var QX, ov, ow, ox, jR, aKN, oy, aKO, aKP, aKQ, hs, aKR, oz, aKS, aKT, aKU int32
	var aKV, aKW, aKX, aKY, jS, v7, aKZ, QY, aK0, aK1, aK2, aK3, aK4, aK5, oA, v8 int32
	var oB, oC, aK6, aK7, QZ, aK8, Q0, aK9, aLa, Q1, aLb, aLc, aLd, Q2, aLe, aLf int32
	var aLg, Q3, aLh, aLi, aLj, aLk, oD, aLl, aLm, aLn, aLo, aLp, Q4, cY, aLq, oE int32
	var aLr, aLs, Q5, Q6, aLt, aLu, aLv, v9, aLw, aLx, aLy, Q7, Q8, wa, Q9, aLz int32
	var Ra, cZ, ds, aLA, aLB, fl, aLC, aLD, aLE, wb, aLF, aLG, wc, aLH, Rb, aLI int32
	var aLJ, aLK, oF, aLL, aLM, aLN, aLO, aLP, Rc, aLQ, Rd, ht, aLR, Re, aLS, aLT int32
	var wd, Rf, Rg, aLU, aLV, jT, aLW, aLX, aLY, Rh, Ri, aLZ, aL0, aL1, aL2, aL3 int32
	var aL4, aL5, aL6, aL7, we, Rj, aL8, aL9, cF, aMa, aMb, aMc, Rk, aMd, aMe, Rl int32
	var aMf, oG, Rm, aMg, aMh, aMi, aMj, a2, aMk, aMl, Rn, aMm, aMn, aMo, aMp, aMq int32
	var aMr, aMs, aMt, aMu, aMv, aMw, aMx, aMy, aMz, aMA, aMB, aMC, aMD, aME, aMF, aMG int32
	var aMH, aMI, aMJ, aMK, Ro, wf, wg, Rp, Rq, aML, wh, Rr, aMM, Rs, aMN, Rt int32
	var aMO, aMP, wi, Ru, Rv, aMQ, aMR, jU, aMS, aMT, Rw, aMU, aMV, aMW, aMX, aMY int32
	var Rx, hu, aMZ, jV, Ry, aM0, oH, wj, aM1, aM2, wk, Rz, RA, RB, aM3, RC int32
	var aM4, aM5, aM6, RD, RE, RF, aM7, aM8, aM9, RG, aNa, RH, RI, aNb, wl, aNc int32
	var RJ, aNd, aNe, cG, RK, aNf, aNg, cm, wm, aNh, aNi, wn, ek, aNj, aNk, RL int32
	var jW, aNl, aNm, aNn, aNo, aNp, dt, wo, aNq, aNr, wp, RM, RN, oI, wq, RO int32
	var aNs, RP, aNt, aNu, aNv, aNw, wr, RQ, aNx, RR, aNy, RS, aNz, RT, RU, aNA int32
	var jX, fm, oJ, RV, RW, aNB, ws, aNC, RX, RY, el, aND, aNE, aNF, aNG, RZ int32
	var aNH, aNI, aNJ, wt, aNK, aNL, aNM, R0, aNN, R1, aNO, hv, R2, R3, R4, aNP int32
	var aNQ, aNR, R5, R6, aNS, aNT, jY, aNU, R7, aNV, aNW, aNX, R8, aNY, aNZ, jZ int32
	var aN0, R9, Sa, aN1, Sb, wu, bf, aN2, Sc, aN3, Sd, Se, aN4, Sf, aN5, aN6 int32
	var aN7, aN8, aN9, Sg, aOa, aOb, aOc, aOd, Sh, Si, aOe, Sj, em, aOf, aOg, aOh int32
	var Sk, aOi, aOj, Sl, aOk, aOl, aM, aOm, aOn, aOo, aOp, wv, aOq, Sm, aOr, j0 int32
	var aOs, aOt, aOu, aOv, aOw, Sn, aOx, ww, aOy, aOz, aOA, aOB, wx, wy, aOC, aOD int32
	var So, aOE, aOF, aOG, oK, aOH, aOI, aOJ, aOK, aOL, Sp, aOM, oL, aON, aOO, aOP int32
	var aOQ, aOR, Sq, wz, aOS, aOT, Sr, aOU, aOV, aOW, aOX, aOY, aOZ, aO0, Ss, aO1 int32
	var aO2, aO3, aO4, aO5, aO6, St, Su, wA, aO7, aO8, aO9, aPa, en, aPb, bV, aPc int32
	var Sv, aPd, Sw, aPe, aPf, aPg, aPh, Sx, aPi, Sy, aPj, aPk, aPl, cn, aPm, wB int32
	var j1, aPn, aPo, Sz, aPp, fn, SA, aPq, aPr, wC, aPs, SB, wD, j2, SC, aPt int32
	var aPu, wE, aPv, wF, SD, SE, aPw, aPx, aPy, aPz, aPA, SF, aPB, aPC, oM, aPD int32
	var aPE, aPF, aPG, aPH, aPI, aPJ, SG, SH, oN, wG, SI, SJ, aPK, SK, aPL, SL int32
	var du, dv, aPM, aPN, fo, aPO, aPP, oO, wH, aPQ, SM, aPR, aPS, wI, oP, aPT int32
	var c0, aPU, aPV, aPW, aPX, aPY, aPZ, aP0, aP1, SN, aP2, aP3, SO, SP, aP4, aP5 int32
	var aP6, SQ, aP7, aP8, aP9, wJ, aQa, aQb, aQc, aQd, aQe, aQf, aQg, aQh, aQi, aQj int32
	var aQk, aQl, SR, wK, SS, aQm, ST, hw, aQn, aQo, aQp, aQq, SU, SV, aQr, aQs int32
	var aQt, SW, wL, aQu, SX, aQv, aQw, aQx, aQy, aQz, wM, wN, aQA, SY, aQB, aQC int32
	var aQD, aQE, aQF, SZ, S0, S1, aQG, aQH, oQ, aQI, aQJ, aQK, S2, oR, S3, aQL int32
	var aQM, S4, eo, aQN, wO, aQO, S5, aQP, aQQ, S6, aQR, aQS, S7, S8, oS, aQT int32
	var S9, wP, aQU, aQV, aQW, aQX, oT, wQ, aQY, aQZ, aQ0, aQ1, Ta, aQ2, Tb, aQ3 int32
	var Tc, Td, wR, aQ4, Te, Tf, aQ5, Tg, wS, aQ6, aQ7, aQ8, aQ9, oU, Th, Ti int32
	var aRa, Tj, aRb, aRc, aRd, aRe, aRf, aRg, aRh, aRi, aRj, Tk, aRk, aRl, aRm, aRn int32
	var aRo, aRp, Tl, j3, aRq, aRr, aRs, Tm, aRt, aRu, Tn, aRv, aRw, To, aRx, aRy int32
	var aRz, aRA, Tp, Tq, Tr, Ts, Tt, aRB, j4, ep, aRC, aRD, aRE, wT, aRF, aRG int32
	var Tu, aRH, fp, aRI, Tv, Tw, aRJ, aRK, aRL, aRM, aRN, Tx, c1, oV, aRO, wU int32
	var wV, wW, Ty, aRP, aRQ, aRR, aRS, Tz, TA, aRT, TB, aRU, TC, TD, TE, aRV int32
	var aRW, aRX, aRY, aRZ, aR0, TF, aR1, TG, aR2, TH, aR3, TI, TJ, aR4, wX, wY int32
	var TK, aR5, aR6, TL, aR7, TM, TN, TO, wZ, w0, TP, aR8, aR9, TQ, aSa, TR int32
	var aSb, w1, TS, w2, aSc, TT, aSd, aSe, aSf, aSg, TU, w3, TV, co, aSh, aSi int32
	var aSj, aSk, aSl, aSm, aSn, aSo, aSp, aSq, aSr, aSs, aSt, aSu, aSv, aSw, aSx, aSy int32
	var aSz, TW, aSA, aSB, aSC, TX, aSD, aSE, aSF, aSG, aSH, aSI, a9, aSJ, TY, aSK int32
	var TZ, aSL, j5, hx, T1, aSM, T2, aSN, aSO, aSP, w4, T3, w5, T4, aSQ, T5 int32
	var T6, w6, aSR, j6, aSS, fq, aST, w7, aSU, T7, w8, aSV, aSW, aSX, T8, T9 int32
	var aSY, aSZ, Ua, Ub, j7, aS0, oW, aS1, aS2, aS3, aS4, aS5, w9, oX, Uc, aS6 int32
	var fr, xa, Ud, aS7, aS8, oY, aS9, aTa, aTb, aTc, aTd, aTe, Ue, aTf, Uf, aTg int32
	var oZ, aTh, aTi, aTj, Ug, Uh, aTk, Ui, aTl, Uj, j8, aTm, aTn, o0, aTo, aTp int32
	var aTq, aTr, xb, o1, Uk, aTs, xc, aTt, o2, Ul, xd, aTu, aTv, Um, Un, aTw int32
	var Uo, Up, bW, j9, aH, dw, eq, aTx, aTy, xe, ka, o3, xf, Uq, aTz, aTA int32
	var Ur, aTB, aTC, xg, aTD, aTE, aTF, xh, xi, Us, Ut, Uu, bC, Uv, o4, Uw int32
	var Ux, kb, aTG, aTH, Uy, Uz, aTI, aTJ, aTK, aTL, aTM, aTN, UA, UB, aTO, aTP int32
	var ba, UC, aTQ, aTR, aTS, kc, kd, xj, o5, aTT, xk, xl, aTU, aTV, UD, UE int32
	var hy, xm, o6, UF, aTW, UG, UH, aTX, aTY, aTZ, UI, o7, UJ, UK, xn, xo int32
	var UL, aT0, xp, UM, xq, er, aT1, aT2, aT3, aT4, aT5, aT6, aT7, aT8, UN, xr int32
	var UO, c2, UP, a3, cH, cp, UQ, aT9, xs, xt, aUa, aUb, aUc, aUd, aUe, ke int32
	var kf, xu, o8, aUf, xv, xw, aUg, aUh, UR, US, hz, xx, o9, UT, aUi, UU int32
	var UV, aUj, aUk, aUl, UW, pa, UX, UY, xy, xz, UZ, aUm, xA, U0, xB, es int32
	var aUn, aUo, aUp, aUq, aUr, aUs, aUt, aUu, U1, U2, U3, xC, aUv, aUw, fs, ft int32
	var U4, U5, aUx, U6, aUy, fu, xD, U7, aUz, aUA, U8, aUB, U9, Va, Vb, aUC int32
	var Vc, Vd, aUD, aUE, aUF, aUG, Ve, xE, Vf, Vg, Vh, Vi, aP, aUH, Vj, xF int32
	var Vk, aUI, xG, aUJ, Vl, Vm, Vn, Vo, Vp, Vq, fv, Vr, xH, xI, xJ, xK int32
	var Vs, aUK, Vt, Vu, aUL, aUM, pb, Vv, Vw, Vx, xL, pc, pd, Vy, aUN, aUO int32
	var xM, Vz, VA, VB, VC, aUP, aUQ, aUR, xN, aUS, aUT, aUU, aUV, xO, xP, xQ int32
	var kg, pe, VD, VE, aN, pf, xR, VF, VG, xS, xT, VH, aUW, xU, aUX, VI int32
	var VJ, VK, VL, VM, VN, fw, VO, xV, xW, pg, aUY, VP, fx, xX, aUZ, aU0 int32
	var aU1, aU2, aU3, aU4, xY, kh, aU5, aU6, aU7, aU8, aU9, ph, aVa, c3, aVb, ki int32
	var aVc, aVd, aVe, aVf, aVg, aVh, aVi, aVj, aVk, aVl, W, aVm, aVn, aVo, xZ, aVp int32
	var aVq, aVr, aE, x0, aVs, aVt, aVu, aVv, aVw, aVx, aVy, aVz, aVA, VQ, aVB, VR int32
	var aVC, aVD, aVE, aVF, VS, VT, VU, aVG, VV, aVH, fy, VW, aVI, aVJ, aVK, aVL int32
	var aVM, aVN, VX, VY, aVO, VZ, aVP, aVQ, V0, aVR, a4, aVS, x1, aVT, aVU, V1 int32
	var aVV, aVW, aVX, aVY, aVZ, aV0, aV1, aV2, aV3, aV4, V2, aV5, V3, aV6, aV7, aV8 int32
	var aV9, V4, V5, V6, aWa, x2, aWb, V7, aWc, dx, V8, aWd, x3, aWe, aWf, aWg int32
	var fz, aWh, aWi, aWj, bN, kj, aWk, aWl, aWm, aWn, aWo, aWp, x4, kk, pi, aWq int32
	var aWr, aWs, aWt, aWu, aWv, aWw, aWx, aWy, aWz, aWA, aWB, aWC, x5, aWD, pj, aWE int32
	var V9, aWF, Wa, Wb, aWG, aWH, pk, Wc, aWI, aWJ, aWK, aWL, aWM, aWN, aWO, Wd int32
	var aWP, aF, We, aWQ, aWR, aWS, aWT, aWU, aWV, aWW, aWX, aWY, aWZ, Wf, aW0, Wg int32
	var aW1, aW2, aW3, aW4, Wh, Wi, Wj, aW5, x6, aW6, x7, Wk, aW7, aW8, aW9, aXa int32
	var pl, aXb, aXc, pm, kl, aXd, Wl, Wm, aXe, Wn, Wo, Wp, Wq, hA, Wr, pn int32
	var x8, aXf, x9, aXg, aXh, ya, aXi, yb, aXj, aXk, aXl, aXm, aXn, aXo, aXp, aXq int32
	var Y, Z, aa, ab, ac, ad, X, ae, af, ag, ah, ai, aj, ak, al, am int32
	var aXr, Ws, aXs, Wt, ca, cI, cb, aXt, Wu, aXu, aXv, aXw, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, at, au, av, ar int32
	var aw, ax, aXx, aXy, aXz, aXA, Wv, aXB, Ww, aXC, Wx, Wy, km, aXD, Wz, aXE int32
	var WA, yc, WB, WC, WD, WE, O, P, Q, R, S, T, c4, bg, yd, aR int32
	var WF, WG, WH, ye, po, aXF, WI, WJ, aXG, yf, fA, aXH, yg, aXI, kn, aXJ int32
	var aXK, fB, WK, WL, WM, aXL, aXM, aXN, WN, WO, yh, aXO, aXP, aXQ, aXR, aXS int32
	var WP, aXT, aXU, aXV, aXW, WQ, aXX, WR, aXY, WS, WT, ko, aXZ, WU, aX0, yi int32
	var aX1, WV, aX2, WW, aX3, aX4, aX5, yj, aX6, aX7 int32
	var yk, pp, j, WX, h, WY, aX8, aX9, aYa, aYb, aYc, aYd, aYe, aYf, aYg, aYh int64
	var aYi, aYj, aYk, aYl, aYm, aYn, aYo, aYp, aYq, WZ, aYr, aYs, aYt, pq, aYu, W0 int64
	var aYv, W1, aYw, cc, aYx, W2, aYy, bO, W3, kp, W4, W5, fC, aYz, W6, aYA int64
	var et, aYB, yl, aYC, W7, W8, aYD, aYE, W9, aYF, Xa, aYG, Xb, Xc, aYH, aYI int64
	var ym, kq, aYJ, aYK, Xd, dy, aYL, Xe, aYM, aYN, aYO, aYP, Xf, Xg, aYQ, c5 int64
	var Xh, aYR, Xi, Xj, dz, aYS, Xk, aYT, aYU, aYV, aYW, Xl, Xm, aYX, c6, Xn int64
	var aYY, Xo, Xp, aYZ, Xq, aY0, aY1, aY2, aY3, Xr, aY4, Xs, Xt, Xu, Xv, Xw int64
	var kr, aY5, aY6, pr, aY7, Xx, ps, aY8, Xy, Xz, XA, XB, XC, aS, aY, aZ int64
	var aY9, aZa, aZb, aZc, XD, XE, XF, XG, XH, aZd, XI, yn, XJ, XK, XL, XM int64
	var XN, XO, aZe, aZf, aZg, hB, ks, kt, ku, kv, kw, yo, pt, XP, yp, XQ int64
	var pu, aZh, XR, aZi, pv, pw, px, py, pz, hC, hD, hE, hF, hG, bD, bE int64
	var bF, bG, bH, kx, ky, aZj, XS, XT, XU, yq, yr, ys, XV, XW, XX, XY int64
	var aZk, aZl, XZ, aZm, fD, aZn, X0, aZo, eu, aZp, aZq, aZr, aZs, aZt, aZu, aZv int64
	var X1, aZw, aZx, aZy, aZz, aZA, aZB, X2, aZC, aZD, aZE, X3, X4, X5, X6, X7 int64
	var X8, X9, Ya, Yb, aZF, Yc, Yd, Ye, Yf, aZG, Yg, aZH, pA, aZI, aZJ, Yh int64
	var aZK, yt, aZL, aZM, Yi, aZN, aZO, Yj, yu, Yk, Yl, Ym, Yn, Yo, aZP, ev int64
	var Yp, yv, Yq, Yr, Ys, Yt, Yu, aZQ, ew, aZR, aZS, aZT, aZU, aZV, aZW, aZX int64
	var aZY, aZZ, aZ0, aZ1, aZ2, aZ3, aZ4, aZ5, aZ6, aZ7, aZ8, aZ9, a0a, a0b, yw, Yv int64
	var a0c, a0d, a0e, a0f, kz, Yw, yx, Yx, Yy, Yz, YA, YB, a0g, ex, YC, YD int64
	var YE, YF, YG, a0h, a0i, yy, YH, pB, YI, yz, yA, a0j, a0k, YJ, YK, YL int64
	var YM, YN, YO, YP, YQ, YR, YS, YT, YU, YV, YW, fE, fF, yB, YX, a0l int64
	var pC, a0m, a0n, a0o, yC, YY, YZ, a0p, Y0, yD, ey, yE, Y1, pD, yF, Y2 int64
	var yG, Y3, yH, yI, a0q, a0r, a0s, a0t, Y4, Y5, a0u, a0v, a0w, a0x, a0y, bX int64
	var dA, yJ, Y6, yK, Y7, Y8, a0z, yL, a0A, yM, Y9, a0B, a0C, fG, yN, Za int64
	var Zb, Zc, a0D, a0E, yO, Zd, Ze, a0F, a0G, Zf, a0H, a0I, a0J, yP, a0K, pE int64
	var a0L, Zg, a0M, Zh, a0N, cJ, Zi, Zj, Zk, a0O, a0P, fH, Zl, a0Q, a0R, a0S int64
	var a0T, a0U, a0V, a0W, a0X, a0Y, a0Z, yQ, Zm, a00, pF, a01, a02, a03, yR, Zn int64
	var Zo, a04, Zp, yS, yT, Zq, pG, a05, Zr, yU, a06, Zs, cq, bP, kA, kB int64
	var Zt, Zu, yV, yW, Zv, Zw, Zx, cr, bY, Zy, Zz, ZA, ZB, bZ, yX, ZC int64
	var a07, yY, ZD, ez, ZE, ZF, ZG, ZH, ZI, ZJ, ZK, a08, dB, yZ, ZL, ZM int64
	var ZN, y0, ZO, ZP, ZQ, ZR, ZS, a09, eA, kC, a1a, ZT, a1b, ZU, y1, ZV int64
	var ZW, ZX, ZY, ZZ, a1c, eB, Z0, pH, a1d, a1e, a1f, a1g, a1h, a1i, a1j, a1k int64
	var a1l, a1m, a1n, a1o, a1p, a1q, a1r, a1s, a1t, a1u, a1v, a1w, a1x, a1y, a1z, a1A int64
	var a1B, y2, Z1, a1C, a1D, a1E, a1F, a1G, a1H, a1I, a1J, a1K, a1L, a1M, a1N, a1O int64
	var a1P, a1Q, a1R, a1S, a1T, a1U, a1V, a1W, y3, Z2, Z3, pI, a1X, a1Y, Z4, a1Z int64
	var a10, Z5, a11, a12, a13, a14, a15, a16, a17, a18, a19, a2a, a2b, a2c, a2d, a2e int64
	var a2f, a2g, a2h, a2i, a2j, a2k, a2l, y4, Z6, aO, dC, eC, a2m, a2n, a2o, Z7 int64
	var Z8, a2p, a2q, Z9, a2r, y5, fI, aaa, aab, a2s, a2t, aac, a2u, a2v, y6, fJ int64
	var aad, a2w, a2x, y7, hH, aae, a2y, a2z, an, ao, kD, a2A, L, N, ay, az int64
	var aaf, aag, U, V, aah, y8, hI, a2B, a2C, y9 int64
	var za, zb, zc, kE, a2D, a2E, pJ, a2F, a2G, zd, a2H, a2I, ze, a2J, a2K, zf float64
	var a2L, a2M, zg, zh, a2N, a2O, zi, a2P, a2Q, aai, zj, zk, zl, zm, zn, kF float64
	var zo, fK, aaj, zp, a2R, a2S, eD, a2T, a2U, fL, zq, zr, hJ, aak float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aco, adh, ad9, aeg, aeh, aeq, aeP, aeU, ahg, ahl, ajG, akd, akK, ak7, am4, aqm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aqo, aqE, aqG, atb, ate, atx, atz, at1, auq, aut, auH, auL, auS, auW, avh, av4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = awe, ayS, azp, azr, azz, azB, azR, azV, aFY, aF0, aGA, aGY, aHl, aHn, aME, aMG
	_, _, _, _, _, _ = aNo, aSt, aSv, aWu, aWw, aXR
	kG = 0
	yk = 0
	aal = m.G0
	dD = aal - 736
	m.G0 = dD
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(dD)+512)) = kG
	aam = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aan = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+80)))
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if kH == kG {
		goto v
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if hK <= 0 {
		goto v
	}
	pK = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	if kH&1 == 0 {
		goto bL
	}
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+4))
	if pL == 0 {
		goto bL
	}
	aao = *(*int32)(unsafe.Add(a, uint32(pL)+4))
	aap = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(aao)+4)) = aap
bL:
	if uint32(hK) < 3 {
		goto v
	}
	zs = 2
	if hK != 3 {
		goto fh
	}
	pO = zs
fi:
	if int32(uint32(kH)>>(uint(pO)%32))&1 == 0 {
		goto v
	}
	pP = *(*int32)(unsafe.Add(a, uint32(pK+pO<<4)+4))
	if pP == 0 {
		goto v
	}
	aau = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	aav = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(aau)+4)) = aav
v:
	aaw = *(*int32)(unsafe.Add(a, uint32(cK)+380))
	if aaw != 0 {
		goto fj
	}
	pp = -1
fk:
	aaz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aaz == 7 {
		goto fl
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kK
	*(*int32)(unsafe.Add(a, uint32(cK)+464)) = kK
	aaA = *(*int32)(unsafe.Add(a, uint32(cK)+304))
	if aaA != 0 {
		goto fm
	}
	aaB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = l0
	c = dD
	d = fM + aaB*20
	e = cK
	k = aam
	l = aan
	g = fM
	n = l0 + 124
	u = kG
	i = kK
	t = kG
	o = dD + 648
	p = dD + 692
	q = dD + 540
	r = l0 + 164
	s = l0 + 232
	j = pp
	WX = yk
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = WX + 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aT {
	case 0:
		goto fo
	case 1:
		goto fp
	case 2:
		goto fq
	default:
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
	case 4:
		goto fr
	case 5:
		goto fs
	case 6:
		goto ft
	case 7:
		goto fu
	case 8, 188:
		goto fv
	case 9:
		goto w
	case 10:
		goto fw
	case 11:
		goto fx
	case 12:
		goto fy
	case 13:
		goto fz
	case 14:
		goto fA
	case 15:
		goto fB
	case 16:
		goto fC
	case 17:
		goto fD
	case 18:
		goto fE
	case 19:
		goto fF
	case 20:
		goto fG
	case 21, 22, 23, 24:
		goto fH
	case 25:
		goto fI
	case 26, 27, 28:
		goto bM
	case 29:
		goto fJ
	case 30:
		goto fK
	case 31, 139:
		goto fL
	case 32:
		goto fM
	case 33, 34:
		goto fN
	case 35:
		goto bN
	case 36:
		goto fO
	case 37:
		goto fP
	case 38:
		goto fQ
	case 39:
		goto fR
	case 40, 41, 42, 45:
		goto fS
	case 43, 44:
		goto fT
	case 46:
		goto fU
	case 47:
		goto fV
	case 48:
		goto fW
	case 49:
		goto fX
	case 50:
		goto fY
	case 51:
		goto fZ
	case 52:
		goto f0
	case 53, 54, 55, 56, 57, 58:
		goto f1
	case 59:
		goto f2
	case 60:
		goto f3
	case 61:
		goto f4
	case 62:
		goto f5
	case 63:
		goto f6
	case 64:
		goto f7
	case 65:
		goto f8
	case 66, 67:
		goto f9
	case 68:
		goto ga
	case 69:
		goto gb
	case 70:
		goto gc
	case 71:
		goto bO
	case 72:
		goto gd
	case 73:
		goto ge
	case 74:
		goto bP
	case 75, 76:
		goto gf
	case 77:
		goto gg
	case 78:
		goto gh
	case 79:
		goto gi
	case 80:
		goto gj
	case 81:
		goto gk
	case 82:
		goto gl
	case 83:
		goto gm
	case 84:
		goto gn
	case 85:
		goto gp
	case 86:
		goto gq
	case 87:
		goto gr
	case 88:
		goto gs
	case 89:
		goto gt
	case 91:
		goto gu
	case 92:
		goto gv
	case 93:
		goto gw
	case 95:
		goto gx
	case 96:
		goto gy
	case 97:
		goto gz
	case 98:
		goto gA
	case 99:
		goto gB
	case 100:
		goto gC
	case 101:
		goto gD
	case 102:
		goto gE
	case 103, 104, 105, 106:
		goto gF
	case 107, 108, 109, 110, 111:
		goto gG
	case 112:
		goto gH
	case 113, 114:
		goto aF
	case 115:
		goto gI
	case 116:
		goto gJ
	case 117, 119:
		goto gK
	case 118:
		goto gL
	case 120:
		goto gM
	case 121:
		goto gN
	case 122:
		goto gO
	case 123:
		goto gP
	case 125:
		goto gQ
	case 126:
		goto gR
	case 127:
		goto gS
	case 128:
		goto gT
	case 129:
		goto gU
	case 130:
		goto gV
	case 131:
		goto gW
	case 132:
		goto gX
	case 133:
		goto gY
	case 134:
		goto gZ
	case 135:
		goto g0
	case 136:
		goto g1
	case 137:
		goto g2
	case 138:
		goto g3
	case 140:
		goto g4
	case 141:
		goto g5
	case 142:
		goto g6
	case 143, 144:
		goto g7
	case 145:
		goto g8
	case 146:
		goto g9
	case 147:
		goto ha
	case 148:
		goto hb
	case 149:
		goto hc
	case 150:
		goto hd
	case 151:
		goto he
	case 152:
		goto hf
	case 153:
		goto hg
	case 154:
		goto hh
	case 155:
		goto hi
	case 156:
		goto hj
	case 157:
		goto hk
	case 158:
		goto hl
	case 159:
		goto hm
	case 160:
		goto hn
	case 161:
		goto ho
	case 162:
		goto hp
	case 163:
		goto hq
	case 164:
		goto hr
	case 165, 166:
		goto hs
	case 167:
		goto ht
	case 168, 169:
		goto hu
	case 170:
		goto hv
	case 171:
		goto hw
	case 172:
		goto hx
	case 173:
		goto hy
	case 174:
		goto hz
	case 175:
		goto hA
	case 176:
		goto hB
	case 177:
		goto hC
	case 178:
		goto hD
	case 179:
		goto hE
	case 180:
		goto hF
	case 181:
		goto hG
	case 182:
		goto hH
	case 183:
		goto hI
	case 184:
		goto hJ
	case 185:
		goto hK
	case 186:
		goto hL
	case 187:
		goto hM
	}
b:
	f = v
	c = w
	d = x + 20
	e = y
	k = z
	l = A
	g = B
	n = C
	u = D
	i = E
	t = F
	o = G
	p = H
	q = I
	r = J
	s = K
	j = L
	WX = N
	goto fn
fh:
	kI = pK + 52
	kJ = zs
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zt = int32(uint32(kH) >> (uint(kJ) % 32))
	if zt&1 == 0 {
		goto bQ
	}
	pM = *(*int32)(unsafe.Add(a, uint32(kI-16)))
	if pM == 0 {
		goto bQ
	}
	aaq = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	aar = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(aaq)+4)) = aar
bQ:
	if zt&2 == 0 {
		goto bR
	}
	pN = *(*int32)(unsafe.Add(a, uint32(kI)))
	if pN == 0 {
		goto bR
	}
	aas = *(*int32)(unsafe.Add(a, uint32(pN)+4))
	aat = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(aas)+4)) = aat
bR:
	zu = 2
	zv = kJ + zu
	if kJ-zu != hK&2147483646-4 {
		kI = kI + 32
		kJ = zv
		goto hN
	}
	if hK&1 == 0 {
		goto v
	}
	pO = zv
	goto fi
fj:
	zw = *(*int32)(unsafe.Add(a, uint32(cK)+388))
	aax = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aay = base.I32_rem_u_s(aax, zw)
	pp = base.I64_extend_i32_u(zw - aay)
	goto fk
bS:
	ye = WH
	po = WG
	hI = aah
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ye == 0 {
		goto hO
	}
	if uint64(y8) < uint64(hI) {
		goto bU
	}
	WW = *(*int32)(unsafe.Add(a, uint32(aR)+380))
	if WW == 0 {
		goto bU
	}
	a2C = int64(*(*uint32)(unsafe.Add(a, uint32(aR)+388)))
	aX3 = *(*int32)(unsafe.Add(a, uint32(aR)+384))
	m.StepsLeft = b - 1
	aX4 = m.T0[WW].(func(*base.Module, int32) int32)(m, aX3)
	a = m.M
	b = m.StepsLeft
	aX5 = m.ExcPending
	if aX5 != 0 {
		goto a
	}
	if aX4 != 0 {
		goto hP
	}
	yj = po
	y9 = hI + a2C
bV:
	ye = 1
	po = yj
	hI = y9
	goto bT
c:
	c4 = O
	bg = P
	yd = Q
	aR = R
	WF = S
	WG = T
	aah = U
	y8 = V
	WH = 0
	goto bS
bW:
	*(*int32)(unsafe.Add(a, uint32(yc)+512)) = 9
	O = WA
	P = yc
	Q = WB
	R = WC
	S = WD
	T = WE
	U = aaf
	V = aag
	goto c
e:
	aXx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+83)))
	if aXx != 0 {
		goto Z
	}
	aXy = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+84)))
	if aXy != 0 {
		goto Z
	}
	aXz = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+83)) = uint8(aXz)
	aXA = *(*int32)(unsafe.Add(a, uint32(ar)+220))
	if 0 < aXA {
		goto hQ
	}
hR:
	Wv = 0
	*(*uint16)(unsafe.Add(a, uint32(ar)+316)) = uint16(Wv)
	aXB = *(*int32)(unsafe.Add(a, uint32(ar)+312))
	*(*int32)(unsafe.Add(a, uint32(ar)+312)) = aXB + 1
	Ww = *(*int32)(unsafe.Add(a, uint32(ar)+280))
	if Ww == Wv {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn16295(m, Ww, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	aXC = m.ExcPending
	if aXC != 0 {
		goto a
	}
	Wx = *(*int32)(unsafe.Add(a, uint32(ar)+280))
	*(*int32)(unsafe.Add(a, uint32(Wx)+12)) = 7
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+164))
	if Wy == 0 {
		goto Z
	}
	km = Wy
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(km)+12)) = 7
	aXD = *(*int32)(unsafe.Add(a, uint32(km)+40))
	*(*int32)(unsafe.Add(a, uint32(km)+40)) = aXD + 1
	Wz = *(*int32)(unsafe.Add(a, uint32(km)+164))
	if Wz != 0 {
		km = Wz
		goto hS
	}
Z:
	m.StepsLeft = b - 1
	Fn16297(m, at, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	aXE = m.ExcPending
	if aXE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+512)) = 7
	O = at
	P = au
	Q = av
	R = ar
	S = aw
	T = ax
	U = ay
	V = az
	goto c
fl:
	at = l0
	au = dD
	av = fM
	ar = cK
	aw = fM
	ax = 0
	ay = pp
	az = yk
	goto e
fm:
	WA = l0
	yc = dD
	WB = fM
	WC = cK
	WD = fM
	WE = kK
	aaf = pp
	aag = yk
	goto bW
i:
	aXt = *(*int32)(unsafe.Add(a, uint32(e)+304))
	if aXt != 0 {
		WA = f
		yc = c
		WB = ca
		WC = e
		WD = cb
		WE = i
		aaf = j
		aag = h
		goto bW
	}
	kD = j
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(h) < uint64(kD) {
		v = f
		w = c
		x = ca
		y = e
		z = cI
		A = l
		B = cb
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = kD
		N = h
		goto b
	}
	Wu = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if Wu == 0 {
		v = f
		w = c
		x = ca
		y = e
		z = cI
		A = l
		B = cb
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = kD
		N = h
		goto b
	}
	a2A = int64(*(*uint32)(unsafe.Add(a, uint32(e)+388)))
	aXu = *(*int32)(unsafe.Add(a, uint32(e)+384))
	m.StepsLeft = b - 1
	aXv = m.T0[Wu].(func(*base.Module, int32) int32)(m, aXu)
	a = m.M
	b = m.StepsLeft
	aXw = m.ExcPending
	if aXw != 0 {
		goto a
	}
	if aXv == 0 {
		kD = kD + a2A
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 9
	O = f
	P = c
	Q = ca
	R = e
	S = cb
	T = i
	U = -1
	V = h
	goto c
w:
	aXs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Wt = 20
	ca = g + aXs*Wt - Wt
	cI = k
	cb = g
	goto i
d:
	aXr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	Ws = 20
	v = Y
	w = Z
	x = X + aXr*Ws - Ws
	y = ab
	z = ac
	A = ad
	B = X
	C = ae
	D = af
	E = ag
	F = ah
	G = ai
	H = aj
	I = ak
	J = al
	K = am
	L = an
	N = ao
	goto b
aG:
	a2z = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c8))) = a2z
	aXp = int32(*(*uint16)(unsafe.Add(a, uint32(c8)+16)))
	aXq = aXp&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(c8)+16)) = uint16(aXq)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
x:
	aXm = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+17)))
	if aXm&144 != 0 {
		goto hU
	}
	aXo = 1
	*(*uint16)(unsafe.Add(a, uint32(c8)+16)) = uint16(aXo)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
y:
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+16)))
	if x8&8 != 0 {
		goto hV
	}
	if x8&36 != 0 {
		goto hW
	}
	if x8&18 == 0 {
		eD = float64(0)
		goto aH
	}
	m.StepsLeft = b - 1
	a2S = Fn16250(m, cd)
	a = m.M
	b = m.StepsLeft
	aXf = m.ExcPending
	if aXf != 0 {
		goto a
	}
	eD = a2S
aH:
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+16)))
	if x9&8 != 0 {
		goto hX
	}
	if x9&36 != 0 {
		goto hY
	}
	if x9&18 == 0 {
		fL = float64(0)
		goto aI
	}
	m.StepsLeft = b - 1
	a2U = Fn16250(m, b2)
	a = m.M
	b = m.StepsLeft
	aXg = m.ExcPending
	if aXg != 0 {
		goto a
	}
	fL = a2U
aI:
	aXh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aXh - 107 {
	case 0:
		goto hZ
	case 1:
		goto h0
	case 2:
		goto h1
	case 3:
		goto h2
	default:
	}
	aac = 0
	ya = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+16)))
	if ya&36 != 0 {
		goto h3
	}
	if ya&8 != 0 {
		goto h4
	}
	if ya&18 == 0 {
		y6 = aac
		goto bX
	}
	aXi = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if aXi == 0 {
		y6 = aac
		goto bX
	}
	m.StepsLeft = b - 1
	a2v = Fn16249(m, cd)
	a = m.M
	b = m.StepsLeft
	y6 = a2v
bX:
	fJ = y6
aa:
	aad = 0
	yb = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+16)))
	if yb&36 != 0 {
		goto h5
	}
	if yb&8 != 0 {
		goto h6
	}
	if yb&18 == 0 {
		y7 = aad
		goto bY
	}
	aXj = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if aXj == 0 {
		y7 = aad
		goto bY
	}
	m.StepsLeft = b - 1
	a2x = Fn16249(m, b2)
	a = m.M
	b = m.StepsLeft
	y7 = a2x
bY:
	hH = y7
ab:
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = hH
	if fJ == 0 {
		goto x
	}
	if fJ == -1 {
		goto h7
	}
	aae = fJ
h8:
	a2y = base.I64_rem_s(hH, aae)
	aak = base.F64_convert_i64_s(a2y)
h9:
	*(*float64)(unsafe.Add(a, uint32(c8))) = aak
	aXk = int32(*(*uint16)(unsafe.Add(a, uint32(c8)+16)))
	aXl = aXk&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(c8)+16)) = uint16(aXl)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
bZ:
	aO = *(*int64)(unsafe.Add(a, uint32(cd)))
	dC = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = dC
	switch Wn&255 - 107 {
	case 0:
		goto ia
	case 1:
		goto ib
	case 2:
		goto ic
	case 3:
		goto id
	default:
	}
	if aO == 0 {
		goto x
	}
	if aO == -1 {
		goto ie
	}
	Z9 = aO
ig:
	a2r = base.I64_rem_s(dC, Z9)
	y5 = a2r
b0:
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = y5
	goto aG
Q:
	Wl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < Wl {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 101354
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8557890
	m.StepsLeft = b - 1
	Fn16233(m, 11, 8777808, c+112)
	a = m.M
	b = m.StepsLeft
	aXe = m.ExcPending
	if aXe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 11
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
p:
	m.StepsLeft = b - 1
	Fn16297(m, f, 8632157, 0)
	a = m.M
	b = m.StepsLeft
	aXd = m.ExcPending
	if aXd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 18
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
b1:
	aVl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = k + aVl*40
	aVm = int32(*(*uint8)(unsafe.Add(a, uint32(W)+17)))
	if aVm&144 != 0 {
		goto ii
	}
ij:
	aVo = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	xZ = ct + dc<<2
	aVp = *(*int32)(unsafe.Add(a, uint32(xZ)+4))
	if uint32(aVp) <= uint32(aVo) {
		goto ik
	}
	*(*uint8)(unsafe.Add(a, uint32(W)+18)) = uint8(l)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+640))
	aVS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	x1 = aVS & 192
	if x1 != 0 {
		goto il
	}
im:
	if 127 < uint32(a4) {
		goto b2
	}
in:
	aVT = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[4]))))
	if aVT != 0 {
		goto b2
	}
b3:
	aVU = 12229872
	switch a4 {
	case 0, 11:
		goto io
	case 1:
		goto ip
	case 2:
		goto iq
	case 3:
		goto ir
	case 4:
		goto is
	case 5:
		goto it
	case 6:
		goto iu
	case 7:
		goto iv
	case 8, 9:
		goto iw
	case 10:
		goto ix
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aVU
	x2 = 1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = int32(uint32(a4-12) >> (uint(x2) % 32))
	aWb = int32(*(*uint16)(unsafe.Add(a, uint32(a4&x2<<(uint(x2)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aWb)
j:
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ac:
	if uint32(dc) < uint32(ph&65535) {
		goto b1
	}
	aVa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c3 = k + aVa*40
	aVb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aVb == 245 {
		goto iy
	}
	aVi = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+17)))
	if aVi&144 != 0 {
		goto iz
	}
	aVk = 1
	*(*uint16)(unsafe.Add(a, uint32(c3)+16)) = uint16(aVk)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
aJ:
	*(*uint16)(unsafe.Add(a, uint32(ap)+54)) = uint16(kh)
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = xY - kg
	aU5 = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	if aU5 != 0 {
		ph = kh
		goto ac
	}
	aU6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+545)))
	if aU6&144 == 0 {
		goto iA
	}
iB:
	m.StepsLeft = b - 1
	Fn16353(m, c+528)
	a = m.M
	b = m.StepsLeft
	aU8 = m.ExcPending
	if aU8 != 0 {
		goto a
	}
	aU9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+54)))
	ph = aU9
	goto ac
iC:
	aU4 = *(*int32)(unsafe.Add(a, uint32(ap+dc<<2)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = aU4
	goto b1
iD:
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 0
	ph = pb
	goto ac
aK:
	pe = xP + kg
	VD = xQ & 65535
	VE = VD << 2
	a1a = int64(*(*uint32)(unsafe.Add(a, uint32(ct+VE))))
	aN = xO + kg
	pf = VE
	xR = VD
	ZT = a1a
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VF = pf + (ap + 84)
	VG = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	xS = VG & 255
	*(*int32)(unsafe.Add(a, uint32(VF))) = xS
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = xS
	if 0 <= VG {
		goto iF
	}
	xT = int32(*(*int8)(unsafe.Add(a, uint32(aN)+1)))
	VH = xT & 255
	if 0 <= xT {
		goto iG
	}
	xU = int32(*(*int8)(unsafe.Add(a, uint32(aN)+2)))
	if 0 <= xU {
		goto iH
	}
	VI = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	ZU = base.I64_extend_i32_u(VI) & 255
	if 0 <= VI {
		eB = ZU
		fw = aN
		goto z
	}
	VJ = int32(*(*int8)(unsafe.Add(a, uint32(aN)+3)))
	y1 = 255
	ZV = base.I64_extend_i32_u(VJ)&y1 ^ (base.I64_extend_i32_u(xT)&y1<<14 ^ base.I64_extend_i32_u(xU)&y1<<7 ^ ZU<<21) ^ 270548992
	if 0 <= VJ {
		eB = ZV
		fw = aN + 3
		goto z
	}
	VK = int32(*(*int8)(unsafe.Add(a, uint32(aN)+4)))
	ZW = base.I64_extend_i32_u(VK)&255 ^ ZV<<7 ^ 16384
	if 0 <= VK {
		eB = ZW
		fw = aN + 4
		goto z
	}
	VL = int32(*(*int8)(unsafe.Add(a, uint32(aN)+5)))
	ZX = base.I64_extend_i32_u(VL)&255 ^ ZW<<7 ^ 16384
	if 0 <= VL {
		eB = ZX
		fw = aN + 5
		goto z
	}
	VM = int32(*(*int8)(unsafe.Add(a, uint32(aN)+6)))
	ZY = base.I64_extend_i32_u(VM)&255 ^ ZX<<7 ^ 16384
	if 0 <= VM {
		eB = ZY
		fw = aN + 6
		goto z
	}
	VN = int32(*(*int8)(unsafe.Add(a, uint32(aN)+7)))
	ZZ = base.I64_extend_i32_u(VN)&255 ^ ZY<<7 ^ 16384
	if 0 <= VN {
		eB = ZZ
		fw = aN + 7
		goto z
	}
	a1c = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	eB = a1c | ZZ<<8 ^ 32768
	fw = aN + 8
z:
	if 4294967296 <= uint64(eB) {
		goto iI
	}
	VO = base.I32_wrap_i64(eB)
iJ:
	xV = VO
	xW = fw - aN + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(c+640))) = xV
	pg = *(*int32)(unsafe.Add(a, uint32(c)+640))
	*(*int32)(unsafe.Add(a, uint32(VF))) = pg
	if 128 <= uint32(pg) {
		goto iK
	}
	aUY = int32(*(*uint8)(unsafe.Add(a, uint32(pg)+uint32(_consts[4]))))
	VP = aUY
iL:
	Z0 = base.I64_extend_i32_u(VP)
	fx = aN + xW&255
iM:
	pH = ZT + Z0
	*(*uint32)(unsafe.Add(a, uint32(pf+ct+4))) = uint32(pH)
	xX = xR + 1
	if uint32(xR) < uint32(dc) {
		goto iN
	}
iO:
	if uint32(pe) <= uint32(fx) {
		goto iP
	}
	a1e = int64(*(*uint32)(unsafe.Add(a, uint32(ap)+72)))
	if uint64(pH) <= uint64(a1e) {
		xY = fx
		kh = xX
		goto aJ
	}
b5:
	aUZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if aUZ == 0 {
		goto iQ
	}
	aU0 = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	if aU0 != 0 {
		goto Q
	}
	aU1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+545)))
	if aU1&144 == 0 {
		goto iR
	}
iS:
	m.StepsLeft = b - 1
	Fn16353(m, c+528)
	a = m.M
	b = m.StepsLeft
	aU3 = m.ExcPending
	if aU3 != 0 {
		goto a
	}
	goto Q
b6:
	if uint32(dc) < uint32(pb&65535) {
		goto iC
	}
	Vv = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	Vw = *(*int32)(unsafe.Add(a, uint32(ct)))
	if uint32(Vw) <= uint32(Vv) {
		goto iD
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	if Vx != 0 {
		xO = Vv
		xP = Vw
		xQ = pb
		kg = Vx
		goto aK
	}
	kC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = kC
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = kC
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = kC
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = kC
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = kC
	xL = *(*int32)(unsafe.Add(a, uint32(ct)))
	pc = c + 528
	pd = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	Vy = *(*int32)(unsafe.Add(a, uint32(pd)+40))
	*(*int32)(unsafe.Add(a, uint32(pc)+8)) = Vy
	aUN = *(*int32)(unsafe.Add(a, uint32(pd)+116))
	aUO = *(*int32)(unsafe.Add(a, uint32(aUN)+60))
	xM = aUO - Vy
	Vz = 0
	if Vz < xM {
		goto iT
	}
	VA = Vz
iU:
	VB = int32(*(*uint16)(unsafe.Add(a, uint32(pd)+48)))
	if xM < VB {
		goto iV
	}
	VC = VB
iW:
	if uint32(xL) <= uint32(VC) {
		goto iX
	}
	m.StepsLeft = b - 1
	aUQ = Fn16376(m, pd, 0, xL, pc)
	a = m.M
	b = m.StepsLeft
	aUR = m.ExcPending
	if aUR != 0 {
		goto a
	}
	xN = aUQ
iY:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = xN
	if xN != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aUS = *(*int32)(unsafe.Add(a, uint32(ct)))
	aUT = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	aUU = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+54)))
	aUV = *(*int32)(unsafe.Add(a, uint32(c)+536))
	xO = aUT
	xP = aUS
	xQ = aUU
	kg = aUV
	goto aK
b7:
	*(*int32)(unsafe.Add(a, uint32(ap)+68)) = aP
	aUH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = aUH
	Vj = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Vj & 255
	if Vj < 0 {
		goto iZ
	}
	xJ = 1
i0:
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = xJ
	xK = 0
	*(*uint16)(unsafe.Add(a, uint32(ap)+54)) = uint16(xK)
	Vs = *(*int32)(unsafe.Add(a, uint32(ct)))
	aUK = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	if uint32(aUK) < uint32(Vs) {
		goto i1
	}
	aUM = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	xO = xJ
	xP = Vs
	xQ = xK
	kg = aUM
	goto aK
b8:
	m.StepsLeft = b - 1
	Fn16375(m, fT)
	a = m.M
	b = m.StepsLeft
	aUD = m.ExcPending
	if aUD != 0 {
		goto a
	}
	aUE = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	*(*int32)(unsafe.Add(a, uint32(ap)+72)) = aUE
	aUF = *(*int32)(unsafe.Add(a, uint32(fT)+116))
	aUG = *(*int32)(unsafe.Add(a, uint32(aUF)+60))
	Ve = *(*int32)(unsafe.Add(a, uint32(fT)+40))
	xE = aUG - Ve
	Vf = 0
	if Vf < xE {
		goto i2
	}
	Vg = Vf
i3:
	Vh = int32(*(*uint16)(unsafe.Add(a, uint32(fT)+48)))
	if xE < Vh {
		goto i4
	}
	Vi = Vh
i5:
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = Vi
	aP = Ve
	goto b7
gz:
	aUx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aUy = int32(*(*uint8)(unsafe.Add(a, uint32(U6))))
	fu = k + aUx*40
	xD = U6
	U7 = aUy
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16566(m, fu, base.I32_extend8_s(U7), l)
	a = m.M
	b = m.StepsLeft
	aUz = m.ExcPending
	if aUz != 0 {
		goto a
	}
	aUA = int32(*(*uint8)(unsafe.Add(a, uint32(xD))))
	if aUA != 69 {
		goto b9
	}
	U8 = int32(*(*uint16)(unsafe.Add(a, uint32(fu+16))))
	if U8&4 == 0 {
		goto b9
	}
	aUB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	U9 = 0
	ZM = *(*int64)(unsafe.Add(a, uint32(fu)))
	if base.B2i32(aUB == U9)|base.B2i32(281474976710656 <= uint64(ZM+140737488355328)) == U9 {
		goto i7
	}
	*(*float64)(unsafe.Add(a, uint32(fu))) = base.F64_convert_i64_s(ZM)
	Va = 8
	Vb = 65521
i8:
	aUC = Vb&U8 | Va
	*(*uint16)(unsafe.Add(a, uint32(fu+16))) = uint16(aUC)
b9:
	Vc = xD + 1
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(Vc))))
	if Vd != 0 {
		fu = fu + 40
		xD = Vc
		U7 = Vd
		goto i6
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gA:
	aTr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xb = 40
	o1 = k + aTr*xb
	Uk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aTs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	xc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if xc != 0 {
		goto i9
	}
ja:
	bW = aTs*xb + k
	Zs = 0
	j9 = 0
	aH = o1 + Uk*xb - 40
	cq = Zs
	bP = Zs
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+16)))
	if dw&1 != 0 {
		goto jc
	}
	if dw&36 != 0 {
		goto jd
	}
	if dw&8 != 0 {
		goto je
	}
	xe = 1
	ka = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Zu = base.I64_extend_i32_u(int32(uint32(dw)>>(uint(xe)%32))&xe | ka<<(uint(xe)%32) + 12)
	if dw&1024 != 0 {
		goto jf
	}
	Us = ka
	yW = Zu
	Zv = bP
jg:
	Ut = j9
	Zw = yW
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uu = Ut + 1
	Zx = int64(uint64(Zw) >> 7)
	if Zx != 0 {
		Ut = Uu
		Zw = Zx
		goto jh
	}
	*(*uint32)(unsafe.Add(a, uint32(aH)+28)) = uint32(yW)
	bC = Uu
	cr = cq + base.I64_extend_i32_u(Us)
	bY = Zv
k:
	if o1 != aH {
		j9 = bC
		aH = aH - 40
		cq = cr
		bP = bY
		goto jb
	}
	if bC <= 126 {
		goto ji
	}
	Uv = 0
	Zy = base.I64_extend_i32_u(bC)
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = Uv + 1
	Zz = int64(uint64(Zy) >> 7)
	if Zz != 0 {
		Uv = o4
		Zy = Zz
		goto jj
	}
	Uw = 0
	ZA = base.I64_extend_i32_u(bC + o4)
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ux = Uw + 1
	ZB = int64(uint64(ZA) >> 7)
	if ZB != 0 {
		Uw = Ux
		ZA = ZB
		goto jk
	}
	kb = base.B2i32(uint32(o4) < uint32(Ux)) + bC + o4
jl:
	bZ = base.I64_extend_i32_s(kb)
	yX = cr + bZ
	ZC = yX + bY
	aTG = *(*int32)(unsafe.Add(a, uint32(bW)+24))
	if ZC <= base.I64_extend_i32_s(aTG-7) {
		goto jm
	}
	a07 = int64(*(*int32)(unsafe.Add(a, uint32(e)+128)))
	if a07 < ZC {
		goto p
	}
	Uy = base.I32_wrap_i64(yX)
	Uz = Uy + 7
	aTI = *(*int32)(unsafe.Add(a, uint32(bW)+24))
	if aTI < Uz {
		goto jn
	}
	aTL = *(*int32)(unsafe.Add(a, uint32(bW)+32))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = aTL
	aTM = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+16)))
	aTN = aTM & 45
	*(*uint16)(unsafe.Add(a, uint32(bW)+16)) = uint16(aTN)
	UA = 0
jo:
	if UA != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	UB = Uy
jp:
	aTO = 16
	*(*uint16)(unsafe.Add(a, uint32(bW)+16)) = uint16(aTO)
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = UB
	if base.B2i32(bY == 0) == 0 {
		goto jq
	}
jr:
	ba = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if kb <= 127 {
		goto js
	}
	if uint64(bZ) <= 127 {
		goto jt
	}
	if uint64(bZ) <= 16383 {
		goto ju
	}
	if uint64(bZ) <= 72057594037927935 {
		goto jv
	}
	*(*uint8)(unsafe.Add(a, uint32(ba)+8)) = uint8(bZ)
	xq = base.I32_wrap_i64(bZ)
	er = 128
	aT1 = int32(uint32(xq)>>8) | er
	*(*uint8)(unsafe.Add(a, uint32(ba)+7)) = uint8(aT1)
	aT2 = int32(uint32(xq)>>15) | er
	*(*uint8)(unsafe.Add(a, uint32(ba)+6)) = uint8(aT2)
	aT3 = int32(uint32(xq)>>22) | er
	*(*uint8)(unsafe.Add(a, uint32(ba)+5)) = uint8(aT3)
	aT4 = base.I32_wrap_i64(int64(uint64(bZ)>>29)) | er
	*(*uint8)(unsafe.Add(a, uint32(ba)+4)) = uint8(aT4)
	aT5 = base.I32_wrap_i64(int64(uint64(bZ)>>36)) | er
	*(*uint8)(unsafe.Add(a, uint32(ba)+3)) = uint8(aT5)
	aT6 = base.I32_wrap_i64(int64(uint64(bZ)>>43)) | er
	*(*uint8)(unsafe.Add(a, uint32(ba)+2)) = uint8(aT6)
	aT7 = base.I32_wrap_i64(int64(uint64(bZ)>>50)) | er
	*(*uint8)(unsafe.Add(a, uint32(ba)+1)) = uint8(aT7)
	aT8 = base.I32_wrap_i64(int64(uint64(bZ)>>57)) | er
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(aT8)
	UN = 9
jw:
	xr = UN
ca:
	UO = xr + ba
jx:
	c2 = o1
	UP = Uk * 40
	a3 = UO
	cH = ba + kb
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c2+28)))
	if uint32(cp) <= 7 {
		goto jz
	}
	if uint32(cp) <= 127 {
		goto jA
	}
	if uint32(cp) <= 16383 {
		goto jB
	}
	dB = base.I64_extend_i32_u(cp)
	if uint64(dB) <= 72057594037927935 {
		goto jC
	}
	*(*uint8)(unsafe.Add(a, uint32(a3)+8)) = uint8(dB)
	xB = base.I32_wrap_i64(dB)
	es = 128
	aUn = int32(uint32(xB)>>8) | es
	*(*uint8)(unsafe.Add(a, uint32(a3)+7)) = uint8(aUn)
	aUo = int32(uint32(xB)>>15) | es
	*(*uint8)(unsafe.Add(a, uint32(a3)+6)) = uint8(aUo)
	aUp = int32(uint32(xB)>>22) | es
	*(*uint8)(unsafe.Add(a, uint32(a3)+5)) = uint8(aUp)
	aUq = base.I32_wrap_i64(int64(uint64(dB)>>29)) | es
	*(*uint8)(unsafe.Add(a, uint32(a3)+4)) = uint8(aUq)
	aUr = base.I32_wrap_i64(int64(uint64(dB)>>36)) | es
	*(*uint8)(unsafe.Add(a, uint32(a3)+3)) = uint8(aUr)
	aUs = base.I32_wrap_i64(int64(uint64(dB)>>43)) | es
	*(*uint8)(unsafe.Add(a, uint32(a3)+2)) = uint8(aUs)
	aUt = base.I32_wrap_i64(int64(uint64(dB)>>50)) | es
	*(*uint8)(unsafe.Add(a, uint32(a3)+1)) = uint8(aUt)
	aUu = base.I32_wrap_i64(int64(uint64(dB)>>57)) | es
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(aUu)
	U1 = 9
jD:
	U2 = U1
jE:
	U3 = U2 + a3
	xC = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	if xC == 0 {
		fs = U3
		ft = cH
		goto A
	}
	if xC != 0 {
		goto jF
	}
jG:
	aUw = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	fs = U3
	ft = cH + aUw
A:
	U4 = 40
	U5 = UP - U4
	if U5 != 0 {
		c2 = c2 + U4
		UP = U5
		a3 = fs
		cH = ft
		goto jy
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gB:
	aSG = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aSH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aSI = *(*int32)(unsafe.Add(a, uint32(aSG+aSH<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aSI)+36))
	aSJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aSJ != 0 {
		goto jH
	}
	Zq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = Zq
	T6 = c + 528
	m.StepsLeft = b - 1
	w6 = Fn16593(m, a9)
	a = m.M
	b = m.StepsLeft
	aSR = m.ExcPending
	if aSR != 0 {
		goto a
	}
	if w6 != 0 {
		goto jI
	}
	j6 = a9 + 70
	pG = Zq
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aSS = *(*int32)(unsafe.Add(a, uint32(e)+304))
	if aSS != 0 {
		j8 = 0
		goto aL
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a9)+116))
	aST = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+8)))
	if aST == 0 {
		goto jK
	}
	a05 = int64(*(*uint16)(unsafe.Add(a, uint32(fq)+24)))
	Zr = pG + a05
	T7 = fq
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+68)))
	if w8 == 0 {
		goto jM
	}
	aSX = 0
	*(*uint16)(unsafe.Add(a, uint32(a9)+50)) = uint16(aSX)
	T8 = 1
	T9 = w8 - T8
	*(*uint8)(unsafe.Add(a, uint32(a9)+68)) = uint8(T9)
	aSY = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	aSZ = aSY & 249
	*(*uint8)(unsafe.Add(a, uint32(a9)+1)) = uint8(aSZ)
	Ua = int32(*(*uint16)(unsafe.Add(a, uint32(j6+base.I32_extend8_s(w8)<<(uint(T8)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(j6))) = uint16(Ua)
	Ub = *(*int32)(unsafe.Add(a, uint32(a9+120+base.I32_extend8_s(T9)<<2)))
	*(*int32)(unsafe.Add(a, uint32(a9)+116)) = Ub
	j7 = *(*int32)(unsafe.Add(a, uint32(T7)+72))
	aS0 = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+28)))
	if aS0&32 != 0 {
		goto jN
	}
	m.StepsLeft = b - 1
	Fn16289(m, j7)
	a = m.M
	b = m.StepsLeft
	aS3 = m.ExcPending
	if aS3 != 0 {
		goto a
	}
	aS4 = int32(*(*uint16)(unsafe.Add(a, uint32(j6))))
	aS5 = *(*int32)(unsafe.Add(a, uint32(a9)+116))
	w9 = aS4
	oX = aS5
jO:
	Uc = int32(*(*uint16)(unsafe.Add(a, uint32(oX)+24)))
	if uint32(Uc) <= uint32(w9&65535) {
		T7 = oX
		goto jL
	}
	aS6 = w9 + 1
	*(*uint16)(unsafe.Add(a, uint32(j6))) = uint16(aS6)
	fr = oX
	xa = Uc
	yU = Zr
cb:
	Ud = int32(*(*uint16)(unsafe.Add(a, uint32(j6))))
	if xa == Ud {
		goto jP
	}
	aTc = *(*int32)(unsafe.Add(a, uint32(fr)+56))
	aTd = int32(*(*uint16)(unsafe.Add(a, uint32(fr)+26)))
	aTe = *(*int32)(unsafe.Add(a, uint32(fr)+64))
	Ue = aTe + Ud<<1
	aTf = int32(*(*uint8)(unsafe.Add(a, uint32(Ue))))
	Uf = 8
	aTg = int32(*(*uint8)(unsafe.Add(a, uint32(Ue)+1)))
	oZ = aTc + aTd&(aTf<<(uint(Uf)%32)|aTg)
	aTh = int32(*(*uint8)(unsafe.Add(a, uint32(oZ)+1)))
	aTi = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	aTj = int32(*(*uint8)(unsafe.Add(a, uint32(oZ)+2)))
	Ug = aTh<<16 | aTi<<24 | aTj<<(uint(Uf)%32)
	Uh = oZ + 3
jQ:
	aTk = int32(*(*uint8)(unsafe.Add(a, uint32(Uh))))
	m.StepsLeft = b - 1
	Ui = Fn16608(m, a9, aTk|Ug)
	a = m.M
	b = m.StepsLeft
	aTl = m.ExcPending
	if aTl != 0 {
		goto a
	}
	if Ui == 0 {
		pG = yU
		goto jJ
	}
	Uj = Ui
jR:
	j8 = Uj
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = j8
	if j8 != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
jS:
	aTm = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aTn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o0 = aTm + aTn*40
	aTo = int32(*(*uint8)(unsafe.Add(a, uint32(o0)+17)))
	if aTo&144 != 0 {
		goto jT
	}
	aTq = 4
	*(*uint16)(unsafe.Add(a, uint32(o0)+16)) = uint16(aTq)
jU:
	a06 = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(o0))) = a06
	ca = d
	cI = k
	cb = g
	goto i
n:
	c4 = f
	bg = c
	yd = d
	aR = e
	WF = g
	WG = i
	aah = j
	y8 = h
	WH = 1
	goto bS
fo:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ep == 0 {
		goto jV
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(e)+500))
	if Tx != 0 {
		goto jW
	}
jX:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = j4
	m.StepsLeft = b - 1
	Fn16297(m, f, 8511169, c+144)
	a = m.M
	b = m.StepsLeft
	aRT = m.ExcPending
	if aRT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 1
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
fp:
	Tl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if j3 != aRq {
		goto jY
	}
	if Tl != 0 {
		goto jZ
	}
	Tq = 8638303
j0:
	if j3 != 0 {
		goto j1
	}
	Tr = 8564792
j2:
	Ts = Tr
	Tt = 1
j3:
	m.StepsLeft = b - 1
	Fn16297(m, f, Ts, 0)
	a = m.M
	b = m.StepsLeft
	aRB = m.ExcPending
	if aRB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Tt
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
fq:
	S2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = S2
	oR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oR == S2 {
		goto cc
	}
	Zl = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if Zl&8590983168 == 0 {
		goto cc
	}
	if Zl&1048576 == 0 {
		goto j4
	}
	S3 = 8
j5:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = S3
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
gC:
	aQy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wM = *(*int32)(unsafe.Add(a, uint32(aQy+aQz<<4)+4))
	wN = *(*int32)(unsafe.Add(a, uint32(wM)+4))
	aQA = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wN)+4)) = aQA
	SY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if SY == 15 {
		goto j6
	}
	aQE = *(*int32)(unsafe.Add(a, uint32(wN)+12))
	aQF = *(*int32)(unsafe.Add(a, uint32(aQE)+56))
	SZ = *(*int32)(unsafe.Add(a, uint32(aQF+SY<<2+36)))
	S0 = 16711935
	S1 = base.I32_rotr(SZ&S0, int32(8)) | base.I32_rotr(SZ, int32(24))&S0
j7:
	aQG = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aQH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oQ = aQG + aQH*40
	aQI = int32(*(*uint8)(unsafe.Add(a, uint32(oQ)+17)))
	if aQI&144 != 0 {
		goto j8
	}
	aQK = 4
	*(*uint16)(unsafe.Add(a, uint32(oQ)+16)) = uint16(aQK)
j9:
	*(*int64)(unsafe.Add(a, uint32(oQ))) = base.I64_extend_i32_s(S1)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
q:
	m.StepsLeft = b - 1
	Fn16297(m, f, 8736704, 0)
	a = m.M
	b = m.StepsLeft
	aQx = m.ExcPending
	if aQx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 1
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
gD:
	SQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if SQ == 1 {
		goto ka
	}
kb:
	aP8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wJ = aP8 + aP9<<4
	aQa = *(*int32)(unsafe.Add(a, uint32(wJ)+4))
	aQb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aQc = Fn16319(m, aQa, SQ, aQb)
	a = m.M
	b = m.StepsLeft
	aQd = m.ExcPending
	if aQd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aQc
	aQe = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch aQe - 1 {
	case 0:
		goto kc
	case 1:
		goto kd
	default:
	}
cd:
	aQt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQt == 1 {
		goto ke
	}
kf:
	aQw = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aQw == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
ce:
	aP4 = *(*int32)(unsafe.Add(a, uint32(SP)+36))
	aP5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aP6 = aP5 & 3
	*(*uint8)(unsafe.Add(a, uint32(aP4)+3)) = uint8(aP6)
	if SO == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
aF:
	aPI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+152)))
	if aPI == 1 {
		goto kg
	}
	aPJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	SG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	SH = aPJ + SG<<4
	oN = *(*int32)(unsafe.Add(a, uint32(SH)+4))
	wG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	SI = 0
	if aT != 114 {
		goto kh
	}
	SJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	aPK = *(*int32)(unsafe.Add(a, uint32(SH)+12))
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(aPK)+76)))
	aPL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+149)))
	if uint32(SK) < uint32(aPL) {
		goto ki
	}
kj:
	SL = SJ&8 | 4
	if SJ&16 == 0 {
		oO = wG
		wH = SL
		goto cf
	}
	du = k + wG*40
	Zk = 0
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du)+16)))
	if dv&36 != 0 {
		goto kk
	}
	if dv&8 != 0 {
		goto kl
	}
	if dv&18 == 0 {
		fH = Zk
		fo = dv
		goto B
	}
	aPM = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if aPM == 0 {
		fH = Zk
		fo = dv
		goto B
	}
	m.StepsLeft = b - 1
	a0P = Fn16249(m, du)
	a = m.M
	b = m.StepsLeft
	aPN = int32(*(*uint16)(unsafe.Add(a, uint32(du)+16)))
	fH = a0P
	fo = aPN
B:
	*(*int64)(unsafe.Add(a, uint32(du))) = fH
	aPO = fo&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(du)+16)) = uint16(aPO)
	aPP = *(*int32)(unsafe.Add(a, uint32(du)))
	oO = aPP
	wH = SL
cf:
	aPQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aPQ - 247 {
	case 0:
		goto km
	default:
		wI = 0
		oP = SI
	case 6:
		goto kn
	}
cg:
	aPT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c0 = Fn16572(m, f, aPT, wI, 0)
	a = m.M
	b = m.StepsLeft
	aPU = m.ExcPending
	if aPU != 0 {
		goto a
	}
	if c0 == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	aPV = 1
	*(*uint8)(unsafe.Add(a, uint32(c0)+2)) = uint8(aPV)
	*(*uint8)(unsafe.Add(a, uint32(c0)+1)) = uint8(SG)
	aPW = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+5)))
	aPX = aPW | 4
	*(*uint8)(unsafe.Add(a, uint32(c0)+5)) = uint8(aPX)
	*(*int32)(unsafe.Add(a, uint32(c0)+48)) = oO
	aPY = *(*int32)(unsafe.Add(a, uint32(c0)+36))
	aPZ = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+9)))
	if aPZ != 0 {
		goto ko
	}
kp:
	m.StepsLeft = b - 1
	SN = Fn16604(m, oN, oO, wH, oP, aPY)
	a = m.M
	b = m.StepsLeft
	aP2 = m.ExcPending
	if aP2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+40)) = oP
	aP3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c0)+4)) = uint8(base.B2i32(aP3 != 247))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = SN
	SO = SN
	SP = c0
	goto ce
gE:
	aPB = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aPC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(aPB+aPC<<2)))
	if oM == 0 {
		goto aF
	}
	aPD = *(*int32)(unsafe.Add(a, uint32(oM)+48))
	aPE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aPD != aPE {
		goto aF
	}
	aPF = *(*int32)(unsafe.Add(a, uint32(oM)+36))
	m.StepsLeft = b - 1
	Fn16542(m, aPF)
	a = m.M
	b = m.StepsLeft
	aPG = m.ExcPending
	if aPG != 0 {
		goto a
	}
	aPH = *(*int32)(unsafe.Add(a, uint32(c)+512))
	SO = aPH
	SP = oM
	goto ce
gJ:
	aO8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO9 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aPa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	en = *(*int32)(unsafe.Add(a, uint32(aO9+aPa<<2)))
	aPb = int32(*(*int16)(unsafe.Add(a, uint32(en)+52)))
	m.StepsLeft = b - 1
	bV = Fn16572(m, f, aO8, aPb, 0)
	a = m.M
	b = m.StepsLeft
	aPc = m.ExcPending
	if aPc != 0 {
		goto a
	}
	if bV == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	Sv = 1
	*(*uint8)(unsafe.Add(a, uint32(bV)+2)) = uint8(Sv)
	aPd = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+5)))
	Sw = aPd | Sv
	*(*uint8)(unsafe.Add(a, uint32(bV)+5)) = uint8(Sw)
	aPe = *(*int32)(unsafe.Add(a, uint32(en)+40))
	*(*int32)(unsafe.Add(a, uint32(bV)+40)) = aPe
	aPf = int32(*(*uint8)(unsafe.Add(a, uint32(en)+4)))
	*(*uint8)(unsafe.Add(a, uint32(bV)+4)) = uint8(aPf)
	aPg = *(*int32)(unsafe.Add(a, uint32(en)+48))
	*(*int32)(unsafe.Add(a, uint32(bV)+48)) = aPg
	aPh = int32(*(*uint8)(unsafe.Add(a, uint32(en)+5)))
	Sx = aPh&4 | Sw&-5
	*(*uint8)(unsafe.Add(a, uint32(bV)+5)) = uint8(Sx)
	aPi = *(*int32)(unsafe.Add(a, uint32(en)+8))
	Sy = 8
	aPj = Sx | Sy
	*(*uint8)(unsafe.Add(a, uint32(bV)+5)) = uint8(aPj)
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = aPi
	aPk = int32(*(*uint8)(unsafe.Add(a, uint32(en)+5)))
	aPl = aPk | Sy
	*(*uint8)(unsafe.Add(a, uint32(en)+5)) = uint8(aPl)
	cn = *(*int32)(unsafe.Add(a, uint32(bV)+36))
	aPm = *(*int32)(unsafe.Add(a, uint32(bV)+40))
	wB = *(*int32)(unsafe.Add(a, uint32(bV)+48))
	j1 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aPn = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+9)))
	if aPn == 0 {
		goto kq
	}
	Sz = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	aPp = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(Sz)+4)) = aPp
	fn = Sz
kr:
	SA = 1
	if uint32(wB) <= uint32(SA) {
		goto ks
	}
	wC = wB
kt:
	*(*int32)(unsafe.Add(a, uint32(cn)+112)) = aPm
	aPs = 255
	*(*uint8)(unsafe.Add(a, uint32(cn)+68)) = uint8(aPs)
	*(*int32)(unsafe.Add(a, uint32(cn)+64)) = wC
	*(*int32)(unsafe.Add(a, uint32(cn)+20)) = fn
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = j1
	SB = 0
	*(*uint8)(unsafe.Add(a, uint32(cn)+1)) = uint8(SB)
	wD = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if wD != 0 {
		goto ku
	}
	SE = SA
kv:
	*(*int32)(unsafe.Add(a, uint32(cn)+24)) = wD
	aPw = 1
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(aPw)
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = cn
	aPx = 0
	*(*uint8)(unsafe.Add(a, uint32(cn)+2)) = uint8(aPx)
	*(*uint8)(unsafe.Add(a, uint32(cn)+1)) = uint8(SE)
	aPy = *(*int32)(unsafe.Add(a, uint32(fn)+84))
	if aPy != 0 {
		goto kw
	}
	m.StepsLeft = b - 1
	aPz = Fn16605(m, fn)
	a = m.M
	b = m.StepsLeft
	aPA = m.ExcPending
	if aPA != 0 {
		goto a
	}
	SF = aPz
kx:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = SF
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gK:
	Sh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < Sh {
		goto ky
	}
kz:
	aOe = *(*int32)(unsafe.Add(a, uint32(f)+96))
	Sj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = *(*int32)(unsafe.Add(a, uint32(aOe+Sj<<2)))
	if em == 0 {
		goto aM
	}
	aOf = int32(*(*uint8)(unsafe.Add(a, uint32(em)+5)))
	if aOf&8 != 0 {
		goto aM
	}
	aOg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aOh = int32(*(*int16)(unsafe.Add(a, uint32(em)+52)))
	if aOh < aOg {
		goto aM
	}
	Sk = 0
	*(*int32)(unsafe.Add(a, uint32(em)+24)) = Sk
	*(*int64)(unsafe.Add(a, uint32(em)+16)) = 0
	aOi = *(*int32)(unsafe.Add(a, uint32(em)+8))
	aOj = *(*int32)(unsafe.Add(a, uint32(em)+48))
	m.StepsLeft = b - 1
	Sl = Fn16585(m, aOi, aOj, Sk)
	a = m.M
	b = m.StepsLeft
	aOk = m.ExcPending
	if aOk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Sl
	St = em
	Su = Sl
kA:
	if Su != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	wA = St
ch:
	aO7 = 1
	*(*uint8)(unsafe.Add(a, uint32(wA)+2)) = uint8(aO7)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gM:
	aNY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aNZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	jZ = Fn16572(m, f, aNY, aNZ, 1)
	a = m.M
	b = m.StepsLeft
	aN0 = m.ExcPending
	if aN0 != 0 {
		goto a
	}
	if jZ == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	R9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jZ)+40)) = R9
	Sa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN1 = int32(*(*uint16)(unsafe.Add(a, uint32(R9)+8)))
	Sb = aN1 << 2
	wu = Sb + 180
	m.StepsLeft = b - 1
	bf = Fn16258(m, e, base.I64_extend_i32_u(wu))
	a = m.M
	b = m.StepsLeft
	aN2 = m.ExcPending
	if aN2 != 0 {
		goto a
	}
	if bf != 0 {
		goto kB
	}
	*(*int32)(unsafe.Add(a, uint32(jZ)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 7
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
gN:
	aNW = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aNX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R8 = *(*int32)(unsafe.Add(a, uint32(aNW+aNX<<2)))
	Zj = *(*int64)(unsafe.Add(a, uint32(R8)+16))
	*(*int64)(unsafe.Add(a, uint32(R8)+16)) = Zj + 1
	if Zj == 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gO:
	aNS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aNT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	jY = Fn16572(m, f, aNS, aNT, 3)
	a = m.M
	b = m.StepsLeft
	aNU = m.ExcPending
	if aNU != 0 {
		goto a
	}
	if jY == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	R7 = 1
	*(*uint8)(unsafe.Add(a, uint32(jY)+2)) = uint8(R7)
	aNV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(jY)+36)) = 13710640
	*(*uint8)(unsafe.Add(a, uint32(jY)+4)) = uint8(R7)
	*(*int32)(unsafe.Add(a, uint32(jY)+28)) = aNV
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gP:
	R2 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	R3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R4 = *(*int32)(unsafe.Add(a, uint32(R2+R3<<2)))
	if R4 != 0 {
		goto kC
	}
	R5 = R2
	R6 = R3
kD:
	*(*int32)(unsafe.Add(a, uint32(R5+R6<<2))) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fH:
	aNd = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aNe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aNd+aNe<<2)))
	RK = 0
	*(*int32)(unsafe.Add(a, uint32(cG)+24)) = RK
	*(*uint16)(unsafe.Add(a, uint32(cG)+2)) = uint16(RK)
	aNf = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+4)))
	if aNf != 0 {
		goto kE
	}
	aNu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint16)(unsafe.Add(a, uint32(c)+548)) = uint16(aNu)
	aNv = *(*int32)(unsafe.Add(a, uint32(cG)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = aNv
	aNw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(aNw)
	wr = 1
	if aT&wr != 0 {
		goto kF
	}
	RQ = -1
kG:
	*(*uint8)(unsafe.Add(a, uint32(c)+550)) = uint8(RQ)
	aNx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = k + aNx*40
	RR = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	aNy = int32(*(*uint8)(unsafe.Add(a, uint32(RR)+3)))
	m.StepsLeft = b - 1
	RS = Fn16587(m, RR, c+528, c+640)
	a = m.M
	b = m.StepsLeft
	aNz = m.ExcPending
	if aNz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = RS
	if RS != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	RT = aNy & 2
	RU = int32(uint32(RT) >> 1)
	if RT == 0 {
		jX = aT
		fm = RU
		goto ci
	}
	aNA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	if aNA == 0 {
		R1 = wr
		goto cj
	}
	jX = aT
	fm = RU
ci:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if 23 <= uint32(jX) {
		goto kH
	}
	RX = 0
	if base.B2i32(jX != 21)|oJ != 0 {
		goto kI
	}
	RY = RX
kJ:
	if RY != 0 {
		goto kK
	}
	el = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	aND = 0
	*(*uint16)(unsafe.Add(a, uint32(el)+50)) = uint16(aND)
	aNE = int32(*(*uint8)(unsafe.Add(a, uint32(el)+1)))
	aNF = aNE & 241
	*(*uint8)(unsafe.Add(a, uint32(el)+1)) = uint8(aNF)
	aNG = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if aNG != 0 {
		goto aN
	}
	RZ = int32(*(*uint16)(unsafe.Add(a, uint32(el)+70)))
	if RZ == 0 {
		goto aN
	}
	aNH = *(*int32)(unsafe.Add(a, uint32(el)+116))
	aNI = int32(*(*uint8)(unsafe.Add(a, uint32(aNH)+8)))
	if aNI == 0 {
		goto aN
	}
	aNJ = RZ - 1
	*(*uint16)(unsafe.Add(a, uint32(el)+70)) = uint16(aNJ)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	hv = fm
R:
	if hv == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	v = f
	w = c
	x = d + 20
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gQ:
	aMQ = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aMR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jU = *(*int32)(unsafe.Add(a, uint32(aMQ+aMR<<2)))
	aMS = *(*int32)(unsafe.Add(a, uint32(jU)+36))
	aMT = int32(*(*uint8)(unsafe.Add(a, uint32(aMS))))
	if aMT != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	Rw = d + 20
	aMU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+662)) = uint8(aMU)
	aMV = *(*int32)(unsafe.Add(a, uint32(jU)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = aMV
	aMW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*uint16)(unsafe.Add(a, uint32(c)+660)) = uint16(aMW)
	aMX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = k + aMX*40
	aMY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Rx = aMY + 1
kL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(jU)+36))
	m.StepsLeft = b - 1
	Fn16375(m, hu)
	a = m.M
	b = m.StepsLeft
	aMZ = m.ExcPending
	if aMZ != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(hu)+44))
	if jV <= 0 {
		goto kM
	}
	oH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = oH
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+544)) = uint16(oH)
	wj = *(*int32)(unsafe.Add(a, uint32(hu)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = wj
	aM1 = *(*int32)(unsafe.Add(a, uint32(hu)+116))
	aM2 = *(*int32)(unsafe.Add(a, uint32(aM1)+60))
	wk = aM2 - wj
	if oH < wk {
		goto kN
	}
	Rz = oH
kO:
	RA = int32(*(*uint16)(unsafe.Add(a, uint32(hu)+48)))
	if wk < RA {
		goto kP
	}
	RB = RA
kQ:
	if uint32(jV) <= uint32(RB) {
		goto kR
	}
	m.StepsLeft = b - 1
	RC = Fn16376(m, hu, 0, jV, c+528)
	a = m.M
	b = m.StepsLeft
	aM4 = m.ExcPending
	if aM4 != 0 {
		goto a
	}
	if RC != 0 {
		RJ = RC
		goto ck
	}
	aM5 = *(*int32)(unsafe.Add(a, uint32(c)+536))
	aM6 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	RD = aM6
	RE = aM5
kS:
	m.StepsLeft = b - 1
	RF = Fn16586(m, RD, RE, c+640, 0)
	a = m.M
	b = m.StepsLeft
	aM7 = m.ExcPending
	if aM7 != 0 {
		goto a
	}
	aM8 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aM8 != 0 {
		goto kT
	}
kU:
	RG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = RG
	if RG < RF {
		goto kV
	}
	if 0 <= RF {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	RI = Rx - 1
	if RI <= 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(jU)+24)) = 0
	aNb = *(*int32)(unsafe.Add(a, uint32(jU)+36))
	m.StepsLeft = b - 1
	wl = Fn16373(m, aNb)
	a = m.M
	b = m.StepsLeft
	aNc = m.ExcPending
	if aNc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = wl
	if wl == 0 {
		Rx = RI
		goto kL
	}
	if wl != 101 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	Y = f
	Z = c
	aa = Rw
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
gR:
	Rt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aMO = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aMP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wi = *(*int32)(unsafe.Add(a, uint32(aMO+aMP<<2)))
	Ru = int32(*(*uint16)(unsafe.Add(a, uint32(wi)+6)))
	if Ru < Rt {
		goto kW
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Ru <= Rv {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(wi)+6)) = uint16(Rv)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
bM:
	aL7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	we = k + aL7*40
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = we
	Rj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint16)(unsafe.Add(a, uint32(c)+548)) = uint16(Rj)
	aL8 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aL9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(aL8+aL9<<2)))
	if Rj&65535 != 0 {
		goto kX
	}
	aMe = int32(*(*uint8)(unsafe.Add(a, uint32(we)+17)))
	if aMe&4 == 0 {
		goto kY
	}
	m.StepsLeft = b - 1
	Rl = Fn16355(m, we)
	a = m.M
	b = m.StepsLeft
	aMf = m.ExcPending
	if aMf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Rl
	if Rl != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
kZ:
	oG = *(*int32)(unsafe.Add(a, uint32(cF)+40))
	a0L = int64(*(*uint16)(unsafe.Add(a, uint32(oG)+6)))
	Zg = a0L*40 + 72
	Rm = *(*int32)(unsafe.Add(a, uint32(oG)+12))
	if Rm != 0 {
		goto k0
	}
	m.StepsLeft = b - 1
	aMi = Fn16244(m, Zg)
	a = m.M
	b = m.StepsLeft
	aMj = m.ExcPending
	if aMj != 0 {
		goto a
	}
	a2 = aMi
k1:
	if a2 == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a2 + 32
	*(*int32)(unsafe.Add(a, uint32(a2))) = oG
	aMk = int32(*(*uint16)(unsafe.Add(a, uint32(oG)+6)))
	aMl = aMk + 1
	*(*uint16)(unsafe.Add(a, uint32(a2)+20)) = uint16(aMl)
	Rn = *(*int32)(unsafe.Add(a, uint32(c)+532))
	aMm = *(*int32)(unsafe.Add(a, uint32(Rn)+12))
	aMn = *(*int32)(unsafe.Add(a, uint32(Rn)+8))
	m.StepsLeft = b - 1
	Fn16600(m, aMm, aMn, a2)
	a = m.M
	b = m.StepsLeft
	aMo = m.ExcPending
	if aMo != 0 {
		goto a
	}
	aMp = 0
	*(*uint8)(unsafe.Add(a, uint32(a2)+22)) = uint8(aMp)
	aMq = *(*int32)(unsafe.Add(a, uint32(cF)+36))
	m.StepsLeft = b - 1
	aMr = Fn16587(m, aMq, a2, cF+28)
	a = m.M
	b = m.StepsLeft
	aMs = m.ExcPending
	if aMs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aMr
	aMt = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(aMt) <= uint32(a2) {
		goto cl
	}
	aMu = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(aMu) <= uint32(a2) {
		goto k2
	}
	aMw = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(a2) < uint32(aMw) {
		goto cl
	}
	aMx = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aMx
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = a2
aO:
	aMK = *(*int32)(unsafe.Add(a, uint32(c)+512))
	Ro = aMK
k3:
	if Ro != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	wf = 0
	*(*uint8)(unsafe.Add(a, uint32(cF)+3)) = uint8(wf)
	wg = *(*int32)(unsafe.Add(a, uint32(cF)+28))
	*(*uint8)(unsafe.Add(a, uint32(cF)+2)) = uint8(base.B2i32(wg != wf))
	*(*int32)(unsafe.Add(a, uint32(cF)+24)) = wf
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Rp == 28 {
		goto k4
	}
	if wg != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	switch Rp - 25 {
	case 0:
		goto k5
	case 1:
		goto k6
	default:
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
fI:
	aL2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL3 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aL4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL5 = *(*int32)(unsafe.Add(a, uint32(aL3+aL4<<2)))
	aL6 = int32(*(*uint16)(unsafe.Add(a, uint32(aL5)+6)))
	if aL2 <= aL6 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	goto bM
aP:
	Rg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = Rg
	aLU = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aLV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(aLU+aLV<<2)))
	aLW = *(*int32)(unsafe.Add(a, uint32(jT)+36))
	m.StepsLeft = b - 1
	aLX = Fn16603(m, aLW, pE, Rg, c+508)
	a = m.M
	b = m.StepsLeft
	aLY = m.ExcPending
	if aLY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(jT)+56)) = pE
	Rh = 0
	*(*int32)(unsafe.Add(a, uint32(jT)+24)) = Rh
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aLX
	*(*uint16)(unsafe.Add(a, uint32(jT)+2)) = uint16(Rh)
	Ri = *(*int32)(unsafe.Add(a, uint32(c)+508))
	*(*int32)(unsafe.Add(a, uint32(jT)+28)) = Ri
	if Ri != 0 {
		goto k7
	}
	aL1 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aL1 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
cm:
	a0K = *(*int64)(unsafe.Add(a, uint32(k+Rf*40)))
	pE = a0K
	goto aP
fJ:
	Rd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ht = k + Rd*40
	aLR = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+16)))
	if aLR&36 != 0 {
		Rf = Rd
		goto cm
	}
	a0F = *(*int64)(unsafe.Add(a, uint32(ht)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = a0F
	a0G = *(*int64)(unsafe.Add(a, uint32(ht)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = a0G
	Zf = *(*int64)(unsafe.Add(a, uint32(ht)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = Zf
	a0H = *(*int64)(unsafe.Add(a, uint32(ht)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = a0H
	a0I = *(*int64)(unsafe.Add(a, uint32(ht)))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = a0I
	Re = base.I32_wrap_i64(Zf)
	if Re&46 == 2 {
		goto k8
	}
	wd = Re
k9:
	if wd&4 != 0 {
		goto la
	}
	if wd&8 == 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	kF = *(*float64)(unsafe.Add(a, uint32(c)+528))
	if base.F64_lt(kF, float64(-9.223372036854776e+18))|base.F64_gt(kF, float64(9.223372036854775e+18)) != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	if base.F64_lt(kF, float64(-9.223372036854775e+18)) != 0 {
		goto lb
	}
	yP = base.I64_trunc_sat_f64_s(kF)
lc:
	if base.F64_ne(kF, base.F64_convert_i64_s(yP)) != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	pE = yP
	goto aP
fK:
	aLQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Rf = aLQ
	goto cm
gS:
	aLJ = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aLK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oF = aLJ + aLK*40
	aLL = int32(*(*uint8)(unsafe.Add(a, uint32(oF)+17)))
	if aLL&144 != 0 {
		goto ld
	}
	aLN = 4
	*(*uint16)(unsafe.Add(a, uint32(oF)+16)) = uint16(aLN)
le:
	aLO = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aLP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Rc = *(*int32)(unsafe.Add(a, uint32(aLO+aLP<<2)))
	Ze = *(*int64)(unsafe.Add(a, uint32(Rc)+16))
	*(*int64)(unsafe.Add(a, uint32(Rc)+16)) = Ze + 1
	*(*int64)(unsafe.Add(a, uint32(oF))) = Ze
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gT:
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 0
	aLj = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aLk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oD = aLj + aLk*40
	aLl = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+17)))
	if aLl&144 != 0 {
		goto lf
	}
	aLn = 4
	*(*uint16)(unsafe.Add(a, uint32(oD)+16)) = uint16(aLn)
lg:
	aLo = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aLp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q4 = 2
	cY = *(*int32)(unsafe.Add(a, uint32(aLo+aLp<<(uint(Q4)%32))))
	aLq = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+5)))
	if aLq&Q4 != 0 {
		goto aQ
	}
	oE = *(*int32)(unsafe.Add(a, uint32(cY)+36))
	aLr = int32(*(*uint8)(unsafe.Add(a, uint32(oE))))
	if aLr != 0 {
		goto cn
	}
	aLs = int32(*(*uint8)(unsafe.Add(a, uint32(oE)+1)))
	if aLs&8 == 0 {
		goto cn
	}
	Q5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Q5
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = Q5
	v9 = oE
lh:
	m.StepsLeft = b - 1
	Fn16375(m, v9)
	a = m.M
	b = m.StepsLeft
	aLw = m.ExcPending
	if aLw != 0 {
		goto a
	}
	yM = *(*int64)(unsafe.Add(a, uint32(v9)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = yM
	if yM == 9223372036854775807 {
		goto li
	}
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = yM + 1
aQ:
	Q7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q7 != 0 {
		goto lj
	}
lk:
	aLE = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+5)))
	if aLE&2 == 0 {
		goto ll
	}
	wb = 0
lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16265(m, 8, c+528)
	a = m.M
	b = m.StepsLeft
	aLF = m.ExcPending
	if aLF != 0 {
		goto a
	}
	a0E = *(*int64)(unsafe.Add(a, uint32(c)+528))
	yO = a0E&4611686018427387903 + 1
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = yO
	aLG = *(*int32)(unsafe.Add(a, uint32(cY)+36))
	m.StepsLeft = b - 1
	wc = Fn16603(m, aLG, yO, 0, c+640)
	a = m.M
	b = m.StepsLeft
	aLH = m.ExcPending
	if aLH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = wc
	Rb = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if Rb|wc != 0 {
		goto ln
	}
	if uint32(wb) < 99 {
		wb = wb + 1
		goto lm
	}
ln:
	if wc != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	if Rb == 0 {
		goto aR
	}
	Zd = yO
lo:
	*(*int64)(unsafe.Add(a, uint32(cY)+24)) = 0
	aLI = 0
	*(*uint8)(unsafe.Add(a, uint32(cY)+3)) = uint8(aLI)
	*(*int64)(unsafe.Add(a, uint32(oD))) = Zd
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 17
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
gU:
	aKV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	yL = *(*int64)(unsafe.Add(a, uint32(k+aKV*40)))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = yL
	aKW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aKX = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aKY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(aKX+aKY<<2)))
	v7 = 0
	aKZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aKZ != 251 {
		oA = v7
		v8 = v7
		goto co
	}
	QY = 0
	aK0 = *(*int32)(unsafe.Add(a, uint32(e)+264))
	if aK0 == QY {
		oA = v7
		v8 = QY
		goto co
	}
	aK1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+152)))
	if aK1 == 1 {
		goto S
	}
	aK2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK4 = int32(*(*int8)(unsafe.Add(a, uint32(jS)+1)))
	aK5 = *(*int32)(unsafe.Add(a, uint32(aK3+aK4<<4)))
	oA = aK2
	v8 = aK5
co:
	oB = k + aKW*40
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if oC&1 == 0 {
		goto cp
	}
	a0A = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = a0A + 1
	if oC&32 == 0 {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = yL
cp:
	aK6 = *(*int32)(unsafe.Add(a, uint32(oB)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = aK6
	aK7 = *(*int32)(unsafe.Add(a, uint32(oB)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = aK7
	QZ = 0
	if oC&16 != 0 {
		goto lp
	}
	Q0 = QZ
lq:
	aK9 = int32(*(*uint8)(unsafe.Add(a, uint32(oB)+17)))
	if aK9&4 != 0 {
		goto lr
	}
	Q1 = QZ
ls:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = Q1
	aLb = *(*int32)(unsafe.Add(a, uint32(jS)+36))
	m.StepsLeft = b - 1
	aLc = Fn16590(m, aLb, c+528, oC&138, Q0)
	a = m.M
	b = m.StepsLeft
	aLd = m.ExcPending
	if aLd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aLc
	Q2 = 0
	*(*uint8)(unsafe.Add(a, uint32(jS)+3)) = uint8(Q2)
	*(*int32)(unsafe.Add(a, uint32(jS)+24)) = Q2
	aLe = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aLe != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	if oA != 0 {
		goto lt
	}
lu:
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t + 1
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gV:
	P1 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aJB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P2 = 2
	aJC = *(*int32)(unsafe.Add(a, uint32(P1+aJB<<(uint(P2)%32))))
	aJD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJE = *(*int32)(unsafe.Add(a, uint32(P1+aJD<<(uint(P2)%32))))
	P3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P3 != 0 {
		goto lv
	}
	bX = 0
lw:
	vC = *(*int32)(unsafe.Add(a, uint32(aJE)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(vC)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	ef = *(*int32)(unsafe.Add(a, uint32(aJC)+36))
	m.StepsLeft = b - 1
	Fn16375(m, ef)
	a = m.M
	b = m.StepsLeft
	aJF = m.ExcPending
	if aJF != 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	if uint32(hn) <= 127 {
		goto lx
	}
	if uint32(hn) <= 16383 {
		goto ly
	}
	dA = base.I64_extend_i32_u(hn)
	if uint64(dA) <= 72057594037927935 {
		goto lz
	}
	*(*uint8)(unsafe.Add(a, uint32(bB)+8)) = uint8(dA)
	vK = base.I32_wrap_i64(dA)
	eg = 128
	aJR = int32(uint32(vK)>>8) | eg
	*(*uint8)(unsafe.Add(a, uint32(bB)+7)) = uint8(aJR)
	aJS = int32(uint32(vK)>>15) | eg
	*(*uint8)(unsafe.Add(a, uint32(bB)+6)) = uint8(aJS)
	aJT = int32(uint32(vK)>>22) | eg
	*(*uint8)(unsafe.Add(a, uint32(bB)+5)) = uint8(aJT)
	aJU = base.I32_wrap_i64(int64(uint64(dA)>>29)) | eg
	*(*uint8)(unsafe.Add(a, uint32(bB)+4)) = uint8(aJU)
	aJV = base.I32_wrap_i64(int64(uint64(dA)>>36)) | eg
	*(*uint8)(unsafe.Add(a, uint32(bB)+3)) = uint8(aJV)
	aJW = base.I32_wrap_i64(int64(uint64(dA)>>43)) | eg
	*(*uint8)(unsafe.Add(a, uint32(bB)+2)) = uint8(aJW)
	aJX = base.I32_wrap_i64(int64(uint64(dA)>>50)) | eg
	*(*uint8)(unsafe.Add(a, uint32(bB)+1)) = uint8(aJX)
	aJY = base.I32_wrap_i64(int64(uint64(dA)>>57)) | eg
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(aJY)
	Qe = 9
lA:
	Qf = Qe
lB:
	be = Qf + bB
lC:
	aJZ = *(*int32)(unsafe.Add(a, uint32(vC)+112))
	if aJZ == 0 {
		goto lD
	}
	fi = be
lE:
	vU = *(*int32)(unsafe.Add(a, uint32(ef)+40))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+48)))
	vV = vU + ei
	aKj = *(*int32)(unsafe.Add(a, uint32(ef)+116))
	Qs = *(*int32)(unsafe.Add(a, uint32(aKj)+60))
	if uint32(Qs) < uint32(vV) {
		goto lF
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	vW = *(*int32)(unsafe.Add(a, uint32(vC)+116))
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(vW)+14)))
	if base.B2i32(ej != ei)|base.B2i32(uint32(vX) <= uint32(ei)) == 0 {
		goto lG
	}
	om = 0
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = om
	aKm = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	Qt = *(*int32)(unsafe.Add(a, uint32(aKm)))
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = om
	if uint32(ej) <= uint32(vX) {
		goto lH
	}
	Qu = int32(*(*uint16)(unsafe.Add(a, uint32(vW)+16)))
	Y8 = base.I64_extend_i32_u(Qu)
	aKo = *(*int32)(unsafe.Add(a, uint32(vW)+52))
	aKp = *(*int32)(unsafe.Add(a, uint32(aKo)+40))
	a0z = base.I64_rem_s(base.I64_extend_i32_u(ej)-Y8, base.I64_extend_i32_u(aKp-4))
	Qv = base.I32_wrap_i64(a0z + Y8)
	if vX < Qv {
		goto lI
	}
	hq = Qv
lJ:
	aKq = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	Qw = hq + (fi - aKq)
	*(*int32)(unsafe.Add(a, uint32(cl)+88)) = Qw
	if uint32(ej) <= uint32(hq) {
		vY = hq
		vZ = om
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+88)) = Qw + 4
	vY = hq
	vZ = hq + fi
cq:
	Qx = 0
	if uint32(ei) < uint32(ej) {
		goto lK
	}
	QA = Qx
lL:
	QB = ei
	v0 = vY
	QC = vU
	QD = fi
	QE = QA
	jM = vZ
	QF = ej
	fj = Qx
lM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = QF - v0
	jO = QB
	jP = v0
	on = QC
	oo = QD
	v1 = QE
lN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jO != 0 {
		goto lO
	}
	v2 = jP
	QG = on
	op = oo
	QH = 0
lP:
	if v2 != 0 {
		goto lQ
	}
	or = 0
	QM = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if base.B2i32(jM == or)|(QM|base.B2i32(jN == or)) == or {
		goto lR
	}
	QV = or
	ou = QM
	QW = op
	QX = jM
	ov = fj
lS:
	if jN == 0 {
		ow = ou
		ox = ov
		goto cr
	}
	if ou == 0 {
		QB = QH
		v0 = QV
		QC = QG
		QD = QW
		QE = v1
		jM = QX
		QF = jN
		fj = ov
		goto lM
	}
	ow = ou
	ox = ov
cr:
	if ox == 0 {
		goto cs
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	aKN = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+28)))
	if aKN&32 != 0 {
		goto lT
	}
	m.StepsLeft = b - 1
	Fn16289(m, jR)
	a = m.M
	b = m.StepsLeft
	aKQ = m.ExcPending
	if aKQ != 0 {
		goto a
	}
cs:
	hs = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if hs == 0 {
		goto ct
	}
	aKR = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+28)))
	if aKR&32 != 0 {
		goto lU
	}
	m.StepsLeft = b - 1
	Fn16289(m, hs)
	a = m.M
	b = m.StepsLeft
	aKU = m.ExcPending
	if aKU != 0 {
		goto a
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ow
	if ow == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
gW:
	aJk = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aJl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(aJk+aJl<<2)))
	aJm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	PU = 0
	aJn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aJn != 251 {
		goto lV
	}
	PV = 0
	aJo = *(*int32)(unsafe.Add(a, uint32(e)+264))
	if aJo == PV {
		fh = PU
		jH = PV
		goto ad
	}
	aJp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+152)))
	if aJp == 1 {
		goto S
	}
	aJq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJr = int32(*(*int8)(unsafe.Add(a, uint32(fg)+1)))
	vA = *(*int32)(unsafe.Add(a, uint32(aJq+aJr<<4)))
	vB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aJs&2 == 0 {
		fh = vB
		jH = vA
		goto ad
	}
	aJt = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+4)))
	if aJt == 0 {
		fh = vB
		jH = vA
		goto ad
	}
	PW = *(*int32)(unsafe.Add(a, uint32(fg)+36))
	m.StepsLeft = b - 1
	Fn16375(m, PW)
	a = m.M
	b = m.StepsLeft
	aJu = m.ExcPending
	if aJu != 0 {
		goto a
	}
	a0v = *(*int64)(unsafe.Add(a, uint32(PW)+32))
	*(*int64)(unsafe.Add(a, uint32(fg)+56)) = a0v
	fh = vB
	jH = vA
ad:
	aJv = *(*int32)(unsafe.Add(a, uint32(fg)+36))
	aJw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	m.StepsLeft = b - 1
	PX = Fn16588(m, aJv, aJw)
	a = m.M
	b = m.StepsLeft
	aJx = m.ExcPending
	if aJx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(fg)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = PX
	if PX != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	PY = 1
	of = t + PY
	if aJm&PY == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = of
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	a0w = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = a0w + 1
	PZ = *(*int32)(unsafe.Add(a, uint32(e)+264))
	P0 = 0
	if base.B2i32(PZ == P0)|base.B2i32(fh == P0) != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = of
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aJy = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+28)))
	if aJy&128 != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = of
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aJz = *(*int32)(unsafe.Add(a, uint32(e)+260))
	aJA = *(*int32)(unsafe.Add(a, uint32(fh)))
	a0x = *(*int64)(unsafe.Add(a, uint32(fg)+56))
	m.StepsLeft = b - 1
	m.T0[PZ].(func(*base.Module, int32, int32, int32, int32, int64))(m, aJz, 9, jH, aJA, a0x)
	a = m.M
	b = m.StepsLeft
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = of
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gX:
	Y5 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = Y5
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	a0u = *(*int64)(unsafe.Add(a, uint32(e)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = Y5 + a0u
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gY:
	aI0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	vx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI1 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aI2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	PJ = *(*int32)(unsafe.Add(a, uint32(aI1+aI2<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(PJ)+36))
	PK = *(*int32)(unsafe.Add(a, uint32(hm)+32))
	if PK == 0 {
		goto lW
	}
	oe = PK
lX:
	aI7 = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+64)))
	if aI7 != 0 {
		goto lY
	}
	PO = *(*int32)(unsafe.Add(a, uint32(hm)+40))
	PP = PO
	PQ = PO + 8
lZ:
	aJc = *(*int32)(unsafe.Add(a, uint32(PP)))
	m.StepsLeft = b - 1
	Fn16600(m, aJc, PQ, oe)
	a = m.M
	b = m.StepsLeft
	aJd = m.ExcPending
	if aJd != 0 {
		goto a
	}
	if vx <= 0 {
		goto cu
	}
	aJe = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	vz = aJe + 16
	PR = vx
l0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJf = int32(*(*uint8)(unsafe.Add(a, uint32(vz))))
	if aJf&1 == 0 {
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
gZ:
	aIJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ed = k + aIJ*40
	aIK = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aIL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aIM = *(*int32)(unsafe.Add(a, uint32(aIK+aIL<<2)))
	vw = *(*int32)(unsafe.Add(a, uint32(aIM)+36))
	aIN = int32(*(*uint8)(unsafe.Add(a, uint32(vw)+64)))
	if aIN != 0 {
		goto l2
	}
	PC = *(*int32)(unsafe.Add(a, uint32(vw)+40))
	PD = PC
	PE = PC + 8
l3:
	jG = *(*int32)(unsafe.Add(a, uint32(PD)))
	aIS = *(*int32)(unsafe.Add(a, uint32(ed)+24))
	if jG <= aIS {
		goto l4
	}
	m.StepsLeft = b - 1
	aIT = Fn16296(m, ed, jG, 0)
	a = m.M
	b = m.StepsLeft
	aIU = m.ExcPending
	if aIU != 0 {
		goto a
	}
	if aIT != 0 {
		goto l5
	}
	aIV = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	aIW = int32(*(*uint16)(unsafe.Add(a, uint32(ed)+16)))
	PG = aIV
	PH = aIW&-3520 | 16
l6:
	*(*uint16)(unsafe.Add(a, uint32(ed)+16)) = uint16(PH)
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = jG
	if jG != 0 {
		goto l7
	}
l8:
	aIX = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aIY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aIZ = *(*int32)(unsafe.Add(a, uint32(aIX+aIY<<2)))
	PI = 0
	*(*int32)(unsafe.Add(a, uint32(aIZ)+24)) = PI
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = PI
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
g0:
	aIr = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aIs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dr = aIr + aIs*40
	aIt = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+17)))
	if aIt&144 != 0 {
		goto l9
	}
	aIv = 4
	*(*uint16)(unsafe.Add(a, uint32(dr)+16)) = uint16(aIv)
ma:
	aIw = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aIx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aIy = *(*int32)(unsafe.Add(a, uint32(aIw+aIx<<2)))
	hl = *(*int32)(unsafe.Add(a, uint32(aIy)+36))
	m.StepsLeft = b - 1
	Fn16375(m, hl)
	a = m.M
	b = m.StepsLeft
	aIz = m.ExcPending
	if aIz != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, uint32(hl)+44))
	aIA = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if uint32(aIA) < uint32(od) {
		goto p
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(hl)+40))
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = Pu
	aIB = *(*int32)(unsafe.Add(a, uint32(hl)+116))
	aIC = *(*int32)(unsafe.Add(a, uint32(aIB)+60))
	vv = aIC - Pu
	Pv = 0
	if Pv < vv {
		goto mb
	}
	Pw = Pv
mc:
	Px = int32(*(*uint16)(unsafe.Add(a, uint32(hl)+48)))
	if vv < Px {
		goto md
	}
	Py = Px
me:
	if uint32(od) <= uint32(Py) {
		goto mf
	}
	m.StepsLeft = b - 1
	Pz = Fn16376(m, hl, 0, od, dr)
	a = m.M
	b = m.StepsLeft
	aIE = m.ExcPending
	if aIE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Pz
	if Pz != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
mg:
	aIF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aIF != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aIG = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+17)))
	if aIG&64 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	m.StepsLeft = b - 1
	aIH = Fn16360(m, dr)
	a = m.M
	b = m.StepsLeft
	aII = m.ExcPending
	if aII != 0 {
		goto a
	}
	if aIH == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	at = f
	au = c
	av = d
	ar = e
	aw = g
	ax = i
	ay = j
	az = h
	goto e
g1:
	aH5 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aH6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hk = aH5 + aH6*40
	aH7 = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+17)))
	if aH7&144 != 0 {
		goto mh
	}
	aH9 = 4
	*(*uint16)(unsafe.Add(a, uint32(hk)+16)) = uint16(aH9)
mi:
	aIa = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aIb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(aIa+aIb<<2)))
	aIc = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+2)))
	if aIc != 0 {
		goto mj
	}
	aIe = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+3)))
	if aIe != 0 {
		vu = ec + 56
		goto cv
	}
	vt = *(*int32)(unsafe.Add(a, uint32(ec)+36))
	aIf = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if aIf == 2 {
		goto mk
	}
	aIm = int32(*(*uint8)(unsafe.Add(a, uint32(vt))))
	if aIm == 0 {
		goto ml
	}
	m.StepsLeft = b - 1
	Ps = Fn16570(m, ec)
	a = m.M
	b = m.StepsLeft
	aIn = m.ExcPending
	if aIn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Ps
	if Ps != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
mm:
	aIo = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+2)))
	if aIo != 0 {
		goto mn
	}
	Pt = *(*int32)(unsafe.Add(a, uint32(ec)+36))
	m.StepsLeft = b - 1
	Fn16375(m, Pt)
	a = m.M
	b = m.StepsLeft
	aIq = m.ExcPending
	if aIq != 0 {
		goto a
	}
	vu = Pt + 32
cv:
	a0s = *(*int64)(unsafe.Add(a, uint32(vu)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = a0s
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
g2:
	aH2 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aH3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH4 = *(*int32)(unsafe.Add(a, uint32(aH2+aH3<<2)))
	*(*int32)(unsafe.Add(a, uint32(aH4)+24)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
g3:
	aHR = *(*int32)(unsafe.Add(a, uint32(f)+96))
	Pm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Pn = *(*int32)(unsafe.Add(a, uint32(aHR+Pm<<2)))
	if Pn == 0 {
		goto mo
	}
	ff = Pn
mp:
	aHW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Po = 0
	*(*int32)(unsafe.Add(a, uint32(ff)+24)) = Po
	*(*uint8)(unsafe.Add(a, uint32(ff)+2)) = uint8(base.B2i32(aHW == Po))
	aHX = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	switch aHX {
	case 0:
		goto mq
	default:
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	case 3:
		goto mr
	}
fL:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	aHH = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aHI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(aHH+aHI<<2)))
	oc = *(*int32)(unsafe.Add(a, uint32(jF)+36))
	if aT == 139 {
		goto ms
	}
	aHK = int32(*(*uint8)(unsafe.Add(a, uint32(oc))))
	if aHK != 0 {
		goto cw
	}
	Pj = 0
	aHL = int32(*(*uint8)(unsafe.Add(a, uint32(oc)+1)))
	if aHL&8 != 0 {
		Pk = Pj
		vr = Pj
		goto mt
	}
cw:
	m.StepsLeft = b - 1
	aHM = Fn16599(m, oc, c+528)
	a = m.M
	b = m.StepsLeft
	aHN = m.ExcPending
	if aHN != 0 {
		goto a
	}
	aHO = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Pk = aHM
	vr = aHO
mt:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Pk
	Pl = 0
	*(*uint8)(unsafe.Add(a, uint32(jF)+3)) = uint8(Pl)
	*(*uint8)(unsafe.Add(a, uint32(jF)+2)) = uint8(vr)
	*(*int32)(unsafe.Add(a, uint32(jF)+24)) = Pl
	aHP = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aHP != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aHQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aHQ <= 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	if vr != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fM:
	aHu = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aHv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aHw = *(*int32)(unsafe.Add(a, uint32(aHu+aHv<<2)))
	hi = *(*int32)(unsafe.Add(a, uint32(aHw)+36))
	m.StepsLeft = b - 1
	O3 = Fn16374(m, hi, c+528)
	a = m.M
	b = m.StepsLeft
	aHx = m.ExcPending
	if aHx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = O3
	if O3 != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aHy = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if aHy == 0 {
		goto mu
	}
	yI = -1
mv:
	a0q = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	if yI < a0q {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	a0r = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	if yI <= a0r {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
bN:
	aGf = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aGg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(aGf+aGg<<2)))
	aGh = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	NJ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = NJ
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+36))
	if aGh == NJ {
		goto mw
	}
	m.StepsLeft = b - 1
	aHc = Fn16374(m, cX, c+504)
	a = m.M
	b = m.StepsLeft
	aHd = m.ExcPending
	if aHd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aHc
	Ou = 0
	*(*uint8)(unsafe.Add(a, uint32(cW)+3)) = uint8(Ou)
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = Ou
	aHe = *(*int32)(unsafe.Add(a, uint32(c)+512))
	fa = f
	ea = c
	oa = aHe
	eb = d
	fb = e
	g8 = k
	g9 = l
	fc = g
	ob = cW
	ha = n
	hb = u
	fd = i
	hc = t
	hd = o
	he = p
	hf = q
	hg = r
	hh = s
	fE = j
	fF = h
aS:
	if oa != 0 {
		O = fa
		P = ea
		Q = eb
		R = fb
		S = fc
		T = fd
		U = fE
		V = fF
		goto c
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(ea)+504))
	*(*uint8)(unsafe.Add(a, uint32(ob)+2)) = uint8(O2)
	aHt = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if aHt <= 0 {
		v = fa
		w = ea
		x = eb
		y = fb
		z = g8
		A = g9
		B = fc
		C = ha
		D = hb
		E = fd
		F = hc
		G = hd
		H = he
		I = hf
		J = hg
		K = hh
		L = fE
		N = fF
		goto b
	}
	if O2 != 0 {
		Y = fa
		Z = ea
		aa = eb
		ab = fb
		ac = g8
		ad = g9
		X = fc
		ae = ha
		af = hb
		ag = fd
		ah = hc
		ai = hd
		aj = he
		ak = hf
		al = hg
		am = hh
		an = fE
		ao = fF
		goto d
	}
	v = fa
	w = ea
	x = eb
	y = fb
	z = g8
	A = g9
	B = fc
	C = ha
	D = hb
	E = fd
	F = hc
	G = hd
	H = he
	I = hf
	J = hg
	K = hh
	L = fE
	N = fF
	goto b
fN:
	aGe = *(*int32)(unsafe.Add(a, uint32(f)+172))
	*(*int32)(unsafe.Add(a, uint32(f)+172)) = aGe + 1
	goto bN
fO:
	aF9 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aGa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aGb = *(*int32)(unsafe.Add(a, uint32(aF9+aGa<<2)))
	NH = *(*int32)(unsafe.Add(a, uint32(aGb)+36))
	aGc = int32(*(*uint8)(unsafe.Add(a, uint32(NH))))
	if aGc == 0 {
		goto mx
	}
	m.StepsLeft = b - 1
	n2 = Fn16593(m, NH)
	a = m.M
	b = m.StepsLeft
	aGd = m.ExcPending
	if aGd != 0 {
		goto a
	}
	NI = 0
	if base.B2i32(n2 == NI)|base.B2i32(n2 == 16) == NI {
		goto my
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	if n2 == 16 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	aF8 = 1
	*(*uint8)(unsafe.Add(a, uint32(NG)+2)) = uint8(aF8)
	ca = d
	cI = k
	cb = g
	goto i
cy:
	*(*int32)(unsafe.Add(a, uint32(g2)+24)) = 0
	NG = g2
	goto cx
cz:
	aF5 = 0
	*(*uint8)(unsafe.Add(a, uint32(NE)+2)) = uint8(aF5)
	aF6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	NF = r + aF6<<2
	aF7 = *(*int32)(unsafe.Add(a, uint32(NF)))
	*(*int32)(unsafe.Add(a, uint32(NF))) = aF7 + 1
	goto w
ae:
	*(*int32)(unsafe.Add(a, uint32(g5)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = g4
	if g4 == 101 {
		NG = g5
		goto cx
	}
	if g4 != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	NE = g5
	goto cz
cA:
	ND = 0
	*(*int32)(unsafe.Add(a, uint32(u8)+24)) = ND
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ND
	NE = u8
	goto cz
fP:
	aFF = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aFG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(aFF+aFG<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+36))
	aFH = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+64)))
	if aFH != 0 {
		goto mz
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(g3)+40))
	aFL = *(*int32)(unsafe.Add(a, uint32(u7)+4))
	*(*int32)(unsafe.Add(a, uint32(g3)+40)) = aFL
	NB = 0
	*(*int32)(unsafe.Add(a, uint32(u7)+4)) = NB
	aFM = *(*int32)(unsafe.Add(a, uint32(g3)+44))
	if aFM == NB {
		goto mA
	}
mB:
	aF4 = *(*int32)(unsafe.Add(a, uint32(g3)+40))
	if aF4 == 0 {
		goto cy
	}
	u8 = g2
	goto cA
fQ:
	aFu = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aFv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(aFu+aFv<<2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(u5)+36))
	aFw = 0
	*(*uint16)(unsafe.Add(a, uint32(d8)+50)) = uint16(aFw)
	aFx = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+1)))
	aFy = aFx & 241
	*(*uint8)(unsafe.Add(a, uint32(d8)+1)) = uint8(aFy)
	aFz = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if aFz != 0 {
		goto cB
	}
	NA = int32(*(*uint16)(unsafe.Add(a, uint32(d8)+70)))
	if NA == 0 {
		goto cB
	}
	aFA = *(*int32)(unsafe.Add(a, uint32(d8)+116))
	aFB = int32(*(*uint8)(unsafe.Add(a, uint32(aFA)+8)))
	if aFB != 0 {
		goto mC
	}
cB:
	m.StepsLeft = b - 1
	aFC = Fn16591(m, d8)
	a = m.M
	b = m.StepsLeft
	aFD = m.ExcPending
	if aFD != 0 {
		goto a
	}
	g4 = aFC
	g5 = u5
	goto ae
fR:
	aFp = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aFq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Nz = *(*int32)(unsafe.Add(a, uint32(aFp+aFq<<2)))
	aFr = *(*int32)(unsafe.Add(a, uint32(Nz)+36))
	m.StepsLeft = b - 1
	aFs = Fn16373(m, aFr)
	a = m.M
	b = m.StepsLeft
	aFt = m.ExcPending
	if aFt != 0 {
		goto a
	}
	g4 = aFs
	g5 = Nz
	goto ae
g4:
	aFd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n1 = k + aFd*40
	aFe = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aFf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u3 = *(*int32)(unsafe.Add(a, uint32(aFe+aFf<<2)))
	Nu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if Nu&1 != 0 {
		goto mD
	}
mE:
	aFg = int32(*(*uint8)(unsafe.Add(a, uint32(n1)+17)))
	if aFg&4 == 0 {
		goto mF
	}
	m.StepsLeft = b - 1
	Nv = Fn16355(m, n1)
	a = m.M
	b = m.StepsLeft
	aFh = m.ExcPending
	if aFh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Nv
	if Nv != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aFi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	u4 = aFi
mG:
	aFj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = k + aFj*40
	a0k = int64(*(*int32)(unsafe.Add(a, uint32(n1)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = a0k
	aFk = *(*int32)(unsafe.Add(a, uint32(n1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = aFk
	aFl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint16)(unsafe.Add(a, uint32(c)+552)) = uint16(aFl)
	aFm = *(*int32)(unsafe.Add(a, uint32(u3)+36))
	if u4&16 != 0 {
		goto mH
	}
	Nw = 0
mI:
	m.StepsLeft = b - 1
	Nx = Fn16590(m, aFm, c+528, u4&138, Nw)
	a = m.M
	b = m.StepsLeft
	aFo = m.ExcPending
	if aFo != 0 {
		goto a
	}
	Ny = 0
	*(*int32)(unsafe.Add(a, uint32(u3)+24)) = Ny
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Nx
	if Nx == Ny {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
g5:
	aEN = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aEO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aEP = *(*int32)(unsafe.Add(a, uint32(aEN+aEO<<2)))
	aEQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e7 = k + aEQ*40
	aER = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+17)))
	if aER&4 == 0 {
		goto mJ
	}
	m.StepsLeft = b - 1
	M8 = Fn16355(m, e7)
	a = m.M
	b = m.StepsLeft
	aES = m.ExcPending
	if aES != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = M8
	if M8 != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
mK:
	M9 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	Na = int32(*(*int8)(unsafe.Add(a, uint32(M9)+1)))
	Nb = Na & 255
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = Nb
	aB = *(*int32)(unsafe.Add(a, uint32(aEP)+36))
	if Na < 0 {
		goto mL
	}
	jA = Nb
mM:
	if uint32(jA-1) <= 8 {
		goto mN
	}
	Nl = 0
	if base.B2i32(jA&1 == Nl)|base.B2i32(jA < 11) == Nl {
		goto mO
	}
	aE0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+68)) = uint8(aE0)
aT:
	nX = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	Nm = nX
	YC = base.I64_extend_i32_s(nX)
mP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = Nm + 1
	YD = int64(uint64(YC) >> 7)
	if YD != 0 {
		Nm = nY
		YC = YD
		goto mP
	}
	Nn = nX + 8
	YE = base.I64_extend_i32_u(Nn)
	g1 = 0
	uV = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if uV == g1 {
		e8 = g1
		goto T
	}
	aE1 = *(*int32)(unsafe.Add(a, uint32(aB)+44))
	if aE1 != 0 {
		goto mQ
	}
	YG = *(*int64)(unsafe.Add(a, uint32(aB)+48))
	if base.I64_extend_i32_s(uV) < YG {
		goto cC
	}
	a0h = int64(*(*int32)(unsafe.Add(a, uint32(aB))))
	if YG <= a0h {
		e8 = g1
		goto T
	}
	aE2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if aE2 == 0 {
		e8 = g1
		goto T
	}
cC:
	m.StepsLeft = b - 1
	aE3 = Fn16589(m, aB)
	a = m.M
	b = m.StepsLeft
	aE4 = m.ExcPending
	if aE4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+48)) = 0
	e8 = aE3
T:
	a0i = *(*int64)(unsafe.Add(a, uint32(aB)+48))
	*(*int64)(unsafe.Add(a, uint32(aB)+48)) = a0i + base.I64_extend_i32_s(nY)
	aE5 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aE5 < nY {
		goto mR
	}
mS:
	nZ = *(*int32)(unsafe.Add(a, uint32(aB)+44))
	if nZ != 0 {
		goto mT
	}
	m.StepsLeft = b - 1
	u2 = Fn16244(m, YE)
	a = m.M
	b = m.StepsLeft
	aE9 = m.ExcPending
	if aE9 != 0 {
		goto a
	}
	if u2 == 0 {
		goto cD
	}
	aFa = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	*(*int32)(unsafe.Add(a, uint32(u2)+4)) = aFa
	jB = u2
cE:
	Nt = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if Nt != 0 {
		goto mU
	}
mV:
	aFc = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	*(*int32)(unsafe.Add(a, uint32(jB))) = aFc
	*(*int32)(unsafe.Add(a, uint32(aB)+40)) = jB
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = e8
	if e8 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
g6:
	aEi = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+550)) = uint8(aEi)
	aEj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	*(*uint16)(unsafe.Add(a, uint32(c)+548)) = uint16(aEj)
	aEk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = k + aEk*40
	aEl = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aEm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(aEl+aEm<<2)))
	aEn = *(*int32)(unsafe.Add(a, uint32(nV)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = aEn
	dq = *(*int32)(unsafe.Add(a, uint32(nV)+36))
	MQ = c + 528
	MR = c + 640
	m.StepsLeft = b - 1
	MS = Fn16587(m, dq, MQ, MR)
	a = m.M
	b = m.StepsLeft
	aEo = m.ExcPending
	if aEo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = MS
	if MS != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aEp = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if aEp == 0 {
		goto cF
	}
	aEq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+152)))
	if aEq == 1 {
		goto S
	}
	aEr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	MT = Fn16576(m, dq, aEr, MQ, MR, 0)
	a = m.M
	b = m.StepsLeft
	aEs = m.ExcPending
	if aEs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = MT
	if MT != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aEt = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if aEt == 0 {
		goto cF
	}
	a0f = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if a0f&268435457 != 1 {
		goto mW
	}
	*(*int64)(unsafe.Add(a, uint32(nV)+24)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
g7:
	aDm = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aDn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(aDm+aDn<<2)))
	aDo = *(*int32)(unsafe.Add(a, uint32(jw)+36))
	aDp = int32(*(*uint8)(unsafe.Add(a, uint32(aDo))))
	if aDp == 0 {
		goto mX
	}
	m.StepsLeft = b - 1
	Mk = Fn16570(m, jw)
	a = m.M
	b = m.StepsLeft
	aDq = m.ExcPending
	if aDq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Mk
	if Mk != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
mY:
	aDr = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+2)))
	if aDr == 0 {
		goto mZ
	}
	aEe = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uH = k + aEe*40
	aEf = int32(*(*uint8)(unsafe.Add(a, uint32(uH)+17)))
	if aEf&144 != 0 {
		goto m0
	}
	aEh = 1
	*(*uint16)(unsafe.Add(a, uint32(uH)+16)) = uint16(aEh)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
g8:
	aDi = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aDj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Mi = *(*int32)(unsafe.Add(a, uint32(aDi+aDj<<2)))
	aDk = int32(*(*uint8)(unsafe.Add(a, uint32(Mi)+3)))
	if aDk == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	m.StepsLeft = b - 1
	Mj = Fn16569(m, Mi)
	a = m.M
	b = m.StepsLeft
	aDl = m.ExcPending
	if aDl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Mj
	if Mj == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
fS:
	aC1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint16)(unsafe.Add(a, uint32(c)+660)) = uint16(aC1)
	if uint32(aT) < 42 {
		goto m1
	}
	L6 = 0
m2:
	*(*uint8)(unsafe.Add(a, uint32(c)+662)) = uint8(L6)
	aC2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = k + aC2*40
	aC3 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aC4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L7 = *(*int32)(unsafe.Add(a, uint32(aC3+aC4<<2)))
	aC5 = *(*int32)(unsafe.Add(a, uint32(L7)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = aC5
	gY = *(*int32)(unsafe.Add(a, uint32(L7)+36))
	m.StepsLeft = b - 1
	Fn16375(m, gY)
	a = m.M
	b = m.StepsLeft
	aC6 = m.ExcPending
	if aC6 != 0 {
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(gY)+44))
	if jv <= 0 {
		goto m3
	}
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = nS
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+544)) = uint16(nS)
	uu = *(*int32)(unsafe.Add(a, uint32(gY)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = uu
	aC8 = *(*int32)(unsafe.Add(a, uint32(gY)+116))
	aC9 = *(*int32)(unsafe.Add(a, uint32(aC8)+60))
	uv = aC9 - uu
	if nS < uv {
		goto m4
	}
	L9 = nS
m5:
	Ma = int32(*(*uint16)(unsafe.Add(a, uint32(gY)+48)))
	if uv < Ma {
		goto m6
	}
	Mb = Ma
m7:
	if uint32(jv) <= uint32(Mb) {
		goto m8
	}
	m.StepsLeft = b - 1
	Mc = Fn16376(m, gY, 0, jv, c+528)
	a = m.M
	b = m.StepsLeft
	aDb = m.ExcPending
	if aDb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Mc
	if Mc != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aDc = *(*int32)(unsafe.Add(a, uint32(c)+536))
	aDd = *(*int32)(unsafe.Add(a, uint32(c)+540))
	Md = aDd
	Me = aDc
m9:
	m.StepsLeft = b - 1
	Mf = Fn16586(m, Md, Me, c+640, 0)
	a = m.M
	b = m.StepsLeft
	aDe = m.ExcPending
	if aDe != 0 {
		goto a
	}
	aDf = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aDf != 0 {
		goto na
	}
nb:
	Mg = 1
	aDh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aDh&Mg != 0 {
		goto nc
	}
	Mh = 0 - Mf
nd:
	if 0 < Mh {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
g9:
	aBX = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if aBX != 0 {
		goto q
	}
	aBY = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aBZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gU = aBY + aBZ*40
	aB0 = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+17)))
	if aB0&144 != 0 {
		goto ne
	}
	aB2 = 4
	*(*uint16)(unsafe.Add(a, uint32(gU)+16)) = uint16(aB2)
nf:
	Lv = 1
	*(*uint16)(unsafe.Add(a, uint32(gU)+16)) = uint16(Lv)
	aB3 = *(*int32)(unsafe.Add(a, uint32(e)+212))
	aB4 = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if aB4+Lv < aB3 {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	aB6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	up = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(aB6+up<<4)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Lw = c + 528
	aB7 = m.G0
	b7 = aB7 - 32
	m.G0 = b7
	cD = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	aB8 = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = aB8
	aB9 = *(*int32)(unsafe.Add(a, uint32(cD)+48))
	if uint32(aB9) < uint32(d4) {
		goto nh
	}
	m.StepsLeft = b - 1
	Ly = Fn16585(m, gV, d4, 0)
	a = m.M
	b = m.StepsLeft
	aCb = m.ExcPending
	if aCb != 0 {
		goto a
	}
	if Ly != 0 {
		b8 = Ly
		goto h
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(cD)))
	aCc = *(*int32)(unsafe.Add(a, uint32(Lz)+220))
	m.StepsLeft = b - 1
	LA = m.T0[aCc].(func(*base.Module, int32, int32, int32, int32) int32)(m, Lz, d4, b7+28, 0)
	a = m.M
	b = m.StepsLeft
	aCd = m.ExcPending
	if aCd != 0 {
		goto a
	}
	if LA != 0 {
		b8 = LA
		goto h
	}
	uq = *(*int32)(unsafe.Add(a, uint32(b7)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(uq)+8))
	aCe = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if aCe != d4 {
		goto ni
	}
nj:
	*(*int32)(unsafe.Add(a, uint32(Lw))) = 0
	aCg = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+17)))
	if aCg != 0 {
		goto nk
	}
	aCQ = *(*int32)(unsafe.Add(a, uint32(bM)+52))
	aCR = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	m.StepsLeft = b - 1
	LV = Fn16626(m, aCQ, bM, aCR)
	a = m.M
	b = m.StepsLeft
	aCS = m.ExcPending
	if aCS != 0 {
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	aCT = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+28)))
	if aCT&32 != 0 {
		goto nl
	}
	m.StepsLeft = b - 1
	Fn16289(m, ju)
	a = m.M
	b = m.StepsLeft
	aCW = m.ExcPending
	if aCW != 0 {
		goto a
	}
	b8 = LV
h:
	m.G0 = b7 + 32
	aCX = 4
	*(*uint16)(unsafe.Add(a, uint32(gU)+16)) = uint16(aCX)
	nR = *(*int32)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(gU))) = base.I64_extend_i32_s(nR)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = b8
	if b8 != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	if nR == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	LW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aCY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	LX = *(*int32)(unsafe.Add(a, uint32(aCY+up<<4)+12))
	LY = *(*int32)(unsafe.Add(a, uint32(LX)+16))
	if LY != 0 {
		goto nm
	}
nn:
	L2 = *(*int32)(unsafe.Add(a, uint32(LX)+32))
	if L2 != 0 {
		goto no
	}
np:
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = up + 1
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ha:
	aBV = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if aBV < 2 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aBW = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(aBW)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 6
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hb:
	Lj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Lk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Ll = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Ll != 0 {
		goto nq
	}
nr:
	uo = 0
cG:
	if uo == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aBU = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(aBU)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 6
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hc:
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = 0
	aBD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aBE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aBF = *(*int32)(unsafe.Add(a, uint32(aBD+aBE<<4)+4))
	aBG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Lh = Fn16585(m, aBF, aBG, c+528)
	a = m.M
	b = m.StepsLeft
	aBH = m.ExcPending
	if aBH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Lh
	un = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if un == 0 {
		goto cH
	}
	Yi = *(*int64)(unsafe.Add(a, uint32(c)+528))
	aZN = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = Yi + aZN
	if un <= 0 {
		goto cH
	}
	Li = k + un*40
	aZO = *(*int64)(unsafe.Add(a, uint32(Li)))
	*(*int64)(unsafe.Add(a, uint32(Li))) = aZO + Yi
cH:
	if Lh == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hd:
	aBw = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aBx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Lf = *(*int32)(unsafe.Add(a, uint32(aBw+aBx<<2)))
	um = *(*int32)(unsafe.Add(a, uint32(Lf)+36))
	aBy = int32(*(*uint8)(unsafe.Add(a, uint32(Lf))))
	if aBy == 1 {
		goto ns
	}
	aBA = *(*int32)(unsafe.Add(a, uint32(um)+8))
	aBB = *(*int32)(unsafe.Add(a, uint32(um)+64))
	m.StepsLeft = b - 1
	Lg = Fn16585(m, aBA, aBB, 0)
	a = m.M
	b = m.StepsLeft
	aBC = m.ExcPending
	if aBC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Lg
	if Lg == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
he:
	aBm = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aBn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nK = aBm + aBn*40
	aBo = int32(*(*uint8)(unsafe.Add(a, uint32(nK)+17)))
	if aBo&144 != 0 {
		goto nt
	}
	aBq = 4
	*(*uint16)(unsafe.Add(a, uint32(nK)+16)) = uint16(aBq)
nu:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	aBr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aBs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aBt = *(*int32)(unsafe.Add(a, uint32(aBr+aBs<<4)+4))
	aBu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Le = Fn16584(m, aBt, c+528, aBu)
	a = m.M
	b = m.StepsLeft
	aBv = m.ExcPending
	if aBv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Le
	if Le != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aZM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+528)))
	*(*int64)(unsafe.Add(a, uint32(nK))) = aZM
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hf:
	aA9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	K9 = 1
	aBa = aA9 + K9
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(aBa)
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	aBb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+90)))
	aBc = *(*int32)(unsafe.Add(a, uint32(e)+372))
	La = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if La&K9 != 0 {
		goto nv
	}
nw:
	aBd = *(*int32)(unsafe.Add(a, uint32(e)+504))
	if La&2 != 0 {
		goto nx
	}
ny:
	aBf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Lc = 0
	m.StepsLeft = b - 1
	Ld = Fn16288(m, e, aBf, Lc, Lc, c+528)
	a = m.M
	b = m.StepsLeft
	aBg = m.ExcPending
	if aBg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = aBc
	*(*int32)(unsafe.Add(a, uint32(e)+504)) = aBd
	*(*uint8)(unsafe.Add(a, uint32(e)+90)) = uint8(aBb)
	aBh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	aBi = aBh - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(aBi)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Ld
	ul = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if Ld|ul == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = ul
	m.StepsLeft = b - 1
	Fn16297(m, f, 8515931, c+272)
	a = m.M
	b = m.StepsLeft
	aBj = m.ExcPending
	if aBj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16245(m, ul)
	a = m.M
	b = m.StepsLeft
	aBk = m.ExcPending
	if aBk != 0 {
		goto a
	}
	aBl = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aBl != 7 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	at = f
	au = c
	av = d
	ar = e
	aw = g
	ax = i
	ay = j
	az = h
	goto e
hg:
	aAG = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if aAG != 0 {
		goto q
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aAH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aAH == 0 {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = jq
	aAS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K3 = aAS + jq<<4
	aAT = *(*int32)(unsafe.Add(a, uint32(K3)+4))
	aAU = *(*int32)(unsafe.Add(a, uint32(aAT)+4))
	aAV = *(*int32)(unsafe.Add(a, uint32(aAU)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = aAV
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n
	aAW = *(*int32)(unsafe.Add(a, uint32(K3)))
	aAX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = aAX
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = aAW
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 8528869
	m.StepsLeft = b - 1
	ui = Fn16394(m, e, 8717426, c+304)
	a = m.M
	b = m.StepsLeft
	aAY = m.ExcPending
	if aAY != 0 {
		goto a
	}
	if ui == 0 {
		goto nA
	}
	aAZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+201)) = uint8(aAZ)
	uj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = uj
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = uj
	m.StepsLeft = b - 1
	K4 = Fn16288(m, e, ui, 10720, c+528, uj)
	a = m.M
	b = m.StepsLeft
	aA0 = m.ExcPending
	if aA0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = K4
	if K4 != 0 {
		goto cI
	}
	K5 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = K5
	aA1 = *(*int32)(unsafe.Add(a, uint32(c)+548))
	if K5|aA1 != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 105428
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 8557890
	m.StepsLeft = b - 1
	Fn16233(m, 11, 8777808, c+288)
	a = m.M
	b = m.StepsLeft
	aA2 = m.ExcPending
	if aA2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 11
cI:
	m.StepsLeft = b - 1
	Fn16464(m, e, ui)
	a = m.M
	b = m.StepsLeft
	aA3 = m.ExcPending
	if aA3 != 0 {
		goto a
	}
	aA4 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+201)) = uint8(aA4)
	aA5 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	K6 = aA5
nB:
	if K6 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
nC:
	m.StepsLeft = b - 1
	Fn16320(m, e)
	a = m.M
	b = m.StepsLeft
	aA6 = m.ExcPending
	if aA6 != 0 {
		goto a
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K7 != 0 {
		goto nD
	}
nE:
	aA8 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aA8 != 7 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	at = f
	au = c
	av = d
	ar = e
	aw = g
	ax = i
	ay = j
	az = h
	goto e
hi:
	aAD = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if aAD != 0 {
		goto q
	}
	aAE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	KZ = Fn16582(m, e, aAE)
	a = m.M
	b = m.StepsLeft
	aAF = m.ExcPending
	if aAF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = KZ
	if KZ == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hj:
	aAo = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if aAo != 0 {
		goto q
	}
	KP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	KQ = KP << 4
	aAp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aAq = *(*int32)(unsafe.Add(a, uint32(KQ+aAp)+12))
	aAr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	nJ = Fn16443(m, aAq+8, aAr, 0)
	a = m.M
	b = m.StepsLeft
	aAs = m.ExcPending
	if aAs != 0 {
		goto a
	}
	if nJ == 0 {
		goto cJ
	}
	aAt = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if aAt == 0 {
		goto nF
	}
nG:
	m.StepsLeft = b - 1
	Fn16235(m, e, nJ)
	a = m.M
	b = m.StepsLeft
	aAv = m.ExcPending
	if aAv != 0 {
		goto a
	}
cJ:
	aAw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ug = *(*int32)(unsafe.Add(a, uint32(aAw+KQ)+12))
	KS = int32(*(*uint16)(unsafe.Add(a, uint32(ug)+78)))
	if KS&2 != 0 {
		goto nH
	}
nI:
	aAC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aAC | 1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hk:
	aAe = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if aAe != 0 {
		goto q
	}
	aAf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aAg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aAh = *(*int32)(unsafe.Add(a, uint32(aAf+aAg<<4)+12))
	aAi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	e6 = Fn16443(m, aAh+24, aAi, 0)
	a = m.M
	b = m.StepsLeft
	aAj = m.ExcPending
	if aAj != 0 {
		goto a
	}
	if e6 != 0 {
		goto nJ
	}
nK:
	aAn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aAn | 1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hl:
	azY = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if azY != 0 {
		goto q
	}
	azZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az1 = *(*int32)(unsafe.Add(a, uint32(azZ+az0<<4)+12))
	az2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	e5 = Fn16443(m, az1+40, az2, 0)
	a = m.M
	b = m.StepsLeft
	az3 = m.ExcPending
	if az3 != 0 {
		goto a
	}
	if e5 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	jp = *(*int32)(unsafe.Add(a, uint32(e5)+28))
	az4 = *(*int32)(unsafe.Add(a, uint32(e5)+24))
	if jp != az4 {
		goto U
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(t7))))
	if Ku == 0 {
		goto nL
	}
	Kv = Ku
	t8 = t7 + 1
	Kw = 0
nM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kx = (Kw + Kv&223) * -1640531535
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(t8))))
	if Ky != 0 {
		Kv = Ky
		t8 = t8 + 1
		Kw = Kx
		goto nM
	}
	t9 = Kx
nN:
	Kz = *(*int32)(unsafe.Add(a, uint32(jp)+20))
	if Kz != 0 {
		goto nO
	}
	KB = jp + 12
	KC = jp + 16
nP:
	KD = 13710644
	KE = *(*int32)(unsafe.Add(a, uint32(KB)))
	if KE == 0 {
		ud = KD
		goto aU
	}
	KF = KC
	KG = KE
nQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = *(*int32)(unsafe.Add(a, uint32(KF)))
	az7 = *(*int32)(unsafe.Add(a, uint32(nF)+16))
	if t9 != az7 {
		goto cK
	}
	az8 = *(*int32)(unsafe.Add(a, uint32(nF)+12))
	ua = az8
	ub = t7
nR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(ua))))
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(ub))))
	if uc == KH {
		goto nS
	}
	az9 = int32(*(*uint8)(unsafe.Add(a, uint32(uc)+uint32(_consts[7]))))
	aAa = int32(*(*uint8)(unsafe.Add(a, uint32(KH)+uint32(_consts[7]))))
	if az9 != aAa {
		goto cK
	}
nT:
	KI = 1
	ua = ua + KI
	ub = ub + KI
	goto nR
hm:
	ayd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dp = k + ayd*40
	aye = *(*int32)(unsafe.Add(a, uint32(dp)))
	ayf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ayg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	JJ = *(*int32)(unsafe.Add(a, uint32(ayf+ayg<<4)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(JJ)+4))
	ayh = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	JK = 0
	jo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nw = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	if nw == JK {
		goto nU
	}
	JL = JK
nV:
	ayj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZI = *(*int64)(unsafe.Add(a, uint32(ayh)+32))
	ayk = *(*int32)(unsafe.Add(a, uint32(JJ)))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ayk
	JM = 0
	base.MemoryFill(m, o, JM, int32(88))
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = e
	ayl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+713)) = uint8(ayl)
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = aye + 1
	aym = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = aym
	tO = *(*int32)(unsafe.Add(a, uint32(aX)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = tO
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = c + 528
	if tO == JM {
		goto u
	}
	tP = int32(uint32(tO)>>3) + 1
	m.StepsLeft = b - 1
	tQ = Fn16244(m, base.I64_extend_i32_u(tP))
	a = m.M
	b = m.StepsLeft
	ayn = m.ExcPending
	if ayn != 0 {
		goto a
	}
	if tQ == 0 {
		goto nW
	}
	if tP != 0 {
		goto nX
	}
nY:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = tQ
	ayp = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	m.StepsLeft = b - 1
	JN = Fn16244(m, base.I64_extend_i32_u(ayp<<1))
	a = m.M
	b = m.StepsLeft
	ayq = m.ExcPending
	if ayq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = JN
	if JN != 0 {
		goto nZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 7
	ayr = *(*int32)(unsafe.Add(a, uint32(c)+660))
	if ayr != 0 {
		goto u
	}
n0:
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 1
u:
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+716))
	if t3 != 0 {
		goto n1
	}
n2:
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if t4 != 0 {
		goto n3
	}
n4:
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+660))
	if t5 == 0 {
		goto n5
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(c)+696))
	if Kr == 0 {
		goto aV
	}
	azG = *(*int32)(unsafe.Add(a, uint32(c)+708))
	Ks = 0
	*(*uint8)(unsafe.Add(a, uint32(Kr+azG))) = uint8(Ks)
	azH = *(*int32)(unsafe.Add(a, uint32(c)+704))
	if azH == Ks {
		goto aV
	}
	azI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+713)))
	if azI&4 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	azJ = Fn16261(m, p)
	a = m.M
	b = m.StepsLeft
	azK = m.ExcPending
	if azK != 0 {
		goto a
	}
	nE = azJ
cL:
	t6 = dp + 40
	azM = *(*int32)(unsafe.Add(a, uint32(c)+664))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = azM
	azN = int32(*(*uint8)(unsafe.Add(a, uint32(dp+57))))
	if azN&144 != 0 {
		goto n6
	}
	azP = 1
	*(*uint16)(unsafe.Add(a, uint32(dp+56))) = uint16(azP)
n7:
	if t5 != 0 {
		goto n8
	}
n9:
	azT = int32(*(*uint8)(unsafe.Add(a, uint32(dp+56))))
	if azT&2 == 0 {
		goto oa
	}
	azU = int32(*(*uint8)(unsafe.Add(a, uint32(dp+58))))
	if azU == l {
		ca = d
		cI = k
		cb = g
		goto i
	}
	m.StepsLeft = b - 1
	azV = Fn16365(m, t6, l)
	a = m.M
	b = m.StepsLeft
	azW = m.ExcPending
	if azW != 0 {
		goto a
	}
	ca = d
	cI = k
	cb = g
	goto i
fU:
	ax1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+152)))
	if ax1 == 1 {
		goto S
	}
	ax2 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ax3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(ax2+ax3<<2)))
	pA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = pA
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = pA
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = pA
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = pA
	ax4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax5 = int32(*(*uint16)(unsafe.Add(a, uint32(ax4)+52)))
	*(*uint16)(unsafe.Add(a, uint32(c)+548)) = uint16(ax5)
	ax6 = *(*int32)(unsafe.Add(a, uint32(tN)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = ax6
	ax7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = k + ax7*40
	ax8 = *(*int32)(unsafe.Add(a, uint32(tN)+36))
	ax9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	JI = Fn16576(m, ax8, ax9, c+528, c+640, 1)
	a = m.M
	b = m.StepsLeft
	aya = m.ExcPending
	if aya != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = JI
	ayb = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if JI|ayb != 0 {
		goto ob
	}
	ayc = 0
	*(*uint8)(unsafe.Add(a, uint32(tN)+2)) = uint8(ayc)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hn:
	axU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	axV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tM = k + axV*40
	axW = int32(*(*uint8)(unsafe.Add(a, uint32(tM)+16)))
	if axW&16 == 0 {
		goto oc
	}
od:
	axZ = *(*int32)(unsafe.Add(a, uint32(tM)+8))
	aZH = *(*int64)(unsafe.Add(a, uint32(k+axU*40)))
	m.StepsLeft = b - 1
	Fn16575(m, axZ, aZH)
	a = m.M
	b = m.StepsLeft
	ax0 = m.ExcPending
	if ax0 != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fV:
	axH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jm = k + axH*40
	Jc = int32(*(*uint16)(unsafe.Add(a, uint32(jm)+16)))
	if Jc&16 != 0 {
		goto oe
	}
	JH = Jc
of:
	if JH&36864 != 0 {
		goto og
	}
	axP = 1
	*(*uint16)(unsafe.Add(a, uint32(jm)+16)) = uint16(axP)
	goto w
fW:
	aw6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	na = k + aw7*40
	aw8 = int32(*(*uint8)(unsafe.Add(a, uint32(na)+16)))
	if aw8&16 == 0 {
		goto oh
	}
oi:
	Ic = k + aw6*40
	if m9 != 0 {
		goto oj
	}
ok:
	axF = *(*int32)(unsafe.Add(a, uint32(na)+8))
	aZF = *(*int64)(unsafe.Add(a, uint32(Ic)))
	m.StepsLeft = b - 1
	Fn16575(m, axF, aZF)
	a = m.M
	b = m.StepsLeft
	axG = m.ExcPending
	if axG != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fX:
	awA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	awB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if awB == 0 {
		goto cM
	}
	HY = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if HY == 0 {
		goto cM
	}
	awC = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	sX = HY
ol:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	awD = *(*int32)(unsafe.Add(a, uint32(sX)+24))
	if awD == awC {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(sX)+4))
	if HZ != 0 {
		sX = HZ
		goto ol
	}
cM:
	awE = *(*int32)(unsafe.Add(a, uint32(f)+216))
	awF = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if awE < awF {
		goto om
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 1
	m.StepsLeft = b - 1
	Fn16297(m, f, 8547298, 0)
	a = m.M
	b = m.StepsLeft
	aw5 = m.ExcPending
	if aw5 != 0 {
		goto a
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
ho:
	awk = *(*int32)(unsafe.Add(a, uint32(f)+88))
	awl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cU = awk + awl*40
	awm = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+17)))
	if awm&144 != 0 {
		goto on
	}
	awp = 4
	*(*uint16)(unsafe.Add(a, uint32(cU)+16)) = uint16(awp)
	HW = 1
oo:
	sW = *(*int32)(unsafe.Add(a, uint32(f)+208))
	awq = *(*int32)(unsafe.Add(a, uint32(sW)+12))
	awr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HX = 40
	aws = *(*int32)(unsafe.Add(a, uint32(sW)+8))
	awt = *(*int32)(unsafe.Add(a, uint32(sW)+48))
	awu = *(*int32)(unsafe.Add(a, uint32(aws+awt*20)+4))
	je = awq + awr*HX + awu*HX
	if HW == 0 {
		goto op
	}
	aww = *(*int32)(unsafe.Add(a, uint32(je)+16))
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = aww
	aZy = *(*int64)(unsafe.Add(a, uint32(je)+8))
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = aZy
	aZz = *(*int64)(unsafe.Add(a, uint32(je)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = aZz
	awx = int32(*(*uint8)(unsafe.Add(a, uint32(je)+17)))
	if awx&32 != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	awy = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+16)))
	awz = awy&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(cU)+16)) = uint16(awz)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hp:
	awi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if awi != 0 {
		goto oq
	}
	X1 = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	awj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	if awj&8 != 0 {
		goto or
	}
	aZx = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aZx + X1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fY:
	awh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if awh != 0 {
		goto os
	}
	aZs = *(*int64)(unsafe.Add(a, uint32(f)+64))
	if aZs != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aZt = *(*int64)(unsafe.Add(a, uint32(e)+528))
	if aZt == 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hq:
	HR = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if HR != 0 {
		goto ot
	}
	HT = k
ou:
	avY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = HT + avY*40
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+16)))
	if dm&36 != 0 {
		goto ov
	}
	if dm&8 != 0 {
		goto ow
	}
	XZ = 0
	if dm&18 == 0 {
		e1 = dm
		fD = XZ
		goto C
	}
	avZ = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if avZ == 0 {
		e1 = dm
		fD = XZ
		goto C
	}
	av0 = m.G0
	HU = 16
	jc = av0 - HU
	m.G0 = jc
	*(*int64)(unsafe.Add(a, uint32(jc)+8)) = 0
	av1 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	av2 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	av3 = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+18)))
	m.StepsLeft = b - 1
	av4 = Fn16391(m, av1, jc+8, av2, av3)
	a = m.M
	b = m.StepsLeft
	aZm = *(*int64)(unsafe.Add(a, uint32(jc)+8))
	m.G0 = jc + HU
	av5 = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+16)))
	e1 = av5
	fD = aZm
C:
	*(*int64)(unsafe.Add(a, uint32(cf))) = fD
	av6 = e1&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(cf)+16)) = uint16(av6)
	av7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cg = k + av7*40
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+16)))
	if dn&36 != 0 {
		goto ox
	}
	if dn&8 != 0 {
		goto oy
	}
	X0 = 0
	if dn&18 == 0 {
		gD = dn
		eu = X0
		goto V
	}
	av9 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if av9 == 0 {
		gD = dn
		eu = X0
		goto V
	}
	awa = m.G0
	HV = 16
	jd = awa - HV
	m.G0 = jd
	*(*int64)(unsafe.Add(a, uint32(jd)+8)) = 0
	awb = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	awc = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	awd = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+18)))
	m.StepsLeft = b - 1
	awe = Fn16391(m, awb, jd+8, awc, awd)
	a = m.M
	b = m.StepsLeft
	aZo = *(*int64)(unsafe.Add(a, uint32(jd)+8))
	m.G0 = jd + HV
	awf = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+16)))
	gD = awf
	eu = aZo
V:
	*(*int64)(unsafe.Add(a, uint32(cg))) = eu
	awg = gD&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(cg)+16)) = uint16(awg)
	aZp = *(*int64)(unsafe.Add(a, uint32(cf)))
	if eu <= aZp {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(cf))) = eu
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
f3:
	avW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HQ = k + avW*40
	XY = *(*int64)(unsafe.Add(a, uint32(HQ)))
	if XY <= 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aZk = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	*(*int64)(unsafe.Add(a, uint32(HQ))) = XY - aZk
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
hr:
	avP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HP = 40
	avQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	avR = *(*int32)(unsafe.Add(a, uint32(f)+88))
	avS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jb = avR + avS*HP
	avT = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+17)))
	if avT&144 != 0 {
		goto oz
	}
	avV = 4
	*(*uint16)(unsafe.Add(a, uint32(jb)+16)) = uint16(avV)
oA:
	yr = *(*int64)(unsafe.Add(a, uint32(k+avP*HP)))
	if yr <= 0 {
		goto oB
	}
	ys = *(*int64)(unsafe.Add(a, uint32(k+avQ*40)))
	XV = 0
	if XV < ys {
		goto oC
	}
	XW = XV
oD:
	if yr^9223372036854775807 < ys {
		goto oE
	}
	XX = XW + yr
oF:
	*(*int64)(unsafe.Add(a, uint32(jb))) = XX
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
f4:
	avO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HO = k + avO*40
	yq = *(*int64)(unsafe.Add(a, uint32(HO)))
	if yq == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	if yq <= 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(HO))) = yq - 1
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
f5:
	avN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HN = k + avN*40
	XT = *(*int64)(unsafe.Add(a, uint32(HN)))
	if XT == int64(-9223372036854775807-1) {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	XU = XT - 1
	*(*int64)(unsafe.Add(a, uint32(HN))) = XU
	if XU == 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
cN:
	avo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m0 = k + avo*40
	avp = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if m0 == avp {
		goto oG
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = m0
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+26)))
	if dl == 0 {
		goto oH
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	sQ = dl & 3
	if sQ == 0 {
		goto oI
	}
	sR = 40
	sS = k + (Hx*sR + dl*sR) - sR
	sT = a5 + dl<<2 + 24
	Hy = sQ
oJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(sT))) = sS
	Hz = Hy - 1
	if Hz != 0 {
		sS = sS - 40
		sT = sT - 4
		Hy = Hz
		goto oJ
	}
	m1 = dl - sQ
oK:
	if uint32(dl) < 4 {
		m2 = dl
		goto aW
	}
	HA = 40
	gB = k + (m1*HA + Hx*HA) - 160
	gC = a5 + m1<<2
	HB = m1 + 4
oL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gC+20))) = gB + 80
	*(*int32)(unsafe.Add(a, uint32(gC+24))) = gB + 120
	HC = 16
	*(*int32)(unsafe.Add(a, uint32(gC+HC))) = gB + 40
	*(*int32)(unsafe.Add(a, uint32(gC+12))) = gB
	HD = 4
	HE = HB - HD
	if HD < HE {
		gB = gB - 160
		gC = gC - HC
		HB = HE
		goto oL
	}
	m2 = dl
aW:
	avr = *(*int32)(unsafe.Add(a, uint32(m0)+12))
	*(*int32)(unsafe.Add(a, uint32(m0)+12)) = avr + 1
	HF = 28
	avs = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	avt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if avt != 0 {
		goto oM
	}
	HG = 16
oN:
	avu = *(*int32)(unsafe.Add(a, uint32(avs+HG)))
	m.StepsLeft = b - 1
	m.T0[avu].(func(*base.Module, int32, int32, int32))(m, a5, m2&65535, a5+HF)
	a = m.M
	b = m.StepsLeft
	avv = m.ExcPending
	if avv != 0 {
		goto a
	}
	HH = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if HH == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	if 0 < HH {
		goto oO
	}
oP:
	avC = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+25)))
	if avC != 0 {
		goto oQ
	}
oR:
	m5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	avH = int32(*(*uint8)(unsafe.Add(a, uint32(m5)+17)))
	if avH&144 == 0 {
		goto oS
	}
oT:
	m.StepsLeft = b - 1
	Fn16353(m, m5)
	a = m.M
	b = m.StepsLeft
	avJ = m.ExcPending
	if avJ != 0 {
		goto a
	}
	avK = *(*int32)(unsafe.Add(a, uint32(a5)))
	HL = avK
oU:
	HM = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = HM
	avL = 1
	*(*uint16)(unsafe.Add(a, uint32(HL)+16)) = uint16(avL)
	avM = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if avM == HM {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hs:
	Hv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	Hw = (Hv<<2 + 35) & 524280
	m.StepsLeft = b - 1
	b5 = Fn16258(m, e, base.I64_extend_i32_u(Hw+40))
	a = m.M
	b = m.StepsLeft
	avj = m.ExcPending
	if avj != 0 {
		goto a
	}
	if b5 == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = mY
	mZ = Hw + b5
	*(*int32)(unsafe.Add(a, uint32(mZ)+24)) = mY
	*(*int32)(unsafe.Add(a, uint32(mZ)+20)) = e
	avk = 1
	*(*uint16)(unsafe.Add(a, uint32(mZ)+16)) = uint16(avk)
	*(*int32)(unsafe.Add(a, uint32(b5))) = mZ
	avl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint16)(unsafe.Add(a, uint32(b5)+26)) = uint16(Hv)
	avm = base.I32_div_s(d-g, int32(20))
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = avm
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = avl
	*(*uint8)(unsafe.Add(a, uint32(b5)+25)) = uint8(mY)
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(b5)+24)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = mY
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b5
	avn = 62119
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(avn)
	a5 = b5
	goto cN
hu:
	auZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mV = k + auZ*40
	Ho = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Ho != 0 {
		goto oV
	}
	au8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Hr = Fn16557(m, mV, au8)
	a = m.M
	b = m.StepsLeft
	au9 = m.ExcPending
	if au9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Hr
	cT = mV
	Hs = Hr
oW:
	if Hs != 0 {
		goto oX
	}
	avf = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+16)))
	if avf&2 == 0 {
		goto oY
	}
	avg = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+18)))
	if avg == l {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	m.StepsLeft = b - 1
	avh = Fn16365(m, cT, l)
	a = m.M
	b = m.StepsLeft
	avi = m.ExcPending
	if avi != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fr:
	aua = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aub = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dk = aua + aub*40
	auc = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+17)))
	if auc&144 != 0 {
		goto oZ
	}
	aue = 4
	*(*uint16)(unsafe.Add(a, uint32(dk)+16)) = uint16(aue)
o0:
	auf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aug = *(*int32)(unsafe.Add(a, uint32(d)+4))
	auh = *(*int32)(unsafe.Add(a, uint32(auf+aug<<4)+4))
	aui = *(*int32)(unsafe.Add(a, uint32(auh)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aui)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	auj = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if uint32(auj) <= 2 {
		goto o1
	}
o2:
	sL = i9
cO:
	aum = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aum != 0 {
		goto o3
	}
	gA = sL
o4:
	aun = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+15)))
	if aun == 0 {
		goto cP
	}
	switch gA - 2 {
	case 0, 2:
		goto cP
	default:
	}
o:
	auU = 8706
	*(*uint16)(unsafe.Add(a, uint32(dk)+16)) = uint16(auU)
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	if Hj == 5 {
		goto o5
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(Hj<<2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = Hl
	m.StepsLeft = b - 1
	auV = Fn18585(m, Hl)
	a = m.M
	b = m.StepsLeft
	Hm = auV & 1073741823
o6:
	Hn = 1
	*(*uint8)(unsafe.Add(a, uint32(dk)+18)) = uint8(Hn)
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = Hm
	if l != Hn {
		goto o7
	}
o8:
	auY = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if auY == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
fs:
	rI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if EL != 0 {
		goto o9
	}
	ce = 0
pa:
	f5 = 0
	an0 = m.G0
	aq = an0 - 160
	m.G0 = aq
	an1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if an1 == f5 {
		goto pb
	}
	an3 = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if 2 <= an3 {
		goto pc
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if ce == 0 {
		goto pd
	}
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(rK))%64)&1125899907104772 == 0 {
		goto pe
	}
	EM = 514
	if rK&EM != EM {
		goto cQ
	}
	an6 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+18)))
	if an6 != 1 {
		goto cQ
	}
	an7 = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	rL = an7
	rM = rJ
cR:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = rM&-8 | 6
	EN = rL
pf:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+90)))
	EO = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+90)) = uint8(EO)
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aQ | 6
	aS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aS&-485599760898 | 481036337665
	aob = *(*int32)(unsafe.Add(a, uint32(e)+16))
	EP = aob + rI<<4
	as = *(*int32)(unsafe.Add(a, uint32(EP)+4))
	aoc = *(*int32)(unsafe.Add(a, uint32(as)+4))
	EQ = *(*int32)(unsafe.Add(a, uint32(aoc)))
	aod = int32(*(*uint8)(unsafe.Add(a, uint32(EQ)+12)))
	if aod == EO {
		goto pg
	}
	ER = f5
ph:
	lK = *(*int32)(unsafe.Add(a, uint32(EP)))
	aY = *(*int64)(unsafe.Add(a, uint32(e)+112))
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	Fn16265(m, 8, aq+144)
	a = m.M
	b = m.StepsLeft
	aof = m.ExcPending
	if aof != 0 {
		goto a
	}
	aY9 = *(*int64)(unsafe.Add(a, uint32(aq)+144))
	*(*int64)(unsafe.Add(a, uint32(aq)+80)) = aY9
	m.StepsLeft = b - 1
	lL = Fn16264(m, 42, aq+96, 8409289, aq+80)
	a = m.M
	b = m.StepsLeft
	aog = m.ExcPending
	if aog != 0 {
		goto a
	}
	ES = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = lL
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = EN
	m.StepsLeft = b - 1
	ET = Fn16635(m, e, n, 8510884, aq - -64)
	a = m.M
	b = m.StepsLeft
	aoh = m.ExcPending
	if aoh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = rJ
	if ET != 0 {
		bi = f
		bj = ET
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = f5
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	lM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aoi = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(lM)+4)) = aoi
	aoj = *(*int32)(unsafe.Add(a, uint32(lM)+36))
	aok = *(*int32)(unsafe.Add(a, uint32(lM)+40))
	EU = aoj - aok
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(lM)+22)))
	if EV < EU {
		goto pi
	}
	ij = EV
pj:
	rN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = rN + ES<<4
	aK = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if ce != 0 {
		goto pk
	}
	Fd = rN
	rW = ij
	lQ = 33
pl:
	Fe = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aoN = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(Fe)+4)) = aoN
	aoO = *(*int32)(unsafe.Add(a, uint32(Fe)))
	lR = *(*int32)(unsafe.Add(a, uint32(aoO)+228))
	aoP = *(*int32)(unsafe.Add(a, uint32(Fd+rI<<4)+12))
	lS = *(*int32)(unsafe.Add(a, uint32(aoP)+80))
	*(*int32)(unsafe.Add(a, uint32(lR)+24)) = lS
	aoQ = *(*int32)(unsafe.Add(a, _consts[9]))
	aoR = *(*int32)(unsafe.Add(a, uint32(lR)+52))
	if lS < 0 {
		goto pm
	}
	Ff = lS
pn:
	m.StepsLeft = b - 1
	m.T0[aoQ].(func(*base.Module, int32, int32))(m, aoR, Ff)
	a = m.M
	b = m.StepsLeft
	aoU = m.ExcPending
	if aoU != 0 {
		goto a
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aoV = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(Fg)+4)) = aoV
	aoW = *(*int32)(unsafe.Add(a, uint32(aK)))
	Fh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(Fh)))
	aoX = *(*int32)(unsafe.Add(a, uint32(Fg)))
	lT = *(*int32)(unsafe.Add(a, uint32(aoX)+228))
	rX = *(*int32)(unsafe.Add(a, uint32(lT)+24))
	if rX < 0 {
		goto po
	}
	rY = rX
pp:
	Fi = *(*int32)(unsafe.Add(a, uint32(lT)+28))
	if Fi < rY {
		goto pq
	}
	il = Fi
pr:
	if il != 0 {
		goto ps
	}
pt:
	*(*int32)(unsafe.Add(a, uint32(Fh)+4)) = aoW
	r0 = 1
	lU = lQ & 7
	if lU == r0 {
		goto pu
	}
	r2 = 0
	ao2 = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+12)))
	if ao2 != 0 {
		r3 = r2
		r4 = r2
		r5 = r0
		r6 = f5
		r7 = r2
		goto cS
	}
	if lQ&8 != 0 {
		goto pv
	}
	lV = 2
pw:
	if lQ&16 != 0 {
		goto px
	}
	Fk = lV << 2
py:
	ao3 = base.B2i32(2 < uint32(lU))
	if 2 < uint32(lU) {
		goto pz
	}
	Fl = 0
pA:
	r3 = Fk | Fl
	r4 = lV
	r5 = 0
	r6 = ao3
	r7 = base.B2i32(lU == 4)
cS:
	*(*uint8)(unsafe.Add(a, uint32(dg)+11)) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(dg)+10)) = uint8(r4)
	*(*uint8)(unsafe.Add(a, uint32(dg)+9)) = uint8(r7)
	*(*uint8)(unsafe.Add(a, uint32(dg)+8)) = uint8(r6)
	*(*uint8)(unsafe.Add(a, uint32(dg)+7)) = uint8(r5)
	ao4 = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+21)))
	ao5 = ao4 & 254
	*(*uint8)(unsafe.Add(a, uint32(dg)+21)) = uint8(ao5)
	m.StepsLeft = b - 1
	Fm = Fn16636(m, e, n, 8808032)
	a = m.M
	b = m.StepsLeft
	ao6 = m.ExcPending
	if ao6 != 0 {
		goto a
	}
	if Fm != 0 {
		bi = f
		bj = Fm
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	ao7 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if ao7 != 0 {
		goto cT
	}
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if Fn == 0 {
		goto cT
	}
	Fo = 0
	if base.B2i32(ce == Fo)&base.B2i32(Fn == 1) == Fo {
		goto pB
	}
cT:
	if ce != 0 {
		goto pC
	}
	Fp = 2
pD:
	m.StepsLeft = b - 1
	ao8 = Fn16314(m, as, Fp, 0)
	a = m.M
	b = m.StepsLeft
	ao9 = m.ExcPending
	if ao9 != 0 {
		goto a
	}
	r8 = ao8
pE:
	if r8 != 0 {
		bi = f
		bj = r8
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(as)+4))
	apf = *(*int32)(unsafe.Add(a, uint32(Fr)))
	r9 = apf
	in = Fr
cU:
	if ce != 0 {
		lX = in
		goto aX
	}
	apg = int32(*(*uint8)(unsafe.Add(a, uint32(r9)+5)))
	if apg != 5 {
		lX = in
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 0
	lX = in
aX:
	sa = 7
	aph = *(*int32)(unsafe.Add(a, uint32(lX)+36))
	m.StepsLeft = b - 1
	api = Fn16315(m, aK, aph, rW, 0)
	a = m.M
	b = m.StepsLeft
	apj = m.ExcPending
	if apj != 0 {
		goto a
	}
	if api != 0 {
		bi = f
		bj = sa
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	if ER != 0 {
		goto pF
	}
pG:
	apn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if apn != 0 {
		bi = f
		bj = sa
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	Fs = int32(*(*int8)(unsafe.Add(a, uint32(e)+86)))
	if 0 <= Fs {
		io = Fs
		goto cV
	}
	sb = *(*int32)(unsafe.Add(a, uint32(as)+4))
	apo = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(sb)+4)) = apo
	Ft = 0
	app = int32(*(*uint8)(unsafe.Add(a, uint32(sb)+17)))
	if app == Ft {
		io = Ft
		goto cV
	}
	apq = int32(*(*uint8)(unsafe.Add(a, uint32(sb)+18)))
	if apq != 0 {
		goto pH
	}
	Fu = 1
pI:
	io = Fu
cV:
	ip = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	apr = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = apr
	aps = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+24)))
	if aps&2 != 0 {
		goto pJ
	}
pK:
	*(*uint8)(unsafe.Add(a, uint32(ip)+18)) = uint8(base.B2i32(io == 2))
	*(*uint8)(unsafe.Add(a, uint32(ip)+17)) = uint8(base.B2i32(io != 0))
pL:
	*(*uint8)(unsafe.Add(a, uint32(e)+200)) = uint8(ES)
	*(*int32)(unsafe.Add(a, uint32(aq)+48)) = lK
	m.StepsLeft = b - 1
	Fv = Fn16635(m, e, n, 8892814, aq+48)
	a = m.M
	b = m.StepsLeft
	apu = m.ExcPending
	if apu != 0 {
		goto a
	}
	if Fv != 0 {
		bi = f
		bj = Fv
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = lK
	m.StepsLeft = b - 1
	Fw = Fn16635(m, e, n, 8924852, aq+32)
	a = m.M
	b = m.StepsLeft
	apv = m.ExcPending
	if apv != 0 {
		goto a
	}
	if Fw != 0 {
		bi = f
		bj = Fw
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	apw = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+200)) = uint8(apw)
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = lL
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = lK
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = lL
	m.StepsLeft = b - 1
	Fx = Fn16635(m, e, n, 8892677, aq+16)
	a = m.M
	b = m.StepsLeft
	apx = m.ExcPending
	if apx != 0 {
		goto a
	}
	apy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = apy & -5
	if Fx != 0 {
		bi = f
		bj = Fx
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = lK
	*(*int32)(unsafe.Add(a, uint32(aq))) = lL
	m.StepsLeft = b - 1
	Fy = Fn16635(m, e, n, 8916120, aq)
	a = m.M
	b = m.StepsLeft
	apz = m.ExcPending
	if apz != 0 {
		goto a
	}
	if Fy != 0 {
		bi = f
		bj = Fy
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	lY = -2
pM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(lY)+uint32(_consts[10]))))
	Fz = aq + 152
	sd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	apA = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(sd)+4)) = apA
	if sc == 15 {
		goto pN
	}
	apE = *(*int32)(unsafe.Add(a, uint32(sd)+12))
	apF = *(*int32)(unsafe.Add(a, uint32(apE)+56))
	FA = *(*int32)(unsafe.Add(a, uint32(apF+sc<<2+36)))
	FB = 16711935
	*(*int32)(unsafe.Add(a, uint32(Fz))) = base.I32_rotr(FA&FB, int32(8)) | base.I32_rotr(FA, int32(24))&FB
pO:
	apG = *(*int32)(unsafe.Add(a, uint32(aq)+152))
	apH = int32(*(*uint8)(unsafe.Add(a, uint32(lY)+uint32(_consts[11]))))
	m.StepsLeft = b - 1
	FC = Fn16319(m, aK, sc, apG+apH)
	a = m.M
	b = m.StepsLeft
	apI = m.ExcPending
	if apI != 0 {
		goto a
	}
	if FC != 0 {
		bi = f
		bj = FC
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	FD = lY + 2
	if uint32(FD) <= 7 {
		lY = FD
		goto pM
	}
	if ce != 0 {
		goto pP
	}
	lZ = m.G0
	aW = lZ + -64
	m.G0 = aW
	FE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	apL = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(FE)+4)) = apL
	se = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	apM = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(se)+4)) = apM
	apN = *(*int32)(unsafe.Add(a, uint32(FE)))
	FF = *(*int32)(unsafe.Add(a, uint32(apN)+64))
	FG = *(*int32)(unsafe.Add(a, uint32(FF)))
	if FG == 0 {
		goto cW
	}
	aZf = int64(*(*uint32)(unsafe.Add(a, uint32(se)+48)))
	aZg = int64(*(*int32)(unsafe.Add(a, uint32(se)+36)))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = aZf * aZg
	apO = *(*int32)(unsafe.Add(a, uint32(FG)+40))
	m.StepsLeft = b - 1
	sf = m.T0[apO].(func(*base.Module, int32, int32, int32) int32)(m, FF, 11, lZ+-56)
	a = m.M
	b = m.StepsLeft
	apP = m.ExcPending
	if apP != 0 {
		goto a
	}
	if sf == 12 {
		goto cW
	}
	if sf != 0 {
		ge = f
		i1 = sf
		gf = c
		gg = d
		gh = e
		gi = k
		gj = aV
		dj = as
		gk = aq
		gl = l
		dT = aK
		gm = g
		mG = aW
		gn = n
		gp = u
		gq = i
		gr = t
		gs = o
		gt = p
		gu = q
		gv = r
		gw = s
		gx = aU
		gy = aQ
		hC = aS
		hD = j
		hE = h
		hF = aY
		hG = aZ
		goto aY
	}
cW:
	hB = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = hB
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = hB
	*(*int64)(unsafe.Add(a, uint32(aW)+32)) = hB
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+56)) = iq
	*(*int64)(unsafe.Add(a, uint32(aW)+48)) = hB
	*(*int64)(unsafe.Add(a, uint32(aW)+40)) = hB
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = hB
	FH = 1
	*(*int32)(unsafe.Add(a, uint32(aW)+28)) = FH
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(aW)+36)) = aK
	apQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aW)+32)) = apQ
	apR = m.G0
	eV = apR - 16
	m.G0 = eV
	a0 = lZ + -56
	l1 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	sg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	apS = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(sg)+4)) = apS
	FI = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if uint32(FH) < uint32(FI&255-5) {
		goto pQ
	}
	FJ = iq
pR:
	if FJ == 0 {
		goto pS
	}
	mj = f
	mk = c
	ml = d
	mm = e
	mn = k
	bL = a0
	mo = aV
	iX = as
	mp = aq
	mq = l
	mr = aK
	ms = g
	iY = aW
	GH = eV
	mt = n
	mu = u
	mv = i
	mw = t
	mx = o
	my = p
	mz = q
	mA = r
	mB = s
	mC = aU
	mD = aQ
	pv = aS
	pw = j
	px = h
	py = aY
	pz = aZ
pT:
	m.G0 = GH + 16
	if bL != 0 {
		goto pU
	}
	mF = 0
pV:
	if mF == 0 {
		goto pW
	}
	atG = *(*int32)(unsafe.Add(a, uint32(iY)+16))
	atH = *(*int32)(unsafe.Add(a, uint32(atG)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(atH)))
	atI = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+12)))
	if atI != 0 {
		ge = mj
		i1 = mF
		gf = mk
		gg = ml
		gh = mm
		gi = mn
		gj = mo
		dj = iX
		gk = mp
		gl = mq
		dT = mr
		gm = ms
		mG = iY
		gn = mt
		gp = mu
		gq = mv
		gr = mw
		gs = mx
		gt = my
		gu = mz
		gv = mA
		gw = mB
		gx = mC
		gy = mD
		hC = pv
		hD = pw
		hE = px
		hF = py
		hG = pz
		goto aY
	}
	atJ = *(*int32)(unsafe.Add(a, uint32(i0)+108))
	*(*int32)(unsafe.Add(a, uint32(i0)+108)) = atJ + 1
	GQ = *(*int32)(unsafe.Add(a, uint32(i0)+96))
	if GQ != 0 {
		goto pX
	}
pY:
	atK = *(*int32)(unsafe.Add(a, uint32(i0)+228))
	m.StepsLeft = b - 1
	Fn16458(m, atK, 0)
	a = m.M
	b = m.StepsLeft
	atL = m.ExcPending
	if atL != 0 {
		goto a
	}
	ge = mj
	i1 = mF
	gf = mk
	gg = ml
	gh = mm
	gi = mn
	gj = mo
	dj = iX
	gk = mp
	gl = mq
	dT = mr
	gm = ms
	mG = iY
	gn = mt
	gp = mu
	gq = mv
	gr = mw
	gs = mx
	gt = my
	gu = mz
	gv = mA
	gw = mB
	gx = mC
	gy = mD
	hC = pv
	hD = pw
	hE = px
	hF = py
	hG = pz
aY:
	m.G0 = mG - -64
	if i1 != 0 {
		bi = ge
		bj = i1
		bk = gf
		bl = gg
		aJ = gh
		bm = gi
		a1 = gj
		bd = dj
		bn = gk
		bo = gl
		bp = gm
		bq = gn
		br = gp
		bs = gq
		bt = gr
		bu = gs
		bv = gt
		bw = gu
		bx = gv
		by = gw
		bz = gx
		bA = gy
		bD = hC
		bE = hD
		bF = hE
		bG = hF
		bH = hG
		goto f
	}
	m.StepsLeft = b - 1
	GS = Fn16638(m, dT)
	a = m.M
	b = m.StepsLeft
	atM = m.ExcPending
	if atM != 0 {
		goto a
	}
	if GS != 0 {
		bi = ge
		bj = GS
		bk = gf
		bl = gg
		aJ = gh
		bm = gi
		a1 = gj
		bd = dj
		bn = gk
		bo = gl
		bp = gm
		bq = gn
		br = gp
		bs = gq
		bt = gr
		bu = gs
		bv = gt
		bw = gu
		bx = gv
		by = gw
		bz = gx
		bA = gy
		bD = hC
		bE = hD
		bF = hE
		bG = hF
		bH = hG
		goto f
	}
	sI = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	atN = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(sI)+4)) = atN
	atO = int32(*(*uint8)(unsafe.Add(a, uint32(sI)+17)))
	if atO != 0 {
		goto pZ
	}
	mH = 0
p0:
	i2 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	atQ = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(i2)+4)) = atQ
	atR = int32(*(*uint8)(unsafe.Add(a, uint32(i2)+24)))
	if atR&2 != 0 {
		goto p1
	}
p2:
	*(*uint8)(unsafe.Add(a, uint32(i2)+18)) = uint8(base.B2i32(mH == 2))
	*(*uint8)(unsafe.Add(a, uint32(i2)+17)) = uint8(base.B2i32(mH != 0))
p3:
	mI = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	atT = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(mI)+4)) = atT
	GU = *(*int32)(unsafe.Add(a, uint32(mI)+36))
	atU = *(*int32)(unsafe.Add(a, uint32(mI)+40))
	GV = GU - atU
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(mI)+22)))
	if GW < GV {
		goto p4
	}
	GX = GW
p5:
	m.StepsLeft = b - 1
	atV = Fn16315(m, dj, GU, GX, 1)
	a = m.M
	b = m.StepsLeft
	atW = m.ExcPending
	if atW != 0 {
		goto a
	}
	bi = ge
	bj = atV
	bk = gf
	bl = gg
	aJ = gh
	bm = gi
	a1 = gj
	bd = dj
	bn = gk
	bo = gl
	bp = gm
	bq = gn
	br = gp
	bs = gq
	bt = gr
	bu = gs
	bv = gt
	bw = gu
	bx = gv
	by = gw
	bz = gx
	bA = gy
	bD = hC
	bE = hD
	bF = hE
	bG = hF
	bH = hG
f:
	*(*int64)(unsafe.Add(a, uint32(aJ)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(aJ)+104)) = bH
	*(*int64)(unsafe.Add(a, uint32(aJ)+32)) = bD
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = bA
	GY = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+200)) = uint8(GY)
	*(*uint8)(unsafe.Add(a, uint32(aJ)+90)) = uint8(bz)
	cB = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*uint8)(unsafe.Add(a, uint32(cB)+22)) = uint8(GY)
	atY = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = atY
	GZ = *(*int32)(unsafe.Add(a, uint32(cB)+40))
	G1 = *(*int32)(unsafe.Add(a, uint32(cB)+36))
	if GZ&G1 == -1 {
		goto cX
	}
	atZ = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+24)))
	if atZ&2 != 0 {
		goto cX
	}
	at0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	G2 = G1 - GZ
	G3 = 0
	if G3 < G2 {
		goto p6
	}
	sJ = G3
p7:
	m.StepsLeft = b - 1
	at1 = Fn16457(m, at0, cB+36, sJ)
	a = m.M
	b = m.StepsLeft
	at2 = m.ExcPending
	if at2 != 0 {
		goto a
	}
	at3 = *(*int32)(unsafe.Add(a, uint32(cB)+36))
	*(*int32)(unsafe.Add(a, uint32(cB)+40)) = at3 - sJ&65535
	at4 = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+24)))
	at5 = at4 | 2
	*(*uint16)(unsafe.Add(a, uint32(cB)+24)) = uint16(at5)
cX:
	at6 = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+81)) = uint8(at6)
	if a1 != 0 {
		goto p8
	}
p9:
	m.StepsLeft = b - 1
	Fn16320(m, aJ)
	a = m.M
	b = m.StepsLeft
	at9 = m.ExcPending
	if at9 != 0 {
		goto a
	}
	i3 = bi
	i4 = bj
	gz = bk
	i5 = bl
	i6 = aJ
	mJ = bm
	mK = bn
	mL = bo
	i7 = bp
	mM = bq
	mN = br
	i8 = bs
	mO = bt
	mP = bu
	mQ = bv
	mR = bw
	mS = bx
	mT = by
	kx = bE
	ky = bF
aZ:
	m.G0 = mK + 160
	*(*int32)(unsafe.Add(a, uint32(gz)+512)) = i4
	if i4 == 0 {
		v = i3
		w = gz
		x = i5
		y = i6
		z = mJ
		A = mL
		B = i7
		C = mM
		D = mN
		E = i8
		F = mO
		G = mP
		H = mQ
		I = mR
		J = mS
		K = mT
		L = kx
		N = ky
		goto b
	}
	O = i3
	P = gz
	Q = i5
	R = i6
	S = i7
	T = i8
	U = kx
	V = ky
	goto c
f6:
	ans = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ant = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ej = *(*int32)(unsafe.Add(a, uint32(ans+ant<<4)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(Ej)+4))
	anu = *(*int32)(unsafe.Add(a, uint32(Ej)))
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = anu
	anv = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+17)))
	if anv == 0 {
		goto a0
	}
	anw = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	anx = *(*int32)(unsafe.Add(a, uint32(anw)+56))
	Ek = *(*int32)(unsafe.Add(a, uint32(anx)+36))
	El = 16711935
	lH = base.I32_rotr(Ek&El, int32(8)) | base.I32_rotr(Ek, int32(24))&El
	anz = *(*int32)(unsafe.Add(a, uint32(b3)+40))
	lI = base.I32_div_u_s(anz, int32(5))
	Em = *(*int32)(unsafe.Add(a, _consts[12]))
	dO = *(*int32)(unsafe.Add(a, uint32(b3)+48))
	if uint32(dO) <= 1 {
		goto qa
	}
	En = 2
	anC = *(*int32)(unsafe.Add(a, uint32(b3)+36))
	Eo = base.I32_div_u_s(Em, anC)
	Ep = dO - En
	Eq = 1
	Er = lI + Eq
	anD = base.I32_rem_u_s(Ep, Er)
	Es = Ep - anD
	if Eo == Es+Eq {
		goto qb
	}
	Et = En
qc:
	Eu = Et + Es
	rG = Eo
	Ev = Er
qd:
	anE = base.I32_div_u_s(lI-dO+lH+Eu, lI)
	Ew = dO - (lH + anE)
	rH = rG + 1
	dP = Ew - base.B2i32(uint32(rH) < uint32(dO))&base.B2i32(uint32(Ew) < uint32(rH))
qe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(dP) {
		goto qf
	}
	EB = 0
qg:
	if base.B2i32(dP == EB)|base.B2i32(dP == rH) != 0 {
		dP = dP - 1
		goto qe
	}
	if base.B2i32(uint32(dP) <= uint32(dO))&base.B2i32(uint32(lH) < uint32(dO)) == 0 {
		goto qh
	}
	if lH == 0 {
		goto a0
	}
	EC = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if EC == 0 {
		goto cY
	}
	ED = 0
	m.StepsLeft = b - 1
	EE = Fn16340(m, EC, ED, ED)
	a = m.M
	b = m.StepsLeft
	anH = m.ExcPending
	if anH != 0 {
		goto a
	}
	if EE != 0 {
		ii = EE
		goto cZ
	}
	EF = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if EF == 0 {
		goto cY
	}
	lJ = EF
qi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	anI = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+1)))
	anJ = anI & 251
	*(*uint8)(unsafe.Add(a, uint32(lJ)+1)) = uint8(anJ)
	EG = *(*int32)(unsafe.Add(a, uint32(lJ)+24))
	if EG != 0 {
		lJ = EG
		goto qi
	}
cY:
	m.StepsLeft = b - 1
	EH = Fn16341(m, b3, dP, dO, 0)
	a = m.M
	b = m.StepsLeft
	anK = m.ExcPending
	if anK != 0 {
		goto a
	}
	if EH != 0 {
		ii = EH
		goto cZ
	}
	anL = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(anL)+72))
	ig = *(*int32)(unsafe.Add(a, uint32(f4)+20))
	anM = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+28)))
	if anM&4 == 0 {
		goto c0
	}
	anN = *(*int32)(unsafe.Add(a, uint32(ig)+28))
	anO = *(*int32)(unsafe.Add(a, uint32(f4)+24))
	if uint32(anN) < uint32(anO) {
		goto c0
	}
	anP = *(*int32)(unsafe.Add(a, uint32(ig)+104))
	if anP == 0 {
		goto qj
	}
	m.StepsLeft = b - 1
	anQ = Fn16321(m, f4)
	a = m.M
	b = m.StepsLeft
	anR = m.ExcPending
	if anR != 0 {
		goto a
	}
	ih = anQ
af:
	anY = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	anZ = *(*int32)(unsafe.Add(a, uint32(anY)+56))
	EJ = *(*int32)(unsafe.Add(a, uint32(b3)+48))
	EK = 16711935
	*(*int32)(unsafe.Add(a, uint32(anZ)+28)) = base.I32_rotr(EJ&EK, int32(8)) | base.I32_rotr(EJ, int32(24))&EK
	ii = ih
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ii
	if ii == 101 {
		goto a0
	}
	if ii == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hv:
	ann = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ann == 0 {
		goto qk
	}
	anq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	anr = anq + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(anr)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hw:
	ani = *(*int32)(unsafe.Add(a, uint32(f)+96))
	anj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ank = *(*int32)(unsafe.Add(a, uint32(ani+anj<<2)))
	Eg = *(*int32)(unsafe.Add(a, uint32(ank)+36))
	anl = int32(*(*uint8)(unsafe.Add(a, uint32(Eg)+1)))
	anm = anl | 64
	*(*uint8)(unsafe.Add(a, uint32(Eg)+1)) = uint8(anm)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hx:
	and = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ane = *(*int32)(unsafe.Add(a, uint32(d)+4))
	anf = *(*int32)(unsafe.Add(a, uint32(and+ane<<2)))
	Ef = *(*int32)(unsafe.Add(a, uint32(anf)+36))
	ang = int32(*(*uint8)(unsafe.Add(a, uint32(Ef)+1)))
	anh = ang & 191
	*(*uint8)(unsafe.Add(a, uint32(Ef)+1)) = uint8(anh)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hy:
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if D7 == 0 {
		goto ql
	}
qm:
	amG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	amH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(amG+amH<<4)+4))
	amI = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+9)))
	if amI == 0 {
		goto c1
	}
	rA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	amJ = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = amJ
	amK = *(*int32)(unsafe.Add(a, uint32(dM)+80))
	if eU != amK {
		goto qn
	}
qo:
	rB = D7 + 1
	rC = *(*int32)(unsafe.Add(a, uint32(dM)+76))
	if rC != 0 {
		goto qp
	}
qq:
	amT = *(*int32)(unsafe.Add(a, _consts[13]))
	if amT != 0 {
		goto qr
	}
	am7 = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Ec = m.T0[am7].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	am8 = m.ExcPending
	if am8 != 0 {
		goto a
	}
	if Ec == 0 {
		goto a1
	}
	dN = Ec
c2:
	*(*int64)(unsafe.Add(a, uint32(dN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = rA
	*(*int32)(unsafe.Add(a, uint32(dN))) = eU
	am9 = *(*int32)(unsafe.Add(a, uint32(dM)+76))
	*(*int32)(unsafe.Add(a, uint32(dM)+76)) = dN
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = am9
	Ed = dN
	Ee = 0
qs:
	if uint32(rB&255) <= uint32(Ee&255) {
		goto c1
	}
	*(*uint8)(unsafe.Add(a, uint32(Ed)+8)) = uint8(rB)
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hz:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+392))
	if eS <= 0 {
		goto c3
	}
	amg = *(*int32)(unsafe.Add(a, uint32(e)+416))
	if amg != 0 {
		goto c3
	}
	id = 6
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = id
	if cx == 0 {
		D6 = id
		goto qt
	}
qu:
	amC = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	m.StepsLeft = b - 1
	Fn16550(m, f, amC)
	a = m.M
	b = m.StepsLeft
	amD = m.ExcPending
	if amD != 0 {
		goto a
	}
	amE = *(*int32)(unsafe.Add(a, uint32(c)+512))
	D6 = amE
qt:
	if D6 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hA:
	kr = 0
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = kr
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = kr
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = kr
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = kr
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = kr
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = e
	als = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lt = k + als*40
	rf = *(*int32)(unsafe.Add(a, uint32(lt)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = rf
	aY5 = *(*int64)(unsafe.Add(a, uint32(lt)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = aY5
	aY6 = *(*int64)(unsafe.Add(a, uint32(lt)))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = aY6
	lu = rf & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+544)) = uint16(lu)
	rg = 0
	if rf&18 == rg {
		lv = lu
		rh = rg
		goto c4
	}
	alt = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+17)))
	if alt&32 != 0 {
		lv = lu
		rh = rg
		goto c4
	}
	alu = lu | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+544)) = uint16(alu)
	m.StepsLeft = b - 1
	alv = Fn16360(m, c+528)
	a = m.M
	b = m.StepsLeft
	alw = m.ExcPending
	if alw != 0 {
		goto a
	}
	alx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+544)))
	lv = alx
	rh = alv
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = rh
	Du = 514
	if lv&Du != Du {
		goto c5
	}
	aly = int32(*(*uint8)(unsafe.Add(a, uint32(c)+546)))
	if aly != 1 {
		goto c5
	}
	alz = *(*int32)(unsafe.Add(a, uint32(c)+536))
	ri = alz
qv:
	if ri == 0 {
		goto a3
	}
	alC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dv = 0
	alD = m.G0
	lw = alD - 16
	m.G0 = lw
	alE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	alF = *(*int32)(unsafe.Add(a, uint32(alE+alC<<4)))
	m.StepsLeft = b - 1
	lx = Fn16404(m, e, ri, alF)
	a = m.M
	b = m.StepsLeft
	alG = *(*int32)(unsafe.Add(a, uint32(lx)+48))
	ly = *(*int32)(unsafe.Add(a, uint32(alG)))
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	if Dw != 0 {
		goto qw
	}
	rk = Dv
qx:
	DB = *(*int32)(unsafe.Add(a, uint32(e)+408))
	if DB != 0 {
		goto qy
	}
	DD = e + 400
	DE = e + 404
qz:
	DF = 13710644
	DG = *(*int32)(unsafe.Add(a, uint32(DD)))
	if DG == 0 {
		ro = DF
		goto a4
	}
	DH = DE
	DI = DG
qA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = *(*int32)(unsafe.Add(a, uint32(DH)))
	alJ = *(*int32)(unsafe.Add(a, uint32(lz)+16))
	if rk != alJ {
		goto c6
	}
	alK = *(*int32)(unsafe.Add(a, uint32(lz)+12))
	rl = ly
	rm = alK
qB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(rm))))
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(rl))))
	if rn == DJ {
		goto qC
	}
	alL = int32(*(*uint8)(unsafe.Add(a, uint32(rn)+uint32(_consts[7]))))
	alM = int32(*(*uint8)(unsafe.Add(a, uint32(DJ)+uint32(_consts[7]))))
	if alL != alM {
		goto c6
	}
qD:
	DK = 1
	rl = rl + DK
	rm = rm + DK
	goto qB
hB:
	ak9 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if ak9 != 0 {
		goto q
	}
	ra = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = ra + 1
	ala = *(*int32)(unsafe.Add(a, uint32(d)+16))
	alb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	alc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ald = *(*int32)(unsafe.Add(a, uint32(alb+alc<<4)))
	m.StepsLeft = b - 1
	cw = Fn16404(m, e, ala, ald)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto a5
	}
	ale = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+43)))
	if ale != 1 {
		goto a5
	}
	rb = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	if rb == 0 {
		goto a5
	}
	rc = rb
qE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alf = *(*int32)(unsafe.Add(a, uint32(rc)+8))
	alg = *(*int32)(unsafe.Add(a, uint32(alf)+4))
	if 0 < alg {
		goto qF
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(rc)+24))
	if Dk != 0 {
		rc = Dk
		goto qE
	}
	Dl = 0
	*(*int32)(unsafe.Add(a, uint32(cw)+52)) = Dl
	eP = rb
	Dm = Dl
qG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(eP)+24))
	rd = *(*int32)(unsafe.Add(a, uint32(eP)))
	if e == rd {
		goto qH
	}
	alh = *(*int32)(unsafe.Add(a, uint32(rd)+420))
	*(*int32)(unsafe.Add(a, uint32(rd)+420)) = eP
	Do = alh
	f1 = Dm
qI:
	*(*int32)(unsafe.Add(a, uint32(eP)+24)) = Do
	if Dn != 0 {
		eP = Dn
		Dm = f1
		goto qG
	}
	ali = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	Dp = *(*int32)(unsafe.Add(a, uint32(ali)))
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+20))
	if Dq == 0 {
		goto qJ
	}
	Dr = Dq
qK:
	alk = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	*(*int32)(unsafe.Add(a, uint32(cw)+24)) = alk + 1
	all = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	m.StepsLeft = b - 1
	re = m.T0[Dr].(func(*base.Module, int32) int32)(m, all)
	a = m.M
	b = m.StepsLeft
	alm = m.ExcPending
	if alm != 0 {
		goto a
	}
	if re == 0 {
		goto qL
	}
qM:
	alo = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if alo == 0 {
		goto qN
	}
qO:
	m.StepsLeft = b - 1
	Fn16235(m, e, cw)
	a = m.M
	b = m.StepsLeft
	alq = m.ExcPending
	if alq != 0 {
		goto a
	}
qP:
	alr = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = alr - 1
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = re
	if re == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hC:
	akN = *(*int32)(unsafe.Add(a, uint32(f)+96))
	akO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(akN+akO<<2)))
	if q8 == 0 {
		goto c7
	}
	akP = int32(*(*uint8)(unsafe.Add(a, uint32(q8))))
	if akP != 2 {
		goto c7
	}
	akQ = *(*int32)(unsafe.Add(a, uint32(q8)+36))
	akR = *(*int32)(unsafe.Add(a, uint32(akQ)))
	akS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	akT = *(*int32)(unsafe.Add(a, uint32(akS)+8))
	if akR == akT {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	akU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(akU)+8))
	if eO != 0 {
		goto qQ
	}
qR:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 6
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hD:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	akt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lr = k + akt*40
	aku = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+17)))
	if aku&144 != 0 {
		goto qS
	}
	akw = 1
	*(*uint16)(unsafe.Add(a, uint32(lr)+16)) = uint16(akw)
qT:
	q6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ls = *(*int32)(unsafe.Add(a, uint32(q6)+52))
	if ls == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	akx = *(*int32)(unsafe.Add(a, uint32(ls)+12))
	*(*int32)(unsafe.Add(a, uint32(ls)+12)) = akx + 1
	Di = *(*int32)(unsafe.Add(a, uint32(ls)+8))
	aky = *(*int32)(unsafe.Add(a, uint32(e)+16))
	akz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	akA = *(*int32)(unsafe.Add(a, uint32(aky+akz<<4)))
	akB = *(*int32)(unsafe.Add(a, uint32(q6)))
	akC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	akD = *(*int32)(unsafe.Add(a, uint32(Di)))
	akE = *(*int32)(unsafe.Add(a, uint32(akD)+96))
	m.StepsLeft = b - 1
	akF = m.T0[akE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, Di, akA, akB, akC, c+528)
	a = m.M
	b = m.StepsLeft
	akG = m.ExcPending
	if akG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = akF
	akH = *(*int32)(unsafe.Add(a, uint32(q6)+52))
	m.StepsLeft = b - 1
	Fn16329(m, akH)
	a = m.M
	b = m.StepsLeft
	akI = m.ExcPending
	if akI != 0 {
		goto a
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	akJ = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if akJ == 0 {
		goto qU
	}
	m.StepsLeft = b - 1
	Fn16245(m, q7)
	a = m.M
	b = m.StepsLeft
	akM = m.ExcPending
	if akM != 0 {
		goto a
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hE:
	ajW = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ajX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ajY = *(*int32)(unsafe.Add(a, uint32(ajW+ajX<<2)))
	ajZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if ajZ == 0 {
		goto qV
	}
qW:
	aj2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if aj2 != 0 {
		goto qX
	}
	akg = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Dg = m.T0[akg].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	akh = m.ExcPending
	if akh != 0 {
		goto a
	}
	if Dg == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	ic = Dg
c8:
	aki = *(*int32)(unsafe.Add(a, uint32(ajY)+36))
	*(*int32)(unsafe.Add(a, uint32(ic))) = aki
	akj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Dh = 40
	*(*int32)(unsafe.Add(a, uint32(ic)+4)) = k + akj*Dh
	akk = *(*int32)(unsafe.Add(a, uint32(f)+88))
	akl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cQ = akk + akl*Dh
	akm = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+17)))
	if akm&144 != 0 {
		goto qY
	}
	ako = 4
	*(*uint16)(unsafe.Add(a, uint32(cQ)+16)) = uint16(ako)
qZ:
	akp = 1
	*(*uint16)(unsafe.Add(a, uint32(cQ)+16)) = uint16(akp)
	m.StepsLeft = b - 1
	Fn16353(m, cQ)
	a = m.M
	b = m.StepsLeft
	akq = m.ExcPending
	if akq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cQ)+36)) = 10718
	akr = 112
	*(*uint8)(unsafe.Add(a, uint32(cQ)+19)) = uint8(akr)
	aks = 6657
	*(*uint16)(unsafe.Add(a, uint32(cQ)+16)) = uint16(aks)
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = ic
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 8425556
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ft:
	qX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C3 = k + qX*40
	ajJ = *(*int32)(unsafe.Add(a, uint32(C3)))
	ajK = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ajL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C4 = *(*int32)(unsafe.Add(a, uint32(ajK+ajL<<2)))
	qY = *(*int32)(unsafe.Add(a, uint32(C4)+36))
	C5 = *(*int32)(unsafe.Add(a, uint32(qY)))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	qZ = *(*int32)(unsafe.Add(a, uint32(f)+92))
	ib = *(*int32)(unsafe.Add(a, uint32(C3)+40))
	if ib <= 0 {
		goto c9
	}
	C7 = ib & 3
	C8 = 0
	if 4 <= uint32(ib) {
		goto q0
	}
	q1 = C8
q1:
	Dc = 40
	q2 = k + (q1*Dc + qX*Dc) + 80
	q3 = qZ + q1<<2
	Dd = C7
q2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q3))) = q2
	De = Dd - 1
	if De != 0 {
		q2 = q2 + 40
		q3 = q3 + 4
		Dd = De
		goto q2
	}
c9:
	ajM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ajN = *(*int32)(unsafe.Add(a, uint32(C6)+32))
	m.StepsLeft = b - 1
	ajO = m.T0[ajN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, qY, ajJ, ajM, ib, qZ)
	a = m.M
	b = m.StepsLeft
	ajP = m.ExcPending
	if ajP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ajO
	m.StepsLeft = b - 1
	Fn16550(m, f, C5)
	a = m.M
	b = m.StepsLeft
	ajQ = m.ExcPending
	if ajQ != 0 {
		goto a
	}
	ajR = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if ajR != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	ajS = *(*int32)(unsafe.Add(a, uint32(C6)+40))
	m.StepsLeft = b - 1
	ajT = m.T0[ajS].(func(*base.Module, int32) int32)(m, qY)
	a = m.M
	b = m.StepsLeft
	ajU = m.ExcPending
	if ajU != 0 {
		goto a
	}
	ajV = 0
	*(*uint8)(unsafe.Add(a, uint32(C4)+2)) = uint8(ajV)
	if ajT != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hF:
	ajf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = k + ajf*40
	ajg = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ajh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(ajg+ajh<<2)))
	aji = int32(*(*uint8)(unsafe.Add(a, uint32(qW)+2)))
	if aji != 0 {
		goto q3
	}
	ajm = *(*int32)(unsafe.Add(a, uint32(qW)+36))
	C1 = *(*int32)(unsafe.Add(a, uint32(ajm)))
	ajn = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	Xs = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = Xs
	*(*int64)(unsafe.Add(a, uint32(o))) = Xs
	*(*int64)(unsafe.Add(a, uint32(c)+532)) = 16777216
	*(*uint8)(unsafe.Add(a, uint32(c)+664)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = c + 528
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = bK
	C2 = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	ajo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ajo&1 != 0 {
		goto q4
	}
	ajs = C2&62016 | 1
	*(*uint16)(unsafe.Add(a, uint32(bK)+16)) = uint16(ajs)
q5:
	ajt = *(*int32)(unsafe.Add(a, uint32(qW)+36))
	aju = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ajv = *(*int32)(unsafe.Add(a, uint32(ajn)+44))
	m.StepsLeft = b - 1
	ajw = m.T0[ajv].(func(*base.Module, int32, int32, int32) int32)(m, ajt, c+640, aju)
	a = m.M
	b = m.StepsLeft
	ajx = m.ExcPending
	if ajx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ajw
	m.StepsLeft = b - 1
	Fn16550(m, f, C1)
	a = m.M
	b = m.StepsLeft
	ajy = m.ExcPending
	if ajy != 0 {
		goto a
	}
	ajz = *(*int32)(unsafe.Add(a, uint32(c)+660))
	if 0 < ajz {
		goto q6
	}
q7:
	ajE = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	if ajE&2 == 0 {
		goto q8
	}
	ajF = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+18)))
	if ajF == l {
		goto da
	}
	m.StepsLeft = b - 1
	ajG = Fn16365(m, bK, l)
	a = m.M
	b = m.StepsLeft
	ajH = m.ExcPending
	if ajH != 0 {
		goto a
	}
da:
	ajI = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if ajI == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
f7:
	ai3 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ai4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(ai3+ai4<<2)))
	ai5 = int32(*(*uint8)(unsafe.Add(a, uint32(qV)+2)))
	if ai5 != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	CY = *(*int32)(unsafe.Add(a, uint32(qV)+36))
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	ai6 = *(*int32)(unsafe.Add(a, uint32(C0)+36))
	m.StepsLeft = b - 1
	ai7 = m.T0[ai6].(func(*base.Module, int32) int32)(m, CY)
	a = m.M
	b = m.StepsLeft
	ai8 = m.ExcPending
	if ai8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ai7
	m.StepsLeft = b - 1
	Fn16550(m, f, CZ)
	a = m.M
	b = m.StepsLeft
	ai9 = m.ExcPending
	if ai9 != 0 {
		goto a
	}
	aja = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aja != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	ajb = *(*int32)(unsafe.Add(a, uint32(qV)+36))
	ajc = *(*int32)(unsafe.Add(a, uint32(C0)+40))
	m.StepsLeft = b - 1
	ajd = m.T0[ajc].(func(*base.Module, int32) int32)(m, ajb)
	a = m.M
	b = m.StepsLeft
	aje = m.ExcPending
	if aje != 0 {
		goto a
	}
	if ajd == 0 {
		goto w
	}
	ca = d
	cI = k
	cb = g
	goto i
hG:
	Xr = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Xr | 67108864
	aiQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qU = *(*int32)(unsafe.Add(a, uint32(aiQ)+8))
	aiR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ia = k + aiR*40
	aiS = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+16)))
	if aiS&2 == 0 {
		goto q9
	}
	aiU = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+18)))
	if aiU != 1 {
		goto ra
	}
rb:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
rc:
	aiW = *(*int32)(unsafe.Add(a, uint32(ia)+8))
	aiX = *(*int32)(unsafe.Add(a, uint32(qU)))
	aiY = *(*int32)(unsafe.Add(a, uint32(aiX)+76))
	m.StepsLeft = b - 1
	aiZ = m.T0[aiY].(func(*base.Module, int32, int32) int32)(m, qU, aiW)
	a = m.M
	b = m.StepsLeft
	ai0 = m.ExcPending
	if ai0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aiZ
	if Xr&67108864 == 0 {
		goto rd
	}
re:
	m.StepsLeft = b - 1
	Fn16550(m, f, qU)
	a = m.M
	b = m.StepsLeft
	ai1 = m.ExcPending
	if ai1 != 0 {
		goto a
	}
	CX = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(CX)
	ai2 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if ai2 == CX {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
fu:
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = 0
	aiE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if aiE != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	aiF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(aiF)+8))
	if lp != 0 {
		goto rf
	}
rg:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 6
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hH:
	aiv = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aiw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lo = aiv + aiw*40
	aix = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+17)))
	if aix&144 != 0 {
		goto rh
	}
	aiz = 4
	*(*uint16)(unsafe.Add(a, uint32(lo)+16)) = uint16(aiz)
ri:
	aiA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aiB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aiC = *(*int32)(unsafe.Add(a, uint32(aiA+aiB<<4)+4))
	aiD = *(*int32)(unsafe.Add(a, uint32(aiC)+4))
	aY0 = int64(*(*uint32)(unsafe.Add(a, uint32(aiD)+48)))
	*(*int64)(unsafe.Add(a, uint32(lo))) = aY0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hI:
	aij = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aik = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lm = aij + aik*40
	ail = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+17)))
	if ail&144 != 0 {
		goto rj
	}
	ain = 4
	*(*uint16)(unsafe.Add(a, uint32(lm)+16)) = uint16(ain)
rk:
	aio = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(aio+aip<<4)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if qM != 0 {
		goto rl
	}
	CH = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	ais = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(CH)+4)) = ais
	ait = *(*int32)(unsafe.Add(a, uint32(CH)))
	aiu = *(*int32)(unsafe.Add(a, uint32(ait)+160))
	CI = aiu
rm:
	*(*int64)(unsafe.Add(a, uint32(lm))) = base.I64_extend_i32_u(CI)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
f9:
	ah1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dL = k + ah1*40
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dL == ah2 {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(bJ)+24)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = f
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(bJ)+26)))
	if eN == 0 {
		goto a6
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qH = eN & 3
	if qH == 0 {
		goto rn
	}
	qI = 40
	qJ = k + (Cu*qI + eN*qI) - qI
	qK = bJ + eN<<2 + 24
	Cv = qH
ro:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(qK))) = qJ
	Cw = Cv - 1
	if Cw != 0 {
		qJ = qJ - 40
		qK = qK - 4
		Cv = Cw
		goto ro
	}
	ll = eN - qH
rp:
	if uint32(eN) < 4 {
		goto a6
	}
	Cx = 40
	fX = k + (ll*Cx + Cu*Cx) - 160
	fY = bJ + ll<<2
	Cy = ll + 4
rq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fY+20))) = fX + 80
	*(*int32)(unsafe.Add(a, uint32(fY+24))) = fX + 120
	Cz = 16
	*(*int32)(unsafe.Add(a, uint32(fY+Cz))) = fX + 40
	*(*int32)(unsafe.Add(a, uint32(fY+12))) = fX
	CA = 4
	CB = Cy - CA
	if CA < CB {
		fX = fX - 160
		fY = fY - Cz
		Cy = CB
		goto rq
	}
a6:
	ah3 = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+16)))
	ah4 = ah3&62016 | 1
	*(*uint16)(unsafe.Add(a, uint32(dL)+16)) = uint16(ah4)
	ah5 = int32(*(*uint16)(unsafe.Add(a, uint32(bJ)+26)))
	ah6 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ah7 = *(*int32)(unsafe.Add(a, uint32(ah6)+16))
	m.StepsLeft = b - 1
	m.T0[ah7].(func(*base.Module, int32, int32, int32))(m, bJ, ah5, bJ+28)
	a = m.M
	b = m.StepsLeft
	ah8 = m.ExcPending
	if ah8 != 0 {
		goto a
	}
	CC = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if CC == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	if 0 < CC {
		goto rr
	}
rs:
	aif = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	aig = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn16547(m, e, s, aif, aig)
	a = m.M
	b = m.StepsLeft
	aih = m.ExcPending
	if aih != 0 {
		goto a
	}
	CF = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = CF
	aii = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aii == CF {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
hJ:
	ahY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ct = k + ahY*40
	ahZ = int32(*(*uint16)(unsafe.Add(a, uint32(Ct)+16)))
	ah0 = ahZ & 63487
	*(*uint16)(unsafe.Add(a, uint32(Ct)+16)) = uint16(ah0)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hK:
	ahP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Cr = 40
	eM = k + ahP*Cr
	ahQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Cs = k + ahQ*Cr
	ahR = int32(*(*uint8)(unsafe.Add(a, uint32(Cs)+17)))
	if ahR&8 != 0 {
		goto rt
	}
	ahV = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+17)))
	if ahV&144 != 0 {
		goto ru
	}
	ahX = 1
	*(*uint16)(unsafe.Add(a, uint32(eM)+16)) = uint16(ahX)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hL:
	ahK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Co = 40
	lk = k + ahK*Co
	Cp = int32(*(*uint16)(unsafe.Add(a, uint32(lk)+16)))
	ahL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Cq = k + ahL*Co
	ahM = int32(*(*uint8)(unsafe.Add(a, uint32(Cq)+16)))
	if ahM&1 != 0 {
		goto rv
	}
	ahO = Cp | 2048
	*(*uint16)(unsafe.Add(a, uint32(lk)+16)) = uint16(ahO)
	aYZ = *(*int64)(unsafe.Add(a, uint32(Cq)))
	*(*uint8)(unsafe.Add(a, uint32(lk)+19)) = uint8(aYZ)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hM:
	ahD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ce = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Ce <= 0 {
		goto rw
	}
	ahE = m.G0
	fW = ahE - 16
	qF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = k + qF*40
	dz = 0
	Cf = qF
rx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(cv+16))))
	if h7&36 != 0 {
		goto ry
	}
	if h7&8 != 0 {
		goto rz
	}
	if h7&2 != 0 {
		goto rA
	}
	if h7&16 == 0 {
		c6 = dz
		goto r
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = 0
	if lj != 0 {
		goto rB
	}
	Xl = dz
rC:
	Xm = Xl + base.I64_extend_i32_s(lj)
	if h7&1024 == 0 {
		c6 = Xm
		goto r
	}
	aYX = int64(*(*int32)(unsafe.Add(a, uint32(cv))))
	c6 = Xm + aYX
r:
	Cl = Cf + 1
	if Cl < Ce+qF {
		cv = cv + 40
		dz = c6
		Cf = Cl
		goto rx
	}
	Xn = c6
rD:
	Cm = k + ahD*40
	ahH = *(*int32)(unsafe.Add(a, uint32(Cm)+8))
	aYY = int64(*(*int32)(unsafe.Add(a, uint32(Cm)+12)))
	Xo = 3
	Xp = base.I64_rem_u_s(Xn, aYY<<(uint(Xo)%64))
	Cn = ahH + base.I32_wrap_i64(int64(uint64(Xp)>>(uint(Xo)%64)))
	ahI = int32(*(*uint8)(unsafe.Add(a, uint32(Cn))))
	ahJ = int32(int64(ahI) | int64(int32(1)<<(uint(base.I32_wrap_i64(Xp)&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Cn))) = uint8(ahJ)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
f8:
	ahv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B5 <= 0 {
		goto rE
	}
	ahw = m.G0
	fV = ahw - 16
	qD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cu = k + qD*40
	dy = 0
	B6 = qD
rF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(cu+16))))
	if h5&36 != 0 {
		goto rG
	}
	if h5&8 != 0 {
		goto rH
	}
	if h5&2 != 0 {
		goto rI
	}
	if h5&16 == 0 {
		c5 = dy
		goto s
	}
	li = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	*(*int64)(unsafe.Add(a, uint32(fV)+8)) = 0
	if li != 0 {
		goto rJ
	}
	Xf = dy
rK:
	Xg = Xf + base.I64_extend_i32_s(li)
	if h5&1024 == 0 {
		c5 = Xg
		goto s
	}
	aYQ = int64(*(*int32)(unsafe.Add(a, uint32(cu))))
	c5 = Xg + aYQ
s:
	Cc = B6 + 1
	if Cc < B5+qD {
		cu = cu + 40
		dy = c5
		B6 = Cc
		goto rF
	}
	Xh = c5
rL:
	Cd = k + ahv*40
	ahz = *(*int32)(unsafe.Add(a, uint32(Cd)+8))
	aYR = int64(*(*int32)(unsafe.Add(a, uint32(Cd)+12)))
	Xi = 3
	Xj = base.I64_rem_u_s(Xh, aYR<<(uint(Xi)%64))
	ahA = int32(*(*uint8)(unsafe.Add(a, uint32(ahz+base.I32_wrap_i64(int64(uint64(Xj)>>(uint(Xi)%64)))))))
	if int32(uint32(ahA)>>(uint(base.I32_wrap_i64(Xj)&7)%32))&1 == 0 {
		goto rM
	}
	ahC = *(*int32)(unsafe.Add(a, uint32(f)+192))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ahC + 1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fv:
	aha = int32(*(*uint8)(unsafe.Add(a, uint32(e)+90)))
	if aha&1 == 0 {
		goto ag
	}
	ahb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+149)))
	if ahb == 254 {
		goto ag
	}
	BP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if BP == 0 {
		goto rN
	}
	qA = BP
rO:
	ahc = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 2 <= ahc {
		goto rP
	}
	ahj = *(*int32)(unsafe.Add(a, uint32(e)+240))
	ahk = *(*int32)(unsafe.Add(a, uint32(e)+236))
	m.StepsLeft = b - 1
	ahl = m.T0[ahk].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, ahj, f, qA)
	a = m.M
	b = m.StepsLeft
	ahm = m.ExcPending
	if ahm != 0 {
		goto a
	}
ag:
	BS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ahn = *(*int32)(unsafe.Add(a, _consts[16]))
	if ahn <= BS {
		goto rQ
	}
	B3 = BS
rR:
	B4 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B3 + B4
	ahu = *(*int32)(unsafe.Add(a, uint32(f)+188))
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = ahu + B4
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
gb:
	ag5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BO = k + ag5*40
	ag6 = *(*int32)(unsafe.Add(a, uint32(BO)))
	ag7 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	lg = 20
	ag8 = base.I32_div_s(d-ag7, lg)
	*(*int64)(unsafe.Add(a, uint32(BO))) = base.I64_extend_i32_s(ag8 - 1)
	ag9 = *(*int32)(unsafe.Add(a, uint32(g+ag6*lg)+8))
	v = f
	w = c
	x = g + ag9*lg - lg
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
rS:
	m.StepsLeft = b - 1
	ag3 = Fn16548(m, f)
	a = m.M
	b = m.StepsLeft
	ag4 = m.ExcPending
	if ag4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ag3
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
gy:
	agP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+152)))
	if agP == 1 {
		goto S
	}
	agQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	agR = *(*int32)(unsafe.Add(a, uint32(qy)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 2 <= h4 {
		goto rT
	}
	Bz = 0
	BA = int32(*(*int16)(unsafe.Add(a, uint32(qy)+34)))
	if BA <= Bz {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	BB = Bz
	BC = BA
rU:
	BD = 2
	if h4 <= BD {
		goto rV
	}
	BE = h4
rW:
	fU = agR + BE*12 - 24
	dd = k + agQ*40
	BF = BB
rX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(fU+10))))
	if BG&96 == 0 {
		goto a7
	}
	BH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1 < BH {
		goto a7
	}
	if BG&32 != 0 {
		qz = dd
		goto db
	}
	if BH == 0 {
		goto a7
	}
	qz = dd + 40
db:
	BN = BF + 1
	if BN < BC {
		fU = fU + 12
		dd = qz
		BF = BN
		goto rX
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gx:
	agv = *(*int32)(unsafe.Add(a, uint32(f)+96))
	agw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	agx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Bq = agv + agw<<2
	dc = agx
rY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(Bq)))
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	agy = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	agz = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if agy != agz {
		goto rZ
	}
	agK = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	agL = int32(*(*uint8)(unsafe.Add(a, uint32(agK))))
	if agL != 0 {
		goto r0
	}
	agN = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+54)))
	pb = agN
	goto b6
fG:
	agp = *(*int32)(unsafe.Add(a, uint32(f)+96))
	agq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Bo = *(*int32)(unsafe.Add(a, uint32(agp+agq<<2)))
	if Bo == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	agr = int32(*(*uint8)(unsafe.Add(a, uint32(Bo)+2)))
	if agr == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Bp <= 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	qw = k + Bp*40
	ags = int32(*(*uint8)(unsafe.Add(a, uint32(qw)+17)))
	if ags&144 != 0 {
		goto r1
	}
	agu = 1
	*(*uint16)(unsafe.Add(a, uint32(qw)+16)) = uint16(agu)
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
f0:
	agn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ago = int32(*(*uint8)(unsafe.Add(a, uint32(k+agn*40)+16)))
	if ago&1 == 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gw:
	agb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	agc = int32(*(*uint8)(unsafe.Add(a, uint32(k+agb*40)+16)))
	if agc&1 == 0 {
		goto r2
	}
r3:
	agf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qv = k + agf*40
	agg = int32(*(*uint8)(unsafe.Add(a, uint32(qv)+17)))
	if agg&144 != 0 {
		goto r4
	}
	agi = 1
	*(*uint16)(unsafe.Add(a, uint32(qv)+16)) = uint16(agi)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fE:
	Bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= Bi {
		goto r5
	}
	Bn = 1
	af7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af8 = int32(*(*uint16)(unsafe.Add(a, uint32(k+af7*40)+16)))
	af9 = int32(*(*uint8)(unsafe.Add(a, uint32(af8&63)+uint32(_consts[17]))))
	le = Bn << (uint(af9-Bn) % 32)
a8:
	aga = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if le&aga != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fZ:
	af1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+af1*40)+16)))
	if af2&1 != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fD:
	afY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lc = k + afY*40
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(lc)+16)))
	if ld&36 != 0 {
		goto r6
	}
	if ld&1 == 0 {
		goto r7
	}
	af0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af0 != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fC:
	afV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	la = k + afV*40
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(la)+16)))
	if lb&36 != 0 {
		goto r8
	}
	if lb&1 != 0 {
		goto r9
	}
	if lb&8 != 0 {
		goto sa
	}
	if lb&18 == 0 {
		zi = float64(0)
		goto dd
	}
	m.StepsLeft = b - 1
	a2O = Fn16250(m, la)
	a = m.M
	b = m.StepsLeft
	afX = m.ExcPending
	if afX != 0 {
		goto a
	}
	zi = a2O
dd:
	if base.F64_ne(zi, float64(0)) != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fB:
	Bb = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Bc = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if Bc != 0 {
		goto sb
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(Bb)+4))
	afU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Bh == afU {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Bh
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gI:
	afI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ba = 40
	fS = k + afI*Ba
	afJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h3 = k + afJ*Ba
	afK = int32(*(*uint8)(unsafe.Add(a, uint32(h3)+17)))
	if afK&144 != 0 {
		goto sc
	}
	afM = 1
	*(*uint16)(unsafe.Add(a, uint32(h3)+16)) = uint16(afM)
sd:
	afN = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+16)))
	if afN&1 != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	afO = 4
	*(*uint16)(unsafe.Add(a, uint32(h3)+16)) = uint16(afO)
	Xc = 0
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(fS)+16)))
	if qt&36 != 0 {
		goto se
	}
	if qt&8 != 0 {
		goto sf
	}
	if qt&18 == 0 {
		ym = Xc
		goto de
	}
	afP = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	if afP == 0 {
		ym = Xc
		goto de
	}
	m.StepsLeft = b - 1
	aYI = Fn16249(m, fS)
	a = m.M
	b = m.StepsLeft
	ym = aYI
de:
	kq = ym
ah:
	*(*int64)(unsafe.Add(a, uint32(h3))) = kq ^ -1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fF:
	afy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A7 = 40
	eL = k + afy*A7
	afz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = k + afz*A7
	afA = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+16)))
	if afA&1 == 0 {
		goto sg
	}
	afF = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+17)))
	if afF&144 != 0 {
		goto sh
	}
	afH = 1
	*(*uint16)(unsafe.Add(a, uint32(eL)+16)) = uint16(afH)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gv:
	afq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A6 = 40
	k6 = k + afq*A6
	afr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k7 = k + afr*A6
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(k7)+16)))
	if k8&36 != 0 {
		goto si
	}
	if k8&1 != 0 {
		goto sj
	}
	if k8&8 != 0 {
		goto sk
	}
	if k8&18 == 0 {
		zf = float64(0)
		goto df
	}
	m.StepsLeft = b - 1
	a2K = Fn16250(m, k7)
	a = m.M
	b = m.StepsLeft
	aft = m.ExcPending
	if aft != 0 {
		goto a
	}
	zf = a2K
df:
	qs = base.F64_ne(zf, float64(0))
dg:
	afu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Xa = base.I64_extend_i32_s(qs ^ afu)
	afv = int32(*(*uint8)(unsafe.Add(a, uint32(k6)+17)))
	if afv&144 != 0 {
		goto sl
	}
	afx = 4
	*(*uint16)(unsafe.Add(a, uint32(k6)+16)) = uint16(afx)
	*(*int64)(unsafe.Add(a, uint32(k6))) = Xa
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fT:
	afg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k2 = k + afg*40
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(k2)+16)))
	if k3&36 != 0 {
		goto sm
	}
	if k3&1 != 0 {
		qq = 2
		goto dh
	}
	if k3&8 != 0 {
		goto sn
	}
	if k3&18 == 0 {
		zd = float64(0)
		goto di
	}
	m.StepsLeft = b - 1
	a2G = Fn16250(m, k2)
	a = m.M
	b = m.StepsLeft
	afh = m.ExcPending
	if afh != 0 {
		goto a
	}
	zd = a2G
di:
	qq = base.F64_ne(zd, float64(0))
dh:
	afi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k4 = k + afi*40
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(k4)+16)))
	if k5&36 != 0 {
		goto so
	}
	if k5&1 != 0 {
		qr = 2
		goto dj
	}
	if k5&8 != 0 {
		goto sp
	}
	if k5&18 == 0 {
		ze = float64(0)
		goto dk
	}
	m.StepsLeft = b - 1
	a2I = Fn16250(m, k4)
	a = m.M
	b = m.StepsLeft
	afj = m.ExcPending
	if afj != 0 {
		goto a
	}
	ze = a2I
dk:
	qr = base.F64_ne(ze, float64(0))
dj:
	afk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h1 = k + afk*40
	afl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if afl == 44 {
		goto sq
	}
	A5 = 12233465
sr:
	W9 = int64(*(*uint8)(unsafe.Add(a, uint32(qq*3+A5+qr))))
	if W9 == 2 {
		goto ss
	}
	*(*int64)(unsafe.Add(a, uint32(h1))) = W9
	afo = int32(*(*uint16)(unsafe.Add(a, uint32(h1)+16)))
	afp = afo&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(h1)+16)) = uint16(afp)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fA:
	if u < 0 {
		goto st
	}
	if u == 0 {
		goto su
	}
	aff = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A4 = 20
	v = f
	w = c
	x = g + aff*A4 - A4
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gu:
	ae0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ae0&1 != 0 {
		goto sv
	}
	qm = 0
sw:
	AT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if AT <= 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	qn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	AU = 40
	ae3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h0 = 0
	qo = qn + 20
	qp = qm
sx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae4 = *(*int32)(unsafe.Add(a, uint32(qn)+16))
	ae5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae4+h0))))
	if qm != 0 {
		goto sy
	}
	AV = h0
sz:
	AW = AV * 40
	AX = k + ae3*AU + AW
	AY = AW + (k + ae2*AU)
	ae7 = *(*int32)(unsafe.Add(a, uint32(qo)))
	m.StepsLeft = b - 1
	k0 = Fn16568(m, AX, AY, ae7)
	a = m.M
	b = m.StepsLeft
	ae8 = m.ExcPending
	if ae8 != 0 {
		goto a
	}
	if k0 != 0 {
		goto sA
	}
	A0 = 4
	A1 = h0 + 1
	if AT != A1 {
		h0 = A1
		qo = qo + A0
		qp = qp + A0
		goto sx
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = 0
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
f2:
	if u != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = 0
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
f1:
	AG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	AH = 40
	cN = k + AG*AH
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+16)))
	AI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = k + AI*AH
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(dJ)+16)))
	AJ = bI & bh
	if AJ&4 != 0 {
		goto sB
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	qj = bI | bh
	if qj&1 != 0 {
		goto sC
	}
	AM = qi & 71
	if 67 <= uint32(AM) {
		goto sD
	}
	if base.B2i32(qj&2 == 0)|base.B2i32(AM != 66) != 0 {
		da = bI
		db = bh
		goto D
	}
	if bh&2 != 0 {
		goto sE
	}
	if bh&44 == 0 {
		goto sF
	}
	m.StepsLeft = b - 1
	aeP = Fn16560(m, dJ, l, 1)
	a = m.M
	b = m.StepsLeft
	aeQ = m.ExcPending
	if aeQ != 0 {
		goto a
	}
	aeR = int32(*(*uint16)(unsafe.Add(a, uint32(dJ)+16)))
	AN = aeR&-3520 | bh&3517
	if AG == AI {
		goto sG
	}
	qk = bI
sH:
	hU = qk
	kY = qk & 65535
	hV = AN
dl:
	if kY&2 != 0 {
		goto sI
	}
	if kY&44 == 0 {
		goto sJ
	}
	m.StepsLeft = b - 1
	aeU = Fn16560(m, cN, l, 1)
	a = m.M
	b = m.StepsLeft
	aeV = m.ExcPending
	if aeV != 0 {
		goto a
	}
	aeW = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+16)))
	da = aeW&-3520 | hU&3517
	db = hV
D:
	aeX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	kZ = Fn16568(m, cN, dJ, aeX)
	a = m.M
	b = m.StepsLeft
	aeY = m.ExcPending
	if aeY != 0 {
		goto a
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if kZ < 0 {
		hW = ql
		hX = da
		hY = db
		fR = kZ
		hZ = 12229707
		goto ai
	}
	if kZ != 0 {
		AO = ql
		AP = da
		AQ = db
		AR = kZ
		goto dm
	}
	hW = ql
	hX = da
	hY = db
	fR = 0
	hZ = 12229713
ai:
	*(*uint16)(unsafe.Add(a, uint32(cN)+16)) = uint16(hX)
	*(*uint16)(unsafe.Add(a, uint32(dJ)+16)) = uint16(hY)
	aeZ = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+hW&255))))
	if aeZ != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = fR
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = fR
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gt:
	aeD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qh = k + aeD*40
	aeE = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+17)))
	if aeE&4 == 0 {
		goto sK
	}
	m.StepsLeft = b - 1
	AE = Fn16355(m, qh)
	a = m.M
	b = m.StepsLeft
	aeF = m.ExcPending
	if aeF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = AE
	if AE != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
sL:
	aeG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	m.StepsLeft = b - 1
	AF = Fn16567(m, qh, aeG, l)
	a = m.M
	b = m.StepsLeft
	aeH = m.ExcPending
	if aeH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = AF
	if AF == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
gs:
	aey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = k + aey*40
	aez = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+16)))
	if aez&36 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+16)))
	if fQ&8 != 0 {
		goto sM
	}
	if fQ&36 != 0 {
		goto sN
	}
	if fQ&18 == 0 {
		kW = fQ
		pJ = float64(0)
		goto a9
	}
	m.StepsLeft = b - 1
	a2E = Fn16250(m, dI)
	a = m.M
	b = m.StepsLeft
	aeA = m.ExcPending
	if aeA != 0 {
		goto a
	}
	aeB = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+16)))
	kW = aeB
	pJ = a2E
a9:
	*(*float64)(unsafe.Add(a, uint32(dI))) = pJ
	aeC = kW&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(dI)+16)) = uint16(aeC)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fz:
	aet = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eK = k + aet*40
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(eK)+16)))
	if fP&4 != 0 {
		AD = fP
		goto dn
	}
	if fP&8 != 0 {
		goto sO
	}
	m.StepsLeft = b - 1
	Fn16566(m, eK, 67, l)
	a = m.M
	b = m.StepsLeft
	aeu = m.ExcPending
	if aeu != 0 {
		goto a
	}
	aev = int32(*(*uint16)(unsafe.Add(a, uint32(eK)+16)))
	hT = aev
ba:
	if hT&4 != 0 {
		AD = hT
		goto dn
	}
	aew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aew != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 20
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
gr:
	aek = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = k + aek*40
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(cs)+16)))
	if c9&36 != 0 {
		goto sP
	}
	if c9&8 != 0 {
		goto sQ
	}
	W6 = 0
	if c9&18 == 0 {
		eJ = c9
		et = W6
		goto E
	}
	ael = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if ael == 0 {
		eJ = c9
		et = W6
		goto E
	}
	aem = m.G0
	AA = 16
	hS = aem - AA
	m.G0 = hS
	*(*int64)(unsafe.Add(a, uint32(hS)+8)) = 0
	aen = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	aeo = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aep = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+18)))
	m.StepsLeft = b - 1
	aeq = Fn16391(m, aen, hS+8, aeo, aep)
	a = m.M
	b = m.StepsLeft
	aYA = *(*int64)(unsafe.Add(a, uint32(hS)+8))
	m.G0 = hS + AA
	aer = int32(*(*uint16)(unsafe.Add(a, uint32(cs)+16)))
	eJ = aer
	et = aYA
E:
	*(*int64)(unsafe.Add(a, uint32(cs))) = et
	aes = eJ&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(cs)+16)) = uint16(aes)
	aYB = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	*(*int64)(unsafe.Add(a, uint32(cs))) = et + aYB
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gF:
	adY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qe = 40
	fO = k + adY*qe
	adZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eH = k + adZ*qe
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+16)))
	ad0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = k + ad0*qe
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(dG)+16)))
	if (kV|eI)&1 != 0 {
		goto sR
	}
	if kV&36 != 0 {
		goto sS
	}
	if kV&8 != 0 {
		goto sT
	}
	W1 = 0
	if kV&18 == 0 {
		dH = eI
		cc = W1
		goto F
	}
	ad4 = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if ad4 == 0 {
		dH = eI
		cc = W1
		goto F
	}
	ad5 = m.G0
	Ax = 16
	hQ = ad5 - Ax
	m.G0 = hQ
	*(*int64)(unsafe.Add(a, uint32(hQ)+8)) = 0
	ad6 = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	ad7 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	ad8 = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+18)))
	m.StepsLeft = b - 1
	ad9 = Fn16391(m, ad6, hQ+8, ad7, ad8)
	a = m.M
	b = m.StepsLeft
	aYw = *(*int64)(unsafe.Add(a, uint32(hQ)+8))
	m.G0 = hQ + Ax
	aea = int32(*(*uint16)(unsafe.Add(a, uint32(dG)+16)))
	dH = aea
	cc = aYw
F:
	if dH&36 != 0 {
		goto sU
	}
	Ay = dH & 65535
	if Ay&8 != 0 {
		goto sV
	}
	W2 = 0
	if Ay&18 == 0 {
		bO = W2
		goto G
	}
	aeb = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if aeb == 0 {
		bO = W2
		goto G
	}
	aec = m.G0
	Az = 16
	hR = aec - Az
	m.G0 = hR
	*(*int64)(unsafe.Add(a, uint32(hR)+8)) = 0
	aed = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	aee = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	aef = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+18)))
	m.StepsLeft = b - 1
	aeg = Fn16391(m, aed, hR+8, aee, aef)
	a = m.M
	b = m.StepsLeft
	aYy = *(*int64)(unsafe.Add(a, uint32(hR)+8))
	m.G0 = hR + Az
	bO = aYy
G:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch qf - 103 {
	case 0:
		goto sW
	case 1:
		goto sX
	default:
	}
	if bO == 0 {
		fC = cc
		goto H
	}
	aeh = base.B2i32(bO < 0)
	if bO < 0 {
		goto sY
	}
	qg = qf
sZ:
	if bO <= -64 {
		goto s0
	}
	W3 = 0 - bO
s1:
	if bO < 0 {
		goto s2
	}
	kp = bO
s3:
	if 64 <= kp {
		goto s4
	}
	if qg&255 == 105 {
		goto s5
	}
	W5 = int64(uint64(cc) >> (uint(kp) % 64))
	if 0 <= cc {
		goto s6
	}
	fC = int64(-1)<<(uint(64-kp)%64) | W5
H:
	*(*int64)(unsafe.Add(a, uint32(fO))) = fC
	aei = int32(*(*uint16)(unsafe.Add(a, uint32(fO)+16)))
	aej = aei&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(fO)+16)) = uint16(aej)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gq:
	Aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Aw == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	kU = k + Aw*40
	adV = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+17)))
	if adV&144 != 0 {
		goto s7
	}
	adX = 4
	*(*uint16)(unsafe.Add(a, uint32(kU)+16)) = uint16(adX)
	*(*int64)(unsafe.Add(a, uint32(kU))) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gG:
	adM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qb = 40
	c8 = k + adM*qb
	adN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = k + adN*qb
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+16)))
	adO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b2 = k + adO*qb
	qd = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+16)))
	if qc&qd&4 != 0 {
		Wn = aT
		goto bZ
	}
	if (qc|qd)&1 != 0 {
		goto x
	}
	Ar = qc & 45
	if Ar != 0 {
		goto s8
	}
	m.StepsLeft = b - 1
	adP = Fn16565(m, cd)
	a = m.M
	b = m.StepsLeft
	adQ = m.ExcPending
	if adQ != 0 {
		goto a
	}
	adR = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+16)))
	As = adP
	At = adR
s9:
	Au = At & 45
	if Au != 0 {
		goto ta
	}
	m.StepsLeft = b - 1
	adS = Fn16565(m, b2)
	a = m.M
	b = m.StepsLeft
	adT = m.ExcPending
	if adT != 0 {
		goto a
	}
	Av = adS
tb:
	if Av&As&4 == 0 {
		goto y
	}
	adU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Wn = adU
	goto bZ
gH:
	Ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p9 = 40
	bQ = k + Ai*p9
	Aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = k + Aj*p9
	Ak = int32(*(*uint16)(unsafe.Add(a, uint32(cM)+16)))
	adk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dF = k + adk*p9
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(dF)+16)))
	if (Ak|kS)&1 != 0 {
		goto tc
	}
	if kS&18 == 0 {
		goto td
	}
	if kS&1024 == 0 {
		kT = Ak
		Al = kS
		goto te
	}
	m.StepsLeft = b - 1
	adq = Fn16355(m, dF)
	a = m.M
	b = m.StepsLeft
	adr = m.ExcPending
	if adr != 0 {
		goto a
	}
	if adq != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
tf:
	ads = int32(*(*uint16)(unsafe.Add(a, uint32(dF)+16)))
	adt = int32(*(*uint16)(unsafe.Add(a, uint32(cM)+16)))
	kT = adt
	Al = ads & -3
te:
	if kT&18 == 0 {
		goto tg
	}
	if kT&1024 == 0 {
		Am = kT
		goto th
	}
	m.StepsLeft = b - 1
	adw = Fn16355(m, cM)
	a = m.M
	b = m.StepsLeft
	adx = m.ExcPending
	if adx != 0 {
		goto a
	}
	if adw != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
ti:
	ady = int32(*(*uint16)(unsafe.Add(a, uint32(cM)+16)))
	Am = ady & -3
th:
	aYs = int64(*(*int32)(unsafe.Add(a, uint32(cM)+12)))
	aYt = int64(*(*int32)(unsafe.Add(a, uint32(dF)+12)))
	pq = aYs + aYt
	aYu = int64(*(*int32)(unsafe.Add(a, uint32(e)+128)))
	if aYu < pq {
		goto p
	}
	An = base.B2i32(Ai == Aj)
	m.StepsLeft = b - 1
	adz = Fn16296(m, bQ, base.I32_wrap_i64(pq)+2, An)
	a = m.M
	b = m.StepsLeft
	adA = m.ExcPending
	if adA != 0 {
		goto a
	}
	if adz != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	adB = int32(*(*uint16)(unsafe.Add(a, uint32(bQ)+16)))
	adC = adB&62016 | 2
	*(*uint16)(unsafe.Add(a, uint32(bQ)+16)) = uint16(adC)
	if An == 0 {
		goto tj
	}
tk:
	Ap = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if Ap != 0 {
		goto tl
	}
tm:
	*(*uint16)(unsafe.Add(a, uint32(dF)+16)) = uint16(Al)
	if 1 < uint32(l) {
		goto tn
	}
	W0 = pq
to:
	qa = base.I32_wrap_i64(W0)
	adI = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	Aq = 0
	*(*uint8)(unsafe.Add(a, uint32(qa+adI))) = uint8(Aq)
	adJ = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*uint8)(unsafe.Add(a, uint32(adJ+qa+1))) = uint8(Aq)
	*(*uint8)(unsafe.Add(a, uint32(bQ)+18)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = qa
	adK = int32(*(*uint16)(unsafe.Add(a, uint32(bQ)+16)))
	adL = adK | 512
	*(*uint16)(unsafe.Add(a, uint32(bQ)+16)) = uint16(adL)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gp:
	ac8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac8 | 1 + 2
	ac9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = k + ac9*40
	ada = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if ada != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	adb = *(*int32)(unsafe.Add(a, uint32(e)+516))
	if adb == 0 {
		goto do
	}
	adc = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if adc == 0 {
		goto do
	}
	m.StepsLeft = b - 1
	Ah = Fn16549(m, f, 1)
	a = m.M
	b = m.StepsLeft
	add = m.ExcPending
	if add != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Ah
	if Ah != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
do:
	ade = int32(*(*uint8)(unsafe.Add(a, uint32(e)+90)))
	if ade&4 != 0 {
		goto tp
	}
tq:
	adj = base.I32_div_s(d-g, int32(20))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = adj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 100
	goto n
gn:
	aYr = *(*int64)(unsafe.Add(a, uint32(f)+64))
	if aYr != 0 {
		goto rS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gm:
	ac3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ag = 40
	WZ = *(*int64)(unsafe.Add(a, uint32(k+ac3*Ag)))
	ac4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kR = k + ac4*Ag
	ac5 = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+17)))
	if ac5&144 != 0 {
		goto tr
	}
	ac7 = 4
	*(*uint16)(unsafe.Add(a, uint32(kR)+16)) = uint16(ac7)
	*(*int64)(unsafe.Add(a, uint32(kR))) = WZ
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gl:
	acV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Af = 40
	hP = k + acV*Af
	acW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eG = k + acW*Af
	acX = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+17)))
	if acX&144 != 0 {
		goto ts
	}
	acZ = *(*int32)(unsafe.Add(a, uint32(hP)+16))
	*(*int32)(unsafe.Add(a, uint32(eG)+16)) = acZ
	aYp = *(*int64)(unsafe.Add(a, uint32(hP)+8))
	*(*int64)(unsafe.Add(a, uint32(eG)+8)) = aYp
	aYq = *(*int64)(unsafe.Add(a, uint32(hP)))
	*(*int64)(unsafe.Add(a, uint32(eG))) = aYq
	ac0 = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+17)))
	if ac0&32 != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	ac1 = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+16)))
	ac2 = ac1&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(eG)+16)) = uint16(ac2)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gk:
	acJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ab = 40
	acK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	acL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p4 = acJ * Ab
	p5 = acK * Ab
	p6 = acL
tt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = p4 + k
	c7 = p5 + k
	acM = int32(*(*uint8)(unsafe.Add(a, uint32(c7+17))))
	if acM&144 != 0 {
		goto tu
	}
	Ac = c7 + 16
	p7 = *(*int32)(unsafe.Add(a, uint32(hO)+16))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = p7
	aYn = *(*int64)(unsafe.Add(a, uint32(hO)+8))
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = aYn
	aYo = *(*int64)(unsafe.Add(a, uint32(hO)))
	*(*int64)(unsafe.Add(a, uint32(c7))) = aYo
	acP = int32(*(*uint8)(unsafe.Add(a, uint32(hO+17))))
	if acP&32 != 0 {
		kQ = p7
		goto dp
	}
	Ad = p7&-28673 | 16384
	*(*uint16)(unsafe.Add(a, uint32(Ac))) = uint16(Ad)
	kQ = Ad
dp:
	if kQ&16384 != 0 {
		goto tv
	}
	p8 = kQ
tw:
	if p8&2048 == 0 {
		goto dq
	}
	acT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if acT&2 == 0 {
		goto dq
	}
	acU = p8 & 63487
	*(*uint16)(unsafe.Add(a, uint32(c7+16))) = uint16(acU)
dq:
	if p6 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	Ae = 40
	p4 = p4 + Ae
	p5 = p5 + Ae
	p6 = p6 - 1
	goto tt
gj:
	acz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z6 = 40
	acA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	acB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p2 = acA * z6
	p3 = acz * z6
	z7 = acB
tx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = p2 + k
	acC = int32(*(*uint8)(unsafe.Add(a, uint32(cL+17))))
	if acC&144 == 0 {
		goto ty
	}
tz:
	m.StepsLeft = b - 1
	Fn16353(m, cL)
	a = m.M
	b = m.StepsLeft
	acE = m.ExcPending
	if acE != 0 {
		goto a
	}
tA:
	eF = p3 + k
	aYi = *(*int64)(unsafe.Add(a, uint32(eF)+32))
	*(*int64)(unsafe.Add(a, uint32(cL)+32)) = aYi
	aYj = *(*int64)(unsafe.Add(a, uint32(eF)+24))
	*(*int64)(unsafe.Add(a, uint32(cL)+24)) = aYj
	z8 = 16
	aYk = *(*int64)(unsafe.Add(a, uint32(eF)+16))
	*(*int64)(unsafe.Add(a, uint32(cL+z8))) = aYk
	aYl = *(*int64)(unsafe.Add(a, uint32(eF)+8))
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = aYl
	aYm = *(*int64)(unsafe.Add(a, uint32(eF)))
	*(*int64)(unsafe.Add(a, uint32(cL))) = aYm
	*(*int32)(unsafe.Add(a, uint32(eF+24))) = 0
	acF = 1
	*(*uint16)(unsafe.Add(a, uint32(eF+z8))) = uint16(acF)
	acG = int32(*(*uint8)(unsafe.Add(a, uint32(cL+17))))
	if acG&64 != 0 {
		goto tB
	}
tC:
	z9 = 40
	Aa = z7 - 1
	if Aa != 0 {
		p2 = p2 + z9
		p3 = p3 + z9
		z7 = Aa
		goto tx
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gi:
	acq = *(*int32)(unsafe.Add(a, uint32(f)+100))
	acr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z1 = 40
	kO = acq + acr*z1
	kP = kO - z1
	z2 = int32(*(*uint16)(unsafe.Add(a, uint32(kO-24))))
	if z2&18 != 0 {
		goto tD
	}
tE:
	acv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fN = k + acv*40
	acw = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+17)))
	if acw&144 != 0 {
		goto tF
	}
tG:
	z5 = *(*int32)(unsafe.Add(a, uint32(kP)+16))
	*(*int32)(unsafe.Add(a, uint32(fN)+16)) = z5
	aYg = *(*int64)(unsafe.Add(a, uint32(kP)+8))
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = aYg
	aYh = *(*int64)(unsafe.Add(a, uint32(kP)))
	*(*int64)(unsafe.Add(a, uint32(fN))) = aYh
	acy = z5&36799 | 8256
	*(*uint16)(unsafe.Add(a, uint32(fN)+16)) = uint16(acy)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gh:
	acc = *(*int32)(unsafe.Add(a, uint32(f)+88))
	acd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b1 = acc + acd*40
	ace = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+17)))
	if ace&144 != 0 {
		goto tH
	}
	acg = 4
	*(*uint16)(unsafe.Add(a, uint32(b1)+16)) = uint16(acg)
tI:
	p1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	zX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if zX == 0 {
		goto tJ
	}
	z0 = 0
	m.StepsLeft = b - 1
	aco = Fn16299(m, b1, zX, base.I64_extend_i32_s(p1), z0, z0)
	a = m.M
	b = m.StepsLeft
	acp = m.ExcPending
	if acp != 0 {
		goto a
	}
tK:
	*(*uint8)(unsafe.Add(a, uint32(b1)+18)) = uint8(l)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gg:
	ab9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	zW = k + ab9*40
	aca = int32(*(*uint16)(unsafe.Add(a, uint32(zW)+16)))
	acb = aca&65472 | 1
	*(*uint16)(unsafe.Add(a, uint32(zW)+16)) = uint16(acb)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gf:
	zP = *(*int32)(unsafe.Add(a, uint32(f)+88))
	pZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hN = zP + pZ*40
	ab0 = int32(*(*uint8)(unsafe.Add(a, uint32(hN)+17)))
	if ab0&144 != 0 {
		goto tL
	}
	ab3 = 4
	*(*uint16)(unsafe.Add(a, uint32(hN)+16)) = uint16(ab3)
	zQ = pZ
tM:
	*(*int32)(unsafe.Add(a, uint32(hN)+12)) = 0
	ab4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab4 != 0 {
		goto tN
	}
	p0 = 1
tO:
	*(*uint16)(unsafe.Add(a, uint32(hN)+16)) = uint16(p0)
	ab5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	zR = ab5 - zQ
	if zR <= 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	zS = 40
	eE = zP + pZ*zS + zS
	zT = zR + 1
tP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab6 = int32(*(*uint8)(unsafe.Add(a, uint32(eE+17))))
	if ab6&144 != 0 {
		goto tQ
	}
	ab8 = 1
	*(*uint16)(unsafe.Add(a, uint32(eE+16))) = uint16(ab8)
tR:
	*(*int32)(unsafe.Add(a, uint32(eE+12))) = 0
	*(*uint16)(unsafe.Add(a, uint32(eE+16))) = uint16(p0)
	zU = 1
	zV = zT - zU
	if zU < zV {
		eE = eE + 40
		zT = zV
		goto tP
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
bP:
	abR = *(*int32)(unsafe.Add(a, uint32(f)+88))
	abS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dE = abR + abS*40
	abT = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+17)))
	if abT&144 != 0 {
		goto tS
	}
	abV = 4
	*(*uint16)(unsafe.Add(a, uint32(dE)+16)) = uint16(abV)
tT:
	abW = 8706
	*(*uint16)(unsafe.Add(a, uint32(dE)+16)) = uint16(abW)
	abX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = abX
	*(*uint8)(unsafe.Add(a, uint32(dE)+18)) = uint8(l)
	abY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = abY
	zO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if zO <= 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aYe = *(*int64)(unsafe.Add(a, uint32(k+zO*40)))
	aYf = int64(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if aYe != aYf {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	abZ = 8720
	*(*uint16)(unsafe.Add(a, uint32(dE)+16)) = uint16(abZ)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gL:
	aby = *(*int32)(unsafe.Add(a, uint32(f)+88))
	abz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = aby + abz*40
	abA = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+17)))
	if abA&144 != 0 {
		goto tU
	}
	abC = 4
	*(*uint16)(unsafe.Add(a, uint32(b0)+16)) = uint16(abC)
tV:
	pV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if pV != 0 {
		goto tW
	}
	pW = 0
tX:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = pW
	if l != 1 {
		goto tY
	}
	zN = pW
tZ:
	abP = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if abP < zN {
		goto p
	}
	abQ = 74
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(abQ)
	goto bP
hh:
	abs = *(*int32)(unsafe.Add(a, uint32(f)+88))
	abt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hM = abs + abt*40
	abu = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+17)))
	if abu&144 != 0 {
		goto t0
	}
	abw = 4
	*(*uint16)(unsafe.Add(a, uint32(hM)+16)) = uint16(abw)
t1:
	abx = 8
	*(*uint16)(unsafe.Add(a, uint32(hM)+16)) = uint16(abx)
	aYc = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	aYd = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	*(*int64)(unsafe.Add(a, uint32(hM))) = aYc | aYd<<32
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ge:
	abn = *(*int32)(unsafe.Add(a, uint32(f)+88))
	abo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kN = abn + abo*40
	abp = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+17)))
	if abp&144 != 0 {
		goto t2
	}
	abr = 4
	*(*uint16)(unsafe.Add(a, uint32(kN)+16)) = uint16(abr)
t3:
	aYa = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	aYb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	*(*int64)(unsafe.Add(a, uint32(kN))) = aYa | aYb<<32
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
gd:
	abi = *(*int32)(unsafe.Add(a, uint32(f)+88))
	abj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kM = abi + abj*40
	abk = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+17)))
	if abk&144 != 0 {
		goto t4
	}
	abm = 4
	*(*uint16)(unsafe.Add(a, uint32(kM)+16)) = uint16(abm)
t5:
	aX9 = int64(*(*int32)(unsafe.Add(a, uint32(d)+4)))
	*(*int64)(unsafe.Add(a, uint32(kM))) = aX9
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
bO:
	kL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if pR != 0 {
		goto t6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = kL
	aa0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(aa0)
	if kL == 0 {
		goto t7
	}
t8:
	zD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if zD <= 0 {
		goto dr
	}
	aa1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aa1 != 0 {
		goto dr
	}
	pT = 0
	hL = k + zD*40
	if hL == pT {
		pU = pT
		goto bb
	}
	zE = int32(*(*uint16)(unsafe.Add(a, uint32(hL)+16)))
	zF = 514
	if zE&zF != zF {
		goto ds
	}
	aa2 = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+18)))
	if aa2 != 1 {
		goto ds
	}
	aa3 = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	zG = aa3
t9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = zG
	m.StepsLeft = b - 1
	Fn16297(m, f, 8515931, c+32)
	a = m.M
	b = m.StepsLeft
	aa6 = m.ExcPending
	if aa6 != 0 {
		goto a
	}
bc:
	abe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn16562(m, f, abe, d, g)
	a = m.M
	b = m.StepsLeft
	abf = m.ExcPending
	if abf != 0 {
		goto a
	}
t7:
	m.StepsLeft = b - 1
	zJ = Fn16352(m, f)
	a = m.M
	b = m.StepsLeft
	abg = m.ExcPending
	if abg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = zJ
	if zJ == 5 {
		goto ua
	}
	abh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if abh != 0 {
		goto ub
	}
	zK = 101
uc:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = zK
	goto n
gc:
	aaR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aaS = int32(*(*uint8)(unsafe.Add(a, uint32(k+aaR*40)+16)))
	if aaS&1 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	goto bO
fy:
	aaN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pQ = k + aaN*40
	aaO = 4
	*(*uint16)(unsafe.Add(a, uint32(pQ)+16)) = uint16(aaO)
	aaP = *(*int32)(unsafe.Add(a, uint32(pQ)))
	zA = 20
	aaQ = base.I32_div_s(d-g, zA)
	*(*int64)(unsafe.Add(a, uint32(pQ))) = base.I64_extend_i32_s(aaQ)
	v = f
	w = c
	x = g + aaP*zA
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fx:
	aaJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	zz = k + aaJ*40
	aaK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(zz))) = base.I64_extend_i32_s(aaK - 1)
	aaL = 4
	*(*uint16)(unsafe.Add(a, uint32(zz)+16)) = uint16(aaL)
	aaM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aaM == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
ga:
	aaG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	zy = k + aaG*40
	aaH = int32(*(*uint8)(unsafe.Add(a, uint32(zy)+16)))
	if aaH&4 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aaI = *(*int32)(unsafe.Add(a, uint32(zy)))
	v = f
	w = c
	x = g + aaI*20
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
fw:
	aaD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	zx = k + aaD*40
	aaE = 4
	*(*uint16)(unsafe.Add(a, uint32(zx)+16)) = uint16(aaE)
	aaF = base.I32_div_s(d-g, int32(20))
	*(*int64)(unsafe.Add(a, uint32(zx))) = base.I64_extend_i32_s(aaF)
	goto w
ht:
	aaC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = aaC
	goto cN
t6:
	if kL != 0 {
		goto ud
	}
	aaU = *(*int32)(unsafe.Add(a, uint32(pR)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = aaU
	WY = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = WY
	aaV = *(*int32)(unsafe.Add(a, uint32(f)+216))
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = aaV - 1
	aX8 = *(*int64)(unsafe.Add(a, uint32(e)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = WY + aX8
	m.StepsLeft = b - 1
	zB = Fn16545(m, pR)
	a = m.M
	b = m.StepsLeft
	aaW = m.ExcPending
	if aaW != 0 {
		goto a
	}
	pS = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aaX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aaX == 4 {
		goto ue
	}
	zC = zB
uf:
	aaZ = *(*int32)(unsafe.Add(a, uint32(f)+88))
	v = f
	w = c
	x = pS + zC*20
	y = e
	z = aaZ
	A = l
	B = pS
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ud:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = kL
	aaT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(aaT)
	goto t8
a:
	m.StepsLeft = b
	return 0
ue:
	aaY = *(*int32)(unsafe.Add(a, uint32(pS+zB*20)+8))
	zC = aaY - 1
	goto uf
dr:
	zH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if zH != 0 {
		goto ug
	}
	abc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = abc
	m.StepsLeft = b - 1
	Fn16297(m, f, 8515931, c+48)
	a = m.M
	b = m.StepsLeft
	abd = m.ExcPending
	if abd != 0 {
		goto a
	}
	goto bc
bb:
	zG = pU
	goto t9
ds:
	if zE&1 != 0 {
		pU = pT
		goto bb
	}
	m.StepsLeft = b - 1
	aa4 = Fn16251(m, hL, 1)
	a = m.M
	b = m.StepsLeft
	aa5 = m.ExcPending
	if aa5 != 0 {
		goto a
	}
	pU = aa4
	goto bb
ug:
	aa7 = *(*int32)(unsafe.Add(a, uint32(zH<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aa7
	m.StepsLeft = b - 1
	Fn16297(m, f, 8740233, c+80)
	a = m.M
	b = m.StepsLeft
	aa8 = m.ExcPending
	if aa8 != 0 {
		goto a
	}
	zI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if zI == 0 {
		goto bc
	}
	aa9 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = zI
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa9
	m.StepsLeft = b - 1
	aba = Fn16394(m, e, 8510991, c - -64)
	a = m.M
	b = m.StepsLeft
	abb = m.ExcPending
	if abb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aba
	goto bc
ua:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 5
	goto n
ub:
	zK = 1
	goto uc
t4:
	m.StepsLeft = b - 1
	Fn16563(m, kM)
	a = m.M
	b = m.StepsLeft
	abl = m.ExcPending
	if abl != 0 {
		goto a
	}
	goto t5
t2:
	m.StepsLeft = b - 1
	Fn16563(m, kN)
	a = m.M
	b = m.StepsLeft
	abq = m.ExcPending
	if abq != 0 {
		goto a
	}
	goto t3
t0:
	m.StepsLeft = b - 1
	Fn16563(m, hM)
	a = m.M
	b = m.StepsLeft
	abv = m.ExcPending
	if abv != 0 {
		goto a
	}
	goto t1
tU:
	m.StepsLeft = b - 1
	Fn16563(m, b0)
	a = m.M
	b = m.StepsLeft
	abB = m.ExcPending
	if abB != 0 {
		goto a
	}
	goto tV
tW:
	m.StepsLeft = b - 1
	abD = Fn18585(m, pV)
	a = m.M
	b = m.StepsLeft
	pW = abD & 1073741823
	goto tX
tY:
	m.StepsLeft = b - 1
	zL = Fn16299(m, b0, pV, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	abE = m.ExcPending
	if abE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = zL
	if zL != 0 {
		goto p
	}
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+16)))
	if pX&2 == 0 {
		goto uh
	}
	abF = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+18)))
	if abF == l {
		pY = pX
		goto dt
	}
	m.StepsLeft = b - 1
	abG = Fn16365(m, b0, l)
	a = m.M
	b = m.StepsLeft
	abH = m.ExcPending
	if abH != 0 {
		goto a
	}
	if abG != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	abI = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+16)))
	pY = abI
dt:
	*(*int32)(unsafe.Add(a, uint32(b0)+24)) = 0
	abJ = pY | 8192
	*(*uint16)(unsafe.Add(a, uint32(b0)+16)) = uint16(abJ)
	abK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if abK == 249 {
		goto ui
	}
uj:
	abN = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = abN
	abO = 249
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(abO)
	zM = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = zM
	zN = zM
	goto tZ
uh:
	*(*uint8)(unsafe.Add(a, uint32(b0)+18)) = uint8(l)
	pY = pX
	goto dt
ui:
	abL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn16260(m, e, abL)
	a = m.M
	b = m.StepsLeft
	abM = m.ExcPending
	if abM != 0 {
		goto a
	}
	goto uj
tS:
	m.StepsLeft = b - 1
	Fn16563(m, dE)
	a = m.M
	b = m.StepsLeft
	abU = m.ExcPending
	if abU != 0 {
		goto a
	}
	goto tT
tL:
	m.StepsLeft = b - 1
	Fn16563(m, hN)
	a = m.M
	b = m.StepsLeft
	ab1 = m.ExcPending
	if ab1 != 0 {
		goto a
	}
	ab2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	zQ = ab2
	goto tM
tN:
	p0 = 257
	goto tO
tQ:
	m.StepsLeft = b - 1
	Fn16300(m, eE)
	a = m.M
	b = m.StepsLeft
	ab7 = m.ExcPending
	if ab7 != 0 {
		goto a
	}
	goto tR
tH:
	m.StepsLeft = b - 1
	Fn16563(m, b1)
	a = m.M
	b = m.StepsLeft
	acf = m.ExcPending
	if acf != 0 {
		goto a
	}
	goto tI
tJ:
	ach = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+17)))
	if ach&144 == 0 {
		goto uk
	}
ul:
	m.StepsLeft = b - 1
	Fn16353(m, b1)
	a = m.M
	b = m.StepsLeft
	acj = m.ExcPending
	if acj != 0 {
		goto a
	}
um:
	ack = 1040
	*(*uint16)(unsafe.Add(a, uint32(b1)+16)) = uint16(ack)
	acl = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+18)) = uint8(acl)
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = 0
	zY = 0
	if zY < p1 {
		goto un
	}
	zZ = zY
uo:
	*(*int32)(unsafe.Add(a, uint32(b1))) = zZ
	m.StepsLeft = b - 1
	acm = Fn16355(m, b1)
	a = m.M
	b = m.StepsLeft
	acn = m.ExcPending
	if acn != 0 {
		goto a
	}
	if acm == 0 {
		goto tK
	}
	at = f
	au = c
	av = d
	ar = e
	aw = g
	ax = i
	ay = j
	az = h
	goto e
uk:
	aci = *(*int32)(unsafe.Add(a, uint32(b1)+24))
	if aci == 0 {
		goto um
	}
	goto ul
un:
	zZ = p1
	goto uo
tD:
	z3 = *(*int32)(unsafe.Add(a, uint32(kO-28)))
	if z2&1024 != 0 {
		goto up
	}
	z4 = z3
uq:
	act = *(*int32)(unsafe.Add(a, uint32(kO-20)))
	acu = *(*int32)(unsafe.Add(a, uint32(act)+128))
	if acu < z4 {
		goto p
	}
	goto tE
up:
	acs = *(*int32)(unsafe.Add(a, uint32(kP)))
	z4 = acs + z3
	goto uq
tF:
	m.StepsLeft = b - 1
	Fn16300(m, fN)
	a = m.M
	b = m.StepsLeft
	acx = m.ExcPending
	if acx != 0 {
		goto a
	}
	goto tG
ty:
	acD = *(*int32)(unsafe.Add(a, uint32(cL+24)))
	if acD == 0 {
		goto tA
	}
	goto tz
tB:
	m.StepsLeft = b - 1
	acH = Fn16360(m, cL)
	a = m.M
	b = m.StepsLeft
	acI = m.ExcPending
	if acI != 0 {
		goto a
	}
	if acH != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	goto tC
tu:
	m.StepsLeft = b - 1
	Fn16564(m, c7, hO, 16384)
	a = m.M
	b = m.StepsLeft
	acN = m.ExcPending
	if acN != 0 {
		goto a
	}
	acO = int32(*(*uint16)(unsafe.Add(a, uint32(c7+16))))
	kQ = acO
	goto dp
tv:
	m.StepsLeft = b - 1
	acQ = Fn16360(m, c7)
	a = m.M
	b = m.StepsLeft
	acR = m.ExcPending
	if acR != 0 {
		goto a
	}
	if acQ != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	acS = int32(*(*uint16)(unsafe.Add(a, uint32(c7+16))))
	p8 = acS
	goto tw
ts:
	m.StepsLeft = b - 1
	Fn16564(m, eG, hP, 16384)
	a = m.M
	b = m.StepsLeft
	acY = m.ExcPending
	if acY != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
tr:
	m.StepsLeft = b - 1
	Fn16298(m, kR, WZ)
	a = m.M
	b = m.StepsLeft
	ac6 = m.ExcPending
	if ac6 != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
tp:
	adf = *(*int32)(unsafe.Add(a, uint32(e)+240))
	adg = *(*int32)(unsafe.Add(a, uint32(e)+236))
	m.StepsLeft = b - 1
	adh = m.T0[adg].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, adf, f, 0)
	a = m.M
	b = m.StepsLeft
	adi = m.ExcPending
	if adi != 0 {
		goto a
	}
	goto tq
tc:
	adl = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+17)))
	if adl&144 == 0 {
		adn = 1
		*(*uint16)(unsafe.Add(a, uint32(bQ)+16)) = uint16(adn)
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn16300(m, bQ)
	a = m.M
	b = m.StepsLeft
	adm = m.ExcPending
	if adm != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
td:
	m.StepsLeft = b - 1
	ado = Fn16560(m, dF, l, 0)
	a = m.M
	b = m.StepsLeft
	adp = m.ExcPending
	if adp != 0 {
		goto a
	}
	if ado == 0 {
		goto tf
	}
	at = f
	au = c
	av = d
	ar = e
	aw = g
	ax = i
	ay = j
	az = h
	goto e
tg:
	m.StepsLeft = b - 1
	adu = Fn16560(m, cM, l, 0)
	a = m.M
	b = m.StepsLeft
	adv = m.ExcPending
	if adv != 0 {
		goto a
	}
	if adu == 0 {
		goto ti
	}
	at = f
	au = c
	av = d
	ar = e
	aw = g
	ax = i
	ay = j
	az = h
	goto e
tj:
	Ao = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	if Ao != 0 {
		goto ur
	}
us:
	*(*uint16)(unsafe.Add(a, uint32(cM)+16)) = uint16(Am)
	goto tk
ur:
	adD = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	adE = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	base.MemoryCopy(m, adD, adE, Ao)
	goto us
tl:
	adF = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	adG = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	adH = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	base.MemoryCopy(m, adF+adG, adH, Ap)
	goto tm
tn:
	W0 = pq & 4294967294
	goto to
s8:
	As = Ar
	At = qd
	goto s9
ta:
	Av = Au
	goto tb
s7:
	m.StepsLeft = b - 1
	Fn16298(m, kU, 0)
	a = m.M
	b = m.StepsLeft
	adW = m.ExcPending
	if adW != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
sR:
	ad1 = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+17)))
	if ad1&144 == 0 {
		ad3 = 1
		*(*uint16)(unsafe.Add(a, uint32(fO)+16)) = uint16(ad3)
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn16300(m, fO)
	a = m.M
	b = m.StepsLeft
	ad2 = m.ExcPending
	if ad2 != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
sS:
	aYv = *(*int64)(unsafe.Add(a, uint32(eH)))
	dH = eI
	cc = aYv
	goto F
sT:
	za = *(*float64)(unsafe.Add(a, uint32(eH)))
	if base.F64_lt(za, float64(-9.223372036854775e+18)) != 0 {
		goto ut
	}
	if base.F64_gt(za, float64(9.223372036854775e+18)) != 0 {
		goto uu
	}
	dH = eI
	cc = base.I64_trunc_sat_f64_s(za)
	goto F
ut:
	dH = eI
	cc = int64(-9223372036854775807 - 1)
	goto F
uu:
	dH = eI
	cc = 9223372036854775807
	goto F
sU:
	aYx = *(*int64)(unsafe.Add(a, uint32(dG)))
	bO = aYx
	goto G
sV:
	zb = *(*float64)(unsafe.Add(a, uint32(dG)))
	if base.F64_lt(zb, float64(-9.223372036854775e+18)) != 0 {
		goto uv
	}
	if base.F64_gt(zb, float64(9.223372036854775e+18)) != 0 {
		goto uw
	}
	bO = base.I64_trunc_sat_f64_s(zb)
	goto G
uv:
	bO = int64(-9223372036854775807 - 1)
	goto G
uw:
	bO = 9223372036854775807
	goto G
sX:
	fC = cc | bO
	goto H
sW:
	fC = cc & bO
	goto H
sY:
	qg = -45 - qf
	goto sZ
s0:
	W3 = 64
	goto s1
s2:
	kp = W3
	goto s3
s4:
	W4 = 0
	fC = W4 - base.I64_extend_i32_u(base.B2i32(qg&255 != 105)&base.B2i32(cc < W4))
	goto H
s5:
	fC = cc << (uint(kp) % 64)
	goto H
s6:
	fC = W5
	goto H
sP:
	aYz = *(*int64)(unsafe.Add(a, uint32(cs)))
	eJ = c9
	et = aYz
	goto E
sQ:
	zc = *(*float64)(unsafe.Add(a, uint32(cs)))
	if base.F64_lt(zc, float64(-9.223372036854775e+18)) != 0 {
		goto ux
	}
	if base.F64_gt(zc, float64(9.223372036854775e+18)) != 0 {
		goto uy
	}
	eJ = c9
	et = base.I64_trunc_sat_f64_s(zc)
	goto E
ux:
	eJ = c9
	et = int64(-9223372036854775807 - 1)
	goto E
uy:
	eJ = c9
	et = 9223372036854775807
	goto E
dn:
	aex = AD&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(eK)+16)) = uint16(aex)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
sO:
	kE = *(*float64)(unsafe.Add(a, uint32(eK)))
	AB = 0
	if base.B2i32(base.F64_ge(kE, float64(-9.223372036854776e+18)) == AB)|base.B2i32(base.F64_lt(kE, float64(9.223372036854776e+18)) == AB) != 0 {
		hT = fP
		goto ba
	}
	if base.F64_lt(kE, float64(-9.223372036854775e+18)) != 0 {
		goto uz
	}
	yl = base.I64_trunc_sat_f64_s(kE)
uA:
	if base.F64_ne(kE, base.F64_convert_i64_s(yl)) != 0 {
		hT = fP
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(eK))) = yl
	AC = fP&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(eK)+16)) = uint16(AC)
	hT = AC
	goto ba
uz:
	yl = int64(-9223372036854775807 - 1)
	goto uA
sM:
	a2D = *(*float64)(unsafe.Add(a, uint32(dI)))
	kW = fQ
	pJ = a2D
	goto a9
sN:
	aYC = *(*int64)(unsafe.Add(a, uint32(dI)))
	kW = fQ
	pJ = base.F64_convert_i64_s(aYC)
	goto a9
sK:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	goto sL
sB:
	W7 = *(*int64)(unsafe.Add(a, uint32(cN)))
	W8 = *(*int64)(unsafe.Add(a, uint32(dJ)))
	if W8 < W7 {
		goto uB
	}
	if W7 < W8 {
		goto uC
	}
	aeK = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[19]))))
	if aeK != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = 0
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
uB:
	aeI = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[20]))))
	if aeI != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = 1
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
uC:
	aeJ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[21]))))
	if aeJ != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = -1
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
dm:
	hW = AO
	hX = AP
	hY = AQ
	fR = AR
	hZ = 12229719
	goto ai
sC:
	if qi&128 != 0 {
		goto uD
	}
	if qi&16 != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = 1
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
uD:
	AK = 1
	AL = 0
	if base.B2i32(AJ&AK == AL)|bI&256 == AL {
		goto uE
	}
	if bI&1 == 0 {
		AO = aT
		AP = bI
		AQ = bh
		AR = AK
		goto dm
	}
	hW = aT
	hX = bI
	hY = bh
	fR = -1
	hZ = 12229707
	goto ai
uE:
	hW = aT
	hX = bI
	hY = bh
	fR = 0
	hZ = 12229713
	goto ai
sD:
	if qj&2 == 0 {
		da = bI
		db = bh
		goto D
	}
	if bh&46 == 2 {
		goto uF
	}
	kX = bI
uG:
	if kX&46 != 2 {
		da = kX
		db = bh
		goto D
	}
	m.StepsLeft = b - 1
	Fn16389(m, cN, 0)
	a = m.M
	b = m.StepsLeft
	aeN = m.ExcPending
	if aeN != 0 {
		goto a
	}
	da = kX
	db = bh
	goto D
uF:
	m.StepsLeft = b - 1
	Fn16389(m, dJ, 0)
	a = m.M
	b = m.StepsLeft
	aeL = m.ExcPending
	if aeL != 0 {
		goto a
	}
	aeM = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+16)))
	kX = aeM
	goto uG
sE:
	aeO = bh & 65491
	*(*uint16)(unsafe.Add(a, uint32(dJ)+16)) = uint16(aeO)
	hU = bI
	kY = bI
	hV = bh
	goto dl
sF:
	hU = bI
	kY = bI
	hV = bh
	goto dl
sG:
	qk = AN | 2
	goto sH
sI:
	aeS = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+16)))
	aeT = aeS & 65491
	*(*uint16)(unsafe.Add(a, uint32(cN)+16)) = uint16(aeT)
	da = hU
	db = hV
	goto D
sJ:
	da = hU
	db = hV
	goto D
sv:
	AS = 4
	ae1 = *(*int32)(unsafe.Add(a, uint32(d-AS)))
	qm = ae1 + AS
	goto sw
sy:
	ae6 = *(*int32)(unsafe.Add(a, uint32(qp)))
	AV = ae6
	goto sz
sA:
	ae9 = *(*int32)(unsafe.Add(a, uint32(qn)+16))
	afa = int32(*(*uint8)(unsafe.Add(a, uint32(ae9+h0))))
	if afa&2 == 0 {
		k1 = k0
		goto du
	}
	afb = int32(*(*uint8)(unsafe.Add(a, uint32(AX)+16)))
	if afb&1 == 0 {
		goto uH
	}
uI:
	k1 = 0 - k0
du:
	if ae5&1 != 0 {
		goto uJ
	}
	AZ = k1
uK:
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = AZ
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
uH:
	afc = int32(*(*uint8)(unsafe.Add(a, uint32(AY)+16)))
	if afc&1 == 0 {
		k1 = k0
		goto du
	}
	goto uI
uJ:
	AZ = 0 - k1
	goto uK
st:
	afd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A2 = 20
	v = f
	w = c
	x = g + afd*A2 - A2
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
su:
	afe = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A3 = 20
	v = f
	w = c
	x = g + afe*A3 - A3
	y = e
	z = k
	A = l
	B = g
	C = n
	D = 0
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
sm:
	aYD = *(*int64)(unsafe.Add(a, uint32(k2)))
	qq = base.B2i32(aYD != 0)
	goto dh
sn:
	a2F = *(*float64)(unsafe.Add(a, uint32(k2)))
	zd = a2F
	goto di
so:
	aYE = *(*int64)(unsafe.Add(a, uint32(k4)))
	qr = base.B2i32(aYE != 0)
	goto dj
sp:
	a2H = *(*float64)(unsafe.Add(a, uint32(k4)))
	ze = a2H
	goto dk
sq:
	A5 = 12233456
	goto sr
ss:
	afm = int32(*(*uint16)(unsafe.Add(a, uint32(h1)+16)))
	afn = afm&62016 | 1
	*(*uint16)(unsafe.Add(a, uint32(h1)+16)) = uint16(afn)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
si:
	aYF = *(*int64)(unsafe.Add(a, uint32(k7)))
	qs = base.B2i32(aYF != 0)
	goto dg
sj:
	afs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qs = afs
	goto dg
sk:
	a2J = *(*float64)(unsafe.Add(a, uint32(k7)))
	zf = a2J
	goto df
sl:
	m.StepsLeft = b - 1
	Fn16298(m, k6, Xa)
	a = m.M
	b = m.StepsLeft
	afw = m.ExcPending
	if afw != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
sg:
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(h2)+16)))
	if k9&36 != 0 {
		goto uL
	}
	if k9&1 != 0 {
		goto uM
	}
	if k9&8 != 0 {
		goto uN
	}
	if k9&18 == 0 {
		zg = float64(0)
		goto dv
	}
	m.StepsLeft = b - 1
	a2M = Fn16250(m, h2)
	a = m.M
	b = m.StepsLeft
	afB = m.ExcPending
	if afB != 0 {
		goto a
	}
	zg = a2M
dv:
	A8 = base.F64_ne(zg, float64(0))
uO:
	A9 = A8
uP:
	Xb = base.I64_extend_i32_u(base.B2i32(A9 == 0))
	afC = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+17)))
	if afC&144 != 0 {
		goto uQ
	}
	afE = 4
	*(*uint16)(unsafe.Add(a, uint32(eL)+16)) = uint16(afE)
	*(*int64)(unsafe.Add(a, uint32(eL))) = Xb
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
uL:
	aYG = *(*int64)(unsafe.Add(a, uint32(h2)))
	A9 = base.B2i32(aYG != 0)
	goto uP
uM:
	A8 = 0
	goto uO
uN:
	a2L = *(*float64)(unsafe.Add(a, uint32(h2)))
	zg = a2L
	goto dv
uQ:
	m.StepsLeft = b - 1
	Fn16298(m, eL, Xb)
	a = m.M
	b = m.StepsLeft
	afD = m.ExcPending
	if afD != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
sh:
	m.StepsLeft = b - 1
	Fn16300(m, eL)
	a = m.M
	b = m.StepsLeft
	afG = m.ExcPending
	if afG != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
sc:
	m.StepsLeft = b - 1
	Fn16300(m, h3)
	a = m.M
	b = m.StepsLeft
	afL = m.ExcPending
	if afL != 0 {
		goto a
	}
	goto sd
se:
	aYH = *(*int64)(unsafe.Add(a, uint32(fS)))
	kq = aYH
	goto ah
sf:
	zh = *(*float64)(unsafe.Add(a, uint32(fS)))
	if base.F64_lt(zh, float64(-9.223372036854775e+18)) != 0 {
		goto uR
	}
	if base.F64_gt(zh, float64(9.223372036854775e+18)) != 0 {
		goto uS
	}
	kq = base.I64_trunc_sat_f64_s(zh)
	goto ah
uR:
	kq = int64(-9223372036854775807 - 1)
	goto ah
uS:
	kq = 9223372036854775807
	goto ah
sb:
	Bd = base.I32_div_s(d-Bb, int32(20))
	Be = int32(1) << (uint(Bd&7) % 32)
	afQ = *(*int32)(unsafe.Add(a, uint32(Bc)+20))
	Bf = afQ + int32(uint32(Bd)>>3)
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(Bf))))
	if Be&Bg != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	afR = int32(int64(Bg) | int64(Be))
	*(*uint8)(unsafe.Add(a, uint32(Bf))) = uint8(afR)
	afS = *(*int32)(unsafe.Add(a, uint32(f)+104))
	afT = *(*int32)(unsafe.Add(a, uint32(afS)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = afT
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
r8:
	aYJ = *(*int64)(unsafe.Add(a, uint32(la)))
	if aYJ != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
r9:
	afW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if afW != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
sa:
	a2N = *(*float64)(unsafe.Add(a, uint32(la)))
	zi = a2N
	goto dd
r6:
	aYK = *(*int64)(unsafe.Add(a, uint32(lc)))
	if aYK == 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
r7:
	if ld&8 != 0 {
		goto uT
	}
	if ld&18 == 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	m.StepsLeft = b - 1
	a2Q = Fn16250(m, lc)
	a = m.M
	b = m.StepsLeft
	afZ = m.ExcPending
	if afZ != 0 {
		goto a
	}
	aai = a2Q
uU:
	if base.F64_eq(aai, float64(0)) != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
uT:
	a2P = *(*float64)(unsafe.Add(a, uint32(lc)))
	aai = a2P
	goto uU
r5:
	Bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af3 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	Bk = *(*int32)(unsafe.Add(a, uint32(af3+Bi<<2)))
	af4 = int32(*(*uint16)(unsafe.Add(a, uint32(Bk)+54)))
	if !(Bj < af4) {
		Bm = 1
		af6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		le = Bm << (uint(af6-Bm) % 32)
		goto a8
	}
	qu = *(*int32)(unsafe.Add(a, uint32(Bk+Bj<<2+84)))
	if !(12 <= uint32(qu)) {
		af5 = int32(*(*uint8)(unsafe.Add(a, uint32(qu)+uint32(_consts[22]))))
		le = af5
		goto a8
	}
	if qu&1 != 0 {
		goto uV
	}
	Bl = 8
uW:
	le = Bl
	goto a8
uV:
	Bl = 4
	goto uW
uX:
	agj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lf = k + agj*40
	agk = int32(*(*uint8)(unsafe.Add(a, uint32(lf)+17)))
	if agk&144 != 0 {
		goto uY
	}
	agm = 4
	*(*uint16)(unsafe.Add(a, uint32(lf)+16)) = uint16(agm)
	*(*int64)(unsafe.Add(a, uint32(lf))) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
r2:
	agd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	age = int32(*(*uint8)(unsafe.Add(a, uint32(k+agd*40)+16)))
	if age&1 == 0 {
		goto uX
	}
	goto r3
r4:
	m.StepsLeft = b - 1
	Fn16300(m, qv)
	a = m.M
	b = m.StepsLeft
	agh = m.ExcPending
	if agh != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
uY:
	m.StepsLeft = b - 1
	Fn16298(m, lf, 0)
	a = m.M
	b = m.StepsLeft
	agl = m.ExcPending
	if agl != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
r1:
	m.StepsLeft = b - 1
	Fn16300(m, qw)
	a = m.M
	b = m.StepsLeft
	agt = m.ExcPending
	if agt != 0 {
		goto a
	}
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
uZ:
	agO = 1
	*(*uint16)(unsafe.Add(a, uint32(qx)+16)) = uint16(agO)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
rZ:
	agA = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	if agA != 0 {
		goto u0
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	agG = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	if agG != 0 {
		goto u1
	}
	agI = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if agI == 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	Bx = Fn16570(m, ap)
	a = m.M
	b = m.StepsLeft
	agJ = m.ExcPending
	if agJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Bx
	if Bx == 0 {
		goto dc
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
u0:
	agB = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if agB != 3 {
		goto u2
	}
	Br = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	if !(Br <= 0) {
		Bs = k + Br*40
		Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+12))
		*(*int32)(unsafe.Add(a, uint32(ap)+72)) = Bt
		*(*int32)(unsafe.Add(a, uint32(ap)+76)) = Bt
		agC = *(*int32)(unsafe.Add(a, uint32(Bs)+8))
		aP = agC
		goto b7
	}
u2:
	agD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qx = k + agD*40
	agE = int32(*(*uint8)(unsafe.Add(a, uint32(qx)+17)))
	if agE&144 == 0 {
		goto uZ
	}
	m.StepsLeft = b - 1
	Fn16300(m, qx)
	a = m.M
	b = m.StepsLeft
	agF = m.ExcPending
	if agF != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
u1:
	Bu = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if Bu != 0 {
		goto u3
	}
u4:
	m.StepsLeft = b - 1
	Bw = Fn16569(m, ap)
	a = m.M
	b = m.StepsLeft
	agH = m.ExcPending
	if agH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Bw
	if Bw != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	goto b8
u5:
	Bq = ap + 32
	dc = Bv - 1
	goto rY
u3:
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu+dc<<2+4)))
	if Bv != 0 {
		goto u5
	}
	goto u4
r0:
	m.StepsLeft = b - 1
	By = Fn16570(m, ap)
	a = m.M
	b = m.StepsLeft
	agM = m.ExcPending
	if agM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = By
	if By == 0 {
		goto dc
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
rT:
	BB = h4 - 2
	BC = h4 - 1
	goto rU
rV:
	BE = BD
	goto rW
a7:
	agS = int32(*(*int8)(unsafe.Add(a, uint32(fU+5))))
	m.StepsLeft = b - 1
	Fn16566(m, dd, agS, l)
	a = m.M
	b = m.StepsLeft
	agT = m.ExcPending
	if agT != 0 {
		goto a
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dd)+16)))
	if dK&1 != 0 {
		goto I
	}
	BI = 4
	agU = int32(*(*uint8)(unsafe.Add(a, uint32(fU+BI))))
	BJ = int32(uint32(agU) >> (uint(BI) % 32))
	switch BJ - 2 {
	case 0:
		goto u6
	case 1, 2:
		goto u7
	case 3:
		goto u8
	case 4:
		goto u9
	default:
	}
I:
	qz = dd + 40
	goto db
aj:
	BM = 2
	agX = *(*int32)(unsafe.Add(a, uint32(BJ<<(uint(BM)%32))+uint32(_consts[23])))
	agY = *(*int32)(unsafe.Add(a, uint32(qy)))
	agZ = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = agZ
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = agY
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = agX
	ag0 = int32(*(*uint8)(unsafe.Add(a, uint32(dK&63)+uint32(_consts[17]))))
	ag1 = *(*int32)(unsafe.Add(a, uint32(ag0<<(uint(BM)%32))+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ag1
	m.StepsLeft = b - 1
	Fn16297(m, f, 8506240, c+128)
	a = m.M
	b = m.StepsLeft
	ag2 = m.ExcPending
	if ag2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 3091
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
u6:
	if dK&16 != 0 {
		goto I
	}
	goto aj
u8:
	if dK&4 != 0 {
		goto va
	}
	if dK&40 != 0 {
		goto I
	}
	goto aj
u9:
	if dK&2 != 0 {
		goto I
	}
	goto aj
u7:
	if dK&4 != 0 {
		goto I
	}
	goto aj
dw:
	agW = BL | dK&BK
	*(*uint16)(unsafe.Add(a, uint32(dd)+16)) = uint16(agW)
	goto I
dx:
	*(*float64)(unsafe.Add(a, uint32(dd))) = base.F64_convert_i64_s(Xd)
	BK = 65521
	BL = 8
	goto dw
va:
	Xd = *(*int64)(unsafe.Add(a, uint32(dd)))
	if 281474976710655 < uint64(Xd+140737488355328) {
		goto dx
	}
	agV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 2 <= agV {
		goto dx
	}
	BK = 65497
	BL = 32
	goto dw
rN:
	BQ = *(*int32)(unsafe.Add(a, uint32(f)+200))
	if BQ == 0 {
		goto ag
	}
	qA = BQ
	goto rO
rP:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = qA
	m.StepsLeft = b - 1
	BR = Fn16394(m, e, 8514977, c+96)
	a = m.M
	b = m.StepsLeft
	ahd = m.ExcPending
	if ahd != 0 {
		goto a
	}
	ahe = *(*int32)(unsafe.Add(a, uint32(e)+240))
	ahf = *(*int32)(unsafe.Add(a, uint32(e)+236))
	m.StepsLeft = b - 1
	ahg = m.T0[ahf].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, ahe, f, BR)
	a = m.M
	b = m.StepsLeft
	ahh = m.ExcPending
	if ahh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16260(m, e, BR)
	a = m.M
	b = m.StepsLeft
	ahi = m.ExcPending
	if ahi != 0 {
		goto a
	}
	goto ag
rQ:
	aho = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aho == 188 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	qB = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if qB < 2 {
		goto dy
	}
	BT = qB - 1
	BU = 3
	BV = BT & BU
	BW = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if uint32(BU) <= uint32(qB-2) {
		goto vb
	}
	BZ = 1
vc:
	lh = BW + BZ*20
	B0 = BV
vd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aht = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	if aht == 15 {
		goto ve
	}
vf:
	B1 = B0 - 1
	if B1 != 0 {
		lh = lh + 20
		B0 = B1
		goto vd
	}
dy:
	B2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B2
	B3 = B2
	goto rR
vb:
	de = BW
	qC = 0
vg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahp = int32(*(*uint8)(unsafe.Add(a, uint32(de+20))))
	if ahp == 15 {
		goto vh
	}
vi:
	ahq = int32(*(*uint8)(unsafe.Add(a, uint32(de+40))))
	if ahq == 15 {
		goto vj
	}
vk:
	ahr = int32(*(*uint8)(unsafe.Add(a, uint32(de+60))))
	if ahr == 15 {
		goto vl
	}
vm:
	BX = de + 80
	ahs = int32(*(*uint8)(unsafe.Add(a, uint32(BX))))
	if ahs == 15 {
		goto vn
	}
vo:
	BY = qC + 4
	if BT&-4 != BY {
		de = BX
		qC = BY
		goto vg
	}
	if BV == 0 {
		goto dy
	}
	BZ = qC + 5
	goto vc
vh:
	*(*int32)(unsafe.Add(a, uint32(de+24))) = 0
	goto vi
vj:
	*(*int32)(unsafe.Add(a, uint32(de+44))) = 0
	goto vk
vl:
	*(*int32)(unsafe.Add(a, uint32(de - -64))) = 0
	goto vm
vn:
	*(*int32)(unsafe.Add(a, uint32(de+84))) = 0
	goto vo
ve:
	*(*int32)(unsafe.Add(a, uint32(lh+4))) = 0
	goto vf
rE:
	Xh = 0
	goto rL
rG:
	aYL = *(*int64)(unsafe.Add(a, uint32(cu)))
	c5 = aYL + dy
	goto s
rH:
	zj = *(*float64)(unsafe.Add(a, uint32(cu)))
	if base.F64_lt(zj, float64(-9.223372036854775e+18)) != 0 {
		goto vp
	}
	if base.F64_gt(zj, float64(9.223372036854775e+18)) != 0 {
		goto vq
	}
	c5 = base.I64_trunc_sat_f64_s(zj) + dy
	goto s
vp:
	c5 = dy - int64(-9223372036854775807-1)
	goto s
vq:
	c5 = dy + 9223372036854775807
	goto s
rI:
	h6 = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	Xe = dy + base.I64_extend_i32_s(h6)
	if 8 <= h6 {
		goto vr
	}
	*(*int64)(unsafe.Add(a, uint32(fV)+8)) = 0
	if h6 != 0 {
		goto vs
	}
vt:
	aYO = *(*int64)(unsafe.Add(a, uint32(fV)+8))
	c5 = aYO + Xe
	goto s
vr:
	B7 = 8
	B8 = *(*int32)(unsafe.Add(a, uint32(cu+B7)))
	aYM = *(*int64)(unsafe.Add(a, uint32(B8)))
	aYN = *(*int64)(unsafe.Add(a, uint32(h6+B8-B7)))
	c5 = aYM + Xe + aYN
	goto s
vs:
	B9 = 8
	ahx = *(*int32)(unsafe.Add(a, uint32(cu+B9)))
	base.MemoryCopy(m, fV+B9, ahx, h6)
	goto vt
rJ:
	Ca = 8
	if Ca <= li {
		goto vu
	}
	qE = li
vv:
	if qE != 0 {
		goto vw
	}
vx:
	aYP = *(*int64)(unsafe.Add(a, uint32(fV)+8))
	Xf = aYP + dy
	goto rK
vu:
	qE = Ca
	goto vv
vw:
	Cb = 8
	ahy = *(*int32)(unsafe.Add(a, uint32(cu+Cb)))
	base.MemoryCopy(m, fV+Cb, ahy, qE)
	goto vx
rM:
	ahB = *(*int32)(unsafe.Add(a, uint32(f)+196))
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ahB + 1
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
rw:
	Xn = 0
	goto rD
ry:
	aYS = *(*int64)(unsafe.Add(a, uint32(cv)))
	c6 = aYS + dz
	goto r
rz:
	zk = *(*float64)(unsafe.Add(a, uint32(cv)))
	if base.F64_lt(zk, float64(-9.223372036854775e+18)) != 0 {
		goto vy
	}
	if base.F64_gt(zk, float64(9.223372036854775e+18)) != 0 {
		goto vz
	}
	c6 = base.I64_trunc_sat_f64_s(zk) + dz
	goto r
vy:
	c6 = dz - int64(-9223372036854775807-1)
	goto r
vz:
	c6 = dz + 9223372036854775807
	goto r
rA:
	h8 = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	Xk = dz + base.I64_extend_i32_s(h8)
	if 8 <= h8 {
		goto vA
	}
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = 0
	if h8 != 0 {
		goto vB
	}
vC:
	aYV = *(*int64)(unsafe.Add(a, uint32(fW)+8))
	c6 = aYV + Xk
	goto r
vA:
	Cg = 8
	Ch = *(*int32)(unsafe.Add(a, uint32(cv+Cg)))
	aYT = *(*int64)(unsafe.Add(a, uint32(Ch)))
	aYU = *(*int64)(unsafe.Add(a, uint32(h8+Ch-Cg)))
	c6 = aYT + Xk + aYU
	goto r
vB:
	Ci = 8
	ahF = *(*int32)(unsafe.Add(a, uint32(cv+Ci)))
	base.MemoryCopy(m, fW+Ci, ahF, h8)
	goto vC
rB:
	Cj = 8
	if Cj <= lj {
		goto vD
	}
	qG = lj
vE:
	if qG != 0 {
		goto vF
	}
vG:
	aYW = *(*int64)(unsafe.Add(a, uint32(fW)+8))
	Xl = aYW + dz
	goto rC
vD:
	qG = Cj
	goto vE
vF:
	Ck = 8
	ahG = *(*int32)(unsafe.Add(a, uint32(cv+Ck)))
	base.MemoryCopy(m, fW+Ck, ahG, qG)
	goto vG
rv:
	ahN = Cp & 63487
	*(*uint16)(unsafe.Add(a, uint32(lk)+16)) = uint16(ahN)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
rt:
	Xq = int64(*(*uint8)(unsafe.Add(a, uint32(Cs)+19)))
	ahS = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+17)))
	if ahS&144 == 0 {
		ahU = 4
		*(*uint16)(unsafe.Add(a, uint32(eM)+16)) = uint16(ahU)
		*(*int64)(unsafe.Add(a, uint32(eM))) = Xq
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn16298(m, eM, Xq)
	a = m.M
	b = m.StepsLeft
	ahT = m.ExcPending
	if ahT != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ru:
	m.StepsLeft = b - 1
	Fn16300(m, eM)
	a = m.M
	b = m.StepsLeft
	ahW = m.ExcPending
	if ahW != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
rn:
	ll = eN
	goto rp
rr:
	CD = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+16)))
	CE = 514
	if CD&CE != CE {
		goto dz
	}
	ah9 = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+18)))
	if ah9 != 1 {
		goto dz
	}
	aia = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	qL = aia
dA:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = qL
	m.StepsLeft = b - 1
	Fn16297(m, f, 8515931, c+496)
	a = m.M
	b = m.StepsLeft
	aid = m.ExcPending
	if aid != 0 {
		goto a
	}
	aie = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aie
	goto rs
dz:
	if CD&1 != 0 {
		qL = 0
		goto dA
	}
	m.StepsLeft = b - 1
	aib = Fn16251(m, dL, 1)
	a = m.M
	b = m.StepsLeft
	aic = m.ExcPending
	if aic != 0 {
		goto a
	}
	qL = aib
	goto dA
rj:
	m.StepsLeft = b - 1
	Fn16563(m, lm)
	a = m.M
	b = m.StepsLeft
	aim = m.ExcPending
	if aim != 0 {
		goto a
	}
	goto rk
rl:
	qN = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	aiq = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(qN)+4)) = aiq
	air = *(*int32)(unsafe.Add(a, uint32(qN)))
	CG = *(*int32)(unsafe.Add(a, uint32(qN)+48))
	if uint32(qM) < uint32(CG) {
		goto vH
	}
	qO = qM
vI:
	*(*int32)(unsafe.Add(a, uint32(air)+160)) = qO
	CI = qO
	goto rm
vH:
	qO = CG
	goto vI
rh:
	m.StepsLeft = b - 1
	Fn16563(m, lo)
	a = m.M
	b = m.StepsLeft
	aiy = m.ExcPending
	if aiy != 0 {
		goto a
	}
	goto ri
vJ:
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)+52))
	if CK == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	qP = *(*int32)(unsafe.Add(a, uint32(f)+92))
	aiG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+88)))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h9 <= 0 {
		goto dB
	}
	CL = h9 & 7
	aiH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	CM = k + aiH*40
	CN = 0
	if 8 <= uint32(h9) {
		goto vK
	}
	CR = CM
	CS = CN
vL:
	qR = CR
	qS = qP + CS<<2
	CT = CL
vM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(qS))) = qR
	CU = CT - 1
	if CU != 0 {
		qR = qR + 40
		qS = qS + 4
		CT = CU
		goto vM
	}
dB:
	aiI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e)+88)) = uint8(aiI)
	m.StepsLeft = b - 1
	aiJ = m.T0[CK].(func(*base.Module, int32, int32, int32, int32) int32)(m, lp, h9, qP, c+528)
	a = m.M
	b = m.StepsLeft
	aiK = m.ExcPending
	if aiK != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+88)) = uint8(aiG)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aiJ
	m.StepsLeft = b - 1
	Fn16550(m, f, lp)
	a = m.M
	b = m.StepsLeft
	aiL = m.ExcPending
	if aiL != 0 {
		goto a
	}
	CV = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if CV == 0 {
		goto vN
	}
	if CV&255 != 19 {
		goto dC
	}
	aiN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aiO = int32(*(*uint8)(unsafe.Add(a, uint32(aiN)+16)))
	if aiO == 0 {
		goto dC
	}
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if qT == 4 {
		goto vO
	}
	if qT != 5 {
		goto vP
	}
	aiP = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(aiP)
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
rf:
	CJ = *(*int32)(unsafe.Add(a, uint32(lp)))
	if CJ != 0 {
		goto vJ
	}
	goto rg
vK:
	cO = CM
	cP = qP
	CO = CN
vQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO
	*(*int32)(unsafe.Add(a, uint32(cP+28))) = cO + 280
	*(*int32)(unsafe.Add(a, uint32(cP+24))) = cO + 240
	*(*int32)(unsafe.Add(a, uint32(cP+20))) = cO + 200
	*(*int32)(unsafe.Add(a, uint32(cP+16))) = cO + 160
	*(*int32)(unsafe.Add(a, uint32(cP+12))) = cO + 120
	CP = 8
	*(*int32)(unsafe.Add(a, uint32(cP+CP))) = cO + 80
	*(*int32)(unsafe.Add(a, uint32(cP+4))) = cO + 40
	CQ = cO + 320
	qQ = CO + CP
	if h9&2147483640 != qQ {
		cO = CQ
		cP = cP + 32
		CO = qQ
		goto vQ
	}
	if CL == 0 {
		goto dB
	}
	CR = CQ
	CS = qQ
	goto vL
vN:
	aiM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aiM != 0 {
		goto vR
	}
vS:
	aY2 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aY2 + 1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
vR:
	aY1 = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aY1
	goto vS
vO:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
dC:
	aY3 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aY3 + 1
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
vP:
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(qT)
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
ra:
	m.StepsLeft = b - 1
	CW = Fn16365(m, ia, 1)
	a = m.M
	b = m.StepsLeft
	aiV = m.ExcPending
	if aiV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = CW
	if CW != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	goto rc
q9:
	aiT = 1
	*(*uint8)(unsafe.Add(a, uint32(ia)+18)) = uint8(aiT)
	goto rb
rd:
	aY4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aY4 & -67108865
	goto re
q3:
	ajj = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+17)))
	if ajj&144 == 0 {
		ajl = 1
		*(*uint16)(unsafe.Add(a, uint32(bK)+16)) = uint16(ajl)
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn16300(m, bK)
	a = m.M
	b = m.StepsLeft
	ajk = m.ExcPending
	if ajk != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
q4:
	if C2&36864 != 0 {
		goto vT
	}
	ajq = 1
	*(*uint16)(unsafe.Add(a, uint32(bK)+16)) = uint16(ajq)
vU:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	ajr = 1025
	*(*uint16)(unsafe.Add(a, uint32(bK)+16)) = uint16(ajr)
	goto q5
vT:
	m.StepsLeft = b - 1
	Fn16300(m, bK)
	a = m.M
	b = m.StepsLeft
	ajp = m.ExcPending
	if ajp != 0 {
		goto a
	}
	goto vU
q6:
	m.StepsLeft = b - 1
	ajA = Fn16356(m, bK)
	a = m.M
	b = m.StepsLeft
	ajB = m.ExcPending
	if ajB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = ajA
	m.StepsLeft = b - 1
	Fn16297(m, f, 8515931, c+480)
	a = m.M
	b = m.StepsLeft
	ajC = m.ExcPending
	if ajC != 0 {
		goto a
	}
	ajD = *(*int32)(unsafe.Add(a, uint32(c)+660))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ajD
	goto q7
q8:
	*(*uint8)(unsafe.Add(a, uint32(bK)+18)) = uint8(l)
	goto da
q0:
	fZ = k + qX*40 + 120
	f0 = qZ
	C9 = C8
vV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f0+12))) = fZ + 80
	Da = 40
	*(*int32)(unsafe.Add(a, uint32(f0+8))) = fZ + Da
	Db = 4
	*(*int32)(unsafe.Add(a, uint32(f0+Db))) = fZ
	*(*int32)(unsafe.Add(a, uint32(f0))) = fZ - Da
	q0 = C9 + Db
	if ib&2147483644 != q0 {
		fZ = fZ + 160
		f0 = f0 + 16
		C9 = q0
		goto vV
	}
	if C7 == 0 {
		goto c9
	}
	q1 = q0
	goto q1
qV:
	m.StepsLeft = b - 1
	aj0 = Fn16243(m)
	a = m.M
	b = m.StepsLeft
	aj1 = m.ExcPending
	if aj1 != 0 {
		goto a
	}
	if aj0 != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	goto qW
qX:
	aj3 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Df = m.T0[aj3].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	aj4 = m.ExcPending
	if aj4 != 0 {
		goto a
	}
	aj5 = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(aj5) <= 7 {
		goto vW
	}
vX:
	Xt = *(*int64)(unsafe.Add(a, _consts[27]))
	if Xt <= 0 {
		goto dD
	}
	Xu = int64(*(*uint32)(unsafe.Add(a, _consts[28])))
	Xv = base.I64_extend_i32_s(Df)
	if Xt-Xv <= Xu {
		goto vY
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
dD:
	aj6 = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	lq = m.T0[aj6].(func(*base.Module, int32) int32)(m, Df)
	a = m.M
	b = m.StepsLeft
	aj7 = m.ExcPending
	if aj7 != 0 {
		goto a
	}
	if lq == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	aj8 = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aj9 = m.T0[aj8].(func(*base.Module, int32) int32)(m, lq)
	a = m.M
	b = m.StepsLeft
	aka = m.ExcPending
	if aka != 0 {
		goto a
	}
	akb = *(*int32)(unsafe.Add(a, _consts[28]))
	q4 = aj9 + akb
	*(*int32)(unsafe.Add(a, _consts[28])) = q4
	akc = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(akc) < uint32(q4) {
		goto vZ
	}
v0:
	akd = 13710288
	ake = *(*int32)(unsafe.Add(a, _consts[31]))
	q5 = ake + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = q5
	akf = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(q5) <= uint32(akf) {
		ic = lq
		goto c8
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = q5
	ic = lq
	goto c8
vW:
	*(*int32)(unsafe.Add(a, _consts[26])) = 8
	goto vX
vY:
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	Xw = *(*int64)(unsafe.Add(a, _consts[33]))
	if base.B2i32(Xw == 0)|base.B2i32(Xu < Xw-Xv) != 0 {
		goto dD
	}
	at = f
	au = c
	av = d
	ar = e
	aw = g
	ax = i
	ay = j
	az = h
	goto e
vZ:
	*(*int32)(unsafe.Add(a, _consts[30])) = q4
	goto v0
qY:
	m.StepsLeft = b - 1
	Fn16563(m, cQ)
	a = m.M
	b = m.StepsLeft
	akn = m.ExcPending
	if akn != 0 {
		goto a
	}
	goto qZ
qS:
	m.StepsLeft = b - 1
	Fn16300(m, lr)
	a = m.M
	b = m.StepsLeft
	akv = m.ExcPending
	if akv != 0 {
		goto a
	}
	goto qT
qU:
	if q7 == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	m.StepsLeft = b - 1
	akK = Fn16299(m, lr, q7, -1, 1, 10715)
	a = m.M
	b = m.StepsLeft
	akL = m.ExcPending
	if akL != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
v1:
	akV = *(*int32)(unsafe.Add(a, uint32(q9)+24))
	m.StepsLeft = b - 1
	akW = m.T0[akV].(func(*base.Module, int32, int32) int32)(m, eO, c+528)
	a = m.M
	b = m.StepsLeft
	akX = m.ExcPending
	if akX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = akW
	m.StepsLeft = b - 1
	Fn16550(m, f, eO)
	a = m.M
	b = m.StepsLeft
	akY = m.ExcPending
	if akY != 0 {
		goto a
	}
	akZ = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if akZ != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	ak0 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	*(*int32)(unsafe.Add(a, uint32(ak0))) = eO
	ak1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Dj = Fn16572(m, f, ak1, 0, 2)
	a = m.M
	b = m.StepsLeft
	ak2 = m.ExcPending
	if ak2 != 0 {
		goto a
	}
	if Dj != 0 {
		goto v2
	}
	ak5 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	ak6 = *(*int32)(unsafe.Add(a, uint32(q9)+28))
	m.StepsLeft = b - 1
	ak7 = m.T0[ak6].(func(*base.Module, int32) int32)(m, ak5)
	a = m.M
	b = m.StepsLeft
	ak8 = m.ExcPending
	if ak8 != 0 {
		goto a
	}
	at = f
	au = c
	av = d
	ar = e
	aw = g
	ax = i
	ay = j
	az = h
	goto e
qQ:
	q9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if q9 != 0 {
		goto v1
	}
	goto qR
v2:
	ak3 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	*(*int32)(unsafe.Add(a, uint32(Dj)+36)) = ak3
	ak4 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = ak4 + 1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = ra
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
qF:
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = ra
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 6
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
qH:
	*(*int32)(unsafe.Add(a, uint32(cw)+52)) = eP
	Do = 0
	f1 = eP
	goto qI
qJ:
	alj = *(*int32)(unsafe.Add(a, uint32(Dp)+16))
	Dr = alj
	goto qK
qL:
	Ds = 0
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = Ds
	*(*int32)(unsafe.Add(a, uint32(cw)+52)) = Ds
	m.StepsLeft = b - 1
	Fn16329(m, f1)
	a = m.M
	b = m.StepsLeft
	aln = m.ExcPending
	if aln != 0 {
		goto a
	}
	goto qM
qN:
	alp = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	Dt = alp - 1
	*(*int32)(unsafe.Add(a, uint32(cw)+24)) = Dt
	if Dt != 0 {
		goto qP
	}
	goto qO
a3:
	amc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+545)))
	if amc&144 == 0 {
		goto v3
	}
v4:
	m.StepsLeft = b - 1
	Fn16353(m, c+528)
	a = m.M
	b = m.StepsLeft
	ame = m.ExcPending
	if ame != 0 {
		goto a
	}
v5:
	amf = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if amf == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
c5:
	if lv&1 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	alA = Fn16251(m, c+528, 1)
	a = m.M
	b = m.StepsLeft
	alB = m.ExcPending
	if alB != 0 {
		goto a
	}
	ri = alA
	goto qv
qw:
	rj = ly + 1
	Dx = Dw
	Dy = Dv
v6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dz = (Dy + Dx&223) * -1640531535
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(rj))))
	if DA != 0 {
		rj = rj + 1
		Dx = DA
		Dy = Dz
		goto v6
	}
	rk = Dz
	goto qx
qy:
	alH = *(*int32)(unsafe.Add(a, uint32(e)+396))
	alI = base.I32_rem_u_s(rk, alH)
	DC = DB + alI<<3
	DD = DC
	DE = DC + 4
	goto qz
a4:
	lA = *(*int32)(unsafe.Add(a, uint32(ro)+8))
	if lA == 0 {
		goto dE
	}
	DM = *(*int32)(unsafe.Add(a, uint32(lA)))
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+4))
	if DN == 0 {
		goto dE
	}
	alN = *(*int32)(unsafe.Add(a, uint32(DM)+20))
	if alN != 0 {
		goto v7
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly
	m.StepsLeft = b - 1
	alO = Fn16394(m, e, 8512828, lw)
	a = m.M
	b = m.StepsLeft
	alP = m.ExcPending
	if alP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = alO
	df = 1
t:
	m.G0 = lw + 16
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = df
	goto a3
v8:
	ro = DF
	goto a4
c6:
	DL = DI - 1
	if DL != 0 {
		DH = lz
		DI = DL
		goto qA
	}
	goto v8
qC:
	if rn != 0 {
		goto qD
	}
	ro = lz
	goto a4
v7:
	alQ = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = alQ + 1
	m.StepsLeft = b - 1
	DO = Fn16406(m, e, lx, lA, DN, n)
	a = m.M
	b = m.StepsLeft
	alR = m.ExcPending
	if alR != 0 {
		goto a
	}
	alS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = alS - 1
	if DO != 0 {
		df = DO
		goto t
	}
	f2 = 0
	DP = *(*int32)(unsafe.Add(a, uint32(lx)+52))
	if DP == f2 {
		df = f2
		goto t
	}
	rp = DP
v9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alT = *(*int32)(unsafe.Add(a, uint32(rp)))
	if e != alT {
		goto wa
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e)+392))
	alU = base.I32_rem_s(lB, int32(5))
	if alU == 0 {
		goto wb
	}
wc:
	DR = lx + 52
wd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(DR)))
	al3 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if al3 != e {
		DR = eR + 24
		goto wd
	}
	DS = *(*int32)(unsafe.Add(a, uint32(e)+392))
	DT = 1
	*(*int32)(unsafe.Add(a, uint32(e)+392)) = DS + DT
	al4 = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = al4 + DT
	al5 = *(*int32)(unsafe.Add(a, uint32(e)+416))
	*(*int32)(unsafe.Add(a, uint32(al5+DS<<2))) = eR
	al6 = *(*int32)(unsafe.Add(a, uint32(e)+512))
	al7 = *(*int32)(unsafe.Add(a, uint32(e)+516))
	rt = al6 + al7
	if rt == 0 {
		df = f2
		goto t
	}
	DU = *(*int32)(unsafe.Add(a, uint32(lA)))
	al8 = *(*int32)(unsafe.Add(a, uint32(DU)))
	if al8 < 2 {
		df = f2
		goto t
	}
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+80))
	if DV == 0 {
		df = f2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(eR)+20)) = rt
	al9 = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	m.StepsLeft = b - 1
	ama = m.T0[DV].(func(*base.Module, int32, int32) int32)(m, al9, rt-1)
	a = m.M
	b = m.StepsLeft
	amb = m.ExcPending
	if amb != 0 {
		goto a
	}
	df = ama
	goto t
wa:
	DQ = *(*int32)(unsafe.Add(a, uint32(rp)+24))
	if DQ != 0 {
		rp = DQ
		goto v9
	}
	df = f2
	goto t
wb:
	pr = base.I64_extend_i32_s(lB)<<2 + 20
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+416))
	if eQ == 0 {
		goto we
	}
	alX = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(alX) <= uint32(eQ) {
		goto bd
	}
	alY = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(alY) <= uint32(eQ) {
		goto wf
	}
	alZ = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(eQ) < uint32(alZ) {
		goto bd
	}
	aY7 = int64(*(*uint16)(unsafe.Add(a, uint32(e)+318)))
	if uint64(pr) <= uint64(aY7) {
		lC = eQ
		rr = lB
		goto dF
	}
bd:
	m.StepsLeft = b - 1
	al0 = Fn16259(m, e, eQ, pr)
	a = m.M
	b = m.StepsLeft
	al1 = m.ExcPending
	if al1 != 0 {
		goto a
	}
	rq = al0
wg:
	if rq == 0 {
		goto wh
	}
	al2 = *(*int32)(unsafe.Add(a, uint32(e)+392))
	lC = rq
	rr = al2
dF:
	rs = lC + rr<<2
	*(*int32)(unsafe.Add(a, uint32(rs)+16)) = 0
	Xx = 0
	*(*int64)(unsafe.Add(a, uint32(rs)+8)) = Xx
	*(*int64)(unsafe.Add(a, uint32(rs))) = Xx
	*(*int32)(unsafe.Add(a, uint32(e)+416)) = lC
	goto wc
we:
	m.StepsLeft = b - 1
	alV = Fn16258(m, e, pr)
	a = m.M
	b = m.StepsLeft
	alW = m.ExcPending
	if alW != 0 {
		goto a
	}
	rq = alV
	goto wg
wf:
	if 129 <= uint64(pr) {
		goto bd
	}
	lC = eQ
	rr = lB
	goto dF
wh:
	df = 7
	goto t
v3:
	amd = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if amd == 0 {
		goto v5
	}
	goto v4
c3:
	if cx == 0 {
		goto wi
	}
	lD = 0
	DW = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	ru = *(*int32)(unsafe.Add(a, uint32(DW)))
	DX = *(*int32)(unsafe.Add(a, uint32(ru)+56))
	if DX == lD {
		lF = lD
		goto ak
	}
	if eS <= 0 {
		goto dG
	}
	amh = *(*int32)(unsafe.Add(a, uint32(e)+416))
	rv = amh
	DY = eS
wj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ami = *(*int32)(unsafe.Add(a, uint32(rv)))
	if cx != ami {
		goto wk
	}
	id = 0
	goto a2
wi:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = lF
	goto qu
dG:
	amj = base.I32_rem_s(eS, int32(5))
	if amj == 0 {
		goto wl
	}
	D0 = DX
	D1 = DW
wm:
	m.StepsLeft = b - 1
	D2 = m.T0[D0].(func(*base.Module, int32) int32)(m, D1)
	a = m.M
	b = m.StepsLeft
	amu = m.ExcPending
	if amu != 0 {
		goto a
	}
	if D2 != 0 {
		id = D2
		goto a2
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(e)+392))
	D4 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+392)) = D3 + D4
	amv = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = amv + D4
	amw = *(*int32)(unsafe.Add(a, uint32(e)+416))
	*(*int32)(unsafe.Add(a, uint32(amw+D3<<2))) = cx
	amx = *(*int32)(unsafe.Add(a, uint32(e)+512))
	amy = *(*int32)(unsafe.Add(a, uint32(e)+516))
	rz = amx + amy
	if rz == 0 {
		lF = lD
		goto ak
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(ru)+80))
	if D5 == 0 {
		lF = lD
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+20)) = rz
	amz = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	m.StepsLeft = b - 1
	amA = m.T0[D5].(func(*base.Module, int32, int32) int32)(m, amz, rz-1)
	a = m.M
	b = m.StepsLeft
	amB = m.ExcPending
	if amB != 0 {
		goto a
	}
	lF = amA
	goto ak
wk:
	DZ = DY - 1
	if DZ != 0 {
		rv = rv + 4
		DY = DZ
		goto wj
	}
	goto dG
wl:
	ps = base.I64_extend_i32_s(eS)<<2 + 20
	eT = *(*int32)(unsafe.Add(a, uint32(e)+416))
	if eT == 0 {
		goto wn
	}
	amm = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(amm) <= uint32(eT) {
		goto be
	}
	amn = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(amn) <= uint32(eT) {
		goto wo
	}
	amo = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(eT) < uint32(amo) {
		goto be
	}
	aY8 = int64(*(*uint16)(unsafe.Add(a, uint32(e)+318)))
	if uint64(ps) <= uint64(aY8) {
		lE = eT
		rx = eS
		goto dH
	}
be:
	m.StepsLeft = b - 1
	amp = Fn16259(m, e, eT, ps)
	a = m.M
	b = m.StepsLeft
	amq = m.ExcPending
	if amq != 0 {
		goto a
	}
	rw = amp
wp:
	if rw == 0 {
		goto wq
	}
	amr = *(*int32)(unsafe.Add(a, uint32(e)+392))
	lE = rw
	rx = amr
dH:
	ry = lE + rx<<2
	*(*int32)(unsafe.Add(a, uint32(ry)+16)) = 0
	Xy = 0
	*(*int64)(unsafe.Add(a, uint32(ry)+8)) = Xy
	*(*int64)(unsafe.Add(a, uint32(ry))) = Xy
	*(*int32)(unsafe.Add(a, uint32(e)+416)) = lE
	ams = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	amt = *(*int32)(unsafe.Add(a, uint32(ru)+56))
	D0 = amt
	D1 = ams
	goto wm
wn:
	m.StepsLeft = b - 1
	amk = Fn16258(m, e, ps)
	a = m.M
	b = m.StepsLeft
	aml = m.ExcPending
	if aml != 0 {
		goto a
	}
	rw = amk
	goto wp
wo:
	if 129 <= uint64(ps) {
		goto be
	}
	lE = eT
	rx = eS
	goto dH
wq:
	id = 7
	goto a2
ql:
	amF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if amF&4 != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	goto qm
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 262
	anb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = anb
	m.StepsLeft = b - 1
	Fn16297(m, f, 8513700, c+464)
	a = m.M
	b = m.StepsLeft
	anc = m.ExcPending
	if anc != 0 {
		goto a
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 7
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
qn:
	amL = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+24)))
	if amL&64 != 0 {
		goto bf
	}
	goto qo
wr:
	ana = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+8)))
	Ed = f3
	Ee = ana
	goto qs
qp:
	ie = rC
ws:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	amM = *(*int32)(unsafe.Add(a, uint32(ie)))
	if amM == eU {
		goto bg
	}
	amN = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	if amN != rA {
		goto bg
	}
	D8 = rB & 255
	amO = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+8)))
	if D8 == amO {
		goto bg
	}
	if D8 != 2 {
		goto bf
	}
	amP = int32(*(*uint16)(unsafe.Add(a, uint32(dM)+24)))
	amQ = amP | 128
	*(*uint16)(unsafe.Add(a, uint32(dM)+24)) = uint16(amQ)
	goto bf
wt:
	f3 = rC
wu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	amR = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	if rA == amR {
		goto wv
	}
ww:
	Ea = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if Ea != 0 {
		f3 = Ea
		goto wu
	}
	goto qq
bg:
	D9 = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	if D9 != 0 {
		ie = D9
		goto ws
	}
	goto wt
wv:
	amS = *(*int32)(unsafe.Add(a, uint32(f3)))
	if amS == eU {
		goto wr
	}
	goto ww
qr:
	amU = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Eb = m.T0[amU].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	amV = m.ExcPending
	if amV != 0 {
		goto a
	}
	amW = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(amW) <= 15 {
		goto wx
	}
wy:
	Xz = *(*int64)(unsafe.Add(a, _consts[27]))
	if Xz <= 0 {
		goto dI
	}
	XA = int64(*(*uint32)(unsafe.Add(a, _consts[28])))
	XB = base.I64_extend_i32_s(Eb)
	if Xz-XB <= XA {
		goto wz
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
dI:
	amX = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	lG = m.T0[amX].(func(*base.Module, int32) int32)(m, Eb)
	a = m.M
	b = m.StepsLeft
	amY = m.ExcPending
	if amY != 0 {
		goto a
	}
	if lG == 0 {
		goto a1
	}
	amZ = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	am0 = m.T0[amZ].(func(*base.Module, int32) int32)(m, lG)
	a = m.M
	b = m.StepsLeft
	am1 = m.ExcPending
	if am1 != 0 {
		goto a
	}
	am2 = *(*int32)(unsafe.Add(a, _consts[28]))
	rD = am0 + am2
	*(*int32)(unsafe.Add(a, _consts[28])) = rD
	am3 = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(am3) < uint32(rD) {
		goto wA
	}
wB:
	am4 = 13710288
	am5 = *(*int32)(unsafe.Add(a, _consts[31]))
	rE = am5 + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = rE
	am6 = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(rE) <= uint32(am6) {
		dN = lG
		goto c2
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = rE
	dN = lG
	goto c2
wx:
	*(*int32)(unsafe.Add(a, _consts[26])) = 16
	goto wy
wz:
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	XC = *(*int64)(unsafe.Add(a, _consts[33]))
	if base.B2i32(XC == 0)|base.B2i32(XA < XC-XB) != 0 {
		goto dI
	}
	goto a1
wA:
	*(*int32)(unsafe.Add(a, _consts[30])) = rD
	goto wB
qk:
	Eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Eh == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	ano = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	anp = ano + 1
	rF = Eh
wC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(rF)+152)) = uint8(anp)
	Ei = *(*int32)(unsafe.Add(a, uint32(rF)+8))
	if Ei != 0 {
		rF = Ei
		goto wC
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
qa:
	anA = *(*int32)(unsafe.Add(a, uint32(b3)+36))
	anB = base.I32_div_u_s(Em, anA)
	Eu = 0
	rG = anB
	Ev = lI + 1
	goto qd
qb:
	Et = 3
	goto qc
qf:
	Ex = 2
	Ey = dP - Ex
	anF = base.I32_rem_u_s(Ey, Ev)
	Ez = Ey - anF
	if Ez+1 == rG {
		goto wD
	}
	EA = Ex
wE:
	EB = EA + Ez
	goto qg
wD:
	EA = 3
	goto wE
qh:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = 78342
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 8557890
	m.StepsLeft = b - 1
	Fn16233(m, 11, 8777808, c+448)
	a = m.M
	b = m.StepsLeft
	anG = m.ExcPending
	if anG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 11
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
c0:
	EI = *(*int32)(unsafe.Add(a, uint32(ig)+44))
	if EI != 0 {
		ih = EI
		goto af
	}
	anS = *(*int32)(unsafe.Add(a, uint32(ig)+156))
	anT = *(*int32)(unsafe.Add(a, uint32(ig)+168))
	if uint32(anT) < uint32(anS) {
		goto wF
	}
	m.StepsLeft = b - 1
	anW = Fn16323(m, f4)
	a = m.M
	b = m.StepsLeft
	anX = m.ExcPending
	if anX != 0 {
		goto a
	}
	ih = anW
	goto af
qj:
	ih = 0
	goto af
wF:
	m.StepsLeft = b - 1
	anU = Fn16322(m, f4)
	a = m.M
	b = m.StepsLeft
	anV = m.ExcPending
	if anV != 0 {
		goto a
	}
	ih = anU
	goto af
o9:
	ce = k + EL*40
	goto pa
pb:
	m.StepsLeft = b - 1
	Fn16627(m, n, e, 8564902)
	a = m.M
	b = m.StepsLeft
	an2 = m.ExcPending
	if an2 != 0 {
		goto a
	}
	i3 = f
	i4 = 1
	gz = c
	i5 = d
	i6 = e
	mJ = k
	mK = aq
	mL = l
	i7 = g
	mM = n
	mN = u
	i8 = i
	mO = t
	mP = o
	mQ = p
	mR = q
	mS = r
	mT = s
	kx = j
	ky = h
	goto aZ
pc:
	m.StepsLeft = b - 1
	Fn16627(m, n, e, 8470046)
	a = m.M
	b = m.StepsLeft
	an4 = m.ExcPending
	if an4 != 0 {
		goto a
	}
	i3 = f
	i4 = 1
	gz = c
	i5 = d
	i6 = e
	mJ = k
	mK = aq
	mL = l
	i7 = g
	mM = n
	mN = u
	i8 = i
	mO = t
	mP = o
	mQ = p
	mR = q
	mS = r
	mT = s
	kx = j
	ky = h
	goto aZ
pd:
	EN = 8993003
	goto pf
pe:
	m.StepsLeft = b - 1
	Fn16627(m, n, e, 8671706)
	a = m.M
	b = m.StepsLeft
	an5 = m.ExcPending
	if an5 != 0 {
		goto a
	}
	i3 = f
	i4 = 1
	gz = c
	i5 = d
	i6 = e
	mJ = k
	mK = aq
	mL = l
	i7 = g
	mM = n
	mN = u
	i8 = i
	mO = t
	mP = o
	mQ = p
	mR = q
	mS = r
	mT = s
	kx = j
	ky = h
	goto aZ
cQ:
	if rK&1 != 0 {
		rL = f5
		rM = rJ
		goto cR
	}
	m.StepsLeft = b - 1
	an8 = Fn16251(m, ce, 1)
	a = m.M
	b = m.StepsLeft
	an9 = m.ExcPending
	if an9 != 0 {
		goto a
	}
	aoa = *(*int32)(unsafe.Add(a, uint32(e)+60))
	rL = an8
	rM = aoa
	goto cR
pg:
	aoe = int32(*(*uint8)(unsafe.Add(a, uint32(EQ)+16)))
	ER = base.B2i32(aoe == 0)
	goto ph
pi:
	ij = EU
	goto pj
dJ:
	m.StepsLeft = b - 1
	Fn16627(m, n, e, 8462241)
	a = m.M
	b = m.StepsLeft
	atX = m.ExcPending
	if atX != 0 {
		goto a
	}
	bi = f
	bj = 1
	bk = c
	bl = d
	aJ = e
	bm = k
	a1 = aV
	bd = as
	bn = aq
	bo = l
	bp = g
	bq = n
	br = u
	bs = i
	bt = t
	bu = o
	bv = p
	bw = q
	bx = r
	by = s
	bz = aU
	bA = aQ
	bD = aS
	bE = j
	bF = h
	bG = aY
	bH = aZ
	goto f
pk:
	aol = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	EW = *(*int32)(unsafe.Add(a, uint32(aol)))
	EX = *(*int32)(unsafe.Add(a, uint32(EW)+64))
	*(*int64)(unsafe.Add(a, uint32(aq)+88)) = 0
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	if EY != 0 {
		goto wG
	}
	rO = rN
	lN = EW
wH:
	aos = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aos | 8
	aZb = int64(*(*uint8)(unsafe.Add(a, uint32(rO+rI<<4)+8)))
	aZc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	EZ = 12233672
	aot = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+15)))
	if aot != 0 {
		lO = EZ
		goto dK
	}
	aou = *(*int32)(unsafe.Add(a, uint32(lN)))
	if aou == 13585708 {
		lO = EZ
		goto dK
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(lN)+184))
	if E0 == 0 {
		Fc = ij
		goto dL
	}
	lO = E0
dK:
	XD = base.I64_extend_i32_u(ij)
	if base.B2i32(lO == 0)|0 != 0 {
		goto bh
	}
	dQ = lO + 1
wI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aov = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-2))))
	if aov != 0 {
		goto bi
	}
	aow = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-3))))
	if aow != 0 {
		goto bi
	}
	aox = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-4))))
	if aox != 0 {
		goto bi
	}
	aoy = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-5))))
	if aoy == 0 {
		goto wJ
	}
bi:
	dQ = dQ - 1
	goto wI
wG:
	aom = *(*int32)(unsafe.Add(a, uint32(EY)+24))
	m.StepsLeft = b - 1
	aon = m.T0[aom].(func(*base.Module, int32, int32) int32)(m, EX, aq+88)
	a = m.M
	b = m.StepsLeft
	aoo = m.ExcPending
	if aoo != 0 {
		goto a
	}
	if aon != 0 {
		goto dJ
	}
	aZa = *(*int64)(unsafe.Add(a, uint32(aq)+88))
	if 0 < aZa {
		goto dJ
	}
	aop = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aoq = *(*int32)(unsafe.Add(a, uint32(aop)))
	aor = *(*int32)(unsafe.Add(a, uint32(e)+16))
	rO = aor
	lN = aoq
	goto wH
dL:
	Fd = rO
	rW = Fc
	lQ = base.I32_wrap_i64(aZb | aZc&24)
	goto pl
dM:
	if cy != 0 {
		goto wK
	}
	yn = XD
wL:
	if uint64(yn) < 256 {
		goto wM
	}
	Fb = ij
wN:
	Fc = Fb
	goto dL
bh:
	cy = 0
	goto dM
wJ:
	m.StepsLeft = b - 1
	aoz = Fn18585(m, dQ-1)
	a = m.M
	b = m.StepsLeft
	E1 = dQ + aoz&1073741823
	aoA = int32(*(*uint8)(unsafe.Add(a, uint32(E1))))
	if aoA == 0 {
		goto bh
	}
	lP = E1
wO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aoB = Fn18578(m, lP, 8638013)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aoC = Fn18585(m, lP)
	a = m.M
	b = m.StepsLeft
	rP = lP + aoC&1073741823 + 1
	if aoB == 0 {
		goto wP
	}
	m.StepsLeft = b - 1
	aoD = Fn18585(m, rP)
	a = m.M
	b = m.StepsLeft
	E2 = rP + aoD&1073741823
	aoE = int32(*(*uint8)(unsafe.Add(a, uint32(E2)+1)))
	if aoE != 0 {
		lP = E2 + 1
		goto wO
	}
	goto bh
wP:
	cy = rP
	goto dM
wK:
	E3 = aq + 152
	XE = 0
	aoF = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if aoF != 48 {
		goto dN
	}
	aoG = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+1)))
	if aoG|32 != 120 {
		goto dN
	}
	rQ = 1
wQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E4 = 1
	ik = rQ + E4
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(cy+rQ+E4))))
	if rR == 48 {
		rQ = ik
		goto wQ
	}
	aoH = int32(*(*uint8)(unsafe.Add(a, uint32(rR)+uint32(_consts[34]))))
	if aoH&8 == 0 {
		goto wR
	}
	rS = ik
	rT = rR
	XF = XE
wS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = 1
	XG = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(rT<<(uint(rU)%32)))>>7)&9+rT)&15) | XF<<4
	rV = rS + rU
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(cy+rS+rU))))
	aoI = int32(*(*uint8)(unsafe.Add(a, uint32(E5)+uint32(_consts[34]))))
	if aoI&8 != 0 {
		rS = rV
		rT = E5
		XF = XG
		goto wS
	}
	E6 = rV
	XH = XG
	E7 = cy + rV
wT:
	*(*int64)(unsafe.Add(a, uint32(E3))) = XH
	if 16 < E6-ik {
		E9 = 2
		goto dO
	}
	aoJ = int32(*(*uint8)(unsafe.Add(a, uint32(E7))))
	Fa = base.B2i32(aoJ != 0)
wU:
	aZd = *(*int64)(unsafe.Add(a, uint32(aq)+152))
	if Fa != 0 {
		goto wV
	}
	XI = aZd
wW:
	yn = XI
	goto wL
dO:
	Fa = E9
	goto wU
dN:
	m.StepsLeft = b - 1
	aoK = Fn18592(m, cy, 8853897)
	a = m.M
	b = m.StepsLeft
	E8 = aoK & 1073741823
	aoL = int32(*(*uint8)(unsafe.Add(a, uint32(cy+E8))))
	m.StepsLeft = b - 1
	aoM = Fn16391(m, cy, E3, E8+base.B2i32(aoL != 0), 1)
	a = m.M
	b = m.StepsLeft
	E9 = aoM
	goto dO
wR:
	E6 = ik
	XH = XE
	E7 = cy + ik
	goto wT
wV:
	XI = XD
	goto wW
wM:
	Fb = base.I32_wrap_i64(yn)
	goto wN
pm:
	XJ = 1000000000
	aoS = *(*int32)(unsafe.Add(a, uint32(lR)+36))
	aoT = *(*int32)(unsafe.Add(a, uint32(lR)+32))
	XK = base.I64_div_s(0-base.I64_extend_i32_s(lS)<<10, base.I64_extend_i32_s(aoS+aoT))
	if XJ <= XK {
		goto wX
	}
	XL = XK
wY:
	Ff = base.I32_wrap_i64(XL)
	goto pn
wX:
	XL = XJ
	goto wY
po:
	XM = 1000000000
	aoY = *(*int32)(unsafe.Add(a, uint32(lT)+36))
	aoZ = *(*int32)(unsafe.Add(a, uint32(lT)+32))
	XN = base.I64_div_s(0-base.I64_extend_i32_s(rX)<<10, base.I64_extend_i32_s(aoY+aoZ))
	if XM <= XN {
		goto wZ
	}
	XO = XN
w0:
	rY = base.I32_wrap_i64(XO)
	goto pp
wZ:
	XO = XM
	goto w0
pq:
	il = rY
	goto pr
ps:
	rZ = *(*int32)(unsafe.Add(a, uint32(dg)+228))
	if il < 0 {
		goto w1
	}
	Fj = il
w2:
	*(*int32)(unsafe.Add(a, uint32(rZ)+28)) = Fj
	goto pt
w1:
	ao0 = *(*int32)(unsafe.Add(a, uint32(rZ)+36))
	ao1 = *(*int32)(unsafe.Add(a, uint32(rZ)+32))
	aZe = base.I64_div_s(0-base.I64_extend_i32_s(il)<<10, base.I64_extend_i32_s(ao0+ao1))
	Fj = base.I32_wrap_i64(aZe)
	goto w2
pu:
	r1 = 0
	r3 = r1
	r4 = r1
	r5 = r0
	r6 = f5
	r7 = r1
	goto cS
pv:
	lV = 3
	goto pw
px:
	Fk = 12
	goto py
pz:
	Fl = lV
	goto pA
pB:
	lW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if ce != 0 {
		lX = lW
		goto aX
	}
	apa = *(*int32)(unsafe.Add(a, uint32(as)))
	Fq = *(*int32)(unsafe.Add(a, uint32(apa)+512))
	im = *(*int32)(unsafe.Add(a, uint32(lW)))
	apb = *(*int32)(unsafe.Add(a, uint32(im)+104))
	if Fq <= apb {
		r9 = im
		in = lW
		goto cU
	}
	apc = int32(*(*uint8)(unsafe.Add(a, uint32(im)+6)))
	if apc == 0 {
		r9 = im
		in = lW
		goto cU
	}
	m.StepsLeft = b - 1
	apd = Fn16316(m, im, Fq)
	a = m.M
	b = m.StepsLeft
	ape = m.ExcPending
	if ape != 0 {
		goto a
	}
	r8 = apd
	goto pE
pC:
	Fp = 0
	goto pD
pF:
	apk = *(*int32)(unsafe.Add(a, uint32(e)+96))
	m.StepsLeft = b - 1
	apl = Fn16315(m, aK, apk, rW, 0)
	a = m.M
	b = m.StepsLeft
	apm = m.ExcPending
	if apm != 0 {
		goto a
	}
	if apl != 0 {
		bi = f
		bj = sa
		bk = c
		bl = d
		aJ = e
		bm = k
		a1 = aV
		bd = as
		bn = aq
		bo = l
		bp = g
		bq = n
		br = u
		bs = i
		bt = t
		bu = o
		bv = p
		bw = q
		bx = r
		by = s
		bz = aU
		bA = aQ
		bD = aS
		bE = j
		bF = h
		bG = aY
		bH = aZ
		goto f
	}
	goto pG
pH:
	Fu = 2
	goto pI
pJ:
	apt = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+17)))
	if apt != base.B2i32(io != 0) {
		goto pL
	}
	goto pK
pN:
	apB = *(*int32)(unsafe.Add(a, uint32(as)+20))
	apC = *(*int32)(unsafe.Add(a, uint32(sd)))
	apD = *(*int32)(unsafe.Add(a, uint32(apC)+108))
	*(*int32)(unsafe.Add(a, uint32(Fz))) = apB + apD
	goto pO
pP:
	m.StepsLeft = b - 1
	apJ = Fn16638(m, aK)
	a = m.M
	b = m.StepsLeft
	apK = m.ExcPending
	if apK != 0 {
		goto a
	}
	bi = f
	bj = apJ
	bk = c
	bl = d
	aJ = e
	bm = k
	a1 = aV
	bd = as
	bn = aq
	bo = l
	bp = g
	bq = n
	br = u
	bs = i
	bt = t
	bu = o
	bv = p
	bw = q
	bx = r
	by = s
	bz = aU
	bA = aQ
	bD = aS
	bE = j
	bF = h
	bG = aY
	bH = aZ
	goto f
pQ:
	FJ = FI
	goto pR
pS:
	l2 = *(*int32)(unsafe.Add(a, uint32(sg)))
	apT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if apT == 0 {
		goto dP
	}
	apU = int32(*(*uint8)(unsafe.Add(a, uint32(sg)+20)))
	if apU != 2 {
		goto dP
	}
	sh = 1
	ir = 5
dQ:
	FL = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if FL != 0 {
		cR = FL
		goto dR
	}
	aG = *(*int32)(unsafe.Add(a, uint32(a0)))
	l3 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	apY = m.G0
	bb = apY - 336
	m.G0 = bb
	if l3 == 0 {
		goto al
	}
	FM = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if FM <= 0 {
		goto al
	}
	si = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	FN = FM - 1
	eW = FN
	sj = si + FN<<4
w3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FO = *(*int32)(unsafe.Add(a, uint32(sj)))
	if FO == 0 {
		goto dS
	}
	sk = l3
	sl = FO
w4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(sl))))
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(sk))))
	if sm == FP {
		goto w5
	}
	aqa = int32(*(*uint8)(unsafe.Add(a, uint32(sm)+uint32(_consts[7]))))
	aqb = int32(*(*uint8)(unsafe.Add(a, uint32(FP)+uint32(_consts[7]))))
	if aqa != aqb {
		goto dS
	}
w6:
	FR = 1
	sk = sk + FR
	sl = sl + FR
	goto w4
dP:
	apV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if apV != 0 {
		goto w7
	}
	FK = 0
	m.StepsLeft = b - 1
	apW = Fn16314(m, l1, FK, FK)
	a = m.M
	b = m.StepsLeft
	apX = m.ExcPending
	if apX != 0 {
		goto a
	}
	sh = iq
	ir = apW
	goto dQ
w7:
	sh = 1
	ir = 0
	goto dQ
W:
	ard = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	are = *(*int32)(unsafe.Add(a, uint32(ard)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(are)+48))
	arf = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	su = 1
	f7 = arf
	sv = ix
w8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(f6) < uint32(f7))|sv == 0 {
		goto w9
	}
	mb = sv
xa:
	if mb == 101 {
		goto dT
	}
	if mb != 0 {
		bR = mb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+40)) = f6
	Gb = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	*(*int32)(unsafe.Add(a, uint32(aA)+36)) = f6 - Gb + 1
	if uint32(f6) < uint32(Gb) {
		goto dT
	}
	Gc = 0
	arv = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	if arv != 0 {
		bR = Gc
		goto g
	}
	arw = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	arx = *(*int32)(unsafe.Add(a, uint32(arw)+4))
	Gd = *(*int32)(unsafe.Add(a, uint32(arx)))
	ary = *(*int32)(unsafe.Add(a, uint32(Gd)+96))
	*(*int32)(unsafe.Add(a, uint32(aA)+48)) = ary
	*(*int32)(unsafe.Add(a, uint32(aA)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(Gd)+96)) = aA
	bR = Gc
g:
	if sh == 0 {
		goto xb
	}
xc:
	if bR == 3082 {
		goto xd
	}
	GG = bR
xe:
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = GG
	mj = it
	mk = iu
	ml = iv
	mm = iw
	mn = iy
	bL = aA
	mo = iz
	iX = iA
	mp = iB
	mq = iC
	mr = iD
	ms = iE
	iY = iF
	GH = bc
	mt = iG
	mu = iH
	mv = iJ
	mw = iK
	mx = iL
	my = iM
	mz = iN
	mA = iO
	mB = iP
	mC = iQ
	mD = iR
	pv = ks
	pw = kt
	px = ku
	py = kv
	pz = kw
	goto pT
am:
	it = f
	cS = 0
	iu = c
	dR = l6
	iv = d
	iw = e
	ix = l7
	iy = k
	aA = a0
	iz = aV
	iA = as
	iB = aq
	iC = l
	iD = aK
	iE = g
	iF = aW
	b4 = l8
	bc = eV
	iG = n
	iH = u
	iI = iq
	iJ = i
	iK = t
	iL = o
	iM = p
	iN = q
	iO = r
	iP = s
	iQ = aU
	iR = aQ
	ks = aS
	kt = j
	ku = h
	kv = aY
	kw = aZ
	goto W
dR:
	aqO = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aqO)))
	FT = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if FT|ir == 0 {
		goto xf
	}
	FU = 0
	if ir != 0 {
		l6 = FU
		l7 = ir
		l8 = dh
		goto am
	}
	FV = FT
	FW = FU
xg:
	if FV != 0 {
		goto xh
	}
	FX = lZ + -44
	aqW = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+9)))
	if aqW == 0 {
		goto xi
	}
xj:
	m.StepsLeft = b - 1
	aqY = Fn16314(m, cR, 2, FX)
	a = m.M
	b = m.StepsLeft
	aqZ = m.ExcPending
	if aqZ != 0 {
		goto a
	}
	st = aqY
xk:
	if st != 0 {
		l6 = FW
		l7 = st
		l8 = dh
		goto am
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = 1
	F2 = cR
xl:
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+4))
	is = *(*int32)(unsafe.Add(a, uint32(F3)+36))
	aq7 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	aq8 = *(*int32)(unsafe.Add(a, uint32(aq7)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(aq8)+36))
	aq9 = *(*int32)(unsafe.Add(a, uint32(F3)))
	ara = int32(*(*uint8)(unsafe.Add(a, uint32(aq9)+5)))
	F4 = base.B2i32(ara == 5)
	if F4 == 0 {
		goto xm
	}
	if eX != is {
		goto dV
	}
	it = f
	cS = eX
	iu = c
	dR = eX
	iv = d
	iw = e
	ix = 0
	iy = k
	aA = a0
	iz = aV
	iA = as
	iB = aq
	iC = l
	iD = aK
	iE = g
	iF = aW
	b4 = dh
	bc = eV
	iG = n
	iH = u
	iI = 1
	iJ = i
	iK = t
	iL = o
	iM = p
	iN = q
	iO = r
	iP = s
	iQ = aU
	iR = aQ
	ks = aS
	kt = j
	ku = h
	kv = aY
	kw = aZ
	goto W
dW:
	m.G0 = bb + 336
	if sr != 0 {
		cR = sr
		goto dR
	}
	l6 = 0
	l7 = 1
	l8 = iq
	goto am
bj:
	aqN = *(*int32)(unsafe.Add(a, uint32(sq+sp<<4)+4))
	sr = aqN
	goto dW
dX:
	sr = 0
	goto dW
al:
	*(*int32)(unsafe.Add(a, uint32(bb))) = l3
	m.StepsLeft = b - 1
	Fn16308(m, aG, 1, 8509711, bb)
	a = m.M
	b = m.StepsLeft
	aqM = m.ExcPending
	if aqM != 0 {
		goto a
	}
	goto dX
xn:
	if 0 <= eW {
		sp = eW
		sq = si
		goto bj
	}
	goto al
xo:
	cA = *(*int32)(unsafe.Add(a, uint32(bb)+36))
	if cA == 0 {
		goto an
	}
	if aG == 0 {
		goto dY
	}
	aqt = *(*int32)(unsafe.Add(a, uint32(aG)+364))
	if uint32(aqt) <= uint32(cA) {
		goto dZ
	}
	aqu = *(*int32)(unsafe.Add(a, uint32(aG)+356))
	if uint32(aqu) <= uint32(cA) {
		goto xp
	}
	aqw = *(*int32)(unsafe.Add(a, uint32(aG)+360))
	if uint32(cA) < uint32(aqw) {
		goto dZ
	}
	aqx = *(*int32)(unsafe.Add(a, uint32(aG)+344))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aqx
	*(*int32)(unsafe.Add(a, uint32(aG)+344)) = cA
an:
	m.StepsLeft = b - 1
	Fn16313(m, bb+32)
	a = m.M
	b = m.StepsLeft
	aqK = m.ExcPending
	if aqK != 0 {
		goto a
	}
	aqL = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	sp = 1
	sq = aqL
	goto bj
X:
	m.StepsLeft = b - 1
	Fn16313(m, bb+32)
	a = m.M
	b = m.StepsLeft
	aqs = m.ExcPending
	if aqs != 0 {
		goto a
	}
	goto dX
d0:
	aqi = *(*int32)(unsafe.Add(a, _consts[13]))
	if aqi != 0 {
		goto xq
	}
xr:
	aqq = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aqq].(func(*base.Module, int32))(m, cz)
	a = m.M
	b = m.StepsLeft
	aqr = m.ExcPending
	if aqr != 0 {
		goto a
	}
	goto X
d1:
	aqg = *(*int32)(unsafe.Add(a, uint32(aG)+536))
	if aqg == 0 {
		goto d0
	}
	m.StepsLeft = b - 1
	Fn16238(m, aG, cz)
	a = m.M
	b = m.StepsLeft
	aqh = m.ExcPending
	if aqh != 0 {
		goto a
	}
	goto X
xs:
	aqe = *(*int32)(unsafe.Add(a, uint32(aG)+360))
	if uint32(cz) < uint32(aqe) {
		goto d1
	}
	aqf = *(*int32)(unsafe.Add(a, uint32(aG)+344))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aqf
	*(*int32)(unsafe.Add(a, uint32(aG)+344)) = cz
	goto X
dS:
	if eW != 0 {
		goto d2
	}
	l4 = 0
xt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+uint32(_consts[36]))))
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(l3+l4))))
	if so == FS {
		goto xu
	}
	aqc = int32(*(*uint8)(unsafe.Add(a, uint32(so)+uint32(_consts[7]))))
	aqd = int32(*(*uint8)(unsafe.Add(a, uint32(FS)+uint32(_consts[7]))))
	if aqc != aqd {
		goto d2
	}
xv:
	l4 = l4 + 1
	goto xt
w5:
	if sm != 0 {
		goto w6
	}
	if eW != 1 {
		goto xn
	}
	sn = bb + 32
	FQ = 0
	base.MemoryFill(m, sn|4, FQ, int32(128))
	base.MemoryFill(m, bb+236, FQ, int32(100))
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = aG
	apZ = *(*int32)(unsafe.Add(a, uint32(aG)+280))
	*(*int32)(unsafe.Add(a, uint32(bb)+196)) = apZ
	*(*int32)(unsafe.Add(a, uint32(aG)+280)) = sn
	ap0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+83)))
	if ap0 != 0 {
		goto xw
	}
xx:
	m.StepsLeft = b - 1
	ap2 = Fn16312(m, bb+32)
	a = m.M
	b = m.StepsLeft
	ap3 = m.ExcPending
	if ap3 != 0 {
		goto a
	}
	if ap2 == 0 {
		goto xo
	}
	ap4 = *(*int32)(unsafe.Add(a, uint32(bb)+36))
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = ap4
	ap5 = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	m.StepsLeft = b - 1
	Fn16308(m, aG, ap5, 8515931, bb+16)
	a = m.M
	b = m.StepsLeft
	ap6 = m.ExcPending
	if ap6 != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bb)+36))
	if cz == 0 {
		goto X
	}
	if aG == 0 {
		goto d0
	}
	ap7 = *(*int32)(unsafe.Add(a, uint32(aG)+364))
	if uint32(ap7) <= uint32(cz) {
		goto d1
	}
	ap8 = *(*int32)(unsafe.Add(a, uint32(aG)+356))
	if uint32(cz) < uint32(ap8) {
		goto xs
	}
	ap9 = *(*int32)(unsafe.Add(a, uint32(aG)+352))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ap9
	*(*int32)(unsafe.Add(a, uint32(aG)+352)) = cz
	goto X
xw:
	m.StepsLeft = b - 1
	Fn16295(m, sn, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	ap1 = m.ExcPending
	if ap1 != 0 {
		goto a
	}
	goto xx
d2:
	if 0 < eW {
		eW = eW - 1
		sj = sj - 16
		goto w3
	}
	goto al
xu:
	if so != 0 {
		goto xv
	}
	sp = 0
	sq = si
	goto bj
xq:
	aqj = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aqk = m.T0[aqj].(func(*base.Module, int32) int32)(m, cz)
	a = m.M
	b = m.StepsLeft
	aql = m.ExcPending
	if aql != 0 {
		goto a
	}
	aqm = 13710252
	aqn = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aqn - aqk
	aqo = 13710288
	aqp = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aqp - 1
	goto xr
dY:
	aqA = *(*int32)(unsafe.Add(a, _consts[13]))
	if aqA != 0 {
		goto xy
	}
xz:
	aqI = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aqI].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
	aqJ = m.ExcPending
	if aqJ != 0 {
		goto a
	}
	goto an
dZ:
	aqy = *(*int32)(unsafe.Add(a, uint32(aG)+536))
	if aqy == 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	Fn16238(m, aG, cA)
	a = m.M
	b = m.StepsLeft
	aqz = m.ExcPending
	if aqz != 0 {
		goto a
	}
	goto an
xp:
	aqv = *(*int32)(unsafe.Add(a, uint32(aG)+352))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aqv
	*(*int32)(unsafe.Add(a, uint32(aG)+352)) = cA
	goto an
xy:
	aqB = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aqC = m.T0[aqB].(func(*base.Module, int32) int32)(m, cA)
	a = m.M
	b = m.StepsLeft
	aqD = m.ExcPending
	if aqD != 0 {
		goto a
	}
	aqE = 13710252
	aqF = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aqF - aqC
	aqG = 13710288
	aqH = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aqH - 1
	goto xz
xf:
	l5 = 0
	aqP = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	aqQ = *(*int32)(unsafe.Add(a, uint32(aqP)+4))
	aqR = *(*int32)(unsafe.Add(a, uint32(aqQ)+36))
	m.StepsLeft = b - 1
	aqS = Fn16315(m, cR, aqR, l5, l5)
	a = m.M
	b = m.StepsLeft
	aqT = m.ExcPending
	if aqT != 0 {
		goto a
	}
	if aqS == 7 {
		l6 = l5
		l7 = 7
		l8 = dh
		goto am
	}
	aqU = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	FV = aqU
	FW = l5
	goto xg
xh:
	aqV = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	F2 = aqV
	goto xl
xA:
	FY = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aq0 = *(*int32)(unsafe.Add(a, uint32(FY)+12))
	aq1 = *(*int32)(unsafe.Add(a, uint32(aq0)+56))
	FZ = *(*int32)(unsafe.Add(a, uint32(aq1)+40))
	F0 = 16711935
	*(*int32)(unsafe.Add(a, uint32(FX))) = base.I32_rotr(FZ&F0, int32(8)) | base.I32_rotr(FZ, int32(24))&F0
	aq2 = *(*int32)(unsafe.Add(a, uint32(cR)))
	F1 = *(*int32)(unsafe.Add(a, uint32(aq2)+512))
	ss = *(*int32)(unsafe.Add(a, uint32(FY)))
	aq3 = *(*int32)(unsafe.Add(a, uint32(ss)+104))
	if F1 <= aq3 {
		goto dU
	}
	aq4 = int32(*(*uint8)(unsafe.Add(a, uint32(ss)+6)))
	if aq4 == 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	aq5 = Fn16316(m, ss, F1)
	a = m.M
	b = m.StepsLeft
	aq6 = m.ExcPending
	if aq6 != 0 {
		goto a
	}
	st = aq5
	goto xk
xi:
	aqX = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+8)))
	if 1 < uint32(aqX) {
		goto xA
	}
	goto xj
dV:
	it = f
	cS = eX
	iu = c
	dR = is
	iv = d
	iw = e
	ix = 8
	iy = k
	aA = a0
	iz = aV
	iA = as
	iB = aq
	iC = l
	iD = aK
	iE = g
	iF = aW
	b4 = dh
	bc = eV
	iG = n
	iH = u
	iI = F4
	iJ = i
	iK = t
	iL = o
	iM = p
	iN = q
	iO = r
	iP = s
	iQ = aU
	iR = aQ
	ks = aS
	kt = j
	ku = h
	kv = aY
	kw = aZ
	goto W
xm:
	F5 = 0
	arb = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+12)))
	if arb != 0 {
		goto xB
	}
	arc = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+16)))
	F6 = arc
xC:
	if F6 == 0 {
		goto xD
	}
	if eX != is {
		goto dV
	}
	it = f
	cS = eX
	iu = c
	dR = is
	iv = d
	iw = e
	ix = F5
	iy = k
	aA = a0
	iz = aV
	iA = as
	iB = aq
	iC = l
	iD = aK
	iE = g
	iF = aW
	b4 = dh
	bc = eV
	iG = n
	iH = u
	iI = 0
	iJ = i
	iK = t
	iL = o
	iM = p
	iN = q
	iO = r
	iP = s
	iQ = aU
	iR = aQ
	ks = aS
	kt = j
	ku = h
	kv = aY
	kw = aZ
	goto W
xB:
	F6 = 1
	goto xC
xD:
	it = f
	cS = eX
	iu = c
	dR = is
	iv = d
	iw = e
	ix = F5
	iy = k
	aA = a0
	iz = aV
	iA = as
	iB = aq
	iC = l
	iD = aK
	iE = g
	iF = aW
	b4 = dh
	bc = eV
	iG = n
	iH = u
	iI = 0
	iJ = i
	iK = t
	iL = o
	iM = p
	iN = q
	iO = r
	iP = s
	iQ = aU
	iR = aQ
	ks = aS
	kt = j
	ku = h
	kv = aY
	kw = aZ
	goto W
w9:
	arg = *(*int32)(unsafe.Add(a, _consts[12]))
	arh = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	ari = *(*int32)(unsafe.Add(a, uint32(arh)+4))
	arj = *(*int32)(unsafe.Add(a, uint32(ari)+36))
	ark = base.I32_div_u_s(arg, arj)
	if ark+1 != f7 {
		goto xE
	}
	sx = 0
	F8 = f7
xF:
	F9 = 1
	Ga = F8 + F9
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = Ga
	if su != 2147483647 {
		su = su + F9
		f7 = Ga
		sv = sx
		goto w8
	}
	mb = sx
	goto xa
xE:
	arl = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	m.StepsLeft = b - 1
	F7 = m.T0[arl].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, f7, bc+8, 2)
	a = m.M
	b = m.StepsLeft
	arm = m.ExcPending
	if arm != 0 {
		goto a
	}
	if F7 != 0 {
		ma = F7
		goto bk
	}
	arn = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	aro = *(*int32)(unsafe.Add(a, uint32(arn)+4))
	m.StepsLeft = b - 1
	sw = Fn16317(m, aA, f7, aro, 0)
	a = m.M
	b = m.StepsLeft
	arp = m.ExcPending
	if arp != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if f8 == 0 {
		ma = sw
		goto bk
	}
	arq = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+28)))
	if arq&32 != 0 {
		goto xG
	}
	m.StepsLeft = b - 1
	Fn16289(m, f8)
	a = m.M
	b = m.StepsLeft
	art = m.ExcPending
	if art != 0 {
		goto a
	}
	ma = sw
bk:
	aru = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	sx = ma
	F8 = aru
	goto xF
xG:
	l9 = *(*int32)(unsafe.Add(a, uint32(f8)+20))
	arr = *(*int32)(unsafe.Add(a, uint32(l9)+144))
	*(*int32)(unsafe.Add(a, uint32(l9)+144)) = f8
	*(*int32)(unsafe.Add(a, uint32(f8)+16)) = arr
	ars = *(*int32)(unsafe.Add(a, uint32(l9)+128))
	*(*int32)(unsafe.Add(a, uint32(l9)+128)) = ars - 1
	ma = sw
	goto bk
dT:
	if f6 != 0 {
		iS = f6
		goto d3
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	sy = *(*int32)(unsafe.Add(a, uint32(Ge)+4))
	*(*int32)(unsafe.Add(a, uint32(sy)+48)) = 0
	arz = *(*int32)(unsafe.Add(a, uint32(Ge)))
	*(*int32)(unsafe.Add(a, uint32(sy)+4)) = arz
	Gf = 1
	m.StepsLeft = b - 1
	sz = Fn16318(m, sy)
	a = m.M
	b = m.StepsLeft
	arA = m.ExcPending
	if arA != 0 {
		goto a
	}
	if sz == 101 {
		iS = Gf
		goto d3
	}
	if sz != 0 {
		bR = sz
		goto g
	}
	iS = Gf
d3:
	arB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	Gg = 1
	arC = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	m.StepsLeft = b - 1
	Gh = Fn16319(m, arB, Gg, arC+Gg)
	a = m.M
	b = m.StepsLeft
	arD = m.ExcPending
	if arD != 0 {
		goto a
	}
	if Gh != 0 {
		bR = Gh
		goto g
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if Gi != 0 {
		goto xH
	}
xI:
	if iI != 0 {
		goto xJ
	}
xK:
	if cS < dR {
		goto xL
	}
	as0 = base.I32_div_s(cS, dR)
	*(*int32)(unsafe.Add(a, uint32(b4)+28)) = as0 * iS
	GC = 0
	m.StepsLeft = b - 1
	as1 = Fn16324(m, b4, GC, GC)
	a = m.M
	b = m.StepsLeft
	as2 = m.ExcPending
	if as2 != 0 {
		goto a
	}
	sF = as1
xM:
	if sF != 0 {
		bR = sF
		goto g
	}
	as3 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	m.StepsLeft = b - 1
	GD = Fn16326(m, as3, 0)
	a = m.M
	b = m.StepsLeft
	as4 = m.ExcPending
	if as4 != 0 {
		goto a
	}
	if GD != 0 {
		bR = GD
		goto g
	}
	GE = 101
	GF = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	as5 = int32(*(*uint8)(unsafe.Add(a, uint32(GF)+8)))
	if as5 != 1 {
		bR = GE
		goto g
	}
	as6 = *(*int32)(unsafe.Add(a, uint32(GF)+4))
	as7 = *(*int32)(unsafe.Add(a, uint32(b4)+28))
	*(*int32)(unsafe.Add(a, uint32(as6)+48)) = as7
	bR = GE
	goto g
xH:
	m.StepsLeft = b - 1
	Fn16320(m, Gi)
	a = m.M
	b = m.StepsLeft
	arE = m.ExcPending
	if arE != 0 {
		goto a
	}
	goto xI
ao:
	as8 = int32(*(*uint16)(unsafe.Add(a, uint32(dS)+24)))
	as9 = as8 & 65503
	*(*uint16)(unsafe.Add(a, uint32(dS)+24)) = uint16(as9)
	bR = mi
	goto g
xJ:
	di = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(di)+4))
	arF = int32(*(*uint16)(unsafe.Add(a, uint32(dS)+24)))
	arG = arF & 65503
	*(*uint16)(unsafe.Add(a, uint32(dS)+24)) = uint16(arG)
	arH = int32(*(*uint8)(unsafe.Add(a, uint32(di)+9)))
	if arH == 0 {
		goto xN
	}
xO:
	Gj = 0
	m.StepsLeft = b - 1
	Gk = Fn16314(m, di, Gj, Gj)
	a = m.M
	b = m.StepsLeft
	arJ = m.ExcPending
	if arJ != 0 {
		goto a
	}
	if Gk != 0 {
		mi = Gk
		goto ao
	}
xP:
	sA = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+56))
	arK = int32(*(*uint8)(unsafe.Add(a, uint32(sB)+18)))
	if arK == 2 {
		goto xQ
	}
xR:
	arM = int32(*(*uint8)(unsafe.Add(a, uint32(di)+9)))
	if arM == 0 {
		goto xS
	}
xT:
	m.StepsLeft = b - 1
	arO = Fn16314(m, di, 2, 0)
	a = m.M
	b = m.StepsLeft
	arP = m.ExcPending
	if arP != 0 {
		goto a
	}
	sD = arO
xU:
	if sD != 0 {
		mi = sD
		goto ao
	}
	arW = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	sE = arW
d4:
	f9 = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	iT = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	arX = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+28)))
	if arX&4 == 0 {
		goto d5
	}
	arY = *(*int32)(unsafe.Add(a, uint32(iT)+28))
	arZ = *(*int32)(unsafe.Add(a, uint32(f9)+24))
	if uint32(arY) < uint32(arZ) {
		goto d5
	}
	ar0 = *(*int32)(unsafe.Add(a, uint32(iT)+104))
	if ar0 == 0 {
		goto xV
	}
	m.StepsLeft = b - 1
	ar1 = Fn16321(m, f9)
	a = m.M
	b = m.StepsLeft
	ar2 = m.ExcPending
	if ar2 != 0 {
		goto a
	}
	mc = ar1
d6:
	if mc != 0 {
		mi = mc
		goto ao
	}
xV:
	ar9 = 514
	*(*uint16)(unsafe.Add(a, uint32(sB)+18)) = uint16(ar9)
xW:
	asa = int32(*(*uint16)(unsafe.Add(a, uint32(dS)+24)))
	asb = asa & 65503
	*(*uint16)(unsafe.Add(a, uint32(dS)+24)) = uint16(asb)
	goto xK
xN:
	arI = int32(*(*uint8)(unsafe.Add(a, uint32(di)+8)))
	if arI != 0 {
		goto xP
	}
	goto xO
xQ:
	arL = int32(*(*uint8)(unsafe.Add(a, uint32(sB)+19)))
	if arL == 2 {
		goto xW
	}
	goto xR
xX:
	arQ = *(*int32)(unsafe.Add(a, uint32(di)))
	Gl = *(*int32)(unsafe.Add(a, uint32(arQ)+512))
	arR = *(*int32)(unsafe.Add(a, uint32(di)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(arR)))
	arS = *(*int32)(unsafe.Add(a, uint32(sC)+104))
	if Gl <= arS {
		sE = sA
		goto d4
	}
	arT = int32(*(*uint8)(unsafe.Add(a, uint32(sC)+6)))
	if arT == 0 {
		sE = sA
		goto d4
	}
	m.StepsLeft = b - 1
	arU = Fn16316(m, sC, Gl)
	a = m.M
	b = m.StepsLeft
	arV = m.ExcPending
	if arV != 0 {
		goto a
	}
	sD = arU
	goto xU
xS:
	arN = int32(*(*uint8)(unsafe.Add(a, uint32(di)+8)))
	if 1 < uint32(arN) {
		goto xX
	}
	goto xT
d5:
	Gm = *(*int32)(unsafe.Add(a, uint32(iT)+44))
	if Gm != 0 {
		mi = Gm
		goto ao
	}
	ar3 = *(*int32)(unsafe.Add(a, uint32(iT)+156))
	ar4 = *(*int32)(unsafe.Add(a, uint32(iT)+168))
	if uint32(ar4) < uint32(ar3) {
		goto xY
	}
	m.StepsLeft = b - 1
	ar7 = Fn16323(m, f9)
	a = m.M
	b = m.StepsLeft
	ar8 = m.ExcPending
	if ar8 != 0 {
		goto a
	}
	mc = ar7
	goto d6
xY:
	m.StepsLeft = b - 1
	ar5 = Fn16322(m, f9)
	a = m.M
	b = m.StepsLeft
	ar6 = m.ExcPending
	if ar6 != 0 {
		goto a
	}
	mc = ar5
	goto d6
xL:
	yo = base.I64_extend_i32_s(cS)
	ga = *(*int32)(unsafe.Add(a, uint32(b4)+64))
	Gn = base.I32_div_s(dR, cS)
	Go = 1
	Gp = base.I32_div_s(iS+Gn-Go, Gn)
	asc = *(*int32)(unsafe.Add(a, _consts[12]))
	asd = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ase = *(*int32)(unsafe.Add(a, uint32(asd)+4))
	asf = *(*int32)(unsafe.Add(a, uint32(ase)+36))
	asg = base.I32_div_u_s(asc, asf)
	Gq = Gp - base.B2i32(Gp == asg+Go)
	Gr = *(*int32)(unsafe.Add(a, uint32(b4)+28))
	if uint32(Gq) <= uint32(Gr) {
		goto xZ
	}
x0:
	m.StepsLeft = b - 1
	asE = Fn16324(m, b4, 0, 1)
	a = m.M
	b = m.StepsLeft
	asF = m.ExcPending
	if asF != 0 {
		goto a
	}
	iV = asE
x1:
	pt = base.I64_extend_i32_s(iS) * yo
	Gv = base.B2i32(iV == 0)
	if iV != 0 {
		mg = Gv
		mh = iV
		goto bl
	}
	Gw = *(*int32)(unsafe.Add(a, _consts[12]))
	XP = base.I64_extend_i32_s(dR + Gw)
	if pt < XP {
		goto x2
	}
	yp = XP
x3:
	XQ = base.I64_extend_i32_s(cS + Gw)
	if yp <= XQ {
		mg = Gv
		mh = iV
		goto bl
	}
	pu = XQ
x4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gx = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = Gx
	aZh = base.I64_div_s(pu, yo)
	asG = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	m.StepsLeft = b - 1
	Gy = m.T0[asG].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, base.I32_wrap_i64(aZh)+1, bc+8, Gx)
	a = m.M
	b = m.StepsLeft
	asH = m.ExcPending
	if asH != 0 {
		goto a
	}
	if Gy == 0 {
		goto x5
	}
	iW = Gy
x6:
	gd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if gd == 0 {
		goto d7
	}
	asO = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+28)))
	if asO&32 != 0 {
		goto x7
	}
	m.StepsLeft = b - 1
	Fn16289(m, gd)
	a = m.M
	b = m.StepsLeft
	asR = m.ExcPending
	if asR != 0 {
		goto a
	}
d7:
	Gz = base.B2i32(iW == 0)
	if iW != 0 {
		mg = Gz
		mh = iW
		goto bl
	}
	XR = pu + yo
	if XR < yp {
		pu = XR
		goto x4
	}
	mg = Gz
	mh = iW
bl:
	if mg == 0 {
		bR = mh
		goto g
	}
	asS = *(*int32)(unsafe.Add(a, uint32(ga)))
	asT = *(*int32)(unsafe.Add(a, uint32(asS)+24))
	m.StepsLeft = b - 1
	GA = m.T0[asT].(func(*base.Module, int32, int32) int32)(m, ga, bc+8)
	a = m.M
	b = m.StepsLeft
	asU = m.ExcPending
	if asU != 0 {
		goto a
	}
	if GA != 0 {
		bR = GA
		goto g
	}
	aZi = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	if pt < aZi {
		goto x8
	}
x9:
	m.StepsLeft = b - 1
	asY = Fn16325(m, b4, 0)
	a = m.M
	b = m.StepsLeft
	asZ = m.ExcPending
	if asZ != 0 {
		goto a
	}
	sF = asY
	goto xM
xZ:
	md = Gq
ya:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ash = *(*int32)(unsafe.Add(a, _consts[12]))
	asi = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	asj = *(*int32)(unsafe.Add(a, uint32(asi)+4))
	ask = *(*int32)(unsafe.Add(a, uint32(asj)+36))
	asl = base.I32_div_u_s(ash, ask)
	if md == asl+1 {
		eZ = 0
		goto ap
	}
	asm = *(*int32)(unsafe.Add(a, uint32(b4)+220))
	m.StepsLeft = b - 1
	Gs = m.T0[asm].(func(*base.Module, int32, int32, int32, int32) int32)(m, b4, md, bc+8, 0)
	a = m.M
	b = m.StepsLeft
	asn = m.ExcPending
	if asn != 0 {
		goto a
	}
	if Gs != 0 {
		eZ = Gs
		goto ap
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(gb)+20))
	aso = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+28)))
	if aso&4 == 0 {
		goto d8
	}
	asp = *(*int32)(unsafe.Add(a, uint32(iU)+28))
	asq = *(*int32)(unsafe.Add(a, uint32(gb)+24))
	if uint32(asp) < uint32(asq) {
		goto d8
	}
	asr = *(*int32)(unsafe.Add(a, uint32(iU)+104))
	if asr == 0 {
		goto yb
	}
	m.StepsLeft = b - 1
	ass = Fn16321(m, gb)
	a = m.M
	b = m.StepsLeft
	ast = m.ExcPending
	if ast != 0 {
		goto a
	}
	eY = ass
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if gc == 0 {
		eZ = eY
		goto ap
	}
	asA = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+28)))
	if asA&32 != 0 {
		goto yc
	}
	m.StepsLeft = b - 1
	Fn16289(m, gc)
	a = m.M
	b = m.StepsLeft
	asD = m.ExcPending
	if asD != 0 {
		goto a
	}
	eZ = eY
ap:
	if eZ == 0 {
		goto yd
	}
ye:
	if eZ != 0 {
		iV = eZ
		goto x1
	}
	goto x0
d8:
	Gt = *(*int32)(unsafe.Add(a, uint32(iU)+44))
	if Gt != 0 {
		eY = Gt
		goto aq
	}
	asu = *(*int32)(unsafe.Add(a, uint32(iU)+156))
	asv = *(*int32)(unsafe.Add(a, uint32(iU)+168))
	if uint32(asv) < uint32(asu) {
		goto yf
	}
	m.StepsLeft = b - 1
	asy = Fn16323(m, gb)
	a = m.M
	b = m.StepsLeft
	asz = m.ExcPending
	if asz != 0 {
		goto a
	}
	eY = asy
	goto aq
yb:
	eY = 0
	goto aq
yf:
	m.StepsLeft = b - 1
	asw = Fn16322(m, gb)
	a = m.M
	b = m.StepsLeft
	asx = m.ExcPending
	if asx != 0 {
		goto a
	}
	eY = asw
	goto aq
yc:
	me = *(*int32)(unsafe.Add(a, uint32(gc)+20))
	asB = *(*int32)(unsafe.Add(a, uint32(me)+144))
	*(*int32)(unsafe.Add(a, uint32(me)+144)) = gc
	*(*int32)(unsafe.Add(a, uint32(gc)+16)) = asB
	asC = *(*int32)(unsafe.Add(a, uint32(me)+128))
	*(*int32)(unsafe.Add(a, uint32(me)+128)) = asC - 1
	eZ = eY
	goto ap
yd:
	Gu = md + 1
	if uint32(Gu) <= uint32(Gr) {
		md = Gu
		goto ya
	}
	goto ye
x2:
	yp = pt
	goto x3
x5:
	asI = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	asJ = *(*int32)(unsafe.Add(a, uint32(asI)+4))
	asK = *(*int32)(unsafe.Add(a, uint32(ga)))
	asL = *(*int32)(unsafe.Add(a, uint32(asK)+12))
	m.StepsLeft = b - 1
	asM = m.T0[asL].(func(*base.Module, int32, int32, int32, int64) int32)(m, ga, asJ, cS, pu)
	a = m.M
	b = m.StepsLeft
	asN = m.ExcPending
	if asN != 0 {
		goto a
	}
	iW = asM
	goto x6
x7:
	mf = *(*int32)(unsafe.Add(a, uint32(gd)+20))
	asP = *(*int32)(unsafe.Add(a, uint32(mf)+144))
	*(*int32)(unsafe.Add(a, uint32(mf)+144)) = gd
	*(*int32)(unsafe.Add(a, uint32(gd)+16)) = asP
	asQ = *(*int32)(unsafe.Add(a, uint32(mf)+128))
	*(*int32)(unsafe.Add(a, uint32(mf)+128)) = asQ - 1
	goto d7
x8:
	asV = *(*int32)(unsafe.Add(a, uint32(ga)))
	asW = *(*int32)(unsafe.Add(a, uint32(asV)+16))
	m.StepsLeft = b - 1
	GB = m.T0[asW].(func(*base.Module, int32, int64) int32)(m, ga, pt)
	a = m.M
	b = m.StepsLeft
	asX = m.ExcPending
	if asX != 0 {
		goto a
	}
	if GB != 0 {
		bR = GB
		goto g
	}
	goto x9
xb:
	ata = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	m.StepsLeft = b - 1
	atb = Fn16327(m, ata, 0)
	a = m.M
	b = m.StepsLeft
	atc = m.ExcPending
	if atc != 0 {
		goto a
	}
	atd = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	m.StepsLeft = b - 1
	ate = Fn16326(m, atd, 0)
	a = m.M
	b = m.StepsLeft
	atf = m.ExcPending
	if atf != 0 {
		goto a
	}
	goto xc
xd:
	GG = 7
	goto xe
pU:
	mE = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	GI = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	atg = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(GI)+4)) = atg
	ath = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	GJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if GJ != 0 {
		goto yg
	}
yh:
	atj = *(*int32)(unsafe.Add(a, uint32(bL)+44))
	if atj != 0 {
		goto yi
	}
yj:
	GL = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if GL != 0 {
		goto yk
	}
	e0 = GJ
yl:
	GN = *(*int32)(unsafe.Add(a, uint32(bL)+32))
	if GN != 101 {
		goto ym
	}
	iZ = 0
yn:
	if e0 == 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(e0)+64)) = iZ
	if iZ == 0 {
		goto yo
	}
yp:
	m.StepsLeft = b - 1
	Fn16303(m, e0, iZ)
	a = m.M
	b = m.StepsLeft
	atp = m.ExcPending
	if atp != 0 {
		goto a
	}
	atq = *(*int32)(unsafe.Add(a, uint32(bL)))
	GO = atq
yq:
	m.StepsLeft = b - 1
	Fn16307(m, GO)
	a = m.M
	b = m.StepsLeft
	atr = m.ExcPending
	if atr != 0 {
		goto a
	}
	ats = *(*int32)(unsafe.Add(a, uint32(bL)))
	if ats == 0 {
		goto d9
	}
	att = *(*int32)(unsafe.Add(a, _consts[13]))
	if att != 0 {
		goto yr
	}
ys:
	atB = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[atB].(func(*base.Module, int32))(m, bL)
	a = m.M
	b = m.StepsLeft
	atC = m.ExcPending
	if atC != 0 {
		goto a
	}
d9:
	m.StepsLeft = b - 1
	Fn16307(m, ath)
	a = m.M
	b = m.StepsLeft
	atD = m.ExcPending
	if atD != 0 {
		goto a
	}
	mF = iZ
	goto pV
yg:
	ati = *(*int32)(unsafe.Add(a, uint32(mE)+16))
	*(*int32)(unsafe.Add(a, uint32(mE)+16)) = ati - 1
	goto yh
yi:
	atk = *(*int32)(unsafe.Add(a, uint32(GI)))
	sG = atk + 96
yt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GK = *(*int32)(unsafe.Add(a, uint32(sG)))
	if GK != bL {
		sG = GK + 48
		goto yt
	}
	atl = *(*int32)(unsafe.Add(a, uint32(bL)+48))
	*(*int32)(unsafe.Add(a, uint32(sG))) = atl
	goto yj
yk:
	GM = 0
	m.StepsLeft = b - 1
	Fn16343(m, GL, GM, GM)
	a = m.M
	b = m.StepsLeft
	atm = m.ExcPending
	if atm != 0 {
		goto a
	}
	atn = *(*int32)(unsafe.Add(a, uint32(bL)))
	e0 = atn
	goto yl
ym:
	iZ = GN
	goto yn
yu:
	*(*int32)(unsafe.Add(a, uint32(e0)+68)) = -1
	GO = e0
	goto yq
yo:
	ato = *(*int32)(unsafe.Add(a, uint32(e0)+296))
	if ato == 0 {
		goto yu
	}
	goto yp
yr:
	atu = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	atv = m.T0[atu].(func(*base.Module, int32) int32)(m, bL)
	a = m.M
	b = m.StepsLeft
	atw = m.ExcPending
	if atw != 0 {
		goto a
	}
	atx = 13710252
	aty = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aty - atv
	atz = 13710288
	atA = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = atA - 1
	goto ys
pW:
	GP = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	atE = int32(*(*uint16)(unsafe.Add(a, uint32(GP)+24)))
	atF = atE & 65533
	*(*uint16)(unsafe.Add(a, uint32(GP)+24)) = uint16(atF)
	ge = mj
	i1 = 0
	gf = mk
	gg = ml
	gh = mm
	gi = mn
	gj = mo
	dj = iX
	gk = mp
	gl = mq
	dT = mr
	gm = ms
	mG = iY
	gn = mt
	gp = mu
	gq = mv
	gr = mw
	gs = mx
	gt = my
	gu = mz
	gv = mA
	gw = mB
	gx = mC
	gy = mD
	hC = pv
	hD = pw
	hE = px
	hF = py
	hG = pz
	goto aY
pX:
	sH = GQ
yv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(sH)+20)) = 1
	GR = *(*int32)(unsafe.Add(a, uint32(sH)+48))
	if GR != 0 {
		sH = GR
		goto yv
	}
	goto pY
pZ:
	atP = int32(*(*uint8)(unsafe.Add(a, uint32(sI)+18)))
	if atP != 0 {
		goto yw
	}
	GT = 1
yx:
	mH = GT
	goto p0
yw:
	GT = 2
	goto yx
p1:
	atS = int32(*(*uint8)(unsafe.Add(a, uint32(i2)+17)))
	if atS != base.B2i32(mH != 0) {
		goto p3
	}
	goto p2
p4:
	GX = GV
	goto p5
p6:
	sJ = G2
	goto p7
p8:
	at7 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	Fn16348(m, at7)
	a = m.M
	b = m.StepsLeft
	at8 = m.ExcPending
	if at8 != 0 {
		goto a
	}
	G4 = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = G4
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = G4
	goto p9
oZ:
	m.StepsLeft = b - 1
	Fn16563(m, dk)
	a = m.M
	b = m.StepsLeft
	aud = m.ExcPending
	if aud != 0 {
		goto a
	}
	goto o0
o1:
	G5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G5 == -1 {
		goto yy
	}
	sK = G5
yz:
	auk = *(*int32)(unsafe.Add(a, uint32(aC)+68))
	aul = *(*int32)(unsafe.Add(a, uint32(auk)))
	if aul == 0 {
		sL = sK
		goto cO
	}
	aZj = *(*int64)(unsafe.Add(a, uint32(aC)+80))
	if aZj <= 0 {
		sL = sK
		goto cO
	}
	goto o2
yy:
	sK = i9
	goto yz
o3:
	gA = i9
	goto o4
cP:
	if i9 == gA {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(aC)+5)) = uint8(gA)
	G6 = 1
	if gA&G6|base.B2i32(i9&5 != G6) != 0 {
		goto ea
	}
	auo = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if auo != 0 {
		goto ea
	}
	sM = *(*int32)(unsafe.Add(a, uint32(aC)+68))
	G7 = *(*int32)(unsafe.Add(a, uint32(sM)))
	if G7 != 0 {
		goto yA
	}
yB:
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+18)))
	if 2 <= uint32(G8) {
		goto yC
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if mU == 0 {
		goto yD
	}
	if mU != 1 {
		goto ar
	}
	sN = G8
yE:
	Hb = sN & 255
	if base.B2i32(5 < uint32(Hb))|base.B2i32(int32(1)<<(uint(Hb)%32)&35 == 0) != 0 {
		goto ar
	}
	auz = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+13)))
	if auz != 0 {
		goto yF
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	auA = *(*int32)(unsafe.Add(a, uint32(Hc)))
	auB = *(*int32)(unsafe.Add(a, uint32(auA)+28))
	m.StepsLeft = b - 1
	auC = m.T0[auB].(func(*base.Module, int32, int32) int32)(m, Hc, 2)
	a = m.M
	b = m.StepsLeft
	auD = m.ExcPending
	if auD != 0 {
		goto a
	}
	if auC != 0 {
		goto eb
	}
	auE = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+18)))
	Hd = auE
yG:
	if Hd&255 == 5 {
		goto ar
	}
	auF = 2
	*(*uint8)(unsafe.Add(a, uint32(aC)+18)) = uint8(auF)
ar:
	He = *(*int32)(unsafe.Add(a, uint32(aC)))
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+28))
	if Hf != 0 {
		goto yH
	}
yI:
	if mU != 1 {
		goto eb
	}
	Hg = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)))
	if Hh == 0 {
		goto ec
	}
	auJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+13)))
	if auJ == 0 {
		goto yJ
	}
yK:
	auN = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+18)))
	if auN == 5 {
		goto ec
	}
	auO = 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+18)) = uint8(auO)
ec:
	auP = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aC)+19)) = uint8(auP)
	goto o
ea:
	switch gA - 2 {
	case 0, 2:
		goto yL
	default:
		goto o
	}
yA:
	aup = *(*int32)(unsafe.Add(a, uint32(G7)+4))
	m.StepsLeft = b - 1
	auq = m.T0[aup].(func(*base.Module, int32) int32)(m, sM)
	a = m.M
	b = m.StepsLeft
	aur = m.ExcPending
	if aur != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(sM))) = 0
	goto yB
yC:
	G9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)+28))
	if Ha == 0 {
		goto o
	}
	aus = *(*int32)(unsafe.Add(a, uint32(aC)+188))
	m.StepsLeft = b - 1
	aut = m.T0[Ha].(func(*base.Module, int32, int32, int32) int32)(m, G9, aus, 0)
	a = m.M
	b = m.StepsLeft
	auu = m.ExcPending
	if auu != 0 {
		goto a
	}
	goto o
ed:
	m.StepsLeft = b - 1
	Fn16507(m, aC)
	a = m.M
	b = m.StepsLeft
	auQ = m.ExcPending
	if auQ != 0 {
		goto a
	}
	goto o
eb:
	if mU != 0 {
		goto o
	}
	goto ed
yM:
	if auv != 0 {
		goto ed
	}
	goto ar
yD:
	m.StepsLeft = b - 1
	auv = Fn16502(m, aC)
	a = m.M
	b = m.StepsLeft
	auw = m.ExcPending
	if auw != 0 {
		goto a
	}
	aux = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if aux != 1 {
		goto yM
	}
	auy = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+18)))
	sN = auy
	goto yE
yF:
	Hd = sN
	goto yG
yH:
	auG = *(*int32)(unsafe.Add(a, uint32(aC)+188))
	m.StepsLeft = b - 1
	auH = m.T0[Hf].(func(*base.Module, int32, int32, int32) int32)(m, He, auG, 0)
	a = m.M
	b = m.StepsLeft
	auI = m.ExcPending
	if auI != 0 {
		goto a
	}
	goto yI
yJ:
	auK = *(*int32)(unsafe.Add(a, uint32(Hh)+32))
	m.StepsLeft = b - 1
	auL = m.T0[auK].(func(*base.Module, int32, int32) int32)(m, Hg, 1)
	a = m.M
	b = m.StepsLeft
	auM = m.ExcPending
	if auM != 0 {
		goto a
	}
	goto yK
yL:
	sO = *(*int32)(unsafe.Add(a, uint32(aC)+68))
	Hi = *(*int32)(unsafe.Add(a, uint32(sO)))
	if Hi == 0 {
		goto o
	}
	auR = *(*int32)(unsafe.Add(a, uint32(Hi)+4))
	m.StepsLeft = b - 1
	auS = m.T0[auR].(func(*base.Module, int32) int32)(m, sO)
	a = m.M
	b = m.StepsLeft
	auT = m.ExcPending
	if auT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(sO))) = 0
	goto o
o5:
	Hk = 0
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = Hk
	Hm = Hk
	goto o6
o7:
	m.StepsLeft = b - 1
	auW = Fn16365(m, dk, l)
	a = m.M
	b = m.StepsLeft
	auX = m.ExcPending
	if auX != 0 {
		goto a
	}
	goto o8
oV:
	Hp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	XS = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = XS
	*(*int64)(unsafe.Add(a, uint32(q))) = XS
	mW = k + Ho*40
	au0 = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+17)))
	if au0&144 != 0 {
		goto yN
	}
	au2 = 1
	*(*uint16)(unsafe.Add(a, uint32(mW)+16)) = uint16(au2)
yO:
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = mV
	au3 = *(*int32)(unsafe.Add(a, uint32(mV)+20))
	au4 = int32(*(*uint8)(unsafe.Add(a, uint32(au3)+80)))
	*(*uint8)(unsafe.Add(a, uint32(c)+552)) = uint8(au4)
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = mW
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = Hp
	au5 = *(*int32)(unsafe.Add(a, uint32(Hp)+24))
	m.StepsLeft = b - 1
	m.T0[au5].(func(*base.Module, int32))(m, c+528)
	a = m.M
	b = m.StepsLeft
	au6 = m.ExcPending
	if au6 != 0 {
		goto a
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(c)+548))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Hq
	au7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = k + au7*40
	Hs = Hq
	goto oW
yN:
	m.StepsLeft = b - 1
	Fn16300(m, mW)
	a = m.M
	b = m.StepsLeft
	au1 = m.ExcPending
	if au1 != 0 {
		goto a
	}
	goto yO
oX:
	sP = 0
	if cT == sP {
		mX = sP
		goto bm
	}
	Ht = int32(*(*uint16)(unsafe.Add(a, uint32(cT)+16)))
	Hu = 514
	if Ht&Hu != Hu {
		goto ee
	}
	ava = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+18)))
	if ava != 1 {
		goto ee
	}
	avb = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	mX = avb
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = mX
	m.StepsLeft = b - 1
	Fn16297(m, f, 8515931, c+432)
	a = m.M
	b = m.StepsLeft
	ave = m.ExcPending
	if ave != 0 {
		goto a
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
ee:
	if Ht&1 != 0 {
		mX = sP
		goto bm
	}
	m.StepsLeft = b - 1
	avc = Fn16251(m, cT, 1)
	a = m.M
	b = m.StepsLeft
	avd = m.ExcPending
	if avd != 0 {
		goto a
	}
	mX = avc
	goto bm
oY:
	*(*uint8)(unsafe.Add(a, uint32(cT)+18)) = uint8(l)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
oG:
	avq = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+26)))
	m2 = avq
	goto aW
oH:
	m2 = 0
	goto aW
oI:
	m1 = dl
	goto oK
oM:
	HG = HF
	goto oN
oO:
	sU = 0
	ja = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ja == sU {
		m3 = sU
		goto bn
	}
	HI = int32(*(*uint16)(unsafe.Add(a, uint32(ja)+16)))
	HJ = 514
	if HI&HJ != HJ {
		goto ef
	}
	avw = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+18)))
	if avw != 1 {
		goto ef
	}
	avx = *(*int32)(unsafe.Add(a, uint32(ja)+8))
	m3 = avx
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = m3
	m.StepsLeft = b - 1
	Fn16297(m, f, 8515931, c+416)
	a = m.M
	b = m.StepsLeft
	avA = m.ExcPending
	if avA != 0 {
		goto a
	}
	avB = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = avB
	goto oP
ef:
	if HI&1 != 0 {
		m3 = sU
		goto bn
	}
	m.StepsLeft = b - 1
	avy = Fn16251(m, ja, 1)
	a = m.M
	b = m.StepsLeft
	avz = m.ExcPending
	if avz != 0 {
		goto a
	}
	m3 = avy
	goto bn
oQ:
	HK = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if HK == 0 {
		goto eg
	}
	m4 = k + HK*40
	avD = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+17)))
	if avD&144 != 0 {
		goto yP
	}
	avF = 4
	*(*uint16)(unsafe.Add(a, uint32(m4)+16)) = uint16(avF)
	*(*int64)(unsafe.Add(a, uint32(m4))) = 1
eg:
	avG = 0
	*(*uint8)(unsafe.Add(a, uint32(a5)+25)) = uint8(avG)
	goto oR
yP:
	m.StepsLeft = b - 1
	Fn16298(m, m4, 1)
	a = m.M
	b = m.StepsLeft
	avE = m.ExcPending
	if avE != 0 {
		goto a
	}
	goto eg
oS:
	avI = *(*int32)(unsafe.Add(a, uint32(m5)+24))
	if avI == 0 {
		HL = m5
		goto oU
	}
	goto oT
oz:
	m.StepsLeft = b - 1
	Fn16563(m, jb)
	a = m.M
	b = m.StepsLeft
	avU = m.ExcPending
	if avU != 0 {
		goto a
	}
	goto oA
oB:
	*(*int64)(unsafe.Add(a, uint32(jb))) = -1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
oC:
	XW = ys
	goto oD
oE:
	XX = -1
	goto oF
ot:
	sV = HR
yQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HS = *(*int32)(unsafe.Add(a, uint32(sV)+4))
	if HS != 0 {
		sV = HS
		goto yQ
	}
	avX = *(*int32)(unsafe.Add(a, uint32(sV)+12))
	HT = avX
	goto ou
ov:
	aZl = *(*int64)(unsafe.Add(a, uint32(cf)))
	e1 = dm
	fD = aZl
	goto C
ow:
	zl = *(*float64)(unsafe.Add(a, uint32(cf)))
	if base.F64_lt(zl, float64(-9.223372036854775e+18)) != 0 {
		goto yR
	}
	if base.F64_gt(zl, float64(9.223372036854775e+18)) != 0 {
		goto yS
	}
	e1 = dm
	fD = base.I64_trunc_sat_f64_s(zl)
	goto C
yR:
	e1 = dm
	fD = int64(-9223372036854775807 - 1)
	goto C
yS:
	e1 = dm
	fD = 9223372036854775807
	goto C
ox:
	aZn = *(*int64)(unsafe.Add(a, uint32(cg)))
	gD = dn
	eu = aZn
	goto V
oy:
	zm = *(*float64)(unsafe.Add(a, uint32(cg)))
	if base.F64_lt(zm, float64(-9.223372036854775e+18)) != 0 {
		goto yT
	}
	if base.F64_gt(zm, float64(9.223372036854775e+18)) != 0 {
		gD = dn
		eu = 9223372036854775807
		goto V
	}
	gD = dn
	eu = base.I64_trunc_sat_f64_s(zm)
	goto V
yT:
	*(*int64)(unsafe.Add(a, uint32(cg))) = int64(-9223372036854775807 - 1)
	av8 = dn&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(cg)+16)) = uint16(av8)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
os:
	aZq = *(*int64)(unsafe.Add(a, uint32(e)+520))
	if aZq != 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aZr = *(*int64)(unsafe.Add(a, uint32(e)+528))
	if aZr == 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
oq:
	aZu = *(*int64)(unsafe.Add(a, uint32(e)+520))
	aZv = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	*(*int64)(unsafe.Add(a, uint32(e)+520)) = aZu + aZv
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
or:
	aZw = *(*int64)(unsafe.Add(a, uint32(e)+528))
	*(*int64)(unsafe.Add(a, uint32(e)+528)) = aZw + X1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
on:
	m.StepsLeft = b - 1
	Fn16563(m, cU)
	a = m.M
	b = m.StepsLeft
	awn = m.ExcPending
	if awn != 0 {
		goto a
	}
	awo = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+17)))
	HW = base.B2i32(awo&144 == 0)
	goto oo
op:
	m.StepsLeft = b - 1
	Fn16564(m, cU, je, 16384)
	a = m.M
	b = m.StepsLeft
	awv = m.ExcPending
	if awv != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
om:
	do = k + awA*40
	awG = int32(*(*uint8)(unsafe.Add(a, uint32(do)+16)))
	if awG&16 == 0 {
		goto yU
	}
	awW = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	awX = int32(*(*uint16)(unsafe.Add(a, uint32(s2)+64)))
	awY = *(*int32)(unsafe.Add(a, uint32(s2)+60))
	m7 = awX
	cC = s2
	jg = awY
	m8 = awW
bo:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = jg
	awZ = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = cC
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = awZ
	aZC = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(cC)+32)) = aZC
	aZD = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(cC)+72)) = aZD
	aw0 = *(*int32)(unsafe.Add(a, uint32(f)+232))
	*(*int32)(unsafe.Add(a, uint32(f)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(cC)+40)) = aw0
	s3 = cC + 88
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = s3
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = m7 & 65535
	aw1 = *(*int32)(unsafe.Add(a, uint32(f)+216))
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = aw1 + 1
	aw2 = *(*int32)(unsafe.Add(a, uint32(f)))
	aZE = *(*int64)(unsafe.Add(a, uint32(aw2)+104))
	*(*int64)(unsafe.Add(a, uint32(cC)+80)) = aZE
	H9 = s3 + jg*40
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = H9
	Ia = H9 + m8<<2
	*(*int32)(unsafe.Add(a, uint32(cC)+20)) = Ia
	aw3 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	Ib = base.I32_div_s(aw3+7, int32(8))
	if Ib != 0 {
		goto yV
	}
yW:
	s4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = s4
	aw4 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = aw4
	ca = s4 - 20
	cI = s3
	cb = s4
	goto i
yU:
	sY = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	awH = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	jf = base.B2i32(sY == 0) + (sY + awH)
	sZ = jf * 40
	aZA = int64(*(*int32)(unsafe.Add(a, uint32(cV)+4)))
	aZB = base.I64_div_s(aZA+7, int64(8))
	X2 = base.I64_extend_i32_u(sY<<2+sZ+88) + aZB
	m.StepsLeft = b - 1
	a6 = Fn16258(m, e, X2)
	a = m.M
	b = m.StepsLeft
	awI = m.ExcPending
	if awI != 0 {
		goto a
	}
	if a6 == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	s0 = base.I32_wrap_i64(X2)
	if s0 != 0 {
		goto yX
	}
yY:
	awJ = int32(*(*uint8)(unsafe.Add(a, uint32(do)+17)))
	if awJ&144 == 0 {
		goto yZ
	}
y0:
	m.StepsLeft = b - 1
	Fn16353(m, do)
	a = m.M
	b = m.StepsLeft
	awL = m.ExcPending
	if awL != 0 {
		goto a
	}
y1:
	*(*int32)(unsafe.Add(a, uint32(do)+36)) = 10719
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = s0
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = a6
	awM = 4112
	*(*uint16)(unsafe.Add(a, uint32(do)+16)) = uint16(awM)
	*(*int32)(unsafe.Add(a, uint32(a6)+60)) = jf
	*(*int32)(unsafe.Add(a, uint32(a6))) = f
	e2 = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = e2
	awN = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = awN
	awO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(a6)+56)) = awO
	awP = *(*int32)(unsafe.Add(a, uint32(f)+96))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = awP
	awQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(a6)+44)) = awQ
	awR = *(*int32)(unsafe.Add(a, uint32(f)+104))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = awR
	awS = base.I32_div_s(d-g, int32(20))
	*(*int32)(unsafe.Add(a, uint32(a6)+48)) = awS
	awT = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(a6)+52)) = awT
	awU = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = awU
	if jf == 0 {
		goto y2
	}
	s1 = a6 + 88
	H0 = 40
	H1 = sZ - H0
	H2 = base.I32_div_u_s(H1, H0)
	H3 = 7
	if H2&H3 != H3 {
		goto y3
	}
	H7 = s1
y4:
	if uint32(H1) < 280 {
		goto y5
	}
	a7 = H7
y6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a7+300))) = e
	dU = 0
	*(*uint16)(unsafe.Add(a, uint32(a7+296))) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(a7+260))) = e
	*(*uint16)(unsafe.Add(a, uint32(a7+256))) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(a7+220))) = e
	*(*uint16)(unsafe.Add(a, uint32(a7+216))) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(a7+180))) = e
	*(*uint16)(unsafe.Add(a, uint32(a7+176))) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(a7+140))) = e
	*(*uint16)(unsafe.Add(a, uint32(a7+136))) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(a7+100))) = e
	*(*uint16)(unsafe.Add(a, uint32(a7+96))) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(a7+60))) = e
	*(*uint16)(unsafe.Add(a, uint32(a7+56))) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(a7+20))) = e
	*(*uint16)(unsafe.Add(a, uint32(a7+16))) = uint16(dU)
	H8 = a7 + 320
	if H8 != sZ+s1 {
		a7 = H8
		goto y6
	}
	m7 = e2
	cC = a6
	jg = jf
	m8 = e2
	goto bo
yX:
	base.MemoryFill(m, a6, int32(0), s0)
	goto yY
yZ:
	awK = *(*int32)(unsafe.Add(a, uint32(do)+24))
	if awK == 0 {
		goto y1
	}
	goto y0
y2:
	m7 = e2
	cC = a6
	jg = 0
	m8 = e2
	goto bo
y3:
	m6 = s1
	H4 = (H2 + 1) & 7
y7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(m6+20))) = e
	awV = 0
	*(*uint16)(unsafe.Add(a, uint32(m6+16))) = uint16(awV)
	H5 = m6 + 40
	H6 = H4 - 1
	if H6 != 0 {
		m6 = H5
		H4 = H6
		goto y7
	}
	H7 = H5
	goto y4
y5:
	m7 = e2
	cC = a6
	jg = jf
	m8 = e2
	goto bo
yV:
	base.MemoryFill(m, Ia, int32(0), Ib)
	goto yW
oh:
	m.StepsLeft = b - 1
	aw9 = Fn16574(m, na)
	a = m.M
	b = m.StepsLeft
	axa = m.ExcPending
	if axa != 0 {
		goto a
	}
	if aw9 != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	goto oi
oj:
	a8 = *(*int32)(unsafe.Add(a, uint32(na)+8))
	X3 = *(*int64)(unsafe.Add(a, uint32(Ic)))
	axb = m.G0
	b6 = axb - 32
	m.G0 = b6
	axc = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if axc != m9 {
		goto y8
	}
y9:
	tv = 0
	I7 = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if I7 == tv {
		ty = tv
		goto eh
	}
	tw = I7
za:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(tw)+12))
	if I8 != 0 {
		goto zb
	}
zc:
	Jb = *(*int32)(unsafe.Add(a, uint32(tw)+8))
	if Jb != 0 {
		tw = Jb
		goto za
	}
	ty = tv
eh:
	m.G0 = b6 + 32
	if ty != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	if m9 < 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	goto ok
y8:
	nb = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if nb != 0 {
		goto zd
	}
ze:
	*(*int32)(unsafe.Add(a, uint32(a8)+28)) = m9
	goto y9
zd:
	Id = a8 + 20
	axd = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+26)))
	if axd&1 == 0 {
		goto zf
	}
	tg = nb
zg:
	ID = *(*int32)(unsafe.Add(a, uint32(Id)))
	if ID != 0 {
		goto zh
	}
	jj = tg
	nl = Id
zi:
	IW = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+24)))
	if IW == 0 {
		goto zj
	}
	nm = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = nm + 16
	axu = IW - 1
	*(*uint16)(unsafe.Add(a, uint32(a8)+24)) = uint16(axu)
	*(*int32)(unsafe.Add(a, uint32(nl))) = nm
	if nm == 0 {
		goto as
	}
	nn = nm
zk:
	I0 = 0
	*(*int32)(unsafe.Add(a, uint32(nn)+8)) = I0
	Ya = 0
	*(*int64)(unsafe.Add(a, uint32(nn))) = Ya
	I1 = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	*(*int64)(unsafe.Add(a, uint32(jj)+8)) = Ya
	if I1 == I0 {
		goto zl
	}
	ts = jj
	tt = I1
	tu = 1
	I2 = ts
	gL = tt
	no = tu
zm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gL)+12)) = I2
	axz = *(*int32)(unsafe.Add(a, uint32(gL)+8))
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = axz
	gM = b6 + 16
	np = *(*int32)(unsafe.Add(a, uint32(gM)))
	if np == 0 {
		goto zn
	}
	if 2 <= no {
		goto zo
	}
	axC = *(*int32)(unsafe.Add(a, uint32(np)+8))
	*(*int32)(unsafe.Add(a, uint32(gM))) = axC
	*(*int64)(unsafe.Add(a, uint32(np)+8)) = 0
	nq = np
bp:
	*(*int32)(unsafe.Add(a, uint32(gL)+8)) = nq
	I5 = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if I5 != 0 {
		ts = gL
		tt = I5
		tu = no + 1
		I2 = ts
		gL = tt
		no = tu
		goto zm
	}
	I6 = gL
zp:
	*(*int32)(unsafe.Add(a, uint32(nn)+12)) = I6
as:
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 0
	axD = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+26)))
	axE = axD | 1
	*(*uint16)(unsafe.Add(a, uint32(a8)+26)) = uint16(axE)
	goto ze
zf:
	s5 = 0
	axe = m.G0
	ch = axe - 176
	m.G0 = ch
	base.MemoryFill(m, ch, s5, int32(160))
	if nb != 0 {
		goto zq
	}
	Iv = s5
zr:
	nd = Iv
	tb = 1
zs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = *(*int32)(unsafe.Add(a, uint32(ch+tb<<2)))
	if tc == 0 {
		nf = nd
		goto ei
	}
	if nd == 0 {
		goto zt
	}
	Iw = tc
	gF = nd
	Ix = ch + 160
zu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X6 = *(*int64)(unsafe.Add(a, uint32(gF)))
	td = Iw
	te = Ix
	dW = td
	ne = te
zv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X7 = *(*int64)(unsafe.Add(a, uint32(dW)))
	if X6 <= X7 {
		goto zw
	}
	*(*int32)(unsafe.Add(a, uint32(ne)+8)) = dW
	Iz = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	if Iz != 0 {
		td = Iz
		te = dW
		dW = td
		ne = te
		goto zv
	}
	IA = gF
	IB = dW
zx:
	*(*int32)(unsafe.Add(a, uint32(IB)+8)) = IA
	axf = *(*int32)(unsafe.Add(a, uint32(ch)+168))
	nf = axf
ei:
	IC = tb + 1
	if IC != 40 {
		nd = nf
		tb = IC
		goto zs
	}
	m.G0 = ch + 176
	tg = nf
	goto zg
zq:
	jh = nb
	s6 = s5
zy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	If = 0
	*(*int32)(unsafe.Add(a, uint32(jh)+8)) = If
	if s6 == If {
		goto zz
	}
	Ig = jh
	Ih = s6
	s7 = 0
zA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ii = Ig
	gE = Ih
	Ij = ch + 160
zB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X4 = *(*int64)(unsafe.Add(a, uint32(gE)))
	s8 = Ii
	s9 = Ij
	dV = s8
	nc = s9
zC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X5 = *(*int64)(unsafe.Add(a, uint32(dV)))
	if X4 <= X5 {
		goto zD
	}
	*(*int32)(unsafe.Add(a, uint32(nc)+8)) = dV
	Il = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	if Il != 0 {
		s8 = Il
		s9 = dV
		dV = s8
		nc = s9
		goto zC
	}
	Im = gE
	In = dV
zE:
	*(*int32)(unsafe.Add(a, uint32(In)+8)) = Im
	Io = *(*int32)(unsafe.Add(a, uint32(ch)+168))
	*(*int32)(unsafe.Add(a, uint32(ch+s7<<2))) = 0
	Ip = s7 + 1
	Iq = ch + Ip<<2
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)))
	if Ir != 0 {
		Ig = Io
		Ih = Ir
		s7 = Ip
		goto zA
	}
	Is = Io
	It = Iq
zF:
	*(*int32)(unsafe.Add(a, uint32(It))) = Is
	Iu = *(*int32)(unsafe.Add(a, uint32(ch)))
	if Ie != 0 {
		jh = Ie
		s6 = Iu
		goto zy
	}
	Iv = Iu
	goto zr
zz:
	Is = jh
	It = ch
	goto zF
zD:
	if X4 < X5 {
		goto zG
	}
	ta = nc
zH:
	Ik = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	if Ik != 0 {
		Ii = dV
		gE = Ik
		Ij = ta
		goto zB
	}
	Im = dV
	In = ta
	goto zE
zG:
	*(*int32)(unsafe.Add(a, uint32(nc)+8)) = gE
	ta = gE
	goto zH
zt:
	nf = tc
	goto ei
zw:
	if X6 < X7 {
		goto zI
	}
	tf = ne
zJ:
	Iy = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	if Iy != 0 {
		Iw = dW
		gF = Iy
		Ix = tf
		goto zu
	}
	IA = dW
	IB = tf
	goto zx
zI:
	*(*int32)(unsafe.Add(a, uint32(ne)+8)) = gF
	tf = gF
	goto zJ
zh:
	gG = tg
	gH = ID
zK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IE = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	if IE == 0 {
		goto zL
	}
	IK = 8
	IL = gH + IK
	axk = m.G0
	nj = axk - 16
	m.G0 = nj
	tk = IE
	tm = b6 + 12
	e3 = tk
	tl = tm
zM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IM = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	if IM != 0 {
		goto zN
	}
	*(*int32)(unsafe.Add(a, uint32(tl))) = e3
zO:
	IN = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if IN != 0 {
		tk = IN
		tm = e3 + 8
		e3 = tk
		tl = tm
		goto zM
	}
	*(*int32)(unsafe.Add(a, uint32(b6+IK))) = e3
	m.G0 = nj + 16
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = 0
	axm = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	IO = gG
	IP = b6 + 16
	gK = axm
zP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X8 = *(*int64)(unsafe.Add(a, uint32(gK)))
	tn = IP
	to = IO
	nk = tn
	dX = to
zQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X9 = *(*int64)(unsafe.Add(a, uint32(dX)))
	if X8 <= X9 {
		goto zR
	}
	*(*int32)(unsafe.Add(a, uint32(nk)+8)) = dX
	IR = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	if IR != 0 {
		tn = dX
		to = IR
		nk = tn
		dX = to
		goto zQ
	}
	IS = gK
	IT = dX
zS:
	*(*int32)(unsafe.Add(a, uint32(IT)+8)) = IS
	IU = *(*int32)(unsafe.Add(a, uint32(b6)+24))
	IV = *(*int32)(unsafe.Add(a, uint32(IL)))
	if IV != 0 {
		gG = IU
		gH = IV
		goto zK
	}
	jj = IU
	nl = IL
	goto zi
zL:
	IF = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	*(*int64)(unsafe.Add(a, uint32(gG)+8)) = 0
	if IF == 0 {
		goto zT
	}
	th = gG
	ti = 1
	tj = IF
	IG = th
	ng = ti
	gI = tj
zU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gI)+12)) = IG
	axg = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = axg
	gJ = b6 + 16
	nh = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if nh == 0 {
		goto zV
	}
	if 2 <= ng {
		goto zW
	}
	axj = *(*int32)(unsafe.Add(a, uint32(nh)+8))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = axj
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = 0
	ni = nh
bq:
	*(*int32)(unsafe.Add(a, uint32(gI)+8)) = ni
	IJ = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if IJ != 0 {
		th = gI
		ti = ng + 1
		tj = IJ
		IG = th
		ng = ti
		gI = tj
		goto zU
	}
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = gI
	goto as
zT:
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = gG
	goto as
zV:
	ni = 0
	goto bq
zW:
	IH = ng - 1
	m.StepsLeft = b - 1
	II = Fn16633(m, gJ, IH)
	a = m.M
	b = m.StepsLeft
	ji = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if ji != 0 {
		*(*int32)(unsafe.Add(a, uint32(ji)+12)) = II
		axh = *(*int32)(unsafe.Add(a, uint32(ji)+8))
		*(*int32)(unsafe.Add(a, uint32(gJ))) = axh
		m.StepsLeft = b - 1
		axi = Fn16633(m, gJ, IH)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(ji)+8)) = axi
		ni = ji
		goto bq
	}
	ni = II
	goto bq
zN:
	m.StepsLeft = b - 1
	Fn16634(m, IM, tl, nj+12)
	a = m.M
	b = m.StepsLeft
	axl = *(*int32)(unsafe.Add(a, uint32(nj)+12))
	*(*int32)(unsafe.Add(a, uint32(axl)+8)) = e3
	goto zO
zR:
	if X8 < X9 {
		goto zX
	}
	tp = nk
zY:
	IQ = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	if IQ != 0 {
		IO = dX
		IP = tp
		gK = IQ
		goto zP
	}
	IS = dX
	IT = tp
	goto zS
zX:
	*(*int32)(unsafe.Add(a, uint32(nk)+8)) = gK
	tp = gK
	goto zY
ej:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = jk + 24
	axx = 62
	*(*uint16)(unsafe.Add(a, uint32(a8)+24)) = uint16(axx)
	axy = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = axy
	*(*int32)(unsafe.Add(a, uint32(a8))) = jk
	IZ = jk + 8
	*(*int32)(unsafe.Add(a, uint32(nl))) = IZ
	nn = IZ
	goto zk
ek:
	axw = *(*int32)(unsafe.Add(a, uint32(bS)+328))
	*(*int32)(unsafe.Add(a, uint32(bS)+328)) = axw + 1
	jk = IY
	goto ej
el:
	*(*int32)(unsafe.Add(a, uint32(nl))) = 0
	goto as
br:
	m.StepsLeft = b - 1
	IX = Fn16409(m, bS, 1016)
	a = m.M
	b = m.StepsLeft
	axv = m.ExcPending
	if axv != 0 {
		goto a
	}
	if IX != 0 {
		jk = IX
		goto ej
	}
	goto el
zj:
	bS = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	axn = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+316)))
	if uint32(axn) <= 1015 {
		goto zZ
	}
	tq = *(*int32)(unsafe.Add(a, uint32(bS)+344))
	if tq != 0 {
		goto z0
	}
	tr = *(*int32)(unsafe.Add(a, uint32(bS)+340))
	if tr != 0 {
		goto z1
	}
	axs = *(*int32)(unsafe.Add(a, uint32(bS)+336))
	*(*int32)(unsafe.Add(a, uint32(bS)+336)) = axs + 1
	goto br
z2:
	axt = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+83)))
	if axt == 0 {
		goto br
	}
	goto el
zZ:
	axo = *(*int32)(unsafe.Add(a, uint32(bS)+312))
	if axo != 0 {
		goto z2
	}
	axp = *(*int32)(unsafe.Add(a, uint32(bS)+332))
	*(*int32)(unsafe.Add(a, uint32(bS)+332)) = axp + 1
	goto br
z0:
	axq = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(bS)+344)) = axq
	IY = tq
	goto ek
z1:
	axr = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(bS)+340)) = axr
	IY = tr
	goto ek
zl:
	I6 = jj
	goto zp
zn:
	nq = 0
	goto bp
zo:
	I3 = no - 1
	m.StepsLeft = b - 1
	I4 = Fn16633(m, gM, I3)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(gM)))
	if jl != 0 {
		*(*int32)(unsafe.Add(a, uint32(jl)+12)) = I4
		axA = *(*int32)(unsafe.Add(a, uint32(jl)+8))
		*(*int32)(unsafe.Add(a, uint32(gM))) = axA
		m.StepsLeft = b - 1
		axB = Fn16633(m, gM, I3)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(jl)+8)) = axB
		nq = jl
		goto bp
	}
	nq = I4
	goto bp
zb:
	tx = I8
z3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yb = *(*int64)(unsafe.Add(a, uint32(tx)))
	if Yb < X3 {
		goto z4
	}
	if Yb <= X3 {
		goto z5
	}
	I9 = 12
z6:
	Ja = *(*int32)(unsafe.Add(a, uint32(I9+tx)))
	if Ja != 0 {
		tx = Ja
		goto z3
	}
	goto zc
z4:
	I9 = 8
	goto z6
z5:
	ty = 1
	goto eh
z7:
	Yg = *(*int64)(unsafe.Add(a, uint32(c)+528))
	axQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nv = k + axQ*40
	axR = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+17)))
	if axR&144 != 0 {
		goto z8
	}
	axT = 4
	*(*uint16)(unsafe.Add(a, uint32(nv)+16)) = uint16(axT)
	*(*int64)(unsafe.Add(a, uint32(nv))) = Yg
	ca = d
	cI = k
	cb = g
	goto i
oe:
	dY = *(*int32)(unsafe.Add(a, uint32(jm)+8))
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+26)))
	if tz&2 == 0 {
		goto z9
	}
Aa:
	JE = 0
	tL = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	if tL == JE {
		JG = JE
		goto Ab
	}
	aZG = *(*int64)(unsafe.Add(a, uint32(tL)))
	*(*int64)(unsafe.Add(a, uint32(c+528))) = aZG
	JF = *(*int32)(unsafe.Add(a, uint32(tL)+8))
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = JF
	if JF == 0 {
		goto Ac
	}
Ad:
	JG = 1
Ab:
	if JG != 0 {
		goto z7
	}
	axN = int32(*(*uint16)(unsafe.Add(a, uint32(jm)+16)))
	JH = axN
	goto of
z9:
	if tz&1 != 0 {
		goto Ae
	}
	Jd = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	tA = 0
	axI = m.G0
	ci = axI - 176
	m.G0 = ci
	base.MemoryFill(m, ci, tA, int32(160))
	if Jd != 0 {
		goto Af
	}
	Jv = tA
Ag:
	ns = Jv
	tG = 1
Ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tH = *(*int32)(unsafe.Add(a, uint32(ci+tG<<2)))
	if tH == 0 {
		nu = ns
		goto em
	}
	if ns == 0 {
		goto Ai
	}
	Jw = tH
	gO = ns
	Jx = ci + 160
Aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ye = *(*int64)(unsafe.Add(a, uint32(gO)))
	tI = Jw
	tJ = Jx
	d0 = tI
	nt = tJ
Ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yf = *(*int64)(unsafe.Add(a, uint32(d0)))
	if Ye <= Yf {
		goto Al
	}
	*(*int32)(unsafe.Add(a, uint32(nt)+8)) = d0
	Jz = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if Jz != 0 {
		tI = Jz
		tJ = d0
		d0 = tI
		nt = tJ
		goto Ak
	}
	JA = gO
	JB = d0
Am:
	*(*int32)(unsafe.Add(a, uint32(JB)+8)) = JA
	axJ = *(*int32)(unsafe.Add(a, uint32(ci)+168))
	nu = axJ
em:
	JC = tG + 1
	if JC != 40 {
		ns = nu
		tG = JC
		goto Ah
	}
	m.G0 = ci + 176
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = nu
	axK = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+26)))
	JD = axK
An:
	axL = JD | 3
	*(*uint16)(unsafe.Add(a, uint32(dY)+26)) = uint16(axL)
	goto Aa
Ae:
	JD = tz
	goto An
Af:
	jn = Jd
	tB = tA
Ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Je = *(*int32)(unsafe.Add(a, uint32(jn)+8))
	Jf = 0
	*(*int32)(unsafe.Add(a, uint32(jn)+8)) = Jf
	if tB == Jf {
		goto Ap
	}
	Jg = jn
	Jh = tB
	tC = 0
Aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ji = Jg
	gN = Jh
	Jj = ci + 160
Ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yc = *(*int64)(unsafe.Add(a, uint32(gN)))
	tD = Ji
	tE = Jj
	dZ = tD
	nr = tE
As:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yd = *(*int64)(unsafe.Add(a, uint32(dZ)))
	if Yc <= Yd {
		goto At
	}
	*(*int32)(unsafe.Add(a, uint32(nr)+8)) = dZ
	Jl = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	if Jl != 0 {
		tD = Jl
		tE = dZ
		dZ = tD
		nr = tE
		goto As
	}
	Jm = gN
	Jn = dZ
Au:
	*(*int32)(unsafe.Add(a, uint32(Jn)+8)) = Jm
	Jo = *(*int32)(unsafe.Add(a, uint32(ci)+168))
	*(*int32)(unsafe.Add(a, uint32(ci+tC<<2))) = 0
	Jp = tC + 1
	Jq = ci + Jp<<2
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)))
	if Jr != 0 {
		Jg = Jo
		Jh = Jr
		tC = Jp
		goto Aq
	}
	Js = Jo
	Jt = Jq
Av:
	*(*int32)(unsafe.Add(a, uint32(Jt))) = Js
	Ju = *(*int32)(unsafe.Add(a, uint32(ci)))
	if Je != 0 {
		jn = Je
		tB = Ju
		goto Ao
	}
	Jv = Ju
	goto Ag
Ap:
	Js = jn
	Jt = ci
	goto Av
At:
	if Yc < Yd {
		goto Aw
	}
	tF = nr
Ax:
	Jk = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	if Jk != 0 {
		Ji = dZ
		gN = Jk
		Jj = tF
		goto Ar
	}
	Jm = dZ
	Jn = tF
	goto Au
Aw:
	*(*int32)(unsafe.Add(a, uint32(nr)+8)) = gN
	tF = gN
	goto Ax
Ai:
	nu = tH
	goto em
Al:
	if Ye < Yf {
		goto Ay
	}
	tK = nt
Az:
	Jy = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	if Jy != 0 {
		Jw = d0
		gO = Jy
		Jx = tK
		goto Aj
	}
	JA = d0
	JB = tK
	goto Am
Ay:
	*(*int32)(unsafe.Add(a, uint32(nt)+8)) = gO
	tK = gO
	goto Az
Ac:
	m.StepsLeft = b - 1
	Fn16311(m, dY)
	a = m.M
	b = m.StepsLeft
	axM = m.ExcPending
	if axM != 0 {
		goto a
	}
	goto Ad
og:
	m.StepsLeft = b - 1
	Fn16300(m, jm)
	a = m.M
	b = m.StepsLeft
	axO = m.ExcPending
	if axO != 0 {
		goto a
	}
	goto w
z8:
	m.StepsLeft = b - 1
	Fn16298(m, nv, Yg)
	a = m.M
	b = m.StepsLeft
	axS = m.ExcPending
	if axS != 0 {
		goto a
	}
	ca = d
	cI = k
	cb = g
	goto i
oc:
	m.StepsLeft = b - 1
	axX = Fn16574(m, tM)
	a = m.M
	b = m.StepsLeft
	axY = m.ExcPending
	if axY != 0 {
		goto a
	}
	if axX != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	goto od
ob:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
nU:
	ayi = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	JL = base.B2i32(ayi != 1)
	goto nV
nZ:
	ays = *(*int32)(unsafe.Add(a, _consts[12]))
	ayt = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	ayu = base.I32_div_u_s(ays, ayt)
	tS = ayu + 1
	ayv = *(*int32)(unsafe.Add(a, uint32(c)+652))
	if uint32(tS) <= uint32(ayv) {
		goto AA
	}
AB:
	if JL == 0 {
		goto AC
	}
AD:
	if nw == 0 {
		goto at
	}
	ayB = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	if ayB != 0 {
		goto AE
	}
	ayF = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(ayF)+56))
	ayG = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+65)))
	ayH = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+64)))
	ayI = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+66)))
	ayJ = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+67)))
	if ayG|ayH|ayI|ayJ == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn16578(m, c+640, 8549724, 0)
	a = m.M
	b = m.StepsLeft
	ayK = m.ExcPending
	if ayK != 0 {
		goto a
	}
at:
	t1 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aZJ = *(*int64)(unsafe.Add(a, uint32(t1)+32))
	*(*int64)(unsafe.Add(a, uint32(t1)+32)) = aZJ & -2097153
	J8 = *(*int32)(unsafe.Add(a, uint32(c)+656))
	J9 = 0
	if base.B2i32(J8 == J9)|base.B2i32(gP <= J9) != 0 {
		goto AF
	}
	gR = k + ayj*40
	nC = jo + 4
	t2 = 1
AG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = Yh
	e4 = *(*int32)(unsafe.Add(a, uint32(nC)))
	if e4 != 0 {
		goto AH
	}
	yt = Yh
AI:
	ayU = int32(*(*uint8)(unsafe.Add(a, uint32(gR+17))))
	if ayU&144 != 0 {
		goto AJ
	}
	*(*int64)(unsafe.Add(a, uint32(gR))) = yt
	ayW = 4
	*(*uint16)(unsafe.Add(a, uint32(gR+16))) = uint16(ayW)
AK:
	Kd = *(*int32)(unsafe.Add(a, uint32(c)+656))
	if t2 < gP {
		goto AL
	}
AM:
	ayX = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	Ke = Kd
	Kf = ayX
AN:
	*(*int64)(unsafe.Add(a, uint32(Kf)+32)) = aZI
	if nw == 0 {
		goto u
	}
	ayY = *(*int32)(unsafe.Add(a, uint32(c)+652))
	Kg = 0
	if base.B2i32(ayY == Kg)|base.B2i32(Ke == Kg) != 0 {
		goto u
	}
	d1 = -1
AO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = d1 + 2
	Kh = int32(1) << (uint(d2&7) % 32)
	Ki = int32(uint32(d2) >> 3)
	ayZ = *(*int32)(unsafe.Add(a, uint32(c)+648))
	ay0 = int32(*(*uint8)(unsafe.Add(a, uint32(Ki+ayZ))))
	if Kh&ay0 == 0 {
		goto AP
	}
AQ:
	if 2 <= uint32(d2) {
		goto AR
	}
	Kq = 0
AS:
	if Kq != d2 {
		goto au
	}
	azh = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	if azh == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = d2
	m.StepsLeft = b - 1
	Fn16578(m, c+640, 8749032, c+320)
	a = m.M
	b = m.StepsLeft
	azi = m.ExcPending
	if azi != 0 {
		goto a
	}
au:
	azj = *(*int32)(unsafe.Add(a, uint32(c)+652))
	if uint32(azj) < uint32(d1+3) {
		goto u
	}
	azk = *(*int32)(unsafe.Add(a, uint32(c)+656))
	if azk != 0 {
		d1 = d1 + 1
		goto AO
	}
	goto u
nW:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 7
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = tR
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = tR
	ayo = *(*int32)(unsafe.Add(a, uint32(c)+660))
	if ayo == tR {
		goto n0
	}
	goto u
nX:
	base.MemoryFill(m, tQ, int32(0), tP)
	goto nY
AA:
	ayw = *(*int32)(unsafe.Add(a, uint32(c)+648))
	JO = ayw + int32(uint32(tS)>>3)
	ayx = int32(*(*uint8)(unsafe.Add(a, uint32(JO))))
	ayy = int32(int64(ayx) | int64(int32(1)<<(uint(tS&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(JO))) = uint8(ayy)
	goto AB
AC:
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 8950016
	ayz = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	JP = *(*int32)(unsafe.Add(a, uint32(ayz)+56))
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)+32))
	nx = 16711935
	JR = 8
	JS = 24
	JT = *(*int32)(unsafe.Add(a, uint32(JP)+36))
	m.StepsLeft = b - 1
	Fn16577(m, c+640, 1, base.I32_rotr(JQ&nx, JR)|base.I32_rotr(JQ, JS)&nx, base.I32_rotr(JT&nx, JR)|base.I32_rotr(JT, JS)&nx)
	a = m.M
	b = m.StepsLeft
	ayA = m.ExcPending
	if ayA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 0
	goto AD
AE:
	if gP <= 0 {
		goto AT
	}
	JU = gP & 3
	ny = 0
	if 4 <= uint32(gP) {
		goto AU
	}
	J0 = ny
	J1 = ny
AV:
	tY = J0
	tZ = jo + J1<<2 + 4
	J2 = JU
AW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	if uint32(J3) < uint32(tY) {
		goto AX
	}
	t0 = J3
AY:
	J4 = J2 - 1
	if J4 != 0 {
		tY = t0
		tZ = tZ + 4
		J2 = J4
		goto AW
	}
	nA = t0
en:
	ayC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ayD = *(*int32)(unsafe.Add(a, uint32(ayC)+56))
	J5 = *(*int32)(unsafe.Add(a, uint32(ayD)+52))
	J6 = 16711935
	J7 = base.I32_rotr(J5&J6, int32(8)) | base.I32_rotr(J5, int32(24))&J6
	if nA == J7 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = J7
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = nA
	m.StepsLeft = b - 1
	Fn16578(m, c+640, 8905298, c+400)
	a = m.M
	b = m.StepsLeft
	ayE = m.ExcPending
	if ayE != 0 {
		goto a
	}
	goto at
AT:
	nA = 0
	goto en
AU:
	tT = ny
	gQ = jo + 16
	JV = ny
AZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JW = *(*int32)(unsafe.Add(a, uint32(gQ-12)))
	if uint32(JW) < uint32(tT) {
		goto A0
	}
	tU = JW
A1:
	JX = *(*int32)(unsafe.Add(a, uint32(gQ-8)))
	if uint32(JX) < uint32(tU) {
		goto A2
	}
	tV = JX
A3:
	JY = *(*int32)(unsafe.Add(a, uint32(gQ-4)))
	if uint32(JY) < uint32(tV) {
		goto A4
	}
	tW = JY
A5:
	JZ = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if uint32(JZ) < uint32(tW) {
		goto A6
	}
	nz = JZ
A7:
	tX = JV + 4
	if gP&2147483644 != tX {
		tT = nz
		gQ = gQ + 16
		JV = tX
		goto AZ
	}
	if JU == 0 {
		nA = nz
		goto en
	}
	J0 = nz
	J1 = tX
	goto AV
A0:
	tU = tT
	goto A1
A2:
	tV = tU
	goto A3
A4:
	tW = tV
	goto A5
A6:
	nz = tW
	goto A7
AX:
	t0 = tY
	goto AY
AF:
	Ke = J8
	Kf = t1
	goto AN
AH:
	if base.B2i32(nw == 0)|base.B2i32(e4 == 1) != 0 {
		nD = e4
		goto eo
	}
	ayL = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	if ayL == 0 {
		nD = e4
		goto eo
	}
	ayM = *(*int32)(unsafe.Add(a, uint32(c)+640))
	m.StepsLeft = b - 1
	Ka = Fn16529(m, ayM, e4, c+516, c+520)
	a = m.M
	b = m.StepsLeft
	ayN = m.ExcPending
	if ayN != 0 {
		goto a
	}
	switch Ka {
	case 0:
		goto A8
	case 1, 2, 3, 4, 5, 6:
		goto bs
	case 7:
		goto A9
	default:
	}
	if Ka != 3082 {
		goto bs
	}
A9:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 7
	ayO = *(*int32)(unsafe.Add(a, uint32(c)+660))
	if ayO != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 1
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e4
	m.StepsLeft = b - 1
	Fn16578(m, c+640, 8417280, c+352)
	a = m.M
	b = m.StepsLeft
	ayP = m.ExcPending
	if ayP != 0 {
		goto a
	}
ep:
	ayR = *(*int32)(unsafe.Add(a, uint32(nC)))
	nD = ayR
eo:
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = nD
	m.StepsLeft = b - 1
	ayS = Fn16579(m, c+640, nD, c+520, 9223372036854775807)
	a = m.M
	b = m.StepsLeft
	ayT = m.ExcPending
	if ayT != 0 {
		goto a
	}
	aZK = *(*int64)(unsafe.Add(a, uint32(c)+728))
	yt = aZK
	goto AI
A8:
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+520))
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+516)))
	if base.B2i32(Kb == 0)&base.B2i32(Kc == 1) != 0 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c+384))) = Kb
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = Kc
	*(*int64)(unsafe.Add(a, uint32(c)+372)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e4
	m.StepsLeft = b - 1
	Fn16578(m, c+640, 8905244, c+368)
	a = m.M
	b = m.StepsLeft
	ayQ = m.ExcPending
	if ayQ != 0 {
		goto a
	}
	goto ep
AJ:
	m.StepsLeft = b - 1
	Fn16298(m, gR, yt)
	a = m.M
	b = m.StepsLeft
	ayV = m.ExcPending
	if ayV != 0 {
		goto a
	}
	goto AK
AL:
	if Kd != 0 {
		gR = gR + 40
		nC = nC + 4
		t2 = t2 + 1
		goto AG
	}
	goto AM
AP:
	if 2 <= uint32(d2) {
		goto Ba
	}
	Km = 0
Bb:
	if Km == d2 {
		goto Bc
	}
Bd:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = d2
	m.StepsLeft = b - 1
	Fn16578(m, c+640, 8733597, c+336)
	a = m.M
	b = m.StepsLeft
	ay8 = m.ExcPending
	if ay8 != 0 {
		goto a
	}
	ay9 = *(*int32)(unsafe.Add(a, uint32(c)+648))
	aza = int32(*(*uint8)(unsafe.Add(a, uint32(ay9+Ki))))
	if Kh&aza == 0 {
		goto au
	}
	goto AQ
Ba:
	ay1 = *(*int32)(unsafe.Add(a, uint32(aX)+40))
	ay2 = base.I32_div_u_s(ay1, int32(5))
	Kj = 1
	ay3 = base.I32_rem_u_s(d1, ay2+Kj)
	Kk = d1 - ay3
	ay4 = *(*int32)(unsafe.Add(a, _consts[12]))
	ay5 = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	ay6 = base.I32_div_u_s(ay4, ay5)
	if Kk+Kj == ay6 {
		goto Be
	}
	Kl = 2
Bf:
	Km = Kl + Kk
	goto Bb
Be:
	Kl = 3
	goto Bf
Bc:
	ay7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	if ay7 != 0 {
		goto au
	}
	goto Bd
AR:
	azb = *(*int32)(unsafe.Add(a, uint32(aX)+40))
	azc = base.I32_div_u_s(azb, int32(5))
	Kn = 1
	azd = base.I32_rem_u_s(d1, azc+Kn)
	Ko = d1 - azd
	aze = *(*int32)(unsafe.Add(a, _consts[12]))
	azf = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	azg = base.I32_div_u_s(aze, azf)
	if Ko+Kn == azg {
		goto Bg
	}
	Kp = 2
Bh:
	Kq = Kp + Ko
	goto AS
Bg:
	Kp = 3
	goto Bh
n1:
	azl = *(*int32)(unsafe.Add(a, _consts[13]))
	if azl != 0 {
		goto Bi
	}
Bj:
	azt = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[azt].(func(*base.Module, int32))(m, t3)
	a = m.M
	b = m.StepsLeft
	azu = m.ExcPending
	if azu != 0 {
		goto a
	}
	goto n2
Bi:
	azm = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	azn = m.T0[azm].(func(*base.Module, int32) int32)(m, t3)
	a = m.M
	b = m.StepsLeft
	azo = m.ExcPending
	if azo != 0 {
		goto a
	}
	azp = 13710252
	azq = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = azq - azn
	azr = 13710288
	azs = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = azs - 1
	goto Bj
n3:
	azv = *(*int32)(unsafe.Add(a, _consts[13]))
	if azv != 0 {
		goto Bk
	}
Bl:
	azD = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[azD].(func(*base.Module, int32))(m, t4)
	a = m.M
	b = m.StepsLeft
	azE = m.ExcPending
	if azE != 0 {
		goto a
	}
	goto n4
Bk:
	azw = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	azx = m.T0[azw].(func(*base.Module, int32) int32)(m, t4)
	a = m.M
	b = m.StepsLeft
	azy = m.ExcPending
	if azy != 0 {
		goto a
	}
	azz = 13710252
	azA = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = azA - azx
	azB = 13710288
	azC = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = azC - 1
	goto Bl
n5:
	m.StepsLeft = b - 1
	Fn16254(m, p)
	a = m.M
	b = m.StepsLeft
	azF = m.ExcPending
	if azF != 0 {
		goto a
	}
	nE = 0
	goto cL
aV:
	azL = *(*int32)(unsafe.Add(a, uint32(c)+696))
	nE = azL
	goto cL
n6:
	m.StepsLeft = b - 1
	Fn16300(m, t6)
	a = m.M
	b = m.StepsLeft
	azO = m.ExcPending
	if azO != 0 {
		goto a
	}
	goto n7
Bm:
	m.StepsLeft = b - 1
	Fn16245(m, nE)
	a = m.M
	b = m.StepsLeft
	azX = m.ExcPending
	if azX != 0 {
		goto a
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
n8:
	azQ = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if azQ != 0 {
		goto Bm
	}
	aZL = *(*int64)(unsafe.Add(a, uint32(dp)))
	Kt = 1
	*(*int64)(unsafe.Add(a, uint32(dp))) = aZL - base.I64_extend_i32_s(t5-Kt)
	m.StepsLeft = b - 1
	azR = Fn16299(m, t6, nE, -1, Kt, 10715)
	a = m.M
	b = m.StepsLeft
	azS = m.ExcPending
	if azS != 0 {
		goto a
	}
	goto n9
oa:
	*(*uint8)(unsafe.Add(a, uint32(dp+58))) = uint8(l)
	ca = d
	cI = k
	cb = g
	goto i
U:
	m.StepsLeft = b - 1
	Fn16234(m, e, e5)
	a = m.M
	b = m.StepsLeft
	aAc = m.ExcPending
	if aAc != 0 {
		goto a
	}
	aAd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aAd | 1
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
nL:
	t9 = 0
	goto nN
nO:
	az5 = *(*int32)(unsafe.Add(a, uint32(jp)+8))
	az6 = base.I32_rem_u_s(t9, az5)
	KA = Kz + az6<<3
	KB = KA
	KC = KA + 4
	goto nP
aU:
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+8))
	if ue == 0 {
		goto U
	}
	nG = *(*int32)(unsafe.Add(a, uint32(ue)+56))
	if nG == 0 {
		goto U
	}
	if nG == e5 {
		goto Bn
	}
	uf = nG
Bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nH = *(*int32)(unsafe.Add(a, uint32(uf)+36))
	if nH == 0 {
		goto U
	}
	if nH != e5 {
		uf = nH
		goto Bo
	}
	KK = nH
	KL = uf + 36
Bp:
	aAb = *(*int32)(unsafe.Add(a, uint32(KK)+36))
	*(*int32)(unsafe.Add(a, uint32(KL))) = aAb
	goto U
Bq:
	ud = KD
	goto aU
cK:
	KJ = KG - 1
	if KJ != 0 {
		KF = nF
		KG = KJ
		goto nQ
	}
	goto Bq
nS:
	if uc != 0 {
		goto nT
	}
	ud = nF
	goto aU
Bn:
	KK = nG
	KL = ue + 56
	goto Bp
nJ:
	KM = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	KN = *(*int32)(unsafe.Add(a, uint32(KM)+8))
	if e6 == KN {
		goto Br
	}
	nI = KN
Bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nI == 0 {
		goto eq
	}
	KO = *(*int32)(unsafe.Add(a, uint32(nI)+20))
	if KO != e6 {
		nI = KO
		goto Bs
	}
	aAl = *(*int32)(unsafe.Add(a, uint32(e6)+20))
	*(*int32)(unsafe.Add(a, uint32(nI)+20)) = aAl
eq:
	m.StepsLeft = b - 1
	Fn16580(m, e, e6)
	a = m.M
	b = m.StepsLeft
	aAm = m.ExcPending
	if aAm != 0 {
		goto a
	}
	goto nK
Br:
	aAk = *(*int32)(unsafe.Add(a, uint32(e6)+20))
	*(*int32)(unsafe.Add(a, uint32(KM)+8)) = aAk
	goto eq
nF:
	aAu = *(*int32)(unsafe.Add(a, uint32(nJ)+24))
	KR = aAu - 1
	*(*int32)(unsafe.Add(a, uint32(nJ)+24)) = KR
	if KR != 0 {
		goto cJ
	}
	goto nG
nH:
	KT = *(*int32)(unsafe.Add(a, uint32(ug)+16))
	if KT != 0 {
		goto Bt
	}
	KX = ug
	KY = KS
Bu:
	aAB = KY & 65533
	*(*uint16)(unsafe.Add(a, uint32(KX)+78)) = uint16(aAB)
	goto nI
Bt:
	uh = KT
Bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KU = *(*int32)(unsafe.Add(a, uint32(uh)+8))
	aAx = int32(*(*uint8)(unsafe.Add(a, uint32(KU)+43)))
	if aAx == 2 {
		goto Bw
	}
Bx:
	KV = *(*int32)(unsafe.Add(a, uint32(uh)))
	if KV != 0 {
		uh = KV
		goto Bv
	}
	aAz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	KW = *(*int32)(unsafe.Add(a, uint32(aAz+KP<<4)+12))
	aAA = int32(*(*uint16)(unsafe.Add(a, uint32(KW)+78)))
	KX = KW
	KY = aAA
	goto Bu
Bw:
	m.StepsLeft = b - 1
	Fn16581(m, e, KU)
	a = m.M
	b = m.StepsLeft
	aAy = m.ExcPending
	if aAy != 0 {
		goto a
	}
	goto Bx
nz:
	K0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K0 != 0 {
		goto By
	}
Bz:
	aAK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aAL = *(*int32)(unsafe.Add(a, uint32(aAK+jq<<4)+12))
	m.StepsLeft = b - 1
	Fn16328(m, aAL)
	a = m.M
	b = m.StepsLeft
	aAM = m.ExcPending
	if aAM != 0 {
		goto a
	}
	aAN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aAN & -17
	aAO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	m.StepsLeft = b - 1
	K2 = Fn16403(m, e, jq, n, aAO)
	a = m.M
	b = m.StepsLeft
	aAP = m.ExcPending
	if aAP != 0 {
		goto a
	}
	aAQ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(aAQ)
	aAR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aAR | 1
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = K2
	K6 = K2
	goto nB
By:
	jr = K0
BA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == jr {
		goto er
	}
	aAI = *(*int32)(unsafe.Add(a, uint32(jr)+156))
	if aAI&(int32(1)<<(uint(jq)%32)) == 0 {
		goto er
	}
	aAJ = 1
	*(*uint8)(unsafe.Add(a, uint32(jr)+152)) = uint8(aAJ)
er:
	K1 = *(*int32)(unsafe.Add(a, uint32(jr)+8))
	if K1 != 0 {
		jr = K1
		goto BA
	}
	goto Bz
nA:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 7
	goto nC
nD:
	uk = K7
BB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA7 = 1
	*(*uint8)(unsafe.Add(a, uint32(uk)+152)) = uint8(aA7)
	K8 = *(*int32)(unsafe.Add(a, uint32(uk)+8))
	if K8 != 0 {
		uk = K8
		goto BB
	}
	goto nE
nv:
	Lb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+90)) = uint8(Lb)
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = Lb
	goto nw
nx:
	aBe = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+504)) = aBe
	goto ny
nt:
	m.StepsLeft = b - 1
	Fn16563(m, nK)
	a = m.M
	b = m.StepsLeft
	aBp = m.ExcPending
	if aBp != 0 {
		goto a
	}
	goto nu
ns:
	m.StepsLeft = b - 1
	Fn16552(m, e, um)
	a = m.M
	b = m.StepsLeft
	aBz = m.ExcPending
	if aBz != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
nq:
	d3 = Ll
BC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == d3 {
		goto av
	}
	aBI = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+151)))
	if aBI != 2 {
		goto av
	}
	aBJ = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+153)))
	if aBJ&16 != 0 {
		goto av
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(d3)+108))
	if 0 < Lm {
		goto BD
	}
BE:
	Lp = *(*int32)(unsafe.Add(a, uint32(d3)+228))
	if Lp == 0 {
		goto av
	}
	nL = Lp
BF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(nL)+4))
	if 0 < Lq {
		goto BG
	}
BH:
	Lt = *(*int32)(unsafe.Add(a, uint32(nL)+24))
	if Lt != 0 {
		nL = Lt
		goto BF
	}
av:
	Lu = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	if Lu != 0 {
		d3 = Lu
		goto BC
	}
	goto nr
BD:
	aBK = *(*int32)(unsafe.Add(a, uint32(d3)+104))
	gS = aBK
	Ln = Lm
BI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBL = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if aBL != 114 {
		goto bt
	}
	aBM = int32(*(*uint8)(unsafe.Add(a, uint32(gS+2))))
	if aBM&16 != 0 {
		goto bt
	}
	aBN = *(*int32)(unsafe.Add(a, uint32(gS+12)))
	if aBN != Lk {
		goto bt
	}
	aBO = *(*int32)(unsafe.Add(a, uint32(gS+8)))
	if aBO == Lj {
		uo = 1
		goto cG
	}
bt:
	Lo = Ln - 1
	if Lo != 0 {
		gS = gS + 20
		Ln = Lo
		goto BI
	}
	goto BE
BG:
	aBP = *(*int32)(unsafe.Add(a, uint32(nL)))
	gT = aBP
	Lr = Lq
BJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBQ = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if aBQ != 114 {
		goto bu
	}
	aBR = int32(*(*uint8)(unsafe.Add(a, uint32(gT+2))))
	if aBR&16 != 0 {
		goto bu
	}
	aBS = *(*int32)(unsafe.Add(a, uint32(gT+12)))
	if aBS != Lk {
		goto bu
	}
	aBT = *(*int32)(unsafe.Add(a, uint32(gT+8)))
	if aBT == Lj {
		uo = 1
		goto cG
	}
bu:
	Ls = Lr - 1
	if Ls != 0 {
		gT = gT + 20
		Lr = Ls
		goto BJ
	}
	goto BH
ne:
	m.StepsLeft = b - 1
	Fn16563(m, gU)
	a = m.M
	b = m.StepsLeft
	aB1 = m.ExcPending
	if aB1 != 0 {
		goto a
	}
	goto nf
ng:
	aB5 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(aB5)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 6
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
nh:
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = 84548
	*(*int32)(unsafe.Add(a, uint32(b7))) = 8557890
	Lx = 11
	m.StepsLeft = b - 1
	Fn16233(m, Lx, 8777808, b7)
	a = m.M
	b = m.StepsLeft
	aCa = m.ExcPending
	if aCa != 0 {
		goto a
	}
	b8 = Lx
	goto h
ni:
	*(*int32)(unsafe.Add(a, uint32(bM)+72)) = uq
	*(*int32)(unsafe.Add(a, uint32(bM)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = d4
	aCf = *(*int32)(unsafe.Add(a, uint32(uq)+4))
	*(*int32)(unsafe.Add(a, uint32(bM)+56)) = aCf
	if d4 == 1 {
		goto BK
	}
	LB = 0
BL:
	*(*uint8)(unsafe.Add(a, uint32(bM)+9)) = uint8(LB)
	goto nj
BK:
	LB = 100
	goto BL
nk:
	LC = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	aCh = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(LC)+4)) = aCh
	aCi = *(*int32)(unsafe.Add(a, uint32(LC)+12))
	aCj = *(*int32)(unsafe.Add(a, uint32(aCi)+56))
	LD = *(*int32)(unsafe.Add(a, uint32(aCj+52)))
	LE = 16711935
	d5 = base.I32_rotr(LD&LE, int32(8)) | base.I32_rotr(LD, int32(24))&LE
	if d5 == d4 {
		goto BM
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	aCr = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+28)))
	if aCr&32 != 0 {
		goto BN
	}
	m.StepsLeft = b - 1
	Fn16289(m, jt)
	a = m.M
	b = m.StepsLeft
	aCu = m.ExcPending
	if aCu != 0 {
		goto a
	}
BO:
	LF = *(*int32)(unsafe.Add(a, uint32(cD)))
	aCv = *(*int32)(unsafe.Add(a, uint32(LF)+220))
	m.StepsLeft = b - 1
	LG = m.T0[aCv].(func(*base.Module, int32, int32, int32, int32) int32)(m, LF, d5, b7+28, 0)
	a = m.M
	b = m.StepsLeft
	aCw = m.ExcPending
	if aCw != 0 {
		goto a
	}
	if LG != 0 {
		b8 = LG
		goto h
	}
	ur = *(*int32)(unsafe.Add(a, uint32(b7)+28))
	d6 = *(*int32)(unsafe.Add(a, uint32(ur)+8))
	aCx = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if aCx != d5 {
		goto BP
	}
BQ:
	LI = 0
	m.StepsLeft = b - 1
	LJ = Fn16532(m, cD, d6, 1, LI, d4, LI)
	a = m.M
	b = m.StepsLeft
	aCz = m.ExcPending
	if aCz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16531(m, d6)
	a = m.M
	b = m.StepsLeft
	aCA = m.ExcPending
	if aCA != 0 {
		goto a
	}
	if LJ != 0 {
		b8 = LJ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = 0
	m.StepsLeft = b - 1
	LK = Fn16508(m, cD, d5, b7+24)
	a = m.M
	b = m.StepsLeft
	aCB = m.ExcPending
	if aCB != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	if LK == 0 {
		goto BR
	}
	LM = LK
BS:
	m.StepsLeft = b - 1
	Fn16531(m, gW)
	a = m.M
	b = m.StepsLeft
	aCE = m.ExcPending
	if aCE != 0 {
		goto a
	}
	b8 = LM
	goto h
bv:
	aCJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aCK = *(*int32)(unsafe.Add(a, uint32(cD)+36))
	LO = base.I32_div_u_s(aCJ, aCK)
	gX = d5
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = gX - 1
	if gX == LO+2 {
		gX = nP
		goto es
	}
	if 2 <= uint32(nP) {
		goto BT
	}
	LU = 0
BU:
	if LU == nP {
		gX = nP
		goto es
	}
	m.StepsLeft = b - 1
	aCO = Fn16319(m, gV, 4, gX-1)
	a = m.M
	b = m.StepsLeft
	aCP = m.ExcPending
	if aCP != 0 {
		goto a
	}
	b8 = aCO
	goto h
BM:
	aCk = *(*int32)(unsafe.Add(a, uint32(bM)+52))
	aCl = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	m.StepsLeft = b - 1
	nM = Fn16626(m, aCk, bM, aCl)
	a = m.M
	b = m.StepsLeft
	aCm = m.ExcPending
	if aCm != 0 {
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	aCn = int32(*(*uint8)(unsafe.Add(a, uint32(js)+28)))
	if aCn&32 != 0 {
		goto BV
	}
	m.StepsLeft = b - 1
	Fn16289(m, js)
	a = m.M
	b = m.StepsLeft
	aCq = m.ExcPending
	if aCq != 0 {
		goto a
	}
	if nM == 0 {
		goto bv
	}
	b8 = nM
	goto h
BV:
	nN = *(*int32)(unsafe.Add(a, uint32(js)+20))
	aCo = *(*int32)(unsafe.Add(a, uint32(nN)+144))
	*(*int32)(unsafe.Add(a, uint32(nN)+144)) = js
	*(*int32)(unsafe.Add(a, uint32(js)+16)) = aCo
	aCp = *(*int32)(unsafe.Add(a, uint32(nN)+128))
	*(*int32)(unsafe.Add(a, uint32(nN)+128)) = aCp - 1
	if nM == 0 {
		goto bv
	}
	b8 = nM
	goto h
BN:
	nO = *(*int32)(unsafe.Add(a, uint32(jt)+20))
	aCs = *(*int32)(unsafe.Add(a, uint32(nO)+144))
	*(*int32)(unsafe.Add(a, uint32(nO)+144)) = jt
	*(*int32)(unsafe.Add(a, uint32(jt)+16)) = aCs
	aCt = *(*int32)(unsafe.Add(a, uint32(nO)+128))
	*(*int32)(unsafe.Add(a, uint32(nO)+128)) = aCt - 1
	goto BO
BP:
	*(*int32)(unsafe.Add(a, uint32(d6)+72)) = ur
	*(*int32)(unsafe.Add(a, uint32(d6)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = d5
	aCy = *(*int32)(unsafe.Add(a, uint32(ur)+4))
	*(*int32)(unsafe.Add(a, uint32(d6)+56)) = aCy
	if d5 == 1 {
		goto BW
	}
	LH = 0
BX:
	*(*uint8)(unsafe.Add(a, uint32(d6)+9)) = uint8(LH)
	goto BQ
BW:
	LH = 100
	goto BX
BY:
	aCF = *(*int32)(unsafe.Add(a, uint32(gW)+52))
	aCG = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	m.StepsLeft = b - 1
	LN = Fn16626(m, aCF, gW, aCG)
	a = m.M
	b = m.StepsLeft
	aCH = m.ExcPending
	if aCH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16531(m, gW)
	a = m.M
	b = m.StepsLeft
	aCI = m.ExcPending
	if aCI != 0 {
		goto a
	}
	if LN != 0 {
		b8 = LN
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Lw))) = d5
	goto bv
BR:
	aCC = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	m.StepsLeft = b - 1
	LL = Fn16331(m, aCC)
	a = m.M
	b = m.StepsLeft
	aCD = m.ExcPending
	if aCD != 0 {
		goto a
	}
	if LL == 0 {
		goto BY
	}
	LM = LL
	goto BS
BT:
	LP = 3
	LQ = gX - LP
	aCL = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	aCM = base.I32_div_u_s(aCL, int32(5))
	LR = 1
	aCN = base.I32_rem_u_s(LQ, aCM+LR)
	LS = LQ - aCN
	if LS+LR == LO {
		goto BZ
	}
	LT = 2
B0:
	LU = LT + LS
	goto BU
BZ:
	LT = LP
	goto B0
nl:
	nQ = *(*int32)(unsafe.Add(a, uint32(ju)+20))
	aCU = *(*int32)(unsafe.Add(a, uint32(nQ)+144))
	*(*int32)(unsafe.Add(a, uint32(nQ)+144)) = ju
	*(*int32)(unsafe.Add(a, uint32(ju)+16)) = aCU
	aCV = *(*int32)(unsafe.Add(a, uint32(nQ)+128))
	*(*int32)(unsafe.Add(a, uint32(nQ)+128)) = aCV - 1
	b8 = LV
	goto h
nm:
	us = LY
B1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(us)+8))
	aCZ = *(*int32)(unsafe.Add(a, uint32(LZ)+20))
	if nR == aCZ {
		goto B2
	}
B3:
	L0 = *(*int32)(unsafe.Add(a, uint32(us)))
	if L0 != 0 {
		us = L0
		goto B1
	}
	goto nn
B2:
	*(*int32)(unsafe.Add(a, uint32(LZ)+20)) = LW
	goto B3
no:
	ut = L2
B4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L3 = *(*int32)(unsafe.Add(a, uint32(ut)+8))
	aC0 = *(*int32)(unsafe.Add(a, uint32(L3)+44))
	if nR == aC0 {
		goto B5
	}
B6:
	L5 = *(*int32)(unsafe.Add(a, uint32(ut)))
	if L5 != 0 {
		ut = L5
		goto B4
	}
	goto np
B5:
	*(*int32)(unsafe.Add(a, uint32(L3)+44)) = LW
	goto B6
m1:
	L6 = -1
	goto m2
m3:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 105080
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8557890
	m.StepsLeft = b - 1
	Fn16233(m, 11, 8777808, c+256)
	a = m.M
	b = m.StepsLeft
	aC7 = m.ExcPending
	if aC7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 11
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
m4:
	L9 = uv
	goto m5
m6:
	Mb = L9
	goto m7
m8:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = jv
	aDa = 16400
	*(*uint16)(unsafe.Add(a, uint32(c)+544)) = uint16(aDa)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	Md = jv
	Me = uu
	goto m9
na:
	m.StepsLeft = b - 1
	Fn16353(m, c+528)
	a = m.M
	b = m.StepsLeft
	aDg = m.ExcPending
	if aDg != 0 {
		goto a
	}
	goto nb
nc:
	Mh = Mf + Mg
	goto nd
mX:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	goto mY
mZ:
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(jw)+36))
	aDs = m.G0
	aI = aDs - 112
	m.G0 = aI
	m.StepsLeft = b - 1
	Fn16375(m, gZ)
	a = m.M
	b = m.StepsLeft
	aDt = m.ExcPending
	if aDt != 0 {
		goto a
	}
	nT = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = nT
	*(*int32)(unsafe.Add(a, uint32(aI)+84)) = e
	*(*uint16)(unsafe.Add(a, uint32(aI)+80)) = uint16(nT)
	uw = *(*int32)(unsafe.Add(a, uint32(gZ)+40))
	*(*int32)(unsafe.Add(a, uint32(aI)+72)) = uw
	ux = *(*int32)(unsafe.Add(a, uint32(gZ)+44))
	aDu = *(*int32)(unsafe.Add(a, uint32(gZ)+116))
	aDv = *(*int32)(unsafe.Add(a, uint32(aDu)+60))
	uy = aDv - uw
	if nT < uy {
		goto B7
	}
	Ml = nT
B8:
	Mm = int32(*(*uint16)(unsafe.Add(a, uint32(gZ)+48)))
	if uy < Mm {
		goto B9
	}
	Mn = Mm
Ca:
	if uint32(ux) <= uint32(Mn) {
		goto Cb
	}
	m.StepsLeft = b - 1
	Mo = Fn16376(m, gZ, 0, ux, aI - -64)
	a = m.M
	b = m.StepsLeft
	aDx = m.ExcPending
	if aDx != 0 {
		goto a
	}
	if Mo != 0 {
		jy = Mo
		goto bw
	}
	aDy = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	b9 = aDy
Cc:
	Mp = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	if 0 <= Mp {
		goto Cd
	}
	uz = int32(*(*int8)(unsafe.Add(a, uint32(b9)+1)))
	Mq = uz & 255
	if 0 <= uz {
		goto Ce
	}
	uA = int32(*(*int8)(unsafe.Add(a, uint32(b9)+2)))
	if 0 <= uA {
		goto Cf
	}
	Mr = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	Yj = base.I64_extend_i32_u(Mr) & 255
	if 0 <= Mr {
		ev = Yj
		goto J
	}
	Ms = int32(*(*int8)(unsafe.Add(a, uint32(b9)+3)))
	yu = 255
	Yk = base.I64_extend_i32_u(Ms)&yu ^ (base.I64_extend_i32_u(uz)&yu<<14 ^ base.I64_extend_i32_u(uA)&yu<<7 ^ Yj<<21) ^ 270548992
	if 0 <= Ms {
		ev = Yk
		goto J
	}
	Mt = int32(*(*int8)(unsafe.Add(a, uint32(b9)+4)))
	Yl = base.I64_extend_i32_u(Mt)&255 ^ Yk<<7 ^ 16384
	if 0 <= Mt {
		ev = Yl
		goto J
	}
	Mu = int32(*(*int8)(unsafe.Add(a, uint32(b9)+5)))
	Ym = base.I64_extend_i32_u(Mu)&255 ^ Yl<<7 ^ 16384
	if 0 <= Mu {
		ev = Ym
		goto J
	}
	Mv = int32(*(*int8)(unsafe.Add(a, uint32(b9)+6)))
	Yn = base.I64_extend_i32_u(Mv)&255 ^ Ym<<7 ^ 16384
	if 0 <= Mv {
		ev = Yn
		goto J
	}
	Mw = int32(*(*int8)(unsafe.Add(a, uint32(b9)+7)))
	Yo = base.I64_extend_i32_u(Mw)&255 ^ Yn<<7 ^ 16384
	if 0 <= Mw {
		ev = Yo
		goto J
	}
	aZP = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+8)))
	ev = aZP | Yo<<8 ^ 32768
J:
	if 4294967296 <= uint64(ev) {
		goto Cg
	}
	Mx = base.I32_wrap_i64(ev)
Ch:
	uB = Mx
et:
	*(*int32)(unsafe.Add(a, uint32(aI+108))) = uB
	aDB = *(*int32)(unsafe.Add(a, uint32(aI)+108))
	jx = aDB
Ci:
	if uint32(jx) < 3 {
		goto aw
	}
	aDC = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	if uint32(aDC) < uint32(jx) {
		goto aw
	}
	aDD = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	cj = aDD + jx - 1
	My = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	if 0 <= My {
		goto Cj
	}
	uC = int32(*(*int8)(unsafe.Add(a, uint32(cj)+1)))
	Mz = uC & 255
	if 0 <= uC {
		goto Ck
	}
	uD = int32(*(*int8)(unsafe.Add(a, uint32(cj)+2)))
	if 0 <= uD {
		goto Cl
	}
	MA = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	Yp = base.I64_extend_i32_u(MA) & 255
	if 0 <= MA {
		ew = Yp
		goto K
	}
	MB = int32(*(*int8)(unsafe.Add(a, uint32(cj)+3)))
	yv = 255
	Yq = base.I64_extend_i32_u(MB)&yv ^ (base.I64_extend_i32_u(uC)&yv<<14 ^ base.I64_extend_i32_u(uD)&yv<<7 ^ Yp<<21) ^ 270548992
	if 0 <= MB {
		ew = Yq
		goto K
	}
	MC = int32(*(*int8)(unsafe.Add(a, uint32(cj)+4)))
	Yr = base.I64_extend_i32_u(MC)&255 ^ Yq<<7 ^ 16384
	if 0 <= MC {
		ew = Yr
		goto K
	}
	MD = int32(*(*int8)(unsafe.Add(a, uint32(cj)+5)))
	Ys = base.I64_extend_i32_u(MD)&255 ^ Yr<<7 ^ 16384
	if 0 <= MD {
		ew = Ys
		goto K
	}
	ME = int32(*(*int8)(unsafe.Add(a, uint32(cj)+6)))
	Yt = base.I64_extend_i32_u(ME)&255 ^ Ys<<7 ^ 16384
	if 0 <= ME {
		ew = Yt
		goto K
	}
	MF = int32(*(*int8)(unsafe.Add(a, uint32(cj)+7)))
	Yu = base.I64_extend_i32_u(MF)&255 ^ Yt<<7 ^ 16384
	if 0 <= MF {
		ew = Yu
		goto K
	}
	aZQ = int64(*(*uint8)(unsafe.Add(a, uint32(cj)+8)))
	ew = aZQ | Yu<<8 ^ 32768
K:
	if 4294967296 <= uint64(ew) {
		goto Cm
	}
	MG = base.I32_wrap_i64(ew)
Cn:
	uE = MG
eu:
	*(*int32)(unsafe.Add(a, uint32(aI+104))) = uE
	aDG = *(*int32)(unsafe.Add(a, uint32(aI)+104))
	d7 = aDG
Co:
	if base.B2i32(d7 == 7)|base.B2i32(uint32(d7-10) < 4294967287) != 0 {
		goto aw
	}
	MH = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[4]))))
	if uint32(MH) < uint32(jx+MI) {
		goto aw
	}
	aDH = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	aD = aDH + (MH - MI)
	aL = aI + 24
	switch d7 {
	case 0, 11:
		goto Cp
	case 1:
		goto Cq
	case 2:
		goto Cr
	case 3:
		goto Cs
	case 4:
		goto Ct
	case 5:
		goto Cu
	case 6:
		goto Cv
	case 7:
		goto Cw
	case 8, 9:
		goto Cx
	case 10:
		goto Cy
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aD
	uF = 1
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = int32(uint32(d7-12) >> (uint(uF) % 32))
	aDY = int32(*(*uint16)(unsafe.Add(a, uint32(d7&uF<<(uint(uF)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDY)
l:
	a0c = *(*int64)(unsafe.Add(a, uint32(aI)+24))
	*(*int64)(unsafe.Add(a, uint32(c+528))) = a0c
	uG = 0
	aDZ = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	if aDZ == uG {
		jy = uG
		goto bw
	}
	m.StepsLeft = b - 1
	Fn16353(m, aI - -64)
	a = m.M
	b = m.StepsLeft
	aD0 = m.ExcPending
	if aD0 != 0 {
		goto a
	}
	jy = uG
bw:
	m.G0 = aI + 112
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = jy
	if jy != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aD4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aD4 == 143 {
		goto Cz
	}
	aD9 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aEa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nU = aD9 + aEa*40
	aEb = int32(*(*uint8)(unsafe.Add(a, uint32(nU)+17)))
	if aEb&144 != 0 {
		goto CA
	}
	aEd = 4
	*(*uint16)(unsafe.Add(a, uint32(nU)+16)) = uint16(aEd)
CB:
	a0e = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(nU))) = a0e
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
B7:
	Ml = uy
	goto B8
B9:
	Mn = Ml
	goto Ca
Cb:
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = ux
	aDw = 16400
	*(*uint16)(unsafe.Add(a, uint32(aI)+80)) = uint16(aDw)
	b9 = uw
	goto Cc
aw:
	aD1 = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	if aD1 != 0 {
		goto CC
	}
CD:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 94242
	*(*int32)(unsafe.Add(a, uint32(aI))) = 8557890
	MP = 11
	m.StepsLeft = b - 1
	Fn16233(m, MP, 8777808, aI)
	a = m.M
	b = m.StepsLeft
	aD3 = m.ExcPending
	if aD3 != 0 {
		goto a
	}
	jy = MP
	goto bw
Cd:
	jx = Mp & 255
	goto Ci
Ce:
	aDz = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	uB = aDz&127<<7 | Mq
	goto et
Cf:
	aDA = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	uB = uA&255 | (Mq<<7&16256 | aDA&127<<14)
	goto et
Cg:
	Mx = -1
	goto Ch
Cj:
	d7 = My & 255
	goto Co
Ck:
	aDE = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	uE = aDE&127<<7 | Mz
	goto eu
Cl:
	aDF = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	uE = uD&255 | (Mz<<7&16256 | aDF&127<<14)
	goto eu
Cm:
	MG = -1
	goto Cn
Cx:
	aDX = 4
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDX)
	*(*int64)(unsafe.Add(a, uint32(aL))) = base.I64_extend_i32_u(d7 - 8)
	goto l
Cw:
	aZ4 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+7)))
	aZ5 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	aZ6 = int64(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aZ7 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	aZ8 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+3)))
	aZ9 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	a0a = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+5)))
	a0b = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+6)))
	yw = aZ4 + (aZ5<<48 | aZ6<<56 | aZ7<<40 | aZ8<<32 | aZ9<<24 | a0a<<16 | a0b<<8)
	*(*int64)(unsafe.Add(a, uint32(aL))) = yw
	MM = 8
	if yw&4503599627370495 != 0 {
		goto CE
	}
	MN = MM
CF:
	Yv = 9218868437227405312
	if yw&Yv != Yv {
		goto CG
	}
	MO = MN
CH:
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(MO)
	goto l
Cv:
	aZW = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+7)))
	aZX = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+6)))
	aZY = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+5)))
	aZZ = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	aZ0 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+3)))
	aZ1 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	aZ2 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	aZ3 = int64(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aDW = 4
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDW)
	*(*int64)(unsafe.Add(a, uint32(aL))) = aZW + (aZ2<<48 | aZ3<<56 | aZ1<<40 | aZ0<<32 | aZZ<<24 | aZY<<16 | aZX<<8)
	goto l
Cu:
	aDT = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	aDU = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	aZS = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+5)))
	aZT = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	aZU = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+3)))
	aZV = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	aDV = 4
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDV)
	*(*int64)(unsafe.Add(a, uint32(aL))) = aZS | (aZU<<16 | aZV<<24 | aZT<<8) | base.I64_extend_i32_u(aDT|aDU<<8)<<32
	goto l
Ct:
	MK = *(*int32)(unsafe.Add(a, uint32(aD)))
	aDS = 4
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDS)
	ML = 16711935
	*(*int64)(unsafe.Add(a, uint32(aL))) = base.I64_extend_i32_s(base.I32_rotr(MK, int32(24))&ML | base.I32_rotr(MK&ML, int32(8)))
	goto l
Cs:
	aDO = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	aDP = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	aDQ = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	aDR = 4
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDR)
	*(*int64)(unsafe.Add(a, uint32(aL))) = base.I64_extend_i32_s(aDO | (aDP<<8 | aDQ<<16))
	goto l
Cr:
	aDL = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	aDM = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	aDN = 4
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDN)
	*(*int64)(unsafe.Add(a, uint32(aL))) = base.I64_extend_i32_s(aDL | aDM<<8)
	goto l
Cq:
	aZR = int64(*(*int8)(unsafe.Add(a, uint32(aD))))
	aDK = 4
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDK)
	*(*int64)(unsafe.Add(a, uint32(aL))) = aZR
	goto l
Cp:
	aDJ = 1
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDJ)
	goto l
Cy:
	MJ = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = MJ
	aDI = 1025
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(aDI)
	*(*int32)(unsafe.Add(a, uint32(aL))) = MJ
	goto l
CE:
	MN = 1
	goto CF
CG:
	MO = MM
	goto CH
CC:
	m.StepsLeft = b - 1
	Fn16353(m, aI - -64)
	a = m.M
	b = m.StepsLeft
	aD2 = m.ExcPending
	if aD2 != 0 {
		goto a
	}
	goto CD
Cz:
	aD5 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aD6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(aD5+aD6<<2)))
	a0d = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(jz)+56)) = a0d
	aD7 = 256
	*(*uint16)(unsafe.Add(a, uint32(jz)+2)) = uint16(aD7)
	*(*int32)(unsafe.Add(a, uint32(jz)+24)) = 0
	aD8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jz)+8)) = aD8
	*(*int32)(unsafe.Add(a, uint32(jz)+32)) = jw
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
CA:
	m.StepsLeft = b - 1
	Fn16563(m, nU)
	a = m.M
	b = m.StepsLeft
	aEc = m.ExcPending
	if aEc != 0 {
		goto a
	}
	goto CB
m0:
	m.StepsLeft = b - 1
	Fn16300(m, uH)
	a = m.M
	b = m.StepsLeft
	aEg = m.ExcPending
	if aEg != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
cF:
	MU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if MU == 0 {
		goto ev
	}
	uI = k + MU*40
	MV = c + 512
	MW = 0
	aEv = m.G0
	bT = aEv - 48
	m.G0 = bT
	m.StepsLeft = b - 1
	Fn16375(m, dq)
	a = m.M
	b = m.StepsLeft
	aEw = m.ExcPending
	if aEw != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(dq)+44))
	aEx = *(*int32)(unsafe.Add(a, uint32(uI)+12))
	if g0 != aEx {
		nW = MW
		goto bx
	}
	aEy = int32(*(*uint8)(unsafe.Add(a, uint32(uI)+16)))
	if aEy&16 == 0 {
		nW = MW
		goto bx
	}
	kz = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+16)) = kz
	*(*int64)(unsafe.Add(a, uint32(bT)+40)) = kz
	*(*int64)(unsafe.Add(a, uint32(bT)+32)) = kz
	*(*int64)(unsafe.Add(a, uint32(bT)+24)) = kz
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = kz
	uJ = *(*int32)(unsafe.Add(a, uint32(dq)+40))
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = uJ
	aEz = *(*int32)(unsafe.Add(a, uint32(dq)+116))
	aEA = *(*int32)(unsafe.Add(a, uint32(aEz)+60))
	uK = aEA - uJ
	MX = 0
	if MX < uK {
		goto CI
	}
	MY = MX
CJ:
	MZ = int32(*(*uint16)(unsafe.Add(a, uint32(dq)+48)))
	if uK < MZ {
		goto CK
	}
	M0 = MZ
CL:
	if uint32(g0) <= uint32(M0) {
		goto CM
	}
	m.StepsLeft = b - 1
	M1 = Fn16376(m, dq, 0, g0, bT+8)
	a = m.M
	b = m.StepsLeft
	aEC = m.ExcPending
	if aEC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(MV))) = M1
	if M1 != 0 {
		uQ = 1
		goto CN
	}
	aED = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	M2 = aED
CO:
	aEE = *(*int32)(unsafe.Add(a, uint32(uI)+8))
	uL = 0
	if g0 == uL {
		uP = uL
		goto ew
	}
	uM = aEE
	uN = M2
	M3 = g0
CP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(uM))))
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(uN))))
	if M4 == M5 {
		goto CQ
	}
	uP = M4 - M5
ew:
	uQ = base.B2i32(uP == 0)
CN:
	aEF = *(*int32)(unsafe.Add(a, uint32(bT)+32))
	if aEF == 0 {
		nW = uQ
		goto bx
	}
	m.StepsLeft = b - 1
	Fn16353(m, bT+8)
	a = m.M
	b = m.StepsLeft
	aEG = m.ExcPending
	if aEG != 0 {
		goto a
	}
	nW = uQ
bx:
	m.G0 = bT + 48
	if nW == 0 {
		goto ev
	}
	aEH = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aEH != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aEI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	uR = k + aEI*40
	aEJ = int32(*(*uint8)(unsafe.Add(a, uint32(uR)+17)))
	if aEJ&144 != 0 {
		goto CR
	}
	aEL = 1
	*(*uint16)(unsafe.Add(a, uint32(uR)+16)) = uint16(aEL)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
mW:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 104856
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 8557873
	m.StepsLeft = b - 1
	Fn16233(m, 779, 8777808, c+240)
	a = m.M
	b = m.StepsLeft
	aEu = m.ExcPending
	if aEu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 779
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
ev:
	m.StepsLeft = b - 1
	M7 = Fn16588(m, dq, 4)
	a = m.M
	b = m.StepsLeft
	aEM = m.ExcPending
	if aEM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = M7
	if M7 != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(nV)+24)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
CI:
	MY = uK
	goto CJ
CK:
	M0 = MY
	goto CL
CM:
	*(*int32)(unsafe.Add(a, uint32(MV))) = 0
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = g0
	aEB = 16400
	*(*uint16)(unsafe.Add(a, uint32(bT)+24)) = uint16(aEB)
	M2 = uJ
	goto CO
CQ:
	uO = 1
	M6 = M3 - uO
	if M6 != 0 {
		uM = uM + uO
		uN = uN + uO
		M3 = M6
		goto CP
	}
	uP = uL
	goto ew
CR:
	m.StepsLeft = b - 1
	Fn16300(m, uR)
	a = m.M
	b = m.StepsLeft
	aEK = m.ExcPending
	if aEK != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
mJ:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	goto mK
mL:
	cE = M9 + 1
	uS = int32(*(*int8)(unsafe.Add(a, uint32(cE)+1)))
	Nc = uS & 255
	if 0 <= uS {
		goto CS
	}
	uT = int32(*(*int8)(unsafe.Add(a, uint32(cE)+2)))
	if 0 <= uT {
		goto CT
	}
	Nd = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	Yw = base.I64_extend_i32_u(Nd) & 255
	if 0 <= Nd {
		ex = Yw
		goto L
	}
	Ne = int32(*(*int8)(unsafe.Add(a, uint32(cE)+3)))
	yx = 255
	Yx = base.I64_extend_i32_u(Ne)&yx ^ (base.I64_extend_i32_u(uS)&yx<<14 ^ base.I64_extend_i32_u(uT)&yx<<7 ^ Yw<<21) ^ 270548992
	if 0 <= Ne {
		ex = Yx
		goto L
	}
	Nf = int32(*(*int8)(unsafe.Add(a, uint32(cE)+4)))
	Yy = base.I64_extend_i32_u(Nf)&255 ^ Yx<<7 ^ 16384
	if 0 <= Nf {
		ex = Yy
		goto L
	}
	Ng = int32(*(*int8)(unsafe.Add(a, uint32(cE)+5)))
	Yz = base.I64_extend_i32_u(Ng)&255 ^ Yy<<7 ^ 16384
	if 0 <= Ng {
		ex = Yz
		goto L
	}
	Nh = int32(*(*int8)(unsafe.Add(a, uint32(cE)+6)))
	YA = base.I64_extend_i32_u(Nh)&255 ^ Yz<<7 ^ 16384
	if 0 <= Nh {
		ex = YA
		goto L
	}
	Ni = int32(*(*int8)(unsafe.Add(a, uint32(cE)+7)))
	YB = base.I64_extend_i32_u(Ni)&255 ^ YA<<7 ^ 16384
	if 0 <= Ni {
		ex = YB
		goto L
	}
	a0g = int64(*(*uint8)(unsafe.Add(a, uint32(cE)+8)))
	ex = a0g | YB<<8 ^ 32768
L:
	if 4294967296 <= uint64(ex) {
		goto CU
	}
	Nj = base.I32_wrap_i64(ex)
CV:
	uU = Nj
ex:
	*(*int32)(unsafe.Add(a, uint32(c+528))) = uU
	aEV = *(*int32)(unsafe.Add(a, uint32(c)+528))
	jA = aEV
	goto mM
CS:
	aET = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	uU = aET&127<<7 | Nc
	goto ex
CT:
	aEU = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	uU = uT&255 | (Nc<<7&16256 | aEU&127<<14)
	goto ex
CU:
	Nj = -1
	goto CV
mN:
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+68)))
	if jA != 7 {
		aEX = Nk & 5
		*(*uint8)(unsafe.Add(a, uint32(aB)+68)) = uint8(aEX)
		goto aT
	}
	aEW = Nk & 4
	*(*uint8)(unsafe.Add(a, uint32(aB)+68)) = uint8(aEW)
	goto aT
mO:
	aEY = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+68)))
	aEZ = aEY & 2
	*(*uint8)(unsafe.Add(a, uint32(aB)+68)) = uint8(aEZ)
	goto aT
mQ:
	YF = int64(*(*int32)(unsafe.Add(a, uint32(aB)+56)))
	if YF == 0 {
		e8 = g1
		goto T
	}
	if base.I64_extend_i32_s(uV) < YE+YF {
		goto cC
	}
	e8 = g1
	goto T
mR:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = nY
	goto mS
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 7
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
mT:
	uW = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	No = *(*int32)(unsafe.Add(a, uint32(aB)+56))
	Np = No + Nn
	Nq = *(*int32)(unsafe.Add(a, uint32(aB)+60))
	if Np <= Nq {
		goto CW
	}
	yy = base.I64_extend_i32_s(Np)
	YH = base.I64_extend_i32_s(Nq)
CX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = YH << 1
	if pB < yy {
		YH = pB
		goto CX
	}
	YI = int64(*(*int32)(unsafe.Add(a, uint32(aB)+4)))
	if pB < YI {
		goto CY
	}
	yz = YI
CZ:
	if yy < yz {
		goto C0
	}
	yA = yy
C1:
	m.StepsLeft = b - 1
	n0 = Fn16246(m, nZ, yA)
	a = m.M
	b = m.StepsLeft
	aE6 = m.ExcPending
	if aE6 != 0 {
		goto a
	}
	if n0 == 0 {
		goto cD
	}
	if uW != 0 {
		goto C2
	}
	uX = -1
C3:
	if uX < 0 {
		goto C4
	}
	Nr = uX + n0
	*(*int32)(unsafe.Add(a, uint32(aB)+40)) = Nr
	Ns = Nr
C5:
	*(*uint32)(unsafe.Add(a, uint32(aB)+60)) = uint32(yA)
	*(*int32)(unsafe.Add(a, uint32(aB)+44)) = n0
	aE8 = *(*int32)(unsafe.Add(a, uint32(aB)+56))
	uY = aE8
	uZ = n0
	u0 = Ns
C6:
	*(*int32)(unsafe.Add(a, uint32(aB)+56)) = uY + (nX+15)&-8
	u1 = uY + uZ
	if u0 == 0 {
		jB = u1
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(u1)+4)) = u0 - uZ
	jB = u1
	goto cE
CW:
	uY = No
	uZ = nZ
	u0 = uW
	goto C6
CY:
	yz = pB
	goto CZ
C0:
	yA = yz
	goto C1
C2:
	uX = uW - nZ
	goto C3
C4:
	aE7 = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	Ns = aE7
	goto C5
mU:
	aFb = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	base.MemoryCopy(m, jB+8, aFb, Nt)
	goto mV
mD:
	a0j = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = a0j + 1
	goto mE
mF:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	u4 = Nu
	goto mG
mH:
	aFn = *(*int32)(unsafe.Add(a, uint32(u3)+28))
	Nw = aFn
	goto mI
mC:
	aFE = NA - 1
	*(*uint16)(unsafe.Add(a, uint32(d8)+70)) = uint16(aFE)
	u8 = u5
	goto cA
mz:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	aFI = *(*int32)(unsafe.Add(a, uint32(g3)+20))
	m.StepsLeft = b - 1
	u6 = Fn16592(m, aFI, c+528)
	a = m.M
	b = m.StepsLeft
	aFJ = m.ExcPending
	if aFJ != 0 {
		goto a
	}
	if u6 != 0 {
		g4 = u6
		g5 = g2
		goto ae
	}
	aFK = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if aFK == 0 {
		g4 = u6
		g5 = g2
		goto ae
	}
	goto cy
mA:
	ck = u7
C7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NC = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	aFN = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(aFN) <= uint32(ck) {
		goto ey
	}
	aFO = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(aFO) <= uint32(ck) {
		goto C8
	}
	aFQ = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(ck) < uint32(aFQ) {
		goto ey
	}
	aFR = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aFR
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = ck
by:
	if NC != 0 {
		ck = NC
		goto C7
	}
	goto mB
ey:
	aFS = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if aFS != 0 {
		goto C9
	}
	aFU = *(*int32)(unsafe.Add(a, _consts[13]))
	if aFU != 0 {
		goto Da
	}
Db:
	aF2 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aF2].(func(*base.Module, int32))(m, ck)
	a = m.M
	b = m.StepsLeft
	aF3 = m.ExcPending
	if aF3 != 0 {
		goto a
	}
	goto by
C8:
	aFP = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aFP
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = ck
	goto by
C9:
	m.StepsLeft = b - 1
	Fn16238(m, e, ck)
	a = m.M
	b = m.StepsLeft
	aFT = m.ExcPending
	if aFT != 0 {
		goto a
	}
	goto by
Da:
	aFV = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aFW = m.T0[aFV].(func(*base.Module, int32) int32)(m, ck)
	a = m.M
	b = m.StepsLeft
	aFX = m.ExcPending
	if aFX != 0 {
		goto a
	}
	aFY = 13710252
	aFZ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aFZ - aFW
	aF0 = 13710288
	aF1 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aF1 - 1
	goto Db
mx:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
my:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = n2
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
ez:
	*(*int32)(unsafe.Add(a, uint32(vl)+512)) = vm
	fa = OM
	ea = vl
	oa = vm
	eb = ON
	fb = OO
	g8 = OP
	g9 = OQ
	fc = OR
	ob = OS
	ha = OT
	hb = OU
	fd = OV
	hc = OW
	hd = OX
	he = OY
	hf = OZ
	hg = O0
	hh = O1
	fE = YV
	fF = YW
	goto aS
eA:
	*(*int32)(unsafe.Add(a, uint32(vk)+504)) = 0
	OM = Ov
	vl = vk
	vm = Ow
	ON = Ox
	OO = Oy
	OP = Oz
	OQ = OA
	OR = OB
	OS = OC
	OT = OD
	OU = OE
	OV = OF
	OW = OG
	OX = OH
	OY = OI
	OZ = OJ
	O0 = OK
	O1 = OL
	YV = YT
	YW = YU
	goto ez
M:
	m.StepsLeft = b - 1
	Fn16553(m, g6)
	a = m.M
	b = m.StepsLeft
	aHr = m.ExcPending
	if aHr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16553(m, NP)
	a = m.M
	b = m.StepsLeft
	aHs = m.ExcPending
	if aHs != 0 {
		goto a
	}
	Ov = f
	vk = c
	Ow = g7
	Ox = d
	Oy = e
	Oz = k
	OA = l
	OB = g
	OC = cW
	OD = n
	OE = u
	OF = i
	OG = t
	OH = o
	OI = p
	OJ = q
	OK = r
	OL = s
	YT = j
	YU = h
	goto eA
eB:
	g6 = 0
	g7 = 7
	goto M
eC:
	g6 = 0
	g7 = 7
	goto M
ax:
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if n9 == 0 {
		g6 = bU
		g7 = jD
		goto M
	}
	aHf = *(*int32)(unsafe.Add(a, uint32(n9)+4))
	m.StepsLeft = b - 1
	Fn16553(m, aHf)
	a = m.M
	b = m.StepsLeft
	aHg = m.ExcPending
	if aHg != 0 {
		goto a
	}
	aHh = *(*int32)(unsafe.Add(a, _consts[13]))
	if aHh != 0 {
		goto Dc
	}
Dd:
	aHp = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aHp].(func(*base.Module, int32))(m, n9)
	a = m.M
	b = m.StepsLeft
	aHq = m.ExcPending
	if aHq != 0 {
		goto a
	}
	g6 = bU
	g7 = jD
	goto M
mw:
	aGi = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+64)))
	if aGi == 0 {
		goto De
	}
	m.StepsLeft = b - 1
	NM = Fn16589(m, cX)
	a = m.M
	b = m.StepsLeft
	aGl = m.ExcPending
	if aGl != 0 {
		goto a
	}
	if NM != 0 {
		OM = f
		vl = c
		vm = NM
		ON = d
		OO = e
		OP = k
		OQ = l
		OR = g
		OS = cW
		OT = n
		OU = u
		OV = i
		OW = t
		OX = o
		OY = p
		OZ = q
		O0 = r
		O1 = s
		YV = j
		YW = h
		goto ez
	}
	NN = cX + 72
	aGm = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+67)))
	if aGm == 0 {
		goto Df
	}
	NO = 0
	NP = NO
	u9 = NO
Dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 0
	e9 = NN + u9*88
	va = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if 17 <= va {
		goto Dh
	}
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = 0
	m.StepsLeft = b - 1
	Or = Fn16595(m, e9, va, c+528, c+520)
	a = m.M
	b = m.StepsLeft
	aG8 = m.ExcPending
	if aG8 != 0 {
		goto a
	}
	Os = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if Or != 0 {
		g6 = Os
		g7 = Or
		goto M
	}
	n8 = Os
eD:
	Ot = u9 + 1
	aG9 = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+67)))
	if uint32(Ot) < uint32(aG9) {
		NP = n8
		u9 = Ot
		goto Dg
	}
	vj = n8
Di:
	m.StepsLeft = b - 1
	aHa = Fn16597(m, NN, vj)
	a = m.M
	b = m.StepsLeft
	aHb = m.ExcPending
	if aHb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+20)) = vj
	Ov = f
	vk = c
	Ow = aHa
	Ox = d
	Oy = e
	Oz = k
	OA = l
	OB = g
	OC = cW
	OD = n
	OE = u
	OF = i
	OG = t
	OH = o
	OI = p
	OJ = q
	OK = r
	OL = s
	YT = j
	YU = h
	goto eA
De:
	aGj = *(*int32)(unsafe.Add(a, uint32(cX)+40))
	if aGj == 0 {
		goto Dj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = 0
	m.StepsLeft = b - 1
	NL = Fn16594(m, cX+72, cX+40)
	a = m.M
	b = m.StepsLeft
	aGk = m.ExcPending
	if aGk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = NL
	fa = f
	ea = c
	oa = NL
	eb = d
	fb = e
	g8 = k
	g9 = l
	fc = g
	ob = cW
	ha = n
	hb = u
	fd = i
	hc = t
	hd = o
	he = p
	hf = q
	hg = r
	hh = s
	fE = j
	fF = h
	goto aS
Dj:
	NK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = NK
	fa = f
	ea = c
	oa = NK
	eb = d
	fb = e
	g8 = k
	g9 = l
	fc = g
	ob = cW
	ha = n
	hb = u
	fd = i
	hc = t
	hd = o
	he = p
	hf = q
	hg = r
	hh = s
	fE = j
	fF = h
	goto aS
Df:
	vj = 0
	goto Di
Dh:
	jC = 0
	NQ = -1
	YJ = 16
Dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NR = 1
	n3 = NQ + NR
	YK = YJ << 4
	if YK < base.I64_extend_i32_s(va) {
		jC = jC + NR
		NQ = n3
		YJ = YK
		goto Dk
	}
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = 0
	NS = *(*int32)(unsafe.Add(a, _consts[37]))
	if NS != 0 {
		goto Dl
	}
Dm:
	aGp = *(*int32)(unsafe.Add(a, _consts[13]))
	if aGp != 0 {
		goto Dn
	}
	aGD = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	NU = m.T0[aGD].(func(*base.Module, int32) int32)(m, 976)
	a = m.M
	b = m.StepsLeft
	aGE = m.ExcPending
	if aGE != 0 {
		goto a
	}
	if NU == 0 {
		goto eC
	}
	bU = NU
eE:
	vd = 0
	NV = bU + 16
	base.MemoryFill(m, NV, vd, int32(960))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = NV
	*(*int64)(unsafe.Add(a, uint32(bU))) = 16
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bU + 912
	NW = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if NW <= vd {
		n8 = bU
		goto eD
	}
	NX = 7
	NY = NW
	n5 = vd
	ve = 0
Do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = 0
	NZ = 16
	N0 = NY - ve
	if NZ <= N0 {
		goto Dp
	}
	N1 = N0
Dq:
	m.StepsLeft = b - 1
	N2 = Fn16595(m, e9, N1, c+528, c+516)
	a = m.M
	b = m.StepsLeft
	aGF = m.ExcPending
	if aGF != 0 {
		goto a
	}
	if N2 != 0 {
		g6 = bU
		g7 = N2
		goto M
	}
	aGG = *(*int32)(unsafe.Add(a, uint32(c)+516))
	m.StepsLeft = b - 1
	n6 = Fn16596(m, e9, aGG, c+640)
	a = m.M
	b = m.StepsLeft
	aGH = m.ExcPending
	if aGH != 0 {
		goto a
	}
	if n3 != 0 {
		goto Dr
	}
	if n6 != 0 {
		jD = n6
		goto ax
	}
	Oo = bU
Ds:
	aG6 = *(*int32)(unsafe.Add(a, uint32(Oo)+12))
	aG7 = *(*int32)(unsafe.Add(a, uint32(c)+640))
	*(*int32)(unsafe.Add(a, uint32(aG6+n5&15*56)+48)) = aG7
	Op = ve + 16
	Oq = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if Op < Oq {
		NY = Oq
		n5 = n5 + 1
		ve = Op
		goto Do
	}
	n8 = bU
	goto eD
Dl:
	m.StepsLeft = b - 1
	aGn = m.T0[NS].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	aGo = m.ExcPending
	if aGo != 0 {
		goto a
	}
	if aGn != 0 {
		goto eB
	}
	goto Dm
Dn:
	aGq = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	NT = m.T0[aGq].(func(*base.Module, int32) int32)(m, 976)
	a = m.M
	b = m.StepsLeft
	aGr = m.ExcPending
	if aGr != 0 {
		goto a
	}
	aGs = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(aGs) <= 975 {
		goto Dt
	}
Du:
	YL = *(*int64)(unsafe.Add(a, _consts[27]))
	if YL <= 0 {
		goto bz
	}
	YM = int64(*(*uint32)(unsafe.Add(a, _consts[28])))
	YN = base.I64_extend_i32_s(NT)
	if YL-YN <= YM {
		goto Dv
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
bz:
	aGt = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	n4 = m.T0[aGt].(func(*base.Module, int32) int32)(m, NT)
	a = m.M
	b = m.StepsLeft
	aGu = m.ExcPending
	if aGu != 0 {
		goto a
	}
	if n4 == 0 {
		goto eC
	}
	aGv = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aGw = m.T0[aGv].(func(*base.Module, int32) int32)(m, n4)
	a = m.M
	b = m.StepsLeft
	aGx = m.ExcPending
	if aGx != 0 {
		goto a
	}
	aGy = *(*int32)(unsafe.Add(a, _consts[28]))
	vb = aGw + aGy
	*(*int32)(unsafe.Add(a, _consts[28])) = vb
	aGz = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aGz) < uint32(vb) {
		goto Dw
	}
Dx:
	aGA = 13710288
	aGB = *(*int32)(unsafe.Add(a, _consts[31]))
	vc = aGB + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = vc
	aGC = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(vc) <= uint32(aGC) {
		bU = n4
		goto eE
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = vc
	bU = n4
	goto eE
Dt:
	*(*int32)(unsafe.Add(a, _consts[26])) = 976
	goto Du
Dv:
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	YO = *(*int64)(unsafe.Add(a, _consts[33]))
	if YO == 0 {
		goto bz
	}
	if YO-YN <= YM {
		goto eB
	}
	goto bz
Dw:
	*(*int32)(unsafe.Add(a, _consts[30])) = vb
	goto Dx
Dp:
	N1 = NZ
	goto Dq
Dr:
	if 7 <= uint32(n3-1) {
		goto Dy
	}
	N5 = 1
Dz:
	N6 = N5
	N7 = jC & NX
DA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N8 = N6 << 4
	N9 = N7 - 1
	if N9 != 0 {
		N6 = N8
		N7 = N9
		goto DA
	}
	Oa = N8
DB:
	if n6 != 0 {
		jD = n6
		goto ax
	}
	vg = Oa
	Ob = bU
	Oc = jC
DC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGI = *(*int32)(unsafe.Add(a, uint32(Ob)+12))
	aGJ = base.I32_div_s(n5, vg)
	aGK = base.I32_rem_s(aGJ, int32(16))
	Od = aGI + aGK*56
	Oe = *(*int32)(unsafe.Add(a, uint32(Od)+48))
	if Oe == 0 {
		goto DD
	}
	Ol = Oe
DE:
	aG5 = base.I32_div_s(vg, int32(16))
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)+4))
	On = Oc - 1
	if On != 0 {
		vg = aG5
		Ob = Om
		Oc = On
		goto DC
	}
	Oo = Om
	goto Ds
Dy:
	N3 = jC & -8
DF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N4 = N3 - 8
	if N4 != 0 {
		N3 = N4
		goto DF
	}
	vf = 0
	if n3&NX == vf {
		Oa = vf
		goto DB
	}
	N5 = vf
	goto Dz
DD:
	Of = *(*int32)(unsafe.Add(a, _consts[37]))
	if Of != 0 {
		goto DG
	}
DH:
	aGN = *(*int32)(unsafe.Add(a, _consts[13]))
	if aGN != 0 {
		goto DI
	}
	aG1 = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Oh = m.T0[aG1].(func(*base.Module, int32) int32)(m, 976)
	a = m.M
	b = m.StepsLeft
	aG2 = m.ExcPending
	if aG2 != 0 {
		goto a
	}
	if Oh != 0 {
		d9 = Oh
		goto bA
	}
bB:
	jD = 7
	goto ax
bA:
	Oi = d9 + 16
	base.MemoryFill(m, Oi, int32(0), int32(960))
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = Oi
	*(*int64)(unsafe.Add(a, uint32(d9))) = 16
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = d9 + 912
	Oj = Od + 48
	m.StepsLeft = b - 1
	Ok = Fn16596(m, e9, d9, Oj)
	a = m.M
	b = m.StepsLeft
	aG3 = m.ExcPending
	if aG3 != 0 {
		goto a
	}
	if Ok != 0 {
		jD = Ok
		goto ax
	}
	aG4 = *(*int32)(unsafe.Add(a, uint32(Oj)))
	Ol = aG4
	goto DE
DG:
	m.StepsLeft = b - 1
	aGL = m.T0[Of].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	aGM = m.ExcPending
	if aGM != 0 {
		goto a
	}
	if aGL != 0 {
		goto bB
	}
	goto DH
DI:
	aGO = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Og = m.T0[aGO].(func(*base.Module, int32) int32)(m, 976)
	a = m.M
	b = m.StepsLeft
	aGP = m.ExcPending
	if aGP != 0 {
		goto a
	}
	aGQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(aGQ) <= 975 {
		goto DJ
	}
DK:
	YP = *(*int64)(unsafe.Add(a, _consts[27]))
	if YP <= 0 {
		goto eF
	}
	YQ = int64(*(*uint32)(unsafe.Add(a, _consts[28])))
	YR = base.I64_extend_i32_s(Og)
	if YP-YR <= YQ {
		goto DL
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
eF:
	aGR = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	n7 = m.T0[aGR].(func(*base.Module, int32) int32)(m, Og)
	a = m.M
	b = m.StepsLeft
	aGS = m.ExcPending
	if aGS != 0 {
		goto a
	}
	if n7 == 0 {
		goto bB
	}
	aGT = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aGU = m.T0[aGT].(func(*base.Module, int32) int32)(m, n7)
	a = m.M
	b = m.StepsLeft
	aGV = m.ExcPending
	if aGV != 0 {
		goto a
	}
	aGW = *(*int32)(unsafe.Add(a, _consts[28]))
	vh = aGU + aGW
	*(*int32)(unsafe.Add(a, _consts[28])) = vh
	aGX = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aGX) < uint32(vh) {
		goto DM
	}
DN:
	aGY = 13710288
	aGZ = *(*int32)(unsafe.Add(a, _consts[31]))
	vi = aGZ + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = vi
	aG0 = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(vi) <= uint32(aG0) {
		d9 = n7
		goto bA
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = vi
	d9 = n7
	goto bA
DJ:
	*(*int32)(unsafe.Add(a, _consts[26])) = 976
	goto DK
DL:
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	YS = *(*int64)(unsafe.Add(a, _consts[33]))
	if base.B2i32(YS == 0)|base.B2i32(YQ < YS-YR) != 0 {
		goto eF
	}
	goto bB
DM:
	*(*int32)(unsafe.Add(a, _consts[30])) = vh
	goto DN
Dc:
	aHi = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aHj = m.T0[aHi].(func(*base.Module, int32) int32)(m, n9)
	a = m.M
	b = m.StepsLeft
	aHk = m.ExcPending
	if aHk != 0 {
		goto a
	}
	aHl = 13710252
	aHm = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aHm - aHj
	aHn = 13710288
	aHo = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aHo - 1
	goto Dd
mu:
	O4 = 0
	aHz = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	if aHz != 0 {
		goto DO
	}
	O5 = *(*int32)(unsafe.Add(a, uint32(hi)+116))
	aHA = int32(*(*uint8)(unsafe.Add(a, uint32(O5)+8)))
	if aHA == 0 {
		goto DP
	}
	yB = int64(*(*uint16)(unsafe.Add(a, uint32(O5)+24)))
	jE = int32(*(*int8)(unsafe.Add(a, uint32(hi)+68)))
	if jE <= 0 {
		yD = yB
		goto eG
	}
	if 4 <= uint32(jE) {
		goto DQ
	}
	O8 = O4
	YY = yB
DR:
	vo = O8<<2 + hi + 120
	O9 = jE & 3
	YZ = YY
DS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHF = *(*int32)(unsafe.Add(a, uint32(vo)))
	a0p = int64(*(*uint16)(unsafe.Add(a, uint32(aHF)+24)))
	Y0 = (a0p + 1) * YZ
	Pa = O9 - 1
	if Pa != 0 {
		vo = vo + 4
		O9 = Pa
		YZ = Y0
		goto DS
	}
	yD = Y0
eG:
	ey = yD
eH:
	if 8 <= uint64(ey) {
		goto DT
	}
	if uint64(ey) < 2 {
		Pi = 0
		goto DU
	}
	yG = ey
	Pg = 40
DV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y3 = yG << 1
	Ph = Pg - 10
	if uint64(yG) < 4 {
		yG = Y3
		Pg = Ph
		goto DV
	}
	yH = Y3
	vq = Ph
eI:
	aHG = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(yH)&7<<1)+uint32(_consts[38]))))
	Pi = vq + aHG - 10
DU:
	yI = base.I64_extend_i32_s(base.I32_extend16_s(Pi))
	goto mv
DO:
	ey = 0
	goto eH
DP:
	ey = -1
	goto eH
DQ:
	hj = hi + 132
	O6 = O4
	YX = yB
DW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHB = *(*int32)(unsafe.Add(a, uint32(hj)))
	a0l = int64(*(*uint16)(unsafe.Add(a, uint32(aHB)+24)))
	pC = 1
	O7 = 4
	aHC = *(*int32)(unsafe.Add(a, uint32(hj-O7)))
	a0m = int64(*(*uint16)(unsafe.Add(a, uint32(aHC)+24)))
	aHD = *(*int32)(unsafe.Add(a, uint32(hj-8)))
	a0n = int64(*(*uint16)(unsafe.Add(a, uint32(aHD)+24)))
	aHE = *(*int32)(unsafe.Add(a, uint32(hj-12)))
	a0o = int64(*(*uint16)(unsafe.Add(a, uint32(aHE)+24)))
	yC = (a0l + pC) * ((a0m + pC) * ((a0n + pC) * ((a0o + pC) * YX)))
	vn = O6 + O7
	if jE&124 != vn {
		hj = hj + 16
		O6 = vn
		YX = yC
		goto DW
	}
	if jE&3 == 0 {
		yD = yC
		goto eG
	}
	O8 = vn
	YY = yC
	goto DR
DT:
	Pb = 40
	if 256 <= uint64(ey) {
		goto DX
	}
	pD = ey
	vp = Pb
DY:
	if uint64(pD) < 16 {
		yH = pD
		vq = vp
		goto eI
	}
	yF = pD
	Pe = vp
DZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y2 = int64(uint64(yF) >> 1)
	Pf = Pe + 10
	if 31 < uint64(yF) {
		yF = Y2
		Pe = Pf
		goto DZ
	}
	yH = Y2
	vq = Pf
	goto eI
DX:
	yE = ey
	Pc = Pb
D0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y1 = int64(uint64(yE) >> 4)
	Pd = Pc + 40
	if 4095 < uint64(yE) {
		yE = Y1
		Pc = Pd
		goto D0
	}
	pD = Y1
	vp = Pd
	goto DY
ms:
	*(*int32)(unsafe.Add(a, uint32(jF)+28)) = -1
	aHJ = int32(*(*uint8)(unsafe.Add(a, uint32(oc))))
	if aHJ != 0 {
		goto cw
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
mo:
	m.StepsLeft = b - 1
	fe = Fn16572(m, f, Pm, 1, 3)
	a = m.M
	b = m.StepsLeft
	aHS = m.ExcPending
	if aHS != 0 {
		goto a
	}
	if fe == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	aHT = 1
	*(*uint8)(unsafe.Add(a, uint32(fe)+4)) = uint8(aHT)
	*(*int32)(unsafe.Add(a, uint32(fe)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(fe)+36)) = 13710640
	aHU = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+5)))
	aHV = aHU | 8
	*(*uint8)(unsafe.Add(a, uint32(fe)+5)) = uint8(aHV)
	ff = fe
	goto mp
mr:
	Pp = *(*int32)(unsafe.Add(a, uint32(ff)+28))
	if Pp <= 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aH0 = 1
	*(*uint8)(unsafe.Add(a, uint32(ff)+2)) = uint8(aH0)
	vs = k + Pp*40
	aH1 = 16400
	*(*uint16)(unsafe.Add(a, uint32(vs)+16)) = uint16(aH1)
	*(*int32)(unsafe.Add(a, uint32(vs)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(vs)+8)) = 13585704
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
mq:
	aHY = *(*int32)(unsafe.Add(a, uint32(ff)+36))
	m.StepsLeft = b - 1
	Fn16542(m, aHY)
	a = m.M
	b = m.StepsLeft
	aHZ = m.ExcPending
	if aHZ != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
mh:
	m.StepsLeft = b - 1
	Fn16563(m, hk)
	a = m.M
	b = m.StepsLeft
	aH8 = m.ExcPending
	if aH8 != 0 {
		goto a
	}
	goto mi
mj:
	aId = 1
	*(*uint16)(unsafe.Add(a, uint32(hk)+16)) = uint16(aId)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
mk:
	Pq = c + 528
	Pr = *(*int32)(unsafe.Add(a, uint32(vt)))
	aIg = *(*int32)(unsafe.Add(a, uint32(Pr)))
	aIh = *(*int32)(unsafe.Add(a, uint32(aIg)+48))
	m.StepsLeft = b - 1
	aIi = m.T0[aIh].(func(*base.Module, int32, int32) int32)(m, vt, Pq)
	a = m.M
	b = m.StepsLeft
	aIj = m.ExcPending
	if aIj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aIi
	m.StepsLeft = b - 1
	Fn16550(m, f, Pr)
	a = m.M
	b = m.StepsLeft
	aIk = m.ExcPending
	if aIk != 0 {
		goto a
	}
	aIl = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aIl == 0 {
		vu = Pq
		goto cv
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
ml:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	goto mm
mn:
	aIp = 1
	*(*uint16)(unsafe.Add(a, uint32(hk)+16)) = uint16(aIp)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
l9:
	m.StepsLeft = b - 1
	Fn16563(m, dr)
	a = m.M
	b = m.StepsLeft
	aIu = m.ExcPending
	if aIu != 0 {
		goto a
	}
	goto ma
mb:
	Pw = vv
	goto mc
md:
	Py = Pw
	goto me
mf:
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = od
	aID = 16400
	*(*uint16)(unsafe.Add(a, uint32(dr)+16)) = uint16(aID)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	goto mg
l2:
	PA = *(*int32)(unsafe.Add(a, uint32(vw)+20))
	aIO = *(*int32)(unsafe.Add(a, uint32(PA)+12))
	aIP = *(*int32)(unsafe.Add(a, uint32(PA)+8))
	aIQ = *(*int32)(unsafe.Add(a, uint32(aIP)+4))
	PB = aIO + aIQ*56
	aIR = *(*int32)(unsafe.Add(a, uint32(PB)+32))
	PD = PB + 20
	PE = aIR
	goto l3
l5:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 7
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
l4:
	PF = *(*int32)(unsafe.Add(a, uint32(ed)+32))
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = PF
	PG = PF
	PH = 16
	goto l6
l7:
	base.MemoryCopy(m, PG, PE, jG)
	goto l8
D1:
	*(*int32)(unsafe.Add(a, uint32(hm)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 7
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
lW:
	vy = *(*int32)(unsafe.Add(a, uint32(PJ)+40))
	a0t = int64(*(*uint16)(unsafe.Add(a, uint32(vy)+6)))
	Y4 = a0t*40 + 72
	PL = *(*int32)(unsafe.Add(a, uint32(vy)+12))
	if PL != 0 {
		goto D2
	}
	m.StepsLeft = b - 1
	aI5 = Fn16244(m, Y4)
	a = m.M
	b = m.StepsLeft
	aI6 = m.ExcPending
	if aI6 != 0 {
		goto a
	}
	ee = aI5
D3:
	if ee == 0 {
		goto D1
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = vy
	*(*int32)(unsafe.Add(a, uint32(hm)+32)) = ee
	*(*uint16)(unsafe.Add(a, uint32(ee)+20)) = uint16(vx)
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = ee + 32
	oe = ee
	goto lX
D2:
	m.StepsLeft = b - 1
	aI3 = Fn16258(m, PL, Y4)
	a = m.M
	b = m.StepsLeft
	aI4 = m.ExcPending
	if aI4 != 0 {
		goto a
	}
	ee = aI3
	goto D3
lY:
	PM = *(*int32)(unsafe.Add(a, uint32(hm)+20))
	aI8 = *(*int32)(unsafe.Add(a, uint32(PM)+12))
	aI9 = *(*int32)(unsafe.Add(a, uint32(PM)+8))
	aJa = *(*int32)(unsafe.Add(a, uint32(aI9)+4))
	PN = aI8 + aJa*56
	aJb = *(*int32)(unsafe.Add(a, uint32(PN)+32))
	PP = PN + 20
	PQ = aJb
	goto lZ
cu:
	PT = k + aI0*40
	aJg = *(*int32)(unsafe.Add(a, uint32(PT)+12))
	aJh = *(*int32)(unsafe.Add(a, uint32(PT)+8))
	m.StepsLeft = b - 1
	aJi = Fn16586(m, aJg, aJh, oe, 0)
	a = m.M
	b = m.StepsLeft
	aJj = m.ExcPending
	if aJj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	if aJi != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
l1:
	PS = PR - 1
	if PS != 0 {
		vz = vz + 40
		PR = PS
		goto l0
	}
	goto cu
lV:
	fh = PU
	jH = 0
	goto ad
lv:
	a0y = *(*int64)(unsafe.Add(a, uint32(k+P3*40)))
	bX = a0y
	goto lw
lx:
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(hn)
	be = bB + 1
	goto lC
ly:
	aJG = hn & 127
	*(*uint8)(unsafe.Add(a, uint32(bB)+1)) = uint8(aJG)
	aJH = int32(uint32(hn)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(aJH)
	Qf = 2
	goto lB
lz:
	aJI = m.G0
	jI = aJI - 16
	yJ = dA
	jJ = 1
	vD = jI + 3
	og = 0
D4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJJ = base.I32_wrap_i64(yJ) | 128
	*(*uint8)(unsafe.Add(a, uint32(og+(jI+6)))) = uint8(aJJ)
	vE = 1
	vF = og + vE
	Y6 = int64(uint64(yJ) >> 7)
	if Y6 != 0 {
		yJ = Y6
		jJ = jJ + vE
		vD = vD + vE
		og = vF
		goto D4
	}
	aJK = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+6)))
	aJL = aJK & 127
	*(*uint8)(unsafe.Add(a, uint32(jI)+6)) = uint8(aJL)
	P4 = jJ & 3
	P5 = 0
	if 4 <= uint32(jJ) {
		goto D5
	}
	Qa = og
	Qb = P5
D6:
	vH = bB + Qb
	vI = jI + 6 + Qa
	Qc = P4
D7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJQ = int32(*(*uint8)(unsafe.Add(a, uint32(vI))))
	*(*uint8)(unsafe.Add(a, uint32(vH))) = uint8(aJQ)
	vJ = 1
	Qd = Qc - vJ
	if Qd != 0 {
		vH = vH + vJ
		vI = vI - vJ
		Qc = Qd
		goto D7
	}
D8:
	Qe = vF
	goto lA
D5:
	ho = vD
	vG = P5
D9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = bB + vG
	P6 = 3
	aJM = int32(*(*uint8)(unsafe.Add(a, uint32(ho+P6))))
	*(*uint8)(unsafe.Add(a, uint32(oh))) = uint8(aJM)
	P7 = 1
	P8 = 2
	aJN = int32(*(*uint8)(unsafe.Add(a, uint32(ho+P8))))
	*(*uint8)(unsafe.Add(a, uint32(oh+P7))) = uint8(aJN)
	aJO = int32(*(*uint8)(unsafe.Add(a, uint32(ho+P7))))
	*(*uint8)(unsafe.Add(a, uint32(oh+P8))) = uint8(aJO)
	aJP = int32(*(*uint8)(unsafe.Add(a, uint32(ho))))
	*(*uint8)(unsafe.Add(a, uint32(oh+P6))) = uint8(aJP)
	P9 = 4
	oi = vG + P9
	if jJ&-4 != oi {
		ho = ho - P9
		vG = oi
		goto D9
	}
	if P4 == 0 {
		goto D8
	}
	Qa = oi ^ -1 + vF
	Qb = oi
	goto D6
lD:
	if uint64(bX) <= 127 {
		goto Ea
	}
	if uint64(bX) <= 16383 {
		goto Eb
	}
	if uint64(bX) <= 72057594037927935 {
		goto Ec
	}
	*(*uint8)(unsafe.Add(a, uint32(be)+8)) = uint8(bX)
	vS = base.I32_wrap_i64(bX)
	eh = 128
	aKb = int32(uint32(vS)>>8) | eh
	*(*uint8)(unsafe.Add(a, uint32(be)+7)) = uint8(aKb)
	aKc = int32(uint32(vS)>>15) | eh
	*(*uint8)(unsafe.Add(a, uint32(be)+6)) = uint8(aKc)
	aKd = int32(uint32(vS)>>22) | eh
	*(*uint8)(unsafe.Add(a, uint32(be)+5)) = uint8(aKd)
	aKe = base.I32_wrap_i64(int64(uint64(bX)>>29)) | eh
	*(*uint8)(unsafe.Add(a, uint32(be)+4)) = uint8(aKe)
	aKf = base.I32_wrap_i64(int64(uint64(bX)>>36)) | eh
	*(*uint8)(unsafe.Add(a, uint32(be)+3)) = uint8(aKf)
	aKg = base.I32_wrap_i64(int64(uint64(bX)>>43)) | eh
	*(*uint8)(unsafe.Add(a, uint32(be)+2)) = uint8(aKg)
	aKh = base.I32_wrap_i64(int64(uint64(bX)>>50)) | eh
	*(*uint8)(unsafe.Add(a, uint32(be)+1)) = uint8(aKh)
	aKi = base.I32_wrap_i64(int64(uint64(bX)>>57)) | eh
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(aKi)
	Qr = 9
Ed:
	vT = Qr
eJ:
	fi = vT + be
	goto lE
Ea:
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bX)
	vT = 1
	goto eJ
Eb:
	Qg = base.I32_wrap_i64(bX)
	aJ0 = Qg & 127
	*(*uint8)(unsafe.Add(a, uint32(be)+1)) = uint8(aJ0)
	aJ1 = int32(uint32(Qg)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(aJ1)
	vT = 2
	goto eJ
Ec:
	aJ2 = m.G0
	jK = aJ2 - 16
	yK = bX
	jL = 1
	vL = jK + 3
	oj = 0
Ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ3 = base.I32_wrap_i64(yK) | 128
	*(*uint8)(unsafe.Add(a, uint32(oj+(jK+6)))) = uint8(aJ3)
	vM = 1
	vN = oj + vM
	Y7 = int64(uint64(yK) >> 7)
	if Y7 != 0 {
		yK = Y7
		jL = jL + vM
		vL = vL + vM
		oj = vN
		goto Ee
	}
	aJ4 = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+6)))
	aJ5 = aJ4 & 127
	*(*uint8)(unsafe.Add(a, uint32(jK)+6)) = uint8(aJ5)
	Qh = jL & 3
	Qi = 0
	if 4 <= uint32(jL) {
		goto Ef
	}
	Qn = oj
	Qo = Qi
Eg:
	vP = be + Qo
	vQ = jK + 6 + Qn
	Qp = Qh
Eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aKa = int32(*(*uint8)(unsafe.Add(a, uint32(vQ))))
	*(*uint8)(unsafe.Add(a, uint32(vP))) = uint8(aKa)
	vR = 1
	Qq = Qp - vR
	if Qq != 0 {
		vP = vP + vR
		vQ = vQ - vR
		Qp = Qq
		goto Eh
	}
Ei:
	Qr = vN
	goto Ed
Ef:
	hp = vL
	vO = Qi
Ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = be + vO
	Qj = 3
	aJ6 = int32(*(*uint8)(unsafe.Add(a, uint32(hp+Qj))))
	*(*uint8)(unsafe.Add(a, uint32(ok))) = uint8(aJ6)
	Qk = 1
	Ql = 2
	aJ7 = int32(*(*uint8)(unsafe.Add(a, uint32(hp+Ql))))
	*(*uint8)(unsafe.Add(a, uint32(ok+Qk))) = uint8(aJ7)
	aJ8 = int32(*(*uint8)(unsafe.Add(a, uint32(hp+Qk))))
	*(*uint8)(unsafe.Add(a, uint32(ok+Ql))) = uint8(aJ8)
	aJ9 = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	*(*uint8)(unsafe.Add(a, uint32(ok+Qj))) = uint8(aJ9)
	Qm = 4
	ol = vO + Qm
	if jL&-4 != ol {
		hp = hp - Qm
		vO = ol
		goto Ej
	}
	if Qh == 0 {
		goto Ei
	}
	Qn = ol ^ -1 + vN
	Qo = ol
	goto Eg
lF:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 83935
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8557890
	m.StepsLeft = b - 1
	Fn16233(m, 11, 8777808, c+208)
	a = m.M
	b = m.StepsLeft
	aKk = m.ExcPending
	if aKk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 11
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
lG:
	if ei != 0 {
		goto Ek
	}
El:
	aKl = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	*(*int32)(unsafe.Add(a, uint32(cl)+88)) = ei + fi - aKl
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
Ek:
	base.MemoryCopy(m, fi, vU, ei)
	goto El
lH:
	aKn = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	*(*int32)(unsafe.Add(a, uint32(cl)+88)) = fi + ej - aKn
	vY = ej
	vZ = om
	goto cq
lI:
	hq = Qu
	goto lJ
lK:
	if !(uint32(Qs) < uint32(vV+4)) {
		Qy = *(*int32)(unsafe.Add(a, uint32(vV)))
		Qz = 16711935
		QA = base.I32_rotr(Qy&Qz, int32(8)) | base.I32_rotr(Qy, int32(24))&Qz
		goto lL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 83960
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8557890
	m.StepsLeft = b - 1
	Fn16233(m, 11, 8777808, c+224)
	a = m.M
	b = m.StepsLeft
	aKr = m.ExcPending
	if aKr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 11
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
lO:
	if uint32(jP) < uint32(jO) {
		goto Em
	}
	fk = jO
En:
	if fk != 0 {
		goto Eo
	}
Ep:
	v2 = jP - fk
	QG = on + fk
	op = fk + oo
	QH = jO - fk
	goto lP
Em:
	fk = jP
	goto En
Eo:
	base.MemoryCopy(m, oo, on, fk)
	goto Ep
lQ:
	hr = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if hr == 0 {
		goto eK
	}
	aKs = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+28)))
	if aKs&32 != 0 {
		goto Eq
	}
	m.StepsLeft = b - 1
	Fn16289(m, hr)
	a = m.M
	b = m.StepsLeft
	aKv = m.ExcPending
	if aKv != 0 {
		goto a
	}
eK:
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 0
	aKw = *(*int32)(unsafe.Add(a, uint32(Qt)+220))
	m.StepsLeft = b - 1
	v3 = m.T0[aKw].(func(*base.Module, int32, int32, int32, int32) int32)(m, Qt, v1, c+640, 2)
	a = m.M
	b = m.StepsLeft
	aKx = m.ExcPending
	if aKx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = v3
	if v3 != 0 {
		ow = v3
		ox = fj
		goto cr
	}
	aKy = *(*int32)(unsafe.Add(a, uint32(c)+640))
	QI = *(*int32)(unsafe.Add(a, uint32(aKy)+4))
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)))
	QK = 16711935
	QL = 4
	aKz = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	aKA = *(*int32)(unsafe.Add(a, uint32(aKz)+40))
	jO = aKA - QL
	jP = v2
	on = QI + QL
	oo = op
	v1 = base.I32_rotr(QJ&QK, int32(8)) | base.I32_rotr(QJ, int32(24))&QK
	goto lN
Eq:
	oq = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	aKt = *(*int32)(unsafe.Add(a, uint32(oq)+144))
	*(*int32)(unsafe.Add(a, uint32(oq)+144)) = hr
	*(*int32)(unsafe.Add(a, uint32(hr)+16)) = aKt
	aKu = *(*int32)(unsafe.Add(a, uint32(oq)+128))
	*(*int32)(unsafe.Add(a, uint32(oq)+128)) = aKu - 1
	goto eK
lR:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = os
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = os
	m.StepsLeft = b - 1
	aKB = Fn16530(m, cl, c+516, c+520, os, os)
	a = m.M
	b = m.StepsLeft
	aKC = m.ExcPending
	if aKC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = aKB
	QN = *(*int32)(unsafe.Add(a, uint32(c)+520))
	QO = 16711935
	*(*int32)(unsafe.Add(a, uint32(jM))) = base.I32_rotr(QN&QO, int32(8)) | base.I32_rotr(QN, int32(24))&QO
	aKD = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+17)))
	v4 = 0
	if base.B2i32(aKD == v4)|base.B2i32(fj == v4) == v4 {
		goto Er
	}
	if fj == 0 {
		goto eL
	}
Es:
	jQ = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	aKH = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+28)))
	if aKH&32 != 0 {
		goto Et
	}
	m.StepsLeft = b - 1
	Fn16289(m, jQ)
	a = m.M
	b = m.StepsLeft
	aKK = m.ExcPending
	if aKK != 0 {
		goto a
	}
eL:
	v5 = *(*int32)(unsafe.Add(a, uint32(c)+516))
	if v5 != 0 {
		goto Eu
	}
	QS = op
	QT = jM
	QU = 0
Ev:
	aKM = *(*int32)(unsafe.Add(a, uint32(c)+528))
	QV = QU
	ou = aKM
	QW = QS
	QX = QT
	ov = v5
	goto lS
Er:
	aKE = *(*int32)(unsafe.Add(a, uint32(c)+520))
	aKF = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	m.StepsLeft = b - 1
	Fn16539(m, cl, aKE, 4, aKF, c+528)
	a = m.M
	b = m.StepsLeft
	aKG = m.ExcPending
	if aKG != 0 {
		goto a
	}
	goto Es
Et:
	ot = *(*int32)(unsafe.Add(a, uint32(jQ)+20))
	aKI = *(*int32)(unsafe.Add(a, uint32(ot)+144))
	*(*int32)(unsafe.Add(a, uint32(ot)+144)) = jQ
	*(*int32)(unsafe.Add(a, uint32(jQ)+16)) = aKI
	aKJ = *(*int32)(unsafe.Add(a, uint32(ot)+128))
	*(*int32)(unsafe.Add(a, uint32(ot)+128)) = aKJ - 1
	goto eL
Eu:
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+56))
	*(*int32)(unsafe.Add(a, uint32(v6))) = 0
	QP = 4
	aKL = *(*int32)(unsafe.Add(a, uint32(cl)+40))
	QQ = aKL - QP
	if uint32(QQ) < uint32(jN) {
		goto Ew
	}
	QR = jN
Ex:
	QS = v6 + QP
	QT = v6
	QU = QR
	goto Ev
Ew:
	QR = QQ
	goto Ex
lT:
	oy = *(*int32)(unsafe.Add(a, uint32(jR)+20))
	aKO = *(*int32)(unsafe.Add(a, uint32(oy)+144))
	*(*int32)(unsafe.Add(a, uint32(oy)+144)) = jR
	*(*int32)(unsafe.Add(a, uint32(jR)+16)) = aKO
	aKP = *(*int32)(unsafe.Add(a, uint32(oy)+128))
	*(*int32)(unsafe.Add(a, uint32(oy)+128)) = aKP - 1
	goto cs
lU:
	oz = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	aKS = *(*int32)(unsafe.Add(a, uint32(oz)+144))
	*(*int32)(unsafe.Add(a, uint32(oz)+144)) = hs
	*(*int32)(unsafe.Add(a, uint32(hs)+16)) = aKS
	aKT = *(*int32)(unsafe.Add(a, uint32(oz)+128))
	*(*int32)(unsafe.Add(a, uint32(oz)+128)) = aKT - 1
	goto ct
lp:
	aK8 = *(*int32)(unsafe.Add(a, uint32(jS)+28))
	Q0 = aK8
	goto lq
lr:
	aLa = *(*int32)(unsafe.Add(a, uint32(oB)))
	Q1 = aLa
	goto ls
lt:
	aLf = *(*int32)(unsafe.Add(a, uint32(e)+260))
	aLg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if aLg&4 != 0 {
		goto Ey
	}
	Q3 = 18
Ez:
	aLh = *(*int32)(unsafe.Add(a, uint32(oA)))
	aLi = *(*int32)(unsafe.Add(a, uint32(e)+264))
	m.StepsLeft = b - 1
	m.T0[aLi].(func(*base.Module, int32, int32, int32, int32, int64))(m, aLf, Q3, v8, aLh, yL)
	a = m.M
	b = m.StepsLeft
	goto lu
Ey:
	Q3 = 23
	goto Ez
lf:
	m.StepsLeft = b - 1
	Fn16563(m, oD)
	a = m.M
	b = m.StepsLeft
	aLm = m.ExcPending
	if aLm != 0 {
		goto a
	}
	goto lg
EA:
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = 1
	goto aQ
cn:
	m.StepsLeft = b - 1
	Q6 = Fn16599(m, oE, c+640)
	a = m.M
	b = m.StepsLeft
	aLt = m.ExcPending
	if aLt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Q6
	if Q6 != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aLu = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if aLu != 0 {
		goto EA
	}
	aLv = *(*int32)(unsafe.Add(a, uint32(cY)+36))
	v9 = aLv
	goto lh
li:
	aLx = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+5)))
	aLy = aLx | 2
	*(*uint8)(unsafe.Add(a, uint32(cY)+5)) = uint8(aLy)
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 13
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
lj:
	Q8 = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if Q8 != 0 {
		goto EB
	}
	Ra = k
EC:
	cZ = Ra + Q7*40
	Y9 = 0
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+16)))
	if ds&36 != 0 {
		goto ED
	}
	if ds&8 != 0 {
		goto EE
	}
	if ds&18 == 0 {
		fG = Y9
		fl = ds
		goto N
	}
	aLA = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if aLA == 0 {
		fG = Y9
		fl = ds
		goto N
	}
	m.StepsLeft = b - 1
	a0C = Fn16249(m, cZ)
	a = m.M
	b = m.StepsLeft
	aLB = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+16)))
	fG = a0C
	fl = aLB
N:
	*(*int64)(unsafe.Add(a, uint32(cZ))) = fG
	aLC = fl&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(cZ)+16)) = uint16(aLC)
	yN = *(*int64)(unsafe.Add(a, uint32(cZ)))
	if yN == 9223372036854775807 {
		goto aR
	}
	aLD = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+5)))
	if aLD&2 != 0 {
		goto aR
	}
	Za = *(*int64)(unsafe.Add(a, uint32(c)+528))
	if Za <= yN {
		goto EF
	}
	Zc = Za
EG:
	*(*int64)(unsafe.Add(a, uint32(cZ))) = Zc
	goto lk
EB:
	wa = Q8
EH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q9 = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	if Q9 != 0 {
		wa = Q9
		goto EH
	}
	aLz = *(*int32)(unsafe.Add(a, uint32(wa)+12))
	Ra = aLz
	goto EC
ED:
	a0B = *(*int64)(unsafe.Add(a, uint32(cZ)))
	fG = a0B
	fl = ds
	goto N
EE:
	zn = *(*float64)(unsafe.Add(a, uint32(cZ)))
	if base.F64_lt(zn, float64(-9.223372036854775e+18)) != 0 {
		goto EI
	}
	if base.F64_gt(zn, float64(9.223372036854775e+18)) != 0 {
		goto EJ
	}
	fG = base.I64_trunc_sat_f64_s(zn)
	fl = ds
	goto N
EI:
	fG = int64(-9223372036854775807 - 1)
	fl = ds
	goto N
EJ:
	fG = 9223372036854775807
	fl = ds
	goto N
EF:
	Zb = yN + 1
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = Zb
	Zc = Zb
	goto EG
ll:
	a0D = *(*int64)(unsafe.Add(a, uint32(c)+528))
	Zd = a0D
	goto lo
ld:
	m.StepsLeft = b - 1
	Fn16563(m, oF)
	a = m.M
	b = m.StepsLeft
	aLM = m.ExcPending
	if aLM != 0 {
		goto a
	}
	goto le
k8:
	m.StepsLeft = b - 1
	Fn16389(m, c+528, 1)
	a = m.M
	b = m.StepsLeft
	aLS = m.ExcPending
	if aLS != 0 {
		goto a
	}
	aLT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+544)))
	wd = aLT
	goto k9
la:
	a0J = *(*int64)(unsafe.Add(a, uint32(c)+528))
	pE = a0J
	goto aP
lb:
	yP = int64(-9223372036854775807 - 1)
	goto lc
k7:
	aLZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aLZ != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 103701
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8557890
	m.StepsLeft = b - 1
	Fn16233(m, 11, 8777808, c+192)
	a = m.M
	b = m.StepsLeft
	aL0 = m.ExcPending
	if aL0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 11
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
kX:
	aMa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+550)) = uint8(aMa)
	aMb = *(*int32)(unsafe.Add(a, uint32(cF)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = aMb
	aMc = *(*int32)(unsafe.Add(a, uint32(cF)+36))
	m.StepsLeft = b - 1
	Rk = Fn16587(m, aMc, c+528, cF+28)
	a = m.M
	b = m.StepsLeft
	aMd = m.ExcPending
	if aMd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Rk
	Ro = Rk
	goto k3
kY:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	goto kZ
k0:
	m.StepsLeft = b - 1
	aMg = Fn16258(m, Rm, Zg)
	a = m.M
	b = m.StepsLeft
	aMh = m.ExcPending
	if aMh != 0 {
		goto a
	}
	a2 = aMg
	goto k1
cl:
	aMy = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if aMy != 0 {
		goto EK
	}
	aMA = *(*int32)(unsafe.Add(a, _consts[13]))
	if aMA != 0 {
		goto EL
	}
EM:
	aMI = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aMI].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	aMJ = m.ExcPending
	if aMJ != 0 {
		goto a
	}
	goto aO
k2:
	aMv = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aMv
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = a2
	goto aO
EK:
	m.StepsLeft = b - 1
	Fn16238(m, e, a2)
	a = m.M
	b = m.StepsLeft
	aMz = m.ExcPending
	if aMz != 0 {
		goto a
	}
	goto aO
EL:
	aMB = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aMC = m.T0[aMB].(func(*base.Module, int32) int32)(m, a2)
	a = m.M
	b = m.StepsLeft
	aMD = m.ExcPending
	if aMD != 0 {
		goto a
	}
	aME = 13710252
	aMF = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aMF - aMC
	aMG = 13710288
	aMH = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aMH - 1
	goto EM
k4:
	if wg == 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
k5:
	aMN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint16)(unsafe.Add(a, uint32(cF)+6)) = uint16(aMN)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
k6:
	Rq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+548)))
	if Rq == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	aML = *(*int32)(unsafe.Add(a, uint32(c)+532))
	wh = aML + 16
	Rr = Rq
EN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aMM = int32(*(*uint8)(unsafe.Add(a, uint32(wh))))
	if aMM&1 != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	Rs = Rr - 1
	if Rs != 0 {
		wh = wh + 40
		Rr = Rs
		goto EN
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
kW:
	*(*uint16)(unsafe.Add(a, uint32(wi)+6)) = uint16(Rt)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = RJ
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
kM:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 94275
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8557890
	Ry = 11
	m.StepsLeft = b - 1
	Fn16233(m, Ry, 8777808, c+176)
	a = m.M
	b = m.StepsLeft
	aM0 = m.ExcPending
	if aM0 != 0 {
		goto a
	}
	RJ = Ry
	goto ck
kN:
	Rz = wk
	goto kO
kP:
	RB = Rz
	goto kQ
kR:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = jV
	aM3 = 16400
	*(*uint16)(unsafe.Add(a, uint32(c)+544)) = uint16(aM3)
	RD = jV
	RE = wj
	goto kS
kT:
	m.StepsLeft = b - 1
	Fn16353(m, c+528)
	a = m.M
	b = m.StepsLeft
	aM9 = m.ExcPending
	if aM9 != 0 {
		goto a
	}
	goto kU
kV:
	aNa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if aNa != 0 {
		goto EO
	}
	RH = Rw
EP:
	Y = f
	Z = c
	aa = RH
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
EO:
	RH = d
	goto EP
cj:
	aNO = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if aNO != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	hv = R1
	goto R
eM:
	m.StepsLeft = b - 1
	R0 = Fn16599(m, wo, c+640)
	a = m.M
	b = m.StepsLeft
	aNN = m.ExcPending
	if aNN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = R0
	if R0 != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	R1 = 0
	goto cj
kE:
	aNg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = k + aNg*40
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+16)))
	if wm&46 == 2 {
		goto EQ
	}
	wn = wm
ER:
	ek = wn & 65535
	if wn&36 != 0 {
		goto ES
	}
	if ek&8 != 0 {
		goto ET
	}
	Zh = 0
	if ek&18 == 0 {
		dt = ek
		cJ = Zh
		goto O
	}
	aNj = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if aNj == 0 {
		dt = ek
		cJ = Zh
		goto O
	}
	aNk = m.G0
	RL = 16
	jW = aNk - RL
	m.G0 = jW
	*(*int64)(unsafe.Add(a, uint32(jW)+8)) = 0
	aNl = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	aNm = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aNn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+18)))
	m.StepsLeft = b - 1
	aNo = Fn16391(m, aNl, jW+8, aNm, aNn)
	a = m.M
	b = m.StepsLeft
	a0N = *(*int64)(unsafe.Add(a, uint32(jW)+8))
	m.G0 = jW + RL
	aNp = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+16)))
	dt = aNp
	cJ = a0N
O:
	*(*uint16)(unsafe.Add(a, uint32(cm)+16)) = uint16(wm)
	if dt&36 != 0 {
		wq = aT
		goto eN
	}
	if dt&8 == 0 {
		goto EU
	}
	fK = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_ne(fK, fK)|base.F64_lt(fK, float64(-9.223372036854776e+18)) != 0 {
		goto eO
	}
	wp = 1
	if base.F64_ge(fK, float64(9.223372036854776e+18)) != 0 {
		oI = wp
		goto ay
	}
	Zi = base.I64_trunc_sat_f64_s(fK)
	if cJ < Zi {
		oI = wp
		goto ay
	}
	if Zi < cJ {
		goto eO
	}
	aaj = base.F64_convert_i64_s(cJ)
	if base.F64_gt(fK, aaj) != 0 {
		oI = wp
		goto ay
	}
	RM = 0
	if base.F64_lt(fK, aaj) == RM {
		oI = RM
		goto ay
	}
eO:
	RN = 1
	wq = aT + aT&RN - RN
eN:
	RO = 0
	aNs = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	m.StepsLeft = b - 1
	RP = Fn16603(m, aNs, cJ, RO, c+640)
	a = m.M
	b = m.StepsLeft
	aNt = m.ExcPending
	if aNt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(cG)+56)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = RP
	if RP == 0 {
		jX = wq
		fm = RO
		goto ci
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
EQ:
	m.StepsLeft = b - 1
	Fn16389(m, cm, 0)
	a = m.M
	b = m.StepsLeft
	aNh = m.ExcPending
	if aNh != 0 {
		goto a
	}
	aNi = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+16)))
	wn = aNi
	goto ER
ES:
	a0M = *(*int64)(unsafe.Add(a, uint32(cm)))
	dt = ek
	cJ = a0M
	goto O
ET:
	zo = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_lt(zo, float64(-9.223372036854775e+18)) != 0 {
		goto EV
	}
	if base.F64_gt(zo, float64(9.223372036854775e+18)) != 0 {
		goto EW
	}
	dt = ek
	cJ = base.I64_trunc_sat_f64_s(zo)
	goto O
EV:
	dt = ek
	cJ = int64(-9223372036854775807 - 1)
	goto O
EW:
	dt = ek
	cJ = 9223372036854775807
	goto O
EU:
	if dt&1|base.B2i32(22 < uint32(aT)) != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	wo = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	aNq = int32(*(*uint8)(unsafe.Add(a, uint32(wo))))
	if aNq != 0 {
		goto eM
	}
	aNr = int32(*(*uint8)(unsafe.Add(a, uint32(wo)+1)))
	if aNr&8 == 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ay:
	wq = aT&oI + aT
	goto eN
kF:
	RQ = wr
	goto kG
kK:
	aNL = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	aNM = int32(*(*uint8)(unsafe.Add(a, uint32(aNL))))
	if aNM != 0 {
		Y = f
		Z = c
		aa = d
		ab = e
		ac = k
		ad = l
		X = g
		ae = n
		af = u
		ag = i
		ah = t
		ai = o
		aj = p
		ak = q
		al = r
		am = s
		an = j
		ao = h
		goto d
	}
	hv = fm
	goto R
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	Y = f
	Z = c
	aa = d
	ab = e
	ac = k
	ad = l
	X = g
	ae = n
	af = u
	ag = i
	ah = t
	ai = o
	aj = p
	ak = q
	al = r
	am = s
	an = j
	ao = h
	goto d
kH:
	RV = 0
	if base.B2i32(jX != 24)|oJ != 0 {
		goto EX
	}
	RW = RV
EY:
	if RW != 0 {
		hv = fm
		goto R
	}
	aNB = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	m.StepsLeft = b - 1
	ws = Fn16373(m, aNB)
	a = m.M
	b = m.StepsLeft
	aNC = m.ExcPending
	if aNC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ws
	if ws == 0 {
		hv = fm
		goto R
	}
	if ws == 101 {
		goto eP
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
EX:
	RW = base.B2i32(RV <= oJ)
	goto EY
kI:
	RY = base.B2i32(oJ <= RX)
	goto kJ
aN:
	m.StepsLeft = b - 1
	wt = Fn16591(m, el)
	a = m.M
	b = m.StepsLeft
	aNK = m.ExcPending
	if aNK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = wt
	if wt == 0 {
		hv = fm
		goto R
	}
	if wt != 101 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	goto eP
kC:
	m.StepsLeft = b - 1
	Fn16546(m, f, R4)
	a = m.M
	b = m.StepsLeft
	aNP = m.ExcPending
	if aNP != 0 {
		goto a
	}
	aNQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aNR = *(*int32)(unsafe.Add(a, uint32(f)+96))
	R5 = aNR
	R6 = aNQ
	goto kD
kB:
	if wu != 0 {
		goto EZ
	}
E0:
	*(*int32)(unsafe.Add(a, uint32(jZ)+36)) = bf
	Sc = bf + 160
	*(*int32)(unsafe.Add(a, uint32(bf)+28)) = Sc
	aN3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Sd = *(*int32)(unsafe.Add(a, uint32(aN3)+4))
	Se = Sb + 20
	if Se != 0 {
		goto E1
	}
E2:
	*(*int32)(unsafe.Add(a, uint32(bf)+172)) = 0
	if Sa != 0 {
		goto E3
	}
E4:
	Sf = *(*int32)(unsafe.Add(a, uint32(Sd)+4))
	aN5 = *(*int32)(unsafe.Add(a, uint32(Sd)))
	*(*int32)(unsafe.Add(a, uint32(Sf)+4)) = aN5
	aN6 = *(*int32)(unsafe.Add(a, uint32(Sf)+36))
	aN7 = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+67)) = uint8(aN7)
	aN8 = 65280
	*(*uint16)(unsafe.Add(a, uint32(bf)+65)) = uint16(aN8)
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = aN6
	*(*int32)(unsafe.Add(a, uint32(bf)+84)) = bf
	aN9 = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+168)))
	if 12 < uint32(aN9) {
		goto bC
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(bf)+180))
	if Sg != 0 {
		goto E5
	}
E6:
	aOb = *(*int32)(unsafe.Add(a, uint32(bf)+176))
	aOc = int32(*(*uint8)(unsafe.Add(a, uint32(aOb))))
	if aOc&2 != 0 {
		goto bC
	}
	aOd = 7
	*(*uint8)(unsafe.Add(a, uint32(bf)+68)) = uint8(aOd)
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
EZ:
	base.MemoryFill(m, bf, int32(0), wu)
	goto E0
E1:
	aN4 = *(*int32)(unsafe.Add(a, uint32(jZ)+40))
	base.MemoryCopy(m, Sc, aN4, Se)
	goto E2
E3:
	*(*uint16)(unsafe.Add(a, uint32(bf)+166)) = uint16(Sa)
	goto E4
E5:
	aOa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Sg != aOa {
		goto bC
	}
	goto E6
ky:
	Si = k + Sh*40
	*(*int32)(unsafe.Add(a, uint32(Si)+8)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(Si)+12)) = 0
	goto kz
aM:
	aOl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	aM = Fn16572(m, f, Sj, aOl, 0)
	a = m.M
	b = m.StepsLeft
	aOm = m.ExcPending
	if aOm != 0 {
		goto a
	}
	if aM == 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	aOn = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+5)))
	aOo = aOn | 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+5)) = uint8(aOo)
	aOp = *(*int32)(unsafe.Add(a, uint32(e)))
	wv = aM + 8
	aOq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	m.StepsLeft = b - 1
	Sm = Fn16407(m, aOp, 0, e, wv, aOq|5, 1054)
	a = m.M
	b = m.StepsLeft
	aOr = m.ExcPending
	if aOr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Sm
	if Sm != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(wv)))
	aOs = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+9)))
	if aOs == 0 {
		goto E7
	}
E8:
	m.StepsLeft = b - 1
	aOu = Fn16314(m, j0, 1, 0)
	a = m.M
	b = m.StepsLeft
	aOv = m.ExcPending
	if aOv != 0 {
		goto a
	}
	wx = aOu
E9:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = wx
	if wx != 0 {
		goto eQ
	}
Fa:
	wy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = wy
	if wy != 0 {
		goto Fb
	}
	Sp = 1
	*(*int32)(unsafe.Add(a, uint32(aM)+48)) = Sp
	aOM = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	oL = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aON = int32(*(*uint8)(unsafe.Add(a, uint32(oL)+9)))
	if aON != 0 {
		goto Fc
	}
Fd:
	m.StepsLeft = b - 1
	aOQ = Fn16604(m, oL, 1, 4, 0, aOM)
	a = m.M
	b = m.StepsLeft
	aOR = m.ExcPending
	if aOR != 0 {
		goto a
	}
	Sq = Sp
	wz = aOQ
Fe:
	*(*uint8)(unsafe.Add(a, uint32(aM)+4)) = uint8(Sq)
	aOS = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+5)))
	aOT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if aOT != 8 {
		goto Ff
	}
	Sr = 0
Fg:
	aOU = aOS&251 | Sr
	*(*uint8)(unsafe.Add(a, uint32(aM)+5)) = uint8(aOU)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = wz
	if wz != 0 {
		goto eR
	}
	aOV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aOV != 117 {
		wA = aM
		goto ch
	}
	aOW = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	aOX = 2
	*(*uint8)(unsafe.Add(a, uint32(aOW)+3)) = uint8(aOX)
	wA = aM
	goto ch
eR:
	aO2 = *(*int32)(unsafe.Add(a, uint32(wv)))
	m.StepsLeft = b - 1
	Fn16348(m, aO2)
	a = m.M
	b = m.StepsLeft
	aO3 = m.ExcPending
	if aO3 != 0 {
		goto a
	}
	aO4 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aO5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aO4+aO5<<2))) = 0
	aO6 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	St = aM
	Su = aO6
	goto kA
eQ:
	aOZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+5)))
	aO0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if aO0 != 8 {
		goto Fh
	}
	Ss = 0
Fi:
	aO1 = aOZ&251 | Ss
	*(*uint8)(unsafe.Add(a, uint32(aM)+5)) = uint8(aO1)
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	goto Fa
Fj:
	aOw = *(*int32)(unsafe.Add(a, uint32(j0)))
	Sn = *(*int32)(unsafe.Add(a, uint32(aOw)+512))
	aOx = *(*int32)(unsafe.Add(a, uint32(j0)+4))
	ww = *(*int32)(unsafe.Add(a, uint32(aOx)))
	aOy = *(*int32)(unsafe.Add(a, uint32(ww)+104))
	if Sn <= aOy {
		goto eS
	}
	aOz = int32(*(*uint8)(unsafe.Add(a, uint32(ww)+6)))
	if aOz == 0 {
		goto eS
	}
	m.StepsLeft = b - 1
	aOA = Fn16316(m, ww, Sn)
	a = m.M
	b = m.StepsLeft
	aOB = m.ExcPending
	if aOB != 0 {
		goto a
	}
	wx = aOA
	goto E9
E7:
	aOt = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+8)))
	if 1 < uint32(aOt) {
		goto Fj
	}
	goto E8
Fk:
	aOY = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+4)) = uint8(aOY)
	goto eQ
Fb:
	aOC = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aOD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	m.StepsLeft = b - 1
	So = Fn16584(m, aOC, aM+48, aOD|2)
	a = m.M
	b = m.StepsLeft
	aOE = m.ExcPending
	if aOE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = So
	if So != 0 {
		goto Fk
	}
	aOF = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	aOG = *(*int32)(unsafe.Add(a, uint32(aM)+48))
	oK = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aOH = int32(*(*uint8)(unsafe.Add(a, uint32(oK)+9)))
	if aOH != 0 {
		goto Fl
	}
Fm:
	m.StepsLeft = b - 1
	aOK = Fn16604(m, oK, aOG, 4, wy, aOF)
	a = m.M
	b = m.StepsLeft
	aOL = m.ExcPending
	if aOL != 0 {
		goto a
	}
	Sq = 0
	wz = aOK
	goto Fe
Fl:
	aOI = *(*int32)(unsafe.Add(a, uint32(oK)+4))
	aOJ = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(aOI)+4)) = aOJ
	goto Fm
Fc:
	aOO = *(*int32)(unsafe.Add(a, uint32(oL)+4))
	aOP = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(aOO)+4)) = aOP
	goto Fd
Ff:
	Sr = 4
	goto Fg
Fh:
	Ss = 4
	goto Fi
kq:
	aPo = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	fn = aPo
	goto kr
ks:
	if wB != 0 {
		aPr = *(*int32)(unsafe.Add(a, uint32(fn)+48))
		wC = base.B2i32(aPr != 0)
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 78884
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8557890
	m.StepsLeft = b - 1
	Fn16233(m, 11, 8777808, c+160)
	a = m.M
	b = m.StepsLeft
	aPq = m.ExcPending
	if aPq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 11
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ku:
	j2 = wD
	SC = SB
Fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aPt = *(*int32)(unsafe.Add(a, uint32(j2)+64))
	if wC == aPt {
		goto Fo
	}
	wF = SC
Fp:
	SD = *(*int32)(unsafe.Add(a, uint32(j2)+24))
	if SD != 0 {
		j2 = SD
		SC = wF
		goto Fn
	}
	SE = wF | 1
	goto kv
Fo:
	aPu = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+1)))
	wE = 32
	aPv = aPu | wE
	*(*uint8)(unsafe.Add(a, uint32(j2)+1)) = uint8(aPv)
	*(*uint8)(unsafe.Add(a, uint32(cn)+1)) = uint8(wE)
	wF = wE
	goto Fp
kw:
	SF = 0
	goto kx
kg:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 516
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
kh:
	oO = wG
	wH = 0
	goto cf
ki:
	*(*uint8)(unsafe.Add(a, uint32(f)+149)) = uint8(SK)
	goto kj
kk:
	a0O = *(*int64)(unsafe.Add(a, uint32(du)))
	fH = a0O
	fo = dv
	goto B
kl:
	zp = *(*float64)(unsafe.Add(a, uint32(du)))
	if base.F64_lt(zp, float64(-9.223372036854775e+18)) != 0 {
		goto Fq
	}
	if base.F64_gt(zp, float64(9.223372036854775e+18)) != 0 {
		goto Fr
	}
	fH = base.I64_trunc_sat_f64_s(zp)
	fo = dv
	goto B
Fq:
	fH = int64(-9223372036854775807 - 1)
	fo = dv
	goto B
Fr:
	fH = 9223372036854775807
	fo = dv
	goto B
kn:
	aPS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	wI = aPS
	oP = SI
	goto cg
km:
	SM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aPR = int32(*(*uint16)(unsafe.Add(a, uint32(SM)+8)))
	wI = aPR
	oP = SM
	goto cg
ko:
	aP0 = *(*int32)(unsafe.Add(a, uint32(oN)+4))
	aP1 = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(aP0)+4)) = aP1
	goto kp
ka:
	aP7 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if aP7 != 0 {
		goto q
	}
	goto kb
kd:
	aQr = *(*int32)(unsafe.Add(a, uint32(wJ)+12))
	aQs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aQr)+76)) = uint8(aQs)
	goto cd
kc:
	aQf = *(*int32)(unsafe.Add(a, uint32(wJ)+12))
	aQg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	*(*int32)(unsafe.Add(a, uint32(aQf))) = aQg - aQh
	aQi = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aQi | 1
	aQj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQl = *(*int32)(unsafe.Add(a, uint32(aQj+aQk<<4)+12))
	SR = *(*int32)(unsafe.Add(a, uint32(aQl)+16))
	if SR != 0 {
		goto Fs
	}
Ft:
	goto cd
Fs:
	wK = SR
Fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SS = *(*int32)(unsafe.Add(a, uint32(wK)+8))
	aQm = int32(*(*uint8)(unsafe.Add(a, uint32(SS)+43)))
	if aQm != 0 {
		goto eT
	}
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+48))
	if ST == 0 {
		goto eT
	}
	hw = ST
Fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQn = *(*int32)(unsafe.Add(a, uint32(hw)+28))
	m.StepsLeft = b - 1
	Fn16609(m, e, aQn)
	a = m.M
	b = m.StepsLeft
	aQo = m.ExcPending
	if aQo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hw)+28)) = 0
	aQp = *(*int32)(unsafe.Add(a, uint32(hw)+32))
	m.StepsLeft = b - 1
	Fn16609(m, e, aQp)
	a = m.M
	b = m.StepsLeft
	aQq = m.ExcPending
	if aQq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hw)+32)) = 0
	SU = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	if SU != 0 {
		hw = SU
		goto Fv
	}
eT:
	SV = *(*int32)(unsafe.Add(a, uint32(wK)))
	if SV != 0 {
		wK = SV
		goto Fu
	}
	goto Ft
ke:
	SW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if SW != 0 {
		goto Fw
	}
Fx:
	aQv = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(aQv)
	goto kf
Fw:
	wL = SW
Fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQu = 1
	*(*uint8)(unsafe.Add(a, uint32(wL)+152)) = uint8(aQu)
	SX = *(*int32)(unsafe.Add(a, uint32(wL)+8))
	if SX != 0 {
		wL = SX
		goto Fy
	}
	goto Fx
j6:
	aQB = *(*int32)(unsafe.Add(a, uint32(wM)+20))
	aQC = *(*int32)(unsafe.Add(a, uint32(wN)))
	aQD = *(*int32)(unsafe.Add(a, uint32(aQC)+108))
	S1 = aQB + aQD
	goto j7
j8:
	m.StepsLeft = b - 1
	Fn16563(m, oQ)
	a = m.M
	b = m.StepsLeft
	aQJ = m.ExcPending
	if aQJ != 0 {
		goto a
	}
	goto j9
cc:
	aQL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S4 = aQL + aQM<<4
	eo = *(*int32)(unsafe.Add(a, uint32(S4)+4))
	if eo == 0 {
		goto Fz
	}
	wO = c + 528
	aQO = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+9)))
	if aQO != 0 {
		goto eU
	}
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+8)))
	if S5 == 0 {
		goto eU
	}
	if base.B2i32(oR == 0)|base.B2i32(S5 != 1) != 0 {
		goto FA
	}
eU:
	m.StepsLeft = b - 1
	aQP = Fn16314(m, eo, oR, wO)
	a = m.M
	b = m.StepsLeft
	aQQ = m.ExcPending
	if aQQ != 0 {
		goto a
	}
	wQ = aQP
FB:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = wQ
	if wQ != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	aQY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+153)))
	if aQY&8 == 0 {
		goto bD
	}
	aQZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQZ == 0 {
		goto bD
	}
	aQ0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if aQ0 != 0 {
		goto FC
	}
FD:
	Ta = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if Ta == 0 {
		goto FE
	}
	Td = Ta
FF:
	m.StepsLeft = b - 1
	wR = Fn16556(m, e, 0, Td-1)
	a = m.M
	b = m.StepsLeft
	aQ4 = m.ExcPending
	if aQ4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = wR
	if wR == 0 {
		goto FG
	}
	Th = wR
FH:
	a0Q = *(*int64)(unsafe.Add(a, uint32(e)+520))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = a0Q
	a0R = *(*int64)(unsafe.Add(a, uint32(e)+528))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = a0R
	Ti = Th
FI:
	if Ti != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
bD:
	aRa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if aRa == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	Tj = *(*int32)(unsafe.Add(a, uint32(c)+528))
	aRb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Tj == aRb {
		goto FJ
	}
FK:
	aRf = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn16260(m, e, aRf)
	a = m.M
	b = m.StepsLeft
	aRg = m.ExcPending
	if aRg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aRh = Fn16371(m, e, 8746750)
	a = m.M
	b = m.StepsLeft
	aRi = m.ExcPending
	if aRi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aRh
	aRj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Tk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRk = *(*int32)(unsafe.Add(a, uint32(aRj+Tk<<4)+12))
	aRl = *(*int32)(unsafe.Add(a, uint32(aRk)))
	if Tj != aRl {
		goto FL
	}
FM:
	aRn = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(aRn)
	aRo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+153)))
	aRp = aRo & 251
	*(*uint8)(unsafe.Add(a, uint32(f)+153)) = uint8(aRp)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 17
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
j4:
	S3 = 11
	goto j5
Fz:
	aQN = *(*int32)(unsafe.Add(a, uint32(c)+512))
	Ti = aQN
	goto FI
FA:
	S6 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if wO != 0 {
		goto FN
	}
FO:
	oS = 0
	if oR == oS {
		oT = oS
		goto bE
	}
	aQT = *(*int32)(unsafe.Add(a, uint32(eo)))
	S9 = *(*int32)(unsafe.Add(a, uint32(aQT)+512))
	wP = *(*int32)(unsafe.Add(a, uint32(S6)))
	aQU = *(*int32)(unsafe.Add(a, uint32(wP)+104))
	if S9 <= aQU {
		oT = oS
		goto bE
	}
	aQV = int32(*(*uint8)(unsafe.Add(a, uint32(wP)+6)))
	if aQV == 0 {
		oT = oS
		goto bE
	}
	m.StepsLeft = b - 1
	aQW = Fn16316(m, wP, S9)
	a = m.M
	b = m.StepsLeft
	aQX = m.ExcPending
	if aQX != 0 {
		goto a
	}
	oT = aQW
bE:
	wQ = oT
	goto FB
FN:
	aQR = *(*int32)(unsafe.Add(a, uint32(S6)+12))
	aQS = *(*int32)(unsafe.Add(a, uint32(aQR)+56))
	S7 = *(*int32)(unsafe.Add(a, uint32(aQS)+40))
	S8 = 16711935
	*(*int32)(unsafe.Add(a, uint32(wO))) = base.I32_rotr(S7&S8, int32(8)) | base.I32_rotr(S7, int32(24))&S8
	goto FO
FC:
	aQ1 = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if aQ1 < 2 {
		goto bD
	}
	goto FD
FE:
	aQ2 = *(*int32)(unsafe.Add(a, uint32(e)+516))
	Tb = aQ2 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+516)) = Tb
	aQ3 = *(*int32)(unsafe.Add(a, uint32(e)+512))
	Tc = aQ3 + Tb
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = Tc
	Td = Tc
	goto FF
FG:
	Te = *(*int32)(unsafe.Add(a, uint32(f)+48))
	Tf = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	aQ5 = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(Tf)+4)) = aQ5
	Tg = 0
	wS = *(*int32)(unsafe.Add(a, uint32(Tf)))
	aQ6 = *(*int32)(unsafe.Add(a, uint32(wS)+104))
	if Te <= aQ6 {
		oU = Tg
		goto eV
	}
	aQ7 = int32(*(*uint8)(unsafe.Add(a, uint32(wS)+6)))
	if aQ7 == 0 {
		oU = Tg
		goto eV
	}
	m.StepsLeft = b - 1
	aQ8 = Fn16316(m, wS, Te)
	a = m.M
	b = m.StepsLeft
	aQ9 = m.ExcPending
	if aQ9 != 0 {
		goto a
	}
	oU = aQ8
eV:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = oU
	Th = oU
	goto FH
FJ:
	aRc = *(*int32)(unsafe.Add(a, uint32(S4)+12))
	aRd = *(*int32)(unsafe.Add(a, uint32(aRc)+4))
	aRe = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aRd == aRe {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	goto FK
FL:
	m.StepsLeft = b - 1
	Fn16424(m, e, Tk, f)
	a = m.M
	b = m.StepsLeft
	aRm = m.ExcPending
	if aRm != 0 {
		goto a
	}
	goto FM
jY:
	if Tl != 0 {
		goto FP
	}
	if j3 == 0 {
		goto eW
	}
	aRs = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if aRs <= 0 {
		goto eW
	}
	Ts = 8469991
	Tt = 5
	goto j3
eX:
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(Tn)
	m.StepsLeft = b - 1
	aRv = Fn16352(m, f)
	a = m.M
	b = m.StepsLeft
	aRw = m.ExcPending
	if aRw != 0 {
		goto a
	}
	if aRv == 5 {
		goto FQ
	}
	m.StepsLeft = b - 1
	Fn16347(m, e)
	a = m.M
	b = m.StepsLeft
	aRz = m.ExcPending
	if aRz != 0 {
		goto a
	}
	aRA = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aRA != 0 {
		goto FR
	}
	Tp = 101
FS:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Tp
	goto n
FP:
	m.StepsLeft = b - 1
	Fn16346(m, e, 516)
	a = m.M
	b = m.StepsLeft
	aRr = m.ExcPending
	if aRr != 0 {
		goto a
	}
	Tn = 1
	goto eX
eW:
	Tm = *(*int32)(unsafe.Add(a, uint32(f)))
	a0S = *(*int64)(unsafe.Add(a, uint32(Tm)+520))
	a0T = *(*int64)(unsafe.Add(a, uint32(Tm)+528))
	if a0S == 0-a0T {
		*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
		Tn = j3
		goto eX
	}
	m.StepsLeft = b - 1
	aRt = Fn16548(m, f)
	a = m.M
	b = m.StepsLeft
	aRu = m.ExcPending
	if aRu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aRt
	goto n
FQ:
	To = 5
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = To
	aRx = 1 - j3
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(aRx)
	aRy = base.I32_div_s(d-g, int32(20))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aRy
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = To
	goto n
FR:
	Tp = 1
	goto FS
jZ:
	Tq = 8638344
	goto j0
j1:
	Tr = Tq
	goto j2
eY:
	aSF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+151)))
	if aSF != 3 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 101
	goto n
bF:
	aSE = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aSE != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	goto eY
jV:
	aRC = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if 0 < aRC {
		goto FT
	}
	if j4 != 0 {
		goto FU
	}
	wT = 0
FV:
	aRF = *(*int32)(unsafe.Add(a, uint32(e)+512))
	aRG = *(*int32)(unsafe.Add(a, uint32(e)+516))
	m.StepsLeft = b - 1
	Tu = Fn16556(m, e, 0, aRF+aRG)
	a = m.M
	b = m.StepsLeft
	aRH = m.ExcPending
	if aRH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = Tu
	if Tu != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	m.StepsLeft = b - 1
	fp = Fn16258(m, e, base.I64_extend_i32_u(wT+33))
	a = m.M
	b = m.StepsLeft
	aRI = m.ExcPending
	if aRI != 0 {
		goto a
	}
	if fp == 0 {
		goto bF
	}
	Tv = fp + 32
	*(*int32)(unsafe.Add(a, uint32(fp))) = Tv
	Tw = wT + 1
	if Tw != 0 {
		goto FW
	}
FX:
	aRJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if aRJ != 0 {
		goto FY
	}
	aRM = *(*int32)(unsafe.Add(a, uint32(e)+512))
	*(*int32)(unsafe.Add(a, uint32(e)+512)) = aRM + 1
FZ:
	aRN = *(*int32)(unsafe.Add(a, uint32(e)+500))
	*(*int32)(unsafe.Add(a, uint32(fp)+24)) = aRN
	*(*int32)(unsafe.Add(a, uint32(e)+500)) = fp
	a0U = *(*int64)(unsafe.Add(a, uint32(e)+520))
	*(*int64)(unsafe.Add(a, uint32(fp)+8)) = a0U
	a0V = *(*int64)(unsafe.Add(a, uint32(e)+528))
	*(*int64)(unsafe.Add(a, uint32(fp)+16)) = a0V
	goto bF
FT:
	m.StepsLeft = b - 1
	Fn16297(m, f, 8469886, 0)
	a = m.M
	b = m.StepsLeft
	aRD = m.ExcPending
	if aRD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 5
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
FU:
	m.StepsLeft = b - 1
	aRE = Fn18585(m, j4)
	a = m.M
	b = m.StepsLeft
	wT = aRE & 1073741823
	goto FV
FW:
	base.MemoryCopy(m, Tv, j4, Tw)
	goto FX
FY:
	aRK = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+89)) = uint8(aRK)
	aRL = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(aRL)
	goto FZ
eZ:
	TB = 0
	aRU = *(*int32)(unsafe.Add(a, uint32(c1)+24))
	if aRU != 0 {
		TH = TB
		goto e0
	}
	TC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+89)))
	TD = 0
	if base.B2i32(TC == TD)|base.B2i32(ep != 1) != 0 {
		TH = base.B2i32(TC != TD)
		goto e0
	}
	TE = *(*int32)(unsafe.Add(a, uint32(f)))
	a0W = *(*int64)(unsafe.Add(a, uint32(TE)+520))
	a0X = *(*int64)(unsafe.Add(a, uint32(TE)+528))
	if a0W != 0-a0X {
		goto F0
	}
	aRX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(aRX)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	m.StepsLeft = b - 1
	aRY = Fn16352(m, f)
	a = m.M
	b = m.StepsLeft
	aRZ = m.ExcPending
	if aRZ != 0 {
		goto a
	}
	if aRY == 5 {
		goto F1
	}
	TG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = TG
	if TG == 0 {
		goto F2
	}
	aR2 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(aR2)
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
jW:
	c1 = Tx
	oV = 0
F3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aRO = *(*int32)(unsafe.Add(a, uint32(c1)))
	wU = aRO
	wV = j4
F4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(wU))))
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(wV))))
	if wW == Ty {
		goto F5
	}
	aRR = int32(*(*uint8)(unsafe.Add(a, uint32(wW)+uint32(_consts[7]))))
	aRS = int32(*(*uint8)(unsafe.Add(a, uint32(Ty)+uint32(_consts[7]))))
	if aRR != aRS {
		goto F6
	}
F7:
	Tz = 1
	wU = wU + Tz
	wV = wV + Tz
	goto F4
F6:
	TA = *(*int32)(unsafe.Add(a, uint32(c1)+24))
	if TA != 0 {
		c1 = TA
		oV = oV + 1
		goto F3
	}
	goto jX
F5:
	if wW != 0 {
		goto F7
	}
	if ep != 1 {
		goto eZ
	}
	aRP = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if aRP <= 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	Fn16297(m, f, 8469937, 0)
	a = m.M
	b = m.StepsLeft
	aRQ = m.ExcPending
	if aRQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 5
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
e1:
	TV = *(*int32)(unsafe.Add(a, uint32(e)+500))
	if c1 != TV {
		goto F8
	}
F9:
	if ep == 1 {
		goto Ga
	}
	a0Y = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+520)) = a0Y
	a0Z = *(*int64)(unsafe.Add(a, uint32(c1)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+528)) = a0Z
Gb:
	if base.B2i32(ep != 2)&w3 != 0 {
		goto bF
	}
Gc:
	m.StepsLeft = b - 1
	TX = Fn16556(m, e, ep, TU)
	a = m.M
	b = m.StepsLeft
	aSD = m.ExcPending
	if aSD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = TX
	if TX != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	goto eY
F2:
	aSg = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+89)) = uint8(aSg)
	TU = oV
	w3 = 1
	goto e1
e0:
	aR3 = *(*int32)(unsafe.Add(a, uint32(e)+512))
	TI = aR3 + (oV ^ -1)
	TJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ep == 2 {
		goto Gd
	}
	TO = TJ
	wZ = TB
Ge:
	if TO <= 0 {
		w1 = wZ
		goto e2
	}
	w0 = 4
	TP = 0
Gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR9 = *(*int32)(unsafe.Add(a, uint32(aR8+w0)))
	m.StepsLeft = b - 1
	TQ = Fn16555(m, aR9, ep, TI)
	a = m.M
	b = m.StepsLeft
	aSa = m.ExcPending
	if aSa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = TQ
	if TQ != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	TR = TP + 1
	aSb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if TR < aSb {
		w0 = w0 + 16
		TP = TR
		goto Gf
	}
	w1 = wZ
e2:
	if w1 != 0 {
		goto Gg
	}
Gh:
	aSf = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if aSf == 0 {
		TU = TI
		w3 = TH
		goto e1
	}
	O = f
	P = c
	Q = d
	R = e
	S = g
	T = i
	U = j
	V = h
	goto c
F0:
	m.StepsLeft = b - 1
	aRV = Fn16548(m, f)
	a = m.M
	b = m.StepsLeft
	aRW = m.ExcPending
	if aRW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aRV
	goto n
F1:
	aR0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(aR0)
	TF = 5
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = TF
	aR1 = base.I32_div_s(d-g, int32(20))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aR1
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = TF
	goto n
Gd:
	aR4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	wX = aR4 & 1
	if TJ <= 0 {
		w1 = wX
		goto e2
	}
	wY = 4
	TK = 0
Gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR6 = *(*int32)(unsafe.Add(a, uint32(aR5+wY)))
	m.StepsLeft = b - 1
	TL = Fn16344(m, aR6, 516, wX^1)
	a = m.M
	b = m.StepsLeft
	aR7 = m.ExcPending
	if aR7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = TL
	if TL != 0 {
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	}
	TM = TK + 1
	TN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if TM < TN {
		wY = wY + 16
		TK = TM
		goto Gi
	}
	TO = TN
	wZ = wX
	goto Ge
Gg:
	TS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if TS != 0 {
		goto Gj
	}
Gk:
	m.StepsLeft = b - 1
	Fn16320(m, e)
	a = m.M
	b = m.StepsLeft
	aSd = m.ExcPending
	if aSd != 0 {
		goto a
	}
	aSe = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aSe | 1
	goto Gh
Gj:
	w2 = TS
Gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aSc = 1
	*(*uint8)(unsafe.Add(a, uint32(w2)+152)) = uint8(aSc)
	TT = *(*int32)(unsafe.Add(a, uint32(w2)+8))
	if TT != 0 {
		w2 = TT
		goto Gl
	}
	goto Gk
F8:
	co = TV
Gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aSh = *(*int32)(unsafe.Add(a, uint32(co)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+500)) = aSh
	aSi = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(aSi) <= uint32(co) {
		goto e3
	}
	aSj = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(aSj) <= uint32(co) {
		goto Gn
	}
	aSl = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(co) < uint32(aSl) {
		goto e3
	}
	aSm = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(co))) = aSm
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = co
bG:
	aSz = *(*int32)(unsafe.Add(a, uint32(e)+512))
	*(*int32)(unsafe.Add(a, uint32(e)+512)) = aSz - 1
	TW = *(*int32)(unsafe.Add(a, uint32(e)+500))
	if TW != c1 {
		co = TW
		goto Gm
	}
	goto F9
e3:
	aSn = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if aSn != 0 {
		goto Go
	}
	aSp = *(*int32)(unsafe.Add(a, _consts[13]))
	if aSp != 0 {
		goto Gp
	}
Gq:
	aSx = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aSx].(func(*base.Module, int32))(m, co)
	a = m.M
	b = m.StepsLeft
	aSy = m.ExcPending
	if aSy != 0 {
		goto a
	}
	goto bG
Gn:
	aSk = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(co))) = aSk
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = co
	goto bG
Go:
	m.StepsLeft = b - 1
	Fn16238(m, e, co)
	a = m.M
	b = m.StepsLeft
	aSo = m.ExcPending
	if aSo != 0 {
		goto a
	}
	goto bG
Gp:
	aSq = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aSr = m.T0[aSq].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	b = m.StepsLeft
	aSs = m.ExcPending
	if aSs != 0 {
		goto a
	}
	aSt = 13710252
	aSu = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aSu - aSr
	aSv = 13710288
	aSw = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aSw - 1
	goto Gq
Ga:
	aSA = *(*int32)(unsafe.Add(a, uint32(c1)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+500)) = aSA
	m.StepsLeft = b - 1
	Fn16260(m, e, c1)
	a = m.M
	b = m.StepsLeft
	aSB = m.ExcPending
	if aSB != 0 {
		goto a
	}
	if w3 != 0 {
		goto Gb
	}
	aSC = *(*int32)(unsafe.Add(a, uint32(e)+512))
	*(*int32)(unsafe.Add(a, uint32(e)+512)) = aSC - 1
	goto Gc
jH:
	TY = 0
	aSK = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if aSK != 0 {
		goto Gr
	}
	TZ = *(*int32)(unsafe.Add(a, uint32(a9)+116))
	aSL = int32(*(*uint8)(unsafe.Add(a, uint32(TZ)+8)))
	if aSL == 0 {
		goto Gs
	}
	yQ = int64(*(*uint16)(unsafe.Add(a, uint32(TZ)+24)))
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(a9)+68)))
	if j5 <= 0 {
		yS = yQ
		goto e4
	}
	if 4 <= uint32(j5) {
		goto Gt
	}
	T3 = TY
	Zn = yQ
Gu:
	w5 = T3<<2 + a9 + 120
	T4 = j5 & 3
	Zo = Zn
Gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aSQ = *(*int32)(unsafe.Add(a, uint32(w5)))
	a04 = int64(*(*uint16)(unsafe.Add(a, uint32(aSQ)+24)))
	Zp = (a04 + 1) * Zo
	T5 = T4 - 1
	if T5 != 0 {
		w5 = w5 + 4
		T4 = T5
		Zo = Zp
		goto Gv
	}
	yS = Zp
e4:
	yT = yS
e5:
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = yT
	goto jS
Gr:
	yT = 0
	goto e5
Gs:
	yT = -1
	goto e5
Gt:
	hx = a9 + 132
	T1 = TY
	Zm = yQ
Gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aSM = *(*int32)(unsafe.Add(a, uint32(hx)))
	a00 = int64(*(*uint16)(unsafe.Add(a, uint32(aSM)+24)))
	pF = 1
	T2 = 4
	aSN = *(*int32)(unsafe.Add(a, uint32(hx-T2)))
	a01 = int64(*(*uint16)(unsafe.Add(a, uint32(aSN)+24)))
	aSO = *(*int32)(unsafe.Add(a, uint32(hx-8)))
	a02 = int64(*(*uint16)(unsafe.Add(a, uint32(aSO)+24)))
	aSP = *(*int32)(unsafe.Add(a, uint32(hx-12)))
	a03 = int64(*(*uint16)(unsafe.Add(a, uint32(aSP)+24)))
	yR = (a00 + pF) * ((a01 + pF) * ((a02 + pF) * ((a03 + pF) * Zm)))
	w4 = T1 + T2
	if j5&124 != w4 {
		hx = hx + 16
		T1 = w4
		Zm = yR
		goto Gw
	}
	if j5&3 == 0 {
		yS = yR
		goto e4
	}
	T3 = w4
	Zn = yR
	goto Gu
jI:
	if w6 != 16 {
		Uj = w6
		goto jR
	}
	*(*int64)(unsafe.Add(a, uint32(T6))) = 0
	j8 = 0
	goto aL
jK:
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(fq)+24)))
	aSU = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+1)))
	if aSU != 0 {
		fr = fq
		xa = w7
		yU = pG
		goto cb
	}
	fr = fq
	xa = w7
	yU = pG + base.I64_extend_i32_u(w7)&65535
	goto cb
jM:
	*(*int64)(unsafe.Add(a, uint32(T6))) = Zr
	m.StepsLeft = b - 1
	aSV = Fn16593(m, a9)
	a = m.M
	b = m.StepsLeft
	aSW = m.ExcPending
	if aSW != 0 {
		goto a
	}
	j8 = aSV
	goto aL
jN:
	oW = *(*int32)(unsafe.Add(a, uint32(j7)+20))
	aS1 = *(*int32)(unsafe.Add(a, uint32(oW)+144))
	*(*int32)(unsafe.Add(a, uint32(oW)+144)) = j7
	*(*int32)(unsafe.Add(a, uint32(j7)+16)) = aS1
	aS2 = *(*int32)(unsafe.Add(a, uint32(oW)+128))
	*(*int32)(unsafe.Add(a, uint32(oW)+128)) = aS2 - 1
	w9 = Ua
	oX = Ub
	goto jO
jP:
	aS7 = *(*int32)(unsafe.Add(a, uint32(fr)+56))
	aS8 = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+9)))
	oY = aS7 + aS8
	aS9 = int32(*(*uint8)(unsafe.Add(a, uint32(oY)+9)))
	aTa = int32(*(*uint8)(unsafe.Add(a, uint32(oY)+8)))
	aTb = int32(*(*uint8)(unsafe.Add(a, uint32(oY)+10)))
	Ug = aS9<<16 | aTa<<24 | aTb<<8
	Uh = oY + 11
	goto jQ
jT:
	m.StepsLeft = b - 1
	Fn16563(m, o0)
	a = m.M
	b = m.StepsLeft
	aTp = m.ExcPending
	if aTp != 0 {
		goto a
	}
	goto jU
i9:
	aTt = int32(*(*uint8)(unsafe.Add(a, uint32(xc))))
	o2 = o1
	Ul = aTt
	xd = xc
Gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16566(m, o2, base.I32_extend8_s(Ul), l)
	a = m.M
	b = m.StepsLeft
	aTu = m.ExcPending
	if aTu != 0 {
		goto a
	}
	aTv = int32(*(*uint8)(unsafe.Add(a, uint32(xd))))
	if aTv != 69 {
		goto e6
	}
	Um = o2 + 16
	Un = int32(*(*uint16)(unsafe.Add(a, uint32(Um))))
	if Un&4 == 0 {
		goto e6
	}
	aTw = Un&65497 | 32
	*(*uint16)(unsafe.Add(a, uint32(Um))) = uint16(aTw)
e6:
	Uo = xd + 1
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(Uo))))
	if Up != 0 {
		o2 = o2 + 40
		Ul = Up
		xd = Uo
		goto Gx
	}
	goto ja
jc:
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = dw << 21 >> 31 & 10
	bC = j9 + 1
	cr = cq
	bY = bP
	goto k
jd:
	eq = j9 + 1
	kA = *(*int64)(unsafe.Add(a, uint32(aH)))
	kB = kA>>63 ^ kA
	if uint64(kB) <= 127 {
		goto Gy
	}
	if uint64(kB) <= 32767 {
		goto Gz
	}
	if uint64(kB) <= 8388607 {
		goto GA
	}
	if uint64(kB) <= 2147483647 {
		goto GB
	}
	if uint64(kB) <= 140737488355327 {
		goto GC
	}
	Zt = cq + 8
	if dw&32 != 0 {
		goto GD
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = 6
	bC = eq
	cr = Zt
	bY = bP
	goto k
Gy:
	if 1 < uint64(kA) {
		goto GE
	}
	aTx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+149)))
	if !(uint32(aTx) < 4) {
		*(*int32)(unsafe.Add(a, uint32(aH)+28)) = base.I32_wrap_i64(kA) | 8
		bC = eq
		cr = cq
		bY = bP
		goto k
	}
GE:
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = 1
	bC = eq
	cr = cq + 1
	bY = bP
	goto k
Gz:
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = 2
	bC = eq
	cr = cq + 2
	bY = bP
	goto k
GA:
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = 3
	bC = eq
	cr = cq + 3
	bY = bP
	goto k
GB:
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = 4
	bC = eq
	cr = cq + 4
	bY = bP
	goto k
GC:
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = 5
	bC = eq
	cr = cq + 6
	bY = bP
	goto k
GD:
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = 7
	*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_convert_i64_s(kA)
	aTy = dw&65495 | 8
	*(*uint16)(unsafe.Add(a, uint32(aH)+16)) = uint16(aTy)
	bC = eq
	cr = Zt
	bY = bP
	goto k
je:
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = 7
	bC = j9 + 1
	cr = cq + 8
	bY = bP
	goto k
jf:
	o3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if base.B2i32(cq == 0) == 0 {
		goto GF
	}
	xh = ka
	xi = o3
	yV = bP + base.I64_extend_i32_s(o3)
e7:
	Us = xh
	yW = base.I64_extend_i32_u(xi<<1) + Zu
	Zv = yV
	goto jg
e8:
	m.StepsLeft = b - 1
	aTz = Fn16296(m, aH, Uq, 1)
	a = m.M
	b = m.StepsLeft
	aTA = m.ExcPending
	if aTA != 0 {
		goto a
	}
	if aTz != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	Ur = *(*int32)(unsafe.Add(a, uint32(aH)))
	if Ur != 0 {
		goto GG
	}
GH:
	xg = *(*int32)(unsafe.Add(a, uint32(aH)))
	aTD = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = xg + aTD
	aTE = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+16)))
	aTF = aTE & 63999
	*(*uint16)(unsafe.Add(a, uint32(aH)+16)) = uint16(aTF)
	xh = ka + xg
	xi = xg
	yV = bP
	goto e7
GF:
	xf = ka + o3
	if 0 < xf {
		goto GI
	}
	if dw&16 != 0 {
		Uq = 1
		goto e8
	}
	xh = xf
	xi = o3
	yV = bP
	goto e7
GI:
	Uq = xf
	goto e8
GG:
	aTB = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aTC = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	base.MemoryFill(m, aTB+aTC, int32(0), Ur)
	goto GH
ji:
	kb = bC + 1
	goto jl
jm:
	aTH = *(*int32)(unsafe.Add(a, uint32(bW)+32))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = aTH
	UB = base.I32_wrap_i64(yX)
	goto jp
jn:
	m.StepsLeft = b - 1
	aTJ = Fn16296(m, bW, Uz, 0)
	a = m.M
	b = m.StepsLeft
	aTK = m.ExcPending
	if aTK != 0 {
		goto a
	}
	UA = aTJ
	goto jo
jq:
	aTP = 1040
	*(*uint16)(unsafe.Add(a, uint32(bW)+16)) = uint16(aTP)
	*(*uint32)(unsafe.Add(a, uint32(bW))) = uint32(bY)
	goto jr
js:
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(kb)
	UO = ba + 1
	goto jx
jt:
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bZ)
	xr = 1
	goto ca
ju:
	UC = base.I32_wrap_i64(bZ)
	aTQ = UC & 127
	*(*uint8)(unsafe.Add(a, uint32(ba)+1)) = uint8(aTQ)
	aTR = int32(uint32(UC)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(aTR)
	xr = 2
	goto ca
jv:
	aTS = m.G0
	kc = aTS - 16
	yY = bZ
	kd = 1
	xj = kc + 3
	o5 = 0
GJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aTT = base.I32_wrap_i64(yY) | 128
	*(*uint8)(unsafe.Add(a, uint32(o5+(kc+6)))) = uint8(aTT)
	xk = 1
	xl = o5 + xk
	ZD = int64(uint64(yY) >> 7)
	if ZD != 0 {
		yY = ZD
		kd = kd + xk
		xj = xj + xk
		o5 = xl
		goto GJ
	}
	aTU = int32(*(*uint8)(unsafe.Add(a, uint32(kc)+6)))
	aTV = aTU & 127
	*(*uint8)(unsafe.Add(a, uint32(kc)+6)) = uint8(aTV)
	UD = kd & 3
	UE = 0
	if 4 <= uint32(kd) {
		goto GK
	}
	UJ = o5
	UK = UE
GL:
	xn = ba + UK
	xo = kc + 6 + UJ
	UL = UD
GM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT0 = int32(*(*uint8)(unsafe.Add(a, uint32(xo))))
	*(*uint8)(unsafe.Add(a, uint32(xn))) = uint8(aT0)
	xp = 1
	UM = UL - xp
	if UM != 0 {
		xn = xn + xp
		xo = xo - xp
		UL = UM
		goto GM
	}
GN:
	UN = xl
	goto jw
GK:
	hy = xj
	xm = UE
GO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = ba + xm
	UF = 3
	aTW = int32(*(*uint8)(unsafe.Add(a, uint32(hy+UF))))
	*(*uint8)(unsafe.Add(a, uint32(o6))) = uint8(aTW)
	UG = 1
	UH = 2
	aTX = int32(*(*uint8)(unsafe.Add(a, uint32(hy+UH))))
	*(*uint8)(unsafe.Add(a, uint32(o6+UG))) = uint8(aTX)
	aTY = int32(*(*uint8)(unsafe.Add(a, uint32(hy+UG))))
	*(*uint8)(unsafe.Add(a, uint32(o6+UH))) = uint8(aTY)
	aTZ = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	*(*uint8)(unsafe.Add(a, uint32(o6+UF))) = uint8(aTZ)
	UI = 4
	o7 = xm + UI
	if kd&-4 != o7 {
		hy = hy - UI
		xm = o7
		goto GO
	}
	if UD == 0 {
		goto GN
	}
	UJ = o7 ^ -1 + xl
	UK = o7
	goto GL
jz:
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cp)
	UQ = a3 + 1
	if cp == 0 {
		fs = UQ
		ft = cH
		goto A
	}
	ez = *(*int64)(unsafe.Add(a, uint32(c2)))
	ZE = 56
	ZF = 65280
	ZG = 40
	ZH = 16711680
	ZI = 24
	ZJ = 4278190080
	ZK = 8
	a08 = int64(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(cH))) = int64(uint64(ez<<(uint(ZE)%64)|ez&ZF<<(uint(ZG)%64)|(ez&ZH<<(uint(ZI)%64)|ez&ZJ<<(uint(ZK)%64))|(int64(uint64(ez)>>(uint(ZK)%64))&ZJ|int64(uint64(ez)>>(uint(ZI)%64))&ZH|(int64(uint64(ez)>>(uint(ZG)%64))&ZF|int64(uint64(ez)>>(uint(ZE)%64))))) >> (uint(a08) % 64))
	aT9 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[4]))))
	fs = UQ
	ft = cH + aT9
	goto A
jA:
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cp)
	xs = a3 + 1
	if uint32(cp) < 14 {
		fs = xs
		ft = cH
		goto A
	}
	xt = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	if xt <= 0 {
		fs = xs
		ft = cH
		goto A
	}
	if xt != 0 {
		goto GP
	}
GQ:
	aUb = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	fs = xs
	ft = cH + aUb
	goto A
GP:
	aUa = *(*int32)(unsafe.Add(a, uint32(c2+8)))
	base.MemoryCopy(m, cH, aUa, xt)
	goto GQ
jB:
	aUc = cp & 127
	*(*uint8)(unsafe.Add(a, uint32(a3)+1)) = uint8(aUc)
	aUd = int32(uint32(cp)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(aUd)
	U2 = 2
	goto jE
jC:
	aUe = m.G0
	ke = aUe - 16
	yZ = dB
	kf = 1
	xu = ke + 3
	o8 = 0
GR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aUf = base.I32_wrap_i64(yZ) | 128
	*(*uint8)(unsafe.Add(a, uint32(o8+(ke+6)))) = uint8(aUf)
	xv = 1
	xw = o8 + xv
	ZL = int64(uint64(yZ) >> 7)
	if ZL != 0 {
		yZ = ZL
		kf = kf + xv
		xu = xu + xv
		o8 = xw
		goto GR
	}
	aUg = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+6)))
	aUh = aUg & 127
	*(*uint8)(unsafe.Add(a, uint32(ke)+6)) = uint8(aUh)
	UR = kf & 3
	US = 0
	if 4 <= uint32(kf) {
		goto GS
	}
	UX = o8
	UY = US
GT:
	xy = a3 + UY
	xz = ke + 6 + UX
	UZ = UR
GU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aUm = int32(*(*uint8)(unsafe.Add(a, uint32(xz))))
	*(*uint8)(unsafe.Add(a, uint32(xy))) = uint8(aUm)
	xA = 1
	U0 = UZ - xA
	if U0 != 0 {
		xy = xy + xA
		xz = xz - xA
		UZ = U0
		goto GU
	}
GV:
	U1 = xw
	goto jD
GS:
	hz = xu
	xx = US
GW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o9 = a3 + xx
	UT = 3
	aUi = int32(*(*uint8)(unsafe.Add(a, uint32(hz+UT))))
	*(*uint8)(unsafe.Add(a, uint32(o9))) = uint8(aUi)
	UU = 1
	UV = 2
	aUj = int32(*(*uint8)(unsafe.Add(a, uint32(hz+UV))))
	*(*uint8)(unsafe.Add(a, uint32(o9+UU))) = uint8(aUj)
	aUk = int32(*(*uint8)(unsafe.Add(a, uint32(hz+UU))))
	*(*uint8)(unsafe.Add(a, uint32(o9+UV))) = uint8(aUk)
	aUl = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	*(*uint8)(unsafe.Add(a, uint32(o9+UT))) = uint8(aUl)
	UW = 4
	pa = xx + UW
	if kf&-4 != pa {
		hz = hz - UW
		xx = pa
		goto GW
	}
	if UR == 0 {
		goto GV
	}
	UX = pa ^ -1 + xw
	UY = pa
	goto GT
jF:
	aUv = *(*int32)(unsafe.Add(a, uint32(c2+8)))
	base.MemoryCopy(m, cH, aUv, xC)
	goto jG
i7:
	Va = 32
	Vb = 65499
	goto i8
i2:
	Vg = xE
	goto i3
i4:
	Vi = Vg
	goto i5
iZ:
	xF = int32(*(*int8)(unsafe.Add(a, uint32(aP)+1)))
	Vk = xF & 255
	if 0 <= xF {
		goto GX
	}
	xG = int32(*(*int8)(unsafe.Add(a, uint32(aP)+2)))
	if 0 <= xG {
		goto GY
	}
	Vl = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	ZN = base.I64_extend_i32_u(Vl) & 255
	if 0 <= Vl {
		eA = ZN
		fv = aP
		goto P
	}
	Vm = int32(*(*int8)(unsafe.Add(a, uint32(aP)+3)))
	y0 = 255
	ZO = base.I64_extend_i32_u(Vm)&y0 ^ (base.I64_extend_i32_u(xF)&y0<<14 ^ base.I64_extend_i32_u(xG)&y0<<7 ^ ZN<<21) ^ 270548992
	if 0 <= Vm {
		eA = ZO
		fv = aP + 3
		goto P
	}
	Vn = int32(*(*int8)(unsafe.Add(a, uint32(aP)+4)))
	ZP = base.I64_extend_i32_u(Vn)&255 ^ ZO<<7 ^ 16384
	if 0 <= Vn {
		eA = ZP
		fv = aP + 4
		goto P
	}
	Vo = int32(*(*int8)(unsafe.Add(a, uint32(aP)+5)))
	ZQ = base.I64_extend_i32_u(Vo)&255 ^ ZP<<7 ^ 16384
	if 0 <= Vo {
		eA = ZQ
		fv = aP + 5
		goto P
	}
	Vp = int32(*(*int8)(unsafe.Add(a, uint32(aP)+6)))
	ZR = base.I64_extend_i32_u(Vp)&255 ^ ZQ<<7 ^ 16384
	if 0 <= Vp {
		eA = ZR
		fv = aP + 6
		goto P
	}
	Vq = int32(*(*int8)(unsafe.Add(a, uint32(aP)+7)))
	ZS = base.I64_extend_i32_u(Vq)&255 ^ ZR<<7 ^ 16384
	if 0 <= Vq {
		eA = ZS
		fv = aP + 7
		goto P
	}
	a09 = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	eA = a09 | ZS<<8 ^ 32768
	fv = aP + 8
P:
	if 4294967296 <= uint64(eA) {
		goto GZ
	}
	Vr = base.I32_wrap_i64(eA)
G0:
	xH = Vr
	xI = fv - aP + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(ct))) = xH
	xJ = xI & 255
	goto i0
GX:
	aUI = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	xH = aUI&127<<7 | Vk
	xI = 2
	goto e9
GY:
	aUJ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	xH = xG&255 | (Vk<<7&16256 | aUJ&127<<14)
	xI = 3
	goto e9
GZ:
	Vr = -1
	goto G0
i1:
	Vt = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = Vt
	*(*int32)(unsafe.Add(a, uint32(ap)+68)) = Vt
	Vu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 98307 < uint32(Vu) {
		goto Q
	}
	aUL = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if uint32(Vu) <= uint32(aUL) {
		pb = xK
		goto b6
	}
	goto Q
iT:
	VA = xM
	goto iU
iV:
	VC = VA
	goto iW
iX:
	*(*int32)(unsafe.Add(a, uint32(pc)+12)) = xL
	aUP = 16400
	*(*uint16)(unsafe.Add(a, uint32(pc)+16)) = uint16(aUP)
	xN = 0
	goto iY
iF:
	a1b = int64(*(*uint8)(unsafe.Add(a, uint32(xS)+uint32(_consts[4]))))
	Z0 = a1b
	fx = aN + 1
	goto iM
iG:
	aUW = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	xV = aUW&127<<7 | VH
	xW = 2
	goto b4
iH:
	aUX = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	xV = xU&255 | (VH<<7&16256 | aUX&127<<14)
	xW = 3
	goto b4
iI:
	VO = -1
	goto iJ
iK:
	VP = int32(uint32(pg-12) >> 1)
	goto iL
iN:
	if uint32(fx) < uint32(pe) {
		aN = fx
		pf = pf + 4
		xR = xX
		ZT = pH
		goto iE
	}
	goto iO
iP:
	if uint32(pe) < uint32(fx) {
		goto b5
	}
	a1d = int64(*(*uint32)(unsafe.Add(a, uint32(ap)+72)))
	if pH != a1d {
		goto b5
	}
	xY = fx
	kh = xX
	goto aJ
iQ:
	xY = pe
	kh = 0
	goto aJ
iR:
	aU2 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aU2 == 0 {
		goto Q
	}
	goto iS
iA:
	aU7 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aU7 == 0 {
		ph = kh
		goto ac
	}
	goto iB
iy:
	ki = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aVc = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+17)))
	if aVc&144 != 0 {
		goto G1
	}
	aVe = *(*int32)(unsafe.Add(a, uint32(ki)+16))
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = aVe
	a1f = *(*int64)(unsafe.Add(a, uint32(ki)+8))
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = a1f
	a1g = *(*int64)(unsafe.Add(a, uint32(ki)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = a1g
	aVf = int32(*(*uint8)(unsafe.Add(a, uint32(ki)+17)))
	if aVf&32 == 0 {
		goto G2
	}
G3:
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
G1:
	m.StepsLeft = b - 1
	Fn16564(m, c3, ki, 8192)
	a = m.M
	b = m.StepsLeft
	aVd = m.ExcPending
	if aVd != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
G2:
	aVg = int32(*(*uint16)(unsafe.Add(a, uint32(c3)+16)))
	aVh = aVg&36863 | 8192
	*(*uint16)(unsafe.Add(a, uint32(c3)+16)) = uint16(aVh)
	goto G3
iz:
	m.StepsLeft = b - 1
	Fn16300(m, c3)
	a = m.M
	b = m.StepsLeft
	aVj = m.ExcPending
	if aVj != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ii:
	m.StepsLeft = b - 1
	Fn16300(m, W)
	a = m.M
	b = m.StepsLeft
	aVn = m.ExcPending
	if aVn != 0 {
		goto a
	}
	goto ij
ik:
	aVq = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	aVr = *(*int32)(unsafe.Add(a, uint32(xZ)))
	aE = aVq + aVr
	x0 = *(*int32)(unsafe.Add(a, uint32(c)+640))
	switch x0 {
	case 0, 11:
		goto G4
	case 1:
		goto G5
	case 2:
		goto G6
	case 3:
		goto G7
	case 4:
		goto G8
	case 5:
		goto G9
	case 6:
		goto Ha
	case 7:
		goto Hb
	case 8, 9:
		goto Hc
	case 10:
		goto Hd
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(W)+18)) = uint8(l)
	fy = int32(uint32(x0-12) >> 1)
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = fy
	VW = fy + 2
	aVI = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if aVI < VW {
		goto He
	}
	VX = *(*int32)(unsafe.Add(a, uint32(W)+32))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = VX
	VY = VX
Hf:
	if fy != 0 {
		goto Hg
	}
Hh:
	aVO = *(*int32)(unsafe.Add(a, uint32(W)+8))
	VZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aVO+fy))) = uint8(VZ)
	aVP = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*uint8)(unsafe.Add(a, uint32(aVP+fy)+1)) = uint8(VZ)
	aVQ = *(*int32)(unsafe.Add(a, uint32(c)+640))
	V0 = 1
	aVR = int32(*(*uint16)(unsafe.Add(a, uint32(aVQ&V0<<(uint(V0)%32))+uint32(_consts[40]))))
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVR)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
Hd:
	VV = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = VV
	*(*int32)(unsafe.Add(a, uint32(W))) = VV
	aVH = 1025
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVH)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
Hc:
	aVG = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVG)
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(x0 - 8)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
Hb:
	a1u = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+7)))
	a1v = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	a1w = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	a1x = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	a1y = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+3)))
	a1z = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	a1A = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+5)))
	a1B = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+6)))
	y2 = a1u + (a1v<<48 | a1w<<56 | a1x<<40 | a1y<<32 | a1z<<24 | a1A<<16 | a1B<<8)
	*(*int64)(unsafe.Add(a, uint32(W))) = y2
	VS = 8
	if y2&4503599627370495 != 0 {
		goto Hi
	}
	VT = VS
Hj:
	Z1 = 9218868437227405312
	if y2&Z1 != Z1 {
		goto Hk
	}
	VU = VT
Hl:
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(VU)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
Ha:
	a1m = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+7)))
	a1n = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+6)))
	a1o = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+5)))
	a1p = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	a1q = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+3)))
	a1r = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	a1s = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	a1t = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aVF = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVF)
	*(*int64)(unsafe.Add(a, uint32(W))) = a1m + (a1s<<48 | a1t<<56 | a1r<<40 | a1q<<32 | a1p<<24 | a1o<<16 | a1n<<8)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
G9:
	aVC = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	aVD = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	a1i = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+5)))
	a1j = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	a1k = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+3)))
	a1l = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	aVE = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVE)
	*(*int64)(unsafe.Add(a, uint32(W))) = a1i | (a1k<<16 | a1l<<24 | a1j<<8) | base.I64_extend_i32_u(aVC|aVD<<8)<<32
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
G8:
	VQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	aVB = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVB)
	VR = 16711935
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_s(base.I32_rotr(VQ, int32(24))&VR | base.I32_rotr(VQ&VR, int32(8)))
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
G7:
	aVx = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	aVy = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	aVz = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	aVA = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVA)
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_s(aVx | (aVy<<8 | aVz<<16))
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
G6:
	aVu = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	aVv = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	aVw = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVw)
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_s(aVu | aVv<<8)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
G5:
	a1h = int64(*(*int8)(unsafe.Add(a, uint32(aE))))
	aVt = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVt)
	*(*int64)(unsafe.Add(a, uint32(W))) = a1h
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
G4:
	aVs = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVs)
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
Hi:
	VT = 1
	goto Hj
Hk:
	VU = VS
	goto Hl
He:
	aVJ = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if aVJ < fy {
		goto p
	}
	aVK = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVK)
	m.StepsLeft = b - 1
	aVL = Fn16296(m, W, VW, 0)
	a = m.M
	b = m.StepsLeft
	aVM = m.ExcPending
	if aVM != 0 {
		goto a
	}
	if aVL != 0 {
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	}
	aVN = *(*int32)(unsafe.Add(a, uint32(W)+8))
	VY = aVN
	goto Hf
Hg:
	base.MemoryCopy(m, VY, aE, fy)
	goto Hh
b2:
	Z3 = int64(*(*uint32)(unsafe.Add(a, uint32(xZ))))
	V7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if 128 <= uint32(a4) {
		goto Hm
	}
	aWc = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[4]))))
	dx = aWc
Hn:
	V8 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	aWd = *(*int32)(unsafe.Add(a, uint32(V8)+128))
	if aWd < dx {
		pm = 18
		goto az
	}
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+18)))
	if uint32(dx) < 4001 {
		goto fa
	}
	aWe = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if aWe != 0 {
		goto fa
	}
	aWf = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+5)))
	if aWf&16 != 0 {
		goto Ho
	}
	m.StepsLeft = b - 1
	fz = Fn16258(m, V8, 32)
	a = m.M
	b = m.StepsLeft
	aWh = m.ExcPending
	if aWh != 0 {
		goto a
	}
	if fz == 0 {
		goto Hp
	}
	pI = 0
	*(*int64)(unsafe.Add(a, uint32(fz)+24)) = pI
	*(*int64)(unsafe.Add(a, uint32(fz)+16)) = pI
	*(*int64)(unsafe.Add(a, uint32(fz)+8)) = pI
	*(*int64)(unsafe.Add(a, uint32(fz))) = pI
	*(*int32)(unsafe.Add(a, uint32(ap)+80)) = fz
	aWi = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+5)))
	aWj = aWi | 16
	*(*uint8)(unsafe.Add(a, uint32(ap)+5)) = uint8(aWj)
	bN = fz
Hq:
	kj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if kj == 0 {
		goto bH
	}
	aWk = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	if aWk != dc {
		kk = kj
		goto aA
	}
	aWl = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	if aWl != V7 {
		kk = kj
		goto aA
	}
	aWm = *(*int32)(unsafe.Add(a, uint32(bN)+24))
	if aWm != t {
		kk = kj
		goto aA
	}
	aWn = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	if aWn != a4 {
		kk = kj
		goto aA
	}
	a1X = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	aWo = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	m.StepsLeft = b - 1
	a1Y = Fn16607(m, aWo)
	a = m.M
	b = m.StepsLeft
	aWp = m.ExcPending
	if aWp != 0 {
		goto a
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if a1X == a1Y {
		pk = x4
		goto fb
	}
	if x4 == 0 {
		goto bH
	}
	kk = x4
aA:
	pi = kk - 8
	Z4 = *(*int64)(unsafe.Add(a, uint32(pi)))
	if 2 <= uint64(Z4) {
		goto Hr
	}
	aWq = *(*int32)(unsafe.Add(a, _consts[13]))
	if aWq != 0 {
		goto Hs
	}
Ht:
	aWy = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aWy].(func(*base.Module, int32))(m, pi)
	a = m.M
	b = m.StepsLeft
	aWz = m.ExcPending
	if aWz != 0 {
		goto a
	}
bH:
	aWA = *(*int32)(unsafe.Add(a, _consts[15]))
	if aWA == 0 {
		goto Hu
	}
Hv:
	m.StepsLeft = b - 1
	x5 = Fn16244(m, base.I64_extend_i32_u(dx+12))
	a = m.M
	b = m.StepsLeft
	aWD = m.ExcPending
	if aWD != 0 {
		goto a
	}
	if x5 != 0 {
		goto Hw
	}
Hx:
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	kl = 7
fc:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = kl
	if kl == 0 {
		v = f
		w = c
		x = d
		y = e
		z = k
		A = l
		B = g
		C = n
		D = u
		E = i
		F = t
		G = o
		H = p
		I = q
		J = r
		K = s
		L = j
		N = h
		goto b
	}
	switch kl - 7 {
	case 0:
		at = f
		au = c
		av = d
		ar = e
		aw = g
		ax = i
		ay = j
		az = h
		goto e
	default:
		O = f
		P = c
		Q = d
		R = e
		S = g
		T = i
		U = j
		V = h
		goto c
	case 11:
		goto p
	}
il:
	if x1 == 128 {
		goto b3
	}
	if uint32(a4) < 12 {
		goto in
	}
	if base.B2i32(a4&1 == 0)|base.B2i32(x1 == 192) != 0 {
		goto b3
	}
	goto im
iw:
	aWa = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aWa)
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(a4 - 8)
	goto j
iv:
	a1P = int64(*(*uint8)(unsafe.Add(a, _consts[41])))
	a1Q = int64(*(*uint8)(unsafe.Add(a, _consts[42])))
	a1R = int64(*(*uint8)(unsafe.Add(a, _consts[34])))
	a1S = int64(*(*uint8)(unsafe.Add(a, _consts[43])))
	a1T = int64(*(*uint8)(unsafe.Add(a, _consts[44])))
	a1U = int64(*(*uint8)(unsafe.Add(a, _consts[45])))
	a1V = int64(*(*uint8)(unsafe.Add(a, _consts[46])))
	a1W = int64(*(*uint8)(unsafe.Add(a, _consts[47])))
	y3 = a1P + (a1Q<<48 | a1R<<56 | a1S<<40 | a1T<<32 | a1U<<24 | a1V<<16 | a1W<<8)
	*(*int64)(unsafe.Add(a, uint32(W))) = y3
	V4 = 8
	if y3&4503599627370495 != 0 {
		goto Hy
	}
	V5 = V4
Hz:
	Z2 = 9218868437227405312
	if y3&Z2 != Z2 {
		goto HA
	}
	V6 = V5
HB:
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(V6)
	goto j
iu:
	a1H = int64(*(*uint8)(unsafe.Add(a, _consts[41])))
	a1I = int64(*(*uint8)(unsafe.Add(a, _consts[47])))
	a1J = int64(*(*uint8)(unsafe.Add(a, _consts[46])))
	a1K = int64(*(*uint8)(unsafe.Add(a, _consts[45])))
	a1L = int64(*(*uint8)(unsafe.Add(a, _consts[44])))
	a1M = int64(*(*uint8)(unsafe.Add(a, _consts[43])))
	a1N = int64(*(*uint8)(unsafe.Add(a, _consts[42])))
	a1O = int64(*(*uint8)(unsafe.Add(a, _consts[34])))
	aV9 = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aV9)
	*(*int64)(unsafe.Add(a, uint32(W))) = a1H + (a1N<<48 | a1O<<56 | a1M<<40 | a1L<<32 | a1K<<24 | a1J<<16 | a1I<<8)
	goto j
it:
	aV6 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	aV7 = int32(*(*int8)(unsafe.Add(a, _consts[34])))
	a1D = int64(*(*uint8)(unsafe.Add(a, _consts[46])))
	a1E = int64(*(*uint8)(unsafe.Add(a, _consts[45])))
	a1F = int64(*(*uint8)(unsafe.Add(a, _consts[44])))
	a1G = int64(*(*uint8)(unsafe.Add(a, _consts[43])))
	aV8 = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aV8)
	*(*int64)(unsafe.Add(a, uint32(W))) = a1D | (a1F<<16 | a1G<<24 | a1E<<8) | base.I64_extend_i32_u(aV6|aV7<<8)<<32
	goto j
is:
	V2 = *(*int32)(unsafe.Add(a, _consts[34]))
	aV5 = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aV5)
	V3 = 16711935
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_s(base.I32_rotr(V2, int32(24))&V3 | base.I32_rotr(V2&V3, int32(8)))
	goto j
ir:
	aV1 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	aV2 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	aV3 = int32(*(*int8)(unsafe.Add(a, _consts[34])))
	aV4 = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aV4)
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_s(aV1 | (aV2<<8 | aV3<<16))
	goto j
iq:
	aVY = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	aVZ = int32(*(*int8)(unsafe.Add(a, _consts[34])))
	aV0 = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aV0)
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_s(aVY | aVZ<<8)
	goto j
ip:
	a1C = int64(*(*int8)(unsafe.Add(a, _consts[34])))
	aVX = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVX)
	*(*int64)(unsafe.Add(a, uint32(W))) = a1C
	goto j
io:
	aVW = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVW)
	goto j
ix:
	V1 = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V1
	aVV = 1025
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aVV)
	*(*int32)(unsafe.Add(a, uint32(W))) = V1
	goto j
Hy:
	V5 = 1
	goto Hz
HA:
	V6 = V4
	goto HB
az:
	kl = pm
	goto fc
Hm:
	dx = int32(uint32(a4-12) >> 1)
	goto Hn
aB:
	aXb = int32(*(*uint16)(unsafe.Add(a, uint32(W)+16)))
	aXc = aXb & 49151
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aXc)
	pm = pl
	goto az
fa:
	aWO = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	m.StepsLeft = b - 1
	Wd = Fn16376(m, aWO, base.I32_wrap_i64(Z3), dx, W)
	a = m.M
	b = m.StepsLeft
	aWP = m.ExcPending
	if aWP != 0 {
		goto a
	}
	if Wd != 0 {
		pm = Wd
		goto az
	}
	aF = *(*int32)(unsafe.Add(a, uint32(W)+8))
	switch a4 {
	case 0, 11:
		goto HC
	case 1:
		goto HD
	case 2:
		goto HE
	case 3:
		goto HF
	case 4:
		goto HG
	case 5:
		goto HH
	case 6:
		goto HI
	case 7:
		goto HJ
	case 8, 9:
		goto HK
	case 10:
		goto HL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aF
	x6 = 1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = int32(uint32(a4-12) >> (uint(x6) % 32))
	aW6 = int32(*(*uint16)(unsafe.Add(a, uint32(a4&x6<<(uint(x6)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aW6)
m:
	x7 = 0
	Wk = 1
	if base.B2i32(a4&Wk == x7)|base.B2i32(x3 != Wk) != 0 {
		pl = x7
		goto aB
	}
	aW7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aW8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aW7+dx))) = uint8(aW8)
	aW9 = int32(*(*uint16)(unsafe.Add(a, uint32(W)+16)))
	aXa = aW9 | 512
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aXa)
	pl = x7
	goto aB
Ho:
	aWg = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	bN = aWg
	goto Hq
Hp:
	*(*int32)(unsafe.Add(a, uint32(ap)+80)) = 0
	kl = 7
	goto fc
fb:
	Wc = pk - 8
	a10 = *(*int64)(unsafe.Add(a, uint32(Wc)))
	*(*int64)(unsafe.Add(a, uint32(Wc))) = a10 + 1
	Z5 = base.I64_extend_i32_u(dx)
	if a4&1 != 0 {
		goto HM
	}
	m.StepsLeft = b - 1
	aWM = Fn16299(m, W, pk, Z5, 0, 10716)
	a = m.M
	b = m.StepsLeft
	aWN = m.ExcPending
	if aWN != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(W)+18)) = uint8(x3)
	pl = aWM
	goto aB
Hr:
	*(*int64)(unsafe.Add(a, uint32(pi))) = Z4 - 1
	goto bH
Hs:
	aWr = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	aWs = m.T0[aWr].(func(*base.Module, int32) int32)(m, pi)
	a = m.M
	b = m.StepsLeft
	aWt = m.ExcPending
	if aWt != 0 {
		goto a
	}
	aWu = 13710252
	aWv = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aWv - aWs
	aWw = 13710288
	aWx = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aWx - 1
	goto Ht
Hw:
	*(*int64)(unsafe.Add(a, uint32(x5))) = 1
	pj = x5 + 8
	*(*int32)(unsafe.Add(a, uint32(bN))) = pj
	aWE = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	m.StepsLeft = b - 1
	V9 = Fn16419(m, aWE, base.I32_wrap_i64(Z3), dx, pj, 0)
	a = m.M
	b = m.StepsLeft
	aWF = m.ExcPending
	if aWF != 0 {
		goto a
	}
	if V9 != 0 {
		pm = V9
		goto az
	}
	Wa = pj + dx
	Wb = 0
	*(*uint8)(unsafe.Add(a, uint32(Wa)+2)) = uint8(Wb)
	*(*uint16)(unsafe.Add(a, uint32(Wa))) = uint16(Wb)
	*(*int32)(unsafe.Add(a, uint32(bN)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = V7
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = dc
	aWG = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	m.StepsLeft = b - 1
	a1Z = Fn16607(m, aWG)
	a = m.M
	b = m.StepsLeft
	aWH = m.ExcPending
	if aWH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = a1Z
	pk = pj
	goto fb
Hu:
	m.StepsLeft = b - 1
	aWB = Fn16243(m)
	a = m.M
	b = m.StepsLeft
	aWC = m.ExcPending
	if aWC != 0 {
		goto a
	}
	if aWB != 0 {
		goto Hx
	}
	goto Hv
HM:
	m.StepsLeft = b - 1
	aWI = Fn16299(m, W, pk, Z5, x3|128, 10716)
	a = m.M
	b = m.StepsLeft
	aWJ = m.ExcPending
	if aWJ != 0 {
		goto a
	}
	aWK = int32(*(*uint16)(unsafe.Add(a, uint32(W)+16)))
	aWL = aWK | 512
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aWL)
	pl = aWI
	goto aB
HK:
	aW5 = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aW5)
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(a4 - 8)
	goto m
HJ:
	a2e = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+7)))
	a2f = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	a2g = int64(*(*uint8)(unsafe.Add(a, uint32(aF))))
	a2h = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	a2i = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+3)))
	a2j = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	a2k = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	a2l = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+6)))
	y4 = a2e + (a2f<<48 | a2g<<56 | a2h<<40 | a2i<<32 | a2j<<24 | a2k<<16 | a2l<<8)
	*(*int64)(unsafe.Add(a, uint32(W))) = y4
	Wh = 8
	if y4&4503599627370495 != 0 {
		goto HN
	}
	Wi = Wh
HO:
	Z6 = 9218868437227405312
	if y4&Z6 != Z6 {
		goto HP
	}
	Wj = Wi
HQ:
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(Wj)
	goto m
HI:
	a16 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+7)))
	a17 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+6)))
	a18 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	a19 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	a2a = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+3)))
	a2b = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	a2c = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	a2d = int64(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aW4 = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aW4)
	*(*int64)(unsafe.Add(a, uint32(W))) = a16 + (a2c<<48 | a2d<<56 | a2b<<40 | a2a<<32 | a19<<24 | a18<<16 | a17<<8)
	goto m
HH:
	aW1 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	aW2 = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	a12 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	a13 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	a14 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+3)))
	a15 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	aW3 = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aW3)
	*(*int64)(unsafe.Add(a, uint32(W))) = a12 | (a14<<16 | a15<<24 | a13<<8) | base.I64_extend_i32_u(aW1|aW2<<8)<<32
	goto m
HG:
	Wf = *(*int32)(unsafe.Add(a, uint32(aF)))
	aW0 = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aW0)
	Wg = 16711935
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_s(base.I32_rotr(Wf, int32(24))&Wg | base.I32_rotr(Wf&Wg, int32(8)))
	goto m
HF:
	aWW = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	aWX = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	aWY = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	aWZ = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aWZ)
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_s(aWW | (aWX<<8 | aWY<<16))
	goto m
HE:
	aWT = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	aWU = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	aWV = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aWV)
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_s(aWT | aWU<<8)
	goto m
HD:
	a11 = int64(*(*int8)(unsafe.Add(a, uint32(aF))))
	aWS = 4
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aWS)
	*(*int64)(unsafe.Add(a, uint32(W))) = a11
	goto m
HC:
	aWR = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aWR)
	goto m
HL:
	We = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = We
	aWQ = 1025
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(aWQ)
	*(*int32)(unsafe.Add(a, uint32(W))) = We
	goto m
HN:
	Wi = 1
	goto HO
HP:
	Wj = Wh
	goto HQ
ih:
	Wm = 20
	v = f
	w = c
	x = g + Wl*Wm - Wm
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
ib:
	Wr = c + 528
	fI = *(*int64)(unsafe.Add(a, uint32(Wr)))
	if aO == int64(-9223372036854775807-1) {
		goto HR
	}
	if aO <= 0 {
		goto HS
	}
	if base.B2i32(-9223372036854775807-fI <= 1-aO)|base.B2i32(0 <= fI) != 0 {
		goto fd
	}
	pn = 1
bI:
	if pn == 0 {
		goto aG
	}
	goto y
id:
	if aO == 0 {
		goto x
	}
	if base.B2i32(aO == -1)&base.B2i32(dC == int64(-9223372036854775807-1)) != 0 {
		goto y
	}
	a2q = base.I64_div_s(dC, aO)
	y5 = a2q
	goto b0
ic:
	Wo = c + 528
	eC = *(*int64)(unsafe.Add(a, uint32(Wo)))
	if 0 < aO {
		goto HT
	}
	if 0 <= aO {
		goto aC
	}
	if 0 < eC {
		goto HU
	}
	if 0 <= eC {
		goto aC
	}
	Wq = 1
	Z7 = int64(-9223372036854775807 - 1)
	if base.B2i32(aO == Z7)|base.B2i32(eC == Z7) != 0 {
		hA = Wq
		goto Y
	}
	Z8 = 0
	a2p = base.I64_div_u_s(int64(9223372036854775807), Z8-aO)
	if uint64(a2p) < uint64(Z8-eC) {
		hA = Wq
		goto Y
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(Wo))) = aO * eC
	hA = 0
Y:
	if hA == 0 {
		goto aG
	}
	goto y
ia:
	if 0 <= aO {
		goto HV
	}
	if 0 <= dC {
		goto fe
	}
	if aO+1 < -9223372036854775807-dC {
		goto y
	}
fe:
	y5 = aO + dC
	goto b0
HV:
	if base.B2i32(dC <= 0)|base.B2i32(uint64(aO) <= uint64(dC^9223372036854775807)) != 0 {
		goto fe
	}
	goto y
HT:
	Wp = 1
	a2m = base.I64_div_u_s(int64(9223372036854775807), aO)
	if a2m < eC {
		hA = Wp
		goto Y
	}
	a2n = base.I64_div_u_s(int64(-9223372036854775807-1), aO)
	if 0-a2n <= eC {
		goto aC
	}
	hA = Wp
	goto Y
HU:
	a2o = base.I64_div_u_s(int64(-9223372036854775807-1), eC)
	if uint64(0-a2o) <= uint64(aO) {
		goto aC
	}
	hA = 1
	goto Y
ie:
	Z9 = 1
	goto ig
ff:
	*(*int64)(unsafe.Add(a, uint32(Wr))) = aab
	pn = 0
	goto bI
HR:
	if 0 <= fI {
		pn = 1
		goto bI
	}
	aab = fI & 9223372036854775807
	goto ff
fd:
	aab = fI - aO
	goto ff
HS:
	aaa = 0
	if base.B2i32(fI <= aaa)|base.B2i32(uint64(aaa-aO) <= uint64(fI^9223372036854775807)) != 0 {
		goto fd
	}
	pn = 1
	goto bI
hV:
	a2R = *(*float64)(unsafe.Add(a, uint32(cd)))
	eD = a2R
	goto aH
hW:
	a2s = *(*int64)(unsafe.Add(a, uint32(cd)))
	eD = base.F64_convert_i64_s(a2s)
	goto aH
hX:
	a2T = *(*float64)(unsafe.Add(a, uint32(b2)))
	fL = a2T
	goto aI
hY:
	a2t = *(*int64)(unsafe.Add(a, uint32(b2)))
	fL = base.F64_convert_i64_s(a2t)
	goto aI
aD:
	if base.F64_ne(hJ, hJ) != 0 {
		goto x
	}
	aak = hJ
	goto h9
hZ:
	hJ = base.F64_add(eD, fL)
	goto aD
h2:
	if base.F64_eq(eD, float64(0)) != 0 {
		goto x
	}
	hJ = base.F64_div(fL, eD)
	goto aD
h1:
	hJ = base.F64_mul(eD, fL)
	goto aD
h0:
	hJ = base.F64_sub(fL, eD)
	goto aD
h3:
	a2u = *(*int64)(unsafe.Add(a, uint32(cd)))
	fJ = a2u
	goto aa
h4:
	zq = *(*float64)(unsafe.Add(a, uint32(cd)))
	if base.F64_lt(zq, float64(-9.223372036854775e+18)) != 0 {
		goto HW
	}
	if base.F64_gt(zq, float64(9.223372036854775e+18)) != 0 {
		goto HX
	}
	fJ = base.I64_trunc_sat_f64_s(zq)
	goto aa
HW:
	fJ = int64(-9223372036854775807 - 1)
	goto aa
HX:
	fJ = 9223372036854775807
	goto aa
h5:
	a2w = *(*int64)(unsafe.Add(a, uint32(b2)))
	hH = a2w
	goto ab
h6:
	zr = *(*float64)(unsafe.Add(a, uint32(b2)))
	if base.F64_lt(zr, float64(-9.223372036854775e+18)) != 0 {
		goto HY
	}
	if base.F64_gt(zr, float64(9.223372036854775e+18)) != 0 {
		goto HZ
	}
	hH = base.I64_trunc_sat_f64_s(zr)
	goto ab
HY:
	hH = int64(-9223372036854775807 - 1)
	goto ab
HZ:
	hH = 9223372036854775807
	goto ab
h7:
	aae = 1
	goto h8
hU:
	m.StepsLeft = b - 1
	Fn16300(m, c8)
	a = m.M
	b = m.StepsLeft
	aXn = m.ExcPending
	if aXn != 0 {
		goto a
	}
	v = f
	w = c
	x = d
	y = e
	z = k
	A = l
	B = g
	C = n
	D = u
	E = i
	F = t
	G = o
	H = p
	I = q
	J = r
	K = s
	L = j
	N = h
	goto b
hQ:
	*(*int32)(unsafe.Add(a, uint32(ar)+304)) = 1
	goto hR
H0:
	ye = 0
	hI = -1
	goto bT
bU:
	aX6 = *(*int32)(unsafe.Add(a, uint32(c4)+180))
	*(*int32)(unsafe.Add(a, uint32(c4)+180)) = aX6 + base.I32_wrap_i64(y8)
	aX7 = *(*int32)(unsafe.Add(a, uint32(bg)+512))
	m.G0 = bg + 736
	m.StepsLeft = b
	return aX7
hP:
	*(*int32)(unsafe.Add(a, uint32(bg)+512)) = 9
	goto H0
hO:
	aXF = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+83)))
	if aXF == 0 {
		goto H1
	}
	yf = 7
H2:
	*(*int32)(unsafe.Add(a, uint32(bg)+512)) = yf
	fA = yf
H3:
	if fA == 3082 {
		fB = fA
		goto fg
	}
	aXH = *(*int32)(unsafe.Add(a, uint32(c4)+124))
	if aXH != 0 {
		fB = fA
		goto fg
	}
	switch fA - 100 {
	case 0:
		goto H4
	case 1:
		goto H5
	default:
	}
	if fA == 516 {
		kn = 8813357
		goto aE
	}
	yg = fA & 255
	if base.B2i32(28 < uint32(yg))|int32(1)<<(uint(yg)%32)&21037060 != 0 {
		kn = 8523106
		goto aE
	}
	aXI = *(*int32)(unsafe.Add(a, uint32(yg<<2)+uint32(_consts[48])))
	kn = aXI
aE:
	*(*int32)(unsafe.Add(a, uint32(bg))) = kn
	m.StepsLeft = b - 1
	Fn16297(m, c4, 8515931, bg)
	a = m.M
	b = m.StepsLeft
	aXJ = m.ExcPending
	if aXJ != 0 {
		goto a
	}
	aXK = *(*int32)(unsafe.Add(a, uint32(bg)+512))
	fB = aXK
fg:
	*(*int32)(unsafe.Add(a, uint32(c4)+36)) = fB
	if base.B2i32(fB == 3082)|base.B2i32(fB&251 != 10) == 0 {
		goto H6
	}
	yh = fB
H7:
	if yh&255 == 5 {
		goto H8
	}
H9:
	m.StepsLeft = b - 1
	Fn16562(m, c4, yh, yd, WF)
	a = m.M
	b = m.StepsLeft
	aXP = m.ExcPending
	if aXP != 0 {
		goto a
	}
Ia:
	aXQ = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+151)))
	if aXQ == 2 {
		goto Ib
	}
Ic:
	WP = *(*int32)(unsafe.Add(a, uint32(bg)+512))
	if WP == 3082 {
		goto Id
	}
	yi = WP
Ie:
	if yi == 11 {
		goto If
	}
	if yi&255 == 5 {
		goto Ig
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(bg)+512)) = 1
Ig:
	WV = po & 255
	if WV == 0 {
		goto Ih
	}
	m.StepsLeft = b - 1
	Fn16424(m, aR, WV-1, c4)
	a = m.M
	b = m.StepsLeft
	aX2 = m.ExcPending
	if aX2 != 0 {
		goto a
	}
	yj = po
	y9 = hI
	goto bV
H1:
	WI = *(*int32)(unsafe.Add(a, uint32(bg)+512))
	if WI != 8458 {
		fA = WI
		goto H3
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = 107577
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 8557890
	WJ = 11
	m.StepsLeft = b - 1
	Fn16233(m, WJ, 8777808, bg+16)
	a = m.M
	b = m.StepsLeft
	aXG = m.ExcPending
	if aXG != 0 {
		goto a
	}
	yf = WJ
	goto H2
H5:
	kn = 8680656
	goto aE
H4:
	kn = 8680400
	goto aE
H6:
	WK = *(*int32)(unsafe.Add(a, uint32(aR)))
	WL = *(*int32)(unsafe.Add(a, uint32(WK)+68))
	if WL != 0 {
		goto Ii
	}
	WN = fB
	WO = 0
Ij:
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = WO
	yh = WN
	goto H7
Ii:
	WM = 0
	m.StepsLeft = b - 1
	aXL = m.T0[WL].(func(*base.Module, int32, int32, int32) int32)(m, WK, WM, WM)
	a = m.M
	b = m.StepsLeft
	aXM = m.ExcPending
	if aXM != 0 {
		goto a
	}
	aXN = *(*int32)(unsafe.Add(a, uint32(bg)+512))
	WN = aXN
	WO = aXL
	goto Ij
H8:
	aXO = int32(*(*uint8)(unsafe.Add(a, uint32(yd))))
	if aXO == 2 {
		goto Ia
	}
	goto H9
Ib:
	m.StepsLeft = b - 1
	aXR = Fn16352(m, c4)
	a = m.M
	b = m.StepsLeft
	aXS = m.ExcPending
	if aXS != 0 {
		goto a
	}
	goto Ic
Id:
	aXT = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+83)))
	if aXT != 0 {
		goto bJ
	}
	aXU = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+84)))
	if aXU != 0 {
		goto bK
	}
	aXV = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+83)) = uint8(aXV)
	aXW = *(*int32)(unsafe.Add(a, uint32(aR)+220))
	if 0 < aXW {
		goto Ik
	}
Il:
	WQ = 0
	*(*uint16)(unsafe.Add(a, uint32(aR)+316)) = uint16(WQ)
	aXX = *(*int32)(unsafe.Add(a, uint32(aR)+312))
	*(*int32)(unsafe.Add(a, uint32(aR)+312)) = aXX + 1
	WR = *(*int32)(unsafe.Add(a, uint32(aR)+280))
	if WR == WQ {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn16295(m, WR, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	aXY = m.ExcPending
	if aXY != 0 {
		goto a
	}
	WS = *(*int32)(unsafe.Add(a, uint32(aR)+280))
	*(*int32)(unsafe.Add(a, uint32(WS)+12)) = 7
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+164))
	if WT == 0 {
		goto bK
	}
	ko = WT
Im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ko)+12)) = 7
	aXZ = *(*int32)(unsafe.Add(a, uint32(ko)+40))
	*(*int32)(unsafe.Add(a, uint32(ko)+40)) = aXZ + 1
	WU = *(*int32)(unsafe.Add(a, uint32(ko)+164))
	if WU != 0 {
		ko = WU
		goto Im
	}
bK:
	aX0 = *(*int32)(unsafe.Add(a, uint32(bg)+512))
	yi = aX0
	goto Ie
Ik:
	*(*int32)(unsafe.Add(a, uint32(aR)+304)) = 1
	goto Il
If:
	aX1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+81)))
	if aX1 != 0 {
		goto bJ
	}
	a2B = *(*int64)(unsafe.Add(a, uint32(aR)+32))
	*(*int64)(unsafe.Add(a, uint32(aR)+32)) = a2B | 8589934592
	goto bJ
Ih:
	yj = 0
	y9 = hI
	goto bV
}
