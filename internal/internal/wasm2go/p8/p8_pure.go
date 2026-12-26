package p8

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p2"
	"math"
	"unsafe"
)

func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, f1, f2, f3, f4, f5, f6, bz, f7, bA, bB, f8, c, f9, s, bC int32
	var ga, bD, gb, Y, gc, gd, bE, bF, ge, gf, Q, gg, gh, q, gi, gj int32
	var gk, gl, bG, aJ, gm, bH, gn, gp, bI, gq, bJ, gr, gs, Z, gt, bK int32
	var gu, gv, gw, gx, gy, gz, bL, gA, bM, gB, gC, aK, bN, e, gD, gE int32
	var gF, bO, gG, bP, gH, gI, gJ, bQ, gK, bR, gL, gM, gN, bS, aa, gO int32
	var bT, gP, gQ, gR, gS, gT, gU, bU, gV, bV, gW, gX, bW, bX, gY, gZ int32
	var g0, g1, g2, g3, bY, g4, bZ, g5, g6, g7, b0, g8, b1, g9, ha, hb int32
	var b2, b3, hc, hd, he, b4, b5, b6, aL, hf, hg, b7, hh, b8, hi, hj int32
	var aM, hk, b9, hl, hm, hn, ab, ho, ac, hp, ca, cb, cc, hq, hr, ad int32
	var hs, ht, hu, cd, hv, hw, ae, hx, hy, ce, cf, hz, af, hA, hB, ag int32
	var cg, hC, ch, hD, hE, hF, hG, hH, hI, hJ, hK, ci, hL, cj, hM, hN int32
	var hO, hP, ck, hQ, cl, hR, cm, hS, hT, ah, hU, cn, hV, co, hW, hX int32
	var cp, hY, hZ, h0, cq, aN, h1, h2, h3, h4, cr, h5, h6, cs, h7, R int32
	var h8, h9, ia, ct, ib, ic, id, ie, ig, aO, C, ih, cu, ii, ij, ik int32
	var il, aP, im, in, io, ip, cv, iq, ir, is, it, iu, iv, aQ, iw, ix int32
	var iy, iz, cw, iA, iB, cx, iC, iD, iE, iF, cy, iG, iH, cz, iI, iJ int32
	var iK, cA, ai, cB, iL, iM, iN, iO, iP, iQ, iR, iS, iT, cC, iU, cD int32
	var iV, iW, iX, iY, cE, iZ, cF, i0, cG, i1, i2, aj, i3, cH, i4, cI int32
	var i5, i6, cJ, i7, i8, i9, ja, jb, cK, jc, jd, je, cL, jf, cM, jg int32
	var jh, cN, ji, jj, jk, jl, cO, jm, cP, jn, jo, cQ, jp, jq, jr, js int32
	var jt, ju, jv, jw, cR, jx, cS, jy, jz, cT, cU, jA, jB, jC, aR, jD int32
	var jE, cV, jF, cW, jG, jH, cX, jI, jJ, jK, aS, jL, jM, cY, jN, cZ int32
	var jO, jP, jQ, jR, jS, ak, jT, al, jU, jV, jW, jX, jY, c0, c1, jZ int32
	var c2, j0, j1, j2, aT, j3, j4, t, c3, aU, j5, j6, am, c4, j7, c5 int32
	var j8, j9, ka, kb, kc, c6, kd, c7, ke, c8, kf, c9, kg, kh, ki, da int32
	var db, kj, dc, kk, kl, km, kn, ko, kp, dd, kq, de, kr, ks, kt, df int32
	var dg, ku, dh, kv, kw, di, kx, ky, kz, dj, kA, kB, kC, kD, dk, kE int32
	var dl, kF, kG, kH, dm, kI, dn, do, kJ, kK, dp, kL, k, kM, kN, kO int32
	var kP, dq, kQ, kR, dr, kS, kT, kU, kV, ds, kW, dt, kX, kY, kZ, k0 int32
	var k1, k2, du, k3, dv, k4, k5, k6, dw, k7, dx, k8, k9, la, lb, lc int32
	var dy, ld, dz, le, lf, lg, dA, lh, dB, li, lj, dC, lk, ll, dD, lm int32
	var ln, dE, lo, dF, lp, lq, lr, dG, ls, dH, lt, lu, lv, an, lw, lx int32
	var ly, dI, lz, dJ, lA, lB, lC, dK, lD, dL, lE, lF, aV, lG, dM, lH int32
	var lI, dN, lJ, dO, lK, lL, ao, lM, dP, lN, dQ, lO, lP, lQ, lR, aW int32
	var u, lS, r, lT, aX, lU, lV, aY, lW, ap, dR, lX, lY, v, lZ, dS int32
	var dT, dU, l5, aZ, aq, S, dV, l6, dW, l7, l8, dX, l9, ma, mb, dY int32
	var mc, md, n, dZ, me, mf, d0, mg, mh, mi, d1, mj, mk, d2, ml, a0 int32
	var a1, mm, mn, a2, mo, d3, w, mp, d4, mq, mr, ms, d5, d6, a3, d7 int32
	var d8, mt, ar, mu, mv, x, d9, mw, ea, mx, eb, my, ec, mz, L, D int32
	var ed, mA, mB, a4, mC, ee, mD, mE, mF, mG, y, ef, mH, T, mI, a5 int32
	var a6, mJ, eg, as, mK, mL, mM, mN, at, eh, mO, mP, mQ, mR, mS, mT int32
	var mU, mV, ei, mW, mX, ej, mY, ek, mZ, a7, m0, m1, U, m2, m3, el int32
	var E, au, a8, a9, m4, m5, m6, m7, ba, bb, m8, m9, em, na, nb, en int32
	var nc, eo, nd, ep, ne, nf, bc, bd, ng, nh, ni, nj, eq, nk, nl, nm int32
	var nn, no, F, np, nq, nr, er, ns, nt, es, nu, et, nv, nw, nx, ny int32
	var nz, nA, nB, nC, nD, eu, nE, ev, ew, nF, av, nG, ex, nH, ey, nI int32
	var ez, nJ, nK, aw, nL, eA, eB, eC, nM, nN, ax, nO, eD, nP, eE, nQ int32
	var nR, nS, V, nT, nU, nV, nW, eF, nX, nY, eG, nZ, eH, n0, n1, eI int32
	var n2, n3, n4, n5, n6, eJ, n7, eK, n8, n9, be, oa, o, z, eL, f int32
	var ay, eM, eN, eO, eP, az, bf, g, p, ob, oc, bg, od, oe, eQ, of int32
	var og, oh, oi, oj, ok, ol, om, on, oo, op, oq, eR, or, os, ot, ou int32
	var ov, ow, eS, ox, oy, oz, oA, oB, oC, N, A, eT, eU, eV, eW, oD int32
	var eX, oE, eY, oF, eZ, G, oG, oH, oI, H, oJ, e0, e1, e2, oK, bh int32
	var e3, oL, aA, oM, oN, W, e4, oO, oP, bi, bj, oQ, e5, oR, oS, e6 int32
	var oT, oU, aB, e7, e8, oV, e9, bk, oW, oX, oY, oZ, fa, aC, o0, o1 int32
	var fb, i, I, o2, o3, B, bl, bm, o4, aD, fc, X, o5, bn, bo, fd int32
	var fe, O, aE, o6, o7, ff, P, o8, o9, pa, pb, pc, fg, pd, fh, pe int32
	var j, fi, pf, pg, bp, bq, ph, fj, br, fk, aF, aG, pi, fl, pj, pk int32
	var fm, bs, fn, bt, bu, fo, pl, pm, pn, po, pp, pq, fp, J, pr, ps int32
	var bv, pt, fq, pu, fr, fs, aH, pv, pw, bw, ft, px, py, pz, pA, fu int32
	var pB, pC, pD, pE, pF, pG, h, fv, fw, fx, pH, bx, fy, pI, aI, pJ int32
	var pK, fz, pL, fA, pM, pN, pO, fB, pP, fC, pQ, pR, pS, fD, pT, pU int32
	var fE, pV, fF, pW, pX, pY, fG, pZ, fH, p0, p1, p2, fI, fJ, p3, fK int32
	var p4, p5, fL, fM, p6, p7, fN, p8, fO, p9, qa, qb, fP, fQ, qc, fR int32
	var qd, qe, fS, qf, fT, qg, qh, fU, qi, qj, fV, qk, fW, ql, qm, qn int32
	var d int32
	var qo, qp, qq, qr, qs, qt, qu, qv int64
	var qw, fX, fY, K, fZ, by, f0 float64
	_, _, _, _, _, _, _, _, _, _ = f1, f4, gD, gZ, g1, j8, mU, ny, nB, pf
	l = 0
	if l2 != 0 {
		goto az
	}
	bA = l
	bB = l
aA:
	f8 = m.G0
	c = f8 - 80
	m.G0 = c
	f9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(f9)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch s - 512 {
	case 0:
		goto aB
	case 1, 2:
		goto aC
	case 3, 6, 7, 8, 14, 16, 17:
		goto C
	case 4:
		goto aD
	case 5:
		goto aE
	case 9:
		goto aF
	case 10, 11:
		goto aG
	case 12:
		goto aH
	case 13:
		goto aI
	case 15:
		goto aJ
	case 18:
		goto aK
	default:
	}
	switch s + -64 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	switch s - 259 {
	case 0:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	default:
	}
	switch s - 770 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	if s == 2 {
		goto aT
	}
	if s == 129 {
		goto aU
	}
	if s == 269 {
		goto aV
	}
	if s == 275 {
		goto aW
	}
	if s != 777 {
		goto C
	}
	bC = -1
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if ga != 0 {
		d = bC
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bE
	if bD != 0 {
		goto aX
	}
	Q = bE
aY:
	m.StepsLeft = b - 1
	gg = Fn4116(m, gd)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn2630(m, gg)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = gj | 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = Y
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if gk&64 == 0 {
		goto aZ
	}
	bG = 6
a0:
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = bG
	if Q != 0 {
		goto a1
	}
a2:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if gp == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gq = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = gq - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, gr)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
c:
	d = 0
b:
	m.G0 = c + 80
	if l2 != 0 {
		goto a3
	}
a4:
	m.StepsLeft = b
	return d
az:
	f1 = 11253664
	f2 = *(*int32)(unsafe.Add(a, _consts[1]))
	f3 = *(*int32)(unsafe.Add(a, uint32(l2)+316))
	*(*int32)(unsafe.Add(a, _consts[1])) = f3
	f4 = 11253668
	f5 = *(*int32)(unsafe.Add(a, _consts[2]))
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if f6&65534 == 64 {
		goto a5
	}
	bz = 4
a6:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1+bz)))
	*(*int32)(unsafe.Add(a, _consts[2])) = f7
	bA = f2
	bB = f5
	goto aA
a5:
	bz = 20
	goto a6
e:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if qj == 0 {
		goto D
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	qk = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = qk - 1
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	if fW != 0 {
		goto D
	}
	ql = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, ql)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
D:
	qn = *(*int32)(unsafe.Add(a, _consts[3]))
	if qn != 0 {
		d = cp
		goto b
	}
	goto c
k:
	m.StepsLeft = b - 1
	fS = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = fS
	m.StepsLeft = b - 1
	fT = Fn4464(m, fS, 0, c - -64)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+9)))
	if qh == 0 {
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	qi = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = qi + 1
	goto e
f:
	d = -1
	goto b
E:
	fM = 0
	m.StepsLeft = b - 1
	Fn4551(m, fM, fL, fM)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if p7 == 0 {
		goto F
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p8 = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = p8 - 1
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO
	if fO != 0 {
		goto F
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, p9)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
F:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if qb == 0 {
		goto f
	}
	fP = -1
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	qc = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = qc - 1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
	if fR != 0 {
		d = fP
		goto b
	}
	qd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4336(m, qd)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	d = fP
	goto b
G:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if pU == 0 {
		goto H
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	pV = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = pV - 1
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF
	if fF != 0 {
		goto H
	}
	pW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, pW)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
H:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if pY == 0 {
		goto I
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pZ = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = pZ - 1
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH
	if fH != 0 {
		goto I
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, p0)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
I:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if p2 == 0 {
		goto f
	}
	fI = -1
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	p3 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = p3 - 1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	if fK != 0 {
		d = fI
		goto b
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4336(m, p4)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	d = fI
	goto b
aB:
	nS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if nS != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8474265, 0)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	nn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+8))
	F = -1
	np = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	nq = Fn321(m, c+48, np, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	if nq != 0 {
		d = F
		goto b
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if er != 6 {
		goto a8
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l2 != 0 {
		goto a9
	}
	ev = l
	ew = c
ba:
	nF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	av = Fn178(m, no, nx, l2, nF)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if l2 != 0 {
		goto bb
	}
bc:
	if av == 0 {
		goto bd
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	nL = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nL
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	if eA&65280 == 0 {
		goto J
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if eB&15 != 8 {
		goto be
	}
	eC = 0
bf:
	if eC == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn4341(m, l0)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
J:
	ax = 0
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if nO == ax {
		d = ax
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nP = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = nP - 1
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	if eE != 0 {
		d = ax
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, nQ)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	d = ax
	goto b
aJ:
	a4 = -1
	mC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ee = Fn322(m, mC, l2)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if ee == 0 {
		d = a4
		goto b
	}
	m.StepsLeft = b - 1
	mE = Fn2846(m, l0, ee)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if mE != 0 {
		d = a4
		goto b
	}
	mG = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(mG)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+8))
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if mH != 0 {
		goto bh
	}
	U = ef << 4
	if 32769 <= uint32(U) {
		goto bi
	}
	el = c - (U+15)&-16
	m.G0 = el
	E = el
bj:
	au = 0
	a8 = E
	a9 = y + 12
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(au) < uint32(m4) {
		goto bl
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)))
	na = *(*int32)(unsafe.Add(a, uint32(em)+20))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+64))
	m.StepsLeft = b - 1
	en = m.T0[nb].(func(*base.Module, int32) int32)(m, em)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if en != 0 {
		goto bm
	}
bn:
	bc = E
	bd = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ng = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(ng) <= uint32(bd) {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn4337(m, bc)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	bc = bc + 16
	bd = bd + 1
	goto bo
i:
	ed = 0
	mA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	Fn2463(m, l0, D, mA, L, ed)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	d = ed
	goto b
aD:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if a1&1 != 0 {
		goto bq
	}
	a2 = a1
br:
	if a2 != 0 {
		L = 0
		D = a2
		goto i
	}
	mo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(mo)+8))
	m.StepsLeft = b - 1
	w = Fn4417(m, d3, 0)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d4 = Fn2973(m, w)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if d4 != 0 {
		x = d4
		goto r
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(mr)+2)))
	if ms == 0 {
		goto bs
	}
	d5 = w + 16
	d6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a3 = d6
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 0 {
		goto bu
	}
	d7 = a3 - 1
	d8 = d7 + d5
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if mt != 92 {
		a3 = d7
		goto bt
	}
	ar = d8
bv:
	if ar == 0 {
		x = 0
		goto r
	}
	m.StepsLeft = b - 1
	mu = Fn2974(m, ar+1, d6+d5+(ar^-1))
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	x = mu
r:
	d9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if d9&64 != 0 {
		goto s
	}
	mw = *(*int32)(unsafe.Add(a, uint32(w)))
	ea = mw - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ea
	if ea != 0 {
		goto s
	}
	if d9&128 != 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn4610(m, w)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
s:
	if x != 0 {
		goto bx
	}
	ec = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d3 + ec
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8563291, c+ec)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto f
aR:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = -1
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	r = Fn322(m, lS, l2)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if r == 0 {
		d = u
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if aX&1 != 0 {
		goto by
	}
	aY = aX
bz:
	if aY != 0 {
		L = r
		D = aY
		goto i
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(lW)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+256))
	if dR != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	v = Fn4427(m, r+40, ap)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if v != 0 {
		goto bB
	}
	mb = *(*int32)(unsafe.Add(a, uint32(r)+216))
	if mb != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn2950(m, r, ap)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	d = u
	goto b
aN:
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn2456(m, l0, lQ, l2, l2, 0)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	d = l
	goto b
aC:
	k = -1
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	kN = Fn321(m, c - -64, kM, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN != 0 {
		d = k
		goto b
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if kP == 1 {
		goto bD
	}
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kQ != 514 {
		goto K
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if kR != 1 {
		goto K
	}
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dr
	goto c
C:
	dp = 0
	m.StepsLeft = b - 1
	Fn4551(m, dp, 8454931, dp)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto f
aU:
	jQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if jQ == 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	jR = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = jR
	ak = l
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(jT) <= uint32(ak) {
		d = l
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1+12+ak<<2)))
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if jU == 258 {
		goto bG
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if c9 != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
bI:
	km = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	kn = Fn321(m, c+48, km, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	if kn != 0 {
		goto bJ
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if kx == 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	kB = Fn2865(m, di, c - -64, c+48)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if kB == -1 {
		goto G
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if kD == 0 {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kE = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = kE - 1
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	if dl != 0 {
		goto L
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, kF)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
L:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if kH == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kI = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = kI - 1
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	if dn != 0 {
		goto l
	}
	do = c + 48
bL:
	kJ = *(*int32)(unsafe.Add(a, uint32(do)))
	m.StepsLeft = b - 1
	Fn4336(m, kJ)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
l:
	ak = ak + 1
	goto bF
aP:
	cX = c + 48
	jI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	jJ = Fn321(m, cX, jI, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if jJ != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	m.StepsLeft = b - 1
	aS = Fn4367(m, l0, c - -64, cX)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if jM == 0 {
		d = aS
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jN = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = jN - 1
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	if cZ != 0 {
		d = aS
		goto b
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, jO)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	d = aS
	goto b
aO:
	cU = c + 48
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	jB = Fn321(m, cU, jA, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if jB != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	m.StepsLeft = b - 1
	aR = Fn4362(m, l0, c - -64, cU)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if jE == 0 {
		d = aR
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jF = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = jF - 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if cW != 0 {
		d = aR
		goto b
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, jG)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	d = aR
	goto b
aK:
	jp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	jq = Fn321(m, c - -64, jp, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if jq != 0 {
		goto f
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if 2 <= uint32(js) {
		goto bM
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ju = Fn321(m, l0, jt, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if jw == 0 {
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jx = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = jx - 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	if cS != 0 {
		goto M
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, jy)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
M:
	if ju != 0 {
		goto bN
	}
	cT = 0
bO:
	d = cT
	goto b
aS:
	cJ = c - -64
	i7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	i8 = Fn321(m, cJ, i7, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if i8 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ja = Fn4375(m, cJ)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja != 0 {
		goto bP
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	jj = Fn321(m, l0, ji, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if jl == 0 {
		goto N
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jm = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = jm - 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if cP != 0 {
		goto N
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, jn)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
N:
	if jj != 0 {
		goto bQ
	}
	cQ = 0
bR:
	d = cQ
	goto b
aI:
	ai = -1
	cB = c - -64
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	iM = Fn321(m, cB, iL, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if iM != 0 {
		d = ai
		goto b
	}
	m.StepsLeft = b - 1
	iO = Fn4375(m, cB)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if iO != 0 {
		goto bS
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	iR = Fn321(m, c+48, iQ, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if iR != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	iX = Fn4375(m, c+48)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if iX != 0 {
		goto bU
	}
	cE = 2
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cE
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if iZ == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i0 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = i0 - 1
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	if cG != 0 {
		goto t
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, i1)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
t:
	aj = 0
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if i3 == aj {
		d = aj
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = i4 - 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	if cI != 0 {
		d = aj
		goto b
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, i5)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	d = aj
	goto b
aQ:
	cp = -1
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	hZ = Fn321(m, c - -64, hY, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ != 0 {
		d = cp
		goto b
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if cq == aN {
		goto bW
	}
	switch cq - 5 {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2:
		goto bZ
	case 3:
		goto b0
	case 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto b1
	case 13:
		goto b2
	default:
	}
	m.StepsLeft = b - 1
	h2 = Fn4350(m, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h2
	goto e
aH:
	ag = -1
	cg = c - -64
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = c + 47
	m.StepsLeft = b - 1
	hD = Fn321(m, cg, hC, l2, ch, l4)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if hD != 0 {
		d = ag
		goto b
	}
	m.StepsLeft = b - 1
	hF = Fn4375(m, cg)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
u:
	ah = 0
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if hU == ah {
		d = ah
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hV = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = hV - 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	if co != 0 {
		d = ah
		goto b
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, hW)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	d = ah
	goto b
aW:
	if l2 == 0 {
		goto b4
	}
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if hw == 1 {
		goto b5
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ce == 0 {
		goto b6
	}
	af = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if hA&64 != 0 {
		goto b7
	}
	hB = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = hB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto c
aT:
	if l2 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	hu = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = hu
	d = l
	goto b
aM:
	hm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	ab = Fn179(m, hm, l2, hn)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if ab != 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto f
aL:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hk
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	if b9&65280 == 0 {
		d = l
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = hl + 1
	d = l
	goto b
aV:
	b3 = c - -64
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	hd = Fn321(m, b3, hc, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if hd != 0 {
		goto f
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if b4 == 14 {
		goto ca
	}
	b5 = 0
cb:
	if b4 == 13 {
		goto cc
	}
	b6 = b5
cd:
	m.StepsLeft = b - 1
	aL = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, l0, b3)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if hg == 0 {
		d = aL
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hh = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = hh - 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b8 != 0 {
		d = aL
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, hi)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	d = aL
	goto b
aG:
	aa = -1
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = c + 47
	m.StepsLeft = b - 1
	gP = Fn321(m, c - -64, gO, l2, bT, l4)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if gP != 0 {
		d = aa
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	gS = Fn321(m, c+48, gR, l2, bT, l4)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS != 0 {
		goto ce
	}
	bW = c + 48
	bX = c - -64
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if gY == 522 {
		goto cf
	}
	m.StepsLeft = b - 1
	g1 = Fn4405(m, l0, bW, bX)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
cg:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if g3 == 0 {
		goto O
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = g4 - 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bZ != 0 {
		goto O
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, g5)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
O:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if g7 == 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	if b1 != 0 {
		goto P
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, g9)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
P:
	hb = *(*int32)(unsafe.Add(a, _consts[3]))
	if hb != 0 {
		goto ch
	}
	b2 = 0
ci:
	d = b2
	goto b
aF:
	Z = -1
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = c + 47
	m.StepsLeft = b - 1
	gu = Fn321(m, c - -64, gt, l2, bK, l4)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		d = Z
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	gx = Fn321(m, c+48, gw, l2, bK, l4)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx != 0 {
		goto cj
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch aK - 1 {
	case 0:
		bN = 379
		goto Q
	case 1:
		goto ck
	case 2:
		goto cl
	case 3:
		goto cm
	case 4:
		goto cn
	case 5:
		goto co
	case 6:
		goto cp
	case 7:
		goto R
	case 8:
		goto cq
	case 9:
		goto cr
	case 10:
		goto cs
	case 11:
		goto ct
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto cu
	case 14:
		goto cv
	case 15:
		goto cw
	case 16:
		goto cx
	case 17, 47:
		goto cy
	case 18:
		goto cz
	case 19:
		goto cA
	case 20:
		goto cB
	default:
	}
	if aK == 53 {
		goto R
	}
	if aK == 170 {
		goto cC
	}
cw:
	e = 1437
d:
	m.StepsLeft = b - 1
	gD = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, c - -64, c+48)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if gF == 0 {
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gG = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = gG - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto S
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, gH)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
S:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if gJ == 0 {
		goto T
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = gK - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto T
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, gL)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
T:
	gN = *(*int32)(unsafe.Add(a, _consts[3]))
	if gN != 0 {
		goto cD
	}
	bS = 0
cE:
	d = bS
	goto b
aX:
	bF = c - -64
	m.StepsLeft = b - 1
	ge = Fn321(m, bF, bD, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge != 0 {
		d = bC
		goto b
	}
	Q = bF
	goto aY
a:
	m.StepsLeft = b
	return 0
aZ:
	gl = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = gl + 1
	bG = 262
	goto a0
a1:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	gm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = bH
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = gm
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = aJ
	if bH&65280 != 0 {
		goto cF
	}
cG:
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = 0
	goto a2
cF:
	gn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gn + 1
	goto cG
cj:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if gz == 0 {
		d = Z
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gA = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = gA - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM != 0 {
		d = Z
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, gB)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	d = Z
	goto b
Q:
	e = bN
	goto d
ck:
	bN = 1452
	goto Q
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	e = 1451
	goto d
cs:
	e = 1450
	goto d
cr:
	e = 1449
	goto d
cq:
	e = 1448
	goto d
cC:
	e = 1447
	goto d
cB:
	e = 85
	goto d
cA:
	e = 84
	goto d
cz:
	e = 1446
	goto d
cy:
	e = 1445
	goto d
cx:
	e = 1444
	goto d
R:
	e = 1443
	goto d
cp:
	e = 1442
	goto d
co:
	e = 1441
	goto d
cn:
	e = 1440
	goto d
cm:
	e = 1439
	goto d
ct:
	e = 1438
	goto d
cl:
	e = 380
	goto d
cD:
	bS = -1
	goto cE
ce:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if gU == 0 {
		d = aa
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = gV - 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bV != 0 {
		d = aa
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, gW)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	d = aa
	goto b
cf:
	m.StepsLeft = b - 1
	gZ = Fn4404(m, l0, bW, bX)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto cg
ch:
	b2 = -1
	goto ci
ca:
	b5 = 1436
	goto cb
cc:
	b6 = 1435
	goto cd
b9:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	hp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hp
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	if ca&65280 == 0 {
		d = l
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cb&15 != 8 {
		goto cH
	}
	cc = 0
cI:
	if cc == 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	Fn4341(m, l0)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	d = l
	goto b
cH:
	cc = cb & 128
	goto cI
cJ:
	hq = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = hq + 1
	d = l
	goto b
b8:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if hs&64 == 0 {
		ht = *(*int32)(unsafe.Add(a, uint32(ad)))
		*(*int32)(unsafe.Add(a, uint32(ad))) = ht + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
b4:
	cd = 0
	m.StepsLeft = b - 1
	Fn4551(m, cd, 8477280, cd)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto f
b5:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if hx&64 == 0 {
		hy = *(*int32)(unsafe.Add(a, uint32(ae)))
		*(*int32)(unsafe.Add(a, uint32(ae))) = hy + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
b6:
	cf = 0
	m.StepsLeft = b - 1
	Fn4551(m, cf, 8403653, cf)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto f
b7:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
b3:
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	hI = Fn321(m, c+48, hH, l2, ch, l4)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if hI != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	hO = Fn4375(m, c+48)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO != 0 {
		goto cL
	}
	ck = 2
cM:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ck
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if hQ == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hR = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = hR - 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	if cm != 0 {
		goto u
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, hS)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto u
cK:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if hK == 0 {
		d = ag
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hL = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = hL - 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if cj != 0 {
		d = ag
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, hM)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	d = ag
	goto b
cL:
	ck = 3
	goto cM
bW:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h1
	qo = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qo
	goto c
b2:
	m.StepsLeft = b - 1
	iJ = Fn4375(m, c - -64)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if iJ != 0 {
		goto cN
	}
	cA = 2
cO:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cA
	goto e
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	ir = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	is = Fn2630(m, ir)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = is
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	switch iu - 1 {
	case 0:
		goto e
	default:
	case 4:
		goto cP
	case 6:
		goto cQ
	}
U:
	m.StepsLeft = b - 1
	cx = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iD)+24)) = cx
	iE = *(*int32)(unsafe.Add(a, _consts[6]))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	m.StepsLeft = b - 1
	cy = Fn4455(m, cx, iF, c - -64)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+9)))
	if iH == 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	iI = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = iI + 1
	goto e
bZ:
	switch aN - 5 {
	case 0:
		goto cR
	case 1, 2:
		goto k
	case 3:
		goto cS
	default:
	}
	if aN != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	goto e
bY:
	m.StepsLeft = b - 1
	cr = Fn4361(m, c - -64)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cr
	h6 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if h6&64 != 0 {
		goto cT
	}
	cs = 262
cU:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cs
	goto e
bX:
	m.StepsLeft = b - 1
	qw = Fn4360(m, c - -64)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = qw
	goto e
cT:
	cs = 6
	goto cU
cS:
	R = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h8 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	h9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if h8 == h9 {
		goto k
	}
	ia = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if ia != 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(ct)+100))
	if ib != 0 {
		goto p
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	if ic != 86 {
		goto p
	}
	id = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if id&-1073741824 == 1073741824 {
		goto p
	}
	m.StepsLeft = b - 1
	ie = Fn2534(m, R)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ie
	goto e
cR:
	fX = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if base.F64_eq(fX, fX) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4353(m, 7)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto k
p:
	aO = 1
	m.StepsLeft = b - 1
	C = Fn2589(m, c - -64, aO)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ii = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+20))
	if ij != 0 {
		aP = aO
		goto V
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	if ik != 10147600 {
		aP = aO
		goto V
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	aP = int32(uint32(il&32) >> 5)
V:
	m.StepsLeft = b - 1
	im = Fn4508(m, C, aP)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = im
	io = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if io&64 != 0 {
		goto e
	}
	ip = *(*int32)(unsafe.Add(a, uint32(C)))
	cv = ip - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4478(m, C)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto e
cP:
	fY = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if base.F64_eq(fY, fY) != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4353(m, 8)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto U
cQ:
	iv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aQ = Fn4507(m, iv)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if ix&64 != 0 {
		goto cV
	}
	cw = aQ
cW:
	iA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iA)+24)) = cw
	goto e
cV:
	m.StepsLeft = b - 1
	iy = Fn4449(m, aQ)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	cw = iy
	goto cW
cN:
	cA = 3
	goto cO
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto t
bT:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if iT == 0 {
		d = ai
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	iU = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = iU - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		d = ai
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, iV)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	d = ai
	goto b
bU:
	cE = 3
	goto bV
bP:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cK == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	jc = Fn321(m, l0, cK, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if je == 0 {
		goto W
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jf = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = jf - 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	if cM != 0 {
		goto W
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, jg)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
W:
	if jc != 0 {
		goto cY
	}
	cN = 0
cZ:
	d = cN
	goto b
cX:
	qp = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qq
	goto c
cY:
	cN = -1
	goto cZ
bQ:
	cQ = -1
	goto bR
bM:
	qr = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qs
	goto c
bN:
	cT = -1
	goto bO
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	goto c
bG:
	jV = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	jW = Fn321(m, c - -64, jV, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW != 0 {
		goto c0
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if j2 != 7 {
		goto c1
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j3 = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	j4 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	t = j4
	c3 = 0
	aU = j3
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU != 0 {
		goto c3
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if kc == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kd = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = kd - 1
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	if c7 != 0 {
		goto l
	}
	do = c - -64
	goto bL
c0:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if jY == 0 {
		goto f
	}
	c0 = -1
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	jZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = jZ - 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	if c2 != 0 {
		d = c0
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4336(m, j0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	d = c0
	goto b
c1:
	fL = 8454880
	goto E
v:
	t = c4
	c3 = am
	aU = aU - 1
	goto c2
X:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ke == 0 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	kf = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = kf + 1
	goto v
c3:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if j5&4 != 0 {
		goto c4
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	am = j6
	c4 = t + 24
c5:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if j7 == 0 {
		goto v
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	ka = Fn4465(m, c5, t)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if ka != 0 {
		goto X
	}
	fL = 8507751
	goto E
c4:
	am = c3
	c4 = t + 16
	goto c5
c6:
	m.StepsLeft = b - 1
	j8 = Fn4453(m, c5, am, t)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto X
bH:
	m.StepsLeft = b - 1
	kg = Fn321(m, c - -64, c9, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if kg == 0 {
		goto bI
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ki == 0 {
		goto f
	}
	da = -1
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	kj = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = kj - 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	if dc != 0 {
		d = da
		goto b
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4336(m, kk)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	d = da
	goto b
bJ:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if kp == 0 {
		goto Y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kq = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = kq - 1
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	if de != 0 {
		goto Y
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, kr)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
Y:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if kt == 0 {
		goto f
	}
	df = -1
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ku = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = ku - 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	if dh != 0 {
		d = df
		goto b
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4336(m, kv)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	d = df
	goto b
bK:
	m.StepsLeft = b - 1
	ky = Fn4465(m, di, c+48)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if ky != 0 {
		goto l
	}
	dj = 0
	m.StepsLeft = b - 1
	Fn4551(m, dj, 8507751, dj)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto G
bD:
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(dq)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dq
	goto c
K:
	kS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	kT = Fn321(m, c+48, kS, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if kT != 0 {
		goto c7
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if kZ == 6 {
		goto Z
	}
	m.StepsLeft = b - 1
	k0 = Fn4357(m, c+48)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if k0 != 0 {
		goto Z
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if k2 == 0 {
		goto aa
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+64))
	k3 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = k3 - 1
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	if dv != 0 {
		goto aa
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, k4)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
aa:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if k6 == 0 {
		d = k
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k7 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = k7 - 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	if dx != 0 {
		d = k
		goto b
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, k8)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	d = k
	goto b
c7:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if kV == 0 {
		d = k
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kW = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = kW - 1
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	if dt != 0 {
		d = k
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, kX)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	d = k
	goto b
Z:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if la != 8 {
		goto c8
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lk = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(lk)+19)))
	if ll&16 == 0 {
		goto c9
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	an = Fn2912(m, l2, dC, lv, 0, l0)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, _consts[3]))
	if lx != 0 {
		goto da
	}
	if an == l0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	lG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = lG
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	if dM&65280 == 0 {
		goto ab
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = lH + 1
ab:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if lI == 0 {
		goto ac
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lJ = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = lJ - 1
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	if dO != 0 {
		goto ac
	}
	lK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, lK)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
ac:
	ao = 0
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if lM == ao {
		d = ao
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lN = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = lN - 1
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if dQ != 0 {
		d = ao
		goto b
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, lO)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	d = ao
	goto b
c8:
	m.StepsLeft = b - 1
	Fn2800(m, c - -64, c+48)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if lc == 0 {
		goto ad
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ld = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = ld - 1
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	if dz != 0 {
		goto ad
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, le)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
ad:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if lg == 0 {
		goto ae
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lh = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = lh - 1
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	if dB != 0 {
		goto ae
	}
	li = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, li)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
c9:
	dD = 0
	m.StepsLeft = b - 1
	Fn4551(m, dD, 8500061, dD)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if ln == 0 {
		goto af
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lo = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = lo - 1
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	if dF != 0 {
		goto af
	}
	lp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, lp)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
af:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if lr == 0 {
		d = k
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ls = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = ls - 1
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	if dH != 0 {
		d = k
		goto b
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, lt)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	d = k
	goto b
da:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if ly == 0 {
		goto ag
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lz = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = lz - 1
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	if dJ != 0 {
		goto ag
	}
	lA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, lA)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
ag:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if lC == 0 {
		d = k
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lD = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = lD - 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	if dL != 0 {
		d = k
		goto b
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, lE)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	d = k
	goto b
by:
	lU = *(*int32)(unsafe.Add(a, _consts[8]))
	lV = *(*int32)(unsafe.Add(a, uint32(lU+aX)))
	aY = lV
	goto bz
q:
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dZ&16 == 0 {
		goto db
	}
	if dZ&64 != 0 {
		goto dc
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+16)))
	if mg&2 != 0 {
		goto dd
	}
de:
	d2 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if d2&1 != 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = n
	L = r
	D = n
	goto i
bA:
	m.StepsLeft = b - 1
	lX = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, r, ap)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	n = lX
	goto q
bB:
	dS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dS&1 != 0 {
		n = v
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if dT == l2 {
		n = v
		goto q
	}
	if dS&4 == 0 {
		goto dg
	}
dh:
	l8 = *(*int32)(unsafe.Add(a, uint32(r)+216))
	if l8 != 0 {
		goto di
	}
	m.StepsLeft = b - 1
	Fn2575(m, v, ap, l2)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	d = u
	goto b
dg:
	dU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if dU != 0 {
		goto dj
	}
	aZ = dT
dk:
	aq = aZ
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 0 {
		goto dm
	}
	if l2 != aq {
		goto dn
	}
	dW = 1
do:
	if dW != 0 {
		n = v
		goto q
	}
	goto dh
dj:
	l5 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	aZ = l5
	goto dk
dn:
	l7 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	aq = l7
	goto dl
dm:
	S = l2
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = 0
	if base.B2i32(S == dV)|base.B2i32(aZ == S) != 0 {
		dW = base.B2i32(S != dV)
		goto do
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	S = l6
	goto dp
di:
	dX = 0
	m.StepsLeft = b - 1
	Fn4551(m, dX, 8419618, dX)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	d = u
	goto b
bC:
	dY = 0
	m.StepsLeft = b - 1
	Fn4551(m, dY, 8419618, dY)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	d = u
	goto b
db:
	m.StepsLeft = b - 1
	Fn2951(m, n)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	d = u
	goto b
dc:
	m.StepsLeft = b - 1
	Fn2576(m, n)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	d = u
	goto b
dd:
	mh = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d1 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mi + d1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mh + d1
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8406369, c+32)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, _consts[3]))
	if mk != 0 {
		d = u
		goto b
	}
	goto de
df:
	ml = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ml+d2))) = n
	L = r
	D = n
	goto i
bq:
	mm = *(*int32)(unsafe.Add(a, _consts[8]))
	mn = *(*int32)(unsafe.Add(a, uint32(mm+a1)))
	a2 = mn
	goto br
bs:
	x = 0
	goto r
bu:
	ar = 0
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn6156(m, w)
	a = m.M
	b = m.StepsLeft
	goto s
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if eb&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(a0)+8)) = x
		L = 0
		D = x
		goto i
	}
	my = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(my+eb))) = x
	L = 0
	D = x
	goto i
w:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto f
x:
	nj = *(*int32)(unsafe.Add(a, _consts[3]))
	if nj == 0 {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	nk = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = nk | 256
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	d = a4
	goto b
bh:
	m.StepsLeft = b - 1
	T = Fn4431(m, ef)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	a5 = y + 12
	a6 = 0
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(a6) < uint32(mJ) {
		goto dr
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	mW = *(*int32)(unsafe.Add(a, uint32(ei)+20))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+64))
	m.StepsLeft = b - 1
	ej = m.T0[mX].(func(*base.Module, int32) int32)(m, ei)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if ej != 0 {
		goto ds
	}
dt:
	m.StepsLeft = b - 1
	Fn4478(m, T)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto x
dr:
	eg = c - -64
	as = *(*int32)(unsafe.Add(a, uint32(a5)))
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if mK != 549 {
		goto du
	}
	mL = *(*int32)(unsafe.Add(a, uint32(as)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = mM
	eh = mN
dv:
	m.StepsLeft = b - 1
	mO = Fn321(m, eg, eh, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if mO != -1 {
		goto dw
	}
dx:
	m.StepsLeft = b - 1
	Fn4478(m, T)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto w
ah:
	a5 = a5 + 4
	a6 = a6 + 1
	goto dq
dy:
	m.StepsLeft = b - 1
	mU = Fn4465(m, T, c - -64)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	goto ah
du:
	at = 0
	eh = as
	goto dv
dw:
	if at == 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	mQ = Fn4452(m, T, at, eg)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if mQ != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8403801, c)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto dx
ds:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	mZ = *(*int32)(unsafe.Add(a, uint32(ek)+16))
	a7 = 0
	m.StepsLeft = b - 1
	Fn4111(m, ej, ek, mZ, a7, a7, a7, T)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto dt
bi:
	m.StepsLeft = b - 1
	m2 = Fn4609(m, U)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	E = m2
	goto bj
dz:
	au = au + 1
	a8 = a8 + 16
	a9 = a9 + 4
	goto bk
bl:
	m5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	m6 = Fn321(m, a8, m5, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 != -1 {
		goto dz
	}
	ba = E
	bb = au
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb == 0 {
		goto dB
	}
	m.StepsLeft = b - 1
	Fn4337(m, ba)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	ba = ba + 16
	bb = bb - 1
	goto dA
dB:
	if uint32(U) <= 32768 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4610(m, E)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	goto w
bm:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	nd = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	ep = 0
	ne = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	Fn4111(m, en, eo, nd, ep, ne, E, ep)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto bn
bp:
	if uint32(U) <= 32768 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4610(m, E)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto x
a8:
	m.StepsLeft = b - 1
	Fn2930(m, er)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if nt == 0 {
		d = F
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nu = *(*int32)(unsafe.Add(a, uint32(es)))
	et = nu - 1
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	if et != 0 {
		d = F
		goto b
	}
	nv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, nv)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	d = F
	goto b
a9:
	ny = 11253664
	nz = *(*int32)(unsafe.Add(a, _consts[1]))
	nA = *(*int32)(unsafe.Add(a, uint32(l2)+316))
	*(*int32)(unsafe.Add(a, _consts[1])) = nA
	nB = 11253668
	nC = *(*int32)(unsafe.Add(a, _consts[2]))
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nD&65534 == 64 {
		goto dC
	}
	eu = 4
dD:
	nE = *(*int32)(unsafe.Add(a, uint32(l1+eu)))
	*(*int32)(unsafe.Add(a, _consts[2])) = nE
	ev = nz
	ew = nC
	goto ba
dC:
	eu = 20
	goto dD
bb:
	*(*int32)(unsafe.Add(a, _consts[2])) = ew
	*(*int32)(unsafe.Add(a, _consts[1])) = ev
	goto bc
bd:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ex
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if nH == ex {
		d = F
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nI = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = nI - 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	if ez != 0 {
		d = F
		goto b
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, nJ)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	d = F
	goto b
be:
	eC = eB & 128
	goto bf
bg:
	nM = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = nM + 1
	goto J
a7:
	V = -1
	nT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	nU = Fn321(m, c - -64, nT, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if nU != 0 {
		d = V
		goto b
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if nW == 1 {
		goto dE
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if nX == 8 {
		goto dF
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n4 = Fn321(m, c+48, n3, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if n4 != 0 {
		goto dG
	}
	be = c + 48
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	o = (0 - oa&1) & 3
	z = m.G0
	eL = -64
	f = z + eL
	m.G0 = f
	ay = c - eL
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	switch eM - 7 {
	case 0:
		fb = ay
		goto ai
	default:
		az = ay
		bf = eM
	case 3:
		goto dH
	}
dI:
	switch bf - 6 {
	case 0:
		goto dJ
	default:
	case 2:
		goto dK
	}
	if o != 3 {
		goto dL
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
h:
	m.G0 = f - -64
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if pK == 0 {
		goto aj
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	pL = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = pL - 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	if fA != 0 {
		goto aj
	}
	pM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, pM)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
aj:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if pO == 0 {
		goto ak
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pP = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = pP - 1
	*(*int32)(unsafe.Add(a, uint32(fB))) = fC
	if fC != 0 {
		goto ak
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4336(m, pQ)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
ak:
	pS = *(*int32)(unsafe.Add(a, _consts[3]))
	if pS != 0 {
		goto dN
	}
	fD = 0
dO:
	d = fD
	goto b
dE:
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(eF)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eF
	goto c
dF:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if nY == 0 {
		goto al
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	nZ = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = nZ - 1
	*(*int32)(unsafe.Add(a, uint32(eG))) = eH
	if eH != 0 {
		goto al
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, n0)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
al:
	eI = 0
	m.StepsLeft = b - 1
	Fn4551(m, eI, 8454570, eI)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	d = V
	goto b
dG:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if n6 == 0 {
		d = V
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n7 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = n7 - 1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	if eK != 0 {
		d = V
		goto b
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4336(m, n8)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	d = V
	goto b
ai:
	i = *(*int32)(unsafe.Add(a, uint32(fb)))
	I = be
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	switch o2 - 4 {
	case 0:
		goto dQ
	default:
	case 2:
		goto dR
	case 6:
		goto dS
	}
	if uint32(o-3) <= 4294967293 {
		goto dT
	}
	m.StepsLeft = b - 1
	pb = Fn2959(m, i, I, z+-16, 0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	fg = pb
dU:
	switch fg - 4 {
	case 0:
		goto dV
	default:
	case 2:
		goto dW
	}
	if 2 <= uint32(o-1) {
		goto dX
	}
	fh = 0
dY:
	h = fh
g:
	fv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fv&65280 == 0 {
		aI = h
		goto am
	}
	if fv&255 == 10 {
		goto dZ
	}
	bx = h
d0:
	fy = *(*int32)(unsafe.Add(a, uint32(bx)))
	pI = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = pI + 1
	aI = bx
am:
	qv = *(*int64)(unsafe.Add(a, uint32(aI)))
	pJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = qv
	goto h
dH:
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	eO = eN + 8
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+16)))
	if eP == 7 {
		fb = eO
		goto ai
	}
	az = eO
	bf = eP
	goto dI
d1:
	m.StepsLeft = b - 1
	Fn2955(m, p, 0)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
dK:
	G = *(*int32)(unsafe.Add(a, uint32(az)))
	oG = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = oG + 1
	oH = *(*int32)(unsafe.Add(a, uint32(G)+20))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+28))
	m.StepsLeft = b - 1
	H = m.T0[oI].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, be, o, l0)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	if H != 0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
m:
	oS = *(*int32)(unsafe.Add(a, uint32(G)))
	e6 = oS - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = e6
	if e6 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2636(m, G)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	goto h
dJ:
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	p = be
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch ob {
	case 0:
		goto d4
	case 1, 2, 3, 5:
		goto y
	case 4:
		goto d5
	case 6:
		goto d6
	default:
		goto d1
	case 10:
		goto d7
	}
an:
	eT = 1
	eU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eV = 0
	if A < eV {
		goto d8
	}
	eW = A + eT
d9:
	if uint32(eU) < uint32(eW) {
		goto ea
	}
	if A < 0 {
		goto eb
	}
	eX = A
ec:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(g+eX+16))))
	eY = oE<<2 + 11253904
ed:
	oF = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = oF
	eZ = 6
ee:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eZ
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = N
	A = N
	goto an
d5:
	oC = *(*int32)(unsafe.Add(a, uint32(p)))
	N = oC
	goto n
ef:
	m.StepsLeft = b - 1
	oA = Fn4350(m, p, 0)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	N = oA
	goto n
d7:
	oz = *(*int32)(unsafe.Add(a, uint32(p)))
	p = oz + 8
	goto d3
y:
	if o == 3 {
		goto z
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if os&64 == 0 {
		goto eg
	}
eh:
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8505325, 0)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ov&64 != 0 {
		goto z
	}
	ow = *(*int32)(unsafe.Add(a, uint32(g)))
	eS = ow - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eS
	if eS != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
d4:
	om = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if om&64 == 0 {
		goto ei
	}
ej:
	m.StepsLeft = b - 1
	Fn2956(m, 0)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if op&64 != 0 {
		goto y
	}
	oq = *(*int32)(unsafe.Add(a, uint32(g)))
	eR = oq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
d6:
	oc = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(oc)
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	od = int32(*(*int8)(unsafe.Add(a, uint32(bg)+16)))
	if 57 < od {
		goto ao
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	eQ = 0
	m.StepsLeft = b - 1
	of = Fn4343(m, bg+16, oe, z+-16, eQ, 1, eQ, z+-4)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	if of != 4 {
		goto ao
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if oh == 1 {
		goto ek
	}
el:
	ok = *(*int32)(unsafe.Add(a, uint32(f)+48))
	A = ok
	goto an
ao:
	if o != 3 {
		goto em
	}
en:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
ek:
	oi = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = oi + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8565367, z+-32)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	goto el
em:
	m.StepsLeft = b - 1
	Fn2955(m, p, 0)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	goto en
ei:
	on = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = on + 1
	goto ej
z:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if oy != 5 {
		goto ef
	}
	K = *(*float64)(unsafe.Add(a, uint32(p)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		N = 0
		goto n
	}
	if base.F64_lt(K, float64(-2.147483648e+09))|base.F64_gt(K, float64(2.147483647e+09)) != 0 {
		goto eo
	}
	N = base.I32_trunc_sat_f64_s(K)
	goto n
eg:
	ot = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ot + 1
	goto eh
eo:
	fZ = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), fZ)), K)
	if base.F64_lt(by, float64(0)) != 0 {
		goto ep
	}
	f0 = by
eq:
	N = base.I32_trunc_sat_f64_u(f0)
	goto n
ep:
	f0 = base.F64_add(base.F64_ceil(by), fZ)
	goto eq
d8:
	eW = eV - A
	goto d9
ea:
	if o == 3 {
		eZ = eT
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8512959, z+-48)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	eY = 11253836
	goto ed
eb:
	eX = A + eU
	goto ec
d2:
	if H != l0 {
		goto er
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if oN != 10 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	e4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if e4 == 1 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = e4 - 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = bj
	if e5&65280 == 0 {
		goto m
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = oR + 1
	goto m
er:
	e0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if e0&65280 == 0 {
		aA = H
		goto ap
	}
	if e0&255 == 10 {
		goto et
	}
	bh = H
eu:
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	oL = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = oL + 1
	aA = bh
ap:
	qt = *(*int64)(unsafe.Add(a, uint32(aA)))
	oM = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oM
	*(*int64)(unsafe.Add(a, uint32(l0))) = qt
	goto m
et:
	e1 = *(*int32)(unsafe.Add(a, uint32(H)))
	e2 = e1 + 8
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+17)))
	if oK == 0 {
		aA = e2
		goto ap
	}
	bh = e2
	goto eu
es:
	qu = *(*int64)(unsafe.Add(a, uint32(W)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oO
	*(*int64)(unsafe.Add(a, uint32(l0))) = qu
	m.StepsLeft = b - 1
	Fn4605(m, W)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	goto m
dL:
	if bf != 0 {
		goto ev
	}
	m.StepsLeft = b - 1
	Fn2957(m, 0)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	aB = 11252440
ew:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if e7 == 10 {
		goto ex
	}
	e9 = aB
	bk = e7
ey:
	switch bk {
	case 0:
		fa = 8464064
		goto aq
	default:
	case 2:
		goto ez
	case 3:
		goto eA
	case 8:
		goto eB
	}
	m.StepsLeft = b - 1
	oZ = Fn2802(m, bk)
	a = m.M
	b = m.StepsLeft
	aC = oZ
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8430870, f)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto dM
ev:
	aB = az
	goto ew
ex:
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+16)))
	e9 = e8 + 8
	bk = oV
	goto ey
aq:
	aC = fa
	goto A
eA:
	fa = 8477836
	goto aq
ez:
	aC = 8481809
	goto A
eB:
	oW = *(*int32)(unsafe.Add(a, uint32(e9)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+16))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+4))
	aC = oY + 16
	goto A
B:
	pq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fp = pq & 4
	J = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if o != 1 {
		goto eC
	}
	if fp == 0 {
		goto ar
	}
	pz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(pz) <= uint32(J) {
		goto ar
	}
	pA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fu = pA + J<<4
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+8)))
	if pB != 0 {
		h = fu
		goto g
	}
ar:
	m.StepsLeft = b - 1
	pC = Fn4468(m, i, J)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	h = pC
	goto g
o:
	if o != 1 {
		goto eD
	}
	m.StepsLeft = b - 1
	po = Fn4457(m, i, j)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	h = po
	goto g
dS:
	o8 = *(*int32)(unsafe.Add(a, uint32(I)))
	I = o8 + 8
	goto dP
dR:
	B = *(*int32)(unsafe.Add(a, uint32(I)))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(B)+16)))
	if 57 < bl {
		j = B
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bl <= 47 {
		goto eE
	}
eF:
	aD = B + 16
	fc = z + -4
	X = 0
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bn = base.B2i32(o5 == 45)
	bo = int32(*(*int8)(unsafe.Add(a, uint32(aD+bn))))
	if base.B2i32(bo == 48)&base.B2i32(2 <= uint32(bm)) != 0 {
		P = X
		goto j
	}
	fd = bm - bn
	fe = 10
	if base.B2i32(fe < fd)|base.B2i32(fd == fe)&base.B2i32(51 <= bo) != 0 {
		P = X
		goto j
	}
	O = bo - 48
	aE = bn + 1
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = O
	if bm == aE {
		goto eH
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD+aE))))
	ff = (o7 - 48) & 255
	if 9 < uint32(ff) {
		P = X
		goto j
	}
	O = O*10 + ff
	aE = aE + 1
	goto eG
dQ:
	o3 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = o3
	goto B
eE:
	if bl != 45 {
		j = B
		goto o
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if uint32((o4-58)&255) < 246 {
		j = B
		goto o
	}
	goto eF
eI:
	if P != 0 {
		goto B
	}
	j = B
	goto o
j:
	goto eI
eH:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if o6 == 45 {
		goto eJ
	}
	if O < 0 {
		P = X
		goto j
	}
eK:
	P = 1
	goto j
eJ:
	if O-1 < 0 {
		P = X
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0 - O
	goto eK
dV:
	pe = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = pe
	goto B
dW:
	pd = *(*int32)(unsafe.Add(a, uint32(f)+48))
	j = pd
	goto o
dT:
	m.StepsLeft = b - 1
	o9 = Fn2958(m, i, I, z+-16, 0)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	fg = o9
	goto dU
dX:
	fh = 11252440
	goto dY
eL:
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	fi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fi == 0 {
		goto eM
	}
	bp = fi
eN:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ph = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bq+(ph|bp)<<2)))
	if fj == -1 {
		goto as
	}
	br = fj + bq
	fk = *(*int32)(unsafe.Add(a, uint32(br)+20))
	if fk == j {
		bt = br
		goto at
	}
	aF = br
	aG = fk
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if base.B2i32(aG == 0)|base.B2i32(pi != bp) != 0 {
		goto au
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	pj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fl != pj {
		goto au
	}
	m.StepsLeft = b - 1
	pk = Fn6131(m, aG+16, j+16, fl)
	a = m.M
	b = m.StepsLeft
	if pk == 0 {
		bt = aF
		goto at
	}
au:
	fm = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if fm == -1 {
		goto as
	}
	bs = fm + bq
	fn = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	if fn != j {
		aF = bs
		aG = fn
		goto eO
	}
	bt = bs
at:
	bu = bt
eP:
	if bu != 0 {
		h = bu
		goto g
	}
	fo = 11252440
	switch o - 1 {
	case 0, 3:
		goto eL
	case 1:
		goto eQ
	case 2, 4:
		h = fo
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn2949(m, j)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	h = fo
	goto g
eM:
	m.StepsLeft = b - 1
	pf = Fn4509(m, j)
	a = m.M
	b = m.StepsLeft
	pg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bp = pg
	goto eN
as:
	bu = 0
	goto eP
eQ:
	m.StepsLeft = b - 1
	pm = Fn2948(m, i, j)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	h = pm
	goto g
eR:
	pE = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	pF = Fn2946(m, i, pE)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	h = pF
	goto g
eC:
	if fp != 0 {
		goto eS
	}
	fq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	pu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fr = fq + (pu|J)<<2
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	if fs == -1 {
		goto eU
	}
	aH = fs + fq
	pv = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if J == pv {
		goto eV
	}
eW:
	fr = aH + 12
	goto eT
av:
	switch o {
	case 0:
		goto eX
	default:
		h = ft
		goto g
	case 2:
		goto eR
	case 3, 5:
		goto aw
	}
ax:
	ft = 0
	goto av
eS:
	pr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(pr) <= uint32(J) {
		goto ax
	}
	ps = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = ps + J<<4
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+8)))
	if pt == 0 {
		ft = bv
		goto av
	}
	h = bv
	goto g
eY:
	if bw != 0 {
		h = bw
		goto g
	}
	goto ax
ay:
	goto eY
eU:
	bw = 0
	goto ay
eV:
	pw = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if pw == 0 {
		bw = aH
		goto ay
	}
	goto eW
aw:
	h = 11252440
	goto g
eX:
	px = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	Fn2947(m, px)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto aw
dZ:
	fw = *(*int32)(unsafe.Add(a, uint32(h)))
	fx = fw + 8
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+17)))
	if pH == 0 {
		aI = fx
		goto am
	}
	bx = fx
	goto d0
dN:
	fD = -1
	goto dO
a3:
	*(*int32)(unsafe.Add(a, _consts[2])) = bB
	*(*int32)(unsafe.Add(a, _consts[1])) = bA
	goto a4
}
func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	nJ = Fn6021(m, l1)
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
	op = Fn6021(m, l1)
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
	ot = Fn6021(m, l1)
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
	ox = Fn6021(m, l1)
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
	nN = Fn6021(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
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
	pD = Fn6021(m, l1)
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
	pH = Fn6021(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
	fS = f
	goto v
as:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dx != nP {
		goto aX
	}
	m.StepsLeft = b - 1
	nR = Fn6021(m, l1)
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
	nV = Fn6021(m, l1)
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
	nZ = Fn6021(m, l1)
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
	n3 = Fn6021(m, l1)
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
	n7 = Fn6021(m, l1)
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
	ob = Fn6021(m, l1)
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
	of = Fn6021(m, l1)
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
	oC = Fn6021(m, l1)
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
	pz = Fn6021(m, l1)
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
	pv = Fn6021(m, l1)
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
	oL = Fn6021(m, l1)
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
	oQ = Fn6021(m, l1)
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
	pc = Fn6021(m, l1)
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
	o2 = Fn6021(m, l1)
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
	o6 = Fn6021(m, l1)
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
	oU = Fn6021(m, l1)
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
	oY = Fn6021(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 68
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
	Fn6168(m, d+192, rH, rI, lU, lV)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int64)(unsafe.Add(a, uint32(d)+192))
	rK = *(*int64)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	Fn6168(m, d+176, rJ, rK, lU, lV)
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
	Fn6168(m, d+80, T, S, 0, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	qJ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	qK = *(*int64)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	Fn6160(m, d - -64, qJ, qK, I, J)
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
	Fn6168(m, d+32, T, S, 0, 4610278643543834624)
	a = m.M
	b = m.StepsLeft
	qD = *(*int64)(unsafe.Add(a, uint32(d)+48))
	qE = *(*int64)(unsafe.Add(a, uint32(d)+56))
	kX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	kY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	Fn6168(m, d+16, qD, qE, kX, kY)
	a = m.M
	b = m.StepsLeft
	qF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	qG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn6160(m, d, qF, qG, I, J)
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
	Fn6171(m, aR, base.I64_extend_i32_u(gA), kT, gB+81)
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
	Fn6171(m, aS, aj, 0, gF+49)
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
	lb = Fn592(m, l1, l3)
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
	Fn6171(m, aT, ak, 0, gM+49)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 68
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
	Fn6168(m, d+144, q0, q1, lk, ll)
	a = m.M
	b = m.StepsLeft
	q2 = *(*int64)(unsafe.Add(a, uint32(d)+144))
	q3 = *(*int64)(unsafe.Add(a, uint32(d)+152))
	m.StepsLeft = b - 1
	Fn6168(m, d+128, q2, q3, lk, ll)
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
	Fn6171(m, aU, base.I64_extend_i32_u(gP), lg, gQ+81)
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
	Fn6171(m, aY, am, 0, g8+49)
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
	Fn6168(m, d+304, fk, fj, rl, rm)
	a = m.M
	b = m.StepsLeft
	rn = *(*int64)(unsafe.Add(a, uint32(d)+304))
	ro = *(*int64)(unsafe.Add(a, uint32(d)+312))
	m.StepsLeft = b - 1
	Fn6160(m, d+272, rn, ro, fm, fl)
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
	Fn6168(m, d+288, fk, fj, lJ, lK)
	a = m.M
	b = m.StepsLeft
	rp = *(*int64)(unsafe.Add(a, uint32(d)+288))
	rq = *(*int64)(unsafe.Add(a, uint32(d)+296))
	rr = *(*int64)(unsafe.Add(a, uint32(d)+272))
	rs = *(*int64)(unsafe.Add(a, uint32(d)+280))
	m.StepsLeft = b - 1
	Fn6160(m, d+256, rp, rq, rr, rs)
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
	Fn6160(m, a2, rt, ru, fm, fl^int64(-9223372036854775807-1))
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
	Fn6168(m, j - -64, L, A, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	lO = *(*int64)(unsafe.Add(a, uint32(j)+72))
	lP = *(*int64)(unsafe.Add(a, uint32(j)+64))
	if 4294934644 < uint32(x) {
		goto dk
	}
	m.StepsLeft = b - 1
	Fn6168(m, j+48, lP, lO, 0, 32088147345014784)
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
	Fn6168(m, j, bW, bX, 0, base.I64_extend_i32_u(a4+16383)<<48)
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
	Fn6160(m, d+400, K, v, ln, -4611967493404098560)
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
	Fn6160(m, d+384, K, v, lp, lq)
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
	Fn6171(m, aW, base.I64_extend_i32_u(g1), lv, g2+81)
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
	Fn6171(m, aZ, base.I64_extend_i32_u(hb), lB, hc+81)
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
	Fn6171(m, a1, base.I64_extend_i32_u(d6), 0, 112-(hj^31))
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 68
	goto di
dj:
	m.StepsLeft = b - 1
	Fn6168(m, j+32, L, A, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	lM = *(*int64)(unsafe.Add(a, uint32(j)+40))
	lN = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if uint32(x) < 32767 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn6168(m, j+16, lN, lM, 0, 9222809086901354496)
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
	Fn6171(m, a5, base.I64_extend_i32_u(hx), lQ, hy+81)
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
	Fn6168(m, c+352, sQ, sR, sS, sT)
	a = m.M
	b = m.StepsLeft
	iR = c + 336
	cw = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[10])))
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
	Fn6168(m, c+320, sW, sX, sY, sZ)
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
	pL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = pL | 1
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
	pO = Fn6021(m, l1)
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
	lZ = Fn592(m, l1, l3)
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
	Fn6171(m, bk, an, 0, hW+49)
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
	Fn6168(m, c+48, r0, r1, r2, r3)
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
	Fn6171(m, bl, base.I64_extend_i32_u(h0), l6, h1+81)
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
	Fn6171(m, bm, base.I64_extend_i32_u(bj), 0, 112-(h3^31))
	a = m.M
	b = m.StepsLeft
	rY = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	rZ = *(*int64)(unsafe.Add(a, uint32(bm)))
	ma = rY ^ 281474976710656 + base.I64_extend_i32_u(16414-h3)<<48
	mb = rZ
	goto ep
dV:
	*(*int32)(unsafe.Add(a, _consts[9])) = 68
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
	Fn6168(m, c+112, r8, r9, mg, mh)
	a = m.M
	b = m.StepsLeft
	sa = *(*int64)(unsafe.Add(a, uint32(c)+112))
	sb = *(*int64)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn6168(m, c+96, sa, sb, mg, mh)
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
	Fn6171(m, bn, base.I64_extend_i32_u(h6), mc, h7+81)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 68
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
	Fn6168(m, c+160, sg, sh, mm, mn)
	a = m.M
	b = m.StepsLeft
	si = *(*int64)(unsafe.Add(a, uint32(c)+160))
	sj = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn6168(m, c+144, si, sj, mm, mn)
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
	Fn6171(m, bo, base.I64_extend_i32_u(ia), mi, ib+81)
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
	eA = *(*int32)(unsafe.Add(a, uint32((cx-ez)<<2)+uint32(_consts[12])))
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
	Fn6168(m, c+192, sq, sr, ss, st)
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
	Fn6171(m, bp, base.I64_extend_i32_u(iv), mo, iw+81)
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
	Fn6171(m, bq, base.I64_extend_i32_u(ev), 0, 112-(iy^31))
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
	Fn6168(m, c+272, sA, sB, sC, sD)
	a = m.M
	b = m.StepsLeft
	iF = c + 256
	cu = *(*int32)(unsafe.Add(a, uint32((8-Q)<<2)+uint32(_consts[13])))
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
	Fn6164(m, c+240, sG, sH, sI, sJ)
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
	Fn6171(m, br, base.I64_extend_i32_u(iB), mu, iC+81)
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
	Fn6171(m, bs, base.I64_extend_i32_u(ew), 0, 112-(iE^31))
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
	Fn6171(m, bt, base.I64_extend_i32_u(iH), mA, iI+81)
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
	Fn6171(m, bu, base.I64_extend_i32_u(iN), mE, iO+81)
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
	Fn6171(m, bv, base.I64_extend_i32_u(cv), 0, 112-(iQ^31))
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
	Fn6171(m, bw, base.I64_extend_i32_u(iT), mK, iU+81)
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
	Fn6168(m, c+848, s6, s5, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	s9 = *(*int64)(unsafe.Add(a, uint32(c)+848))
	ta = *(*int64)(unsafe.Add(a, uint32(c)+856))
	tb = *(*int64)(unsafe.Add(a, uint32(c)+864))
	tc = *(*int64)(unsafe.Add(a, uint32(c)+872))
	m.StepsLeft = b - 1
	Fn6160(m, c+832, s9, ta, tb, tc)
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
	Fn6168(m, c+800, te, td, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	th = *(*int64)(unsafe.Add(a, uint32(c)+800))
	ti = *(*int64)(unsafe.Add(a, uint32(c)+808))
	tj = *(*int64)(unsafe.Add(a, uint32(c)+816))
	tk = *(*int64)(unsafe.Add(a, uint32(c)+824))
	m.StepsLeft = b - 1
	Fn6160(m, c+784, th, ti, tj, tk)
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
	Fn6168(m, c+752, tm, tl, fz, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	tp = *(*int64)(unsafe.Add(a, uint32(c)+752))
	tq = *(*int64)(unsafe.Add(a, uint32(c)+760))
	tr = *(*int64)(unsafe.Add(a, uint32(c)+768))
	ts = *(*int64)(unsafe.Add(a, uint32(c)+776))
	m.StepsLeft = b - 1
	Fn6160(m, c+736, tp, tq, tr, ts)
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
	Fn6168(m, c+704, tv, tw, tx, ty)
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
	Fn6171(m, bJ, ao, 0, kc+49)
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
	Fn6171(m, bL, ap, 0, ki+49)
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
	Fn6071(m, c+656, fA, da, tD, tE)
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
	Fn6160(m, bM, fA, da, m6, m7^int64(-9223372036854775807-1))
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
	Fn6160(m, c+624, m8, m9, tI, tJ)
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
	Fn6160(m, c+448, nb, na, Y, E)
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
	Fn6160(m, bR, uc, ud, nd, nc^int64(-9223372036854775807-1))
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
	Fn6168(m, c+416, Z, dt, o, 4611123068473966592)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 68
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
	Fn6168(m, k - -64, b5, b4, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	nx = *(*int64)(unsafe.Add(a, uint32(k)+72))
	ny = *(*int64)(unsafe.Add(a, uint32(k)+64))
	if 4294934644 < uint32(p) {
		goto gv
	}
	m.StepsLeft = b - 1
	Fn6168(m, k+48, ny, nx, 0, 32088147345014784)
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
	Fn6168(m, k, b6, b7, 0, base.I64_extend_i32_u(bT+16383)<<48)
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
	Fn6171(m, bC, base.I64_extend_i32_u(aH), 0, 112-(jM^31))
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
	Fn6171(m, bD, base.I64_extend_i32_u(eR), 0, 112-(jR^31))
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
	Fn6171(m, bE, base.I64_extend_i32_u(eT), 0, 112-(jV^31))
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
	Fn6171(m, bF, base.I64_extend_i32_u(eU), 0, 112-(jZ^31))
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
	Fn6171(m, bG, base.I64_extend_i32_u(j2), mY, j3+81)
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
	Fn6171(m, bQ, av, 0, kt+49)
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
	Fn6160(m, c+560, aq, ar, t6, t7)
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
	Fn6071(m, c+480, V, W, l, nm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6160(m, c+464, V, W, l, nm)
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
	Fn6171(m, bN, as, 0, kn+49)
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
	Fn6160(m, c+496, aq, ar, tO, tP)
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
	Fn6171(m, bO, at, 0, kp+49)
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
	Fn6160(m, c+592, aq, ar, tU, tV)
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
	Fn6171(m, bP, au, 0, kr+49)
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
	Fn6160(m, c+528, aq, ar, t0, t1)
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
	Fn6168(m, k+32, b5, b4, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	nv = *(*int64)(unsafe.Add(a, uint32(k)+40))
	nw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if uint32(p) < 32767 {
		goto hl
	}
	m.StepsLeft = b - 1
	Fn6168(m, k+16, nw, nv, 0, 9222809086901354496)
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
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, c, ag, bG, ah, N, aQ, aR, aS, O, aT, aU, ai, aV, aj, bH int32
	var aW, bI, ak, F, bJ, al, aX, bK, bL, bM, bN, bO, bP, P, aY, aZ int32
	var bQ, bR, bS, bT, bU, bV, Q, a0, a1, bW, bX, bY, bZ, b0, b1, am int32
	var b2, d, r, a2, g, a3, a4, b3, an, b4, f, ao, b5, R, b6, a5 int32
	var a6, b7, b8, b9, ca, cb, S, ap, cc, T, i, U, j, V, k, a7 int32
	var cd, ce, cf, aq, cg, ar, a8, y, l, a9, ba, ch, ci, cj, as, ck int32
	var cl, cm, at, cn, co, cp, cq, cr, cs, ct, cu, bb, cv, z, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var W, cO, cP, cQ, cR, au, cS, cT, cU, cV, s, n, av, bc, aw, G int32
	var t, bd, be, o, A, ax, bf, ay, H, X, bg, p, u, az, aA, bh int32
	var aB, aC, q, bi, cW, h, I, cX, bj, bk, bl, J, aD, aE, aF, v int32
	var Y, K, cY, L, aG, Z, bm, aa, ab, cZ, ac, aH, bn, aI, c0, c1 int32
	var bo, c2, bp, c3, c4, bq, c5, c6, br, c7, c8, c9, da, db, ad, dc int32
	var dd, de, df, aJ, dg, dh, di, dj, dk, dl, bs, ae, dm, dn, do, dp int32
	var dq, bt, bu, bv, B, bw, dr, C, ds, dt, du, dv, dw, dx, dy, e int32
	var af, dz, dA, aK, bx, aL, dB, aM, by, dC, dD, aN, aO, dE, bz, bA int32
	var dF, dG, dH, bB, bC, dI, dJ, bD, dK, aP, dL int32
	var bE, D, E, w, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, x, dZ, d0 int64
	bF = m.G0
	c = bF - 80
	m.G0 = c
	base.MemoryFill(m, c, int32(0), int32(76))
	m.StepsLeft = b - 1
	ag = Fn4586(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(ag))) = bE
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	ah = l0 + l1 - 1
	if l1 != 0 {
		goto C
	}
	ai = l0
	aV = ah
D:
	aj = aV - ai
	if aj < 0 {
		goto E
	}
	ak = aj + 21
	m.StepsLeft = b - 1
	F = Fn4609(m, ak)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	if ak != 0 {
		goto F
	}
G:
	al = aj + 1
	if al != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al + F + 20
	m.StepsLeft = b - 1
	aX = Fn487(m)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aX
	D = -9999999
	*(*int64)(unsafe.Add(a, uint32(aX))) = D
	bL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = D
	bM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = D
	bN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bN)+24)) = D
	bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bO)+32)) = D
	bP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bP)+40)) = D
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+212)) = 4294967296
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = aY
	*(*int64)(unsafe.Add(a, uint32(P)+48)) = 0
	m.StepsLeft = b - 1
	aZ = Fn487(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aZ
	E = -9999999
	*(*int64)(unsafe.Add(a, uint32(aZ))) = E
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bR)+16)) = E
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = E
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bT)+24)) = E
	bU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bU)+32)) = E
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bV)+40)) = E
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(Q)+212)) = 4294967296
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = 0
	m.StepsLeft = b - 1
	a1 = Fn491(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(a1))) = w
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bX)+16)) = w
	bY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = w
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bZ)+24)) = w
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b0)+32)) = w
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b1)+40)) = w
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(am)+72)) = -9999999
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(am)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	d = b2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = r - d
	if a2 < 20 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(g) <= 44 {
		goto J
	}
	if uint32(g) <= 79 {
		goto K
	}
	switch g - 80 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
h:
	aP = d + 1
q:
	m.StepsLeft = b - 1
	Fn625(m, c, 8441875)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL == 0 {
		d = aP
		goto o
	}
c:
	m.StepsLeft = b
	return
l:
	m.G0 = c + 80
	m.StepsLeft = b
	return
C:
	N = l0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = N + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(aR == 32)|base.B2i32(uint32(base.I32_extend8_s(aR)-9) < 5) == 0 {
		goto O
	}
	if uint32(N) < uint32(ah) {
		N = aQ
		goto N
	}
O:
	aS = aQ - 1
	O = ah
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = O - 1
	if uint32(O) <= uint32(aS) {
		goto Q
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(aU == 32)|base.B2i32(uint32(base.I32_extend8_s(aU)-9) < 5) != 0 {
		O = aT
		goto P
	}
Q:
	ai = aS
	aV = aT + 1
	goto D
E:
	m.StepsLeft = b - 1
	Fn625(m, c, 8471929)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l6 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn497(m, aW)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(l6))) = aW
	goto l
F:
	base.MemoryFill(m, F, int32(0), ak)
	goto G
H:
	base.MemoryCopy(m, F, ai, al)
	goto I
m:
	d = d + 1
	goto o
b:
	aP = an
	goto q
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	af = Fn600(m, c)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	aK = dA
	bx = 0
	aL = af
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK&255 == 84 {
		goto T
	}
	aM = bx
	by = aK
U:
	if by&255 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	x = Fn626(m, c+76, 12)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch aO - 83 {
	case 0:
		goto W
	case 1, 2, 3, 5:
		goto r
	case 4:
		goto X
	case 6:
		goto Y
	default:
	}
	switch aO - 68 {
	case 0:
		goto Z
	case 1, 2, 3:
		goto r
	case 4:
		goto aa
	default:
	}
	if aO == 77 {
		goto ab
	}
r:
	m.StepsLeft = b - 1
	Fn625(m, c, 8442882)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto c
	}
e:
	bC = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bC
	dI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	if dJ != 0 {
		goto s
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if bD != 0 {
		aK = bD
		bx = aM
		aL = aN
		goto S
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	m.StepsLeft = b - 1
	Fn4610(m, af)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto c
	}
	goto k
t:
	ae = d + bs
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if 6 <= uint32((dm-48)&255) {
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if 10 <= uint32((dn-48)&255) {
		goto b
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	if do != 90 {
		aP = an
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = dp | dq
	if bt != 0 {
		goto ac
	}
	bu = 68
ad:
	*(*int32)(unsafe.Add(a, uint32(c+bu))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae + 4
	if bt != 0 {
		goto ae
	}
	bv = c + 40
af:
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.StepsLeft = b - 1
	bw = Fn600(m, c)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bw
	C = c + 76
	m.StepsLeft = b - 1
	dT = Fn627(m, C, 4)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = dT
	m.StepsLeft = b - 1
	dU = Fn627(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dU
	m.StepsLeft = b - 1
	dV = Fn627(m, C, 2)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dV
	m.StepsLeft = b - 1
	dW = Fn627(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dW
	m.StepsLeft = b - 1
	dX = Fn627(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = dX
	m.StepsLeft = b - 1
	dY = Fn627(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	m.StepsLeft = b - 1
	Fn4610(m, bw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto c
	}
	goto k
u:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if db != 45 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(ad) < 48 {
		goto b
	}
	if ad != 48 {
		goto ag
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 9 <= uint32((dd-49)&255) {
		goto b
	}
v:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if df != 84 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if uint32(aJ) < 48 {
		goto b
	}
	if 50 <= uint32(aJ) {
		goto ah
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 10 <= uint32((dh-48)&255) {
		goto b
	}
ai:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if di != 58 {
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if 6 <= uint32((dj-48)&255) {
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 10 <= uint32((dk-48)&255) {
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if dl != 58 {
		goto b
	}
	bs = 16
	goto t
w:
	e = I
	goto a
x:
	e = K
	goto a
d:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4610(m, c0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l6 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn497(m, bo)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto c
	}
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if c3 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn488(m, bp)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
am:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if c5 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn488(m, bq)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
ao:
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if c7 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn492(m, br)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if c9 == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l5))) = da
	goto l
J:
	if uint32(g) <= 10 {
		goto ar
	}
	if g == 32 {
		goto m
	}
	if g != 44 {
		goto h
	}
	goto m
ar:
	if g != 0 {
		goto as
	}
at:
	a3 = 1
	a4 = d + a3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b3 + a3
	d = a4
	goto o
as:
	if uint32(g) < 9 {
		goto h
	}
	if g != 10 {
		goto m
	}
	goto at
i:
	I = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 9 < uint32((cX-48)&255) {
		goto w
	}
	bj = 4
	bk = 2
	bl = r - h
	J = h + bk
	aD = bl - bk
	aE = h + bj
	aF = bl - bj
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD < 2 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 72 < uint32(v) {
		goto av
	}
	if uint32(v) < 48 {
		goto w
	}
	Y = 1
	K = J + Y
	if uint32(v) < 58 {
		J = K
		aD = aD - Y
		aE = aE + Y
		aF = aF - Y
		goto au
	}
	if v != 72 {
		e = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((cY-48)&255) <= 9 {
		goto aw
	}
	goto x
ax:
	if az != 84 {
		e = u
		goto a
	}
	h = u
	goto i
f:
	bi = q + 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cW != 84 {
		e = bi
		goto a
	}
	h = bi
	goto i
g:
	u = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32(az) < 48 {
		e = u
		goto a
	}
	if 57 < uint32(az) {
		goto ax
	}
	aA = r - p - 2
	bh = u
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA < 3 {
		goto d
	}
	aB = bh + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32(aC) < 48 {
		e = u
		goto a
	}
	if uint32(aC) < 58 {
		aA = aA - 1
		bh = aB
		goto ay
	}
	if aC != 68 {
		e = u
		goto a
	}
	q = aB
	goto f
j:
	A = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if uint32(ax) < 48 {
		e = A
		goto a
	}
	if uint32(ax) <= 57 {
		goto az
	}
	if ax != 84 {
		e = A
		goto a
	}
	h = A
	goto i
n:
	n = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if uint32(av) < 48 {
		e = n
		goto a
	}
	if uint32(av) <= 57 {
		goto aA
	}
	if av != 84 {
		e = n
		goto a
	}
	h = n
	goto i
y:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if uint32(W) < 48 {
		goto b
	}
	if W != 48 {
		goto aB
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 9 <= uint32((cP-49)&255) {
		goto b
	}
z:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cR != 84 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(au) < 48 {
		goto b
	}
	if 50 <= uint32(au) {
		goto aC
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 10 <= uint32((cT-48)&255) {
		goto b
	}
aD:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if 6 <= uint32((cU-48)&255) {
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 10 <= uint32((cV-48)&255) {
		goto b
	}
	bs = 12
	goto t
A:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cj != 45 {
		e = f
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(as) < 48 {
		e = f
		goto a
	}
	if 51 <= uint32(as) {
		goto aE
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 10 <= uint32((cl-48)&255) {
		e = f
		goto a
	}
aF:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if cm != 84 {
		e = f
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if uint32(at) < 48 {
		e = f
		goto a
	}
	if 50 <= uint32(at) {
		goto aG
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if 10 <= uint32((co-48)&255) {
		e = f
		goto a
	}
aH:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if cp != 58 {
		e = f
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 6 <= uint32((cq-48)&255) {
		e = f
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uint32((cr-58)&255) < 246 {
		e = f
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if cs != 58 {
		e = f
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if uint32((ct-54)&255) < 250 {
		e = f
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if uint32((cu-58)&255) < 246 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 20
	m.StepsLeft = b - 1
	bb = Fn600(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bb
	z = c + 76
	m.StepsLeft = b - 1
	dN = Fn626(m, z, 4)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cx))) = dN
	cy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cy + 1
	m.StepsLeft = b - 1
	dO = Fn626(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = dO
	cB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cB + 1
	m.StepsLeft = b - 1
	dP = Fn626(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cD)+16)) = dP
	cE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cE + 1
	m.StepsLeft = b - 1
	dQ = Fn626(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cG)+24)) = dQ
	cH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cH + 1
	m.StepsLeft = b - 1
	dR = Fn626(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cJ)+32)) = dR
	cK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cK + 1
	m.StepsLeft = b - 1
	dS = Fn626(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cM)+40)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	m.StepsLeft = b - 1
	Fn4610(m, bb)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	goto k
aI:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 10 <= uint32((ci-48)&255) {
		e = f
		goto a
	}
	goto A
aJ:
	ar = a2 - 6
	a8 = a7
	y = d + 5
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = a8 & 255
	if 76 < uint32(l) {
		goto aL
	}
	if uint32(l) <= 57 {
		goto aM
	}
	if l != 68 {
		e = f
		goto a
	}
	q = y
	goto f
aN:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if uint32(aq) < 48 {
		e = f
		goto a
	}
	if aq == 48 {
		goto aI
	}
	if 50 <= uint32(aq) {
		e = f
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 3 <= uint32((cg-48)&255) {
		e = f
		goto a
	}
	goto A
aO:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 9 <= uint32((cf-49)&255) {
		goto b
	}
	goto u
aP:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 9 <= uint32((ce-49)&255) {
		goto b
	}
	goto y
aQ:
	if uint32(k) <= 87 {
		goto aR
	}
	if k != 89 {
		e = f
		goto a
	}
	s = V
	goto n
aS:
	if k != 68 {
		e = f
		goto a
	}
	q = V
	goto f
aT:
	if S == 48 {
		goto aP
	}
	if 50 <= uint32(S) {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 3 <= uint32((cd-48)&255) {
		goto b
	}
	goto y
aU:
	T = d + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(i) <= 76 {
		goto aV
	}
	if 87 < uint32(i) {
		goto aW
	}
	if i == 77 {
		o = T
		goto j
	}
	if i != 87 {
		e = f
		goto a
	}
	p = T
	goto g
aX:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 10 <= uint32((ca-48)&255) {
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 10 <= uint32((cb-48)&255) {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 47 < uint32(S) {
		goto aT
	}
	if S != 45 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if uint32(ap) < 48 {
		goto b
	}
	if ap == 48 {
		goto aO
	}
	if 50 <= uint32(ap) {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 3 <= uint32((cc-48)&255) {
		goto b
	}
	goto u
M:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((b5-58)&255) < 246 {
		goto h
	}
	R = d + 2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(R) {
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	a5 = R + 1
	if 245 < uint32((b6-58)&255) {
		R = a5
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5 - 1
	m.StepsLeft = b - 1
	a6 = Fn600(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a6 + 1
	m.StepsLeft = b - 1
	dM = Fn626(m, c+76, 9)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(dM)
	m.StepsLeft = b - 1
	Fn4610(m, a6)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	goto k
L:
	f = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(ao) < 48 {
		e = f
		goto a
	}
	if uint32(ao) < 58 {
		goto aU
	}
	if ao == 84 {
		h = f
		goto i
	}
	e = f
	goto a
aZ:
	an = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((b4-48)&255) < 10 {
		goto aX
	}
	goto b
K:
	if g == 45 {
		goto h
	}
	if uint32(g) < 48 {
		goto m
	}
	if uint32(g) < 58 {
		goto aZ
	}
	goto h
aW:
	if i != 89 {
		e = f
		goto a
	}
	s = T
	goto n
a0:
	if i != 68 {
		e = f
		goto a
	}
	q = T
	goto f
a1:
	if uint32(j) <= 87 {
		goto a2
	}
	if j != 89 {
		e = f
		goto a
	}
	s = U
	goto n
a3:
	if j != 68 {
		e = f
		goto a
	}
	q = U
	goto f
aV:
	if 57 < uint32(i) {
		goto a0
	}
	if uint32(i) < 48 {
		e = f
		goto a
	}
	U = d + 3
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 76 < uint32(j) {
		goto a1
	}
	if 57 < uint32(j) {
		goto a3
	}
	if uint32(j) < 48 {
		e = f
		goto a
	}
	V = d + 4
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 76 < uint32(k) {
		goto aQ
	}
	if 57 < uint32(k) {
		goto aS
	}
	if uint32(k) < 48 {
		e = f
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if a7 == 45 {
		goto aN
	}
	goto aJ
a2:
	if j == 77 {
		o = U
		goto j
	}
	if j != 87 {
		e = f
		goto a
	}
	p = U
	goto g
aR:
	if k == 77 {
		o = V
		goto j
	}
	if k != 87 {
		e = f
		goto a
	}
	p = V
	goto g
aL:
	if uint32(l) <= 87 {
		goto a4
	}
	if l != 89 {
		e = f
		goto a
	}
	s = y
	goto n
aM:
	if uint32(l) < 48 {
		e = f
		goto a
	}
	if ar < 3 {
		goto d
	}
	a9 = 1
	ba = y + a9
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ar = ar - a9
	a8 = ch
	y = ba
	goto aK
a4:
	if l == 87 {
		p = y
		goto g
	}
	if l != 77 {
		e = f
		goto a
	}
	o = y
	goto j
aE:
	if as != 51 {
		e = f
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ck&254 != 48 {
		e = f
		goto a
	}
	goto aF
aG:
	if at != 50 {
		e = f
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if 5 <= uint32((cn-48)&255) {
		e = f
		goto a
	}
	goto aH
a5:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 10 <= uint32((cQ-48)&255) {
		goto b
	}
	goto z
aB:
	if uint32(W) < 51 {
		goto a5
	}
	if W != 51 {
		goto b
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if cO&254 != 48 {
		goto b
	}
	goto z
aC:
	if au != 50 {
		goto b
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 5 <= uint32((cS-48)&255) {
		goto b
	}
	goto aD
a6:
	if uint32(t) <= 77 {
		goto a7
	}
	if t != 87 {
		e = n
		goto a
	}
	p = G
	goto g
aA:
	bc = 2
	aw = r - s - bc
	G = s + bc
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw < 3 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 68 < uint32(t) {
		goto a6
	}
	if uint32(t) < 48 {
		e = n
		goto a
	}
	bd = 1
	be = G + bd
	if uint32(t) < 58 {
		aw = aw - bd
		G = be
		goto a8
	}
	if t != 68 {
		e = n
		goto a
	}
	q = be - 1
	goto f
a7:
	if t != 77 {
		e = n
		goto a
	}
	o = G
	goto j
az:
	bf = 2
	ay = r - o - bf
	H = o + bf
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay < 3 {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(X) <= 67 {
		goto ba
	}
	if X == 87 {
		p = H
		goto g
	}
	if X != 68 {
		e = A
		goto a
	}
	q = H
	goto f
ba:
	bg = 1
	if 10 <= uint32((X-48)&255) {
		e = A
		goto a
	}
	ay = ay - bg
	H = H + bg
	goto a9
p:
	e = aI + 1
	goto a
B:
	ab = aa + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if 9 < uint32((cZ-48)&255) {
		e = ab
		goto a
	}
	ac = aa + 3
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(ac) {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(aH) < 48 {
		e = ab
		goto a
	}
	bn = ac + 1
	if uint32(aH) < 58 {
		ac = bn
		goto bb
	}
	if aH != 83 {
		e = ab
		goto a
	}
	aI = bn - 1
	goto p
aw:
	L = aE
	aG = aF
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG < 2 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(Z) <= 76 {
		goto bd
	}
	if Z == 77 {
		goto be
	}
	if Z != 83 {
		e = K
		goto a
	}
	aI = L
	goto p
av:
	if uint32(v) <= 77 {
		goto bf
	}
	if v != 83 {
		e = I
		goto a
	}
	aI = J
	goto p
bf:
	if v != 77 {
		e = I
		goto a
	}
	aa = J - 1
	goto B
bd:
	bm = 1
	if 10 <= uint32((Z-48)&255) {
		goto x
	}
	L = L + bm
	aG = aG - bm
	goto bc
be:
	aa = L - 1
	goto B
aj:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bo
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bp
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bq
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = br
	goto aq
bg:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 10 <= uint32((de-48)&255) {
		goto b
	}
	goto v
ag:
	if uint32(ad) < 51 {
		goto bg
	}
	if ad != 51 {
		goto b
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dc&254 != 48 {
		goto b
	}
	goto v
ah:
	if aJ != 50 {
		goto b
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 5 <= uint32((dg-48)&255) {
		goto b
	}
	goto ai
ac:
	bu = 72
	goto ad
ae:
	bv = c + 44
	goto af
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aL + 2
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2)))
	aM = 1
	by = dB
	goto U
V:
	m.StepsLeft = b - 1
	Fn625(m, c, 8401646)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto c
	}
	goto s
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aM != 0 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = x
	goto e
W:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dG)+40)) = x
	goto e
aa:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dF)+24)) = x
	goto e
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d0 = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = d0 + x
	goto e
X:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dZ = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = dZ + x*7
	goto e
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dE))) = x
	goto e
bh:
	*(*int64)(unsafe.Add(a, uint32(bB)+32)) = x
	goto e
}
func Fn1362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var dr, b, ds, dt, cc, bP, du, bQ, bR, dv, cd, R, bC, N, dw, ce int32
	var cf, dx, cg, bS, bT, dy, dz, ch, bU, dA, dB, ci, cj, dC, bD, ck int32
	var cl, cm, cn, bV, dD, O, co, bE, bF, bW, bX, bG, P, bY, bZ, b0 int32
	var cp, cq, dE, cr, cs, ct, cu, dF, cv, cw, b1, cx, dG, dH, cy, d int32
	var e, f, cz, b2, bH, b3, bI, cA, cB, bJ, dI, cC, l, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, S, n, c, dY int32
	var o, dZ, p, d0, q, d1, d2, d3, T, d4, d5, d6, d7, U, d8, d9 int32
	var ea, eb, V, ec, ed, ee, ef, W, eg, eh, ei, ej, X, ek, el, em int32
	var en, Y, eo, ep, eq, er, Z, es, et, eu, ev, aa, ew, ex, ey, ez int32
	var ab, eA, eB, eC, eD, ac, eE, eF, eG, eH, ad, eI, eJ, eK, eL, ae int32
	var eM, eN, eO, eP, af, eQ, eR, eS, eT, ag, eU, eV, eW, eX, ah, eY int32
	var eZ, e0, e1, e2, bK, e3, cD, cE, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, ai, fk, fl, fm, fn, fo, fp, aj int32
	var fq, fr, fs, ft, ak, fu, fv, fw, fx, al, fy, fz, fA, fB, am, fC int32
	var fD, fE, fF, an, fG, fH, fI, fJ, ao, fK, fL, fM, fN, ap, fO, fP int32
	var fQ, fR, aq, fS, fT, fU, fV, ar, fW, fX, fY, fZ, as, f0, f1, f2 int32
	var f3, at, f4, f5, f6, f7, au, f8, f9, ga, gb, av, gc, gd, ge, gf int32
	var aw, gg, gh, gi, gj, ax, gk, gl, gm, gn, gp, gq, cF, cG, cH, Q int32
	var b4, cI, cJ, cK, cL, b5, gr, b6, s, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, gC, gD, gE, gF, ay, u, h, gG, v, gH, w, gI, x int32
	var gJ, gK, az, gL, gM, gN, gO, aA, gP, gQ, gR, gS, aB, gT, gU, gV int32
	var gW, aC, gX, gY, gZ, g0, aD, g1, g2, g3, g4, aE, g5, g6, g7, g8 int32
	var aF, g9, ha, hb, hc, aG, hd, he, hf, hg, aH, hh, hi, hj, hk, aI int32
	var hl, hm, hn, ho, aJ, hp, hq, hr, hs, aK, ht, hu, hv, hw, aL, hx int32
	var hy, hz, hA, aM, hB, hC, hD, hE, aN, hF, hG, hH, hI, hJ, cM, hK int32
	var b7, b8, cN, cO, cP, bL, hL, cQ, t, hM, hN, hO, hP, hQ, hR, hS int32
	var hT, hU, hV, hW, hX, hY, hZ, aO, y, i, h0, z, h1, A, h2, B int32
	var h3, h4, aP, h5, h6, h7, h8, aQ, h9, ia, ib, ic, aR, id, ie, ig int32
	var ih, aS, ii, ij, ik, il, aT, im, in, io, ip, aU, iq, ir, is, it int32
	var aV, iu, iv, iw, ix, aW, iy, iz, iA, iB, aX, iC, iD, iE, iF, aY int32
	var iG, iH, iI, iJ, aZ, iK, iL, iM, iN, a0, iO, iP, iQ, iR, a1, iS int32
	var iT, iU, iV, a2, iW, iX, iY, iZ, a3, i0, i1, i2, i3, i4, cR, i5 int32
	var cS, cT, i6, i7, cU, cV, L, b9, i8, cW, i9, cX, ja, cY, cZ, jb int32
	var jc, jd, c0, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, a4, c1, c2, jw, c3, jx, c4, c5, c6, C, a5 int32
	var D, j, jy, E, jz, F, jA, G, jB, a6, jC, jD, jE, jF, a7, jG int32
	var jH, jI, jJ, a8, jK, jL, jM, jN, a9, jO, jP, jQ, jR, ba, jS, jT int32
	var jU, jV, bb, jW, jX, jY, jZ, bc, j0, j1, j2, j3, bd, j4, j5, j6 int32
	var j7, be, j8, j9, ka, kb, bf, kc, kd, ke, kf, bg, kg, kh, ki, kj int32
	var bh, kk, kl, km, kn, bi, ko, kp, kq, kr, bj, ks, kt, ku, kv, bk int32
	var kw, kx, ky, kz, c7, c8, c9, kA, kB, kC, kD, bM, da, db, dc, dd int32
	var de, ca, bN, bl, cb, df, dg, kE, dh, di, kF, dj, dk, kG, kH, kI int32
	var kJ, dl, kK, kL, dm, kM, kN, kO, dn, H, kP, kQ, kR, kS, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, r, do, k2, k3, k4, k5, bm, I, k int32
	var k6, J, k7, K, k8, k9, bn, la, lb, lc, ld, bo, le, lf, lg, lh int32
	var bp, li, lj, lk, ll, bq, lm, ln, lo, lp, br, lq, lr, ls, lt, bs int32
	var lu, lv, lw, lx, bt, ly, lz, lA, lB, bu, lC, lD, lE, lF, bv, lG int32
	var lH, lI, lJ, bw, lK, lL, lM, lN, bx, lO, lP, lQ, lR, by, lS, lT int32
	var lU, lV, bz, lW, lX, lY, lZ, bA, l5, l6, l7, l8, bB, l9, ma, mb int32
	var mc, md, me, dp, dq, bO int32
	var mf, mg, mh int64
	dr = m.G0
	b = dr - 4272
	m.G0 = b
	if l3 <= 60 {
		goto d
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ds != 36 {
		goto b
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if dt != 50 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((cc-123)&255) < 230 {
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[14]))))
	if bP == 0 {
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if du != 36 {
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if uint32((bQ-52)&255) < 252 {
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if base.B2i32(uint32((bR-58)&255) < 246)|base.B2i32(bQ == 51)&base.B2i32(49 < uint32(bR)) != 0 {
		goto b
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if dv == 36 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
	bO = 0
c:
	m.G0 = b + 4272
	m.StepsLeft = g
	return bO
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = 68
	bO = 0
	goto c
e:
	cd = int32(1) << (uint(bQ*10+bR-528) % 32)
	if uint32(cd) < uint32(l4) {
		goto a
	}
	R = b + 4248
	bC = 0
	N = l1 + 7
f:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ce = dw - 32
	if 95 < uint32(ce) {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[15]))))
	if 63 < uint32(cf) {
		goto a
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	cg = dx - 32
	if 95 < uint32(cg) {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[15]))))
	if 63 < uint32(bS) {
		goto a
	}
	bT = b + 8 + bC
	dy = cf<<2 | int32(uint32(bS)>>4)
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[16]))) = uint8(dy)
	if 14 < uint32(bC) {
		goto g
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	ch = dz - 32
	if 95 < uint32(ch) {
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[15]))))
	if 63 < uint32(bU) {
		goto a
	}
	dA = bS<<4 | int32(uint32(bU)>>2)
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[17]))) = uint8(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	ci = dB - 32
	if 95 < uint32(ci) {
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[15]))))
	if 63 < uint32(cj) {
		goto a
	}
	dC = cj | bU<<6
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[18]))) = uint8(dC)
	bC = bC + 3
	N = N + 4
	goto f
g:
	bD = R
	ck = 4
h:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bD)))
	cm = 16711935
	*(*int32)(unsafe.Add(a, uint32(bD))) = base.I32_rotr(cl&cm, int32(8)) | base.I32_rotr(cl, int32(24))&cm
	cn = ck - 1
	if cn != 0 {
		bD = bD + 4
		ck = cn
		goto h
	}
	bV = 0
	dD = m.G0
	O = dD - 16
	co = l0
	bE = bV
	bF = bV
	bW = bV
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if bE != 18 {
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	cy = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = dH ^ (cy-(bF&65535|int32(uint32(bF)>>16)))&(bP<<15&(bW<<9))&cy
	base.MemoryCopy(m, b+8, int32(9200652), int32(4096))
	d = b + 1032
	e = b + 2056
	f = b + 3080
	cz = 0
	b2 = cz
	bH = b + 4108
	b3 = 0
	bI = cz
k:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if 18 <= uint32(bI) {
		goto l
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	dn = 8
	H = b + dn
	kP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	r = 2
	do = R + bI&r<<(uint(r)%32)
	k2 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	k4 = *(*int32)(unsafe.Add(a, uint32(do)))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	bm = k4 ^ k5 ^ b3
	I = 22
	k = 1020
	k6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(I)%32))&k+H)))
	J = 14
	k7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bm)>>(uint(J)%32))&k)))
	K = 6
	k8 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bm)>>(uint(K)%32))&k)))
	k9 = *(*int32)(unsafe.Add(a, uint32(f+bm<<(uint(r)%32)&k)))
	bn = b2 ^ (k2 ^ k3 ^ (k6 + k7 ^ k8 + k9))
	la = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(I)%32))&k+H)))
	lb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bn)>>(uint(J)%32))&k)))
	lc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bn)>>(uint(K)%32))&k)))
	ld = *(*int32)(unsafe.Add(a, uint32(f+bn<<(uint(r)%32)&k)))
	bo = k1 ^ (la + lb ^ lc + ld) ^ bm
	le = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(I)%32))&k+H)))
	lf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bo)>>(uint(J)%32))&k)))
	lg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bo)>>(uint(K)%32))&k)))
	lh = *(*int32)(unsafe.Add(a, uint32(f+bo<<(uint(r)%32)&k)))
	bp = k0 ^ (le + lf ^ lg + lh) ^ bn
	li = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(I)%32))&k+H)))
	lj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bp)>>(uint(J)%32))&k)))
	lk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bp)>>(uint(K)%32))&k)))
	ll = *(*int32)(unsafe.Add(a, uint32(f+bp<<(uint(r)%32)&k)))
	bq = kZ ^ (li + lj ^ lk + ll) ^ bo
	lm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(I)%32))&k+H)))
	ln = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bq)>>(uint(J)%32))&k)))
	lo = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bq)>>(uint(K)%32))&k)))
	lp = *(*int32)(unsafe.Add(a, uint32(f+bq<<(uint(r)%32)&k)))
	br = kY ^ (lm + ln ^ lo + lp) ^ bp
	lq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(I)%32))&k+H)))
	lr = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(br)>>(uint(J)%32))&k)))
	ls = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(br)>>(uint(K)%32))&k)))
	lt = *(*int32)(unsafe.Add(a, uint32(f+br<<(uint(r)%32)&k)))
	bs = kX ^ (lq + lr ^ ls + lt) ^ bq
	lu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(I)%32))&k+H)))
	lv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bs)>>(uint(J)%32))&k)))
	lw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bs)>>(uint(K)%32))&k)))
	lx = *(*int32)(unsafe.Add(a, uint32(f+bs<<(uint(r)%32)&k)))
	bt = kW ^ (lu + lv ^ lw + lx) ^ br
	ly = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(I)%32))&k+H)))
	lz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bt)>>(uint(J)%32))&k)))
	lA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bt)>>(uint(K)%32))&k)))
	lB = *(*int32)(unsafe.Add(a, uint32(f+bt<<(uint(r)%32)&k)))
	bu = kV ^ (ly + lz ^ lA + lB) ^ bs
	lC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(I)%32))&k+H)))
	lD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bu)>>(uint(J)%32))&k)))
	lE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bu)>>(uint(K)%32))&k)))
	lF = *(*int32)(unsafe.Add(a, uint32(f+bu<<(uint(r)%32)&k)))
	bv = kU ^ (lC + lD ^ lE + lF) ^ bt
	lG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(I)%32))&k+H)))
	lH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bv)>>(uint(J)%32))&k)))
	lI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bv)>>(uint(K)%32))&k)))
	lJ = *(*int32)(unsafe.Add(a, uint32(f+bv<<(uint(r)%32)&k)))
	bw = kT ^ (lG + lH ^ lI + lJ) ^ bu
	lK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(I)%32))&k+H)))
	lL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bw)>>(uint(J)%32))&k)))
	lM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bw)>>(uint(K)%32))&k)))
	lN = *(*int32)(unsafe.Add(a, uint32(f+bw<<(uint(r)%32)&k)))
	bx = kS ^ (lK + lL ^ lM + lN) ^ bv
	lO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(I)%32))&k+H)))
	lP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bx)>>(uint(J)%32))&k)))
	lQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bx)>>(uint(K)%32))&k)))
	lR = *(*int32)(unsafe.Add(a, uint32(f+bx<<(uint(r)%32)&k)))
	by = kR ^ (lO + lP ^ lQ + lR) ^ bw
	lS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(I)%32))&k+H)))
	lT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(by)>>(uint(J)%32))&k)))
	lU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(by)>>(uint(K)%32))&k)))
	lV = *(*int32)(unsafe.Add(a, uint32(f+by<<(uint(r)%32)&k)))
	bz = kQ ^ (lS + lT ^ lU + lV) ^ bx
	lW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(I)%32))&k+H)))
	lX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bz)>>(uint(J)%32))&k)))
	lY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bz)>>(uint(K)%32))&k)))
	lZ = *(*int32)(unsafe.Add(a, uint32(f+bz<<(uint(r)%32)&k)))
	bA = kP ^ (lW + lX ^ lY + lZ) ^ by
	l5 = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bA)>>(uint(I)%32))&k)))
	l6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bA)>>(uint(J)%32))&k)))
	l7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bA)>>(uint(K)%32))&k)))
	l8 = *(*int32)(unsafe.Add(a, uint32(f+bA<<(uint(r)%32)&k)))
	bB = kO ^ (l5 + l6 ^ l7 + l8) ^ bz
	l9 = *(*int32)(unsafe.Add(a, uint32(f+bB<<(uint(r)%32)&k)))
	ma = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bB)>>(uint(K)%32))&k)))
	mb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(I)%32))&k+H)))
	mc = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bB)>>(uint(J)%32))&k)))
	md = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	me = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	dp = me ^ bB
	*(*int32)(unsafe.Add(a, uint32(bH-4))) = dp
	dq = md ^ (l9 + (ma ^ (mb + mc))) ^ bA
	*(*int32)(unsafe.Add(a, uint32(bH))) = dq
	b2 = dq
	bH = bH + dn
	b3 = dp
	bI = bI + r
	goto k
a:
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
	bO = 0
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	bX = 0
	bG = bX
	P = co
	bY = bX
	bZ = bX
	b0 = bW
m:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if bG == 4 {
		b1 = bE << 2
		cx = *(*int32)(unsafe.Add(a, uint32(O+8+bP&1<<2)))
		*(*int32)(unsafe.Add(a, uint32(b+4176+b1))) = cx
		dG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[37])))
		*(*int32)(unsafe.Add(a, uint32(b+4104+b1))) = cx ^ dG
		co = P
		bE = bE + 1
		bF = bY ^ bZ | bF
		bW = b0
		goto i
	}
	cp = 8
	cq = bZ << (uint(cp) % 32)
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cq
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cr = cq | dE
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cr
	cs = bY << (uint(cp) % 32)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cs
	ct = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	cu = cs | ct
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cu
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dF != 0 {
		goto n
	}
	cv = l0
o:
	if bG != 0 {
		goto p
	}
	cw = 0
q:
	bG = bG + 1
	P = cv
	bY = cu
	bZ = cr
	b0 = cw | b0
	goto m
n:
	cv = P + 1
	goto o
p:
	cw = ct & 128
	goto q
r:
	bO = l2
	goto c
l:
	cA = b2
	cB = b3
	bJ = 0
s:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	cC = 8
	l = b + cC
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	S = dW ^ (dX ^ cB)
	n = 22
	c = 1020
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(n)%32))&c+l)))
	o = 14
	dZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(S)>>(uint(o)%32))&c)))
	p = 6
	d0 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(S)>>(uint(p)%32))&c)))
	q = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(f+S<<(uint(q)%32)&c)))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	T = dY + dZ ^ d0 + d1 ^ (d2 ^ (d3 ^ cA))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(n)%32))&c+l)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(T)>>(uint(o)%32))&c)))
	d6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(T)>>(uint(p)%32))&c)))
	d7 = *(*int32)(unsafe.Add(a, uint32(f+T<<(uint(q)%32)&c)))
	U = dV ^ (d4 + d5 ^ d6 + d7) ^ S
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(n)%32))&c+l)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(U)>>(uint(o)%32))&c)))
	ea = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(U)>>(uint(p)%32))&c)))
	eb = *(*int32)(unsafe.Add(a, uint32(f+U<<(uint(q)%32)&c)))
	V = dU ^ (d8 + d9 ^ ea + eb) ^ T
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(n)%32))&c+l)))
	ed = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(V)>>(uint(o)%32))&c)))
	ee = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(V)>>(uint(p)%32))&c)))
	ef = *(*int32)(unsafe.Add(a, uint32(f+V<<(uint(q)%32)&c)))
	W = dT ^ (ec + ed ^ ee + ef) ^ U
	eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(n)%32))&c+l)))
	eh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(W)>>(uint(o)%32))&c)))
	ei = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(W)>>(uint(p)%32))&c)))
	ej = *(*int32)(unsafe.Add(a, uint32(f+W<<(uint(q)%32)&c)))
	X = dS ^ (eg + eh ^ ei + ej) ^ V
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(n)%32))&c+l)))
	el = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(X)>>(uint(o)%32))&c)))
	em = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(X)>>(uint(p)%32))&c)))
	en = *(*int32)(unsafe.Add(a, uint32(f+X<<(uint(q)%32)&c)))
	Y = dR ^ (ek + el ^ em + en) ^ W
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(n)%32))&c+l)))
	ep = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(Y)>>(uint(o)%32))&c)))
	eq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(Y)>>(uint(p)%32))&c)))
	er = *(*int32)(unsafe.Add(a, uint32(f+Y<<(uint(q)%32)&c)))
	Z = dQ ^ (eo + ep ^ eq + er) ^ X
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(n)%32))&c+l)))
	et = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(Z)>>(uint(o)%32))&c)))
	eu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(Z)>>(uint(p)%32))&c)))
	ev = *(*int32)(unsafe.Add(a, uint32(f+Z<<(uint(q)%32)&c)))
	aa = dP ^ (es + et ^ eu + ev) ^ Y
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(n)%32))&c+l)))
	ex = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aa)>>(uint(o)%32))&c)))
	ey = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aa)>>(uint(p)%32))&c)))
	ez = *(*int32)(unsafe.Add(a, uint32(f+aa<<(uint(q)%32)&c)))
	ab = dO ^ (ew + ex ^ ey + ez) ^ Z
	eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(n)%32))&c+l)))
	eB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ab)>>(uint(o)%32))&c)))
	eC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ab)>>(uint(p)%32))&c)))
	eD = *(*int32)(unsafe.Add(a, uint32(f+ab<<(uint(q)%32)&c)))
	ac = dN ^ (eA + eB ^ eC + eD) ^ aa
	eE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(n)%32))&c+l)))
	eF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ac)>>(uint(o)%32))&c)))
	eG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ac)>>(uint(p)%32))&c)))
	eH = *(*int32)(unsafe.Add(a, uint32(f+ac<<(uint(q)%32)&c)))
	ad = dM ^ (eE + eF ^ eG + eH) ^ ab
	eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(n)%32))&c+l)))
	eJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ad)>>(uint(o)%32))&c)))
	eK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ad)>>(uint(p)%32))&c)))
	eL = *(*int32)(unsafe.Add(a, uint32(f+ad<<(uint(q)%32)&c)))
	ae = dL ^ (eI + eJ ^ eK + eL) ^ ac
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(n)%32))&c+l)))
	eN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ae)>>(uint(o)%32))&c)))
	eO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ae)>>(uint(p)%32))&c)))
	eP = *(*int32)(unsafe.Add(a, uint32(f+ae<<(uint(q)%32)&c)))
	af = dK ^ (eM + eN ^ eO + eP) ^ ad
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(n)%32))&c+l)))
	eR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(af)>>(uint(o)%32))&c)))
	eS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(af)>>(uint(p)%32))&c)))
	eT = *(*int32)(unsafe.Add(a, uint32(f+af<<(uint(q)%32)&c)))
	ag = dJ ^ (eQ + eR ^ eS + eT) ^ ae
	eU = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ag)>>(uint(n)%32))&c)))
	eV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ag)>>(uint(o)%32))&c)))
	eW = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ag)>>(uint(p)%32))&c)))
	eX = *(*int32)(unsafe.Add(a, uint32(f+ag<<(uint(q)%32)&c)))
	ah = dI ^ (eU + eV ^ eW + eX) ^ af
	eY = *(*int32)(unsafe.Add(a, uint32(f+ah<<(uint(q)%32)&c)))
	eZ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ah)>>(uint(p)%32))&c)))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(n)%32))&c+l)))
	e1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ah)>>(uint(o)%32))&c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	bK = l + bJ
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	cD = e3 ^ ah
	*(*int32)(unsafe.Add(a, uint32(bK))) = cD
	cE = e2 ^ (eY + (eZ ^ (e1 + e0))) ^ ag
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = cE
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	ai = fi ^ fj ^ cD
	fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(n)%32))&c+l)))
	fl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ai)>>(uint(o)%32))&c)))
	fm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ai)>>(uint(p)%32))&c)))
	fn = *(*int32)(unsafe.Add(a, uint32(f+ai<<(uint(q)%32)&c)))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	aj = fk + fl ^ fm + fn ^ (fo ^ fp) ^ cE
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(n)%32))&c+l)))
	fr = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aj)>>(uint(o)%32))&c)))
	fs = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aj)>>(uint(p)%32))&c)))
	ft = *(*int32)(unsafe.Add(a, uint32(f+aj<<(uint(q)%32)&c)))
	ak = fh ^ (fq + fr ^ fs + ft) ^ ai
	fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(n)%32))&c+l)))
	fv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ak)>>(uint(o)%32))&c)))
	fw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ak)>>(uint(p)%32))&c)))
	fx = *(*int32)(unsafe.Add(a, uint32(f+ak<<(uint(q)%32)&c)))
	al = fg ^ (fu + fv ^ fw + fx) ^ aj
	fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(n)%32))&c+l)))
	fz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(al)>>(uint(o)%32))&c)))
	fA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(al)>>(uint(p)%32))&c)))
	fB = *(*int32)(unsafe.Add(a, uint32(f+al<<(uint(q)%32)&c)))
	am = ff ^ (fy + fz ^ fA + fB) ^ ak
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(n)%32))&c+l)))
	fD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(am)>>(uint(o)%32))&c)))
	fE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(am)>>(uint(p)%32))&c)))
	fF = *(*int32)(unsafe.Add(a, uint32(f+am<<(uint(q)%32)&c)))
	an = fe ^ (fC + fD ^ fE + fF) ^ al
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(n)%32))&c+l)))
	fH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(an)>>(uint(o)%32))&c)))
	fI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(an)>>(uint(p)%32))&c)))
	fJ = *(*int32)(unsafe.Add(a, uint32(f+an<<(uint(q)%32)&c)))
	ao = fd ^ (fG + fH ^ fI + fJ) ^ am
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(n)%32))&c+l)))
	fL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ao)>>(uint(o)%32))&c)))
	fM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ao)>>(uint(p)%32))&c)))
	fN = *(*int32)(unsafe.Add(a, uint32(f+ao<<(uint(q)%32)&c)))
	ap = fc ^ (fK + fL ^ fM + fN) ^ an
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(n)%32))&c+l)))
	fP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ap)>>(uint(o)%32))&c)))
	fQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ap)>>(uint(p)%32))&c)))
	fR = *(*int32)(unsafe.Add(a, uint32(f+ap<<(uint(q)%32)&c)))
	aq = fb ^ (fO + fP ^ fQ + fR) ^ ao
	fS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(n)%32))&c+l)))
	fT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aq)>>(uint(o)%32))&c)))
	fU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aq)>>(uint(p)%32))&c)))
	fV = *(*int32)(unsafe.Add(a, uint32(f+aq<<(uint(q)%32)&c)))
	ar = fa ^ (fS + fT ^ fU + fV) ^ ap
	fW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(n)%32))&c+l)))
	fX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ar)>>(uint(o)%32))&c)))
	fY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ar)>>(uint(p)%32))&c)))
	fZ = *(*int32)(unsafe.Add(a, uint32(f+ar<<(uint(q)%32)&c)))
	as = e9 ^ (fW + fX ^ fY + fZ) ^ aq
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(n)%32))&c+l)))
	f1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(as)>>(uint(o)%32))&c)))
	f2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(as)>>(uint(p)%32))&c)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f+as<<(uint(q)%32)&c)))
	at = e8 ^ (f0 + f1 ^ f2 + f3) ^ ar
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(n)%32))&c+l)))
	f5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(at)>>(uint(o)%32))&c)))
	f6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(at)>>(uint(p)%32))&c)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f+at<<(uint(q)%32)&c)))
	au = e7 ^ (f4 + f5 ^ f6 + f7) ^ as
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(n)%32))&c+l)))
	f9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(au)>>(uint(o)%32))&c)))
	ga = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(au)>>(uint(p)%32))&c)))
	gb = *(*int32)(unsafe.Add(a, uint32(f+au<<(uint(q)%32)&c)))
	av = e6 ^ (f8 + f9 ^ ga + gb) ^ at
	gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(n)%32))&c+l)))
	gd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(av)>>(uint(o)%32))&c)))
	ge = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(av)>>(uint(p)%32))&c)))
	gf = *(*int32)(unsafe.Add(a, uint32(f+av<<(uint(q)%32)&c)))
	aw = e5 ^ (gc + gd ^ ge + gf) ^ au
	gg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(n)%32))&c+l)))
	gh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aw)>>(uint(o)%32))&c)))
	gi = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aw)>>(uint(p)%32))&c)))
	gj = *(*int32)(unsafe.Add(a, uint32(f+aw<<(uint(q)%32)&c)))
	ax = e4 ^ (gg + gh ^ gi + gj) ^ av
	gk = *(*int32)(unsafe.Add(a, uint32(f+ax<<(uint(q)%32)&c)))
	gl = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ax)>>(uint(p)%32))&c)))
	gm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(n)%32))&c+l)))
	gn = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ax)>>(uint(o)%32))&c)))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	cF = gq ^ ax
	*(*int32)(unsafe.Add(a, uint32(bK+cC))) = cF
	cG = gp ^ (gk + (gl ^ (gm + gn))) ^ aw
	*(*int32)(unsafe.Add(a, uint32(bK+12))) = cG
	if uint32(bJ) < 4076 {
		cA = cG
		cB = cF
		bJ = bJ + 16
		goto s
	}
	cH = cd
t:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	Q = b + 4180
	b4 = 0
u:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if !(18 <= uint32(b4)) {
		dl = Q - 76
		kK = *(*int32)(unsafe.Add(a, uint32(dl)))
		kL = *(*int32)(unsafe.Add(a, uint32(Q-4)))
		*(*int32)(unsafe.Add(a, uint32(dl))) = kK ^ kL
		dm = Q - 72
		kM = *(*int32)(unsafe.Add(a, uint32(dm)))
		kN = *(*int32)(unsafe.Add(a, uint32(Q)))
		*(*int32)(unsafe.Add(a, uint32(dm))) = kM ^ kN
		Q = Q + 8
		b4 = b4 + 2
		goto u
	}
	cI = 1
v:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	cJ = 0
	cK = cJ
	cL = cJ
	b5 = 4088
w:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	b6 = 8
	s = b + b6
	gs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	ay = gF ^ cL
	u = 22
	h = 1020
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(u)%32))&h+s)))
	v = 14
	gH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ay)>>(uint(v)%32))&h)))
	w = 6
	gI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ay)>>(uint(w)%32))&h)))
	x = 2
	gJ = *(*int32)(unsafe.Add(a, uint32(f+ay<<(uint(x)%32)&h)))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	az = gG + gH ^ gI + gJ ^ (gK ^ cK)
	gL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(u)%32))&h+s)))
	gM = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(az)>>(uint(v)%32))&h)))
	gN = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(az)>>(uint(w)%32))&h)))
	gO = *(*int32)(unsafe.Add(a, uint32(f+az<<(uint(x)%32)&h)))
	aA = gE ^ (gL + gM ^ gN + gO) ^ ay
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(u)%32))&h+s)))
	gQ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aA)>>(uint(v)%32))&h)))
	gR = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aA)>>(uint(w)%32))&h)))
	gS = *(*int32)(unsafe.Add(a, uint32(f+aA<<(uint(x)%32)&h)))
	aB = gD ^ (gP + gQ ^ gR + gS) ^ az
	gT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(u)%32))&h+s)))
	gU = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(v)%32))&h)))
	gV = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aB)>>(uint(w)%32))&h)))
	gW = *(*int32)(unsafe.Add(a, uint32(f+aB<<(uint(x)%32)&h)))
	aC = gC ^ (gT + gU ^ gV + gW) ^ aA
	gX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(u)%32))&h+s)))
	gY = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(v)%32))&h)))
	gZ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aC)>>(uint(w)%32))&h)))
	g0 = *(*int32)(unsafe.Add(a, uint32(f+aC<<(uint(x)%32)&h)))
	aD = gB ^ (gX + gY ^ gZ + g0) ^ aB
	g1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(u)%32))&h+s)))
	g2 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(v)%32))&h)))
	g3 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aD)>>(uint(w)%32))&h)))
	g4 = *(*int32)(unsafe.Add(a, uint32(f+aD<<(uint(x)%32)&h)))
	aE = gA ^ (g1 + g2 ^ g3 + g4) ^ aC
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(u)%32))&h+s)))
	g6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(v)%32))&h)))
	g7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aE)>>(uint(w)%32))&h)))
	g8 = *(*int32)(unsafe.Add(a, uint32(f+aE<<(uint(x)%32)&h)))
	aF = gz ^ (g5 + g6 ^ g7 + g8) ^ aD
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(u)%32))&h+s)))
	ha = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(v)%32))&h)))
	hb = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aF)>>(uint(w)%32))&h)))
	hc = *(*int32)(unsafe.Add(a, uint32(f+aF<<(uint(x)%32)&h)))
	aG = gy ^ (g9 + ha ^ hb + hc) ^ aE
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(u)%32))&h+s)))
	he = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(v)%32))&h)))
	hf = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aG)>>(uint(w)%32))&h)))
	hg = *(*int32)(unsafe.Add(a, uint32(f+aG<<(uint(x)%32)&h)))
	aH = gx ^ (hd + he ^ hf + hg) ^ aF
	hh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(u)%32))&h+s)))
	hi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(v)%32))&h)))
	hj = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aH)>>(uint(w)%32))&h)))
	hk = *(*int32)(unsafe.Add(a, uint32(f+aH<<(uint(x)%32)&h)))
	aI = gw ^ (hh + hi ^ hj + hk) ^ aG
	hl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(u)%32))&h+s)))
	hm = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(v)%32))&h)))
	hn = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aI)>>(uint(w)%32))&h)))
	ho = *(*int32)(unsafe.Add(a, uint32(f+aI<<(uint(x)%32)&h)))
	aJ = gv ^ (hl + hm ^ hn + ho) ^ aH
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(u)%32))&h+s)))
	hq = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(v)%32))&h)))
	hr = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aJ)>>(uint(w)%32))&h)))
	hs = *(*int32)(unsafe.Add(a, uint32(f+aJ<<(uint(x)%32)&h)))
	aK = gu ^ (hp + hq ^ hr + hs) ^ aI
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(u)%32))&h+s)))
	hu = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(v)%32))&h)))
	hv = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aK)>>(uint(w)%32))&h)))
	hw = *(*int32)(unsafe.Add(a, uint32(f+aK<<(uint(x)%32)&h)))
	aL = gt ^ (ht + hu ^ hv + hw) ^ aJ
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(u)%32))&h+s)))
	hy = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(v)%32))&h)))
	hz = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aL)>>(uint(w)%32))&h)))
	hA = *(*int32)(unsafe.Add(a, uint32(f+aL<<(uint(x)%32)&h)))
	aM = gs ^ (hx + hy ^ hz + hA) ^ aK
	hB = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aM)>>(uint(u)%32))&h)))
	hC = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(v)%32))&h)))
	hD = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aM)>>(uint(w)%32))&h)))
	hE = *(*int32)(unsafe.Add(a, uint32(f+aM<<(uint(x)%32)&h)))
	aN = gr ^ (hB + hC ^ hD + hE) ^ aL
	hF = *(*int32)(unsafe.Add(a, uint32(f+aN<<(uint(x)%32)&h)))
	hG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aN)>>(uint(w)%32))&h)))
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(u)%32))&h+s)))
	hI = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(v)%32))&h)))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	cM = b5 + s
	hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	b7 = hK ^ aN
	*(*int32)(unsafe.Add(a, uint32(cM+b6))) = b7
	b8 = hJ ^ (hF + (hG ^ (hH + hI))) ^ aM
	*(*int32)(unsafe.Add(a, uint32(cM+12))) = b8
	cN = b5 + b6
	if uint32(cN) < 4160 {
		cK = b8
		cL = b7
		b5 = cN
		goto w
	}
	cO = b8
	cP = b7
	bL = 0
x:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	cQ = 8
	t = b + cQ
	hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	aO = hZ ^ cP
	y = 22
	i = 1020
	h0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(y)%32))&i+t)))
	z = 14
	h1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(z)%32))&i)))
	A = 6
	h2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aO)>>(uint(A)%32))&i)))
	B = 2
	h3 = *(*int32)(unsafe.Add(a, uint32(f+aO<<(uint(B)%32)&i)))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	aP = h0 + h1 ^ h2 + h3 ^ (h4 ^ cO)
	h5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(y)%32))&i+t)))
	h6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(z)%32))&i)))
	h7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aP)>>(uint(A)%32))&i)))
	h8 = *(*int32)(unsafe.Add(a, uint32(f+aP<<(uint(B)%32)&i)))
	aQ = hY ^ (h5 + h6 ^ h7 + h8) ^ aO
	h9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(y)%32))&i+t)))
	ia = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(z)%32))&i)))
	ib = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aQ)>>(uint(A)%32))&i)))
	ic = *(*int32)(unsafe.Add(a, uint32(f+aQ<<(uint(B)%32)&i)))
	aR = hX ^ (h9 + ia ^ ib + ic) ^ aP
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(y)%32))&i+t)))
	ie = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(z)%32))&i)))
	ig = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aR)>>(uint(A)%32))&i)))
	ih = *(*int32)(unsafe.Add(a, uint32(f+aR<<(uint(B)%32)&i)))
	aS = hW ^ (id + ie ^ ig + ih) ^ aQ
	ii = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(y)%32))&i+t)))
	ij = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(z)%32))&i)))
	ik = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(A)%32))&i)))
	il = *(*int32)(unsafe.Add(a, uint32(f+aS<<(uint(B)%32)&i)))
	aT = hV ^ (ii + ij ^ ik + il) ^ aR
	im = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(y)%32))&i+t)))
	in = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(z)%32))&i)))
	io = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(A)%32))&i)))
	ip = *(*int32)(unsafe.Add(a, uint32(f+aT<<(uint(B)%32)&i)))
	aU = hU ^ (im + in ^ io + ip) ^ aS
	iq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(y)%32))&i+t)))
	ir = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(z)%32))&i)))
	is = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(A)%32))&i)))
	it = *(*int32)(unsafe.Add(a, uint32(f+aU<<(uint(B)%32)&i)))
	aV = hT ^ (iq + ir ^ is + it) ^ aT
	iu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(y)%32))&i+t)))
	iv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(z)%32))&i)))
	iw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(A)%32))&i)))
	ix = *(*int32)(unsafe.Add(a, uint32(f+aV<<(uint(B)%32)&i)))
	aW = hS ^ (iu + iv ^ iw + ix) ^ aU
	iy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(y)%32))&i+t)))
	iz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(z)%32))&i)))
	iA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(A)%32))&i)))
	iB = *(*int32)(unsafe.Add(a, uint32(f+aW<<(uint(B)%32)&i)))
	aX = hR ^ (iy + iz ^ iA + iB) ^ aV
	iC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(y)%32))&i+t)))
	iD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(z)%32))&i)))
	iE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(A)%32))&i)))
	iF = *(*int32)(unsafe.Add(a, uint32(f+aX<<(uint(B)%32)&i)))
	aY = hQ ^ (iC + iD ^ iE + iF) ^ aW
	iG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(y)%32))&i+t)))
	iH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(z)%32))&i)))
	iI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(A)%32))&i)))
	iJ = *(*int32)(unsafe.Add(a, uint32(f+aY<<(uint(B)%32)&i)))
	aZ = hP ^ (iG + iH ^ iI + iJ) ^ aX
	iK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(y)%32))&i+t)))
	iL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(z)%32))&i)))
	iM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(A)%32))&i)))
	iN = *(*int32)(unsafe.Add(a, uint32(f+aZ<<(uint(B)%32)&i)))
	a0 = hO ^ (iK + iL ^ iM + iN) ^ aY
	iO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(y)%32))&i+t)))
	iP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(z)%32))&i)))
	iQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(A)%32))&i)))
	iR = *(*int32)(unsafe.Add(a, uint32(f+a0<<(uint(B)%32)&i)))
	a1 = hN ^ (iO + iP ^ iQ + iR) ^ aZ
	iS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(y)%32))&i+t)))
	iT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(z)%32))&i)))
	iU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(A)%32))&i)))
	iV = *(*int32)(unsafe.Add(a, uint32(f+a1<<(uint(B)%32)&i)))
	a2 = hM ^ (iS + iT ^ iU + iV) ^ a0
	iW = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(a2)>>(uint(y)%32))&i)))
	iX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(z)%32))&i)))
	iY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(A)%32))&i)))
	iZ = *(*int32)(unsafe.Add(a, uint32(f+a2<<(uint(B)%32)&i)))
	a3 = hL ^ (iW + iX ^ iY + iZ) ^ a1
	i0 = *(*int32)(unsafe.Add(a, uint32(f+a3<<(uint(B)%32)&i)))
	i1 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(A)%32))&i)))
	i2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(y)%32))&i+t)))
	i3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a3)>>(uint(z)%32))&i)))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	cR = bL + t
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	cS = i5 ^ a3
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = i4 ^ (i0 + (i1 ^ (i2 + i3))) ^ a2
	*(*int32)(unsafe.Add(a, uint32(cR+4))) = cT
	if uint32(bL) < 4084 {
		cO = cT
		cP = cS
		bL = bL + cQ
		goto x
	}
	if cI != 0 {
		goto y
	}
	c0 = cH - 1
	if c0 != 0 {
		cH = c0
		goto t
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	js = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	a4 = 0
z:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if uint32(a4) <= 5 {
		goto A
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = kA
	mf = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = mh
	kB = int32(*(*int8)(unsafe.Add(a, uint32(l1)+28)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB)+uint32(_consts[42]))))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC&48)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+28)) = uint8(kD)
	bM = R
	da = 6
B:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	dc = 16711935
	*(*int32)(unsafe.Add(a, uint32(bM))) = base.I32_rotr(db&dc, int32(8)) | base.I32_rotr(db, int32(24))&dc
	dd = da - 1
	if dd != 0 {
		bM = bM + 4
		da = dd
		goto B
	}
	de = 0
	ca = de
	bN = de
C:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	bl = ca + l2
	cb = b + 8 + bN
	df = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[16]))))
	dg = 2
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(df)>>(uint(dg)%32)))+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+29))) = uint8(kE)
	dh = 4
	di = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[17]))))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(df<<(uint(dh)%32)&48|int32(uint32(di)>>(uint(dh)%32)))+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+30))) = uint8(kF)
	dj = di << (uint(dg) % 32) & 60
	if bN != 21 {
		goto D
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+31))) = uint8(kI)
	kJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+60)) = uint8(kJ)
	goto r
y:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	L = b + 4116
	b9 = 0
E:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if !(uint32(b9) <= 15) {
		jc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jc ^ cV
		jd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = jd ^ cU
		cI = 0
		goto v
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i8 ^ i6
	cW = L - 12
	i9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = i9 ^ cV
	cX = L - 8
	ja = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ja ^ cU
	cY = 4
	cZ = L - cY
	jb = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jb ^ i7
	L = L + 16
	b9 = b9 + cY
	goto E
A:
	c1 = 2
	c2 = a4 << (uint(c1) % 32)
	jw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[44])))
	c3 = (a4 | 1) << (uint(c1) % 32)
	jx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[44])))
	c4 = -64
	c5 = jw
	c6 = jx
F:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	C = b + 8
	a5 = c5 ^ jv
	D = 22
	j = 1020
	jy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(D)%32))&j+C)))
	E = 14
	jz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a5)>>(uint(E)%32))&j)))
	F = 6
	jA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(F)%32))&j)))
	G = 2
	jB = *(*int32)(unsafe.Add(a, uint32(f+a5<<(uint(G)%32)&j)))
	a6 = jy + jz ^ jA + jB ^ (c6 ^ ju)
	jC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(D)%32))&j+C)))
	jD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a6)>>(uint(E)%32))&j)))
	jE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(F)%32))&j)))
	jF = *(*int32)(unsafe.Add(a, uint32(f+a6<<(uint(G)%32)&j)))
	a7 = jt ^ (jC + jD ^ jE + jF) ^ a5
	jG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(D)%32))&j+C)))
	jH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a7)>>(uint(E)%32))&j)))
	jI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(F)%32))&j)))
	jJ = *(*int32)(unsafe.Add(a, uint32(f+a7<<(uint(G)%32)&j)))
	a8 = js ^ (jG + jH ^ jI + jJ) ^ a6
	jK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(D)%32))&j+C)))
	jL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a8)>>(uint(E)%32))&j)))
	jM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(F)%32))&j)))
	jN = *(*int32)(unsafe.Add(a, uint32(f+a8<<(uint(G)%32)&j)))
	a9 = jr ^ (jK + jL ^ jM + jN) ^ a7
	jO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(D)%32))&j+C)))
	jP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a9)>>(uint(E)%32))&j)))
	jQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(F)%32))&j)))
	jR = *(*int32)(unsafe.Add(a, uint32(f+a9<<(uint(G)%32)&j)))
	ba = jq ^ (jO + jP ^ jQ + jR) ^ a8
	jS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(D)%32))&j+C)))
	jT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ba)>>(uint(E)%32))&j)))
	jU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(F)%32))&j)))
	jV = *(*int32)(unsafe.Add(a, uint32(f+ba<<(uint(G)%32)&j)))
	bb = jp ^ (jS + jT ^ jU + jV) ^ a9
	jW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(D)%32))&j+C)))
	jX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bb)>>(uint(E)%32))&j)))
	jY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(F)%32))&j)))
	jZ = *(*int32)(unsafe.Add(a, uint32(f+bb<<(uint(G)%32)&j)))
	bc = jo ^ (jW + jX ^ jY + jZ) ^ ba
	j0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(D)%32))&j+C)))
	j1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bc)>>(uint(E)%32))&j)))
	j2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(F)%32))&j)))
	j3 = *(*int32)(unsafe.Add(a, uint32(f+bc<<(uint(G)%32)&j)))
	bd = jn ^ (j0 + j1 ^ j2 + j3) ^ bb
	j4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(D)%32))&j+C)))
	j5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bd)>>(uint(E)%32))&j)))
	j6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(F)%32))&j)))
	j7 = *(*int32)(unsafe.Add(a, uint32(f+bd<<(uint(G)%32)&j)))
	be = jm ^ (j4 + j5 ^ j6 + j7) ^ bc
	j8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(D)%32))&j+C)))
	j9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(be)>>(uint(E)%32))&j)))
	ka = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(F)%32))&j)))
	kb = *(*int32)(unsafe.Add(a, uint32(f+be<<(uint(G)%32)&j)))
	bf = jl ^ (j8 + j9 ^ ka + kb) ^ bd
	kc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(D)%32))&j+C)))
	kd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bf)>>(uint(E)%32))&j)))
	ke = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(F)%32))&j)))
	kf = *(*int32)(unsafe.Add(a, uint32(f+bf<<(uint(G)%32)&j)))
	bg = jk ^ (kc + kd ^ ke + kf) ^ be
	kg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(D)%32))&j+C)))
	kh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bg)>>(uint(E)%32))&j)))
	ki = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(F)%32))&j)))
	kj = *(*int32)(unsafe.Add(a, uint32(f+bg<<(uint(G)%32)&j)))
	bh = jj ^ (kg + kh ^ ki + kj) ^ bf
	kk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(D)%32))&j+C)))
	kl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bh)>>(uint(E)%32))&j)))
	km = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(F)%32))&j)))
	kn = *(*int32)(unsafe.Add(a, uint32(f+bh<<(uint(G)%32)&j)))
	bi = ji ^ (kk + kl ^ km + kn) ^ bg
	ko = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(D)%32))&j+C)))
	kp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bi)>>(uint(E)%32))&j)))
	kq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(F)%32))&j)))
	kr = *(*int32)(unsafe.Add(a, uint32(f+bi<<(uint(G)%32)&j)))
	bj = jh ^ (ko + kp ^ kq + kr) ^ bh
	ks = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(D)%32))&j+C)))
	kt = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bj)>>(uint(E)%32))&j)))
	ku = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bj)>>(uint(F)%32))&j)))
	kv = *(*int32)(unsafe.Add(a, uint32(f+bj<<(uint(G)%32)&j)))
	bk = jg ^ (ks + kt ^ ku + kv) ^ bi
	kw = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bk)>>(uint(D)%32))&j)))
	kx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bk)>>(uint(E)%32))&j)))
	ky = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bk)>>(uint(F)%32))&j)))
	kz = *(*int32)(unsafe.Add(a, uint32(f+bk<<(uint(G)%32)&j)))
	c7 = jf ^ (kw + kx ^ ky + kz) ^ bj
	c8 = bk ^ je
	c9 = c4 + 1
	if c9 != 0 {
		c4 = c9
		c5 = c8
		c6 = c7
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(R+c3))) = c7
	*(*int32)(unsafe.Add(a, uint32(R+c2))) = c8
	a4 = a4 + 2
	goto z
D:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[18]))))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(dk&63)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+32))) = uint8(kG)
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(dk)>>6))+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+31))) = uint8(kH)
	ca = ca + 4
	bN = bN + 3
	goto C
}
func Fn2060(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bv, fn, C, di, dj, fo, bX, fp, fq, dk, fr, fs, bY, ft, dl, dm int32
	var fu, fv, dn, do, dp, dq, dr, ds, dt, fw, fx, av, fy, bZ, fz, l int32
	var du, j, fA, dv, w, bw, aw, bx, fB, fC, b0, dw, b1, b2, dx, by int32
	var fD, fE, bz, dy, dz, fF, bA, fG, fH, bB, dA, b3, fI, b4, dB, bC int32
	var fJ, fK, bD, dC, dD, fL, b5, b6, dE, bE, fM, fN, bF, dF, dG, fO int32
	var dH, dI, fP, bG, fQ, fR, bH, dJ, dK, fS, bI, fT, fU, bJ, dL, dM int32
	var fV, bK, fW, fX, bL, dN, dO, dP, dQ, dR, y, z, A, B, D, b int32
	var d, i, n, ax, dS, H, b7, dT, I, b8, dU, k, b9, ca, J, fY int32
	var fZ, ay, f0, f1, az, f2, f3, dV, dW, f4, f5, bM, bN, dX, f6, cb int32
	var dY, cc, cd, K, f7, f8, aA, f9, ga, aB, gb, gc, dZ, d0, gd, ge int32
	var ce, cf, L, gf, gg, aC, gh, gi, aD, gj, gk, d1, d2, gl, gm, cg int32
	var ch, N, gn, gp, aE, gq, gr, aF, gs, gt, d3, d4, gu, gv, ci, cj int32
	var O, gw, gx, aG, gy, gz, aH, gA, gB, d5, d6, gC, gD, bO, d7, ck int32
	var d8, d9, ea, gE, cl, cm, P, gF, gG, aI, gH, gI, aJ, gJ, gK, eb int32
	var ec, gL, gM, cn, co, Q, gN, gO, aK, gP, gQ, aL, gR, gS, ed, ee int32
	var gT, gU, bP, cp, ef, cq, eg, eh, ei, gV, cr, ej, cs, ct, R, gW int32
	var gX, aM, gY, gZ, aN, g0, g1, ek, el, g2, g3, cu, cv, bQ, bR, em int32
	var cw, cx, S, g4, g5, aO, g6, g7, aP, g8, g9, en, eo, ha, hb, ep int32
	var hc, cy, cz, T, hd, he, aQ, hf, hg, aR, hh, hi, eq, er, hj, hk int32
	var cA, cB, U, hl, hm, aS, hn, ho, aT, hp, hq, es, et, hr, hs, cC int32
	var eu, ev, ht, hu, cD, cE, V, hv, hw, aU, hx, hy, aV, hz, hA, ew int32
	var ex, hB, hC, cF, cG, W, hD, hE, aW, hF, hG, aX, hH, hI, ey, ez int32
	var hJ, hK, cH, eA, cI, cJ, X, hL, hM, aY, hN, hO, aZ, hP, hQ, eB int32
	var eC, hR, hS, cK, cL, Y, hT, hU, a0, hV, hW, a1, hX, hY, eD, eE int32
	var hZ, h0, cM, cN, Z, h1, h2, a2, h3, h4, a3, h5, h6, eF, eG, h7 int32
	var h8, bS, eH, cO, eI, eJ, cP, cQ, aa, h9, ia, a4, ib, ic, a5, id int32
	var ie, eK, eL, ig, ih, cR, cS, ab, ii, ij, a6, ik, il, a7, im, in int32
	var eM, eN, io, ip, cT, cU, ac, iq, ir, a8, is, it, a9, iu, iv, eO int32
	var eP, iw, ix, ba, eQ, cV, eR, eS, cW, cX, ad, iy, iz, bb, iA, iB int32
	var bc, iC, iD, eT, eU, iE, iF, cY, cZ, ae, iG, iH, bd, iI, iJ, be int32
	var iK, iL, eV, eW, iM, iN, c0, eX, c1, c2, af, iO, iP, bf, iQ, iR int32
	var bg, iS, iT, eY, eZ, iU, iV, c3, c4, ag, iW, iX, bh, iY, iZ, bi int32
	var i0, i1, e0, e1, i2, i3, c5, e2, e3, i4, c6, c7, ah, i5, i6, bj int32
	var i7, i8, bk, i9, ja, e4, e5, jb, jc, F, jd, je, bl, jf, jg, ai int32
	var jh, ji, e6, e7, jj, jk, aj, x, ak, e8, jl, bT, bU, G, jm, jn int32
	var bm, jo, jp, al, jq, jr, e9, js, jt, c8, fa, fb, ju, c9, da, am int32
	var jv, jw, bn, jx, jy, bo, jz, jA, fc, fd, jB, jC, db, dc, an, jD int32
	var jE, bp, jF, jG, bq, jH, jI, fe, ff, jJ, jK, dd, ao, jL, jM, br int32
	var jN, jO, bs, jP, jQ, fg, fh, jR, jS, bV, jT, jU, bt, jV, jW, ap int32
	var jX, jY, fi, fj, jZ, j0, bu, j1, s, t, u, v, e, f, g, h int32
	var E, aq, ar, as, at, au, fk, o, p, q, r, de, df, dg, dh, bW int32
	var fl, j2, fm int32
	bv = 0
	fn = m.G0
	C = fn - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bv
	di = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(di-3) <= 4294967293 {
		goto ay
	}
	bX = l0 + 48
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fp == 6 {
		goto az
	}
	dk = 1
	m.StepsLeft = c - 1
	fr = Fn2829(m, bX, C+12, dk)
	a = m.M
	c = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr != 0 {
		goto l
	}
	dn = bX
	do = dk
	dp = 4
aA:
	dq = 9
	dr = dp
	ds = dn
	dt = do
aB:
	m.StepsLeft = c - 1
	Fn2807(m, dq, dt, 0, dr, ds)
	a = m.M
	c = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
m:
	m.G0 = C + 16
	m.StepsLeft = c
	return
n:
	if av < 0 {
		goto aC
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if av != 0 {
		goto aD
	}
	l = fz
aE:
	du = l + 1
	m.StepsLeft = c - 1
	j = Fn4609(m, du&-8+24)
	a = m.M
	c = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = du
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dv
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	w = dv
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bw = w + bZ
	aw = int32(*(*int8)(unsafe.Add(a, uint32(bw+16))))
	if uint32(aw|32-123) <= 4294967269 {
		goto aG
	}
	if uint32(aw-97) < 26 {
		goto aH
	}
	b1 = aw
aI:
	switch base.I32_extend8_s(b1) - 65 {
	case 0:
		goto aJ
	default:
	case 4, 8, 14, 20:
		goto aK
	case 6, 10, 15:
		goto aL
	case 22:
		goto aM
	case 23:
		goto aN
	}
	y = w
	z = j
	A = l
	B = 0
e:
	D = y
	b = z
	d = A
	i = B
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = D + (bZ + 16)
	ax = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	dS = 0
	if base.B2i32(ax == dS)|base.B2i32(uint32(av-1) < uint32(i)) == dS {
		goto aP
	}
	if d != i {
		goto aQ
	}
	bV = d + 1
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jT&64 != 0 {
		goto o
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)))
	if jU != 1 {
		goto o
	}
	m.StepsLeft = c - 1
	bt = Fn4611(m, b, bV&-8+24)
	a = m.M
	c = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = bV
	jW = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = jW & -513
	bu = bt
h:
	j1 = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+i)+16)) = uint8(j1)
	bW = bu
	fl = i
aR:
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = fl
	*(*int32)(unsafe.Add(a, uint32(l1))) = bW
	j2 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if j2&64 != 0 {
		goto aS
	}
	fm = 262
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fm
	goto m
p:
	fx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	av = fx
	goto n
ay:
	dj = 1
	m.StepsLeft = c - 1
	Fn2806(m, dj, 2)
	a = m.M
	c = m.StepsLeft
	fo = m.ExcPending
	if fo == 0 {
		dq = dj
		dr = bv
		ds = bv
		dt = bv
		goto aB
	}
a:
	m.StepsLeft = c
	return
l:
	if di == 1 {
		goto p
	}
	bY = l0 - -64
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ft == 4 {
		goto aU
	}
	dm = 2
	m.StepsLeft = c - 1
	fu = Fn2822(m, bY, C+8, dm)
	a = m.M
	c = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu != 0 {
		goto p
	}
	dn = bY
	do = dm
	dp = 0
	goto aA
az:
	fq = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fq
	goto l
aU:
	dl = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dl
	av = dl
	goto n
aC:
	m.StepsLeft = c - 1
	Fn2810(m, 2, 8555421, 0)
	a = m.M
	c = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto m
aD:
	l = av
	goto aE
aG:
	if aw != 0 {
		goto aV
	}
	if l != 0 {
		goto aW
	}
	m.StepsLeft = c - 1
	bx = Fn4611(m, j, 24)
	a = m.M
	c = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4294967296
	fC = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = fC & -513
	b0 = bx
aX:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(b0)+16)) = uint8(dw)
	bW = b0
	fl = dw
	goto aR
aV:
	w = w + 1
	goto aF
aW:
	b0 = j
	goto aX
q:
	y = w + 1
	z = dP
	A = dQ
	B = dR
	goto e
aK:
	if l == 0 {
		goto aY
	}
	bL = j
	dN = l
aZ:
	dO = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dO
	*(*uint8)(unsafe.Add(a, uint32(bL)+16)) = uint8(b1)
	dP = bL
	dQ = dN
	dR = dO
	goto q
aN:
	if l == 0 {
		goto a0
	}
	bJ = j
	dL = l
a1:
	dM = 1
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = dM
	fV = 83
	*(*uint8)(unsafe.Add(a, uint32(bJ)+16)) = uint8(fV)
	dP = bJ
	dQ = dL
	dR = dM
	goto q
aM:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+17))))
	if uint32(b5-97) < 26 {
		goto a2
	}
	b6 = b5
a3:
	dE = b6 & 255
	if dE != 72 {
		goto a4
	}
a5:
	if l == 0 {
		goto a6
	}
	bH = j
	dJ = l
a7:
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = dK
	fS = 87
	*(*uint8)(unsafe.Add(a, uint32(bH)+16)) = uint8(fS)
	y = w + 2
	z = bH
	A = dJ
	B = dK
	goto e
aL:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+17))))
	if uint32(b4-97) < 26 {
		goto a8
	}
	dB = b4
a9:
	if dB != 78 {
		y = w
		z = j
		A = l
		B = 0
		goto e
	}
	if l == 0 {
		goto ba
	}
	bD = j
	dC = l
bb:
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dD
	fL = 78
	*(*uint8)(unsafe.Add(a, uint32(bD)+16)) = uint8(fL)
	y = w + 2
	z = bD
	A = dC
	B = dD
	goto e
aJ:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+17))))
	if uint32(b2-97) < 26 {
		goto bc
	}
	dx = b2
bd:
	if dx == 69 {
		goto be
	}
	if l == 0 {
		goto bf
	}
	bB = j
	dA = l
bg:
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = b3
	fI = 65
	*(*uint8)(unsafe.Add(a, uint32(bB)+16)) = uint8(fI)
	y = w + b3
	z = bB
	A = dA
	B = b3
	goto e
aH:
	b1 = aw & 95
	goto aI
bc:
	dx = b2 & 95
	goto bd
be:
	if l == 0 {
		goto bh
	}
	bz = j
	dy = l
bi:
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dz
	fF = 69
	*(*uint8)(unsafe.Add(a, uint32(bz)+16)) = uint8(fF)
	y = w + 2
	z = bz
	A = dy
	B = dz
	goto e
bh:
	m.StepsLeft = c - 1
	by = Fn4611(m, j, 24)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 8589934592
	fE = *(*int32)(unsafe.Add(a, uint32(by)+4))
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = fE & -513
	bz = by
	dy = 2
	goto bi
bf:
	m.StepsLeft = c - 1
	bA = Fn4611(m, j, 24)
	a = m.M
	c = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 8589934592
	fH = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = fH & -513
	bB = bA
	dA = 2
	goto bg
a8:
	dB = b4 & 95
	goto a9
ba:
	m.StepsLeft = c - 1
	bC = Fn4611(m, j, 24)
	a = m.M
	c = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 8589934592
	fK = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = fK & -513
	bD = bC
	dC = 2
	goto bb
a2:
	b6 = b5 & 95
	goto a3
a4:
	if dE == 82 {
		goto bj
	}
	dH = 0
	dI = base.I32_extend8_s(b6)
	if 25 < uint32(dI|32-97) {
		y = w
		z = j
		A = l
		B = dH
		goto e
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[45]))))
	if fP&1 == 0 {
		y = w
		z = j
		A = l
		B = dH
		goto e
	}
	goto a5
bj:
	if l == 0 {
		goto bk
	}
	bF = j
	dF = l
bl:
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = dG
	fO = 82
	*(*uint8)(unsafe.Add(a, uint32(bF)+16)) = uint8(fO)
	y = w + 2
	z = bF
	A = dF
	B = dG
	goto e
bk:
	m.StepsLeft = c - 1
	bE = Fn4611(m, j, 24)
	a = m.M
	c = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 8589934592
	fN = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = fN & -513
	bF = bE
	dF = 2
	goto bl
a6:
	m.StepsLeft = c - 1
	bG = Fn4611(m, j, 24)
	a = m.M
	c = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 8589934592
	fR = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = fR & -513
	bH = bG
	dJ = 2
	goto a7
a0:
	m.StepsLeft = c - 1
	bI = Fn4611(m, j, 24)
	a = m.M
	c = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 8589934592
	fU = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fU & -513
	bJ = bI
	dL = 2
	goto a1
aY:
	m.StepsLeft = c - 1
	bK = Fn4611(m, j, 24)
	a = m.M
	c = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 8589934592
	fX = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = fX & -513
	bL = bK
	dN = 2
	goto aZ
i:
	D = de + 1
	b = df
	d = dg
	i = dh
	goto aO
c:
	de = D + r
	df = o
	dg = p
	dh = q
	goto i
f:
	fk = i + at
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = fk
	*(*uint8)(unsafe.Add(a, uint32(E+ar)+16)) = uint8(as)
	o = E
	p = aq
	q = fk
	r = au
	goto c
b:
	E = e
	aq = f
	ar = i
	as = g
	at = h
	au = k
	goto f
r:
	e = az
	f = J
	g = b9
	h = ca
	goto b
s:
	e = aB
	f = K
	g = cc
	h = cd
	goto b
t:
	e = aD
	f = L
	g = ce
	h = cf
	goto b
d:
	E = s
	aq = t
	ar = i
	as = u
	at = v
	au = 1
	goto f
u:
	s = aF
	t = N
	u = cg
	v = ch
	goto d
v:
	e = aH
	f = O
	g = ci
	h = cj
	goto b
w:
	s = aJ
	t = P
	u = cl
	v = cm
	goto d
x:
	e = aL
	f = Q
	g = cn
	h = co
	goto b
y:
	s = aN
	t = R
	u = cs
	v = ct
	goto d
z:
	e = aP
	f = S
	g = cw
	h = cx
	goto b
A:
	e = aR
	f = T
	g = cy
	h = cz
	goto b
B:
	e = aT
	f = U
	g = cA
	h = cB
	goto b
C:
	e = aV
	f = V
	g = cD
	h = cE
	goto b
D:
	e = aX
	f = W
	g = cF
	h = cG
	goto b
E:
	e = aZ
	f = X
	g = cI
	h = cJ
	goto b
F:
	e = a1
	f = Y
	g = cK
	h = cL
	goto b
G:
	e = a3
	f = Z
	g = cM
	h = cN
	goto b
H:
	e = a5
	f = aa
	g = cP
	h = cQ
	goto b
I:
	s = a7
	t = ab
	u = cR
	v = cS
	goto d
J:
	e = a9
	f = ac
	g = cT
	h = cU
	goto b
K:
	e = bc
	f = ad
	g = cW
	h = cX
	goto b
L:
	s = be
	t = ae
	u = cY
	v = cZ
	goto d
M:
	e = bg
	f = af
	g = c1
	h = c2
	goto b
N:
	e = bi
	f = ag
	g = c3
	h = c4
	goto b
O:
	e = bk
	f = ah
	g = c6
	h = c7
	goto b
P:
	e = bo
	f = am
	g = c9
	h = da
	goto b
Q:
	e = bq
	f = an
	g = db
	h = dc
	goto b
aP:
	if 25 < uint32(ax|32-97) {
		de = D
		df = b
		dg = d
		dh = i
		goto i
	}
	if uint32(ax-97) < 26 {
		goto bm
	}
	H = ax
bn:
	if D <= 0 {
		goto bo
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	if uint32(b7-97) < 26 {
		goto bp
	}
	dT = b7
bq:
	I = dT
br:
	b8 = base.I32_extend8_s(I)
	dU = base.I32_extend8_s(H)
	if base.B2i32(H<<24 != 1124073472)&base.B2i32(b8 == dU) != 0 {
		de = D
		df = b
		dg = d
		dh = i
		goto i
	}
	k = 0
	switch dU - 66 {
	case 0:
		goto bs
	case 1:
		goto bt
	case 2:
		goto bu
	default:
		o = b
		p = d
		q = i
		r = k
		goto c
	case 4, 8, 10, 11, 12, 16:
		goto bv
	case 5:
		goto bw
	case 6:
		goto bx
	case 9:
		goto by
	case 14:
		goto bz
	case 15:
		goto bA
	case 17:
		goto bB
	case 18:
		goto bC
	case 20:
		goto bD
	case 21:
		goto bE
	case 22:
		goto bF
	case 23:
		goto bG
	case 24:
		goto bH
	}
bm:
	H = ax & 95
	goto bn
bo:
	I = 0
	goto br
bp:
	dT = b7 & 95
	goto bq
bv:
	dd = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = H
		h = dd
		goto b
	}
	ao = d + 2
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jL&64 != 0 {
		goto R
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)))
	if jM != 1 {
		goto R
	}
	m.StepsLeft = c - 1
	br = Fn4611(m, b, ao&-8+24)
	a = m.M
	c = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ao
	jO = *(*int32)(unsafe.Add(a, uint32(br)+4))
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = jO & -513
	e = br
	f = ao
	g = H
	h = dd
	goto b
bH:
	db = 83
	dc = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = db
		h = dc
		goto b
	}
	an = d + 2
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jD&64 != 0 {
		goto S
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)))
	if jE != 1 {
		goto S
	}
	m.StepsLeft = c - 1
	bp = Fn4611(m, b, an&-8+24)
	a = m.M
	c = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = an
	jG = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = jG & -513
	e = bp
	f = an
	g = db
	h = dc
	goto b
bG:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if uint32(c8-97) < 26 {
		goto bI
	}
	fa = c8
bJ:
	fb = base.I32_extend8_s(fa)
	if 25 < uint32(fb|32-97) {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[45]))))
	if ju&1 == 0 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	c9 = 89
	da = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = c9
		h = da
		goto b
	}
	am = d + 2
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jv&64 != 0 {
		goto T
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)))
	if jw != 1 {
		goto T
	}
	m.StepsLeft = c - 1
	bn = Fn4611(m, b, am&-8+24)
	a = m.M
	c = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = am
	jy = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = jy & -513
	e = bn
	f = am
	g = c9
	h = da
	goto b
bF:
	if uint32(i) < uint32(d) {
		goto bK
	}
	F = d + 2
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jd&64 != 0 {
		goto U
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)))
	if je != 1 {
		goto U
	}
	m.StepsLeft = c - 1
	bl = Fn4611(m, b, F&-8+24)
	a = m.M
	c = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = F
	jg = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = jg & -513
	aj = F
	x = bl
j:
	ak = i + 1
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak
	e8 = x + 16
	jl = 75
	*(*uint8)(unsafe.Add(a, uint32(e8+i))) = uint8(jl)
	bT = 83
	bU = 2
	if uint32(ak) < uint32(aj) {
		goto bL
	}
	G = aj + 2
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if jm&64 != 0 {
		goto V
	}
	jn = *(*int32)(unsafe.Add(a, uint32(x)))
	if jn != 1 {
		goto V
	}
	m.StepsLeft = c - 1
	bm = Fn4611(m, x, G&-8+24)
	a = m.M
	c = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = G
	jp = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = jp & -513
	E = bm
	aq = G
	ar = ak
	as = bT
	at = bU
	au = k
	goto f
bE:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if uint32(c5-97) < 26 {
		goto bM
	}
	e2 = c5
bN:
	e3 = base.I32_extend8_s(e2)
	if 25 < uint32(e3|32-97) {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[45]))))
	if i4&1 == 0 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	c6 = 87
	c7 = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = c6
		h = c7
		goto b
	}
	ah = d + 2
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i5&64 != 0 {
		goto W
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if i6 != 1 {
		goto W
	}
	m.StepsLeft = c - 1
	bj = Fn4611(m, b, ah&-8+24)
	a = m.M
	c = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ah
	i8 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = i8 & -513
	e = bj
	f = ah
	g = c6
	h = c7
	goto b
bD:
	c3 = 70
	c4 = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = c3
		h = c4
		goto b
	}
	ag = d + 2
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iW&64 != 0 {
		goto X
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)))
	if iX != 1 {
		goto X
	}
	m.StepsLeft = c - 1
	bh = Fn4611(m, b, ag&-8+24)
	a = m.M
	c = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ag
	iZ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = iZ & -513
	e = bh
	f = ag
	g = c3
	h = c4
	goto b
bC:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if uint32(ba-97) < 26 {
		goto bO
	}
	eQ = ba
bP:
	switch eQ&255 - 67 {
	case 0:
		goto bQ
	default:
	case 5:
		goto bR
	case 6:
		goto bS
	}
g:
	c1 = 84
	c2 = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = c1
		h = c2
		goto b
	}
	af = d + 2
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iO&64 != 0 {
		goto Y
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)))
	if iP != 1 {
		goto Y
	}
	m.StepsLeft = c - 1
	bf = Fn4611(m, b, af&-8+24)
	a = m.M
	c = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = af
	iR = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = iR & -513
	e = bf
	f = af
	g = c1
	h = c2
	goto b
bB:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if uint32(bS-97) < 26 {
		goto bT
	}
	eH = bS
bU:
	switch eH&255 - 72 {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
Z:
	cT = 83
	cU = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cT
		h = cU
		goto b
	}
	ac = d + 2
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iq&64 != 0 {
		goto aa
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	if ir != 1 {
		goto aa
	}
	m.StepsLeft = c - 1
	a8 = Fn4611(m, b, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ac
	it = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = it & -513
	e = a8
	f = ac
	g = cT
	h = cU
	goto b
bA:
	cM = 75
	cN = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cM
		h = cN
		goto b
	}
	Z = d + 2
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h1&64 != 0 {
		goto ab
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if h2 != 1 {
		goto ab
	}
	m.StepsLeft = c - 1
	a2 = Fn4611(m, b, Z&-8+24)
	a = m.M
	c = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = Z
	h4 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = h4 & -513
	e = a2
	f = Z
	g = cM
	h = cN
	goto b
bz:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if uint32(cH-97) < 26 {
		goto bX
	}
	eA = cH
bY:
	if eA == 72 {
		goto bZ
	}
	cK = 80
	cL = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cK
		h = cL
		goto b
	}
	Y = d + 2
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hT&64 != 0 {
		goto ac
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)))
	if hU != 1 {
		goto ac
	}
	m.StepsLeft = c - 1
	a0 = Fn4611(m, b, Y&-8+24)
	a = m.M
	c = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = Y
	hW = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = hW & -513
	e = a0
	f = Y
	g = cK
	h = cL
	goto b
by:
	if I&255 == 67 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	cF = 75
	cG = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cF
		h = cG
		goto b
	}
	W = d + 2
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hD&64 != 0 {
		goto ad
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)))
	if hE != 1 {
		goto ad
	}
	m.StepsLeft = c - 1
	aW = Fn4611(m, b, W&-8+24)
	a = m.M
	c = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = W
	hG = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = hG & -513
	e = aW
	f = W
	g = cF
	h = cG
	goto b
bx:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if uint32(cC-97) < 26 {
		goto b0
	}
	eu = cC
b1:
	ev = base.I32_extend8_s(eu)
	if 25 < uint32(ev|32-97) {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[45]))))
	if ht&1 == 0 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	if uint32(b8|32-97) <= 25 {
		goto b2
	}
b3:
	cD = 72
	cE = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cD
		h = cE
		goto b
	}
	V = d + 2
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hv&64 != 0 {
		goto ae
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)))
	if hw != 1 {
		goto ae
	}
	m.StepsLeft = c - 1
	aU = Fn4611(m, b, V&-8+24)
	a = m.M
	c = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = V
	hy = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = hy & -513
	e = aU
	f = V
	g = cD
	h = cE
	goto b
bw:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if uint32(bP-97) < 26 {
		goto b4
	}
	cp = bP
b5:
	ef = cp & 255
	if ef != 78 {
		goto b6
	}
	if bP == 0 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if uint32(cu-97) < 26 {
		goto b7
	}
	cv = cu
b8:
	if 25 < uint32(base.I32_extend8_s(cv)|32-97) {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	if cv<<24 == 1157627904 {
		goto b9
	}
ca:
	cw = 75
	cx = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cw
		h = cx
		goto b
	}
	S = d + 2
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g4&64 != 0 {
		goto af
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g5 != 1 {
		goto af
	}
	m.StepsLeft = c - 1
	aO = Fn4611(m, b, S&-8+24)
	a = m.M
	c = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = S
	g7 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = g7 & -513
	e = aO
	f = S
	g = cw
	h = cx
	goto b
bu:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if uint32(bO-97) < 26 {
		goto cb
	}
	d7 = bO
cc:
	if d7 != 71 {
		goto k
	}
	if bO != 0 {
		goto cd
	}
	d9 = 0
ce:
	ea = base.I32_extend8_s(d9)
	if 25 < uint32(ea|32-97) {
		goto k
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[45]))))
	if gE&8 == 0 {
		goto k
	}
	cl = 74
	cm = 1
	if uint32(i) < uint32(d) {
		s = b
		t = d
		u = cl
		v = cm
		goto d
	}
	P = d + 2
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gF&64 != 0 {
		goto ag
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)))
	if gG != 1 {
		goto ag
	}
	m.StepsLeft = c - 1
	aI = Fn4611(m, b, P&-8+24)
	a = m.M
	c = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = P
	gI = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = gI & -513
	s = aI
	t = P
	u = cl
	v = cm
	goto d
bt:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if uint32(bM-97) < 26 {
		goto cf
	}
	bN = bM
cg:
	dX = base.I32_extend8_s(bN)
	if 25 < uint32(dX|32-97) {
		goto ah
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[45]))))
	if f6&8 == 0 {
		goto ah
	}
	if base.B2i32(bM == 0)|base.B2i32(bN&127 != 73) != 0 {
		goto ai
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if uint32(cb-97) < 26 {
		goto ch
	}
	dY = cb
ci:
	if dY != 65 {
		goto ai
	}
	cc = 88
	cd = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cc
		h = cd
		goto b
	}
	K = d + 2
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if f7&64 != 0 {
		goto aj
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if f8 != 1 {
		goto aj
	}
	m.StepsLeft = c - 1
	aA = Fn4611(m, b, K&-8+24)
	a = m.M
	c = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = K
	ga = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ga & -513
	e = aA
	f = K
	g = cc
	h = cd
	goto b
bs:
	if I&255 == 77 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	b9 = 66
	ca = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = b9
		h = ca
		goto b
	}
	J = d + 2
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if fY&64 != 0 {
		goto ak
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if fZ != 1 {
		goto ak
	}
	m.StepsLeft = c - 1
	ay = Fn4611(m, b, J&-8+24)
	a = m.M
	c = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = J
	f1 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f1 & -513
	e = ay
	f = J
	g = b9
	h = ca
	goto b
ak:
	m.StepsLeft = c - 1
	az = Fn4609(m, J&-8+24)
	a = m.M
	c = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(az))) = 94489280513
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dV = f3 + 1
	if dV != 0 {
		goto cj
	}
ck:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if f4&64 != 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5 - 1
	goto r
cj:
	dW = 16
	base.MemoryCopy(m, az+dW, b+dW, dV)
	goto ck
ah:
	if bN&255 == 72 {
		goto cl
	}
	ci = 75
	cj = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = ci
		h = cj
		goto b
	}
	O = d + 2
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gw&64 != 0 {
		goto al
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)))
	if gx != 1 {
		goto al
	}
	m.StepsLeft = c - 1
	aG = Fn4611(m, b, O&-8+24)
	a = m.M
	c = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = O
	gz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = gz & -513
	e = aG
	f = O
	g = ci
	h = cj
	goto b
cf:
	bN = bM & 95
	goto cg
ai:
	if I&255 == 83 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	ce = 83
	cf = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = ce
		h = cf
		goto b
	}
	L = d + 2
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gf&64 != 0 {
		goto am
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)))
	if gg != 1 {
		goto am
	}
	m.StepsLeft = c - 1
	aC = Fn4611(m, b, L&-8+24)
	a = m.M
	c = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = L
	gi = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = gi & -513
	e = aC
	f = L
	g = ce
	h = cf
	goto b
ch:
	dY = cb & 95
	goto ci
aj:
	m.StepsLeft = c - 1
	aB = Fn4609(m, K&-8+24)
	a = m.M
	c = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aB))) = 94489280513
	gc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dZ = gc + 1
	if dZ != 0 {
		goto cm
	}
cn:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gd&64 != 0 {
		goto s
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge - 1
	goto s
cm:
	d0 = 16
	base.MemoryCopy(m, aB+d0, b+d0, dZ)
	goto cn
am:
	m.StepsLeft = c - 1
	aD = Fn4609(m, L&-8+24)
	a = m.M
	c = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aD))) = 94489280513
	gk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d1 = gk + 1
	if d1 != 0 {
		goto co
	}
cp:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gl&64 != 0 {
		goto t
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm - 1
	goto t
co:
	d2 = 16
	base.MemoryCopy(m, aD+d2, b+d2, d1)
	goto cp
cl:
	cg = 88
	ch = 1
	if uint32(i) < uint32(d) {
		s = b
		t = d
		u = cg
		v = ch
		goto d
	}
	N = d + 2
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gn&64 != 0 {
		goto an
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)))
	if gp != 1 {
		goto an
	}
	m.StepsLeft = c - 1
	aE = Fn4611(m, b, N&-8+24)
	a = m.M
	c = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = N
	gr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = gr & -513
	s = aE
	t = N
	u = cg
	v = ch
	goto d
an:
	m.StepsLeft = c - 1
	aF = Fn4609(m, N&-8+24)
	a = m.M
	c = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = 94489280513
	gt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d3 = gt + 1
	if d3 != 0 {
		goto cq
	}
cr:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gu&64 != 0 {
		goto u
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gv - 1
	goto u
cq:
	d4 = 16
	base.MemoryCopy(m, aF+d4, b+d4, d3)
	goto cr
al:
	m.StepsLeft = c - 1
	aH = Fn4609(m, O&-8+24)
	a = m.M
	c = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH))) = 94489280513
	gB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d5 = gB + 1
	if d5 != 0 {
		goto cs
	}
ct:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gC&64 != 0 {
		goto v
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gD - 1
	goto v
cs:
	d6 = 16
	base.MemoryCopy(m, aH+d6, b+d6, d5)
	goto ct
k:
	cn = 84
	co = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cn
		h = co
		goto b
	}
	Q = d + 2
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gN&64 != 0 {
		goto ao
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)))
	if gO != 1 {
		goto ao
	}
	m.StepsLeft = c - 1
	aK = Fn4611(m, b, Q&-8+24)
	a = m.M
	c = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = Q
	gQ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = gQ & -513
	e = aK
	f = Q
	g = cn
	h = co
	goto b
cb:
	d7 = bO & 95
	goto cc
cd:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if uint32(ck-97) < 26 {
		goto cu
	}
	d8 = ck
cv:
	d9 = d8
	goto ce
cu:
	d8 = ck & 95
	goto cv
ag:
	m.StepsLeft = c - 1
	aJ = Fn4609(m, P&-8+24)
	a = m.M
	c = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 94489280513
	gK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eb = gK + 1
	if eb != 0 {
		goto cw
	}
cx:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gL&64 != 0 {
		goto w
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gM - 1
	goto w
cw:
	ec = 16
	base.MemoryCopy(m, aJ+ec, b+ec, eb)
	goto cx
ao:
	m.StepsLeft = c - 1
	aL = Fn4609(m, Q&-8+24)
	a = m.M
	c = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aL))) = 94489280513
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ed = gS + 1
	if ed != 0 {
		goto cy
	}
cz:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gT&64 != 0 {
		goto x
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gU - 1
	goto x
cy:
	ee = 16
	base.MemoryCopy(m, aL+ee, b+ee, ed)
	goto cz
cA:
	ep = base.I32_extend8_s(cp)
	if base.B2i32(I&255 == 71)|base.B2i32(25 < uint32(ep|32-97)) != 0 {
		goto ap
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[45]))))
	if hc&8 == 0 {
		goto ap
	}
	cy = 74
	cz = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cy
		h = cz
		goto b
	}
	T = d + 2
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hd&64 != 0 {
		goto aq
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)))
	if he != 1 {
		goto aq
	}
	m.StepsLeft = c - 1
	aQ = Fn4611(m, b, T&-8+24)
	a = m.M
	c = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = T
	hg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = hg & -513
	e = aQ
	f = T
	g = cy
	h = cz
	goto b
b4:
	cp = bP & 95
	goto b5
b6:
	if ef != 72 {
		goto cA
	}
	if 3 <= D {
		goto cB
	}
	eh = 0
cC:
	ei = base.I32_extend8_s(eh)
	if uint32(ei|32-97) <= 25 {
		goto cD
	}
cE:
	if 4 <= D {
		goto cF
	}
cG:
	cs = 70
	ct = 1
	if uint32(i) < uint32(d) {
		s = b
		t = d
		u = cs
		v = ct
		goto d
	}
	R = d + 2
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gW&64 != 0 {
		goto ar
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)))
	if gX != 1 {
		goto ar
	}
	m.StepsLeft = c - 1
	aM = Fn4611(m, b, R&-8+24)
	a = m.M
	c = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = R
	gZ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = gZ & -513
	s = aM
	t = R
	u = cs
	v = ct
	goto d
cB:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(n-3))))
	if uint32(cq-97) < 26 {
		goto cH
	}
	eg = cq
cI:
	eh = eg
	goto cC
cH:
	eg = cq & 95
	goto cI
cD:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[45]))))
	if gV&16 != 0 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	goto cE
cF:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	if uint32(cr-97) < 26 {
		goto cJ
	}
	ej = cr
cK:
	if ej == 72 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	goto cG
cJ:
	ej = cr & 95
	goto cK
ar:
	m.StepsLeft = c - 1
	aN = Fn4609(m, R&-8+24)
	a = m.M
	c = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN))) = 94489280513
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ek = g1 + 1
	if ek != 0 {
		goto cL
	}
cM:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g2&64 != 0 {
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g3 - 1
	goto y
cL:
	el = 16
	base.MemoryCopy(m, aN+el, b+el, ek)
	goto cM
b7:
	cv = cu & 95
	goto b8
b9:
	bQ = 0
cN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(n+bQ))))
	if bR != 0 {
		goto cO
	}
cP:
	if uint32(bR-97) < 26 {
		goto cQ
	}
	em = bR
cR:
	if em == 68 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	goto ca
cO:
	if uint32(bQ) < 3 {
		bQ = bQ + 1
		goto cN
	}
	goto cP
cQ:
	em = bR & 95
	goto cR
af:
	m.StepsLeft = c - 1
	aP = Fn4609(m, S&-8+24)
	a = m.M
	c = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aP))) = 94489280513
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	en = g9 + 1
	if en != 0 {
		goto cS
	}
cT:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ha&64 != 0 {
		goto z
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hb - 1
	goto z
cS:
	eo = 16
	base.MemoryCopy(m, aP+eo, b+eo, en)
	goto cT
ap:
	cA = 75
	cB = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cA
		h = cB
		goto b
	}
	U = d + 2
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hl&64 != 0 {
		goto as
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)))
	if hm != 1 {
		goto as
	}
	m.StepsLeft = c - 1
	aS = Fn4611(m, b, U&-8+24)
	a = m.M
	c = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = U
	ho = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ho & -513
	e = aS
	f = U
	g = cA
	h = cB
	goto b
aq:
	m.StepsLeft = c - 1
	aR = Fn4609(m, T&-8+24)
	a = m.M
	c = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = 94489280513
	hi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eq = hi + 1
	if eq != 0 {
		goto cU
	}
cV:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hj&64 != 0 {
		goto A
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hk - 1
	goto A
cU:
	er = 16
	base.MemoryCopy(m, aR+er, b+er, eq)
	goto cV
as:
	m.StepsLeft = c - 1
	aT = Fn4609(m, U&-8+24)
	a = m.M
	c = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = 94489280513
	hq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	es = hq + 1
	if es != 0 {
		goto cW
	}
cX:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hr&64 != 0 {
		goto B
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hs - 1
	goto B
cW:
	et = 16
	base.MemoryCopy(m, aT+et, b+et, es)
	goto cX
b0:
	eu = cC & 95
	goto b1
b2:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[45]))))
	if hu&4 != 0 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	goto b3
ae:
	m.StepsLeft = c - 1
	aV = Fn4609(m, V&-8+24)
	a = m.M
	c = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aV))) = 94489280513
	hA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ew = hA + 1
	if ew != 0 {
		goto cY
	}
cZ:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hB&64 != 0 {
		goto C
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hC - 1
	goto C
cY:
	ex = 16
	base.MemoryCopy(m, aV+ex, b+ex, ew)
	goto cZ
ad:
	m.StepsLeft = c - 1
	aX = Fn4609(m, W&-8+24)
	a = m.M
	c = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aX))) = 94489280513
	hI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ey = hI + 1
	if ey != 0 {
		goto c0
	}
c1:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hJ&64 != 0 {
		goto D
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hK - 1
	goto D
c0:
	ez = 16
	base.MemoryCopy(m, aX+ez, b+ez, ey)
	goto c1
bX:
	eA = cH & 95
	goto bY
bZ:
	cI = 70
	cJ = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cI
		h = cJ
		goto b
	}
	X = d + 2
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hL&64 != 0 {
		goto at
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)))
	if hM != 1 {
		goto at
	}
	m.StepsLeft = c - 1
	aY = Fn4611(m, b, X&-8+24)
	a = m.M
	c = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = X
	hO = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = hO & -513
	e = aY
	f = X
	g = cI
	h = cJ
	goto b
at:
	m.StepsLeft = c - 1
	aZ = Fn4609(m, X&-8+24)
	a = m.M
	c = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 94489280513
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eB = hQ + 1
	if eB != 0 {
		goto c2
	}
c3:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hR&64 != 0 {
		goto E
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hS - 1
	goto E
c2:
	eC = 16
	base.MemoryCopy(m, aZ+eC, b+eC, eB)
	goto c3
ac:
	m.StepsLeft = c - 1
	a1 = Fn4609(m, Y&-8+24)
	a = m.M
	c = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a1))) = 94489280513
	hY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eD = hY + 1
	if eD != 0 {
		goto c4
	}
c5:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hZ&64 != 0 {
		goto F
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h0 - 1
	goto F
c4:
	eE = 16
	base.MemoryCopy(m, a1+eE, b+eE, eD)
	goto c5
ab:
	m.StepsLeft = c - 1
	a3 = Fn4609(m, Z&-8+24)
	a = m.M
	c = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = 94489280513
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eF = h6 + 1
	if eF != 0 {
		goto c6
	}
c7:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h7&64 != 0 {
		goto G
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h8 - 1
	goto G
c6:
	eG = 16
	base.MemoryCopy(m, a3+eG, b+eG, eF)
	goto c7
bV:
	cR = 88
	cS = 1
	if uint32(i) < uint32(d) {
		s = b
		t = d
		u = cR
		v = cS
		goto d
	}
	ab = d + 2
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ii&64 != 0 {
		goto au
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)))
	if ij != 1 {
		goto au
	}
	m.StepsLeft = c - 1
	a6 = Fn4611(m, b, ab&-8+24)
	a = m.M
	c = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ab
	il = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = il & -513
	s = a6
	t = ab
	u = cR
	v = cS
	goto d
bW:
	if bS == 0 {
		goto Z
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if uint32(cO-97) < 26 {
		goto c8
	}
	eI = cO
c9:
	eJ = eI & 255
	if base.B2i32(eJ != 79)&base.B2i32(eJ != 65) != 0 {
		goto Z
	}
	cP = 88
	cQ = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cP
		h = cQ
		goto b
	}
	aa = d + 2
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h9&64 != 0 {
		goto av
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	if ia != 1 {
		goto av
	}
	m.StepsLeft = c - 1
	a4 = Fn4611(m, b, aa&-8+24)
	a = m.M
	c = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aa
	ic = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ic & -513
	e = a4
	f = aa
	g = cP
	h = cQ
	goto b
bT:
	eH = bS & 95
	goto bU
c8:
	eI = cO & 95
	goto c9
av:
	m.StepsLeft = c - 1
	a5 = Fn4609(m, aa&-8+24)
	a = m.M
	c = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a5))) = 94489280513
	ie = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eK = ie + 1
	if eK != 0 {
		goto da
	}
db:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ig&64 != 0 {
		goto H
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ih - 1
	goto H
da:
	eL = 16
	base.MemoryCopy(m, a5+eL, b+eL, eK)
	goto db
au:
	m.StepsLeft = c - 1
	a7 = Fn4609(m, ab&-8+24)
	a = m.M
	c = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a7))) = 94489280513
	in = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eM = in + 1
	if eM != 0 {
		goto dc
	}
dd:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if io&64 != 0 {
		goto I
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ip - 1
	goto I
dc:
	eN = 16
	base.MemoryCopy(m, a7+eN, b+eN, eM)
	goto dd
aa:
	m.StepsLeft = c - 1
	a9 = Fn4609(m, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9))) = 94489280513
	iv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eO = iv + 1
	if eO != 0 {
		goto de
	}
df:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iw&64 != 0 {
		goto J
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix - 1
	goto J
de:
	eP = 16
	base.MemoryCopy(m, a9+eP, b+eP, eO)
	goto df
bQ:
	if ba == 0 {
		goto g
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if uint32(c0-97) < 26 {
		goto dg
	}
	eX = c0
dh:
	if eX == 72 {
		o = b
		p = d
		q = i
		r = k
		goto c
	}
	goto g
bR:
	cY = 48
	cZ = 1
	if uint32(i) < uint32(d) {
		s = b
		t = d
		u = cY
		v = cZ
		goto d
	}
	ae = d + 2
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iG&64 != 0 {
		goto aw
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)))
	if iH != 1 {
		goto aw
	}
	m.StepsLeft = c - 1
	bd = Fn4611(m, b, ae&-8+24)
	a = m.M
	c = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ae
	iJ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = iJ & -513
	s = bd
	t = ae
	u = cY
	v = cZ
	goto d
bS:
	if ba == 0 {
		goto g
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if uint32(cV-97) < 26 {
		goto di
	}
	eR = cV
dj:
	eS = eR & 255
	if base.B2i32(eS != 79)&base.B2i32(eS != 65) != 0 {
		goto g
	}
	cW = 88
	cX = 1
	if uint32(i) < uint32(d) {
		e = b
		f = d
		g = cW
		h = cX
		goto b
	}
	ad = d + 2
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iy&64 != 0 {
		goto ax
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)))
	if iz != 1 {
		goto ax
	}
	m.StepsLeft = c - 1
	bb = Fn4611(m, b, ad&-8+24)
	a = m.M
	c = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ad
	iB = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = iB & -513
	e = bb
	f = ad
	g = cW
	h = cX
	goto b
bO:
	eQ = ba & 95
	goto bP
di:
	eR = cV & 95
	goto dj
ax:
	m.StepsLeft = c - 1
	bc = Fn4609(m, ad&-8+24)
	a = m.M
	c = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bc))) = 94489280513
	iD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eT = iD + 1
	if eT != 0 {
		goto dk
	}
dl:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iE&64 != 0 {
		goto K
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iF - 1
	goto K
dk:
	eU = 16
	base.MemoryCopy(m, bc+eU, b+eU, eT)
	goto dl
aw:
	m.StepsLeft = c - 1
	be = Fn4609(m, ae&-8+24)
	a = m.M
	c = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(be))) = 94489280513
	iL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eV = iL + 1
	if eV != 0 {
		goto dm
	}
dn:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iM&64 != 0 {
		goto L
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iN - 1
	goto L
dm:
	eW = 16
	base.MemoryCopy(m, be+eW, b+eW, eV)
	goto dn
dg:
	eX = c0 & 95
	goto dh
Y:
	m.StepsLeft = c - 1
	bg = Fn4609(m, af&-8+24)
	a = m.M
	c = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = 94489280513
	iT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eY = iT + 1
	if eY != 0 {
		goto do
	}
dp:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iU&64 != 0 {
		goto M
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iV - 1
	goto M
do:
	eZ = 16
	base.MemoryCopy(m, bg+eZ, b+eZ, eY)
	goto dp
X:
	m.StepsLeft = c - 1
	bi = Fn4609(m, ag&-8+24)
	a = m.M
	c = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bi))) = 94489280513
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e0 = i1 + 1
	if e0 != 0 {
		goto dq
	}
dr:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i2&64 != 0 {
		goto N
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i3 - 1
	goto N
dq:
	e1 = 16
	base.MemoryCopy(m, bi+e1, b+e1, e0)
	goto dr
bM:
	e2 = c5 & 95
	goto bN
W:
	m.StepsLeft = c - 1
	bk = Fn4609(m, ah&-8+24)
	a = m.M
	c = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bk))) = 94489280513
	ja = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e4 = ja + 1
	if e4 != 0 {
		goto ds
	}
dt:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jb&64 != 0 {
		goto O
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jc - 1
	goto O
ds:
	e5 = 16
	base.MemoryCopy(m, bk+e5, b+e5, e4)
	goto dt
bK:
	aj = d
	x = b
	goto j
U:
	m.StepsLeft = c - 1
	ai = Fn4609(m, F&-8+24)
	a = m.M
	c = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai))) = 94489280513
	ji = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e6 = ji + 1
	if e6 != 0 {
		goto du
	}
dv:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jj&64 != 0 {
		aj = F
		x = ai
		goto j
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jk - 1
	aj = F
	x = ai
	goto j
du:
	e7 = 16
	base.MemoryCopy(m, ai+e7, b+e7, e6)
	goto dv
bL:
	E = x
	aq = aj
	ar = ak
	as = bT
	at = bU
	au = k
	goto f
V:
	m.StepsLeft = c - 1
	al = Fn4609(m, G&-8+24)
	a = m.M
	c = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 94489280513
	jr = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e9 = jr + 1
	if e9 != 0 {
		goto dw
	}
dx:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if js&64 != 0 {
		E = al
		aq = G
		ar = ak
		as = bT
		at = bU
		au = k
		goto f
	}
	jt = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = jt - 1
	E = al
	aq = G
	ar = ak
	as = bT
	at = bU
	au = k
	goto f
dw:
	base.MemoryCopy(m, al+16, e8, e9)
	goto dx
bI:
	fa = c8 & 95
	goto bJ
T:
	m.StepsLeft = c - 1
	bo = Fn4609(m, am&-8+24)
	a = m.M
	c = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bo))) = 94489280513
	jA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fc = jA + 1
	if fc != 0 {
		goto dy
	}
dz:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jB&64 != 0 {
		goto P
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jC - 1
	goto P
dy:
	fd = 16
	base.MemoryCopy(m, bo+fd, b+fd, fc)
	goto dz
S:
	m.StepsLeft = c - 1
	bq = Fn4609(m, an&-8+24)
	a = m.M
	c = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bq))) = 94489280513
	jI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fe = jI + 1
	if fe != 0 {
		goto dA
	}
dB:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jJ&64 != 0 {
		goto Q
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jK - 1
	goto Q
dA:
	ff = 16
	base.MemoryCopy(m, bq+ff, b+ff, fe)
	goto dB
R:
	m.StepsLeft = c - 1
	bs = Fn4609(m, ao&-8+24)
	a = m.M
	c = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bs))) = 94489280513
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fg = jQ + 1
	if fg != 0 {
		goto dC
	}
dD:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jR&64 == 0 {
		goto dE
	}
dF:
	e = bs
	f = ao
	g = H
	h = dd
	goto b
dC:
	fh = 16
	base.MemoryCopy(m, bs+fh, b+fh, fg)
	goto dD
dE:
	jS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jS - 1
	goto dF
aQ:
	bu = b
	goto h
o:
	m.StepsLeft = c - 1
	ap = Fn4609(m, bV&-8+24)
	a = m.M
	c = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = 94489280513
	jY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fi = jY + 1
	if fi != 0 {
		goto dG
	}
dH:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jZ&64 != 0 {
		bu = ap
		goto h
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j0 - 1
	bu = ap
	goto h
dG:
	fj = 16
	base.MemoryCopy(m, ap+fj, b+fj, fi)
	goto dH
aS:
	fm = 6
	goto aT
}
func Fn4209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e3, c, ce, e4, y, av, p, t, q, I, cf, aw, cg, ch, ax, u int32
	var e5, d, e6, ci, e7, cj, ck, e8, cl, e9, fa, fb, J, fc, fd, fe int32
	var ff, fg, W, fh, fi, e, fj, i, K, fk, cm, fl, cn, fm, co, fn int32
	var ay, fo, cp, fp, az, fq, fr, cq, aA, fs, ft, fu, fv, fw, fx, fy int32
	var l, fz, fA, fB, fC, fD, k, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, aB, aC, cr, cs, ct, aD, cu, cv int32
	var fV, cw, aE, aF, fW, cx, fX, aG, aH, cy, cz, cA, aI, cB, cC, fY int32
	var cD, fZ, f0, cE, aJ, L, f1, aK, cF, cG, f2, f3, cH, f4, f5, cI int32
	var f6, f7, f8, z, f9, ga, gb, gc, gd, A, ge, gf, gg, gh, gi, gj int32
	var aL, X, gk, cJ, gl, gm, cK, gn, gp, cL, gq, gr, cM, gs, gt, cN int32
	var gu, gv, cO, gw, gx, cP, gy, Y, Z, cQ, cR, cS, cT, cU, gz, aa int32
	var ab, j, gA, cV, aM, gB, B, gC, cW, cX, cY, aN, aO, aP, aQ, gD int32
	var gE, cZ, c0, aR, gF, aS, aT, c1, c2, c3, aU, c4, c5, gG, c6, c7 int32
	var aV, aW, aX, aY, gH, gI, c8, c9, aZ, gJ, gK, ac, a0, da, gL, db int32
	var gM, gN, dc, gO, gP, a1, gQ, gR, gS, gT, dd, gU, gV, de, gW, a2 int32
	var df, gX, gY, gZ, a3, a4, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, dg, a5, a6, a7, hb, hc, dh, hd, he, hf, hg, di, a8, hh, hi int32
	var hj, hk, a9, hl, hm, hn, ho, ba, bb, hp, ad, v, hq, hr, bc, hs int32
	var bd, ht, dj, be, bf, bg, dk, dl, dm, bh, dn, bi, hu, hv, hw, do int32
	var hx, hy, dp, hz, dq, bj, hA, hB, hC, hD, hE, hF, h, dr, ds, hG int32
	var hH, hI, dt, du, dv, dw, dx, dy, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, dz, hV, dA, bk, bl, dB, dC, dD, bm, dE, dF, dG int32
	var ae, bn, g, w, hW, hX, hY, dH, N, hZ, dI, C, h0, h1, dJ, h2 int32
	var dK, h3, h4, h5, x, dL, af, D, ag, bo, bp, bq, ah, n, E, br int32
	var r, dM, ai, F, s, h6, f, h7, aj, h8, h9, ia, dN, ib, ic, bs int32
	var ak, id, dO, bt, bu, bv, dP, dQ, dR, bw, dS, bx, by, bz, dT, dU int32
	var dV, bA, dW, dX, ie, dY, dZ, al, bB, d0, ig, ih, ii, ij, d1, d2 int32
	var ik, il, am, O, im, in, d3, d4, io, bC, ip, iq, ir, d5, P, d6 int32
	var is, bD, G, it, d7, iu, d8, iv, d9, iw, ea, ix, iy, bE, iz, H int32
	var iA, iB, iC, iD, bF, iE, eb, iF, ec, iG, iH, iI, an, ed, ao, iJ int32
	var iK, ee, iL, ef, eg, eh, bG, o, ei, iM, ej, iN, ek, iO, iP, el int32
	var em, iQ, iR, bH, bI, iS, en, bJ, eo, ap, aq, iT, ep, iU, iV, eq int32
	var bK, er, bL, es, iW, iX, bM, iY, iZ, ar, bN, bO, et, Q, bP, bQ int32
	var i0, i1, eu, i2, ev, bR, bS, i3, bT, bU, i4, as, ew, i5, i6, i7 int32
	var R, i8, i9, ja, ex, jb, jc, jd, ey, je, jf, ez, eA, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, eB, js, jt, ju, jv, jw, eC int32
	var jx, jy, jz, jA, bV, jB, bW, S, jC, jD, bX, jE, jF, eD, T, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, bY, jO, eE, jP, eF, jQ, eG, jR, jS int32
	var jT, jU, jV, eH, jW, jX, jY, jZ, j0, j1, j2, eI, bZ, b0, b1, j3 int32
	var j4, j5, b2, eJ, at, j6, au, U, b3, eK, eL, b4, b5, j7, b6, b7 int32
	var j8, b8, b9, ca, eM, eN, eO, cb, eP, cc, j9, eQ, ka, kb, eR, kc int32
	var kd, ke, kf, kg, kh, ki, kj, kk, eS, kl, V, eT, cd, km, kn, eU int32
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, eV, kO, kP, kQ, eW, kR int32
	var kS, eX, kT, kU, kV int32
	var kW, kX, eY, eZ, kY, kZ, e0, e1, e2, k0 int64
	_, _, _, _, _, _, _, _ = g4, hH, hT, ij, iQ, jg, kB, kK
	e3 = m.G0
	c = e3 - 592
	m.G0 = c
	ce = *(*int32)(unsafe.Add(a, _consts[46]))
	e4 = *(*int32)(unsafe.Add(a, _consts[47]))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, _consts[48]))
	cf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 152 <= uint32(cf-aw) {
		goto T
	}
	cg = 168
	ch = cf - I
	if uint32(ch) <= uint32(cg) {
		goto U
	}
	ax = ch
V:
	m.StepsLeft = b - 1
	u = Fn4609(m, ax)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, _consts[48])) = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u + ax
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 168
	d = u + 16
W:
	base.MemoryFill(m, c+424, int32(0), int32(48))
	m.StepsLeft = b - 1
	Fn2434(m, d, 2)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if e7&128 != 0 {
		goto X
	}
	ck = ci
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	cl = ck | e8&-2147483648
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cl
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e9 | cl
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fb
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if J != 0 {
		goto Z
	}
aa:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch fe - 69 {
	case 0, 3:
		goto ab
	default:
	}
ac:
	if y == 73 {
		goto ad
	}
	if y == 70 {
		goto ae
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if fY&64 != 0 {
		goto af
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	f4 = Fn4210(m, cH)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	aa = f4
	ab = cH
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	m.StepsLeft = b - 1
	j = Fn4417(m, aa, 0)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, _consts[50]))
	if cV == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aM = Fn4427(m, cV, ab)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if aM == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if B != gC {
		goto p
	}
	cW = 16
	cX = j + cW
	cY = aM + cW
	if cX == cY {
		goto ah
	}
	aN = cX
	aO = cY
	aP = B
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto aj
	}
	aQ = 1
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[51]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[51]))))
	if cZ == c0 {
		aN = aN + aQ
		aO = aO + aQ
		aP = aP - aQ
		goto ai
	}
	aR = cZ - c0
q:
	if aR != 0 {
		goto p
	}
o:
	gF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gF == 10 {
		goto ak
	}
al:
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if gG != 6 {
		goto r
	}
	c6 = ab + 16
	c7 = 8401564
	if c6 == c7 {
		goto am
	}
	aV = c6
	aW = c7
	aX = 6
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 0 {
		goto ao
	}
	aY = 1
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+uint32(_consts[51]))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[51]))))
	if c8 == c9 {
		aV = aV + aY
		aW = aW + aY
		aX = aX - aY
		goto an
	}
	aZ = c8 - c9
s:
	if aZ != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4545(m, 64, 8425568, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	Fn4211(m, j, 2)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if l2 == 1 {
		goto ap
	}
aq:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if gW == 72 {
		goto ar
	}
	if t == 0 {
		h = j
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hl == 0 {
		h = j
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if hm == 0 {
		goto as
	}
at:
	ba = 0
	bb = t + 12
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(hp) <= uint32(ba) {
		h = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = b - 1
	v = Fn4157(m, ad+8)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = *(*int32)(unsafe.Add(a, uint32(hr)+84))
	if v == bc {
		goto t
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bd == ht {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	hu = Fn4175(m, v)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu != 0 {
		goto ax
	}
	hw = *(*int32)(unsafe.Add(a, uint32(d)+72))
	m.StepsLeft = b - 1
	do = Fn4452(m, hw, v, 11252440)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if do == 0 {
		goto ay
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if hy&65534 == 64 {
		goto az
	}
	dp = 4
aA:
	hz = *(*int32)(unsafe.Add(a, uint32(ad+dp)))
	*(*int32)(unsafe.Add(a, _consts[52])) = hz
	dq = 0
	m.StepsLeft = b - 1
	bj = Fn4182(m, dq, 182, l0, dq)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = 8
	*(*uint8)(unsafe.Add(a, uint32(bj)+26)) = uint8(hB)
	m.StepsLeft = b - 1
	hC = Fn4224(m, v)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = hC
	hE = *(*int32)(unsafe.Add(a, uint32(d)+72))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+16))
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = do - hF | hs
	ba = ba + 1
	bb = bb + 4
	goto au
T:
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 152
	d = aw
	goto W
U:
	ax = cg
	goto V
a:
	m.StepsLeft = b
	return 0
X:
	cj = ci | 1024
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cj
	ck = cj
	goto Y
Z:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if fc&64 == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = J
	goto aa
aB:
	fd = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = fd + 1
	goto aC
ab:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ff | 4194304
	goto ac
u:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+7)))
	if jW&1 != 0 {
		goto aD
	}
aE:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if j1 == 72 {
		goto aF
	}
	if t == 0 {
		V = p
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[46]))
	at = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(j6) <= uint32(at) {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(t+12+at<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 1
	b3 = 0
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+56))
	if b3 < eK {
		goto aH
	}
	eL = b3
aI:
	b4 = b3
	b5 = eL
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 != 0 {
		goto aK
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if j9&65534 == 64 {
		goto aL
	}
	eQ = 4
aM:
	ka = *(*int32)(unsafe.Add(a, uint32(au+eQ)))
	*(*int32)(unsafe.Add(a, _consts[52])) = ka
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	if kb != 0 {
		goto aN
	}
	eR = 4
aO:
	m.StepsLeft = b - 1
	Fn4223(m, U, c+568, eR)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	at = at + 1
	goto aG
p:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = aa + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8558938, c+384)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8511791, 0)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8489919, 0)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8489956, 0)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = v
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8494765, c+368)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[46])) = d
	dr = c + 472
	ds = 0
	hG = 11252160
	base.MemoryCopy(m, dr, hG, int32(56))
	*(*int64)(unsafe.Add(a, _consts[53])) = -1
	*(*int64)(unsafe.Add(a, _consts[54])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[55])) = 64
	*(*uint16)(unsafe.Add(a, _consts[56])) = uint16(ds)
	eY = 0
	*(*int64)(unsafe.Add(a, _consts[57])) = eY
	*(*int64)(unsafe.Add(a, _consts[58])) = eY
	*(*int32)(unsafe.Add(a, _consts[59])) = -1
	hH = 11252164
	hI = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	if hI != 0 {
		goto aQ
	}
	dt = ds
aR:
	*(*int32)(unsafe.Add(a, _consts[61])) = dt
	*(*int32)(unsafe.Add(a, _consts[59])) = l4
	*(*int32)(unsafe.Add(a, _consts[62])) = l3
	du = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if du == 0 {
		goto w
	}
	dv = d + 32
	dw = 4
	if y == 73 {
		goto aS
	}
	dx = 2
aT:
	if y == 70 {
		goto aU
	}
	dy = dx
aV:
	m.StepsLeft = b - 1
	Fn4213(m, dv, du, 0, dy, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	hL = Fn152(m, hK, 8492943, 8, 0)
	a = m.M
	b = m.StepsLeft
	if hL != 0 {
		goto aW
	}
aX:
	hN = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.StepsLeft = b - 1
	hO = Fn152(m, hN, 8504483, 10, 0)
	a = m.M
	b = m.StepsLeft
	if hO == 0 {
		goto w
	}
	hP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hP | 2048
w:
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if hQ == 68 {
		goto aY
	}
aZ:
	if l2 == 0 {
		goto a0
	}
a1:
	hS = 62
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(hS)
	m.StepsLeft = b - 1
	hT = Fn60(m, 11252060, c+568)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	dz = 0
	if y != 70 {
		ae = dz
		goto x
	}
	hV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hV != 10 {
		ae = dz
		goto x
	}
	dA = 0
	bk = h + 16
	bl = 8471418
	dB = 10
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dC == dD {
		goto a3
	}
	dF = dC - dD
a4:
	if dF != 0 {
		goto a5
	}
	dG = 6
a6:
	ae = dG
x:
	bn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	if ae|av != 0 {
		goto a7
	}
	if bn == 0 {
		eH = g
		goto u
	}
	m.StepsLeft = b - 1
	h4 = Fn4613(m, 16, bn, 0)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	x = h4
e:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = q + 12
	D = -1
	ag = 0
	bo = af
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dL == ag {
		goto a9
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bo)))
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(eE)+2)))
	if int32(uint32(jP&16)>>4) != 0 {
		goto ba
	}
	eF = ag
bb:
	jQ = *(*int32)(unsafe.Add(a, uint32(eE)+16))
	if jQ != 0 {
		goto bc
	}
	eG = eF
bd:
	D = eG
	ag = ag + 1
	bo = bo + 4
	goto a8
ad:
	fg = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fg
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if fh&64 == 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	h = 0
	goto c
be:
	fi = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = fi + 1
	goto bf
y:
	*(*int32)(unsafe.Add(a, uint32(c+416))) = fZ
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = cS
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cR
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = cT
	m.StepsLeft = b - 1
	cU = Fn4528(m, 0, 8388670, c+400)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	aa = cU
	ab = cU
	goto ag
g:
	cQ = Y
	cR = cD
	cS = Z
	cT = cD
	goto y
z:
	Y = f0
	Z = cE
	goto g
bg:
	gx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = 16
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = i + cP
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = gx + cP
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8562984, c+240)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	gv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = 16
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = i + cO
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = gv + cO
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8392816, c+224)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	gt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = i + 16
	if az != 0 {
		goto bj
	}
	cN = 8410553
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gt + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8392863, c+256)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = i + 16
	if az != 0 {
		goto bm
	}
	cM = 8410553
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = gr + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8480884, c+272)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	gp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cL = 16
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = i + cL
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = gp + cL
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8466156, c+304)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	gm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cK = 16
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = i + cK
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = gm + cK
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8514796, c+288)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aL&2 != 0 {
		goto br
	}
	if aL&1 != 0 {
		goto bs
	}
	if aL&268435456 != 0 {
		goto bt
	}
	X = 8416206
l:
	gk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = i + cJ
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = gk + cJ
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8410308, c+336)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = i + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8410348, c+352)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	cI = cw + 1
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = cI
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+284))
	m.StepsLeft = b - 1
	f7 = Fn4611(m, f6, cI<<3)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = f7
	m.StepsLeft = b - 1
	z = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+26)) = uint8(ga)
	kW = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = kW
	gb = int32(*(*uint16)(unsafe.Add(a, _consts[64])))
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(gb)
	gc = *(*int32)(unsafe.Add(a, uint32(e)+284))
	gd = *(*int32)(unsafe.Add(a, uint32(e)+268))
	*(*int32)(unsafe.Add(a, uint32(gc+gd<<3-8))) = z
	m.StepsLeft = b - 1
	A = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+26)) = uint8(gf)
	kX = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = kX
	gg = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(A)+24)) = uint16(gg)
	gh = *(*int32)(unsafe.Add(a, uint32(e)+284))
	gi = *(*int32)(unsafe.Add(a, uint32(e)+268))
	*(*int32)(unsafe.Add(a, uint32(gh+gi<<3-4))) = A
	h = l
	goto c
ae:
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	fj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&128 != 0 {
		goto bw
	}
bx:
	cm = 36
	if K&cm != cm {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fl == 11 {
		goto by
	}
	co = 1
bz:
	if co == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4545(m, 128, 8422820, 0)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
A:
	if K&64 == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ay&66 != 0 {
		goto B
	}
	if ay&4 != 0 {
		goto bu
	}
	if ay&268435457 != 0 {
		goto bq
	}
	fo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = 16
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = i + cp
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = fo + cp
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8410445, c+320)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.StepsLeft = b - 1
	Fn4545(m, 64, 8442808, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto bx
by:
	cn = 11
	m.StepsLeft = b - 1
	fm = Fn4385(m, i+16, cn, 8408287, cn)
	a = m.M
	b = m.StepsLeft
	co = fm
	goto bz
B:
	az = fj & 1
	if az == 0 {
		goto bA
	}
	if K&1 == 0 {
		goto bp
	}
	if K&32 != 0 {
		goto bo
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = fr | 64
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cq
	aA = cq
bB:
	if aA&64 != 0 {
		goto bC
	}
	if p == 0 {
		goto bh
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if fu&64 == 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	m.StepsLeft = b - 1
	fw = Fn4417(m, i, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	l = m.T0[fy].(func(*base.Module, int32) int32)(m, fw)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = d
	m.StepsLeft = b - 1
	fA = Fn4452(m, e+40, l, c+472)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		goto bg
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if fC != 95 {
		goto b
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if fD != 95 {
		goto b
	}
	k = l + 16
	fE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	switch fE - 5 {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	default:
	case 5:
		goto bJ
	case 6:
		goto bK
	case 7:
		goto bL
	case 8:
		goto bM
	}
b:
	fU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fU != 10 {
		h = l
		goto c
	}
	aB = l + 16
	aC = 8471418
	cr = 10
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cs == ct {
		goto bO
	}
	cv = cs - ct
bP:
	if cv != 0 {
		h = l
		goto c
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if fV&2 != 0 {
		h = l
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+268))
	aE = cw
	aF = 4
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 0 {
		goto bv
	}
	fW = *(*int32)(unsafe.Add(a, uint32(e)+284))
	cx = *(*int32)(unsafe.Add(a, uint32(fW+aF)))
	fX = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if fX == 10 {
		goto bR
	}
bS:
	aE = aE - 1
	aF = aF + 8
	goto bQ
bA:
	fq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = fq
	goto bB
bC:
	if aA&4 != 0 {
		goto bT
	}
bU:
	if p != 0 {
		goto bi
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ft | 16
	goto bD
bT:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if fs&2 == 0 {
		goto bl
	}
	goto bU
bE:
	fv = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fv + 1
	goto bF
f:
	fT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fT | 1073741824
	goto b
bM:
	m.StepsLeft = b - 1
	fS = Fn6131(m, k, 8476573, 13)
	a = m.M
	b = m.StepsLeft
	if fS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = d
	goto b
bV:
	m.StepsLeft = b - 1
	fQ = Fn6131(m, k, 8449049, 11)
	a = m.M
	b = m.StepsLeft
	if fQ == 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	fR = Fn6131(m, k, 8476601, 11)
	a = m.M
	b = m.StepsLeft
	if fR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = d
	goto b
bX:
	m.StepsLeft = b - 1
	fP = Fn6131(m, k, 8471418, 10)
	a = m.M
	b = m.StepsLeft
	if fP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = d
	goto b
bL:
	m.StepsLeft = b - 1
	fO = Fn6131(m, k, 8514326, 12)
	a = m.M
	b = m.StepsLeft
	if fO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = d
	goto b
bY:
	m.StepsLeft = b - 1
	fM = Fn6131(m, k, 8407109, 7)
	a = m.M
	b = m.StepsLeft
	if fM == 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	fN = Fn6131(m, k, 8406988, 7)
	a = m.M
	b = m.StepsLeft
	if fN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	goto f
bH:
	m.StepsLeft = b - 1
	fL = Fn6131(m, k, 8464400, 6)
	a = m.M
	b = m.StepsLeft
	if fL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = d
	goto b
bG:
	m.StepsLeft = b - 1
	fJ = Fn6131(m, k, 8408094, 5)
	a = m.M
	b = m.StepsLeft
	if fJ == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	fK = Fn6131(m, k, 8407474, 5)
	a = m.M
	b = m.StepsLeft
	if fK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = d
	goto f
bJ:
	m.StepsLeft = b - 1
	fI = Fn6131(m, k, 8408299, 10)
	a = m.M
	b = m.StepsLeft
	if fI != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	goto b
bK:
	m.StepsLeft = b - 1
	fG = Fn6131(m, k, 8408287, 11)
	a = m.M
	b = m.StepsLeft
	if fG != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = d
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fH | 2097152
	goto b
bI:
	m.StepsLeft = b - 1
	fF = Fn6131(m, k, 8485098, 7)
	a = m.M
	b = m.StepsLeft
	if fF != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = d
	goto b
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = d
	goto f
bZ:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	goto f
bW:
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = d
	goto f
bO:
	aD = 1
	cu = cr - aD
	if cu != 0 {
		aB = aB + aD
		aC = aC + aD
		cr = cu
		goto bN
	}
	cv = 0
	goto bP
bR:
	aG = cx + 16
	aH = 8490080
	cy = 10
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cz == cA {
		goto b2
	}
	cC = cz - cA
b3:
	if cC == 0 {
		h = l
		goto c
	}
	goto bS
b2:
	aI = 1
	cB = cy - aI
	if cB != 0 {
		aG = aG + aI
		aH = aH + aI
		cy = cB
		goto b1
	}
	cC = 0
	goto b3
af:
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	cE = 8581403
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aJ == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if L == 0 {
		goto z
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+6)))
	if f1&64 != 0 {
		Y = L
		Z = cE
		goto g
	}
	aK = 8563721
	cF = *(*int32)(unsafe.Add(a, _consts[47]))
	if cF == 0 {
		Y = L
		Z = aK
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if cG == 0 {
		Y = L
		Z = aK
		goto g
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[6]))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+28))
	cQ = L
	cR = f3
	cS = aK
	cT = cG
	goto y
br:
	X = 8406510
	goto l
bs:
	X = 8495796
	goto l
bt:
	X = 8461127
	goto l
bm:
	cM = 8495796
	goto bn
bj:
	cN = 8495796
	goto bk
ah:
	aR = 0
	goto q
aj:
	aR = base.B2i32(uint32(B) < uint32(B)) - base.B2i32(uint32(B) < uint32(B))
	goto q
ak:
	aS = j + 16
	aT = 8509280
	c1 = 10
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if c2 == c3 {
		goto b5
	}
	c5 = c2 - c3
b6:
	if c5 == 0 {
		goto aP
	}
	goto al
b5:
	aU = 1
	c4 = c1 - aU
	if c4 != 0 {
		aS = aS + aU
		aT = aT + aU
		c1 = c4
		goto b4
	}
	c5 = 0
	goto b6
am:
	aZ = 0
	goto s
ao:
	aZ = 0
	goto s
ap:
	ac = *(*int32)(unsafe.Add(a, _consts[46]))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+116))
	da = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(ac)+116)) = da
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+124))
	m.StepsLeft = b - 1
	db = Fn4611(m, gL, da<<2)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+124)) = db
	*(*int32)(unsafe.Add(a, uint32(db+a0<<2))) = d
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if gN&64 != 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	a1 = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = 397
	*(*uint16)(unsafe.Add(a, uint32(a1)+24)) = uint16(gR)
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if gS&64 != 0 {
		goto b8
	}
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = gT + 1
	dd = 262
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = j
	m.StepsLeft = b - 1
	gU = Fn4184(m, c+472)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = gU
	de = a1
ca:
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = a0
	goto aq
b7:
	dc = 0
	m.StepsLeft = b - 1
	gO = Fn4235(m, l0, 142, dc, dc)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	de = gO
	goto ca
b8:
	dd = 6
	goto b9
ar:
	a2 = 0
	df = c + 424
	gX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	Fn4429(m, df, gX, a2, a2)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4269(m, df, p)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	a3 = q + 12
	a4 = a2
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(a4) < uint32(g0) {
		goto cc
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if g6 == 0 {
		h = j
		goto c
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if g7 == 0 {
		goto cd
	}
ce:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+444))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+440))
	a5 = dg
	a6 = ha * 24
	a7 = dg + 20
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 0 {
		h = j
		goto c
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+8)))
	if hb != 0 {
		goto cg
	}
ch:
	a9 = 24
	a5 = a5 + a9
	a6 = a6 - a9
	a7 = a7 + a9
	goto cf
cc:
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	m.StepsLeft = b - 1
	g4 = Fn4472(m, c+424, g3)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	a3 = a3 + 4
	a4 = a4 + 1
	goto cb
cd:
	m.StepsLeft = b - 1
	g8 = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g8
	goto ce
cg:
	hc = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.StepsLeft = b - 1
	hd = Fn4452(m, hc, dh, 11252440)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+72))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+16))
	di = 0
	m.StepsLeft = b - 1
	a8 = Fn4182(m, di, 182, l0, di)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = 8
	*(*uint8)(unsafe.Add(a, uint32(a8)+26)) = uint8(hi)
	m.StepsLeft = b - 1
	hj = Fn4224(m, dh)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = hd - hg | 2
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = hj
	goto ch
as:
	m.StepsLeft = b - 1
	hn = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = hn
	goto at
av:
	dj = 16
	be = 0
	if bd == be {
		bi = be
		goto C
	}
	bf = v + dj
	bg = bc + dj
	dk = bd
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if dl == dm {
		goto cj
	}
	bi = dl - dm
C:
	if bi == 0 {
		goto t
	}
	goto aw
cj:
	bh = 1
	dn = dk - bh
	if dn != 0 {
		bf = bf + bh
		bg = bg + bh
		dk = dn
		goto ci
	}
	bi = be
	goto C
az:
	dp = 20
	goto aA
aQ:
	dt = dr
	goto aR
aS:
	dx = dw
	goto aT
aU:
	dy = dw
	goto aV
aW:
	hM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hM | 268435456
	goto aX
aY:
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	goto aZ
a0:
	hR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hR | 512
	goto a1
a3:
	bm = 1
	dE = dB - bm
	if dE != 0 {
		bk = bk + bm
		bl = bl + bm
		dB = dE
		goto a2
	}
	dF = dA
	goto a4
a5:
	dG = dA
	goto a6
a7:
	m.StepsLeft = b - 1
	w = Fn4613(m, 16, bn+1, 0)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if av != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = int32(1) << (uint(ae) % 32)
cl:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dH | 8192
	N = w + 16
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	dI = 0
	if base.B2i32(hZ&64 == dI)|base.B2i32(dH&4096 == dI) != 0 {
		x = N
		goto e
	}
	m.StepsLeft = b - 1
	C = Fn4099(m, g)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = C + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8503659, c+208)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if dJ&64 != 0 {
		x = N
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(C)))
	dK = h2 - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		x = N
		goto e
	}
	if dJ&128 != 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn4610(m, C)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	x = N
	goto e
ck:
	m.StepsLeft = b - 1
	Fn4214(m, c+568, av)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = eZ
	hY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = base.I32_wrap_i64(int64(uint64(eZ)>>32)) | hY<<13&33554432
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn6156(m, C)
	a = m.M
	b = m.StepsLeft
	x = N
	goto e
a9:
	bp = c + 576
	bq = af
	ah = dL
	n = x + 4
	E = 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = E - 1
	if uint32(br) < uint32(ah) {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ah
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if iZ&64 != 0 {
		goto cp
	}
cq:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(ar)
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(ar)
	bN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bN == ar {
		goto h
	}
	bO = 12
	et = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bO) <= uint32(et) {
		goto cr
	}
	Q = et
cs:
	bP = bN + 8
	bQ = ar
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ != Q<<1 {
		goto cu
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if i2&64 == 0 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bN+Q<<4)+8))
	if ev&100663296 == 0 {
		goto h
	}
	bR = Q<<1 + 2
	bS = bO - Q
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 0 {
		goto h
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(i3) | int64(int32(uint32(ev)>>19)&192<<(uint(bR)%32)))
	bR = bR + 2
	bS = bS - 1
	goto cv
cw:
	jN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + bY
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jN + bY
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483811, c+bY)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	goto cw
i:
	jM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bq = bq + 4
	ah = jM
	n = n + 16
	E = E + 1
	goto cn
m:
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = bW
	if dM == 0 {
		goto cy
	}
	S = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if jC&64 != 0 {
		bX = S
		goto D
	}
	jD = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = jD + 1
	bX = S
D:
	m.StepsLeft = b - 1
	jE = Fn4260(m, o, f, s)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k0
	if jE != 0 {
		goto cz
	}
	eD = 0
cA:
	m.StepsLeft = b - 1
	T = Fn2894(m, o, f, c+528, bM|eD|256, bX, c+8)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if s != 0 {
		goto cB
	}
cC:
	if ai == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4213(m, T+16, ai, 0, 8, 32)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(T)+16))
	m.StepsLeft = b - 1
	jK = Fn152(m, jJ, 8492943, 8, 0)
	a = m.M
	b = m.StepsLeft
	if jK == 0 {
		goto i
	}
	jL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = jL | 268435456
	goto i
E:
	if bM&128 != 0 {
		goto cx
	}
	bW = 1
	goto m
cD:
	e2 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e2
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = e2
	m.StepsLeft = b - 1
	jy = Fn4167(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bV = 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jy + bV
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f + bV
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jA + bV
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8433034, c+32)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	jw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eC = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f + eC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jw + eC
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8428766, c - -64)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8389266, 0)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8436343, 0)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8436981, 0)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	e1 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = e1
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = e1
	m.StepsLeft = b - 1
	jp = Fn4167(m, c+112, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[68])))
	eB = 16
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jp + eB
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f + eB
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = jr
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8432932, c+96)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483569, 0)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483610, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8514960, 0)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8441459, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8428819, c+144)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8433175, c)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
co:
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	dM = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+20))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	f = Fn4157(m, h6+8)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	h8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, _consts[52])) = h8
	m.StepsLeft = b - 1
	h9 = Fn4175(m, f)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 != 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	dN = Fn4224(m, f)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if br != int32(uint32(dN)>>4)-3 {
		goto cK
	}
	ic = *(*int32)(unsafe.Add(a, _consts[6]))
	bs = *(*int32)(unsafe.Add(a, uint32(ic)+84))
	if f == bs {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	id = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if ak == id {
		goto cM
	}
cN:
	if ak != 20 {
		goto I
	}
	by = f + 16
	bz = 8443680
	dT = 20
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dU == dV {
		goto cP
	}
	dX = dU - dV
cQ:
	if dX != 0 {
		goto I
	}
	ie = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(ie)
I:
	dY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dY&16384 != 0 {
		goto cJ
	}
	dZ = 16
	al = r + dZ
	bB = aj & dZ
	if bB != 0 {
		goto cR
	}
	ii = *(*int32)(unsafe.Add(a, uint32(al)))
	if ii != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	il = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(il)
	am = 63
J:
	O = aj & 7335
	im = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if im&64 == 0 {
		goto cT
	}
cU:
	d3 = base.B2i32(O|s != 0)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n-4))) = f
	if ai != 0 {
		goto cV
	}
cW:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+567)) = uint8(bC)
	if F == bC {
		bE = bC
		goto K
	}
	ip = *(*int32)(unsafe.Add(a, uint32(al)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	ir = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ir | 256
	d5 = 0
	if ip != 0 {
		goto cX
	}
	P = d5
cY:
	d6 = base.B2i32(d3 == d5) & base.B2i32(P == 1)
	m.StepsLeft = b - 1
	Fn4270(m, c+528, F, d6, c+567)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(n))) = kY
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+567)))
	if bD != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	G = Fn4099(m, g)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	d7 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f + d7
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = G + d7
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8510486, c+128)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if d8&64 != 0 {
		goto j
	}
	iv = *(*int32)(unsafe.Add(a, uint32(G)))
	d9 = iv - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto j
	}
	if d8&128 != 0 {
		goto cZ
	}
	m.StepsLeft = b - 1
	Fn4610(m, G)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
j:
	ea = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ea&16384 != 0 {
		goto cI
	}
	if ea&131072 != 0 {
		goto cH
	}
	if d6|base.B2i32(P == 0)|base.B2i32(P == 11) != 0 {
		bE = bD
		goto K
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = kZ
	m.StepsLeft = b - 1
	ix = Fn4259(m, c+120, bp)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		goto cG
	}
	bE = bD
K:
	if base.B2i32(D == -1)|base.B2i32(uint32(D) <= uint32(br)) != 0 {
		an = am
		goto L
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if iz != 1 {
		an = am
		goto L
	}
	if bE != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn4099(m, g)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(af+D<<2)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+8))
	bF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f + bF
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = H + bF
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = iD + bF
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8441561, c+80)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if eb&64 != 0 {
		goto k
	}
	iF = *(*int32)(unsafe.Add(a, uint32(H)))
	ec = iF - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ec
	if ec != 0 {
		goto k
	}
	if eb&128 != 0 {
		goto c0
	}
	m.StepsLeft = b - 1
	Fn4610(m, H)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
k:
	iH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(iH)
	m.StepsLeft = b - 1
	Fn4337(m, bp)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	an = 63
L:
	ed = 0
	m.StepsLeft = b - 1
	ao = Fn4182(m, ed, an, ed, c+568)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dN
	iK = 8
	*(*uint8)(unsafe.Add(a, uint32(ao)+27)) = uint8(iK)
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = E
	ee = n + 4
	iL = *(*int32)(unsafe.Add(a, uint32(ee)))
	if O|s != 0 {
		goto c1
	}
	ef = 0
c2:
	eg = iL | (aj<<22&33554432 | bB<<23 | ef)
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg
	if an == 63 {
		goto c3
	}
c4:
	if d3 == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, _consts[46]))
	o = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	if o == 0 {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if iM == 11 {
		goto c5
	}
	ek = 1
c6:
	if base.B2i32(ek == 0) == 0 {
		goto G
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if iO&64 != 0 {
		goto F
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if iP&1 != 0 {
		goto F
	}
	if bB != 0 {
		goto cF
	}
	el = o + 84
	em = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if em == 0 {
		goto c7
	}
	bH = em
c8:
	bI = *(*int32)(unsafe.Add(a, uint32(el)+16))
	iS = *(*int32)(unsafe.Add(a, uint32(el)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bI+(iS|bH)<<2)))
	if en == -1 {
		goto M
	}
	bJ = en + bI
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if eo == f {
		bL = bJ
		goto N
	}
	ap = bJ
	aq = eo
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if base.B2i32(aq == 0)|base.B2i32(iT != bH) != 0 {
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ep != iU {
		goto O
	}
	m.StepsLeft = b - 1
	iV = Fn6131(m, aq+16, f+16, ep)
	a = m.M
	b = m.StepsLeft
	if iV == 0 {
		bL = ap
		goto N
	}
O:
	eq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if eq == -1 {
		goto M
	}
	bK = eq + bI
	er = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	if er != f {
		ap = bK
		aq = er
		goto c9
	}
	bL = bK
N:
	es = bL
da:
	if es != 0 {
		goto cE
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	if iW&16 != 0 {
		goto cD
	}
	if aj&128 == 0 {
		goto db
	}
	bM = O
dc:
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = 0
	if F != 0 {
		goto dd
	}
	if s == 0 {
		goto E
	}
	bW = 0
	goto m
cM:
	dO = 16
	bt = 0
	if ak == bt {
		bx = bt
		goto P
	}
	bu = f + dO
	bv = bs + dO
	dP = ak
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dQ == dR {
		goto df
	}
	bx = dQ - dR
P:
	if bx == 0 {
		goto H
	}
	goto cN
df:
	bw = 1
	dS = dP - bw
	if dS != 0 {
		bu = bu + bw
		bv = bv + bw
		dP = dS
		goto de
	}
	bx = bt
	goto P
cP:
	bA = 1
	dW = dT - bA
	if dW != 0 {
		by = by + bA
		bz = bz + bA
		dT = dW
		goto cO
	}
	dX = 0
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dY | 16384
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(d0)
	ig = *(*int32)(unsafe.Add(a, uint32(al)))
	if ig == d0 {
		am = 164
		goto J
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8478335, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	ij = 11252156
	d1 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = d1 | 320
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(d2)
	m.StepsLeft = b - 1
	Fn4190(m, bp, al, d2)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = d1
	am = 64
	goto J
cT:
	in = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = in + 1
	goto cU
cV:
	if O|s != 0 {
		goto dg
	}
	d4 = 0
dh:
	m.StepsLeft = b - 1
	Fn4213(m, g+32, ai, E, 32, d4)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto cW
dg:
	d4 = 8
	goto dh
cX:
	P = iq
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn6156(m, G)
	a = m.M
	b = m.StepsLeft
	goto j
c0:
	m.StepsLeft = b - 1
	Fn6156(m, H)
	a = m.M
	b = m.StepsLeft
	goto k
c1:
	ef = 268435456
	goto c2
c3:
	if F != 0 {
		goto di
	}
	eh = 1022
dj:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = eh
	goto c4
di:
	eh = eg
	goto dj
c5:
	ej = 11
	m.StepsLeft = b - 1
	iN = Fn4385(m, ei+16, ej, 8408287, ej)
	a = m.M
	b = m.StepsLeft
	ek = iN
	goto c6
c7:
	m.StepsLeft = b - 1
	iQ = Fn4509(m, f)
	a = m.M
	b = m.StepsLeft
	iR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bH = iR
	goto c8
M:
	es = 0
	goto da
db:
	iX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bM = int32(uint32(iX)>>9)&128 | O
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn4214(m, c+528, F)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = e0
	if base.B2i32(e0&144115183780888576 != 0)|s != 0 {
		bW = 0
		goto m
	}
	goto E
cp:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ah - 1
	goto cq
dk:
	bT = af
	bU = 0
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bU) < uint32(i4) {
		goto dm
	}
	ji = *(*int32)(unsafe.Add(a, _consts[46]))
	eH = ji
	goto u
h:
	goto dk
cr:
	Q = bO
	goto cs
cu:
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	i1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	eu = bQ + 2
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(i0) | int64(int32(uint32(i1)>>19)&192<<(uint(eu)%32)))
	bP = bP + 16
	bQ = eu
	goto ct
dm:
	as = *(*int32)(unsafe.Add(a, uint32(bT)))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(as)+2)))
	if ew&7335 == 0 {
		goto dn
	}
do:
	i6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, _consts[52])) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	R = *(*int32)(unsafe.Add(a, uint32(i7)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = R
	i8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(i8)
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if i9&64 != 0 {
		goto dp
	}
	ja = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ja + 1
	ex = 262
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = ex
	jb = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+528)) = uint8(jb)
	m.StepsLeft = b - 1
	jc = Fn4224(m, R)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = jc
	ey = 0
	m.StepsLeft = b - 1
	je = Fn4182(m, ey, ew&8+24, ey, c+568)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, _consts[46]))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+52))
	*(*int32)(unsafe.Add(a, uint32(ez)+52)) = eA + 12
	*(*int32)(unsafe.Add(a, uint32(je)+16)) = eA
	m.StepsLeft = b - 1
	jg = Fn4255(m, c+528)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
dr:
	bT = bT + 4
	bU = bU + 1
	goto dl
dn:
	i5 = *(*int32)(unsafe.Add(a, uint32(as)+28))
	if i5 == 0 {
		goto dr
	}
	goto do
dp:
	ex = 6
	goto dq
cy:
	bX = 0
	goto D
cz:
	eD = 512
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn4261(m, T, f, F, s)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto cC
ba:
	eF = D
	goto bb
bc:
	eG = D
	goto bd
aD:
	m.StepsLeft = b - 1
	Fn4271(m)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jY = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = 139
	*(*uint8)(unsafe.Add(a, uint32(jY)+24)) = uint8(j0)
	goto aE
ds:
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[52])) = kU
	m.StepsLeft = b - 1
	Fn4165(m, h, d, 1)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	kS = *(*int32)(unsafe.Add(a, _consts[47]))
	if kS != 0 {
		goto du
	}
	eX = 8452849
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = eX
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8478582, c+160)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	kQ = *(*int32)(unsafe.Add(a, _consts[47]))
	if kQ != 0 {
		goto dx
	}
	eW = 8452849
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eW
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8478670, c+176)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = U
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8487275, c+192)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = 0
	if base.B2i32(eT&536870912 == cd)|base.B2i32(eT&8192 == cd) == cd {
		goto dz
	}
dA:
	m.StepsLeft = b - 1
	Fn4208(m, V)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	if y == 70 {
		goto dB
	}
	if l2 != 0 {
		goto dC
	}
	ks = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = d
	m.StepsLeft = b - 1
	kt = Fn4452(m, ks, h, c+568)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if kt == 0 {
		goto ds
	}
dD:
	kv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[52])) = kv
	m.StepsLeft = b - 1
	Fn4218(m, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4180(m, 0)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ky = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	Fn2446(m, ky)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4148(m, c+472)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = 11252060
	kC = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = kC - 1
	if l2 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn4164(m, d, h)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
R:
	if h == 0 {
		goto n
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if kM&64 != 0 {
		goto n
	}
	kN = *(*int32)(unsafe.Add(a, uint32(h)))
	eV = kN - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = eV
	if eV != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, _consts[47])) = e4
	*(*int32)(unsafe.Add(a, _consts[46])) = ce
	m.G0 = c + 592
	m.StepsLeft = b
	return d
v:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ke != 72 {
		V = p
		goto d
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(kf))))
	if kg == 278 {
		V = p
		goto d
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if kh&32 != 0 {
		goto dE
	}
dF:
	m.StepsLeft = b - 1
	eS = Fn309(m, 278, p)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = eS
	V = eS
	goto d
dG:
	m.StepsLeft = b - 1
	Fn4476(m, c+424)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto v
aF:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+444))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+440))
	bZ = eI
	b0 = j2 * 24
	b1 = eI + 20
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 0 {
		goto dG
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+8)))
	if j3 != 0 {
		goto dI
	}
dJ:
	b2 = 24
	bZ = bZ + b2
	b0 = b0 - b2
	b1 = b1 + b2
	goto dH
dI:
	j4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 1
	m.StepsLeft = b - 1
	Fn4223(m, j4, c+568, 2)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto dJ
aH:
	eL = eK
	goto aI
aK:
	j7 = *(*int32)(unsafe.Add(a, uint32(eJ)+76))
	b6 = *(*int32)(unsafe.Add(a, uint32(j7+b4)))
	if b6 == U {
		goto Q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if b7 == j8 {
		goto dK
	}
dL:
	b4 = b4 + 4
	b5 = b5 - 1
	goto aJ
dK:
	b8 = 0
	if b7 == b8 {
		cc = b8
		goto S
	}
	b9 = b6 + 16
	ca = U + 16
	eM = b7
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if eN == eO {
		goto dN
	}
	cc = eN - eO
S:
	if cc == 0 {
		goto Q
	}
	goto dL
dN:
	cb = 1
	eP = eM - cb
	if eP != 0 {
		b9 = b9 + cb
		ca = ca + cb
		eM = eP
		goto dM
	}
	cc = b8
	goto S
aL:
	eQ = 20
	goto aM
aN:
	eR = 5
	goto aO
dE:
	ki = *(*int32)(unsafe.Add(a, _consts[46]))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+28))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj-6))))
	if kk&2 != 0 {
		V = p
		goto d
	}
	goto dF
dz:
	km = *(*int32)(unsafe.Add(a, _consts[46]))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+28))
	eU = *(*int32)(unsafe.Add(a, uint32(kn-8)))
	if eU&16384 != 0 {
		goto dw
	}
	if eU&131072 != 0 {
		goto dt
	}
	goto dA
dC:
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[52])) = kE
	m.StepsLeft = b - 1
	Fn4218(m, 0)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4180(m, 0)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	Fn2446(m, kH)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4148(m, c+472)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	kK = 11252060
	kL = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = kL - 1
	goto R
dB:
	kp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[52])) = kp
	kq = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn2872(m, kq, d, h, 64)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto dD
dx:
	eW = 8496501
	goto dy
du:
	eX = 8496501
	goto dv
}
func Fn4234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, mv, c, mw, mx, ff, my, t, mz, mA, mB, mC, mD, mE, mF, mG int32
	var mH, mI, d, W, mJ, mK, mL, mM, mN, bK, mO, mP, mQ, an, mR, mS int32
	var fg, mT, mU, fh, mV, fi, fj, bL, bM, bN, bO, mW, mX, fk, fl, bP int32
	var mY, mZ, fm, bQ, m0, B, m1, fn, aP, bR, m2, fo, m3, fp, m4, m5 int32
	var J, fq, m6, m7, bS, bT, m8, fr, bU, fs, aQ, aR, m9, ft, na, nb int32
	var fu, bV, fv, bW, bX, X, nc, nd, fw, aS, ao, fx, fy, ne, nf, ng int32
	var bY, bZ, fz, fA, nh, b0, fB, ni, b1, nj, nk, fC, nl, fD, nm, nn int32
	var ap, aT, aU, aV, no, np, nq, fE, fF, nr, ns, nt, nu, nv, nw, nx int32
	var ny, nz, nA, nB, fG, fH, fI, fJ, nC, nD, fK, fL, fM, nE, nF, nG int32
	var fN, fO, nH, fP, nI, fQ, nJ, nK, e, nL, fR, fS, nM, nN, b2, b3 int32
	var nO, fT, b4, fU, aW, aX, nP, fV, nQ, nR, fW, b5, fX, b6, aY, q int32
	var fY, r, b7, b8, fZ, f0, f1, b9, f2, f3, nS, nT, f4, nU, f5, f6 int32
	var nV, aZ, nW, f7, ca, nX, f8, nY, cb, f9, nZ, n0, ga, n1, n2, n3 int32
	var n4, gb, a0, cc, n5, gc, a1, cd, ce, gd, ge, gf, cf, gg, gh, n6 int32
	var n7, n8, n9, oa, ob, cg, oc, a2, od, oe, gi, of, og, gj, oh, oi int32
	var h, aq, ch, ci, gk, gl, gm, cj, gn, gp, oj, ok, ck, cl, gq, gr int32
	var gs, cm, gt, gu, ol, om, cn, co, gv, gw, gx, cp, gy, gz, cq, cr int32
	var cs, gA, gB, gC, ct, gD, gE, cu, cv, gF, gG, gH, cw, gI, gJ, on int32
	var oo, op, oq, cx, cy, gK, gL, gM, cz, gN, gO, or, os, cA, cB, gP int32
	var gQ, gR, cC, gS, gT, ot, ou, gU, cD, cE, gV, gW, gX, cF, gY, gZ int32
	var ov, g0, ow, ox, g1, oy, oz, cG, cH, g2, g3, g4, cI, g5, g6, cJ int32
	var cK, g7, g8, g9, cL, ha, hb, oA, oB, cM, cN, hc, hd, he, cO, hf int32
	var hg, cP, cQ, hh, hi, hj, cR, hk, hl, oC, oD, cS, cT, hm, hn, ho int32
	var cU, hp, hq, oE, oF, cV, cW, hr, hs, ht, cX, hu, hv, hw, oG, oH int32
	var cY, cZ, hx, hy, hz, c0, hA, hB, oI, c1, oJ, hC, oK, ar, oL, oM int32
	var oN, oO, i, hD, hE, c2, hF, hG, oP, hH, c3, hI, hJ, oQ, hK, oR int32
	var oS, hL, oT, hM, oU, oV, oW, oX, hN, oY, oZ, o0, hO, c4, o1, o2 int32
	var o3, hP, o4, o5, hQ, hR, hS, c5, c6, hT, hU, hV, c7, hW, hX, o6 int32
	var a3, o7, o8, o9, pa, pb, pc, c8, c9, hY, hZ, h0, da, h1, h2, pd int32
	var a4, pe, pf, pg, ph, pi, pj, pk, db, dc, h3, h4, h5, dd, h6, h7 int32
	var pl, h8, pm, pn, K, po, a5, pp, pq, L, pr, ps, pt, v, pu, pv int32
	var h9, ia, de, df, dg, dh, pw, px, ib, ic, di, id, a6, dj, py, ie int32
	var pz, a7, pA, pB, pC, ig, pD, pE, ih, pF, pG, pH, pI, pJ, ii, pK int32
	var pL, pM, pN, ij, pO, pP, pQ, ik, pR, pS, as, il, pT, im, pU, pV int32
	var pW, pX, pY, in, pZ, p0, dk, dl, io, ip, iq, dm, ir, is, it, p1 int32
	var p2, a8, dn, do, p3, iu, p4, p5, iv, iw, p6, ix, p7, p8, F, p9 int32
	var dp, iy, qa, qb, iz, qc, qd, G, qe, qf, qg, qh, qi, iA, qj, iB int32
	var qk, ql, iC, qm, iD, qn, qo, qp, a9, iE, qq, qr, qs, Y, iF, at int32
	var qt, qu, iG, iH, iI, au, dq, iJ, ba, qv, qw, av, qx, qy, qz, iK int32
	var qA, qB, qC, dr, qD, Z, bb, qE, ds, qF, qG, dt, qH, du, iL, qI int32
	var iM, qJ, aw, iN, dv, bc, iO, iP, qK, qL, bd, qM, iQ, qN, qO, iR int32
	var qP, qQ, qR, qS, qT, iS, qU, qV, qW, iT, H, qX, iU, qY, qZ, q0 int32
	var q1, q2, iV, iW, q3, ax, q4, q5, iX, dw, dx, q6, iY, q7, q8, dy int32
	var iZ, i0, q9, ra, rb, N, i1, rc, rd, dz, dA, re, i2, dB, i3, be int32
	var bf, rf, i4, rg, rh, i5, dC, i6, dD, dE, i7, ri, i8, aa, rj, i9 int32
	var rk, rl, rm, rn, ro, rp, dF, bg, rq, rr, rs, rt, ru, rv, rw, rx int32
	var ry, rz, ja, rA, jb, rB, jc, rC, rD, o, rE, rF, rG, jd, rH, je int32
	var jf, rI, rJ, rK, rL, rM, jg, jh, w, rN, rO, ji, rP, rQ, rR, C int32
	var jj, rS, rT, dG, dH, rU, jk, dI, jl, bh, bi, rV, jm, rW, rX, jn int32
	var dJ, jo, dK, dL, dM, jp, rY, jq, rZ, r0, jr, js, jt, ju, ab, r1 int32
	var jv, jw, jx, dN, dO, dP, dQ, r2, r3, jy, jz, dR, r4, dS, dT, r5 int32
	var jA, r6, r7, dU, jB, jC, r8, jD, dV, jE, r9, sa, O, jF, sb, sc int32
	var dW, dX, sd, jG, dY, jH, bj, bk, se, jI, sf, sg, jJ, dZ, jK, d0 int32
	var d1, P, jL, ay, sh, si, sj, jM, jN, jO, bl, az, jP, sk, jQ, sl int32
	var p, sm, jR, sn, so, sp, jS, sq, sr, ss, st, aA, d2, su, sv, sw int32
	var sx, sy, sz, sA, sB, sC, sD, sE, jT, sF, sG, sH, sI, u, x, y int32
	var jU, d3, sJ, jV, d4, d5, d6, jW, jX, jY, d7, jZ, d8, d9, ea, j0 int32
	var j1, j2, eb, j3, j4, sK, j5, sL, sM, j6, sN, sO, sP, ec, ed, j7 int32
	var j8, j9, ee, ka, kb, kc, ef, eg, kd, ke, kf, eh, kg, kh, ki, kj int32
	var sQ, sR, kk, sS, sT, sU, sV, kl, ei, ej, km, kn, ko, ek, kp, kq int32
	var sW, kr, sX, sY, el, em, ks, kt, ku, en, kv, kw, sZ, kx, s0, s1 int32
	var ky, s2, s3, kz, eo, ep, kA, kB, kC, eq, kD, kE, s4, s5, kF, s6 int32
	var s7, er, es, kG, kH, kI, et, kJ, kK, s8, s9, kL, ta, tb, eu, ev int32
	var kM, kN, kO, ew, kP, kQ, tc, td, ex, te, bm, tf, tg, th, ti, tj int32
	var tk, tl, tm, D, tn, to, kR, tp, tq, kS, kT, ey, ez, eA, eB, tr int32
	var ts, kU, kV, eC, tt, tu, bn, kW, tv, tw, tx, ty, tz, kX, eD, tA int32
	var tB, kY, kZ, tC, k0, eE, eF, k1, k2, k3, eG, k4, k5, tD, k6, tE int32
	var tF, k7, tG, tH, tI, tJ, eH, eI, k8, k9, la, eJ, lb, lc, tK, tL int32
	var bo, tM, tN, ld, eK, le, lf, z, Q, I, bp, tO, lg, bq, eL, br int32
	var tP, lh, bs, eM, bt, tQ, eN, bu, eO, bv, tR, li, lj, R, S, aB int32
	var tS, bw, eP, tT, lk, ll, lm, ln, eQ, lo, eR, ac, ad, bx, lp, tU int32
	var lq, lr, by, ls, eS, lt, tV, tW, tX, tY, tZ, ae, eT, eU, eV, lu int32
	var lv, t0, lw, eW, j, E, af, eX, aC, s, bz, t1, lx, bA, eY, bB int32
	var t2, ly, bC, eZ, bD, t3, e0, bE, e1, bF, t4, lz, lA, T, U, aD int32
	var t5, bG, e2, t6, lB, lC, lD, lE, e3, lF, e4, ag, ah, bH, lG, t7 int32
	var lH, lI, ai, lJ, lK, e5, t8, aE, aF, t9, lL, lM, ua, ub, lN, uc int32
	var ud, ue, aG, lO, lP, e6, lQ, aH, uf, ug, uh, ui, uj, lR, uk, ul int32
	var um, un, lS, uo, up, lT, lU, lV, lW, uq, aI, ur, lX, lY, us, ut int32
	var lZ, uu, uv, bI, g, l4, uw, ux, V, l5, uy, uz, uA, uB, uC, l6 int32
	var l7, uD, uE, uF, uG, l8, l9, uH, uI, uJ, uK, uL, ma, aJ, mb, e7 int32
	var aj, mc, uM, md, uN, me, uO, uP, mf, uQ, uR, uS, uT, uU, uV, e8 int32
	var uW, mg, e9, fa, fb, mh, mi, mj, fc, mk, fd, uX, ml, uY, uZ, mm int32
	var u0, u1, u2, u3, u4, u5, f, u6, u7, mn, bJ, aK, mo, mp, u8, u9 int32
	var va, fe, vb, vc, vd, ve, mq, vf, mr, ms, vg, mt, mu, vh, vi, vj int32
	var vk, vl, vm, vn, vo, vp, vq, vr, ak, al, am, vs, vt, vu, k, l int32
	var n, aL, aM, aN, aO, vv int32
	var vw, vx, vy, vz, vA, vB, vC, vD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = m6, nm, nr, nz, nM, oh, pK, pU, p7, qA, qN, rc, rS, sb, so, sw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = sz, sQ, sU, sX, s2, s6, ta, tw, tI, uz, uL, u0, vp, vt
	A = 0
	mv = m.G0
	c = mv - 80
	m.G0 = c
	mw = *(*int32)(unsafe.Add(a, _consts[73]))
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if mx&65534 == 64 {
		goto aY
	}
	ff = 4
aZ:
	my = *(*int32)(unsafe.Add(a, uint32(l1+ff)))
	*(*int32)(unsafe.Add(a, _consts[52])) = my
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	mz = *(*int32)(unsafe.Add(a, _consts[74]))
	if mz != 0 {
		goto a0
	}
	switch t - 512 {
	case 0:
		goto L
	case 1, 2:
		goto M
	case 3:
		goto N
	case 4:
		goto a1
	default:
	}
	switch t - 768 {
	case 0, 1:
		goto a2
	case 2:
		goto a3
	default:
	}
	if t == 67 {
		goto O
	}
	if t == 550 {
		goto P
	}
	if t != 256 {
		goto Q
	}
a4:
	m.StepsLeft = b - 1
	mB = Fn4305(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	aL = l0
	aM = l1
	aN = c
	aO = mB
t:
	m.StepsLeft = b - 1
	Fn4300(m, mw, aL, aM)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	m.G0 = aN + 80
	m.StepsLeft = b
	return aO
aY:
	ff = 20
	goto aZ
d:
	aL = k
	aM = l
	aN = n
	aO = 0
	goto t
P:
	m.StepsLeft = b - 1
	vt = Fn4318(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	goto d
i:
	m.StepsLeft = b - 1
	Fn4337(m, fY)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	k = ak
	l = al
	n = am
	goto d
R:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	ak = l0
	al = l1
	am = c
	goto i
l:
	m.StepsLeft = b - 1
	Fn4337(m, fY)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	mr = 0
	m.StepsLeft = b - 1
	ms = Fn4182(m, mr, 61, mr, c)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, _consts[46]))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+52))
	*(*int32)(unsafe.Add(a, uint32(mt)+52)) = mu + 4
	*(*int32)(unsafe.Add(a, uint32(ms)+12)) = mu
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if vh == 1 {
		goto a5
	}
a6:
	vo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	vp = Fn4291(m, l0, d, q, vo)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	goto d
e:
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if vd&64 != 0 {
		ak = l0
		al = l1
		am = c
		goto i
	}
	ve = *(*int32)(unsafe.Add(a, uint32(e)))
	mq = ve - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = mq
	if mq == 0 {
		goto R
	}
	ak = l0
	al = l1
	am = c
	goto i
c:
	if l2 != 0 {
		goto j
	}
	u6 = *(*int32)(unsafe.Add(a, _consts[75]))
	if u6 != 0 {
		goto j
	}
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if u7 != 1 {
		goto j
	}
	mn = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if mn == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(bJ) {
		goto j
	}
	aK = mn
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if mo == 0 {
		goto j
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if uint32(mp) < uint32(bJ) {
		goto D
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(bJ) < uint32(u8) {
		goto D
	}
	if bJ != mp {
		goto a8
	}
a9:
	m.StepsLeft = b - 1
	va = Fn4319(m, mo)
	a = m.M
	b = m.StepsLeft
	if va != -1 {
		fe = aK
		goto S
	}
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	goto ba
b:
	if f == 0 {
		goto e
	}
	goto c
E:
	m.StepsLeft = b - 1
	u4 = Fn4315(m, l0, d, 4)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	f = u4
	goto b
T:
	m.StepsLeft = b - 1
	u2 = Fn4315(m, l0, d, 5)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	f = u2
	goto b
m:
	f = 0
	goto b
g:
	jU = *(*int32)(unsafe.Add(a, _consts[6]))
	d3 = *(*int32)(unsafe.Add(a, uint32(jU)+300))
	if e == d3 {
		goto U
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if sJ == r {
		goto bb
	}
bc:
	if r != 6 {
		goto V
	}
	d9 = e + 16
	ea = 8475133
	j0 = 6
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if j1 == j2 {
		goto be
	}
	j4 = j1 - j2
bf:
	if j4 != 0 {
		goto V
	}
U:
	sK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if sK != 1 {
		f = -1
		goto b
	}
	j5 = c + 56
	sL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4219(m, j5, sL)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	j6 = 0
	m.StepsLeft = b - 1
	sN = Fn4235(m, l0, 190, j5, j6)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	sP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if sP == 6 {
		goto bg
	}
	kc = 1
bh:
	*(*int32)(unsafe.Add(a, uint32(sN)+16)) = base.B2i32(kc == 0)
	f = j6
	goto b
W:
	sE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(sE)
	jT = c + 32
	sF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4219(m, jT, sF)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sH = Fn4235(m, l0, 189, jT, c+56)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(sH)+16)) = a9
	goto m
X:
	m.StepsLeft = b - 1
	Fn4478(m, Y)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	goto W
F:
	m.StepsLeft = b - 1
	Fn4478(m, at)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4478(m, Y)
	a = m.M
	b = m.StepsLeft
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	f = F
	goto b
bi:
	aA = iH
	d2 = iI
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d2 == 0 {
		goto X
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(aA+8))))
	switch su {
	case 0:
		goto G
	default:
		goto F
	case 4:
		goto bk
	case 6:
		goto bl
	}
bm:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8397881, 0)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8472805, 0)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8472805, 0)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if int32(1)<<(uint(l2)%32)&38 != 0 {
		goto bp
	}
	jS = 0
bq:
	if jS != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn4219(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	goto d
O:
	vA = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vC
	k = l0
	l = l1
	n = c
	goto d
a3:
	rp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	rq = Fn4318(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	if rq != 0 {
		k = l0
		l = l1
		n = c
		goto d
	}
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	m.StepsLeft = b - 1
	rt = Fn4304(m, rs)
	a = m.M
	b = m.StepsLeft
	if rt != 0 {
		goto br
	}
bs:
	m.StepsLeft = b - 1
	Fn4290(m, c+56, bg, 512)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4219(m, c+32, dF)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ry != 1 {
		goto Y
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if rz != 6 {
		goto bn
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+40))
	rA = *(*int32)(unsafe.Add(a, uint32(ja)+12))
	if rA == 11 {
		goto bt
	}
	jc = 1
bu:
	if base.B2i32(jc == 0) == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+40)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	rD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(rD)
Y:
	m.StepsLeft = b - 1
	o = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	rF = 113
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(rF)
	m.StepsLeft = b - 1
	Fn4296(m, o, c+56)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if jd != 1 {
		goto bv
	}
	rJ = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+26)) = uint8(rJ)
	rK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	rL = Fn4263(m, rK)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = rL
	jg = *(*int32)(unsafe.Add(a, _consts[46]))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+52))
	*(*int32)(unsafe.Add(a, uint32(jg)+52)) = jh + 8
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jh
	w = 0
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+26)))
	if rN != 1 {
		p = w
		goto f
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+25)))
	switch rO {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
		p = w
	}
f:
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if sm&65534 == 64 {
		goto by
	}
	jR = 4
bz:
	sn = *(*int32)(unsafe.Add(a, uint32(dF+jR)))
	m.StepsLeft = b - 1
	so = Fn4291(m, l0, rp, p, sn)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	goto d
a2:
	qC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	qD = *(*int32)(unsafe.Add(a, _consts[73]))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = 0
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if qE != 256 {
		aw = bb
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	if qF != 64 {
		aw = bb
		goto u
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+16)))
	if qG != 6 {
		aw = bb
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	qH = *(*int32)(unsafe.Add(a, _consts[6]))
	du = *(*int32)(unsafe.Add(a, uint32(qH)+84))
	if dt == du {
		goto bA
	}
	iL = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	qI = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if iL != qI {
		aw = bb
		goto u
	}
	iM = 16
	m.StepsLeft = b - 1
	qJ = Fn6131(m, dt+iM, du+iM, iL)
	a = m.M
	b = m.StepsLeft
	aw = base.B2i32(qJ == 0)
u:
	iN = aw
bB:
	if iN != 0 {
		goto bC
	}
	qQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	m.StepsLeft = b - 1
	qR = Fn4304(m, qQ)
	a = m.M
	b = m.StepsLeft
	if qR != 0 {
		goto bD
	}
bE:
	iS = c + 56
	m.StepsLeft = b - 1
	Fn4219(m, iS, Z)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if t != 769 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4307(m, iS, l2)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
Z:
	m.StepsLeft = b - 1
	Fn4219(m, c+32, dr)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	iT = 0
	m.StepsLeft = b - 1
	H = Fn4182(m, iT, 112, c+56, iT)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if iU == 1 {
		goto bF
	}
	*(*uint8)(unsafe.Add(a, uint32(H)+26)) = uint8(iU)
	q3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = q3
bG:
	ax = 0
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+25)))
	if q4 != 0 {
		aa = ax
		goto n
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+26)))
	if q5 != 1 {
		aa = ax
		goto n
	}
	iX = *(*int32)(unsafe.Add(a, _consts[47]))
	if iX == 0 {
		aa = ax
		goto n
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[46]))
	if dx == dw {
		dy = dw
		goto aa
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+6)))
	if q6&64 != 0 {
		dy = dw
		goto aa
	}
	iY = *(*int32)(unsafe.Add(a, _consts[47]))
	if iY == 0 {
		goto bH
	}
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+16)))
	dy = base.B2i32(q8&2 == 0)
aa:
	iZ = dy
bI:
	if iZ == 0 {
		aa = ax
		goto n
	}
	i0 = iX + 40
	q9 = *(*int32)(unsafe.Add(a, _consts[46]))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+120))
	rb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	N = *(*int32)(unsafe.Add(a, uint32(ra+rb<<4)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if i1 == 0 {
		goto bJ
	}
	dz = i1
bK:
	dA = *(*int32)(unsafe.Add(a, uint32(i0)+16))
	re = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(dA+(re|dz)<<2)))
	if i2 == -1 {
		goto ab
	}
	dB = i2 + dA
	i3 = *(*int32)(unsafe.Add(a, uint32(dB)+20))
	if i3 == N {
		dD = dB
		goto ac
	}
	be = dB
	bf = i3
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 0)|base.B2i32(rf != dz) != 0 {
		goto ad
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	rg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if i4 != rg {
		goto ad
	}
	m.StepsLeft = b - 1
	rh = Fn6131(m, bf+16, N+16, i4)
	a = m.M
	b = m.StepsLeft
	if rh == 0 {
		dD = be
		goto ac
	}
ad:
	i5 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if i5 == -1 {
		goto ab
	}
	dC = i5 + dA
	i6 = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	if i6 != N {
		be = dC
		bf = i6
		goto bL
	}
	dD = dC
ac:
	dE = dD
bM:
	if dE == 0 {
		aa = ax
		goto n
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(dE)))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+4)))
	if ri&36 != 0 {
		goto bN
	}
	i8 = 0
bO:
	aa = i8
n:
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	if rj&65534 == 64 {
		goto bP
	}
	i9 = 4
bQ:
	rk = *(*int32)(unsafe.Add(a, uint32(dr+i9)))
	m.StepsLeft = b - 1
	rl = Fn4291(m, l0, qC, aa, rk)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	if rl == 0 {
		k = l0
		l = l1
		n = c
		goto d
	}
	rn = *(*int32)(unsafe.Add(a, _consts[73]))
	if qD == rn {
		k = l0
		l = l1
		n = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8454242, 0)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if mJ == 64 {
		goto bR
	}
bS:
	m.StepsLeft = b - 1
	Fn4219(m, c, W)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4308(m, l0, c, d, mM)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	goto d
N:
	m.StepsLeft = b - 1
	mH = Fn4231(m, l0, l1, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	aL = l0
	aM = l1
	aN = c
	aO = mH
	goto t
M:
	m.StepsLeft = b - 1
	mF = Fn4230(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	aL = l0
	aM = l1
	aN = c
	aO = mF
	goto t
L:
	m.StepsLeft = b - 1
	mD = Fn4229(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	aL = l0
	aM = l1
	aN = c
	aO = mD
	goto t
a0:
	switch t - 512 {
	case 0:
		goto L
	case 1, 2:
		goto M
	case 3:
		goto N
	case 4:
		goto ae
	default:
	}
	if uint32(t-768) < 3 {
		goto ae
	}
	if t == 67 {
		goto O
	}
	if t == 256 {
		goto a4
	}
	if t != 550 {
		goto Q
	}
	goto P
ae:
	m.StepsLeft = b - 1
	Fn4282(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA == 0 {
		k = l0
		l = l1
		n = c
		goto d
	}
a:
	m.StepsLeft = b
	return 0
bT:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	mO = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mO)
	mP = *(*int32)(unsafe.Add(a, uint32(W)+8))
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	m.StepsLeft = b - 1
	an = Fn4203(m, mP, mQ, c+56)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	mS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if mS&64 != 0 {
		goto bU
	}
	fg = 262
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fg
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if mT != 0 {
		goto af
	}
	mU = *(*int32)(unsafe.Add(a, _consts[76]))
	if mU == 0 {
		goto af
	}
	fh = *(*int32)(unsafe.Add(a, uint32(W)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	if mV != 6 {
		goto ag
	}
	fi = fh + 16
	fj = 8401564
	if fi == fj {
		goto bW
	}
	bL = fi
	bM = fj
	bN = 6
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN == 0 {
		goto bY
	}
	bO = 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+uint32(_consts[51]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[51]))))
	if fk == fl {
		bL = bL + bO
		bM = bM + bO
		bN = bN - bO
		goto bX
	}
	bP = fk - fl
ah:
	if bP|base.B2i32(bK == 3) != 0 {
		goto ag
	}
	mY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4309(m, l0, d, an, 0, mY)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	goto d
bR:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if mK == 6 {
		goto bT
	}
	goto bS
bU:
	fg = 6
	goto bV
af:
	m.StepsLeft = b - 1
	e = Fn4417(m, an, 0)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, _consts[71]))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fS == 0 {
		goto bZ
	}
	b2 = fS
b0:
	b3 = *(*int32)(unsafe.Add(a, uint32(fR)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(b3+(nO|b2)<<2)))
	if fT == -1 {
		goto ai
	}
	b4 = fT + b3
	fU = *(*int32)(unsafe.Add(a, uint32(b4)+20))
	if fU == e {
		b6 = b4
		goto aj
	}
	aW = b4
	aX = fU
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if base.B2i32(aX == 0)|base.B2i32(nP != b2) != 0 {
		goto ak
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	nQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fV != nQ {
		goto ak
	}
	m.StepsLeft = b - 1
	nR = Fn6131(m, aX+16, e+16, fV)
	a = m.M
	b = m.StepsLeft
	if nR == 0 {
		b6 = aW
		goto aj
	}
ak:
	fW = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if fW == -1 {
		goto ai
	}
	b5 = fW + b3
	fX = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if fX != e {
		aW = b5
		aX = fX
		goto b1
	}
	b6 = b5
aj:
	aY = b6
b2:
	if aY == 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(aY)))
	if q == 0 {
		goto v
	}
	fY = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r != 6 {
		goto al
	}
	b7 = e + 16
	b8 = 8401564
	fZ = 6
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if f0 == f1 {
		goto b4
	}
	f3 = f0 - f1
b5:
	if f3|base.B2i32(bK == 3) != 0 {
		goto al
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4309(m, l0, d, e, q, nS)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f4&64 != 0 {
		ak = l0
		al = l1
		am = c
		goto i
	}
	nU = *(*int32)(unsafe.Add(a, uint32(e)))
	f5 = nU - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f5
	if f5 != 0 {
		ak = l0
		al = l1
		am = c
		goto i
	}
	if f4&128 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	ak = l0
	al = l1
	am = c
	goto i
ag:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	bQ = Fn4310(m, an)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	B = 0
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if m1 == 3 {
		ap = B
		aT = B
		aU = B
		goto w
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = 0
	bR = d + 12
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == fn {
		goto am
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(m2))))
	if base.B2i32(fo == 258)|base.B2i32(fo == 549) != 0 {
		goto am
	}
	aP = aP + 1
	bR = bR + 4
	goto b6
bW:
	bP = 0
	goto ah
bY:
	bP = 0
	goto ah
w:
	m.StepsLeft = b - 1
	aV = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	np = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+26)) = uint8(np)
	nq = 69
	*(*uint8)(unsafe.Add(a, uint32(aV)+24)) = uint8(nq)
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bQ
	fE = *(*int32)(unsafe.Add(a, _consts[46]))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+52))
	*(*int32)(unsafe.Add(a, uint32(fE)+52)) = fF + 4
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = fF
	m.StepsLeft = b - 1
	nr = Fn4291(m, l0, d, 0, fm)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if ap == 0 {
		k = l0
		l = l1
		n = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = fm
	m.StepsLeft = b - 1
	nt = Fn4241(m, 0)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	nv = *(*int32)(unsafe.Add(a, _consts[46]))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+60))
	m.StepsLeft = b - 1
	nx = Fn4313(m, 0, d, aT, ap)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	nz = 11252088
	nA = *(*int32)(unsafe.Add(a, _consts[46]))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+64))
	fG = 28
	fH = nB + aU*fG
	*(*int32)(unsafe.Add(a, uint32(fH)+8)) = nw
	fI = *(*int32)(unsafe.Add(a, _consts[46]))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+52))
	*(*int32)(unsafe.Add(a, uint32(fI)+52)) = fJ + 4
	*(*int32)(unsafe.Add(a, uint32(fH)+16)) = fJ
	nC = *(*int32)(unsafe.Add(a, _consts[46]))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+64))
	fK = nD + nx*fG
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(fK)+27)) = uint8(fL)
	fM = l0 + 8
	if fL == 1 {
		goto b7
	}
	nG = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = nG
b8:
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = fN
	fO = *(*int32)(unsafe.Add(a, _consts[46]))
	nH = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	fP = nH + nt*28
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+24)))
	if nI == 42 {
		goto b9
	}
	fQ = 8
ca:
	nJ = *(*int32)(unsafe.Add(a, uint32(fO)+60))
	*(*int32)(unsafe.Add(a, uint32(fP+fQ))) = nJ
	nK = 0
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(nK)
	k = l0
	l = l1
	n = c
	goto d
cb:
	fz = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(fz)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(fz)
	fA = *(*int32)(unsafe.Add(a, _consts[46]))
	nh = *(*int32)(unsafe.Add(a, uint32(fA)+120))
	b0 = nh + bQ<<4
	fB = *(*int32)(unsafe.Add(a, uint32(b0+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fB
	ni = *(*int32)(unsafe.Add(a, uint32(b0+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ni
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b1
	if fB&65280 != 0 {
		goto cc
	}
	fC = fA
cd:
	nl = *(*int32)(unsafe.Add(a, uint32(fC)+60))
	fD = 0
	m.StepsLeft = b - 1
	nm = Fn4182(m, fD, 208, c+56, fD)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	ap = bY
	aT = X
	aU = nl
	goto w
H:
	ap = 0
	aT = bZ
	aU = B
	goto w
ce:
	if uint32(aP) < uint32(fn) {
		bZ = B
		goto H
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if m3&1 != 0 {
		ap = B
		aT = B
		aU = B
		goto w
	}
	fp = *(*int32)(unsafe.Add(a, _consts[71]))
	m4 = *(*int32)(unsafe.Add(a, _consts[46]))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+120))
	J = *(*int32)(unsafe.Add(a, uint32(m5+bQ<<4+32)))
	fq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if fq == 0 {
		goto cf
	}
	bS = fq
cg:
	bT = *(*int32)(unsafe.Add(a, uint32(fp)+16))
	m8 = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(bT+(m8|bS)<<2)))
	if fr == -1 {
		goto an
	}
	bU = fr + bT
	fs = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	if fs == J {
		bW = bU
		goto ao
	}
	aQ = bU
	aR = fs
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if base.B2i32(aR == 0)|base.B2i32(m9 != bS) != 0 {
		goto ap
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	na = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if ft != na {
		goto ap
	}
	m.StepsLeft = b - 1
	nb = Fn6131(m, aR+16, J+16, ft)
	a = m.M
	b = m.StepsLeft
	if nb == 0 {
		bW = aQ
		goto ao
	}
ap:
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if fu == -1 {
		goto an
	}
	bV = fu + bT
	fv = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if fv != J {
		aQ = bV
		aR = fv
		goto ch
	}
	bW = bV
ao:
	bX = bW
ci:
	if bX == 0 {
		bZ = B
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(bX)))
	if l2 != 0 {
		goto k
	}
	nc = *(*int32)(unsafe.Add(a, _consts[75]))
	if nc != 0 {
		goto k
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if nd != 1 {
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(X)+60))
	if fw == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(aS) {
		goto k
	}
	ao = fw
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if fx == 0 {
		goto k
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if uint32(fy) < uint32(aS) {
		goto I
	}
	ne = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if uint32(aS) < uint32(ne) {
		goto I
	}
	if aS != fy {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	ng = Fn4319(m, fx)
	a = m.M
	b = m.StepsLeft
	if ng != -1 {
		bY = ao
		goto aq
	}
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	goto cm
am:
	goto ce
cf:
	m.StepsLeft = b - 1
	m6 = Fn4509(m, J)
	a = m.M
	b = m.StepsLeft
	m7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bS = m7
	goto cg
an:
	bX = 0
	goto ci
cn:
	if bY != 0 {
		goto cb
	}
	bZ = X
	goto H
aq:
	goto cn
k:
	bY = 0
	goto aq
I:
	ao = ao + 8
	goto cj
ck:
	nf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if nf&16384 != 0 {
		goto I
	}
	goto cl
cc:
	nj = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = nj + 1
	nk = *(*int32)(unsafe.Add(a, _consts[46]))
	fC = nk
	goto cd
b7:
	m.StepsLeft = b - 1
	nE = Fn4184(m, fM)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	fN = nE
	goto b8
b9:
	fQ = 4
	goto ca
co:
	if base.B2i32(bK == 3)|base.B2i32(f6 != 1) != 0 {
		goto l
	}
	n4 = *(*int32)(unsafe.Add(a, _consts[70]))
	if n4&2048 != 0 {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = 0
	cc = d + 12
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 == gb {
		goto ar
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(n5))))
	if base.B2i32(gc == 258)|base.B2i32(gc == 549) != 0 {
		goto ar
	}
	a0 = a0 + 1
	cc = cc + 4
	goto cp
v:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if nZ&64 != 0 {
		goto as
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(e)))
	ga = n0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ga
	if ga != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
as:
	n2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4308(m, l0, c, d, n2)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	goto d
bZ:
	m.StepsLeft = b - 1
	nM = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	nN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b2 = nN
	goto b0
ai:
	aY = 0
	goto b2
al:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if f6 != 1 {
		goto cq
	}
cr:
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	nW = *(*int32)(unsafe.Add(a, uint32(aZ)+100))
	f7 = 1
	ca = *(*int32)(unsafe.Add(a, _consts[70]))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if nX == f7 {
		goto cs
	}
	if ca&512 != 0 {
		cb = f7
		goto at
	}
	f8 = 0
	if ca&8192 == f8 {
		cb = f8
		goto at
	}
	nY = *(*int32)(unsafe.Add(a, uint32(q)+100))
	cb = base.B2i32(nY != nW)
at:
	f9 = cb
ct:
	if f9 == 0 {
		goto co
	}
	goto v
b4:
	b9 = 1
	f2 = fZ - b9
	if f2 != 0 {
		b7 = b7 + b9
		b8 = b8 + b9
		fZ = f2
		goto b3
	}
	f3 = 0
	goto b5
cq:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	if nV&2 == 0 {
		goto v
	}
	goto cr
cs:
	f9 = int32(uint32(ca&8) >> 3)
	goto ct
cu:
	if uint32(a0) < uint32(gb) {
		goto l
	}
	if r == 6 {
		goto cv
	}
	h = 0
	switch r - 3 {
	case 0:
		goto cw
	default:
		u = h
		x = h
		y = A
		goto g
	case 4:
		goto cx
	case 5:
		goto cy
	case 6:
		goto cz
	case 7:
		goto cA
	case 8:
		goto cB
	case 11:
		goto cC
	case 17:
		goto cD
	}
cE:
	goto cu
ar:
	goto cE
cF:
	vz = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if vz != 8746397786915696233 {
		u = h
		x = h
		y = A
		goto g
	}
	F = -1
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p9 - 2 {
	case 0:
		a9 = 0
		goto J
	case 1:
		goto cG
	default:
		f = F
		goto b
	}
cC:
	dk = e + 16
	dl = 8514239
	io = 14
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if ip == iq {
		goto cI
	}
	is = ip - iq
cJ:
	if is != 0 {
		u = h
		x = h
		y = A
		goto g
	}
	it = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if it == 0 {
		goto c
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4317(m, p1, it-1, e)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	a8 = 1
	dn = d + 16
	do = 48
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(a8) < uint32(p3) {
		goto cL
	}
	ix = 0
	m.StepsLeft = b - 1
	p7 = Fn4182(m, l0, 60, ix, ix)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto e
cD:
	db = e + 16
	dc = 8393592
	h3 = 20
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if h4 == h5 {
		goto cN
	}
	h7 = h4 - h5
cO:
	if h7 != 0 {
		u = h
		x = h
		y = A
		goto g
	}
	pl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pl != 2 {
		f = -1
		goto b
	}
	h8 = 0
	pm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4317(m, pm, h8, e)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	po = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if po != 516 {
		as = K
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if pp != 64 {
		as = K
		goto o
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+16)))
	if pq != 6 {
		as = K
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if pr != 128 {
		as = K
		goto o
	}
	ps = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+2)))
	m.StepsLeft = b - 1
	v = Fn4203(m, ps, pt, c+31)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	pv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if pv != 11 {
		goto h
	}
	h9 = v + 16
	ia = 8494949
	if h9 == ia {
		goto cP
	}
	de = h9
	df = ia
	dg = 11
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dg == 0 {
		goto cR
	}
	dh = 1
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(px)+uint32(_consts[51]))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(pw)+uint32(_consts[51]))))
	if ib == ic {
		de = de + dh
		df = df + dh
		dg = dg - dh
		goto cQ
	}
	di = ib - ic
au:
	if di != 0 {
		goto h
	}
	id = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a6 = 0
	dj = L + 12
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == id {
		goto av
	}
	py = *(*int32)(unsafe.Add(a, uint32(dj)))
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(py))))
	if base.B2i32(ie == 258)|base.B2i32(ie == 549) != 0 {
		goto av
	}
	a6 = a6 + 1
	dj = dj + 4
	goto cS
cw:
	hS = e + 16
	c5 = hS
	c6 = 8440225
	hT = 3
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if hU == hV {
		goto cU
	}
	hX = hU - hV
cV:
	if hX|l2 == 0 {
		goto cW
	}
	c8 = hS
	c9 = 8496155
	hY = 3
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if hZ == h0 {
		goto cY
	}
	h2 = hZ - h0
cZ:
	if h2|l2 != 0 {
		u = h
		x = h
		y = A
		goto g
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pd != 1 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if pe != 64 {
		goto c
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+16)))
	if pf != 6 {
		goto c
	}
	pg = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+12))
	if ph != 1 {
		goto c
	}
	pi = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pi)
	pj = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(pj)+16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pk
	goto e
c0:
	cY = aq
	cZ = 8506707
	hx = 7
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if hy == hz {
		goto c2
	}
	hB = hy - hz
c3:
	if hB != 0 {
		goto c4
	}
	oI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oI != 1 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	if oJ != 64 {
		goto c
	}
	hC = c1 + 8
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+16)))
	if oK == 6 {
		goto c5
	}
	m.StepsLeft = b - 1
	oN = Fn4361(m, hC)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	i = oN
aw:
	hD = i + 16
	hE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c2 = hE
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c2 == 0 {
		goto c7
	}
	hF = c2 - 1
	hG = hF + hD
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	if oP != 92 {
		c2 = hF
		goto c6
	}
	hH = hG
c8:
	if hH == 0 {
		goto c9
	}
da:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if oR&64 != 0 {
		goto c
	}
	oS = *(*int32)(unsafe.Add(a, uint32(i)))
	hL = oS - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = hL
	if hL != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	goto c
db:
	cV = a1
	cW = 8465261
	hr = 6
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if hs == ht {
		goto dd
	}
	hv = hs - ht
de:
	if hv != 0 {
		goto df
	}
	m.StepsLeft = b - 1
	oG = Fn4316(m, l0, d, 6)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	f = oG
	goto b
ax:
	m.StepsLeft = b - 1
	oE = Fn4316(m, l0, d, 5)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	f = oE
	goto b
dg:
	vy = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if vy != 7809653471060126822 {
		goto cF
	}
	goto ax
dh:
	cS = gU
	cT = 8465301
	hm = 9
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if hn == ho {
		goto dj
	}
	hq = hn - ho
dk:
	if hq == 0 {
		goto ax
	}
	u = 0
	x = 1
	y = A
	goto g
dl:
	cM = a1
	cN = 8403115
	hc = 6
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if hd == he {
		goto dn
	}
	hg = hd - he
do:
	if hg == 0 {
		goto E
	}
	cP = a1
	cQ = 8465245
	hh = 6
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if hi == hj {
		goto dq
	}
	hl = hi - hj
dr:
	if hl != 0 {
		goto db
	}
	m.StepsLeft = b - 1
	oC = Fn4316(m, l0, d, 4)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	f = oC
	goto b
cv:
	a1 = e + 16
	cd = a1
	ce = 8460301
	gd = 6
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if ge == gf {
		goto dt
	}
	gh = ge - gf
du:
	if gh != 0 {
		goto dl
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n6 != 1 {
		f = -1
		goto b
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4219(m, c+56, n7)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if n9 != 1 {
		goto ay
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if oa != 6 {
		goto ay
	}
	ob = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ob)
	cg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	oc = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oc
	a2 = 0
	od = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if od == a2 {
		f = a2
		goto b
	}
	oe = *(*int32)(unsafe.Add(a, uint32(cg)))
	gi = oe - 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gi
	if gi != 0 {
		f = a2
		goto b
	}
	of = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4610(m, of)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	f = a2
	goto b
dt:
	cf = 1
	gg = gd - cf
	if gg != 0 {
		cd = cd + cf
		ce = ce + cf
		gd = gg
		goto ds
	}
	gh = 0
	goto du
ay:
	gj = 0
	m.StepsLeft = b - 1
	oh = Fn4235(m, l0, 121, c+56, gj)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	f = gj
	goto b
dv:
	cG = aq
	cH = 8470789
	g2 = 7
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if g3 == g4 {
		goto dx
	}
	g6 = g3 - g4
dy:
	if g6 == 0 {
		goto E
	}
	cJ = aq
	cK = 8465293
	g7 = 7
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if g8 == g9 {
		goto dA
	}
	hb = g8 - g9
dB:
	if hb != 0 {
		goto c0
	}
	m.StepsLeft = b - 1
	oA = Fn4316(m, l0, d, 18)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	f = oA
	goto b
dC:
	gU = e + 16
	cD = gU
	cE = 8445381
	gV = 9
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if gW == gX {
		goto dE
	}
	gZ = gW - gX
dF:
	if gZ != 0 {
		goto dh
	}
	ov = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ov != 1 {
		f = -1
		goto b
	}
	g0 = c + 56
	ow = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4219(m, g0, ow)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	g1 = 0
	m.StepsLeft = b - 1
	oy = Fn4235(m, l0, 123, g0, g1)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(oy)+16)) = 124
	f = g1
	goto b
cB:
	cA = e + 16
	cB = 8493100
	gP = 11
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gQ == gR {
		goto dH
	}
	gT = gQ - gR
dI:
	if gT != 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	ot = Fn4315(m, l0, d, 9)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	f = ot
	goto b
dK:
	cx = cq
	cy = 8408501
	gK = 9
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if gL == gM {
		goto dM
	}
	gO = gL - gM
dN:
	if gO != 0 {
		goto dC
	}
	m.StepsLeft = b - 1
	or = Fn4315(m, l0, d, 8)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	f = or
	goto b
cy:
	vw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if vw == 8386106492505256809 {
		goto T
	}
	vx = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if vx != 8746397786915697513 {
		goto dg
	}
	m.StepsLeft = b - 1
	op = Fn4315(m, l0, d, 7)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	f = op
	goto b
cz:
	cq = e + 16
	cr = cq
	cs = 8488693
	gA = 9
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if gB == gC {
		goto dP
	}
	gE = gB - gC
dQ:
	if gE == 0 {
		goto T
	}
	cu = cq
	cv = 8471545
	gF = 9
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if gG == gH {
		goto dS
	}
	gJ = gG - gH
dT:
	if gJ != 0 {
		goto dK
	}
	m.StepsLeft = b - 1
	on = Fn4315(m, l0, d, 6)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	f = on
	goto b
cA:
	cn = e + 16
	co = 8443093
	gv = 10
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if gw == gx {
		goto dV
	}
	gz = gw - gx
dW:
	if gz != 0 {
		u = h
		x = h
		y = A
		goto g
	}
	goto E
cx:
	aq = e + 16
	ch = aq
	ci = 8463849
	gk = 7
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if gl == gm {
		goto dY
	}
	gp = gl - gm
dZ:
	if gp == 0 {
		goto d0
	}
	ck = aq
	cl = 8463369
	gq = 7
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if gr == gs {
		goto d2
	}
	gu = gr - gs
d3:
	if gu != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	ol = Fn4315(m, l0, d, 18)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	f = ol
	goto b
dY:
	cj = 1
	gn = gk - cj
	if gn != 0 {
		ch = ch + cj
		ci = ci + cj
		gk = gn
		goto dX
	}
	gp = 0
	goto dZ
d0:
	m.StepsLeft = b - 1
	oj = Fn4315(m, l0, d, 1)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	f = oj
	goto b
d2:
	cm = 1
	gt = gq - cm
	if gt != 0 {
		ck = ck + cm
		cl = cl + cm
		gq = gt
		goto d1
	}
	gu = 0
	goto d3
dV:
	cp = 1
	gy = gv - cp
	if gy != 0 {
		cn = cn + cp
		co = co + cp
		gv = gy
		goto dU
	}
	gz = 0
	goto dW
dP:
	ct = 1
	gD = gA - ct
	if gD != 0 {
		cr = cr + ct
		cs = cs + ct
		gA = gD
		goto dO
	}
	gE = 0
	goto dQ
dS:
	cw = 1
	gI = gF - cw
	if gI != 0 {
		cu = cu + cw
		cv = cv + cw
		gF = gI
		goto dR
	}
	gJ = 0
	goto dT
dM:
	cz = 1
	gN = gK - cz
	if gN != 0 {
		cx = cx + cz
		cy = cy + cz
		gK = gN
		goto dL
	}
	gO = 0
	goto dN
dH:
	cC = 1
	gS = gP - cC
	if gS != 0 {
		cA = cA + cC
		cB = cB + cC
		gP = gS
		goto dG
	}
	gT = 0
	goto dI
dJ:
	u = h
	x = h
	y = 1
	goto g
dE:
	cF = 1
	gY = gV - cF
	if gY != 0 {
		cD = cD + cF
		cE = cE + cF
		gV = gY
		goto dD
	}
	gZ = 0
	goto dF
dx:
	cI = 1
	g5 = g2 - cI
	if g5 != 0 {
		cG = cG + cI
		cH = cH + cI
		g2 = g5
		goto dw
	}
	g6 = 0
	goto dy
dA:
	cL = 1
	ha = g7 - cL
	if ha != 0 {
		cJ = cJ + cL
		cK = cK + cL
		g7 = ha
		goto dz
	}
	hb = 0
	goto dB
dn:
	cO = 1
	hf = hc - cO
	if hf != 0 {
		cM = cM + cO
		cN = cN + cO
		hc = hf
		goto dm
	}
	hg = 0
	goto do
dq:
	cR = 1
	hk = hh - cR
	if hk != 0 {
		cP = cP + cR
		cQ = cQ + cR
		hh = hk
		goto dp
	}
	hl = 0
	goto dr
dj:
	cU = 1
	hp = hm - cU
	if hp != 0 {
		cS = cS + cU
		cT = cT + cU
		hm = hp
		goto di
	}
	hq = 0
	goto dk
dd:
	cX = 1
	hu = hr - cX
	if hu != 0 {
		cV = cV + cX
		cW = cW + cX
		hr = hu
		goto dc
	}
	hv = 0
	goto de
df:
	hw = 0
	u = hw
	x = hw
	y = A
	goto g
c2:
	c0 = 1
	hA = hx - c0
	if hA != 0 {
		cY = cY + c0
		cZ = cZ + c0
		hx = hA
		goto c1
	}
	hB = 0
	goto c3
c4:
	u = 1
	x = h
	y = A
	goto g
c5:
	ar = *(*int32)(unsafe.Add(a, uint32(hC)))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if oL&64 != 0 {
		i = ar
		goto aw
	}
	oM = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = oM + 1
	i = ar
	goto aw
d4:
	hM = l0 + 8
	m.StepsLeft = b - 1
	oU = Fn4199(m, hM, i, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if oU != 0 {
		goto d5
	}
	hO = 0
	m.StepsLeft = b - 1
	c4 = Fn4235(m, l0, 122, hO, hO)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	o2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c4)+25)) = uint8(o2)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	o3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if o3&64 != 0 {
		goto d6
	}
	hP = 262
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hP
	m.StepsLeft = b - 1
	o4 = Fn4184(m, c+56)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = o4
	hQ = *(*int32)(unsafe.Add(a, _consts[46]))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+52))
	*(*int32)(unsafe.Add(a, uint32(hQ)+52)) = hR + 4
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = hR
	goto e
c7:
	hH = 0
	goto c8
c9:
	c3 = hE
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c3 == 0 {
		goto d9
	}
	hI = c3 - 1
	hJ = hI + hD
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if oQ != 58 {
		c3 = hI
		goto d8
	}
	hK = hJ
ea:
	if hK == 0 {
		goto d4
	}
	goto da
d9:
	hK = 0
	goto ea
d5:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if oW&64 != 0 {
		goto az
	}
	oX = *(*int32)(unsafe.Add(a, uint32(i)))
	hN = oX - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = hN
	if hN != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
az:
	m.StepsLeft = b - 1
	Fn4337(m, hM)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	o0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o0)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	goto e
d6:
	hP = 6
	goto d7
cU:
	c7 = 1
	hW = hT - c7
	if hW != 0 {
		c5 = c5 + c7
		c6 = c6 + c7
		hT = hW
		goto cT
	}
	hX = 0
	goto cV
cW:
	o6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o6 != 1 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if o7 != 64 {
		goto c
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	if o8 != 4 {
		goto c
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 255 < uint32(o9) {
		goto c
	}
	pa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pa)
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb<<2)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pc
	goto e
cY:
	da = 1
	h1 = hY - da
	if h1 != 0 {
		c8 = c8 + da
		c9 = c9 + da
		hY = h1
		goto cX
	}
	h2 = 0
	goto cZ
cN:
	dd = 1
	h6 = h3 - dd
	if h6 != 0 {
		db = db + dd
		dc = dc + dd
		h3 = h6
		goto cM
	}
	h7 = 0
	goto cO
o:
	il = c + 56
	m.StepsLeft = b - 1
	Fn4219(m, il, as)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	im = 0
	m.StepsLeft = b - 1
	pU = Fn4182(m, im, 119, il, im)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pW = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = 199
	*(*uint8)(unsafe.Add(a, uint32(pW)+24)) = uint8(pY)
	in = 0
	m.StepsLeft = b - 1
	pZ = Fn4182(m, l0, 60, in, in)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(pZ)+16)) = 1
	f = h8
	goto b
h:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if pP&64 != 0 {
		goto aA
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(v)))
	ik = pQ - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ik
	if ik != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn4610(m, v)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
aA:
	pS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = pS
	goto o
cP:
	di = 0
	goto au
cR:
	di = 0
	goto au
eb:
	if uint32(a6) < uint32(id) {
		goto h
	}
	pz = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if pz != 3 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if pA != 64 {
		goto h
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	if pB != 4 {
		goto h
	}
	pC = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if pC < 0 {
		goto h
	}
	ig = c + 56
	pD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	Fn4219(m, ig, pD)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	ih = c + 32
	pF = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	Fn4219(m, ih, pF)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pH = Fn4182(m, 0, 119, ig, ih)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(pH)+16)) = pJ
	ii = 0
	m.StepsLeft = b - 1
	pK = Fn4182(m, l0, 60, ii, ii)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if pM&64 != 0 {
		goto m
	}
	pN = *(*int32)(unsafe.Add(a, uint32(v)))
	ij = pN - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ij
	if ij != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, v)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	goto m
av:
	goto eb
cI:
	dm = 1
	ir = io - dm
	if ir != 0 {
		dk = dk + dm
		dl = dl + dm
		io = ir
		goto cH
	}
	is = 0
	goto cJ
cL:
	iu = c + 56
	p4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	m.StepsLeft = b - 1
	Fn4219(m, iu, p4)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	iv = 0
	m.StepsLeft = b - 1
	iw = Fn4182(m, iv, 120, iu, iv)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iw)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(iw)+8)) = a8
	a8 = a8 + 1
	dn = dn + 4
	do = do + 16
	goto cK
J:
	iE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(iE))))
	if qq != 129 {
		f = F
		goto b
	}
	m.StepsLeft = b - 1
	qr = Fn4196(m, c - -64, iE)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if qr == 0 {
		f = F
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	iF = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if iF == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	at = Fn4431(m, iF)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	qu = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	iG = qu<<1&8 ^ 24
	iH = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if a9 != 0 {
		goto bi
	}
	au = iH
	dq = iI
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 0 {
		goto X
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	if iJ != 6 {
		goto ed
	}
	ba = *(*int32)(unsafe.Add(a, uint32(au)))
	qv = int32(*(*int8)(unsafe.Add(a, uint32(ba)+16)))
	if qv <= 57 {
		goto ee
	}
	iK = ba
ef:
	m.StepsLeft = b - 1
	qA = Fn4452(m, at, iK, c+32)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
eg:
	au = au + iG
	dq = dq - 1
	goto ec
cG:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(dp))))
	if iy != 257 {
		goto eh
	}
	iz = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	qc = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	qd = int32(*(*uint16)(unsafe.Add(a, uint32(iz)+2)))
	m.StepsLeft = b - 1
	G = Fn4198(m, qc, qd, c+32)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	m.StepsLeft = b - 1
	qg = Fn4199(m, c+56, G, qf)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	qi = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iA = qi & 64
	if qg == 0 {
		goto ei
	}
	if iA != 0 {
		goto aB
	}
	ql = *(*int32)(unsafe.Add(a, uint32(G)))
	iC = ql - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = iC
	if iC != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn4610(m, G)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
aB:
	iD = c + 56
	m.StepsLeft = b - 1
	qn = Fn4375(m, iD)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, iD)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	a9 = qn
	goto J
eh:
	if iy != 64 {
		f = F
		goto b
	}
	m.StepsLeft = b - 1
	qa = Fn4375(m, dp+8)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	a9 = qa
	goto J
ei:
	if iA != 0 {
		f = F
		goto b
	}
	qj = *(*int32)(unsafe.Add(a, uint32(G)))
	iB = qj - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = iB
	if iB != 0 {
		f = F
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, G)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	f = F
	goto b
ed:
	if iJ == 0 {
		goto eg
	}
	goto F
ee:
	qw = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	av = 0
	m.StepsLeft = b - 1
	qx = Fn4343(m, ba+16, qw, av, av, av, av, av)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	if qx != 0 {
		goto F
	}
	qz = *(*int32)(unsafe.Add(a, uint32(au)))
	iK = qz
	goto ef
bA:
	iN = 1
	goto bB
bC:
	dv = 0
	bc = 11252160
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == 0 {
		bd = dv
		goto x
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	if iP&16 != 0 {
		bd = dv
		goto x
	}
	qK = *(*int32)(unsafe.Add(a, uint32(iO)+12))
	if qK != 0 {
		goto ek
	}
	if iP&4194304 == 0 {
		bd = dv
		goto x
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bc)))
	bc = qL
	goto ej
aC:
	iR = *(*int32)(unsafe.Add(a, _consts[46]))
	qP = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	*(*int32)(unsafe.Add(a, uint32(iR)+4)) = qP | 131072
	goto Z
el:
	if bd != 0 {
		goto em
	}
	iQ = 0
	m.StepsLeft = b - 1
	qN = Fn4182(m, c+56, 184, iQ, iQ)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	goto aC
x:
	goto el
ek:
	bd = 1
	goto x
em:
	qM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(qM)
	goto aC
bD:
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	qT = qS | 32768
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(qT)
	goto bE
bF:
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if qY != 6 {
		goto bo
	}
	qZ = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+26)) = uint8(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	q1 = Fn4263(m, q0)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = q1
	iV = *(*int32)(unsafe.Add(a, _consts[46]))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+52))
	*(*int32)(unsafe.Add(a, uint32(iV)+52)) = iW + 8
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = iW
	goto bG
bH:
	q7 = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	iZ = base.B2i32(q7 != 0)
	goto bI
bJ:
	m.StepsLeft = b - 1
	rc = Fn4509(m, N)
	a = m.M
	b = m.StepsLeft
	rd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dz = rd
	goto bK
ab:
	dE = 0
	goto bM
bN:
	i8 = i7
	goto bO
bP:
	i9 = 20
	goto bQ
br:
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+2)))
	rv = ru | 32768
	*(*uint16)(unsafe.Add(a, uint32(bg)+2)) = uint16(rv)
	goto bs
bt:
	jb = 11
	m.StepsLeft = b - 1
	rB = Fn4385(m, ja+16, jb, 8408287, jb)
	a = m.M
	b = m.StepsLeft
	jc = rB
	goto bu
p:
	p = 0
	goto f
bv:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+25)))
	if rH == 1 {
		goto en
	}
eo:
	*(*uint8)(unsafe.Add(a, uint32(o)+26)) = uint8(jd)
	rI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = rI
	goto p
en:
	je = *(*int32)(unsafe.Add(a, _consts[46]))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+52))
	*(*int32)(unsafe.Add(a, uint32(je)+52)) = jf + 4
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jf
	goto eo
aD:
	jE = dV + 40
	r9 = *(*int32)(unsafe.Add(a, uint32(jD)+120))
	sa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	O = *(*int32)(unsafe.Add(a, uint32(r9+sa<<4)+16))
	jF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if jF == 0 {
		goto ep
	}
	dW = jF
eq:
	dX = *(*int32)(unsafe.Add(a, uint32(jE)+16))
	sd = *(*int32)(unsafe.Add(a, uint32(jE)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(dX+(sd|dW)<<2)))
	if jG == -1 {
		goto aE
	}
	dY = jG + dX
	jH = *(*int32)(unsafe.Add(a, uint32(dY)+20))
	if jH == O {
		d0 = dY
		goto aF
	}
	bj = dY
	bk = jH
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	se = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if base.B2i32(bk == 0)|base.B2i32(se != dW) != 0 {
		goto aG
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	sf = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if jI != sf {
		goto aG
	}
	m.StepsLeft = b - 1
	sg = Fn6131(m, bk+16, O+16, jI)
	a = m.M
	b = m.StepsLeft
	if sg == 0 {
		d0 = bj
		goto aF
	}
aG:
	jJ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if jJ == -1 {
		goto aE
	}
	dZ = jJ + dX
	jK = *(*int32)(unsafe.Add(a, uint32(dZ)+20))
	if jK != O {
		bj = dZ
		bk = jK
		goto er
	}
	d0 = dZ
aF:
	d1 = d0
es:
	if d1 == 0 {
		p = w
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d1)))
	jL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if jL&1 != 0 {
		p = P
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[47]))
	if dV == ay {
		p = P
		goto f
	}
	if jL&4 != 0 {
		goto p
	}
	sh = *(*int32)(unsafe.Add(a, uint32(P)+12))
	si = int32(*(*uint8)(unsafe.Add(a, uint32(sh)+16)))
	if si&8 == 0 {
		goto p
	}
	if ay != 0 {
		goto et
	}
eu:
	jM = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if jM != 0 {
		goto ev
	}
	jN = P
ew:
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+12))
	bl = jO
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl == 0 {
		goto ey
	}
	if ay != bl {
		goto ez
	}
	jQ = 1
eA:
	if jQ != 0 {
		p = P
		goto f
	}
	goto p
aH:
	jC = *(*int32)(unsafe.Add(a, _consts[47]))
	if jC == 0 {
		p = w
		goto f
	}
	r8 = *(*int32)(unsafe.Add(a, _consts[46]))
	jD = r8
	dV = jC
	goto aD
bw:
	r4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if r4&15 != 1 {
		p = w
		goto f
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[46]))
	if dT == dS {
		dU = dS
		goto aI
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+6)))
	if r5&64 != 0 {
		dU = dS
		goto aI
	}
	jA = *(*int32)(unsafe.Add(a, _consts[47]))
	if jA == 0 {
		goto eB
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+16)))
	dU = base.B2i32(r7&2 == 0)
aI:
	jB = dU
eC:
	if jB == 0 {
		p = w
		goto f
	}
	goto aH
bx:
	ji = *(*int32)(unsafe.Add(a, _consts[78]))
	rP = *(*int32)(unsafe.Add(a, _consts[46]))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+120))
	rR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = *(*int32)(unsafe.Add(a, uint32(rQ+rR<<4)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if jj == 0 {
		goto eD
	}
	dG = jj
eE:
	dH = *(*int32)(unsafe.Add(a, uint32(ji)+16))
	rU = *(*int32)(unsafe.Add(a, uint32(ji)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(dH+(rU|dG)<<2)))
	if jk == -1 {
		goto aJ
	}
	dI = jk + dH
	jl = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	if jl == C {
		dK = dI
		goto aK
	}
	bh = dI
	bi = jl
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if base.B2i32(bi == 0)|base.B2i32(rV != dG) != 0 {
		goto aL
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	rW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if jm != rW {
		goto aL
	}
	m.StepsLeft = b - 1
	rX = Fn6131(m, bi+16, C+16, jm)
	a = m.M
	b = m.StepsLeft
	if rX == 0 {
		dK = bh
		goto aK
	}
aL:
	jn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if jn == -1 {
		goto aJ
	}
	dJ = jn + dH
	jo = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	if jo != C {
		bh = dJ
		bi = jo
		goto eF
	}
	dK = dJ
aK:
	dL = dK
eG:
	if dL != 0 {
		goto eH
	}
	jt = *(*int32)(unsafe.Add(a, _consts[47]))
	if jt == 0 {
		p = w
		goto f
	}
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(ju)+12))
	r1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ab != r1 {
		p = w
		goto f
	}
	jv = 16
	jw = ju + jv
	jx = C + jv
	if jw == jx {
		goto eI
	}
	dN = jw
	dO = jx
	dP = ab
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP == 0 {
		goto eK
	}
	dQ = 1
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(r3)+uint32(_consts[51]))))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(r2)+uint32(_consts[51]))))
	if jy == jz {
		dN = dN + dQ
		dO = dO + dQ
		dP = dP - dQ
		goto eJ
	}
	dR = jy - jz
aM:
	if dR == 0 {
		goto aH
	}
	p = w
	goto f
eD:
	m.StepsLeft = b - 1
	rS = Fn4509(m, C)
	a = m.M
	b = m.StepsLeft
	rT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dG = rT
	goto eE
aJ:
	dL = 0
	goto eG
eH:
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	jp = *(*int32)(unsafe.Add(a, _consts[46]))
	rY = *(*int32)(unsafe.Add(a, uint32(jp)+100))
	jq = *(*int32)(unsafe.Add(a, _consts[70]))
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if rZ == 1 {
		goto eL
	}
	if jq&8192 != 0 {
		goto eM
	}
	jr = 0
eN:
	js = jr
eO:
	if js == 0 {
		jD = jp
		dV = dM
		goto aD
	}
	p = w
	goto f
eL:
	js = int32(uint32(jq&16) >> 4)
	goto eO
eM:
	r0 = *(*int32)(unsafe.Add(a, uint32(dM)+316))
	jr = base.B2i32(r0 != rY)
	goto eN
eI:
	dR = 0
	goto aM
eK:
	dR = base.B2i32(uint32(ab) < uint32(ab)) - base.B2i32(uint32(ab) < uint32(ab))
	goto aM
eB:
	r6 = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	jB = base.B2i32(r6 != 0)
	goto eC
ep:
	m.StepsLeft = b - 1
	sb = Fn4509(m, O)
	a = m.M
	b = m.StepsLeft
	sc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dW = sc
	goto eq
aE:
	d1 = 0
	goto es
et:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if sj&8 == 0 {
		goto p
	}
	goto eu
ev:
	jN = jM
	goto ew
ez:
	sl = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	bl = sl
	goto ex
ey:
	az = ay
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = 0
	if base.B2i32(az == jP)|base.B2i32(jO == az) != 0 {
		jQ = base.B2i32(az != jP)
		goto eA
	}
	sk = *(*int32)(unsafe.Add(a, uint32(az)+8))
	az = sk
	goto eP
by:
	jR = 20
	goto bz
bp:
	jS = base.B2i32(uint32(l2) <= 5)
	goto bq
G:
	aA = aA + iG
	d2 = d2 - 1
	goto bj
bk:
	sy = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.StepsLeft = b - 1
	sz = Fn4462(m, at, sy, c+32)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	goto G
bl:
	sv = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.StepsLeft = b - 1
	sw = Fn4452(m, at, sv, c+32)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	goto G
V:
	if x == 0 {
		goto aN
	}
	ef = e + 16
	eg = 8415472
	kd = 9
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if ke == kf {
		goto eR
	}
	kh = ke - kf
eS:
	if kh != 0 {
		goto aN
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ki == 0 {
		goto eT
	}
	if ki != 1 {
		goto c
	}
	kk = c + 56
	sS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4219(m, kk, sS)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sU = Fn4235(m, l0, 191, kk, 0)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	goto e
bb:
	jV = 16
	d4 = 0
	if r == d4 {
		d8 = d4
		goto aO
	}
	d5 = e + jV
	d6 = d3 + jV
	jW = r
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if jX == jY {
		goto eV
	}
	d8 = jX - jY
aO:
	if d8 == 0 {
		goto U
	}
	goto bc
eV:
	d7 = 1
	jZ = jW - d7
	if jZ != 0 {
		d5 = d5 + d7
		d6 = d6 + d7
		jW = jZ
		goto eU
	}
	d8 = d4
	goto aO
be:
	eb = 1
	j3 = j0 - eb
	if j3 != 0 {
		d9 = d9 + eb
		ea = ea + eb
		j0 = j3
		goto bd
	}
	j4 = 0
	goto bf
bg:
	ec = e + 16
	ed = 8475133
	j7 = 6
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if j8 == j9 {
		goto eX
	}
	kb = j8 - j9
eY:
	kc = kb
	goto bh
eX:
	ee = 1
	ka = j7 - ee
	if ka != 0 {
		ec = ec + ee
		ed = ed + ee
		j7 = ka
		goto eW
	}
	kb = 0
	goto eY
aN:
	if r != 16 {
		goto aP
	}
	kl = 16
	ei = e + kl
	ej = 8415531
	km = kl
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if kn == ko {
		goto e0
	}
	kq = kn - ko
e1:
	if kq != 0 {
		goto aP
	}
	sW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if sW != 0 {
		goto c
	}
	kr = 0
	m.StepsLeft = b - 1
	sX = Fn4235(m, l0, 192, kr, kr)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	goto e
eR:
	eh = 1
	kg = kd - eh
	if kg != 0 {
		ef = ef + eh
		eg = eg + eh
		kd = kg
		goto eQ
	}
	kh = 0
	goto eS
eT:
	kj = 0
	m.StepsLeft = b - 1
	sQ = Fn4235(m, l0, 191, kj, kj)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	goto e
aP:
	if u == 0 {
		goto aQ
	}
	el = e + 16
	em = 8482945
	ks = 7
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if kt == ku {
		goto e3
	}
	kw = kt - ku
e4:
	if kw != 0 {
		goto aQ
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if sZ != 1 {
		f = -1
		goto b
	}
	kx = c + 56
	s0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4219(m, kx, s0)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	ky = 0
	m.StepsLeft = b - 1
	s2 = Fn4235(m, l0, 193, kx, ky)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	f = ky
	goto b
e0:
	ek = 1
	kp = km - ek
	if kp != 0 {
		ei = ei + ek
		ej = ej + ek
		km = kp
		goto eZ
	}
	kq = 0
	goto e1
aQ:
	if r == 13 {
		goto e5
	}
	if y != 0 {
		goto e6
	}
	if r != 16 {
		goto y
	}
	k0 = 16
	eE = e + k0
	eF = 8412353
	k1 = k0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if k2 == k3 {
		goto e8
	}
	k5 = k2 - k3
e9:
	if k5 != 0 {
		goto y
	}
	tD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tD != 2 {
		f = -1
		goto b
	}
	k6 = c + 32
	tE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4219(m, k6, tE)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	k7 = c + 56
	tG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn4219(m, k7, tG)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tI = Fn4235(m, l0, 194, k6, k7)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	goto m
e3:
	en = 1
	kv = ks - en
	if kv != 0 {
		el = el + en
		em = em + en
		ks = kv
		goto e2
	}
	kw = 0
	goto e4
y:
	if u == 0 {
		goto aR
	}
	eH = e + 16
	eI = 8474769
	k8 = 7
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if k9 == la {
		goto fb
	}
	lc = k9 - la
fc:
	if lc != 0 {
		goto aR
	}
	tK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tK == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4191(m, d+12)
	a = m.M
	b = m.StepsLeft
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if tM != 64 {
		goto c
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+16)))
	if tN != 6 {
		goto c
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(ld)+12))
	if 255 < uint32(eK) {
		goto c
	}
	le = ld + 16
	lf = le + eK
	z = le
	Q = 0
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = lf - z
	bp = 0
	if base.B2i32(z&3 == bp)|base.B2i32(I == bp) == bp {
		goto fe
	}
	R = z
	S = I
	aB = base.B2i32(I != bp)
z:
	if aB == 0 {
		goto aS
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(37 == tS)|base.B2i32(uint32(S) < 4) == 0 {
		goto ff
	}
	lo = R
	eR = S
fg:
	if eR == 0 {
		goto aS
	}
	ac = lo
	ad = eR
q:
	bx = ac
	lp = ad
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if 37 == tU {
		goto fi
	}
	lq = 1
	lr = lp - lq
	if lr != 0 {
		bx = bx + lq
		lp = lr
		goto fh
	}
aS:
	by = 0
fj:
	if by != 0 {
		goto fk
	}
	tV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != tV-1 {
		goto c
	}
	if eK == 0 {
		goto fl
	}
	if Q != 0 {
		goto fm
	}
	ae = 0
fn:
	eT = d + 16
	eU = ae
	eV = Q
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eV == 0 {
		goto fp
	}
	uU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.StepsLeft = b - 1
	Fn4219(m, eU, uU)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	eT = eT + 4
	eU = eU + 24
	eV = eV - 1
	goto fo
e5:
	kz = e + 16
	eo = kz
	ep = 8420981
	kA = 13
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if kB == kC {
		goto fr
	}
	kE = kB - kC
fs:
	if kE == 0 {
		goto ft
	}
	er = kz
	es = 8420967
	kG = 13
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if kH == kI {
		goto fv
	}
	kK = kH - kI
fw:
	if kK != 0 {
		goto y
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if s8 == 0 {
		goto c
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s9 != 0 {
		goto c
	}
	kL = 0
	m.StepsLeft = b - 1
	ta = Fn4235(m, l0, 172, kL, kL)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto e
fr:
	eq = 1
	kD = kA - eq
	if kD != 0 {
		eo = eo + eq
		ep = ep + eq
		kA = kD
		goto fq
	}
	kE = 0
	goto fs
ft:
	s4 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if s4 == 0 {
		goto c
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s5 != 0 {
		goto c
	}
	kF = 0
	m.StepsLeft = b - 1
	s6 = Fn4235(m, l0, 171, kF, kF)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	goto e
fv:
	et = 1
	kJ = kG - et
	if kJ != 0 {
		er = er + et
		es = es + et
		kG = kJ
		goto fu
	}
	kK = 0
	goto fw
e6:
	eu = e + 16
	ev = 8494949
	kM = 11
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if kN == kO {
		goto fy
	}
	kQ = kN - kO
fz:
	if kQ != 0 {
		goto y
	}
	tc = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if tc == 0 {
		goto c
	}
	td = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if td != 2 {
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+12))
	te = int32(*(*uint16)(unsafe.Add(a, uint32(ex))))
	if te != 516 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if tf != 64 {
		goto c
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	if tg != 6 {
		goto c
	}
	th = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(th))))
	if ti != 128 {
		goto c
	}
	tj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(tj))))
	if tk != 64 {
		goto c
	}
	tl = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+2)))
	m.StepsLeft = b - 1
	D = Fn4203(m, tl, tm, c+32)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	to = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if to != 13 {
		goto r
	}
	kR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	tp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+12))
	kS = D + 16
	kT = 8420967
	if kS == kT {
		goto fA
	}
	ey = kS
	ez = kT
	eA = 13
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eA == 0 {
		goto fC
	}
	eB = 1
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(ts)+uint32(_consts[51]))))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(tr)+uint32(_consts[51]))))
	if kU == kV {
		ey = ey + eB
		ez = ez + eB
		eA = eA - eB
		goto fB
	}
	eC = kU - kV
aT:
	if eC != 0 {
		goto r
	}
	tt = *(*int32)(unsafe.Add(a, uint32(tq)+8))
	if tt != 0 {
		goto r
	}
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+16)))
	if tu != 4 {
		goto r
	}
	bn = 0
	kW = *(*int32)(unsafe.Add(a, uint32(kR)+8))
	if kW < bn {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kW
	tv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(tv)
	m.StepsLeft = b - 1
	tw = Fn4235(m, l0, 172, c+56, 0)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if ty&64 != 0 {
		f = bn
		goto b
	}
	tz = *(*int32)(unsafe.Add(a, uint32(D)))
	kX = tz - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = kX
	if kX == 0 {
		kZ = bn
		goto aU
	}
	f = bn
	goto b
fy:
	ew = 1
	kP = kM - ew
	if kP != 0 {
		eu = eu + ew
		ev = ev + ew
		kM = kP
		goto fx
	}
	kQ = 0
	goto fz
aU:
	m.StepsLeft = b - 1
	Fn4610(m, D)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	f = kZ
	goto b
r:
	eD = -1
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if tA&64 != 0 {
		f = eD
		goto b
	}
	tB = *(*int32)(unsafe.Add(a, uint32(D)))
	kY = tB - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = kY
	if kY != 0 {
		f = eD
		goto b
	}
	kZ = eD
	goto aU
fA:
	eC = 0
	goto aT
fC:
	eC = 0
	goto aT
e8:
	eG = 1
	k4 = k1 - eG
	if k4 != 0 {
		eE = eE + eG
		eF = eF + eG
		k1 = k4
		goto e7
	}
	k5 = 0
	goto e9
aR:
	e8 = *(*int32)(unsafe.Add(a, uint32(jU)+48))
	if e8 != e {
		goto fD
	}
fE:
	uX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uX != 1 {
		f = -1
		goto b
	}
	ml = c + 56
	uY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4219(m, ml, uY)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	mm = 0
	m.StepsLeft = b - 1
	u0 = Fn4235(m, l0, 110, ml, mm)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	f = mm
	goto b
fb:
	eJ = 1
	lb = k8 - eJ
	if lb != 0 {
		eH = eH + eJ
		eI = eI + eJ
		k8 = lb
		goto fa
	}
	lc = 0
	goto fc
fe:
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if tO == 37 {
		goto fF
	}
	lg = 1
	bq = I - lg
	eL = 0
	br = z + lg
	if base.B2i32(br&3 == eL)|base.B2i32(bq == eL) != 0 {
		R = br
		S = bq
		aB = base.B2i32(bq != eL)
		goto z
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if tP == 37 {
		ac = br
		ad = bq
		goto q
	}
	lh = 2
	bs = I - lh
	eM = 0
	bt = z + lh
	if base.B2i32(bt&3 == eM)|base.B2i32(bs == eM) != 0 {
		R = bt
		S = bs
		aB = base.B2i32(bs != eM)
		goto z
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if tQ == 37 {
		ac = bt
		ad = bs
		goto q
	}
	eN = 3
	bu = I - eN
	eO = 0
	bv = z + eN
	if base.B2i32(bv&eN == eO)|base.B2i32(bu == eO) != 0 {
		R = bv
		S = bu
		aB = base.B2i32(bu != eO)
		goto z
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if tR == 37 {
		ac = bv
		ad = bu
		goto q
	}
	li = 4
	lj = I - li
	R = z + li
	S = lj
	aB = base.B2i32(lj != 0)
	goto z
fF:
	ac = z
	ad = I
	goto q
ff:
	bw = R
	eP = S
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tT = *(*int32)(unsafe.Add(a, uint32(bw)))
	lk = tT ^ 623191333
	ll = -2139062144
	if (16843008-lk|lk)&ll != ll {
		ac = bw
		ad = eP
		goto q
	}
	lm = 4
	ln = bw + lm
	eQ = eP - lm
	if 3 < uint32(eQ) {
		bw = ln
		eP = eQ
		goto fG
	}
	lo = ln
	eR = eQ
	goto fg
fi:
	by = bx
	goto fj
fk:
	ls = by + 1
	if ls == lf {
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ls))))
	if eS != 37 {
		goto fH
	}
	lt = Q
fI:
	z = by + 2
	Q = lt
	goto fd
fH:
	if base.B2i32(eS != 115)&base.B2i32(eS != 100) != 0 {
		goto c
	}
	lt = Q + 1
	goto fI
fl:
	tW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(tW)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	tX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tX
	goto e
fm:
	m.StepsLeft = b - 1
	tY = Fn4613(m, 24, Q, 0)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	ae = tY
	goto fn
fp:
	lu = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	lv = lu + 16
	t0 = *(*int32)(unsafe.Add(a, uint32(lu)+12))
	lw = lv + t0
	eW = 0
	j = lv
	E = eW
	af = eW
	eX = eW
	aC = -1
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = lw - j
	bz = 0
	if base.B2i32(j&3 == bz)|base.B2i32(s == bz) == bz {
		goto fK
	}
	T = j
	U = s
	aD = base.B2i32(s != bz)
A:
	if aD == 0 {
		goto aV
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(37 == t5)|base.B2i32(uint32(U) < 4) == 0 {
		goto fL
	}
	lF = T
	e4 = U
fM:
	if e4 == 0 {
		goto aV
	}
	ag = lF
	ah = e4
s:
	bH = ag
	lG = ah
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if 37 == t7 {
		goto fO
	}
	lH = 1
	lI = lG - lH
	if lI != 0 {
		bH = bH + lH
		lG = lI
		goto fN
	}
aV:
	ai = 0
fP:
	if ai != 0 {
		goto fQ
	}
	if j == lw {
		goto fR
	}
	uq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(uq)
	m.StepsLeft = b - 1
	aI = Fn4609(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aI))) = 94489280513
	lX = aI + 16
	if s != 0 {
		goto fS
	}
fT:
	lY = 0
	*(*uint8)(unsafe.Add(a, uint32(s+lX))) = uint8(lY)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aI
	if E == lY {
		goto fU
	}
	lZ = aC
fV:
	m.StepsLeft = b - 1
	uu = Fn4298(m, l0, E, c+56)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	bI = E + 1
	g = uu
	l4 = lZ
fW:
	uw = *(*int32)(unsafe.Add(a, _consts[46]))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+64))
	V = ux + l4*28
	switch bI - 1 {
	case 0:
		goto fX
	case 1:
		goto fY
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bI
	uK = 56
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(uK)
	m.StepsLeft = b - 1
	Fn4252(m, l0, g)
	a = m.M
	b = m.StepsLeft
	uL = 11252088
	ma = *(*int32)(unsafe.Add(a, _consts[46]))
	aJ = *(*int32)(unsafe.Add(a, uint32(ma)+44))
	*(*int32)(unsafe.Add(a, uint32(ma)+44)) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aJ
	mb = *(*int32)(unsafe.Add(a, _consts[46]))
	e7 = int32(uint32(bI<<2+15) >> 4)
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e7) <= 1 {
		goto f0
	}
	uP = *(*int32)(unsafe.Add(a, uint32(mb)+44))
	mf = 1
	*(*int32)(unsafe.Add(a, uint32(mb)+44)) = uP + mf
	e7 = e7 - mf
	goto fZ
fK:
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t1 == 37 {
		goto f1
	}
	lx = 1
	bA = s - lx
	eY = 0
	bB = j + lx
	if base.B2i32(bB&3 == eY)|base.B2i32(bA == eY) != 0 {
		T = bB
		U = bA
		aD = base.B2i32(bA != eY)
		goto A
	}
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if t2 == 37 {
		ag = bB
		ah = bA
		goto s
	}
	ly = 2
	bC = s - ly
	eZ = 0
	bD = j + ly
	if base.B2i32(bD&3 == eZ)|base.B2i32(bC == eZ) != 0 {
		T = bD
		U = bC
		aD = base.B2i32(bC != eZ)
		goto A
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if t3 == 37 {
		ag = bD
		ah = bC
		goto s
	}
	e0 = 3
	bE = s - e0
	e1 = 0
	bF = j + e0
	if base.B2i32(bF&e0 == e1)|base.B2i32(bE == e1) != 0 {
		T = bF
		U = bE
		aD = base.B2i32(bE != e1)
		goto A
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if t4 == 37 {
		ag = bF
		ah = bE
		goto s
	}
	lz = 4
	lA = s - lz
	T = j + lz
	U = lA
	aD = base.B2i32(lA != 0)
	goto A
f1:
	ag = j
	ah = s
	goto s
fL:
	bG = T
	e2 = U
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	lB = t6 ^ 623191333
	lC = -2139062144
	if (16843008-lB|lB)&lC != lC {
		ag = bG
		ah = e2
		goto s
	}
	lD = 4
	lE = bG + lD
	e3 = e2 - lD
	if 3 < uint32(e3) {
		bG = lE
		e2 = e3
		goto f2
	}
	lF = lE
	e4 = e3
	goto fM
fO:
	ai = bH
	goto fP
fQ:
	lJ = ai + 1
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if lK == 37 {
		goto f3
	}
	e5 = ai
f4:
	if j == e5 {
		goto f5
	}
	t8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(t8)
	aE = e5 - j
	m.StepsLeft = b - 1
	aF = Fn4609(m, aE&-8+24)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = 94489280513
	lL = aF + 16
	if aE != 0 {
		goto f6
	}
f7:
	lM = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+lL))) = uint8(lM)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aF
	if E == lM {
		goto f8
	}
	lN = aC
f9:
	m.StepsLeft = b - 1
	uc = Fn4298(m, l0, E, c+56)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	aG = E + 1
	lO = ue
	lP = uc
	e6 = lN
ga:
	lQ = lO & 255
	if lQ == 37 {
		goto gb
	}
	if lQ != 100 {
		goto gc
	}
	lR = ae + af*24
	m.StepsLeft = b - 1
	uk = Fn4235(m, lR, 51, lR, 0)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(uk)+16)) = 4
B:
	if aG == 0 {
		goto gd
	}
	lS = e6
ge:
	m.StepsLeft = b - 1
	uo = Fn4298(m, l0, aG, ae+af*24)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	lT = aG + 1
	lU = af + 1
	lV = uo
	lW = lS
gf:
	j = ai + 2
	E = lT
	af = lU
	eX = lV
	aC = lW
	goto fJ
f3:
	e5 = lJ
	goto f4
f5:
	aG = E
	lO = lK
	lP = eX
	e6 = aC
	goto ga
f6:
	base.MemoryCopy(m, lL, j, aE)
	goto f7
f8:
	ua = *(*int32)(unsafe.Add(a, _consts[46]))
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+60))
	lN = ub
	goto f9
gb:
	lT = aG
	lU = af
	lV = lP
	lW = e6
	goto gf
gc:
	aH = ae + af*24
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if uf != 1 {
		goto B
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	switch ug - 6 {
	case 0:
		goto B
	case 1:
		goto gg
	default:
	}
	m.StepsLeft = b - 1
	Fn4354(m, aH+8)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	goto B
gg:
	m.StepsLeft = b - 1
	uh = Fn4235(m, aH, 51, aH, 0)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(uh)+16)) = 6
	goto B
gd:
	um = *(*int32)(unsafe.Add(a, _consts[46]))
	un = *(*int32)(unsafe.Add(a, uint32(um)+60))
	lS = un
	goto ge
fR:
	bI = E
	g = eX
	l4 = aC
	goto fW
fS:
	base.MemoryCopy(m, lX, j, s)
	goto fT
fU:
	us = *(*int32)(unsafe.Add(a, _consts[46]))
	ut = *(*int32)(unsafe.Add(a, uint32(us)+60))
	lZ = ut
	goto fV
K:
	m.StepsLeft = b - 1
	Fn4610(m, ae)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	goto e
aW:
	goto K
gh:
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(l5)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 6
	uQ = 51
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(uQ)
	uR = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+26)) = uint8(uR)
	uS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = uS
	m.StepsLeft = b - 1
	Fn4252(m, l0, g)
	a = m.M
	b = m.StepsLeft
	goto aW
fY:
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l9
	uH = 53
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(uH)
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+26)))
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(uI)
	uJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = uJ
	m.StepsLeft = b - 1
	Fn4252(m, l0, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = l9
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = -1
	goto K
fX:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if l5 != 1 {
		goto gh
	}
	uy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(uy)
	uz = 11252088
	uA = *(*int32)(unsafe.Add(a, _consts[46]))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+120))
	uC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l6 = 4
	l7 = uB + uC<<(uint(l6)%32)
	vD = *(*int64)(unsafe.Add(a, uint32(l7)))
	uD = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = uD
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vD
	uE = *(*int32)(unsafe.Add(a, _consts[46]))
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+120))
	uG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(uF+uG<<(uint(l6)%32))+8)) = l8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -1
	goto K
f0:
	aj = g - 24
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = aj + 24
	if mc == V {
		goto aW
	}
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(mc-4))))
	switch uM - 54 {
	case 0:
		goto gj
	case 1:
		goto gk
	default:
	}
C:
	aj = aj - 28
	goto gi
gj:
	me = aj + 8
	uO = *(*int32)(unsafe.Add(a, uint32(me)))
	if uO != -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(me))) = aJ
	goto C
gk:
	md = aj + 8
	uN = *(*int32)(unsafe.Add(a, uint32(md)))
	if uN != -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ
	*(*int32)(unsafe.Add(a, uint32(md))) = aJ
	goto C
fD:
	uW = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	if r != uW {
		goto c
	}
	mg = 16
	e9 = 0
	if r == e9 {
		fd = e9
		goto aX
	}
	fa = e + mg
	fb = e8 + mg
	mh = r
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if mi == mj {
		goto gm
	}
	fd = mi - mj
aX:
	if fd != 0 {
		goto c
	}
	goto fE
gm:
	fc = 1
	mk = mh - fc
	if mk != 0 {
		fa = fa + fc
		fb = fb + fc
		mh = mk
		goto gl
	}
	fd = e9
	goto aX
gn:
	if fe == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	vb = Fn4313(m, l0, d, q, fe)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	if vb == -1 {
		goto l
	}
	goto e
S:
	goto gn
j:
	fe = 0
	goto S
D:
	aK = aK + 8
	goto a7
a8:
	u9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if u9&16384 != 0 {
		goto D
	}
	goto a9
a5:
	vi = *(*int32)(unsafe.Add(a, _consts[46]))
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+120))
	vk = *(*int32)(unsafe.Add(a, uint32(ms)+8))
	vl = *(*int32)(unsafe.Add(a, _consts[71]))
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+16))
	vn = base.I32_div_s(aY-vm, int32(24))
	*(*int32)(unsafe.Add(a, uint32(vj+vk<<4)+12)) = vn
	goto a6
}
func Fn4324(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e1, jd, u, e2, cy, je, bd, jf, e3, e4, e5, jg, jh, e6, af, ag int32
	var ji, jj, jk, e7, e8, cz, cA, jl, jm, cB, jn, jo, e9, fa, jp, ah int32
	var jq, fb, fc, jr, js, cC, jt, cD, fd, ju, cE, jv, jw, fe, ff, jx int32
	var jy, jz, jA, jB, cF, fg, jC, jD, fh, jE, jF, jG, d, cG, cH, cI int32
	var jH, jI, jJ, be, jK, fi, fj, fk, cJ, jL, jM, fl, cK, bf, fm, fn int32
	var ai, bg, cL, fo, fp, fq, aj, jN, cM, bh, cN, fr, fs, jO, cO, ft int32
	var jP, fu, fv, jQ, ak, v, cP, fw, jR, al, i, j, jS, p, bi, jT int32
	var jU, jV, cQ, cR, I, J, bj, jW, fx, am, jX, fy, jY, jZ, cS, cT int32
	var cU, cV, an, ao, j0, fz, j1, j2, j3, cW, cX, K, L, bk, j4, fA int32
	var ap, j5, fB, j6, j7, cY, cZ, c0, c1, N, j8, c2, c3, j9, fC, c4 int32
	var bl, O, P, ka, aq, kb, fD, kc, kd, c5, c6, c7, c8, bm, bn, bo int32
	var fE, fF, ke, bp, Q, kf, kg, c9, kh, ar, ki, fG, bq, as, br, bs int32
	var at, bt, kj, kk, da, kl, au, km, fH, kn, ko, db, dc, kp, av, kq int32
	var fI, fJ, dd, de, bu, bv, bw, aw, kr, ax, ks, fK, bx, ay, by, bz int32
	var bA, bB, kt, az, ku, fL, kv, kw, df, dg, n, q, dh, fM, fN, fO int32
	var fP, fQ, di, dj, dk, kx, dl, aA, dm, fR, fS, dn, fT, ky, kz, kA int32
	var do, kB, fU, dp, fV, kC, kD, kE, kF, aB, bC, bD, fW, dq, fX, fY int32
	var fZ, f0, f1, dr, ds, f2, dt, bE, f3, f4, aC, bF, du, f5, f6, f7 int32
	var aD, kG, dv, bG, dw, f8, f9, kH, dx, ga, kI, gb, gc, kJ, c, bH int32
	var bI, kK, kL, gd, aE, ge, kM, gf, gg, bJ, gh, gi, gj, w, g, x int32
	var y, bK, z, dy, aF, kN, kO, bL, kP, kQ, kR, kS, kT, dz, R, kU int32
	var kV, kW, dA, dB, A, B, bM, kX, gk, aG, kY, gl, kZ, k0, dC, dD int32
	var bN, bO, aH, aI, k1, gm, k2, k3, k4, dE, dF, C, D, bP, k5, gn int32
	var aJ, k6, gp, k7, k8, dG, dH, bQ, bR, S, k9, dI, dJ, la, gq, bS int32
	var dK, T, U, lb, aK, lc, gr, ld, le, dL, dM, dN, dO, gs, lf, aL int32
	var aM, aN, aO, aP, gt, gu, lg, V, bT, lh, li, dP, lj, aQ, lk, gv int32
	var aR, bU, bV, bW, aS, bX, ll, lm, dQ, ln, aT, lo, gw, lp, lq, dR int32
	var dS, lr, ls, aU, lt, gx, gy, dT, dU, bY, bZ, b0, b1, aV, b2, lu int32
	var aW, lv, gz, aX, b3, b4, b5, b6, b7, lw, aY, lx, gA, ly, lz, dV int32
	var dW, W, E, X, Y, dX, gB, gC, gD, gE, gF, b8, dY, dZ, d0, d1 int32
	var lA, gG, gH, lB, aZ, gI, b9, d2, d3, gJ, ca, gK, gL, gM, d4, d5 int32
	var h, k, l, Z, d6, gN, gO, lC, lD, d7, lE, d8, gP, lF, d9, lG int32
	var lH, gQ, gR, lI, lJ, lK, lL, lM, ea, gS, lN, lO, gT, lP, lQ, lR int32
	var aa, eb, lS, lT, lU, lV, lW, ec, ed, a0, a1, gU, lX, lY, lZ, l0 int32
	var ee, ef, gV, gW, eg, eh, l1, l2, r, l3, gX, gY, cb, ei, ab, ac int32
	var l4, l5, l6, l7, ej, ek, gZ, g0, g1, g2, g3, l8, l9, el, ma, em int32
	var g4, mb, en, mc, md, g5, g6, me, mf, mg, mh, mi, eo, g7, mj, mk int32
	var g8, ml, mm, mn, a2, a3, a4, g9, ha, mo, ad, cc, mp, mq, ep, mr int32
	var ms, hb, hc, cd, ce, a5, hd, eq, mt, mu, er, he, mv, mw, mx, my int32
	var es, et, hf, hg, eu, ev, a6, cf, mz, mA, cg, ew, ch, ci, ex, ey int32
	var mB, mC, mD, mE, ez, eA, F, s, G, eB, hh, hi, hj, hk, hl, eC int32
	var eD, eE, eF, mF, cj, mG, hm, hn, ho, mH, eG, eH, mI, hp, hq, hr int32
	var o, hs, mJ, mK, mL, mM, mN, mO, a7, mP, mQ, mR, t, mS, ht, hu int32
	var mT, mU, mV, ae, mW, mX, mY, hv, hw, mZ, hx, m0, m1, m2, m3, m4 int32
	var m5, ck, m6, hy, hz, hA, m7, hB, m8, m9, na, cl, nb, hC, hD, hE int32
	var hF, eI, a8, hG, nc, nd, ne, nf, ng, hH, nh, ni, f, hI, hJ, eJ int32
	var nj, nk, cm, nl, hK, hL, hM, eK, eL, hN, hO, hP, e, hQ, nm, nn int32
	var hR, no, np, nq, hS, nr, ns, nt, nu, nv, nw, nx, ny, nz, hT, nA int32
	var nB, hU, hV, cn, eM, eN, hW, nC, nD, hX, hY, nE, nF, nG, nH, eO int32
	var nI, co, nJ, hZ, h0, h1, nK, nL, nM, nN, eP, h2, h3, eQ, h4, h5 int32
	var eR, cp, h6, h7, a9, cq, eS, h8, h9, ia, ba, nO, eT, cr, eU, ib int32
	var ic, nP, eV, id, nQ, ie, H, ig, nR, nS, ih, bb, bc, nT, nU, nV int32
	var ii, ij, eW, eX, nW, nX, eY, nY, nZ, ik, il, n0, cs, im, n1, in int32
	var n2, io, ip, n3, n4, iq, eZ, n5, ct, n6, ir, is, it, n7, iu, cu int32
	var n8, iv, iw int32
	var ix, iy, iz, iA, n9, oa, ob, iB, cv, iC, iD, iE, iF, oc, cw, iG int64
	var iH, iI, iJ, od, oe, of, iK, cx, iL, iM, iN, iO, og, oh, oi, oj int64
	var iP, iQ, iR, iS, iT, ok, iU, iV, iW, iX, iY, ol, om, on, iZ, i0 int64
	var i1, i2, oo, op, i3, oq, or, i4, e0, i5, i6, i7, i8, i9, os, ot int64
	var ou, ov, ja, jb, ow, ox, oy, jc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jv, jx, jA, jC, jE, jL, lG, lI, lL, lN, lP, mc, me, mh, mj, ml
	_, _, _, _, _, _, _, _, _ = mX, m7, ny, nC, nE, nK, nM, n7, n8
	e1 = 0
	ix = 0
	jd = m.G0
	u = jd - 4128
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ix
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ix
	e2 = 8
	cy = u + e2
	je = m.G0
	bd = je - 16
	m.G0 = bd
	jf = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	e3 = Fn5983(m, jf, 1, bd+e2)
	a = m.M
	b = m.StepsLeft
	if e3 != 0 {
		goto ac
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = e4
	iy = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	iz = 1000000000
	iA = base.I64_div_u_s(iy, iz)
	*(*int64)(unsafe.Add(a, uint32(cy))) = iA
	n9 = iy - iA*iz
	*(*uint32)(unsafe.Add(a, uint32(cy)+8)) = uint32(n9)
	e5 = e4
ad:
	m.G0 = bd + 16
	oa = *(*int64)(unsafe.Add(a, uint32(u)+8))
	ob = int64(*(*int32)(unsafe.Add(a, uint32(u)+16)))
	jg = *(*int32)(unsafe.Add(a, _consts[80]))
	if jg == 0 {
		goto j
	}
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if jh&1 != 0 {
		goto j
	}
	e6 = 11252760
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(e6)))
	if af == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ag == 0 {
		goto g
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ji == 1 {
		goto g
	}
	jj = *(*int32)(unsafe.Add(a, uint32(af)))
	jk = *(*int32)(unsafe.Add(a, uint32(ag)+64))
	e7 = base.I32_div_s(jj-jk, int32(28))
	e8 = 0
	cz = e8
	cA = e8
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if uint32(jl) <= uint32(cz) {
		goto g
	}
	jm = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cB = jm + cA
	jn = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	if uint32(e7) < uint32(jn) {
		goto g
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	if uint32(jo) <= uint32(e7) {
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if e9&6 != 0 {
		goto c
	}
	fa = af + e9&-8
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+9)))
	if jp&2 == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(fa)))
	jq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if uint32(jq) < 1024 {
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = fb & 1023
	fc = int32(uint32(fb)>>10) & 1048575
	jr = *(*int32)(unsafe.Add(a, _consts[82]))
	if 524288 <= uint32(jr) {
		goto ag
	}
	jA = 11253744
	jB = *(*int32)(unsafe.Add(a, _consts[83]))
	cF = 2
	fg = jB + fc<<(uint(cF)%32)
	jC = 11253752
	jD = *(*int32)(unsafe.Add(a, _consts[84]))
	fh = 1
	*(*int32)(unsafe.Add(a, uint32(fg))) = jD<<(uint(cF)%32) | fh
	jE = 11253768
	jF = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = jF - fh
	jG = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = (fg - jG) >> (uint(cF) % 32)
c:
	cz = cz + 1
	cA = cA + 12
	goto af
ac:
	*(*int32)(unsafe.Add(a, _consts[9])) = e3
	e5 = -1
	goto ad
j:
	if e5 != 0 {
		goto ah
	}
	iB = oa*-1000000000 - ob
ai:
	d = u
	cG = e1
	cH = 1
	cI = e1
	cv = iB
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = *(*int32)(unsafe.Add(a, _consts[80]))
	if jH != 0 {
		goto ak
	}
	eP = d
	h2 = cG
	h3 = cH
	eQ = cI
	e0 = cv
al:
	h4 = 1
	h5 = *(*int32)(unsafe.Add(a, _consts[82]))
	eR = *(*int32)(unsafe.Add(a, _consts[80]))
	if h5 != eR+h4 {
		goto am
	}
an:
	if h2&h3&1 != 0 {
		d = eP
		cG = h4
		cH = 0
		cI = eQ
		cv = e0
		goto aj
	}
	H = eP
	ig = eQ
	i5 = e0
ao:
	m.StepsLeft = b - 1
	Fn4329(m)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(nS)
	ih = 11252760
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ih)))
	if bb != 0 {
		goto aq
	}
	n4 = 0
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(n4)
	i6 = 0
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = i6
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = i6
	iq = 8
	eZ = H + iq
	n5 = m.G0
	ct = n5 - 16
	m.G0 = ct
	n6 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	ir = Fn5983(m, n6, 1, ct+iq)
	a = m.M
	b = m.StepsLeft
	if ir != 0 {
		goto ar
	}
	is = 0
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = is
	i7 = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	i8 = 1000000000
	i9 = base.I64_div_u_s(i7, i8)
	*(*int64)(unsafe.Add(a, uint32(eZ))) = i9
	os = i7 - i9*i8
	*(*uint32)(unsafe.Add(a, uint32(eZ)+8)) = uint32(os)
	it = is
as:
	m.G0 = ct + 16
	n7 = 11253792
	ot = *(*int64)(unsafe.Add(a, _consts[85]))
	ou = int64(*(*int32)(unsafe.Add(a, uint32(H)+16)))
	ov = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if it != 0 {
		goto at
	}
	ja = ou + ov*1000000000
au:
	*(*int64)(unsafe.Add(a, _consts[85])) = ot + i5 + ja
	iv = H
	iw = ig
av:
	m.G0 = iv + 4128
	m.StepsLeft = b
	return iw
g:
	e6 = af + 32
	goto ae
ag:
	js = *(*int32)(unsafe.Add(a, _consts[83]))
	cC = js + fc<<2
	jt = *(*int32)(unsafe.Add(a, uint32(cC)))
	if jt&-4 != ah {
		goto aw
	}
	cE = cC
ax:
	jv = 11253752
	jw = *(*int32)(unsafe.Add(a, _consts[84]))
	fe = 2
	ff = 1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jw<<(uint(fe)%32) | ff
	jx = 11253768
	jy = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = jy - ff
	jz = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = (cE - jz) >> (uint(fe) % 32)
	goto c
aw:
	cD = cC
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = cD + 2097152
	ju = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[86])))
	if ah != ju&-4 {
		cD = fd
		goto ay
	}
	cE = fd
	goto ax
ah:
	iB = 0
	goto ai
z:
	n8 = 11253792
	ow = *(*int64)(unsafe.Add(a, _consts[85]))
	ox = int64(*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[33]))))
	oy = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[19])))
	if iu != 0 {
		goto az
	}
	jc = ox + oy*1000000000
aA:
	*(*int64)(unsafe.Add(a, _consts[85])) = ow + jb + jc
	iv = cu
	iw = 0
	goto av
ak:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	jI = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if jI == 1 {
		goto aB
	}
	cJ = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(cJ)
	jL = 11253772
	jM = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = jM + cJ
	fl = *(*int32)(unsafe.Add(a, _consts[82]))
	cK = *(*int32)(unsafe.Add(a, _consts[80]))
	if fl != cK+cJ {
		goto aC
	}
aD:
	fv = *(*int32)(unsafe.Add(a, _consts[83]))
	jQ = *(*int32)(unsafe.Add(a, _consts[82]))
	ak = fv
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ak + 4
	if fv+jQ<<2 != v {
		goto aE
	}
	di = *(*int32)(unsafe.Add(a, _consts[82]))
	dj = 4
	dk = di - 1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk == 0 {
		goto aG
	}
	kB = *(*int32)(unsafe.Add(a, _consts[83]))
	fU = kB + dj
	dp = *(*int32)(unsafe.Add(a, uint32(fU)))
	if dp&3 != 0 {
		goto A
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if -1073741825 < fV {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = fV&1073741823 | 1073741824
	kC = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.StepsLeft = b - 1
	Fn4327(m, kC, d+8)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
A:
	dj = dj + 4
	dk = dk - 1
	goto aF
aB:
	iC = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = iC
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = iC
	jJ = m.G0
	be = jJ - 16
	m.G0 = be
	jK = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	fi = Fn5983(m, jK, 1, be+8)
	a = m.M
	b = m.StepsLeft
	if fi != 0 {
		goto aH
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = fj
	iD = *(*int64)(unsafe.Add(a, uint32(be)+8))
	iE = 1000000000
	iF = base.I64_div_u_s(iD, iE)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = iF
	oc = iD - iF*iE
	*(*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = uint32(oc)
	fk = fj
aI:
	m.G0 = be + 16
	iu = fk
	cu = d
	jb = cv
	goto z
aH:
	*(*int32)(unsafe.Add(a, _consts[9])) = fi
	fk = -1
	goto aI
aC:
	if cK != 0 {
		goto aJ
	}
	fu = 1
aK:
	*(*int32)(unsafe.Add(a, _consts[82])) = fu
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	goto aD
aJ:
	bf = *(*int32)(unsafe.Add(a, _consts[83]))
	fm = 2
	fn = 4
	ai = bf + fn
	bg = bf + fl<<(uint(fm)%32) - fn
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) < uint32(bg) {
		goto aL
	}
aM:
	jP = *(*int32)(unsafe.Add(a, _consts[80]))
	fu = jP + 1
	goto aK
aL:
	cL = ai - 4
	fo = ai + (-4 - bf)
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = 4
	fq = fo + fp
	aj = cL + fp
	jN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if jN&3 != 1 {
		cL = aj
		fo = fq
		goto aN
	}
	cM = bg
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = cM - 4
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN&3 == 1 {
		cM = bh
		goto aO
	}
	fr = bh + 4
	if uint32(fr) <= uint32(aj) {
		ai = aj
		bg = fr
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cN
	fs = cN & -4
	jO = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	cO = fq >> 2
	if 524288 <= uint32(cO) {
		goto aP
	}
	ft = cO
aQ:
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = jO&-1073740801 + ft<<10
	if uint32(bf+cK<<(uint(fm)%32)) < uint32(bh) {
		ai = cL + 8
		bg = bh
		goto B
	}
	goto aM
aP:
	ft = cO&524287 | 524288
	goto aQ
aE:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if cP&3 != 0 {
		ak = v
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if uint32(fw) < 3221225472 {
		ak = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = fw & -1073741825
	jR = *(*int32)(unsafe.Add(a, uint32(v)))
	al = jR
	i = d + 8
	j = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	p = al
	bi = jS
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bi&15 - 7 {
	case 0:
		bm = p
		bn = i
		bo = j
		goto C
	case 1:
		goto aS
	default:
		n = i
		q = j
	case 3:
		goto aT
	}
b:
	if q == 0 {
		goto aU
	}
	fM = q - 1
	fN = n
	fO = fM
	fP = n + fM<<2 + 8
aV:
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if fQ != 0 {
		al = fQ
		i = fN
		j = fO
		goto k
	}
	ak = v
	goto h
aW:
	bw = dd
	aw = de
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 0 {
		n = bu
		q = bv
		goto b
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(aw+9))))
	if kr&2 != 0 {
		goto aY
	}
aZ:
	bw = bw - 1
	aw = aw + 16
	goto aX
l:
	goto aW
aT:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if kp&2 == 0 {
		n = i
		q = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = kq - 1
	fI = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if fI < -1073741824 {
		n = i
		q = j
		goto b
	}
	fJ = fI&1073741823 | -2147483648
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fJ
	p = av
	bi = fJ
	goto aR
C:
	fE = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if ke&4 != 0 {
		dd = fF
		de = fE
		bu = bn
		bv = bo
		goto l
	}
	bp = fF
	Q = fE
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 0 {
		n = bn
		q = bo
		goto b
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if kf == 12 {
		goto a1
	}
	c9 = Q
a2:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+9)))
	if kh&2 == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c9)))
	ki = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ki - 1
	fG = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if fG < -1073741824 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fG&1073741823 | -2147483648
	bq = bp
	as = Q
	br = bn
	bs = bo
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = as + 24
	bt = bq - 1
	if bt == 0 {
		al = ar
		i = br
		j = bs
		goto k
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(as+32))))
	if kj == 12 {
		goto a3
	}
	da = at
a4:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(da)+9)))
	if kl&2 == 0 {
		bq = bt
		as = at
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(da)))
	km = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = km - 1
	fH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if fH <= -1073741825 {
		bq = bt
		as = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = fH&1073741823 | -2147483648
	if bs == 1022 {
		goto a5
	}
	db = br
	dc = bs
a6:
	*(*int32)(unsafe.Add(a, uint32(db+dc<<2)+8)) = au
	bq = bt
	as = at
	br = db
	bs = dc + 1
	goto m
aS:
	if bi&512 != 0 {
		n = i
		q = j
		goto b
	}
	if bi&128 == 0 {
		an = i
		ao = j
		goto E
	}
	m.StepsLeft = b - 1
	Fn2598(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	jV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	cQ = jU
	cR = jV
	I = i
	J = j
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cR == 0 {
		an = I
		ao = J
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+9)))
	if jW&2 == 0 {
		cU = I
		cV = J
		goto F
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = fx | 65536
	am = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fx&131072 == 0 {
		goto a8
	}
a9:
	fy = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if fy < -1073741824 {
		cU = I
		cV = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = fy&1073741823 | -2147483648
	if J == 1022 {
		goto ba
	}
	cS = I
	cT = J
bb:
	*(*int32)(unsafe.Add(a, uint32(cS+cT<<2)+8)) = am
	cU = cS
	cV = cT + 1
F:
	cQ = cQ + 32
	cR = cR - 2
	I = cU
	J = cV
	goto a7
E:
	j0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(j0)+88))
	if fz == 1508 {
		goto bc
	}
	m.StepsLeft = b - 1
	N = m.T0[fz].(func(*base.Module, int32, int32, int32) int32)(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if N == 0 {
		dd = c3
		de = c2
		bu = an
		bv = ao
		goto l
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = j9 - 1
	fC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if fC < -1073741824 {
		dd = c3
		de = c2
		bu = an
		bv = ao
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = fC&1073741823 | -2147483648
	c4 = c3
	bl = c2
	O = an
	P = ao
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c4 == 0 {
		bm = N
		bn = O
		bo = P
		goto C
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(bl+9))))
	if ka&2 == 0 {
		c7 = O
		c8 = P
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bl)))
	kb = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = kb - 1
	fD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if fD < -1073741824 {
		c7 = O
		c8 = P
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fD&1073741823 | -2147483648
	if P == 1022 {
		goto be
	}
	c5 = O
	c6 = P
bf:
	*(*int32)(unsafe.Add(a, uint32(c5+c6<<2)+8)) = aq
	c7 = c5
	c8 = c6 + 1
G:
	c4 = c4 - 1
	bl = bl + 16
	O = c7
	P = c8
	goto bd
a:
	m.StepsLeft = b
	return 0
a8:
	jX = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = jX - 1
	goto a9
ba:
	m.StepsLeft = b - 1
	jY = Fn4326(m, I)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	cS = jY
	cT = 0
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2597(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	cW = j3
	cX = j2
	K = an
	L = ao
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cW == 0 {
		n = K
		q = L
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(cX)))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+9)))
	if j4&2 == 0 {
		c0 = K
		c1 = L
		goto H
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = fA | 131072
	ap = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fA&65536 == 0 {
		goto bh
	}
bi:
	fB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if fB < -1073741824 {
		c0 = K
		c1 = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = fB&1073741823 | -2147483648
	if L == 1022 {
		goto bj
	}
	cY = K
	cZ = L
bk:
	*(*int32)(unsafe.Add(a, uint32(cY+cZ<<2)+8)) = ap
	c0 = cY
	c1 = cZ + 1
H:
	cW = cW - 1
	cX = cX + 16
	K = c0
	L = c1
	goto bg
bh:
	j5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = j5 - 1
	goto bi
bj:
	m.StepsLeft = b - 1
	j6 = Fn4326(m, K)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	cY = j6
	cZ = 0
	goto bk
be:
	m.StepsLeft = b - 1
	kc = Fn4326(m, O)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	c5 = kc
	c6 = 0
	goto bf
a1:
	kg = *(*int32)(unsafe.Add(a, uint32(Q)))
	c9 = kg
	goto a2
D:
	bp = bp - 1
	Q = Q + 24
	goto a0
a3:
	kk = *(*int32)(unsafe.Add(a, uint32(at)))
	da = kk
	goto a4
a5:
	m.StepsLeft = b - 1
	kn = Fn4326(m, br)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	db = kn
	dc = 0
	goto a6
bl:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = fK&1073741823 | -2147483648
	bx = bw
	ay = aw
	by = bu
	bz = bv
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = ay + 16
	bB = bx - 1
	if bB == 0 {
		al = ax
		i = by
		j = bz
		goto k
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ay+25))))
	if kt&2 == 0 {
		bx = bB
		ay = bA
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(bA)))
	ku = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ku - 1
	fL = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if fL <= -1073741825 {
		bx = bB
		ay = bA
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = fL&1073741823 | -2147483648
	if bz == 1022 {
		goto bm
	}
	df = by
	dg = bz
bn:
	*(*int32)(unsafe.Add(a, uint32(df+dg<<2)+8)) = az
	bx = bB
	ay = bA
	by = df
	bz = dg + 1
	goto n
aY:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ks = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ks - 1
	fK = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if -1073741824 <= fK {
		goto bl
	}
	goto aZ
bm:
	m.StepsLeft = b - 1
	kv = Fn4326(m, by)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	df = kv
	dg = 0
	goto bn
aU:
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	if dh == 0 {
		ak = v
		goto h
	}
	fN = dh
	fO = 1021
	fP = dh + 4092
	goto aV
bo:
	kE = *(*int32)(unsafe.Add(a, _consts[80]))
	kF = *(*int32)(unsafe.Add(a, _consts[84]))
	aB = 4
	bC = kF
	bD = kE
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != aA<<2 {
		goto bq
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[82]))
	dt = *(*int32)(unsafe.Add(a, _consts[80]))
	if f2 != dt+1 {
		goto br
	}
bs:
	gc = 0
	kJ = *(*int32)(unsafe.Add(a, _consts[82]))
	c = d
	bH = 1
	bI = gc
	kK = kJ
	kL = cG
	gd = cH
	aE = gc
	ge = cI
	cw = cv
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH != kK {
		goto bu
	}
	lB = *(*int32)(unsafe.Add(a, _consts[80]))
	if lB != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn4330(m, c+8)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = 0
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(ni)
	H = c
	ig = ge
	i5 = cw
	goto ao
aG:
	kx = *(*int32)(unsafe.Add(a, _consts[82]))
	dl = di
	aA = kx
	dm = di << 2
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, _consts[83]))
	if dl == aA {
		goto bo
	}
	fS = dm + fR
	dn = *(*int32)(unsafe.Add(a, uint32(fS)))
	if dn&3 != 0 {
		do = aA
		goto I
	}
	fT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if -1073741825 < fT {
		do = aA
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = fT&1073741823 | 1073741824
	ky = *(*int32)(unsafe.Add(a, uint32(fS)))
	m.StepsLeft = b - 1
	Fn4327(m, ky, d+8)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, _consts[82]))
	do = kA
I:
	dl = dl + 1
	aA = do
	dm = dm + 4
	goto bw
bq:
	fW = aB + fR
	dq = *(*int32)(unsafe.Add(a, uint32(fW)))
	if dq&3 != 0 {
		dr = bC
		ds = bD
		goto J
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if 1073741823 < uint32(fX) {
		dr = bC
		ds = bD
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = fX & 1023
	fY = 2
	fZ = 1
	*(*int32)(unsafe.Add(a, uint32(fW))) = bC<<(uint(fY)%32) | fZ
	f0 = bD - fZ
	*(*int32)(unsafe.Add(a, _consts[80])) = f0
	f1 = aB >> (uint(fY) % 32)
	*(*int32)(unsafe.Add(a, _consts[84])) = f1
	dr = f1
	ds = f0
J:
	aB = aB + 4
	bC = dr
	bD = ds
	goto bp
br:
	if dt != 0 {
		goto bx
	}
	gb = 1
by:
	*(*int32)(unsafe.Add(a, _consts[82])) = gb
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	goto bs
bx:
	bE = *(*int32)(unsafe.Add(a, _consts[83]))
	f3 = 2
	f4 = 4
	aC = bE + f4
	bF = bE + f2<<(uint(f3)%32) - f4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aC) < uint32(bF) {
		goto bz
	}
bA:
	kI = *(*int32)(unsafe.Add(a, _consts[80]))
	gb = kI + 1
	goto by
bz:
	du = aC - 4
	f5 = aC + (-4 - bE)
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = 4
	f7 = f5 + f6
	aD = du + f6
	kG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if kG&3 != 1 {
		du = aD
		f5 = f7
		goto bB
	}
	dv = bF
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = dv - 4
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dw&3 == 1 {
		dv = bG
		goto bC
	}
	f8 = bG + 4
	if uint32(f8) <= uint32(aD) {
		aC = aD
		bF = f8
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw
	f9 = dw & -4
	kH = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	dx = f7 >> 2
	if 524288 <= uint32(dx) {
		goto bD
	}
	ga = dx
bE:
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = kH&-1073740801 + ga<<10
	if uint32(bE+dt<<(uint(f3)%32)) < uint32(bG) {
		aC = du + 8
		bF = bG
		goto K
	}
	goto bA
bD:
	ga = dx&524287 | 524288
	goto bE
bu:
	kM = *(*int32)(unsafe.Add(a, _consts[83]))
	gf = 2
	gg = kM + bH<<(uint(gf)%32)
	bJ = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = bJ | gf
	gh = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if gh&-1073741824 == 1073741824 {
		goto bF
	}
	gG = bI
	gH = aE
bG:
	bH = bH + 1
	bI = gG
	aE = gH
	goto bt
bF:
	gi = gh & 1073741823
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = gi
	gj = 0
	w = gi
	g = bJ
	x = gj
	y = c + 8
	bK = gj
	z = bI
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = w & 15
	switch dy - 7 {
	case 0:
		goto bH
	case 1:
		goto bI
	default:
	}
	lr = base.B2i32(dy != 10)
	if dy != 10 {
		goto o
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ls&2 == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = lt + 1
	gx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if gx&-1073741824 != 1073741824 {
		goto o
	}
	gy = gx & 1073741823
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gy
	w = gy
	g = aU
	goto L
bJ:
	gG = Y
	gH = X + aE
	goto bG
M:
	goto bJ
p:
	lA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	w = lA
	g = b8
	x = dY
	y = dZ
	bK = d0
	z = d1
	goto L
d:
	if W == 0 {
		goto bK
	}
	gB = W - 1
	gC = gB
	gD = E
	gE = E + gB<<2 + 8
bL:
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF == 0 {
		goto M
	}
	b8 = gF
	dY = gC
	dZ = gD
	d0 = X
	d1 = Y
	goto p
q:
	aV = dT
	b2 = dU
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2 == 0 {
		W = bY
		E = bZ
		X = b0
		Y = b1
		goto d
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(aV+9))))
	if lu&2 != 0 {
		goto bN
	}
bO:
	aV = aV + 16
	b2 = b2 - 1
	goto bM
r:
	gt = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	gu = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if lg&4 != 0 {
		dT = gt
		dU = gu
		bY = aM
		bZ = aN
		b0 = aO
		b1 = aP
		goto q
	}
	V = gt
	bT = gu
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT == 0 {
		W = aM
		E = aN
		X = aO
		Y = aP
		goto d
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(V+8))))
	if lh == 12 {
		goto bQ
	}
	dP = V
bR:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+9)))
	if lj&2 == 0 {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	lk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lk + 1
	gv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if gv&-1073741824 != 1073741824 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = gv & 1073741823
	aR = V
	bU = bT
	bV = aM
	bW = aN
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = aR + 24
	bX = bU - 1
	if bX == 0 {
		b8 = aQ
		dY = bV
		dZ = bW
		d0 = aO
		d1 = aP
		goto p
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aR+32))))
	if ll == 12 {
		goto bS
	}
	dQ = aS
bT:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+9)))
	if ln&2 == 0 {
		aR = aS
		bU = bX
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	lo = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = lo + 1
	gw = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if gw&-1073741824 != 1073741824 {
		aR = aS
		bU = bX
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = gw & 1073741823
	if bV == 1022 {
		goto bU
	}
	dR = bV
	dS = bW
bV:
	*(*int32)(unsafe.Add(a, uint32(dS+dR<<2)+8)) = aT
	aR = aS
	bU = bX
	bV = dR + 1
	bW = dS
	goto s
bH:
	gs = bK + 1
	if 1023 < uint32(w) {
		aL = g
		aM = x
		aN = y
		aO = gs
		aP = z
		goto r
	}
	m.StepsLeft = b - 1
	Fn4328(m, g)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	aL = g
	aM = x
	aN = y
	aO = gs
	aP = z
	goto r
bI:
	aF = bK + 1
	if w&512 != 0 {
		W = x
		E = y
		X = aF
		Y = z
		goto d
	}
	if uint32(w) <= 1023 {
		goto bW
	}
	bL = w
bX:
	if bL&256 != 0 {
		dz = bL
		R = z
		goto O
	}
	kP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+8))
	if kQ == 2 {
		goto bY
	}
bZ:
	kT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dz = kT
	R = 1
O:
	if dz&128 == 0 {
		aH = x
		aI = y
		goto P
	}
	m.StepsLeft = b - 1
	Fn2599(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	kW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	dA = kW
	dB = kV
	A = x
	B = y
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dA == 0 {
		aH = A
		aI = B
		goto P
	}
	bM = *(*int32)(unsafe.Add(a, uint32(dB)))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+9)))
	if kX&2 == 0 {
		bN = A
		bO = B
		goto t
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if gk&65536 == 0 {
		bN = A
		bO = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = gk & -196609
	aG = *(*int32)(unsafe.Add(a, uint32(bM)))
	kY = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = kY + 1
	gl = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if gl&-1073741824 != 1073741824 {
		bN = A
		bO = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = gl & 1073741823
	if A == 1022 {
		goto b1
	}
	dC = A
	dD = B
b2:
	*(*int32)(unsafe.Add(a, uint32(dD+dC<<2)+8)) = aG
	bN = dC + 1
	bO = dD
t:
	dA = dA - 1
	dB = dB + 16
	A = bN
	B = bO
	goto b0
bW:
	m.StepsLeft = b - 1
	Fn4328(m, g)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = kO
	goto bX
bY:
	kR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+188))
	if kS == 0 {
		dz = bL
		R = z
		goto O
	}
	goto bZ
P:
	k1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(k1)+88))
	if gm == 1508 {
		goto b3
	}
	m.StepsLeft = b - 1
	S = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if S == 0 {
		dT = dI
		dU = dJ
		bY = aH
		bZ = aI
		b0 = aF
		b1 = R
		goto q
	}
	la = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = la + 1
	gq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if gq&-1073741824 != 1073741824 {
		dT = dI
		dU = dJ
		bY = aH
		bZ = aI
		b0 = aF
		b1 = R
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = gq & 1073741823
	bS = dI
	dK = dJ
	T = aH
	U = aI
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dK == 0 {
		aL = S
		aM = T
		aN = U
		aO = aF
		aP = R
		goto r
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(bS+9))))
	if lb&2 == 0 {
		dN = T
		dO = U
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(bS)))
	lc = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = lc + 1
	gr = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if gr&-1073741824 != 1073741824 {
		dN = T
		dO = U
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = gr & 1073741823
	if T == 1022 {
		goto b5
	}
	dL = T
	dM = U
b6:
	*(*int32)(unsafe.Add(a, uint32(dM+dL<<2)+8)) = aK
	dN = dL + 1
	dO = dM
Q:
	bS = bS + 16
	dK = dK - 1
	T = dN
	U = dO
	goto b4
b1:
	m.StepsLeft = b - 1
	kZ = Fn4326(m, B)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	dC = 0
	dD = kZ
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn2597(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	dE = k4
	dF = k3
	C = aH
	D = aI
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dE == 0 {
		W = C
		E = D
		X = aF
		Y = R
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dF)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+9)))
	if k5&2 == 0 {
		bQ = C
		bR = D
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if gn&131072 == 0 {
		bQ = C
		bR = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = gn & -196609
	aJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	k6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k6 + 1
	gp = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if gp&-1073741824 != 1073741824 {
		bQ = C
		bR = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = gp & 1073741823
	if C == 1022 {
		goto b8
	}
	dG = C
	dH = D
b9:
	*(*int32)(unsafe.Add(a, uint32(dH+dG<<2)+8)) = aJ
	bQ = dG + 1
	bR = dH
u:
	dE = dE - 1
	dF = dF + 16
	C = bQ
	D = bR
	goto b7
b8:
	m.StepsLeft = b - 1
	k7 = Fn4326(m, D)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	dG = 0
	dH = k7
	goto b9
b5:
	m.StepsLeft = b - 1
	ld = Fn4326(m, U)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	dL = 0
	dM = ld
	goto b6
bQ:
	li = *(*int32)(unsafe.Add(a, uint32(V)))
	dP = li
	goto bR
N:
	V = V + 24
	bT = bT - 1
	goto bP
bS:
	lm = *(*int32)(unsafe.Add(a, uint32(aS)))
	dQ = lm
	goto bT
bU:
	m.StepsLeft = b - 1
	lp = Fn4326(m, bW)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	dR = 0
	dS = lp
	goto bV
o:
	W = x
	E = y
	X = lr + bK
	Y = z
	goto d
ca:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = gz & 1073741823
	aX = aV
	b3 = b2
	b4 = bY
	b5 = bZ
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = aX + 16
	b7 = b3 - 1
	if b7 == 0 {
		b8 = aW
		dY = b4
		dZ = b5
		d0 = b0
		d1 = b1
		goto p
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(aX+25))))
	if lw&2 == 0 {
		aX = b6
		b3 = b7
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b6)))
	lx = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = lx + 1
	gA = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if gA&-1073741824 != 1073741824 {
		aX = b6
		b3 = b7
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = gA & 1073741823
	if b4 == 1022 {
		goto cb
	}
	dV = b4
	dW = b5
cc:
	*(*int32)(unsafe.Add(a, uint32(dW+dV<<2)+8)) = aY
	aX = b6
	b3 = b7
	b4 = dV + 1
	b5 = dW
	goto v
bN:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	lv = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = lv + 1
	gz = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if gz&-1073741824 == 1073741824 {
		goto ca
	}
	goto bO
cb:
	m.StepsLeft = b - 1
	ly = Fn4326(m, b5)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	dV = 0
	dW = ly
	goto cc
bK:
	dX = *(*int32)(unsafe.Add(a, uint32(E)))
	if dX == 0 {
		goto M
	}
	gC = 1021
	gD = dX
	gE = dX + 4092
	goto bL
R:
	m.StepsLeft = b - 1
	Fn4330(m, f+8)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	iV = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = iV
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = iV
	nk = m.G0
	cm = nk - 16
	m.G0 = cm
	nl = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	hK = Fn5983(m, nl, 1, cm+8)
	a = m.M
	b = m.StepsLeft
	if hK != 0 {
		goto cd
	}
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = hL
	iW = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	iX = 1000000000
	iY = base.I64_div_u_s(iW, iX)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = iY
	ol = iW - iY*iX
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = uint32(ol)
	hM = hL
ce:
	m.G0 = cm + 16
	om = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	on = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	eK = 4
	eL = aZ - 1
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = *(*int32)(unsafe.Add(a, _consts[83]))
	if eL == 0 {
		goto cg
	}
	hO = hN + eK
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if hP&3 != 2 {
		goto w
	}
	e = hP & -4
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch hQ&15 - 7 {
	case 0:
		goto ch
	case 1:
		goto ci
	default:
	}
w:
	eK = eK + 4
	eL = eL - 1
	goto cf
bv:
	aZ = *(*int32)(unsafe.Add(a, _consts[82]))
	if bI == 0 {
		f = c
		hI = kL
		hJ = gd
		eJ = aE
		iU = cw
		goto R
	}
	gI = *(*int32)(unsafe.Add(a, _consts[83]))
	b9 = gI + 4
	d2 = 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d2 == aZ {
		goto ck
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b9)))
	if eI&3 != 2 {
		goto S
	}
	a8 = eI & -4
	hG = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if hG&271 != 8 {
		goto S
	}
	nc = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+8))
	if nd == 2 {
		goto cl
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(b9))) = eI | 3
	ng = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	hH = ng | -1073741824
cn:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = hH
S:
	b9 = b9 + 4
	d2 = d2 + 1
	goto cj
ck:
	d3 = 1
	gJ = gI
	ca = aE
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ != d3 {
		goto cp
	}
	iG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = iG
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = iG
	mF = m.G0
	cj = mF - 16
	m.G0 = cj
	mG = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	hm = Fn5983(m, mG, 1, cj+8)
	a = m.M
	b = m.StepsLeft
	if hm != 0 {
		goto cq
	}
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = hn
	iH = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	iI = 1000000000
	iJ = base.I64_div_u_s(iH, iI)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = iJ
	od = iH - iJ*iI
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = uint32(od)
	ho = hn
cr:
	m.G0 = cj + 16
	oe = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	of = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	if ho != 0 {
		goto cs
	}
	iK = oe*-1000000000 - of
ct:
	mH = *(*int32)(unsafe.Add(a, _consts[88]))
	if mH == 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	mO = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[90])) = mO
	a7 = *(*int32)(unsafe.Add(a, _consts[91]))
	if a7 == 0 {
		goto cv
	}
	mR = m.G0
	t = mR - 32
	m.G0 = t
	mS = *(*int32)(unsafe.Add(a, uint32(a7)+184))
	ht = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(mS)+32)) = ht
	hu = *(*int32)(unsafe.Add(a, _consts[88]))
	if hu != 0 {
		goto cw
	}
cx:
	mT = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(a7)+104)) = mT
	*(*int32)(unsafe.Add(a, _consts[88])) = a7
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = cx
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cx
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cx
	mU = *(*int32)(unsafe.Add(a, uint32(a7)+108))
	*(*int32)(unsafe.Add(a, uint32(t))) = mU
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	m.StepsLeft = b - 1
	Fn2675(m, t)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d3 = d3 + 1
	gJ = gK
	ca = hF
	goto co
cp:
	gK = gJ + 4
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = 3
	if gL&gM != gM {
		hF = ca
		goto T
	}
	d4 = 0
	d5 = d4
	h = gL & -4
	k = d4
	l = c + 8
	Z = d4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5&1 != 0 {
		goto cy
	}
cz:
	aa = Z + 1
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch eb&15 - 7 {
	case 0:
		a2 = h
		a3 = k
		a4 = l
		goto x
	case 1:
		goto cA
	default:
		F = k
		s = l
		G = aa
	}
e:
	if F == 0 {
		goto cB
	}
	hh = F - 1
	hi = hh
	hj = s
	hk = s + hh<<2 + 8
cC:
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if hl != 0 {
		d5 = 1
		h = hl
		k = hi
		l = hj
		Z = G
		goto U
	}
cD:
	hF = ca - G
	goto T
y:
	d5 = 1
	h = eC
	k = eD
	l = eE
	Z = eF
	goto U
V:
	a6 = hf
	cf = hg
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf == 0 {
		F = eu
		s = ev
		G = aa
		goto e
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(a6+9))))
	if mz&2 == 0 {
		goto cF
	}
	mA = *(*int32)(unsafe.Add(a, uint32(a6)))
	cg = a6
	ew = cf
	ch = eu
	ci = ev
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = ew - 1
	if ex == 0 {
		eC = mA
		eD = ch
		eE = ci
		eF = aa
		goto y
	}
	ey = cg + 16
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(cg+25))))
	if mB&2 == 0 {
		cg = ey
		ew = ex
		goto W
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ey)))
	if ch == 1022 {
		goto cG
	}
	ez = ch
	eA = ci
cH:
	*(*int32)(unsafe.Add(a, uint32(eA+ez<<2)+8)) = mC
	cg = ey
	ew = ex
	ch = ez + 1
	ci = eA
	goto W
x:
	g9 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if mo&4 != 0 {
		hf = g9
		hg = ha
		eu = a3
		ev = a4
		goto V
	}
	ad = g9
	cc = ha
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == 0 {
		F = a3
		s = a4
		G = aa
		goto e
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(ad+8))))
	if mp == 12 {
		goto cJ
	}
	ep = ad
cK:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+9)))
	if mr&2 != 0 {
		goto cL
	}
	ad = ad + 24
	cc = cc - 1
	goto cI
cA:
	if eb&512 != 0 {
		F = k
		s = l
		G = aa
		goto e
	}
	if eb&128 == 0 {
		eg = k
		eh = l
		goto X
	}
	m.StepsLeft = b - 1
	Fn2599(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	lW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	ec = lW
	ed = lV
	a0 = k
	a1 = l
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec == 0 {
		eg = a0
		eh = a1
		goto X
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ed)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+9)))
	if lX&2 != 0 {
		goto cN
	}
	gV = a0
	gW = a1
cO:
	ec = ec - 1
	ed = ed + 16
	a0 = gV
	a1 = gW
	goto cM
cP:
	if d6&15 != 10 {
		F = k
		s = l
		G = Z
		goto e
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if lS&2 == 0 {
		F = k
		s = l
		G = Z
		goto e
	}
	lT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eC = lT
	eD = k
	eE = l
	eF = Z
	goto y
cy:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(1073741823 < uint32(d6))|base.B2i32(d6&1073740800 == 0) != 0 {
		goto cP
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gN & 1023
	gO = int32(uint32(gN)>>10) & 1048575
	lC = *(*int32)(unsafe.Add(a, _consts[82]))
	if 524288 <= uint32(lC) {
		goto cQ
	}
	lL = 11253744
	lM = *(*int32)(unsafe.Add(a, _consts[83]))
	ea = 2
	gS = lM + gO<<(uint(ea)%32)
	lN = 11253752
	lO = *(*int32)(unsafe.Add(a, _consts[84]))
	gT = 1
	*(*int32)(unsafe.Add(a, uint32(gS))) = lO<<(uint(ea)%32) | gT
	lP = 11253768
	lQ = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = lQ - gT
	lR = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = (gS - lR) >> (uint(ea) % 32)
cR:
	goto cz
cQ:
	lD = *(*int32)(unsafe.Add(a, _consts[83]))
	d7 = lD + gO<<2
	lE = *(*int32)(unsafe.Add(a, uint32(d7)))
	if lE&-4 != h {
		goto cS
	}
	d9 = d7
cT:
	lG = 11253752
	lH = *(*int32)(unsafe.Add(a, _consts[84]))
	gQ = 2
	gR = 1
	*(*int32)(unsafe.Add(a, uint32(d9))) = lH<<(uint(gQ)%32) | gR
	lI = 11253768
	lJ = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = lJ - gR
	lK = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = (d9 - lK) >> (uint(gQ) % 32)
	goto cR
cS:
	d8 = d7
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = d8 + 2097152
	lF = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[86])))
	if h != lF&-4 {
		d8 = gP
		goto cU
	}
	d9 = gP
	goto cT
X:
	l1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	r = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if r == 0 {
		hf = gX
		hg = gY
		eu = eg
		ev = eh
		goto V
	}
	cb = gX
	ei = gY
	ab = eg
	ac = eh
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ei != 0 {
		goto cW
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(1073741823 < uint32(g1))|base.B2i32(g1&1073740800 == 0) != 0 {
		a2 = r
		a3 = ab
		a4 = ac
		goto x
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g2 & 1023
	g3 = int32(uint32(g2)>>10) & 1048575
	l8 = *(*int32)(unsafe.Add(a, _consts[82]))
	if 524288 <= uint32(l8) {
		goto cX
	}
	mh = 11253744
	mi = *(*int32)(unsafe.Add(a, _consts[83]))
	eo = 2
	g7 = mi + g3<<(uint(eo)%32)
	mj = 11253752
	mk = *(*int32)(unsafe.Add(a, _consts[84]))
	g8 = 1
	*(*int32)(unsafe.Add(a, uint32(g7))) = mk<<(uint(eo)%32) | g8
	ml = 11253768
	mm = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = mm - g8
	mn = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = (g7 - mn) >> (uint(eo) % 32)
cY:
	a2 = r
	a3 = ab
	a4 = ac
	goto x
cN:
	lY = *(*int32)(unsafe.Add(a, uint32(gU)))
	if a0 == 1022 {
		goto cZ
	}
	ee = a0
	ef = a1
c0:
	*(*int32)(unsafe.Add(a, uint32(ef+ee<<2)+8)) = lY
	gV = ee + 1
	gW = ef
	goto cO
cZ:
	m.StepsLeft = b - 1
	lZ = Fn4326(m, a1)
	a = m.M
	b = m.StepsLeft
	l0 = m.ExcPending
	if l0 != 0 {
		goto a
	}
	ee = 0
	ef = lZ
	goto c0
cW:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cb+9))))
	if l4&2 != 0 {
		goto c1
	}
	gZ = ab
	g0 = ac
c2:
	cb = cb + 16
	ei = ei - 1
	ab = gZ
	ac = g0
	goto cV
c1:
	l5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ab == 1022 {
		goto c3
	}
	ej = ab
	ek = ac
c4:
	*(*int32)(unsafe.Add(a, uint32(ek+ej<<2)+8)) = l5
	gZ = ej + 1
	g0 = ek
	goto c2
c3:
	m.StepsLeft = b - 1
	l6 = Fn4326(m, ac)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	ej = 0
	ek = l6
	goto c4
cX:
	l9 = *(*int32)(unsafe.Add(a, _consts[83]))
	el = l9 + g3<<2
	ma = *(*int32)(unsafe.Add(a, uint32(el)))
	if ma&-4 != r {
		goto c5
	}
	en = el
c6:
	mc = 11253752
	md = *(*int32)(unsafe.Add(a, _consts[84]))
	g5 = 2
	g6 = 1
	*(*int32)(unsafe.Add(a, uint32(en))) = md<<(uint(g5)%32) | g6
	me = 11253768
	mf = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = mf - g6
	mg = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = (en - mg) >> (uint(g5) % 32)
	goto cY
c5:
	em = el
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = em + 2097152
	mb = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[86])))
	if r != mb&-4 {
		em = g4
		goto c7
	}
	en = g4
	goto c6
cJ:
	mq = *(*int32)(unsafe.Add(a, uint32(ad)))
	ep = mq
	goto cK
cL:
	ms = *(*int32)(unsafe.Add(a, uint32(ep)))
	hb = ad
	hc = cc
	cd = a3
	ce = a4
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = hb + 24
	hd = hc
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = hd - 1
	if eq == 0 {
		eC = ms
		eD = cd
		eE = ce
		eF = aa
		goto y
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(a5+8))))
	if mt == 12 {
		goto da
	}
	er = a5
db:
	he = a5 + 24
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(er)+9)))
	if mv&2 == 0 {
		a5 = he
		hd = eq
		goto c9
	}
	mw = *(*int32)(unsafe.Add(a, uint32(er)))
	if cd == 1022 {
		goto dc
	}
	es = cd
	et = ce
dd:
	*(*int32)(unsafe.Add(a, uint32(et+es<<2)+8)) = mw
	hb = he - 24
	hc = eq
	cd = es + 1
	ce = et
	goto c8
da:
	mu = *(*int32)(unsafe.Add(a, uint32(a5)))
	er = mu
	goto db
dc:
	m.StepsLeft = b - 1
	mx = Fn4326(m, ce)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	es = 0
	et = mx
	goto dd
cF:
	a6 = a6 + 16
	cf = cf - 1
	goto cE
cG:
	m.StepsLeft = b - 1
	mD = Fn4326(m, ci)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	ez = 0
	eA = mD
	goto cH
cB:
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if eB == 0 {
		goto cD
	}
	hi = 1021
	hj = eB
	hk = eB + 4092
	goto cC
cq:
	*(*int32)(unsafe.Add(a, _consts[9])) = hm
	ho = -1
	goto cr
cs:
	iK = 0
	goto ct
Y:
	iL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = iL
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = iL
	m5 = m.G0
	ck = m5 - 16
	m.G0 = ck
	m6 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	hy = Fn5983(m, m6, 1, ck+8)
	a = m.M
	b = m.StepsLeft
	if hy != 0 {
		goto de
	}
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = hz
	iM = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	iN = 1000000000
	iO = base.I64_div_u_s(iM, iN)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = iO
	og = iM - iO*iN
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = uint32(og)
	hA = hz
df:
	m.G0 = ck + 16
	m7 = 11253800
	oh = *(*int64)(unsafe.Add(a, _consts[94]))
	oi = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	oj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if hA != 0 {
		goto dg
	}
	iP = oi + oj*1000000000
dh:
	*(*int64)(unsafe.Add(a, _consts[94])) = oh + iK + iP
	hB = 1
	m8 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if m8 != hB {
		f = c
		hI = hB
		hJ = gd
		eJ = ca
		iU = cw
		goto R
	}
	m.StepsLeft = b - 1
	Fn4329(m)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = iQ
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = iQ
	na = m.G0
	cl = na - 16
	m.G0 = cl
	nb = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	hC = Fn5983(m, nb, 1, cl+8)
	a = m.M
	b = m.StepsLeft
	if hC != 0 {
		goto di
	}
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = hD
	iR = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	iS = 1000000000
	iT = base.I64_div_u_s(iR, iS)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = iT
	ok = iR - iT*iS
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = uint32(ok)
	hE = hD
dj:
	m.G0 = cl + 16
	iu = hE
	cu = c
	jb = cw
	goto z
cu:
	eG = aZ - 1
	eH = 4
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eG == 0 {
		goto Y
	}
	mI = *(*int32)(unsafe.Add(a, _consts[83]))
	hp = mI + eH
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = 3
	if hq&hr != hr {
		goto Z
	}
	o = hq & -4
	*(*int32)(unsafe.Add(a, uint32(hp))) = o
	hs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hs&256 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hs | 256
	mJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mJ + 1
	mK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+8))
	m.StepsLeft = b - 1
	m.T0[mL].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mN - 1
Z:
	eG = eG - 1
	eH = eH + 4
	goto dk
dl:
	ae = mP
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if mW == 1 {
		goto dn
	}
	goto Y
cv:
	m.StepsLeft = b - 1
	mP = Fn4331(m)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto dl
cw:
	*(*int32)(unsafe.Add(a, uint32(hu)+180)) = ht
	goto cx
dn:
	mX = 11253816
	mY = *(*int32)(unsafe.Add(a, _consts[89]))
	hv = 1
	*(*int32)(unsafe.Add(a, _consts[89])) = mY + hv
	hw = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = hw
	mZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	hx = mZ - hv
	*(*int32)(unsafe.Add(a, uint32(ae))) = hx
	if hx == hw {
		goto do
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if m1&-1008 != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4321(m, ae)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
aa:
	m.StepsLeft = b - 1
	m3 = Fn4331(m)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	ae = m3
	goto dm
do:
	m.StepsLeft = b - 1
	Fn2636(m, ae)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto aa
de:
	*(*int32)(unsafe.Add(a, _consts[9])) = hy
	hA = -1
	goto df
dg:
	iP = 0
	goto dh
di:
	*(*int32)(unsafe.Add(a, _consts[9])) = hC
	hE = -1
	goto dj
dp:
	hH = hG | 256
	goto cn
cl:
	ne = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+188))
	if nf == 0 {
		goto dp
	}
	goto cm
cd:
	*(*int32)(unsafe.Add(a, _consts[9])) = hK
	hM = -1
	goto ce
cg:
	hU = 4
	hV = hN + hU
	cn = hV
	eM = hV
	eN = aZ<<2 - hU
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN != 0 {
		goto dr
	}
	iZ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = iZ
	nI = m.G0
	co = nI - 16
	m.G0 = co
	nJ = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	hZ = Fn5983(m, nJ, 1, co+8)
	a = m.M
	b = m.StepsLeft
	if hZ != 0 {
		goto ds
	}
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = h0
	i0 = *(*int64)(unsafe.Add(a, uint32(co)+8))
	i1 = 1000000000
	i2 = base.I64_div_u_s(i0, i1)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = i2
	oo = i0 - i2*i1
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = uint32(oo)
	h1 = h0
dt:
	m.G0 = co + 16
	nK = 11253776
	nL = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = nL + eJ
	nM = 11253808
	op = *(*int64)(unsafe.Add(a, _consts[98]))
	if hM != 0 {
		goto du
	}
	i3 = on*-1000000000 - om
dv:
	oq = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	or = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if h1 != 0 {
		goto dw
	}
	i4 = oq + or*1000000000
dx:
	*(*int64)(unsafe.Add(a, _consts[98])) = op + i3 + i4
	nN = 0
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(nN)
	eP = f
	h2 = hI
	h3 = hJ
	eQ = eJ + ge
	e0 = iU
	goto al
ch:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hQ&-32 | 17
	m.StepsLeft = b - 1
	Fn4476(m, e)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	goto w
ci:
	nm = *(*int32)(unsafe.Add(a, _consts[99]))
	nn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hR = 2
	*(*int32)(unsafe.Add(a, uint32(nm+nn<<(uint(hR)%32)))) = e | 1
	no = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = no&-32 | 17
	np = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = e - nq | hR
	hS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hS&512 == 0 {
		goto dy
	}
dz:
	nw = *(*int32)(unsafe.Add(a, _consts[99]))
	nx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ny = 11253032
	nz = *(*int32)(unsafe.Add(a, _consts[100]))
	hT = 1
	*(*int32)(unsafe.Add(a, uint32(nw+nx<<2))) = nz<<(uint(hT)%32) | hT
	nA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[100])) = nA
	goto w
dy:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hS | 512
	nr = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nr + 1
	ns = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+4))
	m.StepsLeft = b - 1
	m.T0[nt].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	nv = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nv - 1
	goto dz
dr:
	hW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if hW&3 == 2 {
		goto dA
	}
dB:
	eO = 4
	cn = cn + eO
	eM = eM + eO
	eN = eN - eO
	goto dq
dA:
	nC = 11253752
	nD = *(*int32)(unsafe.Add(a, _consts[84]))
	hX = 2
	hY = 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nD<<(uint(hX)%32) | hY
	nE = 11253768
	nF = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = nF - hY
	nG = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = (eM - nG) >> (uint(hX) % 32)
	m.StepsLeft = b - 1
	Fn4610(m, hW&-4)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	goto dB
ds:
	*(*int32)(unsafe.Add(a, _consts[9])) = hZ
	h1 = -1
	goto dt
du:
	i3 = 0
	goto dv
dw:
	i4 = 0
	goto dx
am:
	if eR != 0 {
		goto dC
	}
	ie = 1
dD:
	*(*int32)(unsafe.Add(a, _consts[82])) = ie
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	goto an
dC:
	cp = *(*int32)(unsafe.Add(a, _consts[83]))
	h6 = 2
	h7 = 4
	a9 = cp + h7
	cq = cp + h5<<(uint(h6)%32) - h7
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a9) < uint32(cq) {
		goto dE
	}
dF:
	nQ = *(*int32)(unsafe.Add(a, _consts[80]))
	ie = nQ + 1
	goto dD
dE:
	eS = a9 - 4
	h8 = a9 + (-4 - cp)
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = 4
	ia = h8 + h9
	ba = eS + h9
	nO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if nO&3 != 1 {
		eS = ba
		h8 = ia
		goto dG
	}
	eT = cq
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = eT - 4
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if eU&3 == 1 {
		eT = cr
		goto dH
	}
	ib = cr + 4
	if uint32(ib) <= uint32(ba) {
		a9 = ba
		cq = ib
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eU
	ic = eU & -4
	nP = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	eV = ia >> 2
	if 524288 <= uint32(eV) {
		goto dI
	}
	id = eV
dJ:
	*(*int32)(unsafe.Add(a, uint32(ic)+4)) = nP&-1073740801 + id<<10
	if uint32(cp+eR<<(uint(h6)%32)) < uint32(cr) {
		a9 = eS + 8
		cq = cr
		goto ab
	}
	goto dF
dI:
	id = eV&524287 | 524288
	goto dJ
aq:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if bc == 0 {
		goto i
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if nT == 1 {
		goto i
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bb)))
	nV = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	ii = base.I32_div_s(nU-nV, int32(28))
	ij = 0
	eW = ij
	eX = ij
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nW = *(*int32)(unsafe.Add(a, uint32(bc)+84))
	if uint32(nW) <= uint32(eW) {
		goto i
	}
	nX = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	eY = nX + eX
	nY = *(*int32)(unsafe.Add(a, uint32(eY+4)))
	if uint32(ii) < uint32(nY) {
		goto i
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(eY+8)))
	if uint32(nZ) <= uint32(ii) {
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(eY)))
	if ik&6 != 0 {
		goto f
	}
	il = bb + ik&-8
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(il)+9)))
	if n0&2 == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if im == 26 {
		goto dL
	}
	io = cs
	ip = im
dM:
	if ip&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4321(m, io)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
f:
	eW = eW + 1
	eX = eX + 12
	goto dK
i:
	ih = bb + 32
	goto ap
dL:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+17)))
	if n1&2 == 0 {
		goto f
	}
	in = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(in)+4))
	io = in
	ip = n2
	goto dM
ar:
	*(*int32)(unsafe.Add(a, _consts[9])) = ir
	it = -1
	goto as
at:
	ja = 0
	goto au
az:
	jc = 0
	goto aA
}
func Fn4580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, e, g, p, h, q, r, F, i, s, t, f, j, G, H int32
	var u, v, I, J, K, L, N, O, c, w, P, k, Q, x, l, R int32
	var y, z, A, n, S, B, T, C, U, D, E, V, W, X int32
	o = 8
	if uint32(l2) <= uint32(o) {
		goto d
	}
	d = l2
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l2) <= 3072 {
		goto f
	}
	if uint32(l2) <= 2093056 {
		goto g
	}
	m.StepsLeft = b - 1
	N = Fn4576(m, l0, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
b:
	if l3 != 0 {
		goto h
	}
i:
	w = l1 & 2097151
	if w == 0 {
		goto j
	}
	k = l1 & -2097152
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != l0 {
		goto k
	}
	x = int32(uint32(w) >> 12)
	l = *(*int32)(unsafe.Add(a, uint32(k|x<<2)+416))
	if l < 0 {
		goto l
	}
	if l1&4095 != 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = l & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T - C<<12
	m.StepsLeft = b - 1
	Fn4578(m, l0, k, x, C)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(D) < uint32(e) {
		goto n
	}
	E = D
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	m.StepsLeft = b
	return c
d:
	d = o
	goto e
m:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = d - 1
	if uint32(l2) <= 64 {
		goto q
	}
	p = base.I32_clz(g)
	h = int32(uint32(g)>>(uint(29-p)%32)) - p<<2 + 104
r:
	q = h << 2
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = r + F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if uint32(i) < uint32(e) {
		goto s
	}
	s = i
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	t = l0 + q + 20
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	I = Fn4574(m, l0, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto b
q:
	h = int32(uint32(g) >> 3)
	goto r
s:
	s = e
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	c = f
	goto b
v:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(f+r-4)))
	u = G ^ H
	v = 16711935
	if j != base.I32_rotr(u&v, int32(8))|base.I32_rotr(u, int32(24))&v {
		goto p
	}
	goto w
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	K = Fn4575(m, l0, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto b
h:
	base.MemoryCopy(m, c, l1, l3)
	goto i
j:
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4577(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = l << 2 & 124
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R - z
	A = l0 + y
	n = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = 16711935
	*(*int32)(unsafe.Add(a, uint32(l1+z-4))) = S ^ (base.I32_rotr(n, int32(24))&B | base.I32_rotr(n&B, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l1
	goto c
n:
	E = e
	goto o
}
func Fn4796(m *base.Module, l0 int32) {
	aj := m.StepsLeft
	a := m.M
	var s, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, t, gH, d, ar, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, c, u, gT, as, b, gU, gV, gW, gX, gY, gZ, v int32
	var at, g0, hJ, g1, w, e, au, av, x, ak, aw, ax, ay, az, g2, g3 int32
	var y, j, aA, g4, z, aB, g5, A, aC, g6, aD, hK, B, aE, aF, C int32
	var f, aG, aH, aI, aJ, al, aK, g, aL, am, aM, aN, aO, aP, h, aQ int32
	var aR, aS, an, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, k, a3, l int32
	var a4, a5, a6, a7, a8, ao, a9, ba, bb, n, bc, bd, o, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, p, bq, q, br, bs, D, bt int32
	var bu, i, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, r, bK, bL, bM, bN, bO, ap, bP, bQ, aq, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, g7, g8, E, b3, g9, ha, F, b4, hb int32
	var G, b5, hc, hd, hL, H, b6, b7, he, I, b8, b9, ca, cb, hf, hg int32
	var J, cc, hh, K, cd, hi, L, ce, hj, cf, hM, N, cg, ch, O, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, hk, hl, P, dF, hm, hn, Q, dG, ho, R, dH, hp int32
	var hq, hN, hr, S, dI, T, dJ, dK, dL, dM, dN, hs, ht, U, dO, hu int32
	var V, dP, hv, W, dQ, hw, dR, hO, X, dS, Y, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, hx, hy, Z, fh, hz, hA, aa, fi, hB, ab, fj, hC, fk, hP, hD int32
	var ac, fl, ad, fm, hE, hF, ae, fn, hG, af, fo, hH, ag, fp, hI, hQ int32
	var fq, fr, ah, fs, ft, fu, ai, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, hR int32
	s = 10317872
	for {
		aj--
		if aj < 0 {
			aj = base.StepsOut(m, aj)
		}
		f6 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
		f7 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		f8 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		f9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		ga = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		gb = *(*int32)(unsafe.Add(a, uint32(l0)+188))
		gc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		gd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		ge = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		gf = *(*int32)(unsafe.Add(a, uint32(l0)+168))
		gg = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		gh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		gi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		gj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		gk = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		gl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		gm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		gp = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		gq = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		gr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		gt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		gv = *(*int32)(unsafe.Add(a, uint32(l0)+184))
		gw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		gx = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		gy = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		gz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		gA = gv ^ (gw ^ (gx ^ (gy ^ gz)))
		gB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		gC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
		gD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		gE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		gF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		gG = gB ^ (gC ^ (gD ^ (gE ^ gF)))
		t = gA ^ gG
		gH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		d = 22
		ar = base.I32_rotl(t^gH, d)
		gI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		gJ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		gK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		gM = *(*int32)(unsafe.Add(a, uint32(l0)))
		gN = gI ^ (gJ ^ (gK ^ (gL ^ gM)))
		gO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
		gP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		gQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		gR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		gS = gO ^ (gP ^ (gQ ^ gR ^ gH))
		c = 1
		u = gN ^ base.I32_rotl(gS, c)
		gT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		as = base.I32_rotl(u^gT, d)
		b = -1
		gU = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		gV = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		gW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		gX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		gY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		gZ = gU ^ (gV ^ (gW ^ (gX ^ gY)))
		v = gZ ^ base.I32_rotl(gG, c)
		at = gM ^ v
		g0 = ar&(as^b) ^ at
		*(*int32)(unsafe.Add(a, uint32(l0))) = g0
		hJ = *(*int32)(unsafe.Add(a, uint32(s)))
		g1 = gq ^ (gr ^ (gs ^ (gu ^ gt)))
		w = gA ^ base.I32_rotl(g1, c)
		e = 7
		au = base.I32_rotl(gU^w, e)
		av = au ^ as&(at^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = av
		x = gS ^ gZ
		ak = 11
		aw = base.I32_rotl(gp^x, ak)
		ax = aw ^ at&(au^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ax
		ay = au&(aw^b) ^ ar
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ay
		az = aw&(ar^b) ^ as
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = az
		g2 = gf ^ (gg ^ (gh ^ (gi ^ gT)))
		g3 = gb ^ (gp ^ (gc ^ (ge ^ gd)))
		y = g2 ^ base.I32_rotl(g3, c)
		j = 21
		aA = base.I32_rotl(gl^y, j)
		g4 = gj ^ (gk ^ (gl ^ (gm ^ gn)))
		z = g1 ^ g4
		aB = base.I32_rotl(gE^z, d)
		g5 = f6 ^ (f7 ^ (f8 ^ (f9 ^ ga)))
		A = g2 ^ g5
		aC = gu ^ A
		g6 = aA&(aB^b) ^ aC
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g6
		aD = g0 ^ hJ
		*(*int32)(unsafe.Add(a, uint32(l0))) = aD
		hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
		B = g3 ^ gN
		aE = base.I32_rotl(f6^B, e)
		aF = aE ^ aB&(aC^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = aF
		C = g4 ^ base.I32_rotl(g5, c)
		f = 10
		aG = base.I32_rotl(gw^C, f)
		aH = aG ^ aC&(aE^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aH
		aI = aE&(aG^b) ^ aA
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aI
		aJ = aG&(aA^b) ^ aB
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aJ
		al = 2
		aK = base.I32_rotl(A^gs, al)
		g = 31
		aL = base.I32_rotl(t^gO, g)
		am = 23
		aM = base.I32_rotl(z^gC, am)
		aN = aK ^ aL&(aM^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aN
		aO = base.I32_rotl(w^gX, f)
		aP = aO ^ aM&(aK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aP
		h = 14
		aQ = base.I32_rotl(C^gz, h)
		aR = aQ ^ aK&(aO^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
		aS = base.I32_rotl(v^gK, c)
		an = 30
		aT = base.I32_rotl(y^gj, an)
		aU = base.I32_rotl(u^gg, d)
		aV = aS ^ aT&(aU^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = aV
		aW = base.I32_rotl(f9^B, f)
		aX = aW ^ aU&(aS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aX
		aY = base.I32_rotl(x^ge, h)
		aZ = aY ^ aS&(aW^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aZ
		a0 = aO&(aQ^b) ^ aL
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a0
		a1 = aQ&(aL^b) ^ aM
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a1
		a2 = base.I32_rotl(z^gF, c)
		k = 13
		a3 = base.I32_rotl(x^gc, k)
		l = 3
		a4 = base.I32_rotl(y^gm, l)
		a5 = a2 ^ a3&(a4^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a5
		a6 = aT ^ aW&(aY^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a6
		a7 = aY&(aT^b) ^ aU
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a7
		a8 = u ^ gi
		ao = 12
		a9 = base.I32_rotl(C^gx, ao)
		ba = base.I32_rotl(t^gQ, l)
		bb = a8 ^ a9&(ba^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bb
		n = 9
		bc = base.I32_rotl(v^gI, n)
		bd = bc ^ a4&(a2^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bd
		o = 4
		be = base.I32_rotl(w^gV, o)
		bf = be ^ a2&(bc^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bf
		bg = bc&(be^b) ^ a3
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bg
		bh = be&(a3^b) ^ a4
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
		bi = g6 ^ hK
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
		bj = base.I32_rotl(A^gq, n)
		bk = bj ^ ba&(a8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bk
		bl = base.I32_rotl(f7^B, o)
		bm = bl ^ a8&(bj^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bm
		bn = bj&(bl^b) ^ a9
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bn
		bo = ba ^ bl&(a9^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo
		bp = base.I32_rotl(ga^B, h)
		p = 5
		bq = base.I32_rotl(u^gh, p)
		q = 18
		br = base.I32_rotl(v^gL, q)
		bs = bp ^ bq&(br^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bs
		D = 8
		bt = base.I32_rotl(t^gP, D)
		bu = bt&(bq^b) ^ br
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bu
		i = 28
		bv = base.I32_rotl(C^gv, i)
		bw = bq ^ bv&(bt^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bw
		bx = bt ^ bp&(bv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bx
		by = bv ^ br&(bp^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
		bz = base.I32_rotl(w^gY, k)
		bA = base.I32_rotl(z^gD, p)
		bB = base.I32_rotl(A^gt, q)
		bC = bz ^ bA&(bB^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bC
		bD = base.I32_rotl(y^gk, e)
		bE = bD&(bA^b) ^ bB
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bE
		bF = base.I32_rotl(x^gb, i)
		bG = bF&(bD^b) ^ bA
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bG
		bH = bz&(bF^b) ^ bD
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bH
		bI = bB&(bz^b) ^ bF
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bI
		bJ = base.I32_rotl(y^gn, g)
		r = 20
		bK = base.I32_rotl(f8^B, r)
		bL = base.I32_rotl(x^gd, i)
		bM = bJ ^ bK&(bL^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bM
		bN = base.I32_rotl(A^gr, j)
		bO = bN&(bK^b) ^ bL
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bO
		ap = 27
		bP = base.I32_rotl(C^gy, ap)
		bQ = base.I32_rotl(v^gJ, r)
		aq = 19
		bR = base.I32_rotl(w^gW, aq)
		bS = bP ^ bQ&(bR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bS
		bT = base.I32_rotl(t^gR, g)
		bU = bT ^ bR&(bP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bU
		bV = base.I32_rotl(u^gf, c)
		bW = bV ^ bL&(bJ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bW
		bX = bJ&(bV^b) ^ bN
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bX
		bY = bK ^ bV&(bN^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bY
		bZ = base.I32_rotl(z^gB, c)
		b0 = bZ ^ bP&(bT^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b0
		b1 = bT&(bZ^b) ^ bQ
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b1
		b2 = bR ^ bZ&(bQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b2
		g7 = bX ^ (bf ^ (a1 ^ ax) ^ bx)
		g8 = bo ^ (aX ^ aJ) ^ bE ^ bS
		E = g7 ^ g8
		b3 = base.I32_rotl(E^bn, d)
		g9 = bs ^ (a5 ^ (aR ^ aD)) ^ bM
		ha = aV ^ aI ^ bn ^ bG ^ b2
		F = g9 ^ base.I32_rotl(ha, c)
		b4 = base.I32_rotl(F^aP, d)
		hb = bd ^ (a0 ^ av) ^ by ^ bW
		G = hb ^ base.I32_rotl(g8, c)
		b5 = aD ^ G
		hc = b3&(b4^b) ^ b5
		*(*int32)(unsafe.Add(a, uint32(l0))) = hc
		hd = s + D
		hL = *(*int32)(unsafe.Add(a, uint32(hd)))
		H = ha ^ hb
		b6 = base.I32_rotl(bH^H, ak)
		b7 = b6&(b3^b) ^ b4
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b7
		he = bb ^ (bi ^ aZ) ^ bC ^ bU
		I = g7 ^ base.I32_rotl(he, c)
		b8 = base.I32_rotl(bW^I, e)
		b9 = b5&(b8^b) ^ b6
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = b9
		ca = b8&(b6^b) ^ b3
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ca
		cb = b8 ^ b4&(b5^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cb
		hf = bu ^ (bh ^ (az ^ aP)) ^ bO
		hg = bm ^ (a7 ^ aH) ^ bH ^ b1
		J = hf ^ base.I32_rotl(hg, c)
		cc = base.I32_rotl(bg^J, j)
		hh = bw ^ (bg ^ (aN ^ ay)) ^ bY
		K = he ^ hh
		cd = base.I32_rotl(aX^K, d)
		hi = bk ^ (a6 ^ aF) ^ bI ^ b0
		L = hf ^ hi
		ce = bi ^ L
		hj = cc&(cd^b) ^ ce
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hj
		cf = hc ^ hL
		*(*int32)(unsafe.Add(a, uint32(l0))) = cf
		hM = *(*int32)(unsafe.Add(a, uint32(hd)+4))
		N = hh ^ base.I32_rotl(hi, c)
		cg = base.I32_rotl(bx^N, f)
		ch = cg&(cc^b) ^ cd
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ch
		O = hg ^ g9
		ci = base.I32_rotl(b0^O, e)
		cj = cg ^ ce&(ci^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cj
		ck = ci&(cg^b) ^ cc
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ck
		cl = base.I32_rotl(N^ax, h)
		cm = base.I32_rotl(L^bb, al)
		cn = base.I32_rotl(I^a0, f)
		co = cl ^ cm&(cn^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = co
		cp = ci ^ cd&(ce^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cp
		cq = base.I32_rotl(K^bE, am)
		cr = cn ^ cq&(cm^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cr
		cs = base.I32_rotl(E^b2, g)
		ct = cl&(cs^b) ^ cq
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ct
		cu = cs&(cq^b) ^ cm
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cu
		cv = base.I32_rotl(H^aH, h)
		cw = base.I32_rotl(G^a5, c)
		cx = base.I32_rotl(O^a6, f)
		cy = cv ^ cw&(cx^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cy
		cz = cn&(cl^b) ^ cs
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cz
		cA = base.I32_rotl(F^bu, d)
		cB = cx ^ cA&(cw^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cB
		cC = base.I32_rotl(J^bY, an)
		cD = cv&(cC^b) ^ cA
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cD
		cE = cC&(cA^b) ^ cw
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cE
		cF = base.I32_rotl(K^aJ, c)
		cG = base.I32_rotl(H^bm, k)
		cH = base.I32_rotl(J^aN, l)
		cI = cF ^ cG&(cH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = cI
		cJ = cC ^ cx&(cv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cJ
		cK = base.I32_rotl(bM^G, n)
		cL = base.I32_rotl(by^I, o)
		cM = cK&(cL^b) ^ cG
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cM
		cN = cL&(cG^b) ^ cH
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cN
		cO = cL ^ cF&(cK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cO
		cP = hj ^ hM
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cP
		cQ = F ^ az
		cR = base.I32_rotl(N^bf, ao)
		cS = base.I32_rotl(E^aV, l)
		cT = cQ ^ cR&(cS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cT
		cU = cH&(cF^b) ^ cK
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cU
		cV = base.I32_rotl(bI^O, o)
		cW = cS ^ cV&(cR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cW
		cX = base.I32_rotl(L^bU, n)
		cY = cR ^ cX&(cV^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = cY
		cZ = cV ^ cQ&(cX^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cZ
		c0 = base.I32_rotl(O^aF, h)
		c1 = base.I32_rotl(F^bh, p)
		c2 = base.I32_rotl(G^aR, q)
		c3 = c0 ^ c1&(c2^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c3
		c4 = cS&(cQ^b) ^ cX
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c4
		c5 = base.I32_rotl(bG^E, D)
		c6 = c5&(c1^b) ^ c2
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c6
		c7 = base.I32_rotl(N^bX, i)
		c8 = c1 ^ c7&(c5^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c8
		c9 = c5 ^ c0&(c7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c9
		da = c7 ^ c2&(c0^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = da
		db = base.I32_rotl(K^bo, p)
		dc = base.I32_rotl(H^b1, i)
		dd = base.I32_rotl(J^bw, e)
		de = db ^ dc&(dd^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = de
		df = base.I32_rotl(I^av, k)
		dg = base.I32_rotl(L^aZ, q)
		dh = df ^ db&(dg^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = dh
		di = dd&(db^b) ^ dg
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = di
		dj = df&(dc^b) ^ dd
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dj
		dk = dg&(df^b) ^ dc
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = dk
		dl = base.I32_rotl(J^ay, g)
		dm = base.I32_rotl(O^bk, r)
		dn = base.I32_rotl(H^a7, i)
		do = dl ^ dm&(dn^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = do
		dp = base.I32_rotl(L^bC, j)
		dq = dp&(dm^b) ^ dn
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = dq
		dr = base.I32_rotl(F^bO, c)
		ds = dm ^ dr&(dp^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ds
		dt = dn&(dl^b) ^ dr
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dt
		du = dl&(dr^b) ^ dp
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = du
		dv = base.I32_rotl(N^a1, ap)
		dw = base.I32_rotl(G^bs, r)
		dx = base.I32_rotl(I^bd, aq)
		dy = dv ^ dw&(dx^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = dy
		dz = base.I32_rotl(E^aI, g)
		dA = dz ^ dx&(dv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dA
		dB = base.I32_rotl(K^bS, c)
		dC = dx ^ dB&(dw^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dC
		dD = dv&(dz^b) ^ dB
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dD
		dE = dz&(dB^b) ^ dw
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dE
		hk = du ^ (cO ^ (ct ^ b9) ^ c9)
		hl = cW ^ (cB ^ ch) ^ di ^ dy
		P = hk ^ hl
		dF = base.I32_rotl(P^cY, d)
		hm = c3 ^ (cI ^ (co ^ cf)) ^ do
		hn = cE ^ ck ^ cY ^ de ^ dC
		Q = hm ^ base.I32_rotl(hn, c)
		dG = base.I32_rotl(Q^cr, d)
		ho = cU ^ (cz ^ cb) ^ da ^ dt
		R = ho ^ base.I32_rotl(hl, c)
		dH = cf ^ R
		hp = dF&(dG^b) ^ dH
		*(*int32)(unsafe.Add(a, uint32(l0))) = hp
		hq = s + 16
		hN = *(*int32)(unsafe.Add(a, uint32(hq)))
		hr = cT ^ (cP ^ cy) ^ dh ^ dA
		S = hk ^ base.I32_rotl(hr, c)
		dI = base.I32_rotl(dt^S, e)
		T = hn ^ ho
		dJ = base.I32_rotl(dj^T, ak)
		dK = dI&(dJ^b) ^ dF
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = dK
		dL = dJ&(dF^b) ^ dG
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dL
		dM = dI ^ dG&(dH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dM
		dN = dH&(dI^b) ^ dJ
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dN
		hs = c6 ^ (cN ^ (b7 ^ cr)) ^ dq
		ht = cZ ^ (cD ^ cj) ^ dj ^ dE
		U = hs ^ base.I32_rotl(ht, c)
		dO = base.I32_rotl(cM^U, j)
		hu = c8 ^ (cM ^ (cu ^ ca)) ^ ds
		V = hr ^ hu
		dP = base.I32_rotl(cB^V, d)
		hv = c4 ^ (cJ ^ cp) ^ dk ^ dD
		W = hs ^ hv
		dQ = cP ^ W
		hw = dO&(dP^b) ^ dQ
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hw
		dR = hp ^ hN
		*(*int32)(unsafe.Add(a, uint32(l0))) = dR
		hO = *(*int32)(unsafe.Add(a, uint32(hq)+4))
		X = ht ^ hm
		dS = base.I32_rotl(dD^X, e)
		Y = hu ^ base.I32_rotl(hv, c)
		dT = base.I32_rotl(c9^Y, f)
		dU = dS&(dT^b) ^ dO
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dU
		dV = dT&(dO^b) ^ dP
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = dV
		dW = dS ^ dP&(dQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dW
		dX = dT ^ dQ&(dS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dX
		dY = base.I32_rotl(Y^b9, h)
		dZ = base.I32_rotl(W^cT, al)
		d0 = base.I32_rotl(S^cz, f)
		d1 = dY ^ dZ&(d0^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = d1
		d2 = base.I32_rotl(di^V, am)
		d3 = base.I32_rotl(P^dC, g)
		d4 = d2 ^ dY&(d3^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = d4
		d5 = d3&(d2^b) ^ dZ
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d5
		d6 = d0 ^ d2&(dZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d6
		d7 = base.I32_rotl(T^cj, h)
		d8 = base.I32_rotl(R^cI, c)
		d9 = base.I32_rotl(X^cJ, f)
		ea = d7 ^ d8&(d9^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ea
		eb = d0&(dY^b) ^ d3
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eb
		ec = base.I32_rotl(Q^c6, d)
		ed = base.I32_rotl(U^ds, an)
		ee = ec ^ d7&(ed^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ee
		ef = ed&(ec^b) ^ d8
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ef
		eg = d9 ^ ec&(d8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eg
		eh = ed ^ d9&(d7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eh
		ei = base.I32_rotl(U^cu, l)
		ej = base.I32_rotl(da^S, o)
		ek = base.I32_rotl(T^cZ, k)
		el = ei ^ ej&(ek^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = el
		em = base.I32_rotl(V^ch, c)
		en = em ^ ek&(ei^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = en
		eo = base.I32_rotl(R^do, n)
		ep = eo ^ ei&(em^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ep
		eq = ej ^ em&(eo^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eq
		er = eo&(ej^b) ^ ek
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = er
		es = hw ^ hO
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = es
		et = base.I32_rotl(P^cE, l)
		eu = base.I32_rotl(dk^X, o)
		ev = base.I32_rotl(Y^cO, ao)
		ew = et ^ eu&(ev^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ew
		ex = Q ^ b7
		ey = ex ^ ev&(et^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ey
		ez = base.I32_rotl(W^dA, n)
		eA = ev ^ ez&(eu^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eA
		eB = eu ^ ex&(ez^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eB
		eC = et&(ex^b) ^ ez
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = eC
		eD = base.I32_rotl(X^cp, h)
		eE = base.I32_rotl(Q^cN, p)
		eF = base.I32_rotl(R^co, q)
		eG = eD ^ eE&(eF^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = eG
		eH = base.I32_rotl(Y^du, i)
		eI = base.I32_rotl(de^P, D)
		eJ = eH&(eI^b) ^ eE
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = eJ
		eK = eI&(eE^b) ^ eF
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eK
		eL = eI ^ eD&(eH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eL
		eM = eH ^ eF&(eD^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = eM
		eN = base.I32_rotl(S^cb, k)
		eO = base.I32_rotl(V^cW, p)
		eP = base.I32_rotl(W^cy, q)
		eQ = eN ^ eO&(eP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eQ
		eR = base.I32_rotl(U^c8, e)
		eS = eR&(eO^b) ^ eP
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eS
		eT = base.I32_rotl(T^dE, i)
		eU = eO ^ eT&(eR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = eU
		eV = eN&(eT^b) ^ eR
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eV
		eW = eP&(eN^b) ^ eT
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eW
		eX = base.I32_rotl(U^ca, g)
		eY = base.I32_rotl(X^c4, r)
		eZ = base.I32_rotl(T^cD, i)
		e0 = eX ^ eY&(eZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e0
		e1 = base.I32_rotl(W^dh, j)
		e2 = e1&(eY^b) ^ eZ
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = e2
		e3 = base.I32_rotl(Q^dq, c)
		e4 = eY ^ e3&(e1^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e4
		e5 = eX&(e3^b) ^ e1
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e5
		e6 = base.I32_rotl(Y^ct, ap)
		e7 = base.I32_rotl(R^c3, r)
		e8 = base.I32_rotl(S^cU, aq)
		e9 = e6 ^ e7&(e8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = e9
		fa = base.I32_rotl(P^ck, g)
		fb = fa ^ e8&(e6^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fb
		fc = eZ&(eX^b) ^ e3
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fc
		fd = base.I32_rotl(V^dy, c)
		fe = fa&(fd^b) ^ e7
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fe
		ff = e8 ^ fd&(e7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ff
		fg = e6&(fa^b) ^ fd
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fg
		hx = e5 ^ (eq ^ (d4 ^ dN) ^ eL)
		hy = ew ^ (eg ^ dV) ^ eS ^ e9
		Z = hx ^ hy
		fh = base.I32_rotl(Z^eA, d)
		hz = eG ^ (en ^ (d1 ^ dR)) ^ e0
		hA = ef ^ dU ^ eA ^ eU ^ ff
		aa = hz ^ base.I32_rotl(hA, c)
		fi = base.I32_rotl(aa^d6, d)
		hB = ep ^ (eb ^ dM) ^ eM ^ fc
		ab = hB ^ base.I32_rotl(hy, c)
		fj = dR ^ ab
		hC = fh&(fi^b) ^ fj
		*(*int32)(unsafe.Add(a, uint32(l0))) = hC
		fk = s + 24
		hP = *(*int32)(unsafe.Add(a, uint32(fk)))
		hD = ey ^ (ea ^ es) ^ eQ ^ fb
		ac = hx ^ base.I32_rotl(hD, c)
		fl = base.I32_rotl(fc^ac, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fl ^ fi&(fj^b)
		ad = hA ^ hB
		fm = base.I32_rotl(eV^ad, ak)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fm ^ fj&(fl^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fl&(fm^b) ^ fh
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fm&(fh^b) ^ fi
		hE = eK ^ (el ^ (dL ^ d6)) ^ e2
		hF = eB ^ (ee ^ dX) ^ eV ^ fe
		ae = hE ^ base.I32_rotl(hF, c)
		fn = base.I32_rotl(er^ae, j)
		hG = eJ ^ (er ^ (d5 ^ dK)) ^ e4
		af = hD ^ hG
		fo = base.I32_rotl(eg^af, d)
		hH = eC ^ (eh ^ dW) ^ eW ^ fg
		ag = hE ^ hH
		fp = es ^ ag
		hI = fn&(fo^b) ^ fp
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hI
		*(*int32)(unsafe.Add(a, uint32(l0))) = hC ^ hP
		hQ = *(*int32)(unsafe.Add(a, uint32(fk)+4))
		fq = base.I32_rotl(ff^Z, g)
		fr = base.I32_rotl(ac^eb, f)
		ah = hG ^ base.I32_rotl(hH, c)
		fs = base.I32_rotl(dN^ah, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = fq ^ fr&(fs^b)
		ft = base.I32_rotl(af^eS, am)
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ft ^ fs&(fq^b)
		fu = base.I32_rotl(ey^ag, al)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fu ^ fq&(ft^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fr ^ ft&(fu^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fu&(fr^b) ^ fs
		ai = hF ^ hz
		fv = base.I32_rotl(fg^ai, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fv ^ fo&(fp^b)
		fw = base.I32_rotl(eL^ah, f)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fw ^ fp&(fv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fv&(fw^b) ^ fn
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fw&(fn^b) ^ fo
		fx = base.I32_rotl(ab^e0, n)
		fy = base.I32_rotl(ae^d5, l)
		fz = base.I32_rotl(af^dV, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = fx ^ fy&(fz^b)
		fA = base.I32_rotl(eM^ac, o)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fA ^ fz&(fx^b)
		fB = base.I32_rotl(ad^eB, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = fB ^ fx&(fA^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = fA&(fB^b) ^ fy
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = fB&(fy^b) ^ fz
		fC = base.I32_rotl(ae^e4, an)
		fD = base.I32_rotl(ai^eh, f)
		fE = base.I32_rotl(ad^dX, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = fC ^ fD&(fE^b)
		fF = base.I32_rotl(aa^eK, d)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = fF ^ fE&(fC^b)
		fG = base.I32_rotl(ab^en, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = fG ^ fC&(fF^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fD ^ fF&(fG^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fG&(fD^b) ^ fE
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hQ ^ hI
		fH = base.I32_rotl(ah^e5, i)
		fI = base.I32_rotl(ab^d1, q)
		fJ = base.I32_rotl(ai^dW, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = fH ^ fI&(fJ^b)
		fK = base.I32_rotl(eU^Z, D)
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = fK ^ fJ&(fH^b)
		fL = base.I32_rotl(aa^el, p)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fL ^ fH&(fK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = fK&(fL^b) ^ fI
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = fJ ^ fL&(fI^b)
		fM = base.I32_rotl(ag^fb, n)
		fN = base.I32_rotl(Z^ef, l)
		fO = aa ^ dL
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = fM ^ fN&(fO^b)
		fP = base.I32_rotl(eW^ai, o)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = fP ^ fO&(fM^b)
		fQ = base.I32_rotl(ah^eq, ao)
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = fQ ^ fM&(fP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = fN ^ fP&(fQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fQ&(fN^b) ^ fO
		fR = base.I32_rotl(ac^dM, k)
		fS = base.I32_rotl(af^ew, p)
		fT = base.I32_rotl(ag^ea, q)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = fR ^ fS&(fT^b)
		fU = base.I32_rotl(ae^eJ, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = fU&(fS^b) ^ fT
		fV = base.I32_rotl(ad^fe, i)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = fS ^ fV&(fU^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fR&(fV^b) ^ fU
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = fT&(fR^b) ^ fV
		fW = base.I32_rotl(ae^dK, g)
		fX = base.I32_rotl(ai^eC, r)
		fY = base.I32_rotl(ad^ee, i)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fW ^ fX&(fY^b)
		fZ = base.I32_rotl(ag^eQ, j)
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = fZ&(fX^b) ^ fY
		f0 = base.I32_rotl(aa^e2, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = fX ^ f0&(fZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = fW&(f0^b) ^ fZ
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = fY&(fW^b) ^ f0
		f1 = base.I32_rotl(af^e9, c)
		f2 = base.I32_rotl(ah^d4, ap)
		f3 = base.I32_rotl(Z^dU, g)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = f1 ^ f2&(f3^b)
		f4 = base.I32_rotl(ab^eG, r)
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = f4 ^ f3&(f1^b)
		f5 = base.I32_rotl(ac^ep, aq)
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f5 ^ f1&(f4^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = f4&(f5^b) ^ f2
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f5&(f2^b) ^ f3
		hR = *(*int32)(unsafe.Add(a, uint32(fk)+8))
		if hR != 255 {
			s = s + 32
			continue
		}
		break
		break
	}
	m.StepsLeft = aj
	return
}
