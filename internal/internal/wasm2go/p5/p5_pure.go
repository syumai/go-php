package p5

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p4"
	"unsafe"
)

func Fn830(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ls, lt, c, lu, lv, lw, e, lx, an, ly, lz, lA, ao, lB, lC, lD int32
	var eI, lE, eJ, lF, ap, lG, lH, lI, aq, lJ, lK, lL, eK, lM, eL, lN int32
	var ar, lO, lP, lQ, as, lR, lS, lT, eM, lU, eN, lV, at, lW, lX, lY int32
	var au, lZ, l0, l1, eO, l2, eP, l3, av, l4, l5, l6, aw, l7, l8, l9 int32
	var eQ, ma, eR, mb, ax, mc, md, me, ay, mf, mg, mh, eS, mi, eT, mj int32
	var az, mk, ml, mm, aA, mn, mo, mp, eU, mq, eV, mr, aB, ms, mt, mu int32
	var aC, mv, mw, mx, eW, my, eX, mz, aj, mA, mB, mC, aD, mD, mE, mF int32
	var eY, mG, eZ, mH, aE, mI, mJ, mK, aF, mL, mM, mN, e0, mO, e1, mP int32
	var aG, mQ, mR, mS, aH, mT, mU, mV, e2, mW, e3, mX, aI, mY, mZ, m0 int32
	var aJ, m1, m2, m3, e4, m4, e5, m5, aK, m6, m7, m8, aL, m9, na, nb int32
	var e6, nc, e7, nd, aM, ne, nf, ng, aN, nh, ni, nj, e8, nk, e9, nl int32
	var fa, nm, nn, fb, no, aO, np, fc, fd, nq, fe, nr, bB, ns, cn, nt int32
	var nu, ff, co, cp, D, i, bC, fg, U, nv, nw, nx, ny, nz, nA, nB int32
	var nC, aP, nD, fh, cq, nE, fi, cr, nF, fj, cs, nG, fk, ct, nH, fl int32
	var cu, nI, fm, fn, nJ, cv, fo, nK, fp, fq, b7, nL, cw, nM, nN, fr int32
	var fs, ft, nO, nP, fu, nQ, aQ, nR, fv, fw, nS, fx, nT, bD, nU, fy int32
	var nV, nW, nX, nY, nZ, fz, bE, n0, n1, fA, cx, cy, fB, E, j, bF int32
	var fC, V, n2, n3, n4, n5, n6, n7, n8, n9, aR, oa, fD, cz, ob, fE int32
	var cA, oc, fF, cB, od, fG, cC, oe, fH, cD, of, fI, fJ, og, cE, fK int32
	var oh, fL, fM, b8, oi, cF, oj, ok, fN, fO, fP, ol, om, fQ, on, aS int32
	var oo, fR, fS, op, fT, oq, bG, or, fU, os, ot, fV, ou, ov, ow, ox int32
	var fW, bH, oy, oz, d, cG, cH, fX, F, k, bI, fY, W, oA, oB, oC int32
	var oD, oE, oF, oG, oH, aT, oI, fZ, cI, oJ, f0, cJ, oK, f1, cK, oL int32
	var f2, cL, oM, f3, cM, oN, f4, f5, oO, cN, f6, oP, f7, f8, b9, oQ int32
	var cO, oR, oS, f9, ga, gb, oT, oU, gc, oV, aU, oW, gd, ge, oX, gf int32
	var oY, bJ, oZ, o0, o1, o2, o3, aV, o4, cP, cQ, gg, G, l, bK, gh int32
	var X, o5, o6, o7, o8, o9, pa, pb, pc, aW, pd, gi, cR, pe, gj, cS int32
	var pf, gk, cT, pg, gl, cU, ph, gm, cV, pi, gn, gp, pj, cW, gq, pk int32
	var gr, gs, ca, pl, cX, pm, pn, gt, gu, po, gv, cY, pp, gw, pq, gx int32
	var pr, bL, ps, pt, pu, pv, pw, aX, px, cZ, c0, gy, H, n, bM, gz int32
	var Y, py, pz, pA, pB, pC, pD, pE, pF, aY, pG, gA, c1, pH, gB, c2 int32
	var pI, gC, c3, pJ, gD, c4, pK, gE, c5, pL, gF, gG, pM, c6, gH, pN int32
	var gI, gJ, cb, pO, c7, pP, pQ, gK, gL, pR, gM, c8, pS, gN, pT, gO int32
	var pU, aZ, pV, pW, pX, gP, pY, pZ, p0, p1, a0, p2, c9, da, gQ, I int32
	var o, bN, gR, Z, p3, p4, p5, p6, p7, p8, p9, qa, a1, qb, gS, db int32
	var qc, gT, dc, qd, gU, dd, qe, gV, de, qf, gW, df, qg, gX, gY, qh int32
	var dg, gZ, qi, g0, g1, cc, qj, dh, qk, ql, g2, g3, qm, g4, di, qn int32
	var g5, qo, g6, qp, bO, qq, qr, qs, qt, qu, a2, qv, dj, dk, g7, J int32
	var p, bP, g8, aa, qw, qx, qy, qz, qA, qB, qC, qD, a3, qE, g9, dl int32
	var qF, ha, dm, qG, hb, dn, qH, hc, do, qI, hd, dp, qJ, he, hf, qK int32
	var dq, hg, qL, hh, hi, cd, qM, dr, qN, qO, hj, hk, qP, hl, ds, qQ int32
	var hm, qR, hn, qS, bQ, qT, qU, qV, qW, qX, a4, qY, dt, du, ho, K int32
	var q, bR, hp, ab, qZ, q0, q1, q2, q3, q4, q5, q6, a5, q7, hq, dv int32
	var q8, hr, dw, q9, hs, dx, ra, ht, dy, rb, hu, dz, rc, hv, hw, rd int32
	var dA, hx, re, hy, hz, ce, rf, dB, rg, rh, hA, hB, ri, hC, dC, rj int32
	var hD, rk, hE, rl, bS, rm, rn, ro, rp, rq, a6, rr, dD, dE, hF, L int32
	var r, bT, hG, ac, rs, rt, ru, rv, rw, rx, ry, rz, a7, rA, hH, dF int32
	var rB, hI, dG, rC, hJ, dH, rD, hK, dI, rE, hL, dJ, rF, hM, hN, rG int32
	var dK, hO, rH, hP, hQ, cf, rI, dL, rJ, rK, hR, hS, rL, hT, dM, rM int32
	var hU, rN, hV, rO, bU, rP, rQ, rR, rS, rT, a8, rU, dN, dO, hW, N int32
	var s, bV, hX, ad, rV, rW, rX, rY, rZ, r0, r1, r2, a9, r3, hY, dP int32
	var r4, hZ, dQ, r5, h0, dR, r6, h1, dS, r7, h2, dT, r8, h3, h4, r9 int32
	var dU, h5, sa, h6, h7, cg, sb, dV, sc, sd, h8, h9, se, ia, dW, sf int32
	var ib, sg, ic, sh, bW, si, sj, sk, sl, sm, ba, sn, dX, dY, id, O int32
	var t, bX, ie, ae, so, sp, sq, sr, ss, st, su, sv, bb, sw, ig, dZ int32
	var sx, ih, d0, sy, ii, d1, sz, ij, d2, sA, ik, d3, sB, il, im, sC int32
	var d4, in, sD, io, ip, ch, sE, d5, sF, sG, iq, ir, sH, is, d6, sI int32
	var it, sJ, iu, sK, bY, sL, sM, sN, sO, sP, bc, sQ, d7, d8, iv, P int32
	var u, bZ, iw, af, sR, sS, sT, sU, sV, sW, sX, sY, bd, sZ, ix, d9 int32
	var s0, iy, ea, s1, iz, eb, s2, iA, ec, s3, iB, ed, s4, iC, iD, s5 int32
	var ee, iE, s6, iF, iG, ci, s7, ef, s8, s9, iH, iI, ta, iJ, eg, tb int32
	var iK, tc, iL, td, b0, te, iM, tf, tg, th, ti, tj, iN, f, tk, iO int32
	var tl, be, tm, tn, to, iP, tp, iQ, tq, tr, bf, ts, tt, tu, iR, tv int32
	var iS, tw, iT, tx, bg, ty, tz, tA, iU, tB, iV, tC, tD, bh, tE, tF int32
	var tG, iW, tH, iX, tI, iY, tJ, bi, tK, tL, tM, iZ, tN, i0, tO, tP int32
	var bj, tQ, tR, tS, i1, tT, i2, tU, tV, bk, tW, tX, tY, i3, tZ, i4 int32
	var t0, t1, bl, t2, t3, t4, i5, t5, i6, t6, t7, bm, t8, t9, ua, i7 int32
	var ub, i8, uc, ud, bn, ue, uf, ug, i9, uh, ja, ui, uj, bo, uk, ul int32
	var um, jb, un, jc, uo, up, bp, uq, ur, us, jd, ut, je, uu, uv, bq int32
	var uw, ux, uy, jf, uz, jg, uA, uB, br, uC, uD, uE, jh, uF, ji, uG int32
	var jj, eh, ei, jk, Q, v, b1, jl, ag, uH, uI, uJ, uK, uL, uM, uN int32
	var uO, bs, uP, jm, ej, uQ, jn, ek, uR, jo, el, uS, jp, em, uT, jq int32
	var en, uU, jr, js, uV, eo, jt, uW, ju, jv, cj, uX, ep, uY, uZ, jw int32
	var jx, jy, u0, u1, jz, u2, bt, u3, jA, jB, u4, jC, u5, b2, u6, jD int32
	var u7, u8, jE, u9, va, vb, jF, ck, vc, jG, eq, er, jH, R, w, b3 int32
	var jI, ah, vd, ve, vf, vg, vh, vi, vj, vk, bu, vl, jJ, es, vm, jK int32
	var et, vn, jL, eu, vo, jM, ev, vp, jN, ew, vq, jO, jP, vr, ex, jQ int32
	var vs, jR, jS, cl, vt, ey, vu, vv, jT, jU, jV, vw, vx, jW, vy, bv int32
	var vz, jX, jY, vA, jZ, vB, b4, vC, j0, j1, vD, vE, j2, vF, vG, vH int32
	var vI, j3, g, vJ, vK, j4, vL, bw, vM, vN, vO, j5, vP, j6, vQ, vR int32
	var bx, vS, vT, vU, j7, vV, j8, vW, x, vX, vY, vZ, v0, ak, v1, j9 int32
	var v2, v3, v4, ka, v5, kb, v6, y, v7, v8, v9, wa, al, wb, kc, kd int32
	var wc, wd, ke, we, kf, wf, z, wg, wh, wi, wj, am, wk, kg, wl, wm int32
	var kh, wn, ki, wo, S, wp, wq, by, wr, kj, ws, wt, wu, kk, wv, kl int32
	var ww, A, wx, km, wy, wz, wA, kn, wB, ko, wC, h, wD, kp, wE, wF int32
	var wG, kq, wH, kr, wI, B, wJ, ks, wK, wL, kt, wM, ku, wN, kv, ez int32
	var eA, kw, T, C, b5, kx, ai, wO, wP, wQ, wR, wS, wT, wU, wV, bz int32
	var wW, ky, eB, wX, kz, eC, wY, kA, eD, wZ, kB, eE, w0, kC, eF, w1 int32
	var kD, kE, w2, eG, kF, w3, kG, kH, cm, w4, eH, w5, w6, kI, kJ, kK int32
	var w7, w8, kL, w9, bA, xa, kM, kN, xb, kO, xc, b6, xd, kP, xe, xf int32
	var kQ, xg, xh, xi, xj, xk, kR, xl, xm, xn, xo, xp, xq, xr, xs, xt int32
	var xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, kS, xH, xI int32
	var xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY int32
	var xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye int32
	var yf, yg, yh, yi, yj, yk int32
	var yl, ym, kT, yn, yo, kU, yp, yq, kV, yr, ys, kW, yt, yu, kX, yv int64
	var yw, kY, yx, yy, kZ, yz, yA, k0, yB, yC, yD, k1, yE, yF, k2, yG int64
	var yH, k3, yI, yJ, k4, yK, yL, k5, yM, yN, k6, k7, k8, k9, la, lb int64
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, yO, yP, yQ, ln, lo int64
	var yR, yS, yT, yU, yV, lp, yW, yX, lq, yY, yZ, lr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lC, lK, lS, l0, l8, mg, mo, mw, mM, mU, m2, na, ni, pY, tn, tt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tz, tF, tL, tR, tX, t3, t9, uf, ul, ur, ux, uD, vN, vT, v3, wc
	_, _, _, _, _ = wl, wt, wz, wF, wK
	ls = 0
	lt = m.G0
	c = lt - 1008
	m.G0 = c
	base.MemoryFill(m, c+680, ls, int32(328))
	lu = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	lv = m.T0[lu].(func(*base.Module, int32, int32, int32) int32)(m, 8495788, 17, 1)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = 9188816
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = lv
	m.StepsLeft = b - 1
	e = Fn3530(m, c+680)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(an))) = 644245094401
	lz = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+29)) = uint8(lz)
	yl = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = yl
	ym = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(an)+21)) = ym
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = an
	lA = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ao = m.T0[lA].(func(*base.Module, int32, int32, int32) int32)(m, 8527492, 4, 1)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	kT = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = kT
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = kT
	m.StepsLeft = b - 1
	lC = Fn3553(m, e, ao, c+664, 1, 0, c+336)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if eI&64 != 0 {
		goto b
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ao)))
	eJ = lE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eJ
	if eJ != 0 {
		goto b
	}
	if eI&128 == 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn7239(m, ao)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	ap = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(ap))) = 644245094401
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+32)) = uint8(lH)
	yn = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = yn
	yo = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = yo
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = ap
	lI = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aq = m.T0[lI].(func(*base.Module, int32, int32, int32) int32)(m, 8532217, 6, 1)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	kU = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = kU
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = kU
	m.StepsLeft = b - 1
	lK = Fn3553(m, e, aq, c+648, 1, 0, c+328)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if eK&64 != 0 {
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aq)))
	eL = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eL
	if eL != 0 {
		goto c
	}
	if eK&128 == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn7239(m, aq)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	ar = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(ar))) = 644245094401
	lP = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+29)) = uint8(lP)
	yp = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = yp
	yq = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(ar)+21)) = yq
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = ar
	lQ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	as = m.T0[lQ].(func(*base.Module, int32, int32, int32) int32)(m, 8554345, 7, 1)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	kV = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = kV
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = kV
	m.StepsLeft = b - 1
	lS = Fn3553(m, e, as, c+632, 1, 0, c+320)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if eM&64 != 0 {
		goto d
	}
	lU = *(*int32)(unsafe.Add(a, uint32(as)))
	eN = lU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eN
	if eN != 0 {
		goto d
	}
	if eM&128 == 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn7239(m, as)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	at = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(at))) = 644245094401
	lX = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+29)) = uint8(lX)
	yr = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = yr
	ys = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(at)+21)) = ys
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = at
	lY = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	au = m.T0[lY].(func(*base.Module, int32, int32, int32) int32)(m, 8533388, 16, 1)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	kW = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = kW
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = kW
	m.StepsLeft = b - 1
	l0 = Fn3553(m, e, au, c+616, 1, 0, c+312)
	a = m.M
	b = m.StepsLeft
	l1 = m.ExcPending
	if l1 != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if eO&64 != 0 {
		goto e
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(au)))
	eP = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eP
	if eP != 0 {
		goto e
	}
	if eO&128 == 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn7239(m, au)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	av = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(av))) = 644245094401
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+32)) = uint8(l5)
	yt = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = yt
	yu = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = yu
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = av
	l6 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aw = m.T0[l6].(func(*base.Module, int32, int32, int32) int32)(m, 8553902, 6, 1)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	kX = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = kX
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = kX
	m.StepsLeft = b - 1
	l8 = Fn3553(m, e, aw, c+600, 1, 0, c+304)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if eQ&64 != 0 {
		goto f
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aw)))
	eR = ma + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eR
	if eR != 0 {
		goto f
	}
	if eQ&128 == 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn7239(m, aw)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	ax = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(ax))) = 644245094401
	md = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+32)) = uint8(md)
	yv = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = yv
	yw = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = yw
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = ax
	me = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ay = m.T0[me].(func(*base.Module, int32, int32, int32) int32)(m, 8554984, 6, 1)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	kY = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = kY
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = kY
	m.StepsLeft = b - 1
	mg = Fn3553(m, e, ay, c+584, 1, 0, c+296)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if eS&64 != 0 {
		goto g
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ay)))
	eT = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eT
	if eT != 0 {
		goto g
	}
	if eS&128 == 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn7239(m, ay)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	az = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(az))) = 644245094401
	ml = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+32)) = uint8(ml)
	yx = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = yx
	yy = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = yy
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = az
	mm = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aA = m.T0[mm].(func(*base.Module, int32, int32, int32) int32)(m, 8552205, 7, 1)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	kZ = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = kZ
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = kZ
	m.StepsLeft = b - 1
	mo = Fn3553(m, e, aA, c+560, 1, 0, c+288)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if eU&64 != 0 {
		goto h
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aA)))
	eV = mq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eV
	if eV != 0 {
		goto h
	}
	if eU&128 == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn7239(m, aA)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	aB = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(aB))) = 644245094401
	mt = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+32)) = uint8(mt)
	yz = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = yz
	yA = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = yA
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = aB
	mu = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aC = m.T0[mu].(func(*base.Module, int32, int32, int32) int32)(m, 8553328, 7, 1)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	k0 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = k0
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = k0
	m.StepsLeft = b - 1
	mw = Fn3553(m, e, aC, c+536, 1, 0, c+280)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if eW&64 != 0 {
		goto i
	}
	my = *(*int32)(unsafe.Add(a, uint32(aC)))
	eX = my + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eX
	if eX != 0 {
		goto i
	}
	if eW&128 == 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn7239(m, aC)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	aj = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(aj))) = 644245094401
	mB = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+37)) = uint8(mB)
	yB = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = yB
	yC = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = yC
	yD = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(aj)+29)) = yD
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aj
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aD = m.T0[mC].(func(*base.Module, int32, int32, int32) int32)(m, 8554294, 7, 1)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	k1 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = k1
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = k1
	m.StepsLeft = b - 1
	mE = Fn3553(m, e, aD, c+512, 2049, 0, c+272)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if eY&64 != 0 {
		goto j
	}
	mG = *(*int32)(unsafe.Add(a, uint32(aD)))
	eZ = mG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eZ
	if eZ != 0 {
		goto j
	}
	if eY&128 == 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn7239(m, aD)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b - 1
	aE = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(aE))) = 644245094401
	mJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+32)) = uint8(mJ)
	yE = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = yE
	yF = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = yF
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = aE
	mK = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aF = m.T0[mK].(func(*base.Module, int32, int32, int32) int32)(m, 8553914, 7, 1)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	k2 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = k2
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = k2
	m.StepsLeft = b - 1
	mM = Fn3553(m, e, aF, c+448, 1, 0, c+264)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if e0&64 != 0 {
		goto k
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aF)))
	e1 = mO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e1
	if e1 != 0 {
		goto k
	}
	if e0&128 == 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn7239(m, aF)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	aG = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(aG))) = 644245094401
	mR = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+29)) = uint8(mR)
	yG = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = yG
	yH = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(aG)+21)) = yH
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = aG
	mS = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aH = m.T0[mS].(func(*base.Module, int32, int32, int32) int32)(m, 8550567, 7, 1)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	k3 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = k3
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = k3
	m.StepsLeft = b - 1
	mU = Fn3553(m, e, aH, c+424, 1, 0, c+256)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if e2&64 != 0 {
		goto l
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aH)))
	e3 = mW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e3
	if e3 != 0 {
		goto l
	}
	if e2&128 == 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	Fn7239(m, aH)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	aI = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(aI))) = 644245094401
	mZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+31)) = uint8(mZ)
	yI = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = yI
	yJ = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(aI)+23)) = yJ
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = aI
	m0 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aJ = m.T0[m0].(func(*base.Module, int32, int32, int32) int32)(m, 8533366, 16, 1)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	k4 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = k4
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = k4
	m.StepsLeft = b - 1
	m2 = Fn3553(m, e, aJ, c+400, 1, 0, c+248)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if e4&64 != 0 {
		goto m
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	e5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto m
	}
	if e4&128 == 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn7239(m, aJ)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	aK = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(aK))) = 644245094401
	m7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aK)+32)) = uint8(m7)
	yK = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = yK
	yL = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = yL
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = aK
	m8 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aL = m.T0[m8].(func(*base.Module, int32, int32, int32) int32)(m, 8522368, 3, 1)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	k5 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = k5
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = k5
	m.StepsLeft = b - 1
	na = Fn3553(m, e, aL, c+376, 1, 0, c+240)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if e6&64 != 0 {
		goto n
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aL)))
	e7 = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e7
	if e7 != 0 {
		goto n
	}
	if e6&128 == 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn7239(m, aL)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	aM = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(aM))) = 644245094401
	nf = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+29)) = uint8(nf)
	yM = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = yM
	yN = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(aM)+21)) = yN
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = aM
	ng = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aN = m.T0[ng].(func(*base.Module, int32, int32, int32) int32)(m, 8533973, 3, 1)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	k6 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = k6
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = k6
	m.StepsLeft = b - 1
	ni = Fn3553(m, e, aN, c+352, 1, 0, c+232)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if e8&64 != 0 {
		goto o
	}
	nk = *(*int32)(unsafe.Add(a, uint32(aN)))
	e9 = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e9
	if e9 != 0 {
		goto o
	}
	if e8&128 == 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn7239(m, aN)
	a = m.M
	b = m.StepsLeft
o:
	fa = 0
	nm = *(*int32)(unsafe.Add(a, _consts[20]))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+312))
	fb = 2
	no = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	aO = Fn222(m, mE+20, nn, fb, base.B2i32(no != fb), fa, fa)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, _consts[20]))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+348))
	*(*int32)(unsafe.Add(a, uint32(aO)+40)) = fd
	nq = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	if nq&64 != 0 {
		goto b0
	}
	fe = 262
b1:
	*(*int32)(unsafe.Add(a, uint32(aO)+48)) = fe
	nr = *(*int32)(unsafe.Add(a, uint32(fc)+316))
	*(*int32)(unsafe.Add(a, uint32(aO)+32)) = nr
	m.StepsLeft = b - 1
	bB = Fn5420(m, 88)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 283467841536
	*(*int64)(unsafe.Add(a, uint32(bB))) = 644245094401
	base.MemoryCopy(m, bB+16, int32(8521273), int32(66))
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(bB)+82)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(aO)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(aO)+64)) = bB
	nt = *(*int32)(unsafe.Add(a, _consts[20]))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+108))
	*(*int32)(unsafe.Add(a, uint32(aO)+56)) = nu
	ff = e + 40
	co = 8446894
	cp = 8
	D = 5381
	i = cn
	bC = cn
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = cp + bC
	if uint32(fg) < 8 {
		goto b3
	}
	U = 33
	nv = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))))
	nw = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))))
	nx = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[23]))))
	ny = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[24]))))
	nz = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
	nA = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))))
	nB = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))))
	nC = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))))
	D = (((((((D*U+nv)*U+nw)*U+nx)*U+ny)*U+nz)*U+nA)*U+nB)*U + nC
	i = i + 8
	bC = bC + -8
	goto b2
a:
	m.StepsLeft = b
	return
bM:
	m.StepsLeft = b - 1
	Fn5416(m, ao)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto b
bN:
	m.StepsLeft = b - 1
	Fn5416(m, aq)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto c
bO:
	m.StepsLeft = b - 1
	Fn5416(m, as)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto d
bP:
	m.StepsLeft = b - 1
	Fn5416(m, au)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	goto e
bQ:
	m.StepsLeft = b - 1
	Fn5416(m, aw)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	goto f
bR:
	m.StepsLeft = b - 1
	Fn5416(m, ay)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto g
bS:
	m.StepsLeft = b - 1
	Fn5416(m, aA)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto h
bT:
	m.StepsLeft = b - 1
	Fn5416(m, aC)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto i
bU:
	m.StepsLeft = b - 1
	Fn5416(m, aD)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	goto j
bV:
	m.StepsLeft = b - 1
	Fn5416(m, aF)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto k
bW:
	m.StepsLeft = b - 1
	Fn5416(m, aH)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	goto l
bX:
	m.StepsLeft = b - 1
	Fn5416(m, aJ)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto m
bY:
	m.StepsLeft = b - 1
	Fn5416(m, aL)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	goto n
bZ:
	m.StepsLeft = b - 1
	Fn5416(m, aN)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto o
b0:
	fe = 6
	goto b1
b4:
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = 0
	nO = *(*int32)(unsafe.Add(a, _consts[20]))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+312))
	fu = 2
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	m.StepsLeft = b - 1
	aQ = Fn222(m, fs+32, nP, fu, base.B2i32(nQ != fu), ft, ft)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, _consts[20]))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+348))
	*(*int32)(unsafe.Add(a, uint32(aQ)+40)) = fw
	nS = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	if nS&64 != 0 {
		goto b5
	}
	fx = 262
b6:
	*(*int32)(unsafe.Add(a, uint32(aQ)+48)) = fx
	nT = *(*int32)(unsafe.Add(a, uint32(fv)+316))
	*(*int32)(unsafe.Add(a, uint32(aQ)+32)) = nT
	m.StepsLeft = b - 1
	bD = Fn5420(m, 120)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(bD))) = 644245094401
	base.MemoryCopy(m, bD+16, int32(8563572), int32(97))
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(bD)+113)) = uint8(fy)
	*(*int32)(unsafe.Add(a, uint32(aQ)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(aQ)+64)) = bD
	nV = *(*int32)(unsafe.Add(a, _consts[20]))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+108))
	*(*int32)(unsafe.Add(a, uint32(aQ)+56)) = nW
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 142
	*(*int32)(unsafe.Add(a, _consts[29])) = e
	base.MemoryFill(m, c+680, fy, int32(328))
	nX = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	nY = m.T0[nX].(func(*base.Module, int32, int32, int32) int32)(m, 8486237, 8, 1)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = 9189264
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = nY
	fz = 0
	m.StepsLeft = b - 1
	bE = Fn3526(m, c+680, fz, fz)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = e
	m.StepsLeft = b - 1
	Fn3528(m, bE, 1, c+224)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	fA = bE + 40
	cx = 8446894
	cy = 8
	fB = 0
	E = 5381
	j = fB
	bF = fB
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = cy + bF
	if uint32(fC) < 8 {
		goto b8
	}
	V = 33
	n2 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))))
	n3 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))))
	n4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))))
	n5 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))))
	n6 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))))
	n7 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))))
	n8 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))))
	n9 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))))
	E = (((((((E*V+n2)*V+n3)*V+n4)*V+n5)*V+n6)*V+n7)*V+n8)*V + n9
	j = j + 8
	bF = bF + -8
	goto b7
b3:
	aP = co - bC
	switch fg {
	default:
		cv = D
	case 1:
		goto b9
	case 2:
		fl = D
		cu = aP
		goto ak
	case 3:
		goto ca
	case 4:
		fj = D
		cs = aP
		goto al
	case 5:
		goto cb
	case 6:
		fh = D
		cq = aP
		goto am
	case 7:
		goto cc
	}
cd:
	fo = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	nK = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	fp = fo + (nK|cv)<<2
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if fq != -1 {
		goto cf
	}
	fr = 0
cg:
	goto b4
an:
	nJ = int32(*(*int8)(unsafe.Add(a, uint32(fn))))
	cv = fm*33 + nJ
	goto cd
ak:
	nI = int32(*(*int8)(unsafe.Add(a, uint32(cu))))
	fm = fl*33 + nI
	fn = cu + 1
	goto an
ao:
	nH = int32(*(*int8)(unsafe.Add(a, uint32(ct))))
	fl = fk*33 + nH
	cu = ct + 1
	goto ak
al:
	nG = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	fk = fj*33 + nG
	ct = cs + 1
	goto ao
ap:
	nF = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	fj = fi*33 + nF
	cs = cr + 1
	goto al
am:
	nE = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	fi = fh*33 + nE
	cr = cq + 1
	goto ap
cc:
	nD = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))))
	fh = D*33 + nD
	cq = co - bC + 1
	goto am
b9:
	fm = D
	fn = aP
	goto an
ca:
	fk = D
	ct = aP
	goto ao
cb:
	fi = D
	cr = aP
	goto ap
cf:
	b7 = fo + fq
	nL = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if nL != cv|-2147483648 {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if cw == 0 {
		goto p
	}
	nM = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	if nM != cp {
		goto p
	}
	m.StepsLeft = b - 1
	nN = Fn7207(m, cw+16, co, cp)
	a = m.M
	b = m.StepsLeft
	if nN == 0 {
		fr = b7
		goto cg
	}
p:
	fp = b7 + 12
	goto ce
b5:
	fx = 6
	goto b6
ch:
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = 0
	ol = *(*int32)(unsafe.Add(a, _consts[20]))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+312))
	fQ = 2
	on = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	m.StepsLeft = b - 1
	aS = Fn222(m, fO+32, om, fQ, base.B2i32(on != fQ), fP, fP)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, _consts[20]))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+348))
	*(*int32)(unsafe.Add(a, uint32(aS)+40)) = fS
	op = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if op&64 != 0 {
		goto ci
	}
	fT = 262
cj:
	*(*int32)(unsafe.Add(a, uint32(aS)+48)) = fT
	oq = *(*int32)(unsafe.Add(a, uint32(fR)+316))
	*(*int32)(unsafe.Add(a, uint32(aS)+32)) = oq
	m.StepsLeft = b - 1
	bG = Fn5420(m, 120)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(bG))) = 644245094401
	base.MemoryCopy(m, bG+16, int32(8563572), int32(97))
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(bG)+113)) = uint8(fU)
	*(*int32)(unsafe.Add(a, uint32(aS)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(aS)+64)) = bG
	os = *(*int32)(unsafe.Add(a, _consts[20]))
	ot = *(*int32)(unsafe.Add(a, uint32(os)+108))
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = ot
	*(*int32)(unsafe.Add(a, _consts[30])) = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+248)) = 143
	fV = 11165040
	*(*int32)(unsafe.Add(a, uint32(bE)+236)) = fV
	base.MemoryCopy(m, fV, int32(10147600), int32(96))
	*(*int32)(unsafe.Add(a, _consts[31])) = 144
	*(*int32)(unsafe.Add(a, _consts[32])) = 145
	*(*int32)(unsafe.Add(a, _consts[33])) = 146
	*(*int32)(unsafe.Add(a, _consts[34])) = 147
	*(*int32)(unsafe.Add(a, _consts[35])) = 8
	*(*int32)(unsafe.Add(a, _consts[36])) = 148
	ou = *(*int32)(unsafe.Add(a, _consts[29]))
	base.MemoryFill(m, c+680, fU, int32(328))
	ov = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ow = m.T0[ov].(func(*base.Module, int32, int32, int32) int32)(m, 8488997, 17, 1)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = 9190624
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = ow
	fW = 0
	m.StepsLeft = b - 1
	bH = Fn3526(m, c+680, fW, fW)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ou
	m.StepsLeft = b - 1
	Fn3528(m, bH, 1, c+208)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	d = bH + 40
	cG = 8446894
	cH = 8
	fX = 0
	F = 5381
	k = fX
	bI = fX
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = cH + bI
	if uint32(fY) < 8 {
		goto cl
	}
	W = 33
	oA = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))))
	oB = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))))
	oC = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))))
	oD = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))))
	oE = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[25]))))
	oF = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))))
	oG = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))))
	oH = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))))
	F = (((((((F*W+oA)*W+oB)*W+oC)*W+oD)*W+oE)*W+oF)*W+oG)*W + oH
	k = k + 8
	bI = bI + -8
	goto ck
b8:
	aR = cx - bF
	switch fC {
	default:
		cE = E
	case 1:
		goto cm
	case 2:
		fH = E
		cD = aR
		goto aq
	case 3:
		goto cn
	case 4:
		fF = E
		cB = aR
		goto ar
	case 5:
		goto co
	case 6:
		fD = E
		cz = aR
		goto as
	case 7:
		goto cp
	}
cq:
	fK = *(*int32)(unsafe.Add(a, uint32(fA)+16))
	oh = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	fL = fK + (oh|cE)<<2
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM != -1 {
		goto cs
	}
	fN = 0
ct:
	goto ch
at:
	og = int32(*(*int8)(unsafe.Add(a, uint32(fJ))))
	cE = fI*33 + og
	goto cq
aq:
	of = int32(*(*int8)(unsafe.Add(a, uint32(cD))))
	fI = fH*33 + of
	fJ = cD + 1
	goto at
au:
	oe = int32(*(*int8)(unsafe.Add(a, uint32(cC))))
	fH = fG*33 + oe
	cD = cC + 1
	goto aq
ar:
	od = int32(*(*int8)(unsafe.Add(a, uint32(cB))))
	fG = fF*33 + od
	cC = cB + 1
	goto au
av:
	oc = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	fF = fE*33 + oc
	cB = cA + 1
	goto ar
as:
	ob = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	fE = fD*33 + ob
	cA = cz + 1
	goto av
cp:
	oa = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))))
	fD = E*33 + oa
	cz = cx - bF + 1
	goto as
cm:
	fI = E
	fJ = aR
	goto at
cn:
	fG = E
	cC = aR
	goto au
co:
	fE = E
	cA = aR
	goto av
cs:
	b8 = fK + fM
	oi = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if oi != cE|-2147483648 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if cF == 0 {
		goto q
	}
	oj = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if oj != cy {
		goto q
	}
	m.StepsLeft = b - 1
	ok = Fn7207(m, cF+16, cx, cy)
	a = m.M
	b = m.StepsLeft
	if ok == 0 {
		fN = b8
		goto ct
	}
q:
	fL = b8 + 12
	goto cr
ci:
	fT = 6
	goto cj
cu:
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = 0
	oT = *(*int32)(unsafe.Add(a, _consts[20]))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+312))
	gc = 2
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	m.StepsLeft = b - 1
	aU = Fn222(m, ga+32, oU, gc, base.B2i32(oV != gc), gb, gb)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, _consts[20]))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+348))
	*(*int32)(unsafe.Add(a, uint32(aU)+40)) = ge
	oX = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	if oX&64 != 0 {
		goto cv
	}
	gf = 262
cw:
	*(*int32)(unsafe.Add(a, uint32(aU)+48)) = gf
	oY = *(*int32)(unsafe.Add(a, uint32(gd)+316))
	*(*int32)(unsafe.Add(a, uint32(aU)+32)) = oY
	m.StepsLeft = b - 1
	bJ = Fn5420(m, 120)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(bJ))) = 644245094401
	base.MemoryCopy(m, bJ+16, int32(8563572), int32(97))
	o0 = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ)+113)) = uint8(o0)
	*(*int32)(unsafe.Add(a, uint32(aU)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(aU)+64)) = bJ
	o1 = *(*int32)(unsafe.Add(a, _consts[20]))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+108))
	*(*int32)(unsafe.Add(a, uint32(aU)+56)) = o2
	o3 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aV = m.T0[o3].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	cP = 8392373
	cQ = 6
	gg = 0
	G = 5381
	l = gg
	bK = gg
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = cQ + bK
	if uint32(gh) < 8 {
		goto cy
	}
	X = 33
	o5 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))))
	o6 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[38]))))
	o7 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[39]))))
	o8 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[40]))))
	o9 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[41]))))
	pa = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[42]))))
	pb = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[43]))))
	pc = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[44]))))
	G = (((((((G*X+o5)*X+o6)*X+o7)*X+o8)*X+o9)*X+pa)*X+pb)*X + pc
	l = l + 8
	bK = bK + -8
	goto cx
cl:
	aT = cG - bI
	switch fY {
	default:
		cN = F
	case 1:
		goto cz
	case 2:
		f3 = F
		cM = aT
		goto aw
	case 3:
		goto cA
	case 4:
		f1 = F
		cK = aT
		goto ax
	case 5:
		goto cB
	case 6:
		fZ = F
		cI = aT
		goto ay
	case 7:
		goto cC
	}
cD:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f7 = f6 + (oP|cN)<<2
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if f8 != -1 {
		goto cF
	}
	f9 = 0
cG:
	goto cu
az:
	oO = int32(*(*int8)(unsafe.Add(a, uint32(f5))))
	cN = f4*33 + oO
	goto cD
aw:
	oN = int32(*(*int8)(unsafe.Add(a, uint32(cM))))
	f4 = f3*33 + oN
	f5 = cM + 1
	goto az
aA:
	oM = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	f3 = f2*33 + oM
	cM = cL + 1
	goto aw
ax:
	oL = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	f2 = f1*33 + oL
	cL = cK + 1
	goto aA
aB:
	oK = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	f1 = f0*33 + oK
	cK = cJ + 1
	goto ax
ay:
	oJ = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	f0 = fZ*33 + oJ
	cJ = cI + 1
	goto aB
cC:
	oI = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))))
	fZ = F*33 + oI
	cI = cG - bI + 1
	goto ay
cz:
	f4 = F
	f5 = aT
	goto az
cA:
	f2 = F
	cL = aT
	goto aA
cB:
	f0 = F
	cJ = aT
	goto aB
cF:
	b9 = f6 + f8
	oQ = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	if oQ != cN|-2147483648 {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if cO == 0 {
		goto r
	}
	oR = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if oR != cH {
		goto r
	}
	m.StepsLeft = b - 1
	oS = Fn7207(m, cO+16, cG, cH)
	a = m.M
	b = m.StepsLeft
	if oS == 0 {
		f9 = b9
		goto cG
	}
r:
	f7 = b9 + 12
	goto cE
cv:
	gf = 6
	goto cw
cH:
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	gv = 0
	m.StepsLeft = b - 1
	cY = Fn222(m, gu+32, aV, 1, base.B2i32(po != 2), gv, gv)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if gw&64 != 0 {
		goto s
	}
	pq = *(*int32)(unsafe.Add(a, uint32(aV)))
	gx = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gx
	if gx != 0 {
		goto s
	}
	if gw&128 == 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	Fn7239(m, aV)
	a = m.M
	b = m.StepsLeft
s:
	m.StepsLeft = b - 1
	bL = Fn5420(m, 88)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(bL))) = 644245094401
	base.MemoryCopy(m, bL+16, int32(8475230), int32(64))
	pt = 0
	*(*uint8)(unsafe.Add(a, uint32(bL)+80)) = uint8(pt)
	*(*int32)(unsafe.Add(a, uint32(cY)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(cY)+40)) = bL
	pu = *(*int32)(unsafe.Add(a, _consts[20]))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+108))
	*(*int32)(unsafe.Add(a, uint32(cY)+32)) = pv
	pw = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aX = m.T0[pw].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	cZ = 8509180
	c0 = 3
	gy = 0
	H = 5381
	n = gy
	bM = gy
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = c0 + bM
	if uint32(gz) < 8 {
		goto cK
	}
	Y = 33
	py = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))))
	pz = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))))
	pA = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[47]))))
	pB = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[48]))))
	pC = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[49]))))
	pD = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[50]))))
	pE = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[51]))))
	pF = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[52]))))
	H = (((((((H*Y+py)*Y+pz)*Y+pA)*Y+pB)*Y+pC)*Y+pD)*Y+pE)*Y + pF
	n = n + 8
	bM = bM + -8
	goto cJ
cy:
	aW = cP - bK
	switch gh {
	default:
		cW = G
	case 1:
		goto cL
	case 2:
		gm = G
		cV = aW
		goto aC
	case 3:
		goto cM
	case 4:
		gk = G
		cT = aW
		goto aD
	case 5:
		goto cN
	case 6:
		gi = G
		cR = aW
		goto aE
	case 7:
		goto cO
	}
cP:
	gq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	pk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gr = gq + (pk|cW)<<2
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	if gs != -1 {
		goto cR
	}
	gt = 0
cS:
	goto cH
aF:
	pj = int32(*(*int8)(unsafe.Add(a, uint32(gp))))
	cW = gn*33 + pj
	goto cP
aC:
	pi = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	gn = gm*33 + pi
	gp = cV + 1
	goto aF
aG:
	ph = int32(*(*int8)(unsafe.Add(a, uint32(cU))))
	gm = gl*33 + ph
	cV = cU + 1
	goto aC
aD:
	pg = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	gl = gk*33 + pg
	cU = cT + 1
	goto aG
aH:
	pf = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	gk = gj*33 + pf
	cT = cS + 1
	goto aD
aE:
	pe = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	gj = gi*33 + pe
	cS = cR + 1
	goto aH
cO:
	pd = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))))
	gi = G*33 + pd
	cR = cP - bK + 1
	goto aE
cL:
	gn = G
	gp = aW
	goto aF
cM:
	gl = G
	cU = aW
	goto aG
cN:
	gj = G
	cS = aW
	goto aH
cR:
	ca = gq + gs
	pl = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if pl != cW|-2147483648 {
		goto t
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if cX == 0 {
		goto t
	}
	pm = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if pm != cQ {
		goto t
	}
	m.StepsLeft = b - 1
	pn = Fn7207(m, cX+16, cP, cQ)
	a = m.M
	b = m.StepsLeft
	if pn == 0 {
		gt = ca
		goto cS
	}
t:
	gr = ca + 12
	goto cQ
cI:
	m.StepsLeft = b - 1
	Fn5416(m, aV)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	goto s
cT:
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	gM = 0
	m.StepsLeft = b - 1
	c8 = Fn222(m, gL+32, aX, 1, base.B2i32(pR != 2), gM, gM)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if gN&64 != 0 {
		goto u
	}
	pT = *(*int32)(unsafe.Add(a, uint32(aX)))
	gO = pT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gO
	if gO != 0 {
		goto u
	}
	if gN&128 == 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn7239(m, aX)
	a = m.M
	b = m.StepsLeft
u:
	m.StepsLeft = b - 1
	aZ = Fn5420(m, 80)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 261993005056
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 644245094401
	base.MemoryCopy(m, aZ+16, int32(8475710), int32(61))
	pW = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ)+77)) = uint8(pW)
	*(*int32)(unsafe.Add(a, uint32(c8)+40)) = aZ
	pX = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if pX&64 != 0 {
		goto cV
	}
	gP = 262
cW:
	*(*int32)(unsafe.Add(a, uint32(c8)+48)) = gP
	pY = 0
	pZ = *(*int32)(unsafe.Add(a, _consts[20]))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+108))
	*(*int32)(unsafe.Add(a, uint32(c8)+32)) = p0
	p1 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	a0 = m.T0[p1].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	c9 = 8515635
	da = 3
	gQ = 0
	I = 5381
	o = gQ
	bN = gQ
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = da + bN
	if uint32(gR) < 8 {
		goto cY
	}
	Z = 33
	p3 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[53]))))
	p4 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[54]))))
	p5 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[55]))))
	p6 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[56]))))
	p7 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[57]))))
	p8 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))))
	p9 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))))
	qa = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[60]))))
	I = (((((((I*Z+p3)*Z+p4)*Z+p5)*Z+p6)*Z+p7)*Z+p8)*Z+p9)*Z + qa
	o = o + 8
	bN = bN + -8
	goto cX
cK:
	aY = cZ - bM
	switch gz {
	default:
		c6 = H
	case 1:
		goto cZ
	case 2:
		gE = H
		c5 = aY
		goto aI
	case 3:
		goto c0
	case 4:
		gC = H
		c3 = aY
		goto aJ
	case 5:
		goto c1
	case 6:
		gA = H
		c1 = aY
		goto aK
	case 7:
		goto c2
	}
c3:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	pN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gI = gH + (pN|c6)<<2
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if gJ != -1 {
		goto c5
	}
	gK = 0
c6:
	goto cT
aL:
	pM = int32(*(*int8)(unsafe.Add(a, uint32(gG))))
	c6 = gF*33 + pM
	goto c3
aI:
	pL = int32(*(*int8)(unsafe.Add(a, uint32(c5))))
	gF = gE*33 + pL
	gG = c5 + 1
	goto aL
aM:
	pK = int32(*(*int8)(unsafe.Add(a, uint32(c4))))
	gE = gD*33 + pK
	c5 = c4 + 1
	goto aI
aJ:
	pJ = int32(*(*int8)(unsafe.Add(a, uint32(c3))))
	gD = gC*33 + pJ
	c4 = c3 + 1
	goto aM
aN:
	pI = int32(*(*int8)(unsafe.Add(a, uint32(c2))))
	gC = gB*33 + pI
	c3 = c2 + 1
	goto aJ
aK:
	pH = int32(*(*int8)(unsafe.Add(a, uint32(c1))))
	gB = gA*33 + pH
	c2 = c1 + 1
	goto aN
c2:
	pG = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))))
	gA = H*33 + pG
	c1 = cZ - bM + 1
	goto aK
cZ:
	gF = H
	gG = aY
	goto aL
c0:
	gD = H
	c4 = aY
	goto aM
c1:
	gB = H
	c2 = aY
	goto aN
c5:
	cb = gH + gJ
	pO = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if pO != c6|-2147483648 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	if c7 == 0 {
		goto v
	}
	pP = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if pP != c0 {
		goto v
	}
	m.StepsLeft = b - 1
	pQ = Fn7207(m, c7+16, cZ, c0)
	a = m.M
	b = m.StepsLeft
	if pQ == 0 {
		gK = cb
		goto c6
	}
v:
	gI = cb + 12
	goto c4
cU:
	m.StepsLeft = b - 1
	Fn5416(m, aX)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	goto u
cV:
	gP = 6
	goto cW
c7:
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	g4 = 0
	m.StepsLeft = b - 1
	di = Fn222(m, g3+32, a0, 1, base.B2i32(qm != 2), g4, g4)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if g5&64 != 0 {
		goto w
	}
	qo = *(*int32)(unsafe.Add(a, uint32(a0)))
	g6 = qo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g6
	if g6 != 0 {
		goto w
	}
	if g5&128 == 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	Fn7239(m, a0)
	a = m.M
	b = m.StepsLeft
w:
	m.StepsLeft = b - 1
	bO = Fn5420(m, 80)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 261993005056
	*(*int64)(unsafe.Add(a, uint32(bO))) = 644245094401
	base.MemoryCopy(m, bO+16, int32(8475772), int32(61))
	qr = 0
	*(*uint8)(unsafe.Add(a, uint32(bO)+77)) = uint8(qr)
	*(*int32)(unsafe.Add(a, uint32(di)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(di)+40)) = bO
	qs = *(*int32)(unsafe.Add(a, _consts[20]))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+108))
	*(*int32)(unsafe.Add(a, uint32(di)+32)) = qt
	qu = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	a2 = m.T0[qu].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	dj = 8484996
	dk = 11
	g7 = 0
	J = 5381
	p = g7
	bP = g7
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = dk + bP
	if uint32(g8) < 8 {
		goto da
	}
	aa = 33
	qw = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[61]))))
	qx = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[62]))))
	qy = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[63]))))
	qz = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[64]))))
	qA = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[65]))))
	qB = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[66]))))
	qC = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[67]))))
	qD = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[68]))))
	J = (((((((J*aa+qw)*aa+qx)*aa+qy)*aa+qz)*aa+qA)*aa+qB)*aa+qC)*aa + qD
	p = p + 8
	bP = bP + -8
	goto c9
cY:
	a1 = c9 - bN
	switch gR {
	default:
		dg = I
	case 1:
		goto db
	case 2:
		gW = I
		df = a1
		goto aO
	case 3:
		goto dc
	case 4:
		gU = I
		dd = a1
		goto aP
	case 5:
		goto dd
	case 6:
		gS = I
		db = a1
		goto aQ
	case 7:
		goto de
	}
df:
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g0 = gZ + (qi|dg)<<2
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if g1 != -1 {
		goto dh
	}
	g2 = 0
di:
	goto c7
aR:
	qh = int32(*(*int8)(unsafe.Add(a, uint32(gY))))
	dg = gX*33 + qh
	goto df
aO:
	qg = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	gX = gW*33 + qg
	gY = df + 1
	goto aR
aS:
	qf = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	gW = gV*33 + qf
	df = de + 1
	goto aO
aP:
	qe = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	gV = gU*33 + qe
	de = dd + 1
	goto aS
aT:
	qd = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	gU = gT*33 + qd
	dd = dc + 1
	goto aP
aQ:
	qc = int32(*(*int8)(unsafe.Add(a, uint32(db))))
	gT = gS*33 + qc
	dc = db + 1
	goto aT
de:
	qb = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[53]))))
	gS = I*33 + qb
	db = c9 - bN + 1
	goto aQ
db:
	gX = I
	gY = a1
	goto aR
dc:
	gV = I
	de = a1
	goto aS
dd:
	gT = I
	dc = a1
	goto aT
dh:
	cc = gZ + g1
	qj = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	if qj != dg|-2147483648 {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if dh == 0 {
		goto x
	}
	qk = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	if qk != da {
		goto x
	}
	m.StepsLeft = b - 1
	ql = Fn7207(m, dh+16, c9, da)
	a = m.M
	b = m.StepsLeft
	if ql == 0 {
		g2 = cc
		goto di
	}
x:
	g0 = cc + 12
	goto dg
c8:
	m.StepsLeft = b - 1
	Fn5416(m, a0)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	goto w
dj:
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(hk))))
	hl = 0
	m.StepsLeft = b - 1
	ds = Fn222(m, hk+32, a2, 1, base.B2i32(qP != 2), hl, hl)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if hm&64 != 0 {
		goto y
	}
	qR = *(*int32)(unsafe.Add(a, uint32(a2)))
	hn = qR + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hn
	if hn != 0 {
		goto y
	}
	if hm&128 == 0 {
		goto dk
	}
	m.StepsLeft = b - 1
	Fn7239(m, a2)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	bQ = Fn5420(m, 88)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 296352743424
	*(*int64)(unsafe.Add(a, uint32(bQ))) = 644245094401
	base.MemoryCopy(m, bQ+16, int32(8475501), int32(69))
	qU = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ)+85)) = uint8(qU)
	*(*int32)(unsafe.Add(a, uint32(ds)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(ds)+40)) = bQ
	qV = *(*int32)(unsafe.Add(a, _consts[20]))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+108))
	*(*int32)(unsafe.Add(a, uint32(ds)+32)) = qW
	qX = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	a4 = m.T0[qX].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	dt = 8485747
	du = 7
	ho = 0
	K = 5381
	q = ho
	bR = ho
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = du + bR
	if uint32(hp) < 8 {
		goto dm
	}
	ab = 33
	qZ = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[69]))))
	q0 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[70]))))
	q1 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[71]))))
	q2 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))))
	q3 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[73]))))
	q4 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[74]))))
	q5 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[75]))))
	q6 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[76]))))
	K = (((((((K*ab+qZ)*ab+q0)*ab+q1)*ab+q2)*ab+q3)*ab+q4)*ab+q5)*ab + q6
	q = q + 8
	bR = bR + -8
	goto dl
da:
	a3 = dj - bP
	switch g8 {
	default:
		dq = J
	case 1:
		goto dn
	case 2:
		hd = J
		dp = a3
		goto aU
	case 3:
		goto do
	case 4:
		hb = J
		dn = a3
		goto aV
	case 5:
		goto dp
	case 6:
		g9 = J
		dl = a3
		goto aW
	case 7:
		goto dq
	}
dr:
	hg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hh = hg + (qL|dq)<<2
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if hi != -1 {
		goto dt
	}
	hj = 0
du:
	goto dj
aX:
	qK = int32(*(*int8)(unsafe.Add(a, uint32(hf))))
	dq = he*33 + qK
	goto dr
aU:
	qJ = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	he = hd*33 + qJ
	hf = dp + 1
	goto aX
aY:
	qI = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	hd = hc*33 + qI
	dp = do + 1
	goto aU
aV:
	qH = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	hc = hb*33 + qH
	do = dn + 1
	goto aY
aZ:
	qG = int32(*(*int8)(unsafe.Add(a, uint32(dm))))
	hb = ha*33 + qG
	dn = dm + 1
	goto aV
aW:
	qF = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	ha = g9*33 + qF
	dm = dl + 1
	goto aZ
dq:
	qE = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[61]))))
	g9 = J*33 + qE
	dl = dj - bP + 1
	goto aW
dn:
	he = J
	hf = a3
	goto aX
do:
	hc = J
	do = a3
	goto aY
dp:
	ha = J
	dm = a3
	goto aZ
dt:
	cd = hg + hi
	qM = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	if qM != dq|-2147483648 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	if dr == 0 {
		goto z
	}
	qN = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	if qN != dk {
		goto z
	}
	m.StepsLeft = b - 1
	qO = Fn7207(m, dr+16, dj, dk)
	a = m.M
	b = m.StepsLeft
	if qO == 0 {
		hj = cd
		goto du
	}
z:
	hh = cd + 12
	goto ds
dk:
	m.StepsLeft = b - 1
	Fn5416(m, a2)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	goto y
dv:
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	hC = 0
	m.StepsLeft = b - 1
	dC = Fn222(m, hB+32, a4, 1, base.B2i32(ri != 2), hC, hC)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if hD&64 != 0 {
		goto A
	}
	rk = *(*int32)(unsafe.Add(a, uint32(a4)))
	hE = rk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hE
	if hE != 0 {
		goto A
	}
	if hD&128 == 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	Fn7239(m, a4)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	bS = Fn5420(m, 88)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(bS))) = 644245094401
	base.MemoryCopy(m, bS+16, int32(8475571), int32(65))
	rn = 0
	*(*uint8)(unsafe.Add(a, uint32(bS)+81)) = uint8(rn)
	*(*int32)(unsafe.Add(a, uint32(dC)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(dC)+40)) = bS
	ro = *(*int32)(unsafe.Add(a, _consts[20]))
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+108))
	*(*int32)(unsafe.Add(a, uint32(dC)+32)) = rp
	rq = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	a6 = m.T0[rq].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	dD = 8481240
	dE = 7
	hF = 0
	L = 5381
	r = hF
	bT = hF
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = dE + bT
	if uint32(hG) < 8 {
		goto dy
	}
	ac = 33
	rs = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[77]))))
	rt = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[78]))))
	ru = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[79]))))
	rv = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[80]))))
	rw = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[81]))))
	rx = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[82]))))
	ry = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[83]))))
	rz = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[84]))))
	L = (((((((L*ac+rs)*ac+rt)*ac+ru)*ac+rv)*ac+rw)*ac+rx)*ac+ry)*ac + rz
	r = r + 8
	bT = bT + -8
	goto dx
dm:
	a5 = dt - bR
	switch hp {
	default:
		dA = K
	case 1:
		goto dz
	case 2:
		hu = K
		dz = a5
		goto a0
	case 3:
		goto dA
	case 4:
		hs = K
		dx = a5
		goto a1
	case 5:
		goto dB
	case 6:
		hq = K
		dv = a5
		goto a2
	case 7:
		goto dC
	}
dD:
	hx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	re = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hy = hx + (re|dA)<<2
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hz != -1 {
		goto dF
	}
	hA = 0
dG:
	goto dv
a3:
	rd = int32(*(*int8)(unsafe.Add(a, uint32(hw))))
	dA = hv*33 + rd
	goto dD
a0:
	rc = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	hv = hu*33 + rc
	hw = dz + 1
	goto a3
a4:
	rb = int32(*(*int8)(unsafe.Add(a, uint32(dy))))
	hu = ht*33 + rb
	dz = dy + 1
	goto a0
a1:
	ra = int32(*(*int8)(unsafe.Add(a, uint32(dx))))
	ht = hs*33 + ra
	dy = dx + 1
	goto a4
a5:
	q9 = int32(*(*int8)(unsafe.Add(a, uint32(dw))))
	hs = hr*33 + q9
	dx = dw + 1
	goto a1
a2:
	q8 = int32(*(*int8)(unsafe.Add(a, uint32(dv))))
	hr = hq*33 + q8
	dw = dv + 1
	goto a5
dC:
	q7 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[69]))))
	hq = K*33 + q7
	dv = dt - bR + 1
	goto a2
dz:
	hv = K
	hw = a5
	goto a3
dA:
	ht = K
	dy = a5
	goto a4
dB:
	hr = K
	dw = a5
	goto a5
dF:
	ce = hx + hz
	rf = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if rf != dA|-2147483648 {
		goto B
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	if dB == 0 {
		goto B
	}
	rg = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if rg != du {
		goto B
	}
	m.StepsLeft = b - 1
	rh = Fn7207(m, dB+16, dt, du)
	a = m.M
	b = m.StepsLeft
	if rh == 0 {
		hA = ce
		goto dG
	}
B:
	hy = ce + 12
	goto dE
dw:
	m.StepsLeft = b - 1
	Fn5416(m, a4)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	goto A
dH:
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	hT = 0
	m.StepsLeft = b - 1
	dM = Fn222(m, hS+32, a6, 1, base.B2i32(rL != 2), hT, hT)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if hU&64 != 0 {
		goto C
	}
	rN = *(*int32)(unsafe.Add(a, uint32(a6)))
	hV = rN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hV
	if hV != 0 {
		goto C
	}
	if hU&128 == 0 {
		goto dI
	}
	m.StepsLeft = b - 1
	Fn7239(m, a6)
	a = m.M
	b = m.StepsLeft
C:
	m.StepsLeft = b - 1
	bU = Fn5420(m, 88)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(bU))) = 644245094401
	base.MemoryCopy(m, bU+16, int32(8475366), int32(65))
	rQ = 0
	*(*uint8)(unsafe.Add(a, uint32(bU)+81)) = uint8(rQ)
	*(*int32)(unsafe.Add(a, uint32(dM)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(dM)+40)) = bU
	rR = *(*int32)(unsafe.Add(a, _consts[20]))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+108))
	*(*int32)(unsafe.Add(a, uint32(dM)+32)) = rS
	rT = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	a8 = m.T0[rT].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	dN = 8481278
	dO = 10
	hW = 0
	N = 5381
	s = hW
	bV = hW
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = dO + bV
	if uint32(hX) < 8 {
		goto dK
	}
	ad = 33
	rV = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[85]))))
	rW = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[86]))))
	rX = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[87]))))
	rY = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[88]))))
	rZ = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[89]))))
	r0 = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[90]))))
	r1 = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[91]))))
	r2 = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[92]))))
	N = (((((((N*ad+rV)*ad+rW)*ad+rX)*ad+rY)*ad+rZ)*ad+r0)*ad+r1)*ad + r2
	s = s + 8
	bV = bV + -8
	goto dJ
dy:
	a7 = dD - bT
	switch hG {
	default:
		dK = L
	case 1:
		goto dL
	case 2:
		hL = L
		dJ = a7
		goto a6
	case 3:
		goto dM
	case 4:
		hJ = L
		dH = a7
		goto a7
	case 5:
		goto dN
	case 6:
		hH = L
		dF = a7
		goto a8
	case 7:
		goto dO
	}
dP:
	hO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	rH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hP = hO + (rH|dK)<<2
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if hQ != -1 {
		goto dR
	}
	hR = 0
dS:
	goto dH
a9:
	rG = int32(*(*int8)(unsafe.Add(a, uint32(hN))))
	dK = hM*33 + rG
	goto dP
a6:
	rF = int32(*(*int8)(unsafe.Add(a, uint32(dJ))))
	hM = hL*33 + rF
	hN = dJ + 1
	goto a9
ba:
	rE = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	hL = hK*33 + rE
	dJ = dI + 1
	goto a6
a7:
	rD = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	hK = hJ*33 + rD
	dI = dH + 1
	goto ba
bb:
	rC = int32(*(*int8)(unsafe.Add(a, uint32(dG))))
	hJ = hI*33 + rC
	dH = dG + 1
	goto a7
a8:
	rB = int32(*(*int8)(unsafe.Add(a, uint32(dF))))
	hI = hH*33 + rB
	dG = dF + 1
	goto bb
dO:
	rA = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[77]))))
	hH = L*33 + rA
	dF = dD - bT + 1
	goto a8
dL:
	hM = L
	hN = a7
	goto a9
dM:
	hK = L
	dI = a7
	goto ba
dN:
	hI = L
	dG = a7
	goto bb
dR:
	cf = hO + hQ
	rI = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if rI != dK|-2147483648 {
		goto D
	}
	dL = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	if dL == 0 {
		goto D
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	if rJ != dE {
		goto D
	}
	m.StepsLeft = b - 1
	rK = Fn7207(m, dL+16, dD, dE)
	a = m.M
	b = m.StepsLeft
	if rK == 0 {
		hR = cf
		goto dS
	}
D:
	hP = cf + 12
	goto dQ
dI:
	m.StepsLeft = b - 1
	Fn5416(m, a6)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	goto C
dT:
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	se = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	ia = 0
	m.StepsLeft = b - 1
	dW = Fn222(m, h9+32, a8, 1, base.B2i32(se != 2), ia, ia)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if ib&64 != 0 {
		goto E
	}
	sg = *(*int32)(unsafe.Add(a, uint32(a8)))
	ic = sg + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ic
	if ic != 0 {
		goto E
	}
	if ib&128 == 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	Fn7239(m, a8)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	bW = Fn5420(m, 88)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = 292057776128
	*(*int64)(unsafe.Add(a, uint32(bW))) = 644245094401
	base.MemoryCopy(m, bW+16, int32(8475432), int32(68))
	sj = 0
	*(*uint8)(unsafe.Add(a, uint32(bW)+84)) = uint8(sj)
	*(*int32)(unsafe.Add(a, uint32(dW)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(dW)+40)) = bW
	sk = *(*int32)(unsafe.Add(a, _consts[20]))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+108))
	*(*int32)(unsafe.Add(a, uint32(dW)+32)) = sl
	sm = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ba = m.T0[sm].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	dX = 8447348
	dY = 12
	id = 0
	O = 5381
	t = id
	bX = id
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = dY + bX
	if uint32(ie) < 8 {
		goto dW
	}
	ae = 33
	so = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[93]))))
	sp = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[94]))))
	sq = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[95]))))
	sr = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[96]))))
	ss = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[97]))))
	st = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[98]))))
	su = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[99]))))
	sv = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[100]))))
	O = (((((((O*ae+so)*ae+sp)*ae+sq)*ae+sr)*ae+ss)*ae+st)*ae+su)*ae + sv
	t = t + 8
	bX = bX + -8
	goto dV
dK:
	a9 = dN - bV
	switch hX {
	default:
		dU = N
	case 1:
		goto dX
	case 2:
		h2 = N
		dT = a9
		goto bc
	case 3:
		goto dY
	case 4:
		h0 = N
		dR = a9
		goto bd
	case 5:
		goto dZ
	case 6:
		hY = N
		dP = a9
		goto be
	case 7:
		goto d0
	}
d1:
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	sa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h6 = h5 + (sa|dU)<<2
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if h7 != -1 {
		goto d3
	}
	h8 = 0
d4:
	goto dT
bf:
	r9 = int32(*(*int8)(unsafe.Add(a, uint32(h4))))
	dU = h3*33 + r9
	goto d1
bc:
	r8 = int32(*(*int8)(unsafe.Add(a, uint32(dT))))
	h3 = h2*33 + r8
	h4 = dT + 1
	goto bf
bg:
	r7 = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	h2 = h1*33 + r7
	dT = dS + 1
	goto bc
bd:
	r6 = int32(*(*int8)(unsafe.Add(a, uint32(dR))))
	h1 = h0*33 + r6
	dS = dR + 1
	goto bg
bh:
	r5 = int32(*(*int8)(unsafe.Add(a, uint32(dQ))))
	h0 = hZ*33 + r5
	dR = dQ + 1
	goto bd
be:
	r4 = int32(*(*int8)(unsafe.Add(a, uint32(dP))))
	hZ = hY*33 + r4
	dQ = dP + 1
	goto bh
d0:
	r3 = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[85]))))
	hY = N*33 + r3
	dP = dN - bV + 1
	goto be
dX:
	h3 = N
	h4 = a9
	goto bf
dY:
	h1 = N
	dS = a9
	goto bg
dZ:
	hZ = N
	dQ = a9
	goto bh
d3:
	cg = h5 + h7
	sb = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if sb != dU|-2147483648 {
		goto F
	}
	dV = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	if dV == 0 {
		goto F
	}
	sc = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	if sc != dO {
		goto F
	}
	m.StepsLeft = b - 1
	sd = Fn7207(m, dV+16, dN, dO)
	a = m.M
	b = m.StepsLeft
	if sd == 0 {
		h8 = cg
		goto d4
	}
F:
	h6 = cg + 12
	goto d2
dU:
	m.StepsLeft = b - 1
	Fn5416(m, a8)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto E
d5:
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	is = 0
	m.StepsLeft = b - 1
	d6 = Fn222(m, ir+32, ba, 1, base.B2i32(sH != 2), is, is)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if it&64 != 0 {
		goto G
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	iu = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iu
	if iu != 0 {
		goto G
	}
	if it&128 == 0 {
		goto d6
	}
	m.StepsLeft = b - 1
	Fn7239(m, ba)
	a = m.M
	b = m.StepsLeft
G:
	m.StepsLeft = b - 1
	bY = Fn5420(m, 88)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = 300647710720
	*(*int64)(unsafe.Add(a, uint32(bY))) = 644245094401
	base.MemoryCopy(m, bY+16, int32(8475295), int32(70))
	sM = 0
	*(*uint8)(unsafe.Add(a, uint32(bY)+86)) = uint8(sM)
	*(*int32)(unsafe.Add(a, uint32(d6)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(d6)+40)) = bY
	sN = *(*int32)(unsafe.Add(a, _consts[20]))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+108))
	*(*int32)(unsafe.Add(a, uint32(d6)+32)) = sO
	sP = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bc = m.T0[sP].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	d7 = 8498082
	d8 = 14
	iv = 0
	P = 5381
	u = iv
	bZ = iv
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = d8 + bZ
	if uint32(iw) < 8 {
		goto d8
	}
	af = 33
	sR = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))))
	sS = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[102]))))
	sT = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[103]))))
	sU = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[104]))))
	sV = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[105]))))
	sW = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[106]))))
	sX = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[107]))))
	sY = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[108]))))
	P = (((((((P*af+sR)*af+sS)*af+sT)*af+sU)*af+sV)*af+sW)*af+sX)*af + sY
	u = u + 8
	bZ = bZ + -8
	goto d7
dW:
	bb = dX - bX
	switch ie {
	default:
		d4 = O
	case 1:
		goto d9
	case 2:
		ik = O
		d3 = bb
		goto bi
	case 3:
		goto ea
	case 4:
		ii = O
		d1 = bb
		goto bj
	case 5:
		goto eb
	case 6:
		ig = O
		dZ = bb
		goto bk
	case 7:
		goto ec
	}
ed:
	in = *(*int32)(unsafe.Add(a, uint32(d)+16))
	sD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	io = in + (sD|d4)<<2
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	if ip != -1 {
		goto ef
	}
	iq = 0
eg:
	goto d5
bl:
	sC = int32(*(*int8)(unsafe.Add(a, uint32(im))))
	d4 = il*33 + sC
	goto ed
bi:
	sB = int32(*(*int8)(unsafe.Add(a, uint32(d3))))
	il = ik*33 + sB
	im = d3 + 1
	goto bl
bm:
	sA = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	ik = ij*33 + sA
	d3 = d2 + 1
	goto bi
bj:
	sz = int32(*(*int8)(unsafe.Add(a, uint32(d1))))
	ij = ii*33 + sz
	d2 = d1 + 1
	goto bm
bn:
	sy = int32(*(*int8)(unsafe.Add(a, uint32(d0))))
	ii = ih*33 + sy
	d1 = d0 + 1
	goto bj
bk:
	sx = int32(*(*int8)(unsafe.Add(a, uint32(dZ))))
	ih = ig*33 + sx
	d0 = dZ + 1
	goto bn
ec:
	sw = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[93]))))
	ig = O*33 + sw
	dZ = dX - bX + 1
	goto bk
d9:
	il = O
	im = bb
	goto bl
ea:
	ij = O
	d2 = bb
	goto bm
eb:
	ih = O
	d0 = bb
	goto bn
ef:
	ch = in + ip
	sE = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	if sE != d4|-2147483648 {
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	if d5 == 0 {
		goto H
	}
	sF = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	if sF != dY {
		goto H
	}
	m.StepsLeft = b - 1
	sG = Fn7207(m, d5+16, dX, dY)
	a = m.M
	b = m.StepsLeft
	if sG == 0 {
		iq = ch
		goto eg
	}
H:
	io = ch + 12
	goto ee
d6:
	m.StepsLeft = b - 1
	Fn5416(m, ba)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	goto G
eh:
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	iJ = 0
	m.StepsLeft = b - 1
	eg = Fn222(m, iI+32, bc, 1, base.B2i32(ta != 2), iJ, iJ)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if iK&64 != 0 {
		goto I
	}
	tc = *(*int32)(unsafe.Add(a, uint32(bc)))
	iL = tc + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iL
	if iL != 0 {
		goto I
	}
	if iK&128 == 0 {
		goto ei
	}
	m.StepsLeft = b - 1
	Fn7239(m, bc)
	a = m.M
	b = m.StepsLeft
I:
	m.StepsLeft = b - 1
	b0 = Fn5420(m, 96)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = 309237645312
	*(*int64)(unsafe.Add(a, uint32(b0))) = 644245094401
	base.MemoryCopy(m, b0+16, int32(8475637), int32(72))
	iM = 0
	*(*uint8)(unsafe.Add(a, uint32(b0)+88)) = uint8(iM)
	*(*int32)(unsafe.Add(a, uint32(eg)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(eg)+40)) = b0
	tf = *(*int32)(unsafe.Add(a, _consts[20]))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+108))
	*(*int32)(unsafe.Add(a, uint32(eg)+32)) = tg
	*(*int32)(unsafe.Add(a, _consts[109])) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+248)) = 143
	*(*int32)(unsafe.Add(a, uint32(bH)+236)) = 11165040
	base.MemoryFill(m, c+680, iM, int32(328))
	th = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ti = m.T0[th].(func(*base.Module, int32, int32, int32) int32)(m, 8485116, 12, 1)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = 9191856
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = ti
	iN = 0
	m.StepsLeft = b - 1
	f = Fn3526(m, c+680, iN, iN)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 4
	iO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = iO
	tl = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	be = m.T0[tl].(func(*base.Module, int32, int32, int32) int32)(m, 8534150, 6, iO)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	k7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = k7
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = k7
	m.StepsLeft = b - 1
	tn = Fn3553(m, f, be, c+664, 1, 0, c+200)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if iP&64 != 0 {
		goto J
	}
	tp = *(*int32)(unsafe.Add(a, uint32(be)))
	iQ = tp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iQ
	if iQ != 0 {
		goto J
	}
	if iP&128 == 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	Fn7239(m, be)
	a = m.M
	b = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 2
	tr = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bf = m.T0[tr].(func(*base.Module, int32, int32, int32) int32)(m, 8534157, 7, 1)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	k8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = k8
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = k8
	m.StepsLeft = b - 1
	tt = Fn3553(m, f, bf, c+648, 1, 0, c+192)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if iR&64 != 0 {
		goto K
	}
	tv = *(*int32)(unsafe.Add(a, uint32(bf)))
	iS = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iS
	if iS != 0 {
		goto K
	}
	if iR&128 == 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	Fn7239(m, bf)
	a = m.M
	b = m.StepsLeft
K:
	iT = 4
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = iT
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = iT
	tx = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bg = m.T0[tx].(func(*base.Module, int32, int32, int32) int32)(m, 8534139, 10, 1)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	k9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = k9
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = k9
	m.StepsLeft = b - 1
	tz = Fn3553(m, f, bg, c+632, 1, 0, c+184)
	a = m.M
	b = m.StepsLeft
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if iU&64 != 0 {
		goto L
	}
	tB = *(*int32)(unsafe.Add(a, uint32(bg)))
	iV = tB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iV
	if iV != 0 {
		goto L
	}
	if iU&128 == 0 {
		goto el
	}
	m.StepsLeft = b - 1
	Fn7239(m, bg)
	a = m.M
	b = m.StepsLeft
L:
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 8
	tD = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bh = m.T0[tD].(func(*base.Module, int32, int32, int32) int32)(m, 8533763, 6, 1)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	la = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = la
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = la
	m.StepsLeft = b - 1
	tF = Fn3553(m, f, bh, c+616, 1, 0, c+176)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if iW&64 != 0 {
		goto M
	}
	tH = *(*int32)(unsafe.Add(a, uint32(bh)))
	iX = tH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iX
	if iX != 0 {
		goto M
	}
	if iW&128 == 0 {
		goto em
	}
	m.StepsLeft = b - 1
	Fn7239(m, bh)
	a = m.M
	b = m.StepsLeft
M:
	iY = 4
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = iY
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 16
	tJ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bi = m.T0[tJ].(func(*base.Module, int32, int32, int32) int32)(m, 8534115, iY, 1)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	lb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = lb
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = lb
	m.StepsLeft = b - 1
	tL = Fn3553(m, f, bi, c+600, 1, 0, c+168)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if iZ&64 != 0 {
		goto N
	}
	tN = *(*int32)(unsafe.Add(a, uint32(bi)))
	i0 = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i0
	if i0 != 0 {
		goto N
	}
	if iZ&128 == 0 {
		goto en
	}
	m.StepsLeft = b - 1
	Fn7239(m, bi)
	a = m.M
	b = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 32
	tP = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bj = m.T0[tP].(func(*base.Module, int32, int32, int32) int32)(m, 8533754, 8, 1)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	lc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = lc
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = lc
	m.StepsLeft = b - 1
	tR = Fn3553(m, f, bj, c+584, 1, 0, c+160)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if i1&64 != 0 {
		goto O
	}
	tT = *(*int32)(unsafe.Add(a, uint32(bj)))
	i2 = tT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = i2
	if i2 != 0 {
		goto O
	}
	if i1&128 == 0 {
		goto eo
	}
	m.StepsLeft = b - 1
	Fn7239(m, bj)
	a = m.M
	b = m.StepsLeft
O:
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 64
	tV = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bk = m.T0[tV].(func(*base.Module, int32, int32, int32) int32)(m, 8534120, 9, 1)
	a = m.M
	b = m.StepsLeft
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	ld = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = ld
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = ld
	m.StepsLeft = b - 1
	tX = Fn3553(m, f, bk, c+560, 1, 0, c+152)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if i3&64 != 0 {
		goto P
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	i4 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = i4
	if i4 != 0 {
		goto P
	}
	if i3&128 == 0 {
		goto ep
	}
	m.StepsLeft = b - 1
	Fn7239(m, bk)
	a = m.M
	b = m.StepsLeft
P:
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 128
	t1 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bl = m.T0[t1].(func(*base.Module, int32, int32, int32) int32)(m, 8531512, 6, 1)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	le = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = le
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = le
	m.StepsLeft = b - 1
	t3 = Fn3553(m, f, bl, c+536, 1, 0, c+144)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if i5&64 != 0 {
		goto Q
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	i6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = i6
	if i6 != 0 {
		goto Q
	}
	if i5&128 == 0 {
		goto eq
	}
	m.StepsLeft = b - 1
	Fn7239(m, bl)
	a = m.M
	b = m.StepsLeft
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 256
	t7 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bm = m.T0[t7].(func(*base.Module, int32, int32, int32) int32)(m, 8527410, 6, 1)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	lf = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = lf
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = lf
	m.StepsLeft = b - 1
	t9 = Fn3553(m, f, bm, c+512, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if i7&64 != 0 {
		goto R
	}
	ub = *(*int32)(unsafe.Add(a, uint32(bm)))
	i8 = ub + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i8
	if i8 != 0 {
		goto R
	}
	if i7&128 == 0 {
		goto er
	}
	m.StepsLeft = b - 1
	Fn7239(m, bm)
	a = m.M
	b = m.StepsLeft
R:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 512
	ud = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bn = m.T0[ud].(func(*base.Module, int32, int32, int32) int32)(m, 8533900, 7, 1)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	lg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = lg
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = lg
	m.StepsLeft = b - 1
	uf = Fn3553(m, f, bn, c+448, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if i9&64 != 0 {
		goto S
	}
	uh = *(*int32)(unsafe.Add(a, uint32(bn)))
	ja = uh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ja
	if ja != 0 {
		goto S
	}
	if i9&128 == 0 {
		goto es
	}
	m.StepsLeft = b - 1
	Fn7239(m, bn)
	a = m.M
	b = m.StepsLeft
S:
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = 1024
	uj = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bo = m.T0[uj].(func(*base.Module, int32, int32, int32) int32)(m, 8533576, 3, 1)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	lh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = lh
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = lh
	m.StepsLeft = b - 1
	ul = Fn3553(m, f, bo, c+424, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if jb&64 != 0 {
		goto T
	}
	un = *(*int32)(unsafe.Add(a, uint32(bo)))
	jc = un + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jc
	if jc != 0 {
		goto T
	}
	if jb&128 == 0 {
		goto et
	}
	m.StepsLeft = b - 1
	Fn7239(m, bo)
	a = m.M
	b = m.StepsLeft
T:
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 2047
	up = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bp = m.T0[up].(func(*base.Module, int32, int32, int32) int32)(m, 8528195, 3, 1)
	a = m.M
	b = m.StepsLeft
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	li = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = li
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = li
	m.StepsLeft = b - 1
	ur = Fn3553(m, f, bp, c+400, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if jd&64 != 0 {
		goto U
	}
	ut = *(*int32)(unsafe.Add(a, uint32(bp)))
	je = ut + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = je
	if je != 0 {
		goto U
	}
	if jd&128 == 0 {
		goto eu
	}
	m.StepsLeft = b - 1
	Fn7239(m, bp)
	a = m.M
	b = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 4095
	uv = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bq = m.T0[uv].(func(*base.Module, int32, int32, int32) int32)(m, 8533923, 11, 1)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	lj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = lj
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = lj
	m.StepsLeft = b - 1
	ux = Fn3553(m, f, bq, c+376, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if jf&64 != 0 {
		goto V
	}
	uz = *(*int32)(unsafe.Add(a, uint32(bq)))
	jg = uz + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jg
	if jg != 0 {
		goto V
	}
	if jf&128 == 0 {
		goto ev
	}
	m.StepsLeft = b - 1
	Fn7239(m, bq)
	a = m.M
	b = m.StepsLeft
V:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 4096
	uB = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	br = m.T0[uB].(func(*base.Module, int32, int32, int32) int32)(m, 8519445, 11, 1)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	lk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = lk
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = lk
	m.StepsLeft = b - 1
	uD = Fn3553(m, f, br, c+352, 1, 0, c+96)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if jh&64 != 0 {
		goto W
	}
	uF = *(*int32)(unsafe.Add(a, uint32(br)))
	ji = uF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ji
	if ji != 0 {
		goto W
	}
	if jh&128 == 0 {
		goto ew
	}
	m.StepsLeft = b - 1
	Fn7239(m, br)
	a = m.M
	b = m.StepsLeft
W:
	jj = f + 40
	eh = 8446894
	ei = 8
	jk = 0
	Q = 5381
	v = jk
	b1 = jk
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = ei + b1
	if uint32(jl) < 8 {
		goto ey
	}
	ag = 33
	uH = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[21]))))
	uI = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))))
	uJ = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[23]))))
	uK = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))))
	uL = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[25]))))
	uM = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[26]))))
	uN = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[27]))))
	uO = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[28]))))
	Q = (((((((Q*ag+uH)*ag+uI)*ag+uJ)*ag+uK)*ag+uL)*ag+uM)*ag+uN)*ag + uO
	v = v + 8
	b1 = b1 + -8
	goto ex
d8:
	bd = d7 - bZ
	switch iw {
	default:
		ee = P
	case 1:
		goto ez
	case 2:
		iB = P
		ed = bd
		goto bo
	case 3:
		goto eA
	case 4:
		iz = P
		eb = bd
		goto bp
	case 5:
		goto eB
	case 6:
		ix = P
		d9 = bd
		goto bq
	case 7:
		goto eC
	}
eD:
	iE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iF = iE + (s6|ee)<<2
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG != -1 {
		goto eF
	}
	iH = 0
eG:
	goto eh
br:
	s5 = int32(*(*int8)(unsafe.Add(a, uint32(iD))))
	ee = iC*33 + s5
	goto eD
bo:
	s4 = int32(*(*int8)(unsafe.Add(a, uint32(ed))))
	iC = iB*33 + s4
	iD = ed + 1
	goto br
bs:
	s3 = int32(*(*int8)(unsafe.Add(a, uint32(ec))))
	iB = iA*33 + s3
	ed = ec + 1
	goto bo
bp:
	s2 = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	iA = iz*33 + s2
	ec = eb + 1
	goto bs
bt:
	s1 = int32(*(*int8)(unsafe.Add(a, uint32(ea))))
	iz = iy*33 + s1
	eb = ea + 1
	goto bp
bq:
	s0 = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	iy = ix*33 + s0
	ea = d9 + 1
	goto bt
eC:
	sZ = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))))
	ix = P*33 + sZ
	d9 = d7 - bZ + 1
	goto bq
ez:
	iC = P
	iD = bd
	goto br
eA:
	iA = P
	ec = bd
	goto bs
eB:
	iy = P
	ea = bd
	goto bt
eF:
	ci = iE + iG
	s7 = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	if s7 != ee|-2147483648 {
		goto X
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if ef == 0 {
		goto X
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	if s8 != d8 {
		goto X
	}
	m.StepsLeft = b - 1
	s9 = Fn7207(m, ef+16, d7, d8)
	a = m.M
	b = m.StepsLeft
	if s9 == 0 {
		iH = ci
		goto eG
	}
X:
	iF = ci + 12
	goto eE
ei:
	m.StepsLeft = b - 1
	Fn5416(m, bc)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	goto I
ej:
	m.StepsLeft = b - 1
	Fn5416(m, be)
	a = m.M
	b = m.StepsLeft
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	goto J
ek:
	m.StepsLeft = b - 1
	Fn5416(m, bf)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto K
el:
	m.StepsLeft = b - 1
	Fn5416(m, bg)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	goto L
em:
	m.StepsLeft = b - 1
	Fn5416(m, bh)
	a = m.M
	b = m.StepsLeft
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	goto M
en:
	m.StepsLeft = b - 1
	Fn5416(m, bi)
	a = m.M
	b = m.StepsLeft
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	goto N
eo:
	m.StepsLeft = b - 1
	Fn5416(m, bj)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	goto O
ep:
	m.StepsLeft = b - 1
	Fn5416(m, bk)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	goto P
eq:
	m.StepsLeft = b - 1
	Fn5416(m, bl)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	goto Q
er:
	m.StepsLeft = b - 1
	Fn5416(m, bm)
	a = m.M
	b = m.StepsLeft
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	goto R
es:
	m.StepsLeft = b - 1
	Fn5416(m, bn)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	goto S
et:
	m.StepsLeft = b - 1
	Fn5416(m, bo)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	goto T
eu:
	m.StepsLeft = b - 1
	Fn5416(m, bp)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	goto U
ev:
	m.StepsLeft = b - 1
	Fn5416(m, bq)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	goto V
ew:
	m.StepsLeft = b - 1
	Fn5416(m, br)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto W
eH:
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = 0
	u0 = *(*int32)(unsafe.Add(a, _consts[20]))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+312))
	jz = 2
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	m.StepsLeft = b - 1
	bt = Fn222(m, jx+32, u1, jz, base.B2i32(u2 != jz), jy, jy)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, _consts[20]))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+348))
	*(*int32)(unsafe.Add(a, uint32(bt)+40)) = jB
	u4 = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	if u4&64 != 0 {
		goto eI
	}
	jC = 262
eJ:
	*(*int32)(unsafe.Add(a, uint32(bt)+48)) = jC
	u5 = *(*int32)(unsafe.Add(a, uint32(jA)+316))
	*(*int32)(unsafe.Add(a, uint32(bt)+32)) = u5
	m.StepsLeft = b - 1
	b2 = Fn5420(m, 120)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(b2))) = 644245094401
	base.MemoryCopy(m, b2+16, int32(8563572), int32(97))
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(b2)+113)) = uint8(jD)
	*(*int32)(unsafe.Add(a, uint32(bt)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(bt)+64)) = b2
	u7 = *(*int32)(unsafe.Add(a, _consts[20]))
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)+108))
	*(*int32)(unsafe.Add(a, uint32(bt)+56)) = u8
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = 149
	*(*int32)(unsafe.Add(a, _consts[110])) = f
	jE = 11165144
	*(*int32)(unsafe.Add(a, uint32(f)+236)) = jE
	base.MemoryCopy(m, jE, int32(10147600), int32(96))
	*(*int32)(unsafe.Add(a, _consts[111])) = 150
	*(*int32)(unsafe.Add(a, _consts[112])) = 151
	*(*int32)(unsafe.Add(a, _consts[113])) = 152
	*(*int32)(unsafe.Add(a, _consts[114])) = 24
	*(*int32)(unsafe.Add(a, _consts[115])) = 153
	*(*int32)(unsafe.Add(a, _consts[116])) = 154
	*(*int32)(unsafe.Add(a, _consts[117])) = 155
	base.MemoryFill(m, c+680, jD, int32(328))
	u9 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	va = m.T0[u9].(func(*base.Module, int32, int32, int32) int32)(m, 8465280, 12, 1)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = 9192416
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = va
	jF = 0
	m.StepsLeft = b - 1
	ck = Fn3526(m, c+680, jF, jF)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	jG = ck + 40
	eq = 8446894
	er = 8
	jH = 0
	R = 5381
	w = jH
	b3 = jH
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = er + b3
	if uint32(jI) < 8 {
		goto eL
	}
	ah = 33
	vd = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[21]))))
	ve = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[22]))))
	vf = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[23]))))
	vg = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[24]))))
	vh = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))))
	vi = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))))
	vj = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))))
	vk = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[28]))))
	R = (((((((R*ah+vd)*ah+ve)*ah+vf)*ah+vg)*ah+vh)*ah+vi)*ah+vj)*ah + vk
	w = w + 8
	b3 = b3 + -8
	goto eK
ey:
	bs = eh - b1
	switch jl {
	default:
		eo = Q
	case 1:
		goto eM
	case 2:
		jq = Q
		en = bs
		goto bu
	case 3:
		goto eN
	case 4:
		jo = Q
		el = bs
		goto bv
	case 5:
		goto eO
	case 6:
		jm = Q
		ej = bs
		goto bw
	case 7:
		goto eP
	}
eQ:
	jt = *(*int32)(unsafe.Add(a, uint32(jj)+16))
	uW = *(*int32)(unsafe.Add(a, uint32(jj)+12))
	ju = jt + (uW|eo)<<2
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	if jv != -1 {
		goto eS
	}
	jw = 0
eT:
	goto eH
bx:
	uV = int32(*(*int8)(unsafe.Add(a, uint32(js))))
	eo = jr*33 + uV
	goto eQ
bu:
	uU = int32(*(*int8)(unsafe.Add(a, uint32(en))))
	jr = jq*33 + uU
	js = en + 1
	goto bx
by:
	uT = int32(*(*int8)(unsafe.Add(a, uint32(em))))
	jq = jp*33 + uT
	en = em + 1
	goto bu
bv:
	uS = int32(*(*int8)(unsafe.Add(a, uint32(el))))
	jp = jo*33 + uS
	em = el + 1
	goto by
bz:
	uR = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	jo = jn*33 + uR
	el = ek + 1
	goto bv
bw:
	uQ = int32(*(*int8)(unsafe.Add(a, uint32(ej))))
	jn = jm*33 + uQ
	ek = ej + 1
	goto bz
eP:
	uP = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[21]))))
	jm = Q*33 + uP
	ej = eh - b1 + 1
	goto bw
eM:
	jr = Q
	js = bs
	goto bx
eN:
	jp = Q
	em = bs
	goto by
eO:
	jn = Q
	ek = bs
	goto bz
eS:
	cj = jt + jv
	uX = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if uX != eo|-2147483648 {
		goto Y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cj)+20))
	if ep == 0 {
		goto Y
	}
	uY = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	if uY != ei {
		goto Y
	}
	m.StepsLeft = b - 1
	uZ = Fn7207(m, ep+16, eh, ei)
	a = m.M
	b = m.StepsLeft
	if uZ == 0 {
		jw = cj
		goto eT
	}
Y:
	ju = cj + 12
	goto eR
eI:
	jC = 6
	goto eJ
eU:
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = 0
	vw = *(*int32)(unsafe.Add(a, _consts[20]))
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+312))
	jW = 2
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(jU))))
	m.StepsLeft = b - 1
	bv = Fn222(m, jU+32, vx, jW, base.B2i32(vy != jW), jV, jV)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, _consts[20]))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+348))
	*(*int32)(unsafe.Add(a, uint32(bv)+40)) = jY
	vA = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	if vA&64 != 0 {
		goto eV
	}
	jZ = 262
eW:
	*(*int32)(unsafe.Add(a, uint32(bv)+48)) = jZ
	vB = *(*int32)(unsafe.Add(a, uint32(jX)+316))
	*(*int32)(unsafe.Add(a, uint32(bv)+32)) = vB
	m.StepsLeft = b - 1
	b4 = Fn5420(m, 120)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(b4))) = 644245094401
	j0 = 16
	base.MemoryCopy(m, b4+j0, int32(8563572), int32(97))
	j1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b4)+113)) = uint8(j1)
	*(*int32)(unsafe.Add(a, uint32(bv)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(bv)+64)) = b4
	vD = *(*int32)(unsafe.Add(a, _consts[20]))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+108))
	*(*int32)(unsafe.Add(a, uint32(bv)+56)) = vE
	*(*int32)(unsafe.Add(a, _consts[118])) = ck
	*(*int32)(unsafe.Add(a, uint32(ck)+248)) = 156
	j2 = 11165248
	*(*int32)(unsafe.Add(a, uint32(ck)+236)) = j2
	base.MemoryCopy(m, j2, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[119])) = 157
	*(*int32)(unsafe.Add(a, _consts[120])) = 158
	*(*int32)(unsafe.Add(a, _consts[121])) = 159
	*(*int32)(unsafe.Add(a, _consts[122])) = j0
	*(*int32)(unsafe.Add(a, _consts[123])) = 160
	*(*int32)(unsafe.Add(a, _consts[124])) = 161
	*(*int32)(unsafe.Add(a, _consts[125])) = 162
	*(*int32)(unsafe.Add(a, _consts[126])) = 163
	*(*int32)(unsafe.Add(a, _consts[127])) = 164
	*(*int32)(unsafe.Add(a, _consts[128])) = 165
	vF = *(*int32)(unsafe.Add(a, _consts[129]))
	base.MemoryFill(m, c+680, j1, int32(328))
	vG = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	vH = m.T0[vG].(func(*base.Module, int32, int32, int32) int32)(m, 8496298, 10, 1)
	a = m.M
	b = m.StepsLeft
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = 9192736
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = vH
	j3 = 0
	m.StepsLeft = b - 1
	g = Fn3526(m, c+680, j3, j3)
	a = m.M
	b = m.StepsLeft
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = vF
	m.StepsLeft = b - 1
	Fn3528(m, g, 1, c+80)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 4
	j4 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = j4
	vL = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bw = m.T0[vL].(func(*base.Module, int32, int32, int32) int32)(m, 8531133, 18, j4)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	ll = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ll
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = ll
	m.StepsLeft = b - 1
	vN = Fn3553(m, g, bw, c+664, 1, 0, c+72)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if j5&64 != 0 {
		goto Z
	}
	vP = *(*int32)(unsafe.Add(a, uint32(bw)))
	j6 = vP + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j6
	if j6 != 0 {
		goto Z
	}
	if j5&128 == 0 {
		goto eX
	}
	m.StepsLeft = b - 1
	Fn7239(m, bw)
	a = m.M
	b = m.StepsLeft
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 2
	vR = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bx = m.T0[vR].(func(*base.Module, int32, int32, int32) int32)(m, 8531152, 16, 1)
	a = m.M
	b = m.StepsLeft
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	lm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = lm
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = lm
	m.StepsLeft = b - 1
	vT = Fn3553(m, g, bx, c+648, 1, 0, c+64)
	a = m.M
	b = m.StepsLeft
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if j7&64 != 0 {
		goto aa
	}
	vV = *(*int32)(unsafe.Add(a, uint32(bx)))
	j8 = vV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = j8
	if j8 != 0 {
		goto aa
	}
	if j7&128 == 0 {
		goto eY
	}
	m.StepsLeft = b - 1
	Fn7239(m, bx)
	a = m.M
	b = m.StepsLeft
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 0
	m.StepsLeft = b - 1
	x = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(x))) = 644245094401
	vY = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+21)) = uint8(vY)
	vZ = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = vZ
	v0 = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	*(*uint8)(unsafe.Add(a, uint32(x)+20)) = uint8(v0)
	m.StepsLeft = b - 1
	ak = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(ak))) = 644245094401
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ak)+33)) = uint8(j9)
	v2 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(ak)+32)) = uint8(v2)
	yO = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = yO
	yP = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = yP
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ak
	yQ = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = yQ
	m.StepsLeft = b - 1
	v3 = Fn3541(m, g, x, c+632, 513, j9, c+56)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ka&64 != 0 {
		goto ab
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(x)))
	kb = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kb
	if kb != 0 {
		goto ab
	}
	if ka&128 == 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	Fn7239(m, x)
	a = m.M
	b = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 0
	m.StepsLeft = b - 1
	y = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(y))) = 644245094401
	v8 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+23)) = uint8(v8)
	v9 = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = v9
	wa = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(y)+19)) = wa
	m.StepsLeft = b - 1
	al = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(al))) = 644245094401
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+33)) = uint8(kc)
	kd = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(al)+32)) = uint8(kd)
	ln = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = ln
	lo = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = lo
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = al
	yR = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = yR
	m.StepsLeft = b - 1
	wc = Fn3541(m, g, y, c+616, 513, kc, c+48)
	a = m.M
	b = m.StepsLeft
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ke&64 != 0 {
		goto ac
	}
	we = *(*int32)(unsafe.Add(a, uint32(y)))
	kf = we + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kf
	if kf != 0 {
		goto ac
	}
	if ke&128 == 0 {
		goto e0
	}
	m.StepsLeft = b - 1
	Fn7239(m, y)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 0
	m.StepsLeft = b - 1
	z = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(z))) = 644245094401
	wh = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+19)) = uint8(wh)
	wi = int32(*(*uint16)(unsafe.Add(a, _consts[137])))
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(wi)
	wj = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(wj)
	m.StepsLeft = b - 1
	am = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(am))) = 644245094401
	kg = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+33)) = uint8(kg)
	*(*uint8)(unsafe.Add(a, uint32(am)+32)) = uint8(kd)
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = ln
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = lo
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = am
	yS = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = yS
	m.StepsLeft = b - 1
	wl = Fn3541(m, g, z, c+600, 513, kg, c+40)
	a = m.M
	b = m.StepsLeft
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if kh&64 != 0 {
		goto ad
	}
	wn = *(*int32)(unsafe.Add(a, uint32(z)))
	ki = wn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ki
	if ki != 0 {
		goto ad
	}
	if kh&128 == 0 {
		goto e1
	}
	m.StepsLeft = b - 1
	Fn7239(m, z)
	a = m.M
	b = m.StepsLeft
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 0
	m.StepsLeft = b - 1
	S = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	wq = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+24)) = uint8(wq)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = 7809653462537629289
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(S))) = 644245094401
	m.StepsLeft = b - 1
	by = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	wr = m.ExcPending
	if wr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(by))) = 644245094401
	kj = 0
	*(*uint8)(unsafe.Add(a, uint32(by)+28)) = uint8(kj)
	ws = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = ws
	yT = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(by)+16)) = yT
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = by
	yU = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = yU
	m.StepsLeft = b - 1
	wt = Fn3541(m, g, S, c+584, 513, kj, c+32)
	a = m.M
	b = m.StepsLeft
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if kk&64 != 0 {
		goto ae
	}
	wv = *(*int32)(unsafe.Add(a, uint32(S)))
	kl = wv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kl
	if kl != 0 {
		goto ae
	}
	if kk&128 == 0 {
		goto e2
	}
	m.StepsLeft = b - 1
	Fn7239(m, S)
	a = m.M
	b = m.StepsLeft
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 0
	m.StepsLeft = b - 1
	A = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(A))) = 644245094401
	km = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+27)) = uint8(km)
	wy = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(A)+23)) = wy
	yV = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = yV
	lp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = lp
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = lp
	m.StepsLeft = b - 1
	wz = Fn3541(m, g, A, c+560, 513, km, c+24)
	a = m.M
	b = m.StepsLeft
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if kn&64 != 0 {
		goto af
	}
	wB = *(*int32)(unsafe.Add(a, uint32(A)))
	ko = wB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ko
	if ko != 0 {
		goto af
	}
	if kn&128 == 0 {
		goto e3
	}
	m.StepsLeft = b - 1
	Fn7239(m, A)
	a = m.M
	b = m.StepsLeft
af:
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 0
	m.StepsLeft = b - 1
	h = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	kp = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+34)) = uint8(kp)
	wE = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(wE)
	yW = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = yW
	yX = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = yX
	lq = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = lq
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = lq
	m.StepsLeft = b - 1
	wF = Fn3541(m, g, h, c+536, 513, kp, c+16)
	a = m.M
	b = m.StepsLeft
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if kq&64 != 0 {
		goto ag
	}
	wH = *(*int32)(unsafe.Add(a, uint32(h)))
	kr = wH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kr
	if kr != 0 {
		goto ag
	}
	if kq&128 == 0 {
		goto e4
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 0
	m.StepsLeft = b - 1
	B = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(B))) = 644245094401
	ks = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+32)) = uint8(ks)
	yY = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = yY
	yZ = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = yZ
	lr = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = lr
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = lr
	m.StepsLeft = b - 1
	wK = Fn3541(m, g, B, c+512, 513, ks, c+8)
	a = m.M
	b = m.StepsLeft
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if kt&64 != 0 {
		goto ah
	}
	wM = *(*int32)(unsafe.Add(a, uint32(B)))
	ku = wM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ku
	if ku != 0 {
		goto ah
	}
	if kt&128 == 0 {
		goto e5
	}
	m.StepsLeft = b - 1
	Fn7239(m, B)
	a = m.M
	b = m.StepsLeft
ah:
	kv = g + 40
	ez = 8446894
	eA = 8
	kw = 0
	T = 5381
	C = kw
	b5 = kw
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = eA + b5
	if uint32(kx) < 8 {
		goto e7
	}
	ai = 33
	wO = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))))
	wP = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[22]))))
	wQ = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[23]))))
	wR = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[24]))))
	wS = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[25]))))
	wT = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[26]))))
	wU = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[27]))))
	wV = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[28]))))
	T = (((((((T*ai+wO)*ai+wP)*ai+wQ)*ai+wR)*ai+wS)*ai+wT)*ai+wU)*ai + wV
	C = C + 8
	b5 = b5 + -8
	goto e6
eL:
	bu = eq - b3
	switch jI {
	default:
		ex = R
	case 1:
		goto e8
	case 2:
		jN = R
		ew = bu
		goto bA
	case 3:
		goto e9
	case 4:
		jL = R
		eu = bu
		goto bB
	case 5:
		goto fa
	case 6:
		jJ = R
		es = bu
		goto bC
	case 7:
		goto fb
	}
fc:
	jQ = *(*int32)(unsafe.Add(a, uint32(jG)+16))
	vs = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	jR = jQ + (vs|ex)<<2
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	if jS != -1 {
		goto fe
	}
	jT = 0
ff:
	goto eU
bD:
	vr = int32(*(*int8)(unsafe.Add(a, uint32(jP))))
	ex = jO*33 + vr
	goto fc
bA:
	vq = int32(*(*int8)(unsafe.Add(a, uint32(ew))))
	jO = jN*33 + vq
	jP = ew + 1
	goto bD
bE:
	vp = int32(*(*int8)(unsafe.Add(a, uint32(ev))))
	jN = jM*33 + vp
	ew = ev + 1
	goto bA
bB:
	vo = int32(*(*int8)(unsafe.Add(a, uint32(eu))))
	jM = jL*33 + vo
	ev = eu + 1
	goto bE
bF:
	vn = int32(*(*int8)(unsafe.Add(a, uint32(et))))
	jL = jK*33 + vn
	eu = et + 1
	goto bB
bC:
	vm = int32(*(*int8)(unsafe.Add(a, uint32(es))))
	jK = jJ*33 + vm
	et = es + 1
	goto bF
fb:
	vl = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[21]))))
	jJ = R*33 + vl
	es = eq - b3 + 1
	goto bC
e8:
	jO = R
	jP = bu
	goto bD
e9:
	jM = R
	ev = bu
	goto bE
fa:
	jK = R
	et = bu
	goto bF
fe:
	cl = jQ + jS
	vt = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	if vt != ex|-2147483648 {
		goto ai
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	if ey == 0 {
		goto ai
	}
	vu = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	if vu != er {
		goto ai
	}
	m.StepsLeft = b - 1
	vv = Fn7207(m, ey+16, eq, er)
	a = m.M
	b = m.StepsLeft
	if vv == 0 {
		jT = cl
		goto ff
	}
ai:
	jR = cl + 12
	goto fd
eV:
	jZ = 6
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn5416(m, bw)
	a = m.M
	b = m.StepsLeft
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	goto Z
eY:
	m.StepsLeft = b - 1
	Fn5416(m, bx)
	a = m.M
	b = m.StepsLeft
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	goto aa
eZ:
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	goto ab
e0:
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
	goto ac
e1:
	m.StepsLeft = b - 1
	Fn5416(m, z)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	goto ad
e2:
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	goto ae
e3:
	m.StepsLeft = b - 1
	Fn5416(m, A)
	a = m.M
	b = m.StepsLeft
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	goto af
e4:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	goto ag
e5:
	m.StepsLeft = b - 1
	Fn5416(m, B)
	a = m.M
	b = m.StepsLeft
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	goto ah
fg:
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = 0
	w7 = *(*int32)(unsafe.Add(a, _consts[20]))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+312))
	kL = 2
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	m.StepsLeft = b - 1
	bA = Fn222(m, kJ+32, w8, kL, base.B2i32(w9 != kL), kK, kK)
	a = m.M
	b = m.StepsLeft
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, _consts[20]))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+348))
	*(*int32)(unsafe.Add(a, uint32(bA)+40)) = kN
	xb = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	if xb&64 != 0 {
		goto fh
	}
	kO = 262
fi:
	*(*int32)(unsafe.Add(a, uint32(bA)+48)) = kO
	xc = *(*int32)(unsafe.Add(a, uint32(kM)+316))
	*(*int32)(unsafe.Add(a, uint32(bA)+32)) = xc
	m.StepsLeft = b - 1
	b6 = Fn5420(m, 120)
	a = m.M
	b = m.StepsLeft
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(b6))) = 644245094401
	base.MemoryCopy(m, b6+16, int32(8563572), int32(97))
	kP = 0
	*(*uint8)(unsafe.Add(a, uint32(b6)+113)) = uint8(kP)
	*(*int32)(unsafe.Add(a, uint32(bA)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(bA)+64)) = b6
	xe = *(*int32)(unsafe.Add(a, _consts[20]))
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+108))
	*(*int32)(unsafe.Add(a, uint32(bA)+56)) = xf
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = 166
	*(*int32)(unsafe.Add(a, _consts[148])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = 167
	kQ = 11165352
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = kQ
	base.MemoryCopy(m, kQ, int32(10147600), int32(100))
	*(*int32)(unsafe.Add(a, _consts[149])) = 168
	*(*int32)(unsafe.Add(a, _consts[150])) = 169
	*(*int32)(unsafe.Add(a, _consts[151])) = 170
	*(*int32)(unsafe.Add(a, _consts[152])) = 32
	*(*int32)(unsafe.Add(a, _consts[153])) = 171
	*(*int32)(unsafe.Add(a, _consts[154])) = 172
	*(*int32)(unsafe.Add(a, _consts[155])) = 173
	*(*int32)(unsafe.Add(a, _consts[156])) = 174
	*(*int32)(unsafe.Add(a, _consts[157])) = 175
	*(*int32)(unsafe.Add(a, _consts[158])) = 176
	xg = *(*int32)(unsafe.Add(a, _consts[159]))
	base.MemoryFill(m, c+680, kP, int32(328))
	xh = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	xi = m.T0[xh].(func(*base.Module, int32, int32, int32) int32)(m, 8439436, 9, 1)
	a = m.M
	b = m.StepsLeft
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	xk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = xk
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = xi
	m.StepsLeft = b - 1
	kR = Fn3526(m, c+680, xg, 8192)
	a = m.M
	b = m.StepsLeft
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = kR
	xm = 0
	base.MemoryFill(m, c+680, xm, int32(328))
	xn = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	xo = m.T0[xn].(func(*base.Module, int32, int32, int32) int32)(m, 8439281, 15, 1)
	a = m.M
	b = m.StepsLeft
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
	xq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = xq
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = xo
	m.StepsLeft = b - 1
	xr = Fn3526(m, c+680, kR, 8192)
	a = m.M
	b = m.StepsLeft
	xs = m.ExcPending
	if xs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = xr
	xt = 0
	xu = *(*int32)(unsafe.Add(a, _consts[160]))
	base.MemoryFill(m, c+680, xt, int32(328))
	xv = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	xw = m.T0[xv].(func(*base.Module, int32, int32, int32) int32)(m, 8439511, 14, 1)
	a = m.M
	b = m.StepsLeft
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	xy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = xy
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = xw
	m.StepsLeft = b - 1
	xz = Fn3526(m, c+680, xu, 8192)
	a = m.M
	b = m.StepsLeft
	xA = m.ExcPending
	if xA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[162])) = xz
	xB = 0
	xC = *(*int32)(unsafe.Add(a, _consts[163]))
	base.MemoryFill(m, c+680, xB, int32(328))
	xD = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	xE = m.T0[xD].(func(*base.Module, int32, int32, int32) int32)(m, 8452154, 13, 1)
	a = m.M
	b = m.StepsLeft
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	xG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = xG
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = xE
	m.StepsLeft = b - 1
	kS = Fn3526(m, c+680, xC, 8192)
	a = m.M
	b = m.StepsLeft
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = kS
	xI = 0
	base.MemoryFill(m, c+680, xI, int32(328))
	xJ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	xK = m.T0[xJ].(func(*base.Module, int32, int32, int32) int32)(m, 8452168, 28, 1)
	a = m.M
	b = m.StepsLeft
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	xM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = xM
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = xK
	m.StepsLeft = b - 1
	xN = Fn3526(m, c+680, kS, 8192)
	a = m.M
	b = m.StepsLeft
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = xN
	xP = 0
	xQ = *(*int32)(unsafe.Add(a, _consts[164]))
	base.MemoryFill(m, c+680, xP, int32(328))
	xR = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	xS = m.T0[xR].(func(*base.Module, int32, int32, int32) int32)(m, 8451823, 29, 1)
	a = m.M
	b = m.StepsLeft
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	xU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = xU
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = xS
	m.StepsLeft = b - 1
	xV = Fn3526(m, c+680, xQ, 8192)
	a = m.M
	b = m.StepsLeft
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = xV
	xX = 0
	xY = *(*int32)(unsafe.Add(a, _consts[164]))
	base.MemoryFill(m, c+680, xX, int32(328))
	xZ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	x0 = m.T0[xZ].(func(*base.Module, int32, int32, int32) int32)(m, 8452100, 28, 1)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	x2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = x2
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = x0
	m.StepsLeft = b - 1
	x3 = Fn3526(m, c+680, xY, 8192)
	a = m.M
	b = m.StepsLeft
	x4 = m.ExcPending
	if x4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = x3
	x5 = 0
	x6 = *(*int32)(unsafe.Add(a, _consts[164]))
	base.MemoryFill(m, c+680, x5, int32(328))
	x7 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	x8 = m.T0[x7].(func(*base.Module, int32, int32, int32) int32)(m, 8452028, 36, 1)
	a = m.M
	b = m.StepsLeft
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	ya = 0
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = ya
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = x8
	m.StepsLeft = b - 1
	yb = Fn3526(m, c+680, x6, 8192)
	a = m.M
	b = m.StepsLeft
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = yb
	yd = 0
	ye = *(*int32)(unsafe.Add(a, _consts[164]))
	base.MemoryFill(m, c+680, yd, int32(328))
	yf = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	yg = m.T0[yf].(func(*base.Module, int32, int32, int32) int32)(m, 8452065, 34, 1)
	a = m.M
	b = m.StepsLeft
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	yi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = yi
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = yg
	m.StepsLeft = b - 1
	yj = Fn3526(m, c+680, ye, 8192)
	a = m.M
	b = m.StepsLeft
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = yj
	m.G0 = c + 1008
	m.StepsLeft = b
	return
e7:
	bz = ez - b5
	switch kx {
	default:
		eG = T
	case 1:
		goto fj
	case 2:
		kC = T
		eF = bz
		goto bG
	case 3:
		goto fk
	case 4:
		kA = T
		eD = bz
		goto bH
	case 5:
		goto fl
	case 6:
		ky = T
		eB = bz
		goto bI
	case 7:
		goto fm
	}
fn:
	kF = *(*int32)(unsafe.Add(a, uint32(kv)+16))
	w3 = *(*int32)(unsafe.Add(a, uint32(kv)+12))
	kG = kF + (w3|eG)<<2
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	if kH != -1 {
		goto fp
	}
	kI = 0
fq:
	goto fg
bJ:
	w2 = int32(*(*int8)(unsafe.Add(a, uint32(kE))))
	eG = kD*33 + w2
	goto fn
bG:
	w1 = int32(*(*int8)(unsafe.Add(a, uint32(eF))))
	kD = kC*33 + w1
	kE = eF + 1
	goto bJ
bK:
	w0 = int32(*(*int8)(unsafe.Add(a, uint32(eE))))
	kC = kB*33 + w0
	eF = eE + 1
	goto bG
bH:
	wZ = int32(*(*int8)(unsafe.Add(a, uint32(eD))))
	kB = kA*33 + wZ
	eE = eD + 1
	goto bK
bL:
	wY = int32(*(*int8)(unsafe.Add(a, uint32(eC))))
	kA = kz*33 + wY
	eD = eC + 1
	goto bH
bI:
	wX = int32(*(*int8)(unsafe.Add(a, uint32(eB))))
	kz = ky*33 + wX
	eC = eB + 1
	goto bL
fm:
	wW = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))))
	ky = T*33 + wW
	eB = ez - b5 + 1
	goto bI
fj:
	kD = T
	kE = bz
	goto bJ
fk:
	kB = T
	eE = bz
	goto bK
fl:
	kz = T
	eC = bz
	goto bL
fp:
	cm = kF + kH
	w4 = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if w4 != eG|-2147483648 {
		goto aj
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if eH == 0 {
		goto aj
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	if w5 != eA {
		goto aj
	}
	m.StepsLeft = b - 1
	w6 = Fn7207(m, eH+16, ez, eA)
	a = m.M
	b = m.StepsLeft
	if w6 == 0 {
		kI = cm
		goto fq
	}
aj:
	kG = cm + 12
	goto fo
fh:
	kO = 6
	goto fi
}
func Fn4949(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ky, c, kz, kA, E, F, w, kB, q, bq, br, kC, kD, kE, au, kF int32
	var kG, kH, kI, kJ, bs, kK, bt, kL, kM, kN, bu, kO, bv, eD, kP, eE int32
	var kQ, W, eF, kR, kS, kT, kU, eG, eH, kV, kW, kX, bw, kY, kZ, k0 int32
	var k1, k2, k3, k4, k5, e, k6, bx, by, k7, eI, bz, bA, bB, eJ, eK int32
	var eL, eM, eN, bC, eO, eP, bD, k8, eQ, k9, la, bE, eR, lb, lc, bF int32
	var bG, ld, eS, bH, eT, av, aw, le, eU, lf, lg, eV, bI, eW, bJ, eX int32
	var lh, ax, li, ay, lj, eY, lk, ll, lm, ln, lo, lp, eZ, lq, lr, ls int32
	var bK, lt, lu, lv, lw, e0, lx, e1, bL, ly, lz, lA, lB, lC, e2, lD int32
	var e3, lE, e4, lF, i, lG, lH, lI, lJ, e5, e6, lK, lL, lM, lN, e7 int32
	var lO, lP, lQ, bM, lR, bN, lS, lT, lU, bO, lV, bP, e8, lW, e9, lX int32
	var X, fa, lY, lZ, fb, l1, l2, fc, l3, l4, l5, fd, l6, l7, l8, fe int32
	var l9, ma, mb, bQ, mc, md, me, mf, ff, Y, o, fg, fh, fi, bR, mg int32
	var fj, mh, mi, mj, mk, ml, fk, mm, mn, fl, mo, mp, bS, mq, az, aA int32
	var fm, fn, fo, mr, ms, fp, mt, mu, aB, mv, fq, mw, mx, my, bT, mz int32
	var mA, fr, mB, bU, bV, mC, mD, fs, mE, mF, aC, ft, mG, mH, aD, bW int32
	var aE, fu, fv, fw, bX, bY, fx, mI, fy, bZ, mJ, mK, fz, mL, mM, aF int32
	var mN, mO, fA, j, mP, mQ, mR, fB, fC, mS, b0, b1, mT, fD, mU, fE int32
	var mV, fF, mW, mX, mY, mZ, b2, m0, fG, m1, m2, m3, m4, m5, m6, fH int32
	var fI, m7, m8, m9, na, nb, fJ, fK, fL, nc, nd, ne, b3, nf, ng, nh int32
	var fM, ni, nj, nk, nl, nm, nn, no, aG, np, nq, nr, ns, b4, nt, nu int32
	var nv, nw, nx, fN, ny, fO, nz, fP, fQ, nA, nB, nC, nD, nE, nF, b5 int32
	var nG, nH, nI, nJ, nK, b6, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU int32
	var nV, nW, b7, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, b8, n8 int32
	var n9, oa, ob, oc, od, oe, of, og, fR, oh, fS, oi, fT, oj, ok, ol int32
	var om, on, oo, op, oq, b9, or, os, ot, ca, aH, ou, aI, Z, fU, fV int32
	var cb, aa, ov, ow, fW, ox, oy, fX, fY, fZ, oz, oA, f0, oB, k, f1 int32
	var f2, cc, cd, aJ, oC, aK, f3, oD, oE, f4, f5, f6, aL, f7, oF, oG int32
	var oH, oI, f8, f9, oJ, oK, oL, oM, oN, oO, aM, ga, G, oP, ce, oQ int32
	var cf, oR, oS, oT, cg, oU, ch, gb, oV, gc, oW, ab, gd, oX, oY, oZ int32
	var ge, o0, o1, o2, o3, gf, aN, gg, gh, o4, o5, gi, o6, gj, o7, o8 int32
	var o9, pa, pb, ci, pc, pd, pe, ac, pf, gk, gl, gm, gn, pg, ph, pi int32
	var gp, pj, pk, gq, pl, pm, pn, po, pp, gr, gs, pq, pr, gt, ps, pt int32
	var pu, pv, pw, cj, px, py, pz, gu, pA, pB, gv, pC, pD, aO, gw, ad int32
	var aP, ck, cl, gx, cm, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO int32
	var gy, pP, gz, pQ, gA, pR, pS, cn, co, gB, pT, pU, gC, pV, gD, pW int32
	var gE, pX, pY, pZ, H, p0, p1, p2, gF, gG, p3, gH, cp, cq, cr, t int32
	var gI, gJ, p4, gK, p5, aQ, cs, ct, p6, aR, gL, cu, cv, p7, I, p8 int32
	var p9, qa, cw, aS, qb, aT, qc, gM, cx, qd, qe, gN, qf, qg, gO, cy int32
	var qh, cz, qi, qj, qk, gP, ql, gQ, qm, qn, cA, qo, qp, l, s, qq int32
	var cB, qr, cC, aU, cD, aV, qs, aW, gR, qt, qu, qv, gS, qw, qx, qy int32
	var gT, qz, qA, qB, qC, qD, gU, aX, qE, gV, qF, qG, qH, gW, qI, qJ int32
	var qK, qL, gX, qM, gY, qN, qO, qP, cE, gZ, g0, g1, qQ, aY, cF, qR int32
	var g2, qS, aZ, qT, qU, g3, qV, g4, qW, g5, qX, qY, qZ, g6, q0, q1 int32
	var q2, q3, q4, q5, q6, q7, g7, q8, g8, q9, g9, ra, rb, ha, rc, rd int32
	var re, rf, hb, rg, hc, rh, hd, ri, rj, he, rk, rl, rm, hf, rn, ro int32
	var rp, cG, rq, hg, hh, rr, rs, rt, hi, ru, hj, rv, rw, rx, cH, ry int32
	var hk, hl, rz, hm, rA, hn, rB, ho, rC, rD, rE, rF, rG, rH, rI, rJ int32
	var rK, rL, rM, rN, rO, rP, hp, rQ, g, rR, hq, hr, rS, rT, cI, cJ int32
	var rU, hs, cK, ht, a0, a1, rV, hu, rW, rX, hv, cL, hw, cM, hx, rY int32
	var hy, rZ, r0, r1, r2, hz, r3, r4, ae, hA, r5, x, r6, r7, r8, r9 int32
	var hB, sa, hC, cN, cO, cP, sb, cQ, sc, sd, hD, se, y, sf, cR, hE int32
	var cS, cT, cU, sg, sh, hF, hG, hH, cV, si, sj, cW, sk, sl, sm, sn int32
	var so, sp, sq, sr, cX, cY, cZ, c0, c1, hI, a2, ss, st, r, hJ, su int32
	var hK, n, J, af, sv, sw, sx, sy, sz, sA, sB, sC, ag, sD, sE, sF int32
	var sG, sH, p, c2, sI, sJ, sK, z, sL, c3, hL, sM, sN, c4, c5, sO int32
	var hM, c6, hN, a3, a4, sP, hO, sQ, sR, hP, c7, hQ, c8, c9, da, db int32
	var sS, hR, dc, dd, de, hS, hT, hU, hV, hW, df, sT, sU, hX, sV, sW int32
	var sX, hY, hZ, dg, sY, sZ, s0, s1, s2, s3, s4, h0, s5, s6, s7, s8 int32
	var s9, h1, ta, h2, dh, di, tb, tc, dj, dk, K, td, h3, te, tf, tg int32
	var h4, th, ti, h5, h6, tj, h7, tk, h8, tl, h9, tm, h, dl, tn, dm int32
	var to, tp, tq, tr, dn, do, ts, ia, tt, tu, tv, tw, tx, ib, ty, tz int32
	var tA, tB, tC, tD, tE, tF, ic, a5, tG, a6, L, id, tH, ie, tI, a7 int32
	var tJ, tK, ig, a8, dp, ih, tL, tM, tN, tO, dq, a9, tP, tQ, ah, tR int32
	var tS, dr, ii, ij, tT, ik, ds, dt, il, im, tU, in, io, ip, tV, iq int32
	var tW, tX, ir, tY, tZ, t0, is, N, it, iu, t1, iv, iw, du, dv, dw int32
	var ix, t2, ba, t3, iy, ai, t4, t5, dx, t6, iz, iA, t7, t8, t9, ua int32
	var bb, ub, iB, uc, ud, ue, uf, ug, uh, ui, uj, dy, uk, ul, iC, um int32
	var un, uo, dz, iD, iE, up, iF, dA, iG, uq, ur, us, ut, dB, uu, dC int32
	var uv, f, iH, O, iI, iJ, dD, iK, uw, iL, iM, aj, dE, dF, bc, iN int32
	var ak, ux, d, uy, uz, uA, uB, uC, uD, uE, uF, uG, iO, P, al, uH int32
	var uI, dG, iP, uJ, uK, dH, dI, uL, iQ, dJ, iR, bd, be, uM, iS, uN int32
	var uO, iT, dK, iU, dL, iV, iW, uP, uQ, uR, uS, uT, iX, uU, uV, dM int32
	var iY, iZ, uW, i0, i1, i2, uX, uY, uZ, u0, i3, bf, u1, dN, u2, i4 int32
	var u3, i5, dO, u4, am, u5, u6, i6, u7, u8, u9, va, vb, vc, vd, ve int32
	var vf, vg, vh, vi, vj, vk, dP, vl, vm, i7, vn, vo, vp, i8, vq, vr int32
	var i9, vs, vt, ja, vu, vv, jb, vw, vx, bg, vy, vz, A, vA, Q, jc int32
	var vB, vC, jd, vD, vE, vF, vG, je, vH, vI, dQ, jf, jg, vJ, vK, jh int32
	var vL, ji, an, vM, vN, dR, R, vO, vP, vQ, vR, jj, jk, vS, vT, vU int32
	var vV, vW, jl, vX, jm, vY, vZ, v0, jn, jo, jp, dS, dT, v1, dU, v2 int32
	var u, v3, v4, jq, jr, js, jt, dV, dW, dX, v5, v6, ju, jv, jw, dY int32
	var v7, v8, v9, wa, wb, jx, wc, jy, wd, jz, we, wf, wg, dZ, jA, jB int32
	var d0, d1, d2, wh, wi, jC, jD, jE, d3, wj, jF, jG, jH, d4, d5, d6 int32
	var wk, wl, jI, jJ, jK, d7, wm, jL, wn, d8, d9, ea, eb, wo, bh, wp int32
	var jM, wq, jN, ec, ed, ee, wr, ef, ws, wt, wu, jO, jP, wv, ww, wx int32
	var wy, wz, wA, ao, wB, B, wC, bi, wD, jQ, wE, wF, eg, jR, wG, bj int32
	var jS, jT, wH, wI, wJ, wK, wL, wM, wN, wO, ap, C, jU, wP, wQ, jV int32
	var wR, eh, jW, ei, jX, wS, ej, ek, wT, wU, wV, wW, wX, wY, wZ, S int32
	var el, em, en, jY, w0, w1, jZ, w2, j0, w3, j1, w4, w5, bk, w6, bl int32
	var eo, j2, w7, w8, w9, T, ep, j3, xa, eq, xb, xc, aq, ar, bm, j4 int32
	var bn, er, j5, es, xd, xe, j6, xf, j7, xg, j8, xh, xi, bo, xj, xk int32
	var xl, xm, j9, ka, et, kb, xn, v, xo, xp, xq, xr, xs, xt, kc, kd int32
	var xu, eu, ev, xv, ew, ex, ey, ke, kf, kg, kh, ki, ez, xw, xx, xy int32
	var xz, kj, xA, xB, xC, xD, kk, xE, xF, xG, xH, xI, xJ, xK, kl, xL int32
	var xM, xN, km, xO, xP, xQ, xR, xS, xT, xU, bp, xV, xW, xX, xY, xZ int32
	var x0, x1, x2, x3, x4, x5, kn, ko, x6, x7, eA, x8, x9, ya, yb, kp int32
	var yc, kq, yd, kr, ye, yf, yg, yh, yi, ks, U, V, D, kt, ku, yj int32
	var yk, kv, yl, ym, yn, yo, yp, yq int32
	var yr, ys, kw, as, eB, yt, yu, at, eC, yv, yw, kx int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lb, l1, mh, mn, mr, mt, nB, nE, nS, nV, om, op, oF, oL, po, pv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pA, qc, q2, q5, ro, rS, rZ, sM, s3, uB, uJ, vZ, wU, xO, xS, x3
	_ = yf
	ky = m.G0
	c = ky - 608
	m.G0 = c
	if l0 == 0 {
		goto n
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[170])) = kz
	kA = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if kA&1 == 0 {
		goto H
	}
	E = 1
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if F == 70 {
		w = E
		goto f
	}
	if F == 132 {
		w = E
		goto f
	}
	if F == 138 {
		w = E
		goto f
	}
	if F == 279 {
		w = E
		goto f
	}
	if F == 539 {
		w = E
		goto f
	}
	if F == 776 {
		w = E
		goto f
	}
	w = 0
f:
	if w != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4959(m, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
H:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch q + -262 {
	case 0:
		goto aQ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 18:
		goto o
	case 14:
		goto aR
	case 15:
		goto aS
	case 16:
		goto aT
	case 17:
		goto aU
	case 19:
		goto aV
	case 20:
		goto aW
	case 21:
		goto aX
	case 22:
		goto aY
	case 23, 24:
		goto aZ
	default:
	}
	switch q + -532 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	case 3, 5, 8, 9, 11, 12:
		goto o
	case 4:
		goto a3
	case 6:
		goto a4
	case 7:
		goto a5
	case 10:
		goto a6
	case 13:
		goto a7
	default:
	}
	switch q + -68 {
	case 0, 2:
		goto a8
	case 1:
		goto o
	case 3:
		goto a9
	default:
	}
	switch q + -772 {
	case 0:
		goto ba
	case 1, 3:
		goto o
	case 2:
		goto bb
	case 4:
		goto bc
	default:
	}
	switch q + -1024 {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	default:
	}
	switch q + -132 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	switch q + -139 {
	case 0:
		goto bi
	default:
	case 4:
		goto bj
	}
o:
	m.StepsLeft = b - 1
	Fn4960(m, c+584, l0)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4987(m, c+584)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
b:
	yi = *(*int32)(unsafe.Add(a, _consts[172]))
	ks = yi
bk:
	if ks == 0 {
		goto n
	}
	U = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if V == 70 {
		D = U
		goto g
	}
	if V == 132 {
		D = U
		goto g
	}
	if V == 138 {
		D = U
		goto g
	}
	if V == 279 {
		D = U
		goto g
	}
	if V == 539 {
		D = U
		goto g
	}
	if V == 776 {
		D = U
		goto g
	}
	D = 0
g:
	if D != 0 {
		goto n
	}
	kt = *(*int32)(unsafe.Add(a, _consts[173]))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+60))
	if ku == 0 {
		goto bl
	}
	yj = *(*int32)(unsafe.Add(a, uint32(kt)+64))
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(yj+ku*28+-4))))
	if yk == 105 {
		goto n
	}
bl:
	m.StepsLeft = b - 1
	kv = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	yl = m.ExcPending
	if yl != 0 {
		goto a
	}
	ym = 105
	*(*uint8)(unsafe.Add(a, uint32(kv)+24)) = uint8(ym)
	yn = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(kv)+16)) = yn
n:
	m.G0 = c + 608
	m.StepsLeft = b
	return
I:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8420733, 0)
	a = m.M
	b = m.StepsLeft
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8404718, 0)
	a = m.M
	b = m.StepsLeft
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8391812, 0)
	a = m.M
	b = m.StepsLeft
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	wC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = b - 1
	bi = Fn5419(m, 4, wC, 0)
	a = m.M
	b = m.StepsLeft
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, _consts[174]))
	wE = *(*int32)(unsafe.Add(a, _consts[175]))
	wF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if wF != 0 {
		goto bn
	}
	if ao == 0 {
		goto bm
	}
bn:
	eg = *(*int32)(unsafe.Add(a, _consts[176]))
	if eg == 0 {
		goto t
	}
	jR = *(*int32)(unsafe.Add(a, uint32(eg)+20))
	wG = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	bj = jR*24 + wG + -16
	jS = jR + 1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = jS + -1
	if jT == 0 {
		goto t
	}
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if wH == 0 {
		bj = bj + -24
		jS = jT
		goto bo
	}
	wI = *(*int32)(unsafe.Add(a, uint32(bj+-8)))
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)+4))
	wK = *(*int32)(unsafe.Add(a, _consts[173]))
	wL = *(*int32)(unsafe.Add(a, uint32(wK)+60))
	if wJ != wL {
		goto t
	}
	m.StepsLeft = b - 1
	wM = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	wO = 0
	*(*uint8)(unsafe.Add(a, uint32(wM)+24)) = uint8(wO)
t:
	ap = *(*int32)(unsafe.Add(a, _consts[173]))
	C = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	jU = C + 1
	*(*int32)(unsafe.Add(a, uint32(ap)+88)) = jU
	wP = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	wQ = *(*int32)(unsafe.Add(a, uint32(ap)+96))
	m.StepsLeft = b - 1
	jV = Fn5421(m, wQ, 16, jU, 0)
	a = m.M
	b = m.StepsLeft
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+96)) = jV
	eh = jV + C<<4
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = jW
	*(*int64)(unsafe.Add(a, uint32(eh)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(eh))) = wP
	if ao == jW {
		goto bp
	}
	ei = *(*int32)(unsafe.Add(a, _consts[173]))
	jX = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if jX&32768 != 0 {
		ej = ei
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = jX | 32768
	wS = *(*int32)(unsafe.Add(a, _consts[173]))
	ej = wS
bq:
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+44))
	*(*int32)(unsafe.Add(a, uint32(ej)+44)) = ek + 1
	*(*int32)(unsafe.Add(a, _consts[175])) = ek
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = C
	wT = 674
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(wT)
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = ek
	m.StepsLeft = b - 1
	wU = Fn92(m, 11252060, c+584)
	a = m.M
	b = m.StepsLeft
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
bp:
	*(*int32)(unsafe.Add(a, _consts[174])) = C
	m.StepsLeft = b - 1
	Fn4949(m, wB)
	a = m.M
	b = m.StepsLeft
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	wX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if wX == 0 {
		goto br
	}
	m.StepsLeft = b - 1
	wY = Fn4982(m, 0)
	a = m.M
	b = m.StepsLeft
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = wY
br:
	S = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(S) < uint32(el) {
		goto bs
	}
	em = 0
	en = bi
	jY = el
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(jY) <= uint32(em) {
		goto bu
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(en)))
	w1 = 28
	jZ = *(*int32)(unsafe.Add(a, _consts[173]))
	w2 = *(*int32)(unsafe.Add(a, uint32(jZ)+64))
	j0 = w2 + w0*w1
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+24)))
	if w3 == 42 {
		goto bv
	}
	j1 = 8
bw:
	w4 = *(*int32)(unsafe.Add(a, uint32(jZ)+60))
	*(*int32)(unsafe.Add(a, uint32(j0+j1))) = w4
	w5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	em = em + 1
	en = en + 4
	jY = w5
	goto bt
a4:
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jo = *(*int32)(unsafe.Add(a, _consts[172]))
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dS = 0
	dT = jn + 12
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(jn)+8))
	if uint32(v1) <= uint32(dS) {
		goto by
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	v2 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	u = *(*int32)(unsafe.Add(a, uint32(v2)+8))
	v3 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	v4 = int32(*(*uint16)(unsafe.Add(a, uint32(v3))))
	if v4 != 64 {
		goto bz
	}
	jq = dU + 12
	jr = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if jr != 5 {
		dZ = jr
		goto L
	}
	js = u + 16
	jt = 8420462
	if js != jt {
		goto bA
	}
	dY = 0
M:
	if dY != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn4930(m, c+584, jq, 0)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	if v8 != 4 {
		goto bC
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+584))
	jx = v9
bD:
	*(*int32)(unsafe.Add(a, _consts[172])) = jx
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+593)))
	if wc == 0 {
		goto h
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c)+584))
	wd = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = wd + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = jz
	if jz != 0 {
		goto h
	}
	we = *(*int32)(unsafe.Add(a, uint32(c)+584))
	m.StepsLeft = b - 1
	Fn5094(m, we)
	a = m.M
	b = m.StepsLeft
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
h:
	dS = dS + 1
	dT = dT + 4
	goto bx
a8:
	m.StepsLeft = b - 1
	vZ = Fn4946(m, 0, l0, 1)
	a = m.M
	b = m.StepsLeft
	v0 = m.ExcPending
	if v0 != 0 {
		goto a
	}
	goto b
bf:
	vx = 16
	bg = *(*int32)(unsafe.Add(a, _consts[177]))
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+19)))
	if vy&vx == 0 {
		goto bE
	}
	vz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	A = Fn4884(m, vz+8)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = Q
	jc = 6
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if vB&64 != 0 {
		jd = jc
		goto bF
	}
	vC = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = vC + 1
	jd = 262
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = jd
	m.StepsLeft = b - 1
	vD = Fn421(m, c+584)
	a = m.M
	b = m.StepsLeft
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = A
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if vF&64 != 0 {
		je = jc
		goto bG
	}
	vG = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = vG + 1
	je = 262
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = je
	m.StepsLeft = b - 1
	vH = Fn421(m, c+560)
	a = m.M
	b = m.StepsLeft
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(bg)+304))
	if jg == jf {
		goto bH
	}
	if dQ == 0 {
		goto bI
	}
bH:
	if jg != 0 {
		goto bJ
	}
	if dQ != 0 {
		goto bK
	}
bJ:
	m.StepsLeft = b - 1
	vJ = Fn431(m, 777, vD, vH, dQ)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = vJ
	jh = 0
	m.StepsLeft = b - 1
	Fn4930(m, c+536, c+512, jh)
	a = m.M
	b = m.StepsLeft
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ji == 0 {
		dR = jh
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(ji)+8))
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if vM&64 != 0 {
		dR = an
		goto N
	}
	vN = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = vN + 1
	dR = an
N:
	m.StepsLeft = b - 1
	R = Fn3554(m, bg, A, c+536, 1, dR)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	vP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = vP | 64
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+512))
	m.StepsLeft = b - 1
	Fn447(m, vQ)
	a = m.M
	b = m.StepsLeft
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jj == 0 {
		goto b
	}
	jk = 0
	m.StepsLeft = b - 1
	Fn4954(m, R+20, jj, jk, 16, jk)
	a = m.M
	b = m.StepsLeft
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	vT = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	vU = Fn217(m, vT, 8504483, 10, 0)
	a = m.M
	b = m.StepsLeft
	if vU == 0 {
		goto b
	}
	vV = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = vV | 2048
	goto b
bb:
	f = *(*int32)(unsafe.Add(a, _consts[177]))
	iH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if iH&268435456 != 0 {
		goto bL
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	iI = 36
	if O&iI == iI {
		goto bM
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uw = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	if iH&1 == 0 {
		iL = O
		goto bN
	}
	if O&32 != 0 {
		goto bO
	}
	if O&6 != 0 {
		goto bP
	}
	if O&64 != 0 {
		goto bQ
	}
	iL = O | 64
bN:
	iM = f + 84
	aj = iL
	dE = uw
	dF = iK + 12
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dE == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(dF)))
	iN = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	ux = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = b - 1
	d = Fn4884(m, ux+8)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = 0
	m.StepsLeft = b - 1
	uz = Fn5001(m, f, d, ak)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	uB = 144
	uC = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, _consts[178])) = d
	if ak != 0 {
		goto bS
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if uD&1 != 0 {
		goto bT
	}
	if aj&64 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8410397, 0)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	is = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, _consts[177]))
	it = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t1 = *(*int32)(unsafe.Add(a, uint32(is)+8))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	iw = 36
	du = t1
	dv = is + 12
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ix = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	t2 = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	m.StepsLeft = b - 1
	ba = Fn4884(m, t2+8)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	iy = 0
	if ix == iy {
		dx = iy
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if t4&64 != 0 {
		dx = ai
		goto O
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = t5 + 1
	dx = ai
O:
	kw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = kw
	if it == 0 {
		iA = 0
		eB = kw
		goto bV
	}
	m.StepsLeft = b - 1
	Fn4955(m, c+584, it)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = as
	iz = base.I32_wrap_i64(int64(uint64(as) >> 32))
	if iz&151552 != 0 {
		goto bW
	}
	iA = iz
	eB = as
bV:
	if base.B2i32(iv&iw != iw) == 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn4930(m, c+584, dw+12, 0)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	if t8 == 11 {
		goto P
	}
	if iA&33554431 == 0 {
		goto P
	}
	yt = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = yt
	m.StepsLeft = b - 1
	t9 = Fn5000(m, c+408, c+584)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	if t9 == 0 {
		goto bY
	}
P:
	yu = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = yu
	m.StepsLeft = b - 1
	bb = Fn3553(m, N, ba, c+584, iv, dx, c+376)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	if iu == 0 {
		goto Q
	}
	iB = 0
	m.StepsLeft = b - 1
	Fn4954(m, bb+20, iu, iB, 16, iB)
	a = m.M
	b = m.StepsLeft
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	ud = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	m.StepsLeft = b - 1
	ue = Fn217(m, ud, 8504483, 10, 0)
	a = m.M
	b = m.StepsLeft
	if ue == 0 {
		goto Q
	}
	uf = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = uf | 2048
	ug = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ug&-16781313 | 16777216
Q:
	du = du + -1
	dv = dv + 4
	goto bU
a5:
	h = *(*int32)(unsafe.Add(a, _consts[177]))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tn = *(*int32)(unsafe.Add(a, uint32(h)+288))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	to = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	tp = *(*int32)(unsafe.Add(a, uint32(h)+272))
	m.StepsLeft = b - 1
	tq = Fn5417(m, tn, (to+tp)<<3)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+288)) = tq
	dn = 0
	do = dm + 12
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ts = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	if uint32(ts) <= uint32(dn) {
		goto b0
	}
	ia = *(*int32)(unsafe.Add(a, uint32(do)))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if tt&1 != 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	tu = Fn4953(m, ia, 8487072)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	tw = *(*int32)(unsafe.Add(a, uint32(h)+288))
	tx = *(*int32)(unsafe.Add(a, uint32(h)+272))
	ib = 3
	*(*int32)(unsafe.Add(a, uint32(tw+tx<<(uint(ib)%32)))) = tu
	ty = *(*int32)(unsafe.Add(a, uint32(h)+288))
	tz = *(*int32)(unsafe.Add(a, uint32(h)+272))
	tA = *(*int32)(unsafe.Add(a, uint32(ty+tz<<(uint(ib)%32))))
	m.StepsLeft = b - 1
	tB = Fn5184(m, tA, 0)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	tD = *(*int32)(unsafe.Add(a, uint32(h)+288))
	tE = *(*int32)(unsafe.Add(a, uint32(h)+272))
	*(*int32)(unsafe.Add(a, uint32(tD+tE<<3)+4)) = tB
	tF = *(*int32)(unsafe.Add(a, uint32(h)+272))
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(h)+272)) = tF + ic
	dn = dn + ic
	do = do + 4
	goto bZ
a9:
	h9 = 0
	m.StepsLeft = b - 1
	Fn4948(m, h9, l0, h9)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	goto b
a7:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(ta)+8))
	dh = 0
	di = h1 + 12
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = *(*int32)(unsafe.Add(a, uint32(h1)+8))
	if uint32(tb) <= uint32(dh) {
		goto b
	}
	tc = *(*int32)(unsafe.Add(a, uint32(h2)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	K = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	td = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	h3 = Fn4998(m, h2+16, tc, K+16, td)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if tf&64 != 0 {
		goto R
	}
	tg = *(*int32)(unsafe.Add(a, uint32(K)))
	h4 = tg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = h4
	if h4 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn5416(m, K)
	a = m.M
	b = m.StepsLeft
	th = m.ExcPending
	if th != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = h3
	ti = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	if ti&64 != 0 {
		goto b3
	}
	h5 = 262
b4:
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = h5
	m.StepsLeft = b - 1
	h6 = Fn437(m, 143, dj)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if h7 != 0 {
		h8 = h7
		goto b5
	}
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(dj)+2)))
	h8 = tk
b5:
	*(*uint16)(unsafe.Add(a, uint32(h6)+2)) = uint16(h8)
	m.StepsLeft = b - 1
	Fn4997(m, h6)
	a = m.M
	b = m.StepsLeft
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	dh = dh + 1
	di = di + 4
	goto b2
bj:
	m.StepsLeft = b - 1
	Fn4997(m, l0)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	goto b
bi:
	cX = 0
	cY = cX
	cZ = l0 + 12
	c0 = cX
	c1 = cX
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(hI) <= uint32(cY) {
		goto b7
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if ss != 146 {
		goto b8
	}
	hY = c0
	hZ = a2
b9:
	cY = cY + 1
	cZ = cZ + 4
	c0 = hY
	c1 = hZ
	goto b6
a6:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r5 = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if r5 != 0 {
		goto ca
	}
	x = *(*int32)(unsafe.Add(a, _consts[180]))
	if x == 0 {
		goto S
	}
	if ae == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8419477, 0)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	rM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+8))
	rO = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if rO != 1 {
		goto cb
	}
	rP = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if rP&1 != 0 {
		goto cc
	}
cb:
	hp = *(*int32)(unsafe.Add(a, _consts[182]))
	rQ = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	m.StepsLeft = b - 1
	g = Fn4905(m, 10169984, 24, hp+16, rQ, 0)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, _consts[183]))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hr != 0 {
		cI = hr
		goto cd
	}
	m.StepsLeft = b - 1
	rS = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	rT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cI = rT
cd:
	cJ = *(*int32)(unsafe.Add(a, uint32(hq)+16))
	rU = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(cJ+(rU|cI)<<2)))
	if hs == -1 {
		goto T
	}
	cK = cJ + hs
	ht = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if ht == g {
		cM = cK
		goto U
	}
	a0 = cK
	a1 = ht
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rV = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if rV != cI {
		goto v
	}
	if a1 == 0 {
		goto v
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	rW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hu != rW {
		goto v
	}
	m.StepsLeft = b - 1
	rX = Fn7207(m, a1+16, g+16, hu)
	a = m.M
	b = m.StepsLeft
	if rX == 0 {
		cM = a0
		goto U
	}
v:
	hv = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if hv == -1 {
		goto T
	}
	cL = cJ + hv
	hw = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if hw != g {
		a0 = cL
		a1 = hw
		goto ce
	}
	cM = cL
U:
	hx = cM
cf:
	if hx != 0 {
		goto cg
	}
	rY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hy = 0
	m.StepsLeft = b - 1
	rZ = Fn238(m, g+16, rY, rN, hy, hy)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
cg:
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if r1&64 != 0 {
		goto b
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(g)))
	hz = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hz
	if hz != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	goto b
aX:
	m.StepsLeft = b - 1
	Fn4960(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	goto b
aQ:
	m.StepsLeft = b - 1
	Fn4994(m, l0)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	goto b
ch:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8489999, 0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8490035, 0)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5346(m, 64, 8523589, c)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8470958, 0)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8420714, 0)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	if q == 285 {
		goto cm
	}
	ho = 8477973
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ho
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8501682, c+112)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if q == 285 {
		goto co
	}
	hn = 8477973
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hn
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8417912, c+96)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	if q == 285 {
		goto cr
	}
	hm = 8477973
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hm
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8398026, c+16)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = j
	if j == 1 {
		goto cu
	}
	hk = 8435482
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hk
	if fB&65535 == 285 {
		goto cw
	}
	hl = 8477973
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hl
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8426933, c+80)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8420733, 0)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+584, p0)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4983(m, 70, c+584, 1)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, _consts[173]))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
	*(*int32)(unsafe.Add(a, uint32(gF)+44)) = gG + 1
	p3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(p3)
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = gG
	gH = 0
	cp = H + 12
	cq = gH
	cr = cp
	t = gH
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(gI) <= uint32(cq) {
		goto cA
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cr)))
	p4 = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	if p4 == 0 {
		cH = t
		goto w
	}
	gK = gJ + 8
	m.StepsLeft = b - 1
	Fn4931(m, gK)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	aQ = -1
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(gK)))
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if p6 != 64 {
		l = cs
		s = aQ
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+16)))
	switch aR + -4 {
	case 0, 2:
		goto cB
	default:
		l = cs
		s = aQ
	}
e:
	qq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = b - 1
	cB = Fn5419(m, 4, qq, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	cC = 0
	aU = cC
	cD = cC
	aV = cC
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(qs) <= uint32(cD) {
		goto cD
	}
	aW = *(*int32)(unsafe.Add(a, uint32(cp+aU)))
	gR = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+2)))
	if qt != 2 {
		goto cE
	}
	qu = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, _consts[170])) = qu
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8510912, 0)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
cE:
	if gR != 0 {
		goto cF
	}
	gS = 1
	if aV&gS == 0 {
		gZ = gS
		goto X
	}
	qw = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, _consts[170])) = qw
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8481469, 0)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(gv) < 2 {
		aO = 0
		goto cG
	}
	m.StepsLeft = b - 1
	pC = Fn5419(m, 4, gv+-1, 0)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	aO = pC
cG:
	gw = 0
	ad = gw
	aP = gw
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ck) <= uint32(ad) {
		goto cI
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0+12+aP)))
	gx = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if cm == 0 {
		goto cJ
	}
	if ad == 0 {
		goto cK
	}
	pE = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	*(*int32)(unsafe.Add(a, _consts[170])) = pE
	m.StepsLeft = b - 1
	Fn4959(m, 0)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
cK:
	m.StepsLeft = b - 1
	Fn4960(m, c+584, cm)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pH = Fn4984(m, 43, c+584, 0)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4949(m, gx)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad == pK+-1 {
		goto cL
	}
	pL = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, _consts[170])) = pL
	m.StepsLeft = b - 1
	pM = Fn4982(m, 0)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO+aP))) = pM
cL:
	pO = 28
	gy = *(*int32)(unsafe.Add(a, _consts[173]))
	pP = *(*int32)(unsafe.Add(a, uint32(gy)+64))
	gz = pP + pH*pO
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+24)))
	if pQ == 42 {
		goto cM
	}
	gA = 8
cN:
	pR = *(*int32)(unsafe.Add(a, uint32(gy)+60))
	*(*int32)(unsafe.Add(a, uint32(gz+gA))) = pR
cO:
	ad = ad + 1
	aP = aP + 4
	goto cH
be:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fU = 1
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if uint32(fV+-512) < 4 {
		cb = fU
		goto Y
	}
	if fV == 256 {
		cb = fU
		goto Y
	}
	cb = 0
Y:
	if cb == 0 {
		fY = 0
		goto Z
	}
	aa = Z
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ov = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if ov&65534 != 512 {
		goto cQ
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aa = ow
	goto cP
bd:
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4986(m, c+584, n3)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4987(m, c+584)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n6 = Fn4982(m, 0)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	b8 = 0
	m.StepsLeft = b - 1
	Fn4983(m, b8, b8, b8)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	n9 = *(*int32)(unsafe.Add(a, _consts[173]))
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+60))
	m.StepsLeft = b - 1
	Fn4949(m, n2)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, _consts[173]))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+60))
	m.StepsLeft = b - 1
	Fn4986(m, c+584, n1)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4987(m, c+584)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = 28
	fR = *(*int32)(unsafe.Add(a, _consts[173]))
	oh = *(*int32)(unsafe.Add(a, uint32(fR)+64))
	fS = oh + n6*og
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+24)))
	if oi == 42 {
		goto cR
	}
	fT = 8
cS:
	oj = *(*int32)(unsafe.Add(a, uint32(fR)+60))
	*(*int32)(unsafe.Add(a, uint32(fS+fT))) = oj
	m.StepsLeft = b - 1
	Fn4986(m, c+584, n0)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4959(m, 0)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	om = Fn4984(m, 44, c+584, oa)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, _consts[184]))
	op = 128
	oq = *(*int32)(unsafe.Add(a, _consts[185]))
	b9 = oo + oq*20
	or = *(*int32)(unsafe.Add(a, _consts[173]))
	os = *(*int32)(unsafe.Add(a, uint32(or)+60))
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = os
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = od
	ot = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	*(*int32)(unsafe.Add(a, _consts[185])) = ot
	m.StepsLeft = b - 1
	Fn94(m, 11252060)
	a = m.M
	b = m.StepsLeft
	goto b
a2:
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = 0
	m.StepsLeft = b - 1
	Fn4983(m, b6, b6, b6)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, _consts[173]))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+60))
	m.StepsLeft = b - 1
	Fn4949(m, nK)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, _consts[173]))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+60))
	m.StepsLeft = b - 1
	Fn4960(m, c+584, nJ)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nS = Fn4984(m, 44, c+584, nN)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, _consts[184]))
	nV = 128
	nW = *(*int32)(unsafe.Add(a, _consts[185]))
	b7 = nU + nW*20
	nX = *(*int32)(unsafe.Add(a, _consts[173]))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+60))
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = nY
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = nQ
	nZ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, _consts[185])) = nZ
	m.StepsLeft = b - 1
	Fn94(m, 11252060)
	a = m.M
	b = m.StepsLeft
	goto b
a1:
	np = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	nr = Fn4982(m, 0)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = b - 1
	Fn4983(m, b4, b4, b4)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, _consts[173]))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+60))
	m.StepsLeft = b - 1
	Fn4949(m, nq)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = 28
	fN = *(*int32)(unsafe.Add(a, _consts[173]))
	ny = *(*int32)(unsafe.Add(a, uint32(fN)+64))
	fO = ny + nr*nx
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+24)))
	if nz == 42 {
		goto cT
	}
	fP = 8
cU:
	fQ = *(*int32)(unsafe.Add(a, uint32(fN)+60))
	*(*int32)(unsafe.Add(a, uint32(fO+fP))) = fQ
	m.StepsLeft = b - 1
	Fn4960(m, c+584, np)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nB = Fn4984(m, 44, c+584, nv)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, _consts[184]))
	nE = 128
	nF = *(*int32)(unsafe.Add(a, _consts[185]))
	b5 = nD + nF*20
	nG = *(*int32)(unsafe.Add(a, _consts[173]))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+60))
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = nH
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = fQ
	nI = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	*(*int32)(unsafe.Add(a, _consts[185])) = nI
	m.StepsLeft = b - 1
	Fn94(m, 11252060)
	a = m.M
	b = m.StepsLeft
	goto b
aU:
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(nb)+8))
	fK = *(*int32)(unsafe.Add(a, _consts[176]))
	if fK != 0 {
		b3 = fK
		goto cV
	}
	m.StepsLeft = b - 1
	fL = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = fL
	m.StepsLeft = b - 1
	Fn5199(m, fL, 8, 2684, 0)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, _consts[176]))
	b3 = ne
cV:
	nf = *(*int32)(unsafe.Add(a, _consts[185]))
	ng = *(*int32)(unsafe.Add(a, _consts[173]))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 0
	m.StepsLeft = b - 1
	fM = Fn5225(m, b3, fJ, c+584)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if fM == 0 {
		goto cW
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+4)))
	if nj&128 == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	nk = Fn5420(m, 8)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	aG = nk
cY:
	*(*int32)(unsafe.Add(a, uint32(fM))) = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = nh
	*(*int32)(unsafe.Add(a, uint32(aG))) = nf
	goto b
aY:
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+584, m2)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, _consts[173]))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+60))
	m.StepsLeft = b - 1
	Fn4977(m, 0)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	fH = 0
	m.StepsLeft = b - 1
	fI = Fn4918(m, fH, 253, fH, c+584)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, _consts[173]))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+60))
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = m9 + (m5 ^ -1)
	na = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(fI)+16)) = na
	goto b
aZ:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF != 0 {
		goto cZ
	}
	j = 1
c0:
	mP = *(*int32)(unsafe.Add(a, _consts[185]))
	if mP == -1 {
		goto cq
	}
	m.StepsLeft = b - 1
	mQ = Fn4980(m, j, 0)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if mQ == 0 {
		goto ct
	}
	if fB&65535 != 286 {
		goto i
	}
	fC = *(*int32)(unsafe.Add(a, _consts[184]))
	mS = *(*int32)(unsafe.Add(a, _consts[185]))
	b0 = j
	b1 = mS
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 < 2 {
		goto c2
	}
	mT = *(*int32)(unsafe.Add(a, uint32(fC+b1*20)+12))
	b0 = b0 + -1
	b1 = mT
	goto c1
aW:
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+584, mJ)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	fz = 0
	m.StepsLeft = b - 1
	mL = Fn4918(m, fz, 136, c+584, fz)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(mL)+16)) = 0
	goto b
aT:
	mf = *(*int32)(unsafe.Add(a, _consts[173]))
	ff = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	Y = ff & 16781312
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto c3
	}
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = fg
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(fg)
aa:
	mk = *(*int32)(unsafe.Add(a, _consts[173]))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(mk)+5)))
	if ml&128 == 0 {
		goto d
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if fk == 8 {
		goto c4
	}
	if base.B2i32(Y == 4096)&base.B2i32(fk == 4) == 0 {
		goto d
	}
c4:
	mm = *(*int32)(unsafe.Add(a, _consts[186]))
	mn = 11252060
	fl = *(*int32)(unsafe.Add(a, _consts[186]))
	if 1 <= fl {
		goto c5
	}
	bS = 0
c6:
	if bS == 0 {
		goto d
	}
	mq = *(*int32)(unsafe.Add(a, _consts[187]))
	az = bS
	aA = mm + 1
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(az) < uint32(mq) {
		goto d
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	switch fm + -159 {
	case 0:
		fn = aA
		goto c8
	case 1, 2:
		goto c9
	case 3:
		goto da
	default:
	}
	if fm == 62 {
		goto d
	}
c9:
	if aA < 2 {
		goto d
	}
	fn = aA + -1
c8:
	az = az + -12
	aA = fn
	goto c7
aS:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4967(m, i)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lH != 512 {
		e5 = 0
		goto db
	}
	lI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	lJ = Fn5034(m, lI)
	a = m.M
	b = m.StepsLeft
	e5 = lJ
db:
	if e5 == 0 {
		goto dc
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e6 == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+584, e6)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if lL != 1 {
		goto ab
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+600)))
	if lM&255 == 6 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn5114(m, c+592)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
ab:
	e7 = 0
	m.StepsLeft = b - 1
	lO = Fn4918(m, e7, 74, c+584, e7)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(lO)+16)) = 2
	goto b
a0:
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(k5)+8))
	k6 = *(*int32)(unsafe.Add(a, _consts[20]))
	bx = *(*int32)(unsafe.Add(a, uint32(k6)+84))
	if e == bx {
		goto V
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if by != k7 {
		goto dd
	}
	eI = 16
	bz = 0
	if by == bz {
		bC = bz
		goto ac
	}
	bA = e + eI
	bB = bx + eI
	eJ = by
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eK != eL {
		goto df
	}
	eM = 1
	eN = eJ + -1
	if eN != 0 {
		bA = bA + eM
		bB = bB + eM
		eJ = eN
		goto de
	}
	bC = bz
ac:
	if bC == 0 {
		goto V
	}
dd:
	eO = *(*int32)(unsafe.Add(a, _consts[173]))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if eP != 0 {
		bE = eP
		goto dg
	}
	bD = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	if bD == 0 {
		goto dh
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = k8 | 16384
dh:
	m.StepsLeft = b - 1
	eQ = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	la = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(la)+72)) = eQ
	bE = eQ
dg:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eR != 0 {
		bF = eR
		goto di
	}
	m.StepsLeft = b - 1
	lb = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	lc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = lc
di:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	ld = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bG+(ld|bF)<<2)))
	if eS == -1 {
		goto ad
	}
	bH = bG + eS
	eT = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if eT == e {
		bJ = bH
		goto ae
	}
	av = bH
	aw = eT
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if le != bF {
		goto x
	}
	if aw == 0 {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eU != lf {
		goto x
	}
	m.StepsLeft = b - 1
	lg = Fn7207(m, aw+16, e+16, eU)
	a = m.M
	b = m.StepsLeft
	if lg == 0 {
		bJ = av
		goto ae
	}
x:
	eV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if eV == -1 {
		goto ad
	}
	bI = bG + eV
	eW = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if eW != e {
		av = bI
		aw = eW
		goto dj
	}
	bJ = bI
ae:
	eX = bJ
dk:
	if eX != 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn4931(m, l0+12)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax != 0 {
		goto dl
	}
	ay = 11252440
dm:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	if lj == 0 {
		goto dn
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ay)))
	lk = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = lk + 1
dn:
	m.StepsLeft = b - 1
	Fn4964(m, e, ay, 1)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	goto b
aR:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(au)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+584, kF)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if kH != 1 {
		goto af
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+600)))
	if kI&255 == 6 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn5114(m, c+592)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
af:
	bs = 0
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if kK != 256 {
		W = bs
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(au)+8))
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if kL != 64 {
		W = bs
		goto j
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	if kM != 6 {
		W = bs
		goto j
	}
	kN = 0
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	kO = *(*int32)(unsafe.Add(a, _consts[20]))
	bv = *(*int32)(unsafe.Add(a, uint32(kO)+84))
	if bu != bv {
		goto do
	}
	eF = 1
dp:
	if eF != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	kR = Fn4962(m, c+560, au, 0)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if kR != 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	kT = Fn4918(m, 0, 168, c+560, c+584)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, _consts[173]))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+52))
	*(*int32)(unsafe.Add(a, uint32(eG)+52)) = eH + 4
	*(*int32)(unsafe.Add(a, uint32(kT)+16)) = eH
	goto b
bg:
	bq = 0
	br = l0 + 12
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kC) <= uint32(bq) {
		goto b
	}
	kD = *(*int32)(unsafe.Add(a, uint32(br)))
	m.StepsLeft = b - 1
	Fn4949(m, kD)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	bq = bq + 1
	br = br + 4
	goto dr
j:
	eF = W
	goto dp
do:
	eD = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	kP = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if eD != kP {
		W = kN
		goto j
	}
	eE = 16
	m.StepsLeft = b - 1
	kQ = Fn7207(m, bu+eE, bv+eE, eD)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(kQ == 0)
	goto j
dq:
	m.StepsLeft = b - 1
	kV = Fn4918(m, c+560, 83, c+584, 0)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(kV)+16)) = 8
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if kX != 1 {
		goto ag
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+592))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+4)))
	if kY&64 != 0 {
		goto ag
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = kZ + 1
ag:
	m.StepsLeft = b - 1
	k0 = Fn416(m, c+584)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k2 = Fn427(m, 256, k0)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4963(m, k2, c+560)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto b
df:
	bC = eK - eL
	goto ac
ad:
	eX = 0
	goto dk
ds:
	lm = *(*int32)(unsafe.Add(a, _consts[173]))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	m.StepsLeft = b - 1
	lo = Fn5226(m, ln, e, 11252440)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[173]))
	lq = *(*int32)(unsafe.Add(a, uint32(eZ)+60))
	lr = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+16))
	m.StepsLeft = b - 1
	bK = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = 2251
	*(*uint16)(unsafe.Add(a, uint32(bK)+24)) = uint16(lu)
	m.StepsLeft = b - 1
	lv = Fn4965(m, e)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	e0 = lo - ls
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = e0
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = lv
	m.StepsLeft = b - 1
	Fn4960(m, c+584, ax)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	e1 = 0
	m.StepsLeft = b - 1
	bL = Fn4918(m, e1, 183, e1, c+584)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = 8
	*(*uint8)(unsafe.Add(a, uint32(bL)+25)) = uint8(lz)
	m.StepsLeft = b - 1
	lA = Fn4965(m, e)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = e0 | 1
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = lA
	lC = 28
	e2 = *(*int32)(unsafe.Add(a, _consts[173]))
	lD = *(*int32)(unsafe.Add(a, uint32(e2)+64))
	e3 = lD + lq*lC
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+24)))
	if lE == 42 {
		goto dt
	}
	e4 = 8
du:
	lF = *(*int32)(unsafe.Add(a, uint32(e2)+60))
	*(*int32)(unsafe.Add(a, uint32(e3+e4))) = lF
	goto b
dl:
	li = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if li != 64 {
		goto ds
	}
	ay = ax + 8
	goto dm
dt:
	e4 = 4
	goto du
dc:
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch lQ + -512 {
	case 0:
		goto dv
	case 1, 2:
		goto dw
	case 3:
		goto dx
	default:
	}
	bM = 0
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lR != 256 {
		X = bM
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	lS = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	if lS != 64 {
		X = bM
		goto k
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	if lT != 6 {
		X = bM
		goto k
	}
	lU = 0
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	lV = *(*int32)(unsafe.Add(a, _consts[20]))
	bP = *(*int32)(unsafe.Add(a, uint32(lV)+84))
	if bO != bP {
		goto dy
	}
	fa = 1
dz:
	if fa != 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	lY = Fn4962(m, c+584, i, 5)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if lY != 0 {
		goto dA
	}
	fb = 0
	m.StepsLeft = b - 1
	l1 = Fn4918(m, fb, 153, c+584, fb)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	goto b
dx:
	bQ = 0
	m.StepsLeft = b - 1
	mc = Fn4972(m, bQ, i, 5, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = 179
	*(*uint8)(unsafe.Add(a, uint32(mc)+24)) = uint8(me)
	goto b
dw:
	fe = 0
	m.StepsLeft = b - 1
	l9 = Fn4971(m, fe, i, 5, fe)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	mb = 76
	*(*uint8)(unsafe.Add(a, uint32(l9)+24)) = uint8(mb)
	goto b
dv:
	fd = 0
	m.StepsLeft = b - 1
	l6 = Fn4970(m, fd, i, 5, fd)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = 75
	*(*uint8)(unsafe.Add(a, uint32(l6)+24)) = uint8(l8)
	goto b
k:
	fa = X
	goto dz
dy:
	e8 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if e8 != lW {
		X = lU
		goto k
	}
	e9 = 16
	m.StepsLeft = b - 1
	lX = Fn7207(m, bO+e9, bP+e9, e8)
	a = m.M
	b = m.StepsLeft
	X = base.B2i32(lX == 0)
	goto k
dA:
	fc = 0
	m.StepsLeft = b - 1
	l3 = Fn4969(m, fc, i, 5, fc)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	l5 = 74
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(l5)
	goto b
c3:
	if Y != 4096 {
		goto ah
	}
	fh = 1
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(fi+-512) < 4 {
		bR = fh
		goto ai
	}
	if fi == 256 {
		bR = fh
		goto ai
	}
	bR = 0
ai:
	if bR == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn4974(m, o)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	fj = 1
	m.StepsLeft = b - 1
	mh = Fn4975(m, c+584, o, fj, fj)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto aa
ah:
	m.StepsLeft = b - 1
	Fn4960(m, c+584, o)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto aa
d:
	aB = *(*int32)(unsafe.Add(a, _consts[173]))
	if ff&16777216 != 0 {
		bT = aB
		goto aj
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+5)))
	if mv&32 == 0 {
		bT = aB
		goto aj
	}
	if o != 0 {
		goto dB
	}
	fq = 0
dC:
	mw = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	m.StepsLeft = b - 1
	Fn4917(m, fq, mw+-16, 0)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, _consts[173]))
	bT = my
aj:
	mz = *(*int32)(unsafe.Add(a, uint32(bT)+60))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if mA&6 != 0 {
		goto dD
	}
	fr = 0
dE:
	m.StepsLeft = b - 1
	Fn4977(m, fr)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if Y != 4096 {
		aC = 62
		goto y
	}
	bU = 111
	bV = *(*int32)(unsafe.Add(a, _consts[173]))
	mC = *(*int32)(unsafe.Add(a, uint32(bV)+60))
	if mz == mC {
		aC = bU
		goto y
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+5)))
	if mD&32 == 0 {
		aC = bU
		goto y
	}
	if o != 0 {
		goto dF
	}
	fs = 0
dG:
	mE = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	m.StepsLeft = b - 1
	Fn4917(m, fs, mE+-16, 0)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	aC = bU
y:
	ft = 0
	m.StepsLeft = b - 1
	mG = Fn4918(m, ft, aC, c+584, ft)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	if Y != 4096 {
		goto b
	}
	aD = 1
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(bW+-768) < 3 {
		aE = aD
		goto z
	}
	if bW == 516 {
		aE = aD
		goto z
	}
	if bW == 551 {
		aE = aD
		goto z
	}
	aE = 0
z:
	if aE != 0 {
		bZ = aD
		goto ak
	}
	fu = 2
	fv = 1
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(fw+-512) < 4 {
		bX = fv
		goto al
	}
	if fw == 256 {
		bX = fv
		goto al
	}
	bX = 0
al:
	if bX == 0 {
		bZ = fu
		goto ak
	}
	bY = o
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	switch fx + -512 {
	case 0, 1, 3:
		goto am
	case 2:
		goto an
	default:
	}
	switch fx + -768 {
	case 0, 2:
		goto am
	case 1:
		goto an
	default:
	}
	fy = 0
dI:
	if fy == 0 {
		goto b
	}
	bZ = fu
ak:
	*(*int32)(unsafe.Add(a, uint32(mG)+16)) = bZ
	goto b
c5:
	mo = *(*int32)(unsafe.Add(a, _consts[187]))
	mp = *(*int32)(unsafe.Add(a, _consts[188]))
	bS = mo + mp*(fl+-1)
	goto c6
da:
	if Y != 4096 {
		goto dJ
	}
	fo = c + 584
	m.StepsLeft = b - 1
	mr = Fn4918(m, fo, 140, fo, 0)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	goto d
dJ:
	fp = c + 584
	m.StepsLeft = b - 1
	mt = Fn4976(m, fp, 31, fp, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto d
dB:
	fq = c + 584
	goto dC
dD:
	fr = c + 584
	goto dE
dF:
	fs = c + 584
	goto dG
an:
	fy = 1
	goto dI
am:
	mI = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	bY = mI
	goto dH
cZ:
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if mN != 64 {
		goto cl
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if mO != 4 {
		goto W
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if fA <= 0 {
		goto W
	}
	j = fA
	goto c0
i:
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	b2 = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if mZ == 285 {
		goto dK
	}
	fG = -1
dL:
	*(*uint8)(unsafe.Add(a, uint32(b2)+24)) = uint8(fG)
	m1 = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = m1
	goto b
c2:
	fD = fC + b1*20
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+16)))
	if mU != 1 {
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if j != 1 {
		goto dM
	}
	if fE != -1 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565806, 0)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	goto i
dM:
	if fE != -1 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8566076, c+48)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	goto i
dN:
	fF = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fF
	m.StepsLeft = b - 1
	Fn5342(m, fF, 8534434, c+32)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	goto i
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j + 1
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8534523, c+64)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	goto i
dK:
	fG = -2
	goto dL
cX:
	m.StepsLeft = b - 1
	nn = Fn5388(m)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	aG = nn
	goto cY
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fJ + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8506605, c+128)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	fP = 4
	goto cU
cR:
	fT = 4
	goto cS
Z:
	if aI == 0 {
		goto ao
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if fZ == 129 {
		goto dP
	}
	if fZ != 280 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8494449, 0)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	fY = fX
	goto Z
cQ:
	fW = 0
	m.StepsLeft = b - 1
	ox = Fn5033(m, aa)
	a = m.M
	b = m.StepsLeft
	if ox == fW {
		fX = fW
		goto dR
	}
	m.StepsLeft = b - 1
	oy = Fn4979(m, aa)
	a = m.M
	b = m.StepsLeft
	fX = oy ^ 1
dR:
	goto dQ
ao:
	if aH == 280 {
		goto dS
	}
	k = ca
	f1 = aH
dT:
	if f1&65535 == 129 {
		goto dU
	}
	aL = base.B2i32(aH == 280)
dV:
	if fY&aL != 1 {
		goto dW
	}
	f7 = 1
	m.StepsLeft = b - 1
	oF = Fn4975(m, c+584, Z, f7, f7)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
dX:
	if aL != 0 {
		goto dY
	}
	f8 = 77
	f9 = 78
dZ:
	oJ = *(*int32)(unsafe.Add(a, _consts[173]))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+60))
	m.StepsLeft = b - 1
	oL = Fn4918(m, c+560, f8, c+584, 0)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4983(m, 127, c+560, 0)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	oO = *(*int32)(unsafe.Add(a, _consts[173]))
	aM = *(*int32)(unsafe.Add(a, uint32(oO)+60))
	ga = 0
	m.StepsLeft = b - 1
	G = Fn4918(m, ga, f9, c+560, ga)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	ce = 0
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if oQ != 256 {
		ab = ce
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	if oR != 64 {
		ab = ce
		goto l
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+16)))
	if oS != 6 {
		ab = ce
		goto l
	}
	oT = 0
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	oU = *(*int32)(unsafe.Add(a, _consts[20]))
	ch = *(*int32)(unsafe.Add(a, uint32(oU)+84))
	if cg != ch {
		goto d0
	}
	gd = 1
d1:
	if gd != 0 {
		goto cy
	}
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if oX != 256 {
		goto ap
	}
	m.StepsLeft = b - 1
	oY = Fn4962(m, c+536, k, 0)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	if oY != 0 {
		goto ap
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c)+536)))
	*(*uint8)(unsafe.Add(a, uint32(G)+26)) = uint8(ge)
	if ge != 1 {
		goto d2
	}
	m.StepsLeft = b - 1
	o0 = Fn4920(m, c+544)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o0
p:
	if aI == 0 {
		goto d3
	}
	ci = c + 512
	pc = 28
	pd = *(*int32)(unsafe.Add(a, _consts[173]))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+64))
	ac = pe + aM*pc
	pf = 2
	*(*uint8)(unsafe.Add(a, uint32(ac)+27)) = uint8(pf)
	gk = *(*int32)(unsafe.Add(a, _consts[173]))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+44))
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(gk)+44)) = gl + gm
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = gl
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+27)))
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(gn)
	if gn != gm {
		goto d4
	}
	pg = *(*int32)(unsafe.Add(a, _consts[173]))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+120))
	pi = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gp = ph + pi<<4
	pj = *(*int32)(unsafe.Add(a, uint32(gp)))
	ys = *(*int64)(unsafe.Add(a, uint32(gp)+4))
	*(*int64)(unsafe.Add(a, uint32(ci)+12)) = ys
	gq = pj
d5:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = gq
	m.StepsLeft = b - 1
	Fn4992(m, aI, c+512)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
d3:
	m.StepsLeft = b - 1
	Fn4949(m, ou)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	pn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[170])) = pn
	m.StepsLeft = b - 1
	po = Fn4982(m, aM)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	gr = 28
	gs = *(*int32)(unsafe.Add(a, _consts[173]))
	pq = *(*int32)(unsafe.Add(a, uint32(gs)+64))
	pr = *(*int32)(unsafe.Add(a, uint32(gs)+60))
	*(*int32)(unsafe.Add(a, uint32(pq+oK*gr)+8)) = pr
	gt = *(*int32)(unsafe.Add(a, _consts[173]))
	ps = *(*int32)(unsafe.Add(a, uint32(gt)+64))
	pt = *(*int32)(unsafe.Add(a, uint32(gt)+60))
	*(*int32)(unsafe.Add(a, uint32(ps+aM*gr)+16)) = pt
	pu = *(*int32)(unsafe.Add(a, _consts[184]))
	pv = 128
	pw = *(*int32)(unsafe.Add(a, _consts[185]))
	cj = pu + pw*20
	px = *(*int32)(unsafe.Add(a, _consts[173]))
	py = *(*int32)(unsafe.Add(a, uint32(px)+60))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = py
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aM
	pz = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	*(*int32)(unsafe.Add(a, _consts[185])) = pz
	m.StepsLeft = b - 1
	Fn94(m, 11252060)
	a = m.M
	b = m.StepsLeft
	gu = 0
	m.StepsLeft = b - 1
	pA = Fn4918(m, gu, 127, c+560, gu)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	goto b
dP:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8404860, 0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	f0 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(f0))))
	k = f0
	f1 = oB
	goto dT
dU:
	f2 = 0
	cc = k + 12
	cd = f2
	aJ = f2
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(oC) <= uint32(cd) {
		goto d7
	}
	aK = *(*int32)(unsafe.Add(a, uint32(cc)))
	if aK == 0 {
		f6 = aJ
		goto d8
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(f3))))
	if oD == 129 {
		goto d9
	}
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	f5 = oE
ea:
	f6 = base.B2i32((f5|aJ&1)&65535 != 0)
d8:
	cc = cc + 4
	cd = cd + 1
	aJ = f6
	goto d6
d7:
	aL = aJ&1 | base.B2i32(aH&65535 == 280)
	goto dV
d9:
	m.StepsLeft = b - 1
	f4 = Fn4989(m, f3)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(aK)+2)) = uint16(f4)
	f5 = f4
	goto ea
dW:
	m.StepsLeft = b - 1
	Fn4960(m, c+584, Z)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn4990(m, c+584, Z, 1)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	f8 = 125
	f9 = 126
	goto dZ
l:
	gd = ab
	goto d1
d0:
	gb = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	oV = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if gb != oV {
		ab = oT
		goto l
	}
	gc = 16
	m.StepsLeft = b - 1
	oW = Fn7207(m, cg+gc, ch+gc, gb)
	a = m.M
	b = m.StepsLeft
	ab = base.B2i32(oW == 0)
	goto l
ap:
	o3 = 4
	*(*uint8)(unsafe.Add(a, uint32(G)+26)) = uint8(o3)
	gf = *(*int32)(unsafe.Add(a, _consts[173]))
	aN = *(*int32)(unsafe.Add(a, uint32(gf)+44))
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(gf)+44)) = aN + gg
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aN
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+26)))
	*(*uint8)(unsafe.Add(a, uint32(c)+536)) = uint8(gh)
	if gh != gg {
		gj = aN
		goto eb
	}
	o4 = *(*int32)(unsafe.Add(a, _consts[173]))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+120))
	gi = o5 + aN<<4
	o6 = *(*int32)(unsafe.Add(a, uint32(gi)))
	yr = *(*int64)(unsafe.Add(a, uint32(gi)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+548)) = yr
	gj = o6
eb:
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = gj
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if o7 != 129 {
		goto ec
	}
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	m.StepsLeft = b - 1
	Fn4991(m, 0, k, c+536, o8)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto p
d2:
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o2
	goto p
ec:
	if aL == 0 {
		goto ed
	}
	m.StepsLeft = b - 1
	Fn4963(m, k, c+536)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	goto p
ed:
	m.StepsLeft = b - 1
	Fn4992(m, k, c+536)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	goto p
d4:
	pk = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gq = pk
	goto d5
cI:
	if uint32(ck) < 2 {
		goto b
	}
	cn = 0
	co = aO
	gB = ck
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gB+-1) <= uint32(cn) {
		goto ef
	}
	pT = *(*int32)(unsafe.Add(a, uint32(co)))
	pU = 28
	gC = *(*int32)(unsafe.Add(a, _consts[173]))
	pV = *(*int32)(unsafe.Add(a, uint32(gC)+64))
	gD = pV + pT*pU
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+24)))
	if pW == 42 {
		goto eg
	}
	gE = 8
eh:
	pX = *(*int32)(unsafe.Add(a, uint32(gC)+60))
	*(*int32)(unsafe.Add(a, uint32(gD+gE))) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cn = cn + 1
	co = co + 4
	gB = pY
	goto ee
cJ:
	m.StepsLeft = b - 1
	Fn4949(m, gx)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	goto cO
cM:
	gA = 4
	goto cN
ef:
	m.StepsLeft = b - 1
	Fn5416(m, aO)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto b
eg:
	gE = 4
	goto eh
w:
	cq = cq + 1
	cr = cr + 4
	t = cH
	goto cz
aq:
	cH = cu
	goto w
cA:
	cw = -1
	aS = 0
	if t&255 == aS {
		l = aS
		s = cw
		goto e
	}
	qb = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if qb&1 != 0 {
		l = aS
		s = cw
		goto e
	}
	aT = 4
	qc = base.B2i32(t&255 == aT)
	if t&255 == aT {
		goto ei
	}
	gM = 1
ej:
	if uint32(gI) <= uint32(gM) {
		l = aS
		s = cw
		goto e
	}
	m.StepsLeft = b - 1
	cx = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gN = 0
	m.StepsLeft = b - 1
	Fn5199(m, cx, qe, gN, gN)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = cx
	qg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+536)) = uint8(qg)
	if t&255 == aT {
		goto ek
	}
	gO = 188
el:
	m.StepsLeft = b - 1
	cy = Fn4918(m, 0, gO, c+584, c+536)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[173]))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+25)))
	if qi != 1 {
		cA = cz
		goto ar
	}
	qj = *(*int32)(unsafe.Add(a, uint32(cz)+120))
	qk = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	gP = qj + qk<<4
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+9)))
	if ql == 0 {
		cA = cz
		goto ar
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	qm = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = qm + 1
	qn = *(*int32)(unsafe.Add(a, _consts[173]))
	cA = qn
ar:
	qo = *(*int32)(unsafe.Add(a, uint32(cA)+64))
	qp = base.I32_div_s(cy-qo, int32(28))
	l = cx
	s = qp
	goto e
cB:
	gL = t & 255
	if gL == 0 {
		cu = aR
		goto em
	}
	if gL != aR {
		l = cs
		s = aQ
		goto e
	}
	cu = t
em:
	if aR != 6 {
		goto aq
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	p7 = int32(*(*int8)(unsafe.Add(a, uint32(cv)+16)))
	if 57 < p7 {
		goto aq
	}
	I = 0
	p8 = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	m.StepsLeft = b - 1
	p9 = Fn5102(m, cv+16, p8, I, I, I, I, I)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	if p9 != 0 {
		l = I
		s = aQ
		goto e
	}
	cH = cu
	goto w
ei:
	gM = aT
	goto ej
ek:
	gO = 187
	goto el
cD:
	g0 = 0
	m.StepsLeft = b - 1
	g1 = Fn4982(m, g0)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	aY = g0
	cF = 0
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(qR) <= uint32(cF) {
		goto eo
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cp+aY)))
	qS = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	if aZ == 0 {
		goto ep
	}
	qT = *(*int32)(unsafe.Add(a, uint32(cB+aY)))
	qU = 28
	g3 = *(*int32)(unsafe.Add(a, _consts[173]))
	qV = *(*int32)(unsafe.Add(a, uint32(g3)+64))
	g4 = qV + qT*qU
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+24)))
	if qW == 42 {
		goto eq
	}
	g5 = 8
er:
	qX = *(*int32)(unsafe.Add(a, uint32(g3)+60))
	*(*int32)(unsafe.Add(a, uint32(g4+g5))) = qX
	if l == 0 {
		goto q
	}
	qY = *(*int32)(unsafe.Add(a, _consts[173]))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = qZ
	g6 = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = g6
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if q0 != g6 {
		goto es
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	m.StepsLeft = b - 1
	q2 = Fn5236(m, l, q1, c+536)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	Fn4949(m, qS)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	aY = aY + 4
	cF = cF + 1
	goto en
X:
	aU = aU + 4
	cD = cD + 1
	aV = gZ
	goto cC
cF:
	m.StepsLeft = b - 1
	Fn4960(m, c+536, gR)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if gT != 1 {
		goto et
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+600)))
	switch qz + -2 {
	case 0:
		goto eu
	case 1:
		goto ev
	default:
	}
et:
	if gT&6 != 0 {
		goto ew
	}
	gU = 18
ex:
	m.StepsLeft = b - 1
	aX = Fn4918(m, 0, gU, c+584, c+536)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+560)))
	*(*uint8)(unsafe.Add(a, uint32(aX)+27)) = uint8(gV)
	if gV != 1 {
		goto ey
	}
	m.StepsLeft = b - 1
	qF = Fn4920(m, c+568)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	gW = qF
ez:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = gW
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+25)))
	if qI != 1 {
		goto as
	}
	qJ = *(*int32)(unsafe.Add(a, _consts[173]))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+120))
	qL = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	gX = qK + qL<<4
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+9)))
	if qM == 0 {
		goto as
	}
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	qN = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = qN + 1
as:
	m.StepsLeft = b - 1
	qO = Fn4984(m, 44, c+560, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	cE = qO
at:
	*(*int32)(unsafe.Add(a, uint32(cB+aU))) = cE
	gZ = aV
	goto X
ev:
	m.StepsLeft = b - 1
	qC = Fn4984(m, 44, c+536, 0)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	cE = qC
	goto at
eu:
	m.StepsLeft = b - 1
	qA = Fn4984(m, 43, c+536, 0)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	cE = qA
	goto at
ew:
	gU = 48
	goto ex
ey:
	qH = *(*int32)(unsafe.Add(a, uint32(c)+568))
	gW = qH
	goto ez
eo:
	if aV&1 != 0 {
		goto au
	}
	rf = 28
	hb = *(*int32)(unsafe.Add(a, _consts[173]))
	rg = *(*int32)(unsafe.Add(a, uint32(hb)+64))
	hc = rg + g1*rf
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+24)))
	if rh == 42 {
		goto eA
	}
	hd = 8
eB:
	ri = *(*int32)(unsafe.Add(a, uint32(hb)+60))
	*(*int32)(unsafe.Add(a, uint32(hc+hd))) = ri
	if l == 0 {
		goto au
	}
	rj = 28
	he = *(*int32)(unsafe.Add(a, _consts[173]))
	rk = *(*int32)(unsafe.Add(a, uint32(he)+64))
	rl = *(*int32)(unsafe.Add(a, uint32(he)+60))
	*(*int32)(unsafe.Add(a, uint32(rk+s*rj)+16)) = rl
au:
	rm = *(*int32)(unsafe.Add(a, _consts[173]))
	hf = *(*int32)(unsafe.Add(a, uint32(rm)+60))
	rn = *(*int32)(unsafe.Add(a, _consts[184]))
	ro = 128
	rp = *(*int32)(unsafe.Add(a, _consts[185]))
	cG = rn + rp*20
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = hf
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = hf
	rq = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	*(*int32)(unsafe.Add(a, _consts[185])) = rq
	m.StepsLeft = b - 1
	Fn94(m, 11252060)
	a = m.M
	b = m.StepsLeft
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if hg&6 == 0 {
		goto eC
	}
	hh = 0
	m.StepsLeft = b - 1
	rr = Fn4918(m, hh, 70, c+584, hh)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(rr)+16)) = 2
r:
	m.StepsLeft = b - 1
	Fn5416(m, cB)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	goto b
ep:
	q7 = 28
	g7 = *(*int32)(unsafe.Add(a, _consts[173]))
	q8 = *(*int32)(unsafe.Add(a, uint32(g7)+64))
	g8 = q8 + g1*q7
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8)+24)))
	if q9 == 42 {
		goto eD
	}
	g9 = 8
eE:
	ra = *(*int32)(unsafe.Add(a, uint32(g7)+60))
	*(*int32)(unsafe.Add(a, uint32(g8+g9))) = ra
	if l == 0 {
		goto q
	}
	rb = 28
	ha = *(*int32)(unsafe.Add(a, _consts[173]))
	rc = *(*int32)(unsafe.Add(a, uint32(ha)+64))
	rd = *(*int32)(unsafe.Add(a, uint32(ha)+60))
	*(*int32)(unsafe.Add(a, uint32(rc+s*rb)+16)) = rd
	goto q
eq:
	g5 = 4
	goto er
es:
	q4 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	m.StepsLeft = b - 1
	q5 = Fn5225(m, l, q4, c+536)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	goto q
eD:
	g9 = 4
	goto eE
eA:
	hd = 4
	goto eB
eC:
	if hg != 1 {
		goto r
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+601)))
	if rt == 0 {
		goto r
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+592))
	ru = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = ru + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	if hj != 0 {
		goto r
	}
	rv = *(*int32)(unsafe.Add(a, uint32(c)+592))
	m.StepsLeft = b - 1
	Fn5094(m, rv)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	goto r
cu:
	hk = 8581403
	goto cv
cw:
	hl = 8467590
	goto cx
cr:
	hm = 8467590
	goto cs
co:
	hn = 8467590
	goto cp
cm:
	ho = 8467590
	goto cn
cc:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8484481, 0)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	hx = 0
	goto cf
eF:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = cR
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8487481, c+496)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8401979, 0)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8419477, 0)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if hA != 0 {
		goto eI
	}
	cW = 0
av:
	*(*int32)(unsafe.Add(a, _consts[180])) = cW
	m.StepsLeft = b - 1
	Fn4875(m)
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	sl = 1
	*(*uint8)(unsafe.Add(a, _consts[181])) = uint8(sl)
	if ae == 0 {
		goto b
	}
	sm = 1
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(sm)
	m.StepsLeft = b - 1
	Fn4947(m, ae)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4874(m)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto b
S:
	if ae != 0 {
		goto eJ
	}
	if x != 0 {
		goto eK
	}
eJ:
	hB = *(*int32)(unsafe.Add(a, _consts[190]))
	sa = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	hC = -1
	cN = sa
	cO = hB + 12
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN == 0 {
		cQ = hC
		goto aw
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP != l0 {
		goto eM
	}
	cQ = 0
aw:
	if cQ == -1 {
		goto eG
	}
	if x == 0 {
		goto m
	}
eK:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if sc&64 != 0 {
		goto m
	}
	sd = *(*int32)(unsafe.Add(a, uint32(x)))
	hD = sd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hD
	if hD != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	goto m
ca:
	if ae == 0 {
		goto eH
	}
	r7 = *(*int32)(unsafe.Add(a, _consts[180]))
	if r7 != 0 {
		goto eN
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if r8&1 == 0 {
		goto m
	}
eN:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8501079, 0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	if cP != 0 {
		goto eO
	}
eP:
	cN = cN + -1
	cO = cO + 4
	goto eL
eO:
	sb = int32(*(*uint16)(unsafe.Add(a, uint32(cP))))
	if sb != 538 {
		cQ = hC
		goto aw
	}
	goto eP
eI:
	y = *(*int32)(unsafe.Add(a, uint32(hA)+8))
	sf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if sf != 9 {
		goto eQ
	}
	cR = y + 16
	hE = 8495077
	if cR != hE {
		goto eR
	}
	cV = 0
ax:
	if cV == 0 {
		goto eF
	}
eQ:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if si&64 != 0 {
		cW = y
		goto av
	}
	sj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = sj + 1
	cW = y
	goto av
eR:
	cS = cR
	cT = hE
	cU = 9
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cU == 0 {
		goto eT
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	hF = 1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(sh)+uint32(_consts[191]))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(sg)+uint32(_consts[191]))))
	if hG == hH {
		cS = cS + hF
		cT = cT + hF
		cU = cU + -1
		goto eS
	}
	cV = hG - hH
	goto ax
eT:
	cV = 0
	goto ax
eU:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8493455, 0)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = z + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8481539, c+464)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = n
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8564028, c+480)
	a = m.M
	b = m.StepsLeft
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	if c1 == 0 {
		goto b
	}
	if 3 <= uint32(hI) {
		goto eU
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = dg
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4954(m, c+560, sY, dg, 64, dg)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	s0 = 210
	*(*uint8)(unsafe.Add(a, uint32(c0)+24)) = uint8(s0)
	s1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(s1)
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 13
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = s2
	m.StepsLeft = b - 1
	s3 = Fn4996(m, c+584)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[173]))
	s5 = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = s5 | 268435456
	goto b
b8:
	st = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(st)+8))
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(hJ)
	m.StepsLeft = b - 1
	Fn4930(m, c+568, a2+12, hJ)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if hK&-2 != 4 {
		goto eW
	}
	n = r + 16
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if hK != 4 {
		goto eX
	}
	af = 0
	if J == 78 {
		goto eY
	}
	if J == 84 {
		goto A
	}
	if J == 116 {
		goto A
	}
	if J != 110 {
		p = af
		goto c
	}
eY:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if sv|32 != 117 {
		goto B
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if sw|32 != 108 {
		goto B
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if sx|32 != 108 {
		goto B
	}
	sy = *(*int32)(unsafe.Add(a, _consts[192]))
	c2 = sy
az:
	if c2 != 0 {
		goto eV
	}
eW:
	m.StepsLeft = b - 1
	sI = Fn4951(m, r)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	sK = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	z = m.T0[sK].(func(*base.Module, int32) int32)(m, sI)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[194]))
	if c3 == 0 {
		goto C
	}
	hL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hL != 0 {
		c4 = hL
		goto eZ
	}
	m.StepsLeft = b - 1
	sM = Fn5285(m, r)
	a = m.M
	b = m.StepsLeft
	sN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c4 = sN
eZ:
	c5 = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	sO = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(c5+(sO|c4)<<2)))
	if hM == -1 {
		goto aA
	}
	c6 = c5 + hM
	hN = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	if hN == r {
		c8 = c6
		goto aB
	}
	a3 = c6
	a4 = hN
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sP = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if sP != c4 {
		goto D
	}
	if a4 == 0 {
		goto D
	}
	hO = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	sQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if hO != sQ {
		goto D
	}
	m.StepsLeft = b - 1
	sR = Fn7207(m, a4+16, r+16, hO)
	a = m.M
	b = m.StepsLeft
	if sR == 0 {
		c8 = a3
		goto aB
	}
D:
	hP = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if hP == -1 {
		goto aA
	}
	c7 = c5 + hP
	hQ = *(*int32)(unsafe.Add(a, uint32(c7)+20))
	if hQ != r {
		a3 = c7
		a4 = hQ
		goto e0
	}
	c8 = c7
aB:
	c9 = c8
e1:
	if c9 == 0 {
		goto C
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da == z {
		goto C
	}
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	sS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if db != sS {
		goto ay
	}
	hR = 16
	dc = 0
	if db == dc {
		df = dc
		goto aC
	}
	dd = da + hR
	de = z + hR
	hS = db
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if hT != hU {
		goto e3
	}
	hV = 1
	hW = hS + -1
	if hW != 0 {
		dd = dd + hV
		de = de + hV
		hS = hW
		goto e2
	}
	df = dc
aC:
	if df != 0 {
		goto ay
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = z
	sT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(sT)
	sU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if sU&64 != 0 {
		goto e4
	}
	hX = 262
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = hX
	m.StepsLeft = b - 1
	sV = Fn4918(m, 0, 143, c+584, c+560)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4952(m, z, 4)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	hY = sV
	hZ = c1
	goto b9
c:
	c2 = p
	goto az
eX:
	ag = 0
	if J|32 != 102 {
		p = ag
		goto c
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if sD|32 != 97 {
		p = ag
		goto c
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if sE|32 != 108 {
		p = ag
		goto c
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if sF|32 != 115 {
		p = ag
		goto c
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if sG|32 != 101 {
		p = ag
		goto c
	}
	sH = *(*int32)(unsafe.Add(a, _consts[195]))
	p = sH
	goto c
A:
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if sz|32 != 114 {
		p = af
		goto c
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if sA|32 != 117 {
		p = af
		goto c
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if sB|32 != 101 {
		p = af
		goto c
	}
	sC = *(*int32)(unsafe.Add(a, _consts[196]))
	c2 = sC
	goto az
B:
	if J != 84 {
		p = af
		goto c
	}
	goto A
aA:
	c9 = 0
	goto e1
e3:
	df = hT - hU
	goto aC
e4:
	hX = 6
	goto e5
b3:
	h5 = 6
	goto b4
e6:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8426240, 0)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8426296, 0)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	tW = *(*int32)(unsafe.Add(a, uint32(ia)+8))
	tX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ir = 16
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = tX + ir
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = tW + ir
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8431225, c+448)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	if dl == 0 {
		goto b
	}
	a5 = 0
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tG = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if uint32(tG) <= uint32(a5) {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(dl+12+a5<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	id = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if tH != 540 {
		goto e9
	}
	ie = 12
	tI = *(*int32)(unsafe.Add(a, uint32(L)+8))
	m.StepsLeft = b - 1
	a7 = Fn5415(m, tI<<2+ie)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4999(m, id, a7)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ig
	a8 = ie
	dp = 0
	ih = ig
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dp) < uint32(ih) {
		goto fb
	}
	ii = 296
	ij = a7
fc:
	tT = *(*int32)(unsafe.Add(a, _consts[177]))
	ik = tT + ii
	ds = *(*int32)(unsafe.Add(a, uint32(ik)))
	if ds != 0 {
		goto fd
	}
	in = 0
fe:
	io = in << 2
	m.StepsLeft = b - 1
	ip = Fn5417(m, ds, io+8)
	a = m.M
	b = m.StepsLeft
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	iq = ip + io
	*(*int32)(unsafe.Add(a, uint32(iq))) = ij
	*(*int32)(unsafe.Add(a, uint32(iq+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(ik))) = ip
	a5 = a5 + 1
	goto e8
e9:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+2)))
	if dq&16 != 0 {
		goto e7
	}
	if dq&64 != 0 {
		goto e6
	}
	m.StepsLeft = b - 1
	a9 = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4999(m, id, a9)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dq
	if L != 0 {
		goto ff
	}
	dr = 0
aD:
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = dr
	ii = 292
	ij = a9
	goto fc
fb:
	tL = *(*int32)(unsafe.Add(a, uint32(L+a8)))
	m.StepsLeft = b - 1
	tM = Fn4953(m, tL, 8487072)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7+a8))) = tM
	tO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a8 = a8 + 4
	dp = dp + 1
	ih = tO
	goto fa
ff:
	ah = *(*int32)(unsafe.Add(a, uint32(L)+8))
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if tR&64 != 0 {
		dr = ah
		goto aD
	}
	tS = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = tS + 1
	dr = ah
	goto aD
fd:
	dt = ds
	il = -1
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = il + 1
	tU = *(*int32)(unsafe.Add(a, uint32(dt)))
	if tU != 0 {
		dt = dt + 4
		il = im
		goto fg
	}
	in = im
	goto fe
bY:
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = eB
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = eB
	m.StepsLeft = b - 1
	un = Fn4900(m, c+400, 0)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	dz = c + 584
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+8)))
	if iD != 10 {
		iF = dz
		dA = iD
		goto fh
	}
	iE = *(*int32)(unsafe.Add(a, uint32(dz)))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+16)))
	iF = iE + 8
	dA = up
fh:
	iG = dA & 255
	if iG != 0 {
		goto fi
	}
	dB = 8464064
aE:
	uu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dC = 16
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = un + dC
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = ba + dC
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = uu + dC
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8432211, c+384)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	ul = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iC = 16
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = ba + iC
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = ul + iC
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8422898, c+368)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = as
	m.StepsLeft = b - 1
	uh = Fn4900(m, c+440, 0)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	uj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dy = 16
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = uh + dy
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = ba + dy
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = uj + dy
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8432992, c+416)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	goto fj
fi:
	if iG == 8 {
		uq = *(*int32)(unsafe.Add(a, uint32(iF)))
		ur = *(*int32)(unsafe.Add(a, uint32(uq)+16))
		us = *(*int32)(unsafe.Add(a, uint32(ur)+4))
		dB = us + 16
		goto aE
	}
	m.StepsLeft = b - 1
	ut = Fn3416(m, dA&255)
	a = m.M
	b = m.StepsLeft
	dB = ut
	goto aE
fk:
	vv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jb = 16
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = d + jb
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = vv + jb
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8391597, c+224)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	vt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ja = 16
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = d + ja
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = vt + ja
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8478230, c+240)
	a = m.M
	b = m.StepsLeft
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	vr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i9 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = d + i9
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = vr + i9
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483811, c+208)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = P | 2
	kx = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = kx
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = kx
	m.StepsLeft = b - 1
	vo = Fn4900(m, c+264, 0)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	i8 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = iX + i8
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = vo + i8
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8478122, c+256)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	vm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i7 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = d + i7
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = vm + i7
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8428766, c+304)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = at
	m.StepsLeft = b - 1
	vi = Fn4900(m, c+344, 0)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	vk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dP = 16
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = vi + dP
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = d + dP
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = vk + dP
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433034, c+320)
	a = m.M
	b = m.StepsLeft
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8424281, 0)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8410165, 0)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8480597, 0)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8466118, 0)
	a = m.M
	b = m.StepsLeft
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8480795, 0)
	a = m.M
	b = m.StepsLeft
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	vb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = vb + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8424142, c+352)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if dD != 0 {
		goto fq
	}
	P = 0
	eC = 0
fr:
	if iN == 0 {
		dG = 0
		goto aF
	}
	al = *(*int32)(unsafe.Add(a, uint32(iN)+8))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if uH&64 != 0 {
		dG = al
		goto aF
	}
	uI = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = uI + 1
	dG = al
aF:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP != 0 {
		dH = iP
		goto fs
	}
	m.StepsLeft = b - 1
	uJ = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	uK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dH = uK
fs:
	dI = *(*int32)(unsafe.Add(a, uint32(iM)+16))
	uL = *(*int32)(unsafe.Add(a, uint32(iM)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(dI+(uL|dH)<<2)))
	if iQ == -1 {
		goto aG
	}
	dJ = dI + iQ
	iR = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	if iR == d {
		dL = dJ
		goto aH
	}
	bd = dJ
	be = iR
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uM = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if uM != dH {
		goto E
	}
	if be == 0 {
		goto E
	}
	iS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	uN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if iS != uN {
		goto E
	}
	m.StepsLeft = b - 1
	uO = Fn7207(m, be+16, d+16, iS)
	a = m.M
	b = m.StepsLeft
	if uO == 0 {
		dL = bd
		goto aH
	}
E:
	iT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if iT == -1 {
		goto aG
	}
	dK = dI + iT
	iU = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	if iU != d {
		bd = dK
		be = iU
		goto ft
	}
	dL = dK
aH:
	iV = dL
fu:
	if iV != 0 {
		goto fo
	}
	iW = bc + 12
	uP = *(*int32)(unsafe.Add(a, uint32(iW)))
	if uP == 0 {
		goto fv
	}
	m.StepsLeft = b - 1
	Fn4930(m, c+584, iW, 0)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	if P&33554431 == 0 {
		goto s
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	if uR&255 == 11 {
		goto s
	}
	yv = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = yv
	m.StepsLeft = b - 1
	uS = Fn5000(m, c+296, c+584)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	if uS != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = eC
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = eC
	m.StepsLeft = b - 1
	iX = Fn4900(m, c+288, 0)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	if P&524288 != 0 {
		goto fw
	}
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	if uV&255 == 1 {
		goto fn
	}
fw:
	dM = c + 584
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+8)))
	if iY != 10 {
		i0 = dM
		i1 = iY
		goto fx
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+16)))
	i0 = iZ + 8
	i1 = uW
fx:
	i2 = i1 & 255
	switch i2 {
	case 0:
		i3 = 8464064
		goto aI
	default:
	case 2:
		goto fy
	case 3:
		goto fz
	case 8:
		goto fA
	}
	m.StepsLeft = b - 1
	u0 = Fn3416(m, i2)
	a = m.M
	b = m.StepsLeft
	bf = u0
F:
	u1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = 16
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = iX + dN
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d + dN
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u1 + dN
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8432635, c+272)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	if aj&64 == 0 {
		goto u
	}
	uF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = uF | 16
	goto u
fq:
	m.StepsLeft = b - 1
	Fn4955(m, c+584, dD)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = at
	iO = base.I32_wrap_i64(int64(uint64(at) >> 32))
	if iO&151552 != 0 {
		goto fp
	}
	P = iO
	eC = at
	goto fr
aG:
	iV = 0
	goto fu
s:
	if uz != 0 {
		goto fB
	}
	i4 = 0
fC:
	u3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i5 = 128
	dO = i4 | int32(uint32(u3)>>9)&i5 | aj
	if dO&i5 == 0 {
		goto fD
	}
	if P&33554431 == 0 {
		goto fm
	}
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	if u4 != 0 {
		goto fl
	}
	if aj&16 != 0 {
		goto fk
	}
fD:
	yw = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = yw
	m.StepsLeft = b - 1
	am = Fn3541(m, f, d, c+584, dO, dG, c+200)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	if ak == 0 {
		goto fE
	}
	m.StepsLeft = b - 1
	Fn5002(m, am, d, dD, ak)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
fE:
	if iJ == 0 {
		goto aJ
	}
	i6 = 0
	m.StepsLeft = b - 1
	Fn4954(m, am+16, iJ, i6, 8, i6)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	m.StepsLeft = b - 1
	u9 = Fn217(m, u8, 8492943, 8, 0)
	a = m.M
	b = m.StepsLeft
	if u9 == 0 {
		goto aJ
	}
	va = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = va | 268435456
aJ:
	*(*int32)(unsafe.Add(a, _consts[178])) = uC
	aj = dO
	dE = dE + -1
	dF = dF + 4
	goto bR
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = base.B2i32(ak|P&33554431 == 0)
	goto s
aI:
	bf = i3
	goto F
fz:
	i3 = 8477836
	goto aI
fy:
	bf = 8481809
	goto F
fA:
	uX = *(*int32)(unsafe.Add(a, uint32(i0)))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+16))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+4))
	bf = uZ + 16
	goto F
fB:
	i4 = 512
	goto fC
bK:
	jm = 16
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = Q + jm
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = A + jm
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8479386, c+192)
	a = m.M
	b = m.StepsLeft
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	jl = 16
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = Q + jl
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = A + jl
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8479342, c+176)
	a = m.M
	b = m.StepsLeft
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8419994, 0)
	a = m.M
	b = m.StepsLeft
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8478474, 0)
	a = m.M
	b = m.StepsLeft
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8491858, 0)
	a = m.M
	b = m.StepsLeft
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8401832, 0)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = u + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8465897, c+160)
	a = m.M
	b = m.StepsLeft
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	if jp == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4949(m, jp)
	a = m.M
	b = m.StepsLeft
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = jo
	ks = jo
	goto bk
L:
	if dZ != 8 {
		jF = dZ
		goto fH
	}
	jA = u + 16
	jB = 8474180
	if jA != jB {
		goto fI
	}
	d3 = 0
aL:
	if d3 == 0 {
		goto fJ
	}
	wj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jF = wj
fH:
	if jF != 12 {
		goto fK
	}
	jG = u + 16
	jH = 8423134
	if jG != jH {
		goto fL
	}
	d7 = 0
aM:
	if d7 == 0 {
		goto fM
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = u + 16
	m.StepsLeft = b - 1
	Fn5342(m, 128, 8564203, c+144)
	a = m.M
	b = m.StepsLeft
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	goto h
bB:
	wg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dZ = wg
	goto L
bA:
	dV = js
	dW = jt
	dX = 5
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dX == 0 {
		goto fO
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	ju = 1
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(v6)+uint32(_consts[191]))))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(v5)+uint32(_consts[191]))))
	if jv == jw {
		dV = dV + ju
		dW = dW + ju
		dX = dX + -1
		goto fN
	}
	dY = jv - jw
	goto M
fO:
	dY = 0
	goto M
bC:
	m.StepsLeft = b - 1
	wa = Fn5109(m, c+584, 0)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	jx = wa
	goto bD
fM:
	jM = *(*int32)(unsafe.Add(a, _consts[190]))
	wq = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	jN = -1
	ec = wq
	ed = jM + 12
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec == 0 {
		ef = jN
		goto aN
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	if ee != l0 {
		goto fQ
	}
	ef = 0
aN:
	if ef == -1 {
		goto fG
	}
	ws = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ws != 0 {
		goto fF
	}
	m.StepsLeft = b - 1
	Fn4930(m, c+584, jq, 0)
	a = m.M
	b = m.StepsLeft
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	if wu != 4 {
		goto aK
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if 2 <= uint32(jO) {
		goto aK
	}
	if jO != 1 {
		goto h
	}
	jP = *(*int32)(unsafe.Add(a, _consts[173]))
	wv = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	*(*int32)(unsafe.Add(a, uint32(jP)+4)) = wv | -2147483648
	goto h
fJ:
	jL = *(*int32)(unsafe.Add(a, _consts[190]))
	wn = *(*int32)(unsafe.Add(a, uint32(jL)+8))
	d8 = -1
	d9 = wn
	ea = jL + 12
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d9 == 0 {
		bh = d8
		goto G
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if eb != l0 {
		goto fS
	}
	bh = 0
G:
	if bh != -1 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8401904, 0)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	d0 = jA
	d1 = jB
	d2 = 8
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d2 == 0 {
		goto fU
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	jC = 1
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(wi)+uint32(_consts[191]))))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(wh)+uint32(_consts[191]))))
	if jD == jE {
		d0 = d0 + jC
		d1 = d1 + jC
		d2 = d2 + -1
		goto fT
	}
	d3 = jD - jE
	goto aL
fU:
	d3 = 0
	goto aL
fL:
	d4 = jG
	d5 = jH
	d6 = 12
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d6 == 0 {
		goto fW
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	jI = 1
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(wl)+uint32(_consts[191]))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(wk)+uint32(_consts[191]))))
	if jJ == jK {
		d4 = d4 + jI
		d5 = d5 + jI
		d6 = d6 + -1
		goto fV
	}
	d7 = jJ - jK
	goto aM
fW:
	d7 = 0
	goto aM
fS:
	if eb != 0 {
		goto fX
	}
	bh = d8
	goto G
fY:
	d9 = d9 + -1
	ea = ea + 4
	goto fR
fX:
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	if wo != 538 {
		bh = d8
		goto G
	}
	goto fY
fQ:
	if ee != 0 {
		goto fZ
	}
f0:
	ec = ec + -1
	ed = ed + 4
	goto fP
fZ:
	wr = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	if wr != 538 {
		ef = jN
		goto aN
	}
	goto f0
bu:
	if ao == 0 {
		goto f1
	}
	xN = *(*int32)(unsafe.Add(a, _consts[173]))
	km = *(*int32)(unsafe.Add(a, uint32(xN)+60))
	xO = 11252060
	xP = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = xP + -1
	xQ = 671
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(xQ)
	xR = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = xR
	m.StepsLeft = b - 1
	xS = Fn92(m, 11252060, c+584)
	a = m.M
	b = m.StepsLeft
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	xU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, _consts[170])) = xU
	m.StepsLeft = b - 1
	bp = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	xW = 2
	*(*uint8)(unsafe.Add(a, uint32(bp)+27)) = uint8(xW)
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = C
	xX = 162
	*(*uint8)(unsafe.Add(a, uint32(bp)+24)) = uint8(xX)
	xY = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = xY
	m.StepsLeft = b - 1
	xZ = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	x1 = 42
	*(*uint8)(unsafe.Add(a, uint32(xZ)+24)) = uint8(x1)
	m.StepsLeft = b - 1
	Fn4949(m, ao)
	a = m.M
	b = m.StepsLeft
	x2 = m.ExcPending
	if x2 != 0 {
		goto a
	}
	x3 = 28
	x4 = *(*int32)(unsafe.Add(a, _consts[173]))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+96))
	kn = C << 4
	*(*int32)(unsafe.Add(a, uint32(x5+kn)+8)) = km + 2
	ko = *(*int32)(unsafe.Add(a, _consts[173]))
	x6 = *(*int32)(unsafe.Add(a, uint32(ko)+96))
	x7 = *(*int32)(unsafe.Add(a, uint32(ko)+60))
	*(*int32)(unsafe.Add(a, uint32(x6+kn)+12)) = x7
	m.StepsLeft = b - 1
	eA = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	x9 = 675
	*(*uint16)(unsafe.Add(a, uint32(eA)+24)) = uint16(x9)
	ya = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(eA)+8)) = jQ
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = ya
	yb = 28
	kp = *(*int32)(unsafe.Add(a, _consts[173]))
	yc = *(*int32)(unsafe.Add(a, uint32(kp)+64))
	kq = yc + (km+1)*yb
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+24)))
	if yd == 42 {
		goto f2
	}
	kr = 8
f3:
	ye = *(*int32)(unsafe.Add(a, uint32(kp)+60))
	*(*int32)(unsafe.Add(a, uint32(kq+kr))) = ye
	*(*int32)(unsafe.Add(a, _consts[175])) = wE
	yf = 11252060
	yg = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = yg + -1
f1:
	*(*int32)(unsafe.Add(a, _consts[174])) = jQ
	m.StepsLeft = b - 1
	Fn5416(m, bi)
	a = m.M
	b = m.StepsLeft
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	goto b
bs:
	bk = *(*int32)(unsafe.Add(a, uint32(B+12+S<<2)))
	w6 = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	eo = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if j2 == eo {
		T = eo
		ep = el
		goto f4
	}
	m.StepsLeft = b - 1
	w7 = Fn4884(m, j2+8)
	a = m.M
	b = m.StepsLeft
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	T = w7
	ep = w9
f4:
	j3 = -1
	xa = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	m.StepsLeft = b - 1
	eq = Fn5419(m, 4, xa+j3, 0)
	a = m.M
	b = m.StepsLeft
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	xc = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, _consts[170])) = xc
	aq = S + 1
	ar = 0
	bm = eo
	j4 = j3
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(ar) < uint32(bn) {
		goto f6
	}
	er = 0
	j5 = bn
	es = eq
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j5+-1) <= uint32(er) {
		goto f8
	}
	xd = *(*int32)(unsafe.Add(a, uint32(es)))
	xe = 28
	j6 = *(*int32)(unsafe.Add(a, _consts[173]))
	xf = *(*int32)(unsafe.Add(a, uint32(j6)+64))
	j7 = xf + xd*xe
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+24)))
	if xg == 42 {
		goto f9
	}
	j8 = 8
ga:
	xh = *(*int32)(unsafe.Add(a, uint32(j6)+60))
	*(*int32)(unsafe.Add(a, uint32(j7+j8))) = xh
	xi = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	er = er + 1
	j5 = xi
	es = es + 4
	goto f7
bv:
	j1 = 4
	goto bw
f8:
	m.StepsLeft = b - 1
	Fn5416(m, eq)
	a = m.M
	b = m.StepsLeft
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4949(m, w6)
	a = m.M
	b = m.StepsLeft
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	if aq == ep {
		S = aq
		goto K
	}
	m.StepsLeft = b - 1
	xI = Fn4982(m, 0)
	a = m.M
	b = m.StepsLeft
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi+aq<<2))) = xI
	xK = 28
	kl = *(*int32)(unsafe.Add(a, _consts[173]))
	xL = *(*int32)(unsafe.Add(a, uint32(kl)+64))
	xM = *(*int32)(unsafe.Add(a, uint32(kl)+60))
	*(*int32)(unsafe.Add(a, uint32(xL+j4*xK)+8)) = xM
	S = aq
	goto K
f6:
	bo = *(*int32)(unsafe.Add(a, uint32(bl+12+bm)))
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if xj != 64 {
		goto J
	}
	xk = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2)))
	if xk != 0 {
		goto gb
	}
	j9 = 0
gc:
	if j9 != 0 {
		goto J
	}
	ka = *(*int32)(unsafe.Add(a, _consts[173]))
	et = *(*int32)(unsafe.Add(a, uint32(ka)+60))
	kb = ar + 1
	if ar+0|S != 0 {
		goto gd
	}
	xn = *(*int32)(unsafe.Add(a, uint32(ka)+96))
	*(*int32)(unsafe.Add(a, uint32(xn+C<<4)+4)) = et
gd:
	m.StepsLeft = b - 1
	v = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	xp = 363
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(xp)
	m.StepsLeft = b - 1
	xq = Fn4940(m, bo)
	a = m.M
	b = m.StepsLeft
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xs = Fn5004(m, xq)
	a = m.M
	b = m.StepsLeft
	xt = m.ExcPending
	if xt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = xs
	kc = *(*int32)(unsafe.Add(a, _consts[173]))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+52))
	*(*int32)(unsafe.Add(a, uint32(kc)+52)) = kd + 4
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = kd
	if T == 0 {
		goto ge
	}
	xu = *(*int32)(unsafe.Add(a, _consts[20]))
	eu = *(*int32)(unsafe.Add(a, uint32(xu)+84))
	if T == eu {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(T)+12))
	xv = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	if ev != xv {
		goto gf
	}
	ew = 0
	if ev == ew {
		ez = ew
		goto aO
	}
	ex = T + 16
	ey = eu + 16
	ke = ev
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if kf != kg {
		goto gh
	}
	kh = 1
	ki = ke + -1
	if ki != 0 {
		ex = ex + kh
		ey = ey + kh
		ke = ki
		goto gg
	}
	ez = ew
aO:
	if ez == 0 {
		goto I
	}
gf:
	xw = 8
	*(*uint8)(unsafe.Add(a, uint32(v)+27)) = uint8(xw)
	m.StepsLeft = b - 1
	xx = Fn4965(m, T)
	a = m.M
	b = m.StepsLeft
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	kj = xx
gi:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kj
	if aq != ep {
		goto aP
	}
	if kb != bn {
		goto aP
	}
	xA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = xA | 1
aP:
	if kb == bn {
		goto gj
	}
	m.StepsLeft = b - 1
	xB = Fn4982(m, 0)
	a = m.M
	b = m.StepsLeft
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eq+bm))) = xB
	xD = 28
	kk = *(*int32)(unsafe.Add(a, _consts[173]))
	xE = *(*int32)(unsafe.Add(a, uint32(kk)+64))
	xF = *(*int32)(unsafe.Add(a, uint32(kk)+60))
	*(*int32)(unsafe.Add(a, uint32(xE+et*xD)+8)) = xF
gj:
	ar = ar + 1
	bm = bm + 4
	j4 = et
	goto f5
f9:
	j8 = 4
	goto ga
gb:
	xl = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	xm = Fn4907(m, xl)
	a = m.M
	b = m.StepsLeft
	j9 = xm
	goto gc
ge:
	xz = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+27)) = uint8(xz)
	kj = -1
	goto gi
gh:
	ez = kf - kg
	goto aO
f2:
	kr = 4
	goto f3
}
func Fn4960(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var iq, c, ir, is, cU, it, iu, iv, C, be, iw, cV, ix, iy, cW, iz int32
	var iA, h, f, bf, iB, bg, iC, iD, iE, bh, iF, bi, cX, iG, cY, iH int32
	var S, cZ, iI, iJ, iK, iL, c0, c1, iM, iN, iO, iP, iQ, iR, iS, c2 int32
	var iT, iU, iV, iW, iX, iY, iZ, c3, i0, c4, i1, i2, i3, i4, i5, i6 int32
	var i7, c5, i8, c6, i9, ja, jb, jc, jd, je, jf, c7, jg, c8, jh, ji int32
	var jj, c9, bj, bk, ax, jk, ay, da, jl, jm, db, dc, dd, jn, jo, de int32
	var jp, df, jq, jr, dg, js, jt, ju, jv, jw, dh, jx, jy, jz, jA, jB int32
	var jC, jD, v, D, bl, jE, bm, jF, jG, jH, bn, jI, bo, di, jJ, dj int32
	var jK, T, dk, jL, jM, az, jN, bp, jO, jP, dl, jQ, jR, U, jS, dm int32
	var jT, jU, dn, jV, jW, jX, jY, jZ, j0, j1, do, j2, j3, r, j4, j5 int32
	var bq, br, aA, bs, bt, E, dp, j6, j7, j8, j9, ka, kb, kc, kd, ke int32
	var kf, kg, bu, kh, ki, kj, dq, V, kk, dr, kl, km, kn, ko, ds, dt int32
	var kp, kq, kr, ks, kt, aB, aC, l, ku, kv, kw, kx, du, ky, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, aD, kL, kM, dv, kN, kO int32
	var kP, kQ, kR, kS, kT, bv, kU, dw, kV, kW, kX, kY, kZ, k0, k1, aE int32
	var k2, k3, dx, k4, k5, k6, n, k7, k8, k9, la, lb, lc, dy, dz, ld int32
	var le, lf, lg, lh, li, lj, lk, ll, dA, dB, lm, ln, lo, lp, dC, dD int32
	var lq, lr, dE, ls, lt, lu, lv, lw, dF, lx, ly, lz, lA, dG, lB, dH int32
	var W, lC, lD, lE, lF, lG, lH, lI, lJ, lK, dI, dJ, lL, dK, lM, lN int32
	var lO, lP, lQ, dL, lR, lS, dM, lT, lU, lV, dN, lW, lX, lY, lZ, l2 int32
	var l3, l4, l5, l6, l7, dO, l8, l9, ma, mb, mc, dP, dQ, md, me, dR int32
	var mf, mg, mh, dS, mi, mj, mk, dT, ml, mm, mn, mo, mp, dU, mq, mr int32
	var ms, dV, mt, mu, dW, mv, mw, mx, my, mz, mA, mB, dX, s, mC, mD int32
	var dY, mE, mF, mG, dZ, d0, d1, d2, mH, mI, mJ, d3, mK, mL, d4, mM int32
	var d5, d6, mN, d7, d8, mO, mP, mQ, d9, mR, ea, mS, eb, mT, ec, mU int32
	var X, mV, mW, ed, F, mX, mY, ee, mZ, ef, eg, eh, ei, m0, m1, m2 int32
	var ej, m3, m4, ek, bw, G, m5, m6, el, m7, em, en, eo, ep, m8, m9 int32
	var na, eq, nb, nc, er, bx, nd, ne, nf, es, ng, nh, Y, ni, nj, et int32
	var nk, nl, nm, eu, nn, ev, ew, no, np, nq, ex, nr, by, ns, nt, nu int32
	var ey, nv, nw, nx, ny, ez, nz, nA, nB, nC, nD, nE, nF, aF, aG, nG int32
	var nH, nI, nJ, eA, nK, nL, nM, nN, nO, nP, nQ, nR, nS, eB, eC, nT int32
	var eD, eE, nU, nV, nW, eF, nX, eG, nY, eH, nZ, eI, n0, n1, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, eJ, eK, oa, eL, eM, ob, oc, od, eN, oe int32
	var eO, of, og, eP, oh, k, oi, bz, oj, bA, ok, ol, om, bB, on, bC int32
	var eQ, oo, eR, op, Z, eS, eT, oq, eU, or, os, ot, ou, eV, ov, ow int32
	var ox, oy, oz, oA, oB, eW, oC, oD, oE, oF, oG, eX, H, oH, oI, oJ int32
	var eY, oK, oL, oM, eZ, oN, oO, oP, e0, oQ, oR, oS, e1, e2, oT, e3 int32
	var e4, oU, oV, oW, e5, bD, oX, oY, oZ, aH, bE, o0, o1, o2, o3, o4 int32
	var o5, e6, o6, e7, o7, e8, o8, bF, o9, pa, pb, aI, bG, pc, e9, pd int32
	var fa, pe, pf, pg, ph, fb, pi, pj, bH, fc, I, pk, pl, pm, pn, bI int32
	var fd, fe, ff, bJ, po, fg, pp, pq, pr, ps, pt, bK, bL, aJ, pu, pv int32
	var pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, aa, pK int32
	var fh, pL, pM, pN, pO, fi, fj, pP, pQ, pR, pS, pT, pU, pV, pW, e int32
	var fk, fl, bM, fm, pX, pY, pZ, p0, aK, p1, bN, p2, p3, fn, p4, p5 int32
	var ab, p6, p7, fo, p8, p9, qa, fp, fq, qb, qc, qd, qe, qf, qg, qh int32
	var qi, qj, qk, ql, qm, bO, qn, bP, qo, qp, qq, bQ, qr, bR, fr, qs int32
	var fs, qt, ac, ft, fu, qu, qv, fv, qw, qx, qy, qz, qA, fw, qB, qC int32
	var fx, qD, qE, fy, qF, qG, fz, fA, qH, qI, t, fB, qJ, qK, bS, fC int32
	var qL, qM, qN, fD, qO, qP, qQ, fE, qR, qS, qT, qU, J, qV, qW, qX int32
	var qY, qZ, q0, q1, q2, q3, q4, q5, ad, q6, q7, q8, q9, ae, fF, bT int32
	var af, w, ag, ra, aL, rb, rc, rd, re, fG, rf, rg, bU, fH, bV, rh int32
	var fI, ri, rj, rk, rl, bW, rm, x, rn, ro, aM, bX, bY, rp, aN, fJ int32
	var aO, rq, bZ, b0, fK, aP, K, rr, fL, fM, rs, fN, y, rt, ru, o int32
	var fO, rv, fP, rw, rx, ry, rz, rA, fQ, rB, rC, ah, rD, fR, rE, rF int32
	var rG, aQ, ai, rH, fS, rI, rJ, aj, ak, rK, rL, rM, rN, fT, rO, b1 int32
	var b2, rP, i, rQ, rR, b3, b4, fU, fV, fW, fX, fY, fZ, rS, rT, b5 int32
	var b6, f0, f1, f2, f3, f4, f5, f6, al, f7, rU, rV, rW, rX, rY, f8 int32
	var f9, ga, rZ, r0, r1, r2, r3, gb, gc, aR, r4, r5, gd, r6, ge, gf int32
	var r7, r8, gg, am, u, b7, gh, gi, r9, b8, an, sa, gj, aS, sb, b9 int32
	var ao, sc, sd, se, sf, L, gk, ap, sg, gl, gm, sh, si, sj, gn, gp int32
	var sk, sl, aT, ca, sm, sn, so, sp, p, sq, sr, ss, st, su, sv, gq int32
	var sw, sx, sy, gr, sz, sA, sB, aU, sC, sD, sE, sF, gs, gt, aV, sG int32
	var sH, sI, sJ, gu, sK, sL, N, aW, gv, gw, sM, gx, sN, sO, sP, aq int32
	var cb, gy, sQ, gz, sR, sS, sT, aX, gA, gB, sU, gC, sV, aY, sW, sX int32
	var sY, sZ, aZ, gD, cc, s0, gE, cd, ce, gF, j, z, cf, O, cg, ch int32
	var ci, gG, s1, s2, s3, s4, s5, gH, s6, s7, s8, s9, ta, tb, tc, gI int32
	var td, te, gJ, gK, tf, tg, gL, gM, th, ti, tj, tk, a0, cj, tl, tm int32
	var gN, tn, to, tp, tq, tr, gO, gP, ts, tt, tu, tv, tw, tx, ty, a1 int32
	var d, tz, tA, tB, A, gQ, tC, tD, tE, tF, tG, gR, gS, tH, tI, tJ int32
	var tK, gT, gU, tL, tM, tN, tO, tP, gV, ar, gW, ck, B, tQ, gX, tR int32
	var gY, tS, tT, tU, tV, tW, tX, cl, cm, cn, co, tY, cp, gZ, g0, tZ int32
	var g1, g2, g3, t0, t1, t2, t3, g4, a2, t4, t5, t6, t7, t8, t9, ua int32
	var ub, uc, ud, g, ue, uf, ug, uh, ui, uj, uk, ul, a3, um, g5, un int32
	var uo, P, up, uq, g6, ur, g7, g8, cq, cr, cs, us, ut, g9, ha, hb int32
	var ct, uu, hc, uv, a4, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG int32
	var uH, uI, uJ, uK, uL, uM, uN, uO, a5, uP, uQ, uR, q, uS, uT, hd int32
	var he, uU, hf, as, cu, cv, Q, at, au, uV, uW, cw, a6, cx, uX, uY int32
	var hg, uZ, u0, u1, hh, u2, hi, cy, cz, cA, a7, cB, u3, hj, u4, u5 int32
	var cC, u6, cD, u7, u8, u9, hk, va, hl, vb, vc, cE, vd, ve, hm, vf int32
	var hn, ho, vg, hp, a8, a9, vh, vi, cF, ba, cG, cH, vj, vk, vl, vm int32
	var hq, bb, vn, hr, vo, vp, vq, hs, vr, vs, vt, vu, ht, vv, hu, vw int32
	var vx, vy, hv, hw, hx, vz, vA, R, av, cI, cJ, vB, cK, vC, vD, hy int32
	var vE, hz, vF, hA, vG, vH, hB, vI, vJ, hC, cL, vK, vL, vM, vN, vO int32
	var hD, vP, hE, vQ, vR, hF, hG, hH, bc, aw, hI, hJ, hK, hL, vS, cM int32
	var bd, cN, cO, vT, cP, vU, vV, hM, vW, hN, vX, hO, vY, vZ, v0, hP int32
	var v1, v2, v3, v4, v5, v6, v7, hQ, v8, hR, v9, hS, wa, hT, wb, wc int32
	var hU, wd, we, cQ, wf, wg, wh, hV, cR, wi, hW, wj, wk, wl, hX, wm int32
	var wn, cS, cT, wo, wp, wq, hY, wr, hZ, ws, h0, wt, h1, h2, wu, wv int32
	var ww, h3, wx, h4, wy, wz, wA, wB, wC, wD, wE, h5, wF, h6, wG, wH int32
	var h7, wI, wJ, h8, wK, wL, wM, wN, wO, h9, wP, wQ, wR, ia, wS, ib int32
	var wT, ic, wU, id, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6 int32
	var w7, w8, ie, w9, ig, xa, ih, xb, xc, ii, ij, xd, ik, il, xe, xf int32
	var xg, im, xh, in, xi, io, xj, ip, xk, xl int32
	var xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB int64
	var xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iz, iN, iQ, iU, iX, i2, i5, ja, jd, ji, jq, js, jx, jz, jT, jV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j2, j8, kc, kr, kA, kD, kI, kR, kW, kZ, lC, lM, lR, l2, md, mw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ng, nv, nz, nQ, n3, n7, os, ov, oA, oI, oL, oO, oR, pe, pp, pu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pB, qL, qO, qR, rf, rw, se, si, sY, s8, ti, tD, tP, ui, v3, v6
	_, _, _ = wg, wK, w4
	iq = m.G0
	c = iq - 128
	m.G0 = c
	m.StepsLeft = b - 1
	ir = Fn99(m, 11252420)
	a = m.M
	b = m.StepsLeft
	is = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if is&65534 == 64 {
		goto at
	}
	cU = 4
au:
	it = *(*int32)(unsafe.Add(a, uint32(l1+cU)))
	*(*int32)(unsafe.Add(a, _consts[170])) = it
	iu = *(*int32)(unsafe.Add(a, _consts[197]))
	if iu == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn5026(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5045(m, ir, l0, l1)
	a = m.M
	b = m.StepsLeft
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	m.G0 = c + 128
	m.StepsLeft = b
	return
at:
	cU = 20
	goto au
av:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch C + -512 {
	case 0, 1, 2, 3, 4, 38:
		goto u
	case 5:
		goto aw
	case 6:
		goto ax
	case 7:
		goto ay
	case 8:
		goto az
	case 9:
		goto aA
	case 10, 11:
		goto aB
	case 12, 13:
		goto aC
	case 14, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37:
		goto v
	case 15:
		goto aD
	case 16:
		goto aE
	case 17:
		goto aF
	case 18:
		goto aG
	case 19:
		goto aH
	case 35:
		goto aI
	case 39:
		goto aJ
	default:
	}
	switch C + -256 {
	case 0:
		goto u
	case 1:
		goto aK
	case 2, 6, 20, 21, 22, 23, 24, 25, 26:
		goto v
	case 3, 4:
		goto aL
	case 5:
		goto aM
	case 7, 8:
		goto aN
	case 9:
		goto aO
	case 10:
		goto aP
	case 11:
		goto aQ
	case 12:
		goto aR
	case 13:
		goto aS
	case 14, 15:
		goto aT
	case 16, 17:
		goto aU
	case 18:
		goto aV
	case 19:
		goto aW
	case 27:
		goto aX
	default:
	}
	switch C + -64 {
	case 0:
		goto aY
	case 1, 2, 4, 6, 7:
		goto v
	case 3:
		goto aZ
	case 5, 8:
		goto a0
	default:
	}
	switch C + -768 {
	case 0, 1, 2:
		goto u
	case 3:
		goto a1
	default:
	}
	switch C + -129 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	m.StepsLeft = b - 1
	wM = Fn4937(m, l0+8, l1)
	a = m.M
	b = m.StepsLeft
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	if wM == 0 {
		goto a4
	}
	wO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(wO)
	goto b
a:
	m.StepsLeft = b
	return
L:
	m.StepsLeft = b - 1
	Fn4960(m, c+56, aG)
	a = m.M
	b = m.StepsLeft
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w1 = Fn4984(m, 43, c+56, 0)
	a = m.M
	b = m.StepsLeft
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+32, aF)
	a = m.M
	b = m.StepsLeft
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w4 = Fn4976(m, l0, 31, c+32, 0)
	a = m.M
	b = m.StepsLeft
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w6 = Fn4982(m, 0)
	a = m.M
	b = m.StepsLeft
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
	w8 = 28
	ie = *(*int32)(unsafe.Add(a, _consts[173]))
	w9 = *(*int32)(unsafe.Add(a, uint32(ie)+64))
	ig = w9 + w1*w8
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+24)))
	if xa == 42 {
		goto a5
	}
	ih = 8
a6:
	xb = *(*int32)(unsafe.Add(a, uint32(ie)+60))
	*(*int32)(unsafe.Add(a, uint32(ig+ih))) = xb
	m.StepsLeft = b - 1
	Fn4960(m, c+8, nF)
	a = m.M
	b = m.StepsLeft
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	ii = 0
	m.StepsLeft = b - 1
	ij = Fn4918(m, ii, 31, c+8, ii)
	a = m.M
	b = m.StepsLeft
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(ij)+27)) = uint8(ik)
	il = l0 + 8
	if ik != 1 {
		goto a7
	}
	m.StepsLeft = b - 1
	xe = Fn4920(m, il)
	a = m.M
	b = m.StepsLeft
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	im = xe
a8:
	*(*int32)(unsafe.Add(a, uint32(ij)+12)) = im
	xh = 28
	in = *(*int32)(unsafe.Add(a, _consts[173]))
	xi = *(*int32)(unsafe.Add(a, uint32(in)+64))
	io = xi + w6*xh
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(io)+24)))
	if xj == 42 {
		goto a9
	}
	ip = 8
ba:
	xk = *(*int32)(unsafe.Add(a, uint32(in)+60))
	*(*int32)(unsafe.Add(a, uint32(io+ip))) = xk
	goto b
M:
	wS = 28
	ib = *(*int32)(unsafe.Add(a, _consts[173]))
	wT = *(*int32)(unsafe.Add(a, uint32(ib)+64))
	ic = wT + ia*wS
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+24)))
	if wU == 42 {
		goto bb
	}
	id = 8
bc:
	wV = *(*int32)(unsafe.Add(a, uint32(ib)+60))
	*(*int32)(unsafe.Add(a, uint32(ic+id))) = wV
	wW = *(*int32)(unsafe.Add(a, _consts[198]))
	m.StepsLeft = b - 1
	Fn5251(m, wW)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	wY = *(*int32)(unsafe.Add(a, _consts[198]))
	m.StepsLeft = b - 1
	Fn5411(m, wY)
	a = m.M
	b = m.StepsLeft
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = 0
	*(*int32)(unsafe.Add(a, _consts[198])) = oh
	goto b
N:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	goto b
a0:
	m.StepsLeft = b - 1
	wK = Fn4946(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	goto b
aX:
	wG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, wG)
	a = m.M
	b = m.StepsLeft
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	h7 = 0
	m.StepsLeft = b - 1
	wI = Fn4918(m, h7, 108, c+104, h7)
	a = m.M
	b = m.StepsLeft
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	h8 = 1
	*(*int32)(unsafe.Add(a, uint32(wI)+16)) = h8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h8)
	goto b
aI:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	uS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, uS)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, _consts[173]))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+44))
	*(*int32)(unsafe.Add(a, uint32(hd)+44)) = he + 1
	uU = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(uU)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	as = q + 12
	cu = hf
	cv = as
	Q = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != 0 {
		goto be
	}
	at = hf
	au = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uV = base.B2i32(uint32(at) <= uint32(au))
	if uint32(at) <= uint32(au) {
		hi = at
		goto bg
	}
	uW = *(*int32)(unsafe.Add(a, uint32(as+au<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(uW)+8))
	if cw == 0 {
		hh = at
		goto O
	}
	a6 = cw + 12
	cx = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uX = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if uint32(uX) <= uint32(cx) {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn4931(m, a6)
	a = m.M
	b = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(a6)))
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(hg))))
	if uZ != 64 {
		goto bj
	}
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+16)))
	switch u0 + -4 {
	case 0, 2:
		goto bk
	default:
	}
bj:
	u2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hi = u2
bg:
	cy = uV & base.B2i32(1 < uint32(Q))
	cz = hi
	cA = as
	a7 = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz != 0 {
		goto bm
	}
	if cy == 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	cB = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	hj = 0
	m.StepsLeft = b - 1
	Fn5199(m, cB, Q, hj, hj)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cB
	u5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(u5)
	m.StepsLeft = b - 1
	cC = Fn4918(m, 0, 195, c+104, c+56)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, _consts[173]))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+25)))
	if u7 != 1 {
		cE = cD
		goto P
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(cD)+120))
	u9 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	hk = u8 + u9<<4
	va = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+9)))
	if va == 0 {
		cE = cD
		goto P
	}
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	vb = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = vb + 1
	vc = *(*int32)(unsafe.Add(a, _consts[173]))
	cE = vc
P:
	vd = *(*int32)(unsafe.Add(a, uint32(cE)+64))
	ve = base.I32_div_s(cC-vd, int32(28))
	R = cB
	av = 0
	cI = ve
	cJ = 0
bo:
	vB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	cK = Fn5419(m, 4, vB, 0)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	if a7&1 != 0 {
		goto Q
	}
	if cy != 0 {
		goto bp
	}
	vD = 28
	hy = *(*int32)(unsafe.Add(a, _consts[173]))
	vE = *(*int32)(unsafe.Add(a, uint32(hy)+64))
	hz = vE + cJ*vD
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+24)))
	if vF == 42 {
		goto bq
	}
	hA = 8
br:
	vG = *(*int32)(unsafe.Add(a, uint32(hy)+60))
	*(*int32)(unsafe.Add(a, uint32(hz+hA))) = vG
bp:
	if R == 0 {
		goto bs
	}
	vH = 28
	hB = *(*int32)(unsafe.Add(a, _consts[173]))
	vI = *(*int32)(unsafe.Add(a, uint32(hB)+64))
	vJ = *(*int32)(unsafe.Add(a, uint32(hB)+60))
	*(*int32)(unsafe.Add(a, uint32(vI+cI*vH)+16)) = vJ
bs:
	hC = 0
	m.StepsLeft = b - 1
	cL = Fn4918(m, hC, 197, c+104, hC)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+25)))
	if vL != 1 {
		goto R
	}
	vM = *(*int32)(unsafe.Add(a, _consts[173]))
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+120))
	vO = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	hD = vN + vO<<4
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+9)))
	if vP == 0 {
		goto R
	}
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	vQ = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = vQ + 1
R:
	vR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if vR != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = 1
Q:
	hF = l0 + 8
	hG = 0
	hH = 1
	bc = hG
	aw = hG
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bc) < uint32(hI) {
		goto bu
	}
	if hI != 0 {
		goto bv
	}
	hJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hJ
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hJ)
bv:
	cS = 0
	cT = cK
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(wo) <= uint32(cS) {
		goto bx
	}
	wp = *(*int32)(unsafe.Add(a, uint32(cT)))
	wq = 28
	hY = *(*int32)(unsafe.Add(a, _consts[173]))
	wr = *(*int32)(unsafe.Add(a, uint32(hY)+64))
	hZ = wr + wp*wq
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+24)))
	if ws == 42 {
		goto by
	}
	h0 = 8
bz:
	wt = *(*int32)(unsafe.Add(a, uint32(hY)+60))
	*(*int32)(unsafe.Add(a, uint32(hZ+h0))) = wt
	cS = cS + 1
	cT = cT + 4
	goto bw
aJ:
	ud = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ue = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if ue != 72 {
		goto bA
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uf&1 == 0 {
		goto bB
	}
bA:
	m.StepsLeft = b - 1
	Fn4960(m, c+104, ud)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if uh&12 == 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	ui = Fn4976(m, c+80, 31, c+104, 0)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
bD:
	m.StepsLeft = b - 1
	uk = Fn416(m, c+80)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn437(m, 128, uk)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if g5 != 516 {
		hc = g5
		goto bE
	}
	un = *(*int32)(unsafe.Add(a, uint32(g)+12))
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(un))))
	if uo != 3 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	up = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if up != 64 {
		a4 = P
		goto m
	}
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if uq != 6 {
		a4 = P
		goto m
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ur = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	if ur != 6 {
		a4 = P
		goto m
	}
	g7 = g6 + 16
	g8 = 8401564
	if g7 != g8 {
		goto bF
	}
	ct = 0
S:
	if ct != 0 {
		goto bG
	}
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	hc = uu
bE:
	switch hc&65535 + -768 {
	case 0:
		goto bH
	default:
	case 2:
		goto bI
	}
w:
	m.StepsLeft = b - 1
	Fn4960(m, c+56, g)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uL = Fn416(m, c+56)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uN = Fn428(m, 516, uL, a3)
	a = m.M
	b = m.StepsLeft
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	a5 = uN
x:
	m.StepsLeft = b - 1
	Fn4959(m, c+104)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, l0, a5)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto b
v:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	xH = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xJ
	goto b
bJ:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8420733, 0)
	a = m.M
	b = m.StepsLeft
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8479215, 0)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8420733, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8522556, 0)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8397825, 0)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8420733, 0)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8438447, 0)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8474265, 0)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cp = c + 112
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+8)))
	if gZ != 10 {
		g1 = cp
		g2 = gZ
		goto bS
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cp)))
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+16)))
	g1 = g0 + 8
	g2 = tZ
bS:
	g3 = g2 & 255
	switch g3 {
	case 0:
		g4 = 8464064
		goto T
	default:
	case 2:
		goto bT
	case 3:
		goto bU
	case 8:
		goto bV
	}
	m.StepsLeft = b - 1
	t3 = Fn3416(m, g3)
	a = m.M
	b = m.StepsLeft
	a2 = t3
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8431018, c)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aZ)
	gD = c + 88
	cc = c + 112
	s0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gE = -1
	cd = aZ
	ce = l1 + 12
	gF = s0
	j = aZ
	z = gE
	cf = aZ
	O = gE
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gF) <= uint32(cd) {
		goto bX
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ce)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+2)))
	if ch&3 == 0 {
		goto n
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if ci == 512 {
		goto bY
	}
	if ci != 256 {
		goto n
	}
bY:
	if ch&1 == 0 {
		goto bZ
	}
	gG = 8509437
b0:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, gG, 0)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	Fn4960(m, c+104, cg)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if s3 != 1 {
		goto b1
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if s4 == 6 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn5114(m, cc)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
b2:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	s6 = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	if s6 == 0 {
		goto b3
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if s7 != 1 {
		goto b4
	}
	m.StepsLeft = b - 1
	s8 = Fn5149(m, gD, gD, cc)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
b3:
	m.StepsLeft = b - 1
	Fn5095(m, cc)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	cl = j
	cm = z
	cn = cf
	co = O
U:
	tY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = cd + 1
	ce = ce + 4
	gF = tY
	j = cl
	z = cm
	cf = cn
	O = co
	goto bW
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	sG = Fn4942(m, l0+8, aV)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if sG == 0 {
		goto b5
	}
	sI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(sI)
	goto b
aw:
	m.StepsLeft = b - 1
	Fn4931(m, l1+8)
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4931(m, l1+12)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if sm != 64 {
		goto d
	}
	sn = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if sn != 64 {
		goto d
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	if so != 6 {
		goto d
	}
	sp = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	m.StepsLeft = b - 1
	p = Fn4940(m, ca)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sr = Fn4941(m, l0+8, p, sp)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	if sr == 0 {
		goto b6
	}
	st = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(st)
	su = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if su&64 != 0 {
		goto b
	}
	sv = *(*int32)(unsafe.Add(a, uint32(p)))
	gq = sv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gq
	if gq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	goto b
aK:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+2)))
	m.StepsLeft = b - 1
	i = Fn4938(m, b2, rP, c+56)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	rR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if rR != 24 {
		goto b7
	}
	b3 = i + 16
	b4 = 10169984
	fU = 24
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fV != fW {
		goto b9
	}
	fX = 1
	fY = fU + -1
	if fY != 0 {
		b3 = b3 + fX
		b4 = b4 + fX
		fU = fY
		goto b8
	}
	fZ = 0
ca:
	if fZ == 0 {
		goto cb
	}
b7:
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+2)))
	if rS == 2 {
		goto e
	}
	rT = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if rT != 24 {
		goto e
	}
	b5 = b2 + 16
	b6 = 10169984
	f0 = 24
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if f1 != f2 {
		goto cd
	}
	f3 = 1
	f4 = f0 + -1
	if f4 != 0 {
		b5 = b5 + f3
		b6 = b6 + f3
		f0 = f4
		goto cc
	}
	f5 = 0
ce:
	if f5 != 0 {
		goto e
	}
cb:
	f6 = 11252344
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(f6)))
	if al == 0 {
		goto e
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if f7 == 132 {
		goto cg
	}
	if f7 != 281 {
		goto e
	}
	rU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(rU)
	rV = *(*int32)(unsafe.Add(a, uint32(al)+8))
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rW
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if rX&64 != 0 {
		goto b
	}
	rY = *(*int32)(unsafe.Add(a, uint32(i)))
	f8 = rY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f8
	if f8 != 0 {
		goto b
	}
	goto N
a2:
	ad = l0 + 8
	m.StepsLeft = b - 1
	q6 = Fn4936(m, ad, l1)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	if q6 == 0 {
		goto ch
	}
	q8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q8)
	goto b
aP:
	qT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8512190, 0)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(qW)
	xE = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = xE
	qX = int32(*(*uint16)(unsafe.Add(a, _consts[200])))
	*(*uint16)(unsafe.Add(a, uint32(J)+24)) = uint16(qX)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = J
	m.StepsLeft = b - 1
	qY = Fn421(m, c+104)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q0 = Fn437(m, 128, qT)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q2 = Fn428(m, 516, qY, q0)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, l0, q2)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+104)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	goto b
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fC = 0
	m.StepsLeft = b - 1
	qL = Fn4976(m, c+104, 57, fC, fC)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	if qN != 256 {
		goto ci
	}
	fD = 0
	m.StepsLeft = b - 1
	qO = Fn4969(m, l0, bS, fD, fD)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
cj:
	fE = 0
	m.StepsLeft = b - 1
	qR = Fn4918(m, fE, 58, c+104, fE)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	goto b
aN:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fk = 1
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(fl+-512) < 4 {
		bM = fk
		goto V
	}
	if fl == 256 {
		bM = fk
		goto V
	}
	bM = 0
V:
	if bM != 0 {
		goto ck
	}
	if C != 263 {
		goto cl
	}
	m.StepsLeft = b - 1
	fm = Fn427(m, 269, e)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = 14
	*(*uint16)(unsafe.Add(a, uint32(fm)+2)) = uint16(pY)
	m.StepsLeft = b - 1
	Fn4960(m, l0, fm)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto b
aR:
	pQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5038(m)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+104, pQ)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pT = Fn4918(m, l0, 73, c+104, 0)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(pT)+16)) = pV
	m.StepsLeft = b - 1
	Fn5039(m)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	goto b
aE:
	pD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, pE)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if pG != 1 {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn4987(m, c+104)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	pI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pI)
	goto b
aV:
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5013(m)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	py = *(*int32)(unsafe.Add(a, _consts[173]))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+5)))
	if pz&16 != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+104, pw)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pB = Fn4976(m, l0, 166, c+104, 0)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	goto b
aF:
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	pk = *(*int32)(unsafe.Add(a, _consts[173]))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+4))
	m.StepsLeft = b - 1
	Fn5013(m)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	if fc != 0 {
		goto cn
	}
	bI = 0
co:
	if I == 0 {
		goto cp
	}
	fd = pl & 4096
	if fd == 0 {
		goto W
	}
	fe = 1
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(ff+-512) < 4 {
		bJ = fe
		goto X
	}
	if ff == 256 {
		bJ = fe
		goto X
	}
	bJ = 0
X:
	if bJ == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4974(m, I)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	fg = 1
	m.StepsLeft = b - 1
	pp = Fn4975(m, c+104, I, fg, fg)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
cq:
	m.StepsLeft = b - 1
	ps = Fn4918(m, l0, 160, c+104, bI)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	if fd == 0 {
		goto b
	}
	bK = 1
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(bL+-768) < 3 {
		aJ = bK
		goto z
	}
	if bL == 516 {
		aJ = bK
		goto z
	}
	if bL == 551 {
		aJ = bK
		goto z
	}
	aJ = 0
z:
	if aJ == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ps)+16)) = 1
	goto b
aQ:
	pg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, pg)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	fb = 0
	m.StepsLeft = b - 1
	pi = Fn4918(m, fb, 136, c+104, fb)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(pi)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bH)
	goto b
aH:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	oh = *(*int32)(unsafe.Add(a, _consts[198]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4967(m, k)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	bz = 0
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if oj != 256 {
		Z = bz
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if ok != 64 {
		Z = bz
		goto g
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+16)))
	if ol != 6 {
		Z = bz
		goto g
	}
	om = 0
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	on = *(*int32)(unsafe.Add(a, _consts[20]))
	bC = *(*int32)(unsafe.Add(a, uint32(on)+84))
	if bB != bC {
		goto cr
	}
	eS = 1
cs:
	if eS != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	eT = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = eT
	eU = 0
	m.StepsLeft = b - 1
	Fn5199(m, eT, eU, 2685, eU)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = 1
	m.StepsLeft = b - 1
	os = Fn4975(m, c+104, k, 3, 0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, _consts[173]))
	eV = *(*int32)(unsafe.Add(a, uint32(ou)+60))
	m.StepsLeft = b - 1
	ov = Fn4976(m, l0, 169, c+104, 0)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = 0
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ox != 512 {
		goto ct
	}
	m.StepsLeft = b - 1
	Fn5031(m, c+56, eP, k)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
cu:
	*(*int32)(unsafe.Add(a, _consts[197])) = 2
	m.StepsLeft = b - 1
	oA = Fn4975(m, c+80, k, 1, 0)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, _consts[173]))
	oC = *(*int32)(unsafe.Add(a, uint32(eW)+60))
	oD = *(*int32)(unsafe.Add(a, uint32(eW)+64))
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if oE != 512 {
		eX = 0
		goto cv
	}
	oF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	oG = Fn5034(m, oF)
	a = m.M
	b = m.StepsLeft
	eX = oG
cv:
	if eX != 0 {
		goto cw
	}
	H = oD + oC*28
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	switch oH + -512 {
	case 0:
		goto cx
	case 1, 2:
		goto cy
	case 3:
		goto cz
	default:
	}
cw:
	m.StepsLeft = b - 1
	oI = Fn4976(m, c+32, 22, c+80, c+56)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
A:
	e1 = 0
	m.StepsLeft = b - 1
	e2 = Fn4976(m, e1, 31, c+32, e1)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(e2)+27)) = uint8(e3)
	e4 = l0 + 8
	if e3 != 1 {
		goto cA
	}
	m.StepsLeft = b - 1
	oU = Fn4920(m, e4)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	e5 = oU
cB:
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = e5
	bD = *(*int32)(unsafe.Add(a, _consts[198]))
	oX = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	oZ = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	aH = oY
	bE = oZ
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE == 0 {
		ia = eV
		goto M
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+8))))
	if o0 == 0 {
		goto cD
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(o1))))
	switch o2 + -2 {
	case 0, 2:
		goto cE
	default:
	}
cD:
	aH = aH + (oX<<1&8 ^ 24)
	bE = bE + -1
	goto cC
aG:
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n3 = Fn4975(m, c+104, n2, 3, 0)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, _consts[173]))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+60))
	m.StepsLeft = b - 1
	n7 = Fn4976(m, l0, 169, c+104, 0)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, n1)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	eJ = 0
	m.StepsLeft = b - 1
	eK = Fn4976(m, eJ, 31, c+80, eJ)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(eK)+27)) = uint8(eL)
	eM = l0 + 8
	if eL != 1 {
		goto cF
	}
	m.StepsLeft = b - 1
	ob = Fn4920(m, eM)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	eN = ob
cG:
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = eN
	oe = 28
	eO = *(*int32)(unsafe.Add(a, _consts[173]))
	of = *(*int32)(unsafe.Add(a, uint32(eO)+64))
	og = *(*int32)(unsafe.Add(a, uint32(eO)+60))
	*(*int32)(unsafe.Add(a, uint32(of+n6*oe)+8)) = og
	goto b
a1:
	nF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if nG != 771 {
		goto Y
	}
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+2)))
	if nH == 1 {
		goto Y
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if nI == 0 {
		goto cH
	}
	if aF == 0 {
		goto cI
	}
	eA = 8518473
cJ:
	m.StepsLeft = b - 1
	Fn5342(m, 64, eA, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	goto L
aM:
	nx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, nx)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if ez == 1 {
		goto cK
	}
	if ez != 18 {
		goto cL
	}
	m.StepsLeft = b - 1
	nz = Fn4976(m, l0, 52, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto b
aT:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4967(m, Y)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	switch nj + -513 {
	case 0, 1:
		goto cM
	case 2:
		goto cN
	default:
	}
	m.StepsLeft = b - 1
	by = Fn4975(m, c+104, Y, 2, 0)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if by == 0 {
		goto Z
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(by)+24)))
	if nt != 87 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = 4
Z:
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nu == 270 {
		goto cO
	}
	ey = 35
cP:
	m.StepsLeft = b - 1
	nv = Fn4976(m, l0, ey, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto b
aU:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4967(m, X)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	switch mW + -513 {
	case 0, 1:
		goto cQ
	case 2:
		goto cR
	default:
	}
	m.StepsLeft = b - 1
	bx = Fn4975(m, c+104, X, 2, 0)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if bx == 0 {
		goto aa
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+24)))
	if ne != 87 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = 4
aa:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nf == 272 {
		goto cS
	}
	es = 37
cT:
	m.StepsLeft = b - 1
	ng = Fn4976(m, l0, es, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto b
aC:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	mf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, mf)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if mh != 1 {
		goto cU
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dS != 524 {
		dT = dS
		goto cV
	}
	m.StepsLeft = b - 1
	mi = Fn5140(m, c+112)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if mi == 0 {
		goto cW
	}
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dT = mk
cV:
	if dT&65535 != 525 {
		goto ab
	}
	m.StepsLeft = b - 1
	ml = Fn5140(m, c+112)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if ml == 0 {
		goto ab
	}
cW:
	mn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(mn)
	m.StepsLeft = b - 1
	mo = Fn5140(m, c+112)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if mo != 0 {
		goto cX
	}
	dU = 2
cY:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dU
ac:
	m.StepsLeft = b - 1
	Fn5095(m, c+112)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	goto b
aL:
	l4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, l4)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if l6 != 1 {
		goto ad
	}
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dO = c + 112
	m.StepsLeft = b - 1
	l8 = Fn4935(m, l0+8, l7, dO)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if l8 == 0 {
		goto ad
	}
	ma = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ma)
	m.StepsLeft = b - 1
	Fn5095(m, dO)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	goto b
aS:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	lT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, lT)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if lV != 1 {
		goto ae
	}
	dN = c + 112
	m.StepsLeft = b - 1
	lW = Fn4934(m, l0+8, dM, dN)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if lW == 0 {
		goto ae
	}
	lY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lY)
	m.StepsLeft = b - 1
	Fn5095(m, dN)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto b
aB:
	lE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	lF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, lF)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, lE)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if lI != 1 {
		goto af
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lJ&255 != 1 {
		goto af
	}
	lK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lK)
	dI = c + 88
	dJ = c + 112
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if lL == 522 {
		goto cZ
	}
	dK = 85
c0:
	m.StepsLeft = b - 1
	lM = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, l0+8, dI, dJ)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, dJ)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, dI)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto b
aA:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, k8)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, k7)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if lb != 1 {
		goto B
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lc&255 != 1 {
		goto B
	}
	dy = c + 112
	dz = c + 88
	m.StepsLeft = b - 1
	ld = Fn4933(m, l0+8, n, dy, dz)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld == 0 {
		goto B
	}
	lf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lf)
	m.StepsLeft = b - 1
	Fn5095(m, dy)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, dz)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto b
az:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4967(m, l)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if kv != 512 {
		du = 0
		goto c1
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	kx = Fn5034(m, kw)
	a = m.M
	b = m.StepsLeft
	du = kx
c1:
	if du != 0 {
		goto c2
	}
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	switch ky + -512 {
	case 0:
		goto c3
	case 1, 2:
		goto c4
	case 3:
		goto c5
	default:
	}
c2:
	m.StepsLeft = b - 1
	kz = Fn99(m, 11252352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kA = Fn5028(m, c+104, l, 2, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, aC)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kD = Fn5029(m, kz)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kF = Fn4976(m, l0, 26, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(kF)+16)) = aB
	goto b
aD:
	kg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if kh != 71 {
		goto c6
	}
	m.StepsLeft = b - 1
	Fn4948(m, c+104, bu, 0)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
c7:
	dq = 0
	m.StepsLeft = b - 1
	V = Fn4918(m, l0, 68, dq, dq)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if dr != 1 {
		goto c8
	}
	kl = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+25)) = uint8(kl)
	km = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	kn = Fn5004(m, km)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = kn
	ds = *(*int32)(unsafe.Add(a, _consts[173]))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+52))
	*(*int32)(unsafe.Add(a, uint32(ds)+52)) = dt + 4
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = dt
c9:
	kq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	kr = Fn5036(m, c+80, kg, 0, kq)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4987(m, c+80)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto b
ay:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = 0
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if jE != 256 {
		T = bl
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if jF != 64 {
		T = bl
		goto h
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	if jG != 6 {
		T = bl
		goto h
	}
	jH = 0
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	jI = *(*int32)(unsafe.Add(a, _consts[20]))
	bo = *(*int32)(unsafe.Add(a, uint32(jI)+84))
	if bn != bo {
		goto da
	}
	dk = 1
db:
	if dk != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn4967(m, D)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4974(m, v)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	az = 0
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if jN != 256 {
		U = az
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if jO != 64 {
		U = az
		goto o
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	if jP != 6 {
		U = az
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if jQ != 7 {
		U = az
		goto o
	}
	m.StepsLeft = b - 1
	jR = Fn7207(m, dl+16, 8522611, 7)
	a = m.M
	b = m.StepsLeft
	U = base.B2i32(jR == 0)
o:
	if U != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	jS = Fn99(m, 11252352)
	a = m.M
	b = m.StepsLeft
	dm = 1
	m.StepsLeft = b - 1
	jT = Fn5028(m, c+104, D, dm, dm)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	dn = 1
	m.StepsLeft = b - 1
	jV = Fn4975(m, c+80, v, dn, dn)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if jX != 256 {
		goto dc
	}
	jY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(jY))))
	if jZ == 64 {
		goto C
	}
dc:
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if j0 == 67 {
		goto C
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if j1&255 == 8 {
		goto C
	}
	do = c + 80
	m.StepsLeft = b - 1
	j2 = Fn4918(m, do, 140, do, 0)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
C:
	m.StepsLeft = b - 1
	r = Fn5029(m, jS)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if j5 == 4 {
		goto dd
	}
	bq = 1
	br = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(br+-768) < 3 {
		aA = bq
		goto D
	}
	if br == 516 {
		aA = bq
		goto D
	}
	if br == 551 {
		aA = bq
		goto D
	}
	aA = 0
D:
	if aA != 0 {
		goto bN
	}
dd:
	bs = 1
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(bt+-768) < 3 {
		E = bs
		goto E
	}
	if bt == 516 {
		E = bs
		goto E
	}
	if bt == 551 {
		E = bs
		goto E
	}
	E = 0
E:
	if r == 0 {
		goto ag
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if dp == 174 {
		goto de
	}
	if dp != 85 {
		goto ag
	}
	j6 = 32
	*(*uint8)(unsafe.Add(a, uint32(r)+24)) = uint8(j6)
	j7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j7&-2 | E
	m.StepsLeft = b - 1
	j8 = Fn4996(m, c+80)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	xm = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xo
	goto b
ax:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = 0
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if iB != 256 {
		S = bf
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if iC != 64 {
		S = bf
		goto i
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if iD != 6 {
		S = bf
		goto i
	}
	iE = 0
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	iF = *(*int32)(unsafe.Add(a, _consts[20]))
	bi = *(*int32)(unsafe.Add(a, uint32(iF)+84))
	if bh != bi {
		goto df
	}
	cZ = 1
dg:
	if cZ != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn4967(m, f)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if iJ != 512 {
		c0 = 0
		goto dh
	}
	iK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	iL = Fn5034(m, iK)
	a = m.M
	b = m.StepsLeft
	c0 = iL
dh:
	if c0 != 0 {
		goto di
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch c1 + -512 {
	case 0:
		goto dj
	case 1, 2:
		goto dk
	case 3:
		goto dl
	default:
	}
	if c1 == 129 {
		goto dm
	}
di:
	m.StepsLeft = b - 1
	iM = Fn99(m, 11252352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iN = Fn5028(m, c+104, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, h)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iQ = Fn5029(m, iM)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if iS&65534 == 64 {
		goto dn
	}
	c2 = 4
do:
	iT = *(*int32)(unsafe.Add(a, uint32(f+c2)))
	*(*int32)(unsafe.Add(a, _consts[170])) = iT
	m.StepsLeft = b - 1
	iU = Fn4976(m, l0, 22, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto b
u:
	cW = 0
	m.StepsLeft = b - 1
	iz = Fn4975(m, l0, l1, cW, cW)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto b
aY:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iw
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	if cV&65280 == 0 {
		goto dp
	}
	ix = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ix + 1
dp:
	iy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iy)
	goto b
i:
	cZ = S
	goto dg
df:
	cX = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if cX != iG {
		S = iE
		goto i
	}
	cY = 16
	m.StepsLeft = b - 1
	iH = Fn7207(m, bh+cY, bi+cY, cX)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(iH == 0)
	goto i
dm:
	c9 = 0
	bj = f + 12
	bk = c9
	ax = c9
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(jk) <= uint32(bk) {
		goto dr
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ay == 0 {
		dd = ax
		goto ds
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	if jl == 129 {
		goto dt
	}
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2)))
	dc = jm
du:
	dd = base.B2i32((dc|ax&1)&65535 != 0)
ds:
	bj = bj + 4
	bk = bk + 1
	ax = dd
	goto dq
dk:
	m.StepsLeft = b - 1
	jc = Fn99(m, 11252352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jd = Fn5032(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, h)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c7 = Fn5029(m, jc)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	c8 = 2
	*(*uint8)(unsafe.Add(a, uint32(c7)+27)) = uint8(c8)
	jh = 24
	*(*uint8)(unsafe.Add(a, uint32(c7)+24)) = uint8(jh)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c8)
	m.StepsLeft = b - 1
	ji = Fn4996(m, c+80)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	goto b
dj:
	m.StepsLeft = b - 1
	i4 = Fn99(m, 11252352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i5 = Fn5030(m, l0, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5031(m, c+80, h, f)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c5 = Fn5029(m, i4)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	c6 = 2
	*(*uint8)(unsafe.Add(a, uint32(c5)+27)) = uint8(c6)
	i9 = 23
	*(*uint8)(unsafe.Add(a, uint32(c5)+24)) = uint8(i9)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c6)
	m.StepsLeft = b - 1
	ja = Fn4996(m, c+80)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto b
dl:
	m.StepsLeft = b - 1
	iW = Fn99(m, 11252352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iX = Fn5028(m, l0, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, h)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c3 = Fn5029(m, iW)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	c4 = 2
	*(*uint8)(unsafe.Add(a, uint32(c3)+27)) = uint8(c4)
	i1 = 25
	*(*uint8)(unsafe.Add(a, uint32(c3)+24)) = uint8(i1)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c4)
	m.StepsLeft = b - 1
	i2 = Fn4996(m, c+80)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto b
dn:
	c2 = 20
	goto do
p:
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	m.StepsLeft = b - 1
	Fn4991(m, l0, f, c+80, jC)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto b
dv:
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ju != 256 {
		goto dw
	}
	m.StepsLeft = b - 1
	jv = Fn4962(m, c+56, h, 0)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	if jv != -1 {
		goto dx
	}
	dh = 0
	m.StepsLeft = b - 1
	jx = Fn4969(m, c+80, h, dh, dh)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	goto p
dr:
	if ax&1 == 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	jn = Fn4973(m, h)
	a = m.M
	b = m.StepsLeft
	if jn != 0 {
		de = 1
		goto dy
	}
	m.StepsLeft = b - 1
	jo = Fn4978(m, h)
	a = m.M
	b = m.StepsLeft
	de = jo
dy:
	if de == 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn4974(m, h)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	df = 1
	m.StepsLeft = b - 1
	jq = Fn4975(m, c+80, h, df, df)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	dg = c + 80
	m.StepsLeft = b - 1
	js = Fn4918(m, dg, 140, dg, 0)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto p
dt:
	m.StepsLeft = b - 1
	db = Fn4989(m, da)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(db)
	dc = db
	goto du
dw:
	m.StepsLeft = b - 1
	Fn4960(m, c+80, h)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto p
dx:
	m.StepsLeft = b - 1
	jz = Fn4976(m, c+80, 31, c+56, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	goto p
h:
	dk = T
	goto db
da:
	di = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if di != jJ {
		T = jH
		goto h
	}
	dj = 16
	m.StepsLeft = b - 1
	jK = Fn7207(m, bn+dj, bo+dj, di)
	a = m.M
	b = m.StepsLeft
	T = base.B2i32(jK == 0)
	goto h
ag:
	m.StepsLeft = b - 1
	ke = Fn4918(m, l0, 30, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ke)+16)) = E
	goto b
de:
	ka = 33
	*(*uint8)(unsafe.Add(a, uint32(r)+24)) = uint8(ka)
	kb = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = kb&-2 | E
	m.StepsLeft = b - 1
	kc = Fn4996(m, c+80)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	xp = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xr
	goto b
c6:
	m.StepsLeft = b - 1
	Fn5035(m, c+104, bu, 512)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto c7
c8:
	*(*uint8)(unsafe.Add(a, uint32(V)+25)) = uint8(dr)
	kp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = kp
	goto c9
c4:
	m.StepsLeft = b - 1
	kY = Fn99(m, 11252352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kZ = Fn5032(m, l0, l, 2)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, aC)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn5029(m, kY)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	k3 = 28
	*(*uint8)(unsafe.Add(a, uint32(aE)+24)) = uint8(k3)
	dx = 2
	*(*uint8)(unsafe.Add(a, uint32(aE)+27)) = uint8(dx)
	k4 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = aB
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dx)
	m.StepsLeft = b - 1
	k5 = Fn4996(m, c+80)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k5)+16)) = k4
	goto b
c3:
	m.StepsLeft = b - 1
	kQ = Fn99(m, 11252352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kR = Fn5030(m, l0, l, 2, 0)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5031(m, c+80, aC, l)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bv = Fn5029(m, kQ)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	dw = 2
	*(*uint8)(unsafe.Add(a, uint32(bv)+27)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = aB
	kV = 27
	*(*uint8)(unsafe.Add(a, uint32(bv)+24)) = uint8(kV)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dw)
	m.StepsLeft = b - 1
	kW = Fn4996(m, c+80)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	goto b
c5:
	m.StepsLeft = b - 1
	kH = Fn99(m, 11252352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kI = Fn5028(m, l0, l, 2, 0)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, aC)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn5029(m, kH)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = 29
	*(*uint8)(unsafe.Add(a, uint32(aD)+24)) = uint8(kM)
	dv = 2
	*(*uint8)(unsafe.Add(a, uint32(aD)+27)) = uint8(dv)
	kN = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = aB
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dv)
	m.StepsLeft = b - 1
	kO = Fn4996(m, c+80)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(kO)+16)) = kN
	goto b
B:
	if n&65534 != 16 {
		goto dz
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if li != 1 {
		goto dA
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if uint32((lj+-4)&255) < 253 {
		W = n
		goto j
	}
	m.StepsLeft = b - 1
	lk = Fn4976(m, l0, 123, c+80, 0)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if n == 16 {
		goto dB
	}
	dB = int32(int64(int32(-1)<<(uint(dA)%32)) + int64(int32(1022)))
dC:
	*(*int32)(unsafe.Add(a, uint32(lk)+16)) = dB
	goto b
j:
	m.StepsLeft = b - 1
	lC = Fn4976(m, l0, W&255, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto b
dz:
	if n != 8 {
		W = n
		goto j
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if lq != 1 {
		goto F
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch lr + -6 {
	case 0:
		goto F
	case 1:
		goto dD
	default:
	}
	m.StepsLeft = b - 1
	Fn5114(m, c+112)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
F:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lv != 1 {
		goto G
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch lw + -6 {
	case 0:
		goto G
	case 1:
		goto dE
	default:
	}
	m.StepsLeft = b - 1
	Fn5114(m, c+88)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
G:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lA&255 == 1 {
		goto dF
	}
	dG = 8
dG:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if lB == 1 {
		goto dH
	}
	dH = 8
dI:
	W = dH
	goto j
dA:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lm != 1 {
		W = n
		goto j
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if uint32((ln+-4)&255) < 253 {
		W = n
		goto j
	}
	m.StepsLeft = b - 1
	lo = Fn4976(m, l0, 123, c+104, 0)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if n == 16 {
		goto dJ
	}
	dD = int32(int64(int32(-1)<<(uint(dC)%32)) + int64(int32(1022)))
dK:
	*(*int32)(unsafe.Add(a, uint32(lo)+16)) = dD
	goto b
dB:
	dB = int32(1) << (uint(dA) % 32)
	goto dC
dJ:
	dD = int32(1) << (uint(dC) % 32)
	goto dK
dD:
	dE = c + 104
	m.StepsLeft = b - 1
	ls = Fn4976(m, dE, 51, dE, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ls)+16)) = 6
	goto F
dE:
	dF = c + 80
	m.StepsLeft = b - 1
	lx = Fn4976(m, dF, 51, dF, 0)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(lx)+16)) = 6
	goto G
dF:
	dG = 53
	goto dG
dH:
	dH = dG
	goto dI
af:
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if lQ == 522 {
		goto dL
	}
	dL = 21
dM:
	m.StepsLeft = b - 1
	lR = Fn4976(m, l0, dL, c+80, c+104)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto b
cZ:
	dK = 84
	goto c0
dL:
	dL = 20
	goto dM
ae:
	m.StepsLeft = b - 1
	l2 = Fn4976(m, l0, dM&255, c+104, 0)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(dP)
	if mc == 259 {
		goto dN
	}
	dQ = -1
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dQ
	m.StepsLeft = b - 1
	md = Fn4976(m, l0, 3, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto b
dN:
	dQ = dP
	goto dO
cU:
	mz = *(*int32)(unsafe.Add(a, _consts[173]))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+60))
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if mB == 524 {
		goto dP
	}
	dX = 47
dQ:
	m.StepsLeft = b - 1
	s = Fn4918(m, 0, dX, c+104, 0)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if mD != 2 {
		goto dR
	}
	dY = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+27)) = uint8(dY)
	mE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = mE
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dY)
	mF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mF
dS:
	m.StepsLeft = b - 1
	Fn4960(m, c+80, dR)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	d5 = 0
	m.StepsLeft = b - 1
	d6 = Fn4918(m, d5, 52, c+80, d5)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(d6)+27)) = uint8(d7)
	d8 = l0 + 8
	if d7 != 1 {
		goto dT
	}
	m.StepsLeft = b - 1
	mO = Fn4920(m, d8)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	d9 = mO
dU:
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = d9
	mR = 28
	ea = *(*int32)(unsafe.Add(a, _consts[173]))
	mS = *(*int32)(unsafe.Add(a, uint32(ea)+64))
	eb = mS + mA*mR
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+24)))
	if mT == 42 {
		goto dV
	}
	ec = 8
dW:
	mU = *(*int32)(unsafe.Add(a, uint32(ea)+60))
	*(*int32)(unsafe.Add(a, uint32(eb+ec))) = mU
	goto b
ab:
	m.StepsLeft = b - 1
	Fn4960(m, c+80, dR)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if mr != 1 {
		goto dX
	}
	ms = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ms)
	dV = c + 88
	m.StepsLeft = b - 1
	mt = Fn5140(m, dV)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if mt != 0 {
		goto dY
	}
	dW = 2
dZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dW
	m.StepsLeft = b - 1
	Fn5095(m, dV)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto ac
cX:
	dU = 3
	goto cY
dX:
	m.StepsLeft = b - 1
	mw = Fn4976(m, l0, 52, c+80, 0)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto ac
dY:
	dW = 3
	goto dZ
dP:
	dX = 46
	goto dQ
dR:
	mG = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+27)) = uint8(mG)
	dZ = *(*int32)(unsafe.Add(a, _consts[173]))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(dZ)+44)) = d0 + d1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d0
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d2)
	if d2 != d1 {
		goto d0
	}
	mH = *(*int32)(unsafe.Add(a, _consts[173]))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+120))
	mJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d3 = mI + mJ<<4
	mK = *(*int32)(unsafe.Add(a, uint32(d3)))
	xs = *(*int64)(unsafe.Add(a, uint32(d3)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = xs
	d4 = mK
d1:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d4
	goto dS
d0:
	mL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d4 = mL
	goto d1
dT:
	mQ = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = mQ
	goto dU
dV:
	ec = 4
	goto dW
cR:
	bw = 0
	m.StepsLeft = b - 1
	G = Fn4972(m, bw, X, 2, bw, bw)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if m6 == 272 {
		goto d2
	}
	el = 41
d3:
	*(*uint8)(unsafe.Add(a, uint32(G)+24)) = uint8(el)
	m7 = 2
	*(*uint8)(unsafe.Add(a, uint32(G)+27)) = uint8(m7)
	em = *(*int32)(unsafe.Add(a, _consts[173]))
	en = *(*int32)(unsafe.Add(a, uint32(em)+44))
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(em)+44)) = en + eo
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = en
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(G)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ep)
	if ep != eo {
		goto d4
	}
	m8 = *(*int32)(unsafe.Add(a, _consts[173]))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+120))
	na = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eq = m9 + na<<4
	nb = *(*int32)(unsafe.Add(a, uint32(eq)))
	xu = *(*int64)(unsafe.Add(a, uint32(eq)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = xu
	er = nb
d5:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = er
	goto b
cQ:
	ed = 0
	m.StepsLeft = b - 1
	F = Fn4971(m, ed, X, 2, ed)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if mY == 272 {
		goto d6
	}
	ee = -121
d7:
	*(*uint8)(unsafe.Add(a, uint32(F)+24)) = uint8(ee)
	mZ = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+27)) = uint8(mZ)
	ef = *(*int32)(unsafe.Add(a, _consts[173]))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	eh = 1
	*(*int32)(unsafe.Add(a, uint32(ef)+44)) = eg + eh
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eg
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(F)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ei)
	if ei != eh {
		goto d8
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[173]))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+120))
	m2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ej = m1 + m2<<4
	m3 = *(*int32)(unsafe.Add(a, uint32(ej)))
	xt = *(*int64)(unsafe.Add(a, uint32(ej)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = xt
	ek = m3
d9:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ek
	goto b
d6:
	ee = -122
	goto d7
d8:
	m4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ek = m4
	goto d9
d2:
	el = 40
	goto d3
d4:
	nc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	er = nc
	goto d5
cS:
	es = 36
	goto cT
cN:
	ev = 0
	m.StepsLeft = b - 1
	ew = Fn4972(m, l0, Y, 2, ev, ev)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	np = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	nq = 2
	*(*uint8)(unsafe.Add(a, uint32(ew)+27)) = uint8(nq)
	if np == 270 {
		goto ea
	}
	ex = 39
eb:
	*(*uint8)(unsafe.Add(a, uint32(ew)+24)) = uint8(ex)
	nr = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(nr)
	goto b
cM:
	m.StepsLeft = b - 1
	et = Fn4971(m, l0, Y, 2, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	nm = 2
	*(*uint8)(unsafe.Add(a, uint32(et)+27)) = uint8(nm)
	if nl == 270 {
		goto ec
	}
	eu = -123
ed:
	*(*uint8)(unsafe.Add(a, uint32(et)+24)) = uint8(eu)
	nn = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(nn)
	goto b
ec:
	eu = -124
	goto ed
ea:
	ex = 38
	goto eb
cO:
	ey = 34
	goto cP
cL:
	m.StepsLeft = b - 1
	nC = Fn4976(m, l0, 51, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(nC)+16)) = nE
	goto b
cK:
	m.StepsLeft = b - 1
	Fn5342(m, 64, 8501429, 0)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	goto b
H:
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+104, nM)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = *(*int32)(unsafe.Add(a, _consts[173]))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+60))
	m.StepsLeft = b - 1
	nQ = Fn4976(m, l0, 152, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, nL)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	eB = 0
	m.StepsLeft = b - 1
	eC = Fn4976(m, eB, 31, c+80, eB)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(eC)+27)) = uint8(eD)
	eE = l0 + 8
	if eD != 1 {
		goto ee
	}
	m.StepsLeft = b - 1
	nU = Fn4920(m, eE)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	eF = nU
ef:
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = eF
	nX = 28
	eG = *(*int32)(unsafe.Add(a, _consts[173]))
	nY = *(*int32)(unsafe.Add(a, uint32(eG)+64))
	eH = nY + nP*nX
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+24)))
	if nZ == 42 {
		goto eg
	}
	eI = 8
eh:
	n0 = *(*int32)(unsafe.Add(a, uint32(eG)+60))
	*(*int32)(unsafe.Add(a, uint32(eH+eI))) = n0
	goto b
Y:
	if aF != 0 {
		goto L
	}
	goto H
cH:
	if aF == 0 {
		goto H
	}
	eA = 8518688
	goto cJ
cI:
	m.StepsLeft = b - 1
	Fn5342(m, 64, 8518585, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	goto H
ee:
	nW = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = nW
	goto ef
eg:
	eI = 4
	goto eh
cF:
	od = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = od
	goto cG
g:
	eS = Z
	goto cs
cr:
	eQ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if eQ != oo {
		Z = om
		goto g
	}
	eR = 16
	m.StepsLeft = b - 1
	op = Fn7207(m, bB+eR, bC+eR, eQ)
	a = m.M
	b = m.StepsLeft
	Z = base.B2i32(op == 0)
	goto g
ct:
	m.StepsLeft = b - 1
	Fn4960(m, c+56, eP)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	goto cu
cy:
	e0 = 2
	*(*uint8)(unsafe.Add(a, uint32(H+-1))) = uint8(e0)
	oQ = 24
	*(*uint8)(unsafe.Add(a, uint32(H+-4))) = uint8(oQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(e0)
	m.StepsLeft = b - 1
	oR = Fn4996(m, c+56)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	xB = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = xD
	goto A
cx:
	eZ = 2
	*(*uint8)(unsafe.Add(a, uint32(H+-1))) = uint8(eZ)
	oN = 23
	*(*uint8)(unsafe.Add(a, uint32(H+-4))) = uint8(oN)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eZ)
	m.StepsLeft = b - 1
	oO = Fn4996(m, c+56)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	xy = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = xA
	goto A
cz:
	eY = 2
	*(*uint8)(unsafe.Add(a, uint32(H+-1))) = uint8(eY)
	oK = 25
	*(*uint8)(unsafe.Add(a, uint32(H+-4))) = uint8(oK)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eY)
	m.StepsLeft = b - 1
	oL = Fn4996(m, c+56)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	xv = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = xx
	goto A
cA:
	oW = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = oW
	goto cB
cE:
	m.StepsLeft = b - 1
	o3 = Fn4982(m, 0)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	o5 = 28
	e6 = *(*int32)(unsafe.Add(a, _consts[173]))
	o6 = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	e7 = o6 + eV*o5
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+24)))
	if o7 == 42 {
		goto ei
	}
	e8 = 8
ej:
	o8 = *(*int32)(unsafe.Add(a, uint32(e6)+60))
	*(*int32)(unsafe.Add(a, uint32(e7+e8))) = o8
	bF = *(*int32)(unsafe.Add(a, _consts[198]))
	o9 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	pa = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	pb = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	aI = pa
	bG = pb
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bG != 0 {
		goto el
	}
	ia = o3
	goto M
ei:
	e8 = 4
	goto ej
el:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(aI+8))))
	if pc == 0 {
		goto ah
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	switch pd + -2 {
	case 0, 2:
		goto em
	default:
	}
ah:
	aI = aI + (o9<<1&8 ^ 24)
	bG = bG + -1
	goto ek
em:
	fa = 0
	m.StepsLeft = b - 1
	pe = Fn4918(m, fa, 70, e9, fa)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	goto ah
cn:
	m.StepsLeft = b - 1
	Fn4960(m, c+80, fc)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	bI = c + 80
	goto co
cp:
	m.StepsLeft = b - 1
	pu = Fn4918(m, l0, 160, 0, bI)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	goto b
W:
	m.StepsLeft = b - 1
	Fn4960(m, c+104, I)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	goto cq
cm:
	m.StepsLeft = b - 1
	Fn5035(m, c+80, pD, 896)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn4976(m, l0, 138, c+104, 0)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if fh != 1 {
		goto en
	}
	pL = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+26)) = uint8(pL)
	pM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	pN = Fn5004(m, pM)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = pN
	fi = *(*int32)(unsafe.Add(a, _consts[173]))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+52))
	*(*int32)(unsafe.Add(a, uint32(fi)+52)) = fj + 4
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = fj
	goto b
en:
	*(*uint8)(unsafe.Add(a, uint32(aa)+26)) = uint8(fh)
	pP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = pP
	goto b
ck:
	aK = 0
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if p1 != 256 {
		ab = aK
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	if p2 != 64 {
		ab = aK
		goto q
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	if p3 != 6 {
		ab = aK
		goto q
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	p4 = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if p4 != 7 {
		ab = aK
		goto q
	}
	m.StepsLeft = b - 1
	p5 = Fn7207(m, fn+16, 8522611, 7)
	a = m.M
	b = m.StepsLeft
	ab = base.B2i32(p5 == 0)
q:
	if ab == 0 {
		goto eo
	}
	p6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p6)
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if p7 == 264 {
		goto ep
	}
	fo = 2
eq:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fo
	goto b
cl:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8561136, 0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if p8 != 512 {
		fp = 0
		goto er
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	qa = Fn5034(m, p9)
	a = m.M
	b = m.StepsLeft
	fp = qa
er:
	if fp == 0 {
		goto es
	}
	fq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fq == 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+104, fq)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if qc != 1 {
		goto ai
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if qd&255 == 6 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn5114(m, c+112)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
ai:
	m.StepsLeft = b - 1
	qf = Fn4976(m, l0, 114, c+104, 0)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(qf)+16)) = base.B2i32(qh == 263) | 2
	goto b
ep:
	fo = 3
	goto eq
es:
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	qj = Fn5049(m, qi)
	a = m.M
	b = m.StepsLeft
	if qj == 0 {
		goto et
	}
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	ql = qk | 32768
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ql)
et:
	qm = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	switch qm + -512 {
	case 0:
		goto eu
	case 1, 2:
		goto ev
	case 3:
		goto ew
	default:
	}
	bO = 0
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if qn != 256 {
		ac = bO
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if qo != 64 {
		ac = bO
		goto k
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+16)))
	if qp != 6 {
		ac = bO
		goto k
	}
	qq = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	qr = *(*int32)(unsafe.Add(a, _consts[20]))
	bR = *(*int32)(unsafe.Add(a, uint32(qr)+84))
	if bQ != bR {
		goto ex
	}
	ft = 1
ey:
	if ft == 0 {
		goto ez
	}
	fu = 0
	m.StepsLeft = b - 1
	qu = Fn4918(m, l0, 186, fu, fu)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, _consts[173]))
	qw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = qw | 131072
	t = qu
l:
	fB = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+27)) = uint8(fB)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fB)
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if qJ == 264 {
		goto b
	}
	qK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = qK | 1
	goto b
ew:
	fz = 0
	m.StepsLeft = b - 1
	fA = Fn4972(m, l0, e, 3, fz, fz)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	qI = 180
	*(*uint8)(unsafe.Add(a, uint32(fA)+24)) = uint8(qI)
	t = fA
	goto l
ev:
	m.StepsLeft = b - 1
	fy = Fn4971(m, l0, e, 3, 0)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	qG = 148
	*(*uint8)(unsafe.Add(a, uint32(fy)+24)) = uint8(qG)
	t = fy
	goto l
eu:
	m.StepsLeft = b - 1
	fx = Fn4970(m, l0, e, 3, 0)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = 115
	*(*uint8)(unsafe.Add(a, uint32(fx)+24)) = uint8(qE)
	t = fx
	goto l
ez:
	m.StepsLeft = b - 1
	qx = Fn4962(m, c+104, e, 3)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	if qx != 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	qz = Fn4918(m, l0, 154, c+104, 0)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	t = qz
	goto l
k:
	ft = ac
	goto ey
ex:
	fr = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	qs = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if fr != qs {
		ac = qq
		goto k
	}
	fs = 16
	m.StepsLeft = b - 1
	qt = Fn7207(m, bQ+fs, bR+fs, fr)
	a = m.M
	b = m.StepsLeft
	ac = base.B2i32(qt == 0)
	goto k
eA:
	m.StepsLeft = b - 1
	fw = Fn4969(m, l0, e, 3, 0)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	qC = 114
	*(*uint8)(unsafe.Add(a, uint32(fw)+24)) = uint8(qC)
	t = fw
	goto l
ci:
	m.StepsLeft = b - 1
	Fn4960(m, l0, bS)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	goto cj
ch:
	q9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = 0
	fF = q9
	bT = l1 + 12
	af = -1
	w = 1
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fF) <= uint32(ae) {
		goto eC
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ag != 0 {
		goto eD
	}
	m.StepsLeft = b - 1
	Fn5342(m, 64, 8411390, 0)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
eD:
	aL = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	rb = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if rb != 258 {
		goto eE
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+104, aL)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	if ae != 0 {
		bU = af
		goto eF
	}
	rd = *(*int32)(unsafe.Add(a, _consts[173]))
	re = *(*int32)(unsafe.Add(a, uint32(rd)+60))
	fG = 0
	m.StepsLeft = b - 1
	rf = Fn4976(m, l0, 71, fG, fG)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	bU = re
eF:
	fH = 0
	m.StepsLeft = b - 1
	bV = Fn4918(m, fH, 147, c+104, fH)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(bV)+27)) = uint8(fI)
	if fI != 1 {
		goto eG
	}
	m.StepsLeft = b - 1
	ri = Fn4920(m, ad)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = ri
	aj = bU
	ak = w
r:
	rK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = ae + 1
	fF = rK
	bT = bT + 4
	af = aj
	w = ak
	goto eB
eC:
	if w&1 != 0 {
		goto b
	}
	rL = 28
	rM = *(*int32)(unsafe.Add(a, _consts[173]))
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+64))
	fT = rN + af*rL
	rO = *(*int32)(unsafe.Add(a, uint32(fT)+16))
	*(*int32)(unsafe.Add(a, uint32(fT)+16)) = rO | 2
	goto b
eE:
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+2)))
	bW = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if bW != 0 {
		goto eH
	}
	o = 0
c:
	fO = rl & 65535
	if fO == 0 {
		goto eI
	}
	m.StepsLeft = b - 1
	Fn4967(m, aL)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	fP = 1
	m.StepsLeft = b - 1
	rw = Fn4975(m, c+104, aL, fP, fP)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
eJ:
	if ae != 0 {
		goto eK
	}
	rz = *(*int32)(unsafe.Add(a, _consts[173]))
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+60))
	m.StepsLeft = b - 1
	fQ = Fn4976(m, l0, 71, c+104, o)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	rC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(fQ)+16)) = rC << 2
	aQ = fQ
	ai = rA
aj:
	rH = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = rH | base.B2i32(fO != fS)
	if bW == fS {
		aj = ai
		ak = w
		goto r
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if rI&255 != 1 {
		aj = ai
		ak = w
		goto r
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	aj = ai
	ak = base.B2i32(rJ != 6) & w
	goto r
eG:
	rk = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = rk
	aj = bU
	ak = w
	goto r
eH:
	m.StepsLeft = b - 1
	Fn4960(m, c+80, bW)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	x = c + 80
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if rn != 1 {
		o = x
		goto c
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if ro&255 != 6 {
		o = x
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aM)+16)))
	if 57 < bX {
		o = x
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if 47 < bX {
		goto eL
	}
	if bX != 45 {
		o = x
		goto c
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+17)))
	if uint32((rp+-58)&255) < 246 {
		o = x
		goto c
	}
eL:
	aN = aM + 16
	fJ = c + 104
	aO = 0
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bZ = base.B2i32(rq == 45)
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(aN+bZ))))
	if uint32(bY) < 2 {
		goto eM
	}
	if b0 == 48 {
		y = aO
		goto f
	}
eM:
	fK = bY - bZ
	if 10 < fK {
		y = aO
		goto f
	}
	if b0 < 51 {
		goto eN
	}
	if fK == 10 {
		y = aO
		goto f
	}
eN:
	aP = bZ + 1
	K = b0 + -48
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = K
	if bY != aP {
		goto eP
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if rr != 45 {
		goto eQ
	}
	fL = 0
	if K+-1 < fL {
		y = fL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0 - K
eR:
	y = 1
f:
	if y == 0 {
		o = x
		goto c
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+88)
	a = m.M
	b = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	ru = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ru
	o = x
	goto c
eP:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aP))))
	fN = (rs + -48) & 255
	if 9 < uint32(fN) {
		y = aO
		goto f
	}
	aP = aP + 1
	K = K*10 + fN
	goto eO
eQ:
	fM = 0
	if K < fM {
		y = fM
		goto f
	}
	goto eR
eI:
	m.StepsLeft = b - 1
	Fn4960(m, c+104, aL)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	goto eJ
eK:
	m.StepsLeft = b - 1
	ah = Fn4918(m, 0, 72, c+104, o)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(ah)+27)) = uint8(fR)
	if fR != 1 {
		goto eS
	}
	m.StepsLeft = b - 1
	rE = Fn4920(m, ad)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = rE
	aQ = ah
	ai = af
	goto aj
eS:
	rG = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = rG
	aQ = ah
	ai = af
	goto aj
e:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	m.StepsLeft = b - 1
	rZ = Fn4939(m, l0+8, i, ga)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	if rZ == 0 {
		goto eT
	}
	r1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r1)
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if r2&64 != 0 {
		goto b
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(i)))
	gb = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gb
	if gb == 0 {
		goto N
	}
	goto b
b9:
	fZ = fV - fW
	goto ca
cd:
	f5 = f1 - f2
	goto ce
cg:
	f9 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if f9 == 0 {
		goto e
	}
	f6 = al + 8 + f9<<2
	goto cf
eT:
	gc = 0
	m.StepsLeft = b - 1
	aR = Fn4976(m, l0, 99, gc, gc)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	r5 = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+26)) = uint8(r5)
	gd = 0
	r6 = *(*int32)(unsafe.Add(a, _consts[180]))
	ge = ga | base.B2i32(r6 == gd)
	if ge != 0 {
		goto eU
	}
	gf = 2048
eV:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gf
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	m.StepsLeft = b - 1
	r7 = Fn4957(m, c+104)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	am = gg + 16
	u = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	b7 = u
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7 != 0 {
		goto eX
	}
	b8 = 0
eY:
	if b8 != 0 {
		goto eZ
	}
	L = u
	gk = am
e0:
	m.StepsLeft = b - 1
	ap = Fn5415(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = L
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(ap))) = 94489280513
	gm = ap + 16
	if L == gl {
		goto e1
	}
	base.MemoryCopy(m, gm, gk, L)
e1:
	sh = 0
	*(*uint8)(unsafe.Add(a, uint32(gm+L))) = uint8(sh)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ap
	m.StepsLeft = b - 1
	si = Fn4957(m, c+80)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = r7
	gn = *(*int32)(unsafe.Add(a, _consts[173]))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+52))
	*(*int32)(unsafe.Add(a, uint32(gn)+52)) = gp + 4
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = gp
	goto b
eU:
	gf = gd
	goto eV
eZ:
	m.StepsLeft = b - 1
	an = Fn5415(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = u
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(an))) = 94489280513
	aS = an + 16
	if u == gj {
		goto e3
	}
	base.MemoryCopy(m, aS, am, u)
e3:
	sb = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+u))) = uint8(sb)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	b9 = b8 + 1
	ao = aS
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS+(b9+(am^-1))) <= uint32(ao) {
		goto e5
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(sc)+uint32(_consts[191]))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(sd)
	ao = ao + 1
	goto e4
e6:
	b8 = gi
	goto eY
eX:
	gh = b7 + -1
	gi = gh + am
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if r9 != 92 {
		b7 = gh
		goto eW
	}
	goto e6
e5:
	m.StepsLeft = b - 1
	se = Fn4957(m, c+80)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	if ge != 0 {
		goto e2
	}
	L = u + am - b9
	gk = b9
	goto e0
d:
	m.StepsLeft = b - 1
	Fn5035(m, c+104, ca, 512)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+80, aT)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn4976(m, l0, 181, 0, c+80)
	a = m.M
	b = m.StepsLeft
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5041(m, aU, c+104)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+25)))
	if sE == 1 {
		goto e7
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+26)))
	if sF != 1 {
		goto b
	}
e7:
	gs = *(*int32)(unsafe.Add(a, _consts[173]))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+52))
	*(*int32)(unsafe.Add(a, uint32(gs)+52)) = gt + 8
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = gt
	goto b
b6:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if sx&64 != 0 {
		goto d
	}
	sy = *(*int32)(unsafe.Add(a, uint32(p)))
	gr = sy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gr
	if gr != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	goto d
b5:
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if sJ != 64 {
		goto e8
	}
	gu = 0
	m.StepsLeft = b - 1
	sK = Fn4976(m, l0, 157, gu, gu)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gv = *(*int32)(unsafe.Add(a, _consts[20]))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+256))
	sM = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	if aW != sM {
		aq = aW
		cb = gv
		goto ak
	}
	gx = 16
	m.StepsLeft = b - 1
	sN = Fn5150(m, N+gx, aW, gw+gx, aW)
	a = m.M
	b = m.StepsLeft
	if sN != 0 {
		goto e9
	}
	aY = 1
I:
	*(*int32)(unsafe.Add(a, uint32(sK)+4)) = aY
	goto b
e8:
	m.StepsLeft = b - 1
	Fn4960(m, c+104, aV)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if sX == 1 {
		goto bR
	}
	m.StepsLeft = b - 1
	sY = Fn4976(m, l0, 157, c+104, 0)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	goto b
ak:
	gy = *(*int32)(unsafe.Add(a, uint32(cb)+260))
	sQ = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	if aq != sQ {
		aX = aq
		gA = cb
		goto al
	}
	gz = 16
	m.StepsLeft = b - 1
	sR = Fn5150(m, N+gz, aq, gy+gz, aq)
	a = m.M
	b = m.StepsLeft
	if sR != 0 {
		goto fa
	}
	aY = 2
	goto I
e9:
	sO = *(*int32)(unsafe.Add(a, _consts[20]))
	sP = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aq = sP
	cb = sO
	goto ak
al:
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+80))
	sU = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	if aX != sU {
		goto am
	}
	gC = 16
	m.StepsLeft = b - 1
	sV = Fn5150(m, N+gC, aX, gB+gC, aX)
	a = m.M
	b = m.StepsLeft
	if sV != 0 {
		goto am
	}
	aY = 3
	goto I
fa:
	sS = *(*int32)(unsafe.Add(a, _consts[20]))
	sT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aX = sT
	gA = sS
	goto al
am:
	aY = 0
	goto I
bX:
	if j != 0 {
		goto fb
	}
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gN)
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if tn != gN {
		goto fc
	}
	to = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = to
	tp = *(*int32)(unsafe.Add(a, uint32(c)+96))
	tq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gO = tp
	gP = tq
fd:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gP
	ts = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(ts)+60)) = z + -1
	goto b
bZ:
	if ch&2 == 0 {
		goto n
	}
	if ci != 256 {
		goto n
	}
	gG = 8509354
	goto b0
b1:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if j != 0 {
		goto fe
	}
	gK = *(*int32)(unsafe.Add(a, _consts[173]))
	if gJ&255 != 1 {
		goto ff
	}
	gL = gK
	gM = z
fg:
	th = *(*int32)(unsafe.Add(a, uint32(gL)+64))
	m.StepsLeft = b - 1
	ti = Fn5042(m, th+z*28, l0, j, c+80)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	tk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(tk)
	a0 = j + 1
	cj = gM
an:
	m.StepsLeft = b - 1
	tl = Fn5043(m, l0, a0, c+104)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	cl = a0 + 1
	cm = z
	cn = tl
	co = cj
	goto U
b4:
	ta = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ta)
	xF = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = xF
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = gH
	tb = *(*int32)(unsafe.Add(a, _consts[173]))
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+60))
	m.StepsLeft = b - 1
	gI = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	te = 0
	*(*uint8)(unsafe.Add(a, uint32(gI)+24)) = uint8(te)
	cl = j
	cm = tc
	cn = gI
	co = O
	goto U
fe:
	if gJ&255 == 1 {
		goto fh
	}
	a0 = j
	cj = O
	goto an
ff:
	tf = *(*int32)(unsafe.Add(a, uint32(gK)+60))
	a0 = 0
	cj = tf
	goto an
fh:
	tg = *(*int32)(unsafe.Add(a, _consts[173]))
	gL = tg
	gM = O
	goto fg
fb:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if tt == 1 {
		goto fi
	}
	a1 = j
	d = cf
fj:
	tz = 28
	tA = *(*int32)(unsafe.Add(a, _consts[173]))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+64))
	A = tB + O*tz
	switch a1 + -1 {
	case 0:
		goto fk
	case 1:
		goto fl
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = a1
	tO = 56
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(tO)
	m.StepsLeft = b - 1
	Fn4993(m, l0, d)
	a = m.M
	b = m.StepsLeft
	tP = 28
	gV = *(*int32)(unsafe.Add(a, _consts[173]))
	ar = *(*int32)(unsafe.Add(a, uint32(gV)+44))
	*(*int32)(unsafe.Add(a, uint32(gV)+44)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	gW = *(*int32)(unsafe.Add(a, _consts[173]))
	ck = int32(uint32(a1<<2+15) >> 4)
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1 < uint32(ck) {
		goto fn
	}
	B = d + -24
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B+24 == A {
		goto ao
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+20))))
	switch tQ + -54 {
	case 0:
		goto fp
	case 1:
		goto fq
	default:
	}
s:
	B = B + -28
	goto fo
fc:
	tr = *(*int32)(unsafe.Add(a, _consts[201]))
	gO = 6
	gP = tr
	goto fd
fi:
	tu = 28
	tv = *(*int32)(unsafe.Add(a, _consts[173]))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+64))
	m.StepsLeft = b - 1
	tx = Fn5042(m, tw+z*tu, l0, j, c+80)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	a1 = j + 1
	d = tx
	goto fj
J:
	goto b
ao:
	goto J
fr:
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(gQ)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	tU = 51
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(tU)
	tV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(tV)
	tW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = tW
	m.StepsLeft = b - 1
	Fn4993(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto ao
fl:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gU
	tL = 53
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(tL)
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+26)))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(tM)
	tN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = tN
	m.StepsLeft = b - 1
	Fn4993(m, l0, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = gU
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = -1
	goto J
fk:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if gQ != 1 {
		goto fr
	}
	tC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(tC)
	tD = 28
	tE = *(*int32)(unsafe.Add(a, _consts[173]))
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+120))
	tG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gR = 4
	gS = tF + tG<<(uint(gR)%32)
	xG = *(*int64)(unsafe.Add(a, uint32(gS)))
	tH = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = tH
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xG
	tI = *(*int32)(unsafe.Add(a, _consts[173]))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+120))
	tK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(tJ+tK<<(uint(gR)%32))+8)) = gT
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gT
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -1
	goto J
fn:
	tT = *(*int32)(unsafe.Add(a, uint32(gW)+44))
	*(*int32)(unsafe.Add(a, uint32(gW)+44)) = tT + 1
	ck = ck + -1
	goto fm
fp:
	gY = B + 8
	tS = *(*int32)(unsafe.Add(a, uint32(gY)))
	if tS != -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = ar
	goto s
fq:
	gX = B + 8
	tR = *(*int32)(unsafe.Add(a, uint32(gX)))
	if tR != -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	*(*int32)(unsafe.Add(a, uint32(gX))) = ar
	goto s
T:
	a2 = g4
	goto y
bU:
	g4 = 8477836
	goto T
bT:
	a2 = 8481809
	goto y
bV:
	t0 = *(*int32)(unsafe.Add(a, uint32(g1)))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+16))
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+4))
	a2 = t2 + 16
	goto y
bB:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8499346, 0)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	xK = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = xM
	goto bD
bH:
	uE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	uF = int32(*(*uint16)(unsafe.Add(a, uint32(uE))))
	if uF != 3 {
		goto w
	}
	uG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	uI = Fn431(m, 768, uG, uH, a3)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	a5 = uI
	goto x
bI:
	uy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(uy))))
	if uz != 3 {
		goto w
	}
	uA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	uB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	uC = Fn431(m, 770, uA, uB, a3)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	a5 = uC
	goto x
m:
	m.StepsLeft = b - 1
	uw = Fn428(m, 516, a4, a3)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	a5 = uw
	goto x
bG:
	uv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a4 = uv
	goto m
bF:
	cq = g7
	cr = g8
	cs = 6
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cs == 0 {
		goto ft
	}
	us = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	g9 = 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(ut)+uint32(_consts[191]))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(us)+uint32(_consts[191]))))
	if ha == hb {
		cq = cq + g9
		cr = cr + g9
		cs = cs + -1
		goto fs
	}
	ct = ha - hb
	goto S
ft:
	ct = 0
	goto S
be:
	wE = *(*int32)(unsafe.Add(a, uint32(cv)))
	h5 = *(*int32)(unsafe.Add(a, uint32(wE)+8))
	if h5 == 0 {
		h6 = Q
		goto fu
	}
	wF = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	h6 = wF + Q
fu:
	cu = cu + -1
	cv = cv + 4
	Q = h6
	goto bd
O:
	at = hh
	au = au + 1
	goto bf
bi:
	u1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hh = u1
	goto O
bk:
	a6 = a6 + 4
	cx = cx + 1
	goto bh
fv:
	wC = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	*(*int32)(unsafe.Add(a, _consts[170])) = wC
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8461309, 0)
	a = m.M
	b = m.StepsLeft
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = b - 1
	ho = Fn5419(m, 4, Q, 0)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	hp = 0
	a8 = hp
	a9 = hp
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(vh) <= uint32(a9) {
		goto fx
	}
	vi = *(*int32)(unsafe.Add(a, uint32(as+a9<<2)))
	cF = *(*int32)(unsafe.Add(a, uint32(vi)+8))
	if cF == 0 {
		hw = a8
		goto ap
	}
	ba = 0
	cG = cF + 12
	cH = ho + a8<<2
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vj = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if uint32(vj) <= uint32(ba) {
		goto fz
	}
	vk = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, vk)
	a = m.M
	b = m.StepsLeft
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if vm&6 != 0 {
		goto fA
	}
	hq = 16
fB:
	m.StepsLeft = b - 1
	bb = Fn4918(m, 0, hq, c+104, c+56)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*uint8)(unsafe.Add(a, uint32(bb)+27)) = uint8(hr)
	if hr != 1 {
		goto fC
	}
	m.StepsLeft = b - 1
	vo = Fn4920(m, c+88)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	hs = vo
fD:
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = hs
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+25)))
	if vr != 1 {
		goto aq
	}
	vs = *(*int32)(unsafe.Add(a, _consts[173]))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+120))
	vu = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ht = vt + vu<<4
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+9)))
	if vv == 0 {
		goto aq
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	vw = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = vw + 1
aq:
	m.StepsLeft = b - 1
	vx = Fn4984(m, 44, c+80, 0)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = vx
	hv = 4
	ba = ba + 1
	cG = cG + hv
	cH = cH + hv
	goto fy
bm:
	hm = *(*int32)(unsafe.Add(a, uint32(cA)))
	vf = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	hn = base.B2i32(vf == 0)
	if hn&a7 == 1 {
		goto fv
	}
	cz = cz + -1
	cA = cA + 4
	a7 = hn | a7
	goto bl
fx:
	hx = 0
	m.StepsLeft = b - 1
	vz = Fn4982(m, hx)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	R = hx
	av = ho
	cI = -1
	cJ = vz
	goto bo
ap:
	a8 = hw
	a9 = a9 + 1
	goto fw
fz:
	hw = a8 + ba
	goto ap
fA:
	hq = 196
	goto fB
fC:
	vq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hs = vq
	goto fD
bq:
	hA = 4
	goto br
bu:
	hK = bc << 2
	hL = *(*int32)(unsafe.Add(a, uint32(as+hK)))
	vS = *(*int32)(unsafe.Add(a, uint32(hL)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	if cM == 0 {
		goto fE
	}
	bd = 0
	cN = cM + 12
	cO = av + aw<<2
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vT = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if uint32(vT) <= uint32(bd) {
		goto fG
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cN)))
	if av == 0 {
		goto fH
	}
	vU = *(*int32)(unsafe.Add(a, uint32(cO)))
	vV = 28
	hM = *(*int32)(unsafe.Add(a, _consts[173]))
	vW = *(*int32)(unsafe.Add(a, uint32(hM)+64))
	hN = vW + vU*vV
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(hN)+24)))
	if vX == 42 {
		goto fI
	}
	hO = 8
fJ:
	vY = *(*int32)(unsafe.Add(a, uint32(hM)+60))
	*(*int32)(unsafe.Add(a, uint32(hN+hO))) = vY
fH:
	if R == 0 {
		goto ar
	}
	vZ = *(*int32)(unsafe.Add(a, _consts[173]))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v0
	hP = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hP
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+16)))
	if v1 != hP {
		goto fK
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	m.StepsLeft = b - 1
	v3 = Fn5236(m, R, v2, c+56)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
ar:
	hQ = 4
	bd = bd + 1
	cN = cN + hQ
	cO = cO + hQ
	goto fF
K:
	m.StepsLeft = b - 1
	Fn4960(m, c+56, vS)
	a = m.M
	b = m.StepsLeft
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
	if hH&1 == 0 {
		goto fL
	}
	m.StepsLeft = b - 1
	wg = Fn4976(m, l0, 31, c+56, 0)
	a = m.M
	b = m.StepsLeft
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
as:
	hX = 0
	m.StepsLeft = b - 1
	wm = Fn4982(m, hX)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cK+hK))) = wm
	hH = hX
	bc = bc + 1
	aw = cQ
	goto bt
fG:
	cQ = aw + bd
	goto K
fE:
	if cy != 0 {
		goto fM
	}
	v8 = 28
	hR = *(*int32)(unsafe.Add(a, _consts[173]))
	v9 = *(*int32)(unsafe.Add(a, uint32(hR)+64))
	hS = v9 + cJ*v8
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+24)))
	if wa == 42 {
		goto fN
	}
	hT = 8
fO:
	wb = *(*int32)(unsafe.Add(a, uint32(hR)+60))
	*(*int32)(unsafe.Add(a, uint32(hS+hT))) = wb
fM:
	if R == 0 {
		cQ = aw
		goto K
	}
	wc = 28
	hU = *(*int32)(unsafe.Add(a, _consts[173]))
	wd = *(*int32)(unsafe.Add(a, uint32(hU)+64))
	we = *(*int32)(unsafe.Add(a, uint32(hU)+60))
	*(*int32)(unsafe.Add(a, uint32(wd+cI*wc)+16)) = we
	cQ = aw
	goto K
fI:
	hO = 4
	goto fJ
fK:
	v5 = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	m.StepsLeft = b - 1
	v6 = Fn5225(m, R, v5, c+56)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	goto ar
fN:
	hT = 4
	goto fO
fL:
	hV = 0
	m.StepsLeft = b - 1
	cR = Fn4918(m, hV, 31, c+56, hV)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(cR)+27)) = uint8(hW)
	if hW != 1 {
		goto fP
	}
	m.StepsLeft = b - 1
	wj = Fn4920(m, hF)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = wj
	goto as
fP:
	wl = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = wl
	goto as
bx:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if h1&6 == 0 {
		goto fQ
	}
	h2 = 0
	m.StepsLeft = b - 1
	wu = Fn4918(m, h2, 70, c+104, h2)
	a = m.M
	b = m.StepsLeft
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(wu)+16)) = 2
t:
	if av == 0 {
		goto fR
	}
	m.StepsLeft = b - 1
	Fn5416(m, av)
	a = m.M
	b = m.StepsLeft
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
fR:
	m.StepsLeft = b - 1
	Fn5416(m, cK)
	a = m.M
	b = m.StepsLeft
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	goto b
by:
	h0 = 4
	goto bz
fQ:
	if h1 != 1 {
		goto t
	}
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(c)+121)))
	if ww == 0 {
		goto t
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	wx = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = wx + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = h4
	if h4 != 0 {
		goto t
	}
	wy = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	Fn5094(m, wy)
	a = m.M
	b = m.StepsLeft
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	goto t
a4:
	h9 = 0
	m.StepsLeft = b - 1
	wP = Fn4976(m, l0, 157, h9, h9)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(wP)+4)) = 1
	goto b
bb:
	id = 4
	goto bc
a5:
	ih = 4
	goto a6
a7:
	xg = *(*int32)(unsafe.Add(a, uint32(il)))
	im = xg
	goto a8
a9:
	ip = 4
	goto ba
}
func Fn5080(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cq, c, G, d, e, cr, f, s, cs, bK, ct, cu, cv, bL, bM, cw int32
	var H, g, h, cx, q, ae, cy, cz, cA, cB, af, j, k, aP, aQ, aR int32
	var bN, bO, cC, I, cD, bP, cE, cF, aS, aT, t, u, J, K, cG, bQ int32
	var cH, cI, cJ, cK, ag, aU, l, n, aV, aW, bR, bS, cL, L, cM, bT int32
	var cN, cO, aX, aY, v, w, x, cP, aZ, a0, cQ, bU, ah, y, z, a1 int32
	var cR, N, cS, bV, cT, cU, a2, a3, a4, a5, ai, aj, ak, bW, bX, cV int32
	var A, al, cW, cX, a6, cY, O, cZ, bY, P, am, an, ao, Q, ap, c0 int32
	var c1, a7, c2, R, c3, bZ, c4, c5, a8, a9, c6, S, c7, b0, b1, ba int32
	var aq, ar, bb, T, as, c8, U, c9, b2, V, at, au, av, aw, ax, da int32
	var W, db, b3, dc, dd, bc, bd, r, o, be, b4, b5, b6, b7, b8, de int32
	var df, dg, dh, di, B, C, bf, bg, b9, dj, bh, ca, dk, dl, bi, bj int32
	var bk, bl, X, Y, dm, dn, Z, do, bm, bn, cb, dp, dq, bo, bp, D int32
	var E, ay, bq, dr, br, cc, ds, dt, bs, bt, bu, bv, az, aA, aB, cd int32
	var ce, du, F, aC, dv, dw, bw, dx, bx, cf, aD, aE, aa, aF, ab, aG int32
	var dy, dz, by, dA, bz, cg, dB, dC, bA, bB, dD, bC, ch, ci, aH, aI int32
	var bD, bE, ac, aJ, dE, bF, cj, aK, aL, ad, aM, aN, aO, dF, bG, ck int32
	var dG, dH, bH, bI, i, p, bJ, cl, cm, cn, co, cp int32
	_, _, _, _ = ct, cy, cH, df
	cq = m.G0
	c = cq - 16
	m.G0 = c
	G = l0
	d = l1
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = G
	s = cr
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s&-1073741824 != 1073741824 {
		i = d
		p = e
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if cs == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s & 1073741823
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bK != 0 {
		bL = bK
		goto y
	}
	m.StepsLeft = b - 1
	ct = Fn5079(m, d)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = cv
y:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = f
	g = bM
	h = cw
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	q = H
	ae = cx
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ae&15 + -7 {
	case 0:
		ai = q
		aj = g
		ak = h
		goto n
	case 1:
		goto A
	default:
		r = g
		o = h
	case 3:
		goto B
	}
c:
	if r != 0 {
		goto C
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if be == 0 {
		goto D
	}
	b5 = be + 4092
	b6 = 1021
	b7 = be
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b8 != 0 {
		H = b8
		g = b6
		h = b7
		goto g
	}
D:
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(de))) = d
	i = d
	p = e
b:
	if p != 0 {
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bJ == 0 {
		goto G
	}
	cm = bJ + 4092
	cn = bJ
	co = 1021
H:
	cp = *(*int32)(unsafe.Add(a, uint32(cm)))
	if cp != 0 {
		G = cp
		d = cn
		e = co
		goto f
	}
G:
	m.G0 = c + 16
	m.StepsLeft = b
	return
I:
	ac = bD
	aJ = bE
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 0 {
		i = aH
		p = aI
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ac+9))))
	if dE&2 == 0 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	cj = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if cj <= -1073741825 {
		goto L
	}
K:
	ac = ac + 16
	aJ = aJ + -1
	goto J
x:
	switch s&15 + -7 {
	case 0:
		az = f
		aA = d
		aB = e
		goto o
	case 1:
		goto M
	default:
		i = d
		p = e
		goto b
	case 3:
		goto N
	}
a:
	m.StepsLeft = b
	return
h:
	T = ba
	as = bb
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 0 {
		r = aq
		o = ar
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(T+9))))
	if c8&2 == 0 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	c9 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c9 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if 1073741824 <= uint32(b2) {
		goto Q
	}
P:
	T = T + 16
	as = as + -1
	goto O
B:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if c6&2 == 0 {
		r = g
		o = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c7 + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(b0) < 1073741824 {
		r = g
		o = h
		goto c
	}
	b1 = b0 & 1073741823
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = b1
	q = S
	ae = b1
	goto z
n:
	bW = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if cV&4 != 0 {
		ba = bW
		aq = aj
		ar = ak
		bb = bX
		goto h
	}
	A = bW
	al = bX
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		r = aj
		o = ak
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if cW != 12 {
		a6 = A
		goto S
	}
	cX = *(*int32)(unsafe.Add(a, uint32(A)))
	a6 = cX
S:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+9)))
	if cY&2 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(a6)))
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cZ + 1
	bY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(bY) < 1073741824 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bY & 1073741823
	P = A
	am = aj
	an = ak
	ao = al
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + 24
	ap = ao + -1
	if ap == 0 {
		H = O
		g = am
		h = an
		goto g
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(P+32))))
	if c0 != 12 {
		a7 = Q
		goto T
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a7 = c1
T:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+9)))
	if c2&2 == 0 {
		P = Q
		ao = ap
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(a7)))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c3 + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(bZ) <= 1073741823 {
		P = Q
		ao = ap
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bZ & 1073741823
	if am != 1022 {
		a8 = am
		a9 = an
		goto U
	}
	m.StepsLeft = b - 1
	c4 = Fn5079(m, an)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a8 = 0
	a9 = c4
U:
	*(*int32)(unsafe.Add(a, uint32(a9+a8<<2)+8)) = R
	P = Q
	am = a8 + 1
	an = a9
	ao = ap
	goto i
A:
	if ae&512 != 0 {
		r = g
		o = h
		goto c
	}
	if ae&128 == 0 {
		J = g
		K = h
		goto q
	}
	m.StepsLeft = b - 1
	cy = Fn3187(m, q, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = cA
	j = g
	k = h
	aP = cB
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		J = j
		K = k
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if aR&512 == 0 {
		t = j
		u = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aR & -65537
	bN = *(*int32)(unsafe.Add(a, uint32(af+16)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if -1073741825 < bO {
		goto W
	}
	if bO&1073740800 != 0 {
		t = j
		u = k
		goto d
	}
	m.StepsLeft = b - 1
	Fn5090(m, bN)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	t = j
	u = k
d:
	af = af + 32
	j = t
	k = u
	aP = aP + -2
	goto V
q:
	cG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(cG)+88))
	if bQ != 1508 {
		goto X
	}
	m.StepsLeft = b - 1
	cH = Fn3185(m, q, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = cJ
	aU = cK
	l = J
	n = K
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU == 0 {
		r = l
		o = n
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aW&512 == 0 {
		v = l
		w = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aW & -131073
	bR = *(*int32)(unsafe.Add(a, uint32(ag)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if -1073741825 < bS {
		goto Z
	}
	if bS&1073740800 != 0 {
		v = l
		w = n
		goto e
	}
	m.StepsLeft = b - 1
	Fn5090(m, bR)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	v = l
	w = n
e:
	ag = ag + 32
	aU = aU + -2
	l = v
	n = w
	goto Y
W:
	if aR&131072 != 0 {
		t = j
		u = k
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cD + 1
	bP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(bP) < 1073741824 {
		t = j
		u = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bP & 1073741823
	if j != 1022 {
		aS = j
		aT = k
		goto aa
	}
	m.StepsLeft = b - 1
	cE = Fn5079(m, k)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aS = 0
	aT = cE
aa:
	*(*int32)(unsafe.Add(a, uint32(aT+aS<<2)+8)) = I
	t = aS + 1
	u = aT
	goto d
X:
	m.StepsLeft = b - 1
	x = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, q, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		ba = aZ
		aq = J
		ar = K
		bb = a0
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cQ + 1
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(bU) < 1073741824 {
		ba = aZ
		aq = J
		ar = K
		bb = a0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bU & 1073741823
	ah = aZ
	y = J
	z = K
	a1 = a0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 0 {
		ai = x
		aj = y
		ak = z
		goto n
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ah+9))))
	if cR&2 == 0 {
		a4 = y
		a5 = z
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(ah)))
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cS + 1
	bV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(bV) < 1073741824 {
		a4 = y
		a5 = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bV & 1073741823
	if y != 1022 {
		a2 = y
		a3 = z
		goto ac
	}
	m.StepsLeft = b - 1
	cT = Fn5079(m, z)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a2 = 0
	a3 = cT
ac:
	*(*int32)(unsafe.Add(a, uint32(a3+a2<<2)+8)) = N
	a4 = a2 + 1
	a5 = a3
r:
	ah = ah + 16
	y = a4
	z = a5
	a1 = a1 + -1
	goto ab
Z:
	if aW&65536 != 0 {
		v = l
		w = n
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(aV)))
	cM = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cM + 1
	bT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(bT) < 1073741824 {
		v = l
		w = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bT & 1073741823
	if l != 1022 {
		aX = l
		aY = n
		goto ad
	}
	m.StepsLeft = b - 1
	cN = Fn5079(m, n)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aX = 0
	aY = cN
ad:
	*(*int32)(unsafe.Add(a, uint32(aY+aX<<2)+8)) = L
	v = aX + 1
	w = aY
	goto e
p:
	A = A + 24
	al = al + -1
	goto R
Q:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = b2 & 1073741823
	V = T
	at = aq
	au = ar
	av = as
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = V + 16
	ax = av + -1
	if ax == 0 {
		H = U
		g = at
		h = au
		goto g
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(V+25))))
	if da&2 == 0 {
		V = aw
		av = ax
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(aw)))
	db = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = db + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(b3) <= 1073741823 {
		V = aw
		av = ax
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b3 & 1073741823
	if at != 1022 {
		bc = at
		bd = au
		goto ae
	}
	m.StepsLeft = b - 1
	dc = Fn5079(m, au)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bc = 0
	bd = dc
ae:
	*(*int32)(unsafe.Add(a, uint32(bd+bc<<2)+8)) = W
	V = aw
	at = bc + 1
	au = bd
	av = ax
	goto j
C:
	b4 = r + -1
	b5 = o + b4<<2 + 8
	b6 = b4
	b7 = o
	goto E
k:
	goto I
N:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if dD&2 == 0 {
		i = d
		p = e
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if -1073741825 < ch {
		i = d
		p = e
		goto b
	}
	ci = ch&1073741823 | 1073741824
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ci
	f = bC
	s = ci
	goto w
o:
	cd = *(*int32)(unsafe.Add(a, uint32(az)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(az)+20))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if du&4 != 0 {
		aH = aA
		aI = aB
		bD = cd
		bE = ce
		goto k
	}
	F = cd
	aC = ce
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		i = aA
		p = aB
		goto b
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if dv != 12 {
		bw = F
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	bw = dw
ag:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+9)))
	if dx&2 == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	cf = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if -1073741825 < cf {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cf&1073741823 | 1073741824
	aD = aA
	aE = aB
	aa = F
	aF = aC
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aa + 24
	aG = aF + -1
	if aG == 0 {
		G = bx
		d = aD
		e = aE
		goto f
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aa+32))))
	if dy != 12 {
		by = ab
		goto ah
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	by = dz
ah:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(by)+9)))
	if dA&2 == 0 {
		aa = ab
		aF = aG
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	cg = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if -1073741824 <= cg {
		aa = ab
		aF = aG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = cg&1073741823 | 1073741824
	if aE != 1022 {
		bA = aD
		bB = aE
		goto ai
	}
	m.StepsLeft = b - 1
	dB = Fn5079(m, aD)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bA = dB
	bB = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(bA+bB<<2)+8)) = bz
	aD = bA
	aE = bB + 1
	aa = ab
	aF = aG
	goto l
M:
	if s&512 != 0 {
		i = d
		p = e
		goto b
	}
	if s&128 == 0 {
		X = d
		Y = e
		goto t
	}
	m.StepsLeft = b - 1
	df = Fn3188(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	B = d
	C = e
	bf = di
	bg = dh
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		X = B
		Y = C
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+9)))
	if dj&2 == 0 {
		bk = B
		bl = C
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if -1073741825 < ca {
		bk = B
		bl = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ca&1073741823 | 1073741824
	if C != 1022 {
		bi = B
		bj = C
		goto ak
	}
	m.StepsLeft = b - 1
	dk = Fn5079(m, B)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bi = dk
	bj = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(bi+bj<<2)+8)) = bh
	bk = bi
	bl = bj + 1
u:
	B = bk
	C = bl
	bf = bf + -1
	bg = bg + 16
	goto aj
t:
	dm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+88))
	m.StepsLeft = b - 1
	Z = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == 0 {
		aH = X
		aI = Y
		bD = bm
		bE = bn
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if -1073741825 < cb {
		aH = X
		aI = Y
		bD = bm
		bE = bn
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cb&1073741823 | 1073741824
	if Y != 1022 {
		bo = X
		bp = Y
		goto al
	}
	m.StepsLeft = b - 1
	dp = Fn5079(m, X)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bo = dp
	bp = 0
al:
	*(*int32)(unsafe.Add(a, uint32(bo+bp<<2)+8)) = Z
	D = bo
	E = bp + 1
	ay = bm
	bq = bn
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == 0 {
		az = Z
		aA = D
		aB = E
		goto o
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ay+9))))
	if dr&2 == 0 {
		bu = D
		bv = E
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	cc = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if -1073741825 < cc {
		bu = D
		bv = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cc&1073741823 | 1073741824
	if E != 1022 {
		bs = D
		bt = E
		goto an
	}
	m.StepsLeft = b - 1
	ds = Fn5079(m, D)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bs = ds
	bt = 0
an:
	*(*int32)(unsafe.Add(a, uint32(bs+bt<<2)+8)) = br
	bu = bs
	bv = bt + 1
v:
	D = bu
	E = bv
	ay = ay + 16
	bq = bq + -1
	goto am
s:
	F = F + 24
	aC = aC + -1
	goto af
L:
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cj&1073741823 | 1073741824
	aK = aH
	aL = aI
	ad = ac
	aM = aJ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = ad + 16
	aO = aM + -1
	if aO == 0 {
		G = bF
		d = aK
		e = aL
		goto f
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ad+25))))
	if dF&2 == 0 {
		ad = aN
		aM = aO
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aN)))
	ck = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if -1073741824 <= ck {
		ad = aN
		aM = aO
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = ck&1073741823 | 1073741824
	if aL != 1022 {
		bH = aK
		bI = aL
		goto ao
	}
	m.StepsLeft = b - 1
	dG = Fn5079(m, aK)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bH = dG
	bI = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(bH+bI<<2)+8)) = bG
	aK = bH
	aL = bI + 1
	ad = aN
	aM = aO
	goto m
F:
	cl = p + -1
	cm = i + cl<<2 + 8
	cn = i
	co = cl
	goto H
}
func Fn5285(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var v, a, f, c, d, w, x, y, z, A, B, C, D, E, g, l int32
	var F, h, n, G, i, o, H, j, p, I, k, q, J, r, s, K int32
	var t, u int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	a = l0 + 16
	f = v
	c = 5381
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(f) < 8 {
		goto h
	}
	d = 33
	w = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	x = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
	y = int32(*(*int8)(unsafe.Add(b, uint32(a+2))))
	z = int32(*(*int8)(unsafe.Add(b, uint32(a+3))))
	A = int32(*(*int8)(unsafe.Add(b, uint32(a+4))))
	B = int32(*(*int8)(unsafe.Add(b, uint32(a+5))))
	C = int32(*(*int8)(unsafe.Add(b, uint32(a+6))))
	D = int32(*(*int8)(unsafe.Add(b, uint32(a+7))))
	a = a + 8
	f = f + -8
	c = (((((((c*d+w)*d+x)*d+y)*d+z)*d+A)*d+B)*d+C)*d + D
	goto g
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = u
	m.StepsLeft = e
	return u
h:
	switch f {
	default:
		t = c
	case 1:
		goto j
	case 2:
		k = a
		q = c
		goto a
	case 3:
		goto k
	case 4:
		i = a
		o = c
		goto b
	case 5:
		goto l
	case 6:
		g = a
		l = c
		goto c
	case 7:
		goto m
	}
n:
	u = t | -2147483648
	goto i
d:
	K = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	t = s*33 + K
	goto n
a:
	J = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	r = k + 1
	s = q*33 + J
	goto d
e:
	I = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	k = j + 1
	q = p*33 + I
	goto a
b:
	H = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	j = i + 1
	p = o*33 + H
	goto e
f:
	G = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	i = h + 1
	o = n*33 + G
	goto b
c:
	F = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	h = g + 1
	n = l*33 + F
	goto f
m:
	E = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	g = a + 1
	l = c*33 + E
	goto c
j:
	r = a
	s = c
	goto d
k:
	j = a
	p = c
	goto e
l:
	h = a
	n = c
	goto f
}
func Fn5507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var om, bS, cj, cV, hY, hZ, on, oo, op, oq, fl, or, os, ot, h0, ou int32
	var h1, ov, fm, fn, fo, fp, cW, fq, h2, h3, fr, h4, ck, h5, h6, h7 int32
	var h8, h9, ia, ib, ic, id, fs, ie, ft, ig, dH, ih, fu, cx, dI, fv int32
	var fw, ii, ij, bT, ik, il, fx, im, in, io, ip, iq, ow, ox, oy, oz int32
	var fy, ir, is, dJ, bG, fz, it, fA, cX, ad, n, B, H, i, I, J int32
	var K, L, N, cY, C, e, k, c, O, j, cy, V, W, X, P, Q int32
	var D, E, u, Y, w, Z, v, z, x, fB, iu, F, q, G, ae, af int32
	var A, R, S, bh, ag, ah, dK, ai, be, r, h, aj, bf, s, o, l int32
	var p, dL, bB, bz, oA, oB, iv, iw, dM, ix, iy, g, d, aa, bi, iz int32
	var iA, iB, T, f, iC, iD, cZ, oC, iE, iF, iG, oD, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, bl, dN, iR, fC, iS, oE, oF, fD, oG, oH int32
	var iT, iU, dO, fE, iV, fF, dP, fG, oI, dQ, dR, dS, oJ, oK, oL, iW int32
	var oM, oN, oO, iX, oP, oQ, dT, cz, b8, iY, oR, oS, oT, oU, iZ, i0 int32
	var oV, i1, i2, i3, i4, oW, oX, oY, oZ, o0, i5, fH, i6, i7, dU, fI int32
	var cA, dV, o1, i8, i9, fJ, ja, fK, jb, fL, dW, fM, o2, dX, dY, dZ int32
	var o3, o4, o5, cB, jc, jd, je, d0, fN, jf, o6, jg, cl, d1, b9, o7 int32
	var cC, d2, o8, o9, pa, fO, fP, fQ, jh, ji, jj, jk, jl, pb, jm, fR int32
	var pc, pd, pe, jn, jo, pf, pg, fS, jp, fT, d3, c0, ph, jq, pi, pj int32
	var fU, pk, jr, js, pl, c1, cD, pm, pn, po, pp, pq, pr, d4, d5, jt int32
	var ps, pt, d6, ju, pu, pv, pw, px, jv, jw, py, pz, jx, pA, pB, jy int32
	var d7, pC, jz, pD, pE, pF, jA, c2, pG, pH, pI, pJ, fV, pK, pL, jB int32
	var pM, jC, jD, pN, pO, jE, pP, pQ, pR, pS, pT, pU, jF, pV, pW, jG int32
	var pX, pY, jH, pZ, p0, jI, p1, p2, fW, fX, p3, c3, d8, cE, p4, fY int32
	var cF, fZ, d9, c4, p5, p6, p7, f0, f1, f2, jJ, jK, jL, jM, jN, cm int32
	var jO, p8, jP, jQ, p9, ea, eb, f3, qa, c5, cG, qb, qc, qd, qe, qf int32
	var qg, ec, ed, jR, qh, qi, ee, jS, qj, qk, ql, qm, jT, jU, qn, qo int32
	var jV, jW, qp, jX, qq, qr, qs, qt, qu, jY, jZ, qv, qw, qx, j0, qy int32
	var qz, qA, qB, qC, qD, f4, qE, qF, qG, j1, qH, qI, qJ, f5, qK, qL int32
	var qM, qN, qO, qP, f6, qQ, qR, f7, j2, f8, j3, qS, ef, c6, eg, f9 int32
	var eh, j4, j5, qT, j6, j7, j8, j9, ka, qU, qV, qW, y, t, U, ga int32
	var ab, gb, kb, kc, kd, cH, gc, bE, qX, bH, gd, ke, ge, gf, qY, kf int32
	var kg, qZ, q0, q1, q2, gg, q3, gh, kh, ki, gi, gj, cI, gk, ei, gl int32
	var q4, q5, q6, kj, gm, gn, gp, kk, kl, gq, gr, bI, gs, gt, q7, q8 int32
	var gu, km, q9, bU, b1, bd, bV, gv, c7, ca, gw, ra, rb, rc, rd, bW int32
	var kn, cb, gx, ko, re, rf, kp, kq, rg, rh, kr, gy, gz, gA, gB, ej int32
	var ri, rj, ks, kt, ku, kv, ek, el, em, en, c8, gC, eo, gD, gE, c9 int32
	var kw, ep, rk, da, b2, eq, rl, kx, gF, rm, ky, gG, kz, kA, kB, rn int32
	var kC, cn, kD, ro, kE, rp, kF, kG, kH, kI, kJ, rq, kK, rr, kL, gH int32
	var rs, rt, kM, kN, kO, kP, ru, kQ, kR, kS, gI, er, kT, kU, kV, rv int32
	var kW, kX, rw, kY, rx, kZ, k0, db, ry, dc, rz, cc, k1, es, k2, rA int32
	var rB, gJ, rC, rD, k3, k4, k5, gK, k6, gL, rE, k7, k8, k9, la, et int32
	var gM, eu, lb, lc, gN, ld, le, ev, ew, ex, ey, rF, gO, dd, rG, rH int32
	var gP, rI, gQ, lf, lg, lh, li, lj, rJ, lk, rK, ll, lm, rL, rM, ln int32
	var rN, rO, lo, lp, lq, lr, ls, lt, lu, lv, rP, rQ, lw, lx, ly, ez int32
	var de, co, gR, gS, eA, rR, rS, gT, lz, lA, rT, lB, lC, lD, lE, lF int32
	var lG, lH, lI, lJ, df, bJ, dg, dh, di, gU, eB, rU, rV, lK, bF, gV int32
	var lL, rW, dj, rX, rY, rZ, gW, cJ, lM, lN, lO, lP, lQ, lR, gX, lS int32
	var r0, r1, r2, gY, r3, r4, eC, lT, gZ, eD, dk, lU, r5, g0, g1, g2 int32
	var r6, lV, lW, lX, r7, r8, bC, bX, bY, b3, cp, cq, cd, lY, lZ, r9 int32
	var sa, sb, sc, sd, ma, se, sf, sg, sh, g3, bZ, si, g4, sj, sk, sl int32
	var bt, bK, bL, bM, bN, bO, bP, eE, ce, eF, eG, eH, eI, b4, cK, mb int32
	var mc, sm, md, sn, so, dl, me, sp, sq, sr, dm, b5, eJ, mf, mg, ss int32
	var st, eK, g5, su, sv, sw, mh, mi, bm, bn, bo, bp, bq, br, g6, sx int32
	var mj, eL, eM, eN, mk, ml, eO, eP, sy, mm, cL, cM, mn, g7, g8, g9 int32
	var ha, hb, hc, mo, mp, mq, mr, ms, mt, mu, cf, hd, he, hf, hg, hh int32
	var hi, hj, sz, sA, sB, sC, cr, sD, sE, sF, mv, dn, sG, sH, eQ, mw int32
	var eR, sI, sJ, mx, sK, sL, my, cN, sM, sN, mz, cO, hk, sO, sP, mA int32
	var sQ, hl, sR, mB, hm, do, mC, mD, mE, mF, sS, mG, sT, mH, mI, mJ int32
	var sU, mK, mL, sV, mM, mN, sW, mO, sX, hn, sY, sZ, ho, mP, mQ, cs int32
	var cP, b6, ct, mR, hp, mS, hq, eS, hr, s0, eT, eU, eV, s1, s2, s3 int32
	var bD, dp, cg, mT, eW, mU, mV, mW, mX, mY, mZ, b0, ch, bk, eX, bs int32
	var bA, bj, bQ, bR, m0, hs, m1, dq, m2, m3, m4, m5, m6, m7, s4, m8 int32
	var m9, ht, s5, eY, hu, na, nb, dr, nc, s6, s7, s8, ds, nd, s9, ta int32
	var tb, ne, tc, td, te, tf, dt, nf, tg, th, ti, du, ng, tj, tk, tl int32
	var b7, nh, dv, ni, tm, tn, to, dw, nj, tp, tq, tr, dx, nk, ts, tt int32
	var tu, dy, nl, tv, tw, tx, dz, nm, ty, tz, tA, dA, nn, tB, tC, tD int32
	var eZ, hv, no, hw, np, hx, tE, nq, tF, tG, nr, ns, tH, nt, tI, nu int32
	var hy, nv, nw, nx, ny, hz, e0, nz, nA, tJ, e1, hA, nB, hB, nC, hC int32
	var tK, nD, tL, tM, nE, nF, tN, nG, tO, nH, hD, nI, nJ, nK, nL, hE int32
	var e2, nM, nN, tP, nO, nP, nQ, hF, tQ, nR, tR, ci, cu, tS, tT, nS int32
	var tU, nT, e3, tV, tW, tX, nU, hG, tY, tZ, t0, nV, e4, e5, nW, t1 int32
	var t2, nX, nY, hH, nZ, hI, e6, hJ, t3, e7, e8, e9, t4, t5, t6, t7 int32
	var hK, n0, hL, n1, hM, fa, hN, t8, fb, fc, fd, t9, ua, ub, uc, cv int32
	var ud, n2, hO, ue, uf, n3, n4, fe, n5, ug, uh, ui, hP, n6, n7, uj int32
	var n8, n9, oa, bu, bv, bw, bx, by, cQ, uk, hQ, cR, ob, oc, hR, ul int32
	var hS, od, hT, oe, um, un, uo, up, dB, dC, dD, dE, dF, dG, of, og int32
	var hU, hV, hW, cS, cT, cU, cw, oh, oi, hX, oj, ok, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ac, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, uq, ol, bg, ff, fg int32
	var fh, fi, fj, fk, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC int64
	_, _, _, _, _, _, _, _, _, _, _ = q6, rj, rQ, sS, tG, tI, tJ, tM, tO, tP, uk
	om = m.G0
	bS = om - 144
	m.G0 = bS
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = *(*int32)(unsafe.Add(a, uint32(l3)))
	hY = *(*int32)(unsafe.Add(a, uint32(l12)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	if hZ == 0 {
		goto O
	}
	on = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+92)))
	oo = *(*int32)(unsafe.Add(a, uint32(hY)+16))
	m.StepsLeft = b - 1
	op = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, on, oo)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto P
	}
	if op == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 133
	bg = bS
b:
	ff = bg
	fg = 0
t:
	m.G0 = ff + 144
	m.StepsLeft = b
	return fg
O:
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = l10
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = cj
	fl = 0
	or = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	switch or + -129 {
	case 0, 1, 3:
		goto a4
	default:
		fn = l11
		fo = cV
		fp = fl
		cW = fl
		fq = fl
	case 8:
		goto a5
	}
Q:
	h2 = 0
	*(*uint16)(unsafe.Add(a, uint32(cj)+1)) = uint16(h2)
	if l13 != 0 {
		goto a6
	}
	h3 = h2
a7:
	fr = 0
	h4 = -1
	ck = l0
	h5 = l1
	h6 = l2
	h7 = l3
	h8 = l4
	h9 = l5
	ia = l6
	ib = l7
	ic = l8
	id = l9
	fs = l5 + 6
	ie = fn
	ft = l12
	ig = l13
	dH = bS
	ih = cj
	fu = fo
	cx = fp
	dI = cW
	fv = fq
	fw = int32(uint32(cW) >> 8)
	ii = h3
	ij = l12 + 44
	bT = cj + l5 + 3
	ik = base.B2i32(l13 == fr)
	il = h4
	fx = base.B2i32(cW == 65535)
	im = cj
	in = 1
	io = fr
	ip = fr
	iq = h4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fv&base.B2i32(cx != 0) != 1 {
		is = fs
		dJ = bT
		goto a9
	}
	if fx != 0 {
		goto ba
	}
	if dI != cx {
		goto bb
	}
ba:
	ow = 125
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(ow)
	ox = int32(uint32(cx) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bT)+1)) = uint8(ox)
	fy = 3
	ir = 2
bc:
	*(*uint8)(unsafe.Add(a, uint32(bT+ir))) = uint8(cx)
	is = fs + fy
	dJ = bT + fy
a9:
	*(*int32)(unsafe.Add(a, uint32(dH)+140)) = fu
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(dH)+136)) = bG
	fz = 1
	it = int32(uint32(ck)>>18) & fz
	fA = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cX = -1
	ad = ck
	n = h5
	B = h6
	H = h7
	i = h8
	I = h9
	J = ia
	K = ib
	L = ic
	N = id
	cY = is
	C = ie
	e = ft
	k = ig
	c = dH
	O = ih
	j = fu
	cy = dJ
	V = dI
	W = fv
	X = fw
	P = ii
	Q = ij
	D = dJ
	E = ik
	u = il
	Y = fx
	w = im
	Z = in
	v = io
	z = ip
	x = iq
	fB = bG
	iu = bG
	F = ck & 655360
	q = ck & 524288
	G = int32(uint32(ck)>>3) & fz
	ae = it
	af = it ^ fz
	A = fA
	R = fA + 64
	S = fA + 160
	bh = cX
	ag = bG
	ah = bG
	dK = dJ
	ai = bG
	be = cX
	r = cX
	h = cX
	aj = bG
	bf = bG
	s = bG
	o = bG
	l = ck
	p = bG
	dL = cX
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bz = bB & -65536
	if k == 0 {
		g = cY
		d = cy
		aa = dK
		goto u
	}
	oA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	oB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	iv = oA + oB
	if uint32(cy) <= uint32(iv+-100) {
		goto be
	}
	if uint32(cy) < uint32(iv) {
		goto bf
	}
	iw = 152
bg:
	*(*int32)(unsafe.Add(a, uint32(i))) = iw
	bg = c
	goto b
P:
	m.StepsLeft = b
	return 0
a5:
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+3)))
	ou = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+94)))
	*(*uint16)(unsafe.Add(a, uint32(bS)+26)) = uint16(ou)
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = l11
	h1 = 8
	ov = h0<<(uint(h1)%32) | int32(uint32(h0)>>(uint(h1)%32))
	*(*uint16)(unsafe.Add(a, uint32(bS)+24)) = uint16(ov)
	fm = 0
	fn = bS + 20
	fo = cV
	fp = fm
	cW = fm
	fq = fm
	goto Q
a4:
	os = int32(*(*uint16)(unsafe.Add(a, uint32(cV+-4))))
	ot = *(*int32)(unsafe.Add(a, uint32(cV)))
	fn = l11
	fo = cV + 4
	fp = os
	cW = ot
	fq = 1
	goto Q
a6:
	h3 = bS + 136
	goto a7
bb:
	*(*uint8)(unsafe.Add(a, uint32(bT)+2)) = uint8(dI)
	*(*uint8)(unsafe.Add(a, uint32(bT)+1)) = uint8(fw)
	oy = 126
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(oy)
	oz = int32(uint32(cx) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bT)+3)) = uint8(oz)
	fy = 5
	ir = 4
	goto bc
u:
	bi = bB & 65535
	if ag != 0 {
		goto bh
	}
	iz = 1
bi:
	if fB != 0 {
		goto bj
	}
	iA = dL
bk:
	iB = base.B2i32(uint32(bB) < 2150891520) | base.B2i32(2151612416 < uint32(bz))
	if iB != 0 {
		goto bl
	}
	T = dL
bm:
	if iB != 0 {
		goto bn
	}
	f = iu
bo:
	iC = 65536
	iD = 139
	cZ = 0
	switch int32(uint32(bB)>>16) + -32768 {
	case 0, 1, 25:
		goto bp
	case 2:
		goto bq
	case 3:
		goto br
	case 4, 33:
		goto bs
	case 5:
		goto bt
	case 6:
		goto bu
	case 7:
		goto bv
	case 8:
		goto bw
	case 9:
		goto bx
	case 10, 14:
		goto by
	case 11, 12:
		goto bz
	default:
	case 15:
		cf = ai
		hd = iD
		he = cZ
		hf = cZ
		hg = cZ
		hh = E
		hi = 1
		hj = cZ
		goto v
	case 16:
		goto bA
	case 17, 19, 20:
		goto bB
	case 18:
		goto bC
	case 21:
		goto bD
	case 22:
		goto bE
	case 23:
		goto bF
	case 24:
		goto bG
	case 26:
		goto bH
	case 27:
		goto bI
	case 32:
		goto bJ
	case 34:
		goto bK
	case 35:
		goto bL
	case 36:
		goto bM
	case 37:
		goto bN
	case 38:
		goto bO
	case 39:
		goto bP
	case 40:
		goto bQ
	case 41, 45:
		goto w
	case 42:
		goto bR
	case 43, 44:
		goto R
	case 46, 48:
		goto bS
	case 47, 49:
		goto bT
	case 50:
		goto bU
	case 51:
		goto bV
	case 52, 53, 54:
		y = cZ
		t = iC
		goto m
	case 55, 56, 57:
		goto bW
	case 58, 59, 60:
		goto bX
	case 61, 62, 63:
		goto bY
	}
	if -1 < bB {
		cc = bB
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 189
	bg = c
	goto b
be:
	if uint32(cy) < uint32(dK) {
		goto bZ
	}
	dM = cy
b0:
	if uint32(bB) < 2150891520 {
		goto S
	}
	if 2151612417 <= uint32(bz) {
		goto S
	}
	g = cY
	d = dM
	aa = dM
	goto u
bf:
	iw = 186
	goto bg
bZ:
	dM = dK
	goto b0
S:
	ix = dM - D
	if !(uint32(ix) <= uint32(2147483627-cY)) {
		*(*int32)(unsafe.Add(a, uint32(i))) = 120
		bg = c
		goto b
	}
	iy = cY + ix
	if uint32(iy) < 65537 {
		g = iy
		d = D
		aa = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
bh:
	iz = dL
	goto bi
bj:
	iA = iz
	goto bk
bl:
	T = iA
	goto bm
bn:
	f = d
	goto bo
a:
	uq = *(*int32)(unsafe.Add(a, uint32(ac)+140))
	ol = uq + 4
	*(*int32)(unsafe.Add(a, uint32(ac)+140)) = ol
	ad = ak
	n = al
	B = am
	H = an
	i = ao
	I = ap
	J = aq
	K = ar
	L = as
	N = at
	cY = au
	C = av
	e = aw
	k = ax
	c = ac
	O = ay
	j = ol
	cy = az
	V = aA
	W = aB
	X = aC
	P = aD
	Q = aE
	D = aF
	E = aG
	u = aH
	Y = aI
	w = aJ
	Z = aK
	v = aL
	z = aM
	x = aN
	fB = aO
	iu = aP
	F = aQ
	q = aR
	G = aS
	ae = aT
	af = aU
	A = aV
	R = aW
	S = aX
	bh = aY
	ag = aZ
	ah = a0
	dK = a1
	ai = a2
	be = a3
	r = a4
	h = a5
	aj = a6
	bf = a7
	s = a8
	o = a9
	l = ba
	p = bb
	dL = bc
	goto bd
T:
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = oh
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = oi
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = hX
	aZ = ag
	a0 = oj
	a1 = aa
	a2 = ok
	a3 = be
	a4 = r
	a5 = hX
	a6 = o
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
h:
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = cS
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = cT
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = cU
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = cw
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = r
	a4 = r
	a5 = cw
	a6 = o
	a7 = s
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
y:
	cS = hU
	cT = hV
	cU = 1
	cw = hW
	goto h
U:
	if ct&8 != 0 {
		goto b1
	}
	ob = 29
b2:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ob)
	oc = d + 1
	if cR == 0 {
		goto b3
	}
	base.MemoryCopy(m, oc, c+68, cR)
b3:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	switch hR + -10 {
	case 0, 3:
		goto b4
	default:
	}
b5:
	hS = oc + cR
	od = base.B2i32(cR == 1) | base.B2i32(b6 == 0)
	if h != -1 {
		goto b6
	}
	hT = -2
	if od != 0 {
		goto b7
	}
	oe = -2
	dB = oe
	dC = s
	dD = hT
	dE = oe
	dF = aj
	dG = o
n:
	if cP != 0 {
		goto b8
	}
	of = 0
b9:
	if cP != 0 {
		goto ca
	}
	og = ct & -9
cb:
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = hS
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 1
	aP = f
	aQ = F
	aR = q
	aS = of
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = dD
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = r
	a4 = dB
	a5 = dE
	a6 = dF
	a7 = s
	a8 = dC
	a9 = dG
	ba = og
	bb = p
	bc = T
	goto a
cc:
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(cs)
	cR = 1
	goto U
f:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fk
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fk
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fk
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fk
	bD = d + 4
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bD
	dp = 0
	cg = l & -9
	mT = l & 131072
	eW = g
	mU = j
	mV = dp
	mW = dp
	mX = dp
	mY = iQ
	mZ = dp
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = mU
	ch = mV
	bk = mW
	eX = mX
	bs = mY
	bA = bD
	bj = mZ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = b0 + 4
	bR = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if bR == -2146631680 {
		goto ce
	}
	if bR == -2147155968 {
		goto cf
	}
	m0 = base.B2i32(bR == -2145583104)
	if bR == -2145583104 {
		goto cg
	}
	if bR != -2145648640 {
		goto ch
	}
cg:
	hs = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if hs < 3 {
		goto ci
	}
	m1 = hs
cj:
	if l&8 != 0 {
		goto ck
	}
	dq = hs
cl:
	if int32(uint32(l)>>17)&base.B2i32(n&2048 == dp) == 0 {
		m9 = bj
		goto W
	}
	if 2 < uint32(dq+-8) {
		goto cm
	}
	m2 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bA + m2
	if bR == -2145583104 {
		goto cn
	}
	m3 = 3
co:
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(m3)
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = m4 + 1
	if dq == 9 {
		goto cp
	}
	m5 = 16
cq:
	if dq == 8 {
		goto cr
	}
	m6 = m5
cs:
	*(*uint8)(unsafe.Add(a, uint32(m4))) = uint8(m6)
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = m7 + 1
	s4 = 0
	*(*uint8)(unsafe.Add(a, uint32(m7))) = uint8(s4)
	n8 = ch
	n9 = m2
	oa = bj
ct:
	bu = b0 + 8
	bv = n8
	bw = n9
	bx = m0
	by = oa
d:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	uk = base.B2i32(uint32(cQ) <= uint32(bD))
	if uint32(cQ) <= uint32(bD) {
		goto cu
	}
	hQ = 1
cv:
	if k == 0 {
		b0 = bu
		ch = bv
		bk = bw
		eX = hQ
		bs = bx
		bA = cQ
		bj = by
		goto V
	}
	if uint32(cQ) <= uint32(bD) {
		b0 = bu
		ch = bv
		bk = bw
		eX = hQ
		bs = bx
		bA = cQ
		bj = by
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bD
	eW = cQ - bD + eW
	mU = bu
	mV = bv
	mW = bw
	mX = 1
	mY = bx
	mZ = by
	goto cd
l:
	if q == 0 {
		goto cc
	}
	mR = c + 68
	hp = 0
	mS = *(*int32)(unsafe.Add(a, _consts[202]))
	if hp < mS {
		goto cw
	}
	hq = hp
cx:
	eS = hp
	hr = 10181840
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hq == eS {
		eT = hq
		goto cz
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if s0 < cs {
		goto cA
	}
	eT = eS
cz:
	eU = cs
	eV = eT
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eV < 1 {
		goto cC
	}
	s1 = eU&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(mR+eV))) = uint8(s1)
	eU = int32(uint32(eU) >> 6)
	eV = eV + -1
	goto cB
X:
	if bl == ho {
		goto f
	}
	if dN != ho {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 12
	mP = l & 8
	if mP != 0 {
		goto cD
	}
	mQ = 1
cE:
	cs = bl
	cP = int32(uint32(mP) >> 3)
	b6 = mQ
	ct = l | 8
	goto l
z:
	sY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(sY+bl))))
	ho = sZ
	goto X
A:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = hn
	bg = c
	goto b
v:
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sA = sz + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sA)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(hd)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	sB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sB + 4
	sC = *(*int32)(unsafe.Add(a, uint32(e)+160))
	m.StepsLeft = b - 1
	cr = Fn5507(m, l, n, c+132, c+140, i, hf, c+84, c+76, c+88, c+80, c+12, C, e, P)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto P
	}
	if cr == 0 {
		bg = c
		goto b
	}
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sF = sE + -1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sF)
	mv = 0
	dn = he & base.B2i32(mv < cr)
	if hg == mv {
		goto cF
	}
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	sH = sG + -1
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(sH)
	cN = dn
B:
	if k == 0 {
		goto cG
	}
	mN = cN
cH:
	sW = *(*int32)(unsafe.Add(a, uint32(c)+136))
	mO = sW + -6
	if uint32(mO) <= uint32(2147483627-g) {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
Y:
	cf = mo
	hd = mp
	he = mq
	hf = mr
	hg = ms
	hh = mt
	hi = mu
	hj = 0
	goto v
C:
	mo = g7
	mp = g8
	mq = g9
	mr = ha
	ms = hb
	mt = hc
	mu = 1
	goto Y
i:
	mn = 0
	g7 = cL
	g8 = iD
	g9 = mn
	ha = cM
	hb = mn
	hc = E
	goto C
Z:
	cL = mm
	cM = 1
	goto i
o:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(eP)
	sy = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sy + 12
	mm = ai
	goto Z
aa:
	eP = 149
	goto o
ab:
	eO = 0
	cf = ai
	hd = mk
	he = eO
	hf = eO
	hg = ml
	hh = eO
	hi = eO
	hj = 1
	goto v
p:
	eN = 0
	mo = ai
	mp = eL
	mq = eN
	mr = eN
	ms = eM
	mt = eN
	mu = eN
	goto Y
c:
	g6 = 0
	sx = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if t == y {
		goto cJ
	}
	mj = 2
cK:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = sx | mj
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = bm
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = bn
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = base.B2i32(fB != g6) & base.B2i32(y != g6)
	aP = bo
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = bp
	a5 = ga
	a6 = aj
	a7 = bf
	a8 = bq
	a9 = gb
	ba = l
	bb = br
	bc = T
	goto a
ac:
	bm = g
	bn = f
	bo = f
	bp = mh
	bq = mi
	br = p
	goto c
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	mb = cK + -29
	if 25 < uint32(mb) {
		goto cL
	}
	if int32(1)<<(uint(mb)%32)&33558543 != 0 {
		goto D
	}
cL:
	switch cK + -110 {
	case 0, 1:
		goto cM
	case 2:
		goto cN
	default:
	}
	if cK == 67 {
		goto D
	}
	if cK == 80 {
		goto D
	}
	if cK != 93 {
		b5 = b4
		goto E
	}
	mc = 2
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+3)))
	if uint32((sm+-15)&255) < uint32(mc) {
		goto cO
	}
	md = 0
cP:
	sn = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	dm = b4 + md + sn
F:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dm
	b5 = dm
E:
	eJ = ce - b5
	if eJ < 1 {
		bm = eE
		bn = ce
		bo = eF
		bp = eG
		bq = eH
		br = eI
		goto c
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if 117 < uint32(mf) {
		goto ae
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf)+uint32(_consts[204]))))
	if mg == 0 {
		goto ae
	}
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(mg)
	bm = eE
	bn = ce
	bo = eF
	bp = eG
	bq = eH
	br = eI
	goto c
e:
	if gc != 0 {
		bm = bK
		bn = bL
		bo = bM
		bp = bN
		bq = bO
		br = bP
		goto c
	}
	eE = bK
	ce = bL
	eF = bM
	eG = bN
	eH = bO
	eI = bP
	goto ad
af:
	if uint32(bH+-29) < 4 {
		goto cQ
	}
	if bH == 163 {
		bm = g
		bn = d
		bo = f
		bp = U
		bq = ab
		br = p
		goto c
	}
	if uint32(bH) < 23 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 110
	bg = c
	goto b
ag:
	eB = bJ + -3
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+-2))))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+-1))))
	lK = rU<<8 | rV
	bF = eB - lK
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if cH^1|base.B2i32(gV != 133) != 0 {
		goto cS
	}
	lL = 135
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(lL)
	dj = lL
cT:
	if k != 0 {
		cJ = dj
		goto G
	}
	if -1 < bV {
		goto cU
	}
	gW = dj + 5
cV:
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(gW)
	cJ = gW
G:
	if cH == 0 {
		goto cW
	}
	lM = cJ & 255
	if lM == 144 {
		goto cX
	}
	if lM != 139 {
		goto cY
	}
cX:
	lN = 0
	lO = lN - lK
	lP = 3 - lO
	if lP == lN {
		goto cZ
	}
	base.MemoryCopy(m, bF+3, bF, lP)
cZ:
	if cJ&255 == 139 {
		goto c0
	}
	lQ = -115
c1:
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(lQ)
	lR = 6
	gX = lR - lO
	*(*uint8)(unsafe.Add(a, uint32(bJ)+5)) = uint8(gX)
	lS = int32(uint32(gX) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+4)) = uint8(lS)
	r0 = 124
	*(*uint8)(unsafe.Add(a, uint32(bJ)+3)) = uint8(r0)
	*(*uint8)(unsafe.Add(a, uint32(bF)+2)) = uint8(gX)
	*(*uint8)(unsafe.Add(a, uint32(bF)+1)) = uint8(lS)
	gY = bJ + lR
c2:
	if gU == 0 {
		goto c3
	}
	r3 = 153
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(r3)
c3:
	if 2 <= uint32(ca) {
		eE = df
		ce = gY
		eF = dg
		eG = dh
		eH = di
		eI = bV
		goto ad
	}
	bm = df
	bn = gY
	bo = dg
	bp = dh
	bq = di
	br = bV
	goto c
ah:
	df = lE
	bJ = lF
	dg = lJ
	dh = lG
	di = lH
	gU = lI
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
aj:
	de = ly
	co = ez
	gR = ez ^ -1
	gS = ez + 1
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if de != 0 {
		goto c5
	}
	bK = lx
	bL = co
	bM = ep
	bN = gD
	bO = gE
	bP = bV
	goto e
c6:
	rP = *(*int32)(unsafe.Add(a, uint32(c)+136))
	fj = base.I64_extend_i32_s(rP+7) * base.I64_extend_i32_s(c9)
	rQ = base.B2i32(4294967295 < fj)
	if 4294967295 < fj {
		goto c7
	}
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(fj)
c7:
	if 4294967295 < fj {
		goto ai
	}
	lw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483633-c8) < uint32(lw) {
		goto ai
	}
	lx = lw + c8 + -6
	ly = gC
	ez = eo
	goto aj
ak:
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 3
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = kJ
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = kC
	a3 = be
	a4 = r
	a5 = kI
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
bp:
	gK = 0
	if T == gK {
		ff = c
		fg = gK
		goto t
	}
	k6 = -1
	if k6 < T {
		goto c8
	}
	gL = k6
c9:
	if k != 0 {
		goto da
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if rE == 120 {
		goto db
	}
	ev = o
	ew = s
	ex = r
	ey = h
al:
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if rF<<16 == -2147418112 {
		goto dc
	}
	gO = d - w
	dd = w
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+2)))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+1)))
	gP = 8
	rI = gO<<(uint(gP)%32) | int32(uint32(gO&65280)>>(uint(gP)%32))
	*(*uint16)(unsafe.Add(a, uint32(dd)+1)) = uint16(rI)
	gQ = rG | rH<<(uint(gP)%32)
	if gQ != 0 {
		gO = gQ
		dd = dd - gQ
		goto dd
	}
	lg = ev
	lh = ew
	li = ex
	lj = ey
de:
	rJ = 121
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rJ)
	lk = d - O
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(lk)
	rK = int32(uint32(lk) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rK)
	*(*int32)(unsafe.Add(a, uint32(B))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(J))) = lg
	*(*int32)(unsafe.Add(a, uint32(K))) = lj
	*(*int32)(unsafe.Add(a, uint32(L))) = lh
	*(*int32)(unsafe.Add(a, uint32(N))) = li
	if k == 0 {
		goto am
	}
	ll = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(g) <= uint32(2147483627-ll) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	ff = c
	fg = gK
	goto t
an:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
x:
	k1 = 1
	if F == 0 {
		cs = cc
		cP = k1
		b6 = G
		ct = l
		goto l
	}
	if l&8 == 0 {
		cs = cc
		cP = k1
		b6 = G
		ct = l
		goto l
	}
	es = 1
	k2 = base.I32_div_s(cc, int32(128))
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(k2<<(uint(es)%32))+uint32(_consts[205]))))
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+rA<<8+(cc-k2<<7)<<(uint(es)%32)))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(rB*12)+uint32(_consts[206]))))
	if gJ == 0 {
		cs = cc
		cP = es
		b6 = G
		ct = l
		goto l
	}
	if n&128 == 0 {
		goto dg
	}
	rC = *(*int32)(unsafe.Add(a, uint32(gJ<<2)+uint32(_consts[207])))
	if uint32(rC) < 128 {
		cs = cc
		cP = es
		b6 = G
		ct = l
		goto l
	}
dg:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gJ)
	rD = 2576
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(rD)
	if h == -1 {
		goto dh
	}
	k3 = bh
di:
	k4 = -2
	if uint32(h) < uint32(k4) {
		goto dj
	}
	k5 = k4
dk:
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 3
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 1
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = k3
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = k5
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	rz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = rz
	goto x
bG:
	kR = -2
	if uint32(h) < uint32(kR) {
		goto dl
	}
	kS = kR
dm:
	gI = base.B2i32(uint32(bi+-6) < 17)
	if uint32(bi+-6) < 17 {
		goto dn
	}
	er = h
do:
	if 1 < uint32(bi+-15) {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kU = 16
	kV = int32(uint32(kT) >> (uint(kU) % 32))
	if bi != kU {
		goto ao
	}
	if kV != 0 {
		goto ao
	}
	rv = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rv)
	cS = g
	cT = d + 1
	cU = gI
	cw = er
	goto h
bw:
	kP = 8
	ru = bB<<(uint(kP)%32) | int32(uint32(bB&65280)>>(uint(kP)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(ru)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = bi
	kQ = 0
	g7 = ai
	g8 = 137
	g9 = 1
	ha = 2
	hb = kQ
	hc = kQ
	goto C
ap:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gH)
	rs = 117
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rs)
	rt = int32(uint32(gH) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rt)
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = 1
	kM = -2
	if uint32(h) < uint32(kM) {
		goto dq
	}
	kN = kM
dr:
	kO = 0
	oh = d + 3
	oi = kO
	hX = kN
	oj = kO
	ok = kL
	goto T
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(rr) {
		kL = kK
		gH = bi
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kK
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
aq:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cn)
	kD = 8
	ro = int32(uint32(cn) >> (uint(kD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ro)
	if l&kD != 0 {
		goto ds
	}
	kE = 113
dt:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kE)
	rp = *(*int32)(unsafe.Add(a, uint32(e)+136))
	kF = 1
	if uint32(cn) < 32 {
		goto du
	}
	kG = kF
dv:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = rp | kG
	kH = -2
	if uint32(h) < uint32(kH) {
		goto dw
	}
	kI = kH
dx:
	if h == -1 {
		goto dy
	}
	kJ = bh
dz:
	rq = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cn) <= uint32(rq) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cn
	goto ak
br:
	if 9 < uint32(bi) {
		goto dA
	}
	kA = Q + bi<<2
dB:
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	rn = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(rn) {
		kC = kB
		cn = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kB
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
m:
	if y != 0 {
		U = r
		ga = h
		ab = s
		gb = o
		goto dC
	}
	U = be
	ga = bh
	ab = bf
	gb = aj
dC:
	kb = int32(uint32(bB+2144010240) >> 16)
	if 10 < uint32(kb) {
		goto ar
	}
	kc = int32(1) << (uint(kb) % 32)
	if kc&585 == 0 {
		goto dD
	}
	kd = 0
	cH = 1
	gc = kd
	bE = kd
as:
	qX = base.B2i32(t == y)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	gd = bH + -110
	if 29 < uint32(gd) {
		goto af
	}
	ke = int32(1) << (uint(gd) % 32)
	if ke&738066432 == 0 {
		goto dE
	}
	bU = g
	b1 = d
	bd = f
	bV = p
	gv = bH
	c7 = t
	ca = y
dF:
	gw = 1
	if cH|(base.B2i32(c7 != gw)|base.B2i32(ca != gw)) != gw {
		bm = bU
		bn = b1
		bo = bd
		bp = U
		bq = ab
		br = bV
		goto c
	}
	if gv != 139 {
		goto at
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+3)))
	if ra != 149 {
		goto at
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(bd+rb<<8+rc))))
	if rd != 120 {
		bm = bU
		bn = b1
		bo = bd
		bp = U
		bq = ab
		br = bV
		goto c
	}
at:
	bW = b1 - bd
	if c7 == 65536 {
		goto dG
	}
	kn = c7
dH:
	if uint32(gv) < 133 {
		goto dI
	}
	cb = c7
dJ:
	switch ca {
	case 0:
		goto dK
	case 1:
		ek = bU
		el = b1
		em = U
		en = ab
		goto H
	default:
	}
	if k != 0 {
		goto dL
	}
	gB = ca + -1
	ej = b1
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gB == 0 {
		goto dN
	}
	if bW == 0 {
		goto dO
	}
	base.MemoryCopy(m, ej, bd, bW)
dO:
	gB = gB + -1
	ej = ej + bW
	goto dM
bX:
	y = 0
	t = 1
	goto m
bW:
	y = 1
	t = iC
	goto m
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	qV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = qW
	t = qV
	goto m
bv:
	j1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k == 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 16
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = j1 + g + 9
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
bu:
	qv = 118
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qv)
	qw = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+4))
	j0 = 8
	qy = int32(uint32(qx) >> (uint(j0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qy)
	qz = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qA)
	qB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+8))
	qD = int32(uint32(qC) >> (uint(j0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qD)
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qE = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qE)
	qF = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(qF)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = f4 + 12
	qG = int32(*(*uint8)(unsafe.Add(a, _consts[208])))
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + qG
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	p3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d8 = p3 + c3
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	fY = 0
	cF = p4
	fZ = fY
	d9 = fY
	c4 = fY
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(p5) <= uint32(fZ) {
		goto dR
	}
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(cF+8))))
	if cE != p6 {
		ea = d9
		eb = c4
		goto I
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	f0 = d8
	f1 = p7
	f2 = cE
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f2 != 0 {
		goto dT
	}
	jN = 0
dU:
	if jN != 0 {
		ea = d9
		eb = c4
		goto I
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	if bz == -2145320960 {
		kL = c3
		gH = cm
		goto ap
	}
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(cF+10))))
	p8 = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jP = 1
	if uint32(cm) < 32 {
		goto dV
	}
	jQ = jP
dW:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = p8 | jQ
	p9 = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cm) <= uint32(p9) {
		ea = jO
		eb = cm
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cm
	ea = jO
	eb = cm
I:
	cF = cF + 12
	fZ = fZ + 1
	d9 = ea
	c4 = eb
	goto dQ
J:
	fX = 0
	g7 = ai
	g8 = fW
	g9 = 1
	ha = fX
	hb = fX
	hc = fX
	goto C
bH:
	fW = 135
	goto J
bK:
	fW = 134
	goto J
bq:
	fW = 133
	goto J
bQ:
	jI = 1
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p2 = p1 + jI
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p2)
	eL = 132
	eM = jI
	goto p
bO:
	jH = 1
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p0 = pZ + jH
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p0)
	eL = 130
	eM = jH
	goto p
bN:
	jG = 1
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	pY = pX + jG
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(pY)
	eL = 129
	eM = jG
	goto p
bM:
	pR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if pR != -2145845248 {
		goto au
	}
	pS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 4294246398 < uint32(pS+2143354879) {
		goto au
	}
	pT = 163
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(pT)
	pU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = pU + 4
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 1
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
bP:
	jE = 1
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	pQ = pP + jE
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(pQ)
	mk = 131
	ml = jE
	goto ab
bL:
	jD = 1
	pN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	pO = pN + jD
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(pO)
	mk = 127
	ml = jD
	goto ab
bD:
	fV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if pK == 0 {
		goto dX
	}
	if 10 <= uint32(fV) {
		goto dY
	}
	eP = 150
	goto o
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	jA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(c2) <= uint32(pG) {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = jA
	bg = c
	goto b
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	pE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pF = 168
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pF)
	mm = pE
	goto Z
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	jg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d1 = jg + cl
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	cC = o7
	d2 = 0
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(o8) <= uint32(d2) {
		goto av
	}
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(cC+8))))
	if b9 != o9 {
		goto aw
	}
	pa = *(*int32)(unsafe.Add(a, uint32(cC)))
	fO = d1
	fP = pa
	fQ = b9
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fQ != 0 {
		goto d2
	}
	jl = 0
d3:
	if jl != 0 {
		goto aw
	}
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(cC+10))))
	if pb != 0 {
		goto d4
	}
	if bz == -2146238464 {
		goto d5
	}
	jm = -111
d6:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(jm)
	fR = cC + 4
	pc = *(*int32)(unsafe.Add(a, uint32(fR)))
	pd = int32(uint32(pc) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pd)
	pe = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(pe)
	jn = 3
	jo = *(*int32)(unsafe.Add(a, uint32(fR)))
	pf = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(jo) <= uint32(pf) {
		cL = cl
		cM = jn
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = jo
	cL = cl
	cM = jn
	goto i
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fN = 1
	jf = int32(uint32(d0)>>18) & fN
	o6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = d0
	al = o6
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = int32(uint32(d0)>>3) & fN
	aT = jf
	aU = jf ^ fN
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = d0
	bb = p
	bc = T
	goto a
w:
	o0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[209])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o0)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i5 + 4
	fH = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	if fH < i6 {
		goto d7
	}
	i7 = fH
d8:
	dU = g
	fI = i7
	cA = d + 2
	dV = fH
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fI != 0 {
		goto ea
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*uint8)(unsafe.Add(a, uint32(o1))) = uint8(dV)
	i8 = 0
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(i8)
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = dU
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = cA + 1
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = i8
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto w
bV:
	oZ = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = oZ | 4096
	goto w
bU:
	oX = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = oX | 4096
	oY = 159
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oY)
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 1
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
R:
	oW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[209])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oW)
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 1
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
bS:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto R
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = 1
	dT = g
	cz = C
	b8 = d
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	if cz == 0 {
		goto ax
	}
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(cz)+6)))
	if uint32(oR) < uint32(iY&65535) {
		goto ax
	}
	if k == 0 {
		goto ec
	}
	iZ = dT + 3
	i0 = b8
ed:
	oV = *(*int32)(unsafe.Add(a, uint32(cz)))
	dT = iZ
	cz = oV
	b8 = i0
	goto eb
by:
	iQ = 0
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bl < iQ {
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dN != -2146631680 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	if bz == -2146828288 {
		cc = bl
		goto x
	}
	iR = -2
	if uint32(h) < uint32(iR) {
		goto ef
	}
	fC = iR
eg:
	iS = l & 8
	if F == 0 {
		goto q
	}
	if iS == 0 {
		goto q
	}
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[205]))))
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+oE<<8+bl&127<<1))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(oF*12)+uint32(_consts[206]))))
	if fD == 0 {
		goto q
	}
	if n&128 == 0 {
		goto eh
	}
	oG = *(*int32)(unsafe.Add(a, uint32(fD<<2)+uint32(_consts[207])))
	if uint32(oG) < 128 {
		goto q
	}
eh:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(fD)
	oH = 2575
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(oH)
	hU = g
	hV = d + 3
	hW = fC
	goto y
bz:
	if bz == -2146697216 {
		goto ei
	}
	iM = -93
ej:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iM)
	iN = -2
	if uint32(h) < uint32(iN) {
		goto ek
	}
	iO = iN
el:
	iP = 1
	oh = d + iP
	oi = iP
	hX = iO
	oj = ah
	ok = ai
	goto T
bF:
	if l&32 != 0 {
		goto em
	}
	iI = 12
en:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iI)
	iJ = -2
	if uint32(h) < uint32(iJ) {
		goto eo
	}
	iK = iJ
ep:
	iL = 1
	cS = g
	cT = d + iL
	cU = iL
	cw = iK
	goto h
bE:
	if l&1024 != 0 {
		goto eq
	}
	iH = 25
er:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iH)
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 1
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
bx:
	if l&1024 == 0 {
		goto es
	}
	oC = 28
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oC)
	if h == -1 {
		goto et
	}
	iE = bh
eu:
	iF = -2
	if uint32(h) < uint32(iF) {
		goto ev
	}
	iG = iF
ew:
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 1
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = iE
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = iG
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
es:
	oD = 27
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oD)
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 1
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
et:
	iE = -2
	goto eu
ev:
	iG = h
	goto ew
eq:
	iH = 26
	goto er
em:
	iI = 13
	goto en
eo:
	iK = h
	goto ep
ei:
	iM = 13
	goto ej
ek:
	iO = h
	goto el
ee:
	if bz != -2146828288 {
		goto f
	}
	if dN < 0 {
		goto f
	}
	oM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if oM != -2146631680 {
		goto f
	}
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[205]))))
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+oN<<8+bl&127<<1))))
	iX = oO * 12
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+uint32(_consts[206]))))
	if oP == 0 {
		goto ex
	}
	if n&128 == 0 {
		goto f
	}
	if 128 <= uint32(dN|bl) {
		goto f
	}
	goto z
ef:
	fC = h
	goto eg
q:
	if iS != 0 {
		goto ey
	}
	iT = 31
ez:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iT)
	iU = 1
	dO = d + iU
	if q == 0 {
		goto ay
	}
	if uint32(bl) < 128 {
		goto ay
	}
	fE = 0
	iV = *(*int32)(unsafe.Add(a, _consts[202]))
	if fE < iV {
		goto eA
	}
	fF = fE
eB:
	dP = fE
	fG = 10181840
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fF == dP {
		dQ = fF
		goto eD
	}
	oI = *(*int32)(unsafe.Add(a, uint32(fG)))
	if oI < bl {
		goto eE
	}
	dQ = dP
eD:
	dR = bl
	dS = dQ
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dS < 1 {
		goto eG
	}
	oJ = dR&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(dO+dS))) = uint8(oJ)
	dR = int32(uint32(dR) >> 6)
	dS = dS + -1
	goto eF
ey:
	iT = 32
	goto ez
az:
	hU = g
	hV = dO + iW
	hW = fC
	goto y
ay:
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(bl)
	iW = iU
	goto az
eH:
	iW = dQ + 1
	goto az
eA:
	fF = iV
	goto eB
eE:
	dP = dP + 1
	fG = fG + 4
	goto eC
eG:
	oK = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[210])))
	oL = oK | dR
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(oL)
	goto eH
ex:
	if F == 0 {
		goto z
	}
	if uint32(bl) < 128 {
		goto z
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[211])))
	ho = oQ + bl
	goto X
ax:
	if iY&65535 != 0 {
		goto eI
	}
	i1 = -92
eJ:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(i1)
	i2 = -2
	if uint32(h) < uint32(i2) {
		goto eK
	}
	i3 = i2
eL:
	i4 = 1
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = dT
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = b8 + i4
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = 0
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = i4
	a0 = ah
	a1 = aa
	a2 = ai
	a3 = be
	a4 = r
	a5 = i3
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
ec:
	oS = 166
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(oS)
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+1)) = uint8(oT)
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+2)) = uint8(oU)
	iZ = dT
	i0 = b8 + 3
	goto ed
eI:
	i1 = -91
	goto eJ
eK:
	i3 = h
	goto eL
d7:
	i7 = i6
	goto d8
ea:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i9 + 4
	fJ = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	if q == 0 {
		goto eM
	}
	ja = c + 68
	fK = 0
	jb = *(*int32)(unsafe.Add(a, _consts[202]))
	if fK < jb {
		goto eN
	}
	fL = fK
eO:
	dW = fK
	fM = 10181840
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fL == dW {
		dX = fL
		goto eQ
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if o2 < fJ {
		goto eR
	}
	dX = dW
eQ:
	dY = fJ
	dZ = dX
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dZ < 1 {
		goto eT
	}
	o3 = dY&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ja+dZ))) = uint8(o3)
	dY = int32(uint32(dY) >> 6)
	dZ = dZ + -1
	goto eS
aA:
	if k == 0 {
		goto eU
	}
	jc = dU + cB
	jd = cA
	je = dV
eV:
	dU = jc
	fI = fI + -1
	cA = jd
	dV = je
	goto d9
eM:
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(fJ)
	cB = 1
	goto aA
eW:
	cB = dX + 1
	goto aA
eN:
	fL = jb
	goto eO
eR:
	dW = dW + 1
	fM = fM + 4
	goto eP
eT:
	o4 = *(*int32)(unsafe.Add(a, uint32(dX<<2)+uint32(_consts[210])))
	o5 = o4 | dY
	*(*uint8)(unsafe.Add(a, uint32(ja))) = uint8(o5)
	goto eW
eU:
	if cB == 0 {
		goto eX
	}
	base.MemoryCopy(m, cA, c+68, cB)
eX:
	jc = dU
	jd = cA + cB
	je = cB + dV
	goto eV
eY:
	if bz == -2146238464 {
		goto eZ
	}
	jr = -111
e0:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(jr)
	js = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = js
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = js
	if k != 0 {
		goto aB
	}
	pl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c1 = pl
	cD = 0
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pm) <= uint32(cD) {
		goto aC
	}
	m.StepsLeft = b - 1
	pn = Fn5475(m, d1, c1+2, b9)
	a = m.M
	b = m.StepsLeft
	if pn != 0 {
		goto e2
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(c1+b9+2))))
	if po == 0 {
		goto e3
	}
e2:
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	c1 = c1 + pp
	cD = cD + 1
	goto e1
av:
	if bz != -2146172928 {
		goto aD
	}
	fS = 1
	if uint32(fS) < uint32(b9) {
		goto e4
	}
	jp = fS
e5:
	fT = jp + -1
	d3 = cl + fS
	c0 = 0
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fT == 0 {
		goto e7
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(jg+d3))))
	jq = c0*10 + ph + -48
	if uint32(jq) < 65536 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 161
	hn = d3
	goto A
d4:
	pg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(d2) < uint32(pg) {
		goto eY
	}
	goto av
aw:
	cC = cC + 12
	d2 = d2 + 1
	goto d0
d2:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	if jh == ji {
		goto e9
	}
	if uint32(ji) < uint32(jh) {
		goto fa
	}
	jj = -1
fb:
	jl = jj
	goto d3
e9:
	jk = 1
	fO = fO + jk
	fP = fP + jk
	fQ = fQ + -1
	goto d1
fa:
	jj = 1
	goto fb
d5:
	jm = -109
	goto d6
fc:
	pj = 147
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pj)
	if c0 != 0 {
		goto fd
	}
	fU = 65535
fe:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(fU)
	pk = int32(uint32(fU) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pk)
	cL = cl
	cM = 3
	goto i
aD:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hn = cl
	goto A
e4:
	jp = b9
	goto e5
e7:
	pi = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(c0) <= uint32(pi) {
		goto fc
	}
	goto aD
e8:
	fT = fT + -1
	d3 = d3 + 1
	c0 = jq
	goto e6
fd:
	fU = c0
	goto fe
eZ:
	jr = -109
	goto e0
aB:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	pB = pA + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pB)
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	d7 = 8
	pC = jy<<(uint(d7)%32) | int32(uint32(jy)>>(uint(d7)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(pC)
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	pD = jz<<(uint(d7)%32) | int32(uint32(jz)>>(uint(d7)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(pD)
	cL = cl
	cM = 5
	goto i
aE:
	if jx == 0 {
		bg = c
		goto b
	}
	goto aB
ff:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cD
	d4 = 1
	d5 = c1
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = 1
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+1)))
	d6 = ps<<8 | pt
	if uint32(d6) < 32 {
		goto fh
	}
	ju = jt
fi:
	pu = *(*int32)(unsafe.Add(a, uint32(e)+136))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ju | pu
	pv = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(d6) <= uint32(pv) {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = d6
fj:
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pw) <= uint32(cD+d4) {
		goto aF
	}
	px = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jv = d5 + px
	jw = jv + 2
	m.StepsLeft = b - 1
	py = Fn5475(m, d1, jw, b9)
	a = m.M
	b = m.StepsLeft
	if py != 0 {
		goto aF
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(jw+b9))))
	if pz == 0 {
		d4 = d4 + 1
		d5 = jv
		goto fg
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = d4
	jx = 1
	goto aE
aC:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	pr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = d1 - pr
	jx = 0
	goto aE
e3:
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cD) < uint32(pq) {
		goto ff
	}
	goto aC
fh:
	ju = jt << (uint(d6) % 32)
	goto fi
dZ:
	pH = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(c2) <= uint32(pH) {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = c2
fk:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(c2)
	pI = 145
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pI)
	pJ = int32(uint32(c2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pJ)
	cL = jA + -2
	cM = 3
	goto i
dX:
	if fV != 10 {
		goto aa
	}
	pM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if pM == 44 {
		goto fl
	}
	jC = -107
fm:
	eP = jC
	goto o
dY:
	if fV != 10 {
		goto aa
	}
	pL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(pL) < 45 {
		goto fn
	}
	jB = -107
fo:
	eP = jB
	goto o
fn:
	jB = -106
	goto fo
fl:
	jC = -106
	goto fm
au:
	jF = 1
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	pW = pV + jF
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(pW)
	eL = 128
	eM = jF
	goto p
dR:
	if c4 != 0 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hn = c3
	goto A
dT:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if jJ == jK {
		goto fq
	}
	if uint32(jK) < uint32(jJ) {
		goto fr
	}
	jL = -1
fs:
	jN = jL
	goto dU
fq:
	jM = 1
	f0 = f0 + jM
	f1 = f1 + jM
	f2 = f2 + -1
	goto dS
fr:
	jL = 1
	goto fs
dV:
	jQ = jP << (uint(cm) % 32)
	goto dW
fp:
	if d9 == 0 {
		kC = c3
		cn = c4
		goto aq
	}
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f3
	if k != 0 {
		goto aG
	}
	qa = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c5 = qa
	cG = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(qb) <= uint32(cG) {
		goto aH
	}
	m.StepsLeft = b - 1
	qc = Fn5475(m, d8, c5+2, cE)
	a = m.M
	b = m.StepsLeft
	if qc != 0 {
		goto fu
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(c5+cE+2))))
	if qd == 0 {
		goto fv
	}
fu:
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	c5 = c5 + qe
	cG = cG + 1
	goto ft
aG:
	if l&8 != 0 {
		goto fw
	}
	jW = 115
fx:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jW)
	qp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jX = 8
	qq = int32(uint32(qp) >> (uint(jX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qq)
	qr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qr)
	qs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qt = int32(uint32(qs) >> (uint(jX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qt)
	qu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qu)
	jY = -2
	if uint32(h) < uint32(jY) {
		goto fy
	}
	jZ = jY
fz:
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 5
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = f3
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = c3
	a3 = be
	a4 = r
	a5 = jZ
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
aI:
	if jV == 0 {
		bg = c
		goto b
	}
	goto aG
fA:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cG
	ec = 1
	ed = c5
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = 1
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+1)))
	ee = qh<<8 | qi
	if uint32(ee) < 32 {
		goto fC
	}
	jS = jR
fD:
	qj = *(*int32)(unsafe.Add(a, uint32(e)+136))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = jS | qj
	qk = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(ee) <= uint32(qk) {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = ee
fE:
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(ql) <= uint32(cG+ec) {
		goto aJ
	}
	qm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jT = ed + qm
	jU = jT + 2
	m.StepsLeft = b - 1
	qn = Fn5475(m, d8, jU, cE)
	a = m.M
	b = m.StepsLeft
	if qn != 0 {
		goto aJ
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(jU+cE))))
	if qo == 0 {
		ec = ec + 1
		ed = jT
		goto fB
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ec
	jV = 1
	goto aI
aH:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	qg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = d8 - qg
	jV = 0
	goto aI
fv:
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cG) < uint32(qf) {
		goto fA
	}
	goto aH
fC:
	jS = jR << (uint(ee) % 32)
	goto fD
fw:
	jW = 116
	goto fx
fy:
	jZ = h
	goto fz
dP:
	qH = 119
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qH)
	qI = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+4))
	f5 = 8
	qK = int32(uint32(qJ) >> (uint(f5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qK)
	qL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qM)
	qN = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+8))
	qP = int32(uint32(qO) >> (uint(f5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qP)
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qQ = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qQ)
	qR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+16))
	j2 = qR + f7
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	j3 = f7 + 1
	qS = int32(uint32(j3) >> (uint(f5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(qS)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(j3)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(f8)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = f6 + 16
	if f8 == 123 {
		goto fF
	}
	ef = f8
fG:
	c6 = j2 + 1
	eg = 0
	f9 = j1
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = d + eg
	j4 = f9 + -1
	if uint32(j4) < 2 {
		goto fI
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if j5 != ef {
		goto aK
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+1)))
	if qT != ef {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(eh+10))) = uint8(ef)
	j6 = c6 + 2
	j7 = f9 + -2
fJ:
	c6 = j6
	eg = eg + 1
	f9 = j7
	goto fH
fF:
	ef = 125
	goto fG
fI:
	j8 = 0
	*(*uint8)(unsafe.Add(a, uint32(eh+10))) = uint8(j8)
	j9 = 11
	ka = eg + j9
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ka)
	qU = int32(uint32(ka) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(qU)
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = eh + j9
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = j8
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = f7
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = p
	bc = T
	goto a
aK:
	*(*uint8)(unsafe.Add(a, uint32(eh+10))) = uint8(j5)
	j6 = c6 + 1
	j7 = j4
	goto fJ
ar:
	cH = 0
	gc = 1
	bE = ae
	goto as
dD:
	if kc&1170 == 0 {
		goto ar
	}
	cH = 0
	gc = 1
	bE = af
	goto as
dE:
	if ke&127 != 0 {
		goto fK
	}
	if gd != 7 {
		goto af
	}
	ge = 1
	if base.B2i32(t != ge)|base.B2i32(y != ge)|cH != ge {
		bm = g
		bn = d
		bo = f
		bp = U
		bq = ab
		br = p
		goto c
	}
	gf = 0
	if y == gf {
		gq = g
		gr = d
		bI = f
		gs = t
		gt = gf
		goto aL
	}
	if y != 1 {
		goto aM
	}
	if t != 65536 {
		goto aM
	}
	gq = g
	gr = d
	bI = f
	gs = 65536
	gt = 1
aL:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bI)+5)) = uint8(q7)
	q8 = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	*(*uint16)(unsafe.Add(a, uint32(bI)+3)) = uint16(q8)
	gu = 6
	*(*uint8)(unsafe.Add(a, uint32(bI)+2)) = uint8(gu)
	km = 135
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(km)
	*(*uint8)(unsafe.Add(a, uint32(bI)+8)) = uint8(gu)
	q9 = 121
	*(*uint16)(unsafe.Add(a, uint32(bI)+6)) = uint16(q9)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 9
	bU = gq
	b1 = gr + gu
	bd = bI
	bV = -1
	gv = km
	c7 = gs
	ca = gt
	goto dF
aM:
	gh = y - qX
	if k != 0 {
		goto fL
	}
	kh = 0
	if kh < gh {
		goto fM
	}
	ki = kh
fN:
	gj = ki
	gk = d
	gl = f
	gi = gj
	cI = gk
	ei = gl
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gi == 0 {
		gm = g
		gn = cI
		gp = ei
		goto aN
	}
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cI)+2)) = uint8(q4)
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	*(*uint16)(unsafe.Add(a, uint32(cI))) = uint16(q5)
	gj = gi + -1
	gk = cI + 3
	gl = cI
	gi = gj
	cI = gk
	ei = gl
	goto fO
fK:
	if t == 0 {
		mh = U
		mi = ab
		goto ac
	}
	if t != 1 {
		goto fP
	}
	if y == 1 {
		bm = g
		bn = d
		bo = f
		bp = U
		bq = ab
		br = p
		goto c
	}
fP:
	if y != 0 {
		goto fQ
	}
	if t == 65536 {
		qY = bE + 98
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qY)
		bK = g
		bL = d + 1
		bM = f
		bN = U
		bO = ab
		bP = p
		goto e
	}
fQ:
	kf = 1
	kg = d + kf
	if y != kf {
		goto fR
	}
	if t == 65536 {
		qZ = bE + 100
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qZ)
		bK = g
		bL = kg
		bM = f
		bN = U
		bO = ab
		bP = p
		goto e
	}
fR:
	if t != 1 {
		goto fS
	}
	if y == 0 {
		q0 = bE + 102
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q0)
		bK = g
		bL = kg
		bM = f
		bN = U
		bO = ab
		bP = p
		goto e
	}
fS:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(y)
	q1 = int32(uint32(y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(q1)
	q2 = bE + 104
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q2)
	if t == 65536 {
		goto fT
	}
	gg = t
fU:
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(gg)
	q3 = int32(uint32(gg) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(q3)
	bK = g
	bL = d + 5
	bM = f
	bN = U
	bO = ab
	bP = p
	goto e
fT:
	gg = 0
	goto fU
aN:
	if t == y {
		bK = gm
		bL = gn
		bM = gp
		bN = U
		bO = ab
		bP = p
		goto e
	}
	kk = 65536
	if t != kk {
		goto fV
	}
	kl = kk
fW:
	gq = gm
	gr = gn
	bI = gp
	gs = kl
	gt = gf
	goto aL
fL:
	fh = base.I64_extend_i32_s(int32(3)) * base.I64_extend_i32_s(gh)
	q6 = base.B2i32(4294967295 < fh)
	if 4294967295 < fh {
		goto fX
	}
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(fh)
fX:
	if 4294967295 < fh {
		goto an
	}
	kj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483627-g) < uint32(kj) {
		goto an
	}
	gm = kj + g
	gn = d
	gp = f
	goto aN
fM:
	ki = gh
	goto fN
fV:
	kl = t - y
	goto fW
dG:
	kn = ca + 1
	goto dH
dI:
	cb = kn
	goto dJ
aO:
	if c9 == 65536 {
		lE = c8
		lF = eo
		lG = gD
		lH = gE
		lI = kw
		lJ = ep
		goto ah
	}
	if k == 0 {
		goto fY
	}
	if c9 != 0 {
		goto c6
	}
fY:
	rk = bE + -105
	da = gC
	b2 = eo
	eq = c9
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eq == 0 {
		lx = c8
		ly = da
		ez = b2
		goto aj
	}
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(rk)
	if eq != 1 {
		goto f0
	}
	ky = da
	gG = b2 + 1
f1:
	if bW == 0 {
		goto f2
	}
	base.MemoryCopy(m, gG, ep, bW)
f2:
	da = ky
	b2 = gG + bW
	eq = eq + -1
	goto fZ
H:
	if cb != 65536 {
		goto f3
	}
	df = ek
	bJ = el
	dg = bd
	dh = em
	di = en
	gU = 0
	goto ag
dK:
	if uint32(cb) < 2 {
		goto f4
	}
	if cb != 65536 {
		goto f5
	}
f4:
	gx = bd + 1
	if bW == 0 {
		goto f6
	}
	base.MemoryCopy(m, gx, bd, bW)
f6:
	ko = b1 + 1
	if cb != 0 {
		goto f7
	}
	re = 167
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(re)
	bm = bU
	bn = ko
	bo = gx
	bp = U
	bq = ab
	br = bV
	goto c
aP:
	if cb == 65536 {
		lE = bU
		lF = gy
		lG = U
		lH = ab
		lI = gz
		lJ = gA
		goto ah
	}
	c8 = bU
	gC = kr
	eo = gy
	gD = U
	gE = ab
	c9 = cb + -1
	kw = gz
	ep = gA
	goto aO
f5:
	kp = bd + 4
	if bW == 0 {
		goto f8
	}
	base.MemoryCopy(m, kp, bd, bW)
f8:
	kq = 0
	*(*uint8)(unsafe.Add(a, uint32(bd)+3)) = uint8(kq)
	rg = 135
	*(*uint16)(unsafe.Add(a, uint32(bd)+1)) = uint16(rg)
	rh = bE + -105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rh)
	kr = bd + 2
	gy = b1 + 4
	gz = kq
	gA = kp
	goto aP
f7:
	rf = bE + -105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rf)
	kr = 0
	gy = ko
	gz = bd
	gA = gx
	goto aP
dN:
	kt = base.B2i32(ah != 0) & base.B2i32(4294967293 < uint32(U))
	if kt != 0 {
		goto f9
	}
	ku = ab
ga:
	if kt != 0 {
		goto gb
	}
	kv = U
gc:
	ek = bU
	el = ej
	em = kv
	en = ku
	goto H
dL:
	ri = *(*int32)(unsafe.Add(a, uint32(c)+136))
	fi = base.I64_extend_i32_s(ri) * base.I64_extend_i32_s(ca+-1)
	rj = base.B2i32(4294967295 < fi)
	if 4294967295 < fi {
		goto gd
	}
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(fi)
gd:
	if 4294967295 < fi {
		goto ge
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if !(uint32(2147483627-bU) < uint32(ks)) {
		ek = ks + bU
		el = b1
		em = U
		en = ab
		goto H
	}
ge:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
f9:
	ku = gb
	goto ga
gb:
	kv = ga
	goto gc
f3:
	c8 = ek
	gC = 0
	eo = el
	gD = em
	gE = en
	c9 = cb - ca
	kw = 0
	ep = bd
	goto aO
f0:
	rl = 135
	*(*uint8)(unsafe.Add(a, uint32(b2)+1)) = uint8(rl)
	kx = b2 + 2
	if da != 0 {
		goto gf
	}
	gF = 0
gg:
	*(*uint8)(unsafe.Add(a, uint32(b2)+3)) = uint8(gF)
	rm = int32(uint32(gF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b2)+2)) = uint8(rm)
	ky = kx
	gG = b2 + 4
	goto f1
gf:
	gF = kx - da
	goto gg
dA:
	kz = j + 4
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = kz
	kA = kz
	goto dB
ds:
	kE = 114
	goto dt
du:
	kG = kF << (uint(cn) % 32)
	goto dv
dw:
	kI = h
	goto dx
dy:
	kJ = -2
	goto dz
dq:
	kN = h
	goto dr
dl:
	kS = h
	goto dm
dn:
	er = kS
	goto do
dp:
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	if rw == 0 {
		goto K
	}
	if bi != 3 {
		goto K
	}
	if n&64 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 199
	bg = c
	goto b
ao:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(kT)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(kV)
	kW = 16
	if bi == kW {
		goto gh
	}
	kX = 15
gi:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kX)
	cS = g
	cT = d + 3
	cU = gI
	cw = er
	goto h
gh:
	kX = kW
	goto gi
K:
	kY = bB & 65535
	switch kY + -1 {
	case 0:
		db = bi
		goto r
	case 1, 2:
		dc = bi
		goto s
	case 3, 4:
		goto gj
	default:
	}
	if kY != 14 {
		dc = bi
		goto s
	}
	rx = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = rx | 4194304
	if q != 0 {
		goto gk
	}
	kZ = 13
gl:
	dc = kZ
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dc)
	cS = g
	cT = d + 1
	cU = gI
	cw = er
	goto h
r:
	ry = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if ry != 0 {
		dc = db
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 1
	dc = db
	goto s
gj:
	if l&131072 == 0 {
		db = bi
		goto r
	}
	if n&1024 != 0 {
		db = bi
		goto r
	}
	if bi == 4 {
		goto gm
	}
	k0 = 170
gn:
	db = k0
	goto r
gk:
	kZ = bi
	goto gl
gm:
	k0 = 169
	goto gn
dh:
	k3 = -2
	goto di
dj:
	k5 = h
	goto dk
c8:
	gL = Z
	goto c9
am:
	ff = c
	fg = gL
	goto t
aQ:
	ck = ad
	h5 = n
	h6 = B
	h7 = H
	h8 = i
	h9 = I
	ia = J
	ib = K
	ic = L
	id = N
	fs = lo
	ie = C
	ft = e
	ig = k
	dH = c
	ih = O
	fu = j + 4
	cx = lv & 65535
	dI = V
	fv = W
	fw = X
	ii = P
	ij = Q
	bT = lp
	ik = E
	il = lq
	fx = Y
	im = lr
	in = gL
	io = ls
	ip = lt
	iq = lu
	goto a8
dc:
	rM = 120
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rM)
	ln = d - w
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ln)
	rN = int32(uint32(ln) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rN)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	lo = g
	lp = d + 3
	lq = ey
	lr = d
	ls = ev
	lt = ew
	lu = ex
	lv = rO
	goto aQ
gp:
	lm = 3
	rL = *(*int32)(unsafe.Add(a, uint32(B)))
	lo = g + lm
	lp = rL + I + lm
	lq = u
	lr = w
	ls = v
	lt = z
	lu = x
	lv = lf
	goto aQ
da:
	lf = *(*int32)(unsafe.Add(a, uint32(j)))
	if lf&-65536 == -2147418112 {
		goto gp
	}
	lg = v
	lh = z
	li = x
	lj = u
	goto de
db:
	if u != h {
		goto aR
	}
	if v != o {
		goto aR
	}
	et = z
	gM = x
	eu = u
gq:
	lb = -3
	lc = base.B2i32(uint32(lb) < uint32(eu)) & base.B2i32(uint32(lb) < uint32(r)) & base.B2i32(uint32(h) < 4294967294)
	if lc != 0 {
		goto gr
	}
	gN = r
gs:
	if (gN^gM)&-3 == 0 {
		goto gt
	}
	ev = v
	ew = et
	ex = -2
	ey = eu
	goto al
aR:
	k7 = -2
	k8 = base.B2i32(uint32(u) < uint32(k7)) & base.B2i32(4294967293 < uint32(x))
	if k8 != 0 {
		goto gu
	}
	k9 = x
gv:
	if k8 != 0 {
		goto gw
	}
	la = z
gx:
	et = la
	gM = k9
	eu = k7
	goto gq
gu:
	k9 = u
	goto gv
gw:
	la = v
	goto gx
gt:
	if lc != 0 {
		goto gy
	}
	ld = s
gz:
	if et == ld {
		goto gA
	}
	le = -2
gB:
	ev = v
	ew = et
	ex = le
	ey = eu
	goto al
gr:
	gN = h
	goto gs
gy:
	ld = o
	goto gz
gA:
	le = gN | gM
	goto gB
df:
	*(*int32)(unsafe.Add(a, uint32(k))) = g + ll
	goto am
c5:
	eA = co + (gR + de)
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+2)))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+1)))
	gT = gS - de
	*(*uint8)(unsafe.Add(a, uint32(co+2))) = uint8(gT)
	lz = 8
	lA = int32(uint32(gT) >> (uint(lz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(co+1))) = uint8(lA)
	rT = 121
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(rT)
	*(*uint8)(unsafe.Add(a, uint32(eA)+2)) = uint8(gT)
	*(*uint8)(unsafe.Add(a, uint32(eA)+1)) = uint8(lA)
	lB = rR | rS<<(uint(lz)%32)
	if lB != 0 {
		goto gC
	}
	lC = 0
gD:
	lD = 3
	de = lC
	co = co + lD
	gR = gR + -3
	gS = gS + lD
	goto c4
gC:
	lC = de - lB
	goto gD
cS:
	if 1 < uint32((gV+123)&255) {
		dj = gV
		goto cT
	}
	rW = bE + 122
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(rW)
	bK = df
	bL = bJ
	bM = dg
	bN = dh
	bO = di
	bP = bV
	goto e
cU:
	if dj != 139 {
		cJ = dj
		goto G
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+2)))
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(bF+rX<<8+rY))))
	if rZ == 120 {
		cJ = 139
		goto G
	}
	gW = 144
	goto cV
cW:
	r4 = bE + 122
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(r4)
	bm = df
	bn = bJ
	bo = dg
	bp = dh
	bq = di
	br = bV
	goto c
cY:
	r1 = cJ + 1
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(r1)
	r2 = 124
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(r2)
	gY = bJ
	goto c2
c0:
	lQ = -120
	goto c1
j:
	if t == 0 {
		mh = bX
		mi = bY
		goto ac
	}
	cd = cp + bE
	if y != 0 {
		goto gE
	}
	lY = 1
	lZ = f + lY
	if t == lY {
		goto gF
	}
	if t != 65536 {
		goto gG
	}
	r9 = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(r9)
	bt = lZ
g:
	if bC == 0 {
		goto gH
	}
	if bC == 0 {
		goto gI
	}
	base.MemoryCopy(m, bt, c+68, bC)
gI:
	bK = g
	bL = bt + bC
	bM = f
	bN = bX
	bO = bY
	bP = p
	goto e
cR:
	if t != 1 {
		goto gJ
	}
	if y == 1 {
		bm = g
		bn = d
		bo = f
		bp = U
		bq = ab
		br = p
		goto c
	}
gJ:
	lV = 255
	lW = 52
	lX = 0
	if 1 < uint32((bH+-15)&lV) {
		bC = lX
		bX = U
		bY = ab
		b3 = -1
		cp = lW
		cq = lV
		goto j
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bC = lX
	bX = U
	bY = ab
	b3 = r8
	cp = lW
	cq = r7
	goto j
cQ:
	if t != 1 {
		goto gK
	}
	if y == 1 {
		bm = g
		bn = d
		bo = f
		bp = U
		bq = ab
		br = p
		goto c
	}
gK:
	eC = -1
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(d+eC))))
	gZ = base.I32_extend8_s(lT)
	eD = *(*int32)(unsafe.Add(a, uint32(bH<<2)+uint32(_consts[212])))
	if q == 0 {
		goto aS
	}
	if -65 < gZ {
		goto aS
	}
	dk = 0
	lU = gZ
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -65 < base.I32_extend8_s(lU) {
		goto gM
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+dk+-2))))
	dk = dk + -1
	lU = r5
	goto gL
aS:
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(gZ)
	g1 = 255
	g2 = 1
	if uint32(y) < 2 {
		bC = g2
		bX = U
		bY = ab
		b3 = eC
		cp = eD
		cq = g1
		goto j
	}
	if 30 < uint32(bH) {
		bC = g2
		bX = U
		bY = ab
		b3 = eC
		cp = eD
		cq = g1
		goto j
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(e)+160))
	bC = g2
	bX = r6 | base.B2i32(bH == 30)
	bY = lT
	b3 = eC
	cp = eD
	cq = g1
	goto j
gM:
	g0 = 1 - dk
	if g0 == 0 {
		goto gN
	}
	base.MemoryCopy(m, c+68, d+dk+-1, g0)
gN:
	bC = g0
	bX = U
	bY = ab
	b3 = -1
	cp = eD
	cq = 255
	goto j
gE:
	if y != 1 {
		goto gO
	}
	if t == 1 {
		bm = g
		bn = d
		bo = f
		bp = bX
		bq = bY
		br = p
		goto c
	}
	if t != 65536 {
		goto gP
	}
	sd = cd + 35
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sd)
	bt = f + 1
	goto g
gG:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(t)
	sb = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sb)
	sc = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sc)
	bt = f + 3
	goto g
gF:
	sa = cd + 37
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sa)
	bt = lZ
	goto g
gO:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(y)
	sg = int32(uint32(y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sg)
	sh = cp + 41
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sh)
	g3 = f + 3
	if t == y {
		bt = g3
		goto g
	}
	if bC == 0 {
		goto gQ
	}
	if bC == 0 {
		goto gR
	}
	base.MemoryCopy(m, g3, c+68, bC)
gR:
	bZ = g3 + bC
aT:
	if t != 65536 {
		goto gS
	}
	si = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(si)
	bt = bZ + 1
	goto g
gP:
	ma = t + -1
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ma)
	se = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(se)
	sf = int32(uint32(ma) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(sf)
	bt = d + 3
	goto g
gQ:
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bH)
	if !(0 <= b3) {
		bZ = f + 4
		goto aT
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(b3)
	bZ = f + 6
	goto aT
gS:
	g4 = t - y
	if g4 == 1 {
		sj = cd + 37
		*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(sj)
		bt = bZ + 1
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(bZ)+2)) = uint8(g4)
	sk = int32(uint32(g4) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bZ)+1)) = uint8(sk)
	sl = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(sl)
	bt = bZ + 3
	goto g
gH:
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bH)
	if !(0 <= b3) {
		bK = g
		bL = bt + 1
		bM = f
		bN = bX
		bO = bY
		bP = p
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(bt)+2)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(bt)+1)) = uint8(b3)
	bK = g
	bL = bt + 3
	bM = f
	bN = bX
	bO = bY
	bP = p
	goto e
cN:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+1)))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+2)))
	dm = b4 + sq<<8 + sr
	goto F
cM:
	dm = b4 + 33
	goto F
D:
	so = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[213]))))
	dl = b4 + so
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dl
	if q == 0 {
		b5 = dl
		goto E
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(dl+-1))))
	if uint32(me) < 192 {
		b5 = dl
		goto E
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(me&63)+uint32(_consts[214]))))
	dm = dl + sp
	goto F
cO:
	md = mc
	goto cP
ae:
	if eJ == 0 {
		goto gT
	}
	base.MemoryCopy(m, b5+3, b5, eJ)
gT:
	ss = 133
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(ss)
	st = 121
	*(*uint8)(unsafe.Add(a, uint32(ce)+3)) = uint8(st)
	eK = eJ + 3
	*(*uint8)(unsafe.Add(a, uint32(ce)+5)) = uint8(eK)
	g5 = 8
	su = int32(uint32(eK) >> (uint(g5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ce)+4)) = uint8(su)
	sv = *(*int32)(unsafe.Add(a, uint32(c)+132))
	sw = eK<<(uint(g5)%32) | int32(uint32(eK&65280)>>(uint(g5)%32))
	*(*uint16)(unsafe.Add(a, uint32(sv)+1)) = uint16(sw)
	bm = eE
	bn = ce + 6
	bo = eF
	bp = eG
	bq = eH
	br = eI
	goto c
cJ:
	mj = g6
	goto cK
cG:
	mz = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if hi == 0 {
		goto gU
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if h != -1 {
		goto aU
	}
	if cO == -1 {
		goto aU
	}
	hk = -2
	sO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	sP = base.B2i32(uint32(cO) < uint32(hk))
	if uint32(cO) < uint32(hk) {
		goto gV
	}
	mA = o
gW:
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	do = sQ
	mC = hk
	mD = sP
	mE = cO
	mF = mA
gX:
	sS = base.B2i32(uint32(do) < 4294967294)
	if uint32(do) < 4294967294 {
		goto gY
	}
	mG = r
gZ:
	sT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(do) < 4294967294 {
		goto g0
	}
	mH = s
g1:
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = mz
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = cN
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = mC
	aZ = ag
	a0 = mD
	a1 = aa
	a2 = cf
	a3 = r
	a4 = mG
	a5 = mE
	a6 = o
	a7 = s
	a8 = mH
	a9 = mF
	ba = l
	bb = cr
	bc = T
	goto a
g2:
	sM = 149
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(sM)
	if k != 0 {
		mN = dn
		goto cH
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = sN
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = dn
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = cf
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = cr
	bc = T
	goto a
cF:
	if hh == 0 {
		cN = dn
		goto B
	}
	eQ = d
	mw = 1
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = mw + -1
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+1)))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+2)))
	mx = eQ + sI<<8 + sJ
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	if sK != 121 {
		eQ = mx
		mw = eR
		goto g3
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if sL != 168 {
		goto g4
	}
	if eR == 0 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(i))) = 154
	bg = c
	goto b
g4:
	if !(uint32(0-eR) < 2) {
		*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
		*(*int32)(unsafe.Add(a, uint32(i))) = 127
		bg = c
		goto b
	}
	if eR == 0 {
		my = -2
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = my
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = my
		cN = dn
		goto B
	}
	cN = base.B2i32(0 < cr)
	goto B
gU:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mJ = -2
	sU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mK = hj & base.B2i32(uint32(mI) < uint32(mJ)) & base.B2i32(uint32(sU) < uint32(mJ))
	if mK != 0 {
		goto g5
	}
	mL = r
g6:
	sV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if mK != 0 {
		goto g7
	}
	mM = s
g8:
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = mz
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = cN
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = h
	aZ = ag
	a0 = 0
	a1 = aa
	a2 = cf
	a3 = r
	a4 = mL
	a5 = h
	a6 = o
	a7 = s
	a8 = mM
	a9 = o
	ba = l
	bb = cr
	bc = T
	goto a
aU:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 4294967293 < uint32(cO) {
		hm = hl
		goto aV
	}
	if uint32(hl) < 4294967294 {
		hm = hl
		goto aV
	}
	sR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = sR
	mB = cO | sC
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mB
	hm = mB
aV:
	do = hm
	mC = h
	mD = 0
	mE = h
	mF = o
	goto gX
gV:
	mA = sO
	goto gW
gY:
	mG = do
	goto gZ
g0:
	mH = sT
	goto g1
g5:
	mL = mI
	goto g6
g7:
	mM = sV
	goto g8
cI:
	sX = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(sX)
	*(*int32)(unsafe.Add(a, uint32(d)+1)) = 7930624
	ak = ad
	al = n
	am = B
	an = H
	ao = i
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = mO + g
	av = C
	aw = e
	ax = k
	ac = c
	ay = O
	az = d + 6
	aA = V
	aB = W
	aC = X
	aD = P
	aE = Q
	aF = D
	aG = E
	aH = u
	aI = Y
	aJ = w
	aK = Z
	aL = v
	aM = z
	aN = x
	aO = mN
	aP = f
	aQ = F
	aR = q
	aS = G
	aT = ae
	aU = af
	aV = A
	aW = R
	aX = S
	aY = bh
	aZ = ag
	a0 = ah
	a1 = aa
	a2 = cf
	a3 = be
	a4 = r
	a5 = h
	a6 = aj
	a7 = bf
	a8 = s
	a9 = o
	ba = l
	bb = cr
	bc = T
	goto a
cD:
	mQ = G
	goto cE
g9:
	cR = eT + 1
	goto U
cw:
	hq = mS
	goto cx
cA:
	eS = eS + 1
	hr = hr + 4
	goto cy
cC:
	s2 = *(*int32)(unsafe.Add(a, uint32(eT<<2)+uint32(_consts[210])))
	s3 = s2 | eU
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(s3)
	goto g9
aW:
	n8 = 1
	n9 = bk
	oa = m9
	goto ct
L:
	bu = bQ
	bv = b7
	bw = bk
	bx = 1
	by = bj
	goto d
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bQ
	nU = -2
	if uint32(h) < uint32(nU) {
		goto ha
	}
	hG = nU
hb:
	if eX == 0 {
		goto aX
	}
	if mT != 0 {
		goto aY
	}
	if bk != 0 {
		goto aY
	}
	if bs != 0 {
		goto aX
	}
aY:
	if bj != 0 {
		goto hc
	}
	if mT != 0 {
		cv = bA
		goto k
	}
	if q == 0 {
		cv = bA
		goto k
	}
	if bs == 0 {
		cv = bA
		goto k
	}
	if bz == -2146566144 {
		cv = bA
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bA + 1
	tY = 2
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(tY)
hd:
	nX = 256
	nY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hH = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[202]))
	if hH < nZ {
		goto he
	}
	hI = hH
hf:
	e6 = hH
	hJ = 10181840
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hI == e6 {
		e7 = hI
		goto hh
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if t3 < nX {
		goto hi
	}
	e7 = e6
hh:
	e8 = nX
	e9 = e7
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e9 < 1 {
		goto hk
	}
	t4 = e8&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(nY+e9))) = uint8(t4)
	e8 = int32(uint32(e8) >> 6)
	e9 = e9 + -1
	goto hj
aZ:
	switch ci + -10 {
	case 0, 3:
		goto hl
	default:
	}
hm:
	tT = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if tT|65536 != -2145452032 {
		goto hn
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if nS == -2147155968 {
		goto ho
	}
	nT = cu + 8
	e3 = nS
hp:
	switch e3 + -10 {
	case 0, 3:
		goto hq
	default:
	}
hr:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = e3
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	tW = Fn5521(m, c+96, c+92, l, n, e, ci, e3)
	a = m.M
	b = m.StepsLeft
	bu = nT
	bv = tW + ch
	bw = bk
	bx = bs
	by = bj
	goto d
cf:
	tR = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ci = tR
	cu = b0 + 8
	goto aZ
ch:
	if bR <= -1 {
		goto hs
	}
	ci = bR
	cu = bQ
	goto aZ
ci:
	m1 = 0
	goto cj
ck:
	dq = m1
	goto cl
W:
	ht = dq * 12
	s5 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[215])))
	eY = A + s5
	ur = *(*int64)(unsafe.Add(a, uint32(eY)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(eY)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(eY)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(eY)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = uu
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[216])))
	na = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[217])))
	if na < 0 {
		goto M
	}
	nb = A + na
	if -1 < hu {
		goto ht
	}
	dr = 0
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr == 32 {
		goto M
	}
	nc = c + 32 + dr
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(nc))))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(nb+dr))))
	s8 = s6 & (s7 ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nc))) = uint8(s8)
	dr = dr + 1
	goto hu
cm:
	if q != 0 {
		goto hv
	}
	m8 = 0
hw:
	m9 = m8 | bj
	goto W
cn:
	m3 = 4
	goto co
cp:
	m5 = 15
	goto cq
cr:
	m6 = 14
	goto cs
hv:
	m8 = m0
	goto hw
M:
	ne = hu >> 31
	switch ne ^ -1 + (hu ^ ne) {
	case 0:
		goto hx
	case 1:
		goto hy
	default:
	}
a0:
	if bR == -2145583104 {
		goto hz
	}
	dt = 0
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == 32 {
		goto aW
	}
	nf = c + 96 + dt
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(nf))))
	th = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+dt))))
	ti = tg | th
	*(*uint8)(unsafe.Add(a, uint32(nf))) = uint8(ti)
	dt = dt + 1
	goto hA
ht:
	ds = 0
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds == 32 {
		goto M
	}
	nd = c + 32 + ds
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(nd))))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(nb+ds))))
	tb = s9 | ta
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(tb)
	ds = ds + 1
	goto hB
hy:
	te = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	tf = te & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(tf)
	goto a0
hx:
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	td = tc & 195
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(td)
	goto a0
hz:
	du = 0
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 32 {
		goto aW
	}
	ng = c + 96 + du
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(ng))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+du))))
	tl = tj | (tk ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(ng))) = uint8(tl)
	du = du + 1
	goto hC
hs:
	if bR&-65536 != -2145910784 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 189
		bg = c
		goto b
	}
	b7 = ch + 1
	nh = bR & 65535
	switch nh + -6 {
	case 0:
		goto hD
	case 1:
		goto hE
	case 2:
		goto hF
	case 3:
		goto hG
	case 4:
		goto hH
	case 5:
		goto hI
	default:
		bu = bQ
		bv = b7
		bw = bk
		bx = bs
		by = bj
		goto d
	case 9, 10:
	case 12:
		goto hJ
	case 13:
		goto hK
	case 14:
		goto hL
	case 15:
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bA + 1
	nO = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if nh == 16 {
		goto hN
	}
	nP = 4
hO:
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(nP)
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nQ + hF
	tQ = int32(uint32(nO) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(nQ))) = uint8(tQ)
	nR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nR + hF
	*(*uint8)(unsafe.Add(a, uint32(nR))) = uint8(nO)
	bu = b0 + 8
	bv = ch
	bw = hF
	bx = bs
	by = bj
	goto d
hL:
	nE = c + 96
	nF = c + 92
	tN = 10181712
	nG = *(*int32)(unsafe.Add(a, _consts[218]))
	if nG == 0 {
		goto hP
	}
	m.StepsLeft = b - 1
	tO = Fn5516(m, nE, nF, cg, n, e, 0, nG+-1)
	a = m.M
	b = m.StepsLeft
hP:
	if cg&524288 != 0 {
		goto hQ
	}
	nH = -1
hR:
	hD = tN
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nI = *(*int32)(unsafe.Add(a, uint32(hD)))
	if nI == -1 {
		goto hT
	}
	nJ = hD
	nK = nI
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = nK + 1
	hE = nJ + 4
	e2 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if nL == e2 {
		nJ = hE
		nK = e2
		goto hU
	}
	nM = -1
	if e2 == nM {
		goto hV
	}
	nN = e2 + nM
hW:
	m.StepsLeft = b - 1
	tP = Fn5516(m, nE, nF, cg, n, e, nL, nN)
	a = m.M
	b = m.StepsLeft
	hD = hE
	goto hS
hM:
	e1 = 10181712
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(e1)))
	if hA == -1 {
		goto hY
	}
	nB = hA
	hB = e1
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = nB + 1
	hC = hB + 4
	tK = *(*int32)(unsafe.Add(a, uint32(hC)))
	if nC == tK {
		nB = nC
		hB = hC
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = hA
	nD = *(*int32)(unsafe.Add(a, uint32(hB+0)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nD
	tL = *(*int32)(unsafe.Add(a, uint32(e1)))
	m.StepsLeft = b - 1
	tM = Fn5521(m, c+96, c+92, cg, n, e, tL, nD)
	a = m.M
	b = m.StepsLeft
	e1 = hC
	goto hX
hJ:
	nr = c + 96
	ns = c + 92
	tH = 10181632
	nt = *(*int32)(unsafe.Add(a, _consts[219]))
	if nt == 0 {
		goto h0
	}
	m.StepsLeft = b - 1
	tI = Fn5516(m, nr, ns, cg, n, e, 0, nt+-1)
	a = m.M
	b = m.StepsLeft
h0:
	if cg&524288 != 0 {
		goto h1
	}
	nu = -1
h2:
	hy = tH
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nv = *(*int32)(unsafe.Add(a, uint32(hy)))
	if nv == -1 {
		goto h4
	}
	nw = hy
	nx = nv
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = nx + 1
	hz = nw + 4
	e0 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if ny == e0 {
		nw = hz
		nx = e0
		goto h5
	}
	nz = -1
	if e0 == nz {
		goto h6
	}
	nA = e0 + nz
h7:
	m.StepsLeft = b - 1
	tJ = Fn5516(m, nr, ns, cg, n, e, ny, nA)
	a = m.M
	b = m.StepsLeft
	hy = hz
	goto h3
hK:
	eZ = 10181632
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if hv == -1 {
		goto h9
	}
	no = hv
	hw = eZ
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = no + 1
	hx = hw + 4
	tE = *(*int32)(unsafe.Add(a, uint32(hx)))
	if np == tE {
		no = np
		hw = hx
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = hv
	nq = *(*int32)(unsafe.Add(a, uint32(hw+0)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nq
	tF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.StepsLeft = b - 1
	tG = Fn5521(m, c+96, c+92, cg, n, e, tF, nq)
	a = m.M
	b = m.StepsLeft
	eZ = hx
	goto h8
hF:
	dA = 0
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dA == 32 {
		goto L
	}
	nn = c + 96 + dA
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(nn))))
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(A+dA))))
	tD = tB | (tC ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(tD)
	dA = dA + 1
	goto ib
hG:
	dz = 0
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dz == 32 {
		bu = bQ
		bv = b7
		bw = bk
		bx = bs
		by = bj
		goto d
	}
	nm = c + 96 + dz
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(A+dz))))
	tA = ty | tz
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(tA)
	dz = dz + 1
	goto ic
hH:
	dy = 0
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy == 32 {
		goto L
	}
	nl = c + 96 + dy
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(S+dy))))
	tx = tv | (tw ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nl))) = uint8(tx)
	dy = dy + 1
	goto id
hI:
	dx = 0
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dx == 32 {
		bu = bQ
		bv = b7
		bw = bk
		bx = bs
		by = bj
		goto d
	}
	nk = c + 96 + dx
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(nk))))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(S+dx))))
	tu = ts | tt
	*(*uint8)(unsafe.Add(a, uint32(nk))) = uint8(tu)
	dx = dx + 1
	goto ie
hD:
	dw = 0
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw == 32 {
		goto L
	}
	nj = c + 96 + dw
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(R+dw))))
	tr = tp | (tq ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nj))) = uint8(tr)
	dw = dw + 1
	goto ig
hE:
	dv = 0
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dv == 32 {
		bu = bQ
		bv = b7
		bw = bk
		bx = bs
		by = bj
		goto d
	}
	ni = c + 96 + dv
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(R+dv))))
	to = tm | tn
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(to)
	dv = dv + 1
	goto ih
h9:
	bu = bQ
	bv = b7
	bw = bk
	bx = bs
	by = bj
	goto d
h4:
	bu = bQ
	bv = b7
	bw = bk
	bx = bs
	by = bj
	goto d
h1:
	nu = 1114111
	goto h2
h6:
	nA = nu
	goto h7
hY:
	bu = bQ
	bv = b7
	bw = bk
	bx = bs
	by = bj
	goto d
hT:
	bu = bQ
	bv = b7
	bw = bk
	bx = bs
	by = bj
	goto d
hQ:
	nH = 1114111
	goto hR
hV:
	nN = nH
	goto hW
hN:
	nP = 3
	goto hO
hl:
	tS = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = tS | 2048
	goto hm
hn:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	tX = Fn5521(m, c+96, c+92, l, n, e, ci, ci)
	a = m.M
	b = m.StepsLeft
	bu = cu
	bv = tX + ch
	bw = bk
	bx = bs
	by = bj
	goto d
ho:
	tU = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	nT = cu + 12
	e3 = tU
	goto hp
hq:
	tV = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = tV | 2048
	goto hr
ha:
	hG = h
	goto hb
k:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cv + 1
	ud = 0
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(ud)
	n2 = base.B2i32(bz == -2146566144)
	if bk != 0 {
		goto ii
	}
	hO = n2
ij:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(hO)
	ue = 112
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ue)
	if ch < 1 {
		goto ik
	}
	uf = hO | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(uf)
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	n4 = n3 - bD
	if n4 == 0 {
		goto il
	}
	base.MemoryCopy(m, d+36, bD, n4)
il:
	if bz != -2146566144 {
		goto N
	}
	if bk != 0 {
		goto N
	}
	fe = 0
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fe == 32 {
		goto N
	}
	n5 = c + 96 + fe
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
	uh = ug ^ -1
	*(*uint8)(unsafe.Add(a, uint32(n5))) = uint8(uh)
	fe = fe + 1
	goto im
aX:
	if bs == base.B2i32(bz == -2146566144) {
		goto in
	}
	nV = 111
io:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(nV)
	if k != 0 {
		goto a1
	}
	e4 = d + 1
	if bz != -2146566144 {
		goto a2
	}
	e5 = 0
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e5 == 32 {
		goto a2
	}
	nW = c + 96 + e5
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(nW))))
	t2 = t1 ^ -1
	*(*uint8)(unsafe.Add(a, uint32(nW))) = uint8(t2)
	e5 = e5 + 1
	goto ip
hc:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bA + 1
	tZ = 2
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(tZ)
	if q != 0 {
		goto hd
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cv = t0
	goto k
in:
	nV = 110
	goto io
a1:
	cS = eW
	cT = d + 33
	cU = 1
	cw = hG
	goto h
a2:
	uv = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(e4)+24)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(e4)+16)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(e4)+8)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e4))) = uy
	goto a1
iq:
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hK = e7 + 1 + t7
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hK
	n0 = 1114111
	hL = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[202]))
	if hL < n1 {
		goto ir
	}
	hM = hL
is:
	fa = hL
	hN = 10181840
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hM == fa {
		fb = hM
		goto iu
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if t8 < n0 {
		goto iv
	}
	fb = fa
iu:
	fc = n0
	fd = fb
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fd < 1 {
		goto ix
	}
	t9 = fc&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(hK+fd))) = uint8(t9)
	fc = int32(uint32(fc) >> 6)
	fd = fd + -1
	goto iw
he:
	hI = nZ
	goto hf
hi:
	e6 = e6 + 1
	hJ = hJ + 4
	goto hg
hk:
	t5 = *(*int32)(unsafe.Add(a, uint32(e7<<2)+uint32(_consts[210])))
	t6 = t5 | e8
	*(*uint8)(unsafe.Add(a, uint32(nY))) = uint8(t6)
	goto iq
iy:
	uc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cv = fb + 1 + uc
	goto k
ir:
	hM = n1
	goto is
iv:
	fa = fa + 1
	hN = hN + 4
	goto it
ix:
	ua = *(*int32)(unsafe.Add(a, uint32(fb<<2)+uint32(_consts[210])))
	ub = ua | fc
	*(*uint8)(unsafe.Add(a, uint32(hK))) = uint8(ub)
	goto iy
ii:
	hO = n2 | 4
	goto ij
a3:
	n6 = hP - f
	n7 = 8
	uj = n6<<(uint(n7)%32) | int32(uint32(n6&65280)>>(uint(n7)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(uj)
	hU = eW
	hV = hP
	hW = hG
	goto y
ik:
	ui = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hP = ui
	goto a3
N:
	uz = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(bD)+24)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(bD)+16)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(bD))) = uC
	hP = n3 + 32
	goto a3
cu:
	hQ = eX
	goto cv
b1:
	ob = 30
	goto b2
b4:
	ul = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = ul | 2048
	goto b5
b6:
	if od != 0 {
		goto iz
	}
	dB = r
	dC = s
	dD = h
	dE = h
	dF = o
	dG = o
	goto n
b7:
	if cR == 1 {
		dB = r
		dC = s
		dD = hT
		dE = b6
		dF = aj
		dG = hR
		goto n
	}
	um = int32(*(*uint8)(unsafe.Add(a, uint32(hS+-1))))
	un = *(*int32)(unsafe.Add(a, uint32(e)+160))
	dB = un
	dC = um
	dD = hT
	dE = b6
	dF = aj
	dG = hR
	goto n
iz:
	uo = *(*int32)(unsafe.Add(a, uint32(e)+160))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(hS+-1))))
	dB = uo | b6
	dC = up
	dD = h
	dE = h
	dF = o
	dG = o
	goto n
b8:
	of = b6
	goto b9
ca:
	og = ct
	goto cb
}
func Fn5694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	C := m.StepsLeft
	a := m.M
	var bf, dA, eZ, dB, cv, bg, l, f, d, b, bh, n, o, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, e0, dC, bE, D, p, j, h, bF, E, F, bG, bH, bI int32
	var bJ, bK, bL, dD, ac, cw, bM, dE, bN, q, g, e, c, bO, r, s int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, e1, dF, cb, G, t, k, i, cc, H, I int32
	var cd, ce, cf, cg, ch, ci, dG, cx int32
	var dH, dI, dJ, ad, e2, e3, u, e4, v, e5, dK, ae, e6, e7, w, e8 int64
	var x, e9, J, fa, fb, fc, fd, dL, fe, ff, fg, fh, dM, af, fi, fj int64
	var fk, fl, dN, ag, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int64
	var dO, ah, fy, fz, fA, fB, dP, ai, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, dQ, aj, fO, fP, fQ, fR, cy, ak, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, dR, dS, cz, dT, K, cj, dU, cA int64
	var dV, ck, dW, cB, cC, al, f4, f5, f6, f7, cD, am, f8, f9, ga, gb int64
	var L, gc, gd, ge, gf, gg, gh, gi, gj, cl, an, gk, gl, gm, gn, cE int64
	var ao, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, cF, ap, gB int64
	var gC, gD, gE, cG, aq, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int64
	var gQ, cH, ar, gR, gS, gT, gU, dX, cI, as, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, dY, cJ, dZ, d0, cK, d1, d2, cL, cM, at int64
	var g7, g8, g9, ha, cN, au, hb, hc, hd, he, Y, hf, hg, hh, hi, hj int64
	var hk, hl, hm, cm, av, hn, ho, hp, hq, cO, aw, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, cP, ax, hD, hE, hF, hG, cQ, ay, hH int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, cR, az, hT, hU, hV int64
	var hW, d3, aA, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, d4 int64
	var cS, d5, cT, d6, d7, d8, d9, cU, ea, eb, ec, ed, cV, ee, cn, ef int64
	var eg, cW, eh, ei, ej, cX, cY, aB, h9, ia, N, ib, O, ic, cZ, aC int64
	var id, ie, P, ig, Q, ih, Z, ii, ij, ik, il, im, in, io, ip, co int64
	var aD, iq, ir, is, it, c0, aE, iu, iv, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, iF, c1, aF, iG, iH, iI, iJ, c2, aG, iK, iL, iM, iN, iO int64
	var iP, iQ, iR, iS, iT, iU, iV, c3, aH, iW, iX, iY, iZ, ek, aI, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, el, em, en, aJ int64
	var jd, je, y, jf, z, jg, eo, aK, jh, ji, A, jj, B, jk, R, jl int64
	var jm, jn, jo, ep, jp, jq, jr, js, eq, aL, jt, ju, jv, jw, er, aM int64
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, es, aN, jJ, jK int64
	var jL, jM, et, aO, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int64
	var eu, aP, jZ, j0, j1, j2, c4, aQ, j3, j4, j5, j6, j7, j8, j9, ka int64
	var kb, kc, kd, ke, ev, ew, c5, ex, S, cp, ey, c6, ez, cq, eA, c7 int64
	var c8, aR, kf, kg, kh, ki, c9, aS, kj, kk, kl, km, T, kn, ko, kp int64
	var kq, kr, ks, kt, ku, cr, aT, kv, kw, kx, ky, da, aU, kz, kA, kB int64
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, db, aV, kL, kM, kN, kO, dc int64
	var aW, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, dd, aX, k1 int64
	var k2, k3, k4, eB, de, aY, k5, k6, k7, k8, k9, la, lb, lc, ld, le int64
	var lf, lg, eC, df, eD, eE, dg, eF, eG, dh, di, aZ, lh, li, lj, lk int64
	var dj, a0, ll, lm, ln, lo, aa, lp, lq, lr, ls, lt, lu, lv, lw, cs int64
	var a1, lx, ly, lz, lA, dk, a2, lB, lC, lD, lE, lF, lG, lH, lI, lJ int64
	var lK, lL, lM, dl, a3, lN, lO, lP, lQ, dm, a4, lR, lS, lT, lU, lV int64
	var lW, lX, lY, lZ, l3, l4, l5, dn, a5, l6, l7, l8, l9, eH, a6, ma int64
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, eI, do, eJ, dp, eK int64
	var eL, eM, eN, dq, eO, eP, eQ, eR, dr, eS, ct, eT, eU, ds, eV, eW int64
	var eX, dt, du, a7, mm, mn, U, mo, V, mp, dv, a8, mq, mr, W, ms int64
	var X, mt, ab, mu, mv, mw, mx, my, mz, mA, mB, cu, a9, mC, mD, mE int64
	var mF, dw, ba, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, dx int64
	var bb, mS, mT, mU, mV, dy, bc, mW, mX, mY, mZ, m0, m1, m2, m3, m4 int64
	var m5, m6, m7, dz, bd, m8, m9, na, nb, eY, be, nc, nd, ne, nf, ng int64
	var nh, ni, nj, nk, nl, nm, nn, no int64
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dA = bf + l2
	if 63 < uint32(dA) {
		if bf != 0 {
			dB = l0 + 32
			cv = 64 - bf
			if cv == 0 {
			} else {
				base.MemoryCopy(m, dB+bf, l1, cv)
			}
			dH = *(*int64)(unsafe.Add(a, uint32(l0)))
			dI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			dJ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			ad = dI ^ dJ
			bg = base.I32_wrap_i64(ad)
			l = 13
			f = 2040
			e2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(l)%32))&f)+uint32(_consts[220])))
			d = 255
			b = 3
			e3 = *(*int64)(unsafe.Add(a, uint32(bg&d<<(uint(b)%32))+uint32(_consts[221])))
			u = 32
			e4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			v = 48
			e5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			dK = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			ae = dH - (e2 ^ e3 ^ e4 ^ e5) ^ dK
			bh = base.I32_wrap_i64(ae)
			n = 21
			e6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(n)%32))&f)+uint32(_consts[222])))
			o = 5
			e7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(o)%32))&f)+uint32(_consts[223])))
			w = 40
			e8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			x = 56
			e9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			J = 5
			fa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(n)%32))&f)+uint32(_consts[222])))
			fb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(o)%32))&f)+uint32(_consts[223])))
			fc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			fd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			dL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			fe = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(l)%32))&f)+uint32(_consts[220])))
			ff = *(*int64)(unsafe.Add(a, uint32(bh&d<<(uint(b)%32))+uint32(_consts[221])))
			fg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			fh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			dM = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			af = (fa^fb^fc^fd+dL)*J - (fe ^ ff ^ fg ^ fh) ^ dM
			bi = base.I32_wrap_i64(af)
			fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[220])))
			fj = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[221])))
			fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			dN = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			ag = (e6^e7^e8^e9+ad)*J - (fi ^ fj ^ fk ^ fl) ^ dN
			bj = base.I32_wrap_i64(ag)
			fm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[222])))
			fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[223])))
			fo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			fp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			fq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[222])))
			fr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[223])))
			fs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			ft = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[220])))
			fv = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[221])))
			fw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			fx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			dO = *(*int64)(unsafe.Add(a, uint32(l0)+64))
			ah = (fq^fr^fs^ft+ae)*J - (fu ^ fv ^ fw ^ fx) ^ dO
			bk = base.I32_wrap_i64(ah)
			fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[220])))
			fz = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[221])))
			fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			dP = *(*int64)(unsafe.Add(a, uint32(l0)+72))
			ai = (fm^fn^fo^fp+af)*J - (fy ^ fz ^ fA ^ fB) ^ dP
			bl = base.I32_wrap_i64(ai)
			fC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[222])))
			fD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[223])))
			fE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			fF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			fG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[222])))
			fH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[223])))
			fI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			fJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			fK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[220])))
			fL = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[221])))
			fM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			fN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			dQ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			aj = (fG^fH^fI^fJ+ag)*J - (fK ^ fL ^ fM ^ fN) ^ dQ
			bm = base.I32_wrap_i64(aj)
			fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[220])))
			fP = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[221])))
			fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
			ak = (fC^fD^fE^fF+ah)*J - (fO ^ fP ^ fQ ^ fR) ^ cy
			bn = base.I32_wrap_i64(ak)
			fS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[222])))
			fT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[223])))
			fU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			fV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			fW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[222])))
			fX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[223])))
			fY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			fZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			f0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[220])))
			f1 = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[221])))
			f2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			f3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			dR = -6510615555426900571
			dS = dI - (cy ^ dR)
			cz = dS ^ dK
			dT = cz + dM
			K = -1
			cj = 19
			dU = dN - (dT ^ (cz^K)<<(uint(cj)%64))
			cA = dU ^ dO
			dV = cA + dP
			ck = 23
			dW = dQ - (dV ^ int64(uint64(cA^K)>>(uint(ck)%64)))
			cB = dW ^ cy
			cC = cB + dS
			al = (fW^fX^fY^fZ+ai)*J - (f0 ^ f1 ^ f2 ^ f3) ^ cC
			bo = base.I32_wrap_i64(al)
			f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[220])))
			f5 = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[221])))
			f6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			f7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cD = cz - (cC ^ (cB^K)<<(uint(cj)%64))
			am = (fS^fT^fU^fV+aj)*J - (f4 ^ f5 ^ f6 ^ f7) ^ cD
			bp = base.I32_wrap_i64(am)
			f8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[222])))
			f9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[223])))
			ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			L = 7
			gc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[222])))
			gd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[223])))
			ge = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			gf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			gg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[220])))
			gh = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[221])))
			gi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			gj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cl = cD ^ dT
			an = (gc^gd^ge^gf+ak)*L - (gg ^ gh ^ gi ^ gj) ^ cl
			bq = base.I32_wrap_i64(an)
			gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[220])))
			gl = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[221])))
			gm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			gn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cE = cl + dU
			ao = (f8^f9^ga^gb+al)*L - (gk ^ gl ^ gm ^ gn) ^ cE
			br = base.I32_wrap_i64(ao)
			gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[222])))
			gq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[223])))
			gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			gt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[222])))
			gu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[223])))
			gv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			gw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			gx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[220])))
			gy = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[221])))
			gz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			gA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cF = cA - (cE ^ int64(uint64(cl^K)>>(uint(ck)%64)))
			ap = (gt^gu^gv^gw+am)*L - (gx ^ gy ^ gz ^ gA) ^ cF
			bs = base.I32_wrap_i64(ap)
			gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[220])))
			gC = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[221])))
			gD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			gE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cG = cF ^ dV
			aq = (gp^gq^gr^gs+an)*L - (gB ^ gC ^ gD ^ gE) ^ cG
			bt = base.I32_wrap_i64(aq)
			gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[222])))
			gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[223])))
			gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			gJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[222])))
			gK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[223])))
			gL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			gM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			gN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[220])))
			gO = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[221])))
			gP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			gQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cH = cG + dW
			ar = (gJ^gK^gL^gM+ao)*L - (gN ^ gO ^ gP ^ gQ) ^ cH
			bu = base.I32_wrap_i64(ar)
			gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[220])))
			gS = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[221])))
			gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			gU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			dX = 81985529216486895
			cI = cB - (cH ^ dX)
			as = (gF^gG^gH^gI+ap)*L - (gR ^ gS ^ gT ^ gU) ^ cI
			bv = base.I32_wrap_i64(as)
			gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[222])))
			gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[223])))
			gX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			gZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[222])))
			g0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[223])))
			g1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			g2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			g3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[220])))
			g4 = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[221])))
			g5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			g6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			dY = cC - (cI ^ dR)
			cJ = dY ^ cD
			dZ = cJ + cl
			d0 = cE - (dZ ^ (cJ^K)<<(uint(cj)%64))
			cK = d0 ^ cF
			d1 = cK + cG
			d2 = cH - (d1 ^ int64(uint64(cK^K)>>(uint(ck)%64)))
			cL = d2 ^ cI
			cM = cL + dY
			at = (gZ^g0^g1^g2+aq)*L - (g3 ^ g4 ^ g5 ^ g6) ^ cM
			bw = base.I32_wrap_i64(at)
			g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[220])))
			g8 = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[221])))
			g9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cN = cJ - (cM ^ (cL^K)<<(uint(cj)%64))
			au = (gV^gW^gX^gY+ar)*L - (g7 ^ g8 ^ g9 ^ ha) ^ cN
			bx = base.I32_wrap_i64(au)
			hb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[222])))
			hc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[223])))
			hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			he = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			Y = 9
			hf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[222])))
			hg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[223])))
			hh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			hi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			hj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[220])))
			hk = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[221])))
			hl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			hm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cm = cN ^ dZ
			av = (hf^hg^hh^hi+as)*Y - (hj ^ hk ^ hl ^ hm) ^ cm
			by = base.I32_wrap_i64(av)
			hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[220])))
			ho = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[221])))
			hp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			hq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cO = cm + d0
			aw = (hb^hc^hd^he+at)*Y - (hn ^ ho ^ hp ^ hq) ^ cO
			bz = base.I32_wrap_i64(aw)
			hr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[222])))
			hs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[223])))
			ht = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			hu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			hv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[222])))
			hw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[223])))
			hx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			hy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			hz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[220])))
			hA = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[221])))
			hB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			hC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cP = cK - (cO ^ int64(uint64(cm^K)>>(uint(ck)%64)))
			ax = (hv^hw^hx^hy+au)*Y - (hz ^ hA ^ hB ^ hC) ^ cP
			bA = base.I32_wrap_i64(ax)
			hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[220])))
			hE = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[221])))
			hF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			hG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cQ = cP ^ d1
			ay = (hr^hs^ht^hu+av)*Y - (hD ^ hE ^ hF ^ hG) ^ cQ
			bB = base.I32_wrap_i64(ay)
			hH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[222])))
			hI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[223])))
			hJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			hK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			hL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[222])))
			hM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[223])))
			hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			hP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[220])))
			hQ = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[221])))
			hR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			hS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			cR = cQ + d2
			az = (hL^hM^hN^hO+aw)*Y - (hP ^ hQ ^ hR ^ hS) ^ cR
			bC = base.I32_wrap_i64(az)
			hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[220])))
			hU = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[221])))
			hV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			hW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			d3 = cL - (cR ^ dX)
			aA = (hH^hI^hJ^hK+ax)*Y - (hT ^ hU ^ hV ^ hW) ^ d3
			bD = base.I32_wrap_i64(aA)
			hX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[222])))
			hY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[223])))
			hZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			h0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			h1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[222])))
			h2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[223])))
			h3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[220])))
			h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[221])))
			h5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[220])))
			h6 = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[221])))
			h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[222])))
			h8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[223])))
			e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
			dC = e0 & 1
			d4 = cM
			cS = aA
			d5 = cN
			cT = (h1^h2^h3^h4+ay)*Y - (h5 ^ h6 ^ h7 ^ h8)
			d6 = cO
			d7 = cP
			d8 = cQ
			d9 = cR
			cU = d3
			ea = cm
			eb = hX ^ hY ^ hZ ^ h0 + az
			for {
				C--
				if C < 0 {
					C = base.StepsOut(m, C)
				}
				ec = eb * 9
				if dC&1 == 0 {
					break
				}
				ed = d4 - (cU ^ -6510615555426900571)
				cV = ed ^ d5
				ee = cV + ea
				cn = -1
				ef = 19
				eg = d6 - (ee ^ (cV^cn)<<(uint(ef)%64))
				cW = eg ^ d7
				eh = cW + d8
				ei = 23
				ej = d9 - (eh ^ int64(uint64(cW^cn)>>(uint(ei)%64)))
				cX = ej ^ cU
				cY = cX + ed
				aB = cY ^ cT
				bE = base.I32_wrap_i64(aB)
				D = 13
				p = 2040
				h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(D)%32))&p)+uint32(_consts[220])))
				j = 255
				h = 3
				ia = *(*int64)(unsafe.Add(a, uint32(bE&j<<(uint(h)%32))+uint32(_consts[221])))
				N = 32
				ib = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[222])))
				O = 48
				ic = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[223])))
				cZ = cV - (cY ^ (cX^cn)<<(uint(ef)%64))
				aC = ec - (h9 ^ ia ^ ib ^ ic) ^ cZ
				bF = base.I32_wrap_i64(aC)
				E = 21
				id = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&p)+uint32(_consts[222])))
				F = 5
				ie = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(F)%32))&p)+uint32(_consts[223])))
				P = 40
				ig = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[220])))
				Q = 56
				ih = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[221])))
				Z = 9
				ii = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(E)%32))&p)+uint32(_consts[222])))
				ij = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(F)%32))&p)+uint32(_consts[223])))
				ik = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[220])))
				il = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[221])))
				im = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(D)%32))&p)+uint32(_consts[220])))
				in = *(*int64)(unsafe.Add(a, uint32(bF&j<<(uint(h)%32))+uint32(_consts[221])))
				io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[222])))
				ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[223])))
				co = cZ ^ ee
				aD = (ii^ij^ik^il+cS)*Z - (im ^ in ^ io ^ ip) ^ co
				bG = base.I32_wrap_i64(aD)
				iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[220])))
				ir = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[221])))
				is = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[222])))
				it = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[223])))
				c0 = co + eg
				aE = (id^ie^ig^ih+aB)*Z - (iq ^ ir ^ is ^ it) ^ c0
				bH = base.I32_wrap_i64(aE)
				iu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[222])))
				iv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[223])))
				iw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[220])))
				ix = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[221])))
				iy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[222])))
				iz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[223])))
				iA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[220])))
				iB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[221])))
				iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[220])))
				iD = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[221])))
				iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[222])))
				iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[223])))
				c1 = cW - (c0 ^ int64(uint64(co^cn)>>(uint(ei)%64)))
				aF = (iy^iz^iA^iB+aC)*Z - (iC ^ iD ^ iE ^ iF) ^ c1
				bI = base.I32_wrap_i64(aF)
				iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[220])))
				iH = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[221])))
				iI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[222])))
				iJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[223])))
				c2 = c1 ^ eh
				aG = (iu^iv^iw^ix+aD)*Z - (iG ^ iH ^ iI ^ iJ) ^ c2
				bJ = base.I32_wrap_i64(aG)
				iK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[222])))
				iL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[223])))
				iM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[220])))
				iN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[221])))
				iO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[222])))
				iP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[223])))
				iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[220])))
				iR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[221])))
				iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[220])))
				iT = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[221])))
				iU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[222])))
				iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[223])))
				c3 = c2 + ej
				aH = (iO^iP^iQ^iR+aE)*Z - (iS ^ iT ^ iU ^ iV) ^ c3
				bK = base.I32_wrap_i64(aH)
				iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[220])))
				iX = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[221])))
				iY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[222])))
				iZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[223])))
				ek = cX - (c3 ^ 81985529216486895)
				aI = (iK^iL^iM^iN+aF)*Z - (iW ^ iX ^ iY ^ iZ) ^ ek
				bL = base.I32_wrap_i64(aI)
				i0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[222])))
				i1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[223])))
				i2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[220])))
				i3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[221])))
				i4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[222])))
				i5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[223])))
				i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[220])))
				i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[221])))
				i8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[220])))
				i9 = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[221])))
				ja = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[222])))
				jb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[223])))
				dC = 0
				d4 = cY
				cS = aI
				d5 = cZ
				cT = (i4^i5^i6^i7+aG)*Z - (i8 ^ i9 ^ ja ^ jb)
				d6 = c0
				d7 = c1
				d8 = c2
				d9 = c3
				cU = ek
				ea = co
				eb = i0 ^ i1 ^ i2 ^ i3 + aH
				continue
				break
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cT + dJ
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS - dL
			*(*int64)(unsafe.Add(a, uint32(l0))) = ec ^ dH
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
			dE = bM + 64
			if uint32(l2) < uint32(dE) {
				break
			}
			base.MemoryCopy(m, cw, l1+bM, int32(64))
			el = *(*int64)(unsafe.Add(a, uint32(l0)))
			em = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			en = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			aJ = em ^ en
			bN = base.I32_wrap_i64(aJ)
			q = 13
			g = 2040
			jd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(q)%32))&g)+uint32(_consts[220])))
			e = 255
			c = 3
			je = *(*int64)(unsafe.Add(a, uint32(bN&e<<(uint(c)%32))+uint32(_consts[221])))
			y = 32
			jf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			z = 48
			jg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			eo = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			aK = el - (jd ^ je ^ jf ^ jg) ^ eo
			bO = base.I32_wrap_i64(aK)
			r = 21
			jh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[222])))
			s = 5
			ji = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[223])))
			A = 40
			jj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			B = 56
			jk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			R = 5
			jl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(r)%32))&g)+uint32(_consts[222])))
			jm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(s)%32))&g)+uint32(_consts[223])))
			jn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			jo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			ep = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			jp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[220])))
			jq = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[221])))
			jr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			js = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			eq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			aL = (jl^jm^jn^jo+ep)*R - (jp ^ jq ^ jr ^ js) ^ eq
			bP = base.I32_wrap_i64(aL)
			jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[220])))
			ju = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[221])))
			jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			er = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			aM = (jh^ji^jj^jk+aJ)*R - (jt ^ ju ^ jv ^ jw) ^ er
			bQ = base.I32_wrap_i64(aM)
			jx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[222])))
			jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[223])))
			jz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			jB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[222])))
			jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[223])))
			jD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			jE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			jF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[220])))
			jG = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[221])))
			jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			jI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			es = *(*int64)(unsafe.Add(a, uint32(l0)+64))
			aN = (jB^jC^jD^jE+aK)*R - (jF ^ jG ^ jH ^ jI) ^ es
			bR = base.I32_wrap_i64(aN)
			jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[220])))
			jK = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[221])))
			jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			et = *(*int64)(unsafe.Add(a, uint32(l0)+72))
			aO = (jx^jy^jz^jA+aL)*R - (jJ ^ jK ^ jL ^ jM) ^ et
			bS = base.I32_wrap_i64(aO)
			jN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[222])))
			jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[223])))
			jP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			jR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[222])))
			jS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[223])))
			jT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			jU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			jV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[220])))
			jW = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[221])))
			jX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			jY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			eu = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			aP = (jR^jS^jT^jU+aM)*R - (jV ^ jW ^ jX ^ jY) ^ eu
			bT = base.I32_wrap_i64(aP)
			jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[220])))
			j0 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[221])))
			j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			c4 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
			aQ = (jN^jO^jP^jQ+aN)*R - (jZ ^ j0 ^ j1 ^ j2) ^ c4
			bU = base.I32_wrap_i64(aQ)
			j3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[222])))
			j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[223])))
			j5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			j7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[222])))
			j8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[223])))
			j9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			ka = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			kb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[220])))
			kc = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[221])))
			kd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			ke = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			ev = -6510615555426900571
			ew = em - (c4 ^ ev)
			c5 = ew ^ eo
			ex = c5 + eq
			S = -1
			cp = 19
			ey = er - (ex ^ (c5^S)<<(uint(cp)%64))
			c6 = ey ^ es
			ez = c6 + et
			cq = 23
			eA = eu - (ez ^ int64(uint64(c6^S)>>(uint(cq)%64)))
			c7 = eA ^ c4
			c8 = c7 + ew
			aR = (j7^j8^j9^ka+aO)*R - (kb ^ kc ^ kd ^ ke) ^ c8
			bV = base.I32_wrap_i64(aR)
			kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[220])))
			kg = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[221])))
			kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			c9 = c5 - (c8 ^ (c7^S)<<(uint(cp)%64))
			aS = (j3^j4^j5^j6+aP)*R - (kf ^ kg ^ kh ^ ki) ^ c9
			bW = base.I32_wrap_i64(aS)
			kj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[222])))
			kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[223])))
			kl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			T = 7
			kn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[222])))
			ko = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[223])))
			kp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			kq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			kr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[220])))
			ks = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[221])))
			kt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			ku = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			cr = c9 ^ ex
			aT = (kn^ko^kp^kq+aQ)*T - (kr ^ ks ^ kt ^ ku) ^ cr
			bX = base.I32_wrap_i64(aT)
			kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[220])))
			kw = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[221])))
			kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			da = cr + ey
			aU = (kj^kk^kl^km+aR)*T - (kv ^ kw ^ kx ^ ky) ^ da
			bY = base.I32_wrap_i64(aU)
			kz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[222])))
			kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[223])))
			kB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			kD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[222])))
			kE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[223])))
			kF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			kG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			kH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[220])))
			kI = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[221])))
			kJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			kK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			db = c6 - (da ^ int64(uint64(cr^S)>>(uint(cq)%64)))
			aV = (kD^kE^kF^kG+aS)*T - (kH ^ kI ^ kJ ^ kK) ^ db
			bZ = base.I32_wrap_i64(aV)
			kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[220])))
			kM = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[221])))
			kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			dc = db ^ ez
			aW = (kz^kA^kB^kC+aT)*T - (kL ^ kM ^ kN ^ kO) ^ dc
			b0 = base.I32_wrap_i64(aW)
			kP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[222])))
			kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[223])))
			kR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			kT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[222])))
			kU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[223])))
			kV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			kW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			kX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[220])))
			kY = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[221])))
			kZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			k0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			dd = dc + eA
			aX = (kT^kU^kV^kW+aU)*T - (kX ^ kY ^ kZ ^ k0) ^ dd
			b1 = base.I32_wrap_i64(aX)
			k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[220])))
			k2 = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[221])))
			k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			eB = 81985529216486895
			de = c7 - (dd ^ eB)
			aY = (kP^kQ^kR^kS+aV)*T - (k1 ^ k2 ^ k3 ^ k4) ^ de
			b2 = base.I32_wrap_i64(aY)
			k5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[222])))
			k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[223])))
			k7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			k9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[222])))
			la = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[223])))
			lb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			lc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			ld = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[220])))
			le = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[221])))
			lf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			lg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			eC = c8 - (de ^ ev)
			df = eC ^ c9
			eD = df + cr
			eE = da - (eD ^ (df^S)<<(uint(cp)%64))
			dg = eE ^ db
			eF = dg + dc
			eG = dd - (eF ^ int64(uint64(dg^S)>>(uint(cq)%64)))
			dh = eG ^ de
			di = dh + eC
			aZ = (k9^la^lb^lc+aW)*T - (ld ^ le ^ lf ^ lg) ^ di
			b3 = base.I32_wrap_i64(aZ)
			lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[220])))
			li = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[221])))
			lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			dj = df - (di ^ (dh^S)<<(uint(cp)%64))
			a0 = (k5^k6^k7^k8+aX)*T - (lh ^ li ^ lj ^ lk) ^ dj
			b4 = base.I32_wrap_i64(a0)
			ll = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[222])))
			lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[223])))
			ln = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			aa = 9
			lp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[222])))
			lq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[223])))
			lr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			ls = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			lt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[220])))
			lu = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[221])))
			lv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			lw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			cs = dj ^ eD
			a1 = (lp^lq^lr^ls+aY)*aa - (lt ^ lu ^ lv ^ lw) ^ cs
			b5 = base.I32_wrap_i64(a1)
			lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[220])))
			ly = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[221])))
			lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			dk = cs + eE
			a2 = (ll^lm^ln^lo+aZ)*aa - (lx ^ ly ^ lz ^ lA) ^ dk
			b6 = base.I32_wrap_i64(a2)
			lB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[222])))
			lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[223])))
			lD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			lF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[222])))
			lG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[223])))
			lH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			lI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			lJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[220])))
			lK = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[221])))
			lL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			lM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			dl = dg - (dk ^ int64(uint64(cs^S)>>(uint(cq)%64)))
			a3 = (lF^lG^lH^lI+a0)*aa - (lJ ^ lK ^ lL ^ lM) ^ dl
			b7 = base.I32_wrap_i64(a3)
			lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[220])))
			lO = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[221])))
			lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			dm = dl ^ eF
			a4 = (lB^lC^lD^lE+a1)*aa - (lN ^ lO ^ lP ^ lQ) ^ dm
			b8 = base.I32_wrap_i64(a4)
			lR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[222])))
			lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[223])))
			lT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			lV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[222])))
			lW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[223])))
			lX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			lY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			lZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[220])))
			l3 = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[221])))
			l4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			l5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			dn = dm + eG
			a5 = (lV^lW^lX^lY+a2)*aa - (lZ ^ l3 ^ l4 ^ l5) ^ dn
			b9 = base.I32_wrap_i64(a5)
			l6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[220])))
			l7 = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[221])))
			l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			l9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			eH = dh - (dn ^ eB)
			a6 = (lR^lS^lT^lU+a3)*aa - (l6 ^ l7 ^ l8 ^ l9) ^ eH
			ca = base.I32_wrap_i64(a6)
			ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[222])))
			mb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[223])))
			mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			md = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			me = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[222])))
			mf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[223])))
			mg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[220])))
			mh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[221])))
			mi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[220])))
			mj = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[221])))
			mk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[222])))
			ml = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[223])))
			e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
			dF = e1 & 1
			eI = di
			do = a6
			eJ = dj
			dp = (me^mf^mg^mh+a4)*aa - (mi ^ mj ^ mk ^ ml)
			eK = dk
			eL = dl
			eM = dm
			eN = dn
			dq = eH
			eO = cs
			eP = ma ^ mb ^ mc ^ md + a5
			for {
				C--
				if C < 0 {
					C = base.StepsOut(m, C)
				}
				eQ = eP * 9
				if dF&1 == 0 {
					break
				}
				eR = eI - (dq ^ -6510615555426900571)
				dr = eR ^ eJ
				eS = dr + eO
				ct = -1
				eT = 19
				eU = eK - (eS ^ (dr^ct)<<(uint(eT)%64))
				ds = eU ^ eL
				eV = ds + eM
				eW = 23
				eX = eN - (eV ^ int64(uint64(ds^ct)>>(uint(eW)%64)))
				dt = eX ^ dq
				du = dt + eR
				a7 = du ^ dp
				cb = base.I32_wrap_i64(a7)
				G = 13
				t = 2040
				mm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(G)%32))&t)+uint32(_consts[220])))
				k = 255
				i = 3
				mn = *(*int64)(unsafe.Add(a, uint32(cb&k<<(uint(i)%32))+uint32(_consts[221])))
				U = 32
				mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[222])))
				V = 48
				mp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[223])))
				dv = dr - (du ^ (dt^ct)<<(uint(eT)%64))
				a8 = eQ - (mm ^ mn ^ mo ^ mp) ^ dv
				cc = base.I32_wrap_i64(a8)
				H = 21
				mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[222])))
				I = 5
				mr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[223])))
				W = 40
				ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[220])))
				X = 56
				mt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[221])))
				ab = 9
				mu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(H)%32))&t)+uint32(_consts[222])))
				mv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(I)%32))&t)+uint32(_consts[223])))
				mw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[220])))
				mx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[221])))
				my = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[220])))
				mz = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[221])))
				mA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[222])))
				mB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[223])))
				cu = dv ^ eS
				a9 = (mu^mv^mw^mx+do)*ab - (my ^ mz ^ mA ^ mB) ^ cu
				cd = base.I32_wrap_i64(a9)
				mC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[220])))
				mD = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[221])))
				mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[222])))
				mF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[223])))
				dw = cu + eU
				ba = (mq^mr^ms^mt+a7)*ab - (mC ^ mD ^ mE ^ mF) ^ dw
				ce = base.I32_wrap_i64(ba)
				mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[222])))
				mH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[223])))
				mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[220])))
				mJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[221])))
				mK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[222])))
				mL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[223])))
				mM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[220])))
				mN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[221])))
				mO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[220])))
				mP = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[221])))
				mQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[222])))
				mR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[223])))
				dx = ds - (dw ^ int64(uint64(cu^ct)>>(uint(eW)%64)))
				bb = (mK^mL^mM^mN+a8)*ab - (mO ^ mP ^ mQ ^ mR) ^ dx
				cf = base.I32_wrap_i64(bb)
				mS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[220])))
				mT = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[221])))
				mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[222])))
				mV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[223])))
				dy = dx ^ eV
				bc = (mG^mH^mI^mJ+a9)*ab - (mS ^ mT ^ mU ^ mV) ^ dy
				cg = base.I32_wrap_i64(bc)
				mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[222])))
				mX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[223])))
				mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[220])))
				mZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[221])))
				m0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[222])))
				m1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[223])))
				m2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[220])))
				m3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[221])))
				m4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[220])))
				m5 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[221])))
				m6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[222])))
				m7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[223])))
				dz = dy + eX
				bd = (m0^m1^m2^m3+ba)*ab - (m4 ^ m5 ^ m6 ^ m7) ^ dz
				ch = base.I32_wrap_i64(bd)
				m8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[220])))
				m9 = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[221])))
				na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[222])))
				nb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[223])))
				eY = dt - (dz ^ 81985529216486895)
				be = (mW^mX^mY^mZ+bb)*ab - (m8 ^ m9 ^ na ^ nb) ^ eY
				ci = base.I32_wrap_i64(be)
				nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[222])))
				nd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[223])))
				ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[220])))
				nf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[221])))
				ng = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[222])))
				nh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[223])))
				ni = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[220])))
				nj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[221])))
				nk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[220])))
				nl = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[221])))
				nm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[222])))
				nn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[223])))
				dF = 0
				eI = du
				do = be
				eJ = dv
				dp = (ng^nh^ni^nj+bc)*ab - (nk ^ nl ^ nm ^ nn)
				eK = dw
				eL = dx
				eM = dy
				eN = dz
				dq = eY
				eO = cu
				eP = nc ^ nd ^ ne ^ nf + bd
				continue
				break
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dp + en
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do - ep
			*(*int64)(unsafe.Add(a, uint32(l0))) = eQ ^ el
			no = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = no + 512
			bM = dE
			continue
			break
		}
		dG = 64 - ac
		if dG == 0 {
		} else {
			base.MemoryFill(m, cw+ac, int32(0), dG)
		}
		if ac == 0 {
			cx = ac
		} else {
			base.MemoryCopy(m, cw, l1+bM, ac)
			cx = ac
		}
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, l0+bf+32, l1, l2)
		}
		eZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		cx = eZ + l2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cx
	m.StepsLeft = C
	return
}
