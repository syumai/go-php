//go:build !arm64 && !amd64

package p7

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p1"
	"unsafe"
)

func Fn1016(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, oe, c, cY, hm, of, hn, cZ, og, oh, U, oi, c0, oj, ok, ho int32
	var ol, om, c1, on, oo, hp, op, oq, bH, bI, bJ, bK, or, os, hq, bh int32
	var ot, ou, ov, ow, ox, bL, oy, hr, oz, oA, bM, c2, hs, oB, c3, ht int32
	var hu, oC, hv, hw, oD, oE, aE, oF, oG, oH, hx, oI, hy, oJ, d, oK int32
	var g, oL, oM, hz, oN, z, P, oO, V, c4, hA, oP, hB, c5, hC, bN int32
	var bO, oQ, hD, oR, oS, hE, c6, hF, c7, bi, oT, hG, oU, bP, aF, c8 int32
	var hH, oV, c9, hI, oW, hJ, da, db, hK, hL, hM, dc, hN, hO, oX, dd int32
	var oY, de, df, dg, hP, hQ, hR, dh, hS, di, oZ, hT, o0, bj, o1, o2 int32
	var o3, o4, ag, o5, hU, o6, j, ah, o7, A, aO, dj, hV, o8, dk, hW int32
	var hX, o9, hY, hZ, pa, dl, pb, dm, dn, do, h0, h1, h2, dp, h3, dq int32
	var dr, h4, pc, h5, ds, h6, bQ, bR, pd, h7, pe, pf, h8, dt, h9, du int32
	var bk, pg, ph, aP, pi, dv, dw, ia, ib, ic, dx, id, ie, pj, ig, pk int32
	var bl, pl, pm, pn, po, pp, pq, pr, ps, ih, pt, bm, pu, pv, pw, px int32
	var aG, ii, py, pz, ij, pA, h, W, pB, as, dy, ik, pC, il, dz, im int32
	var bS, bT, pD, in, pE, pF, io, dA, ip, dB, bU, pG, dC, pH, pI, iq int32
	var pJ, pK, aQ, pL, pM, ir, pN, pO, p, aR, is, it, pP, dD, iu, iv int32
	var pQ, iw, ix, pR, dE, pS, dF, dG, dH, iy, iz, iA, dI, iB, dJ, pT int32
	var iC, pU, bn, pV, pW, iD, pX, pY, dK, dL, pZ, iE, dM, iF, bV, bW int32
	var p0, iG, p1, p2, iH, dN, iI, dO, bo, p3, p4, bX, p5, p6, p7, p8 int32
	var aS, p9, qa, iJ, qb, aH, iK, qc, qd, iL, qe, e, w, qf, s, qg int32
	var dP, iM, qh, iN, dQ, iO, bY, bZ, qi, iP, qj, qk, iQ, dR, iR, dS int32
	var b0, ql, dT, qm, qn, iS, qo, qp, aT, qq, qr, iT, aU, iU, iV, qs int32
	var dU, iW, iX, qt, iY, iZ, qu, dV, qv, dW, dX, dY, i0, i1, i2, dZ int32
	var i3, d0, qw, i4, qx, bp, qy, qz, qA, qB, qC, qD, q, aV, i5, i6 int32
	var qE, d1, i7, i8, qF, i9, ja, qG, d2, qH, d3, d4, d5, jb, jc, jd int32
	var d6, je, d7, qI, jf, qJ, bq, qK, qL, jg, qM, qN, d8, d9, qO, jh int32
	var ea, ji, b1, b2, qP, jj, qQ, qR, jk, eb, jl, ec, br, qS, qT, b3 int32
	var qU, qV, qW, qX, aW, qY, qZ, jm, q0, X, q1, f, q2, jn, q3, q4 int32
	var q5, jo, q6, at, Q, q7, Y, ed, jp, q8, jq, ee, jr, b4, b5, q9 int32
	var js, ra, rb, jt, ef, ju, eg, bs, jv, jw, jx, b6, jy, aI, eh, jz int32
	var rc, ei, jA, rd, jB, ej, ek, jC, jD, jE, el, jF, jG, re, em, rf int32
	var en, eo, ep, jH, jI, jJ, eq, jK, er, jL, rg, rh, ri, aX, rj, jM int32
	var rk, rl, jN, es, rm, b7, rn, ro, rp, rq, ai, rr, jO, rs, B, C int32
	var rt, R, aY, jP, jQ, ru, et, jR, jS, rv, jT, jU, rw, eu, rx, ev int32
	var ew, ex, jV, jW, jX, ey, jY, ez, eA, jZ, ry, j0, eB, j1, b8, b9 int32
	var rz, j2, rA, rB, j3, eC, j4, eD, ca, rC, eE, rD, j5, j6, j7, rE int32
	var eF, j8, rF, cb, rG, rH, rI, cc, rJ, j9, rK, rL, rM, Z, ka, rN int32
	var rO, eG, cd, kb, aa, eH, aj, rP, rQ, rR, kc, kd, D, ke, rS, eI int32
	var aJ, kf, rT, eJ, kg, kh, rU, ki, kj, rV, eK, rW, eL, eM, eN, kk int32
	var kl, km, eO, kn, eP, rX, au, eQ, ko, rY, eR, kp, rZ, kq, r0, r1 int32
	var kr, r2, aZ, r3, r4, r5, r6, r7, ks, r8, av, eS, kt, r9, eT, ku int32
	var sa, kv, sb, sc, kw, sd, se, o, sf, eU, eV, sg, kx, eW, eX, eY int32
	var ky, kz, kA, eZ, kB, e0, kC, sh, si, sj, ak, kD, sk, sl, e1, e2 int32
	var sm, kE, e3, kF, ce, cf, sn, kG, so, sp, kH, e4, kI, e5, bt, sq int32
	var sr, cg, ss, kJ, st, su, e6, sv, ch, sw, sx, sy, kK, sz, sA, sB int32
	var sC, sD, e7, ci, sE, sF, kL, sG, e8, sH, e9, sI, kM, fa, fb, sJ int32
	var aw, kN, sK, sL, kO, cj, fc, ax, al, kP, sM, sN, sO, kQ, kR, bu int32
	var kS, sP, kT, sQ, a0, sR, sS, sT, sU, sV, kU, sW, E, a1, kV, kW int32
	var sX, fd, kX, kY, sY, kZ, k0, sZ, fe, s0, ff, fg, fh, k1, k2, k3 int32
	var fi, k4, fj, k5, s1, s2, s3, am, k6, s4, s5, fk, fl, s6, k7, fm int32
	var k8, ck, cl, s7, k9, s8, s9, la, fn, lb, fo, bv, ta, tb, cm, tc int32
	var lc, td, te, fp, tf, cn, tg, th, ti, ld, tj, tk, tl, tm, tn, fq int32
	var co, to, tp, le, tq, a2, tr, fr, ts, lf, tt, bw, tu, tv, lg, tw int32
	var r, x, tx, t, ty, fs, lh, tz, li, ft, lj, cp, cq, tA, lk, tB int32
	var tC, ll, fu, lm, fv, cr, tD, fw, tE, ln, lo, lp, tF, fx, lq, tG int32
	var cs, tH, a3, lr, ls, tI, fy, lt, lu, tJ, lv, lw, tK, fz, tL, fA int32
	var fB, fC, lx, ly, lz, fD, lA, fE, tM, tN, ct, tO, lB, tP, tQ, tR int32
	var tS, tT, F, a4, lC, lD, tU, fF, lE, lF, tV, lG, lH, tW, fG, tX int32
	var fH, fI, fJ, lI, lJ, lK, fK, lL, fL, lM, tY, tZ, t0, an, lN, t1 int32
	var t2, fM, fN, t3, lO, fO, lP, cu, cv, t4, lQ, t5, t6, lR, fP, lS int32
	var fQ, bx, t7, t8, cw, t9, lT, ua, ub, fR, uc, cx, ud, ue, uf, lU int32
	var ug, uh, ui, uj, uk, cy, ul, lV, um, lW, un, a5, uo, fS, up, lX int32
	var uq, ab, ur, us, lY, ut, G, ac, uu, ay, fT, lZ, uv, l2, fU, l3 int32
	var cz, cA, uw, l4, ux, uy, l5, fV, l6, fW, cB, uz, fX, uA, l7, l8 int32
	var l9, uB, fY, ma, uC, cC, uD, uE, uF, H, a6, mb, mc, uG, fZ, md int32
	var me, uH, mf, mg, uI, f0, uJ, f1, f2, f3, mh, mi, mj, f4, mk, f5 int32
	var ml, uK, uL, uM, ao, mm, uN, uO, f6, f7, uP, mn, f8, mo, cD, cE int32
	var uQ, mp, uR, uS, mq, f9, mr, ga, by, uT, uU, cF, uV, ms, uW, uX int32
	var gb, uY, cG, uZ, u0, u1, mt, u2, u3, u4, u5, u6, cH, u7, mu, u8 int32
	var mv, u9, a7, va, gc, vb, mw, vc, aK, vd, mx, ve, S, ap, vf, I int32
	var a8, gd, my, vg, ge, mz, mA, vh, mB, mC, vi, gf, vj, gg, gh, gi int32
	var mD, mE, mF, gj, mG, gk, mH, vk, gl, mI, vl, mJ, gm, mK, cI, cJ int32
	var vm, mL, vn, vo, mM, gn, mN, gp, bz, vp, vq, cK, vr, gq, gr, mO int32
	var mP, mQ, gs, mR, mS, vs, vt, a9, vu, mT, vv, vw, gt, vx, cL, vy int32
	var vz, vA, vB, cM, vC, mU, vD, vE, vF, vG, vH, aL, k, i, l, vI int32
	var vJ, mV, vK, n, J, vL, T, ba, mW, mX, vM, gu, mY, mZ, vN, m0 int32
	var m1, vO, gv, vP, gw, gx, gy, m2, m3, m4, gz, m5, gA, gB, m6, vQ int32
	var m7, gC, m8, cN, cO, vR, m9, vS, vT, na, gD, nb, gE, cP, vU, gF int32
	var vV, vW, nc, vX, vY, bb, vZ, v0, nd, v1, ne, v2, bA, v3, v4, v5 int32
	var v6, ad, nf, v7, v8, gG, cQ, ng, ae, gH, u, v9, wa, wb, nh, ni int32
	var K, nj, wc, gI, aM, nk, wd, gJ, nl, nm, we, nn, no, wf, gK, wg int32
	var gL, gM, gN, np, nq, nr, gO, ns, gP, wh, az, gQ, nt, wi, gR, nu int32
	var wj, nv, wk, wl, nw, wm, bc, wn, wo, wp, wq, wr, nx, ws, aA, gS int32
	var ny, wt, gT, nz, wu, nA, wv, ww, nB, wx, wy, aq, wz, gU, gV, wA int32
	var nC, gW, gX, gY, nD, nE, nF, gZ, nG, g0, wB, nH, wC, bB, wD, wE int32
	var wF, L, nI, wG, wH, g1, g2, wI, nJ, g3, nK, cR, cS, wJ, nL, wK int32
	var wL, nM, g4, nN, g5, bC, wM, wN, cT, wO, wP, wQ, wR, g6, wS, wT int32
	var nO, g7, g8, wU, aB, nP, wV, wW, nQ, cU, g9, aC, v, nR, wX, wY int32
	var wZ, nS, nT, bD, nU, w0, nV, w1, bd, w2, w3, w4, w5, w6, nW, w7 int32
	var aD, be, nX, nY, w8, ha, nZ, w9, n0, xa, hb, xb, hc, hd, he, n1 int32
	var n2, n3, hf, n4, hg, xc, n5, xd, bE, xe, xf, xg, af, n6, xh, xi int32
	var hh, hi, xj, n7, hj, n8, cV, cW, xk, n9, xl, xm, oa, hk, ob, hl int32
	var bF, xn, xo, cX, xp, xq, xr, xs, bf, bg, xt, xu, oc, xv, bG, od int32
	var xw, y, N, O, ar int32
	var xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM int64
	var xN, xO, xP, xQ, xR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pw, pX, p7, qA, qM, qW, rL, sk, sA, s4, tk, tQ, t1, uh, uN, u3
	_, _, _, _, _, _ = vE, v5, wG, wQ, xh, xr
	aN = 0
	oe = m.G0
	c = oe - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(cY-4) <= 4294967292 {
		goto bJ
	}
	hn = l0 + 48
	cZ = 9
	og = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if og == 10 {
		goto bK
	}
	U = hn
bL:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if oi != 7 {
		goto bM
	}
	if cY == 1 {
		goto w
	}
	c0 = l0 - -64
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if oj == 4 {
		goto bN
	}
	ho = 2
	m.StepsLeft = b - 1
	ol = Fn2822(m, c0, c+28, ho)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	if ol != 0 {
		goto T
	}
	bH = ho
	bI = cZ
	bJ = c0
	bK = 0
F:
	m.StepsLeft = b - 1
	Fn2807(m, bI, bH, 0, bK, bJ)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	ar = c
j:
	m.G0 = ar + 48
	m.StepsLeft = b
	return
w:
	os = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hq = os & 256
	if hq == 0 {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	ot = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(ot) < 2 {
		goto G
	}
	m.StepsLeft = b - 1
	ou = Fn4449(m, bh)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(U))) = ou
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if ow&64 != 0 {
		goto G
	}
	ox = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ox - 1
G:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bL
	if 7 <= uint32(bL) {
		goto bO
	}
	if int32(1)<<(uint(bL)%32)&67 != 0 {
		goto bP
	}
	hr = 0
bQ:
	if hr != 0 {
		goto U
	}
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 < uint32(oz) {
		goto U
	}
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8483499, 0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	ar = c
	goto j
bJ:
	hm = 1
	m.StepsLeft = b - 1
	Fn2806(m, hm, 3)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of == 0 {
		bH = aN
		bI = hm
		bJ = aN
		bK = 0
		goto F
	}
a:
	m.StepsLeft = b
	return
bK:
	oh = *(*int32)(unsafe.Add(a, uint32(hn)))
	U = oh + 8
	goto bL
bM:
	bH = 1
	bI = cZ
	bJ = U
	bK = 6
	goto F
T:
	if cY != 3 {
		goto w
	}
	c1 = l0 + 80
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if on == 6 {
		goto bR
	}
	hp = 3
	m.StepsLeft = b - 1
	op = Fn2829(m, c1, c+24, hp)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	if op != 0 {
		goto w
	}
	bH = hp
	bI = cZ
	bJ = c1
	bK = 4
	goto F
bN:
	ok = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ok
	goto T
bR:
	oo = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = oo
	goto w
bO:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8483540, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	ar = c
	goto j
U:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bM == 0 {
		goto H
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if c2 == 0 {
		goto H
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	oB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hs)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(oB)>>(uint(hs)%32))&1 == 0 {
		goto V
	}
	if c2 == 1 {
		goto H
	}
	c3 = bM + 17
	ht = c2 - 1
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	oC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hu)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oC)>>(uint(hu)%32))&1 == 0 {
		goto V
	}
	hv = 1
	hw = ht - hv
	if hw != 0 {
		c3 = c3 + hv
		ht = hw
		goto bS
	}
H:
	oD = *(*int32)(unsafe.Add(a, _consts[2]))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+27)))
	if oE&2 != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	d = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if hq == 0 {
		goto bU
	}
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	oL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	switch oL {
	case 0:
		goto bV
	default:
	case 2:
		goto bW
	case 3:
		goto bX
	case 4:
		goto bY
	case 5:
		goto bZ
	case 6:
		goto b0
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if vJ&4 != 0 {
		goto I
	}
	mV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	vK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	n = mV
	J = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == mV+vK*24 {
		y = l1
		N = c
		O = J
		goto c
	}
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if vL == 0 {
		ad = J
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if T == 0 {
		ad = J
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if ba == 0 {
		ad = J
		goto e
	}
	mW = T + 16
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW))))
	vM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mX)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(vM)>>(uint(mX)%32))&1 == 0 {
		ad = J
		goto e
	}
	if ba != 1 {
		goto b2
	}
b3:
	vO = *(*int32)(unsafe.Add(a, _consts[3]))
	gv = *(*int32)(unsafe.Add(a, uint32(vO)+84))
	if T == gv {
		ad = J
		goto e
	}
	vP = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	if vP == ba {
		goto b4
	}
b5:
	gB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	vQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m7 = *(*int32)(unsafe.Add(a, uint32(gB+(m6|vQ)<<2)))
	if m7 == -1 {
		goto W
	}
	gC = m7 + gB
	m8 = *(*int32)(unsafe.Add(a, uint32(gC)+20))
	if m8 == T {
		gE = gC
		goto X
	}
	cN = gC
	cO = m8
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vR = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if base.B2i32(cO == 0)|base.B2i32(vR != m6) != 0 {
		goto Y
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	vS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if m9 != vS {
		goto Y
	}
	m.StepsLeft = b - 1
	vT = Fn6131(m, cO+16, T+16, m9)
	a = m.M
	b = m.StepsLeft
	if vT == 0 {
		gE = cN
		goto X
	}
Y:
	na = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if na == -1 {
		goto W
	}
	gD = na + gB
	nb = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	if nb != T {
		cN = gD
		cO = nb
		goto b6
	}
	gE = gD
X:
	cP = gE
b7:
	if cP != 0 {
		goto b8
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v1 == 10 {
		goto b9
	}
	m.StepsLeft = b - 1
	bA = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bA))) = 111669149698
	xP = *(*int64)(unsafe.Add(a, uint32(n)))
	v4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = v4
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = xP
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
ca:
	m.StepsLeft = b - 1
	v5 = Fn4455(m, d, T, n)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
cb:
	ad = J + 1
e:
	n = n + 24
	J = ad
	goto b1
bP:
	hr = base.B2i32(uint32(bL) <= 6)
	goto bQ
c:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	ar = N
	goto j
I:
	y = l1
	N = c
	O = 0
	goto c
o:
	od = 0
	m.StepsLeft = b - 1
	Fn4551(m, od, 8420733, od)
	a = m.M
	b = m.StepsLeft
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	y = l1
	N = c
	O = -1
	goto c
bX:
	nP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	wV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	wW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	nQ = 0
	cU = nQ
	g9 = wV
	aC = nQ
	v = wW
	nR = aN
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g9 == 0 {
		y = l1
		N = c
		O = aC
		goto c
	}
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if wX&4 != 0 {
		goto cd
	}
	wY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	wZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	nS = wZ
	nT = cU
	bD = wY
	nU = v + 24
ce:
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w0 == 0 {
		bG = aC
		goto x
	}
	if bD != 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	bd = Fn4355(m, nS)
	a = m.M
	b = m.StepsLeft
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	m.StepsLeft = b - 1
	Fn1015(m, c+32, nP, bd+16, w3)
	a = m.M
	b = m.StepsLeft
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if w5&64 != 0 {
		goto J
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	nW = w6 - 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nW
	if nW != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4610(m, bd)
	a = m.M
	b = m.StepsLeft
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
J:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if be == 0 {
		bf = aD
		bg = aC
		goto K
	}
	nX = aD + 16
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(nX))))
	w8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nY)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(w8)>>(uint(nY)%32))&1 == 0 {
		bf = aD
		bg = aC
		goto K
	}
	if be != 1 {
		goto cg
	}
ch:
	xa = *(*int32)(unsafe.Add(a, _consts[3]))
	hb = *(*int32)(unsafe.Add(a, uint32(xa)+84))
	if aD == hb {
		goto Z
	}
	xb = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	if xb == be {
		goto ci
	}
cj:
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if xc == 10 {
		goto ck
	}
	m.StepsLeft = b - 1
	bE = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bE))) = 111669149698
	xR = *(*int64)(unsafe.Add(a, uint32(v)))
	xf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(bE)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = xf
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = xR
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 778
	xg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = xg
cl:
	n6 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if n6 == 0 {
		goto cm
	}
	hh = n6
cn:
	hi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	xj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(hi+(xj|hh)<<2)))
	if n7 == -1 {
		goto aa
	}
	hj = n7 + hi
	n8 = *(*int32)(unsafe.Add(a, uint32(hj)+20))
	if n8 == af {
		hl = hj
		goto ab
	}
	cV = hj
	cW = n8
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xk = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	if base.B2i32(cW == 0)|base.B2i32(xk != hh) != 0 {
		goto ac
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	xl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if n9 != xl {
		goto ac
	}
	m.StepsLeft = b - 1
	xm = Fn6131(m, cW+16, af+16, n9)
	a = m.M
	b = m.StepsLeft
	if xm == 0 {
		hl = cV
		goto ab
	}
ac:
	oa = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if oa == -1 {
		goto aa
	}
	hk = oa + hi
	ob = *(*int32)(unsafe.Add(a, uint32(hk)+20))
	if ob != af {
		cV = hk
		cW = ob
		goto co
	}
	hl = hk
ab:
	bF = hl
cp:
	if bF != 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	xr = Fn4455(m, d, af, v)
	a = m.M
	b = m.StepsLeft
	xs = m.ExcPending
	if xs != 0 {
		goto a
	}
cr:
	bf = af
	bg = aC + 1
K:
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if xt == 0 {
		bG = bg
		goto x
	}
	xu = *(*int32)(unsafe.Add(a, uint32(bf)))
	oc = xu - 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oc
	if oc != 0 {
		bG = bg
		goto x
	}
	m.StepsLeft = b - 1
	Fn4610(m, bf)
	a = m.M
	b = m.StepsLeft
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	bG = bg
x:
	cU = nT
	g9 = g9 - 1
	aC = bG
	v = nU
	nR = bD
	goto cc
bY:
	nf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	v8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gG = 0
	cQ = gG
	ng = gG
	ae = gG
	gH = v7
	u = v8
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gH == 0 {
		y = l1
		N = c
		O = ae
		goto c
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if v9&4 != 0 {
		goto ct
	}
	wa = *(*int32)(unsafe.Add(a, uint32(u)+20))
	wb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	nh = wb
	ni = cQ
	K = wa
	nj = u + 24
cu:
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if wc == 0 {
		aB = ae
		goto m
	}
	if K != 0 {
		goto cv
	}
	m.StepsLeft = b - 1
	bc = Fn4355(m, nh)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	wo = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	m.StepsLeft = b - 1
	Fn1015(m, c+32, nf, bc+16, wo)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	if wq&64 != 0 {
		goto ad
	}
	wr = *(*int32)(unsafe.Add(a, uint32(bc)))
	nx = wr - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nx
	if nx != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4610(m, bc)
	a = m.M
	b = m.StepsLeft
	ws = m.ExcPending
	if ws != 0 {
		goto a
	}
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if gS == 0 {
		goto L
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	wt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ny)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(wt)>>(uint(ny)%32))&1 == 0 {
		goto L
	}
	if gS == 1 {
		aq = aA
		goto s
	}
	gT = 0
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(aA+gT+17))))
	wu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nz)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wu)>>(uint(nz)%32))&1 == 0 {
		goto L
	}
	nA = gT + 1
	if gS-1 != nA {
		gT = nA
		goto cw
	}
	aq = aA
s:
	wz = *(*int32)(unsafe.Add(a, _consts[3]))
	gU = *(*int32)(unsafe.Add(a, uint32(wz)+84))
	if aq == gU {
		goto ae
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	wA = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	if gV == wA {
		goto cx
	}
cy:
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if wB == 10 {
		goto cz
	}
	m.StepsLeft = b - 1
	bB = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bB))) = 111669149698
	xQ = *(*int64)(unsafe.Add(a, uint32(u)))
	wE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = wE
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = xQ
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 778
	wF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = wF
cA:
	nI = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if nI == 0 {
		goto cB
	}
	g1 = nI
cC:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	wI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nJ = *(*int32)(unsafe.Add(a, uint32(g2+(wI|g1)<<2)))
	if nJ == -1 {
		goto af
	}
	g3 = nJ + g2
	nK = *(*int32)(unsafe.Add(a, uint32(g3)+20))
	if nK == L {
		g5 = g3
		goto ag
	}
	cR = g3
	cS = nK
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	if base.B2i32(cS == 0)|base.B2i32(wJ != g1) != 0 {
		goto ah
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	wK = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if nL != wK {
		goto ah
	}
	m.StepsLeft = b - 1
	wL = Fn6131(m, cS+16, L+16, nL)
	a = m.M
	b = m.StepsLeft
	if wL == 0 {
		g5 = cR
		goto ag
	}
ah:
	nM = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if nM == -1 {
		goto af
	}
	g4 = nM + g2
	nN = *(*int32)(unsafe.Add(a, uint32(g4)+20))
	if nN != L {
		cR = g4
		cS = nN
		goto cD
	}
	g5 = g4
ag:
	bC = g5
cE:
	if bC != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	wQ = Fn4455(m, d, L, u)
	a = m.M
	b = m.StepsLeft
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
cG:
	g6 = ae + 1
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if wS == 0 {
		aB = g6
		goto m
	}
	wT = *(*int32)(unsafe.Add(a, uint32(L)))
	nO = wT - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = nO
	if nO != 0 {
		aB = g6
		goto m
	}
	g7 = L
	g8 = g6
ai:
	m.StepsLeft = b - 1
	Fn4610(m, g7)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	aB = g8
m:
	cQ = ni
	ng = K
	ae = aB
	gH = gH - 1
	u = nj
	goto cs
bU:
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	q2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if jn&65280 != 0 {
		goto cH
	}
cI:
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	switch q4 {
	case 0:
		goto cJ
	default:
	case 2:
		goto cK
	case 3:
		goto cL
	case 4:
		goto cM
	case 5:
		goto cN
	case 6:
		goto cO
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if rr&4 != 0 {
		goto t
	}
	jO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	rs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	B = jO
	C = 0
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == jO+rs*24 {
		k = l1
		i = c
		l = C
		goto b
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if rt == 0 {
		Z = C
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if R == 0 {
		Z = C
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aY == 0 {
		Z = C
		goto f
	}
	jP = R + 16
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	ru = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jQ)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(ru)>>(uint(jQ)%32))&1 == 0 {
		Z = C
		goto f
	}
	if aY != 1 {
		goto cQ
	}
cR:
	rw = *(*int32)(unsafe.Add(a, _consts[3]))
	eu = *(*int32)(unsafe.Add(a, uint32(rw)+84))
	if R == eu {
		Z = C
		goto f
	}
	rx = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	if rx == aY {
		goto cS
	}
cT:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ry = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(eA+(jZ|ry)<<2)))
	if j0 == -1 {
		goto aj
	}
	eB = j0 + eA
	j1 = *(*int32)(unsafe.Add(a, uint32(eB)+20))
	if j1 == R {
		eD = eB
		goto ak
	}
	b8 = eB
	b9 = j1
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if base.B2i32(b9 == 0)|base.B2i32(rz != jZ) != 0 {
		goto al
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	rA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if j2 != rA {
		goto al
	}
	m.StepsLeft = b - 1
	rB = Fn6131(m, b9+16, R+16, j2)
	a = m.M
	b = m.StepsLeft
	if rB == 0 {
		eD = b8
		goto ak
	}
al:
	j3 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if j3 == -1 {
		goto aj
	}
	eC = j3 + eA
	j4 = *(*int32)(unsafe.Add(a, uint32(eC)+20))
	if j4 != R {
		b8 = eC
		b9 = j4
		goto cU
	}
	eD = eC
ak:
	ca = eD
cV:
	if ca != 0 {
		goto cW
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if rH == 10 {
		goto cX
	}
	cc = B
cY:
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+9)))
	if rJ != 0 {
		goto cZ
	}
c0:
	m.StepsLeft = b - 1
	rL = Fn4455(m, d, R, cc)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
c1:
	Z = C + 1
f:
	B = B + 24
	C = Z
	goto cP
V:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8442750, 0)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	ar = c
	goto j
bT:
	m.StepsLeft = b - 1
	aE = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = oG
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8391962, c)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if hx&64 != 0 {
		ar = c
		goto j
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aE)))
	hy = oI - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hy
	if hy != 0 {
		ar = c
		goto j
	}
	if hx&128 != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	Fn4610(m, aE)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	ar = c
	goto j
c2:
	m.StepsLeft = b - 1
	Fn6156(m, aE)
	a = m.M
	b = m.StepsLeft
	ar = c
	goto j
bW:
	iK = 0
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if qc&4 != 0 {
		y = l1
		N = c
		O = iK
		goto c
	}
	qd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	qe = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e = iL
	w = iK
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == iL+qe*24 {
		y = l1
		N = c
		O = w
		goto c
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if qf == 0 {
		X = w
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == 0 {
		X = w
		goto g
	}
	qg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if qg == 0 {
		X = w
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(dP+(iM|qh)<<2)))
	if iN == -1 {
		goto am
	}
	dQ = iN + dP
	iO = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	if iO == s {
		dS = dQ
		goto an
	}
	bY = dQ
	bZ = iO
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qi = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	if base.B2i32(bZ == 0)|base.B2i32(qi != iM) != 0 {
		goto ao
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if iP != qj {
		goto ao
	}
	m.StepsLeft = b - 1
	qk = Fn6131(m, bZ+16, s+16, iP)
	a = m.M
	b = m.StepsLeft
	if qk == 0 {
		dS = bY
		goto an
	}
ao:
	iQ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if iQ == -1 {
		goto am
	}
	dR = iQ + dP
	iR = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	if iR != s {
		bY = dR
		bZ = iR
		goto c4
	}
	dS = dR
an:
	b0 = dS
c5:
	if b0 != 0 {
		goto c6
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aU == 0 {
		X = w
		goto g
	}
	iU = s + 16
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	qs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iV)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(qs)>>(uint(iV)%32))&1 == 0 {
		X = w
		goto g
	}
	if aU != 1 {
		goto c7
	}
c8:
	qu = *(*int32)(unsafe.Add(a, _consts[3]))
	dV = *(*int32)(unsafe.Add(a, uint32(qu)+84))
	if s == dV {
		goto y
	}
	qv = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	if qv == aU {
		goto c9
	}
da:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if qw == 10 {
		goto db
	}
	m.StepsLeft = b - 1
	bp = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bp))) = 111669149698
	xD = *(*int64)(unsafe.Add(a, uint32(e)))
	qz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = qz
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = xD
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
dc:
	m.StepsLeft = b - 1
	qA = Fn4455(m, d, s, e)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
dd:
	X = w + 1
g:
	e = e + 24
	w = X
	goto c3
bZ:
	ii = 0
	py = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if py&4 != 0 {
		y = l1
		N = c
		O = ii
		goto c
	}
	pz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ij = *(*int32)(unsafe.Add(a, uint32(g)+16))
	pA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = ij
	W = ii
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == ij+pA*24 {
		y = l1
		N = c
		O = W
		goto c
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if pB == 0 {
		aH = W
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if as == 0 {
		aH = W
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ik = *(*int32)(unsafe.Add(a, uint32(as)+8))
	pC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	il = *(*int32)(unsafe.Add(a, uint32(dy+(ik|pC)<<2)))
	if il == -1 {
		goto ap
	}
	dz = il + dy
	im = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	if im == as {
		dB = dz
		goto aq
	}
	bS = dz
	bT = im
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if base.B2i32(bT == 0)|base.B2i32(pD != ik) != 0 {
		goto ar
	}
	in = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	pE = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if in != pE {
		goto ar
	}
	m.StepsLeft = b - 1
	pF = Fn6131(m, bT+16, as+16, in)
	a = m.M
	b = m.StepsLeft
	if pF == 0 {
		dB = bS
		goto aq
	}
ar:
	io = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if io == -1 {
		goto ap
	}
	dA = io + dy
	ip = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	if ip != as {
		bS = dA
		bT = ip
		goto df
	}
	dB = dA
aq:
	bU = dB
dg:
	if bU == 0 {
		aH = W
		goto p
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+8)))
	if pG != 12 {
		goto as
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bU)))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+8)))
	if pH != 0 {
		goto as
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if pI == 10 {
		goto dh
	}
	m.StepsLeft = b - 1
	aQ = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 111669149698
	xA = *(*int64)(unsafe.Add(a, uint32(h)))
	pM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = pM
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = xA
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	ir = aQ
di:
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dC))) = ir
	aH = W + 1
p:
	h = h + 24
	W = aH
	goto de
bV:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o5&4 != 0 {
		goto I
	}
	hU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j = hU
	ah = 0
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == hU+o6*24 {
		y = l1
		N = c
		O = ah
		goto c
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if o7 == 0 {
		aG = ah
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if A == 0 {
		aG = ah
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aO == 0 {
		aG = ah
		goto q
	}
	dj = A + 16
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	o8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hV)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(o8)>>(uint(hV)%32))&1 == 0 {
		aG = ah
		goto q
	}
	if aO != 1 {
		goto dk
	}
dl:
	pa = *(*int32)(unsafe.Add(a, _consts[3]))
	dl = *(*int32)(unsafe.Add(a, uint32(pa)+84))
	if A == dl {
		goto at
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if pb == aO {
		goto dm
	}
dn:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(dr+(h4|pc)<<2)))
	if h5 == -1 {
		goto au
	}
	ds = h5 + dr
	h6 = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	if h6 == A {
		du = ds
		goto av
	}
	bQ = ds
	bR = h6
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if base.B2i32(bR == 0)|base.B2i32(pd != h4) != 0 {
		goto aw
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	pe = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if h7 != pe {
		goto aw
	}
	m.StepsLeft = b - 1
	pf = Fn6131(m, bR+16, A+16, h7)
	a = m.M
	b = m.StepsLeft
	if pf == 0 {
		du = bQ
		goto av
	}
aw:
	h8 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if h8 == -1 {
		goto au
	}
	dt = h8 + dr
	h9 = *(*int32)(unsafe.Add(a, uint32(dt)+20))
	if h9 != A {
		bQ = dt
		bR = h9
		goto do
	}
	du = dt
av:
	bk = du
dp:
	if bk != 0 {
		goto dq
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ps == 10 {
		goto dr
	}
	m.StepsLeft = b - 1
	bm = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bm))) = 111669149698
	xz = *(*int64)(unsafe.Add(a, uint32(j)))
	pv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bm)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = pv
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = xz
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
ds:
	m.StepsLeft = b - 1
	pw = Fn4455(m, d, A, j)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
dt:
	aG = ah + 1
q:
	j = j + 24
	ah = aG
	goto dj
b0:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if oM&4 != 0 {
		goto I
	}
	hz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	oN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	z = hz
	P = 0
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == hz+oN*24 {
		y = l1
		N = c
		O = P
		goto c
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if oO == 0 {
		ag = P
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V == 0 {
		ag = P
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(c4+(hA|oP)<<2)))
	if hB == -1 {
		goto ax
	}
	c5 = hB + c4
	hC = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if hC == V {
		c7 = c5
		goto ay
	}
	bN = c5
	bO = hC
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	if base.B2i32(bO == 0)|base.B2i32(oQ != hA) != 0 {
		goto az
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if hD != oR {
		goto az
	}
	m.StepsLeft = b - 1
	oS = Fn6131(m, bO+16, V+16, hD)
	a = m.M
	b = m.StepsLeft
	if oS == 0 {
		c7 = bN
		goto ay
	}
az:
	hE = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if hE == -1 {
		goto ax
	}
	c6 = hE + c4
	hF = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	if hF != V {
		bN = c6
		bO = hF
		goto dv
	}
	c7 = c6
ay:
	bi = c7
dw:
	if bi == 0 {
		ag = P
		goto k
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+8)))
	if oT == 12 {
		goto dx
	}
	bP = bi
dy:
	aF = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if aF == 0 {
		ag = P
		goto k
	}
	c8 = V + 16
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	oV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hH)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(oV)>>(uint(hH)%32))&1 == 0 {
		ag = P
		goto k
	}
	if aF == 1 {
		goto aA
	}
	c9 = 0
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c9+(V+17)))))
	oW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hI)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oW)>>(uint(hI)%32))&1 == 0 {
		ag = P
		goto k
	}
	hJ = c9 + 1
	if aF-1 != hJ {
		c9 = hJ
		goto dz
	}
	if aF != 7 {
		goto aA
	}
	da = c8
	db = 8522611
	hK = 7
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if hL == hM {
		goto dB
	}
	hO = hL - hM
dC:
	if hO == 0 {
		ag = P
		goto k
	}
aA:
	oX = *(*int32)(unsafe.Add(a, _consts[3]))
	dd = *(*int32)(unsafe.Add(a, uint32(oX)+84))
	if V == dd {
		goto aB
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if oY == aF {
		goto dD
	}
dE:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if oZ == 10 {
		goto dF
	}
	m.StepsLeft = b - 1
	bj = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = 111669149698
	xx = *(*int64)(unsafe.Add(a, uint32(z)))
	o2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = o2
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = xx
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
dG:
	m.StepsLeft = b - 1
	Fn4337(m, bP)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bP))) = o4
	ag = P + 1
k:
	z = z + 24
	P = ag
	goto du
aB:
	goto o
ax:
	bi = 0
	goto dw
dx:
	hG = *(*int32)(unsafe.Add(a, uint32(bi)))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+8)))
	if oU == 0 {
		ag = P
		goto k
	}
	bP = hG
	goto dy
dB:
	dc = 1
	hN = hK - dc
	if hN != 0 {
		da = da + dc
		db = db + dc
		hK = hN
		goto dA
	}
	hO = 0
	goto dC
dD:
	de = 0
	if aF == de {
		di = de
		goto aC
	}
	df = c8
	dg = dd + 16
	hP = aF
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if hQ == hR {
		goto dI
	}
	di = hQ - hR
aC:
	if di == 0 {
		goto aB
	}
	goto dE
dI:
	dh = 1
	hS = hP - dh
	if hS != 0 {
		df = df + dh
		dg = dg + dh
		hP = hS
		goto dH
	}
	di = de
	goto aC
dF:
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	o0 = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = o0 + 1
	goto dG
at:
	goto o
dk:
	dk = A + 17
	hW = aO - 1
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	o9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hX)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(o9)>>(uint(hX)%32))&1 == 0 {
		aG = ah
		goto q
	}
	hY = 1
	hZ = hW - hY
	if hZ != 0 {
		dk = dk + hY
		hW = hZ
		goto dJ
	}
	goto dl
dm:
	dm = 0
	if aO == dm {
		dq = dm
		goto aD
	}
	dn = dj
	do = dl + 16
	h0 = aO
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if h1 == h2 {
		goto dL
	}
	dq = h1 - h2
aD:
	if dq == 0 {
		goto at
	}
	goto dn
dL:
	dp = 1
	h3 = h0 - dp
	if h3 != 0 {
		dn = dn + dp
		do = do + dp
		h0 = h3
		goto dK
	}
	dq = dm
	goto aD
au:
	bk = 0
	goto dp
dq:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+8)))
	if pg == 12 {
		goto dM
	}
	aP = bk
dN:
	pi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if pi == 7 {
		goto dO
	}
dP:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if pj == 10 {
		goto dQ
	}
	m.StepsLeft = b - 1
	bl = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bl))) = 111669149698
	xy = *(*int64)(unsafe.Add(a, uint32(j)))
	pm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bl)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = pm
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = xy
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
dR:
	pn = *(*int32)(unsafe.Add(a, uint32(aP)))
	po = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = pp
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = po
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pn
	pq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(aP))) = pq
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	goto dt
dM:
	ph = *(*int32)(unsafe.Add(a, uint32(bk)))
	aP = ph
	goto dN
dO:
	dv = dj
	dw = 8522611
	ia = 7
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if ib == ic {
		goto dT
	}
	ie = ib - ic
dU:
	if ie == 0 {
		aG = ah
		goto q
	}
	goto dP
dT:
	dx = 1
	id = ia - dx
	if id != 0 {
		dv = dv + dx
		dw = dw + dx
		ia = id
		goto dS
	}
	ie = 0
	goto dU
dQ:
	ig = *(*int32)(unsafe.Add(a, uint32(j)))
	pk = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = pk + 1
	goto dR
dr:
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	pt = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = pt + 1
	goto ds
aE:
	goto o
ap:
	bU = 0
	goto dg
as:
	pN = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	Fn1015(m, c+32, pz, as+16, pN)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aR == 0 {
		aS = W
		goto M
	}
	is = p + 16
	it = int32(*(*uint8)(unsafe.Add(a, uint32(is))))
	pP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(it)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(pP)>>(uint(it)%32))&1 == 0 {
		aS = W
		goto M
	}
	if aR != 1 {
		goto dV
	}
dW:
	pR = *(*int32)(unsafe.Add(a, _consts[3]))
	dE = *(*int32)(unsafe.Add(a, uint32(pR)+84))
	if p == dE {
		goto aE
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	if pS == aR {
		goto dX
	}
dY:
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if pT == 10 {
		goto dZ
	}
	m.StepsLeft = b - 1
	bn = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bn))) = 111669149698
	xB = *(*int64)(unsafe.Add(a, uint32(h)))
	pW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bn)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = pW
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = xB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
d0:
	iD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iD == 0 {
		goto d1
	}
	dK = iD
d2:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	pZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(dL+(pZ|dK)<<2)))
	if iE == -1 {
		goto aF
	}
	dM = iE + dL
	iF = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if iF == p {
		dO = dM
		goto aG
	}
	bV = dM
	bW = iF
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if base.B2i32(bW == 0)|base.B2i32(p0 != dK) != 0 {
		goto aH
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	p1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if iG != p1 {
		goto aH
	}
	m.StepsLeft = b - 1
	p2 = Fn6131(m, bW+16, p+16, iG)
	a = m.M
	b = m.StepsLeft
	if p2 == 0 {
		dO = bV
		goto aG
	}
aH:
	iH = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if iH == -1 {
		goto aF
	}
	dN = iH + dL
	iI = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	if iI != p {
		bV = dN
		bW = iI
		goto d3
	}
	dO = dN
aG:
	bo = dO
d4:
	if bo != 0 {
		goto d5
	}
	m.StepsLeft = b - 1
	p7 = Fn4455(m, d, p, h)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
d6:
	aS = W + 1
M:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if p9 == 0 {
		aH = aS
		goto p
	}
	qa = *(*int32)(unsafe.Add(a, uint32(p)))
	iJ = qa - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = iJ
	if iJ != 0 {
		aH = aS
		goto p
	}
	m.StepsLeft = b - 1
	Fn4610(m, p)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	aH = aS
	goto p
dh:
	iq = *(*int32)(unsafe.Add(a, uint32(h)))
	pJ = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = pJ + 1
	pK = *(*int32)(unsafe.Add(a, uint32(h)))
	ir = pK
	goto di
dV:
	dD = p + 17
	iu = aR - 1
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	pQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iv)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pQ)>>(uint(iv)%32))&1 == 0 {
		aS = W
		goto M
	}
	iw = 1
	ix = iu - iw
	if ix != 0 {
		dD = dD + iw
		iu = ix
		goto d7
	}
	goto dW
dX:
	dF = 0
	if aR == dF {
		dJ = dF
		goto aI
	}
	dG = is
	dH = dE + 16
	iy = aR
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if iz == iA {
		goto d9
	}
	dJ = iz - iA
aI:
	if dJ == 0 {
		goto aE
	}
	goto dY
d9:
	dI = 1
	iB = iy - dI
	if iB != 0 {
		dG = dG + dI
		dH = dH + dI
		iy = iB
		goto d8
	}
	dJ = dF
	goto aI
dZ:
	iC = *(*int32)(unsafe.Add(a, uint32(h)))
	pU = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = pU + 1
	goto d0
d1:
	m.StepsLeft = b - 1
	pX = Fn4509(m, p)
	a = m.M
	b = m.StepsLeft
	pY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dK = pY
	goto d2
aF:
	bo = 0
	goto d4
d5:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if p3 == 12 {
		goto ea
	}
	bX = bo
eb:
	m.StepsLeft = b - 1
	Fn4337(m, bX)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bX))) = p6
	goto d6
ea:
	p4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	bX = p4
	goto eb
aJ:
	goto o
y:
	qC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn1015(m, c+32, qd, s+16, qC)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aV == 0 {
		aW = w
		goto N
	}
	i5 = q + 16
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	qE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i6)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(qE)>>(uint(i6)%32))&1 == 0 {
		aW = w
		goto N
	}
	if aV != 1 {
		goto ec
	}
ed:
	qG = *(*int32)(unsafe.Add(a, _consts[3]))
	d2 = *(*int32)(unsafe.Add(a, uint32(qG)+84))
	if q == d2 {
		goto aJ
	}
	qH = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if qH == aV {
		goto ee
	}
ef:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if qI == 10 {
		goto eg
	}
	m.StepsLeft = b - 1
	bq = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bq))) = 111669149698
	xE = *(*int64)(unsafe.Add(a, uint32(e)))
	qL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bq)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = qL
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = xE
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
eh:
	jg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if jg == 0 {
		goto ei
	}
	d8 = jg
ej:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(d9+(qO|d8)<<2)))
	if jh == -1 {
		goto aK
	}
	ea = jh + d9
	ji = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	if ji == q {
		ec = ea
		goto aL
	}
	b1 = ea
	b2 = ji
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	if base.B2i32(b2 == 0)|base.B2i32(qP != d8) != 0 {
		goto aM
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	qQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if jj != qQ {
		goto aM
	}
	m.StepsLeft = b - 1
	qR = Fn6131(m, b2+16, q+16, jj)
	a = m.M
	b = m.StepsLeft
	if qR == 0 {
		ec = b1
		goto aL
	}
aM:
	jk = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if jk == -1 {
		goto aK
	}
	eb = jk + d9
	jl = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	if jl != q {
		b1 = eb
		b2 = jl
		goto ek
	}
	ec = eb
aL:
	br = ec
el:
	if br != 0 {
		goto em
	}
	m.StepsLeft = b - 1
	qW = Fn4455(m, d, q, e)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
en:
	aW = w + 1
N:
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if qY == 0 {
		X = aW
		goto g
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(q)))
	jm = qZ - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = jm
	if jm != 0 {
		X = aW
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, q)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	X = aW
	goto g
am:
	b0 = 0
	goto c5
c6:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+8)))
	if ql != 12 {
		goto y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b0)))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+8)))
	if qm != 0 {
		goto y
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if qn == 10 {
		goto eo
	}
	m.StepsLeft = b - 1
	aT = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aT))) = 111669149698
	xC = *(*int64)(unsafe.Add(a, uint32(e)))
	qr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = qr
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = xC
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	iT = aT
ep:
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dT))) = iT
	goto dd
eo:
	iS = *(*int32)(unsafe.Add(a, uint32(e)))
	qo = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = qo + 1
	qp = *(*int32)(unsafe.Add(a, uint32(e)))
	iT = qp
	goto ep
c7:
	dU = s + 17
	iW = aU - 1
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	qt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iX)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qt)>>(uint(iX)%32))&1 == 0 {
		X = w
		goto g
	}
	iY = 1
	iZ = iW - iY
	if iZ != 0 {
		dU = dU + iY
		iW = iZ
		goto eq
	}
	goto c8
c9:
	dW = 0
	if aU == dW {
		d0 = dW
		goto aN
	}
	dX = iU
	dY = dV + 16
	i0 = aU
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if i1 == i2 {
		goto es
	}
	d0 = i1 - i2
aN:
	if d0 == 0 {
		goto y
	}
	goto da
es:
	dZ = 1
	i3 = i0 - dZ
	if i3 != 0 {
		dX = dX + dZ
		dY = dY + dZ
		i0 = i3
		goto er
	}
	d0 = dW
	goto aN
db:
	i4 = *(*int32)(unsafe.Add(a, uint32(e)))
	qx = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = qx + 1
	goto dc
ec:
	d1 = q + 17
	i7 = aV - 1
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	qF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i8)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qF)>>(uint(i8)%32))&1 == 0 {
		aW = w
		goto N
	}
	i9 = 1
	ja = i7 - i9
	if ja != 0 {
		d1 = d1 + i9
		i7 = ja
		goto et
	}
	goto ed
ee:
	d3 = 0
	if aV == d3 {
		d7 = d3
		goto aO
	}
	d4 = i5
	d5 = d2 + 16
	jb = aV
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if jc == jd {
		goto ev
	}
	d7 = jc - jd
aO:
	if d7 == 0 {
		goto aJ
	}
	goto ef
ev:
	d6 = 1
	je = jb - d6
	if je != 0 {
		d4 = d4 + d6
		d5 = d5 + d6
		jb = je
		goto eu
	}
	d7 = d3
	goto aO
eg:
	jf = *(*int32)(unsafe.Add(a, uint32(e)))
	qJ = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = qJ + 1
	goto eh
ei:
	m.StepsLeft = b - 1
	qM = Fn4509(m, q)
	a = m.M
	b = m.StepsLeft
	qN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d8 = qN
	goto ej
aK:
	br = 0
	goto el
em:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(br)+8)))
	if qS == 12 {
		goto ew
	}
	b3 = br
ex:
	m.StepsLeft = b - 1
	Fn4337(m, b3)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	qV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b3))) = qV
	goto en
ew:
	qT = *(*int32)(unsafe.Add(a, uint32(br)))
	b3 = qT
	goto ex
cH:
	q3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q3 + 1
	goto cI
b:
	m.StepsLeft = b - 1
	Fn4337(m, i+8)
	a = m.M
	b = m.StepsLeft
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	y = k
	N = i
	O = l
	goto c
t:
	k = l1
	i = c
	l = 0
	goto b
d:
	k = l1
	i = c
	l = -1
	goto b
cJ:
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if vd&4 != 0 {
		goto t
	}
	mx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ve = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = mx
	ap = 0
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == mx+ve*24 {
		k = l1
		i = c
		l = ap
		goto b
	}
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if vf == 0 {
		aL = ap
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if I == 0 {
		aL = ap
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if a8 == 0 {
		aL = ap
		goto n
	}
	gd = I + 16
	my = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	vg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(my)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(vg)>>(uint(my)%32))&1 == 0 {
		aL = ap
		goto n
	}
	if a8 != 1 {
		goto ez
	}
eA:
	vi = *(*int32)(unsafe.Add(a, _consts[3]))
	gf = *(*int32)(unsafe.Add(a, uint32(vi)+84))
	if gf != I {
		goto eB
	}
eC:
	mH = 0
	m.StepsLeft = b - 1
	Fn4551(m, mH, 8420733, mH)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	goto d
cN:
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ur&4 != 0 {
		goto t
	}
	us = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ut = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = lY
	ac = 0
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == lY+ut*24 {
		k = l1
		i = c
		l = ac
		goto b
	}
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if uu == 0 {
		aK = ac
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ay == 0 {
		aK = ac
		goto r
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lZ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	uv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l2 = *(*int32)(unsafe.Add(a, uint32(fT+(lZ|uv)<<2)))
	if l2 == -1 {
		goto aP
	}
	fU = l2 + fT
	l3 = *(*int32)(unsafe.Add(a, uint32(fU)+20))
	if l3 == ay {
		fW = fU
		goto aQ
	}
	cz = fU
	cA = l3
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uw = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	if base.B2i32(cA == 0)|base.B2i32(uw != lZ) != 0 {
		goto aR
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	ux = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if l4 != ux {
		goto aR
	}
	m.StepsLeft = b - 1
	uy = Fn6131(m, cA+16, ay+16, l4)
	a = m.M
	b = m.StepsLeft
	if uy == 0 {
		fW = cz
		goto aQ
	}
aR:
	l5 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	if l5 == -1 {
		goto aP
	}
	fV = l5 + fT
	l6 = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	if l6 != ay {
		cz = fV
		cA = l6
		goto eE
	}
	fW = fV
aQ:
	cB = fW
eF:
	if cB == 0 {
		aK = ac
		goto r
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+8)))
	if uz != 12 {
		goto aS
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cB)))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+8)))
	if uA != 0 {
		goto aS
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if l7&65280 == 0 {
		cC = G
		goto aT
	}
	if l7&255 == 10 {
		goto eG
	}
	fY = G
eH:
	ma = *(*int32)(unsafe.Add(a, uint32(fY)))
	uC = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = uC + 1
	cC = fY
aT:
	xL = *(*int64)(unsafe.Add(a, uint32(cC)))
	uD = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	*(*int32)(unsafe.Add(a, uint32(fX)+8)) = uD
	*(*int64)(unsafe.Add(a, uint32(fX))) = xL
	aK = ac + 1
r:
	G = G + 24
	ac = aK
	goto eD
cK:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if tu&4 != 0 {
		goto t
	}
	tv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	tw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = lg
	x = 0
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == lg+tw*24 {
		k = l1
		i = c
		l = x
		goto b
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if tx == 0 {
		ab = x
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if t == 0 {
		ab = x
		goto h
	}
	ty = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ty == 0 {
		ab = x
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	li = *(*int32)(unsafe.Add(a, uint32(fs+(lh|tz)<<2)))
	if li == -1 {
		goto aU
	}
	ft = li + fs
	lj = *(*int32)(unsafe.Add(a, uint32(ft)+20))
	if lj == t {
		fv = ft
		goto aV
	}
	cp = ft
	cq = lj
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tA = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if base.B2i32(cq == 0)|base.B2i32(tA != lh) != 0 {
		goto aW
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	tB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if lk != tB {
		goto aW
	}
	m.StepsLeft = b - 1
	tC = Fn6131(m, cq+16, t+16, lk)
	a = m.M
	b = m.StepsLeft
	if tC == 0 {
		fv = cp
		goto aV
	}
aW:
	ll = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if ll == -1 {
		goto aU
	}
	fu = ll + fs
	lm = *(*int32)(unsafe.Add(a, uint32(fu)+20))
	if lm != t {
		cp = fu
		cq = lm
		goto eJ
	}
	fv = fu
aV:
	cr = fv
eK:
	if cr != 0 {
		goto eL
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a3 == 0 {
		ab = x
		goto h
	}
	lr = t + 16
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(lr))))
	tI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ls)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(tI)>>(uint(ls)%32))&1 == 0 {
		ab = x
		goto h
	}
	if a3 != 1 {
		goto eM
	}
eN:
	tK = *(*int32)(unsafe.Add(a, _consts[3]))
	fz = *(*int32)(unsafe.Add(a, uint32(tK)+84))
	if t == fz {
		goto z
	}
	tL = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	if tL == a3 {
		goto eO
	}
eP:
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if tM == 10 {
		goto eQ
	}
	ct = r
eR:
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+9)))
	if tO != 0 {
		goto eS
	}
eT:
	m.StepsLeft = b - 1
	tQ = Fn4455(m, d, t, ct)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
eU:
	ab = x + 1
h:
	r = r + 24
	x = ab
	goto eI
cL:
	kN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	sK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	sL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kO = 0
	cj = kO
	fc = sK
	ax = kO
	al = sL
	kP = aN
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fc == 0 {
		k = l1
		i = c
		l = ax
		goto b
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if sM&4 != 0 {
		goto eW
	}
	sN = *(*int32)(unsafe.Add(a, uint32(al)+20))
	sO = *(*int32)(unsafe.Add(a, uint32(al)+16))
	kQ = sO
	kR = cj
	bu = sN
	kS = al + 24
eX:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if sP == 0 {
		bw = ax
		goto u
	}
	if bu != 0 {
		goto eY
	}
	m.StepsLeft = b - 1
	a0 = Fn4355(m, kQ)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	sS = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	m.StepsLeft = b - 1
	Fn1015(m, c+32, kN, a0+16, sS)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	if sU&64 != 0 {
		goto O
	}
	sV = *(*int32)(unsafe.Add(a, uint32(a0)))
	kU = sV - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kU
	if kU != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4610(m, a0)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
O:
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a1 == 0 {
		a2 = ax
		goto A
	}
	kV = E + 16
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	sX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kW)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(sX)>>(uint(kW)%32))&1 == 0 {
		a2 = ax
		goto A
	}
	if a1 != 1 {
		goto eZ
	}
e0:
	sZ = *(*int32)(unsafe.Add(a, _consts[3]))
	fe = *(*int32)(unsafe.Add(a, uint32(sZ)+84))
	if fe != E {
		goto e1
	}
e2:
	k5 = 0
	m.StepsLeft = b - 1
	Fn4551(m, k5, 8420733, k5)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	goto d
cM:
	ka = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eG = 0
	cd = eG
	kb = eG
	aa = eG
	eH = rN
	aj = rO
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eH == 0 {
		k = l1
		i = c
		l = aa
		goto b
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if rP&4 != 0 {
		goto e4
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	rR = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	kc = rR
	kd = cd
	D = rQ
	ke = aj + 24
e5:
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if rS == 0 {
		aw = aa
		goto l
	}
	if D != 0 {
		goto e6
	}
	m.StepsLeft = b - 1
	aZ = Fn4355(m, kc)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m.StepsLeft = b - 1
	Fn1015(m, c+32, ka, aZ+16, r4)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if r6&64 != 0 {
		goto aX
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ks = r7 - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ks
	if ks != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn4610(m, aZ)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
aX:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if eS == 0 {
		goto P
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	r9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kt)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(r9)>>(uint(kt)%32))&1 == 0 {
		goto P
	}
	if eS == 1 {
		o = av
		goto v
	}
	eT = 0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(eT+av+17))))
	sa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ku)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(sa)>>(uint(ku)%32))&1 == 0 {
		goto P
	}
	kv = eT + 1
	if eS-1 != kv {
		eT = kv
		goto e7
	}
	o = av
v:
	sf = *(*int32)(unsafe.Add(a, _consts[3]))
	eU = *(*int32)(unsafe.Add(a, uint32(sf)+84))
	if eU != o {
		goto e8
	}
e9:
	kC = 0
	m.StepsLeft = b - 1
	Fn4551(m, kC, 8420733, kC)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto d
cO:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if q5&4 != 0 {
		goto t
	}
	jo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = jo
	Q = 0
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == jo+q6*24 {
		k = l1
		i = c
		l = Q
		goto b
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if q7 == 0 {
		ai = Q
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if Y == 0 {
		ai = Q
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(ed+(jp|q8)<<2)))
	if jq == -1 {
		goto aY
	}
	ee = jq + ed
	jr = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	if jr == Y {
		eg = ee
		goto aZ
	}
	b4 = ee
	b5 = jr
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if base.B2i32(b5 == 0)|base.B2i32(q9 != jp) != 0 {
		goto a0
	}
	js = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ra = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if js != ra {
		goto a0
	}
	m.StepsLeft = b - 1
	rb = Fn6131(m, b5+16, Y+16, js)
	a = m.M
	b = m.StepsLeft
	if rb == 0 {
		eg = b4
		goto aZ
	}
a0:
	jt = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if jt == -1 {
		goto aY
	}
	ef = jt + ed
	ju = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	if ju != Y {
		b4 = ef
		b5 = ju
		goto fb
	}
	eg = ef
aZ:
	bs = eg
fc:
	if bs == 0 {
		ai = Q
		goto i
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if jv == 12 {
		goto fd
	}
	b6 = bs
	jy = jv
fe:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aI == 0 {
		ai = Q
		goto i
	}
	eh = Y + 16
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	rc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jz)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(rc)>>(uint(jz)%32))&1 == 0 {
		ai = Q
		goto i
	}
	if aI == 1 {
		goto a1
	}
	ei = 0
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(ei+(Y+17)))))
	rd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jA)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rd)>>(uint(jA)%32))&1 == 0 {
		ai = Q
		goto i
	}
	jB = ei + 1
	if aI-1 != jB {
		ei = jB
		goto ff
	}
	if aI != 7 {
		goto a1
	}
	ej = eh
	ek = 8522611
	jC = 7
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if jD == jE {
		goto fh
	}
	jG = jD - jE
fi:
	if jG == 0 {
		ai = Q
		goto i
	}
a1:
	re = *(*int32)(unsafe.Add(a, _consts[3]))
	em = *(*int32)(unsafe.Add(a, uint32(re)+84))
	if em != Y {
		goto fj
	}
fk:
	jL = 0
	m.StepsLeft = b - 1
	Fn4551(m, jL, 8420733, jL)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	goto d
i:
	at = at + 24
	Q = ai
	goto fa
aY:
	bs = 0
	goto fc
fd:
	jw = *(*int32)(unsafe.Add(a, uint32(bs)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+8)))
	if jx == 0 {
		ai = Q
		goto i
	}
	b6 = jw
	jy = jx
	goto fe
fh:
	el = 1
	jF = jC - el
	if jF != 0 {
		ej = ej + el
		ek = ek + el
		jC = jF
		goto fg
	}
	jG = 0
	goto fi
a2:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if rh == 10 {
		goto fl
	}
	aX = at
fm:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+9)))
	if rj != 0 {
		goto fn
	}
	jN = jy
fo:
	if jN&255 == 10 {
		goto fp
	}
	b7 = b6
fq:
	m.StepsLeft = b - 1
	Fn4338(m, b7)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	xF = *(*int64)(unsafe.Add(a, uint32(aX)))
	ro = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = ro
	*(*int64)(unsafe.Add(a, uint32(b7))) = xF
fr:
	rq = *(*int32)(unsafe.Add(a, _consts[4]))
	if rq != 0 {
		goto d
	}
	ai = Q + 1
	goto i
fj:
	rf = *(*int32)(unsafe.Add(a, uint32(em)+12))
	if aI != rf {
		goto a2
	}
	en = 0
	if aI == en {
		er = en
		goto a3
	}
	eo = eh
	ep = em + 16
	jH = aI
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if jI == jJ {
		goto ft
	}
	er = jI - jJ
a3:
	if er != 0 {
		goto a2
	}
	goto fk
ft:
	eq = 1
	jK = jH - eq
	if jK != 0 {
		eo = eo + eq
		ep = ep + eq
		jH = jK
		goto fs
	}
	er = en
	goto a3
fl:
	ri = *(*int32)(unsafe.Add(a, uint32(at)))
	aX = ri + 8
	goto fm
fu:
	m.StepsLeft = b - 1
	Fn2904(m, es, aX)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	goto fr
fn:
	jM = *(*int32)(unsafe.Add(a, uint32(aX)))
	rk = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = rk + 1
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+8)))
	jN = rl
	goto fo
fp:
	es = *(*int32)(unsafe.Add(a, uint32(b6)))
	rm = *(*int32)(unsafe.Add(a, uint32(es)+24))
	if rm != 0 {
		goto fu
	}
	b7 = es + 8
	goto fq
cQ:
	et = R + 17
	jR = aY - 1
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	rv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jS)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rv)>>(uint(jS)%32))&1 == 0 {
		Z = C
		goto f
	}
	jT = 1
	jU = jR - jT
	if jU != 0 {
		et = et + jT
		jR = jU
		goto fv
	}
	goto cR
cS:
	ev = 0
	if aY == ev {
		ez = ev
		goto a4
	}
	ew = jP
	ex = eu + 16
	jV = aY
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if jW == jX {
		goto fx
	}
	ez = jW - jX
a4:
	if ez == 0 {
		Z = C
		goto f
	}
	goto cT
fx:
	ey = 1
	jY = jV - ey
	if jY != 0 {
		ew = ew + ey
		ex = ex + ey
		jV = jY
		goto fw
	}
	ez = ev
	goto a4
aj:
	ca = 0
	goto cV
cW:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+8)))
	if rC != 12 {
		Z = C
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ca)))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+8)))
	if rD != 0 {
		Z = C
		goto f
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if j5&65280 == 0 {
		cb = B
		goto a5
	}
	if j5&255 == 10 {
		goto fy
	}
	eF = B
fz:
	j8 = *(*int32)(unsafe.Add(a, uint32(eF)))
	rF = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = rF + 1
	cb = eF
a5:
	xG = *(*int64)(unsafe.Add(a, uint32(cb)))
	rG = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = rG
	*(*int64)(unsafe.Add(a, uint32(eE))) = xG
	goto c1
fy:
	j6 = *(*int32)(unsafe.Add(a, uint32(B)))
	j7 = j6 + 8
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(j6)+17)))
	if rE == 0 {
		cb = j7
		goto a5
	}
	eF = j7
	goto fz
cX:
	rI = *(*int32)(unsafe.Add(a, uint32(B)))
	cc = rI + 8
	goto cY
cZ:
	j9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	rK = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = rK + 1
	goto c0
e4:
	kc = cd
	kd = cd + 1
	D = kb
	ke = aj + 16
	goto e5
l:
	cd = kd
	kb = D
	aa = aw
	eH = eH - 1
	aj = ke
	goto e3
Q:
	m.StepsLeft = b - 1
	Fn4610(m, fa)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	aw = fb
	goto l
fA:
	sd = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = sd + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	se = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = se
	goto v
e6:
	eI = D + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aJ == 0 {
		goto B
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	rT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kf)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(rT)>>(uint(kf)%32))&1 == 0 {
		goto B
	}
	if aJ != 1 {
		goto fB
	}
fC:
	rV = *(*int32)(unsafe.Add(a, _consts[3]))
	eK = *(*int32)(unsafe.Add(a, uint32(rV)+84))
	if D == eK {
		goto B
	}
	rW = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	if aJ != rW {
		goto a6
	}
	eL = 0
	if aJ == eL {
		eP = eL
		goto a7
	}
	eM = eI
	eN = eK + 16
	kk = aJ
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	if kl == km {
		goto fE
	}
	eP = kl - km
a7:
	if eP != 0 {
		goto a6
	}
B:
	m.StepsLeft = b - 1
	Fn1015(m, c+32, ka, eI, aJ)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if eQ == 0 {
		goto R
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	rY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ko)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(rY)>>(uint(ko)%32))&1 == 0 {
		goto R
	}
	if eQ == 1 {
		o = au
		goto v
	}
	eR = 0
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(eR+au+17))))
	rZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kp)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rZ)>>(uint(kp)%32))&1 == 0 {
		goto R
	}
	kq = eR + 1
	if eQ-1 != kq {
		eR = kq
		goto fF
	}
	o = au
	goto v
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if r2&64 == 0 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 6
	o = D
	goto v
fB:
	eJ = D + 17
	kg = aJ - 1
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	rU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kh)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rU)>>(uint(kh)%32))&1 == 0 {
		goto B
	}
	ki = 1
	kj = kg - ki
	if kj != 0 {
		eJ = eJ + ki
		kg = kj
		goto fG
	}
	goto fC
fE:
	eO = 1
	kn = kk - eO
	if kn != 0 {
		eM = eM + eO
		eN = eN + eO
		kk = kn
		goto fD
	}
	eP = eL
	goto a7
R:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if r0 == 0 {
		aw = aa
		goto l
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(au)))
	kr = r1 - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = kr
	if kr == 0 {
		fa = au
		fb = aa
		goto Q
	}
	aw = aa
	goto l
P:
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if sb == 0 {
		aw = aa
		goto l
	}
	sc = *(*int32)(unsafe.Add(a, uint32(av)))
	kw = sc - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = kw
	if kw == 0 {
		fa = av
		fb = aa
		goto Q
	}
	aw = aa
	goto l
a8:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if si == 10 {
		goto fH
	}
	ak = aj
fI:
	kD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if kD == 0 {
		goto fJ
	}
	e1 = kD
fK:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	sm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(e2+(sm|e1)<<2)))
	if kE == -1 {
		goto a9
	}
	e3 = kE + e2
	kF = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	if kF == o {
		e5 = e3
		goto ba
	}
	ce = e3
	cf = kF
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sn = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if base.B2i32(cf == 0)|base.B2i32(sn != e1) != 0 {
		goto bb
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	so = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kG != so {
		goto bb
	}
	m.StepsLeft = b - 1
	sp = Fn6131(m, cf+16, o+16, kG)
	a = m.M
	b = m.StepsLeft
	if sp == 0 {
		e5 = ce
		goto ba
	}
bb:
	kH = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if kH == -1 {
		goto a9
	}
	e4 = kH + e2
	kI = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	if kI != o {
		ce = e4
		cf = kI
		goto fL
	}
	e5 = e4
ba:
	bt = e5
fM:
	if bt != 0 {
		goto fN
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+9)))
	if sy != 0 {
		goto fO
	}
fP:
	m.StepsLeft = b - 1
	sA = Fn4455(m, d, o, ak)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
fQ:
	e8 = aa + 1
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if sH == 0 {
		aw = e8
		goto l
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sI = *(*int32)(unsafe.Add(a, uint32(e9)))
	kM = sI - 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = kM
	if kM != 0 {
		aw = e8
		goto l
	}
	fa = e9
	fb = e8
	goto Q
e8:
	eV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	sg = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	if eV != sg {
		goto a8
	}
	kx = 16
	eW = 0
	if eV == eW {
		e0 = eW
		goto bc
	}
	eX = o + kx
	eY = eU + kx
	ky = eV
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if kz == kA {
		goto fS
	}
	e0 = kz - kA
bc:
	if e0 != 0 {
		goto a8
	}
	goto e9
fS:
	eZ = 1
	kB = ky - eZ
	if kB != 0 {
		eX = eX + eZ
		eY = eY + eZ
		ky = kB
		goto fR
	}
	e0 = eW
	goto bc
fH:
	sj = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = sj + 8
	goto fI
bd:
	sD = *(*int32)(unsafe.Add(a, _consts[4]))
	if sD == 0 {
		goto fQ
	}
	e7 = -1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+4)))
	if sE&64 != 0 {
		k = l1
		i = c
		l = e7
		goto b
	}
	sF = *(*int32)(unsafe.Add(a, uint32(ci)))
	kL = sF - 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kL
	if kL != 0 {
		k = l1
		i = c
		l = e7
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, ci)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	k = l1
	i = c
	l = e7
	goto b
fT:
	m.StepsLeft = b - 1
	Fn2904(m, e6, ak)
	a = m.M
	b = m.StepsLeft
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	goto bd
fJ:
	m.StepsLeft = b - 1
	sk = Fn4509(m, o)
	a = m.M
	b = m.StepsLeft
	sl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e1 = sl
	goto fK
a9:
	bt = 0
	goto fM
fN:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+8)))
	if sq == 12 {
		goto fU
	}
	cg = bt
fV:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+9)))
	if ss != 0 {
		goto fW
	}
fX:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+8)))
	if su == 10 {
		goto fY
	}
	ch = cg
fZ:
	m.StepsLeft = b - 1
	Fn4338(m, ch)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	xH = *(*int64)(unsafe.Add(a, uint32(ak)))
	sx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = sx
	*(*int64)(unsafe.Add(a, uint32(ch))) = xH
	goto bd
fU:
	sr = *(*int32)(unsafe.Add(a, uint32(bt)))
	cg = sr
	goto fV
fW:
	kJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	st = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = st + 1
	goto fX
fY:
	e6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	sv = *(*int32)(unsafe.Add(a, uint32(e6)+24))
	if sv != 0 {
		goto fT
	}
	ch = e6 + 8
	goto fZ
fO:
	kK = *(*int32)(unsafe.Add(a, uint32(ak)))
	sz = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = sz + 1
	goto fP
eW:
	kQ = cj
	kR = cj + 1
	bu = kP
	kS = al + 16
	goto eX
u:
	cj = kR
	fc = fc - 1
	ax = bw
	al = kS
	kP = bu
	goto eV
eY:
	kT = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if kT == 0 {
		bw = ax
		goto u
	}
	m.StepsLeft = b - 1
	Fn1015(m, c+32, kN, bu+16, kT)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	goto O
A:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if tr == 0 {
		bw = a2
		goto u
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ts = *(*int32)(unsafe.Add(a, uint32(fr)))
	lf = ts - 1
	*(*int32)(unsafe.Add(a, uint32(fr))) = lf
	if lf != 0 {
		bw = a2
		goto u
	}
	m.StepsLeft = b - 1
	Fn4610(m, fr)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	bw = a2
	goto u
eZ:
	fd = E + 17
	kX = a1 - 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	sY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kY)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(sY)>>(uint(kY)%32))&1 == 0 {
		a2 = ax
		goto A
	}
	kZ = 1
	k0 = kX - kZ
	if k0 != 0 {
		fd = fd + kZ
		kX = k0
		goto f0
	}
	goto e0
be:
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if s2 == 10 {
		goto f1
	}
	am = al
f2:
	k6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if k6 == 0 {
		goto f3
	}
	fk = k6
f4:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(fl+(s6|fk)<<2)))
	if k7 == -1 {
		goto bf
	}
	fm = k7 + fl
	k8 = *(*int32)(unsafe.Add(a, uint32(fm)+20))
	if k8 == E {
		fo = fm
		goto bg
	}
	ck = fm
	cl = k8
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	if base.B2i32(cl == 0)|base.B2i32(s7 != fk) != 0 {
		goto bh
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	s8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if k9 != s8 {
		goto bh
	}
	m.StepsLeft = b - 1
	s9 = Fn6131(m, cl+16, E+16, k9)
	a = m.M
	b = m.StepsLeft
	if s9 == 0 {
		fo = ck
		goto bg
	}
bh:
	la = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if la == -1 {
		goto bf
	}
	fn = la + fl
	lb = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	if lb != E {
		ck = fn
		cl = lb
		goto f5
	}
	fo = fn
bg:
	bv = fo
f6:
	if bv != 0 {
		goto f7
	}
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(am)+9)))
	if ti != 0 {
		goto f8
	}
f9:
	m.StepsLeft = b - 1
	tk = Fn4455(m, d, E, am)
	a = m.M
	b = m.StepsLeft
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
ga:
	a2 = ax + 1
	goto A
e1:
	s0 = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if a1 != s0 {
		goto be
	}
	ff = 0
	if a1 == ff {
		fj = ff
		goto bi
	}
	fg = kV
	fh = fe + 16
	k1 = a1
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if k2 == k3 {
		goto gc
	}
	fj = k2 - k3
bi:
	if fj != 0 {
		goto be
	}
	goto e2
gc:
	fi = 1
	k4 = k1 - fi
	if k4 != 0 {
		fg = fg + fi
		fh = fh + fi
		k1 = k4
		goto gb
	}
	fj = ff
	goto bi
f1:
	s3 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = s3 + 8
	goto f2
bj:
	tn = *(*int32)(unsafe.Add(a, _consts[4]))
	if tn == 0 {
		goto ga
	}
	fq = -1
	co = *(*int32)(unsafe.Add(a, uint32(c)+32))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(co)+4)))
	if to&64 != 0 {
		k = l1
		i = c
		l = fq
		goto b
	}
	tp = *(*int32)(unsafe.Add(a, uint32(co)))
	le = tp - 1
	*(*int32)(unsafe.Add(a, uint32(co))) = le
	if le != 0 {
		k = l1
		i = c
		l = fq
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, co)
	a = m.M
	b = m.StepsLeft
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	k = l1
	i = c
	l = fq
	goto b
gd:
	m.StepsLeft = b - 1
	Fn2904(m, fp, am)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	goto bj
f3:
	m.StepsLeft = b - 1
	s4 = Fn4509(m, E)
	a = m.M
	b = m.StepsLeft
	s5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fk = s5
	goto f4
bf:
	bv = 0
	goto f6
f7:
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+8)))
	if ta == 12 {
		goto ge
	}
	cm = bv
gf:
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(am)+9)))
	if tc != 0 {
		goto gg
	}
gh:
	te = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+8)))
	if te == 10 {
		goto gi
	}
	cn = cm
gj:
	m.StepsLeft = b - 1
	Fn4338(m, cn)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	xI = *(*int64)(unsafe.Add(a, uint32(am)))
	th = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = th
	*(*int64)(unsafe.Add(a, uint32(cn))) = xI
	goto bj
ge:
	tb = *(*int32)(unsafe.Add(a, uint32(bv)))
	cm = tb
	goto gf
gg:
	lc = *(*int32)(unsafe.Add(a, uint32(am)))
	td = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = td + 1
	goto gh
gi:
	fp = *(*int32)(unsafe.Add(a, uint32(cm)))
	tf = *(*int32)(unsafe.Add(a, uint32(fp)+24))
	if tf != 0 {
		goto gd
	}
	cn = fp + 8
	goto gj
f8:
	ld = *(*int32)(unsafe.Add(a, uint32(am)))
	tj = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = tj + 1
	goto f9
z:
	tS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	Fn1015(m, c+32, tv, t+16, tS)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a4 == 0 {
		a5 = x
		goto C
	}
	lC = F + 16
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	tU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lD)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(tU)>>(uint(lD)%32))&1 == 0 {
		a5 = x
		goto C
	}
	if a4 != 1 {
		goto gk
	}
gl:
	tW = *(*int32)(unsafe.Add(a, _consts[3]))
	fG = *(*int32)(unsafe.Add(a, uint32(tW)+84))
	if fG != F {
		goto gm
	}
gn:
	lM = 0
	m.StepsLeft = b - 1
	Fn4551(m, lM, 8420733, lM)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	goto d
aU:
	cr = 0
	goto eK
eL:
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+8)))
	if tD != 12 {
		goto z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cr)))
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+8)))
	if tE != 0 {
		goto z
	}
	ln = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ln&65280 == 0 {
		cs = r
		goto bk
	}
	if ln&255 == 10 {
		goto gp
	}
	fx = r
gq:
	lq = *(*int32)(unsafe.Add(a, uint32(fx)))
	tG = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = tG + 1
	cs = fx
bk:
	xJ = *(*int64)(unsafe.Add(a, uint32(cs)))
	tH = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	*(*int32)(unsafe.Add(a, uint32(fw)+8)) = tH
	*(*int64)(unsafe.Add(a, uint32(fw))) = xJ
	goto eU
gp:
	lo = *(*int32)(unsafe.Add(a, uint32(r)))
	lp = lo + 8
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+17)))
	if tF == 0 {
		cs = lp
		goto bk
	}
	fx = lp
	goto gq
eM:
	fy = t + 17
	lt = a3 - 1
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	tJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lu)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tJ)>>(uint(lu)%32))&1 == 0 {
		ab = x
		goto h
	}
	lv = 1
	lw = lt - lv
	if lw != 0 {
		fy = fy + lv
		lt = lw
		goto gr
	}
	goto eN
eO:
	fA = 0
	if a3 == fA {
		fE = fA
		goto bl
	}
	fB = lr
	fC = fz + 16
	lx = a3
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if ly == lz {
		goto gt
	}
	fE = ly - lz
bl:
	if fE == 0 {
		goto z
	}
	goto eP
gt:
	fD = 1
	lA = lx - fD
	if lA != 0 {
		fB = fB + fD
		fC = fC + fD
		lx = lA
		goto gs
	}
	fE = fA
	goto bl
eQ:
	tN = *(*int32)(unsafe.Add(a, uint32(r)))
	ct = tN + 8
	goto eR
eS:
	lB = *(*int32)(unsafe.Add(a, uint32(ct)))
	tP = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = tP + 1
	goto eT
C:
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if uo == 0 {
		ab = a5
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	up = *(*int32)(unsafe.Add(a, uint32(fS)))
	lX = up - 1
	*(*int32)(unsafe.Add(a, uint32(fS))) = lX
	if lX != 0 {
		ab = a5
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, fS)
	a = m.M
	b = m.StepsLeft
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	ab = a5
	goto h
gk:
	fF = F + 17
	lE = a4 - 1
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	tV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lF)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tV)>>(uint(lF)%32))&1 == 0 {
		a5 = x
		goto C
	}
	lG = 1
	lH = lE - lG
	if lH != 0 {
		fF = fF + lG
		lE = lH
		goto gu
	}
	goto gl
bm:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if tZ == 10 {
		goto gv
	}
	an = r
gw:
	lN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if lN == 0 {
		goto gx
	}
	fM = lN
gy:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lO = *(*int32)(unsafe.Add(a, uint32(fN+(t3|fM)<<2)))
	if lO == -1 {
		goto bn
	}
	fO = lO + fN
	lP = *(*int32)(unsafe.Add(a, uint32(fO)+20))
	if lP == F {
		fQ = fO
		goto bo
	}
	cu = fO
	cv = lP
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if base.B2i32(cv == 0)|base.B2i32(t4 != fM) != 0 {
		goto bp
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	t5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if lQ != t5 {
		goto bp
	}
	m.StepsLeft = b - 1
	t6 = Fn6131(m, cv+16, F+16, lQ)
	a = m.M
	b = m.StepsLeft
	if t6 == 0 {
		fQ = cu
		goto bo
	}
bp:
	lR = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if lR == -1 {
		goto bn
	}
	fP = lR + fN
	lS = *(*int32)(unsafe.Add(a, uint32(fP)+20))
	if lS != F {
		cu = fP
		cv = lS
		goto gz
	}
	fQ = fP
bo:
	bx = fQ
gA:
	if bx != 0 {
		goto gB
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(an)+9)))
	if uf != 0 {
		goto gC
	}
gD:
	m.StepsLeft = b - 1
	uh = Fn4455(m, d, F, an)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
gE:
	a5 = x + 1
	goto C
gm:
	tX = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	if a4 != tX {
		goto bm
	}
	fH = 0
	if a4 == fH {
		fL = fH
		goto bq
	}
	fI = lC
	fJ = fG + 16
	lI = a4
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	if lJ == lK {
		goto gG
	}
	fL = lJ - lK
bq:
	if fL != 0 {
		goto bm
	}
	goto gn
gG:
	fK = 1
	lL = lI - fK
	if lL != 0 {
		fI = fI + fK
		fJ = fJ + fK
		lI = lL
		goto gF
	}
	fL = fH
	goto bq
gv:
	t0 = *(*int32)(unsafe.Add(a, uint32(r)))
	an = t0 + 8
	goto gw
br:
	uk = *(*int32)(unsafe.Add(a, _consts[4]))
	if uk == 0 {
		goto gE
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+4)))
	if ul&64 != 0 {
		goto d
	}
	lV = -1
	um = *(*int32)(unsafe.Add(a, uint32(cy)))
	lW = um - 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lW
	if lW != 0 {
		k = l1
		i = c
		l = lV
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, cy)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	k = l1
	i = c
	l = lV
	goto b
gH:
	m.StepsLeft = b - 1
	Fn2904(m, fR, an)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	goto br
gx:
	m.StepsLeft = b - 1
	t1 = Fn4509(m, F)
	a = m.M
	b = m.StepsLeft
	t2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fM = t2
	goto gy
bn:
	bx = 0
	goto gA
gB:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	if t7 == 12 {
		goto gI
	}
	cw = bx
gJ:
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+9)))
	if t9 != 0 {
		goto gK
	}
gL:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+8)))
	if ub == 10 {
		goto gM
	}
	cx = cw
gN:
	m.StepsLeft = b - 1
	Fn4338(m, cx)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	xK = *(*int64)(unsafe.Add(a, uint32(an)))
	ue = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = ue
	*(*int64)(unsafe.Add(a, uint32(cx))) = xK
	goto br
gI:
	t8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	cw = t8
	goto gJ
gK:
	lT = *(*int32)(unsafe.Add(a, uint32(an)))
	ua = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = ua + 1
	goto gL
gM:
	fR = *(*int32)(unsafe.Add(a, uint32(cw)))
	uc = *(*int32)(unsafe.Add(a, uint32(fR)+24))
	if uc != 0 {
		goto gH
	}
	cx = fR + 8
	goto gN
gC:
	lU = *(*int32)(unsafe.Add(a, uint32(an)))
	ug = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = ug + 1
	goto gD
aP:
	cB = 0
	goto eF
aS:
	uE = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	m.StepsLeft = b - 1
	Fn1015(m, c+32, us, ay+16, uE)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if a6 == 0 {
		a7 = ac
		goto D
	}
	mb = H + 16
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	uG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mc)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(uG)>>(uint(mc)%32))&1 == 0 {
		a7 = ac
		goto D
	}
	if a6 != 1 {
		goto gO
	}
gP:
	uI = *(*int32)(unsafe.Add(a, _consts[3]))
	f0 = *(*int32)(unsafe.Add(a, uint32(uI)+84))
	if f0 != H {
		goto gQ
	}
gR:
	ml = 0
	m.StepsLeft = b - 1
	Fn4551(m, ml, 8420733, ml)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	goto d
eG:
	l8 = *(*int32)(unsafe.Add(a, uint32(G)))
	l9 = l8 + 8
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+17)))
	if uB == 0 {
		cC = l9
		goto aT
	}
	fY = l9
	goto eH
D:
	va = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if va == 0 {
		aK = a7
		goto r
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	vb = *(*int32)(unsafe.Add(a, uint32(gc)))
	mw = vb - 1
	*(*int32)(unsafe.Add(a, uint32(gc))) = mw
	if mw != 0 {
		aK = a7
		goto r
	}
	m.StepsLeft = b - 1
	Fn4610(m, gc)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	aK = a7
	goto r
gO:
	fZ = H + 17
	md = a6 - 1
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	uH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(me)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(uH)>>(uint(me)%32))&1 == 0 {
		a7 = ac
		goto D
	}
	mf = 1
	mg = md - mf
	if mg != 0 {
		fZ = fZ + mf
		md = mg
		goto gS
	}
	goto gP
bs:
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if uL == 10 {
		goto gT
	}
	ao = G
gU:
	mm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if mm == 0 {
		goto gV
	}
	f6 = mm
gW:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	uP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(f7+(uP|f6)<<2)))
	if mn == -1 {
		goto bt
	}
	f8 = mn + f7
	mo = *(*int32)(unsafe.Add(a, uint32(f8)+20))
	if mo == H {
		ga = f8
		goto bu
	}
	cD = f8
	cE = mo
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	if base.B2i32(cE == 0)|base.B2i32(uQ != f6) != 0 {
		goto bv
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	uR = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if mp != uR {
		goto bv
	}
	m.StepsLeft = b - 1
	uS = Fn6131(m, cE+16, H+16, mp)
	a = m.M
	b = m.StepsLeft
	if uS == 0 {
		ga = cD
		goto bu
	}
bv:
	mq = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if mq == -1 {
		goto bt
	}
	f9 = mq + f7
	mr = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	if mr != H {
		cD = f9
		cE = mr
		goto gX
	}
	ga = f9
bu:
	by = ga
gY:
	if by != 0 {
		goto gZ
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if u1 != 0 {
		goto g0
	}
g1:
	m.StepsLeft = b - 1
	u3 = Fn4455(m, d, H, ao)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
g2:
	a7 = ac + 1
	goto D
gQ:
	uJ = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	if a6 != uJ {
		goto bs
	}
	f1 = 0
	if a6 == f1 {
		f5 = f1
		goto bw
	}
	f2 = mb
	f3 = f0 + 16
	mh = a6
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	if mi == mj {
		goto g4
	}
	f5 = mi - mj
bw:
	if f5 != 0 {
		goto bs
	}
	goto gR
g4:
	f4 = 1
	mk = mh - f4
	if mk != 0 {
		f2 = f2 + f4
		f3 = f3 + f4
		mh = mk
		goto g3
	}
	f5 = f1
	goto bw
gT:
	uM = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = uM + 8
	goto gU
bx:
	u6 = *(*int32)(unsafe.Add(a, _consts[4]))
	if u6 == 0 {
		goto g2
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+4)))
	if u7&64 != 0 {
		goto d
	}
	mu = -1
	u8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	mv = u8 - 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mv
	if mv != 0 {
		k = l1
		i = c
		l = mu
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, cH)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	k = l1
	i = c
	l = mu
	goto b
g5:
	m.StepsLeft = b - 1
	Fn2904(m, gb, ao)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	goto bx
gV:
	m.StepsLeft = b - 1
	uN = Fn4509(m, H)
	a = m.M
	b = m.StepsLeft
	uO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	f6 = uO
	goto gW
bt:
	by = 0
	goto gY
gZ:
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(by)+8)))
	if uT == 12 {
		goto g6
	}
	cF = by
g7:
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if uV != 0 {
		goto g8
	}
g9:
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+8)))
	if uX == 10 {
		goto ha
	}
	cG = cF
hb:
	m.StepsLeft = b - 1
	Fn4338(m, cG)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	xM = *(*int64)(unsafe.Add(a, uint32(ao)))
	u0 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = u0
	*(*int64)(unsafe.Add(a, uint32(cG))) = xM
	goto bx
g6:
	uU = *(*int32)(unsafe.Add(a, uint32(by)))
	cF = uU
	goto g7
g8:
	ms = *(*int32)(unsafe.Add(a, uint32(ao)))
	uW = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = uW + 1
	goto g9
ha:
	gb = *(*int32)(unsafe.Add(a, uint32(cF)))
	uY = *(*int32)(unsafe.Add(a, uint32(gb)+24))
	if uY != 0 {
		goto g5
	}
	cG = gb + 8
	goto hb
g0:
	mt = *(*int32)(unsafe.Add(a, uint32(ao)))
	u2 = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = u2 + 1
	goto g1
n:
	S = S + 24
	ap = aL
	goto ey
ez:
	ge = I + 17
	mz = a8 - 1
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	vh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mA)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(vh)>>(uint(mA)%32))&1 == 0 {
		aL = ap
		goto n
	}
	mB = 1
	mC = mz - mB
	if mC != 0 {
		ge = ge + mB
		mz = mC
		goto hc
	}
	goto eA
by:
	gl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	vl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(gl+(mI|vl)<<2)))
	if mJ == -1 {
		goto bz
	}
	gm = mJ + gl
	mK = *(*int32)(unsafe.Add(a, uint32(gm)+20))
	if mK == I {
		gp = gm
		goto bA
	}
	cI = gm
	cJ = mK
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vm = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	if base.B2i32(cJ == 0)|base.B2i32(vm != mI) != 0 {
		goto bB
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	vn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if mL != vn {
		goto bB
	}
	m.StepsLeft = b - 1
	vo = Fn6131(m, cJ+16, I+16, mL)
	a = m.M
	b = m.StepsLeft
	if vo == 0 {
		gp = cI
		goto bA
	}
bB:
	mM = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if mM == -1 {
		goto bz
	}
	gn = mM + gl
	mN = *(*int32)(unsafe.Add(a, uint32(gn)+20))
	if mN != I {
		cI = gn
		cJ = mN
		goto hd
	}
	gp = gn
bA:
	bz = gp
he:
	if bz != 0 {
		goto hf
	}
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if vA == 10 {
		goto hg
	}
	cM = S
hh:
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+9)))
	if vC != 0 {
		goto hi
	}
hj:
	m.StepsLeft = b - 1
	vE = Fn4455(m, d, I, cM)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
hk:
	aL = ap + 1
	goto n
eB:
	vj = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	if a8 != vj {
		goto by
	}
	gg = 0
	if a8 == gg {
		gk = gg
		goto bC
	}
	gh = gd
	gi = gf + 16
	mD = a8
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if mE == mF {
		goto hm
	}
	gk = mE - mF
bC:
	if gk != 0 {
		goto by
	}
	goto eC
hm:
	gj = 1
	mG = mD - gj
	if mG != 0 {
		gh = gh + gj
		gi = gi + gj
		mD = mG
		goto hl
	}
	gk = gg
	goto bC
bD:
	vH = *(*int32)(unsafe.Add(a, _consts[4]))
	if vH != 0 {
		goto d
	}
	goto hk
hn:
	m.StepsLeft = b - 1
	Fn2904(m, gt, a9)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	goto bD
bz:
	bz = 0
	goto he
hf:
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+8)))
	if vp == 12 {
		goto ho
	}
	cK = bz
hp:
	vr = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if vr == 7 {
		goto hq
	}
hr:
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if vs == 10 {
		goto hs
	}
	a9 = S
ht:
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+9)))
	if vu != 0 {
		goto hu
	}
hv:
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+8)))
	if vw == 10 {
		goto hw
	}
	cL = cK
hx:
	m.StepsLeft = b - 1
	Fn4338(m, cL)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	xN = *(*int64)(unsafe.Add(a, uint32(a9)))
	vz = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = vz
	*(*int64)(unsafe.Add(a, uint32(cL))) = xN
	goto bD
ho:
	vq = *(*int32)(unsafe.Add(a, uint32(bz)))
	cK = vq
	goto hp
hq:
	gq = gd
	gr = 8522611
	mO = 7
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	if mP == mQ {
		goto hz
	}
	mS = mP - mQ
hA:
	if mS == 0 {
		aL = ap
		goto n
	}
	goto hr
hz:
	gs = 1
	mR = mO - gs
	if mR != 0 {
		gq = gq + gs
		gr = gr + gs
		mO = mR
		goto hy
	}
	mS = 0
	goto hA
hs:
	vt = *(*int32)(unsafe.Add(a, uint32(S)))
	a9 = vt + 8
	goto ht
hu:
	mT = *(*int32)(unsafe.Add(a, uint32(a9)))
	vv = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = vv + 1
	goto hv
hw:
	gt = *(*int32)(unsafe.Add(a, uint32(cK)))
	vx = *(*int32)(unsafe.Add(a, uint32(gt)+24))
	if vx != 0 {
		goto hn
	}
	cL = gt + 8
	goto hx
hg:
	vB = *(*int32)(unsafe.Add(a, uint32(S)))
	cM = vB + 8
	goto hh
hi:
	mU = *(*int32)(unsafe.Add(a, uint32(cM)))
	vD = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = vD + 1
	goto hj
b2:
	gu = T + 17
	mY = ba - 1
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	vN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mZ)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(vN)>>(uint(mZ)%32))&1 == 0 {
		ad = J
		goto e
	}
	m0 = 1
	m1 = mY - m0
	if m1 != 0 {
		gu = gu + m0
		mY = m1
		goto hB
	}
	goto b3
b4:
	gw = 0
	if ba == gw {
		gA = gw
		goto bE
	}
	gx = mW
	gy = gv + 16
	m2 = ba
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	if m3 == m4 {
		goto hD
	}
	gA = m3 - m4
bE:
	if gA == 0 {
		ad = J
		goto e
	}
	goto b5
hD:
	gz = 1
	m5 = m2 - gz
	if m5 != 0 {
		gx = gx + gz
		gy = gy + gz
		m2 = m5
		goto hC
	}
	gA = gw
	goto bE
W:
	cP = 0
	goto b7
b8:
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+8)))
	if vU != 12 {
		ad = J
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cP)))
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+8)))
	if vV != 0 {
		ad = J
		goto e
	}
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if vW == 10 {
		goto hE
	}
	m.StepsLeft = b - 1
	bb = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bb))) = 111669149698
	xO = *(*int64)(unsafe.Add(a, uint32(n)))
	v0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = v0
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = xO
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	nd = bb
hF:
	*(*int32)(unsafe.Add(a, uint32(gF)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(gF))) = nd
	goto cb
hE:
	nc = *(*int32)(unsafe.Add(a, uint32(n)))
	vX = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = vX + 1
	vY = *(*int32)(unsafe.Add(a, uint32(n)))
	nd = vY
	goto hF
b9:
	ne = *(*int32)(unsafe.Add(a, uint32(n)))
	v2 = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = v2 + 1
	goto ca
ct:
	nh = cQ
	ni = cQ + 1
	K = ng
	nj = u + 16
	goto cu
ae:
	goto o
hG:
	wx = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = wx + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	wy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq = wy
	goto s
cv:
	gI = K + 16
	aM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aM == 0 {
		goto E
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	wd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nk)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(wd)>>(uint(nk)%32))&1 == 0 {
		goto E
	}
	if aM != 1 {
		goto hH
	}
hI:
	wf = *(*int32)(unsafe.Add(a, _consts[3]))
	gK = *(*int32)(unsafe.Add(a, uint32(wf)+84))
	if K == gK {
		goto E
	}
	wg = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	if aM != wg {
		goto bF
	}
	gL = 0
	if aM == gL {
		gP = gL
		goto bG
	}
	gM = gI
	gN = gK + 16
	np = aM
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if nq == nr {
		goto hK
	}
	gP = nq - nr
bG:
	if gP != 0 {
		goto bF
	}
E:
	m.StepsLeft = b - 1
	Fn1015(m, c+32, nf, gI, aM)
	a = m.M
	b = m.StepsLeft
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gQ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if gQ == 0 {
		goto S
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	wi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nt)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(wi)>>(uint(nt)%32))&1 == 0 {
		goto S
	}
	if gQ == 1 {
		aq = az
		goto s
	}
	gR = 0
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(az+gR+17))))
	wj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nu)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wj)>>(uint(nu)%32))&1 == 0 {
		goto S
	}
	nv = gR + 1
	if gQ-1 != nv {
		gR = nv
		goto hL
	}
	aq = az
	goto s
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if wm&64 == 0 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 6
	aq = K
	goto s
hH:
	gJ = K + 17
	nl = aM - 1
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	we = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nm)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(we)>>(uint(nm)%32))&1 == 0 {
		goto E
	}
	nn = 1
	no = nl - nn
	if no != 0 {
		gJ = gJ + nn
		nl = no
		goto hM
	}
	goto hI
hK:
	gO = 1
	ns = np - gO
	if ns != 0 {
		gM = gM + gO
		gN = gN + gO
		np = ns
		goto hJ
	}
	gP = gL
	goto bG
S:
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if wk == 0 {
		aB = ae
		goto m
	}
	wl = *(*int32)(unsafe.Add(a, uint32(az)))
	nw = wl - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = nw
	if nw == 0 {
		g7 = az
		g8 = ae
		goto ai
	}
	aB = ae
	goto m
L:
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if wv == 0 {
		aB = ae
		goto m
	}
	ww = *(*int32)(unsafe.Add(a, uint32(aA)))
	nB = ww - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nB
	if nB == 0 {
		g7 = aA
		g8 = ae
		goto ai
	}
	aB = ae
	goto m
cx:
	nC = 16
	gW = 0
	if gV == gW {
		g0 = gW
		goto bH
	}
	gX = aq + nC
	gY = gU + nC
	nD = gV
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if nE == nF {
		goto hO
	}
	g0 = nE - nF
bH:
	if g0 == 0 {
		goto ae
	}
	goto cy
hO:
	gZ = 1
	nG = nD - gZ
	if nG != 0 {
		gX = gX + gZ
		gY = gY + gZ
		nD = nG
		goto hN
	}
	g0 = gW
	goto bH
cz:
	nH = *(*int32)(unsafe.Add(a, uint32(u)))
	wC = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = wC + 1
	L = aq
	goto cA
cB:
	m.StepsLeft = b - 1
	wG = Fn4509(m, L)
	a = m.M
	b = m.StepsLeft
	wH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g1 = wH
	goto cC
af:
	bC = 0
	goto cE
cF:
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+8)))
	if wM == 12 {
		goto hP
	}
	cT = bC
hQ:
	m.StepsLeft = b - 1
	Fn4337(m, cT)
	a = m.M
	b = m.StepsLeft
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	wP = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(cT))) = wP
	goto cG
hP:
	wN = *(*int32)(unsafe.Add(a, uint32(bC)))
	cT = wN
	goto hQ
cd:
	nS = cU
	nT = cU + 1
	bD = nR
	nU = v + 16
	goto ce
Z:
	goto o
cf:
	nV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if nV == 0 {
		bG = aC
		goto x
	}
	m.StepsLeft = b - 1
	Fn1015(m, c+32, nP, bD+16, nV)
	a = m.M
	b = m.StepsLeft
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	goto J
cg:
	ha = 0
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(ha+aD+17))))
	w9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nZ)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(w9)>>(uint(nZ)%32))&1 == 0 {
		bf = aD
		bg = aC
		goto K
	}
	n0 = ha + 1
	if be-1 != n0 {
		ha = n0
		goto hR
	}
	goto ch
ci:
	hc = 0
	if be == hc {
		hg = hc
		goto bI
	}
	hd = nX
	he = hb + 16
	n1 = be
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if n2 == n3 {
		goto hT
	}
	hg = n2 - n3
bI:
	if hg == 0 {
		goto Z
	}
	goto cj
hT:
	hf = 1
	n4 = n1 - hf
	if n4 != 0 {
		hd = hd + hf
		he = he + hf
		n1 = n4
		goto hS
	}
	hg = hc
	goto bI
ck:
	n5 = *(*int32)(unsafe.Add(a, uint32(v)))
	xd = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = xd + 1
	af = aD
	goto cl
cm:
	m.StepsLeft = b - 1
	xh = Fn4509(m, af)
	a = m.M
	b = m.StepsLeft
	xi = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hh = xi
	goto cn
aa:
	bF = 0
	goto cp
cq:
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+8)))
	if xn == 12 {
		goto hU
	}
	cX = bF
hV:
	m.StepsLeft = b - 1
	Fn4337(m, cX)
	a = m.M
	b = m.StepsLeft
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
	xq = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(cX))) = xq
	goto cr
hU:
	xo = *(*int32)(unsafe.Add(a, uint32(bF)))
	cX = xo
	goto hV
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aj, o, ak, al, am, an, ao, d, I, ap, aq, ar, as, J, at int32
	var au, av, aw, K, ax, ay, p, az, aA, aB, g, aC, L, aD, e, N int32
	var aE, O, aF, c, x, y, aG, q, P, k, aH, z, A, Q, R, h int32
	var r, aI, aJ, S, i, s, aK, aL, aM, T, aN, U, aO, V, W, t int32
	var aP, aQ, B, X, aR, aS, C, D, aT, Y, E, Z, u, v, aU, aa int32
	var aV, aW, ab, F, ac, G, ad, aX, aY, aZ, ae, a0, af, a1, ag, ah int32
	var w, a2, a3, H, j, a4, a5, l, a6, ai, a7, f int32
	_ = aR
	n = 0
	aj = m.G0
	o = aj - 16
	m.G0 = o
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch ak - 7 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		f = n
	}
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return f
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto q
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aX&4 != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = af + (a1|l2)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto f
	}
	w = ah + af
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if l2 == a2 {
		goto t
	}
u:
	ag = w + 12
	goto s
p:
	if l1 == 0 {
		goto v
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if an&64 != 0 {
		d = l1
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao + 1
	d = l1
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, d, 2, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if ar == 0 {
		goto w
	}
x:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	m.StepsLeft = b - 1
	p = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, K, d, 0, l3, l4)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if p == 0 {
		e = n
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aA != 10 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	g = aB + 8
z:
	if g == l4 {
		e = g
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aC == 0 {
		e = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aD + 1
	e = g
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N&64 != 0 {
		f = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	O = aE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		f = e
		goto a
	}
	if N&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	f = e
	goto a
v:
	m.StepsLeft = b - 1
	al = Fn4355(m, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		d = al
		goto k
	}
c:
	m.StepsLeft = b
	return 0
w:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(J)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)+40))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, d, 0, l3)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if av == 0 {
		e = n
		goto d
	}
	goto x
y:
	g = p
	goto z
A:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	f = e
	goto a
g:
	if j == 0 {
		f = n
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a4 != 10 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	l = a5 + 8
C:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if a6 == 0 {
		f = l
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
	f = l
	goto a
q:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < x {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x <= 47 {
		goto D
	}
E:
	q = l1 + 16
	P = o + 12
	k = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	z = base.B2i32(aH == 45)
	A = int32(*(*int8)(unsafe.Add(a, uint32(q+z))))
	if base.B2i32(A == 48)&base.B2i32(2 <= uint32(y)) != 0 {
		i = k
		goto b
	}
	Q = y - z
	R = 10
	if base.B2i32(R < Q)|base.B2i32(Q == R)&base.B2i32(51 <= A) != 0 {
		i = k
		goto b
	}
	h = A - 48
	r = z + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = h
	if y == r {
		goto G
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+r))))
	S = (aJ - 48) & 255
	if 9 < uint32(S) {
		i = k
		goto b
	}
	h = h*10 + S
	r = r + 1
	goto F
e:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto H
	}
	C = X
I:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(D+(aT|C)<<2)))
	if Y == -1 {
		goto l
	}
	E = Y + D
	Z = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if Z == l1 {
		G = E
		goto m
	}
	u = E
	v = Z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aU != C) != 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa != aV {
		goto n
	}
	m.StepsLeft = b - 1
	aW = Fn6131(m, v+16, l1+16, aa)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		G = u
		goto m
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ab == -1 {
		goto l
	}
	F = ab + D
	ac = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ac != l1 {
		u = F
		v = ac
		goto J
	}
	G = F
m:
	ad = G
K:
	j = ad
	goto g
D:
	if x != 45 {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if uint32((aG-58)&255) < 246 {
		goto e
	}
	goto E
L:
	if i == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aK&4 != 0 {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = U + (aO|s)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == -1 {
		goto h
	}
	t = W + U
	aP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if s == aP {
		goto O
	}
P:
	V = t + 12
	goto N
b:
	goto L
G:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aI == 45 {
		goto Q
	}
	if h < 0 {
		i = k
		goto b
	}
R:
	i = 1
	goto b
Q:
	if h-1 < 0 {
		i = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - h
	goto R
S:
	j = B
	goto g
i:
	goto S
h:
	B = 0
	goto i
M:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aL) <= uint32(s) {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = aM + s<<4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aN != 0 {
		B = T
		goto i
	}
	goto h
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aQ == 0 {
		B = t
		goto i
	}
	goto P
H:
	m.StepsLeft = b - 1
	aR = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aS
	goto I
l:
	ad = 0
	goto K
T:
	j = H
	goto g
j:
	goto T
f:
	H = 0
	goto j
r:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aY) <= uint32(l2) {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = aZ + l2<<4
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if a0 != 0 {
		H = ae
		goto j
	}
	goto f
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if a3 == 0 {
		H = w
		goto j
	}
	goto u
B:
	l = j
	goto C
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i9, d, f, ja, jb, d2, d3, as, jc, jd, je, jf, jg, bZ, b0 int32
	var Z, jh, ji, b1, at, d4, h, d5, jj, d6, b2, aa, d7, d8, jk, jl int32
	var d9, b3, ea, b4, eb, ec, E, ab, jm, b5, o, ed, jn, jo, b6, b7 int32
	var ee, b8, aT, ef, eg, eh, jp, F, au, b9, ei, jq, ej, ek, jr, js int32
	var l, jt, ju, el, jv, jw, em, en, ca, eo, cb, ep, eq, cc, jx, cd int32
	var B, er, jy, jz, es, ce, et, cf, eu, cg, ev, jA, av, jB, jC, ew int32
	var jD, jE, ex, ch, ey, ci, jF, jG, cj, jH, jI, jJ, ck, cl, ez, cm int32
	var aU, eA, eB, eC, jK, G, aw, cn, eD, jL, eE, eF, jM, jN, H, jO int32
	var eG, eH, jP, aV, eI, co, jQ, eJ, eK, jR, jS, jT, eL, cp, cq, aW int32
	var cr, jU, cs, p, eM, eN, jV, jW, jX, aX, C, eO, jY, jZ, j0, eP int32
	var I, aY, ct, eQ, j1, eR, j2, ac, j3, j4, j5, eS, j6, eT, j7, eU int32
	var eV, aZ, j8, j9, a0, ka, a1, J, kb, kc, eW, kd, ke, ax, kf, eX int32
	var eY, kg, kh, a2, a3, ki, eZ, kj, e0, e1, kk, g, kl, km, kn, ko int32
	var kp, e2, kq, e3, i, kr, ks, a4, kt, e4, ku, kv, cu, cv, kw, e5 int32
	var cw, e6, a5, a6, kx, e7, ky, kz, e8, cx, e9, cy, fa, kA, kB, fb int32
	var kC, fc, ay, fd, fe, kD, kE, kF, ff, kG, kH, kI, kJ, kK, fg, kL int32
	var a7, cz, kM, kN, fh, fi, fj, kO, kP, cA, cB, kQ, fk, cC, fl, a8 int32
	var a9, kR, fm, kS, kT, fn, cD, fo, cE, cF, ba, kU, cG, kV, kW, fp int32
	var kX, fq, az, fr, fs, kY, kZ, k0, ft, k1, k2, k3, fu, k4, k5, fv int32
	var k6, k7, k8, k9, la, fw, lb, lc, ld, le, fx, r, lf, lg, lh, bb int32
	var li, bc, lj, fy, bd, lk, cH, ad, fz, fA, fB, fC, cI, fD, fE, fF int32
	var cJ, fG, fH, ll, aA, ae, aB, lm, fI, ln, lo, lp, fJ, lq, fK, fL int32
	var lr, ls, lt, lu, lv, lw, lx, ly, fM, lz, lA, lB, lC, cK, lD, lE int32
	var lF, lG, fN, lH, lI, lJ, cL, fO, lK, fP, lL, K, be, lM, bf, cM int32
	var bg, lN, bh, cN, bi, lO, fQ, bj, cO, bk, lP, fR, L, N, aC, lQ int32
	var bl, cP, lR, fS, fT, fU, fV, cQ, fW, cR, af, ag, bm, fX, lS, fY int32
	var fZ, bn, lT, f0, aD, n, lU, aE, lV, f1, bo, j, lW, cS, f2, f3 int32
	var aF, f4, f5, lX, ah, lY, lZ, l4, l5, l6, f6, l7, f7, f8, l8, l9 int32
	var bp, f9, ma, mb, cT, cU, mc, ga, cV, gb, bq, br, md, gc, me, mf int32
	var gd, cW, ge, cX, cY, mg, O, mh, mi, mj, mk, gf, ml, mm, mn, gg int32
	var mo, mp, mq, gh, mr, ms, mt, gi, mu, mv, mw, mx, my, cZ, mz, gj int32
	var gk, mA, x, mB, gl, gm, s, bs, gn, gp, bt, bu, bv, gq, gr, c0 int32
	var gs, gt, gu, mC, mD, mE, mF, mG, gv, mH, bw, gw, gx, mI, mJ, mK int32
	var mL, mM, P, c1, c2, mN, bx, gy, aG, mO, c3, c4, gz, gA, ai, by int32
	var mP, mQ, gB, aj, mR, bz, ak, mS, mT, mU, mV, gC, mW, gD, mX, mY int32
	var mZ, gE, m0, gF, m1, m2, m3, gG, m4, c5, m5, gH, m6, aH, m7, m8 int32
	var m9, aI, na, nb, nc, gI, gJ, gK, nd, c6, gL, ne, gM, nf, gN, ng int32
	var gO, nh, ni, gP, aJ, nj, gQ, nk, nl, nm, nn, bA, no, gR, c7, np int32
	var gS, nq, gT, gU, nr, gV, k, t, ns, nt, gW, nu, nv, nw, nx, gX int32
	var al, ny, aK, nz, nA, bB, gY, gZ, nB, g0, nC, g1, nD, nE, nF, nG int32
	var nH, nI, c8, nJ, nK, w, nL, nM, g2, nN, nO, nP, g3, D, nQ, g4 int32
	var nR, nS, nT, g5, bC, nU, nV, nW, g6, nX, nY, nZ, g7, n0, c9, n1 int32
	var g8, n2, n3, da, n4, n5, g9, n6, n7, db, n8, n9, ha, oa, ob, oc int32
	var hb, od, hc, aL, oe, of, dc, hd, dd, he, og, bD, hf, hg, oh, oi int32
	var oj, ok, ol, Q, de, df, om, bE, hh, aM, on, dg, dh, hi, hj, am int32
	var bF, oo, op, hk, an, oq, bG, ao, or, os, ot, ou, hl, ov, hm, ow int32
	var ox, oy, hn, oz, ho, oA, oB, oC, hp, oD, oE, oF, bH, hq, di, hr int32
	var ap, oG, dj, oH, oI, oJ, oK, bI, bJ, dk, dl, hs, ht, hu, hv, R int32
	var dm, oL, hw, oM, hx, dn, oN, hy, oO, aN, oP, oQ, oR, aO, oS, oT int32
	var oU, hz, hA, hB, oV, oW, oX, hC, hD, oY, oZ, aq, hE, hF, o0, hG int32
	var o1, S, hH, o2, o3, do, dp, o4, hI, dq, hJ, bK, bL, o5, hK, o6 int32
	var o7, hL, dr, hM, ds, hN, o8, dt, du, o9, pa, T, pb, hO, pc, pd int32
	var y, dv, hP, dw, hQ, pe, bM, hR, hS, pf, pg, ph, pi, pj, U, hT int32
	var pk, pl, dx, dy, pm, hU, dz, hV, bN, bO, pn, hW, po, pp, hX, dA int32
	var hY, dB, V, pq, pr, hZ, ps, pt, pu, h0, pv, dC, h1, pw, px, py int32
	var pz, pA, pB, pC, h2, pD, h3, pE, pF, pG, pH, pI, pJ, pK, pL, pM int32
	var pN, h4, pO, h5, pP, pQ, pR, pS, pT, pU, aP, pV, pW, h6, pX, pY int32
	var h7, pZ, p0, p1, bP, bQ, p2, dD, p3, h8, p4, dE, p5, h9, ia, u int32
	var p6, ar, dF, ib, p7, p8, ic, id, p9, aQ, qa, qb, qc, ie, ig, qd int32
	var bR, qe, qf, ih, ii, qg, qh, bS, dG, qi, ij, qj, ik, il, dH, aR int32
	var qk, ql, qm, qn, qo, im, qp, qq, bT, qr, dI, in, qs, dJ, io, q int32
	var z, qt, ip, qu, iq, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF int32
	var qG, qH, qI, ir, qJ, qK, qL, qM, qN, is, qO, qP, qQ, it, qR, qS int32
	var qT, iu, iv, iw, qU, qV, qW, ix, iy, qX, v, qY, qZ, bU, dK, dL int32
	var dM, iz, iA, dN, iB, iC, q0, iD, iE, iF, iG, iH, dO, bV, dP, dQ int32
	var iI, iJ, dR, iK, iL, iM, iN, iO, iP, q1, iQ, iR, q2, q3, bW, q4 int32
	var q5, dS, q6, iS, q7, q8, q9, ra, iT, iU, dT, bX, dU, dV, iV, iW int32
	var dW, iX, iY, iZ, i0, i1, i2, rb, dX, W, A, i3, aS, X, i4, Y int32
	var bY, rc, i5, i6, dY, dZ, d0, d1, rd, i7, c, i8 int32
	var re, rf int64
	var rg float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ku, kO, k4, k7, lo, lr, lt, lB, lH, ma, nu, nF, o2, pk, py, pI
	_, _ = qp, qR
	e = 0
	i9 = m.G0
	d = i9 - 336
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(f) {
		c = e
		goto a
	}
	if l3 != 0 {
		goto aX
	}
aY:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch Z - 78 {
	case 0:
		goto aZ
	case 1:
		goto M
	case 2, 3:
		c = e
		goto a
	case 4:
		goto N
	case 5:
		goto a0
	default:
	}
	switch Z - 97 {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2, 4, 5, 6, 7:
		c = e
		goto a
	case 3:
		goto a3
	case 8:
		goto a4
	default:
	}
	switch Z - 67 {
	case 0:
		goto M
	case 1:
		c = e
		goto a
	case 2:
		goto a5
	default:
	}
	switch Z - 114 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	}
	if Z != 125 {
		c = e
		goto a
	}
	eN = 0
	m.StepsLeft = b - 1
	Fn5906(m, eN, 2, 8516539, eN)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto b
	}
	c = e
a:
	m.G0 = d + 336
	m.StepsLeft = b
	return c
O:
	i7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i7
	c = i7
	goto a
d:
	c = 1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d1
	m.StepsLeft = b - 1
	rg = Fn92(m, f+2, 0)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = rg
	goto d
B:
	d1 = d0 + 1
	goto A
o:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if uint32(bY) <= 44 {
		goto a8
	}
	if bY == 45 {
		goto C
	}
	if 10 <= uint32((bY-48)&255) {
		c = e
		goto a
	}
	i5 = Y + 1
a9:
	i6 = i5
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = i6 + 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if uint32(dZ) < 48 {
		c = e
		goto a
	}
	if uint32(dZ) < 58 {
		i6 = dY
		goto ba
	}
	if dZ != 59 {
		c = e
		goto a
	}
	d0 = dY
	goto B
P:
	aS = i3 + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if 59 < uint32(X) {
		goto bc
	}
	if uint32(X) < 48 {
		c = e
		goto a
	}
	i4 = aS + 1
	if uint32(X) < 58 {
		aS = i4
		goto bb
	}
	if X != 59 {
		c = e
		goto a
	}
	d0 = i4 - 1
	goto B
D:
	W = dX + 1
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if uint32(A) <= 58 {
		goto be
	}
	if uint32(A) <= 69 {
		goto bf
	}
	if A == 101 {
		Y = W
		goto o
	}
	c = e
	goto a
Q:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+1)))
	if q6 != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dS + 2
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if iS != 73 {
		goto bg
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if q9 != 78 {
		goto j
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ra != 70 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto d
R:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+1)))
	if q4 != 78 {
		c = e
		goto a
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+2)))
	if q5 != 70 {
		c = e
		goto a
	}
	dS = bW + 2
	goto Q
S:
	dK = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+bU+1))))
	if uint32(dL) < 48 {
		c = e
		goto a
	}
	dM = dK + 1
	if uint32(dL) < 58 {
		dK = dM
		goto bh
	}
	if dL != 59 {
		c = e
		goto a
	}
	iz = 1
	iA = dM + bU
	dN = iA + iz
	iB = -4
	if I == 43 {
		goto bi
	}
	iC = -3
bj:
	q0 = base.B2i32(I == 45)
	if I == 45 {
		goto bk
	}
	iD = iC
bl:
	iE = bU - f + iD + dM
	if iE+1 < 10 {
		goto T
	}
	if iE-9 != 0 {
		d1 = dN
		goto A
	}
	iF = iA - 10
	iG = 9196273
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	if iH == 0 {
		goto bm
	}
	dO = iF + 1
	bV = iG
	dP = 9
	dQ = iH
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = 0
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if base.B2i32(dP == iI)|(base.B2i32(dQ != iJ)|base.B2i32(iJ == iI)) != 0 {
		iM = bV
		iN = dQ
		goto bo
	}
	dR = 1
	iK = bV + dR
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if iL != 0 {
		dO = dO + dR
		bV = iK
		dP = dP - dR
		dQ = iL
		goto bn
	}
	iM = iK
	iN = 0
bo:
	iO = iM
	iP = iN
bp:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	iQ = iP - q1
	if iQ < 0 {
		goto T
	}
	iR = 0
	if q0&base.B2i32(iQ == iR) == iR {
		d1 = dN
		goto A
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = dN
	m.StepsLeft = b - 1
	q2 = Fn1278(m, eP)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = q2
	c = iz
	goto a
U:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32((qZ-58)&255) < 246 {
		c = e
		goto a
	}
	bU = f + 3
	goto S
e:
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto b
	}
	c = v
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	if ns&32 != 0 {
		goto bq
	}
	if Z == 67 {
		goto br
	}
	if uint32(l2-2) <= uint32(a3) {
		goto bs
	}
	m.StepsLeft = b - 1
	D = Fn1280(m, a2+6, l1)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto b
	}
	g4 = 0
	nR = base.I32_div_s(d8-aa-at-4, int32(2))
	if base.B2i32(g4 <= D)&base.B2i32(D <= nR) == g4 {
		goto bt
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if nU != 58 {
		goto bu
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+1)))
	if nX != 123 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC + 2
	if t == 0 {
		goto bw
	}
	c9 = h
bx:
	n1 = *(*int32)(unsafe.Add(a, uint32(k)+260))
	g8 = 0
	if base.B2i32(n1 == g8)|c9 == g8 {
		goto by
	}
	m.StepsLeft = b - 1
	n6 = Fn2846(m, l0, k)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto b
	}
	if n6 == -1 {
		goto bz
	}
	if t != 0 {
		goto bA
	}
bB:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ob&64 != 0 {
		goto V
	}
	oc = *(*int32)(unsafe.Add(a, uint32(g)))
	hb = oc - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = hb
	if hb != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto b
	}
V:
	if c9 != 0 {
		goto bC
	}
	aq = 0
	hE = *(*int32)(unsafe.Add(a, uint32(l0)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+16))
	o0 = *(*int32)(unsafe.Add(a, _consts[5]))
	if hF != o0 {
		goto bD
	}
	dt = hE
	du = aq
bE:
	o9 = *(*int32)(unsafe.Add(a, uint32(dt)+20))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+56))
	m.StepsLeft = b - 1
	T = m.T0[pa].(func(*base.Module, int32) int32)(m, dt)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if 33554432-hO <= D {
		c = aq
		goto a
	}
	pc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	Fn4441(m, T, hO+D, int32(uint32(pc&4)>>2))
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(l3)))
	hP = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+24))
	hQ = 0
	if base.B2i32(dw <= hQ)|base.B2i32(hP < dw) == hQ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dv)+20)) = hP + 1
	bM = D
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bM {
		goto bH
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	pZ = *(*int32)(unsafe.Add(a, uint32(h7)+20))
	*(*int32)(unsafe.Add(a, uint32(h7)+20)) = pZ - 1
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if p0 == 10 {
		goto bI
	}
	bP = l0
bJ:
	if du != 0 {
		goto bK
	}
bL:
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dE) {
		c = aq
		goto a
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if p5 != 125 {
		c = aq
		goto a
	}
	h9 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dE + h9
	c = h9
	goto a
W:
	k = gV
	t = 0
	goto f
X:
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto b
	}
	k = gT
	t = gU
	goto f
Y:
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto b
	}
	c = e
	goto a
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(c7) {
		c = e
		goto a
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if np != 125 {
		c = e
		goto a
	}
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c7 + gS
	c = gS
	goto a
bN:
	c6 = f + p + aW
	gL = c6 + 4
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if ne != 34 {
		goto bO
	}
	gM = c6 + 5
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if nf != 59 {
		goto bP
	}
	gN = cr + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c6 + 6
	if l3 == 0 {
		goto bQ
	}
	if 2 <= uint32(p) {
		goto bR
	}
	if p == 0 {
		goto bS
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(cr+4))))
	nn = *(*int32)(unsafe.Add(a, uint32(nm<<2)+uint32(_consts[6])))
	bA = nn
Z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA
	no = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if no&64 != 0 {
		goto bT
	}
	gR = 262
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gR
	goto d
bV:
	*(*int32)(unsafe.Add(a, uint32(ch)+20)) = ey + 1
	bw = av
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bw {
		goto bX
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(gG)+20))
	*(*int32)(unsafe.Add(a, uint32(gG)+20)) = m4 - 1
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(c5) {
		c = e
		goto a
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if m5 != 125 {
		c = e
		goto a
	}
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c5 + gH
	c = gH
	goto a
bY:
	m.StepsLeft = b - 1
	x = Fn4613(m, 1, B, 24)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = B
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	gm = x + 16
	s = cc
	bs = gl
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs != B {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = B
	mC = 0
	*(*uint8)(unsafe.Add(a, uint32(gm+B))) = uint8(mC)
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if mD != 34 {
		goto b1
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if mF != 59 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	gv = 0
	m.StepsLeft = b - 1
	Fn5906(m, gv, 8192, 8503162, gv)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto b
	}
	goto d
b3:
	cL = f + o + E
	fO = cL + 4
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if lK != 34 {
		goto b4
	}
	fP = cL + 5
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	if lL != 59 {
		goto b5
	}
	K = ab + 4
	be = 0
	if base.B2i32(K&3 == be)|base.B2i32(o == be) == be {
		goto b6
	}
	L = K
	N = o
	aC = base.B2i32(o != be)
p:
	if aC == 0 {
		goto aa
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(58 == lQ)|base.B2i32(uint32(N) < 4) == 0 {
		goto b7
	}
	fW = L
	cR = N
b8:
	if cR == 0 {
		goto aa
	}
	af = fW
	ag = cR
k:
	bm = af
	fX = ag
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if 58 == lS {
		goto ca
	}
	fY = 1
	fZ = fX - fY
	if fZ != 0 {
		bm = bm + fY
		fX = fZ
		goto b9
	}
aa:
	bn = 0
cb:
	if bn == 0 {
		goto cc
	}
	f0 = bn - f
	aD = f0 - E - 4
	m.StepsLeft = b - 1
	n = Fn4609(m, aD&-8+24)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aE = n + 16
	if aD != 0 {
		goto cd
	}
ce:
	lV = 0
	*(*uint8)(unsafe.Add(a, uint32(f0+n+ec))) = uint8(lV)
	f1 = o - bn
	bo = f + f1 + E + 3
	m.StepsLeft = b - 1
	j = Fn4609(m, bo&-8+24)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	cS = j + 16
	if bo != 0 {
		goto cf
	}
cg:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f1+j+f+E+19))) = uint8(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aF = f2
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != f3 {
		goto ci
	}
cj:
	if base.B2i32(uint32(f3) <= uint32(aF)) == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ah = Fn4116(m, n)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto b
	}
	if ah == 0 {
		goto ck
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+19)))
	if l4&16 == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cL + 6
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+19)))
	if l6&1 == 0 {
		goto ab
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+172))
	if f6 == 0 {
		goto ab
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[7]))
	f7 = *(*int32)(unsafe.Add(a, uint32(l7+f6)))
	if f7 != 0 {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	l8 = Fn2839(m, ah)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto b
	}
	bp = l8
ac:
	f9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f9 == 0 {
		goto co
	}
	cT = f9
cp:
	cU = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	mc = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(cU+(mc|cT)<<2)))
	if ga == -1 {
		goto ad
	}
	cV = ga + cU
	gb = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	if gb == j {
		cX = cV
		goto ae
	}
	bq = cV
	br = gb
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if base.B2i32(br == 0)|base.B2i32(md != cT) != 0 {
		goto af
	}
	gc = *(*int32)(unsafe.Add(a, uint32(br)+12))
	me = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gc != me {
		goto af
	}
	m.StepsLeft = b - 1
	mf = Fn6131(m, br+16, j+16, gc)
	a = m.M
	b = m.StepsLeft
	if mf == 0 {
		cX = bq
		goto ae
	}
af:
	gd = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if gd == -1 {
		goto ad
	}
	cW = gd + cU
	ge = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	if ge != j {
		bq = cW
		br = ge
		goto cq
	}
	cX = cW
ae:
	cY = cX
cr:
	if cY == 0 {
		goto cs
	}
	O = *(*int32)(unsafe.Add(a, uint32(cY)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(O)+12)))
	if mh&64 != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = cS
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aE
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8481898, d+208)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto b
	}
q:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if mj&64 != 0 {
		goto ag
	}
	mk = *(*int32)(unsafe.Add(a, uint32(n)))
	gf = mk - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto b
	}
ag:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if mm&64 != 0 {
		c = e
		goto a
	}
	mn = *(*int32)(unsafe.Add(a, uint32(j)))
	gg = mn - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = gg
	if gg != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto b
	}
	c = e
	goto a
cu:
	a2 = f + aa + at
	a3 = a2 + 4
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ki != 34 {
		goto cv
	}
	eZ = a2 + 5
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if kj != 58 {
		goto cw
	}
	e0 = d5 + 4
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	if base.B2i32(e1 == 0)|base.B2i32(e1 == 92) != 0 {
		c = h
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	g = m.T0[kk].(func(*base.Module, int32, int32, int32) int32)(m, e0, aa, 0)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(l3)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+12))
	if kn != 0 {
		goto E
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ko&32 == 0 {
		goto E
	}
	kp = *(*int32)(unsafe.Add(a, _consts[9]))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(kp) <= uint32(int32(uint32(e2-1)>>2)) {
		goto E
	}
	kq = *(*int32)(unsafe.Add(a, _consts[7]))
	e3 = *(*int32)(unsafe.Add(a, uint32(kq+e2)))
	if e3 != 0 {
		gV = e3
		goto W
	}
E:
	m.StepsLeft = b - 1
	i = Fn4417(m, g, 0)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	if a4 == 0 {
		goto l
	}
	kt = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if kt != 0 {
		goto cx
	}
cy:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if kA&64 != 0 {
		goto ah
	}
	kB = *(*int32)(unsafe.Add(a, uint32(i)))
	fb = kB - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto b
	}
ah:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != fc {
		goto cA
	}
cB:
	if base.B2i32(uint32(fc) <= uint32(ay)) == 0 {
		goto cC
	}
	kG = *(*int32)(unsafe.Add(a, _consts[5]))
	k = kG
	t = 1
	goto f
cD:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if kh != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
F:
	kf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kf
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	if eX&65280 == 0 {
		goto d
	}
	eY = 1
	kg = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = kg + eY
	c = eY
	goto a
cE:
	j2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ac = *(*int32)(unsafe.Add(a, uint32(j2)+16))
	if ac == 0 {
		a1 = e
		goto G
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if j3&4 != 0 {
		goto cF
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	j7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	eU = eT + (j7|l)<<2
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV == -1 {
		goto H
	}
	aZ = eV + eT
	j8 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if l == j8 {
		goto cH
	}
cI:
	eU = aZ + 12
	goto cG
cJ:
	eR = f + 3
	if uint32(aY) < 58 {
		goto cK
	}
	if aY == 73 {
		bW = eR
		goto R
	}
	c = e
	goto a
I:
	eQ = ct + f
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+1)))
	if 9 < uint32((j1-48)&255) {
		c = e
		goto a
	}
	i3 = eQ + 1
	goto P
cL:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 47 < uint32(aY) {
		goto cJ
	}
	if aY != 46 {
		c = e
		goto a
	}
	ct = 3
	goto I
a4:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if j0 != 58 {
		c = e
		goto a
	}
	eP = f + 2
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32(I) <= 44 {
		goto cM
	}
	if I == 45 {
		goto U
	}
	if 10 <= uint32((I-48)&255) {
		c = e
		goto a
	}
	bU = eP
	goto S
a3:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jX != 58 {
		c = e
		goto a
	}
	aX = f + 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32(C) <= 47 {
		goto cN
	}
	if uint32(C) <= 73 {
		goto cO
	}
	if C != 78 {
		c = e
		goto a
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if jY != 65 {
		c = e
		goto a
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if jZ != 78 {
		c = e
		goto a
	}
	dS = f + 4
	goto Q
aZ:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jW != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 2
	goto O
a7:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jS != 58 {
		c = e
		goto a
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jT-48)&255) {
		c = e
		goto a
	}
	eL = f + 2
	cp = 0
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp+f+3))))
	if uint32(cq) < 48 {
		c = e
		goto a
	}
	aW = cp + 1
	if uint32(cq) < 58 {
		cp = aW
		goto cP
	}
	if cq != 58 {
		c = e
		goto a
	}
	cr = aW + f
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(cr+3))))
	if jU != 34 {
		c = e
		goto a
	}
	cs = eL
	p = 0
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if uint32((eM-48)&255) <= 9 {
		goto cR
	}
	if uint32(p) <= uint32(l2-f-aW-4) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eL
	c = e
	goto a
a6:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jI != 58 {
		c = e
		goto a
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jJ-48)&255) {
		c = e
		goto a
	}
	ck = f + 3
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if uint32(cl) < 48 {
		c = e
		goto a
	}
	ez = ck + 1
	if uint32(cl) < 58 {
		ck = ez
		goto cS
	}
	if cl != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ez
	if l3 == 0 {
		c = e
		goto a
	}
	cm = f + 2
	aU = 0
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if uint32((eA-48)&255) <= 9 {
		goto cU
	}
	if aU == 0 {
		c = e
		goto a
	}
	eB = aU - 1
	eC = 0
	jK = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = jK + 28
	aw = eB
	cn = eB<<2 + 8
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 0
	if base.B2i32(G == eD)|base.B2i32(aw < 1018) != 0 {
		goto cW
	}
	jL = *(*int32)(unsafe.Add(a, uint32(G)))
	if jL == 1018 {
		goto cX
	}
	eE = 1
cY:
	eF = 0
	if base.B2i32(eE == eF)|base.B2i32(aw < eF) != 0 {
		H = eC
		goto ai
	}
	jM = *(*int32)(unsafe.Add(a, uint32(G)))
	if jM <= aw {
		H = eC
		goto ai
	}
	jN = *(*int32)(unsafe.Add(a, uint32(G+cn)))
	H = jN
ai:
	if base.B2i32(H == 0)|base.B2i32(l0 == H) != 0 {
		c = e
		goto a
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if eG == 10 {
		goto cZ
	}
	aV = H
	eI = eG
c0:
	if eI&255 != 8 {
		c = e
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(aV)))
	jQ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = co
	if eJ&65280 == 0 {
		goto d
	}
	eK = 1
	jR = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = jR + eK
	c = eK
	goto a
a2:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jG != 58 {
		c = e
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32(cj) < 48 {
		c = e
		goto a
	}
	if cj == 48 {
		goto cD
	}
	if 50 <= uint32(cj) {
		c = e
		goto a
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if jH != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto d
a1:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jy != 58 {
		c = e
		goto a
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jz-48)&255) {
		c = e
		goto a
	}
	es = 4
	ce = f + es
	et = l2 - f - es
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce-1))))
	if uint32(cf) < 48 {
		c = e
		goto a
	}
	eu = 1
	cg = ce + eu
	ev = et - eu
	if uint32(cf) < 58 {
		ce = cg
		et = ev
		goto c1
	}
	if cf != 58 {
		c = e
		goto a
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cg-1))))
	if jA != 123 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn1278(m, f+2)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cg
	jC = base.I32_div_s(ev, int32(2))
	if base.B2i32(l3 == 0)|base.B2i32(33554431 < uint32(av))|base.B2i32(jC < av) != 0 {
		c = e
		goto a
	}
	if av == 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	ew = Fn4431(m, av)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ew
	m.StepsLeft = b - 1
	Fn4435(m, ew)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(l3)))
	ey = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+24))
	if base.B2i32(ci <= 0)|base.B2i32(ey < ci) != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = ci
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8470986, d+224)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto b
	}
	c = e
	goto a
a0:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jv != 58 {
		c = e
		goto a
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jw-48)&255) {
		c = e
		goto a
	}
	em = f + 2
	en = 4
	ca = f + en
	eo = l2 - f - en
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca-1))))
	if uint32(cb) < 48 {
		c = e
		goto a
	}
	ep = 1
	eq = eo - ep
	cc = ca + ep
	if uint32(cb) < 58 {
		ca = cc
		eo = eq
		goto c2
	}
	if cb != 58 {
		c = e
		goto a
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(cc-1))))
	if jx != 34 {
		c = e
		goto a
	}
	cd = em
	B = 0
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if uint32((er-48)&255) <= 9 {
		goto c4
	}
	if uint32(B) <= uint32(eq) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = em
	c = e
	goto a
N:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jn != 58 {
		c = e
		goto a
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jo-48)&255) {
		c = e
		goto a
	}
	b6 = f + 3
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if uint32(b7) < 48 {
		c = e
		goto a
	}
	ee = b6 + 1
	if uint32(b7) < 58 {
		b6 = ee
		goto c5
	}
	if b7 != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ee
	if l3 == 0 {
		c = e
		goto a
	}
	b8 = f + 2
	aT = 0
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32((ef-48)&255) <= 9 {
		goto c7
	}
	if aT == 0 {
		c = e
		goto a
	}
	eg = aT - 1
	eh = 0
	jp = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = jp + 28
	au = eg
	b9 = eg<<2 + 8
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = 0
	if base.B2i32(F == ei)|base.B2i32(au < 1018) != 0 {
		goto c9
	}
	jq = *(*int32)(unsafe.Add(a, uint32(F)))
	if jq == 1018 {
		goto da
	}
	ej = 1
db:
	ek = 0
	if base.B2i32(ej == ek)|base.B2i32(au < ek) != 0 {
		l = eh
		goto aj
	}
	jr = *(*int32)(unsafe.Add(a, uint32(F)))
	if jr <= au {
		l = eh
		goto aj
	}
	js = *(*int32)(unsafe.Add(a, uint32(F+b9)))
	l = js
aj:
	if base.B2i32(l == 0)|base.B2i32(l0 == l) != 0 {
		c = e
		goto a
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ju != 10 {
		goto cE
	}
	el = *(*int32)(unsafe.Add(a, uint32(l)))
	if el+8 != l0 {
		ax = el
		goto F
	}
	c = e
	goto a
aX:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ja == 82 {
		goto N
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l3)))
	d2 = *(*int32)(unsafe.Add(a, uint32(jb)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d3 == 1018 {
		goto dc
	}
	bZ = d2
	b0 = d3
dd:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(bZ+b0<<2+8))) = l0
	goto aY
dc:
	m.StepsLeft = b - 1
	as = Fn4601(m, 4080)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc == 0 {
		*(*int64)(unsafe.Add(a, uint32(as))) = 0
		jd = *(*int32)(unsafe.Add(a, uint32(l3)))
		je = *(*int32)(unsafe.Add(a, uint32(jd)))
		*(*int32)(unsafe.Add(a, uint32(je)+4)) = as
		jf = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(jf))) = as
		jg = *(*int32)(unsafe.Add(a, uint32(as)))
		bZ = as
		b0 = jg
		goto dd
	}
b:
	m.StepsLeft = b
	return 0
a5:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jk != 58 {
		c = e
		goto a
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jl-48)&255) {
		c = e
		goto a
	}
	d9 = f + 2
	b3 = 0
	ea = 12
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+f+3))))
	if uint32(b4) < 48 {
		c = e
		goto a
	}
	eb = 1
	ec = ea - eb
	E = b3 + eb
	if uint32(b4) < 58 {
		b3 = E
		ea = ec
		goto de
	}
	if b4 != 58 {
		c = e
		goto a
	}
	ab = E + f
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ab+3))))
	if base.B2i32(l3 == 0)|base.B2i32(jm != 34) != 0 {
		c = e
		goto a
	}
	b5 = d9
	o = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if uint32((ed-48)&255) <= 9 {
		goto dg
	}
	if uint32(o-1) < uint32(l2-f-E-4) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d9
	c = e
	goto a
M:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jh != 58 {
		c = e
		goto a
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((ji-58)&255) < 246 {
		c = e
		goto a
	}
	b1 = e
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = b1 + 1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+b1+3))))
	if 245 < uint32((d4-58)&255) {
		b1 = at
		goto dh
	}
	h = 0
	if 11 <= uint32((d4-48)&255) {
		c = h
		goto a
	}
	d5 = f + at
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(d5+3))))
	if base.B2i32(l3 == 0)|base.B2i32(jj != 34) != 0 {
		c = h
		goto a
	}
	d6 = f + 2
	b2 = d6
	aa = 0
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if uint32((d7-48)&255) <= 9 {
		goto dj
	}
	d8 = l2 - f
	if uint32(aa-1) < uint32(d8-at-4) {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d6
	c = h
	goto a
dj:
	b2 = b2 + 1
	aa = aa*10 + d7 - 48
	goto di
dg:
	b5 = b5 + 1
	o = o*10 + ed - 48
	goto df
c7:
	b8 = b8 + 1
	aT = aT*10 + ef - 48
	goto c6
da:
	jt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	F = jt
	au = au - 1018
	b9 = b9 - 4072
	goto c8
c9:
	ej = base.B2i32(F != ei)
	goto db
c4:
	cd = cd + 1
	B = B*10 + er - 48
	goto c3
cU:
	cm = cm + 1
	aU = aU*10 + eA - 48
	goto cT
cX:
	jO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	G = jO
	aw = aw - 1018
	cn = cn - 4072
	goto cV
cW:
	eE = base.B2i32(G != eD)
	goto cY
cZ:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+16)))
	aV = eH + 8
	eI = jP
	goto c0
cR:
	cs = cs + 1
	p = p*10 + eM - 48
	goto cQ
cN:
	if uint32(C) <= 44 {
		goto dk
	}
	switch C - 45 {
	case 0:
		goto cL
	default:
		ct = 2
		goto I
	case 2:
		c = e
		goto a
	}
dk:
	if C != 43 {
		c = e
		goto a
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if eO == 46 {
		ct = 3
		goto I
	}
	if 9 < uint32((eO-48)&255) {
		c = e
		goto a
	}
	dX = f + 3
	goto D
cO:
	if uint32(C) < 58 {
		dX = aX
		goto D
	}
	if C != 73 {
		c = e
		goto a
	}
	bW = aX
	goto R
cM:
	if I != 43 {
		c = e
		goto a
	}
	goto U
cK:
	dX = eR
	goto D
G:
	m.StepsLeft = b - 1
	J = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 111669149697
	re = *(*int64)(unsafe.Add(a, uint32(l)))
	kc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = eW
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = kc
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = re
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if a1 == eW {
		ax = J
		goto F
	}
	m.StepsLeft = b - 1
	Fn2964(m, J+24, a1)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto b
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = ke
	goto F
dl:
	if a0 == 0 {
		a1 = e
		goto G
	}
	ka = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = ka
	goto G
J:
	goto dl
H:
	a0 = 0
	goto J
cF:
	j4 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if uint32(j4) <= uint32(l) {
		goto H
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	eS = j5 + l<<4
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+8)))
	if j6 != 0 {
		a0 = eS
		goto J
	}
	goto H
cH:
	j9 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if j9 == 0 {
		a0 = aZ
		goto J
	}
	goto cI
cv:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	c = h
	goto a
cw:
	*(*int32)(unsafe.Add(a, uint32(l1))) = eZ
	c = h
	goto a
l:
	fi = *(*int32)(unsafe.Add(a, _consts[10]))
	fj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fj == 0 {
		goto dm
	}
	cA = fj
dn:
	cB = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	kQ = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(cB+(kQ|cA)<<2)))
	if fk == -1 {
		goto ak
	}
	cC = fk + cB
	fl = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	if fl == i {
		cE = cC
		goto al
	}
	a8 = cC
	a9 = fl
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if base.B2i32(a9 == 0)|base.B2i32(kR != cA) != 0 {
		goto am
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fm != kS {
		goto am
	}
	m.StepsLeft = b - 1
	kT = Fn6131(m, a9+16, i+16, fm)
	a = m.M
	b = m.StepsLeft
	if kT == 0 {
		cE = a8
		goto al
	}
am:
	fn = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if fn == -1 {
		goto ak
	}
	cD = fn + cB
	fo = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	if fo != i {
		a8 = cD
		a9 = fo
		goto do
	}
	cE = cD
al:
	cF = cE
dp:
	if cF == 0 {
		goto an
	}
	ba = *(*int32)(unsafe.Add(a, uint32(cF)))
	kU = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if kU&12 != 8 {
		goto an
	}
	cG = 0
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if kV&64 != 0 {
		k = ba
		t = cG
		goto f
	}
	kW = *(*int32)(unsafe.Add(a, uint32(i)))
	fp = kW - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fp
	if fp == 0 {
		gT = ba
		gU = cG
		goto X
	}
	k = ba
	t = cG
	goto f
dq:
	kH = *(*int32)(unsafe.Add(a, uint32(l3)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	if kI == 0 {
		goto l
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if kJ&32 == 0 {
		goto l
	}
	kK = *(*int32)(unsafe.Add(a, _consts[9]))
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(kK) <= uint32(int32(uint32(fg-1)>>2)) {
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, _consts[7]))
	a7 = *(*int32)(unsafe.Add(a, uint32(kL+fg)))
	if a7 == 0 {
		goto l
	}
	cz = 0
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if kM&64 != 0 {
		k = a7
		t = cz
		goto f
	}
	kN = *(*int32)(unsafe.Add(a, uint32(i)))
	fh = kN - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fh
	if fh != 0 {
		k = a7
		t = cz
		goto f
	}
	gT = a7
	gU = cz
	goto X
cx:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e4 == 0 {
		goto dr
	}
	cu = e4
ds:
	cv = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	kw = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(cv+(kw|cu)<<2)))
	if e5 == -1 {
		goto ao
	}
	cw = e5 + cv
	e6 = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	if e6 == i {
		cy = cw
		goto ap
	}
	a5 = cw
	a6 = e6
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if base.B2i32(a6 == 0)|base.B2i32(kx != cu) != 0 {
		goto aq
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e7 != ky {
		goto aq
	}
	m.StepsLeft = b - 1
	kz = Fn6131(m, a6+16, i+16, e7)
	a = m.M
	b = m.StepsLeft
	if kz == 0 {
		cy = a5
		goto ap
	}
aq:
	e8 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if e8 == -1 {
		goto ao
	}
	cx = e8 + cv
	e9 = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	if e9 != i {
		a5 = cx
		a6 = e9
		goto dt
	}
	cy = cx
ap:
	fa = cy
du:
	if fa != 0 {
		goto dq
	}
	goto cy
dr:
	m.StepsLeft = b - 1
	ku = Fn4509(m, i)
	a = m.M
	b = m.StepsLeft
	kv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cu = kv
	goto ds
ao:
	fa = 0
	goto du
cA:
	fd = 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ay+(g+16)))))
	kD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fe)>>3)&28)+uint32(_consts[11])))
	if int32(uint32(kD)>>(uint(fe)%32))&fd != 0 {
		ay = ay + fd
		goto cz
	}
	goto cB
cC:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if kE&64 != 0 {
		c = h
		goto a
	}
	kF = *(*int32)(unsafe.Add(a, uint32(g)))
	ff = kF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ff
	if ff != 0 {
		c = h
		goto a
	}
	v = h
	goto e
an:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if kX&32 != 0 {
		goto ar
	}
	fq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = 0
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != fq {
		goto dw
	}
dx:
	if uint32(fq) <= uint32(az) {
		goto ar
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if kZ&64 != 0 {
		goto as
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(i)))
	ft = k0 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto b
	}
as:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if k2&64 != 0 {
		c = h
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(g)))
	fu = k3 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fu
	if fu == 0 {
		v = h
		goto e
	}
	c = h
	goto a
dm:
	m.StepsLeft = b - 1
	kO = Fn4509(m, i)
	a = m.M
	b = m.StepsLeft
	kP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cA = kP
	goto dn
ak:
	cF = 0
	goto dp
ar:
	k4 = 11248100
	k5 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = k5 + 1
	m.StepsLeft = b - 1
	fv = Fn4115(m, g, i, 0)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto b
	}
	k7 = 11248100
	k8 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = k8 - 1
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if k9&64 != 0 {
		goto at
	}
	la = *(*int32)(unsafe.Add(a, uint32(i)))
	fw = la - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fw
	if fw != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto b
	}
at:
	lc = *(*int32)(unsafe.Add(a, _consts[4]))
	if lc != 0 {
		goto dy
	}
	if fv != 0 {
		gV = fv
		goto W
	}
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	if r != 0 {
		goto dz
	}
dA:
	lg = *(*int32)(unsafe.Add(a, _consts[5]))
	k = lg
	t = 1
	goto f
dw:
	fr = 1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(az+(g+16)))))
	kY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fs)>>3)&28)+uint32(_consts[11])))
	if int32(uint32(kY)>>(uint(fs)%32))&fr != 0 {
		az = az + fr
		goto dv
	}
	goto dx
dy:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ld&64 != 0 {
		c = h
		goto a
	}
	le = *(*int32)(unsafe.Add(a, uint32(g)))
	fx = le - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	if fx == 0 {
		v = h
		goto e
	}
	c = h
	goto a
dB:
	if r&3 == 0 {
		ad = r
		goto r
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if lh == 0 {
		goto dC
	}
	bb = r + 1
	if bb&3 == 0 {
		ad = bb
		goto r
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if li == 0 {
		aA = bb
		goto s
	}
	bc = r + 2
	if bc&3 == 0 {
		ad = bc
		goto r
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if lj == 0 {
		aA = bc
		goto s
	}
	fy = 3
	bd = r + fy
	if bd&fy == 0 {
		ad = bd
		goto r
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if lk == 0 {
		aA = bd
		goto s
	}
	cH = r + 4
	if cH&3 != 0 {
		aA = cH
		goto s
	}
	ad = cH
r:
	fz = ad - 5
	fA = ad - 4
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = 4
	fC = fz + fB
	cI = fA + fB
	fD = *(*int32)(unsafe.Add(a, uint32(cI)))
	fE = -2139062144
	if (16843008-fD|fD)&fE == fE {
		fz = fC
		fA = cI
		goto dD
	}
	fF = fC
	cJ = cI
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = 1
	fH = fF + fG
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if ll != 0 {
		fF = fH
		cJ = cJ + fG
		goto dE
	}
	aA = fH
s:
	ae = aA - r
dF:
	m.StepsLeft = b - 1
	aB = Fn4609(m, ae&-8+24)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aB))) = 94489280513
	fI = aB + 16
	if ae != 0 {
		goto dG
	}
dH:
	ln = 0
	*(*uint8)(unsafe.Add(a, uint32(fI+ae))) = uint8(ln)
	lo = 11248100
	lp = *(*int32)(unsafe.Add(a, _consts[12]))
	fJ = 262
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = fJ
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = g
	lq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, _consts[12])) = lp + 1
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = aB
	if lq&64 != 0 {
		goto dI
	}
	fK = fJ
dJ:
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = fK
	fL = d + 264
	m.StepsLeft = b - 1
	lr = Fn4108(m, 0, d+280, fL, 1, d+240)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto b
	}
	lt = 11248100
	lu = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = lu - 1
	m.StepsLeft = b - 1
	Fn4337(m, fL)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto b
	}
	lw = *(*int32)(unsafe.Add(a, _consts[4]))
	if lw != 0 {
		goto dK
	}
	lB = 11248100
	lC = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = lC + 1
	m.StepsLeft = b - 1
	cK = Fn4116(m, g)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto b
	}
	if cK == 0 {
		goto dL
	}
	fN = cK
dM:
	lH = 11248100
	lI = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = lI - 1
	m.StepsLeft = b - 1
	Fn4337(m, d+280)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto b
	}
	k = fN
	t = base.B2i32(cK == 0)
	goto f
dz:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if lf != 0 {
		goto dB
	}
	goto dA
dC:
	ae = 0
	goto dF
dG:
	base.MemoryCopy(m, fI, r, ae)
	goto dH
dI:
	fK = 6
	goto dJ
dK:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if lx&64 != 0 {
		goto au
	}
	ly = *(*int32)(unsafe.Add(a, uint32(g)))
	fM = ly - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fM
	if fM != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto b
	}
au:
	m.StepsLeft = b - 1
	Fn4337(m, d+280)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto b
	}
	c = h
	goto a
dL:
	lE = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = lE + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8439769, d+128)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto b
	}
	lG = *(*int32)(unsafe.Add(a, _consts[5]))
	fN = lG
	goto dM
b4:
	*(*int32)(unsafe.Add(a, uint32(l1))) = fO
	c = e
	goto a
b5:
	*(*int32)(unsafe.Add(a, uint32(l1))) = fP
	c = e
	goto a
b6:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if lM == 58 {
		goto dN
	}
	bf = o - 1
	cM = 0
	bg = ab + 5
	if base.B2i32(bg&3 == cM)|base.B2i32(bf == cM) != 0 {
		L = bg
		N = bf
		aC = base.B2i32(bf != cM)
		goto p
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if lN == 58 {
		af = bg
		ag = bf
		goto k
	}
	bh = o - 2
	cN = 0
	bi = ab + 6
	if base.B2i32(bi&3 == cN)|base.B2i32(bh == cN) != 0 {
		L = bi
		N = bh
		aC = base.B2i32(bh != cN)
		goto p
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if lO == 58 {
		af = bi
		ag = bh
		goto k
	}
	fQ = 3
	bj = o - fQ
	cO = 0
	bk = ab + 7
	if base.B2i32(bk&fQ == cO)|base.B2i32(bj == cO) != 0 {
		L = bk
		N = bj
		aC = base.B2i32(bj != cO)
		goto p
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if lP == 58 {
		af = bk
		ag = bj
		goto k
	}
	fR = o - 4
	L = ab + 8
	N = fR
	aC = base.B2i32(fR != 0)
	goto p
dN:
	af = K
	ag = o
	goto k
b7:
	bl = L
	cP = N
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bl)))
	fS = lR ^ 976894522
	fT = -2139062144
	if (16843008-fS|fS)&fT != fT {
		af = bl
		ag = cP
		goto k
	}
	fU = 4
	fV = bl + fU
	cQ = cP - fU
	if 3 < uint32(cQ) {
		bl = fV
		cP = cQ
		goto dO
	}
	fW = fV
	cR = cQ
	goto b8
ca:
	bn = bm
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = o
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8560597, d+144)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto b
	}
	c = e
	goto a
cd:
	base.MemoryCopy(m, aE, K, aD)
	goto ce
cf:
	base.MemoryCopy(m, cS, K+aD+1, bo)
	goto cg
ct:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if mp&64 != 0 {
		goto av
	}
	mq = *(*int32)(unsafe.Add(a, uint32(n)))
	gh = mq - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = gh
	if gh != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto b
	}
av:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ms&64 != 0 {
		goto aw
	}
	mt = *(*int32)(unsafe.Add(a, uint32(j)))
	gi = mt - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = gi
	if gi != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto b
	}
aw:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if mv == 11 {
		goto dP
	}
dQ:
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	mz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mz
	*(*int32)(unsafe.Add(a, uint32(l0))) = cZ
	if gj&65280 == 0 {
		goto d
	}
	gk = 1
	mA = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mA + gk
	c = gk
	goto a
ci:
	f4 = 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+(n+16)))))
	lX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f5)>>3)&28)+uint32(_consts[11])))
	if int32(uint32(lX)>>(uint(f5)%32))&f4 != 0 {
		aF = aF + f4
		goto ch
	}
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = aE
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8496657, d+160)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto b
	}
	goto q
cl:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = aE
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8461024, d+176)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto b
	}
	goto q
ab:
	bp = ah + 128
	goto ac
cm:
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	if f8 != 0 {
		bp = f8
		goto ac
	}
	goto cn
co:
	m.StepsLeft = b - 1
	ma = Fn4509(m, j)
	a = m.M
	b = m.StepsLeft
	mb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cT = mb
	goto cp
ad:
	cY = 0
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = cS
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = aE
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8427248, d+192)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto b
	}
	goto q
dP:
	mw = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.StepsLeft = b - 1
	mx = Fn4107(m, O, mw)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto b
	}
	if mx == -1 {
		c = e
		goto a
	}
	goto dQ
b0:
	if uint32(l2) <= uint32(s) {
		goto Y
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if gn != 92 {
		gs = s
		gt = gn
		goto ax
	}
	gp = 0
	bt = gp
	bu = gp
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == 2 {
		gs = s + 2
		gt = bt
		goto ax
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+(s+1)))))
	gq = bv - 48
	if uint32(gq&255) <= 9 {
		goto dS
	}
	gr = bt<<4 + bv
	if uint32((bv-97)&255) <= 5 {
		c0 = gr - 87
		goto ay
	}
	if 5 < uint32((bv-65)&255) {
		goto Y
	}
	c0 = gr - 55
ay:
	bt = c0
	bu = bu + 1
	goto dR
ax:
	*(*uint8)(unsafe.Add(a, uint32(bs+gm))) = uint8(gt)
	gu = 1
	s = gs + gu
	bs = bs + gu
	goto bZ
dS:
	c0 = gq | bt<<4
	goto ay
b1:
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	c = e
	goto a
b2:
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	c = e
	goto a
dT:
	gK = *(*int32)(unsafe.Add(a, uint32(l3)))
	nd = *(*int32)(unsafe.Add(a, uint32(gK)+20))
	*(*int32)(unsafe.Add(a, uint32(gK)+20)) = nd - 1
	c = e
	goto a
t:
	goto dT
m:
	m.StepsLeft = b - 1
	na = Fn1275(m, aI, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto b
	}
	if na == 0 {
		goto t
	}
	if bw == 1 {
		goto az
	}
	nc = *(*int32)(unsafe.Add(a, uint32(l1)))
	gI = nc - 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if base.B2i32(gJ == 59)|base.B2i32(gJ == 125) != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gI
	goto t
u:
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	aH = Fn4468(m, ex, m6)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto b
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if m8 == 1 {
		aI = aH
		goto m
	}
	m.StepsLeft = b - 1
	Fn1279(m, l3, aH)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 1
	aI = aH
	goto m
bX:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = gw
	gx = d + 320
	m.StepsLeft = b - 1
	mI = Fn1275(m, gx, l1, l2, gw)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto b
	}
	if mI == 0 {
		goto dU
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+328)))
	switch mL - 4 {
	case 0:
		goto dV
	default:
	case 2:
		goto dW
	}
	m.StepsLeft = b - 1
	Fn4337(m, d+320)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto b
	}
	goto t
dU:
	m.StepsLeft = b - 1
	Fn4337(m, gx)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto b
	}
	goto t
dW:
	P = *(*int32)(unsafe.Add(a, uint32(d)+320))
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(P)+16)))
	if 57 < c1 {
		bz = P
		goto v
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if c1 <= 47 {
		goto dX
	}
dY:
	bx = P + 16
	gy = d + 296
	aG = 0
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	c3 = base.B2i32(mO == 45)
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(bx+c3))))
	if base.B2i32(c4 == 48)&base.B2i32(2 <= uint32(c2)) != 0 {
		aj = aG
		goto h
	}
	gz = c2 - c3
	gA = 10
	if base.B2i32(gA < gz)|base.B2i32(gz == gA)&base.B2i32(51 <= c4) != 0 {
		aj = aG
		goto h
	}
	ai = c4 - 48
	by = c3 + 1
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = ai
	if c2 == by {
		goto d0
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(bx+by))))
	gB = (mQ - 48) & 255
	if 9 < uint32(gB) {
		aj = aG
		goto h
	}
	ai = ai*10 + gB
	by = by + 1
	goto dZ
dV:
	mM = *(*int32)(unsafe.Add(a, uint32(d)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = mM
	goto u
d1:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+329)))
	if mZ == 0 {
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m0 = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = m0 - 1
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	if gF != 0 {
		goto u
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m.StepsLeft = b - 1
	Fn4610(m, m1)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	ak = Fn4457(m, ex, bz)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto b
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if mT != 1 {
		goto d2
	}
d3:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+329)))
	if mV == 0 {
		aI = ak
		goto m
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)+320))
	mW = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = mW - 1
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
	if gD != 0 {
		aI = ak
		goto m
	}
	mX = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m.StepsLeft = b - 1
	Fn4610(m, mX)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto b
	}
	aI = ak
	goto m
dX:
	if c1 != 45 {
		bz = P
		goto v
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if uint32((mN-58)&255) < 246 {
		bz = P
		goto v
	}
	goto dY
d4:
	if aj != 0 {
		goto d1
	}
	mR = *(*int32)(unsafe.Add(a, uint32(d)+320))
	bz = mR
	goto v
h:
	goto d4
d0:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if mP == 45 {
		goto d5
	}
	if ai < 0 {
		aj = aG
		goto h
	}
d6:
	aj = 1
	goto h
d5:
	if ai-1 < 0 {
		aj = aG
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0 - ai
	goto d6
d2:
	m.StepsLeft = b - 1
	Fn1279(m, l3, ak)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 1
	goto d3
az:
	bw = bw - 1
	goto bW
bO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = gL
	c = e
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(l1))) = gM
	c = e
	goto a
bQ:
	ng = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	gO = m.T0[ng].(func(*base.Module, int32, int32, int32) int32)(m, gN, p, 0)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gO
	ni = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	if ni&64 != 0 {
		goto d7
	}
	gP = 262
d8:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gP
	goto d
d7:
	gP = 6
	goto d8
bR:
	m.StepsLeft = b - 1
	aJ = Fn4609(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 94489280513
	gQ = aJ + 16
	if p != 0 {
		goto d9
	}
ea:
	nk = 0
	*(*uint8)(unsafe.Add(a, uint32(gQ+p))) = uint8(nk)
	bA = aJ
	goto Z
d9:
	base.MemoryCopy(m, gQ, gN, p)
	goto ea
bS:
	nl = *(*int32)(unsafe.Add(a, _consts[15]))
	bA = nl
	goto Z
bT:
	gR = 6
	goto bU
bq:
	nt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = nt + 16
	gW = 0
	m.StepsLeft = b - 1
	nu = Fn2795(m, gW, gW, 8500281, d+112)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto b
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nw&64 != 0 {
		c = h
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(g)))
	gX = nx - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gX
	if gX == 0 {
		v = h
		goto e
	}
	c = h
	goto a
br:
	m.StepsLeft = b - 1
	al = Fn1280(m, a2+6, l1)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2-aK < 2 {
		w = h
		goto g
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if nz != 58 {
		w = h
		goto g
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1)))
	if nA != 123 {
		goto eb
	}
	bB = aK + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = bB
	gY = l2 - bB
	gZ = 0
	if base.B2i32(al < gY)&base.B2i32(gZ <= al) == gZ {
		goto ec
	}
	g0 = bB + al
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	if nC != 125 {
		goto ed
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+264))
	if g1 == 0 {
		goto ee
	}
	m.StepsLeft = b - 1
	nH = m.T0[g1].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, k, bB, al, l3)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto b
	}
	if nH != 0 {
		w = h
		goto g
	}
ef:
	c8 = 1
	nJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = nJ + al + c8
	if t == 0 {
		w = c8
		goto g
	}
	m.StepsLeft = b - 1
	Fn842(m, l0, g)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto b
	}
	w = c8
g:
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nL&64 != 0 {
		c = w
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(g)))
	g2 = nM - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = g2
	if g2 == 0 {
		v = w
		goto e
	}
	c = w
	goto a
eb:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK + 1
	w = h
	goto g
ec:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gY
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8403309, d+16)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto b
	}
	w = h
	goto g
ed:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g0
	w = h
	goto g
ee:
	nD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = nD + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8440511, d)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	nF = Fn2846(m, l0, k)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto b
	}
	goto ef
bs:
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8516518, 0)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto b
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nO&64 != 0 {
		c = h
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(g)))
	g3 = nP - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = g3
	if g3 == 0 {
		v = h
		goto e
	}
	c = h
	goto a
bt:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nS&64 != 0 {
		c = h
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(g)))
	g5 = nT - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = g5
	if g5 == 0 {
		v = h
		goto e
	}
	c = h
	goto a
bu:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nV&64 != 0 {
		c = h
		goto a
	}
	nW = *(*int32)(unsafe.Add(a, uint32(g)))
	g6 = nW - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if g6 == 0 {
		v = h
		goto e
	}
	c = h
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC + 1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nY&64 != 0 {
		c = h
		goto a
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(g)))
	g7 = nZ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = g7
	if g7 == 0 {
		v = h
		goto e
	}
	c = h
	goto a
bw:
	n0 = *(*int32)(unsafe.Add(a, uint32(k)+232))
	c9 = base.B2i32(n0 != 0)
	goto bx
by:
	n2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = n2 + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8564135, d+96)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto b
	}
	da = 0
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if n4&64 != 0 {
		c = da
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(g)))
	g9 = n5 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = g9
	if g9 == 0 {
		v = da
		goto e
	}
	c = da
	goto a
bz:
	db = 0
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if n8&64 != 0 {
		c = db
		goto a
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ha = n9 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ha
	if ha == 0 {
		v = db
		goto e
	}
	c = db
	goto a
bA:
	m.StepsLeft = b - 1
	Fn842(m, l0, g)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto b
	}
	goto bB
bC:
	hc = 0
	if 33554431 < uint32(D) {
		c = hc
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn4431(m, D)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = aL
	m.StepsLeft = b - 1
	Fn4435(m, aL)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l3)))
	hd = *(*int32)(unsafe.Add(a, uint32(dc)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	he = 0
	if base.B2i32(dd <= he)|base.B2i32(hd < dd) == he {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dc)+20)) = hd + 1
	bD = D
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bD {
		goto ei
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l3)))
	oD = *(*int32)(unsafe.Add(a, uint32(hp)+20))
	*(*int32)(unsafe.Add(a, uint32(hp)+20)) = oD - 1
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if oE == 10 {
		goto ej
	}
	bH = l0
ek:
	hq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hq != 0 {
		goto el
	}
	R = 0
em:
	dm = *(*int32)(unsafe.Add(a, uint32(bH)))
	oL = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = oL
	*(*int32)(unsafe.Add(a, uint32(R))) = dm
	if hw&65280 != 0 {
		goto en
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 2
	rf = *(*int64)(unsafe.Add(a, uint32(d)+300))
	*(*int64)(unsafe.Add(a, uint32(R)+20)) = rf
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aL
	hx = 0
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dn) {
		c = hx
		goto a
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if oN != 125 {
		c = hx
		goto a
	}
	hy = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dn + hy
	c = hy
	goto a
aA:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if oW == 10 {
		goto ep
	}
	hC = l0
eq:
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	oY = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = oY | 256
	m.StepsLeft = b - 1
	Fn4337(m, d+296)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto b
	}
	c = hc
	goto a
eg:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dd
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8470986, d+32)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto b
	}
	goto aA
er:
	hB = *(*int32)(unsafe.Add(a, uint32(l3)))
	oV = *(*int32)(unsafe.Add(a, uint32(hB)+20))
	*(*int32)(unsafe.Add(a, uint32(hB)+20)) = oV - 1
	goto aA
w:
	goto er
n:
	m.StepsLeft = b - 1
	oS = Fn1275(m, aO, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto b
	}
	if oS == 0 {
		goto w
	}
	if bD == 1 {
		goto aB
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l1)))
	hz = oU - 1
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	if base.B2i32(hA == 59)|base.B2i32(hA == 125) != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hz
	goto w
x:
	oO = *(*int32)(unsafe.Add(a, uint32(d)+316))
	m.StepsLeft = b - 1
	aN = Fn4468(m, aL, oO)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if oQ == 1 {
		aO = aN
		goto n
	}
	m.StepsLeft = b - 1
	Fn1279(m, l3, aN)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 1
	aO = aN
	goto n
ei:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = hf
	hg = d + 320
	m.StepsLeft = b - 1
	oh = Fn1275(m, hg, l1, l2, hf)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto b
	}
	if oh == 0 {
		goto es
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(d)+328)))
	switch ok - 4 {
	case 0:
		goto et
	default:
	case 2:
		goto eu
	}
	m.StepsLeft = b - 1
	Fn4337(m, d+320)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto b
	}
	goto w
es:
	m.StepsLeft = b - 1
	Fn4337(m, hg)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto b
	}
	goto w
eu:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+320))
	de = int32(*(*int8)(unsafe.Add(a, uint32(Q)+16)))
	if 57 < de {
		bG = Q
		goto y
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if de <= 47 {
		goto ev
	}
ew:
	bE = Q + 16
	hh = d + 316
	aM = 0
	on = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	dg = base.B2i32(on == 45)
	dh = int32(*(*int8)(unsafe.Add(a, uint32(bE+dg))))
	if base.B2i32(dh == 48)&base.B2i32(2 <= uint32(df)) != 0 {
		an = aM
		goto i
	}
	hi = df - dg
	hj = 10
	if base.B2i32(hj < hi)|base.B2i32(hi == hj)&base.B2i32(51 <= dh) != 0 {
		an = aM
		goto i
	}
	am = dh - 48
	bF = dg + 1
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = am
	if df == bF {
		goto ey
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(bE+bF))))
	hk = (op - 48) & 255
	if 9 < uint32(hk) {
		an = aM
		goto i
	}
	am = am*10 + hk
	bF = bF + 1
	goto ex
et:
	ol = *(*int32)(unsafe.Add(a, uint32(d)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = ol
	goto x
ez:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+329)))
	if oy == 0 {
		goto x
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d)+320))
	oz = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = oz - 1
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	if ho != 0 {
		goto x
	}
	oA = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m.StepsLeft = b - 1
	Fn4610(m, oA)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto b
	}
	goto x
y:
	m.StepsLeft = b - 1
	ao = Fn4457(m, aL, bG)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto b
	}
	os = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if os != 1 {
		goto eA
	}
eB:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(d)+329)))
	if ou == 0 {
		aO = ao
		goto n
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+320))
	ov = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = ov - 1
	*(*int32)(unsafe.Add(a, uint32(hl))) = hm
	if hm != 0 {
		aO = ao
		goto n
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m.StepsLeft = b - 1
	Fn4610(m, ow)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto b
	}
	aO = ao
	goto n
ev:
	if de != 45 {
		bG = Q
		goto y
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+17)))
	if uint32((om-58)&255) < 246 {
		bG = Q
		goto y
	}
	goto ew
eC:
	if an != 0 {
		goto ez
	}
	oq = *(*int32)(unsafe.Add(a, uint32(d)+320))
	bG = oq
	goto y
i:
	goto eC
ey:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if oo == 45 {
		goto eD
	}
	if am < 0 {
		an = aM
		goto i
	}
eE:
	an = 1
	goto i
eD:
	if am-1 < 0 {
		an = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0 - am
	goto eE
eA:
	m.StepsLeft = b - 1
	Fn1279(m, l3, ao)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 1
	goto eB
ej:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = oF + 8
	goto ek
el:
	di = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	if di != 0 {
		goto eF
	}
eG:
	m.StepsLeft = b - 1
	ap = Fn4601(m, 4088)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(ap))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(l3)))
	oH = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if oH == 0 {
		goto eH
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	*(*int32)(unsafe.Add(a, uint32(oI)+4)) = ap
eI:
	oJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(oJ)+8)) = ap
	oK = *(*int32)(unsafe.Add(a, uint32(ap)))
	bI = oK
	bJ = ap
eJ:
	dk = bJ + 8
	dl = bI
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dl < bI+2 {
		goto eL
	}
	R = dk + bI<<4
	goto em
eF:
	hr = *(*int32)(unsafe.Add(a, uint32(di)))
	if hr < 254 {
		bI = hr
		bJ = di
		goto eJ
	}
	goto eG
eH:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = ap
	goto eI
eL:
	hs = 4
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(dk+dl<<(uint(hs)%32))+8)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hv = hu + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hv
	*(*int32)(unsafe.Add(a, uint32(dk+hu<<(uint(hs)%32))+12)) = ht
	dl = hv
	goto eK
en:
	oM = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = oM + 1
	goto eo
aB:
	bD = bD - 1
	goto eh
ep:
	oX = *(*int32)(unsafe.Add(a, uint32(l0)))
	hC = oX + 8
	goto eq
bD:
	hG = hF + 40
	o1 = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(o1)+268))
	hH = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if hH == 0 {
		goto eM
	}
	do = hH
eN:
	dp = *(*int32)(unsafe.Add(a, uint32(hG)+16))
	o4 = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(dp+(o4|do)<<2)))
	if hI == -1 {
		goto aC
	}
	dq = hI + dp
	hJ = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if hJ == S {
		ds = dq
		goto aD
	}
	bK = dq
	bL = hJ
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if base.B2i32(bL == 0)|base.B2i32(o5 != do) != 0 {
		goto aE
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	o6 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if hK != o6 {
		goto aE
	}
	m.StepsLeft = b - 1
	o7 = Fn6131(m, bL+16, S+16, hK)
	a = m.M
	b = m.StepsLeft
	if o7 == 0 {
		ds = bK
		goto aD
	}
aE:
	hL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if hL == -1 {
		goto aC
	}
	dr = hL + dp
	hM = *(*int32)(unsafe.Add(a, uint32(dr)+20))
	if hM != S {
		bK = dr
		bL = hM
		goto eO
	}
	ds = dr
aD:
	hN = ds
eP:
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = o8
	du = base.B2i32(hN != 0)
	goto bE
eM:
	m.StepsLeft = b - 1
	o2 = Fn4509(m, S)
	a = m.M
	b = m.StepsLeft
	o3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	do = o3
	goto eN
aC:
	hN = 0
	goto eP
aF:
	if du == 0 {
		c = aq
		goto a
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if qV == 10 {
		goto eQ
	}
	ix = l0
eR:
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	qX = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = qX | 256
	c = aq
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dw
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8470986, d+80)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto b
	}
	goto aF
eS:
	iw = *(*int32)(unsafe.Add(a, uint32(l3)))
	qU = *(*int32)(unsafe.Add(a, uint32(iw)+20))
	*(*int32)(unsafe.Add(a, uint32(iw)+20)) = qU - 1
	goto aF
c:
	goto eS
z:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if qt == 0 {
		goto aG
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+296))
	qu = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = qu - 1
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	if iq != 0 {
		goto aG
	}
	qv = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	Fn4610(m, qv)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto b
	}
aG:
	m.StepsLeft = b - 1
	qx = Fn1275(m, q, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto b
	}
	if qx == 0 {
		goto eT
	}
	if z == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	qC = Fn2969(m, z, q, 1)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto b
	}
	if qC == 0 {
		goto eU
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if qF == 10 {
		goto eV
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l3)))
	ir = *(*int32)(unsafe.Add(a, uint32(qI)+16))
	if ir == 0 {
		goto eW
	}
	it = ir
eX:
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = z
	m.StepsLeft = b - 1
	qR = Fn4467(m, it, q, d+320)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto b
	}
aH:
	if bM == 1 {
		goto aI
	}
	qT = *(*int32)(unsafe.Add(a, uint32(l1)))
	iu = qT - 1
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	if base.B2i32(iv == 59)|base.B2i32(iv == 125) != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iu
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = 1
	q = dJ
	z = io
	goto z
aK:
	m.StepsLeft = b - 1
	Fn1279(m, l3, dI)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto b
	}
	dJ = dI
	io = in
	goto aJ
aL:
	u = *(*int32)(unsafe.Add(a, uint32(ia)))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+15)))
	if p6&64 != 0 {
		goto eY
	}
	qe = *(*int32)(unsafe.Add(a, uint32(y)+16))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+180))
	ih = *(*int32)(unsafe.Add(a, uint32(qf+(u-(y+32))>>2)))
	if ih != 0 {
		aR = ih
		goto aM
	}
	ii = *(*int32)(unsafe.Add(a, uint32(y)+16))
	qg = *(*int32)(unsafe.Add(a, uint32(ii)+104))
	qh = *(*int32)(unsafe.Add(a, uint32(ii)+100))
	bS = qh
	dG = qg * 24
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG == 0 {
		goto e0
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(bS+8))))
	if qi != 0 {
		goto e1
	}
e2:
	ik = 24
	bS = bS + ik
	dG = dG - ik
	goto eZ
bH:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = hR
	hS = d + 296
	m.StepsLeft = b - 1
	pf = Fn1275(m, hS, l1, l2, hR)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto b
	}
	if pf == 0 {
		goto e3
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+304)))
	switch pi - 4 {
	case 0:
		goto e4
	default:
	case 2:
		goto aN
	}
	m.StepsLeft = b - 1
	Fn4337(m, d+296)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto b
	}
	goto c
e3:
	m.StepsLeft = b - 1
	Fn4337(m, hS)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto b
	}
	goto c
aN:
	U = *(*int32)(unsafe.Add(a, uint32(d)+296))
	hT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if hT == 0 {
		goto e5
	}
	dx = hT
e6:
	dy = *(*int32)(unsafe.Add(a, uint32(T)+16))
	pm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(dy+(pm|dx)<<2)))
	if hU == -1 {
		goto aO
	}
	dz = hU + dy
	hV = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	if hV == U {
		dB = dz
		goto aP
	}
	bN = dz
	bO = hV
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	if base.B2i32(bO == 0)|base.B2i32(pn != dx) != 0 {
		goto aQ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	po = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if hW != po {
		goto aQ
	}
	m.StepsLeft = b - 1
	pp = Fn6131(m, bO+16, U+16, hW)
	a = m.M
	b = m.StepsLeft
	if pp == 0 {
		dB = bN
		goto aP
	}
aQ:
	hX = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if hX == -1 {
		goto aO
	}
	dA = hX + dy
	hY = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	if hY != U {
		bN = dA
		bO = hY
		goto e7
	}
	dB = dA
aP:
	V = dB
e8:
	if V != 0 {
		goto e9
	}
	pu = *(*int32)(unsafe.Add(a, uint32(y)+16))
	m.StepsLeft = b - 1
	h0 = Fn1281(m, pu, d+296)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto b
	}
	if h0 == 0 {
		goto fa
	}
	if h0 < 0 {
		goto c
	}
fb:
	pU = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	aP = Fn4457(m, T, pU)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto b
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if pW == 12 {
		ia = aP
		goto aL
	}
	h6 = 0
	pX = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if pX == 1 {
		q = aP
		z = h6
		goto z
	}
	dI = aP
	in = h6
	goto aK
e4:
	m.StepsLeft = b - 1
	Fn4354(m, d+296)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto b
	}
	goto aN
e5:
	m.StepsLeft = b - 1
	pk = Fn4509(m, U)
	a = m.M
	b = m.StepsLeft
	pl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dx = pl
	goto e6
aO:
	V = 0
	goto e8
e9:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if pq == 12 {
		ia = V
		goto aL
	}
	pr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	m.StepsLeft = b - 1
	hZ = Fn1281(m, pr, d+296)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto b
	}
	if 0 < hZ {
		goto fb
	}
	if hZ != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1279(m, l3, V)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 1
	q = V
	z = 0
	goto z
fa:
	dC = *(*int32)(unsafe.Add(a, uint32(y)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	if h1&8192 != 0 {
		goto fc
	}
	if h1&32768 != 0 {
		goto aR
	}
	pG = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	pI = Fn4173(m, pH, d+320, d+316, 0)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pG + 16
	pK = *(*int32)(unsafe.Add(a, uint32(d)+316))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pK
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8503482, d+48)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto b
	}
	pM = *(*int32)(unsafe.Add(a, _consts[4]))
	if pM == 0 {
		goto aR
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if pN == 0 {
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+296))
	pO = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = pO - 1
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	if h5 != 0 {
		goto c
	}
	pP = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	Fn4610(m, pP)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto b
	}
	goto c
fc:
	pw = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	px = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	py = Fn4173(m, px, d+320, d+316, 0)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = pw + 16
	pA = *(*int32)(unsafe.Add(a, uint32(d)+316))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = pA
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8428655, d - -64)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto b
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if pC == 0 {
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+296))
	pD = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = pD - 1
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3
	if h3 != 0 {
		goto c
	}
	pE = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	Fn4610(m, pE)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto b
	}
	goto c
aR:
	pR = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	pS = Fn4455(m, T, pR, 11252440)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto b
	}
	q = pS
	z = 0
	goto z
bI:
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = p1 + 8
	goto bJ
bK:
	m.StepsLeft = b - 1
	bQ = Fn1273(m, l3)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bP)))
	p3 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = h8
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = p3
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dD
	if h8&65280 != 0 {
		goto fd
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = 1
	goto bL
fd:
	p4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = p4 + 1
	goto fe
K:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if qr == 0 {
		dJ = u
		io = bT
		goto aJ
	}
	dI = u
	in = bT
	goto aK
aS:
	bT = 0
	goto K
aM:
	qk = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	if qk&33554431 == 0 {
		goto aS
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if ql == 10 {
		goto ff
	}
fg:
	qo = *(*int32)(unsafe.Add(a, uint32(l3)))
	im = *(*int32)(unsafe.Add(a, uint32(qo)+16))
	if im == 0 {
		bT = aR
		goto K
	}
	m.StepsLeft = b - 1
	qp = Fn4475(m, im, u)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto b
	}
	bT = aR
	goto K
aT:
	if dH == 0 {
		goto aS
	}
	aR = dH
	goto aM
eY:
	ar = y
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = (u - ar - 32) >> 4
	if dF < 0 {
		goto aU
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	p7 = *(*int32)(unsafe.Add(a, uint32(ib)+20))
	if p7 <= dF {
		goto aU
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ib)+180))
	ic = *(*int32)(unsafe.Add(a, uint32(p8+dF<<2)))
	if ic == 0 {
		ig = ar
		goto aV
	}
	bR = ic
L:
	dH = bR
	goto aT
aV:
	m.StepsLeft = b - 1
	qd = Fn2637(m, ig, u)
	a = m.M
	b = m.StepsLeft
	bR = qd
	goto L
fi:
	qb = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+180))
	ie = *(*int32)(unsafe.Add(a, uint32(qc+(u-aQ-32)>>2)))
	if ie != 0 {
		bR = ie
		goto L
	}
	ig = aQ
	goto aV
aU:
	id = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if p9 < id {
		bR = id
		goto L
	}
	m.StepsLeft = b - 1
	aQ = Fn70(m, ar)
	a = m.M
	b = m.StepsLeft
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+15)))
	if qa&64 != 0 {
		ar = aQ
		goto fh
	}
	goto fi
fj:
	dH = il
	goto aT
aW:
	goto fj
e0:
	il = 0
	goto aW
e1:
	ij = *(*int32)(unsafe.Add(a, uint32(bS)))
	qj = *(*int32)(unsafe.Add(a, uint32(ij)))
	if qj == u-y {
		il = ij
		goto aW
	}
	goto e2
ff:
	qm = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn2970(m, qm+24, aR)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto b
	}
	goto fg
eT:
	if z == 0 {
		goto c
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if qz != 10 {
		goto c
	}
	qA = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn2964(m, qA+24, z)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto b
	}
	goto c
eU:
	m.StepsLeft = b - 1
	Fn4337(m, q)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	goto c
eV:
	qG = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn2964(m, qG+24, z)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto b
	}
	goto aH
eW:
	m.StepsLeft = b - 1
	qJ = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto b
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(qL)+16)) = qJ
	qM = *(*int32)(unsafe.Add(a, uint32(l3)))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+16))
	is = 0
	m.StepsLeft = b - 1
	Fn4429(m, qN, 8, is, is)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto b
	}
	qP = *(*int32)(unsafe.Add(a, uint32(l3)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+16))
	it = qQ
	goto eX
aI:
	bM = bM - 1
	goto bG
eQ:
	qW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ix = qW + 8
	goto eR
bi:
	iC = iB
	goto bj
bk:
	iD = iB
	goto bl
bm:
	iO = iG
	iP = 0
	goto bp
j:
	iT = 8530352
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if iU == 0 {
		goto fk
	}
	i8 = 3
	dT = f + i8
	bX = iT
	dU = i8
	dV = iU
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = 0
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if base.B2i32(dU == iV)|(base.B2i32(dV != iW)|base.B2i32(iW == iV)) != 0 {
		iZ = bX
		i0 = dV
		goto fm
	}
	dW = 1
	iX = bX + dW
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if iY != 0 {
		dT = dT + dW
		bX = iX
		dU = dU - dW
		dV = iY
		goto fl
	}
	iZ = iX
	i0 = 0
fm:
	i1 = iZ
	i2 = i0
fn:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	if i2-rb != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto d
bg:
	if iS != 78 {
		goto j
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if q7 != 65 {
		goto j
	}
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if q8 != 78 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto d
fk:
	i1 = iT
	i2 = 0
	goto fn
be:
	if uint32(A) <= 46 {
		goto fo
	}
	if A == 47 {
		c = e
		goto a
	}
	if A != 58 {
		W = W + 1
		goto bd
	}
	c = e
	goto a
fo:
	if A == 46 {
		i3 = W
		goto P
	}
	c = e
	goto a
bf:
	if A == 69 {
		Y = W
		goto o
	}
	if A != 59 {
		c = e
		goto a
	}
	d0 = W
	goto B
bc:
	if uint32(X) <= 69 {
		goto fp
	}
	if X != 101 {
		c = e
		goto a
	}
	Y = aS
	goto o
fp:
	if X == 69 {
		Y = aS
		goto o
	}
	c = e
	goto a
C:
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if uint32((rc-58)&255) < 246 {
		c = e
		goto a
	}
	i5 = Y + 2
	goto a9
a8:
	if bY != 43 {
		c = e
		goto a
	}
	goto C
	goto C
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hq, c, hr, r, hs, aw, cV, ax, ht, ay, hu, cW, hv, cX, cY, cZ int32
	var hw, hx, hy, az, c0, aA, hz, aB, hA, c1, hB, c2, c3, c4, hC, hD int32
	var c5, c6, aC, K, c7, c8, hE, aD, hF, hG, c9, L, aE, da, db, hH int32
	var aF, N, aG, dc, aH, hI, aI, hJ, dd, hK, de, df, dg, hL, aJ, hM int32
	var aK, hN, aL, hO, hP, aM, dh, hQ, hR, aN, di, aO, hS, aP, hT, dj int32
	var hU, dk, dl, dm, hV, hW, dn, do, aQ, O, dp, dq, hX, aR, hY, hZ int32
	var dr, P, aS, ds, dt, h0, aT, Q, aU, du, aV, h1, aW, h2, dv, h3 int32
	var dw, dx, dy, h4, aX, h5, aY, h6, aZ, h7, h8, a0, dz, h9, ia, e int32
	var ib, ic, a1, dA, a2, id, a3, ie, dB, ig, dC, dD, dE, ih, a4, dF int32
	var a5, ii, a6, ij, dG, ik, dH, dI, dJ, il, im, n, dK, a7, in, io int32
	var ip, dL, a8, iq, dM, ir, k, o, dN, is, dO, it, iu, iv, R, dP int32
	var a9, iw, y, ix, iy, u, s, iz, iA, z, iB, iC, i, ba, dQ, bb int32
	var iD, bc, iE, dR, iF, dS, dT, dU, iG, iH, iI, iJ, iK, dV, S, bd int32
	var dW, dX, iL, T, dY, be, bf, dZ, bg, iM, bh, iN, d0, iO, d1, d2 int32
	var d3, iP, bi, d4, bj, iQ, bk, iR, d5, iS, d6, d7, d8, iT, iU, U int32
	var bl, d9, bm, iV, bn, iW, ea, iX, eb, ec, ed, ee, iY, bo, iZ, bp int32
	var i0, bq, i1, i2, br, ef, i3, i4, eg, V, bs, eh, bt, i5, bu, i6 int32
	var ei, i7, ej, ek, el, em, i8, bv, en, bw, i9, bx, ja, eo, jb, ep int32
	var eq, er, jc, jd, je, jf, es, jg, jh, ji, et, jj, jk, eu, jl, ev int32
	var by, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, ew, jx, bz, ex int32
	var bA, jy, bB, jz, ey, jA, ez, eA, eB, jB, jC, jD, jE, jF, jG, eC int32
	var W, bC, eD, eE, jH, X, eF, bD, bE, eG, bF, jI, bG, jJ, eH, jK int32
	var eI, eJ, eK, jL, bH, eL, bI, jM, bJ, jN, eM, jO, eN, eO, eP, jP int32
	var jQ, bK, jR, jS, eQ, j, Y, eR, bL, jT, jU, jV, eS, A, eT, eU int32
	var jW, jX, jY, jZ, j0, eV, j1, eW, eX, j2, j3, j4, bM, j5, bN, j6 int32
	var bO, j7, j8, bP, eY, j9, ka, kb, bQ, kc, eZ, kd, ke, e0, kf, kg int32
	var kh, Z, e1, bR, aa, e2, e3, ki, bS, kj, kk, e4, ab, bT, e5, e6 int32
	var kl, bU, ac, e7, ad, e8, bV, ae, e9, fa, km, bW, kn, ko, fb, af int32
	var bX, fc, fd, kp, bY, ag, fe, bZ, ff, b0, kq, b1, kr, fg, ks, fh int32
	var b2, fi, fj, kt, fk, fl, ku, fm, kv, kw, fn, b3, fo, kx, fp, fq int32
	var ky, fr, fs, kz, kA, kB, ah, kC, kD, kE, ft, kF, fu, kG, fv, fw int32
	var ai, kH, kI, B, b4, fx, b5, kJ, b6, kK, fy, kL, fz, fA, fB, kM int32
	var kN, fC, kO, kP, fD, kQ, C, b7, fE, kR, fF, b8, fG, aj, ak, kS int32
	var fH, kT, kU, fI, b9, fJ, ca, cb, v, kV, fK, kW, kX, kY, kZ, cc int32
	var k0, k1, k2, fL, k3, k4, k5, k6, k7, k8, k9, l, la, al, p, lb int32
	var lc, ld, le, lf, am, t, lg, fM, lh, li, D, cd, ce, fN, lj, an int32
	var fO, lk, fP, ll, lm, ln, fQ, lo, d, q, lp, lq, lr, ls, fR, lt int32
	var lu, lv, fS, fT, fU, lw, cf, lx, ly, g, lz, lA, lB, lC, lD, fV int32
	var lE, fW, lF, fX, lG, fY, lH, fZ, lI, lJ, lK, lL, f0, f1, lM, lN int32
	var h, lO, lP, lQ, lR, lS, f2, lT, f3, lU, f4, lV, f5, lW, f6, lX int32
	var lY, lZ, l5, f7, l6, l7, l8, f8, l9, f9, ma, w, mb, ga, mc, md int32
	var me, ao, cg, gb, gc, ap, ch, ci, mf, gd, mg, mh, ge, gf, gg, aq int32
	var cj, gh, gi, mi, ar, gj, ck, cl, gk, cm, mj, cn, mk, gl, ml, gm int32
	var gn, gp, mm, co, gq, cp, mn, cq, mo, gr, mp, gs, gt, gu, mq, mr int32
	var gv, cr, cs, ms, mt, ct, mu, E, mv, gw, mw, mx, my, gx, mz, gy int32
	var gz, gA, mA, cu, mB, cv, mC, cw, mD, mE, cx, gB, mF, mG, cy, gC int32
	var cz, mH, cA, mI, gD, mJ, gE, gF, gG, mK, f, mL, gH, cB, mM, mN int32
	var mO, gI, as, mP, mQ, mR, mS, gJ, mT, mU, mV, mW, gK, mX, gL, mY int32
	var mZ, m0, m1, m2, m3, m4, m5, gM, m6, F, m7, gN, m8, m9, na, cC int32
	var gO, cD, nb, cE, nc, gP, nd, gQ, gR, gS, ne, nf, G, ng, gT, nh int32
	var ni, nj, gU, nk, nl, nm, H, nn, no, np, at, nq, au, nr, av, ns int32
	var cF, x, gV, gW, gX, gY, cG, gZ, g0, g1, cH, g2, g3, nt, I, J int32
	var g4, cI, g5, cJ, nu, cK, nv, g6, nw, cL, g7, g8, g9, nx, ha, ny int32
	var nz, nA, cM, hb, cN, nB, cO, nC, hc, nD, hd, he, hf, nE, nF, cP int32
	var hg, cQ, nG, cR, nH, hh, nI, hi, hj, hk, nJ, cS, hl, cT, nK, cU int32
	var nL, hm, nM, hn, ho, hp, nN int32
	var nO, nP, nQ int64
	var nR float64
	_, _, _, _, _, _, _, _ = it, jj, jn, jD, kX, k1, mY, nn
	hq = m.G0
	c = hq - 1232
	m.G0 = c
	hr = *(*int32)(unsafe.Add(a, _consts[4]))
	if hr != 0 {
		goto b
	}
	if l2 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	r = Fn1291(m, l2, l1, l3)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	switch r + 1 {
	case 0:
		goto D
	case 1:
		goto r
	default:
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch hy - 8 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
r:
	e = l1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ib - 1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	default:
	case 9:
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a1 == 0 {
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = dA + 4
	id = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a2) < uint32(id) {
		dC = a1
		dD = dA
		dE = a2
		goto R
	}
	a3 = a2
S:
	m.StepsLeft = b - 1
	Fn4634(m, l0, a3)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	ig = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	dC = dB
	dD = ig
	dE = a3
R:
	*(*int32)(unsafe.Add(a, uint32(dC+dD)+16)) = 993016425
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = dE
b:
	m.G0 = c + 1232
	m.StepsLeft = b
	return
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aw == 0 {
		goto T
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = cV + 2
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ax) < uint32(ht) {
		cX = aw
		cY = cV
		cZ = ax
		goto U
	}
	ay = ax
V:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	hv = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = cW
	cY = hv
	cZ = ay
U:
	hw = 15182
	*(*uint16)(unsafe.Add(a, uint32(cX+cY)+16)) = uint16(hw)
	hx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hx)+12)) = cZ
	goto b
a:
	m.StepsLeft = b
	return
T:
	ay = 2
	goto V
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aN == 0 {
		goto W
	}
	di = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = di + 2
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aO) < uint32(hS) {
		dk = aN
		dl = aO
		dm = di
		goto X
	}
	aP = aO
Y:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aP)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	hU = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	dk = dj
	dl = aP
	dm = hU
X:
	hV = 14962
	*(*uint16)(unsafe.Add(a, uint32(dk+dm)+16)) = uint16(hV)
	hW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hW)+12)) = dl
	dn = c + 175
	if r < 0 {
		goto Z
	}
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(hZ)
	dr = dn
	P = r
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = dr - 1
	ds = 10
	dt = base.I32_div_u_s(P, ds)
	h0 = P - dt*ds | 48
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(h0)
	if 9 < uint32(P) {
		dr = aS
		P = dt
		goto aa
	}
	aT = aS
ab:
	Q = dn - aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU != 0 {
		goto ac
	}
	aW = Q
ad:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aW)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	h3 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	dw = aW
	dx = dv
	dy = h3
ae:
	if Q != 0 {
		goto af
	}
ag:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h4)+12)) = dw
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aX == 0 {
		goto ah
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = h5 + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aY) < uint32(h6) {
		a0 = aY
		dz = aX
		goto ai
	}
	aZ = aY
aj:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aZ)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = aZ
	dz = h8
ai:
	h9 = 59
	*(*uint8)(unsafe.Add(a, uint32(a0+dz+15))) = uint8(h9)
	ia = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ia)+12)) = a0
	goto b
F:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az == 0 {
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = c0 + 2
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aA) < uint32(hz) {
		c2 = az
		c3 = aA
		c4 = c0
		goto al
	}
	aB = aA
am:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aB)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hB = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = c1
	c3 = aB
	c4 = hB
al:
	hC = 14930
	*(*uint16)(unsafe.Add(a, uint32(c2+c4)+16)) = uint16(hC)
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hD)+12)) = c3
	c5 = c + 175
	if r < 0 {
		goto an
	}
	hG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(hG)
	c9 = c5
	L = r
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = c9 - 1
	da = 10
	db = base.I32_div_u_s(L, da)
	hH = L - db*da | 48
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(hH)
	if 9 < uint32(L) {
		c9 = aE
		L = db
		goto ao
	}
	aF = aE
ap:
	N = c5 - aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aG != 0 {
		goto aq
	}
	aI = N
ar:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aI)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	hK = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = aI
	df = dd
	dg = hK
as:
	if N != 0 {
		goto at
	}
au:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = de
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ == 0 {
		goto av
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = hM + 1
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(hN) {
		aM = aK
		dh = aJ
		goto aw
	}
	aL = aK
ax:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = aL
	dh = hP
aw:
	hQ = 59
	*(*uint8)(unsafe.Add(a, uint32(aM+dh+15))) = uint8(hQ)
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hR)+12)) = aM
	goto b
ak:
	aB = 2
	goto am
an:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(c6)
	aC = c + 174
	K = c6 - r
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = 10
	c8 = base.I32_div_u_s(K, c7)
	hE = K - c8*c7 | 48
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(hE)
	aD = aC - 1
	if 9 < uint32(K) {
		aC = aD
		K = c8
		goto ay
	}
	hF = 45
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(hF)
	aF = aD
	goto ap
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = dc + N
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aH) < uint32(hI) {
		de = aH
		df = aG
		dg = dc
		goto as
	}
	aI = aH
	goto ar
at:
	base.MemoryCopy(m, df+dg+16, aF, N)
	goto au
av:
	aL = 1
	goto ax
W:
	aP = 2
	goto Y
Z:
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(do)
	aQ = c + 174
	O = do - r
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = 10
	dq = base.I32_div_u_s(O, dp)
	hX = O - dq*dp | 48
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(hX)
	aR = aQ - 1
	if 9 < uint32(O) {
		aQ = aR
		O = dq
		goto az
	}
	hY = 45
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(hY)
	aT = aR
	goto ab
ac:
	du = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = du + Q
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < uint32(h1) {
		dw = aV
		dx = aU
		dy = du
		goto ae
	}
	aW = aV
	goto ad
af:
	base.MemoryCopy(m, dx+dy+16, aT, Q)
	goto ag
ah:
	aZ = 1
	goto aj
I:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS == 0 {
		goto aA
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = hl + 4
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cT) < uint32(nK) {
		hn = cS
		ho = hl
		hp = cT
		goto aB
	}
	cU = cT
aC:
	m.StepsLeft = b - 1
	Fn4634(m, l0, cU)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l0)))
	nM = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	hn = hm
	ho = nM
	hp = cU
aB:
	*(*int32)(unsafe.Add(a, uint32(hn+ho)+16)) = 993016418
	nN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nN)+12)) = hp
	goto b
J:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cP == 0 {
		goto aD
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = hg + 4
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cQ) < uint32(nG) {
		hi = cP
		hj = hg
		hk = cQ
		goto aE
	}
	cR = cQ
aF:
	m.StepsLeft = b - 1
	Fn4634(m, l0, cR)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	nI = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	hi = hh
	hj = nI
	hk = cR
aE:
	*(*int32)(unsafe.Add(a, uint32(hi+hj)+16)) = 993081954
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nJ)+12)) = hk
	goto b
H:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cM == 0 {
		goto aG
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = hb + 2
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cN) < uint32(nB) {
		hd = cM
		he = hb
		hf = cN
		goto aH
	}
	cO = cN
aI:
	m.StepsLeft = b - 1
	Fn4634(m, l0, cO)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l0)))
	nD = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	hd = hc
	he = nD
	hf = cO
aH:
	nE = 15182
	*(*uint16)(unsafe.Add(a, uint32(hd+he)+16)) = uint16(nE)
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nF)+12)) = hf
	goto b
K:
	nz = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1294(m, l0, nz)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto b
L:
	nR = *(*float64)(unsafe.Add(a, uint32(e)))
	nm = *(*int32)(unsafe.Add(a, _consts[16]))
	H = c + 144
	m.StepsLeft = b - 1
	nn = Fn114(m, nR, nm, 46, 69, H)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if H&3 == 0 {
		x = H
		goto e
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if np == 0 {
		goto aJ
	}
	at = c + 145
	if at&3 == 0 {
		x = at
		goto e
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if nq == 0 {
		I = at
		goto f
	}
	au = c + 146
	if au&3 == 0 {
		x = au
		goto e
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if nr == 0 {
		I = au
		goto f
	}
	av = c + 147
	if av&3 == 0 {
		x = av
		goto e
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ns == 0 {
		I = av
		goto f
	}
	cF = c + 148
	if cF&3 != 0 {
		I = cF
		goto f
	}
	x = cF
e:
	gV = x - 5
	gW = x - 4
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = 4
	gY = gV + gX
	cG = gW + gX
	gZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	g0 = -2139062144
	if (16843008-gZ|gZ)&g0 == g0 {
		gV = gY
		gW = cG
		goto aK
	}
	g1 = gY
	cH = cG
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = 1
	g3 = g1 + g2
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if nt != 0 {
		g1 = g3
		cH = cH + g2
		goto aL
	}
	I = g3
f:
	J = I - H
aM:
	g4 = J + 3
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cI != 0 {
		goto aN
	}
	cK = g4
aO:
	m.StepsLeft = b - 1
	Fn4634(m, l0, cK)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	nw = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	cL = g6
	g7 = nw
	g8 = cK
aP:
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = g8
	g9 = cL + g7
	nx = 14948
	*(*uint16)(unsafe.Add(a, uint32(g9)+16)) = uint16(nx)
	ha = g9 + 18
	if J != 0 {
		goto aQ
	}
aR:
	ny = 59
	*(*uint8)(unsafe.Add(a, uint32(ha+J))) = uint8(ny)
	goto b
M:
	gU = *(*int32)(unsafe.Add(a, uint32(e)))
	nk = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	m.StepsLeft = b - 1
	Fn1295(m, l0, gU+16, nk)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto b
O:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if dN&536870912 != 0 {
		goto aS
	}
	if dN&268435456 != 0 {
		goto aT
	}
	jh = *(*int32)(unsafe.Add(a, uint32(o)+228))
	if jh != 0 {
		goto aU
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(o)+260))
	if eZ != 0 {
		goto aV
	}
	kP = *(*int32)(unsafe.Add(a, _consts[5]))
	if o == kP {
		goto s
	}
	fD = o + 40
	kQ = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(kQ)+264))
	b7 = *(*int32)(unsafe.Add(a, uint32(fD)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(b7+(fE|kR)<<2)))
	if fF == -1 {
		goto t
	}
	b8 = fF + b7
	fG = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if fG == C {
		ca = b8
		goto u
	}
	aj = b8
	ak = fG
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if base.B2i32(ak == 0)|base.B2i32(kS != fE) != 0 {
		goto v
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	kT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if fH != kT {
		goto v
	}
	m.StepsLeft = b - 1
	kU = Fn6131(m, ak+16, C+16, fH)
	a = m.M
	b = m.StepsLeft
	if kU == 0 {
		ca = aj
		goto u
	}
v:
	fI = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if fI == -1 {
		goto t
	}
	b9 = fI + b7
	fJ = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if fJ != C {
		aj = b9
		ak = fJ
		goto aW
	}
	ca = b9
u:
	cb = ca
aX:
	if cb == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	kV = *(*int32)(unsafe.Add(a, uint32(v)))
	fK = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = kV + fK
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = v
	kW = *(*int32)(unsafe.Add(a, uint32(cb)))
	kX = 11248100
	kY = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = kY + fK
	kZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cc = 0
	m.StepsLeft = b - 1
	Fn4111(m, kW, v, kZ, c+144, cc, cc, cc)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = 11248100
	k2 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = k2 - 1
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if fL != 0 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	Fn4337(m, c+144)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
a0:
	k9 = *(*int32)(unsafe.Add(a, _consts[4]))
	if k9 != 0 {
		goto a1
	}
a2:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cC == 0 {
		goto a3
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cD = gO + 2
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cD) < uint32(nb) {
		gQ = cC
		gR = gO
		gS = cD
		goto a4
	}
	cE = cD
a5:
	m.StepsLeft = b - 1
	Fn4634(m, l0, cE)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	nd = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	gQ = gP
	gR = nd
	gS = cE
a4:
	ne = 15182
	*(*uint16)(unsafe.Add(a, uint32(gQ+gR)+16)) = uint16(ne)
	nf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nf)+12)) = gS
a1:
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ng = *(*int32)(unsafe.Add(a, uint32(G)))
	gT = ng - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = gT
	if gT == 0 {
		goto a6
	}
	ni = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ni&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, G)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	goto b
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a4 == 0 {
		goto a7
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = dF + 2
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a5) < uint32(ii) {
		dH = a4
		dI = a5
		dJ = dF
		goto a8
	}
	a6 = a5
a9:
	m.StepsLeft = b - 1
	Fn4634(m, l0, a6)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	ik = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	dH = dG
	dI = a6
	dJ = ik
a8:
	il = 14945
	*(*uint16)(unsafe.Add(a, uint32(dH+dJ)+16)) = uint16(il)
	im = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(im)+12)) = dI
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dK&32 != 0 {
		goto ba
	}
	if n == 11252608 {
		goto bb
	}
	ip = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dL = ip
bc:
	a8 = dL
w:
	if l3|l4 != 0 {
		goto bd
	}
	iq = *(*int32)(unsafe.Add(a, uint32(n)))
	dM = base.B2i32(1 < uint32(iq))
be:
	m.StepsLeft = b - 1
	Fn1292(m, l0, e, n, a8, 0, l2, dM)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto b
P:
	ic = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ic + 8
	goto G
Q:
	a3 = 4
	goto S
a7:
	a6 = 2
	goto a9
ba:
	m.StepsLeft = b - 1
	a7 = Fn4444(m, n)
	a = m.M
	b = m.StepsLeft
	in = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if a7 != in {
		dL = a7
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dK & -33
	a8 = a7
	goto w
bb:
	m.StepsLeft = b - 1
	io = Fn4444(m, 11252608)
	a = m.M
	b = m.StepsLeft
	a8 = io
	goto w
bd:
	dM = l4 ^ 1
	goto be
aS:
	is = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = is + 16
	dO = 0
	m.StepsLeft = b - 1
	it = Fn2795(m, dO, dO, 8500320, c - -64)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto b
aT:
	iv = *(*int32)(unsafe.Add(a, _consts[5]))
	if iv == o {
		goto bf
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if iB&64 != 0 {
		i = z
		goto i
	}
	iC = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = iC + 1
	i = z
i:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba == 0 {
		goto bg
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = dQ + 2
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(iD) {
		dS = ba
		dT = dQ
		dU = bb
		goto bh
	}
	bc = bb
bi:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bc)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	iF = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	dS = dR
	dT = iF
	dU = bc
bh:
	iG = 14917
	*(*uint16)(unsafe.Add(a, uint32(dS+dT)+16)) = uint16(iG)
	iH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iH)+12)) = dU
	iI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(dV)
	S = iI + iK + 1
	bd = dV
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = 10
	dX = base.I32_div_u_s(S, dW)
	iL = S - dX*dW | 48
	*(*uint8)(unsafe.Add(a, uint32(bd+c+174))) = uint8(iL)
	T = bd - 1
	if 9 < uint32(S) {
		S = dX
		bd = T
		goto bj
	}
	dY = 0
	be = dY - T
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bf == dY {
		goto bk
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = dZ - T
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bg) < uint32(iM) {
		d1 = bf
		d2 = bg
		d3 = dZ
		goto bl
	}
	bh = bg
bm:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bh)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	iO = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	d1 = d0
	d2 = bh
	d3 = iO
bl:
	if be != 0 {
		goto bn
	}
bo:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iP)+12)) = d2
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi == 0 {
		goto bp
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = d4 + 2
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bj) < uint32(iQ) {
		d6 = bi
		d7 = d4
		d8 = bj
		goto bq
	}
	bk = bj
br:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bk)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	iS = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d6 = d5
	d7 = iS
	d8 = bk
bq:
	iT = 8762
	*(*uint16)(unsafe.Add(a, uint32(d6+d7)+16)) = uint16(iT)
	iU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iU)+12)) = d8
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl != 0 {
		goto bs
	}
	bn = U
bt:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bn)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	iX = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	eb = ea
	ec = iX
	ed = bn
bu:
	if U != 0 {
		goto bv
	}
bw:
	iY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iY)+12)) = ed
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bo == 0 {
		goto bx
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = iZ + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bp) < uint32(i0) {
		br = bp
		ef = bo
		goto by
	}
	bq = bp
bz:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bq)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = bq
	ef = i2
by:
	i3 = 58
	*(*uint8)(unsafe.Add(a, uint32(br+ef+15))) = uint8(i3)
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i4)+12)) = br
	eg = *(*int32)(unsafe.Add(a, uint32(k)+32))
	V = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bs != 0 {
		goto bA
	}
	bu = V
bB:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bu)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	ej = ei
	ek = i7
	el = bu
bC:
	if V != 0 {
		goto bD
	}
bE:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i8)+12)) = el
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv == 0 {
		goto bF
	}
	en = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = en + 2
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bw) < uint32(i9) {
		ep = bv
		eq = en
		er = bw
		goto bG
	}
	bx = bw
bH:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bx)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	jb = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	ep = eo
	eq = jb
	er = bx
bG:
	jc = 15138
	*(*uint16)(unsafe.Add(a, uint32(ep+eq)+16)) = uint16(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jd)+12)) = er
	je = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if je&64 != 0 {
		goto b
	}
	jf = *(*int32)(unsafe.Add(a, uint32(i)))
	es = jf - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = es
	if es != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto b
bf:
	R = 0
	dP = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if dP == R {
		u = R
		goto g
	}
	m.StepsLeft = b - 1
	a9 = Fn4426(m, dP, 8487764, 27)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		u = R
		goto g
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if iw != 6 {
		u = R
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(a9)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ix&64 != 0 {
		u = y
		goto g
	}
	iy = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = iy + 1
	u = y
g:
	if u != 0 {
		i = u
		goto i
	}
	m.StepsLeft = b - 1
	s = Fn4589(m)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	iA = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+38)) = uint8(iA)
	nO = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = nO
	nP = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = nP
	nQ = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(s)+30)) = nQ
	i = s
	goto i
bg:
	bc = 2
	goto bi
bk:
	bh = be
	goto bm
bn:
	base.MemoryCopy(m, d1+d3+16, T+c+175, be)
	goto bo
bp:
	bk = 2
	goto br
bs:
	d9 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = d9 + U
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bm) < uint32(iV) {
		eb = bl
		ec = d9
		ed = bm
		goto bu
	}
	bn = bm
	goto bt
bv:
	ee = 16
	base.MemoryCopy(m, eb+ec+ee, i+ee, U)
	goto bw
bx:
	bq = 1
	goto bz
bA:
	eh = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = eh + V
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bt) < uint32(i5) {
		ej = bs
		ek = eh
		el = bt
		goto bC
	}
	bu = bt
	goto bB
bD:
	em = 16
	base.MemoryCopy(m, ej+ek+em, eg+em, V)
	goto bE
bF:
	bx = 2
	goto bH
aU:
	ji = *(*int32)(unsafe.Add(a, uint32(k)))
	et = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ji + et
	jj = 11248100
	jk = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = jk + et
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = k
	eu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jl = *(*int32)(unsafe.Add(a, uint32(eu)+228))
	ev = c + 80
	by = 0
	m.StepsLeft = b - 1
	Fn4111(m, jl, k, eu, ev, by, by, by)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	jn = 11248100
	jo = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = jo - 1
	jp = *(*int32)(unsafe.Add(a, _consts[4]))
	if jp != 0 {
		goto bI
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if jr == 7 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+80)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+16))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jv + 16
	m.StepsLeft = b - 1
	Fn4553(m, 8394100, c+48)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
bK:
	ew = c + 128
	jx = *(*int32)(unsafe.Add(a, _consts[4]))
	if jx != 0 {
		bQ = ew
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bz == 0 {
		goto bL
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = ex + 2
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bA) < uint32(jy) {
		ez = bA
		eA = ex
		eB = bz
		goto bM
	}
	bB = bA
bN:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bB)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	jA = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	ez = bB
	eA = jA
	eB = ey
bM:
	jB = 15182
	*(*uint16)(unsafe.Add(a, uint32(eA+eB)+16)) = uint16(jB)
	jC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jC)+12)) = ez
	bQ = ew
x:
	m.StepsLeft = b - 1
	Fn4337(m, bQ)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto b
bJ:
	m.StepsLeft = b - 1
	jD = Fn1293(m, l0, c+128)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+24))
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(eC)
	W = jG
	bC = eC
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 10
	eE = base.I32_div_u_s(W, eD)
	jH = W - eE*eD | 48
	*(*uint8)(unsafe.Add(a, uint32(bC+c+174))) = uint8(jH)
	X = bC - 1
	if 9 < uint32(W) {
		W = eE
		bC = X
		goto bO
	}
	eF = 0
	bD = eF - X
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bE == eF {
		goto bP
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = eG - X
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bF) < uint32(jI) {
		eI = bE
		eJ = bF
		eK = eG
		goto bQ
	}
	bG = bF
bR:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bG)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	jK = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	eI = eH
	eJ = bG
	eK = jK
bQ:
	if bD != 0 {
		goto bS
	}
bT:
	jL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jL)+12)) = eJ
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bH == 0 {
		goto bU
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = eL + 2
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bI) < uint32(jM) {
		eN = bH
		eO = eL
		eP = bI
		goto bV
	}
	bJ = bI
bW:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bJ)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	jO = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = eM
	eO = jO
	eP = bJ
bV:
	jP = 31546
	*(*uint16)(unsafe.Add(a, uint32(eN+eO)+16)) = uint16(jP)
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jQ)+12)) = eP
	bK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jR = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	jS = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	eQ = 0
	j = jS
	Y = eQ
	eR = eQ
	bL = jR
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL != 0 {
		goto bY
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bM == 0 {
		goto bZ
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = j5 + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bN) < uint32(j6) {
		bP = bN
		eY = bM
		goto b0
	}
	bO = bN
b1:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bO)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = bO
	eY = j8
b0:
	j9 = 125
	*(*uint8)(unsafe.Add(a, uint32(bP+eY+15))) = uint8(j9)
	ka = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ka)+12)) = bP
	m.StepsLeft = b - 1
	Fn4337(m, c+128)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	bQ = c + 80
	goto x
bI:
	m.StepsLeft = b - 1
	Fn4337(m, ev)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto bK
bL:
	bB = 2
	goto bN
bP:
	bG = bD
	goto bR
bS:
	base.MemoryCopy(m, eI+eK+16, X+c+175, bD)
	goto bT
bU:
	bJ = 2
	goto bW
bY:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+8)))
	if jT&4 != 0 {
		goto b2
	}
	jU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	jV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eS = jV
	A = jU
	eT = Y
	eU = j + 24
b3:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if jW != 0 {
		goto b4
	}
b5:
	j = eU
	Y = eT
	eR = A
	bL = bL - 1
	goto bX
b2:
	eS = Y
	A = eR
	eT = Y + 1
	eU = j + 16
	goto b3
b4:
	if A == 0 {
		goto b6
	}
	jY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	Fn1295(m, l0, A+16, jY)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
b7:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if j0 == 10 {
		goto b8
	}
	eX = j
b9:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	m.StepsLeft = b - 1
	Fn1290(m, l0, eX, l2, base.B2i32(1 < uint32(j3)), 0)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn1294(m, l0, eS)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto b7
b8:
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	j1 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if j1 == 1 {
		goto ca
	}
	eW = j
cb:
	eX = eW
	goto b9
ca:
	eW = eV + 8
	goto cb
bZ:
	bO = 1
	goto b1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	m.StepsLeft = b - 1
	kd = m.T0[eZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c+128, c+124, l2)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if kd == 0 {
		goto cc
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if kC&4 != 0 {
		goto cd
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	kG = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fv = fu + (kG|ah)<<2
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if fw == -1 {
		goto j
	}
	ai = fw + fu
	kH = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if ah == kH {
		goto cf
	}
cg:
	fv = ai + 12
	goto ce
y:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if fC == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, fC)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto b
cc:
	e0 = c + 175
	kf = *(*int32)(unsafe.Add(a, uint32(e)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+16))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	if Z < 0 {
		goto ch
	}
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(kk)
	e4 = e0
	ab = Z
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = e4 - 1
	e5 = 10
	e6 = base.I32_div_u_s(ab, e5)
	kl = ab - e6*e5 | 48
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(kl)
	if 9 < uint32(ab) {
		e4 = bT
		ab = e6
		goto ci
	}
	bU = bT
cj:
	ac = e0 - bU
	e7 = c + 111
	ad = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ad < 0 {
		goto ck
	}
	ko = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(ko)
	fb = e7
	af = ad
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = fb - 1
	fc = 10
	fd = base.I32_div_u_s(af, fc)
	kp = af - fd*fc | 48
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(kp)
	if 9 < uint32(af) {
		fb = bX
		af = fd
		goto cl
	}
	bY = bX
cm:
	ag = e7 - bY
	fe = ag + (ad + ac) + Z + 9
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bZ != 0 {
		goto cn
	}
	b1 = fe
co:
	m.StepsLeft = b - 1
	Fn4634(m, l0, b1)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ks = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	fh = b1
	b2 = fg
	fi = ks
cp:
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = fh
	fj = b2 + fi
	kt = 14915
	*(*uint16)(unsafe.Add(a, uint32(fj)+16)) = uint16(kt)
	fk = fj + 18
	if ac != 0 {
		goto cq
	}
cr:
	fl = fk + ac
	ku = 8762
	*(*uint16)(unsafe.Add(a, uint32(fl))) = uint16(ku)
	fm = fl + 2
	kv = *(*int32)(unsafe.Add(a, uint32(e)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if b3 != 0 {
		goto cs
	}
ct:
	fo = fm + b3
	kx = 14882
	*(*uint16)(unsafe.Add(a, uint32(fo))) = uint16(kx)
	fp = fo + 2
	if ag != 0 {
		goto cu
	}
cv:
	fq = fp + ag
	ky = 31546
	*(*uint16)(unsafe.Add(a, uint32(fq))) = uint16(ky)
	fr = fq + 2
	fs = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if fs != 0 {
		goto cw
	}
cx:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+124))
	kB = 125
	*(*uint8)(unsafe.Add(a, uint32(fr+kA))) = uint8(kB)
	goto y
ch:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(e1)
	bR = c + 174
	aa = e1 - Z
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = 10
	e3 = base.I32_div_u_s(aa, e2)
	ki = aa - e3*e2 | 48
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(ki)
	bS = bR - 1
	if 9 < uint32(aa) {
		bR = bS
		aa = e3
		goto cy
	}
	kj = 45
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(kj)
	bU = bS
	goto cj
ck:
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(e8)
	bV = c + 110
	ae = e8 - ad
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = 10
	fa = base.I32_div_u_s(ae, e9)
	km = ae - fa*e9 | 48
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(km)
	bW = bV - 1
	if 9 < uint32(ae) {
		bV = bW
		ae = fa
		goto cz
	}
	kn = 45
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(kn)
	bY = bW
	goto cm
cn:
	ff = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = ff + fe
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b0) < uint32(kq) {
		fh = b0
		b2 = bZ
		fi = ff
		goto cp
	}
	b1 = b0
	goto co
cq:
	base.MemoryCopy(m, fk, bU, ac)
	goto cr
cs:
	base.MemoryCopy(m, fm, fn+16, b3)
	goto ct
cu:
	base.MemoryCopy(m, fp, bY, ag)
	goto cv
cw:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	base.MemoryCopy(m, fr, kz, fs)
	goto cx
cA:
	if B != 0 {
		goto cB
	}
cC:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b4 == 0 {
		goto cD
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = fx + 2
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b5) < uint32(kJ) {
		fz = b4
		fA = fx
		fB = b5
		goto cE
	}
	b6 = b5
cF:
	m.StepsLeft = b - 1
	Fn4634(m, l0, b6)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)))
	kL = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	fz = fy
	fA = kL
	fB = b6
cE:
	kM = 15182
	*(*uint16)(unsafe.Add(a, uint32(fz+fA)+16)) = uint16(kM)
	kN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kN)+12)) = fB
	goto y
k:
	goto cA
j:
	B = 0
	goto k
cd:
	kD = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(kD) <= uint32(ah) {
		goto j
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ft = kE + ah<<4
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+8)))
	if kF != 0 {
		B = ft
		goto k
	}
	goto j
cf:
	kI = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if kI == 0 {
		B = ai
		goto k
	}
	goto cg
cB:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	goto cC
cD:
	b6 = 2
	goto cF
d:
	if p == 0 {
		goto l
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if mV&64 != 0 {
		goto l
	}
	mW = *(*int32)(unsafe.Add(a, uint32(p)))
	gK = mW - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = gK
	if gK != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4478(m, p)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
l:
	if am == 0 {
		goto cG
	}
cH:
	m.StepsLeft = b - 1
	Fn4476(m, c+144)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if m4&64 != 0 {
		goto z
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l)))
	gM = m5 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gM
	if gM != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4478(m, l)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
z:
	F = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m7 = *(*int32)(unsafe.Add(a, uint32(F)))
	gN = m7 - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = gN
	if gN == 0 {
		goto cI
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if m9&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, F)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto d
s:
	m.StepsLeft = b - 1
	f9 = Fn1293(m, l0, e)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	mb = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if mb != 0 {
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(w)+20))
	mc = *(*int32)(unsafe.Add(a, uint32(ga)+100))
	if mc != 0 {
		goto h
	}
	md = *(*int32)(unsafe.Add(a, uint32(ga)+56))
	if md != 86 {
		goto h
	}
	me = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 1073741823 < uint32(me) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	gb = 0
	if gb < cg {
		goto cJ
	}
	gc = gb
cK:
	ap = cg
	ch = 0
	ci = gc
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci != 0 {
		goto cM
	}
	if ap != 0 {
		goto cN
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cy == 0 {
		goto cO
	}
	gC = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = gC + 4
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cz) < uint32(mH) {
		gE = cy
		gF = gC
		gG = cz
		goto cP
	}
	cA = cz
cQ:
	m.StepsLeft = b - 1
	Fn4634(m, l0, cA)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)))
	mJ = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	gE = gD
	gF = mJ
	gG = cA
cP:
	*(*int32)(unsafe.Add(a, uint32(gE+gF)+16)) = 2105227824
	mK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mK)+12)) = gG
	goto b
t:
	cb = 0
	goto aX
cR:
	l = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if l == 0 {
		goto a2
	}
	la = *(*int32)(unsafe.Add(a, uint32(c)+80))
	al = *(*int32)(unsafe.Add(a, uint32(la)+16))
	m.StepsLeft = b - 1
	p = Fn2589(m, c+80, 2)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	Fn4429(m, c+144, lc, 80, 0)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	le = *(*int32)(unsafe.Add(a, uint32(l)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(l)+16))
	am = le
	t = lf
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		goto d
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if lg&4 != 0 {
		goto cT
	}
	fM = t + 24
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if lh != 12 {
		D = t
		cd = fM
		goto A
	}
	li = *(*int32)(unsafe.Add(a, uint32(t)))
	D = li
	cd = fM
A:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ce == 0 {
		goto c
	}
	if ce == 10 {
		goto cU
	}
	an = D
	fO = ce
cV:
	if fO&255 != 6 {
		goto cW
	}
cX:
	ln = *(*int32)(unsafe.Add(a, uint32(an)))
	d = 0
	q = ln
cY:
	m.StepsLeft = b - 1
	lp = Fn1296(m, c+144, p, q, q, c+80)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if lp == 0 {
		goto cZ
	}
	lt = *(*int32)(unsafe.Add(a, _consts[4]))
	if lt != 0 {
		goto c0
	}
	fT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fU = 16
	lw = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cf = q + fU
	lx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	m.StepsLeft = b - 1
	g = Fn4172(m, fT+fU, lw, cf, lx, ly&1)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lA = Fn1296(m, c+144, p, g, q, c+80)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA == 0 {
		goto c1
	}
	fY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fY&64 != 0 {
		goto n
	}
	lH = *(*int32)(unsafe.Add(a, uint32(g)))
	fZ = lH - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fZ
	if fZ != 0 {
		goto n
	}
	if fY&128 != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
n:
	lJ = *(*int32)(unsafe.Add(a, _consts[4]))
	if lJ != 0 {
		goto c3
	}
	f1 = 1
	lM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	m.StepsLeft = b - 1
	h = Fn4172(m, 8558153, f1, cf, lM, lN&f1)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lP = Fn1296(m, c+144, p, h, q, c+80)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if lP == 0 {
		goto c4
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f5&64 != 0 {
		goto o
	}
	lW = *(*int32)(unsafe.Add(a, uint32(h)))
	f6 = lW - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto o
	}
	if f5&128 != 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
o:
	lY = *(*int32)(unsafe.Add(a, _consts[4]))
	if lY != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8399054, c)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if l7&64 != 0 {
		goto c
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(d)))
	f8 = l8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f8
	if f8 != 0 {
		goto c
	}
c7:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
c:
	am = am - 1
	t = cd
	goto cS
c8:
	if fL == 7 {
		goto cR
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+144)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k7 + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8476613, c+32)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto a0
aY:
	k3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if k3 == 0 {
		goto c8
	}
	goto aZ
cT:
	D = t
	cd = t + 16
	goto A
c9:
	m.StepsLeft = b - 1
	fQ = Fn4361(m, an)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d = fQ
	q = fQ
	goto cY
cU:
	fN = *(*int32)(unsafe.Add(a, uint32(D)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+16)))
	an = fN + 8
	fO = lj
	goto cV
cW:
	lk = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fP = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lk + fP
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8476613, c+fP)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if lm != 6 {
		goto c9
	}
	goto cX
cZ:
	if d == 0 {
		goto c
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lr&64 != 0 {
		goto c
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d)))
	fR = ls - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fR
	if fR == 0 {
		goto c7
	}
	goto c
c0:
	if d == 0 {
		goto d
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lu&64 != 0 {
		goto d
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)))
	fS = lv - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	if fS != 0 {
		goto d
	}
	goto m
c1:
	if d == 0 {
		goto p
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lC&64 != 0 {
		goto p
	}
	lD = *(*int32)(unsafe.Add(a, uint32(d)))
	fV = lD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	if fV != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
p:
	fW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fW&64 != 0 {
		goto c
	}
	lF = *(*int32)(unsafe.Add(a, uint32(g)))
	fX = lF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fX
	if fX != 0 {
		goto c
	}
	if fW&128 != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto c
da:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
c2:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	goto n
c3:
	if d == 0 {
		goto d
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lK&64 != 0 {
		goto d
	}
	lL = *(*int32)(unsafe.Add(a, uint32(d)))
	f0 = lL - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
	if f0 == 0 {
		goto m
	}
	goto d
c4:
	if d == 0 {
		goto q
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lR&64 != 0 {
		goto q
	}
	lS = *(*int32)(unsafe.Add(a, uint32(d)))
	f2 = lS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f2
	if f2 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
q:
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f3&64 != 0 {
		goto c
	}
	lU = *(*int32)(unsafe.Add(a, uint32(h)))
	f4 = lU - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = f4
	if f4 != 0 {
		goto c
	}
	if f3&128 != 0 {
		goto db
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto c
db:
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
	goto c
c5:
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
	goto o
c6:
	if d == 0 {
		goto d
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lZ&64 != 0 {
		goto d
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(d)))
	f7 = l5 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 == 0 {
		goto m
	}
	goto d
h:
	m.StepsLeft = b - 1
	f = Fn2589(m, e, 2)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gH&32 != 0 {
		goto dc
	}
	if f == 11252608 {
		goto dd
	}
	mO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	gI = mO
de:
	as = gI
B:
	mP = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1292(m, l0, e, f, as-f9&base.B2i32(as != 0), f9, l2, base.B2i32(1 < uint32(mP)))
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mR&64 != 0 {
		goto b
	}
	mS = *(*int32)(unsafe.Add(a, uint32(f)))
	gJ = mS - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ
	if gJ != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto b
cJ:
	gc = cg
	goto cK
cM:
	mf = *(*int32)(unsafe.Add(a, uint32(ao)+180))
	gd = *(*int32)(unsafe.Add(a, uint32(mf+ch)))
	if gd != 0 {
		goto df
	}
	gf = -1
dg:
	ap = ap + gf
	ch = ch + 4
	ci = ci - 1
	goto cL
df:
	mg = *(*int32)(unsafe.Add(a, uint32(gd)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(w+mg)+8)))
	if mh != 0 {
		goto dh
	}
	ge = -1
di:
	gf = ge
	goto dg
dh:
	ge = 0
	goto di
cN:
	gg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(gg)
	aq = ap
	cj = gg
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = 10
	gi = base.I32_div_u_s(aq, gh)
	mi = aq - gi*gh | 48
	*(*uint8)(unsafe.Add(a, uint32(cj+c+174))) = uint8(mi)
	ar = cj - 1
	if 9 < uint32(aq) {
		aq = gi
		cj = ar
		goto dj
	}
	gj = 0
	ck = gj - ar
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cl == gj {
		goto dk
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = gk - ar
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cm) < uint32(mj) {
		gm = cl
		gn = gk
		gp = cm
		goto dl
	}
	cn = cm
dm:
	m.StepsLeft = b - 1
	Fn4634(m, l0, cn)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)))
	ml = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	gm = gl
	gn = ml
	gp = cn
dl:
	if ck != 0 {
		goto dn
	}
do:
	mm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mm)+12)) = gp
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	if co == 0 {
		goto dp
	}
	gq = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = gq + 2
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cp) < uint32(mn) {
		gs = co
		gt = gq
		gu = cp
		goto dq
	}
	cq = cp
dr:
	m.StepsLeft = b - 1
	Fn4634(m, l0, cq)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	mp = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	gs = gr
	gt = mp
	gu = cq
dq:
	mq = 31546
	*(*uint16)(unsafe.Add(a, uint32(gs+gt)+16)) = uint16(mq)
	mr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mr)+12)) = gu
	gv = 0
	cr = gv
	cs = gv
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if cr < ms {
		goto dt
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cu == 0 {
		goto du
	}
	mB = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = mB + 1
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cv) < uint32(mC) {
		cx = cv
		gB = cu
		goto dv
	}
	cw = cv
dw:
	m.StepsLeft = b - 1
	Fn4634(m, l0, cw)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = cw
	gB = mE
dv:
	mF = 125
	*(*uint8)(unsafe.Add(a, uint32(cx+gB+15))) = uint8(mF)
	mG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mG)+12)) = cx
	goto b
dk:
	cn = ck
	goto dm
dn:
	base.MemoryCopy(m, gm+gn+16, ar+c+175, ck)
	goto do
dp:
	cq = 2
	goto dr
dt:
	mt = *(*int32)(unsafe.Add(a, uint32(ao)+180))
	ct = *(*int32)(unsafe.Add(a, uint32(mt+cs)))
	if ct == 0 {
		goto C
	}
	mu = *(*int32)(unsafe.Add(a, uint32(ct)))
	E = w + mu
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if mv == 0 {
		goto C
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	m.StepsLeft = b - 1
	Fn1295(m, l0, gw+16, mw)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if my == 10 {
		goto dx
	}
	gz = E
dy:
	gA = 0
	m.StepsLeft = b - 1
	Fn1290(m, l0, gz, l2, gA, gA)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
C:
	cr = cr + 1
	cs = cs + 4
	goto ds
dx:
	gx = *(*int32)(unsafe.Add(a, uint32(E)))
	mz = *(*int32)(unsafe.Add(a, uint32(gx)))
	if mz == 1 {
		goto dz
	}
	gy = E
dA:
	gz = gy
	goto dy
dz:
	gy = gx + 8
	goto dA
du:
	cw = 1
	goto dw
cO:
	cA = 4
	goto cQ
dc:
	m.StepsLeft = b - 1
	cB = Fn4444(m, f)
	a = m.M
	b = m.StepsLeft
	mM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cB != mM {
		gI = cB
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gH & -33
	as = cB
	goto B
dd:
	m.StepsLeft = b - 1
	mN = Fn4444(m, 11252608)
	a = m.M
	b = m.StepsLeft
	as = mN
	goto B
cG:
	gL = c + 80
	m.StepsLeft = b - 1
	mY = Fn1293(m, l0, gL)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn1292(m, l0, gL, c+144, m0, 0, l2, base.B2i32(1 < uint32(m1)))
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn2636(m, F)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	goto b
a3:
	cE = 2
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn2636(m, G)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto b
aJ:
	J = 0
	goto aM
aN:
	g5 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = g5 + g4
	nu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cJ) < uint32(nu) {
		cL = cI
		g7 = g5
		g8 = cJ
		goto aP
	}
	cK = cJ
	goto aO
aQ:
	base.MemoryCopy(m, ha, c+144, J)
	goto aR
aG:
	cO = 2
	goto aI
aD:
	cR = 4
	goto aF
aA:
	cU = 4
	goto aC
}
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, av, f, i, l, N, O, aw, j, P, n, o, Q, p, ax, q int32
	var ay, R, az, S, T, U, aA, r, V, s, aB, t, aC, W, aD, X int32
	var Y, Z, aE, aF, aG, aH, aa, c, g, u, ab, h, aI, ac, ad, ae int32
	var aJ, aK, v, e, w, d, x, aL, af, ag, y, z, ah, ai, aj, A int32
	var ak, al, aM, B, aN, aO, am, an, aP, C, aQ, D, ao, aR, aS, aT int32
	var aU, aV, E, ap, F, aW, G, aX, aq, aY, ar, as, at, aZ, a0, a1 int32
	var k, H, a2, I, a3, J, a4, a5, K, au, a6, a7 int32
	_ = aU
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
	Fn4634(m, l0, q)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = q
	T = R
	U = az
i:
	if n != 0 {
		goto k
	}
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = S
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = V + 2
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aB) {
		X = r
		Y = s
		Z = V
		goto n
	}
	t = s
o:
	m.StepsLeft = b - 1
	Fn4634(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = W
	Y = t
	Z = aD
n:
	aE = 31546
	*(*uint16)(unsafe.Add(a, uint32(X+Z)+16)) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = Y
	if l3 == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aa = 0
	c = aH
	g = l4
	u = aG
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
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aI&4 != 0 {
		goto q
	}
	ac = c + 24
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aJ != 12 {
		v = ac
		e = c
		w = ae
		d = ad
		x = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	v = ac
	e = aK
	w = ae
	d = ad
	x = h
e:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aL == 0 {
		k = g
		goto b
	}
	if g&1 != 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = aM
f:
	m.StepsLeft = b - 1
	Fn1295(m, l0, d+16, B)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aR != 7 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aS != aT {
		goto c
	}
	m.StepsLeft = b - 1
	aU = Fn1291(m, l5, l1, l6)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ap + 2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(aW) {
		ar = E
		as = F
		at = ap
		goto x
	}
	G = F
y:
	m.StepsLeft = b - 1
	Fn4634(m, l0, G)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = aq
	as = G
	at = aY
x:
	aZ = 15182
	*(*uint16)(unsafe.Add(a, uint32(ar+at)+16)) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = as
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
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = a2 + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(a3) {
		K = I
		au = H
		goto A
	}
	J = I
B:
	m.StepsLeft = b - 1
	Fn4634(m, l0, J)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	au = a5
A:
	a6 = 125
	*(*uint8)(unsafe.Add(a, uint32(K+au+15))) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = K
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
	Fn1294(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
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
	z = 8487764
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
	Fn1290(m, l0, D, l5, l6, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	k = g
	goto b
u:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if aP == 1 {
		goto F
	}
	C = e
G:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	D = C
	ao = aQ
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
func Fn2692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cX, q, cY, e, g, cZ, c0, c1, ah, c2, c3, c4, c5, ai, c6, c7 int32
	var c8, c9, da, db, aj, dc, dd, de, df, dg, az, dh, di, dj, dk, aA int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, R int32
	var dA, dB, aB, aC, dC, c, dD, f, dE, dF, dG, S, dH, dI, aD, dJ int32
	var dK, dL, aE, j, dM, dN, dO, dP, dQ, ak, dR, dS, dT, dU, dV, aF int32
	var dW, dX, aG, dY, dZ, aH, d0, d1, d2, d3, d4, aI, d5, d6, aJ, d7 int32
	var d8, aK, d9, ea, eb, ec, aL, ed, ee, r, ef, aM, aN, eg, eh, aO int32
	var ei, ej, ek, el, em, T, en, eo, ep, eq, er, es, et, eu, ev, aP int32
	var k, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, aQ, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, aR, eR, eS, eT, eU, eV, eW, eX, eY int32
	var s, eZ, aS, e0, e1, e2, e3, e4, e5, e6, aT, U, e7, e8, e9, fa int32
	var aU, al, fb, fc, fd, fe, ff, aV, V, fg, fh, fi, fj, aW, am, fk int32
	var fl, fm, fn, fo, aX, an, fp, fq, fr, fs, ft, aY, W, fu, fv, fw int32
	var fx, aZ, ao, fy, fz, fA, fB, fC, a0, ap, fD, fE, fF, fG, fH, a1 int32
	var aq, fI, fJ, fK, fL, a2, fM, fN, fO, a3, fP, fQ, fR, a4, fS, t int32
	var a5, fT, fU, fV, ar, fW, a6, a7, fX, l, fY, X, fZ, f0, f1, O int32
	var f2, f3, a8, a9, f4, f5, f6, f7, ba, f8, f9, ga, i, Y, gb, gc int32
	var gd, as, ge, bb, bc, gf, gg, gh, gi, gj, gk, P, gl, gm, bd, gn int32
	var d, gp, be, gq, gr, gs, h, gt, bf, gu, u, gv, gw, gx, bg, gy int32
	var bh, gz, gA, v, gB, gC, gD, bi, gE, bj, gF, bk, gG, w, gH, gI int32
	var gJ, bl, gK, bm, gL, gM, x, gN, gO, gP, bn, gQ, bo, gR, gS, y int32
	var gT, gU, gV, bp, gW, bq, gX, gY, z, gZ, g0, g1, br, g2, bs, g3 int32
	var g4, A, g5, g6, g7, bt, g8, bu, g9, ha, B, hb, hc, hd, bv, he int32
	var bw, hf, hg, C, hh, hi, hj, bx, hk, by, hl, n, hm, bz, hn, ho int32
	var hp, hq, bA, hr, bB, hs, ht, D, hu, hv, bC, bD, hw, bE, hx, bF int32
	var hy, hz, hA, bG, hB, hC, hD, Z, hE, hF, E, hG, hH, bH, bI, hI int32
	var bJ, hJ, bK, hK, bL, hL, hM, bM, hN, hO, hP, aa, hQ, hR, F, hS int32
	var hT, bN, bO, hU, bP, hV, bQ, hW, hX, hY, bR, hZ, h0, h1, ab, h2 int32
	var h3, G, h4, h5, bS, bT, h6, bU, h7, bV, h8, h9, ia, ac, ib, ic int32
	var id, at, ie, bW, ig, ih, ii, ij, ik, il, im, ad, in, io, H, ip int32
	var iq, bX, bY, ir, bZ, is, b0, it, iu, iv, b1, iw, ix, iy, I, iz int32
	var b2, iA, iB, iC, iD, b3, iE, iF, iG, iH, iI, J, iJ, iK, b4, b5 int32
	var iL, b6, iM, b7, iN, iO, iP, b8, iQ, iR, iS, Q, iT, b9, iU, iV int32
	var iW, iX, iY, K, iZ, i0, ca, cb, i1, cc, i2, cd, i3, i4, i5, ce int32
	var i6, i7, i8, cf, ae, i9, ja, L, jb, jc, cg, ch, jd, ci, je, cj int32
	var jf, jg, jh, ji, o, ck, af, jj, jk, jl, au, jm, jn, jo, jp, av int32
	var jq, jr, cl, cm, js, p, ag, jt, ju, jv, aw, jw, cn, co, jx, jy int32
	var jz, jA, cp, jB, jC, jD, cq, cr, jE, jF, jG, cs, ax, jH, jI, N int32
	var jJ, ay, jK, jL, jM, ct, jN, cu, jO int32
	var cv, cw, cx, cy, cz, cA, cB, jP, cC, cD, cE, cF, cG, cH, cI, jQ int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dR, dW, d0, d5, d9, ed, ei, eq, eB, eG, eK, eP, eT, eX, e2, gw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gC, gI, gO, gU, g0, g6, hc, hi, hp, hL, h9, ii, iu, iC, iG, iW
	_, _ = jg, jL
	cX = m.G0
	q = cX - 336
	m.G0 = q
	cY = m.G0
	e = cY - 368
	m.G0 = e
	g = e + 40
	base.MemoryFill(m, g, int32(0), int32(328))
	cZ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	c0 = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, 8489295, 11, 1)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = c0
	m.StepsLeft = b - 1
	ah = Fn2887(m, g)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+248)) = 52
	base.MemoryFill(m, g, int32(0), int32(328))
	c3 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, 8481123, 17, 1)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8582688
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = c4
	m.StepsLeft = b - 1
	ai = Fn2887(m, g)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ah
	m.StepsLeft = b - 1
	Fn2886(m, ai, 1, e+32)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+248)) = 53
	c8 = *(*int32)(unsafe.Add(a, _consts[20]))
	base.MemoryFill(m, g, int32(0), int32(328))
	c9 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, 8438359, 8, 1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8582768
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = da
	m.StepsLeft = b - 1
	aj = Fn2887(m, g)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c8
	m.StepsLeft = b - 1
	Fn2886(m, aj, 1, e+16)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+248)) = 54
	base.MemoryFill(m, g, int32(0), int32(328))
	de = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, 8488889, 12, 1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8583024
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = df
	m.StepsLeft = b - 1
	az = Fn2887(m, g)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = az
	*(*int32)(unsafe.Add(a, uint32(az)+248)) = 55
	base.MemoryFill(m, g, int32(0), int32(328))
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	dj = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, 8415349, 11, 1)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8583168
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dj
	m.StepsLeft = b - 1
	aA = Fn2887(m, g)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+248)) = 56
	base.MemoryFill(m, g, int32(0), int32(328))
	dm = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, 8489073, 9, 1)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8583456
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dn
	m.StepsLeft = b - 1
	dp = Fn2887(m, g)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = dp
	base.MemoryFill(m, g, int32(0), int32(328))
	dr = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ds = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, 8490091, 10, 1)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8583536
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ds
	m.StepsLeft = b - 1
	du = Fn2887(m, g)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = du
	dw = *(*int32)(unsafe.Add(a, _consts[22]))
	base.MemoryFill(m, g, int32(0), int32(328))
	dx = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	dy = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, 8437942, 16, 1)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8583616
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dy
	m.StepsLeft = b - 1
	R = Fn2884(m, g, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	m.StepsLeft = b - 1
	Fn2886(m, R, 1, e)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = R
	*(*int32)(unsafe.Add(a, uint32(R)+248)) = 57
	aB = 11164116
	*(*int32)(unsafe.Add(a, uint32(R)+236)) = aB
	base.MemoryCopy(m, aB, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[28])) = 58
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = aC
	m.G0 = e + 368
	dC = m.G0
	c = dC - 672
	m.G0 = c
	dD = *(*int32)(unsafe.Add(a, _consts[26]))
	f = c + 344
	base.MemoryFill(m, f, aC, int32(328))
	dE = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	dF = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, 8488945, 9, 1)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 10152816
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = dF
	m.StepsLeft = b - 1
	S = Fn2887(m, f)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = dD
	m.StepsLeft = b - 1
	Fn2886(m, S, 1, c+160)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = S
	*(*int32)(unsafe.Add(a, uint32(S)+248)) = 1627
	base.MemoryCopy(m, int32(11250108), int32(10147600), int32(104))
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = aD
	base.MemoryFill(m, f, aD, int32(328))
	dJ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	dK = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, 8452239, 9, 1)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 10153120
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = dK
	aE = 0
	m.StepsLeft = b - 1
	j = Fn2884(m, f, aE, aE)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = S
	m.StepsLeft = b - 1
	Fn2886(m, j, 1, c+144)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 6
	dO = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = dO
	dP = *(*int32)(unsafe.Add(a, _consts[3]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = cv
	ak = c + 328
	m.StepsLeft = b - 1
	dR = Fn2894(m, j, dQ, ak, 2, 0, c+136)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cw = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 6
	dT = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = dT
	dU = *(*int32)(unsafe.Add(a, _consts[3]))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = cw
	aF = c + 304
	m.StepsLeft = b - 1
	dW = Fn2894(m, j, dV, aF, 4, 0, c+128)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 4
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aG
	dY = *(*int32)(unsafe.Add(a, _consts[3]))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cx
	aH = c + 280
	m.StepsLeft = b - 1
	d0 = Fn2894(m, j, dZ, aH, 2, aG, c+120)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 6
	d2 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = d2
	cy = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = cy
	d3 = *(*int32)(unsafe.Add(a, _consts[3]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = cy
	aI = c + 256
	m.StepsLeft = b - 1
	d5 = Fn2894(m, j, d4, aI, 2, 0, c+112)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 4
	cz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = cz
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = aJ
	d7 = *(*int32)(unsafe.Add(a, _consts[3]))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = cz
	aK = c + 232
	m.StepsLeft = b - 1
	d9 = Fn2894(m, j, d8, aK, 2, aJ, c+104)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cA = 549755813888
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = cA
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 10170688
	eb = *(*int32)(unsafe.Add(a, _consts[3]))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = cA
	aL = c + 208
	m.StepsLeft = b - 1
	ed = Fn2894(m, j, ec, aL, 4, 0, c+96)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 1
	m.StepsLeft = b - 1
	r = Fn4614(m, 32)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(r))) = 644245094401
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+25)) = uint8(aM)
	cB = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cB
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(r)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = r
	eg = *(*int32)(unsafe.Add(a, _consts[3]))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+100))
	jP = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = jP
	aO = c + 184
	m.StepsLeft = b - 1
	ei = Fn2894(m, j, eh, aO, 4, aM, c+88)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(j)+236)) = 11250108
	base.MemoryFill(m, f, int32(0), int32(328))
	ek = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	el = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, 8451774, 14, 1)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 10153552
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = el
	m.StepsLeft = b - 1
	T = Fn2884(m, f, j, 0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 1
	eo = *(*int32)(unsafe.Add(a, _consts[3]))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cC
	m.StepsLeft = b - 1
	eq = Fn2894(m, T, ep, ak, 2, 0, c+80)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = T
	*(*int32)(unsafe.Add(a, uint32(T)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(T)+236)) = 11250108
	es = *(*int32)(unsafe.Add(a, _consts[30]))
	base.MemoryFill(m, f, int32(0), int32(328))
	et = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	eu = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, 8439661, 5, 1)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 10153760
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = eu
	aP = 0
	m.StepsLeft = b - 1
	k = Fn2884(m, f, aP, aP)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = es
	m.StepsLeft = b - 1
	Fn2886(m, k, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 6
	ey = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ey
	ez = *(*int32)(unsafe.Add(a, _consts[3]))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cD
	m.StepsLeft = b - 1
	eB = Fn2894(m, k, eA, ak, 2, 0, c+56)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cE = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 6
	eD = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = eD
	eE = *(*int32)(unsafe.Add(a, _consts[3]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cE
	m.StepsLeft = b - 1
	eG = Fn2894(m, k, eF, aF, 4, 0, c+48)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 4
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aQ
	eI = *(*int32)(unsafe.Add(a, _consts[3]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cF
	m.StepsLeft = b - 1
	eK = Fn2894(m, k, eJ, aH, 2, aQ, c+40)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 6
	eM = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = eM
	cG = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = cG
	eN = *(*int32)(unsafe.Add(a, _consts[3]))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cG
	m.StepsLeft = b - 1
	eP = Fn2894(m, k, eO, aI, 2, 0, c+32)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = aR
	cH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = cH
	eR = *(*int32)(unsafe.Add(a, _consts[3]))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cH
	m.StepsLeft = b - 1
	eT = Fn2894(m, k, eS, aK, 2, aR, c+24)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cI = 549755813888
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 10170688
	eV = *(*int32)(unsafe.Add(a, _consts[3]))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cI
	m.StepsLeft = b - 1
	eX = Fn2894(m, k, eW, aL, 4, 0, c+16)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 1
	m.StepsLeft = b - 1
	s = Fn4614(m, 32)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(s))) = 644245094401
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+25)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cB
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = s
	e0 = *(*int32)(unsafe.Add(a, _consts[3]))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+100))
	jQ = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = jQ
	m.StepsLeft = b - 1
	e2 = Fn2894(m, k, e1, aO, 4, aS, c+8)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(k)+236)) = 11250108
	base.MemoryFill(m, f, int32(0), int32(328))
	e4 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	e5 = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, 8439498, 12, 1)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = e5
	m.StepsLeft = b - 1
	U = Fn2884(m, f, k, aT)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = U
	*(*int32)(unsafe.Add(a, uint32(U)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(U)+236)) = 11250108
	base.MemoryFill(m, f, int32(0), int32(328))
	e8 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	e9 = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, 8439446, 10, 1)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = e9
	m.StepsLeft = b - 1
	al = Fn2884(m, f, U, aU)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = al
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(al)+236)) = 11250108
	fc = *(*int32)(unsafe.Add(a, _consts[36]))
	base.MemoryFill(m, f, int32(0), int32(328))
	fd = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fe = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, 8439457, 9, 1)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fe
	m.StepsLeft = b - 1
	V = Fn2884(m, f, fc, aV)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = V
	*(*int32)(unsafe.Add(a, uint32(V)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(V)+236)) = 11250108
	base.MemoryFill(m, f, int32(0), int32(328))
	fh = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fi = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, 8439262, 18, 1)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fi
	m.StepsLeft = b - 1
	am = Fn2884(m, f, V, aW)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = am
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(am)+236)) = 11250108
	fl = *(*int32)(unsafe.Add(a, _consts[36]))
	base.MemoryFill(m, f, int32(0), int32(328))
	fm = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fn = m.T0[fm].(func(*base.Module, int32, int32, int32) int32)(m, 8439425, 10, 1)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fn
	m.StepsLeft = b - 1
	an = Fn2884(m, f, fl, aX)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = an
	*(*int32)(unsafe.Add(a, uint32(an)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(an)+236)) = 11250108
	fq = *(*int32)(unsafe.Add(a, _consts[36]))
	base.MemoryFill(m, f, int32(0), int32(328))
	fr = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fs = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, 8439526, 15, 1)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fs
	m.StepsLeft = b - 1
	W = Fn2884(m, f, fq, aY)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = W
	*(*int32)(unsafe.Add(a, uint32(W)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(W)+236)) = 11250108
	base.MemoryFill(m, f, int32(0), int32(328))
	fv = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fw = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, 8439308, 19, 1)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fw
	m.StepsLeft = b - 1
	ao = Fn2884(m, f, W, aZ)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(ao)+236)) = 11250108
	fz = *(*int32)(unsafe.Add(a, _consts[36]))
	base.MemoryFill(m, f, int32(0), int32(328))
	fA = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fB = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, 8439405, 19, 1)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fB
	m.StepsLeft = b - 1
	ap = Fn2884(m, f, fz, a0)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(ap)+236)) = 11250108
	fE = *(*int32)(unsafe.Add(a, _consts[34]))
	base.MemoryFill(m, f, int32(0), int32(328))
	fF = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fG = m.T0[fF].(func(*base.Module, int32, int32, int32) int32)(m, 8451640, 25, 1)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fG
	m.StepsLeft = b - 1
	aq = Fn2884(m, f, fE, a1)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(aq)+236)) = 11250108
	base.MemoryFill(m, int32(11250240), int32(0), int32(328))
	fJ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fK = m.T0[fJ].(func(*base.Module, int32, int32, int32) int32)(m, 8405863, 10, 1)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 10147600
	*(*int32)(unsafe.Add(a, _consts[47])) = fK
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = a2
	base.MemoryFill(m, int32(11250568), a2, int32(328))
	fM = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, 8405850, 12, 1)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 10147600
	*(*int32)(unsafe.Add(a, _consts[50])) = fN
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = a3
	m.G0 = c + 672
	base.MemoryFill(m, int32(11163756), a3, int32(328))
	fP = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fQ = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, 8442057, 18, 1)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = fQ
	*(*int32)(unsafe.Add(a, _consts[53])) = 8582548
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = a4
	fS = m.G0
	t = fS - 336
	m.G0 = t
	a5 = t + 8
	base.MemoryFill(m, a5, a4, int32(328))
	fT = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fU = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, 8482480, 7, 1)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+324)) = 10147104
	*(*int32)(unsafe.Add(a, uint32(t)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = fU
	m.StepsLeft = b - 1
	ar = Fn2884(m, a5, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+248)) = 1456
	a6 = 11249504
	*(*int32)(unsafe.Add(a, uint32(ar)+236)) = a6
	base.MemoryCopy(m, a6, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[56])) = 1457
	*(*int32)(unsafe.Add(a, _consts[57])) = 1458
	*(*int32)(unsafe.Add(a, _consts[58])) = 1459
	*(*int32)(unsafe.Add(a, _consts[59])) = 1460
	*(*int32)(unsafe.Add(a, _consts[60])) = 1461
	*(*int32)(unsafe.Add(a, _consts[61])) = 1462
	*(*int32)(unsafe.Add(a, _consts[62])) = 1463
	*(*int32)(unsafe.Add(a, _consts[63])) = 1464
	a7 = 336
	m.G0 = t + a7
	fX = m.G0
	l = fX - a7
	m.G0 = l
	fY = *(*int32)(unsafe.Add(a, _consts[22]))
	X = l + 8
	base.MemoryFill(m, X, int32(0), int32(328))
	fZ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	f0 = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, 8438746, 9, 1)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+324)) = 10148304
	*(*int32)(unsafe.Add(a, uint32(l)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f0
	m.StepsLeft = b - 1
	O = Fn2884(m, X, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fY
	m.StepsLeft = b - 1
	Fn2886(m, O, 1, l)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = O
	*(*int32)(unsafe.Add(a, uint32(O)+252)) = 1525
	*(*int32)(unsafe.Add(a, uint32(O)+248)) = 1526
	a8 = 11249840
	*(*int32)(unsafe.Add(a, uint32(O)+236)) = a8
	base.MemoryCopy(m, a8, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[65])) = 1527
	*(*int32)(unsafe.Add(a, _consts[66])) = 1528
	*(*int32)(unsafe.Add(a, _consts[67])) = 1529
	*(*int32)(unsafe.Add(a, _consts[68])) = 1530
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = a9
	f4 = *(*int32)(unsafe.Add(a, _consts[34]))
	base.MemoryFill(m, X, a9, int32(328))
	f5 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	f6 = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, 8451749, 24, 1)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l)+324)) = ba
	*(*int32)(unsafe.Add(a, uint32(l)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f6
	m.StepsLeft = b - 1
	f8 = Fn2884(m, X, f4, ba)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = f8
	m.G0 = l + 336
	ga = m.G0
	i = ga - 352
	m.G0 = i
	Y = i + 24
	base.MemoryFill(m, Y, int32(0), int32(328))
	gb = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	gc = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, 8494540, 13, 1)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+340)) = 10147712
	*(*int32)(unsafe.Add(a, uint32(i)+260)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gc
	m.StepsLeft = b - 1
	as = Fn2884(m, Y, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = as
	*(*int32)(unsafe.Add(a, uint32(as)+248)) = 1496
	bb = 11249620
	*(*int32)(unsafe.Add(a, uint32(as)+236)) = bb
	base.MemoryCopy(m, bb, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[72])) = 1497
	*(*int32)(unsafe.Add(a, _consts[73])) = 1498
	*(*int32)(unsafe.Add(a, _consts[74])) = 8
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = bc
	gf = *(*int32)(unsafe.Add(a, _consts[24]))
	gg = *(*int32)(unsafe.Add(a, _consts[25]))
	gh = *(*int32)(unsafe.Add(a, _consts[21]))
	base.MemoryFill(m, Y, bc, int32(328))
	gi = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	gj = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, 8447955, 7, 1)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+340)) = 10147888
	*(*int32)(unsafe.Add(a, uint32(i)+260)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gj
	m.StepsLeft = b - 1
	P = Fn2884(m, Y, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(i))) = gf
	m.StepsLeft = b - 1
	Fn2886(m, P, 3, i)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = P
	*(*int32)(unsafe.Add(a, uint32(P)+252)) = 1499
	*(*int32)(unsafe.Add(a, uint32(P)+248)) = 1500
	bd = 11249728
	*(*int32)(unsafe.Add(a, uint32(P)+236)) = bd
	base.MemoryCopy(m, bd, int32(10147600), int32(100))
	*(*int32)(unsafe.Add(a, _consts[77])) = 1501
	*(*int32)(unsafe.Add(a, _consts[78])) = 1502
	*(*int32)(unsafe.Add(a, _consts[79])) = 1503
	*(*int32)(unsafe.Add(a, _consts[80])) = 1504
	*(*int32)(unsafe.Add(a, _consts[81])) = 1505
	*(*int32)(unsafe.Add(a, _consts[82])) = 1506
	*(*int32)(unsafe.Add(a, _consts[83])) = 1507
	*(*int32)(unsafe.Add(a, _consts[84])) = 48
	*(*int32)(unsafe.Add(a, _consts[85])) = 1508
	*(*int32)(unsafe.Add(a, _consts[86])) = 1509
	m.G0 = i + 352
	gn = m.G0
	d = gn - 688
	m.G0 = d
	m.StepsLeft = b - 1
	Fn4429(m, 11159452, 8, 9, 1)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	be = d + 360
	base.MemoryFill(m, be, int32(0), int32(328))
	gq = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	gr = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8581744
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = gr
	m.StepsLeft = b - 1
	h = Fn2884(m, be, 0, 32)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = 4
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = bf
	gu = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	u = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, 8522427, 12, bf)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	cJ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = cJ
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = cJ
	m.StepsLeft = b - 1
	gw = Fn2905(m, h, u, d+344, 1, 0, d+112)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bg&64 != 0 {
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = gy - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto b
	}
	if bg&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4610(m, u)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = 2
	gA = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	v = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, 8527017, 15, 1)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	cK = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = cK
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = cK
	m.StepsLeft = b - 1
	gC = Fn2905(m, h, v, d+328, 1, 0, d+104)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bi&64 != 0 {
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	bj = gE - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto c
	}
	if bi&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4610(m, v)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
c:
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = bk
	gG = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	w = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, 8532737, 13, 1)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	cL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = cL
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = cL
	m.StepsLeft = b - 1
	gI = Fn2905(m, h, w, d+296, 1, 0, d+96)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bl&64 != 0 {
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = gK - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto d
	}
	if bl&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4610(m, w)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = 8
	gM = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	x = m.T0[gM].(func(*base.Module, int32, int32, int32) int32)(m, 8519263, 15, 1)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	cM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = cM
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = cM
	m.StepsLeft = b - 1
	gO = Fn2905(m, h, x, d+272, 1, 0, d+88)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bn&64 != 0 {
		goto e
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(x)))
	bo = gQ - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto e
	}
	if bn&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 16
	gS = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	y = m.T0[gS].(func(*base.Module, int32, int32, int32) int32)(m, 8521231, 21, 1)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	cN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cN
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = cN
	m.StepsLeft = b - 1
	gU = Fn2905(m, h, y, d+248, 1, 0, d+80)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bp&64 != 0 {
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)))
	bq = gW - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	if bq != 0 {
		goto f
	}
	if bp&128 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4610(m, y)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 32
	gY = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	z = m.T0[gY].(func(*base.Module, int32, int32, int32) int32)(m, 8525048, 16, 1)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	cO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cO
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = cO
	m.StepsLeft = b - 1
	g0 = Fn2905(m, h, z, d+224, 1, 0, d+72)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if br&64 != 0 {
		goto g
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(z)))
	bs = g2 - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		goto g
	}
	if br&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4610(m, z)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 64
	g4 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	A = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, 8521215, 15, 1)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cP
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = cP
	m.StepsLeft = b - 1
	g6 = Fn2905(m, h, A, d+200, 1, 0, d - -64)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bt&64 != 0 {
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	bu = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		goto h
	}
	if bt&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4610(m, A)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 127
	ha = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	B = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, 8528075, 10, 1)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	cQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cQ
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = cQ
	m.StepsLeft = b - 1
	hc = Fn2905(m, h, B, d+176, 1, 0, d+56)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bv&64 != 0 {
		goto i
	}
	he = *(*int32)(unsafe.Add(a, uint32(B)))
	bw = he - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto i
	}
	if bv&128 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4610(m, B)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 128
	hg = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	C = m.T0[hg].(func(*base.Module, int32, int32, int32) int32)(m, 8532100, 13, 1)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	cR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cR
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = cR
	m.StepsLeft = b - 1
	hi = Fn2905(m, h, C, d+152, 1, 0, d+48)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bx&64 != 0 {
		goto j
	}
	hk = *(*int32)(unsafe.Add(a, uint32(C)))
	by = hk - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto j
	}
	if bx&128 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4610(m, C)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = 0
	m.StepsLeft = b - 1
	n = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(n))) = 644245094401
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+21)) = uint8(bz)
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(hn)
	ho = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ho
	cS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = cS
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cS
	m.StepsLeft = b - 1
	hp = Fn2894(m, h, n, d+128, 1, bz, d+40)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bA&64 != 0 {
		goto k
	}
	hr = *(*int32)(unsafe.Add(a, uint32(n)))
	bB = hr - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto k
	}
	if bA&128 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
k:
	ht = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	D = m.T0[ht].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bC = 0
	m.StepsLeft = b - 1
	bD = Fn157(m, h+300, D, 1, base.B2i32(hv != 2), bC, bC)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bE&64 != 0 {
		goto l
	}
	hx = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = hx - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto l
	}
	if bE&128 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4610(m, D)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(bD)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bD)+40)) = 1
	*(*int32)(unsafe.Add(a, _consts[89])) = h
	m.StepsLeft = b - 1
	hz = Fn159(m, h)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hz)+8)) = 10
	bG = d + 360
	base.MemoryFill(m, bG, int32(0), int32(328))
	hB = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	hC = m.T0[hB].(func(*base.Module, int32, int32, int32) int32)(m, 8491091, 20, 1)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8581840
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = hC
	m.StepsLeft = b - 1
	Z = Fn2884(m, bG, 0, 32)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	E = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bH = 0
	m.StepsLeft = b - 1
	bI = Fn157(m, Z+300, E, 1, base.B2i32(hH != 2), bH, bH)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bJ&64 != 0 {
		goto m
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(E)))
	bK = hJ - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto m
	}
	if bJ&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4610(m, E)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
m:
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(bI)+48)) = bL
	*(*int32)(unsafe.Add(a, uint32(bI)+40)) = bL
	*(*int32)(unsafe.Add(a, _consts[90])) = Z
	m.StepsLeft = b - 1
	hL = Fn159(m, Z)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	bM = d + 360
	base.MemoryFill(m, bM, int32(0), int32(328))
	hN = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	hO = m.T0[hN].(func(*base.Module, int32, int32, int32) int32)(m, 8424487, 22, 1)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8581920
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = hO
	m.StepsLeft = b - 1
	aa = Fn2884(m, bM, 0, 32)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	F = m.T0[hR].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bN = 0
	m.StepsLeft = b - 1
	bO = Fn157(m, aa+300, F, 1, base.B2i32(hT != 2), bN, bN)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bP&64 != 0 {
		goto n
	}
	hV = *(*int32)(unsafe.Add(a, uint32(F)))
	bQ = hV - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	if bQ != 0 {
		goto n
	}
	if bP&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4610(m, F)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(bO)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bO)+40)) = 1
	*(*int32)(unsafe.Add(a, _consts[91])) = aa
	m.StepsLeft = b - 1
	hX = Fn159(m, aa)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hX)+8)) = 11
	bR = d + 360
	base.MemoryFill(m, bR, int32(0), int32(328))
	hZ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	h0 = m.T0[hZ].(func(*base.Module, int32, int32, int32) int32)(m, 8441695, 18, 1)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8581984
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = h0
	m.StepsLeft = b - 1
	ab = Fn2884(m, bR, 0, 8224)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	G = m.T0[h3].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bS = 0
	m.StepsLeft = b - 1
	bT = Fn157(m, ab+300, G, 1, base.B2i32(h5 != 2), bS, bS)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bU&64 != 0 {
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(G)))
	bV = h7 - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		goto o
	}
	if bU&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4610(m, G)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(bT)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bT)+40)) = 32
	*(*int32)(unsafe.Add(a, _consts[92])) = ab
	m.StepsLeft = b - 1
	h9 = Fn159(m, ab)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	base.MemoryCopy(m, int32(11159508), int32(10147600), int32(100))
	*(*int32)(unsafe.Add(a, _consts[93])) = 12
	ac = d + 360
	base.MemoryFill(m, ac, int32(0), int32(328))
	ib = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ic = m.T0[ib].(func(*base.Module, int32, int32, int32) int32)(m, 8479577, 23, 1)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8582048
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = ic
	m.StepsLeft = b - 1
	at = Fn2884(m, ac, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	cT = 4389456576512
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = cT
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = bW
	ig = *(*int32)(unsafe.Add(a, _consts[3]))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cT
	m.StepsLeft = b - 1
	ii = Fn2894(m, at, ih, d+344, 132, bW, d+32)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = at
	*(*int32)(unsafe.Add(a, uint32(at)+236)) = 11159508
	base.MemoryFill(m, ac, int32(0), int32(328))
	ik = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	il = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, 8492952, 8, 1)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8582224
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = il
	m.StepsLeft = b - 1
	ad = Fn2884(m, ac, 0, 8224)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	H = m.T0[io].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bX = 0
	m.StepsLeft = b - 1
	bY = Fn157(m, ad+300, H, 1, base.B2i32(iq != 2), bX, bX)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bZ&64 != 0 {
		goto p
	}
	is = *(*int32)(unsafe.Add(a, uint32(H)))
	b0 = is - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto p
	}
	if bZ&128 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4610(m, H)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(bY)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bY)+40)) = 12
	*(*int32)(unsafe.Add(a, _consts[95])) = ad
	m.StepsLeft = b - 1
	iu = Fn159(m, ad)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	b1 = d + 360
	base.MemoryFill(m, b1, int32(0), int32(328))
	iw = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ix = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, 8504496, 10, 1)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8582288
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = ix
	m.StepsLeft = b - 1
	I = Fn2884(m, b1, 0, 8224)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	cU = 283467841536
	*(*int64)(unsafe.Add(a, uint32(d)+296)) = cU
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = b2
	iA = *(*int32)(unsafe.Add(a, _consts[3]))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+108))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cU
	m.StepsLeft = b - 1
	iC = Fn2894(m, I, iB, d+344, 129, b2, d+24)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	cV = 283467841536
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = cV
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = b3
	iE = *(*int32)(unsafe.Add(a, _consts[3]))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+316))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cV
	m.StepsLeft = b - 1
	iG = Fn2894(m, I, iF, d+328, 129, b3, d+16)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	J = m.T0[iI].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	b4 = 0
	m.StepsLeft = b - 1
	b5 = Fn157(m, I+300, J, 1, base.B2i32(iK != 2), b4, b4)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if b6&64 != 0 {
		goto q
	}
	iM = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = iM - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto q
	}
	if b6&128 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4610(m, J)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b5)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(b5)+40)) = 87
	*(*int32)(unsafe.Add(a, _consts[96])) = I
	m.StepsLeft = b - 1
	iO = Fn159(m, I)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iO)+8)) = 13
	b8 = d + 360
	base.MemoryFill(m, b8, int32(0), int32(328))
	iQ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	iR = m.T0[iQ].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8582400
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = iR
	m.StepsLeft = b - 1
	Q = Fn2884(m, b8, 0, 8224)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	cW = 283467841536
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = cW
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = b9
	iU = *(*int32)(unsafe.Add(a, _consts[3]))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+108))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cW
	m.StepsLeft = b - 1
	iW = Fn2894(m, Q, iV, d+344, 129, b9, d+8)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	K = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ca = 0
	m.StepsLeft = b - 1
	cb = Fn157(m, Q+300, K, 1, base.B2i32(i0 != 2), ca, ca)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if cc&64 != 0 {
		goto r
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(K)))
	cd = i2 - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto r
	}
	if cc&128 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4610(m, K)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(cb)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(cb)+40)) = 6
	*(*int32)(unsafe.Add(a, _consts[97])) = Q
	m.StepsLeft = b - 1
	i4 = Fn159(m, Q)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i4)+8)) = 14
	ce = d + 360
	base.MemoryFill(m, ce, int32(0), int32(328))
	i6 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	i7 = m.T0[i6].(func(*base.Module, int32, int32, int32) int32)(m, 8454321, 23, 1)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = i7
	m.StepsLeft = b - 1
	ae = Fn2884(m, ce, cf, 8224)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	L = m.T0[ja].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cg = 0
	m.StepsLeft = b - 1
	ch = Fn157(m, ae+300, L, 1, base.B2i32(jc != 2), cg, cg)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ci&64 != 0 {
		goto s
	}
	je = *(*int32)(unsafe.Add(a, uint32(L)))
	cj = je - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto s
	}
	if ci&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4610(m, L)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(ch)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(ch)+40)) = 127
	*(*int32)(unsafe.Add(a, _consts[98])) = ae
	m.StepsLeft = b - 1
	jg = Fn159(m, ae)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	m.G0 = d + 688
	ji = m.G0
	o = ji - 336
	m.G0 = o
	ck = 8
	af = o + ck
	base.MemoryFill(m, af, int32(0), int32(328))
	jj = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	jk = m.T0[jj].(func(*base.Module, int32, int32, int32) int32)(m, 8461076, ck, 1)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+324)) = 8584160
	*(*int32)(unsafe.Add(a, uint32(o)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jk
	m.StepsLeft = b - 1
	au = Fn2887(m, af)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = au
	*(*int32)(unsafe.Add(a, uint32(au)+248)) = 77
	base.MemoryFill(m, af, int32(0), int32(328))
	jn = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	jo = m.T0[jn].(func(*base.Module, int32, int32, int32) int32)(m, 8461115, 10, 1)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+324)) = 8584224
	*(*int32)(unsafe.Add(a, uint32(o)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jo
	m.StepsLeft = b - 1
	av = Fn2887(m, af)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	m.StepsLeft = b - 1
	Fn2886(m, av, 1, o)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = av
	*(*int32)(unsafe.Add(a, uint32(av)+248)) = 78
	base.MemoryCopy(m, int32(11164436), int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[101])) = 79
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = cl
	cm = 336
	m.G0 = o + cm
	js = m.G0
	p = js - cm
	m.G0 = p
	ag = p + 8
	base.MemoryFill(m, ag, cl, int32(328))
	jt = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ju = m.T0[jt].(func(*base.Module, int32, int32, int32) int32)(m, 8444669, 5, 1)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+324)) = 10148752
	*(*int32)(unsafe.Add(a, uint32(p)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ju
	m.StepsLeft = b - 1
	aw = Fn2884(m, ag, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+248)) = 1547
	cn = 11249960
	*(*int32)(unsafe.Add(a, uint32(aw)+236)) = cn
	base.MemoryCopy(m, cn, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[104])) = 1548
	*(*int32)(unsafe.Add(a, _consts[105])) = 1549
	*(*int32)(unsafe.Add(a, _consts[106])) = 1550
	co = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = co
	jx = *(*int32)(unsafe.Add(a, _consts[36]))
	base.MemoryFill(m, ag, co, int32(328))
	jy = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	jz = m.T0[jy].(func(*base.Module, int32, int32, int32) int32)(m, 8439297, 10, 1)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+324)) = 10149264
	*(*int32)(unsafe.Add(a, uint32(p)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = jz
	m.StepsLeft = b - 1
	cp = Fn2884(m, ag, jx, 32)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = cp
	jC = *(*int32)(unsafe.Add(a, _consts[36]))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+248))
	*(*int32)(unsafe.Add(a, uint32(cp)+248)) = jD
	m.G0 = p + 336
	cq = 8
	cr = q + cq
	base.MemoryFill(m, cr, int32(0), int32(328))
	jE = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	jF = m.T0[jE].(func(*base.Module, int32, int32, int32) int32)(m, 8416158, cq, 1)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(q)+324)) = cs
	*(*int32)(unsafe.Add(a, uint32(q)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = jF
	m.StepsLeft = b - 1
	ax = Fn2884(m, cr, cs, 32768)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	jI = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	N = m.T0[jI].(func(*base.Module, int32, int32, int32) int32)(m, 8424487, 22, 1)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	ay = 0
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	m.StepsLeft = b - 1
	jL = Fn157(m, ax+300, N, ay, base.B2i32(jK != 2), ay, ay)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ct&64 != 0 {
		goto t
	}
	jN = *(*int32)(unsafe.Add(a, uint32(N)))
	cu = jN - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto t
	}
	if ct&128 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4610(m, N)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, _consts[109])) = ax
	m.G0 = q + 336
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn6156(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	m.StepsLeft = b - 1
	Fn6156(m, v)
	a = m.M
	b = m.StepsLeft
	goto c
w:
	m.StepsLeft = b - 1
	Fn6156(m, w)
	a = m.M
	b = m.StepsLeft
	goto d
x:
	m.StepsLeft = b - 1
	Fn6156(m, x)
	a = m.M
	b = m.StepsLeft
	goto e
y:
	m.StepsLeft = b - 1
	Fn6156(m, y)
	a = m.M
	b = m.StepsLeft
	goto f
z:
	m.StepsLeft = b - 1
	Fn6156(m, z)
	a = m.M
	b = m.StepsLeft
	goto g
A:
	m.StepsLeft = b - 1
	Fn6156(m, A)
	a = m.M
	b = m.StepsLeft
	goto h
B:
	m.StepsLeft = b - 1
	Fn6156(m, B)
	a = m.M
	b = m.StepsLeft
	goto i
C:
	m.StepsLeft = b - 1
	Fn6156(m, C)
	a = m.M
	b = m.StepsLeft
	goto j
D:
	m.StepsLeft = b - 1
	Fn6156(m, n)
	a = m.M
	b = m.StepsLeft
	goto k
E:
	m.StepsLeft = b - 1
	Fn6156(m, D)
	a = m.M
	b = m.StepsLeft
	goto l
F:
	m.StepsLeft = b - 1
	Fn6156(m, E)
	a = m.M
	b = m.StepsLeft
	goto m
G:
	m.StepsLeft = b - 1
	Fn6156(m, F)
	a = m.M
	b = m.StepsLeft
	goto n
H:
	m.StepsLeft = b - 1
	Fn6156(m, G)
	a = m.M
	b = m.StepsLeft
	goto o
I:
	m.StepsLeft = b - 1
	Fn6156(m, H)
	a = m.M
	b = m.StepsLeft
	goto p
J:
	m.StepsLeft = b - 1
	Fn6156(m, J)
	a = m.M
	b = m.StepsLeft
	goto q
K:
	m.StepsLeft = b - 1
	Fn6156(m, K)
	a = m.M
	b = m.StepsLeft
	goto r
L:
	m.StepsLeft = b - 1
	Fn6156(m, L)
	a = m.M
	b = m.StepsLeft
	goto s
M:
	m.StepsLeft = b - 1
	Fn6156(m, N)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn4219(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ix, c, iy, iz, cS, iA, iB, iC, A, bd, iD, cT, iE, iF, cU int32
	var iG, iH, h, f, av, iI, be, iJ, iK, bf, iL, bg, cV, iM, cW, iN int32
	var P, cX, iO, iP, iQ, iR, cY, cZ, iS, c0, iT, iU, c1, iV, iW, iX int32
	var iY, c2, iZ, i0, i1, i2, i3, i4, c3, i5, c4, i6, c5, i7, i8, i9 int32
	var ja, jb, jc, c6, jd, c7, je, c8, jf, jg, jh, ji, jj, jk, c9, jl int32
	var da, jm, db, jn, jo, jp, dc, bh, aw, bi, jq, ax, dd, jr, js, de int32
	var df, dg, jt, ju, dh, jv, bj, di, jw, jx, jy, jz, jA, jB, jC, dj int32
	var jD, jE, jF, jG, jH, jI, jJ, w, B, ay, jK, bk, jL, jM, bl, jN int32
	var bm, dk, jO, dl, jP, Q, dm, jQ, jR, az, jS, bn, jT, jU, dn, jV int32
	var jW, R, jX, do, jY, jZ, dp, j0, j1, j2, j3, j4, j5, j6, dq, j7 int32
	var j8, r, j9, ka, bo, bp, bq, dr, kb, kc, kd, ke, kf, kg, kh, ki int32
	var kj, kk, kl, br, km, kn, ko, ds, S, kp, dt, kq, kr, ks, kt, du int32
	var dv, ku, dw, kv, kw, kx, ky, aA, aB, l, kz, kA, kB, kC, dx, kD int32
	var kE, dy, kF, kG, dz, kH, kI, kJ, kK, kL, kM, kN, kO, dA, kP, aC int32
	var kQ, kR, dB, kS, kT, kU, kV, kW, kX, dC, kY, bs, kZ, dD, k0, k1 int32
	var k2, k3, k4, k5, dE, k6, aD, k7, k8, dF, k9, la, lb, n, lc, ld int32
	var le, lf, lg, lh, dG, dH, li, lj, lk, ll, lm, ln, lo, lp, lq, dI int32
	var dJ, lr, ls, lt, lu, dK, dL, lv, lw, dM, lx, ly, lz, lA, lB, dN int32
	var lC, lD, lE, dO, lF, dP, lG, dQ, T, lH, lI, lJ, lK, lL, lM, lN int32
	var lO, lP, dR, bt, bu, lQ, lR, lS, lT, lU, lV, lW, lX, dS, lY, lZ int32
	var dT, l2, l3, l4, dU, l5, l6, l7, l8, l9, ma, mb, mc, md, me, dV int32
	var mf, mg, mh, mi, mj, dW, dX, mk, ml, dY, mm, mn, mo, dZ, mp, mq int32
	var mr, d0, ms, mt, mu, mv, mw, d1, mx, my, mz, d2, mA, mB, d3, mC int32
	var mD, mE, mF, mG, mH, mI, d4, aE, mJ, mK, d5, mL, mM, d6, mN, d7 int32
	var d8, mO, d9, ea, mP, mQ, mR, eb, ec, mS, ed, mT, ee, mU, U, mV int32
	var mW, ef, eg, mX, mY, eh, bv, ei, mZ, m0, ej, bw, m1, m2, m3, ek int32
	var m4, m5, V, m6, m7, el, m8, m9, na, em, nb, en, eo, nc, nd, ne int32
	var ep, nf, bx, ng, nh, ni, eq, nj, nk, er, nl, nm, es, nn, no, np int32
	var nq, nr, ns, nt, aF, aG, nu, nv, nw, nx, et, ny, nz, eu, nA, nB int32
	var nC, nD, nE, nF, ev, nG, ew, ex, nH, ey, ez, nI, nJ, nK, eA, eB int32
	var nL, eC, nM, eD, nN, nO, eE, nP, nQ, nR, nS, nT, nU, nV, eF, nW int32
	var eG, eH, nX, eI, eJ, nY, nZ, n0, eK, eL, n1, n2, eM, n3, k, n4 int32
	var aH, n5, by, n6, n7, bz, n8, bA, eN, n9, eO, oa, W, eP, eQ, ob int32
	var eR, oc, eS, od, oe, of, eT, og, oh, oi, oj, ok, ol, om, eU, on int32
	var oo, op, oq, or, eV, C, os, ot, ou, eW, ov, ow, ox, eX, oy, oz int32
	var oA, eY, oB, oC, oD, eZ, e0, oE, e1, e2, oF, oG, oH, e3, bB, oI int32
	var oJ, oK, bC, aI, oL, oM, oN, oO, oP, e4, oQ, e5, oR, e6, oS, bD int32
	var oT, oU, oV, bE, aJ, oW, e7, oX, e8, oY, oZ, e9, o0, o1, fa, o2 int32
	var o3, bF, fb, D, o4, o5, o6, fc, o7, bG, fd, fe, o8, ff, o9, pa int32
	var pb, pc, pd, bH, pe, pf, pg, ph, pi, pj, fg, pk, pl, pm, pn, fh int32
	var po, pp, pq, pr, ps, pt, X, pu, fi, pv, pw, px, py, fj, fk, pz int32
	var pA, pB, fl, pC, pD, pE, pF, pG, e, fm, fn, pH, pI, pJ, pK, aK int32
	var pL, bI, pM, pN, fo, pO, pP, Y, pQ, pR, fp, pS, pT, pU, fq, fr int32
	var pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, aL, p7, bJ, p8 int32
	var p9, bK, qa, bL, fs, qb, ft, qc, Z, fu, fv, qd, qe, fw, qf, fx int32
	var qg, qh, qi, qj, fy, qk, ql, fz, qm, qn, fA, qo, qp, fB, fC, qq int32
	var qr, s, fD, qs, qt, bM, fE, qu, qv, qw, fF, qx, qy, qz, fG, qA int32
	var qB, qC, qD, E, qE, qF, qG, fH, qH, qI, qJ, qK, qL, qM, qN, qO int32
	var aa, qP, qQ, qR, qS, fI, ab, ac, bN, x, ad, qT, aM, qU, qV, qW int32
	var qX, fJ, qY, qZ, bO, fK, bP, q0, fL, q1, q2, q3, fM, bQ, t, q4 int32
	var q5, q6, aN, bR, bS, q7, aO, fN, ae, q8, bT, bU, fO, fP, F, aP int32
	var q9, ra, fQ, G, rb, rc, o, rd, fR, re, rf, rg, rh, ri, fS, rj int32
	var rk, af, rl, fT, rm, rn, ro, aQ, ag, rp, fU, rq, rr, ah, ai, rs int32
	var rt, ru, fV, rv, bV, bW, rw, i, rx, ry, bX, bY, fW, fX, fY, bZ int32
	var fZ, f0, rz, rA, b0, b1, f1, f2, f3, b2, f4, f5, f6, aj, f7, rB int32
	var rC, rD, rE, rF, f8, f9, ga, rG, rH, rI, rJ, rK, gb, gc, aR, rL int32
	var rM, gd, rN, ge, gf, rO, rP, gg, ak, u, b3, gh, gi, rQ, b4, al int32
	var rR, aS, rS, b5, am, rT, rU, rV, rW, H, gj, an, rX, gk, rY, rZ int32
	var r0, gl, gm, r1, r2, aT, b6, r3, r4, r5, r6, p, r7, r8, r9, sa int32
	var sb, sc, gn, sd, se, sf, gp, sg, gq, sh, gr, si, aU, sj, sk, sl int32
	var sm, gs, gt, aV, sn, so, sp, sq, gu, sr, ss, I, aW, gv, gw, st int32
	var gx, su, sv, sw, ao, b7, gy, sx, gz, sy, sz, sA, aX, gA, gB, sB int32
	var gC, sC, aY, gD, sD, sE, sF, sG, sH, gE, b8, sI, gF, b9, j, ca int32
	var y, gG, J, cb, cc, cd, ce, gH, sJ, sK, sL, sM, sN, gI, sO, sP int32
	var sQ, sR, sS, sT, sU, gJ, sV, sW, gK, gL, sX, sY, gM, gN, sZ, s0 int32
	var s1, s2, cf, aZ, s3, s4, gO, s5, s6, s7, s8, s9, gP, gQ, ta, tb int32
	var tc, td, te, tf, a0, d, tg, th, z, gR, ti, tj, tk, tl, tm, gS int32
	var gT, tn, to, tp, tq, gU, gV, tr, ts, tt, tu, tv, gW, ap, gX, cg int32
	var K, gY, tw, gZ, tx, g0, ty, tz, g1, tA, tB, tC, tD, ch, ci, cj int32
	var ck, tE, cl, g2, g3, tF, g4, cm, tG, tH, tI, tJ, g5, a1, tK, tL int32
	var tM, tN, tO, tP, tQ, g, tR, tS, g6, tT, tU, tV, tW, tX, tY, a2 int32
	var tZ, g7, t0, t1, L, t2, t3, g8, t4, g9, ha, cn, co, cp, cq, t5 int32
	var t6, hb, hc, cr, t7, hd, t8, a3, t9, ua, ub, uc, ud, ue, uf, ug int32
	var uh, ui, uj, uk, ul, um, he, un, uo, up, uq, ur, a4, us, ut, uu int32
	var q, uv, uw, hf, hg, ux, hh, aq, cs, N, ct, uy, hi, uz, hj, ar int32
	var as, uA, uB, cu, cv, a5, uC, uD, hk, uE, uF, uG, hl, uH, hm, cw int32
	var cx, cy, a6, cz, uI, hn, uJ, uK, cA, uL, cB, uM, uN, uO, ho, uP int32
	var hp, uQ, uR, cC, uS, uT, hq, uU, hr, hs, uV, a7, a8, uW, uX, cD int32
	var a9, cE, cF, uY, ht, uZ, u0, u1, hu, ba, u2, hv, u3, u4, u5, hw int32
	var u6, u7, u8, u9, hx, va, hy, vb, vc, vd, hz, hA, hB, ve, vf, cG int32
	var O, at, cH, vg, cI, vh, hC, vi, hD, vj, hE, vk, hF, vl, vm, hG int32
	var cJ, vn, vo, vp, vq, vr, hH, vs, hI, vt, vu, hJ, hK, hL, bb, au int32
	var hM, hN, hO, hP, vv, cK, cL, bc, cM, vw, cN, vx, hQ, vy, hR, vz int32
	var hS, vA, vB, vC, hT, vD, vE, vF, vG, vH, vI, vJ, hU, hV, vK, hW int32
	var vL, hX, vM, hY, vN, vO, cO, hZ, vP, vQ, vR, h0, cP, vS, h1, vT int32
	var vU, vV, h2, vW, vX, cQ, cR, vY, vZ, h3, v0, h4, v1, h5, v2, h6 int32
	var h7, v3, v4, v5, h8, v6, h9, v7, v8, v9, wa, wb, wc, ia, wd, we int32
	var ib, wf, wg, ic, wh, wi, wj, wk, wl, id, wm, wn, wo, ie, ig, wp int32
	var ih, wq, ii, wr, ws, wt, wu, wv, ij, ww, wx, wy, ik, wz, wA, wB int32
	var wC, wD, il, wE, im, wF, in, wG, io, wH, ip, iq, wI, ir, is, wJ int32
	var wK, wL, it, iu, wM, iv, wN, iw, wO, wP, wQ int32
	var wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6 int64
	var w7, w8, w9, xa, xb, xc, xd, xe int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iG, iT, iW, i0, i3, i8, jb, jg, jj, jo, jw, jy, jD, jF, jY, j0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j7, kd, kh, kw, kF, kI, kN, kW, k1, k4, lH, lR, lT, lY, l9, mk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mD, m4, nj, nn, nE, nQ, nU, od, og, ol, ot, ow, oz, oC, oY, o9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pe, pl, qu, qx, qA, qY, re, rV, rZ, sF, sQ, s0, tj, tv, tV, vF
	_, _, _, _ = vI, vQ, wh, wA
	v = 0
	ix = m.G0
	c = ix - 128
	m.G0 = c
	iy = *(*int32)(unsafe.Add(a, _consts[110]))
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if iz&65534 == 64 {
		goto ap
	}
	cS = 4
aq:
	iA = *(*int32)(unsafe.Add(a, uint32(l1+cS)))
	*(*int32)(unsafe.Add(a, _consts[111])) = iA
	iB = *(*int32)(unsafe.Add(a, _consts[112]))
	if iB != 0 {
		goto ar
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch A - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto s
	case 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	case 8:
		goto av
	case 9:
		goto aw
	case 10, 11:
		goto ax
	case 12, 13:
		goto ay
	case 14, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37:
		goto t
	case 15:
		goto az
	case 16:
		goto aA
	case 17:
		goto aB
	case 18:
		goto aC
	case 19:
		goto aD
	case 35:
		goto aE
	case 39:
		goto aF
	default:
	}
	switch A - 256 {
	case 0:
		goto s
	case 1:
		goto aG
	case 2, 6, 20, 21, 22, 23, 24, 25, 26:
		goto t
	case 3, 4:
		goto aH
	case 5:
		goto aI
	case 7, 8:
		goto aJ
	case 9:
		goto aK
	case 10:
		goto aL
	case 11:
		goto aM
	case 12:
		goto aN
	case 13:
		goto aO
	case 14, 15:
		goto aP
	case 16, 17:
		goto aQ
	case 18:
		goto aR
	case 19:
		goto aS
	case 27:
		goto aT
	default:
	}
	switch A + -64 {
	case 0:
		goto aU
	case 1, 2, 4, 6, 7:
		goto t
	case 3:
		goto aV
	case 5, 8:
		goto aW
	default:
	}
	switch A - 768 {
	case 0, 1, 2:
		goto s
	case 3:
		goto aX
	default:
	}
	switch A - 129 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	}
	m.StepsLeft = b - 1
	wj = Fn4197(m, l0+8, l1)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	if wj != 0 {
		goto a0
	}
	id = 0
	m.StepsLeft = b - 1
	wm = Fn4235(m, l0, 157, id, id)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(wm)+4)) = 1
b:
	m.StepsLeft = b - 1
	Fn4300(m, iy, l0, l1)
	a = m.M
	b = m.StepsLeft
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	m.G0 = c + 128
	m.StepsLeft = b
	return
ap:
	cS = 20
	goto aq
u:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8420733, 0)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn4282(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
J:
	ij = c + 56
	m.StepsLeft = b - 1
	Fn4219(m, ij, aG)
	a = m.M
	b = m.StepsLeft
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	wx = Fn4243(m, 43, ij, 0)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	ik = c + 32
	m.StepsLeft = b - 1
	Fn4219(m, ik, aF)
	a = m.M
	b = m.StepsLeft
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	wA = Fn4235(m, l0, 31, ik, 0)
	a = m.M
	b = m.StepsLeft
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	wC = Fn4241(m, 0)
	a = m.M
	b = m.StepsLeft
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, _consts[113]))
	wE = *(*int32)(unsafe.Add(a, uint32(il)+64))
	im = wE + wx*28
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(im)+24)))
	if wF == 42 {
		goto a1
	}
	in = 8
a2:
	wG = *(*int32)(unsafe.Add(a, uint32(il)+60))
	*(*int32)(unsafe.Add(a, uint32(im+in))) = wG
	io = c + 8
	m.StepsLeft = b - 1
	Fn4219(m, io, nt)
	a = m.M
	b = m.StepsLeft
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	ip = 0
	m.StepsLeft = b - 1
	iq = Fn4182(m, ip, 31, io, ip)
	a = m.M
	b = m.StepsLeft
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(iq)+27)) = uint8(ir)
	is = l0 + 8
	if ir == 1 {
		goto a3
	}
	wL = *(*int32)(unsafe.Add(a, uint32(is)))
	it = wL
a4:
	*(*int32)(unsafe.Add(a, uint32(iq)+12)) = it
	iu = *(*int32)(unsafe.Add(a, _consts[113]))
	wM = *(*int32)(unsafe.Add(a, uint32(iu)+64))
	iv = wM + wC*28
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(iv)+24)))
	if wN == 42 {
		goto a5
	}
	iw = 8
a6:
	wO = *(*int32)(unsafe.Add(a, uint32(iu)+60))
	*(*int32)(unsafe.Add(a, uint32(iv+iw))) = wO
	goto b
K:
	ig = *(*int32)(unsafe.Add(a, _consts[113]))
	wp = *(*int32)(unsafe.Add(a, uint32(ig)+64))
	ih = wp + ie*28
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+24)))
	if wq == 42 {
		goto a7
	}
	ii = 8
a8:
	wr = *(*int32)(unsafe.Add(a, uint32(ig)+60))
	*(*int32)(unsafe.Add(a, uint32(ih+ii))) = wr
	ws = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	Fn4476(m, ws)
	a = m.M
	b = m.StepsLeft
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	wu = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	Fn4606(m, wu)
	a = m.M
	b = m.StepsLeft
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = n3
	goto b
L:
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	goto b
aW:
	m.StepsLeft = b - 1
	wh = Fn4205(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	goto b
aT:
	ia = c + 104
	wd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, ia, wd)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	ib = 0
	m.StepsLeft = b - 1
	wf = Fn4182(m, ib, 108, ia, ib)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(wf)+16)) = ic
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ic)
	goto b
aE:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	uv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, c+104, uv)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, _consts[113]))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+44))
	*(*int32)(unsafe.Add(a, uint32(hf)+44)) = hg + 1
	ux = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ux)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aq = q + 12
	cs = hh
	N = v
	ct = aq
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cs != 0 {
		goto ba
	}
	ar = hh
	as = v
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uA = base.B2i32(uint32(ar) <= uint32(as))
	if uint32(ar) <= uint32(as) {
		hm = ar
		goto M
	}
	uB = *(*int32)(unsafe.Add(a, uint32(aq+as<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(uB)+8))
	if cu != 0 {
		goto bc
	}
	hl = ar
bd:
	ar = hl
	as = as + 1
	goto bb
aF:
	tQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if tR == 72 {
		goto be
	}
bf:
	g6 = c + 104
	m.StepsLeft = b - 1
	Fn4219(m, g6, tQ)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if tU&12 != 0 {
		goto bg
	}
	xc = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = xe
bh:
	m.StepsLeft = b - 1
	tX = Fn303(m, c+80)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn318(m, 128, tX)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if g7 == 516 {
		goto bi
	}
	hd = g7
bj:
	switch hd&65535 - 768 {
	case 0:
		goto bk
	default:
	case 2:
		goto bl
	}
v:
	he = c + 56
	m.StepsLeft = b - 1
	Fn4219(m, he, g)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uo = Fn303(m, he)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uq = Fn310(m, 516, uo, a2)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	a4 = uq
w:
	m.StepsLeft = b - 1
	Fn4218(m, c+104)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4219(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	goto b
t:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	w9 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xb
	goto b
bm:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8479215, 0)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8522556, 0)
	a = m.M
	b = m.StepsLeft
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8397825, 0)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8438447, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8474265, 0)
	a = m.M
	b = m.StepsLeft
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	cl = c + 112
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	if g2 == 10 {
		goto bs
	}
	g4 = cl
	cm = g2
bt:
	switch cm {
	case 0:
		g5 = 8464064
		goto N
	default:
	case 2:
		goto bu
	case 3:
		goto bv
	case 8:
		goto bw
	}
	m.StepsLeft = b - 1
	tJ = Fn2802(m, cm)
	a = m.M
	b = m.StepsLeft
	a1 = tJ
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8431018, c)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	sH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(sH)
	gE = c + 88
	b8 = c + 112
	sI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gF = -1
	b9 = l1 + 12
	j = v
	ca = v
	y = gF
	gG = sI
	J = gF
	cb = v
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ca) < uint32(gG) {
		goto by
	}
	if j == 0 {
		goto bz
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if tb != 1 {
		goto bA
	}
	tc = *(*int32)(unsafe.Add(a, _consts[113]))
	td = *(*int32)(unsafe.Add(a, uint32(tc)+64))
	m.StepsLeft = b - 1
	te = Fn4297(m, td+y*28, l0, j, c+80)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	a0 = j + 1
	d = te
bB:
	tg = *(*int32)(unsafe.Add(a, _consts[113]))
	th = *(*int32)(unsafe.Add(a, uint32(tg)+64))
	z = th + J*28
	switch a0 - 1 {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a0
	tu = 56
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(tu)
	m.StepsLeft = b - 1
	Fn4252(m, l0, d)
	a = m.M
	b = m.StepsLeft
	tv = 11252088
	gW = *(*int32)(unsafe.Add(a, _consts[113]))
	ap = *(*int32)(unsafe.Add(a, uint32(gW)+44))
	*(*int32)(unsafe.Add(a, uint32(gW)+44)) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	gX = *(*int32)(unsafe.Add(a, _consts[113]))
	cg = int32(uint32(a0<<2+15) >> 4)
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cg) <= 1 {
		goto bF
	}
	tz = *(*int32)(unsafe.Add(a, uint32(gX)+44))
	g1 = 1
	*(*int32)(unsafe.Add(a, uint32(gX)+44)) = tz + g1
	cg = cg - g1
	goto bE
aS:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	sn = Fn4202(m, l0+8, aV)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if sn != 0 {
		goto bG
	}
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if sq == 64 {
		goto bH
	}
	gD = c + 104
	m.StepsLeft = b - 1
	Fn4219(m, gD, aV)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if sE == 1 {
		goto br
	}
	m.StepsLeft = b - 1
	sF = Fn4235(m, l0, 157, gD, 0)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto b
as:
	m.StepsLeft = b - 1
	Fn4191(m, l1+8)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4191(m, l1+12)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r3 = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if r3 != 64 {
		goto f
	}
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if r4 != 64 {
		goto f
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	if r5 != 6 {
		goto f
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	m.StepsLeft = b - 1
	p = Fn4200(m, b6)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r8 = Fn4201(m, l0+8, p, r6)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	if r8 != 0 {
		goto bI
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if se&64 != 0 {
		goto f
	}
	sf = *(*int32)(unsafe.Add(a, uint32(p)))
	gp = sf - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = gp
	if gp != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, p)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
f:
	gq = c + 104
	m.StepsLeft = b - 1
	Fn4290(m, gq, b6, 512)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	gr = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, gr, aT)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn4235(m, l0, 181, 0, gr)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4296(m, aU, gq)
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+25)))
	if sl != 1 {
		goto bJ
	}
bK:
	gs = *(*int32)(unsafe.Add(a, _consts[113]))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+52))
	*(*int32)(unsafe.Add(a, uint32(gs)+52)) = gt + 8
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = gt
	goto b
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+2)))
	m.StepsLeft = b - 1
	i = Fn4198(m, bW, rw, c+56)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	ry = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ry == 24 {
		goto bL
	}
bM:
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+2)))
	if rz == 2 {
		goto d
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if rA != 24 {
		goto d
	}
	b0 = bW + 16
	b1 = 10169984
	f1 = 24
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if f2 == f3 {
		goto bO
	}
	f5 = f2 - f3
bP:
	if f5 != 0 {
		goto d
	}
bQ:
	f6 = 11252344
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f6)))
	if aj == 0 {
		goto d
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if f7 != 132 {
		goto bS
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if f9 == 0 {
		goto d
	}
	f6 = aj + 8 + f9<<2
	goto bR
aY:
	aa = l0 + 8
	m.StepsLeft = b - 1
	qP = Fn4196(m, aa, l1)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	if qP != 0 {
		goto bT
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fI = qS
	ab = v
	ac = -1
	bN = l1 + 12
	x = 1
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) < uint32(fI) {
		goto bV
	}
	if x&1 != 0 {
		goto b
	}
	rt = *(*int32)(unsafe.Add(a, _consts[113]))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+64))
	fV = ru + ac*28
	rv = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	*(*int32)(unsafe.Add(a, uint32(fV)+16)) = rv | 2
	goto b
aL:
	qC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8512190, 0)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	qF = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+26)) = uint8(qF)
	w6 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = w6
	qG = int32(*(*uint16)(unsafe.Add(a, _consts[116])))
	*(*uint16)(unsafe.Add(a, uint32(E)+24)) = uint16(qG)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = E
	fH = c + 104
	m.StepsLeft = b - 1
	qH = Fn305(m, fH)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qJ = Fn318(m, 128, qC)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qL = Fn310(m, 516, qH, qJ)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4219(m, l0, qL)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, fH)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	goto b
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fE = 0
	m.StepsLeft = b - 1
	qu = Fn4235(m, c+104, 57, fE, fE)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if qw == 256 {
		goto bW
	}
	m.StepsLeft = b - 1
	Fn4219(m, l0, bM)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
bX:
	fG = 0
	m.StepsLeft = b - 1
	qA = Fn4182(m, fG, 58, c+104, fG)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	goto b
aJ:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(fm-512) < 4)|base.B2i32(fm == 256) == 0 {
		goto bY
	}
	aK = 0
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if pL != 256 {
		Y = aK
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if pM != 64 {
		Y = aK
		goto i
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+16)))
	if pN != 6 {
		Y = aK
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if pO != 7 {
		Y = aK
		goto i
	}
	m.StepsLeft = b - 1
	pP = Fn6131(m, fo+16, 8522611, 7)
	a = m.M
	b = m.StepsLeft
	Y = base.B2i32(pP == 0)
i:
	if Y != 0 {
		goto bZ
	}
	pS = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if pS == 512 {
		goto b0
	}
	fq = 0
b1:
	if fq != 0 {
		goto b2
	}
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	p3 = Fn4304(m, p2)
	a = m.M
	b = m.StepsLeft
	if p3 != 0 {
		goto b3
	}
b4:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	switch p6 - 512 {
	case 0:
		goto b5
	case 1, 2:
		goto b6
	case 3:
		goto b7
	default:
	}
	aL = 0
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if p7 != 256 {
		Z = aL
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if p8 != 64 {
		Z = aL
		goto j
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+16)))
	if p9 != 6 {
		Z = aL
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	qa = *(*int32)(unsafe.Add(a, _consts[3]))
	bL = *(*int32)(unsafe.Add(a, uint32(qa)+84))
	if bK == bL {
		goto b8
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	qb = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if fs != qb {
		Z = aL
		goto j
	}
	ft = 16
	m.StepsLeft = b - 1
	qc = Fn6131(m, bK+ft, bL+ft, fs)
	a = m.M
	b = m.StepsLeft
	Z = base.B2i32(qc == 0)
j:
	fu = Z
b9:
	if fu != 0 {
		goto ca
	}
	fx = c + 104
	m.StepsLeft = b - 1
	qg = Fn4221(m, fx, e, 3)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	if qg == 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	fy = Fn4228(m, l0, e, 3, 0)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ql = 114
	*(*uint8)(unsafe.Add(a, uint32(fy)+24)) = uint8(ql)
	s = fy
g:
	fD = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+27)) = uint8(fD)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fD)
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if qs == 264 {
		goto b
	}
	qt = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = qt | 1
	goto b
aN:
	pA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4293(m)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	fl = c + 104
	m.StepsLeft = b - 1
	Fn4219(m, fl, pA)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pD = Fn4182(m, l0, 73, fl, 0)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(pD)+16)) = pF
	m.StepsLeft = b - 1
	Fn4294(m)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	goto b
aA:
	pn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fh = c + 104
	po = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, fh, po)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if pq == 1 {
		goto cc
	}
	m.StepsLeft = b - 1
	Fn4290(m, c+80, pn, 896)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn4235(m, l0, 138, c+104, 0)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if fi == 1 {
		goto cd
	}
	*(*uint8)(unsafe.Add(a, uint32(X)+26)) = uint8(fi)
	pz = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = pz
	goto b
aR:
	pg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4271(m)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, _consts[113]))
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(pi)+5)))
	if pj&16 != 0 {
		goto bp
	}
	fg = c + 104
	m.StepsLeft = b - 1
	Fn4219(m, fg, pg)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pl = Fn4235(m, l0, 166, fg, 0)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	goto b
aB:
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o4 = *(*int32)(unsafe.Add(a, _consts[113]))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+4))
	m.StepsLeft = b - 1
	Fn4271(m)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	if fb != 0 {
		goto ce
	}
	bG = 0
cf:
	if D != 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	pe = Fn4182(m, l0, 160, 0, bG)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	goto b
aM:
	e9 = c + 104
	o0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, e9, o0)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	fa = 0
	m.StepsLeft = b - 1
	o2 = Fn4182(m, fa, 136, e9, fa)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(o2)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bF)
	goto b
aD:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n3 = *(*int32)(unsafe.Add(a, _consts[114]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4226(m, k)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	aH = 0
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if n5 != 256 {
		W = aH
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if n6 != 64 {
		W = aH
		goto k
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(by)+16)))
	if n7 != 6 {
		W = aH
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+8))
	n8 = *(*int32)(unsafe.Add(a, _consts[3]))
	bA = *(*int32)(unsafe.Add(a, uint32(n8)+84))
	if bz == bA {
		goto ch
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	n9 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if eN != n9 {
		W = aH
		goto k
	}
	eO = 16
	m.StepsLeft = b - 1
	oa = Fn6131(m, bz+eO, bA+eO, eN)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(oa == 0)
k:
	eP = W
ci:
	if eP != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	eQ = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = eQ
	eR = 0
	m.StepsLeft = b - 1
	Fn4429(m, eQ, eR, 2685, eR)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	eS = c + 104
	m.StepsLeft = b - 1
	od = Fn4234(m, eS, k, 3, 0)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	of = *(*int32)(unsafe.Add(a, _consts[113]))
	eT = *(*int32)(unsafe.Add(a, uint32(of)+60))
	m.StepsLeft = b - 1
	og = Fn4235(m, l0, 169, eS, 0)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if oi == 512 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn4219(m, c+56, eM)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
ck:
	*(*int32)(unsafe.Add(a, _consts[112])) = 2
	m.StepsLeft = b - 1
	ol = Fn4234(m, c+80, k, 1, 0)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, _consts[113]))
	on = *(*int32)(unsafe.Add(a, uint32(eU)+60))
	oo = *(*int32)(unsafe.Add(a, uint32(eU)+64))
	op = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if op == 512 {
		goto cl
	}
	eV = 0
cm:
	if eV != 0 {
		goto cn
	}
	C = oo + on*28
	os = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	switch os - 512 {
	case 0:
		goto co
	case 1, 2:
		goto cp
	case 3:
		goto cq
	default:
	}
cn:
	m.StepsLeft = b - 1
	ot = Fn4235(m, c+32, 22, c+80, c+56)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
y:
	eZ = 0
	m.StepsLeft = b - 1
	e0 = Fn4235(m, eZ, 31, c+32, eZ)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(e0)+27)) = uint8(e1)
	e2 = l0 + 8
	if e1 == 1 {
		goto cr
	}
	oH = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = oH
cs:
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = e3
	bB = *(*int32)(unsafe.Add(a, _consts[114]))
	oI = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	oJ = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	oK = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	bC = oK
	aI = oJ
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == 0 {
		ie = eT
		goto K
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(aI+8))))
	if oL == 0 {
		goto cu
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aI)))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(oM))))
	switch oN - 2 {
	case 0, 2:
		goto cv
	default:
	}
cu:
	bC = bC - 1
	aI = aI + (oI<<1&8 ^ 24)
	goto ct
aC:
	nO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eE = c + 104
	nP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	nQ = Fn4234(m, eE, nP, 3, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, _consts[113]))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+60))
	m.StepsLeft = b - 1
	nU = Fn4235(m, l0, 169, eE, 0)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	eF = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, eF, nO)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	eG = 0
	m.StepsLeft = b - 1
	eH = Fn4235(m, eG, 31, eF, eG)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(eH)+27)) = uint8(eI)
	eJ = l0 + 8
	if eI == 1 {
		goto cw
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = n0
cx:
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = eK
	eL = *(*int32)(unsafe.Add(a, _consts[113]))
	n1 = *(*int32)(unsafe.Add(a, uint32(eL)+64))
	n2 = *(*int32)(unsafe.Add(a, uint32(eL)+60))
	*(*int32)(unsafe.Add(a, uint32(n1+nT*28)+8)) = n2
	goto b
aX:
	nt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if nu != 771 {
		goto O
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+2)))
	if nv == 1 {
		goto O
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if nw != 0 {
		goto cy
	}
	if aF == 0 {
		goto z
	}
	et = 8518688
cz:
	m.StepsLeft = b - 1
	Fn4545(m, 64, et, 0)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto J
aI:
	er = c + 104
	nl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, er, nl)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if es != 1 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn4545(m, 64, 8501429, 0)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	goto b
aP:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4226(m, V)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	switch m7 - 513 {
	case 0, 1:
		goto cB
	case 2:
		goto cC
	default:
	}
	m.StepsLeft = b - 1
	bx = Fn4234(m, c+104, V, 2, 0)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	if bx == 0 {
		goto P
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+24)))
	if nh != 87 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = 4
P:
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ni == 270 {
		goto cD
	}
	eq = 35
cE:
	m.StepsLeft = b - 1
	nj = Fn4235(m, l0, eq, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto b
aQ:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4226(m, U)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	switch mW - 513 {
	case 0, 1:
		goto cF
	case 2:
		goto cG
	default:
	}
	m.StepsLeft = b - 1
	bw = Fn4234(m, c+104, U, 2, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if bw == 0 {
		goto Q
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+24)))
	if m2 != 87 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = 4
Q:
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if m3 == 272 {
		goto cH
	}
	ek = 37
cI:
	m.StepsLeft = b - 1
	m4 = Fn4235(m, l0, ek, c+104, 0)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto b
ay:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, c+104, mm)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if mo == 1 {
		goto cJ
	}
	mG = *(*int32)(unsafe.Add(a, _consts[113]))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+60))
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if mI == 524 {
		goto cK
	}
	d4 = 47
cL:
	m.StepsLeft = b - 1
	aE = Fn4182(m, 0, d4, c+104, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if mK == 2 {
		goto cM
	}
	m.StepsLeft = b - 1
	Fn6223(m, l0, aE, 2)
	a = m.M
	b = m.StepsLeft
cN:
	d6 = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, d6, dY)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	d7 = 0
	m.StepsLeft = b - 1
	d8 = Fn4182(m, d7, 52, d6, d7)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(d8)+27)) = uint8(d9)
	ea = l0 + 8
	if d9 == 1 {
		goto cO
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = mR
cP:
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = eb
	ec = *(*int32)(unsafe.Add(a, _consts[113]))
	mS = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	ed = mS + mH*28
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+24)))
	if mT == 42 {
		goto cQ
	}
	ee = 8
cR:
	mU = *(*int32)(unsafe.Add(a, uint32(ec)+60))
	*(*int32)(unsafe.Add(a, uint32(ed+ee))) = mU
	goto b
aH:
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, c+104, mb)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if md != 1 {
		goto R
	}
	me = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dV = c + 112
	m.StepsLeft = b - 1
	mf = Fn4195(m, l0+8, me, dV)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if mf == 0 {
		goto R
	}
	mh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(mh)
	m.StepsLeft = b - 1
	Fn4337(m, dV)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto b
aO:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, c+104, l2)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if l4 != 1 {
		goto S
	}
	dU = c + 112
	m.StepsLeft = b - 1
	l5 = Fn4194(m, l0+8, dT, dU)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 == 0 {
		goto S
	}
	l7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l7)
	m.StepsLeft = b - 1
	Fn4337(m, dU)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	goto b
ax:
	lJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	lK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, c+104, lK)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4219(m, c+80, lJ)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if lN != 1 {
		goto T
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lO != 1 {
		goto T
	}
	lP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lP)
	dR = l0 + 8
	bt = c + 88
	bu = c + 112
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if lQ == 522 {
		goto cS
	}
	m.StepsLeft = b - 1
	lT = Fn4405(m, dR, bt, bu)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
cT:
	m.StepsLeft = b - 1
	Fn4337(m, bu)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, bt)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto b
aw:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	lc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, c+104, ld)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4219(m, c+80, lc)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if lg != 1 {
		goto A
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lh != 1 {
		goto A
	}
	dG = c + 112
	dH = c + 88
	m.StepsLeft = b - 1
	li = Fn4193(m, l0+8, n, dG, dH)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if li == 0 {
		goto A
	}
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lk)
	m.StepsLeft = b - 1
	Fn4337(m, dG)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, dH)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	goto b
av:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4226(m, l)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if kA == 512 {
		goto cU
	}
	dx = 0
cV:
	if dx != 0 {
		goto cW
	}
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	switch kD - 512 {
	case 0:
		goto cX
	case 1, 2:
		goto cY
	case 3:
		goto cZ
	default:
	}
cW:
	kE = *(*int32)(unsafe.Add(a, _consts[117]))
	dy = c + 104
	m.StepsLeft = b - 1
	kF = Fn4283(m, dy, l, 2, 0)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	dz = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, dz, aB)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kI = Fn4284(m, kE)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kK = Fn4235(m, l0, 26, dy, dz)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(kK)+16)) = aA
	goto b
az:
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	km = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if km == 71 {
		goto c0
	}
	m.StepsLeft = b - 1
	Fn4290(m, c+104, br, 512)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
c1:
	ds = 0
	m.StepsLeft = b - 1
	S = Fn4182(m, l0, 68, ds, ds)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if dt == 1 {
		goto c2
	}
	*(*uint8)(unsafe.Add(a, uint32(S)+25)) = uint8(dt)
	ku = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ku
c3:
	dw = c + 80
	kv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	kw = Fn4291(m, dw, kl, 0, kv)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4246(m, dw)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	goto b
au:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = 0
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if jK != 256 {
		Q = ay
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if jL != 64 {
		Q = ay
		goto l
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	if jM != 6 {
		Q = ay
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	jN = *(*int32)(unsafe.Add(a, _consts[3]))
	bm = *(*int32)(unsafe.Add(a, uint32(jN)+84))
	if bl == bm {
		goto c4
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if dk != jO {
		Q = ay
		goto l
	}
	dl = 16
	m.StepsLeft = b - 1
	jP = Fn6131(m, bl+dl, bm+dl, dk)
	a = m.M
	b = m.StepsLeft
	Q = base.B2i32(jP == 0)
l:
	dm = Q
c5:
	if dm != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4226(m, B)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4233(m, w)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	az = 0
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if jS != 256 {
		R = az
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if jT != 64 {
		R = az
		goto m
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+16)))
	if jU != 6 {
		R = az
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if jV != 7 {
		R = az
		goto m
	}
	m.StepsLeft = b - 1
	jW = Fn6131(m, dn+16, 8522611, 7)
	a = m.M
	b = m.StepsLeft
	R = base.B2i32(jW == 0)
m:
	if R != 0 {
		goto bn
	}
	jX = *(*int32)(unsafe.Add(a, _consts[117]))
	do = 1
	m.StepsLeft = b - 1
	jY = Fn4283(m, c+104, B, do, do)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	dp = 1
	m.StepsLeft = b - 1
	j0 = Fn4234(m, c+80, w, dp, dp)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if j2 == 256 {
		goto c6
	}
c7:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if j5 == 67 {
		goto B
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if j6 == 8 {
		goto B
	}
	dq = c + 80
	m.StepsLeft = b - 1
	j7 = Fn4182(m, dq, 140, dq, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
B:
	m.StepsLeft = b - 1
	r = Fn4284(m, jX)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if ka != 4 {
		goto c8
	}
c9:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	bq = base.B2i32(uint32(bp-768) < 3) | base.B2i32(bp == 516) | base.B2i32(bp == 551)
	if r == 0 {
		goto U
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if dr != 174 {
		goto da
	}
	kf = 33
	*(*uint8)(unsafe.Add(a, uint32(r)+24)) = uint8(kf)
	kg = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = kg&-2 | bq
	m.StepsLeft = b - 1
	kh = Fn4255(m, c+80)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	wU = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wW
	goto b
at:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = 0
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if iI != 256 {
		P = av
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if iJ != 64 {
		P = av
		goto n
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(be)+16)))
	if iK != 6 {
		P = av
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	iL = *(*int32)(unsafe.Add(a, _consts[3]))
	bg = *(*int32)(unsafe.Add(a, uint32(iL)+84))
	if bf == bg {
		goto db
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if cV != iM {
		P = av
		goto n
	}
	cW = 16
	m.StepsLeft = b - 1
	iN = Fn6131(m, bf+cW, bg+cW, cV)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(iN == 0)
n:
	cX = P
dc:
	if cX != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4226(m, f)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if iP == 512 {
		goto dd
	}
	cY = 0
de:
	if cY == 0 {
		goto df
	}
dg:
	iS = *(*int32)(unsafe.Add(a, _consts[117]))
	c0 = c + 104
	m.StepsLeft = b - 1
	iT = Fn4283(m, c0, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	c1 = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, c1, h)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iW = Fn4284(m, iS)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if iY&65534 == 64 {
		goto dh
	}
	c2 = 4
di:
	iZ = *(*int32)(unsafe.Add(a, uint32(f+c2)))
	*(*int32)(unsafe.Add(a, _consts[111])) = iZ
	m.StepsLeft = b - 1
	i0 = Fn4235(m, l0, 22, c0, c1)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto b
s:
	cU = 0
	m.StepsLeft = b - 1
	iG = Fn4234(m, l0, l1, cU, cU)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto b
aU:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cT
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd
	if cT&65280 != 0 {
		goto dj
	}
dk:
	iF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iF)
	goto b
dj:
	iE = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = iE + 1
	goto dk
db:
	cX = 1
	goto dc
dl:
	dc = 0
	bh = f + 12
	aw = dc
	bi = dc
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bi) < uint32(jq) {
		goto dn
	}
	if aw != 0 {
		goto do
	}
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if jA == 256 {
		goto dp
	}
	m.StepsLeft = b - 1
	Fn4219(m, c+80, h)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
C:
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	m.StepsLeft = b - 1
	Fn4250(m, l0, f, c+80, jI)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto b
dq:
	ji = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	jj = Fn4287(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	c9 = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, c9, h)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	da = Fn4284(m, ji)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	db = 2
	*(*uint8)(unsafe.Add(a, uint32(da)+27)) = uint8(db)
	jn = 24
	*(*uint8)(unsafe.Add(a, uint32(da)+24)) = uint8(jn)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(db)
	m.StepsLeft = b - 1
	jo = Fn4255(m, c9)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto b
dr:
	ja = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	jb = Fn4285(m, l0, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	c6 = c + 80
	m.StepsLeft = b - 1
	Fn4286(m, c6, h, f)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c7 = Fn4284(m, ja)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	c8 = 2
	*(*uint8)(unsafe.Add(a, uint32(c7)+27)) = uint8(c8)
	jf = 23
	*(*uint8)(unsafe.Add(a, uint32(c7)+24)) = uint8(jf)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c8)
	m.StepsLeft = b - 1
	jg = Fn4255(m, c6)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto b
ds:
	i2 = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	i3 = Fn4283(m, l0, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	c3 = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, c3, h)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c4 = Fn4284(m, i2)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	c5 = 2
	*(*uint8)(unsafe.Add(a, uint32(c4)+27)) = uint8(c5)
	i7 = 25
	*(*uint8)(unsafe.Add(a, uint32(c4)+24)) = uint8(i7)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c5)
	m.StepsLeft = b - 1
	i8 = Fn4255(m, c3)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto b
dd:
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	iR = Fn4289(m, iQ)
	a = m.M
	b = m.StepsLeft
	cY = iR
	goto de
df:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch cZ - 512 {
	case 0:
		goto dr
	case 1, 2:
		goto dq
	case 3:
		goto ds
	default:
	}
	if cZ == 129 {
		goto dl
	}
	goto dg
dh:
	c2 = 20
	goto di
dn:
	ax = *(*int32)(unsafe.Add(a, uint32(bh)))
	if ax != 0 {
		goto dt
	}
	dg = aw
du:
	bh = bh + 4
	aw = dg
	bi = bi + 1
	goto dm
dt:
	dd = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	if jr != 129 {
		goto dv
	}
	m.StepsLeft = b - 1
	de = Fn4248(m, dd)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(ax)+2)) = uint16(de)
	df = de
dw:
	dg = base.B2i32((df|aw)&65535 != 0)
	goto du
dv:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+2)))
	df = js
	goto dw
do:
	m.StepsLeft = b - 1
	jt = Fn4232(m, h)
	a = m.M
	b = m.StepsLeft
	if jt != 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	ju = Fn4237(m, h)
	a = m.M
	b = m.StepsLeft
	dh = ju
dy:
	if dh == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn4233(m, h)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	bj = c + 80
	di = 1
	m.StepsLeft = b - 1
	jw = Fn4234(m, bj, h, di, di)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jy = Fn4182(m, bj, 140, bj, 0)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto C
dx:
	dh = 1
	goto dy
dp:
	m.StepsLeft = b - 1
	jB = Fn4221(m, c+56, h, 0)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if jB == -1 {
		goto dz
	}
	m.StepsLeft = b - 1
	jF = Fn4235(m, c+80, 31, c+56, 0)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto C
dz:
	dj = 0
	m.StepsLeft = b - 1
	jD = Fn4228(m, c+80, h, dj, dj)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto C
c4:
	dm = 1
	goto c5
c6:
	j3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(j3))))
	if j4 == 64 {
		goto B
	}
	goto c7
c8:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if base.B2i32(uint32(bo-768) < 3)|base.B2i32(bo == 516)|base.B2i32(bo == 551) != 0 {
		goto bo
	}
	goto c9
U:
	m.StepsLeft = b - 1
	kj = Fn4182(m, l0, 30, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(kj)+16)) = bq
	goto b
da:
	if dr != 85 {
		goto U
	}
	kb = 32
	*(*uint8)(unsafe.Add(a, uint32(r)+24)) = uint8(kb)
	kc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = kc&-2 | bq
	m.StepsLeft = b - 1
	kd = Fn4255(m, c+80)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	wR = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wT
	goto b
c0:
	m.StepsLeft = b - 1
	Fn4207(m, c+104, br, 0)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	goto c1
c2:
	kq = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+25)) = uint8(kq)
	kr = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	ks = Fn4263(m, kr)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ks
	du = *(*int32)(unsafe.Add(a, _consts[113]))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+52))
	*(*int32)(unsafe.Add(a, uint32(du)+52)) = dv + 4
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dv
	goto c3
cY:
	k3 = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	k4 = Fn4287(m, l0, l, 2)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dE = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, dE, aB)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn4284(m, k3)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	k8 = 28
	*(*uint8)(unsafe.Add(a, uint32(aD)+24)) = uint8(k8)
	dF = 2
	*(*uint8)(unsafe.Add(a, uint32(aD)+27)) = uint8(dF)
	k9 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = aA
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dF)
	m.StepsLeft = b - 1
	la = Fn4255(m, dE)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(la)+16)) = k9
	goto b
cX:
	kV = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	kW = Fn4285(m, l0, l, 2, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	dC = c + 80
	m.StepsLeft = b - 1
	Fn4286(m, dC, aB, l)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bs = Fn4284(m, kV)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	dD = 2
	*(*uint8)(unsafe.Add(a, uint32(bs)+27)) = uint8(dD)
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = aA
	k0 = 27
	*(*uint8)(unsafe.Add(a, uint32(bs)+24)) = uint8(k0)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dD)
	m.StepsLeft = b - 1
	k1 = Fn4255(m, dC)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	goto b
cZ:
	kM = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	kN = Fn4283(m, l0, l, 2, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	dA = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, dA, aB)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn4284(m, kM)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	kR = 29
	*(*uint8)(unsafe.Add(a, uint32(aC)+24)) = uint8(kR)
	dB = 2
	*(*uint8)(unsafe.Add(a, uint32(aC)+27)) = uint8(dB)
	kS = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = aA
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dB)
	m.StepsLeft = b - 1
	kT = Fn4255(m, dA)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(kT)+16)) = kS
	goto b
cU:
	kB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	kC = Fn4289(m, kB)
	a = m.M
	b = m.StepsLeft
	dx = kC
	goto cV
A:
	if n&65534 == 16 {
		goto dA
	}
	if n != 8 {
		T = n
		goto o
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if lv != 1 {
		goto D
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch lw - 6 {
	case 0:
		goto D
	case 1:
		goto dB
	default:
	}
	m.StepsLeft = b - 1
	Fn4354(m, c+112)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
D:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lA != 1 {
		goto E
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch lB - 6 {
	case 0:
		goto E
	case 1:
		goto dC
	default:
	}
	m.StepsLeft = b - 1
	Fn4354(m, c+88)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
E:
	dO = 8
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lF == 1 {
		goto dD
	}
	dP = dO
dE:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if lG != 1 {
		goto dF
	}
	dQ = dP
dG:
	T = dQ
o:
	m.StepsLeft = b - 1
	lH = Fn4235(m, l0, T&255, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto b
dA:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if ln == 1 {
		goto dH
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lr != 1 {
		T = n
		goto o
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if uint32((ls-4)&255) < 253 {
		T = n
		goto o
	}
	m.StepsLeft = b - 1
	lt = Fn4235(m, l0, 123, c+104, 0)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if n == 16 {
		goto dI
	}
	dL = int32(int64(int32(-1)<<(uint(dK)%32)) + int64(int32(1022)))
dJ:
	*(*int32)(unsafe.Add(a, uint32(lt)+16)) = dL
	goto b
dH:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if uint32((lo-4)&255) < 253 {
		T = n
		goto o
	}
	m.StepsLeft = b - 1
	lp = Fn4235(m, l0, 123, c+80, 0)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if n == 16 {
		goto dK
	}
	dJ = int32(int64(int32(-1)<<(uint(dI)%32)) + int64(int32(1022)))
dL:
	*(*int32)(unsafe.Add(a, uint32(lp)+16)) = dJ
	goto b
dK:
	dJ = int32(1) << (uint(dI) % 32)
	goto dL
dI:
	dL = int32(1) << (uint(dK) % 32)
	goto dJ
dB:
	dM = c + 104
	m.StepsLeft = b - 1
	lx = Fn4235(m, dM, 51, dM, 0)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(lx)+16)) = 6
	goto D
dC:
	dN = c + 80
	m.StepsLeft = b - 1
	lC = Fn4235(m, dN, 51, dN, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(lC)+16)) = 6
	goto E
dD:
	dP = 53
	goto dE
dF:
	dQ = dO
	goto dG
T:
	lX = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if lX == 522 {
		goto dM
	}
	dS = 21
dN:
	m.StepsLeft = b - 1
	lY = Fn4235(m, l0, dS, c+80, c+104)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto b
cS:
	m.StepsLeft = b - 1
	lR = Fn4404(m, dR, bt, bu)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto cT
dM:
	dS = 20
	goto dN
S:
	m.StepsLeft = b - 1
	l9 = Fn4235(m, l0, dT&255, c+104, 0)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	mj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(dW)
	if mj == 259 {
		goto dO
	}
	dX = -1
dP:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dX
	m.StepsLeft = b - 1
	mk = Fn4235(m, l0, 3, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto b
dO:
	dX = dW
	goto dP
cJ:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dZ == 524 {
		goto dQ
	}
	d0 = dZ
dR:
	if d0&65535 != 525 {
		goto V
	}
	m.StepsLeft = b - 1
	ms = Fn4375(m, c+112)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if ms == 0 {
		goto V
	}
dS:
	mu = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(mu)
	m.StepsLeft = b - 1
	mv = Fn4375(m, c+112)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if mv != 0 {
		goto dT
	}
	d1 = 2
dU:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d1
W:
	m.StepsLeft = b - 1
	Fn4337(m, c+112)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto b
V:
	m.StepsLeft = b - 1
	Fn4219(m, c+80, dY)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if my == 1 {
		goto dV
	}
	m.StepsLeft = b - 1
	mD = Fn4235(m, l0, 52, c+80, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto W
dQ:
	m.StepsLeft = b - 1
	mp = Fn4375(m, c+112)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if mp == 0 {
		goto dS
	}
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	d0 = mr
	goto dR
dT:
	d1 = 3
	goto dU
dV:
	mz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(mz)
	d2 = c + 88
	m.StepsLeft = b - 1
	mA = Fn4375(m, d2)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if mA != 0 {
		goto dW
	}
	d3 = 2
dX:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d3
	m.StepsLeft = b - 1
	Fn4337(m, d2)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	goto W
dW:
	d3 = 3
	goto dX
cK:
	d4 = 46
	goto cL
cM:
	d5 = 2
	*(*uint8)(unsafe.Add(a, uint32(aE)+27)) = uint8(d5)
	mL = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = mL
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d5)
	mM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mM
	goto cN
cO:
	m.StepsLeft = b - 1
	mP = Fn4184(m, ea)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	eb = mP
	goto cP
cQ:
	ee = 4
	goto cR
cG:
	bv = 0
	m.StepsLeft = b - 1
	ei = Fn4231(m, bv, U, 2, bv, bv)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if m0 == 272 {
		goto dY
	}
	ej = 41
dZ:
	*(*uint8)(unsafe.Add(a, uint32(ei)+24)) = uint8(ej)
	m.StepsLeft = b - 1
	Fn6223(m, l0, ei, 2)
	a = m.M
	b = m.StepsLeft
	goto b
cF:
	ef = 0
	m.StepsLeft = b - 1
	eg = Fn4230(m, ef, U, 2, ef)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if mY == 272 {
		goto d0
	}
	eh = -121
d1:
	*(*uint8)(unsafe.Add(a, uint32(eg)+24)) = uint8(eh)
	m.StepsLeft = b - 1
	Fn6223(m, l0, eg, 2)
	a = m.M
	b = m.StepsLeft
	goto b
d0:
	eh = -122
	goto d1
dY:
	ej = 40
	goto dZ
cH:
	ek = 36
	goto cI
cC:
	en = 0
	m.StepsLeft = b - 1
	eo = Fn4231(m, l0, V, 2, en, en)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	ne = 2
	*(*uint8)(unsafe.Add(a, uint32(eo)+27)) = uint8(ne)
	if nd == 270 {
		goto d2
	}
	ep = 39
d3:
	*(*uint8)(unsafe.Add(a, uint32(eo)+24)) = uint8(ep)
	nf = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(nf)
	goto b
cB:
	m.StepsLeft = b - 1
	el = Fn4230(m, l0, V, 2, 0)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	na = 2
	*(*uint8)(unsafe.Add(a, uint32(el)+27)) = uint8(na)
	if m9 == 270 {
		goto d4
	}
	em = -123
d5:
	*(*uint8)(unsafe.Add(a, uint32(el)+24)) = uint8(em)
	nb = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(nb)
	goto b
d4:
	em = -124
	goto d5
d2:
	ep = 38
	goto d3
cD:
	eq = 34
	goto cE
d6:
	m.StepsLeft = b - 1
	nq = Fn4235(m, l0, 51, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(nq)+16)) = ns
	goto b
cA:
	if es != 18 {
		goto d6
	}
	m.StepsLeft = b - 1
	nn = Fn4235(m, l0, 52, er, 0)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	goto b
z:
	nz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eu = c + 104
	nA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, eu, nA)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(a, _consts[113]))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+60))
	m.StepsLeft = b - 1
	nE = Fn4235(m, l0, 152, eu, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	ev = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, ev, nz)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	ew = 0
	m.StepsLeft = b - 1
	ex = Fn4235(m, ew, 31, ev, ew)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(ex)+27)) = uint8(ey)
	ez = l0 + 8
	if ey == 1 {
		goto d7
	}
	nK = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = nK
d8:
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = eA
	eB = *(*int32)(unsafe.Add(a, _consts[113]))
	nL = *(*int32)(unsafe.Add(a, uint32(eB)+64))
	eC = nL + nD*28
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+24)))
	if nM == 42 {
		goto d9
	}
	eD = 8
ea:
	nN = *(*int32)(unsafe.Add(a, uint32(eB)+60))
	*(*int32)(unsafe.Add(a, uint32(eC+eD))) = nN
	goto b
O:
	if aF != 0 {
		goto J
	}
	goto z
cy:
	if aF != 0 {
		et = 8518473
		goto cz
	}
	m.StepsLeft = b - 1
	Fn4545(m, 64, 8518585, 0)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	goto z
d7:
	m.StepsLeft = b - 1
	nI = Fn4184(m, ez)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	eA = nI
	goto d8
d9:
	eD = 4
	goto ea
cw:
	m.StepsLeft = b - 1
	nY = Fn4184(m, eJ)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	eK = nY
	goto cx
ch:
	eP = 1
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn4286(m, c+56, eM, k)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	goto ck
cp:
	eY = 2
	*(*uint8)(unsafe.Add(a, uint32(C-1))) = uint8(eY)
	oB = 24
	*(*uint8)(unsafe.Add(a, uint32(C-4))) = uint8(oB)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eY)
	m.StepsLeft = b - 1
	oC = Fn4255(m, c+56)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w5
	goto y
co:
	eX = 2
	*(*uint8)(unsafe.Add(a, uint32(C-1))) = uint8(eX)
	oy = 23
	*(*uint8)(unsafe.Add(a, uint32(C-4))) = uint8(oy)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eX)
	m.StepsLeft = b - 1
	oz = Fn4255(m, c+56)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	w0 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w2
	goto y
cq:
	eW = 2
	*(*uint8)(unsafe.Add(a, uint32(C-1))) = uint8(eW)
	ov = 25
	*(*uint8)(unsafe.Add(a, uint32(C-4))) = uint8(ov)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eW)
	m.StepsLeft = b - 1
	ow = Fn4255(m, c+56)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	wX = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = wZ
	goto y
cl:
	oq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	or = Fn4289(m, oq)
	a = m.M
	b = m.StepsLeft
	eV = or
	goto cm
cr:
	m.StepsLeft = b - 1
	oF = Fn4184(m, e2)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	e3 = oF
	goto cs
cv:
	m.StepsLeft = b - 1
	oO = Fn4241(m, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[113]))
	oQ = *(*int32)(unsafe.Add(a, uint32(e4)+64))
	e5 = oQ + eT*28
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+24)))
	if oR == 42 {
		goto eb
	}
	e6 = 8
ec:
	oS = *(*int32)(unsafe.Add(a, uint32(e4)+60))
	*(*int32)(unsafe.Add(a, uint32(e5+e6))) = oS
	bD = *(*int32)(unsafe.Add(a, _consts[114]))
	oT = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	oV = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	bE = oV
	aJ = oU
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE == 0 {
		goto ee
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+8))))
	if oW == 0 {
		goto X
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	switch oX - 2 {
	case 0, 2:
		goto ef
	default:
	}
X:
	bE = bE - 1
	aJ = oT<<1&8 ^ 24 + aJ
	goto ed
eb:
	e6 = 4
	goto ec
ee:
	ie = oO
	goto K
ef:
	e8 = 0
	m.StepsLeft = b - 1
	oY = Fn4182(m, e8, 70, e7, e8)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto X
ce:
	fc = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, fc, fb)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	bG = fc
	goto cf
cg:
	fd = o5 & 4096
	if fd == 0 {
		goto Y
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if base.B2i32(uint32(fe-512) < 4)|base.B2i32(fe == 256) == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4233(m, D)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	ff = 1
	m.StepsLeft = b - 1
	o9 = Fn4234(m, c+104, D, ff, ff)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
eg:
	m.StepsLeft = b - 1
	pc = Fn4182(m, l0, 160, c+104, bG)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	if fd == 0 {
		goto b
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if base.B2i32(uint32(bH-768) < 3)|base.B2i32(bH == 516)|base.B2i32(bH == 551) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(pc)+16)) = 1
	goto b
Y:
	m.StepsLeft = b - 1
	Fn4219(m, c+104, D)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	goto eg
cc:
	m.StepsLeft = b - 1
	Fn4246(m, fh)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ps = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ps)
	goto b
cd:
	pv = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+26)) = uint8(pv)
	pw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	px = Fn4263(m, pw)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = px
	fj = *(*int32)(unsafe.Add(a, _consts[113]))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+52))
	*(*int32)(unsafe.Add(a, uint32(fj)+52)) = fk + 4
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = fk
	goto b
bY:
	if A == 263 {
		goto eh
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8561136, 0)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	m.StepsLeft = b - 1
	fn = Fn309(m, 269, e)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	pI = 14
	*(*uint16)(unsafe.Add(a, uint32(fn)+2)) = uint16(pI)
	m.StepsLeft = b - 1
	Fn4219(m, l0, fn)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	goto b
bZ:
	pQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pQ)
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if pR == 264 {
		goto ei
	}
	fp = 2
ej:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fp
	goto b
ei:
	fp = 3
	goto ej
b0:
	pT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	pU = Fn4289(m, pT)
	a = m.M
	b = m.StepsLeft
	fq = pU
	goto b1
b2:
	fr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fr == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn4219(m, c+104, fr)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if pW != 1 {
		goto Z
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if pX == 6 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4354(m, c+112)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
Z:
	m.StepsLeft = b - 1
	pZ = Fn4235(m, l0, 114, c+104, 0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(pZ)+16)) = base.B2i32(p1 == 263) | 2
	goto b
b3:
	p4 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	p5 = p4 | 32768
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(p5)
	goto b4
b7:
	fB = 0
	m.StepsLeft = b - 1
	fC = Fn4231(m, l0, e, 3, fB, fB)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	qr = 180
	*(*uint8)(unsafe.Add(a, uint32(fC)+24)) = uint8(qr)
	s = fC
	goto g
b6:
	m.StepsLeft = b - 1
	fA = Fn4230(m, l0, e, 3, 0)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	qp = 148
	*(*uint8)(unsafe.Add(a, uint32(fA)+24)) = uint8(qp)
	s = fA
	goto g
b5:
	m.StepsLeft = b - 1
	fz = Fn4229(m, l0, e, 3, 0)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	qn = 115
	*(*uint8)(unsafe.Add(a, uint32(fz)+24)) = uint8(qn)
	s = fz
	goto g
b8:
	fu = 1
	goto b9
ca:
	fv = 0
	m.StepsLeft = b - 1
	qd = Fn4182(m, l0, 186, fv, fv)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, _consts[113]))
	qf = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = qf | 131072
	s = qd
	goto g
cb:
	m.StepsLeft = b - 1
	qi = Fn4182(m, l0, 154, fx, 0)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	s = qi
	goto g
bW:
	fF = 0
	m.StepsLeft = b - 1
	qx = Fn4228(m, l0, bM, fF, fF)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto bX
bT:
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(qR)
	goto b
bV:
	ad = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ad == 0 {
		goto ek
	}
el:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if qU == 258 {
		goto em
	}
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bQ == 0 {
		goto en
	}
	t = c + 80
	m.StepsLeft = b - 1
	Fn4219(m, t, bQ)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if q5 != 1 {
		o = t
		goto c
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if q6 != 6 {
		o = t
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aN)+16)))
	if 57 < bR {
		o = t
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if bR <= 47 {
		goto eo
	}
ep:
	aO = aN + 16
	fN = c + 104
	ae = 0
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bT = base.B2i32(q8 == 45)
	bU = int32(*(*int8)(unsafe.Add(a, uint32(aO+bT))))
	if base.B2i32(bU == 48)&base.B2i32(2 <= uint32(bS)) != 0 {
		G = ae
		goto e
	}
	fO = bS - bT
	fP = 10
	if base.B2i32(fP < fO)|base.B2i32(fO == fP)&base.B2i32(51 <= bU) != 0 {
		G = ae
		goto e
	}
	F = bU - 48
	aP = bT + 1
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = F
	if bS == aP {
		goto er
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aP))))
	fQ = (ra - 48) & 255
	if 9 < uint32(fQ) {
		G = ae
		goto e
	}
	F = F*10 + fQ
	aP = aP + 1
	goto eq
ek:
	m.StepsLeft = b - 1
	Fn4545(m, 64, 8411390, 0)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	goto el
h:
	rs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fI = rs
	ab = ab + 1
	ac = ah
	bN = bN + 4
	x = ai
	goto bU
em:
	m.StepsLeft = b - 1
	Fn4219(m, c+104, aM)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	if ab == 0 {
		goto es
	}
	bO = ac
et:
	fK = 0
	m.StepsLeft = b - 1
	bP = Fn4182(m, fK, 147, c+104, fK)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(bP)+27)) = uint8(fL)
	if fL == 1 {
		goto eu
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = q3
	ah = bO
	ai = x
	goto h
es:
	qW = *(*int32)(unsafe.Add(a, _consts[113]))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+60))
	fJ = 0
	m.StepsLeft = b - 1
	qY = Fn4235(m, l0, 71, fJ, fJ)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	bO = qX
	goto et
eu:
	m.StepsLeft = b - 1
	q1 = Fn4184(m, aa)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = q1
	ah = bO
	ai = x
	goto h
c:
	if fM != 0 {
		goto ev
	}
	m.StepsLeft = b - 1
	Fn4219(m, c+104, aM)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
ew:
	if ab == 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	af = Fn4182(m, 0, 72, c+104, o)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(af)+27)) = uint8(fT)
	if fT == 1 {
		goto ey
	}
	ro = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ro
	aQ = af
	ag = ac
aa:
	rp = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = rp | base.B2i32(fM != fU)
	if bQ == fU {
		ah = ag
		ai = x
		goto h
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if rq != 1 {
		ah = ag
		ai = x
		goto h
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	ah = ag
	ai = base.B2i32(rr != 6) & x
	goto h
en:
	o = 0
	goto c
eo:
	if bR != 45 {
		o = t
		goto c
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+17)))
	if uint32((q7-58)&255) < 246 {
		o = t
		goto c
	}
	goto ep
ez:
	if G == 0 {
		o = t
		goto c
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+88)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	rc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = rc
	o = t
	goto c
e:
	goto ez
er:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if q9 == 45 {
		goto eA
	}
	if F < 0 {
		G = ae
		goto e
	}
eB:
	G = 1
	goto e
eA:
	if F-1 < 0 {
		G = ae
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0 - F
	goto eB
ev:
	m.StepsLeft = b - 1
	Fn4226(m, aM)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	fR = 1
	m.StepsLeft = b - 1
	re = Fn4234(m, c+104, aM, fR, fR)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	goto ew
ex:
	rh = *(*int32)(unsafe.Add(a, _consts[113]))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+60))
	m.StepsLeft = b - 1
	fS = Fn4235(m, l0, 71, c+104, o)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(fS)+16)) = rk << 2
	aQ = fS
	ag = ri
	goto aa
ey:
	m.StepsLeft = b - 1
	rm = Fn4184(m, aa)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = rm
	aQ = af
	ag = ac
	goto aa
d:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	m.StepsLeft = b - 1
	rG = Fn4199(m, l0+8, i, ga)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	if rG != 0 {
		goto eC
	}
	gc = 0
	m.StepsLeft = b - 1
	aR = Fn4235(m, l0, 99, gc, gc)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	rM = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+26)) = uint8(rM)
	gd = 0
	rN = *(*int32)(unsafe.Add(a, _consts[118]))
	ge = ga | base.B2i32(rN == gd)
	if ge != 0 {
		goto eD
	}
	gf = 2048
eE:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gf
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	m.StepsLeft = b - 1
	rO = Fn4216(m, c+104)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ak = gg + 16
	u = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	b3 = u
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 == 0 {
		goto eG
	}
	gh = b3 - 1
	gi = gh + ak
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if rQ != 92 {
		b3 = gh
		goto eF
	}
	b4 = gi
eH:
	if b4 == 0 {
		goto eI
	}
	m.StepsLeft = b - 1
	al = Fn4609(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 94489280513
	aS = al + 16
	if u != 0 {
		goto eJ
	}
eK:
	rS = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aS))) = uint8(rS)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = al
	b5 = b4 + 1
	am = aS
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) < uint32(aS+(b5+(ak^-1))) {
		goto eM
	}
	m.StepsLeft = b - 1
	rV = Fn4216(m, c+80)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	if ge != 0 {
		goto eN
	}
	H = ak + u - b5
	gj = b5
eO:
	m.StepsLeft = b - 1
	an = Fn4609(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 94489280513
	gk = an + 16
	if H != 0 {
		goto eP
	}
eQ:
	rY = 0
	*(*uint8)(unsafe.Add(a, uint32(gk+H))) = uint8(rY)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	m.StepsLeft = b - 1
	rZ = Fn4216(m, c+80)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
eN:
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = rO
	gl = *(*int32)(unsafe.Add(a, _consts[113]))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+52))
	*(*int32)(unsafe.Add(a, uint32(gl)+52)) = gm + 4
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = gm
	goto b
bL:
	bX = i + 16
	bY = 10169984
	fW = 24
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if fX == fY {
		goto eS
	}
	f0 = fX - fY
eT:
	if f0 == 0 {
		goto bQ
	}
	goto bM
eS:
	bZ = 1
	fZ = fW - bZ
	if fZ != 0 {
		bX = bX + bZ
		bY = bY + bZ
		fW = fZ
		goto eR
	}
	f0 = 0
	goto eT
bO:
	b2 = 1
	f4 = f1 - b2
	if f4 != 0 {
		b0 = b0 + b2
		b1 = b1 + b2
		f1 = f4
		goto bN
	}
	f5 = 0
	goto bP
bS:
	if f7 != 281 {
		goto d
	}
	rB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(rB)
	rC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rD
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if rE&64 != 0 {
		goto b
	}
	rF = *(*int32)(unsafe.Add(a, uint32(i)))
	f8 = rF - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f8
	if f8 != 0 {
		goto b
	}
	goto L
eC:
	rI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(rI)
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if rJ&64 != 0 {
		goto b
	}
	rK = *(*int32)(unsafe.Add(a, uint32(i)))
	gb = rK - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = gb
	if gb == 0 {
		goto L
	}
	goto b
eD:
	gf = gd
	goto eE
eG:
	b4 = 0
	goto eH
eI:
	H = u
	gj = ak
	goto eO
eJ:
	base.MemoryCopy(m, aS, ak, u)
	goto eK
eM:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+uint32(_consts[119]))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(rU)
	am = am + 1
	goto eL
eP:
	base.MemoryCopy(m, gk, gj, H)
	goto eQ
bI:
	sa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(sa)
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if sb&64 != 0 {
		goto b
	}
	sc = *(*int32)(unsafe.Add(a, uint32(p)))
	gn = sc - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = gn
	if gn != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, p)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	goto b
bJ:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+26)))
	if sm != 1 {
		goto b
	}
	goto bK
bG:
	sp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(sp)
	goto b
bH:
	gu = 0
	m.StepsLeft = b - 1
	sr = Fn4235(m, l0, 157, gu, gu)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gv = *(*int32)(unsafe.Add(a, _consts[3]))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+256))
	st = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	if aW == st {
		goto eU
	}
	ao = aW
	b7 = gv
eV:
	gy = *(*int32)(unsafe.Add(a, uint32(b7)+260))
	sx = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	if sx == ao {
		goto eW
	}
	aX = ao
	gA = b7
eX:
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+80))
	sB = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	if aX != sB {
		goto ab
	}
	gC = 16
	m.StepsLeft = b - 1
	sC = Fn4385(m, I+gC, aX, gB+gC, aX)
	a = m.M
	b = m.StepsLeft
	if sC != 0 {
		goto ab
	}
	aY = 3
F:
	*(*int32)(unsafe.Add(a, uint32(sr)+4)) = aY
	goto b
eU:
	gx = 16
	m.StepsLeft = b - 1
	su = Fn4385(m, I+gx, aW, gw+gx, aW)
	a = m.M
	b = m.StepsLeft
	if su != 0 {
		sv = *(*int32)(unsafe.Add(a, _consts[3]))
		sw = *(*int32)(unsafe.Add(a, uint32(I)+12))
		ao = sw
		b7 = sv
		goto eV
	}
	aY = 1
	goto F
eW:
	gz = 16
	m.StepsLeft = b - 1
	sy = Fn4385(m, I+gz, ao, gy+gz, ao)
	a = m.M
	b = m.StepsLeft
	if sy != 0 {
		sz = *(*int32)(unsafe.Add(a, _consts[3]))
		sA = *(*int32)(unsafe.Add(a, uint32(I)+12))
		aX = sA
		gA = sz
		goto eX
	}
	aY = 2
	goto F
ab:
	aY = 0
	goto F
G:
	tE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = b9 + 4
	j = ch
	ca = ca + 1
	y = ci
	gG = tE
	J = cj
	cb = ck
	goto bx
ac:
	m.StepsLeft = b - 1
	Fn4337(m, b8)
	a = m.M
	b = m.StepsLeft
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	ch = j
	ci = y
	cj = J
	ck = cb
	goto G
by:
	cc = *(*int32)(unsafe.Add(a, uint32(b9)))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc)+2)))
	if cd&3 == 0 {
		goto H
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if base.B2i32(ce != 512)&base.B2i32(ce != 256) != 0 {
		goto H
	}
	if cd&1 != 0 {
		goto eY
	}
	if base.B2i32(cd&2 == 0)|base.B2i32(ce != 256) != 0 {
		goto H
	}
	gH = 8509354
eZ:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, gH, 0)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
H:
	m.StepsLeft = b - 1
	Fn4219(m, c+104, cc)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if sL == 1 {
		goto e0
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if j == 0 {
		goto e1
	}
	if gK != 1 {
		cf = J
		aZ = j
		goto ad
	}
	sY = *(*int32)(unsafe.Add(a, _consts[113]))
	gM = J
	gN = sY
e2:
	sZ = *(*int32)(unsafe.Add(a, uint32(gN)+64))
	m.StepsLeft = b - 1
	s0 = Fn4297(m, sZ+y*28, l0, j, c+80)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	s2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(s2)
	cf = gM
	aZ = j + 1
ad:
	m.StepsLeft = b - 1
	s3 = Fn4298(m, l0, aZ, c+104)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	ch = aZ + 1
	ci = y
	cj = cf
	ck = s3
	goto G
eY:
	gH = 8509437
	goto eZ
e0:
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if sM != 6 {
		goto e3
	}
e4:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	sO = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	if sO == 0 {
		goto ac
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if sP == 1 {
		goto e5
	}
	sS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(sS)
	w7 = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = w7
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = gI
	sT = *(*int32)(unsafe.Add(a, _consts[113]))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+60))
	m.StepsLeft = b - 1
	gJ = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	sW = 0
	*(*uint8)(unsafe.Add(a, uint32(gJ)+24)) = uint8(sW)
	ch = j
	ci = sU
	cj = J
	ck = gJ
	goto G
e3:
	m.StepsLeft = b - 1
	Fn4354(m, b8)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	goto e4
e5:
	m.StepsLeft = b - 1
	sQ = Fn4384(m, gE, gE, b8)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	goto ac
e1:
	gL = *(*int32)(unsafe.Add(a, _consts[113]))
	if gK != 1 {
		sX = *(*int32)(unsafe.Add(a, uint32(gL)+60))
		cf = sX
		aZ = 0
		goto ad
	}
	gM = y
	gN = gL
	goto e2
bz:
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gO)
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if s5 == gO {
		goto e6
	}
	s9 = *(*int32)(unsafe.Add(a, _consts[15]))
	gP = 6
	gQ = s9
e7:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gQ
	ta = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(ta)+60)) = y - 1
	goto b
e6:
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s6
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gP = s7
	gQ = s8
	goto e7
bA:
	a0 = j
	d = cb
	goto bB
I:
	goto b
ae:
	goto I
e8:
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	tA = 51
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(tA)
	tB = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(tB)
	tC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = tC
	m.StepsLeft = b - 1
	Fn4252(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto ae
bD:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gV
	tr = 53
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(tr)
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(z)+26)))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(ts)
	tt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = tt
	m.StepsLeft = b - 1
	Fn4252(m, l0, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = gV
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = -1
	goto I
bC:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if gR != 1 {
		goto e8
	}
	ti = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ti)
	tj = 11252088
	tk = *(*int32)(unsafe.Add(a, _consts[113]))
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+120))
	tm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gS = 4
	gT = tl + tm<<(uint(gS)%32)
	w8 = *(*int64)(unsafe.Add(a, uint32(gT)))
	tn = *(*int32)(unsafe.Add(a, uint32(gT)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = tn
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w8
	to = *(*int32)(unsafe.Add(a, _consts[113]))
	tp = *(*int32)(unsafe.Add(a, uint32(to)+120))
	tq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(tp+tq<<(uint(gS)%32))+8)) = gU
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gU
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -1
	goto I
bF:
	K = d - 24
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = K + 24
	if gY == z {
		goto ae
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(gY-4))))
	switch tw - 54 {
	case 0:
		goto fa
	case 1:
		goto fb
	default:
	}
p:
	K = K - 28
	goto e9
fa:
	g0 = K + 8
	ty = *(*int32)(unsafe.Add(a, uint32(g0)))
	if ty != -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = ap
	goto p
fb:
	gZ = K + 8
	tx = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if tx != -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap
	*(*int32)(unsafe.Add(a, uint32(gZ))) = ap
	goto p
bs:
	g3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+16)))
	g4 = g3 + 8
	cm = tF
	goto bt
N:
	a1 = g5
	goto x
bv:
	g5 = 8477836
	goto N
bu:
	a1 = 8481809
	goto x
bw:
	tG = *(*int32)(unsafe.Add(a, uint32(g4)))
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+16))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+4))
	a1 = tI + 16
	goto x
fc:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8499346, 0)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if tS&1 == 0 {
		goto fc
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	tV = Fn4235(m, c+80, 31, g6, 0)
	a = m.M
	b = m.StepsLeft
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	goto bh
bk:
	uh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(uh))))
	if ui != 3 {
		goto v
	}
	uj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	uk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	ul = Fn313(m, 768, uj, uk, a2)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	a4 = ul
	goto w
bl:
	ub = *(*int32)(unsafe.Add(a, uint32(g)+16))
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(ub))))
	if uc != 3 {
		goto v
	}
	ud = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ue = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	uf = Fn313(m, 770, ud, ue, a2)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	a4 = uf
	goto w
q:
	m.StepsLeft = b - 1
	t9 = Fn310(m, 516, a3, a2)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	a4 = t9
	goto w
fd:
	t8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = t8
	goto q
bi:
	t0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(t0))))
	if t1 != 3 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t2 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if t2 != 64 {
		a3 = L
		goto q
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if t3 != 6 {
		a3 = L
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	t4 = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	if t4 != 6 {
		a3 = L
		goto q
	}
	g9 = g8 + 16
	ha = 8401564
	if g9 == ha {
		goto fe
	}
	cn = g9
	co = ha
	cp = 6
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp == 0 {
		goto fg
	}
	cq = 1
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(t6)+uint32(_consts[119]))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(t5)+uint32(_consts[119]))))
	if hb == hc {
		cn = cn + cq
		co = co + cq
		cp = cp - cq
		goto ff
	}
	cr = hb - hc
af:
	if cr != 0 {
		goto fd
	}
	t7 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	hd = t7
	goto bj
fe:
	cr = 0
	goto af
fg:
	cr = 0
	goto af
ba:
	uy = *(*int32)(unsafe.Add(a, uint32(ct)))
	hi = *(*int32)(unsafe.Add(a, uint32(uy)+8))
	if hi != 0 {
		goto fh
	}
	hj = N
fi:
	cs = cs - 1
	N = hj
	ct = ct + 4
	goto a9
fh:
	uz = *(*int32)(unsafe.Add(a, uint32(hi)+8))
	hj = uz + N
	goto fi
M:
	cw = uA & base.B2i32(1 < uint32(N))
	cx = aq
	cy = hm
	a6 = 0
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cy == 0 {
		goto fk
	}
	hq = *(*int32)(unsafe.Add(a, uint32(cx)))
	uU = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	hr = base.B2i32(uU == 0)
	if a6&hr != 0 {
		goto fl
	}
	cx = cx + 4
	cy = cy - 1
	a6 = a6 | hr
	goto fj
fm:
	uH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hm = uH
	goto M
ag:
	goto fm
bc:
	cv = 0
	a5 = cu + 12
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uC = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if !(uint32(cv) < uint32(uC)) {
		uG = *(*int32)(unsafe.Add(a, uint32(q)+8))
		hl = uG
		goto bd
	}
	m.StepsLeft = b - 1
	Fn4191(m, a5)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a5)))
	uE = int32(*(*uint16)(unsafe.Add(a, uint32(hk))))
	if uE != 64 {
		goto ag
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+16)))
	switch uF - 4 {
	case 0, 2:
	default:
		goto ag
	}
	cv = cv + 1
	a5 = a5 + 4
	goto fn
fl:
	wb = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	*(*int32)(unsafe.Add(a, _consts[111])) = wb
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8461309, 0)
	a = m.M
	b = m.StepsLeft
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	vg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	cI = Fn4613(m, 4, vg, 0)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	if a6&1 != 0 {
		goto ai
	}
	if cw == 0 {
		goto fo
	}
fp:
	if O != 0 {
		goto fq
	}
fr:
	hG = 0
	m.StepsLeft = b - 1
	cJ = Fn4182(m, hG, 197, c+104, hG)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+25)))
	if vo != 1 {
		goto aj
	}
	vp = *(*int32)(unsafe.Add(a, _consts[113]))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+120))
	vr = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	hH = vq + vr<<4
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+9)))
	if vs == 0 {
		goto aj
	}
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	vt = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = vt + 1
aj:
	vu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if vu != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = 1
ai:
	hJ = l0 + 8
	hK = 0
	hL = 1
	bb = hK
	au = hK
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(hM) <= uint32(bb) {
		goto ft
	}
	hO = bb << 2
	hP = *(*int32)(unsafe.Add(a, uint32(aq+hO)))
	vv = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(hP)+8))
	if cK != 0 {
		goto fu
	}
	if cw == 0 {
		goto fv
	}
fw:
	if O == 0 {
		cO = au
		goto ak
	}
	hY = *(*int32)(unsafe.Add(a, _consts[113]))
	vN = *(*int32)(unsafe.Add(a, uint32(hY)+64))
	vO = *(*int32)(unsafe.Add(a, uint32(hY)+60))
	*(*int32)(unsafe.Add(a, uint32(vN+cG*28)+16)) = vO
	cO = au
ak:
	hZ = c + 56
	m.StepsLeft = b - 1
	Fn4219(m, hZ, vv)
	a = m.M
	b = m.StepsLeft
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	if hL&1 != 0 {
		goto fx
	}
	h0 = 0
	m.StepsLeft = b - 1
	cP = Fn4182(m, h0, 31, c+56, h0)
	a = m.M
	b = m.StepsLeft
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(cP)+27)) = uint8(h1)
	if h1 == 1 {
		goto fy
	}
	vV = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = vV
al:
	h2 = 0
	m.StepsLeft = b - 1
	vW = Fn4241(m, h2)
	a = m.M
	b = m.StepsLeft
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cI+hO))) = vW
	hL = h2
	bb = bb + 1
	au = cO
	goto fs
fz:
	m.StepsLeft = b - 1
	hs = Fn4613(m, 4, N, 0)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	a7 = 0
	a8 = v
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(a8) < uint32(uW) {
		goto fB
	}
	hB = 0
	m.StepsLeft = b - 1
	ve = Fn4241(m, hB)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	cG = -1
	O = hB
	at = hs
	cH = ve
	goto ah
fk:
	if cw == 0 {
		goto fz
	}
	m.StepsLeft = b - 1
	cz = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	hn = 0
	m.StepsLeft = b - 1
	Fn4429(m, cz, N, hn, hn)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cz
	uK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(uK)
	m.StepsLeft = b - 1
	cA = Fn4182(m, 0, 195, c+104, c+56)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, _consts[113]))
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+25)))
	if uM != 1 {
		cC = cB
		goto am
	}
	uN = *(*int32)(unsafe.Add(a, uint32(cB)+120))
	uO = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	ho = uN + uO<<4
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+9)))
	if uP == 0 {
		cC = cB
		goto am
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	uQ = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = uQ + 1
	uR = *(*int32)(unsafe.Add(a, _consts[113]))
	cC = uR
am:
	uS = *(*int32)(unsafe.Add(a, uint32(cC)+64))
	uT = base.I32_div_s(cA-uS, int32(28))
	cG = uT
	O = cz
	at = 0
	cH = 0
	goto ah
fB:
	uX = *(*int32)(unsafe.Add(a, uint32(aq+a8<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(uX)+8))
	if cD != 0 {
		goto fC
	}
	hA = a7
fD:
	a7 = hA
	a8 = a8 + 1
	goto fA
fC:
	a9 = 0
	cE = hs + a7<<2
	cF = cD + 12
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uY = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if !(uint32(a9) < uint32(uY)) {
		hA = a9 + a7
		goto fD
	}
	ht = c + 56
	uZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.StepsLeft = b - 1
	Fn4219(m, ht, uZ)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if u1&6 != 0 {
		goto fF
	}
	hu = 16
fG:
	m.StepsLeft = b - 1
	ba = Fn4182(m, 0, hu, c+104, ht)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*uint8)(unsafe.Add(a, uint32(ba)+27)) = uint8(hv)
	if hv == 1 {
		goto fH
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hw = u5
fI:
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = hw
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+25)))
	if u6 != 1 {
		goto an
	}
	u7 = *(*int32)(unsafe.Add(a, _consts[113]))
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)+120))
	u9 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hx = u8 + u9<<4
	va = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+9)))
	if va == 0 {
		goto an
	}
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	vb = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = vb + 1
an:
	m.StepsLeft = b - 1
	vc = Fn4243(m, 44, c+80, 0)
	a = m.M
	b = m.StepsLeft
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = vc
	hz = 4
	a9 = a9 + 1
	cE = cE + hz
	cF = cF + hz
	goto fE
fF:
	hu = 196
	goto fG
fH:
	m.StepsLeft = b - 1
	u3 = Fn4184(m, c+88)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	hw = u3
	goto fI
fo:
	hC = *(*int32)(unsafe.Add(a, _consts[113]))
	vi = *(*int32)(unsafe.Add(a, uint32(hC)+64))
	hD = vi + cH*28
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+24)))
	if vj == 42 {
		goto fJ
	}
	hE = 8
fK:
	vk = *(*int32)(unsafe.Add(a, uint32(hC)+60))
	*(*int32)(unsafe.Add(a, uint32(hD+hE))) = vk
	goto fp
fJ:
	hE = 4
	goto fK
fq:
	hF = *(*int32)(unsafe.Add(a, _consts[113]))
	vl = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	vm = *(*int32)(unsafe.Add(a, uint32(hF)+60))
	*(*int32)(unsafe.Add(a, uint32(vl+cG*28)+16)) = vm
	goto fr
fL:
	cQ = cI
	cR = 0
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cR) < uint32(vY) {
		goto fN
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if h6&6 != 0 {
		goto fO
	}
	if h6 != 1 {
		goto r
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+121)))
	if v5 == 0 {
		goto r
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	v6 = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = v6 - 1
	*(*int32)(unsafe.Add(a, uint32(h8))) = h9
	if h9 != 0 {
		goto r
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	Fn4336(m, v7)
	a = m.M
	b = m.StepsLeft
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
r:
	if at != 0 {
		goto fP
	}
fQ:
	m.StepsLeft = b - 1
	Fn4610(m, cI)
	a = m.M
	b = m.StepsLeft
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	goto b
ft:
	if hM == 0 {
		goto fR
	}
fS:
	goto fL
fR:
	hN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hN
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hN)
	goto fS
fT:
	cO = bc + au
	goto ak
fu:
	cL = cK + 12
	bc = 0
	cM = at + au<<2
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vw = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if uint32(vw) <= uint32(bc) {
		goto fT
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cL)))
	if at != 0 {
		goto fV
	}
fW:
	if O == 0 {
		goto ao
	}
	vB = *(*int32)(unsafe.Add(a, _consts[113]))
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = vC
	hT = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hT
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+16)))
	if vD == hT {
		goto fX
	}
	vH = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	m.StepsLeft = b - 1
	vI = Fn4452(m, O, vH, c+56)
	a = m.M
	b = m.StepsLeft
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
ao:
	hU = 4
	cL = cL + hU
	bc = bc + 1
	cM = cM + hU
	goto fU
fV:
	vx = *(*int32)(unsafe.Add(a, uint32(cM)))
	hQ = *(*int32)(unsafe.Add(a, _consts[113]))
	vy = *(*int32)(unsafe.Add(a, uint32(hQ)+64))
	hR = vy + vx*28
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+24)))
	if vz == 42 {
		goto fY
	}
	hS = 8
fZ:
	vA = *(*int32)(unsafe.Add(a, uint32(hQ)+60))
	*(*int32)(unsafe.Add(a, uint32(hR+hS))) = vA
	goto fW
fY:
	hS = 4
	goto fZ
fX:
	vE = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	m.StepsLeft = b - 1
	vF = Fn4462(m, O, vE, c+56)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	goto ao
fv:
	hV = *(*int32)(unsafe.Add(a, _consts[113]))
	vK = *(*int32)(unsafe.Add(a, uint32(hV)+64))
	hW = vK + cH*28
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+24)))
	if vL == 42 {
		goto f0
	}
	hX = 8
f1:
	vM = *(*int32)(unsafe.Add(a, uint32(hV)+60))
	*(*int32)(unsafe.Add(a, uint32(hW+hX))) = vM
	goto fw
f0:
	hX = 4
	goto f1
fx:
	m.StepsLeft = b - 1
	vQ = Fn4235(m, l0, 31, hZ, 0)
	a = m.M
	b = m.StepsLeft
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	goto al
fy:
	m.StepsLeft = b - 1
	vT = Fn4184(m, hJ)
	a = m.M
	b = m.StepsLeft
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = vT
	goto al
fN:
	vZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	h3 = *(*int32)(unsafe.Add(a, _consts[113]))
	v0 = *(*int32)(unsafe.Add(a, uint32(h3)+64))
	h4 = v0 + vZ*28
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+24)))
	if v1 == 42 {
		goto f2
	}
	h5 = 8
f3:
	v2 = *(*int32)(unsafe.Add(a, uint32(h3)+60))
	*(*int32)(unsafe.Add(a, uint32(h4+h5))) = v2
	cQ = cQ + 4
	cR = cR + 1
	goto fM
f2:
	h5 = 4
	goto f3
fO:
	h7 = 0
	m.StepsLeft = b - 1
	v3 = Fn4182(m, h7, 70, c+104, h7)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v3)+16)) = 2
	goto r
fP:
	m.StepsLeft = b - 1
	Fn4610(m, at)
	a = m.M
	b = m.StepsLeft
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	goto fQ
a0:
	wl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(wl)
	goto b
a7:
	ii = 4
	goto a8
a1:
	in = 4
	goto a2
a3:
	m.StepsLeft = b - 1
	wJ = Fn4184(m, is)
	a = m.M
	b = m.StepsLeft
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	it = wJ
	goto a4
a5:
	iw = 4
	goto a6
}
func Fn5323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b4, f3, c, f4, f5, p, f6, f7, f8, b5, f9, ga, gb, gc, gd, b6 int32
	var ge, gf, gg, gh, gi, gj, aX, gk, gl, gm, gn, gp, H, gq, gr, b7 int32
	var gs, gt, b8, gu, gv, gw, gx, gy, aC, gz, gA, I, gB, gC, gD, b9 int32
	var gE, ca, gF, cb, aY, aZ, cc, q, g, aD, cd, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, y, ce, J, gO, cf, a0, gP, cg, a1, gQ, ch, a2, gR int32
	var ci, a3, gS, cj, a4, gT, ck, cl, gU, a5, cm, gV, cn, co, aO, gW int32
	var a6, gX, gY, cp, cq, gZ, g0, cr, g1, cs, K, g2, ct, cu, g3, cv int32
	var g4, aE, g5, cw, g6, g7, aP, g8, g9, ha, a7, hb, hc, hd, he, hf int32
	var L, hg, hh, cx, hi, hj, hk, hl, N, a8, a9, cy, r, h, aF, cz int32
	var hm, hn, ho, hp, hq, hr, hs, ht, z, cA, O, hu, cB, ba, hv, cC int32
	var bb, hw, cD, bc, hx, cE, bd, hy, cF, be, hz, cG, cH, hA, bf, cI int32
	var hB, cJ, cK, aQ, hC, bg, hD, hE, cL, cM, hF, hG, cN, hH, cO, P int32
	var hI, cP, cQ, hJ, cR, hK, e, hL, bh, hM, hN, bi, bj, s, i, aG int32
	var cS, hO, hP, hQ, hR, hS, hT, hU, hV, A, cT, Q, hW, cU, bk, hX int32
	var cV, bl, hY, cW, bm, hZ, cX, bn, h0, cY, bo, h1, cZ, c0, h2, bp int32
	var c1, h3, c2, c3, aR, h4, bq, h5, h6, c4, c5, h7, h8, c6, h9, c7 int32
	var R, ia, br, c8, ib, c9, ic, id, ie, da, ig, bs, bt, db, t, j int32
	var aH, dc, ih, ii, ij, ik, il, im, in, io, B, dd, S, ip, de, bu int32
	var iq, df, bv, ir, dg, bw, is, dh, bx, it, di, by, iu, dj, dk, iv int32
	var bz, dl, iw, dm, dn, aS, ix, bA, iy, iz, do, dp, iA, iB, dq, iC int32
	var dr, T, iD, bB, ds, iE, dt, iF, iG, iH, du, iI, iJ, u, iK, iL int32
	var iM, aI, iN, iO, iP, iQ, iR, bC, iS, iT, iU, iV, iW, bD, iX, iY int32
	var iZ, i0, i1, bE, i2, i3, i4, i5, i6, k, i7, i8, U, i9, ja, jb int32
	var dv, jc, dw, jd, dx, je, V, jf, jg, jh, dy, ji, dz, jj, jk, W int32
	var jl, jm, jn, dA, jo, dB, jp, dC, jq, X, jr, js, jt, dD, ju, dE int32
	var jv, jw, Y, jx, jy, jz, dF, jA, dG, jB, jC, Z, jD, jE, jF, dH int32
	var jG, dI, jH, dJ, jI, jJ, jK, jL, dK, bF, bG, dL, v, l, aJ, dM int32
	var jM, jN, jO, jP, jQ, jR, jS, jT, C, dN, aa, jU, dO, bH, jV, dP int32
	var bI, jW, dQ, bJ, jX, dR, bK, jY, dS, bL, jZ, dT, dU, j0, bM, dV int32
	var j1, dW, dX, aT, j2, bN, j3, j4, dY, dZ, j5, j6, d0, j7, d1, ab int32
	var j8, d2, d3, j9, d4, ka, F, kb, d5, kc, kd, ke, kf, d6, kg, kh int32
	var ki, f, kj, kk, kl, ac, km, kn, ko, d7, kp, d8, kq, kr, ad, ks int32
	var kt, ku, d9, kv, ea, kw, kx, ae, ky, kz, kA, eb, kB, ec, kC, kD int32
	var af, kE, kF, kG, ed, kH, ee, kI, kJ, ag, kK, kL, kM, ef, kN, eg int32
	var kO, kP, ah, kQ, kR, kS, eh, kT, ei, kU, ej, kV, kW, kX, kY, aU int32
	var kZ, k0, k1, bO, k2, k3, k4, k5, k6, d, k7, k8, k9, ai, la, lb int32
	var lc, ek, ld, el, le, lf, aj, lg, lh, li, em, lj, en, lk, eo, ll int32
	var ak, lm, ln, lo, ep, lp, eq, lq, lr, al, ls, lt, lu, er, lv, es int32
	var lw, et, lx, am, ly, lz, lA, eu, lB, ev, lC, lD, an, lE, lF, lG int32
	var ew, lH, ex, lI, lJ, ao, lK, lL, lM, ey, lN, ez, lO, lP, ap, lQ int32
	var lR, lS, eA, lT, eB, lU, lV, aq, lW, lX, lY, eC, lZ, eD, l2, l3 int32
	var ar, l4, l5, l6, eE, l7, eF, l8, eG, l9, ma, mb, mc, eH, md, me int32
	var mf, mg, eI, bP, bQ, eJ, w, n, aK, eK, mh, mi, mj, mk, ml, mm int32
	var mn, mo, D, eL, as, mp, eM, bR, mq, eN, bS, mr, eO, bT, ms, eP int32
	var bU, mt, eQ, bV, mu, eR, eS, mv, bW, eT, mw, eU, eV, aV, mx, bX int32
	var my, mz, eW, eX, mA, mB, eY, mC, eZ, at, mD, e0, e1, mE, e2, mF int32
	var G, mG, e3, mH, mI, mJ, mK, e4, mL, mM, mN, x, mO, mP, e5, mQ int32
	var au, mR, mS, mT, e6, mU, e7, mV, mW, av, mX, mY, mZ, e8, m0, e9 int32
	var m1, fa, m2, aw, m3, m4, m5, fb, m6, fc, m7, m8, ax, m9, na, nb int32
	var fd, nc, fe, nd, ff, ne, nf, ng, nh, fg, ni, nj, nk, nl, nm, E int32
	var nn, no, np, aL, nq, nr, fh, ns, nt, bY, nu, nv, nw, nx, ny, nz int32
	var aM, nA, nB, fi, nC, nD, nE, nF, nG, nH, nI, bZ, nJ, nK, nL, nM int32
	var nN, ay, nO, nP, nQ, az, nR, nS, nT, fj, nU, fk, nV, fl, nW, nX int32
	var nY, nZ, n0, o, n1, n2, n3, b0, n4, n5, n6, n7, n8, aW, n9, oa int32
	var ob, oc, b1, od, oe, of, og, b2, oh, oi, oj, ok, ol, aN, om, on int32
	var fm, oo, op, fn, oq, or, b3, os, aA, ot, ou, ov, ow, ox, aB, oy int32
	var oz, oA, oB, oC, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, oD, oE, fz, fA, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, oF int64
	var oG, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gu, gC, hk, ja, jg, jm, js, jy, jE, jK, kn, kt, kz, kF, kL, kR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kX, lb, lh, ln, lt, lz, lF, lL, lR, lX, l5, mb, mf, mS, mY, m4
	_, _, _, _, _, _, _, _ = na, ng, nk, nu, nE, nS, nY, oq
	b4 = 0
	f3 = m.G0
	c = f3 - 1072
	m.G0 = c
	f4 = 11255464
	base.MemoryCopy(m, f4, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[120])) = 2985
	*(*int32)(unsafe.Add(a, _consts[121])) = 2986
	*(*int32)(unsafe.Add(a, _consts[122])) = 2987
	*(*int32)(unsafe.Add(a, _consts[123])) = 32
	*(*int32)(unsafe.Add(a, _consts[124])) = b4
	f5 = *(*int32)(unsafe.Add(a, _consts[34]))
	p = c + 728
	base.MemoryFill(m, p, b4, int32(328))
	f6 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	f7 = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, 8451803, 19, 1)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = f7
	m.StepsLeft = b - 1
	f9 = Fn2884(m, p, f5, b5)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = f9
	base.MemoryFill(m, p, int32(0), int32(328))
	gb = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	gc = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, 8452967, 10, 1)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10378032
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = gc
	b6 = 0
	m.StepsLeft = b - 1
	ge = Fn2884(m, p, b6, b6)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = ge
	gg = *(*int32)(unsafe.Add(a, _consts[26]))
	base.MemoryFill(m, p, int32(0), int32(328))
	gh = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	gi = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, 8437108, 9, 1)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = gi
	m.StepsLeft = b - 1
	aX = Fn2887(m, p)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = gg
	m.StepsLeft = b - 1
	Fn2886(m, aX, 1, c+448)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = aX
	base.MemoryFill(m, p, int32(0), int32(328))
	gm = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	gn = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, 8410535, 26, 1)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10378128
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = gn
	m.StepsLeft = b - 1
	H = Fn2884(m, p, 0, 536870976)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = aX
	m.StepsLeft = b - 1
	Fn2886(m, H, 1, c+432)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	fp = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fp
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = b7
	gs = *(*int32)(unsafe.Add(a, _consts[3]))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = fp
	b8 = c + 1056
	m.StepsLeft = b - 1
	gu = Fn2894(m, H, gt, b8, 1, b7, c+424)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = H
	*(*int32)(unsafe.Add(a, uint32(H)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(H)+236)) = 11255464
	base.MemoryFill(m, p, int32(0), int32(328))
	gw = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	gx = m.T0[gw].(func(*base.Module, int32, int32, int32) int32)(m, 8452884, 18, 1)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10379328
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = gx
	m.StepsLeft = b - 1
	aC = Fn2884(m, p, H, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 2048
	gA = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	I = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, 8533100, 13, 1)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	fq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = fq
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fq
	m.StepsLeft = b - 1
	gC = Fn2905(m, aC, I, b8, 1, 0, c+416)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if b9&64 != 0 {
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(I)))
	ca = gE - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto b
	}
	if b9&128 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn4610(m, I)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
b:
	cb = aC + 40
	aY = 8507477
	aZ = 10
	cc = 0
	q = 5381
	g = cc
	aD = cc
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = aZ + aD
	if 8 <= uint32(cd) {
		goto aB
	}
	J = aY - aD
	switch cd - 1 {
	case 0:
		goto aC
	case 1:
		cj = q
		a4 = J
		goto J
	case 2:
		goto aD
	case 3:
		ch = q
		a2 = J
		goto K
	case 4:
		goto aE
	case 5:
		cf = q
		a0 = J
		goto L
	case 6:
		goto aF
	default:
		a5 = q
	}
aG:
	cm = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cn = cm + (gV|a5)<<2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co == -1 {
		goto aI
	}
	aO = co + cm
	gW = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if gW != a5|-2147483648 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if a6 == 0 {
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if gX != aZ {
		goto c
	}
	m.StepsLeft = b - 1
	gY = Fn6131(m, a6+16, aY, aZ)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		cp = aO
		goto M
	}
c:
	cn = aO + 12
	goto aH
a:
	m.StepsLeft = b
	return 0
az:
	m.StepsLeft = b - 1
	Fn6156(m, I)
	a = m.M
	b = m.StepsLeft
	goto b
aJ:
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	gZ = *(*int32)(unsafe.Add(a, _consts[3]))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+312))
	cr = 2
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	cs = 0
	m.StepsLeft = b - 1
	K = Fn157(m, cq+32, g0, cr, base.B2i32(g1 != cr), cs, cs)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, _consts[3]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+328))
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = cu
	g3 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if g3&64 != 0 {
		goto aK
	}
	cv = 262
aL:
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = cv
	g4 = *(*int32)(unsafe.Add(a, uint32(ct)+316))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = g4
	m.StepsLeft = b - 1
	aE = Fn4614(m, 96)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 313532612608
	*(*int64)(unsafe.Add(a, uint32(aE))) = 644245094401
	base.MemoryCopy(m, aE+16, int32(8419083), int32(73))
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+89)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = aE
	g6 = *(*int32)(unsafe.Add(a, _consts[3]))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+108))
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = g7
	*(*int32)(unsafe.Add(a, _consts[129])) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aC)+236)) = 11255464
	aP = c + 728
	base.MemoryFill(m, aP, cw, int32(328))
	g8 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	g9 = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, 8438665, 19, 1)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10379680
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = g9
	m.StepsLeft = b - 1
	a7 = Fn2884(m, aP, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(a7)+236)) = 11255464
	hc = *(*int32)(unsafe.Add(a, _consts[127]))
	base.MemoryFill(m, aP, int32(0), int32(328))
	hd = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	he = m.T0[hd].(func(*base.Module, int32, int32, int32) int32)(m, 8441675, 19, 1)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10380064
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = he
	m.StepsLeft = b - 1
	L = Fn2884(m, aP, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = hc
	m.StepsLeft = b - 1
	Fn2886(m, L, 1, c+400)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	fr = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fr
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = cx
	hi = *(*int32)(unsafe.Add(a, _consts[3]))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = fr
	m.StepsLeft = b - 1
	hk = Fn2894(m, L, hj, c+1056, 1, cx, c+392)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	N = L + 40
	a8 = 8415436
	a9 = 8
	cy = 0
	r = 5381
	h = cy
	aF = cy
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = a9 + aF
	if 8 <= uint32(cz) {
		goto aN
	}
	O = a8 - aF
	switch cz - 1 {
	case 0:
		goto aO
	case 1:
		cF = r
		be = O
		goto N
	case 2:
		goto aP
	case 3:
		cD = r
		bc = O
		goto O
	case 4:
		goto aQ
	case 5:
		cB = r
		ba = O
		goto P
	case 6:
		goto aR
	default:
		bf = r
	}
aS:
	cI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cJ = cI + (hB|bf)<<2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK == -1 {
		goto aU
	}
	aQ = cK + cI
	hC = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if hC != bf|-2147483648 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if bg == 0 {
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if hD != a9 {
		goto d
	}
	m.StepsLeft = b - 1
	hE = Fn6131(m, bg+16, a8, a9)
	a = m.M
	b = m.StepsLeft
	if hE == 0 {
		cL = aQ
		goto Q
	}
d:
	cJ = aQ + 12
	goto aT
aB:
	gG = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[131]))))
	gH = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[132]))))
	gI = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[133]))))
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[134]))))
	gK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[135]))))
	gL = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[136]))))
	gM = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[137]))))
	gN = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[138]))))
	y = 33
	ce = 8
	q = gG + (gH+(gI+(gJ+(gK+(gL+(gM+(gN+q*y)*y)*y)*y)*y)*y)*y)*y
	g = g + ce
	aD = aD - ce
	goto aA
R:
	gU = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	a5 = gU + ck*33
	goto aG
J:
	gT = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	ck = gT + cj*33
	cl = a4 + 1
	goto R
S:
	gS = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	cj = gS + ci*33
	a4 = a3 + 1
	goto J
K:
	gR = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	ci = gR + ch*33
	a3 = a2 + 1
	goto S
T:
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	ch = gQ + cg*33
	a2 = a1 + 1
	goto K
L:
	gP = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	cg = gP + cf*33
	a1 = a0 + 1
	goto T
aF:
	gO = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[138]))))
	cf = gO + q*33
	a0 = aY - aD + 1
	goto L
aC:
	ck = q
	cl = J
	goto R
aD:
	ci = q
	a3 = J
	goto S
aE:
	cg = q
	a1 = J
	goto T
M:
	goto aJ
aI:
	cp = 0
	goto M
aK:
	cv = 6
	goto aL
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	hF = *(*int32)(unsafe.Add(a, _consts[3]))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+312))
	cN = 2
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	cO = 0
	m.StepsLeft = b - 1
	P = Fn157(m, cM+32, hG, cN, base.B2i32(hH != cN), cO, cO)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+328))
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = cQ
	hJ = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if hJ&64 != 0 {
		goto aW
	}
	cR = 262
aX:
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = cR
	hK = *(*int32)(unsafe.Add(a, uint32(cP)+316))
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = hK
	m.StepsLeft = b - 1
	e = Fn4614(m, 64)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 180388626432
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	base.MemoryCopy(m, e+16, int32(8512023), int32(42))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+58)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = e
	hM = *(*int32)(unsafe.Add(a, _consts[3]))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+108))
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = hN
	bi = 8393411
	bj = 7
	s = 5381
	i = bh
	aG = bh
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = bj + aG
	if 8 <= uint32(cS) {
		goto aZ
	}
	Q = bi - aG
	switch cS - 1 {
	case 0:
		goto a0
	case 1:
		cY = s
		bo = Q
		goto U
	case 2:
		goto a1
	case 3:
		cW = s
		bm = Q
		goto V
	case 4:
		goto a2
	case 5:
		cU = s
		bk = Q
		goto W
	case 6:
		goto a3
	default:
		bp = s
	}
a4:
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c2 = c1 + (h3|bp)<<2
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3 == -1 {
		goto a6
	}
	aR = c3 + c1
	h4 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if h4 != bp|-2147483648 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if bq == 0 {
		goto e
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if h5 != bj {
		goto e
	}
	m.StepsLeft = b - 1
	h6 = Fn6131(m, bq+16, bi, bj)
	a = m.M
	b = m.StepsLeft
	if h6 == 0 {
		c4 = aR
		goto X
	}
e:
	c2 = aR + 12
	goto a5
aN:
	hm = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[139]))))
	hn = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[140]))))
	ho = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[141]))))
	hp = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[142]))))
	hq = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))))
	hr = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[144]))))
	hs = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[145]))))
	ht = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[146]))))
	z = 33
	cA = 8
	r = hm + (hn+(ho+(hp+(hq+(hr+(hs+(ht+r*z)*z)*z)*z)*z)*z)*z)*z
	h = h + cA
	aF = aF - cA
	goto aM
Y:
	hA = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	bf = hA + cG*33
	goto aS
N:
	hz = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	cG = hz + cF*33
	cH = be + 1
	goto Y
Z:
	hy = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	cF = hy + cE*33
	be = bd + 1
	goto N
O:
	hx = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	cE = hx + cD*33
	bd = bc + 1
	goto Z
aa:
	hw = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	cD = hw + cC*33
	bc = bb + 1
	goto O
P:
	hv = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	cC = hv + cB*33
	bb = ba + 1
	goto aa
aR:
	hu = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[146]))))
	cB = hu + r*33
	ba = a8 - aF + 1
	goto P
aO:
	cG = r
	cH = O
	goto Y
aP:
	cE = r
	bd = O
	goto Z
aQ:
	cC = r
	bb = O
	goto aa
Q:
	goto aV
aU:
	cL = 0
	goto Q
aW:
	cR = 6
	goto aX
a7:
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	h7 = *(*int32)(unsafe.Add(a, _consts[3]))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+312))
	c6 = 2
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	c7 = 0
	m.StepsLeft = b - 1
	R = Fn157(m, c5+32, h8, c6, base.B2i32(h9 != c6), c7, c7)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+328))
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = c8
	ib = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if ib&64 != 0 {
		goto a8
	}
	c9 = 262
a9:
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = c9
	ic = *(*int32)(unsafe.Add(a, uint32(br)+316))
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = ic
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = e
	id = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if id&64 != 0 {
		goto ba
	}
	ie = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ie + 1
	da = 262
bb:
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = da
	ig = *(*int32)(unsafe.Add(a, uint32(br)+108))
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = ig
	bs = 8489397
	bt = 10
	db = 0
	t = 5381
	j = db
	aH = db
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = bt + aH
	if 8 <= uint32(dc) {
		goto bd
	}
	S = bs - aH
	switch dc - 1 {
	case 0:
		goto be
	case 1:
		di = t
		by = S
		goto ab
	case 2:
		goto bf
	case 3:
		dg = t
		bw = S
		goto ac
	case 4:
		goto bg
	case 5:
		de = t
		bu = S
		goto ad
	case 6:
		goto bh
	default:
		bz = t
	}
bi:
	dl = *(*int32)(unsafe.Add(a, uint32(N)+16))
	iw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dm = dl + (iw|bz)<<2
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn == -1 {
		goto bk
	}
	aS = dn + dl
	ix = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if ix != bz|-2147483648 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if bA == 0 {
		goto f
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if iy != bt {
		goto f
	}
	m.StepsLeft = b - 1
	iz = Fn6131(m, bA+16, bs, bt)
	a = m.M
	b = m.StepsLeft
	if iz == 0 {
		do = aS
		goto ae
	}
f:
	dm = aS + 12
	goto bj
aZ:
	hO = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[147]))))
	hP = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[148]))))
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[149]))))
	hR = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[150]))))
	hS = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[151]))))
	hT = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[152]))))
	hU = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[153]))))
	hV = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[154]))))
	A = 33
	cT = 8
	s = hO + (hP+(hQ+(hR+(hS+(hT+(hU+(hV+s*A)*A)*A)*A)*A)*A)*A)*A
	i = i + cT
	aG = aG - cT
	goto aY
af:
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(c0))))
	bp = h2 + cZ*33
	goto a4
U:
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	cZ = h1 + cY*33
	c0 = bo + 1
	goto af
ag:
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	cY = h0 + cX*33
	bo = bn + 1
	goto U
V:
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	cX = hZ + cW*33
	bn = bm + 1
	goto ag
ah:
	hY = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	cW = hY + cV*33
	bm = bl + 1
	goto V
W:
	hX = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	cV = hX + cU*33
	bl = bk + 1
	goto ah
a3:
	hW = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[154]))))
	cU = hW + s*33
	bk = bi - aG + 1
	goto W
a0:
	cZ = s
	c0 = Q
	goto af
a1:
	cX = s
	bn = Q
	goto ag
a2:
	cV = s
	bl = Q
	goto ah
X:
	goto a7
a6:
	c4 = 0
	goto X
a8:
	c9 = 6
	goto a9
ba:
	da = 6
	goto bb
bl:
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	iA = *(*int32)(unsafe.Add(a, _consts[3]))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+312))
	dq = 2
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	dr = 0
	m.StepsLeft = b - 1
	T = Fn157(m, dp+32, iB, dq, base.B2i32(iC != dq), dr, dr)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	ds = *(*int32)(unsafe.Add(a, uint32(bB)+328))
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = ds
	iE = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if iE&64 != 0 {
		goto bm
	}
	dt = 262
bn:
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = dt
	iF = *(*int32)(unsafe.Add(a, uint32(bB)+316))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = iF
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = e
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if iG&64 != 0 {
		goto bo
	}
	iH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = iH + 1
	du = 262
bp:
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = du
	iI = *(*int32)(unsafe.Add(a, uint32(bB)+108))
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = iI
	*(*int32)(unsafe.Add(a, _consts[155])) = L
	*(*int32)(unsafe.Add(a, uint32(L)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(L)+236)) = 11255464
	iJ = *(*int32)(unsafe.Add(a, _consts[26]))
	u = c + 728
	base.MemoryFill(m, u, int32(0), int32(328))
	iK = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	iL = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, 8484309, 14, 1)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10380832
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = iL
	m.StepsLeft = b - 1
	aI = Fn2884(m, u, 0, 536870976)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = iJ
	m.StepsLeft = b - 1
	Fn2886(m, aI, 1, c+384)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aI)+236)) = 11255464
	base.MemoryFill(m, u, int32(0), int32(328))
	iP = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	iQ = m.T0[iP].(func(*base.Module, int32, int32, int32) int32)(m, 8484392, 19, 1)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10380944
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = iQ
	m.StepsLeft = b - 1
	bC = Fn2884(m, u, aI, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bC)+236)) = 11255464
	iT = *(*int32)(unsafe.Add(a, _consts[156]))
	base.MemoryFill(m, u, int32(0), int32(328))
	iU = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	iV = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, 8484324, 19, 1)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10381040
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = iV
	m.StepsLeft = b - 1
	bD = Fn2884(m, u, iT, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bD)+236)) = 11255464
	iY = *(*int32)(unsafe.Add(a, _consts[156]))
	base.MemoryFill(m, u, int32(0), int32(328))
	iZ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	i0 = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, 8484282, 26, 1)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10381104
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = i0
	m.StepsLeft = b - 1
	bE = Fn2884(m, u, iY, 0)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bE)+236)) = 11255464
	i3 = *(*int32)(unsafe.Add(a, _consts[128]))
	base.MemoryFill(m, u, int32(0), int32(328))
	i4 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	i5 = m.T0[i4].(func(*base.Module, int32, int32, int32) int32)(m, 8496543, 16, 1)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10381168
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = i5
	m.StepsLeft = b - 1
	k = Fn2884(m, u, i3, 0)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 16
	i8 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	U = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, 8533779, 9, 1)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	fs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = fs
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = fs
	m.StepsLeft = b - 1
	ja = Fn2905(m, k, U, c+1056, 1, 0, c+376)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if dv&64 != 0 {
		goto g
	}
	jc = *(*int32)(unsafe.Add(a, uint32(U)))
	dw = jc - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto g
	}
	if dv&128 != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn4610(m, U)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 4
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = dx
	je = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	V = m.T0[je].(func(*base.Module, int32, int32, int32) int32)(m, 8533890, 9, dx)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	ft = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = ft
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = ft
	m.StepsLeft = b - 1
	jg = Fn2905(m, k, V, c+712, 1, 0, c+368)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if dy&64 != 0 {
		goto h
	}
	ji = *(*int32)(unsafe.Add(a, uint32(V)))
	dz = ji - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto h
	}
	if dy&128 != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn4610(m, V)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 2
	jk = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	W = m.T0[jk].(func(*base.Module, int32, int32, int32) int32)(m, 8533062, 12, 1)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	fu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = fu
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = fu
	m.StepsLeft = b - 1
	jm = Fn2905(m, k, W, c+696, 1, 0, c+360)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if dA&64 != 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(W)))
	dB = jo - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = dB
	if dB != 0 {
		goto i
	}
	if dA&128 != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn4610(m, W)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
i:
	dC = 4
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = dC
	jq = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	X = m.T0[jq].(func(*base.Module, int32, int32, int32) int32)(m, 8531111, 10, 1)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	fv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = fv
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = fv
	m.StepsLeft = b - 1
	js = Fn2905(m, k, X, c+680, 1, 0, c+352)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if dD&64 != 0 {
		goto j
	}
	ju = *(*int32)(unsafe.Add(a, uint32(X)))
	dE = ju - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = dE
	if dE != 0 {
		goto j
	}
	if dD&128 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn4610(m, X)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 64
	jw = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Y = m.T0[jw].(func(*base.Module, int32, int32, int32) int32)(m, 8521994, 11, 1)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	fw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = fw
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = fw
	m.StepsLeft = b - 1
	jy = Fn2905(m, k, Y, c+664, 1, 0, c+344)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dF&64 != 0 {
		goto k
	}
	jA = *(*int32)(unsafe.Add(a, uint32(Y)))
	dG = jA - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dG
	if dG != 0 {
		goto k
	}
	if dF&128 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn4610(m, Y)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 32
	jC = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Z = m.T0[jC].(func(*base.Module, int32, int32, int32) int32)(m, 8528552, 8, 1)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = fx
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = fx
	m.StepsLeft = b - 1
	jE = Fn2905(m, k, Z, c+648, 1, 0, c+336)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if dH&64 != 0 {
		goto l
	}
	jG = *(*int32)(unsafe.Add(a, uint32(Z)))
	dI = jG - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dI
	if dI != 0 {
		goto l
	}
	if dH&128 != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn4610(m, Z)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
l:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = dJ
	fy = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = fy
	jI = *(*int32)(unsafe.Add(a, _consts[3]))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = fy
	m.StepsLeft = b - 1
	jK = Fn2894(m, k, jJ, c+584, 1, dJ, c+328)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	dK = k + 40
	bF = 8488799
	bG = 13
	dL = 0
	v = 5381
	l = dL
	aJ = dL
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = bG + aJ
	if 8 <= uint32(dM) {
		goto bx
	}
	aa = bF - aJ
	switch dM - 1 {
	case 0:
		goto by
	case 1:
		dS = v
		bL = aa
		goto ai
	case 2:
		goto bz
	case 3:
		dQ = v
		bJ = aa
		goto aj
	case 4:
		goto bA
	case 5:
		dO = v
		bH = aa
		goto ak
	case 6:
		goto bB
	default:
		bM = v
	}
bC:
	dV = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	dW = dV + (j1|bM)<<2
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if dX == -1 {
		goto bE
	}
	aT = dX + dV
	j2 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if j2 != bM|-2147483648 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if bN == 0 {
		goto m
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if j3 != bG {
		goto m
	}
	m.StepsLeft = b - 1
	j4 = Fn6131(m, bN+16, bF, bG)
	a = m.M
	b = m.StepsLeft
	if j4 == 0 {
		dY = aT
		goto al
	}
m:
	dW = aT + 12
	goto bD
bd:
	ih = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[160]))))
	ii = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[161]))))
	ij = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[162]))))
	ik = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))))
	il = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[164]))))
	im = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[165]))))
	in = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[166]))))
	io = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[167]))))
	B = 33
	dd = 8
	t = ih + (ii+(ij+(ik+(il+(im+(in+(io+t*B)*B)*B)*B)*B)*B)*B)*B
	j = j + dd
	aH = aH - dd
	goto bc
am:
	iv = int32(*(*int8)(unsafe.Add(a, uint32(dk))))
	bz = iv + dj*33
	goto bi
ab:
	iu = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	dj = iu + di*33
	dk = by + 1
	goto am
an:
	it = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	di = it + dh*33
	by = bx + 1
	goto ab
ac:
	is = int32(*(*int8)(unsafe.Add(a, uint32(bw))))
	dh = is + dg*33
	bx = bw + 1
	goto an
ao:
	ir = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	dg = ir + df*33
	bw = bv + 1
	goto ac
ad:
	iq = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	df = iq + de*33
	bv = bu + 1
	goto ao
bh:
	ip = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[167]))))
	de = ip + t*33
	bu = bs - aH + 1
	goto ad
be:
	dj = t
	dk = S
	goto am
bf:
	dh = t
	bx = S
	goto an
bg:
	df = t
	bv = S
	goto ao
ae:
	goto bl
bk:
	do = 0
	goto ae
bm:
	dt = 6
	goto bn
bo:
	du = 6
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn6156(m, U)
	a = m.M
	b = m.StepsLeft
	goto g
br:
	m.StepsLeft = b - 1
	Fn6156(m, V)
	a = m.M
	b = m.StepsLeft
	goto h
bs:
	m.StepsLeft = b - 1
	Fn6156(m, W)
	a = m.M
	b = m.StepsLeft
	goto i
bt:
	m.StepsLeft = b - 1
	Fn6156(m, X)
	a = m.M
	b = m.StepsLeft
	goto j
bu:
	m.StepsLeft = b - 1
	Fn6156(m, Y)
	a = m.M
	b = m.StepsLeft
	goto k
bv:
	m.StepsLeft = b - 1
	Fn6156(m, Z)
	a = m.M
	b = m.StepsLeft
	goto l
bF:
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	j5 = *(*int32)(unsafe.Add(a, _consts[3]))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+312))
	d0 = 2
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	d1 = 0
	m.StepsLeft = b - 1
	ab = Fn157(m, dZ+32, j6, d0, base.B2i32(j7 != d0), d1, d1)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[3]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+348))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = d3
	j9 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if j9&64 != 0 {
		goto bG
	}
	d4 = 262
bH:
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = d4
	ka = *(*int32)(unsafe.Add(a, uint32(d2)+316))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = ka
	m.StepsLeft = b - 1
	F = Fn4614(m, 40)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(F))) = 644245094401
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+35)) = uint8(d5)
	oD = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = oD
	oE = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = oE
	kc = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(F)+31)) = kc
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = 262
	kd = *(*int32)(unsafe.Add(a, _consts[3]))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+108))
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = ke
	*(*int32)(unsafe.Add(a, uint32(k)+248)) = 2988
	*(*int32)(unsafe.Add(a, _consts[171])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+236)) = 11255464
	kf = *(*int32)(unsafe.Add(a, _consts[127]))
	d6 = c + 728
	base.MemoryFill(m, d6, d5, int32(328))
	kg = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	kh = m.T0[kg].(func(*base.Module, int32, int32, int32) int32)(m, 8416090, 15, 1)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10381984
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = kh
	m.StepsLeft = b - 1
	f = Fn2884(m, d6, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = kf
	m.StepsLeft = b - 1
	Fn2886(m, f, 1, c+320)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 16
	kl = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ac = m.T0[kl].(func(*base.Module, int32, int32, int32) int32)(m, 8521973, 20, 1)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	fz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = fz
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = fz
	m.StepsLeft = b - 1
	kn = Fn2905(m, f, ac, c+1056, 1, 0, c+312)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if d7&64 != 0 {
		goto n
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ac)))
	d8 = kp - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d8
	if d8 != 0 {
		goto n
	}
	if d7&128 != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn4610(m, ac)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 64
	kr = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ad = m.T0[kr].(func(*base.Module, int32, int32, int32) int32)(m, 8521952, 20, 1)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	fA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = fA
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = fA
	m.StepsLeft = b - 1
	kt = Fn2905(m, f, ad, c+712, 1, 0, c+304)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if d9&64 != 0 {
		goto o
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ad)))
	ea = kv - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ea
	if ea != 0 {
		goto o
	}
	if d9&128 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn4610(m, ad)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 32
	kx = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ae = m.T0[kx].(func(*base.Module, int32, int32, int32) int32)(m, 8528552, 8, 1)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	fB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = fB
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = fB
	m.StepsLeft = b - 1
	kz = Fn2905(m, f, ae, c+696, 1, 0, c+296)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if eb&64 != 0 {
		goto p
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ae)))
	ec = kB - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ec
	if ec != 0 {
		goto p
	}
	if eb&128 != 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn4610(m, ae)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 65536
	kD = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	af = m.T0[kD].(func(*base.Module, int32, int32, int32) int32)(m, 8519615, 11, 1)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	fC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = fC
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = fC
	m.StepsLeft = b - 1
	kF = Fn2905(m, f, af, c+680, 1, 0, c+288)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ed&64 != 0 {
		goto q
	}
	kH = *(*int32)(unsafe.Add(a, uint32(af)))
	ee = kH - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ee
	if ee != 0 {
		goto q
	}
	if ed&128 != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn4610(m, af)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 8
	kJ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ag = m.T0[kJ].(func(*base.Module, int32, int32, int32) int32)(m, 8530772, 32, 1)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	fD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = fD
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = fD
	m.StepsLeft = b - 1
	kL = Fn2905(m, f, ag, c+664, 1, 0, c+280)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ef&64 != 0 {
		goto r
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ag)))
	eg = kN - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eg
	if eg != 0 {
		goto r
	}
	if ef&128 != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn4610(m, ag)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 16
	kP = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ah = m.T0[kP].(func(*base.Module, int32, int32, int32) int32)(m, 8524018, 15, 1)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	fE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = fE
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = fE
	m.StepsLeft = b - 1
	kR = Fn2905(m, f, ah, c+648, 1, 0, c+272)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if eh&64 != 0 {
		goto s
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ah)))
	ei = kT - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ei
	if ei != 0 {
		goto s
	}
	if eh&128 != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn4610(m, ah)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
s:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = ej
	fF = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = fF
	kV = *(*int32)(unsafe.Add(a, _consts[3]))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = fF
	m.StepsLeft = b - 1
	kX = Fn2894(m, f, kW, c+584, 1, ej, c+264)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(f)+236)) = 11255464
	aU = c + 728
	base.MemoryFill(m, aU, int32(0), int32(328))
	kZ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	k0 = m.T0[kZ].(func(*base.Module, int32, int32, int32) int32)(m, 8409788, 16, 1)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10384656
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = k0
	m.StepsLeft = b - 1
	bO = Fn2884(m, aU, f, 0)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bO)+236)) = 11255464
	k3 = *(*int32)(unsafe.Add(a, _consts[127]))
	base.MemoryFill(m, aU, int32(0), int32(328))
	k4 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	k5 = m.T0[k4].(func(*base.Module, int32, int32, int32) int32)(m, 8389456, 18, 1)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10384752
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = k5
	m.StepsLeft = b - 1
	d = Fn2884(m, aU, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = k3
	m.StepsLeft = b - 1
	Fn2886(m, d, 1, c+256)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 16
	k9 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ai = m.T0[k9].(func(*base.Module, int32, int32, int32) int32)(m, 8533779, 9, 1)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	fG = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = fG
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = fG
	m.StepsLeft = b - 1
	lb = Fn2905(m, d, ai, c+1056, 1, 0, c+248)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if ek&64 != 0 {
		goto t
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ai)))
	el = ld - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = el
	if el != 0 {
		goto t
	}
	if ek&128 != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn4610(m, ai)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 128
	lf = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aj = m.T0[lf].(func(*base.Module, int32, int32, int32) int32)(m, 8519615, 11, 1)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	fH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = fH
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = fH
	m.StepsLeft = b - 1
	lh = Fn2905(m, d, aj, c+712, 1, 0, c+240)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if em&64 != 0 {
		goto u
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aj)))
	en = lj - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = en
	if en != 0 {
		goto u
	}
	if em&128 != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn4610(m, aj)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 4
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = eo
	ll = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ak = m.T0[ll].(func(*base.Module, int32, int32, int32) int32)(m, 8533890, 9, eo)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	fI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = fI
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = fI
	m.StepsLeft = b - 1
	ln = Fn2905(m, d, ak, c+696, 1, 0, c+232)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if ep&64 != 0 {
		goto v
	}
	lp = *(*int32)(unsafe.Add(a, uint32(ak)))
	eq = lp - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq != 0 {
		goto v
	}
	if ep&128 != 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn4610(m, ak)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 2
	lr = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	al = m.T0[lr].(func(*base.Module, int32, int32, int32) int32)(m, 8533062, 12, 1)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	fJ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = fJ
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = fJ
	m.StepsLeft = b - 1
	lt = Fn2905(m, d, al, c+680, 1, 0, c+224)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if er&64 != 0 {
		goto w
	}
	lv = *(*int32)(unsafe.Add(a, uint32(al)))
	es = lv - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = es
	if es != 0 {
		goto w
	}
	if er&128 != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn4610(m, al)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
w:
	et = 4
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = et
	lx = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	am = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, 8531111, 10, 1)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	fK = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = fK
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = fK
	m.StepsLeft = b - 1
	lz = Fn2905(m, d, am, c+664, 1, 0, c+216)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if eu&64 != 0 {
		goto x
	}
	lB = *(*int32)(unsafe.Add(a, uint32(am)))
	ev = lB - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = ev
	if ev != 0 {
		goto x
	}
	if eu&128 != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn4610(m, am)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 64
	lD = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	an = m.T0[lD].(func(*base.Module, int32, int32, int32) int32)(m, 8521994, 11, 1)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	fL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = fL
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = fL
	m.StepsLeft = b - 1
	lF = Fn2905(m, d, an, c+648, 1, 0, c+208)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ew&64 != 0 {
		goto y
	}
	lH = *(*int32)(unsafe.Add(a, uint32(an)))
	ex = lH - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ex
	if ex != 0 {
		goto y
	}
	if ew&128 != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn4610(m, an)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 2048
	lJ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ao = m.T0[lJ].(func(*base.Module, int32, int32, int32) int32)(m, 8521641, 16, 1)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	fM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = fM
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = fM
	m.StepsLeft = b - 1
	lL = Fn2905(m, d, ao, c+584, 1, 0, c+200)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ey&64 != 0 {
		goto z
	}
	lN = *(*int32)(unsafe.Add(a, uint32(ao)))
	ez = lN - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ez
	if ez != 0 {
		goto z
	}
	if ey&128 != 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn4610(m, ao)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 4096
	lP = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ap = m.T0[lP].(func(*base.Module, int32, int32, int32) int32)(m, 8521610, 14, 1)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	fN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = fN
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = fN
	m.StepsLeft = b - 1
	lR = Fn2905(m, d, ap, c+560, 1, 0, c+192)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if eA&64 != 0 {
		goto A
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ap)))
	eB = lT - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eB
	if eB != 0 {
		goto A
	}
	if eA&128 != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn4610(m, ap)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 512
	lV = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aq = m.T0[lV].(func(*base.Module, int32, int32, int32) int32)(m, 8528242, 10, 1)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	fO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = fO
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = fO
	m.StepsLeft = b - 1
	lX = Fn2905(m, d, aq, c+536, 1, 0, c+184)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if eC&64 != 0 {
		goto B
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	eD = lZ - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD
	if eD != 0 {
		goto B
	}
	if eC&128 != 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	Fn4610(m, aq)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 32
	l3 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ar = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, 8528552, 8, 1)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	fP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = fP
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = fP
	m.StepsLeft = b - 1
	l5 = Fn2905(m, d, ar, c+512, 1, 0, c+176)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if eE&64 != 0 {
		goto C
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	eF = l7 - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto C
	}
	if eE&128 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn4610(m, ar)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
C:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = eG
	fQ = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = fQ
	l9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = fQ
	m.StepsLeft = b - 1
	mb = Fn2894(m, d, ma, c+488, 1, eG, c+168)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	fR = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = fR
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = eH
	md = *(*int32)(unsafe.Add(a, _consts[3]))
	me = *(*int32)(unsafe.Add(a, uint32(md)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = fR
	m.StepsLeft = b - 1
	mf = Fn2894(m, d, me, c+464, 1, eH, c+160)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	eI = d + 40
	bP = 8488799
	bQ = 13
	eJ = 0
	w = 5381
	n = eJ
	aK = eJ
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = bQ + aK
	if 8 <= uint32(eK) {
		goto bZ
	}
	as = bP - aK
	switch eK - 1 {
	case 0:
		goto b0
	case 1:
		eQ = w
		bV = as
		goto ap
	case 2:
		goto b1
	case 3:
		eO = w
		bT = as
		goto aq
	case 4:
		goto b2
	case 5:
		eM = w
		bR = as
		goto ar
	case 6:
		goto b3
	default:
		bW = w
	}
b4:
	eT = *(*int32)(unsafe.Add(a, uint32(eI)+16))
	mw = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	eU = eT + (mw|bW)<<2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV == -1 {
		goto b6
	}
	aV = eV + eT
	mx = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if mx != bW|-2147483648 {
		goto D
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if bX == 0 {
		goto D
	}
	my = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if my != bQ {
		goto D
	}
	m.StepsLeft = b - 1
	mz = Fn6131(m, bX+16, bP, bQ)
	a = m.M
	b = m.StepsLeft
	if mz == 0 {
		eW = aV
		goto as
	}
D:
	eU = aV + 12
	goto b5
bx:
	jM = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[174]))))
	jN = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[175]))))
	jO = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[176]))))
	jP = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[177]))))
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[178]))))
	jR = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[179]))))
	jS = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[180]))))
	jT = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[181]))))
	C = 33
	dN = 8
	v = jM + (jN+(jO+(jP+(jQ+(jR+(jS+(jT+v*C)*C)*C)*C)*C)*C)*C)*C
	l = l + dN
	aJ = aJ - dN
	goto bw
at:
	j0 = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	bM = j0 + dT*33
	goto bC
ai:
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	dT = jZ + dS*33
	dU = bL + 1
	goto at
au:
	jY = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	dS = jY + dR*33
	bL = bK + 1
	goto ai
aj:
	jX = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	dR = jX + dQ*33
	bK = bJ + 1
	goto au
av:
	jW = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	dQ = jW + dP*33
	bJ = bI + 1
	goto aj
ak:
	jV = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	dP = jV + dO*33
	bI = bH + 1
	goto av
bB:
	jU = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[181]))))
	dO = jU + v*33
	bH = bF - aJ + 1
	goto ak
by:
	dT = v
	dU = aa
	goto at
bz:
	dR = v
	bK = aa
	goto au
bA:
	dP = v
	bI = aa
	goto av
al:
	goto bF
bE:
	dY = 0
	goto al
bG:
	d4 = 6
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn6156(m, ac)
	a = m.M
	b = m.StepsLeft
	goto n
bJ:
	m.StepsLeft = b - 1
	Fn6156(m, ad)
	a = m.M
	b = m.StepsLeft
	goto o
bK:
	m.StepsLeft = b - 1
	Fn6156(m, ae)
	a = m.M
	b = m.StepsLeft
	goto p
bL:
	m.StepsLeft = b - 1
	Fn6156(m, af)
	a = m.M
	b = m.StepsLeft
	goto q
bM:
	m.StepsLeft = b - 1
	Fn6156(m, ag)
	a = m.M
	b = m.StepsLeft
	goto r
bN:
	m.StepsLeft = b - 1
	Fn6156(m, ah)
	a = m.M
	b = m.StepsLeft
	goto s
bO:
	m.StepsLeft = b - 1
	Fn6156(m, ai)
	a = m.M
	b = m.StepsLeft
	goto t
bP:
	m.StepsLeft = b - 1
	Fn6156(m, aj)
	a = m.M
	b = m.StepsLeft
	goto u
bQ:
	m.StepsLeft = b - 1
	Fn6156(m, ak)
	a = m.M
	b = m.StepsLeft
	goto v
bR:
	m.StepsLeft = b - 1
	Fn6156(m, al)
	a = m.M
	b = m.StepsLeft
	goto w
bS:
	m.StepsLeft = b - 1
	Fn6156(m, am)
	a = m.M
	b = m.StepsLeft
	goto x
bT:
	m.StepsLeft = b - 1
	Fn6156(m, an)
	a = m.M
	b = m.StepsLeft
	goto y
bU:
	m.StepsLeft = b - 1
	Fn6156(m, ao)
	a = m.M
	b = m.StepsLeft
	goto z
bV:
	m.StepsLeft = b - 1
	Fn6156(m, ap)
	a = m.M
	b = m.StepsLeft
	goto A
bW:
	m.StepsLeft = b - 1
	Fn6156(m, aq)
	a = m.M
	b = m.StepsLeft
	goto B
bX:
	m.StepsLeft = b - 1
	Fn6156(m, ar)
	a = m.M
	b = m.StepsLeft
	goto C
b7:
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	mA = *(*int32)(unsafe.Add(a, _consts[3]))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+312))
	eY = 2
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	eZ = 0
	m.StepsLeft = b - 1
	at = Fn157(m, eX+32, mB, eY, base.B2i32(mC != eY), eZ, eZ)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[3]))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+348))
	*(*int32)(unsafe.Add(a, uint32(at)+40)) = e1
	mE = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	if mE&64 != 0 {
		goto b8
	}
	e2 = 262
b9:
	*(*int32)(unsafe.Add(a, uint32(at)+48)) = e2
	mF = *(*int32)(unsafe.Add(a, uint32(e0)+316))
	*(*int32)(unsafe.Add(a, uint32(at)+32)) = mF
	m.StepsLeft = b - 1
	G = Fn4614(m, 40)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(G))) = 644245094401
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+35)) = uint8(e3)
	oF = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = oF
	oG = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = oG
	mH = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(G)+31)) = mH
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(at)+72)) = 262
	mI = *(*int32)(unsafe.Add(a, _consts[3]))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+108))
	*(*int32)(unsafe.Add(a, uint32(at)+56)) = mJ
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 2988
	*(*int32)(unsafe.Add(a, _consts[182])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 11255464
	mK = *(*int32)(unsafe.Add(a, _consts[127]))
	e4 = c + 728
	base.MemoryFill(m, e4, e3, int32(328))
	mL = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	mM = m.T0[mL].(func(*base.Module, int32, int32, int32) int32)(m, 8405248, 23, 1)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10386240
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = mM
	m.StepsLeft = b - 1
	x = Fn2884(m, e4, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = mK
	m.StepsLeft = b - 1
	Fn2886(m, x, 1, c+144)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = e5
	mQ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	au = m.T0[mQ].(func(*base.Module, int32, int32, int32) int32)(m, 8533890, 9, e5)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	fS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = fS
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = fS
	m.StepsLeft = b - 1
	mS = Fn2905(m, x, au, c+1056, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if e6&64 != 0 {
		goto E
	}
	mU = *(*int32)(unsafe.Add(a, uint32(au)))
	e7 = mU - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = e7
	if e7 != 0 {
		goto E
	}
	if e6&128 != 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	Fn4610(m, au)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 2
	mW = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	av = m.T0[mW].(func(*base.Module, int32, int32, int32) int32)(m, 8533062, 12, 1)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	fT = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = fT
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = fT
	m.StepsLeft = b - 1
	mY = Fn2905(m, x, av, c+712, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if e8&64 != 0 {
		goto F
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(av)))
	e9 = m0 - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = e9
	if e9 != 0 {
		goto F
	}
	if e8&128 != 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	Fn4610(m, av)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
F:
	fa = 4
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = fa
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = fa
	m2 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aw = m.T0[m2].(func(*base.Module, int32, int32, int32) int32)(m, 8531111, 10, 1)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	fU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fU
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = fU
	m.StepsLeft = b - 1
	m4 = Fn2905(m, x, aw, c+696, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if fb&64 != 0 {
		goto G
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	fc = m6 - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fc
	if fc != 0 {
		goto G
	}
	if fb&128 != 0 {
		goto cc
	}
	m.StepsLeft = b - 1
	Fn4610(m, aw)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 32
	m8 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ax = m.T0[m8].(func(*base.Module, int32, int32, int32) int32)(m, 8528552, 8, 1)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	fV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fV
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = fV
	m.StepsLeft = b - 1
	na = Fn2905(m, x, ax, c+680, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if fd&64 != 0 {
		goto H
	}
	nc = *(*int32)(unsafe.Add(a, uint32(ax)))
	fe = nc - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	if fe != 0 {
		goto H
	}
	if fd&128 != 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	Fn4610(m, ax)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
H:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = ff
	fW = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = fW
	ne = *(*int32)(unsafe.Add(a, _consts[3]))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fW
	m.StepsLeft = b - 1
	ng = Fn2894(m, x, nf, c+664, 1, ff, c+104)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	fX = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = fX
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = fg
	ni = *(*int32)(unsafe.Add(a, _consts[3]))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fX
	m.StepsLeft = b - 1
	nk = Fn2894(m, x, nj, c+648, 1, fg, c+96)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = x
	*(*int32)(unsafe.Add(a, uint32(x)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(x)+236)) = 11255464
	nm = *(*int32)(unsafe.Add(a, _consts[127]))
	E = c + 728
	base.MemoryFill(m, E, int32(0), int32(328))
	nn = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	no = m.T0[nn].(func(*base.Module, int32, int32, int32) int32)(m, 8455596, 19, 1)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10386800
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = no
	m.StepsLeft = b - 1
	aL = Fn2884(m, E, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = nm
	m.StepsLeft = b - 1
	Fn2886(m, aL, 1, c+80)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	fY = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fY
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = fh
	ns = *(*int32)(unsafe.Add(a, _consts[3]))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fY
	bY = c + 1056
	m.StepsLeft = b - 1
	nu = Fn2894(m, aL, nt, bY, 1, fh, c+72)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aL)+236)) = 11255464
	nw = *(*int32)(unsafe.Add(a, _consts[127]))
	base.MemoryFill(m, E, int32(0), int32(328))
	nx = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ny = m.T0[nx].(func(*base.Module, int32, int32, int32) int32)(m, 8455616, 23, 1)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10387280
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = ny
	m.StepsLeft = b - 1
	aM = Fn2884(m, E, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nw
	m.StepsLeft = b - 1
	Fn2886(m, aM, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	fZ = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fZ
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = fi
	nC = *(*int32)(unsafe.Add(a, _consts[3]))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fZ
	m.StepsLeft = b - 1
	nE = Fn2894(m, aM, nD, bY, 1, fi, c+56)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aM)+236)) = 11255464
	base.MemoryFill(m, E, int32(0), int32(328))
	nG = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	nH = m.T0[nG].(func(*base.Module, int32, int32, int32) int32)(m, 8494520, 19, 1)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10387536
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = nH
	m.StepsLeft = b - 1
	bZ = Fn2884(m, E, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bZ)+236)) = 11255464
	nK = *(*int32)(unsafe.Add(a, _consts[127]))
	base.MemoryFill(m, E, int32(0), int32(328))
	nL = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	nM = m.T0[nL].(func(*base.Module, int32, int32, int32) int32)(m, 8480281, 19, 1)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10387744
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = nM
	m.StepsLeft = b - 1
	ay = Fn2884(m, E, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nK
	m.StepsLeft = b - 1
	Fn2886(m, ay, 1, c+48)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 2
	nQ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	az = m.T0[nQ].(func(*base.Module, int32, int32, int32) int32)(m, 8530278, 13, 1)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	f0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f0
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = f0
	m.StepsLeft = b - 1
	nS = Fn2905(m, ay, az, bY, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if fj&64 != 0 {
		goto I
	}
	nU = *(*int32)(unsafe.Add(a, uint32(az)))
	fk = nU - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = fk
	if fk != 0 {
		goto I
	}
	if fj&128 != 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	Fn4610(m, az)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
I:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = fl
	f1 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = f1
	nW = *(*int32)(unsafe.Add(a, _consts[3]))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f1
	m.StepsLeft = b - 1
	nY = Fn2894(m, ay, nX, c+712, 1, fl, c+32)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(ay)+236)) = 11255464
	n0 = *(*int32)(unsafe.Add(a, _consts[172]))
	o = c + 728
	base.MemoryFill(m, o, int32(0), int32(328))
	n1 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	n2 = m.T0[n1].(func(*base.Module, int32, int32, int32) int32)(m, 8461100, 14, 1)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388016
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = n2
	m.StepsLeft = b - 1
	b0 = Fn2884(m, o, n0, 0)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(b0)+236)) = 11255464
	n5 = *(*int32)(unsafe.Add(a, _consts[183]))
	base.MemoryFill(m, o, int32(0), int32(328))
	n6 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	n7 = m.T0[n6].(func(*base.Module, int32, int32, int32) int32)(m, 8482107, 22, 1)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388304
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = n7
	m.StepsLeft = b - 1
	aW = Fn2884(m, o, n5, 0)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aW)+236)) = 11255464
	base.MemoryFill(m, o, int32(0), int32(328))
	oa = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ob = m.T0[oa].(func(*base.Module, int32, int32, int32) int32)(m, 8482157, 24, 1)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388448
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = ob
	m.StepsLeft = b - 1
	b1 = Fn2884(m, o, aW, 0)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = b1
	*(*int32)(unsafe.Add(a, uint32(b1)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(b1)+236)) = 11255464
	base.MemoryFill(m, o, int32(0), int32(328))
	oe = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	of = m.T0[oe].(func(*base.Module, int32, int32, int32) int32)(m, 8444659, 15, 1)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388560
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = of
	m.StepsLeft = b - 1
	b2 = Fn2884(m, o, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(b2)+236)) = 11255464
	oi = *(*int32)(unsafe.Add(a, _consts[127]))
	base.MemoryFill(m, o, int32(0), int32(328))
	oj = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ok = m.T0[oj].(func(*base.Module, int32, int32, int32) int32)(m, 8405287, 18, 1)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388864
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = ok
	m.StepsLeft = b - 1
	aN = Fn2884(m, o, 0, 536879104)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = oi
	m.StepsLeft = b - 1
	Fn2886(m, aN, 1, c+16)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	f2 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = f2
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = fm
	oo = *(*int32)(unsafe.Add(a, _consts[3]))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f2
	fn = c + 1056
	m.StepsLeft = b - 1
	oq = Fn2894(m, aN, op, fn, 1, fm, c+8)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[192])) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aN)+236)) = 11255464
	m.StepsLeft = b - 1
	b3 = Fn301(m, 8484344, 6)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(aA))) = 644245094401
	ou = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+19)) = uint8(ou)
	ov = int32(*(*uint16)(unsafe.Add(a, _consts[193])))
	*(*uint16)(unsafe.Add(a, uint32(aA)+16)) = uint16(ov)
	ow = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	*(*uint8)(unsafe.Add(a, uint32(aA)+18)) = uint8(ow)
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = aA
	m.StepsLeft = b - 1
	Fn302(m, b3, 8408171, o)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(aB))) = 644245094401
	oz = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+19)) = uint8(oz)
	oA = int32(*(*uint16)(unsafe.Add(a, _consts[195])))
	*(*uint16)(unsafe.Add(a, uint32(aB)+16)) = uint16(oA)
	oB = int32(*(*uint8)(unsafe.Add(a, _consts[196])))
	*(*uint8)(unsafe.Add(a, uint32(aB)+18)) = uint8(oB)
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = aB
	m.StepsLeft = b - 1
	Fn302(m, b3, 8408148, fn)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = b3
	fo = 0
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(fo)
	m.G0 = c + 1072
	m.StepsLeft = b
	return fo
bZ:
	mh = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[174]))))
	mi = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[175]))))
	mj = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[176]))))
	mk = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[177]))))
	ml = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[178]))))
	mm = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[179]))))
	mn = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[180]))))
	mo = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[181]))))
	D = 33
	eL = 8
	w = mh + (mi+(mj+(mk+(ml+(mm+(mn+(mo+w*D)*D)*D)*D)*D)*D)*D)*D
	n = n + eL
	aK = aK - eL
	goto bY
aw:
	mv = int32(*(*int8)(unsafe.Add(a, uint32(eS))))
	bW = mv + eR*33
	goto b4
ap:
	mu = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	eR = mu + eQ*33
	eS = bV + 1
	goto aw
ax:
	mt = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	eQ = mt + eP*33
	bV = bU + 1
	goto ap
aq:
	ms = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	eP = ms + eO*33
	bU = bT + 1
	goto ax
ay:
	mr = int32(*(*int8)(unsafe.Add(a, uint32(bS))))
	eO = mr + eN*33
	bT = bS + 1
	goto aq
ar:
	mq = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	eN = mq + eM*33
	bS = bR + 1
	goto ay
b3:
	mp = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[181]))))
	eM = mp + w*33
	bR = bP - aK + 1
	goto ar
b0:
	eR = w
	eS = as
	goto aw
b1:
	eP = w
	bU = as
	goto ax
b2:
	eN = w
	bS = as
	goto ay
as:
	goto b7
b6:
	eW = 0
	goto as
b8:
	e2 = 6
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn6156(m, au)
	a = m.M
	b = m.StepsLeft
	goto E
cb:
	m.StepsLeft = b - 1
	Fn6156(m, av)
	a = m.M
	b = m.StepsLeft
	goto F
cc:
	m.StepsLeft = b - 1
	Fn6156(m, aw)
	a = m.M
	b = m.StepsLeft
	goto G
cd:
	m.StepsLeft = b - 1
	Fn6156(m, ax)
	a = m.M
	b = m.StepsLeft
	goto H
ce:
	m.StepsLeft = b - 1
	Fn6156(m, az)
	a = m.M
	b = m.StepsLeft
	goto I
}
func Fn5963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn5964(m, l3+16, f4, l2)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f5 == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn5964(m, l3+32, f5, l2)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if f6 == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn5964(m, l3+48, f6, l2)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if f7 == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn5964(m, l3 - -64, f7, l2)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if f8 == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn5964(m, l3+80, f8, l2)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if f9 == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn5964(m, l3+96, f9, l2)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if ga == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn5964(m, l3+112, ga, l2)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gb == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn5964(m, l3+128, gb, l2)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gc == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn5964(m, l3+144, gc, l2)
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
	*(*int32)(unsafe.Add(a, _consts[199])) = 61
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
	Fn6109(m, c+496, kZ, l0)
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
	Fn6109(m, c+496, k1, l0)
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
	Fn6109(m, c+496, k3, l0)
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
	Fn6109(m, c+496, k5, l0)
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
	aX = 8395061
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
	Fn6168(m, c+240, lF, lE, 0, 4612530443357519872)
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
	Fn6160(m, c+96, I, z, bW, bV)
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
	Fn6160(m, bD, pS, pT, bW, bV^int64(-9223372036854775807-1))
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
	om = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[200]))))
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
	Fn6160(m, bI, cM, a2, p0, p1^int64(-9223372036854775807-1))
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
	Fn6168(m, c, p4, p5, v, 4612530443357519872)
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
	Fn6109(m, c+7872, kP, l0)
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
	Fn6109(m, c+7872, kR, l0)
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
	Fn6109(m, c+7872, kT, l0)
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
	Fn6109(m, c+7872, kV, l0)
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
	Fn6109(m, c+7872, j2, l0)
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
	Fn6109(m, 8558067, 1, l0)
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
	Fn5965(m, l0, 48, eA+j0, j0, 0)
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
	Fn6109(m, ef, F-ef, l0)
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
	aX = 8395061
	goto f
g:
	*(*int32)(unsafe.Add(a, _consts[199])) = 28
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b2*58+gr)+uint32(_consts[201]))))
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
	Fn6109(m, h, bY, l0)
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
	Fn5964(m, c+416, aG, l2)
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
	he = 8395072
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
	Fn6160(m, c+336, ll, lm, ll, lm)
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
	Fn6160(m, bk, cI, bU, pq, pr^int64(-9223372036854775807-1))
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
	Fn6168(m, c+272, pu, pv, u, 4619810130798575616)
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
	Fn6109(m, c+7872, jt, l0)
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
	Fn6109(m, c+7872, jv, l0)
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
	Fn6109(m, 8558067, 1, l0)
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
	Fn5965(m, l0, 48, cw+jS, jS, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = b - 1
	Fn5965(m, l0, 32, d, at, g^8192)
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
	Fn5965(m, l0, 32, d, L, g)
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
	Fn5965(m, l0, 32, d, gY, g)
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
	gW = Fn6130(m, aH, 0, df)
	a = m.M
	b = m.StepsLeft
	if gW != 0 {
		goto fz
	}
	b8 = df
fA:
	dg = b8 + aH
	dh = 0
	gX = 8395061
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
	gU = 8560737
fC:
	aH = gU
	goto an
c1:
	gO = *(*int32)(unsafe.Add(a, _consts[199]))
	gP = *(*int32)(unsafe.Add(a, _consts[202]))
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
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(gS<<1)+uint32(_consts[203]))))
	mx = *(*int32)(unsafe.Add(a, uint32(gR)+20))
	m.StepsLeft = b - 1
	my = Fn6051(m, mw+10414028, mx)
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
	gH = 8395061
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
	gD = 8395061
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
	gA = 8395061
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
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fc)&15)+uint32(_consts[200]))))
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
	ac = int32(uint32(c8)>>4) + 8395061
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
	ba = 8395061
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
	ba = 8395061
	goto v
fO:
	a9 = 1
	aZ = cD
	ba = 8395062
	goto v
fP:
	gH = 8395063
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
	gQ = 28034768
	*(*int32)(unsafe.Add(a, _consts[202])) = gQ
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
	g0 = *(*int32)(unsafe.Add(a, _consts[202]))
	if g0 != 0 {
		goto ga
	}
	g1 = 28034768
	*(*int32)(unsafe.Add(a, _consts[202])) = g1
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
	*(*int32)(unsafe.Add(a, _consts[199])) = 25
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
	g7 = *(*int32)(unsafe.Add(a, _consts[202]))
	if g7 != 0 {
		goto gi
	}
	g8 = 28034768
	*(*int32)(unsafe.Add(a, _consts[202])) = g8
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
	*(*int32)(unsafe.Add(a, _consts[199])) = 25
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
	Fn6109(m, s, dr, l0)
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
	aK = 8395071
	o = cF ^ int64(-9223372036854775807-1)
	ca = 0
	goto ab
du:
	ae = 1
	aK = 8395074
	o = cF
	ca = 0
	goto ab
dv:
	he = 8395077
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
	Fn6109(m, c+7872, hn, l0)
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
	Fn6109(m, aK, ae, l0)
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
	Fn6109(m, c+7872, hu, l0)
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
	Fn6109(m, c+7872, 256, l0)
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
	hq = 8527406
gT:
	if hp != 0 {
		goto gU
	}
	hr = 8530353
gV:
	if hk|hl != 0 {
		goto gW
	}
	hs = hr
gX:
	m.StepsLeft = b - 1
	Fn6109(m, hs, 3, l0)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto gG
gS:
	hq = 8460668
	goto gT
gU:
	hr = 8475189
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
	Fn6109(m, c+7872, 256, l0)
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
	ng = Fn6161(m, t, o, lk, lk)
	a = m.M
	b = m.StepsLeft
	if ng != 0 {
		m.StepsLeft = b - 1
		Fn6168(m, af, t, o, 0, 4645181540655955968)
		a = m.M
		b = m.StepsLeft
		pi = *(*int64)(unsafe.Add(a, uint32(af)))
		pj = *(*int64)(unsafe.Add(a, uint32(af)+8))
		m.StepsLeft = b - 1
		Fn6072(m, af+16, pi, pj, bf)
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
	Fn6168(m, c+320, I, z, 0, 4619285842798575616)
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
	Fn6171(m, bj, base.I64_extend_i32_u(aw), 0, 112-(hO^31))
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
	Fn6160(m, c+256, W, J, lB, fn)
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
	Fn6109(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto h3
eT:
	m.StepsLeft = b - 1
	Fn6109(m, aK, ae, l0)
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
	Fn6109(m, c+7872, 256, l0)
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
	Fn6109(m, aR, aq-aR, l0)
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
	Fn6109(m, et, jQ, l0)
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
	Fn6109(m, aS, 1, l0)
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
	Fn6109(m, aT, jY, l0)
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
	Fn6109(m, c+7872, 256, l0)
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
	Fn6168(m, c+224, lJ, lI, ao, ap)
	a = m.M
	b = m.StepsLeft
	py = *(*int64)(unsafe.Add(a, uint32(c)+224))
	pz = *(*int64)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	Fn6168(m, c+208, py, pz, ao, ap)
	a = m.M
	b = m.StepsLeft
	pA = *(*int64)(unsafe.Add(a, uint32(c)+208))
	pB = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn6168(m, c+192, pA, pB, ao, ap)
	a = m.M
	b = m.StepsLeft
	pC = *(*int64)(unsafe.Add(a, uint32(c)+192))
	pD = *(*int64)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	Fn6168(m, c+176, pC, pD, ao, ap)
	a = m.M
	b = m.StepsLeft
	pE = *(*int64)(unsafe.Add(a, uint32(c)+176))
	pF = *(*int64)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn6168(m, c+160, pE, pF, ao, ap)
	a = m.M
	b = m.StepsLeft
	pG = *(*int64)(unsafe.Add(a, uint32(c)+160))
	pH = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn6168(m, c+144, pG, pH, ao, ap)
	a = m.M
	b = m.StepsLeft
	pI = *(*int64)(unsafe.Add(a, uint32(c)+144))
	pJ = *(*int64)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn6168(m, c+128, pI, pJ, ao, ap)
	a = m.M
	b = m.StepsLeft
	pK = *(*int64)(unsafe.Add(a, uint32(c)+128))
	pL = *(*int64)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn6168(m, c+112, pK, pL, ao, ap)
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
	Fn6160(m, bC, I, z^lM, bW, bV^lM)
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
	Fn6160(m, c+48, bW, bV, pO, pP)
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
	Fn6171(m, bH, base.I64_extend_i32_u(kw), lO, kx+81)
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
	Fn6109(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	goto iy
bY:
	m.StepsLeft = b - 1
	Fn6109(m, j5, ko, l0)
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
	Fn6109(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto iB
b6:
	m.StepsLeft = b - 1
	Fn6109(m, c+448, bL, l0)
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
	Fn6109(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto iE
ce:
	m.StepsLeft = b - 1
	Fn6109(m, eH, kK, l0)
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
	Fn6109(m, c+7872, 256, l0)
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
	Fn6109(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	goto iK
aU:
	m.StepsLeft = b - 1
	Fn6109(m, aX, aj, l0)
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
	Fn6109(m, c+496, 256, l0)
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
	Fn6109(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto iQ
a8:
	m.StepsLeft = b - 1
	Fn6109(m, aA, bP, l0)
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
	Fn6109(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto aw
	goto aw
}
