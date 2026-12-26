//go:build !arm64 && !amd64

package p8

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p2"
	"unsafe"
)

func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, f, g, l, n, o, p, q, r, s, t, i, u, v, j int32
	var e int32
	var c, d float64
	h = 0
	k = m.G0
	f = k - 16
	m.G0 = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch g - 5 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if uint32(g) <= 2 {
		goto h
	}
	if g == 3 {
		goto i
	}
b:
	e = 0
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
i:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	e = j
	goto a
c:
	e = 1
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn4720(m, o, l1, f+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	switch p {
	case 0:
		goto b
	default:
	case 4:
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(d, d)|base.F64_gt(d, float64(2.147483647e+09))|base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(d)
	goto c
f:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(c, c)|base.F64_gt(c, float64(2.147483647e+09))|base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = h
		goto a
	}
	if base.F64_ne(base.F64_trunc(c), c) != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(c)
	goto c
l:
	if l2 != -1 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		e = h
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto o
	}
d:
	m.StepsLeft = b
	return 0
j:
	if l2 != -1 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t != 0 {
		goto b
	}
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4658(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	goto q
h:
	i = 1
	if g == i {
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = i
	goto a
r:
	m.StepsLeft = b - 1
	u = Fn692(m, 8412684, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if u == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn1061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var by, eR, c, eS, bz, eT, eU, eV, e, eW, B, eX, eY, eZ, ah, e0 int32
	var e1, e2, e3, e4, bA, C, e5, e6, e7, ai, e8, e9, fa, fb, fc, bB int32
	var D, fd, fe, ff, aj, fg, fh, fi, fj, fk, bC, E, fl, fm, fn, ak int32
	var fo, fp, fq, fr, fs, bD, F, ft, fu, fv, al, fw, fx, fy, fz, fA int32
	var bE, G, fB, fC, fD, am, fE, fF, fG, fH, fI, bF, H, fJ, fK, fL int32
	var an, fM, fN, fO, fP, fQ, bG, I, fR, fS, fT, ao, fU, fV, fW, fX int32
	var fY, bH, x, fZ, f0, f1, ap, f2, f3, f4, f5, f6, bI, J, f7, f8 int32
	var f9, aq, ga, gb, gc, gd, ge, bJ, K, gf, gg, gh, ar, gi, gj, gk int32
	var gl, gm, bK, L, gn, gp, gq, as, gr, gs, gt, gu, gv, bL, N, gw int32
	var gx, gy, at, gz, gA, gB, gC, gD, bM, O, gE, gF, gG, au, gH, gI int32
	var gJ, gK, gL, bN, gM, gN, bO, gO, bP, P, gP, bQ, bR, gQ, bS, gR int32
	var av, gS, a9, gT, gU, gV, gW, bT, gX, gY, bU, gZ, Q, g0, bV, bW int32
	var g1, bX, g2, aw, g3, bY, g4, g5, R, g6, g7, g8, bZ, ax, g9, ha int32
	var hb, b0, hc, hd, b1, he, b2, S, hf, b3, b4, hg, b5, hh, ay, hi int32
	var b6, hj, hk, b7, hl, hm, hn, ho, b8, az, hp, hq, l, hr, b9, hs int32
	var ht, ca, hu, cb, T, hv, cc, cd, hw, ce, hx, aA, hy, ba, hz, hA int32
	var hB, hC, cf, hD, hE, hF, bb, hG, aB, hH, bc, hI, hJ, hK, hL, cg int32
	var hM, hN, hO, bd, hP, aC, hQ, be, hR, hS, hT, hU, ch, hV, hW, hX int32
	var bf, hY, aD, hZ, bg, h0, h1, h2, h3, ci, h4, h5, h6, bh, h7, aE int32
	var h8, bi, h9, ia, ib, ic, cj, id, ie, ig, bj, ih, aF, ii, bk, ij int32
	var ik, il, im, ck, in, io, ip, bl, iq, aG, ir, bm, is, it, iu, iv int32
	var cl, iw, ix, iy, bn, iz, aH, iA, bo, iB, iC, iD, iE, cm, iF, iG int32
	var iH, bp, iI, aI, iJ, bq, iK, iL, iM, iN, cn, iO, iP, iQ, br, iR int32
	var aJ, iS, co, iT, iU, iV, iW, iX, cp, f, iY, cq, iZ, aK, i0, i1 int32
	var i2, i3, i4, cr, i5, aL, i6, i7, i8, i9, ja, cs, ct, jb, aM, jc int32
	var jd, je, jf, jg, cu, jh, aN, ji, jj, jk, jl, jm, cv, cw, jn, aO int32
	var jo, jp, jq, jr, js, cx, jt, aP, ju, jv, jw, jx, jy, cy, jz, aQ int32
	var jA, jB, jC, jD, jE, cz, jF, aR, jG, jH, jI, jJ, jK, cA, jL, aS int32
	var jM, jN, jO, jP, jQ, cB, jR, aT, jS, jT, jU, jV, jW, cC, jX, aU int32
	var jY, jZ, j0, j1, j2, cD, j3, aV, j4, j5, j6, j7, j8, cE, j9, aW int32
	var ka, kb, kc, kd, ke, cF, kf, aX, kg, kh, ki, kj, kk, cG, kl, cH int32
	var km, kn, cI, ko, cJ, U, kp, cK, cL, kq, cM, kr, aY, ks, cN, kt int32
	var ku, cO, a4, kv, kw, kx, cP, a5, ky, kz, cQ, kA, kB, cR, kC, cS int32
	var V, kD, cT, cU, kE, cV, kF, aZ, kG, cW, cX, kH, kI, cY, kJ, kK int32
	var kL, kM, cZ, h, kN, kO, c0, kP, a0, kQ, kR, kS, kT, kU, c1, kV int32
	var a1, kW, kX, kY, kZ, k0, c2, n, k1, k2, k3, k4, y, k5, c3, c4 int32
	var k6, k7, k8, k9, c5, o, la, lb, lc, ld, z, le, c6, lf, lg, lh int32
	var li, c7, p, lj, lk, ll, lm, A, ln, c8, lo, lp, lq, lr, ls, c9 int32
	var u, lt, lu, W, lv, da, lw, lx, ly, lz, lA, db, q, lB, dc, lC int32
	var lD, lE, lF, lG, dd, k, lH, de, lI, lJ, lK, lL, lM, df, r, lN int32
	var dg, lO, lP, lQ, lR, dh, lS, di, lT, lU, dj, lV, dk, X, lW, dl int32
	var dm, lX, dn, lY, a2, lZ, do, l2, l3, dp, l4, g, l5, l6, l7, dq int32
	var l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn int32
	var dr, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, ds int32
	var m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, dt, nj, du, nk, dv int32
	var nl, nm, nn, dw, no, np, dx, nq, dy, Y, nr, dz, dA, ns, dB, nt int32
	var v, nu, bs, nv, nw, nx, ny, nz, dC, nA, nB, dD, nC, Z, nD, bt int32
	var dE, nE, dF, nF, nG, nH, dG, nI, nJ, nK, dH, nL, nM, dI, nN, dJ int32
	var aa, nO, dK, dL, nP, dM, nQ, j, nR, bu, nS, nT, nU, nV, nW, nX int32
	var dN, nY, nZ, dO, n0, ab, n1, a6, dP, n2, dQ, n3, n4, n5, dR, n6 int32
	var n7, n8, dS, ac, n9, dT, dU, oa, dV, ob, a3, oc, bv, dW, od, oe int32
	var of, ad, og, dX, dY, oh, dZ, oi, i, oj, bw, d0, ok, ol, om, ae int32
	var on, a7, d1, oo, d2, op, oq, or, d3, os, ot, ou, d4, af, ov, bx int32
	var d5, ow, d6, ox, oy, oz, d7, oA, oB, d, oC, a8, oD, oE, oF, oG int32
	var oH, oI, oJ, oK, oL, ag, oM, s, oN, d8, oO, oP, oQ, oR, oS, oT int32
	var d9, t, oU, ea, oV, oW, oX, oY, oZ, eb, w, o0, ec, o1, o2, o3 int32
	var o4, ed, ee int32
	var o5, o6, ef, o7, o8, eg, o9, pa, eh, pb, pc, ei, pd, pe, ej, pf int64
	var pg, ek, ph, pi, el, pj, pk, em, pl, pm, pn, en, po, pp, eo, pq int64
	var pr, ep, ps, pt, eq, pu, pv, er, pw, px, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, py, pz, pA int64
	var pB, pC, pD, pE, pF, eL, pG, pH, eM, pI, pJ, eN, pK, pL, pM, eO int64
	var pN, eP, eQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e1, e9, fh, fp, fx, fF, fN, fV, gb, gj, gs, gA, gI, gT, hz, hI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hR, h0, h9, ij, is, iB, iK, i1, i7, jd, jj, jp, jv, jB, jH, jN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jT, jZ, j5, kb, kh, kR, kX, k6, lf, lp, lx, lD, lJ, lO, mS, mU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mW, mY, m0, m2, m4, m6, m9, nb, nd, nf, nh, nv, nT, oQ, oW, o1
	by = 0
	eR = m.G0
	c = eR - 1024
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[1])) = by
	*(*int32)(unsafe.Add(a, _consts[2])) = by
	m.StepsLeft = b - 1
	Fn315(m, 9218896, l1, l0)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bz = c + 692
	base.MemoryFill(m, bz, int32(0), int32(332))
	eT = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, 8569777, 17, 1)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9219232
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = eU
	m.StepsLeft = b - 1
	e = Fn763(m, bz)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(B))) = 644245094401
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+29)) = uint8(eY)
	o5 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = o5
	o6 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(B)+21)) = o6
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = B
	eZ = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ah = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, 8634711, 4, 1)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ef = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = ef
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = ef
	m.StepsLeft = b - 1
	e1 = Fn782(m, e, ah, c+672, 1, 0, c+344)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if e3&64 != 0 {
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	bA = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bA
	if bA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10608(m, ah)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	C = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(C))) = 644245094401
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+32)) = uint8(e6)
	o7 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = o7
	o8 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = o8
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = C
	e7 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ai = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, 8643855, 6, 1)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	eg = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = eg
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = eg
	m.StepsLeft = b - 1
	e9 = Fn782(m, e, ai, c+656, 1, 0, c+336)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if fb&64 != 0 {
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ai)))
	bB = fc - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB
	if bB != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10608(m, ai)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	D = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(D))) = 644245094401
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+29)) = uint8(fe)
	o9 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = o9
	pa = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(D)+21)) = pa
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = D
	ff = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aj = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, 8677577, 7, 1)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	eh = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = eh
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = eh
	m.StepsLeft = b - 1
	fh = Fn782(m, e, aj, c+640, 1, 0, c+328)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if fj&64 != 0 {
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aj)))
	bC = fk - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bC
	if bC != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10608(m, aj)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	E = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(E))) = 644245094401
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+29)) = uint8(fm)
	pb = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = pb
	pc = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(E)+21)) = pc
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = E
	fn = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ak = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, 8646590, 16, 1)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ei = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = ei
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = ei
	m.StepsLeft = b - 1
	fp = Fn782(m, e, ak, c+624, 1, 0, c+320)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if fr&64 != 0 {
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ak)))
	bD = fs - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bD
	if bD != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10608(m, ak)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	F = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(F))) = 644245094401
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+32)) = uint8(fu)
	pd = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = pd
	pe = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = pe
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = F
	fv = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	al = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, 8673311, 6, 1)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	ej = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = ej
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = ej
	m.StepsLeft = b - 1
	fx = Fn782(m, e, al, c+608, 1, 0, c+312)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if fz&64 != 0 {
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(al)))
	bE = fA - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bE
	if bE != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10608(m, al)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	G = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(G))) = 644245094401
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+32)) = uint8(fC)
	pf = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = pf
	pg = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = pg
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = G
	fD = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	am = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, 8678802, 6, 1)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ek = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = ek
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = ek
	m.StepsLeft = b - 1
	fF = Fn782(m, e, am, c+592, 1, 0, c+304)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if fH&64 != 0 {
		goto g
	}
	fI = *(*int32)(unsafe.Add(a, uint32(am)))
	bF = fI - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bF
	if bF != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10608(m, am)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	H = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(H))) = 644245094401
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+32)) = uint8(fK)
	ph = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = ph
	pi = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = pi
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = H
	fL = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	an = m.T0[fL].(func(*base.Module, int32, int32, int32) int32)(m, 8668120, 7, 1)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	el = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = el
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = el
	m.StepsLeft = b - 1
	fN = Fn782(m, e, an, c+568, 1, 0, c+296)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if fP&64 != 0 {
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(an)))
	bG = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bG
	if bG != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10608(m, an)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	I = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(I))) = 644245094401
	fS = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+32)) = uint8(fS)
	pj = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = pj
	pk = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = pk
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = I
	fT = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ao = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, 8672121, 7, 1)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	em = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = em
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = em
	m.StepsLeft = b - 1
	fV = Fn782(m, e, ao, c+544, 1, 0, c+288)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if fX&64 != 0 {
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ao)))
	bH = fY - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH
	if bH != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10608(m, ao)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	x = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(x))) = 644245094401
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+37)) = uint8(f0)
	pl = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = pl
	pm = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = pm
	pn = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(x)+29)) = pn
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = x
	f1 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ap = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, 8677476, 7, 1)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	en = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = en
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = en
	m.StepsLeft = b - 1
	f3 = Fn782(m, e, ap, c+520, 2049, 0, c+280)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if f5&64 != 0 {
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	bI = f6 - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI
	if bI != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10608(m, ap)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b - 1
	J = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(J))) = 644245094401
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+32)) = uint8(f8)
	po = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = po
	pp = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = pp
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = J
	f9 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aq = m.T0[f9].(func(*base.Module, int32, int32, int32) int32)(m, 8673323, 7, 1)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	eo = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = eo
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = eo
	m.StepsLeft = b - 1
	gb = Fn782(m, e, aq, c+456, 1, 0, c+272)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if gd&64 != 0 {
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aq)))
	bJ = ge - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ
	if bJ != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10608(m, aq)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	K = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(K))) = 644245094401
	gg = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+29)) = uint8(gg)
	pq = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = pq
	pr = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(K)+21)) = pr
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = K
	gh = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ar = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, 8665334, 7, 1)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ep = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ep
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = ep
	m.StepsLeft = b - 1
	gj = Fn782(m, e, ar, c+432, 1, 0, c+264)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if gl&64 != 0 {
		goto l
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ar)))
	bK = gm - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bK
	if bK != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10608(m, ar)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	L = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(L))) = 644245094401
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+31)) = uint8(gp)
	ps = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = ps
	pt = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(L)+23)) = pt
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = L
	gq = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	as = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, 8646568, 16, 1)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	eq = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = eq
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = eq
	m.StepsLeft = b - 1
	gs = Fn782(m, e, as, c+408, 1, 0, c+256)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if gu&64 != 0 {
		goto m
	}
	gv = *(*int32)(unsafe.Add(a, uint32(as)))
	bL = gv - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bL
	if bL != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10608(m, as)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	N = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(N))) = 644245094401
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+32)) = uint8(gx)
	pu = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = pu
	pv = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = pv
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = N
	gy = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	at = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, 8626201, 3, 1)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	er = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = er
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = er
	m.StepsLeft = b - 1
	gA = Fn782(m, e, at, c+384, 1, 0, c+248)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if gC&64 != 0 {
		goto n
	}
	gD = *(*int32)(unsafe.Add(a, uint32(at)))
	bM = gD - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bM
	if bM != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10608(m, at)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	O = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(O))) = 644245094401
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+29)) = uint8(gF)
	pw = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = pw
	px = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(O)+21)) = px
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = O
	gG = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	au = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, 8647507, 3, 1)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	es = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = es
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = es
	m.StepsLeft = b - 1
	gI = Fn782(m, e, au, c+360, 1, 0, c+240)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if gK&64 != 0 {
		goto o
	}
	gL = *(*int32)(unsafe.Add(a, uint32(au)))
	bN = gL - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bN
	if bN != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10608(m, au)
	a = m.M
	b = m.StepsLeft
o:
	gM = *(*int32)(unsafe.Add(a, _consts[23]))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+336))
	bO = 2
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bP = 0
	m.StepsLeft = b - 1
	P = Fn249(m, f3+20, gN, bO, base.B2i32(gO != bO), bP, bP)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[23]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+376))
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = bR
	gQ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if gQ&64 != 0 {
		goto P
	}
	bS = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = bS
	gR = *(*int32)(unsafe.Add(a, uint32(bQ)+340))
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = gR
	m.StepsLeft = b - 1
	av = Fn4928(m, 88)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 283467841536
	*(*int64)(unsafe.Add(a, uint32(av))) = 644245094401
	base.MemoryCopy(m, av+16, int32(8617854), int32(66))
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+82)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = av
	gT = 12714052
	gU = *(*int32)(unsafe.Add(a, _consts[23]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+112))
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = gV
	m.StepsLeft = b - 1
	gW = Fn4501(m, e+44, 8478529, 8)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, _consts[23]))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+336))
	bU = 2
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	m.StepsLeft = b - 1
	Q = Fn249(m, bT+32, gY, bU, base.B2i32(gZ != bU), a9, a9)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[23]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+376))
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = bW
	g1 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if g1&64 != 0 {
		goto R
	}
	bX = 262
S:
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = bX
	g2 = *(*int32)(unsafe.Add(a, uint32(bV)+340))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = g2
	m.StepsLeft = b - 1
	aw = Fn4928(m, 120)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aw))) = 644245094401
	base.MemoryCopy(m, aw+16, int32(8700443), int32(97))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+113)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = aw
	g4 = *(*int32)(unsafe.Add(a, _consts[23]))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+112))
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = g5
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = 340
	*(*int32)(unsafe.Add(a, _consts[24])) = e
	R = c + 692
	base.MemoryFill(m, R, bY, int32(332))
	g6 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	g7 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, 8551714, 8, 1)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9219712
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = g7
	bZ = 0
	m.StepsLeft = b - 1
	ax = Fn760(m, R, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = e
	m.StepsLeft = b - 1
	Fn762(m, ax, 1, c+224)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hb = Fn4501(m, ax+44, 8478529, 8)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, _consts[23]))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+336))
	b1 = 2
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b2 = 0
	m.StepsLeft = b - 1
	S = Fn249(m, b0+32, hd, b1, base.B2i32(he != b1), b2, b2)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[23]))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+376))
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = b4
	hg = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if hg&64 != 0 {
		goto T
	}
	b5 = 262
U:
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = b5
	hh = *(*int32)(unsafe.Add(a, uint32(b3)+340))
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = hh
	m.StepsLeft = b - 1
	ay = Fn4928(m, 120)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(ay))) = 644245094401
	base.MemoryCopy(m, ay+16, int32(8700443), int32(97))
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+113)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = ay
	hj = *(*int32)(unsafe.Add(a, _consts[23]))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+112))
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = hk
	*(*int32)(unsafe.Add(a, _consts[25])) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+252)) = 341
	b7 = 12623088
	*(*int32)(unsafe.Add(a, uint32(ax)+240)) = b7
	base.MemoryCopy(m, b7, int32(10388308), int32(96))
	*(*int32)(unsafe.Add(a, _consts[26])) = 342
	*(*int32)(unsafe.Add(a, _consts[27])) = 343
	*(*int32)(unsafe.Add(a, _consts[28])) = 344
	*(*int32)(unsafe.Add(a, _consts[29])) = 345
	*(*int32)(unsafe.Add(a, _consts[30])) = 8
	*(*int32)(unsafe.Add(a, _consts[31])) = 346
	hl = *(*int32)(unsafe.Add(a, _consts[24]))
	base.MemoryFill(m, R, b6, int32(332))
	hm = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	hn = m.T0[hm].(func(*base.Module, int32, int32, int32) int32)(m, 8557155, 17, 1)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9221168
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = hn
	b8 = 0
	m.StepsLeft = b - 1
	az = Fn760(m, R, b8, b8)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = hl
	m.StepsLeft = b - 1
	Fn762(m, az, 1, c+208)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	l = az + 44
	m.StepsLeft = b - 1
	hr = Fn4501(m, l, 8478529, 8)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, _consts[23]))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+336))
	ca = 2
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	cb = 0
	m.StepsLeft = b - 1
	T = Fn249(m, b9+32, ht, ca, base.B2i32(hu != ca), cb, cb)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[23]))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+376))
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = cd
	hw = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if hw&64 != 0 {
		goto V
	}
	ce = 262
W:
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = ce
	hx = *(*int32)(unsafe.Add(a, uint32(cc)+340))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = hx
	m.StepsLeft = b - 1
	aA = Fn4928(m, 120)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aA))) = 644245094401
	base.MemoryCopy(m, aA+16, int32(8700443), int32(97))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+113)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = aA
	hz = 12714052
	hA = *(*int32)(unsafe.Add(a, _consts[23]))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+112))
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = hB
	m.StepsLeft = b - 1
	hC = Fn4501(m, l, 8395848, 6)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, _consts[23]))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+344))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	m.StepsLeft = b - 1
	bb = Fn249(m, cf+32, hE, 1, base.B2i32(hF != 2), ba, ba)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn4928(m, 88)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(aB))) = 644245094401
	base.MemoryCopy(m, aB+16, int32(8530743), int32(64))
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+80)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(bb)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bb)+40)) = aB
	hI = 12714052
	hJ = *(*int32)(unsafe.Add(a, _consts[23]))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+112))
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = hK
	m.StepsLeft = b - 1
	hL = Fn4501(m, l, 8597145, 3)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, _consts[23]))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+344))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	m.StepsLeft = b - 1
	bd = Fn249(m, cg+32, hN, 1, base.B2i32(hO != 2), bc, bc)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn4928(m, 80)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 261993005056
	*(*int64)(unsafe.Add(a, uint32(aC))) = 644245094401
	base.MemoryCopy(m, aC+16, int32(8531223), int32(61))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(aC)+77)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(bd)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bd)+40)) = aC
	hR = 12714052
	hS = *(*int32)(unsafe.Add(a, _consts[23]))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	*(*int32)(unsafe.Add(a, uint32(bd)+32)) = hT
	m.StepsLeft = b - 1
	hU = Fn4501(m, l, 8607518, 3)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, _consts[23]))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+344))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	m.StepsLeft = b - 1
	bf = Fn249(m, ch+32, hW, 1, base.B2i32(hX != 2), be, be)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn4928(m, 80)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 261993005056
	*(*int64)(unsafe.Add(a, uint32(aD))) = 644245094401
	base.MemoryCopy(m, aD+16, int32(8531285), int32(61))
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+77)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(bf)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bf)+40)) = aD
	h0 = 12714052
	h1 = *(*int32)(unsafe.Add(a, _consts[23]))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+112))
	*(*int32)(unsafe.Add(a, uint32(bf)+32)) = h2
	m.StepsLeft = b - 1
	h3 = Fn4501(m, l, 8550031, 11)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, _consts[23]))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+344))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	m.StepsLeft = b - 1
	bh = Fn249(m, ci+32, h5, 1, base.B2i32(h6 != 2), bg, bg)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn4928(m, 88)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 296352743424
	*(*int64)(unsafe.Add(a, uint32(aE))) = 644245094401
	base.MemoryCopy(m, aE+16, int32(8531014), int32(69))
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+85)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(bh)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bh)+40)) = aE
	h9 = 12714052
	ia = *(*int32)(unsafe.Add(a, _consts[23]))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+112))
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = ib
	m.StepsLeft = b - 1
	ic = Fn4501(m, l, 8551127, 7)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, _consts[23]))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+344))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	m.StepsLeft = b - 1
	bj = Fn249(m, cj+32, ie, 1, base.B2i32(ig != 2), bi, bi)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn4928(m, 88)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(aF))) = 644245094401
	base.MemoryCopy(m, aF+16, int32(8531084), int32(65))
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+81)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(bj)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bj)+40)) = aF
	ij = 12714052
	ik = *(*int32)(unsafe.Add(a, _consts[23]))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+112))
	*(*int32)(unsafe.Add(a, uint32(bj)+32)) = il
	m.StepsLeft = b - 1
	im = Fn4501(m, l, 8540783, 7)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, _consts[23]))
	io = *(*int32)(unsafe.Add(a, uint32(in)+344))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	m.StepsLeft = b - 1
	bl = Fn249(m, ck+32, io, 1, base.B2i32(ip != 2), bk, bk)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn4928(m, 88)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(aG))) = 644245094401
	base.MemoryCopy(m, aG+16, int32(8530879), int32(65))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+81)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(bl)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bl)+40)) = aG
	is = 12714052
	it = *(*int32)(unsafe.Add(a, _consts[23]))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+112))
	*(*int32)(unsafe.Add(a, uint32(bl)+32)) = iu
	m.StepsLeft = b - 1
	iv = Fn4501(m, l, 8540821, 10)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, _consts[23]))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+344))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	m.StepsLeft = b - 1
	bn = Fn249(m, cl+32, ix, 1, base.B2i32(iy != 2), bm, bm)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn4928(m, 88)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 292057776128
	*(*int64)(unsafe.Add(a, uint32(aH))) = 644245094401
	base.MemoryCopy(m, aH+16, int32(8530945), int32(68))
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(aH)+84)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(bn)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bn)+40)) = aH
	iB = 12714052
	iC = *(*int32)(unsafe.Add(a, _consts[23]))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+112))
	*(*int32)(unsafe.Add(a, uint32(bn)+32)) = iD
	m.StepsLeft = b - 1
	iE = Fn4501(m, l, 8479117, 12)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, _consts[23]))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+344))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	m.StepsLeft = b - 1
	bp = Fn249(m, cm+32, iG, 1, base.B2i32(iH != 2), bo, bo)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn4928(m, 88)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 300647710720
	*(*int64)(unsafe.Add(a, uint32(aI))) = 644245094401
	base.MemoryCopy(m, aI+16, int32(8530808), int32(70))
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+86)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(bp)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bp)+40)) = aI
	iK = 12714052
	iL = *(*int32)(unsafe.Add(a, _consts[23]))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+112))
	*(*int32)(unsafe.Add(a, uint32(bp)+32)) = iM
	m.StepsLeft = b - 1
	iN = Fn4501(m, l, 8573908, 14)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, _consts[23]))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+344))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	m.StepsLeft = b - 1
	br = Fn249(m, cn+32, iP, 1, base.B2i32(iQ != 2), bq, bq)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn4928(m, 96)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 309237645312
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 644245094401
	base.MemoryCopy(m, aJ+16, int32(8531150), int32(72))
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+88)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(br)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(br)+40)) = aJ
	iT = *(*int32)(unsafe.Add(a, _consts[23]))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+112))
	*(*int32)(unsafe.Add(a, uint32(br)+32)) = iU
	*(*int32)(unsafe.Add(a, _consts[32])) = az
	*(*int32)(unsafe.Add(a, uint32(az)+252)) = 341
	*(*int32)(unsafe.Add(a, uint32(az)+240)) = 12623088
	base.MemoryFill(m, R, co, int32(332))
	iV = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	iW = m.T0[iV].(func(*base.Module, int32, int32, int32) int32)(m, 8550216, 12, 1)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9222464
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = iW
	cp = 0
	m.StepsLeft = b - 1
	f = Fn760(m, R, cp, cp)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 4
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = cq
	iZ = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aK = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, 8648021, 6, cq)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	et = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = et
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = et
	m.StepsLeft = b - 1
	i1 = Fn782(m, f, aK, c+672, 1, 0, c+200)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if i3&64 != 0 {
		goto p
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	cr = i4 - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cr
	if cr != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10608(m, aK)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 2
	i5 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aL = m.T0[i5].(func(*base.Module, int32, int32, int32) int32)(m, 8648028, 7, 1)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	eu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = eu
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = eu
	m.StepsLeft = b - 1
	i7 = Fn782(m, f, aL, c+656, 1, 0, c+192)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if i9&64 != 0 {
		goto q
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aL)))
	cs = ja - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cs
	if cs != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10608(m, aL)
	a = m.M
	b = m.StepsLeft
q:
	ct = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = ct
	jb = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aM = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, 8648010, 10, 1)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	ev = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = ev
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = ev
	m.StepsLeft = b - 1
	jd = Fn782(m, f, aM, c+640, 1, 0, c+184)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if jf&64 != 0 {
		goto r
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aM)))
	cu = jg - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cu
	if cu != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10608(m, aM)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 8
	jh = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aN = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, 8647125, 6, 1)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	ew = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = ew
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = ew
	m.StepsLeft = b - 1
	jj = Fn782(m, f, aN, c+624, 1, 0, c+176)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if jl&64 != 0 {
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aN)))
	cv = jm - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cv
	if cv != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10608(m, aN)
	a = m.M
	b = m.StepsLeft
s:
	cw = 4
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 16
	jn = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aO = m.T0[jn].(func(*base.Module, int32, int32, int32) int32)(m, 8647978, cw, 1)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ex = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = ex
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = ex
	m.StepsLeft = b - 1
	jp = Fn782(m, f, aO, c+608, 1, 0, c+168)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if jr&64 != 0 {
		goto t
	}
	js = *(*int32)(unsafe.Add(a, uint32(aO)))
	cx = js - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cx
	if cx != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn10608(m, aO)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 32
	jt = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aP = m.T0[jt].(func(*base.Module, int32, int32, int32) int32)(m, 8647100, 8, 1)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	ey = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = ey
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = ey
	m.StepsLeft = b - 1
	jv = Fn782(m, f, aP, c+592, 1, 0, c+160)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if jx&64 != 0 {
		goto u
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aP)))
	cy = jy - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cy
	if cy != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn10608(m, aP)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 64
	jz = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aQ = m.T0[jz].(func(*base.Module, int32, int32, int32) int32)(m, 8647983, 9, 1)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	ez = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = ez
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = ez
	m.StepsLeft = b - 1
	jB = Fn782(m, f, aQ, c+568, 1, 0, c+152)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if jD&64 != 0 {
		goto v
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cz = jE - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cz
	if cz != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10608(m, aQ)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 128
	jF = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aR = m.T0[jF].(func(*base.Module, int32, int32, int32) int32)(m, 8642165, 6, 1)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	eA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = eA
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = eA
	m.StepsLeft = b - 1
	jH = Fn782(m, f, aR, c+544, 1, 0, c+144)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if jJ&64 != 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aR)))
	cA = jK - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cA
	if cA != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn10608(m, aR)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 256
	jL = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aS = m.T0[jL].(func(*base.Module, int32, int32, int32) int32)(m, 8634565, 6, 1)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	eB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = eB
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = eB
	m.StepsLeft = b - 1
	jN = Fn782(m, f, aS, c+520, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if jP&64 != 0 {
		goto x
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	cB = jQ - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cB
	if cB != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn10608(m, aS)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 512
	jR = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aT = m.T0[jR].(func(*base.Module, int32, int32, int32) int32)(m, 8647347, 7, 1)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	eC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = eC
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = eC
	m.StepsLeft = b - 1
	jT = Fn782(m, f, aT, c+456, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	if jV&64 != 0 {
		goto y
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aT)))
	cC = jW - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cC
	if cC != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn10608(m, aT)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 1024
	jX = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aU = m.T0[jX].(func(*base.Module, int32, int32, int32) int32)(m, 8646866, 3, 1)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	eD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = eD
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = eD
	m.StepsLeft = b - 1
	jZ = Fn782(m, f, aU, c+432, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if j1&64 != 0 {
		goto z
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	cD = j2 - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cD
	if cD != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn10608(m, aU)
	a = m.M
	b = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 2047
	j3 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aV = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, 8635953, 3, 1)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	eE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = eE
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = eE
	m.StepsLeft = b - 1
	j5 = Fn782(m, f, aV, c+408, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	if j7&64 != 0 {
		goto A
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	cE = j8 - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cE
	if cE != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn10608(m, aV)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 4095
	j9 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aW = m.T0[j9].(func(*base.Module, int32, int32, int32) int32)(m, 8647408, 11, 1)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	eF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = eF
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = eF
	m.StepsLeft = b - 1
	kb = Fn782(m, f, aW, c+384, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if kd&64 != 0 {
		goto B
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aW)))
	cF = ke - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cF
	if cF != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn10608(m, aW)
	a = m.M
	b = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 4096
	kf = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aX = m.T0[kf].(func(*base.Module, int32, int32, int32) int32)(m, 8614760, 11, 1)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	eG = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = eG
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = eG
	m.StepsLeft = b - 1
	kh = Fn782(m, f, aX, c+360, 1, 0, c+96)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if kj&64 != 0 {
		goto C
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aX)))
	cG = kk - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cG
	if cG != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn10608(m, aX)
	a = m.M
	b = m.StepsLeft
C:
	m.StepsLeft = b - 1
	kl = Fn4501(m, f+44, 8478529, 8)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = *(*int32)(unsafe.Add(a, _consts[23]))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+336))
	cI = 2
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	cJ = 0
	m.StepsLeft = b - 1
	U = Fn249(m, cH+32, kn, cI, base.B2i32(ko != cI), cJ, cJ)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[23]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+376))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = cL
	kq = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if kq&64 != 0 {
		goto X
	}
	cM = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(U)+48)) = cM
	kr = *(*int32)(unsafe.Add(a, uint32(cK)+340))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = kr
	m.StepsLeft = b - 1
	aY = Fn4928(m, 120)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aY))) = 644245094401
	base.MemoryCopy(m, aY+16, int32(8700443), int32(97))
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+113)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = aY
	kt = *(*int32)(unsafe.Add(a, _consts[23]))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+112))
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = ku
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = 347
	*(*int32)(unsafe.Add(a, _consts[33])) = f
	cO = 12623192
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = cO
	base.MemoryCopy(m, cO, int32(10388308), int32(96))
	*(*int32)(unsafe.Add(a, _consts[34])) = 348
	*(*int32)(unsafe.Add(a, _consts[35])) = 349
	*(*int32)(unsafe.Add(a, _consts[36])) = 350
	*(*int32)(unsafe.Add(a, _consts[37])) = 24
	*(*int32)(unsafe.Add(a, _consts[38])) = 351
	*(*int32)(unsafe.Add(a, _consts[39])) = 352
	*(*int32)(unsafe.Add(a, _consts[40])) = 353
	a4 = c + 692
	base.MemoryFill(m, a4, cN, int32(332))
	kv = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	kw = m.T0[kv].(func(*base.Module, int32, int32, int32) int32)(m, 8512029, 12, 1)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9223040
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = kw
	cP = 0
	m.StepsLeft = b - 1
	a5 = Fn760(m, a4, cP, cP)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kz = Fn4501(m, a5+44, 8478529, 8)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, _consts[23]))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+336))
	cR = 2
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cS = 0
	m.StepsLeft = b - 1
	V = Fn249(m, cQ+32, kB, cR, base.B2i32(kC != cR), cS, cS)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, _consts[23]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+376))
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = cU
	kE = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if kE&64 != 0 {
		goto Z
	}
	cV = 262
aa:
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = cV
	kF = *(*int32)(unsafe.Add(a, uint32(cT)+340))
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = kF
	m.StepsLeft = b - 1
	aZ = Fn4928(m, 120)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 644245094401
	cW = 16
	base.MemoryCopy(m, aZ+cW, int32(8700443), int32(97))
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ)+113)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = aZ
	kH = *(*int32)(unsafe.Add(a, _consts[23]))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+112))
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = kI
	*(*int32)(unsafe.Add(a, _consts[41])) = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+252)) = 354
	cY = 12623296
	*(*int32)(unsafe.Add(a, uint32(a5)+240)) = cY
	base.MemoryCopy(m, cY, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[42])) = 355
	*(*int32)(unsafe.Add(a, _consts[43])) = 356
	*(*int32)(unsafe.Add(a, _consts[44])) = 357
	*(*int32)(unsafe.Add(a, _consts[45])) = cW
	*(*int32)(unsafe.Add(a, _consts[46])) = 358
	*(*int32)(unsafe.Add(a, _consts[47])) = 359
	*(*int32)(unsafe.Add(a, _consts[48])) = 360
	*(*int32)(unsafe.Add(a, _consts[49])) = 361
	*(*int32)(unsafe.Add(a, _consts[50])) = 362
	*(*int32)(unsafe.Add(a, _consts[51])) = 363
	kJ = *(*int32)(unsafe.Add(a, _consts[52]))
	base.MemoryFill(m, a4, cX, int32(332))
	kK = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	kL = m.T0[kK].(func(*base.Module, int32, int32, int32) int32)(m, 8571386, 10, 1)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9223360
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = kL
	cZ = 0
	m.StepsLeft = b - 1
	h = Fn760(m, a4, cZ, cZ)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kJ
	m.StepsLeft = b - 1
	Fn762(m, h, 1, c+80)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 4
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = c0
	kP = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	a0 = m.T0[kP].(func(*base.Module, int32, int32, int32) int32)(m, 8641678, 18, c0)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	eH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eH
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = eH
	m.StepsLeft = b - 1
	kR = Fn782(m, h, a0, c+672, 1, 0, c+72)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	if kT&64 != 0 {
		goto D
	}
	kU = *(*int32)(unsafe.Add(a, uint32(a0)))
	c1 = kU - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = c1
	if c1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn10608(m, a0)
	a = m.M
	b = m.StepsLeft
D:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 2
	kV = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	a1 = m.T0[kV].(func(*base.Module, int32, int32, int32) int32)(m, 8641697, 16, 1)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	eI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eI
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = eI
	m.StepsLeft = b - 1
	kX = Fn782(m, h, a1, c+656, 1, 0, c - -64)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if kZ&64 != 0 {
		goto E
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c2 = k0 - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = c2
	if c2 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn10608(m, a1)
	a = m.M
	b = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 0
	m.StepsLeft = b - 1
	n = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(n))) = 644245094401
	k2 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+21)) = uint8(k2)
	k3 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k3
	k4 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(k4)
	m.StepsLeft = b - 1
	y = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(y))) = 644245094401
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+33)) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(y)+32)) = uint8(c4)
	eJ = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = y
	py = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = py
	m.StepsLeft = b - 1
	k6 = Fn771(m, h, n, c+640, 513, c3, c+56)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if k8&64 != 0 {
		goto F
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(n)))
	c5 = k9 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = 0
	m.StepsLeft = b - 1
	o = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(o))) = 644245094401
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+23)) = uint8(lb)
	lc = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = lc
	ld = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(o)+19)) = ld
	m.StepsLeft = b - 1
	z = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(z))) = 644245094401
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+33)) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(z)+32)) = uint8(c4)
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eJ
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = z
	pz = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = pz
	m.StepsLeft = b - 1
	lf = Fn771(m, h, o, c+624, 513, c6, c+48)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if lh&64 != 0 {
		goto G
	}
	li = *(*int32)(unsafe.Add(a, uint32(o)))
	c7 = li - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn10608(m, o)
	a = m.M
	b = m.StepsLeft
G:
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 0
	m.StepsLeft = b - 1
	p = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	lk = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+19)) = uint8(lk)
	ll = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(ll)
	lm = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(lm)
	m.StepsLeft = b - 1
	A = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(A))) = 644245094401
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+33)) = uint8(c8)
	lo = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(A)+32)) = uint8(lo)
	pA = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = pA
	pB = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = pB
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = A
	pC = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = pC
	m.StepsLeft = b - 1
	lp = Fn771(m, h, p, c+608, 513, c8, c+40)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if lr&64 != 0 {
		goto H
	}
	ls = *(*int32)(unsafe.Add(a, uint32(p)))
	c9 = ls - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 0
	m.StepsLeft = b - 1
	u = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+24)) = uint8(lu)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 7809653462537629289
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(u))) = 644245094401
	m.StepsLeft = b - 1
	W = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(W))) = 644245094401
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+28)) = uint8(da)
	lw = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = lw
	pD = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = pD
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = W
	pE = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = pE
	m.StepsLeft = b - 1
	lx = Fn771(m, h, u, c+592, 513, da, c+32)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if lz&64 != 0 {
		goto I
	}
	lA = *(*int32)(unsafe.Add(a, uint32(u)))
	db = lA - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn10608(m, u)
	a = m.M
	b = m.StepsLeft
I:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 0
	m.StepsLeft = b - 1
	q = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(q))) = 644245094401
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+27)) = uint8(dc)
	lC = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(q)+23)) = lC
	pF = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = pF
	eL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = eL
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eL
	m.StepsLeft = b - 1
	lD = Fn771(m, h, q, c+568, 513, dc, c+24)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if lF&64 != 0 {
		goto J
	}
	lG = *(*int32)(unsafe.Add(a, uint32(q)))
	dd = lG - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	if dd != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn10608(m, q)
	a = m.M
	b = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	m.StepsLeft = b - 1
	k = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+34)) = uint8(de)
	lI = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(k)+32)) = uint16(lI)
	pG = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = pG
	pH = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = pH
	eM = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = eM
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eM
	m.StepsLeft = b - 1
	lJ = Fn771(m, h, k, c+544, 513, de, c+16)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if lL&64 != 0 {
		goto K
	}
	lM = *(*int32)(unsafe.Add(a, uint32(k)))
	df = lM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	m.StepsLeft = b - 1
	r = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(r))) = 644245094401
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(dg)
	pI = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = pI
	pJ = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = pJ
	eN = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = eN
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eN
	m.StepsLeft = b - 1
	lO = Fn771(m, h, r, c+520, 513, dg, c+8)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if lQ&64 != 0 {
		goto L
	}
	lR = *(*int32)(unsafe.Add(a, uint32(r)))
	dh = lR - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dh
	if dh != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn10608(m, r)
	a = m.M
	b = m.StepsLeft
L:
	m.StepsLeft = b - 1
	lS = Fn4501(m, h+44, 8478529, 8)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, _consts[23]))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+336))
	dj = 2
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	dk = 0
	m.StepsLeft = b - 1
	X = Fn249(m, di+32, lU, dj, base.B2i32(lV != dj), dk, dk)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, _consts[23]))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+376))
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = dm
	lX = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if lX&64 != 0 {
		goto ab
	}
	dn = 262
ac:
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = dn
	lY = *(*int32)(unsafe.Add(a, uint32(dl)+340))
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = lY
	m.StepsLeft = b - 1
	a2 = Fn4928(m, 120)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(a2))) = 644245094401
	base.MemoryCopy(m, a2+16, int32(8700443), int32(97))
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(a2)+113)) = uint8(do)
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = a2
	l2 = *(*int32)(unsafe.Add(a, _consts[23]))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = 364
	*(*int32)(unsafe.Add(a, _consts[71])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = 365
	dp = 12623400
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = dp
	base.MemoryCopy(m, dp, int32(10388308), int32(100))
	*(*int32)(unsafe.Add(a, _consts[72])) = 366
	*(*int32)(unsafe.Add(a, _consts[73])) = 367
	*(*int32)(unsafe.Add(a, _consts[74])) = 368
	*(*int32)(unsafe.Add(a, _consts[75])) = 32
	*(*int32)(unsafe.Add(a, _consts[76])) = 369
	*(*int32)(unsafe.Add(a, _consts[77])) = 370
	*(*int32)(unsafe.Add(a, _consts[78])) = 371
	*(*int32)(unsafe.Add(a, _consts[79])) = 372
	*(*int32)(unsafe.Add(a, _consts[80])) = 373
	*(*int32)(unsafe.Add(a, _consts[81])) = 374
	l4 = *(*int32)(unsafe.Add(a, _consts[82]))
	g = c + 692
	base.MemoryFill(m, g, do, int32(332))
	l5 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	l6 = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, 8466654, 9, 1)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = l6
	m.StepsLeft = b - 1
	dq = Fn760(m, g, l4, 8192)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = dq
	base.MemoryFill(m, g, int32(0), int32(332))
	l9 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ma = m.T0[l9].(func(*base.Module, int32, int32, int32) int32)(m, 8466473, 15, 1)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = ma
	m.StepsLeft = b - 1
	mc = Fn760(m, g, dq, 8192)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = mc
	me = *(*int32)(unsafe.Add(a, _consts[83]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mf = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	mg = m.T0[mf].(func(*base.Module, int32, int32, int32) int32)(m, 8466729, 14, 1)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mg
	m.StepsLeft = b - 1
	mi = Fn760(m, g, me, 8192)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = mi
	mk = *(*int32)(unsafe.Add(a, _consts[86]))
	base.MemoryFill(m, g, int32(0), int32(332))
	ml = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	mm = m.T0[ml].(func(*base.Module, int32, int32, int32) int32)(m, 8486355, 13, 1)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mm
	m.StepsLeft = b - 1
	dr = Fn760(m, g, mk, 8192)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = dr
	base.MemoryFill(m, g, int32(0), int32(332))
	mp = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	mq = m.T0[mp].(func(*base.Module, int32, int32, int32) int32)(m, 8486369, 28, 1)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mq
	m.StepsLeft = b - 1
	ms = Fn760(m, g, dr, 8192)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = ms
	mu = *(*int32)(unsafe.Add(a, _consts[87]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mv = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	mw = m.T0[mv].(func(*base.Module, int32, int32, int32) int32)(m, 8485943, 29, 1)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mw
	m.StepsLeft = b - 1
	my = Fn760(m, g, mu, 8192)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = my
	mA = *(*int32)(unsafe.Add(a, _consts[87]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mB = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	mC = m.T0[mB].(func(*base.Module, int32, int32, int32) int32)(m, 8486301, 28, 1)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mC
	m.StepsLeft = b - 1
	mE = Fn760(m, g, mA, 8192)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = mE
	mG = *(*int32)(unsafe.Add(a, _consts[87]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mH = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	mI = m.T0[mH].(func(*base.Module, int32, int32, int32) int32)(m, 8486229, 36, 1)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mI
	m.StepsLeft = b - 1
	mK = Fn760(m, g, mG, 8192)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = mK
	mM = *(*int32)(unsafe.Add(a, _consts[87]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mN = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	mO = m.T0[mN].(func(*base.Module, int32, int32, int32) int32)(m, 8486266, 34, 1)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mO
	m.StepsLeft = b - 1
	mQ = Fn760(m, g, mM, 8192)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = mQ
	m.StepsLeft = b - 1
	mS = Fn402(m, 8634706, 9, 8631391, 1, l1)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mU = Fn402(m, 8643850, 11, 8619142, 1, l1)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mW = Fn402(m, 8677572, 12, 8632703, 1, l1)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mY = Fn402(m, 8646585, 21, 8631405, 1, l1)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m0 = Fn402(m, 8673306, 11, 8633158, 1, l1)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m2 = Fn402(m, 8678797, 11, 8619125, 1, l1)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m4 = Fn402(m, 8668115, 12, 8633158, 1, l1)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m6 = Fn402(m, 8672116, 12, 8633175, 1, l1)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ds = Fn402(m, 8677471, 12, 8616386, 5, l1)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m9 = Fn402(m, 8673318, 12, 8633175, 1, l1)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nb = Fn402(m, 8665329, 12, 8631391, 1, l1)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nd = Fn402(m, 8646563, 21, 8631361, 1, l1)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nf = Fn402(m, 8626196, 8, 8633175, 1, l1)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nh = Fn402(m, 8647502, 8, 8631391, 1, l1)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dt = Fn400(m, 8631634, 22, 0, 5, l1)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	du = Fn400(m, 8639356, 19, 1, 5, l1)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dv = Fn400(m, 8643610, 19, 2, 5, l1)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	nn = Fn4501(m, nm, 8551275, 8)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, _consts[23]))
	np = *(*int32)(unsafe.Add(a, uint32(no)+336))
	dx = 2
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	dy = 0
	m.StepsLeft = b - 1
	Y = Fn249(m, dw+32, np, dx, base.B2i32(nq != dx), dy, dy)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, _consts[23]))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+360))
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = dA
	ns = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if ns&64 != 0 {
		goto ad
	}
	dB = 262
ae:
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = dB
	nt = *(*int32)(unsafe.Add(a, uint32(dz)+340))
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = nt
	m.StepsLeft = b - 1
	v = Fn4928(m, 56)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(v))) = 644245094401
	base.MemoryCopy(m, v+16, int32(8601187), int32(39))
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+55)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(Y)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = v
	nv = 12714052
	nw = *(*int32)(unsafe.Add(a, _consts[23]))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+112))
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = nx
	ny = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	nz = Fn4501(m, ny, 8551273, 10)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, _consts[23]))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+336))
	dD = 2
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	m.StepsLeft = b - 1
	Z = Fn249(m, dC+32, nB, dD, base.B2i32(nC != dD), bs, bs)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[23]))
	dE = *(*int32)(unsafe.Add(a, uint32(bt)+360))
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = dE
	nE = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if nE&64 != 0 {
		goto af
	}
	dF = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(Z)+48)) = dF
	nF = *(*int32)(unsafe.Add(a, uint32(bt)+340))
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = nF
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = v
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if nG&64 != 0 {
		goto ah
	}
	nH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = nH + 1
	dG = 262
ai:
	*(*int32)(unsafe.Add(a, uint32(Z)+72)) = dG
	nI = *(*int32)(unsafe.Add(a, uint32(bt)+112))
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = nI
	nJ = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	nK = Fn4501(m, nJ, 8542433, 12)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, _consts[23]))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+336))
	dI = 2
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	dJ = 0
	m.StepsLeft = b - 1
	aa = Fn249(m, dH+32, nM, dI, base.B2i32(nN != dI), dJ, dJ)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, _consts[23]))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+360))
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = dL
	nP = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if nP&64 != 0 {
		goto aj
	}
	dM = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = dM
	nQ = *(*int32)(unsafe.Add(a, uint32(dK)+340))
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = nQ
	m.StepsLeft = b - 1
	j = Fn4928(m, 48)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 115964116992
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+43)) = uint8(bu)
	pK = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = pK
	pL = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = pL
	pM = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = pM
	nS = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(j)+39)) = nS
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = 262
	nT = 12714052
	nU = *(*int32)(unsafe.Add(a, _consts[23]))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+112))
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = nV
	nW = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	nX = Fn4501(m, nW, 8421953, 11)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, _consts[23]))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+336))
	dO = 2
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	m.StepsLeft = b - 1
	ab = Fn249(m, dN+32, nZ, dO, base.B2i32(n0 != dO), bu, bu)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[23]))
	dP = *(*int32)(unsafe.Add(a, uint32(a6)+360))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = dP
	n2 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if n2&64 != 0 {
		goto al
	}
	dQ = 262
am:
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = dQ
	n3 = *(*int32)(unsafe.Add(a, uint32(a6)+340))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = n3
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = j
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if n4&64 != 0 {
		goto an
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n5 + 1
	dR = 262
ao:
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = dR
	n6 = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(a6)+336))
	n8 = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	dS = 0
	m.StepsLeft = b - 1
	ac = Fn249(m, ds+24, n7, 2, base.B2i32(n8&-256 != 2147483392), dS, dS)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, _consts[23]))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+376))
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = dU
	oa = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if oa&64 != 0 {
		goto ap
	}
	dV = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = dV
	ob = *(*int32)(unsafe.Add(a, uint32(dT)+340))
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = ob
	m.StepsLeft = b - 1
	a3 = Fn4928(m, 88)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 283467841536
	*(*int64)(unsafe.Add(a, uint32(a3))) = 644245094401
	base.MemoryCopy(m, a3+16, int32(8617854), int32(66))
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(a3)+82)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = a3
	dW = *(*int32)(unsafe.Add(a, _consts[23]))
	od = *(*int32)(unsafe.Add(a, uint32(dW)+112))
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(dW)+336))
	of = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	m.StepsLeft = b - 1
	ad = Fn249(m, dt+24, oe, 2, base.B2i32(of&-256 != 2147483392), bv, bv)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, _consts[23]))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+372))
	*(*int32)(unsafe.Add(a, uint32(ad)+40)) = dY
	oh = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if oh&64 != 0 {
		goto ar
	}
	dZ = 262
as:
	*(*int32)(unsafe.Add(a, uint32(ad)+48)) = dZ
	oi = *(*int32)(unsafe.Add(a, uint32(dX)+340))
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = oi
	m.StepsLeft = b - 1
	i = Fn4928(m, 80)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 249108103168
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	base.MemoryCopy(m, i+16, int32(8677662), int32(58))
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+74)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(ad)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = i
	d0 = *(*int32)(unsafe.Add(a, _consts[23]))
	ok = *(*int32)(unsafe.Add(a, uint32(d0)+112))
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(d0)+336))
	om = *(*int32)(unsafe.Add(a, uint32(du)+12))
	m.StepsLeft = b - 1
	ae = Fn249(m, du+24, ol, 2, base.B2i32(om&-256 != 2147483392), bw, bw)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[23]))
	d1 = *(*int32)(unsafe.Add(a, uint32(a7)+372))
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = d1
	oo = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	if oo&64 != 0 {
		goto at
	}
	d2 = 262
au:
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = d2
	op = *(*int32)(unsafe.Add(a, uint32(a7)+340))
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = op
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = i
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if oq&64 != 0 {
		goto av
	}
	or = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = or + 1
	d3 = 262
aw:
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = d3
	os = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(a7)+336))
	ou = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	d4 = 0
	m.StepsLeft = b - 1
	af = Fn249(m, dv+24, ot, 2, base.B2i32(ou&-256 != 2147483392), d4, d4)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[23]))
	d5 = *(*int32)(unsafe.Add(a, uint32(bx)+372))
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = d5
	ow = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if ow&64 != 0 {
		goto ax
	}
	d6 = 262
ay:
	*(*int32)(unsafe.Add(a, uint32(af)+48)) = d6
	ox = *(*int32)(unsafe.Add(a, uint32(bx)+340))
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = ox
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = i
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if oy&64 != 0 {
		goto az
	}
	oz = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = oz + 1
	d7 = 262
aA:
	*(*int32)(unsafe.Add(a, uint32(af)+72)) = d7
	oA = *(*int32)(unsafe.Add(a, uint32(bx)+112))
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = oA
	oB = m.G0
	d = oB - 432
	m.G0 = d
	oC = *(*int32)(unsafe.Add(a, _consts[86]))
	a8 = d + 100
	base.MemoryFill(m, a8, int32(0), int32(332))
	oD = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	oE = m.T0[oD].(func(*base.Module, int32, int32, int32) int32)(m, 8486415, 18, 1)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = oE
	m.StepsLeft = b - 1
	oG = Fn760(m, a8, oC, 8192)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = oG
	oI = 12622908
	base.MemoryCopy(m, oI, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[99])) = 321
	*(*int32)(unsafe.Add(a, _consts[100])) = 322
	*(*int32)(unsafe.Add(a, _consts[101])) = 16
	base.MemoryFill(m, a8, int32(0), int32(332))
	oJ = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	oK = m.T0[oJ].(func(*base.Module, int32, int32, int32) int32)(m, 8490891, 13, 1)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = 9193280
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = oK
	m.StepsLeft = b - 1
	ag = Fn760(m, a8, 0, 73760)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	m.StepsLeft = b - 1
	s = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(s))) = 644245094401
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+23)) = uint8(d8)
	oO = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(s)+19)) = oO
	oP = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = oP
	eO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = eO
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eO
	m.StepsLeft = b - 1
	oQ = Fn771(m, ag, s, d+80, 129, d8, d+16)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if oS&64 != 0 {
		goto M
	}
	oT = *(*int32)(unsafe.Add(a, uint32(s)))
	d9 = oT - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = d9
	if d9 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn10608(m, s)
	a = m.M
	b = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	m.StepsLeft = b - 1
	t = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(t))) = 644245094401
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+27)) = uint8(ea)
	oV = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(t)+23)) = oV
	pN = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = pN
	eP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = eP
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eP
	m.StepsLeft = b - 1
	oW = Fn771(m, ag, t, d+56, 129, ea, d+8)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if oY&64 != 0 {
		goto N
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(t)))
	eb = oZ - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eb
	if eb != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn10608(m, t)
	a = m.M
	b = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	m.StepsLeft = b - 1
	w = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+24)) = uint8(ec)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 7311146993653867886
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(w))) = 644245094401
	eQ = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eQ
	*(*int64)(unsafe.Add(a, uint32(d))) = eQ
	m.StepsLeft = b - 1
	o1 = Fn771(m, ag, w, d+32, 129, ec, d)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if o3&64 != 0 {
		goto O
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(w)))
	ed = o4 - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ed
	if ed != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn10608(m, w)
	a = m.M
	b = m.StepsLeft
O:
	*(*int32)(unsafe.Add(a, _consts[106])) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+252)) = 323
	*(*int32)(unsafe.Add(a, uint32(ag)+240)) = 12622908
	m.G0 = d + 432
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = ee
	m.G0 = c + 1024
	m.StepsLeft = b
	return ee
a:
	m.StepsLeft = b
	return 0
P:
	bS = 6
	goto Q
R:
	bX = 6
	goto S
T:
	b5 = 6
	goto U
V:
	ce = 6
	goto W
X:
	cM = 6
	goto Y
Z:
	cV = 6
	goto aa
ab:
	dn = 6
	goto ac
ad:
	dB = 6
	goto ae
af:
	dF = 6
	goto ag
ah:
	dG = 6
	goto ai
aj:
	dM = 6
	goto ak
al:
	dQ = 6
	goto am
an:
	dR = 6
	goto ao
ap:
	dV = 6
	goto aq
ar:
	dZ = 6
	goto as
at:
	d2 = 6
	goto au
av:
	d3 = 6
	goto aw
ax:
	d6 = 6
	goto ay
az:
	d7 = 6
	goto aA
}
func Fn1792(m *base.Module, l0 int32, l1 int32) {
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
	mB = Fn696(m, cN, c+12, gg)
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
	Fn672(m, bz, bA, 0, bC, bB)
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
	mJ = Fn4533(m, a5)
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
	Fn679(m, 3, 8546341, 0)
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
	Fn671(m, ge, 3)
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
	gi = Fn689(m, cO, gh)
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
	Fn679(m, 2, 8546382, 0)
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
	mQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gl)>>3)&28)+uint32(_consts[108])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gn)>>3)&28)+uint32(_consts[109])))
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
	mS = *(*int32)(unsafe.Add(a, _consts[110]))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(mS)+27)))
	if mT&2 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	d = Fn3221(m)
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
	tD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lk)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(tD)>>(uint(lk)%32))&1 == 0 {
		ad = O
		goto d
	}
	if a1 != 1 {
		goto bM
	}
bN:
	tF = *(*int32)(unsafe.Add(a, _consts[23]))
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
	tK = Fn10583(m, cB+16, P+16, lx)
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
	bq = Fn4954(m)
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
	tW = Fn4539(m, d, P, p)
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
	bv = Fn4665(m, md)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f6 = Fn1793(m, k, bv)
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
	Fn4930(m, bv)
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
	uV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mh)>>3)&28)+uint32(_consts[108])))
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
	bw = Fn4954(m)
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
	u6 = Fn10583(m, cJ+16, r+16, mq)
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
	vb = Fn4539(m, d, r, D)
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
	Fn4930(m, r)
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
	br = Fn4665(m, lF)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn1793(m, k, br)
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
	Fn4930(m, br)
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
	uk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lX)>>3)&28)+uint32(_consts[108])))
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
	ul = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lY)>>3)&28)+uint32(_consts[109])))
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
	bs = Fn4954(m)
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
	ux = Fn10583(m, cF+16, u+16, l7)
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
	uC = Fn4539(m, d, u, B)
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
	Fn4930(m, f3)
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
	pC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iB)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(pC)>>(uint(iB)%32))&1 == 0 {
		Z = K
		goto e
	}
	if aT != 1 {
		goto cw
	}
cx:
	pE = *(*int32)(unsafe.Add(a, _consts[23]))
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
	pJ = Fn10583(m, b0+16, L+16, iO)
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
	pT = Fn4539(m, d, L, b3)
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
	Fn679(m, 3, 8472237, 0)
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
	aC = Fn3192(m)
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
	Fn4470(m, 0, 8395296, c)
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
	Fn4930(m, aC)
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
	Fn10608(m, aC)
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
	ov = Fn10583(m, bQ+16, y+16, hE)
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
	oD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hJ)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(oD)>>(uint(hJ)%32))&1 == 0 {
		Y = F
		goto f
	}
	if aQ != 1 {
		goto cN
	}
cO:
	oF = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bd = Fn4954(m)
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
	oL = Fn4539(m, d, y, e)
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
	nU = Fn10583(m, bK+16, aF+16, hi)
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
	aN = Fn4954(m)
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
	Fn4470(m, hd, 8444941, hd)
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
	nn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gQ)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(nn)>>(uint(gQ)%32))&1 == 0 {
		aE = aj
		goto p
	}
	if aL != 1 {
		goto c0
	}
c1:
	np = *(*int32)(unsafe.Add(a, _consts[23]))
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
	nu = Fn10583(m, bI+16, E+16, g3)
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
	ba = Fn4954(m)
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
	nL = Fn4539(m, d, E, l)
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
	m7 = Fn10583(m, bF+16, R+16, gx)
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
	na = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gB)>>3)&28)+uint32(_consts[108])))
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
	nb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gD)>>3)&28)+uint32(_consts[109])))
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
	cX = 8626981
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
	nc = *(*int32)(unsafe.Add(a, _consts[23]))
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
	a7 = Fn4954(m)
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
	Fn4647(m, bG)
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
	no = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gS)>>3)&28)+uint32(_consts[109])))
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
	a9 = Fn4954(m)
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
	Fn4647(m, c+16)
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
	dh = 8626981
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
	v = Fn1793(m, k, aF)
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
	n3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hn)>>3)&28)+uint32(_consts[108])))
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
	bb = Fn4954(m)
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
	oe = Fn10583(m, bN+16, v+16, hw)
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
	oj = Fn4539(m, d, v, j)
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
	Fn4930(m, v)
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
	n4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hp)>>3)&28)+uint32(_consts[109])))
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
	n9 = Fn4485(m, v)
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
	Fn4647(m, bO)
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
	w = Fn1793(m, k, y)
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
	oO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hU)>>3)&28)+uint32(_consts[108])))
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
	be = Fn4954(m)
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
	oZ = Fn10583(m, bT+16, w+16, h3)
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
	o4 = Fn4539(m, d, w, e)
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
	Fn4930(m, w)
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
	aP = Fn4954(m)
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
	oE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hL)>>3)&28)+uint32(_consts[109])))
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
	oP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hW)>>3)&28)+uint32(_consts[109])))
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
	oU = Fn4485(m, w)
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
	Fn4647(m, bU)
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
	Fn4647(m, q+16)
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
	s7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kV)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(s7)>>(uint(kV)%32))&1 == 0 {
		aK = at
		goto m
	}
	if aZ != 1 {
		goto d7
	}
d8:
	s9 = *(*int32)(unsafe.Add(a, _consts[23]))
	fl = *(*int32)(unsafe.Add(a, uint32(s9)+88))
	if fl != H {
		goto d9
	}
ea:
	k5 = 0
	m.StepsLeft = b - 1
	Fn4470(m, k5, 8444941, k5)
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
	st = Fn10583(m, co+16, aI+16, kx)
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
	rC = Fn10583(m, cf+16, A+16, jV)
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
	rI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j2)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(rI)>>(uint(j2)%32))&1 == 0 {
		ab = G
		goto g
	}
	if aW != 1 {
		goto ek
	}
el:
	rK = *(*int32)(unsafe.Add(a, _consts[23]))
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
	rQ = Fn4539(m, d, A, ci)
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
	bk = Fn4665(m, jx)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eC = Fn1793(m, k, bk)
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
	Fn4930(m, bk)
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
	q1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jB)>>3)&28)+uint32(_consts[108])))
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
	ra = Fn10583(m, cb+16, g+16, jJ)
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
	rl = Fn4539(m, d, g, aq)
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
	Fn4930(m, g)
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
	bh = Fn4665(m, iY)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn1793(m, k, bh)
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
	Fn4930(m, bh)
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
	qh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jg)>>3)&28)+uint32(_consts[108])))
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
	qi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jh)>>3)&28)+uint32(_consts[109])))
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
	qs = Fn10583(m, b6+16, i+16, jn)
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
	qD = Fn4539(m, d, i, ao)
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
	Fn4930(m, ez)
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
	pj = Fn10583(m, bW+16, T+16, ic)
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
	pk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ik)>>3)&28)+uint32(_consts[108])))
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
	pl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(im)>>3)&28)+uint32(_consts[109])))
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
	dU = 8626981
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
	pm = *(*int32)(unsafe.Add(a, _consts[23]))
	dW = *(*int32)(unsafe.Add(a, uint32(pm)+88))
	if dW != T {
		goto e7
	}
e8:
	ix = 0
	m.StepsLeft = b - 1
	Fn4470(m, ix, 8444941, ix)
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
	Fn4648(m, bY)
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
	py = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn781(m, d2, aS)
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
	pD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iD)>>3)&28)+uint32(_consts[109])))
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
	p1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i1)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(p1)>>(uint(i1)%32))&1 == 0 {
		goto A
	}
	if aU != 1 {
		goto fo
	}
fp:
	p3 = *(*int32)(unsafe.Add(a, _consts[23]))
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
	am = Fn1793(m, k, z)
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
	p6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jb)>>3)&28)+uint32(_consts[108])))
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
	p7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jc)>>3)&28)+uint32(_consts[109])))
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
	p2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i3)>>3)&28)+uint32(_consts[109])))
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
	qG = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4930(m, i)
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
	Fn781(m, ex, ao)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	goto a8
eQ:
	m.StepsLeft = b - 1
	qn = Fn4485(m, i)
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
	Fn4648(m, b8)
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
	qU = Fn1793(m, k, bj)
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
	q2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jD)>>3)&28)+uint32(_consts[109])))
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
	ro = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4930(m, g)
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
	Fn781(m, eK, aq)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto a9
eB:
	m.StepsLeft = b - 1
	q5 = Fn4485(m, g)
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
	Fn4648(m, cd)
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
	n = Fn1793(m, k, A)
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
	rT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kd)>>3)&28)+uint32(_consts[108])))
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
	r2 = Fn10583(m, ck+16, n+16, kl)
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
	sd = Fn4539(m, d, n, ar)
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
	Fn4930(m, n)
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
	rJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j4)>>3)&28)+uint32(_consts[109])))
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
	rU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kf)>>3)&28)+uint32(_consts[109])))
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
	sg = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4930(m, n)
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
	Fn781(m, e5, ar)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	goto bf
fN:
	m.StepsLeft = b - 1
	rX = Fn4485(m, n)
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
	Fn4648(m, cm)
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
	o = Fn1793(m, k, aI)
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
	sA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kE)>>3)&28)+uint32(_consts[108])))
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
	sJ = Fn10583(m, cs+16, o+16, kM)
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
	sU = Fn4539(m, d, o, as)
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
	Fn4930(m, o)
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
	sB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kG)>>3)&28)+uint32(_consts[109])))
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
	sX = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4930(m, o)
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
	Fn781(m, fj, as)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	goto bj
gc:
	m.StepsLeft = b - 1
	sE = Fn4485(m, o)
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
	Fn4648(m, cu)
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
	s8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kX)>>3)&28)+uint32(_consts[109])))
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
	tf = Fn10583(m, cw+16, H+16, k9)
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
	tv = Fn4539(m, d, H, cz)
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
	ty = *(*int32)(unsafe.Add(a, _consts[0]))
	if ty != 0 {
		goto k
	}
	goto gB
gE:
	m.StepsLeft = b - 1
	Fn781(m, fy, a0)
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
	Fn4648(m, cy)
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
	fw = 8626981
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
	tE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lm)>>3)&28)+uint32(_consts[109])))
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
	a2 = Fn4954(m)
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
	t4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lI)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(t4)>>(uint(lI)%32))&1 == 0 {
		goto B
	}
	if a3 != 1 {
		goto gX
	}
gY:
	t6 = *(*int32)(unsafe.Add(a, _consts[23]))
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
	au = Fn1793(m, k, C)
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
	t9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lS)>>3)&28)+uint32(_consts[108])))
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
	ua = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lT)>>3)&28)+uint32(_consts[109])))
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
	t5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lK)>>3)&28)+uint32(_consts[109])))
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
	us = Fn4485(m, u)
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
	Fn4647(m, cG)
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
	uO = Fn1793(m, k, bu)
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
	uW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mj)>>3)&28)+uint32(_consts[109])))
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
	u1 = Fn4485(m, r)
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
	Fn4647(m, cK)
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
func Fn5608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f7, d, f8, B, a4, cK, f9, cL, ga, f, cM, gb, gc, a5, gd, ge int32
	var gf, cN, gg, an, cO, cP, cQ, gh, cR, cS, gi, ao, gj, gk, gl, gm int32
	var cT, gn, gp, gq, a6, gr, gs, gt, gu, gv, gw, a7, gx, gy, gz, cU int32
	var gA, ap, cV, cW, cX, gB, cY, cZ, gC, aq, gD, gE, gF, gG, c0, gH int32
	var gI, gJ, a8, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, U, gZ, ar, c1, V, c2, as, a9, c3, c4, g0, ba, g1, c5 int32
	var c6, c7, q, c8, g2, c9, da, j, db, dc, dd, bb, g3, g4, g5, bc int32
	var bd, t, u, be, g6, g7, de, g8, df, g9, ha, hb, hc, hd, he, W int32
	var hf, hg, hh, hi, hj, hk, C, D, hl, at, bf, X, dg, au, bg, dh int32
	var di, hm, bh, hn, dj, dk, dl, r, dm, ho, dn, do, k, dp, dq, dr int32
	var bi, hp, hq, hr, bj, bk, v, w, bl, hs, ht, ds, hu, dt, hv, hw int32
	var hx, hy, hz, hA, Y, hB, hC, hD, hE, hF, hG, E, du, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, dv, h3, h4, dw, h5, h6, h7, h8, x, h9, ia, F, av int32
	var dx, dy, dz, ib, dA, dB, bm, ic, id, ie, ig, bn, ih, ii, bo, ij int32
	var ik, bp, il, aw, im, bq, in, io, br, ip, iq, bs, dC, ir, is, dD int32
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, ax, iF, iG, G int32
	var ay, dE, dF, dG, iH, dH, dI, bt, iI, iJ, iK, iL, bu, iM, iN, bv int32
	var iO, iP, bw, iQ, H, az, dJ, dK, dL, iR, dM, dN, bx, iS, iT, iU int32
	var iV, by, iW, iX, bz, iY, iZ, bA, i0, I, aA, dO, dP, dQ, i1, dR int32
	var dS, bB, i2, i3, i4, i5, bC, i6, i7, bD, i8, i9, bE, dT, bF, dU int32
	var dV, dW, dX, bG, aB, dY, dZ, d0, bH, aC, d1, d2, bI, d3, d4, aD int32
	var ja, jb, jc, jd, je, jf, jg, jh, ji, d5, jj, aE, Z, d6, aF, aG int32
	var d7, d8, jk, bJ, jl, d9, bK, n, jm, ea, eb, o, ec, jn, jo, aa int32
	var ab, jp, jq, jr, js, jt, ed, ju, jv, ee, jw, jx, jy, ef, jz, jA int32
	var jB, jC, jD, jE, jF, bL, jG, jH, eg, jI, jJ, jK, jL, jM, jN, eh int32
	var jO, jP, jQ, jR, ei, jS, jT, jU, jV, bM, jW, jX, jY, jZ, j0, j1 int32
	var ej, j2, j3, j4, bN, i, ac, J, aH, ek, j5, j6, j7, ad, ae, j8 int32
	var aI, j9, el, em, en, eo, ep, eq, er, bO, bP, es, et, eu, ev, ew int32
	var bQ, ex, ey, bR, bS, bT, ez, ka, kb, kc, aJ, kd, ke, aK, bU, kf int32
	var kg, kh, aL, ki, kj, eA, aM, eB, eC, kk, eD, kl, km, kn, bV, eE int32
	var ko, kp, bW, kq, kr, ks, y, kt, ku, K, eF, aN, eG, kv, eH, kw int32
	var eI, eJ, af, aO, kx, aP, ky, eK, eL, eM, eN, eO, eP, eQ, bX, bY int32
	var eR, eS, eT, eU, aQ, bZ, eV, eW, eX, eY, b0, b1, eZ, e0, b2, b3 int32
	var b4, e1, e2, b5, b6, b7, e3, kz, kA, kB, aR, kC, kD, b8, aS, kE int32
	var kF, b9, e4, kG, e5, kH, kI, kJ, ca, cb, aT, kK, kL, e6, cc, kM int32
	var e7, kN, e8, kO, s, ag, e9, kP, fa, kQ, kR, kS, aU, kT, kU, fb int32
	var aV, fc, fd, kV, fe, kW, kX, kY, cd, ff, kZ, k0, ce, k1, k2, k3 int32
	var aW, k4, k5, k6, k7, fg, k8, k9, cf, cg, la, fh, fi, fj, ch, lb int32
	var lc, ld, le, lf, lg, fk, lh, li, lj, lk, l, ci, fl, fm, fn, ll int32
	var fo, lm, cj, ln, L, lo, lp, ah, ck, lq, z, lr, fp, ai, cl, fq int32
	var ls, N, lt, fr, lu, fs, lv, lw, ft, lx, ly, lz, lA, lB, O, fu int32
	var cm, lC, fv, lD, fw, aX, lE, lF, lG, aY, fx, cn, co, fy, lH, fz int32
	var aZ, cp, lI, A, lJ, lK, P, cq, lL, a0, lM, lN, lO, p, lP, lQ int32
	var lR, aj, lS, fA, fB, lT, lU, a1, fC, fD, fE, lV, fF, fG, lW, cr int32
	var cs, fH, lX, lY, lZ, fI, l2, l3, l4, l5, l6, l7, Q, a2, fJ, fK int32
	var fL, l8, fM, fN, ct, l9, ma, mb, mc, cu, md, me, cv, mf, mg, cw int32
	var R, cx, mh, cy, fO, mi, mj, g, h, cz, fP, mk, ml, mm, mn, cA int32
	var fQ, mo, mp, mq, mr, fR, ms, mt, mu, mv, mw, c, fS, mx, e int32
	var my, mz, mA, mB, mC, mD, mE, mF, mG, ak, mH, S, fT, fU, al, fV float64
	var mI, mJ, mK float64
	var am, cB, T, fW, fX, fY, fZ, cC, f0, f1, f2, cD, cE, cF, f3, f4 int64
	var cG, cH, a3, cI, f5, cJ, f6, mL, mM, mN int64
	f7 = m.G0
	d = f7 - 240
	m.G0 = d
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f8 != 0 {
		e = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+204))
	if a4 != 0 {
		goto ao
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(B)+212))
	if 5000 <= cL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B)+212)) = cL + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cM {
	case 0:
		c = cM
		goto b
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		goto aw
	case 7:
		goto ax
	case 8:
		goto ay
	case 9:
		goto az
	case 10:
		goto aA
	case 11:
		goto aB
	case 12:
		goto aC
	case 13:
		goto aD
	case 14:
		goto aE
	case 15, 16:
		goto aF
	case 17:
		goto aG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, d+16)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = d + 240
	m.StepsLeft = b
	return e
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(B)+208))
	if !(uint32(a4-1) < uint32(cK)) {
		*(*int32)(unsafe.Add(a, uint32(B)+208)) = cK + 1
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B)+208)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 8596405
	m.StepsLeft = b - 1
	Fn5521(m, l0, 25, 8736387, d+224)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 == 0 {
		e = 0
		goto c
	}
a:
	m.StepsLeft = b
	return 0
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8596430
	m.StepsLeft = b - 1
	Fn5521(m, l0, 26, 8736387, d)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	e = 0
	goto c
b:
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(fS)+212))
	*(*int32)(unsafe.Add(a, uint32(fS)+212)) = mx - 1
	e = c
	goto c
x:
	e = 0
	goto c
y:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fQ != -1 {
		goto aH
	}
	fR = cA
aI:
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+4))
	m.StepsLeft = b - 1
	mu = Fn5572(m, l0, mt)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, mu)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	c = fR
	goto b
z:
	e = 0
	goto c
A:
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fP == -1 {
		c = cz
		goto b
	}
	mk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	ml = Fn5608(m, l0, mk+fP*40)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if mn != 0 {
		goto z
	}
	c = ml + cz
	goto b
d:
	if g == 2 {
		c = h
		goto b
	}
	e = 0
	goto c
B:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cx == 0 {
		c = R
		goto b
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cx)))
	if mh != 1 {
		c = R
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if cy == 0 {
		c = R
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cy)))
	if fO < 2 {
		c = R
		goto b
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	m.StepsLeft = b - 1
	Fn5516(m, mi, fO)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	c = R
	goto b
aJ:
	l7 = m.G0
	Q = l7 - 32
	m.G0 = Q
	if l0 == 0 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a2 <= 0 {
		goto C
	}
	fJ = 1
	fK = a2 - fJ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2 != fJ {
		goto aK
	}
	fM = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fM
	fN = fL + fK<<2
	ct = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	if ct != 0 {
		goto aM
	}
C:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, Q)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
D:
	m.G0 = Q + 32
	c = x
	goto b
aG:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fI == -1 {
		goto aN
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	l3 = Fn5608(m, l0, l2+fI*40)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l5 == 0 {
		R = l3
		goto B
	}
	e = 0
	goto c
aF:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == -1 {
		aj = 0
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ci == -1 {
		p = l
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fm = l * 40
	fn = fl + fm
	ll = *(*int32)(unsafe.Add(a, uint32(fn)))
	if ll&-2 != 16 {
		goto f
	}
	fo = fl + ci*40
	lm = *(*int32)(unsafe.Add(a, uint32(fo)))
	if lm != 11 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(fo)+24))
	if cj == 0 {
		goto f
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ln != 3 {
		goto f
	}
	mI = *(*float64)(unsafe.Add(a, uint32(cj)+16))
	if base.F64_ne(mI, float64(1)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 0
	m.StepsLeft = b - 1
	L = Fn5623(m, l0, fn, d+236)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lp != 0 {
		g = 1
		h = L
		goto d
	}
	ah = 2
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		g = ah
		h = L
		goto d
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if lq != 1 {
		g = ah
		h = L
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if z == 0 {
		g = ah
		h = L
		goto d
	}
	lr = *(*int32)(unsafe.Add(a, uint32(z)))
	if lr < 2 {
		g = ah
		h = L
		goto d
	}
	if z == 0 {
		goto E
	}
	fp = *(*int32)(unsafe.Add(a, uint32(z)))
	if fp <= 1 {
		goto E
	}
	ai = fp
	cl = 4
	fq = 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ls = *(*int32)(unsafe.Add(a, uint32(z)+8))
	N = *(*int32)(unsafe.Add(a, uint32(ls+cl)))
	if N == 0 {
		O = ai
		goto i
	}
	lt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if lt != 18 {
		O = ai
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(N)))
	if fr == 0 {
		O = ai
		goto i
	}
	lu = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if lu == 18 {
		O = ai
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if fs != 0 {
		goto aP
	}
aQ:
	ft = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ft != 0 {
		goto aR
	}
aS:
	lz = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[lz].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(z)))
	O = lB
i:
	fu = fq + 1
	if fu < O {
		ai = O
		cl = cl + 4
		fq = fu
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
E:
	g = ah
	h = L
	goto d
aE:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fk == -1 {
		goto aT
	}
	lh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	li = Fn5608(m, l0, lh+fk*40)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lk == 0 {
		cz = li
		goto A
	}
	goto z
aD:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e4 == -1 {
		goto aU
	}
	kG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	e5 = Fn5608(m, l0, kG+e4*40)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kI != 0 {
		c = e5
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ca = e5
	cb = kJ
aV:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aT+b9 <= cb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, d+112)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	e = 0
	goto c
aC:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ej == -1 {
		goto aX
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	j3 = Fn5608(m, l0, j2+ej*40)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	bN = j3
aY:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ac == 0 {
		goto aZ
	}
	aL = 0
	if base.B2i32(i == aL)|base.B2i32(ac == aL) != 0 {
		bW = aL
		goto F
	}
	m.StepsLeft = b - 1
	ki = Fn5025(m, ac, 8509289)
	a = m.M
	b = m.StepsLeft
	if ki != 0 {
		bW = 8568525
		goto F
	}
	kj = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if kj == 0 {
		goto G
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if eA <= 0 {
		goto G
	}
	aM = 0
	eB = eA
	eC = aL
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = *(*int32)(unsafe.Add(a, uint32(i)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(kk+aM)))
	if eD != 0 {
		goto a1
	}
	bV = eB
a2:
	eE = eC + 1
	if eE < bV {
		aM = aM + 4
		eB = bV
		eC = eE
		goto a0
	}
G:
	ko = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	kp = Fn5112(m, ko, ac)
	a = m.M
	b = m.StepsLeft
	bW = kp
F:
	y = bW
a3:
	if y == 0 {
		goto a4
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eF = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aN == eF {
		aS = eF
		goto H
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	if eG != 0 {
		goto a5
	}
a6:
	eI = 0
	if K == eI {
		aS = eI
		goto H
	}
	eJ = 0
	af = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if af == eJ {
		b8 = eJ
		goto I
	}
	aO = 0
	kx = m.G0
	aP = kx - 16
	m.G0 = aP
	if base.B2i32(af == aO)|base.B2i32(K == aO) != 0 {
		aR = aO
		goto o
	}
	ky = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ky == 0 {
		aR = aO
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	eL = base.I32_rotl(eK, int32(15))
	eM = eK ^ 15104
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if eN != 0 {
		goto a7
	}
	eT = eL
	eU = eM
a8:
	aQ = eU * 9
	bZ = base.I32_rotl(eT+aQ, int32(7)) * 5
	if y == 0 {
		b2 = bZ
		b3 = aQ
		goto J
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if eV == 0 {
		b2 = bZ
		b3 = aQ
		goto J
	}
	eW = eV
	eX = bZ
	eY = aQ
	b0 = y + 1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = (eY + eW&255) * 9
	eZ = base.I32_rotl(b1+eX, int32(7)) * 5
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if e0 != 0 {
		eW = e0
		eX = eZ
		eY = b1
		b0 = b0 + 1
		goto a9
	}
	b2 = eZ
	b3 = b1
J:
	b4 = 0
	e1 = b3 * 9
	e2 = 5
	b5 = base.I32_rotl(b2+e1, int32(7)) * e2
	b6 = b5 ^ e1 + base.I32_rotl(b5, int32(14))
	b7 = b6 ^ b5 + base.I32_rotl(b6, int32(26))
	e3 = b7 ^ b6 + base.I32_rotl(b7, e2)
	m.StepsLeft = b - 1
	kz = Fn5107(m, af, K, y, b4, e3^b7+base.I32_rotl(e3, int32(24)), aP+12)
	a = m.M
	b = m.StepsLeft
	kA = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if kA == b4 {
		aR = b4
		goto o
	}
	kB = *(*int32)(unsafe.Add(a, uint32(kz)+16))
	aR = kB
o:
	m.G0 = aP + 16
	m.StepsLeft = b - 1
	kC = Fn5540(m, aR)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	b8 = kC
I:
	aS = b8
H:
	if aS == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, aS)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	c = bN
	goto b
aB:
	jY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	jZ = Fn5557(m, l0, jY)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, jZ)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	c = 0
	goto b
aA:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ei == -1 {
		goto bb
	}
	jS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	jT = Fn5608(m, l0, jS+ei*40)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jV != 0 {
		goto bc
	}
	bM = 0
	m.StepsLeft = b - 1
	jW = Fn5622(m, l0, l1, bM, bM, bM)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	c = jW + jT
	goto b
az:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eh == -1 {
		goto bd
	}
	jO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	jP = Fn5608(m, l0, jO+eh*40)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jR == 0 {
		cA = jP
		goto y
	}
	goto x
ay:
	m.StepsLeft = b - 1
	Fn5571(m, l0)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	c = 0
	goto b
ax:
	ja = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	jc = Fn5608(m, l0, ja+jb*40)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if je != 0 {
		goto be
	}
	jf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	jh = Fn5608(m, l0, jf+jg*40)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	d5 = 0
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jj != 0 {
		e = d5
		goto c
	}
	aE = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Z <= aE {
		aa = aE
		ab = aE
		goto j
	}
	d6 = 1
	aF = Z - d6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == d6 {
		goto bf
	}
	bJ = 2
	jl = *(*int32)(unsafe.Add(a, uint32(aG+Z<<(uint(bJ)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = jl
	d9 = Z - bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d9
	bK = aG + aF<<(uint(bJ)%32)
	n = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	if aF != 1 {
		goto bg
	}
	ea = 0
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ea
	eb = aG + d9<<2
	o = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	if o == ec {
		goto bi
	}
	jn = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(n == 0)|base.B2i32(jn != 1) != 0 {
		aa = o
		ab = n
		goto j
	}
	jo = *(*int32)(unsafe.Add(a, uint32(n)))
	if jo == 1 {
		goto bj
	}
	aa = o
	ab = n
j:
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, jp, aa)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, jr, ab)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, d+48)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	e = d5
	goto c
aw:
	iv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	ix = Fn5608(m, l0, iv+iw*40)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if iz != 0 {
		goto bk
	}
	iA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	iC = Fn5608(m, l0, iA+iB*40)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if iE != 0 {
		e = 0
		goto c
	}
	ax = ix + iC
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch iF {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	default:
		c = ax
		goto b
	}
av:
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	dv = Fn5608(m, l0, h1+h2*40)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h4 != 0 {
		goto bo
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dw != -1 {
		goto bp
	}
	x = dv
bq:
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch h9 {
	case 0:
		goto aJ
	case 1:
		goto br
	case 2:
		goto bs
	case 3:
		goto bt
	default:
		c = x
		goto b
	}
au:
	hK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	hM = Fn5608(m, l0, hK+hL*40)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hO != 0 {
		goto bu
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	hR = Fn5608(m, l0, hP+hQ*40)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hT != 0 {
		e = 0
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	hW = Fn5554(m, l0, hU, hV)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hY = Fn5585(m, l0, hW)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, hY)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	c = hM + hR
	goto b
at:
	gO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	gQ = Fn5608(m, l0, gO+gP*40)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gS != 0 {
		goto bv
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	gV = Fn5608(m, l0, gT+gU*40)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gX != 0 {
		e = 0
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if gY != 0 {
		goto bw
	}
	D = 0
	hl = m.G0
	at = hl - 16
	m.G0 = at
	if l0 == D {
		E = D
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bf == 0 {
		E = D
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X <= 0 {
		bi = D
		goto K
	}
	dg = 1
	au = X - dg
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X == dg {
		goto bx
	}
	bh = 2
	hn = *(*int32)(unsafe.Add(a, uint32(bg+X<<(uint(bh)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hn
	dj = X - bh
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dj
	dk = au << (uint(bh) % 32)
	dl = bg + dk
	r = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != 1 {
		goto by
	}
	dn = 0
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dn
	do = dm + dj<<2
	k = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	if r != 0 {
		goto bA
	}
	dq = dp
bB:
	if dq != 0 {
		goto bC
	}
	if k != 0 {
		goto bD
	}
	dr = r
bE:
	bi = dr
K:
	m.StepsLeft = b - 1
	Fn5526(m, bf, bi)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, at)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	E = D
g:
	m.G0 = at + 16
	du = E
bF:
	m.StepsLeft = b - 1
	hH = Fn5585(m, l0, du)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, hH)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	c = gQ + gV
	goto b
as:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	a7 = Fn5608(m, l0, gv+gw*40)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gy != 0 {
		e = 0
		goto c
	}
	m.StepsLeft = b - 1
	Fn5558(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cU == 0 {
		goto bG
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if gA == 1 {
		goto bH
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ap <= 0 {
		goto bI
	}
	cV = 1
	cW = ap - cV
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != cV {
		goto bJ
	}
	cY = 0
bK:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cY
	cZ = cX + cW<<2
	gC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	aq = gC
bL:
	gD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	gF = Fn5608(m, l0, gD+gE*40)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	c0 = gF + a7
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gH != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn5558(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a8 != 0 {
		goto bN
	}
bO:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, gM, aq)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	c = c0
	goto b
ar:
	gb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	a5 = Fn5608(m, l0, gb+gc*40)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ge != 0 {
		e = 0
		goto c
	}
	m.StepsLeft = b - 1
	Fn5558(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cN == 0 {
		goto bP
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if gg == 0 {
		goto bQ
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if an <= 0 {
		goto bR
	}
	cO = 1
	cP = an - cO
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != cO {
		goto bS
	}
	cR = 0
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cR
	cS = cQ + cP<<2
	gi = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	ao = gi
bU:
	gj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	gl = Fn5608(m, l0, gj+gk*40)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cT = gl + a5
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gn != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn5558(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a6 != 0 {
		goto bW
	}
bX:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, gt, ao)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	c = cT
	goto b
bP:
	c = a5
	goto b
bQ:
	c = a5
	goto b
bR:
	ao = 0
	goto bU
bS:
	gh = *(*int32)(unsafe.Add(a, uint32(cQ+an<<2-8)))
	cR = gh
	goto bT
bV:
	m.StepsLeft = b - 1
	Fn5523(m, ao)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	c = cT
	goto b
bW:
	gr = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = gr & gs
	goto bX
bG:
	c = a7
	goto b
bH:
	c = a7
	goto b
bI:
	aq = 0
	goto bL
bJ:
	gB = *(*int32)(unsafe.Add(a, uint32(cX+ap<<2-8)))
	cY = gB
	goto bK
bM:
	m.StepsLeft = b - 1
	Fn5523(m, aq)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	c = c0
	goto b
bN:
	gK = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = gK | gL
	goto bO
bv:
	e = 0
	goto c
bw:
	U = 0
	gZ = m.G0
	ar = gZ - 16
	m.G0 = ar
	if l0 == U {
		C = U
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c1 == 0 {
		C = U
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if V <= 0 {
		bb = U
		goto L
	}
	c2 = 1
	as = V - c2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V == c2 {
		goto bY
	}
	ba = 2
	g1 = *(*int32)(unsafe.Add(a, uint32(a9+V<<(uint(ba)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g1
	c5 = V - ba
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c5
	c6 = as << (uint(ba) % 32)
	c7 = a9 + c6
	q = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as != 1 {
		goto bZ
	}
	c9 = 0
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = c8 + c5<<2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	db = 0
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if q != 0 {
		goto b1
	}
	dc = db
b2:
	if dc != 0 {
		goto b3
	}
	if j != 0 {
		goto b4
	}
	dd = q
b5:
	bb = dd
L:
	m.StepsLeft = b - 1
	Fn5526(m, c1, bb)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, ar)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	C = U
h:
	m.G0 = ar + 16
	du = C
	goto bF
b3:
	if j == q {
		goto b6
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	switch bd - 1 {
	case 0, 8:
		goto b7
	default:
	}
	switch bc - 1 {
	case 0, 8:
		t = q
		u = j
		be = bd
		goto p
	default:
	}
	m.StepsLeft = b - 1
	hj = Fn5550(m, l0, j, q)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	C = hj
	goto h
bY:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c3
	c4 = a9 + as<<2
	g0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3
	bb = g0
	goto L
bZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(c8+c6-8)))
	c9 = g2
	goto b0
b1:
	dc = j
	goto b2
b4:
	dd = j
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5523(m, j)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	C = 1
	goto h
p:
	switch be - 1 {
	case 0, 8:
		goto b8
	case 1:
		goto b9
	case 2:
		goto ca
	case 3:
		goto cb
	default:
		W = 0
	}
k:
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, hf, u)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, hh, t)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	C = W
	goto h
b7:
	switch bc - 1 {
	case 0, 8:
		t = q
		u = j
		be = bd
		goto p
	default:
	}
	t = j
	u = q
	be = bc
	goto p
cb:
	hc = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	hd = Fn5549(m, l0, u, hc, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	W = hd
	goto k
ca:
	my = *(*float64)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	ha = Fn5548(m, l0, u, my, 0)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	W = ha
	goto k
b9:
	de = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if de != 0 {
		goto cc
	}
	df = 0
cd:
	g9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = base.B2i32(df == g9)
	goto k
b8:
	m.StepsLeft = b - 1
	g6 = Fn5547(m, l0, u, t, 0)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	W = g6
	goto k
cc:
	g8 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = base.B2i32(g8 != 0)
	goto cd
bC:
	if k == r {
		goto ce
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	switch bk - 1 {
	case 0, 8:
		goto cf
	default:
	}
	switch bj - 1 {
	case 0, 8:
		v = r
		w = k
		bl = bk
		goto q
	default:
	}
	m.StepsLeft = b - 1
	hF = Fn5550(m, l0, k, r)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	E = base.B2i32(hF == 0)
	goto g
bx:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = bg + au<<2
	hm = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dh
	bi = hm
	goto K
by:
	ho = *(*int32)(unsafe.Add(a, uint32(dm+dk-8)))
	dn = ho
	goto bz
bA:
	dq = k
	goto bB
bD:
	dr = k
	goto bE
ce:
	m.StepsLeft = b - 1
	Fn5526(m, bf, k)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	E = D
	goto g
q:
	switch bl - 1 {
	case 0, 8:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	default:
		Y = 0
	}
l:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, hB, w)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, hD, v)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	E = Y
	goto g
cf:
	switch bj - 1 {
	case 0, 8:
		v = r
		w = k
		bl = bk
		goto q
	default:
	}
	v = k
	w = r
	bl = bj
	goto q
cj:
	hy = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.StepsLeft = b - 1
	hz = Fn5549(m, l0, w, hy, 1)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	Y = hz
	goto l
ci:
	mz = *(*float64)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	hw = Fn5548(m, l0, w, mz, 1)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	Y = hw
	goto l
ch:
	ds = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ds != 0 {
		goto ck
	}
	dt = 0
cl:
	hv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Y = base.B2i32(dt != hv)
	goto l
cg:
	m.StepsLeft = b - 1
	hs = Fn5547(m, l0, w, v, 1)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	Y = hs
	goto l
ck:
	hu = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = base.B2i32(hu != 0)
	goto cl
bu:
	e = 0
	goto c
bo:
	e = 0
	goto c
bp:
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	h6 = Fn5608(m, l0, h5+dw*40)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h8 == 0 {
		x = h6 + dv
		goto bq
	}
	e = 0
	goto c
bt:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dC == 0 {
		goto M
	}
	ir = *(*int32)(unsafe.Add(a, uint32(dC)))
	if ir == 3 {
		c = x
		goto b
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dD == 0 {
		goto M
	}
	it = *(*int32)(unsafe.Add(a, uint32(dD)))
	if it == 3 {
		c = x
		goto b
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, d+32)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	e = 0
	goto c
bs:
	il = m.G0
	aw = il - 16
	m.G0 = aw
	if l0 == 0 {
		goto r
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if im == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bq == 0 {
		goto N
	}
	in = *(*int32)(unsafe.Add(a, uint32(bq)))
	if in == 3 {
		bs = bq
		goto O
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if br == 0 {
		goto N
	}
	ip = *(*int32)(unsafe.Add(a, uint32(br)))
	if ip == 3 {
		bs = br
		goto O
	}
N:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, aw)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
r:
	m.G0 = aw + 16
	c = x
	goto b
br:
	ia = m.G0
	F = ia - 32
	m.G0 = F
	if l0 == 0 {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av <= 0 {
		goto P
	}
	dx = 1
	dy = av - dx
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != dx {
		goto cm
	}
	dA = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dA
	dB = dz + dy<<2
	bm = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	if bm != 0 {
		goto co
	}
P:
	*(*int32)(unsafe.Add(a, uint32(F))) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, F)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
Q:
	m.G0 = F + 32
	c = x
	goto b
co:
	m.StepsLeft = b - 1
	mA = Fn5527(m, l0, bm)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, ie, bm)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto R
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ih == 3 {
		bp = bn
		goto S
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bo == 0 {
		goto R
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ij == 3 {
		bp = bo
		goto S
	}
R:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, F+16)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto Q
cm:
	ib = *(*int32)(unsafe.Add(a, uint32(dz+av<<2-8)))
	dA = ib
	goto cn
S:
	mB = *(*float64)(unsafe.Add(a, uint32(bp)+16))
	*(*float64)(unsafe.Add(a, uint32(bp)+16)) = base.F64_add(mA, mB)
	goto Q
O:
	mC = *(*float64)(unsafe.Add(a, uint32(bs)+16))
	*(*float64)(unsafe.Add(a, uint32(bs)+16)) = base.F64_neg(mC)
	goto r
bk:
	e = 0
	goto c
bn:
	i0 = m.G0
	I = i0 - 32
	m.G0 = I
	if l0 == 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aA <= 0 {
		goto T
	}
	dO = 1
	dP = aA - dO
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aA != dO {
		goto cp
	}
	dR = 0
cq:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dR
	dS = dQ + dP<<2
	bB = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	if bB != 0 {
		goto cr
	}
T:
	*(*int32)(unsafe.Add(a, uint32(I))) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, I)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
U:
	m.G0 = I + 32
	c = ax
	goto b
bm:
	iQ = m.G0
	H = iQ - 32
	m.G0 = H
	if l0 == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if az <= 0 {
		goto V
	}
	dJ = 1
	dK = az - dJ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if az != dJ {
		goto cs
	}
	dM = 0
ct:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dM
	dN = dL + dK<<2
	bx = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	if bx != 0 {
		goto cu
	}
V:
	*(*int32)(unsafe.Add(a, uint32(H))) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, H)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
W:
	m.G0 = H + 32
	c = ax
	goto b
bl:
	iG = m.G0
	G = iG - 32
	m.G0 = G
	if l0 == 0 {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ay <= 0 {
		goto X
	}
	dE = 1
	dF = ay - dE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay != dE {
		goto cv
	}
	dH = 0
cw:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dH
	dI = dG + dF<<2
	bt = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	if bt != 0 {
		goto cx
	}
X:
	*(*int32)(unsafe.Add(a, uint32(G))) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, G)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
Y:
	m.G0 = G + 32
	c = ax
	goto b
cx:
	m.StepsLeft = b - 1
	mD = Fn5527(m, l0, bt)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, iK, bt)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bu == 0 {
		goto Z
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if iM == 3 {
		bw = bu
		goto aa
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto Z
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if iO == 3 {
		bw = bv
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, G+16)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto Y
cv:
	iH = *(*int32)(unsafe.Add(a, uint32(dG+ay<<2-8)))
	dH = iH
	goto cw
aa:
	mE = *(*float64)(unsafe.Add(a, uint32(bw)+16))
	*(*float64)(unsafe.Add(a, uint32(bw)+16)) = base.F64_mul(mD, mE)
	goto Y
cu:
	m.StepsLeft = b - 1
	mF = Fn5527(m, l0, bx)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, iU, bx)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if by == 0 {
		goto ab
	}
	iW = *(*int32)(unsafe.Add(a, uint32(by)))
	if iW == 3 {
		bA = by
		goto ac
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bz == 0 {
		goto ab
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if iY == 3 {
		bA = bz
		goto ac
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, H+16)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto W
cs:
	iR = *(*int32)(unsafe.Add(a, uint32(dL+az<<2-8)))
	dM = iR
	goto ct
ac:
	mG = *(*float64)(unsafe.Add(a, uint32(bA)+16))
	*(*float64)(unsafe.Add(a, uint32(bA)+16)) = base.F64_div(mG, mF)
	goto W
cr:
	m.StepsLeft = b - 1
	ak = Fn5527(m, l0, bB)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, i4, bB)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bC == 0 {
		goto ad
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if i6 == 3 {
		bE = bC
		goto ae
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bD == 0 {
		goto ad
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if i8 == 3 {
		bE = bD
		goto ae
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, I+16)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto U
cp:
	i1 = *(*int32)(unsafe.Add(a, uint32(dQ+aA<<2-8)))
	dR = i1
	goto cq
ae:
	if base.F64_eq(ak, float64(0)) != 0 {
		goto cy
	}
	S = *(*float64)(unsafe.Add(a, uint32(bE)+16))
	am = base.I64_reinterpret_f64(ak)
	cB = am << 1
	if base.B2i32(cB == 0)|base.F64_ne(ak, ak) == 0 {
		goto cz
	}
cA:
	fT = base.F64_mul(S, ak)
	al = base.F64_div(fT, fT)
m:
	fV = al
cB:
	*(*float64)(unsafe.Add(a, uint32(bE)+16)) = fV
	goto U
cy:
	mH = *(*float64)(unsafe.Add(a, _consts[112]))
	fV = mH
	goto cB
cC:
	fW = T << 1
	if uint64(fW) <= uint64(cB) {
		goto cD
	}
	dU = base.I32_wrap_i64(int64(uint64(am)>>52)) & 2047
	if bF == 0 {
		goto cE
	}
	aB = bF
	cC = T&4503599627370495 | 4503599627370496
cF:
	if dU == 0 {
		goto cG
	}
	aC = dU
	cD = am&4503599627370495 | 4503599627370496
cH:
	if aC < aB {
		goto cI
	}
	cG = cC
	bI = aB
cJ:
	cH = cG - cD
	if cH < 0 {
		a3 = cG
		goto af
	}
	if cH != 0 {
		a3 = cH
		goto af
	}
	al = base.F64_mul(S, float64(0))
	goto m
cz:
	T = base.I64_reinterpret_f64(S)
	dT = 2047
	bF = base.I32_wrap_i64(int64(uint64(T)>>52)) & dT
	if bF != dT {
		goto cC
	}
	goto cA
cD:
	if fW == cB {
		goto cK
	}
	fU = S
cL:
	al = fU
	goto m
cK:
	fU = base.F64_mul(S, float64(0))
	goto cL
cE:
	dV = 0
	fX = T << 12
	if 0 <= fX {
		goto cM
	}
	bG = dV
cN:
	aB = bG
	cC = T << (uint(base.I64_extend_i32_u(1-bG)) % 64)
	goto cF
cM:
	fY = fX
	dW = dV
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = dW - 1
	fZ = fY << 1
	if 0 <= fZ {
		fY = fZ
		dW = dX
		goto cO
	}
	bG = dX
	goto cN
cG:
	dY = 0
	f0 = am << 12
	if 0 <= f0 {
		goto cP
	}
	bH = dY
cQ:
	aC = bH
	cD = am << (uint(base.I64_extend_i32_u(1-bH)) % 64)
	goto cH
cP:
	f1 = f0
	dZ = dY
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = dZ - 1
	f2 = f1 << 1
	if 0 <= f2 {
		f1 = f2
		dZ = d0
		goto cR
	}
	bH = d0
	goto cQ
cI:
	cE = cC
	d1 = aB
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = cE - cD
	if cF < 0 {
		f3 = cE
		goto ag
	}
	if cF != 0 {
		f3 = cF
		goto ag
	}
	al = base.F64_mul(S, float64(0))
	goto m
cT:
	cG = f4
	bI = aC
	goto cJ
ag:
	f4 = f3 << 1
	d2 = d1 - 1
	if aC < d2 {
		cE = f4
		d1 = d2
		goto cS
	}
	goto cT
af:
	if uint64(a3) <= 4503599627370495 {
		goto cU
	}
	cJ = a3
	aD = bI
cV:
	if 0 < aD {
		goto cW
	}
	f6 = int64(uint64(cJ) >> (uint(base.I64_extend_i32_u(1-aD)) % 64))
cX:
	al = base.F64_reinterpret_i64(T&int64(-9223372036854775807-1) | f6)
	goto m
cU:
	cI = a3
	d3 = bI
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = d3 - 1
	f5 = cI << 1
	if uint64(cI) < 2251799813685248 {
		cI = f5
		d3 = d4
		goto cY
	}
	cJ = f5
	aD = d4
	goto cV
cW:
	f6 = cJ - 4503599627370496 | base.I64_extend_i32_u(aD)<<52
	goto cX
be:
	e = 0
	goto c
bj:
	ed = jc + jh
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+204))
	if jv == 0 {
		goto s
	}
	ee = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ee != 0 {
		goto cZ
	}
c0:
	ef = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ef == 0 {
		goto s
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.StepsLeft = b - 1
	jA = Fn5592(m, l0, jz)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if 0 <= jA {
		goto s
	}
c1:
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, jC, o)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, jE, n)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	c = ed
	goto b
bf:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d7
	d8 = aG + aF<<2
	jk = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d7
	aa = aE
	ab = jk
	goto j
bg:
	jm = *(*int32)(unsafe.Add(a, uint32(bK-8)))
	ea = jm
	goto bh
bi:
	aa = 0
	ab = n
	goto j
s:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bL == 0 {
		goto t
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if jG == 0 {
		goto t
	}
	jH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	eg = Fn5534(m, jH, bL)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = eg
	if eg != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
t:
	m.StepsLeft = b - 1
	Fn5525(m, l0, o)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, jL, n)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	c = ed
	goto b
cZ:
	jw = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.StepsLeft = b - 1
	jx = Fn5592(m, l0, jw)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if jx < 0 {
		goto c1
	}
	goto c0
bd:
	cA = 0
	goto y
bb:
	c = 0
	goto b
bc:
	e = 0
	goto c
aX:
	bN = 0
	goto aY
aZ:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aH = 0
	if i == aH {
		aK = aH
		goto u
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if ek != 0 {
		goto c2
	}
	if J == 0 {
		aK = aH
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ad == 0 {
		aK = aH
		goto u
	}
	ae = 0
	j8 = m.G0
	aI = j8 - 16
	m.G0 = aI
	if base.B2i32(ad == ae)|base.B2i32(J == ae) != 0 {
		aJ = ae
		goto v
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if j9 == 0 {
		aJ = ae
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	em = base.I32_rotl(el, int32(15))
	en = el ^ 15104
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eo != 0 {
		goto c3
	}
	eu = em
	ev = en
c4:
	ew = ev * 9
	bQ = 0
	ex = ew * 9
	ey = 5
	bR = base.I32_rotl(base.I32_rotl(eu+ew, int32(7))*5+ex, int32(7)) * ey
	bS = bR ^ ex + base.I32_rotl(bR, int32(14))
	bT = bS ^ bR + base.I32_rotl(bS, int32(26))
	ez = bT ^ bS + base.I32_rotl(bT, ey)
	m.StepsLeft = b - 1
	ka = Fn5107(m, ad, J, ae, bQ, ez^bT+base.I32_rotl(ez, int32(24)), aI+12)
	a = m.M
	b = m.StepsLeft
	kb = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if kb == bQ {
		aJ = bQ
		goto v
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ka)+16))
	aJ = kc
v:
	m.G0 = aI + 16
	m.StepsLeft = b - 1
	kd = Fn5540(m, aJ)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	aK = kd
u:
	bU = aK
c5:
	if bU == 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, bU)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	c = bN
	goto b
c2:
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+96))
	m.StepsLeft = b - 1
	j6 = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, j5, J, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	bU = j6
	goto c5
c3:
	ep = eo
	eq = em
	er = en
	bO = J + 1
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = (er + ep&255) * 9
	es = base.I32_rotl(bP+eq, int32(7)) * 5
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if et != 0 {
		ep = et
		eq = es
		er = bP
		bO = bO + 1
		goto c7
	}
	eu = es
	ev = bP
	goto c4
c6:
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = kf
	m.StepsLeft = b - 1
	Fn5521(m, l0, 5, 8735788, d - -64)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	e = 0
	goto c
c8:
	kq = *(*int32)(unsafe.Add(a, uint32(i)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(kq+aM)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+8))
	y = ks
	goto a3
a1:
	kl = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	m.StepsLeft = b - 1
	km = Fn5025(m, kl, ac)
	a = m.M
	b = m.StepsLeft
	if km != 0 {
		goto c8
	}
	kn = *(*int32)(unsafe.Add(a, uint32(i)+60))
	bV = kn
	goto a2
a4:
	kt = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = kt
	m.StepsLeft = b - 1
	Fn5521(m, l0, 19, 8735533, d+80)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	e = 0
	goto c
a5:
	kv = *(*int32)(unsafe.Add(a, uint32(aN)+96))
	m.StepsLeft = b - 1
	eH = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, kv, K, y)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if eH != 0 {
		b8 = eH
		goto I
	}
	goto a6
a7:
	eO = eN
	eP = eL
	eQ = eM
	bX = K + 1
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = (eQ + eO&255) * 9
	eR = base.I32_rotl(bY+eP, int32(7)) * 5
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if eS != 0 {
		eO = eS
		eP = eR
		eQ = bY
		bX = bX + 1
		goto c9
	}
	eT = eR
	eU = bY
	goto a8
ba:
	mL = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = base.I64_rotl(mL, int64(32))
	m.StepsLeft = b - 1
	Fn5521(m, l0, 5, 8732229, d+96)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	e = 0
	goto c
ah:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e8 != 0 {
		goto da
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag == 0 {
		goto db
	}
	aU = 0
	if base.B2i32(s == aU)|base.B2i32(ag == aU) != 0 {
		ce = aU
		goto ai
	}
	m.StepsLeft = b - 1
	kT = Fn5025(m, ag, 8509289)
	a = m.M
	b = m.StepsLeft
	if kT != 0 {
		ce = 8568525
		goto ai
	}
	kU = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if kU == 0 {
		goto aj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if fb <= 0 {
		goto aj
	}
	aV = 0
	fc = fb
	fd = aU
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = *(*int32)(unsafe.Add(a, uint32(s)+56))
	fe = *(*int32)(unsafe.Add(a, uint32(kV+aV)))
	if fe != 0 {
		goto dd
	}
	cd = fc
de:
	ff = fd + 1
	if ff < cd {
		aV = aV + 4
		fc = cd
		fd = ff
		goto dc
	}
aj:
	kZ = *(*int32)(unsafe.Add(a, uint32(s)+88))
	m.StepsLeft = b - 1
	k0 = Fn5112(m, kZ, ag)
	a = m.M
	b = m.StepsLeft
	ce = k0
ai:
	aW = ce
df:
	if aW == 0 {
		goto dg
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	fg = Fn5538(m, k6, k7, aW)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if fg != 0 {
		cf = fg
		cg = aW
		goto ak
	}
	mM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = base.I64_rotl(mM, int64(32))
	m.StepsLeft = b - 1
	Fn5521(m, l0, 9, 8732199, d+192)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	e = 0
	goto c
dh:
	e6 = aT
	cc = kK + cb<<2 - 4
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if kM != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, d+128)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	e = 0
	goto c
aU:
	ca = 0
	cb = b9
	goto aV
aW:
	if aT <= 0 {
		goto ah
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	goto dh
dj:
	e7 = e6 - 1
	if e7 != 0 {
		e6 = e7
		cc = cc - 4
		goto di
	}
	goto ah
al:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mN = *(*int64)(unsafe.Add(a, uint32(ch)+104))
	*(*int32)(unsafe.Add(a, uint32(ch)+108)) = fj
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(ch)+104)) = lb
	m.StepsLeft = b - 1
	m.T0[fi].(func(*base.Module, int32, int32))(m, l0, fh)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(ld)+104)) = mN
	le = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if le != 0 {
		c = ca
		goto b
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if lf == b9+1 {
		c = ca
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, d+160)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	e = 0
	goto c
da:
	kO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fh = aT
	fi = e8
	fj = kO
	goto al
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cg
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cf
	la = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fh = la
	fi = cf
	fj = cg
	goto al
db:
	e9 = 0
	kP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	fa = Fn5538(m, s, kP, e9)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if fa != 0 {
		cf = fa
		cg = e9
		goto ak
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = kR
	m.StepsLeft = b - 1
	Fn5521(m, l0, 9, 8735712, d+144)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	e = 0
	goto c
dk:
	k1 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1+aV)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+8))
	aW = k3
	goto df
dd:
	kW = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	m.StepsLeft = b - 1
	kX = Fn5025(m, kW, ag)
	a = m.M
	b = m.StepsLeft
	if kX != 0 {
		goto dk
	}
	kY = *(*int32)(unsafe.Add(a, uint32(s)+60))
	cd = kY
	goto de
dg:
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = k4
	m.StepsLeft = b - 1
	Fn5521(m, l0, 19, 8735533, d+176)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	e = 0
	goto c
aT:
	cz = 0
	goto A
n:
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lS != 0 {
		goto dl
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fA == -1 {
		c = aj
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fB == 0 {
		c = aj
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(fB)))
	if lT != 1 {
		goto dm
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a1 <= 0 {
		goto dn
	}
	fC = 1
	fD = a1 - fC
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1 != fC {
		goto do
	}
	fF = 0
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fF
	fG = fE + fD<<2
	lW = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	cr = lW
dq:
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs != 0 {
		goto dr
	}
ds:
	m.StepsLeft = b - 1
	Fn5525(m, l0, cr)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	c = aj
	goto b
e:
	lP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	lQ = Fn5608(m, l0, lP+p*40)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	aj = lQ
	goto n
f:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(cm+fm)))
	if lC != 17 {
		p = l
		goto e
	}
	fv = cm + ci*40
	lD = *(*int32)(unsafe.Add(a, uint32(fv)))
	if lD != 17 {
		p = l
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if fw == -1 {
		p = l
		goto e
	}
	aX = cm + fw*40
	lE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if lE != 13 {
		p = l
		goto e
	}
	lF = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if lF != 0 {
		p = l
		goto e
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if lG != 0 {
		p = l
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	if aY == 0 {
		p = l
		goto e
	}
	fx = 8408328
	if aY == fx {
		goto dt
	}
	if aY == 0 {
		goto du
	}
	cn = aY
	co = fx
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if fy != lH {
		goto dw
	}
	fz = 1
	if fy != 0 {
		cn = cn + fz
		co = co + fz
		goto dv
	}
	aZ = 1
w:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aZ != 0 {
		goto dx
	}
	if cp == -1 {
		aj = 0
		goto n
	}
	p = cp
	goto e
aP:
	lv = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[lv].(func(*base.Module, int32))(m, fs)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto aQ
aR:
	lx = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[lx].(func(*base.Module, int32))(m, ft)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto aS
dt:
	aZ = 1
	goto w
du:
	aZ = 0
	goto w
dw:
	aZ = 0
	goto w
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	A = Fn5624(m, l0, lI+cp*40, d+236)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lK != 0 {
		g = 1
		h = A
		goto d
	}
	P = 2
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cq == 0 {
		g = P
		h = A
		goto d
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if lL != 1 {
		g = P
		h = A
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if a0 == 0 {
		g = P
		h = A
		goto d
	}
	lM = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if lM == 0 {
		g = P
		h = A
		goto d
	}
	lN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if lN < 2 {
		g = P
		h = A
		goto d
	}
	m.StepsLeft = b - 1
	Fn5625(m, a0)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	g = P
	h = A
	goto d
dl:
	e = 0
	goto c
dm:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, d+208)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	e = 0
	goto c
dn:
	cr = 0
	goto dq
do:
	lV = *(*int32)(unsafe.Add(a, uint32(fE+a1<<2-8)))
	fF = lV
	goto dp
dr:
	fH = 1
	lX = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.StepsLeft = b - 1
	Fn5626(m, l0, cs, fA, fH, lX, fH)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	goto ds
aN:
	R = 0
	goto B
aM:
	m.StepsLeft = b - 1
	mJ = Fn5527(m, l0, ct)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, mb, ct)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cu == 0 {
		goto am
	}
	md = *(*int32)(unsafe.Add(a, uint32(cu)))
	if md == 3 {
		cw = cu
		goto an
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cv == 0 {
		goto am
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cv)))
	if mf == 3 {
		cw = cv
		goto an
	}
am:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, Q+16)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto D
aK:
	l8 = *(*int32)(unsafe.Add(a, uint32(fL+a2<<2-8)))
	fM = l8
	goto aL
an:
	mK = *(*float64)(unsafe.Add(a, uint32(cw)+16))
	*(*float64)(unsafe.Add(a, uint32(cw)+16)) = base.F64_sub(mK, mJ)
	goto D
aH:
	mo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	mp = Fn5608(m, l0, mo+fQ*40)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if mr != 0 {
		goto x
	}
	fR = mp + cA
	goto aI
}
func Fn5622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, gG, X, c6, gH, gI, k, u, p, az, aY, bx, aZ, c7, c8, c9 int32
	var gJ, da, db, gK, R, dc, by, bz, dd, gL, de, a0, gM, df, dg, dh int32
	var a1, di, gN, dj, bA, bB, bC, dk, gO, dl, aA, gP, bD, dm, aB, ag int32
	var dn, do, dp, dq, dr, ds, dt, bE, du, bF, dv, dw, bG, dx, dy, dz int32
	var dA, bH, bI, bJ, bK, dB, dC, bL, dD, dE, dF, Y, bM, dG, gQ, dH int32
	var gR, gS, gT, gU, gV, dI, bN, bO, dJ, gW, ap, gX, gY, gZ, bP, g0 int32
	var g1, v, Z, W, bQ, dK, dL, g2, w, x, G, r, a2, g3, g4, dM int32
	var dN, L, g5, bR, N, g6, dO, dP, g7, bS, g8, bT, dQ, dR, j, i int32
	var y, O, aC, H, g9, dS, dT, a3, q, bU, bV, ha, hb, hc, hd, a4 int32
	var he, d, dU, bW, dV, e, I, f, a5, bX, dW, hf, c, hg, o, S int32
	var aa, hh, hi, bY, bZ, hj, hk, dX, aD, hl, dY, dZ, b0, hm, b1, d0 int32
	var hn, ho, d1, d2, a6, a7, a8, s, a9, ah, ba, bb, hp, d3, aE, hq int32
	var d4, d5, b2, hr, b3, d6, hs, aF, ai, aq, b4, d7, d8, bc, ht, d9 int32
	var ea, b5, eb, b6, P, hu, hv, b7, b8, hw, hx, z, A, hy, hz, bd int32
	var ec, be, ed, ee, ef, J, eg, eh, bf, ei, ej, ek, el, aj, em, en int32
	var eo, ep, eq, er, es, et, eu, b9, ev, ew, hA, hB, hC, hD, hE, hF int32
	var hG, ex, ey, ca, ar, ez, eA, eB, eC, eD, eE, eF, eG, eH, cb, eI int32
	var eJ, hH, hI, hJ, hK, hL, hM, hN, eK, eL, cc, ab, ac, cd, ce, eM int32
	var hO, hP, hQ, hR, cf, cg, hS, hT, eN, ch, ak, T, n, U, ad, hU int32
	var hV, ci, cj, hW, hX, eO, aG, hY, eP, eQ, ck, hZ, cl, eR, h0, h1 int32
	var eS, eT, bg, bh, bi, t, bj, al, bk, bl, h2, eU, aH, h3, eV, eW int32
	var cm, h4, cn, eX, h5, aI, am, as, co, eY, eZ, bm, h6, e0, e1, cp int32
	var e2, cq, Q, h7, h8, cr, cs, h9, ia, B, C, ib, ic, bn, e3, bo int32
	var e4, e5, e6, K, e7, e8, bp, e9, fa, fb, fc, an, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, ct, fm, fn, id, ie, ig, ih, ii, ij, ik, fo int32
	var fp, cu, at, fq, fr, fs, ft, fu, fv, fw, fx, fy, cv, fz, fA, il int32
	var im, in, io, ip, iq, ir, fB, fC, cw, ae, af, cx, cy, fD, is, it int32
	var iu, iv, cz, cA, iw, ix, fE, cB, ao, V, aJ, fF, iy, iz, iA, fG int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, fH, fI, iK, iL, iM, iN, iO int32
	var fJ, iP, iQ, iR, iS, iT, iU, iV, fK, iW, iX, iY, iZ, i0, fL, i1 int32
	var i2, i3, i4, i5, i6, cC, cD, cE, fM, i7, fN, aK, fO, i8, i9, ja int32
	var jb, jc, cF, fP, jd, je, jf, jg, jh, fQ, cG, cH, cI, fR, ji, fS int32
	var aL, fT, jj, jk, jl, jm, jn, fU, jo, jp, jq, jr, js, jt, ju, fV int32
	var jv, jw, jx, jy, jz, fW, cJ, cK, cL, fX, jA, fY, aM, fZ, jB, jC int32
	var jD, jE, jF, cM, cN, cO, cP, f0, jG, f1, aN, bq, jH, f2, jI, jJ int32
	var br, f3, cQ, cR, f4, jK, f5, aO, f6, jL, jM, jN, cS, cT, cU, f7 int32
	var jO, f8, aP, cV, f9, jP, jQ, jR, jS, jT, cW, cX, cY, ga, jU, gb int32
	var aQ, gc, jV, jW, jX, jY, jZ, j0, j1, j2, cZ, c0, c1, gd, j3, ge int32
	var aR, gf, j4, j5, j6, j7, j8, j9, ka, kb, kc, g, h, gg, kd, ke int32
	var gh, kf, kg, kh, ki, gi, kj, kk, bs, bt, kl, gj, c2, gk, km, kn int32
	var ko, gl, kp, kq, gm, c3, c4, aS, aT, aU, kr, l, D, E, ks, gn int32
	var gp, gq, kt, ku, kv, bu, kw, kx, au, gr, gs, gt, gu, c5, gv, aV int32
	var ky, av, kz, gw, kA, gx, kB, kC, gy, kD, kE, kF, kG, kH, aw, gz int32
	var kI, gA, kJ, kK, kL, kM, gB, aW, ax, gC, kN, kO, gD, kP, bv, gE int32
	var kQ, kR, kS, bw, kT, gF, kU, kV, ay int32
	var aX float64
	F = 0
	gG = m.G0
	X = gG - 48
	m.G0 = X
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c6 != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(X))) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, X)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	ay = F
u:
	m.G0 = X + 48
	m.StepsLeft = b
	return ay
at:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < aZ {
		goto au
	}
	R = F
av:
	if p == 0 {
		v = F
		goto N
	}
	if k != 0 {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn5526(m, k, R)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = p
	m.StepsLeft = b - 1
	Fn5521(m, l0, 19, 8735533, X+32)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ay = 0
	goto u
ar:
	gH = *(*int32)(unsafe.Add(a, uint32(c6)))
	if gH == 1 {
		goto at
	}
	goto as
a:
	m.StepsLeft = b
	return 0
au:
	c7 = 1
	c8 = aZ - c7
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != c7 {
		goto ay
	}
	da = 0
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = da
	db = c9 + c8<<2
	gK = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	R = gK
	goto av
ay:
	gJ = *(*int32)(unsafe.Add(a, uint32(c9+aZ<<2-8)))
	da = gJ
	goto az
N:
	Z = 0
	W = 2910
	switch bx - 1 {
	case 0:
		w = l3
		x = Z
		G = 2911
		r = W
		goto e
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	case 11:
		goto aK
	case 12:
		goto aL
	default:
	}
	m.StepsLeft = b - 1
	Fn5526(m, k, R)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	ay = 0
	goto u
aw:
	dc = 8509289
	if p == dc {
		goto aM
	}
	if p == 0 {
		goto aN
	}
	by = p
	bz = dc
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dd != gL {
		goto aP
	}
	de = 1
	if dd != 0 {
		by = by + de
		bz = bz + de
		goto aO
	}
	a0 = 1
O:
	if a0 != 0 {
		v = 8568525
		goto N
	}
	gM = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if gM == 0 {
		goto ab
	}
	df = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if df <= 0 {
		goto ab
	}
	dg = 0
	dh = df
	a1 = dg
	di = dg
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dj = *(*int32)(unsafe.Add(a, uint32(gN+a1)))
	if dj != 0 {
		goto aR
	}
	bD = dh
aS:
	dm = di + 1
	if dm < bD {
		dh = bD
		a1 = a1 + 4
		di = dm
		goto aQ
	}
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+88))
	ag = 0
	if base.B2i32(aB == ag)|base.B2i32(p == ag) != 0 {
		ap = ag
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if dn == 0 {
		ap = ag
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	dp = base.I32_rotl(do, int32(15))
	dq = do ^ 15104
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dr != 0 {
		goto aT
	}
	bG = dq
	dx = dp
aU:
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	dz = bG * 81
	dA = 7
	bH = 5
	bI = base.I32_rotl(dz+base.I32_rotl(dx+bG*9, dA)*bH, dA) * bH
	bJ = bI ^ dz + base.I32_rotl(bI, int32(14))
	bK = bJ ^ bI + base.I32_rotl(bJ, int32(26))
	dB = bK ^ bJ + base.I32_rotl(bK, bH)
	dC = dB ^ bK + base.I32_rotl(dB, int32(24))
	bL = dn - 1
	dD = dC & bL
	dE = dy + dD*20
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF == 0 {
		ap = ag
		goto v
	}
	Y = dE
	bM = 0
	dG = dF
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG != dC|-2147483648 {
		goto P
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if base.B2i32(gQ == 0)|base.B2i32(dH != p) != 0 {
		goto ac
	}
	gR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if gR != 0 {
		goto ac
	}
	gS = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if gS == 0 {
		goto ad
	}
ac:
	m.StepsLeft = b - 1
	gT = Fn10589(m, dH, p)
	a = m.M
	b = m.StepsLeft
	if gT != 0 {
		goto P
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if gU != 0 {
		goto P
	}
	gV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if gV == 0 {
		goto ad
	}
P:
	dI = bM + (dD + 1)
	if dI&bL != 0 {
		goto aW
	}
	bN = dy
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO == 0 {
		ap = ag
		goto v
	}
	dJ = bM + 1
	if uint32(dJ) <= uint32((dI-bO)&bL) {
		Y = bN
		bM = dJ
		dG = bO
		goto aV
	}
	ap = ag
v:
	bP = ap
aY:
	if bP != 0 {
		v = bP
		goto N
	}
	goto ax
aM:
	a0 = 1
	goto O
aN:
	a0 = 0
	goto O
aP:
	a0 = 0
	goto O
aZ:
	gX = *(*int32)(unsafe.Add(a, uint32(k)+56))
	gY = *(*int32)(unsafe.Add(a, uint32(gX+a1)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	bP = gZ
	goto aY
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if bA == p {
		goto a0
	}
	if bA == 0 {
		goto a1
	}
	if p == 0 {
		goto a2
	}
	bB = bA
	bC = p
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dk != gO {
		goto a4
	}
	dl = 1
	if dk != 0 {
		bB = bB + dl
		bC = bC + dl
		goto a3
	}
	aA = 1
A:
	if aA != 0 {
		goto aZ
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+60))
	bD = gP
	goto aS
a0:
	aA = 1
	goto A
a1:
	aA = 0
	goto A
a2:
	aA = 0
	goto A
a4:
	aA = 0
	goto A
aT:
	ds = dr
	dt = dq
	bE = p + 1
	du = dp
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = (dt + ds&255) * 9
	dv = base.I32_rotl(bF+du, int32(7)) * 5
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dw != 0 {
		ds = dw
		dt = bF
		bE = bE + 1
		du = dv
		goto a5
	}
	bG = bF
	dx = dv
	goto aU
a6:
	gW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	ap = gW
	goto v
ad:
	goto a6
aW:
	bN = Y + 20
	goto aX
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a2 != 0 {
		goto a7
	}
a8:
	m.StepsLeft = b - 1
	Fn5525(m, l0, R)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ay = 0
	goto u
aA:
	w = l3
	x = Z
	G = 2925
	r = W
	goto e
aL:
	w = 0
	x = Z
	G = 2924
	r = 2912
	goto e
aK:
	w = l3
	x = Z
	G = 2923
	r = W
	goto e
aJ:
	w = l3
	x = Z
	G = 2922
	r = W
	goto e
aI:
	w = l3
	x = Z
	G = 2921
	r = W
	goto e
aH:
	w = 0
	x = Z
	G = 2920
	r = 2912
	goto e
aG:
	w = 0
	x = l2
	G = 2919
	r = W
	goto e
aF:
	w = 0
	x = l2
	G = 2918
	r = W
	goto e
aE:
	w = 0
	x = l2
	G = 2917
	r = W
	goto e
aD:
	w = 0
	x = l2
	G = 2916
	r = W
	goto e
aC:
	if az != 0 {
		goto a9
	}
	bQ = 2915
ba:
	if aY != 3 {
		goto bb
	}
	dK = bQ
bc:
	if aY == 5 {
		goto bd
	}
	dL = dK
be:
	w = 0
	x = l2
	G = dL
	r = 2912
	goto e
aB:
	w = 0
	x = Z
	G = 2913
	r = 2912
	goto e
a9:
	bQ = 2914
	goto ba
bb:
	dK = 2914
	goto bc
bd:
	dL = bQ
	goto be
bf:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dM == -1 {
		goto bg
	}
	L = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g5)+8))
	N = bR + dM*40
	g6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(L) < uint32(g6-15) {
		j = L
		i = F
		y = N
		O = L
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if dO == -1 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	dP = bR + dO*40
	g7 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if g7 != 11 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(dP)+24))
	if bS == 0 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if g8 != 3 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	aX = *(*float64)(unsafe.Add(a, uint32(bS)+16))
	if base.F64_gt(aX, float64(-2.147483648e+09)) == 0 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	if base.F64_lt(aX, float64(2.147483647e+09)) == 0 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	bT = base.I32_trunc_sat_f64_s(aX)
	if base.F64_ne(base.F64_trunc(aX), aX) != 0 {
		j = L
		i = bT
		y = N
		O = 1
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if dQ == -1 {
		goto bh
	}
	j = L
	i = bT
	y = bR + dQ*40
	O = 0
h:
	aC = 0
	H = base.B2i32(y == aC) & base.B2i32(l4 != aC)
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dS = 3
	dT = bx - dS
	a3 = aC
	q = aC
	bU = aC
	bV = F
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ha != 0 {
		l = a3
		D = q
		E = bU
		goto g
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(hb+bV<<2)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = hc
	if a3 == 0 {
		goto bj
	}
	d = a3
bk:
	dU = bV + 1
	bW = 0
	dV = bW
	e = bW
	I = bU
	f = bW
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(a5)+204))
	if bX != 0 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, dV)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	if x == 0 {
		goto Q
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if o == 0 {
		goto Q
	}
	if c == o {
		goto w
	}
	if I&255 != 0 {
		goto Q
	}
	S = 0
	if o == S {
		goto bo
	}
	if c == 0 {
		goto bp
	}
	if o == c {
		goto bq
	}
	aa = 1
	hh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch hh - aa {
	case 0:
		goto br
	case 1:
		goto bs
	case 2, 3, 6, 7:
		goto bt
	default:
		s = o
		a9 = S
		ah = S
		ba = aa
	case 17:
		ak = aa
		goto k
	}
R:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(bb) {
		aF = S
		goto x
	}
	if int32(1)<<(uint(bb)%32)&408 == 0 {
		goto bu
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d3 != 0 {
		goto bv
	}
	d5 = c
bw:
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+20))
	if b2 == 0 {
		aF = c
		goto x
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if hr != 1 {
		aF = c
		goto x
	}
	b3 = b2
	d6 = 2
bx:
	hs = *(*int32)(unsafe.Add(a, uint32(b3)+40))
	if 0 <= hs {
		aF = c
		goto x
	}
	ai = b3
	aq = d6
	b4 = c
ae:
	if ai == s {
		goto by
	}
	if base.B2i32(aq != 3)|base.B2i32(uint32(ah) < 2) != 0 {
		goto af
	}
	ea = s
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	if b5 == 0 {
		goto af
	}
	if b5 != ai {
		ea = b5
		goto bz
	}
q:
	T = 1
i:
	if 0 <= T {
		goto w
	}
Q:
	if w == 0 {
		goto S
	}
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if n == 0 {
		goto S
	}
	if c == n {
		goto w
	}
	if I&255 != 0 {
		goto S
	}
	U = 0
	if c == U {
		goto bA
	}
	if n == 0 {
		goto bB
	}
	if c == n {
		goto bC
	}
	ad = 1
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch hU - ad {
	case 0:
		goto bD
	case 1:
		goto bE
	case 2, 3, 6, 7:
		goto bF
	default:
		t = c
		bj = U
		al = U
		bk = ad
	case 17:
		ao = ad
		goto l
	}
T:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 18 < uint32(bl) {
		aI = U
		goto y
	}
	if int32(1)<<(uint(bl)%32)&408 == 0 {
		goto bG
	}
	eU = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if eU != 0 {
		goto bH
	}
	eW = n
bI:
	cm = *(*int32)(unsafe.Add(a, uint32(eW)+20))
	if cm == 0 {
		aI = n
		goto y
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if h4 != 1 {
		aI = n
		goto y
	}
	cn = cm
	eX = 2
bJ:
	h5 = *(*int32)(unsafe.Add(a, uint32(cn)+40))
	if 0 <= h5 {
		aI = n
		goto y
	}
	am = cn
	as = eX
	co = n
ag:
	if am == t {
		goto bK
	}
	if base.B2i32(as != 3)|base.B2i32(uint32(al) < 2) != 0 {
		goto ah
	}
	e1 = t
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	if cp == 0 {
		goto ah
	}
	if cp != am {
		e1 = cp
		goto bL
	}
r:
	V = 1
j:
	if 0 <= V {
		goto w
	}
S:
	switch aY {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	case 3:
		goto bP
	default:
		g = e
		h = f
	case 5:
		goto bQ
	}
b:
	gg = I + 1
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kd == 0 {
		dV = c
		e = g
		I = gg
		f = h
		goto bl
	}
	l = d
	D = q
	E = gg
g:
	ks = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if ks == 0 {
		goto ai
	}
	gn = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if gn == 0 {
		goto ai
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(gp)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gp)+28)) = gn
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = gq
ai:
	m.StepsLeft = b - 1
	Fn5526(m, k, R)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if D != 0 {
		au = D
		goto U
	}
	if l != 0 {
		goto bR
	}
bS:
	kv = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	bu = m.T0[kv].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if bu != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	au = 0
U:
	gr = 0
	if base.B2i32(l == gr)|base.B2i32(l == au) == gr {
		goto bU
	}
bV:
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if gB == 0 {
		goto V
	}
	aW = *(*int32)(unsafe.Add(a, uint32(gB)+200))
	if aW == 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if ax == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = au
	gC = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gC
	kN = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = kN
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = kO - gC
	bw = ax
W:
	m.StepsLeft = b - 1
	Fn5525(m, l0, bw)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g9
	gF = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if gF == 0 {
		ay = E
		goto u
	}
	kU = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kU].(func(*base.Module, int32))(m, gF)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
	ay = E
	goto u
a7:
	g3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 0 < g3 {
		goto bf
	}
	goto a8
bg:
	dN = 1
	j = dN
	i = F
	y = F
	O = dN
	goto h
bh:
	dR = 0
	j = dR
	i = bT
	y = dR
	O = 1
	goto h
B:
	kr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dU < kr {
		a3 = aS
		q = aT
		bU = aU
		bV = dU
		goto bi
	}
	l = aS
	D = aT
	E = aU
	goto g
c:
	if q == 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	gl = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, d)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if gl == 0 {
		goto bX
	}
	gm = gl
bY:
	c3 = gm
	c4 = d
bZ:
	if l4 == 0 {
		goto b0
	}
	l = c4
	D = c3
	E = I + 1
	goto g
d:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto c
f:
	c2 = I + 1
	if q == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	gk = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, d)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	if gk != 0 {
		l = d
		D = gk
		E = c2
		goto g
	}
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	l = d
	D = 0
	E = c2
	goto g
b2:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	gj = 0
	l = gj
	D = q
	E = gj
	goto g
bj:
	hd = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	a4 = m.T0[hd].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if a4 == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = 0
	d = a4
	goto bk
bM:
	l = d
	D = q
	E = aY
	goto g
b3:
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ke != 0 {
		l = d
		D = q
		E = I
		goto g
	}
	if y == 0 {
		goto aj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)))
	if gh <= 0 {
		aS = d
		aT = q
		aU = I
		goto B
	}
	if O == 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn5631(m, l0, y, d, 1, gh, f)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
b5:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kh == 0 {
		goto aj
	}
	l = d
	D = q
	E = 0
	goto g
bm:
	dW = *(*int32)(unsafe.Add(a, uint32(a5)+208))
	if !(uint32(bX-1) < uint32(dW)) {
		*(*int32)(unsafe.Add(a, uint32(a5)+208)) = dW + 1
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+208)) = bX
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 8596405
	m.StepsLeft = b - 1
	Fn5521(m, l0, 25, 8736387, X+16)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	l = d
	D = q
	E = I
	goto g
w:
	goto b3
bo:
	T = -2
	goto i
bp:
	T = -2
	goto i
bq:
	T = 0
	goto i
m:
	T = -1
	goto i
k:
	T = ak
	goto i
n:
	hy = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if hy == A {
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if hz == A {
		goto m
	}
	bd = 0
	ec = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ec != 0 {
		goto b6
	}
	J = bd
	eg = z
b7:
	eh = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if eh != 0 {
		goto b8
	}
	el = A
	aj = bd
b9:
	if el != eg {
		goto ca
	}
	if aj <= J {
		ca = A
		ar = aj
		goto ak
	}
	em = (aj - J) & 7
	if em == 0 {
		goto cb
	}
	en = aj
	eo = A
	ep = em
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = 1
	er = en - eq
	es = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	et = ep - eq
	if et != 0 {
		en = er
		eo = es
		ep = et
		goto cc
	}
	eu = er
	b9 = es
cd:
	if 4294967288 < uint32(J-aj) {
		ca = b9
		ar = J
		goto ak
	}
	ev = eu
	ew = b9
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+20))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(hG)+20))
	ey = ev - 8
	if J < ey {
		ev = ey
		ew = ex
		goto ce
	}
	ca = ex
	ar = J
ak:
	if J <= ar {
		cc = z
		goto al
	}
	ez = (J - ar) & 7
	if ez == 0 {
		goto cf
	}
	eA = J
	eB = z
	eC = ez
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 1
	eE = eA - eD
	eF = *(*int32)(unsafe.Add(a, uint32(eB)+20))
	eG = eC - eD
	if eG != 0 {
		eA = eE
		eB = eF
		eC = eG
		goto cg
	}
	eH = eE
	cb = eF
ch:
	if 4294967288 < uint32(ar-J) {
		cc = cb
		goto al
	}
	eI = eH
	eJ = cb
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+20))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+20))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+20))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+20))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(hN)+20))
	eL = eI - 8
	if ar < eL {
		eI = eL
		eJ = eK
		goto ci
	}
	cc = eK
al:
	ab = cc
	ac = ca
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if cd == ce {
		goto ck
	}
	if cd == 0 {
		goto cl
	}
	if ce != 0 {
		ab = ce
		ac = cd
		goto cj
	}
	T = -2
	goto i
X:
	z = c
	A = o
	goto n
C:
	s = a6
	a9 = o
	ah = a7
	ba = a8
	goto R
am:
	a6 = d1
	a7 = d2
	a8 = 0
	goto C
bs:
	ho = *(*int32)(unsafe.Add(a, uint32(o)+20))
	d1 = ho
	d2 = 1
	goto am
bt:
	dX = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if dX != 0 {
		goto cm
	}
	dZ = o
cn:
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+20))
	if b0 == 0 {
		goto co
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if hm != 1 {
		goto cp
	}
	b1 = b0
	d0 = 2
cq:
	hn = *(*int32)(unsafe.Add(a, uint32(b1)+40))
	if hn < 0 {
		d1 = b1
		d2 = d0
		goto am
	}
	a6 = o
	a7 = 0
	a8 = aa
	goto C
br:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hi != 1 {
		s = o
		a9 = S
		ah = S
		ba = aa
		goto R
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if 0 <= bY {
		goto X
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bZ {
		goto X
	}
	hj = *(*int32)(unsafe.Add(a, uint32(o)+32))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hj != hk {
		goto X
	}
	if bZ < bY {
		goto q
	}
	if !(bZ <= bY) {
		goto m
	}
	s = o
	a9 = 0
	ah = S
	ba = aa
	goto R
cm:
	aD = dX
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if hl == 1 {
		b1 = aD
		d0 = 3
		goto cq
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if dY != 0 {
		aD = dY
		goto cr
	}
	dZ = aD
	goto cn
co:
	a6 = o
	a7 = S
	a8 = aa
	goto C
cp:
	a6 = o
	a7 = S
	a8 = aa
	goto C
Y:
	hu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if hu != 1 {
		z = P
		A = s
		goto n
	}
	hv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if hv != 1 {
		z = P
		A = s
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if 0 <= b7 {
		z = P
		A = s
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+40))
	if 0 <= b8 {
		z = P
		A = s
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(s)+32))
	hx = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if hw != hx {
		z = P
		A = s
		goto n
	}
	if b8 < b7 {
		goto q
	}
	if b8 <= b7 {
		z = P
		A = s
		goto n
	}
	goto m
x:
	if ba != 0 {
		P = c
		goto Y
	}
	ai = c
	aq = 0
	b4 = aF
	goto ae
bu:
	if bb == 2 {
		hp = *(*int32)(unsafe.Add(a, uint32(c)+20))
		ai = hp
		aq = 1
		b4 = c
		goto ae
	}
	if bb != 18 {
		aF = S
		goto x
	}
	goto q
bv:
	aE = d3
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if hq == 1 {
		b3 = aE
		d6 = 3
		goto bx
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if d4 != 0 {
		aE = d4
		goto cs
	}
	d5 = aE
	goto bw
by:
	if aq == ah {
		goto ct
	}
	if ah < aq {
		goto cu
	}
	d9 = -1
cv:
	T = d9
	goto i
ct:
	d7 = b4
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = -1
	bc = *(*int32)(unsafe.Add(a, uint32(d7)+28))
	if bc == 0 {
		ak = d8
		goto k
	}
	if bc == a9 {
		goto q
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if ht != 1 {
		d7 = bc
		goto cw
	}
	ak = d8
	goto k
cu:
	d9 = 1
	goto cv
af:
	if base.B2i32(ah != 3)|base.B2i32(aq < 2) != 0 {
		P = ai
		goto Y
	}
	eb = ai
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	if b6 == 0 {
		P = ai
		goto Y
	}
	if b6 != s {
		eb = b6
		goto cx
	}
	ak = -1
	goto k
b6:
	be = ec
	ed = bd
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == A {
		ak = 1
		goto k
	}
	ee = ed + 1
	ef = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if ef != 0 {
		be = ef
		ed = ee
		goto cy
	}
	J = ee
	eg = be
	goto b7
b8:
	bf = eh
	ei = bd
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == bf {
		goto m
	}
	ej = ei + 1
	ek = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ek != 0 {
		bf = ek
		ei = ej
		goto cz
	}
	el = bf
	aj = ej
	goto b9
ca:
	T = -2
	goto i
cb:
	eu = aj
	b9 = A
	goto cd
cf:
	eH = J
	cb = z
	goto ch
ck:
	eM = 1
	hO = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if ac == hO {
		ak = eM
		goto k
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if hP == ac {
		goto m
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if hQ != 1 {
		goto s
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if hR != 1 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if 0 <= cf {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if 0 <= cg {
		goto s
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if hS != hT {
		goto s
	}
	if cg < cf {
		goto q
	}
	if cg <= cf {
		goto s
	}
	goto m
cl:
	T = -2
	goto i
s:
	eN = ac
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(eN)+24))
	if ch == 0 {
		goto m
	}
	if ab != ch {
		eN = ch
		goto cA
	}
	ak = eM
	goto k
bA:
	V = -2
	goto j
bB:
	V = -2
	goto j
bC:
	V = 0
	goto j
o:
	V = -1
	goto j
l:
	V = ao
	goto j
p:
	ib = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if ib == C {
		goto r
	}
	ic = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if ic == C {
		goto o
	}
	bn = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if e3 != 0 {
		goto cB
	}
	K = bn
	e7 = B
cC:
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if e8 != 0 {
		goto cD
	}
	fc = C
	an = bn
cE:
	if fc != e7 {
		goto cF
	}
	if an <= K {
		cu = C
		at = an
		goto an
	}
	fd = (an - K) & 7
	if fd == 0 {
		goto cG
	}
	fe = an
	ff = C
	fg = fd
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = 1
	fi = fe - fh
	fj = *(*int32)(unsafe.Add(a, uint32(ff)+20))
	fk = fg - fh
	if fk != 0 {
		fe = fi
		ff = fj
		fg = fk
		goto cH
	}
	fl = fi
	ct = fj
cI:
	if 4294967288 < uint32(K-an) {
		cu = ct
		at = K
		goto an
	}
	fm = fl
	fn = ct
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+20))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+20))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+20))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(ik)+20))
	fp = fm - 8
	if K < fp {
		fm = fp
		fn = fo
		goto cJ
	}
	cu = fo
	at = K
an:
	if K <= at {
		cw = B
		goto ao
	}
	fq = (K - at) & 7
	if fq == 0 {
		goto cK
	}
	fr = K
	fs = B
	ft = fq
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = 1
	fv = fr - fu
	fw = *(*int32)(unsafe.Add(a, uint32(fs)+20))
	fx = ft - fu
	if fx != 0 {
		fr = fv
		fs = fw
		ft = fx
		goto cL
	}
	fy = fv
	cv = fw
cM:
	if 4294967288 < uint32(at-K) {
		cw = cv
		goto ao
	}
	fz = fy
	fA = cv
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	im = *(*int32)(unsafe.Add(a, uint32(il)+20))
	in = *(*int32)(unsafe.Add(a, uint32(im)+20))
	io = *(*int32)(unsafe.Add(a, uint32(in)+20))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+20))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(ir)+20))
	fC = fz - 8
	if at < fC {
		fz = fC
		fA = fB
		goto cN
	}
	cw = fB
ao:
	ae = cw
	af = cu
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(af)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if cx == cy {
		goto cP
	}
	if cx == 0 {
		goto cQ
	}
	if cy != 0 {
		ae = cy
		af = cx
		goto cO
	}
	V = -2
	goto j
Z:
	B = n
	C = c
	goto p
D:
	t = bg
	bj = c
	al = bh
	bk = bi
	goto T
ap:
	bg = eS
	bh = eT
	bi = 0
	goto D
bE:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eS = h1
	eT = 1
	goto ap
bF:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eO != 0 {
		goto cR
	}
	eQ = c
cS:
	ck = *(*int32)(unsafe.Add(a, uint32(eQ)+20))
	if ck == 0 {
		goto cT
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if hZ != 1 {
		goto cU
	}
	cl = ck
	eR = 2
cV:
	h0 = *(*int32)(unsafe.Add(a, uint32(cl)+40))
	if h0 < 0 {
		eS = cl
		eT = eR
		goto ap
	}
	bg = c
	bh = 0
	bi = ad
	goto D
bD:
	hV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if hV != 1 {
		t = c
		bj = U
		al = U
		bk = ad
		goto T
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= ci {
		goto Z
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 <= cj {
		goto Z
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if hW != hX {
		goto Z
	}
	if cj < ci {
		goto r
	}
	if !(cj <= ci) {
		goto o
	}
	t = c
	bj = 0
	al = U
	bk = ad
	goto T
cR:
	aG = eO
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if hY == 1 {
		cl = aG
		eR = 3
		goto cV
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if eP != 0 {
		aG = eP
		goto cW
	}
	eQ = aG
	goto cS
cT:
	bg = c
	bh = U
	bi = ad
	goto D
cU:
	bg = c
	bh = U
	bi = ad
	goto D
aa:
	h7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if h7 != 1 {
		B = Q
		C = t
		goto p
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if h8 != 1 {
		B = Q
		C = t
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if 0 <= cr {
		B = Q
		C = t
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	if 0 <= cs {
		B = Q
		C = t
		goto p
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if h9 != ia {
		B = Q
		C = t
		goto p
	}
	if cs < cr {
		goto r
	}
	if cs <= cr {
		B = Q
		C = t
		goto p
	}
	goto o
y:
	if bk != 0 {
		Q = n
		goto aa
	}
	am = n
	as = 0
	co = aI
	goto ag
bG:
	if bl == 2 {
		h2 = *(*int32)(unsafe.Add(a, uint32(n)+20))
		am = h2
		as = 1
		co = n
		goto ag
	}
	if bl != 18 {
		aI = U
		goto y
	}
	goto r
bH:
	aH = eU
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if h3 == 1 {
		cn = aH
		eX = 3
		goto bJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	if eV != 0 {
		aH = eV
		goto cX
	}
	eW = aH
	goto bI
bK:
	if as == al {
		goto cY
	}
	if al < as {
		goto cZ
	}
	e0 = -1
c0:
	V = e0
	goto j
cY:
	eY = co
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = -1
	bm = *(*int32)(unsafe.Add(a, uint32(eY)+28))
	if bm == 0 {
		ao = eZ
		goto l
	}
	if bm == bj {
		goto r
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if h6 != 1 {
		eY = bm
		goto c1
	}
	ao = eZ
	goto l
cZ:
	e0 = 1
	goto c0
ah:
	if base.B2i32(al != 3)|base.B2i32(as < 2) != 0 {
		Q = am
		goto aa
	}
	e2 = am
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	if cq == 0 {
		Q = am
		goto aa
	}
	if cq != t {
		e2 = cq
		goto c2
	}
	ao = -1
	goto l
cB:
	bo = e3
	e4 = bn
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == C {
		ao = 1
		goto l
	}
	e5 = e4 + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if e6 != 0 {
		bo = e6
		e4 = e5
		goto c3
	}
	K = e5
	e7 = bo
	goto cC
cD:
	bp = e8
	e9 = bn
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == bp {
		goto o
	}
	fa = e9 + 1
	fb = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if fb != 0 {
		bp = fb
		e9 = fa
		goto c4
	}
	fc = bp
	an = fa
	goto cE
cF:
	V = -2
	goto j
cG:
	fl = an
	ct = C
	goto cI
cK:
	fy = K
	cv = B
	goto cM
cP:
	fD = 1
	is = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if af == is {
		ao = fD
		goto l
	}
	it = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if it == af {
		goto o
	}
	iu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if iu != 1 {
		goto t
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if iv != 1 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)+40))
	if 0 <= cz {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if 0 <= cA {
		goto t
	}
	iw = *(*int32)(unsafe.Add(a, uint32(af)+32))
	ix = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if iw != ix {
		goto t
	}
	if cA < cz {
		goto r
	}
	if cA <= cz {
		goto t
	}
	goto o
cQ:
	V = -2
	goto j
t:
	fE = af
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(fE)+24))
	if cB == 0 {
		goto o
	}
	if ae != cB {
		fE = cB
		goto c5
	}
	ao = fD
	goto l
z:
	if H != 0 {
		goto f
	}
	g = e
	h = 1
	goto b
bQ:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch dT {
	case 0:
		goto c6
	default:
	case 6:
		goto c7
	}
	if cM != 1 {
		g = e
		h = f
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == cS {
		goto c8
	}
	if u == 0 {
		goto c9
	}
	if cS == 0 {
		goto da
	}
	cT = u
	cU = cS
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if f7 != jO {
		goto dc
	}
	f8 = 1
	if f7 != 0 {
		cT = cT + f8
		cU = cU + f8
		goto db
	}
	aP = 1
E:
	if aP == 0 {
		g = e
		h = f
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p == 0 {
		goto dd
	}
	if cV == 0 {
		g = e
		h = f
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if v == cW {
		goto de
	}
	if v == 0 {
		goto df
	}
	if cW == 0 {
		goto dg
	}
	cX = v
	cY = cW
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if ga != jU {
		goto di
	}
	gb = 1
	if ga != 0 {
		cX = cX + gb
		cY = cY + gb
		goto dh
	}
	aQ = 1
F:
	if aQ == 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	jX = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if jX < 0 {
		goto dk
	}
dl:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
bP:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch dT {
	case 0:
		goto dm
	default:
	case 6:
		goto dn
	}
	if cF != 1 {
		g = e
		h = f
		goto b
	}
	if p == 0 {
		goto do
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fW == 0 {
		g = e
		h = f
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	if v == cJ {
		goto dp
	}
	if v == 0 {
		goto dq
	}
	if cJ == 0 {
		goto dr
	}
	cK = v
	cL = cJ
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if fX != jA {
		goto dt
	}
	fY = 1
	if fX != 0 {
		cK = cK + fY
		cL = cL + fY
		goto ds
	}
	aM = 1
G:
	if aM == 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto du
	}
	m.StepsLeft = b - 1
	jD = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if jD < 0 {
		goto dv
	}
dw:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
bO:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i6 != 7 {
		g = e
		h = f
		goto b
	}
	if u != 0 {
		goto dx
	}
dy:
	if j == 0 {
		goto dz
	}
	m.StepsLeft = b - 1
	ja = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja < 0 {
		goto dA
	}
dB:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
bN:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az == 0 {
		goto dC
	}
	if aJ == az {
		goto dD
	}
	if base.B2i32(az != dS)|base.B2i32(aJ != 4) != 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto dE
	}
	m.StepsLeft = b - 1
	i3 = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 < 0 {
		goto dF
	}
dG:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
dC:
	if 18 < uint32(aJ) {
		g = e
		h = f
		goto b
	}
	if int32(1)<<(uint(aJ)%32)&9118 == 0 {
		goto dH
	}
	if j == 0 {
		goto dI
	}
	m.StepsLeft = b - 1
	iD = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if iD < 0 {
		goto dJ
	}
dK:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
dL:
	if j == 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	iM = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if iM < 0 {
		goto dN
	}
dO:
	goto z
dP:
	iG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	iH = Fn5532(m, d, iG, c)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if iH < 0 {
		goto dQ
	}
dR:
	goto z
dH:
	if aJ != 18 {
		g = e
		h = f
		goto b
	}
	if bx != 9 {
		goto dL
	}
	if j != 0 {
		goto dP
	}
	fF = e + 1
	if fF != i {
		g = fF
		h = f
		goto b
	}
	iy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	iz = Fn5532(m, d, iy, c)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz < 0 {
		goto d
	}
	goto c
dI:
	fG = e + 1
	if fG != i {
		g = fG
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	iB = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB < 0 {
		goto d
	}
	goto c
dJ:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto dK
dQ:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto dR
dM:
	fH = 1
	fI = e + fH
	if fI != i {
		g = fI
		h = fH
		goto b
	}
	m.StepsLeft = b - 1
	iK = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if iK < 0 {
		goto d
	}
	goto c
dN:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto dO
dD:
	if az == 18 {
		goto dS
	}
	if j == 0 {
		goto dT
	}
	m.StepsLeft = b - 1
	iY = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if iY < 0 {
		goto dU
	}
dV:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
dS:
	if j == 0 {
		goto dW
	}
	iS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	iT = Fn5532(m, d, iS, c)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if iT < 0 {
		goto dX
	}
dY:
	goto z
dW:
	fJ = e + 1
	if fJ != i {
		g = fJ
		h = f
		goto b
	}
	iP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	iQ = Fn5532(m, d, iP, c)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if iQ < 0 {
		goto d
	}
	goto c
dX:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto dY
dT:
	fK = e + 1
	if fK != i {
		g = fK
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	iW = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if iW < 0 {
		goto d
	}
	goto c
dU:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto dV
dE:
	fL = e + 1
	if fL != i {
		g = fL
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	i1 = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 < 0 {
		goto d
	}
	goto c
dF:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto dG
dx:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == cC {
		goto dZ
	}
	if u == 0 {
		goto d0
	}
	if cC == 0 {
		goto d1
	}
	cD = u
	cE = cC
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fM != i7 {
		goto d3
	}
	fN = 1
	if fM != 0 {
		cD = cD + fN
		cE = cE + fN
		goto d2
	}
	aK = 1
H:
	if aK == 0 {
		g = e
		h = f
		goto b
	}
	goto dy
dZ:
	aK = 1
	goto H
d0:
	aK = 0
	goto H
d1:
	aK = 0
	goto H
d3:
	aK = 0
	goto H
dz:
	fO = e + 1
	if fO != i {
		g = fO
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	i8 = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if i8 < 0 {
		goto d
	}
	goto c
dA:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto dB
dn:
	if cF != 18 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto d4
	}
	jr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	js = Fn5532(m, d, jr, c)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if js < 0 {
		goto d5
	}
d6:
	goto z
dm:
	if cF != 2 {
		g = e
		h = f
		goto b
	}
	if p == 0 {
		goto d7
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fQ == 0 {
		g = e
		h = f
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if v == cG {
		goto d8
	}
	if v == 0 {
		goto d9
	}
	if cG == 0 {
		goto ea
	}
	cH = v
	cI = cG
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if fR != ji {
		goto ec
	}
	fS = 1
	if fR != 0 {
		cH = cH + fS
		cI = cI + fS
		goto eb
	}
	aL = 1
I:
	if aL == 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto ed
	}
	m.StepsLeft = b - 1
	jl = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl < 0 {
		goto ee
	}
ef:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
d7:
	if j == 0 {
		goto eg
	}
	m.StepsLeft = b - 1
	jf = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if jf < 0 {
		goto eh
	}
ei:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
eg:
	fP = e + 1
	if fP != i {
		g = fP
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jd = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if jd < 0 {
		goto d
	}
	goto c
eh:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto ei
d8:
	aL = 1
	goto I
d9:
	aL = 0
	goto I
ea:
	aL = 0
	goto I
ec:
	aL = 0
	goto I
ed:
	fT = e + 1
	if fT != i {
		g = fT
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jj = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if jj < 0 {
		goto d
	}
	goto c
ee:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto ef
d4:
	fU = e + 1
	if fU != i {
		g = fU
		h = f
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	jp = Fn5532(m, d, jo, c)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	if jp < 0 {
		goto d
	}
	goto c
d5:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	goto d6
do:
	if j == 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	jx = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if jx < 0 {
		goto ek
	}
el:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
ej:
	fV = e + 1
	if fV != i {
		g = fV
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jv = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	if jv < 0 {
		goto d
	}
	goto c
ek:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto el
dp:
	aM = 1
	goto G
dq:
	aM = 0
	goto G
dr:
	aM = 0
	goto G
dt:
	aM = 0
	goto G
du:
	fZ = e + 1
	if fZ != i {
		g = fZ
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jB = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if jB < 0 {
		goto d
	}
	goto c
dv:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto dw
em:
	j9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	ka = Fn5532(m, d, j9, c)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if ka < 0 {
		goto en
	}
eo:
	goto z
ep:
	if bq == 0 {
		g = e
		h = f
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if v == cZ {
		goto eq
	}
	if v == 0 {
		goto er
	}
	if cZ == 0 {
		goto es
	}
	c0 = v
	c1 = cZ
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if gd != j3 {
		goto eu
	}
	ge = 1
	if gd != 0 {
		c0 = c0 + ge
		c1 = c1 + ge
		goto et
	}
	aR = 1
J:
	if aR == 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto ev
	}
	m.StepsLeft = b - 1
	j6 = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 < 0 {
		goto ew
	}
ex:
	if H == 0 {
		g = e
		h = f
		goto b
	}
	goto f
ey:
	m.StepsLeft = b - 1
	j0 = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if j0 < 0 {
		goto ez
	}
eA:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
c7:
	if cM != 18 {
		g = e
		h = f
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f3 = 0
	if base.B2i32(br == f3)|base.B2i32(u == f3) != 0 {
		g = e
		h = f
		goto b
	}
	if br == u {
		goto eB
	}
	if br == 0 {
		goto eC
	}
	if u == 0 {
		goto eD
	}
	cQ = br
	cR = u
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if f4 != jK {
		goto eF
	}
	f5 = 1
	if f4 != 0 {
		cQ = cQ + f5
		cR = cR + f5
		goto eE
	}
	aO = 1
K:
	if aO == 0 {
		g = e
		h = f
		goto b
	}
	if j != 0 {
		goto em
	}
	f6 = e + 1
	if f6 != i {
		g = f6
		h = f
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	jM = Fn5532(m, d, jL, c)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if 0 <= jM {
		goto c
	}
	goto d
c6:
	if cM != 2 {
		g = e
		h = f
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == cN {
		goto eG
	}
	if u == 0 {
		goto eH
	}
	if cN == 0 {
		goto eI
	}
	cO = u
	cP = cN
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if f0 != jG {
		goto eK
	}
	f1 = 1
	if f0 != 0 {
		cO = cO + f1
		cP = cP + f1
		goto eJ
	}
	aN = 1
L:
	if aN == 0 {
		g = e
		h = f
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p != 0 {
		goto ep
	}
	if bq != 0 {
		goto eL
	}
eM:
	if j != 0 {
		goto ey
	}
	f2 = e + 1
	if f2 != i {
		g = f2
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jI = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI < 0 {
		goto d
	}
	goto c
eG:
	aN = 1
	goto L
eH:
	aN = 0
	goto L
eI:
	aN = 0
	goto L
eK:
	aN = 0
	goto L
eL:
	jH = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if jH != 0 {
		g = e
		h = f
		goto b
	}
	goto eM
eB:
	aO = 1
	goto K
eC:
	aO = 0
	goto K
eD:
	aO = 0
	goto K
eF:
	aO = 0
	goto K
c8:
	aP = 1
	goto E
c9:
	aP = 0
	goto E
da:
	aP = 0
	goto E
dc:
	aP = 0
	goto E
dd:
	if cV != 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto eN
	}
	m.StepsLeft = b - 1
	jR = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if jR < 0 {
		goto eO
	}
eP:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
eN:
	f9 = e + 1
	if f9 != i {
		g = f9
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jP = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if jP < 0 {
		goto d
	}
	goto c
eO:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto eP
de:
	aQ = 1
	goto F
df:
	aQ = 0
	goto F
dg:
	aQ = 0
	goto F
di:
	aQ = 0
	goto F
dj:
	gc = e + 1
	if gc != i {
		g = gc
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jV = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV < 0 {
		goto d
	}
	goto c
dk:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto dl
ez:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto eA
eq:
	aR = 1
	goto J
er:
	aR = 0
	goto J
es:
	aR = 0
	goto J
eu:
	aR = 0
	goto J
ev:
	gf = e + 1
	if gf != i {
		g = gf
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	j4 = Fn5533(m, d, c)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	if j4 < 0 {
		goto d
	}
	goto c
ew:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto ex
en:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto eo
aj:
	ki = *(*int32)(unsafe.Add(a, uint32(d)))
	if ki <= 0 {
		aS = d
		aT = q
		aU = I
		goto B
	}
	if q == 0 {
		goto eQ
	}
	m.StepsLeft = b - 1
	gi = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, d)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if gi != 0 {
		bs = d
		bt = gi
		goto aq
	}
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	bs = d
	bt = 0
aq:
	if l4 != 0 {
		l = bs
		D = bt
		E = I
		goto g
	}
	aS = bs
	aT = bt
	aU = I
	goto B
b4:
	m.StepsLeft = b - 1
	Fn5631(m, l0, y, d, i, i, f)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	goto b5
eQ:
	bs = 0
	bt = d
	goto aq
b1:
	l = 0
	D = d
	E = c2
	goto g
bW:
	c3 = d
	c4 = 0
	goto bZ
bX:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	gm = 0
	goto bY
b0:
	aS = c4
	aT = c3
	aU = I + 1
	goto B
bR:
	ku = *(*int32)(unsafe.Add(a, uint32(l)))
	if ku == 0 {
		au = l
		goto U
	}
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bu))) = 0
	au = bu
	goto U
bU:
	gs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gs != 0 {
		goto eR
	}
eS:
	kL = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kL].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto bV
eR:
	gt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < gt {
		goto eT
	}
	gA = gs
eU:
	kJ = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kJ].(func(*base.Module, int32))(m, gA)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto eS
eT:
	gu = 0
	c5 = gu
	gv = gu
	aV = gt
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ky+c5)))
	if av == 0 {
		aw = aV
		goto M
	}
	kz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if kz != 18 {
		aw = aV
		goto M
	}
	gw = *(*int32)(unsafe.Add(a, uint32(av)))
	if gw == 0 {
		aw = aV
		goto M
	}
	kA = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	if kA == 18 {
		aw = aV
		goto M
	}
	gx = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if gx != 0 {
		goto eW
	}
eX:
	gy = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if gy != 0 {
		goto eY
	}
eZ:
	kF = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kF].(func(*base.Module, int32))(m, av)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = kH
M:
	gz = gv + 1
	if gz < aw {
		c5 = c5 + 4
		gv = gz
		aV = aw
		goto eV
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gA = kI
	goto eU
eW:
	kB = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kB].(func(*base.Module, int32))(m, gx)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto eX
eY:
	kD = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kD].(func(*base.Module, int32))(m, gy)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto eZ
V:
	m.StepsLeft = b - 1
	gD = Fn5536(m, au)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if gD != 0 {
		bw = gD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bv == 0 {
		goto e0
	}
	gE = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(bv)+132))
	kR = *(*int32)(unsafe.Add(a, uint32(bv)+128))
	m.StepsLeft = b - 1
	Fn5484(m, kQ, gE, kR, 12, bv+136)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	bw = gE
	goto W
e0:
	bw = 0
	goto W
}
func Fn5623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, i, aI, k, D, V, aJ, W, aK, l, X, aL, aM, Y, aN, aO int32
	var E, aP, t, F, aQ, aR, aS, aT, Z, aU, aV, aW, aX, aY, aZ, aa int32
	var a0, u, p, ab, v, w, ac, ad, a1, G, a2, ae, H, f, a3, af int32
	var ag, g, ah, a4, a5, q, r, a6, a7, a8, a9, ba, bb, bc, ai, bd int32
	var be, bf, aj, bg, bh, bi, bj, bk, bl, bm, I, bn, bo, ak, bp, bq int32
	var br, bs, bt, bu, al, bv, bw, bx, by, am, bz, bA, bB, bC, an, bD int32
	var bE, bF, bG, bH, bI, ao, bJ, bK, bL, bM, bN, n, bO, d, J, ap int32
	var K, bP, aq, bQ, ar, x, bR, bS, bT, y, as, L, N, at, bU, au int32
	var z, O, av, bV, bW, bX, bY, P, bZ, A, b0, b1, b2, b3, b4, b5 int32
	var b6, h, b7, b8, b9, s, ca, aw, ax, cb, cc, B, ay, az, aA, cd int32
	var aB, aC, ce, Q, C, R, cf, cg, ch, ci, cj, j, ck, cl, o, S int32
	var cm, T, aD, cn, co, U, aE, cp, cq, cr, cs, aF, ct, cu, cv, cw int32
	var cx, c, aG, cy, e int32
	aH = m.G0
	i = aH - 48
	m.G0 = i
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aI != 0 {
		e = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(k)+204))
	if D != 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(k)+212))
	if 5000 <= W {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+212)) = W + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch X {
	case 0:
		c = X
		goto b
	default:
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	}
	m.StepsLeft = b - 1
	ck = Fn5608(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	c = ck
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)+212))
	*(*int32)(unsafe.Add(a, uint32(aG)+212)) = cy - 1
	e = c
c:
	m.G0 = i + 48
	m.StepsLeft = b
	return e
q:
	V = *(*int32)(unsafe.Add(a, uint32(k)+208))
	if !(uint32(D-1) < uint32(V)) {
		*(*int32)(unsafe.Add(a, uint32(k)+208)) = V + 1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 8596405
	m.StepsLeft = b - 1
	Fn5521(m, l0, 25, 8736387, i+32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		e = 0
		goto c
	}
a:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8596430
	m.StepsLeft = b - 1
	Fn5521(m, l0, 26, 8736387, i)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = 0
	goto c
l:
	e = 0
	goto c
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE != -1 {
		goto A
	}
	aF = U
B:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	m.StepsLeft = b - 1
	cv = Fn5572(m, l0, cu)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, cv)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	c = aF
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		c = o
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if cm != 1 {
		c = o
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 0 {
		c = o
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if aD < 2 {
		c = o
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	Fn5516(m, cn, aD)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	c = o
	goto b
y:
	bN = m.G0
	n = bN - 16
	m.G0 = n
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bO != 0 {
		j = 0
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == -1 {
		s = 0
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == -1 {
		h = d
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(K+d*40)))
	if bP != 17 {
		h = d
		goto d
	}
	aq = K + ap*40
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bQ != 17 {
		h = d
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == -1 {
		h = d
		goto d
	}
	x = K + ar*40
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if bR != 13 {
		h = d
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if bS != 0 {
		h = d
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bT != 0 {
		h = d
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if y == 0 {
		h = d
		goto d
	}
	as = 8408328
	if y == as {
		goto C
	}
	if y == 0 {
		goto D
	}
	L = y
	N = as
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if at != bU {
		goto F
	}
	au = 1
	if at != 0 {
		L = L + au
		N = N + au
		goto E
	}
	z = 1
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z != 0 {
		goto G
	}
	if O == -1 {
		s = 0
		goto o
	}
	h = O
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	b8 = Fn5608(m, l0, b7+h*40)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	s = b8
o:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ca != 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw == -1 {
		j = s
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == 0 {
		j = s
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cb != 1 {
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B <= 0 {
		goto J
	}
	ay = 1
	az = B - ay
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != ay {
		goto K
	}
	aB = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = aA + az<<2
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	Q = ce
M:
	C = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if C == 0 {
		goto p
	}
	R = 1
	m.StepsLeft = b - 1
	Fn5626(m, l0, C, aw, R, R, R)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C)))
	if cg <= 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ci
p:
	m.StepsLeft = b - 1
	Fn5525(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	j = s
e:
	m.G0 = n + 16
	c = j
	goto b
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ao == -1 {
		goto N
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	bK = Fn5623(m, l0, bJ+ao*40, l2)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bM == 0 {
		o = bK
		goto n
	}
	e = 0
	goto c
x:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	bG = Fn5557(m, l0, bF)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, bG)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c = 0
	goto b
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am == -1 {
		goto O
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	bA = Fn5608(m, l0, bz+am*40)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bC != 0 {
		goto P
	}
	an = 0
	m.StepsLeft = b - 1
	bD = Fn5622(m, l0, l1, l2, an, an)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = bD + bA
	goto b
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al == -1 {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	bw = Fn5608(m, l0, bv+al*40)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if by == 0 {
		U = bw
		goto m
	}
	goto l
u:
	m.StepsLeft = b - 1
	Fn5571(m, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c = 0
	goto b
t:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Y = Fn5623(m, l0, aL+aM*40, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aO != 0 {
		goto R
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP != 1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if t == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F <= 0 {
		goto g
	}
	if F != 1 {
		goto S
	}
	Z = t
T:
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
g:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	aY = Fn5623(m, l0, aW+aX*40, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aa = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a0 != 0 {
		e = aa
		goto c
	}
	u = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p <= u {
		q = u
		r = u
		goto h
	}
	ab = 1
	v = p - ab
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == ab {
		goto U
	}
	G = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(w+p<<(uint(G)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a2
	ae = p - G
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	H = w + v<<(uint(G)%32)
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	if v != 1 {
		goto V
	}
	af = 0
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = af
	ag = w + ae<<2
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if g == ah {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(f == 0)|base.B2i32(a4 != 1) != 0 {
		q = g
		r = f
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 == 1 {
		goto Y
	}
	q = g
	r = f
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, a6, q)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, a8, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, i+16)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = aa
	goto c
R:
	e = 0
	goto c
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	Fn5516(m, aQ, F)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Z = aT
	goto T
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+204))
	if bc == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai != 0 {
		goto Z
	}
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aj == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	bh = Fn5592(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 <= bh {
		goto j
	}
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, bj, g)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, bl, f)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = Y
	goto b
U:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = w + v<<2
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	q = u
	r = a1
	goto h
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(H-8)))
	af = a3
	goto W
X:
	q = 0
	r = f
	goto h
j:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if bn == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	ak = Fn5534(m, bo, I)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ak
	if ak != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn5525(m, l0, g)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, bs, f)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c = Y + aY
	goto b
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	be = Fn5592(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be < 0 {
		goto ab
	}
	goto aa
Q:
	U = 0
	goto m
O:
	c = 0
	goto b
P:
	e = 0
	goto c
N:
	o = 0
	goto n
C:
	z = 1
	goto i
D:
	z = 0
	goto i
F:
	z = 0
	goto i
G:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = av
	bV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	bW = Fn5624(m, l0, bV+O*40, n+12)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bY != 0 {
		j = av
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bZ != 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if A == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if b0 == 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b1 < 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5625(m, A)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b6
f:
	j = bW
	goto e
H:
	j = 0
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(n))) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, n)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	j = 0
	goto e
J:
	Q = 0
	goto M
K:
	cd = *(*int32)(unsafe.Add(a, uint32(aA+B<<2-8)))
	aB = cd
	goto L
A:
	cp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	cq = Fn5608(m, l0, cp+aE*40)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cs != 0 {
		goto l
	}
	aF = cq + U
	goto B
}
func Fn5624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, g, ad, h, s, B, ae, C, af, i, D, ag, ah, E, ai, aj int32
	var t, ak, o, u, al, am, an, F, ao, G, H, ap, aq, ar, as, at int32
	var au, I, av, p, k, J, q, r, K, L, aw, v, ax, N, w, e int32
	var ay, O, P, f, Q, az, aA, l, n, aB, aC, aD, aE, aF, aG, aH int32
	var R, aI, aJ, aK, S, aL, aM, aN, aO, aP, aQ, aR, x, aS, aT, T int32
	var aU, aV, aW, aX, aY, aZ, U, a0, a1, a2, a3, V, a4, a5, a6, a7 int32
	var W, a8, a9, ba, bb, bc, bd, X, be, bf, bg, bh, bi, bj, j, y int32
	var bk, z, Y, bl, bm, A, Z, bn, bo, bp, bq, aa, br, bs, bt, bu int32
	var bv, c, ab, bw, d int32
	ac = m.G0
	g = ac - 48
	m.G0 = g
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad != 0 {
		d = 0
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if s != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if 5000 <= C {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = C + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch D {
	case 0:
		c = D
		goto b
	default:
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 17:
		goto s
	}
	m.StepsLeft = b - 1
	bi = Fn5608(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = bi
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ab)+212))
	*(*int32)(unsafe.Add(a, uint32(ab)+212)) = bw - 1
	d = c
c:
	m.G0 = g + 48
	m.StepsLeft = b
	return d
k:
	B = *(*int32)(unsafe.Add(a, uint32(h)+208))
	if !(uint32(s-1) < uint32(B)) {
		*(*int32)(unsafe.Add(a, uint32(h)+208)) = B + 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 8596405
	m.StepsLeft = b - 1
	Fn5521(m, l0, 25, 8736387, g+32)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		d = 0
		goto c
	}
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8596430
	m.StepsLeft = b - 1
	Fn5521(m, l0, 26, 8736387, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = 0
	goto c
h:
	d = 0
	goto c
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z != -1 {
		goto t
	}
	aa = A
u:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	m.StepsLeft = b - 1
	bt = Fn5572(m, l0, bs)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = aa
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		c = j
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if bk != 1 {
		c = j
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		c = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y < 2 {
		c = j
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	Fn5516(m, bl, Y)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = j
	goto b
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if X == -1 {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	bf = Fn5624(m, l0, be+X*40, l2)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bh == 0 {
		j = bf
		goto j
	}
	d = 0
	goto c
r:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	bb = Fn5557(m, l0, ba)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c = 0
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V == -1 {
		goto w
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	a5 = Fn5608(m, l0, a4+V*40)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 != 0 {
		goto x
	}
	W = 0
	m.StepsLeft = b - 1
	a8 = Fn5622(m, l0, l1, W, l2, W)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = a8 + a5
	goto b
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U == -1 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	a1 = Fn5608(m, l0, a0+U*40)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 == 0 {
		A = a1
		goto i
	}
	goto h
o:
	m.StepsLeft = b - 1
	Fn5571(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = 0
	goto b
n:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	E = Fn5624(m, l0, ag+ah*40, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj != 0 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if ak != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if o == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if u <= 0 {
		goto d
	}
	if u != 1 {
		goto A
	}
	G = o
	H = 1
B:
	ap = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+H<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
d:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	at = Fn5624(m, l0, ar+as*40, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av != 0 {
		d = I
		goto c
	}
	p = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= p {
		l = p
		n = p
		goto e
	}
	J = 1
	q = k - J
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == J {
		goto C
	}
	v = 2
	ax = *(*int32)(unsafe.Add(a, uint32(r+k<<(uint(v)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	N = k - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	w = r + q<<(uint(v)%32)
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if q != 1 {
		goto D
	}
	O = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = r + N<<2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if f == Q {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(e == 0)|base.B2i32(az != 1) != 0 {
		l = f
		n = e
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if aA == 1 {
		goto G
	}
	l = f
	n = e
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aB, l)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aD, n)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, g+16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = I
	goto c
z:
	d = 0
	goto c
A:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	Fn5516(m, al, u)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = F
	H = ao
	goto B
G:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+204))
	if aH == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R != 0 {
		goto H
	}
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	aM = Fn5592(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if 0 <= aM {
		goto f
	}
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aO, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aQ, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = E
	goto b
C:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = r + q<<2
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	l = p
	n = aw
	goto e
D:
	ay = *(*int32)(unsafe.Add(a, uint32(w-8)))
	O = ay
	goto E
F:
	l = 0
	n = e
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if aS == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	T = Fn5534(m, aT, x)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	if T != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn5525(m, l0, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aX, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = E + at
	goto b
H:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	aJ = Fn5592(m, l0, aI)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		goto J
	}
	goto I
y:
	A = 0
	goto i
w:
	c = 0
	goto b
x:
	d = 0
	goto c
v:
	j = 0
	goto j
t:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	bo = Fn5608(m, l0, bn+Z*40)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bq != 0 {
		goto h
	}
	aa = bo + A
	goto u
}
func Fn5626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aK, C, k, I, v, S, aL, l, aM, T, aN, U, aO, aP, V int32
	var aQ, aR, aS, aT, aU, n, W, d, aV, aW, aX, aY, aZ, a0, o, p int32
	var g, w, J, a1, f, a2, X, a3, D, x, K, h, Y, a4, L, y int32
	var q, a5, a6, a7, Z, a8, aa, a9, ab, ba, bb, z, ac, bc, bd, be int32
	var bf, bg, ad, bh, bi, bj, E, ae, af, ag, bk, ah, ai, aj, bl, bm int32
	var N, bn, F, ak, al, am, bo, an, ao, ap, aq, e, bp, bq, r, br int32
	var bs, bt, bu, ar, bv, as, bw, A, G, at, bx, by, c, bz, bA, au int32
	var av, bB, bC, aw, bD, ax, bE, bF, ay, bG, bH, bI, bJ, O, az, P int32
	var bK, aA, s, i, aB, Q, B, aC, bL, t, bM, aD, bN, aE, bO, bP int32
	var aF, bQ, bR, bS, bT, bU, u, aG, aH, bV, aI, R, bW, aJ, bX, H int32
	var bY, bZ, b0 int32
	var b1, b2 float64
	_, _, _ = be, bh, bl
	j = 0
	aK = m.G0
	C = aK - 16
	m.G0 = C
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == j {
		goto c
	}
	if k < l3 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = k
	aW = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k <= 0 {
		s = j
		i = j
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	o = 0
	p = 1
	g = j
	w = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = o + 1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = J
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(a1+w)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a2 == 18 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if X == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
k:
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)+204))
	h = a0 + l2*40
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != 0 {
		goto q
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L != 17 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab == -1 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	h = bb + ab*40
	goto p
c:
	m.G0 = C + 16
	m.StepsLeft = b
	return
n:
	if k <= 0 {
		goto c
	}
	if l5 != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto c
u:
	I = 0
	v = k
	S = j
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(aL+I)))
	if l == 0 {
		n = v
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aM != 18 {
		n = v
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T == 0 {
		n = v
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aN == 18 {
		n = v
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if U != 0 {
		goto x
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if V != 0 {
		goto z
	}
A:
	aS = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = aU
e:
	W = S + 1
	if W < n {
		I = I + 4
		v = n
		S = W
		goto w
	}
	goto v
x:
	aO = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto A
d:
	if l5 == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB <= s {
		goto l
	}
	Q = s << 2
	B = aB
	aC = s
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(bL+Q)))
	if t == 0 {
		u = B
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bM != 18 {
		u = B
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if aD == 0 {
		u = B
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bN == 18 {
		u = B
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aE != 0 {
		goto C
	}
D:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aF != 0 {
		goto E
	}
F:
	bS = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bS].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = bU
f:
	aG = aC + 1
	if aG < u {
		Q = Q + 4
		B = u
		aC = aG
		goto B
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(aH < 11)|base.B2i32(int32(uint32(aH)>>1) <= i) != 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = 10
	if i <= aI {
		goto G
	}
	R = i
H:
	bW = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	aJ = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, bV, R<<2)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if aJ == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
g:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aY
	goto c
J:
	s = o + 1
	i = aA
	goto d
a:
	m.G0 = D + 16
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bz != 0 {
		s = o
		i = g
		goto d
	}
	if c < 0 {
		goto K
	}
	au = 0
	if base.B2i32(c == au)|base.B2i32(p < l3)|base.B2i32(l4 < p) == au {
		goto L
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(bB+w))) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bC != 18 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bD == 18 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ax != 0 {
		goto M
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay != 0 {
		goto O
	}
P:
	bI = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bI].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
i:
	if c == 0 {
		az = p
		P = g
		goto Q
	}
	O = g
R:
	if l4 == p {
		aA = O
		goto S
	}
	az = p + 1
	P = O
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J < bK {
		o = J
		p = az
		g = P
		w = w + 4
		goto o
	}
	aA = P
S:
	goto J
m:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp == 2 {
		goto T
	}
	r = 0
	if base.B2i32(l0 == r)|base.B2i32(e == r) != 0 {
		A = r
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	switch br - 1 {
	case 0, 8:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	default:
		A = r
	}
h:
	G = A
j:
	at = G
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, bx, e)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	c = at
	goto a
Z:
	m.StepsLeft = b - 1
	bl = Fn5608(m, l0, h)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	N = -1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bn != 0 {
		c = N
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F <= 0 {
		c = N
		goto a
	}
	ak = 1
	al = F - ak
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != ak {
		goto aa
	}
	an = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = am + al<<2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq
	if ap == aq {
		c = N
		goto a
	}
	e = ap
	goto m
ac:
	z = -1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ac == z {
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = b - 1
	be = Fn5608(m, l0, bd+ac*40)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg != 0 {
		c = z
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	bh = Fn5622(m, l0, h, ad, ad, 1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bj != 0 {
		c = z
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E <= 0 {
		c = z
		goto a
	}
	ae = 1
	af = E - ae
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != ae {
		goto ae
	}
	ah = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = ag + af<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	if aj != 0 {
		e = aj
		goto m
	}
	c = z
	goto a
q:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+208))
	if !(uint32(K-1) < uint32(Y)) {
		*(*int32)(unsafe.Add(a, uint32(x)+208)) = Y + 1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x)+208)) = K
	*(*int32)(unsafe.Add(a, uint32(D))) = 8596405
	m.StepsLeft = b - 1
	Fn5521(m, l0, 25, 8736387, D)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	c = 0
	goto a
s:
	switch L {
	case 0:
		c = L
		goto a
	default:
		goto Z
	case 10:
		goto ac
	case 11:
	}
	y = 0
	q = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if q == y {
		c = y
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	switch a5 - 1 {
	case 0, 8:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
	default:
		c = y
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aa == 0 {
		c = y
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	c = base.B2i32(a9 != 0)
	goto a
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Z == 0 {
		c = y
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	c = base.B2i32(a8 != 0)
	goto a
ai:
	b1 = *(*float64)(unsafe.Add(a, uint32(q)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+72))
	c = base.F64_eq(b1, base.F64_convert_i32_s(a7))
	goto a
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = a6
	goto a
t:
	c = 0
	goto a
ad:
	c = 0
	goto a
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(ag+E<<2-8)))
	ah = bk
	goto af
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(am+F<<2-8)))
	an = bo
	goto ab
T:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = bq
	goto Y
X:
	as = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if as == 0 {
		A = r
		goto h
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	A = base.B2i32(bw != 0)
	goto h
U:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == 0 {
		A = r
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	G = base.B2i32(bv != 0)
	goto j
W:
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	G = base.F64_eq(b2, base.F64_convert_i32_s(bu))
	goto j
V:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = bs
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(C))) = 8493566
	m.StepsLeft = b - 1
	Fn5521(m, l0, 7, 8736387, C)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	s = o
	i = g
	goto d
L:
	if o != g {
		goto aj
	}
ak:
	O = g + 1
	goto R
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(av+g<<2))) = f
	*(*int32)(unsafe.Add(a, uint32(av+w))) = 0
	goto ak
M:
	bE = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	goto N
O:
	bG = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	goto P
C:
	bO = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto D
E:
	bQ = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, aF)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	goto F
G:
	R = aI
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 0 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)+132))
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+128))
	m.StepsLeft = b - 1
	Fn5484(m, bY, 0, bZ, 12, H+136)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn5631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, n, e, o, p, f, g, q, h, r, s, i, t int32
	var u, j, v int32
	k = m.G0
	c = k - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != -1 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == -1 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5626(m, l0, l2, j, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = n + d*40
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 15 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if 5000 <= g {
		goto f
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = g + h
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn5631(m, l0, e, l2, h, r, l5)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(i)+212))
	*(*int32)(unsafe.Add(a, uint32(i)+212)) = t - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8596430
	m.StepsLeft = b - 1
	Fn5521(m, l0, 26, 8736387, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, eN, c, aq, eO, cf, eP, aG, eQ, eR, eS, eT, bi, eU, eV, cg int32
	var aH, eW, eX, eY, ch, eZ, e0, e1, e2, e3, e4, e5, ci, an, aI, e6 int32
	var e7, e8, e9, fa, aT, fb, aU, fc, bj, cj, fd, ck, fe, cl, bk, ff int32
	var aJ, fg, bl, fh, fi, fj, fk, cm, cn, co, fl, fm, cp, cq, ag, cr int32
	var aV, fn, cs, fo, fp, fq, ct, fr, cu, fs, ft, ar, fu, fv, fw, cv int32
	var fx, cw, fy, fz, aW, fA, cx, fB, fC, cy, fD, cz, fE, fF, fG, fH int32
	var fI, fJ, cA, fK, cB, fL, fM, cC, aj, fN, fO, cD, bm, p, fP, fQ int32
	var fR, fS, bn, cE, aX, aK, fT, fU, fV, fW, fX, aY, fY, fZ, f0, cF int32
	var f1, cG, f2, f3, aL, f4, cH, bo, bp, f5, cI, f6, aZ, f7, f8, f9 int32
	var cJ, ga, cK, gb, gc, cL, gd, ge, cM, gf, cN, gg, gh, gi, gj, cO int32
	var gk, cP, gl, gm, cQ, a0, gn, cR, cS, cT, aM, a1, cU, cV, gp, gq int32
	var bq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, cW, gB, gC, cX, gD int32
	var gE, cY, gF, gG, gH, gI, cZ, c0, c1, as, c2, gJ, c3, gK, c4, gL int32
	var br, gM, gN, c5, gO, c6, gP, gQ, c7, bs, c8, gR, gS, gT, c9, gU int32
	var da, gV, gW, at, gX, gY, gZ, g0, db, g1, dc, g2, g3, dd, a2, g4 int32
	var g5, de, df, g6, g7, dg, g8, dh, g9, ha, hb, hc, di, hd, dj, he int32
	var hf, bt, au, hg, hh, hi, hj, bu, hk, hl, hm, hn, ho, hp, hq, hr int32
	var dk, hs, ht, dl, hu, hv, dm, hw, hx, dn, av, do, hy, dp, hz, dq int32
	var ao, hA, aw, dr, aN, ds, hB, hC, a3, a4, hD, i, dt, hE, hF, hG int32
	var hH, hI, hJ, du, hK, dv, hL, hM, bv, hN, dw, hO, hP, dx, hQ, hR int32
	var dy, dz, dA, hS, a5, dB, hT, dC, q, hU, bw, bx, dD, dE, aO, aP int32
	var dF, by, bz, a6, aQ, dG, a7, hV, hW, a8, hX, bA, hY, hZ, dH, dI int32
	var h0, h1, h2, ax, h3, h4, h5, j, bB, bC, bD, dJ, bE, L, N, O int32
	var P, Q, R, S, T, U, V, h6, s, t, u, v, w, x, y, z int32
	var A, dK, h7, dL, e, f, g, h, B, ah, ai, ak, al, dM, bF, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, h8, C, D, E, F, G, H int32
	var I, J, K, dN, k, l, n, o, ay, az, aA, aB, aC, bG, h9, bH int32
	var ia, bI, ib, ic, dO, id, dP, ie, dQ, ig, dR, ih, bJ, ii, ij, dS int32
	var ik, dT, il, dU, im, dV, in, dW, io, ip, iq, ir, dX, is, it, iu int32
	var bK, iv, dY, iw, ix, iy, iz, bL, iA, iB, iC, bM, iD, dZ, iE, iF int32
	var iG, iH, d0, iI, iJ, iK, bN, iL, aD, a9, iM, iN, iO, iP, d1, iQ int32
	var ba, iR, iS, iT, iU, iV, iW, iX, iY, iZ, d2, i0, i1, i2, i3, i4 int32
	var d3, i5, i6, i7, bO, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, bP int32
	var ji, jj, jk, jl, jm, d4, jn, jo, jp, jq, jr, d5, js, jt, ju, jv int32
	var jw, d6, jx, jy, jz, bQ, jA, jB, jC, jD, jE, d7, jF, jG, jH, jI int32
	var jJ, d8, jK, jL, jM, jN, jO, d9, jP, jQ, jR, jS, jT, ea, jU, jV int32
	var jW, jX, jY, bR, jZ, j0, j1, bS, j2, j3, j4, j5, j6, eb, j7, j8 int32
	var j9, ka, kb, bT, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, ec, km int32
	var kn, ko, kp, kq, bU, kr, ks, kt, bV, ku, kv, kw, kx, ky, ed, kz int32
	var kA, kB, kC, kD, ee, kE, kF, kG, kH, kI, kJ, ef, kK, kL, kM, kN int32
	var eg, kO, kP, kQ, bW, kR, eh, kS, kT, kU, kV, ei, kW, kX, kY, bX int32
	var kZ, bb, bc, k0, k1, k2, k3, k4, ej, ek, el, am, bd, be, bY, em int32
	var bZ, ap, k5, k6, k7, k8, b0, k9, la, lb, lc, ld, b1, le, lf, aE int32
	var lg, lh, en, li, aF, eo, lj, b2, ep, b3, b4, eq, b5, er, lk, ll int32
	var es, lm, et, eu, bf, b6, ln, aR, aS, lo, bg, ev, ew, ex, ey, ez int32
	var eA, eB, b7, eC, b8, bh, lp, eD, eE, eF, b9, ca, cb, eG, cc, eH int32
	var eI, lq, cd, eJ, lr, ls, lt, eK, ce, eL, lu, eM, lv, lw, r int32
	_, _, _, _, _, _ = e2, e4, e8, fR, fV, hF
	d = 0
	eN = m.G0
	c = eN - 16
	m.G0 = c
	aq = -1
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eO != 4 {
		r = aq
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cf&4194304 != 0 {
		goto an
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cf | 4194304
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aG == 0 {
		goto ao
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ch == 1 {
		goto j
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+50)))
	if eZ&64 != 0 {
		goto j
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e0 != 1 {
		goto ap
	}
	switch ch - 4 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
j:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if ci != 0 {
		goto as
	}
at:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cr
	if ag == cr {
		goto au
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	switch cs - 1 {
	case 0:
		goto av
	default:
	case 3:
		goto J
	}
aw:
	m.StepsLeft = b - 1
	fp = Fn5874(m, c+12, ag)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3008, l1, 0, 8548004, fp, ct, ct)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cu == 0 {
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[fs].(func(*base.Module, int32))(m, cu)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
b:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if lv == eP {
		goto ax
	}
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = lw
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
an:
	r = 0
	goto d
ao:
	m.StepsLeft = b - 1
	eQ = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eS = Fn5036(m, eQ, 8549022)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bi = Fn5036(m, eS, 8756649)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch eV - 1 {
	case 0:
		goto ay
	case 1:
		cg = 1818
		goto K
	default:
	}
az:
	if bi == 0 {
		r = aq
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32))(m, bi)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY == 0 {
		r = aq
		goto d
	}
a:
	m.StepsLeft = b
	return 0
K:
	aH = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, cg, aH, aH, bi, 8480845, aH, aH, aH)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto az
ay:
	cg = 3069
	goto K
ap:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8478105, 8402854)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto j
aq:
	m.StepsLeft = b - 1
	e4 = Fn5878(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto j
ar:
	m.StepsLeft = b - 1
	e2 = Fn5879(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto j
as:
	an = ci
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if e6 == 1 {
		aT = aI
		goto L
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+50)))
	if e7&64 != 0 {
		aT = aI
		goto L
	}
	m.StepsLeft = b - 1
	e8 = Fn5949(m, aI, l0)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aT = fa
L:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+48)))
	if fb&128 == 0 {
		goto l
	}
	aU = aT
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if fc != 4 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	if bj == 0 {
		goto aC
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fd
	ck = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ck == 0 {
		goto l
	}
	fe = *(*int32)(unsafe.Add(a, uint32(an)))
	cl = an
	bk = ck
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	aJ = m.T0[ff].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if aJ == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	fm = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = fm
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cp != 0 {
		cl = aJ
		bk = cp
		goto aD
	}
l:
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	if cq != 0 {
		an = cq
		goto aA
	}
	goto at
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(aU)+64))
	if cj != 0 {
		aU = cj
		goto aB
	}
	goto l
aE:
	bl = 0
	if l0 != 0 {
		goto aF
	}
	cm = bl
	cn = bl
	co = bl
aG:
	m.StepsLeft = b - 1
	Fn5484(m, cn, cm, co, 16, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	r = aq
	goto d
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fh + 1
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cm = fk
	cn = fj
	co = fi
	goto aG
au:
	aV = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3008, l1, aV, 8412721, aV, aV, aV)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto b
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if base.B2i32(ar&192 == 0)|ar&4 != 0 {
		goto q
	}
	switch cs - 1 {
	case 0:
		goto aH
	default:
	case 3:
		goto q
	}
aI:
	m.StepsLeft = b - 1
	fv = Fn5874(m, c+12, ag)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cv = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3008, l1, 0, 8703093, fv, cv, cv)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cw == 0 {
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[fy].(func(*base.Module, int32))(m, cw)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto b
av:
	fo = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if fo != 45 {
		goto J
	}
	goto aw
q:
	if ar&448 == 0 {
		goto aJ
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if cx&1024 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fG != 4 {
		goto aL
	}
	if ar&256 != 0 {
		goto aM
	}
	if ar&64 != 0 {
		goto aN
	}
	if ar&128 == 0 {
		goto e
	}
	bn = l1 + 92
	cE = bn
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if aX == 0 {
		goto aP
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if fT == 1 {
		aY = aK
		goto M
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+50)))
	if fU&64 != 0 {
		aY = aK
		goto M
	}
	m.StepsLeft = b - 1
	fV = Fn5949(m, aK, l0)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = fX
M:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+48)))
	if fY&320 != 0 {
		cE = aX
		goto aO
	}
	m.StepsLeft = b - 1
	fZ = Fn5874(m, c+12, aY)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cF = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3023, l1, 0, 8545763, fZ, cF, cF)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cG == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[f2].(func(*base.Module, int32))(m, cG)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto b
aH:
	fu = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if fu == 46 {
		goto q
	}
	goto aI
aJ:
	aW = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3008, l1, aW, 8413398, aW, aW, aW)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto b
aK:
	m.StepsLeft = b - 1
	fB = Fn5874(m, c+12, ag)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3010, l1, 0, 8705051, fB, cy, cy)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cz == 0 {
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[fE].(func(*base.Module, int32))(m, cz)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto b
aL:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8434512, 8549039)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	r = aq
	goto d
e:
	dA = 0
	hS = m.G0
	a5 = hS - 16
	m.G0 = a5
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if dB == dA {
		ax = dA
		goto m
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dC != 0 {
		a8 = dC
		goto n
	}
	m.StepsLeft = b - 1
	q = Fn5881(m, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = q
	if q != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(a5))) = 0
	a7 = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, a7, 3069, 2, a7, a7, a7, 8754450, a5)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	ax = -1
m:
	m.G0 = a5 + 16
	switch ax + 1 {
	case 0:
		r = ax
		goto d
	case 1:
		goto aR
	default:
		goto b
	}
N:
	aw = cC
	dr = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aw)))
	ds = -1
	if aj == 0 {
		a3 = ds
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if hB != 1 {
		a3 = ds
		goto r
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	switch hC - 1 {
	case 0, 20, 27, 28, 42, 43:
		goto aS
	default:
		a3 = 0
	case 2:
		goto aT
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto aU
	case 14:
		goto aV
	}
r:
	a4 = a3
s:
	if a4 == 0 {
		goto aW
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if dz != 0 {
		aw = dz
		goto O
	}
	if dr&1 != 0 {
		goto b
	}
	goto e
h:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8434512, ao)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	r = aq
	goto d
aM:
	if cx&256 == 0 {
		goto aX
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if cC == 0 {
		goto e
	}
	aj = l1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if fN == 46 {
		goto N
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+49)))
	if fO&64 != 0 {
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	if cD != 0 {
		aj = cD
		goto aY
	}
	ao = 8547002
	goto h
aX:
	m.StepsLeft = b - 1
	fI = Fn5874(m, c+12, ag)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cA = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3011, l1, 0, 8547916, fI, cA, cA)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cB == 0 {
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[fL].(func(*base.Module, int32))(m, cB)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto b
t:
	br = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if br&384 == 0 {
		goto aZ
	}
	if br&128 == 0 {
		goto P
	}
	c7 = p + 92
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c7)))
	if bs == 0 {
		goto P
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+49)))
	if gR&1 != 0 {
		c7 = bs
		goto a0
	}
	m.StepsLeft = b - 1
	gS = Fn5874(m, c+12, c8)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	c9 = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3015, l1, 0, 8605919, gS, c9, c9)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if da == 0 {
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[gV].(func(*base.Module, int32))(m, da)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto b
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if gL == 45 {
		ao = bm
		goto h
	}
	goto t
aN:
	bm = 8546950
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if p == 0 {
		ao = bm
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(p)))
	switch fP - 1 {
	case 0:
		goto a1
	default:
		ao = bm
		goto h
	case 3:
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+50)))
	if fQ&64 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	fR = Fn5949(m, p, l0)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto t
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	f4 = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if f4 == 46 {
		goto a2
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	if cL&128 == 0 {
		goto a3
	}
	if cL&1024 != 0 {
		goto a4
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cQ != 0 {
		goto a5
	}
a6:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if c1 == 0 {
		goto e
	}
	as = c1
	c2 = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if gJ&-2 == 1006 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn5951(m, l0, 3029, l1, as)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if c4 != 0 {
		as = c4
		c2 = 1
		goto Q
	}
	goto b
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cH != 0 {
		goto a8
	}
a9:
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if f6 == 0 {
		goto e
	}
	aZ = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3025, l1, aZ, 8577906, aZ, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto b
ba:
	m.StepsLeft = b - 1
	f8 = Fn5874(m, c+12, bp)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cJ = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3024, l1, 0, 8705319, f8, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cK == 0 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[gb].(func(*base.Module, int32))(m, cK)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto b
a8:
	bo = cH
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp != 0 {
		goto bc
	}
bd:
	cI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if cI != 0 {
		bo = cI
		goto bb
	}
	goto a9
bc:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+49)))
	if f5&16 != 0 {
		goto ba
	}
	goto bd
a3:
	m.StepsLeft = b - 1
	gd = Fn5874(m, c+12, aL)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cM = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3027, l1, 0, 8546806, gd, cM, cM)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cN == 0 {
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[gg].(func(*base.Module, int32))(m, cN)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto b
a4:
	m.StepsLeft = b - 1
	gi = Fn5874(m, c+12, aL)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cO = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3026, l1, 0, 8705051, gi, cO, cO)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cP == 0 {
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[gl].(func(*base.Module, int32))(m, cP)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto b
a5:
	a0 = aL
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if gn == 4 {
		goto bf
	}
bg:
	cT = 0
bh:
	aM = cT
	a1 = cQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8434512, 8542993)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	cZ = 0
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if c0 != 0 {
		aM = cZ
		a1 = c0
		goto bi
	}
	goto a6
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	if cR != 0 {
		cT = cR
		goto bh
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a0)+64))
	if cS != 0 {
		a0 = cS
		goto be
	}
	goto bg
R:
	gI = *(*int32)(unsafe.Add(a, uint32(aM)))
	cZ = gI
	goto bk
bj:
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if cU == cV {
		goto R
	}
	m.StepsLeft = b - 1
	gp = Fn5950(m, l0, cU, cV, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp == 0 {
		goto R
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bq
	gr = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	gs = Fn5874(m, c+12, gr)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	gv = Fn5874(m, c+8, gu)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	gy = Fn5874(m, c+4, gx)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3028, l1, bq, 8457558, gs, gv, gy)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cW != 0 {
		goto bl
	}
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cX != 0 {
		goto bn
	}
bo:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cY == 0 {
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[gF].(func(*base.Module, int32))(m, cY)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto b
bl:
	gB = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[gB].(func(*base.Module, int32))(m, cW)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto bm
bn:
	gD = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[gD].(func(*base.Module, int32))(m, cX)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto bo
a7:
	c3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if c3 != 0 {
		as = c3
		goto Q
	}
	if c2&1 != 0 {
		goto b
	}
	goto e
aZ:
	m.StepsLeft = b - 1
	gM = Fn5874(m, c+12, p)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	c5 = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3015, l1, 0, 8495477, gM, c5, c5)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c6 == 0 {
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[gP].(func(*base.Module, int32))(m, c6)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto b
P:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if gX != 1 {
		goto S
	}
	gY = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if gY != 46 {
		goto S
	}
	if br&2048 != 0 {
		goto bp
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if dd == 0 {
		goto e
	}
	a2 = dd
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if g4 != 1008 {
		goto br
	}
	de = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if de != 0 {
		a2 = de
		goto bq
	}
	goto e
S:
	df = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if df&64 == 0 {
		goto bs
	}
	if df&1024 != 0 {
		goto bt
	}
	bt = 8547505
	au = *(*int32)(unsafe.Add(a, uint32(at)+28))
	if au == 0 {
		ao = bt
		goto h
	}
	hg = *(*int32)(unsafe.Add(a, uint32(au)))
	switch hg - 1 {
	case 0:
		goto bu
	default:
		ao = bt
		goto h
	case 3:
		goto T
	}
bp:
	m.StepsLeft = b - 1
	gZ = Fn5874(m, c+12, p)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	db = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3016, l1, 0, 8702803, gZ, db, db)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dc == 0 {
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[g2].(func(*base.Module, int32))(m, dc)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto b
br:
	m.StepsLeft = b - 1
	Fn5951(m, l0, 3017, l1, a2)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto b
bs:
	m.StepsLeft = b - 1
	g6 = Fn5874(m, c+12, at)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dg = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3018, l1, 0, 8545822, g6, dg, dg)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dh == 0 {
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[g9].(func(*base.Module, int32))(m, dh)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto b
bt:
	m.StepsLeft = b - 1
	hb = Fn5874(m, c+12, at)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3019, l1, 0, 8705116, hb, di, di)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dj == 0 {
		goto b
	}
	he = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[he].(func(*base.Module, int32))(m, dj)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto b
T:
	if p == au {
		goto U
	}
	m.StepsLeft = b - 1
	hi = Fn5950(m, l0, p, au, 0)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi == 0 {
		goto U
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	m.StepsLeft = b - 1
	hk = Fn5874(m, c+12, p)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hm = Fn5874(m, c+8, au)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	hp = Fn5874(m, c+4, ho)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3020, l1, bu, 8704690, hk, hm, hp)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dk != 0 {
		goto bv
	}
bw:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dl != 0 {
		goto bx
	}
by:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dm == 0 {
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[hw].(func(*base.Module, int32))(m, dm)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto b
bu:
	hh = *(*int32)(unsafe.Add(a, uint32(au)+88))
	if hh == 45 {
		ao = bt
		goto h
	}
	goto T
U:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if dn == 0 {
		goto e
	}
	av = dn
	do = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(hy-1006) <= 5 {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn5951(m, l0, 3021, l1, av)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dq != 0 {
		av = dq
		do = 1
		goto V
	}
	goto b
bv:
	hs = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[hs].(func(*base.Module, int32))(m, dk)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto bw
bx:
	hu = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[hu].(func(*base.Module, int32))(m, dl)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto by
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dp != 0 {
		av = dp
		goto V
	}
	if do&1 == 0 {
		goto e
	}
	goto b
aU:
	a3 = base.B2i32(aN&-4 == 1000) | base.B2i32(uint32(aN-1006) < 3)
	goto r
aT:
	a4 = base.B2i32(uint32(aN-1000) < 9)
	goto s
aS:
	a4 = base.B2i32(uint32(aN-1006) < 6)
	goto s
aV:
	a4 = base.B2i32((aN-1006)&-3 == 0)
	goto s
aW:
	hD = m.G0
	i = hD - 32
	m.G0 = i
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dt
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dt
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	hF = Fn5831(m, i+28, l1, hE)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hI = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	du = hJ - 1000
	if uint32(du) <= 11 {
		goto bA
	}
	dv = 8466954
bB:
	m.StepsLeft = b - 1
	hL = Fn5831(m, i+24, aj, 0)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(i))) = hI
	bv = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, hH, 3013, 2, bv, bv, bv, 8754634, i)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if dw != 0 {
		goto bC
	}
bD:
	dx = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if dx != 0 {
		goto bE
	}
bF:
	m.G0 = i + 32
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if dy == 0 {
		goto b
	}
	aw = dy
	dr = 1
	goto O
bA:
	hK = *(*int32)(unsafe.Add(a, uint32(du<<2)+uint32(_consts[115])))
	dv = hK
	goto bB
bC:
	hO = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[hO].(func(*base.Module, int32))(m, dw)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto bD
bE:
	hQ = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[hQ].(func(*base.Module, int32))(m, dx)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto bF
n:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = hX
	bA = dB
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hY = Fn5819(m, bA, l1, l0)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if hY == -1 {
		ax = -1
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dH != 0 {
		bA = dH
		goto bG
	}
	dI = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(h0)+20)) = dI
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if hT == h1 {
		ax = dI
		goto m
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = h2
	goto m
bH:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bw
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = hW
	a8 = q
	goto n
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if bx == 0 {
		goto bH
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = bx
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bw
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	if aP == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bw
	dF = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	if dF != 0 {
		aO = dF
		goto bI
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bz
	a6 = bx
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = by
	aQ = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	if aQ == 0 {
		a8 = q
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bz
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)+88))
	if dG != 0 {
		a6 = dG
		goto bK
	}
	a8 = q
	goto n
aR:
	h3 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if h3 == 0 {
		goto bL
	}
bM:
	j = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if bC != 0 {
		goto bN
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bB)+96))
	if h7 == 0 {
		b2 = j
		goto W
	}
	dL = j
	e = j
	f = j
	g = j
	h = j
	B = j
	ah = d
	ai = d
	ak = d
	al = d
bO:
	dM = *(*int32)(unsafe.Add(a, uint32(bB)+96))
	if dM != 0 {
		goto bP
	}
	k = j
	l = d
	n = d
	o = d
	ay = d
	az = d
	aA = d
	aB = d
	aC = d
bQ:
	bG = 0
	if base.B2i32(B == bG)|base.B2i32(ah|ai == bG) == bG {
		goto bR
	}
bS:
	bI = 0
	if base.B2i32(e == bI)|base.B2i32(g == bI) == bI {
		goto bT
	}
bU:
	bJ = 0
	if base.B2i32(f == bJ)|base.B2i32(h == bJ) == bJ {
		goto bV
	}
bW:
	dW = 0
	if base.B2i32(B == dW)|base.B2i32(ay == dW) != 0 {
		goto u
	}
	io = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ip = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	m.StepsLeft = b - 1
	iq = Fn6001(m, io, ip)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	switch iq + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto u
	}
	dX = 0
	m.StepsLeft = b - 1
	Fn5959(m, l0, B, ay, dX, dX, 1)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if it == 0 {
		goto u
	}
	iu = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bK = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, B, iu, 8473448, bK, bK, bK)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
u:
	dY = 0
	if base.B2i32(ah == dY)|base.B2i32(az == dY) != 0 {
		goto v
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	ix = *(*int32)(unsafe.Add(a, uint32(az)+32))
	m.StepsLeft = b - 1
	iy = Fn6001(m, iw, ix)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	switch iy + 2 {
	case 0:
		goto c
	case 1:
		goto bX
	case 2:
		goto v
	default:
	}
bY:
	iB = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if iB == 0 {
		goto v
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	bM = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, ah, iC, 8473448, bM, bM, bM)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
v:
	dZ = 0
	if base.B2i32(ai == dZ)|base.B2i32(aA == dZ) != 0 {
		goto w
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	m.StepsLeft = b - 1
	iG = Fn6001(m, iE, iF)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	switch iG + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto w
	case 3:
		goto bZ
	}
b0:
	iJ = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if iJ == 0 {
		goto w
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	bN = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, ai, iK, 8473448, bN, bN, bN)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
w:
	if B != 0 {
		goto b1
	}
	aD = ay
b2:
	if aD == 0 {
		goto x
	}
	if ah != 0 {
		goto b3
	}
	a9 = az
b4:
	if a9 == 0 {
		goto X
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	iN = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	m.StepsLeft = b - 1
	iO = Fn6001(m, iM, iN)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	switch iO + 2 {
	case 0:
		goto c
	case 1:
		goto b5
	default:
	}
X:
	if ai != 0 {
		goto b6
	}
	ba = aA
b7:
	if ba == 0 {
		goto x
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	iS = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	m.StepsLeft = b - 1
	iT = Fn6001(m, iR, iS)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	switch iT + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto b8
	}
x:
	if e == 0 {
		goto y
	}
	if f == 0 {
		goto Y
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	iY = Fn6001(m, iW, iX)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	switch iY + 2 {
	case 0:
		goto c
	case 1:
		goto b9
	default:
	}
Y:
	if n == 0 {
		goto z
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	i2 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	i3 = Fn6001(m, i1, i2)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	switch i3 + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto z
	case 3:
		goto ca
	}
cb:
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if i6 == 0 {
		goto z
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bO = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, e, i7, 8473448, bO, bO, bO)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
z:
	if o == 0 {
		goto Z
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ja = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	jb = Fn6001(m, i9, ja)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	switch jb + 2 {
	case 0:
		goto c
	case 1:
		goto Z
	default:
	}
	m.StepsLeft = b - 1
	Fn5959(m, l0, e, o, -1, 0, 1)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
Z:
	if k == 0 {
		goto aa
	}
	je = *(*int32)(unsafe.Add(a, uint32(e)+32))
	jf = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	jg = Fn6001(m, je, jf)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	switch jg + 2 {
	case 0:
		goto c
	case 1:
		goto cc
	default:
	}
aa:
	if l == 0 {
		goto y
	}
	jj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	jk = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	jl = Fn6001(m, jj, jk)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	switch jl + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto y
	}
	d4 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, e, l, d4, 0, d4)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
y:
	if g == 0 {
		goto A
	}
	if h == 0 {
		goto ab
	}
	jo = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jp = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	jq = Fn6001(m, jo, jp)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	switch jq + 2 {
	case 0:
		goto c
	case 1:
		goto cd
	default:
	}
ab:
	if o == 0 {
		goto B
	}
	jt = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ju = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	jv = Fn6001(m, jt, ju)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	switch jv + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto B
	case 3:
		goto ce
	}
cf:
	jy = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if jy == 0 {
		goto B
	}
	jz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bQ = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, g, jz, 8473448, bQ, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
B:
	if n == 0 {
		goto ac
	}
	jB = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	jD = Fn6001(m, jB, jC)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	switch jD + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cg
	}
ac:
	if k == 0 {
		goto ad
	}
	jG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jH = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	jI = Fn6001(m, jG, jH)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	switch jI + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto ad
	}
	d8 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, g, k, d8, 0, d8)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
ad:
	if l == 0 {
		goto A
	}
	jL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	jN = Fn6001(m, jL, jM)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	switch jN + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto A
	}
	d9 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, g, l, d9, 0, d9)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
A:
	if h == 0 {
		goto C
	}
	if e == 0 {
		goto ae
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	jR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	jS = Fn6001(m, jQ, jR)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	switch jS + 2 {
	case 0:
		goto c
	case 1:
		goto ae
	default:
	}
	ea = 0
	m.StepsLeft = b - 1
	Fn5959(m, l0, h, e, -1, ea, ea)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
ae:
	if l == 0 {
		goto D
	}
	jV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	jW = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	jX = Fn6001(m, jV, jW)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	switch jX + 2 {
	case 0:
		goto c
	case 1:
		goto ch
	case 2:
		goto D
	default:
	}
ci:
	j0 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if j0 == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bS = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, h, j1, 8473448, bS, bS, bS)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
D:
	if n == 0 {
		goto af
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	j4 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	j5 = Fn6001(m, j3, j4)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	switch j5 + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cj
	}
af:
	if k == 0 {
		goto ag
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	j9 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	ka = Fn6001(m, j8, j9)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	switch ka + 2 {
	case 0:
		goto c
	case 1:
		goto ck
	default:
	}
ag:
	if o == 0 {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ke = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	kf = Fn6001(m, kd, ke)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	switch kf + 2 {
	case 0:
		goto c
	case 1:
		goto C
	default:
	}
	m.StepsLeft = b - 1
	Fn5959(m, l0, h, o, -1, 0, 1)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
C:
	if f == 0 {
		goto E
	}
	if g == 0 {
		goto ah
	}
	ki = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	kk = Fn6001(m, ki, kj)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	switch kk + 2 {
	case 0:
		goto c
	case 1:
		goto ah
	default:
	}
	ec = 0
	m.StepsLeft = b - 1
	Fn5959(m, l0, f, g, -1, ec, ec)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
ah:
	if k == 0 {
		goto F
	}
	kn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ko = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	kp = Fn6001(m, kn, ko)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	switch kp + 2 {
	case 0:
		goto c
	case 1:
		goto cl
	case 2:
		goto F
	default:
	}
cm:
	ks = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ks == 0 {
		goto F
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, f, kt, 8473448, bV, bV, bV)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
F:
	if n == 0 {
		goto ai
	}
	kv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kw = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	kx = Fn6001(m, kv, kw)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	switch kx + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cn
	}
ai:
	if l == 0 {
		goto aj
	}
	kA = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kB = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	kC = Fn6001(m, kA, kB)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	switch kC + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto aj
	}
	ee = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, f, l, ee, 0, ee)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
aj:
	if o == 0 {
		goto E
	}
	kF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kG = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	kH = Fn6001(m, kF, kG)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	switch kH + 2 {
	case 0:
		goto c
	case 1:
		goto E
	default:
	}
	m.StepsLeft = b - 1
	Fn5959(m, l0, f, o, -1, 0, 1)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
E:
	ef = 0
	if base.B2i32(ak == ef)|base.B2i32(aB == ef) != 0 {
		goto G
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	kL = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	m.StepsLeft = b - 1
	kM = Fn6001(m, kK, kL)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	switch kM + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto G
	case 3:
		goto co
	}
cp:
	kP = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if kP == 0 {
		goto G
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	bW = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, ak, kQ, 8473448, bW, bW, bW)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
G:
	eh = 0
	if base.B2i32(al == eh)|base.B2i32(aC == eh) != 0 {
		goto H
	}
	kS = *(*int32)(unsafe.Add(a, uint32(al)+32))
	kT = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	m.StepsLeft = b - 1
	kU = Fn6001(m, kS, kT)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	switch kU + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto H
	case 3:
		goto cq
	}
cr:
	kX = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if kX == 0 {
		goto H
	}
	kY = *(*int32)(unsafe.Add(a, uint32(al)+20))
	bX = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, al, kY, 8473448, bX, bX, bX)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
H:
	if ak != 0 {
		goto cs
	}
	bb = aB
ct:
	if bb == 0 {
		goto I
	}
	if al != 0 {
		goto cu
	}
	bc = aC
cv:
	if bc == 0 {
		goto I
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bc)+32))
	k1 = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	m.StepsLeft = b - 1
	k2 = Fn6001(m, k0, k1)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	switch k2 + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cw
	}
I:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(bB)+96))
	if ek == ej {
		ep = ej
		goto cx
	}
	el = l1 + 96
	am = dL
	bd = ek
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(be)))
	if bY&-2 == 1006 {
		aF = am
		goto k
	}
	em = el
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(em)))
	if bZ == 0 {
		goto cA
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if k5 != bY {
		em = bZ
		goto cz
	}
	if bY != 1008 {
		aF = am
		goto k
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	k7 = *(*int32)(unsafe.Add(a, uint32(be)+28))
	if k6 < k7 {
		goto cB
	}
cC:
	la = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if la == 0 {
		aF = am
		goto k
	}
	lb = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	lc = *(*int32)(unsafe.Add(a, uint32(be)+28))
	if lb == lc {
		aF = am
		goto k
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	b1 = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, ap, ld, 8473448, b1, b1, b1)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	aF = am
k:
	eo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if eo != 0 {
		am = aF
		bd = eo
		goto cy
	}
	b2 = 0
W:
	ep = b2
cx:
	if ep == -1 {
		r = -1
		goto d
	}
cD:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b4&64 != 0 {
		aR = 67108864
		goto o
	}
	if b4&128 != 0 {
		aS = b3
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if eq != 0 {
		goto cE
	}
cF:
	eu = l1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(eu)+64))
	if bf == 0 {
		aS = b3
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	if b6 == 45 {
		aS = b3
		goto p
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bf)))
	if ln != 1 {
		eu = bf
		goto cG
	}
	switch b6 - 1 {
	case 0:
		goto cH
	case 1:
		aR = 33554432
		goto o
	default:
	}
	if b6 != 46 {
		goto cI
	}
cH:
	aR = 16777216
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = aR | b4
	aS = 0
p:
	if aS == -1 {
		r = -1
		goto d
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(lo)+48))
	ev = 27
	ew = int32(uint32(bg) >> (uint(ev) % 32))
	ex = 1
	ey = ew & int32(uint32(bg)>>28) & ex
	ez = ew & int32(uint32(bg)>>21) & ex
	eA = int32(uint32(bg&134217728) >> (uint(ev) % 32))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if eB != 0 {
		goto cJ
	}
	cc = eA
	eH = ey
	eI = ez
cK:
	if eH != 0 {
		goto cL
	}
cM:
	if eI == 0 {
		goto cN
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = ls | 2097152
	if cc == 0 {
		goto i
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = lt | 134217728
i:
	goto b
bL:
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+96))
	if h5 == 0 {
		goto cD
	}
	goto bM
bN:
	bD = bC
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dJ != 0 {
		bD = dJ
		goto cO
	}
	bE = bC
	L = j
	N = j
	O = j
	P = j
	Q = j
	R = d
	S = d
	T = d
	U = d
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(V)))
	switch h6 - 1000 {
	case 0:
		goto cQ
	case 1:
		goto cR
	case 2:
		goto cS
	case 3:
		goto cT
	case 4:
		goto cU
	case 5:
		goto cV
	default:
		s = L
		t = N
		u = O
		v = P
		w = Q
		x = R
		y = S
		z = T
		A = U
	case 9:
		goto cW
	case 10:
		goto cX
	case 11:
		goto cY
	}
f:
	dK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dK != 0 {
		bE = dK
		L = s
		N = t
		O = u
		P = v
		Q = w
		R = x
		S = y
		T = z
		U = A
		goto cP
	}
	dL = bD
	e = s
	f = t
	g = u
	h = v
	B = w
	ah = x
	ai = y
	ak = z
	al = A
	goto bO
cV:
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = V
	goto f
cU:
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = V
	A = U
	goto f
cT:
	s = L
	t = N
	u = V
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto f
cS:
	s = V
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto f
cX:
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = V
	z = T
	A = U
	goto f
cR:
	s = L
	t = N
	u = O
	v = V
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto f
cQ:
	s = L
	t = V
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto f
cY:
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = V
	y = S
	z = T
	A = U
	goto f
cW:
	s = L
	t = N
	u = O
	v = P
	w = V
	x = R
	y = S
	z = T
	A = U
	goto f
bP:
	bF = dM
	W = j
	X = d
	Y = d
	Z = d
	aa = d
	ab = d
	ac = d
	ad = d
	ae = d
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(af)))
	switch h8 - 1000 {
	case 0:
		goto c0
	case 1:
		goto c1
	case 2:
		goto c2
	case 3:
		goto c3
	case 4:
		goto c4
	case 5:
		goto c5
	default:
		C = W
		D = X
		E = Y
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = ae
	case 9:
		goto c6
	case 10:
		goto c7
	case 11:
		goto c8
	}
g:
	dN = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dN != 0 {
		bF = dN
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = H
		ac = I
		ad = J
		ae = K
		goto cZ
	}
	k = C
	l = D
	n = E
	o = F
	ay = G
	az = H
	aA = I
	aB = J
	aC = K
	goto bQ
c5:
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	K = af
	goto g
c4:
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = af
	K = ae
	goto g
c3:
	C = W
	D = X
	E = Y
	F = af
	G = aa
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
c2:
	C = W
	D = X
	E = af
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
c7:
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = af
	J = ad
	K = ae
	goto g
c1:
	C = W
	D = af
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
c0:
	C = af
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
c8:
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = af
	I = ac
	J = ad
	K = ae
	goto g
c6:
	C = W
	D = X
	E = Y
	F = Z
	G = af
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
bR:
	h9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bH = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, B, h9, 8487352, bH, bH, bH)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto bS
bT:
	ib = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(e)))
	dO = ic - 1000
	if uint32(dO) <= 11 {
		goto c9
	}
	dP = 8466954
da:
	ie = *(*int32)(unsafe.Add(a, uint32(g)))
	dQ = ie - 1000
	if uint32(dQ) <= 11 {
		goto db
	}
	dR = 8466954
dc:
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, e, ib, 8487270, dP, dR, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto bU
c9:
	id = *(*int32)(unsafe.Add(a, uint32(dO<<2)+uint32(_consts[115])))
	dP = id
	goto da
db:
	ig = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[115])))
	dR = ig
	goto dc
bV:
	ii = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(f)))
	dS = ij - 1000
	if uint32(dS) <= 11 {
		goto dd
	}
	dT = 8466954
de:
	il = *(*int32)(unsafe.Add(a, uint32(h)))
	dU = il - 1000
	if uint32(dU) <= 11 {
		goto df
	}
	dV = 8466954
dg:
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, f, ii, 8487270, dT, dV, 0)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto bW
dd:
	ik = *(*int32)(unsafe.Add(a, uint32(dS<<2)+uint32(_consts[115])))
	dT = ik
	goto de
df:
	im = *(*int32)(unsafe.Add(a, uint32(dU<<2)+uint32(_consts[115])))
	dV = im
	goto dg
ak:
	b2 = -1
	goto W
c:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8434455, 8588596)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto ak
bX:
	bL = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, ah, az, bL, bL, bL)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto bY
bZ:
	d0 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, ai, aA, -1, d0, d0)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto b0
b1:
	aD = B
	goto b2
b3:
	a9 = ah
	goto b4
b5:
	d1 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, aD, a9, d1, d1, 0)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto X
b6:
	ba = ai
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5959(m, l0, aD, ba, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto x
b9:
	d2 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, e, f, d2, d2, 0)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto Y
ca:
	d3 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, e, n, -1, d3, d3)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto cb
cc:
	bP = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, e, k, bP, bP, bP)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto aa
cd:
	d5 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, g, h, d5, d5, 0)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto ab
ce:
	d6 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, g, o, -1, d6, d6)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	goto cf
cg:
	d7 = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, g, n, -1, d7, d7)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto ac
ch:
	bR = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, h, l, bR, bR, bR)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto ci
cj:
	eb = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, h, n, -1, eb, eb)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto af
ck:
	bT = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, h, k, bT, bT, bT)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto ag
cl:
	bU = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, f, k, bU, bU, bU)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto cm
cn:
	ed = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, f, n, -1, ed, ed)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto ai
co:
	eg = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, ak, aB, -1, eg, eg)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto cp
cq:
	ei = 1
	m.StepsLeft = b - 1
	Fn5959(m, l0, al, aC, -1, ei, ei)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto cr
cs:
	bb = ak
	goto ct
cu:
	bc = al
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn5959(m, l0, bc, bb, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto I
cA:
	lf = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	aE = m.T0[lf].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if aE == 0 {
		goto dh
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	li = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = li
	if am == en {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE
dj:
	aF = aE
	goto k
cB:
	k8 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	b0 = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1717, ap, k8, 8547387, b0, b0, b0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto cC
dh:
	m.StepsLeft = b - 1
	Fn5922(m, l0)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto ak
di:
	*(*int32)(unsafe.Add(a, uint32(el))) = aE
	goto dj
cE:
	b5 = eq
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(er)))
	if lk == 1008 {
		goto dl
	}
	et = *(*int32)(unsafe.Add(a, uint32(b5)))
	if et != 0 {
		b5 = et
		goto dk
	}
	goto cF
dl:
	ll = *(*int32)(unsafe.Add(a, uint32(er)+28))
	es = ll - 1
	if 3 <= uint32(es) {
		aS = -1
		goto p
	}
	lm = *(*int32)(unsafe.Add(a, uint32(es<<2)+uint32(_consts[116])))
	aR = lm
	goto o
cI:
	aR = 67108864
	goto o
cJ:
	b7 = eB
	eC = eA
	b8 = ey
	bh = ez
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b7)))
	switch lp - 1006 {
	case 0:
		eD = bh
		goto al
	case 1:
		goto dn
	case 2:
		b9 = eC
		ca = b8
		cb = bh
		goto do
	default:
		eE = b8
		eF = bh
	}
dp:
	b9 = 1
	ca = eE
	cb = eF
do:
	eG = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if eG != 0 {
		b7 = eG
		eC = b9
		b8 = ca
		bh = cb
		goto dm
	}
	cc = b9
	eH = ca
	eI = cb
	goto cK
al:
	eE = 1
	eF = eD
	goto dp
dn:
	eD = 1
	goto al
cL:
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = lq | 268435456
	goto cM
am:
	if eM == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cd | 136314880
	goto i
dq:
	eK = l1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(eK)+64))
	eL = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	if eL == 46 {
		goto i
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+49)))
	if lu&64 == 0 {
		eK = ce
		goto dr
	}
	eM = eL
	goto am
cN:
	if cc == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cd | 134217728
	if cd&256 == 0 {
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eJ == 46 {
		goto i
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if lr&64 != 0 {
		eM = eJ
		goto am
	}
	goto dq
ax:
	r = 0
	goto d
}
func Fn5879(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, e1, y, e2, cb, g, e3, cc, e4, e5, e6, e7, aX, e8, e9, cd int32
	var Q, fa, fb, fc, fd, fe, ff, fg, fh, i, ce, cf, fi, am, cg, ch int32
	var fj, fk, fl, fm, ci, fn, fo, fp, fq, fr, an, cj, aY, fs, ft, fu int32
	var fv, fw, ck, fx, fy, fz, fA, ao, R, fB, cl, fC, ap, aZ, fD, cm int32
	var S, fE, fF, cn, fG, fH, a0, co, cp, T, cq, fI, cr, fJ, fK, fL int32
	var fM, cs, fN, ct, fO, fP, fQ, aq, q, ar, cu, fR, fS, fT, fU, cv int32
	var fV, fW, fX, cw, fY, fZ, f0, f1, cx, f2, f3, f4, f5, as, f6, at int32
	var f7, cy, U, f8, cz, f9, ga, r, gb, gc, gd, cA, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, cB, gq, a1, gr, gs, gt, gu, a2, gv int32
	var gw, gx, gy, a3, gz, gA, p, au, gB, cC, cD, gC, gD, cE, cF, cG int32
	var cH, gE, gF, gG, cI, gH, a4, gI, gJ, gK, cJ, av, gL, gM, gN, cK int32
	var gO, z, I, a5, cL, cM, gP, a6, gQ, cN, cO, A, gR, a7, V, gS int32
	var a8, cP, gT, cQ, cR, B, gU, a9, W, gV, gW, cS, aw, gX, gY, gZ int32
	var cT, g0, g1, cU, g2, g3, ax, g4, g5, g6, g7, J, g8, g9, ha, hb int32
	var hc, s, o, cV, hd, he, hf, hg, hh, cW, hi, hj, hk, cX, hl, cY int32
	var X, hm, hn, cZ, ba, c0, bb, ho, hp, hq, Y, hr, ay, hs, k, Z int32
	var c1, ht, c2, c3, c4, c5, bc, hu, hv, bd, hw, hx, be, c6, az, hy int32
	var c7, hz, hA, bf, hB, K, bg, hC, bh, c8, hD, c9, hE, bi, da, db int32
	var hF, hG, hH, dc, hI, dd, hJ, bj, de, hK, df, hL, hM, hN, dg, hO int32
	var aa, hP, l, ab, dh, hQ, di, bk, hR, hS, bl, hT, hU, bm, dj, aA int32
	var hV, aB, hW, ac, dk, hX, ad, aC, hY, dl, hZ, h0, h1, h2, h3, t int32
	var c, dm, h4, d, dn, C, bn, do, dp, h5, h6, bo, dq, bp, h7, h8 int32
	var dr, ds, bq, dt, h9, ia, du, ib, ic, br, aD, id, bs, ie, dv, ig int32
	var ae, ih, bt, ii, ij, ik, il, dw, dx, dy, im, in, io, dz, D, n int32
	var dA, ip, bu, iq, bv, ir, dB, is, dC, dD, dE, dF, bw, bx, dG, it int32
	var dH, aE, aF, by, dI, dJ, af, ag, bz, bA, dK, iu, iv, iw, bB, ix int32
	var iy, dL, bC, dM, iz, iA, iB, bD, bE, iC, dN, dO, iD, bF, iE, bG int32
	var dP, iF, iG, bH, iH, iI, iJ, dQ, dR, bI, iK, bJ, dS, iL, iM, iN int32
	var bK, iO, iP, dT, bL, dU, iQ, iR, bM, iS, iT, j, bN, iU, iV, iW int32
	var dV, ah, iX, e, u, dW, v, aG, bO, ai, aH, aj, w, dX, dY, dZ int32
	var L, aI, iY, bP, iZ, d0, bQ, i0, d1, i1, i2, i3, d2, i4, i5, bR int32
	var i6, d3, i7, i8, i9, E, d4, d5, bS, ja, d6, d7, jb, bT, bU, d8 int32
	var d9, N, jc, ea, bV, jd, je, eb, ec, jf, jg, ed, ee, jh, ji, ef int32
	var eg, jj, eh, bW, ei, ej, ek, aJ, el, bX, em, en, jk, jl, bY, jm int32
	var eo, jn, jo, ep, x, jp, jq, eq, er, bZ, jr, es, et, js, b0, b1 int32
	var eu, O, jt, ev, b2, ju, jv, ew, ex, jw, jx, ey, ez, jy, jz, eA int32
	var eB, jA, eC, F, aK, eD, f, eE, jB, jC, jD, eF, jE, b3, jF, jG int32
	var eG, eH, jH, jI, aL, eI, aM, jJ, jK, jL, aN, jM, jN, jO, aO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, P, jX, jY, jZ, j0, eJ, j1, eK, eL int32
	var j2, j3, j4, j5, j6, j7, eM, j8, eN, j9, ka, eO, kb, kc, aP, b4 int32
	var kd, eP, ke, kf, ak, aQ, kg, kh, aR, b5, ki, eQ, kj, kk, al, aS int32
	var kl, km, aT, kn, aU, ko, kp, h, kq, kr, ks, eR, kt, ku, b6, eS int32
	var eT, b7, kv, eU, kw, kx, b8, eV, eW, b9, ky, ca, kz, kA, eX, kB int32
	var kC, aV, eY, kD, kE, kF, eZ, kG, kH, aW, e0, kI, kJ, kK, kL, kM int32
	var G int32
	_, _ = ff, gg
	H = 0
	e1 = m.G0
	y = e1 - 16
	m.G0 = y
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e2 == 1 {
		G = H
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cb&4194304 != 0 {
		G = H
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cb | 4194304
	cc = 0
	if g == cc {
		goto at
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	if fd == 1 {
		goto B
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+50)))
	if fe&64 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ff = Fn5949(m, g, l0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
B:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+50)))
	if fh&128 != 0 {
		G = H
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	switch cf - 4 {
	case 0, 2:
		goto au
	default:
	}
	if ce == 5 {
		goto m
	}
	fi = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if fi == 45 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if ch == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	fj = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fl = Fn5036(m, fj, ch)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ci = Fn5036(m, fl, 8388869)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if am == 0 {
		eZ = ci
		goto C
	}
	m.StepsLeft = b - 1
	fo = Fn5036(m, ci, am)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aW = fo
aw:
	e0 = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3076, l1, cg, 8548162, aW, e0, e0)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if aW == 0 {
		goto f
	}
	kJ = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kJ].(func(*base.Module, int32))(m, aW)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
f:
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = kL | 8388608
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = kM
h:
	m.G0 = y + 16
	m.StepsLeft = b
	return G
C:
	m.StepsLeft = b - 1
	kG = Fn5036(m, eZ, 8695286)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	aW = kG
	goto aw
D:
	eY = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3076, l1, cc, 8548044, aV, eY, eY)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if aV == 0 {
		goto f
	}
	kE = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kE].(func(*base.Module, int32))(m, aV)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto f
E:
	m.StepsLeft = b - 1
	kB = Fn5036(m, eX, 8695286)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	aV = kB
	goto D
F:
	if ca == 0 {
		goto f
	}
	kz = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kz].(func(*base.Module, int32))(m, ca)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto f
G:
	b9 = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3076, l1, b9, 8542030, eW, b9, b9)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	ca = eV
	goto F
H:
	eV = b8
	eW = b8
	goto G
I:
	m.StepsLeft = b - 1
	kw = Fn5036(m, eU, 8695286)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	b8 = kw
	goto H
J:
	b7 = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3076, l1, b7, 8545608, eT, b7, b7)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	ca = eS
	goto F
K:
	eS = b6
	eT = b6
	goto J
L:
	m.StepsLeft = b - 1
	kt = Fn5036(m, eR, 8695286)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	b6 = kt
	goto K
b:
	ks = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = ks | 8388608
	G = -1
	goto h
at:
	m.StepsLeft = b - 1
	e4 = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e6 = Fn5036(m, e4, 8549022)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn5036(m, e6, 8756649)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch e9 - 1 {
	case 0:
		goto ax
	case 1:
		cd = 1818
		goto M
	default:
	}
ay:
	if aX == 0 {
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[fb].(func(*base.Module, int32))(m, aX)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
M:
	Q = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, cd, Q, Q, aX, 8548613, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto ay
ax:
	cd = 3069
	goto M
e:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if J == 0 {
		goto az
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if g9 == 1 {
		goto N
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(J)+50)))
	if ha&64 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	hb = Fn5949(m, J, l0)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if hb == -1 {
		goto b
	}
N:
	s = *(*int32)(unsafe.Add(a, uint32(J)+116))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if o == 0 {
		goto aA
	}
	cV = l1 + 84
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if hd&4 != 0 {
		goto aB
	}
	cW = 0
	m.StepsLeft = b - 1
	hi = Fn5875(m, l0, l1, cV, o, cW)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi != -1 {
		X = cW
		goto t
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8449003, 8448449)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a5&4 != 0 {
		goto aC
	}
	cL = 1
	cM = a5 & cL
	gP = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if gP == cL {
		goto aD
	}
	if cM != 0 {
		goto aE
	}
aF:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a6 == 0 {
		goto O
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if gQ != 8 {
		goto O
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cO - 2 {
	case 0, 19, 20, 21, 22:
		goto aG
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		a7 = cN
		goto P
	case 2, 3, 12:
		A = 36
		goto j
	case 4, 5, 6:
		goto aH
	case 13:
		goto aI
	case 14:
		goto aJ
	case 15, 23:
		goto aK
	case 24:
		goto aL
	default:
	}
	if cO != 2000 {
		a7 = cN
		goto P
	}
aL:
	A = 20
j:
	gR = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	a7 = gR
P:
	V = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 3091, a7, V, 8440934, V, V, V, V)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto e
Q:
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cJ = 1
	m.StepsLeft = b - 1
	av = Fn5938(m, l0, gK, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	cK = Fn5942(m, l0, gM, 6, gN)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cK
	if cK == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = av
	z = av
	I = 1
	goto i
aM:
	a4 = 0
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3069, l1, a4, 8545861, gI, a4, a4)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto b
aN:
	cI = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3076, l1, cg, 8548162, am, cI, cI)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto f
m:
	if cf == 4 {
		goto aO
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if p != 0 {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cG&1 != 0 {
		goto Q
	}
	cH = cG
aQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 1
	if cH&4 != 0 {
		goto e
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = gG
	goto e
au:
	switch ce - 1 {
	case 0:
		goto aR
	default:
	case 3:
		goto R
	}
aS:
	fA = *(*int32)(unsafe.Add(a, uint32(i)+52))
	switch fA - 3 {
	case 0:
		goto aT
	case 1, 3:
		goto aU
	default:
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aq = fQ
u:
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if aq&4 != 0 {
		goto aV
	}
	if ar == 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	fY = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f0 = Fn5036(m, fY, ar)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cx = Fn5036(m, f0, 8388869)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if q == 0 {
		eR = cx
		goto L
	}
	m.StepsLeft = b - 1
	f3 = Fn5036(m, cx, q)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	b6 = f3
	goto K
av:
	if am != 0 {
		goto aN
	}
	eZ = 0
	goto C
R:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if fr&2 != 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if cj == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	ft = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fv = Fn5036(m, ft, cj)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ck = Fn5036(m, fv, 8388869)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if an == 0 {
		eX = ck
		goto E
	}
	m.StepsLeft = b - 1
	fy = Fn5036(m, ck, an)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	aV = fy
	goto D
aR:
	fq = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if fq == 45 {
		goto aS
	}
	goto R
aX:
	if an == 0 {
		goto aY
	}
	aY = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3076, l1, aY, 8548044, an, aY, aY)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto f
aY:
	eX = 0
	goto E
aU:
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if f5 == 0 {
		goto aM
	}
	goto m
aT:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ao&4 == 0 {
		aq = ao
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if R == 0 {
		goto v
	}
	fB = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if fB == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if cl == 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 2 < uint32(fC-6) {
		aq = ao
		goto u
	}
	ap = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aZ == 0 {
		T = ap
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if fD == 0 {
		T = ap
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if cm == 0 {
		T = ap
		goto n
	}
	S = cm
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cn = fF - 2
	if base.B2i32(cn == 0)|base.B2i32(cn == 12) != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	fH = Fn5954(m, S)
	a = m.M
	b = m.StepsLeft
	a0 = base.B2i32(fH == 0)
a1:
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if co == 7 {
		goto a2
	}
	if a0 == 0 {
		goto S
	}
	T = 0
n:
	cq = T
a3:
	if cq == 0 {
		aq = ao
		goto u
	}
v:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if fI != 0 {
		goto m
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cr
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+112))
	fK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	fL = Fn5829(m, y+12, fJ, fK)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cs = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3076, l1, cr, 8545476, fL, cs, cs)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ct == 0 {
		goto f
	}
	fO = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[fO].(func(*base.Module, int32))(m, ct)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto f
a4:
	cq = base.B2i32(co != 7)
	goto a3
a0:
	fG = *(*int32)(unsafe.Add(a, uint32(S)+16))
	a0 = base.B2i32(fG != 0)
	goto a1
S:
	cp = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if cp != 0 {
		S = cp
		goto aZ
	}
	goto a4
a2:
	if a0 == 0 {
		T = ap
		goto n
	}
	goto S
aV:
	if ar == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	fR = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fT = Fn5036(m, fR, ar)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cv = Fn5036(m, fT, 8388869)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if q == 0 {
		eU = cv
		goto I
	}
	m.StepsLeft = b - 1
	fW = Fn5036(m, cv, q)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	b8 = fW
	goto H
a5:
	cu = 0
	if q != 0 {
		eV = cu
		eW = q
		goto G
	}
	eU = cu
	goto I
aW:
	cw = 0
	if q != 0 {
		eS = cw
		eT = q
		goto J
	}
	eR = cw
	goto L
aO:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if as != 5 {
		goto a6
	}
a7:
	at = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if at == 0 {
		goto T
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if f7&4 == 0 {
		goto T
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cy != 0 {
		goto a8
	}
	U = at
a9:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cz = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	r = Fn5925(m, l0, f8, 4, cz, f9, ga, cz)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = gd
	*(*int32)(unsafe.Add(a, uint32(r))) = 4
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = r
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = cA
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = cA
	ge = *(*int32)(unsafe.Add(a, uint32(U)))
	if ge == 1 {
		goto U
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(U)+50)))
	if gf&64 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	gg = Fn5949(m, U, l0)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
U:
	m.StepsLeft = b - 1
	gi = Fn5876(m, l0, r)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	gk = Fn5878(m, l0, r)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	switch gk + 1 {
	case 0:
		goto b
	case 1:
		goto e
	default:
		goto f
	}
o:
	switch as - 1 {
	case 0:
		goto ba
	default:
	case 3:
		goto V
	}
W:
	a3 = 0
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3069, l1, a3, 8542676, gz, a3, a3)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto b
a6:
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if f6 != 45 {
		goto o
	}
	goto a7
T:
	if as != 5 {
		goto bb
	}
bc:
	gn = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if gn != 3 {
		goto X
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if gp&4 == 0 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cB != 0 {
		goto bd
	}
be:
	a1 = 0
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3069, l1, a1, 8701195, gr, a1, a1)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	U = cy
	goto a9
bb:
	gm = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if gm != 45 {
		goto o
	}
	goto bc
X:
	if as != 5 {
		goto bf
	}
bg:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if gu&2 == 0 {
		goto o
	}
	if at == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = at
	goto e
bd:
	gq = *(*int32)(unsafe.Add(a, uint32(cB)+64))
	if gq != 0 {
		goto e
	}
	goto be
bf:
	gt = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if gt != 45 {
		goto o
	}
	goto bg
bh:
	a2 = 0
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3069, l1, a2, 8545934, gv, a2, a2)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto b
V:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if gy&2 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = g
	goto e
ba:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if gx == 45 {
		goto W
	}
	goto V
aP:
	au = 0
	gB = *(*int32)(unsafe.Add(a, uint32(p)))
	if gB != 25 {
		z = p
		I = au
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	switch cD - 6 {
	case 0, 2:
	case 1:
		goto bi
	default:
		z = p
		I = au
		goto i
	}
bj:
	gD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if gD != 0 {
		z = p
		I = au
		goto i
	}
	cE = 1
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cF&cE == 0 {
		cH = cF
		goto aQ
	}
	if cD == 6 {
		z = p
		I = cE
		goto i
	}
	goto Q
bi:
	gC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if gC != 0 {
		z = p
		I = au
		goto i
	}
	goto bj
aC:
	if a5&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 3
	goto e
aD:
	if cM == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 3
	goto e
aE:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 3
	goto aF
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if a8 == 0 {
		goto Y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if cP == 0 {
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if gT != 8 {
		goto Z
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cR - 2 {
	case 0, 19, 20, 21, 22:
		goto bk
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		a9 = cQ
		goto aa
	case 2, 3, 12:
		B = 36
		goto k
	case 4, 5, 6:
		goto bl
	case 13:
		goto bm
	case 14:
		goto bn
	case 15, 23:
		goto bo
	case 24:
		goto bp
	default:
	}
	if cR != 2000 {
		a9 = cQ
		goto aa
	}
bp:
	B = 20
k:
	gU = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	a9 = gU
aa:
	W = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 3091, a9, W, 8440675, W, W, W, W)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto e
aJ:
	A = 32
	goto j
aH:
	A = 16
	goto j
aK:
	A = 24
	goto j
aG:
	A = 12
	goto j
aI:
	A = 52
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a8
	goto e
Z:
	if I != 0 {
		goto Y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cS = 1
	m.StepsLeft = b - 1
	aw = Fn5938(m, l0, gW, cS, cS)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	cT = Fn5942(m, l0, gY, 6, gZ)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cT
	if cT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aw
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	g2 = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	m.StepsLeft = b - 1
	ax = Fn5938(m, l0, g1, g2, g3)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(g5)+12)) = ax
	if ax == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = z
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = g7
	goto e
bn:
	B = 32
	goto k
bl:
	B = 16
	goto k
bo:
	B = 24
	goto k
bk:
	B = 12
	goto k
bm:
	B = 52
	goto k
az:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8449003, 8547217)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto b
t:
	if s == 0 {
		ad = o
		goto w
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if hm&4 == 0 {
		goto bq
	}
	if o != 0 {
		goto br
	}
	bf = 0
bs:
	hB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if hB <= 0 {
		ad = o
		goto w
	}
	K = o
	bg = H
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(s)))
	bh = *(*int32)(unsafe.Add(a, uint32(hC+bg<<2)))
	if X == 0 {
		goto ab
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if c8 <= 0 {
		goto ab
	}
	hD = *(*int32)(unsafe.Add(a, uint32(X)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	bi = hD
	da = c8
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(bi)))
	hF = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if hF == hE {
		goto bv
	}
bw:
	dc = da - 1
	if dc != 0 {
		bi = bi + 4
		da = dc
		goto bu
	}
ab:
	if base.B2i32(bf <= 0) == 0 {
		goto bx
	}
by:
	if K == 0 {
		goto bz
	}
	l = K
bA:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dh < ab {
		goto bB
	}
	if ab <= 0 {
		goto bC
	}
	if 536870911 < uint32(ab) {
		goto ac
	}
	di = 1
	bk = int32(uint32(ab+di)>>(uint(di)%32)) + ab
bD:
	hR = *(*int32)(unsafe.Add(a, uint32(l)))
	hS = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	bl = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, hR, bk<<2)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if bl == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = hU
	dj = bl
bE:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bm + 1
	*(*int32)(unsafe.Add(a, uint32(dj+bm<<2))) = bh
	ac = l
x:
	dk = bg + 1
	hX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dk < hX {
		K = ac
		bg = dk
		goto bt
	}
	ad = ac
w:
	if ad == 0 {
		goto ad
	}
	aC = ad
bF:
	hY = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if hY != 0 {
		goto ad
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dl != 0 {
		goto bG
	}
bH:
	h1 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[h1].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
ad:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if h3&2 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if t == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = t
c:
	iT = m.G0
	j = iT - 16
	m.G0 = j
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bN == 0 {
		goto y
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bN)))
	switch iU - 1 {
	case 0:
		goto bJ
	default:
	case 3:
		goto ae
	}
y:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if e == 0 {
		goto af
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u < 2 {
		goto af
	}
	dW = u << 2
	v = u
	aG = dW
	bO = dW - 8
	ai = u - 1
	aH = 0 - u
	aj = H
	w = H
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = aj - u
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	dZ = 1
	L = v - dZ
	aI = *(*int32)(unsafe.Add(a, uint32(dY+L<<2)))
	if v == dZ {
		goto bL
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	d0 = ai
	bQ = dY + bO
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if iZ != i1 {
		goto ag
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bP)+56))
	i3 = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if i2 != i3 {
		goto ag
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d2
	m.StepsLeft = b - 1
	i4 = Fn5864(m, j+12, aI)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bR = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 3087, d2, l1, 8457424, i4, bR, bR, bR)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if d3 != 0 {
		goto bN
	}
bO:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if i9 == 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E < v {
		goto ah
	}
	if v == E {
		bW = L
		goto ai
	}
	if (E+dX)&3 != 0 {
		goto bP
	}
	bU = L
bQ:
	d8 = E - 1
	if 4294967292 < uint32(u-(E+aj)) {
		bW = d8
		goto ai
	}
	d9 = bU ^ -1 + E
	N = bU << 2
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e)))
	ea = jc + N
	bV = 4
	jd = *(*int32)(unsafe.Add(a, uint32(ea+bV)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = jd
	je = *(*int32)(unsafe.Add(a, uint32(e)))
	eb = je + N
	ec = 8
	jf = *(*int32)(unsafe.Add(a, uint32(eb+ec)))
	*(*int32)(unsafe.Add(a, uint32(eb+bV))) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = jg + N
	ee = 12
	jh = *(*int32)(unsafe.Add(a, uint32(ed+ee)))
	*(*int32)(unsafe.Add(a, uint32(ed+ec))) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(e)))
	ef = ji + N
	eg = 16
	jj = *(*int32)(unsafe.Add(a, uint32(ef+eg)))
	*(*int32)(unsafe.Add(a, uint32(ef+ee))) = jj
	eh = d9 - bV
	if eh != 0 {
		d9 = eh
		N = N + eg
		goto bR
	}
	bW = d8
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bW
	F = w
l:
	aK = 1
	eD = 4
	if aK < v {
		v = L
		aG = aG - eD
		bO = bO - eD
		ai = ai - aK
		aH = aH + aK
		aj = aj + aK
		w = F
		goto bK
	}
af:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if jB&2 != 0 {
		goto bS
	}
	if eE == 5 {
		goto aj
	}
	jK = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if jK == 45 {
		goto aj
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1787, jL, l1, 8545726, aN, aN, aN, aN)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
g:
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = kp
d:
	m.G0 = j + 16
	switch h + 1 {
	case 0:
		goto b
	case 1:
		goto bT
	default:
		goto f
	}
aA:
	X = 0
	goto t
bU:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hl = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if hl != 0 {
		goto bV
	}
	cY = 0
bW:
	X = cY
	goto t
aB:
	he = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	m.StepsLeft = b - 1
	hf = Fn5875(m, l0, l1, cV, o, he)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != -1 {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8449003, 8448449)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto b
bV:
	cY = cX
	goto bW
bq:
	hn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if hn <= 0 {
		ad = o
		goto w
	}
	cZ = 0
	ba = cZ
	c0 = cZ
	bb = o
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(s)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho+ba)))
	if bb == 0 {
		goto bY
	}
	k = bb
bZ:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c1 < Z {
		goto b0
	}
	if Z <= 0 {
		goto b1
	}
	if 536870911 < uint32(Z) {
		goto ak
	}
	c5 = 1
	bc = int32(uint32(Z+c5)>>(uint(c5)%32)) + Z
b2:
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	hv = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	bd = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, hu, bc<<2)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if bd == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	hx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = hx
	c6 = bd
b3:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = be + 1
	*(*int32)(unsafe.Add(a, uint32(c6+be<<2))) = hp
b4:
	c7 = c0 + 1
	hz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c7 < hz {
		ba = ba + 4
		c0 = c7
		bb = k
		goto bX
	}
	aC = k
	goto bF
bY:
	hq = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	Y = m.T0[hq].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if Y != 0 {
		*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(Y))) = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+116)) = Y
		k = Y
		goto bZ
	}
	ay = 0
	m.StepsLeft = b - 1
	Fn5484(m, ay, ay, ay, 16, ay)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
	goto b
ak:
	az = 0
	m.StepsLeft = b - 1
	Fn5484(m, az, az, az, 16, az)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto b4
b0:
	ht = *(*int32)(unsafe.Add(a, uint32(k)))
	be = c1
	c6 = ht
	goto b3
b1:
	c2 = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c3 <= c2 {
		goto b5
	}
	c4 = c3
b6:
	bc = c4
	goto b2
b5:
	c4 = c2
	goto b6
br:
	hA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = hA
	goto bs
bv:
	hG = *(*int32)(unsafe.Add(a, uint32(c9)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if hG == hH {
		ac = K
		goto x
	}
	goto bw
bx:
	hI = *(*int32)(unsafe.Add(a, uint32(K)))
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	bj = hI
	de = bf
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bj)))
	df = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if hL == hJ {
		goto b8
	}
b9:
	dg = de - 1
	if dg != 0 {
		bj = bj + 4
		de = dg
		goto b7
	}
	goto by
b8:
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+56))
	hN = *(*int32)(unsafe.Add(a, uint32(df)+56))
	if hM == hN {
		ac = K
		goto x
	}
	goto b9
ac:
	aB = 0
	m.StepsLeft = b - 1
	Fn5484(m, aB, aB, aB, 16, aB)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	ac = l
	goto x
ca:
	aA = 0
	m.StepsLeft = b - 1
	Fn5484(m, aA, aA, aA, 16, aA)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
	goto b
bz:
	hO = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	aa = m.T0[hO].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if aa == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = aa
	l = aa
	goto bA
bB:
	hQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = dh
	dj = hQ
	goto bE
bC:
	bk = 2
	goto bD
bG:
	hZ = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[hZ].(func(*base.Module, int32))(m, dl)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bH
bI:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if dm == h4 {
		goto cb
	}
	if dm != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	ds = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ds != 0 {
		goto cc
	}
cd:
	du = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if du == 0 {
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[ib].(func(*base.Module, int32))(m, du)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto c
p:
	br = 0
	if base.B2i32(d == br)|base.B2i32(C == br) == br {
		goto ce
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)+36))
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n == 0 {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if D == 0 {
		goto al
	}
	ip = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dA == ip {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto c
cb:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dn = 0
	C = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if base.B2i32(d == dn) == base.B2i32(C != dn) {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	do = 0
	dp = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if base.B2i32(bn == do) == base.B2i32(dp != do) {
		goto p
	}
	if bn != 0 {
		goto cf
	}
cg:
	if d == 0 {
		goto c
	}
	bo = d
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = t + 32
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(dq)))
	if bp == 0 {
		goto p
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if h7 != h8 {
		dq = bp
		goto ci
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dr != 0 {
		bo = dr
		goto ch
	}
	goto c
cf:
	h5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if h5 != h6 {
		goto p
	}
	goto cg
cc:
	bq = ds
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bq)))
	h9 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[h9].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if dt != 0 {
		bq = dt
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto cd
ce:
	aD = C
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bs = d
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if id == ie {
		goto cm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dv != 0 {
		bs = dv
		goto cl
	}
	ig = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	ae = m.T0[ig].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ae == 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = in
	io = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = io
cm:
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dz != 0 {
		aD = dz
		goto ck
	}
	goto c
cn:
	bt = 0
	if l0 != 0 {
		goto co
	}
	dw = bt
	dx = bt
	dy = bt
cp:
	m.StepsLeft = b - 1
	Fn5484(m, dx, dw, dy, 16, 0)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto b
co:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ii + 1
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	il = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dw = il
	dx = ik
	dy = ij
	goto cp
am:
	bI = dR
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if iK == 0 {
		goto cr
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dT != 0 {
		bI = dT
		goto cq
	}
	if n != 0 {
		goto c
	}
	if d != 0 {
		goto cs
	}
ct:
	m.StepsLeft = b - 1
	bM = Fn5947(m, l0)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bM
	if bM == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 0
	goto c
cu:
	if d != 0 {
		goto cv
	}
	dQ = C
cw:
	dR = dQ
	goto am
an:
	dE = 0
	dF = dE
	bw = dE
	bx = dC
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if dG == 0 {
		goto cy
	}
	it = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if dG == it {
		goto cz
	}
	dH = bw
cA:
	aE = dF
	aF = dH
cB:
	by = 0
	if base.B2i32(aF == by)|base.B2i32(aE == by) == by {
		goto cC
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dJ != 0 {
		dF = aE
		bw = aF
		bx = dJ
		goto cx
	}
	af = aE
	ag = aF
cD:
	bz = 0
	if base.B2i32(ag == bz)|base.B2i32(af == bz) == bz {
		goto cE
	}
	dL = 0
	if base.B2i32(ag == dL)|af == dL {
		goto cF
	}
	dO = 0
	if ag|base.B2i32(af == dO) == dO {
		goto cG
	}
	if af|(ag|n) != 0 {
		goto c
	}
	if d != 0 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	bH = Fn5947(m, l0)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bH
	if bH == 0 {
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(t)+36))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = iJ
	goto c
ao:
	dC = d
	dD = D
	goto an
cJ:
	if d == 0 {
		dC = C
		dD = n
		goto an
	}
	goto ao
z:
	bu = 0
	if base.B2i32(D == bu)|base.B2i32(d == bu) == bu {
		goto cK
	}
cL:
	bv = 0
	if base.B2i32(n == bv)|base.B2i32(C == bv) == bv {
		goto cM
	}
cN:
	dB = 0
	if base.B2i32(D == dB)|base.B2i32(d == dB) != 0 {
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if is == 0 {
		dR = d
		goto am
	}
	goto c
al:
	if C == 0 {
		goto z
	}
	if dA != 0 {
		goto cJ
	}
	goto z
cK:
	iq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if iq != 0 {
		goto ao
	}
	goto cL
cM:
	ir = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ir == 0 {
		goto cu
	}
	goto cN
cy:
	aE = 1
	aF = bw
	goto cB
cz:
	dH = 1
	goto cA
cC:
	dI = 1
	af = dI
	ag = dI
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	if d != 0 {
		goto cO
	}
	bB = n
cP:
	if bB == 0 {
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[ix].(func(*base.Module, int32))(m, bB)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto c
cO:
	bA = d
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	iu = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[iu].(func(*base.Module, int32))(m, bA)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if dK != 0 {
		bA = dK
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	iw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bB = iw
	goto cP
cF:
	if d != 0 {
		goto cR
	}
	bD = n
cS:
	if bD == 0 {
		goto cT
	}
	dN = bD
cU:
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = 0
	goto c
cR:
	bC = d
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bC)))
	iz = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[iz].(func(*base.Module, int32))(m, bC)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if dM != 0 {
		bC = dM
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = iB
	goto cS
cT:
	m.StepsLeft = b - 1
	bE = Fn5947(m, l0)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bE
	if bE == 0 {
		goto b
	}
	dN = bE
	goto cU
cG:
	iD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	bF = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, iD, 1794, 2, bF, bF, bF, 8755472, y)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto c
cH:
	bG = d
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bG)))
	iF = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[iF].(func(*base.Module, int32))(m, bG)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if dP != 0 {
		bG = dP
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto cI
cv:
	dQ = d
	goto cw
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	if d != 0 {
		goto cX
	}
	bK = n
cY:
	if bK == 0 {
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[iO].(func(*base.Module, int32))(m, bK)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto c
cX:
	bJ = d
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	iL = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[iL].(func(*base.Module, int32))(m, bJ)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if dS != 0 {
		bJ = dS
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bK = iN
	goto cY
cs:
	bL = d
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bL)))
	iQ = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[iQ].(func(*base.Module, int32))(m, bL)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if dU != 0 {
		bL = dU
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto ct
ae:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if iW&2 != 0 {
		goto y
	}
	dV = 3076
	ah = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, dV, ah, l1, 8705242, ah, ah, ah, ah)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	h = dV
	goto d
bJ:
	iV = *(*int32)(unsafe.Add(a, uint32(bN)+88))
	if iV == 45 {
		goto y
	}
	goto ae
ap:
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+48))
	if ek == 0 {
		F = w
		goto l
	}
	aJ = ek
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if el == 5 {
		F = w
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aJ)+88))
	if bX == 45 {
		F = w
		goto l
	}
	if el == 1 {
		goto c2
	}
c3:
	em = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if em != 0 {
		aJ = em
		goto c1
	}
	F = w
	goto l
bL:
	iY = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	ej = iY
	goto ap
c4:
	ej = bP
	goto ap
ag:
	ei = d0 - 1
	if 0 < ei {
		d0 = ei
		bQ = bQ - 4
		goto bM
	}
	goto c4
bN:
	i7 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[i7].(func(*base.Module, int32))(m, d3)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	goto bO
ah:
	h = -1
	goto d
bP:
	d4 = 0
	d5 = d4
	bS = aG
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(e)))
	d6 = ja + bS
	d7 = 4
	jb = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6-d7))) = jb
	bT = d5 - 1
	if d4-(E+aH)&3 != bT {
		d5 = bT
		bS = bS + d7
		goto c5
	}
	bU = ai - bT
	goto bQ
c6:
	if w == 0 {
		goto A
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = en
	m.StepsLeft = b - 1
	jk = Fn5864(m, j+12, aI)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	bY = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 3087, en, l1, 8412060, jk, bY, bY, bY)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eo != 0 {
		goto c7
	}
c8:
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if ep == 0 {
		goto aq
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x < v {
		goto aq
	}
	if x == 1 {
		goto c9
	}
	if v != x {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
A:
	F = 1
	goto l
c2:
	if bX == 23 {
		goto c6
	}
	if bX == 46 {
		F = w
		goto l
	}
	goto c3
c7:
	jn = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[jn].(func(*base.Module, int32))(m, eo)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto c8
aq:
	h = -1
	goto d
c9:
	jp = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[jp].(func(*base.Module, int32))(m, ep)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto A
da:
	if (x+dX)&3 != 0 {
		goto db
	}
	b1 = L
dc:
	if uint32(u-(x+aj)) <= 4294967292 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x - 1
	goto A
db:
	eq = 0
	er = eq
	bZ = aG
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(e)))
	es = jr + bZ
	et = 4
	js = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es-et))) = js
	b0 = er - 1
	if eq-(x+aH)&3 != b0 {
		er = b0
		bZ = bZ + et
		goto df
	}
	b1 = ai - b0
	goto dc
dd:
	eu = b1 ^ -1 + x
	O = b1 << 2
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(e)))
	ev = jt + O
	b2 = 4
	ju = *(*int32)(unsafe.Add(a, uint32(ev+b2)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(e)))
	ew = jv + O
	ex = 8
	jw = *(*int32)(unsafe.Add(a, uint32(ew+ex)))
	*(*int32)(unsafe.Add(a, uint32(ew+b2))) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e)))
	ey = jx + O
	ez = 12
	jy = *(*int32)(unsafe.Add(a, uint32(ey+ez)))
	*(*int32)(unsafe.Add(a, uint32(ey+ex))) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(e)))
	eA = jz + O
	eB = 16
	jA = *(*int32)(unsafe.Add(a, uint32(eA+eB)))
	*(*int32)(unsafe.Add(a, uint32(eA+ez))) = jA
	eC = eu - b2
	if eC != 0 {
		eu = eC
		O = O + eB
		goto dg
	}
	goto de
dh:
	h = 0
	goto d
bS:
	if eE != 5 {
		goto di
	}
dj:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if jD&2 != 0 {
		goto ar
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if eF == 0 {
		goto as
	}
	jE = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if eF != jE {
		goto as
	}
	h = 0
	goto d
q:
	eI = 3063
	aM = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, eI, l1, aM, aL, aM, aM, aM)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	h = eI
	goto d
ar:
	aL = 8705181
	goto q
dk:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if f != jH {
		aL = 8547230
		goto q
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if jI&2 == 0 {
		goto dh
	}
	goto ar
di:
	jC = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if jC != 45 {
		goto dk
	}
	goto dj
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if b3 != 1 {
		goto dl
	}
	jF = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if jF == 1 {
		h = 0
		goto d
	}
dl:
	jG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if jG == 0 {
		aL = 8556760
		goto q
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if eH == 1 {
		h = eG
		goto d
	}
	if base.B2i32(b3&-2 != 2)|base.B2i32(eH != b3) != 0 {
		aL = 8702711
		goto q
	}
	h = eG
	goto d
aj:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if jN&4 != 0 {
		goto dm
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	jR = *(*int32)(unsafe.Add(a, uint32(f)+116))
	jS = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	jT = *(*int32)(unsafe.Add(a, uint32(f)+84))
	m.StepsLeft = b - 1
	jU = Fn5953(m, l0, 0, l1, f, jQ, jR, jS, jT)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU == -1 {
		h = -1
		goto d
	}
	jW = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if jW == 45 {
		goto dn
	}
	P = 0
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	switch jX - 1 {
	case 0:
		goto do
	case 1:
		h = P
		goto d
	case 2:
		goto dp
	case 3, 5:
		goto dq
	default:
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1787, l1, aU, 8547135, aU, aU, aU)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto g
dm:
	jO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aO = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1787, jO, l1, 8704988, aO, aO, aO, aO)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	goto g
dn:
	h = 0
	goto d
dp:
	km = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if km == 3 {
		h = P
		goto d
	}
	aT = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1787, l1, aT, 8706670, aT, aT, aT)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	goto g
do:
	kh = *(*int32)(unsafe.Add(a, uint32(f)+52))
	switch kh - 1 {
	case 0:
		h = P
		goto d
	case 1, 2:
		goto dr
	default:
	}
ds:
	aS = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1787, l1, aS, 8556547, aS, aS, aS)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto g
dq:
	jY = *(*int32)(unsafe.Add(a, uint32(f)+52))
	switch jY - 3 {
	case 0:
		goto dt
	case 1, 3:
		goto du
	default:
	}
dv:
	aQ = 0
	m.StepsLeft = b - 1
	Fn5848(m, l0, 1787, l1, aQ, 8556660, aQ, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto g
dt:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b4 = 1
	if aP == 0 {
		ak = b4
		goto r
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if kd == 0 {
		ak = b4
		goto r
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if eP == 0 {
		ak = b4
		goto r
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 2 < uint32(ke-6) {
		ak = 0
		goto r
	}
	m.StepsLeft = b - 1
	kf = Fn5954(m, aP)
	a = m.M
	b = m.StepsLeft
	ak = kf
r:
	if ak != 0 {
		h = P
		goto d
	}
	goto dv
du:
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	j0 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	m.StepsLeft = b - 1
	eJ = Fn5950(m, l0, jZ, j0, 0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if eJ == 0 {
		h = P
		goto d
	}
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eK
	eL = -1
	if eJ == eL {
		h = eL
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	m.StepsLeft = b - 1
	j3 = Fn5864(m, j+12, j2)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	m.StepsLeft = b - 1
	j6 = Fn5864(m, j+8, j5)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	eM = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1787, 0, l1, 8455596, j3, j6, eM, eM)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eN != 0 {
		goto dw
	}
dx:
	eO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eO == 0 {
		goto g
	}
	kb = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[kb].(func(*base.Module, int32))(m, eO)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto g
dw:
	j9 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[j9].(func(*base.Module, int32))(m, eN)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto dx
dr:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b5 = 1
	if aR == 0 {
		al = b5
		goto s
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if ki == 0 {
		al = b5
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if eQ == 0 {
		al = b5
		goto s
	}
	kj = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 2 < uint32(kj-6) {
		al = 0
		goto s
	}
	m.StepsLeft = b - 1
	kk = Fn5954(m, aR)
	a = m.M
	b = m.StepsLeft
	al = kk
s:
	if al != 0 {
		h = P
		goto d
	}
	goto ds
bT:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e3 == kq {
		G = 0
		goto h
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = kr
	goto h
}
func Fn5949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, l, n, f, o, p, g, e, q, r, s, h, t int32
	var u, v, w, x, c int32
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 1 {
		c = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+50)))
	if t&64 != 0 {
		c = d
		goto b
	}
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = d
	}
b:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	j = Fn5022(m, 8723703)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5036(m, j, 8402854)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn5036(m, l, 8756649)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch p - 1 {
	case 0:
		goto g
	case 1:
		g = 1818
		goto c
	default:
	}
h:
	if f == 0 {
		c = -1
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn5823(m, l1, 2, g, e, e, f, 8478105, e, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
g:
	g = 3069
	goto c
e:
	m.StepsLeft = a - 1
	w = Fn5878(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
f:
	m.StepsLeft = a - 1
	u = Fn5879(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
}
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, r, h, c, s, t, u, v, w, x int32
	var y, z, A, i, f, e, B, C, D, E, F, g, G, H, d int32
	if l1 == l2 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 1 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if k&64 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn5949(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		d = -1
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 1 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+50)))
	if p&64 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn5949(m, l2, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		d = -1
		goto b
	}
e:
	h = 3031
	if l3&1 != 0 {
		d = h
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c != 0 {
		goto h
	}
i:
	if l2 == c {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 1 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	v = Fn5950(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if y != 46 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if z&192 != 0 {
		goto c
	}
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if A&128 == 0 {
		goto m
	}
	i = l2 + 92
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 1 {
		g = e
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if C&64 != 0 {
		g = e
		goto g
	}
	m.StepsLeft = b - 1
	D = Fn5949(m, e, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		d = -1
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = F
g:
	m.StepsLeft = b - 1
	G = Fn5950(m, l0, l1, g, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		i = f
		goto n
	}
c:
	d = 0
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if s&4 != 0 {
		d = h
		goto b
	}
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if u == 45 {
		goto l
	}
	goto k
m:
	m.StepsLeft = b
	return 3032
o:
	m.StepsLeft = b
	return 3032
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, a6, c, a7, s, u, a8, h, aa, a9, v, ba, w, ab, x, y int32
	var bb, bc, bd, be, bf, z, ac, i, bg, A, bh, bi, ad, bj, ae, bk int32
	var bl, bm, bn, bo, bp, n, af, j, bq, B, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, ag, bC, bD, ah, bE, bF, ai, bG, bH, aj, bI int32
	var bJ, k, ak, C, D, E, F, al, bK, am, o, an, ao, G, H, I int32
	var ap, bL, aq, p, J, ar, l, bM, K, bN, bO, as, bP, at, bQ, bR int32
	var au, bS, av, aw, L, N, bT, O, bU, ax, bV, ay, bW, P, az, bX int32
	var aA, bY, bZ, b0, aB, Q, b1, b2, b3, b4, b5, aC, b6, b7, aD, b8 int32
	var b9, ca, t, aE, q, aF, R, cb, aG, aH, d, aI, aJ, S, cc, aK int32
	var aL, e, aM, cd, ce, cf, aN, cg, ch, ci, aO, aP, cj, ck, T, cl int32
	var U, aQ, V, cm, cn, aR, aS, co, W, cp, aT, aU, aV, X, cq, aW int32
	var aX, f, aY, cr, cs, ct, aZ, cu, cv, Y, cw, cx, cy, a0, cz, cA int32
	var a1, a2, g, a3, a4, cB, cC, cD, a5, cE, cF, cG, r int32
	Z = 0
	a6 = m.G0
	c = a6 - 16
	m.G0 = c
	if l4 == Z {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if a7 <= 0 {
		goto r
	}
	if l1 != 0 {
		goto B
	}
	s = 8543029
C:
	u = Z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = *(*int32)(unsafe.Add(a, uint32(a8+u<<2)))
	if l5 == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if aa <= 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = a9
	ab = aa
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ba != bb {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if bc != bd {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if be != 2 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bf != 1 {
		goto t
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ac - 2 {
	case 0, 19, 20, 21, 22:
		goto F
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		A = z
		goto u
	case 2, 3, 12:
		i = 36
		goto g
	case 4, 5, 6:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	case 15, 23:
		goto J
	case 24:
		goto K
	default:
	}
	if ac != 2000 {
		A = z
		goto u
	}
K:
	i = 20
g:
	bg = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	A = bg
u:
	m.StepsLeft = b - 1
	bh = Fn5864(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn5960(m, l0, 1788, A, l2, h, 8456135, s, bh, ad, ad)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	au = u + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if au < bS {
		u = au
		goto D
	}
r:
	if l5 == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if av <= 0 {
		goto v
	}
	if l1 != 0 {
		goto L
	}
	aw = 8543029
M:
	L = 0
	N = av
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = *(*int32)(unsafe.Add(a, uint32(bT+L<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if bU != 1 {
		t = N
		goto w
	}
	if l4 == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if ax <= 0 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4)))
	ay = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	P = bV
	az = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	aA = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if bW == bY {
		goto P
	}
Q:
	aB = az - 1
	if aB != 0 {
		P = P + 4
		az = aB
		goto O
	}
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	m.StepsLeft = b - 1
	b1 = Fn5864(m, c+12, O)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b3 = Fn5864(m, c+8, l3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1791, Q, l2, 8524198, b1, aw, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aC != 0 {
		goto R
	}
S:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD != 0 {
		goto T
	}
U:
	ca = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	t = ca
w:
	aE = L + 1
	if aE < t {
		L = aE
		N = t
		goto N
	}
v:
	q = 0
	if l6 == q {
		r = q
		goto k
	}
	if l7 == 0 {
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if ci != 0 {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if aO == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	if aP == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if cj == ck {
		goto q
	}
y:
	T = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	if T == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	if cl != 0 {
		goto W
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	if aS == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	W = T
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if cp == co {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	if aT != 0 {
		W = aT
		goto X
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y == 1 {
		goto Y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	if cA <= cz {
		r = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if l1 != 0 {
		goto Z
	}
	a1 = 8543029
aa:
	switch Y - 1 {
	case 0, 3:
		a2 = 8487532
		goto ab
	case 1:
		goto ac
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 13:
		goto ai
	case 14:
		goto aj
	case 15:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	case 21:
		goto an
	case 22:
		goto ao
	case 23:
		goto ap
	case 24:
		goto aq
	case 25:
		goto ar
	default:
	}
	switch Y - 2000 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
ad:
	a2 = 8414850
ab:
	g = a2
b:
	a3 = a1
	a4 = g
au:
	m.StepsLeft = b - 1
	cB = Fn5874(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1799, 0, l3, 8703692, a3, a4, cB, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[cE].(func(*base.Module, int32))(m, a5)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
j:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = cG
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
B:
	s = 8590647
	goto C
p:
	if l7 == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if bI != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	if ak != 0 {
		goto av
	}
	if k == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	if ao == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if G == k {
		goto aw
	}
	if G == 0 {
		goto ax
	}
	if k == 0 {
		goto ay
	}
	H = G
	I = k
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ap != bL {
		goto aA
	}
	aq = 1
	if ap != 0 {
		H = H + aq
		I = I + aq
		goto az
	}
	p = 1
n:
	if p == 0 {
		goto f
	}
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ar - 2 {
	case 0, 19, 20, 21, 22:
		goto aB
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		K = J
		goto z
	case 2, 3, 12:
		l = 36
		goto h
	case 4, 5, 6:
		goto aC
	case 13:
		goto aD
	case 14:
		goto aE
	case 15, 23:
		goto aF
	case 24:
		goto aG
	default:
	}
	if ar != 2000 {
		K = J
		goto z
	}
aG:
	l = 20
h:
	bM = *(*int32)(unsafe.Add(a, uint32(l2+l)))
	K = bM
z:
	m.StepsLeft = b - 1
	bN = Fn5864(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = b - 1
	Fn5960(m, l0, 1790, K, l2, h, 8455935, s, bN, as, as)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto f
s:
	aj = ab - 1
	if aj != 0 {
		w = w + 4
		ab = aj
		goto E
	}
	goto p
t:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+48))
	m.StepsLeft = b - 1
	bo = Fn5950(m, l0, bm, bn, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto f
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch af - 2 {
	case 0, 19, 20, 21, 22:
		goto aH
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		B = n
		goto A
	case 2, 3, 12:
		j = 36
		goto i
	case 4, 5, 6:
		goto aI
	case 13:
		goto aJ
	case 14:
		goto aK
	case 15, 23:
		goto aL
	case 24:
		goto aM
	default:
	}
	if af != 2000 {
		B = n
		goto A
	}
aM:
	j = 20
i:
	bq = *(*int32)(unsafe.Add(a, uint32(l2+j)))
	B = bq
A:
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+48))
	m.StepsLeft = b - 1
	bt = Fn5864(m, c+12, bs)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+48))
	m.StepsLeft = b - 1
	bx = Fn5864(m, c+8, bw)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bz = Fn5864(m, c+4, l3)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5960(m, l0, 1789, B, l2, h, 8456013, bt, bx, s, bz)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != 0 {
		goto aN
	}
aO:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto aP
	}
aQ:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, ai)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto f
I:
	i = 32
	goto g
G:
	i = 16
	goto g
J:
	i = 24
	goto g
F:
	i = 12
	goto g
H:
	i = 52
	goto g
a:
	m.StepsLeft = b
	return 0
aK:
	j = 32
	goto i
aI:
	j = 16
	goto i
aL:
	j = 24
	goto i
aH:
	j = 12
	goto i
aJ:
	j = 52
	goto i
aN:
	bC = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto aO
aP:
	bE = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto aQ
av:
	C = ak
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == k {
		goto aS
	}
	if D == 0 {
		goto aT
	}
	if k == 0 {
		goto aU
	}
	E = D
	F = k
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if al != bK {
		goto aW
	}
	am = 1
	if al != 0 {
		E = E + am
		F = F + am
		goto aV
	}
	o = 1
o:
	if o != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if an != 0 {
		C = an
		goto aR
	}
	goto m
aS:
	o = 1
	goto o
aT:
	o = 0
	goto o
aU:
	o = 0
	goto o
aW:
	o = 0
	goto o
aw:
	p = 1
	goto n
ax:
	p = 0
	goto n
ay:
	p = 0
	goto n
aA:
	p = 0
	goto n
aE:
	l = 32
	goto h
aC:
	l = 16
	goto h
aF:
	l = 24
	goto h
aB:
	l = 12
	goto h
aD:
	l = 52
	goto h
L:
	aw = 8590647
	goto M
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if bZ == b0 {
		t = N
		goto w
	}
	goto Q
R:
	b6 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto S
T:
	b8 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto U
V:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R == 1 {
		goto aX
	}
	switch R - 1 {
	case 0, 3:
		aH = 8487532
		goto aY
	case 1:
		goto aZ
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto a0
	case 4:
		goto a1
	case 5:
		goto a2
	case 6:
		goto a3
	case 7:
		goto a4
	case 13:
		goto a5
	case 14:
		goto a6
	case 15:
		goto a7
	case 16:
		goto a8
	case 17:
		goto a9
	case 21:
		goto ba
	case 22:
		goto bb
	case 23:
		goto bc
	case 24:
		goto bd
	case 25:
		goto be
	default:
	}
	switch R - 2000 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
a0:
	aH = 8414850
aY:
	d = aH
c:
	aI = d
bh:
	if l1 != 0 {
		goto bi
	}
	aJ = 8543029
bj:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if S == 1 {
		goto bk
	}
	switch S - 1 {
	case 0, 3:
		aL = 8487532
		goto bl
	case 1:
		goto bm
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto bn
	case 4:
		goto bo
	case 5:
		goto bp
	case 6:
		goto bq
	case 7:
		goto br
	case 13:
		goto bs
	case 14:
		goto bt
	case 15:
		goto bu
	case 16:
		goto bv
	case 17:
		goto bw
	case 21:
		goto bx
	case 22:
		goto by
	case 23:
		goto bz
	case 24:
		goto bA
	case 25:
		goto bB
	default:
	}
	switch S - 2000 {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
bn:
	aL = 8414850
bl:
	e = aL
d:
	aM = e
bE:
	m.StepsLeft = b - 1
	cd = Fn5874(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1797, aF, l2, 8550273, aI, aJ, aM, cd)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[cg].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto j
aX:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if cb == 45 {
		goto bF
	}
	aG = 8487532
bG:
	aI = aG
	goto bh
bF:
	aG = 8487246
	goto bG
bg:
	d = 8488396
	goto c
bf:
	d = 8567403
	goto c
aZ:
	d = 8687351
	goto c
bc:
	d = 8412006
	goto c
bb:
	d = 8411982
	goto c
ba:
	d = 8412033
	goto c
bd:
	d = 8556792
	goto c
a4:
	d = 8691244
	goto c
a3:
	d = 8692077
	goto c
a2:
	d = 8692054
	goto c
a9:
	d = 8491537
	goto c
a7:
	d = 8487219
	goto c
a8:
	d = 8487196
	goto c
a6:
	d = 8491558
	goto c
be:
	d = 8541725
	goto c
a5:
	d = 8491517
	goto c
a1:
	d = 8487246
	goto c
bi:
	aJ = 8590647
	goto bj
bk:
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cc == 45 {
		goto bH
	}
	aK = 8487532
bI:
	aM = aK
	goto bE
bH:
	aK = 8487246
	goto bI
bD:
	e = 8488396
	goto d
bC:
	e = 8567403
	goto d
bm:
	e = 8687351
	goto d
bz:
	e = 8412006
	goto d
by:
	e = 8411982
	goto d
bx:
	e = 8412033
	goto d
bA:
	e = 8556792
	goto d
br:
	e = 8691244
	goto d
bq:
	e = 8692077
	goto d
bp:
	e = 8692054
	goto d
bw:
	e = 8491537
	goto d
bu:
	e = 8487219
	goto d
bv:
	e = 8487196
	goto d
bt:
	e = 8491558
	goto d
bB:
	e = 8541725
	goto d
bs:
	e = 8491517
	goto d
bo:
	e = 8487246
	goto d
l:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	if l1 != 0 {
		goto bJ
	}
	aV = 8543029
bK:
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X == 1 {
		goto bL
	}
	switch X - 1 {
	case 0, 3:
		aX = 8487532
		goto bM
	case 1:
		goto bN
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto bO
	case 4:
		goto bP
	case 5:
		goto bQ
	case 6:
		goto bR
	case 7:
		goto bS
	case 13:
		goto bT
	case 14:
		goto bU
	case 15:
		goto bV
	case 16:
		goto bW
	case 17:
		goto bX
	case 21:
		goto bY
	case 22:
		goto bZ
	case 23:
		goto b0
	case 24:
		goto b1
	case 25:
		goto b2
	default:
	}
	switch X - 2000 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
bO:
	aX = 8414850
bM:
	f = aX
e:
	aY = f
b5:
	m.StepsLeft = b - 1
	cr = Fn5874(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1798, aU, l2, 8703782, aV, aY, cr, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aZ == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32))(m, aZ)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto j
W:
	U = T
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = l7 + 32
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if V == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if cm != cn {
		aQ = V
		goto b7
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if aR != 0 {
		U = aR
		goto b6
	}
	goto q
bJ:
	aV = 8590647
	goto bK
bL:
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cq == 45 {
		goto b8
	}
	aW = 8487532
b9:
	aY = aW
	goto b5
b8:
	aW = 8487246
	goto b9
b4:
	f = 8488396
	goto e
b3:
	f = 8567403
	goto e
bN:
	f = 8687351
	goto e
b0:
	f = 8412006
	goto e
bZ:
	f = 8411982
	goto e
bY:
	f = 8412033
	goto e
b1:
	f = 8556792
	goto e
bS:
	f = 8691244
	goto e
bR:
	f = 8692077
	goto e
bQ:
	f = 8692054
	goto e
bX:
	f = 8491537
	goto e
bV:
	f = 8487219
	goto e
bW:
	f = 8487196
	goto e
bU:
	f = 8491558
	goto e
b2:
	f = 8541725
	goto e
bT:
	f = 8491517
	goto e
bP:
	f = 8487246
	goto e
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cw == 45 {
		r = q
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	if cy <= cx {
		r = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if l1 != 0 {
		goto ca
	}
	a0 = 8543029
cb:
	a3 = a0
	a4 = 8487532
	goto au
ca:
	a0 = 8590647
	goto cb
Z:
	a1 = 8590647
	goto aa
at:
	g = 8488396
	goto b
as:
	g = 8567403
	goto b
ac:
	g = 8687351
	goto b
ap:
	g = 8412006
	goto b
ao:
	g = 8411982
	goto b
an:
	g = 8412033
	goto b
aq:
	g = 8556792
	goto b
ah:
	g = 8691244
	goto b
ag:
	g = 8692077
	goto b
af:
	g = 8692054
	goto b
am:
	g = 8491537
	goto b
ak:
	g = 8487219
	goto b
al:
	g = 8487196
	goto b
aj:
	g = 8491558
	goto b
ar:
	g = 8541725
	goto b
ai:
	g = 8491517
	goto b
ae:
	g = 8487246
	goto b
}
func Fn5992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, n9, d, oa, ob, ah, gF, bA, oc, c8, od, gG, oe, bB, gH, gI int32
	var gJ, of, gK, og, oh, a3, gL, e, c, c9, bC, gM, gN, oi, ai, oj int32
	var ok, ol, gO, om, aj, on, gP, gQ, oo, op, da, oq, gR, gS, bD, or int32
	var ak, os, ot, ou, gT, gU, aQ, ov, gV, bE, gW, db, gX, dc, gY, dd int32
	var H, bF, de, gZ, df, g0, g1, g2, a4, g3, bG, g4, dg, g5, dh, g6 int32
	var a5, aR, g7, ow, bH, a6, ox, g8, g9, ha, o, di, dj, oy, hb, hc int32
	var dk, oz, k, oA, dl, oB, dm, hd, he, hf, dn, hg, do, oC, hh, hi int32
	var p, dp, hj, hk, hl, dq, hm, hn, ho, oD, bI, hp, bJ, dr, oE, hq int32
	var hr, hs, ds, oF, ht, oG, oH, hu, aA, I, bK, oI, oJ, oK, hv, oL int32
	var hw, hx, hy, oM, oN, dt, hz, hA, hB, hC, du, hD, oO, dv, J, dw int32
	var oP, dx, oQ, dy, hE, oR, s, hF, K, u, hG, hH, oS, hI, hJ, oT int32
	var dz, hK, hL, hM, hN, oU, hO, hP, oV, hQ, hR, hS, hT, dA, hU, hV int32
	var hW, hX, oW, z, aS, hY, dB, dC, hZ, oX, aT, dD, bL, h0, A, h1 int32
	var h2, oY, oZ, o0, o1, o2, o3, o4, h3, bM, bN, h4, h5, dE, h6, o5 int32
	var o6, al, o7, o8, am, o9, pa, pb, dF, pc, h7, a7, a8, aU, h8, h9 int32
	var dG, bO, dH, dI, ia, dJ, ib, ic, a9, pd, an, pe, pf, pg, D, ph int32
	var id, ie, ig, dK, pi, E, ih, ii, ij, ik, il, pj, dL, aB, dM, im int32
	var in, io, ip, pk, dN, L, dO, iq, ir, is, it, iu, pl, ao, pm, pn int32
	var po, pp, pq, pr, iv, ps, ap, pt, ba, iw, ix, iy, iz, bP, iA, pu int32
	var pv, pw, dP, bQ, dQ, iB, iC, iD, iE, px, iF, py, pz, l, pA, v int32
	var aV, bb, N, O, bR, iG, dR, pB, pC, bS, dS, iH, iI, dT, iJ, iK int32
	var iL, iM, iN, iO, iP, dU, dV, t, dW, bT, dX, iQ, iR, dY, iS, iT int32
	var iU, iV, iW, dZ, d0, d1, d2, d3, aC, pD, iX, iY, d4, iZ, d5, i0 int32
	var d6, i1, aD, aE, aF, i2, d7, i3, i4, pE, pF, bc, d8, bU, bd, i5 int32
	var i6, pG, d9, ea, i7, eb, i8, i9, ja, jb, be, jc, pH, ec, jd, ed int32
	var pI, je, bV, jf, pJ, aG, pK, pL, pM, jg, ee, pN, pO, pP, pQ, pR int32
	var pS, pT, pU, bW, bX, ef, jh, ji, pV, pW, eg, jj, eh, jk, jl, pX int32
	var bY, ei, jm, jn, pY, pZ, ej, jo, ek, jp, jq, p0, bZ, el, jr, em int32
	var js, jt, p1, p2, en, ju, eo, jv, jw, p3, b0, p4, p5, jx, p6, p7 int32
	var p8, p9, jy, qa, qb, qc, qd, jz, qe, qf, qg, qh, ep, jA, eq, jB int32
	var jC, qi, qj, er, jD, es, jE, jF, qk, b1, ql, qm, jG, qn, qo, qp int32
	var qq, jH, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, aq, qB, qC, qD int32
	var qE, qF, qG, ar, b2, aW, jI, b3, aX, jJ, jK, et, qH, eu, ev, b4 int32
	var jL, bf, jM, jN, jO, jP, ew, jQ, ex, bg, ey, ez, bh, eA, eB, jR int32
	var eC, eD, eE, qI, F, qJ, qK, b5, qL, b6, qM, qN, qO, jS, eF, b7 int32
	var eG, jT, aY, jU, eH, bi, eI, jV, jW, qP, aZ, jX, jY, jZ, b8, w int32
	var j0, qQ, eJ, eK, j1, j2, qR, b9, j3, qS, G, qT, bj, qU, ca, qV int32
	var qW, qX, j4, eL, j5, j6, qY, cb, j7, j8, aH, j9, ka, qZ, kb, kc int32
	var q0, kd, ke, q1, kf, kg, q2, eM, kh, q3, eN, q4, ki, eO, cc, bk int32
	var q5, kj, eP, eQ, q6, kk, kl, km, q7, q8, q9, ra, kn, cd, rb, as int32
	var rc, rd, re, bl, rf, ko, eR, bm, rg, kp, kq, eS, kr, eT, ks, kt int32
	var eU, eV, ku, ce, rh, kv, kw, kx, ri, eW, ky, rj, rk, rl, bn, cf int32
	var kz, kA, rm, rn, kB, ro, rp, kC, a0, a1, cg, kD, kE, eX, kF, rq int32
	var eY, rr, eZ, e0, kG, rs, ch, kH, kI, rt, P, ru, rv, rw, kJ, rx int32
	var ry, rz, rA, rB, rC, rD, rE, rF, kK, rG, rH, kL, kM, kN, rI, bo int32
	var rJ, at, kO, kP, kQ, rK, kR, kS, kT, rL, e1, rM, rN, kU, kV, kW int32
	var rO, kX, kY, kZ, rP, e2, e3, k0, rQ, rR, rS, k1, rT, k2, k3, k4 int32
	var rU, k5, e4, k6, rV, au, rW, rX, rY, rZ, e5, r0, k7, r1, r2, r3 int32
	var r4, r5, r6, k8, e6, k9, r7, av, r8, r9, sa, sb, sc, e7, sd, se int32
	var sf, sg, sh, si, sj, e8, la, lb, lc, sk, aw, sl, sm, sn, bp, so int32
	var ld, e9, bq, sp, le, lf, fa, lg, fb, lh, li, fc, fd, br, sq, sr int32
	var fe, ss, ci, lj, st, su, sv, sw, sx, lk, sy, sz, cj, bs, ff, sA int32
	var Q, sB, sC, sD, sE, sF, ll, sG, sH, fg, sI, sJ, ck, sK, sL, lm int32
	var ln, sM, sN, r, sO, lo, fh, fi, lp, lq, sP, cl, lr, ls, cm, lt int32
	var sQ, sR, lu, lv, sS, sT, n, sU, cn, co, lw, lx, fj, ly, fk, cp int32
	var fl, lz, fm, lA, fn, bt, lB, lC, sV, lD, lE, fo, lF, lG, lH, fp int32
	var fq, lI, lJ, sW, lK, lL, sX, sY, q, sZ, s0, s1, s2, s3, s4, s5 int32
	var fr, lM, aI, R, cq, s6, s7, s8, lN, s9, lO, lP, lQ, ta, tb, fs int32
	var lR, lS, lT, lU, ft, lV, tc, fu, S, fv, td, fw, te, tf, bu, lW int32
	var cr, lX, f, tg, fx, lY, fy, fz, lZ, l7, cs, ct, l8, th, l9, ma int32
	var mb, cu, bv, fA, mc, ti, md, aJ, T, cv, tj, tk, tl, me, tm, mf int32
	var mg, mh, tn, to, fB, mi, mj, mk, ml, fC, mm, tp, fD, U, fE, fF int32
	var fG, tq, tr, ax, fH, mn, mo, mp, ts, fI, bw, fJ, mq, tt, mr, aK int32
	var V, cw, tu, tv, tw, ms, tx, mt, mu, mv, ty, tz, fK, mw, mx, my int32
	var mz, fL, mA, tA, fM, W, fN, fO, fP, tB, tC, fQ, fR, fS, mB, fT int32
	var mC, mD, mE, tD, cx, cy, mF, fU, mG, fV, tE, tF, mH, tG, tH, cz int32
	var bx, fW, mI, tI, mJ, aL, X, cA, tJ, tK, tL, mK, tM, mL, mM, mN int32
	var tN, tO, fX, mO, mP, mQ, mR, fY, mS, tP, fZ, Y, f0, f1, f2, tQ int32
	var tR, f3, f4, x, mT, y, mU, mV, tS, mW, mX, tT, f5, mY, mZ, m0 int32
	var m1, tU, m2, m3, tV, m4, m5, m6, m7, f6, m8, m9, na, nb, tW, B int32
	var a2, f7, f8, nc, aM, Z, cB, tX, tY, tZ, nd, t0, ne, nf, ng, t1 int32
	var t2, f9, nh, ni, nj, nk, ga, nl, t3, gb, aa, gc, t4, gd, ge, gf int32
	var nm, nn, no, cC, by, gg, np, gh, t5, t6, nq, t7, t8, nr, ns, t9 int32
	var ua, gi, nt, nu, aN, ab, cD, ub, uc, ud, nv, ue, nw, nx, ny, uf int32
	var ug, gj, nz, nA, nB, nC, gk, nD, uh, gl, ac, gm, ui, gn, uj, nE int32
	var gp, uk, ay, nF, aO, ad, cE, ul, um, un, nG, uo, nH, nI, nJ, up int32
	var uq, gq, nK, nL, nM, nN, gr, nO, ur, gs, ae, gt, us, gu, ut, af int32
	var nP, uu, uv, g, uw, ux, aP, cF, gv, nQ, uy, uz, C, uA, nR, cG int32
	var nS, cH, nT, uB, gw, uC, uD, h, nU, uE, uF, nV, nW, uG, uH, i int32
	var gx, uI, uJ, j, uK, uL, ag int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, gy, uM, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, gz, c1, c2, c3, c4, c5 int64
	var gA, nX, nY, nZ, gB, c6, bz, n0, n1, n2, n3, gC, n4, uN, uO, uP float64
	var uQ, uR, uS, gD, n5, n6, n7, gE, c7, n8, uT float64
	_, _, _, _ = pL, r1, r5, uG
	az = 0
	n9 = m.G0
	d = n9 - 112
	m.G0 = d
	m.StepsLeft = b - 1
	oa = Fn5978(m)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if base.B2i32(l0 == az)|base.B2i32(oa < 0) != 0 {
		goto J
	}
	if l2 != 0 {
		goto bb
	}
bc:
	if l1 != 0 {
		goto bd
	}
	ah = 8762000
be:
	if l4 != 0 {
		e = ah
		c = az
		goto K
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch gF - 1 {
	case 0:
		e = ah
		c = az
		goto K
	case 1:
		goto bf
	default:
	}
	if 2 <= uint32(gF-45) {
		goto bg
	}
	e = ah
	c = az
K:
	c9 = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch bC {
	case 0:
		j = c
		goto f
	case 1:
		goto bh
	case 2:
		goto bi
	case 3:
		goto bj
	case 4, 5, 6, 7, 8, 9, 10, 11:
		goto bk
	case 12:
		goto bl
	case 13, 14:
		goto bm
	case 15:
		goto bn
	case 16:
		goto bo
	case 17:
		goto bp
	case 18:
		goto bq
	case 19:
		goto br
	case 20:
		goto bs
	case 21:
		goto bt
	case 22:
		goto bu
	case 23:
		goto bv
	case 24:
		goto bw
	case 25:
		goto bx
	case 26:
		goto by
	case 27:
		goto bz
	case 28:
		goto bA
	case 29:
		goto bB
	case 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42:
		goto bC
	case 43:
		goto bD
	case 44:
		goto bE
	case 45, 46:
		goto bF
	default:
		g = c9
	}
c:
	if c == 0 {
		ag = g
		goto l
	}
	uw = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[uw].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	ag = g
l:
	m.G0 = d + 112
	m.StepsLeft = b
	return ag
J:
	ag = -1
	goto l
a:
	m.StepsLeft = b
	return 0
bb:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto bc
bd:
	ah = l1
	goto be
L:
	if a3 != 0 {
		goto bG
	}
	gL = ah
bH:
	e = gL
	c = a3
	goto K
ac:
	a3 = 0
	goto L
bg:
	m.StepsLeft = b - 1
	og = Fn5990(m, ah)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	a3 = og
	goto L
bf:
	bA = az
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bA))))
	switch oc {
	case 0:
		goto ac
	default:
	case 9, 10, 13:
		goto bJ
	}
	bA = bA + 1
	goto bI
bJ:
	m.StepsLeft = b - 1
	c8 = Fn5022(m, ah)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if c8 == 0 {
		goto ac
	}
	gG = bA + c8
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	bB = gG + 1
	gH = oe
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = gH & 255
	gJ = 0
	if base.B2i32(13 < uint32(gI))|base.B2i32(int32(1)<<(uint(gI)%32)&9728 == gJ) == gJ {
		goto bL
	}
bM:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if gK != 0 {
		bB = bB + 1
		gH = gK
		goto bK
	}
	a3 = c8
	goto L
bL:
	of = 32
	*(*uint8)(unsafe.Add(a, uint32(bB-1))) = uint8(of)
	goto bM
bG:
	gL = a3
	goto bH
f:
	if j == 0 {
		goto J
	}
	uK = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[uK].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	goto J
e:
	gx = 0
	if i == gx {
		ag = gx
		goto l
	}
	uI = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[uI].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	ag = gx
	goto l
bN:
	if aP != 0 {
		goto bO
	}
	nV = 8680755
bP:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = nV
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(d))) = gW
	if a4 != 0 {
		goto bQ
	}
	nW = 8680755
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nW
	m.StepsLeft = b - 1
	uG = Fn10564(m, gw, nT, 8454223, d)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	i = c
	goto e
d:
	nU = 1
	if h == 0 {
		ag = nU
		goto l
	}
	uE = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[uE].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	ag = nU
	goto l
C:
	gv = aR + 1
	nQ = g7
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch nQ & 255 {
	case 0:
		goto bT
	default:
		h = c
		goto d
	case 9, 10, 13, 32:
		goto bU
	}
bV:
	aP = a5
	cF = aR
	goto C
b:
	m.StepsLeft = b - 1
	Fn5987(m, k)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	g = 1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != bC {
		goto bW
	}
	nP = 0
bX:
	if nP != 0 {
		goto b
	}
	if l2 != 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn5987(m, k)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	g = 0
	goto c
ad:
	af = 5
	goto m
ae:
	ay = k + 8
	nF = d + 96
	aO = 1
	ad = *(*int32)(unsafe.Add(a, uint32(nF)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	switch cE - 43 {
	case 0, 2:
		goto bZ
	case 1:
		ae = aO
		goto n
	default:
	}
	if cE != 90 {
		goto b0
	}
	un = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+16)))
	nG = 1
	uo = un&57344 | nG
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(uo)
	gs = ad + nG
af:
	*(*int32)(unsafe.Add(a, uint32(nF))) = gs
	ae = 0
n:
	gt = ae
ag:
	if gt != 0 {
		goto b
	}
	us = *(*int32)(unsafe.Add(a, uint32(d)+96))
	gu = us
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	switch ut {
	case 0:
		goto ad
	default:
		goto b
	case 9, 10, 13, 32:
		goto b2
	}
ah:
	nt = gi & 255
	switch nt {
	case 0, 43, 45:
		goto b3
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto b
	case 9, 10, 13, 32:
		goto b4
	default:
	}
	if nt != 90 {
		goto b
	}
b3:
	nu = d + 96
	aN = 1
	ab = *(*int32)(unsafe.Add(a, uint32(nu)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	switch cD - 43 {
	case 0, 2:
		goto b5
	case 1:
		ac = aN
		goto o
	default:
	}
	if cD != 90 {
		goto b6
	}
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	nv = 1
	ue = ud&57344 | nv
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(ue)
	gl = ab + nv
ai:
	*(*int32)(unsafe.Add(a, uint32(nu))) = gl
	ac = 0
o:
	gm = ac
aj:
	if gm != 0 {
		goto b
	}
	ui = *(*int32)(unsafe.Add(a, uint32(d)+96))
	gn = ui
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	switch uj {
	case 0:
		goto ak
	default:
		goto b
	case 9, 10, 13, 32:
		goto b8
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = dp
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	gi = ua
	goto ah
M:
	if fH&255 != 45 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ax + 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if uint32((mn-58)&255) < 246 {
		goto b
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if uint32((mo-58)&255) < 246 {
		goto b
	}
	mp = mn*10 + mo
	if 11 < uint32(mp-529) {
		goto b
	}
	ts = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = mp + ts&-16 - 528
	fI = ax + 3
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fI
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+3)))
	switch bw {
	case 0, 43, 45:
		goto b9
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		fQ = fI
		fR = bw
		goto N
	case 9, 10, 13, 32:
		goto ca
	default:
	}
	if bw != 90 {
		fQ = fI
		fR = bw
		goto N
	}
b9:
	mr = d + 96
	aK = 1
	V = *(*int32)(unsafe.Add(a, uint32(mr)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch cw - 43 {
	case 0, 2:
		goto cb
	case 1:
		W = aK
		goto p
	default:
	}
	if cw != 90 {
		goto cc
	}
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ms = 1
	tx = tw&57344 | ms
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tx)
	fM = V + ms
al:
	*(*int32)(unsafe.Add(a, uint32(mr))) = fM
	W = 0
p:
	fN = W
am:
	fO = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if fN != 0 {
		goto cd
	}
	fP = fO
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	switch tB {
	case 0:
		goto an
	default:
		goto b
	case 9, 10, 13, 32:
		goto cf
	}
cg:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	ax = fF
	fH = tr
	goto M
ao:
	af = 8
	goto m
ap:
	md = d + 96
	aJ = 1
	T = *(*int32)(unsafe.Add(a, uint32(md)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	switch cv - 43 {
	case 0, 2:
		goto ch
	case 1:
		U = aJ
		goto q
	default:
	}
	if cv != 90 {
		goto ci
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	me = 1
	tm = tl&57344 | me
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tm)
	fD = T + me
aq:
	*(*int32)(unsafe.Add(a, uint32(md))) = fD
	U = 0
q:
	fE = U
ar:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if fE != 0 {
		goto cg
	}
	fG = fF
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	switch tq {
	case 0:
		goto ao
	default:
		goto b
	case 9, 10, 13, 32:
		goto ck
	}
as:
	af = 4
	goto m
at:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o
	if 245 < uint32((bu-58)&255) {
		goto au
	}
	switch bu&255 - 43 {
	case 0, 2:
		goto au
	default:
		goto b
	}
x:
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bu = tf
	goto at
av:
	lM = d + 96
	aI = 1
	R = *(*int32)(unsafe.Add(a, uint32(lM)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch cq - 43 {
	case 0, 2:
		goto cl
	case 1:
		S = aI
		goto r
	default:
	}
	if cq != 90 {
		goto cm
	}
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	lN = 1
	s9 = s8&57344 | lN
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(s9)
	fu = R + lN
aw:
	*(*int32)(unsafe.Add(a, uint32(lM))) = fu
	S = 0
r:
	fv = S
ax:
	if fv != 0 {
		goto x
	}
	td = *(*int32)(unsafe.Add(a, uint32(d)+96))
	fw = td
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	switch te {
	case 0:
		goto as
	default:
		goto b
	case 9, 10, 13, 32:
		goto co
	}
cp:
	if bL == 78 {
		goto cq
	}
	lo = 1
	fh = dD + lo
	if bL != 45 {
		cl = dD
		lr = fh
		ls = bL
		cm = 0
		goto cr
	}
	fi = fh
	lp = fh
	lq = lo
cs:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	cl = fi
	lr = lp
	ls = sP
	cm = lq
cr:
	lt = ls & 255
	if lt != 73 {
		goto O
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	if sQ != 78 {
		goto O
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+2)))
	if sR != 70 {
		goto O
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+3)))
	if lu != 0 {
		goto ct
	}
	lv = 4
cu:
	if base.B2i32(l2 == 0)|lu != 0 {
		fr = lv
		goto P
	}
	sS = *(*int32)(unsafe.Add(a, _consts[117]))
	sT = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	n = m.T0[sT].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	if l0 == sS {
		goto cv
	}
	if n == 0 {
		j = c
		goto f
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = c2
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = c2
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = c2
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(n))) = 14
	if cm != 0 {
		goto cw
	}
	uS = *(*float64)(unsafe.Add(a, _consts[118]))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = uS
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	i = c
	goto e
bt:
	if e == 0 {
		goto cx
	}
	bp = e
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	ld = so - 9
	if base.B2i32(23 < uint32(ld))|base.B2i32(int32(1)<<(uint(ld)%32)&8388627 == 0) != 0 {
		goto cz
	}
	bp = bp + 1
	goto cy
bu:
	lb = 1
	m.StepsLeft = b - 1
	lc = Fn10729(m, e, lb, lb)
	a = m.M
	b = m.StepsLeft
	if lc|base.B2i32(l2 == 0) != 0 {
		g = lc
		goto c
	}
	sk = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	aw = m.T0[sk].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if aw == 0 {
		j = c
		goto f
	}
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(aw))) = cY
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = cY
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(aw))) = 22
	m.StepsLeft = b - 1
	sm = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = sm
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	g = 0
	goto c
bv:
	k8 = 1
	m.StepsLeft = b - 1
	e6 = Fn10729(m, e, k8, k8)
	a = m.M
	b = m.StepsLeft
	k9 = 0
	if e6|base.B2i32(l2 == k9) == k9 {
		goto cA
	}
cB:
	if base.B2i32(l3 == 0)|e6 != 0 {
		g = e6
		goto c
	}
	sb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if sb != 2 {
		goto cC
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if sc == 2 {
		g = 0
		goto c
	}
	m.StepsLeft = b - 1
	e7 = Fn5999(m, e)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	if e7 != 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	si = Fn5346(m, l3, e)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	e8 = si
cE:
	if e8 < 0 {
		j = c
		goto f
	}
	if e8 != 0 {
		goto cF
	}
	la = 2
cG:
	g = la
	goto c
bw:
	k5 = 1
	m.StepsLeft = b - 1
	e4 = Fn10729(m, e, k5, k5)
	a = m.M
	b = m.StepsLeft
	k6 = 0
	if e4|base.B2i32(l2 == k6) == k6 {
		goto cH
	}
cI:
	if base.B2i32(l3 == 0)|e4 != 0 {
		g = e4
		goto c
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if rZ != 2 {
		goto cJ
	}
	m.StepsLeft = b - 1
	e5 = Fn5999(m, e)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if e5 != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	r5 = Fn5355(m, 0, k7, e, l3)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 3
	g = 0
	goto c
bx:
	rS = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	k1 = Fn5996(m, rS, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	if k1 < 0 {
		goto cM
	}
	k2 = 0
cN:
	k3 = 0
	if base.B2i32(l3 == k3)|base.B2i32(k1 < k3) != 0 {
		g = k2
		goto c
	}
	k4 = 0
	rU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if rU != 2 {
		g = k4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 4
	g = k4
	goto c
by:
	kL = 3
	kM = 1
	m.StepsLeft = b - 1
	kN = Fn10729(m, e, kM, kM)
	a = m.M
	b = m.StepsLeft
	if l3 == 0 {
		g = kL
		goto c
	}
	rI = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if rI == 0 {
		g = kL
		goto c
	}
	if kN != 0 {
		g = kN
		goto c
	}
	m.StepsLeft = b - 1
	bo = Fn5999(m, e)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if bo != 0 {
		goto cO
	}
	if at == 0 {
		goto E
	}
	kU = *(*int32)(unsafe.Add(a, uint32(at)+44))
	if kU == 0 {
		goto ay
	}
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	if kV == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	kW = Fn5112(m, kV, e)
	a = m.M
	b = m.StepsLeft
	if kW != 0 {
		e2 = kW
		goto az
	}
ay:
	rO = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if rO == 1 {
		goto E
	}
	kX = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if kX == 0 {
		goto E
	}
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+48))
	if kY == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	kZ = Fn5112(m, kY, e)
	a = m.M
	b = m.StepsLeft
	if kZ != 0 {
		e2 = kZ
		goto az
	}
E:
	m.StepsLeft = b - 1
	rP = Fn5176(m, e)
	a = m.M
	b = m.StepsLeft
	e2 = rP
az:
	e3 = e2
cP:
	k0 = 4
	if e3 == 0 {
		g = k0
		goto c
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(e3)+48))
	if rQ != 3 {
		g = k0
		goto c
	}
	rR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if rR != 2 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 5
	g = 0
	goto c
bz:
	if l3 == 0 {
		goto aA
	}
	rB = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if rB == 0 {
		goto aA
	}
	rC = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	rD = Fn5996(m, rC, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	if rD <= 0 {
		g = 1
		goto c
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if rF != 2 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 6
	g = 0
	goto c
bA:
	if e == 0 {
		goto cS
	}
	bl = e
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	ko = rf - 9
	if base.B2i32(23 < uint32(ko))|base.B2i32(int32(1)<<(uint(ko)%32)&8388627 == 0) != 0 {
		goto cU
	}
	bl = bl + 1
	goto cT
bB:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q3 != 0 {
		goto cV
	}
	kn = e
	cd = c
cW:
	if l2 == 0 {
		i = cd
		goto e
	}
	rb = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	as = m.T0[rb].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	if as == 0 {
		j = cd
		goto f
	}
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(as))) = cU
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = cU
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(as))) = 29
	m.StepsLeft = b - 1
	rd = Fn5022(m, kn)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = rd
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	i = cd
	goto e
bD:
	aZ = e
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	jY = jX - 9
	if int32(1)<<(uint(jY)%32)&8388627 != 0 {
		goto cY
	}
	jZ = 0
cZ:
	if jZ != 0 {
		goto c0
	}
	b8 = jX
	w = c9
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((b8-48)&255) < 10 {
		goto aB
	}
	switch b8&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aB
	default:
	}
	eJ = aZ + w + 1
	eK = b8
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = eK&255 - 9
	j2 = 0
	if base.B2i32(23 < uint32(j1))|base.B2i32(int32(1)<<(uint(j1)%32)&8388627 == j2) == j2 {
		goto c3
	}
	b9 = 0
	j3 = base.B2i32(eK&255|w&1 == b9)
	if base.B2i32(l2 == b9)|base.B2i32(j3 == b9) == b9 {
		goto c4
	}
	if j3 == 0 {
		h = c
		goto d
	}
	i = c
	goto e
Q:
	if l2 == 0 {
		i = c
		goto e
	}
	qI = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	F = m.T0[qI].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	if F == 0 {
		j = c
		goto f
	}
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = cS
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cS
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(F))) = 44
	qK = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	b5 = m.T0[qK].(func(*base.Module, int32) int32)(m, eC+eE+1)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	if b5 == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b5
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if jS != 0 {
		goto c6
	}
	jW = b5
c7:
	qP = 0
	*(*uint8)(unsafe.Add(a, uint32(jW))) = uint8(qP)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	i = c
	goto e
aC:
	if eB&3 != 0 {
		h = c
		goto d
	}
	eC = eB
	eD = jR
	eE = 0
	goto Q
c8:
	eu = b2
	ev = 0
	b4 = aW
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = 255
	if base.B2i32(uint32((b4-48)&jL) < 10)|base.B2i32(uint32((b4&-33-65)&jL) < 26) != 0 {
		h = c
		goto d
	}
	switch b4&255 - 43 {
	case 0, 4:
		h = c
		goto d
	default:
		bf = ev
	case 18:
		goto da
	}
db:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	jN = eu + 1
	if jM != 0 {
		eu = jN
		ev = bf
		b4 = jM
		goto c9
	}
	jO = 2
	jP = jN - jO
	ew = int32(uint32(ar)>>(uint(jO)%32)) * 3
	switch bf {
	case 0:
		eB = ar
		jR = ew
		goto aC
	case 1:
		goto dc
	case 2:
		goto dd
	default:
		h = c
		goto d
	}
aD:
	qH = base.I32_div_s(et, int32(4))
	eB = et
	jR = qH * 3
	goto aC
de:
	ar = 0
	b2 = e + 1
	aW = gM
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = 255
	b3 = aW & jI
	if uint32((aW-65)&jI) <= 25 {
		goto dg
	}
	if uint32((aW-97)&255) <= 25 {
		goto dh
	}
	if uint32((aW-48)&255) <= 9 {
		goto di
	}
	switch b3 - 43 {
	case 0:
		aX = 62
		goto y
	default:
	case 4:
		goto dj
	case 18:
		goto c8
	}
	aX = -1
y:
	jJ = ar + base.B2i32(uint32(aX) < 64)
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if jK != 0 {
		ar = jJ
		b2 = b2 + 1
		aW = jK
		goto df
	}
	et = jJ
	goto aD
bC:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 0
	bU = e
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	i5 = bd - 9
	i6 = 0
	if base.B2i32(23 < uint32(i5))|base.B2i32(int32(1)<<(uint(i5)%32)&8388627 == i6) == i6 {
		goto dl
	}
	pG = base.B2i32(bd == 45)
	d9 = bU + (pG | base.B2i32(bd == 43))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if 9 < uint32((ea-48)&255) {
		h = c
		goto d
	}
	if ea&255 == 48 {
		goto dm
	}
	i9 = d9
	ja = ea
dn:
	jb = 255
	be = i9 - base.B2i32(uint32((ja-58)&jb) < 246)
	jc = 0
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if uint32((pH-48)&jb) <= 9 {
		goto do
	}
	je = be
	bV = jc
dp:
	jf = bV + 4
	pJ = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	aG = m.T0[pJ].(func(*base.Module, int32) int32)(m, jf)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aG
	if aG == 0 {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = be
	m.StepsLeft = b - 1
	pL = Fn10564(m, aG, jf, 8679193, d - -64)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if bd == 45 {
		goto dq
	}
	jg = 43
dr:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(jg)
	ee = je
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	switch pN {
	case 0:
		goto dt
	default:
	case 9, 10, 13, 32:
		goto du
	}
g:
	qx = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[qx].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	h = c
	goto d
bl:
	dP = 0
	if e == dP {
		bc = -1
		goto z
	}
	bQ = e
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	iB = dQ - 9
	iC = 0
	if base.B2i32(23 < uint32(iB))|base.B2i32(int32(1)<<(uint(iB)%32)&8388627 == iC) == iC {
		goto dw
	}
	iD = 1
	iE = bQ + base.B2i32(dQ == 45)
	px = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if px != 80 {
		bc = iD
		goto z
	}
	iF = iE + 1
	py = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	if py == 0 {
		bc = iD
		goto z
	}
	pz = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	l = m.T0[pz].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if l == 0 {
		bc = -1
		goto z
	}
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = cR
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cR
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cR
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(l))) = 12
	v = dP
	aV = iF
	bb = 0
	N = dP
	O = az
	bz = float64(0)
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	switch bR {
	case 0:
		goto aE
	default:
	case 9, 10, 13, 32:
		goto dy
	}
	if 5 < uint32(bb) {
		goto h
	}
	if bR == 84 {
		goto dz
	}
	if bb == 3 {
		goto h
	}
	bS = bR
	dS = aV
	iH = bb
dA:
	iI = 0
	if 9 < uint32((bS-48)&255) {
		goto dB
	}
	dT = iI
	iJ = bS
	iK = dS
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748364 < dT {
		goto h
	}
	iL = dT * 10
	iM = iJ & 255
	if -2147483601-iM < iL {
		goto h
	}
	iN = 48
	iO = iL + iM - iN
	iP = 1
	dU = iK + iP
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if uint32((dV-iN)&255) < 10 {
		dT = iO
		iJ = dV
		iK = dU
		goto dC
	}
	t = iO
	dW = dV
	bT = dU
	dX = iP
dD:
	iQ = dW & 255
	if iQ != 46 {
		goto dE
	}
	iR = bT + 1
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+1)))
	if 9 < uint32((dY-48)&255) {
		d1 = dY
		d2 = iR
		d3 = dX
		gC = bz
		goto aF
	}
	iS = dY
	iT = iR
	n0 = float64(1)
	n1 = bz
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = 255
	iV = 48
	n2 = base.F64_div(n0, float64(10))
	n3 = base.F64_add(base.F64_mul(base.F64_convert_i32_u(iS&iU-iV), n2), n1)
	iW = 1
	dZ = iT + iW
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if uint32((d0-iV)&iU) < 10 {
		iS = d0
		iT = dZ
		n0 = n2
		n1 = n3
		goto dF
	}
	d1 = d0
	d2 = dZ
	d3 = iW
	gC = n3
aF:
	aC = iH
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[121]))))
	if pD != d1&255 {
		goto dH
	}
	if base.B2i32(d3 == 0)|base.B2i32(iQ == 46)&base.B2i32(aC != 5) != 0 {
		goto h
	}
	switch aC {
	case 0:
		goto dI
	case 1:
		goto dJ
	case 2:
		goto dK
	case 3:
		goto dL
	case 4:
		goto dM
	case 5:
		goto dN
	default:
		aD = v
		aE = N
		aF = O
	}
v:
	i2 = 1
	v = aD
	aV = d2 + i2
	bb = aC + i2
	N = aE
	O = aF
	bz = gC
	goto dx
bs:
	m.StepsLeft = b - 1
	iv = Fn10729(m, e, 1, 0)
	a = m.M
	b = m.StepsLeft
	if iv|base.B2i32(l2 == 0) != 0 {
		g = iv
		goto c
	}
	ps = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	ap = m.T0[ps].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	if ap == 0 {
		j = c
		goto f
	}
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = cQ
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = cQ
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ap))) = 20
	ba = e
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ix = iw - 9
	if int32(1)<<(uint(ix)%32)&8388627 != 0 {
		goto dP
	}
	iy = 0
dQ:
	if iy != 0 {
		goto dR
	}
	iz = iw
	bP = 0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch iz & 255 {
	case 0, 9, 10, 13, 32:
		goto dT
	default:
	}
	iA = 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(ba+bP+iA))))
	iz = pu
	bP = bP + iA
	goto dS
br:
	pp = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	pq = Fn5996(m, pp, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	g = base.B2i32(pq <= 0)
	goto c
bq:
	if e != 0 {
		goto dU
	}
	iu = -1
dV:
	if iu != 0 {
		h = c
		goto d
	}
	if l2 == 0 {
		i = c
		goto e
	}
	pl = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	ao = m.T0[pl].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	if ao == 0 {
		j = c
		goto f
	}
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(ao))) = cP
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = cP
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = cP
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(ao))) = 18
	m.StepsLeft = b - 1
	pn = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = pn
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao
	i = c
	goto e
bp:
	if c == 0 {
		goto dW
	}
	a7 = e
	a8 = c
dX:
	aU = 0
	if a7 == aU {
		a9 = aU
		goto F
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if h8 == 0 {
		a9 = aU
		goto F
	}
	h9 = 1
	dG = aU
	bO = h8
	dH = a7 + h9
	dI = h9
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 26 <= uint32((bO&223-65)&255) {
		goto dZ
	}
d0:
	dJ = dG + 1
	ib = dI
d1:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if ic != 0 {
		dG = dJ
		bO = ic
		dH = dH + 1
		dI = ib
		goto dY
	}
	a9 = base.B2i32(uint32(dJ-1) < 8)
F:
	if a9 == 0 {
		h = a8
		goto d
	}
	if l2 == 0 {
		i = a8
		goto e
	}
	pd = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	an = m.T0[pd].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if an == 0 {
		j = a8
		goto f
	}
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = cO
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = cO
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(an))) = 17
	m.StepsLeft = b - 1
	pf = Fn5022(m, a7)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = pf
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	i = a8
	goto e
bo:
	if l2 == 0 {
		i = c
		goto e
	}
	o8 = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	am = m.T0[o8].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	if am == 0 {
		j = c
		goto f
	}
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = cN
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = cN
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = cN
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(am))) = 16
	m.StepsLeft = b - 1
	pa = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = pa
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	i = c
	goto e
bn:
	A = e
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch h1 - 9 {
	case 0, 1, 4, 23:
		goto d3
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		h = c
		goto d
	case 39:
		goto d4
	case 40:
		goto d5
	default:
	}
	h2 = h1 - 102
	if h2 == 0 {
		goto d6
	}
	if h2 == 14 {
		goto d7
	}
	h = c
	goto d
bm:
	aT = c9
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = e + aT
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	h0 = bL - 9
	if base.B2i32(23 < uint32(h0))|base.B2i32(int32(1)<<(uint(h0)%32)&8388627 == 0) != 0 {
		goto cp
	}
	aT = aT + 1
	goto d8
bk:
	o = e
	di = e + 6
	dj = e + 5
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	hb = oy - 9
	hc = 0
	if base.B2i32(23 < uint32(hb))|base.B2i32(int32(1)<<(uint(hb)%32)&8388627 == hc) == hc {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o
	oz = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	k = m.T0[oz].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	if k == 0 {
		goto eb
	}
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cL
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cL
	*(*int64)(unsafe.Add(a, uint32(k))) = cL
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if dl == 45 {
		goto ec
	}
	if 9 < uint32((dl-48)&255) {
		bu = dl
		goto at
	}
	s = k + 8
	hF = d + 96
	K = 1
	u = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((hG-58)&255) < 246 {
		z = K
		goto j
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if uint32((hH-58)&255) < 246 {
		z = K
		goto j
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if oS != 58 {
		z = K
		goto j
	}
	hI = hG*10 + hH
	if 552 < uint32(hI) {
		goto ed
	}
	hJ = hI << 9 & 15872
	oT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dz = hJ | oT&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dz
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if uint32((hK-58)&255) < 246 {
		z = K
		goto j
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if uint32((hL-58)&255) < 246 {
		z = K
		goto j
	}
	hM = hK*10 + hL
	if 587 < uint32(hM) {
		goto ee
	}
	hN = hM<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = hN | dz&-1032193
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if oU != 58 {
		z = K
		goto j
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	if uint32((hO-58)&255) < 246 {
		z = K
		goto j
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if uint32((hP-58)&255) < 246 {
		z = K
		goto j
	}
	gA = base.F64_convert_i32_u(hO*10 + hP - 528)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = gA
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if oV != 46 {
		goto ef
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if 9 < uint32((hQ-48)&255) {
		z = K
		goto j
	}
	hR = u + 9
	hS = hQ
	nX = gA
	nY = float64(1)
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = 48
	nZ = base.F64_div(nY, float64(10))
	gB = base.F64_add(base.F64_mul(base.F64_convert_i32_u(hS-hT), nZ), nX)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = gB
	dA = hR + 1
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if uint32((hU-hT)&255) < 10 {
		hR = dA
		hS = hU
		nX = gB
		nY = nZ
		goto eg
	}
	hV = dA
	c6 = gB
eh:
	hW = 0
	hX = 12288
	if base.B2i32(base.B2i32(base.F64_ge(c6, float64(0)) == hW)|base.B2i32(dz&hX == hX) == hW)&base.F64_lt(c6, float64(60)) != 0 {
		goto aG
	}
	if hJ != 4096 {
		goto ei
	}
	if hN&1032192 != 0 {
		goto ej
	}
	if base.F64_eq(c6, float64(0)) != 0 {
		goto aG
	}
	aS = 2
A:
	if aS != 0 {
		goto x
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)+96))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	switch dB {
	case 0, 43, 45:
		goto av
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto x
	case 9, 10, 13, 32:
		goto ek
	default:
	}
	if dB == 90 {
		goto av
	}
	goto x
bj:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gT == 0 {
		h = c
		goto d
	}
	gU = gT
	aQ = e + 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch gU&255 - 9 {
	case 0, 1, 4, 23:
		goto em
	default:
	case 34:
		gV = aQ
		goto en
	case 36:
		goto eo
	}
	gV = aQ - 1
en:
	bE = gV
	gW = 43
ep:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if db == 0 {
		h = c
		goto d
	}
	if db == 48 {
		goto eq
	}
	dd = db
	H = bE
er:
	bF = 0
	if uint32((dd-48)&255) <= 9 {
		goto es
	}
	g1 = H
	g2 = dd
	a4 = bF
et:
	g3 = 255
	bG = g1 + base.B2i32(g2&g3 == 46)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if uint32((g4-48)&g3) <= 9 {
		goto eu
	}
	a5 = bF
	aR = bG
	g7 = g4
ev:
	if a5|a4 == 0 {
		goto ew
	}
	if base.B2i32(a5 == 0)|base.B2i32(uint32(aR) <= uint32(H)) != 0 {
		goto bV
	}
	bH = a5
	a6 = aR - 1
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if ox != 48 {
		goto ey
	}
	g8 = 1
	g9 = a6 - g8
	ha = bH - g8
	if uint32(H) < uint32(a6) {
		goto ez
	}
eA:
	aP = ha
	cF = g9 + 1
	goto C
bi:
	if l5 != 0 {
		goto eB
	}
	gS = e
	bD = c
eC:
	if l2 == 0 {
		i = bD
		goto e
	}
	or = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	ak = m.T0[or].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	if ak == 0 {
		j = bD
		goto f
	}
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = cK
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = cK
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	m.StepsLeft = b - 1
	ot = Fn5022(m, gS)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ot
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	i = bD
	goto e
bh:
	gO = 0
	if base.B2i32(l2 == gO)|base.B2i32(l6 == gO) != 0 {
		i = c
		goto e
	}
	om = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	aj = m.T0[om].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if aj == 0 {
		j = c
		goto f
	}
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(aj))) = cJ
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	if c != 0 {
		goto eD
	}
	gP = e
eE:
	if l5 != 0 {
		goto eF
	}
	gQ = e
eG:
	m.StepsLeft = b - 1
	oo = Fn5022(m, gQ)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = oo
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj
	i = c
	goto e
bF:
	gN = 0
	if base.B2i32(l2 == gN)|base.B2i32(l6 == gN) != 0 {
		i = c
		goto e
	}
	oi = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	ai = m.T0[oi].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if ai == 0 {
		j = c
		goto f
	}
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(ai))) = cI
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = cI
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = cI
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(ai))) = 46
	m.StepsLeft = b - 1
	ok = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ok
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	i = c
	goto e
bE:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gM != 0 {
		goto de
	}
	et = 0
	goto aD
eD:
	gP = c
	goto eE
eF:
	gQ = gP
	goto eG
eB:
	m.StepsLeft = b - 1
	da = Fn5989(m, e)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	if da != 0 {
		goto eH
	}
	gR = e
eI:
	gS = gR
	bD = da
	goto eC
eH:
	gR = da
	goto eI
eo:
	bE = aQ
	gW = 45
	goto ep
em:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	gU = ov
	aQ = aQ + 1
	goto el
eq:
	gX = bE
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = gX + 1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if gY == 48 {
		gX = dc
		goto eJ
	}
	dd = gY
	H = dc
	goto er
es:
	de = bF
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = 1
	df = de + gZ
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(de+H+gZ))))
	if uint32((g0-48)&255) < 10 {
		de = df
		goto eK
	}
	g1 = H + df
	g2 = g0
	a4 = df
	goto et
eu:
	dg = bF
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = 1
	dh = dg + g5
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bG+dg+g5))))
	if uint32((g6-48)&255) < 10 {
		dg = dh
		goto eL
	}
	a5 = dh
	aR = dh + bG
	g7 = g6
	goto ev
ew:
	if e == H {
		h = c
		goto d
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(H-1))))
	if ow == 48 {
		aP = 0
		cF = aR
		goto C
	}
	h = c
	goto d
ey:
	aP = bH
	cF = a6 + 1
	goto C
ez:
	if bH != 1 {
		bH = ha
		a6 = g9
		goto ex
	}
	goto eA
ea:
	dk = 1
	o = o + dk
	di = di + dk
	dj = dj + dk
	goto d9
eb:
	g = -1
	goto c
eM:
	if dn == 90 {
		goto ae
	}
	goto b
aH:
	af = 7
	goto m
ec:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if oB != 45 {
		goto x
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if dm == 45 {
		goto eN
	}
	if uint32((dm-58)&255) < 246 {
		goto b
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if uint32((hh-58)&255) < 246 {
		goto b
	}
	hi = dm*10 + hh
	if 11 < uint32(hi-529) {
		goto b
	}
	p = k + 8
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hi - 528
	dp = o + 4
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = dp
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if hj != 45 {
		gi = hj
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o + 5
	hk = d + 96
	hl = 1
	dq = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if uint32((hm-58)&255) < 246 {
		bI = hl
		goto R
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+1)))
	if uint32((hn-58)&255) < 246 {
		bI = hl
		goto R
	}
	ho = hm*10 + hn
	if 30 < uint32(ho-529) {
		bI = 2
		goto R
	}
	oD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = oD&-497 + ho<<4 - 8448
	*(*int32)(unsafe.Add(a, uint32(hk))) = dq + 2
	bI = 0
R:
	if bI != 0 {
		goto D
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d)+96))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if bJ == 58 {
		goto D
	}
	dr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	oE = base.I32_rem_s(dr, int32(100))
	hq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hr = hq & 15
	hs = int32(uint32(hq)>>4) & 31
	ds = 0
	oF = base.I32_rem_s(dr, int32(400))
	if base.B2i32(dr&3 == ds)&base.B2i32(oE != ds) != 0 {
		goto eO
	}
	ht = oF
eP:
	if ht == 0 {
		goto eQ
	}
	oH = *(*int32)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[123])))
	if uint32(oH) < uint32(hs) {
		goto D
	}
eR:
	switch bJ {
	case 0, 43, 45:
		goto eS
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto b
	case 9, 10, 13, 32:
		goto eT
	default:
	}
	if bJ != 90 {
		goto b
	}
eS:
	hu = d + 96
	aA = 1
	I = *(*int32)(unsafe.Add(a, uint32(hu)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch bK - 43 {
	case 0, 2:
		goto eU
	case 1:
		J = aA
		goto s
	default:
	}
	if bK != 90 {
		goto eV
	}
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	hv = 1
	oL = oK&57344 | hv
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(oL)
	dv = I + hv
aI:
	*(*int32)(unsafe.Add(a, uint32(hu))) = dv
	J = 0
s:
	dw = J
aJ:
	if dw != 0 {
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+96))
	dx = oP
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	switch oQ {
	case 0:
		goto aH
	default:
		goto b
	case 9, 10, 13, 32:
		goto eX
	}
eN:
	if bC == 6 {
		goto b
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if uint32((hd-58)&255) < 246 {
		goto b
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if uint32((he-58)&255) < 246 {
		goto b
	}
	hf = hd*10 + he
	if 30 < uint32(hf-529) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hf<<4 - 8448
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o + 5
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	switch dn {
	case 0, 43, 45:
		goto ae
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto b
	case 9, 10, 13, 32:
	default:
		goto eM
	}
	hg = dn
	do = di
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hg & 255 {
	case 0:
		goto ad
	default:
		goto b
	case 9, 10, 13, 32:
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	hg = oC
	do = do + 1
	goto eY
eO:
	ht = ds
	goto eP
eQ:
	oG = *(*int32)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[124])))
	if uint32(hs) <= uint32(oG) {
		goto eR
	}
	goto D
eT:
	dy = hp + 1
	hE = bJ
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hE & 255 {
	case 0:
		goto aH
	default:
		goto b
	case 9, 10, 13, 32:
		goto e0
	}
eU:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if uint32((hw-58)&255) < 246 {
		J = aA
		goto s
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if uint32((hx-58)&255) < 246 {
		J = aA
		goto s
	}
	hy = hw*10 + hx
	if 551 < uint32(hy) {
		goto e1
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if oM != 58 {
		J = aA
		goto s
	}
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	dt = hy*120 + 2176 | oN&-8191
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(dt)
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if uint32((hz-58)&255) < 246 {
		J = aA
		goto s
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if uint32((hA-58)&255) < 246 {
		J = aA
		goto s
	}
	hB = hz*10 + hA
	if 587 < uint32(hB) {
		goto e2
	}
	hC = dt + hB<<1 - 1056
	if bK == 45 {
		goto e3
	}
	du = hC
e4:
	hD = du&8190 | dt&-8191
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(hD)
	if 1680 < uint32(base.I32_extend16_s(du<<3)>>4+840) {
		J = 2
		goto s
	}
	oO = hD | 1
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(oO)
	dv = I + 6
	goto aI
eV:
	if bK != 0 {
		J = aA
		goto s
	}
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	oJ = oI & 57344
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(oJ)
	dv = I
	goto aI
e1:
	dw = 2
	goto aJ
e2:
	dw = 2
	goto aJ
e3:
	du = 0 - hC&8190
	goto e4
eX:
	dx = dx + 1
	goto eW
e0:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	dy = dy + 1
	hE = oR
	goto eZ
j:
	aS = z
	goto A
ed:
	aS = 2
	goto A
ee:
	aS = 2
	goto A
ef:
	hV = u + 8
	c6 = gA
	goto eh
aG:
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	if 1680 < uint32(base.I32_extend16_s(oW<<3)>>4+840) {
		z = 2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = hV
	z = 0
	goto j
ei:
	aS = 2
	goto A
ej:
	aS = 2
	goto A
ek:
	dC = hY + 1
	hZ = dB
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hZ & 255 {
	case 0:
		goto as
	default:
		goto b
	case 9, 10, 13, 32:
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dC = dC + 1
	hZ = oX
	goto e5
G:
	h4 = A + bM
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if h5 == 0 {
		goto aK
	}
	dE = h4 + 1
	h6 = h5
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch h6 & 255 {
	case 0:
		goto aK
	default:
		h = c
		goto d
	case 9, 10, 13, 32:
		goto e7
	}
d5:
	h3 = 1
	bM = h3
	bN = h3
	goto G
d4:
	bM = 1
	bN = 0
	goto G
d6:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	if o1 != 97 {
		h = c
		goto d
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	if o2 != 108 {
		h = c
		goto d
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	if o3 != 115 {
		h = c
		goto d
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	if o4 != 101 {
		h = c
		goto d
	}
	bM = 5
	bN = 0
	goto G
d7:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	if oY != 114 {
		h = c
		goto d
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	if oZ != 117 {
		h = c
		goto d
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	if o0 != 101 {
		h = c
		goto d
	}
	bM = 4
	bN = 1
	goto G
d3:
	A = A + 1
	goto d2
aK:
	if l2 == 0 {
		i = c
		goto e
	}
	o6 = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	al = m.T0[o6].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if al == 0 {
		j = c
		goto f
	}
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(al))) = cM
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = cM
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(al))) = 15
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	i = c
	goto e
e7:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dE = dE + 1
	h6 = o5
	goto e6
dW:
	m.StepsLeft = b - 1
	dF = Fn5990(m, e)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	if dF != 0 {
		goto e8
	}
	h7 = e
e9:
	a7 = h7
	a8 = dF
	goto dX
e8:
	h7 = dF
	goto e9
fa:
	ia = 0
	if uint32(dG-9) < 4294967288 {
		a9 = aU
		goto F
	}
	dJ = ia
	ib = ia
	goto d1
dZ:
	if bO == 45 {
		goto fa
	}
	if dI|base.B2i32(10 <= uint32((bO-48)&255)) != 0 {
		a9 = aU
		goto F
	}
	goto d0
dU:
	D = e
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	id = ph - 9
	ie = 0
	if base.B2i32(23 < uint32(id))|base.B2i32(int32(1)<<(uint(id)%32)&8388627 == ie) == ie {
		goto fc
	}
	ig = -1
	dK = 0
	pi = m.G0
	E = pi - 16
	m.G0 = E
	ih = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if ih < dK {
		goto fd
	}
	ij = ih & 255
	if dK == ij {
		L = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1
	ik = ij
fe:
	il = 0
	m.StepsLeft = b - 1
	pj = Fn6068(m, ik, il)
	a = m.M
	b = m.StepsLeft
	if pj != 0 {
		goto ff
	}
	L = D
w:
	m.G0 = E + 16
	if base.B2i32(L == 0)|base.B2i32(D == L) != 0 {
		goto fg
	}
	dO = L
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	ir = iq - 9
	is = 0
	if base.B2i32(23 < uint32(ir))|base.B2i32(int32(1)<<(uint(ir)%32)&8388627 == is) == is {
		goto fi
	}
	it = iq
fj:
	iu = it
	goto dV
fc:
	D = D + 1
	goto fb
fd:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 4
	m.StepsLeft = b - 1
	ii = Fn5039(m, D, E+12)
	a = m.M
	b = m.StepsLeft
	if 0 <= ii {
		ik = ii
		goto fe
	}
	L = D
	goto w
ff:
	dL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(ig) < uint32(dL) {
		goto fk
	}
	aB = D + dL
	dM = ig - dL
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	if 0 <= im {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 4
	m.StepsLeft = b - 1
	io = Fn5039(m, aB, E+12)
	a = m.M
	b = m.StepsLeft
	if io < 0 {
		L = aB
		goto w
	}
	ip = io
fn:
	m.StepsLeft = b - 1
	pk = Fn6068(m, ip, il)
	a = m.M
	b = m.StepsLeft
	if pk == 0 {
		L = aB
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if !(uint32(dM) < uint32(dN)) {
		aB = aB + dN
		dM = dM - dN
		goto fl
	}
fk:
	L = 0
	goto w
fm:
	in = im & 255
	if dK == in {
		L = aB
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1
	ip = in
	goto fn
fg:
	it = 1
	goto fj
fi:
	dO = dO + 1
	goto fh
dP:
	iy = base.B2i32(uint32(ix) <= 23)
	goto dQ
dR:
	ba = ba + 1
	goto dO
dT:
	m.StepsLeft = b - 1
	pv = Fn5021(m, ba, bP)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = pv
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	g = 0
	goto c
S:
	g = d8
	goto c
z:
	d8 = bc
	goto S
dw:
	bQ = bQ + 1
	goto dv
h:
	m.StepsLeft = b - 1
	Fn5987(m, l)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	bc = 1
	goto z
fo:
	d7 = base.I32_div_s(N, int32(86400))
	if d7^2147483647 < v {
		goto h
	}
	i3 = d7 + v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i3
	n4 = base.F64_add(bz, base.F64_convert_i32_s(N-d7*86400))
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = n4
	if dQ == 45 {
		goto fp
	}
fq:
	if l2 != 0 {
		goto fr
	}
	m.StepsLeft = b - 1
	Fn5987(m, l)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	d8 = 0
	goto S
aE:
	goto fo
dy:
	iG = bR
	dR = aV + 1
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch iG & 255 {
	case 0:
		goto aE
	default:
		goto h
	case 9, 10, 13, 32:
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	iG = pB
	dR = dR + 1
	goto fs
dz:
	if 3 < uint32(bb) {
		goto h
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	bS = pC
	dS = aV + 1
	iH = 3
	goto dA
dB:
	t = iI
	dW = bS
	bT = dS
	dX = 0
	goto dD
dE:
	d1 = dW
	d2 = bT
	d3 = dX
	gC = bz
	goto aF
dH:
	switch aC - 2 {
	case 0, 3:
		goto h
	default:
		aC = aC + 1
		goto dG
	}
dN:
	d6 = base.I32_div_s(t, int32(86400))
	if d6^2147483647 < v {
		goto h
	}
	i1 = d6 + v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i1
	aD = i1
	aE = t - d6*86400 + N
	aF = O
	goto v
dM:
	d5 = base.I32_div_s(t, int32(1440))
	if d5^2147483647 < v {
		goto h
	}
	i0 = d5 + v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i0
	aD = i0
	aE = (t-d5*1440)*60 + N
	aF = O
	goto v
dL:
	d4 = base.I32_div_s(t, int32(24))
	if d4^2147483647 < v {
		goto h
	}
	iZ = d4 + v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iZ
	aD = iZ
	aE = (t - d4*24) * 3600
	aF = O
	goto v
dK:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	aD = t
	aE = N
	aF = O
	goto v
dJ:
	if t^2147483647 < O {
		goto h
	}
	iY = t + O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iY
	aD = v
	aE = N
	aF = iY
	goto v
dI:
	if 178956970 < t {
		goto h
	}
	iX = t * 12
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iX
	aD = v
	aE = N
	aF = iX
	goto v
fp:
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_neg(n4)
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i4 - i3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i4 - O
	goto fq
fr:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	d8 = 0
	goto S
dl:
	bU = bU + 1
	goto dk
dm:
	i7 = d9
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = i7 + 1
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if i8 == 48 {
		i7 = eb
		goto ft
	}
	i9 = eb
	ja = i8
	goto dn
do:
	ec = jc
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = 1
	ed = ec + jd
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(ec+be+jd))))
	if uint32((pI-48)&255) < 10 {
		ec = ed
		goto fu
	}
	je = be + ed
	bV = ed
	goto dp
dq:
	jg = 45
	goto dr
i:
	if l2 != 0 {
		goto fv
	}
	qD = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[qD].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	i = c
	goto e
fw:
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch pO - 31 {
	case 0:
		goto fx
	case 1:
		goto fy
	case 2:
		goto fz
	case 3:
		goto fA
	case 4:
		goto fB
	case 5:
		goto fC
	case 6:
		goto fD
	case 7:
		goto fE
	case 8:
		goto fF
	case 9:
		goto fG
	case 10:
		goto fH
	case 11:
		goto fI
	default:
		goto i
	}
dt:
	goto fw
du:
	ee = ee + 1
	goto ds
fx:
	m.StepsLeft = b - 1
	qv = Fn5997(m, d+96, 0)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	if qv <= 0 {
		goto i
	}
	goto g
fI:
	jH = d + 96
	m.StepsLeft = b - 1
	qr = Fn5997(m, jH, 255)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if 0 < qr {
		goto g
	}
	m.StepsLeft = b - 1
	qt = Fn5997(m, jH, 0)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if qt < 0 {
		goto g
	}
	goto i
fG:
	jG = d + 96
	m.StepsLeft = b - 1
	qn = Fn5997(m, jG, 65535)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	if 0 < qn {
		goto g
	}
	m.StepsLeft = b - 1
	qp = Fn5997(m, jG, 0)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if 0 <= qp {
		goto i
	}
	goto g
fC:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4294967306
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 10466296
	ep = d + 96
	jA = d + 84
	eq = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(ep)))
	jC = jB + 1
	m.StepsLeft = b - 1
	qi = Fn10589(m, jC, 8679800)
	a = m.M
	b = m.StepsLeft
	if qi != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	qj = Fn10589(m, eq+1, 8679800)
	a = m.M
	b = m.StepsLeft
	if qj != 0 {
		goto aL
	}
	b1 = 0
T:
	if 0 < b1 {
		goto g
	}
	m.StepsLeft = b - 1
	ql = Fn5997(m, ep, 0)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if 0 <= ql {
		goto i
	}
	goto g
fH:
	jz = d + 96
	m.StepsLeft = b - 1
	qe = Fn5997(m, jz, 127)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if 0 < qe {
		goto g
	}
	m.StepsLeft = b - 1
	qg = Fn5997(m, jz, -128)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	if 0 <= qg {
		goto i
	}
	goto g
fF:
	jy = d + 96
	m.StepsLeft = b - 1
	qa = Fn5997(m, jy, 32767)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	if 0 < qa {
		goto g
	}
	m.StepsLeft = b - 1
	qc = Fn5997(m, jy, -32768)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	if 0 <= qc {
		goto i
	}
	goto g
fB:
	jx = d + 96
	m.StepsLeft = b - 1
	p6 = Fn5997(m, jx, 2147483647)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	if 0 < p6 {
		goto g
	}
	m.StepsLeft = b - 1
	p8 = Fn5997(m, jx, -2147483648)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if 0 <= p8 {
		goto i
	}
	goto g
fE:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4294967316
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 10466272
	el = d + 96
	jr = d + 84
	em = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(el)))
	jt = js + 1
	m.StepsLeft = b - 1
	p1 = Fn10589(m, jt, 8679800)
	a = m.M
	b = m.StepsLeft
	if p1 != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	p2 = Fn10589(m, em+1, 8679800)
	a = m.M
	b = m.StepsLeft
	if p2 != 0 {
		goto aM
	}
	b0 = 0
U:
	if 0 < b0 {
		goto g
	}
	m.StepsLeft = b - 1
	p4 = Fn5997(m, el, 0)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	if 0 <= p4 {
		goto i
	}
	goto g
fD:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4294967315
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 10466208
	bW = d + 96
	bX = d + 84
	ef = *(*int32)(unsafe.Add(a, uint32(bX)))
	jh = *(*int32)(unsafe.Add(a, uint32(bW)))
	ji = jh + 1
	m.StepsLeft = b - 1
	pV = Fn10589(m, ji, 8679800)
	a = m.M
	b = m.StepsLeft
	if pV != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	pW = Fn10589(m, ef+1, 8679800)
	a = m.M
	b = m.StepsLeft
	if pW != 0 {
		goto aN
	}
	bY = 0
V:
	if 0 < bY {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 10466240
	ei = *(*int32)(unsafe.Add(a, uint32(bX)))
	jm = *(*int32)(unsafe.Add(a, uint32(bW)))
	jn = jm + 1
	m.StepsLeft = b - 1
	pY = Fn10589(m, jn, 8679800)
	a = m.M
	b = m.StepsLeft
	if pY != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	pZ = Fn10589(m, ei+1, 8679800)
	a = m.M
	b = m.StepsLeft
	if pZ != 0 {
		goto aO
	}
	bZ = 0
W:
	if 0 <= bZ {
		goto i
	}
	goto g
fz:
	m.StepsLeft = b - 1
	pT = Fn5997(m, d+96, 0)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if 0 <= pT {
		goto i
	}
	goto g
fy:
	m.StepsLeft = b - 1
	pR = Fn5997(m, d+96, 0)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	if pR < 0 {
		goto i
	}
	goto g
fA:
	if bd == 45 {
		goto g
	}
	m.StepsLeft = b - 1
	pP = Fn5997(m, d+96, 0)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	if 0 < pP {
		goto i
	}
	goto g
aN:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if eg != jj {
		goto fJ
	}
	if eg == 45 {
		goto fK
	}
	eh = 1
fL:
	jk = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if jk != jl {
		goto fM
	}
	m.StepsLeft = b - 1
	pX = Fn10589(m, ji, ef+1)
	a = m.M
	b = m.StepsLeft
	bY = pX * eh
	goto V
fJ:
	bY = jj - eg
	goto V
fK:
	eh = -1
	goto fL
fM:
	bY = (jk - jl) * eh
	goto V
aO:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if ej != jo {
		goto fN
	}
	if ej == 45 {
		goto fO
	}
	ek = 1
fP:
	jp = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if jp != jq {
		goto fQ
	}
	m.StepsLeft = b - 1
	p0 = Fn10589(m, jn, ei+1)
	a = m.M
	b = m.StepsLeft
	bZ = p0 * ek
	goto W
fN:
	bZ = jo - ej
	goto W
fO:
	ek = -1
	goto fP
fQ:
	bZ = (jp - jq) * ek
	goto W
aM:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if en != ju {
		goto fR
	}
	if en == 45 {
		goto fS
	}
	eo = 1
fT:
	jv = *(*int32)(unsafe.Add(a, uint32(el)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	if jv != jw {
		goto fU
	}
	m.StepsLeft = b - 1
	p3 = Fn10589(m, jt, em+1)
	a = m.M
	b = m.StepsLeft
	b0 = p3 * eo
	goto U
fR:
	b0 = ju - en
	goto U
fS:
	eo = -1
	goto fT
fU:
	b0 = (jv - jw) * eo
	goto U
aL:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if er != jD {
		goto fV
	}
	if er == 45 {
		goto fW
	}
	es = 1
fX:
	jE = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	if jE != jF {
		goto fY
	}
	m.StepsLeft = b - 1
	qk = Fn10589(m, jC, eq+1)
	a = m.M
	b = m.StepsLeft
	b1 = qk * es
	goto T
fV:
	b1 = jD - er
	goto T
fW:
	es = -1
	goto fX
fY:
	b1 = (jE - jF) * es
	goto T
fZ:
	qF = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[qF].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	j = c
	goto f
fv:
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	qA = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	aq = m.T0[qA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	if aq == 0 {
		goto fZ
	}
	gy = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = gy
	*(*int64)(unsafe.Add(a, uint32(aq))) = gy
	uM = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = gy
	qC = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = qC
	*(*int32)(unsafe.Add(a, uint32(aq))) = qz
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	i = c
	goto e
dg:
	aX = b3 - 65
	goto y
dh:
	aX = b3 - 71
	goto y
di:
	aX = b3 + 4
	goto y
dj:
	aX = 63
	goto y
da:
	bf = ev + 1
	goto db
dd:
	if ar&3 != 2 {
		h = c
		goto d
	}
	ez = jP
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if uint32((bh-65)&255) < 26 {
		eA = -65
		goto aP
	}
	if uint32((bh-97)&255) < 26 {
		eA = -71
		goto aP
	}
	if 10 <= uint32((bh-48)&255) {
		goto f1
	}
	eA = 4
aP:
	if (eA+bh)&15 != 0 {
		h = c
		goto d
	}
	eC = ar
	eD = ew + 1
	eE = bf
	goto Q
dc:
	jQ = 3
	if ar&jQ != jQ {
		h = c
		goto d
	}
	ex = jP
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if uint32((bg-65)&255) < 26 {
		ey = -65
		goto aQ
	}
	if uint32((bg-97)&255) < 26 {
		ey = -71
		goto aQ
	}
	if 10 <= uint32((bg-48)&255) {
		goto f3
	}
	ey = 4
aQ:
	if (ey+bg)&3 != 0 {
		h = c
		goto d
	}
	eC = ar
	eD = ew + 2
	eE = bf
	goto Q
f3:
	switch bg - 43 {
	case 0, 4:
		h = c
		goto d
	default:
		ex = ex - 1
		goto f2
	}
f1:
	switch bh - 43 {
	case 0, 4:
		h = c
		goto d
	default:
		ez = ez - 1
		goto f0
	}
c5:
	b6 = 0
	m.StepsLeft = b - 1
	Fn5484(m, b6, b6, b6, 15, b6)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[qN].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	h = c
	goto d
c6:
	eF = e + 1
	b7 = b5
	eG = jS
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = 255
	aY = eG & jT
	jU = aY - 65
	if uint32(jU&jT) <= 25 {
		eH = jU
		goto aR
	}
	if uint32((aY-97)&255) <= 25 {
		bi = aY - 71
		goto H
	}
	if uint32((aY-48)&255) <= 9 {
		bi = aY + 4
		goto H
	}
	switch aY - 43 {
	case 0:
		eH = 62
		goto aR
	default:
	case 4:
		goto f5
	case 18:
		goto f6
	}
	eH = -1
aR:
	bi = eH
H:
	if 0 <= bi {
		goto f7
	}
	eI = b7
f8:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if jV != 0 {
		eF = eF + 1
		b7 = eI
		eG = jV
		goto f4
	}
	jW = eI
	goto c7
f6:
	bi = 64
	goto H
f5:
	bi = 63
	goto H
f7:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(eG)
	eI = b7 + 1
	goto f8
cY:
	jZ = base.B2i32(uint32(jY) <= 23)
	goto cZ
c0:
	aZ = aZ + 1
	goto cX
aB:
	j0 = 1
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+w+j0))))
	b8 = qQ
	w = w + j0
	goto c1
c3:
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	eJ = eJ + 1
	eK = qR
	goto c2
c4:
	qS = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	G = m.T0[qS].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	if G == 0 {
		j = c
		goto f
	}
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = cT
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cT
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cT
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(G))) = 43
	m.StepsLeft = b - 1
	bj = Fn5021(m, aZ, w)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if bj == 0 {
		goto f9
	}
	if w == 0 {
		goto aS
	}
	j4 = w & 2
	if j4 != 0 {
		goto ga
	}
	j7 = bj
	j8 = w
gb:
	if uint32(w) < 4 {
		goto aS
	}
	aH = j7
	j9 = j8 + 4
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if 97 <= uint32(ka) {
		goto gd
	}
ge:
	kb = aH + 1
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(kb))))
	if 97 <= uint32(kc) {
		goto gf
	}
gg:
	kd = aH + 2
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	if 97 <= uint32(ke) {
		goto gh
	}
gi:
	kf = aH + 3
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	if 97 <= uint32(kg) {
		goto gj
	}
gk:
	eM = 4
	kh = j9 - eM
	if eM < kh {
		aH = aH + eM
		j9 = kh
		goto gc
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = int32(uint32(w) >> 1)
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	i = c
	goto e
f9:
	ca = 0
	m.StepsLeft = b - 1
	Fn5484(m, ca, ca, ca, 15, ca)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[qW].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	h = c
	goto d
ga:
	eL = 0
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = bj + eL
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	if 97 <= uint32(j6) {
		goto gm
	}
gn:
	cb = eL + 1
	if j4 != cb {
		eL = cb
		goto gl
	}
	j7 = bj + cb
	j8 = w - cb
	goto gb
gm:
	qY = j6 - 32
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(qY)
	goto gn
gd:
	qZ = ka - 32
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(qZ)
	goto ge
gf:
	q0 = kc - 32
	*(*uint8)(unsafe.Add(a, uint32(kb))) = uint8(q0)
	goto gg
gh:
	q1 = ke - 32
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(q1)
	goto gi
gj:
	q2 = kg - 32
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(q2)
	goto gk
cV:
	if c == 0 {
		goto gp
	}
	eO = e
	cc = c
gq:
	m.StepsLeft = b - 1
	bk = Fn5022(m, eO)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if bk == 0 {
		j = cc
		goto f
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if kj != 0 {
		goto gr
	}
gs:
	m.StepsLeft = b - 1
	km = Fn5163(m, bk)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[q8].(func(*base.Module, int32))(m, bk)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	if km == 0 {
		h = cc
		goto d
	}
	m.StepsLeft = b - 1
	Fn5152(m, km)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	kn = eO
	cd = cc
	goto cW
gp:
	m.StepsLeft = b - 1
	eN = Fn5990(m, e)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	if eN != 0 {
		goto gt
	}
	ki = e
gu:
	eO = ki
	cc = eN
	goto gq
gt:
	ki = eN
	goto gu
gr:
	eP = kj
	eQ = bk
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((eP-127)&255) < 162 {
		goto aT
	}
	switch eP&255 - 34 {
	case 0, 5, 26, 28, 58, 60, 62, 89, 90, 91:
		goto aT
	default:
	}
gw:
	kk = eQ + 1
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	if kl != 0 {
		eP = kl
		eQ = kk
		goto gv
	}
	goto gs
aT:
	q6 = 95
	*(*uint8)(unsafe.Add(a, uint32(eQ))) = uint8(q6)
	goto gw
X:
	kD = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if kD == 0 {
		goto gx
	}
	if cg != 0 {
		g = cg
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+44))
	eX = 0
	if kE == eX {
		eY = eX
		goto aU
	}
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+36))
	if kF == 0 {
		eY = eX
		goto aU
	}
	m.StepsLeft = b - 1
	rq = Fn5112(m, kF, e)
	a = m.M
	b = m.StepsLeft
	eY = rq
aU:
	if eY == 0 {
		goto gy
	}
	kI = 0
	if l2 == kI {
		g = kI
		goto c
	}
gz:
	rt = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	P = m.T0[rt].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	if P != 0 {
		goto gA
	}
	if a1 != 0 {
		goto gB
	}
gC:
	if a0 == 0 {
		j = c
		goto f
	}
	rz = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[rz].(func(*base.Module, int32))(m, a0)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	j = c
	goto f
aV:
	ku = 0
	if eV|base.B2i32(l3 == ku) == ku {
		goto gD
	}
	kC = 0
	if l3 != 0 {
		a0 = kC
		a1 = kC
		cg = eV
		goto X
	}
	g = 3
	goto c
cS:
	eV = -1
	goto aV
cU:
	eR = 1
	m.StepsLeft = b - 1
	bm = Fn6067(m, bl, -1, eR)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bm == 0)|base.B2i32(bl == bm) != 0 {
		eU = eR
		goto Y
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if rg == 58 {
		goto gE
	}
	kr = bm
gF:
	eT = kr
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	kt = ks - 9
	if base.B2i32(23 < uint32(kt))|base.B2i32(int32(1)<<(uint(kt)%32)&8388627 == 0) != 0 {
		goto gH
	}
	eT = eT + 1
	goto gG
Y:
	eV = eU
	goto aV
gE:
	kp = 1
	kq = bm + kp
	m.StepsLeft = b - 1
	eS = Fn6067(m, kq, -1, kp)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(eS == 0)|base.B2i32(kq == eS) != 0 {
		eU = eR
		goto Y
	}
	kr = eS
	goto gF
gH:
	eU = base.B2i32(ks&255 != 0)
	goto Y
gD:
	m.StepsLeft = b - 1
	ce = Fn5383(m, e, d+96)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if kv == 0 {
		goto gI
	}
	m.StepsLeft = b - 1
	kx = Fn5465(m, l3, kv)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	eW = 0
	ky = base.B2i32(kx == eW)
	if base.B2i32(l2 == eW)|ky != 0 {
		bn = ky
		cf = eW
		goto aW
	}
	rj = *(*int32)(unsafe.Add(a, uint32(kx)+8))
	m.StepsLeft = b - 1
	rk = Fn5022(m, rj)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	bn = 0
	cf = rk
aW:
	kz = 0
	if bn != 0 {
		goto gJ
	}
	kA = l2
gK:
	if base.B2i32(ce == kz)|kA == 0 {
		goto gL
	}
gM:
	kB = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if kB == 0 {
		a0 = cf
		a1 = ce
		cg = bn
		goto X
	}
	ro = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[ro].(func(*base.Module, int32))(m, kB)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	a0 = cf
	a1 = ce
	cg = bn
	goto X
gI:
	kw = 0
	bn = kw
	cf = kw
	goto aW
gJ:
	kA = kz
	goto gK
gL:
	rm = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[rm].(func(*base.Module, int32))(m, ce)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto gM
gx:
	g = 3
	goto c
gy:
	rr = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(rr)+48))
	if eZ == 0 {
		goto gN
	}
	e0 = 0
	if eZ == e0 {
		ch = e0
		goto aX
	}
	kG = *(*int32)(unsafe.Add(a, uint32(eZ)+36))
	if kG == 0 {
		ch = e0
		goto aX
	}
	m.StepsLeft = b - 1
	rs = Fn5112(m, kG, e)
	a = m.M
	b = m.StepsLeft
	ch = rs
aX:
	kH = base.B2i32(ch == 0)
	if ch == 0 {
		g = kH
		goto c
	}
	if l2 != 0 {
		goto gz
	}
	g = kH
	goto c
gN:
	g = 1
	goto c
gA:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = cV
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = cV
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(P))) = 28
	if a1 != 0 {
		goto gO
	}
	m.StepsLeft = b - 1
	rv = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	kJ = rv
gP:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = kJ
	if a0 != 0 {
		goto gQ
	}
gR:
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	g = 0
	goto c
gO:
	kJ = a1
	goto gP
gQ:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a0
	goto gR
gB:
	rx = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[rx].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	goto gC
aA:
	kK = 3
	if c == 0 {
		ag = kK
		goto l
	}
	rG = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[rG].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	ag = kK
	goto l
cR:
	g = 0
	goto c
cO:
	if at == 0 {
		goto I
	}
	kO = *(*int32)(unsafe.Add(a, uint32(at)+44))
	if kO == 0 {
		goto aY
	}
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+48))
	if kP == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	kQ = Fn5112(m, kP, bo)
	a = m.M
	b = m.StepsLeft
	if kQ != 0 {
		e1 = kQ
		goto aZ
	}
aY:
	rK = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if rK == 1 {
		goto I
	}
	kR = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if kR == 0 {
		goto I
	}
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+48))
	if kS == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	kT = Fn5112(m, kS, bo)
	a = m.M
	b = m.StepsLeft
	if kT != 0 {
		e1 = kT
		goto aZ
	}
I:
	m.StepsLeft = b - 1
	rL = Fn5176(m, bo)
	a = m.M
	b = m.StepsLeft
	e1 = rL
aZ:
	rM = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[rM].(func(*base.Module, int32))(m, bo)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	e3 = e1
	goto cP
cQ:
	g = 0
	goto c
cM:
	k2 = 2
	goto cN
cH:
	rV = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	au = m.T0[rV].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	if au == 0 {
		j = c
		goto f
	}
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = cW
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = cW
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(au))) = 24
	m.StepsLeft = b - 1
	rX = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = rX
	*(*int32)(unsafe.Add(a, uint32(l2))) = au
	goto cI
cJ:
	g = 0
	goto c
cK:
	m.StepsLeft = b - 1
	r1 = Fn5355(m, 0, k7, e5, l3)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	r3 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[r3].(func(*base.Module, int32))(m, e5)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	goto cL
cA:
	r7 = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	av = m.T0[r7].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	if av == 0 {
		j = c
		goto f
	}
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(av))) = cX
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = cX
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = cX
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(av))) = 23
	m.StepsLeft = b - 1
	r9 = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = r9
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	goto cB
cC:
	g = 0
	goto c
cD:
	m.StepsLeft = b - 1
	se = Fn5346(m, l3, e7)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	sg = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[sg].(func(*base.Module, int32))(m, e7)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	e8 = se
	goto cE
cF:
	la = 0
	goto cG
a0:
	if fd != 0 {
		g = fd
		goto c
	}
	if l3 != 0 {
		goto gS
	}
	cj = 0
	if l2 == cj {
		g = cj
		goto c
	}
	bs = cj
	ff = cj
gT:
	sA = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	Q = m.T0[sA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if Q == 0 {
		goto gU
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = cZ
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = cZ
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(Q))) = 21
	if bs != 0 {
		goto gV
	}
	m.StepsLeft = b - 1
	sE = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	ll = sE
gW:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ll
	if ff != 0 {
		goto gX
	}
gY:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	g = 0
	goto c
cx:
	fd = -1
	goto a0
cz:
	e9 = 1
	m.StepsLeft = b - 1
	bq = Fn6067(m, bp, -1, e9)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bq == 0)|base.B2i32(bp == bq) != 0 {
		fc = e9
		goto Z
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if sp == 58 {
		goto gZ
	}
	lg = bq
g0:
	fb = lg
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	li = lh - 9
	if base.B2i32(23 < uint32(li))|base.B2i32(int32(1)<<(uint(li)%32)&8388627 == 0) != 0 {
		goto g2
	}
	fb = fb + 1
	goto g1
Z:
	fd = fc
	goto a0
gZ:
	le = 1
	lf = bq + le
	m.StepsLeft = b - 1
	fa = Fn6067(m, lf, -1, le)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(fa == 0)|base.B2i32(lf == fa) != 0 {
		fc = e9
		goto Z
	}
	lg = fa
	goto g0
g2:
	fc = base.B2i32(lh&255 != 0)
	goto Z
g3:
	fg = 0
	if br == fg {
		g = fg
		goto c
	}
	sI = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[sI].(func(*base.Module, int32))(m, br)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	g = fg
	goto c
gS:
	m.StepsLeft = b - 1
	br = Fn5383(m, e, d+96)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	sr = *(*int32)(unsafe.Add(a, uint32(d)+96))
	m.StepsLeft = b - 1
	fe = Fn5465(m, l3, sr)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+96))
	lj = 0
	if fe|base.B2i32(ci == lj) == lj {
		goto g4
	}
	if fe != 0 {
		goto g5
	}
	lk = 0
g6:
	if ci != 0 {
		goto g7
	}
g8:
	if l2 == 0 {
		goto g3
	}
	bs = br
	ff = lk
	goto gT
g4:
	st = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[st].(func(*base.Module, int32))(m, ci)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	if br == 0 {
		h = c
		goto d
	}
	sv = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[sv].(func(*base.Module, int32))(m, br)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	h = c
	goto d
g5:
	sx = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	lk = sx
	goto g6
g7:
	sy = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[sy].(func(*base.Module, int32))(m, ci)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	goto g8
gU:
	if bs == 0 {
		j = c
		goto f
	}
	sC = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[sC].(func(*base.Module, int32))(m, bs)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	j = c
	goto f
gV:
	ll = bs
	goto gW
gX:
	m.StepsLeft = b - 1
	sG = Fn5022(m, ff)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = sG
	goto gY
P:
	if fr == 7 {
		h = c
		goto d
	}
	i = c
	goto e
cq:
	ck = e + aT
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(ck+1))))
	if sK != 97 {
		goto a1
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(ck+2))))
	if sL != 78 {
		goto a1
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ck+3))))
	if lm != 0 {
		goto g9
	}
	ln = 4
ha:
	if base.B2i32(l2 == 0)|lm != 0 {
		fr = ln
		goto P
	}
	sM = *(*int32)(unsafe.Add(a, _consts[117]))
	sN = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	r = m.T0[sN].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	if l0 == sM {
		goto hb
	}
	if r == 0 {
		j = c
		goto f
	}
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = gz
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gz
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = gz
	*(*int32)(unsafe.Add(a, uint32(r))) = 14
	uO = *(*float64)(unsafe.Add(a, _consts[125]))
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = uO
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	i = c
	goto e
a1:
	fi = ck
	lp = e + aT + 1
	lq = az
	goto cs
g9:
	ln = 7
	goto ha
hb:
	if r == 0 {
		j = c
		goto f
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = c0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = c0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(r))) = 13
	uN = *(*float64)(unsafe.Add(a, _consts[125]))
	*(*float32)(unsafe.Add(a, uint32(r)+8)) = base.F32_demote_f64(uN)
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	i = c
	goto e
O:
	if cm != 0 {
		goto hc
	}
	cn = e + base.B2i32(lt == 43) + aT
hd:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	switch co - 43 {
	case 0, 2:
		h = c
		goto d
	case 1:
		goto he
	default:
	}
	if co == 0 {
		h = c
		goto d
	}
he:
	lw = co - 58
	if 246 <= uint32(lw&255) {
		goto hf
	}
	fk = co
	cp = cn
hg:
	if fk&255 == 46 {
		goto hh
	}
	fn = fk
	bt = cp
	lB = 1
hi:
	if lB != 0 {
		goto hj
	}
	lC = 0
hk:
	if lC != 0 {
		h = c
		goto d
	}
	if (fn|32)&255 == 101 {
		goto hl
	}
	lG = fn
	lH = bt
hm:
	fp = lG
	fq = lH + 1
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = fp&255 - 9
	lJ = 0
	if base.B2i32(23 < uint32(lI))|base.B2i32(int32(1)<<(uint(lI)%32)&8388627 == lJ) == lJ {
		goto ho
	}
	lK = fp & 255
	if lK != 0 {
		goto hp
	}
	lL = 4
hq:
	if base.B2i32(l2 == 0)|lK != 0 {
		fr = lL
		goto P
	}
	sX = *(*int32)(unsafe.Add(a, _consts[117]))
	sY = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	q = m.T0[sY].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	if l0 == sX {
		goto hr
	}
	if q == 0 {
		j = c
		goto f
	}
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = c4
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = c4
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(q))) = 14
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = q + 8
	m.StepsLeft = b - 1
	s3 = Fn10566(m, e, 8531535, d+48)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	if s3 == 1 {
		goto hs
	}
	m.StepsLeft = b - 1
	Fn5987(m, q)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	h = c
	goto d
ct:
	lv = 7
	goto cu
cv:
	if n == 0 {
		j = c
		goto f
	}
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = c1
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = c1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = c1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(n))) = 13
	if cm == 0 {
		uQ = *(*float64)(unsafe.Add(a, _consts[118]))
		*(*float32)(unsafe.Add(a, uint32(n)+8)) = base.F32_demote_f64(uQ)
		*(*int32)(unsafe.Add(a, uint32(l2))) = n
		i = c
		goto e
	}
	uP = *(*float64)(unsafe.Add(a, _consts[126]))
	*(*float32)(unsafe.Add(a, uint32(n)+8)) = base.F32_demote_f64(uP)
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	i = c
	goto e
cw:
	uR = *(*float64)(unsafe.Add(a, _consts[126]))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = uR
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	i = c
	goto e
hc:
	cn = lr
	goto hd
hf:
	lx = cn
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = lx + 1
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if uint32((ly-48)&255) < 10 {
		lx = fj
		goto ht
	}
	fk = ly
	cp = fj
	goto hg
hh:
	fl = 0
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = 1
	fm = fl + lz
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cp+fl+lz))))
	if uint32((lA-48)&255) < 10 {
		fl = fm
		goto hu
	}
	fn = lA
	bt = fm + cp
	lB = base.B2i32(fm == 1)
	goto hi
hj:
	lC = base.B2i32(uint32(lw&255) <= 245)
	goto hk
hl:
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	switch sV - 43 {
	case 0, 2:
		goto hv
	default:
		lD = bt + 1
	}
hw:
	lE = lD - 1
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = lE + 1
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if uint32((lF-48)&255) < 10 {
		lE = fo
		goto hx
	}
	lG = lF
	lH = fo
	goto hm
hv:
	lD = bt + 2
	goto hw
ho:
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	fp = sW
	fq = fq + 1
	goto hn
hp:
	lL = 7
	goto hq
hr:
	if q == 0 {
		j = c
		goto f
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = c3
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = c3
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(q))) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q + 8
	m.StepsLeft = b - 1
	s0 = Fn10566(m, e, 8532196, d+32)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	if s0 == 1 {
		goto hy
	}
	m.StepsLeft = b - 1
	Fn5987(m, q)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	h = c
	goto d
hy:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	i = c
	goto e
hs:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	i = c
	goto e
cl:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if uint32((lO-58)&255) < 246 {
		S = aI
		goto r
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if uint32((lP-58)&255) < 246 {
		S = aI
		goto r
	}
	lQ = lO*10 + lP
	if 551 < uint32(lQ) {
		goto hz
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	if ta != 58 {
		S = aI
		goto r
	}
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	fs = lQ*120 + 2176 | tb&-8191
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(fs)
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if uint32((lR-58)&255) < 246 {
		S = aI
		goto r
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if uint32((lS-58)&255) < 246 {
		S = aI
		goto r
	}
	lT = lR*10 + lS
	if 587 < uint32(lT) {
		goto hA
	}
	lU = fs + lT<<1 - 1056
	if cq == 45 {
		goto hB
	}
	ft = lU
hC:
	lV = ft&8190 | fs&-8191
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(lV)
	if 1680 < uint32(base.I32_extend16_s(ft<<3)>>4+840) {
		S = 2
		goto r
	}
	tc = lV | 1
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(tc)
	fu = R + 6
	goto aw
cm:
	if cq != 0 {
		S = aI
		goto r
	}
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	s7 = s6 & 57344
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(s7)
	fu = R
	goto aw
hz:
	fv = 2
	goto ax
hA:
	fv = 2
	goto ax
hB:
	ft = 0 - lU&8190
	goto hC
co:
	fw = fw + 1
	goto cn
au:
	lW = 255
	cr = o + base.B2i32(bu&lW == 45)
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if 9 < uint32((lX-48)&lW) {
		goto b
	}
	f = k + 8
	tg = *(*int32)(unsafe.Add(a, uint32(f)))
	fx = tg
	lY = lX
	fy = -1
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748364 < fx {
		goto b
	}
	fz = fx * 10
	*(*int32)(unsafe.Add(a, uint32(f))) = fz
	lZ = lY & 255
	if -2147483601-lZ < fz {
		goto b
	}
	l7 = 48
	cs = fz + lZ - l7
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	ct = fy + 1
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(cr+fy+2))))
	if uint32((l8-l7)&255) < 10 {
		fx = cs
		lY = l8
		fy = ct
		goto hD
	}
	if uint32(ct) < 3 {
		goto b
	}
	if ct != 3 {
		goto hE
	}
hF:
	if bu&255 == 45 {
		goto hG
	}
	ma = cs
hH:
	if ma == 0 {
		goto b
	}
	mb = cr + ct
	cu = mb + 1
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = cu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	switch bv {
	case 0, 43, 45:
		goto ap
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		ax = cu
		fH = bv
		goto M
	case 9, 10, 13, 32:
		goto hI
	default:
	}
	if bv == 90 {
		goto ap
	}
	ax = cu
	fH = bv
	goto M
hE:
	th = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if th == 48 {
		goto b
	}
	goto hF
hG:
	l9 = 0 - cs
	*(*int32)(unsafe.Add(a, uint32(f))) = l9
	ma = l9
	goto hH
hI:
	fA = mb + 2
	mc = bv
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch mc & 255 {
	case 0:
		goto ao
	default:
		goto b
	case 9, 10, 13, 32:
	}
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	fA = fA + 1
	mc = ti
	goto hJ
ch:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if uint32((mf-58)&255) < 246 {
		U = aJ
		goto q
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if uint32((mg-58)&255) < 246 {
		U = aJ
		goto q
	}
	mh = mf*10 + mg
	if 551 < uint32(mh) {
		goto hK
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	if tn != 58 {
		U = aJ
		goto q
	}
	to = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	fB = mh*120 + 2176 | to&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(fB)
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if uint32((mi-58)&255) < 246 {
		U = aJ
		goto q
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if uint32((mj-58)&255) < 246 {
		U = aJ
		goto q
	}
	mk = mi*10 + mj
	if 587 < uint32(mk) {
		goto hL
	}
	ml = fB + mk<<1 - 1056
	if cv == 45 {
		goto hM
	}
	fC = ml
hN:
	mm = fC&8190 | fB&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(mm)
	if 1680 < uint32(base.I32_extend16_s(fC<<3)>>4+840) {
		U = 2
		goto q
	}
	tp = mm | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tp)
	fD = T + 6
	goto aq
ci:
	if cv != 0 {
		U = aJ
		goto q
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tk = tj & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tk)
	fD = T
	goto aq
hK:
	fE = 2
	goto ar
hL:
	fE = 2
	goto ar
hM:
	fC = 0 - ml&8190
	goto hN
ck:
	fG = fG + 1
	goto cj
N:
	if fR&255 != 45 {
		goto b
	}
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fQ + fS
	mB = d + 96
	fT = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if uint32((mC-58)&255) < 246 {
		cx = fS
		goto aa
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+1)))
	if uint32((mD-58)&255) < 246 {
		cx = fS
		goto aa
	}
	mE = mC*10 + mD
	if 30 < uint32(mE-529) {
		cx = 2
		goto aa
	}
	tD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = tD&-497 + mE<<4 - 8448
	*(*int32)(unsafe.Add(a, uint32(mB))) = fT + 2
	cx = 0
aa:
	if cx != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy == 0 {
		goto b
	}
	mF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fU = mF & 15
	if 11 < uint32(fU-1) {
		goto b
	}
	mG = int32(uint32(mF)>>4) & 31
	fV = 0
	tE = base.I32_rem_s(cy, int32(400))
	tF = base.I32_rem_s(cy, int32(100))
	if base.B2i32(cy&3 == fV)&base.B2i32(tF != fV) != 0 {
		goto hO
	}
	mH = tE
hP:
	if mH == 0 {
		goto hQ
	}
	tH = *(*int32)(unsafe.Add(a, uint32(fU<<2)+uint32(_consts[123])))
	if uint32(tH) < uint32(mG) {
		goto b
	}
hR:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+96))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	switch bx {
	case 0, 43, 45:
		goto hS
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		f3 = cz
		f4 = bx
		goto ab
	case 9, 10, 13, 32:
		goto hT
	default:
	}
	if bx != 90 {
		f3 = cz
		f4 = bx
		goto ab
	}
hS:
	mJ = d + 96
	aL = 1
	X = *(*int32)(unsafe.Add(a, uint32(mJ)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch cA - 43 {
	case 0, 2:
		goto hU
	case 1:
		Y = aL
		goto t
	default:
	}
	if cA != 90 {
		goto hV
	}
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	mK = 1
	tM = tL&57344 | mK
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tM)
	fZ = X + mK
a2:
	*(*int32)(unsafe.Add(a, uint32(mJ))) = fZ
	Y = 0
t:
	f0 = Y
a3:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if f0 != 0 {
		goto hW
	}
	f2 = f1
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	switch tQ {
	case 0:
		goto a4
	default:
		goto b
	case 9, 10, 13, 32:
		goto hY
	}
cd:
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	fQ = fO
	fR = tC
	goto N
an:
	af = 9
	goto m
ca:
	fJ = ax + 4
	mq = bw
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch mq & 255 {
	case 0:
		goto an
	default:
		goto b
	case 9, 10, 13, 32:
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	fJ = fJ + 1
	mq = tt
	goto hZ
cb:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if uint32((mt-58)&255) < 246 {
		W = aK
		goto p
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if uint32((mu-58)&255) < 246 {
		W = aK
		goto p
	}
	mv = mt*10 + mu
	if 551 < uint32(mv) {
		goto h0
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	if ty != 58 {
		W = aK
		goto p
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	fK = mv*120 + 2176 | tz&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(fK)
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if uint32((mw-58)&255) < 246 {
		W = aK
		goto p
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(V)+5)))
	if uint32((mx-58)&255) < 246 {
		W = aK
		goto p
	}
	my = mw*10 + mx
	if 587 < uint32(my) {
		goto h1
	}
	mz = fK + my<<1 - 1056
	if cw == 45 {
		goto h2
	}
	fL = mz
h3:
	mA = fL&8190 | fK&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(mA)
	if 1680 < uint32(base.I32_extend16_s(fL<<3)>>4+840) {
		W = 2
		goto p
	}
	tA = mA | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tA)
	fM = V + 6
	goto al
cc:
	if cw != 0 {
		W = aK
		goto p
	}
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tv = tu & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tv)
	fM = V
	goto al
h0:
	fN = 2
	goto am
h1:
	fN = 2
	goto am
h2:
	fL = 0 - mz&8190
	goto h3
cf:
	fP = fP + 1
	goto ce
hO:
	mH = fV
	goto hP
hQ:
	tG = *(*int32)(unsafe.Add(a, uint32(fU<<2)+uint32(_consts[124])))
	if uint32(mG) <= uint32(tG) {
		goto hR
	}
	goto b
ab:
	if f4&255 != 84 {
		goto b
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = f3 + x
	mT = d + 96
	y = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((mU-58)&255) < 246 {
		B = x
		goto k
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if uint32((mV-58)&255) < 246 {
		B = x
		goto k
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if tS != 58 {
		B = x
		goto k
	}
	mW = mU*10 + mV
	if 552 < uint32(mW) {
		goto h4
	}
	mX = mW << 9 & 15872
	tT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f5 = mX | tT&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f5
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	if uint32((mY-58)&255) < 246 {
		B = x
		goto k
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if uint32((mZ-58)&255) < 246 {
		B = x
		goto k
	}
	m0 = mY*10 + mZ
	if 587 < uint32(m0) {
		goto h5
	}
	m1 = m0<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = m1 | f5&-1032193
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if tU != 58 {
		B = x
		goto k
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	if uint32((m2-58)&255) < 246 {
		B = x
		goto k
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	if uint32((m3-58)&255) < 246 {
		B = x
		goto k
	}
	gD = base.F64_convert_i32_u(m2*10 + m3 - 528)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = gD
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if tV != 46 {
		goto h6
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if 9 < uint32((m4-48)&255) {
		B = x
		goto k
	}
	m5 = y + 9
	m6 = m4
	n5 = gD
	n6 = float64(1)
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = 48
	n7 = base.F64_div(n6, float64(10))
	gE = base.F64_add(base.F64_mul(base.F64_convert_i32_u(m6-m7), n7), n5)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = gE
	f6 = m5 + 1
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if uint32((m8-m7)&255) < 10 {
		m5 = f6
		m6 = m8
		n5 = gE
		n6 = n7
		goto h7
	}
	m9 = f6
	c7 = gE
h8:
	na = 0
	nb = 12288
	if base.B2i32(base.B2i32(base.F64_ge(c7, float64(0)) == na)|base.B2i32(f5&nb == nb) == na)&base.F64_lt(c7, float64(60)) != 0 {
		goto a5
	}
	if mX != 4096 {
		goto h9
	}
	if m1&1032192 != 0 {
		goto ia
	}
	if base.F64_eq(c7, float64(0)) != 0 {
		goto a5
	}
	a2 = 2
B:
	if a2 != 0 {
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	switch f8 - 43 {
	case 0, 2:
		goto a6
	case 1:
		gd = f7
		ge = x
		goto a7
	default:
	}
	if f8 == 90 {
		goto a6
	}
	if f8 != 0 {
		gd = f7
		ge = x
		goto a7
	}
a6:
	nc = d + 96
	aM = 1
	Z = *(*int32)(unsafe.Add(a, uint32(nc)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	switch cB - 43 {
	case 0, 2:
		goto ib
	case 1:
		aa = aM
		goto u
	default:
	}
	if cB != 90 {
		goto ic
	}
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	nd = 1
	t0 = tZ&57344 | nd
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(t0)
	gb = Z + nd
a8:
	*(*int32)(unsafe.Add(a, uint32(nc))) = gb
	aa = 0
u:
	gc = aa
a9:
	t4 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	gd = t4
	ge = base.B2i32(gc == 0)
a7:
	gf = gd
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	nn = nm - 9
	no = 0
	if base.B2i32(23 < uint32(nn))|base.B2i32(int32(1)<<(uint(nn)%32)&8388627 == no) == no {
		goto ie
	}
	if nm|(ge^1) != 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if cC == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gg = by & 15
	if 11 < uint32(gg-1) {
		goto b
	}
	np = int32(uint32(by)>>4) & 31
	gh = 0
	t5 = base.I32_rem_s(cC, int32(400))
	t6 = base.I32_rem_s(cC, int32(100))
	if base.B2i32(cC&3 == gh)&base.B2i32(t6 != gh) != 0 {
		goto ig
	}
	nq = t5
ih:
	if nq == 0 {
		goto ii
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(gg<<2)+uint32(_consts[123])))
	if uint32(t8) < uint32(np) {
		goto b
	}
ij:
	nr = 12288
	ns = 983040
	if base.B2i32(by&nr == nr)|base.B2i32(by&ns == ns) != 0 {
		goto ba
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(k)+16))
	if base.F64_ge(n8, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(n8, float64(60)) != 0 {
		goto ik
	}
ba:
	if by&1048064 != 12288 {
		goto b
	}
	uT = *(*float64)(unsafe.Add(a, uint32(k)+16))
	if base.F64_ne(uT, float64(0)) != 0 {
		goto b
	}
ik:
	t9 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+24)))
	if uint32(base.I32_extend16_s(t9<<3)>>4+840) < 1681 {
		af = 11
		goto m
	}
	goto b
hW:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	f3 = f1
	f4 = tR
	goto ab
a4:
	af = 10
	goto m
hT:
	fW = cz + 1
	mI = bx
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch mI & 255 {
	case 0:
		goto a4
	default:
		goto b
	case 9, 10, 13, 32:
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	fW = fW + 1
	mI = tI
	goto il
hU:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if uint32((mL-58)&255) < 246 {
		Y = aL
		goto t
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if uint32((mM-58)&255) < 246 {
		Y = aL
		goto t
	}
	mN = mL*10 + mM
	if 551 < uint32(mN) {
		goto im
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if tN != 58 {
		Y = aL
		goto t
	}
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	fX = mN*120 + 2176 | tO&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(fX)
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if uint32((mO-58)&255) < 246 {
		Y = aL
		goto t
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	if uint32((mP-58)&255) < 246 {
		Y = aL
		goto t
	}
	mQ = mO*10 + mP
	if 587 < uint32(mQ) {
		goto in
	}
	mR = fX + mQ<<1 - 1056
	if cA == 45 {
		goto io
	}
	fY = mR
ip:
	mS = fY&8190 | fX&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(mS)
	if 1680 < uint32(base.I32_extend16_s(fY<<3)>>4+840) {
		Y = 2
		goto t
	}
	tP = mS | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tP)
	fZ = X + 6
	goto a2
hV:
	if cA != 0 {
		Y = aL
		goto t
	}
	tJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tK = tJ & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tK)
	fZ = X
	goto a2
im:
	f0 = 2
	goto a3
in:
	f0 = 2
	goto a3
io:
	fY = 0 - mR&8190
	goto ip
hY:
	f2 = f2 + 1
	goto hX
k:
	a2 = B
	goto B
h4:
	a2 = 2
	goto B
h5:
	a2 = 2
	goto B
h6:
	m9 = y + 8
	c7 = gD
	goto h8
a5:
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if 1680 < uint32(base.I32_extend16_s(tW<<3)>>4+840) {
		B = 2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(mT))) = m9
	B = 0
	goto k
h9:
	a2 = 2
	goto B
ia:
	a2 = 2
	goto B
ib:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if uint32((ne-58)&255) < 246 {
		aa = aM
		goto u
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if uint32((nf-58)&255) < 246 {
		aa = aM
		goto u
	}
	ng = ne*10 + nf
	if 551 < uint32(ng) {
		goto iq
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	if t1 != 58 {
		aa = aM
		goto u
	}
	t2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	f9 = ng*120 + 2176 | t2&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(f9)
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if uint32((nh-58)&255) < 246 {
		aa = aM
		goto u
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if uint32((ni-58)&255) < 246 {
		aa = aM
		goto u
	}
	nj = nh*10 + ni
	if 587 < uint32(nj) {
		goto ir
	}
	nk = f9 + nj<<1 - 1056
	if cB == 45 {
		goto is
	}
	ga = nk
it:
	nl = ga&8190 | f9&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(nl)
	if 1680 < uint32(base.I32_extend16_s(ga<<3)>>4+840) {
		aa = 2
		goto u
	}
	t3 = nl | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(t3)
	gb = Z + 6
	goto a8
ic:
	if cB != 0 {
		aa = aM
		goto u
	}
	tX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tY = tX & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tY)
	gb = Z
	goto a8
iq:
	gc = 2
	goto a9
ir:
	gc = 2
	goto a9
is:
	ga = 0 - nk&8190
	goto it
ie:
	gf = gf + 1
	goto id
ig:
	nq = gh
	goto ih
ii:
	t7 = *(*int32)(unsafe.Add(a, uint32(gg<<2)+uint32(_consts[124])))
	if uint32(np) <= uint32(t7) {
		goto ij
	}
	goto b
ak:
	af = 6
	goto m
b4:
	nE = gi
	gp = dj
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch nE & 255 {
	case 0:
		goto ak
	default:
		goto b
	case 9, 10, 13, 32:
		goto iv
	}
b5:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if uint32((nw-58)&255) < 246 {
		ac = aN
		goto o
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if uint32((nx-58)&255) < 246 {
		ac = aN
		goto o
	}
	ny = nw*10 + nx
	if 551 < uint32(ny) {
		goto iw
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if uf != 58 {
		ac = aN
		goto o
	}
	ug = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	gj = ny*120 + 2176 | ug&-8191
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(gj)
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if uint32((nz-58)&255) < 246 {
		ac = aN
		goto o
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if uint32((nA-58)&255) < 246 {
		ac = aN
		goto o
	}
	nB = nz*10 + nA
	if 587 < uint32(nB) {
		goto ix
	}
	nC = gj + nB<<1 - 1056
	if cD == 45 {
		goto iy
	}
	gk = nC
iz:
	nD = gk&8190 | gj&-8191
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(nD)
	if 1680 < uint32(base.I32_extend16_s(gk<<3)>>4+840) {
		ac = 2
		goto o
	}
	uh = nD | 1
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(uh)
	gl = ab + 6
	goto ai
b6:
	if cD != 0 {
		ac = aN
		goto o
	}
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	uc = ub & 57344
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(uc)
	gl = ab
	goto ai
iw:
	gm = 2
	goto aj
ix:
	gm = 2
	goto aj
iy:
	gk = 0 - nC&8190
	goto iz
b8:
	gn = gn + 1
	goto b7
iv:
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	nE = uk
	gp = gp + 1
	goto iu
bZ:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if uint32((nH-58)&255) < 246 {
		ae = aO
		goto n
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if uint32((nI-58)&255) < 246 {
		ae = aO
		goto n
	}
	nJ = nH*10 + nI
	if 551 < uint32(nJ) {
		goto iA
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	if up != 58 {
		ae = aO
		goto n
	}
	uq = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+16)))
	gq = nJ*120 + 2176 | uq&-8191
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(gq)
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if uint32((nK-58)&255) < 246 {
		ae = aO
		goto n
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	if uint32((nL-58)&255) < 246 {
		ae = aO
		goto n
	}
	nM = nK*10 + nL
	if 587 < uint32(nM) {
		goto iB
	}
	nN = gq + nM<<1 - 1056
	if cE == 45 {
		goto iC
	}
	gr = nN
iD:
	nO = gr&8190 | gq&-8191
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(nO)
	if 1680 < uint32(base.I32_extend16_s(gr<<3)>>4+840) {
		ae = 2
		goto n
	}
	ur = nO | 1
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(ur)
	gs = ad + 6
	goto af
b0:
	if cE != 0 {
		ae = aO
		goto n
	}
	ul = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+16)))
	um = ul & 57344
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(um)
	gs = ad
	goto af
iA:
	gt = 2
	goto ag
iB:
	gt = 2
	goto ag
iC:
	gr = 0 - nN&8190
	goto iD
b2:
	gu = gu + 1
	goto b1
bW:
	nP = bC
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	g = 0
	goto c
bT:
	if l2 == 0 {
		i = c
		goto e
	}
	uz = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	C = m.T0[uz].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	if C == 0 {
		j = c
		goto f
	}
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = c5
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = c5
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = c5
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(C))) = 3
	nR = 1
	if uint32(a4) <= uint32(nR) {
		goto iE
	}
	cG = a4
iF:
	nS = 1
	if uint32(aP) <= uint32(nS) {
		goto iG
	}
	cH = aP
iH:
	nT = cG + cH + 3
	uB = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	gw = m.T0[uB].(func(*base.Module, int32) int32)(m, nT)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	if gw != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn5987(m, C)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	j = c
	goto f
bU:
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	gv = gv + 1
	nQ = uy
	goto bS
iE:
	cG = nR
	goto iF
iG:
	cH = nS
	goto iH
bO:
	nV = cF - aP
	goto bP
bQ:
	nW = H
	goto bR
}
func Fn5996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, f, F, d, u, v, w, G, c, g, e, n, H, h, o int32
	var x, y, p, z, A, i, B, I, C, j, q, J, K, L, k, D int32
	var N, E, l, O, P, r int32
	s = 0
	t = -1
	if l1 == s {
		r = t
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn5022(m, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if f == 0 {
		r = t
		goto a
	}
	if l2 != 0 {
		goto e
	}
f:
	d = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	v = u - 9
	if int32(1)<<(uint(v)%32)&8388627 != 0 {
		goto h
	}
	w = 0
i:
	if w != 0 {
		goto j
	}
	c = d
	g = u
	e = s
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g & 255 {
	case 0:
		goto k
	default:
	case 9, 10, 13, 32:
		goto l
	}
	y = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = y + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	switch z {
	case 0, 9, 10, 13, 32:
		c = p
		g = z
		e = e + 1
		goto c
	default:
		y = p
		goto m
	}
a:
	m.StepsLeft = a
	return r
b:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto f
n:
	r = l
	goto a
h:
	w = base.B2i32(uint32(v) <= 23)
	goto i
j:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(G)
	d = d + 1
	goto g
k:
	A = 0
	if e == A {
		l = A
		goto d
	}
	i = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = i + 1
	if c == i {
		goto p
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		i = B
		goto o
	}
p:
	C = B - 1
	if c == C {
		l = e
		goto d
	}
	j = C
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 0
	m.StepsLeft = a - 1
	J = Fn5992(m, l0, j, q, l3, q, 1, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		l = -1
		goto d
	}
	m.StepsLeft = a - 1
	L = Fn10596(m, j)
	b = m.M
	a = m.StepsLeft
	k = L + j
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = k + 1
	if c == k {
		goto s
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if N == 0 {
		k = D
		goto r
	}
s:
	E = D - 1
	if E != c {
		j = E
		goto q
	}
	l = e
d:
	O = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	m.T0[O].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto n
l:
	n = c
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(H)
	h = n + 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	x = o - 9
	if 23 < uint32(x) {
		c = h
		g = o
		goto c
	}
	if int32(1)<<(uint(x)%32)&8388627 != 0 {
		n = h
		goto t
	}
	c = h
	g = o
	goto c
}
