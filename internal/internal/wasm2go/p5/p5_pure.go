//go:build !arm64 && !amd64

package p5

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	"unsafe"
)

func Fn1437(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i0, pf, pg, ph, pi, pj, pk, pl, pm, i1, pn, po, pp, pq, pr, ps int64
	var pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI int64
	var pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY int64
	var pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8 int64
	var p9, bo, i2, i3, bA, aQ, eQ, bR, bp, dD, bS, gc, i4, i5, i6, dE int32
	var cr, gd, ge, qa, i7, gf, gg, i8, i9, dF, dG, dH, eR, eS, ja, o int32
	var d, qb, qc, l, a0, c, gh, gi, gj, jb, jc, jd, gk, je, jf, n int32
	var an, aJ, gl, r, dI, ao, bT, jg, jh, ji, jj, jk, jl, jm, jn, cs int32
	var a8, jo, jp, gm, gn, jq, qd, gp, eT, bi, gq, gr, gs, qe, jr, dJ int32
	var eU, eV, gt, ct, aK, js, aE, cu, a9, jt, qf, aR, ju, jv, jw, eW int32
	var qg, jx, eX, gu, eY, qh, gv, jy, qi, qj, gw, dK, jz, qk, ql, qm int32
	var qn, qo, jA, gx, Y, ap, aL, dL, eZ, e0, gy, cv, aM, jB, aF, cw int32
	var ba, jC, qp, aS, jD, e1, qq, jE, e2, gz, e3, qr, gA, jF, qs, qt int32
	var gB, dM, jG, qu, qv, qw, bB, cx, gC, qx, jH, jI, jJ, jK, dN, bC int32
	var bq, gD, dO, qy, jL, bU, gE, cy, bV, jM, gF, bW, cz, gG, jN, qz int32
	var jO, gH, jP, jQ, jR, gI, dP, gJ, jS, jT, jU, jV, jW, jX, qA, jY int32
	var jZ, j0, br, dQ, qB, qC, j1, qD, qE, qF, qG, qH, j2, bX, j3, qI int32
	var j4, dR, j5, dS, qJ, j6, j7, j8, qK, qL, gK, gL, qM, gM, j9, ka int32
	var qN, qO, kb, qP, kc, kd, qQ, qR, ke, kf, e4, kg, qS, qT, dT, gN int32
	var gO, dU, kh, qU, ki, kj, kk, gP, dV, dW, kl, km, kn, bs, ko, qV int32
	var kp, kq, kr, qW, qX, qY, qZ, q0, ks, bD, q1, kt, q2, q3, q4, au int32
	var aN, dX, e5, e6, gQ, cA, aT, ku, bb, cB, bc, kv, q5, a1, kw, kx int32
	var ky, kz, q6, q7, kA, bY, aB, a2, e7, cC, e8, kB, kC, kD, kE, dY int32
	var cD, cE, P, Q, cF, cG, cH, cI, cJ, bZ, aU, bj, b0, dZ, gR, cK int32
	var gS, gT, d0, kF, gU, cL, kG, d1, q8, q9, kH, gV, cM, e9, d2, kI int32
	var kJ, ra, fa, gW, kK, kL, rb, rc, kM, gX, aV, gY, b1, kN, rd, fb int32
	var re, kO, rf, fc, gZ, cN, kP, rg, rh, ri, rj, rk, kQ, b2, fd, g0 int32
	var rl, a3, cO, kR, cP, rm, g1, kS, rn, kT, ro, rp, d3, g2, rq, rr int32
	var rs, rt, kU, ru, kV, g3, g4, b3, rv, rw, kW, rx, ry, rz, bE, d4 int32
	var rA, rB, kX, bF, rC, kY, g5, rD, kZ, k0, g6, d5, k1, g7, bt, k2 int32
	var fe, k3, k4, k5, d6, k6, d7, g8, g9, rE, ff, ha, k7, rF, d8, fg int32
	var fh, rG, k8, fi, hb, fj, rH, hc, k9, rI, rJ, fk, bG, rK, rL, fl int32
	var hd, cQ, aq, la, av, lb, lc, H, ld, fm, he, le, lf, s, lg, lh int32
	var li, hf, lj, v, fn, t, lk, ll, lm, hg, ln, w, hh, hi, lo, lp int32
	var x, hj, hk, lq, rM, ab, lr, y, ac, u, hl, hm, ls, fo, z, hn int32
	var ho, lt, lu, rN, rO, rP, rQ, rR, lv, b4, lw, rS, lx, A, hp, hq int32
	var ly, a4, ai, rT, cR, lz, aG, B, aC, b5, fp, C, hr, hs, lA, d9 int32
	var fq, aj, R, rU, fr, lB, cS, lC, aH, aI, fs, D, ht, hu, lD, lE int32
	var E, hv, hw, lF, ft, F, hx, hy, lG, bH, a5, ak, rV, cT, lH, j int32
	var k, rW, lI, lJ, p, q, e, f, g, cU, ar, lK, rX, bu, lL, lM int32
	var lN, rY, rZ, lO, bk, ad, aw, T, U, V, lP, lQ, lR, lS, lT, ea int32
	var eb, ec, ed, cV, cW, hz, ee, fu, r0, r1, r2, r3, cX, fv, ef, hA int32
	var fw, lU, r4, eg, hB, hC, r5, b6, r6, r7, lV, r8, r9, sa, sb, sc int32
	var lW, b7, lX, sd, eh, bd, se, sf, sg, sh, si, sj, lY, cY, sk, lZ int32
	var be, sl, sm, sn, so, sp, sq, l0, cZ, sr, l1, al, l2, ss, st, su int32
	var sv, sw, sx, l3, c0, sy, l4, sz, b8, sA, sB, l5, sC, sD, sE, sF int32
	var sG, l6, b9, l7, sH, ax, ca, sI, sJ, l8, sK, sL, sM, sN, sO, l9 int32
	var cb, ma, sP, c1, sQ, sR, mb, sS, sT, sU, sV, sW, mc, bI, sX, hD int32
	var md, me, sY, sZ, hE, s0, s1, mf, hF, hG, hH, bJ, mg, hI, ae, hJ int32
	var aO, mh, ei, ej, ek, hK, hL, hM, hN, I, J, K, c2, c3, c4, c5 int32
	var c6, cc, aW, bl, cd, el, hO, c7, hP, hQ, em, mi, hR, c8, mj, en int32
	var s2, s3, mk, c9, fx, hS, eo, hT, hU, bK, ml, hV, af, hW, aP, mm int32
	var ep, eq, er, hX, hY, hZ, h0, L, N, O, da, db, dc, dd, de, bm int32
	var ce, cf, aX, es, h1, df, h2, h3, et, mn, h4, dg, mo, eu, s4, s5 int32
	var mp, dh, fy, h5, ev, di, mq, bf, mr, cg, ms, mt, mu, mv, mw, mx int32
	var my, h6, h7, fz, bg, ag, mz, ay, dj, mA, bv, s6, s7, s8, s9, ta int32
	var mB, dk, tb, fA, bw, as, S, mC, mD, mE, bn, ah, mF, az, dl, mG int32
	var bx, tc, td, te, tf, tg, mH, dm, th, mI, mJ, h8, h9, ia, fB, a6 int32
	var aA, Z, aa, mK, dn, mL, aY, ti, tj, tk, tl, tm, mM, do, tn, W int32
	var X, mN, mO, mP, fC, ib, ic, fD, to, tp, bL, fE, fF, mQ, mR, mS int32
	var mT, id, ie, ew, tq, mU, mV, mW, fG, mX, tr, ts, tt, tu, tv, mY int32
	var bM, tw, dp, fH, ex, mZ, m0, ey, fI, m1, m2, m3, m4, ig, dq, m5 int32
	var m6, m7, m8, fJ, m9, tx, ty, tz, na, tA, tB, nb, bN, tC, nc, aZ int32
	var by, ih, ez, nd, eA, ne, tD, ch, ii, nf, ij, eB, ng, nh, tE, ni int32
	var nj, nk, nl, tF, tG, fK, ik, tH, il, nm, nn, tI, tJ, bh, fL, tK int32
	var tL, no, tM, np, dr, nq, fM, nr, tN, a7, ns, am, nt, aD, nu, im int32
	var nv, in, tO, ds, nw, tP, tQ, tR, tS, tT, nx, ci, ny, tU, dt, nz int32
	var tV, tW, tX, tY, tZ, nA, cj, nB, t0, du, nC, t1, t2, t3, t4, t5 int32
	var nD, ck, nE, t6, G, cl, bz, bO, dv, dw, eC, fN, eD, nF, t7, eE int32
	var fO, io, t8, ip, bP, at, eF, dx, eG, iq, fP, ir, nG, fQ, nH, h int32
	var i, nI, nJ, nK, nL, is, nM, nN, nO, nP, nQ, t9, ua, ub, eH, nR int32
	var uc, nS, ud, nT, nU, ue, uf, ug, eI, nV, uh, nW, ui, nX, nY, nZ int32
	var uj, uk, ul, eJ, n0, um, n1, un, uo, n2, n3, up, uq, ur, eK, n4 int32
	var us, n5, ut, uu, uv, uw, ux, it, uy, uz, n6, iu, uA, uB, uC, n7 int32
	var n8, n9, uD, uE, uF, uG, iv, oa, uH, uI, iw, ob, uJ, uK, oc, uL int32
	var ix, od, uM, uN, iy, oe, uO, of, uP, iz, og, uQ, oh, uR, iA, oi int32
	var uS, uT, iB, oj, uU, ok, uV, iC, ol, uW, uX, uY, uZ, u0, u1, om int32
	var on, u2, iD, oo, u3, op, oq, u4, iE, or, u5, iF, os, u6, u7, cm int32
	var fR, bQ, fS, u8, fT, iG, fU, u9, fV, iH, fW, va, ot, fX, iI, fY int32
	var vb, ou, cn, co, eL, vc, fZ, iJ, vd, ov, ow, ox, oy, iK, oz, iL int32
	var dy, dz, f0, oA, ve, oB, oC, oD, dA, vf, vg, f1, vh, oE, oF, oG int32
	var vi, vj, oH, vk, vl, vm, oI, iM, vn, f2, oJ, eM, oK, vo, vp, vq int32
	var vr, vs, oL, cp, oM, vt, eN, oN, vu, oO, vv, iN, oP, vw, oQ, vx int32
	var iO, iP, oR, oS, vy, oT, vz, f3, vA, eO, f4, f5, vB, oU, oV, oW int32
	var oX, oY, iQ, oZ, f6, f7, o0, vC, vD, o1, vE, vF, iR, o2, o3, o4 int32
	var vG, iS, vH, o5, vI, o6, o7, o8, o9, pa, pb, pc, pd, iT, iU, iV int32
	var iW, iX, iY, vJ, eP, dB, dC, cq, f8, f9, ga, vK, pe, vL, iZ, gb int32
	var vM, vN, vO int32
	_, _, _, _, _, _, _, _, _ = qK, qN, rs, rY, sY, tF, tI, tK, vk
	i0 = 0
	p9 = m.G0
	bo = p9 - 3600
	m.G0 = bo
	*(*int64)(unsafe.Add(a, uint32(bo)+3568)) = i0
	*(*int64)(unsafe.Add(a, uint32(bo)+3560)) = i0
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bo + 16
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 128
	i2 = bo + 3360
	i3 = bo + 160
	bA = -2
	aQ = bo
	eQ = i3
	bR = i2
	bp = i2
	dD = 200
	bS = 0
	gc = i3
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(bS)
	if uint32(bp+dD-1) <= uint32(bR) {
		goto cz
	}
	dF = eQ
	dG = bR
	dH = bp
	eR = dD
	eS = gc
cA:
	if bS == 2 {
		goto cB
	}
	ja = int32(*(*int8)(unsafe.Add(a, uint32(bS)+uint32(_consts[0]))))
	if ja == -46 {
		bP = bA
		at = aQ
		eF = dF
		dx = dG
		eG = dH
		iq = eR
		fP = bS
		ir = eS
		goto aw
	}
	if bA == -2 {
		goto cC
	}
	cl = bA
	bz = aQ
	bO = dF
	dv = dG
	dw = dH
	eC = eR
	fN = bS
	eD = eS
cD:
	if cl <= 0 {
		goto cE
	}
	if cl == 256 {
		goto cF
	}
	if 273 < uint32(cl) {
		eE = cl
		fO = 2
		goto aX
	}
	t7 = int32(*(*int8)(unsafe.Add(a, uint32(cl)+uint32(_consts[1]))))
	eE = cl
	fO = t7
aX:
	io = ja + fO
	if 143 < uint32(io) {
		bP = eE
		at = bz
		eF = bO
		dx = dv
		eG = dw
		iq = eC
		fP = fN
		ir = eD
		goto aw
	}
	t8 = int32(*(*int8)(unsafe.Add(a, uint32(io)+uint32(_consts[2]))))
	if fO != t8 {
		bP = eE
		at = bz
		eF = bO
		dx = dv
		eG = dw
		iq = eC
		fP = fN
		ir = eD
		goto aw
	}
	ip = int32(*(*int8)(unsafe.Add(a, uint32(io)+uint32(_consts[3]))))
	if 0 < ip {
		goto cG
	}
	fQ = 0 - ip
	nH = eE
	h = bz
	i = bO
	nI = dv
	nJ = dw
	nK = eC
	nL = eD
cH:
	is = int32(*(*int8)(unsafe.Add(a, uint32(fQ)+uint32(_consts[4]))))
	nM = 4
	nN = i + (1-is)<<(uint(nM)%32)
	ph = *(*int64)(unsafe.Add(a, uint32(nN)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(nN)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pi
	switch fQ - nM {
	case 0:
		goto cI
	case 1:
		goto cJ
	case 2:
		goto cK
	case 3:
		goto cL
	default:
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	case 8:
		goto cP
	case 9:
		goto cQ
	case 10:
		goto cR
	case 11:
		goto cS
	case 12:
		goto cT
	case 13:
		goto cU
	case 14:
		goto cV
	case 15:
		goto cW
	case 16:
		goto cX
	case 17:
		goto cY
	case 18:
		goto cZ
	case 19:
		goto c0
	case 20:
		goto c1
	case 21:
		goto c2
	case 22:
		goto c3
	case 23:
		goto c4
	case 24:
		goto c5
	case 25:
		goto c6
	case 26:
		goto c7
	case 27:
		goto c8
	case 28:
		goto c9
	case 29:
		goto da
	case 30:
		goto db
	case 31:
		goto dc
	case 32:
		goto dd
	case 33:
		goto de
	case 34:
		goto df
	case 35:
		goto dg
	case 36:
		goto dh
	case 37:
		goto di
	case 38:
		goto dj
	case 39:
		goto dk
	case 40:
		goto dl
	case 41:
		goto dm
	case 42:
		goto dn
	case 43:
		goto do
	case 44:
		goto dp
	case 45:
		goto dq
	case 46:
		goto dr
	case 47:
		goto ds
	case 48:
		goto dt
	case 49:
		goto du
	}
d:
	iR = i - is<<4
	p7 = *(*int64)(unsafe.Add(a, uint32(h)+152))
	*(*int64)(unsafe.Add(a, uint32(iR)+24)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(h)+144))
	*(*int64)(unsafe.Add(a, uint32(iR)+16)) = p8
	o2 = nI - is
	o3 = int32(*(*int8)(unsafe.Add(a, uint32(o2))))
	o4 = int32(*(*int8)(unsafe.Add(a, uint32(fQ)+uint32(_consts[5]))))
	vG = int32(*(*int8)(unsafe.Add(a, uint32(o4)+uint32(_consts[6]))))
	iS = o3 + vG
	if 143 < uint32(iS) {
		goto aY
	}
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+uint32(_consts[2]))))
	if vH != o3&255 {
		goto aY
	}
	o5 = iS + 9383872
dv:
	vI = int32(*(*int8)(unsafe.Add(a, uint32(o5))))
	o6 = nH
	o7 = h
	o8 = o2
	o9 = nJ
	pa = nK
	pb = vI
	pc = nL
	pd = iR + 16
dw:
	bA = o6
	aQ = o7
	eQ = pd
	bR = o8 + 1
	bp = o9
	dD = pa
	bS = pb
	gc = pc
	goto cy
ah:
	if dC != -2 {
		goto dx
	}
dy:
	iZ = f8
	gb = f9
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB != gb {
		goto dA
	}
	if cq+3360 != dB {
		goto dB
	}
dC:
	if cq+16 != eP {
		goto dD
	}
dE:
	m.G0 = cq + 3600
	m.StepsLeft = b
	return ga
dF:
	m.StepsLeft = b - 1
	Fn1444(m, 8579076)
	a = m.M
	b = m.StepsLeft
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	eP = iT
	dB = iY
	dC = iU
	cq = iV
	f8 = iW
	f9 = iX
	ga = 2
	goto ah
ax:
	goto dF
U:
	m.StepsLeft = b - 1
	Fn1438(m, i)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	goto d
dG:
	eP = aQ + 16
	dB = cr
	dC = bA
	cq = aQ
	f8 = i9
	f9 = i8
	ga = 1
	goto ah
cz:
	i4 = aQ + 16
	if 9999 < dD {
		iT = i4
		iU = bA
		iV = aQ
		iW = eQ
		iX = bR
		iY = bp
		goto ax
	}
	i5 = 10000
	i6 = dD << 1
	if i5 <= i6 {
		goto dH
	}
	dE = i6
dI:
	m.StepsLeft = b - 1
	cr = Fn10607(m, dE*17+15)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		iT = i4
		iU = bA
		iV = aQ
		iW = eQ
		iX = bR
		iY = bp
		goto ax
	}
	gd = bR - bp
	ge = gd + 1
	if ge != 0 {
		goto dJ
	}
dK:
	qa = base.I32_div_s(dE+15, int32(16))
	i7 = 4
	gf = cr + qa<<(uint(i7)%32)
	gg = ge << (uint(i7) % 32)
	if gg != 0 {
		goto dL
	}
dM:
	if aQ+3360 != bp {
		goto dN
	}
dO:
	i8 = cr + gd
	i9 = gf + gg - 16
	if dE-1 <= gd {
		goto dG
	}
	dF = i9
	dG = i8
	dH = cr
	eR = dE
	eS = gf
	goto cA
dH:
	dE = i5
	goto dI
dJ:
	base.MemoryCopy(m, cr, bp, ge)
	goto dK
dL:
	base.MemoryCopy(m, gf, gc, gg)
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn10608(m, bp)
	a = m.M
	b = m.StepsLeft
	goto dO
cB:
	eP = aQ + 16
	dB = dH
	dC = bA
	cq = aQ
	f8 = dF
	f9 = dG
	ga = 0
	goto ah
aZ:
	f6 = oX
	f7 = oY
	o0 = oZ
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f7 == iQ {
		goto dQ
	}
	vC = int32(*(*int8)(unsafe.Add(a, uint32(o0)+uint32(_consts[7]))))
	m.StepsLeft = b - 1
	Fn1445(m, vC, f6)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	o1 = f7 - 1
	vE = int32(*(*int8)(unsafe.Add(a, uint32(o1))))
	f6 = f6 - 16
	f7 = o1
	o0 = vE
	goto dP
dR:
	oQ = -2
	if bP == oQ {
		iO = oQ
		goto a0
	}
	if 273 < uint32(bP) {
		iO = 2
		goto a0
	}
	vx = int32(*(*int8)(unsafe.Add(a, uint32(bP)+uint32(_consts[1]))))
	iO = vx
a0:
	*(*int32)(unsafe.Add(a, uint32(at)+3588)) = iO
	*(*int32)(unsafe.Add(a, uint32(at)+3584)) = dx
	iP = 1
	oR = 8465603
	oS = at + 16
	m.StepsLeft = b - 1
	vy = Fn1443(m, at+8, at+12, at+3584)
	a = m.M
	b = m.StepsLeft
	switch vy + iP {
	case 0:
		goto dS
	case 1:
		goto dT
	default:
		eO = oS
		f4 = iP
		f5 = oR
	}
ay:
	m.StepsLeft = b - 1
	Fn1444(m, f5)
	a = m.M
	b = m.StepsLeft
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	if f4 != 0 {
		iT = eO
		iU = bP
		iV = at
		iW = eF
		iX = dx
		iY = eG
		goto ax
	}
	oU = eO
	oV = bP
	oW = at
	oX = eF
	oY = dx
	iQ = eG
	oZ = fP
	goto aZ
aw:
	nG = int32(*(*int8)(unsafe.Add(a, uint32(fP)+uint32(_consts[8]))))
	if nG == 0 {
		goto dR
	}
	fQ = nG
	nH = bP
	h = at
	i = eF
	nI = dx
	nJ = eG
	nK = iq
	nL = ir
	goto cH
cC:
	o = aQ + 3560
	d = 0
	qb = *(*int32)(unsafe.Add(a, _consts[9]))
	qc = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	c = qc
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	if uint32(l) <= uint32(c) {
		goto dU
	}
	if c != qb {
		goto az
	}
	gh = c + 3
	if uint32(l) <= uint32(gh) {
		goto az
	}
	gi = c
	gj = 8388618
	jb = 3
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if jc == jd {
		goto dW
	}
	jf = jc - jd
dX:
	if jf != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = gh
	c = gh
	goto a1
h:
	cl = G
	bz = aQ
	bO = dF
	dv = dG
	dw = dH
	eC = eR
	fN = bS
	eD = eS
	goto cD
a2:
	nC = du&-8 + 24
	t1 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if t1 == 1 {
		goto dY
	}
	m.StepsLeft = b - 1
	t4 = Fn4978(m, nC)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	nD = 22
	ck = t4
dZ:
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = nD
	*(*int32)(unsafe.Add(a, uint32(ck))) = 1
	nE = ck + 16
	if du != 0 {
		goto d0
	}
d1:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = ck
	t6 = 0
	*(*uint8)(unsafe.Add(a, uint32(du+nE))) = uint8(t6)
	G = 261
	goto h
a3:
	nz = dt&-8 + 24
	tV = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if tV == 1 {
		goto d2
	}
	m.StepsLeft = b - 1
	tY = Fn4978(m, nz)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	nA = 22
	cj = tY
d3:
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = nA
	*(*int32)(unsafe.Add(a, uint32(cj))) = 1
	nB = cj + 16
	if dt != 0 {
		goto d4
	}
d5:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	t0 = 0
	*(*uint8)(unsafe.Add(a, uint32(dt+nB))) = uint8(t0)
	G = 260
	goto h
a4:
	nw = ds&-8 + 24
	tP = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if tP == 1 {
		goto d6
	}
	m.StepsLeft = b - 1
	tS = Fn4978(m, nw)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	nx = 22
	ci = tS
d7:
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = nx
	*(*int32)(unsafe.Add(a, uint32(ci))) = 1
	ny = ci + 16
	if ds != 0 {
		goto d8
	}
d9:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	tU = 0
	*(*uint8)(unsafe.Add(a, uint32(ds+ny))) = uint8(tU)
	G = 262
	goto h
aA:
	*(*int32)(unsafe.Add(a, _consts[15])) = in - c
	m.StepsLeft = b - 1
	Fn1433(m, 5)
	a = m.M
	b = m.StepsLeft
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	G = 34
	goto h
aB:
	nv = im + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = nv
	in = nv
	goto aA
r:
	nu = aD - c
	*(*int32)(unsafe.Add(a, _consts[15])) = nu
	ds = nu
	goto a4
o:
	nt = am - c
	*(*int32)(unsafe.Add(a, _consts[15])) = nt
	du = nt
	goto a2
v:
	ns = a7 - c
	*(*int32)(unsafe.Add(a, _consts[15])) = ns
	dt = ns
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = np
	*(*int32)(unsafe.Add(a, uint32(dr))) = 1
	nr = dr + 16
	if fM != 0 {
		goto ea
	}
eb:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = dr
	tN = 0
	*(*uint8)(unsafe.Add(a, uint32(nr+fM))) = uint8(tN)
	G = 259
	goto h
V:
	no = 2
	*(*int32)(unsafe.Add(a, _consts[15])) = no
	*(*int32)(unsafe.Add(a, _consts[10])) = c + no
	m.StepsLeft = b - 1
	Fn1433(m, 7)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	G = 266
	goto h
ai:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fL - c
	tK = 12628488
	tL = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = tL + 1
	G = 93
	goto h
f:
	G = 0
	goto h
w:
	G = bh
	goto h
A:
	bh = 273
	goto w
a6:
	*(*int32)(unsafe.Add(a, _consts[15])) = nn - c
	tI = 12628488
	tJ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = tJ + 1
	goto A
aC:
	nm = il + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = nm
	nn = nm
	goto a6
aD:
	ik = fK + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = ik
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+1)))
	if tH != 10 {
		nn = ik
		goto a6
	}
	il = ik
	goto aC
a7:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = nl - c
	tF = 12628488
	tG = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = tG + 1
	goto A
a8:
	nk = nj + eA - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = nk
	nl = nk
	goto a7
ec:
	nf = ii + 1
	ij = nf - c
	eB = nf
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = eB
	if uint32(l) < uint32(eB) {
		goto f
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if base.B2i32(ng != 32)&base.B2i32(ng != 9) == 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ij
	tE = *(*int32)(unsafe.Add(a, _consts[17]))
	if tE == 1 {
		goto ef
	}
	ni = 3
eg:
	*(*int32)(unsafe.Add(a, _consts[12])) = ni
	G = 61
	goto h
aE:
	goto ec
K:
	*(*int32)(unsafe.Add(a, _consts[15])) = ch - c
	c = ch
	goto a1
eh:
	if by == 61 {
		ii = aZ
		goto aE
	}
	ch = aZ
	goto K
ei:
	if uint32(nd) < 11 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = eA
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if tD != 10 {
		nl = eA
		goto a7
	}
	nj = 2
	goto a8
a9:
	il = ne
	goto aC
aF:
	ez = ih + 1
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = ez
	if uint32(l) < uint32(ez) {
		goto f
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	eA = ez + 1
	switch nd - 10 {
	case 0, 3:
		goto ei
	default:
		ez = eA
		goto ek
	}
ba:
	aZ = nc + 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = aZ
	if uint32(l) < uint32(aZ) {
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if base.B2i32(by != 32)&base.B2i32(by != 9) == 0 {
		goto em
	}
	if uint32(by) <= 13 {
		goto en
	}
	if 59 < uint32(by) {
		goto eh
	}
	if by != 59 {
		ch = aZ
		goto K
	}
	ih = aZ
	goto aF
W:
	fH = dp - c
	ex = dp + 1
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = ex
	if uint32(l) < uint32(ex) {
		goto f
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if base.B2i32(mZ != 32)&base.B2i32(mZ != 9) == 0 {
		goto ep
	}
	ey = fH + 17
	fI = c
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = 16
	*(*int32)(unsafe.Add(a, _consts[15])) = ey - m1
	if ey == m1 {
		goto bb
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if base.B2i32(m2 != 32)&base.B2i32(m2 != 9) != 0 {
		goto bb
	}
	m3 = 1
	m4 = fI + m3
	*(*int32)(unsafe.Add(a, _consts[13])) = m4
	ey = ey - m3
	fI = m4
	goto eq
G:
	fE = bL
	fF = c
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = fE + (0 - c)
	*(*int32)(unsafe.Add(a, _consts[15])) = mQ
	if mQ == 0 {
		goto bc
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if base.B2i32(mR != 32)&base.B2i32(mR != 9) != 0 {
		goto bc
	}
	mS = 1
	mT = fF + mS
	*(*int32)(unsafe.Add(a, _consts[13])) = mT
	fE = fE - mS
	fF = mT
	goto er
bd:
	fC = mN
	ib = mP
	ic = mO
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ib == 0 {
		goto es
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(ic&255)+uint32(_consts[18]))))
	if tp&16 != 0 {
		goto et
	}
	if 29 < uint32((ic-62)&255) {
		bL = fC
		goto G
	}
	dp = fC
	goto W
l:
	mN = W
	mO = X
	mP = 0
	goto bd
s:
	W = c
	X = d
	goto l
u:
	*(*int32)(unsafe.Add(a, _consts[15])) = aY - c
	ti = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if ti == 1 {
		goto eu
	}
	m.StepsLeft = b - 1
	tl = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	mM = 22
	do = tl
ev:
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = mM
	*(*int32)(unsafe.Add(a, uint32(do))) = 1
	tn = 0
	*(*uint8)(unsafe.Add(a, uint32(do)+16)) = uint8(tn)
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	G = 271
	goto h
bf:
	dn = mK + 1
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dn
	if uint32(l) < uint32(dn) {
		goto f
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if base.B2i32(mL != 32)&base.B2i32(mL != 9) != 0 {
		aY = dn
		goto u
	}
	dn = dn + 1
	goto ew
H:
	W = a6
	X = fB
	goto l
L:
	aY = a6
	goto u
m:
	mN = Z
	mO = aa
	mP = 1
	goto bd
aG:
	a6 = ia + 1
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = a6
	if uint32(l) < uint32(a6) {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if 38 < uint32(aA) {
		goto ey
	}
	if uint32(aA) <= 13 {
		goto ez
	}
	if uint32(aA) <= 34 {
		goto eA
	}
	if aA&61 != 36 {
		goto H
	}
	goto L
bg:
	mJ = mI + c
	h8 = mJ + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = h8
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+1)))
	if h9&223 != 69 {
		Z = h8
		aa = h9
		goto m
	}
	ia = h8
	fB = h9
	goto aG
bh:
	fA = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = fA
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(bw) <= 85 {
		goto eB
	}
	if 111 < uint32(bw) {
		goto eC
	}
	if bw != 111 {
		Z = fA
		aa = bw
		goto m
	}
eD:
	as = c + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = as
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 39 < uint32(S) {
		goto eE
	}
	if 31 < uint32(S) {
		goto eF
	}
	if 9 < uint32(S) {
		goto eG
	}
	if S == 0 {
		aY = as
		goto u
	}
	if S != 9 {
		Z = as
		aa = S
		goto m
	}
	mK = as
	goto bf
aj:
	ag = fz + 1
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = ag
	mz = 0
	if uint32(l) < uint32(ag) {
		bh = mz
		goto w
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 38 < uint32(ay) {
		goto eI
	}
	if uint32(ay) <= 13 {
		goto eJ
	}
	if uint32(ay) <= 34 {
		goto eK
	}
	if ay&61 != 36 {
		W = ag
		X = bg
		goto l
	}
	bv = ag
D:
	*(*int32)(unsafe.Add(a, _consts[15])) = bv - c
	s6 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if s6 == 1 {
		goto eL
	}
	m.StepsLeft = b - 1
	s9 = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	mB = 22
	dk = s9
eM:
	tb = 49
	*(*uint16)(unsafe.Add(a, uint32(dk)+16)) = uint16(tb)
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = mB
	*(*int32)(unsafe.Add(a, uint32(dk))) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	G = 270
	goto h
bi:
	mv = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = mv
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if mw&223 != 82 {
		Z = mv
		aa = mw
		goto m
	}
	mx = c + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = mx
	my = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if my&223 != 85 {
		Z = mx
		aa = my
		goto m
	}
	h6 = c + 3
	*(*int32)(unsafe.Add(a, _consts[10])) = h6
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if h7&223 != 69 {
		Z = h6
		aa = h7
		goto m
	}
	fz = h6
	bg = h7
	goto aj
bj:
	mu = mt + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = mu
	in = mu
	goto aA
I:
	ms = cg - c
	*(*int32)(unsafe.Add(a, _consts[15])) = ms
	ds = ms
	goto a4
x:
	mr = bf - c
	*(*int32)(unsafe.Add(a, _consts[15])) = mr
	du = mr
	goto a2
M:
	mq = di - c
	*(*int32)(unsafe.Add(a, _consts[15])) = mq
	dt = mq
	goto a3
N:
	ce = da
	aX = de
	h1 = db
	h2 = dc
	et = dd
	h4 = d
	bm = ce
	cf = aX
	es = h1
	df = h2
	h3 = et
	mn = h4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch cf {
	case 0:
		goto eN
	case 1:
		goto eO
	case 2:
		goto eP
	case 3:
		goto eQ
	case 4:
		goto eR
	default:
	}
	h5 = bm + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = h5
	if uint32(l) < uint32(h5) {
		goto f
	}
	ev = h5
ak:
	ce = ev
	aX = 1
	bm = ce
	cf = aX
	goto O
i:
	da = L
	db = N
	dc = O
	dd = d
	de = 1
	goto N
aH:
	da = hX
	db = hY
	dc = hZ
	dd = h0
	de = 4
	goto N
aI:
	L = af
	N = bK
	O = af
	goto i
eS:
	if 94 <= uint32(aP) {
		L = af
		N = bK
		O = af
		goto i
	}
	bf = af
	goto x
X:
	da = ep
	db = eq
	dc = er
	dd = d
	de = 5
	goto N
bk:
	hV = hU
	hW = hU + 1
	ml = hV
	af = hW
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = af
	*(*int32)(unsafe.Add(a, _consts[10])) = af
	if uint32(l) < uint32(af) {
		goto f
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32(aP) <= 38 {
		goto eU
	}
	if uint32(aP) <= 58 {
		goto eV
	}
	if uint32(aP) <= 91 {
		goto eW
	}
	if aP != 92 {
		goto eS
	}
	ep = af
	eq = bK
	er = af
	goto X
aJ:
	*(*int32)(unsafe.Add(a, _consts[15])) = hT - c
	goto f
P:
	aW = c6
	cd = c2
	hO = c3
	hP = c4
	em = c5
	hR = d
	cc = aW
	bl = cd
	el = hO
	c7 = hP
	hQ = em
	mi = hR
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch cc {
	case 0:
		goto eX
	case 1:
		goto eY
	case 2:
		goto eZ
	case 3:
		goto e0
	case 4:
		goto e1
	default:
	}
	hS = bl + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = hS
	if uint32(l) < uint32(hS) {
		goto f
	}
	eo = hS
al:
	aW = 1
	cd = eo
	cc = aW
	bl = cd
	goto Q
j:
	c2 = I
	c3 = J
	c4 = K
	c5 = d
	c6 = 1
	goto P
aK:
	c2 = hK
	c3 = hL
	c4 = hM
	c5 = hN
	c6 = 4
	goto P
aL:
	I = ae
	J = bJ
	K = ae
	goto j
e2:
	if 94 <= uint32(aO) {
		I = ae
		J = bJ
		K = ae
		goto j
	}
	am = ae
	goto o
Y:
	c2 = ei
	c3 = ej
	c4 = ek
	c5 = d
	c6 = 5
	goto P
bl:
	hI = hH
	hJ = hH + 1
	mg = hI
	ae = hJ
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ae
	*(*int32)(unsafe.Add(a, _consts[10])) = ae
	if uint32(l) < uint32(ae) {
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if uint32(aO) <= 38 {
		goto e4
	}
	if uint32(aO) <= 58 {
		goto e5
	}
	if uint32(aO) <= 91 {
		goto e6
	}
	if aO != 92 {
		goto e2
	}
	ei = ae
	ej = bJ
	ek = ae
	goto Y
aM:
	*(*int32)(unsafe.Add(a, _consts[15])) = hG - c
	goto f
e7:
	hK = aS
	hL = d
	hM = aS
	hN = d
	goto aK
e8:
	if eZ != 123 {
		I = dL
		J = d
		K = d
		goto j
	}
	goto V
bm:
	*(*int32)(unsafe.Add(a, uint32(hF)+12)) = dM
	np = mf
	dr = hF
	nq = gB
	fM = dM
	goto a5
e9:
	m.StepsLeft = b - 1
	s0 = Fn4978(m, jG)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	mf = 22
	hF = s0
	goto bm
fa:
	if base.B2i32(Y != 32)&base.B2i32(Y != 9) == 0 {
		goto fb
	}
	switch Y {
	case 0:
		goto fc
	default:
		T = c
		U = d
		V = d
	case 10:
		hD = c
		goto aN
	case 13:
		g8 = c
		goto bn
	case 32, 33, 38, 40, 41, 94, 124, 126:
		goto fd
	case 34:
		k3 = c
		goto bo
	case 36:
		goto fe
	case 39:
		goto ff
	case 45, 46:
		goto fg
	case 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto fh
	case 59:
		k5 = c
		goto bp
	case 61:
		goto fi
	case 65, 66, 67, 68, 69, 71, 72, 73, 74, 75, 76, 77, 80, 81, 82, 83, 85, 86, 87, 88, 90, 95, 97, 98, 99, 100, 101, 103, 104, 105, 106, 107, 108, 109, 112, 113, 114, 115, 117, 118, 119, 120, 122:
		j = d
		k = d
		goto e
	case 70, 102:
		goto fj
	case 78, 110:
		goto fk
	case 79, 111:
		goto fl
	case 84, 116:
		goto fm
	case 89, 121:
		goto fn
	}
n:
	ea = T
	eb = U
	ec = V
	ed = 0
am:
	cV = ed
	cW = ea
	hz = eb
	ee = ec
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch cV {
	case 0:
		goto fo
	case 1:
		goto fp
	case 2:
		goto fq
	case 3:
		goto fr
	default:
	}
	hA = cW
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = hA + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = fw
	lU = 0
	if uint32(l) < uint32(fw) {
		bh = lU
		goto w
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if r4 != 36 {
		eh = fw
		goto aa
	}
	eg = hA + 2
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = eg
	if uint32(l) < uint32(eg) {
		bh = lU
		goto w
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	hC = eg + 1
	if hB == 36 {
		eg = hC
		goto ft
	}
	if hB == 0 {
		goto aO
	}
	if hB != 92 {
		goto fu
	}
	hA = hC - 1
	goto fs
fv:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[20]))))
	if ru&64 != 0 {
		goto fw
	}
	if uint32(gl) < 14 {
		goto fx
	}
	bE = c + 1
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = bE
	if uint32(l) < uint32(bE) {
		goto f
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if base.B2i32(d4 != 32)&base.B2i32(d4 != 9) != 0 {
		goto fz
	}
	bE = bE + 1
	goto fy
bq:
	*(*int32)(unsafe.Add(a, _consts[15])) = gX - c
	if uint32(l) < uint32(gX) {
		goto f
	}
	aV = c
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(aV) {
		gZ = aV
		goto br
	}
	gY = 1
	b1 = aV + gY
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	switch kN - 34 {
	case 0:
		fc = gY
		goto an
	case 1:
		aV = b1
		goto R
	case 2:
		goto fA
	default:
	}
	if base.B2i32(kN != 92)|base.B2i32(uint32(l) <= uint32(b1)) != 0 {
		aV = b1
		goto R
	}
	fb = aV + 2
	re = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if re != 34 {
		aV = fb
		goto R
	}
	kO = 2
	if uint32(l) <= uint32(fb) {
		fc = kO
		goto an
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	switch rf - 10 {
	case 0, 3:
		fc = kO
		goto an
	default:
		aV = fb
		goto R
	}
fB:
	kM = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = kM
	gX = kM
	goto bq
fC:
	fa = 1
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = fa + c
	*(*int32)(unsafe.Add(a, _consts[10])) = gW
	if uint32(l) < uint32(gW) {
		goto f
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	if base.B2i32(kK != 32)&base.B2i32(kK != 9) == 0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = fa
	kL = 12628468
	m.StepsLeft = b - 1
	rb = Fn416(m, kL)
	a = m.M
	b = m.StepsLeft
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, _consts[12])) = rc
	m.StepsLeft = b - 1
	Fn417(m, kL)
	a = m.M
	b = m.StepsLeft
	G = 34
	goto h
fF:
	kJ = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = kJ
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ra != 123 {
		gX = kJ
		goto bq
	}
	goto V
fG:
	if base.B2i32(r != 32)&base.B2i32(r != 9) == 0 {
		goto fH
	}
	if uint32(r) <= 47 {
		goto fI
	}
	if uint32(r) <= 92 {
		goto fJ
	}
	if uint32(r) <= 96 {
		goto fK
	}
	if 122 < uint32(r) {
		goto fL
	}
bs:
	cB = c + 1
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cB
	*(*int32)(unsafe.Add(a, _consts[10])) = cB
	if uint32(l) < uint32(cB) {
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	kv = cB + 1
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[21]))))
	if q5&64 != 0 {
		cB = kv
		goto fM
	}
	a1 = kv - 1
	if 36 < uint32(bc) {
		goto fN
	}
	if 13 < uint32(bc) {
		goto fO
	}
	switch bc - 10 {
	case 0, 3:
		a7 = a1
		goto v
	default:
		P = a1
		Q = d
	}
k:
	cF = P
	cG = Q
	cH = d
	cI = d
	cJ = 1
ab:
	aU = cJ
	b0 = cF
	gR = cG
	gS = cH
	d0 = cI
	gU = d
	bZ = aU
	bj = b0
	dZ = gR
	cK = gS
	gT = d0
	kF = gU
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bZ {
	case 0:
		goto fP
	case 1:
		goto fQ
	case 2:
		goto fR
	case 3:
		goto fS
	case 4:
		goto fT
	default:
	}
	cM = cK + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = cM
	if uint32(l) < uint32(cM) {
		goto f
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if uint32(e9) <= 92 {
		goto fU
	}
	if e9 != 123 {
		d2 = cM
		goto ac
	}
fV:
	*(*int32)(unsafe.Add(a, _consts[10])) = cK
	if gT == 0 {
		goto fW
	}
	if kF != 0 {
		aD = cK
		goto r
	}
	am = cK
	goto o
bt:
	*(*int32)(unsafe.Add(a, _consts[10])) = c + 2
	kt = 12628468
	m.StepsLeft = b - 1
	q2 = Fn416(m, kt)
	a = m.M
	b = m.StepsLeft
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, _consts[12])) = q3
	m.StepsLeft = b - 1
	Fn417(m, kt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1433(m, 6)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	G = 269
	goto h
bu:
	kg = e4 - c
	*(*int32)(unsafe.Add(a, _consts[15])) = kg
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if qS != 58 {
		goto bv
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if qT != 45 {
		goto bv
	}
	goto bt
B:
	kf = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = kf
	e4 = kf
	goto bu
C:
	ke = 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ke
	*(*int32)(unsafe.Add(a, _consts[10])) = c + ke
	goto f
fX:
	if uint32(r) <= 36 {
		goto fY
	}
	if r == 38 {
		goto C
	}
	if uint32(r) < 40 {
		goto B
	}
	goto C
fZ:
	if uint32(r) <= 91 {
		goto f0
	}
	if uint32(r) <= 122 {
		goto f1
	}
	if r != 125 {
		goto f2
	}
	kc = 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kc
	*(*int32)(unsafe.Add(a, _consts[10])) = c + kc
	kd = 12628468
	m.StepsLeft = b - 1
	qQ = Fn416(m, kd)
	a = m.M
	b = m.StepsLeft
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, _consts[12])) = qR
	m.StepsLeft = b - 1
	Fn417(m, kd)
	a = m.M
	b = m.StepsLeft
	G = 125
	goto h
f3:
	if r == 13 {
		goto C
	}
	goto B
f4:
	if uint32(r) <= 12 {
		goto f5
	}
	if uint32(r) <= 32 {
		goto f6
	}
	if r == 59 {
		j4 = c
		goto bw
	}
aP:
	jK = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = jK
	bU = jK
ao:
	gE = bU - c
	cy = 0
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = gE
	bV = cy + c
	if cy+(c-bU) == 0 {
		goto bx
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if base.B2i32(jM != 32)&base.B2i32(jM != 9) != 0 {
		goto bx
	}
	gF = 1
	*(*int32)(unsafe.Add(a, _consts[13])) = bV + gF
	gE = gE - gF
	cy = cy + gF
	goto f7
f8:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto A
dU:
	if base.B2i32(a0 == 8)|base.B2i32(a0 == 3) != 0 {
		goto f8
	}
	goto f
az:
	if a0 <= 3 {
		goto f9
	}
	if base.B2i32(5 < uint32(a0)) == 0 {
		goto ga
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a0 == 6 {
		goto fG
	}
	if 8 <= uint32(a0) {
		goto f4
	}
	if 41 < uint32(r) {
		goto fZ
	}
	if 32 < uint32(r) {
		goto fX
	}
	if 10 < uint32(r) {
		goto f3
	}
	if 8 <= uint32((r-1)&255) {
		goto C
	}
	goto B
dW:
	gk = 1
	je = jb - gk
	if je != 0 {
		gi = gi + gk
		gj = gj + gk
		jb = je
		goto dV
	}
	jf = 0
	goto dX
gb:
	da = eV
	db = gt
	dc = d
	dd = d
	de = 2
	goto N
gc:
	da = an
	db = d
	dc = d
	dd = 1
	de = 3
	goto N
gd:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a0 == 3 {
		goto fa
	}
	if base.B2i32(Y != 32)&base.B2i32(Y != 9) == 0 {
		goto ge
	}
	if uint32(Y) <= 47 {
		goto gf
	}
	if uint32(Y) <= 91 {
		goto gg
	}
	if uint32(Y) <= 94 {
		goto gh
	}
	if base.B2i32(Y == 96)|base.B2i32(122 < uint32(Y)) != 0 {
		I = c
		J = d
		K = d
		goto j
	}
gi:
	cw = c + 1
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cw
	*(*int32)(unsafe.Add(a, _consts[10])) = cw
	if uint32(l) < uint32(cw) {
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	jC = cw + 1
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[22]))))
	if qp&32 != 0 {
		cw = jC
		goto gj
	}
	aS = jC - 1
	if 36 < uint32(ba) {
		goto gk
	}
	if 13 < uint32(ba) {
		goto gl
	}
	switch ba - 10 {
	case 0, 3:
		a7 = aS
		goto v
	default:
		I = aS
		J = d
		K = d
		goto j
	}
by:
	*(*int32)(unsafe.Add(a, uint32(gx)+12)) = dK
	np = jA
	dr = gx
	nq = gw
	fM = dK
	goto a5
gm:
	m.StepsLeft = b - 1
	qn = Fn4978(m, jz)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	jA = 22
	gx = qn
	goto by
gn:
	if eU != 123 {
		L = dJ
		N = d
		O = d
		goto i
	}
	goto V
gp:
	hX = aR
	hY = d
	hZ = aR
	h0 = d
	goto aH
gq:
	if uint32(a9) <= 59 {
		goto gr
	}
	if uint32(a9) < 92 {
		L = aR
		N = d
		O = d
		goto i
	}
	if a9 == 92 {
		ep = aR
		eq = d
		er = d
		goto X
	}
	if 93 < uint32(a9) {
		L = aR
		N = d
		O = d
		goto i
	}
	di = aR
	goto M
gs:
	switch a9 - 34 {
	case 0:
		di = aR
		goto M
	default:
		L = aR
		N = d
		O = d
		goto i
	case 2:
		goto gp
	}
gt:
	if uint32(aK) <= 58 {
		goto gu
	}
	if uint32(aK) <= 91 {
		goto gv
	}
	if aK == 92 {
		ep = aE
		eq = d
		er = d
		goto X
	}
	if 93 < uint32(aK) {
		L = aE
		N = d
		O = d
		goto i
	}
	bf = aE
	goto x
gw:
	if uint32(aK) <= 34 {
		goto gx
	}
	if aK != 36 {
		L = aE
		N = d
		O = d
		goto i
	}
	hX = aE
	hY = d
	hZ = aE
	h0 = 1
	goto aH
gy:
	eW = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = eW
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if qg == 39 {
		hT = eW
		goto aJ
	}
	jx = 0
	eX = jx
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = eX + c + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = gu
	if uint32(l) < uint32(gu) {
		bh = jx
		goto w
	}
	eY = eX + 1
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if qh != 39 {
		eX = eY
		goto gz
	}
	gv = eX + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = gv
	jy = eY + c
	*(*int32)(unsafe.Add(a, _consts[10])) = jy + 2
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if qi != 39 {
		gw = c
		dK = gv
		goto bz
	}
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(jy+1))))
	if qj != 39 {
		gw = c
		dK = gv
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = eY
	*(*int32)(unsafe.Add(a, _consts[13])) = eW
	gw = eW
	dK = eY
bz:
	jz = dK&-8 + 24
	qk = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if qk != 1 {
		goto gm
	}
	m.StepsLeft = b - 1
	ql = Fn4928(m, jz)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	jA = 150
	gx = ql
	goto by
aQ:
	jw = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = jw
	hT = jw
	goto aJ
gA:
	if n != 59 {
		L = c
		N = d
		O = d
		goto i
	}
	goto aQ
bA:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	jv = ju + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = jv
	*(*int32)(unsafe.Add(a, _consts[15])) = jv - c
	G = 93
	goto h
gB:
	if uint32(aJ) <= 36 {
		goto gC
	}
	if uint32(aJ) <= 59 {
		goto gD
	}
	if uint32(aJ) < 92 {
		L = an
		N = d
		O = d
		goto i
	}
	if aJ == 92 {
		ep = an
		eq = d
		er = d
		goto X
	}
	if 94 <= uint32(aJ) {
		L = an
		N = d
		O = d
		goto i
	}
	ju = an
	goto bA
gE:
	if uint32(n) <= 47 {
		goto gF
	}
	if uint32(n) <= 91 {
		goto gG
	}
	if uint32(n) <= 94 {
		goto gH
	}
	if base.B2i32(n == 96)|base.B2i32(122 < uint32(n)) != 0 {
		L = c
		N = d
		O = d
		goto i
	}
gI:
	cu = c + 1
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cu
	*(*int32)(unsafe.Add(a, _consts[10])) = cu
	if uint32(l) < uint32(cu) {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	jt = cu + 1
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[22]))))
	if qf&32 != 0 {
		cu = jt
		goto gJ
	}
	aR = jt - 1
	if 36 < uint32(a9) {
		goto gq
	}
	if 13 < uint32(a9) {
		goto gs
	}
	switch a9 - 10 {
	case 0, 3:
		di = aR
		goto M
	default:
		L = aR
		N = d
		O = d
		goto i
	}
gK:
	if n == 32 {
		goto gL
	}
	if uint32(n) <= 77 {
		goto gM
	}
	if uint32(n) <= 101 {
		goto gN
	}
	if 115 < uint32(n) {
		goto gO
	}
	if 109 < uint32(n) {
		goto gP
	}
	if n != 102 {
		goto s
	}
gQ:
	jh = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = jh
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ji&223 != 65 {
		Z = jh
		aa = ji
		goto m
	}
	jj = c + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = jj
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if jk&223 != 76 {
		Z = jj
		aa = jk
		goto m
	}
	jl = 3
	jm = c + jl
	*(*int32)(unsafe.Add(a, _consts[10])) = jm
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if jn&223 != 83 {
		Z = jm
		aa = jn
		goto m
	}
	mI = jl
	goto bg
f9:
	if 1 < a0 {
		goto gd
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a0 != 1 {
		goto gK
	}
	if base.B2i32(n != 32)&base.B2i32(n != 9) != 0 {
		goto gE
	}
	an = c + 1
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = an
	*(*int32)(unsafe.Add(a, _consts[10])) = an
	if uint32(l) < uint32(an) {
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if base.B2i32(aJ != 32)&base.B2i32(aJ != 9) != 0 {
		goto gB
	}
	an = an + 1
	goto gR
ga:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a0 == 4 {
		goto fv
	}
	switch gl - 34 {
	case 0:
		goto fC
	default:
		goto fB
	case 2:
		goto fF
	}
gS:
	gs = 1
	*(*int32)(unsafe.Add(a, _consts[15])) = gs
	*(*int32)(unsafe.Add(a, _consts[10])) = c + gs
	qe = *(*int32)(unsafe.Add(a, _consts[17]))
	if qe == gs {
		goto gT
	}
	jr = 2
gU:
	*(*int32)(unsafe.Add(a, _consts[12])) = jr
	G = 258
	goto h
gV:
	if a8 == 110 {
		fz = cs
		bg = a8
		goto aj
	}
	Z = cs
	aa = a8
	goto m
bB:
	gq = c + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = gq
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if gr&223 != 70 {
		Z = gq
		aa = gr
		goto m
	}
	ia = gq
	fB = gr
	goto aG
gW:
	if 102 < uint32(a8) {
		goto gV
	}
	if a8 != 102 {
		Z = cs
		aa = a8
		goto m
	}
	goto bB
gX:
	bi = bT - 1
	if uint32(ao) <= 61 {
		goto gY
	}
	if uint32(ao) <= 92 {
		goto gZ
	}
	if uint32(ao) < 95 {
		bL = bi
		goto G
	}
	if 4 <= uint32((ao-123)&255) {
		W = bi
		X = d
		goto l
	}
	bL = bi
	goto G
g0:
	eT = bT - 1
	if uint32(ao) <= 35 {
		goto g1
	}
	if ao == 37 {
		W = eT
		X = d
		goto l
	}
	bL = eT
	goto G
g2:
	gp = bT - 1
	switch ao - 10 {
	case 0:
		ne = gp
		goto a9
	default:
		W = gp
		X = d
		goto l
	case 3:
		fK = gp
		goto aD
	}
g3:
	if ao != 0 {
		goto g4
	}
	bL = bT - 1
	goto G
gL:
	dI = c + 1
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dI
	if uint32(l) < uint32(dI) {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	bT = dI + 1
	if ao == 32 {
		dI = bT
		goto g5
	}
	if 38 < uint32(ao) {
		goto gX
	}
	if 13 < uint32(ao) {
		goto g0
	}
	if 9 < uint32(ao) {
		goto g2
	}
	if ao != 9 {
		goto g3
	}
	nc = bT - 1
	goto ba
ad:
	jq = 1
	*(*int32)(unsafe.Add(a, _consts[15])) = jq
	*(*int32)(unsafe.Add(a, _consts[10])) = c + jq
	qd = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	G = qd
	goto h
g6:
	if base.B2i32(n == 122)|base.B2i32(127 <= uint32(n)) != 0 {
		goto s
	}
	goto ad
bC:
	jo = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = jo
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jp&223 != 69 {
		Z = jo
		aa = jp
		goto m
	}
	gm = c + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = gm
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if gn&223 == 83 {
		fz = gm
		bg = gn
		goto aj
	}
	Z = gm
	aa = gn
	goto m
gO:
	if 121 < uint32(n) {
		goto g6
	}
	if n == 116 {
		goto bi
	}
	if n != 121 {
		goto s
	}
	goto bC
bD:
	cs = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = cs
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 78 < uint32(a8) {
		goto gW
	}
	if a8 == 70 {
		goto bB
	}
	if a8 != 78 {
		Z = cs
		aa = a8
		goto m
	}
	fz = cs
	bg = a8
	goto aj
gP:
	if n == 110 {
		goto bh
	}
	if 112 <= uint32(n) {
		goto s
	}
	goto bD
gM:
	if uint32(n) <= 36 {
		goto g7
	}
	if uint32(n) <= 58 {
		goto g8
	}
	if uint32(n) <= 61 {
		goto g9
	}
	if n == 70 {
		goto gQ
	}
	goto s
g7:
	if uint32(n) <= 12 {
		goto ha
	}
	if uint32(n) <= 31 {
		goto hb
	}
	if n == 35 {
		goto s
	}
	goto ad
ha:
	if uint32(n) <= 8 {
		goto hc
	}
	if n == 9 {
		nc = c
		goto ba
	}
	if 11 <= uint32(n) {
		goto s
	}
	il = c
	goto aC
hc:
	if n != 0 {
		goto s
	}
	jg = 1
	*(*int32)(unsafe.Add(a, _consts[15])) = jg
	*(*int32)(unsafe.Add(a, _consts[10])) = c + jg
	goto f
hb:
	if n != 13 {
		goto s
	}
	fK = c
	goto aD
g8:
	if uint32(n) <= 38 {
		goto hd
	}
	if base.B2i32(n == 39)|base.B2i32(42 <= uint32(n)) != 0 {
		goto s
	}
	goto ad
hd:
	if n == 37 {
		goto s
	}
	goto ad
g9:
	switch n - 59 {
	case 0:
		ih = c
		goto aF
	default:
		goto s
	case 2:
		ii = c
		goto aE
	}
gN:
	if uint32(n) <= 88 {
		goto he
	}
	if uint32(n) <= 91 {
		goto hf
	}
	if base.B2i32(n == 92)|base.B2i32(95 <= uint32(n)) != 0 {
		goto s
	}
	goto ad
he:
	if uint32(n) <= 79 {
		goto hg
	}
	if n != 84 {
		goto s
	}
	goto bi
hg:
	if n != 78 {
		goto bD
	}
	goto bh
hf:
	switch n - 89 {
	case 0:
		goto bC
	default:
		goto s
	case 2:
		goto gS
	}
g4:
	W = bT - 1
	X = d
	goto l
g1:
	if base.B2i32(ao == 35)|base.B2i32(uint32(ao) < 32) != 0 {
		W = eT
		X = d
		goto l
	}
	bL = eT
	goto G
gY:
	if uint32(ao) <= 58 {
		goto hh
	}
	switch ao - 59 {
	case 0:
		ih = bi
		goto aF
	default:
		W = bi
		X = d
		goto l
	case 2:
		ii = bi
		goto aE
	}
hh:
	if base.B2i32(ao == 39)|base.B2i32(42 <= uint32(ao)) != 0 {
		W = bi
		X = d
		goto l
	}
	bL = bi
	goto G
gZ:
	if ao != 91 {
		W = bi
		X = d
		goto l
	}
	dp = bi
	goto W
gT:
	jr = 4
	goto gU
gF:
	if uint32(n) <= 34 {
		goto hi
	}
	if uint32(n) <= 38 {
		goto hj
	}
	if n == 39 {
		goto gy
	}
	if base.B2i32(n == 47)|base.B2i32(uint32(n) < 45) != 0 {
		L = c
		N = d
		O = d
		goto i
	}
	eV = c + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = eV
	*(*int32)(unsafe.Add(a, _consts[10])) = eV
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 10 <= uint32((gt-48)&255) {
		goto gb
	}
	hU = eV
	bK = gt
	goto bk
hi:
	if uint32(n) <= 12 {
		goto hk
	}
	if n == 13 {
		goto aQ
	}
	if n != 34 {
		L = c
		N = d
		O = d
		goto i
	}
	mt = c
	goto bj
hk:
	if 2 <= uint32((n-9)&255) {
		L = c
		N = d
		O = d
		goto i
	}
	goto aQ
hj:
	if n != 36 {
		L = c
		N = d
		O = d
		goto i
	}
	dJ = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = dJ
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 92 < uint32(eU) {
		goto gn
	}
	if eU == 0 {
		hT = dJ
		goto aJ
	}
	if eU != 92 {
		L = dJ
		N = d
		O = d
		goto i
	}
	da = dJ
	db = d
	dc = d
	dd = d
	de = 0
	goto N
gG:
	if uint32(n) <= 59 {
		goto hl
	}
	if uint32(n) < 65 {
		L = c
		N = d
		O = d
		goto i
	}
	if n != 91 {
		goto gI
	}
	L = c
	N = d
	O = d
	goto i
hl:
	if 57 < uint32(n) {
		goto gA
	}
	ct = c + 1
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ct
	*(*int32)(unsafe.Add(a, _consts[10])) = ct
	if uint32(l) < uint32(ct) {
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	js = ct + 1
	if 245 < uint32((aK-58)&255) {
		ct = js
		goto hm
	}
	aE = js - 1
	if 38 < uint32(aK) {
		goto gt
	}
	if 13 < uint32(aK) {
		goto gw
	}
	switch aK - 10 {
	case 0, 3:
		bf = aE
		goto x
	default:
		L = aE
		N = d
		O = d
		goto i
	}
gH:
	switch n - 92 {
	case 0:
		ep = c
		eq = d
		er = d
		goto X
	default:
		ju = c
		goto bA
	case 2:
		L = c
		N = d
		O = d
		goto i
	}
gC:
	if uint32(aJ) <= 13 {
		goto hn
	}
	switch aJ - 34 {
	case 0:
		mt = an
		goto bj
	default:
		L = an
		N = d
		O = d
		goto i
	case 2:
		goto gc
	}
hn:
	if uint32(aJ) < 9 {
		L = an
		N = d
		O = d
		goto i
	}
	if uint32(aJ) < 11 {
		cg = an
		goto I
	}
	if aJ != 13 {
		L = an
		N = d
		O = d
		goto i
	}
	cg = an
	goto I
gD:
	if aJ == 39 {
		cg = an
		goto I
	}
	if aJ != 59 {
		L = an
		N = d
		O = d
		goto i
	}
	cg = an
	goto I
a:
	m.StepsLeft = b
	return 0
gx:
	if aK != 34 {
		L = aE
		N = d
		O = d
		goto i
	}
	bf = aE
	goto x
gu:
	if aK == 46 {
		hU = aE
		bK = d
		goto bk
	}
	if aK != 39 {
		L = aE
		N = d
		O = d
		goto i
	}
	bf = aE
	goto x
gv:
	if aK != 59 {
		L = aE
		N = d
		O = d
		goto i
	}
	bf = aE
	goto x
gr:
	if a9 == 39 {
		di = aR
		goto M
	}
	if a9 != 59 {
		L = aR
		N = d
		O = d
		goto i
	}
	di = aR
	goto M
ho:
	c2 = e0
	c3 = gy
	c4 = d
	c5 = d
	c6 = 2
	goto P
hp:
	c2 = ap
	c3 = d
	c4 = d
	c5 = 1
	c6 = 3
	goto P
hq:
	bB = c + 1
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = bB
	if uint32(l) < uint32(bB) {
		goto f
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if uint32(cx) <= 12 {
		goto hs
	}
	if cx == 32 {
		goto bE
	}
	if cx == 13 {
		goto ht
	}
bF:
	fL = bB
	goto ai
gk:
	if uint32(ba) <= 59 {
		goto hu
	}
	if uint32(ba) < 92 {
		I = aS
		J = d
		K = d
		goto j
	}
	if ba == 92 {
		ei = aS
		ej = d
		ek = d
		goto Y
	}
	if 93 < uint32(ba) {
		I = aS
		J = d
		K = d
		goto j
	}
	a7 = aS
	goto v
gl:
	switch ba - 34 {
	case 0:
		a7 = aS
		goto v
	default:
		I = aS
		J = d
		K = d
		goto j
	case 2:
		goto e7
	}
hv:
	if uint32(aM) <= 58 {
		goto hw
	}
	if uint32(aM) <= 91 {
		goto hx
	}
	if aM == 92 {
		ei = aF
		ej = d
		ek = d
		goto Y
	}
	if 93 < uint32(aM) {
		I = aF
		J = d
		K = d
		goto j
	}
	am = aF
	goto o
hy:
	if uint32(aM) <= 34 {
		goto hz
	}
	if aM != 36 {
		I = aF
		J = d
		K = d
		goto j
	}
	hK = aF
	hL = d
	hM = aF
	hN = 1
	goto aK
hA:
	e1 = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = e1
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if qq == 39 {
		hG = e1
		goto aM
	}
	jE = 0
	e2 = jE
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = e2 + c + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = gz
	if uint32(l) < uint32(gz) {
		bh = jE
		goto w
	}
	e3 = e2 + 1
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if qr != 39 {
		e2 = e3
		goto hB
	}
	gA = e2 + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = gA
	jF = e3 + c
	*(*int32)(unsafe.Add(a, _consts[10])) = jF + 2
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if qs != 39 {
		gB = c
		dM = gA
		goto bG
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(jF+1))))
	if qt != 39 {
		gB = c
		dM = gA
		goto bG
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = e3
	*(*int32)(unsafe.Add(a, _consts[13])) = e1
	gB = e1
	dM = e3
bG:
	jG = dM&-8 + 24
	qu = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if qu != 1 {
		goto e9
	}
	m.StepsLeft = b - 1
	qv = Fn4928(m, jG)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	mf = 150
	hF = qv
	goto bm
aR:
	jD = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = jD
	hG = jD
	goto aM
hC:
	if Y != 59 {
		I = c
		J = d
		K = d
		goto j
	}
	goto aR
hD:
	if uint32(aL) <= 36 {
		goto hE
	}
	if uint32(aL) <= 59 {
		goto hF
	}
	if uint32(aL) < 92 {
		I = ap
		J = d
		K = d
		goto j
	}
	if aL == 92 {
		ei = ap
		ej = d
		ek = d
		goto Y
	}
	if 94 <= uint32(aL) {
		I = ap
		J = d
		K = d
		goto j
	}
	aD = ap
	goto r
ge:
	ap = c + 1
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ap
	*(*int32)(unsafe.Add(a, _consts[10])) = ap
	if uint32(l) < uint32(ap) {
		goto f
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if base.B2i32(aL != 32)&base.B2i32(aL != 9) != 0 {
		goto hD
	}
	ap = ap + 1
	goto hG
gf:
	if uint32(Y) <= 34 {
		goto hH
	}
	if uint32(Y) <= 38 {
		goto hI
	}
	if Y == 39 {
		goto hA
	}
	if base.B2i32(Y == 47)|base.B2i32(uint32(Y) < 45) != 0 {
		I = c
		J = d
		K = d
		goto j
	}
	e0 = c + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = e0
	*(*int32)(unsafe.Add(a, _consts[10])) = e0
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 10 <= uint32((gy-48)&255) {
		goto ho
	}
	hH = e0
	bJ = gy
	goto bl
hH:
	if uint32(Y) <= 12 {
		goto hJ
	}
	if Y == 13 {
		goto aR
	}
	if Y != 34 {
		I = c
		J = d
		K = d
		goto j
	}
	im = c
	goto aB
hJ:
	if 2 <= uint32((Y-9)&255) {
		I = c
		J = d
		K = d
		goto j
	}
	goto aR
hI:
	if Y != 36 {
		I = c
		J = d
		K = d
		goto j
	}
	dL = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = dL
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 92 < uint32(eZ) {
		goto e8
	}
	if eZ == 0 {
		hG = dL
		goto aM
	}
	if eZ != 92 {
		I = dL
		J = d
		K = d
		goto j
	}
	c2 = dL
	c3 = d
	c4 = d
	c5 = d
	c6 = 0
	goto P
gg:
	if uint32(Y) <= 59 {
		goto hK
	}
	if uint32(Y) < 65 {
		I = c
		J = d
		K = d
		goto j
	}
	if Y != 91 {
		goto gi
	}
	I = c
	J = d
	K = d
	goto j
hK:
	if 57 < uint32(Y) {
		goto hC
	}
	cv = c + 1
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cv
	*(*int32)(unsafe.Add(a, _consts[10])) = cv
	if uint32(l) < uint32(cv) {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	jB = cv + 1
	if 245 < uint32((aM-58)&255) {
		cv = jB
		goto hL
	}
	aF = jB - 1
	if 38 < uint32(aM) {
		goto hv
	}
	if 13 < uint32(aM) {
		goto hy
	}
	switch aM - 10 {
	case 0, 3:
		am = aF
		goto o
	default:
		I = aF
		J = d
		K = d
		goto j
	}
gh:
	switch Y - 92 {
	case 0:
		ei = c
		ej = d
		ek = d
		goto Y
	default:
		goto hq
	case 2:
		I = c
		J = d
		K = d
		goto j
	}
hE:
	if uint32(aL) <= 13 {
		goto hM
	}
	switch aL - 34 {
	case 0:
		im = ap
		goto aB
	default:
		I = ap
		J = d
		K = d
		goto j
	case 2:
		goto hp
	}
hM:
	if uint32(aL) < 9 {
		I = ap
		J = d
		K = d
		goto j
	}
	if uint32(aL) < 11 {
		aD = ap
		goto r
	}
	if aL != 13 {
		I = ap
		J = d
		K = d
		goto j
	}
	aD = ap
	goto r
hF:
	if aL == 39 {
		aD = ap
		goto r
	}
	if aL != 59 {
		I = ap
		J = d
		K = d
		goto j
	}
	aD = ap
	goto r
hz:
	if aM != 34 {
		I = aF
		J = d
		K = d
		goto j
	}
	am = aF
	goto o
hw:
	if aM == 46 {
		hH = aF
		bJ = d
		goto bl
	}
	if aM != 39 {
		I = aF
		J = d
		K = d
		goto j
	}
	am = aF
	goto o
hx:
	if aM != 59 {
		I = aF
		J = d
		K = d
		goto j
	}
	am = aF
	goto o
hu:
	if ba == 39 {
		a7 = aS
		goto v
	}
	if ba != 59 {
		I = aS
		J = d
		K = d
		goto j
	}
	a7 = aS
	goto v
bE:
	bB = bB + 1
	goto hr
bH:
	jI = jH + bB
	*(*int32)(unsafe.Add(a, _consts[10])) = jI
	fL = jI
	goto ai
ht:
	gC = bB + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = gC
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if qx != 10 {
		fL = gC
		goto ai
	}
	jH = 2
	goto bH
hs:
	if uint32(cx) < 9 {
		goto bF
	}
	if cx == 9 {
		goto bE
	}
	if 11 <= uint32(cx) {
		goto bF
	}
	jH = 1
	goto bH
bI:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = ka - c
	qN = 12628488
	qO = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = qO + 1
	goto A
aS:
	j9 = gM + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = j9
	ka = j9
	goto bI
bJ:
	gL = gK + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = gL
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+1)))
	if qM != 10 {
		ka = gL
		goto bI
	}
	gM = gL
	goto aS
bw:
	dR = j4 + 1
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dR
	if uint32(l) < uint32(dR) {
		goto f
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	dS = dR + 1
	switch j5 - 10 {
	case 0, 3:
		goto hO
	default:
		dR = dS
		goto hN
	}
hP:
	j4 = bq - 1
	goto bw
bK:
	dN = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = dN
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(bC) <= 13 {
		goto hQ
	}
	if uint32(bC) <= 32 {
		goto hR
	}
	if bC != 59 {
		bU = dN
		goto ao
	}
aT:
	bq = c + 2
	gD = bC
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = gD & 255
	if base.B2i32(dO != 32)&base.B2i32(dO != 9) == 0 {
		goto hT
	}
	jL = bq - 1
	if uint32(dO) <= 12 {
		goto hU
	}
	if dO == 59 {
		goto hP
	}
	if dO != 13 {
		ch = jL
		goto K
	}
	gK = bq - 1
	goto bJ
f5:
	if uint32(r) <= 8 {
		goto hV
	}
	if r == 9 {
		goto bK
	}
	if 11 <= uint32(r) {
		goto aP
	}
	gM = c
	goto aS
hV:
	if r != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	jJ = 1
	*(*int32)(unsafe.Add(a, _consts[15])) = jJ
	*(*int32)(unsafe.Add(a, _consts[10])) = c + jJ
	goto A
f6:
	if r == 32 {
		goto bK
	}
	if r != 13 {
		goto aP
	}
	gK = c
	goto bJ
hQ:
	if uint32(bC) < 9 {
		bU = dN
		goto ao
	}
	if uint32(bC) < 11 {
		goto aT
	}
	if bC != 13 {
		bU = dN
		goto ao
	}
	goto aT
hR:
	if bC != 32 {
		bU = dN
		goto ao
	}
	goto aT
hT:
	*(*int32)(unsafe.Add(a, _consts[10])) = bq
	if uint32(l) < uint32(bq) {
		goto f
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	bq = bq + 1
	gD = qy
	goto hS
hW:
	gM = bq - 1
	goto aS
hU:
	if uint32((gD-9)&255) < 2 {
		goto hW
	}
	ch = jL
	goto K
hX:
	bW = 0
	cz = bU
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(cz) {
		goto bL
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if gG != 34 {
		goto hZ
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if qz != 34 {
		goto h0
	}
	jO = 0
h1:
	gH = jO
bM:
	jP = cz + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = jP
	bW = gH
	cz = jP
	goto hY
bx:
	goto hX
h2:
	jQ = 0
	jR = jQ - c
	if bW != 0 {
		goto h3
	}
	gI = cz
h4:
	dP = gI - cy
	gJ = c + gI - 1
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = dP + jR
	*(*int32)(unsafe.Add(a, _consts[15])) = jS
	if jS == 0 {
		br = jQ
		dQ = bV
		goto aU
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+jR))))
	jU = jT - 9
	jV = 0
	if base.B2i32(23 < uint32(jU))|base.B2i32(int32(1)<<(uint(jU)%32)&8388627 == jV) == jV {
		goto h6
	}
	jX = dP - c
	if jX == 1 {
		goto h7
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	jY = 34
	if base.B2i32(qA != jY)|base.B2i32(jT != jY) != 0 {
		br = jX
		dQ = bV
		goto aU
	}
	jZ = dP - c - 2
	*(*int32)(unsafe.Add(a, _consts[15])) = jZ
	j0 = cy + c + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = j0
	br = jZ
	dQ = j0
aU:
	qB = *(*int32)(unsafe.Add(a, _consts[17]))
	if base.B2i32(a0 != 8)&base.B2i32(a0 != 3)|base.B2i32(qB != 2) == 0 {
		goto h8
	}
	j1 = br&-8 + 24
	qD = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if qD == 1 {
		goto h9
	}
	m.StepsLeft = b - 1
	qG = Fn4978(m, j1)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	j2 = 22
	bX = qG
ia:
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = j2
	*(*int32)(unsafe.Add(a, uint32(bX))) = 1
	j3 = bX + 16
	if br != 0 {
		goto ib
	}
ic:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	qI = 0
	*(*uint8)(unsafe.Add(a, uint32(j3+br))) = uint8(qI)
id:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	G = 259
	goto h
bL:
	goto h2
hZ:
	if gG != 59 {
		goto ie
	}
	if bW != 0 {
		goto ig
	}
	jN = cz
ih:
	gH = jN
	goto bM
ie:
	switch gG - 10 {
	case 0, 3:
		goto bL
	default:
		gH = bW
		goto bM
	}
ig:
	jN = bW
	goto ih
h0:
	jO = bW
	goto h1
h3:
	gI = bW
	goto h4
h6:
	jW = 1
	dP = dP - jW
	gJ = gJ - jW
	goto h5
h7:
	br = 1
	dQ = bV
	goto aU
h8:
	m.StepsLeft = b - 1
	Fn1434(m, o, 259, dQ, br)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	goto id
h9:
	m.StepsLeft = b - 1
	qE = Fn4928(m, j1)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	j2 = 150
	bX = qE
	goto ia
ib:
	base.MemoryCopy(m, j3, dQ, br)
	goto ic
hO:
	if uint32(j5) < 11 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dS
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if qJ != 10 {
		j8 = dS
		goto ij
	}
	j6 = 2
ik:
	j7 = j6 + dS - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = j7
	j8 = j7
ij:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = j8 - c
	qK = 12628488
	qL = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = qL + 1
	goto A
ii:
	j6 = 1
	goto ik
f0:
	if uint32(r) <= 59 {
		goto il
	}
	if base.B2i32(r == 61)|base.B2i32(r == 91) != 0 {
		goto C
	}
	goto B
il:
	if uint32(r) < 58 {
		goto B
	}
	if r == 59 {
		goto C
	}
	kb = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = kb
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if qP != 45 {
		e4 = kb
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 2
	goto bt
f1:
	if r == 92 {
		goto B
	}
	if uint32(r) <= 94 {
		goto C
	}
	goto B
f2:
	if 126 < uint32(r) {
		goto B
	}
	goto C
fY:
	if r != 35 {
		goto C
	}
	goto B
bv:
	dT = e4
	gN = e4 - c
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(dT) {
		goto in
	}
	gO = dT + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = gO
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	switch dU - 58 {
	case 0:
		goto io
	case 1, 3:
		goto ae
	case 2:
		goto bN
	default:
	}
	kh = dU - 13
	if uint32(kh) <= 28 {
		goto ip
	}
iq:
	if uint32(dU-123) < 4 {
		goto ae
	}
	ki = dU - 91
	if base.B2i32(uint32(ki) <= 3)&base.B2i32(ki != 1)|base.B2i32(uint32(dU-9) < 2) != 0 {
		goto ae
	}
bN:
	dT = gO
	gN = gN + 1
	goto im
bO:
	gP = kk
	dV = kj
	dW = c
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gP == 0 {
		goto ir
	}
	if dV == 0 {
		goto bQ
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if base.B2i32(kl != 32)&base.B2i32(kl != 9) != 0 {
		goto bQ
	}
	km = 1
	kn = dW + km
	*(*int32)(unsafe.Add(a, _consts[13])) = kn
	gP = 0
	dV = dV - km
	dW = kn
	goto bP
is:
	*(*int32)(unsafe.Add(a, _consts[10])) = dT
	kj = gN
	kk = 0
	goto bO
ae:
	goto is
in:
	kj = kg
	kk = 1
	goto bO
ip:
	if int32(1)<<(uint(kh)%32)&447741953 == 0 {
		goto iq
	}
	goto ae
io:
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if qU == 45 {
		goto ae
	}
	goto bN
ir:
	*(*int32)(unsafe.Add(a, _consts[15])) = dV
	gP = 1
	goto bP
bQ:
	bs = dV
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs == 0 {
		goto bR
	}
	ko = 1
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(bs+dW-ko))))
	kp = qV - 9
	if base.B2i32(23 < uint32(kp))|base.B2i32(ko<<(uint(kp)%32)&8388627 == 0) != 0 {
		goto bR
	}
	kq = bs - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kq
	bs = kq
	goto it
iu:
	kr = bs&-8 + 24
	qW = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if qW == 1 {
		goto iv
	}
	m.StepsLeft = b - 1
	qZ = Fn4978(m, kr)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	ks = 22
	bD = qZ
iw:
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(bD))) = 1
	if bs != 0 {
		goto ix
	}
iy:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	q1 = 0
	*(*uint8)(unsafe.Add(a, uint32(bD+bs+16))) = uint8(q1)
	G = 267
	goto h
bR:
	goto iu
iv:
	m.StepsLeft = b - 1
	qX = Fn4928(m, kr)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	ks = 150
	bD = qX
	goto iw
ix:
	base.MemoryCopy(m, bD+16, dW, bs)
	goto iy
bS:
	im = kI
	goto aB
af:
	if dY != 92 {
		P = cD
		Q = cE
		goto k
	}
	cF = cD
	cG = cE
	cH = d
	cI = d
	cJ = 4
	goto ab
bT:
	cF = kB
	cG = kC
	cH = kE
	cI = kD
	cJ = 5
	goto ab
bU:
	if uint32(e7) <= 34 {
		goto iz
	}
	if e7 != 36 {
		P = cC
		Q = e8
		goto k
	}
	kB = cC
	kC = e8
	kD = 1
	kE = cC
	goto bT
bV:
	aB = kA + 1
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aB
	*(*int32)(unsafe.Add(a, _consts[10])) = aB
	if uint32(l) < uint32(aB) {
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32(a2) <= 38 {
		goto iB
	}
	if 59 < uint32(a2) {
		goto iC
	}
	if uint32(a2) <= 47 {
		goto iD
	}
	if uint32(a2) < 58 {
		aB = aB + 1
		goto iA
	}
	if a2 != 59 {
		P = aB
		Q = bY
		goto k
	}
	am = aB
	goto o
iE:
	cF = au
	cG = d
	cH = d
	cI = 1
	cJ = 3
	goto ab
iF:
	cF = e6
	cG = gQ
	cH = d
	cI = d
	cJ = 2
	goto ab
iG:
	if e5 != 123 {
		P = dX
		Q = d
		goto k
	}
	goto V
iH:
	kB = a1
	kC = d
	kD = d
	kE = a1
	goto bT
fL:
	if r != 125 {
		P = c
		Q = d
		goto k
	}
	ky = 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ky
	*(*int32)(unsafe.Add(a, _consts[10])) = c + ky
	kz = 12628468
	m.StepsLeft = b - 1
	q6 = Fn416(m, kz)
	a = m.M
	b = m.StepsLeft
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, _consts[12])) = q7
	m.StepsLeft = b - 1
	Fn417(m, kz)
	a = m.M
	b = m.StepsLeft
	G = 125
	goto h
fN:
	if uint32(bc) <= 59 {
		goto iI
	}
	if uint32(bc) <= 92 {
		dY = bc
		cD = a1
		cE = d
		goto af
	}
	if bc != 125 {
		P = a1
		Q = d
		goto k
	}
	a7 = a1
	goto v
fO:
	switch bc - 34 {
	case 0:
		a7 = a1
		goto v
	default:
		P = a1
		Q = d
		goto k
	case 2:
		goto iH
	}
iJ:
	if uint32(aT) <= 59 {
		goto iK
	}
	if uint32(aT) <= 92 {
		dY = aT
		cD = bb
		cE = d
		goto af
	}
	if aT != 125 {
		P = bb
		Q = d
		goto k
	}
	am = bb
	goto o
bW:
	*(*int32)(unsafe.Add(a, _consts[15])) = kx - c
	goto f
ap:
	kw = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = kw
	kx = kw
	goto bW
iL:
	if r != 59 {
		P = c
		Q = d
		goto k
	}
	goto ap
iM:
	if uint32(aN) <= 36 {
		goto iN
	}
	if uint32(aN) <= 59 {
		goto iO
	}
	if uint32(aN) <= 92 {
		dY = aN
		cD = au
		cE = d
		goto af
	}
	if aN != 125 {
		P = au
		Q = d
		goto k
	}
	aD = au
	goto r
fH:
	au = c + 1
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = au
	*(*int32)(unsafe.Add(a, _consts[10])) = au
	if uint32(l) < uint32(au) {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if base.B2i32(aN != 32)&base.B2i32(aN != 9) != 0 {
		goto iM
	}
	au = au + 1
	goto iP
fI:
	if uint32(r) <= 34 {
		goto iQ
	}
	if uint32(r) <= 38 {
		goto iR
	}
	if r == 39 {
		goto ap
	}
	if base.B2i32(r == 47)|base.B2i32(uint32(r) < 45) != 0 {
		P = c
		Q = d
		goto k
	}
	e6 = c + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = e6
	*(*int32)(unsafe.Add(a, _consts[10])) = e6
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 10 <= uint32((gQ-48)&255) {
		goto iF
	}
	kA = e6
	bY = gQ
	goto bV
iQ:
	if uint32(r) <= 12 {
		goto iS
	}
	if r == 13 {
		goto ap
	}
	if r != 34 {
		P = c
		Q = d
		goto k
	}
	kI = c
	goto bS
iS:
	if 2 <= uint32((r-9)&255) {
		P = c
		Q = d
		goto k
	}
	goto ap
iR:
	if r != 36 {
		P = c
		Q = d
		goto k
	}
	dX = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = dX
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 92 < uint32(e5) {
		goto iG
	}
	if e5 == 0 {
		kx = dX
		goto bW
	}
	if e5 != 92 {
		P = dX
		Q = d
		goto k
	}
	cF = dX
	cG = d
	cH = d
	cI = d
	cJ = 0
	goto ab
fJ:
	if uint32(r) <= 59 {
		goto iT
	}
	if uint32(r) < 65 {
		P = c
		Q = d
		goto k
	}
	if uint32(r) < 91 {
		goto bs
	}
	dY = r
	cD = c
	cE = d
	goto af
iT:
	if 57 < uint32(r) {
		goto iL
	}
	cA = c + 1
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cA
	*(*int32)(unsafe.Add(a, _consts[10])) = cA
	if uint32(l) < uint32(cA) {
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	ku = cA + 1
	if 245 < uint32((aT-58)&255) {
		cA = ku
		goto iU
	}
	bb = ku - 1
	if 38 < uint32(aT) {
		goto iJ
	}
	if 13 < uint32(aT) {
		e7 = aT
		cC = bb
		e8 = d
		goto bU
	}
	switch aT - 10 {
	case 0, 3:
		am = bb
		goto o
	default:
		P = bb
		Q = d
		goto k
	}
fK:
	if r == 95 {
		goto bs
	}
	P = c
	Q = d
	goto k
iN:
	if uint32(aN) <= 13 {
		goto iV
	}
	switch aN - 34 {
	case 0:
		kI = au
		goto bS
	default:
		P = au
		Q = d
		goto k
	case 2:
		goto iE
	}
iV:
	if uint32(aN) < 9 {
		P = au
		Q = d
		goto k
	}
	if uint32(aN) < 11 {
		aD = au
		goto r
	}
	if aN != 13 {
		P = au
		Q = d
		goto k
	}
	aD = au
	goto r
iO:
	if aN == 39 {
		aD = au
		goto r
	}
	if aN != 59 {
		P = au
		Q = d
		goto k
	}
	aD = au
	goto r
iK:
	if uint32(aT) <= 45 {
		goto iW
	}
	if aT == 46 {
		kA = bb
		bY = d
		goto bV
	}
	if aT != 59 {
		P = bb
		Q = d
		goto k
	}
	am = bb
	goto o
iW:
	if aT != 39 {
		P = bb
		Q = d
		goto k
	}
	am = bb
	goto o
iI:
	if bc == 39 {
		a7 = a1
		goto v
	}
	if bc != 59 {
		P = a1
		Q = d
		goto k
	}
	a7 = a1
	goto v
iC:
	if uint32(a2) <= 92 {
		dY = a2
		cD = aB
		cE = bY
		goto af
	}
	if a2 != 125 {
		P = aB
		Q = bY
		goto k
	}
	am = aB
	goto o
iB:
	if !(uint32(a2) <= 13) {
		e7 = a2
		cC = aB
		e8 = bY
		goto bU
	}
	switch a2 - 10 {
	case 0, 3:
		am = aB
		goto o
	default:
		P = aB
		Q = bY
		goto k
	}
iD:
	if a2 != 39 {
		P = aB
		Q = bY
		goto k
	}
	am = aB
	goto o
iz:
	if e7 != 34 {
		P = cC
		Q = e8
		goto k
	}
	am = cC
	goto o
fS:
	aU = 5
	gS = bj
	gU = 1
	bZ = aU
	cK = gS
	kF = gU
	goto S
iX:
	aU = 4
	d0 = kH
	bZ = aU
	gT = d0
	goto S
ac:
	aU = 1
	b0 = d2
	bZ = aU
	bj = b0
	goto S
fT:
	gV = bj + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = gV
	if uint32(l) < uint32(gV) {
		goto f
	}
	d2 = gV
	goto ac
iY:
	if uint32((dZ-60)&255) < 33 {
		goto iX
	}
	aD = bj
	goto r
fR:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[21]))))
	if q9&8 != 0 {
		d2 = bj
		goto ac
	}
	if uint32(dZ) < 35 {
		aD = bj
		goto r
	}
	kH = 1
	if 37 <= uint32(dZ) {
		goto iY
	}
	aU = 3
	d0 = kH
	bZ = aU
	gT = d0
	goto S
fQ:
	d1 = bj + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = d1
	*(*int32)(unsafe.Add(a, _consts[10])) = d1
	if uint32(l) < uint32(d1) {
		goto f
	}
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	aU = 2
	b0 = d1
	gR = q8
	bZ = aU
	bj = b0
	dZ = gR
	goto S
fP:
	cL = bj + 1
iZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = cL
	if uint32(l) < uint32(cL) {
		goto f
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if base.B2i32(kG != 92)&base.B2i32(kG != 36) != 0 {
		d2 = cL
		goto ac
	}
	cL = cL + 1
	goto iZ
i0:
	aU = 0
	b0 = cM
	bZ = aU
	bj = b0
	goto S
fU:
	if e9 == 92 {
		goto i0
	}
	if e9 != 0 {
		d2 = cM
		goto ac
	}
	goto fV
fW:
	a7 = cK
	goto v
fE:
	fa = fa + 1
	goto fD
br:
	*(*int32)(unsafe.Add(a, _consts[10])) = gZ
	cN = gZ - c
	*(*int32)(unsafe.Add(a, _consts[15])) = cN
	kP = cN&-8 + 24
	rg = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if rg == 1 {
		goto i1
	}
	m.StepsLeft = b - 1
	rj = Fn4978(m, kP)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	kQ = 22
	b2 = rj
i2:
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = kQ
	*(*int32)(unsafe.Add(a, uint32(b2))) = 1
	fd = b2 + 16
	if cN != 0 {
		goto i3
	}
i4:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	g0 = fd + cN
	rl = 0
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(rl)
	a3 = fd
	cO = fd
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cO) < uint32(g0) {
		goto i5
	}
	kU = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(kU)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = kU
	G = 268
	goto h
i6:
	gZ = aV + fc - 1
	goto br
an:
	goto i6
fA:
	if uint32(l) <= uint32(b1) {
		aV = b1
		goto R
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if rd != 123 {
		aV = b1
		goto R
	}
	fc = gY
	goto an
i1:
	m.StepsLeft = b - 1
	rh = Fn4928(m, kP)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	kQ = 150
	b2 = rh
	goto i2
i3:
	base.MemoryCopy(m, fd, c, cN)
	goto i4
i5:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if kR == 92 {
		goto i7
	}
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(kR)
	d3 = cO
	g2 = a3 + 1
bY:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	switch rq - 10 {
	case 0:
		goto bZ
	default:
	case 3:
		goto i8
	}
b0:
	a3 = g2
	cO = d3 + 1
	goto bX
i7:
	cP = cO + 1
	if uint32(g0) <= uint32(cP) {
		goto i9
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	switch g1 - 34 {
	case 0, 2:
		goto ja
	case 1:
		goto b1
	default:
	}
	if g1 != 92 {
		goto b1
	}
ja:
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(g1)
	kS = *(*int32)(unsafe.Add(a, uint32(o)))
	rn = *(*int32)(unsafe.Add(a, uint32(kS)+12))
	kT = 1
	*(*int32)(unsafe.Add(a, uint32(kS)+12)) = rn - kT
	d3 = cP
	g2 = a3 + kT
	goto bY
i9:
	rm = 92
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(rm)
	a3 = a3 + 1
	cO = cP
	goto bX
b1:
	ro = 92
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(ro)
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(a3)+1)) = uint8(rp)
	d3 = cP
	g2 = a3 + 2
	goto bY
bZ:
	rs = 12628488
	rt = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = rt + 1
	goto b0
i8:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+1)))
	if rr == 10 {
		goto b0
	}
	goto bZ
fz:
	if 9 <= uint32(d4) {
		goto jb
	}
jc:
	g6 = bE
b2:
	fL = g6
	goto ai
fx:
	kY = 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kY
	*(*int32)(unsafe.Add(a, _consts[10])) = c + kY
	goto f
b3:
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = kX
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	if b3 != 0 {
		goto jd
	}
je:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	rC = 0
	*(*uint8)(unsafe.Add(a, uint32(bF+b3+16))) = uint8(rC)
	G = 259
	goto h
jf:
	m.StepsLeft = b - 1
	rA = Fn4978(m, kW)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	kX = 22
	bF = rA
	goto b3
fw:
	kV = 0
	g3 = kV
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = g3 + (c + 1)
	*(*int32)(unsafe.Add(a, _consts[10])) = g4
	if uint32(l) < uint32(g4) {
		bh = kV
		goto w
	}
	b3 = g3 + 1
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(rv)+uint32(_consts[20]))))
	if rw&64 != 0 {
		g3 = b3
		goto jg
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = b3
	kW = b3&-8 + 24
	rx = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if rx != 1 {
		goto jf
	}
	m.StepsLeft = b - 1
	ry = Fn4928(m, kW)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	kX = 150
	bF = ry
	goto b3
jd:
	base.MemoryCopy(m, bF+16, c, b3)
	goto je
b4:
	k0 = kZ + bE
	*(*int32)(unsafe.Add(a, _consts[10])) = k0
	g6 = k0
	goto b2
jh:
	g5 = bE + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = g5
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	if rD != 10 {
		g6 = g5
		goto b2
	}
	kZ = 2
	goto b4
jb:
	if uint32(d4) < 11 {
		kZ = 1
		goto b4
	}
	if d4 == 13 {
		goto jh
	}
	goto jc
aV:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = hE - c
	goto A
b5:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = me - c
	sY = 12628488
	sZ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = sZ + 1
	goto A
aN:
	md = hD + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = md
	me = md
	goto b5
aq:
	c1 = d5 - 16
	*(*int32)(unsafe.Add(a, _consts[15])) = c1
	sQ = *(*int32)(unsafe.Add(a, _consts[17]))
	if sQ == 2 {
		goto ji
	}
	mb = c1&-8 + 24
	sS = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if sS == 1 {
		goto jj
	}
	m.StepsLeft = b - 1
	sV = Fn4978(m, mb)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	mc = 22
	bI = sV
jk:
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = mc
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	if c1 != 0 {
		goto jl
	}
jm:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	sX = 0
	*(*uint8)(unsafe.Add(a, uint32(d5+bI))) = uint8(sX)
jn:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	G = 263
	goto h
q:
	ca = ax - c
	*(*int32)(unsafe.Add(a, _consts[15])) = ca
	sI = *(*int32)(unsafe.Add(a, _consts[17]))
	if sI == 2 {
		goto jo
	}
	l8 = ca&-8 + 24
	sK = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if sK == 1 {
		goto jp
	}
	m.StepsLeft = b - 1
	sN = Fn4978(m, l8)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	l9 = 22
	cb = sN
jq:
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = l9
	*(*int32)(unsafe.Add(a, uint32(cb))) = 1
	ma = cb + 16
	if ca != 0 {
		goto jr
	}
js:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	sP = 0
	*(*uint8)(unsafe.Add(a, uint32(ca+ma))) = uint8(sP)
jt:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	G = 261
	goto h
c:
	sz = *(*int32)(unsafe.Add(a, _consts[10]))
	b8 = sz - c
	*(*int32)(unsafe.Add(a, _consts[15])) = b8
	sA = *(*int32)(unsafe.Add(a, _consts[17]))
	if sA == 2 {
		goto ju
	}
	l5 = b8&-8 + 24
	sC = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if sC == 1 {
		goto jv
	}
	m.StepsLeft = b - 1
	sF = Fn4978(m, l5)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	l6 = 22
	b9 = sF
jw:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(b9))) = 1
	l7 = b9 + 16
	if b8 != 0 {
		goto jx
	}
jy:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	sH = 0
	*(*uint8)(unsafe.Add(a, uint32(b8+l7))) = uint8(sH)
jz:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	G = 260
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[15])) = al - c
	l2 = 2
	ss = *(*int32)(unsafe.Add(a, _consts[17]))
	if ss != l2 {
		goto jA
	}
	l4 = l2
jB:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l4
	G = 271
	goto h
y:
	*(*int32)(unsafe.Add(a, _consts[15])) = be - c
	sl = *(*int32)(unsafe.Add(a, _consts[17]))
	if sl != 2 {
		goto jC
	}
	l1 = 3
jD:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l1
	G = 270
	goto h
z:
	*(*int32)(unsafe.Add(a, _consts[15])) = bd - c
	se = *(*int32)(unsafe.Add(a, _consts[17]))
	if se != 2 {
		goto jE
	}
	lZ = 1
jF:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = lZ
	G = 272
	goto h
b6:
	ea = lR
	eb = lS
	ec = lT
	ed = 3
	goto am
b7:
	lR = lP
	lS = lQ
	lT = 1
	goto b6
b8:
	ad = lO + 1
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ad
	*(*int32)(unsafe.Add(a, _consts[10])) = ad
	if uint32(l) < uint32(ad) {
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if uint32(aw) <= 47 {
		goto jH
	}
	if 93 < uint32(aw) {
		goto jI
	}
	if 59 < uint32(aw) {
		goto jJ
	}
	if uint32(aw) < 58 {
		ad = ad + 1
		goto jG
	}
	if aw != 59 {
		T = ad
		U = bk
		V = d
		goto n
	}
	ax = ad
	goto q
b9:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = lN - c
	rY = 12628488
	rZ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = rZ + 1
	goto A
ca:
	lM = lL + d7 - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = lM
	lN = lM
	goto b9
jK:
	cU = rW + 1
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cU
	*(*int32)(unsafe.Add(a, _consts[10])) = cU
	if uint32(l) < uint32(cU) {
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	lK = cU + 1
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[23]))))
	if rX&32 != 0 {
		cU = lK
		goto jL
	}
	bu = lK - 1
	if uint32(ar) <= 41 {
		goto jM
	}
	if uint32(ar) <= 93 {
		goto jN
	}
	if uint32(ar) <= 124 {
		goto jO
	}
	if ar != 126 {
		T = bu
		U = j
		V = k
		goto n
	}
	goto c
b:
	ea = e
	eb = f
	ec = g
	ed = 2
	goto am
g:
	e = p
	f = q
	g = 2
	goto b
cb:
	if lJ == 59 {
		goto c
	}
	e = c
	f = 60
	g = 2
	goto b
cc:
	e = c
	f = 96
	g = 2
	goto b
cd:
	if lI != 123 {
		goto c
	}
	e = c
	f = 123
	g = 2
	goto b
E:
	e = a5
	f = ak
	g = 4
	goto b
e:
	rW = *(*int32)(unsafe.Add(a, _consts[10]))
	goto jK
T:
	a5 = bH + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = a5
	*(*int32)(unsafe.Add(a, _consts[10])) = a5
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[23]))))
	if rV&32 != 0 {
		j = ak
		k = d
		goto e
	}
	if uint32(ak) <= 41 {
		goto jP
	}
	if uint32(ak) <= 93 {
		goto jQ
	}
	if uint32(ak) <= 124 {
		goto jR
	}
	if ak != 126 {
		goto E
	}
	be = a5
	goto y
ce:
	lE = c + 2
	*(*int32)(unsafe.Add(a, _consts[19])) = lE
	*(*int32)(unsafe.Add(a, _consts[10])) = lE
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(E) <= 61 {
		goto jS
	}
	if uint32(E) <= 96 {
		goto jT
	}
	if uint32(E) <= 123 {
		goto jU
	}
	lF = 2
	if E == 125 {
		e = c
		f = E
		g = lF
		goto b
	}
	if uint32(E) < 127 {
		goto c
	}
	e = c
	f = E
	g = lF
	goto b
cf:
	fs = c + 2
	*(*int32)(unsafe.Add(a, _consts[19])) = fs
	*(*int32)(unsafe.Add(a, _consts[10])) = fs
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(D) <= 61 {
		goto jV
	}
	if uint32(D) <= 96 {
		goto jW
	}
	if uint32(D) <= 123 {
		goto jX
	}
	lD = 2
	if D == 125 {
		e = c
		f = D
		g = lD
		goto b
	}
	if uint32(D) < 127 {
		goto c
	}
	e = c
	f = D
	g = lD
	goto b
t:
	e = aH
	f = aI
	g = 3
	goto b
jY:
	cS = fr + 1
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = cS
	if uint32(l) < uint32(cS) {
		goto f
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if base.B2i32(lC != 32)&base.B2i32(lC != 9) != 0 {
		al = cS
		goto p
	}
	cS = cS + 1
	goto jZ
j0:
	if uint32(R) <= 93 {
		goto j1
	}
	if uint32(R) <= 124 {
		goto j2
	}
	if R != 126 {
		aH = aj
		aI = R
		goto t
	}
	al = aj
	goto p
j3:
	lB = 3
	if uint32(lB) <= uint32((R-35)&255) {
		al = aj
		goto p
	}
	e = aj
	f = R
	g = lB
	goto b
ar:
	goto jY
as:
	aj = d9 + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aj
	*(*int32)(unsafe.Add(a, _consts[10])) = aj
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+1)))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[23]))))
	if rU&32 != 0 {
		j = R
		k = fq
		goto e
	}
	if 41 < uint32(R) {
		goto j0
	}
	if uint32(R) <= 12 {
		goto j4
	}
	if 32 < uint32(R) {
		goto j3
	}
	if R == 13 {
		al = aj
		goto p
	}
	if R != 32 {
		aH = aj
		aI = R
		goto t
	}
	fr = aj
	goto ar
at:
	fp = aC + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = fp
	*(*int32)(unsafe.Add(a, _consts[10])) = fp
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if uint32(C) <= 61 {
		goto j5
	}
	if uint32(C) <= 96 {
		goto j6
	}
	if uint32(C) <= 123 {
		goto j7
	}
	lA = 2
	if C == 125 {
		e = aC
		f = C
		g = lA
		goto b
	}
	if uint32(C) < 127 {
		goto c
	}
	e = aC
	f = C
	g = lA
	goto b
cg:
	aG = c + 3
	*(*int32)(unsafe.Add(a, _consts[19])) = aG
	*(*int32)(unsafe.Add(a, _consts[10])) = aG
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(B) <= 61 {
		goto j8
	}
	if uint32(B) <= 96 {
		goto j9
	}
	if uint32(B) <= 123 {
		goto ka
	}
	if B == 125 {
		e = aG
		f = B
		g = ab
		goto b
	}
	if uint32(B) < 127 {
		goto c
	}
	e = aG
	f = B
	g = ab
	goto b
ch:
	lx = c + 3
	*(*int32)(unsafe.Add(a, _consts[19])) = lx
	*(*int32)(unsafe.Add(a, _consts[10])) = lx
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(A) <= 61 {
		goto kb
	}
	if uint32(A) <= 96 {
		goto kc
	}
	if uint32(A) <= 123 {
		goto kd
	}
	ly = 2
	if A == 125 {
		e = c
		f = A
		g = ly
		goto b
	}
	if uint32(A) < 127 {
		goto c
	}
	e = c
	f = A
	g = ly
	goto b
ke:
	ea = fl
	eb = hd
	ec = d
	ed = 1
	goto am
kf:
	if u == 10 {
		al = ac
		goto p
	}
	fr = ac
	goto ar
ci:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	G = 259
	goto h
kg:
	lu = bG&-8 + 24
	rN = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if rN == 1 {
		goto kh
	}
	m.StepsLeft = b - 1
	rQ = Fn4978(m, lu)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	lv = 22
	b4 = rQ
ki:
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = lv
	*(*int32)(unsafe.Add(a, uint32(b4))) = 1
	lw = b4 + 16
	if bG != 0 {
		goto kj
	}
kk:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	rS = 0
	*(*uint8)(unsafe.Add(a, uint32(lw+bG))) = uint8(rS)
	goto ci
cj:
	fo = c + 2
	*(*int32)(unsafe.Add(a, _consts[19])) = fo
	*(*int32)(unsafe.Add(a, _consts[10])) = fo
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(z) <= 61 {
		goto kl
	}
	if uint32(z) <= 96 {
		goto km
	}
	if uint32(z) <= 123 {
		goto kn
	}
	lt = 2
	if z == 125 {
		e = c
		f = z
		g = lt
		goto b
	}
	if uint32(z) < 127 {
		goto c
	}
	e = c
	f = z
	g = lt
	goto b
ko:
	if uint32(v) <= 96 {
		goto kp
	}
	if uint32(v) <= 123 {
		goto kq
	}
	ls = 2
	if v == 125 {
		e = c
		f = v
		g = ls
		goto b
	}
	if uint32(v) < 127 {
		goto c
	}
	e = c
	f = v
	g = ls
	goto b
kr:
	if uint32(v) <= 57 {
		goto ks
	}
	switch v - 59 {
	case 0, 2:
		goto c
	default:
		e = c
		f = v
		g = 2
		goto b
	}
kt:
	if base.B2i32(v == 13)|base.B2i32(32 <= uint32(v)) != 0 {
		goto c
	}
	p = c
	q = v
	goto g
ck:
	ac = c + 2
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	*(*int32)(unsafe.Add(a, _consts[10])) = ac
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(u) <= 60 {
		goto ku
	}
	if uint32(u) <= 95 {
		goto kv
	}
	if uint32(u) <= 122 {
		goto kw
	}
	if uint32(u) <= 124 {
		goto kx
	}
	if u != 126 {
		aH = ac
		aI = u
		goto t
	}
	al = ac
	goto p
cl:
	lr = c + 2
	*(*int32)(unsafe.Add(a, _consts[19])) = lr
	*(*int32)(unsafe.Add(a, _consts[10])) = lr
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(y) <= 61 {
		goto ky
	}
	if uint32(y) <= 96 {
		goto kz
	}
	if uint32(y) <= 123 {
		goto kA
	}
	if y == 125 {
		e = c
		f = y
		g = ab
		goto b
	}
	if uint32(y) < 127 {
		goto c
	}
	e = c
	f = y
	g = ab
	goto b
kB:
	*(*int32)(unsafe.Add(a, _consts[10])) = d7
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if rM != 10 {
		lN = d7
		goto b9
	}
	lL = 2
	goto ca
kC:
	if fg != 123 {
		T = d8
		U = d
		V = d
		goto n
	}
	goto V
fn:
	lp = c + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = lp
	*(*int32)(unsafe.Add(a, _consts[10])) = lp
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(x) <= 61 {
		goto kD
	}
	if uint32(x) <= 96 {
		goto kE
	}
	if uint32(x) <= 123 {
		goto kF
	}
	lq = 2
	if x == 125 {
		e = c
		f = x
		g = lq
		goto b
	}
	if uint32(x) < 127 {
		goto c
	}
	e = c
	f = x
	g = lq
	goto b
fm:
	ln = c + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = ln
	*(*int32)(unsafe.Add(a, _consts[10])) = ln
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(w) <= 61 {
		goto kG
	}
	if uint32(w) <= 96 {
		goto kH
	}
	if uint32(w) <= 123 {
		goto kI
	}
	lo = 2
	if w == 125 {
		e = c
		f = w
		g = lo
		goto b
	}
	if uint32(w) < 127 {
		goto c
	}
	e = c
	f = w
	g = lo
	goto b
fl:
	fn = c + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = fn
	*(*int32)(unsafe.Add(a, _consts[10])) = fn
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(t) <= 69 {
		goto kJ
	}
	if uint32(t) <= 101 {
		goto kK
	}
	if uint32(t) <= 122 {
		goto kL
	}
	if uint32(t) <= 124 {
		lI = t
		goto cd
	}
	if t == 126 {
		goto c
	}
	p = c
	q = t
	goto g
fk:
	lf = c + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = lf
	*(*int32)(unsafe.Add(a, _consts[10])) = lf
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(s) <= 78 {
		goto kM
	}
	if uint32(s) <= 110 {
		goto kN
	}
	if 122 < uint32(s) {
		goto kO
	}
	if s == 111 {
		goto ck
	}
	if s != 117 {
		j = s
		k = d
		goto e
	}
kP:
	lj = c + 2
	*(*int32)(unsafe.Add(a, _consts[19])) = lj
	*(*int32)(unsafe.Add(a, _consts[10])) = lj
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 61 < uint32(v) {
		goto ko
	}
	if 34 < uint32(v) {
		goto kr
	}
	if 10 < uint32(v) {
		goto kt
	}
	if 8 <= uint32((v-1)&255) {
		goto c
	}
	p = c
	q = v
	goto g
fj:
	lc = c + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = lc
	*(*int32)(unsafe.Add(a, _consts[10])) = lc
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(H) <= 60 {
		goto kQ
	}
	if uint32(H) <= 95 {
		goto kR
	}
	if uint32(H) <= 123 {
		goto kS
	}
	le = 2
	if H == 125 {
		e = c
		f = H
		g = le
		goto b
	}
	if uint32(H) < 127 {
		goto c
	}
	e = c
	f = H
	g = le
	goto b
fi:
	lb = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = lb
	*(*int32)(unsafe.Add(a, _consts[15])) = lb
	*(*int32)(unsafe.Add(a, _consts[10])) = c
	goto A
kT:
	if 11 <= uint32(k6) {
		goto kB
	}
	lL = 1
	goto ca
fh:
	cQ = c + 1
kU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cQ
	*(*int32)(unsafe.Add(a, _consts[10])) = cQ
	if uint32(l) < uint32(cQ) {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	la = cQ + 1
	if 245 < uint32((aq-58)&255) {
		cQ = la
		goto kU
	}
	av = la - 1
	if uint32(aq) <= 45 {
		goto kV
	}
	if uint32(aq) <= 93 {
		goto kW
	}
	if uint32(aq) <= 124 {
		goto kX
	}
	if aq != 126 {
		T = av
		U = d
		V = d
		goto n
	}
	ax = av
	goto q
fg:
	fl = c + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = fl
	*(*int32)(unsafe.Add(a, _consts[10])) = fl
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 10 <= uint32((hd-48)&255) {
		goto ke
	}
	lO = fl
	bk = hd
	goto b8
ff:
	fh = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = fh
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if rG == 39 {
		hE = fh
		goto aV
	}
	k8 = 0
	fi = k8
kY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = fi + c + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = hb
	if uint32(l) < uint32(hb) {
		bh = k8
		goto w
	}
	fj = fi + 1
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	if rH != 39 {
		fi = fj
		goto kY
	}
	hc = fi + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = hc
	k9 = fj + c
	*(*int32)(unsafe.Add(a, _consts[10])) = k9 + 2
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if rI != 39 {
		fk = c
		bG = hc
		goto cm
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(k9+1))))
	if rJ != 39 {
		fk = c
		bG = hc
		goto cm
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = fj
	*(*int32)(unsafe.Add(a, _consts[13])) = fh
	fk = fh
	bG = fj
cm:
	rK = *(*int32)(unsafe.Add(a, _consts[17]))
	if rK != 2 {
		goto kg
	}
	m.StepsLeft = b - 1
	Fn1434(m, o, 259, fk, bG)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	goto ci
fe:
	d8 = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = d8
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 92 < uint32(fg) {
		goto kC
	}
	if fg == 0 {
		hE = d8
		goto aV
	}
	if fg != 92 {
		T = d8
		U = d
		V = d
		goto n
	}
	ea = d8
	eb = d
	ec = d
	ed = 4
	goto am
fd:
	ff = 1
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = ff + c
	*(*int32)(unsafe.Add(a, _consts[10])) = ha
	if uint32(l) < uint32(ha) {
		goto f
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if base.B2i32(k7 != 32)&base.B2i32(k7 != 9) == 0 {
		goto k0
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ff
	rF = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	G = rF
	goto h
bn:
	g9 = g8 + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = g9
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(g8)+1)))
	if rE == 10 {
		hD = g9
		goto aN
	}
	me = g9
	goto b5
k1:
	if bt != 13 {
		goto aq
	}
	g8 = fe
	goto bn
bp:
	d6 = k5 + 1
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = d6
	if uint32(l) < uint32(d6) {
		goto f
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	d7 = d6 + 1
	switch k6 - 10 {
	case 0, 3:
		goto kT
	default:
		d6 = d7
		goto k2
	}
k3:
	if bt != 59 {
		goto aq
	}
	k5 = fe
	goto bp
bo:
	k4 = k3 + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = k4
	in = k4
	goto aA
k4:
	fe = k1 - 16
	if uint32(bt) <= 13 {
		goto k5
	}
	if 34 < uint32(bt) {
		goto k3
	}
	if bt != 34 {
		goto aq
	}
	k3 = fe
	goto bo
fb:
	d5 = 17
k6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = d5 + c
	g7 = k1 - 16
	*(*int32)(unsafe.Add(a, _consts[10])) = g7
	if uint32(l) < uint32(g7) {
		goto f
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if base.B2i32(bt != 32)&base.B2i32(bt != 9) != 0 {
		goto k4
	}
	d5 = d5 + 1
	goto k6
fc:
	k2 = c + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = k2
	hE = k2
	goto aV
k5:
	if uint32(bt) < 9 {
		goto aq
	}
	if 11 <= uint32(bt) {
		goto k1
	}
	hD = fe
	goto aN
k0:
	ff = ff + 1
	goto kZ
kV:
	if uint32(aq) <= 31 {
		goto k7
	}
	if uint32(aq) <= 36 {
		goto k8
	}
	if base.B2i32(aq == 37)|base.B2i32(41 < uint32(aq)) != 0 {
		T = av
		U = d
		V = d
		goto n
	}
	ax = av
	goto q
k7:
	if uint32(aq) <= 10 {
		goto k9
	}
	if aq != 13 {
		T = av
		U = d
		V = d
		goto n
	}
	ax = av
	goto q
k9:
	if uint32((aq-1)&255) < 8 {
		T = av
		U = d
		V = d
		goto n
	}
	ax = av
	goto q
k8:
	if uint32(aq) < 35 {
		ax = av
		goto q
	}
	if aq != 36 {
		T = av
		U = d
		V = d
		goto n
	}
	lP = av
	lQ = d
	goto b7
kW:
	if uint32(aq) <= 59 {
		goto la
	}
	if aq != 61 {
		T = av
		U = d
		V = d
		goto n
	}
	ax = av
	goto q
la:
	if aq == 46 {
		lO = av
		bk = d
		goto b8
	}
	if aq != 59 {
		T = av
		U = d
		V = d
		goto n
	}
	ax = av
	goto q
kX:
	if aq == 94 {
		ax = av
		goto q
	}
	if aq != 124 {
		T = av
		U = d
		V = d
		goto n
	}
	ax = av
	goto q
kQ:
	if uint32(H) <= 34 {
		goto lb
	}
	if uint32(H) <= 47 {
		goto lc
	}
	if uint32(H) < 58 {
		j = H
		k = d
		goto e
	}
	if H == 59 {
		goto c
	}
	p = c
	q = H
	goto g
lb:
	if uint32(H) <= 10 {
		goto ld
	}
	if base.B2i32(H == 13)|base.B2i32(32 <= uint32(H)) != 0 {
		goto c
	}
	p = c
	q = H
	goto g
ld:
	if 8 <= uint32((H-1)&255) {
		goto c
	}
	p = c
	q = H
	goto g
lc:
	if uint32((H-38)&255) < 4 {
		goto c
	}
	p = c
	q = H
	goto g
kR:
	if uint32(H) <= 65 {
		goto le
	}
	if uint32(H) < 91 {
		j = H
		k = d
		goto e
	}
	if uint32(H) < 94 {
		p = c
		q = H
		goto g
	}
	if H != 95 {
		goto c
	}
	j = H
	k = d
	goto e
le:
	ld = 2
	switch H - 61 {
	case 0:
		goto c
	default:
		e = c
		f = H
		g = ld
		goto b
	case 4:
		ab = ld
		goto cl
	}
kS:
	fm = 2
	if H == 96 {
		goto lf
	}
	if uint32(H) < 98 {
		ab = fm
		goto cl
	}
	he = 123
	if base.B2i32(H == he) == 0 {
		j = he
		k = fm
		goto e
	}
	e = c
	f = he
	g = fm
	goto b
lf:
	e = c
	f = 96
	g = fm
	goto b
kM:
	if uint32(s) <= 37 {
		goto lg
	}
	if uint32(s) <= 58 {
		goto lh
	}
	if uint32(s) <= 60 {
		lJ = s
		goto cb
	}
	if s == 61 {
		goto c
	}
	if uint32(s) < 65 {
		p = c
		q = s
		goto g
	}
	j = s
	k = d
	goto e
lg:
	if uint32(s) <= 12 {
		goto li
	}
	lh = 2
	li = s - 13
	if 21 < uint32(li) {
		e = c
		f = s
		g = lh
		goto b
	}
	if int32(1)<<(uint(li)%32)&3670017 != 0 {
		goto c
	}
	e = c
	f = s
	g = lh
	goto b
li:
	lg = 2
	if 10 < uint32(s) {
		e = c
		f = s
		g = lg
		goto b
	}
	if int32(1)<<(uint(s)%32)&1537 != 0 {
		goto c
	}
	e = c
	f = s
	g = lg
	goto b
lh:
	if uint32(s) < 42 {
		goto c
	}
	hf = 2
	if uint32(s) < 48 {
		e = c
		f = s
		g = hf
		goto b
	}
	if s != 58 {
		j = s
		k = hf
		goto e
	}
	e = c
	f = s
	g = hf
	goto b
kO:
	if uint32(s) <= 124 {
		lI = s
		goto cd
	}
	if s == 126 {
		goto c
	}
	p = c
	q = s
	goto g
kN:
	if uint32(s) <= 90 {
		goto lj
	}
	if uint32(s) <= 94 {
		goto lk
	}
	if s != 96 {
		j = s
		k = d
		goto e
	}
	goto cc
lj:
	if s == 79 {
		goto ck
	}
	if s == 85 {
		goto kP
	}
	j = s
	k = d
	goto e
lk:
	if s == 94 {
		goto c
	}
	p = c
	q = s
	goto g
kJ:
	if uint32(t) <= 37 {
		goto ll
	}
	if uint32(t) <= 58 {
		goto lm
	}
	if uint32(t) <= 60 {
		lJ = t
		goto cb
	}
	if t == 61 {
		goto c
	}
	if uint32(t) < 65 {
		p = c
		q = t
		goto g
	}
	j = t
	k = d
	goto e
ll:
	if uint32(t) <= 12 {
		goto ln
	}
	ll = 2
	lm = t - 13
	if 21 < uint32(lm) {
		e = c
		f = t
		g = ll
		goto b
	}
	if int32(1)<<(uint(lm)%32)&3670017 != 0 {
		goto c
	}
	e = c
	f = t
	g = ll
	goto b
ln:
	lk = 2
	if 10 < uint32(t) {
		e = c
		f = t
		g = lk
		goto b
	}
	if int32(1)<<(uint(t)%32)&1537 != 0 {
		goto c
	}
	e = c
	f = t
	g = lk
	goto b
lm:
	if uint32(t) < 42 {
		goto c
	}
	hg = 2
	if uint32(t) < 48 {
		e = c
		f = t
		g = hg
		goto b
	}
	if t != 58 {
		j = t
		k = hg
		goto e
	}
	e = c
	f = t
	g = hg
	goto b
kK:
	if uint32(t) <= 90 {
		goto lo
	}
	if uint32(t) <= 94 {
		goto lp
	}
	if t == 96 {
		goto cc
	}
	j = t
	k = d
	goto e
lo:
	if t == 70 {
		goto cj
	}
	if t == 78 {
		bH = fn
		goto T
	}
	j = t
	k = d
	goto e
lp:
	if t == 94 {
		goto c
	}
	p = c
	q = t
	goto g
kL:
	if t == 102 {
		goto cj
	}
	if t != 110 {
		j = t
		k = d
		goto e
	}
	bH = fn
	goto T
kG:
	if uint32(w) <= 34 {
		goto lq
	}
	if uint32(w) <= 57 {
		goto lr
	}
	switch w - 59 {
	case 0, 2:
		goto c
	default:
		e = c
		f = w
		g = 2
		goto b
	}
lq:
	if uint32(w) <= 10 {
		goto ls
	}
	if base.B2i32(w == 13)|base.B2i32(32 <= uint32(w)) != 0 {
		goto c
	}
	p = c
	q = w
	goto g
ls:
	if 8 <= uint32((w-1)&255) {
		goto c
	}
	p = c
	q = w
	goto g
lr:
	hh = 2
	if uint32(w) < 38 {
		e = c
		f = w
		g = hh
		goto b
	}
	if uint32(w) < 42 {
		goto c
	}
	if 48 <= uint32(w) {
		j = w
		k = hh
		goto e
	}
	e = c
	f = w
	g = hh
	goto b
kH:
	if uint32(w) <= 90 {
		goto lt
	}
	hi = 2
	if uint32(w) < 94 {
		e = c
		f = w
		g = hi
		goto b
	}
	switch w - 94 {
	case 0:
		goto c
	default:
		j = w
		k = hi
		goto e
	case 2:
		e = c
		f = w
		g = hi
		goto b
	}
lt:
	if uint32(w) < 65 {
		p = c
		q = w
		goto g
	}
	if w != 82 {
		j = w
		k = d
		goto e
	}
	goto ce
kI:
	if w == 114 {
		goto ce
	}
	if w == 123 {
		p = c
		q = w
		goto g
	}
	j = w
	k = d
	goto e
kD:
	if uint32(x) <= 34 {
		goto lu
	}
	if uint32(x) <= 57 {
		goto lv
	}
	switch x - 59 {
	case 0, 2:
		goto c
	default:
		e = c
		f = x
		g = 2
		goto b
	}
lu:
	if uint32(x) <= 10 {
		goto lw
	}
	if base.B2i32(x == 13)|base.B2i32(32 <= uint32(x)) != 0 {
		goto c
	}
	p = c
	q = x
	goto g
lw:
	if 8 <= uint32((x-1)&255) {
		goto c
	}
	p = c
	q = x
	goto g
lv:
	hj = 2
	if uint32(x) < 38 {
		e = c
		f = x
		g = hj
		goto b
	}
	if uint32(x) < 42 {
		goto c
	}
	if 48 <= uint32(x) {
		j = x
		k = hj
		goto e
	}
	e = c
	f = x
	g = hj
	goto b
kE:
	if uint32(x) <= 90 {
		goto lx
	}
	hk = 2
	if uint32(x) < 94 {
		e = c
		f = x
		g = hk
		goto b
	}
	switch x - 94 {
	case 0:
		goto c
	default:
		j = x
		k = hk
		goto e
	case 2:
		e = c
		f = x
		g = hk
		goto b
	}
lx:
	if uint32(x) < 65 {
		p = c
		q = x
		goto g
	}
	if x != 69 {
		j = x
		k = d
		goto e
	}
	goto cf
kF:
	if x == 101 {
		goto cf
	}
	if x == 123 {
		p = c
		q = x
		goto g
	}
	j = x
	k = d
	goto e
ky:
	if uint32(y) <= 34 {
		goto ly
	}
	if uint32(y) <= 57 {
		goto lz
	}
	switch y - 59 {
	case 0, 2:
		goto c
	default:
		e = c
		f = y
		g = ab
		goto b
	}
ly:
	if uint32(y) <= 10 {
		goto lA
	}
	if base.B2i32(y == 13)|base.B2i32(32 <= uint32(y)) != 0 {
		goto c
	}
	p = c
	q = y
	goto g
lA:
	if 8 <= uint32((y-1)&255) {
		goto c
	}
	p = c
	q = y
	goto g
lz:
	if uint32(y) < 38 {
		e = c
		f = y
		g = ab
		goto b
	}
	if uint32(y) < 42 {
		goto c
	}
	if 48 <= uint32(y) {
		j = y
		k = ab
		goto e
	}
	e = c
	f = y
	g = ab
	goto b
kz:
	if uint32(y) <= 90 {
		goto lB
	}
	if uint32(y) < 94 {
		e = c
		f = y
		g = ab
		goto b
	}
	switch y - 94 {
	case 0:
		goto c
	default:
		j = y
		k = ab
		goto e
	case 2:
		e = c
		f = y
		g = ab
		goto b
	}
lB:
	if uint32(y) < 65 {
		p = c
		q = y
		goto g
	}
	if y != 76 {
		j = y
		k = ab
		goto e
	}
	goto cg
kA:
	if y == 108 {
		goto cg
	}
	if y == 123 {
		p = c
		q = y
		goto g
	}
	j = y
	k = ab
	goto e
ku:
	if uint32(u) <= 32 {
		goto lC
	}
	if uint32(u) <= 47 {
		goto lD
	}
	if uint32(u) < 58 {
		j = u
		k = d
		goto e
	}
	if u != 59 {
		aH = ac
		aI = u
		goto t
	}
	al = ac
	goto p
lC:
	if uint32(u) <= 10 {
		goto lE
	}
	if u == 13 {
		al = ac
		goto p
	}
	if u != 32 {
		aH = ac
		aI = u
		goto t
	}
	fr = ac
	goto ar
lE:
	if u == 0 {
		al = ac
		goto p
	}
	if 9 <= uint32(u) {
		goto kf
	}
	aH = ac
	aI = u
	goto t
lD:
	if uint32(u) < 35 {
		al = ac
		goto p
	}
	if uint32((u-42)&255) < 252 {
		aH = ac
		aI = u
		goto t
	}
	al = ac
	goto p
kv:
	if uint32(u) <= 78 {
		goto lF
	}
	if uint32(u) < 91 {
		j = u
		k = d
		goto e
	}
	if uint32(u) < 94 {
		aH = ac
		aI = u
		goto t
	}
	if u != 95 {
		al = ac
		goto p
	}
	j = u
	k = d
	goto e
lF:
	if u == 61 {
		al = ac
		goto p
	}
	if uint32(u) < 65 {
		aH = ac
		aI = u
		goto t
	}
	if u == 78 {
		aC = ac
		b5 = d
		goto at
	}
	j = u
	k = d
	goto e
kw:
	if u == 96 {
		aH = ac
		aI = u
		goto t
	}
	if u != 110 {
		j = u
		k = d
		goto e
	}
	aC = ac
	b5 = d
	goto at
kx:
	if u != 123 {
		al = ac
		goto p
	}
	e = ac
	f = 123
	g = 3
	goto b
ks:
	hl = 2
	if uint32(v) < 38 {
		e = c
		f = v
		g = hl
		goto b
	}
	if uint32(v) < 42 {
		goto c
	}
	if 48 <= uint32(v) {
		j = v
		k = hl
		goto e
	}
	e = c
	f = v
	g = hl
	goto b
kp:
	if uint32(v) <= 90 {
		goto lG
	}
	hm = 2
	if uint32(v) < 94 {
		e = c
		f = v
		g = hm
		goto b
	}
	switch v - 94 {
	case 0:
		goto c
	default:
		j = v
		k = hm
		goto e
	case 2:
		e = c
		f = v
		g = hm
		goto b
	}
lG:
	if uint32(v) < 65 {
		p = c
		q = v
		goto g
	}
	if v != 76 {
		j = v
		k = d
		goto e
	}
	goto ch
kq:
	if v == 108 {
		goto ch
	}
	if v == 123 {
		p = c
		q = v
		goto g
	}
	j = v
	k = d
	goto e
kl:
	if uint32(z) <= 34 {
		goto lH
	}
	if uint32(z) <= 57 {
		goto lI
	}
	switch z - 59 {
	case 0, 2:
		goto c
	default:
		e = c
		f = z
		g = 2
		goto b
	}
lH:
	if uint32(z) <= 10 {
		goto lJ
	}
	if base.B2i32(z == 13)|base.B2i32(32 <= uint32(z)) != 0 {
		goto c
	}
	p = c
	q = z
	goto g
lJ:
	if 8 <= uint32((z-1)&255) {
		goto c
	}
	p = c
	q = z
	goto g
lI:
	hn = 2
	if uint32(z) < 38 {
		e = c
		f = z
		g = hn
		goto b
	}
	if uint32(z) < 42 {
		goto c
	}
	if 48 <= uint32(z) {
		j = z
		k = hn
		goto e
	}
	e = c
	f = z
	g = hn
	goto b
km:
	if uint32(z) <= 90 {
		goto lK
	}
	ho = 2
	if uint32(z) < 94 {
		e = c
		f = z
		g = ho
		goto b
	}
	switch z - 94 {
	case 0:
		goto c
	default:
		j = z
		k = ho
		goto e
	case 2:
		e = c
		f = z
		g = ho
		goto b
	}
lK:
	if uint32(z) < 65 {
		p = c
		q = z
		goto g
	}
	if z != 70 {
		j = z
		k = d
		goto e
	}
	d9 = fo
	fq = d
	goto as
kn:
	if z == 102 {
		d9 = fo
		fq = d
		goto as
	}
	if z == 123 {
		p = c
		q = z
		goto g
	}
	j = z
	k = d
	goto e
kh:
	m.StepsLeft = b - 1
	rO = Fn4928(m, lu)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	lv = 150
	b4 = rO
	goto ki
kj:
	base.MemoryCopy(m, lw, fk, bG)
	goto kk
kb:
	if uint32(A) <= 34 {
		goto lL
	}
	if uint32(A) <= 57 {
		goto lM
	}
	switch A - 59 {
	case 0, 2:
		goto c
	default:
		e = c
		f = A
		g = 2
		goto b
	}
lL:
	if uint32(A) <= 10 {
		goto lN
	}
	if base.B2i32(A == 13)|base.B2i32(32 <= uint32(A)) != 0 {
		goto c
	}
	p = c
	q = A
	goto g
lN:
	if 8 <= uint32((A-1)&255) {
		goto c
	}
	p = c
	q = A
	goto g
lM:
	hp = 2
	if uint32(A) < 38 {
		e = c
		f = A
		g = hp
		goto b
	}
	if uint32(A) < 42 {
		goto c
	}
	if 48 <= uint32(A) {
		j = A
		k = hp
		goto e
	}
	e = c
	f = A
	g = hp
	goto b
cn:
	a4 = c + 4
	*(*int32)(unsafe.Add(a, _consts[19])) = a4
	*(*int32)(unsafe.Add(a, _consts[10])) = a4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[23]))))
	if rT&32 != 0 {
		j = ai
		k = d
		goto e
	}
	if uint32(ai) <= 41 {
		goto lO
	}
	if uint32(ai) <= 93 {
		goto lP
	}
	if uint32(ai) <= 124 {
		goto lQ
	}
	if ai == 126 {
		bd = a4
		goto z
	}
J:
	e = a4
	f = ai
	g = 5
	goto b
kc:
	if uint32(A) <= 90 {
		goto lR
	}
	hq = 2
	if uint32(A) < 94 {
		e = c
		f = A
		g = hq
		goto b
	}
	switch A - 94 {
	case 0:
		goto c
	default:
		j = A
		k = hq
		goto e
	case 2:
		e = c
		f = A
		g = hq
		goto b
	}
lR:
	if uint32(A) < 65 {
		p = c
		q = A
		goto g
	}
	if A != 76 {
		j = A
		k = d
		goto e
	}
	goto cn
kd:
	if A == 108 {
		goto cn
	}
	if A == 123 {
		p = c
		q = A
		goto g
	}
	j = A
	k = d
	goto e
lO:
	if uint32(ai) <= 12 {
		goto lS
	}
	if 32 < uint32(ai) {
		goto lT
	}
	if ai == 13 {
		bd = a4
		goto z
	}
	if ai != 32 {
		goto J
	}
lU:
	cR = c + 5
lV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = cR
	if uint32(l) < uint32(cR) {
		goto f
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if base.B2i32(lz != 32)&base.B2i32(lz != 9) != 0 {
		bd = cR
		goto z
	}
	cR = cR + 1
	goto lV
lT:
	if uint32((ai-35)&255) < 3 {
		goto J
	}
	bd = a4
	goto z
lS:
	if uint32(ai) <= 8 {
		goto lW
	}
	if ai == 9 {
		goto lU
	}
	if 10 < uint32(ai) {
		goto J
	}
	bd = a4
	goto z
lW:
	if ai == 0 {
		bd = a4
		goto z
	}
	goto J
lP:
	if uint32(ai) <= 59 {
		goto lX
	}
	if ai != 61 {
		goto J
	}
	bd = a4
	goto z
lX:
	if ai != 59 {
		goto J
	}
	bd = a4
	goto z
lQ:
	if ai == 94 {
		bd = a4
		goto z
	}
	if ai != 124 {
		goto J
	}
	bd = a4
	goto z
j8:
	if uint32(B) <= 34 {
		goto lY
	}
	if uint32(B) <= 57 {
		goto lZ
	}
	switch B - 59 {
	case 0, 2:
		goto c
	default:
		e = aG
		f = B
		g = ab
		goto b
	}
lY:
	if uint32(B) <= 10 {
		goto l0
	}
	if base.B2i32(B == 13)|base.B2i32(32 <= uint32(B)) != 0 {
		goto c
	}
	p = aG
	q = B
	goto g
l0:
	if 8 <= uint32((B-1)&255) {
		goto c
	}
	p = aG
	q = B
	goto g
lZ:
	if uint32(B) < 38 {
		e = aG
		f = B
		g = ab
		goto b
	}
	if uint32(B) < 42 {
		goto c
	}
	if 48 <= uint32(B) {
		j = B
		k = ab
		goto e
	}
	e = aG
	f = B
	g = ab
	goto b
j9:
	if uint32(B) <= 90 {
		goto l1
	}
	if uint32(B) < 94 {
		e = aG
		f = B
		g = ab
		goto b
	}
	switch B - 94 {
	case 0:
		goto c
	default:
		j = B
		k = ab
		goto e
	case 2:
		e = aG
		f = B
		g = ab
		goto b
	}
l1:
	if uint32(B) < 65 {
		p = aG
		q = B
		goto g
	}
	if B == 83 {
		aC = aG
		b5 = ab
		goto at
	}
	j = B
	k = ab
	goto e
ka:
	if B == 115 {
		aC = aG
		b5 = ab
		goto at
	}
	if B == 123 {
		p = aG
		q = B
		goto g
	}
	j = B
	k = ab
	goto e
j5:
	if uint32(C) <= 34 {
		goto l2
	}
	if uint32(C) <= 57 {
		goto l3
	}
	switch C - 59 {
	case 0, 2:
		goto c
	default:
		e = aC
		f = C
		g = 2
		goto b
	}
l2:
	if uint32(C) <= 10 {
		goto l4
	}
	if base.B2i32(C == 13)|base.B2i32(32 <= uint32(C)) != 0 {
		goto c
	}
	p = aC
	q = C
	goto g
l4:
	if 8 <= uint32((C-1)&255) {
		goto c
	}
	p = aC
	q = C
	goto g
l3:
	hr = 2
	if uint32(C) < 38 {
		e = aC
		f = C
		g = hr
		goto b
	}
	if uint32(C) < 42 {
		goto c
	}
	if 48 <= uint32(C) {
		j = C
		k = hr
		goto e
	}
	e = aC
	f = C
	g = hr
	goto b
j6:
	if uint32(C) <= 90 {
		goto l5
	}
	hs = 2
	if uint32(C) < 94 {
		e = aC
		f = C
		g = hs
		goto b
	}
	switch C - 94 {
	case 0:
		goto c
	default:
		j = C
		k = hs
		goto e
	case 2:
		e = aC
		f = C
		g = hs
		goto b
	}
l5:
	if uint32(C) < 65 {
		p = aC
		q = C
		goto g
	}
	if C == 69 {
		d9 = fp
		fq = b5
		goto as
	}
	j = C
	k = b5
	goto e
j7:
	if C == 101 {
		d9 = fp
		fq = b5
		goto as
	}
	if C == 123 {
		p = aC
		q = C
		goto g
	}
	j = C
	k = b5
	goto e
j4:
	if uint32(R) <= 8 {
		goto l6
	}
	if R == 9 {
		fr = aj
		goto ar
	}
	if 11 <= uint32(R) {
		aH = aj
		aI = R
		goto t
	}
	al = aj
	goto p
l6:
	if R != 0 {
		aH = aj
		aI = R
		goto t
	}
	al = aj
	goto p
j1:
	if uint32(R) <= 59 {
		goto l7
	}
	if R != 61 {
		aH = aj
		aI = R
		goto t
	}
	al = aj
	goto p
l7:
	if R != 59 {
		aH = aj
		aI = R
		goto t
	}
	al = aj
	goto p
j2:
	if R == 94 {
		al = aj
		goto p
	}
	if R != 124 {
		aH = aj
		aI = R
		goto t
	}
	al = aj
	goto p
jV:
	if uint32(D) <= 34 {
		goto l8
	}
	if uint32(D) <= 57 {
		goto l9
	}
	switch D - 59 {
	case 0, 2:
		goto c
	default:
		e = c
		f = D
		g = 2
		goto b
	}
l8:
	if uint32(D) <= 10 {
		goto ma
	}
	if base.B2i32(D == 13)|base.B2i32(32 <= uint32(D)) != 0 {
		goto c
	}
	p = c
	q = D
	goto g
ma:
	if 8 <= uint32((D-1)&255) {
		goto c
	}
	p = c
	q = D
	goto g
l9:
	ht = 2
	if uint32(D) < 38 {
		e = c
		f = D
		g = ht
		goto b
	}
	if uint32(D) < 42 {
		goto c
	}
	if 48 <= uint32(D) {
		j = D
		k = ht
		goto e
	}
	e = c
	f = D
	g = ht
	goto b
jW:
	if uint32(D) <= 90 {
		goto mb
	}
	hu = 2
	if uint32(D) < 94 {
		e = c
		f = D
		g = hu
		goto b
	}
	switch D - 94 {
	case 0:
		goto c
	default:
		j = D
		k = hu
		goto e
	case 2:
		e = c
		f = D
		g = hu
		goto b
	}
mb:
	if uint32(D) < 65 {
		p = c
		q = D
		goto g
	}
	if D == 83 {
		bH = fs
		goto T
	}
	j = D
	k = d
	goto e
jX:
	if D == 115 {
		bH = fs
		goto T
	}
	if D == 123 {
		p = c
		q = D
		goto g
	}
	j = D
	k = d
	goto e
jS:
	if uint32(E) <= 34 {
		goto mc
	}
	if uint32(E) <= 57 {
		goto md
	}
	switch E - 59 {
	case 0, 2:
		goto c
	default:
		e = c
		f = E
		g = 2
		goto b
	}
mc:
	if uint32(E) <= 10 {
		goto me
	}
	if base.B2i32(E == 13)|base.B2i32(32 <= uint32(E)) != 0 {
		goto c
	}
	p = c
	q = E
	goto g
me:
	if 8 <= uint32((E-1)&255) {
		goto c
	}
	p = c
	q = E
	goto g
md:
	hv = 2
	if uint32(E) < 38 {
		e = c
		f = E
		g = hv
		goto b
	}
	if uint32(E) < 42 {
		goto c
	}
	if 48 <= uint32(E) {
		j = E
		k = hv
		goto e
	}
	e = c
	f = E
	g = hv
	goto b
co:
	ft = c + 3
	*(*int32)(unsafe.Add(a, _consts[19])) = ft
	*(*int32)(unsafe.Add(a, _consts[10])) = ft
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(F) <= 61 {
		goto mf
	}
	if uint32(F) <= 96 {
		goto mg
	}
	if uint32(F) <= 123 {
		goto mh
	}
	lG = 2
	if F == 125 {
		e = c
		f = F
		g = lG
		goto b
	}
	if uint32(F) < 127 {
		goto c
	}
	e = c
	f = F
	g = lG
	goto b
jT:
	if uint32(E) <= 90 {
		goto mi
	}
	hw = 2
	if uint32(E) < 94 {
		e = c
		f = E
		g = hw
		goto b
	}
	switch E - 94 {
	case 0:
		goto c
	default:
		j = E
		k = hw
		goto e
	case 2:
		e = c
		f = E
		g = hw
		goto b
	}
mi:
	if uint32(E) < 65 {
		p = c
		q = E
		goto g
	}
	if E != 85 {
		j = E
		k = d
		goto e
	}
	goto co
jU:
	if E == 117 {
		goto co
	}
	if E == 123 {
		p = c
		q = E
		goto g
	}
	j = E
	k = d
	goto e
mf:
	if uint32(F) <= 34 {
		goto mj
	}
	if uint32(F) <= 57 {
		goto mk
	}
	switch F - 59 {
	case 0, 2:
		goto c
	default:
		e = c
		f = F
		g = 2
		goto b
	}
mj:
	if uint32(F) <= 10 {
		goto ml
	}
	if base.B2i32(F == 13)|base.B2i32(32 <= uint32(F)) != 0 {
		goto c
	}
	p = c
	q = F
	goto g
ml:
	if 8 <= uint32((F-1)&255) {
		goto c
	}
	p = c
	q = F
	goto g
mk:
	hx = 2
	if uint32(F) < 38 {
		e = c
		f = F
		g = hx
		goto b
	}
	if uint32(F) < 42 {
		goto c
	}
	if 48 <= uint32(F) {
		j = F
		k = hx
		goto e
	}
	e = c
	f = F
	g = hx
	goto b
mg:
	if uint32(F) <= 90 {
		goto mm
	}
	hy = 2
	if uint32(F) < 94 {
		e = c
		f = F
		g = hy
		goto b
	}
	switch F - 94 {
	case 0:
		goto c
	default:
		j = F
		k = hy
		goto e
	case 2:
		e = c
		f = F
		g = hy
		goto b
	}
mm:
	if uint32(F) < 65 {
		p = c
		q = F
		goto g
	}
	if F == 69 {
		bH = ft
		goto T
	}
	j = F
	k = d
	goto e
mh:
	if F == 101 {
		bH = ft
		goto T
	}
	if F == 123 {
		p = c
		q = F
		goto g
	}
	j = F
	k = d
	goto e
jP:
	if uint32(ak) <= 12 {
		goto mn
	}
	if 32 < uint32(ak) {
		goto mo
	}
	if ak == 13 {
		be = a5
		goto y
	}
	if ak != 32 {
		goto E
	}
mp:
	cT = bH + 2
mq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = cT
	if uint32(l) < uint32(cT) {
		goto f
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if base.B2i32(lH != 32)&base.B2i32(lH != 9) != 0 {
		be = cT
		goto y
	}
	cT = cT + 1
	goto mq
mo:
	if uint32((ak-35)&255) < 3 {
		goto E
	}
	be = a5
	goto y
mn:
	if uint32(ak) <= 8 {
		goto mr
	}
	if ak == 9 {
		goto mp
	}
	if 10 < uint32(ak) {
		goto E
	}
	be = a5
	goto y
mr:
	if ak == 0 {
		be = a5
		goto y
	}
	goto E
jQ:
	if uint32(ak) <= 59 {
		goto ms
	}
	if ak != 61 {
		goto E
	}
	be = a5
	goto y
ms:
	if ak != 59 {
		goto E
	}
	be = a5
	goto y
jR:
	if ak == 94 {
		be = a5
		goto y
	}
	if ak != 124 {
		goto E
	}
	be = a5
	goto y
jM:
	if uint32(ar) <= 13 {
		goto mt
	}
	if uint32(ar) <= 35 {
		goto mu
	}
	if ar == 36 {
		lR = bu
		lS = j
		lT = 2
		goto b6
	}
	if uint32(ar) < 38 {
		T = bu
		U = j
		V = k
		goto n
	}
	goto c
mt:
	if uint32(ar) <= 8 {
		goto mv
	}
	if uint32(ar) < 11 {
		goto c
	}
	if ar != 13 {
		T = bu
		U = j
		V = k
		goto n
	}
	goto c
mv:
	if ar != 0 {
		T = bu
		U = j
		V = k
		goto n
	}
	goto c
mu:
	if base.B2i32(ar == 35)|base.B2i32(uint32(ar) < 32) != 0 {
		T = bu
		U = j
		V = k
		goto n
	}
	goto c
jN:
	if uint32(ar) <= 59 {
		goto mw
	}
	if ar != 61 {
		T = bu
		U = j
		V = k
		goto n
	}
	goto c
mw:
	if ar != 59 {
		T = bu
		U = j
		V = k
		goto n
	}
	goto c
jO:
	if ar == 94 {
		goto c
	}
	if ar != 124 {
		T = bu
		U = j
		V = k
		goto n
	}
	goto c
jI:
	if uint32(aw) <= 124 {
		goto mx
	}
	if aw == 126 {
		ax = ad
		goto q
	}
	T = ad
	U = bk
	V = d
	goto n
jJ:
	if aw != 61 {
		T = ad
		U = bk
		V = d
		goto n
	}
	ax = ad
	goto q
jH:
	if uint32(aw) <= 31 {
		goto my
	}
	if uint32(aw) <= 36 {
		goto mz
	}
	if base.B2i32(aw == 37)|base.B2i32(42 <= uint32(aw)) != 0 {
		T = ad
		U = bk
		V = d
		goto n
	}
	ax = ad
	goto q
my:
	if uint32(aw) <= 10 {
		goto mA
	}
	if aw != 13 {
		T = ad
		U = bk
		V = d
		goto n
	}
	ax = ad
	goto q
mA:
	if uint32((aw-1)&255) < 8 {
		T = ad
		U = bk
		V = d
		goto n
	}
	ax = ad
	goto q
mz:
	if uint32(aw) < 35 {
		ax = ad
		goto q
	}
	if aw != 36 {
		T = ad
		U = bk
		V = d
		goto n
	}
	lP = ad
	lQ = bk
	goto b7
mx:
	if aw == 94 {
		ax = ad
		goto q
	}
	if aw != 124 {
		T = ad
		U = bk
		V = d
		goto n
	}
	ax = ad
	goto q
aa:
	cV = 0
	cW = eh
	goto Z
fu:
	eh = hC - 1
	goto aa
aO:
	r5 = *(*int32)(unsafe.Add(a, _consts[10]))
	b6 = r5 - c
	*(*int32)(unsafe.Add(a, _consts[15])) = b6
	r6 = *(*int32)(unsafe.Add(a, _consts[17]))
	if r6 == 2 {
		goto mB
	}
	lV = b6&-8 + 24
	r8 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if r8 == 1 {
		goto mC
	}
	m.StepsLeft = b - 1
	sb = Fn4978(m, lV)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	lW = 22
	b7 = sb
mD:
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = lW
	*(*int32)(unsafe.Add(a, uint32(b7))) = 1
	lX = b7 + 16
	if b6 != 0 {
		goto mE
	}
mF:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	sd = 0
	*(*uint8)(unsafe.Add(a, uint32(b6+lX))) = uint8(sd)
mG:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	G = 262
	goto h
mH:
	cV = 4
	cW = cX
	goto Z
cp:
	ef = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[10])) = ef
	if uint32(ee) <= 2 {
		goto mI
	}
	if 4 < uint32(ee) {
		bd = ef
		goto z
	}
	if ee == 3 {
		al = ef
		goto p
	}
	be = ef
	goto y
mJ:
	if fv != 123 {
		eh = cX
		goto aa
	}
	goto cp
fr:
	cX = cW + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = cX
	if uint32(l) < uint32(cX) {
		goto f
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if 92 < uint32(fv) {
		goto mJ
	}
	if fv == 92 {
		goto mH
	}
	if fv != 0 {
		eh = cX
		goto aa
	}
	goto cp
fq:
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[23]))))
	if r1&2 != 0 {
		goto mK
	}
	if 1 < uint32((hz-35)&255) {
		goto aO
	}
	r3 = *(*int32)(unsafe.Add(a, _consts[10]))
	cV = 3
	cW = r3
	goto Z
fp:
	cV = 2
	ee = 0
	goto Z
fo:
	fu = cW + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = fu
	*(*int32)(unsafe.Add(a, _consts[10])) = fu
	if uint32(l) < uint32(fu) {
		goto f
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	cV = 1
	hz = r0
	goto Z
mK:
	r2 = *(*int32)(unsafe.Add(a, _consts[10]))
	eh = r2
	goto aa
mI:
	switch ee {
	case 0:
		goto aO
	default:
		ax = ef
		goto q
	case 2:
		goto c
	}
mB:
	m.StepsLeft = b - 1
	Fn1434(m, o, 262, c, b6)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	goto mG
mC:
	m.StepsLeft = b - 1
	r9 = Fn4928(m, lV)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	lW = 150
	b7 = r9
	goto mD
mE:
	base.MemoryCopy(m, lX, c, b6)
	goto mF
jE:
	sf = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if sf == 1 {
		goto mL
	}
	m.StepsLeft = b - 1
	si = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	lY = 22
	cY = si
mM:
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = lY
	*(*int32)(unsafe.Add(a, uint32(cY))) = 1
	sk = 0
	*(*uint8)(unsafe.Add(a, uint32(cY)+16)) = uint8(sk)
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	lZ = 262
	goto jF
mL:
	m.StepsLeft = b - 1
	sg = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	lY = 150
	cY = sg
	goto mM
jC:
	sm = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if sm == 1 {
		goto mN
	}
	m.StepsLeft = b - 1
	sp = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	l0 = 22
	cZ = sp
mO:
	sr = 49
	*(*uint16)(unsafe.Add(a, uint32(cZ)+16)) = uint16(sr)
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	l1 = 262
	goto jD
mN:
	m.StepsLeft = b - 1
	sn = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	l0 = 150
	cZ = sn
	goto mO
jA:
	st = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if st == 1 {
		goto mP
	}
	m.StepsLeft = b - 1
	sw = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	l3 = 22
	c0 = sw
mQ:
	*(*int64)(unsafe.Add(a, uint32(c0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c0))) = 1
	sy = 0
	*(*uint8)(unsafe.Add(a, uint32(c0)+16)) = uint8(sy)
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	l4 = 262
	goto jB
mP:
	m.StepsLeft = b - 1
	su = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	l3 = 150
	c0 = su
	goto mQ
ju:
	m.StepsLeft = b - 1
	Fn1434(m, o, 260, c, b8)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	goto jz
jv:
	m.StepsLeft = b - 1
	sD = Fn4928(m, l5)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	l6 = 150
	b9 = sD
	goto jw
jx:
	base.MemoryCopy(m, l7, c, b8)
	goto jy
jo:
	m.StepsLeft = b - 1
	Fn1434(m, o, 261, c, ca)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	goto jt
jp:
	m.StepsLeft = b - 1
	sL = Fn4928(m, l8)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	l9 = 150
	cb = sL
	goto jq
jr:
	base.MemoryCopy(m, ma, c, ca)
	goto js
ji:
	m.StepsLeft = b - 1
	Fn1434(m, o, 263, c, c1)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	goto jn
jj:
	m.StepsLeft = b - 1
	sT = Fn4928(m, mb)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	mc = 150
	bI = sT
	goto jk
jl:
	base.MemoryCopy(m, bI+16, c, c1)
	goto jm
e4:
	if uint32(aO) <= 13 {
		goto mR
	}
	if uint32(aO) <= 34 {
		goto mS
	}
	if aO != 36 {
		goto aL
	}
	hK = mg
	hL = bJ
	hM = ae
	hN = 1
	goto aK
mR:
	switch aO - 10 {
	case 0, 3:
		am = ae
		goto o
	default:
		goto aL
	}
mS:
	if aO != 34 {
		I = ae
		J = bJ
		K = ae
		goto j
	}
	am = ae
	goto o
e5:
	if aO == 39 {
		goto mT
	}
	if uint32(aO) < 48 {
		goto aL
	}
	mh = ae + 1
	if aO != 58 {
		hI = ae
		hJ = mh
		mg = hI
		ae = hJ
		goto e3
	}
	I = ae
	J = bJ
	K = mh
	goto j
mT:
	am = ae
	goto o
e6:
	if aO != 59 {
		I = ae
		J = bJ
		K = ae
		goto j
	}
	am = ae
	goto o
mU:
	aW = 5
	em = mk
	cc = aW
	hQ = em
	goto Q
e0:
	aW = 4
	hP = bl
	hR = 1
	cc = aW
	c7 = hP
	mi = hR
	goto Q
mV:
	aW = 0
	cd = c9
	cc = aW
	bl = cd
	goto Q
e1:
	c9 = c7 + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = c9
	if uint32(l) < uint32(c9) {
		goto f
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if uint32(fx) <= 92 {
		goto mW
	}
	if fx != 123 {
		eo = c9
		goto al
	}
mX:
	*(*int32)(unsafe.Add(a, _consts[10])) = c7
	if hQ == 0 {
		goto mY
	}
	if mi != 0 {
		aD = c7
		goto r
	}
	am = c7
	goto o
mZ:
	if uint32((el-60)&255) < 33 {
		goto mU
	}
	aD = bl
	goto r
eZ:
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[22]))))
	if s3&4 != 0 {
		eo = bl
		goto al
	}
	if uint32(el) < 35 {
		aD = bl
		goto r
	}
	mk = 1
	if 37 <= uint32(el) {
		goto mZ
	}
	aW = 3
	em = mk
	cc = aW
	hQ = em
	goto Q
eY:
	en = bl + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = en
	*(*int32)(unsafe.Add(a, _consts[10])) = en
	if uint32(l) < uint32(en) {
		goto f
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	aW = 2
	cd = en
	hO = s2
	cc = aW
	bl = cd
	el = hO
	goto Q
eX:
	c8 = bl + 1
m0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = c8
	if uint32(l) < uint32(c8) {
		goto f
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if base.B2i32(mj != 92)&base.B2i32(mj != 36) != 0 {
		eo = c8
		goto al
	}
	c8 = c8 + 1
	goto m0
mW:
	if fx == 92 {
		goto mV
	}
	if fx != 0 {
		eo = c9
		goto al
	}
	goto mX
mY:
	a7 = c7
	goto v
eU:
	if uint32(aP) <= 13 {
		goto m1
	}
	if uint32(aP) <= 34 {
		goto m2
	}
	if aP != 36 {
		goto aI
	}
	hX = ml
	hY = bK
	hZ = af
	h0 = 1
	goto aH
m1:
	switch aP - 10 {
	case 0, 3:
		bf = af
		goto x
	default:
		goto aI
	}
m2:
	if aP != 34 {
		L = af
		N = bK
		O = af
		goto i
	}
	bf = af
	goto x
eV:
	if aP == 39 {
		goto m3
	}
	if uint32(aP) < 48 {
		goto aI
	}
	mm = af + 1
	if aP != 58 {
		hV = af
		hW = mm
		ml = hV
		af = hW
		goto eT
	}
	L = af
	N = bK
	O = mm
	goto i
m3:
	bf = af
	goto x
eW:
	if aP != 59 {
		L = af
		N = bK
		O = af
		goto i
	}
	bf = af
	goto x
m4:
	aX = 5
	et = mp
	cf = aX
	h3 = et
	goto O
eQ:
	aX = 4
	h2 = bm
	h4 = 1
	cf = aX
	df = h2
	mn = h4
	goto O
m5:
	ce = dh
	aX = 0
	bm = ce
	cf = aX
	goto O
eR:
	dh = df + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = dh
	if uint32(l) < uint32(dh) {
		goto f
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if uint32(fy) <= 92 {
		goto m6
	}
	if fy != 123 {
		ev = dh
		goto ak
	}
m7:
	*(*int32)(unsafe.Add(a, _consts[10])) = df
	if h3 == 0 {
		goto m8
	}
	if mn != 0 {
		cg = df
		goto I
	}
	bf = df
	goto x
m9:
	if uint32((es-60)&255) < 33 {
		goto m4
	}
	cg = bm
	goto I
eP:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[22]))))
	if s5&4 != 0 {
		ev = bm
		goto ak
	}
	if uint32(es) < 35 {
		cg = bm
		goto I
	}
	mp = 1
	if 37 <= uint32(es) {
		goto m9
	}
	aX = 3
	et = mp
	cf = aX
	h3 = et
	goto O
eO:
	eu = bm + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = eu
	*(*int32)(unsafe.Add(a, _consts[10])) = eu
	if uint32(l) < uint32(eu) {
		goto f
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	ce = eu
	aX = 2
	h1 = s4
	bm = ce
	cf = aX
	es = h1
	goto O
eN:
	dg = bm + 1
na:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dg
	if uint32(l) < uint32(dg) {
		goto f
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if base.B2i32(mo != 92)&base.B2i32(mo != 36) != 0 {
		ev = dg
		goto ak
	}
	dg = dg + 1
	goto na
m6:
	if fy == 92 {
		goto m5
	}
	if fy != 0 {
		ev = dh
		goto ak
	}
	goto m7
m8:
	di = df
	goto M
eI:
	if uint32(ay) <= 61 {
		goto nb
	}
	if uint32(ay) <= 92 {
		goto nc
	}
	if uint32(ay) < 95 {
		bv = ag
		goto D
	}
	if uint32((ay-127)&255) < 252 {
		W = ag
		X = bg
		goto l
	}
	bv = ag
	goto D
eJ:
	if uint32(ay) <= 9 {
		goto nd
	}
	switch ay - 10 {
	case 0, 3:
		bv = ag
		goto D
	default:
		W = ag
		X = bg
		goto l
	}
nd:
	if ay == 9 {
		goto ne
	}
	if ay != 0 {
		W = ag
		X = bg
		goto l
	}
	bv = ag
	goto D
ne:
	dj = ag + 1
nf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dj
	if uint32(l) < uint32(dj) {
		bh = mz
		goto w
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if base.B2i32(mA != 32)&base.B2i32(mA != 9) != 0 {
		bv = dj
		goto D
	}
	dj = dj + 1
	goto nf
eK:
	if uint32(ay) < 32 {
		W = ag
		X = bg
		goto l
	}
	if ay == 32 {
		ag = ag + 1
		goto eH
	}
	bv = ag
	goto D
nb:
	if uint32(ay) <= 58 {
		goto ng
	}
	if ay == 60 {
		W = ag
		X = bg
		goto l
	}
	bv = ag
	goto D
ng:
	if base.B2i32(ay == 39)|base.B2i32(41 < uint32(ay)) != 0 {
		W = ag
		X = bg
		goto l
	}
	bv = ag
	goto D
nc:
	if ay != 91 {
		W = ag
		X = bg
		goto l
	}
	dp = ag
	goto W
eL:
	m.StepsLeft = b - 1
	s7 = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	mB = 150
	dk = s7
	goto eM
eG:
	switch S - 10 {
	case 0, 3:
		aY = as
		goto u
	default:
		Z = as
		aa = S
		goto m
	}
eF:
	if uint32(S) <= 35 {
		goto nh
	}
	if S&61 == 37 {
		Z = as
		aa = S
		goto m
	}
	aY = as
	goto u
eE:
	if uint32(S) <= 78 {
		goto ni
	}
	if uint32(S) <= 109 {
		goto nj
	}
	if S == 110 {
		goto cq
	}
	if uint32((S-127)&255) < 252 {
		Z = as
		aa = S
		goto m
	}
	aY = as
	goto u
cr:
	mC = c + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = mC
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if mD&223 != 76 {
		Z = mC
		aa = mD
		goto m
	}
	mE = c + 3
	*(*int32)(unsafe.Add(a, _consts[10])) = mE
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bn&223 != 76 {
		Z = mE
		aa = bn
		goto m
	}
	ah = c + 4
nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = ah
	mF = 0
	if uint32(l) < uint32(ah) {
		bh = mF
		goto w
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 38 < uint32(az) {
		goto nl
	}
	if uint32(az) <= 13 {
		goto nm
	}
	if uint32(az) <= 34 {
		goto nn
	}
	if az&61 != 36 {
		W = ah
		X = bn
		goto l
	}
	bx = ah
F:
	*(*int32)(unsafe.Add(a, _consts[15])) = bx - c
	tc = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if tc == 1 {
		goto no
	}
	m.StepsLeft = b - 1
	tf = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	mH = 22
	dm = tf
np:
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = mH
	*(*int32)(unsafe.Add(a, uint32(dm))) = 1
	th = 0
	*(*uint8)(unsafe.Add(a, uint32(dm)+16)) = uint8(th)
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = dm
	G = 272
	goto h
eC:
	if bw != 117 {
		Z = fA
		aa = bw
		goto m
	}
	goto cr
eB:
	if bw == 79 {
		goto eD
	}
	if bw != 85 {
		Z = fA
		aa = bw
		goto m
	}
	goto cr
nl:
	if uint32(az) <= 61 {
		goto nq
	}
	if uint32(az) <= 92 {
		goto nr
	}
	if uint32(az) < 95 {
		bx = ah
		goto F
	}
	if uint32((az-127)&255) < 252 {
		W = ah
		X = bn
		goto l
	}
	bx = ah
	goto F
nm:
	if uint32(az) <= 9 {
		goto ns
	}
	switch az - 10 {
	case 0, 3:
		bx = ah
		goto F
	default:
		W = ah
		X = bn
		goto l
	}
ns:
	if az == 9 {
		goto nt
	}
	if az != 0 {
		W = ah
		X = bn
		goto l
	}
	bx = ah
	goto F
nt:
	dl = ah + 1
nu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dl
	if uint32(l) < uint32(dl) {
		bh = mF
		goto w
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if base.B2i32(mG != 32)&base.B2i32(mG != 9) != 0 {
		bx = dl
		goto F
	}
	dl = dl + 1
	goto nu
nn:
	if uint32(az) < 32 {
		W = ah
		X = bn
		goto l
	}
	if az == 32 {
		ah = ah + 1
		goto nk
	}
	bx = ah
	goto F
nq:
	if uint32(az) <= 58 {
		goto nv
	}
	if az == 60 {
		W = ah
		X = bn
		goto l
	}
	bx = ah
	goto F
nv:
	if base.B2i32(az == 39)|base.B2i32(41 < uint32(az)) != 0 {
		W = ah
		X = bn
		goto l
	}
	bx = ah
	goto F
nr:
	if az != 91 {
		W = ah
		X = bn
		goto l
	}
	dp = ah
	goto W
no:
	m.StepsLeft = b - 1
	td = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	mH = 150
	dm = td
	goto np
cq:
	mI = 2
	goto bg
ni:
	if uint32(S) <= 59 {
		goto nw
	}
	if S == 61 {
		aY = as
		goto u
	}
	if S != 78 {
		Z = as
		aa = S
		goto m
	}
	goto cq
nw:
	if uint32(S) < 42 {
		aY = as
		goto u
	}
	if S != 59 {
		Z = as
		aa = S
		goto m
	}
	aY = as
	goto u
nj:
	if uint32((S-95)&255) < 254 {
		Z = as
		aa = S
		goto m
	}
	aY = as
	goto u
nh:
	switch S - 32 {
	case 0:
		ia = as
		fB = S
		goto aG
	default:
		aY = as
		goto u
	case 3:
		Z = as
		aa = S
		goto m
	}
ey:
	if uint32(aA) <= 61 {
		goto nx
	}
	if uint32(aA) <= 92 {
		goto ny
	}
	if uint32(aA) < 95 {
		goto L
	}
	if 4 <= uint32((aA-123)&255) {
		goto H
	}
	goto L
ez:
	if uint32(aA) <= 9 {
		goto nz
	}
	switch aA - 10 {
	case 0, 3:
		aY = a6
		goto u
	default:
		goto H
	}
nz:
	if aA == 0 {
		goto L
	}
	if aA != 9 {
		goto H
	}
	mK = a6
	goto bf
eA:
	if uint32(aA) < 32 {
		goto H
	}
	if aA == 32 {
		a6 = a6 + 1
		goto ex
	}
	aY = a6
	goto u
nx:
	if uint32(aA) <= 58 {
		goto nA
	}
	if aA == 60 {
		goto H
	}
	goto L
nA:
	if base.B2i32(aA == 39)|base.B2i32(42 <= uint32(aA)) != 0 {
		goto H
	}
	goto L
ny:
	if aA != 91 {
		W = a6
		X = fB
		goto l
	}
	dp = a6
	goto W
eu:
	m.StepsLeft = b - 1
	tj = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	mM = 150
	do = tj
	goto ev
es:
	fD = fC + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = fD
	if uint32(l) < uint32(fD) {
		goto f
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	fC = fD
	ib = 1
	ic = to
	goto be
et:
	ib = 0
	goto be
nB:
	id = 0 - c
	ie = bL + c - 1
	ew = fE
nC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ew+id == 0 {
		goto cs
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(ie+id))))
	mU = tq - 9
	if base.B2i32(23 < uint32(mU))|base.B2i32(int32(1)<<(uint(mU)%32)&8388627 == 0) != 0 {
		goto cs
	}
	mV = 1
	mW = ew - mV
	*(*int32)(unsafe.Add(a, _consts[15])) = mW + id
	ie = ie - mV
	ew = mW
	goto nC
bc:
	goto nB
nD:
	fG = ew - c
	mX = fG&-8 + 24
	tr = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if tr == 1 {
		goto nE
	}
	m.StepsLeft = b - 1
	tu = Fn4978(m, mX)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	mY = 22
	bM = tu
nF:
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = mY
	*(*int32)(unsafe.Add(a, uint32(bM))) = 1
	if fG != 0 {
		goto nG
	}
nH:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	tw = 0
	*(*uint8)(unsafe.Add(a, uint32(bM-c+ew+16))) = uint8(tw)
	G = 264
	goto h
cs:
	goto nD
nE:
	m.StepsLeft = b - 1
	ts = Fn4928(m, mX)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	mY = 150
	bM = ts
	goto nF
nG:
	base.MemoryCopy(m, bM+16, fF, fG)
	goto nH
ep:
	m0 = 1
	fH = fH + m0
	ex = ex + m0
	goto eo
nI:
	ig = fH + c
	dq = ey
nJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq != 16 {
		goto nK
	}
nL:
	m8 = 1
	*(*int32)(unsafe.Add(a, _consts[12])) = m8
	fJ = dq - 16
	m9 = fJ&-8 + 24
	tx = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if tx != m8 {
		goto nM
	}
	m.StepsLeft = b - 1
	ty = Fn4928(m, m9)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	nb = 150
	bN = ty
nN:
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = fJ
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = nb
	*(*int32)(unsafe.Add(a, uint32(bN))) = 1
	if fJ != 0 {
		goto nO
	}
nP:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	tC = 0
	*(*uint8)(unsafe.Add(a, uint32(bN+dq))) = uint8(tC)
	G = 265
	goto h
bb:
	goto nI
nM:
	m.StepsLeft = b - 1
	tA = Fn4978(m, m9)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	nb = 22
	bN = tA
	goto nN
nQ:
	*(*int32)(unsafe.Add(a, _consts[15])) = dq - 17
	na = 1
	ig = ig - na
	dq = dq - na
	goto nJ
nK:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	m6 = m5 - 9
	if int32(1)<<(uint(m6)%32)&8388627 != 0 {
		goto nR
	}
	m7 = 0
nS:
	if m7|base.B2i32(m5 == 91) != 0 {
		goto nQ
	}
	goto nL
nR:
	m7 = base.B2i32(uint32(m6) <= 23)
	goto nS
nO:
	base.MemoryCopy(m, bN+16, fI, fJ)
	goto nP
em:
	aZ = aZ + 1
	goto el
en:
	if uint32(by) < 9 {
		ch = aZ
		goto K
	}
	if uint32(by) < 11 {
		ne = aZ
		goto a9
	}
	if by == 13 {
		fK = aZ
		goto aD
	}
	ch = aZ
	goto K
ej:
	nj = 1
	goto a8
ee:
	nh = 1
	ij = ij + nh
	eB = eB + nh
	goto ed
ef:
	ni = 8
	goto eg
ea:
	base.MemoryCopy(m, nr, nq, fM)
	goto eb
d6:
	m.StepsLeft = b - 1
	tQ = Fn4928(m, nw)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	nx = 150
	ci = tQ
	goto d7
d8:
	base.MemoryCopy(m, ny, c, ds)
	goto d9
d2:
	m.StepsLeft = b - 1
	tW = Fn4928(m, nz)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	nA = 150
	cj = tW
	goto d3
d4:
	base.MemoryCopy(m, nB, c, dt)
	goto d5
dY:
	m.StepsLeft = b - 1
	t2 = Fn4928(m, nC)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	nD = 150
	ck = t2
	goto dZ
d0:
	base.MemoryCopy(m, nE, c, du)
	goto d1
cE:
	nF = 0
	eE = nF
	fO = nF
	goto aX
cF:
	oU = bz + 16
	oV = 257
	oW = bz
	oX = bO
	oY = dv
	iQ = dw
	oZ = fN
	goto aZ
cG:
	pf = *(*int64)(unsafe.Add(a, uint32(bz)+3568))
	*(*int64)(unsafe.Add(a, uint32(bO)+24)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(bz)+3560))
	*(*int64)(unsafe.Add(a, uint32(bO)+16)) = pg
	o6 = -2
	o7 = bz
	o8 = dv
	o9 = dw
	pa = eC
	pb = ip
	pc = eD
	pd = bO + 16
	goto dw
du:
	p5 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = p6
	goto d
dt:
	p3 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = p4
	goto d
ds:
	p1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = p2
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 1
	goto d
dr:
	pZ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = p0
	goto d
dq:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	fR = cm + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	fS = 0
	if base.B2i32(fR&3 == fS)|base.B2i32(bQ == fS) == fS {
		goto nT
	}
	cn = fR
	co = bQ
	eL = base.B2i32(bQ != fS)
au:
	if eL == 0 {
		goto ct
	}
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if base.B2i32(58 == vc)|base.B2i32(uint32(co) < 4) == 0 {
		goto nU
	}
	oz = cn
	iL = co
nV:
	if iL == 0 {
		goto ct
	}
	dy = oz
	dz = iL
ag:
	f0 = dy
	oA = dz
nW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if 58 == ve {
		goto nX
	}
	oB = 1
	oC = oA - oB
	if oC != 0 {
		f0 = f0 + oB
		oA = oC
		goto nW
	}
ct:
	oD = 0
nY:
	if oD != 0 {
		goto cu
	}
	m.StepsLeft = b - 1
	dA = Fn411(m, cm)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	if dA == 0 {
		goto cu
	}
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+8)))
	if vg == 6 {
		f2 = dA
		goto cv
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	vh = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+3592)) = oE
	*(*int32)(unsafe.Add(a, uint32(h)+3588)) = vh
	*(*int32)(unsafe.Add(a, uint32(h)+3584)) = f1
	if oE&65280 == 0 {
		goto cw
	}
	oF = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	if oF&15 != 8 {
		goto nZ
	}
	oG = 0
n0:
	if oG == 0 {
		goto n1
	}
	m.StepsLeft = b - 1
	Fn4651(m, h+3584)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
cw:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3592)))
	if oH == 11 {
		goto n2
	}
	oI = oH
n3:
	iM = h + 3584
	if oI&255 == 6 {
		f2 = iM
		goto cv
	}
	m.StepsLeft = b - 1
	Fn4664(m, iM)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	f2 = iM
cv:
	oJ = *(*int32)(unsafe.Add(a, uint32(f2)))
	eM = *(*int32)(unsafe.Add(a, uint32(oJ)+12))
	oK = eM&-8 + 24
	vo = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if vo == 1 {
		goto n4
	}
	m.StepsLeft = b - 1
	vr = Fn4978(m, oK)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	oL = 22
	cp = vr
n5:
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = oL
	*(*int32)(unsafe.Add(a, uint32(cp))) = 1
	oM = cp + 16
	if eM != 0 {
		goto n6
	}
n7:
	vt = 0
	*(*uint8)(unsafe.Add(a, uint32(eM+oM))) = uint8(vt)
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = cp
	if f2 != h+3584 {
		goto av
	}
	eN = *(*int32)(unsafe.Add(a, uint32(h)+3584))
	oN = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if oN&64 != 0 {
		goto av
	}
	vu = *(*int32)(unsafe.Add(a, uint32(eN)))
	oO = vu - 1
	*(*int32)(unsafe.Add(a, uint32(eN))) = oO
	if oO != 0 {
		goto av
	}
	if oN&128 != 0 {
		goto n8
	}
	m.StepsLeft = b - 1
	Fn4930(m, eN)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
av:
	iN = *(*int32)(unsafe.Add(a, uint32(i)))
	oP = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	if oP&64 != 0 {
		goto d
	}
	if oP&128 != 0 {
		goto n9
	}
	m.StepsLeft = b - 1
	Fn4930(m, iN)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	goto d
dp:
	pV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pW
	goto d
do:
	pT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pU
	goto d
dn:
	pR = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pS
	goto d
dm:
	pP = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pQ
	goto d
dl:
	pN = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pO
	goto d
dk:
	m.StepsLeft = b - 1
	Fn1439(m, h+144)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	goto d
dj:
	pL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pM
	goto d
di:
	op = i - 48
	oq = i - 16
	m.StepsLeft = b - 1
	Fn1442(m, h+144, op, oq)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	if or&64 != 0 {
		goto cx
	}
	if or&128 != 0 {
		goto oa
	}
	m.StepsLeft = b - 1
	Fn4930(m, iE)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
cx:
	iF = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	if os&64 != 0 {
		goto d
	}
	if os&128 != 0 {
		goto ob
	}
	m.StepsLeft = b - 1
	Fn4930(m, iF)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	goto d
dh:
	on = i - 16
	m.StepsLeft = b - 1
	Fn1442(m, h+144, on, 0)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	if oo&64 != 0 {
		goto d
	}
	if oo&128 != 0 {
		goto oc
	}
	m.StepsLeft = b - 1
	Fn4930(m, iD)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	goto d
dg:
	om = i - 16
	pJ = *(*int64)(unsafe.Add(a, uint32(om)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(om)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pK
	goto d
df:
	m.StepsLeft = b - 1
	Fn1441(m, 33, h+144, i, 0)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	goto d
de:
	m.StepsLeft = b - 1
	Fn1441(m, 126, h+144, i, 0)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	goto d
dd:
	m.StepsLeft = b - 1
	Fn1441(m, 94, h+144, i-32, i)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	goto d
dc:
	m.StepsLeft = b - 1
	Fn1441(m, 38, h+144, i-32, i)
	a = m.M
	b = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	goto d
db:
	m.StepsLeft = b - 1
	Fn1441(m, 124, h+144, i-32, i)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	goto d
da:
	pH = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pI
	goto d
c9:
	ok = i - 16
	m.StepsLeft = b - 1
	Fn1440(m, h+144, i-48, ok)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	if ol&64 != 0 {
		goto d
	}
	if ol&128 != 0 {
		goto od
	}
	m.StepsLeft = b - 1
	Fn4930(m, iC)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	goto d
c8:
	m.StepsLeft = b - 1
	Fn1440(m, h+144, i-16, i)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(i)))
	oj = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	if oj&64 != 0 {
		goto d
	}
	if oj&128 != 0 {
		goto oe
	}
	m.StepsLeft = b - 1
	Fn4930(m, iB)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	goto d
c7:
	m.StepsLeft = b - 1
	Fn1440(m, h+144, i-16, i)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(i)))
	oi = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	if oi&64 != 0 {
		goto d
	}
	if oi&128 != 0 {
		goto of
	}
	m.StepsLeft = b - 1
	Fn4930(m, iA)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	goto d
c6:
	oh = i - 16
	pF = *(*int64)(unsafe.Add(a, uint32(oh)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(oh)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pG
	goto d
c5:
	pD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pE
	goto d
c4:
	pB = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pC
	goto d
c3:
	of = i - 16
	m.StepsLeft = b - 1
	Fn1440(m, h+144, i-48, of)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(of)))
	og = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	if og&64 != 0 {
		goto d
	}
	if og&128 != 0 {
		goto og
	}
	m.StepsLeft = b - 1
	Fn4930(m, iz)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto d
c2:
	m.StepsLeft = b - 1
	Fn1440(m, h+144, i-16, i)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(i)))
	oe = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if oe&64 != 0 {
		goto d
	}
	if oe&128 != 0 {
		goto oh
	}
	m.StepsLeft = b - 1
	Fn4930(m, iy)
	a = m.M
	b = m.StepsLeft
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	goto d
c1:
	m.StepsLeft = b - 1
	Fn1440(m, h+144, i-16, i)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(i)))
	od = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	if od&64 != 0 {
		goto d
	}
	if od&128 != 0 {
		goto oi
	}
	m.StepsLeft = b - 1
	Fn4930(m, ix)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	goto d
c0:
	oc = i - 16
	pz = *(*int64)(unsafe.Add(a, uint32(oc)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(oc)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pA
	goto d
cZ:
	px = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = px
	py = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = py
	goto d
cY:
	pv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pw
	goto d
cX:
	m.StepsLeft = b - 1
	Fn1439(m, h+144)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	goto d
cW:
	m.StepsLeft = b - 1
	Fn1440(m, h+144, i-16, i)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(i)))
	ob = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	if ob&64 != 0 {
		goto d
	}
	if ob&128 != 0 {
		goto oj
	}
	m.StepsLeft = b - 1
	Fn4930(m, iw)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	goto d
cV:
	m.StepsLeft = b - 1
	Fn1440(m, h+144, i-16, i)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(i)))
	oa = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if oa&64 != 0 {
		goto d
	}
	if oa&128 != 0 {
		goto ok
	}
	m.StepsLeft = b - 1
	Fn4930(m, iv)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	goto d
cU:
	m.StepsLeft = b - 1
	Fn1439(m, h+144)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	goto d
cT:
	pt = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pu
	goto d
cS:
	m.StepsLeft = b - 1
	Fn1439(m, h+144)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	goto d
cR:
	pr = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = ps
	goto d
cQ:
	pp = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pq
	goto d
cP:
	pn = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = po
	goto d
cO:
	pl = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pm
	uv = *(*int32)(unsafe.Add(a, _consts[17]))
	if uv != 2 {
		goto d
	}
	uw = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if uw == 0 {
		goto d
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(h)+152)))
	if ux != 6 {
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(h)+144))
	uy = int32(*(*int8)(unsafe.Add(a, uint32(it)+16)))
	if 57 < uy {
		goto d
	}
	uz = *(*int32)(unsafe.Add(a, uint32(it)+12))
	n6 = 0
	m.StepsLeft = b - 1
	iu = Fn4653(m, it+16, uz, h+3576, h+3584, n6, h+3580, n6)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	switch iu {
	case 0:
		goto d
	default:
	case 4:
		goto ol
	}
	if iu != 5 {
		goto d
	}
	uB = *(*int32)(unsafe.Add(a, uint32(h)+3580))
	if uB != 0 {
		goto d
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(h)+3584))
	n7 = base.I32_wrap_i64(int64(uint64(i1) >> 32))
	n8 = base.I32_wrap_i64(i1)
	n9 = 5
om:
	m.StepsLeft = b - 1
	Fn4647(m, h+144)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = n9
	*(*int32)(unsafe.Add(a, uint32(h)+148)) = n7
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = n8
	goto d
cN:
	m.StepsLeft = b - 1
	Fn1439(m, h+144)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	goto d
cM:
	pj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pk
	goto d
cL:
	n2 = 0
	n3 = *(*int32)(unsafe.Add(a, _consts[24]))
	up = *(*int32)(unsafe.Add(a, uint32(n3)+4))
	uq = *(*int32)(unsafe.Add(a, uint32(n3)))
	m.StepsLeft = b - 1
	m.T0[uq].(func(*base.Module, int32, int32, int32, int32, int32))(m, i, n2, n2, 1, up)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	n4 = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if n4&64 != 0 {
		goto d
	}
	us = *(*int32)(unsafe.Add(a, uint32(eK)))
	n5 = us - 1
	*(*int32)(unsafe.Add(a, uint32(eK))) = n5
	if n5 != 0 {
		goto d
	}
	if n4&128 != 0 {
		goto on
	}
	m.StepsLeft = b - 1
	Fn4930(m, eK)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	goto d
cK:
	nX = i + -64
	nY = i - 48
	nZ = *(*int32)(unsafe.Add(a, _consts[24]))
	uj = *(*int32)(unsafe.Add(a, uint32(nZ)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(nZ)))
	m.StepsLeft = b - 1
	m.T0[uk].(func(*base.Module, int32, int32, int32, int32, int32))(m, nX, i, nY, 3, uj)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(nX)))
	n0 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if n0&64 != 0 {
		goto aW
	}
	um = *(*int32)(unsafe.Add(a, uint32(eJ)))
	n1 = um - 1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = n1
	if n1 != 0 {
		goto aW
	}
	if n0&128 != 0 {
		goto oo
	}
	m.StepsLeft = b - 1
	Fn4930(m, eJ)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
aW:
	m.StepsLeft = b - 1
	Fn1438(m, nY)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	goto U
cJ:
	nT = i - 32
	nU = *(*int32)(unsafe.Add(a, _consts[24]))
	ue = *(*int32)(unsafe.Add(a, uint32(nU)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(nU)))
	m.StepsLeft = b - 1
	m.T0[uf].(func(*base.Module, int32, int32, int32, int32, int32))(m, nT, i, 0, 1, ue)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if nV&64 != 0 {
		goto U
	}
	uh = *(*int32)(unsafe.Add(a, uint32(eI)))
	nW = uh - 1
	*(*int32)(unsafe.Add(a, uint32(eI))) = nW
	if nW != 0 {
		goto U
	}
	if nV&128 != 0 {
		goto op
	}
	m.StepsLeft = b - 1
	Fn4930(m, eI)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	goto U
cI:
	nO = i - 16
	nP = 0
	nQ = *(*int32)(unsafe.Add(a, _consts[24]))
	t9 = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	ua = *(*int32)(unsafe.Add(a, uint32(nQ)))
	m.StepsLeft = b - 1
	m.T0[ua].(func(*base.Module, int32, int32, int32, int32, int32))(m, nO, nP, nP, 2, t9)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(nO)))
	nR = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if nR&64 != 0 {
		goto d
	}
	uc = *(*int32)(unsafe.Add(a, uint32(eH)))
	nS = uc - 1
	*(*int32)(unsafe.Add(a, uint32(eH))) = nS
	if nS != 0 {
		goto d
	}
	if nR&128 != 0 {
		goto oq
	}
	m.StepsLeft = b - 1
	Fn4930(m, eH)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	goto d
oq:
	m.StepsLeft = b - 1
	Fn10608(m, eH)
	a = m.M
	b = m.StepsLeft
	goto d
op:
	m.StepsLeft = b - 1
	Fn10608(m, eI)
	a = m.M
	b = m.StepsLeft
	goto U
oo:
	m.StepsLeft = b - 1
	Fn10608(m, eJ)
	a = m.M
	b = m.StepsLeft
	goto aW
on:
	m.StepsLeft = b - 1
	Fn10608(m, eK)
	a = m.M
	b = m.StepsLeft
	goto d
ol:
	uC = *(*int32)(unsafe.Add(a, uint32(h)+3576))
	n7 = iu
	n8 = uC
	n9 = 4
	goto om
ok:
	m.StepsLeft = b - 1
	Fn10608(m, iv)
	a = m.M
	b = m.StepsLeft
	goto d
oj:
	m.StepsLeft = b - 1
	Fn10608(m, iw)
	a = m.M
	b = m.StepsLeft
	goto d
oi:
	m.StepsLeft = b - 1
	Fn10608(m, ix)
	a = m.M
	b = m.StepsLeft
	goto d
oh:
	m.StepsLeft = b - 1
	Fn10608(m, iy)
	a = m.M
	b = m.StepsLeft
	goto d
og:
	m.StepsLeft = b - 1
	Fn10608(m, iz)
	a = m.M
	b = m.StepsLeft
	goto d
of:
	m.StepsLeft = b - 1
	Fn10608(m, iA)
	a = m.M
	b = m.StepsLeft
	goto d
oe:
	m.StepsLeft = b - 1
	Fn10608(m, iB)
	a = m.M
	b = m.StepsLeft
	goto d
od:
	m.StepsLeft = b - 1
	Fn10608(m, iC)
	a = m.M
	b = m.StepsLeft
	goto d
oc:
	m.StepsLeft = b - 1
	Fn10608(m, iD)
	a = m.M
	b = m.StepsLeft
	goto d
oa:
	m.StepsLeft = b - 1
	Fn10608(m, iE)
	a = m.M
	b = m.StepsLeft
	goto cx
ob:
	m.StepsLeft = b - 1
	Fn10608(m, iF)
	a = m.M
	b = m.StepsLeft
	goto d
cu:
	pX = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = pY
	goto d
nT:
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if u8 == 58 {
		goto or
	}
	fT = bQ - 1
	iG = 0
	fU = cm + 17
	if base.B2i32(fU&3 == iG)|base.B2i32(fT == iG) != 0 {
		cn = fU
		co = fT
		eL = base.B2i32(fT != iG)
		goto au
	}
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	if u9 == 58 {
		dy = fU
		dz = fT
		goto ag
	}
	fV = bQ - 2
	iH = 0
	fW = cm + 18
	if base.B2i32(fW&3 == iH)|base.B2i32(fV == iH) != 0 {
		cn = fW
		co = fV
		eL = base.B2i32(fV != iH)
		goto au
	}
	va = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if va == 58 {
		dy = fW
		dz = fV
		goto ag
	}
	ot = 3
	fX = bQ - ot
	iI = 0
	fY = cm + 19
	if base.B2i32(fY&ot == iI)|base.B2i32(fX == iI) != 0 {
		cn = fY
		co = fX
		eL = base.B2i32(fX != iI)
		goto au
	}
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if vb == 58 {
		dy = fY
		dz = fX
		goto ag
	}
	ou = bQ - 4
	cn = cm + 20
	co = ou
	eL = base.B2i32(ou != 0)
	goto au
or:
	dy = fR
	dz = bQ
	goto ag
nU:
	fZ = cn
	iJ = co
os:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vd = *(*int32)(unsafe.Add(a, uint32(fZ)))
	ov = vd ^ 976894522
	ow = -2139062144
	if (16843008-ov|ov)&ow != ow {
		dy = fZ
		dz = iJ
		goto ag
	}
	ox = 4
	oy = fZ + ox
	iK = iJ - ox
	if 3 < uint32(iK) {
		fZ = oy
		iJ = iK
		goto os
	}
	oz = oy
	iL = iK
	goto nV
nX:
	oD = f0
	goto nY
nZ:
	oG = oF & 128
	goto n0
n1:
	vi = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = vi + 1
	goto cw
n2:
	m.StepsLeft = b - 1
	vk = Fn3201(m, h+3584, 0)
	a = m.M
	b = m.StepsLeft
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3592)))
	oI = vm
	goto n3
n4:
	m.StepsLeft = b - 1
	vp = Fn4928(m, oK)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	oL = 150
	cp = vp
	goto n5
n6:
	base.MemoryCopy(m, oM, oJ+16, eM)
	goto n7
n8:
	m.StepsLeft = b - 1
	Fn10608(m, eN)
	a = m.M
	b = m.StepsLeft
	goto av
n9:
	m.StepsLeft = b - 1
	Fn10608(m, iN)
	a = m.M
	b = m.StepsLeft
	goto d
dS:
	vz = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	f3 = Fn10607(m, vz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = f3
	if f3 != 0 {
		goto ot
	}
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 128
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = at + 16
	eO = oS
	f4 = iP
	f5 = oR
	goto ay
dT:
	oT = at + 16
	eO = oT
	f4 = 0
	f5 = oT
	goto ay
ot:
	m.StepsLeft = b - 1
	vA = Fn1443(m, at+8, at+12, at+3584)
	a = m.M
	b = m.StepsLeft
	eO = f3
	f4 = base.B2i32(vA == -2)
	f5 = f3
	goto ay
dQ:
	eP = oU
	dB = iQ
	dC = oV
	cq = oW
	f8 = f6
	f9 = f7
	ga = 1
	goto ah
aY:
	o5 = o4 + 9384183
	goto dv
dx:
	if uint32(dC) <= 273 {
		goto ou
	}
	pe = 2
ov:
	m.StepsLeft = b - 1
	Fn1445(m, pe, cq+3560)
	a = m.M
	b = m.StepsLeft
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	goto dy
ou:
	vK = int32(*(*int8)(unsafe.Add(a, uint32(dC)+uint32(_consts[1]))))
	pe = vK
	goto ov
dA:
	vM = int32(*(*int8)(unsafe.Add(a, uint32(gb))))
	vN = int32(*(*int8)(unsafe.Add(a, uint32(vM)+uint32(_consts[7]))))
	m.StepsLeft = b - 1
	Fn1445(m, vN, iZ)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	iZ = iZ - 16
	gb = gb - 1
	goto dz
dB:
	m.StepsLeft = b - 1
	Fn10608(m, dB)
	a = m.M
	b = m.StepsLeft
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn10608(m, eP)
	a = m.M
	b = m.StepsLeft
	goto dE
}
func Fn4575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, k, e, l, f, n, g, h, c, o, p, d int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i&4 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + (n|l1)<<2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == -1 {
		goto a
	}
	c = h + f
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l1 == o {
		goto f
	}
c:
	g = c + 12
	goto e
b:
	m.StepsLeft = b
	return d
a:
	d = 0
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(j) <= uint32(l1) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = k + l1<<4
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 0 {
		d = e
		goto b
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == 0 {
		d = c
		goto b
	}
	goto c
	goto c
}
func Fn7919(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, M3, ql, i, c, qm, Q, gp, l, o, p, K, L, c5, qn, cq int32
	var M4, M5, eu, M6, bz, M7, M8, qo, M9, Na, qp, Nb, Nc, Nd, qq, qr int32
	var qs, qt, qu, Ne, Nf, cr, qv, Ng, Nh, Ni, jM, qw, t, jN, cs, W int32
	var jO, gq, Nj, jP, jQ, qx, qy, Nk, jR, jS, qz, jT, qA, qB, Nl, jU int32
	var Nm, Nn, No, qC, Np, qD, ev, c6, qE, Nq, Nr, Ns, qF, qG, qH, qI int32
	var qJ, ew, Nt, Nu, Nv, jV, Nw, Nx, Ny, Nz, qK, NA, qL, jW, gr, NB int32
	var NC, ND, qM, NE, qN, qO, qP, qQ, ex, NF, NG, NH, jX, NI, NJ, qR int32
	var NK, NL, qS, jY, an, qT, NM, qU, NN, qV, NO, qW, NP, qX, qY, NQ int32
	var NR, NS, NT, NU, NV, NW, qZ, q0, q1, q2, q3, NX, q4, NY, c7, c8 int32
	var bX, ey, q5, NZ, q6, c9, q7, N0, N1, ez, N2, N3, N4, q8, q9, ra int32
	var u, rb, y, z, aL, N5, rc, N6, J, N7, rd, jZ, N8, re, rf, rg int32
	var rh, gs, N9, eA, Oa, Ob, ri, Oc, rj, Od, gt, Oe, Of, Og, rk, rl int32
	var j0, Oh, gu, Oi, Oj, Ok, rm, rn, gv, Ol, Om, j1, On, eB, gw, ro int32
	var rp, Oo, Op, Oq, Or, j2, j3, da, Os, Ot, Ou, Ov, Ow, rq, rr, rs int32
	var Ox, rt, Oy, ru, j4, db, Oz, OA, rv, j5, OB, OC, eC, dc, OD, OE int32
	var rw, OF, rx, ry, gx, OG, OH, j6, OI, eD, rz, gy, OJ, OK, OL, rA int32
	var OM, dd, rB, ON, OO, rC, rD, gz, OP, OQ, j7, OR, eE, rE, gA, OS int32
	var OT, eF, rF, OU, OV, rG, OW, OX, OY, gB, gC, OZ, O0, D, R, O1 int32
	var O2, eG, rH, rI, j8, O3, O4, O5, j9, O6, O7, gD, O8, rJ, ka, O9 int32
	var Pa, Pb, ab, eH, Pc, Pd, rK, rL, rM, gE, de, Pe, rN, rO, rP, rQ int32
	var rR, eI, ct, rS, rT, kb, rU, gF, Pf, rV, gG, rW, gH, kc, Pg, eJ int32
	var kd, ke, kf, kg, kh, rX, rY, ki, kj, Ph, Pi, rZ, r0, Pj, ae, Pk int32
	var Pl, Pm, eK, Pn, aM, Po, Pp, Pq, Pr, Ps, Pt, gI, Pu, Pv, r1, r2 int32
	var r3, cu, r4, bA, bB, bY, cv, cw, cx, Pw, kk, kl, km, gJ, r5, N int32
	var Px, r6, Py, Pz, gK, PA, PB, PC, PD, PE, PF, PG, r7, PH, PI, kn int32
	var gL, PJ, ko, kp, kq, kr, gM, ks, kt, ku, kv, kw, kx, ky, kz, eL int32
	var w, x, d, aj, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var gN, PK, G, PL, PM, kA, PN, PO, gO, r8, r9, PP, PQ, cy, PR, PS int32
	var PT, PU, PV, PW, PX, PY, PZ, P0, P1, P2, P3, P4, P5, P6, sa, P7 int32
	var kB, gP, P8, sb, P9, Qa, sc, Qb, Qc, Qd, Qe, kC, sd, Qf, Qg, Qh int32
	var kD, se, df, Qi, kE, sf, sg, dg, sh, kF, si, sj, sk, Qj, Qk, Ql int32
	var Qm, eM, sl, Qn, Qo, sm, Qp, Qq, sn, so, dh, sp, Qr, Qs, Qt, Qu int32
	var sq, bZ, sr, ss, kG, Qv, Qw, eN, st, Qx, su, sv, Qy, sw, sx, Qz int32
	var sy, QA, sz, QB, QC, sA, QD, QE, e, bC, QF, ac, bc, QG, sB, QH int32
	var I, sC, QI, di, kH, sD, dj, gQ, sE, sF, eO, sG, kI, gR, kJ, QJ int32
	var QK, QL, sH, QM, eP, sI, QN, QO, kK, kL, sJ, sK, sL, sM, kM, sN int32
	var sO, sP, eQ, sQ, kN, gS, QP, QQ, QR, sR, QS, eR, QT, QU, kO, kP int32
	var sS, sT, sU, sV, sW, kQ, sX, eS, sY, kR, gT, QV, QW, kS, QX, sZ int32
	var QY, eT, QZ, kT, Q0, kU, kV, s0, s1, s2, s3, kW, s4, Q1, Q2, B int32
	var Q3, bd, s, s5, Q4, dk, kX, gU, kY, s6, s7, gV, eU, kZ, s8, s9 int32
	var Q5, ta, tb, Q6, tc, Q7, eV, td, Q8, k0, te, tf, tg, th, k1, ti int32
	var tj, tk, tl, tm, gW, eW, k2, tn, Q9, Ra, Rb, to, Rc, eX, Rd, Re int32
	var k3, tp, tq, tr, ts, k4, tt, tu, tv, tw, gX, k5, dl, tx, Rf, ty int32
	var tz, Rg, tA, tB, Rh, tC, tD, tE, Ri, k6, tF, tG, tH, tI, tJ, tK int32
	var tL, Rj, tM, Rk, Rl, Rm, Rn, k7, Ro, Rp, dm, b0, tN, Rq, Rr, Rs int32
	var tO, tP, Rt, k8, Ru, Rv, tQ, tR, gY, tS, tT, Rw, af, be, tU, Rx int32
	var Ry, Rz, RA, RB, RC, k9, tV, RD, tW, RE, tX, RF, tY, RG, la, RH int32
	var RI, tZ, RJ, RK, RL, t0, lb, t1, t2, t3, RM, RN, t4, t5, t6, t7 int32
	var RO, t8, bf, lc, t9, eY, ua, ub, uc, ud, ue, ld, eZ, uf, ug, RP int32
	var uh, ui, RQ, gZ, RR, uj, le, RS, uk, ul, lf, um, un, RT, uo, RU int32
	var up, dn, do, uq, RV, RW, lg, lh, RX, RY, ur, RZ, R0, R1, us, li int32
	var g0, R2, E, ut, uu, lj, uv, uw, g1, e0, lk, ux, uy, R3, uz, uA int32
	var R4, uB, R5, e1, uC, R6, ll, uD, uE, uF, uG, uH, uI, uJ, uK, uL int32
	var g2, e2, lm, uM, R7, R8, R9, uN, Sa, e3, Sb, Sc, ln, uO, uP, uQ int32
	var uR, uS, uT, uU, uV, g3, lo, dp, uW, Sd, uX, uY, Se, uZ, u0, Sf int32
	var u1, u2, u3, Sg, lp, u4, u5, u6, u7, u8, u9, va, Sh, vb, Si, Sj int32
	var Sk, Sl, lq, Sm, Sn, dq, b1, vc, So, Sp, Sq, vd, ve, Sr, lr, Ss int32
	var St, vf, vg, g4, vh, vi, Su, ag, bg, vj, Sv, Sw, Sx, Sy, Sz, SA int32
	var ls, vk, SB, vl, SC, vm, SD, vn, SE, lt, SF, SG, vo, SH, SI, SJ int32
	var vp, lu, vq, vr, vs, SK, SL, vt, vu, vv, vw, SM, vx, vy, vz, SN int32
	var SO, vA, lv, vB, SP, SQ, vC, lw, vD, vE, SR, SS, bh, vF, g5, vG int32
	var vH, vI, vJ, lx, ly, g6, vK, ST, vL, g7, g8, SU, SV, vM, SW, SX int32
	var SY, SZ, vN, vO, vP, vQ, vR, lz, e4, vS, lA, S0, g9, S1, vT, S2 int32
	var S3, S4, S5, vU, ha, hb, hc, hd, he, S6, dr, lB, S7, bD, vV, lC int32
	var ds, S8, vW, vX, vY, lD, lE, S9, vZ, v0, v1, v2, hf, hg, Ta, v3 int32
	var Tb, v4, v5, e5, Tc, Td, Te, Tf, v6, v7, e6, e7, Tg, v8, Th, v9 int32
	var Ti, wa, wb, wc, wd, b2, b3, Tj, we, Tk, wf, Tl, wg, Tm, wh, Tn int32
	var wi, To, wj, wk, e8, hh, Tp, Tq, Tr, hi, Ts, e9, wl, Tt, b4, hj int32
	var cz, fa, hk, bi, Tu, wm, hl, lF, cA, fb, wn, lG, fc, wo, wp, Tv int32
	var Tw, Tx, Ty, wq, Tz, lH, hm, TA, wr, ws, wt, lI, cB, fd, wu, wv int32
	var hn, ww, wx, lJ, wy, TB, wz, wA, wB, ho, wC, lK, bj, cC, lL, wD int32
	var wE, wF, hp, hq, lM, lN, wG, lO, wH, TC, TD, TE, wI, lP, hr, hs int32
	var TF, wJ, lQ, TG, TH, TI, TJ, TK, wK, TL, TM, wL, lR, wM, wN, lS int32
	var TN, TO, wO, wP, wQ, lT, cD, aN, wR, wS, TP, TQ, lU, lV, TR, TS int32
	var wT, TT, TU, wU, wV, TV, TW, wW, TX, TY, wX, wY, lW, wZ, b5, TZ int32
	var w0, T1, T2, T3, w1, lX, w2, lY, T4, T5, T6, lZ, dt, ht, T7, T8 int32
	var hu, l1, w3, O, l2, l3, w4, fe, b6, w5, w6, w7, l4, T9, w8, w9 int32
	var Ua, xa, xb, xc, l5, hv, xd, Ub, xe, xf, du, b7, xg, Uc, l6, l7 int32
	var Ud, xh, Ue, Uf, Ug, Uh, xi, l8, xj, l9, xk, dv, bk, xl, Ui, ma int32
	var xm, xn, xo, xp, Uj, xq, Uk, xr, xs, Ul, xt, xu, xv, mb, ff, Um int32
	var xw, xx, xy, Un, xz, xA, dw, bl, xB, Uo, mc, Up, xC, md, Uq, xD int32
	var me, Ur, xE, Us, Ut, Uu, Uv, xF, Uw, xG, xH, Ux, Uy, Uz, xI, mf int32
	var xJ, UA, mg, UB, b8, k, ah, n, X, dx, dy, aA, dz, dA, S, UC int32
	var xK, UD, xL, mh, hw, mi, cE, mj, xM, UE, UF, xN, xO, UG, xP, mk int32
	var hx, ml, cF, mm, mn, fg, UH, xQ, UI, xR, xS, UJ, xT, xU, UK, xV int32
	var mo, hy, mp, cG, mq, xW, mr, UL, xX, UM, ms, mt, UN, xY, xZ, mu int32
	var x0, fh, x1, UO, UP, x2, x3, x4, UQ, UR, hz, x5, x6, x7, hA, mv int32
	var x8, US, UT, x9, fi, ya, mw, UU, yb, yc, yd, UV, ye, mx, yf, cH int32
	var UW, yg, UX, yh, UY, UZ, yi, U0, yj, yk, U1, yl, ym, hB, U2, U3 int32
	var yn, yo, U4, U5, U6, yp, b9, my, yq, mz, U7, U8, yr, U9, Va, Vb int32
	var Vc, Vd, Ve, ys, Vf, Vg, yt, Vh, yu, bm, yv, yw, yx, yy, yz, yA int32
	var mA, mB, yB, mC, yC, Vi, Vj, yD, mD, Vk, yE, Vl, mE, Vm, mF, yF int32
	var mG, Vn, Vo, yG, Vp, Vq, yH, yI, yJ, Vr, yK, Vs, yL, yM, yN, fj int32
	var hC, Vt, Vu, Vv, yO, yP, yQ, yR, yS, yT, yU, yV, cI, Vw, Vx, hD int32
	var mH, yW, Vy, Vz, yX, VA, VB, yY, yZ, y0, VC, VD, y1, VE, y2, y3 int32
	var y4, ca, mI, dB, mJ, VF, VG, VH, VI, hE, mK, VJ, mL, mM, dC, VK int32
	var y5, VL, VM, y6, VN, y7, VO, VP, y8, VQ, hF, y9, za, zb, zc, aB int32
	var VR, zd, mN, VS, dD, ze, dE, VT, zf, zg, VU, VV, zh, VW, zi, VX int32
	var mO, mP, VY, mQ, zj, dF, zk, VZ, mR, V0, zl, V1, zm, V2, V3, zn int32
	var zo, V4, V5, zp, V6, zq, V7, V8, zr, zs, V9, Wa, zt, Wb, Wc, zu int32
	var T, Wd, zv, mS, We, dG, hG, zw, hH, Wf, Wg, Wh, zx, dH, Wi, zy int32
	var Wj, Wk, Wl, zz, Wm, zA, Wn, Wo, Wp, zB, Wq, zC, dI, Wr, zD, zE int32
	var Ws, Wt, zF, zG, Wu, Wv, zH, zI, Ww, Wx, mT, Wy, zJ, zK, zL, zM int32
	var zN, Wz, zO, zP, zQ, zR, WA, WB, zS, WC, WD, WE, zT, zU, zV, zW int32
	var zX, WF, zY, zZ, z0, z1, WG, WH, z2, WI, WJ, WK, z3, z4, z5, z6 int32
	var z7, WL, z8, z9, Aa, Ab, Ac, bn, mU, fk, dJ, WM, WN, Ad, WO, WP int32
	var Ae, WQ, WR, WS, WT, WU, WV, WW, Af, hI, WX, Ag, Ah, Ai, WY, Aj int32
	var Ak, WZ, W0, W1, Al, Am, An, W2, Ao, Ap, W3, W4, W5, Aq, Ar, As int32
	var W6, At, hJ, Au, Av, cb, fl, W7, W8, hK, Aw, Ax, W9, Xa, Xb, mV int32
	var Xc, mW, Xd, Ay, Az, Xe, Xf, Xg, Xh, Xi, AA, AB, mX, AC, Xj, AD int32
	var mY, AE, mZ, AF, AG, dK, hL, Xk, Xl, Xm, Xn, Xo, Xp, AH, AI, AJ int32
	var AK, Xq, hM, AL, Xr, AM, bE, m0, AN, Xs, AO, Xt, Xu, Xv, Xw, Xx int32
	var Xy, hN, Xz, AP, fm, XA, AQ, AR, XB, XC, fn, AS, XD, AT, dL, XE int32
	var XF, AU, XG, XH, AV, XI, XJ, XK, XL, AW, AX, AY, fo, cJ, AZ, A0 int32
	var XM, XN, XO, XP, A1, XQ, XR, A2, XS, XT, A3, A4, A5, A6, hO, A7 int32
	var XU, XV, A8, A9, XW, Ba, m1, hP, m2, cK, m3, Bb, XX, XY, Bc, Bd int32
	var Be, XZ, Bf, m4, hQ, m5, cL, m6, Bg, X0, X1, Bh, Bi, j, Bj, X2 int32
	var X3, Bk, Bl, fp, h, aC, cM, v, Bm, Bn, ak, aD, X4, cc, Bo, Bp int32
	var X5, hR, X6, X7, fq, Bq, dM, X8, Br, X9, Ya, Yb, Bs, Yc, Bt, Yd int32
	var Ye, Yf, Bu, Yg, m7, bF, Bv, Yh, Yi, Bw, Yj, Yk, Bx, By, Yl, Ym int32
	var Bz, Yn, Yo, BA, Yp, Yq, BB, Yr, Ys, BC, BD, cN, Yt, Yu, Yv, Yw int32
	var Yx, Yy, cd, BE, BF, Yz, hS, YA, YB, fr, BG, cO, YC, BH, YD, YE int32
	var YF, BI, YG, BJ, YH, YI, YJ, BK, YK, m8, bG, BL, YL, YM, BM, YN int32
	var YO, BN, BO, YP, YQ, BP, YR, YS, BQ, YT, YU, BR, YV, YW, BS, BT int32
	var cP, YX, YY, YZ, Y0, Y1, Y2, cQ, BU, BV, Y3, m9, Y4, Y5, na, BW int32
	var fs, Y6, Y7, Y8, Y9, BX, Za, BY, BZ, hT, Zb, Zc, Zd, B0, B1, Ze int32
	var B2, B3, cR, B4, Zf, Zg, B5, Zh, Zi, B6, B7, Zj, Zk, B8, Zl, Zm int32
	var B9, Ca, Cb, hU, Cc, Zn, Zo, Cd, hV, Ce, ft, Cf, hW, cS, dN, Zp int32
	var Cg, nb, nc, Zq, Ch, hX, Zr, hY, Zs, Zt, Ci, Zu, Cj, dO, Ck, hZ int32
	var Cl, Zv, h0, Zw, Zx, Cm, h1, Zy, Cn, Zz, ZA, ZB, Co, ZC, Cp, Cq int32
	var h2, ZD, ZE, ZF, Cr, Cs, ZG, Ct, Cu, cT, Cv, ZH, ZI, Cw, ZJ, ZK int32
	var Cx, ZL, ZM, Cy, ZN, ZO, Cz, CA, CB, CC, h3, CD, ZP, ZQ, CE, CF int32
	var h4, CG, nd, CH, ne, ZR, CI, ZS, ZT, CJ, A, nf, CK, ZU, bH, CL int32
	var ng, dP, ZV, CM, CN, CO, nh, ni, ZW, CP, CQ, CR, CS, h5, h6, ZX int32
	var CT, ZY, CU, CV, fu, ZZ, Z0, Z1, Z2, CW, CX, fv, fw, Z3, CY, Z4 int32
	var CZ, Z5, C0, C1, C2, C3, ce, cf, Z6, C4, Z7, C5, Z8, C6, Z9, C7 int32
	var aaa, C8, aab, C9, Da, fx, h7, aac, aad, aae, h8, aaf, nj, h9, aag, Db int32
	var ad, aah, dQ, cU, Dc, Dd, ia, De, aai, aaj, Df, Dg, Dh, Di, Dj, Dk int32
	var Dl, Dm, Dn, cV, Do, aak, aal, Dp, aam, aan, Dq, aao, aap, Dr, aaq, aar int32
	var Ds, ib, nk, fy, Dt, ic, nl, Du, aas, aat, aau, Dv, aav, Dw, Dx, fz int32
	var Dy, id, aaw, nm, aax, aay, Dz, ie, aaz, ig, aaA, aaB, aaC, nn, aaD, DA int32
	var aaE, bI, ih, aaF, DB, aaG, no, ii, np, DC, DD, aaH, aaI, DE, aaJ, DF int32
	var aaK, DG, aaL, aaM, dR, aaN, DH, aaO, nq, nr, ns, aaP, DI, aaQ, DJ, aaR int32
	var DK, aaS, aaT, nt, aaU, aaV, dS, aE, dT, ij, DL, nu, fA, nv, DM, aaW int32
	var nw, aaX, DN, aaY, DO, aaZ, DP, aa0, aa1, ik, DQ, fB, nx, DR, aa2, ny int32
	var aa3, DS, aa4, aa5, DT, aa6, aa7, il, DU, DV, cW, DW, aa8, aa9, DX, aba int32
	var abb, DY, abc, abd, DZ, abe, abf, D0, D1, D2, D3, im, D4, abg, abh, D5 int32
	var D6, abi, abj, abk, abl, D7, D8, fC, abm, abn, in, D9, io, nz, nA, Ea int32
	var Eb, abo, abp, Ec, Ed, abq, abr, abs, dU, abt, abu, ip, nB, Ee, P, nC int32
	var nD, Ef, fD, cg, Eg, Eh, Ei, nE, abv, Ej, Ek, abw, El, Em, En, nF int32
	var iq, Eo, abx, Ep, Eq, dV, ch, Er, aby, nG, nH, abz, Es, abA, abB, abC int32
	var abD, Et, nI, Eu, nJ, Ev, dW, bo, Ew, abE, nK, Ex, Ey, Ez, EA, abF int32
	var EB, abG, EC, ED, abH, EE, EF, EG, nL, fE, abI, EH, EI, EJ, abJ, EK int32
	var EL, dX, bp, EM, abK, nM, abL, EN, nN, abM, EO, nO, abN, EP, abO, abP int32
	var abQ, abR, EQ, abS, ER, ES, abT, abU, abV, ET, nP, EU, abW, ir, abX, dY int32
	var abY, is, EV, cX, EW, abZ, it, ab0, EX, ab1, ab2, EY, ab3, ab4, EZ, ab5 int32
	var ab6, E0, E1, E2, E3, E4, iu, ab7, ab8, E5, E6, ab9, nQ, nR, E7, E8 int32
	var cY, E9, aca, iv, acb, Fa, acc, acd, Fb, Fc, ace, acf, Fd, acg, ach, Fe int32
	var Ff, Fg, Fh, iw, aci, acj, Fi, nS, Fj, Fk, Fl, aO, Fm, ack, ci, acl int32
	var Fn, acm, acn, Fo, Fp, aco, acp, Fq, acq, acr, Fr, acs, act, Fs, acu, acv int32
	var Ft, acw, acx, Fu, acy, acz, Fv, Fw, Fx, Fy, fF, acA, Fz, acB, FA, FB int32
	var acC, acD, FC, acE, FD, acF, ix, Y, acG, acH, FE, acI, FF, dZ, FG, FH int32
	var acJ, iy, acK, FI, acL, acM, FJ, acN, acO, FK, acP, acQ, FL, FM, FN, iz int32
	var FO, acR, acS, FP, acT, FQ, d0, FR, FS, acU, iA, acV, FT, FU, acW, acX int32
	var FV, acY, acZ, FW, ac0, ac1, FX, FY, nT, FZ, ac2, F0, ac3, F1, ac4, ac5 int32
	var ac6, F2, ac7, F3, d1, F4, F5, ac8, iB, ac9, F6, ada, adb, F7, adc, add int32
	var F8, ade, adf, F9, Ga, Gb, iC, Gc, adg, adh, Gd, adi, Ge, d2, Gf, Gg int32
	var adj, iD, adk, Gh, Gi, adl, adm, Gj, adn, ado, Gk, adp, adq, Gl, Gm, nU int32
	var Gn, adr, Go, ads, Gp, adt, adu, nV, nW, bJ, adv, adw, Gq, adx, ady, nX int32
	var Gr, iE, Gs, adz, Gt, nY, adA, d3, nZ, n0, iF, n1, Gu, Gv, Gw, n2 int32
	var Gx, Gy, Gz, n3, n4, GA, GB, GC, GD, iG, GE, cj, GF, iH, adB, GG int32
	var adC, GH, GI, iI, adD, adE, GJ, GK, iJ, n5, adF, adG, adH, GL, GM, GN int32
	var GO, fG, n6, GP, adI, adJ, n7, adK, GQ, adL, GR, GS, GT, adM, n8, GU int32
	var iK, GV, d4, U, iL, GW, GX, fH, iM, n9, GY, oa, adN, adO, adP, GZ int32
	var adQ, fI, G1, adR, adS, ob, G2, G3, G4, G5, G6, oc, G7, G8, G9, fJ int32
	var iN, od, Ha, adT, adU, adV, Hb, adW, fK, adX, adY, oe, Hc, Hd, He, Hf int32
	var Hg, Hh, of, Hi, iO, og, Hj, d5, adZ, ad0, Hk, Hl, ad1, Hm, ad2, oh int32
	var Hn, Ho, Hp, Hq, Hr, Hs, Ht, ad3, ad4, Hu, Hv, Hw, ad5, ad6, Hx, Hy int32
	var Hz, HA, ad7, ad8, ad9, HB, aea, aeb, aec, HC, HD, oi, fL, ck, cZ, aed int32
	var aee, oj, aef, ok, ol, om, HE, HF, aeg, HG, on, oo, op, aeh, iP, oq int32
	var HH, iQ, or, HI, os, ot, iR, ou, HJ, aei, iS, ov, ow, ox, oy, oz int32
	var oA, aej, iT, aek, iU, ael, iV, oB, HK, iW, oC, iX, oD, oE, oF, oG int32
	var oH, iY, aem, iZ, aen, i0, oI, HL, HM, aeo, oJ, aep, HN, HO, aeq, cl int32
	var oK, Z, aer, HP, aP, HQ, HR, aes, aet, HS, HT, aeu, HU, aev, HV, aew int32
	var HW, aex, HX, aey, HY, aez, HZ, H0, H1, H2, fM, H3, aeA, aeB, H4, H5 int32
	var aQ, H6, H7, aeC, aeD, H8, aeE, H9, aeF, Ia, aeG, Ib, aeH, Ic, aeI, Id int32
	var aeJ, Ie, If, Ig, Ih, fN, Ii, aeK, aeL, Ij, Ik, c0, aeM, Il, aeN, Im int32
	var aeO, In, aeP, Io, Ip, fO, aeQ, aeR, Iq, c1, aeS, Ir, aeT, Is, aeU, It int32
	var aeV, Iu, Iv, fP, aeW, aeX, aeY, oL, aeZ, Iw, Ix, Iy, oM, i1, ae0, ae1 int32
	var Iz, ae2, d6, H, bq, V, d7, r, i2, ae3, ae4, IA, IB, IC, ID, IE int32
	var IF, oN, IG, oO, cm, i3, ae5, IH, II, ae6, oP, IJ, ae7, ae8, IK, IL int32
	var IM, IN, IO, IP, i4, oQ, IQ, oR, ae9, IR, IS, oS, IT, oT, oU, IU int32
	var IV, IW, oV, oW, IX, i5, afa, cn, IY, afb, IZ, I0, afc, oX, afd, I1 int32
	var I2, I3, I4, oY, I5, oZ, I6, I7, I8, bK, d8, I9, o0, Ja, Jb, afe int32
	var aff, Jc, afg, i6, afh, Jd, Je, fQ, o1, Jf, Jg, afi, Jh, afj, i7, Ji int32
	var Jj, Jk, o2, Jl, Jm, bL, d9, Jn, Jo, Jp, afk, o3, afl, Jq, afm, afn int32
	var o4, Jr, Js, fR, o5, Jt, afo, Ju, afp, afq, Jv, Jw, Jx, fS, fT, Jy int32
	var o6, Jz, afr, JA, afs, o7, aft, JB, JC, JD, JE, JF, o8, ea, fU, JG int32
	var JH, JI, afu, o9, afv, afw, JJ, JK, JL, bM, co, JM, JN, pa, JO, JP int32
	var afx, JQ, afy, afz, JR, afA, afB, pb, afC, JS, pc, JT, JU, br, cp, JV int32
	var JW, afD, pd, JX, afE, JY, afF, JZ, afG, pe, afH, afI, J0, pf, pg, J1 int32
	var J2, i8, ph, J3, afJ, i9, J4, aR, aS, aT, afK, fV, J5, pi, ai, afL int32
	var afM, afN, J6, bN, J7, J8, afO, J9, Ka, afP, Kb, afQ, Kc, afR, Kd, afS int32
	var Ke, afT, Kf, afU, ja, afV, Kg, fW, Kh, afW, Ki, afX, Kj, afY, Kk, afZ int32
	var af0, c2, Kl, Km, af1, Kn, af2, Ko, af3, af4, Kp, af5, Kq, af6, Kr, bO int32
	var Ks, Kt, af7, Ku, af8, Kv, af9, Kw, Kx, aga, Ky, agb, Kz, agc, KA, agd int32
	var jb, age, KB, KC, fX, KD, KE, KF, agf, agg, KG, agh, KH, pj, KI, KJ int32
	var agi, KK, jc, agj, KL, KM, KN, agk, KO, agl, KP, agm, agn, ago, jd, KQ int32
	var aU, KR, KS, agp, agq, KT, agr, KU, ags, KV, KW, agt, KX, agu, KY, agv int32
	var KZ, agw, K0, K1, K2, K3, fY, K4, K5, agx, agy, K6, agz, K7, K8, agA int32
	var agB, K9, pk, agC, La, agD, Lb, Lc, pl, Ld, pm, Le, agE, agF, agG, je int32
	var eb, bs, bt, agH, bP, agI, ec, aV, bQ, al, pn, Lf, Lg, Lh, po, Li int32
	var Lj, Lk, fZ, bR, f0, pp, Ll, pq, pr, f1, ps, pt, Lm, agJ, pu, Ln int32
	var jf, ed, agK, Lo, Lp, agL, agM, pv, agN, ee, agO, agP, jg, pw, Lq, jh int32
	var ef, agQ, agR, agS, Lr, Ls, Lt, agT, Lu, Lv, agU, px, Lw, Lx, ji, Ly int32
	var Lz, f2, bS, f3, jj, LA, py, pz, f4, pA, pB, LB, agV, pC, LC, jk int32
	var eg, agW, LD, LE, agX, agY, pD, agZ, eh, ag0, ag1, jl, pE, LF, jm, ei int32
	var ag2, ag3, ag4, LG, LH, LI, ag5, LJ, LK, ag6, LL, LM, LN, pF, LO, LP int32
	var f5, bT, f6, ej, pG, pH, f7, pI, pJ, LQ, ag7, pK, LR, jn, ek, ag8 int32
	var LS, LT, ag9, aha, pL, ahb, el, ahc, ahd, jo, pM, LU, jp, em, ahe, ahf int32
	var ahg, LV, LW, LX, ahh, LY, LZ, ahi, aF, L0, en, pN, pO, L3, L4, Ma int32
	var pP, pQ, Mb, Mc, eo, Md, f8, Me, pR, Mf, Mg, Mh, pS, Mi, Mj, Mk int32
	var Ml, ahj, ahk, Mm, pT, Mn, ahl, ahm, ep, eq, bU, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, ahn, Mo, aho, ahp, ahq, aW, aX int32
	var aY, bu, aZ, bv, a0, a1, a2, a3, a4, a5, bw, a6, a7, a8, a9, ahr int32
	var ahs, aht, Mp, pU, pV, Mq, pW, pX, pY, pZ, p0, p1, p2, p3, p4, Mr int32
	var Ms, Mt, ba, q, aa, bV, er, f9, ga, gb, p5, jE, F, ahu, Mu, Mv int32
	var Mw, Mx, gc, ahv, ahw, ahx, My, ahy, Mz, ahz, MA, MB, ahA, ahB, MC, ahC int32
	var ahD, ahE, ahF, ahG, ahH, ahI, p6, ahJ, p7, ahK, ahL, ahM, ahN, ahO, ahP, MD int32
	var ME, MF, p8, es, gd, et, MG, MH, p9, qa, MI, ahQ, ahR, ahS, qb, ahT int32
	var ahU, ahV, ahW, ahX, ahY, ahZ, bx, am, aG, aH, aI, aJ, aK, bb, by, qc int32
	var ah0, MJ, ah1, MK, ah2, ah3, ah4, ah5, ge, ah6, ML, MM, qd, qe, qf, ah7 int32
	var ah8, MN, ah9, aia, qg, MO, aib, aic, aid, jF, aie, MP, MQ, qh, jG, aif int32
	var aig, aih, aii, jH, aij, aik, MR, ail, aim, ain, jI, aio, MS, gf, aip, aiq int32
	var air, ais, MT, gg, jJ, C, jK, gh, jL, gi, gj, gk, gl, gm, gn, ait int32
	var aiu, aiv, aiw, aix, aiy, aiz, aiA, c3, c4, g, f, aiB, MU, MV, qi, MW int32
	var qj, MX, aiC, qk, aiD, aiE, aiF, aiG, aiH, aiI, aiJ, aiK, MY, MZ int32
	var M0, M1 float64
	var aiL, M2, aiM int64
	_, _, _ = Nw, NI, ahD
	bW = 0
	M3 = m.G0
	ql = M3 - 288
	m.G0 = ql
	i = l0
	c = ql
	qm = -1
	Q = bW
	gp = bW
	l = bW
	o = bW
	p = bW
	K = bW
	L = bW
	c5 = bW
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch qm - 1 {
	case 0:
		cu = Q
		r4 = gp
		bA = l
		bB = o
		bY = p
		cv = K
		cw = L
		cx = c5
		goto as
	case 1:
		u = Q
		rb = gp
		y = K
		z = L
		aL = c5
		goto at
	case 2:
		qt = gp
		goto au
	default:
	}
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = qn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = qn
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	cq = c5 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	m.StepsLeft = b - 1
	M4 = Fn7775(m, c+248, 8, i)
	a = m.M
	b = m.StepsLeft
	M5 = m.ExcPending
	if M5 != 0 {
		g = i
		f = c
		goto a
	}
	eu = 0
	if M4 < 8 {
		c3 = c
		c4 = eu
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	M6 = Fn10583(m, c+248, 10813024, 8)
	a = m.M
	b = m.StepsLeft
	if M6 != 0 {
		c3 = c
		c4 = eu
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	bz = Fn7887(m, c+84)
	a = m.M
	b = m.StepsLeft
	M7 = m.ExcPending
	if M7 != 0 {
		g = i
		f = c
		goto a
	}
	if bz != 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bz
	if bz == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	qp = Fn7888(m, bz)
	a = m.M
	b = m.StepsLeft
	Nb = m.ExcPending
	if Nb != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = qp
	if qp == 0 {
		goto bL
	}
	qq = c + 84
	qr = c + 8
	qs = 0
	if 0|base.B2i32(qr == qs) == qs {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.G0 = c3 + 288
	m.StepsLeft = b
	return c4
a:
	aiB = int32(m.ExcTag)
	aiM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aiB == 0 {
		goto bO
	}
	m.ExcPending = 1
bP:
	m.StepsLeft = b
	return 0
w:
	goto bN
T:
	ait = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ait != 0 {
		goto bQ
	}
bR:
	if jJ != 0 {
		goto bS
	}
bT:
	if jK == 0 {
		c3 = C
		c4 = jL
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C)+264)) = gj
	*(*int32)(unsafe.Add(a, uint32(C)+260)) = gi
	*(*int32)(unsafe.Add(a, uint32(C)+268)) = gk
	*(*int32)(unsafe.Add(a, uint32(C)+276)) = gh
	*(*int32)(unsafe.Add(a, uint32(C)+280)) = gl
	*(*int32)(unsafe.Add(a, uint32(C)+284)) = gm
	aiz = gn & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+275)) = uint8(aiz)
	m.StepsLeft = b - 1
	Fn4930(m, jK)
	a = m.M
	b = m.StepsLeft
	aiA = m.ExcPending
	if aiA != 0 {
		g = gg
		f = C
		goto a
	}
	c3 = C
	c4 = jL
	goto w
av:
	ah2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25]))) = ah2
	ah3 = *(*int32)(unsafe.Add(a, uint32(q)+48))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[26]))) = base.B2i32(ah3 == 1)
	*(*int32)(unsafe.Add(a, uint32(q)+260)) = bV
	*(*int32)(unsafe.Add(a, uint32(q)+264)) = er
	*(*int32)(unsafe.Add(a, uint32(q)+268)) = f9
	*(*int32)(unsafe.Add(a, uint32(q)+276)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+280)) = ga
	*(*int32)(unsafe.Add(a, uint32(q)+284)) = gb
	*(*uint8)(unsafe.Add(a, uint32(q)+275)) = uint8(jE)
	m.StepsLeft = b - 1
	Fn7881(m, q+80, q+76)
	a = m.M
	b = m.StepsLeft
	ah4 = m.ExcPending
	if ah4 != 0 {
		g = ba
		f = q
		goto a
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(q)+52))
	switch ah5 - 2 {
	case 0:
		goto bU
	default:
	case 2, 4:
		goto bV
	}
	ain = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	if ain != 0 {
		goto G
	}
	jI = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aio = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if uint32(aio) <= uint32(jI) {
		goto G
	}
	MS = jI << 2
	gf = 0
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aip = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if uint32(gf) < uint32(aip) {
		goto bY
	}
	jI = jI + 1
	goto bW
p:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = aK
	qc = bb & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(qc)
	m.StepsLeft = b - 1
	Fn7881(m, c+80, c+76)
	a = m.M
	b = m.StepsLeft
	ah0 = m.ExcPending
	if ah0 != 0 {
		g = i
		f = c
		goto a
	}
	MJ = 0
	if qc != 0 {
		gg = i
		jJ = by
		C = c
		jK = bx
		gh = am
		jL = MJ
		gi = aG
		gj = aH
		gk = aI
		gl = aJ
		gm = aK
		gn = bb
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = aK
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(qc)
	m.StepsLeft = b - 1
	Fn7713(m, am)
	a = m.M
	b = m.StepsLeft
	ah1 = m.ExcPending
	if ah1 != 0 {
		g = i
		f = c
		goto a
	}
	gg = i
	jJ = by
	C = c
	jK = bx
	gh = am
	jL = MJ
	gi = aG
	gj = aH
	gk = aI
	gl = aJ
	gm = aK
	gn = bb
	goto T
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c))) = rk
	m.StepsLeft = b - 1
	Fn7708(m, 8745279, c)
	a = m.M
	b = m.StepsLeft
	ahZ = m.ExcPending
	if ahZ != 0 {
		g = i
		f = c
		goto a
	}
	bx = 0
	am = u
	aG = l
	aH = o
	aI = p
	aJ = y
	aK = z
	bb = aL
	by = 0
	goto p
as:
	if r4 == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = cw
	ahX = cx & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(ahX)
	m.StepsLeft = b - 1
	Fn7708(m, 8754125, 0)
	a = m.M
	b = m.StepsLeft
	ahY = m.ExcPending
	if ahY != 0 {
		g = i
		f = c
		goto a
	}
	bx = bA
	am = cu
	aG = bA
	aH = bB
	aI = bY
	aJ = cv
	aK = cw
	bb = cx
	by = bB
	goto p
at:
	if rb != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	J = aL & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	N7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	jZ = 0
	if base.B2i32(N7 == jZ)|base.B2i32(rd == jZ) != 0 {
		re = jZ
		goto b2
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(rd)+8))
	re = N8 & 128
b2:
	if re == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rf = c - -64
	rg = c + 60
	rh = c + 44
	gs = 0
	N9 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(N9 == gs)|base.B2i32(eA == gs) != 0 {
		gt = gs
		goto V
	}
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+8)))
	if Oa&128 == 0 {
		gt = gs
		goto V
	}
	if rf != 0 {
		goto b3
	}
	ri = 0
b4:
	if rg != 0 {
		goto b5
	}
	rj = ri
b6:
	if rh == 0 {
		gt = rj
		goto V
	}
	Od = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+160)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = Od
	gt = 128
V:
	if gt == 0 {
		goto U
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if Oe != 1 {
		goto U
	}
	Of = *(*int32)(unsafe.Add(a, uint32(c)+64))
	M0 = float64(0.0254)
	M1 = float64(0.5)
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28]))) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_convert_i32_u(Of), M0), M1))
	Og = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29]))) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_convert_i32_u(Og), M0), M1))
U:
	rk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch rk {
	case 0:
		goto b7
	default:
		goto bZ
	case 2, 6:
		goto aw
	case 3:
		goto b8
	case 4:
		goto b9
	}
au:
	if qt != 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	cr = c5 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	qv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if qv != 0 {
		goto cb
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	Nh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn7835(m, Nh, i, 4098)
	a = m.M
	b = m.StepsLeft
	Ni = m.ExcPending
	if Ni != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	jM = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if jM != 0 {
		goto cd
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	t = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jN = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(t == jN)|base.B2i32(cs == jN) == jN {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	qS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jY = 0
	an = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(qS == jY)|base.B2i32(an == jY) == jY {
		goto ch
	}
ci:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	q2 = 0
	if base.B2i32(6 < uint32(q1))|base.B2i32(int32(1)<<(uint(q1)%32)&84 == q2) == q2 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	m.StepsLeft = b - 1
	q4 = Fn7711(m, q0, qZ)
	a = m.M
	b = m.StepsLeft
	NY = m.ExcPending
	if NY != 0 {
		g = i
		f = c
		goto a
	}
	c7 = q4
	c8 = L
	bX = q4
ck:
	ey = base.B2i32(bX == 0)
	if bX == 0 {
		goto cl
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q6 == 16 {
		goto cm
	}
	if 7 < q6 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = c8
	ez = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ez == 0 {
		goto H
	}
	N2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+440)))
	if 7 < uint32(N2) {
		goto H
	}
	N3 = 8
	*(*uint8)(unsafe.Add(a, uint32(ez)+441)) = uint8(N3)
	N4 = *(*int32)(unsafe.Add(a, uint32(ez)+224))
	*(*int32)(unsafe.Add(a, uint32(ez)+224)) = N4 | 4
H:
	q8 = c + 84
	q9 = c + 8
	ra = 0
	if 0|base.B2i32(q9 == ra) == ra {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(bz)+828)) = 8192
	*(*int32)(unsafe.Add(a, uint32(bz)+216)) = 32768
	M8 = *(*int32)(unsafe.Add(a, uint32(bz)+220))
	*(*int32)(unsafe.Add(a, uint32(bz)+220)) = M8 | 3145728
	qo = 0
	m.StepsLeft = b - 1
	Fn7835(m, bz, qo, qo)
	a = m.M
	b = m.StepsLeft
	M9 = m.ExcPending
	if M9 != 0 {
		g = i
		f = c
		goto a
	}
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	Fn7708(m, 8730356, 0)
	a = m.M
	b = m.StepsLeft
	Na = m.ExcPending
	if Na != 0 {
		g = i
		f = c
		goto a
	}
	c3 = c
	c4 = eu
	goto w
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	Fn7708(m, 8730306, 0)
	a = m.M
	b = m.StepsLeft
	Nc = m.ExcPending
	if Nc != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	Fn7881(m, c+80, 0)
	a = m.M
	b = m.StepsLeft
	Nd = m.ExcPending
	if Nd != 0 {
		g = i
		f = c
		goto a
	}
	c3 = c
	c4 = eu
	goto w
co:
	qt = eu
	goto au
bM:
	*(*int32)(unsafe.Add(a, uint32(qq)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(qq))) = qr
	goto co
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	qu = c5 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(qu)
	m.StepsLeft = b - 1
	Fn7708(m, 8754259, 0)
	a = m.M
	b = m.StepsLeft
	Ne = m.ExcPending
	if Ne != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(qu)
	m.StepsLeft = b - 1
	Fn7881(m, c+80, c+76)
	a = m.M
	b = m.StepsLeft
	Nf = m.ExcPending
	if Nf != 0 {
		g = i
		f = c
		goto a
	}
	c3 = c
	c4 = 0
	goto w
cb:
	Ng = 8
	*(*uint8)(unsafe.Add(a, uint32(qv)+445)) = uint8(Ng)
	goto cc
cd:
	qw = 2147483647
	*(*int32)(unsafe.Add(a, uint32(jM)+784)) = qw
	*(*int32)(unsafe.Add(a, uint32(jM)+780)) = qw
	goto ce
cp:
	m.StepsLeft = b - 1
	Fn7791(m, t, 8619100)
	a = m.M
	b = m.StepsLeft
	NL = m.ExcPending
	if NL != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.StepsLeft = b - 1
	Fn7791(m, t, 8619075)
	a = m.M
	b = m.StepsLeft
	NK = m.ExcPending
	if NK != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t)+445)))
	if 7 < uint32(W) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t)+832)) = 17
	jO = cs + 32
	gq = 8 - W
	m.StepsLeft = b - 1
	Fn7833(m, t, jO+W, gq)
	a = m.M
	b = m.StepsLeft
	Nj = m.ExcPending
	if Nj != 0 {
		g = i
		f = c
		goto a
	}
	jP = 8
	*(*uint8)(unsafe.Add(a, uint32(t)+445)) = uint8(jP)
	if uint32(jP) < uint32(gq) {
		jQ = jP
		goto ay
	}
	if gq != 0 {
		jQ = gq
		goto ay
	}
	jR = -1
az:
	if jR != 0 {
		goto cr
	}
	if 2 < uint32(W) {
		goto ax
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(t)+216))
	*(*int32)(unsafe.Add(a, uint32(t)+216)) = Nn | 4096
ax:
	m.StepsLeft = b - 1
	qC = Fn7838(m, t)
	a = m.M
	b = m.StepsLeft
	Np = m.ExcPending
	if Np != 0 {
		g = i
		f = c
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(t)+388))
	if qD != 1229209940 {
		goto cs
	}
	jW = qC
ct:
	gr = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if gr&1 == 0 {
		goto cq
	}
	if gr&2 == 0 {
		goto cu
	}
cv:
	if gr&8 != 0 {
		goto cw
	}
	qM = gr
cx:
	*(*int32)(unsafe.Add(a, uint32(t)+216)) = qM | 4
	NE = m.G0
	qN = NE - 16
	*(*int32)(unsafe.Add(a, uint32(qN)+11)) = base.I32_rotr(int32(1229209940), int32(24))&16711935 | base.I32_rotr(int32(4456532), int32(8))
	if t == 0 {
		goto aA
	}
	qO = *(*int32)(unsafe.Add(a, uint32(t)+724))
	if qO == 0 {
		goto aA
	}
	qP = *(*int32)(unsafe.Add(a, uint32(t)+728))
	qQ = 5
	ex = qP + qO*qQ - qQ
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NF = *(*int32)(unsafe.Add(a, uint32(qN)+11))
	NG = *(*int32)(unsafe.Add(a, uint32(ex)))
	if NF == NG {
		goto cz
	}
	if uint32(qP) < uint32(ex) {
		ex = ex - 5
		goto cy
	}
aA:
	jX = 0
cA:
	if jX != 0 {
		goto cB
	}
	qR = jW
cC:
	*(*int32)(unsafe.Add(a, uint32(t)+412)) = qR
	goto cg
cD:
	m.StepsLeft = b - 1
	Fn7785(m, t, 8555866)
	a = m.M
	b = m.StepsLeft
	No = m.ExcPending
	if No != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if 7 < uint32(W) {
		goto cE
	}
	qx = 8
	if uint32(qx) < uint32(W+jQ) {
		goto cF
	}
	qy = jQ
cG:
	m.StepsLeft = b - 1
	Nk = Fn10583(m, jO+W, W+10813024, qy)
	a = m.M
	b = m.StepsLeft
	jR = Nk
	goto az
cE:
	jR = -1
	goto az
cF:
	qy = qx - W
	goto cG
cr:
	if uint32(W) <= 3 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	Fn7785(m, t, 8494611)
	a = m.M
	b = m.StepsLeft
	Nm = m.ExcPending
	if Nm != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	jS = 4 - W
	qz = 8
	if uint32(qz) < uint32(jS) {
		jT = qz
		goto aB
	}
	if jS != 0 {
		jT = jS
		goto aB
	}
	jU = -1
aC:
	if jU != 0 {
		goto cD
	}
	goto cI
aB:
	if 7 < uint32(W) {
		goto cJ
	}
	qA = 8
	if uint32(qA) < uint32(W+jT) {
		goto cK
	}
	qB = jT
cL:
	m.StepsLeft = b - 1
	Nl = Fn10583(m, jO+W, W+10813024, qB)
	a = m.M
	b = m.StepsLeft
	jU = Nl
	goto aC
cJ:
	jU = -1
	goto aC
cK:
	qB = qA - W
	goto cL
cs:
	ev = qC
	c6 = qD
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if qE&4 != 0 {
		goto cN
	}
cO:
	if c6 != 1229278788 {
		goto cP
	}
	m.StepsLeft = b - 1
	Fn7843(m, t, cs, ev)
	a = m.M
	b = m.StepsLeft
	Nr = m.ExcPending
	if Nr != 0 {
		g = i
		f = c
		goto a
	}
I:
	m.StepsLeft = b - 1
	qK = Fn7838(m, t)
	a = m.M
	b = m.StepsLeft
	NA = m.ExcPending
	if NA != 0 {
		g = i
		f = c
		goto a
	}
	qL = *(*int32)(unsafe.Add(a, uint32(t)+388))
	if qL != 1229209940 {
		ev = qK
		c6 = qL
		goto cM
	}
	jW = qK
	goto ct
cN:
	*(*int32)(unsafe.Add(a, uint32(t)+216)) = qE | 8200
	goto cO
cQ:
	Ns = m.G0
	qF = Ns - 16
	qG = 16711935
	*(*int32)(unsafe.Add(a, uint32(qF)+11)) = base.I32_rotr(c6, int32(24))&qG | base.I32_rotr(c6&qG, int32(8))
	if t == 0 {
		goto aD
	}
	qH = *(*int32)(unsafe.Add(a, uint32(t)+724))
	if qH == 0 {
		goto aD
	}
	qI = *(*int32)(unsafe.Add(a, uint32(t)+728))
	qJ = 5
	ew = qI + qH*qJ - qJ
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(qF)+11))
	Nu = *(*int32)(unsafe.Add(a, uint32(ew)))
	if Nt == Nu {
		goto cS
	}
	if uint32(qI) < uint32(ew) {
		ew = ew - 5
		goto cR
	}
aD:
	jV = 0
cT:
	if jV != 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn7843(m, t, cs, ev)
	a = m.M
	b = m.StepsLeft
	Nz = m.ExcPending
	if Nz != 0 {
		g = i
		f = c
		goto a
	}
	goto I
cP:
	if c6 != 1229472850 {
		goto cQ
	}
	m.StepsLeft = b - 1
	Fn7843(m, t, cs, ev)
	a = m.M
	b = m.StepsLeft
	Nq = m.ExcPending
	if Nq != 0 {
		g = i
		f = c
		goto a
	}
	goto I
cS:
	Nv = int32(*(*uint8)(unsafe.Add(a, uint32(ew+4))))
	jV = Nv
	goto cT
cU:
	m.StepsLeft = b - 1
	Nw = Fn7841(m, t, cs, ev, jV)
	a = m.M
	b = m.StepsLeft
	Nx = m.ExcPending
	if Nx != 0 {
		g = i
		f = c
		goto a
	}
	if c6 != 1347179589 {
		goto I
	}
	Ny = *(*int32)(unsafe.Add(a, uint32(t)+216))
	*(*int32)(unsafe.Add(a, uint32(t)+216)) = Ny | 2
	goto I
cu:
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+439)))
	if NB == 3 {
		goto cp
	}
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn7795(m, t, 8572235)
	a = m.M
	b = m.StepsLeft
	NC = m.ExcPending
	if NC != 0 {
		g = i
		f = c
		goto a
	}
	ND = *(*int32)(unsafe.Add(a, uint32(t)+216))
	qM = ND
	goto cx
cz:
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(ex+4))))
	jX = NH
	goto cA
cB:
	m.StepsLeft = b - 1
	NI = Fn7841(m, t, cs, jW, jX)
	a = m.M
	b = m.StepsLeft
	NJ = m.ExcPending
	if NJ != 0 {
		g = i
		f = c
		goto a
	}
	qR = 0
	goto cC
ch:
	qT = c + 72
	if qT != 0 {
		goto cV
	}
cW:
	qU = c + 68
	if qU != 0 {
		goto cX
	}
cY:
	qV = c + 56
	if qV != 0 {
		goto cZ
	}
c0:
	qW = c + 52
	if qW != 0 {
		goto c1
	}
c2:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(an)+28)))
	qY = c + 48
	if qY != 0 {
		goto c3
	}
c4:
	NQ = *(*int32)(unsafe.Add(a, uint32(an)))
	NR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	NS = int32(*(*uint8)(unsafe.Add(a, uint32(an)+24)))
	NT = int32(*(*uint8)(unsafe.Add(a, uint32(an)+25)))
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+26)))
	NV = int32(*(*uint8)(unsafe.Add(a, uint32(an)+27)))
	m.StepsLeft = b - 1
	Fn7897(m, qS, NQ, NR, NS, NT, qX, NU, NV)
	a = m.M
	b = m.StepsLeft
	NW = m.ExcPending
	if NW != 0 {
		g = i
		f = c
		goto a
	}
	goto ci
cV:
	NM = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = NM
	goto cW
cX:
	NN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(qU))) = NN
	goto cY
cZ:
	NO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+24)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = NO
	goto c0
c1:
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+25)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = NP
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(qY))) = qX
	goto c4
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	m.StepsLeft = b - 1
	q3 = Fn7712(m, q0, qZ)
	a = m.M
	b = m.StepsLeft
	NX = m.ExcPending
	if NX != 0 {
		g = i
		f = c
		goto a
	}
	c7 = K
	c8 = q3
	bX = q3
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = c8
	q5 = 0
	m.StepsLeft = b - 1
	Fn7708(m, 8730406, q5)
	a = m.M
	b = m.StepsLeft
	NZ = m.ExcPending
	if NZ != 0 {
		g = i
		f = c
		goto a
	}
	bx = q5
	am = bX
	aG = l
	aH = o
	aI = p
	aJ = c7
	aK = c8
	bb = ey
	by = 0
	goto p
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if c9 != 0 {
		goto c5
	}
c6:
	goto H
c5:
	q7 = *(*int32)(unsafe.Add(a, uint32(c9)+220))
	if q7&64 != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c9)+220)) = q7 | 16384
	N1 = *(*int32)(unsafe.Add(a, uint32(c9)+224))
	*(*int32)(unsafe.Add(a, uint32(c9)+224)) = N1 | 1024
c8:
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn7794(m, c9, 8482556)
	a = m.M
	b = m.StepsLeft
	N0 = m.ExcPending
	if N0 != 0 {
		g = i
		f = c
		goto a
	}
	goto c8
c9:
	u = bX
	rb = 0
	y = c7
	z = c8
	aL = ey
	goto at
cn:
	*(*int32)(unsafe.Add(a, uint32(q8)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q8))) = q9
	goto c9
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	N5 = aL & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(N5)
	rc = 0
	m.StepsLeft = b - 1
	Fn7708(m, 8754173, rc)
	a = m.M
	b = m.StepsLeft
	N6 = m.ExcPending
	if N6 != 0 {
		g = i
		f = c
		goto a
	}
	bx = rc
	am = u
	aG = l
	aH = o
	aI = p
	aJ = y
	aK = z
	bb = aL
	by = 0
	goto p
b3:
	Ob = *(*int32)(unsafe.Add(a, uint32(eA)+152))
	*(*int32)(unsafe.Add(a, uint32(rf))) = Ob
	ri = 128
	goto b4
b5:
	Oc = *(*int32)(unsafe.Add(a, uint32(eA)+156))
	*(*int32)(unsafe.Add(a, uint32(rg))) = Oc
	rj = 128
	goto b6
z:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	gC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if gC == 0 {
		goto aE
	}
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+436)))
	if OZ == 0 {
		goto aE
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(gC)+224))
	*(*int32)(unsafe.Add(a, uint32(gC)+224)) = O0 | 2
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	D = *(*int32)(unsafe.Add(a, uint32(c)+76))
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if R != 0 {
		goto da
	}
db:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	Pi = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rZ = 0
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(Pi == rZ)|base.B2i32(r0 == rZ) != 0 {
		goto dc
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(r0)+12))
	ae = Pj
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	Pk = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Pl = Fn7704(m, ae, Pk)
	a = m.M
	b = m.StepsLeft
	Pm = m.ExcPending
	if Pm != 0 {
		g = i
		f = c
		goto a
	}
	eK = 0
	if Pl != 0 {
		bx = eK
		am = u
		aG = l
		aH = o
		aI = ae
		aJ = y
		aK = z
		bb = aL
		by = eK
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	Pn = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	aM = Fn4990(m, Pn*ae)
	a = m.M
	b = m.StepsLeft
	Po = m.ExcPending
	if Po != 0 {
		g = i
		f = c
		goto a
	}
	if aM == 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	Pq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Pr = Fn7704(m, Pq, 4)
	a = m.M
	b = m.StepsLeft
	Ps = m.ExcPending
	if Ps != 0 {
		g = i
		f = c
		goto a
	}
	if Pr != 0 {
		bx = eK
		am = u
		aG = l
		aH = aM
		aI = ae
		aJ = y
		aK = z
		bb = aL
		by = aM
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	Pt = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	gI = Fn4990(m, Pt<<2)
	a = m.M
	b = m.StepsLeft
	Pu = m.ExcPending
	if Pu != 0 {
		g = i
		f = c
		goto a
	}
	if gI == 0 {
		goto df
	}
	r1 = c + 84
	r2 = c + 8
	r3 = 0
	if 0|base.B2i32(r2 == r3) == r3 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gB
	goto z
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gz = 0
	if base.B2i32(rC == gz)|base.B2i32(rD == gz) != 0 {
		j7 = gz
		goto aF
	}
	OP = int32(*(*uint16)(unsafe.Add(a, uint32(rC)+432)))
	if OP == 0 {
		j7 = gz
		goto aF
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(rD)+8))
	j7 = OQ & 16
aF:
	if j7 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	OR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	rE = 0
	gA = c + 24
	if base.B2i32(OR == rE)|base.B2i32(eE == rE) != 0 {
		goto A
	}
	OS = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+8)))
	if OS&16 == 0 {
		goto A
	}
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+25)))
	if OT == 3 {
		goto dh
	}
	if gA != 0 {
		goto di
	}
A:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+2)))
	OU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if OU == 16 {
		goto dj
	}
	OX = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+6)))
	OY = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+4)))
	gB = OX + (OY<<8 + rF<<16)
	goto J
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	dd = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if dd != 0 {
		goto dk
	}
dl:
	goto aw
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	m.StepsLeft = b - 1
	rs = Fn4990(m, 768)
	a = m.M
	b = m.StepsLeft
	Ox = m.ExcPending
	if Ox != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = rs
	if rs == 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	ru = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ru <= 7 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 256
	eC = 2
	dc = 0
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc == 256 {
		goto aG
	}
	OD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(OD+eC))) = uint8(dc)
	OE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	rw = 1
	*(*uint8)(unsafe.Add(a, uint32(OE+eC-rw))) = uint8(dc)
	OF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(OF+eC-2))) = uint8(dc)
	eC = eC + 3
	dc = dc + rw
	goto do
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rl = c + 32
	j0 = 0
	Oh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(rl == j0)|(base.B2i32(Oh == j0)|base.B2i32(gu == j0)) != 0 {
		goto aH
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	if Oi&8 == 0 {
		goto aH
	}
	Oj = *(*int32)(unsafe.Add(a, uint32(gu)+16))
	*(*int32)(unsafe.Add(a, uint32(rl))) = Oj
	Ok = int32(*(*uint16)(unsafe.Add(a, uint32(gu)+20)))
	*(*int32)(unsafe.Add(a, uint32(c+40))) = Ok
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gv = 0
	if base.B2i32(rm == gv)|base.B2i32(rn == gv) != 0 {
		j1 = gv
		goto aI
	}
	Ol = int32(*(*uint16)(unsafe.Add(a, uint32(rm)+432)))
	if Ol == 0 {
		j1 = gv
		goto aI
	}
	Om = *(*int32)(unsafe.Add(a, uint32(rn)+8))
	j1 = Om & 16
aI:
	if j1 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	On = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gw = c + 20
	ro = c + 36
	rp = 0
	if base.B2i32(On == rp)|base.B2i32(eB == rp) != 0 {
		goto W
	}
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+8)))
	if Oo&16 == 0 {
		goto W
	}
	Op = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+25)))
	if Op == 3 {
		goto dp
	}
	if gw == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
aJ:
	if ro == 0 {
		goto W
	}
	Or = int32(*(*uint16)(unsafe.Add(a, uint32(eB)+22)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = Or
W:
	j2 = 1
	j3 = u + 6200
	da = 0
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Os = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Os <= da {
		goto z
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(Ot+da))))
	*(*int32)(unsafe.Add(a, uint32(j3))) = int32(uint32((Ou^-1)&254) >> 1)
	Ov = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(Ov+da))))
	rq = 0
	if Ow|base.B2i32(j2 == rq) == rq {
		goto dr
	}
	rr = j2
ds:
	j2 = rr
	j3 = j3 + 4
	da = da + 1
	goto dq
dp:
	if gw != 0 {
		goto dt
	}
du:
	goto aJ
dt:
	Oq = *(*int32)(unsafe.Add(a, uint32(eB)+116))
	*(*int32)(unsafe.Add(a, uint32(gw))) = Oq
	goto du
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = da
	rr = 0
	goto ds
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rt = 0
	m.StepsLeft = b - 1
	Fn7708(m, 8740870, rt)
	a = m.M
	b = m.StepsLeft
	Oy = m.ExcPending
	if Oy != 0 {
		g = i
		f = c
		goto a
	}
	bx = rt
	am = u
	aG = l
	aH = o
	aI = p
	aJ = y
	aK = z
	bb = aL
	by = 0
	goto p
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rx = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ry = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gx = 0
	if base.B2i32(rx == gx)|base.B2i32(ry == gx) != 0 {
		j6 = gx
		goto aK
	}
	OG = int32(*(*uint16)(unsafe.Add(a, uint32(rx)+432)))
	if OG == 0 {
		j6 = gx
		goto aK
	}
	OH = *(*int32)(unsafe.Add(a, uint32(ry)+8))
	j6 = OH & 16
aK:
	if j6 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	OI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	rz = 0
	gy = c + 28
	if base.B2i32(OI == rz)|base.B2i32(eD == rz) != 0 {
		goto B
	}
	OJ = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+8)))
	if OJ&16 == 0 {
		goto B
	}
	OK = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+25)))
	if OK == 3 {
		goto dv
	}
	if gy != 0 {
		goto dw
	}
B:
	OL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(OL)+8)))
	OM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if OM != 16 {
		gB = rA
		goto J
	}
	gB = int32(uint32(rA) >> 8)
	goto J
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = int32(1) << (uint(ru) % 32)
	j4 = 0
	db = 2
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db == 770 {
		goto aG
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	OA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	rv = 1
	j5 = base.I32_div_s(j4, OA-rv)
	*(*uint8)(unsafe.Add(a, uint32(Oz+db))) = uint8(j5)
	OB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(OB+db-rv))) = uint8(j5)
	OC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(OC+db-2))) = uint8(j5)
	j4 = j4 + 255
	db = db + 3
	goto dx
dv:
	if gy == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = eD + 120
	goto B
dw:
	*(*int32)(unsafe.Add(a, uint32(gy))) = eD + 120
	goto B
dk:
	rB = *(*int32)(unsafe.Add(a, uint32(dd)+220))
	if rB&64 != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dd)+220)) = rB | 16384
	OO = *(*int32)(unsafe.Add(a, uint32(dd)+224))
	*(*int32)(unsafe.Add(a, uint32(dd)+224)) = OO | 20480
dz:
	goto dl
dy:
	m.StepsLeft = b - 1
	Fn7794(m, dd, 8482556)
	a = m.M
	b = m.StepsLeft
	ON = m.ExcPending
	if ON != 0 {
		g = i
		f = c
		goto a
	}
	goto dz
dh:
	if gA == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = eE + 120
	goto A
di:
	*(*int32)(unsafe.Add(a, uint32(gA))) = eE + 120
	goto A
dj:
	OV = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+7)))
	rG = 8
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+5)))
	gB = OV | (rF<<(uint(rG)%32)&16711680 | OW<<(uint(rG)%32))
	goto J
da:
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+220)))
	if O1&64 == 0 {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn7794(m, R, 8510716)
	a = m.M
	b = m.StepsLeft
	Ph = m.ExcPending
	if Ph != 0 {
		g = i
		f = c
		goto a
	}
dB:
	goto db
dA:
	m.StepsLeft = b - 1
	Fn7852(m, R)
	a = m.M
	b = m.StepsLeft
	O2 = m.ExcPending
	if O2 != 0 {
		g = i
		f = c
		goto a
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+25)))
	if eG == 3 {
		goto dC
	}
	gD = *(*int32)(unsafe.Add(a, uint32(R)+224))
	if gD&4096 == 0 {
		ab = gD
		eH = eG
		goto X
	}
	if gD&33554432 == 0 {
		ka = eG
		goto aL
	}
	O8 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+432)))
	if O8 == 0 {
		ka = eG
		goto aL
	}
	rJ = eG | 4
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(rJ)
	ka = rJ
aL:
	O9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if uint32(O9) <= 7 {
		goto dD
	}
dE:
	Pb = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+22)) = uint16(Pb)
	ab = gD
	eH = ka
X:
	if ab&128 != 0 {
		goto dF
	}
dG:
	Pd = *(*int32)(unsafe.Add(a, uint32(R)+532))
	*(*int32)(unsafe.Add(a, uint32(D)+268)) = Pd
	rK = 0
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if base.B2i32(ab&67109888 == rK)|base.B2i32(rL != 16) == rK {
		goto dH
	}
	gE = rL
dI:
	if ab&6291456 != 0 {
		goto dJ
	}
	de = eH | int32(uint32(ab)>>13)&2
dK:
	if ab&6307840 != 0 {
		goto dL
	}
dM:
	if ab&64 == 0 {
		goto Y
	}
	switch de - 2 {
	case 0, 4:
		goto dN
	default:
	}
Y:
	if ab&512 == 0 {
		goto aM
	}
	rO = 8
	if gE&255 != rO {
		goto aM
	}
	rP = 3
	if de == rP {
		eI = rO
		ct = rP
		goto Z
	}
	rQ = 16
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(rQ)
	eI = rQ
	ct = de
Z:
	rS = 0
	if base.B2i32(ab&4 == rS)|base.B2i32(7 < uint32(eI&255)) == rS {
		goto dO
	}
	kb = eI
dP:
	rU = 3
	if base.B2i32(ct&2 == 0)|base.B2i32(ct == rU) != 0 {
		goto dQ
	}
	gF = rU
dR:
	*(*uint8)(unsafe.Add(a, uint32(D)+29)) = uint8(gF)
	if ab&262144 != 0 {
		goto dS
	}
	gG = ct
dT:
	if gG&4 != 0 {
		goto dU
	}
	gH = gF
dV:
	if ab&32768 == 0 {
		eJ = gH
		goto aa
	}
	switch gG {
	case 0, 2:
		goto dW
	default:
		eJ = gH
	}
aa:
	if ab&1048576 == 0 {
		goto dX
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(R)+212)))
	if kd != 0 {
		goto dY
	}
	ke = kb
dZ:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+213)))
	if kf == 0 {
		goto d0
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+29)) = uint8(kf)
	kg = kf
	kh = ke
aN:
	rX = kg * kh
	*(*uint8)(unsafe.Add(a, uint32(D)+30)) = uint8(rX)
	rY = *(*int32)(unsafe.Add(a, uint32(D)))
	ki = rX & 255
	if 8 <= uint32(ki) {
		goto d1
	}
	kj = int32(uint32(ki*rY+7) >> 3)
d2:
	*(*int32)(unsafe.Add(a, uint32(R)+408)) = kj
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = kj
	goto dB
dC:
	rH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if rH == 0 {
		goto aO
	}
	rI = *(*int32)(unsafe.Add(a, uint32(R)+420))
	if rI == 0 {
		goto aO
	}
	base.MemoryCopy(m, rH, rI, int32(768))
aO:
	j8 = *(*int32)(unsafe.Add(a, uint32(R)+224))
	if j8&4096 == 0 {
		ab = j8
		eH = 3
		goto X
	}
	O3 = 8
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(O3)
	O4 = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+22)) = uint16(O4)
	O5 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+432)))
	if O5 != 0 {
		goto d3
	}
	j9 = 2
d4:
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(j9)
	O6 = *(*int32)(unsafe.Add(a, uint32(R)+420))
	if O6 != 0 {
		ab = j8
		eH = j9
		goto X
	}
	m.StepsLeft = b - 1
	Fn7785(m, R, 8561448)
	a = m.M
	b = m.StepsLeft
	O7 = m.ExcPending
	if O7 != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	j9 = 6
	goto d4
dD:
	Pa = 8
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(Pa)
	goto dE
dF:
	Pc = int32(*(*uint16)(unsafe.Add(a, uint32(R)+468)))
	*(*uint16)(unsafe.Add(a, uint32(D)+138)) = uint16(Pc)
	aiL = *(*int64)(unsafe.Add(a, uint32(R)+460))
	*(*int64)(unsafe.Add(a, uint32(D)+130)) = aiL
	goto dG
dH:
	rM = 8
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(rM)
	gE = rM
	goto dI
dJ:
	de = eH & 253
	goto dK
dL:
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(de)
	goto dM
aM:
	eI = gE
	ct = de
	goto Z
d5:
	rR = 3
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(rR)
	eI = rN
	ct = rR
	goto Z
dN:
	Pe = *(*int32)(unsafe.Add(a, uint32(R)+664))
	if Pe == 0 {
		goto Y
	}
	rN = 8
	if gE&255 == rN {
		goto d5
	}
	goto Y
dO:
	rT = 8
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(rT)
	kb = rT
	goto dP
dQ:
	gF = 1
	goto dR
dS:
	Pf = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+22)) = uint16(Pf)
	rV = ct & 251
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(rV)
	gG = rV
	goto dT
dU:
	rW = gF + 1
	*(*uint8)(unsafe.Add(a, uint32(D)+29)) = uint8(rW)
	gH = rW
	goto dV
dW:
	kc = gH + 1
	*(*uint8)(unsafe.Add(a, uint32(D)+29)) = uint8(kc)
	if ab&16777216 == 0 {
		eJ = kc
		goto aa
	}
	Pg = gG | 4
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(Pg)
	eJ = kc
	goto aa
dX:
	kg = eJ
	kh = kb
	goto aN
dY:
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(kd)
	ke = kd
	goto dZ
d0:
	kg = eJ
	kh = ke
	goto aN
d1:
	kj = rY * int32(uint32(ki)>>3)
	goto d2
dc:
	ae = 0
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	m.StepsLeft = b - 1
	Fn7708(m, 8745580, 0)
	a = m.M
	b = m.StepsLeft
	Pp = m.ExcPending
	if Pp != 0 {
		g = i
		f = c
		goto a
	}
	bx = eK
	am = u
	aG = l
	aH = aM
	aI = ae
	aJ = y
	aK = z
	bb = aL
	by = 0
	goto p
df:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gI
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	m.StepsLeft = b - 1
	Fn7708(m, 8730828, 0)
	a = m.M
	b = m.StepsLeft
	Pv = m.ExcPending
	if Pv != 0 {
		g = i
		f = c
		goto a
	}
	bx = eK
	am = u
	aG = gI
	aH = aM
	aI = ae
	aJ = y
	aK = z
	bb = aL
	by = aM
	goto p
d6:
	cu = u
	r4 = 0
	bA = gI
	bB = aM
	bY = ae
	cv = y
	cw = z
	cx = aL
	goto as
dg:
	*(*int32)(unsafe.Add(a, uint32(r1)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r1))) = r2
	goto d6
b0:
	Pw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	kk = bB
	kl = bA
	km = Pw
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if km != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = cw
	gJ = cx & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(gJ)
	r5 = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if N == r5 {
		ba = i
		q = c
		aa = cu
		bV = bA
		er = bB
		f9 = bY
		ga = cv
		gb = cw
		p5 = cx
		jE = gJ
		goto aP
	}
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(N)+220)))
	if Px&64 == 0 {
		goto d9
	}
	PD = int32(*(*uint8)(unsafe.Add(a, uint32(N)+436)))
	if PD == 0 {
		goto aQ
	}
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+224)))
	if PE&2 != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn7787(m, N, 8561335)
	a = m.M
	b = m.StepsLeft
	PF = m.ExcPending
	if PF != 0 {
		g = i
		f = c
		goto a
	}
	PG = *(*int32)(unsafe.Add(a, uint32(N)+364))
	*(*int32)(unsafe.Add(a, uint32(N)+368)) = PG
aQ:
	r7 = 1
	if N == 0 {
		kn = r7
		goto aR
	}
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(N)+436)))
	if PH == 0 {
		kn = r7
		goto aR
	}
	PI = *(*int32)(unsafe.Add(a, uint32(N)+224))
	*(*int32)(unsafe.Add(a, uint32(N)+224)) = PI | 2
	kn = 7
aR:
	gL = kn
aS:
	if gL <= 0 {
		ba = i
		q = c
		aa = cu
		bV = bA
		er = bB
		f9 = bY
		ga = cv
		gb = cw
		p5 = cx
		jE = gJ
		goto aP
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(N)+364))
	ko = i
	kp = c
	kq = N
	kr = cu
	gM = bA
	ks = bB
	kt = bY
	ku = cv
	kv = cw
	kw = cx
	kx = gL
	ky = gJ
	kz = r5
	eL = PJ
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL != 0 {
		goto eb
	}
	pU = ko
	pV = kp
	Mq = kq
	pW = kr
	pX = gM
	pY = ks
	pZ = kt
	p0 = ku
	p1 = kv
	p2 = kw
	p3 = kx
	p4 = ky
	Mr = kz
	Ms = eL
ec:
	Mt = Mr + 1
	if Mt != p3 {
		ko = pU
		kp = pV
		kq = Mq
		kr = pW
		gM = pX
		ks = pY
		kt = pZ
		ku = p0
		kv = p1
		kw = p2
		kx = p3
		ky = p4
		kz = Mt
		eL = Ms
		goto ea
	}
	ba = pU
	q = pV
	aa = pW
	bV = pX
	er = pY
	f9 = pZ
	ga = p0
	gb = p1
	p5 = p2
	jE = p4
aP:
	*(*int32)(unsafe.Add(a, uint32(q)+260)) = bV
	*(*int32)(unsafe.Add(a, uint32(q)+264)) = er
	*(*int32)(unsafe.Add(a, uint32(q)+268)) = f9
	*(*int32)(unsafe.Add(a, uint32(q)+276)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+280)) = ga
	*(*int32)(unsafe.Add(a, uint32(q)+284)) = gb
	*(*uint8)(unsafe.Add(a, uint32(q)+275)) = uint8(jE)
	F = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if F != 0 {
		goto ed
	}
ee:
	ahP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	if ahP != 0 {
		MK = 0
		goto av
	}
	MD = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = MD
	ME = 0
	MF = aa + 3088
	p8 = ME
	es = MD
	gd = ME
	et = MF
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if es <= p8 {
		goto eg
	}
	ahQ = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ahR = int32(*(*uint8)(unsafe.Add(a, uint32(ahQ+gd))))
	*(*int32)(unsafe.Add(a, uint32(et-3072))) = ahR
	ahS = *(*int32)(unsafe.Add(a, uint32(q)+32))
	qb = 1
	ahT = int32(*(*uint8)(unsafe.Add(a, uint32(ahS+gd+qb))))
	*(*int32)(unsafe.Add(a, uint32(et-2048))) = ahT
	ahU = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ahV = int32(*(*uint8)(unsafe.Add(a, uint32(ahU+gd+2))))
	*(*int32)(unsafe.Add(a, uint32(et))) = qb
	*(*int32)(unsafe.Add(a, uint32(et-1024))) = ahV
	ahW = *(*int32)(unsafe.Add(a, uint32(q)+40))
	p8 = p8 + qb
	es = ahW
	gd = gd + 3
	et = et + 4
	goto ef
d8:
	*(*int32)(unsafe.Add(a, uint32(kl))) = kk
	kk = kk + bY
	kl = kl + 4
	km = km - 1
	goto d7
d9:
	r6 = 1
	if N == 0 {
		gK = r6
		goto aT
	}
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(N)+436)))
	if Py == 0 {
		gK = r6
		goto aT
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(N)+224))
	*(*int32)(unsafe.Add(a, uint32(N)+224)) = Pz | 2
	gK = 7
aT:
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(N)+220)))
	if PA&64 == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	Fn7794(m, N, 8510658)
	a = m.M
	b = m.StepsLeft
	PC = m.ExcPending
	if PC != 0 {
		g = i
		f = c
		goto a
	}
	gL = gK
	goto aS
eh:
	m.StepsLeft = b - 1
	Fn7852(m, N)
	a = m.M
	b = m.StepsLeft
	PB = m.ExcPending
	if PB != 0 {
		g = i
		f = c
		goto a
	}
	gL = gK
	goto aS
eb:
	w = ko
	x = kp
	d = kq
	aj = gM
	ao = kr
	ap = eL
	aq = gM
	ar = ks
	as = kt
	at = ku
	au = kv
	av = kw
	aw = kx
	ax = ky
	ay = kz
	az = eL
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	PK = m.G0
	G = PK - 16
	m.G0 = G
	if d == 0 {
		aW = w
		aX = x
		aY = d
		bu = aj
		aZ = ao
		bv = ap
		a0 = aq
		a1 = ar
		a2 = as
		a3 = at
		a4 = au
		a5 = av
		bw = G
		a6 = aw
		a7 = ax
		a8 = ay
		a9 = az
		goto q
	}
	PL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+220)))
	if PL&64 == 0 {
		goto ej
	}
ek:
	kA = *(*int32)(unsafe.Add(a, uint32(d)+380))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = kA
	PN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+439)))
	*(*uint16)(unsafe.Add(a, uint32(G)+12)) = uint16(PN)
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+443)))
	*(*uint8)(unsafe.Add(a, uint32(G)+14)) = uint8(PO)
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+442)))
	*(*uint8)(unsafe.Add(a, uint32(G)+15)) = uint8(gO)
	r8 = 3
	if 8 <= uint32(gO) {
		goto el
	}
	r9 = int32(uint32(kA*gO+7) >> (uint(r8) % 32))
em:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r9
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+436)))
	if PP == 0 {
		goto r
	}
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	if PQ&2 == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+384))
	PR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+437)))
	switch PR {
	case 0:
		goto en
	case 1:
		goto eo
	case 2:
		goto ep
	case 3:
		goto eq
	case 4:
		goto er
	case 5:
		goto es
	default:
	}
	if cy&1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7851(m, d)
	a = m.M
	b = m.StepsLeft
	P1 = m.ExcPending
	if P1 != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
q:
	m.G0 = bw + 16
	Mp = bv - 1
	if Mp != 0 {
		w = aW
		x = aX
		d = aY
		aj = bu + 4
		ao = aZ
		ap = Mp
		aq = a0
		ar = a1
		as = a2
		at = a3
		au = a4
		av = a5
		aw = a6
		ax = a7
		ay = a8
		az = a9
		goto ei
	}
	pU = aW
	pV = aX
	Mq = aY
	pW = aZ
	pX = a0
	pY = a1
	pZ = a2
	p0 = a3
	p1 = a4
	p2 = a5
	p3 = a6
	p4 = a7
	Mr = a8
	Ms = a9
	goto ec
et:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8465877)
	a = m.M
	b = m.StepsLeft
	aht = m.ExcPending
	if aht != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8536266)
	a = m.M
	b = m.StepsLeft
	ahs = m.ExcPending
	if ahs != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8609653)
	a = m.M
	b = m.StepsLeft
	ahr = m.ExcPending
	if ahr != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	m.StepsLeft = b - 1
	Fn7852(m, d)
	a = m.M
	b = m.StepsLeft
	PM = m.ExcPending
	if PM != 0 {
		g = w
		f = x
		goto a
	}
	goto ek
el:
	r9 = int32(uint32(gO)>>(uint(r8)%32)) * kA
	goto em
r:
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+216)))
	if P2&4 == 0 {
		goto ev
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	P4 = 255
	*(*uint8)(unsafe.Add(a, uint32(P3))) = uint8(P4)
	P5 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	P6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	sa = P6 + 1
	m.StepsLeft = b - 1
	Fn7850(m, d, P5, sa)
	a = m.M
	b = m.StepsLeft
	P7 = m.ExcPending
	if P7 != 0 {
		g = w
		f = x
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(d)+396))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	if gP != 0 {
		goto ew
	}
	kC = sa
	sd = kB
ex:
	if kC != 0 {
		goto ey
	}
ez:
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if Qg&4 == 0 {
		goto i
	}
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+748)))
	if Qh != 64 {
		goto i
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if kD&2 == 0 {
		goto i
	}
	se = *(*int32)(unsafe.Add(a, uint32(d)+396))
	df = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(G)+13)))
	switch Qi - 8 {
	case 0:
		goto eA
	default:
	case 8:
		goto eB
	}
i:
	QD = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if QD == 0 {
		goto eC
	}
eD:
	e = G + 4
	bC = 0
	QF = m.G0
	ac = QF - 16
	m.G0 = ac
	bc = *(*int32)(unsafe.Add(a, uint32(d)+396))
	if bc != 0 {
		goto eE
	}
	m.StepsLeft = b - 1
	Fn7785(m, d, 8473217)
	a = m.M
	b = m.StepsLeft
	SN = m.ExcPending
	if SN != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
es:
	if cy&1 == 0 {
		goto eF
	}
eG:
	m.StepsLeft = b - 1
	Fn7851(m, d)
	a = m.M
	b = m.StepsLeft
	P0 = m.ExcPending
	if P0 != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
er:
	if cy&3 == 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7851(m, d)
	a = m.M
	b = m.StepsLeft
	PY = m.ExcPending
	if PY != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
eq:
	if cy&3 == 0 {
		goto eH
	}
eI:
	m.StepsLeft = b - 1
	Fn7851(m, d)
	a = m.M
	b = m.StepsLeft
	PX = m.ExcPending
	if PX != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
ep:
	if cy&7 == 4 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7851(m, d)
	a = m.M
	b = m.StepsLeft
	PV = m.ExcPending
	if PV != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
eo:
	if cy&7 == 0 {
		goto eJ
	}
eK:
	m.StepsLeft = b - 1
	Fn7851(m, d)
	a = m.M
	b = m.StepsLeft
	PU = m.ExcPending
	if PU != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
en:
	if cy&7 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7851(m, d)
	a = m.M
	b = m.StepsLeft
	PS = m.ExcPending
	if PS != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
eJ:
	PT = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if 4 < uint32(PT) {
		goto r
	}
	goto eK
eH:
	PW = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if 2 < uint32(PW) {
		goto r
	}
	goto eI
eF:
	PZ = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if 1 < uint32(PZ) {
		goto r
	}
	goto eG
ew:
	if 4 < uint32(gP) {
		goto eu
	}
	P8 = *(*int32)(unsafe.Add(a, uint32(d)+392))
	sb = 1
	if uint32(gP-sb) <= 3 {
		goto eL
	}
eM:
	Qd = *(*int32)(unsafe.Add(a, uint32(d)+396))
	Qe = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kC = Qe + 1
	sd = Qd
	goto ex
eL:
	P9 = *(*int32)(unsafe.Add(a, uint32(d)+840))
	if P9 == 0 {
		goto eN
	}
eO:
	Qb = *(*int32)(unsafe.Add(a, uint32(d+gP<<2+836)))
	m.StepsLeft = b - 1
	m.T0[Qb].(func(*base.Module, int32, int32, int32))(m, G+4, kB+1, P8+sb)
	a = m.M
	b = m.StepsLeft
	Qc = m.ExcPending
	if Qc != 0 {
		g = w
		f = x
		goto a
	}
	goto eM
eN:
	*(*int32)(unsafe.Add(a, uint32(d)+848)) = 4058
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = 4059
	*(*int32)(unsafe.Add(a, uint32(d)+840)) = 4060
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+442)))
	if (Qa+7)&504 == 8 {
		goto eP
	}
	sc = 4062
eQ:
	*(*int32)(unsafe.Add(a, uint32(d)+852)) = sc
	goto eO
eP:
	sc = 4061
	goto eQ
ey:
	Qf = *(*int32)(unsafe.Add(a, uint32(d)+392))
	base.MemoryCopy(m, Qf, sd, kC)
	goto ez
eB:
	switch kD - 2 {
	case 0:
		sq = 6
		goto aU
	default:
		goto i
	case 4:
		goto eR
	}
eA:
	switch kD - 2 {
	case 0:
		kE = 3
	default:
		goto i
	case 4:
		goto eS
	}
eT:
	if df == 0 {
		goto i
	}
	sf = 1
	sg = se + sf
	if df != sf {
		goto eU
	}
	dh = sg
eV:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+1)))
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	Qs = sp + Qr
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(Qs)
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+2)))
	Qu = sp + Qt
	*(*uint8)(unsafe.Add(a, uint32(dh)+2)) = uint8(Qu)
	goto i
eS:
	kE = 4
	goto eT
eU:
	dg = sg
	sh = df & -2
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = 2
	si = dg + kF
	sj = 1
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(dg+sj))))
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(si))))
	Qk = sk + Qj
	*(*uint8)(unsafe.Add(a, uint32(si))) = uint8(Qk)
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	Qm = sk + Ql
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(Qm)
	eM = kE + dg
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(eM+sj))))
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	Qo = sl + Qn
	*(*uint8)(unsafe.Add(a, uint32(eM))) = uint8(Qo)
	sm = eM + kF
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(sm))))
	Qq = sl + Qp
	*(*uint8)(unsafe.Add(a, uint32(sm))) = uint8(Qq)
	sn = kE + eM
	so = sh - kF
	if so != 0 {
		dg = sn
		sh = so
		goto eW
	}
	if df&1 == 0 {
		goto i
	}
	dh = sn
	goto eV
aU:
	if df == 0 {
		goto i
	}
	bZ = se + 3
	sr = df
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ss = bZ + 3
	kG = 1
	Qv = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+kG))))
	Qw = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	eN = 8
	st = Qv | Qw<<(uint(eN)%32)
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(ss))))
	su = 2
	sv = bZ + su
	Qy = int32(*(*uint8)(unsafe.Add(a, uint32(sv))))
	sw = st + (Qx | Qy<<(uint(eN)%32))
	*(*uint8)(unsafe.Add(a, uint32(ss))) = uint8(sw)
	sx = bZ - kG
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(sx))))
	sy = bZ - su
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(sy))))
	sz = st + (Qz | QA<<(uint(eN)%32))
	*(*uint8)(unsafe.Add(a, uint32(sx))) = uint8(sz)
	QB = int32(uint32(sw) >> (uint(eN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(sv))) = uint8(QB)
	QC = int32(uint32(sz) >> (uint(eN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(sy))) = uint8(QC)
	sA = sr - kG
	if sA != 0 {
		bZ = sq + bZ
		sr = sA
		goto eX
	}
	goto i
eR:
	sq = 8
	goto aU
aV:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(G)+15)))
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(d)+447)))
	if Le == 0 {
		goto eY
	}
	if Le != pm {
		goto et
	}
eZ:
	agG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+436)))
	if agG == 0 {
		goto aW
	}
	je = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if je&2 == 0 {
		goto aW
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+437)))
	if uint32(eb) <= 5 {
		goto e0
	}
e1:
	if gN == 0 {
		ep = w
		eq = x
		bU = d
		jq = aj
		jr = ao
		js = ap
		jt = aq
		ju = ar
		jv = as
		jw = at
		jx = au
		jy = av
		jz = G
		jA = aw
		jB = ax
		jC = ay
		jD = az
		goto aX
	}
	m.StepsLeft = b - 1
	Fn7844(m, d, gN, 0)
	a = m.M
	b = m.StepsLeft
	ahl = m.ExcPending
	if ahl != 0 {
		g = w
		f = x
		goto a
	}
	ep = w
	eq = x
	bU = d
	jq = aj
	jr = ao
	js = ap
	jt = aq
	ju = ar
	jv = as
	jw = at
	jx = au
	jy = av
	jz = G
	jA = aw
	jB = ax
	jC = ay
	jD = az
aX:
	m.StepsLeft = b - 1
	Fn7851(m, bU)
	a = m.M
	b = m.StepsLeft
	ahn = m.ExcPending
	if ahn != 0 {
		g = ep
		f = eq
		goto a
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(bU)+596))
	if Mo == 0 {
		aW = ep
		aX = eq
		aY = bU
		bu = jq
		aZ = jr
		bv = js
		a0 = jt
		a1 = ju
		a2 = jv
		a3 = jw
		a4 = jx
		a5 = jy
		bw = jz
		a6 = jA
		a7 = jB
		a8 = jC
		a9 = jD
		goto q
	}
	aho = *(*int32)(unsafe.Add(a, uint32(bU)+384))
	ahp = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+437)))
	m.StepsLeft = b - 1
	m.T0[Mo].(func(*base.Module, int32, int32, int32))(m, bU, aho, ahp)
	a = m.M
	b = m.StepsLeft
	ahq = m.ExcPending
	if ahq != 0 {
		g = ep
		f = eq
		goto a
	}
	aW = ep
	aX = eq
	aY = bU
	bu = jq
	aZ = jr
	bv = js
	a0 = jt
	a1 = ju
	a2 = jv
	a3 = jw
	a4 = jx
	a5 = jy
	bw = jz
	a6 = jA
	a7 = jB
	a8 = jC
	a9 = jD
	goto q
eC:
	QE = *(*int32)(unsafe.Add(a, uint32(d)+428))
	if QE < 0 {
		goto aV
	}
	goto eD
C:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if lB&262272 != 262144 {
		e9 = lB
		goto aY
	}
	S7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch S7 - 4 {
	case 0, 2:
		goto e2
	default:
		e9 = lB
	}
aY:
	if e9&6291456 == 0 {
		dt = e9
		ht = dr
		goto ab
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if wl&3 != 2 {
		dt = e9
		ht = dr
		goto ab
	}
	Tt = *(*int32)(unsafe.Add(a, uint32(d)+396))
	b4 = Tt + 1
	hj = wl & 4
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+734)))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+736)))
	hk = 32768 - (cz + fa)
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	Tu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Tu == 8 {
		goto e3
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d)+564))
	if ho == 0 {
		goto aZ
	}
	wC = *(*int32)(unsafe.Add(a, uint32(d)+560))
	if wC == 0 {
		goto aZ
	}
	lK = 0
	if bi == lK {
		b5 = lK
		goto x
	}
	bj = b4
	cC = b4
	lL = lK
	wD = bi
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	hp = 8
	hq = wE | wF<<(uint(hp)%32)
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+3)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+2)))
	wG = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+4)))
	lO = wG<<(uint(hp)%32) | int32(uint32(wG)>>(uint(hp)%32))
	if base.B2i32(hq != lM|lN<<(uint(hp)%32))|base.B2i32(hq != lO&65535) == 0 {
		goto e5
	}
	wI = 1
	lP = 255
	hr = *(*int32)(unsafe.Add(a, uint32(d)+524))
	hs = 2
	TF = *(*int32)(unsafe.Add(a, uint32(ho+int32(uint32(hq&lP)>>(uint(hr)%32))<<(uint(hs)%32))))
	wJ = 7
	lQ = 510
	TG = int32(*(*uint16)(unsafe.Add(a, uint32(TF+int32(uint32(hq)>>(uint(wJ)%32))&lQ))))
	TH = *(*int32)(unsafe.Add(a, uint32(ho+int32(uint32(lM)>>(uint(hr)%32))<<(uint(hs)%32))))
	TI = int32(*(*uint16)(unsafe.Add(a, uint32(TH+lN<<(uint(wI)%32)))))
	TJ = *(*int32)(unsafe.Add(a, uint32(ho+int32(uint32(lO&lP)>>(uint(hr)%32))<<(uint(hs)%32))))
	TK = int32(*(*uint16)(unsafe.Add(a, uint32(TJ+int32(uint32(lO)>>(uint(wJ)%32))&lQ))))
	wK = TG*cz + TI*fa + hk*TK + 16384
	TL = *(*int32)(unsafe.Add(a, uint32(wC+int32(uint32(int32(uint32(wK)>>15)&lP)>>(uint(hr)%32))<<(uint(hs)%32))))
	TM = int32(*(*uint16)(unsafe.Add(a, uint32(TL+int32(uint32(wK)>>22)&lQ))))
	wL = wI
	lR = TM
e6:
	wM = lR
	wN = int32(uint32(lR) >> 8)
	lS = wL
e7:
	*(*uint8)(unsafe.Add(a, uint32(cC)+1)) = uint8(wM)
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(wN)
	if hj == 0 {
		goto e8
	}
	TN = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+6)))
	*(*uint8)(unsafe.Add(a, uint32(cC)+2)) = uint8(TN)
	TO = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+7)))
	*(*uint8)(unsafe.Add(a, uint32(cC)+3)) = uint8(TO)
	wO = cC + 4
	wP = bj + 8
e9:
	wQ = wD - 1
	if wQ != 0 {
		bj = wP
		cC = wO
		lL = lS
		wD = wQ
		goto e4
	}
	b5 = lS
x:
	TZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	w0 = TZ - 2
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(w0)
	T1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	T2 = T1 & 253
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(T2)
	T3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	w1 = T3 * w0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(w1)
	lX = w1 & 255
	if 8 <= uint32(lX) {
		goto fa
	}
	w2 = int32(uint32(lX*bi+7) >> 3)
fb:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w2
	lY = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if b5 == 0 {
		dt = lY
		ht = cz
		goto ab
	}
	T4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+732)) = uint8(T4)
	if lY&6291456 == 4194304 {
		goto fc
	}
	lZ = lY
fd:
	if lZ&6291456 == 2097152 {
		goto fe
	}
	dt = lZ
	ht = cz
ab:
	if dt&16384 == 0 {
		mg = dt
		goto a0
	}
	T7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if T7&8 != 0 {
		mg = dt
		goto a0
	}
	T8 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	hu = T8 + 1
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if uint32(l1) < 8 {
		goto a1
	}
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w3&2 != 0 {
		goto a1
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	switch w3 {
	case 0:
		goto ff
	default:
	case 4:
		goto fg
	}
j:
	Uw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	xG = 2
	xH = Uw + xG
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(xH)
	Ux = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	Uy = Ux | xG
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Uy)
	Uz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	xI = Uz * xH
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(xI)
	mf = xI & 255
	if 8 <= uint32(mf) {
		goto fh
	}
	xJ = int32(uint32(mf*O+7) >> 3)
fi:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = xJ
a1:
	UA = *(*int32)(unsafe.Add(a, uint32(d)+224))
	mg = UA
a0:
	if mg&128 == 0 {
		j = ht
		goto b
	}
	UB = *(*int32)(unsafe.Add(a, uint32(d)+220))
	b8 = UB & 8192
	k = *(*int32)(unsafe.Add(a, uint32(d)+396))
	ah = k + 1
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+524))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+564))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+560))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+548))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+556))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+552))
	S = *(*int32)(unsafe.Add(a, uint32(d)+544))
	UC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch UC {
	case 0:
		goto fj
	default:
		j = k
	case 2:
		goto fk
	case 4:
		goto fl
	case 6:
		goto fm
	}
b:
	Bj = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if Bj&6299648 != 8192 {
		A = j
		goto c
	}
	if Bj&128 == 0 {
		goto fn
	}
	X3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+432)))
	if X3 != 0 {
		A = j
		goto c
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if Bk&4 != 0 {
		A = j
		goto c
	}
	Bl = Bk
fo:
	if Bl&255 == 3 {
		A = j
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(d)+396))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+524))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+544))
	if v != 0 {
		goto fp
	}
	Bm = 0
fq:
	Bn = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+548))
	if base.B2i32(Bm == Bn)&(base.B2i32(ak == Bn)|base.B2i32(cM != 16)) != 0 {
		A = h
		goto c
	}
	aD = fp + 1
	X4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch X4 {
	case 0:
		goto fr
	default:
		A = h
	case 2:
		goto fs
	case 4:
		goto ft
	case 6:
		goto fu
	}
c:
	nf = *(*int32)(unsafe.Add(a, uint32(d)+224))
	CK = 262272
	if nf&CK != CK {
		nj = nf
		goto a2
	}
	ZU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ZU - 4 {
	case 0, 2:
		goto fv
	default:
		nj = nf
	}
a2:
	if nj&8388608 == 0 {
		bI = A
		goto u
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h9&4 == 0 {
		bI = A
		goto u
	}
	aag = *(*int32)(unsafe.Add(a, uint32(d)+396))
	Db = aag + 1
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	aah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch aah - 8 {
	case 0:
		goto fw
	default:
	case 8:
		goto fx
	}
a3:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8510774)
	a = m.M
	b = m.StepsLeft
	aaE = m.ExcPending
	if aaE != 0 {
		g = w
		f = x
		goto a
	}
	bI = ad
u:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if ih&67108864 == 0 {
		dR = ih
		goto a4
	}
	aaF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aaF != 16 {
		dR = ih
		goto a4
	}
	DB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if DB != 0 {
		goto fy
	}
	DF = ih
fz:
	aaK = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(aaK)
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	aaL = DG << 3
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aaL)
	aaM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = DG * aaM
	dR = DF
a4:
	if dR&1024 == 0 {
		nt = dR
		goto a5
	}
	aaN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aaN != 16 {
		nt = dR
		goto a5
	}
	DH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if DH != 0 {
		goto fA
	}
	DJ = dR
fB:
	aaR = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(aaR)
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	aaS = DK << 3
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aaS)
	aaT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = DK * aaT
	nt = DJ
a5:
	if nt&64 == 0 {
		goto v
	}
	aaU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aaU != 8 {
		goto v
	}
	aaV = *(*int32)(unsafe.Add(a, uint32(d)+396))
	dS = aaV + 1
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+668))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+664))
	DL = 0
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if base.B2i32(ij == DL)|base.B2i32(nu != 2) == DL {
		goto fC
	}
	DQ = 0
	if base.B2i32(ij == DQ)|base.B2i32(nu != 6) == DQ {
		goto fD
	}
	DU = 0
	if base.B2i32(aE == DU)|(base.B2i32(dT == DU)|base.B2i32(nu != 3)) != 0 {
		goto v
	}
	DV = aE & 3
	if 4 <= uint32(aE) {
		goto fE
	}
	D3 = dS
fF:
	im = D3
	D4 = DV
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abg = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	abh = int32(*(*uint8)(unsafe.Add(a, uint32(dT+abg))))
	*(*uint8)(unsafe.Add(a, uint32(im))) = uint8(abh)
	D5 = 1
	D6 = D4 - D5
	if D6 != 0 {
		im = im + D5
		D4 = D6
		goto fG
	}
v:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if fC&512 == 0 {
		dU = fC
		goto ac
	}
	abm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if abm != 8 {
		dU = fC
		goto ac
	}
	abn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if abn == 3 {
		dU = fC
		goto ac
	}
	in = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if in != 0 {
		goto fH
	}
	Ec = fC
	Ed = 0
fI:
	abq = 16
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(abq)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Ed
	abr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	abs = abr << 4
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(abs)
	dU = Ec
ac:
	if dU&16384 == 0 {
		ir = dU
		goto a6
	}
	abt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if abt&8 == 0 {
		ir = dU
		goto a6
	}
	abu = *(*int32)(unsafe.Add(a, uint32(d)+396))
	ip = abu + 1
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if uint32(nB) < 8 {
		goto a7
	}
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Ee&2 != 0 {
		goto a7
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	switch Ee {
	case 0:
		goto fJ
	default:
	case 4:
		goto fK
	}
k:
	abS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	ER = 2
	ES = abS + ER
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(ES)
	abT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	abU = abT | ER
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(abU)
	abV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	ET = abV * ES
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(ET)
	nP = ET & 255
	if 8 <= uint32(nP) {
		goto fL
	}
	EU = int32(uint32(nP*P+7) >> 3)
fM:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = EU
a7:
	abW = *(*int32)(unsafe.Add(a, uint32(d)+224))
	ir = abW
a6:
	if ir&32 != 0 {
		goto fN
	}
	FD = ir
fO:
	if FD&524288 == 0 {
		goto f
	}
	acF = *(*int32)(unsafe.Add(a, uint32(d)+396))
	ix = acF + 1
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	acG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch acG - 4 {
	case 0:
		goto fP
	default:
	case 2:
		goto fQ
	}
f:
	nV = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if nV&8 == 0 {
		n8 = nV
		goto a8
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if nW == 3 {
		n8 = nV
		goto a8
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if nW&2 != 0 {
		goto fR
	}
	ady = int32(*(*uint8)(unsafe.Add(a, uint32(d)+576)))
	nX = 1
	Gr = ac | 4
	iE = bI
	Gs = ady
fS:
	adz = *(*int32)(unsafe.Add(a, uint32(d)+396))
	Gt = Gs & 255
	nY = bJ - Gt
	*(*int32)(unsafe.Add(a, uint32(ac))) = nY
	if nW&4 != 0 {
		goto fT
	}
	d3 = nX
fU:
	nZ = 0
	n0 = base.B2i32(Gt != nZ) & base.B2i32(nZ < nY)
	if n0 != 0 {
		goto fV
	}
	iF = nZ
fW:
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF
	if d3 == 1 {
		iG = n0
		goto ad
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Gu = 0
	Gv = base.B2i32(n1 < bJ) & base.B2i32(Gu < n1)
	if Gv != 0 {
		goto fX
	}
	Gw = Gu
fY:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Gw
	if Gv != 0 {
		goto fZ
	}
	n2 = n0
f0:
	if d3 == 2 {
		iG = n2
		goto ad
	}
	Gx = 0
	Gy = base.B2i32(iE < bJ) & base.B2i32(Gx < iE)
	if Gy != 0 {
		goto f1
	}
	Gz = Gx
f2:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Gz
	if Gy != 0 {
		goto f3
	}
	n3 = n2
f4:
	if d3 == 3 {
		iG = n3
		goto ad
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	GA = 0
	GB = base.B2i32(n4 < bJ) & base.B2i32(GA < n4)
	if GB != 0 {
		goto f5
	}
	GC = GA
f6:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = GC
	if GB != 0 {
		goto f7
	}
	GD = n3
f8:
	iG = GD
ad:
	if base.B2i32(iG == 0)|base.B2i32(base.I32_popcnt(bJ) != 1) != 0 {
		goto s
	}
	GE = 1
	cj = adz + GE
	switch base.I32_ctz(bJ) - GE {
	case 0:
		goto f9
	case 1:
		goto ga
	case 2:
		goto gb
	case 3:
		goto gc
	default:
	}
s:
	adM = *(*int32)(unsafe.Add(a, uint32(d)+224))
	n8 = adM
a8:
	if n8&4 == 0 {
		goto a9
	}
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 7 < uint32(GU) {
		goto a9
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d)+396))
	GV = 1
	d4 = iK + GV
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	switch GU - GV {
	case 0:
		goto gd
	case 1:
		goto ge
	default:
	case 3:
		goto gf
	}
t:
	ad9 = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(ad9)
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	aea = HB << 3
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aea)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = HB * U
a9:
	aeb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aeb != 3 {
		goto d
	}
	aec = *(*int32)(unsafe.Add(a, uint32(d)+428))
	if aec < 0 {
		goto d
	}
	HC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if HC == 0 {
		goto d
	}
	HD = 1
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if base.B2i32(HD<<(uint(oi)%32) <= HC)|base.B2i32(base.I32_popcnt(oi) != HD) != 0 {
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)+396))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = fL + ck
	aed = *(*int32)(unsafe.Add(a, uint32(e)))
	aee = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	oj = (0 - aed*aee) & 7
	switch base.I32_ctz(oi) {
	case 0:
		goto gg
	case 1:
		goto gh
	case 2:
		goto gi
	case 3:
		goto gj
	default:
	}
d:
	HO = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if HO&1 != 0 {
		goto gk
	}
	oL = HO
gl:
	if oL&65536 != 0 {
		goto gm
	}
	d6 = oL
gn:
	if d6&32768 == 0 {
		fV = d6
		goto K
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+450)))
	bq = int32(uint32(H) >> 8)
	V = *(*int32)(unsafe.Add(a, uint32(d)+396))
	d7 = V + 1
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ae3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ae3 {
	case 0:
		goto gp
	default:
		fV = d6
	case 2:
		goto gq
	}
K:
	if fV&131072 == 0 {
		goto g
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	pi = J5 + 1
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	afL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch afL - 4 {
	case 0:
		goto gr
	default:
	case 2:
		goto gs
	}
g:
	KO = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if KO&16 != 0 {
		goto gt
	}
	K7 = KO
gu:
	if K7&1048576 != 0 {
		goto gv
	}
gw:
	m.G0 = ac + 16
	goto aV
ba:
	if sC != 0 {
		goto gx
	}
	vP = 3
	vQ = 24
	if I == 0 {
		goto gy
	}
	vR = I * 3
	lz = I
	e4 = vR + bc - 2
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vS = 2
	lA = lz + bc
	S0 = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	g9 = 3
	S1 = int32(*(*uint8)(unsafe.Add(a, uint32(di+S0*g9)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e4+vS))) = uint8(S1)
	vT = 1
	S2 = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	S3 = int32(*(*uint8)(unsafe.Add(a, uint32(di+S2*g9)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e4+vT))) = uint8(S3)
	S4 = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(di+S4*g9))))
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(S5)
	vU = lz - vT
	if vU != 0 {
		lz = vU
		e4 = e4 - g9
		goto gz
	}
	ha = g5
	hb = vS
	hc = vP
	hd = vR
	he = vQ
ae:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(he)
	S6 = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(S6)
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(hc)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(hb)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hd
	dr = ha
	goto C
l:
	vF = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(vF)
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(vF)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	g5 = bh
	goto ba
bb:
	vE = 1
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(lw))))
	SS = int32(uint32(SR)>>(uint(vC)%32)) & vE
	*(*uint8)(unsafe.Add(a, uint32(vD-vE))) = uint8(SS)
	bh = lw
	goto l
bc:
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	SQ = int32(uint32(SP)>>(uint(vA)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(vB-1))) = uint8(SQ)
	bh = lv
	goto l
gA:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8400594)
	a = m.M
	b = m.StepsLeft
	SO = m.ExcPending
	if SO != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	QG = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if QG&16448 == 16384 {
		goto gA
	}
	sB = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if sB&4096 == 0 {
		dr = bC
		goto C
	}
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if QH == 3 {
		goto gB
	}
	B = bc + 1
	if sB&33554432 == 0 {
		goto bd
	}
	Q3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+432)))
	if Q3 == 0 {
		goto bd
	}
	bd = d + 584
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s5 == 0 {
		goto gC
	}
	if base.B2i32(bd == 0)|base.B2i32(s5 != 2) != 0 {
		goto be
	}
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch Rl - 8 {
	case 0:
		goto gD
	default:
	case 8:
		goto gE
	}
L:
	RJ = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(RJ)
	RK = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(RK)
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	t0 = RL << 2
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(t0)
	lb = t0 & 252
	if 8 <= uint32(lb) {
		goto gF
	}
	g0 = int32(uint32(lb*s+7) >> 3)
af:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g0
be:
	dr = bC
	goto C
gB:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+432)))
	QI = *(*int32)(unsafe.Add(a, uint32(d)+580))
	di = *(*int32)(unsafe.Add(a, uint32(d)+420))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if uint32(kH) <= 7 {
		goto gG
	}
	if kH != 8 {
		dr = bC
		goto C
	}
	g5 = bC
	goto ba
gG:
	sD = 1
	dj = bc + sD
	switch kH - sD {
	case 0:
		goto gH
	case 1:
		goto gI
	default:
		bh = bC
		goto l
	case 3:
	}
	if I == 0 {
		bh = bC
		goto l
	}
	sV = I << 2 & 4
	sW = 1
	kQ = I - sW
	sX = dj + int32(uint32(kQ)>>(uint(sW)%32))
	if kQ != 0 {
		goto gJ
	}
	s3 = sV
	kW = sX
	s4 = I + dj
gK:
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	Q2 = int32(uint32(Q1)>>(uint(s3)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(s4-1))) = uint8(Q2)
	bh = kW
	goto l
gI:
	if I == 0 {
		bh = bC
		goto l
	}
	sM = 1
	kM = I - sM
	sN = dj + int32(uint32(kM)>>2)
	sO = 6
	sP = (I<<(uint(sM)%32) + sO ^ -1) & sO
	if kM == 0 {
		goto gL
	}
	eQ = sP
	sQ = I & -2
	kN = sN
	gS = kM + bc
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	QQ = int32(uint32(QP)>>(uint(eQ)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(gS+1))) = uint8(QQ)
	QR = base.B2i32(eQ == 6)
	sR = kN - QR
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(sR))))
	if eQ == 6 {
		goto gN
	}
	eR = eQ + 2
gO:
	QT = int32(uint32(QS)>>(uint(eR)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(QT)
	QU = base.B2i32(eR == 6)
	if eR == 6 {
		goto gP
	}
	kO = eR + 2
gQ:
	kP = sR - QU
	sS = 2
	sT = gS - sS
	sU = sQ - sS
	if sU != 0 {
		eQ = kO
		sQ = sU
		kN = kP
		gS = sT
		goto gM
	}
	if I&1 == 0 {
		bh = kP
		goto l
	}
	vA = kO
	lv = kP
	vB = sT + 2
	goto bc
gH:
	if I == 0 {
		bh = bC
		goto l
	}
	gQ = I - 1
	sE = dj + int32(uint32(gQ)>>3)
	sF = (gQ ^ -1) & 7
	if gQ == 0 {
		goto gR
	}
	eO = sF
	sG = I & -2
	kI = sE
	gR = gQ + bc
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = 1
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	QK = int32(uint32(QJ)>>(uint(eO)%32)) & kJ
	*(*uint8)(unsafe.Add(a, uint32(gR+kJ))) = uint8(QK)
	QL = base.B2i32(eO == 7)
	sH = kI - QL
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	if eO == 7 {
		goto gT
	}
	eP = eO + kJ
gU:
	sI = 1
	QN = int32(uint32(QM)>>(uint(eP)%32)) & sI
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(QN)
	QO = base.B2i32(eP == 7)
	if eP == 7 {
		goto gV
	}
	kK = eP + sI
gW:
	kL = sH - QO
	sJ = 2
	sK = gR - sJ
	sL = sG - sJ
	if sL != 0 {
		eO = kK
		sG = sL
		kI = kL
		gR = sK
		goto gS
	}
	if I&1 == 0 {
		bh = kL
		goto l
	}
	vC = kK
	lw = kL
	vD = sK + 2
	goto bb
gR:
	vC = sF
	lw = sE
	vD = I + dj
	goto bb
gT:
	eP = 0
	goto gU
gV:
	kK = 0
	goto gW
gL:
	vA = sP
	lv = sN
	vB = I + dj
	goto bc
gN:
	eR = 0
	goto gO
gP:
	kO = 0
	goto gQ
gJ:
	eS = sV
	sY = I & -2
	kR = sX
	gT = kQ + bc
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	QW = int32(uint32(QV)>>(uint(eS)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(gT+1))) = uint8(QW)
	kS = 4
	QX = base.B2i32(eS == kS)
	sZ = kR - QX
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(sZ))))
	if eS == kS {
		goto gY
	}
	eT = eS + kS
gZ:
	QZ = int32(uint32(QY)>>(uint(eT)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(QZ)
	kT = 4
	Q0 = base.B2i32(eT == kT)
	if eT == kT {
		goto g0
	}
	kU = eT + kT
g1:
	kV = sZ - Q0
	s0 = 2
	s1 = gT - s0
	s2 = sY - s0
	if s2 != 0 {
		eS = kU
		sY = s2
		kR = kV
		gT = s1
		goto gX
	}
	if I&1 == 0 {
		bh = kV
		goto l
	}
	s3 = kU
	kW = kV
	s4 = s1 + 2
	goto gK
gY:
	eT = 0
	goto gZ
g0:
	kU = 0
	goto g1
bd:
	R2 = 0
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ut == R2 {
		goto g2
	}
	if 1|base.B2i32(ut != 2) != 0 {
		goto bf
	}
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch Sj - 8 {
	case 0:
		goto g3
	default:
	case 8:
		goto g4
	}
M:
	SH = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(SH)
	SI = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(SI)
	SJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	vp = SJ << 2
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(vp)
	lu = vp & 252
	if 8 <= uint32(lu) {
		goto g5
	}
	vz = int32(uint32(lu*E+7) >> 3)
g6:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = vz
bf:
	dr = bC
	goto C
bg:
	if bd == 0 {
		goto be
	}
	switch t9 - 8 {
	case 0:
		goto g7
	default:
	case 8:
		goto g8
	}
D:
	RZ = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(RZ)
	R0 = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(R0)
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	us = R1 << 1
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(us)
	li = us & 254
	if 8 <= uint32(li) {
		goto g9
	}
	g0 = int32(uint32(li*s+7) >> 3)
	goto af
m:
	lc = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(lc)
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(lc)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	t9 = lc
	eY = bf
	goto bg
bh:
	t7 = 1
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(t6))))
	if int32(uint32(RO)>>(uint(t5)%32))&t7 != 0 {
		goto ha
	}
	t8 = 0
hb:
	*(*uint8)(unsafe.Add(a, uint32(t4-t7))) = uint8(t8)
	bf = gU
	goto m
bi:
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(t3))))
	RN = int32(uint32(RM)>>(uint(t2)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(t1-1))) = uint8(RN)
	bf = k1
	goto m
gC:
	if bd != 0 {
		goto hc
	}
	dk = 0
hd:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 7 < uint32(kX) {
		t9 = kX
		eY = dk
		goto bg
	}
	switch kX - 1 {
	case 0:
		goto he
	case 1:
		goto hf
	default:
		bf = dk
		goto m
	case 3:
		goto hg
	}
hc:
	Q4 = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+8)))
	dk = Q4
	goto hd
hg:
	k4 = dk & 15 * 17
	if s == 0 {
		bf = k4
		goto m
	}
	tt = s << 2 & 4
	tu = 1
	tv = s - tu
	tw = B + int32(uint32(tv)>>(uint(tu)%32))
	if tv != 0 {
		goto hh
	}
	tJ = tw
	tK = tt
	tL = B + s
hi:
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(tJ))))
	tM = int32(uint32(Rj) >> (uint(tK) % 32))
	Rk = tM&15 | tM<<4
	*(*uint8)(unsafe.Add(a, uint32(tL-1))) = uint8(Rk)
	bf = k4
	goto m
hf:
	k1 = dk & 3 * 85
	if s == 0 {
		bf = k1
		goto m
	}
	ti = 1
	tj = s - ti
	tk = B + int32(uint32(tj)>>2)
	tl = 6
	tm = (s<<(uint(ti)%32) + tl ^ -1) & tl
	if tj == 0 {
		goto hj
	}
	gW = B + s - 2
	eW = tm
	k2 = tk
	tn = s & -2
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	Ra = int32(uint32(Q9)>>(uint(eW)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(gW+1))) = uint8(Ra)
	Rb = base.B2i32(eW == 6)
	to = k2 - Rb
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(to))))
	if eW == 6 {
		goto hl
	}
	eX = eW + 2
hm:
	Rd = int32(uint32(Rc)>>(uint(eX)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(Rd)
	Re = base.B2i32(eX == 6)
	if eX == 6 {
		goto hn
	}
	k3 = eX + 2
ho:
	tp = to - Re
	tq = 2
	tr = gW - tq
	ts = tn - tq
	if ts != 0 {
		gW = tr
		eW = k3
		k2 = tp
		tn = ts
		goto hk
	}
	if s&1 == 0 {
		bf = k1
		goto m
	}
	t1 = tr + 2
	t2 = k3
	t3 = tp
	goto bi
he:
	if dk&1 != 0 {
		goto hp
	}
	gU = 0
hq:
	if s == 0 {
		bf = gU
		goto m
	}
	kY = s - 1
	s6 = B + int32(uint32(kY)>>3)
	s7 = (kY ^ -1) & 7
	if kY == 0 {
		goto hr
	}
	gV = B + s - 2
	eU = s7
	kZ = s6
	s8 = s & -2
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = 1
	Q5 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	if int32(uint32(Q5)>>(uint(eU)%32))&s9 != 0 {
		goto ht
	}
	ta = 0
hu:
	*(*uint8)(unsafe.Add(a, uint32(gV+s9))) = uint8(ta)
	tb = 0
	Q6 = base.B2i32(eU == 7)
	tc = kZ - Q6
	Q7 = int32(*(*uint8)(unsafe.Add(a, uint32(tc))))
	if eU == 7 {
		goto hv
	}
	eV = eU + 1
hw:
	if int32(uint32(Q7)>>(uint(eV)%32))&1 != 0 {
		goto hx
	}
	td = tb
hy:
	*(*uint8)(unsafe.Add(a, uint32(gV))) = uint8(td)
	Q8 = base.B2i32(eV == 7)
	if eV == 7 {
		goto hz
	}
	k0 = eV + 1
hA:
	te = tc - Q8
	tf = 2
	tg = gV - tf
	th = s8 - tf
	if th != 0 {
		gV = tg
		eU = k0
		kZ = te
		s8 = th
		goto hs
	}
	if s&1 == 0 {
		bf = gU
		goto m
	}
	t4 = tg + 2
	t5 = k0
	t6 = te
	goto bh
hp:
	gU = 255
	goto hq
hr:
	t4 = B + s
	t5 = s7
	t6 = s6
	goto bh
ht:
	ta = -1
	goto hu
hv:
	eV = tb
	goto hw
hx:
	td = -1
	goto hy
hz:
	k0 = 0
	goto hA
hj:
	t1 = B + s
	t2 = tm
	t3 = tk
	goto bi
hl:
	eX = 0
	goto hm
hn:
	k3 = 0
	goto ho
hh:
	gX = B + s - 2
	k5 = tw
	dl = tt
	tx = s & -2
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	ty = int32(uint32(Rf) >> (uint(dl) % 32))
	tz = 4
	Rg = ty&15 | ty<<(uint(tz)%32)
	*(*uint8)(unsafe.Add(a, uint32(gX+1))) = uint8(Rg)
	tA = 0
	tB = k5 - base.B2i32(dl != tA)
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(tB))))
	if dl != 0 {
		goto hC
	}
	tC = tz
hD:
	tD = int32(uint32(Rh) >> (uint(tC) % 32))
	tE = 4
	Ri = tD&15 | tD<<(uint(tE)%32)
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(Ri)
	if dl != 0 {
		goto hE
	}
	k6 = 0
hF:
	tF = 2
	tG = gX - tF
	tH = tB - base.B2i32(dl == 0)
	tI = tx - tF
	if tI != 0 {
		gX = tG
		k5 = tH
		dl = k6
		tx = tI
		goto hB
	}
	if s&1 == 0 {
		bf = k4
		goto m
	}
	tJ = tH
	tK = k6
	tL = tG + 2
	goto hi
hC:
	tC = tA
	goto hD
hE:
	k6 = tE
	goto hF
gE:
	if s == 0 {
		goto L
	}
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+6)))
	gY = 8
	tS = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+4)))
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+2)))
	Rw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = Rw + B - 6
	be = s<<3 + B - gY
	tU = s
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if int32(uint32(tT)>>(uint(gY)%32)) != Rx {
		goto E
	}
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	if Ry != tT&255 {
		goto E
	}
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(af+2))))
	if int32(uint32(tS)>>(uint(gY)%32)) != Rz {
		goto E
	}
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(af+3))))
	if RA != tS&255 {
		goto E
	}
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(af+4))))
	if int32(uint32(tR)>>(uint(gY)%32)) != RB {
		goto E
	}
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(af+5))))
	if RC == tR&255 {
		k9 = 0
		goto hH
	}
E:
	k9 = 255
hH:
	*(*uint8)(unsafe.Add(a, uint32(be+6))) = uint8(k9)
	*(*uint8)(unsafe.Add(a, uint32(be+7))) = uint8(k9)
	tV = 5
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(af+tV))))
	*(*uint8)(unsafe.Add(a, uint32(be+tV))) = uint8(RD)
	tW = 4
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(af+tW))))
	*(*uint8)(unsafe.Add(a, uint32(be+tW))) = uint8(RE)
	tX = 3
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(af+tX))))
	*(*uint8)(unsafe.Add(a, uint32(be+tX))) = uint8(RF)
	tY = 2
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(af+tY))))
	*(*uint8)(unsafe.Add(a, uint32(be+tY))) = uint8(RG)
	la = 1
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(af+la))))
	*(*uint8)(unsafe.Add(a, uint32(be+la))) = uint8(RH)
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(RI)
	tZ = tU - la
	if tZ != 0 {
		af = af - 6
		be = be - 8
		tU = tZ
		goto hG
	}
	goto L
gD:
	if s == 0 {
		goto L
	}
	Rm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Rn = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+2)))
	k7 = 255
	Ro = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+4)))
	Rp = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+6)))
	dm = s<<2 + B - 4
	b0 = Rm + B - 3
	tN = s
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if Rq != Rn&k7 {
		goto bj
	}
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(b0+1))))
	if Rr != Ro&k7 {
		goto bj
	}
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(b0+2))))
	if Rs == Rp&k7 {
		tO = 0
		goto hJ
	}
bj:
	tO = 255
hJ:
	*(*uint8)(unsafe.Add(a, uint32(dm+3))) = uint8(tO)
	tP = 2
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(b0+tP))))
	*(*uint8)(unsafe.Add(a, uint32(dm+tP))) = uint8(Rt)
	k8 = 1
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(b0+k8))))
	*(*uint8)(unsafe.Add(a, uint32(dm+k8))) = uint8(Ru)
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(Rv)
	tQ = tN - k8
	if tQ != 0 {
		dm = dm - 4
		b0 = b0 - 3
		tN = tQ
		goto hI
	}
	goto L
gF:
	g0 = int32(uint32(lb)>>3) * s
	goto af
ha:
	t8 = -1
	goto hb
g8:
	if s == 0 {
		goto D
	}
	up = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = up + B - 2
	do = up<<1 + B - 4
	uq = s
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if RV == int32(uint32(eY)>>8) {
		goto hL
	}
hM:
	lg = 255
hN:
	*(*uint8)(unsafe.Add(a, uint32(do+2))) = uint8(lg)
	*(*uint8)(unsafe.Add(a, uint32(do+3))) = uint8(lg)
	lh = 1
	RX = int32(*(*uint8)(unsafe.Add(a, uint32(dn+lh))))
	*(*uint8)(unsafe.Add(a, uint32(do+lh))) = uint8(RX)
	RY = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(RY)
	ur = uq - lh
	if ur != 0 {
		dn = dn - 2
		do = do - 4
		uq = ur
		goto hK
	}
	goto D
g7:
	if s == 0 {
		goto D
	}
	ua = B + s
	ub = 1
	uc = B + s<<(uint(ub)%32)
	if s != ub {
		goto hO
	}
	ul = ua
	lf = uc
hP:
	um = 1
	un = ul - um
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(un))))
	if RT != eY&255 {
		goto hQ
	}
	uo = 0
hR:
	*(*uint8)(unsafe.Add(a, uint32(lf-um))) = uint8(uo)
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(un))))
	*(*uint8)(unsafe.Add(a, uint32(lf-2))) = uint8(RU)
	goto D
hO:
	ud = eY & 255
	ue = s & -2
	ld = ua
	eZ = uc
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uf = 1
	ug = ld - uf
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(ug))))
	if RP != ud {
		goto hT
	}
	uh = 0
hU:
	*(*uint8)(unsafe.Add(a, uint32(eZ-uf))) = uint8(uh)
	ui = 2
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(ug))))
	*(*uint8)(unsafe.Add(a, uint32(eZ-ui))) = uint8(RQ)
	gZ = ld - ui
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if RR != ud {
		goto hV
	}
	uj = 0
hW:
	*(*uint8)(unsafe.Add(a, uint32(eZ-3))) = uint8(uj)
	le = eZ - 4
	RS = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(RS)
	uk = ue - 2
	if uk != 0 {
		ue = uk
		ld = gZ
		eZ = le
		goto hS
	}
	if s&1 == 0 {
		goto D
	}
	ul = gZ
	lf = le
	goto hP
hT:
	uh = -1
	goto hU
hV:
	uj = -1
	goto hW
hQ:
	uo = -1
	goto hR
hL:
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(dn+1))))
	if RW == eY&255 {
		lg = 0
		goto hN
	}
	goto hM
g9:
	g0 = int32(uint32(li)>>3) * s
	goto af
bk:
	goto bf
n:
	vy = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(vy)
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(vy)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	goto bk
bl:
	vw = 1
	SM = int32(*(*uint8)(unsafe.Add(a, uint32(vv))))
	if int32(uint32(SM)>>(uint(vu)%32))&vw != 0 {
		goto hX
	}
	vx = 0
hY:
	*(*uint8)(unsafe.Add(a, uint32(vt-vw))) = uint8(vx)
	goto n
bm:
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(vs))))
	SL = int32(uint32(SK)>>(uint(vr)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(vq-1))) = uint8(SL)
	goto n
g2:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 7 < uint32(uu) {
		goto bk
	}
	switch uu - 1 {
	case 0:
		goto hZ
	case 1:
		goto h0
	default:
		goto n
	case 3:
	}
	if E == 0 {
		goto n
	}
	uS = E << 2 & 4
	uT = 1
	uU = E - uT
	uV = B + int32(uint32(uU)>>(uint(uT)%32))
	if uU != 0 {
		goto h1
	}
	u8 = uV
	u9 = uS
	va = B + E
h2:
	Sh = int32(*(*uint8)(unsafe.Add(a, uint32(u8))))
	vb = int32(uint32(Sh) >> (uint(u9) % 32))
	Si = vb&15 | vb<<4
	*(*uint8)(unsafe.Add(a, uint32(va-1))) = uint8(Si)
	goto n
h0:
	if E == 0 {
		goto n
	}
	uH = 1
	uI = E - uH
	uJ = B + int32(uint32(uI)>>2)
	uK = 6
	uL = (E<<(uint(uH)%32) + uK ^ -1) & uK
	if uI == 0 {
		goto h3
	}
	g2 = B + E - 2
	e2 = uL
	lm = uJ
	uM = E & -2
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	R8 = int32(uint32(R7)>>(uint(e2)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(g2+1))) = uint8(R8)
	R9 = base.B2i32(e2 == 6)
	uN = lm - R9
	Sa = int32(*(*uint8)(unsafe.Add(a, uint32(uN))))
	if e2 == 6 {
		goto h5
	}
	e3 = e2 + 2
h6:
	Sb = int32(uint32(Sa)>>(uint(e3)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(Sb)
	Sc = base.B2i32(e3 == 6)
	if e3 == 6 {
		goto h7
	}
	ln = e3 + 2
h8:
	uO = uN - Sc
	uP = 2
	uQ = g2 - uP
	uR = uM - uP
	if uR != 0 {
		g2 = uQ
		e2 = ln
		lm = uO
		uM = uR
		goto h4
	}
	if E&1 == 0 {
		goto n
	}
	vq = uQ + 2
	vr = ln
	vs = uO
	goto bm
hZ:
	if E == 0 {
		goto n
	}
	lj = E - 1
	uv = B + int32(uint32(lj)>>3)
	uw = (lj ^ -1) & 7
	if lj == 0 {
		goto h9
	}
	g1 = B + E - 2
	e0 = uw
	lk = uv
	ux = E & -2
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uy = 1
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	if int32(uint32(R3)>>(uint(e0)%32))&uy != 0 {
		goto ib
	}
	uz = 0
ic:
	*(*uint8)(unsafe.Add(a, uint32(g1+uy))) = uint8(uz)
	uA = 0
	R4 = base.B2i32(e0 == 7)
	uB = lk - R4
	R5 = int32(*(*uint8)(unsafe.Add(a, uint32(uB))))
	if e0 == 7 {
		goto id
	}
	e1 = e0 + 1
ie:
	if int32(uint32(R5)>>(uint(e1)%32))&1 != 0 {
		goto ig
	}
	uC = uA
ih:
	*(*uint8)(unsafe.Add(a, uint32(g1))) = uint8(uC)
	R6 = base.B2i32(e1 == 7)
	if e1 == 7 {
		goto ii
	}
	ll = e1 + 1
ij:
	uD = uB - R6
	uE = 2
	uF = g1 - uE
	uG = ux - uE
	if uG != 0 {
		g1 = uF
		e0 = ll
		lk = uD
		ux = uG
		goto ia
	}
	if E&1 == 0 {
		goto n
	}
	vt = uF + 2
	vu = ll
	vv = uD
	goto bl
h9:
	vt = B + E
	vu = uw
	vv = uv
	goto bl
ib:
	uz = -1
	goto ic
id:
	e1 = uA
	goto ie
ig:
	uC = -1
	goto ih
ii:
	ll = 0
	goto ij
h3:
	vq = B + E
	vr = uL
	vs = uJ
	goto bm
h5:
	e3 = 0
	goto h6
h7:
	ln = 0
	goto h8
h1:
	g3 = B + E - 2
	lo = uV
	dp = uS
	uW = E & -2
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	uX = int32(uint32(Sd) >> (uint(dp) % 32))
	uY = 4
	Se = uX&15 | uX<<(uint(uY)%32)
	*(*uint8)(unsafe.Add(a, uint32(g3+1))) = uint8(Se)
	uZ = 0
	u0 = lo - base.B2i32(dp != uZ)
	Sf = int32(*(*uint8)(unsafe.Add(a, uint32(u0))))
	if dp != 0 {
		goto il
	}
	u1 = uY
im:
	u2 = int32(uint32(Sf) >> (uint(u1) % 32))
	u3 = 4
	Sg = u2&15 | u2<<(uint(u3)%32)
	*(*uint8)(unsafe.Add(a, uint32(g3))) = uint8(Sg)
	if dp != 0 {
		goto in
	}
	lp = 0
io:
	u4 = 2
	u5 = g3 - u4
	u6 = u0 - base.B2i32(dp == 0)
	u7 = uW - u4
	if u7 != 0 {
		g3 = u5
		lo = u6
		dp = lp
		uW = u7
		goto ik
	}
	if E&1 == 0 {
		goto n
	}
	u8 = u6
	u9 = lp
	va = u5 + 2
	goto h2
il:
	u1 = uZ
	goto im
in:
	lp = u3
	goto io
g4:
	if E == 0 {
		goto M
	}
	vg = int32(*(*uint16)(unsafe.Add(a, 6)))
	g4 = 8
	vh = int32(*(*uint16)(unsafe.Add(a, 4)))
	vi = int32(*(*uint16)(unsafe.Add(a, 2)))
	Su = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = Su + B - 6
	bg = E<<3 + B - g4
	vj = E
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sv = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if int32(uint32(vi)>>(uint(g4)%32)) != Sv {
		goto F
	}
	Sw = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	if Sw != vi&255 {
		goto F
	}
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	if int32(uint32(vh)>>(uint(g4)%32)) != Sx {
		goto F
	}
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	if Sy != vh&255 {
		goto F
	}
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(ag+4))))
	if int32(uint32(vg)>>(uint(g4)%32)) != Sz {
		goto F
	}
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(ag+5))))
	if SA == vg&255 {
		ls = 0
		goto iq
	}
F:
	ls = 255
iq:
	*(*uint8)(unsafe.Add(a, uint32(bg+6))) = uint8(ls)
	*(*uint8)(unsafe.Add(a, uint32(bg+7))) = uint8(ls)
	vk = 5
	SB = int32(*(*uint8)(unsafe.Add(a, uint32(ag+vk))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vk))) = uint8(SB)
	vl = 4
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(ag+vl))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vl))) = uint8(SC)
	vm = 3
	SD = int32(*(*uint8)(unsafe.Add(a, uint32(ag+vm))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vm))) = uint8(SD)
	vn = 2
	SE = int32(*(*uint8)(unsafe.Add(a, uint32(ag+vn))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vn))) = uint8(SE)
	lt = 1
	SF = int32(*(*uint8)(unsafe.Add(a, uint32(ag+lt))))
	*(*uint8)(unsafe.Add(a, uint32(bg+lt))) = uint8(SF)
	SG = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(SG)
	vo = vj - lt
	if vo != 0 {
		ag = ag - 6
		bg = bg - 8
		vj = vo
		goto ip
	}
	goto M
g3:
	if E == 0 {
		goto M
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Sl = int32(*(*uint16)(unsafe.Add(a, 2)))
	lq = 255
	Sm = int32(*(*uint16)(unsafe.Add(a, 4)))
	Sn = int32(*(*uint16)(unsafe.Add(a, 6)))
	dq = E<<2 + B - 4
	b1 = Sk + B - 3
	vc = E
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	So = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if So != Sl&lq {
		goto bn
	}
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(b1+1))))
	if Sp != Sm&lq {
		goto bn
	}
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(b1+2))))
	if Sq == Sn&lq {
		vd = 0
		goto is
	}
bn:
	vd = 255
is:
	*(*uint8)(unsafe.Add(a, uint32(dq+3))) = uint8(vd)
	ve = 2
	Sr = int32(*(*uint8)(unsafe.Add(a, uint32(b1+ve))))
	*(*uint8)(unsafe.Add(a, uint32(dq+ve))) = uint8(Sr)
	lr = 1
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(b1+lr))))
	*(*uint8)(unsafe.Add(a, uint32(dq+lr))) = uint8(Ss)
	St = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(St)
	vf = vc - lr
	if vf != 0 {
		dq = dq - 4
		b1 = b1 - 3
		vc = vf
		goto ir
	}
	goto M
g5:
	vz = int32(uint32(lu)>>3) * E
	goto g6
hX:
	vx = -1
	goto hY
gx:
	vG = 4
	vH = 6
	vI = 32
	if I == 0 {
		goto it
	}
	vJ = I << 2
	lx = I
	ly = vJ - 3
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = lx + bc
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if uint32(vK) < uint32(sC) {
		goto iv
	}
	vL = 255
iw:
	g7 = ly + bc
	g8 = 3
	*(*uint8)(unsafe.Add(a, uint32(g7+g8))) = uint8(vL)
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(di+SU*g8)+2)))
	*(*uint8)(unsafe.Add(a, uint32(g7+2))) = uint8(SV)
	vM = 1
	SW = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(di+SW*g8)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g7+vM))) = uint8(SX)
	SY = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(di+SY*g8))))
	*(*uint8)(unsafe.Add(a, uint32(g7))) = uint8(SZ)
	vN = ly - 4
	vO = lx - vM
	if vO != 0 {
		lx = vO
		ly = vN
		goto iu
	}
	ha = vN
	hb = vH
	hc = vG
	hd = vJ
	he = vI
	goto ae
it:
	ha = g5
	hb = vH
	hc = vG
	hd = 0
	he = vI
	goto ae
iv:
	ST = int32(*(*uint8)(unsafe.Add(a, uint32(vK+QI))))
	vL = ST
	goto iw
gy:
	ha = g5
	hb = 2
	hc = vP
	hd = 0
	he = vQ
	goto ae
e2:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+396))
	vV = bD + 1
	lC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = vV + lC
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	switch S8 - 2 {
	case 0:
		goto ix
	default:
	case 2:
		goto iy
	}
ag:
	Ts = *(*int32)(unsafe.Add(a, uint32(d)+224))
	e9 = Ts
	goto aY
N:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hi - vV
	goto ag
iy:
	Tf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch Tf - 8 {
	case 0:
		goto iz
	default:
		goto ag
	case 8:
		goto iA
	}
ix:
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch vW - 8 {
	case 0:
		goto iB
	default:
		goto ag
	case 8:
		goto iC
	}
O:
	Tc = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(Tc)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(vW)
	Td = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Td != 4 {
		hi = e5
		goto N
	}
	Te = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Te)
	hi = e5
	goto N
iC:
	v1 = bD + 3
	v2 = bD + 5
	if uint32(ds) <= uint32(v2) {
		e5 = v1
		goto O
	}
	hf = v2
	hg = v1
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ta = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(Ta)
	v3 = 1
	Tb = int32(*(*uint8)(unsafe.Add(a, uint32(hf+v3))))
	*(*uint8)(unsafe.Add(a, uint32(hg+v3))) = uint8(Tb)
	v4 = hg + 2
	v5 = hf + 4
	if uint32(v5) < uint32(ds) {
		hf = v5
		hg = v4
		goto iD
	}
	e5 = v4
	goto O
iB:
	vX = bD + 2
	vY = bD + 3
	if uint32(ds) <= uint32(vY) {
		e5 = vX
		goto O
	}
	lD = vY
	lE = vX
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(lD))))
	*(*uint8)(unsafe.Add(a, uint32(lE))) = uint8(S9)
	vZ = lE + 1
	v0 = lD + 2
	if uint32(v0) < uint32(ds) {
		lD = v0
		lE = vZ
		goto iE
	}
	e5 = vZ
	goto O
P:
	Tp = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(Tp)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(hh)
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Tq != 6 {
		hi = e8
		goto N
	}
	Tr = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Tr)
	hi = e8
	goto N
iA:
	wc = bD + 7
	wd = 48
	if uint32(lC) <= 8 {
		e8 = wc
		hh = wd
		goto P
	}
	b2 = bD + 9
	b3 = wc
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tj = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(Tj)
	we = 1
	Tk = int32(*(*uint8)(unsafe.Add(a, uint32(b2+we))))
	*(*uint8)(unsafe.Add(a, uint32(b3+we))) = uint8(Tk)
	wf = 2
	Tl = int32(*(*uint8)(unsafe.Add(a, uint32(b2+wf))))
	*(*uint8)(unsafe.Add(a, uint32(b3+wf))) = uint8(Tl)
	wg = 3
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(b2+wg))))
	*(*uint8)(unsafe.Add(a, uint32(b3+wg))) = uint8(Tm)
	wh = 4
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(b2+wh))))
	*(*uint8)(unsafe.Add(a, uint32(b3+wh))) = uint8(Tn)
	wi = 5
	To = int32(*(*uint8)(unsafe.Add(a, uint32(b2+wi))))
	*(*uint8)(unsafe.Add(a, uint32(b3+wi))) = uint8(To)
	wj = b3 + 6
	wk = b2 + 8
	if uint32(wk) < uint32(ds) {
		b2 = wk
		b3 = wj
		goto iF
	}
	e8 = wj
	hh = wd
	goto P
iz:
	MY = 4
	v6 = bD + MY
	v7 = 24
	if uint32(lC) <= uint32(MY) {
		e8 = v6
		hh = v7
		goto P
	}
	e6 = bD + 5
	e7 = v6
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tg = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(Tg)
	v8 = 1
	Th = int32(*(*uint8)(unsafe.Add(a, uint32(e6+v8))))
	*(*uint8)(unsafe.Add(a, uint32(e7+v8))) = uint8(Th)
	v9 = 2
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(e6+v9))))
	*(*uint8)(unsafe.Add(a, uint32(e7+v9))) = uint8(Ti)
	wa = e7 + 3
	wb = e6 + 4
	if uint32(wb) < uint32(ds) {
		e6 = wb
		e7 = wa
		goto iG
	}
	e8 = wa
	hh = v7
	goto P
iH:
	if n == 0 {
		j = k
		goto b
	}
	XZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	m4 = n
	m5 = ah
	m6 = 6
	Bf = m4
	hQ = m5
	cL = m6
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(hQ))))
	if XZ == int32(uint32(Bg)>>(uint(cL)%32))&3 {
		goto iJ
	}
iK:
	if cL != 0 {
		goto iL
	}
	Bh = 6
iM:
	Bi = Bf - 1
	if Bi != 0 {
		m4 = Bi
		m5 = hQ + base.B2i32(cL == 0)
		m6 = Bh
		Bf = m4
		hQ = m5
		cL = m6
		goto iI
	}
	j = k
	goto b
iN:
	if n == 0 {
		j = k
		goto b
	}
	XW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	m1 = n
	m2 = ah
	m3 = 4
	Ba = m1
	hP = m2
	cK = m3
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	if XW == int32(uint32(Bb)>>(uint(cK)%32))&15 {
		goto iP
	}
iQ:
	Bc = 4
	if cK != 0 {
		goto iR
	}
	Bd = Bc
iS:
	Be = Ba - 1
	if Be != 0 {
		m1 = Be
		m2 = hP + base.B2i32(cK == 0)
		m3 = Bd
		Ba = m1
		hP = m2
		cK = m3
		goto iO
	}
	j = k
	goto b
iT:
	if n == 0 {
		j = k
		goto b
	}
	AX = 3
	AY = n & AX
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	if uint32(AX) <= uint32(n-1) {
		goto iU
	}
	A6 = ah
iV:
	hO = A6
	A7 = AY
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XU = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	if XU == fo {
		goto iX
	}
iY:
	A8 = 1
	A9 = A7 - A8
	if A9 != 0 {
		hO = hO + A8
		A7 = A9
		goto iW
	}
	j = k
	goto b
iZ:
	if n == 0 {
		j = k
		goto b
	}
	XD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+586)))
	AT = n
	dL = ah
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XE = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if XD != XE {
		goto ah
	}
	XF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+588)))
	AU = dL + 1
	XG = int32(*(*uint8)(unsafe.Add(a, uint32(AU))))
	if XF != XG {
		goto ah
	}
	XH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+590)))
	AV = dL + 2
	XI = int32(*(*uint8)(unsafe.Add(a, uint32(AV))))
	if XH != XI {
		goto ah
	}
	XJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(XJ)
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*uint8)(unsafe.Add(a, uint32(AU))) = uint8(XK)
	XL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+466)))
	*(*uint8)(unsafe.Add(a, uint32(AV))) = uint8(XL)
ah:
	AW = AT - 1
	if AW != 0 {
		AT = AW
		dL = dL + 3
		goto i0
	}
	j = k
	goto b
i1:
	if n == 0 {
		j = k
		goto b
	}
	Xr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+586)))
	AM = n
	bE = k + 3
	m0 = k
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AN = bE - 1
	Xs = int32(*(*uint8)(unsafe.Add(a, uint32(AN))))
	AO = bE - 2
	Xt = int32(*(*uint8)(unsafe.Add(a, uint32(AO))))
	if Xs|Xt<<8 != Xr {
		fn = m0
		goto ai
	}
	Xu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+588)))
	Xv = int32(*(*uint8)(unsafe.Add(a, uint32(bE+1))))
	Xw = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if Xu != Xv|Xw<<8 {
		fn = m0
		goto ai
	}
	Xx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+590)))
	Xy = int32(*(*uint8)(unsafe.Add(a, uint32(bE+3))))
	hN = bE + 2
	Xz = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
	if Xx != Xy|Xz<<8 {
		fn = hN
		goto ai
	}
	AP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(AN))) = uint8(AP)
	fm = 8
	XA = int32(uint32(AP) >> (uint(fm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(AO))) = uint8(XA)
	AQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	AR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	XB = AR<<(uint(fm)%32) | int32(uint32(AR)>>(uint(fm)%32))
	*(*uint16)(unsafe.Add(a, uint32(hN))) = uint16(XB)
	XC = AQ<<(uint(fm)%32) | int32(uint32(AQ)>>(uint(fm)%32))
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(XC)
	fn = hN
ai:
	AS = AM - 1
	if AS != 0 {
		AM = AS
		bE = bE + 6
		m0 = fn
		goto i2
	}
	j = fn
	goto b
i3:
	if n == 0 {
		j = k
		goto b
	}
	AG = n
	dK = ah
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+1))))
	if hL != 0 {
		goto i5
	}
	Xm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	hM = Xm
aj:
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(hM)
	AL = AG - 1
	if AL != 0 {
		AG = AL
		dK = dK + 2
		goto i4
	}
	j = k
	goto b
i6:
	if n == 0 {
		j = k
		goto b
	}
	Av = n
	cb = k + 4
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = cb - 3
	W7 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	W8 = int32(*(*uint8)(unsafe.Add(a, uint32(cb-1))))
	hK = W7 | W8<<8
	if hK != 0 {
		goto i8
	}
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(cb-2))) = uint8(mW)
	Xd = int32(uint32(mW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(Xd)
	mZ = mW
bo:
	AF = Av - 1
	if AF != 0 {
		Av = AF
		cb = cb + 4
		goto i7
	}
	j = mZ
	goto b
i9:
	if n == 0 {
		j = k
		goto b
	}
	Ac = n
	bn = k + 4
	mU = k
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = bn - 3
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if dJ != 0 {
		goto jb
	}
	WS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(WS)
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*uint8)(unsafe.Add(a, uint32(bn-2))) = uint8(WT)
	WU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+466)))
	*(*uint8)(unsafe.Add(a, uint32(bn-1))) = uint8(WU)
	hJ = mU
bp:
	Au = Ac - 1
	if Au != 0 {
		Ac = Au
		bn = bn + 4
		mU = hJ
		goto ja
	}
	j = hJ
	goto b
jc:
	if n == 0 {
		j = k
		goto b
	}
	zu = n
	T = k
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wd = int32(*(*uint8)(unsafe.Add(a, uint32(T+7))))
	zv = 8
	mS = T + zv
	We = int32(*(*uint8)(unsafe.Add(a, uint32(mS))))
	dG = Wd<<(uint(zv)%32) | We
	if dG != 0 {
		goto je
	}
	zC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	dI = 8
	Wr = zC<<(uint(dI)%32) | int32(uint32(zC)>>(uint(dI)%32))
	*(*uint16)(unsafe.Add(a, uint32(T+1))) = uint16(Wr)
	zD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	zE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	Ws = zE<<(uint(dI)%32) | int32(uint32(zE)>>(uint(dI)%32))
	*(*uint16)(unsafe.Add(a, uint32(T+5))) = uint16(Ws)
	Wt = zD<<(uint(dI)%32) | int32(uint32(zD)>>(uint(dI)%32))
	*(*uint16)(unsafe.Add(a, uint32(T+3))) = uint16(Wt)
bq:
	Ab = zu - 1
	if Ab != 0 {
		zu = Ab
		T = mS
		goto jd
	}
	j = mS
	goto b
fe:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8511303)
	a = m.M
	b = m.StepsLeft
	Wc = m.ExcPending
	if Wc != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	wm = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if wm == 0 {
		goto br
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+556))
	if hl == 0 {
		goto br
	}
	lF = 0
	if bi == lF {
		b5 = lF
		goto x
	}
	cA = b4
	fb = b4
	wn = bi
	lG = lF
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+1)))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+2)))
	if base.B2i32(fc == wo)&base.B2i32(wp == fc) == 0 {
		goto jg
	}
	wq = *(*int32)(unsafe.Add(a, uint32(d)+544))
	if wq == 0 {
		lH = fc
		hm = lG
		goto bs
	}
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(fc+wq))))
	lH = Tz
	hm = lG
bs:
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(lH)
	if hj == 0 {
		goto jh
	}
	TA = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+3)))
	*(*uint8)(unsafe.Add(a, uint32(fb)+1)) = uint8(TA)
	wr = fb + 2
	ws = cA + 4
ji:
	wt = wn - 1
	if wt != 0 {
		cA = ws
		fb = wr
		wn = wt
		lG = hm
		goto jf
	}
	b5 = hm
	goto x
br:
	lI = 0
	if bi == lI {
		b5 = lI
		goto x
	}
	cB = b4
	fd = b4
	wu = bi
	wv = lI
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+1)))
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	if base.B2i32(hn == ww)&base.B2i32(wx == hn) != 0 {
		goto jk
	}
	lJ = 1
	wy = int32(uint32(ww*fa+cz*hn+wx*hk) >> 15)
jl:
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(wy)
	if hj == 0 {
		goto jm
	}
	TB = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+3)))
	*(*uint8)(unsafe.Add(a, uint32(fd)+1)) = uint8(TB)
	wz = fd + 2
	wA = cB + 4
jn:
	wB = wu - 1
	if wB != 0 {
		cB = wA
		fd = wz
		wu = wB
		wv = lJ
		goto jj
	}
	b5 = lJ
	goto x
jg:
	Tv = int32(*(*uint8)(unsafe.Add(a, uint32(fc+hl))))
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(wo+hl))))
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(wp+hl))))
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(wm+int32(uint32(Tv*cz+Tw*fa+hk*Tx+16384)>>15)))))
	lH = Ty
	hm = 1
	goto bs
jh:
	wr = fb + 1
	ws = cA + 3
	goto ji
jk:
	lJ = wv
	wy = hn
	goto jl
jm:
	wz = fd + 1
	wA = cB + 3
	goto jn
aZ:
	lT = 0
	if bi == lT {
		b5 = lT
		goto x
	}
	cD = b4
	aN = b4
	wR = bi
	wS = lT
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TP = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	lU = 8
	lV = TP | TQ<<(uint(lU)%32)
	TR = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+3)))
	TS = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	wT = TR | TS<<(uint(lU)%32)
	TT = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+5)))
	TU = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	wU = TT | TU<<(uint(lU)%32)
	wV = lV*cz + wT*fa + wU*hk + 16384
	TV = int32(uint32(wV) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(cD)+1)) = uint8(TV)
	TW = int32(uint32(wV) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(TW)
	if wU != lV {
		goto jp
	}
	wW = wS
jq:
	if hj == 0 {
		goto jr
	}
	TX = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+6)))
	*(*uint8)(unsafe.Add(a, uint32(cD)+2)) = uint8(TX)
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+7)))
	*(*uint8)(unsafe.Add(a, uint32(cD)+3)) = uint8(TY)
	wX = aN + 8
	wY = cD + 4
js:
	if lV == wT {
		goto jt
	}
	lW = 1
ju:
	wZ = wR - 1
	if wZ != 0 {
		cD = wY
		aN = wX
		wR = wZ
		wS = lW
		goto jo
	}
	b5 = lW
	goto x
e5:
	wH = *(*int32)(unsafe.Add(a, uint32(d)+548))
	if wH == 0 {
		wM = wE
		wN = wF
		lS = lL
		goto e7
	}
	TC = *(*int32)(unsafe.Add(a, uint32(d)+524))
	TD = *(*int32)(unsafe.Add(a, uint32(wH+int32(uint32(lM)>>(uint(TC)%32))<<2)))
	TE = int32(*(*uint16)(unsafe.Add(a, uint32(TD+lN<<1))))
	wL = lL
	lR = TE
	goto e6
e8:
	wO = cC + 2
	wP = bj + 6
	goto e9
jp:
	wW = 1
	goto jq
jr:
	wX = aN + 6
	wY = cD + 2
	goto js
jt:
	lW = wW
	goto ju
fa:
	w2 = int32(uint32(lX)>>3) * bi
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8511303)
	a = m.M
	b = m.StepsLeft
	T5 = m.ExcPending
	if T5 != 0 {
		g = w
		f = x
		goto a
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	lZ = T6
	goto fd
fg:
	if l1 == 8 {
		goto jv
	}
	if O == 0 {
		goto j
	}
	xz = O << 2
	xA = hu + xz - 1
	dw = xA
	bl = xA + xz
	xB = O
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uo = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(Uo)
	mc = 1
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(dw-mc))))
	*(*uint8)(unsafe.Add(a, uint32(bl-mc))) = uint8(Up)
	xC = 2
	md = dw - xC
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	*(*uint8)(unsafe.Add(a, uint32(bl-xC))) = uint8(Uq)
	xD = 3
	me = dw - xD
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	*(*uint8)(unsafe.Add(a, uint32(bl-xD))) = uint8(Ur)
	xE = 4
	Us = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	*(*uint8)(unsafe.Add(a, uint32(bl-xE))) = uint8(Us)
	Ut = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	*(*uint8)(unsafe.Add(a, uint32(bl-5))) = uint8(Ut)
	Uu = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	*(*uint8)(unsafe.Add(a, uint32(bl-6))) = uint8(Uu)
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	*(*uint8)(unsafe.Add(a, uint32(bl-7))) = uint8(Uv)
	xF = xB - mc
	if xF != 0 {
		dw = dw - xE
		bl = bl - 8
		xB = xF
		goto jw
	}
	goto j
ff:
	if l1 == 8 {
		goto jx
	}
	if O == 0 {
		goto j
	}
	xe = 1
	xf = hu + O<<(uint(xe)%32) - xe
	du = xf
	b7 = xf + O<<2
	xg = O
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(Uc)
	l6 = 1
	l7 = du - l6
	Ud = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	*(*uint8)(unsafe.Add(a, uint32(b7-l6))) = uint8(Ud)
	xh = 2
	Ue = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(b7-xh))) = uint8(Ue)
	Uf = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	*(*uint8)(unsafe.Add(a, uint32(b7-3))) = uint8(Uf)
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(b7-4))) = uint8(Ug)
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	*(*uint8)(unsafe.Add(a, uint32(b7-5))) = uint8(Uh)
	xi = xg - l6
	if xi != 0 {
		du = du - xh
		b7 = b7 - 6
		xg = xi
		goto jy
	}
	goto j
jx:
	if O == 0 {
		goto j
	}
	l2 = 1
	l3 = hu + O - l2
	w4 = l3 + O<<(uint(l2)%32)
	if O != l2 {
		goto jz
	}
	l5 = l3
	hv = w4
jA:
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(hv-1))) = uint8(xd)
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(xd)
	Ub = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(hv-2))) = uint8(Ub)
	goto j
jz:
	fe = l3
	b6 = w4
	w5 = O & -2
jB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w6 = 1
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	*(*uint8)(unsafe.Add(a, uint32(b6-w6))) = uint8(w7)
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(w7)
	l4 = 2
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	*(*uint8)(unsafe.Add(a, uint32(b6-l4))) = uint8(T9)
	w8 = fe - w6
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(w8))))
	*(*uint8)(unsafe.Add(a, uint32(b6-4))) = uint8(w9)
	*(*uint8)(unsafe.Add(a, uint32(b6-3))) = uint8(w9)
	Ua = int32(*(*uint8)(unsafe.Add(a, uint32(w8))))
	*(*uint8)(unsafe.Add(a, uint32(b6-5))) = uint8(Ua)
	xa = b6 - 6
	xb = fe - l4
	xc = w5 - l4
	if xc != 0 {
		fe = xb
		b6 = xa
		w5 = xc
		goto jB
	}
	if O&1 == 0 {
		goto j
	}
	l5 = xb
	hv = xa
	goto jA
jv:
	if O == 0 {
		goto j
	}
	l8 = 1
	xj = O << (uint(l8) % 32)
	l9 = hu + xj - l8
	xk = l9 + xj
	if O != l8 {
		goto jC
	}
	mb = l9
	ff = xk
jD:
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(Um)
	xw = 1
	xx = mb - xw
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(xx))))
	*(*uint8)(unsafe.Add(a, uint32(ff-2))) = uint8(xy)
	*(*uint8)(unsafe.Add(a, uint32(ff-xw))) = uint8(xy)
	Un = int32(*(*uint8)(unsafe.Add(a, uint32(xx))))
	*(*uint8)(unsafe.Add(a, uint32(ff-3))) = uint8(Un)
	goto j
jC:
	dv = l9
	bk = xk
	xl = O & -2
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ui = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(Ui)
	ma = 2
	xm = 1
	xn = dv - xm
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(xn))))
	*(*uint8)(unsafe.Add(a, uint32(bk-ma))) = uint8(xo)
	*(*uint8)(unsafe.Add(a, uint32(bk-xm))) = uint8(xo)
	xp = 3
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(xn))))
	*(*uint8)(unsafe.Add(a, uint32(bk-xp))) = uint8(Uj)
	xq = 4
	Uk = int32(*(*uint8)(unsafe.Add(a, uint32(dv-ma))))
	*(*uint8)(unsafe.Add(a, uint32(bk-xq))) = uint8(Uk)
	xr = dv - xp
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(xr))))
	*(*uint8)(unsafe.Add(a, uint32(bk-6))) = uint8(xs)
	*(*uint8)(unsafe.Add(a, uint32(bk-5))) = uint8(xs)
	Ul = int32(*(*uint8)(unsafe.Add(a, uint32(xr))))
	*(*uint8)(unsafe.Add(a, uint32(bk-7))) = uint8(Ul)
	xt = bk - 8
	xu = dv - xq
	xv = xl - ma
	if xv != 0 {
		dv = xu
		bk = xt
		xl = xv
		goto jE
	}
	if O&1 == 0 {
		goto j
	}
	mb = xu
	ff = xt
	goto jD
fh:
	xJ = int32(uint32(mf)>>3) * O
	goto fi
jF:
	Wb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(Wb)
	j = mv
	goto b
fm:
	VE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if VE == 8 {
		goto jG
	}
	za = 0
	if dx != 0 {
		goto jH
	}
	zb = 1
jI:
	if zb == 0 {
		goto jc
	}
	if n == 0 {
		j = k
		goto b
	}
	zc = n
	aB = k
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VR = int32(*(*uint8)(unsafe.Add(a, uint32(aB+7))))
	zd = 8
	mN = aB + zd
	VS = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	dD = VR<<(uint(zd)%32) | VS
	if dD == 65535 {
		goto bt
	}
	if dD == 0 {
		goto jK
	}
	zh = aB + 2
	VW = int32(*(*uint8)(unsafe.Add(a, uint32(zh))))
	zi = aB + 1
	VX = int32(*(*uint8)(unsafe.Add(a, uint32(zi))))
	mO = 8
	mP = dD ^ 65535
	VY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	mQ = 32768
	zj = (VW|VX<<(uint(mO)%32))*dD + mP*VY + mQ
	dF = 16
	zk = int32(uint32(zj)>>(uint(dF)%32)) + zj
	VZ = int32(uint32(zk) >> (uint(dF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zh))) = uint8(VZ)
	mR = 24
	V0 = int32(uint32(zk) >> (uint(mR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zi))) = uint8(V0)
	zl = aB + 4
	V1 = int32(*(*uint8)(unsafe.Add(a, uint32(zl))))
	zm = aB + 3
	V2 = int32(*(*uint8)(unsafe.Add(a, uint32(zm))))
	V3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	zn = (V1|V2<<(uint(mO)%32))*dD + mP*V3 + mQ
	zo = int32(uint32(zn)>>(uint(dF)%32)) + zn
	V4 = int32(uint32(zo) >> (uint(dF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zl))) = uint8(V4)
	V5 = int32(uint32(zo) >> (uint(mR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zm))) = uint8(V5)
	zp = aB + 6
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(zp))))
	zq = aB + 5
	V7 = int32(*(*uint8)(unsafe.Add(a, uint32(zq))))
	V8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	zr = (V6|V7<<(uint(mO)%32))*dD + mP*V8 + mQ
	zs = int32(uint32(zr)>>(uint(dF)%32)) + zr
	V9 = int32(uint32(zs) >> (uint(dF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zp))) = uint8(V9)
	Wa = int32(uint32(zs) >> (uint(mR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zq))) = uint8(Wa)
bt:
	zt = zc - 1
	if zt != 0 {
		zc = zt
		aB = mN
		goto jJ
	}
	j = mN
	goto b
fl:
	Vs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Vs == 8 {
		goto jL
	}
	yT = 0
	if dx != 0 {
		goto jM
	}
	yU = 1
jN:
	if yU == 0 {
		goto i6
	}
	if n == 0 {
		j = k
		goto b
	}
	yV = n
	cI = k + 4
jO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vw = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	Vx = int32(*(*uint8)(unsafe.Add(a, uint32(cI-1))))
	hD = Vw | Vx<<8
	if hD == 65535 {
		goto bu
	}
	mH = cI - 3
	if hD == 0 {
		goto jP
	}
	Vz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	yX = cI - 2
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(yX))))
	VB = int32(*(*uint8)(unsafe.Add(a, uint32(mH))))
	yY = Vz*(hD^65535) + hD*(VA|VB<<8) + 32768
	yZ = 16
	y0 = int32(uint32(yY)>>(uint(yZ)%32)) + yY
	VC = int32(uint32(y0) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(VC)
	VD = int32(uint32(y0) >> (uint(yZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(yX))) = uint8(VD)
bu:
	y1 = yV - 1
	if y1 != 0 {
		yV = y1
		cI = cI + 4
		goto jO
	}
	j = k
	goto b
fk:
	U5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if U5 == 8 {
		goto jQ
	}
	if aA == 0 {
		goto i1
	}
	if n == 0 {
		j = k
		goto b
	}
	Vh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+586)))
	yu = n
	bm = k + 3
jR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yv = 2
	yw = bm + yv
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(yw))))
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(bm+3))))
	yz = 1
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(bm+yz))))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	mB = bm - yz
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(mB))))
	mC = bm - yv
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(mC))))
	if yB|yC<<8 != Vh {
		goto ak
	}
	Vi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+588)))
	if Vi != mA<<8|yA {
		goto ak
	}
	Vj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+590)))
	if Vj != yx<<8|yy {
		goto ak
	}
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(mB))) = uint8(yD)
	mD = 8
	Vk = int32(uint32(yD) >> (uint(mD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mC))) = uint8(Vk)
	yE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	Vl = yE<<(uint(mD)%32) | int32(uint32(yE)>>(uint(mD)%32))
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(Vl)
	yH = d + 466
jS:
	yI = int32(*(*uint16)(unsafe.Add(a, uint32(yH))))
	yJ = 8
	Vr = yI<<(uint(yJ)%32) | int32(uint32(yI)>>(uint(yJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(yw))) = uint16(Vr)
	yK = yu - 1
	if yK != 0 {
		yu = yK
		bm = bm + 6
		goto jR
	}
	j = mA
	goto b
fj:
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if base.I32_popcnt(xK) != 1 {
		j = k
		goto b
	}
	switch base.I32_ctz(xK) {
	case 0:
		goto jT
	case 1:
		goto jU
	case 2:
		goto jV
	case 3:
		goto jW
	case 4:
	default:
		j = k
		goto b
	}
	if aA != 0 {
		goto jX
	}
	if n == 0 {
		j = k
		goto b
	}
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	if n != 1 {
		goto jY
	}
	hB = ah
jZ:
	U2 = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+1)))
	U3 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if mx != U2|U3<<8 {
		j = k
		goto b
	}
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	yo = 8
	U4 = yn<<(uint(yo)%32) | int32(uint32(yn)>>(uint(yo)%32))
	*(*uint16)(unsafe.Add(a, uint32(hB))) = uint16(U4)
	j = k
	goto b
jW:
	if S == 0 {
		goto iT
	}
	if n == 0 {
		j = k
		goto b
	}
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	if n != 1 {
		goto j0
	}
	hA = ah
	mv = k
j1:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	if mu == x8 {
		goto jF
	}
	US = int32(*(*uint8)(unsafe.Add(a, uint32(x8+S))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(US)
	j = mv
	goto b
jV:
	if S == 0 {
		goto iN
	}
	if n == 0 {
		j = k
		goto b
	}
	UK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	mo = n
	mp = ah
	mq = 4
	xV = mo
	hy = mp
	cG = mq
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	mr = int32(uint32(xW)>>(uint(cG)%32)) & 15
	if UK == mr {
		goto j3
	}
	xX = 4
	UM = int32(*(*uint8)(unsafe.Add(a, uint32(mr+S+mr<<(uint(xX)%32)))))
	ms = int32(uint32(UM) >> (uint(xX) % 32))
j4:
	mt = 4
	UN = int32(int64(int32(base.Ui32(int32(3855))>>(uint(mt-cG)%32))&xW) | int64(ms<<(uint(cG)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(UN)
	if cG != 0 {
		goto j5
	}
	xY = mt
j6:
	xZ = xV - 1
	if xZ != 0 {
		mo = xZ
		mp = hy + base.B2i32(cG == 0)
		mq = xY
		xV = mo
		hy = mp
		cG = mq
		goto j2
	}
	j = ms
	goto b
jU:
	if S == 0 {
		goto iH
	}
	if n == 0 {
		j = k
		goto b
	}
	UG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	mk = n
	ml = ah
	mm = 6
	xP = mk
	hx = ml
	cF = mm
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	fg = int32(uint32(mn)>>(uint(cF)%32)) & 3
	if UG == fg {
		goto j8
	}
	xQ = 6
	UI = int32(*(*uint8)(unsafe.Add(a, uint32(S+fg<<2+fg<<4+fg<<(uint(xQ)%32)+fg))))
	xR = int32(uint32(UI) >> (uint(xQ) % 32))
j9:
	xS = 6
	UJ = int32(int64(int32(base.Ui32(int32(16191))>>(uint(xS-cF)%32))&mn) | int64(xR<<(uint(cF)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hx))) = uint8(UJ)
	if cF != 0 {
		goto ka
	}
	xT = xS
kb:
	xU = xP - 1
	if xU != 0 {
		mk = xU
		ml = hx + base.B2i32(cF == 0)
		mm = xT
		xP = mk
		hx = ml
		cF = mm
		goto j7
	}
	j = mn
	goto b
jT:
	if n == 0 {
		j = k
		goto b
	}
	UD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	mh = n
	mi = ah
	mj = 7
	xL = mh
	hw = mi
	cE = mj
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	if UD == int32(uint32(xM)>>(uint(cE)%32))&1 {
		goto kd
	}
ke:
	if cE != 0 {
		goto kf
	}
	xN = 7
kg:
	xO = xL - 1
	if xO != 0 {
		mh = xO
		mi = hw + base.B2i32(cE == 0)
		mj = xN
		xL = mh
		hw = mi
		cE = mj
		goto kc
	}
	j = k
	goto b
kd:
	UE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	UF = int32(int64(int32(base.Ui32(int32(32639))>>(uint(7-cE)%32))&xM) | int64(UE<<(uint(cE)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(UF)
	goto ke
kf:
	xN = cE - 1
	goto kg
j8:
	UH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	xR = UH
	goto j9
ka:
	xT = cF - 2
	goto kb
j3:
	UL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	ms = UL
	goto j4
j5:
	xY = cG - mt
	goto j6
j0:
	x0 = n & -2
	fh = ah
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if x1 == mu {
		goto ki
	}
	UP = int32(*(*uint8)(unsafe.Add(a, uint32(x1+S))))
	x2 = UP
kj:
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(x2)
	x3 = fh + 1
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(x3))))
	if x4 != mu {
		goto kk
	}
	UR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	hz = UR
kl:
	*(*uint8)(unsafe.Add(a, uint32(x3))) = uint8(hz)
	x5 = 2
	x6 = fh + x5
	x7 = x0 - x5
	if x7 != 0 {
		x0 = x7
		fh = x6
		goto kh
	}
	if n&1 == 0 {
		j = hz
		goto b
	}
	hA = x6
	mv = hz
	goto j1
ki:
	UO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	x2 = UO
	goto kj
kk:
	UQ = int32(*(*uint8)(unsafe.Add(a, uint32(x4+S))))
	hz = UQ
	goto kl
jX:
	if n == 0 {
		j = k
		goto b
	}
	UT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	x9 = n
	fi = ah
km:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(fi+1))))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if UT != ya|mw<<8 {
		goto kn
	}
	yb = d + 468
ko:
	yc = int32(*(*uint16)(unsafe.Add(a, uint32(yb))))
	yd = 8
	UV = yc<<(uint(yd)%32) | int32(uint32(yc)>>(uint(yd)%32))
	*(*uint16)(unsafe.Add(a, uint32(fi))) = uint16(UV)
	ye = x9 - 1
	if ye != 0 {
		x9 = ye
		fi = fi + 2
		goto km
	}
	j = mw
	goto b
kn:
	UU = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(ya)>>(uint(X)%32))<<2)))
	yb = UU + mw<<1
	goto ko
jY:
	yf = n & -2
	cH = k + 2
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UW = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	yg = cH - 1
	UX = int32(*(*uint8)(unsafe.Add(a, uint32(yg))))
	if mx == UW|UX<<8 {
		goto kq
	}
kr:
	UZ = int32(*(*uint8)(unsafe.Add(a, uint32(cH+2))))
	yi = cH + 1
	U0 = int32(*(*uint8)(unsafe.Add(a, uint32(yi))))
	if mx == UZ|U0<<8 {
		goto ks
	}
kt:
	yl = cH + 4
	ym = yf - 2
	if ym != 0 {
		yf = ym
		cH = yl
		goto kp
	}
	if n&1 == 0 {
		j = k
		goto b
	}
	hB = yl - 1
	goto jZ
kq:
	yh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(yh)
	UY = int32(uint32(yh) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(yg))) = uint8(UY)
	goto kr
ks:
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	yk = 8
	U1 = yj<<(uint(yk)%32) | int32(uint32(yj)>>(uint(yk)%32))
	*(*uint16)(unsafe.Add(a, uint32(yi))) = uint16(U1)
	goto kt
jQ:
	if S == 0 {
		goto iZ
	}
	if n == 0 {
		j = k
		goto b
	}
	U6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+586)))
	yp = n
	b9 = ah
ku:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = b9 + 1
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(my))))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if U6 != mz {
		goto al
	}
	U7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+588)))
	if U7 != yq {
		goto al
	}
	U8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+590)))
	yr = b9 + 2
	U9 = int32(*(*uint8)(unsafe.Add(a, uint32(yr))))
	if U8 != U9 {
		goto al
	}
	Va = int32(*(*uint8)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(Va)
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(Vb)
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+466)))
	*(*uint8)(unsafe.Add(a, uint32(yr))) = uint8(Vc)
kv:
	yt = yp - 1
	if yt != 0 {
		yp = yt
		b9 = b9 + 3
		goto ku
	}
	j = mz
	goto b
al:
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(mz+S))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(Vd)
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(yq+S))))
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(Ve)
	ys = b9 + 2
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(ys))))
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(S+Vf))))
	*(*uint8)(unsafe.Add(a, uint32(ys))) = uint8(Vg)
	goto kv
ak:
	mE = 2
	Vm = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(yB)>>(uint(X)%32))<<(uint(mE)%32))))
	mF = 1
	yF = int32(*(*uint16)(unsafe.Add(a, uint32(Vm+yC<<(uint(mF)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(mB))) = uint8(yF)
	mG = 8
	Vn = int32(uint32(yF) >> (uint(mG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mC))) = uint8(Vn)
	Vo = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(yA)>>(uint(X)%32))<<(uint(mE)%32))))
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(Vo+mA<<(uint(mF)%32)))))
	Vp = yG<<(uint(mG)%32) | int32(uint32(yG)>>(uint(mG)%32))
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(Vp)
	Vq = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(yy)>>(uint(X)%32))<<(uint(mE)%32))))
	yH = Vq + yx<<(uint(mF)%32)
	goto jS
jL:
	yL = 0
	if S != 0 {
		goto kw
	}
	yM = 1
kx:
	if yM == 0 {
		goto i3
	}
	if n == 0 {
		j = k
		goto b
	}
	yN = n
	fj = ah
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(fj+1))))
	if hC != 255 {
		goto kz
	}
kA:
	yS = yN - 1
	if yS != 0 {
		yN = yS
		fj = fj + 2
		goto ky
	}
	j = k
	goto b
kw:
	yM = base.B2i32(dz == yL) | base.B2i32(dA == yL)
	goto kx
kz:
	if hC == 0 {
		goto kB
	}
	Vu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	yO = Vu*(hC^255) + Vv*hC + 128
	yP = 65280
	yQ = 8
	yR = int32(uint32((int32(uint32(yO&yP)>>(uint(yQ)%32))+yO)&yP) >> (uint(yQ) % 32))
kC:
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(yR)
	goto kA
kB:
	Vt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	yR = Vt
	goto kC
jM:
	yU = base.B2i32(aA == yT) | base.B2i32(dy == yT)
	goto jN
jP:
	yW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(cI-2))) = uint8(yW)
	Vy = int32(uint32(yW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(Vy)
	goto bu
jG:
	y2 = 0
	if S != 0 {
		goto kD
	}
	y3 = 1
kE:
	if y3 == 0 {
		goto i9
	}
	if n == 0 {
		j = k
		goto b
	}
	y4 = n
	ca = k + 4
	mI = k
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if dB == 255 {
		hF = mI
		goto bv
	}
	mJ = ca - 3
	if dB == 0 {
		goto kG
	}
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	hE = 255
	mK = dB ^ hE
	VJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	mL = 128
	mM = VI*dB + mK*VJ + mL
	dC = 8
	VK = int32(uint32(int32(uint32(mM)>>(uint(dC)%32))&hE+mM) >> (uint(dC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(VK)
	y5 = ca - 2
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(y5))))
	VM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	y6 = VL*dB + VM*mK + mL
	VN = int32(uint32(int32(uint32(y6)>>(uint(dC)%32))&hE+y6) >> (uint(dC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y5))) = uint8(VN)
	y7 = ca - 1
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(y7))))
	VP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	y8 = VO*dB + VP*mK + mL
	VQ = int32(uint32(int32(uint32(y8)>>(uint(dC)%32))&hE+y8) >> (uint(dC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y7))) = uint8(VQ)
	hF = mM
bv:
	y9 = y4 - 1
	if y9 != 0 {
		y4 = y9
		ca = ca + 4
		mI = hF
		goto kF
	}
	j = hF
	goto b
kD:
	y3 = base.B2i32(dz == y2) | base.B2i32(dA == y2)
	goto kE
kG:
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(VF)
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*uint8)(unsafe.Add(a, uint32(ca-2))) = uint8(VG)
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+466)))
	*(*uint8)(unsafe.Add(a, uint32(ca-1))) = uint8(VH)
	hF = mI
	goto bv
jH:
	zb = base.B2i32(aA == za) | base.B2i32(dy == za)
	goto jI
jK:
	ze = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	dE = 8
	VT = ze<<(uint(dE)%32) | int32(uint32(ze)>>(uint(dE)%32))
	*(*uint16)(unsafe.Add(a, uint32(aB+1))) = uint16(VT)
	zf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	zg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	VU = zg<<(uint(dE)%32) | int32(uint32(zg)>>(uint(dE)%32))
	*(*uint16)(unsafe.Add(a, uint32(aB+5))) = uint16(VU)
	VV = zf<<(uint(dE)%32) | int32(uint32(zf)>>(uint(dE)%32))
	*(*uint16)(unsafe.Add(a, uint32(aB+3))) = uint16(VV)
	goto bt
kH:
	zF = 2
	zG = T + zF
	Wu = int32(*(*uint8)(unsafe.Add(a, uint32(zG))))
	Wv = *(*int32)(unsafe.Add(a, uint32(dx+int32(uint32(Wu)>>(uint(X)%32))<<(uint(zF)%32))))
	zH = 1
	zI = T + zH
	Ww = int32(*(*uint8)(unsafe.Add(a, uint32(zI))))
	Wx = int32(*(*uint16)(unsafe.Add(a, uint32(Wv+Ww<<(uint(zH)%32)))))
	mT = dG ^ 65535
	Wy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+472)))
	zJ = dG*Wx + mT*Wy + 32768
	zK = 16
	zL = int32(uint32(zJ)>>(uint(zK)%32)) + zJ
	zM = int32(uint32(zL) >> 24)
	zN = int32(uint32(zL) >> (uint(zK) % 32))
	if b8 == 0 {
		goto kI
	}
	zP = zM
	zQ = zN
kJ:
	*(*uint8)(unsafe.Add(a, uint32(zG))) = uint8(zQ)
	*(*uint8)(unsafe.Add(a, uint32(zI))) = uint8(zP)
	zR = T + 4
	WA = int32(*(*uint8)(unsafe.Add(a, uint32(zR))))
	WB = *(*int32)(unsafe.Add(a, uint32(dx+int32(uint32(WA)>>(uint(X)%32))<<2)))
	zS = T + 3
	WC = int32(*(*uint8)(unsafe.Add(a, uint32(zS))))
	WD = int32(*(*uint16)(unsafe.Add(a, uint32(WB+WC<<1))))
	WE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+474)))
	zT = dG*WD + mT*WE + 32768
	zU = 16
	zV = int32(uint32(zT)>>(uint(zU)%32)) + zT
	zW = int32(uint32(zV) >> 24)
	zX = int32(uint32(zV) >> (uint(zU) % 32))
	if b8 == 0 {
		goto kK
	}
	zZ = zW
	z0 = zX
kL:
	*(*uint8)(unsafe.Add(a, uint32(zR))) = uint8(z0)
	*(*uint8)(unsafe.Add(a, uint32(zS))) = uint8(zZ)
	z1 = T + 6
	WG = int32(*(*uint8)(unsafe.Add(a, uint32(z1))))
	WH = *(*int32)(unsafe.Add(a, uint32(dx+int32(uint32(WG)>>(uint(X)%32))<<2)))
	z2 = T + 5
	WI = int32(*(*uint8)(unsafe.Add(a, uint32(z2))))
	WJ = int32(*(*uint16)(unsafe.Add(a, uint32(WH+WI<<1))))
	WK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+476)))
	z3 = dG*WJ + mT*WK + 32768
	z4 = 16
	z5 = int32(uint32(z3)>>(uint(z4)%32)) + z3
	z6 = int32(uint32(z5) >> 24)
	z7 = int32(uint32(z5) >> (uint(z4) % 32))
	if b8 == 0 {
		goto kM
	}
	z9 = z6
	Aa = z7
kN:
	*(*uint8)(unsafe.Add(a, uint32(z1))) = uint8(Aa)
	*(*uint8)(unsafe.Add(a, uint32(z2))) = uint8(z9)
	goto bq
je:
	if dG != 65535 {
		goto kH
	}
	hG = 1
	zw = T + hG
	hH = 2
	Wf = int32(*(*uint8)(unsafe.Add(a, uint32(T+hH))))
	Wg = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(Wf)>>(uint(X)%32))<<(uint(hH)%32))))
	Wh = int32(*(*uint8)(unsafe.Add(a, uint32(zw))))
	zx = int32(*(*uint16)(unsafe.Add(a, uint32(Wg+Wh<<(uint(hG)%32)))))
	dH = 8
	Wi = zx<<(uint(dH)%32) | int32(uint32(zx)>>(uint(dH)%32))
	*(*uint16)(unsafe.Add(a, uint32(zw))) = uint16(Wi)
	zy = T + 3
	Wj = int32(*(*uint8)(unsafe.Add(a, uint32(T+4))))
	Wk = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(Wj)>>(uint(X)%32))<<(uint(hH)%32))))
	Wl = int32(*(*uint8)(unsafe.Add(a, uint32(zy))))
	zz = int32(*(*uint16)(unsafe.Add(a, uint32(Wk+Wl<<(uint(hG)%32)))))
	Wm = zz<<(uint(dH)%32) | int32(uint32(zz)>>(uint(dH)%32))
	*(*uint16)(unsafe.Add(a, uint32(zy))) = uint16(Wm)
	zA = T + 5
	Wn = int32(*(*uint8)(unsafe.Add(a, uint32(T+6))))
	Wo = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(Wn)>>(uint(X)%32))<<(uint(hH)%32))))
	Wp = int32(*(*uint8)(unsafe.Add(a, uint32(zA))))
	zB = int32(*(*uint16)(unsafe.Add(a, uint32(Wo+Wp<<(uint(hG)%32)))))
	Wq = zB<<(uint(dH)%32) | int32(uint32(zB)>>(uint(dH)%32))
	*(*uint16)(unsafe.Add(a, uint32(zA))) = uint16(Wq)
	goto bq
kI:
	Wz = *(*int32)(unsafe.Add(a, uint32(dy+int32(uint32(zN&255)>>(uint(X)%32))<<2)))
	zO = int32(*(*uint16)(unsafe.Add(a, uint32(Wz+zM<<1))))
	zP = int32(uint32(zO) >> 8)
	zQ = zO
	goto kJ
kK:
	WF = *(*int32)(unsafe.Add(a, uint32(dy+int32(uint32(zX&255)>>(uint(X)%32))<<2)))
	zY = int32(*(*uint16)(unsafe.Add(a, uint32(WF+zW<<1))))
	zZ = int32(uint32(zY) >> 8)
	z0 = zY
	goto kL
kM:
	WL = *(*int32)(unsafe.Add(a, uint32(dy+int32(uint32(z7&255)>>(uint(X)%32))<<2)))
	z8 = int32(*(*uint16)(unsafe.Add(a, uint32(WL+z6<<1))))
	z9 = int32(uint32(z8) >> 8)
	Aa = z8
	goto kN
kO:
	WV = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	WW = int32(*(*uint8)(unsafe.Add(a, uint32(dz+WV))))
	Af = 255
	hI = dJ ^ Af
	WX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+472)))
	Ag = WW*dJ + hI*WX + 128
	Ah = 8
	Ai = int32(uint32(int32(uint32(Ag)>>(uint(Ah)%32))&Af+Ag) >> (uint(Ah) % 32))
	if b8 != 0 {
		goto kP
	}
	WY = int32(*(*uint8)(unsafe.Add(a, uint32(dA+Ai&255))))
	Aj = WY
kQ:
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(Aj)
	Ak = bn - 2
	WZ = int32(*(*uint8)(unsafe.Add(a, uint32(Ak))))
	W0 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+WZ))))
	W1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+474)))
	Al = W0*dJ + W1*hI + 128
	Am = 8
	An = int32(uint32(int32(uint32(Al)>>(uint(Am)%32))&255+Al) >> (uint(Am) % 32))
	if b8 != 0 {
		goto kR
	}
	W2 = int32(*(*uint8)(unsafe.Add(a, uint32(dA+An&255))))
	Ao = W2
kS:
	*(*uint8)(unsafe.Add(a, uint32(Ak))) = uint8(Ao)
	Ap = bn - 1
	W3 = int32(*(*uint8)(unsafe.Add(a, uint32(Ap))))
	W4 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+W3))))
	W5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+476)))
	Aq = dJ*W4 + W5*hI + 128
	Ar = 8
	As = int32(uint32(int32(uint32(Aq)>>(uint(Ar)%32))&255+Aq) >> (uint(Ar) % 32))
	if b8 != 0 {
		goto kT
	}
	W6 = int32(*(*uint8)(unsafe.Add(a, uint32(dA+As&255))))
	At = W6
kU:
	*(*uint8)(unsafe.Add(a, uint32(Ap))) = uint8(At)
	hJ = hI
	goto bp
jb:
	if dJ != 255 {
		goto kO
	}
	WM = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	WN = int32(*(*uint8)(unsafe.Add(a, uint32(S+WM))))
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(WN)
	Ad = bn - 2
	WO = int32(*(*uint8)(unsafe.Add(a, uint32(Ad))))
	WP = int32(*(*uint8)(unsafe.Add(a, uint32(S+WO))))
	*(*uint8)(unsafe.Add(a, uint32(Ad))) = uint8(WP)
	Ae = bn - 1
	WQ = int32(*(*uint8)(unsafe.Add(a, uint32(Ae))))
	WR = int32(*(*uint8)(unsafe.Add(a, uint32(S+WQ))))
	*(*uint8)(unsafe.Add(a, uint32(Ae))) = uint8(WR)
	hJ = mU
	goto bp
kP:
	Aj = Ai
	goto kQ
kR:
	Ao = An
	goto kS
kT:
	At = As
	goto kU
kV:
	Ay = 2
	Az = cb - Ay
	Xe = int32(*(*uint8)(unsafe.Add(a, uint32(Az))))
	Xf = *(*int32)(unsafe.Add(a, uint32(dx+int32(uint32(Xe)>>(uint(X)%32))<<(uint(Ay)%32))))
	Xg = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	Xh = int32(*(*uint16)(unsafe.Add(a, uint32(Xf+Xg<<1))))
	Xi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+478)))
	AA = hK*Xh + Xi*(hK^65535) + 32768
	AB = 16
	mX = int32(uint32(AA)>>(uint(AB)%32)) + AA
	AC = int32(uint32(mX) >> (uint(AB) % 32))
	if b8 != 0 {
		goto kW
	}
	Xj = *(*int32)(unsafe.Add(a, uint32(dy+int32(uint32(AC&255)>>(uint(X)%32))<<2)))
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(Xj+int32(uint32(mX)>>23)&510))))
	mY = AD
	AE = int32(uint32(AD) >> 8)
kX:
	*(*uint8)(unsafe.Add(a, uint32(Az))) = uint8(mY)
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(AE)
	mZ = mY
	goto bo
i8:
	if hK != 65535 {
		goto kV
	}
	Aw = 2
	Ax = cb - Aw
	W9 = int32(*(*uint8)(unsafe.Add(a, uint32(Ax))))
	Xa = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(W9)>>(uint(X)%32))<<(uint(Aw)%32))))
	Xb = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(Xa+Xb<<1))))
	*(*uint8)(unsafe.Add(a, uint32(Ax))) = uint8(mV)
	Xc = int32(uint32(mV) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(Xc)
	mZ = mV
	goto bo
kW:
	mY = AC
	AE = int32(uint32(mX) >> 24)
	goto kX
kY:
	Xn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+478)))
	Xo = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	Xp = int32(*(*uint8)(unsafe.Add(a, uint32(dz+Xo))))
	AH = Xn*(hL^255) + Xp*hL + 128
	AI = 65280
	AJ = 8
	AK = int32(uint32((int32(uint32(AH&AI)>>(uint(AJ)%32))+AH)&AI) >> (uint(AJ) % 32))
	if b8 != 0 {
		hM = AK
		goto aj
	}
	Xq = int32(*(*uint8)(unsafe.Add(a, uint32(AK+dA))))
	hM = Xq
	goto aj
i5:
	if hL != 255 {
		goto kY
	}
	Xk = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	Xl = int32(*(*uint8)(unsafe.Add(a, uint32(S+Xk))))
	hM = Xl
	goto aj
iU:
	cJ = k + 2
	AZ = n & -4
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A0 = cJ - 1
	XM = int32(*(*uint8)(unsafe.Add(a, uint32(A0))))
	if XM == fo {
		goto k0
	}
k1:
	XO = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if XO == fo {
		goto k2
	}
k3:
	A1 = cJ + 1
	XQ = int32(*(*uint8)(unsafe.Add(a, uint32(A1))))
	if XQ == fo {
		goto k4
	}
k5:
	A2 = cJ + 2
	XS = int32(*(*uint8)(unsafe.Add(a, uint32(A2))))
	if XS == fo {
		goto k6
	}
k7:
	A3 = 4
	A4 = cJ + A3
	A5 = AZ - A3
	if A5 != 0 {
		cJ = A4
		AZ = A5
		goto kZ
	}
	if AY == 0 {
		j = k
		goto b
	}
	A6 = A4 - 1
	goto iV
k0:
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(A0))) = uint8(XN)
	goto k1
k2:
	XP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(XP)
	goto k3
k4:
	XR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(A1))) = uint8(XR)
	goto k5
k6:
	XT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(A2))) = uint8(XT)
	goto k7
iX:
	XV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(hO))) = uint8(XV)
	goto iY
iP:
	XX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	XY = int32(int64(int32(base.Ui32(int32(3855))>>(uint(4-cK)%32))&Bb) | int64(XX<<(uint(cK)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hP))) = uint8(XY)
	goto iQ
iR:
	Bd = cK - Bc
	goto iS
iJ:
	X0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	X1 = int32(int64(int32(base.Ui32(int32(16191))>>(uint(6-cL)%32))&Bg) | int64(X0<<(uint(cL)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hQ))) = uint8(X1)
	goto iK
iL:
	Bh = cL - 2
	goto iM
fn:
	X2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	Bl = X2
	goto fo
fp:
	Bm = base.B2i32(uint32(cM) <= 8)
	goto fq
fr:
	if base.B2i32(h == 0)|base.B2i32(cM != 2) != 0 {
		goto k8
	}
	hV = aD
	Ce = 0
k9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	Cf = 48
	hW = ft & Cf
	cS = 2
	dN = 4
	Zp = int32(*(*uint8)(unsafe.Add(a, uint32(v+hW<<(uint(cS)%32)+int32(uint32(hW)>>(uint(cS)%32))+int32(uint32(hW)>>(uint(dN)%32))+hW))))
	Cg = 192
	nb = ft & Cg
	nc = 6
	Zq = int32(*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(nb)>>(uint(cS)%32))+int32(uint32(nb)>>(uint(dN)%32))+int32(uint32(ft)>>(uint(nc)%32))+nb))))
	Ch = 12
	hX = ft & Ch
	Zr = int32(*(*uint8)(unsafe.Add(a, uint32(v+hX<<(uint(dN)%32)+hX<<(uint(cS)%32)+int32(uint32(hX)>>(uint(cS)%32))+hX))))
	hY = ft & 3
	Zs = int32(*(*uint8)(unsafe.Add(a, uint32(v+hY<<(uint(nc)%32)+hY<<(uint(dN)%32)+hY<<(uint(cS)%32)+hY))))
	Zt = int32(uint32(Zp)>>(uint(cS)%32))&Cf | Zq&Cg | int32(uint32(Zr)>>(uint(dN)%32))&Ch | int32(uint32(Zs)>>(uint(nc)%32))
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(Zt)
	Ci = Ce + dN
	if uint32(Ci) < uint32(h) {
		hV = hV + 1
		Ce = Ci
		goto k9
	}
	Zu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	Cj = Zu
la:
	switch Cj&255 - 4 {
	case 0:
		goto lb
	default:
		A = h
		goto c
	case 4:
		goto lc
	case 12:
		goto ld
	}
ft:
	if cM != 8 {
		goto le
	}
	if h == 0 {
		A = h
		goto c
	}
	B2 = 3
	B3 = h & B2
	if uint32(B2) <= uint32(h-1) {
		goto lf
	}
	Cb = aD
lg:
	hU = Cb
	Cc = B3
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Zn = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	Zo = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zn))))
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(Zo)
	Cd = Cc - 1
	if Cd != 0 {
		hU = hU + 2
		Cc = Cd
		goto lh
	}
	A = h
	goto c
fu:
	if cM != 8 {
		goto li
	}
	if h == 0 {
		A = h
		goto c
	}
	if h != 1 {
		goto lj
	}
	cP = aD
lk:
	YX = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	YY = int32(*(*uint8)(unsafe.Add(a, uint32(v+YX))))
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(YY)
	YZ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+1)))
	Y0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+YZ))))
	*(*uint8)(unsafe.Add(a, uint32(cP)+1)) = uint8(Y0)
	Y1 = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+2)))
	Y2 = int32(*(*uint8)(unsafe.Add(a, uint32(v+Y1))))
	*(*uint8)(unsafe.Add(a, uint32(cP)+2)) = uint8(Y2)
	A = h
	goto c
fs:
	if cM != 8 {
		goto ll
	}
	if h == 0 {
		A = h
		goto c
	}
	if h != 1 {
		goto lm
	}
	cN = aD
ln:
	Yt = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	Yu = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yt))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(Yu)
	Yv = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+1)))
	Yw = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yv))))
	*(*uint8)(unsafe.Add(a, uint32(cN)+1)) = uint8(Yw)
	Yx = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+2)))
	Yy = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yx))))
	*(*uint8)(unsafe.Add(a, uint32(cN)+2)) = uint8(Yy)
	A = h
	goto c
ll:
	if h == 0 {
		A = h
		goto c
	}
	cc = fp + 6
	Bo = h
lo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bp = cc - 5
	X5 = int32(*(*uint8)(unsafe.Add(a, uint32(cc-4))))
	hR = 2
	X6 = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(X5)>>(uint(aC)%32))<<(uint(hR)%32))))
	X7 = int32(*(*uint8)(unsafe.Add(a, uint32(Bp))))
	fq = 1
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(X6+X7<<(uint(fq)%32)))))
	dM = 8
	X8 = Bq<<(uint(dM)%32) | int32(uint32(Bq)>>(uint(dM)%32))
	*(*uint16)(unsafe.Add(a, uint32(Bp))) = uint16(X8)
	Br = cc - 3
	X9 = int32(*(*uint8)(unsafe.Add(a, uint32(cc-hR))))
	Ya = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(X9)>>(uint(aC)%32))<<(uint(hR)%32))))
	Yb = int32(*(*uint8)(unsafe.Add(a, uint32(Br))))
	Bs = int32(*(*uint16)(unsafe.Add(a, uint32(Ya+Yb<<(uint(fq)%32)))))
	Yc = Bs<<(uint(dM)%32) | int32(uint32(Bs)>>(uint(dM)%32))
	*(*uint16)(unsafe.Add(a, uint32(Br))) = uint16(Yc)
	Bt = cc - fq
	Yd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	Ye = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Yd)>>(uint(aC)%32))<<(uint(hR)%32))))
	Yf = int32(*(*uint8)(unsafe.Add(a, uint32(Bt))))
	Bu = int32(*(*uint16)(unsafe.Add(a, uint32(Ye+Yf<<(uint(fq)%32)))))
	Yg = Bu<<(uint(dM)%32) | int32(uint32(Bu)>>(uint(dM)%32))
	*(*uint16)(unsafe.Add(a, uint32(Bt))) = uint16(Yg)
	m7 = Bo - fq
	if m7 != 0 {
		cc = cc + 6
		Bo = m7
		goto lo
	}
	A = m7
	goto c
lm:
	bF = aD
	Bv = h & -2
lp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yh = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	Yi = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yh))))
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(Yi)
	Bw = bF + 1
	Yj = int32(*(*uint8)(unsafe.Add(a, uint32(Bw))))
	Yk = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yj))))
	*(*uint8)(unsafe.Add(a, uint32(Bw))) = uint8(Yk)
	Bx = 2
	By = bF + Bx
	Yl = int32(*(*uint8)(unsafe.Add(a, uint32(By))))
	Ym = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yl))))
	*(*uint8)(unsafe.Add(a, uint32(By))) = uint8(Ym)
	Bz = bF + 3
	Yn = int32(*(*uint8)(unsafe.Add(a, uint32(Bz))))
	Yo = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yn))))
	*(*uint8)(unsafe.Add(a, uint32(Bz))) = uint8(Yo)
	BA = bF + 4
	Yp = int32(*(*uint8)(unsafe.Add(a, uint32(BA))))
	Yq = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yp))))
	*(*uint8)(unsafe.Add(a, uint32(BA))) = uint8(Yq)
	BB = bF + 5
	Yr = int32(*(*uint8)(unsafe.Add(a, uint32(BB))))
	Ys = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yr))))
	*(*uint8)(unsafe.Add(a, uint32(BB))) = uint8(Ys)
	BC = bF + 6
	BD = Bv - Bx
	if BD != 0 {
		bF = BC
		Bv = BD
		goto lp
	}
	if h&1 == 0 {
		A = h
		goto c
	}
	cN = BC
	goto ln
li:
	if h == 0 {
		A = h
		goto c
	}
	cd = fp + 6
	BE = h
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BF = cd - 5
	Yz = int32(*(*uint8)(unsafe.Add(a, uint32(cd-4))))
	hS = 2
	YA = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Yz)>>(uint(aC)%32))<<(uint(hS)%32))))
	YB = int32(*(*uint8)(unsafe.Add(a, uint32(BF))))
	fr = 1
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(YA+YB<<(uint(fr)%32)))))
	cO = 8
	YC = BG<<(uint(cO)%32) | int32(uint32(BG)>>(uint(cO)%32))
	*(*uint16)(unsafe.Add(a, uint32(BF))) = uint16(YC)
	BH = cd - 3
	YD = int32(*(*uint8)(unsafe.Add(a, uint32(cd-hS))))
	YE = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(YD)>>(uint(aC)%32))<<(uint(hS)%32))))
	YF = int32(*(*uint8)(unsafe.Add(a, uint32(BH))))
	BI = int32(*(*uint16)(unsafe.Add(a, uint32(YE+YF<<(uint(fr)%32)))))
	YG = BI<<(uint(cO)%32) | int32(uint32(BI)>>(uint(cO)%32))
	*(*uint16)(unsafe.Add(a, uint32(BH))) = uint16(YG)
	BJ = cd - fr
	YH = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	YI = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(YH)>>(uint(aC)%32))<<(uint(hS)%32))))
	YJ = int32(*(*uint8)(unsafe.Add(a, uint32(BJ))))
	BK = int32(*(*uint16)(unsafe.Add(a, uint32(YI+YJ<<(uint(fr)%32)))))
	YK = BK<<(uint(cO)%32) | int32(uint32(BK)>>(uint(cO)%32))
	*(*uint16)(unsafe.Add(a, uint32(BJ))) = uint16(YK)
	m8 = BE - fr
	if m8 != 0 {
		cd = cd + cO
		BE = m8
		goto lq
	}
	A = m8
	goto c
lj:
	bG = aD
	BL = h & -2
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YL = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	YM = int32(*(*uint8)(unsafe.Add(a, uint32(v+YL))))
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(YM)
	BM = bG + 1
	YN = int32(*(*uint8)(unsafe.Add(a, uint32(BM))))
	YO = int32(*(*uint8)(unsafe.Add(a, uint32(v+YN))))
	*(*uint8)(unsafe.Add(a, uint32(BM))) = uint8(YO)
	BN = 2
	BO = bG + BN
	YP = int32(*(*uint8)(unsafe.Add(a, uint32(BO))))
	YQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+YP))))
	*(*uint8)(unsafe.Add(a, uint32(BO))) = uint8(YQ)
	BP = bG + 4
	YR = int32(*(*uint8)(unsafe.Add(a, uint32(BP))))
	YS = int32(*(*uint8)(unsafe.Add(a, uint32(v+YR))))
	*(*uint8)(unsafe.Add(a, uint32(BP))) = uint8(YS)
	BQ = bG + 5
	YT = int32(*(*uint8)(unsafe.Add(a, uint32(BQ))))
	YU = int32(*(*uint8)(unsafe.Add(a, uint32(v+YT))))
	*(*uint8)(unsafe.Add(a, uint32(BQ))) = uint8(YU)
	BR = bG + 6
	YV = int32(*(*uint8)(unsafe.Add(a, uint32(BR))))
	YW = int32(*(*uint8)(unsafe.Add(a, uint32(v+YV))))
	*(*uint8)(unsafe.Add(a, uint32(BR))) = uint8(YW)
	BS = bG + 8
	BT = BL - BN
	if BT != 0 {
		bG = BS
		BL = BT
		goto lr
	}
	if h&1 == 0 {
		A = h
		goto c
	}
	cP = BS
	goto lk
le:
	if h == 0 {
		A = h
		goto c
	}
	if h != 1 {
		goto ls
	}
	hT = aD
lt:
	Zb = int32(*(*uint8)(unsafe.Add(a, uint32(hT)+1)))
	Zc = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Zb)>>(uint(aC)%32))<<2)))
	Zd = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	B0 = int32(*(*uint16)(unsafe.Add(a, uint32(Zc+Zd<<1))))
	B1 = 8
	Ze = B0<<(uint(B1)%32) | int32(uint32(B0)>>(uint(B1)%32))
	*(*uint16)(unsafe.Add(a, uint32(hT))) = uint16(Ze)
	A = h
	goto c
ls:
	cQ = fp + 5
	BU = h & -2
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BV = cQ - 4
	Y3 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ-3))))
	m9 = 2
	Y4 = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Y3)>>(uint(aC)%32))<<(uint(m9)%32))))
	Y5 = int32(*(*uint8)(unsafe.Add(a, uint32(BV))))
	na = 1
	BW = int32(*(*uint16)(unsafe.Add(a, uint32(Y4+Y5<<(uint(na)%32)))))
	fs = 8
	Y6 = BW<<(uint(fs)%32) | int32(uint32(BW)>>(uint(fs)%32))
	*(*uint16)(unsafe.Add(a, uint32(BV))) = uint16(Y6)
	Y7 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+na))))
	Y8 = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Y7)>>(uint(aC)%32))<<(uint(m9)%32))))
	Y9 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	BX = int32(*(*uint16)(unsafe.Add(a, uint32(Y8+Y9<<(uint(na)%32)))))
	Za = BX<<(uint(fs)%32) | int32(uint32(BX)>>(uint(fs)%32))
	*(*uint16)(unsafe.Add(a, uint32(cQ))) = uint16(Za)
	BY = cQ + fs
	BZ = BU - m9
	if BZ != 0 {
		cQ = BY
		BU = BZ
		goto lu
	}
	if h&1 == 0 {
		A = h
		goto c
	}
	hT = BY - 4
	goto lt
lf:
	cR = aD
	B4 = h & -4
lv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Zf = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	Zg = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zf))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(Zg)
	B5 = cR + 2
	Zh = int32(*(*uint8)(unsafe.Add(a, uint32(B5))))
	Zi = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zh))))
	*(*uint8)(unsafe.Add(a, uint32(B5))) = uint8(Zi)
	B6 = 4
	B7 = cR + B6
	Zj = int32(*(*uint8)(unsafe.Add(a, uint32(B7))))
	Zk = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zj))))
	*(*uint8)(unsafe.Add(a, uint32(B7))) = uint8(Zk)
	B8 = cR + 6
	Zl = int32(*(*uint8)(unsafe.Add(a, uint32(B8))))
	Zm = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zl))))
	*(*uint8)(unsafe.Add(a, uint32(B8))) = uint8(Zm)
	B9 = cR + 8
	Ca = B4 - B6
	if Ca != 0 {
		cR = B9
		B4 = Ca
		goto lv
	}
	if B3 == 0 {
		A = h
		goto c
	}
	Cb = B9
	goto lg
lb:
	if h == 0 {
		A = h
		goto c
	}
	h4 = aD
	CG = 0
lw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	CH = nd & 15
	ne = 4
	ZR = int32(*(*uint8)(unsafe.Add(a, uint32(v+CH<<(uint(ne)%32)+CH))))
	CI = 240
	ZS = int32(*(*uint8)(unsafe.Add(a, uint32(v+nd&CI+int32(uint32(nd)>>(uint(ne)%32))))))
	ZT = int32(uint32(ZR)>>(uint(ne)%32)) | ZS&CI
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(ZT)
	CJ = CG + 2
	if uint32(CJ) < uint32(h) {
		h4 = h4 + 1
		CG = CJ
		goto lw
	}
	A = h
	goto c
lc:
	if h == 0 {
		A = h
		goto c
	}
	Ct = 3
	Cu = h & Ct
	if uint32(Ct) <= uint32(h-1) {
		goto lx
	}
	CC = aD
ly:
	h3 = CC
	CD = Cu
lz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZP = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	ZQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZP))))
	*(*uint8)(unsafe.Add(a, uint32(h3))) = uint8(ZQ)
	CE = 1
	CF = CD - CE
	if CF != 0 {
		h3 = h3 + CE
		CD = CF
		goto lz
	}
	A = h
	goto c
ld:
	if h == 0 {
		A = h
		goto c
	}
	if h != 1 {
		goto lA
	}
	h2 = aD
lB:
	ZD = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+1)))
	ZE = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(ZD)>>(uint(aC)%32))<<2)))
	ZF = int32(*(*uint8)(unsafe.Add(a, uint32(h2))))
	Cr = int32(*(*uint16)(unsafe.Add(a, uint32(ZE+ZF<<1))))
	Cs = 8
	ZG = Cr<<(uint(Cs)%32) | int32(uint32(Cr)>>(uint(Cs)%32))
	*(*uint16)(unsafe.Add(a, uint32(h2))) = uint16(ZG)
	A = h
	goto c
k8:
	Cj = cM
	goto la
lA:
	dO = fp + 2
	Ck = h & -2
lC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = 1
	Cl = dO - hZ
	Zv = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	h0 = 2
	Zw = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Zv)>>(uint(aC)%32))<<(uint(h0)%32))))
	Zx = int32(*(*uint8)(unsafe.Add(a, uint32(Cl))))
	Cm = int32(*(*uint16)(unsafe.Add(a, uint32(Zw+Zx<<(uint(hZ)%32)))))
	h1 = 8
	Zy = Cm<<(uint(h1)%32) | int32(uint32(Cm)>>(uint(h1)%32))
	*(*uint16)(unsafe.Add(a, uint32(Cl))) = uint16(Zy)
	Cn = dO + hZ
	Zz = int32(*(*uint8)(unsafe.Add(a, uint32(dO+h0))))
	ZA = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Zz)>>(uint(aC)%32))<<(uint(h0)%32))))
	ZB = int32(*(*uint8)(unsafe.Add(a, uint32(Cn))))
	Co = int32(*(*uint16)(unsafe.Add(a, uint32(ZA+ZB<<(uint(hZ)%32)))))
	ZC = Co<<(uint(h1)%32) | int32(uint32(Co)>>(uint(h1)%32))
	*(*uint16)(unsafe.Add(a, uint32(Cn))) = uint16(ZC)
	Cp = dO + 4
	Cq = Ck - h0
	if Cq != 0 {
		dO = Cp
		Ck = Cq
		goto lC
	}
	if h&1 == 0 {
		A = h
		goto c
	}
	h2 = Cp - 1
	goto lB
lx:
	cT = aD
	Cv = h & -4
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZH = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	ZI = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZH))))
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(ZI)
	Cw = cT + 1
	ZJ = int32(*(*uint8)(unsafe.Add(a, uint32(Cw))))
	ZK = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZJ))))
	*(*uint8)(unsafe.Add(a, uint32(Cw))) = uint8(ZK)
	Cx = cT + 2
	ZL = int32(*(*uint8)(unsafe.Add(a, uint32(Cx))))
	ZM = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZL))))
	*(*uint8)(unsafe.Add(a, uint32(Cx))) = uint8(ZM)
	Cy = cT + 3
	ZN = int32(*(*uint8)(unsafe.Add(a, uint32(Cy))))
	ZO = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZN))))
	*(*uint8)(unsafe.Add(a, uint32(Cy))) = uint8(ZO)
	Cz = 4
	CA = cT + Cz
	CB = Cv - Cz
	if CB != 0 {
		cT = CA
		Cv = CB
		goto lD
	}
	if Cu == 0 {
		A = h
		goto c
	}
	CC = CA
	goto ly
fv:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+396))
	CL = bH + 1
	ng = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dP = CL + ng
	ZV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	switch ZV - 2 {
	case 0:
		goto lE
	default:
	case 2:
		goto lF
	}
am:
	aaf = *(*int32)(unsafe.Add(a, uint32(d)+224))
	nj = aaf
	goto a2
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h8 - CL
	goto am
lF:
	Z2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch Z2 - 8 {
	case 0:
		goto lG
	default:
		goto am
	case 8:
		goto lH
	}
lE:
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch CM - 8 {
	case 0:
		goto lI
	default:
		goto am
	case 8:
		goto lJ
	}
R:
	ZZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(ZZ)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(CM)
	Z0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z0 != 4 {
		h8 = fu
		goto Q
	}
	Z1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Z1)
	h8 = fu
	goto Q
lJ:
	CR = bH + 3
	CS = bH + 5
	if uint32(dP) <= uint32(CS) {
		fu = CR
		goto R
	}
	h5 = CS
	h6 = CR
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZX = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	*(*uint8)(unsafe.Add(a, uint32(h6))) = uint8(ZX)
	CT = 1
	ZY = int32(*(*uint8)(unsafe.Add(a, uint32(h5+CT))))
	*(*uint8)(unsafe.Add(a, uint32(h6+CT))) = uint8(ZY)
	CU = h6 + 2
	CV = h5 + 4
	if uint32(CV) < uint32(dP) {
		h5 = CV
		h6 = CU
		goto lK
	}
	fu = CU
	goto R
lI:
	CN = bH + 2
	CO = bH + 3
	if uint32(dP) <= uint32(CO) {
		fu = CN
		goto R
	}
	nh = CO
	ni = CN
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZW = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(ZW)
	CP = ni + 1
	CQ = nh + 2
	if uint32(CQ) < uint32(dP) {
		nh = CQ
		ni = CP
		goto lL
	}
	fu = CP
	goto R
S:
	aac = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aac)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(h7)
	aad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aad != 6 {
		h8 = fx
		goto Q
	}
	aae = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aae)
	h8 = fx
	goto Q
lH:
	C2 = bH + 7
	C3 = 48
	if uint32(ng) <= 8 {
		fx = C2
		h7 = C3
		goto S
	}
	ce = bH + 9
	cf = C2
lM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z6 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(Z6)
	C4 = 1
	Z7 = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C4))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C4))) = uint8(Z7)
	C5 = 2
	Z8 = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C5))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C5))) = uint8(Z8)
	C6 = 3
	Z9 = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C6))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C6))) = uint8(Z9)
	C7 = 4
	aaa = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C7))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C7))) = uint8(aaa)
	C8 = 5
	aab = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C8))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C8))) = uint8(aab)
	C9 = cf + 6
	Da = ce + 8
	if uint32(Da) < uint32(dP) {
		ce = Da
		cf = C9
		goto lM
	}
	fx = C9
	h7 = C3
	goto S
lG:
	MZ = 4
	CW = bH + MZ
	CX = 24
	if uint32(ng) <= uint32(MZ) {
		fx = CW
		h7 = CX
		goto S
	}
	fv = bH + 5
	fw = CW
lN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z3 = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(Z3)
	CY = 1
	Z4 = int32(*(*uint8)(unsafe.Add(a, uint32(fv+CY))))
	*(*uint8)(unsafe.Add(a, uint32(fw+CY))) = uint8(Z4)
	CZ = 2
	Z5 = int32(*(*uint8)(unsafe.Add(a, uint32(fv+CZ))))
	*(*uint8)(unsafe.Add(a, uint32(fw+CZ))) = uint8(Z5)
	C0 = fw + 3
	C1 = fv + 4
	if uint32(C1) < uint32(dP) {
		fv = C1
		fw = C0
		goto lN
	}
	fx = C0
	h7 = CX
	goto S
fx:
	ib = *(*int32)(unsafe.Add(a, uint32(d)+560))
	if ib == 0 {
		goto a3
	}
	if ad == 0 {
		bI = ad
		goto u
	}
	nk = *(*int32)(unsafe.Add(a, uint32(d)+524))
	if h9&2 != 0 {
		goto lO
	}
	fy = 4
lP:
	Dt = Db + fy
	ic = Dt - 2
	if ad&1 != 0 {
		goto lQ
	}
	Dw = ic
	Dx = ad
lR:
	if ad == 1 {
		bI = ad
		goto u
	}
	fz = Dw
	Dy = Dx
lS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = 1
	aaw = int32(*(*uint8)(unsafe.Add(a, uint32(fz+id))))
	nm = 2
	aax = *(*int32)(unsafe.Add(a, uint32(ib+int32(uint32(aaw)>>(uint(nk)%32))<<(uint(nm)%32))))
	aay = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	Dz = int32(*(*uint16)(unsafe.Add(a, uint32(aax+aay<<(uint(id)%32)))))
	ie = 8
	aaz = Dz<<(uint(ie)%32) | int32(uint32(Dz)>>(uint(ie)%32))
	*(*uint16)(unsafe.Add(a, uint32(fz))) = uint16(aaz)
	ig = fz + fy
	aaA = int32(*(*uint8)(unsafe.Add(a, uint32(ig+id))))
	aaB = *(*int32)(unsafe.Add(a, uint32(ib+int32(uint32(aaA)>>(uint(nk)%32))<<(uint(nm)%32))))
	aaC = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(aaB+aaC<<(uint(id)%32)))))
	aaD = nn<<(uint(ie)%32) | int32(uint32(nn)>>(uint(ie)%32))
	*(*uint16)(unsafe.Add(a, uint32(ig))) = uint16(aaD)
	DA = Dy - nm
	if DA != 0 {
		fz = ig + fy
		Dy = DA
		goto lS
	}
	bI = nn
	goto u
fw:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if dQ == 0 {
		goto a3
	}
	if ad == 0 {
		bI = ad
		goto u
	}
	cU = h9 & 2
	Dc = Db + cU + 1
	Dd = ad & 3
	if Dd == 0 {
		goto lT
	}
	ia = Dc
	De = Dd
lU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aai = int32(*(*uint8)(unsafe.Add(a, uint32(ia))))
	aaj = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aai))))
	*(*uint8)(unsafe.Add(a, uint32(ia))) = uint8(aaj)
	Df = ia + cU + 2
	Dg = De - 1
	if Dg != 0 {
		ia = Df
		De = Dg
		goto lU
	}
	Dh = Df
	Di = ad & -4
lV:
	if uint32(ad) < 4 {
		bI = ad
		goto u
	}
	Dj = 2
	Dk = cU + Dj
	Dl = 1
	Dm = int32(uint32(h9)>>(uint(Dl)%32)) & Dl
	Dn = 6
	cV = Dh
	Do = Di
lW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aak = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	aal = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aak))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(aal)
	Dp = cV + Dk
	aam = int32(*(*uint8)(unsafe.Add(a, uint32(Dp))))
	aan = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aam))))
	*(*uint8)(unsafe.Add(a, uint32(Dp))) = uint8(aan)
	Dq = cV + (Dm<<(uint(Dj)%32) + 4)
	aao = int32(*(*uint8)(unsafe.Add(a, uint32(Dq))))
	aap = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aao))))
	*(*uint8)(unsafe.Add(a, uint32(Dq))) = uint8(aap)
	Dr = cV + (Dm*Dn + Dn)
	aaq = int32(*(*uint8)(unsafe.Add(a, uint32(Dr))))
	aar = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aaq))))
	*(*uint8)(unsafe.Add(a, uint32(Dr))) = uint8(aar)
	Ds = Do - 4
	if Ds != 0 {
		cV = cV + cU + cU + cU + cU + 8
		Do = Ds
		goto lW
	}
	bI = Dk
	goto u
lT:
	Dh = Dc
	Di = ad
	goto lV
lO:
	fy = 8
	goto lP
lQ:
	nl = 1
	Du = Dt - nl
	aas = int32(*(*uint8)(unsafe.Add(a, uint32(Du))))
	aat = *(*int32)(unsafe.Add(a, uint32(ib+int32(uint32(aas)>>(uint(nk)%32))<<2)))
	aau = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	Dv = int32(*(*uint16)(unsafe.Add(a, uint32(aat+aau<<(uint(nl)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(Du))) = uint8(Dv)
	aav = int32(uint32(Dv) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ic))) = uint8(aav)
	Dw = ic + fy
	Dx = ad - nl
	goto lR
fy:
	aaG = *(*int32)(unsafe.Add(a, uint32(d)+396))
	no = aaG + 1
	ii = no
	np = no
lX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DC = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	DD = 1
	aaH = int32(*(*uint8)(unsafe.Add(a, uint32(ii+DD))))
	aaI = DC + int32(uint32((aaH-DC)*65535+8388480)>>24)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(aaI)
	DE = ii + 2
	if uint32(DE) < uint32(no+DB) {
		ii = DE
		np = np + DD
		goto lX
	}
	aaJ = *(*int32)(unsafe.Add(a, uint32(d)+224))
	DF = aaJ
	goto fz
fA:
	aaO = *(*int32)(unsafe.Add(a, uint32(d)+396))
	nq = aaO + 1
	nr = nq
	ns = nq
lY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaP = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(aaP)
	DI = nr + 2
	if uint32(DI) < uint32(nq+DH) {
		nr = DI
		ns = ns + 1
		goto lY
	}
	aaQ = *(*int32)(unsafe.Add(a, uint32(d)+224))
	DJ = aaQ
	goto fB
bw:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(D8)>>3) * aE
	goto v
bx:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(D7)>>3) * aE
	goto v
lZ:
	abk = 2049
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(abk)
	abl = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(abl)
	D7 = 8
	goto bx
l0:
	abi = 2049
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(abi)
	abj = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(abj)
	D8 = 8
	goto bw
fC:
	if aE == 0 {
		goto l0
	}
	fA = dS
	nv = dS
	DM = aE
l1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaW = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	nw = 1
	aaX = int32(*(*uint8)(unsafe.Add(a, uint32(fA+nw))))
	DN = 2
	aaY = int32(*(*uint8)(unsafe.Add(a, uint32(fA+DN))))
	DO = 3
	aaZ = int32(*(*uint8)(unsafe.Add(a, uint32(ij+aaW<<7&31744+aaX<<(uint(DN)%32)&992+int32(uint32(aaY)>>(uint(DO)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(nv))) = uint8(aaZ)
	DP = DM - nw
	if DP != 0 {
		fA = fA + DO
		nv = nv + nw
		DM = DP
		goto l1
	}
	aa0 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aa0)
	aa1 = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aa1)
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(ik)
	if 8 <= uint32(ik) {
		D8 = ik
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(ik*aE+7) >> 3)
	goto v
fD:
	if aE == 0 {
		goto lZ
	}
	fB = dS
	nx = dS
	DR = aE
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa2 = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	ny = 1
	aa3 = int32(*(*uint8)(unsafe.Add(a, uint32(fB+ny))))
	DS = 2
	aa4 = int32(*(*uint8)(unsafe.Add(a, uint32(fB+DS))))
	aa5 = int32(*(*uint8)(unsafe.Add(a, uint32(ij+aa2<<7&31744+aa3<<(uint(DS)%32)&992+int32(uint32(aa4)>>3)))))
	*(*uint8)(unsafe.Add(a, uint32(nx))) = uint8(aa5)
	DT = DR - ny
	if DT != 0 {
		fB = fB + 4
		nx = nx + ny
		DR = DT
		goto l2
	}
	aa6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aa6)
	aa7 = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aa7)
	il = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(il)
	if 8 <= uint32(il) {
		D7 = il
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(il*aE+7) >> 3)
	goto v
fE:
	cW = dS
	DW = aE & -4
l3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	aa9 = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aa8))))
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(aa9)
	DX = cW + 1
	aba = int32(*(*uint8)(unsafe.Add(a, uint32(DX))))
	abb = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aba))))
	*(*uint8)(unsafe.Add(a, uint32(DX))) = uint8(abb)
	DY = cW + 2
	abc = int32(*(*uint8)(unsafe.Add(a, uint32(DY))))
	abd = int32(*(*uint8)(unsafe.Add(a, uint32(dT+abc))))
	*(*uint8)(unsafe.Add(a, uint32(DY))) = uint8(abd)
	DZ = cW + 3
	abe = int32(*(*uint8)(unsafe.Add(a, uint32(DZ))))
	abf = int32(*(*uint8)(unsafe.Add(a, uint32(dT+abe))))
	*(*uint8)(unsafe.Add(a, uint32(DZ))) = uint8(abf)
	D0 = 4
	D1 = cW + D0
	D2 = DW - D0
	if D2 != 0 {
		cW = D1
		DW = D2
		goto l3
	}
	if DV == 0 {
		goto v
	}
	D3 = D1
	goto fF
fH:
	D9 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	io = D9 + in
	nz = D9 + 1 + in + in
l4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = nz - 2
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(io))))
	*(*uint8)(unsafe.Add(a, uint32(nA))) = uint8(Ea)
	Eb = 1
	*(*uint8)(unsafe.Add(a, uint32(nz-Eb))) = uint8(Ea)
	if uint32(io) < uint32(nA) {
		io = io - Eb
		nz = nA
		goto l4
	}
	abo = *(*int32)(unsafe.Add(a, uint32(d)+224))
	abp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ec = abo
	Ed = abp << 1
	goto fI
fK:
	if nB == 8 {
		goto l5
	}
	if P == 0 {
		goto k
	}
	EK = P << 2
	EL = ip + EK - 1
	dX = EL
	bp = EL + EK
	EM = P
l6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abK = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(abK)
	nM = 1
	abL = int32(*(*uint8)(unsafe.Add(a, uint32(dX-nM))))
	*(*uint8)(unsafe.Add(a, uint32(bp-nM))) = uint8(abL)
	EN = 2
	nN = dX - EN
	abM = int32(*(*uint8)(unsafe.Add(a, uint32(nN))))
	*(*uint8)(unsafe.Add(a, uint32(bp-EN))) = uint8(abM)
	EO = 3
	nO = dX - EO
	abN = int32(*(*uint8)(unsafe.Add(a, uint32(nO))))
	*(*uint8)(unsafe.Add(a, uint32(bp-EO))) = uint8(abN)
	EP = 4
	abO = int32(*(*uint8)(unsafe.Add(a, uint32(nN))))
	*(*uint8)(unsafe.Add(a, uint32(bp-EP))) = uint8(abO)
	abP = int32(*(*uint8)(unsafe.Add(a, uint32(nO))))
	*(*uint8)(unsafe.Add(a, uint32(bp-5))) = uint8(abP)
	abQ = int32(*(*uint8)(unsafe.Add(a, uint32(nN))))
	*(*uint8)(unsafe.Add(a, uint32(bp-6))) = uint8(abQ)
	abR = int32(*(*uint8)(unsafe.Add(a, uint32(nO))))
	*(*uint8)(unsafe.Add(a, uint32(bp-7))) = uint8(abR)
	EQ = EM - nM
	if EQ != 0 {
		dX = dX - EP
		bp = bp - 8
		EM = EQ
		goto l6
	}
	goto k
fJ:
	if nB == 8 {
		goto l7
	}
	if P == 0 {
		goto k
	}
	Ep = 1
	Eq = ip + P<<(uint(Ep)%32) - Ep
	dV = Eq
	ch = Eq + P<<2
	Er = P
l8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aby = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(aby)
	nG = 1
	nH = dV - nG
	abz = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(ch-nG))) = uint8(abz)
	Es = 2
	abA = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	*(*uint8)(unsafe.Add(a, uint32(ch-Es))) = uint8(abA)
	abB = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(ch-3))) = uint8(abB)
	abC = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	*(*uint8)(unsafe.Add(a, uint32(ch-4))) = uint8(abC)
	abD = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(ch-5))) = uint8(abD)
	Et = Er - nG
	if Et != 0 {
		dV = dV - Es
		ch = ch - 6
		Er = Et
		goto l8
	}
	goto k
l7:
	if P == 0 {
		goto k
	}
	nC = 1
	nD = ip + P - nC
	Ef = nD + P<<(uint(nC)%32)
	if P != nC {
		goto l9
	}
	nF = nD
	iq = Ef
ma:
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	*(*uint8)(unsafe.Add(a, uint32(iq-1))) = uint8(Eo)
	*(*uint8)(unsafe.Add(a, uint32(iq))) = uint8(Eo)
	abx = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	*(*uint8)(unsafe.Add(a, uint32(iq-2))) = uint8(abx)
	goto k
l9:
	fD = nD
	cg = Ef
	Eg = P & -2
mb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eh = 1
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	*(*uint8)(unsafe.Add(a, uint32(cg-Eh))) = uint8(Ei)
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(Ei)
	nE = 2
	abv = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	*(*uint8)(unsafe.Add(a, uint32(cg-nE))) = uint8(abv)
	Ej = fD - Eh
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(Ej))))
	*(*uint8)(unsafe.Add(a, uint32(cg-4))) = uint8(Ek)
	*(*uint8)(unsafe.Add(a, uint32(cg-3))) = uint8(Ek)
	abw = int32(*(*uint8)(unsafe.Add(a, uint32(Ej))))
	*(*uint8)(unsafe.Add(a, uint32(cg-5))) = uint8(abw)
	El = cg - 6
	Em = fD - nE
	En = Eg - nE
	if En != 0 {
		fD = Em
		cg = El
		Eg = En
		goto mb
	}
	if P&1 == 0 {
		goto k
	}
	nF = Em
	iq = El
	goto ma
l5:
	if P == 0 {
		goto k
	}
	nI = 1
	Eu = P << (uint(nI) % 32)
	nJ = ip + Eu - nI
	Ev = nJ + Eu
	if P != nI {
		goto mc
	}
	nL = nJ
	fE = Ev
md:
	abI = int32(*(*uint8)(unsafe.Add(a, uint32(nL))))
	*(*uint8)(unsafe.Add(a, uint32(fE))) = uint8(abI)
	EH = 1
	EI = nL - EH
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(EI))))
	*(*uint8)(unsafe.Add(a, uint32(fE-2))) = uint8(EJ)
	*(*uint8)(unsafe.Add(a, uint32(fE-EH))) = uint8(EJ)
	abJ = int32(*(*uint8)(unsafe.Add(a, uint32(EI))))
	*(*uint8)(unsafe.Add(a, uint32(fE-3))) = uint8(abJ)
	goto k
mc:
	dW = nJ
	bo = Ev
	Ew = P & -2
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abE = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(abE)
	nK = 2
	Ex = 1
	Ey = dW - Ex
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(Ey))))
	*(*uint8)(unsafe.Add(a, uint32(bo-nK))) = uint8(Ez)
	*(*uint8)(unsafe.Add(a, uint32(bo-Ex))) = uint8(Ez)
	EA = 3
	abF = int32(*(*uint8)(unsafe.Add(a, uint32(Ey))))
	*(*uint8)(unsafe.Add(a, uint32(bo-EA))) = uint8(abF)
	EB = 4
	abG = int32(*(*uint8)(unsafe.Add(a, uint32(dW-nK))))
	*(*uint8)(unsafe.Add(a, uint32(bo-EB))) = uint8(abG)
	EC = dW - EA
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(EC))))
	*(*uint8)(unsafe.Add(a, uint32(bo-6))) = uint8(ED)
	*(*uint8)(unsafe.Add(a, uint32(bo-5))) = uint8(ED)
	abH = int32(*(*uint8)(unsafe.Add(a, uint32(EC))))
	*(*uint8)(unsafe.Add(a, uint32(bo-7))) = uint8(abH)
	EE = bo - 8
	EF = dW - EB
	EG = Ew - nK
	if EG != 0 {
		dW = EF
		bo = EE
		Ew = EG
		goto me
	}
	if P&1 == 0 {
		goto k
	}
	nL = EF
	fE = EE
	goto md
fL:
	EU = int32(uint32(nP)>>3) * P
	goto fM
fN:
	abX = *(*int32)(unsafe.Add(a, uint32(d)+396))
	dY = abX + 1
	abY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch abY {
	case 0:
		goto mf
	default:
	case 4:
		goto mg
	}
o:
	acE = *(*int32)(unsafe.Add(a, uint32(d)+224))
	FD = acE
	goto fO
mg:
	ab9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch ab9 - 8 {
	case 0:
		goto mh
	default:
		goto o
	case 8:
		goto mi
	}
mf:
	is = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if is == 0 {
		goto o
	}
	EV = is & 3
	if 4 <= uint32(is) {
		goto mj
	}
	E3 = dY
mk:
	E4 = EV
	iu = E3
ml:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab7 = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	ab8 = ab7 ^ -1
	*(*uint8)(unsafe.Add(a, uint32(iu))) = uint8(ab8)
	E5 = 1
	E6 = E4 - E5
	if E6 != 0 {
		E4 = E6
		iu = iu + E5
		goto ml
	}
	goto o
mj:
	cX = dY
	EW = is & -4
mm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abZ = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	it = -1
	ab0 = abZ ^ it
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(ab0)
	EX = cX + 1
	ab1 = int32(*(*uint8)(unsafe.Add(a, uint32(EX))))
	ab2 = ab1 ^ it
	*(*uint8)(unsafe.Add(a, uint32(EX))) = uint8(ab2)
	EY = cX + 2
	ab3 = int32(*(*uint8)(unsafe.Add(a, uint32(EY))))
	ab4 = ab3 ^ it
	*(*uint8)(unsafe.Add(a, uint32(EY))) = uint8(ab4)
	EZ = cX + 3
	ab5 = int32(*(*uint8)(unsafe.Add(a, uint32(EZ))))
	ab6 = ab5 ^ it
	*(*uint8)(unsafe.Add(a, uint32(EZ))) = uint8(ab6)
	E0 = 4
	E1 = cX + E0
	E2 = EW - E0
	if E2 != 0 {
		cX = E1
		EW = E2
		goto mm
	}
	if EV == 0 {
		goto o
	}
	E3 = E1
	goto mk
mi:
	nS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if nS == 0 {
		goto o
	}
	Fj = 1
	Fk = int32(uint32(nS-Fj)>>2) + Fj
	Fl = Fk & 3
	if 13 <= uint32(nS) {
		goto mn
	}
	Fx = dY
mo:
	Fy = Fl
	fF = Fx
mp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acA = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	Fz = -1
	acB = acA ^ Fz
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(acB)
	FA = 1
	FB = fF + FA
	acC = int32(*(*uint8)(unsafe.Add(a, uint32(FB))))
	acD = acC ^ Fz
	*(*uint8)(unsafe.Add(a, uint32(FB))) = uint8(acD)
	FC = Fy - FA
	if FC != 0 {
		Fy = FC
		fF = fF + 4
		goto mp
	}
	goto o
mh:
	nQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if nQ == 0 {
		goto o
	}
	nR = 1
	E7 = int32(uint32(nQ-nR)>>(uint(nR)%32)) + nR
	E8 = E7 & 3
	if 7 <= uint32(nQ) {
		goto mq
	}
	Fg = dY
mr:
	Fh = E8
	iw = Fg
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aci = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	acj = aci ^ -1
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(acj)
	Fi = Fh - 1
	if Fi != 0 {
		Fh = Fi
		iw = iw + 2
		goto ms
	}
	goto o
mq:
	cY = dY
	E9 = E7 & -4
mt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aca = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	iv = -1
	acb = aca ^ iv
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(acb)
	Fa = cY + 2
	acc = int32(*(*uint8)(unsafe.Add(a, uint32(Fa))))
	acd = acc ^ iv
	*(*uint8)(unsafe.Add(a, uint32(Fa))) = uint8(acd)
	Fb = 4
	Fc = cY + Fb
	ace = int32(*(*uint8)(unsafe.Add(a, uint32(Fc))))
	acf = ace ^ iv
	*(*uint8)(unsafe.Add(a, uint32(Fc))) = uint8(acf)
	Fd = cY + 6
	acg = int32(*(*uint8)(unsafe.Add(a, uint32(Fd))))
	ach = acg ^ iv
	*(*uint8)(unsafe.Add(a, uint32(Fd))) = uint8(ach)
	Fe = cY + 8
	Ff = E9 - Fb
	if Ff != 0 {
		cY = Fe
		E9 = Ff
		goto mt
	}
	if E8 == 0 {
		goto o
	}
	Fg = Fe
	goto mr
mn:
	aO = dY
	Fm = Fk & 2147483644
mu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ack = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	ci = -1
	acl = ack ^ ci
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(acl)
	Fn = aO + 1
	acm = int32(*(*uint8)(unsafe.Add(a, uint32(Fn))))
	acn = acm ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fn))) = uint8(acn)
	Fo = 4
	Fp = aO + Fo
	aco = int32(*(*uint8)(unsafe.Add(a, uint32(Fp))))
	acp = aco ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fp))) = uint8(acp)
	Fq = aO + 5
	acq = int32(*(*uint8)(unsafe.Add(a, uint32(Fq))))
	acr = acq ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fq))) = uint8(acr)
	Fr = aO + 8
	acs = int32(*(*uint8)(unsafe.Add(a, uint32(Fr))))
	act = acs ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fr))) = uint8(act)
	Fs = aO + 9
	acu = int32(*(*uint8)(unsafe.Add(a, uint32(Fs))))
	acv = acu ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fs))) = uint8(acv)
	Ft = aO + 12
	acw = int32(*(*uint8)(unsafe.Add(a, uint32(Ft))))
	acx = acw ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Ft))) = uint8(acx)
	Fu = aO + 13
	acy = int32(*(*uint8)(unsafe.Add(a, uint32(Fu))))
	acz = acy ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fu))) = uint8(acz)
	Fv = aO + 16
	Fw = Fm - Fo
	if Fw != 0 {
		aO = Fv
		Fm = Fw
		goto mu
	}
	if Fl == 0 {
		goto o
	}
	Fx = Fv
	goto mo
fP:
	ac6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ac6 == 8 {
		goto mv
	}
	if Y == 0 {
		goto f
	}
	adi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ge = ix + adi
	if Y != 1 {
		goto mw
	}
	nU = Ge
mx:
	Gn = nU - 1
	adr = int32(*(*uint8)(unsafe.Add(a, uint32(Gn))))
	Go = -1
	ads = adr ^ Go
	*(*uint8)(unsafe.Add(a, uint32(Gn))) = uint8(ads)
	Gp = nU - 2
	adt = int32(*(*uint8)(unsafe.Add(a, uint32(Gp))))
	adu = adt ^ Go
	*(*uint8)(unsafe.Add(a, uint32(Gp))) = uint8(adu)
	goto f
fQ:
	acH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if acH == 8 {
		goto my
	}
	if Y == 0 {
		goto f
	}
	acT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	FQ = ix + acT
	if Y != 1 {
		goto mz
	}
	nT = FQ
mA:
	FZ = nT - 1
	ac2 = int32(*(*uint8)(unsafe.Add(a, uint32(FZ))))
	F0 = -1
	ac3 = ac2 ^ F0
	*(*uint8)(unsafe.Add(a, uint32(FZ))) = uint8(ac3)
	F1 = nT - 2
	ac4 = int32(*(*uint8)(unsafe.Add(a, uint32(F1))))
	ac5 = ac4 ^ F0
	*(*uint8)(unsafe.Add(a, uint32(F1))) = uint8(ac5)
	goto f
my:
	if Y == 0 {
		goto f
	}
	FE = Y & 3
	acI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	FF = ix + acI
	if 4 <= uint32(Y) {
		goto mB
	}
	FN = FF
mC:
	iz = FN - 1
	FO = FE
mD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acR = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	acS = acR ^ -1
	*(*uint8)(unsafe.Add(a, uint32(iz))) = uint8(acS)
	FP = FO - 1
	if FP != 0 {
		iz = iz - 4
		FO = FP
		goto mD
	}
	goto f
mB:
	dZ = FF
	FG = Y & -4
mE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FH = dZ - 1
	acJ = int32(*(*uint8)(unsafe.Add(a, uint32(FH))))
	iy = -1
	acK = acJ ^ iy
	*(*uint8)(unsafe.Add(a, uint32(FH))) = uint8(acK)
	FI = dZ - 5
	acL = int32(*(*uint8)(unsafe.Add(a, uint32(FI))))
	acM = acL ^ iy
	*(*uint8)(unsafe.Add(a, uint32(FI))) = uint8(acM)
	FJ = dZ - 9
	acN = int32(*(*uint8)(unsafe.Add(a, uint32(FJ))))
	acO = acN ^ iy
	*(*uint8)(unsafe.Add(a, uint32(FJ))) = uint8(acO)
	FK = dZ - 13
	acP = int32(*(*uint8)(unsafe.Add(a, uint32(FK))))
	acQ = acP ^ iy
	*(*uint8)(unsafe.Add(a, uint32(FK))) = uint8(acQ)
	FL = dZ - 16
	FM = FG - 4
	if FM != 0 {
		dZ = FL
		FG = FM
		goto mE
	}
	if FE == 0 {
		goto f
	}
	FN = FL
	goto mC
mz:
	d0 = FQ
	FR = Y & -2
mF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FS = d0 - 1
	acU = int32(*(*uint8)(unsafe.Add(a, uint32(FS))))
	iA = -1
	acV = acU ^ iA
	*(*uint8)(unsafe.Add(a, uint32(FS))) = uint8(acV)
	FT = 2
	FU = d0 - FT
	acW = int32(*(*uint8)(unsafe.Add(a, uint32(FU))))
	acX = acW ^ iA
	*(*uint8)(unsafe.Add(a, uint32(FU))) = uint8(acX)
	FV = d0 - 9
	acY = int32(*(*uint8)(unsafe.Add(a, uint32(FV))))
	acZ = acY ^ iA
	*(*uint8)(unsafe.Add(a, uint32(FV))) = uint8(acZ)
	FW = d0 - 10
	ac0 = int32(*(*uint8)(unsafe.Add(a, uint32(FW))))
	ac1 = ac0 ^ iA
	*(*uint8)(unsafe.Add(a, uint32(FW))) = uint8(ac1)
	FX = d0 - 16
	FY = FR - FT
	if FY != 0 {
		d0 = FX
		FR = FY
		goto mF
	}
	if Y&1 == 0 {
		goto f
	}
	nT = FX
	goto mA
mv:
	if Y == 0 {
		goto f
	}
	F2 = Y & 3
	ac7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F3 = ix + ac7
	if 4 <= uint32(Y) {
		goto mG
	}
	Gb = F3
mH:
	iC = Gb - 1
	Gc = F2
mI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adg = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	adh = adg ^ -1
	*(*uint8)(unsafe.Add(a, uint32(iC))) = uint8(adh)
	Gd = Gc - 1
	if Gd != 0 {
		iC = iC - 2
		Gc = Gd
		goto mI
	}
	goto f
mG:
	d1 = F3
	F4 = Y & -4
mJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F5 = d1 - 1
	ac8 = int32(*(*uint8)(unsafe.Add(a, uint32(F5))))
	iB = -1
	ac9 = ac8 ^ iB
	*(*uint8)(unsafe.Add(a, uint32(F5))) = uint8(ac9)
	F6 = d1 - 3
	ada = int32(*(*uint8)(unsafe.Add(a, uint32(F6))))
	adb = ada ^ iB
	*(*uint8)(unsafe.Add(a, uint32(F6))) = uint8(adb)
	F7 = d1 - 5
	adc = int32(*(*uint8)(unsafe.Add(a, uint32(F7))))
	add = adc ^ iB
	*(*uint8)(unsafe.Add(a, uint32(F7))) = uint8(add)
	F8 = d1 - 7
	ade = int32(*(*uint8)(unsafe.Add(a, uint32(F8))))
	adf = ade ^ iB
	*(*uint8)(unsafe.Add(a, uint32(F8))) = uint8(adf)
	F9 = d1 - 8
	Ga = F4 - 4
	if Ga != 0 {
		d1 = F9
		F4 = Ga
		goto mJ
	}
	if F2 == 0 {
		goto f
	}
	Gb = F9
	goto mH
mw:
	d2 = Ge
	Gf = Y & -2
mK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gg = d2 - 1
	adj = int32(*(*uint8)(unsafe.Add(a, uint32(Gg))))
	iD = -1
	adk = adj ^ iD
	*(*uint8)(unsafe.Add(a, uint32(Gg))) = uint8(adk)
	Gh = 2
	Gi = d2 - Gh
	adl = int32(*(*uint8)(unsafe.Add(a, uint32(Gi))))
	adm = adl ^ iD
	*(*uint8)(unsafe.Add(a, uint32(Gi))) = uint8(adm)
	Gj = d2 - 5
	adn = int32(*(*uint8)(unsafe.Add(a, uint32(Gj))))
	ado = adn ^ iD
	*(*uint8)(unsafe.Add(a, uint32(Gj))) = uint8(ado)
	Gk = d2 - 6
	adp = int32(*(*uint8)(unsafe.Add(a, uint32(Gk))))
	adq = adp ^ iD
	*(*uint8)(unsafe.Add(a, uint32(Gk))) = uint8(adq)
	Gl = d2 - 8
	Gm = Gf - Gh
	if Gm != 0 {
		d2 = Gl
		Gf = Gm
		goto mK
	}
	if Y&1 == 0 {
		goto f
	}
	nU = Gl
	goto mx
fR:
	adv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+574)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bJ - adv
	adw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+575)))
	Gq = bJ - adw
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Gq
	adx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+573)))
	nX = 3
	Gr = ac | 12
	iE = Gq
	Gs = adx
	goto fS
fT:
	adA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+577)))
	*(*int32)(unsafe.Add(a, uint32(Gr))) = bJ - adA
	d3 = nX + 1
	goto fU
fV:
	iF = nY
	goto fW
fX:
	Gw = n1
	goto fY
fZ:
	n2 = 1
	goto f0
f1:
	Gz = iE
	goto f2
f3:
	n3 = 1
	goto f4
f5:
	GC = n4
	goto f6
f7:
	GD = 1
	goto f8
gc:
	GO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if GO == 0 {
		goto s
	}
	fG = cj
	n6 = 0
mL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GP = 1
	adI = int32(*(*uint8)(unsafe.Add(a, uint32(fG+GP))))
	adJ = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	n7 = 8
	adK = *(*int32)(unsafe.Add(a, uint32(ac+n6<<2)))
	GQ = int32(uint32(adI|adJ<<(uint(n7)%32)) >> (uint(adK) % 32))
	adL = GQ<<(uint(n7)%32) | int32(uint32(GQ)>>(uint(n7)%32))
	*(*uint16)(unsafe.Add(a, uint32(fG))) = uint16(adL)
	GR = n6 + GP
	if GR < d3 {
		goto mM
	}
	GS = 0
mN:
	GT = fG + 2
	if uint32(GT) < uint32(cj+GO) {
		fG = GT
		n6 = GS
		goto mL
	}
	goto s
gb:
	GK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if GK == 0 {
		goto s
	}
	iJ = cj
	n5 = 0
mO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adF = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	adG = *(*int32)(unsafe.Add(a, uint32(ac+n5<<2)))
	adH = int32(uint32(adF) >> (uint(adG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(iJ))) = uint8(adH)
	GL = n5 + 1
	if GL < d3 {
		goto mP
	}
	GM = 0
mQ:
	GN = iJ + 1
	if uint32(GN) < uint32(cj+GK) {
		iJ = GN
		n5 = GM
		goto mO
	}
	goto s
ga:
	GI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if GI == 0 {
		goto s
	}
	iI = cj
mR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adD = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	adE = int32(uint32(adD)>>(uint(iF)%32)) & (int32(base.Ui32(int32(15))>>(uint(iF)%32)) * 17)
	*(*uint8)(unsafe.Add(a, uint32(iI))) = uint8(adE)
	GJ = iI + 1
	if uint32(GJ) < uint32(cj+GI) {
		iI = GJ
		goto mR
	}
	goto s
f9:
	GF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if GF == 0 {
		goto s
	}
	iH = cj
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adB = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	GG = 1
	adC = int32(uint32(adB)>>(uint(GG)%32)) & 85
	*(*uint8)(unsafe.Add(a, uint32(iH))) = uint8(adC)
	GH = iH + GG
	if uint32(GH) < uint32(cj+GF) {
		iH = GH
		goto mS
	}
	goto s
mP:
	GM = GL
	goto mQ
mM:
	GS = GR
	goto mN
by:
	HA = 1
	ad7 = int32(*(*uint8)(unsafe.Add(a, uint32(Hz))))
	ad8 = int32(uint32(ad7)>>(uint(Hx)%32)) & HA
	*(*uint8)(unsafe.Add(a, uint32(Hy-HA))) = uint8(ad8)
	goto t
bz:
	ad5 = int32(*(*uint8)(unsafe.Add(a, uint32(Hw))))
	ad6 = int32(uint32(ad5)>>(uint(Hu)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(Hv-1))) = uint8(ad6)
	goto t
gf:
	if U == 0 {
		goto t
	}
	Hg = U << 2 & 4
	Hh = 1
	of = U - Hh
	Hi = d4 + int32(uint32(of)>>(uint(Hh)%32))
	if of != 0 {
		goto mT
	}
	Hr = Hi
	Hs = Hg
	Ht = d4 + U
mU:
	ad3 = int32(*(*uint8)(unsafe.Add(a, uint32(Hr))))
	ad4 = int32(uint32(ad3)>>(uint(Hs)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(Ht-1))) = uint8(ad4)
	goto t
ge:
	if U == 0 {
		goto t
	}
	G6 = 1
	oc = U - G6
	G7 = d4 + int32(uint32(oc)>>2)
	G8 = 6
	G9 = (U<<(uint(G6)%32) + G8 ^ -1) & G8
	if oc == 0 {
		goto mV
	}
	fJ = G9
	iN = oc + iK
	od = G7
	Ha = U & -2
mW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adT = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	adU = int32(uint32(adT)>>(uint(fJ)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(iN+1))) = uint8(adU)
	adV = base.B2i32(fJ == 6)
	Hb = od - adV
	adW = int32(*(*uint8)(unsafe.Add(a, uint32(Hb))))
	if fJ == 6 {
		goto mX
	}
	fK = fJ + 2
mY:
	adX = int32(uint32(adW)>>(uint(fK)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(iN))) = uint8(adX)
	adY = base.B2i32(fK == 6)
	if fK == 6 {
		goto mZ
	}
	oe = fK + 2
m0:
	Hc = Hb - adY
	Hd = 2
	He = iN - Hd
	Hf = Ha - Hd
	if Hf != 0 {
		fJ = oe
		iN = He
		od = Hc
		Ha = Hf
		goto mW
	}
	if U&1 == 0 {
		goto t
	}
	Hu = oe
	Hv = He + 2
	Hw = Hc
	goto bz
gd:
	if U == 0 {
		goto t
	}
	iL = U - 1
	GW = d4 + int32(uint32(iL)>>3)
	GX = (iL ^ -1) & 7
	if iL == 0 {
		goto m1
	}
	fH = GX
	iM = iL + iK
	n9 = GW
	GY = U & -2
m2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oa = 1
	adN = int32(*(*uint8)(unsafe.Add(a, uint32(n9))))
	adO = int32(uint32(adN)>>(uint(fH)%32)) & oa
	*(*uint8)(unsafe.Add(a, uint32(iM+oa))) = uint8(adO)
	adP = base.B2i32(fH == 7)
	GZ = n9 - adP
	adQ = int32(*(*uint8)(unsafe.Add(a, uint32(GZ))))
	if fH == 7 {
		goto m3
	}
	fI = fH + oa
m4:
	G1 = 1
	adR = int32(uint32(adQ)>>(uint(fI)%32)) & G1
	*(*uint8)(unsafe.Add(a, uint32(iM))) = uint8(adR)
	adS = base.B2i32(fI == 7)
	if fI == 7 {
		goto m5
	}
	ob = fI + G1
m6:
	G2 = GZ - adS
	G3 = 2
	G4 = iM - G3
	G5 = GY - G3
	if G5 != 0 {
		fH = ob
		iM = G4
		n9 = G2
		GY = G5
		goto m2
	}
	if U&1 == 0 {
		goto t
	}
	Hx = ob
	Hy = G4 + 2
	Hz = G2
	goto by
m1:
	Hx = GX
	Hy = d4 + U
	Hz = GW
	goto by
m3:
	fI = 0
	goto m4
m5:
	ob = 0
	goto m6
mV:
	Hu = G9
	Hv = d4 + U
	Hw = G7
	goto bz
mX:
	fK = 0
	goto mY
mZ:
	oe = 0
	goto m0
mT:
	iO = of + iK
	og = Hi
	Hj = U & -2
	d5 = Hg
m7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adZ = int32(*(*uint8)(unsafe.Add(a, uint32(og))))
	ad0 = int32(uint32(adZ)>>(uint(d5)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(iO+1))) = uint8(ad0)
	Hk = 0
	Hl = og - base.B2i32(d5 != Hk)
	ad1 = int32(*(*uint8)(unsafe.Add(a, uint32(Hl))))
	if d5 != 0 {
		goto m8
	}
	Hm = 4
m9:
	ad2 = int32(uint32(ad1)>>(uint(Hm)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(iO))) = uint8(ad2)
	if d5 != 0 {
		goto na
	}
	oh = 0
nb:
	Hn = 2
	Ho = iO - Hn
	Hp = Hl - base.B2i32(d5 == 0)
	Hq = Hj - Hn
	if Hq != 0 {
		iO = Ho
		og = Hp
		Hj = Hq
		d5 = oh
		goto m7
	}
	if U&1 == 0 {
		goto t
	}
	Hr = Hp
	Hs = oh
	Ht = Ho + 2
	goto mU
m8:
	Hm = Hk
	goto m9
na:
	oh = 4
	goto nb
gg:
	if ck == 0 {
		goto d
	}
	aeo = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if int32(uint32(aeo)>>(uint(oj)%32)) != 0 {
		goto nc
	}
nd:
	if ck < 2 {
		goto d
	}
	oJ = cZ - 1
ne:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aep = int32(*(*uint8)(unsafe.Add(a, uint32(oJ))))
	if aep != 0 {
		goto nf
	}
ng:
	HN = oJ - 1
	if uint32(fL) < uint32(HN) {
		oJ = HN
		goto ne
	}
	goto d
gh:
	if ck == 0 {
		goto d
	}
	aei = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	iS = int32(uint32(aei) >> (uint(oj) % 32))
	ov = int32(uint32(iS) >> 6)
	ow = 3
	ox = int32(uint32(iS)>>4) & ow
	oy = int32(uint32(iS)>>2) & ow
	oz = iS & ow
	oA = *(*int32)(unsafe.Add(a, uint32(d)+428))
	aej = base.B2i32(oA < oz)
	if oA < oz {
		goto nh
	}
	iT = oA
ni:
	aek = base.B2i32(uint32(iT) < uint32(oy))
	if uint32(iT) < uint32(oy) {
		goto nj
	}
	iU = iT
nk:
	ael = base.B2i32(uint32(iU) < uint32(ox))
	if uint32(iU) < uint32(ox) {
		goto nl
	}
	iV = iU
nm:
	if uint32(iV) < uint32(ov) {
		goto nn
	}
	oB = iV
no:
	HK = 0
	if base.B2i32(ael|(aek|aej) == HK)&base.B2i32(uint32(ov) <= uint32(iV)) == HK {
		goto np
	}
nq:
	if ck < 2 {
		goto d
	}
	iW = oB
	oC = cZ - 1
nr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(oC))))
	oD = int32(uint32(iX) >> 6)
	oE = 3
	oF = int32(uint32(iX)>>4) & oE
	oG = int32(uint32(iX)>>2) & oE
	oH = iX & oE
	if iW < oH {
		goto ns
	}
	iY = iW
nt:
	aem = base.B2i32(uint32(iY) < uint32(oG))
	if uint32(iY) < uint32(oG) {
		goto nu
	}
	iZ = iY
nv:
	aen = base.B2i32(uint32(iZ) < uint32(oF))
	if uint32(iZ) < uint32(oF) {
		goto nw
	}
	i0 = iZ
nx:
	if uint32(i0) < uint32(oD) {
		goto ny
	}
	oI = i0
nz:
	HL = 0
	if base.B2i32(aen|(base.B2i32(uint32(iW) < uint32(oH))|aem) == HL)&base.B2i32(uint32(oD) <= uint32(i0)) == HL {
		goto nA
	}
nB:
	HM = oC - 1
	if uint32(fL) < uint32(HM) {
		iW = oI
		oC = HM
		goto nr
	}
	goto d
gi:
	if ck == 0 {
		goto d
	}
	aeg = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	HG = int32(uint32(aeg) >> (uint(oj) % 32))
	on = int32(uint32(HG) >> 4)
	oo = HG & 15
	op = *(*int32)(unsafe.Add(a, uint32(d)+428))
	aeh = base.B2i32(op < oo)
	if op < oo {
		goto nC
	}
	iP = op
nD:
	if uint32(iP) < uint32(on) {
		goto nE
	}
	oq = iP
nF:
	HH = 0
	if base.B2i32(aeh == HH)&base.B2i32(uint32(on) <= uint32(iP)) == HH {
		goto nG
	}
nH:
	if ck < 2 {
		goto d
	}
	iQ = oq
	or = cZ - 1
nI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	os = int32(uint32(HI) >> 4)
	ot = HI & 15
	if iQ < ot {
		goto nJ
	}
	iR = iQ
nK:
	if uint32(iR) < uint32(os) {
		goto nL
	}
	ou = iR
nM:
	if base.B2i32(uint32(os) <= uint32(iR))&base.B2i32(uint32(ot) <= uint32(iQ)) == 0 {
		goto nN
	}
nO:
	HJ = or - 1
	if uint32(fL) < uint32(HJ) {
		iQ = ou
		or = HJ
		goto nI
	}
	goto d
gj:
	if ck == 0 {
		goto d
	}
	aef = *(*int32)(unsafe.Add(a, uint32(d)+428))
	ok = cZ
	ol = aef
nP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(ok))))
	if ol < om {
		goto nQ
	}
	HE = ol
nR:
	HF = ok - 1
	if uint32(fL) < uint32(HF) {
		ok = HF
		ol = HE
		goto nP
	}
	goto d
nQ:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = om
	HE = om
	goto nR
nC:
	iP = oo
	goto nD
nE:
	oq = on
	goto nF
nG:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = oq
	goto nH
nJ:
	iR = ot
	goto nK
nL:
	ou = os
	goto nM
nN:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = ou
	goto nO
nh:
	iT = oz
	goto ni
nj:
	iU = oy
	goto nk
nl:
	iV = ox
	goto nm
nn:
	oB = ov
	goto no
np:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = oB
	goto nq
ns:
	iY = oH
	goto nt
nu:
	iZ = oG
	goto nv
nw:
	i0 = oF
	goto nx
ny:
	oI = oD
	goto nz
nA:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = oI
	goto nB
nc:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = 1
	goto nd
nf:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = 1
	goto ng
gk:
	aeq = *(*int32)(unsafe.Add(a, uint32(d)+396))
	cl = aeq + 1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oK&2 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aer = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch aer - 8 {
	case 0:
		goto nS
	default:
	case 8:
		goto nT
	}
e:
	aeY = *(*int32)(unsafe.Add(a, uint32(d)+224))
	oL = aeY
	goto gl
nT:
	switch oK - 2 {
	case 0:
		goto nU
	default:
		goto e
	case 4:
		goto nV
	}
nS:
	switch oK - 2 {
	case 0:
	default:
		goto e
	case 4:
		goto nW
	}
	if Z == 0 {
		goto e
	}
	H5 = Z & 3
	if 4 <= uint32(Z) {
		goto nX
	}
	Ig = cl
nY:
	Ih = H5
	fN = Ig
nZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ii = fN + 2
	aeK = int32(*(*uint8)(unsafe.Add(a, uint32(Ii))))
	aeL = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	*(*uint8)(unsafe.Add(a, uint32(Ii))) = uint8(aeL)
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(aeK)
	Ij = Ih - 1
	if Ij != 0 {
		Ih = Ij
		fN = fN + 3
		goto nZ
	}
	goto e
nW:
	if Z == 0 {
		goto e
	}
	HP = Z & 3
	if 4 <= uint32(Z) {
		goto n0
	}
	H1 = cl
n1:
	H2 = HP
	fM = H1
n2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H3 = fM + 2
	aeA = int32(*(*uint8)(unsafe.Add(a, uint32(H3))))
	aeB = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	*(*uint8)(unsafe.Add(a, uint32(H3))) = uint8(aeB)
	*(*uint8)(unsafe.Add(a, uint32(fM))) = uint8(aeA)
	H4 = H2 - 1
	if H4 != 0 {
		H2 = H4
		fM = fM + 4
		goto n2
	}
	goto e
n0:
	aP = cl
	HQ = Z & -4
n3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HR = aP + 2
	aes = int32(*(*uint8)(unsafe.Add(a, uint32(HR))))
	aet = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(HR))) = uint8(aet)
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aes)
	HS = 4
	HT = aP + HS
	aeu = int32(*(*uint8)(unsafe.Add(a, uint32(HT))))
	HU = aP + 6
	aev = int32(*(*uint8)(unsafe.Add(a, uint32(HU))))
	*(*uint8)(unsafe.Add(a, uint32(HT))) = uint8(aev)
	*(*uint8)(unsafe.Add(a, uint32(HU))) = uint8(aeu)
	HV = aP + 8
	aew = int32(*(*uint8)(unsafe.Add(a, uint32(HV))))
	HW = aP + 10
	aex = int32(*(*uint8)(unsafe.Add(a, uint32(HW))))
	*(*uint8)(unsafe.Add(a, uint32(HV))) = uint8(aex)
	*(*uint8)(unsafe.Add(a, uint32(HW))) = uint8(aew)
	HX = aP + 12
	aey = int32(*(*uint8)(unsafe.Add(a, uint32(HX))))
	HY = aP + 14
	aez = int32(*(*uint8)(unsafe.Add(a, uint32(HY))))
	*(*uint8)(unsafe.Add(a, uint32(HX))) = uint8(aez)
	*(*uint8)(unsafe.Add(a, uint32(HY))) = uint8(aey)
	HZ = aP + 16
	H0 = HQ - HS
	if H0 != 0 {
		aP = HZ
		HQ = H0
		goto n3
	}
	if HP == 0 {
		goto e
	}
	H1 = HZ
	goto n1
nX:
	aQ = cl
	H6 = Z & -4
n4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H7 = aQ + 2
	aeC = int32(*(*uint8)(unsafe.Add(a, uint32(H7))))
	aeD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(H7))) = uint8(aeD)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aeC)
	H8 = aQ + 3
	aeE = int32(*(*uint8)(unsafe.Add(a, uint32(H8))))
	H9 = aQ + 5
	aeF = int32(*(*uint8)(unsafe.Add(a, uint32(H9))))
	*(*uint8)(unsafe.Add(a, uint32(H8))) = uint8(aeF)
	*(*uint8)(unsafe.Add(a, uint32(H9))) = uint8(aeE)
	Ia = aQ + 6
	aeG = int32(*(*uint8)(unsafe.Add(a, uint32(Ia))))
	Ib = aQ + 8
	aeH = int32(*(*uint8)(unsafe.Add(a, uint32(Ib))))
	*(*uint8)(unsafe.Add(a, uint32(Ia))) = uint8(aeH)
	*(*uint8)(unsafe.Add(a, uint32(Ib))) = uint8(aeG)
	Ic = aQ + 9
	aeI = int32(*(*uint8)(unsafe.Add(a, uint32(Ic))))
	Id = aQ + 11
	aeJ = int32(*(*uint8)(unsafe.Add(a, uint32(Id))))
	*(*uint8)(unsafe.Add(a, uint32(Ic))) = uint8(aeJ)
	*(*uint8)(unsafe.Add(a, uint32(Id))) = uint8(aeI)
	Ie = aQ + 12
	If = H6 - 4
	if If != 0 {
		aQ = Ie
		H6 = If
		goto n4
	}
	if H5 == 0 {
		goto e
	}
	Ig = Ie
	goto nY
nU:
	if Z == 0 {
		goto e
	}
	if Z != 1 {
		goto n5
	}
	fP = cl
n6:
	aeW = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	aeX = int32(*(*uint16)(unsafe.Add(a, uint32(fP)+4)))
	*(*uint16)(unsafe.Add(a, uint32(fP))) = uint16(aeX)
	*(*uint16)(unsafe.Add(a, uint32(fP)+4)) = uint16(aeW)
	goto e
nV:
	if Z == 0 {
		goto e
	}
	if Z != 1 {
		goto n7
	}
	fO = cl
n8:
	aeQ = int32(*(*uint16)(unsafe.Add(a, uint32(fO))))
	aeR = int32(*(*uint16)(unsafe.Add(a, uint32(fO)+4)))
	*(*uint16)(unsafe.Add(a, uint32(fO))) = uint16(aeR)
	*(*uint16)(unsafe.Add(a, uint32(fO)+4)) = uint16(aeQ)
	goto e
n7:
	Ik = Z & -2
	c0 = cl
n9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeM = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	Il = c0 + 4
	aeN = int32(*(*uint16)(unsafe.Add(a, uint32(Il))))
	*(*uint16)(unsafe.Add(a, uint32(c0))) = uint16(aeN)
	*(*uint16)(unsafe.Add(a, uint32(Il))) = uint16(aeM)
	Im = c0 + 8
	aeO = int32(*(*uint16)(unsafe.Add(a, uint32(Im))))
	In = c0 + 12
	aeP = int32(*(*uint16)(unsafe.Add(a, uint32(In))))
	*(*uint16)(unsafe.Add(a, uint32(Im))) = uint16(aeP)
	*(*uint16)(unsafe.Add(a, uint32(In))) = uint16(aeO)
	Io = c0 + 16
	Ip = Ik - 2
	if Ip != 0 {
		Ik = Ip
		c0 = Io
		goto n9
	}
	if Z&1 == 0 {
		goto e
	}
	fO = Io
	goto n8
n5:
	Iq = Z & -2
	c1 = cl
oa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeS = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	Ir = c1 + 4
	aeT = int32(*(*uint16)(unsafe.Add(a, uint32(Ir))))
	*(*uint16)(unsafe.Add(a, uint32(c1))) = uint16(aeT)
	*(*uint16)(unsafe.Add(a, uint32(Ir))) = uint16(aeS)
	Is = c1 + 6
	aeU = int32(*(*uint16)(unsafe.Add(a, uint32(Is))))
	It = c1 + 10
	aeV = int32(*(*uint16)(unsafe.Add(a, uint32(It))))
	*(*uint16)(unsafe.Add(a, uint32(Is))) = uint16(aeV)
	*(*uint16)(unsafe.Add(a, uint32(It))) = uint16(aeU)
	Iu = c1 + 12
	Iv = Iq - 2
	if Iv != 0 {
		Iq = Iv
		c1 = Iu
		goto oa
	}
	if Z&1 == 0 {
		goto e
	}
	fP = Iu
	goto n6
gm:
	aeZ = *(*int32)(unsafe.Add(a, uint32(d)+396))
	Iw = aeZ + 1
	Ix = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 7 < uint32(Ix) {
		goto an
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch Ix - 1 {
	case 0:
		oM = 10811744
		goto ao
	case 1:
		goto ob
	default:
	case 3:
		goto oc
	}
an:
	ae2 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	d6 = ae2
	goto gn
ao:
	if Iy == 0 {
		goto an
	}
	i1 = Iw
od:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae0 = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	ae1 = int32(*(*uint8)(unsafe.Add(a, uint32(oM+ae0))))
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(ae1)
	Iz = i1 + 1
	if uint32(Iz) < uint32(Iw+Iy) {
		i1 = Iz
		goto od
	}
	goto an
oc:
	oM = 10812256
	goto ao
ob:
	oM = 10812000
	goto ao
h:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r << (uint(aR) % 32)
	afK = *(*int32)(unsafe.Add(a, uint32(d)+224))
	fV = afK
	goto K
bA:
	i8 = J2 - 2
	ph = J1 - 1
	J3 = IV
oe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afJ = int32(*(*uint8)(unsafe.Add(a, uint32(ph))))
	*(*uint8)(unsafe.Add(a, uint32(i8))) = uint8(H)
	i9 = 1
	*(*uint8)(unsafe.Add(a, uint32(i8+i9))) = uint8(afJ)
	J4 = J3 - i9
	if J4 != 0 {
		i8 = i8 - 2
		ph = ph - i9
		J3 = J4
		goto oe
	}
	aR = i9
	aS = oT
	aT = oU
	goto h
ap:
	aR = 2
	aS = pf
	aT = pg
	goto h
gq:
	afq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch afq - 8 {
	case 0:
		goto of
	default:
		fV = d6
		goto K
	case 8:
		goto og
	}
gp:
	ae4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch ae4 - 8 {
	case 0:
		goto oh
	default:
		fV = d6
		goto K
	case 8:
	}
	if i2&128 != 0 {
		goto oi
	}
	Jj = 32
	if r != 0 {
		goto oj
	}
ok:
	pf = Jj
	pg = 2
	goto ap
oh:
	if i2&128 != 0 {
		goto ol
	}
	oT = 16
	oU = 2
	if r == 0 {
		goto om
	}
	IU = 3
	IV = r & IU
	if uint32(r-1) < uint32(IU) {
		goto on
	}
	oV = r << 1
	oW = r
	IX = r & -4
oo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = oW + V
	afa = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	cn = oV + V
	IY = 1
	*(*uint8)(unsafe.Add(a, uint32(cn-IY))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(afa)
	afb = int32(*(*uint8)(unsafe.Add(a, uint32(i5-IY))))
	IZ = 3
	*(*uint8)(unsafe.Add(a, uint32(cn-IZ))) = uint8(H)
	I0 = 2
	*(*uint8)(unsafe.Add(a, uint32(cn-I0))) = uint8(afb)
	afc = int32(*(*uint8)(unsafe.Add(a, uint32(i5-I0))))
	*(*uint8)(unsafe.Add(a, uint32(cn-5))) = uint8(H)
	oX = 4
	*(*uint8)(unsafe.Add(a, uint32(cn-oX))) = uint8(afc)
	afd = int32(*(*uint8)(unsafe.Add(a, uint32(i5-IZ))))
	*(*uint8)(unsafe.Add(a, uint32(cn-7))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(cn-6))) = uint8(afd)
	I1 = oW - oX
	I2 = oV - 8
	I3 = IX - oX
	if I3 != 0 {
		oV = I2
		oW = I1
		IX = I3
		goto oo
	}
	if IV == 0 {
		aR = 1
		aS = oT
		aT = oU
		goto h
	}
	I4 = 1
	J1 = I1 + V + I4
	J2 = I2 + V + I4
	goto bA
ol:
	IA = 2
	IB = r + d7
	IC = IB + r
	if uint32(r) < uint32(IA) {
		oS = IC
		goto bB
	}
	ID = r - 1
	IE = 3
	IF = ID & IE
	if uint32(IE) <= uint32(r-2) {
		goto op
	}
	IO = IC
	IP = IB
oq:
	i4 = IO - 2
	oQ = IP - 1
	IQ = IF
or:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = 1
	*(*uint8)(unsafe.Add(a, uint32(i4+oR))) = uint8(H)
	ae9 = int32(*(*uint8)(unsafe.Add(a, uint32(oQ))))
	*(*uint8)(unsafe.Add(a, uint32(i4))) = uint8(ae9)
	IR = i4 - 2
	IS = IQ - oR
	if IS != 0 {
		i4 = IR
		oQ = oQ - oR
		IQ = IS
		goto or
	}
	oS = IR + 2
bB:
	IT = 1
	*(*uint8)(unsafe.Add(a, uint32(oS-IT))) = uint8(H)
	aR = IT
	aS = 16
	aT = IA
	goto h
op:
	oN = r << 1
	IG = ID & -4
	oO = r
os:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = oN + V
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(H)
	i3 = oO + V
	ae5 = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	IH = 2
	*(*uint8)(unsafe.Add(a, uint32(cm-IH))) = uint8(H)
	II = 1
	*(*uint8)(unsafe.Add(a, uint32(cm-II))) = uint8(ae5)
	ae6 = int32(*(*uint8)(unsafe.Add(a, uint32(i3-II))))
	oP = 4
	*(*uint8)(unsafe.Add(a, uint32(cm-oP))) = uint8(H)
	IJ = 3
	*(*uint8)(unsafe.Add(a, uint32(cm-IJ))) = uint8(ae6)
	ae7 = int32(*(*uint8)(unsafe.Add(a, uint32(i3-IH))))
	*(*uint8)(unsafe.Add(a, uint32(cm-6))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(cm-5))) = uint8(ae7)
	ae8 = int32(*(*uint8)(unsafe.Add(a, uint32(i3-IJ))))
	*(*uint8)(unsafe.Add(a, uint32(cm-7))) = uint8(ae8)
	IK = oO - oP
	IL = oN - 8
	IM = IG - oP
	if IM != 0 {
		oN = IL
		IG = IM
		oO = IK
		goto os
	}
	IN = IL + V + 1
	if IF == 0 {
		oS = IN
		goto bB
	}
	IO = IN
	IP = IK + V + 1
	goto oq
om:
	aR = 1
	aS = oT
	aT = oU
	goto h
on:
	IW = r + d7
	J1 = IW
	J2 = IW + r
	goto bA
oi:
	oY = r << 1
	I5 = d7 + oY
	oZ = I5 + oY
	I6 = 2
	if uint32(r) < uint32(I6) {
		i7 = oZ
		goto bC
	}
	if r != 2 {
		goto ot
	}
	fQ = oZ
	o1 = I5
ou:
	Jf = 2
	*(*uint8)(unsafe.Add(a, uint32(fQ-Jf))) = uint8(bq)
	Jg = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ-Jg))) = uint8(H)
	afi = int32(*(*uint8)(unsafe.Add(a, uint32(o1-Jg))))
	*(*uint8)(unsafe.Add(a, uint32(fQ-3))) = uint8(afi)
	Jh = fQ - 4
	afj = int32(*(*uint8)(unsafe.Add(a, uint32(o1-Jf))))
	*(*uint8)(unsafe.Add(a, uint32(Jh))) = uint8(afj)
	i7 = Jh
bC:
	Ji = 2
	*(*uint8)(unsafe.Add(a, uint32(i7-Ji))) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(i7-1))) = uint8(H)
	aR = Ji
	aS = 32
	aT = I6
	goto h
ot:
	I7 = 1
	I8 = r - I7
	bK = oZ
	d8 = oY + V - 3
	I9 = I8 & -2
ov:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = 2
	*(*uint8)(unsafe.Add(a, uint32(bK-o0))) = uint8(bq)
	Ja = 1
	*(*uint8)(unsafe.Add(a, uint32(bK-Ja))) = uint8(H)
	Jb = 3
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(d8+Jb))))
	*(*uint8)(unsafe.Add(a, uint32(bK-Jb))) = uint8(afe)
	aff = int32(*(*uint8)(unsafe.Add(a, uint32(d8+o0))))
	*(*uint8)(unsafe.Add(a, uint32(bK-5))) = uint8(H)
	Jc = 4
	*(*uint8)(unsafe.Add(a, uint32(bK-Jc))) = uint8(aff)
	*(*uint8)(unsafe.Add(a, uint32(bK-6))) = uint8(bq)
	afg = int32(*(*uint8)(unsafe.Add(a, uint32(d8+Ja))))
	*(*uint8)(unsafe.Add(a, uint32(bK-7))) = uint8(afg)
	i6 = bK - 8
	afh = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	*(*uint8)(unsafe.Add(a, uint32(i6))) = uint8(afh)
	Jd = d8 - Jc
	Je = I9 - o0
	if Je != 0 {
		bK = i6
		d8 = Jd
		I9 = Je
		goto ov
	}
	if I8&I7 == 0 {
		i7 = i6
		goto bC
	}
	fQ = i6
	o1 = Jd + 4
	goto ou
oj:
	Jk = 1
	o2 = r << (uint(Jk) % 32)
	Jl = d7 + o2
	Jm = Jl + o2
	if r != Jk {
		goto ow
	}
	fR = Jm
	o5 = Jl
ox:
	Jt = 1
	afo = int32(*(*uint8)(unsafe.Add(a, uint32(o5-Jt))))
	*(*uint8)(unsafe.Add(a, uint32(fR-Jt))) = uint8(afo)
	Ju = 2
	afp = int32(*(*uint8)(unsafe.Add(a, uint32(o5-Ju))))
	*(*uint8)(unsafe.Add(a, uint32(fR-3))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(fR-Ju))) = uint8(afp)
	*(*uint8)(unsafe.Add(a, uint32(fR-4))) = uint8(bq)
	goto ok
ow:
	bL = Jm
	d9 = o2 + V - 3
	Jn = r & -2
oy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jo = 1
	Jp = 3
	afk = int32(*(*uint8)(unsafe.Add(a, uint32(d9+Jp))))
	*(*uint8)(unsafe.Add(a, uint32(bL-Jo))) = uint8(afk)
	o3 = 2
	afl = int32(*(*uint8)(unsafe.Add(a, uint32(d9+o3))))
	*(*uint8)(unsafe.Add(a, uint32(bL-Jp))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(bL-o3))) = uint8(afl)
	Jq = 4
	*(*uint8)(unsafe.Add(a, uint32(bL-Jq))) = uint8(bq)
	afm = int32(*(*uint8)(unsafe.Add(a, uint32(d9+Jo))))
	*(*uint8)(unsafe.Add(a, uint32(bL-5))) = uint8(afm)
	afn = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	*(*uint8)(unsafe.Add(a, uint32(bL-7))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(bL-6))) = uint8(afn)
	o4 = bL - 8
	*(*uint8)(unsafe.Add(a, uint32(o4))) = uint8(bq)
	Jr = d9 - Jq
	Js = Jn - o3
	if Js != 0 {
		bL = o4
		d9 = Jr
		Jn = Js
		goto oy
	}
	if r&1 == 0 {
		pf = Jj
		pg = 2
		goto ap
	}
	fR = o4
	o5 = Jr + 4
	goto ox
og:
	if i2&128 != 0 {
		goto oz
	}
	JT = 64
	if r == 0 {
		goto oA
	}
	JU = 3
	br = r<<(uint(JU)%32) + V - 7
	cp = r*6 + V - 5
	JV = r
oB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JW = 5
	afD = int32(*(*uint8)(unsafe.Add(a, uint32(cp+JW))))
	*(*uint8)(unsafe.Add(a, uint32(br+7))) = uint8(afD)
	pd = 4
	JX = 6
	afE = int32(*(*uint8)(unsafe.Add(a, uint32(cp+pd))))
	*(*uint8)(unsafe.Add(a, uint32(br+JX))) = uint8(afE)
	JY = 3
	afF = int32(*(*uint8)(unsafe.Add(a, uint32(cp+JY))))
	*(*uint8)(unsafe.Add(a, uint32(br+JW))) = uint8(afF)
	JZ = 2
	afG = int32(*(*uint8)(unsafe.Add(a, uint32(cp+JZ))))
	*(*uint8)(unsafe.Add(a, uint32(br+pd))) = uint8(afG)
	pe = 1
	afH = int32(*(*uint8)(unsafe.Add(a, uint32(cp+pe))))
	*(*uint8)(unsafe.Add(a, uint32(br+JY))) = uint8(afH)
	afI = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	*(*uint8)(unsafe.Add(a, uint32(br+pe))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(br+JZ))) = uint8(afI)
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(bq)
	J0 = JV - pe
	if J0 != 0 {
		br = br - 8
		cp = cp - JX
		JV = J0
		goto oB
	}
	aR = JU
	aS = JT
	aT = pd
	goto h
of:
	if i2&128 != 0 {
		goto oC
	}
	JD = 32
	JE = 4
	if r == 0 {
		pf = JD
		pg = JE
		goto ap
	}
	JF = 3
	o8 = 2
	ea = r<<(uint(o8)%32) + V - JF
	fU = r*JF + V - o8
	JG = r
oD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JH = 3
	JI = 2
	afu = int32(*(*uint8)(unsafe.Add(a, uint32(fU+JI))))
	*(*uint8)(unsafe.Add(a, uint32(ea+JH))) = uint8(afu)
	o9 = 1
	afv = int32(*(*uint8)(unsafe.Add(a, uint32(fU+o9))))
	*(*uint8)(unsafe.Add(a, uint32(ea+JI))) = uint8(afv)
	afw = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	*(*uint8)(unsafe.Add(a, uint32(ea))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(ea+o9))) = uint8(afw)
	JJ = JG - o9
	if JJ != 0 {
		ea = ea - 4
		fU = fU - JH
		JG = JJ
		goto oD
	}
	aR = o8
	aS = JD
	aT = JE
	goto h
oC:
	Jv = r * 3
	Jw = d7 + Jv + r
	Jx = 2
	if uint32(Jx) <= uint32(r) {
		goto oE
	}
	JC = Jw
oF:
	*(*uint8)(unsafe.Add(a, uint32(JC-1))) = uint8(H)
	aR = Jx
	aS = 32
	aT = 4
	goto h
oE:
	fS = Jw
	fT = Jv + V - 2
	Jy = r - 1
oG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = 1
	*(*uint8)(unsafe.Add(a, uint32(fS-o6))) = uint8(H)
	Jz = 2
	afr = int32(*(*uint8)(unsafe.Add(a, uint32(fT+Jz))))
	*(*uint8)(unsafe.Add(a, uint32(fS-Jz))) = uint8(afr)
	JA = 3
	afs = int32(*(*uint8)(unsafe.Add(a, uint32(fT+o6))))
	*(*uint8)(unsafe.Add(a, uint32(fS-JA))) = uint8(afs)
	o7 = fS - 4
	aft = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	*(*uint8)(unsafe.Add(a, uint32(o7))) = uint8(aft)
	JB = Jy - o6
	if JB != 0 {
		fS = o7
		fT = fT - JA
		Jy = JB
		goto oG
	}
	JC = o7
	goto oF
oz:
	JK = r * 6
	JL = d7 + JK + r<<1
	if 2 <= uint32(r) {
		goto oH
	}
	pc = JL
oI:
	*(*uint8)(unsafe.Add(a, uint32(pc-2))) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(pc-1))) = uint8(H)
	aR = 3
	aS = 64
	aT = 4
	goto h
oH:
	bM = JL
	co = JK + V - 5
	JM = r - 1
oJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JN = 2
	*(*uint8)(unsafe.Add(a, uint32(bM-JN))) = uint8(bq)
	pa = 1
	*(*uint8)(unsafe.Add(a, uint32(bM-pa))) = uint8(H)
	JO = 3
	JP = 5
	afx = int32(*(*uint8)(unsafe.Add(a, uint32(co+JP))))
	*(*uint8)(unsafe.Add(a, uint32(bM-JO))) = uint8(afx)
	JQ = 4
	afy = int32(*(*uint8)(unsafe.Add(a, uint32(co+JQ))))
	*(*uint8)(unsafe.Add(a, uint32(bM-JQ))) = uint8(afy)
	afz = int32(*(*uint8)(unsafe.Add(a, uint32(co+JO))))
	*(*uint8)(unsafe.Add(a, uint32(bM-JP))) = uint8(afz)
	JR = 6
	afA = int32(*(*uint8)(unsafe.Add(a, uint32(co+JN))))
	*(*uint8)(unsafe.Add(a, uint32(bM-JR))) = uint8(afA)
	afB = int32(*(*uint8)(unsafe.Add(a, uint32(co+pa))))
	*(*uint8)(unsafe.Add(a, uint32(bM-7))) = uint8(afB)
	pb = bM - 8
	afC = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	*(*uint8)(unsafe.Add(a, uint32(pb))) = uint8(afC)
	JS = JM - pa
	if JS != 0 {
		bM = pb
		co = co - JR
		JM = JS
		goto oJ
	}
	pc = pb
	goto oI
oA:
	aR = 3
	aS = JT
	aT = 4
	goto h
gr:
	af5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if af5 == 8 {
		goto oK
	}
	if ai == 0 {
		goto g
	}
	agh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	KH = pi + agh
	if ai != 1 {
		goto oL
	}
	KM = KH
oM:
	KN = KM - 4
	agk = *(*int32)(unsafe.Add(a, uint32(KN)))
	*(*int32)(unsafe.Add(a, uint32(KN))) = base.I32_rotl(agk, int32(16))
	goto g
gs:
	afM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if afM == 8 {
		goto oN
	}
	if ai == 0 {
		goto g
	}
	af0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c2 = af0 + J5 - 7
	Kl = ai
oO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Km = c2 + 6
	af1 = int32(*(*uint16)(unsafe.Add(a, uint32(Km))))
	Kn = c2 + 4
	af2 = int32(*(*uint16)(unsafe.Add(a, uint32(Kn))))
	*(*uint16)(unsafe.Add(a, uint32(Km))) = uint16(af2)
	Ko = c2 + 2
	af3 = int32(*(*uint16)(unsafe.Add(a, uint32(Ko))))
	*(*uint16)(unsafe.Add(a, uint32(Kn))) = uint16(af3)
	af4 = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	*(*uint16)(unsafe.Add(a, uint32(Ko))) = uint16(af4)
	*(*uint16)(unsafe.Add(a, uint32(c2))) = uint16(af1)
	Kp = Kl - 1
	if Kp != 0 {
		c2 = c2 - 8
		Kl = Kp
		goto oO
	}
	goto g
oN:
	if ai == 0 {
		goto g
	}
	afN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J6 = pi + afN
	if ai != 1 {
		goto oP
	}
	fW = J6
oQ:
	Kh = fW - 1
	afW = int32(*(*uint8)(unsafe.Add(a, uint32(Kh))))
	Ki = fW - 2
	afX = int32(*(*uint8)(unsafe.Add(a, uint32(Ki))))
	*(*uint8)(unsafe.Add(a, uint32(Kh))) = uint8(afX)
	Kj = fW - 3
	afY = int32(*(*uint8)(unsafe.Add(a, uint32(Kj))))
	Kk = fW - 4
	afZ = int32(*(*uint8)(unsafe.Add(a, uint32(Kk))))
	*(*uint8)(unsafe.Add(a, uint32(Kj))) = uint8(afZ)
	*(*uint8)(unsafe.Add(a, uint32(Ki))) = uint8(afY)
	*(*uint8)(unsafe.Add(a, uint32(Kk))) = uint8(afW)
	goto g
oP:
	bN = J6
	J7 = ai & -2
oR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J8 = bN - 1
	afO = int32(*(*uint8)(unsafe.Add(a, uint32(J8))))
	J9 = 2
	Ka = bN - J9
	afP = int32(*(*uint8)(unsafe.Add(a, uint32(Ka))))
	*(*uint8)(unsafe.Add(a, uint32(J8))) = uint8(afP)
	Kb = bN - 3
	afQ = int32(*(*uint8)(unsafe.Add(a, uint32(Kb))))
	Kc = bN - 4
	afR = int32(*(*uint8)(unsafe.Add(a, uint32(Kc))))
	*(*uint8)(unsafe.Add(a, uint32(Kb))) = uint8(afR)
	*(*uint8)(unsafe.Add(a, uint32(Ka))) = uint8(afQ)
	*(*uint8)(unsafe.Add(a, uint32(Kc))) = uint8(afO)
	Kd = bN - 5
	afS = int32(*(*uint8)(unsafe.Add(a, uint32(Kd))))
	Ke = bN - 6
	afT = int32(*(*uint8)(unsafe.Add(a, uint32(Ke))))
	*(*uint8)(unsafe.Add(a, uint32(Kd))) = uint8(afT)
	Kf = bN - 7
	afU = int32(*(*uint8)(unsafe.Add(a, uint32(Kf))))
	*(*uint8)(unsafe.Add(a, uint32(Ke))) = uint8(afU)
	ja = bN - 8
	afV = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	*(*uint8)(unsafe.Add(a, uint32(Kf))) = uint8(afV)
	*(*uint8)(unsafe.Add(a, uint32(ja))) = uint8(afS)
	Kg = J7 - J9
	if Kg != 0 {
		bN = ja
		J7 = Kg
		goto oR
	}
	if ai&1 == 0 {
		goto g
	}
	fW = ja
	goto oQ
oK:
	if ai == 0 {
		goto g
	}
	Kq = ai & 3
	af6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Kr = pi + af6
	if 4 <= uint32(ai) {
		goto oS
	}
	KC = Kr
oT:
	fX = KC - 2
	KD = Kq
oU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KE = 1
	KF = fX + KE
	agf = int32(*(*uint8)(unsafe.Add(a, uint32(KF))))
	agg = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	*(*uint8)(unsafe.Add(a, uint32(KF))) = uint8(agg)
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(agf)
	KG = KD - KE
	if KG != 0 {
		fX = fX - 2
		KD = KG
		goto oU
	}
	goto g
oS:
	bO = Kr
	Ks = ai & -4
oV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kt = bO - 1
	af7 = int32(*(*uint8)(unsafe.Add(a, uint32(Kt))))
	Ku = bO - 2
	af8 = int32(*(*uint8)(unsafe.Add(a, uint32(Ku))))
	*(*uint8)(unsafe.Add(a, uint32(Kt))) = uint8(af8)
	*(*uint8)(unsafe.Add(a, uint32(Ku))) = uint8(af7)
	Kv = bO - 3
	af9 = int32(*(*uint8)(unsafe.Add(a, uint32(Kv))))
	Kw = 4
	Kx = bO - Kw
	aga = int32(*(*uint8)(unsafe.Add(a, uint32(Kx))))
	*(*uint8)(unsafe.Add(a, uint32(Kv))) = uint8(aga)
	*(*uint8)(unsafe.Add(a, uint32(Kx))) = uint8(af9)
	Ky = bO - 5
	agb = int32(*(*uint8)(unsafe.Add(a, uint32(Ky))))
	Kz = bO - 6
	agc = int32(*(*uint8)(unsafe.Add(a, uint32(Kz))))
	*(*uint8)(unsafe.Add(a, uint32(Ky))) = uint8(agc)
	*(*uint8)(unsafe.Add(a, uint32(Kz))) = uint8(agb)
	KA = bO - 7
	agd = int32(*(*uint8)(unsafe.Add(a, uint32(KA))))
	jb = bO - 8
	age = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	*(*uint8)(unsafe.Add(a, uint32(KA))) = uint8(age)
	*(*uint8)(unsafe.Add(a, uint32(jb))) = uint8(agd)
	KB = Ks - Kw
	if KB != 0 {
		bO = jb
		Ks = KB
		goto oV
	}
	if Kq == 0 {
		goto g
	}
	KC = jb
	goto oT
oL:
	pj = KH
	KI = ai & -2
oW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KJ = pj - 4
	agi = *(*int32)(unsafe.Add(a, uint32(KJ)))
	KK = 16
	*(*int32)(unsafe.Add(a, uint32(KJ))) = base.I32_rotl(agi, KK)
	jc = pj - 8
	agj = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = base.I32_rotl(agj, KK)
	KL = KI - 2
	if KL != 0 {
		pj = jc
		KI = KL
		goto oW
	}
	if ai&1 == 0 {
		goto g
	}
	KM = jc
	goto oM
gt:
	agl = *(*int32)(unsafe.Add(a, uint32(d)+396))
	KP = agl + 1
	agm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if agm != 16 {
		goto aq
	}
	agn = *(*int32)(unsafe.Add(a, uint32(e)))
	ago = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	jd = agn * ago
	if jd == 0 {
		goto aq
	}
	KQ = jd & 3
	if 4 <= uint32(jd) {
		goto oX
	}
	K2 = KP
oY:
	K3 = KQ
	fY = K2
oZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K4 = 1
	K5 = fY + K4
	agx = int32(*(*uint8)(unsafe.Add(a, uint32(K5))))
	agy = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	*(*uint8)(unsafe.Add(a, uint32(K5))) = uint8(agy)
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(agx)
	K6 = K3 - K4
	if K6 != 0 {
		K3 = K6
		fY = fY + 2
		goto oZ
	}
aq:
	agz = *(*int32)(unsafe.Add(a, uint32(d)+224))
	K7 = agz
	goto gu
oX:
	aU = KP
	KR = jd & -4
o0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KS = aU + 1
	agp = int32(*(*uint8)(unsafe.Add(a, uint32(KS))))
	agq = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(KS))) = uint8(agq)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(agp)
	KT = aU + 2
	agr = int32(*(*uint8)(unsafe.Add(a, uint32(KT))))
	KU = aU + 3
	ags = int32(*(*uint8)(unsafe.Add(a, uint32(KU))))
	*(*uint8)(unsafe.Add(a, uint32(KT))) = uint8(ags)
	*(*uint8)(unsafe.Add(a, uint32(KU))) = uint8(agr)
	KV = 4
	KW = aU + KV
	agt = int32(*(*uint8)(unsafe.Add(a, uint32(KW))))
	KX = aU + 5
	agu = int32(*(*uint8)(unsafe.Add(a, uint32(KX))))
	*(*uint8)(unsafe.Add(a, uint32(KW))) = uint8(agu)
	*(*uint8)(unsafe.Add(a, uint32(KX))) = uint8(agt)
	KY = aU + 6
	agv = int32(*(*uint8)(unsafe.Add(a, uint32(KY))))
	KZ = aU + 7
	agw = int32(*(*uint8)(unsafe.Add(a, uint32(KZ))))
	*(*uint8)(unsafe.Add(a, uint32(KY))) = uint8(agw)
	*(*uint8)(unsafe.Add(a, uint32(KZ))) = uint8(agv)
	K0 = aU + 8
	K1 = KR - KV
	if K1 != 0 {
		aU = K0
		KR = K1
		goto o0
	}
	if KQ == 0 {
		goto aq
	}
	K2 = K0
	goto oY
gv:
	K8 = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if K8 != 0 {
		goto o1
	}
o2:
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+212)))
	if K9 != 0 {
		goto o3
	}
o4:
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+213)))
	if pk == 0 {
		goto o5
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(pk)
	La = pk
o6:
	agD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	Lb = La * agD
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(Lb)
	Lc = *(*int32)(unsafe.Add(a, uint32(e)))
	pl = Lb & 255
	if 8 <= uint32(pl) {
		goto o7
	}
	Ld = int32(uint32(pl*Lc+7) >> 3)
o8:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Ld
	goto gw
o1:
	agA = *(*int32)(unsafe.Add(a, uint32(d)+396))
	m.StepsLeft = b - 1
	m.T0[K8].(func(*base.Module, int32, int32, int32))(m, d, e, agA+1)
	a = m.M
	b = m.StepsLeft
	agB = m.ExcPending
	if agB != 0 {
		g = w
		f = x
		goto a
	}
	goto o2
o3:
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(K9)
	goto o4
o5:
	agC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	La = agC
	goto o6
o7:
	Ld = Lc * int32(uint32(pl)>>3)
	goto o8
eY:
	*(*uint8)(unsafe.Add(a, uint32(d)+447)) = uint8(pm)
	agE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+446)))
	if uint32(pm) <= uint32(agE) {
		goto eZ
	}
	m.StepsLeft = b - 1
	Fn7785(m, d, 8400627)
	a = m.M
	b = m.StepsLeft
	agF = m.ExcPending
	if agF != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if gN != 0 {
		goto o9
	}
pa:
	ep = w
	eq = x
	bU = d
	jq = aj
	jr = ao
	js = ap
	jt = aq
	ju = ar
	jv = as
	jw = at
	jx = au
	jy = av
	jz = G
	jA = aw
	jB = ax
	jC = ay
	jD = az
	goto aX
e0:
	bs = 0
	bt = G + 4
	agH = *(*int32)(unsafe.Add(a, uint32(d)+396))
	bP = agH + 1
	if base.B2i32(bt == bs)|base.B2i32(bP == bs) == bs {
		goto pb
	}
pc:
	goto e1
pb:
	agI = m.G0
	ec = agI - 16
	aV = *(*int32)(unsafe.Add(a, uint32(bt)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[30]))))
	al = aV * bQ
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+11)))
	switch pn - 1 {
	case 0:
		goto pd
	case 1:
		goto pe
	default:
	case 3:
		goto pf
	}
	if aV == 0 {
		Mm = pn
		goto pg
	}
	aF = int32(uint32(pn) >> 3)
	L0 = 0
	en = L0 - aF
	pN = 1
	if uint32(bQ) <= uint32(pN) {
		goto ph
	}
	pO = bQ
pi:
	L3 = 3
	L4 = pO & L3
	Ma = 1
	pP = bP + (al-Ma)*aF
	pQ = bP + (aV-Ma)*aF
	Mb = bs
pj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mc = 0
	eo = base.B2i32(aF == Mc)
	if eo == Mc {
		goto pk
	}
pl:
	if base.B2i32(uint32(eb-4) < uint32(L3)) == 0 {
		goto pm
	}
	Mg = pP
pn:
	Mh = L4
	pS = Mg
po:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo == 0 {
		goto pp
	}
pq:
	Mi = pS + en
	Mj = Mh - 1
	if Mj != 0 {
		Mh = Mj
		pS = Mi
		goto po
	}
	Mk = Mi
pr:
	Ml = Mb + 1
	ahj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(Ml) < uint32(ahj) {
		pP = Mk
		pQ = pQ + en
		Mb = Ml
		goto pj
	}
y:
	ahk = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+11)))
	Mm = ahk
pg:
	*(*int32)(unsafe.Add(a, uint32(bt))) = al
	pT = Mm & 255
	if 8 <= uint32(pT) {
		goto ps
	}
	Mn = int32(uint32(pT*al+7) >> 3)
pt:
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = Mn
	goto pc
pf:
	LL = 4
	LM = aV << 2 & LL
	if je&65536 != 0 {
		goto pu
	}
	pF = 4
	LO = LM
	LP = al << 2 & pF
	f5 = 0
	bT = pF
	f6 = pF
pv:
	if aV == 0 {
		goto y
	}
	ej = 1
	if uint32(bQ) <= uint32(ej) {
		goto pw
	}
	pG = bQ
px:
	pH = bP + int32(uint32(al-ej)>>(uint(ej)%32))
	f7 = LO
	pI = LP
	pJ = bP + int32(uint32(aV-ej)>>(uint(ej)%32))
	LQ = bs
py:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag7 = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	pK = int32(uint32(ag7)>>(uint(f7)%32)) & 15
	if base.B2i32(eb == 6) == 0 {
		goto pz
	}
	jp = pH
	em = pI
pA:
	ahe = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	ahf = int32(int64(ahe&int32(base.Ui32(int32(3855))>>(uint(4-em)%32))) | int64(pK<<(uint(em)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jp))) = uint8(ahf)
	ahg = base.B2i32(em == bT)
	if em == bT {
		goto pB
	}
	LV = em + f6
pC:
	LW = jp - ahg
	LX = LV
pD:
	ahh = base.B2i32(f7 == bT)
	if f7 == bT {
		goto pE
	}
	LY = f7 + f6
pF:
	LZ = LQ + 1
	ahi = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(LZ) < uint32(ahi) {
		pH = LW
		f7 = LY
		pI = LX
		pJ = pJ - ahh
		LQ = LZ
		goto py
	}
	goto y
pe:
	px = 6
	Lw = (aV<<1 + px) & px
	if je&65536 != 0 {
		goto pG
	}
	ji = 6
	Ly = Lw ^ ji
	Lz = (al<<1 + ji ^ -1) & ji
	f2 = 0
	bS = ji
	f3 = 2
pH:
	if aV == 0 {
		goto y
	}
	jj = 1
	LA = 2
	if uint32(bQ) <= uint32(jj) {
		goto pI
	}
	py = bQ
pJ:
	pz = bP + int32(uint32(al-jj)>>(uint(LA)%32))
	f4 = Ly
	pA = Lz
	pB = bP + int32(uint32(aV-jj)>>(uint(LA)%32))
	LB = bs
pK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agV = int32(*(*uint8)(unsafe.Add(a, uint32(pB))))
	pC = int32(uint32(agV)>>(uint(f4)%32)) & 3
	if base.B2i32(eb == 6) == 0 {
		goto pL
	}
	jm = pz
	ei = pA
pM:
	ag2 = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	ag3 = int32(int64(ag2&int32(base.Ui32(int32(16191))>>(uint(6-ei)%32))) | int64(pC<<(uint(ei)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(ag3)
	ag4 = base.B2i32(ei == bS)
	if ei == bS {
		goto pN
	}
	LG = ei + f3
pO:
	LH = jm - ag4
	LI = LG
pP:
	ag5 = base.B2i32(f4 == bS)
	if f4 == bS {
		goto pQ
	}
	LJ = f4 + f3
pR:
	LK = LB + 1
	ag6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(LK) < uint32(ag6) {
		pz = LH
		f4 = LJ
		pA = LI
		pB = pB - ag5
		LB = LK
		goto pK
	}
	goto y
pd:
	Lf = 7
	Lg = aV - 1
	Lh = Lg & Lf
	if je&65536 != 0 {
		goto pS
	}
	po = 7
	Li = 0
	Lj = Lh ^ po
	Lk = (Li - al) & po
	fZ = Li
	bR = po
	f0 = 1
pT:
	if aV == 0 {
		goto y
	}
	pp = 1
	Ll = 3
	if uint32(bQ) <= uint32(pp) {
		goto pU
	}
	pq = bQ
pV:
	pr = bP + int32(uint32(al-pp)>>(uint(Ll)%32))
	f1 = Lj
	ps = Lk
	pt = bP + int32(uint32(Lg)>>(uint(Ll)%32))
	Lm = bs
pW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agJ = int32(*(*uint8)(unsafe.Add(a, uint32(pt))))
	pu = int32(uint32(agJ)>>(uint(f1)%32)) & 1
	if base.B2i32(eb == 6) == 0 {
		goto pX
	}
	jh = pr
	ef = ps
pY:
	agQ = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	agR = int32(int64(agQ&int32(base.Ui32(int32(32639))>>(uint(7-ef)%32))) | int64(pu<<(uint(ef)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jh))) = uint8(agR)
	agS = base.B2i32(ef == bR)
	if ef == bR {
		goto pZ
	}
	Lr = ef + f0
p0:
	Ls = jh - agS
	Lt = Lr
p1:
	agT = base.B2i32(f1 == bR)
	if f1 == bR {
		goto p2
	}
	Lu = f1 + f0
p3:
	Lv = Lm + 1
	agU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(Lv) < uint32(agU) {
		pr = Ls
		f1 = Lu
		ps = Lt
		pt = pt - agT
		Lm = Lv
		goto pW
	}
	goto y
pS:
	Lj = Lh
	Lk = (al - 1) & 7
	fZ = Lf
	bR = bs
	f0 = -1
	goto pT
pU:
	pq = pp
	goto pV
pX:
	Ln = pq & 254
	jf = pr
	ed = ps
p4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agK = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	Lo = 32639
	Lp = 7
	agL = int32(int64(agK&int32(uint32(Lo)>>(uint(Lp-ed)%32))) | int64(pu<<(uint(ed)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jf))) = uint8(agL)
	agM = base.B2i32(ed == bR)
	pv = jf - agM
	agN = int32(*(*uint8)(unsafe.Add(a, uint32(pv))))
	if ed == bR {
		goto p5
	}
	ee = ed + f0
p6:
	agO = int32(int64(agN&int32(uint32(Lo)>>(uint(Lp-ee)%32))) | int64(pu<<(uint(ee)%32)))
	*(*uint8)(unsafe.Add(a, uint32(pv))) = uint8(agO)
	agP = base.B2i32(ee == bR)
	if ee == bR {
		goto p7
	}
	jg = ee + f0
p8:
	pw = pv - agP
	Lq = Ln - 2
	if Lq != 0 {
		Ln = Lq
		jf = pw
		ed = jg
		goto p4
	}
	if pq&1 == 0 {
		Ls = pw
		Lt = jg
		goto p1
	}
	jh = pw
	ef = jg
	goto pY
p5:
	ee = fZ
	goto p6
p7:
	jg = fZ
	goto p8
pZ:
	Lr = fZ
	goto p0
p2:
	Lu = fZ
	goto p3
pG:
	Lx = 6
	Ly = Lw
	Lz = (al<<1 + Lx) & Lx
	f2 = px
	bS = bs
	f3 = -2
	goto pH
pI:
	py = jj
	goto pJ
pL:
	LC = py & 254
	jk = pz
	eg = pA
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agW = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	LD = 16191
	LE = 6
	agX = int32(int64(agW&int32(uint32(LD)>>(uint(LE-eg)%32))) | int64(pC<<(uint(eg)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jk))) = uint8(agX)
	agY = base.B2i32(eg == bS)
	pD = jk - agY
	agZ = int32(*(*uint8)(unsafe.Add(a, uint32(pD))))
	if eg == bS {
		goto qa
	}
	eh = eg + f3
qb:
	ag0 = int32(int64(agZ&int32(uint32(LD)>>(uint(LE-eh)%32))) | int64(pC<<(uint(eh)%32)))
	*(*uint8)(unsafe.Add(a, uint32(pD))) = uint8(ag0)
	ag1 = base.B2i32(eh == bS)
	if eh == bS {
		goto qc
	}
	jl = eh + f3
qd:
	pE = pD - ag1
	LF = LC - 2
	if LF != 0 {
		LC = LF
		jk = pE
		eg = jl
		goto p9
	}
	if py&1 == 0 {
		LH = pE
		LI = jl
		goto pP
	}
	jm = pE
	ei = jl
	goto pM
qa:
	eh = f2
	goto qb
qc:
	jl = f2
	goto qd
pN:
	LG = f2
	goto pO
pQ:
	LJ = f2
	goto pR
pu:
	LN = 4
	LO = LM ^ LN
	LP = (al ^ -1) << 2 & LN
	f5 = LL
	bT = bs
	f6 = -4
	goto pv
pw:
	pG = ej
	goto px
pz:
	LR = pG & 254
	jn = pH
	ek = pI
qe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag8 = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	LS = 3855
	LT = 4
	ag9 = int32(int64(ag8&int32(uint32(LS)>>(uint(LT-ek)%32))) | int64(pK<<(uint(ek)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jn))) = uint8(ag9)
	aha = base.B2i32(ek == bT)
	pL = jn - aha
	ahb = int32(*(*uint8)(unsafe.Add(a, uint32(pL))))
	if ek == bT {
		goto qf
	}
	el = ek + f6
qg:
	ahc = int32(int64(ahb&int32(uint32(LS)>>(uint(LT-el)%32))) | int64(pK<<(uint(el)%32)))
	*(*uint8)(unsafe.Add(a, uint32(pL))) = uint8(ahc)
	ahd = base.B2i32(el == bT)
	if el == bT {
		goto qh
	}
	jo = el + f6
qi:
	pM = pL - ahd
	LU = LR - 2
	if LU != 0 {
		LR = LU
		jn = pM
		ek = jo
		goto qe
	}
	if pG&1 == 0 {
		LW = pM
		LX = jo
		goto pD
	}
	jp = pM
	em = jo
	goto pA
qf:
	el = f5
	goto qg
qh:
	jo = f5
	goto qi
pB:
	LV = f5
	goto pC
pE:
	LY = f5
	goto pF
ph:
	pO = pN
	goto pi
pk:
	base.MemoryCopy(m, ec+8, pQ, aF)
	goto pl
pm:
	Md = pO & 252
	f8 = pP
qj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo == 0 {
		goto qk
	}
ql:
	Me = f8 + en
	if eo == 0 {
		goto qm
	}
qn:
	if eo == 0 {
		goto qo
	}
qp:
	if eo == 0 {
		goto qq
	}
qr:
	pR = Me + en + en + en
	Mf = Md - 4
	if Mf != 0 {
		Md = Mf
		f8 = pR
		goto qj
	}
	if L4 == 0 {
		Mk = pR
		goto pr
	}
	Mg = pR
	goto pn
qk:
	base.MemoryCopy(m, f8, ec+8, aF)
	goto ql
qm:
	base.MemoryCopy(m, Me, ec+8, aF)
	goto qn
qo:
	base.MemoryCopy(m, f8+(L0-aF<<(uint(pN)%32)), ec+8, aF)
	goto qp
qq:
	base.MemoryCopy(m, f8+aF*-3, ec+8, aF)
	goto qr
pp:
	base.MemoryCopy(m, pS, ec+8, aF)
	goto pq
ps:
	Mn = int32(uint32(pT)>>3) * al
	goto pt
o9:
	m.StepsLeft = b - 1
	Fn7844(m, d, gN, -1)
	a = m.M
	b = m.StepsLeft
	ahm = m.ExcPending
	if ahm != 0 {
		g = w
		f = x
		goto a
	}
	goto pa
ed:
	ahu = m.G0
	Mu = ahu - 16
	*(*int32)(unsafe.Add(a, uint32(Mu)+11)) = base.I32_rotr(int32(1229209940), int32(24))&16711935 | base.I32_rotr(int32(4456532), int32(8))
	if F == 0 {
		goto bD
	}
	Mv = *(*int32)(unsafe.Add(a, uint32(F)+724))
	if Mv == 0 {
		goto bD
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(F)+728))
	Mx = 5
	gc = Mw + Mv*Mx - Mx
qs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahv = *(*int32)(unsafe.Add(a, uint32(Mu)+11))
	ahw = *(*int32)(unsafe.Add(a, uint32(gc)))
	if ahv == ahw {
		goto qt
	}
	if uint32(Mw) < uint32(gc) {
		gc = gc - 5
		goto qs
	}
bD:
	My = 0
qu:
	if My == 0 {
		goto qv
	}
qw:
	ahF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+439)))
	if ahF != 3 {
		goto ar
	}
	ahG = *(*int32)(unsafe.Add(a, uint32(F)+428))
	ahH = int32(*(*uint16)(unsafe.Add(a, uint32(F)+424)))
	if ahG < ahH {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn7789(m, F, 8539147)
	a = m.M
	b = m.StepsLeft
	ahI = m.ExcPending
	if ahI != 0 {
		g = ba
		f = q
		goto a
	}
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	p6 = Fn7838(m, F)
	a = m.M
	b = m.StepsLeft
	ahJ = m.ExcPending
	if ahJ != 0 {
		g = ba
		f = q
		goto a
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(F)+388))
	if p7 == 1229209940 {
		goto bE
	}
	ahK = *(*int32)(unsafe.Add(a, uint32(F)+216))
	*(*int32)(unsafe.Add(a, uint32(F)+216)) = ahK | 8200
	if p7 != 1229472850 {
		goto qx
	}
	m.StepsLeft = b - 1
	Fn7843(m, F, 0, p6)
	a = m.M
	b = m.StepsLeft
	ahM = m.ExcPending
	if ahM != 0 {
		g = ba
		f = q
		goto a
	}
bF:
	ahO = int32(*(*uint8)(unsafe.Add(a, uint32(F)+216)))
	if ahO&16 == 0 {
		goto ar
	}
	goto ee
qt:
	ahx = int32(*(*uint8)(unsafe.Add(a, uint32(gc+4))))
	My = ahx
	goto qu
qv:
	ahy = int32(*(*uint8)(unsafe.Add(a, uint32(F)+220)))
	if ahy&8 != 0 {
		goto bG
	}
	Mz = 0
	m.StepsLeft = b - 1
	Fn7850(m, F, Mz, Mz)
	a = m.M
	b = m.StepsLeft
	ahz = m.ExcPending
	if ahz != 0 {
		g = ba
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+244)) = 0
	MA = *(*int32)(unsafe.Add(a, uint32(F)+220))
	if MA&8 != 0 {
		goto bG
	}
	MB = 8
	*(*int32)(unsafe.Add(a, uint32(F)+220)) = MA | MB
	ahA = *(*int32)(unsafe.Add(a, uint32(F)+216))
	*(*int32)(unsafe.Add(a, uint32(F)+216)) = ahA | MB
bG:
	ahB = *(*int32)(unsafe.Add(a, uint32(F)+228))
	if ahB == 1229209940 {
		goto qy
	}
qz:
	goto qw
qy:
	M2 = 0
	*(*int64)(unsafe.Add(a, uint32(F)+244)) = M2
	MC = 0
	*(*int32)(unsafe.Add(a, uint32(F)+236)) = MC
	*(*int64)(unsafe.Add(a, uint32(F)+228)) = M2
	ahC = *(*int32)(unsafe.Add(a, uint32(F)+412))
	m.StepsLeft = b - 1
	ahD = Fn7840(m, F, ahC, MC)
	a = m.M
	b = m.StepsLeft
	ahE = m.ExcPending
	if ahE != 0 {
		g = ba
		f = q
		goto a
	}
	goto qz
bE:
	m.StepsLeft = b - 1
	Fn7839(m, F, p6)
	a = m.M
	b = m.StepsLeft
	ahN = m.ExcPending
	if ahN != 0 {
		g = ba
		f = q
		goto a
	}
	goto bF
qx:
	if p7 != 1229278788 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn7843(m, F, 0, p6)
	a = m.M
	b = m.StepsLeft
	ahL = m.ExcPending
	if ahL != 0 {
		g = ba
		f = q
		goto a
	}
	goto bF
eg:
	MG = 256
	if es <= MG {
		goto qA
	}
	MH = es
qB:
	p9 = aa + es<<2 + 3088
	qa = MH - es
qC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qa == 0 {
		MK = MF
		goto av
	}
	MI = 1
	*(*int32)(unsafe.Add(a, uint32(p9))) = MI
	p9 = p9 + 4
	qa = qa - MI
	goto qC
qA:
	MH = MG
	goto qB
G:
	gg = ba
	jJ = er
	C = q
	jK = bV
	gh = aa
	jL = aa
	gi = bV
	gj = er
	gk = f9
	gl = ga
	gm = gb
	gn = p5
	goto T
bV:
	jF = 0
qD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aie = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if uint32(aie) <= uint32(jF) {
		goto G
	}
	MP = jF << 2
	MQ = 0
	qh = MQ
	jG = MQ
qE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aif = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if uint32(qh) < uint32(aif) {
		goto qF
	}
	jF = jF + 1
	goto qD
bU:
	ge = 0
qG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah6 = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if uint32(ah6) <= uint32(ge) {
		goto G
	}
	ML = 2
	MM = 0
	qd = MM
	qe = ML
	qf = MM
qH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah7 = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if !(uint32(qf) < uint32(ah7)) {
		ge = ge + 1
		goto qG
	}
	ah8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	MN = 2
	ah9 = *(*int32)(unsafe.Add(a, uint32(ah8+ge<<(uint(MN)%32))))
	aia = *(*int32)(unsafe.Add(a, uint32(bV+ge<<(uint(ML)%32))))
	qg = aia + qe
	MO = 1
	aib = int32(*(*uint8)(unsafe.Add(a, uint32(qg-MO))))
	aic = int32(*(*uint8)(unsafe.Add(a, uint32(qg-MN))))
	aid = int32(*(*uint8)(unsafe.Add(a, uint32(qg))))
	*(*int32)(unsafe.Add(a, uint32(ah9+qd))) = aib<<8 | aic<<16 | aid
	qd = qd + 4
	qe = qe + 3
	qf = qf + MO
	goto qH
qF:
	aig = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	aih = *(*int32)(unsafe.Add(a, uint32(aig+MP)))
	aii = *(*int32)(unsafe.Add(a, uint32(bV+MP)))
	jH = aii + jG
	aij = int32(*(*uint8)(unsafe.Add(a, uint32(jH+3))))
	aik = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	MR = 1
	ail = int32(*(*uint8)(unsafe.Add(a, uint32(jH+MR))))
	aim = int32(*(*uint8)(unsafe.Add(a, uint32(jH+2))))
	*(*int32)(unsafe.Add(a, uint32(aih+jG))) = (aij^-1)&254<<23 | aik<<16 | ail<<8 | aim
	qh = qh + MR
	jG = jG + 4
	goto qE
bY:
	aiq = *(*int32)(unsafe.Add(a, uint32(aa)))
	air = *(*int32)(unsafe.Add(a, uint32(aiq+MS)))
	ais = *(*int32)(unsafe.Add(a, uint32(bV+MS)))
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(ais+gf))))
	*(*uint8)(unsafe.Add(a, uint32(air+gf))) = uint8(MT)
	*(*int32)(unsafe.Add(a, uint32(MK+MT<<2))) = 0
	gf = gf + 1
	goto bX
bQ:
	*(*int32)(unsafe.Add(a, uint32(C)+260)) = gi
	*(*int32)(unsafe.Add(a, uint32(C)+264)) = gj
	*(*int32)(unsafe.Add(a, uint32(C)+268)) = gk
	*(*int32)(unsafe.Add(a, uint32(C)+276)) = gh
	*(*int32)(unsafe.Add(a, uint32(C)+280)) = gl
	*(*int32)(unsafe.Add(a, uint32(C)+284)) = gm
	aiu = gn & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+275)) = uint8(aiu)
	aiv = *(*int32)(unsafe.Add(a, uint32(C)+32))
	m.StepsLeft = b - 1
	Fn4930(m, aiv)
	a = m.M
	b = m.StepsLeft
	aiw = m.ExcPending
	if aiw != 0 {
		g = gg
		f = C
		goto a
	}
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(C)+264)) = gj
	*(*int32)(unsafe.Add(a, uint32(C)+260)) = gi
	*(*int32)(unsafe.Add(a, uint32(C)+268)) = gk
	*(*int32)(unsafe.Add(a, uint32(C)+276)) = gh
	*(*int32)(unsafe.Add(a, uint32(C)+280)) = gl
	*(*int32)(unsafe.Add(a, uint32(C)+284)) = gm
	aix = gn & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+275)) = uint8(aix)
	m.StepsLeft = b - 1
	Fn4930(m, jJ)
	a = m.M
	b = m.StepsLeft
	aiy = m.ExcPending
	if aiy != 0 {
		g = gg
		f = C
		goto a
	}
	goto bT
bO:
	MU = int32(aiM)
	m.G0 = f
	MV = *(*int32)(unsafe.Add(a, uint32(MU+4)))
	qi = *(*int32)(unsafe.Add(a, uint32(MU)))
	MW = f + 8
	qj = 0
	MX = *(*int32)(unsafe.Add(a, uint32(qi)+4))
	if base.B2i32(MX == qj)|base.B2i32(MW == qj) == qj {
		goto qI
	}
	base.Wasm_trap_unreachable()
	for {
	}
qJ:
	if qk != 0 {
		goto qK
	}
	m.StepsLeft = b - 1
	Fn10404(m, qi, MV)
	a = m.M
	b = m.StepsLeft
	aiK = m.ExcPending
	if aiK != 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
qI:
	aiC = *(*int32)(unsafe.Add(a, uint32(qi)))
	if aiC == MW {
		goto qL
	}
	qk = 0
qM:
	goto qJ
qL:
	qk = MX
	goto qM
qK:
	aiD = *(*int32)(unsafe.Add(a, uint32(f)+284))
	aiE = *(*int32)(unsafe.Add(a, uint32(f)+280))
	aiF = *(*int32)(unsafe.Add(a, uint32(f)+276))
	aiG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+275)))
	aiH = *(*int32)(unsafe.Add(a, uint32(f)+268))
	aiI = *(*int32)(unsafe.Add(a, uint32(f)+264))
	aiJ = *(*int32)(unsafe.Add(a, uint32(f)+260))
	i = g
	c = f
	qm = qk
	Q = aiF
	gp = MV
	l = aiJ
	o = aiI
	p = aiH
	K = aiE
	L = aiD
	c5 = aiG
	goto bH
}
func Fn10355(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cQ, og, gZ, oh, c, g0, g1, d, h, g2, oi, oj, g3, ok, ol, om int32
	var cR, on, oo, cS, am, op, oq, g4, or, os, g5, ot, ou, g6, ov, ow int32
	var g7, ox, oy, g8, oz, oA, g9, oB, ha, hb, oC, oD, k, oE, oF, E int32
	var l, br, hc, P, bs, bt, hd, cT, oG, cU, he, cV, cW, oH, hf, oI int32
	var hg, an, cX, cY, bu, cZ, hh, hi, hj, oJ, hk, hl, hm, hn, ho, c0 int32
	var hp, hq, hr, hs, oK, ht, c1, hu, bv, bw, hv, c2, oL, c3, hw, c4 int32
	var c5, oM, hx, oN, hy, ao, c6, c7, bx, c8, hz, hA, hB, oO, hC, hD int32
	var hE, hF, hG, c9, hH, hI, hJ, hK, oP, hL, da, hM, hN, db, n, oQ int32
	var hO, hP, oR, by, hQ, dc, oS, dd, hR, de, df, oT, oU, hS, oV, ap int32
	var dg, aq, aa, dh, hT, hU, hV, F, ar, di, oW, oX, bz, hW, hX, oY int32
	var oZ, hY, o0, G, dj, dk, hZ, h0, h1, o1, as, o2, o3, g, o4, o5 int32
	var o6, h2, h3, h4, o7, o8, h5, o, bA, bB, h6, dl, o9, dm, h7, dn int32
	var do, pa, h8, pb, h9, at, au, ia, bC, dp, pc, ib, ic, id, ie, dq int32
	var dr, bD, ig, ih, pd, ii, ij, ik, i, H, bE, pe, il, bF, ds, bG int32
	var pf, im, bH, dt, bI, pg, du, bJ, dv, bK, ph, in, io, Q, R, av int32
	var pi, bL, dw, pj, ip, iq, ir, is, dx, it, dy, ab, ac, bM, iu, pk int32
	var iv, iw, aw, pl, pm, bN, bO, dz, dA, ix, iy, iz, dB, iA, iB, pn int32
	var po, pp, dC, dD, iC, iD, iE, dE, iF, iG, pq, pr, ps, dF, dG, iH int32
	var iI, iJ, dH, iK, iL, iM, pt, dI, pu, pv, dJ, dK, iN, iO, iP, dL int32
	var iQ, iR, pw, px, dM, iS, py, pz, pA, pB, iT, pC, I, dN, iU, pD int32
	var pE, iV, dO, pF, pG, dP, pH, dQ, dR, iW, iX, pI, pJ, iY, pK, pL int32
	var iZ, ax, pM, bP, pN, i0, i1, i2, pO, pP, pQ, pR, pS, dS, pT, pU int32
	var pV, pW, pX, pY, pZ, p0, p1, i3, i4, p2, p3, p4, ad, i5, i6, p5 int32
	var dT, dU, bQ, i7, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh int32
	var bR, x, qi, qj, ay, qk, ql, dV, qm, qn, qo, az, dW, qp, qq, i8 int32
	var dX, qr, qs, ae, i9, qt, qu, qv, qw, qx, qy, ja, qz, jb, qA, qB int32
	var qC, qD, jc, qE, qF, qG, qH, qI, qJ, jd, qK, qL, qM, qN, qO, qP int32
	var qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, je, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, jf, q9, ra, rb, rc, jg, rd, jh, re, rf, rg, rh int32
	var ji, ri, rj, af, dY, rk, rl, rm, rn, ro, rp, rq, rr, jj, ag, rs int32
	var jk, jl, rt, jm, ru, J, rv, rw, rx, ry, rz, rA, jn, rB, jo, rC int32
	var jp, rD, jq, rE, jr, rF, js, rG, rH, rI, rJ, rK, jt, ju, rL, jv int32
	var rM, jw, rN, rO, rP, rQ, rR, rS, jx, rT, rU, rV, rW, rX, jy, rY int32
	var jz, rZ, r0, r1, r2, r3, r4, jA, r5, r6, r7, r8, r9, jB, sa, jC int32
	var sb, sc, sd, se, sf, sg, jD, sh, si, sj, sk, jE, sl, sm, jF, sn int32
	var jG, so, sp, sq, sr, ss, st, jH, su, sv, sw, dZ, sx, sy, sz, jI int32
	var jJ, sA, d0, sB, sC, sD, jK, d1, sE, sF, sG, sH, d2, aA, d3, aB int32
	var sI, sJ, jL, sK, sL, jM, jN, jO, sM, d4, sN, sO, d5, d6, sP, sQ int32
	var sR, sS, d7, sT, sU, d8, sV, S, sW, jP, jQ, jR, sX, jS, bS, bT int32
	var jT, d9, sY, ea, jU, eb, ec, sZ, jV, s0, jW, aC, ed, jX, bU, s1 int32
	var jY, bV, jZ, ee, s2, aD, s3, j0, s4, ef, s5, s6, bW, eg, s, s7 int32
	var j1, s8, s9, ta, tb, tc, eh, ei, j2, td, te, aE, j3, j4, j5, j6 int32
	var tf, tg, j7, bX, ej, th, aF, ti, j8, tj, ek, tk, tl, aG, tm, tn int32
	var to, tp, tq, el, em, j9, tr, ts, aH, ka, kb, kc, kd, bY, ke, en int32
	var e, tt, tu, tv, tw, tx, ty, kf, tz, tA, tB, tC, tD, tE, tF, tG int32
	var kg, tH, kh, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU int32
	var tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua int32
	var ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq int32
	var ur, us, ut, uu, uv, uw, ux, ki, uy, uz, kj, uA, uB, uC, uD, uE int32
	var uF, uG, uH, kk, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT int32
	var uU, uV, uW, uX, uY, uZ, kl, u0, u1, km, u2, u3, u4, u5, u6, u7 int32
	var u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, kn, ko, vj, vk, aI int32
	var vl, f, vm, kp, vn, vo, vp, vq, vr, kq, eo, ep, kr, bZ, b0, ks int32
	var eq, vs, er, kt, es, et, vt, ku, vu, kv, aJ, eu, aK, vv, y, p int32
	var vw, vx, vy, vz, kw, vA, vB, kx, aL, vC, vD, ev, ky, vE, vF, vG int32
	var vH, vI, kz, vJ, ew, b1, kA, ex, ey, aM, T, U, vK, kB, kC, vL int32
	var vM, ez, kD, vN, vO, aN, vP, kE, vQ, eA, vR, eB, eC, kF, vS, eD int32
	var kG, kH, vT, vU, b2, kI, vV, eE, aO, eF, vW, vX, vY, t, K, kJ int32
	var vZ, v0, v1, v2, kK, v3, v4, v5, v6, eG, v7, v8, kL, eH, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, eI, eJ, kU, eK, eL, eM, eN, eO, v9, kV int32
	var kW, eP, kX, aP, kY, kZ, wa, eQ, wb, wc, aQ, aR, wd, k0, we, wf int32
	var wg, aS, wh, wi, k1, wj, k2, wk, wl, wm, wn, wo, b3, b4, k3, eR int32
	var wp, eS, k4, eT, eU, wq, k5, wr, k6, aT, eV, eW, ws, wt, k7, aU int32
	var wu, wv, k8, ww, V, b5, k9, la, wx, b6, wy, b7, wz, ah, lb, wA int32
	var eX, eY, lc, eZ, ld, le, wB, wC, e0, lf, lg, wD, wE, lh, wF, b8 int32
	var r, e1, li, wG, lj, L, wH, lk, ai, W, e2, b9, e3, ll, e4, lm int32
	var ln, lo, ca, lp, wI, e5, e6, N, wJ, wK, wL, wM, wN, e7, e8, lq int32
	var wO, lr, ls, wP, e9, lt, fa, lu, fb, fc, fd, z, lv, cb, wQ, lw int32
	var wR, cc, fe, lx, ff, fg, fh, cd, ly, fi, fj, lz, wS, lA, wT, wU int32
	var wV, wW, wX, aV, wY, wZ, fk, lB, w0, w1, aW, w2, lC, w3, fl, w4 int32
	var fm, fn, lD, w5, fo, lE, lF, w6, w7, ce, lG, w8, fp, fq, lH, w9 int32
	var xa, xb, lI, xc, xd, xe, lJ, xf, cf, xg, fr, fs, xh, lK, xi, ft int32
	var xj, cg, u, lL, xk, xl, lM, ch, fu, lN, fv, xm, xn, xo, fw, lO int32
	var fx, xp, xq, lP, xr, fy, fz, xs, xt, xu, lQ, fA, xv, xw, xx, xy int32
	var xz, lR, xA, fB, xB, xC, lS, xD, xE, fC, xF, xG, xH, xI, xJ, xK int32
	var xL, xM, xN, lT, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ int32
	var x0, x1, x2, x3, x4, lU, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye int32
	var yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, lV, ci, aX, fD int32
	var lW, yr, fE, lX, lY, aY, ys, fF, aZ, yt, lZ, fG, l1, cj, a0, fH int32
	var l2, yu, fI, l3, l4, a1, yv, fJ, a2, yw, l5, fK, l6, ck, a3, fL int32
	var l7, yx, fM, l8, l9, a4, yy, fN, a5, yz, ma, fO, yA, yB, yC, yD int32
	var yE, yF, yG, yH, yI, yJ, yK, mb, yL, yM, yN, fP, yO, cl, yP, yQ int32
	var a6, fQ, cm, aj, a7, ak, yR, cn, yS, co, yT, yU, yV, mc, md, me int32
	var mf, mg, yW, yX, mh, yY, cp, mi, fR, fS, mj, mk, ml, yZ, y0, mm int32
	var fT, y1, y2, y3, y4, y5, y6, cq, fU, cr, cs, ct, a8, y7, O, y8 int32
	var fV, y9, mn, fW, za, mo, fX, zb, mp, fY, fZ, f0, f1, mq, zc, mr int32
	var zd, ms, ze, zf, zg, mt, a9, mu, mv, f2, cu, A, cv, mw, zh, zi int32
	var zj, mx, my, mz, zk, mA, mB, mC, zl, mD, mE, mF, zm, f3, zn, zo int32
	var zp, mG, zq, mH, mI, zr, f4, zs, zt, zu, mJ, zv, mK, zw, zx, zy int32
	var zz, zA, zB, mL, zC, zD, zE, zF, mM, zG, mN, zH, zI, zJ, zK, zL int32
	var zM, mO, zN, zO, zP, zQ, mP, zR, mQ, zS, zT, zU, zV, zW, zX, mR int32
	var zY, zZ, z0, z1, mS, z2, mT, z3, z4, z5, z6, z7, z8, mU, z9, Aa int32
	var Ab, f5, Ac, Ad, Ae, cw, f6, Af, mV, Ag, mW, mX, Ah, ba, Ai, mY int32
	var Aj, Ak, cx, f7, Al, mZ, Am, m0, An, cy, m1, Ao, Ap, Aq, Ar, cz int32
	var cA, f8, As, At, Au, m2, m3, m4, m5, Av, m6, Aw, Ax, cB, B, f9 int32
	var Ay, ga, Az, gb, AA, m7, AB, bb, m8, m9, na, AC, gc, bc, AD, nb int32
	var AE, AF, cC, C, gd, AG, ge, AH, gf, AI, nc, AJ, bd, nd, ne, AK int32
	var q, AL, gg, AM, nf, gh, AN, ng, gi, AO, nh, ni, AP, AQ, nj, cD int32
	var be, gj, nk, AR, gk, nl, nm, bf, AS, gl, bg, AT, nn, gm, cE, no int32
	var AU, np, gn, gp, gq, AV, nq, nr, cF, AW, X, gr, ns, AX, gs, nt int32
	var nu, bh, AY, gt, bi, AZ, nv, gu, gv, A0, nw, cG, bj, gw, nx, A1 int32
	var gx, ny, nz, bk, A2, gy, bl, A3, nA, gz, A4, A5, A6, cH, gA, A7 int32
	var nB, nC, bm, A8, Y, gB, nD, A9, gC, nE, nF, bn, Ba, gD, bo, Bb int32
	var nG, gE, al, nH, Bc, Z, gF, nI, Bd, gG, nJ, nK, bp, Be, gH, bq int32
	var Bf, nL, gI, nM, j, gJ, gK, nN, nO, cI, Bg, cJ, nP, Bh, Bi, nQ int32
	var nR, nS, nT, nU, Bj, Bk, Bl, Bm, cK, Bn, Bo, Bp, Bq, Br, Bs, Bt int32
	var Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC, BD, BE, cL, cM, gL, BF, BG int32
	var gM, BH, BI, gN, nV, BJ, BK, BL, BM, BN, BO, nW, BP, BQ, gO, nX int32
	var nY, nZ, v, D, n0, cN, gP, gQ, cO, BR, cP, BS, BT, n1, BU, BV int32
	var gR, gS, BW, BX, BY, BZ, n2, B0, B1, B2, B3, B4, B5, B6, n3, n4 int32
	var B7, B8, n5, B9, Ca, Cb, Cc, Cd, n6, n7, gT, n8, gU, n9, Ce, gV int32
	var Cf, Cg, Ch, gW int32
	var gX, w, oa, ob, oc, od, Ci, Cj, Ck, Cl, Cm, Cn, Co, gY, Cp, oe int64
	var Cq, of, Cr, Cs, Ct, Cu, Cv, Cw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = on, op, oq, os, ou, ow, oy, oA, o2, o5, pP, pR, qw, qE, qG, qI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qK, qM, qO, qQ, qS, qU, qW, qY, q1, q3, q5, q7, q9, rb, rf, rn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sk, sD, sL, s8, tt, tv, tx, tz, tB, tD, tF, tJ, tL, tN, tP, tR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tT, tV, tX, tZ, t1, t3, t5, t7, t9, ub, ud, uf, uh, uj, ul, un
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = up, ur, ut, uy, uA, uC, uE, uG, uI, uK, uM, uO, uQ, uS, uU, uW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uY, u0, u2, u4, u6, u8, va, vc, ve, vh, vj, vo, vq, vP, vV, vX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v0, wb, wf, wM, wU, wW, w2, w8, xm, xn, xp, xq, xs, xt, xv, yq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ys, yv, yy, yF, yW, yZ, zf, AS, AY, A2, Ba, Be, Bh, Bk, BP
	cQ = 0
	og = m.G0
	gZ = og - 4528
	m.G0 = gZ
	oh = l0
	c = gZ
	g0 = -1
	g1 = cQ
	d = cQ
	h = cQ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g0 != 1 {
		goto aH
	}
	nZ = g1
	v = d
	D = h
aI:
	if nZ != 0 {
		n2 = -1
		goto F
	}
	n0 = 0
	cN = n0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN == 2 {
		n2 = n0
		goto F
	}
	gP = cN * 84
	gQ = gP + 11736424
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if cO != 0 {
		goto aL
	}
	cN = cN + 1
	goto aJ
r:
	m.G0 = c + 4528
	m.StepsLeft = b
	return gW
aM:
	gW = -1
	goto r
a:
	Cd = int32(m.ExcTag)
	Cw = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Cd == 0 {
		goto aN
	}
	m.ExcPending = 1
aO:
	m.StepsLeft = b
	return 0
G:
	goto aM
aH:
	g2 = 0
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(g2)
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(g2)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	gX = 0
	*(*int64)(unsafe.Add(a, _consts[36])) = gX
	*(*int64)(unsafe.Add(a, _consts[37])) = gX
	*(*int64)(unsafe.Add(a, _consts[38])) = gX
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn1355(m)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	oj = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if oj != 0 {
		gW = 0
		goto r
	}
	base.MemoryCopy(m, int32(12623688), oh, int32(148))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	g3 = 0
	base.MemoryFill(m, int32(12623520), g3, int32(36))
	m.StepsLeft = b - 1
	Fn4504(m, 12623556, 8, g3, 1)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12623600, 8, 0, 1)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12623644, 8, 499, 1)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 500
	cR = 0
	base.MemoryFill(m, int32(12725752), cR, int32(408))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	on = 12725924
	oo = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(oo)
	*(*int32)(unsafe.Add(a, _consts[42])) = cR
	*(*int32)(unsafe.Add(a, _consts[43])) = 8
	*(*int32)(unsafe.Add(a, _consts[44])) = cR
	*(*int64)(unsafe.Add(a, _consts[45])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	cS = 1
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(cS)
	w = 0
	*(*int64)(unsafe.Add(a, _consts[47])) = w
	*(*int64)(unsafe.Add(a, _consts[48])) = w
	*(*int64)(unsafe.Add(a, _consts[49])) = w
	*(*int64)(unsafe.Add(a, _consts[50])) = w
	*(*int64)(unsafe.Add(a, _consts[51])) = w
	*(*int64)(unsafe.Add(a, _consts[52])) = w
	*(*int64)(unsafe.Add(a, _consts[53])) = w
	*(*int64)(unsafe.Add(a, _consts[54])) = w
	*(*int64)(unsafe.Add(a, _consts[55])) = w
	*(*int32)(unsafe.Add(a, _consts[56])) = cS
	am = 0
	*(*uint16)(unsafe.Add(a, _consts[57])) = uint16(am)
	*(*int32)(unsafe.Add(a, _consts[58])) = am
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	op = 12620668
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(cS)
	*(*int32)(unsafe.Add(a, _consts[61])) = am
	*(*int32)(unsafe.Add(a, _consts[62])) = 4
	*(*int32)(unsafe.Add(a, _consts[63])) = am
	*(*int64)(unsafe.Add(a, _consts[64])) = w
	oq = 12620696
	g4 = 0
	or = 1
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(or)
	*(*int32)(unsafe.Add(a, _consts[66])) = g4
	*(*int32)(unsafe.Add(a, _consts[67])) = 4
	*(*int32)(unsafe.Add(a, _consts[68])) = g4
	*(*int64)(unsafe.Add(a, _consts[69])) = 0
	os = 12620724
	g5 = 0
	ot = 1
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(ot)
	*(*int32)(unsafe.Add(a, _consts[71])) = g5
	*(*int32)(unsafe.Add(a, _consts[72])) = 4
	*(*int32)(unsafe.Add(a, _consts[73])) = g5
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	ou = 12620752
	g6 = 0
	ov = 1
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(ov)
	*(*int32)(unsafe.Add(a, _consts[76])) = g6
	*(*int32)(unsafe.Add(a, _consts[77])) = 4
	*(*int32)(unsafe.Add(a, _consts[78])) = g6
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	ow = 12620780
	g7 = 0
	ox = 1
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(ox)
	*(*int32)(unsafe.Add(a, _consts[81])) = g7
	*(*int32)(unsafe.Add(a, _consts[82])) = 4
	*(*int32)(unsafe.Add(a, _consts[83])) = g7
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	oy = 12620808
	g8 = 0
	oz = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(oz)
	*(*int32)(unsafe.Add(a, _consts[86])) = g8
	*(*int32)(unsafe.Add(a, _consts[87])) = 4
	*(*int32)(unsafe.Add(a, _consts[88])) = g8
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	oA = 12620836
	g9 = 0
	oB = 1
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(oB)
	*(*int32)(unsafe.Add(a, _consts[91])) = g9
	*(*int32)(unsafe.Add(a, _consts[92])) = 4
	*(*int32)(unsafe.Add(a, _consts[93])) = g9
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	ha = -1
	*(*int32)(unsafe.Add(a, _consts[95])) = ha
	*(*int32)(unsafe.Add(a, _consts[96])) = ha
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 6025
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 6026
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 6027
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 6028
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 6029
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 6030
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 6031
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 6032
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 6033
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 6034
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 6035
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 6036
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 6037
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 6038
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 6039
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	hb = 0
	oC = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if oC == hb {
		goto aP
	}
aQ:
	k = c + 204
	oE = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, _consts[98])) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, _consts[99])) = oF
	E = m.G0
	l = E + -64
	m.G0 = l
	br = int32(*(*int16)(unsafe.Add(a, _consts[100])))
	if br != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 28
	P = -1
c:
	*(*int32)(unsafe.Add(a, _consts[102])) = P
	bs = 8647002
	bt = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hd = Fn10588(m, bs, 61)
	a = m.M
	b = m.StepsLeft
	if bs == hd {
		goto aS
	}
	cT = hd - bs
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[103]))))
	if oG != 0 {
		an = bt
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, _consts[104]))
	if cU == 0 {
		an = bt
		goto i
	}
	he = *(*int32)(unsafe.Add(a, uint32(cU)))
	if he == 0 {
		an = bt
		goto i
	}
	cV = he
	cW = cU + 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oH = Fn10598(m, bs, cV, cT)
	a = m.M
	b = m.StepsLeft
	if oH == 0 {
		goto aU
	}
aV:
	hg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if hg != 0 {
		cV = hg
		cW = cW + 4
		goto aT
	}
	an = bt
i:
	cX = an
aW:
	if cX == 0 {
		goto H
	}
	cY = cX
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = cY + 1
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	hh = cZ & 255
	if base.B2i32(hh == 32)|base.B2i32(4294967290 < uint32(cZ-14)) != 0 {
		cY = bu
		goto aX
	}
	hi = 1
	switch hh - 43 {
	case 0:
		hj = hi
		goto I
	default:
	case 2:
		goto aY
	}
	hk = bu - 1
	hl = cZ
	hm = hi
aZ:
	hn = 0
	ho = hl - 48
	if uint32(ho) <= 9 {
		goto a0
	}
	c1 = hn
a1:
	if hm != 0 {
		goto a2
	}
	hu = c1
a3:
	if hu != 0 {
		goto H
	}
	bv = 8647017
	bw = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hv = Fn10588(m, bv, 61)
	a = m.M
	b = m.StepsLeft
	if bv == hv {
		goto a4
	}
	c2 = hv - bv
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[105]))))
	if oL != 0 {
		ao = bw
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[104]))
	if c3 == 0 {
		ao = bw
		goto j
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c3)))
	if hw == 0 {
		ao = bw
		goto j
	}
	c4 = hw
	c5 = c3 + 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oM = Fn10598(m, bv, c4, c2)
	a = m.M
	b = m.StepsLeft
	if oM == 0 {
		goto a6
	}
a7:
	hy = *(*int32)(unsafe.Add(a, uint32(c5)))
	if hy != 0 {
		c4 = hy
		c5 = c5 + 4
		goto a5
	}
	ao = bw
j:
	c6 = ao
a8:
	if c6 != 0 {
		goto a9
	}
	hN = hb
ba:
	db = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(304)))
	m.StepsLeft = b - 1
	n = Fn10607(m, db)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto J
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	hO = 0
	if base.B2i32(oQ&3 == hO)|base.B2i32(db == hO) != 0 {
		goto J
	}
	base.MemoryFill(m, n, int32(0), db)
J:
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = -1
	*(*int64)(unsafe.Add(a, uint32(n)+148)) = 9223372034707292159
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*int32)(unsafe.Add(a, _consts[106])) = n
	if hN == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(n)+216)) = 2818
	*(*int32)(unsafe.Add(a, uint32(n)+212)) = 2819
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = 2814
	m.StepsLeft = b - 1
	hP = Fn10607(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+228)) = hP
	m.StepsLeft = b - 1
	Fn4504(m, hP, 1024, 0, 1)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
b:
	m.G0 = l - -64
	pC = m.G0
	I = pC - 4096
	m.G0 = I
	dN = *(*int32)(unsafe.Add(a, _consts[107]))
	if I == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	pD = Fn10596(m, dN)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(pD+1) {
		goto bd
	}
	m.StepsLeft = b - 1
	pE = Fn10590(m, I, dN)
	a = m.M
	b = m.StepsLeft
	iV = pE
be:
	dO = iV
K:
	if dO == 0 {
		goto bf
	}
bg:
	m.StepsLeft = b - 1
	pG = Fn10596(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[108])) = pG
	dP = 0
	m.StepsLeft = b - 1
	pH = Fn10596(m, I)
	a = m.M
	b = m.StepsLeft
	dQ = pH + 1
	m.StepsLeft = b - 1
	dR = Fn10607(m, dQ)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(dR == dP)|base.B2i32(dQ == dP) == dP {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, _consts[109])) = dR
	m.G0 = I + 4096
	iW = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[110])) = iW
	m.StepsLeft = b - 1
	iX = Fn4978(m, iW+1)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = iX
	pJ = *(*int32)(unsafe.Add(a, _consts[108]))
	iY = pJ + 1
	if iY != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[112])) = 120
	*(*int64)(unsafe.Add(a, _consts[113])) = 0
	base.MemoryFill(m, int32(12624336), int32(0), int32(4096))
	pL = m.G0
	iZ = 16
	ax = pL - iZ
	m.G0 = ax
	pM = m.G0
	bP = pM - iZ
	m.G0 = bP
	pN = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	i0 = Fn10427(m, pN, 1, bP+8)
	a = m.M
	b = m.StepsLeft
	if i0 != 0 {
		goto bl
	}
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = i1
	ob = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	oc = 1000000000
	od = base.I64_div_u_s(ob, oc)
	*(*int64)(unsafe.Add(a, uint32(ax))) = od
	Ci = ob - od*oc
	*(*uint32)(unsafe.Add(a, uint32(ax)+8)) = uint32(Ci)
	i2 = i1
bm:
	m.G0 = bP + 16
	if i2 == 0 {
		goto bn
	}
	pO = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	pP = Fn10561(m, 8738418, 59, 1, pO)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	oD = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(oD)
	goto aQ
aR:
	if -2 < br {
		goto bo
	}
	switch br&255 - 1 {
	case 0:
		hc = 200809
		goto bp
	case 1:
		goto bq
	default:
	case 3:
		goto br
	case 5, 6:
		goto bs
	case 9:
		goto bt
	case 10:
		goto bu
	}
bo:
	hc = br
bp:
	P = hc
	goto c
bt:
	P = 0
	goto c
bs:
	P = 1
	goto c
bu:
	P = 2147483647
	goto c
br:
	P = 65536
	goto c
bq:
	P = 131072
	goto c
H:
	by = 8627593
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hQ = Fn10588(m, by, 61)
	a = m.M
	b = m.StepsLeft
	if by == hQ {
		goto e
	}
	dc = hQ - by
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[116]))))
	if oS != 0 {
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, _consts[104]))
	if dd == 0 {
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hR == 0 {
		goto e
	}
	de = hR
	df = dd + 4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oT = Fn10598(m, by, de, dc)
	a = m.M
	b = m.StepsLeft
	if oT == 0 {
		goto bw
	}
bx:
	hS = *(*int32)(unsafe.Add(a, uint32(df)))
	if hS != 0 {
		de = hS
		df = df + 4
		goto bv
	}
e:
	oV = m.G0
	ap = oV - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	dg = 2097168
	m.StepsLeft = b - 1
	aq = Fn10607(m, 4194332)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		as = 0
		goto by
	}
	aa = aq - 8
	if aq&2097151 == 0 {
		goto bz
	}
	dh = aq - 4
	hT = *(*int32)(unsafe.Add(a, uint32(dh)))
	hU = (aq+2097151)&-2097152 - 8
	if uint32(hU-aa) <= 15 {
		goto bA
	}
	hV = 0
bB:
	F = hU + hV
	ar = F - aa
	di = hT&-8 - ar
	if hT&3 == 0 {
		goto bC
	}
	oX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = 1
	hW = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = di | oX&bz | hW
	hX = F + di
	oY = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = oY | bz
	oZ = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ar | oZ&bz | hW
	hY = aa + ar
	o0 = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	*(*int32)(unsafe.Add(a, uint32(hY)+4)) = o0 | bz
	m.StepsLeft = b - 1
	Fn10611(m, aa, ar)
	a = m.M
	b = m.StepsLeft
	G = F
L:
	dj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dj&3 == 0 {
		goto M
	}
	dk = dj & -8
	if uint32(dk) <= 2097184 {
		goto M
	}
	hZ = 1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dg | dj&hZ | 2
	h0 = dk - dg
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117]))) = h0 | 3
	h1 = G + dk
	o1 = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = o1 | hZ
	m.StepsLeft = b - 1
	Fn10611(m, G+dg, h0)
	a = m.M
	b = m.StepsLeft
M:
	as = G + 8
by:
	o2 = base.B2i32(as == 0)
	if as == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = as
bD:
	o3 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.G0 = ap + 16
	if as == 0 {
		goto bE
	}
	g = o3
bF:
	if g == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(g)+432)) = 1073741825
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = 1
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 4294967807
	oa = 0
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = oa
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(g)+204)) = 9007199256838144
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = oa
	h3 = g - -64
	*(*int32)(unsafe.Add(a, uint32(g))) = h3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = g
	h4 = g + 320
	base.MemoryFill(m, h4, h2, int32(48))
	o7 = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	m.T0[o7].(func(*base.Module, int32, int32, int32))(m, h4, g+80, 4)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	h5 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+228)) = uint8(h5)
	*(*int64)(unsafe.Add(a, uint32(g)+220)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+212)) = 9223372034707292159
	*(*int32)(unsafe.Add(a, uint32(g)+232)) = h5
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 0
	o = h3
bH:
	*(*int32)(unsafe.Add(a, _consts[106])) = o
	bA = 8638849
	bB = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h6 = Fn10588(m, bA, 61)
	a = m.M
	b = m.StepsLeft
	if bA == h6 {
		goto bI
	}
	dl = h6 - bA
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[118]))))
	if o9 != 0 {
		at = bB
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, _consts[104]))
	if dm == 0 {
		at = bB
		goto k
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if h7 == 0 {
		at = bB
		goto k
	}
	dn = h7
	do = dm + 4
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pa = Fn10598(m, bA, dn, dl)
	a = m.M
	b = m.StepsLeft
	if pa == 0 {
		goto bK
	}
bL:
	h9 = *(*int32)(unsafe.Add(a, uint32(do)))
	if h9 != 0 {
		dn = h9
		do = do + 4
		goto bJ
	}
	at = bB
k:
	au = at
bM:
	if au == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ia = Fn10596(m, au)
	a = m.M
	b = m.StepsLeft
	bC = au
	dp = ia
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ib = pc - 9
	if int32(1)<<(uint(ib)%32)&8388611 != 0 {
		goto bO
	}
	ic = 0
bP:
	if ic != 0 {
		goto bQ
	}
	ie = au + ia
	dq = ie
	dr = dp
	bD = 0 - ie
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr == 0 {
		goto b
	}
	ig = 1
	ih = dq - ig
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	ii = pd - 9
	ij = 0
	if base.B2i32(23 < uint32(ii))|base.B2i32(ig<<(uint(ii)%32)&8388611 == ij) == ij {
		goto bS
	}
	i = bC
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0 - bD - i
	bE = 0
	if base.B2i32(i&3 == bE)|base.B2i32(H == bE) == bE {
		goto bU
	}
	Q = i
	R = H
	av = base.B2i32(H != bE)
l:
	if av == 0 {
		goto N
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(61 == pi)|base.B2i32(uint32(R) < 4) == 0 {
		goto bV
	}
	it = Q
	dy = R
bW:
	if dy == 0 {
		goto N
	}
	ab = it
	ac = dy
f:
	bM = ab
	iu = ac
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if 61 == pk {
		goto bY
	}
	iv = 1
	iw = iu - iv
	if iw != 0 {
		bM = bM + iv
		iu = iw
		goto bX
	}
N:
	aw = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = aw
	if aw == 0 {
		goto b0
	}
	bN = aw + 1
	bO = aw - i
	switch bO - 7 {
	case 0:
		goto b1
	case 1, 2, 3:
		goto d
	case 4:
		goto b2
	case 5:
		goto b3
	default:
	}
	if bO != 27 {
		goto d
	}
	dJ = i
	dK = 8483513
	iN = 27
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if iO == iP {
		goto b5
	}
	iR = iO - iP
b6:
	if iR != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	pw = Fn10579(m, bN, E+-4, 0)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+233)) = uint8(base.B2i32(pw != 0))
s:
	dM = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if dq == dM {
		goto b7
	}
	iS = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	if iS == 44 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = bO
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = iS
	py = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	Fn10554(m, py, 8758809, E+-32)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto b
aS:
	cX = 0
	goto aW
b9:
	an = hf + 1
	goto i
aU:
	hf = cV + cT
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	if oI == 61 {
		goto b9
	}
	goto aV
I:
	oJ = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	hk = bu
	hl = oJ
	hm = hj
	goto aZ
aY:
	hj = 0
	goto I
a0:
	c0 = hk + 1
	hp = ho
	hq = hn
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = 10
	hs = hq*hr - hp
	oK = int32(*(*int8)(unsafe.Add(a, uint32(c0))))
	ht = oK - 48
	if uint32(ht) < uint32(hr) {
		c0 = c0 + 1
		hp = ht
		hq = hs
		goto ca
	}
	c1 = hs
	goto a1
a2:
	hu = 0 - c1
	goto a3
a4:
	c6 = 0
	goto a8
cb:
	ao = hx + 1
	goto j
a6:
	hx = c4 + c2
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	if oN == 61 {
		goto cb
	}
	goto a7
a9:
	c7 = c6
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = c7 + 1
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	hz = c8 & 255
	if base.B2i32(hz == 32)|base.B2i32(4294967290 < uint32(c8-14)) != 0 {
		c7 = bx
		goto cc
	}
	hA = 1
	switch hz - 43 {
	case 0:
		hB = hA
		goto O
	default:
	case 2:
		goto cd
	}
	hC = bx - 1
	hD = c8
	hE = hA
ce:
	hF = 0
	hG = hD - 48
	if uint32(hG) <= 9 {
		goto cf
	}
	da = hF
cg:
	if hE != 0 {
		goto ch
	}
	hM = da
ci:
	hN = base.B2i32(hM != 0)
	goto ba
O:
	oO = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	hC = bx
	hD = oO
	hE = hB
	goto ce
cd:
	hB = 0
	goto O
cf:
	c9 = hC + 1
	hH = hG
	hI = hF
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = 10
	hK = hI*hJ - hH
	oP = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	hL = oP - 48
	if uint32(hL) < uint32(hJ) {
		c9 = c9 + 1
		hH = hL
		hI = hK
		goto cj
	}
	da = hK
	goto cg
ch:
	hM = 0 - da
	goto ci
bb:
	*(*int32)(unsafe.Add(a, uint32(n)+216)) = 2816
	*(*int32)(unsafe.Add(a, uint32(n)+212)) = 2815
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = 2817
	goto b
bw:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(de+dc))))
	if oU == 61 {
		goto e
	}
	goto bx
bz:
	G = aa
	goto L
bA:
	hV = 2097152
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = di
	oW = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(F))) = oW + ar
	G = F
	goto L
bE:
	g = 0
	goto bF
bG:
	o4 = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	o5 = Fn10561(m, 8737215, 22, 1, o4)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	o = 0
	goto bH
bI:
	au = 0
	goto bM
ck:
	at = h8 + 1
	goto k
bK:
	h8 = dn + dl
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if pb == 61 {
		goto ck
	}
	goto bL
bO:
	ic = base.B2i32(uint32(ib) <= 23)
	goto bP
bQ:
	id = 1
	bC = bC + id
	dp = dp - id
	goto bN
bS:
	ik = 1
	dq = ih
	dr = dr - ik
	bD = bD + ik
	goto bR
b7:
	*(*int32)(unsafe.Add(a, uint32(o)+224)) = 2820
	*(*int32)(unsafe.Add(a, uint32(o)+220)) = 2821
	*(*int32)(unsafe.Add(a, uint32(o)+216)) = 2822
	*(*int32)(unsafe.Add(a, uint32(o)+212)) = 2823
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = 2824
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto b
bU:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if pe == 61 {
		goto cl
	}
	il = 1
	bF = H - il
	ds = 0
	bG = i + il
	if base.B2i32(bG&3 == ds)|base.B2i32(bF == ds) != 0 {
		Q = bG
		R = bF
		av = base.B2i32(bF != ds)
		goto l
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if pf == 61 {
		ab = bG
		ac = bF
		goto f
	}
	im = 2
	bH = H - im
	dt = 0
	bI = i + im
	if base.B2i32(bI&3 == dt)|base.B2i32(bH == dt) != 0 {
		Q = bI
		R = bH
		av = base.B2i32(bH != dt)
		goto l
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if pg == 61 {
		ab = bI
		ac = bH
		goto f
	}
	du = 3
	bJ = H - du
	dv = 0
	bK = i + du
	if base.B2i32(bK&du == dv)|base.B2i32(bJ == dv) != 0 {
		Q = bK
		R = bJ
		av = base.B2i32(bJ != dv)
		goto l
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ph == 61 {
		ab = bK
		ac = bJ
		goto f
	}
	in = 4
	io = H - in
	Q = i + in
	R = io
	av = base.B2i32(io != 0)
	goto l
cl:
	ab = i
	ac = H
	goto f
bV:
	bL = Q
	dw = R
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bL)))
	ip = pj ^ 1027423549
	iq = -2139062144
	if (16843008-ip|ip)&iq != iq {
		ab = bL
		ac = dw
		goto f
	}
	ir = 4
	is = bL + ir
	dx = dw - ir
	if 3 < uint32(dx) {
		bL = is
		dw = dx
		goto cm
	}
	it = is
	dy = dx
	goto bW
bY:
	aw = bM
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - (i + bD)
	pl = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	Fn10554(m, pl, 8758742, l)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	goto b
b8:
	iT = dM + 1
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = iT
	i = iT
	goto bT
d:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bO
	pA = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	Fn10554(m, pA, 8757266, E+-48)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	goto b
b1:
	dF = i
	dG = 8529429
	iH = 7
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if iI == iJ {
		goto co
	}
	iL = iI - iJ
cp:
	if iL != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	iM = Fn10579(m, bN, E+-4, 0)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	dI = iM & 255
	if (dI+7)&504 == dI {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = dI
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = 8
	pu = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	Fn10554(m, pu, 8737959, E+-16)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	goto b
b2:
	dC = i
	dD = 8561853
	iC = 11
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if iD == iE {
		goto cs
	}
	iG = iD - iE
ct:
	if iG != 0 {
		goto d
	}
	pq = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+230)) = uint8(pq)
	m.StepsLeft = b - 1
	pr = Fn10579(m, bN, E+-4, 0)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+231)) = uint8(pr)
	goto s
b3:
	dz = i
	dA = 8605226
	ix = 12
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if iy == iz {
		goto cv
	}
	iB = iy - iz
cw:
	if iB != 0 {
		goto d
	}
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+228)) = uint8(pn)
	m.StepsLeft = b - 1
	po = Fn10579(m, bN, E+-4, 0)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+229)) = uint8(po)
	goto s
cv:
	dB = 1
	iA = ix - dB
	if iA != 0 {
		dz = dz + dB
		dA = dA + dB
		ix = iA
		goto cu
	}
	iB = 0
	goto cw
cs:
	dE = 1
	iF = iC - dE
	if iF != 0 {
		dC = dC + dE
		dD = dD + dE
		iC = iF
		goto cr
	}
	iG = 0
	goto ct
co:
	dH = 1
	iK = iH - dH
	if iK != 0 {
		dF = dF + dH
		dG = dG + dH
		iH = iK
		goto cn
	}
	iL = 0
	goto cp
cq:
	*(*uint8)(unsafe.Add(a, uint32(o)+232)) = uint8(iM)
	goto s
b5:
	dL = 1
	iQ = iN - dL
	if iQ != 0 {
		dJ = dJ + dL
		dK = dK + dL
		iN = iQ
		goto b4
	}
	iR = 0
	goto b6
bc:
	m.StepsLeft = b - 1
	iU = Fn10592(m, dN)
	a = m.M
	b = m.StepsLeft
	if iU != 0 {
		iV = iU
		goto be
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 48
	dO = 0
	goto K
bd:
	*(*int32)(unsafe.Add(a, _consts[101])) = 68
	dO = 0
	goto K
bf:
	pF = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(pF)
	goto bg
bh:
	base.MemoryCopy(m, dR, I, dQ)
	goto bi
bj:
	pK = *(*int32)(unsafe.Add(a, _consts[109]))
	base.MemoryCopy(m, iX, pK, iY)
	goto bk
cx:
	pR = 12712716
	pS = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(pS)
	*(*int32)(unsafe.Add(a, _consts[120])) = 1721
	*(*int32)(unsafe.Add(a, _consts[121])) = 104
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	*(*int64)(unsafe.Add(a, _consts[123])) = 0
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = dS
	*(*int32)(unsafe.Add(a, _consts[125])) = dS
	*(*int32)(unsafe.Add(a, _consts[126])) = dS
	pT = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[127])) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[128])) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, _consts[129])) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, _consts[130])) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, _consts[131])) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, _consts[132])) = pY
	pZ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, _consts[133])) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, _consts[134])) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, _consts[135])) = p1
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if i3 != 0 {
		goto cy
	}
	i4 = 2745
cz:
	*(*int32)(unsafe.Add(a, _consts[136])) = i4
	*(*int32)(unsafe.Add(a, _consts[137])) = 1719
	*(*int32)(unsafe.Add(a, _consts[138])) = 1720
	*(*int32)(unsafe.Add(a, _consts[139])) = 2746
	*(*int32)(unsafe.Add(a, _consts[140])) = 2747
	p2 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, _consts[141])) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, _consts[142])) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, _consts[143])) = p4
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = ad
	*(*int32)(unsafe.Add(a, _consts[145])) = ad
	*(*int32)(unsafe.Add(a, _consts[146])) = ad
	*(*int32)(unsafe.Add(a, _consts[147])) = 10373232
	i5 = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(i5)
	*(*int32)(unsafe.Add(a, _consts[149])) = 10387184
	i6 = 8742695
	m.StepsLeft = b - 1
	p5 = Fn10596(m, i6)
	a = m.M
	b = m.StepsLeft
	dT = p5 + i5
	m.StepsLeft = b - 1
	dU = Fn10607(m, dT)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(dU == ad)|base.B2i32(dT == ad) == ad {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, _consts[150])) = 50
	*(*int32)(unsafe.Add(a, _consts[151])) = dU
	bQ = 44
	m.StepsLeft = b - 1
	i7 = Fn10607(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[152])) = i7
	m.StepsLeft = b - 1
	p6 = Fn10607(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[153])) = p6
	m.StepsLeft = b - 1
	p7 = Fn10607(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[154])) = p7
	m.StepsLeft = b - 1
	p8 = Fn10607(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[155])) = p8
	m.StepsLeft = b - 1
	Fn4504(m, i7, 1024, 157, 1)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	qa = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	Fn4504(m, qa, 64, 2748, 1)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	qc = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	Fn4504(m, qc, 8, 2749, 1)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	Fn4504(m, qe, 128, 2750, 1)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12622680, 32, 2751, 1)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12620148, 64, 5, 1)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	bR = 1
	*(*int32)(unsafe.Add(a, _consts[156])) = bR
	x = 0
	base.MemoryFill(m, int32(12628432), x, int32(64))
	base.MemoryFill(m, int32(12622540), x, int32(140))
	*(*int32)(unsafe.Add(a, _consts[157])) = x
	*(*int32)(unsafe.Add(a, _consts[158])) = 4
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(bR)
	*(*int32)(unsafe.Add(a, _consts[160])) = x
	*(*int64)(unsafe.Add(a, _consts[161])) = 0
	*(*int32)(unsafe.Add(a, _consts[162])) = x
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(x)
	*(*int32)(unsafe.Add(a, _consts[164])) = 30711
	qi = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[166])) = qi<<2 - bR
	qj = m.G0
	ay = qj - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, _consts[167])) = 2761
	*(*int32)(unsafe.Add(a, _consts[168])) = 2762
	*(*int32)(unsafe.Add(a, _consts[169])) = 2763
	*(*int32)(unsafe.Add(a, _consts[170])) = x
	*(*int32)(unsafe.Add(a, _consts[171])) = x
	m.StepsLeft = b - 1
	Fn4504(m, 12714056, 1024, 2764, bR)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4516(m, 12714056)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = 2765
	*(*int32)(unsafe.Add(a, _consts[173])) = 2766
	*(*int32)(unsafe.Add(a, _consts[174])) = 2767
	m.StepsLeft = b - 1
	dV = Fn4492(m, 8762000, 0, 1)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = dV
	qn = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = qn | 512
	qo = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+15)) = uint8(qo)
	az = x
	dW = 12714112
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 256 {
		goto cD
	}
	*(*uint8)(unsafe.Add(a, uint32(ay)+14)) = uint8(az)
	i8 = 1
	m.StepsLeft = b - 1
	dX = Fn4492(m, ay+14, i8, i8)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	if uint32(az) <= 127 {
		goto cE
	}
cF:
	az = az + 1
	dW = dW + 4
	goto cC
bl:
	*(*int32)(unsafe.Add(a, _consts[101])) = i0
	i2 = -1
	goto bm
bn:
	m.G0 = ax + 16
	goto cx
cy:
	i4 = i3
	goto cz
cA:
	base.MemoryCopy(m, dU, i6, dT)
	goto cB
cG:
	ae = 0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 384 {
		goto cI
	}
	m.G0 = ay + 16
	*(*int64)(unsafe.Add(a, _consts[175])) = 576465141760000000
	jb = *(*int32)(unsafe.Add(a, _consts[171]))
	qA = *(*int32)(unsafe.Add(a, uint32(jb)+36))
	*(*int32)(unsafe.Add(a, _consts[176])) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(jb)+92))
	*(*int32)(unsafe.Add(a, _consts[177])) = qB
	m.StepsLeft = b - 1
	qC = Fn745(m, 11760128)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = qC
	jc = 1
	m.StepsLeft = b - 1
	qE = Fn400(m, 8629492, 7, jc, jc, 0)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qG = Fn400(m, 8639631, 9, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qI = Fn400(m, 8641756, 7, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	jd = 8
	m.StepsLeft = b - 1
	qK = Fn400(m, 8644567, jd, jd, 1, 0)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qM = Fn400(m, 8629451, 12, 16, 1, 0)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qO = Fn400(m, 8639608, 14, 32, 1, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qQ = Fn400(m, 8629464, 15, 64, 1, 0)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qS = Fn400(m, 8639623, 17, 128, 1, 0)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qU = Fn400(m, 8629262, 12, 256, 1, 0)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qW = Fn400(m, 8639581, 14, 512, 1, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qY = Fn400(m, 8644542, 13, 1024, 1, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	je = Fn400(m, 8618698, 8, 2048, 5, 0)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q1 = Fn400(m, 8629480, 19, 4096, 1, 0)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q3 = Fn400(m, 8646006, 12, 8192, 1, 0)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q5 = Fn400(m, 8645988, 17, 16384, 1, 0)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q7 = Fn400(m, 8635895, 5, 30719, 1, 0)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	jf = 1
	m.StepsLeft = b - 1
	q9 = Fn400(m, 8618839, 30, jf, jf, 0)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rb = Fn400(m, 8627174, 27, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	jg = 0
	m.StepsLeft = b - 1
	Fn401(m, 8644044, 16, jg, jg)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	jh = 0
	m.StepsLeft = b - 1
	Fn401(m, 8645333, 16, jh, jh)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rf = Fn402(m, 8645127, 12, 8635921, 1, 0)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn401(m, 8641133, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	ji = 0
	m.StepsLeft = b - 1
	Fn401(m, 8641820, 5, ji, ji)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	rj = m.G0
	af = rj - 32
	m.G0 = af
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dY
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dY
	rk = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	rl = m.T0[rk].(func(*base.Module, int32, int32, int32) int32)(m, 8635737, 4, dY)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = rl
	m.StepsLeft = b - 1
	rn = Fn403(m, af)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	m.G0 = af + 32
	rp = *(*int32)(unsafe.Add(a, _consts[171]))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+336))
	rr = *(*int32)(unsafe.Add(a, uint32(je)+12))
	jj = 0
	m.StepsLeft = b - 1
	ag = Fn249(m, je+24, rq, 2, base.B2i32(rr&-256 != 2147483392), jj, jj)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, _consts[171]))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+372))
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = jl
	rt = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if rt&64 != 0 {
		goto cJ
	}
	jm = 262
cK:
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = jm
	ru = *(*int32)(unsafe.Add(a, uint32(jk)+340))
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = ru
	m.StepsLeft = b - 1
	J = Fn4928(m, 48)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 115964116992
	*(*int64)(unsafe.Add(a, uint32(J))) = 644245094401
	rw = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+43)) = uint8(rw)
	Cj = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = Cj
	Ck = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = Ck
	Cl = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = Cl
	rx = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(J)+39)) = rx
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = 262
	ry = *(*int32)(unsafe.Add(a, _consts[171]))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+112))
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = rz
	rA = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	jn = Fn4501(m, rA, 8641133, 4)
	a = m.M
	b = m.StepsLeft
	if jn != 0 {
		goto cL
	}
	jo = 0
cM:
	*(*int32)(unsafe.Add(a, _consts[183])) = jo
	rC = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	jp = Fn4501(m, rC, 8641820, 5)
	a = m.M
	b = m.StepsLeft
	if jp != 0 {
		goto cN
	}
	jq = 0
cO:
	*(*int32)(unsafe.Add(a, _consts[184])) = jq
	rE = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	jr = Fn4501(m, rE, 8635737, 4)
	a = m.M
	b = m.StepsLeft
	if jr != 0 {
		goto cP
	}
	js = 0
cQ:
	*(*int32)(unsafe.Add(a, _consts[185])) = js
	rG = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	rH = m.T0[rG].(func(*base.Module, int32, int32, int32) int32)(m, 8626981, 7, 1)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4770(m, rH, 1, 2752)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12716348, 8, 2, 1)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	jt = 12716576
	ju = 0
	base.MemoryFill(m, jt, ju, int32(84))
	rL = 149
	*(*uint8)(unsafe.Add(a, _consts[186])) = uint8(rL)
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+uint32(_consts[187]))))
	jw = *(*int32)(unsafe.Add(a, _consts[149]))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(jw+jv<<2)+2)))
	if rN&128 == ju {
		goto P
	}
	rO = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	rP = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if uint32(rP) <= uint32(rO) {
		goto P
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	rR = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	*(*uint8)(unsafe.Add(a, _consts[189])) = uint8(rR)
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(rQ)
	Cm = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, _consts[190])) = base.I64_rotl(Cm, int64(32))
P:
	rS = *(*int32)(unsafe.Add(a, _consts[147]))
	jx = 2
	rT = *(*int32)(unsafe.Add(a, uint32(jw+rM<<(uint(jx)%32))))
	m.StepsLeft = b - 1
	rU = Fn4348(m, rT, jt)
	a = m.M
	b = m.StepsLeft
	rV = *(*int32)(unsafe.Add(a, uint32(rS+rU<<(uint(jx)%32))))
	*(*int32)(unsafe.Add(a, _consts[191])) = rV
	rW = 149
	*(*uint8)(unsafe.Add(a, _consts[192])) = uint8(rW)
	rX = 12716604
	jy = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+uint32(_consts[187]))))
	jz = *(*int32)(unsafe.Add(a, _consts[149]))
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(jz+jy<<2)+2)))
	if rZ&128 == 0 {
		goto Q
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	r1 = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	if uint32(r1) <= uint32(r0) {
		goto Q
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	r3 = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(r3)
	*(*uint8)(unsafe.Add(a, _consts[193])) = uint8(r2)
	Cn = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, _consts[195])) = base.I64_rotl(Cn, int64(32))
Q:
	r4 = *(*int32)(unsafe.Add(a, _consts[147]))
	jA = 2
	r5 = *(*int32)(unsafe.Add(a, uint32(jz+rY<<(uint(jA)%32))))
	m.StepsLeft = b - 1
	r6 = Fn4348(m, r5, rX)
	a = m.M
	b = m.StepsLeft
	r7 = *(*int32)(unsafe.Add(a, uint32(r4+r6<<(uint(jA)%32))))
	*(*int32)(unsafe.Add(a, _consts[196])) = r7
	r8 = 149
	*(*uint8)(unsafe.Add(a, _consts[197])) = uint8(r8)
	r9 = 12716632
	jB = int32(*(*uint8)(unsafe.Add(a, _consts[197])))
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+uint32(_consts[187]))))
	jC = *(*int32)(unsafe.Add(a, _consts[149]))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(jC+jB<<2)+2)))
	if sb&128 == 0 {
		goto R
	}
	sc = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	sd = int32(*(*uint8)(unsafe.Add(a, _consts[199])))
	if uint32(sd) <= uint32(sc) {
		goto R
	}
	se = int32(*(*uint8)(unsafe.Add(a, _consts[199])))
	sf = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	*(*uint8)(unsafe.Add(a, _consts[199])) = uint8(sf)
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(se)
	Co = *(*int64)(unsafe.Add(a, _consts[200]))
	*(*int64)(unsafe.Add(a, _consts[200])) = base.I64_rotl(Co, int64(32))
R:
	sg = *(*int32)(unsafe.Add(a, _consts[147]))
	jD = 2
	sh = *(*int32)(unsafe.Add(a, uint32(jC+sa<<(uint(jD)%32))))
	m.StepsLeft = b - 1
	si = Fn4348(m, sh, r9)
	a = m.M
	b = m.StepsLeft
	sj = *(*int32)(unsafe.Add(a, uint32(sg+si<<(uint(jD)%32))))
	*(*int32)(unsafe.Add(a, _consts[201])) = sj
	sk = 12717060
	jE = 0
	*(*int32)(unsafe.Add(a, _consts[202])) = jE
	gY = 0
	*(*int64)(unsafe.Add(a, _consts[203])) = gY
	*(*int64)(unsafe.Add(a, _consts[204])) = gY
	sl = 12717036
	*(*int64)(unsafe.Add(a, _consts[205])) = gY
	sm = 158
	*(*uint8)(unsafe.Add(a, _consts[202])) = uint8(sm)
	jF = int32(*(*uint8)(unsafe.Add(a, _consts[202])))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[187]))))
	jG = *(*int32)(unsafe.Add(a, _consts[149]))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(jG+jF<<2)+2)))
	if so&128 == jE {
		goto S
	}
	sp = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	sq = int32(*(*uint8)(unsafe.Add(a, _consts[207])))
	if uint32(sq) <= uint32(sp) {
		goto S
	}
	sr = int32(*(*uint8)(unsafe.Add(a, _consts[207])))
	ss = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	*(*uint8)(unsafe.Add(a, _consts[207])) = uint8(ss)
	*(*uint8)(unsafe.Add(a, _consts[206])) = uint8(sr)
	Cp = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, _consts[208])) = base.I64_rotl(Cp, int64(32))
S:
	st = *(*int32)(unsafe.Add(a, _consts[147]))
	jH = 2
	su = *(*int32)(unsafe.Add(a, uint32(jG+sn<<(uint(jH)%32))))
	m.StepsLeft = b - 1
	sv = Fn4348(m, su, sl)
	a = m.M
	b = m.StepsLeft
	sw = *(*int32)(unsafe.Add(a, uint32(st+sv<<(uint(jH)%32))))
	*(*int32)(unsafe.Add(a, _consts[205])) = sw
	m.StepsLeft = b - 1
	dZ = Fn10607(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[209])) = 0
	*(*int32)(unsafe.Add(a, _consts[210])) = dZ
	*(*int32)(unsafe.Add(a, _consts[211])) = dZ
	m.StepsLeft = b - 1
	Fn4504(m, dZ, 128, 151, 1)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	sy = *(*int32)(unsafe.Add(a, _consts[212]))
	if sy != -1 {
		goto T
	}
	sz = *(*int32)(unsafe.Add(a, _consts[126]))
	if sz <= 5 {
		goto cR
	}
	d1 = -1
cS:
	*(*int32)(unsafe.Add(a, _consts[212])) = d1
	if d1 < 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12713896, 519, 0, 1)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4442(m, 10388416, 1)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4442(m, 10388432, 518)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
T:
	m.StepsLeft = b - 1
	Fn747(m, 12621392, 8765312, 1)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	d2 = 12621424
	aA = 0
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 32 {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn747(m, d2, aA+8765328, base.B2i32(aA == 0))
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	d2 = d2 + 20
	aA = aA + 16
	goto cT
cD:
	m.StepsLeft = b - 1
	qp = Fn4928(m, 384)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = qp
	goto cG
cE:
	qs = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = qs | 512
	goto cF
cI:
	i9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[213])))
	m.StepsLeft = b - 1
	qt = Fn10596(m, i9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qu = Fn4492(m, i9, qt, 1)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	qw = 12714052
	qx = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(qx+ae))) = qu
	qy = *(*int32)(unsafe.Add(a, _consts[171]))
	ja = *(*int32)(unsafe.Add(a, uint32(qy+ae)))
	qz = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = qz | 512
	ae = ae + 4
	goto cH
cJ:
	jm = 6
	goto cK
cL:
	rB = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = rB
	goto cM
cN:
	rD = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = rD
	goto cO
cP:
	rF = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = rF
	goto cQ
cR:
	jI = 8468356
	jJ = 8556349
	sA = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if sA != 0 {
		goto cV
	}
	d0 = 12712508
	m.StepsLeft = b - 1
	sB = Fn10596(m, jI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3172(m, d0, jI, sB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sC = Fn10596(m, jJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3172(m, d0, jJ, sC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3172(m, d0, 12712744, 4)
	a = m.M
	b = m.StepsLeft
cV:
	sD = 12712744
	jK = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = jK + 1
	d1 = jK
	goto cS
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, _consts[215])) = 6069
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	jL = 0
	m.StepsLeft = b - 1
	sK = Fn10503(m, jL, 8666599)
	a = m.M
	b = m.StepsLeft
	if sK == jL {
		goto cX
	}
cY:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	jM = *(*int32)(unsafe.Add(a, _consts[216]))
	if jM != 0 {
		goto cZ
	}
	jN = 29503808
	*(*int32)(unsafe.Add(a, _consts[216])) = jN
	jO = jN
c0:
	sM = *(*int32)(unsafe.Add(a, uint32(jO)))
	if sM != 0 {
		goto c1
	}
	sR = 0
	*(*uint8)(unsafe.Add(a, _consts[217])) = uint8(sR)
c2:
	sS = 1
	*(*uint8)(unsafe.Add(a, _consts[218])) = uint8(sS)
U:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	d7 = 0
	m.StepsLeft = b - 1
	sT = Fn92(m, d7, d7, 8468960, d7)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[219])) = sT
	sV = *(*int32)(unsafe.Add(a, _consts[220]))
	if sV == d8 {
		en = d8
		e = h
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	S = Fn4928(m, 4096)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	jP = *(*int32)(unsafe.Add(a, _consts[220]))
	jQ = 47
	m.StepsLeft = b - 1
	jR = Fn10588(m, jP, jQ)
	a = m.M
	b = m.StepsLeft
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(jR))))
	if sX == jQ {
		goto c3
	}
	jS = 0
c4:
	if jS == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	to = Fn1419(m, jP, S)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	if to == 0 {
		bY = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	tq = m.G0
	el = tq - 16
	m.G0 = el
	m.StepsLeft = b - 1
	em = Fn10440(m, S, el+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	j9 = -1
	if em == j9 {
		goto c6
	}
	tr = *(*int32)(unsafe.Add(a, _consts[221]))
	ts = m.G0
	aH = ts - 96
	m.G0 = aH
	m.StepsLeft = b - 1
	ka = Fn10432(m, em, 1, tr, aH+32)
	a = m.M
	b = m.StepsLeft
	if ka != 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	kb = Fn10428(m, em, aH+8)
	a = m.M
	b = m.StepsLeft
	if kb != 0 {
		goto c8
	}
	of = base.I64_extend_i32_u(int32(0)) | 0
	Cr = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	if of&Cr == of {
		kc = 0
		goto c9
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 2
W:
	kc = -1
c9:
	m.G0 = aH + 96
	kd = kc
da:
	m.G0 = el + 16
	if kd == 0 {
		ke = h
		goto X
	}
	bY = h
t:
	m.StepsLeft = b - 1
	Fn10608(m, S)
	a = m.M
	b = m.StepsLeft
	en = d8
	e = bY
V:
	*(*int32)(unsafe.Add(a, _consts[222])) = en
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	m.StepsLeft = b - 1
	tt = Fn402(m, 8633754, 11, 8677773, 1, 0)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tv = Fn400(m, 8633719, 17, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tx = Fn400(m, 8633684, 17, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	kf = 1
	m.StepsLeft = b - 1
	tz = Fn400(m, 8633805, 19, kf, kf, 0)
	a = m.M
	b = m.StepsLeft
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tB = Fn402(m, 8633925, 17, 8762000, 1, 0)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tD = Fn400(m, 8645391, 14, 80601, 1, 0)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tF = Fn402(m, 8641714, 14, 11736384, 1, 0)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	kg = 0
	m.StepsLeft = b - 1
	Fn401(m, 8625922, 7, kg, kg)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	kh = 0
	m.StepsLeft = b - 1
	Fn401(m, 8638839, 9, kh, kh)
	a = m.M
	b = m.StepsLeft
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tJ = Fn402(m, 8626544, 6, 8495838, 1, 0)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tL = Fn402(m, 8615035, 13, 8483349, 1, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tN = Fn402(m, 8638253, 20, 8665134, 1, 0)
	a = m.M
	b = m.StepsLeft
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tP = Fn402(m, 8629754, 16, 8762000, 1, 0)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tR = Fn402(m, 8629675, 18, 8673494, 1, 0)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tT = Fn402(m, 8629694, 17, 8673494, 1, 0)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tV = Fn402(m, 8615534, 10, 8513228, 1, 0)
	a = m.M
	b = m.StepsLeft
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tX = Fn402(m, 8629811, 10, 8496322, 1, 0)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tZ = Fn402(m, 8629822, 11, 8496279, 1, 0)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	t1 = Fn402(m, 8629834, 10, 8502878, 1, 0)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	t3 = Fn402(m, 8629878, 10, 8480180, 1, 0)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	t5 = Fn402(m, 8629889, 11, 8480159, 1, 0)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	t7 = Fn402(m, 8629845, 14, 8604582, 1, 0)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	t9 = Fn402(m, 8629860, 17, 8475907, 1, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	ub = Fn402(m, 8638232, 20, 8608461, 1, 0)
	a = m.M
	b = m.StepsLeft
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	ud = Fn402(m, 8629729, 24, 8762000, 1, 0)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uf = Fn402(m, 8615517, 16, 8481545, 1, 0)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uh = Fn402(m, 8635255, 7, 8761975, 1, 0)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uj = Fn400(m, 8634157, 14, 4096, 1, 0)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	ul = Fn400(m, 8615610, 11, 2147483647, 1, 0)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	un = Fn400(m, 8634016, 11, -2147483648, 1, 0)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	up = Fn400(m, 8640796, 12, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	ur = Fn400(m, 8640864, 14, 1024, 1, 0)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	ut = Fn400(m, 8639952, 13, 15, 1, 0)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn405(m, 8633383, 17, float64(2.220446049250313e-16), 0)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn405(m, 8615622, 13, float64(1.7976931348623157e+308), 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn405(m, 8634028, 13, float64(2.2250738585072014e-308), 0)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	ki = 1
	m.StepsLeft = b - 1
	uy = Fn400(m, 8616978, 24, ki, ki, 0)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	kj = 0
	m.StepsLeft = b - 1
	uA = Fn400(m, 8641351, 24, kj, 1, kj)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uC = Fn400(m, 8638304, 24, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uE = Fn400(m, 8634596, 24, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uG = Fn400(m, 8636550, 24, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	kk = 0
	m.StepsLeft = b - 1
	uI = Fn400(m, 8617131, 23, kk, 1, kk)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uK = Fn400(m, 8645159, 22, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uM = Fn400(m, 8643673, 28, 16, 1, 0)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uO = Fn400(m, 8643724, 28, 32, 1, 0)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uQ = Fn400(m, 8643630, 28, 64, 1, 0)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uS = Fn400(m, 8627223, 27, 112, 1, 0)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uU = Fn400(m, 8645740, 26, 4096, 1, 0)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uW = Fn400(m, 8646319, 27, 8192, 1, 0)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	uY = Fn400(m, 8646038, 28, 16384, 1, 0)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	kl = 0
	m.StepsLeft = b - 1
	u0 = Fn400(m, 8636871, 13, kl, 1, kl)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	km = 1
	m.StepsLeft = b - 1
	u2 = Fn400(m, 8640830, 19, km, km, 0)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	u4 = Fn400(m, 8640809, 20, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	u6 = Fn400(m, 8636660, 18, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	u8 = Fn400(m, 8643503, 18, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	va = Fn400(m, 8629653, 21, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	vc = Fn400(m, 8641309, 21, 7, 1, 0)
	a = m.M
	b = m.StepsLeft
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	ve = Fn400(m, 8633960, 20, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	vg = *(*int32)(unsafe.Add(a, _consts[223]))
	m.StepsLeft = b - 1
	vh = Fn402(m, 8637641, 8, vg, 3, 0)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	kn = *(*int32)(unsafe.Add(a, _consts[222]))
	if kn != 0 {
		goto db
	}
	ko = 8762000
dc:
	m.StepsLeft = b - 1
	vj = Fn402(m, 8614818, 10, ko, 3, 0)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn69(m, 12715500, 40, 252, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	aI = 0
	vl = m.G0
	f = vl - 4368
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))) = aI
	m.StepsLeft = b - 1
	Fn4504(m, 12628508, 8, 510, 1)
	a = m.M
	b = m.StepsLeft
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, _consts[225]))
	if kp != 0 {
		goto dd
	}
de:
	vo = 12628552
	vp = 1
	*(*uint8)(unsafe.Add(a, _consts[226])) = uint8(vp)
	*(*int32)(unsafe.Add(a, _consts[227])) = 511
	*(*int32)(unsafe.Add(a, _consts[228])) = 4
	*(*int32)(unsafe.Add(a, _consts[229])) = 0
	*(*int64)(unsafe.Add(a, _consts[230])) = 0
	vq = 12628580
	vr = 1
	*(*uint8)(unsafe.Add(a, _consts[231])) = uint8(vr)
	*(*int32)(unsafe.Add(a, _consts[232])) = 511
	*(*int32)(unsafe.Add(a, _consts[233])) = 4
	*(*int32)(unsafe.Add(a, _consts[234])) = 0
	*(*int64)(unsafe.Add(a, _consts[235])) = 0
	kq = *(*int32)(unsafe.Add(a, _consts[236]))
	eo = *(*int32)(unsafe.Add(a, _consts[237]))
	if eo != 0 {
		goto df
	}
	ep = 0
	kr = *(*int32)(unsafe.Add(a, _consts[238]))
	if kr == ep {
		goto dg
	}
	ew = ep
	b1 = aI
	kA = aI
dh:
	ex = 0
	ey = base.B2i32(kr == ex)
	*(*int32)(unsafe.Add(a, _consts[236])) = ex
	if kA == ex {
		kQ = b1
		kR = aI
		kS = ey
		goto Y
	}
	if ew == 0 {
		t = b1
		K = ey
		goto g
	}
	aM = ew
	T = b1
	U = ey
di:
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if vK == 0 {
		t = T
		K = U
		goto g
	}
	kB = f + 112
	kC = 0
	base.MemoryFill(m, kB, kC, int32(144))
	m.StepsLeft = b - 1
	vL = Fn10672(m, aM, kB, kC)
	a = m.M
	b = m.StepsLeft
	if vL != 0 {
		t = T
		K = U
		goto g
	}
	vM = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if vM&61440 == 16384 {
		t = T
		K = U
		goto g
	}
	ez = 8477598
	kD = 0
	vN = int32(*(*int8)(unsafe.Add(a, _consts[239])))
	m.StepsLeft = b - 1
	vO = Fn10582(m, 8608688, vN, 4)
	a = m.M
	b = m.StepsLeft
	if vO == kD {
		goto dj
	}
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[239])))
	vP = base.B2i32(aN == 114)
	if aN == 114 {
		goto dk
	}
	kE = 268435456
dl:
	m.StepsLeft = b - 1
	vQ = Fn10587(m, ez, 43)
	a = m.M
	b = m.StepsLeft
	if vQ != 0 {
		goto dm
	}
	eA = kE
dn:
	m.StepsLeft = b - 1
	vR = Fn10587(m, ez, 120)
	a = m.M
	b = m.StepsLeft
	if vR != 0 {
		goto do
	}
	eB = eA
dp:
	if aN == 114 {
		goto dq
	}
	eC = eB | 4096
dr:
	if aN == 119 {
		goto ds
	}
	kF = eC
dt:
	vS = m.G0
	eD = vS - 16
	m.G0 = eD
	m.StepsLeft = b - 1
	kG = Fn10440(m, aM, eD+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	kH = -1
	if kG == kH {
		goto du
	}
	vT = *(*int32)(unsafe.Add(a, _consts[221]))
	m.StepsLeft = b - 1
	vU = Fn10436(m, kG, vT, kF|base.B2i32(aN == 97))
	a = m.M
	b = m.StepsLeft
	b2 = vU
dv:
	m.G0 = eD + 16
	if b2 < 0 {
		eE = kD
		goto Z
	}
	m.StepsLeft = b - 1
	kI = Fn10536(m, b2, ez)
	a = m.M
	b = m.StepsLeft
	if kI != 0 {
		eE = kI
		goto Z
	}
	m.StepsLeft = b - 1
	vV = Fn10426(m, b2)
	a = m.M
	b = m.StepsLeft
	eE = 0
Z:
	aO = eE
dw:
	if aO == 0 {
		t = T
		K = U
		goto g
	}
	m.StepsLeft = b - 1
	eF = Fn1421(m, aM, 0)
	a = m.M
	b = m.StepsLeft
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	if eF != 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	vX = Fn10545(m, aO)
	a = m.M
	b = m.StepsLeft
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	t = T
	K = U
g:
	kJ = 0
	vZ = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = vZ
	m.StepsLeft = b - 1
	v0 = Fn4445(m, f+112, kJ, 8516250, f+32)
	a = m.M
	b = m.StepsLeft
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	m.StepsLeft = b - 1
	kK = Fn1427(m, v2, t, f+4364)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	m.StepsLeft = b - 1
	Fn4930(m, v4)
	a = m.M
	b = m.StepsLeft
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	if kK != 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	eG = Fn1427(m, 8516814, t, f+4364)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	if eG == 0 {
		kQ = t
		kR = kJ
		kS = K
		goto Y
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	kL = v8 + 16
	eH = 0
	if K == eH {
		kN = eH
		kO = kL
		kP = eG
		goto aa
	}
	eL = eH
	eM = t
	eN = kL
	eO = eG
ab:
	m.StepsLeft = b - 1
	Fn4930(m, eM)
	a = m.M
	b = m.StepsLeft
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	kV = eL
	kW = eN
	eP = eO
dz:
	*(*int32)(unsafe.Add(a, _consts[236])) = kq
	if eP == 0 {
		goto ac
	}
	kX = kV
	aP = kW
	kY = eP
dA:
	kZ = f + 112
	m.StepsLeft = b - 1
	Fn546(m, kZ, kY, aP)
	a = m.M
	b = m.StepsLeft
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	eQ = 0
	*(*uint8)(unsafe.Add(a, _consts[240])) = uint8(eQ)
	*(*int32)(unsafe.Add(a, _consts[241])) = eQ
	m.StepsLeft = b - 1
	wb = Fn1436(m, kZ, 1, eQ, 512, 12628508)
	a = m.M
	b = m.StepsLeft
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn10596(m, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aR = Fn4928(m, aQ&-8+24)
	a = m.M
	b = m.StepsLeft
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = 644245094401
	k0 = aR + 16
	if aQ != 0 {
		goto dB
	}
dC:
	we = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+k0))) = uint8(we)
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242]))) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243]))) = aR
	m.StepsLeft = b - 1
	wf = Fn4544(m, 12628508, 8519074, 13, f+4216)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	if aS == 0 {
		goto u
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if wh&64 != 0 {
		goto u
	}
	wi = *(*int32)(unsafe.Add(a, uint32(aS)))
	k1 = wi - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = k1
	if k1 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4930(m, aS)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
u:
	k2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	wk = *(*int32)(unsafe.Add(a, uint32(k2)+12))
	m.StepsLeft = b - 1
	wl = Fn4989(m, k2+16, wk)
	a = m.M
	b = m.StepsLeft
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[244])) = wl
	m.StepsLeft = b - 1
	Fn555(m, f+112)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	if kX == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4930(m, aP)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
ac:
	b3 = 8629712
	b4 = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k3 = Fn10588(m, b3, 61)
	a = m.M
	b = m.StepsLeft
	if b3 == k3 {
		goto dD
	}
	eR = k3 - b3
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[245]))))
	if wp != 0 {
		aT = b4
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, _consts[104]))
	if eS == 0 {
		aT = b4
		goto m
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if k4 == 0 {
		aT = b4
		goto m
	}
	eT = k4
	eU = eS + 4
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	wq = Fn10598(m, b3, eT, eR)
	a = m.M
	b = m.StepsLeft
	if wq == 0 {
		goto dF
	}
dG:
	k6 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if k6 != 0 {
		eT = k6
		eU = eU + 4
		goto dE
	}
	aT = b4
m:
	eV = aT
dH:
	if eV != 0 {
		goto dI
	}
	eW = 8762000
dJ:
	*(*int32)(unsafe.Add(a, _consts[246])) = eW
	ws = *(*int32)(unsafe.Add(a, _consts[238]))
	if ws != 0 {
		goto ad
	}
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if wt == 0 {
		goto ad
	}
	k7 = 0
	base.MemoryFill(m, f+4216, k7, int32(144))
	aU = f + 80
	wu = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+20)) = uint8(wu)
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 511
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = k7
	*(*int64)(unsafe.Add(a, uint32(aU))) = 0
	wv = *(*int32)(unsafe.Add(a, _consts[246]))
	m.StepsLeft = b - 1
	k8 = Fn4987(m, wv)
	a = m.M
	b = m.StepsLeft
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	V = k8
	b5 = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto dK
	}
	m.StepsLeft = b - 1
	Fn4930(m, k8)
	a = m.M
	b = m.StepsLeft
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	if b5 == 0 {
		goto ae
	}
	ft = *(*int32)(unsafe.Add(a, _consts[247]))
	if ft != 0 {
		goto dL
	}
	cg = 0
dM:
	u = cg + b5
	m.StepsLeft = b - 1
	lL = Fn4985(m, ft, u+1)
	a = m.M
	b = m.StepsLeft
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[247])) = lL
	if cg == 0 {
		goto dN
	}
dO:
	lM = f + 80
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(lM)))
	if ch == 0 {
		goto ae
	}
	fu = *(*int32)(unsafe.Add(a, _consts[247]))
	if cg != 0 {
		goto dQ
	}
	fw = fu
dR:
	lO = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	m.StepsLeft = b - 1
	fx = Fn10600(m, fw, u)
	a = m.M
	b = m.StepsLeft
	if fx == u {
		goto dS
	}
	m.StepsLeft = b - 1
	xq = Fn10595(m, fw+fx, lO, u-fx)
	a = m.M
	b = m.StepsLeft
dT:
	lP = *(*int32)(unsafe.Add(a, _consts[247]))
	xr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if xr != 0 {
		goto dU
	}
	fy = 8761975
dV:
	m.StepsLeft = b - 1
	fz = Fn10600(m, lP, u)
	a = m.M
	b = m.StepsLeft
	if fz == u {
		goto dW
	}
	m.StepsLeft = b - 1
	xt = Fn10595(m, lP+fz, fy, u-fz)
	a = m.M
	b = m.StepsLeft
dX:
	lM = ch
	goto dP
cU:
	d3 = 12621472
	aB = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 32 {
		goto cW
	}
	m.StepsLeft = b - 1
	Fn747(m, d3, aB+8765360, base.B2i32(aB == 0))
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	d3 = d3 + 20
	aB = aB + 16
	goto dY
cX:
	m.StepsLeft = b - 1
	sL = Fn10503(m, 0, 8647525)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	jO = jM
	goto c0
c1:
	m.StepsLeft = b - 1
	d4 = Fn10501(m, 14)
	a = m.M
	b = m.StepsLeft
	sN = 1
	*(*uint16)(unsafe.Add(a, _consts[217])) = uint16(sN)
	if d4 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	sO = Fn10596(m, d4)
	a = m.M
	b = m.StepsLeft
	d5 = 10398784
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if d6 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	sP = Fn10596(m, d6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sQ = Fn4695(m, d4, sO, d6, sP)
	a = m.M
	b = m.StepsLeft
	if sQ != 0 {
		d5 = d5 + 4
		goto dZ
	}
	goto c2
X:
	en = S
	e = ke
	goto V
c3:
	jS = jR
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	bS = 8638291
	bT = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jT = Fn10588(m, bS, 61)
	a = m.M
	b = m.StepsLeft
	if bS == jT {
		goto d0
	}
	d9 = jT - bS
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[248]))))
	if sY != 0 {
		aC = bT
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, _consts[104]))
	if ea == 0 {
		aC = bT
		goto n
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ea)))
	if jU == 0 {
		aC = bT
		goto n
	}
	eb = jU
	ec = ea + 4
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sZ = Fn10598(m, bS, eb, d9)
	a = m.M
	b = m.StepsLeft
	if sZ == 0 {
		goto d2
	}
d3:
	jW = *(*int32)(unsafe.Add(a, uint32(ec)))
	if jW != 0 {
		eb = jW
		ec = ec + 4
		goto d1
	}
	aC = bT
n:
	ed = aC
d4:
	if ed == 0 {
		bY = h
		goto t
	}
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = jX
	base.MemoryFill(m, c+264, jX, int32(144))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	bU = Fn4987(m, ed)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	jY = 8665135
	bV = c + 412
	if bU != 0 {
		ee = bU
		goto af
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if jZ != 0 {
		ee = jZ
		goto af
	}
	bW = 0
w:
	eg = bW
	s = h
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = s
	s7 = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eg
	j1 = c + 416
	m.StepsLeft = b - 1
	s8 = Fn880(m, j1, 4096, 8454938, c+16)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	ta = Fn1419(m, j1, S)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	if ta == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	tc = m.G0
	eh = tc - 16
	m.G0 = eh
	m.StepsLeft = b - 1
	ei = Fn10440(m, S, eh+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	j2 = -1
	if ei == j2 {
		goto d7
	}
	td = *(*int32)(unsafe.Add(a, _consts[221]))
	te = m.G0
	aE = te - 96
	m.G0 = aE
	m.StepsLeft = b - 1
	j3 = Fn10432(m, ei, 1, td, aE+32)
	a = m.M
	b = m.StepsLeft
	if j3 != 0 {
		goto d8
	}
	m.StepsLeft = b - 1
	j4 = Fn10428(m, ei, aE+8)
	a = m.M
	b = m.StepsLeft
	if j4 != 0 {
		goto d9
	}
	oe = base.I64_extend_i32_u(int32(0)) | 0
	Cq = *(*int64)(unsafe.Add(a, uint32(aE)+24))
	if oe&Cq == oe {
		j5 = 0
		goto ea
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 2
ag:
	j5 = -1
ea:
	m.G0 = aE + 96
	j6 = j5
eb:
	m.G0 = eh + 16
	if j6 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	tf = Fn10672(m, S, c+264, 0)
	a = m.M
	b = m.StepsLeft
	if tf != 0 {
		goto x
	}
	tg = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if tg&61440 == 32768 {
		goto ec
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	j7 = 8665135
	bX = c + 412
	ej = *(*int32)(unsafe.Add(a, uint32(bX)))
	if ej != 0 {
		goto ed
	}
	aG = 0
y:
	eg = aG
	s = aG
	goto d5
d0:
	ed = 0
	goto d4
ee:
	aC = jV + 1
	goto n
d2:
	jV = eb + d9
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(jV))))
	if s0 == 61 {
		goto ee
	}
	goto d3
af:
	m.StepsLeft = b - 1
	s2 = Fn10603(m, ee, jY)
	a = m.M
	b = m.StepsLeft
	aD = s2 + ee
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if s3 == 0 {
		goto ef
	}
	m.StepsLeft = b - 1
	s4 = Fn10591(m, aD, jY)
	a = m.M
	b = m.StepsLeft
	ef = s4 + aD
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if s5 != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = aD
	goto w
ef:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(bV))) = j0
	bW = j0
	goto w
eg:
	s6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(s6)
	*(*int32)(unsafe.Add(a, uint32(bV))) = ef + 1
	bW = aD
	goto w
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn4930(m, bU)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	bY = s
	goto t
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn4930(m, bU)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	ke = s
	goto X
d7:
	*(*int32)(unsafe.Add(a, _consts[101])) = 44
	j6 = j2
	goto eb
d8:
	*(*int32)(unsafe.Add(a, _consts[101])) = j3
	goto ag
d9:
	*(*int32)(unsafe.Add(a, _consts[101])) = j4
	goto ag
ed:
	m.StepsLeft = b - 1
	th = Fn10603(m, ej, j7)
	a = m.M
	b = m.StepsLeft
	aF = th + ej
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if ti == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	tj = Fn10591(m, aF, j7)
	a = m.M
	b = m.StepsLeft
	ek = tj + aF
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if tk != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	aG = aF
	goto y
eh:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(bX))) = j8
	aG = j8
	goto y
ei:
	tl = 0
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(tl)
	*(*int32)(unsafe.Add(a, uint32(bX))) = ek + 1
	aG = aF
	goto y
c6:
	*(*int32)(unsafe.Add(a, _consts[101])) = 44
	kd = j9
	goto da
c7:
	*(*int32)(unsafe.Add(a, _consts[101])) = ka
	goto W
c8:
	*(*int32)(unsafe.Add(a, _consts[101])) = kb
	goto W
db:
	ko = kn
	goto dc
dd:
	m.StepsLeft = b - 1
	m.T0[kp].(func(*base.Module, int32))(m, 12628508)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	goto de
ah:
	eK = 0
	if kU == eK {
		kV = eK
		kW = eI
		eP = eJ
		goto dz
	}
	eL = eK
	eM = kT
	eN = eI
	eO = eJ
	goto ab
Y:
	kT = kQ
	eI = kR
	eJ = 0
	kU = kS
	goto ah
aa:
	*(*int32)(unsafe.Add(a, _consts[236])) = kq
	kX = kN
	aP = kO
	kY = kP
	goto dA
dx:
	kM = 1
	if U != 0 {
		eL = kM
		eM = T
		eN = eF
		eO = aO
		goto ab
	}
	kN = kM
	kO = eF
	kP = aO
	goto aa
df:
	*(*int32)(unsafe.Add(a, _consts[236])) = 0
	aM = eo
	T = eo
	U = aI
	goto di
dg:
	bZ = 8646889
	b0 = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ks = Fn10588(m, bZ, 61)
	a = m.M
	b = m.StepsLeft
	if bZ == ks {
		goto ej
	}
	eq = ks - bZ
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[249]))))
	if vs != 0 {
		aJ = b0
		goto o
	}
	er = *(*int32)(unsafe.Add(a, _consts[104]))
	if er == 0 {
		aJ = b0
		goto o
	}
	kt = *(*int32)(unsafe.Add(a, uint32(er)))
	if kt == 0 {
		aJ = b0
		goto o
	}
	es = kt
	et = er + 4
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	vt = Fn10598(m, bZ, es, eq)
	a = m.M
	b = m.StepsLeft
	if vt == 0 {
		goto el
	}
em:
	kv = *(*int32)(unsafe.Add(a, uint32(et)))
	if kv != 0 {
		es = kv
		et = et + 4
		goto ek
	}
	aJ = b0
o:
	eu = aJ
en:
	if eu != 0 {
		goto eo
	}
	aK = 8762000
ep:
	m.StepsLeft = b - 1
	vv = Fn10596(m, aK)
	a = m.M
	b = m.StepsLeft
	y = vv + 16388
	m.StepsLeft = b - 1
	p = Fn4978(m, y)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	vx = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(vx)
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if vy != 0 {
		goto eq
	}
	kw = ep
er:
	vA = *(*int32)(unsafe.Add(a, _consts[250]))
	if vA == 0 {
		goto es
	}
et:
	kx = *(*int32)(unsafe.Add(a, _consts[222]))
	if kx != 0 {
		goto eu
	}
ev:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if vH != 0 {
		goto ew
	}
ex:
	m.StepsLeft = b - 1
	Fn10594(m, p, 8608461, y)
	a = m.M
	b = m.StepsLeft
	vI = *(*int32)(unsafe.Add(a, _consts[238]))
	kz = 0
	vJ = *(*int32)(unsafe.Add(a, _consts[237]))
	ew = kw
	b1 = p
	kA = base.B2i32(vI == kz) | base.B2i32(vJ != kz)
	goto dh
ej:
	eu = 0
	goto en
ey:
	aJ = ku + 1
	goto o
el:
	ku = es + eq
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	if vu == 61 {
		goto ey
	}
	goto em
eo:
	aK = eu
	goto ep
eq:
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if vz != 0 {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	Fn10594(m, p, aK, y)
	a = m.M
	b = m.StepsLeft
	kw = aK
	goto er
ez:
	m.StepsLeft = b - 1
	Fn10594(m, p, 9384576, y)
	a = m.M
	b = m.StepsLeft
	goto eA
es:
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if vB != 0 {
		goto eB
	}
eC:
	m.StepsLeft = b - 1
	Fn10594(m, p, 8686401, y)
	a = m.M
	b = m.StepsLeft
	goto et
eB:
	m.StepsLeft = b - 1
	Fn10594(m, p, 9384576, y)
	a = m.M
	b = m.StepsLeft
	goto eC
eu:
	m.StepsLeft = b - 1
	aL = Fn4987(m, kx)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vD = Fn10596(m, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ev = Fn10584(m, aL, 47, vD+1)
	a = m.M
	b = m.StepsLeft
	ky = 0
	if base.B2i32(ev == ky)|base.B2i32(aL == ev) == ky {
		goto eD
	}
eE:
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if vF != 0 {
		goto eF
	}
eG:
	m.StepsLeft = b - 1
	Fn10594(m, p, aL, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4930(m, aL)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	goto ev
eD:
	vE = 0
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(vE)
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn10594(m, p, 9384576, y)
	a = m.M
	b = m.StepsLeft
	goto eG
ew:
	m.StepsLeft = b - 1
	Fn10594(m, p, 9384576, y)
	a = m.M
	b = m.StepsLeft
	goto ex
dj:
	*(*int32)(unsafe.Add(a, _consts[101])) = 28
	aO = 0
	goto dw
dk:
	kE = 67108864
	goto dl
dm:
	eA = 335544320
	goto dn
do:
	eB = eA | 16384
	goto dp
dq:
	eC = eB
	goto dr
ds:
	kF = eC | 32768
	goto dt
du:
	*(*int32)(unsafe.Add(a, _consts[101])) = 44
	b2 = kH
	goto dv
dy:
	v6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	kT = t
	eI = v6 + 16
	eJ = kK
	kU = K
	goto ah
dB:
	base.MemoryCopy(m, k0, aP, aQ)
	goto dC
dD:
	eV = 0
	goto dH
eH:
	aT = k5 + 1
	goto m
dF:
	k5 = eT + eR
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	if wr == 61 {
		goto eH
	}
	goto dG
dI:
	eW = eV
	goto dJ
ai:
	lQ = *(*int32)(unsafe.Add(a, _consts[251]))
	if lQ != 0 {
		goto eI
	}
eJ:
	m.G0 = f + 4368
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn72(m, 12715500)
	a = m.M
	b = m.StepsLeft
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn315(m, 11736592, 0, 1)
	a = m.M
	b = m.StepsLeft
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn315(m, 10396720, 0, 1)
	a = m.M
	b = m.StepsLeft
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, _consts[236]))
	if lR == 0 {
		goto aj
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	if xA == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[252])) = 0
aj:
	fB = 0
	*(*uint8)(unsafe.Add(a, _consts[253])) = uint8(fB)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	m.StepsLeft = b - 1
	xB = Fn92(m, 1716, fB, 8508221, fB)
	a = m.M
	b = m.StepsLeft
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[254])) = xB
	lS = 0
	m.StepsLeft = b - 1
	xD = Fn92(m, lS, 1717, 8507589, lS)
	a = m.M
	b = m.StepsLeft
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[255])) = xD
	fC = 0
	m.StepsLeft = b - 1
	xF = Fn92(m, fC, fC, 8469265, fC)
	a = m.M
	b = m.StepsLeft
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[256])) = xF
	m.StepsLeft = b - 1
	Fn4504(m, 12712460, 8, 0, 1)
	a = m.M
	b = m.StepsLeft
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12624264, 8, 0, 1)
	a = m.M
	b = m.StepsLeft
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12622740, 8, 0, 1)
	a = m.M
	b = m.StepsLeft
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn813(m, 8480321)
	a = m.M
	b = m.StepsLeft
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn813(m, 8480317)
	a = m.M
	b = m.StepsLeft
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn813(m, 8398832)
	a = m.M
	b = m.StepsLeft
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn813(m, 8529906)
	a = m.M
	b = m.StepsLeft
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	lT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+203)) = uint8(lT)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	xO = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	xP = m.T0[xO].(func(*base.Module, int32, int32, int32) int32)(m, 8618645, 4, lT)
	a = m.M
	b = m.StepsLeft
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4770(m, xP, 0, 278)
	a = m.M
	b = m.StepsLeft
	xR = m.ExcPending
	if xR != 0 {
		goto a
	}
	xS = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	xT = m.T0[xS].(func(*base.Module, int32, int32, int32) int32)(m, 8616612, 5, 1)
	a = m.M
	b = m.StepsLeft
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4770(m, xT, 0, 279)
	a = m.M
	b = m.StepsLeft
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	xW = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	xX = m.T0[xW].(func(*base.Module, int32, int32, int32) int32)(m, 8643854, 7, 1)
	a = m.M
	b = m.StepsLeft
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4770(m, xX, 0, 280)
	a = m.M
	b = m.StepsLeft
	xZ = m.ExcPending
	if xZ != 0 {
		goto a
	}
	x0 = *(*int32)(unsafe.Add(a, _consts[171]))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+292))
	x2 = int32(*(*uint8)(unsafe.Add(a, _consts[257])))
	if x2 == 1 {
		goto eK
	}
	lU = 0
eL:
	m.StepsLeft = b - 1
	Fn4770(m, x1, lU&1, 281)
	a = m.M
	b = m.StepsLeft
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	x6 = *(*int32)(unsafe.Add(a, _consts[171]))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+296))
	x8 = int32(*(*uint8)(unsafe.Add(a, _consts[257])))
	m.StepsLeft = b - 1
	Fn4770(m, x7, x8, 282)
	a = m.M
	b = m.StepsLeft
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	ya = *(*int32)(unsafe.Add(a, _consts[171]))
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+300))
	yc = int32(*(*uint8)(unsafe.Add(a, _consts[257])))
	m.StepsLeft = b - 1
	Fn4770(m, yb, yc, 283)
	a = m.M
	b = m.StepsLeft
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	ye = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	yf = m.T0[ye].(func(*base.Module, int32, int32, int32) int32)(m, 8627443, 6, 1)
	a = m.M
	b = m.StepsLeft
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4770(m, yf, 0, 284)
	a = m.M
	b = m.StepsLeft
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(c+203))))
	*(*uint8)(unsafe.Add(a, _consts[258])) = uint8(yi)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	yj = int32(*(*uint8)(unsafe.Add(a, _consts[259])))
	if yj == 1 {
		goto eM
	}
eN:
	*(*int32)(unsafe.Add(a, _consts[260])) = 293
eO:
	yl = int32(*(*uint8)(unsafe.Add(a, _consts[259])))
	if yl == 1 {
		goto eP
	}
eQ:
	*(*int32)(unsafe.Add(a, _consts[261])) = 294
eR:
	yn = int32(*(*uint8)(unsafe.Add(a, _consts[259])))
	if yn == 1 {
		goto eS
	}
eT:
	*(*int32)(unsafe.Add(a, _consts[262])) = 0
	*(*int32)(unsafe.Add(a, _consts[263])) = 295
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	yp = 0
	*(*uint8)(unsafe.Add(a, _consts[214])) = uint8(yp)
	yq = 12712508
	*(*int64)(unsafe.Add(a, _consts[264])) = 1167088121787636990
	*(*int64)(unsafe.Add(a, _consts[265])) = -1167088121787636991
	*(*int64)(unsafe.Add(a, _consts[266])) = 0
	lV = 12712508
	ci = 8677773
	aX = 5
	fD = *(*int32)(unsafe.Add(a, _consts[266]))
	lW = (fD + aX) & 536870911
	*(*int32)(unsafe.Add(a, _consts[266])) = lW
	yr = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, _consts[267])) = yr + base.B2i32(uint32(lW) < uint32(fD)) + 0
	fE = fD & 63
	if fE != 0 {
		goto eV
	}
	fF = ci
	aZ = aX
eW:
	if uint32(aZ) < 64 {
		goto eX
	}
	m.StepsLeft = b - 1
	yt = Fn3175(m, lV, fF, aZ&-64)
	a = m.M
	b = m.StepsLeft
	lZ = yt
	fG = aZ & 63
eY:
	if fG == 0 {
		goto ak
	}
	base.MemoryCopy(m, int32(12712532), lZ, fG)
ak:
	l1 = 12712508
	cj = 8626141
	a0 = 16
	fH = *(*int32)(unsafe.Add(a, _consts[266]))
	l2 = (fH + a0) & 536870911
	*(*int32)(unsafe.Add(a, _consts[266])) = l2
	yu = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, _consts[267])) = yu + base.B2i32(uint32(l2) < uint32(fH)) + 0
	fI = fH & 63
	if fI != 0 {
		goto eZ
	}
	fJ = cj
	a2 = a0
e0:
	if uint32(a2) < 64 {
		goto e1
	}
	m.StepsLeft = b - 1
	yw = Fn3175(m, l1, fJ, a2&-64)
	a = m.M
	b = m.StepsLeft
	l5 = yw
	fK = a2 & 63
e2:
	if fK == 0 {
		goto al
	}
	base.MemoryCopy(m, int32(12712532), l5, fK)
al:
	l6 = 12712508
	ck = 8666730
	a3 = 17
	fL = *(*int32)(unsafe.Add(a, _consts[266]))
	l7 = (fL + a3) & 536870911
	*(*int32)(unsafe.Add(a, _consts[266])) = l7
	yx = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, _consts[267])) = yx + base.B2i32(uint32(l7) < uint32(fL)) + 0
	fM = fL & 63
	if fM != 0 {
		goto e3
	}
	fN = ck
	a5 = a3
e4:
	if uint32(a5) < 64 {
		goto e5
	}
	m.StepsLeft = b - 1
	yz = Fn3175(m, l6, fN, a5&-64)
	a = m.M
	b = m.StepsLeft
	ma = yz
	fO = a5 & 63
e6:
	if fO == 0 {
		goto am
	}
	base.MemoryCopy(m, int32(12712532), ma, fO)
am:
	yA = 0
	*(*uint8)(unsafe.Add(a, _consts[268])) = uint8(yA)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	yB = *(*int32)(unsafe.Add(a, _consts[269]))
	m.StepsLeft = b - 1
	yC = m.T0[yB].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	if yC == -1 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	Fn73(m, 12628552, 514)
	a = m.M
	b = m.StepsLeft
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn73(m, 12628580, 515)
	a = m.M
	b = m.StepsLeft
	yI = m.ExcPending
	if yI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn72(m, 12628552)
	a = m.M
	b = m.StepsLeft
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn72(m, 12628580)
	a = m.M
	b = m.StepsLeft
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	mb = 0
	m.StepsLeft = b - 1
	Fn4588(m, 12622680, 260, mb, mb)
	a = m.M
	b = m.StepsLeft
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4568(m, 12622680, 261)
	a = m.M
	b = m.StepsLeft
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	yN = *(*int32)(unsafe.Add(a, _consts[123]))
	fP = yN
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fP != 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	cl = 0
	yP = *(*int32)(unsafe.Add(a, _consts[270]))
	yQ = *(*int32)(unsafe.Add(a, _consts[271]))
	a6 = cl
	fQ = yP * 24
	cm = yQ
	aj = cl
	a7 = cl
	ak = cl
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fQ != 0 {
		goto fb
	}
	yW = 12622724
	yX = *(*int32)(unsafe.Add(a, _consts[272]))
	m.StepsLeft = b - 1
	mh = Fn4985(m, yX, (aj+ak+a6)<<2+12)
	a = m.M
	b = m.StepsLeft
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[272])) = mh
	cp = 2
	mi = mh + a6<<(uint(cp)%32)
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(mi))) = fR
	fS = 4
	mj = mi + fS
	*(*int32)(unsafe.Add(a, _consts[273])) = mj
	mk = mj + ak<<(uint(cp)%32)
	*(*int32)(unsafe.Add(a, uint32(mk))) = fR
	ml = mk + fS
	*(*int32)(unsafe.Add(a, _consts[274])) = ml
	*(*int32)(unsafe.Add(a, uint32(ml+aj<<(uint(cp)%32)))) = fR
	yZ = 12622736
	y0 = *(*int32)(unsafe.Add(a, _consts[275]))
	mm = a7 << (uint(cp) % 32)
	m.StepsLeft = b - 1
	fT = Fn4985(m, y0, mm+fS)
	a = m.M
	b = m.StepsLeft
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[275])) = fT
	*(*int32)(unsafe.Add(a, uint32(mm+fT))) = 0
	y2 = *(*int32)(unsafe.Add(a, _consts[270]))
	y3 = *(*int32)(unsafe.Add(a, _consts[274]))
	y4 = *(*int32)(unsafe.Add(a, _consts[273]))
	y5 = *(*int32)(unsafe.Add(a, _consts[272]))
	y6 = *(*int32)(unsafe.Add(a, _consts[271]))
	cq = y6
	fU = y2 * 24
	cr = aj
	cs = a7
	ct = ak
	a8 = 0
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fU != 0 {
		goto fd
	}
	zc = *(*int32)(unsafe.Add(a, _consts[276]))
	if zc == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	mr = Fn4501(m, 12622680, 8570950, 8)
	a = m.M
	b = m.StepsLeft
	if mr == 0 {
		goto an
	}
	zd = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, _consts[178])) = zd
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	ms = 0
	ze = *(*int32)(unsafe.Add(a, _consts[276]))
	m.StepsLeft = b - 1
	zf = Fn746(m, ms, ze, ms, 1)
	a = m.M
	b = m.StepsLeft
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = 0
an:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	mt = Fn325(m, 8441760, 17)
	a = m.M
	b = m.StepsLeft
	if mt != 0 {
		goto fe
	}
	a9 = 0
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	mu = 0
	if a9 == mu {
		goto z
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if mv == 0 {
		goto z
	}
	f2 = a9
	cu = a9
	A = mu
	cv = mv
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(cv == 32)|base.B2i32(cv == 44) == 0 {
		goto fh
	}
	if A == 0 {
		goto fi
	}
	m.StepsLeft = b - 1
	Fn765(m, A, cu-A)
	a = m.M
	b = m.StepsLeft
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
fi:
	mx = 0
fj:
	my = 1
	mz = f2 + my
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	f2 = mz
	cu = cu + my
	A = mx
	cv = zk
	goto fg
ad:
	*(*int32)(unsafe.Add(a, _consts[246])) = 0
	goto ai
dK:
	k9 = 58
	m.StepsLeft = b - 1
	la = Fn10588(m, V, k9)
	a = m.M
	b = m.StepsLeft
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	if wx == k9 {
		goto fk
	}
	b6 = 0
fl:
	if b6 != 0 {
		goto fm
	}
	b7 = 0
fn:
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if wz != 0 {
		goto fo
	}
	ah = 8762000
fp:
	m.StepsLeft = b - 1
	lb = Fn10596(m, ah)
	a = m.M
	b = m.StepsLeft
	if lb == 0 {
		V = b7
		goto v
	}
	wA = m.G0
	eX = wA - 16
	m.G0 = eX
	m.StepsLeft = b - 1
	eY = Fn10440(m, ah, eX+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	lc = -1
	if eY == lc {
		goto fq
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[221]))
	ld = 0
	le = -1
	if eY != -2 {
		goto fr
	}
fs:
	wC = m.G0
	e0 = wC - 16
	m.G0 = e0
	m.StepsLeft = b - 1
	lf = Fn10440(m, eZ, e0+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	lg = -1
	if lf == lg {
		goto ft
	}
	wD = *(*int32)(unsafe.Add(a, _consts[221]))
	m.StepsLeft = b - 1
	wE = Fn10436(m, lf, wD, 67117056)
	a = m.M
	b = m.StepsLeft
	lh = wE
fu:
	m.G0 = e0 + 16
	b8 = lh
fv:
	if b8 < 0 {
		e9 = le
		goto A
	}
	m.StepsLeft = b - 1
	r = Fn10607(m, 40)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto fw
	}
	lj = 0
fx:
	L = lj
ao:
	if L == 0 {
		e9 = le
		goto A
	}
	wH = *(*int32)(unsafe.Add(a, _consts[101]))
	lk = 0
	ai = lk
	W = lk
	e2 = ld
	b9 = ld
	e3 = -4
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = ll
	m.StepsLeft = b - 1
	e4 = Fn10410(m, L)
	a = m.M
	b = m.StepsLeft
	if e4 == ll {
		N = ai
		goto B
	}
	if uint32(W) < uint32(b9) {
		goto fz
	}
	lm = b9 << 1
	if 1073741823 < uint32(lm) {
		N = ai
		goto B
	}
	ln = lm | 1
	m.StepsLeft = b - 1
	lo = Fn10610(m, ai, ln<<2)
	a = m.M
	b = m.StepsLeft
	if lo == 0 {
		N = ai
		goto B
	}
	ca = lo
	lp = ln
fA:
	m.StepsLeft = b - 1
	wI = Fn10596(m, e4+9)
	a = m.M
	b = m.StepsLeft
	e5 = wI + 17
	m.StepsLeft = b - 1
	e6 = Fn10607(m, e5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ca+W<<2))) = e6
	if e6 != 0 {
		goto fB
	}
	N = ca
B:
	wJ = *(*int32)(unsafe.Add(a, uint32(L)))
	wK = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	Fn10608(m, wK)
	a = m.M
	b = m.StepsLeft
	wL = *(*int32)(unsafe.Add(a, uint32(L)+32))
	m.StepsLeft = b - 1
	Fn10608(m, wL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10608(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wM = Fn10426(m, wJ)
	a = m.M
	b = m.StepsLeft
	wN = *(*int32)(unsafe.Add(a, _consts[101]))
	if wN == 0 {
		goto fC
	}
	e7 = 0
	if base.B2i32(N == e7)|base.B2i32(W == e7) == e7 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	Fn10608(m, N)
	a = m.M
	b = m.StepsLeft
	lt = -1
fF:
	fa = lt
fG:
	m.G0 = eX + 16
	if fa <= 0 {
		V = b7
		goto v
	}
	lu = 0
	fb = lu
	fc = fa
	fd = lu
	z = b5
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	if fc == 0 {
		goto fI
	}
	cb = fd + lv
	wQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	lw = wQ + 9
	m.StepsLeft = b - 1
	wR = Fn10596(m, lw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cc = Fn10584(m, lw, 46, wR+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = cc
	if cc == 0 {
		fr = cb
		fs = z
		goto ap
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	lx = int32(*(*uint8)(unsafe.Add(a, _consts[278])))
	if base.B2i32(fe == 0)|base.B2i32(fe != lx) != 0 {
		fi = fe
		fj = lx
		goto aq
	}
	ff = cc + 1
	fg = 8516818
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if cd == 0 {
		fi = cd
		fj = fh
		goto aq
	}
	ly = 1
	if cd == fh {
		ff = ff + ly
		fg = fg + ly
		goto fJ
	}
	fi = cd
	fj = fh
aq:
	if fi-fj != 0 {
		fr = cb
		fs = z
		goto ap
	}
	lz = 0
	*(*int32)(unsafe.Add(a, _consts[241])) = lz
	*(*uint8)(unsafe.Add(a, _consts[240])) = uint8(lz)
	wS = *(*int32)(unsafe.Add(a, uint32(cb)))
	lA = wS + 9
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(ah+lb-1))))
	if wT == 47 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = lA
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 47
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	m.StepsLeft = b - 1
	wW = Fn880(m, f+112, 4096, 8454724, f+16)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
fL:
	aV = f + 112
	m.StepsLeft = b - 1
	wY = Fn10672(m, aV, f+4216, 0)
	a = m.M
	b = m.StepsLeft
	if wY != 0 {
		cf = z
		goto C
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	if wZ&61440 != 32768 {
		cf = z
		goto C
	}
	fk = 8477598
	lB = 0
	w0 = int32(*(*int8)(unsafe.Add(a, _consts[239])))
	m.StepsLeft = b - 1
	w1 = Fn10582(m, 8608688, w0, 4)
	a = m.M
	b = m.StepsLeft
	if w1 == lB {
		goto fM
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[239])))
	w2 = base.B2i32(aW == 114)
	if aW == 114 {
		goto fN
	}
	lC = 268435456
fO:
	m.StepsLeft = b - 1
	w3 = Fn10587(m, fk, 43)
	a = m.M
	b = m.StepsLeft
	if w3 != 0 {
		goto fP
	}
	fl = lC
fQ:
	m.StepsLeft = b - 1
	w4 = Fn10587(m, fk, 120)
	a = m.M
	b = m.StepsLeft
	if w4 != 0 {
		goto fR
	}
	fm = fl
fS:
	if aW == 114 {
		goto fT
	}
	fn = fm | 4096
fU:
	if aW == 119 {
		goto fV
	}
	lD = fn
fW:
	w5 = m.G0
	fo = w5 - 16
	m.G0 = fo
	m.StepsLeft = b - 1
	lE = Fn10440(m, aV, fo+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	lF = -1
	if lE == lF {
		goto fX
	}
	w6 = *(*int32)(unsafe.Add(a, _consts[221]))
	m.StepsLeft = b - 1
	w7 = Fn10436(m, lE, w6, lD|base.B2i32(aW == 97))
	a = m.M
	b = m.StepsLeft
	ce = w7
fY:
	m.G0 = fo + 16
	if ce < 0 {
		fp = lB
		goto ar
	}
	m.StepsLeft = b - 1
	lG = Fn10536(m, ce, fk)
	a = m.M
	b = m.StepsLeft
	if lG != 0 {
		fp = lG
		goto ar
	}
	m.StepsLeft = b - 1
	w8 = Fn10426(m, ce)
	a = m.M
	b = m.StepsLeft
	fp = 0
ar:
	fq = fp
fZ:
	if fq == 0 {
		cf = z
		goto C
	}
	lH = f + 40
	m.StepsLeft = b - 1
	Fn546(m, lH, fq, aV)
	a = m.M
	b = m.StepsLeft
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xa = Fn1436(m, lH, 1, 0, 512, 12628508)
	a = m.M
	b = m.StepsLeft
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	if xa == 0 {
		goto f0
	}
	lJ = z
f1:
	m.StepsLeft = b - 1
	Fn555(m, f+40)
	a = m.M
	b = m.StepsLeft
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	cf = lJ
C:
	xg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	fr = xg + fb<<2
	fs = cf
ap:
	xh = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.StepsLeft = b - 1
	Fn10608(m, xh)
	a = m.M
	b = m.StepsLeft
	lK = 1
	fb = fb + lK
	fc = fc - lK
	fd = fd + 4
	z = fs
	goto fH
fk:
	b6 = la
	goto fl
fm:
	wy = 0
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(wy)
	b7 = b6 + 1
	goto fn
fo:
	ah = V
	goto fp
fq:
	*(*int32)(unsafe.Add(a, _consts[101])) = 44
	fa = lc
	goto fG
A:
	lt = e9
	goto fF
f2:
	m.StepsLeft = b - 1
	wF = Fn10436(m, eY, eZ, 67117056)
	a = m.M
	b = m.StepsLeft
	b8 = wF
	goto fv
fr:
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if wB != 47 {
		goto f2
	}
	goto fs
ft:
	*(*int32)(unsafe.Add(a, _consts[101])) = 44
	lh = lg
	goto fu
fw:
	m.StepsLeft = b - 1
	e1 = Fn10607(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e1
	if e1 == 0 {
		goto f3
	}
	m.StepsLeft = b - 1
	li = Fn10430(m, b8, e1, 4096, 0, r+28)
	a = m.M
	b = m.StepsLeft
	if li != 0 {
		goto f4
	}
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	lj = r
	goto fx
f3:
	m.StepsLeft = b - 1
	Fn10608(m, r)
	a = m.M
	b = m.StepsLeft
	L = 0
	goto ao
f4:
	wG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	Fn10608(m, wG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10608(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[101])) = li
	L = 0
	goto ao
fC:
	*(*int32)(unsafe.Add(a, _consts[101])) = wH
	m.StepsLeft = b - 1
	Fn10576(m, N, W, 4, 513)
	a = m.M
	b = m.StepsLeft
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277]))) = N
	e9 = W
	goto A
fB:
	if e5 != 0 {
		goto f5
	}
f6:
	ls = 1
	ai = ca
	W = W + ls
	e2 = e2 - ls
	b9 = lp
	e3 = e3 + 4
	goto fy
fz:
	ca = ai
	lp = b9
	goto fA
fD:
	e8 = N + e3
	lq = e2
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wO = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.StepsLeft = b - 1
	Fn10608(m, wO)
	a = m.M
	b = m.StepsLeft
	lr = lq + 1
	if lr != 0 {
		e8 = e8 - 4
		lq = lr
		goto f7
	}
	goto fE
f5:
	base.MemoryCopy(m, e6, e4, e5)
	goto f6
fI:
	m.StepsLeft = b - 1
	Fn10608(m, lv)
	a = m.M
	b = m.StepsLeft
	V = b7
	b5 = z
	goto v
fK:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = lA
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	m.StepsLeft = b - 1
	wU = Fn880(m, f+112, 4096, 8454672, f)
	a = m.M
	b = m.StepsLeft
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	goto fL
fM:
	*(*int32)(unsafe.Add(a, _consts[101])) = 28
	fq = 0
	goto fZ
fN:
	lC = 67108864
	goto fO
fP:
	fl = 335544320
	goto fQ
fR:
	fm = fl | 16384
	goto fS
fT:
	fn = fm
	goto fU
fV:
	lD = fn | 32768
	goto fW
fX:
	*(*int32)(unsafe.Add(a, _consts[101])) = 44
	ce = lF
	goto fY
f0:
	m.StepsLeft = b - 1
	lI = Fn10596(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xc = Fn4988(m, aV, lI)
	a = m.M
	b = m.StepsLeft
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = xc
	m.StepsLeft = b - 1
	Fn70(m, f+80, f+108)
	a = m.M
	b = m.StepsLeft
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	lJ = lI + z + 2
	goto f1
ae:
	m.StepsLeft = b - 1
	Fn72(m, f+80)
	a = m.M
	b = m.StepsLeft
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	goto ai
dL:
	m.StepsLeft = b - 1
	xj = Fn10596(m, ft)
	a = m.M
	b = m.StepsLeft
	cg = xj + 1
	goto dM
dN:
	xl = 0
	*(*uint8)(unsafe.Add(a, uint32(lL))) = uint8(xl)
	goto dO
dQ:
	lN = 8756806
	m.StepsLeft = b - 1
	fv = Fn10600(m, fu, u)
	a = m.M
	b = m.StepsLeft
	if fv == u {
		goto f8
	}
	m.StepsLeft = b - 1
	xn = Fn10595(m, fu+fv, lN, u-fv)
	a = m.M
	b = m.StepsLeft
f9:
	xo = *(*int32)(unsafe.Add(a, _consts[247]))
	fw = xo
	goto dR
f8:
	m.StepsLeft = b - 1
	xm = Fn10596(m, lN)
	a = m.M
	b = m.StepsLeft
	goto f9
dS:
	m.StepsLeft = b - 1
	xp = Fn10596(m, lO)
	a = m.M
	b = m.StepsLeft
	goto dT
dU:
	fy = 8756806
	goto dV
dW:
	m.StepsLeft = b - 1
	xs = Fn10596(m, fy)
	a = m.M
	b = m.StepsLeft
	goto dX
eI:
	fA = 0
	*(*uint8)(unsafe.Add(a, _consts[240])) = uint8(fA)
	*(*int32)(unsafe.Add(a, _consts[241])) = fA
	m.StepsLeft = b - 1
	xv = Fn1446(m, lQ, 1, fA, 512, 12628508)
	a = m.M
	b = m.StepsLeft
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	goto eJ
eK:
	x3 = int32(*(*uint8)(unsafe.Add(a, _consts[280])))
	x4 = *(*int32)(unsafe.Add(a, _consts[281]))
	lU = x3 ^ 1 | base.B2i32(x4 != 0)
	goto eL
eM:
	yk = *(*int32)(unsafe.Add(a, _consts[282]))
	if yk != 0 {
		goto eO
	}
	goto eN
eP:
	ym = *(*int32)(unsafe.Add(a, _consts[282]))
	if ym != 0 {
		goto eR
	}
	goto eQ
eS:
	yo = *(*int32)(unsafe.Add(a, _consts[282]))
	if yo != 0 {
		goto eU
	}
	goto eT
eV:
	lX = 12712532
	lY = lX + fE
	aY = 64 - fE
	if uint32(aX) < uint32(aY) {
		goto ga
	}
	if aY != 0 {
		goto gb
	}
gc:
	m.StepsLeft = b - 1
	ys = Fn3175(m, lV, lX, 64)
	a = m.M
	b = m.StepsLeft
	fF = ci + aY
	aZ = aX - aY
	goto eW
ga:
	base.MemoryCopy(m, lY, ci, aX)
	goto ak
gb:
	base.MemoryCopy(m, lY, ci, aY)
	goto gc
eX:
	lZ = fF
	fG = aZ
	goto eY
eZ:
	l3 = 12712532
	l4 = l3 + fI
	a1 = 64 - fI
	if uint32(a0) < uint32(a1) {
		goto gd
	}
	if a1 != 0 {
		goto ge
	}
gf:
	m.StepsLeft = b - 1
	yv = Fn3175(m, l1, l3, 64)
	a = m.M
	b = m.StepsLeft
	fJ = cj + a1
	a2 = a0 - a1
	goto e0
gd:
	base.MemoryCopy(m, l4, cj, a0)
	goto al
ge:
	base.MemoryCopy(m, l4, cj, a1)
	goto gf
e1:
	l5 = fJ
	fK = a2
	goto e2
e3:
	l8 = 12712532
	l9 = l8 + fM
	a4 = 64 - fM
	if uint32(a3) < uint32(a4) {
		goto gg
	}
	if a4 != 0 {
		goto gh
	}
gi:
	m.StepsLeft = b - 1
	yy = Fn3175(m, l6, l8, 64)
	a = m.M
	b = m.StepsLeft
	fN = ck + a4
	a5 = a3 - a4
	goto e4
gg:
	base.MemoryCopy(m, l9, ck, a3)
	goto am
gh:
	base.MemoryCopy(m, l9, ck, a4)
	goto gi
e5:
	ma = fN
	fO = a5
	goto e6
e7:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	yE = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	yF = Fn10561(m, 8731440, 32, 1, yE)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	goto G
e9:
	yO = *(*int32)(unsafe.Add(a, uint32(fP)))
	fP = yO
	goto e8
fb:
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(cm+8))))
	if yR != 0 {
		goto gj
	}
	mc = a6
	md = aj
	me = a7
	mf = ak
gk:
	mg = 24
	a6 = mc
	fQ = fQ - mg
	cm = cm + mg
	aj = md
	a7 = me
	ak = mf
	goto fa
gj:
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	yS = *(*int32)(unsafe.Add(a, uint32(cn)+80))
	co = 0
	yT = *(*int32)(unsafe.Add(a, uint32(cn)+40))
	yU = *(*int32)(unsafe.Add(a, uint32(cn)+68))
	yV = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	mc = a6 + base.B2i32(yV != co)
	md = aj + base.B2i32(yU != co)
	me = a7 + base.B2i32(yS != co)
	mf = ak + base.B2i32(yT != co)
	goto gk
fd:
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(cq+8))))
	if y7 == 0 {
		fY = cr
		fZ = cs
		f0 = ct
		f1 = a8
		goto as
	}
	O = *(*int32)(unsafe.Add(a, uint32(cq)))
	y8 = *(*int32)(unsafe.Add(a, uint32(O)+36))
	if y8 != 0 {
		goto gl
	}
	fV = a8
gm:
	y9 = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if y9 != 0 {
		goto gn
	}
	fW = ct
gp:
	za = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if za != 0 {
		goto gq
	}
	fX = cr
gr:
	zb = *(*int32)(unsafe.Add(a, uint32(O)+80))
	if zb == 0 {
		fY = fX
		fZ = cs
		f0 = fW
		f1 = fV
		goto as
	}
	mp = cs - 1
	*(*int32)(unsafe.Add(a, uint32(fT+mp<<2))) = O
	fY = fX
	fZ = mp
	f0 = fW
	f1 = fV
as:
	mq = 24
	cq = cq + mq
	fU = fU - mq
	cr = fY
	cs = fZ
	ct = f0
	a8 = f1
	goto fc
gl:
	*(*int32)(unsafe.Add(a, uint32(y5+a8<<2))) = O
	fV = a8 + 1
	goto gm
gn:
	mn = ct - 1
	*(*int32)(unsafe.Add(a, uint32(y4+mn<<2))) = O
	fW = mn
	goto gp
gq:
	mo = cr - 1
	*(*int32)(unsafe.Add(a, uint32(y3+mo<<2))) = O
	fX = mo
	goto gr
fe:
	a9 = mt + 16
	goto ff
z:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	m.StepsLeft = b - 1
	mA = Fn4501(m, 12622680, 8544455, 4)
	a = m.M
	b = m.StepsLeft
	if mA != 0 {
		goto gs
	}
gt:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	mC = *(*int32)(unsafe.Add(a, _consts[63]))
	if mC == 0 {
		goto at
	}
	zl = 12712708
	mD = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = mD + mC<<1
	mE = 8468597
	mF = 8556270
	zm = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if zm != 0 {
		goto gu
	}
	f3 = 12712508
	m.StepsLeft = b - 1
	zn = Fn10596(m, mE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3172(m, f3, mE, zn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zo = Fn10596(m, mF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3172(m, f3, mF, zo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3172(m, f3, zl, 4)
	a = m.M
	b = m.StepsLeft
gu:
	*(*int32)(unsafe.Add(a, _consts[96])) = mD
	zp = 12712712
	mG = *(*int32)(unsafe.Add(a, _consts[124]))
	zq = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[124])) = mG + zq<<1
	mH = 8468597
	mI = 8556305
	zr = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if zr != 0 {
		goto gv
	}
	f4 = 12712508
	m.StepsLeft = b - 1
	zs = Fn10596(m, mH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3172(m, f4, mH, zs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zt = Fn10596(m, mI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3172(m, f4, mI, zt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3172(m, f4, zp, 4)
	a = m.M
	b = m.StepsLeft
gv:
	*(*int32)(unsafe.Add(a, _consts[95])) = mG
	zu = 12717036
	mJ = int32(*(*uint8)(unsafe.Add(a, _consts[202])))
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+uint32(_consts[187]))))
	mK = *(*int32)(unsafe.Add(a, _consts[149]))
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(mK+mJ<<2)+2)))
	if zw&128 == 0 {
		goto au
	}
	zx = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	zy = int32(*(*uint8)(unsafe.Add(a, _consts[207])))
	if uint32(zy) <= uint32(zx) {
		goto au
	}
	zz = int32(*(*uint8)(unsafe.Add(a, _consts[207])))
	zA = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	*(*uint8)(unsafe.Add(a, _consts[207])) = uint8(zA)
	*(*uint8)(unsafe.Add(a, _consts[206])) = uint8(zz)
	Cs = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, _consts[208])) = base.I64_rotl(Cs, int64(32))
au:
	zB = *(*int32)(unsafe.Add(a, _consts[147]))
	mL = 2
	zC = *(*int32)(unsafe.Add(a, uint32(mK+zv<<(uint(mL)%32))))
	m.StepsLeft = b - 1
	zD = Fn4348(m, zC, zu)
	a = m.M
	b = m.StepsLeft
	zE = *(*int32)(unsafe.Add(a, uint32(zB+zD<<(uint(mL)%32))))
	*(*int32)(unsafe.Add(a, _consts[205])) = zE
	zF = 12716576
	mM = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+uint32(_consts[187]))))
	mN = *(*int32)(unsafe.Add(a, _consts[149]))
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(mN+mM<<2)+2)))
	if zH&128 == 0 {
		goto av
	}
	zI = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	zJ = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if uint32(zJ) <= uint32(zI) {
		goto av
	}
	zK = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	zL = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	*(*uint8)(unsafe.Add(a, _consts[189])) = uint8(zL)
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(zK)
	Ct = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, _consts[190])) = base.I64_rotl(Ct, int64(32))
av:
	zM = *(*int32)(unsafe.Add(a, _consts[147]))
	mO = 2
	zN = *(*int32)(unsafe.Add(a, uint32(mN+zG<<(uint(mO)%32))))
	m.StepsLeft = b - 1
	zO = Fn4348(m, zN, zF)
	a = m.M
	b = m.StepsLeft
	zP = *(*int32)(unsafe.Add(a, uint32(zM+zO<<(uint(mO)%32))))
	*(*int32)(unsafe.Add(a, _consts[191])) = zP
	zQ = 12716604
	mP = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+uint32(_consts[187]))))
	mQ = *(*int32)(unsafe.Add(a, _consts[149]))
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(mQ+mP<<2)+2)))
	if zS&128 == 0 {
		goto aw
	}
	zT = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	zU = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	if uint32(zU) <= uint32(zT) {
		goto aw
	}
	zV = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	zW = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(zW)
	*(*uint8)(unsafe.Add(a, _consts[193])) = uint8(zV)
	Cu = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, _consts[195])) = base.I64_rotl(Cu, int64(32))
aw:
	zX = *(*int32)(unsafe.Add(a, _consts[147]))
	mR = 2
	zY = *(*int32)(unsafe.Add(a, uint32(mQ+zR<<(uint(mR)%32))))
	m.StepsLeft = b - 1
	zZ = Fn4348(m, zY, zQ)
	a = m.M
	b = m.StepsLeft
	z0 = *(*int32)(unsafe.Add(a, uint32(zX+zZ<<(uint(mR)%32))))
	*(*int32)(unsafe.Add(a, _consts[196])) = z0
	z1 = 12716632
	mS = int32(*(*uint8)(unsafe.Add(a, _consts[197])))
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(mS)+uint32(_consts[187]))))
	mT = *(*int32)(unsafe.Add(a, _consts[149]))
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(mT+mS<<2)+2)))
	if z3&128 == 0 {
		goto ax
	}
	z4 = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	z5 = int32(*(*uint8)(unsafe.Add(a, _consts[199])))
	if uint32(z5) <= uint32(z4) {
		goto ax
	}
	z6 = int32(*(*uint8)(unsafe.Add(a, _consts[199])))
	z7 = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	*(*uint8)(unsafe.Add(a, _consts[199])) = uint8(z7)
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(z6)
	Cv = *(*int64)(unsafe.Add(a, _consts[200]))
	*(*int64)(unsafe.Add(a, _consts[200])) = base.I64_rotl(Cv, int64(32))
ax:
	z8 = *(*int32)(unsafe.Add(a, _consts[147]))
	mU = 2
	z9 = *(*int32)(unsafe.Add(a, uint32(mT+z2<<(uint(mU)%32))))
	m.StepsLeft = b - 1
	Aa = Fn4348(m, z9, z1)
	a = m.M
	b = m.StepsLeft
	Ab = *(*int32)(unsafe.Add(a, uint32(z8+Aa<<(uint(mU)%32))))
	*(*int32)(unsafe.Add(a, _consts[201])) = Ab
	f5 = *(*int32)(unsafe.Add(a, _consts[152]))
	Ac = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	Ad = *(*int32)(unsafe.Add(a, uint32(f5)+16))
	Ae = *(*int32)(unsafe.Add(a, uint32(f5)+20))
	cw = Ad
	f6 = Ae
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f6 != 0 {
		goto gx
	}
	mW = *(*int32)(unsafe.Add(a, _consts[153]))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+16))
	Ah = *(*int32)(unsafe.Add(a, uint32(mW)+20))
	ba = mX
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == mX+Ah*24 {
		goto at
	}
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+8)))
	if Ai == 0 {
		goto ay
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ba)))
	Aj = *(*int32)(unsafe.Add(a, uint32(mY)+64))
	Ak = *(*int32)(unsafe.Add(a, uint32(mY)+60))
	cx = Ak
	f7 = Aj * 24
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f7 == 0 {
		goto ay
	}
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(cx+8))))
	if Al != 0 {
		goto gA
	}
gB:
	m0 = 24
	cx = cx + m0
	f7 = f7 - m0
	goto gz
gC:
	if A != 0 {
		goto gD
	}
gE:
	zj = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	Fn4519(m, zj)
	a = m.M
	b = m.StepsLeft
	goto z
fh:
	if cv == 0 {
		goto gC
	}
	if A != 0 {
		goto gF
	}
	mw = f2
gG:
	mx = mw
	goto fj
gF:
	mw = A
	goto gG
gD:
	m.StepsLeft = b - 1
	Fn765(m, A, cu-A)
	a = m.M
	b = m.StepsLeft
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	goto gE
gs:
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB)+44)) = 6040
	*(*int32)(unsafe.Add(a, uint32(mB)+48)) = 8677773
	goto gt
at:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	An = *(*int32)(unsafe.Add(a, _consts[124]))
	cy = An << 2
	if cy == 0 {
		goto az
	}
	m1 = *(*int32)(unsafe.Add(a, _consts[153]))
	Ao = *(*int32)(unsafe.Add(a, uint32(m1)+20))
	Ap = *(*int32)(unsafe.Add(a, uint32(m1)+16))
	Aq = *(*int32)(unsafe.Add(a, _consts[152]))
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+24))
	cz = Ap
	cA = Ar
	f8 = Ao * 24
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f8 != 0 {
		goto gI
	}
	m4 = cA * cy
	m.StepsLeft = b - 1
	m5 = Fn4928(m, m4)
	a = m.M
	b = m.StepsLeft
	Av = m.ExcPending
	if Av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = m4
	*(*int32)(unsafe.Add(a, _consts[284])) = m5
	m6 = *(*int32)(unsafe.Add(a, _consts[152]))
	Aw = *(*int32)(unsafe.Add(a, uint32(m6)+20))
	Ax = *(*int32)(unsafe.Add(a, uint32(m6)+16))
	cB = Ax
	B = m5
	f9 = Aw * 24
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f9 != 0 {
		goto gK
	}
	m9 = *(*int32)(unsafe.Add(a, _consts[153]))
	na = *(*int32)(unsafe.Add(a, uint32(m9)+16))
	AC = *(*int32)(unsafe.Add(a, uint32(m9)+20))
	gc = B
	bc = na
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == na+AC*24 {
		goto az
	}
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if AD == 0 {
		ne = gc
		goto aA
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bc)))
	AE = *(*int32)(unsafe.Add(a, uint32(nb)+64))
	AF = *(*int32)(unsafe.Add(a, uint32(nb)+60))
	cC = AF
	C = gc
	gd = AE * 24
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gd == 0 {
		ne = C
		goto aA
	}
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(cC+8))))
	if AG == 0 {
		bd = C
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cC)))
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if AH != 1 {
		bd = C
		goto p
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+36))
	if gf&1 == 0 {
		goto gN
	}
	AI = *(*int32)(unsafe.Add(a, _consts[166]))
	nc = AI + gf
	AJ = *(*int32)(unsafe.Add(a, uint32(nc)))
	if AJ != 0 {
		bd = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(nc))) = C
gO:
	bd = C + cy
p:
	nd = 24
	cC = cC + nd
	C = bd
	gd = gd - nd
	goto gM
gx:
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(cw+8))))
	if Af != 0 {
		goto gP
	}
gQ:
	cw = cw + (Ac<<1&8 ^ 24)
	f6 = f6 - 1
	goto gw
gP:
	mV = *(*int32)(unsafe.Add(a, uint32(cw)))
	Ag = *(*int32)(unsafe.Add(a, uint32(mV)+44))
	*(*int32)(unsafe.Add(a, uint32(mV)+44)) = Ag + 1
	goto gQ
ay:
	ba = ba + 24
	goto gy
gA:
	mZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	Am = *(*int32)(unsafe.Add(a, uint32(mZ)+44))
	*(*int32)(unsafe.Add(a, uint32(mZ)+44)) = Am + 1
	goto gB
az:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	AK = m.G0
	q = AK - 32
	m.G0 = q
	AL = *(*int32)(unsafe.Add(a, _consts[285]))
	gg = base.B2i32(AL != 0)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(gg)
	AM = *(*int32)(unsafe.Add(a, _consts[137]))
	if AM != 1719 {
		goto gR
	}
	gh = gg
gS:
	AN = *(*int32)(unsafe.Add(a, _consts[138]))
	if AN != 1720 {
		goto gT
	}
	gi = gh
gU:
	AO = *(*int32)(unsafe.Add(a, _consts[145]))
	if AO != 0 {
		goto gV
	}
	ni = gi
gW:
	AP = *(*int32)(unsafe.Add(a, _consts[144]))
	if AP != 0 {
		goto gX
	}
gY:
	nj = 12712508
	cD = q + 15
	be = 1
	gj = *(*int32)(unsafe.Add(a, _consts[266]))
	nk = (gj + be) & 536870911
	*(*int32)(unsafe.Add(a, _consts[266])) = nk
	AR = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, _consts[267])) = AR + base.B2i32(uint32(nk) < uint32(gj)) + 0
	gk = gj & 63
	if gk != 0 {
		goto gZ
	}
	gl = cD
	bg = be
g0:
	if uint32(bg) < 64 {
		goto g1
	}
	m.StepsLeft = b - 1
	AT = Fn3175(m, nj, gl, bg&-64)
	a = m.M
	b = m.StepsLeft
	nn = AT
	gm = bg & 63
g2:
	if gm == 0 {
		goto aB
	}
	base.MemoryCopy(m, int32(12712532), nn, gm)
aB:
	cE = 0
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(cE)
	if 256 <= base.I32_extend16_s(cE) {
		goto g4
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(cE&255<<2)+uint32(_consts[286])))
	if A0 != 0 {
		goto g5
	}
g6:
	A4 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	cE = A4 + 1
	goto g3
gI:
	As = int32(*(*uint8)(unsafe.Add(a, uint32(cz+8))))
	if As != 0 {
		goto g7
	}
	m2 = cA
g8:
	m3 = 24
	cz = cz + m3
	cA = m2
	f8 = f8 - m3
	goto gH
g7:
	At = *(*int32)(unsafe.Add(a, uint32(cz)))
	Au = *(*int32)(unsafe.Add(a, uint32(At)+68))
	m2 = Au + cA
	goto g8
gK:
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(cB+8))))
	if Ay == 0 {
		bb = B
		goto q
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cB)))
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if Az != 1 {
		bb = B
		goto q
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+36))
	if gb&1 == 0 {
		goto g9
	}
	AA = *(*int32)(unsafe.Add(a, _consts[166]))
	m7 = AA + gb
	AB = *(*int32)(unsafe.Add(a, uint32(m7)))
	if AB != 0 {
		bb = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(m7))) = B
ha:
	bb = B + cy
q:
	m8 = 24
	cB = cB + m8
	B = bb
	f9 = f9 - m8
	goto gJ
g9:
	if gb != 0 {
		bb = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ga)+36)) = B
	goto ha
aA:
	gc = ne
	bc = bc + 24
	goto gL
gN:
	if gf != 0 {
		bd = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ge)+36)) = C
	goto gO
gR:
	nf = gg | 2
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(nf)
	gh = nf
	goto gS
gT:
	ng = gh | 4
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(ng)
	gi = ng
	goto gU
gV:
	nh = gi | 8
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(nh)
	ni = nh
	goto gW
gX:
	AQ = ni | 16
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(AQ)
	goto gY
gZ:
	nl = 12712532
	nm = nl + gk
	bf = 64 - gk
	if uint32(be) < uint32(bf) {
		goto hb
	}
	if bf != 0 {
		goto hc
	}
hd:
	m.StepsLeft = b - 1
	AS = Fn3175(m, nj, nl, 64)
	a = m.M
	b = m.StepsLeft
	gl = cD + bf
	bg = be - bf
	goto g0
hb:
	base.MemoryCopy(m, nm, cD, be)
	goto aB
hc:
	base.MemoryCopy(m, nm, cD, bf)
	goto hd
g1:
	nn = gl
	gm = bg
	goto g2
he:
	A5 = *(*int32)(unsafe.Add(a, _consts[270]))
	A6 = *(*int32)(unsafe.Add(a, _consts[271]))
	cH = A6
	gA = A5 * 24
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gA != 0 {
		goto hg
	}
	j = q + 16
	gJ = 12712508
	gK = 12712532
	nN = *(*int32)(unsafe.Add(a, _consts[266]))
	nO = 63
	cI = nN & nO
	Bg = 128
	*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[287]))) = uint8(Bg)
	cJ = cI ^ nO
	if 7 < uint32(cJ) {
		goto hh
	}
	if cJ != 0 {
		goto hi
	}
hj:
	nP = 64
	m.StepsLeft = b - 1
	Bh = Fn3175(m, gJ, gK, nP)
	a = m.M
	b = m.StepsLeft
	Bi = *(*int32)(unsafe.Add(a, _consts[266]))
	nQ = 0
	nR = nP
	nS = Bi
hk:
	nT = nR - 8
	if nT != 0 {
		goto hl
	}
hm:
	nU = nS << 3
	*(*int32)(unsafe.Add(a, _consts[288])) = nU
	*(*int32)(unsafe.Add(a, _consts[266])) = nU
	Bj = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, _consts[289])) = Bj
	m.StepsLeft = b - 1
	Bk = Fn3175(m, gJ, gK, 64)
	a = m.M
	b = m.StepsLeft
	Bl = *(*int32)(unsafe.Add(a, _consts[265]))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Bl)
	Bm = *(*int32)(unsafe.Add(a, _consts[265]))
	cK = 8
	Bn = int32(uint32(Bm) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(Bn)
	Bo = int32(*(*uint16)(unsafe.Add(a, _consts[290])))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(Bo)
	Bp = int32(*(*uint8)(unsafe.Add(a, _consts[291])))
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(Bp)
	Bq = *(*int32)(unsafe.Add(a, _consts[292]))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(Bq)
	Br = *(*int32)(unsafe.Add(a, _consts[292]))
	Bs = int32(uint32(Br) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(Bs)
	Bt = int32(*(*uint16)(unsafe.Add(a, _consts[293])))
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(Bt)
	Bu = int32(*(*uint8)(unsafe.Add(a, _consts[294])))
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(Bu)
	Bv = *(*int32)(unsafe.Add(a, _consts[264]))
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(Bv)
	Bw = *(*int32)(unsafe.Add(a, _consts[264]))
	Bx = int32(uint32(Bw) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+9)) = uint8(Bx)
	By = int32(*(*uint16)(unsafe.Add(a, _consts[295])))
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(By)
	Bz = int32(*(*uint8)(unsafe.Add(a, _consts[296])))
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(Bz)
	BA = *(*int32)(unsafe.Add(a, _consts[297]))
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(BA)
	BB = *(*int32)(unsafe.Add(a, _consts[297]))
	BC = int32(uint32(BB) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(BC)
	BD = int32(*(*uint16)(unsafe.Add(a, _consts[298])))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(BD)
	BE = int32(*(*uint8)(unsafe.Add(a, _consts[299])))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(BE)
	m.StepsLeft = b - 1
	Fn10581(m, gJ, 152)
	a = m.M
	b = m.StepsLeft
	cL = 12712672
	cM = j
	gL = 16
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gL != 0 {
		goto ho
	}
	gN = 1
	*(*uint8)(unsafe.Add(a, _consts[214])) = uint8(gN)
	m.G0 = q + 32
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
	*(*uint8)(unsafe.Add(a, _consts[300])) = uint8(gN)
	nV = *(*int32)(unsafe.Add(a, _consts[301]))
	if nV != 0 {
		goto hp
	}
hq:
	BL = *(*int32)(unsafe.Add(a, _consts[302]))
	*(*int32)(unsafe.Add(a, _consts[303])) = BL
	BM = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	BN = m.T0[BM].(func(*base.Module, int32, int32, int32) int32)(m, 8475139, 19, 1)
	a = m.M
	b = m.StepsLeft
	BO = m.ExcPending
	if BO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[304])) = BN
	nW = 0
hr:
	if nW != 0 {
		goto G
	}
	BP = 12716144
	BQ = *(*int32)(unsafe.Add(a, _consts[305]))
	gO = c + 32
	*(*int32)(unsafe.Add(a, _consts[305])) = gO
	nX = c + 24
	nY = 0
	if 0|base.B2i32(nX == nY) == nY {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
ht:
	goto he
g4:
	no = *(*int32)(unsafe.Add(a, _consts[152]))
	AU = *(*int32)(unsafe.Add(a, uint32(no)+20))
	np = *(*int32)(unsafe.Add(a, uint32(no)+16))
	gn = AU * 24
	gp = np
	gq = np + 20
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gn == 0 {
		goto ht
	}
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+8)))
	if AV != 0 {
		goto hv
	}
hw:
	gv = 24
	gn = gn - gv
	gp = gp + gv
	gq = gq + gv
	goto hu
hv:
	nq = 12712508
	nr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cF = nr + 16
	AW = *(*int32)(unsafe.Add(a, uint32(nr)+12))
	X = AW + 1
	gr = *(*int32)(unsafe.Add(a, _consts[266]))
	ns = (gr + X) & 536870911
	*(*int32)(unsafe.Add(a, _consts[266])) = ns
	AX = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, _consts[267])) = AX + base.B2i32(uint32(ns) < uint32(gr)) + int32(uint32(X)>>29)
	gs = gr & 63
	if gs != 0 {
		goto hx
	}
	gt = cF
	bi = X
hy:
	if uint32(bi) < 64 {
		goto hz
	}
	m.StepsLeft = b - 1
	AZ = Fn3175(m, nq, gt, bi&-64)
	a = m.M
	b = m.StepsLeft
	nv = AZ
	gu = bi & 63
hA:
	if gu == 0 {
		goto D
	}
	base.MemoryCopy(m, int32(12712532), nv, gu)
D:
	goto hw
hx:
	nt = 12712532
	nu = nt + gs
	bh = 64 - gs
	if uint32(X) < uint32(bh) {
		goto hB
	}
	if bh != 0 {
		goto hC
	}
hD:
	m.StepsLeft = b - 1
	AY = Fn3175(m, nq, nt, 64)
	a = m.M
	b = m.StepsLeft
	gt = cF + bh
	bi = X - bh
	goto hy
hB:
	if X == 0 {
		goto D
	}
	base.MemoryCopy(m, nu, cF, X)
	goto D
hC:
	base.MemoryCopy(m, nu, cF, bh)
	goto hD
hz:
	nv = gt
	gu = bi
	goto hA
g5:
	nw = 12712508
	cG = q + 16
	bj = 2
	gw = *(*int32)(unsafe.Add(a, _consts[266]))
	nx = (gw + bj) & 536870911
	*(*int32)(unsafe.Add(a, _consts[266])) = nx
	A1 = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, _consts[267])) = A1 + base.B2i32(uint32(nx) < uint32(gw)) + 0
	gx = gw & 63
	if gx != 0 {
		goto hE
	}
	gy = cG
	bl = bj
hF:
	if uint32(bl) < 64 {
		goto hG
	}
	m.StepsLeft = b - 1
	A3 = Fn3175(m, nw, gy, bl&-64)
	a = m.M
	b = m.StepsLeft
	nA = A3
	gz = bl & 63
hH:
	if gz == 0 {
		goto aC
	}
	base.MemoryCopy(m, int32(12712532), nA, gz)
aC:
	goto g6
hE:
	ny = 12712532
	nz = ny + gx
	bk = 64 - gx
	if uint32(bj) < uint32(bk) {
		goto hI
	}
	if bk != 0 {
		goto hJ
	}
hK:
	m.StepsLeft = b - 1
	A2 = Fn3175(m, nw, ny, 64)
	a = m.M
	b = m.StepsLeft
	gy = cG + bk
	bl = bj - bk
	goto hF
hI:
	base.MemoryCopy(m, nz, cG, bj)
	goto aC
hJ:
	base.MemoryCopy(m, nz, cG, bk)
	goto hK
hG:
	nA = gy
	gz = bl
	goto hH
hg:
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(cH+8))))
	if A7 == 0 {
		goto h
	}
	nB = 12712508
	nC = *(*int32)(unsafe.Add(a, uint32(cH)))
	bm = *(*int32)(unsafe.Add(a, uint32(nC)+20))
	m.StepsLeft = b - 1
	A8 = Fn10596(m, bm)
	a = m.M
	b = m.StepsLeft
	Y = A8 + 1
	gB = *(*int32)(unsafe.Add(a, _consts[266]))
	nD = (gB + Y) & 536870911
	*(*int32)(unsafe.Add(a, _consts[266])) = nD
	A9 = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, _consts[267])) = A9 + base.B2i32(uint32(nD) < uint32(gB)) + int32(uint32(Y)>>29)
	gC = gB & 63
	if gC != 0 {
		goto hL
	}
	gD = bm
	bo = Y
hM:
	if uint32(bo) < 64 {
		goto hN
	}
	m.StepsLeft = b - 1
	Bb = Fn3175(m, nB, gD, bo&-64)
	a = m.M
	b = m.StepsLeft
	nG = Bb
	gE = bo & 63
hO:
	if gE == 0 {
		goto E
	}
	base.MemoryCopy(m, int32(12712532), nG, gE)
E:
	al = *(*int32)(unsafe.Add(a, uint32(nC)+48))
	if al == 0 {
		goto h
	}
	nH = 12712508
	m.StepsLeft = b - 1
	Bc = Fn10596(m, al)
	a = m.M
	b = m.StepsLeft
	Z = Bc + 1
	gF = *(*int32)(unsafe.Add(a, _consts[266]))
	nI = (gF + Z) & 536870911
	*(*int32)(unsafe.Add(a, _consts[266])) = nI
	Bd = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, _consts[267])) = Bd + base.B2i32(uint32(nI) < uint32(gF)) + int32(uint32(Z)>>29)
	gG = gF & 63
	if gG != 0 {
		goto hP
	}
	gH = al
	bq = Z
hQ:
	if uint32(bq) < 64 {
		goto hR
	}
	m.StepsLeft = b - 1
	Bf = Fn3175(m, nH, gH, bq&-64)
	a = m.M
	b = m.StepsLeft
	nL = Bf
	gI = bq & 63
hS:
	if gI == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(12712532), nL, gI)
h:
	nM = 24
	cH = cH + nM
	gA = gA - nM
	goto hf
hL:
	nE = 12712532
	nF = nE + gC
	bn = 64 - gC
	if uint32(Y) < uint32(bn) {
		goto hT
	}
	if bn != 0 {
		goto hU
	}
hV:
	m.StepsLeft = b - 1
	Ba = Fn3175(m, nB, nE, 64)
	a = m.M
	b = m.StepsLeft
	gD = bm + bn
	bo = Y - bn
	goto hM
hT:
	if Y == 0 {
		goto E
	}
	base.MemoryCopy(m, nF, bm, Y)
	goto E
hU:
	base.MemoryCopy(m, nF, bm, bn)
	goto hV
hN:
	nG = gD
	gE = bo
	goto hO
hP:
	nJ = 12712532
	nK = nJ + gG
	bp = 64 - gG
	if uint32(Z) < uint32(bp) {
		goto hW
	}
	if bp != 0 {
		goto hX
	}
hY:
	m.StepsLeft = b - 1
	Be = Fn3175(m, nH, nJ, 64)
	a = m.M
	b = m.StepsLeft
	gH = al + bp
	bq = Z - bp
	goto hQ
hW:
	if Z == 0 {
		goto h
	}
	base.MemoryCopy(m, nK, al, Z)
	goto h
hX:
	base.MemoryCopy(m, nK, al, bp)
	goto hY
hR:
	nL = gH
	gI = bq
	goto hS
hh:
	nQ = cI + 1
	nR = cJ
	nS = nN
	goto hk
hi:
	base.MemoryFill(m, cI+12712533, int32(0), cJ)
	goto hj
hl:
	base.MemoryFill(m, nQ+gK, int32(0), nT)
	goto hm
ho:
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(BF)>>4))+uint32(_consts[306]))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(BG)
	gM = 1
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(BH&15)+uint32(_consts[306]))))
	*(*uint8)(unsafe.Add(a, uint32(cL+gM))) = uint8(BI)
	cL = cL + 2
	cM = cM + gM
	gL = gL - gM
	goto hn
hp:
	*(*int32)(unsafe.Add(a, _consts[301])) = 0
	m.StepsLeft = b - 1
	BJ = m.T0[nV].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	if BJ != 0 {
		nW = -1
		goto hr
	}
	goto hq
hZ:
	nZ = 0
	v = BQ
	D = e
	goto aI
hs:
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = nX
	goto hZ
F:
	*(*int32)(unsafe.Add(a, _consts[305])) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = D
	m.StepsLeft = b - 1
	Fn1415(m)
	a = m.M
	b = m.StepsLeft
	B0 = m.ExcPending
	if B0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = v
	m.StepsLeft = b - 1
	Fn1356(m)
	a = m.M
	b = m.StepsLeft
	B1 = m.ExcPending
	if B1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1357(m)
	a = m.M
	b = m.StepsLeft
	B2 = m.ExcPending
	if B2 != 0 {
		goto a
	}
	B3 = 1
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(B3)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = D
	m.StepsLeft = b - 1
	Fn10353(m)
	a = m.M
	b = m.StepsLeft
	B4 = m.ExcPending
	if B4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = v
	m.StepsLeft = b - 1
	Fn4999(m, 1, 0)
	a = m.M
	b = m.StepsLeft
	B5 = m.ExcPending
	if B5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = v
	B6 = *(*int32)(unsafe.Add(a, _consts[111]))
	if B6 != 0 {
		goto aD
	}
	n3 = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[110])) = n3
	m.StepsLeft = b - 1
	n4 = Fn4978(m, n3+1)
	a = m.M
	b = m.StepsLeft
	B7 = m.ExcPending
	if B7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = n4
	B8 = *(*int32)(unsafe.Add(a, _consts[108]))
	n5 = B8 + 1
	if n5 == 0 {
		goto aD
	}
	B9 = *(*int32)(unsafe.Add(a, _consts[109]))
	base.MemoryCopy(m, n4, B9, n5)
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = v
	Ca = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[173])) = Ca
	Cb = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[172])) = Cb
	Cc = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[174])) = Cc
	gW = n2
	goto r
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = D
	m.StepsLeft = b - 1
	BR = Fn10596(m, cO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn4501(m, 12628508, cO, BR)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto h0
	}
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+8)))
	if BS == 4 {
		goto h1
	}
	n1 = 0
	m.StepsLeft = b - 1
	BU = Fn4660(m, cP, n1)
	a = m.M
	b = m.StepsLeft
	BV = m.ExcPending
	if BV != 0 {
		goto a
	}
	gR = n1
	gS = BU
aE:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = gS
	if gR != 0 {
		goto aF
	}
	BW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if BW == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	BX = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[307])))
	BY = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[308])))
	m.StepsLeft = b - 1
	Fn4464(m, BX, BY, c)
	a = m.M
	b = m.StepsLeft
	BZ = m.ExcPending
	if BZ != 0 {
		goto a
	}
aF:
	gQ = gQ + 4
	goto aK
h0:
	gR = -1
	gS = 0
	goto aE
h1:
	BT = *(*int32)(unsafe.Add(a, uint32(cP)))
	gR = 0
	gS = BT
	goto aE
aN:
	n6 = int32(Cw)
	m.G0 = c
	n7 = *(*int32)(unsafe.Add(a, uint32(n6+4)))
	gT = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = c + 24
	gU = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	if base.B2i32(n9 == gU)|base.B2i32(n8 == gU) == gU {
		goto h2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h3:
	if gV != 0 {
		goto h4
	}
	m.StepsLeft = b - 1
	Fn10404(m, gT, n7)
	a = m.M
	b = m.StepsLeft
	Ch = m.ExcPending
	if Ch != 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h2:
	Ce = *(*int32)(unsafe.Add(a, uint32(gT)))
	if Ce == n8 {
		goto h5
	}
	gV = 0
h6:
	goto h3
h5:
	gV = n9
	goto h6
h4:
	Cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	Cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	g0 = gV
	g1 = n7
	d = Cg
	h = Cf
	goto aG
}
